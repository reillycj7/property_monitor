// Package pump infers operating state from timestamped power samples.
package pump

import (
	"fmt"
	"math"
	"time"

	"github.com/reillycj7/property_monitor/internal/telemetry"
)

type State string

const (
	Unknown State = "UNKNOWN"
	Idle    State = "IDLE"
	Running State = "RUNNING"
)

type Config struct {
	ChannelID  string
	StartW     float64
	StopW      float64
	Debounce   time.Duration
	StaleAfter time.Duration
}

type Cycle struct {
	Start          *time.Time     `json:"start,omitempty"`
	End            *time.Time     `json:"end,omitempty"`
	Duration       *time.Duration `json:"duration_ns,omitempty"`
	FirstRunningAt time.Time      `json:"first_running_at"`
	LastRunningAt  time.Time      `json:"last_running_at"`
	MeanW          float64        `json:"mean_w"`
	PeakW          float64        `json:"peak_w"`
	Complete       bool           `json:"complete"`
}

type Snapshot struct {
	State            State      `json:"state"`
	LatestPowerW     *float64   `json:"latest_power_w"`
	LastSampleAt     *time.Time `json:"last_sample_at,omitempty"`
	LastActivationAt *time.Time `json:"last_activation_at,omitempty"`
	CompletedCycles  int        `json:"completed_cycles"`
}

type Tracker struct {
	config          Config
	state           State
	clock           time.Time
	lastObservation time.Time
	lastSample      time.Time
	latestPower     float64
	lastActivation  time.Time
	completedCycles int
	candidate       State
	candidateSince  time.Time
	active          *Cycle
	powerCount      int
}

func New(config Config) (*Tracker, error) {
	if config.ChannelID == "" || !(config.StopW >= 0 && config.StartW > config.StopW) || math.IsInf(config.StartW, 0) {
		return nil, fmt.Errorf("require a channel and finite thresholds with 0 <= stop < start")
	}
	if config.Debounce < 0 || config.StaleAfter <= 0 {
		return nil, fmt.Errorf("debounce must be nonnegative and freshness timeout must be positive")
	}
	return &Tracker{config: config, state: Unknown}, nil
}

// Observe applies a sample and returns any cycles closed by expiration, loss,
// or a confirmed stop. Duplicate and out-of-order observations are ignored.
func (t *Tracker) Observe(sample telemetry.Sample) ([]Cycle, error) {
	if err := sample.Validate(); err != nil {
		return nil, err
	}
	if sample.ChannelID != t.config.ChannelID {
		return nil, fmt.Errorf("unexpected channel %q", sample.ChannelID)
	}

	observedAt := sample.ObservedAt.UTC()
	receivedAt := sample.ReceivedAt.UTC()
	if !observedAt.After(t.lastObservation) || receivedAt.Before(t.clock) {
		return nil, nil
	}

	cycles := t.Advance(receivedAt)
	t.lastObservation = observedAt
	if receivedAt.Sub(observedAt) >= t.config.StaleAfter {
		return cycles, nil
	}
	if sample.Quality == telemetry.Unavailable {
		return append(cycles, t.loseState()...), nil
	}

	power := *sample.Value
	t.latestPower = power
	t.lastSample = observedAt

	target := t.state
	switch {
	case power >= t.config.StartW:
		target = Running
	case power <= t.config.StopW:
		target = Idle
	}
	if t.confirm(target, observedAt) {
		if t.state == Running {
			cycles = append(cycles, t.finish(&observedAt))
		}
		if target == Running {
			t.active = &Cycle{FirstRunningAt: observedAt}
			if t.state == Idle {
				t.active.Start = &observedAt
				t.lastActivation = observedAt
			}
		}
		t.state = target
	}
	if t.state == Running {
		t.recordPower(observedAt, power)
	}
	return cycles, nil
}

// Advance expires telemetry using the caller's clock, even when no samples arrive.
func (t *Tracker) Advance(now time.Time) []Cycle {
	if now.Before(t.clock) {
		return nil
	}
	t.clock = now.UTC()
	if !t.lastSample.IsZero() && now.Sub(t.lastSample) >= t.config.StaleAfter {
		return t.loseState()
	}
	return nil
}

func (t *Tracker) Snapshot() Snapshot {
	snapshot := Snapshot{State: t.state, CompletedCycles: t.completedCycles}
	if !t.lastSample.IsZero() {
		sampleAt := t.lastSample
		snapshot.LastSampleAt = &sampleAt
		if t.clock.Sub(sampleAt) < t.config.StaleAfter && !t.lastObservation.After(sampleAt) {
			power := t.latestPower
			snapshot.LatestPowerW = &power
		}
	}
	if !t.lastActivation.IsZero() {
		activation := t.lastActivation
		snapshot.LastActivationAt = &activation
	}
	return snapshot
}

func (t *Tracker) confirm(target State, observedAt time.Time) bool {
	if target == t.state {
		t.candidateSince = time.Time{}
		return false
	}
	if target != t.candidate || t.candidateSince.IsZero() {
		t.candidate = target
		t.candidateSince = observedAt
	}
	if observedAt.Sub(t.candidateSince) < t.config.Debounce {
		return false
	}
	t.candidateSince = time.Time{}
	return true
}

func (t *Tracker) recordPower(at time.Time, power float64) {
	t.powerCount++
	t.active.LastRunningAt = at
	t.active.PeakW = max(t.active.PeakW, power)
	t.active.MeanW += (power - t.active.MeanW) / float64(t.powerCount)
}

func (t *Tracker) loseState() []Cycle {
	t.state = Unknown
	t.candidateSince = time.Time{}
	if t.active != nil {
		return []Cycle{t.finish(nil)}
	}
	return nil
}

func (t *Tracker) finish(end *time.Time) Cycle {
	cycle := *t.active
	cycle.End = end
	if cycle.Start != nil && end != nil {
		duration := end.Sub(*cycle.Start)
		cycle.Duration = &duration
		cycle.Complete = true
		t.completedCycles++
	}
	t.active = nil
	t.powerCount = 0
	return cycle
}
