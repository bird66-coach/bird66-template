# Changeset: a revision's identifier in the Identifiers convention

**Date:** 24 December 2026
**Prepared by:** the agent, in Story 3.2's create step (`_bmad-output/implementation-artifacts/3-2-the-checked-write-path-draft-revisions-and-the-business-page.md`, delegated ruling 9)
**Status:** APPLIED 25 December 2026, under delegation (owner's instruction of 24 December 2026), awaiting the owner's ratification. Applied by Story 3.2's development at task A0, its one edit as written; the checks below printed their counts.
**Original status:** APPROVED UNDER DELEGATION (owner's instruction of 24 December 2026), awaiting the owner's ratification. Not yet applied: Story 3.2's development applies it at task A0, with its checks.
**Authority:** the owner's standing instructions of 24 December 2026 to every unattended session: a changeset a story needs is written by its create step with this status and applied by its development, and the owner ratifies or overturns it afterwards. "Changes to governing documents are prepared as changesets for the owner, never edited by an agent" (FR-91). The one edit is to the architecture spine in this tree. Nothing else changes a governing document.

This file names no other business and not the owner (D-15; CCR-59).

## Why it exists

The spine says two things about a revision's identifier, and they cannot both hold.

- The Identifiers row of the Consistency Conventions lists `RevisionID` among the identifiers that are "Server-generated, 128 random bits, lowercase base32 without padding" (spine:272).
- AD-13: "A **revision** is a snapshot of all operator content and configuration: canonical files under `content/` with a manifest of their SHA-256 hashes; the revision identifier is the manifest's hash" (spine:166). It then tags the published commit `revision-<id>` (spine:167). The Hashes row: "SHA-256, lowercase hex, for content, manifests, prompts and chains" (spine:274).

A SHA-256 in lowercase hex is 64 characters, is not random, and is not base32. Story 3.2's acceptance text follows AD-13: "whose identifier is the manifest's hash" (epics:822). Story 3.2 is the first to write a revision, so it is the first to meet the two sentences together. No code in the tree declares a `RevisionID` type, and the name occurs in no other governing document: the row is its only use.

The edit takes `RevisionID` out of the row's list and says in the same row what a revision's identifier is. It changes no decision: AD-13 already ruled.

## Edit 1 — the Identifiers row

**File:** `_bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md`, the Consistency Conventions table, the `Identifiers` row (line 272 on 24 December 2026). Matched by its text, which occurs once.

Current text:

```text
| Identifiers | Server-generated, 128 random bits, lowercase base32 without padding, typed per kind (`MemberID`, `SessionID`, `RevisionID`, `Pseudonym`). No client-supplied identifier is trusted. |
```

New text:

```text
| Identifiers | Server-generated, 128 random bits, lowercase base32 without padding, typed per kind (`MemberID`, `SessionID`, `Pseudonym`). A revision's identifier is not random: it is the SHA-256 of its manifest, in lowercase hex (AD-13). No client-supplied identifier is trusted. |
```

**The reason:** the row contradicts AD-13 and the acceptance text of the first story that writes a revision. The specific decision stands and the general row is brought into line with it.

**What it does not change:** the row's rule for every other identifier; its last sentence (a revision's identifier is computed by the instance from what it stores, and one a client sends is only ever compared with it); AD-13; the Hashes row; the schedule, whose `revision_id` column is `text` either way; the spine's front matter. Its `updated` date reads 2026-10-03 and its `companions:` list ends at the schedule-conventions changeset, and neither moves here. The private-template changeset, applied to the spine on 24 December 2026, moved neither, and the served-markets changeset says of itself that the list does not name it (`docs/decisions/CHANGESET-served-markets-2026-10-04.md:65`). The two changesets of the spine that the list does name changed both when they were applied (`docs/decisions/CHANGESET-ad1-commands-2026-09-30.md:64`; `docs/decisions/CHANGESET-schedule-conventions-2026-10-02.md:47`): if the owner wants that practice back, he says so at ratification. The numstat check below holds the edit to the one line.

**The spine's memlog** (`.memlog.md` in its folder, in the archive) gains one line in the form of its earlier `(change)` lines: that this changeset was approved under delegation on 24 December 2026, applied by Story 3.2's development, and awaits the owner's ratification.

## Checks for whoever applies it

Run each from the repository root. Each must print the count shown beside it. The gate is the printed count. `grep -c` exits 1 when it prints 0, so a check that expects 0 ends with exit 1; only exit 2 is a broken check.

```sh
S=_bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md

# Before the edit: 1, 1, 0.
grep -c 'RevisionID' "$S"
grep -c -F '`SessionID`, `RevisionID`, `Pseudonym`). No client-supplied identifier is trusted.' "$S"
grep -c "A revision's identifier is not random" "$S"

# After the edit: 0, 1, 1, then one line reading "1", "1" and the path.
grep -c 'RevisionID' "$S"
grep -c -F '(`MemberID`, `SessionID`, `Pseudonym`). A revision' "$S"
grep -c "is not random: it is the SHA-256 of its manifest, in lowercase hex (AD-13). No client-supplied identifier is trusted." "$S"
git diff --numstat -- "$S"
```

After applying: the boundary gate and the secret scan run over the tree and the pushed range, and both pass. The status line of this file then reads "APPLIED" with the date, "under delegation (owner's instruction of 24 December 2026), awaiting the owner's ratification", and the line above is kept beneath it as the original status.

## If the owner does not ratify

The edit is one line and is reverted by restoring the current text above. Story 3.2's identifier is decided by its delegated ruling 9, not by this file: overturning that ruling changes a column's contents, a CHECK and the manifest's use, and is a story of its own.

## Rejected

- **Leaving the row as it is and recording the conflict in the story alone.** The next reader of the conventions would build a random `RevisionID`.
- **Rewording AD-13 instead.** The acceptance text, the commit tag and the hash-verified serving of AD-13 all rest on the identifier being the manifest's hash.
- **A new row for revisions.** One sentence in the row that misnamed it is enough.
