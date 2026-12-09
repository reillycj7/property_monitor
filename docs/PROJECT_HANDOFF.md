# Property Monitor — Engineering Handoff

## 1. Your role

Act as the founding software engineer for a residential infrastructure monitoring platform.

We are building a commercial-quality software foundation incrementally, starting with a small, functional prototype using existing hardware. Prioritize correctness, maintainability, testability and architectural simplicity.

The project is currently in its initial development phase. Do not assume that any application code or infrastructure already exists.

The project owner is an experienced software and compiler engineer. Technical discussions can assume familiarity with systems programming, software architecture, networking and development tooling.

## 2. Product vision

The working product concept is **Datadog for your house**.

We want to build a turnkey residential infrastructure observability platform, initially targeting seasonal homes, rural properties and properties with private utilities.

The platform will eventually monitor:

- Septic pumps
- Sump pumps
- Well pumps
- Cistern water levels
- Natural spring flow
- Propane storage
- Backup generators
- Vulnerable water-line temperatures
- Utility power availability

Unlike traditional smart-home platforms, our product focuses on physical equipment health, operating behavior, historical trends, infrastructure dependencies and actionable diagnostics.

Homeowners should not need to understand individual sensors, networking protocols or automation rules.

The long-term commercial strategy is to source proven commodity monitoring hardware, package it into standardized monitoring kits and deliver value through our proprietary software platform.

We are not initially developing custom electronics.

## 3. Reference documentation

Read the accompanying Markdown documentation before making significant architectural decisions.

The documentation package contains:

- `01-product.md` — Product vision and requirements
- `02-architecture.md` — Proposed technical architecture
- `03-equipment.md` — Equipment models and diagnostics
- `04-hardware.md` — Hardware strategy and prototype equipment
- `05-cabin-pilot.md` — First reference property
- `06-dashboard.md` — Dashboard requirements
- `07-roadmap.md` — Development milestones
- `08-business.md` — Commercial strategy
- `09-ip.md` — Intellectual property research
- `10-decisions.md` — Decisions, risks and open questions

These documents distinguish established decisions from proposed implementations and unvalidated assumptions.

This handoff defines the immediate implementation scope. The broader documentation provides context and future direction, not a requirement to implement everything now.

## 4. Current hardware and environment

We already have:

- A functioning Home Assistant installation.
- IKEA Zigbee outlets with power monitoring.
- An existing Zigbee network.
- A server suitable for initial development and testing.

Additional hardware under consideration:

- ThirdReality Gen3 Zigbee power-monitoring outlets.
- Shelly Plug US Gen4.
- Shelly Plus Uni.
- Shelly CT-based electrical monitoring devices.
- Hydrostatic pressure sensors.
- Float switches.
- DS18B20 temperature probes.

The initial implementation must work without purchasing additional hardware.

The exact Home Assistant integration, entity IDs, reporting intervals and available measurement channels have not yet been confirmed.

Do not hardcode assumptions about these.

## 5. Initial development objective

Build a complete vertical slice of the monitoring platform:

```text
Existing power-monitoring outlet
              |
       Home Assistant
              |
     WebSocket adapter
              |
    Normalized telemetry
              |
   Equipment state machine
              |
            SQLite
              |
          HTTP API
              |
       Web dashboard
```

The first equipment model will be a generic electrically monitored pump.

Initially, ordinary electrical loads can be used as pump proxies. Real pumps should only be connected to monitoring hardware after compatibility is established.

The initial system must answer:

1. Is the equipment running?
2. How much power is it drawing?
3. When did it last run?
4. How long did its last cycle last?
5. Is its monitoring source communicating?
6. What is its historical operating behavior?

A functioning implementation of this pipeline is more important than broad feature coverage.

## 6. Proposed technology stack

Use the following stack unless repository inspection or a concrete technical issue suggests a better choice:

| Component | Technology |
|---|---|
| Backend | Go |
| Local database | SQLite |
| Frontend | React and TypeScript |
| Frontend tooling | Vite |
| Backend communication | HTTP/JSON |
| Initial device integration | Home Assistant WebSocket API |
| Configuration | YAML and environment variables |
| Testing | Standard Go testing and appropriate frontend tooling |
| Version control | Git |

MQTT, Mosquitto and Docker Compose may be introduced when useful, but are not prerequisites for the first working implementation.

Avoid unnecessary framework dependencies.

## 7. Architectural principles

### Modular monolith

Start with a single backend application.

