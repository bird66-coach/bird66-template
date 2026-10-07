---
baseline_commit: 7491498
---

# Story 2.10: Publish the template from a new repository

Status: done

<!-- Created 7 October 2026 by bmad-create-story against 7491498, which is main after Story 2.9's code review merged (#152). Every cite below is against 7491498 unless it names the archive or a URL.

Four parallel read-only extractions, each made against the tree and none taken from an older draft:
- **The governing text:** epics:729-746 and every later story that reads the published template; the spine's AD-13, AD-19 to AD-24 and AD-28; the archived PRD's FR-5, FR-6, FR-81, FR-91, D-15, G-1, G-4, §7.1, §10 and SM-1; the requirements file; the business model, the brief and the rulings files on publication; the sixteen workflow bindings; Story 1.7's Ruling 3 and Story 1.8's Rulings 1 to 3 and decisions 10 and 14.
- **The code tree:** every legal tag, section citation, rule identifier and `criteria_ref` value, with what reads each; the boundary gate and denyscan's history mode; CI and its shape test; what reads `_bmad-output/`, `_bmad/`, `docs/` and `.claude/`; what in the tip is not ready to be public; a boundary scan of historical trees.
- **Railway and GitHub as they are today:** Railway's documentation read whole on 7 October 2026 (https://docs.railway.com/llms-full.txt), its help forum, and GitHub's documentation and terms.
- **The prior records:** Stories 1.6 (archived), 1.7, 1.8, 2.8 and 2.9 read whole, and every `deferred-work.md` line that names this story or publication.

**The owner's instruction.** The standing instruction of 5 October 2026 holds: "take the story's routine decisions yourself … record each decision in the story file with the options, the choice and the reason … This does not lift the escalation and governing-document facts" (the workflow's persistent facts). Every engineering choice below is a decision taken and recorded. Two questions are the owner's: who holds the template's earnings before the supplier's own entity exists, and whose identity the public history carries. Five governing-text edits, the fifth conditional on the first ruling, are in one changeset, `docs/decisions/CHANGESET-publication-2026-10-07.md`, PROPOSED. Status stays `drafted` until the owner rules.

**Validation.** Three rounds, each by fresh read-only agents.
- **Round one, three agents.** A citation validator checked every cite and count and found 3 wrong and 13 imprecise. A ruling and completeness skeptic found 1 blocker (vendor files published with no licence notice), 7 wrong, 4 ambiguous and 10 minor; among them, the first draft's licence ruling re-put a question the owner's approval of AC 5 already answered, and CS Edit 1c reversed an endorsed decision without saying so. A design skeptic found 1 blocker (a mutation row that pushed a seed to the public repository), 9 wrong, 6 ambiguous and 9 minor.
- **Round two, on the rewrite, two agents.** The design skeptic found 2 blockers in round one's own fixes (the changeset's commit read whole before the clean-up; the scratch repository's pushes undefined), 5 wrong, 6 ambiguous and 6 minor. The ruling skeptic applied CS to scratch copies, found every check printing what it claims, and found 4 wrong, 4 ambiguous and 10 minor.
- **Round three, narrow.** It covered only what round two introduced: the group order, the scratch repository, the two history passes, the self-test's structure, Edit 1e, the deploy order and the link test. It found no blocker, 8 wrong, 1 ambiguous and 8 minor.

Every finding was applied or answered in this file and the changeset. -->

**This file names no other business and not the owner.** "From then on, scaffold planning documents and stories name no other business" (D-15), and not the owner (CCR-59). It also never writes the bracketed legal tag whole, or the archived legal policy's three-letter short name as a word, since decision 3 makes the gate refuse both. The tag is "the bracketed legal tag", and its pattern is written `\[LEG[A]L\b`, which matches the tag and not itself.

**How this file cites.**
- `prd:` the archived PRD; `spine:` the architecture spine; `epics:` `epics.md`.
- `dw:` `deferred-work.md`; `1-8:` and the like, a story file in this tree; `A1-6:` the archived Story 1.6.
- `CS:` the changeset this story brings; `CS-0610:` CHANGESET-deploy-and-publication-2026-10-06.
- `RW:` Railway's documentation, by page, read 7 October 2026; `GH:` GitHub's documentation, by page, read 7 October 2026.
- Code as `path:line` under the repository root.

## Owner rulings taken at the read — 7 October 2026

Put one at a time on PR #153, as below.
- **Ruling 1: option A.** The template is published to Railway's marketplace now, from a neutrally named workspace of the owner's Railway account, as AC 5 says. Its earnings accrue there until the supplier's own entity holds a workspace, and Railway's support then moves the template. The owner answers, or leaves, the support queue. CS Edit 5 is not applied.
- **Ruling 2: option A.** A neutrally named machine account authors and pushes every commit and opens every pull request in the public repository. If decision 13's test shows GitHub names the merger in a squash commit, merges run through it too. The identity pass reads every commit's author and committer (decision 5).
- **Question 3: CS Edit 1 approved,** 1a to 1e, with its stated reversal of Story 1.7's decision 2 for the supplier's clones that lack the archive setting.
- **Question 4: CS Edits 2 and 4 approved.** The approval of Edit 4 is the owner's explicit prior written approval that `server/core/lexicon.txt`'s header asks for, for its comment lines only.
- **Question 5: CS Edit 3 approved.**

Rejected: ruling 1 option B; ruling 2 option B and the first-commit-only route. Group B applies Edits 1 to 4. The section below is kept as it was put.

## For the owner's read

Two rulings and three changeset questions, put one at a time when this file's pull request opens. Everything else here is a decision taken and recorded, and can be overturned.

**Already settled by the record, so not put again.**
- **A public repository with no licence yet, published for the template-author share and deployed by an account that is not a contributor.** The owner approved AC 5 and AC 7 on 6 October (2-9:37; CS-0610:86, :88), when the PRD already said "The licence that requires the gates does not exist yet" (prd:1051). G-1 blocks "Licensing any operator" (prd:1073), and no step of this story licenses one.
- **Removal of the identifiers.** AC 2 allows removal or re-citation, and decision 2 chooses removal. It is Story 1.7's option C, rejected then for 1.7's time (1-7:723). Once the first public commit is pushed it cannot be undone.

1. **Who holds the template's earnings and its support queue until the supplier's own entity exists.** AC 5 publishes the template "under the supplier's Railway template account" (epics:743). Railway has one account per person, and a template's author is the workspace that publishes it (fact 12). Railway pays the share as Railway credits by default, or in cash through Stripe Connect (RW templates/kickbacks), and only a workspace admin withdraws it (RW projects/workspaces). Deployers post questions to the template's queue, and the full share needs them answered (RW templates/kickbacks). G-4 asks counsel about "The supplier as an entity separate" from the archived business's company (prd:1076), and no entity is recorded. Until one exists, the workspace is in the owner's own Railway account, so the earnings are the owner's. A template moves between workspaces only through Railway's support (RW templates/best-practices).
   - **Both options cost a name.** The workspace's name is public as the template's author. A neutrally named workspace beside the owner's default one needs Railway's Pro plan, at Railway's current price; otherwise the template's author is the default workspace's name, renamed under decision 9 if Railway allows it. The template is created in that workspace under either option.
   - **Option A (recommended): publish to the marketplace now, as AC 5 says.** The template is published from the neutrally named workspace (decision 9). Its earnings accrue there until the supplier's entity holds a workspace, and Railway's support then moves the template.
     - **Cost:** the share is the owner's personal income until then, and the owner answers, or leaves, the queue.
   - **Option B: list on the marketplace only once the supplier's entity holds the workspace.** The template is created and deploys by its link, which the README's button carries, so AC 7 is still shown. Nothing is earned until then. CS Edit 5 rewrites AC 5's line and two others, and FR-5's consequence in the archived PRD.
     - **Cost:** two governing edits, and the listing waits on the entity.
2. **How the public history stays free of the owner's name.** Story 1.8's Ruling 1 was taken on the ground that "The public repository then holds no archived material, handle or working name in any commit or ref" (1-8:1011). Its acceptance line covers only the account's name (epics:739). Every commit in this repository carries the owner's full name and an address that holds the handle, and both are boundary seeds (Ruling 2). GitHub shows the account that opens, reviews, merges or pushes. Which account a squash commit names is not settled by GitHub's own pages, so decision 13 settles it in a private scratch repository before the first public merge.
   - **Option A (recommended): a machine account does everything public.** A neutrally named machine account (decision 9) authors and pushes every commit, opens every pull request, and, if decision 13's test shows GitHub names the merger, merges too: the owner runs the merge in a shell signed in as that account. The history scan reads every commit's author and committer against the seeds (decision 5).
     - **Cost:** a second identity, whose credentials the owner keeps on this machine. GitHub's terms allow a machine account "only … for running a machine" (GH terms of service B.3); merges run through it by the owner may not fit that wording. Reviews by the owner's own account would show the handle on pull-request pages.
   - **Option B: the owner's own account, with a neutral name in commits.** Agents commit under a neutral name and an address that resolves to no personal account. The owner opens, merges and pushes as himself. The history scan reads identities as under A.
     - **Cost:** the handle shows publicly on every pull request, review, push and run the owner's account makes. Under B the owner both opens and merges, so if decision 13's test shows a squash commit names either the pull request's author or its merger, B cannot keep commits neutral, and this ruling returns.
   - **Rejected: only the first commit neutral.** It contradicts the ground Ruling 1 was taken on.
3. **CS Edit 1: the bindings in a fork.** AC 3 requires Edit 1c: an agent in a fork is told it has no archive, and is not told to stop and ask the owner (epics:741). Edits 1a, 1b and 1d are the changeset's own, so the rest of each binding reads true in a fork: "the owner" means the repository's owner, the archive is the supplier's, and the standing instructions apply in the supplier's clone only.
   - **What it reverses.** Story 1.7's decision 2, endorsed at its read: "A fresh clone or a cloud session stops and asks, by design" (1-7:838). Under 1c, the supplier's own clone with no archive setting works from the tree like a fork, instead of stopping. Nothing tracked can tell the two apart, since the archive's address may never be in the tree. So every supplier session runs in a clone where the owner has set the route (G5).
   - **What it adds.** In a fork, the governing record becomes what the tree carries: the requirements file, the business model, the spine and the epics (Edit 1b). Line 15's test-operator sentence applies in the supplier's clone only (Edit 1e).
   - Recommended.
4. **CS Edits 2 and 4: the archived business's identifiers in two guarded files.** The requirements file drops `criteria_ref` from its 61 rows and two prose citations of the same criteria. The lexicon's comment lines drop their tags and rule identifiers, with `LexiconVersion` moving and no term changing. Both need the owner's approval: the first is the legal floor, and the second's own header asks for "the owner's explicit prior written approval". Each can be approved or refused on its own. Recommended: both.
   - **If Edit 2 is refused,** the 54 values stay in the first public commit, on the owner's word.
   - **If Edit 4 is refused,** the lexicon keeps two tags, so decision 3's rule 1 cannot land and AC 2 is not met. The story then stops before the move.
5. **CS Edit 3: the business model says what Railway does.** Line 12's Railway clone becomes eject, keeping Vercel's and Cloudflare's clone, which is true. Line 15 says Railway templates deploy into the deployer's own account from the template's repository and pay authors a share, without Railway's rate, which Railway sets. Recommended.

**Owner work, which blocks nothing in Groups A to F.** The owner creates the GitHub organisation, the machine account under ruling 2 option A, the empty public repository, and the Railway workspace, each named under decision 9. The owner runs the push that publishes, sets the new repository's protection, builds the template in Railway, and arranges the deploy by another person's account (decision 12). Each step is handed over as one command or one list of clicks.

## What the tree, Railway and GitHub hold that the acceptance text assumes

1. **The identifiers are more than the record counted.** Measured at 7491498. Each command runs from the root:

   ```text
   tag lines, files       git grep -c -P '\[LEG[A]L\b' | awk -F: '{l+=$NF; f++} END {print l, f}'        692 95
   the same, outside the planning record
                          git grep -c -P '\[LEG[A]L\b' -- ':(exclude)_bmad-output' ':(exclude)docs' | awk -F: '{l+=$NF} END {print l}'      678
   section citations      git grep -P '(?i)constitution §|\bPRD §|\bPRD FR-\d|\bL[P]G\b' -- ':(exclude)_bmad-output' ':(exclude)docs' ':(exclude)server/storage/schema/sql/LINEAGE.md' | wc -l     107
   bare rule ids          git grep -P '\b[RSMTFXECG]-\d{2}' -- server ios android tts web pack ':(exclude)*.md' | grep -v -F '[LEG''AL' | wc -l    316
   D-class ids in code    git grep -P '\bD-\d{2}' -- server ios android tts web pack | wc -l                                  157
   criteria_ref values    grep -c "criteria_ref: [A-Z]" docs/companion-chatbot-requirements.yaml                              54
   ```

   - The record's counts were 731 lines in 102 files (1-7:799) and 673 in 90 (CS-0610:19). Neither command was recorded. These are this story's.
   - Eight tags break across a line, the bracket on one line and the rule on the next (for example `ios/Mentor/Session/SessionView.swift:1062`). A pattern that needs the rule number on the same line misses them.
   - Lower case "constitution §" is the common form: 49 of 77 lines in the whole tree, 46 of 69 outside the planning record and `LINEAGE.md`. "PRD FR-35" in the clients cites the archived business's PRD, not this template's FR-35 (`docs/PLANNING-RECORD.md:30`), so each "PRD" citation is read before it is touched.
   - The D class collides. The archived policy's D identifiers are zero-padded or above 15 (`D-01`, `D-02`, `D-16`, `D-21`, with sub-points like `D-16.1`). This template's own D-10 to D-15 appear in `server/storage/schema/sql/schedule.json` and the schedule's tests.
   - Two secret-shaped test fixtures contain `C-00` inside longer words (`server/storage/migrate/migrate_test.go:28`, `server/storage/secret/secret_test.go:13`).
2. **Almost every tag is a comment.** The exceptions:
   - one runtime log line on each client, `android/app/src/main/kotlin/example/mentor/capture/CaptureEngine.kt:382` and `ios/Mentor/Capture/CaptureEngine.swift:494`, which no test asserts on;
   - about forty test failure messages, in Go, Swift and Kotlin tests. No test uses a tag as a search needle, no test name carries one, and no source-reading test depends on comment text or on line numbers in the files Group B edits.
   - Nothing is shown to a member, stored, sent, or in SQL.
3. **The lexicon is pinned.** `server/core/lexicon.txt` carries the tag on two comment lines, rule identifiers on three, and a story and requirement number of the archived record on two. Its SHA-256 is pinned under `LexiconVersion` (`server/core/filter_test.go:112-124`; `server/core/filter.go:85`), and its header bars any agent edit without the owner's written approval (`lexicon.txt:6-8`). The version's literal appears only at `filter.go:83, :85` and `filter_test.go:113`. → CS Edit 4.
4. **Nothing reads `criteria_ref`.** No code, test or CI file names it or the requirements file. → CS Edit 2.
5. **Counsel has not answered G-4.** The archive and the tree hold the question and pointers to it, and no answer. G-4 blocks "Licensing, and [the archived business] as a customer" (prd:1076), not publication (1-7:209). So the acceptance text's default holds: the identifiers go before the first public commit (epics:740). → decision 2.
6. **The boundary gate reads the index only, and cannot hold a pattern.**
   - It reads `git ls-files -s -z` and each blob through `git cat-file --batch` (`server/cmd/boundary/main.go:367-459`). Its CI checkout is shallow (`.github/workflows/ci.yml:320-333`).
   - Seeds are salted hashes of exact normalised phrases of at least eight letters and digits (`server/cmd/boundary/normalise.go:46-49`). The tag with a rule number (the five-letter word, a letter and two digits) normalises to exactly eight, so each rule could be seeded one row at a time, but the bare bracketed tag (five) cannot, and the word "legal" is on 141 other lines.
   - Story 1.8's decision 14 allows "either hashed rule labels on this list or a plain pattern" (1-8:1117). → decision 3.
