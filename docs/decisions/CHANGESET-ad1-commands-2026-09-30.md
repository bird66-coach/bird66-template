# Changeset: whether a command may import `core`

**Date:** 30 September 2026
**Prepared by:** the dev agent, while creating Story 2.1 (`_bmad-output/implementation-artifacts/2-1-the-hexagonal-layout-the-three-ports-and-the-seam-check.md`, Ruling 4)
**Status:** APPLIED 30 September 2026 by Story 2.1's task G4. Edit 1 is in the spine in this tree; both checks print `1`. The spine's `updated` date and companions list carry it. Approved 30 September 2026 by the owner, at Story 2.1's read (Ruling 4, option A): Edit 1.
**Original status:** PROPOSED. Not applied.
**Authority:** the owner's approval. The spine is governing, and it says of its own diagram: "No arrow may be added without amending AD-1" (spine:72). Story 2.1's task G4 applies the edit if approved, to the spine in this tree.

This file names no other business and not the owner (D-15; CCR-59).

## Why it exists

Story 2.1 rebuilds the seam check to assert AD-1's dependency diagram (spine:47-70). That makes the diagram binding on every build for the first time. The diagram and AD-1's rule text do not say the same thing about commands.

- **The diagram** draws one command node, labelled `cmd/instance`, with arrows to `config`, `transport`, `app`, `adapters`, `storage`, `identity` and `infra` (spine:49-55). It has no arrow from `cmd` to `core`.
- **AD-1's rule:** "every policy decision the PRD names, including composing the pack with the operator's overlays, is a `core` function that both the session path and CI call" (spine:78). CI runs commands under `cmd/`.
- **The Structural Seed** lists commands beside the instance: `cmd/migrate/` and `cmd/{seamcheck,denyscan,schemagate,…}/` (spine:360-361). The diagram does not say whether its `cmd` node binds them.

No command imports `core` today. One later command certainly will: the copy-check command that "runs the `core` lexicon and claims checks" (epics:1913). The CI lexicon check (epics:737), the judge's validation command (epics:1467) and the gate commands are likely.

Story 2.1's Ruling 4 decides between two options:
- **Option A:** the diagram gains the arrow AD-1's rule already implies. This is Edit 1.
- **Option B:** the diagram stays as drawn, and each story whose command calls `core` brings its own changeset.

Edit 1 adds no other arrow. `identity → core`, `transport → core`, `infra → core` and `app → identity` are not in it; each waits for the story that needs it.

## Edit 1 — the diagram gains `cmd → core`, and says which commands it binds (applied only under Ruling 4, option A)

**File:** `_bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md`, the diagram under "Invariants & Rules" (`:49-55`) and the paragraph after it (`:72`).

**Current text, the diagram's command arrows:**

> ```
>   cmd[cmd/instance] --> config
>   cmd --> transport
>   cmd --> app
>   cmd --> adapters
>   cmd --> storage
>   cmd --> identity
>   cmd --> infra
> ```

**New text:**

> ```
>   cmd[cmd/instance] --> config
>   cmd --> transport
>   cmd --> app
>   cmd --> adapters
>   cmd --> storage
>   cmd --> identity
>   cmd --> infra
>   cmd --> core
> ```

**Current text, the paragraph after the diagram:**

> No arrow may be added without amending AD-1. `core` and `config` have no outgoing arrow; every other package receives configuration values from `cmd`, never the `config` package.

**New text:**

> No arrow may be added without amending AD-1. Every command under `cmd/` is bound by the `cmd` node's arrows. `core` and `config` have no outgoing arrow; every other package receives configuration values from `cmd`, never the `config` package.

The spine's front-matter `updated` date changes to the date of applying, and its companions list gains this file.

## Checks after applying

- **Edit 1:** `grep -c '  cmd --> core' <spine>` prints `1`, and `grep -c 'Every command under' <spine>` prints `1`.
- **Not approved:** both print `0`, as they do today.
