# Changeset: what the public repository carries to an operator

**Date:** 7 October 2026
**Prepared by:** the create-story agent, while creating Story 2.10 (`_bmad-output/implementation-artifacts/2-10-publish-the-template-from-a-new-repository.md`)
**Status:** APPLIED 7 October 2026 by Story 2.10's development, Group B: Edits 1 to 4, each check printing the "after" shown below. Edit 5 is not applied, since ruling 1 took option A. Approved 7 October 2026 by the owner at Story 2.10's read. During development the owner also approved, in writing, one more comment-only line of the lexicon under Edit 4's terms: line 56's "Appendix A qualifier stripped" became "the policy's qualifier stripped", in the same commit as Edit 4, with `LexiconVersion` moved to `lexicon-2026-10-07`. At the code review of 7 October 2026 the owner also approved, under Edit 2's terms, dropping the archived business's decision number that opened CCR-13's `authority` line (`D23; `), which Edit 2 had not covered; the EU citation on that line stays.
**Original status:** PROPOSED. Not applied.
**Authority:** the owner's approval. "Any change to a governing document is prepared as a changeset for the owner and is not edited by an agent" (FR-91, prd:736). Edit 1 is to the sixteen workflow bindings, Edit 2 to the requirements file, Edit 3 to the business model, Edit 4 to the lexicon, whose own header asks for the owner's written approval, and Edit 5 to `epics.md` and, in the archive, the PRD. Each edit is approved or refused on its own, and Edit 5 is applied only under Story 2.10's ruling 1 option B. Story 2.10's development applies the approved edits in its Group B, each with its checks.

This file names no other business and not the owner (D-15; CCR-59). It never writes the bracketed legal tag whole, since Story 2.10's gate refuses it: the tag is "the bracketed legal tag", and its pattern is written `\[LEG[A]L\b`.

## Why it exists

Story 2.10 moves development to a new public repository whose first commit is this repository's tip (Story 1.8's Ruling 1). Every tracked file in that tip reaches every operator who deploys or ejects the template. Five texts in it are wrong, or cannot be followed, in an operator's copy.

1. **The bindings tell an agent in a fork to stop and ask the owner.** Every binding's archive line says "if it prints nothing, stop and ask the owner" (`_bmad/custom/bmad-*.toml:13`). In an operator's fork the setting prints nothing, so an agent there stops for someone it cannot reach. Story 2.10's acceptance text asks for this to be fixed "by a changeset to the bindings" (epics:741). The review deferral behind it also notes that the governing-record line (`:12`) names two documents a fork can never read (1-7:555; dw:94). Three of the bindings also carry the owner's standing instructions of 5 October 2026 (`bmad-create-story.toml:18-19`, `bmad-dev-story.toml:18-19`, `bmad-code-review.toml:18-20`), which describe the supplier's own process.
2. **The requirements file cites the archived business's operating criteria.** 54 of its 61 rows carry a `criteria_ref` value naming a criterion of that business's documents, and two more lines cite criteria of the same families in prose (`docs/companion-chatbot-requirements.yaml:251`, `:804`). No code, test or CI reads them. Story 1.7's Ruling 3 kept them until publication "or the owner re-rules" (1-7:719), and its costed alternative B said "Drop the `criteria_ref` column by changeset to the requirements file" (1-7:819). Counsel has not answered G-4 (prd:1076).
3. **The business model still says the Railway button clones the repository.** Its lines 12 and 15 say a Railway button "clones into the creator's own GitHub" and that "Railway templates do the same". CHANGESET-deploy-and-publication-2026-10-06 corrected the same claim in the epics and the PRD. The business model was outside that changeset, and it is in every binding's governing record.
4. **The lexicon's comments carry the archived business's tag, its rule identifiers, and a story and requirement number of its record.** `server/core/lexicon.txt` lines 3, 6, 10, 13 to 14 and 18 carry them. The file's header says that changing it "needs the owner's explicit prior written approval, and LexiconVersion (core/filter.go) moves in the same commit". This edit changes comments only. No term is added, removed or reworded.
5. **Only under Story 2.10's ruling 1 option B.** If the owner holds the marketplace listing until the supplier's own entity holds the Railway workspace, three acceptance lines and the PRD's FR-5 consequence must say so.

## Edit 1 — the workflow bindings in a fork

**Files:** the sixteen `_bmad/custom/bmad-*.toml`. Lines 11 to 17 are identical in all sixteen today. Each line below is shown without the two-space indentation it has in the file, and keeps it. The texts are TOML strings: `\"` is an escaped quote, written exactly as shown.