7. **denyscan's history mode is the model.** `-history REV -exclude REV` refuses a shallow clone, drops an exclusion that does not resolve and then reads everything reachable, reads merges against their first parent, reads every commit's message, and exits 2 only when it read nothing and excluded nothing (`server/cmd/denyscan/history.go:48-153`). CI builds the exclusion four ways by event (`ci.yml:152-177`), with `fetch-depth: 0`. → decision 4.
8. **This repository's history cannot pass a history scan.** Story 1.8's merge tree (0397a0d) has 0 seed hits. Story 1.7's merge tree (db9f1d4) has 12, and the tree just before it (5369b7e) has 1,492. A history scan with an exclusion that does not resolve would read all of them. The whole first-parent history is 161 commits and 4,511 changed blobs; the tip scan takes about 16 seconds. → decision 4.
9. **CI's shape test pins every step condition.** `stepIfs` is an exact list (`server/cmd/requiredchecks/workflow_test.go:217-236`), so a second step guarded by `if: ${{ !cancelled() }}` needs a second entry. A new line in a job needs its `checkingLines` entry (`:238-281`). The boundary job's timeout is 10 minutes (`:299-304`). No `secrets` or `vars` expression is allowed (`:533-546`). denyscan's history step is pinned by `TestTheHistoryScanReadsThePushsCommits` (`:581-598`).
10. **What reads the planning record.** Four files read the UX contract under `_bmad-output/`, by five paths: `server/core/theme_test.go:16`, Android's `TokenParityTest.kt:40` and `ContractLabelsTest.kt:46`, and `android/app/build.gradle.kts:130-150`. `server/cmd/deploysmoke/guide_test.go:13` reads `docs/setup-guide.md`. Nothing reads `_bmad/`, `.claude/`, `docs/decisions/` or the requirements file. → decision 6.
11. **What else in the tip is not neutral, or carries another's work.**
    - `ios/Mentor.xcodeproj/project.pbxproj:274, :301, :327, :345` set `DEVELOPMENT_TEAM` to the owner's Apple developer team, at target level. `ios/Dev.xcconfig`, the project-level base, includes an untracked `Local.xcconfig`. CI builds with `CODE_SIGNING_ALLOWED=NO` (`ci.yml:226`). → decision 7.
    - `README.md:5`, `docs/PLANNING-RECORD.md:3` and `server/storage/schema/sql/LINEAGE.md:5` speak of "the owner's private archive". `docs/PLANNING-RECORD.md:38` says to "ask the owner for the archive". The README's supplier pack section gives the supplier's own signing steps. → decision 7.
    - No root licence file exists. → settled above.
    - The vendor's BMad files under `.claude/skills/` and `_bmad/` (953 files: BMad 6.10.0, and its test-architecture and creative-intelligence modules, per `_bmad/_config/manifest.yaml`), and `android/gradle/wrapper/gradle-wrapper.jar`, carry no licence notice in the tree. The fonts have theirs beside them, and the web build's bundled runtime is listed in `server/transport/web/static/licences/bundled.md`. → decision 15.
    - The forms scan finds one line, `.claude/skills/bmad-agent-analyst/customize.toml:43`, the vendor false hit Story 1.8 recorded and did not seed (1-8:77; 1-8:618).
    - The tracked voice sample, `tts/voices/stock.wav`, is MIT-licensed and has its licence file. The sample whose licence barred redistribution is only in history.
12. **Railway has one account per person, and the template's author is a workspace.** "Users are only allowed one account per person" (RW access/accounts). "The template author appears as the name of the workspace that created and published it", and "the author is publicly visible" (RW templates/best-practices). A new workspace needs the Pro or Enterprise plan (RW projects/workspaces); without one, the account's default workspace carries the name. Moving a template between workspaces is by support only (RW templates/best-practices). → decision 9, ruling 1.
13. **Publishing is a marketplace act, and income has two routes.**
    - "Your template will not be available on the template marketplace, nor will be eligible for a kickback, until you publish it" (RW templates/create). An unpublished template still has a link that deploys it.
    - First publication needs an overview (RW cli/templates).
    - Railway also pays a referral commission on the invoices of an account a referral link brought (RW access/accounts; RW community/affiliate-program). Railway's own pages show it as `?referralCode=` on a deploy link (the example link in RW templates/metrics). → decision 10.
14. **The button names the template by a code that exists only after the template.** Railway's documented form is `[![Deploy on Railway](https://railway.com/button.svg)](https://railway.com/new/template/<code>?utm_medium=integration&utm_source=button&utm_campaign=<name>)`, and newer pages use `railway.com/deploy/<code>` (RW templates/publish-and-share). The template sources a repository that must already exist, so the button comes in a later commit. → decision 11.
15. **A deploy whose project has no contributor never autodeploys.** "Public repositories where no project member has contributor access cannot use autodeploy" (RW deployments/github-autodeploys). The deployer applies an update by its notice (RW templates/updates) or by "Deploy Latest Commit". A project whose member is a contributor can autodeploy every push. → decision 12.
16. **Eject is per service, and two services may eject to two repositories.** No Railway page covers two services from one repository. One forum report from 2024 says each eject made its own repository. Eject creates the repository in the deployer's GitHub, and its visibility is not documented. → decision 12.
17. **A moved or renamed repository breaks every deploy's link.** "The webhook linkage will break because the underlying GitHub repository ID changes" (Railway staff, 30 March 2026, station.railway.com). → decision 9.
18. **GitHub.** One free personal account per person, plus a machine account "only … for running a machine" (GH terms of service B.3). An organisation's membership is private by default. Rulesets and required checks work on a free organisation's public repository. Standard runners are free on public repositories, macOS included. Workflows from forks get no secrets and a read-only token. On a branch's first push, the push event's `before` is forty zeros (octokit's push payload examples). A commit pushed to a public repository stays reachable by its identifier after its branch is deleted. → decisions 4, 9, 13.

## Story

As an operator,
I want the template I deploy to come from a public repository that holds nothing of any other business in any commit,
So that I can fork it, deploy it and show it to anyone without inheriting another business's history.

## Acceptance Criteria

As epics:735-745 hold them today. The numbering is this file's own.

**Given** the deploy from Story 2.9, green on the development repository
**When** the template is published

1. **AC 1.** Development moves once to a new repository under an account or organisation whose name carries neither the owner's handle nor any form the boundary gate seeds, its first commit is the development repository's green tip at that moment, and the development repository stays private and is never published (Story 1.8's Ruling 1).
2. **AC 2.** Before that commit, the legal tags, the section citations in code and the `criteria_ref` values that cite the archived material are removed or re-cited, unless the owner has re-ruled (Story 1.7's Ruling 3), and the boundary gate refuses the tags' pattern in the form G-4's answer allows (Story 1.8's decision 14).
3. **AC 3.** The workflow bindings tell an agent in an operator's fork that it has no archive and needs none, without telling it to stop and ask the owner, by a changeset to the bindings (FR-91; the fork route owed by Story 1.7's code review).
4. **AC 4.** The boundary gate reads each push's range, as the secret scan does (FR-81; Story 1.8's decision 10).
5. **AC 5.** The template is published under the supplier's Railway template account, whose template-author revenue share is the only supplier income from it (FR-5).
6. **AC 6.** The README carries the template's deploy button.
7. **AC 7.** A deploy from the published template by an account that is not a contributor to the repository reaches the console sign-in, and a later push to the repository reaches that deploy only through the operator's own action (FR-5, SM-1).

**How each is read here.**
- **AC 1.** "The development repository's green tip" is main after this story's development pull request merges, with every CI job green on its push run. The first commit has no parent and holds that tip's tree (decision 8). "Any form the boundary gate seeds" is read through the forms scan, since the seeds are hashes; the owner names the account (decision 9). The repository's own name, the machine account's and the Railway workspace's are held to the same rule.
- **AC 2.** "Removed" (decision 2). "The form G-4's answer allows": G-4 has no answer, so the strictest form is taken, a plain pattern, which holds under any answer counsel gives (decision 3). "Story 1.6's workflow-comment rule is carried with it" (1-8:1117), as decision 3's rule 3.
- **AC 3.** CS Edit 1, question 3.
- **AC 4.** "As the secret scan does": the same exclusion, the same refusals and the same reading of merges, over each commit's changed files, paths and message (decision 4).
- **AC 5.** "The supplier's Railway template account" is a Railway workspace (fact 12), named under decision 9, in the owner's own Railway account until the supplier's entity holds one (ruling 1). "Published" is ruling 1's. "The only supplier income" is held by decision 10: no referral code on any link the tree ships.
- **AC 6.** The button, in the README's Deploy section, in a pull request after the template exists (decision 11).
- **AC 7.** Shown by a deploy from another person's Railway account, and a merged pull request that must not reach it until that person acts (decision 12).

## The design, as this story leaves it

```text
In this repository, one development pull request (Groups A to F):
  _bmad/custom/bmad-*.toml          CS Edit 1, if approved
  docs/companion-chatbot-requirements.yaml   CS Edit 2, if approved
  docs/AI-MENTOR-BUSINESS-MODEL-V2.md        CS Edit 3, if approved
  server/core/lexicon.txt, filter.go, filter_test.go   CS Edit 4, if approved
  epics.md and, in the archive, the PRD      CS Edit 5, under ruling 1 option B
  server/, ios/, android/, tts/     every tag, section citation and archived rule identifier removed (decision 2)
  the planning record and docs/     every quote of the tag and the policy's short name rewritten (decision 2)
  server/cmd/boundary/              + the pattern rules (decision 3); + -history and -exclude (decision 4)
  .github/workflows/ci.yml          boundary job: fetch-depth 0, the history step
  server/cmd/requiredchecks/workflow_test.go, ci/required-checks.tsv   the step's pins and row
  server/cmd/deploysmoke/           + TestTheRailwayLinksCarryNoQuery (decision 10)
  ios/Mentor.xcodeproj/project.pbxproj   no DEVELOPMENT_TEAM (decision 7)
  README.md, docs/PLANNING-RECORD.md, LINEAGE.md, docs/setup-guide.md   decision 7's wording
  THIRD-PARTY-NOTICES.md            NEW: the vendors' licences (decision 15)
  this file, sprint-status.yaml, deferred-work.md   the record so far
In the archive, one commit:
  MANIFEST-story-2-10.tsv           every removed identifier: path, line, the text removed
The move (Group G): a parentless commit of the merged tip's tree, pushed to the new repository's main
In the new repository, pull requests (Groups H and I):
  server/cmd/boundary/              + the identity pass (decision 5)
  README.md                         + the deploy button (decision 11)
  docs/setup-guide.md               the template as built, its link, eject as walked (decision 12)
  this file, sprint-status.yaml, deferred-work.md   the record
```

Nothing else changes: not a route, not the schema, not the web build, not the image, not the deploy check.

### Decisions

1. **Nothing the changeset governs is touched before it is ruled, and its commit comes after the clean-up.** Group B applies whichever CS edits the owner approves. It follows Group A's removals, because from Group D on the gate reads every commit on the branch whole, and Edit 4 touches `server/core/filter.go` and `filter_test.go`, which hold tags until Group A cleans them.
   - **If Edit 1 is refused,** AC 3 is not met, and the story stops before the move: the bindings would ship telling every fork to stop.
   - **If Edit 2 is refused,** the 54 values stay, and the record says the first public commit carries them on the owner's word.
   - **If Edit 4 is refused,** the lexicon keeps two tags, rule 1 of decision 3 cannot land, AC 2 is not met, and the story stops before the move.

2. **The identifiers are removed, not re-cited.**
   - **What is removed:**
     - every bracketed legal tag;
     - every section citation of the archived business's documents, "Appendix A" and "Amendment 2" of the archived policy among them (`server/core/filter.go:77-78`): "constitution §" in either case, "PRD §" and "PRD FR-" where they cite that business's PRD, and the archived policy's three-letter short name in capitals, as a word;
     - every bare rule identifier of the archived policy: the letter classes R, S, M, T, F, X, E, C and G with two digits and an optional letter or sub-point, and the D class where it is zero-padded or above 15 (`D-0\d`, `D-1[6-9]`, `D-[2-9]\d`, with sub-points). `D-10` to `D-15` are read by hand: they are this template's own decisions unless the line cites the archived policy.
   - **What stays:** citations of this template's own documents, each kept by a keep-list with its reason:
     - `server/storage/schema/sql/LINEAGE.md:69, :70, :76` and `docs/setup-guide.md`'s "PRD §7.1";
     - every AD, FR, NFR, CCR, SM, UX-DR, D-1 to D-15 and G-1 to G-8 identifier of this template, and this repository's story numbers;
     - `server/storage/schema/sql/schedule.json`, untouched (every change to it needs the owner, Story 2.4's ruling 5);
     - the two secret-shaped fixtures of fact 1;
     - the short name in lower case inside the old migration file names `LINEAGE.md` lists (`:53`, `:58`, `:80`, `:90`, `:91`), and the gate's own absence control at `server/cmd/boundary/real_test.go:67`. Rule 2 is case-sensitive and does not see them.
   - **The planning record and `docs/`.** Story files, `deferred-work.md` and `docs/PLANNING-RECORD.md` quote the tag and use the policy's short name, which decision 3's rules 1 and 2 refuse. Each is rewritten in words, or with the pattern written `\[LEG[A]L\b` or `\bL[P]G\b`. The meaning does not change. This edits merged records, and only to keep the gate green.
   - **How:** a script removes the regular forms, with a trailing word boundary so fixtures are not cut (`\b[RSMTFXECG]-\d{2}[a-c]?\b`). Every remaining hit is read and edited by hand. The archive gets `MANIFEST-story-2-10.tsv`, listing each removal by path, line and text, so the supplier keeps the link from each guard to the rule it served. Nothing in the tree names the manifest's location.
   - **The runtime log line** on each client loses its tag, so the line each client logs changes. No test or reader depends on it (fact 2).
   - **Rejected: re-cite each identifier to the CCR it serves.** About 1,200 lines mapped by hand through the archived concordance, for links that each file's next rewrite redoes. The manifest keeps the old link for the supplier.
   - **Cost:** a guard's comment no longer names the rule it serves, until the story that next rewrites it cites a CCR.

3. **The gate refuses the tag by plain patterns.**
   - **Why a pattern.** A hashed form needs a row per rule and cannot hold the bare tag (fact 6). A pattern holds every form at once and carries nothing of the archived business: a bracket, a word and a boundary. Any answer counsel gives to G-4 is at most as strict.
   - **The rules.** `server/cmd/boundary` gains a package-level list of entries compiled in its source, never read from a file. Each entry has a fixed literal identifier, one pattern compiled on its own (never joined into one alternation, where a `(?i)` would leak into the case-sensitive rules), a path condition, and its own run-time sample. Each pattern is written so its own source text does not match it. The entries, grouped here as three rules:
     1. `tag`: the tag, `\[LEG[A]L\b`, in every tracked file and path;
     2. `short-name`: the archived policy's short name, `\bL[P]G\b`, case-sensitive, in every tracked file and path;
     3. in `.github/workflows/*.yml` and `*.yaml` only, Story 1.6's workflow-comment rule (A1-6:423-427, :549), as the archived labels of its aid list, one entry each: `workflow-constitution` `(?i)\bconstitution\b`, `workflow-section-sign` `\x{00A7}`, `workflow-rule-id` `\b[RSMTXEFCG]-\d{2}\b`, `workflow-tk` `\bTK-A\b`, `workflow-v01` `\bV-01\b`, `workflow-h3` `\[H3\]`, `workflow-appendix` `(?i)\bappendix d\b` and `workflow-amendment` `(?i)\bamendment [bc]\b`. Its aid list's `story N.N` and `ruling N` are left out, because this template's own stories and rulings use those forms. Rule 3 has no hit in `ci.yml` today.
   - **How it reads.** The same blobs and paths the seed scan reads, each blob as text, each pattern over the whole blob. A hit names the path, the line and the rule's number, and never prints the matched text.
   - **Its self-test.** Each entry's run-time sample is built from fragments. At start, each entry runs over its own sample, and the run exits 2 unless each hits. Dropping an entry drops its sample with it, and the unit test, which holds its own samples keyed by the fixed identifiers, sees the identifier missing. Rule 1's run-time sample carries a D-class rule number on the same line, so rule 3 never matches it; the bare and split forms are the unit test's.
   - **"Its own source"** means every file in `server/cmd/boundary/`, `_test.go` files included.
   - **Its summary.** The summary line gains `N pattern hits`. Exit 1 on any hit, as for a seed. The allow-list does not apply to a pattern hit.
   - **Rejected: hashed rule labels.** A row per rule, no bare tag, and a list of the archived business's rule numbers shipped to every fork.
   - **Rejected: patterns for every section-citation form.** "Constitution §" will be this template's own form once its constitution is written, and "PRD §" already is. Group A's closure scan removes them once, and review holds them after.
   - **Cost:** a template sentence that needs the policy's short name, or a workflow comment that needs "§", cannot be written.

4. **The gate reads each push's range, as denyscan does.**
   - **The flags.** `boundary -history REV [-exclude REV] ROOT`, parsed as denyscan parses them (`server/cmd/denyscan/main.go:233-293`): `-exclude` without `-history` is refused, and so is an empty value.
   - **Refusals and widening.** A shallow clone is refused with exit 2. An exclusion that does not resolve (the all-zero `before` of a first push, a base a force push made unreachable) is dropped with a line saying so, and every commit reachable from REV is read. As in denyscan, exit 2 for an empty read comes only when nothing was read and nothing was excluded, so an empty range with a resolved exclusion is exit 0.
   - **What a commit gives.** Two passes, as denyscan makes two, which must count the same commits:
     - the files: `git -c diff.renames=false log --raw -z --no-abbrev --root --no-renames --no-color --no-show-signature --diff-merges=first-parent --format='commit %H' --end-of-options REV ^EXCLUDE`, with the same hardened environment the gate's other git calls use. The output is `commit <sha>`, then the commit's file fields, all NUL-separated: the first field starts with a newline then `:`, each later one starts with `:`, each holds modes, ids and status, and each is followed by its path. An empty commit is a bare `commit <sha>` with no file fields. Each blob with status A, M or T is read whole at its path with the existing `catFile`, so a seed across a line break is found, as the tip scan finds it. A deletion gives nothing. Every added path is read as a path; a gitlink is read by its path only, never through `catFile`;
     - the messages: `git log -z --no-show-signature --format='%H%n%B' --end-of-options REV ^EXCLUDE`, under the same hardened environment, each message read as text.
     Seeds and patterns both run. Both list files, the seeds and the allow-list, are read from the index, as the tip scan reads them.
   - **Rejected: added lines only, as denyscan reads.** The gate's windows cross line breaks (Story 1.8's self-test wraps a seed across a newline), so an added-lines read misses a seed whose first half was already in the file.
   - **The allow-list.** History mode reads the allow-list from the tip and applies a row by path and digest. It reports no row as stale, since the tip scan judges staleness.
   - **The self-test** runs first in history mode too.
   - **The summary.** `boundary: N commits, N blobs, N paths, N messages read, N unallowed hits, N pattern hits, …, self-test passed`.
   - **CI.** The boundary job's checkout takes `fetch-depth: 0`. A second step, `if: ${{ !cancelled() }}`, builds the exclusion exactly as denyscan's step does (`ci.yml:152-177`: the same four branches, the event values through `env:`), builds its own binary with `go build -o "$RUNNER_TEMP/boundary" ./cmd/boundary`, since the first step may have failed before building, and runs `"$RUNNER_TEMP/boundary" -history HEAD -exclude "$exclude" ..`. `stepIfs` gains its second entry, `checkingLines` the new line, and `TestTheBoundaryHistoryScanReadsThePushsCommits` pins `fetch-depth: 0`, the four branches and the line. The timeout stays 10. The boundary row in `ci/required-checks.tsv` reads: "no seed phrase or identifier of the archived material, and no refused pattern, in any tracked file or path or in any commit the push or pull request brings; the gate's self-tests fired".
   - **In this repository.** A pull request's range is its branch's commits since `origin/main`, which resolves, so this repository's old history is never read. A default-branch push with an all-zero `before` cannot happen on an existing main. From Group D on, every commit of this story's branch is read whole (Traps).
   - **Cost:** a full clone per boundary run, as the denyscan job already takes.

