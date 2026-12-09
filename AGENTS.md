# Property Monitor — Engineering Instructions

## Project

A local-first residential infrastructure observability platform. The product monitors physical equipment, detects operating behavior, and provides actionable diagnostics.

Working product vision: Datadog for your house.

## Reference documentation

- `docs/01-product.md` — Product requirements
- `docs/02-architecture.md` — Technical architecture
- `docs/03-equipment.md` — Equipment domain models
- `docs/06-dashboard.md` — Dashboard requirements
- `docs/07-roadmap.md` — Development milestones
- `docs/10-decisions.md` — Architectural decisions and open questions
- `docs/PROJECT_HANDOFF.md` — Initial implementation scope

Consult relevant documentation before making significant changes.

## Engineering principles

- Prefer simple, idiomatic, maintainable implementations.
- Use Go, SQLite, React, and TypeScript unless a documented decision supersedes this stack.
- Maintain a modular monolith until separation is justified.
- Keep equipment intelligence independent of hardware manufacturers and communication protocols.
- Maintain local-first operation.
- Keep equipment integrations read-only.
- Never interpret missing telemetry as zero power or healthy equipment.
- Explicitly represent uncertainty and incomplete observations.
- Avoid speculative abstractions and premature infrastructure.
- Preserve deterministic, hardware-independent testing.

## Development workflow

- Inspect existing code before implementing changes.
- Add tests alongside new functionality.
- Execute relevant tests before reporting completion.
- Report actual test results, failures, and limitations.
- Document significant architectural decisions.
- Update relevant documentation when implementation behavior changes.
- Do not introduce unrelated changes.
- Do not commit or push changes unless requested.

## Security and safety

- Never commit credentials, authentication tokens, or personal network information.
- Default to local-only network exposure.
- Do not implement equipment-control commands without explicit authorization and architectural review.
- Monitoring must not replace independent physical safety systems.
- Do not publish proprietary research or potentially patentable implementation details.

## Current priority

Build the simulation-driven equipment monitoring vertical slice, followed by live Home Assistant integration. Refer to the roadmap for current milestone scope.