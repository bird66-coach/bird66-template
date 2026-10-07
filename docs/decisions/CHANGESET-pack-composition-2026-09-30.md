# Changeset: where the pack and the operator's overlays are composed

**Date:** 30 September 2026
**Prepared by:** the dev agent, while creating Story 2.1 (`_bmad-output/implementation-artifacts/2-1-the-hexagonal-layout-the-three-ports-and-the-seam-check.md`, Ruling 3)
**Status:** APPLIED 30 September 2026 by Story 2.1's task G3. Edits 1 and 2 are in the archived PRD and its addendum at archive commit 531cf36; Edit 3 is in `epics.md` in this tree. Each edit's first check prints `1` and its second `0`. Approved 30 September 2026 by the owner, at Story 2.1's read (Ruling 3, option A): Edits 1 to 3.
**Original status:** PROPOSED. Not applied.
**Authority:** the owner's approval. The PRD is governing: "Any change to a governing document is prepared as a changeset for the owner and is not edited by an agent" (FR-91, prd:736). Edits 1 and 2 are to archived files: the PRD and its addendum. Edit 3 is to `epics.md` in this tree. Story 2.1's task G3 applies them if approved.

This file names no other business and not the owner (D-15; CCR-59).

## Why it exists

Story 2.1 declares the `PackLoader` port. Two governing texts say different things about what a pack loader does.

- FR-12: "Operator edits (FR-22, FR-53) are stored as operator overlays on the pack. They never modify the signed pack, and the loader composes the two at load" (prd:267).
- AD-14: "A `core` function composes the verified pack with the served snapshot's overlays, and recomposes whenever a new snapshot is served" (spine:171). AD-1 lists "composing the pack with the operator's overlays" among the `core` functions (spine:78). AD-15 gives the loader verification only: it "verifies at start, makes no network call and reads no expiry" (spine:177).

The spine was approved on 27 September 2026, after the PRD. Its finalize review raised this point as finding H-7 (archived `reviews/review-rubric.md:107`) and closed it in the spine's favour: "AD-14 makes composition a `core` function. AD-15 only verifies. AD-1 lists composition in core." (archived `reviews/review-round-2.md:48`). Deciding whether an overlay weakens the pack is a policy decision, and AD-1 puts every policy decision in `core`. Story 2.6's acceptance text follows the spine: "a pure `core` function composes the pack with a set of operator overlays" (epics:659).

FR-12's sentence was not changed when the spine was approved. The PRD's addendum carries the same wording in its notes for the architecture: "Operator overlays are revisions (D-7) composed at load" (addendum:126). The requirements summary in `epics.md` has it too: "Operator edits are overlays composed at load" (epics:54). Story 2.1's Ruling 3 decides between three options:
- **Option A:** align FR-12, the addendum and the summary line with AD-14. These are Edits 1 to 3.
- **Option B:** the loader composes, as FR-12 says. That needs a changeset to the spine, which this file does not hold.
- **Option C:** leave both texts.

No edit changes behaviour. They make the PRD, its addendum and the summary line say what the spine and Story 2.6 already say.

## Edit 1 — FR-12 says where composition happens (applied only under Ruling 3, option A)

**File:** the archived PRD, `_bmad-output/planning-artifacts/prds/prd-mentor-scaffold-2026-09-26/prd.md`, FR-12 (`:267`).

**Current text:**

> - Operator edits (FR-22, FR-53) are stored as operator overlays on the pack. They never modify the signed pack, and the loader composes the two at load.

**New text:**

> - Operator edits (FR-22, FR-53) are stored as operator overlays on the pack. They never modify the signed pack. The loader verifies the pack and composes nothing; a `core` function composes the two when the pack is loaded and whenever a new snapshot is served (AD-14).

## Edit 2 — the addendum says the same (applied only under Ruling 3, option A)

**File:** the archived PRD's addendum, `_bmad-output/planning-artifacts/prds/prd-mentor-scaffold-2026-09-26/addendum.md`, §3 (`:126`).

**Current text:**

> - **The pack loader:** the supplier's public key is pinned in the repository. Operator overlays are revisions (D-7) composed at load.

**New text:**

> - **The pack loader:** the supplier's public key is pinned in the repository. Operator overlays are revisions (D-7), composed with the pack by a `core` function (AD-14).

## Edit 3 — the requirements summary in `epics.md` says the same (applied only under Ruling 3, option A)

**File:** `_bmad-output/planning-artifacts/epics.md`, the requirements inventory's FR-12 line (`:54`).

**Current text, ending:**

> … Operator edits are overlays composed at load and never modify the pack.

**New text, ending:**

> … Operator edits are overlays, composed with the pack by a `core` function, and never modify the pack.

## Checks after applying

- **Edit 1:** `grep -c 'The loader verifies the pack and composes nothing' <archived prd.md>` prints `1`, and `grep -c 'the loader composes the two at load' <archived prd.md>` prints `0`.
- **Edit 2:** `grep -c 'composed with the pack by a' <archived addendum.md>` prints `1`, and `grep -c 'revisions (D-7) composed at load' <archived addendum.md>` prints `0`.
- **Edit 3:** `grep -c 'overlays, composed with the pack by a' _bmad-output/planning-artifacts/epics.md` prints `1`, and `grep -c 'overlays composed at load' _bmad-output/planning-artifacts/epics.md` prints `0`.
- **Not approved:** each first count prints `0` and each second prints `1`, as they do today.
