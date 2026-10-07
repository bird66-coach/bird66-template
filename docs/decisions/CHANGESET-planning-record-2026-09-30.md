# Changeset: the workflows' bindings, the business model, the epics and the PRD's counsel table, once the planning record leaves

**Date:** 30 September 2026
**Prepared by:** the dev agent, while creating Story 1.7 (`_bmad-output/implementation-artifacts/1-7-move-the-planning-record-that-names-another-business-to-the-archive.md`, Rulings 1, 2 and 3)
**Status:** APPROVED AND APPLIED. Approved 30 September 2026, at Story 1.7's read: Edits 1, 2, 3a, 4 (option A's text) and 5 (Ruling 2 option A, with Rulings 1 and 3 option A). Applied 30 September 2026 by Story 1.7's development: Edits 1, 2, 3a and 4 in the tree (task E2); Edit 5 in the archived PRD, in its own archive commit (task E3). The six checks printed `14`; `14`; `1`; no output; `exit 1`; `1`.
**Original status:** PROPOSED. Not applied.
**Authority:** the owner's approval. Every file this changeset edits is governing or owner-approved:
- FR-91 covers the documents' bindings: "That includes the forbidden-dependency list, the rulings files, and the … documents' bindings" (prd:736);
- each binding lists the business model in the governing record (`_bmad/custom/bmad-*.toml:12`), and carries its own rule: "Nothing in a governing document changes without the owner's approval, recorded. Prepare a changeset; do not edit" (`:16` before Edit 2, `:17` after it);
- the changeset that last touched these lines left this edit to Story 1.7: "`:12`, the governing record's list, is unchanged. Story 1.7 moves those files and owes the matching edit" (CHANGESET-persistent-facts-2026-09-29.md:82). Of the business model: "Those words are Story 1.7's and 1.8's to handle" (`:83`);
- the epics were approved by the owner on 27 September 2026 (epics.md:32), and the PRD is governing (FR-91; SPEC.md:81).

This file names no other business and not the owner, so it stays in the tree after Story 1.7 (D-15; CCR-59). Where a current text below contains the archived business's name, the name is replaced by a bracket and the rest is quoted exactly.

## Why it exists

Story 1.7 moves the planning record that names the archived business to the owner's private archive (D-15). Then:

1. Line 12 of each binding names the brief folder and `docs/decisions/RULINGS-rebaseline-scope-2026-09-24.md` as governing. Both move. Every workflow would be told to load a governing record it cannot find.
2. No tracked file tells an agent how to reach the archive, and none may name its address, because the address carries the owner's handle (Story 1.4, the owner's read).
3. The business model names the archived business once, at `:39`.
4. Story 1.7's acceptance text lists the architecture spine and the SPEC among the documents that move (epics.md:531). Ruling 1 decides whether they do. If the ruling departs from that text, the text follows the ruling.
5. Ruling 3's recommended course leaves the archived business's rule, section and criterion identifiers in the code and in the requirements file, and sends the CCR-59 reading of them to counsel. The PRD's counsel table is where such questions are recorded (G-4, prd:1076).

What each edit does to the rules:
- Edits 1 and 3a change no rule.
- Edit 2 adds a standing instruction that restates AC 5 and Story 1.4's decision that no tracked file names the archive.
- Edit 3b removes a rule.
- Edit 1b widens the governing record.
- Edit 4 changes an acceptance criterion to match Ruling 1.
- Edit 5 adds a counsel question.

## Edit 1: the governing record's list, repointed (the matching edit owed at persistent-facts:82)

**Where:** `_bmad/custom/bmad-*.toml:12`, all fourteen files (architecture, check-implementation-readiness, code-review, create-architecture, create-epics-and-stories, create-prd, create-story, dev-auto, dev-story, edit-prd, prd, quick-dev, spec, validate-prd). The line is byte-identical in all fourteen.

**Current:**

```
  "Until the scaffold's own constitution and architecture exist, the governing record is: the brief at _bmad-output/planning-artifacts/briefs/brief-mentor-scaffold-2026-09-24/ (brief.md, addendum.md, .memlog.md), the 61 requirements in docs/companion-chatbot-requirements.yaml as the legal floor, docs/AI-MENTOR-BUSINESS-MODEL-V2.md, and docs/decisions/RULINGS-rebaseline-scope-2026-09-24.md as amended by the owner's answers of 24 to 26 September in that memlog.",
```

**Proposed:**

```
  "Until the scaffold's own constitution and architecture exist, the governing record is: the brief at _bmad-output/planning-artifacts/briefs/brief-mentor-scaffold-2026-09-24/ (brief.md, addendum.md, .memlog.md), now in the owner's private archive at that path; the 61 requirements in docs/companion-chatbot-requirements.yaml as the legal floor; docs/AI-MENTOR-BUSINESS-MODEL-V2.md; and docs/decisions/RULINGS-rebaseline-scope-2026-09-24.md, now in the owner's private archive at that path, as amended by the owner's answers of 24 to 26 September in the brief's memlog. docs/PLANNING-RECORD.md says how to reach the archive and cite what is in it.",
```

