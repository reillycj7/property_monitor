# Dashboard specification and example data

All examples are simulated. This is a reconstruction of the earlier dashboard discussions, not a screenshot or live data source.

## Milestone 1 — Development Lab

Header: Development Lab · Online / Degraded / Offline · Last update.

| Equipment | State | Active power | Last cycle | Last duration | Connectivity |
|---|---|---:|---|---|---|
| Septic pump proxy | Idle | 0 W | 2h ago | 48s | Online |
| Well pump proxy | Running | 16 W | In progress | 22s elapsed | Online |

Illustrative additional values above. Cards answer: Is it running? How much power? When did it last run? How long? Is the source communicating? Include historical cycle list, power chart and explicit unknown/stale indicators. Keep UI minimal; no accounts or cloud infrastructure required.

## Commercial concept — Vermont Cabin

**Stowe, Vermont · Needs attention · Connected · Utility power available · Updated 12 seconds ago**

> **Propane delivery recommended:** Fuel below 25%. Approximately 19 days of supply remaining at current consumption.

| Section | Equipment | Example presentation |
|---|---|---|
| Water supply | Cistern | 820 gal / 1,000 gal; normal; stable; 24h trend |
| Water supply | Natural spring | 0.0 GPM; seasonally inactive; expected |
| Water supply | Well pump | Normal; enabled; last cycle 42m ago |
| Drainage & wastewater | Septic pump | Normal; last cycle 2h ago; 6 cycles today; average 48s; 24h cycle timeline |
| Drainage & wastewater | Sump pump | Idle; water level low; last activation 18h ago |
| Energy & backup power | Propane | 24%; low fuel; ~19 days remaining; declining 30-day trend |
| Energy & backup power | Generator | Ready (reported); automatic mode; last exercise Sunday; utility available; no reported faults |
| Freeze protection | Monitored locations | All above configured thresholds |
| Recent activity | Events | Chronological alerts, cycles, recovery and maintenance events |

Footer: Monitoring devices reporting normally (only when supported by freshness evidence).

The generator shares propane with the property. Explain how low fuel can affect heating and backup power instead of displaying unrelated alerts. Report automatic mode and last exercise as evidence, not a guarantee of readiness.

## Interaction and information architecture

- Overview prioritizes actionable alerts and equipment health rather than raw sensors.
- Equipment detail opens history, operating baseline, events, diagnostic evidence and recommended next checks.
- Show severity, timestamp, freshness, source and uncertainty; distinguish reported conditions from inferred ones.
- Provide trend ranges and units appropriate to equipment: W, seconds, gallons, GPM, percent and temperature.
- Unknown and degraded states must be visibly distinct from normal; never rely on color alone.
- Separate alert acknowledgment from actual resolution; later support recipients and escalation preferences.
- Homeowner-facing UI should not require knowledge of MQTT, Shelly, IKEA, ThirdReality or Home Assistant. Device details remain accessible to installers/diagnostics.

## Later UI scope

Remote multi-property overview, installer commissioning, dependency visualization, sensor coverage suggestions and maintenance history. Defer until the simple dashboard is functional.
