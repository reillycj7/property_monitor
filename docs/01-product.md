# Product vision and requirements

## Problem

Owners of intermittently occupied homes need confidence that critical equipment is functioning even when they are away. Generic smart-home products expose individual sensors, switches and automations, but building an integrated view of water, wastewater, fuel and backup power requires considerable technical effort. A homeowner should not need to administer MQTT, write automation rules or interpret raw current measurements to understand their property.

## Product thesis

Sell peace of mind through equipment-level observability, not general-purpose home automation. Convert readings from validated commodity hardware into actionable, understandable equipment states, history and warnings. Offer turnkey kits, guided installation and ongoing monitoring. Keep the software independent of sensor manufacturers.

Initial customers: seasonal-home owners, rural households with private utilities, and eventually home-watch services, property managers and relevant contractors. The family cabin is a reference site, not proof of paid demand.

## Scope

| Capability | Priority |
|---|---|
| Pump power ingestion, running/idle state, last cycle, runtime, history | First software milestone |
| Device availability, stale-data handling, local persistence | First software milestone |
| Septic pump monitoring | First cabin priority |
| Cistern water level and trend | First cabin priority after software foundation |
| Well pump activity and float/safety-state observation | First cabin priority after software foundation |
| Spring flow, sump, propane, generator, localized temperatures | Subsequent expansion |
| Equipment dependencies and diagnostic explanations | Progressive development |
| Remote dashboard, alerts, offline buffering, gateway resilience | Before unattended paid deployment |
| Automated safety shutoff or switching critical equipment | Out of MVP scope |

## Product principles

1. Read-only monitoring first: never issue pump-control commands in the MVP.
2. Independent physical safety controls and alarms remain installed and functional.
3. Local-first acquisition, diagnostics and storage; connectivity loss must not erase history.
4. Unknown is a valid state. Missing telemetry is never evidence of normal equipment operation.
5. Show physical equipment rather than device entities or protocols.
6. Separate measurements, observations, inferences and confirmed faults.
7. Alert on actionable conditions; avoid unsupported guarantees or excessive notifications.
8. Support only tested device configurations in a commercial offering.

## Success criteria

The first release should reliably detect and persist known load cycles, show their timing and current state, handle disconnected devices explicitly, and run without manual intervention during ordinary bench operation. The cabin pilot should demonstrate reliable alerts, credible diagnostics and homeowner comprehension. Paid pilots must establish willingness to pay, installation repeatability and sustainable support costs.
