# Technical architecture

## Design direction

Start with a modular monolith. Separate physical device integration, normalized telemetry, equipment models and storage/API boundaries. Do not introduce a distributed cloud architecture, custom hardware or infrastructure DSL before a vertical slice works.

```mermaid
flowchart TD
    I[IKEA / ThirdReality Zigbee devices] --> H[Home Assistant]
    I -. alternative .-> Z[Zigbee2MQTT]
    H --> A[Home Assistant adapter]
    Z --> M[MQTT broker]
    S[Shelly native MQTT / RPC] --> M
    M --> B[Device adapters]
    A --> N[Normalized measurements]
    B --> N
    N --> E[Equipment state machines]
    N --> D[(SQLite)]
    E --> D
    D --> API[Local API]
    API --> UI[Web dashboard]
```

Home Assistant is the initial development bridge, not a required production dependency. Use WebSocket state-change events for ZHA or DIRIGERA integrations, and optionally direct MQTT for Zigbee2MQTT. Discover actual entity IDs, integration, reporting intervals and startup/reconnect behavior before coding assumptions. Use initial snapshots and reconnect reconciliation; avoid hardcoded credentials. Keep tokens out of Git.

## Proposed stack

- Go: edge runtime, adapters, state machines, HTTP API.
- SQLite: local telemetry, state transitions and events.
- React + TypeScript: dashboard.
- Mosquitto: optional MQTT broker when integrating native MQTT devices.
- Docker Compose: reproducible local deployment when needed.
- PostgreSQL: possible later central service.
- WireGuard: potential private pilot access; commercial remote access still needs a design.

```text
property-monitor/
  cmd/monitor/main.go
  internal/device/homeassistant/
  internal/device/shelly/
  internal/device/zigbee2mqtt/
  internal/telemetry/
  internal/equipment/pump/
  internal/storage/
  internal/api/
  web/
  configs/
  tests/
  docs/
  go.mod
  docker-compose.yml
  README.md
```

The repository name and stack are proposed, not immutable. Keep only directories needed for actual functionality.

## Data model (proposed)

| Entity | Responsibility |
|---|---|
| Property | Site, timezone, equipment inventory |
| Device | Physical device identity, adapter, connectivity |
| Channel | Measurement binding, units, expected cadence, calibration |
| Sample | Channel ID, observed timestamp, receipt timestamp, value, unit, quality |
| Equipment | Physical asset, type, configuration, channel bindings |
| Equipment event | State transition, cycle start/end, runtime, confidence |
| Alert | Rule, severity, evidence, status, acknowledgment |
| Dependency | Typed physical relationship between equipment/resources |

Use stable IDs, explicit units, UTC timestamps, and separately record receipt time. Reject or flag malformed/out-of-order samples. Treat duplicates idempotently where possible. Persist enough evidence to reproduce decisions. Decide retention and downsampling after observing actual data volume.

```yaml
# Illustrative configuration; entity IDs and values are placeholders.
equipment:
  - id: septic-pump
    type: pump
    source:
      adapter: homeassistant
      power: sensor.ikea_plug_1_power
  - id: well-pump
    type: pump
    source:
      adapter: homeassistant
      power: sensor.ikea_plug_2_power
```

## Reliability and security

Distinguish device connectivity, source freshness and equipment state. An unchanged power reading may be legitimate: establish per-source reporting/heartbeat semantics rather than treating every lack of state change as an outage. Handle restart, duplicate data, delayed updates, broker/API disconnect, partial cycles and clock jumps. Maintain local disk limits, backups and health metrics. For later remote delivery, design authenticated encrypted transport, retry/backfill and alert deduplication. Remote outages must be detectable independently of the property gateway. Commercial deployment requires secure provisioning, credentials, update/rollback and tenant isolation.

## Tests

Use synthetic measurements and captured/replayed telemetry. Test state-machine thresholds, hysteresis, debounce, partial cycles, stale data, reconnect and persistence across restart. Test adapters with fixtures independently of physical equipment.
