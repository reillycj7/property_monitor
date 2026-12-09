package pump_test

import (
	"math"
	"testing"
	"time"

	"github.com/reillycj7/property_monitor/internal/equipment/pump"
	"github.com/reillycj7/property_monitor/internal/telemetry"
)

const channel = "pump.power"

func at(second int) time.Time {
	return time.Unix(int64(second), 0).UTC()
}

func sample(second int, watts float64) telemetry.Sample {
	return telemetry.Sample{
		ChannelID: channel, ObservedAt: at(second), ReceivedAt: at(second),
		Value: &watts, Unit: telemetry.Watts, Quality: telemetry.Good,
	}
}

func tracker(t *testing.T, debounce time.Duration) *pump.Tracker {
	t.Helper()
	result, err := pump.New(pump.Config{
		ChannelID: channel, StartW: 30, StopW: 5, Debounce: debounce,
		StaleAfter: 5 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func observe(t *testing.T, tracker *pump.Tracker, sample telemetry.Sample, state pump.State) []pump.Cycle {
	t.Helper()
	cycles, err := tracker.Observe(sample)
	if err != nil {
		t.Fatal(err)
	}
	if got := tracker.Snapshot().State; got != state {
		t.Fatalf("at %v got %s, want %s", sample.ObservedAt, got, state)
	}
	return cycles
}

func TestDebounceHysteresisAndCompletedCycle(t *testing.T) {
	tracker := tracker(t, time.Second)
	steps := []struct {
		watts float64
		state pump.State
	}{
		{0, pump.Unknown}, {5, pump.Idle},
		{40, pump.Idle}, {18, pump.Idle}, // A brief spike is canceled.
		{30, pump.Idle}, {42, pump.Running},
		{18, pump.Running}, {5, pump.Running}, {0, pump.Idle},
	}
	var cycles []pump.Cycle
	for second, step := range steps {
		cycles = append(cycles, observe(t, tracker, sample(second, step.watts), step.state)...)
	}
	if len(cycles) != 1 {
		t.Fatalf("got %d cycles, want one", len(cycles))
	}
	cycle := cycles[0]
	if !cycle.Complete || cycle.Start == nil || !cycle.Start.Equal(at(5)) ||
		cycle.End == nil || !cycle.End.Equal(at(8)) ||
		cycle.Duration == nil || *cycle.Duration != 3*time.Second ||
		cycle.PeakW != 42 || math.Abs(cycle.MeanW-65.0/3) > 1e-9 {
		t.Fatalf("unexpected cycle %+v", cycle)
	}
	snapshot := tracker.Snapshot()
	if snapshot.CompletedCycles != 1 || snapshot.LastActivationAt == nil || !snapshot.LastActivationAt.Equal(at(5)) {
		t.Fatalf("unexpected snapshot %+v", snapshot)
	}
}

func TestStartupRunningHasUnknownStart(t *testing.T) {
	tracker := tracker(t, 0)
	observe(t, tracker, sample(0, 40), pump.Running)
	cycles := observe(t, tracker, sample(1, 0), pump.Idle)
	if len(cycles) != 1 || cycles[0].Complete || cycles[0].Start != nil ||
		cycles[0].Duration != nil || cycles[0].End == nil || !cycles[0].End.Equal(at(1)) ||
		tracker.Snapshot().LastActivationAt != nil || tracker.Snapshot().CompletedCycles != 0 {
		t.Fatalf("unexpected startup cycle %+v", cycles)
	}
}

func TestLossClosesPartialCycleAndReconnectDoesNotJoinRuns(t *testing.T) {
	for _, reason := range []string{"timeout", "disconnected"} {
		t.Run(reason, func(t *testing.T) {
			tracker := tracker(t, 0)
			observe(t, tracker, sample(0, 0), pump.Idle)
			observe(t, tracker, sample(1, 40), pump.Running)
			var cycles []pump.Cycle
			if reason == "timeout" {
				cycles = tracker.Advance(at(6))
			} else {
				loss := sample(2, 0)
				loss.Value = nil
				loss.Quality = telemetry.Unavailable
				cycles = observe(t, tracker, loss, pump.Unknown)
			}
			snapshot := tracker.Snapshot()
			if snapshot.State != pump.Unknown || snapshot.LatestPowerW != nil ||
				snapshot.LastSampleAt == nil || !snapshot.LastSampleAt.Equal(at(1)) {
				t.Fatalf("unexpected loss snapshot %+v", snapshot)
			}
			if len(cycles) != 1 || cycles[0].Complete || cycles[0].Start == nil ||
				cycles[0].End != nil || cycles[0].Duration != nil {
				t.Fatalf("unexpected interrupted cycle %+v", cycles)
			}
			observe(t, tracker, sample(7, 41), pump.Running)
			cycles = observe(t, tracker, sample(8, 0), pump.Idle)
			if len(cycles) != 1 || cycles[0].Start != nil || cycles[0].Complete ||
				tracker.Snapshot().CompletedCycles != 0 {
				t.Fatalf("unexpected reconnect cycle %+v", cycles)
			}
		})
	}
}

func TestDuplicateOutOfOrderInvalidAndDelayedSamples(t *testing.T) {
	tracker := tracker(t, 0)
	observe(t, tracker, sample(1, 0), pump.Idle)
	observe(t, tracker, sample(2, 40), pump.Running)
	for _, ignored := range []telemetry.Sample{sample(1, 0), sample(2, 0)} {
		if cycles := observe(t, tracker, ignored, pump.Running); len(cycles) != 0 {
			t.Fatalf("ignored sample emitted cycles %+v", cycles)
		}
	}
	for _, invalid := range []float64{-1, math.NaN(), math.Inf(1)} {
		if _, err := tracker.Observe(sample(3, invalid)); err == nil {
			t.Fatalf("accepted invalid power %v", invalid)
		}
	}
	delayed := sample(3, 0)
	delayed.ReceivedAt = at(8)
	cycles := observe(t, tracker, delayed, pump.Unknown)
	if len(cycles) != 1 || cycles[0].End != nil || tracker.Snapshot().LatestPowerW != nil {
		t.Fatalf("stale delivery created a stop or exposed stale power %+v", cycles)
	}
}
