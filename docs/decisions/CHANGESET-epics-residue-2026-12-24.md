# Changeset: two lines of the epics that the private-template changeset does not reach

**Date:** 24 December 2026
**Prepared by:** the agent, in Story 2.11's create step, after the owner's Ruling 7 at that story's read of the same day (option A)
**Status:** PROPOSED. Not approved, not applied. It waits for the owner's approval by name.
**Authority:** the owner's approval, when it is given. "Changes to governing documents are prepared as changesets for the owner, never edited by an agent" (FR-91). Both edits are to `_bmad-output/planning-artifacts/epics.md`. Each is approved or refused on its own. Nothing here is applied until the owner approves it. An approved edit is applied, with its checks, by Story 2.11's development if the approval comes before that story's second pull request, and otherwise by the next session that works in `epics.md`.

This file names no other business and not the owner (D-15; CCR-59).

## Why it exists

CHANGESET-private-template-2026-12-24 was approved as written on 24 December 2026. Once applied, it leaves two lines of `epics.md` that still describe a Railway template and a deploy button (Story 2.11, fact 3). At that story's read the owner ruled that a second changeset of two edits be prepared for them, PROPOSED, and applied only once approved (Ruling 7, option A).

- **The requirements inventory's copy of NFR-4** says "beyond the template". Edit 2j of the approved changeset rewrites NFR-4 in the PRD and does not reach this copy. The epics say "Requirement identifiers are cited, never paraphrased in place of a citation", so the two should not disagree.
- **Story 12.7's acceptance text** has the owner deploy "from the button". No button exists once the approved changeset is applied.

**Why its status is PROPOSED.** It was written by an unattended session. The owner's standing instructions of 24 December 2026 would let such a session carry a changeset as approved under delegation. That status is not taken here: Ruling 7 says this changeset is applied "only once the owner approves it", and an approval the owner kept by name is not handed on by a general instruction (Story 2.11, delegated ruling 2).

**It does not depend on the approved changeset's order.** Neither edit's text is touched by that changeset. Each check below prints the same "before" whether or not that changeset has been applied; only the line numbers differ.

## Edit 1 — NFR-4 in the requirements inventory

**File:** `_bmad-output/planning-artifacts/epics.md`.

**Line 166 today; line 182 once the approved changeset's Edit 4 is applied.** Matched by its text, which occurs once.

Current text:

```text
- NFR-4 Portability: nothing in the instance depends on Railway beyond the template.
```

New text:

```text
- NFR-4 Portability: nothing in the instance depends on Railway.
```

**Why:** the PRD's NFR-4, as Edit 2j of the approved changeset leaves it, opens "Nothing in the instance depends on Railway." The inventory line carries that first sentence and no more, as it does today.

## Edit 2 — Story 12.7's deploy

**File:** `_bmad-output/planning-artifacts/epics.md`.

**Line 2110 today; line 2151 once the approved changeset's Edit 4 is applied.** One phrase within the line, matched by its text, which occurs once.

"the owner deploys from the button with supplier domains blocked" becomes "the owner deploys their own copy with supplier domains blocked".

The line then reads:

```text
**When** the owner deploys their own copy with supplier domains blocked, builds the test business in the console, and runs a free-ranging and a gated session on the web app, the inline embed and both store test builds
```

**Why:** "The owner deploys their own copy" are the approved changeset's own words for this act (its Edits 2c and 4d). No other word of Story 12.7 changes.

## Checks for whoever applies it

Run each from the repository root as `/usr/bin/grep -c -F` with the pattern, then `_bmad-output/planning-artifacts/epics.md`. The gate is the printed count. `grep -c` exits 1 when it prints 0, so a check that expects 0 ends with exit 1; only exit 2 is a broken check. Confirm each "before" count before trusting its "after": for a check of old text, the count printed before is the proof that the scan fires.

| Edit | Pattern | Before | After |
|---|---|---|---|
| 1 | `depends on Railway beyond the template` | 1 | 0 |
| 1 | `NFR-4 Portability: nothing in the instance depends on Railway.` | 0 | 1 |
| 2 | `the owner deploys from the button` | 1 | 0 |
| 2 | `the owner deploys their own copy with supplier domains blocked` | 0 | 1 |

The four "before" counts were run on 24 December 2026 on the file as it stands and on a copy with the approved changeset applied, and the four "after" counts on copies with these two edits applied as well.

After applying: the boundary gate and the secret scan run over the tree and the pushed range, and both pass. This file's status line is then changed to say what was applied and when; its body is not touched.

## Left as it is

Three further places were seen at Story 2.11's third validation round and are not edited here (Story 2.11, delegated ruling 3). They are listed for the owner in that story's owner-queue file.

- Epic 1's title, "A template anyone can run", on ten lines of `epics.md`. Whether it is stale is a judgement about what the title means.
- The business model's sales step "with the free crisis-and-handoff test as the hook" during the build, while Edit 1d of the approved changeset puts that test after the scaffold. The sales plan is the owner's.
- Three lines of the archived SPEC kernel that still speak of a deploy button. The SPEC is in the archive, outside the four documents these changesets edit.

## Rejected

- **Carrying this changeset as approved under delegation.** Ruling 7 keeps its approval the owner's.
- **Adding "by following the setup guide" to Story 12.7's line.** FR-5 already says how a copy is deployed; the story's line needs only the act.
- **Rewriting the inventory's NFR-4 to both of the PRD's sentences.** The inventory line carries only the first today, and this changeset corrects it without widening it.
