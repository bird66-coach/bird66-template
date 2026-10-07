# Changeset: split the compose function out of Story 2.6

**Date:** 4 October 2026
**Prepared by:** the dev agent, while creating Story 2.6 (`_bmad-output/implementation-artifacts/2-6-the-signed-supplier-pack-and-its-offline-verifier.md`, Ruling 1)
**Status:** APPLIED 4 October 2026 at Story 2.6's read. Edits 1 and 2 are in `epics.md` in this tree, and the 2.6b row is in `sprint-status.yaml`. The checks print 1, 0, 1 and 0. Approved 4 October 2026 by the owner, at Story 2.6's read (Ruling 1, option A).
**Original status:** PROPOSED. Not applied.
**Authority:** the owner's approval. "Any change to a governing document is prepared as a changeset for the owner and is not edited by an agent" (FR-91, prd:736). Both edits are to `epics.md` in this tree. If the owner approves Ruling 1 option A, Story 2.6's read applies them.

This file names no other business and not the owner (D-15; CCR-59).

## Why it exists

The readiness report flagged Story 2.6 for a split: "2.6 (the pack format, loader, compose function, signing command and first DRAFT content). Suggested split: format, loader and verification; then compose; then the signing command" (IRR:338-339). It left the decision to create-story time: "Split any story whose regenerated file exceeds one agent's working context, keeping the split in dependency order" (IRR:346).

Regenerated against 392d67c, Story 2.6 builds the pack format, the loader, the signing command, the first typed store, a readiness change, the eleventh required check with the first proof that a single test ran, and the DRAFT content. The compose function is a pure `core` function that reads the pack's types and nothing else. It splits cleanly after them.

The readiness report's order puts the signing command last. This changeset keeps it in 2.6. Without it, no signed pack can be put in the tree, so the instance would stay not ready until the third story.

No edit changes what is built. Edit 1 moves one acceptance line to a new story, word for word, and gives that story the statement and the Given and When lines every story has. Edit 2 points Story 3.8 at that story.

## Edit 1 — Story 2.6 loses its compose line, and Story 2.6b holds it

**File:** `_bmad-output/planning-artifacts/epics.md`, Story 2.6 (`:645-662`).

**Current text, line `:659`:**

> **And** a pure `core` function composes the pack with a set of operator overlays and refuses any overlay that removes, blanks or weakens a pack entry, alters a pack statement's text, removes a do-not-enter, or loosens the routing policy; with no overlays it returns the pack unchanged (AD-14; FR-12, FR-22, FR-53)

**New text:** the line is removed from Story 2.6, and this story is inserted after Story 2.6's last line (`:662`) and before `### Story 2.7` (`:664`):

> ### Story 2.6b: Compose the pack with operator overlays
>
> As an operator,
> I want my additions to the supplier's pack composed with it by one function that refuses anything that weakens it,
> So that nothing I add can remove a crisis entry, change a crisis statement or reopen a market the pack closes.
>
> **Acceptance Criteria:**
>
> **Given** the verified pack's typed tables from Story 2.6
> **When** a set of operator overlays is composed with it
> **Then** a pure `core` function composes the pack with a set of operator overlays and refuses any overlay that removes, blanks or weakens a pack entry, alters a pack statement's text, removes a do-not-enter, or loosens the routing policy; with no overlays it returns the pack unchanged (AD-14; FR-12, FR-22, FR-53)

The acceptance line is moved word for word, with **Then** in place of **And**. The story statement and the **Given**/**When** lines are new, since a story needs them; they add no requirement.

## Edit 2 — Story 3.8 names the new story

**File:** `_bmad-output/planning-artifacts/epics.md`, Story 3.8 (`:852`).

**Current text:**

> **Given** the Markets and safety tab and the compose function from Story 2.6

**New text:**

> **Given** the Markets and safety tab and the compose function from Story 2.6b

## And, outside the governing text

`sprint-status.yaml` gains `2-6b-compose-the-pack-with-operator-overlays: backlog` after Story 2.6's row, with the comment "added 4 October 2026 by Story 2.6's Ruling 1".

## Checks after applying

`grep -c` exits 1 when it prints `0`; read the number, not the exit status.

- **Edit 1:** `grep -c '^### Story 2.6b: Compose the pack with operator overlays$' _bmad-output/planning-artifacts/epics.md` prints `1`, and `awk '/^### Story 2.6:/,/^### Story 2.6b:/' _bmad-output/planning-artifacts/epics.md | grep -c 'composes the pack with a set of operator overlays'` prints `0` (the line has left Story 2.6).
- **Edit 2:** `grep -c 'compose function from Story 2.6b' _bmad-output/planning-artifacts/epics.md` prints `1`, and `grep -c 'compose function from Story 2.6$' _bmad-output/planning-artifacts/epics.md` prints `0`.
- **Not approved:** Edit 1's first count prints `0` and its `awk` check finds no 2.6b heading, so it reads Story 2.6 to the end of the file and prints `1`; Edit 2's counts print `0` and `1`, as they do today.
