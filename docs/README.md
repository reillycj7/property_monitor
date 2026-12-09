# Residential Infrastructure Monitoring

Working documentation — December 9, 2026

**Concept:** Datadog for your house: turnkey, local-first monitoring and diagnostics for the physical infrastructure of homes, initially seasonal and rural properties.

These documents consolidate our planning discussions. They are working engineering and business notes, not a final specification, verified market study, electrical installation guide, or legal opinion. Prices are historical estimates; dashboard readings are simulated.

## Documents

| File | Purpose |
|---|---|
| [01-product.md](01-product.md) | Vision, customers, requirements and scope |
| [02-architecture.md](02-architecture.md) | Software architecture and data contracts |
| [03-equipment.md](03-equipment.md) | Equipment models and diagnostic rules |
| [04-hardware.md](04-hardware.md) | Bench setup, sourcing, qualification and BOM |
| [05-cabin-pilot.md](05-cabin-pilot.md) | Vermont reference property and deployment plan |
| [06-dashboard.md](06-dashboard.md) | MVP and commercial dashboard specifications |
| [07-roadmap.md](07-roadmap.md) | Implementation milestones and validation gates |
| [08-business.md](08-business.md) | Business model, market landscape and economics |
| [09-ip.md](09-ip.md) | IP strategy and preliminary prior-art register |
| [10-decisions.md](10-decisions.md) | Decision log, risks and outstanding questions |

## Current starting point

Build a small, complete software vertical slice with existing IKEA power-monitoring outlets connected to Home Assistant. ThirdReality Gen3 outlets are a candidate for additional bench devices. Add native Shelly support later. No specialized sensor purchases are required to begin.

## Status vocabulary

- **Decided:** direction agreed in discussion, not necessarily implemented.
- **Proposed:** candidate implementation or business hypothesis.
- **Verify:** missing evidence or qualification required before relying on it.
- **Deferred:** outside initial milestone.

The Notion Product HQ is the existing planning workspace; this Markdown bundle is a separate snapshot suitable for a private repository. It does not modify Notion or create a GitHub repository.
