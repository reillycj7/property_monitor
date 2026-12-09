// Package simulator provides deterministic telemetry replays for development.
package simulator

import (
	"time"

	"github.com/reillycj7/property_monitor/internal/telemetry"
)

const PumpChannel = "simulator.pump.power"

// Pump replays a completed cycle, a silent interval, an interrupted run,
// and a reconnect while the pump is already running.
func Pump(start time.Time) []telemetry.Sample {
	readings := []struct {
		second int
		watts  float64
		lost   bool
	}{
		{0, 0, false}, {1, 0, false},
		{2, 40, false}, {3, 41, false}, {4, 18, false},
		{5, 0, false}, {6, 0, false},
		{14, 0, false}, {15, 0, false},
		{16, 40, false}, {17, 41, false}, {18, 0, true},
		{19, 41, false}, {20, 41, false},
		{21, 0, false}, {22, 0, false},
	}
	samples := make([]telemetry.Sample, 0, len(readings))
	for _, reading := range readings {
		at := start.Add(time.Duration(reading.second) * time.Second).UTC()
		sample := telemetry.Sample{
			ChannelID: PumpChannel, ObservedAt: at, ReceivedAt: at,
			Unit: telemetry.Watts, Quality: telemetry.Good, Value: &reading.watts,
		}
		if reading.lost {
			sample.Quality = telemetry.Unavailable
			sample.Value = nil
		}
		samples = append(samples, sample)
	}
	return samples
}