Maintain clear internal boundaries between device integrations, telemetry, equipment intelligence, persistence and API presentation.

Do not introduce microservices.

### Hardware independence

The equipment engine must not depend on Home Assistant, Shelly, IKEA, ThirdReality, Zigbee or MQTT.

Device adapters translate manufacturer-specific data into normalized measurement channels.

A pump model consumes electrical power measurements regardless of where those measurements originated.

### Local-first

The platform must be capable of acquiring, processing and storing telemetry without external cloud infrastructure.

Remote monitoring will be added later.

### Read-only operation

The initial platform must never send equipment-control commands.

Do not implement relay switching, pump control or automatic safety shutoffs.

Monitoring is supplemental to independent physical safety systems.

### Explicit uncertainty

Missing, stale or unavailable telemetry must never be interpreted as healthy equipment or zero power consumption.

An unknown equipment state is a valid state.

Distinguish:

- Raw measurements
- Observed equipment behavior
- Inferred equipment conditions
- Confirmed faults

### Evidence-based diagnostics

Do not claim equipment failure based on insufficient observations.

For example, a pump not operating for several hours does not necessarily indicate a problem if there has been no demand.

## 8. Suggested repository structure

Working repository name: `property-monitor`.

```text
property-monitor/
├── cmd/
│   └── monitor/
│       └── main.go
├── internal/
│   ├── config/
│   ├── device/
│   │   ├── homeassistant/
│   │   └── simulator/
│   ├── telemetry/
│   ├── equipment/
│   │   └── pump/
│   ├── storage/
│   └── api/
├── web/
│   ├── src/
│   └── package.json
├── configs/
│   └── example.yaml
├── testdata/
├── docs/
├── .gitignore
├── .env.example
├── go.mod
└── README.md
```

This is a proposed structure, not a rigid requirement.

Only create packages and directories that serve an actual purpose. Do not scaffold empty future integrations unnecessarily.

## 9. Core domain model

Maintain a conceptual separation between the following entities.

| Entity | Responsibility |
|---|---|
| Property | Physical location and equipment inventory |
| Device | Physical monitoring device and integration identity |
| Channel | A normalized measurement source |
| Sample | Timestamped measurement |
| Equipment | Physical asset being monitored |
| Equipment state | Current inferred operating state |
| Equipment cycle | Observed activation and deactivation interval |
| Equipment event | State transition or noteworthy observation |

Future entities may include alerts, equipment dependencies and maintenance records.

### Normalized telemetry

A normalized sample should contain sufficient information to represent:

```text
channel_id
observed_at
received_at
value
unit
quality
```

Use explicit units and UTC timestamps.

Initial measurement types should focus on active power in watts. Current, voltage and other measurements may be added incrementally.

Account for malformed samples, duplicates, delayed observations and out-of-order events.

Avoid unnecessary abstraction, but ensure Home Assistant-specific entity identifiers do not leak into equipment-domain logic.

## 10. Home Assistant adapter

Implement an initial Home Assistant integration using its WebSocket API.

Official documentation:

https://developers.home-assistant.io/docs/api/websocket/

The adapter should:

1. Connect to a configurable Home Assistant endpoint.
2. Authenticate using a token supplied through environment variables.
3. Retrieve the initial state of configured measurement entities.
4. Subscribe to relevant state changes.
5. Normalize applicable measurements.
6. Handle unavailable and unknown entity values.
7. Detect connection failures.
8. Reconnect with bounded exponential backoff.
9. Reconcile current entity states after reconnecting.

Do not assume that state-change reporting provides periodic heartbeats.

An unchanged reading may be legitimate. Separate connection health from measurement freshness, and document the limitations of each integration.

Provide useful diagnostic logging for connection status, observed reporting intervals and invalid measurements.

Never log authentication tokens.

### Example configuration

The following is illustrative:

```yaml
property:
  id: development-lab
  name: Development Lab

home_assistant:
  url: http://homeassistant.local:8123
  token_env: HA_TOKEN

equipment:
  - id: septic-pump
    name: Septic Pump Proxy
    type: pump

    channels:
      power:
        adapter: homeassistant
        entity_id: sensor.example_plug_1_power

    detection:
      start_threshold_w: 10
      stop_threshold_w: 3

  - id: well-pump
    name: Well Pump Proxy
    type: pump

    channels:
      power:
        adapter: homeassistant
        entity_id: sensor.example_plug_2_power

    detection:
      start_threshold_w: 8
      stop_threshold_w: 2
```

