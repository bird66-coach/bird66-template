# Changeset: the event log records the recipients sheet and the special-category consent

**Date:** 25 December 2026
**Prepared by:** the agent, in Story 4.8's create step (`_bmad-output/implementation-artifacts/4-8-who-sees-your-words-special-category-consent-and-a-complete-front-door.md`, delegated ruling 4)
**Status:** APPROVED UNDER DELEGATION (owner's instruction of 24 December 2026), awaiting the owner's ratification. Not yet applied: Story 4.8's development applies it at task A0, with its checks.
**Authority:** the owner's standing instructions of 24 December 2026 to every unattended session: a changeset a story needs is written by its create step with this status and applied by its development, and the owner ratifies or overturns it afterwards. The edits are to Appendix C of the archived PRD and to `server/storage/schema/sql/schedule.json`, its machine-readable copy.

This file names no other business and not the owner (D-15; CCR-59).

## Why it exists

Story 4.8 has the member told who receives what they say, and wants "the versions the member accepted" served back to them, and no session without "recipients" (epics:1075-1076). The UX contract has each sheet record "its event before the next shows" (ux:45). Appendix C's list of event types has none for that sheet (prd:1318).

The special-category consent is a consent record by the story's own text, and Appendix C has that (prd:1321). But a consent record hangs on a key that is destroyed at its retention date, while the person may still be a member (Story 4.5's delegated ruling 6). A session's start that read the consent through its key would one day find none. Member terms have the same trouble, and Story 4.5 answers it with a `terms` event beside the consent record. This does the same for the consent.

"Every change to the schedule file is a change to this architecture, and needs the owner's approval" (spine:277). The phrase is reworded and none is added: the Event log row keeps its nine phrases, which `TestTheRealScheduleIsValid` counts (`server/storage/schedule/real_test.go`). No table, column or constraint changes. `event_type` holds any short token, so no migration is needed for the words.

## Edit 1: Appendix C, in the archive

**File:** `$ARCH/_bmad-output/planning-artifacts/prds/prd-mentor-scaffold-2026-09-26/prd.md`, the Event log row (prd:1318). Each text occurs once in the file.

Current text:

```text
event type (disclosure, terms, attestation, session start and end,
```

New text:

```text
event type (disclosure, terms, attestation, recipients shown, special-category consent, session start and end,
```

Current text:

```text
CCR-01 to CCR-04, CCR-08, CCR-26, CCR-31 |
```

New text:

```text
CCR-01 to CCR-04, CCR-08, CCR-26, CCR-31, CCR-38, CCR-39 |
```

**The reason:** the row then names the two events the front door writes, and the two requirements that permit them.

## Edit 2: the schedule file, in this tree

**File:** `server/storage/schema/sql/schedule.json`.

Current text, twice (the Event log row, and the `event_type` column of `event_log`; lines 74 and 546 on 25 December 2026):

```text
event type (disclosure, terms, attestation, session start and end,
```

New text, in both:

```text
event type (disclosure, terms, attestation, recipients shown, special-category consent, session start and end,
```

Current text, once (the row's `permitted_by`, line 82):

```text
"permitted_by": "CCR-01 to CCR-04, CCR-08, CCR-26, CCR-31"
```

New text:

```text
"permitted_by": "CCR-01 to CCR-04, CCR-08, CCR-26, CCR-31, CCR-38, CCR-39"
```

**The reason:** the file is the copy of Appendix C, phrase for phrase.

## What the edits do not change

- Any table, column, type, nullability, constraint or grant.
- The spine. AD-10, as Story 4.5's changeset has it, already lets the identity role append the front door's events and read the newest version of each kind for one member.
- The consent record. It is still written, under its own pseudonym and key.
- The epics and the requirements file.

It touches no text that another changeset of 24 or 25 December 2026 edits. They can be applied in any order.

## Checks for whoever applies it

From the repository root. The gate is the printed count; `grep -c` exits 1 when it prints 0.

```sh
J=server/storage/schema/sql/schedule.json
P="$(git config --get scaffold.archive)/_bmad-output/planning-artifacts/prds/prd-mentor-scaffold-2026-09-26/prd.md"
O='event type (disclosure, terms, attestation, session start and end,'
N='event type (disclosure, terms, attestation, recipients shown, special-category consent, session start and end,'

# Before the edits: 2, 0, 1, 0, 0, 0.
grep -c -F "$O" "$J"
grep -c -F "$N" "$J"
grep -c -F "$O" "$P"
grep -c -F "$N" "$P"
grep -c -F 'CCR-26, CCR-31, CCR-38, CCR-39"' "$J"
grep -c -F 'CCR-26, CCR-31, CCR-38, CCR-39 |' "$P"

# After the edits: 0, 2, 0, 1, 1, 1.
```

Then, from `server/`: `go test ./storage/schedule ./storage/schemagate ./storage/schema ./cmd/seamcheck` passes. The create step made Edit 2 in a scratch tree and these passed, with a database.

The archive's commit carries the machine account's identity, as Story 3.1's did, and is not pushed. After applying, this file's status line reads "APPLIED" with the date and the archive commit, "under delegation (owner's instruction of 24 December 2026), awaiting the owner's ratification", with the line above kept beneath it.

## If the owner does not ratify

Restore the current texts. The story's code would then write two kinds of event that the schedule does not name. To take them out, both would be recorded as consent records alone and read through their keys. That needs a migration, for one more kind and for a function that reads them, and a changed rule in `core`; and each member is asked again when their key reaches its retention date.

## Rejected

- **The recipients as a kind of consent record.** Appendix C leaves the kinds open, so no changeset would be needed. But being told who receives your words is not consent to it, and a record that calls it so would mislead whoever reads it later.
- **The consent read through its key alone.** The key goes at its date. It is also tied to the address and not to the account, so somebody who deleted their account and signed up again would find the old consent standing.
- **No record of the recipients sheet.** The story's text asks for the version the member accepted.
