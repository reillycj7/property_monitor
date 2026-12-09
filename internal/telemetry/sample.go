// Package telemetry defines measurements shared by sources and equipment models.
package telemetry

import (
	"fmt"
	"math"
	"time"
)

type Quality string

const (
	Good        Quality = "good"
	Unavailable Quality = "unavailable"
)

const Watts = "W"

// Sample carries either a power measurement or a source unavailability signal.
type Sample struct {
	ChannelID  string
	ObservedAt time.Time
	ReceivedAt time.Time
	Value      *float64
	Unit       string
	Quality    Quality
}

func (s Sample) Validate() error {
	if s.ChannelID == "" || s.ObservedAt.IsZero() || s.ReceivedAt.IsZero() || s.ReceivedAt.Before(s.ObservedAt) {
		return fmt.Errorf("sample requires a channel and ordered observation and receipt timestamps")
	}
	if s.Unit != Watts {
		return fmt.Errorf("expected power in watts, got %q", s.Unit)
	}
	switch s.Quality {
	case Good:
		if s.Value == nil || math.IsNaN(*s.Value) || math.IsInf(*s.Value, 0) || *s.Value < 0 {
			return fmt.Errorf("power must be finite and nonnegative")
		}
	case Unavailable:
		if s.Value != nil {
			return fmt.Errorf("unavailable sample cannot contain power")
		}
	default:
		return fmt.Errorf("unknown sample quality %q", s.Quality)
	}
	return nil
}