Entity identifiers and thresholds are placeholders. Actual values must be determined experimentally.

Make relevant detection settings configurable.

## 11. Pump equipment model

Implement a deterministic state machine with the following operating states:

```text
UNKNOWN
IDLE
RUNNING
```

Use configurable start and stop thresholds to provide hysteresis.

Support configurable debounce where appropriate to avoid false transitions caused by noisy readings.

The pump model should produce:

- Current operating state.
- Latest observed active power.
- Observed cycle start time.
- Observed cycle end time.
- Cycle duration.
- Most recent activation time.
- Cycle count.
- Mean and peak observed power, where supported.

Example:

```text
Power: 0 W    -> IDLE
Power: 40 W   -> RUNNING
Power: 41 W   -> RUNNING
Power: 0 W    -> IDLE
```

The transition from running to idle creates a completed cycle record.

### Failure and uncertainty handling

Explicitly handle:

- Startup while equipment is already running.
- Monitoring source disconnection during a cycle.
- Application restart during a cycle.
- Delayed or duplicate measurements.
- Insufficient sampling to observe short cycles.
- Missing telemetry.
- Reconnection after an outage.

Do not fabricate exact cycle boundaries across an observation gap.

Represent incomplete cycles or uncertain durations explicitly.

## 12. Persistence

Use SQLite for local persistence.

Persist at least:

- Normalized power samples.
- Equipment state transitions.
- Completed and incomplete equipment cycles.

Implement schema initialization and a straightforward migration mechanism.

History must survive application restarts.

Use a simple, documented retention strategy for raw telemetry. Avoid introducing specialized time-series databases for the MVP.

Ensure that the equipment engine can be tested independently of SQLite.

## 13. HTTP API

Provide a small, documented JSON API.

Suggested endpoints:

```text
GET /api/v1/health
GET /api/v1/equipment
GET /api/v1/equipment/{id}
GET /api/v1/equipment/{id}/cycles
GET /api/v1/equipment/{id}/telemetry
```

Include time-range and result-limit parameters where appropriate.

Represent unavailable values explicitly rather than substituting zeros.

The health endpoint should expose application health and relevant integration status without leaking secrets.

Default to local-only access. Do not expose an unauthenticated monitoring API to the public internet.

WebSocket or server-sent event delivery to the frontend is optional. Simple periodic polling is sufficient initially.

## 14. Initial dashboard

Build a minimal but polished equipment-centric dashboard.

The UI should feel like an infrastructure observability tool rather than a traditional smart-home control panel.

Example:

```text
Development Lab
------------------------------------------------
Monitoring status: Online
Last update: 4 seconds ago

Septic Pump Proxy
  State: Idle
  Active power: 0 W
  Last activation: 2 hours ago
  Last runtime: 48 seconds
  Cycles today: 6
  Source: Online

Well Pump Proxy
  State: Running
  Active power: 16 W
  Current runtime: 22 seconds
  Source: Online

Recent Activity
------------------------------------------------
14:32:18  Well pump started
12:14:03  Septic pump stopped
12:13:15  Septic pump started
```

These are simulated values, not real property data.

The initial dashboard should include:

- Equipment cards.
- Running, idle and unknown state indicators.
- Latest power readings.
- Current or most recent runtime.
- Last activation timestamps.
- Source connectivity and freshness.
- Recent equipment cycles.
- Basic power history charts.

Clearly indicate when measurements are stale or unavailable.

Do not rely solely on color to communicate equipment status.

Avoid settings pages, user accounts, notification configuration and elaborate dashboard customization at this stage.

## 15. Simulation and testing

The application must be usable without access to physical hardware or Home Assistant.

Implement a simulated telemetry source that produces deterministic pump behavior and representative failure scenarios.

This allows development and CI to exercise the complete monitoring pipeline independently of the owner's network.

At minimum, test:

| Scenario | Expected behavior |
|---|---|
| Power rises above start threshold | Equipment enters running state |
| Power falls below stop threshold | Equipment enters idle state |
| Power fluctuates within hysteresis band | No unnecessary transitions |
| Normal completed cycle | Cycle recorded with duration |
| Duplicate sample | No duplicate equipment event |
| Monitoring connection fails | Connectivity degraded; operating state uncertainty represented |
| Invalid power reading | Rejected or marked invalid |
| Application restarts | Historical data retained |
| Startup with nonzero power | Running observed; actual start time may be unknown |
| Reconnect after outage | Current state reconciled without inventing cycle history |
| Missing measurements | Never interpreted as zero power |