5. **The identity pass.** Under either option of ruling 2, history mode also reads each commit's author name and address and committer name and address as text, against the seeds and patterns. It is added in the new repository's first pull request (Group H), because every commit in this repository carries the owner's name, so the pass would turn this repository's own runs red. Before the push, the publication commit's identity lines are written into a file in a scratch repository and scanned by the gate's tip scan and the forms scan (G2).

6. **The new repository carries the whole tip.** Ruling 1 says the first commit is "the green tip at that moment", and nothing in Story 2.10's text narrows it. So `_bmad-output/`, `_bmad/`, `.claude/skills/` and `docs/decisions/` go too, and the tests that read the UX contract keep their paths. This closes dw:315's open half.
   - **Cost:** story files cite this repository's pull requests and commits, which no operator can open. Ruling 1 accepted this cost (1-8:1018).
   - **Rejected: a narrower tip.** It would need the UX contract moved and four readers repointed (fact 10), and a ruling the record does not have.

7. **The tip's other wording.**
   - **The Apple team.** The four `DEVELOPMENT_TEAM` lines are deleted, not emptied: an empty target-level value would override the supplier's `Local.xcconfig`. `ios/Dev.xcconfig`'s comment says the team is set in `Local.xcconfig`. CI is unchanged, since it does not sign, and no test reads the setting. The check is that `DEVELOPMENT_TEAM` appears nowhere in `project.pbxproj`. The supplier's own device signing is the owner's step: `Local.xcconfig` is not in any worktree, so the owner adds the team line there and confirms a device build signs. Xcode writes a target-level team back into the project when a team is picked in its editor, so that change is never committed.
   - **The archive sentences.** `README.md:5`, `docs/PLANNING-RECORD.md:3` and `LINEAGE.md:5` say "the supplier's private archive". `docs/PLANNING-RECORD.md:38` gains CS Edit 1c's sentence for a fork. Its rows for legal tags, section citations and `criteria_ref` (`:29` to `:32`) become one row saying these were removed by this story and are listed in the archive's manifest, in words that hold neither the tag nor the short name.
   - **The supplier pack section** of the README stays. It is the supplier's process, written for anyone to read, and holds no secret.
   - **The seed list's header** keeps its archive commit identifier (`ci/boundary-seeds.tsv:21`). It is a hash, not an address.
   - **`.claude/skills/`** keeps the vendor's one false hit.
   - **The README says nothing about a licence.** Whether to state one is G-1's.
   - **The business model names the supplier's own working name.** It is the supplier's, not another business's, and the forms scan does not hold it. It stays.

8. **The publication commit.**
   - **Its tree** is the merged tip's: `git commit-tree "$TIP^{tree}"`, with no `-p`, so it has no parent and no history.
   - **Its message:** `mentor-scaffold: the template, from the development repository's green tip`. No other business, no owner, no story or pull-request number of this repository, no tag, no short name, and no skip directive.
   - **Its identity:** under ruling 2 option A, the machine account's name and its GitHub no-reply address, for author and committer; under option B, option B's neutral name and address.
   - **Before the push**, over a scratch clone holding only that commit: the boundary gate at the tip and in history mode with no exclusion; denyscan at the tip and in history; the forms scan over the tree and the message; and the identity scan of decision 5. Each scan fires on a plant first.
   - **The push** is `git push <new repository> <commit>:refs/heads/main`, never `--mirror`, `--all` or `--tags`. It publishes, so it is the owner's to run, as one command, in a shell signed in as ruling 2's account (memory: a canary push trips the classifier).
   - **After it,** this repository is frozen: no further pull request merges here, its protection stays, and it is never made public.

9. **The names.**
   - **The GitHub organisation, the repository, the machine account under ruling 2 option A, and the Railway workspace.** None carries the owner's handle or any form the forms scan finds. The owner chooses them; before each is created, the forms scan runs over the name with a plant fired first. The organisation's membership stays private.
   - **The repository is never moved or renamed after the template exists** (fact 17). The setup guide says so in a maintainer's note.
   - **The empty repository** is created with no README, no licence and no `.gitignore`, so its main has no commit before the publication push.

10. **No referral code, no tracking parameter.** The README's button and the setup guide's links to the template carry the template code and nothing else: no `referralCode`, no `utm_*`. Railway's documented button carries `utm_*` (fact 14); it is dropped. A test in `cmd/deploysmoke`, beside the guide test, reads every link to `railway.com` or `railway.app`, subdomains included, in `README.md` and `docs/setup-guide.md`, requires at least one, and refuses any with a query string (E3). The pull request that adds the button (I3) adds to the same test a literal assertion that the README holds a `/new/template/` or `/deploy/` link, in the same commit, so no switch is needed. This holds "the only supplier income" (AC 5) in what the tree ships.

11. **The button comes after the template.** The template sources the new repository, so it exists only after the push. A pull request in the new repository (I3) adds the button to the README's Deploy section, in Railway's documented form with the template's code and without the query string, and the template's link to the setup guide.

