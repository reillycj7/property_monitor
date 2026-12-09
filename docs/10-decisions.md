# Decisions, open questions and risk register

## Decision log

| Decision | Status / rationale |
|---|---|
| Equipment observability rather than generic automation | Decided; homeowner value is physical system health |
| Read-only MVP | Decided; no automated safety shutoff, independent protections retained |
| Begin with existing IKEA outlets and HA | Decided; zero new hardware required |
| ThirdReality Gen3 for additional bench/household outlets | Candidate; user asked about suitability, not confirmed purchase |
| Native Shelly integration later | Proposed; useful reference ecosystem, avoid lock-in |
| Hardware-independent normalized channels | Decided direction; support multiple integrations |
| Go/SQLite/React modular monolith | Proposed stack; not implemented or locked |
| MQTT optional at first | Decided direction; HA WebSocket may be sufficient |
| Complete water bench | Deferred until software works |
| Klein MM325 instead of AN8008 | Wishlist choice confirmed; purchase not established |
| Vertical float switches instead of side-mounted | Preferred bench configuration |
| Non-invasive CT monitoring of critical installed pumps | Preferred production approach, requires qualification |
| Private repository and invention log | Recommended; creation not confirmed |
| Vermont cabin as first reference site | Decided direction; not yet deployed |
| Patent filing | Deferred pending specific technical innovation and professional review |
| Commodity hardware integration + subscription | Business hypothesis, not validated economics |

## Immediate open questions

1. Which IKEA model and HA integration (ZHA, Zigbee2MQTT or DIRIGERA) are actually in use? Which entities are available?
2. What are actual device reporting cadence, event latency, precision and heartbeat semantics? Can we observe short pump cycles reliably?
3. Which ThirdReality firmware and settings are accessible in the user's integration? What is the confirmed motor-load rating?
4. What thresholds distinguish running and idle for our safe bench loads? How should we handle incomplete observations?
5. Is Go/SQLite/React still the desired stack after initial repo setup?

## Risk register

| Risk | Mitigation / evidence required |
|---|---|
| Missed short pump cycles | Controlled timing tests; select appropriate hardware/reporting |
| Stale data presented as healthy | Explicit unknown states, freshness and gateway health |
| Monitoring interrupts critical equipment | Read-only design, qualified CT sensing, independent controls |
| False alerts from ordinary variations | Calibrate per equipment, validate demand context, baseline and uncertainty |
| Internet/power outage hides failure | Local buffering, remote heartbeat detection, UPS/cellular evaluation |
| Sensor/wiring failure | Qualified devices, calibration, fault detection and independent alarms |
| Potable water contamination | Suitable certified materials and installation review |
| Overly bespoke installs | Standard profiles, documented supported configurations, installer trials |
| Security and privacy | Least privilege, encrypted transport, private credentials, secure update and consent |
| Commercial compliance | Legal/certification/insurance review before sale |
| Supplier dependence | Adapter abstraction, alternate qualified sources |
| Weak willingness to pay | Paid pilots and real customer interviews |
| Patent/employer IP concerns | Private records, agreement and prior-art review with counsel |

## Source and maintenance notes

Snapshot of the conversation, including summarized earlier planning and previously discussed external research. Some historical UI widgets were not available as original artifacts, so dashboard examples are reconstructed. Prior-art and market leads are not freshly validated. New implementation details (data schema, testing checklist, acceptance and risk mitigations) are explicitly proposed elaborations rather than claims that work is completed. No Notion or GitHub changes were made in creating these files. Keep the docs versioned and update statuses when evidence arrives.