Prefer deterministic tests using an injectable clock or explicit timestamps.

Keep the state machine independent of network access and wall-clock timing where practical.

## 16. Implementation sequence

### Phase 0 — Repository initialization

- Inspect the existing repository and documentation.
- Establish the Go module and basic development workflow.
- Configure formatting, testing and `.gitignore`.
- Add example configuration and environment variables.
- Write concise local development instructions.

### Phase 1 — Equipment engine

- Define normalized telemetry contracts.
- Implement the pump state machine.
- Implement deterministic simulator input.
- Add comprehensive state-machine unit tests.

### Phase 2 — Persistence and API

- Implement SQLite persistence.
- Store measurements, events and cycles.
- Verify restart behavior.
- Expose local HTTP endpoints.
- Add integration tests.

### Phase 3 — Dashboard

- Initialize the React and TypeScript application.
- Display simulated equipment data through the real backend API.
- Add equipment cards and cycle history.
- Display connection status and unknown states.
- Add a basic power chart.

### Phase 4 — Live Home Assistant integration

- Implement the Home Assistant adapter.
- Add connection and reconnection handling.
- Configure actual entities when provided by the owner.
- Measure reporting cadence and latency.
- Validate observed cycles against controlled test loads.

### Phase 5 — Initial validation

- Exercise the complete pipeline with real measurements.
- Test disconnect and restart scenarios.
- Document observed limitations.
- Identify the next hardware and software requirements.

The simulation-first implementation order is intentional: the software should not be blocked by access to the owner's Home Assistant instance.

## 17. Out of scope for the first milestone

Do not implement the following yet:

- Custom electronics or PCB designs.
- Native Shelly integration.
- MQTT infrastructure unless immediately necessary.
- Cistern and hydrostatic pressure monitoring.
- Propane monitoring.
- Generator monitoring.
- Predictive maintenance or machine learning.
- Automated infrastructure dependency graphs.
- Monitoring rule compilers or DSLs.
- Automated equipment control.
- Cloud infrastructure.
- Multi-tenancy.
- Billing or subscriptions.
- Mobile applications.
- Production notification delivery.
- Commercial hardware provisioning.

The architecture should permit future expansion, but do not implement speculative features merely to accommodate it.

## 18. Engineering standards

- Favor straightforward, idiomatic Go.
- Keep interfaces small and purposeful.
- Avoid premature generic frameworks.
- Use explicit error handling.
- Use structured logging.
- Validate configuration at startup.
- Ensure graceful shutdown.
- Protect credentials and personal network information.
- Keep generated binaries, databases and secrets out of Git.
- Maintain reproducible development instructions.
- Add tests alongside functionality.
- Document non-obvious architectural decisions.
- Do not claim tests have passed unless they were actually executed.

Keep the repository private. Potential intellectual property and commercially sensitive research are documented separately.

## 19. Definition of done

The first milestone is complete when:

1. A developer can clone the repository and start the application using documented instructions.
2. The application works in simulation mode without external infrastructure.
3. Simulated or real power measurements reach the equipment engine.
4. Equipment transitions and cycles are detected correctly.
5. Measurements and cycle history survive application restarts.
6. The dashboard displays equipment status and history.
7. Connection failures and uncertainty are visibly represented.
8. A configured Home Assistant instance can provide live measurements through the adapter.
9. Core state-machine and persistence tests pass.
10. Known limitations and remaining hardware-validation requirements are documented.

Live hardware acceptance remains pending until the owner provides access details and verifies actual measurement behavior.

## 20. Immediate assignment

Begin by inspecting the repository and reading the supplied project documentation.

Then:

1. Summarize your understanding of the product and immediate engineering scope.
2. Identify any existing implementation, conflicting requirements or material architectural concerns.
3. Propose a concise implementation plan.
4. Begin implementing the repository foundation and simulation-driven equipment monitoring engine.
5. Run the relevant tests and report actual results.
6. Document how the owner can run the application locally.

Do not stop after generating a plan. Produce working software.

Make reasonable, reversible implementation decisions where necessary. Record important assumptions and deviations from the documentation.

Only request owner input when genuinely required, such as actual Home Assistant connection details or hardware-dependent validation.

Our initial goal is deliberately small:

**Make one electrically monitored piece of equipment appear on a dashboard, reliably detect its operating cycles, and persist its history.**

Build that foundation well before expanding the product.