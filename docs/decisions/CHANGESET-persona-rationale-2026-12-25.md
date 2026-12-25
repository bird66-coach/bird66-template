# Changeset: the schedule names the persona's design rationale

**Date:** 25 December 2026
**Prepared by:** the agent, in Story 3.7's create step (`_bmad-output/implementation-artifacts/3-7-write-the-persona-and-manner.md`, delegated ruling 4)
**Status:** APPLIED 25 December 2026, under delegation (owner's instruction of 24 December 2026), awaiting the owner's ratification. Applied by Story 3.7's development at task A0: Edit 1 in the archive, commit 55ae78d, not pushed; Edit 2 in this tree; the checks below printed their counts.
**Original status:** APPROVED UNDER DELEGATION (owner's instruction of 24 December 2026), awaiting the owner's ratification. Not yet applied: Story 3.7's development applies it at task A0, with its checks.
**Authority:** the owner's standing instructions of 24 December 2026 to every unattended session: a changeset a story needs is written by its create step with this status and applied by its development, and the owner ratifies or overturns it afterwards. The edits are to Appendix C of the archived PRD and to `server/storage/schema/sql/schedule.json`, its machine-readable copy.

This file names no other business and not the owner (D-15; CCR-59).

## Why it exists

FR-28 asks that "every persona revision records its design rationale (CCR-32)" (prd:368), and Appendix A maps CCR-32 to "FR-28 (persona rationale per revision)" (prd:1239). "Appendix C schedules every stored field" (prd:1009), and its Content row has "persona and manner" and no rationale (prd:1329). So the PRD asks for a field to be stored that its own schedule does not list. "Every change to the schedule file is a change to this architecture, and needs the owner's approval" (spine:277).

The phrase is reworded and none is added: the Content row keeps its nine phrases, which `TestTheRealScheduleIsValid` counts (`server/storage/schedule/real_test.go`). No table, column or migration changes. The rationale is part of the persona's file in `content_file`.

## Edit 1: Appendix C, in the archive

**File:** `$ARCH/_bmad-output/planning-artifacts/prds/prd-mentor-scaffold-2026-09-26/prd.md`, the Content row (prd:1329). Each text occurs once in the file.

Current text:

```text
labelled gate examples (operator-written synthetic text); persona and manner; intended-purpose statement
```

New text:

```text
labelled gate examples (operator-written synthetic text); persona and manner, each revision of them with its design rationale; intended-purpose statement
```

Current text:

```text
FR-11, FR-26, FR-34, FR-36 to FR-38, FR-54, FR-58; D-12; CCR-60
```

New text:

```text
FR-11, FR-26, FR-28, FR-34, FR-36 to FR-38, FR-54, FR-58; D-12; CCR-60
```

**The reason:** the row then names what FR-28 stores, and the requirement that permits it.

## Edit 2: the schedule file, in this tree

**File:** `server/storage/schema/sql/schedule.json`.

Current text, four times (the Content row, and the `path`, `body` and `sha256` columns of `content_file`; lines 158, 1029, 1044 and 1059 on 25 December 2026):

```text
"persona and manner"
```

New text, in all four:

```text
"persona and manner, each revision of them with its design rationale"
```

Current text, once (the Content row's `permitted_by`):

```text
"permitted_by": "FR-11, FR-26, FR-34, FR-36 to FR-38, FR-54, FR-58; D-12; CCR-60"
```

New text:

```text
"permitted_by": "FR-11, FR-26, FR-28, FR-34, FR-36 to FR-38, FR-54, FR-58; D-12; CCR-60"
```

**The reason:** the file is the copy of Appendix C, phrase for phrase.

## What the edits do not change

- Any table, column, type, nullability, constraint or grant. The schema gate compares names and types, and none moves.
- The epics, the spine and the requirements file. FR-28's line in the epics (epics:90) already says it.
- The epics' and PRD's other uses of "persona and manner", which name the setting and not the record.

It touches no text that the changesets of 24 and 25 December 2026 edit. They can be applied in any order.

## Checks for whoever applies it

From the repository root. The gate is the printed count; `grep -c` exits 1 when it prints 0.

```sh
J=server/storage/schema/sql/schedule.json
P="$(git config --get scaffold.archive)/_bmad-output/planning-artifacts/prds/prd-mentor-scaffold-2026-09-26/prd.md"
N='persona and manner, each revision of them with its design rationale'

# Before the edits: 4, 0, 0, 0.
grep -c -F '"persona and manner"' "$J"
grep -c -F "$N" "$J"
grep -c -F "$N" "$P"
grep -c -F 'FR-11, FR-26, FR-28, FR-34' "$J"

# After the edits: 0, 4, 1, 1.
```

Then, from `server/`: `go test ./storage/schedule ./storage/schemagate ./storage/schema ./cmd/seamcheck` passes. The create step ran Edit 2 in a scratch tree and these passed.

The archive's commit carries the machine account's identity, as Story 3.1's did, and is not pushed. After applying, this file's status line reads "APPLIED" with the date and the archive commit, "under delegation (owner's instruction of 24 December 2026), awaiting the owner's ratification", with the line above kept beneath it.

## If the owner does not ratify

Restore the current texts. The story's code does not change with them. The rationale would then be stored with no schedule entry of its own, read as part of "persona and manner".

## Rejected

- **No changeset, reading "persona and manner" as taking in the reason for them.** Story 3.2's tagline and Story 3.6's document name rest on a phrase that plainly covers them. A reason for a design choice is a different record from the text it explains.
- **A tenth phrase, "design rationale".** It would sit in the row with nothing to say whose rationale it is, and Story 3.7 is not the last design log.
- **The rationale in the `revision` table's `checks`.** That column holds what the machine checked.
