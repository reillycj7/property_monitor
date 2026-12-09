package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/reillycj7/property_monitor/internal/device/simulator"
	"github.com/reillycj7/property_monitor/internal/equipment/pump"
)

func main() {
	config := pump.Config{ChannelID: simulator.PumpChannel}
	flag.Float64Var(&config.StartW, "start-w", 30, "minimum power in watts to start running")
	flag.Float64Var(&config.StopW, "stop-w", 5, "maximum power in watts to stop running")
	flag.DurationVar(&config.Debounce, "debounce", time.Second, "observed time required to confirm a transition")
	flag.DurationVar(&config.StaleAfter, "stale-after", 4*time.Second, "maximum age of a usable measurement")
	flag.Parse()

	if err := replay(os.Stdout, config); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func replay(out io.Writer, config pump.Config) error {
	tracker, err := pump.New(config)
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(out)
	for _, sample := range simulator.Pump(time.Unix(0, 0)) {
		cycles, err := tracker.Observe(sample)
		if err != nil {
			return err
		}
		event := struct {
			At     time.Time     `json:"at"`
			Pump   pump.Snapshot `json:"pump"`
			Cycles []pump.Cycle  `json:"cycles,omitempty"`
		}{sample.ReceivedAt, tracker.Snapshot(), cycles}
		if err := encoder.Encode(event); err != nil {
			return err
		}
	}
	return nil
}