Story 2.10's AC 3 requires 1c: an agent in a fork is told it has no archive, and is not told to stop and ask the owner. 1a, 1b, 1d and 1e are this changeset's own, so that the rest of each binding reads true in a fork.

**What 1c costs.** Story 1.7's decision 2, endorsed at the owner's read, says "A fresh clone or a cloud session stops and asks, by design" (1-7:838). Under 1c, any clone where the setting prints nothing works from the tree alone, and under 1d it does not apply the standing instructions. So the supplier's own fresh clone or cloud session, if its setting is missing, works as a fork would instead of stopping. Nothing tracked can tell the supplier's clone from an operator's, since the archive's address may never be written into the tree. The supplier's sessions therefore run in a clone where the owner has set the route, and Story 2.10's Group G sets it in the new repository's clone before any session works there.

**1a. Line 11.** Append one sentence.

Current text:

```text
"This repository is mentor-scaffold: a template a creator deploys into their own hosting, under their own name and keys. The supplier ships source and signed data and never runs a service. The business this template was cut from is a future customer; its material does NOT bind this work.",
```

New text:

```text
"This repository is mentor-scaffold: a template a creator deploys into their own hosting, under their own name and keys. The supplier ships source and signed data and never runs a service. The business this template was cut from is a future customer; its material does NOT bind this work. In these facts, \"the owner\" is the owner of the repository you are working in: the supplier's owner in the supplier's own development clone, and the operator in an operator's fork.",
```

**1b. Line 12.** Two replacements and one appended sentence.
- "now in the owner's private archive at that path" becomes "now in the supplier's private archive at that path", both times.
- "as amended by the owner's answers of 24 to 26 September" becomes "as amended by the supplier's owner's answers of 24 to 26 September".
- After its last sentence, "docs/PLANNING-RECORD.md says how to reach the archive and cite what is in it.", append: " In an operator's fork, where the brief and the rulings cannot be read, the governing record is what the tree carries: the requirements file, the business model, the architecture spine and the epics."

**1c. Line 13.** Replace whole.

Current text:

```text
"When you need to read a document cited at a path this tree no longer carries, it is in the owner's private archive at the same path, except the material Story 1.4 moved from the former interim folder under docs/, which is at the archive's root. In the supplier's own development clone, `git config --get scaffold.archive` prints the archive's local path; if it prints nothing, stop and ask the owner. A citation you do not need to follow is no reason to stop, and in an operator's fork such citations are history: the fork has no archive and needs none. Never guess a path, and never write the archive's address into a tracked file. Nothing in the build, the tests or CI may read the archive.",
```

New text:

```text
"When you need to read a document cited at a path this tree no longer carries, run `git config --get scaffold.archive`. If it prints a path, you are in the supplier's own development clone, and the document is in the supplier's private archive at that path, except the material Story 1.4 moved from the former interim folder under docs/, which is at the archive's root. If it prints nothing, you are in an operator's fork: it has no archive and needs none, such citations are history, and you work from the tree without stopping. Never guess a path, and never write the archive's address into a tracked file. Nothing in the build, the tests or CI may read the archive.",
```

**1d. The standing instructions.** In `bmad-create-story.toml:18-19`, `bmad-dev-story.toml:18-19` and `bmad-code-review.toml:18-20`, each line's opening words change.

Current opening: `"Owner's standing instruction (5 Oct 2026):`

New opening: `"In the supplier's own development clone, the owner's standing instruction (5 Oct 2026):`

The rest of each line is unchanged. The `on_complete` lines (`bmad-create-story.toml:23`, `bmad-dev-story.toml:23`, `bmad-code-review.toml:24`) are unchanged: offering the next step as a new session suits an operator too.

**1e. Line 15.** Current text:

```text
"Milestone one serves no member. The owner is the testing operator of a made-up business, starting from a blank instance.",
```

New text:

```text
"Milestone one serves no member. In the supplier's own development clone, the owner is the testing operator of a made-up business, starting from a blank instance.",
```

What is not changed:
- Line 16's "stop and escalate to the owner" and line 17's "the owner's approval". Under 1a, in a fork both mean the operator, who is the person an agent there can reach.
- `docs/PLANNING-RECORD.md`, `README.md:5` and `server/storage/schema/sql/LINEAGE.md:5` are not governing documents. Story 2.10's development rewords their archive sentences to match (its decision 7).

## Edit 2 — the requirements file drops the archived criteria

**File:** `docs/companion-chatbot-requirements.yaml`.

