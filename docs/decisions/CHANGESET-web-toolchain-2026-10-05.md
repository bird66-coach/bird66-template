# Changeset: the web build's toolchain in the Stack table

**Date:** 5 October 2026
**Prepared by:** the dev agent, while creating Story 2.7 (`_bmad-output/implementation-artifacts/2-7-the-web-codebase-and-the-default-theme.md`, "For the owner's read" (b))
**Status:** APPLIED 5 October 2026 at Story 2.7's read. Approved 5 October 2026 by the owner. Edit 1 is in the spine in this tree; the checks print 1 and 1.
**Original status:** PROPOSED. Not applied.
**Authority:** the owner's approval. "Any change to a governing document is prepared as a changeset for the owner and is not edited by an agent" (FR-91, prd:736). The one edit is to the architecture spine in this tree.

This file names no other business and not the owner (D-15; CCR-59).

## Why it exists

AD-28 pins everything built: "Go modules by `go.sum`, web packages by lockfile" (spine:264). The Stack table pins Go's toolchain (spine:290) and four web packages: Svelte, Vite, TypeScript and vite-plugin-pwa (spine:313-316). It pins no Node version, though the web build runs on Node, and Story 2.7's staleness check compares a Linux build with the committed copy, so the toolchain decides the bytes.

The spine's version review checked two more web tools and recorded them, but they never entered the table:
- "Vite 8.3.1 and @sveltejs/vite-plugin-svelte 7.3.1 are consistent: the plugin's peers are vite ^8 and svelte ^5.46.4" (archived `reviews/review-versions.md:39`).
- "The latest svelte-check (4.7.6, 13 Aug 2026) has the peer `typescript: ^5.0.0 || ^6.0.0`" (archived `reviews/review-versions.md:49`). The table's TypeScript row already rests on it: "6.0.3 (svelte-check does not yet support 7)" (spine:315).

Story 2.7 pins all three: Node by `web/.node-version`, the two packages by the lockfile. This edit records them where the toolchain is read. Without it the lockfile still pins the packages (AD-28 is met either way), and the table stays silent on Node.

## Edit 1 — three Stack rows

**File:** `_bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md`, the Stack table.

**After `:316`** (`| vite-plugin-pwa | 1.3.0 |`), insert:

```markdown
| @sveltejs/vite-plugin-svelte | 7.3.1 |
| svelte-check | 4.7.6 |
| Node.js (web build only) | 24.21.0, with its bundled npm; the lockfile is npm's |
```

## Checks after applying

From the repository root:

```bash
grep -c "^| Node.js (web build only) | 24.21.0" _bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md
grep -c "^| svelte-check | 4.7.6 |" _bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md
```

Expected: 1 and 1.

## What this does not change

- No AD's rule. AD-28's text is unchanged.
- The Vite row stays 8.3.1, although 8.3.2 is published; moving it is its own change.
- Node 26 becomes the active LTS on 28 October 2026. Moving to it is a later edit to this row and to `web/.node-version`, with a rebuild.