12. **The deploy that shows AC 7.**
    - **The deployer** is another person's Railway account. Its GitHub account may be connected, but must have no access to the new organisation. The owner's own account cannot be it: Railway allows one account per person (fact 12), and the owner's GitHub account owns the organisation. The deploy's usage is billed to that account, and the owner arranges how it is covered. The record names the deployer only as "a second person".
    - **The order.** The template exists (I1), the second person deploys (I2), and only then does the button's pull request merge (I3). That merge is the "later push" AC 7 needs.
    - **What it shows, before any eject:**
      - the deploy prompts only for the setup guide's variables, with their descriptions;
      - the generated domain serves the console's sign-in, and the migrator ends `Completed`;
      - after I3's merge, the deploy's services do not redeploy on their own; the deployer then applies the update or runs "Deploy Latest Commit", and only then does the new commit deploy.
    - **Eject, after that, walked once by the deployer:** the instance first, then the migrator. The record says whether the second eject reused the first repository or made another, and the ejected repository's visibility. The setup guide's first step is rewritten from what was seen: if two repositories were made, it says to eject the instance and point the migrator's source at that repository.
    - **Rejected: a single service with the migration as a pre-deploy command,** which would avoid the second eject. A pre-deploy command has the service's variables, so the superuser URL would sit in the instance's environment (2.9's AC 1 reading; AD-20).
    - **Cost:** AC 7 rests on a deploy the owner arranges with another person, as Story 2.9's AC 2 rested on an owner-run deploy.

13. **The new organisation's first steps,** handed to the owner as a list, before the publication push:
    - **The scratch repository.** A private repository of the organisation, with squash-only merging, as the public one will have, and no ruleset: a free organisation's private repository has none, and one would refuse push 1. Nothing of this repository's history goes there: no ref of this repository is ever pushed to the new organisation. Its pushes, in order:
      1. the publication commit of decision 8, as its main, which is a dry run of the public repository's first push: every job must go green, and that run is the control;
      2. a branch adding the canary (decoded from `canaryHex`, `server/cmd/boundary/main.go:55`) to a file, then a commit removing it, so the branch's tip is clean: the boundary job's tip step passes and its history step fails on the canary. This is mutation row 18;
      3. a branch cut from the scratch repository's main, not from the canary branch, from ruling 2's committing identity with a harmless change, opened as a pull request and merged by the route ruling 2 names; then `git log -1 --format='%an <%ae> | %cn <%ce>'` on the merge records which identities the squash commit carries: the pull request's author, its merger, or GitHub's own. The result decides how merges are made in the public repository.
      Before the scratch repository is deleted, each run's identifier, each job's conclusion, the boundary steps' last lines and the squash identity line are copied into the record, since the runs go with the repository.
    - **Its cost.** A private repository's Actions minutes come from the organisation's free allowance, and macOS minutes count several times over. If the allowance runs out, the remaining runs wait for its reset or for the owner to add minutes.
    - **The new repository's settings,** once the publication push has run: a ruleset on the default branch requiring a pull request, the `build gate` check, branches up to date, linear history, no force push and no deletion, with no bypass actor; squash merging only; Actions set to "Require approval for all external contributors", since one merged typo fix exempts a first-time contributor (GH managing-github-actions-settings-for-a-repository); secret scanning and push protection on.
    - **The working clone:** the owner clones the new repository, sets `scaffold.archive` with `git config --local`, and, under ruling 2 option A, signs `gh` and git in that clone into the machine account, with `user.name` and `user.email` set to its name and no-reply address. `gh api user --jq .login` names the machine account before any push.

14. **Railway's template, as built.**
    - It is built from the setup guide's tables, in the workspace of decision 9, sourcing the new repository's `main`, with every variable's description from the guide (dw:354). If Railway asks for its GitHub app on the new organisation, the owner installs it with access to that one repository.
    - Under ruling 1 option A it is published, with an overview taken from the README's opening; under option B it is not.
    - The 2.9 test template and its project, which source this repository, are deleted by the owner once the new template deploys.

15. **Every vendored work carries its licence notice.** Publishing distributes the vendor files this repository has only held privately (fact 11). A new root `THIRD-PARTY-NOTICES.md` lists each one with its version, its source and its licence's full text: BMad 6.10.0 (core and bmm), its test-architecture module at the manifest's version and commit, its creative-intelligence module likewise, and the Gradle wrapper. The manifest names a repository for the two modules; for core and bmm it names none, so their licence is read from the BMad method's own published package or repository at 6.10.0. The Gradle wrapper's licence is inside the jar (`META-INF/LICENSE`) and is listed too. `.claude/skills/` holds only BMad's skills (66 `bmad-*` directories). The fonts, the bundled web runtime and the voice sample keep the notices they already have.
    - **If any licence is not permissive, cannot be found, or forbids redistribution,** the story stops before the move and the owner rules.
    - **Cost:** none found.

### The tests

| Package | Test | Holds |
|---|---|---|
| `cmd/boundary` | `TestThePatternsRefuseTheirSamples` | from its own samples, keyed by the fixed identifiers, independent of the list: the list's identifiers are exactly the expected set; rule 1 hits a numbered, a bare and a split tag; rule 2 hits; each of rule 3's patterns hits inside `.github/workflows/` and none outside it |
| `cmd/boundary` | `TestThePatternsDoNotMatchThemselves` | every rule, with rule 3's path condition ignored, has no hit in the gate's own source files |
| `cmd/boundary` | `TestAPatternSelfTestFailureExitsTwo` | with a rule swapped in that cannot hit its sample, the run exits 2 and names the self-test |
| `cmd/boundary` | `TestAPatternHitFailsTheRun` | a scratch repository whose one file holds the canary, a tag numbered in the D class (so rule 3 cannot match it), and an allow row for the canary's digest at that path: exit 1, the canary allowed, exactly one pattern hit, the path and line named, and the matched text not printed |
| `cmd/boundary` | `TestHistoryReadsEachCommit` | in scratch repositories: a seed whose first half is in the file from an excluded commit and whose second half an in-range commit adds on the next line; a seed added then removed before the tip, found by history and not by the tip scan; a seed in a commit message; a seed in a path the range adds; a seed that only a merge commit adds, in its resolution, found by reading the merge against its first parent; a seed in an excluded commit, not reported |
| `cmd/boundary` | `TestHistoryRefusesAShallowClone` | exit 2, naming the refusal |
| `cmd/boundary` | `TestAnUnresolvedExclusionWidens` | an all-zero exclusion reads every commit, and says so; an empty range with a resolved exclusion exits 0 |
| `cmd/boundary` | `TestHistoryReportsNoRowStale` | an allow-list row the history did not use is not an error in history mode |
| `cmd/boundary` | `TestHistoryReadsIdentities` (Group H) | a commit whose author or committer holds the canary is refused |
| `cmd/requiredchecks` | `TestTheBoundaryHistoryScanReadsThePushsCommits` | `fetch-depth: 0`, the four exclusion branches and the history line |
| `cmd/requiredchecks` | existing tests | `stepIfs`, `checkingLines`, `timeouts`, the TSV row |
| `cmd/deploysmoke` | `TestTheRailwayLinksCarryNoQuery` | decision 10: at least one link read, a planted link carrying `?referralCode=` refused; from I3, the README holds a template link |
| `core` | `TestLexiconVersionPinsItsText` | CS Edit 4's new version and digest; existing |
| every client and server suite | existing | decision 2's removals change no behaviour but the log line |

Scratch repositories for history tests are made in `t.TempDir()` with their own `user.name` and `user.email`. Seeds in these tests are the canary, decoded from `canaryHex` (`server/cmd/boundary/main.go:55`), whose rows are on every seed list.

## Settled by the record

Not put to the owner again.
- A new repository, its first commit the green tip, this repository private for good (Story 1.8's Ruling 1, moved to this story at 2.9's read).
- D-15's "the repository" is the new public one (CS-0610 Edit 7, applied).
- The identifiers go before publication unless the owner re-rules (Story 1.7's Ruling 3). This story recommends no re-ruling: G-4 is unanswered, and the public history cannot be rewritten.
- A public repository with no licence yet, deployable by anyone, and publication for the template-author share (1-7:209; 2-9:37; prd:1051).
- The owner's name forms are seeds; removing a seed needs the owner, adding one does not (Story 1.8's Rulings 2 and 3).
- The template lives in Railway, and the setup guide is its record (2.9 decision 2). Eject is the operator's first step (CS-0610).
- The migrator is a separate one-shot service (AD-20).
- Update pull requests are out of this milestone (prd:1050).
- No vendor secret in CI (Story 1.1b's Ruling 2).
- Held pull requests #86 and #88 stay in this repository and never reach the new one.

## Earlier instructions this story does not follow

- **"Its create-story brings the epics changeset for the move, and a D-15 changeset"** (dw:101). CS-0610's Edits 2 and 7 did both. This story closes that limb.
- **"673 lines in 90 files"** (CS-0610:19; 2-9:572) and **"731 lines in 102 files"** (dw:83). The count is fact 1's, by its command.
- **"Due … alongside Story 11.3's `AGENTS.md`"** (dw:94, from the owner's decision at 1-7:555). AC 3, approved on 6 October (epics:741), moves the bindings to this story, ahead of `AGENTS.md`.
- **"Whether a legal tag's rule-number pattern is a seed"** (1-7:705; 1-7:809 handed it to Story 1.8). The refusal is a pattern rule, not a seed (decision 3).
- **"A fresh clone or a cloud session stops and asks, by design"** (1-7:838), for a supplier clone with no archive setting, if the owner approves CS Edit 1 (question 3).

## Tasks / Subtasks

### Preconditions

- [x] **P1.** The owner has ruled on rulings 1 and 2 and CS questions 3 to 5, and this file's status reads `ready-for-dev`.
- [x] **P2.** `git rev-parse origin/main` names this story's merge. The seam check prints "all 19 seam assertions pass". The boundary gate prints 0 unallowed hits.
- [x] **P3.** `git config --get scaffold.archive` prints the archive's path.
- [x] **P4.** The iOS and Android builds run locally (memory: local client test environment), since Group A edits both clients.

### Working rules

- Paths in anything committed are `$WT`, `$SCRATCH` and `$ARCH`.
- One commit per group, in the order below, staged by name, with `git branch --show-current` in the same command. Never `git add -A`, and no fix-up commit that touches a file Group A has not yet cleaned (Traps).
- Every `go build` gets `-o "$SCRATCH/…"`.
- Scans end with `; echo "exit $?"`, use `git grep -P` or `-F`, and are made to find a plant first. A list of files is a zsh array, never one word.
- Nothing committed, and no commit message or pull-request title, writes the bracketed tag whole or the policy's short name as a word. Tests build them from fragments at run time.
- No identifier, comment or string names a business, the owner, or a word denyscan forbids.
- `sprint-status.yaml` moves with the story: `in-progress` at F3, `review` at J2.

### Group A — the identifiers (decision 2)

- [x] **A1.** The script's pass over the regular forms, then a hand pass over every remaining hit. Each removal goes into `$SCRATCH/MANIFEST-story-2-10.tsv`. `server/core/lexicon.txt` is not touched here: it is CS Edit 4's.
- [x] **A2.** The planning record's and `docs/`'s quotes of the tag and uses of the short name, rewritten (decision 2).
- [x] **A3.** The closure scan prints only the keep-list's lines and the lexicon's lines 3, 6, 10 and 18, which CS Edit 4 clears. It is fact 1's five commands plus the D class's, with these changes: the bare and D-class scans read Markdown under the code directories too, excluding only `_bmad-output/` and `docs/decisions/`; and rules 1 and 2 run over the whole tree. Record each kept line and its reason in this file.
- [x] **A4.** Every suite: `go vet`, `gofmt -l`, `go test ./...` on a scratch database, the seam check; the Android unit tests; the iOS unit tests.
- [x] **A5.** Commit: "Story 2.10 group A: the archived business's identifiers removed".
- [x] **A6.** In the archive, one commit: `MANIFEST-story-2-10.tsv` and a README line saying what it lists.

### Group B — the changeset (decision 1)

- [x] **B1.** Apply the approved CS edits; 5b goes into one archive commit. Run each edit's checks, each printing its "after". The lexicon test passes only once `LexiconVersion` has moved and its digest is pinned.
- [x] **B2.** Mark CS `APPLIED`, naming what was refused if anything was. If Edit 4 was refused, stop after this group: rule 1 cannot land. If only Edit 1 was refused, continue to Group F and stop before Group G (decision 1).
- [x] **B3.** Commit: "Story 2.10 group B: the bindings, the requirements file, the business model and the lexicon, as approved".

### Group C — the gate (decisions 3, 4)

- [x] **C1.** The pattern rules, their self-test, and the first four tests. `boundary ..` from `server/` passes on the tree.
- [x] **C2.** `-history` and `-exclude`, and their four tests.
- [x] **C3.** Locally: `boundary -history HEAD -exclude origin/main ..` passes. In a scratch clone of this repository, with `-exclude` set to forty zeros, it reads every commit and fails on the old history (fact 8), which shows it reads.
- [x] **C4.** Commit: "Story 2.10 group C: the gate refuses the tag and reads each push's range".

### Group D — CI (decision 4)

- [x] **D1.** The boundary job's `fetch-depth: 0` and history step; `stepIfs`' new entry, its third, and the comments that count them (`ci.yml:20`, `workflow_test.go:217`); `checkingLines`; the new pin test; the TSV row. The requiredchecks tests pass.
- [x] **D2.** Commit: "Story 2.10 group D: the boundary job reads the push".

### Group E — the tip's wording and notices (decisions 6, 7, 10, 15)

- [x] **E1.** The four `DEVELOPMENT_TEAM` lines deleted, and the `Dev.xcconfig` comment. The iOS build passes locally. Hand the owner the one signing step of decision 7.
- [x] **E2.** `README.md`, `docs/PLANNING-RECORD.md`, `LINEAGE.md` and the setup guide's wording before publication (decision 7). `TestTheGuideMatchesConfig` passes.
- [x] **E3.** `TestTheRailwayLinksCarryNoQuery`.
- [x] **E4.** `THIRD-PARTY-NOTICES.md` (decision 15). If a licence stops it, stop here and put the question to the owner.
- [x] **E5.** Commit: "Story 2.10 group E: the tip says what a fork has, and whose work it carries".

### Group F — proofs in this repository

- [x] **F1.** denyscan with `-history HEAD -exclude origin/main`, the boundary gate in both modes, and the forms scan over every changed file and every commit message, with plants fired first.
- [x] **F2.** The mutation table's rows 1 to 16 and 19 to 20, by a script in a scratch worktree reset to the tip.
- [x] **F3.** Push, open the development pull request, record its CI run. Status `in-progress` in `sprint-status.yaml`. The owner merges it; the merged main is the tip, and its push run must be green on every job.

### Group G — the move (decisions 8, 9, 13)

- [x] **G1.** Hand the owner the names of decision 9, one at a time, each scanned first. The owner creates the organisation, the machine account under ruling 2 option A, and the empty public repository.
- [x] **G2.** Build the publication commit in a scratch clone from the merged tip. Run decision 8's checks over it. Record the commit's identity, and its tree's hash, which equals the tip's.
- [x] **G3.** Decision 13's scratch repository, its three pushes in order, each handed to the owner as one command. Record each run, and the squash commit's identities. If a squash commit names the owner's account and ruling 2 is option B, stop: the ruling returns to the owner.
- [x] **G4.** Hand the owner the one push command to the public repository. Record the new repository's first CI run, which must be green on every job.
- [x] **G5.** Hand the owner decision 13's settings and working-clone steps. From here every session works in that clone.

### Group H — the identity pass, in the new repository (decision 5)

- [x] **H1.** The identity pass and `TestHistoryReadsIdentities`, with the pass's run over the whole new history recorded, and mutation row 17.
- [x] **H2.** Its pull request, merged by the route G3 settled, with CI green. The merged commit's author and committer are recorded.

### Group I — the template, the deploy by someone else, and the button (decisions 10 to 12, 14)

- [x] **I1.** Hand the owner the template's build, one step at a time, from the setup guide's tables, sourcing the new repository's `main`, with the descriptions. Under ruling 1 option A, publish it.
- [ ] **I2.** Hand the owner decision 12's walk for the second person, up to a ready deploy. Record what it showed. **Deferred by the owner on 7 October 2026:** the walk is handed over (the hand-out page and the owner's request to a friend); the deploy's report is recorded when it arrives, in a later session.
- [x] **I3.** A pull request: the button in the README's Deploy section, the template's link in the setup guide, the guide's "Source" rows naming the template's repository, the guide's author section saying where the template is, and decision 9's maintainer's note. `TestTheRailwayLinksCarryNoQuery` gains its template-link assertion, and `TestTheGuideMatchesConfig` still passes. Merged, with CI green. Record that the second person's deploy did not take the merge until they acted, and what they did. **Merged on 7 October 2026 before I2, on the owner's deferral** (decision 12's order reversed by the owner): the last sentence's record lands with I2's, and AC 7's "later push" is the first merge after the deploy exists.
- [ ] **I4.** Eject, walked by the second person as decision 12 says. Write what was seen into the setup guide's first step, in a pull request. **Deferred with I2.**

### Group J — the record

- [x] **J1.** `deferred-work.md`: close dw:83, dw:94, dw:101, dw:102 and dw:315, each with its decision, and dw:354's Story 2.10 limbs; add this story's Owed items.
- [x] **J2.** Fill in the Dev Agent Record, in the new repository. Status `review`.

### Review Findings

Code review of 7 October 2026 on Fable 5.1 (claude-fable-5-1), of PR #154 at `bc3c059` against `c141e91`, on `story/2-10-review`. Five layers, each a fresh agent of the same model: a blind hunter and an edge-case hunter on the gate and CI, a blind hunter on the removals and the governing texts, an edge-case hunter on the tree for every residual form, and an acceptance auditor on the story against the tree. Every pattern they ran was fired on a plant first; every gate finding below was reproduced with the built binary in a scratch repository. "The tag" and "the short name" stand for the two refused forms throughout.

- [x] [Review][Decision] The archived rule R-17 survives in lower case as a product identifier — the route `POST /v1/consent/r17` (`server/transport/transport.go:339`, `server/cmd/seamcheck/layout.go:884`, both clients' transports), the content keys `permission.r17.{body,grant,decline}` (`ContentStore.kt:170-172`, `ContentStore.swift:178-180`), and the on-device permission record keys (`PermissionRecord.kt:116`, `PermissionRecord.swift:102`); five iOS tests match the path. No gate pattern sees it and the story never names it. Renaming after publication breaks the wire contract for every fork and orphans device records; renaming now, before any member exists, is a mechanical change across three codebases and the seam check's route list.
- [x] [Review][Decision] `docs/companion-chatbot-requirements.yaml:129` — CCR-13's `authority` opens with the archived business's decision number `D23`, the unhyphenated form development decision 1 names as removed. The file is the legal floor, and CS Edit 2 covered `criteria_ref` only, so removing it is the owner's.
- [x] [Review][Patch] The pattern rules never read the UTF-16 reading: `findPatterns` runs once on the raw bytes outside the `readings()` loop, so a UTF-16 file holding the tag, or a UTF-16 workflow file holding the section sign, gives 0 pattern hits while a UTF-16 seed is caught [server/cmd/boundary/main.go:313]
- [x] [Review][Patch] `parseAllow` accepts an empty path, and history mode scans messages under the path `""`, so a row `<TAB>digest<TAB>reason` allows a seed in a commit message in history mode (the tip scan in the same job still exits 2 on the row) [server/cmd/boundary/list.go:161]
- [x] [Review][Patch] A pattern hit on a path prints the path whole, so the hit line carries the refused text that `patterns.go:16` says is never printed; in the public repository that is a CI log [server/cmd/boundary/main.go:337]
- [x] [Review][Patch] A tracked `.gitmodules` with `ignore = all`, or a `diff.ignoreSubmodules` config, hides an added gitlink's record from `git log --raw`, so its path is never read; no `--ignore-submodules=none` is passed [server/cmd/boundary/history.go:151]
- [x] [Review][Patch] A commit message holding a NUL byte is truncated at the NUL by `git log -z --format=%B`, so text after it is never scanned and both passes still agree [server/cmd/boundary/history.go:214]
- [x] [Review][Patch] The shape test pins the shell lines but not the `env:` block, so `BEFORE: ${{ github.sha }}` would pass it and every push to main would read 0 commits with a resolved exclusion (exit 0); and neither pin test says which step carries the `if:` [server/cmd/requiredchecks/workflow_test.go:600]
- [x] [Review][Patch] No history test asserts the blob or path counts, and none plants a seed on a side-branch commit that a merge brings in: `--first-parent` added to `rawArgs`, or `--root` dropped, would pass the suite [server/cmd/boundary/history_test.go:86]
- [x] [Review][Patch] The run-time pattern self-test matches each sample against `rx` directly, never through `applies`, so a rule whose path condition is wrong passes the self-test the built binary relies on [server/cmd/boundary/patterns.go:81]
- [x] [Review][Patch] `workflowFile` matches the suffix case-sensitively, so `.github/workflows/x.YML` is read by no rule-3 entry [server/cmd/boundary/patterns.go:68]
- [x] [Review][Patch] Rule 2's `\b` misses the short name joined to an identifier tail (`_v2`, `v2`); widened to any neighbour that is not a letter or digit before and not a lower-case letter or digit after. Rule 1 stays case-sensitive by decision: a vendor file under `.claude/skills/` holds the English word in brackets [server/cmd/boundary/patterns.go:47]
- [x] [Review][Patch] The Railway link test matches a case-sensitive scheme and host and no userinfo, so `HTTPS://RAILWAY.COM/…?referralCode=` and `https://user@railway.com/…?ref=` pass it [server/cmd/deploysmoke/links_test.go:18]
- [x] [Review][Patch] "They are ordered by rule identifier and evaluated in order" is false after the rename: the labels are words, and the slice keeps the former numeric order, which appears nowhere; a re-sort to match the comment would change which rule a multi-match reports [server/core/filter.go:538]
- [x] [Review][Patch] A sentence that starts mid-clause after its tag was cut [server/core/safety.go:64]
- [x] [Review][Patch] Two failure messages end in a dead `+ ""` concatenation, leaving a trailing space [server/cmd/denyscan/client_absence_test.go:258]
- [x] [Review][Patch] A citation ends "CCR-05;" with nothing after the semicolon [tts/server.py:15] and [tts/README.md:44]
- [x] [Review][Patch] "which the rules forbids" [android/app/src/main/kotlin/example/mentor/capture/SessionCaptureService.kt:84]
- [x] [Review][Patch] One reworded test message diverges between the clients: "reopened a safety hold" on Android, "reopened a held session" on iOS [android/app/src/test/kotlin/example/mentor/capture/CaptureEngineTest.kt:181]
- [x] [Review][Patch] The Gradle wrapper entry names no version, while the preamble promises one for each entry; `gradle-wrapper.properties` pins 9.7.1 [THIRD-PARTY-NOTICES.md:127]
- [x] [Review][Patch] This file's fact 6 writes the tag word in capitals, unbracketed, beside a rule number; rule 1 needs the bracket, so it passes the gate, and it is the tag minus one character [this file, fact 6]
- [x] [Review][Patch] Story 1.7's record spells out the archived policy's full name four times, in the archive path of its version 2.15 file, and quotes one of its rules by number and wording — the same path Group E removed from `docs/PLANNING-RECORD.md` [_bmad-output/implementation-artifacts/1-7-move-the-planning-record-that-names-another-business-to-the-archive.md:179]
- [x] [Review][Patch] The keep-list is short of what the closure scan leaves: this template's own `E-10`, `E-12`, `E-13` and `E-14` (the spine and Story 2.1), two bare "Amendment 2" lines (`PermissionSheet.kt:110`, `PermissionSheet.swift:108`, DESIGN.md's), and decision 2 does not say that the archived architecture's "§" citations (161 lines) were removed with the rest [this file, the keep-list]
- [x] [Review][Defer] History mode reads every blob whole into memory on every commit that touches it: a 60 MB blob costs about 70 s and 1.7 GB for one read, so a push that modifies a large binary several times can exceed the job's 10 minutes or the runner's memory and go red without a hit line [server/cmd/boundary/history.go:100] — deferred, pre-existing: `catFile.read` is Story 1.8's, and the failure is closed, not open
- [x] [Review][Defer] A seed hit on a path prints the matched seed text, in both modes [server/cmd/boundary/main.go:368] — deferred, pre-existing: Story 1.8's hit format; the pattern path hit is fixed above
- [x] [Review][Defer] `deferred-work.md:82` keeps "identifiers left in the code and the requirements file … due before Story 2.10 publishes" open while `docs/PLANNING-RECORD.md:29` says they were removed [_bmad-output/implementation-artifacts/deferred-work.md:82] — deferred, pre-existing: J1 closes it in the new repository

**Noted and not changed,** each by a decision this story already records: bare archived rule identifiers, "Constitution §" and one `[TK-E1]` in the planning record and in the changeset's "Today:" quotations (`2-2:64`, `deferred-work.md:57`, `CHANGESET-publication-2026-10-07.md:124-128`) — A3 excluded `_bmad-output/` and `docs/decisions/` from the bare scan, and AC 2 reads "in code"; the archived record's `TK-xN` task keys on 77 code lines and its story numbers on 145 — development decision 1 left them, as not legal citations; history mode accepting allow rows that name an untracked path or an unknown digest — development decision 7, and the tip step in the same job exits 2 on them; the whole-history widening turning this repository red — fact 8, and the new repository's first push reads one parentless commit; the 10-minute timeout — the same; the widening line on stdout — denyscan's form; the PR body's "105 files" (the Group A commit is 107).

### Review Findings — Groups G to J

Code review of 7 October 2026 on Fable 5.1 (claude-fable-5-1), of bird66-coach/bird66-template#1 (`3b70293`) and #2 (`55c7189`), both merged, read against `main`, on `story/2-10-g-to-j-review`. The owner was told before the review that Groups G to J were developed on the same model and chose to proceed. Three layers, each a fresh read-only agent of the same model: a blind hunter and an edge-case hunter on the identity pass and the links test, and an acceptance auditor on the story against the tree, GitHub and Railway. Every gate finding below was reproduced with the built binary on a scratch repository, with the canary as the only seed; every scan was fired on a plant first and gated on its own exit status. "The tag" and "the short name" stand for the two refused forms.

- [x] [Review][Decision] A tag push reaches the public host unscanned — CI runs on `push: branches` only (the shape test forbids `tags:` in the trigger), and ruleset 24636323 targets the default branch alone, so any write-holder can push `refs/tags/*` carrying new commits, or an annotated tag whose `tagger` and message the gate never reads, with no run and no rule in the way. Today the repository has no tag. Options: (A) a ruleset on `refs/tags/**` refusing creation, update and deletion with no bypass actor, one command for the owner; (B) CI on tag pushes, which amends the shape test's forbidden list, plus the gate reading tag objects; (C) leave it owed. **Ruling: option A, 7 October 2026**; the command is handed at the review's end and its run recorded below.
- [x] [Review][Patch] The history scan reads only the `author` and `committer` lines of the commit header, so a `gpgsig` continuation line, a `mergetag` block's `tagger` and message, an `encoding` or unknown key, a second `author` line (the first is dropped silently) and text after the address all pass unscanned, the whole commit object is read as one text instead (the layers also claimed a seed split across the author and the committer is missed; it cannot match in any reading, since the seed windows are runs of adjacent tokens and an address and a date stand between the names, so that part was dropped) [server/cmd/boundary/history.go:115]
- [x] [Review][Patch] `N identities read` is `2*len(messages)`, arithmetic rather than a count, so the count subtest cannot fail for any product change; the summary counts the objects actually scanned [server/cmd/boundary/history.go:131]
- [x] [Review][Patch] The pattern subtest asserts only the author label, so a seed hit would satisfy it, and it never asserts the committer is clean [server/cmd/boundary/history_test.go:300]
- [x] [Review][Patch] The template-link assertion reads the whole README rather than the button: with the button retargeted to `railway.com/` the test stays green on the prose sentence; the regex accepts any template's link and `/?referralCode=`, contradicting its own comment; and it is case-sensitive and `railway.com`-only while `railwayLink` is neither; the test now locates the button and checks its target [server/cmd/deploysmoke/links_test.go:23]
- [x] [Review][Patch] Stale prose: "two passes" over three bullets [server/cmd/boundary/history.go:12]; the `-history` flag's text says "files, paths and message, and nothing else" [server/cmd/boundary/main.go:92]; `object` reads commits "for their messages" [server/cmd/boundary/main.go:536]
- [x] [Review][Patch] The guide says the marketplace shows the workspace as the template's author; I1's record found the card shows the account's display name, which is why that name was changed [docs/setup-guide.md:111]
- [x] [Review][Patch] The maintainer's note says a move or rename changes the repository's id on GitHub; GitHub's numeric id survives both, and the note's conclusion rests on Railway's own statement, which it keeps [docs/setup-guide.md:11]
- [x] [Review][Patch] Task I3 is ticked while its last sentence (the record that the second person's deploy did not take the merge until they acted) cannot have happened under the deferral, and decision 12's order is reversed without a note on the task line [this file, Tasks, I3]
- [x] [Review][Patch] The new deferred section is stale within its own pull request: it owes deleting the scratch repositories, which G3's record says were deleted that day, and the merge of the button's pull request after the deploy and the status `review`, both done in the same commit [_bmad-output/implementation-artifacts/deferred-work.md:380]
- [x] [Review][Patch] dw:354's closure drops the limb "shown by a deploy from an account that is not a contributor" without claiming or keeping it, and "the published template's variables carry the guide's descriptions" rests on the composer's own page, which nothing outside Railway can read [_bmad-output/implementation-artifacts/deferred-work.md:354]
- [x] [Review][Patch] The File List's new-repository paragraph omits `sprint-status.yaml` from #2 and attributes this file to #2 alone, though #1 changed it too [this file, File List]
- [x] [Review][Patch] #2's merge (`55c7189`), its pull-request run and main's push run, and main's push run after #1, are not recorded; H2 records #1's [this file, I3]
- [x] [Review][Patch] The sprint-status line opens "Groups G to J done" before it says I2 and I4 are deferred [_bmad-output/implementation-artifacts/sprint-status.yaml:84]
- [x] [Review][Patch] GitHub's auto-merge is allowed on the repository (`allow_auto_merge: true`), which decision 13's settings did not cover; auto-merge enabled by the owner's account would attribute the squash to that account, against ruling 2; the owner's one command, recorded [the repository's settings]
- [x] [Review][Defer] A seed hit prints the matched text, now for a commit object as for a path, into a public CI log [server/cmd/boundary/main.go:378] — deferred, pre-existing: Story 1.8's hit format, already owed; the deferred-work entry is widened

**Dismissed:** a percent-encoded `?` in a template path (not a query to the server); the UTF-8 accented name the normaliser documents as its residual; the tag object of `-history <tag>` (folded into the decision above).

## Guards made to fail on purpose — the mutation table

The rules are 2.6's: **(a)** mutates the product, and exactly the named tests go red; **(b)** keeps the mutation and neuters the named test's assertions with a constant-false condition, and that test goes green. A mutation that does not compile is not a row. Row 1's "test" is the built gate's run over a scratch worktree, as the boundary job is the gate's run over the tree (`server/cmd/boundary/real_test.go:10-11`).

| # | (a) Mutation | Expected red | (b) Neutering |
|---|---|---|---|
| 1 | a numbered tag, built from fragments, added to a tracked Go file in a scratch worktree | the built gate's tip run: exit 1, naming that path and line | the run's exit-1 condition on pattern hits |
| 2 | rule 1 narrowed to need a rule number on the same line | `TestThePatternsRefuseTheirSamples`, its bare and split cases only (the run-time sample carries a number) | those two assertions |
| 3 | rule 3's path condition removed | `TestThePatternsRefuseTheirSamples`, its "not outside workflows" case | that assertion |
| 4 | the pattern self-test skipped | `TestAPatternSelfTestFailureExitsTwo` | its exit-2 assertion |
| 5 | history reads each commit's added lines, joined, instead of whole blobs | `TestHistoryReadsEachCommit`, the straddling-seed case | that assertion |
| 6 | history skips messages | `TestHistoryReadsEachCommit`, the message case | that assertion |
| 7 | history skips added paths | `TestHistoryReadsEachCommit`, the path case | that assertion |
| 8 | the shallow-clone check removed | `TestHistoryRefusesAShallowClone` | its exit-2 assertion |
| 9 | an unresolved exclusion read as nothing to read | `TestAnUnresolvedExclusionWidens` | its commit-count assertion |
| 10 | history reports unused allow rows as stale | `TestHistoryReportsNoRowStale` | its exit-0 assertion |
| 11 | the boundary checkout without `fetch-depth: 0` | `TestTheBoundaryHistoryScanReadsThePushsCommits` | its depth assertion |
| 12 | a template link with `?referralCode=x` added to `README.md` | `TestTheRailwayLinksCarryNoQuery` | its query assertion |
| 13 | a pattern hit printed with its matched text | `TestAPatternHitFailsTheRun`, its no-text assertion | that assertion |
| 14 | the `short-name` entry dropped, with its sample | `TestThePatternsRefuseTheirSamples`, its identifier-set and `short-name` assertions | those assertions |
| 15 | the `workflow-section-sign` entry dropped, with its sample | `TestThePatternsRefuseTheirSamples`, its identifier-set and `§` assertions | those assertions |
| 16 | the allow-list applied to pattern hits | `TestAPatternHitFailsTheRun`, its exit-1 and one-pattern-hit assertions | those assertions |
| 17 | (Group H) the identity pass removed; from the code review of Groups G to J, the object pass removed | `TestHistoryReadsIdentities`; now `TestHistoryReadsTheCommitObject`, its hit cases and its count case | its refusal assertions |
| 18 | (G3) the scratch repository's canary branch | that repository's boundary history step, with its tip step green | none: the owner runs the push, and the run's identifier is recorded |
| 19 | history ignores `-exclude` | `TestHistoryReadsEachCommit`, the excluded-commit case | that assertion |
| 20 | merges read with `--diff-merges=off` | `TestHistoryReadsEachCommit`, the merge case | that assertion |

Row 18 never touches the public repository: a commit pushed there stays public for good.

## Dev Notes

### Traps

- **Every commit is read whole from Group D on.** History mode reads every blob each commit on this story's branch changes. A commit that touches a file before Group A has cleaned it, or a message naming the tag or the short name, turns CI red. Run `boundary -history HEAD -exclude origin/main ..` before each push.
- **Squash messages.** The squash commit's message is the pull request's title and its commits' messages, and the push run on main reads it. None may hold the tag, the short name, the archived business, the owner, or a skip directive (A1-6, fact 23).
- **This story's own files.** Every file Group B rewrites, this one and the changeset included, must hold neither the tag whole nor the short name as a word once rules 1 and 2 land.
- **The lexicon's pin.** A comment edit moves its digest. `LexiconVersion` moves and the digest is re-pinned in the same commit, or the core suite goes red (fact 3).
- **`ContractLabelsTest.kt:46` reads `EXPERIENCE.md` by line number.** It holds no tag; leave it untouched.
- **The history scan on this repository's old commits** goes red by design (fact 8). C3 uses it as the proof; nothing else should run it without an exclusion.
- **Group A comes before Group B.** Group B's lexicon edit touches `filter.go` and `filter_test.go`, which hold tags until Group A cleans them (decision 1).
- **The identity pass is not built here** (decision 5).
- **The push is publishing,** and so is every later push to the public repository. Nothing planted is ever pushed there (row 18).
- **`go build` without `-o` leaves a binary**, and **zsh does not split a list** (memory).
- **denyscan reads story files.** Nothing key-shaped in this file or the guide (memory: story files trip the secret scan).

### Testing standards

- Every absence test has a planted control.
- Plants are built from fragments at run time, so the source never holds them.
- Scratch repositories for history tests are made in `t.TempDir()`, with their own `user.name` and `user.email`, and no test reads the real repository's history.
- Pins are literals.

### References

- [Source: epics.md:729-746, :45, :1950-1965, :2074-2077] Story 2.10, FR-5, Story 11.3, Story 12.5.
- [Source: ARCHITECTURE-SPINE.md, AD-13, AD-20, AD-21, AD-28] publishing, the migrator, CI, pinning.
- [Source: prd:149, :187-194, :694, :736, :1027, :1050-1051, :1073, :1076] FR-1, FR-5, FR-81, FR-91, D-15, §7.1, G-1, G-4.
- [Source: deferred-work.md:83, :94, :101, :102, :107, :315, :354, :361].
- [Source: 1-7:209, :555, :705, :719, :798-824, :838; 1-8:77, :618, :1011, :1018-1019, :1109, :1115-1118; 2-9:37 and decisions 2, 12 to 14] the rulings and decisions publication carries.
- Railway: templates/create, templates/publish-and-share, templates/best-practices, templates/kickbacks, templates/metrics, templates/updates, templates/deploy, deployments/github-autodeploys, access/accounts, projects/workspaces, cli/templates, community/affiliate-program (all under https://docs.railway.com/, read 7 October 2026); station.railway.com threads on two-service eject (5 April 2024) and repository transfer (30 March 2026).
- GitHub: terms of service B.3; organization-membership; managing rulesets; github-actions billing; managing-github-actions-settings-for-a-repository; use-secrets; about-pull-request-merges (all under https://docs.github.com/, read 7 October 2026).

## Owed to later stories

- **Whichever story writes the supplier's licence (G-1).** The licence, and Story 1.8's Ruling 2 on the owner's name seeds.
- **The owner, under ruling 1 option A.** Moving the template to the supplier's entity's workspace through Railway's support, once the entity exists. Under option B, the marketplace listing then.
- **Story 11.3.** `AGENTS.md` reads CS Edit 1's fork route. The walk starts from the button this story adds, and from eject as Group I saw it.
- **Story 12.5.** Its meta-test finds the gate's pattern self-test as well as its seed self-test.
- **The owner.** The 2.9 test template and project on Railway, then the scratch branch `deploy-test-2-9` in this repository (dw:361), which stays private with it.
- **Every later story.** It works in the new repository. This repository takes no further merges.
- **A later epic, on the owner's word at I2 (7 October 2026).** A deploy wizard over Railway's API, so a customer fills a plain-words form on the supplier's pages and never opens Railway's composer, within the limits the record keeps: the customer's own Railway account and payment, and no service run by the supplier. Written out in `deferred-work.md` under this story; owed to the PRD's next revision.

## Dev Agent Record

### Agent Model Used

Claude Opus 5.5 (claude-opus-5-5), 7 October 2026, in a worktree of its own on `story/2-10-develop` from `c141e91`. The hand pass of Group A ran as four read-write subagents of the same model, one per directory (Android; the server and `tts/`; the iOS app; the iOS tests), each confined to its own file list and forbidden any git write. The tests, the scans, the commits and the mutation table are this session's own.

### Debug Log References

- **P2 at `c141e91`:** "all 19 seam assertions pass"; the gate: 1385 files, 0 unallowed hits, 174 seed rows, 28 one-token lengths. **P3:** the archive route is set.
- **Fact 1's counts re-measured at `c141e91`:** 692 tag lines in 95 files; 678 outside the planning record; 107 section citations; 316 bare rule ids; 157 D-class lines; 54 `criteria_ref` values. Each matches the story.
- **The script pass:** 291 lines, by four regular forms (a tag in brackets of its own, a leading label before a capital, a tag at a line's end, a tag after a semicolon). A first, looser version turned a sentence's subject into nothing ("`tag` requires the wording …" became "Requires the wording …") and was reverted whole before the tighter one ran; one empty comment line it left was rejoined by hand.
- **An instrument that lied, and was caught.** The pattern file handed to the four hand-pass agents was written with zsh's `echo`, which turns `\b` into a backspace byte, so every word boundary in it was a control character and its scan found 7 of 118 hits in one agent's files. Three agents found it themselves and worked from a corrected copy; the file was fixed in place and all four re-scanned with it before reporting. The closure scan below uses `git grep -P` with the patterns typed on the command line, and each pattern was fired on a planted line first.
- **A second instrument that lied.** The mutation driver's row 1 read "(a) exit 0" because the driver never applied row 1's plant before the run. By hand the gate exits 1 naming `server/core/core.go:16`; the driver was fixed and the row re-run.
- **A3's closure scan,** after the plant: rules 1 and 2 over the whole tree print only `server/core/lexicon.txt` lines 3 and 6 before Group B, and nothing after it. The other scans print only the keep-list below.
- **A4:** `gofmt -l` prints nothing; `go vet ./...` passes; `go test -race -count=1 ./...` on a scratch database with `INSTANCE_REQUIRE_DB=1`: 32 packages ok, 5 without tests, one skip (`TestTheServingRolesLogInOnlyWithTheirPassword`, which needs a password-checking cluster; CI sets `INSTANCE_REQUIRE_PASSWORD_AUTH`); the seam check passes. Android: 149 unit tests, 0 failures (a fresh worktree needs `ANDROID_HOME`, since it has no `local.properties`). iOS: 173 tests in 21 suites, the two `VoiceOverTests` cases failing that fail on this machine for every branch and pass on CI (memory: local client test environment); nothing else fails.
- **B1's checks,** each before → after: 1a 0 → 16; 1b 16 → 0 and 0 → 16; 1c 16 → 0 and 0 → 16; 1e 0 → 16; 1d 2, 2, 3 (the old opening) → 2, 2, 3 (the new); lines 11 to 17 hold 7 distinct lines before and after; every binding loads as TOML; 2: 61 → 0, the criteria pattern finds nothing, 61 → 61 rows, and the file still parses as YAML; 3: 1 → 1 and 1 → 0; 4: 6 → nothing, the term lines' SHA-256 unchanged (`b7da84aa…`), and the lexicon test red until the new version's digest (`09c6d423…`) was pinned, then green.
- **C1:** `boundary ..` on the tree: 1389 files, 0 unallowed hits, 0 pattern hits. **C3:** `boundary -history HEAD -exclude origin/main ..` reads the branch's three commits clean; in a scratch clone with forty zeros as the exclusion it says the exclusion does not resolve, reads all 165 commits, 4122 blobs, 2436 paths and 165 messages, and exits 1 with 27,992 seed hits and 25,040 pattern hits, in 93 seconds.
- **F1,** at `162e42b`: denyscan's tip scan passes over 1391 files; its history scan over the five commits passes, and fires on a key planted and removed in a scratch clone; the gate's tip scan (1391 files) and history scan (5 commits, 145 blobs, 6 paths, 5 messages) both print 0 hits; the forms scan over the 141 changed files and the five messages prints nothing, and fires on a seed planted in a scratch repository through the same command.

### Decisions taken during development

Each is the developer's, under the owner's instruction of 5 October 2026, and can be overturned.

1. **The archived classes, widened.** Options: (a) only the letter classes decision 2 names; (b) also every class of the archived documents that appears nowhere in this template's planning. Chosen: (b) for `P-07`, `P-08` and `V-01`, which sit beside the archived policy's other identifiers in the same parentheses, and for unhyphenated archived decision numbers (`D23`, `D43`, `D57`, `D58`, `D63`, `D6`). Left: `A-n` (this template's own, in the spine and epics), and the archived planning record's task identifiers (`TK-…`, `AR-n`, `[H2]`) and story numbers, which are not legal citations and which AC 2 does not name; rule 3 refuses two of them in the workflows only. Reason: AC 2's purpose is that no guard cites another business's rules, and these do.
2. **The filter's rule labels.** `RuleBannedLexicon` and its seven neighbours held the archived policy's identifiers as values. Options: keep them as code; rename the values. Chosen: rename to plain words (`banned-lexicon`, `condition-attribution` and so on). Reason: nothing outside `core` reads them, no test pins the literals, nothing stores or sends them today, and the first public commit would otherwise carry eight of the archived rule numbers.
3. **Runtime strings beyond the two log lines.** Three server strings (a consent-version warning, the no-consent error and its warning) and one Android log line named an archived rule. All are logged only, never sent or stored, and no test reads them. Chosen: the rule id leaves each, as decision 2 does for the two capture log lines.
4. **Test names.** One Kotlin test, two Swift test labels, one Swift function and one Go test named a rule. Chosen: renamed to what they assert ("the hold wins …", `holdWinsOverPractice`, `TestModalitiesOnTheLexiconAreBlockedAsLexicon`).
5. **A pattern rule's identifier that matches its own rule.** `workflow-constitution` holds the word rule 3's first entry refuses, and "its own source" includes the identifier. Chosen: the identifier is written as the constant `"workflow-constitutio" + "n"`, so its value is the story's and its source text is not a hit. Likewise the section sign is written `"\xc2\xa7"`.
6. **The tip summary.** `N pattern hits` sits after `N unallowed hits`, in both modes, as decision 4's history summary places it.
7. **History mode's allow-list.** It applies a row by path and digest and judges nothing else about the list: no stale row, no untracked path, no unknown digest. The tip scan, which runs in the same job, judges all three.
8. **Two tests beyond the table.** `TestAPatternInAPathFailsTheRun` (a path holding the short name) and `TestTheHistoryFlags` (the flag refusals). They make two mutation rows read red in one more test each; see the table.
9. **The manifest's shape.** Options: hand-written rows for each identifier; a row per changed line, made from the diff. Chosen: from the diff, each row giving the path, the line number before the change, the text removed and the text that replaced it, so it is complete by construction: 1325 rows from Group A, and 70 from Group B's Edits 2 and 4 appended in a second archive commit.
10. **Commits that share a file.** The planning record and `Dev.xcconfig` hold edits from two groups. Each group's commit was staged with that group's version of the file (`git hash-object` and `update-index`), so every commit holds only its own group, as the gate's history read needs.
11. **The setup guide** holds no archive or owner sentence, so E2 changes nothing in it; I3 owes its template sections.
12. **The old lexicon pin stays.** `pinnedLexiconDigest` keeps `lexicon-2026-09-28` beside the new row; the test reads only the current version's.

### The owner's ruling taken during development

- **The lexicon's line 56, approved 7 October 2026.** Its comment cited the archived policy's "Appendix A", which CS Edit 4 did not list. Put as one question; the owner approved one more comment-only edit under Edit 4's terms, in the same commit: "the policy's qualifier stripped". The changeset's status line records it.

### The owner's rulings taken at the code review — 7 October 2026

Put one at a time, as review findings, and answered in the chat.
- **Ruling 1: rename now.** The archived rule R-17 survived in lower case as a product identifier: the route `/v1/consent/r17`, the content keys `permission.r17.*`, both clients' on-device permission record keys and the seam check's route list. The owner chose to rename before the first public commit rather than record it as owed. The route is `POST /v1/consent/vendor`, the keys `permission.vendor.{body,grant,decline}`, the Android record key `vendor.<member>` and the iOS key `mentor.permission.vendor.<member>`; the enum and case names follow (`PERMISSION_VENDOR_*`, `permissionVendor*`). No member exists yet, so no device record is orphaned; the route list in `server/cmd/seamcheck/layout.go` changes in the same commit, as Story 2.1's route-list decision requires.
- **Ruling 2: approved.** `docs/companion-chatbot-requirements.yaml:129`, CCR-13's `authority`, opened with the archived business's decision number `D23`, the unhyphenated form development decision 1 names as removed; it survived because CS Edit 2 covered `criteria_ref` only. The owner approved dropping `D23; `, leaving the EU Art 50 citation. The requirement's other fields are unchanged; the changeset's status line records it as one more edit under Edit 2's terms.

### The closure scan's keep-list (A3)

- this template's `DESIGN.md` Amendment 2, on 13 client lines;
- "PRD §4.1" at `server/storage/schema/sql/LINEAGE.md:69, :70, :76`, and "PRD §7.1" in `docs/setup-guide.md`: this template's PRD;
- denyscan's word-boundary fixtures, `D-5` and `D-50` (`server/cmd/denyscan/denyscan_test.go:388`, `main.go:645`);
- `E-11` at `server/cmd/seamcheck/layout.go:30`: this template's route-list decision (Story 2.1);
- `D-10` in `server/storage/schedule/schedule.go` and the schedule's tests, and `schedule.json` untouched: this template's own decisions;
- the secret-shaped fixtures holding `C-00`, `A-00` and `B-00` inside longer words;
- the vendor's files under `.claude/skills/` (their own `R-00n` risk identifiers and "Appendix A"), untouched;
- the short name in lower case inside the old migration file names, and the gate's absence control.

Added at the code review of 7 October 2026, from a residue hunt that ran thirty-one forms over the tree:
- this template's own two-digit E-class identifiers `E-10`, `E-12`, `E-13` and `E-14`, in the spine (`ARCHITECTURE-SPINE.md:126, :202, :220, :226`) and Story 2.1's record, beside `E-11`;
- two bare "Amendment 2" lines, `PermissionSheet.kt:110` and `PermissionSheet.swift:108`, which by their context are DESIGN.md's amendment, like the thirteen that name it;
- and a note on decision 2: Group A also removed the archived architecture's "§" citations ("architecture §N", 161 lines), which decision 2 does not list; they are the archived business's, and the manifest lists each.

Found by the same hunt and not changed, by this story's own scope (A3 excludes `_bmad-output/` and `docs/decisions/` from the bare scan; AC 2 reads "in code"; development decision 1 left the archived record's task keys and story numbers): bare archived rule identifiers, "Constitution §" and one bracketed task key in the planning record and in the changeset's "Today:" quotations; `TK-xN` task keys on 77 code lines; the archived record's story numbers on 145.

### The mutation table, run

In a scratch worktree reset to `162e42b`, by a script that applies each row's edits, runs the named test, then the whole package, then neuters the named assertions and runs the named test again. Every (a) run below printed `--- FAIL` for the named test (none was a build failure), and every (b) run passed.

| # | (a) | (b) | Other tests red under (a) |
|---|---|---|---|
| 1 | the built gate exits 1, naming `server/core/core.go:16` | exits 0 | — |
| 2 | `TestThePatternsRefuseTheirSamples` | green | `TestThePatternsDoNotMatchThemselves`: its control ("the control did not hit") is a bare tag |
| 3 | `TestThePatternsRefuseTheirSamples` | green | — |
| 4 | `TestAPatternSelfTestFailureExitsTwo` | green | — |
| 5 | `TestHistoryReadsEachCommit` | green | — |
| 6 | `TestHistoryReadsEachCommit` | green | — |
| 7 | `TestHistoryReadsEachCommit` | green | — |
| 8 | `TestHistoryRefusesAShallowClone` | green | — |
| 9 | `TestAnUnresolvedExclusionWidens` | green | — |
| 10 | `TestHistoryReportsNoRowStale` | green | — |
| 11 | `TestTheBoundaryHistoryScanReadsThePushsCommits` | green | — |
| 12 | `TestTheRailwayLinksCarryNoQuery` | green | — |
| 13 | `TestAPatternHitFailsTheRun` | green | — |
| 14 | `TestThePatternsRefuseTheirSamples` | green | `TestAPatternInAPathFailsTheRun`, which plants the short name (decision 8) |
| 15 | `TestThePatternsRefuseTheirSamples` | green | — |
| 16 | `TestAPatternHitFailsTheRun` | green | — |
| 19 | `TestHistoryReadsEachCommit` | green | `TestAnUnresolvedExclusionWidens`: its empty range is no longer empty |
| 20 | `TestHistoryReadsEachCommit` | green | — |

Row 5's mutation reads, for each changed blob, only the lines its parent blob lacked, joined. Row 13's prints the match after the hit line. Rows 17 and 18 are Groups H and G's.

### Groups G to J, run

Claude Fable 5.1 (claude-fable-5-1), 7 October 2026, in a worktree of its own on `story/2-10-move` cut from `11cbd77` (main after the code review merged, #155). Nothing in this group changes the tree: the publication commit is the merged tip's tree, so the record of G1 to G4 is carried to the new repository's clone at G5 and committed there.

- **G1, the names.** Each candidate was written to a tracked file in a scratch worktree of the tip and read by three instruments, each fired on a plant first: the built boundary gate's tip scan (the canary: exit 1; the name: exit 0 over 1392 files), the forms scan (`grep -i -P -f` over the archive's forms file: 14 of 14 plants hit; the name: 0), and the seed scan (`grep -i -F -f` over the archive's cleartext seeds: the first seed hit; the name: 0). GitHub's availability was read through `gh api users/<name>` and `orgs/<name>`.
  - The organisation: **`bird66-coach`**, the owner's choice, free, clean on all three. The word "coach" alone sits inside longer archived phrases on both lists; the name matches none, and the scan is the rule.
  - The repository: **`bird66-template`**, the owner's choice, free, clean.
  - The machine account: **`TwilBird66`** (GitHub id 338985203, created 7 October 2026), clean on all three. The owner first asked for `bird66`, which another GitHub user already holds, then chose `bird-66`, which was scanned clean and free; at sign-up GitHub assigned another name and the owner renamed the account to `TwilBird66`, scanned clean after the fact. Its registration mailbox is at the owner's own domain, `bird66.com`, which the owner added to his Google Workspace during this step (the domain's DNS is at Vercel; the MX, SPF and verification records were live before the sign-up); the mailbox stays private, and every commit carries the account's GitHub no-reply address, `338985203+TwilBird66@users.noreply.github.com` (decision 8). The owner asked whether a business mailbox was needed now: no, the email only registers and recovers the account, and it can be changed in the account's settings when the supplier's entity exists, without touching the public history.
  - The Railway workspace: **`bird66`**, the owner's choice, clean.
  - Seven candidates put as options were clean and free too (`mentor-scaffold` and its forms); none was taken.

- **G1, the creations.** The owner asked for each to be made for him. The machine account was his alone to create (a password and an email code), and he did it at step 2 above. The organisation **`bird66-coach`** (GitHub id 338988374, created 7 October 2026 06:03 UTC) was created in his Chrome, signed in as him, on his explicit yes to accepting GitHub's organisation terms on his behalf: Free plan, owned by his personal account, contact email `admin@bird66.com` (his own mailbox at the neutral domain, private; chosen over his personal address so that nothing of the archived business sits in the organisation's record). GitHub's form drops a value set without keystrokes, so the fields were typed. The public repository **`bird66-coach/bird66-template`** and the private scratch repository **`bird66-coach/scratch`** were created through the API from the owner's own `gh` session (organisation owner, `repo` scope): empty (`auto_init=false`, main with no commit, confirmed by the commits endpoint's "Git Repository is empty"), squash merging only, no wiki, no projects. The machine account was given Write on both by collaborator invitation (ids 336493474 and 336493476), and invited to the organisation as a member from the welcome page; the invitation needed the owner's password (GitHub's sudo mode), which he typed himself. Membership visibility is GitHub's default, private. The owner signed `gh` on this machine into the machine account by its device flow (the code entered in the private window as TwilBird66; `gh` now holds both accounts, the owner's active); as TwilBird66, the three invitations were accepted through the API. After: members the owner's account and `TwilBird66` (private); collaborators on both repositories: the owner admin, `TwilBird66` write.

- **G2, the publication commit.** Built in this worktree by `git commit-tree` over `origin/main^{tree}` with no parent, under the machine account's name and no-reply address for author and committer, with decision 8's message, then fetched into a scratch clone holding only it (the scratch refs that carried it were deleted at once; nothing was pushed).
  - The tip: `11cbd777bcb724187c1f87ea51286df1d94c8895` (main after #155; its push run 37565600276 green on every job).
  - The tree: `972a8236e6a4d088ac1fe5e2a697cb363203e38f`, equal to the tip's.
  - The commit: **`b9f8818e9fd323dba5c5bc19225e9eb962993314`**, parents none. Author and committer: `TwilBird66 <338985203+TwilBird66@users.noreply.github.com>`.
  - Decision 8's checks over the scratch clone, each after its plant fired: the gate's tip scan (the canary in a tracked file: exit 1; the commit: 1391 files, 0 unallowed hits, 0 pattern hits, exit 0); the gate's history scan with no exclusion (the canary in a sibling commit's message: exit 1; the commit: 1 commit, 1391 blobs, 1391 paths, 1 message, 0 hits, exit 0); denyscan's tip scan (a key-shaped plant in a tracked file: exit 1; the commit: exit 0); denyscan's history scan (the key in a sibling commit's message: exit 1; the commit: 1 commit, 459,189 added lines, none found, exit 0); the forms scan over the tree (a plant line: 1; the tree: only the vendor's false hit at `.claude/skills/bmad-agent-analyst/customize.toml`, which decision 7 keeps) and over the message (0); and the identity scan of decision 5 over the author and committer lines, written to a tracked file in a scratch worktree of the tip (the gate: exit 0; the forms: 0; the seeds: 0).
  - The script is `g2.sh` in this session's scratchpad. It is not re-run after this, since a rebuild would carry a new timestamp and a new hash; the commit waits in the scratch clone for G4.

- **G3, the scratch repository.** Git on this machine authenticates to GitHub through the macOS keychain, which holds the owner's own credential, so each push command switches `gh` to the machine account and answers git's credential prompts from `gh` through a two-line askpass script in the scratchpad (`GIT_ASKPASS`, with `-c credential.helper=` so the keychain is not consulted), then switches back; the owner's global git config is untouched, and the pusher GitHub records is the machine account. A `-c credential.helper='!gh auth git-credential'` form was tried first and dropped: the Terminal panel refuses a `!` in a command line. The three pushes were prepared in the scratch clone under the machine account's identity: push 1 is the publication commit `b9f8818` itself as `main`; push 2 is the branch `canary`, commit `e7bc0ca` adding `canary.txt` holding the canary and commit `23d276e` removing it (before the push, the built gate's tip scan over that branch exits 0 and its history scan against `main` exits 1 naming `canary.txt`, row 18's shape); push 3 is the branch `harmless`, commit `182438d` appending a newline to `README.md`, cut from `main` and not from `canary`.
  - **Actions was off.** The owner ran push 1 (the pusher `TwilBird66`, main at `b9f8818`), and no run appeared. The repository's Actions tab showed "GitHub Actions is not currently enabled on this repository" with an "Enable Actions on this repository" button, although the permissions endpoint reported `enabled=true`; the organisation's policy was "All repositories", and its billing held the Free plan's 2,000 minutes unused. GitHub starts a new organisation's repositories with Actions off. `PUT repos/{owner}/{repo}/actions/permissions` with `enabled=true` turned it on (the button gave way to "There are no workflow runs yet"). With the owner's approval, Actions was enabled on `bird66-template` the same way before any push there; the first scratch repository, whose first push had produced no run, was renamed `scratch-1` (the token lacks `delete_repo`; the owner deletes both after G3), and a fresh `scratch` was created empty, private, squash-only, Actions enabled, the machine account with Write.
  - **Push 1, the control.** The owner ran it again: `b9f8818` as `main`, run **37584124476** (push, actor `TwilBird66`), completed success on every job: gofmt, seam assertions, go vet, go test -race, forbidden dependencies and secrets, iOS build and unit tests, deploy check, web build and copy, isolation gate, pack signature, boundary gate, schema gate, Android build and unit tests, build gate; the commit status `conformance` is success. The boundary job's lines: the tip step "1391 files, 0 unallowed hits, 0 pattern hits, 0 allowed, 0 allow-list rows, 174 seed rows, 28 one-token lengths, self-test passed"; the history step "exclusion 0000000000000000000000000000000000000000 does not resolve; scanning every commit reachable from HEAD instead" then "1 commits, 1391 blobs, 1391 paths, 1 messages read, 0 unallowed hits, 0 pattern hits, … self-test passed". This is the shape the public repository's first push run must take.
  - **Push 2, the canary (row 18).** The owner pushed `canary` (`e7bc0ca`, `23d276e`) to the scratch repository: run **37585053226** (push), completed failure. Thirteen jobs green (gofmt, go vet, go test -race, seam assertions, forbidden dependencies and secrets, iOS, Android, deploy check, web build and copy, isolation gate, pack signature, schema gate); the boundary gate failed in its second step only, "no seed or refused pattern in any commit this push or pull request brings", its tip step green; the build gate failed on "every required check ran and passed". Row 18 holds: the tip scan cannot see a seed added and removed within a push, and the history step does. The job's log lines were not copied: the safety check in this session refused the read.
  - **Push 3, the squash identity.** The owner pushed `harmless` (`182438d`); the pull request bird66-coach/scratch#1 was opened by the machine account through `gh` switched to it, and the owner merged it by squash from a shell with `gh` switched to the machine account (the route ruling 2 option A names if the merger is named).
  - **Push 3's result, the squash identity.** bird66-coach/scratch#1 (opened by the machine account) was merged by squash from a shell with `gh` switched to the machine account. The squash commit `b186ac9bc4d99ad7e1508c7aab2caf94e151d680`: author `TwinBird66 <bird66@bird66.com>`, committer `GitHub <noreply@github.com>` (GitHub's `web-flow`); the pull request's "merged by" is TwinBird66. So a squash commit carries the merging account's name as its author and GitHub's own identity as its committer; with the machine account both opening and merging, as ruling 2 option A has it, the public history names only the machine account and GitHub. **Found here:** GitHub wrote the account's registration email, not its no-reply address, because the machine account's "Keep my email addresses private" setting was off at sign-up. Decision 8 and decision 5 take the no-reply address, so the setting is turned on (and "Block command line pushes that expose my email" with it) before any pull request merges in the public repository; the identity pass reads the address either way. The merge's push run on the scratch main: 37588998993.
  - **G3's last run.** The scratch merge's push run on main, 37588998993, completed success on every job. G3 is complete: run 37584124476 (push 1, the control, green), run 37585053226 (push 2, the canary, red in the boundary history step only), bird66-coach/scratch#1 merged by squash as the machine account (author the machine account, committer GitHub's web-flow) with run 37588998993 green. The scratch repositories `scratch` and `scratch-1` were deleted by the owner on 7 October 2026 (`gh repo delete`, after a `delete_repo` scope refresh); the organisation holds only `bird66-template`.
- **The machine account renamed, 7 October 2026, before G4.** The owner asked to change the login from `TwilBird66` to `TwinBird66`. The new name was free and clean on the forms and the seeds (the plant fired first). He renamed it himself at GitHub's account settings; the account id (338985203) is unchanged, and the organisation membership and both Write roles followed the rename. The owner was warned off adding a successor to the machine account, which would tie it to his name inside GitHub. `gh`'s stored entry keeps the old name as its label and answers the API as `TwinBird66`, so the later commands name the stored label. The scratch repository's three pushes keep the old login in their commits and their runs; they settle mechanisms, not identities, and the repository is deleted after G3.
- **G2, rebuilt.** Decision 8's identity is the account's current login, so the owner ran the session's `g2.sh` (the safety check in this session refuses the session's own writes) with the new name and no-reply address. The commit: **`c18a6ff74aeb8ab905bfb4b59e7838e26e825f48`**, parents none, tree `972a8236e6a4d088ac1fe5e2a697cb363203e38f` equal to the tip's (`11cbd77`), author and committer `TwinBird66 <338985203+TwinBird66@users.noreply.github.com>`, the same message. Every check as before, each after its plant fired: the gate's tip scan (1391 files, 0 hits, exit 0) and history scan (1 commit, 1391 blobs, 1391 paths, 1 message, 0 hits, exit 0); denyscan's tip and history scans (exit 0; 459,189 added lines, none found); the forms scan over the tree (only the vendor's false hit) and the message (0); the identity lines under the gate (exit 0), the forms (0) and the seeds (0). `b9f8818` is superseded and was never pushed anywhere but the scratch repository.
- **A side effect found here.** The macOS keychain's github.com entry now holds the machine account's token (stored by git during the pushes), so a plain `git fetch` of the private development repository fails with "repository not found" in every clone on this machine until that entry is removed and the owner's own credential stored again. Recorded for G5; the pushes themselves use the askpass route and are unaffected.
  - **The keychain, settled.** With the owner's approval the github.com item was erased from the macOS keychain (`git credential-osxkeychain erase`); the keychain then held no github.com credential, and git prompts once on the next fetch. The owner's own credential is restored at G5 by `gh auth setup-git` with his account active, so git answers from `gh`'s active account from then on, and the machine account is used only when switched to for a push or a merge.
  - **The machine account's email privacy** ("Keep my email addresses private" and "Block command line pushes that expose my email") was turned on by the owner after the scratch squash exposed the registration address; the profile's public email reads none; the privacy flag's own proof is the first squash merge in the public repository.
- **G4, the move.** On 7 October 2026 the owner ran the one push, from a shell with `gh` switched to the machine account and git's credential answered by the askpass script: `c18a6ff74aeb8ab905bfb4b59e7838e26e825f48` to `refs/heads/main` of `bird66-coach/bird66-template`, nothing else (no `--mirror`, `--all` or `--tags`; 1218 objects, 5.20 MiB). GitHub's main: that commit, no parent, tree `972a8236e6a4d088ac1fe5e2a697cb363203e38f` (the development tip `11cbd77`'s), author and committer `TwinBird66 <338985203+TwinBird66@users.noreply.github.com>`. The first run: **37589778531** (push, actor `TwinBird66`), completed success on every job: gofmt, go vet, go test -race, seam assertions, forbidden dependencies and secrets, iOS build and unit tests, Android build and unit tests, deploy check, web build and copy, isolation gate, pack signature, boundary gate, schema gate, build gate; the commit status `conformance` is success. From this push on, the development repository takes no further merges, keeps its protection, and stays private.
- **G5, the settings and the clone.** With the owner's approval, through the API from his own `gh` session: ruleset 24636323 "main" on the default branch, active, no bypass actor, rules deletion, non-fast-forward, required linear history, pull request (no review count), required status check `build gate` with branches up to date; squash merging only (set at creation); fork pull request approval `all_external_contributors`; secret scanning and push protection enabled. Each read back. The working clone is `~/Code/bird66-template` (written `$WT` from here), cloned from the public repository at `c18a6ff`, with `scaffold.archive` set `--local` to the archive's path and `user.name`/`user.email` set `--local` to the machine account's name and no-reply address. `gh auth setup-git` routes git's GitHub credentials through `gh`'s active account, so the owner's account reads the private development repository and the machine account is switched to for each push and merge in the public one; `gh api user --jq .login` is read before every push. From here every session works in this clone.

- **H1, the identity pass.** In the working clone on `story/2-10-identity-pass`. `readMessages` now also takes each commit's `author` and `committer` lines from the commit object's header (name and address, the date dropped at the last `>`), refuses a header lacking either, and the history scan reads both as text under the seeds and the patterns, labelled `<sha> (commit author)` and `<sha> (commit committer)`, under no path, as the message is; the summary gains `N identities read`, two per commit. `TestHistoryReadsIdentities`: a seed in the author (`--author`), a seed in the committer (`GIT_COMMITTER_NAME`), the short name built from fragments in the author's address (a pattern hit), and a clean two-commit range counting four identities; each hit names only its own line. Mutation row 17, run in the clone and restored: (a) the two `scanBlob` calls removed, the test red; (b) the mutation kept and the test's `t.Errorf` made `t.Logf`, green. The pass over the whole public history: "1 commits, 1391 blobs, 1391 paths, 1 messages read, 2 identities read, 0 unallowed hits, 0 pattern hits", exit 0; the tip scan unchanged. `gofmt -l` prints nothing; `go vet ./...` passes; every `cmd` suite passes.

- **H2, the pull request.** bird66-coach/bird66-template#1, opened by the machine account on `story/2-10-identity-pass` (`01774fe`); its push run 37591695816 and pull-request run 37591719415 green on every job (28 checks), merge state CLEAN under the ruleset. Before the push, the branch's own scans each gated on its own exit status (a first pass had read `tail`'s exit and hid two seed hits: G1's record had named the owner's GitHub account, which is a seed; the line was reworded and the commit amended). The owner merged it by squash from a shell with `gh` switched to the machine account: merge commit `3b70293d1b90726d8eb6f9190fa0b788b2239ce8`, author `TwinBird66 <338985203+TwinBird66@users.noreply.github.com>`, committer `GitHub <noreply@github.com>`. So, with the email setting on, a squash merge by the machine account names only the machine account's no-reply identity and GitHub's own; the identity pass reads both on main's run.

- **I1, the Railway template.** Built in the owner's Chrome, signed in as him, on his choice, in Railway's template composer (template id `1ccd94e3-5bd4-4157-851c-50408c9f4e0b`), from the setup guide's three tables, each setting read back from the page:
  - **The workspace.** The owner's Railway account is on the Trial plan with one workspace, named after him; a second workspace needs the Pro plan, so with his approval the workspace was renamed **`bird66`**. Its avatar URL was his GitHub profile picture; Railway refuses an empty avatar, so with his approval it was set to the machine account's GitHub identicon (a generated pattern, no photo). Railway's marketplace card shows the template's author as the **account's display name**, not the workspace's: the owner's own name showed on the preview, so the account name is put to the owner before publishing (fact 12's "workspace" reading was only half right: the workspace names the owner in Railway's own pages, the card names the account).
  - **`migrate`:** source `bird66-coach/bird66-template`, branch `main`, root directory default (`/`), built from the `Dockerfile` (the composer detects it); start command `/migrate`; restart On Failure, 10 retries (Railway's default); no public networking; no volume; variables `DATABASE_URL` = `${{Postgres.DATABASE_URL}}?sslmode=require` and `INSTANCE_SECRET` = `${{secret(64, "abcdef0123456789")}}`, each with the guide's description.
  - **`instance`:** the same source; health check path `/readyz`; HTTP proxy on port 8080; a volume mounted at `/data`; no start command (the image's own); restart On Failure; the ten variables of the guide's table, each with its description: four set (`INSTANCE_DATABASE_URL`, `INSTANCE_SECRET` = `${{migrate.INSTANCE_SECRET}}`, `PORT` = `8080`, `INSTANCE_CONSOLE_ORIGIN` = `https://${{RAILWAY_PUBLIC_DOMAIN}}`) and six prompted with an empty value, required (`INSTANCE_VENDOR_API_KEY`, `INSTANCE_OPERATOR_EMAIL`, `INSTANCE_MAIL_HOST`, `INSTANCE_MAIL_USERNAME`, `INSTANCE_MAIL_PASSWORD`, `INSTANCE_MAIL_FROM`). The composer draws the references as arrows: instance → migrate → Postgres.
  - **`Postgres`:** Railway's PostgreSQL database service, its image replaced by the guide's pinned `ghcr.io/railwayapp-templates/postgres-ssl:18.6@sha256:359787d8…`; Railway's own volume at `/var/lib/postgresql/data`; no public networking.
  - **The listing:** name `mentor-scaffold`; description (Railway's limit is 75 characters) "A voice-first AI mentor, deployed into your own hosting with your own keys."; category AI/ML; icon the machine account's GitHub identicon as a PNG (`github.com/identicons/<login>.png`; Railway refuses an image URL without a file extension); the overview written from the README and the setup guide in Railway's required structure (1,978 characters: what it is, what hosting involves and the six prompted values, three use cases, two dependencies, Railway's recommended closing section), naming no other business and no owner and carrying no link with a query string. No demo project.
  - **Composer notes for the guide.** A value set in the composer's variable form is lost when the field loses focus with the suggestion box open; the value is typed last, or set without keystrokes. The icon picker accepts an image URL with a file extension. The template's description is capped at 75 characters. The owner's Chrome has a highlighter extension that opens a panel over the composer while typing; it was switched off for railway.com.
  - **The author line and the publish.** With the owner's approval his Railway account's display name was changed to `bird66` and its avatar to the identicon, since the marketplace card reads the account, not the workspace; the card then read "bird66" with the identicon. The owner asked for the pros and cons of publishing and whether it gave the work away; the answer recorded: the code has been public and unlicensed since G4 by the record's own settlement, publishing changes only Railway's listing and starts the author share, and licensing is G-1's. On his word ("publish") the template was published on 7 October 2026: Railway shows "Published to the marketplace", the listing at **https://railway.com/deploy/mentor-scaffold** (the template's code is its slug, `mentor-scaffold`), deployments 0, earnings $0, support health 100%, and an Unpublish button (so unpublishing is the author's own act; moving the template to another workspace is still support's). The listing's link carries no query string (decision 10).
- **I3, prepared before I2's deploy (the merge waits for it).** On `story/2-10-template` in the working clone: the README's Deploy section opens with Railway's button, `[![Deploy on Railway](https://railway.com/button.svg)](https://railway.com/deploy/mentor-scaffold)`, the documented form with its `utm_*` query dropped (decision 10), and a sentence naming the template and its page; the setup guide's "The template" section names the marketplace listing, its link and the source repository `bird66-coach/bird66-template` on `main`, and carries decision 9's maintainer's note (never move or rename the repository); both "Source" rows name the repository; the author section says the template is published from the supplier's workspace `bird66`. `TestTheRailwayLinksCarryNoQuery` gains `templateLink` and the assertion that the README holds a `railway.com/deploy/<code>` or `railway.com/new/template/<code>` link, with two controls that must not match (the button image's page, a bare `/deploy/`). Proof: with only the button line removed the test stayed green, because the README also names the page in prose, which is the wrong instrument; with every template link removed it fails naming the README; restored, `TestTheGuideMatchesConfig` and the whole `deploysmoke` package pass.
- **I2, the second person's deploy: handed over, not yet run.** The owner asked whether a second Railway account of his own would do; no: Railway allows one account per person (fact 12), and AC 7 needs a deployer whose GitHub is not a contributor, which neither his account (the organisation's owner) nor the machine account (Write) can be. For repeated testing of the template itself his own workspace serves, as at 2.9. A hand-out for the second person was written and published as a private page: the walk of decision 12 with the six placeholder values, five screenshots taken today (the listing, the deploy page, the Deploy button, a finished project from the 2.9 test deploy, the console's sign-in page), a drawn picture of Railway's Configure panel (it does not render in a capture), and a prompt the helper pastes into a browser-driving assistant that reads their Railway account email itself and performs every click; the owner drafted the request to a friend. Recorded here when the deploy is reported: the prompts seen, the migrator's `Completed`, the sign-in page on the generated domain, and the project's address. I3's merge waits for it; I4 (eject) follows the merge.

- **J1, the deferred-work closures.** `deferred-work.md` lines 83, 94, 101, 102 and 315 are closed by this story with their decisions; line 354 is closed in part, its two eject limbs left for I4; the code review's note that line 82 stays open is closed; a new section for this story lists what it owes: the licence (G-1), the owner's Railway and account moves, the scratch repositories and the 2.9 test project to delete, I2 to I4 and J2, Stories 11.3 and 12.5, and the rule that every later story works in the public repository's clone.

- **I3, merged on the owner's deferral.** The owner chose on 7 October 2026 to put the second person's deploy off and go on: bird66-coach/bird66-template#2 (the button and the links, J1's closures, the scratch deletions, the wizard note) merges now, by the machine account, and AC 7's "later push" becomes the first merge after that deploy exists (I4's guide change, or any other); the app's auto-merge was switched off so the merger is the machine account, not the owner's account. I2 and I4 stay open as owed work, with the hand-out ready. **The merge, recorded at the code review:** #2 merged by squash as `55c71896e63dc423d1396ad8130bdcf720e6553e` on 7 October 2026 10:29 UTC, merged by the machine account, author `TwinBird66 <338985203+TwinBird66@users.noreply.github.com>`, committer `GitHub <noreply@github.com>`; its last pull-request run 37605569026 (at `be94b54`) and main's push run 37607692635 green on every job. Main's push run after #1's merge, 37592735142, green on every job.
- **J2.** The Dev Agent Record below carries Groups G to J; the status is `review` with I2 and I4 deferred. The code review of Groups G to J runs in its own session on the new repository's two pull requests.

### Owed by the owner before or at the merge

- **E1's signing step.** Add `DEVELOPMENT_TEAM = <your team>` to the untracked `ios/Local.xcconfig` of the clone that signs device builds, and confirm a device build signs. Never commit a team Xcode writes into the project.

### Completion Notes List

- Groups G, H, I1, I3 and J are done in the new repository (7 October 2026, Fable 5.1): the move, the identity pass (#1), the Railway template published, the README's button and the guide's links (#2), the deferred-work closures. I2 and I4 are deferred by the owner and owed; their record lands when the second person's deploy and eject are reported.
- Groups A to F are done in this repository. Group G (the move), H (the identity pass), I (the template, the second person's deploy, the button) and J (the record) follow the development pull request's merge, and from G4 on they happen in the new repository.
- No route, schema, web build, image or deploy check changed. The only behaviour change besides the two capture log lines is the text of four server and Android log strings and the filter's eight rule labels (decisions 2 and 3).

### File List

Groups A to F, against `c141e91`: 141 files, 6 added and 135 modified, none deleted. This file and `sprint-status.yaml` are in the record commit.

**Added:**
- `THIRD-PARTY-NOTICES.md`
- `server/cmd/boundary/history.go`
- `server/cmd/boundary/history_test.go`
- `server/cmd/boundary/patterns.go`
- `server/cmd/boundary/patterns_test.go`
- `server/cmd/deploysmoke/links_test.go`

**Modified:**
- `.github/workflows/ci.yml`
- `README.md`
- `_bmad-output/implementation-artifacts/1-7-move-the-planning-record-that-names-another-business-to-the-archive.md`
- `_bmad-output/implementation-artifacts/1-8-the-boundary-gate.md`
- `_bmad-output/implementation-artifacts/2-1-the-hexagonal-layout-the-three-ports-and-the-seam-check.md`
- `_bmad-output/implementation-artifacts/2-2-configuration-the-composition-root-and-health.md`
- `_bmad-output/implementation-artifacts/2-3-the-one-shot-migrator-and-the-five-database-roles.md`
- `_bmad-output/implementation-artifacts/2-6-the-signed-supplier-pack-and-its-offline-verifier.md`
- `_bmad-output/implementation-artifacts/deferred-work.md`
- `_bmad/custom/bmad-architecture.toml`
- `_bmad/custom/bmad-check-implementation-readiness.toml`
- `_bmad/custom/bmad-code-review.toml`
- `_bmad/custom/bmad-correct-course.toml`
- `_bmad/custom/bmad-create-architecture.toml`
- `_bmad/custom/bmad-create-epics-and-stories.toml`
- `_bmad/custom/bmad-create-prd.toml`
- `_bmad/custom/bmad-create-story.toml`
- `_bmad/custom/bmad-dev-auto.toml`
- `_bmad/custom/bmad-dev-story.toml`
- `_bmad/custom/bmad-edit-prd.toml`
- `_bmad/custom/bmad-prd.toml`
- `_bmad/custom/bmad-quick-dev.toml`
- `_bmad/custom/bmad-retrospective.toml`
- `_bmad/custom/bmad-spec.toml`
- `_bmad/custom/bmad-validate-prd.toml`
- `android/app/build.gradle.kts`
- `android/app/src/androidTest/kotlin/example/mentor/transport/TurnTransportDeviceTest.kt`
- `android/app/src/debug/AndroidManifest.xml`
- `android/app/src/debug/res/xml/network_security_config.xml`
- `android/app/src/main/AndroidManifest.xml`
- `android/app/src/main/kotlin/example/mentor/SessionActivity.kt`
- `android/app/src/main/kotlin/example/mentor/capture/CaptureEngine.kt`
- `android/app/src/main/kotlin/example/mentor/capture/CaptureLog.kt`
- `android/app/src/main/kotlin/example/mentor/capture/CaptureTiming.kt`
- `android/app/src/main/kotlin/example/mentor/capture/LogcatCaptureSink.kt`
- `android/app/src/main/kotlin/example/mentor/capture/MicrophoneAccess.kt`
- `android/app/src/main/kotlin/example/mentor/capture/OnDeviceSpeechSource.kt`
- `android/app/src/main/kotlin/example/mentor/capture/SessionCaptureService.kt`
- `android/app/src/main/kotlin/example/mentor/capture/SpeechSource.kt`
- `android/app/src/main/kotlin/example/mentor/content/ContentStore.kt`
- `android/app/src/main/kotlin/example/mentor/designsystem/Fonts.kt`
- `android/app/src/main/kotlin/example/mentor/designsystem/Tokens.kt`
- `android/app/src/main/kotlin/example/mentor/session/AiAndYourData.kt`
- `android/app/src/main/kotlin/example/mentor/session/BottomNav.kt`
- `android/app/src/main/kotlin/example/mentor/session/PermissionRecord.kt`
- `android/app/src/main/kotlin/example/mentor/session/PermissionSheet.kt`
- `android/app/src/main/kotlin/example/mentor/session/PointerFraming.kt`
- `android/app/src/main/kotlin/example/mentor/session/SessionButton.kt`
- `android/app/src/main/kotlin/example/mentor/session/SessionController.kt`
- `android/app/src/main/kotlin/example/mentor/session/SessionScreen.kt`
- `android/app/src/main/kotlin/example/mentor/session/SessionUiState.kt`
- `android/app/src/main/kotlin/example/mentor/session/TranscriptSheet.kt`
- `android/app/src/main/kotlin/example/mentor/transport/ClientConfiguration.kt`
- `android/app/src/main/kotlin/example/mentor/transport/ReplyPlayer.kt`
- `android/app/src/main/kotlin/example/mentor/transport/TimeOfDay.kt`
- `android/app/src/main/kotlin/example/mentor/transport/TurnTransport.kt`
- `android/app/src/test/kotlin/example/mentor/capture/CaptureEngineTest.kt`
- `android/app/src/test/kotlin/example/mentor/session/PermissionGateTest.kt`
- `android/app/src/test/kotlin/example/mentor/session/PermissionSheetTest.kt`
- `android/app/src/test/kotlin/example/mentor/session/PracticeTest.kt`
- `android/app/src/test/kotlin/example/mentor/session/SessionSurfaceContractTest.kt`
- `android/app/src/test/kotlin/example/mentor/session/StatementFrameSeamTest.kt`
- `android/app/src/test/kotlin/example/mentor/session/TranscriptTest.kt`
- `android/app/src/test/kotlin/example/mentor/transport/TurnTransportTest.kt`
- `android/gradle/libs.versions.toml`
- `android/settings.gradle.kts`
- `ci/required-checks.tsv`
- `docs/AI-MENTOR-BUSINESS-MODEL-V2.md`
- `docs/PLANNING-RECORD.md`
- `docs/companion-chatbot-requirements.yaml`
- `docs/decisions/CHANGESET-publication-2026-10-07.md`
- `ios/Dev.xcconfig`
- `ios/Info.plist`
- `ios/Mentor.xcodeproj/project.pbxproj`
- `ios/Mentor/Capture/CaptureEngine.swift`
- `ios/Mentor/Capture/CaptureLog.swift`
- `ios/Mentor/Capture/CaptureTiming.swift`
- `ios/Mentor/Capture/OnDeviceSpeechSource.swift`
- `ios/Mentor/Capture/SessionAudio.swift`
- `ios/Mentor/Capture/SpeechSource.swift`
- `ios/Mentor/Capture/VoiceActivity.swift`
- `ios/Mentor/Content/ContentStore.swift`
- `ios/Mentor/DesignSystem/FontAssets.swift`
- `ios/Mentor/DesignSystem/Fonts/README.md`
- `ios/Mentor/DesignSystem/Tokens.swift`
- `ios/Mentor/Session/AIAndYourData.swift`
- `ios/Mentor/Session/BottomNav.swift`
- `ios/Mentor/Session/PermissionRecord.swift`
- `ios/Mentor/Session/PermissionSheet.swift`
- `ios/Mentor/Session/PointerCard.swift`
- `ios/Mentor/Session/SessionButton.swift`
- `ios/Mentor/Session/SessionView.swift`
- `ios/Mentor/Session/StubDestination.swift`
- `ios/Mentor/Session/TranscriptSheet.swift`
- `ios/Mentor/Transport/ClientConfiguration.swift`
- `ios/Mentor/Transport/README.md`
- `ios/Mentor/Transport/ReplyPlayer.swift`
- `ios/Mentor/Transport/TimeOfDay.swift`
- `ios/Mentor/Transport/TurnTransport.swift`
- `ios/MentorTests/CaptureEngineTests.swift`
- `ios/MentorTests/CaptureTestDoubles.swift`
- `ios/MentorTests/ColourContractTests.swift`
- `ios/MentorTests/PermissionSheetTests.swift`
- `ios/MentorTests/PracticeTests.swift`
- `ios/MentorTests/SessionSurfaceContractTests.swift`
- `ios/MentorTests/SessionSurfaceRenderTests.swift`
- `ios/MentorTests/SessionSurfaceTests.swift`
- `ios/MentorTests/StatementFrameTests.swift`
- `ios/MentorTests/TranscriptTests.swift`
- `ios/MentorTests/TurnTransportTests.swift`
- `ios/MentorTests/VoiceActivityTests.swift`
- `ios/MentorTests/VoiceOverTests.swift`
- `server/cmd/boundary/main.go`
- `server/cmd/boundary/main_test.go`
- `server/cmd/denyscan/client_absence_test.go`
- `server/cmd/requiredchecks/workflow_test.go`
- `server/core/classifierprompt.go`
- `server/core/core.go`
- `server/core/core_test.go`
- `server/core/filter.go`
- `server/core/filter_test.go`
- `server/core/lexicon.txt`
- `server/core/prompt.go`
- `server/core/prompt_test.go`
- `server/core/promptversions.go`
- `server/core/promptversions_test.go`
- `server/core/reply.go`
- `server/core/safety.go`
- `server/core/safety_test.go`
- `server/core/sentences.go`
- `server/storage/schema/sql/LINEAGE.md`
- `server/transport/transport.go`
- `server/transport/transport_test.go`
- `tts/README.md`
- `tts/server.py`

In the archive: `MANIFEST-story-2-10.tsv` and a README section (commits `7d38271`, `aa2ae9e`).

**In the new repository (Groups G to J), against `c18a6ff`:** modified `server/cmd/boundary/history.go`, `server/cmd/boundary/history_test.go` and this file (#1, merged `3b70293`); `README.md`, `docs/setup-guide.md`, `server/cmd/deploysmoke/links_test.go`, `_bmad-output/implementation-artifacts/deferred-work.md`, `_bmad-output/implementation-artifacts/sprint-status.yaml` and this file (#2, merged `55c7189`). Nothing was added or deleted.

## Code Review Record

### Agent Model Used

Claude Fable 5.1 (claude-fable-5-1), 7 October 2026, in a worktree of its own on `story/2-10-review` cut from `story/2-10-develop` at `bc3c059`. The five review layers were fresh agents of the same model, read-only, each told to fire every pattern on a plant first and to reproduce every gate finding with the built binary in a scratch repository.

### What the review changed

Every patch is listed under Review Findings. In sum:
- **The gate.** The pattern rules now read the UTF-16 reading as the seeds do; a pattern hit on a path is printed with the refused span masked (`[refused]`); the allow-list refuses a row with an empty path; the history scan passes `--ignore-submodules=none` (and the config), reads each commit's message from the commit object itself (so a NUL byte cannot truncate it), and its tests assert the blob and path counts and plant a seed on a side-branch commit that a merge brings in; `workflowFile` reads the suffix in any case; rule 2 is bounded on the left by hand, not by `\b`, so an identifier tail cannot slip it past, and its hit line is counted from the name; the run-time self-test reads each sample through `applies` at a workflow or a plain path, through `isWorkflowFile`, which the test breaks both ways. Rule 1 stays case-sensitive by decision: a vendor file under `.claude/skills/` holds the English word in brackets.
- **CI's shape test.** Both history pin tests now pin the `env:` block and require the `if:` to sit in the step that runs the history line and in no other.
- **The links test** reads the scheme and host in any case and a userinfo part, with three more planted controls.
- **The product.** Ruling 1's rename (`/v1/consent/vendor`, `permission.vendor.*`, the two device record keys, the seam check's route list, the enum and case names, five iOS tests). Ruling 2's edit to CCR-13's authority line. A false ordering claim in `filter.go`'s comment on `patterns`, a mid-clause sentence in `safety.go`, a dangling "CCR-05;" in `tts/`, a grammar slip in `SessionCaptureService.kt`, one test message aligned across the clients, two dead `+ ""` concatenations, the Gradle wrapper's version in `THIRD-PARTY-NOTICES.md`.
- **The record.** This file's fact 6 no longer writes the tag word beside a rule number; Story 1.7's record no longer spells out the archived policy's file name or quotes its rule by number; the keep-list is complete; decision 2's note on the architecture citations; the two rulings; the changeset's status line.

### The suites and the scans, after the patches

- `gofmt -l` prints nothing; `go vet` passes; `go test -race -count=1 ./...` on a scratch database with `INSTANCE_REQUIRE_DB=1`: 32 packages ok, no failure; the seam check: "all 19 seam assertions pass".
- Android: 149 unit tests, 0 failures, 0 skipped. iOS: 173 tests in 21 suites, the two `VoiceOverTests` cases failing that fail on this machine for every branch and pass on CI (memory: local client test environment); nothing else fails.
- The gate at the tip and over the branch's history, denyscan at the tip and over the branch's history: all clean (the counts are in the commit's own run, below). The forms scan over every changed file and every commit message: no hit, the plant fired through the same command. The two refused patterns over the changed files: no hit.

### The review's mutation table

Run by a driver in the scratchpad that applies each row's product mutation, runs the named test, neuters that test's assertions (`t.Errorf`/`t.Fatalf` → `t.Logf` inside the function) and runs it again, restoring every file after each row. (a) must print `--- FAIL` for the named test; (b) must pass.

| # | (a) Mutation | Named test | (a) | (b) |
|---|---|---|---|---|
| R1 | the UTF-16 reading dropped from the pattern scan (`scanBlob`) | `TestAUTF16BlobIsReadByThePatterns` | red | green |
| R2 | the empty-path refusal in `parseAllow` made unreachable (`&& false`) | `TestAnAllowRowWithAnEmptyPathIsRefused` | red | green |
| R3 | the path label printed unmasked | `TestAPatternInAPathFailsTheRun` | red | green |
| R4 | `--ignore-submodules=none` dropped from `rawArgs` (the `-c` config alone does not hold against a tracked `.gitmodules`) | `TestHistoryReadsEachCommit`, the submodule case | red | green |
| R5 | the message cut at its first NUL after the object read | `TestHistoryReadsEachCommit`, the NUL case | red | green |
| R6 | `workflowFile` reads the suffix case-sensitively | `TestThePatternsRefuseTheirSamples`, the `.YML` case | red | green |
| R7 | rule 2 back to `\b…\b` | `TestThePatternsRefuseTheirSamples`, the joined cases | red | green |
| R8 | the self-test matches `rx` directly, not through `findPatterns` | `TestAPatternSelfTestReadsThroughApplies` | red | green |
| R9 | `BEFORE: ${{ github.sha }}` in the boundary job's env block | `TestTheBoundaryHistoryScanReadsThePushsCommits` | red | green |
| R10 | `--first-parent` on both history passes | `TestHistoryReadsEachCommit`, the merge case's side-branch seed | red | green |
| R11 | `(?i)` dropped from the links regex | `TestTheRailwayLinksCarryNoQuery`, its upper-case controls | red | green |

Every (a) printed `--- FAIL` for the named test and none was a build failure; every (b) passed. The driver is `mutate.py` in the review session's scratchpad; its rows are the ones above, with the exact replacement text.

### Code review of Groups G to J — 7 October 2026

**Agent model used.** Claude Fable 5.1 (claude-fable-5-1), on `story/2-10-g-to-j-review` cut from `main` at `55c7189`, in the working clone. Groups G to J were developed on the same model; the owner was told at the start and chose to proceed. Three layers, fresh read-only agents of the same model: a blind hunter and an edge-case hunter on the identity pass and the links test, and an acceptance auditor on the story against the tree, GitHub and Railway; each reproduced its gate findings with the built binary on scratch repositories, the canary as the only seed.

**What the review changed.**
- **The gate.** The history scan's message and identity passes are one object pass: each commit object is read whole from the store and scanned as one text, labelled `<sha> (commit object)` with the object's line number, so the author and the committer (decision 5), a `gpgsig` block, a `mergetag` block's tagger and message, an `encoding` or unknown header line, a second `author` line and text after an address are all read; the summary counts `N commit objects read` from a counter incremented per scan, so the count case can fail. A header lacking an `author` or a `committer` line is still refused as not git's output. `TestHistoryReadsIdentities` became `TestHistoryReadsTheCommitObject`: seeds in the author and the committer by line, the short name in an address as a pattern hit with no seed hit, a `mergetag` tagger, a `gpgsig` continuation line, an unknown header key, the first of two author lines, text in the date's place, a header lacking a committer (exit 2), and the count. The straddle the layers claimed (a seed split across the author's name and the committer's) cannot match in any reading and was not made a case.
- **The links test** locates the README's deploy button and judges its target against the template's documented forms with nothing after the code, requires exactly one button, and carries seven refused controls and the prose-only control; the former whole-file `templateLink` is gone.
- **The guide.** The maintainer's note no longer asserts GitHub's repository id changes on a rename (it does not); the author section says the card names the publishing account's display name, with the workspace's name in Railway's own pages.
- **The record.** Task I3's deferral note; row 17's new name; the File List's new-repository paragraph; #2's merge and runs; dw:354's deploy limb kept for I2; the stale items in the new deferred section; the widened seed-hit entry; the sprint-status line; the stale comments in `history.go` and `main.go`.
- **The owner's two commands**, handed at the end and run by the owner from his own `gh` session on 7 October 2026 (the auto-mode classifier refuses settings changes on the public repository, as it refuses merges): ruleset **24645820** `tags`, target `tag`, active, `refs/tags/**` included and nothing excluded, rules creation, update and deletion, no bypass actor, read back with `current_user_can_bypass: never`; and `allow_auto_merge` on the repository set to `false`, read back. Decision 13's settings list now has both.

**The suites and the scans, after the patches.** `gofmt -l` prints nothing; `go vet ./...` passes; `go test -count=1 ./...` passes in every package (no database required this run: no package touching the database changed); the seam check prints "all 19 seam assertions pass". The forms scan (`grep -i -P -f` with the archive's forms file) over the eight changed files: exit 1 after its plant fired (exit 0); the two refused patterns over the same files: exit 1 after their plant fired (2 lines). The gate at the tip and over the branch's history, and denyscan at the tip and over the branch's history, are in the commit's own run below.

**The review's mutation table.** Run by a script on a copy of the tree in the review session's scratchpad (`mut/run.sh`), each row restored after its run; (a) must print `--- FAIL` for the named test, (b) neuters that test's `t.Errorf`/`t.Fatalf` to `t.Logf` and must pass.

| # | (a) Mutation | Named test | (a) | (b) |
|---|---|---|---|---|
| R12 | the object pass removed (the scan call and the counter) | `TestHistoryReadsTheCommitObject`: all nine cases red, the count case among them | red | green |
| R14 | only the tree, parent, author and committer lines and the message scanned (the former shape) | `TestHistoryReadsTheCommitObject`: the `mergetag`, `gpgsig` and unknown-line cases | red | green |
| R15 | the README's button retargeted to Railway's front page, the prose sentence kept | `TestTheRailwayLinksCarryNoQuery`, the button's target | red | green |
| R16 | the README's button target given `?utm_source=button` | `TestTheRailwayLinksCarryNoQuery`, the query check and the button's target | red | green |

A row that made the summary's count arithmetic again while keeping the scan did not compile (an unused counter) and is not a row; R12's count case is that row's evidence. Row 17 of the story's table now reads as R12.

### Change Log

- 7 October 2026: development, Groups A to F, in this repository (commits `a3808a9`, `a86a6f9`, `ca6434a`, `dd7a330`, `162e42b` and the record commit); status `in-progress` until Groups G to J.
- 7 October 2026: code review on Fable 5.1, two rulings and twenty-one patches, on `story/2-10-review`; status stays `in-progress`, since Groups G to J follow the merge.
- 7 October 2026: Groups G to J on Fable 5.1 in the new repository `bird66-coach/bird66-template` (branches `story/2-10-identity-pass`, #1, and `story/2-10-template`, #2); the template published on Railway; I2 and I4 deferred by the owner; status `review`.
- 7 October 2026: code review of Groups G to J on Fable 5.1 (the same model as their development, on the owner's word), one ruling (a tag ruleset) and fourteen patches, on `story/2-10-g-to-j-review`; the tag ruleset 24645820 created and auto-merge switched off by the owner the same evening; status `done`, with I2 and I4 owed.
