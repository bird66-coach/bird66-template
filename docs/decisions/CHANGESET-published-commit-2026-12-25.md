# Changeset: the commit a revision was published as, and the snapshot a new build serves

**Date:** 25 December 2026
**Prepared by:** the agent, in Story 3.4's create step (`_bmad-output/implementation-artifacts/3-4-publish-and-serve-only-a-passed-snapshot.md`, delegated rulings 1 and 2)
**Status:** APPLIED 25 December 2026, under delegation (owner's instruction of 24 December 2026), awaiting the owner's ratification. Applied by Story 3.4's development at task A0, its two edits as written; the checks below printed their counts.
**Original status:** APPROVED UNDER DELEGATION (owner's instruction of 24 December 2026), awaiting the owner's ratification. Not yet applied: Story 3.4's development applies it at task A0, with its checks.
**Authority:** the owner's standing instructions of 24 December 2026 to every unattended session: a changeset a story needs is written by its create step with this status and applied by its development, and the owner ratifies or overturns it afterwards. "Changes to governing documents are prepared as changesets for the owner, never edited by an agent" (FR-91). Both edits are to the architecture spine in this tree. Nothing else changes a governing document.

This file names no other business and not the owner (D-15; CCR-59).

## Why it exists

Two rules of the spine cannot be kept by the story that first publishes.

**The commit.** AD-10 has the console role's revisions as "rows immutable except `status`, whose transitions a trigger enforces" (spine:143). The schedule gives `revision` a `commit_sha` column, a revision is born a draft before any commit exists (AD-13, spine:165), and the Revisions tab must list the commit (epics:862). A column that may never change after the insert cannot hold a value that is learned after the insert.

**The build.** AD-13 has "It serves a passed snapshot only if the report for that commit records the same **build identity** as the running binary" and, in the next sentence, "the last passed snapshot keeps serving" (spine:167). The build identity covers every tracked file outside `content/`, so every code deploy changes it, and the report of the commit that published the snapshot names the build before. Read to the letter, the first deploy after a publish stops the mentor until the operator publishes again. The code commit that was deployed carries the same `content/`, and CI ran on both together: its report is the evidence AD-13 asks for, for that snapshot and that build. The text does not say that it counts.

## Edit 1 — AD-10, the console role

**File:** `_bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md`, AD-10, the `console` bullet (line 143 on 25 December 2026). Matched by its text, which occurs once.

Current text:

```text
  - **console** — content, revisions (rows immutable except `status`, whose transitions a trigger enforces), configuration, processor terms, overlays, host verification keys and the operator-statement key; appends option-change, revision-served and pack-loaded events.
```

New text:

```text
  - **console** — content, revisions (rows immutable except `status` and the commit the revision was published as; a trigger enforces the status's transitions, and lets the commit change only with them), configuration, processor terms, overlays, host verification keys and the operator-statement key; appends option-change, revision-served and pack-loaded events; reads, through a definer function only, whether a given revision was served under a given prompt hash.
```

**The reason:** the commit is a fact about the publish, and the row is where the schedule already puts it. The trigger holds it as tightly as it holds the status. The one read lets an instance that restarts while GitHub is unreachable serve again what it has already verified and served with the same build; the function answers yes or no and returns no row of the log.

## Edit 2 — AD-13, the snapshot after a code deploy

**File:** the same, AD-13, the bullet that begins "The operator's conformance workflow posts one commit status" (line 167 on 25 December 2026). One sentence is added after an existing one; the bullet's other words stand.

Current text, which occurs once:

```text
computed by one script in `ci/` that both the image build (compiled in) and CI run. After a failed code commit,
```

New text:

```text
computed by one script in `ci/` that both the image build (compiled in) and CI run. After a code deploy, a later commit on the default branch that passed, whose `content/` is the same snapshot file for file and whose report records the running build, stands as that snapshot's commit for that build, and is tagged `revision-<id>-<the commit's first twelve characters>`. After a failed code commit,
```

**The reason:** it says which commit is the evidence when the code has moved and the content has not. It loosens nothing: the snapshot and the build were tested together by the run on that commit, and every other condition of AD-13 is asked of it.

## What neither edit changes

- The five roles, their pools and stores, and "Every role that writes an event holds EXECUTE on the event-log append function only" (spine:146). That sentence is about writing events; the conversation role already reads "through definer functions" in the same decision.
- The two permissions of the operator's App, the pass rule, the assembled prompt hash.
- The schedule: `commit_sha` is already a column, and no table, column or phrase is added.
- Story 3.2's acceptance text, "revision rows are immutable except `status`" (epics:823). It says what Story 3.2 builds, and it is true of what Story 3.2 ships.
- The spine's front matter. Its `updated` date and `companions:` list do not move, as in the revision-identifier changeset of 24 December 2026.

**The spine's memlog** (`.memlog.md` in its folder, in the archive) gains one line in the form of its earlier `(change)` lines: that this changeset was approved under delegation, applied by Story 3.4's development, and awaits the owner's ratification.

## Checks for whoever applies it

Run each from the repository root. Each must print the count shown beside it. The gate is the printed count: `grep -c` exits 1 when it prints 0, so only exit 2 is a broken check.

```sh
S=_bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md

# Before the edits: 1, 1, 0, 0.
grep -c -F 'revisions (rows immutable except `status`, whose transitions a trigger enforces)' "$S"
grep -c -F 'that both the image build (compiled in) and CI run. After a failed code commit,' "$S"
grep -c -F 'lets the commit change only with them' "$S"
grep -c -F "stands as that snapshot's commit for that build" "$S"

# After the edits: 0, 0, 1, 1, then one line reading "2", "2" and the path.
grep -c -F 'revisions (rows immutable except `status`, whose transitions a trigger enforces)' "$S"
grep -c -F 'that both the image build (compiled in) and CI run. After a failed code commit,' "$S"
grep -c -F 'lets the commit change only with them' "$S"
grep -c -F "stands as that snapshot's commit for that build" "$S"
git diff --numstat -- "$S"
```

After applying: the boundary gate and the secret scan run over the tree and the pushed range, and both pass. The status line of this file then reads "APPLIED" with the date, "under delegation (owner's instruction of 24 December 2026), awaiting the owner's ratification", and the line above is kept beneath it as the original status.

## If the owner does not ratify

- **Edit 1.** The spine's line is restored. The commit then needs a table of publish attempts, which is a schedule change, and a migration that moves the values. Without the one read, an instance that restarts while GitHub is down serves nothing until GitHub answers.
- **Edit 2.** The spine's line is restored, and every code deploy is followed by a publish before the mentor serves again. The code to remove is one search and one tag form.

## Rejected

- **Leaving `commit_sha` empty and finding the commit from the tag.** A revision that is checking or has failed has no tag, and the tab must list its commit.
- **Writing the commit into `checks`.** That column is as immutable as the rest, and its shape is Story 3.2's contract.
- **Letting the console role read the event log.** One yes-or-no answer is needed, and AD-10 gives SELECT on the logs to the export role alone; the conversation role reads the events it needs through definer functions.
- **Serving the last passed snapshot after a deploy with no check of the new build.** It is the pairing "no CI run tested" that AD-13 exists to prevent.
