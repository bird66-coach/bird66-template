# Changeset: bind the retrospective and correct-course workflows to the governing record

**Date:** 30 September 2026
**Prepared by:** the code review of Story 1.7 (`_bmad-output/implementation-artifacts/1-7-move-the-planning-record-that-names-another-business-to-the-archive.md`, Review Findings), on the owner's decision at that review
**Status:** APPROVED AND APPLIED. Approved 30 September 2026 by the owner, after Story 1.7's code review. Applied the same day on Story 1.7's pull request: Edit 1, the two new bindings. The checks printed `16`; `1`; `same`, `same`; no output.
**Original status:** PROPOSED. Not applied.
**Authority:** the owner's approval. FR-91 covers the documents' bindings: "That includes the forbidden-dependency list, the rulings files, and the … documents' bindings" (prd:736, in the archive). Each existing binding carries the rule: "Nothing in a governing document changes without the owner's approval, recorded. Prepare a changeset; do not edit."

This file names no other business and not the owner (D-15; CCR-59).

## Why it exists

Story 1.7 moved the PRD and Stories 1.1 to 1.6 to the owner's private archive. Fourteen workflows are bound by `_bmad/custom/bmad-*.toml`, and CHANGESET-planning-record-2026-09-30 Edit 2 gave each of them the route to the archive. Two workflows that read the moved documents have no binding:

1. **`bmad-retrospective`** full-loads the PRD by glob (`.claude/skills/bmad-retrospective/SKILL.md:89`) and reads every story file of the epic from `{implementation_artifacts}/{{epic_number}}-{{story_num}}-*.md` (`:241`). The Epic 1 retrospective would see Stories 1.7 and 1.8 only, and no PRD. `deferred-work.md` records that it reads Stories 1.1 to 1.6 from the archive, but the workflow does not read `deferred-work.md`.
2. **`bmad-correct-course`** treats the PRD as required and halts when it cannot find it (`.claude/skills/bmad-correct-course/SKILL.md:107`, `:126`).

Without a binding, neither workflow carries the governing record, the route, the CCR citation rule, the escalation rule or the governance rule. This changeset gives them the same facts as the other fourteen. It changes no rule and writes no new text: each new file is a copy of an existing binding.

## Edit 1: two new bindings

**Where:** two new files, `_bmad/custom/bmad-retrospective.toml` and `_bmad/custom/bmad-correct-course.toml`.

**Proposed:** each file is `_bmad/custom/bmad-code-review.toml` byte for byte, except its first line, which names its own workflow:

```
# Team override for bmad-retrospective. Committed to the repo.
```

```
# Team override for bmad-correct-course. Committed to the repo.
```

Both workflows declare `[workflow]` and load `{workflow.persistent_facts}` at activation (`bmad-retrospective/SKILL.md:55`, `bmad-correct-course/SKILL.md:39`). Arrays append, so each keeps its base fact (`file:{project-root}/**/project-context.md`) and gains the seven.

A later changeset that edits the bindings' facts (for example the one owed before Story 2.9 on how a fork tells itself from a supplier clone, and the one that writes the scaffold's constitution) edits sixteen files, not fourteen.

## Checks, run after the edit is applied

`$SCRATCH` is a scratch directory outside the tree.

```
# 1. Sixteen bindings, and their facts blocks are byte-identical
ls _bmad/custom/bmad-*.toml | wc -l                                                                                      # 16
for f in _bmad/custom/bmad-*.toml; do sed -n '/persistent_facts/,/^]/p' "$f" | shasum -a 256; done | sort -u | wc -l       # 1
# 2. Each new file differs from bmad-code-review.toml on line 1 only
for s in bmad-retrospective bmad-correct-course; do diff <(tail -n +2 "_bmad/custom/$s.toml") <(tail -n +2 _bmad/custom/bmad-code-review.toml) && echo same; done   # same, same
# 3. The resolver parses both cleanly, and each resolved list carries the route once and the governance rule once
for s in bmad-retrospective bmad-correct-course; do
  out=$(python3 _bmad/scripts/resolve_customization.py --skill ".claude/skills/$s" --key workflow.persistent_facts 2>"$SCRATCH/err-$s")
  [ -s "$SCRATCH/err-$s" ] && echo "STDERR $s"
  [ "$(printf '%s' "$out" | grep -o 'scaffold\.archive' | wc -l | tr -d ' ')" = 1 ] || echo "ROUTE $s"
  [ "$(printf '%s' "$out" | grep -c -F 'Nothing in a governing document changes without the owner')" = 1 ] || echo "RULE $s"
done                                                                                                                     # no output
```

The resolver prints a warning and exits 0 when a binding does not parse, so check 3 reads its standard error and the resolved text, not its exit status. At the code review, these checks ran on copies of the two files in a scratch directory, not in the tree: 16 bindings, 1 facts block, and both resolved lists carrying eight facts, with the route once.
