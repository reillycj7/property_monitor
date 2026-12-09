# Equipment models and diagnostics

All rules below are candidate diagnostics, not validated failure predictors. Thresholds must be configurable and calibrated per installation. An anomaly is evidence for investigation, not a confirmed mechanical failure.

## Pump model

Inputs: active power (W), optional current, voltage, power factor, device availability, optional float/level/flow. States: idle, running, unknown; abnormal conditions are separate diagnostic flags. Use hysteresis (distinct start/stop thresholds), debounce and time-based freshness logic. Record observed start/end timestamps, duration, peak/mean power, cycles per period and time since last activation. Report uncertainty caused by sampling gaps; never fabricate exact transitions through an outage.

| Pattern | Possible interpretation | Caveat |
|---|---|---|
| Unusually long run | Blockage, reduced output, high demand | Needs context |
| Excessively short or frequent cycles | Short cycling, float/pressure issue | Learn site-specific baseline |
| Unusual running power | Changed load or mechanical issue | Voltage and load matter |
| No recent activation | No demand or equipment issue | Not a fault without expected demand |
| High water and no observed pump activity | Possible drainage fault | Verify sensors and connectivity |
| Running with inadequate level change | Possible poor net replenishment/drainage | Other inflows/outflows may explain it |

## Septic and sump

Monitor last cycle, run duration, cycle frequency, active power and high-water status if independently available. Retain existing alarm systems. Absence of cycles alone is not sufficient to diagnose septic failure. A high-water alarm combined with a known idle pump is more informative. The sump may legitimately remain idle for long periods.

## Cistern, spring and well

Cistern inputs: hydrostatic depth or other qualified level measurement, capacity/geometry, optional float alarms. Convert depth to volume only with a calibrated tank geometry or lookup table. Show water level, trend, low/high thresholds and estimated time to depletion only if consumption supports a meaningful estimate.

Spring: measure flow where feasible; account for expected seasonal inactivity. Well: monitor pump operation and whether backup supply is enabled where a trustworthy input exists. Do not infer enablement merely from zero watts. Observe existing float/safety controls, never replace them in the MVP.

Physical relationship:

`dV/dt = sum(inflows) - sum(outflows)`

Cistern level alone reveals net change, not individual flows. Level + pump power can identify poor net replenishment during an observed cycle. Adding measured household outflow helps estimate combined inflow. Adding spring flow may help estimate well contribution, assuming all other flows are accounted for. Explicitly propagate uncertainty from missing measurements.

## Propane and generator

Propane: monitor percentage, consumption trend, configurable reorder threshold and estimated days remaining, conditional on reliable readings and consumption assumptions. Example dashboard warning uses 24% and 19 days; neither is real data or a recommended universal threshold.

Generator: monitor utility availability, generator operating/automatic state, exercise history, faults and fuel dependency where signals are available. A shared propane supply affects heating and backup power; automatic mode is not proof that a generator will start successfully.

## Freeze protection

Monitor temperatures at selected vulnerable locations, not just ambient thermostat values. Alert on low temperature, sustained trends and stale probes. Establish site-specific thresholds and locations with the owner/installer.

## Future diagnostic research

A typed property dependency graph could represent resource flows, source/consumer relationships, capacities and sensor bindings. Candidate features: generated temporal rules, conservation constraints, fault propagation, observability analysis, uncertainty propagation and recommendations for additional instrumentation. These are research directions, not MVP dependencies or established novel inventions.
