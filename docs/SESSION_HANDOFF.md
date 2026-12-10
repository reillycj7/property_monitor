# Property Monitor session handoff

Append a dated entry at the end of each development session. Record the code and checks completed, the decisions reached, the questions still open, and the first discussion or action for the next session. Use this log alongside the [project handoff](PROJECT_HANDOFF.md), which describes the broader product and implementation plan.

## December 10, 2026

### Where to resume

Resume the **telemetry domain model discussion** before writing code. The proposed split between a power reading and an availability report is open for review. The committed simulator provides a concrete example to evaluate. After agreement, keep the first increment to the telemetry contract, validation tests, and the simulator and tracker changes needed to exercise it.

### How we work together

The project owner wants to understand and retain technical ownership of the full codebase. Assume experience with systems and compiler engineering and explain Go and library idioms as they arise. Present the design and tradeoffs before implementing. Keep increments small enough to review in one sitting. After each core increment, walk through the code with file and line references, report the checks, and pause for discussion. Record proposals distinctly from accepted decisions. Commit and push when requested.

### Delivered and verified

- Set up the Cloud development toolchain with Go 1.27.5, Node 24, npm 11, and SQLite available through Python. Verified Go HTTP behavior, SQLite persistence across connections, and a temporary React/TypeScript/Vite build and server. Saved Cloud install and startup instructions and a restricted-network rule for `storage.googleapis.com` in the environment draft. The Go module proxy redirected a SQLite driver archive there and the running policy blocked it. Publication and a successful Go-to-SQLite integration check were unverified at session end. The simulator uses only the Go standard library.
- Implemented and pushed [46e6d99, Add simulation-driven pump monitoring](https://github.com/reillycj7/property_monitor/commit/46e6d9934ca0e1ce8f92f5b23735096703ab3921) to `main`. Added the Go module, pump CLI, deterministic telemetry simulator, telemetry validation, pump state machine, unit tests, ignore rules, and run instructions. Local HEAD was `46e6d99` and the tree was clean before this handoff.
- Reran `go test -count=1 -v ./...` and `go vet ./...` during code review. Both passed. `go run ./cmd/monitor` produced 16 JSON records, one complete three-second cycle, and two partial cycles. A separate CLI check verified rejection of invalid threshold ordering. SQLite persistence, the HTTP API, the dashboard, and live Home Assistant integration are future work.

### Code walkthrough and review

- [Module](../go.mod#L1) and [CLI](../cmd/monitor/main.go#L15). The module declares Go 1.24. Go builds and imports by package directory. `package main` defines the executable. The CLI reads flags, passes samples to the tracker, and encodes snapshots and closed cycles. Its `io.Writer` parameter lets the caller choose stdout or another byte destination.
- [Simulator](../internal/device/simulator/pump.go#L14) and [telemetry](../internal/telemetry/sample.go#L19). The simulator produces a fixed sequence with timestamps relative to its supplied start time. The current `Sample` struct encodes readings and unavailability with a quality field and an optional power pointer. `0 W` is a valid measurement. A nil value represents absent power. Validation checks the watt unit, the value and quality pairing, and timestamp ordering.
- [Tracker input and transitions](../internal/equipment/pump/pump.go#L74) and [cycle finalization](../internal/equipment/pump/pump.go#L188). A pointer receiver lets the tracker retain state across calls. The defaults are 30 W to start, 5 W to stop, a one-second debounce, and a four-second freshness timeout. The normal replay confirms start at second 3 and stop at second 6. Those timestamps come from confirmation samples. Startup or reconnection during a run can leave the start unknown. Source loss or expiry can leave the end unknown. The completed count requires both boundaries.
- [Pump tests](../internal/equipment/pump/pump_test.go#L49). Go discovers `TestXxx` functions in `_test.go` files. This suite uses `package pump_test` to exercise the exported API. It covers hysteresis and debounce, startup mid-run, timeout and disconnect subtests, reconnect, and invalid, stale, duplicate, or out-of-order input. Run this package with `go test -v ./internal/equipment/pump`.
- [Timer and queued readings](../internal/equipment/pump/pump.go#L82). A timer tick can advance the tracker clock past the receipt time of a sample already queued by a future live adapter. The tracker would silently discard that sample even if its observation is still fresh. Agree on ordering ownership and test that interleaving before live integration.
- [Mean power](../internal/equipment/pump/pump.go#L172). `MeanW` is an arithmetic mean of samples recorded while the tracker is in `RUNNING`. The default complete cycle uses 41 W, 18 W, and the first 0 W during stop debounce, giving about 19.67 W. Agree on the metric and its label before exposing it in the dashboard. Irregular sampling would matter for a time-weighted metric.

### Open for design review

1. **Types and identifiers.** Consider two concrete Go types, `PowerReading` and `ChannelUnavailable`, with a shared stable local channel ID. A reading would carry finite watts and timestamps, while an unavailability report would have no power field. The adapter maps its external identifier to the local ID. Discuss whether callers benefit from separate types enough to justify handling them explicitly.
2. **Timing and freshness.** Keep source observation time and monitor receipt time available for review. Observation time drives debounce and cycle boundaries. The current contract rejects receipt before observation. Decide how live adapters should handle clock skew and who orders timer ticks against queued input. Keep explicit channel unavailability and inferred staleness distinct.
3. **Duplicate and late input.** The tracker currently ignores equal or older observation times for live state. The simulator has distinct timestamps. Decide what identity a real source can provide before choosing a durable deduplication policy, since equal timestamps can represent different readings.
