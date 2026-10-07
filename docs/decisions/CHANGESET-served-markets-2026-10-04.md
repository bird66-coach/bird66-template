# Changeset: the served markets are configuration, not an overlay

**Date:** 4 October 2026
**Prepared by:** the dev agent, while creating Story 2.6b (`_bmad-output/implementation-artifacts/2-6b-compose-the-pack-with-operator-overlays.md`, Ruling 1)
**Status:** APPLIED 5 October 2026 at Story 2.6b's read. Edits 1 and 2 are in the spine and `epics.md` in this tree. The checks print 1, 0, 1 and 0. Approved 5 October 2026 by the owner, at Story 2.6b's read (Ruling 1, option A).
**Original status:** PROPOSED. Not applied.
**Authority:** the owner's approval. "Any change to a governing document is prepared as a changeset for the owner and is not edited by an agent" (FR-91, prd:736). Edit 1 is to the architecture spine in this tree. Edit 2 is to `epics.md` in this tree. If the owner approves Ruling 1 option A, Story 2.6b's read applies them.

This file names no other business and not the owner (D-15; CCR-59).

## Why it exists

Story 2.6's Ruling 1 split the compose function into Story 2.6b and left one question to it: where "restrict markets" lives (dw:285). The record answers it two ways.

- **As an overlay.**
  - AD-14: "Overlays may add crisis entries, statements for uncovered markets and do-not-enter decisions, and may restrict markets and routes" (spine:175).
  - Story 3.8: "the operator sets served markets, … **Then** each is stored as an overlay" (epics:864-865).
- **As configuration.**
  - Appendix C's Configuration row schedules "markets" (prd:1328; `schedule.json:175`, table `configuration_file`).
  - Its Pack overlays row has no market field. It has only "crisis resource additions; operator crisis statements for markets the pack does not cover (text, audio reference); jurisdiction additions (never removals); routing-policy restrictions (never loosening)" (prd:1330; `schedule.json:200-209`, table `overlay_file`).
  - FR-58 lists "markets, and the crisis resource overlay" as two settings (prd:578).

The spine's adversarial review raised it as Medium 9 ("It is in Configuration (markets), yet AD-14 calls it an overlay. Pick one.", archived `reviews/review-adversarial.md:161`). Round two tracked only critical and high findings, and the alignment changeset kept "markets" in Configuration (archived `CHANGESET-prd-architecture-alignment-2026-09-27.md`, A8). So no one has ruled on it.

The schema the gate enforces already holds the answer this changeset writes down. Appendix C is the more specific text, and the owner last approved its rows on 3 October 2026 (`CHANGESET-appendix-c-2026-10-02.md`), after the spine was written. Under option A, the operator still restricts markets in the console, as FR-22 says ("The operator may add entries and restrict markets in the console", prd:335). The restriction is stored as a configuration value, and the compose function never reads it.

The other option is Ruling 1 option B: market restriction becomes a fifth overlay kind. That needs a change to Appendix C and `schedule.json`, and every schedule change is the owner's (spine:277; Story 2.4's Ruling 5 B). This file does not hold that change.

## Edit 1 — AD-14 says where the served markets live (applied only under Ruling 1, option A)

**File:** `_bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md`, AD-14's Rule (`:175`).

**Current text, the Rule's second-last sentence:**

> Overlays may add crisis entries, statements for uncovered markets and do-not-enter decisions, and may restrict markets and routes.

**New text:**

> Overlays may add crisis entries, statements for uncovered markets and do-not-enter decisions, and may restrict routes. The served markets are configuration (Appendix C), never an overlay: the operator restricts markets there, and the compose function reads no market.

## Edit 2 — Story 3.8 stores the served markets as configuration (applied only under Ruling 1, option A)

**File:** `_bmad-output/planning-artifacts/epics.md`, Story 3.8 (`:865`).

**Current text:**

> **Then** each is stored as an overlay and passed through the `core` compose function, which refuses deleting or blanking a served market's crisis entry, altering a pack statement's text, or removing or weakening a pack do-not-enter (FR-22, FR-53; AD-14)

**New text:**

> **Then** the served markets are stored as configuration (Appendix C), and each other change is stored as an overlay and passed through the `core` compose function, which refuses deleting or blanking a pack crisis entry, altering a pack statement's text, or removing or weakening a pack do-not-enter (FR-22, FR-53; AD-14)

The words "a served market's crisis entry" become "a pack crisis entry". The compose function reads no market, so it protects every pack entry (AD-14: "removes, blanks or weakens a pack entry"; epics:673). Whether a served market lacks an entry is checked by the crisis locale gate (Story 6.6: "it fails when a served market has no entry", epics:1331).

## Checks after applying

`grep -c` exits 1 when it prints `0`; read the number, not the exit status.

- **Edit 1:** `grep -c 'the compose function reads no market' <spine>` prints `1`, and `grep -c 'may restrict markets and routes' <spine>` prints `0`.
- **Edit 2:** `grep -c 'the served markets are stored as configuration (Appendix C)' _bmad-output/planning-artifacts/epics.md` prints `1`, and `grep -c "each is stored as an overlay and passed through" _bmad-output/planning-artifacts/epics.md` prints `0`.
- **Not approved:** each first count prints `0` and each second prints `1`, as they do today.

## Not in this changeset

- The spine's frontmatter `companions:` list does not name this file. The earlier pack-composition and pack-split changesets did not add themselves there either.
- Story 6.2 says its overlay restrictions come from "Story 3.8" (epics:1262), but Story 3.8's **When** line takes no routing restriction. That gap is recorded in Story 2.6b's Owed section, and is left to Story 3.8's creation.