**Why:** the same four documents, the two that move marked as archived at their unchanged paths.

## Edit 1b (optional, in place of Edit 1; a change to the governing record): name the architecture, the PRD and every rulings file

**Proposed (with the spine in the tree, as Ruling 1 options A, B and D keep it):**

```
  "Until the scaffold's own constitution exists, the governing record is: the architecture spine at _bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md; the 61 requirements in docs/companion-chatbot-requirements.yaml as the legal floor; docs/AI-MENTOR-BUSINESS-MODEL-V2.md; and, in the owner's private archive at these paths, the PRD at _bmad-output/planning-artifacts/prds/prd-mentor-scaffold-2026-09-26/prd.md, the brief at _bmad-output/planning-artifacts/briefs/brief-mentor-scaffold-2026-09-24/ (brief.md, addendum.md, .memlog.md), and the rulings files docs/decisions/RULINGS-rebaseline-scope-2026-09-24.md (as amended by the owner's answers of 24 to 26 September in the brief's memlog), docs/decisions/RULINGS-pivot-2026-09-26.md and docs/decisions/RULINGS-community-2026-09-27.md. docs/PLANNING-RECORD.md says how to reach the archive and cite what is in it.",
```

Under Ruling 1 option C, the spine's clause moves into the archive list.

**Why:** the line was written on 26 September, before the spine existed ("Until the scaffold's own constitution and architecture exist"). The spine was approved on 27 September as the scaffold's architecture (spine:8-9). The PRD was never in the list, although every FR, NFR, D and SM identifier the workflows cite is the PRD's (epics.md:25). The SPEC lists "constitution, architecture, PRD" as the governing documents (SPEC.md:81). The spine cites all three rulings files as sources (spine:18), and FR-91 speaks of "the rulings files". **Cost:** it changes what binds every workflow; it is not a repoint.

## Edit 2: how an agent reaches the archive

**Where:** `_bmad/custom/bmad-*.toml`, all fourteen files, as a new array element inserted directly after line 12.

**Current:** nothing.

**Proposed:**

```
  "When you need to read a document cited at a path this tree no longer carries, it is in the owner's private archive at the same path, except the material Story 1.4 moved from the former interim folder under docs/, which is at the archive's root. In the supplier's own development clone, `git config --get scaffold.archive` prints the archive's local path; if it prints nothing, stop and ask the owner. A citation you do not need to follow is no reason to stop, and in an operator's fork such citations are history: the fork has no archive and needs none. Never guess a path, and never write the archive's address into a tracked file. Nothing in the build, the tests or CI may read the archive.",
```

**Why:** Story 1.7's acceptance text requires that "the archive is readable by the build agents beside the tree" (epics.md:534). The archive's address carries the owner's handle, so no tracked file may hold it. The setting lives in the clone's own git configuration, which is never tracked and which every worktree of the clone reads. The instruction applies only when an agent needs to read an archived document, so a workflow that needs nothing archived is not stopped, even though the governing-record fact itself names archived paths. An agent that does need the archive, on a fresh clone or in a cloud session, stops instead of guessing. The bindings ship in every fork, so the fact says a fork's citations are history.

## Edit 3: the business model's one remaining name

**Where:** `docs/AI-MENTOR-BUSINESS-MODEL-V2.md:39`, the last sentence of the "Client tiers" paragraph.

**Current (the business's name bracketed; the line's opening elided):**

```
… On-device STT belongs to the native tier. [the archived business] is native for its owner's own cost and control reasons; the Keel scaffold does not inherit that.
```

**Proposed, Edit 3a (recommended): keep the rule, without its subject.**

```
… On-device STT belongs to the native tier. The Keel scaffold does not inherit any one creator's reasons for going native.
```

**Proposed, Edit 3b: delete the sentence.** The line then ends "… On-device STT belongs to the native tier."

**Why:** the sentence's second clause is a rule (the scaffold does not take on one creator's choice of tier), and its first names another business. 3a states the same rule for any creator, as the owner's last edit to this document kept its sentence's meaning (CHANGESET-persistent-facts-2026-09-29.md:81). 3b drops the rule with the name.

## Edit 4: Story 1.7's acceptance text follows Ruling 1

**Where:** `_bmad-output/planning-artifacts/epics.md:531`.

**Current:**

```
**Then** the PRD, the brief, the architecture spine and its reviews, the SPEC and every changeset and rulings file that name it are in the archive, and the tree holds a short index saying where each went and how to cite it
```

**Proposed, for Ruling 1 option A:**

