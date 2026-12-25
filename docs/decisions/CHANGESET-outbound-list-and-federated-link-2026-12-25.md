# Changeset: the outbound list takes the console's hosts, and the host link takes a federated provider

**Date:** 25 December 2026
**Prepared by:** the agent, in Story 4.4's create step (`_bmad-output/implementation-artifacts/4-4-host-platforms-and-federation-use-the-instances-identity-provider.md`, facts 5 and 6)
**Status:** APPLIED 25 December 2026, under delegation (owner's instruction of 24 December 2026), awaiting the owner's ratification. Applied by Story 4.4's development at task A0: Edits 1 and 3 in this tree; Edit 2 in the archive, commit 5b0aa93, not pushed; the checks below printed their counts.

Before that: APPROVED UNDER DELEGATION (owner's instruction of 24 December 2026), awaiting the owner's ratification. Not yet applied: Story 4.4's development applies it at task A0, with its checks.
**Authority:** the owner's standing instructions of 24 December 2026 to every unattended session: a changeset a story needs is written by its create step with this status and applied by its development, and the owner ratifies or overturns it afterwards. The edits are to the architecture spine's AD-4, to Appendix C of the archived PRD, and to `server/storage/schema/sql/schedule.json`, its machine-readable copy.

This file names no other business and not the owner (D-15; CCR-59).

## Why it exists

**The list.** AD-4 has the outbound allow-list "assembled in `config` from the configured vendors and named processors" (spine:100). `config` reads the environment, once, at start. A platform registered in the console, and an identity provider named there, are named processors too, and Story 4.4's text wants each platform "added to the outbound allow-list". They live in the snapshot being served, which changes while the instance runs. The spine's review proposed a union, and the record gave the changeset to this story (`_bmad-output/implementation-artifacts/deferred-work.md:162`).

**The link.** D-11 lets the operator federate to a provider of their own, and AD-17 links such an account "by issuer and subject, never by email" (spine:194). The schedule's Host link row has the two fields this needs, an issuer and an identifier the issuer gave, and says that D-1 alone permits them. The record left it to this story whether a federated link fits that row (`deferred-work.md:242`). It does, and the row should say so. "Every change to the schedule file is a change to this architecture, and needs the owner's approval" (spine:277).

## Edit 1: AD-4, in the spine

**File:** `_bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md`, line 100 on 25 December 2026. The text occurs once.

Current text:

```text
The outbound allow-list is assembled in `config` from the configured vendors and named processors;
```

New text:

```text
The outbound allow-list is assembled in `config` from the configured vendors and named processors: the hosts the environment names, joined with those of the platforms and the identity provider registered in the served snapshot, at start and whenever another snapshot is served;
```

**The reason:** the list keeps its one place and its one rule, and gains the only two kinds of party that the operator registers in the console and not in the environment.

## Edit 2: Appendix C, in the archive

**File:** `$ARCH/_bmad-output/planning-artifacts/prds/prd-mentor-scaffold-2026-09-26/prd.md`, the Host link row (prd:1309). The text occurs once.

Current text:

```text
| Host link | host issuer; opaque host member identifier → member identifier | D-1 |
```

New text:

```text
| Host link | host issuer; opaque host member identifier → member identifier | D-1, D-11 |
```

## Edit 3: the schedule file, in this tree

**File:** `server/storage/schema/sql/schedule.json`, line 35 on 25 December 2026. The text occurs once.

Current text:

```text
"permitted_by": "D-1"
```

New text:

```text
"permitted_by": "D-1, D-11"
```

**The reason for edits 2 and 3:** the row then names the ruling that permits a federated provider's issuer and the identifier it gives for a person. The second file is the copy of the first.

## What the edits do not change

- Any table, column, type, constraint or grant, and any of the row's fields.
- AD-4's other sentences: only the Go service calls outward, a full session touches only the list, and the deploy test blocks the supplier's domains.
- The epics. Three lines there say that the list is assembled in `config` (epics:197, epics:606, epics:1665). It still is.
- The refusal of a supplier's domain. It is asked of a platform's or provider's host when the operator saves it.

It touches no text that the changesets of 24 and 25 December 2026 edit. They can be applied in any order.

## Checks for whoever applies it

From the repository root. The gate is the printed count; `grep -c` exits 1 when it prints 0.

```sh
S=_bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md
J=server/storage/schema/sql/schedule.json
P="$(git config --get scaffold.archive)/_bmad-output/planning-artifacts/prds/prd-mentor-scaffold-2026-09-26/prd.md"

grep -c -F 'from the configured vendors and named processors;' "$S"
grep -c -F 'joined with those of the platforms and the identity provider registered in the served snapshot' "$S"
grep -c -F '"permitted_by": "D-1"' "$J"
grep -c -F '"permitted_by": "D-1, D-11"' "$J"
grep -c -F 'host member identifier → member identifier | D-1 |' "$P"
grep -c -F 'host member identifier → member identifier | D-1, D-11 |' "$P"

# Before the edits: 1, 0, 1, 0, 1, 0.
# After the edits:  0, 1, 0, 1, 0, 1.
```

Then, from `server/`: `go test ./storage/schedule ./storage/schemagate ./storage/schema ./cmd/seamcheck` passes. The create step ran edit 3 in a scratch tree, and the tests of `storage/schedule`, `storage/schemagate` and `cmd/seamcheck` passed.

The spine's memlog (`.memlog.md` in its folder, in the archive) gains one line for edit 1, in the form of its earlier `(change)` lines.

The archive's commit carries the machine account's identity, as Story 3.1's did, and is not pushed. After applying, this file's status line reads "APPLIED" with the date and the archive commit, "under delegation (owner's instruction of 24 December 2026), awaiting the owner's ratification", with the line above kept beneath it.

## If the owner does not ratify

- **Edit 1.** Restore the current text. A platform's and a provider's hosts would then have to come from variables in the hosting, and Story 4.4's criterion that a registered client "is added to the outbound allow-list" could not be met from the console.
- **Edits 2 and 3.** Restore the current texts. A federated member would need a row of their own in the schedule and a table for it, or federation would be left out.

## Rejected

- **No changeset for the list, since a function in `config` still assembles it.** The sentence as it stands is read as a list fixed at start; the record asked for the change by name.
- **The list kept in the database.** It would be a second copy of what the served snapshot says.
- **A row of its own, "Federated link".** It would hold the same two fields and the same member identifier under another name, with a new table for the export and the deletion to know.
- **"Host link" renamed.** The name is used by the epics, the spine and the export's text; the row's meaning is clear with D-11 beside it.