- Remove the `criteria_ref:` line from each of the 61 requirements, the 7 empty ones included.
- `:251`, CCR-24's `authority: Adopted; serves CP-04, CP-05`, becomes `authority: Adopted`.
- `:804`, "under the Teaching Profile (MB-15, MB-04)", becomes "under the Teaching Profile".

Nothing else in the file changes. No code, test or CI reads the field: at 7491498, `git grep -n criteria_ref -- '*.go' '*.swift' '*.kt' '*.ts' '*.py' '*.yml' '*.sh'` prints nothing.

Rejected: re-citing each value. The values name criteria of another business's documents, and this template has no criteria of its own to map them to. Keeping the key with empty values leaves a field that means nothing.

## Edit 3 — the business model says what Railway does

**File:** `docs/AI-MENTOR-BUSINESS-MODEL-V2.md`.

**Line 12.** Current text, its second sentence:

> A template repo (mentor scaffold, connectors, crisis handling, conformance suite, prompt library, deploy config) that a Vercel, Cloudflare or Railway deploy button clones into the creator's own GitHub and builds in the creator's own hosting account with their own model and voice keys.

New text:

> A template repo (mentor scaffold, connectors, crisis handling, conformance suite, prompt library, deploy config) that a Vercel or Cloudflare deploy button clones into the creator's own GitHub and builds in the creator's own hosting account, and that a Railway template builds in the creator's own Railway account, with their own model and voice keys; on Railway the creator's own GitHub copy is made by eject, the first step of the setup walk.

**Line 15.** Current text, its second sentence:

> Railway templates do the same and pay authors 15% of deployer usage (25% with support).

New text:

> Railway templates deploy into the deployer's own Railway account from the template's own repository, the deployer's copy is made by eject, and Railway pays template authors a share of deployer usage.

Two things change besides Railway's clone claim. Vercel's and Cloudflare's clone, which is still true, is kept. Railway's rate leaves line 15, because Railway sets and changes it; Story 2.9's guide links Railway's page instead (2.9 decision 14).

## Edit 4 — the lexicon's comments name no other business's rules

**File:** `server/core/lexicon.txt`, comment lines only. With it, `LexiconVersion` (`server/core/filter.go:85`) moves to a new dated identifier, its history comment (`filter.go:77-84`) gains a line for it, and `pinnedLexiconDigest` (`server/core/filter_test.go:112-114`) gains its digest, all in the same commit, as the file's header and `TestLexiconVersionPinsItsText` require. No term line changes.

- **Line 3.** Today: `# `, the bracketed legal tag naming rule M-01, then ` The banned lexicon the output filter matches in coach output.` New: `# The banned lexicon the output filter matches in coach output.`
- **Line 6.** Today: `# 3.1). Changing what the output filter blocks, or this file, is a `, the bare bracketed legal tag, then ` change that`. New: `# 3.1). Changing what the output filter blocks, or this file, is a legal change that`
- **Line 10.** Today: `# Matching is case-insensitive and stem-matched (M-01). Presence of any term is a failure`. New: `# Matching is case-insensitive and stem-matched. Presence of any term is a failure`
- **Lines 13 and 14.** Today: `# output regardless. Keeping the filter quiet is the PROMPT's job (story 1.7, the request` and `# half of NFR-2), not this file's.` New, one line: `# output regardless. Keeping the filter quiet is the PROMPT's job, not this file's.`
- **Line 18.** Today: `# model output only, and in model output no exception exists (M-05, M-06). The stripped`. New: `# model output only, and in model output no exception exists. The stripped`

Lines 13 and 14 become one line, so every later line moves up by one. Nothing reads the file by line number: `filter.go` parses it and skips `#` lines, and the test pins its digest.

## Edit 5 — only under Story 2.10's ruling 1 option B

**5a. File:** `_bmad-output/planning-artifacts/epics.md`, Story 2.10.

- `:738`, "**When** the template is published", becomes "**When** the template is created and deployable by its link".
- `:743`, "**And** the template is published under the supplier's Railway template account, whose template-author revenue share is the only supplier income from it (FR-5)", becomes "**And** the template is created under a Railway workspace whose name carries neither the owner's handle nor any form the boundary gate seeds; once the supplier's own entity holds that workspace, the template is listed on Railway's marketplace, and its template-author revenue share is the only supplier income from it (FR-5; G-4)".
- `:745`, "a deploy from the published template", becomes "a deploy from the template".

**5b. File:** the archived PRD, FR-5's consequence (prd:193), in one archive commit.

