# Vermont cabin — reference deployment

## Known property context

Family cabin in Stowe, Vermont; intermittently occupied. Existing Nest thermostats and Ring cameras through Google Home. The owners have expressed interest in infrastructure rather than general home automation.

- Septic effluent pump pushes wastewater to the leach field; failure could threaten the finished basement.
- Outdoor buried cistern supplied by a natural spring and a drilled well. Owners prefer spring water and manually enable the well when the spring stops producing sufficient water.
- Sump pump, propane supply (the property's only gas supply), automatic backup generator, and localized water-line temperatures are additional monitoring targets.

Exact circuit details, equipment models, cistern capacity, access and sensing interfaces remain unverified. Do not treat simulated dashboard data as site survey results.

## First three requirements

| Priority | Need | Proposed approach |
|---|---|---|
| 1 | Know whether septic pump is operating | Qualified electrical monitoring, cycle history, optional independent high-water signal |
| 2 | Know cistern level remotely | Qualified potable-water-compatible level sensor, calibration and level trends |
| 3 | Understand well pump and float/safety status | Observe electrical operation and existing control/alarm signals; no automated control in MVP |

## Site survey checklist

- Record equipment make/model, voltage, phase, current, breaker and wiring/access conditions; have qualified professionals evaluate electrical work.
- Identify existing septic/sump alarms and independent protections, test procedures and installer contacts.
- Document cistern geometry, volume, accessible openings, depth range, venting, water contact requirements, frost conditions and overflow paths.
- Trace spring inflow, well inflow, household outlet and any drains; identify whether flow meters are feasible.
- Document how well enablement, float controls and protection are currently implemented.
- Identify propane tank gauge and compatible non-invasive monitoring options; verify generator telemetry interfaces and exercise schedule.
- Locate vulnerable pipes, unheated spaces and suitable temperature-probe positions.
- Survey Wi-Fi/Zigbee coverage, gateway location, utility outages, internet reliability, existing UPS and possible cellular coverage.
- Confirm alert recipients, escalation expectations, acceptable installation effort and maintenance responsibility.

## Deployment sequence

1. Validate the software vertical slice and bench loads before visiting the site.
2. Complete site survey and establish qualified monitoring hardware and installation plan.
3. Deploy read-only monitoring for one pump alongside existing controls; compare against observed operation.
4. Add cistern and well monitoring; calibrate and reconcile observations with owner behavior.
5. Establish baseline across actual occupied/unoccupied periods and varying seasonal conditions.
6. Test gateway/network loss, stale telemetry, power recovery and notification delivery without interfering with critical equipment.
7. Expand to propane, generator, sump, spring flow and temperatures only after reliability is demonstrated.

## Acceptance and safety

Use independent alarms and existing safety systems throughout. Avoid consumer switched outlets in critical circuits. No changes to mains circuits, potable water system, propane system or generator controls without qualified review. Monitor does not guarantee prevention of damage. Pilot should establish whether alerts are useful, accurate, understandable and delivered when needed. Record false alarms, missed cycles, outages, installation hours, maintenance needs and owner feedback.
