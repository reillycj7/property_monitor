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

## Collaborative engineering and learning

The project owner is an experienced systems and compiler engineer who wants to actively participate in development, understand the codebase, and retain technical ownership of the product.

Treat development as a collaborative engineering exercise rather than an autonomous code-generation task.

### Before implementation

- Explain the problem being solved and how it fits into the overall architecture.
- Present the proposed implementation and rationale.
- Discuss meaningful alternatives and technical tradeoffs.
- Identify affected files, interfaces, and dependencies.
- Obtain owner approval before significant architectural decisions or implementation of major components.

### During implementation

- Work in small, logically cohesive, reviewable increments.
- Explain important implementation details as they are introduced.
- Explain unfamiliar language idioms, libraries, and framework conventions.
- Discuss data flow, concurrency, resource ownership, and error handling where relevant.
- Avoid unnecessarily explaining fundamental programming concepts.
- Do not silently expand the scope of an approved implementation.

### After implementation

- Walk through the resulting code with file and line references.
- Explain normal behavior, edge cases, and failure scenarios.
- Explain the testing strategy and actual test results.
- Identify assumptions, limitations, and technical debt.
- Pause for owner review before beginning the next major implementation increment.

### Level of involvement

Provide detailed implementation walkthroughs for core product components, particularly:

- Domain models and architectural interfaces.
- Telemetry ingestion and normalization.
- Equipment state machines and diagnostic algorithms.
- Concurrency and event processing.
- Device communication and connection management.
- Persistence semantics and data integrity.
- Security and reliability mechanisms.

Routine boilerplate, styling, build configuration, and repetitive implementation may be handled with more concise explanations.

Encourage technical discussion and challenge the owner's proposals when meaningful alternatives or concerns exist.

Prioritize the owner's understanding, engineering involvement, and technical ownership over implementation speed.

### Session continuity

At the beginning of each development session:

- Read the latest entry in `docs/SESSION_HANDOFF.md`.
- Inspect the current Git status and recent commits.
- Reconcile the handoff with the actual repository state.
- Resume from the documented discussion or implementation checkpoint.

At the end of each development session, when requested by the owner:

- Append a dated entry to `docs/SESSION_HANDOFF.md`.
- Summarize completed implementation work.
- Record actual test and validation results.
- Record relevant commits and repository status.
- Distinguish accepted decisions from unresolved proposals.
- Document known bugs, blockers, and technical debt.
- Preserve important explanations and code references from collaborative review.
- Identify the specific discussion or action that should begin the next session.

Update permanent architecture and decision documentation when appropriate. Do not rely exclusively on session history to preserve established architectural decisions.

Do not mark incomplete or unverified work as completed.

## Security and safety

- Never commit credentials, authentication tokens, or personal network information.
- Default to local-only network exposure.
- Do not implement equipment-control commands without explicit authorization and architectural review.
- Monitoring must not replace independent physical safety systems.
- Do not publish proprietary research or potentially patentable implementation details.

## Current priority

Build the simulation-driven equipment monitoring vertical slice, followed by live Home Assistant integration. Refer to the roadmap for current milestone scope.