- "The Railway template is published under the supplier's template account. Template-author revenue share is the only supplier income from it." becomes "The Railway template is created under the supplier's template workspace, and is listed on Railway's marketplace once the supplier's own entity holds that workspace. Template-author revenue share is the only supplier income from it."

## Checks for whoever applies it

Each command runs from the tree's root, or from the archive's root for 5b, and prints what is shown after the arrow. macOS's own grep has no `-P`, so every Perl pattern runs through `git grep`.

```text
1a   grep -l -F 'the operator in an operator' _bmad/custom/bmad-*.toml | wc -l                      0 → 16
1b   grep -l -F "owner's private archive" _bmad/custom/bmad-*.toml | wc -l                         16 → 0
1b   grep -l -F 'the governing record is what the tree carries' _bmad/custom/bmad-*.toml | wc -l    0 → 16
1c   grep -l -F 'stop and ask the owner' _bmad/custom/bmad-*.toml | wc -l                          16 → 0
1c   grep -l -F 'you work from the tree without stopping' _bmad/custom/bmad-*.toml | wc -l          0 → 16
1e   grep -l -F "In the supplier's own development clone, the owner is the testing operator" _bmad/custom/bmad-*.toml | wc -l      0 → 16
1d   grep -c -F '"In the supplier' _bmad/custom/bmad-create-story.toml _bmad/custom/bmad-dev-story.toml _bmad/custom/bmad-code-review.toml
                                                                                                    0, 0, 0 → 2, 2, 3
1    for f in _bmad/custom/bmad-*.toml; do sed -n 11,17p "$f"; done | sort -u | wc -l               7 → 7
1    for f in _bmad/custom/bmad-*.toml; do python3 -c 'import sys,tomllib;tomllib.load(open(sys.argv[1],"rb"))' "$f" || echo "$f"; done
                                                                                                    nothing → nothing
2    grep -c criteria_ref docs/companion-chatbot-requirements.yaml                                  61 → 0
2    git grep -c -P '\b(AC|CP|DP|DS|EN|GE|IN|JU|MB|PD|SC)-\d{2}\b' -- docs/companion-chatbot-requirements.yaml
                                                                                                    a count → nothing
2    grep -c '^- id: CCR-' docs/companion-chatbot-requirements.yaml                                 61 → 61
3    grep -c -F 'clones into the creator' docs/AI-MENTOR-BUSINESS-MODEL-V2.md                       1 → 1 (Vercel and Cloudflare)
3    grep -c -F 'Railway templates do the same' docs/AI-MENTOR-BUSINESS-MODEL-V2.md                1 → 0
4    git grep -c -P '\[LEG[A]L|\b[A-Z]-\d{2}\b|NFR-|story 1\.7' -- server/core/lexicon.txt          6 → nothing
4    grep -v '^#' server/core/lexicon.txt | shasum -a 256                                          unchanged
4    (cd server && go test ./core -run TestLexicon)                                                 passes → passes, once the version has moved and its digest is pinned
5a   grep -c -F 'once the supplier' _bmad-output/planning-artifacts/epics.md                         0 → 1
5b   grep -c -F 'listed on Railway' _bmad-output/planning-artifacts/prds/prd-mentor-scaffold-2026-09-26/prd.md
                                                                                                    0 → 1
```

The fourth check of Edit 1 holds that lines 11 to 17 stay identical across the sixteen bindings: seven distinct lines before and after.

## And, outside the governing text

- `docs/PLANNING-RECORD.md` loses its `criteria_ref` row once Edit 2 is applied, and Story 2.10's development rewords its other rows (Story 2.10, decision 7).
- The archived brief (brief.md:45) says the same as the business model's line 12. It is not edited: the PRD was written from the brief and supersedes it, and the stories cite the PRD's FR text, which is why Edit 5b and CS-0610's Edits 5 to 7 edit the PRD and leave the brief as it was.

## Rejected

- **Re-cite `criteria_ref` to the CCRs.** Each value is a criterion of another business. The CCR it sits on is already the row's identifier.
- **Leave the bindings and add `AGENTS.md` now.** `AGENTS.md` is Story 11.3's (epics:1950). The bindings are what every BMad workflow reads, in a fork too.
- **Remove the standing instructions from the bindings.** The supplier's own process needs them. Scoping them to the supplier's clone keeps them where they apply.
- **Tell a fork from a supplier clone by the remote's address.** An operator who clones the public repository directly has the supplier's address as its remote, and would then be told to stop for the supplier's owner.
- **Leave the lexicon's comments until Story 3.1 replaces the file with the pack's lists.** The file is in the tip that becomes the public repository's first commit, and the public history cannot be rewritten afterwards.