```
**Then** the PRD, the brief, the architecture spine's memlog and reviews, the SPEC, and every changeset and rulings file dated before 30 September 2026 are in the archive, while the architecture spine stays in the tree and names no other business and not the owner, and the tree holds a short index saying where each went and how to cite it
```

**Proposed, for option B:**

```
**Then** the PRD, the brief, the architecture spine's memlog and reviews, the SPEC's memlog, and every changeset and rulings file dated before 30 September 2026 are in the archive, while the architecture spine and the SPEC stay in the tree and name no other business and not the owner, and the tree holds a short index saying where each went and how to cite it
```

**For option C:** no edit.

**Proposed, for option D:**

```
**Then** every file that names it is in the archive, including the PRD, the brief, and the changesets and rulings files dated before 30 September 2026 that name it, while files that name nothing stay, and the tree holds a short index saying where each went and how to cite it
```

**Why:** after the story, the tree would otherwise contradict the approved acceptance text it was built to. This story's changeset, and every changeset after it, stays in `docs/decisions/`, so each text limits "every changeset" by date.

## Edit 5: the counsel question (for Ruling 3 option A)

**Where:** `_bmad-output/planning-artifacts/prds/prd-mentor-scaffold-2026-09-26/prd.md:1076`, the G-4 row's question cell. The PRD moves to the archive in the same story, so the edit is applied to the archived copy in its own archive commit (Story 1.7, task E3).

**Current (the business's name bracketed):**

```
| G-4 | The supplier as an entity separate from [the archived business]'s company, sharing no brand, domain, billing or channel (CCR-59); and the supplier as operator of its own scaffold instance for its creator customers; and whether the scaffold's default visual theme, which is [the archived business]'s palette and typefaces with its name and marks removed, counts as a shared brand under CCR-59 | Licensing, and [the archived business] as a customer |
```

**Proposed:** the question cell gains, before its closing ` | `:

```
; and whether rule, section and criterion identifiers of another business's documents, left in code comments, test messages and program output and in the requirements file's criteria_ref column, are a reference to that business under CCR-59 (Story 1.7, Ruling 3)
```

The "Blocks" cell is unchanged.

**Why:** G-4 is the counsel question on CCR-59 (prd:1076); it blocks licensing. The PRD's other legal readings went to counsel through G-8, which blocks serving a real member, while the build proceeded on them (D-10, prd:966; D-14, prd:1023; G-8, prd:1080). The owner may put the question on G-8 as well, or instead. Neither gate blocks Story 2.9's publication; Story 1.7 sets its own deadline for the item. The owner's D-15 rejected "Exempt `docs/decisions/` and ask counsel" for the planning record (addendum.md:117). That concerned whole documents that name the business, not bare identifiers.

## Checks, run after the edits are applied

`$FORMS` is Story 1.7's forms file, which lives in the archive. `$ARCH` is the archive clone's absolute path. `$SCRATCH` is a scratch directory outside the tree.

```
# 1. Edit 1 (or 1b) landed identically in all fourteen bindings
grep -l -F 'docs/PLANNING-RECORD.md says how to reach the archive and cite what is in it.' _bmad/custom/bmad-*.toml | wc -l   # 14
# 2. Edit 2 landed in all fourteen
grep -l -F 'git config --get scaffold.archive' _bmad/custom/bmad-*.toml | wc -l                                             # 14
# 3. The fourteen facts blocks are still byte-identical to each other
for f in _bmad/custom/bmad-*.toml; do sed -n '/persistent_facts/,/^]/p' "$f" | shasum -a 256; done | sort -u | wc -l          # 1
# 4. The resolver parses every binding cleanly, and each resolved list carries Edit 2 once
for f in _bmad/custom/bmad-*.toml; do s=$(basename "$f" .toml)
  out=$(python3 _bmad/scripts/resolve_customization.py --skill ".claude/skills/$s" --key workflow.persistent_facts 2>"$SCRATCH/err-$s")
  [ -s "$SCRATCH/err-$s" ] && echo "STDERR $s"
  [ "$(printf '%s' "$out" | grep -o 'scaffold\.archive' | wc -l | tr -d ' ')" = 1 ] || echo "FACT $s"
done                                                                                                                        # no output
# 5. The edited files in the tree name no form
git grep -n -i -I -P -f "$FORMS" -- docs/AI-MENTOR-BUSINESS-MODEL-V2.md _bmad-output/planning-artifacts/epics.md _bmad/custom; echo "exit $?"   # exit 1
# 6. Edit 5 landed in the archived PRD, once
git -C "$ARCH" show HEAD:_bmad-output/planning-artifacts/prds/prd-mentor-scaffold-2026-09-26/prd.md | grep -c -F '(Story 1.7, Ruling 3)'   # 1
```

The resolver prints a warning and exits 0 when a binding does not parse, falling back to the base facts. Check 4 therefore reads its standard error and the resolved text, not its exit status.
