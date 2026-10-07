# Changeset: who approves a change to the boundary gate's seed list

**Date:** 30 September 2026
**Prepared by:** the dev agent, while creating Story 1.8 (`_bmad-output/implementation-artifacts/1-8-the-boundary-gate.md`, Ruling 3)
**Status:** APPLIED 30 September 2026. Edit 1 is in the archived PRD at archive commit b4c14bb, by Story 1.8's task F1; its check prints `1`, and Edit 2's prints `0`. Approved 30 September 2026 at Story 1.8's read: Edit 1 (Ruling 3, option A). Edit 2 was rejected.
**Original status:** PROPOSED. Not applied.
**Authority:** the owner's approval. The PRD is governing: "Any change to a governing document is prepared as a changeset for the owner and is not edited by an agent" (FR-91, prd:736). Both edits are to the archived PRD. Story 1.8's task F1 applies whichever edit is approved, in its own archive commit, as CHANGESET-planning-record-2026-09-30 Edit 5 was applied.

This file names no other business and not the owner (D-15; CCR-59). Where a current text below contains the archived business's name, the name is replaced by a bracket and the rest is quoted exactly.

## Why it exists

Story 1.8 builds the boundary gate FR-81 requires. FR-81 says the gate is "Seeded with [the archived business]'s phrases and identifiers", and that the seed list "ships as salted hashes of normalised phrases and identifiers, never as cleartext" (prd:694).

When a pull request removes a seed, the diff shows only a 64-character digest. A reviewer can see that a seed went, but not which one. Each removal weakens the gate.

FR-87 already has a rule for the forbidden-dependency list: "Any row removed from the current list needs the owner's approval, as the file itself requires" (prd:719). FR-91 names that list as governing: "That includes the forbidden-dependency list, the rulings files, and the [the archived business] documents' bindings" (prd:736).

FR-91's list reads as illustrative ("That includes …"). So the seed list may already be governing under it, but the record does not say so. Story 1.8's Ruling 3 decides between three options:
- **Option A:** removal only needs approval. This is Edit 1.
- **Option B:** every change needs approval. This is Edit 2.
- **Option C:** neither edit.

Neither edit changes what the gate does.

## Edit 1 — FR-81 gains FR-87's removal rule (applied only under Ruling 3, option A)

**File:** the archived PRD, `_bmad-output/planning-artifacts/prds/prd-mentor-scaffold-2026-09-26/prd.md`, FR-81 (`:694`).

**Current text, ending:**

> … Has an allow-list, empty on the scaffold, and its own planted self-test: a planted phrase whose hash is on the list.

**New text, ending:**

> … Has an allow-list, empty on the scaffold, and its own planted self-test: a planted phrase whose hash is on the list. Any seed removed from the list needs the owner's approval, as the list itself states; a seed is added without it.

Under option A, Story 1.8 writes the same rule into the list's header.

## Edit 2 — FR-91 names the seed list (applied only under Ruling 3, option B)

**File:** the archived PRD, FR-91 (`:736`).

**Current text:**

> That includes the forbidden-dependency list, the rulings files, and the [the archived business] documents' bindings.

**New text:**

> That includes the forbidden-dependency list, the boundary gate's seed list, the rulings files, and the [the archived business] documents' bindings.

Under option B, every change to the list is a changeset. That covers an added seed and a new salt as well as a removal.

## Checks after applying

- **Edit 1:** `grep -c 'Any seed removed from the list needs the owner' <archived prd.md>` prints `1`.
- **Edit 2:** `grep -c "forbidden-dependency list, the boundary gate's seed list, the rulings files" <archived prd.md>` prints `1`.
- **The edit not approved:** its phrase prints `0`. Under option C, both print `0`. Both print `0` today.
