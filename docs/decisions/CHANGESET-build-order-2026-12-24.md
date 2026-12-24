# Changeset: a story may start before an earlier epic is finished

**Date:** 24 December 2026
**Prepared by:** the agent, at the owner's request
**Status:** APPROVED 24 December 2026 by the owner, the one edit, as written. APPLIED in the commit that adds this file. The checks print 1 and 1.
**Original status:** PROPOSED. Not applied.
**Authority:** the owner's approval. "Changes to governing documents are prepared as changesets for the owner, never edited by an agent" (FR-91). The one edit is to `epics.md`.

This file names no other business and not the owner (D-15; CCR-59).

## Why it exists

The Order line of `epics.md` reads as a bar on starting: Epic 3 before anything of Epic 4, Epic 4 before anything of Epic 5. Read that way, one story is developed at a time until Epic 7, although several later stories build on nothing that is still unbuilt.

The unattended build runs each story's steps as separate sessions and can run several stories at once. On 24 December 2026 the owner asked for the stories to run side by side wherever their dependencies allow, and approved this change to the Order line so that the governing text and the build agree.

Each story's "Given" line and its cross-references were read for what the story builds on. Seven stories can start earlier than the Order line, read as a bar, allows:

| Story | Builds on | Today it waits for |
|---|---|---|
| 3.1 The lexicon and claims checks | the lexicon lists in the pack (2.6, done) | Story 2.11 |
| 3.3 The build identity and the content-only guard | the conformance workflow (1.6, done) | Stories 2.11, 3.1 and 3.2 |
| 4.1 The terms of every vendor and processor | the checked write path (3.2) | the rest of Epic 3 |
| 4.7 The jurisdiction gate | 4.6, and the operator's additions (3.8) | no change in what it needs; named because 3.8 is now outside its own line |
| 5.1 The session and voice protocols | an empty `protocol/` directory | Epics 3 and 4 |
| 5.3 The Anthropic model adapter | the `Model` port (2.1, done) and the terms record (4.1) | the rest of Epic 4, and 5.1 and 5.2 |
| 5.5 A free-ranging turn | the session (5.2), an adapter (5.4), a passed snapshot with a knowledge base and a persona (3.4, 3.6, 3.7) | no change in what it needs |

Inside one epic the same reading lets independent lines run side by side: in Epic 3 the CI line (3.3, 3.4) beside the console line (3.1, 3.2, 3.5 to 3.8); in Epic 5 the protocol and session, the model adapters, and the voice service.

**What it costs.** Stories that run side by side edit some of the same files: `ci/required-checks.tsv`, the workflow file, the console's navigation and the sprint file. Each session merges `main` into its branch before it is merged, so a collision costs a merge and a second CI run, and a wrong dependency reading costs a story that has to be brought up to date before it is developed. The stories that add a console tab (3.5 to 3.8) are kept in one line for that reason, though their text would let them run together.

**What does not change.**

- The order in which the epics are finished. No epic can finish before the one ahead of it, because each still has a story that builds on the earlier epic's last stories (4.7 on 3.8; 5.2 on 4.7 and 4.8; 5.5 on Epic 3).
- Epic 5's guard: until Story 6.11, a session opens only in a binary built with the `dev` tag. A story of Epic 5 developed early is under the same guard.
- Each story's acceptance criteria, its three steps (create, develop, code review on a different model), and every gate.
- 9 and 10 still need 4 to 6; 11 still comes after 10; 12 is still last and waits on the owner.

## Edit 1 — the epics

**File:** `_bmad-output/planning-artifacts/epics.md`, the Order line that closes the Epic List.

**OUTCOME: APPROVED AND APPLIED, as written.**

Current text:

```text
**Order:** 1 → 2 → 3 → 4 → 5 → 6, then 7 and 8 in either order, then 9 and 10 (both need 4 to 6). 11 comes after 10, because its walk drives commands Epics 3, 5, 6 and 10 build. 12 is last and waits on the owner.
```

New text:

```text
**Order:** 1 → 2 → 3 → 4 → 5 → 6, then 7 and 8 in either order, then 9 and 10 (both need 4 to 6). 11 comes after 10, because its walk drives commands Epics 3, 5, 6 and 10 build. 12 is last and waits on the owner. That is the order in which the epics are finished. A story may be developed before an earlier epic is finished, and beside other stories of its own epic, once every story it builds on is done (owner, 24 December 2026; CHANGESET-build-order-2026-12-24).
```

**Reason.** The first three sentences stay word for word. The two added sentences say what the order governs and give the one condition for starting a story early. "Builds on" is each story's own acceptance text: the stories and epics its "Given" line and criteria name.

## Checks for whoever applies it

Run each from the repository root. Each must print the count shown.

| Check | Expect |
|---|---|
| `grep -c "That is the order in which the epics are finished." _bmad-output/planning-artifacts/epics.md` | 1 |
| `grep -c "12 is last and waits on the owner. That is the order" _bmad-output/planning-artifacts/epics.md` | 1 |

After applying: the boundary gate and the secret scan run over the tree and the pushed range, and both pass.

## And, outside the governing text

- `sprint-status.yaml` carries the epic order in a comment. One comment line is added under it, pointing here. The file's `last_updated` is left alone, because every story's step edits it.
- Which stories wait for which is a list the build's runner reads. It is kept with the runner, outside this repository, so an operator's copy never carries it. This changeset is the record of what that list may do.

## Rejected

- **Leaving the line and reordering the build anyway.** The build would then depart from a governing document without the document saying so.
- **Listing every story's dependencies in `epics.md`.** Each story's "Given" line already states them; a second list would drift from the first.
- **Dropping the epic order.** It is still true of how the epics finish, and 9 to 12 depend on it as written.
