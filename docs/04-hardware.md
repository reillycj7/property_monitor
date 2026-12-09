# Hardware strategy and bench plan

## Immediate decision

Use existing IKEA power-monitoring outlets connected to Home Assistant; confirm model (likely INSPELNING) and integration. ThirdReality Gen3 is a candidate additional outlet for ordinary apartment use and supervised beta testing. Buy additional outlets for actual household needs, not as a software prerequisite. Add a Shelly Plug US Gen4 later to test native interfaces.

| Platform | Advantages | Qualification needed |
|---|---|---|
| IKEA INSPELNING | Existing hardware, Zigbee, local HA integration | Reporting cadence and exact exposed measurements |
| ThirdReality Gen3 | Zigbee repeater, metering-only mode, configurable reporting thresholds documented for Zigbee2MQTT | Actual integration support, reporting latency, motor rating, outage behavior |
| Shelly Plug US Gen4 | Native local MQTT/RPC over Wi-Fi, manufacturer ecosystem | Motor/inductive rating, telemetry cadence and relay behavior |
| Shelly Plus Uni | Candidate analog/digital/temperature interface | Pinout, grounding, range, power supply and calibration |
| Shelly Pro EM-50 / 3EM | Candidate CT-based monitoring | Circuit compatibility, ratings and qualified installation |

ThirdReality initial test settings proposed: 1 W power rise/drop thresholds if exposed and supported; metering-only enabled; power-on behavior on for suitable bench loads; stable firmware. Check actual firmware and integration semantics; do not indiscriminately enable automatic restart for hazardous loads. Metering-only does not eliminate overload trips or relay failure. Use lamps initially; verify motor-load compatibility before pumps. Critical installed pumps should favor appropriately qualified non-invasive CT monitoring instead of inserting a consumer relay into their supply.

## Deferred water bench

Two 5-gallon buckets with approximately four gallons total fresh water, either bucket able to hold the total. Existing Kedsum 550 GPH 40 W pump is a septic proxy; Sicce Syncra Silent 1.0 16 W 251 GPH pump is a well/fill proxy. These are small bench proxies, not representative industrial loads. Secure tubing, prevent siphoning and dry running, supervise operation, use GFCI-protected supply, keep electrical connections dry/outside splash area and use drip loops. Do not conduct unattended bench trials.

Proposed sensor: generic Frdhee 0–1 m 24 V 4–20 mA pressure transmitter, 5 m cable, non-potable test water only. Candidate 220 Ω 1% 0.5 W metal-film shunt yields 0.88–4.4 V at 4–20 mA. For measured resistance R in ohms and voltage V in volts:

`I_mA = 1000 * V / R`

`depth_m = (I_mA - 4) / 16` (nominal 1 m full scale).

At 20 mA the resistor dissipates 0.088 W. Verify transmitter compliance voltage, fault current, pinout, polarity, Uni analog range and grounding before wiring. Do not assume sensor ground and DC supply negative are interchangeable. Keep any vent dry and open to atmosphere per sensor instructions. Calibrate against known water depths. Actual potable cistern needs suitable drinking-water contact certification, appropriate range, sealing and professional installation.

Float switches: passive low-voltage contacts only. Discussed ratings (0.5 A switching, 1 A carry, 220 V DC breakdown, 100 mΩ contact resistance) are ample in principle for a sensing input, not proof of immersion or contact reliability. Verify minimum switching load, NO/NC orientation and compatibility. Plus Uni active-low input wiring must follow verified manufacturer diagram; do not apply 24 V directly to digital input. Prefer removable vertical brackets over drilling below the waterline. Normally closed circuits can flag an open wire, but cannot necessarily distinguish a broken wire from an alarm. Do not use these switches as independent safety shutoffs.

## Historical deferred BOM (USD, before tax)

| Item | Qty / package | Estimate |
|---|---|---:|
| BOJACK 1% 0.5 W resistor assortment | 1 | 13.99 |
| TIEXYE waterproof DS18B20 probes | 4 | 9.99 |
| Shelly Plus Uni | 1 | 19.99 |
| ALITOVE 24 V 1 A adapter | 1 | 8.98 |
| Frdhee pressure transmitter | 1 | 35.59 |
| TUOFENG 22 AWG solid wire | kit | 16.19 |
| Otdorpatio ABS enclosure | 1 | 9.99 |
| Oimyalsi cable glands | kit | 8.39 |
| Shelly Gen4 outlets | 2 | 49.98 |
| Anndason vertical floats | 6 | 13.99 |
| Heat shrink | kit | 9.99 |
| Zip ties | kit | 3.99 |
| Klein MM325 multimeter | 1 | 34.97 |
| **Total** | | **236.03** |

The prior side-mounted float pack ($9.19) and AN8008 meter ($37.74) were removed/replaced. Full bench is deferred; immediate software hardware cost is $0 using existing outlets. This is a historical wishlist, not purchase confirmation or current pricing. Verify adapter independent safety listing, isolation and regulation; choose listed suitable supply if unverified. Verify Wago 221 compatibility with exact lead gauge/type; defer extra terminal blocks until needed. Enclosure dimensions approximately 175 × 125 × 75 mm; verify glands, cable sizes and installed ingress protection. Klein manual-ranging meter is adequate for bench DC; use within rating, correct jacks/ranges, dry conditions.

## Commercial sourcing progression

Retail components → qualified pilot kits → wholesale sourcing and standardized assembly → OEM/white-label (potential Shelly X) → custom hardware only when justified. Verify resale rights, certification of finished assemblies, labeling, installation requirements, warranty, product liability and supplier continuity. Component certification alone does not certify the assembly.
