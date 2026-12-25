# Changeset: the identity role writes and reads the front door's events, the Business tab holds the member documents, and the sheet takes a role

**Date:** 25 December 2026
**Prepared by:** the agent, in Story 4.5's create step (`_bmad-output/implementation-artifacts/4-5-the-front-door-disclosure-terms-adults-only-suitability.md`, facts 3, 6 and 9)
**Status:** APPLIED 25 December 2026, under delegation (owner's instruction of 24 December 2026), awaiting the owner's ratification. Applied by Story 4.5's development at task A0: Edits 1, 2 and 3 in this tree, each by exact match; the spine's memlog line in the archive, commit 7756b27, not pushed; the checks below printed 1, 0, 1, 0, 1, 0 before and 0, 1, 0, 1, 0, 1 after, and `go test ./core` passed.

Before that: APPROVED UNDER DELEGATION (owner's instruction of 24 December 2026), awaiting the owner's ratification. Not yet applied: Story 4.5's development applies it at task A0, with its checks.
**Authority:** the owner's standing instructions of 24 December 2026 to every unattended session: a changeset a story needs is written by its create step with this status and applied by its development, and the owner ratifies or overturns it afterwards. The edits are to the architecture spine's AD-10 and to the UX contract, `EXPERIENCE.md` and `DESIGN.md`.

This file names no other business and not the owner (D-15; CCR-59).

## Why it exists

**The events.** The front door runs after sign-in and before any session, so the conversation role is not there to record it. AD-10 gives the identity role "consent records and consent keys at sign-up and the front door" (spine:142) and says nothing of events. Its last rule already allows the grant: "Every role that writes an event holds EXECUTE on the event-log append function only" (spine:146). The record foresaw it: "If it is the identity role, identity gains EXECUTE on `append_event_log`" (`_bmad-output/implementation-artifacts/deferred-work.md:262`). The same role has to know which sheets a member has passed, and a serving role reads a log only through a definer function that AD-10 names. "A grant AD-10 does not list goes to the owner" (`deferred-work.md:260`).

**The documents.** Story 4.5 has the operator edit the member terms, the privacy notice and the suitability statement "as content in the console". No row of the console's table of tabs holds them (ux:155-168).

**The sheet.** `DESIGN.md` gives the sheet's ground as `neutral-white`, a fixed colour and not a role. An operator who sets the role `bg` would change every surface that stands on it but this one, and the contrast check would not see it. Story 3.2 left the change to the story that builds the sheet (`3-2-the-checked-write-path-draft-revisions-and-the-business-page.md:677`). `bg` has the value of `neutral-white` today, so the default theme looks the same.

## Edit 1: AD-10, in the spine

**File:** `_bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md`, line 142 on 25 December 2026. The text occurs once.

Current text:

```text
consent records and consent keys at sign-up and the front door, used launch tokens
```

New text:

```text
consent records and consent keys at sign-up and the front door, the front door's events (appended; and read, for the one member's pseudonym only, through a definer function that gives the newest version of each kind), used launch tokens
```

**The reason:** the role that runs the front door records it and can tell what is left of it. It still cannot read the event log.

## Edit 2: the Business tab, in the UX contract

**File:** `_bmad-output/planning-artifacts/ux-designs/ux-mentor-scaffold-2026-09-27/EXPERIENCE.md`, line 160 on 25 December 2026. The text occurs once.

Current text:

```text
intended-purpose statement; backdrop image |
```

New text:

```text
intended-purpose statement; member terms, privacy notice and suitability statement; backdrop image |
```

**The reason:** the three are the business's own words to its members, as the intended-purpose statement is, and the member terms show that statement word for word (CCR-09).

## Edit 3: the sheet, in the design contract

**File:** `_bmad-output/planning-artifacts/ux-designs/ux-mentor-scaffold-2026-09-27/DESIGN.md`, line 118 on 25 December 2026. The text occurs once.

Current text:

```text
sheet: { rounded: '12px 12px 0 0', bg: '{colors.neutral-white}',
```

New text:

```text
sheet: { rounded: '12px 12px 0 0', bg: '{colors.bg}',
```

**The reason:** the sheet follows the operator's own light ground, and the pairs the contrast check already holds against `bg` cover it.

## What the edits do not change

- The conversation role's own definer reads, any other role, and the rule that no serving role but export has SELECT on a log.
- Any table, column or retention period in Appendix C.
- The default theme: no value in `web/theme/tokens.css` moves.
- The epics and the PRD.

No other changeset of 24 or 25 December 2026 edits any of these three lines. They can be applied in any order.

## Checks for whoever applies it

From the repository root. The gate is the printed count; `grep -c` exits 1 when it prints 0.

```sh
S=_bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md
U=_bmad-output/planning-artifacts/ux-designs/ux-mentor-scaffold-2026-09-27

grep -c -F 'at sign-up and the front door, used launch tokens' "$S"
grep -c -F "the front door's events (appended; and read," "$S"
grep -c -F 'intended-purpose statement; backdrop image |' "$U/EXPERIENCE.md"
grep -c -F 'intended-purpose statement; member terms, privacy notice and suitability statement; backdrop image |' "$U/EXPERIENCE.md"
grep -c -F "bg: '{colors.neutral-white}', padding: '30px 28px 34px'" "$U/DESIGN.md"
grep -c -F "bg: '{colors.bg}', padding: '30px 28px 34px'" "$U/DESIGN.md"

# Before the edits: 1, 0, 1, 0, 1, 0.
# After the edits:  0, 1, 0, 1, 0, 1.
```

Then, from `server/`: `go test ./core` passes, since the theme's tests read `DESIGN.md`. The create step made the three edits in a scratch tree and saw these counts and that pass.

The spine's memlog (`.memlog.md` in its folder, in the archive) gains one line for edit 1, in the form of its earlier `(change)` lines. That commit is the machine account's, as Story 3.1's was, and is not pushed. After applying, this file's status line reads "APPLIED" with the date and the archive commit, "under delegation (owner's instruction of 24 December 2026), awaiting the owner's ratification", with the line above kept beneath it.

## If the owner does not ratify

- **Edit 1.** Restore the current text. The front door's events would then need another role on a surface that runs before any session, and Story 4.5's grants would come out by a migration.
- **Edit 2.** Restore the current text, and say which tab holds the three documents.
- **Edit 3.** Restore the current text. The sheet would then stay cream whatever ground an operator sets.

## Rejected

- **The conversation role records the front door.** It would then need the member row's pseudonym and the consent key at sign-up, which AD-10 gives to identity.
- **SELECT on the event log for identity.** Three versions are needed, for one pseudonym. The log holds every member's history.
- **A tab of its own for the documents.** The contract's ten tabs are fixed, and these are three fields.
- **The sheet on `bg-card` or a role of its own.** The first is darker than the cream the contract describes; the second adds a role to the theme for one component.
