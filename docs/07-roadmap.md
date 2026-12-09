# Development roadmap

## Milestone 1 — zero-new-hardware software vertical slice

- [ ] Initialize a private personal repository; temporary name `property-monitor`.
- [ ] Identify IKEA plug model, Home Assistant integration and actual power entity IDs.
- [ ] Capture idle/active measurements; quantify reporting cadence and transition latency using safe test loads.
- [ ] Implement initial HA adapter, snapshots, event subscription and reconnect behavior.
- [ ] Normalize and persist data in SQLite.
- [ ] Implement pump running/idle/unknown state machine and cycle history.
- [ ] Build local API and minimal dashboard.
- [ ] Test restart, disconnection, stale source and short cycles against ground truth.

Definition of done: a known load can be observed end-to-end, cycles survive restart, and a disconnected source does not appear healthy. Choose measurable latency/accuracy targets after baseline measurement.

## Milestone 2 — interoperability and equipment intelligence

- [ ] Add ThirdReality Gen3 testing as available; compare reporting and load behavior against IKEA.
- [ ] Add native Shelly adapter with one qualified test plug; use MQTT/RPC as appropriate.
- [ ] Validate manufacturer-independent normalized measurements and pump logic.
- [ ] Add baseline statistics, configurable anomaly flags, event evidence and replay tests.
- [ ] Document supported configurations and limitations.

## Milestone 3 — water-system bench

- [ ] Verify deferred hardware, electrical ratings and safe wiring documentation.
- [ ] Bring up Plus Uni, temperature inputs and float inputs separately.
- [ ] Assemble/calibrate low-voltage pressure measurement circuit.
- [ ] Integrate supervised two-bucket rig with validated pump monitoring.
- [ ] Exercise level trends, observed pump events, float states and deliberately simulated data outages.
- [ ] Add cistern/well model and explain ambiguous faults without false certainty.

## Milestone 4 — reference property pilot

- [ ] Complete Vermont site survey and qualified installation plan.
- [ ] Validate appropriate CT and potable-water sensor hardware.
- [ ] Deploy read-only equipment monitoring and local history.
- [ ] Implement authenticated remote access, notifications, gateway health and offline/backfill handling.
- [ ] Verify alert delivery and failure behavior alongside independent protections.
- [ ] Obtain structured owner feedback and record operating data with permission.

## Milestone 5 — commercial validation

- [ ] Interview additional seasonal-home owners, home-watch providers and installers.
- [ ] Validate price and willingness to pay through actual pilot offers.
- [ ] Establish standardized hardware and installation instructions, support processes and replacement policy.
- [ ] Model actual hardware cost, installation time, customer acquisition, subscription gross margin and churn.
- [ ] Review licensing/resale, certification, security, liability, insurance and IP before paid unattended deployments.
- [ ] Expand equipment support based on demand and measured reliability.

## Five business validation gates (proposed operationalization)

1. **Technical feasibility:** accurate equipment observation with known limitations.
2. **Property usefulness:** real owners find alerts and histories valuable over time.
3. **Repeatability:** installation works on multiple properties without bespoke engineering.
4. **Paid demand:** customers pay an economically viable price.
5. **Sustainable delivery:** installation, support, warranty, acquisition and recurring costs leave acceptable margin.

No deadlines or owners are committed. The existing Notion backlog is separate; this file does not change its task statuses.
