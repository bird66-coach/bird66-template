---
baseline_commit: 80c4328
---

# Story 2.11: Deploy from the operator's own copy of a private template

Status: ready-for-dev

<!-- Created 24 December 2026 by bmad-create-story against 80c4328, which is main after Story 2.10's code review of Groups G to J merged (#3). Every cite below is against 80c4328 unless it names the archive, the changeset or a URL.

Four parallel read-only extractions, each made against the tree and none taken from an older draft:
- **The governing text:** every "current text" quote, count and line number in CHANGESET-private-template-2026-12-24 checked against the business model, the archived PRD, the spine and the epics; its ten checks run before application; what it does not edit.
- **The built tree:** the README, the setup guide, every test in `server/cmd/deploysmoke`, every other reader of the README or the guide, the workflow, `ci/required-checks.tsv` and its shape test, the deploy check, the root files, the boundary gate, `docs/PLANNING-RECORD.md`, `deferred-work.md`.
- **The earlier records:** Stories 2.9 and 2.10 whole (facts, decisions, records, what each left owed), Story 1.8's Rulings 2 and 3.
- **GitHub and Railway as documented today:** GitHub's pages on template repositories, rulesets, Actions billing, secret scanning and outside collaborators, and Railway's documentation whole (https://docs.railway.com/llms-full.txt), all read 24 December 2026.

**The owner's instruction.** The nine rulings of 24 December 2026 are settled and are not put again. The changeset they produced is APPROVED as written and is carried in this story's pull request unapplied: development applies it. Routine engineering choices are taken and recorded below, each with its cost. Seven questions are the owner's and are listed first. Status stayed `drafted` until the owner had read this file; the read was taken on 24 December 2026 and its rulings are recorded below.

**Validation.** Two rounds by independent read-only agents, 24 December 2026. Round one, three agents (every cite and count against the tree; the design as the developer meets it; the GitHub and Railway statements against the saved pages): about 300 cites and claims checked; 17 wrong, 33 imprecise or overstated, 2 blockers, 9 gaps and 3 owner-level points taken without saying so; all corrected. Round two, one agent on the revised text: about 185 items checked; 0 wrong, 5 inconsistent, 6 imprecise; all corrected. That agent also staged the notice of Ruling 5 in a scratch clone and ran both gates: each exit 0.

Every finding was applied or answered in this file. -->

**This file names no other business and not the owner.** "From then on, scaffold planning documents and stories name no other business" (D-15), and not the owner (CCR-59).

**How this file cites.**
- `cs:N` is line N of `docs/decisions/CHANGESET-private-template-2026-12-24.md`; "Edit 4f" and the like are its sub-edits.
- `bm:N` is `docs/AI-MENTOR-BUSINESS-MODEL-V2.md`; `epics:N` is `_bmad-output/planning-artifacts/epics.md`; `spine:N` is the architecture spine; `prd:N` is the archived PRD (`docs/PLANNING-RECORD.md` says where).
- `guide:N` is `docs/setup-guide.md`; `readme:N` is `README.md`; `dw:N` is `_bmad-output/implementation-artifacts/deferred-work.md`; `2-9:N` and `2-10:N` are those story files.
- `GH:` is a page of GitHub's documentation and `RW:` a page of Railway's, each read 24 December 2026.
- Code as `path:line` under the repository root.

## Owner rulings taken at the read — 24 December 2026

Put one at a time on pull request 7, as below, each with its recommendation.
- **Ruling 1: option A.** The machine account is turned into an outside collaborator with Read for the test and generates the private copy into its own account, by the command line and by the web page; the deploy is made from the owner's Railway account by the guide alone; the owner then restores the machine account's membership and Write. The four costs stand as put: a first-time operator's deploy is owed to the first accepted operator; development pauses while the account is at Read; the copy's ruleset step is written but not shown unless that account is put on GitHub Pro; every push to the copy is held by Railway for approval, and the owner's GitHub account never commits to the copy.
- **Ruling 2: option A.** The guide states the paid GitHub plan as a requirement in "What you need", before any step, and says in one sentence what stays open without it. Whether the business model needs a line on what an operator pays GitHub was not ruled and stays the owner's to say.
- **Ruling 3: option A.** The organisation moves to GitHub Team, two seats. The plan and its payment are the owner's step. Secret scanning is not bought back (decision 9); the owner did not ask for it.
- **Ruling 4: option A.** The workflow stays as it is; the owner puts a payment method and a spending limit on the organisation; the guide tells the operator the cost of a run.
- **Ruling 5: option A.** The notice is the text in the block below, as a root `LICENSE` committed by the machine account, with the README's two-sentence "Licence" section saying the wording awaits counsel.
- **Ruling 6: option A.** The tree is left as it is for this story. No operator is invited before a licence exists (G-1).
- **Ruling 7: option A.** Development prepares the two-edit residue changeset in its first pull request, PROPOSED, and applies it in the second only once the owner approves it.
- **The reading of "updates reach it as pull requests": confirmed.** This story builds no update route; the guide says nothing reaches a copy unless the operator brings it in; how the supplier offers updates is milestone two (Edit 4h).
- **Decisions 1 to 9: endorsed as recorded,** in one answer, none pulled out.

Rejected: ruling 1 options B and C; ruling 2 option B; ruling 3 option B; ruling 4 options B and C; ruling 5 options B, C and D; ruling 6 option B; ruling 7 option B. Not put, because they are the owner's own steps and not rulings: unpublishing and deleting the Railway template, and the other steps listed under "Steps only the owner takes". The section below is kept as it was put.

## For the owner's read

One approved changeset, carried unapplied. Seven rulings, put one at a time at the read, each with a recommendation. Then the steps that only the owner can take.

**Ruling 1: who makes the test copy and the test deploy** (AC 5, AC 6; facts 9, 10, 15).

The acceptance text wants "an account with read access only" to generate a repository and deploy it "following the setup guide and nothing else". An invited operator will be an outside collaborator with Read on the private template. GitHub's two pages disagree on whether such an account may generate from a private organisation-owned template (fact 9), so this is the one thing the test most needs to show. The supplier may hold only one free personal account and one free machine account under GitHub's terms, and one Railway account per person.

- **Option A (recommended): the machine account, turned for the test into an outside collaborator with Read.**
  - The owner converts the machine account from organisation member to outside collaborator with Read on the template. It generates a private copy into its own account, by the web page and by the command line, and the record says which worked. The owner then restores its membership and its Write.
  - The deploy is made from the owner's Railway account, by the guide's steps and nothing else, driven through the browser on the owner's word as Story 2.9's was. The copy's owner gives the owner's GitHub account access to the copy, which the guide asks of every operator (decision 4, section 3).
  - **For it:** it tests exactly the access an operator will have, and it can be done this week.
  - **Cost:**
    - The Railway account is not a stranger's: it has deployed this image before. A first-time operator's deploy is still unseen, and is recorded as owed to the first accepted operator.
    - While the machine account is at Read it cannot push to the template, so development pauses for that step.
    - The copy sits in a free personal account, which has no rulesets on a private repository (fact 11). The ruleset step is therefore written but not shown, unless that account is put on GitHub Pro for the test.
    - Every push to the copy is the machine account's, which has no Railway account, so Railway holds each for approval (fact 8). The owner's own GitHub account must never commit to the copy: the copy's CI would refuse its identity (fact 15).
- **Option B: a second person does both halves.** Literal. **Cost:** it waits on a helper, as Story 2.10's deploy by a second person has since 7 October 2026 (dw:382), and that person would hold the private source before any licence exists (G-1).
- **Option C: hold AC 5 to AC 7 for the first accepted operator.** **Cost:** the story stays open with its guide unproven until a customer arrives, and the first customer meets every fault.

**Ruling 2: the operator's branch protection needs a paid GitHub plan** (AC 3; facts 11, 12).

On a private repository, rulesets and protected branches exist only on GitHub Pro (a personal account) or Team (an organisation). On a free plan the guide's ruleset step cannot be done at all. Without it, nothing documented stops a commit pushed with a skip directive from deploying untested: such a commit gets no run at all, and Railway's page does not say what Wait for CI does then (fact 12).

- **Option A (recommended): the guide states the paid plan as a requirement**, in "What you need", before any step, and says in one sentence what stays open without it. **For it:** AD-13's rule, "The deploy target deploys a code commit only after CI passes it" (spine:166), holds only with the ruleset. **Cost:** every operator pays GitHub monthly, on top of Railway and the vendors; GitHub's page gives the price and the guide does not quote it. The business model prices the supplier's own charges and has no line on what an operator pays GitHub; whether it needs one is yours to say.
- **Option B: the guide offers both routes**, the ruleset on a paid plan, or Wait for CI alone on a free one with the gap stated. **Cost:** on a free plan AD-13's rule is knowingly unmet and rests on the operator's habit, and Story 11.4's walk has nothing to verify there.

**Ruling 3: the supplier's own repository lost its protection when it went private** (fact 11).

The organisation is on the free plan. Since the repository became private, GitHub answers every ruleset and branch-protection request for it with "Upgrade to GitHub Pro or make this repository public", and reports `main` as not protected. Story 2.10's two rulesets no longer hold: the required `build gate` check on `main` (2-10 decision 13), and the refusal of tags, ruled at the code review of Groups G to J (2-10:920). Nothing in GitHub now stops a direct push to `main`.

- **Option A (recommended): move the organisation to GitHub Team**, two seats (the owner and the machine account). The rulesets apply again. **Cost:** a monthly charge per seat, and on a paid plan each outside collaborator on a private repository takes a seat too (GH outside collaborators): one more for every invited operator.
- **Option B: stay on the free plan.** Protection is by convention: the machine account opens pull requests and the owner merges. **Cost:** a mistaken push to `main` is not refused, Railway would deploy it for any operator who had merged it, and nothing the supplier owns can show the guide's ruleset step.

Either way, GitHub's secret scanning lapsed with the repository's visibility and is not bought back (decision 9): on Team it is a paid add-on, and denyscan stays the gate. Say at the read if you want it.

**Ruling 4: GitHub Actions is no longer free here, nor for an operator** (AC 5; fact 13).

A private repository's Actions use is charged against a monthly allowance, and stops when the allowance is spent unless a payment method is on file. One run of this workflow costs about $0.43 at GitHub's listed rates, about 70% of it the iOS job on macOS. The free allowance is $12 a month, about 27 runs, and a push to a pull request makes two runs.

- **Option A (recommended): keep the workflow as it is, put a payment method and a spending limit on the organisation, and have the guide tell the operator the cost of a run.** **For it:** the build gate keeps every check on every push (Story 1.6's Ruling 1). **Cost:** a monthly Actions bill for the supplier and for each operator, growing with pushes.
- **Option B: ask for a story that cuts the cost**, for instance running the iOS job only when `ios/` changes. **Cost:** a changeset to the workflow's shape, which today refuses path filters (`server/cmd/requiredchecks/workflow_test.go:184`), and a required check that sometimes does not run.
- **Option C: do nothing.** **Cost:** when the allowance runs out mid-month no run starts, and what Railway's Wait for CI does with a commit that has no run at all is not documented (fact 12).

**Ruling 5: the notice's wording** (AC 8; facts 14, 15).

Two notices were proposed on 10 October 2026, in two pull requests minutes apart, both closed unmerged. The first named a person in its copyright line, and the gate refused its text. The second named the organisation; the gate passed its text at the tip ("1392 files, 0 unallowed hits") and refused only its commit, whose author's lines hold seeds. The second's eleven lines, less the one sentence option A drops and with the one it adds, are:

```text
Copyright (c) 2026 bird66. All rights reserved.

This software, including its source code, documentation, data files and every other file in this repository, is proprietary.

No licence is granted to any person to use, copy, modify, merge, publish, distribute, sublicense, deploy, host or sell this software or any part of it, or to create derivative works from it, except under a separate written licence agreement with the copyright holder.

The requirement set in docs/companion-chatbot-requirements.yaml is also published openly, and this notice does not restrict that publication.

Third-party components in this repository remain under their own licences, as listed in THIRD-PARTY-NOTICES.md and in the licence files beside them. Nothing in this notice restricts the rights those licences grant in those components.

Licensing enquiries: https://bird66.com
```

- **Option A (recommended): the text above, as a root `LICENSE`, committed by the machine account.**
  - **Dropped:** "Viewing this repository, or forking it within GitHub as GitHub's Terms of Service permit, grants no right to use, deploy, modify or distribute the software." It was written for a public repository; on a private one it describes a right nobody has.
  - **Added:** the sentence on the requirement set. Without it the notice calls "every other file in this repository" proprietary, and the tree carries the 61 requirements, which your ruling 5 keeps "open and public" (cs:21).
  - The README gains a "Licence" section of two sentences: all rights are reserved, and the wording awaits counsel (G-1).
  - **Cost:** the added sentence is drafted here, not by counsel, and says the requirements are published when no publication yet exists outside this repository.
- **Option B: the second notice less the forking sentence, with nothing added.** **Cost:** on its face it makes the requirement file proprietary, against ruling 5, until counsel rewrites it.
- **Option C: the second notice whole.** **Cost:** B's, and a sentence about forking that no longer fits.
- **Option D: the copyright line alone.** **Cost:** it says nothing of third-party components, which keep their own licences, nor of the requirement set.

**Ruling 6: what an operator's copy carries** (fact 17).

A repository generated from the template is a copy of every tracked file. That includes the business model (prices, the legal position, the supplier's working name), every changeset in `docs/decisions/` with its rejected options, the epics and every story file, this one among them. Story 2.10's decision 6 kept all of it when the repository was to be public; the readers are now paying customers.

- **Option A (recommended): leave the tree as it is for this story, and say so.** The workflow bindings tell an agent in an operator's copy that "the governing record is what the tree carries: the requirements file, the business model, the architecture spine and the epics" (`_bmad/custom/bmad-create-story.toml:12`), and tests in two suites read the UX contract under `_bmad-output/` (`server/core/theme_test.go:16`; Android's token-parity and contract-label tests). No operator is invited before a licence exists (G-1), so nothing leaks meanwhile. **Cost:** if nothing changes before the first invitation, the first operator reads the supplier's pricing reasoning and planning record.
- **Option B: ask for a story, before the first invitation, that moves the business model and the decision records out of the template.** **Cost:** a changeset to sixteen bindings and to `docs/PLANNING-RECORD.md`, and an agent in an operator's copy loses the documents the bindings name.

**Ruling 7: two governing lines the changeset does not reach** (fact 3).

After the changeset is applied as written, two lines of `epics.md` still describe the old model: epics:166, "NFR-4 Portability: nothing in the instance depends on Railway beyond the template", which Edit 2j rewrites in the PRD but not in this copy of it; and epics:2110, Story 12.7's "the owner deploys from the button".

- **Option A (recommended): development prepares a second, two-edit changeset in its first pull request, PROPOSED, and applies it in a later one only once you approve it.** FR-91 leaves no other lawful route to change them. **Cost:** one more approval.
- **Option B: leave both lines.** **Cost:** `epics.md` says "Requirement identifiers are cited, never paraphrased in place of a citation" (epics:25) and would then disagree with the PRD on NFR-4.

**One thing your ruling 7 says that GitHub does not offer.** "Updates reach it as pull requests" (cs:23). A copy generated from a template shares no history with it, so GitHub cannot open a pull request from the template to a copy, and has no other route (fact 9). This story does not build one: the guide says that nothing reaches a copy unless the operator brings it in, and how the supplier offers updates is left to milestone two (Edit 4h). Not a ruling; say at the read if that reading is wrong.

**Steps only the owner takes.** None is an agent's task; each is done by the owner, or by the agent on the owner's word given at the time, and recorded with its date.
- Unpublish the template `mentor-scaffold` on Railway, and note the deployment count its page shows on that day. Railway's documentation implies that an unpublished template's address still works, since an unpublished template is a draft with a link to share (fact 8). Recommended: delete it as well, once the count is noted. Its source is now a private repository no stranger's deploy could build from, so the draft is of no use. **Cost:** the count and the listing's history go with it.
- Mark `bird66-coach/bird66-template` a template repository in its settings, and keep it private.
- Whatever Rulings 1, 3 and 4 need: the machine account's conversion and its restoration, the plan, the payment method.
- Sign in as the machine account in the browser, for two things under Ruling 1's option A: generating the copy through GitHub's web page, and installing Railway's GitHub app on that account with the copy alone in its scope. Then give the owner's GitHub account access to the copy, so the Railway project has a member with access to it (fact 8).
- Delete the branch that the first closed notice pull request of 10 October left on the remote, and the Story 2.9 test template and project on Railway (dw:380), whose reason to wait is gone.
- Invite a first operator. Not before a licence exists (G-1): this story writes a notice, not a licence.
- Merge each pull request.

**Already settled by the record, and not put again:** the nine rulings of 24 December 2026 (cs:15-25); the changeset's four edits, approved as written (cs:5).

## What the tree, GitHub and Railway hold that the acceptance text assumes

**Seventeen facts decide this story's shape.**

1. **The changeset's quotes are exact.** Every "current text" in every sub-edit occurs at its stated line with its stated count: 28 strings, FR-5's seven lines as one block among them. Its line numbers are all pre-application and go stale as soon as Edit 4a is applied, which adds lines above the rest. → decision 1.
2. **Its checks table has four faults.** → decision 1.
   - The two `-E` checks are written with `\|`, the escape a Markdown table needs. Copied as written they print 0 before any edit: a pass that proves nothing. With a plain `|` they print 4 (business model) and 7 (PRD) today.
   - "Run each from the repository root (Edit 2 from the archive's root)" (cs:391) is wrong for four of them: the PRD checks name a bare `prd.md` and the spine checks a bare `ARCHITECTURE-SPINE.md`, so each exits 2 where the changeset says to run it.
   - `grep -c` exits 1 when it prints 0. A check that expects 0 therefore ends with exit 1, and a missing file with exit 2. The gate is the printed number, with exit 2 a failure.
   - The table tests none of Edits 1a, 1e, 1f, 2a, 2c, 2e, 2h, 2i, 2j, 2m, 3b, 4a, 4b, 4d, 4g or 4h, nor either memlog line.
3. **It leaves two lines of the old model in `epics.md`:** epics:166 and epics:2110. → Ruling 7.
4. **The spine's memlog is not in this tree.** The spine's folder holds one file. The memlog is in the archive at the spine folder's same relative path; the PRD's memlog is in the archive too, beside the PRD. Edit 3's three text edits land here; its memlog line lands in the archive. Edit 2a's "close the added bracket at the end of the line, as the earlier entries do" describes a form prd:6 does not have: the earlier entries sit inside one bracket. → decision 1.
5. **One test requires the button the changeset removes.** `TestTheRailwayLinksCarryNoQuery` (`server/cmd/deploysmoke/links_test.go:54`) fails with "README.md holds 0 deploy buttons, want exactly one" (`:80-82`) once readme:16 goes, and stops with "no Railway link was read" (`:67-69`) if no Railway link is left in the README or the guide. The guide's `https://docs.railway.com/` (guide:5) is such a link. → decision 6.
6. **The other guide test pins only the two variable tables.** `TestTheGuideMatchesConfig` (`guide_test.go:152`) needs the exact lines `### The migrator` and `### The instance`, and three-column rows with a backticked upper-case name. Its four rules: every name given is one `config` reads for that service, `PORT` alone excepted (`:102-113`); every required name is given; no `PG` variable; and no credential in any instance value, nor in any migrator value but `DATABASE_URL`, which must itself read as a credentialed reference (`:137-148`, `:160`). It reads no other heading, no "Source" row, no "prompted" and no prose. No other test, script or workflow reads the root README or the guide. → decisions 4, 6.
7. **The guide is written for a template throughout**, not only where the changeset points (cs:415). Besides the marketplace address (guide:9), eject (guide:95-97, and again at guide:126), the author's table (guide:109-120) and template updates (guide:124-126), it has: the intro (guide:3); the heading "The template" (guide:7); the maintainer's note (guide:11); "The template has three services" (guide:13); the heading "Your first steps after the deploy" (guide:93); "added in the template composer" (guide:17); two "Source" rows naming the supplier's repository (guide:35, :55); the column "Description shown to the deployer" (guide:43, :63); a secret made by a template function (guide:46); six values that read "prompted" (guide:69-74); "On a template deploy, a service that references another waits for it" (guide:80); "the template sets" (guide:87, :107); and the whole of "As seen on a test deploy" (guide:128-144). readme:18, readme:46 and readme:176 repeat parts of it. → decision 4.
8. **Railway, read 24 December 2026.** → decisions 4, 5.
   - **Template functions are template-only as documented.** `secret()` is described as generating a value when a template is deployed (RW templates/create; RW variables/reference), and once more as a `generator` in the configuration file Railway's command line applies (RW infrastructure-as-code/reference). No page says a function typed into an ordinary service's variable in the dashboard is evaluated, and none says it is not.
   - **References work on any service:** `${{service.VARIABLE}}` (RW variables).
   - **Ordering.** On a push each service deploys on its own, with no ordering. Reference-variable ordering applies to four batch deploys: a template deploy, applying staged changes, duplicating an environment and a pull-request environment (RW deployments/deployment-actions). Networking changes are not staged and apply at once (RW deployments/staged-changes).
   - **A hand-built project.** A service is created from a GitHub repository, a local directory or a Docker image (RW services), and a database from Railway's own (RW databases). Its settings hold the branch (RW deployments/github-autodeploys), the root directory (RW deployments/monorepo), the start command, the health check (RW deployments/healthchecks) and the restart policy (RW deployments/restart-policy). A public domain is generated only on request (RW networking/domains/working-with-domains). A volume is attached with a mount path (RW volumes).
   - **A private repository** needs Railway's GitHub app with that repository in its scope (RW templates/create, on private repositories; RW services), and autodeploy needs a project member whose connected GitHub account has contributor access (RW deployments/github-autodeploys).
   - **Plans.** The free plan allows one volume a project, and its services sleep; this project needs two volumes. The trial allows three, the Hobby plan ten (RW pricing/free-plan; RW volumes/reference).
   - **A push by a member of the repository who has no linked Railway account is not deployed by default:** Railway holds it until a user approves it (RW services, "Approving a deployment"). No limit to a plan or to public repositories is stated.
   - **Repository configuration files are still on their way out.** Railway's pages say new services cannot opt into them, and that existing files stop being read on 1 January 2027 (RW config-as-code; RW infrastructure-as-code). Story 2.9 read 1 December 2026 on the same page (2-9 fact 2). Nothing changes here: the guide stays the record.
   - **Unpublishing** is the author's own act, on the workspace's Templates page. It removes the template from the marketplace and leaves a draft in the workspace (RW cli/templates), and a draft has an address "to share with others" (RW templates/create). So the address probably keeps working; no sentence says so of a template that was once published. Deleting it is the sure way.
   - **Nothing in Railway's documentation gives a repository's owner any report of deploys made from it by other accounts.** A template's author is shown totals (RW templates/metrics); with no published template there is no author.
9. **GitHub's template repositories, read 24 December 2026.** → Ruling 1; decision 7.
   - Marking a repository a template needs admin rights. No page limits it to public repositories or to a plan.
   - **Who may generate.** The web page says anyone with read access. The REST page says that for a template that is not public the user "must own or be a member of an organization that owns the repository". An outside collaborator is not a member. Not settled by reading.
   - The new repository "starts with a single commit", takes the default branch only unless "Include all branches" is chosen, and its visibility is chosen at creation. The REST default is public.
   - **Creating a repository from a template fires a `push` run** (GH events that trigger workflows). What `before` it carries is not documented.
   - Histories are unrelated, so no pull request can be opened between the template and a copy, and no built-in route carries a later template commit to a copy.
   - What is not copied (settings, rulesets, secrets, the template flag itself) is not listed anywhere.
10. **The supplier's accounts.** The organisation has two members, the owner's account and the machine account, and no outside collaborator; the machine account holds Write on the template. GitHub's terms allow one free account per person or entity and one machine account besides. Railway allows one account per person (RW access/accounts). → Ruling 1.
11. **Rulesets on a private repository need a paid plan**, Pro for a personal account or Team for an organisation; the same for protected branches (GH about rulesets; GH about protected branches). Seen on this repository on 24 December 2026: the rulesets, rules and protection requests each answer 403 "Upgrade to GitHub Pro or make this repository public to enable this feature", and the branch reads `"protected": false`. Secret scanning and push protection on a private repository need a paid add-on on Team. → Rulings 2, 3.
12. **Wait for CI, read 24 December 2026** (RW deployments/github-autodeploys). → Ruling 2; decision 4.
    - A deployment waits until every GitHub Actions check suite on its commit has finished; checks from other GitHub apps are ignored. A failed run skips the deployment; "A workflow that is **skipped** or reports **neutral** never blocks"; a cancelled run blocks only if no other run on the commit succeeded; after two hours unfinished, the deployment is skipped.
    - The switch appears in a service's settings once the repository has a workflow that runs on `push`; the feature also needs the GitHub app's updated permissions accepted.
    - A commit for which no run ever starts is not covered by any sentence.
    - With an operator deploying from their own repository there is no state in which a service cannot autodeploy, so the skip-directive gap that Story 2.9's decision 12 placed "only after eject" (2-9:271) is open from the first deploy.
13. **Actions on a private repository is charged.** Linux two-core $0.006 a minute, macOS $0.062, each job rounded up to a minute; the free plans include $12 a month, and use stops at the allowance with no payment method on file (GH Actions billing; GH runner pricing). This workflow's last run on `main`, 7 October 2026, took about 20 Linux minutes over thirteen jobs and 5 macOS minutes once each job is rounded up: about $0.12 and $0.31. The last runs of any kind were on 10 October 2026, so a charged run has probably not yet been seen; the organisation's billing page would say. → Ruling 4.
14. **No licence or notice file exists.** `git ls-files` holds no root `LICENSE`, `NOTICE` or `COPYING`; the README does not mention a licence. `.dockerignore` admits only `server/` and `pack/`, so a root notice enters neither the build context nor the image. The boundary gate reads every tracked file and path once staged, and denyscan's secret scan reads every tracked file. → decision 3.
15. **The gate keeps no list of accepted authors.** Its history scan reads each commit object whole and refuses any seed in it (`server/cmd/boundary/history.go:115-125`); the owner's name forms are seeds (Story 1.8, Ruling 2). So "the only author the gate accepts" (cs:25) means: of the supplier's two identities, only the machine account's passes. An operator's own identity passes unless it happens to match a seed. The second notice proposed on 10 October (Ruling 5) passed the tip scan and failed the history scan with three seed hits on the commit object, its author's lines, as that pull request's run shows. → decision 3; AC 5.
16. **A generated copy's first run meets nothing the workflow cannot handle, as far as the tree shows.** The workflow names no repository, no secret and no variable (`TestTheWorkflowNamesNoSecret`, `server/cmd/requiredchecks/workflow_test.go:536-545`). On a first push to the default branch the history steps get GitHub's all-zero `before`, drop the exclusion and read every commit reachable from the tip, which is the one commit (`server/cmd/boundary/history.go:62-69`). The build gate posts `conformance` on that commit with the run's own token. Two things the tree cannot show: whether Actions is on for the copy's first push (a new organisation's repositories once started with it off although the API said otherwise), and the identity GitHub writes into the copy's one commit, which the gate will read. → decision 7.
17. **The copy carries the whole tree** (Story 2.10, decision 6; dw:315): `docs/`, `docs/decisions/`, `_bmad/`, `_bmad-output/` and the clients. → Ruling 6.

## Story

As an operator the supplier has accepted,
I want to generate my own private repository from the template and deploy it by following the setup guide,
So that my mentor is built from a repository only I control, and nothing depends on a public listing.

## Acceptance Criteria

As Edit 4f gives them (cs:355-366; the story statement is cs:349-351). The numbering is this file's own.

**Given** the private template repository, green on its main branch
**When** CHANGESET-private-template-2026-12-24's approved edits are applied

1. **AC 1.** The business model, the PRD, the spine and the epics read as the changeset's "new text", each check printing it (FR-91).
2. **AC 2.** The repository is marked a GitHub template and stays private, and the Railway template is unpublished, each done by the owner or on the owner's recorded word.
3. **AC 3.** The README carries no deploy button and no marketplace address, and the setup guide walks, in order: generating a private repository from the template; creating Postgres 18, the one-shot migrator and the instance in the operator's own Railway project from that repository, with every service setting and variable; wait-for-CI; and the branch protection that keeps a commit CI never ran from deploying (FR-5; AD-13, AD-20, AD-24).
4. **AC 4.** The setup guide no longer describes eject or what Railway reports to a template author, and says that the supplier receives nothing from Railway about an operator (FR-5).
5. **AC 5.** A repository generated from the template by an account with read access only holds one commit and none of the supplier's history, and its CI runs to a meaningful result with no secrets configured (FR-5, FR-90).
6. **AC 6.** A deploy of that generated repository, made by that account following the setup guide and nothing else, reaches the console's sign-in on the service's generated domain; every step it needed is in the guide (FR-5, SM-1). This replaces the second person's deploy and eject that Story 2.10 left owed.
7. **AC 7.** A later push to the template repository reaches that deploy only through the operator's own action (FR-5).
8. **AC 8.** The repository carries an all-rights-reserved notice that names the supplier and no person, its wording marked for counsel (G-1), and the boundary gate passes with it and still refuses a planted seed (FR-81).
9. **AC 9.** Every test that pinned the button, the marketplace address or the guide's eject step now pins the new text, and each is shown to fail when that text is removed.
10. **AC 10.** The deploy smoke test, the egress check and the plain-Docker start are unchanged and green (FR-6; NFR-4).

**How each is read here.**
- **AC 1.** "Each check printing it" is the changeset's table, corrected and widened (decision 1). The numbers printed before application are the proof that each scan fires; they are in task A1.
- **AC 2.** Both are settings no file in the tree holds. The record is the owner's word with its date, and what the API and Railway's page show afterwards (`is_template` true and `private` true; the template absent from the marketplace).
- **AC 3.** "In order" is the order of the guide's top-level sections, which a test holds (decision 6). "No marketplace address" covers the button's image as well as its target, in the README and the guide. What the ruleset step asks of an operator depends on Ruling 2.
- **AC 4.** "Says that the supplier receives nothing from Railway" is one sentence a test finds, word for word: "The supplier receives nothing from Railway about you, your project or your deploys." It rests on fact 8's last line, and the guide says beside it that this is Railway's documented behaviour.
- **AC 5.** "An account with read access only" is Ruling 1's. "One commit and none of the supplier's history" is shown by the copy's commit count and by its one commit having no parent and none of the template's commit identifiers. "A meaningful result" is Story 1.6's phrase for FR-90 (epics:519): the run starts, every job reaches a verdict, and the build gate reports. The identity in the copy's commit is read by the gate, and the record says what it was (fact 16).
- **AC 6.** "Nothing else": whoever drives the deploy keeps a list of every action taken, and each is matched to a sentence of the guide. An action with no sentence is a fault in the guide, fixed before the story closes, and the walk is repeated from that step. Signing in needs the code the operator's relay mails, which stays the operator's act, as at Story 2.9.
- **AC 7.** After the test deploy exists, the second pull request merges into the template's `main` (decision 2). The copy's commit list and the Railway project's deployment list are read before and after, and show nothing new. The operator's own action is then shown once: the guide as that merge left it is brought into the copy by hand and pushed, and a deployment follows once Railway's approval is given.
- **AC 8.** "Names the supplier" is the organisation's name, as the notice's first line writes it (Ruling 5). "Still refuses a planted seed" is the gate's own six-way self-test, which runs on every scan, and one plant from the archive's plants file staged in a scratch clone and never pushed.
- **AC 9.** Three tests are meant: the links test, the guide's table test and a new test of the guide's walk (decision 6). Each gets rows in the mutation table.
- **AC 10.** "Unchanged" is literal: no line of `run.go`'s behaviour, `main.go`, `pins.go`, `verdict.go`, `probe.go`, `watch.go`, `counters.go`, the Dockerfile's instructions or the `deploy` job changes. Comments may (decision 8).

## The design, as this story leaves it

```
LICENSE                                   new: the notice (decision 3)
README.md                                 Deploy rewritten; a Licence section; :176 reworded, :46 if it no longer reads true
docs/setup-guide.md                       rewritten for a hand-built project (decision 4)
docs/AI-MENTOR-BUSINESS-MODEL-V2.md       Edit 1, as approved
docs/decisions/CHANGESET-private-template-2026-12-24.md   status line: APPLIED, per edit
_bmad-output/planning-artifacts/epics.md                  Edit 4, as approved
_bmad-output/planning-artifacts/architecture/.../ARCHITECTURE-SPINE.md   Edit 3, as approved
server/cmd/deploysmoke/links_test.go      no button, no template link (decision 6)
server/cmd/deploysmoke/guide_test.go      the walk's order and the two sentences (decision 6)
Dockerfile, server/cmd/deploysmoke/run.go, server/cmd/boundary/history.go   comments only (decision 8)
docs/decisions/CHANGESET-epics-residue-2026-12-24.md      new, if Ruling 7 is option A
_bmad-output/implementation-artifacts/deferred-work.md, sprint-status.yaml, this file   the record
$ARCH/.../prd.md and two memlogs          Edit 2 and the memlog lines, in the archive
```

### Decisions

1. **The changeset is applied as written, by text match, and checked by a corrected table.**
   - Each sub-edit finds its quoted current text or anchor by exact match, required to occur exactly as often as fact 1 found it. Line numbers are not used: they move.
   - Most sub-edits replace. Edit 1a appends after its anchor sentence and Edit 2a inserts before its anchor. The block insertions (4a, 4e, 4f, 4h) go after their anchor line's text, with one blank line before each inserted block, and 4e's two notes directly after their anchor lines.
   - Edit 2a is applied in the form prd:6 already has: the new entry first inside the one bracket, the earlier ones after "; earlier". The record says this departs from 2a's words and why (fact 4).
   - The checks are the changeset's ten with a plain `|`, run from the repository root with full paths, plus one per sub-edit the table misses (task A1 lists them). Each is run before and after, and the gate is the printed count, with exit 2 a failure.
   - The two memlog lines go to the archive, beside the PRD's edit.
   - The changeset file's status line is then changed to say which edits are applied, by which commit; its body is not touched.
   - **Cost:** the archive gets a commit that this repository's CI never sees. The record carries its identifier.
2. **Three pull requests.**
   - **The first** carries Groups A to D: the changeset applied, the notice, the README, the guide and the tests. It must merge before the template is marked and a copy generated, since the copy must hold the new guide.
   - **The second** carries what Groups E and F found: the guide's fixes and its last section, and the residue changeset applied if it is approved. Its merge is AC 7's "later push".
   - **The third** carries the record alone (Group G), AC 7's evidence in it.
   - **Cost:** between the first and the second the guide is merged but unproven. Its last section says so until the second lands.
3. **The notice is a root file named `LICENSE`, with the wording Ruling 5 gives.**
   - GitHub and most tools look for that name. `NOTICE` would suggest an Apache-style attribution file.
   - It is staged, and both gates are run on the index, before it is committed. The commit is the machine account's (fact 15).
   - The README's "Licence" section points to it and to `THIRD-PARTY-NOTICES.md`, and carries the sentence that the wording awaits counsel. The marker is in the README and not inside the notice, so the notice reads as a notice.
   - No seed is removed and no allow-list row is added: the text names the supplier and no person, the branch of Story 1.8's Ruling 2 that needs neither.
   - **Cost:** a `LICENSE` file that grants no licence may be misread by tools that classify repositories. The first line says what it is.
4. **The guide is rewritten whole, in the order AC 3 gives.** Its sections:
   1. **What you need.** A GitHub account on the plan Ruling 2 settles; a Railway account on a plan that allows two volumes (fact 8); the model vendor's key; a mail relay; what a CI run costs (Ruling 4).
   2. **Your own private repository.** "Use this template", the owner chosen, Private chosen, "Include all branches" left off. The first CI run is read and must be green before anything is deployed.
   3. **The Railway project.** Railway's GitHub app given access to that one repository, and a project member whose connected GitHub account has contributor access to it (fact 8). Then the three services, under the headings `### Postgres`, `### The migrator` and `### The instance`, the last two of which fact 6 requires to stay as they are. Each has its settings table and, for the two built services, its three-column variable table. The third column becomes "What it is".
      - The "Source" rows read "your repository, on its default branch".
      - Postgres is Railway's own database service with its image set to the guide's pinned one, as at Story 2.9. Railway says that changing its database service's image "makes the database yours to manage", and that point-in-time recovery does not support a minor-version pin (RW databases/postgresql; RW volumes/point-in-time-recovery); the guide says both.
      - The six values that read "prompted" become "yours: ..." with what to enter.
      - The order within the section is stated, because a hand-built service deploys as soon as it is created: create each built service empty, set its variables and settings, generate the instance's public domain on port 8080, and only then connect the repository and apply. `INSTANCE_CONSOLE_ORIGIN` reads the generated domain, which exists only once it is asked for (fact 8), and `config` refuses an origin with no host. Group F records whether Railway allows that order, and the guide gives the order that worked.
   4. **Wait for CI**, on both built services.
   5. **Protect your default branch**, as Ruling 2 settles.
   6. **What a deploy does**, **Rotating the secret** and the three notes (listen address, volume, console's origin), kept and reworded where they say "the template sets".
   7. **What the supplier receives.** Nothing from Railway about an operator (fact 8), and nothing from the instance (guide:122, kept).
   8. **Updates.** Nothing reaches the copy unless the operator brings it in: the copy shares no history with the template (fact 9). How the supplier offers updates is milestone two (Edit 4h) and the guide says only that.
   9. **As seen on a test deploy**, rewritten at Group F from what this story's deploy showed. Story 2.9's observations that still hold for a hand-built project are kept and marked with their date.
   - Dropped: the maintainer's note (guide:11), which protected a template's link; "Building the template" (guide:140-144).
   - **Cost:** the guide grows, and its Railway steps name screens that Railway can rename. Each step says what the setting is as well as where it was on the day.
5. **The instance secret is made by the operator, once, on the migrator; the instance keeps its reference.**
   - The migrator's `INSTANCE_SECRET` value becomes "yours: the output of `openssl rand -hex 32`", the same shape as Story 2.9's 32 random bytes in hex, and the form the README already gives (readme:26).
   - The instance's stays `${{migrate.INSTANCE_SECRET}}`. A reference works on any service (fact 8), the table test accepts it today, and the rotation's text stands unchanged.
   - Applying the first staged changes is a batch deploy, so the reference may order the migrator first as the template deploy did. If it does not, readiness covers it as on every later push (2-9 decision 5). The record says which was seen.
   - **Rejected: a template function typed into the value.** Not documented to work in a service's variable outside a template (fact 8). The command-line configuration file's generator would work, and is rejected with the file itself (2-9 decision 2). If Group F finds it does, the guide may offer it as a second way, and says it was seen once.
   - **Cost:** as Story 2.9's decision 4: until the first rotation, changing the migrator's secret changes the instance's.
6. **The tests.**
   - **`TestTheRailwayLinksCarryNoQuery` is turned round.** It still requires at least one Railway link across the README and the guide, and none with a query. It now refuses, in either file:
     - a deploy button: any match of `(?i)railway\.(?:com|app)/button\.svg`;
     - a template address: any match of `(?i)railway\.(?:com|app)/(?:deploy|new/template|template)(?:[^A-Za-z0-9_-]|$)`, on any subdomain. It leaves `/deployments` and `/templates` alone; a documentation link whose path opens with `/deploy/` would be refused, and the guide has none.
     - Every planted control in the file today becomes a control that must be refused: the prose line (`links_test.go:91`), the seven former button targets, wrapped as buttons as `:103` wraps them (`:94-111`; a bare link to Railway's front page stays allowed), and the two formerly accepted ones (`:112-116`). The four planted links with queries stay as they are. The header comment's sentence on the template-author share (`:11-13`) goes.
   - **A new test, `TestTheGuideWalksTheOperatorsOwnCopy`,** in `guide_test.go`. It requires:
     - these five lines, each exactly once, in this order: `## Your own private repository`, `## The Railway project`, `## Wait for CI`, `## Protect your default branch`, `## What the supplier receives`;
     - AC 4's sentence, word for word;
     - no match in the guide of `(?i)\beject`, `(?i)marketplace` or `(?i)template('s)?[ -]author`.
     - Its plants start from a fixed clean text asserted clean, as Story 2.9's nineteenth lie taught (2-9:651).
   - **`TestTheGuideMatchesConfig` gains one rule:** no value is `prompted`, and none holds `secret(`. Its fixed clean tables lose both, so they stay a picture of the guide, and two plants are added.
   - **Cost:** the walk test pins headings, so rewording a heading is a test change. That is the point of AC 9.
7. **The copy and the deploy are made once, by Ruling 1's account, and recorded as evidence a reader can check.**
   - The copy is private, generated from `main` after the first pull request merges, without "Include all branches".
   - Under Ruling 1's option A the command line is tried first. If it makes the copy, that is the copy, and the web page is then tried once more under a second name, only to learn whether it works; that spare is deleted the same day on the owner's word. If the command line is refused, the web page makes the copy.
   - Recorded for AC 5: its commit count and the commit's parents, author and committer; the run its creation started (or that none started, and what was done); every job's conclusion; that its settings hold no secret and no variable.
   - Recorded for AC 6: the list of actions against the guide's sentences; the generated domain; `/readyz`; the console's sign-in page; the migrator's last log line and state; that Postgres has no domain and no TCP proxy.
   - The copy and its Railway project are kept until the third pull request has merged, then deleted by the owner, or kept as the supplier's standing test on the owner's word.
   - **Cost:** as Ruling 1 states for the option chosen.
8. **Comments that speak of a template are reworded; behaviour is not touched.** `Dockerfile:6`, `server/cmd/deploysmoke/run.go:207` and `:435`, and `server/cmd/boundary/history.go:6-7` ("once the template is public"). The sixteen bindings keep "an operator's fork" under Edit 4a's reading (cs:418). By this story's own choice, on the same reading, so do the workflow's comments and `docs/PLANNING-RECORD.md` (its lines 3 and 35), which the changeset does not name.
   - **Cost:** none found.
9. **GitHub's secret scanning is not bought back.** It lapsed with the repository's visibility (fact 11). denyscan reads every tracked file and every pushed commit in CI, and stays the gate.
   - **Cost:** a secret is caught at CI, after the push, not refused at the push.

### The tests

| Test | File | What it holds after this story |
|---|---|---|
| `TestTheRailwayLinksCarryNoQuery` | `server/cmd/deploysmoke/links_test.go` | at least one Railway link, none with a query, no button, no template address |
| `TestTheGuideWalksTheOperatorsOwnCopy` | `server/cmd/deploysmoke/guide_test.go` | the five headings in order, AC 4's sentence, none of the three refused phrases |
| `TestTheGuideMatchesConfig` | `server/cmd/deploysmoke/guide_test.go` | its four rules, and a fifth: no `prompted`, no `secret(` |
| every other test | | unchanged |

All three run in the existing `test` job. No job, no row of `ci/required-checks.tsv` and no `needs:` entry is added.

## Settled by the record

Not put to the owner again.

- The nine rulings of 24 December 2026, and the changeset approved as written (cs:5, cs:15-25).
- The migrator is a service of its own, never a pre-deploy command (AD-20; 2-9 AC 1's reading; dw:206).
- The console is on the generated domain at first (2-9 decision 3).
- Readiness, not Railway, orders the migrator and the instance (2-9 decision 5).
- The guide is the record of the Railway project; no Railway file is in the tree (2-9 decision 2; fact 8).
- The ruleset's four terms: a pull request, the `build gate` check, branches up to date, no bypass actor; no merge queue (2-9 decision 12).
- A notice that names the supplier needs no seed removed (Story 1.8, Ruling 2).
- Stories 2.9 and 2.10 are not rewritten (cs:330; cs:423).

## Earlier instructions this story does not follow

- **Story 2.10's decision 12 and tasks I2 and I4** (the second person's deploy from the marketplace, and the eject walk). Replaced by AC 6 (Edit 4f; cs:362).
- **dw:209's "generated once by the template".** The operator generates it (decision 5).
- **dw:379** (moving the Railway template to the entity's workspace, and its community thread). The template is unpublished.
- **dw:383's "The walk starts from the README's button and from eject as I4 saw it".** Story 11.3's walk starts from the guide as this story leaves it (Edit 4g).
- **dw:385's "the public repository's clone".** The repository is private; the rest of that line stands.
- **The changeset's own words in four places** (decision 1): its `\|`, its "from the archive's root", its gating "on the command's exit status" where a printed count is what tells the two states apart, and Edit 2a's bracket.

## Tasks / Subtasks

### Preconditions

- [x] **P1.** The owner has read this file and ruled on Rulings 1 to 7. Status is `ready-for-dev`. (24 December 2026.)
- [ ] **P2.** `git status -sb` is clean on a branch `story/2-11-develop` cut from `main` after this file's pull request merged; `git config --get scaffold.archive` prints the archive's path; `git config user.name` prints the machine account's name.
- [ ] **P3.** The gates are green on that tip, locally: the boundary gate and denyscan built to `$SCRATCH` and run on the tree, each read by its exit status.
- [ ] **P4.** A Docker engine runs, for AC 10.
- [ ] **P5.** Whatever Rulings 3 and 4 need from GitHub is in place, or the record says it is not and what that leaves unshown.

### Working rules

- Paths in anything committed are `$WT`, `$SCRATCH` and `$ARCH`.
- One commit per group, staged by name, with `git branch --show-current` in the same command. Never `git add -A`.
- Every `go build` gets `-o "$SCRATCH/..."`.
- Scans end with `; echo "exit $?"`, use `/usr/bin/grep` or `git grep -P`, take file lists as arrays, and are made to find a plant first. The session's own `grep` is a wrapper and is not used in a recorded check.
- No file, commit message or pull-request body names another business, the owner, the owner's handle or the archive's address, and none carries a skip directive: a squash commit's message is the pull request's title and its commits' messages (2-10:523).
- The forms scan from the archive is run over every changed file, the commit messages and the pull-request body before each push, after it has been shown to fire on a planted line.
- Nothing planted is ever pushed. No key-shaped text is written whole.
- Pushes and pull requests are the machine account's; merges are the owner's.
- A write to a governing document under an approved changeset may be refused by the session's automatic check until the owner allows it in chat. Ask once, naming the changeset.

### Group A: the changeset applied (AC 1)

- [ ] **A1.** Run every check before applying, from `$WT`, with `/usr/bin/grep -c`, and record each count. `$PRD` is `$ARCH/_bmad-output/planning-artifacts/prds/prd-mentor-scaffold-2026-09-26/prd.md` (the archive holds other files of that name; `docs/PLANNING-RECORD.md:15` gives this one), and `$SPINE` is the spine's full path. The changeset's ten, corrected, with today's count and the count expected after:

  | # | Edit | File | Today | After |
  |---|---|---|---|---|
  | 1 | 1 | business model | 0 | 1 |
  | 2 | 1 | business model | 4 | 0 |
  | 3 | 2 | `$PRD` | 0 | 1 |
  | 4 | 2 | `$PRD` | 7 | 0 |
  | 5 | 3 | `$SPINE` | 1 | 0 |
  | 6 | 3 | `$SPINE` | 0 | 1 |
  | 7 | 4 | epics | 0 | 10 |
  | 8 | 4 | epics | 10 | 0 |
  | 9 | 4 | epics | 0 | 1 |
  | 10 | 4 | epics | 0 | 2 |

  Their patterns, in a block so that no table cell holds a pipe:

  ```text
  1   "No deploy button and no marketplace listing exists"
  2   -E "runner-first build order|made by eject|Build order fixed as runner-first"
  3   "FR-5: Deploy to Railway from the operator's own copy"
  4   -i -E "deploy button|template button| eject|deploy-button|The Railway button|revenue share is the only"
  5   "the button deploys"
  6   "are milestone two (owner, 24 December 2026)"
  7   "A blank instance from the operator's own copy, supplier switched off"
  8   "from one button"
  9   "^### Story 2.11: "
  10  "Superseded in part, 24 December 2026"
  ```

  And one for each sub-edit the table misses, each given as today's count then the count after:
  - PRD: `-i button` (13, 1: prd:131's launcher stays); `The Railway template's variable list` (1, 0), for 2m; the old sentence of 2i, taken from the changeset's quote (1, 0); `CHANGESET-private-template-2026-12-24 applied` (0, 1), for 2a.
  - Spine: `Railway template` (1, 0), for 3b.
  - Epics: `A Railway template button deploys` (1, 0); `The owner presses the deploy button` (2, 0); `the Railway button and variables` (1, 0); `## Owner rulings of 24 December 2026` (0, 1); `**Milestone two, named and not planned here` (0, 1).
  - Business model: for 1a, 1e and 1f, a phrase of each one's new text taken from the changeset (0, 1), and `Scaffold and runner do not exist.` (1, 0) for 1f.
  - Each memlog: `CHANGESET-private-template-2026-12-24` on a line that opens `- (change)` (0, 1).

  Search the starred milestone string with `-F`. Run mutation row 18 here, in `$SCRATCH`, and record both runs. Confirm each "today" count before trusting its "after". The counts above were run on 24 December 2026, except those marked as taken from the changeset's text, which the developer runs first.
- [ ] **A2.** Apply Edit 1 to the business model, Edit 3 to the spine and Edit 4 to the epics, by text match (decision 1). Commit.
- [ ] **A3.** Apply Edit 2 to `$PRD`, and the PRD's and the spine's memlog lines, in the archive. Commit there on its `main`, staged by name, under the identity the archive's earlier commits carry (its log shows it; the archive is the owner's private repository and no gate of this one reads it). Do not push it: pushing the archive is the owner's. Record the commit's identifier.
- [ ] **A4.** Run every check again. Record each count beside its expectation. Change the changeset's status line to say what was applied, by which commits.
- [ ] **A5.** If Ruling 7 is option A: write `docs/decisions/CHANGESET-epics-residue-2026-12-24.md` with the two edits (the NFR-4 copy at epics:166 to the PRD's new sentence; "from the button" at epics:2110; both matched by text as decision 1 does, since Edit 4 moves the line numbers) and their checks, PROPOSED, in the first pull request. Apply it in the second pull request, and only if the owner has approved it by then; otherwise it stays PROPOSED and is listed as owed.

### Group B: the notice (AC 8)

- [ ] **B1.** Write the root `LICENSE` with the wording the owner chose at Ruling 5, whose text is in that ruling. Stage it. Run the boundary gate and denyscan on the index; both exit 0.
- [ ] **B2.** In a scratch clone under `$SCRATCH`, stage one line from the archive's plants file (not line 3, 8, 9 or 13, which plant excluded forms and exit 0; 1-8:660) into a copy of the notice and run the gate: exit 1, with the gate's own self-test line printed in both runs. Delete the clone. Record both outputs.
- [ ] **B3.** Add the README's "Licence" section (decision 3). Commit B1 and B3 together.

### Group C: the README and the guide (AC 3, AC 4)

- [ ] **C1.** Rewrite the README's "Deploy" section: no button, no address; three sentences on what the guide walks; the plain-Docker sentence kept. Reword readme:46 ("on a fresh Railway deploy") only if it no longer reads true, and readme:176 ("the template sets") to decision 5.
- [ ] **C2.** Rewrite `docs/setup-guide.md` as decision 4 lays out. Every Railway and GitHub statement cites its page and the date read. Write the migrator's database reference as `${{Postgres.DATABASE_URL}}` followed by the query, with no `@` anywhere (2-9:541).
- [ ] **C3.** Reword the four comments of decision 8.
- [ ] **C4.** `git grep -n -i -P` over the README, the guide and `server/` for decision 6's five patterns, after a plant shows each fires. What remains is only in `links_test.go` and `guide_test.go`: their patterns, messages and planted controls.

### Group D: the tests (AC 9, AC 10)

- [ ] **D1.** Turn `TestTheRailwayLinksCarryNoQuery` round, add `TestTheGuideWalksTheOperatorsOwnCopy`, and add the fifth rule to `TestTheGuideMatchesConfig` with its fixed tables updated (decision 6).
- [ ] **D2.** Run the mutation table's rows 1 to 16. Record (a) and (b) for each.
- [ ] **D3.** From `server/`: `go vet ./...`, `gofmt -l .`, `go test -race ./...` with the database tests not skipped (the project's local database note says how), `go run ./cmd/deploysmoke run ..`, the seam check, both gates and both history scans (`-history HEAD -exclude origin/main`). Record the deploy check's verdict line.
- [ ] **D4.** Open the first pull request as the machine account. Confirm a run started; read every job. The owner merges.

### Group E: the template flag and the copy (AC 2, AC 5)

- [ ] **E1.** *Owner:* mark the repository a template; unpublish the Railway template, note its deployment count, and delete it or say it stays. Record each with its date, and what `gh api` and the marketplace page then show.
- [ ] **E2.** *Owner:* put Ruling 1's account in place.
- [ ] **E3.** Generate the private copy from `main`, by Ruling 1's route (decision 7). Record what each route did (fact 9), and read the copy's visibility back.
- [ ] **E4.** Record AC 5's evidence (decision 7). If no run started, record that, start one with an empty commit pushed by the copy's owner, and write what an operator must do into the guide's second section.
- [ ] **E5.** *Owner:* restore the machine account's membership and Write. Confirm with `gh api` before any further push to the template.

### Group F: the deploy (AC 6, AC 7)

- [ ] **F1.** Make the deploy from the copy, following the guide as the development branch holds it and keeping the list of actions (AC 6's reading). Under Ruling 1's option A the owner gives each step that is theirs, and the agent drives the browser on the owner's word. Record whether the Postgres image can be set before the database's first start; if it cannot, the pin is refreshed to the image Railway starts with, and the guide says so. Record also: whether Railway allows decision 4's order; whether the instance's reference made the migrator deploy first (decision 5); and, if tried, whether a template function typed into a variable was evaluated.
- [ ] **F2.** Record what the deploy showed (decision 7), and each thing the guide left out. Fix the guide on the branch, and repeat the walk from the first fixed step.
- [ ] **F3.** Switch on Wait for CI on both services, and add the ruleset if the copy's plan allows it. Record what each screen showed; if the plan does not allow the ruleset, record that the ruleset step was not shown, and on which account it could be.
- [ ] **F4.** Rewrite the guide's "As seen on a test deploy" from F1 to F3. Read the copy's commits and the project's deployments, and record both lists.
- [ ] **F5.** Open the second pull request as the machine account, with the guide's fixes and, if approved, the residue changeset applied. Confirm its run started. The owner merges.
- [ ] **F6.** Read the copy's commits and the project's deployments again: nothing new. Then bring the merged guide into the copy by hand, push it as the copy's owner, and record Railway's hold, the approval and the deployment that follows (AC 7).

### Group G: the record

- [ ] **G1.** `deferred-work.md`: close dw:354's two open limbs and dw:382 as replaced; mark dw:107 and dw:378 closed in part (a notice exists, the licence is still G-1's); reword dw:209, dw:356, dw:357, dw:383 and dw:385; mark dw:379 and dw:380 overtaken; add to dw:381, the deploy-wizard candidate, that it would now build the services and not deploy a template; add this story's "Owed" section.
- [ ] **G2.** `sprint-status.yaml`: this story's row, and the Epic 2 comment's title (line 72), which still reads "from one button".
- [ ] **G3.** This file's Dev Agent Record, File List and Change Log, with AC 7's evidence. Open the third pull request as the machine account; confirm its run started.

## Guards made to fail on purpose — the mutation table

Each row is run twice: (a) with the mutation, the named test or check must fail and name the fault; (b) restored, it must pass. A row whose (a) passes is a finding, not a result.

| # | Mutation | Must fail |
|---|---|---|
| 1 | Put the old button line back into the README | links test: a button is present |
| 2 | Put the button's image alone into the guide | links test: a button is present |
| 3 | Put the marketplace address in the guide's prose | links test: a template address |
| 4 | Put a `/new/template/` address in the README | links test: a template address |
| 5 | Remove every Railway link from the README and the guide | links test: nothing was read |
| 6 | Add a query string to the guide's documentation link | links test: a query string |
| 7 | Swap the guide's "Wait for CI" and "Protect your default branch" sections | walk test: order |
| 8 | Delete the heading `## Your own private repository` | walk test: heading missing |
| 9 | Delete AC 4's sentence from the guide | walk test: sentence missing |
| 10 | Add "Eject both services" as a line of the guide | walk test: refused phrase |
| 11 | Add a line naming "a template author" | walk test: refused phrase |
| 12 | Add a line with the word "marketplace" and no address | walk test: refused phrase |
| 13 | Put a `railway.app/template/` address in the guide | links test: a template address |
| 14 | Rename `### The migrator` | table test: no such section |
| 15 | Set one instance value back to `prompted` | table test: rule 5 |
| 16 | Set the migrator's secret back to the template function | table test: rule 5 |
| 17 | Stage a planted seed in the notice (task B2) | boundary gate: exit 1 |
| 18 | Run one corrected check against a missing path | the check: exit 2, read as a failure |

Rows 17 and 18 are run in `$SCRATCH` and never committed.

## Dev Notes

### Traps

- **The changeset's line numbers are stale after its first insertion.** Match text (fact 1).
- **The checks as printed in the changeset pass before anything is done** (fact 2). Use task A1's forms.
- **`grep -c` printing 0 exits 1.** Compare the number; treat only exit 2 as a broken check.
- **The guide's two `###` headings are read by a test** as exact whole lines, and any line in those sections that opens with a backticked cell must be a three-column variable row (fact 6). A settings row such as `` | `PORT` | ... | `` in a two-column table would stop the test.
- **The table parser ends a section at the first later line that opens with `#`** (`guide_test.go:65`). A `####` sub-heading, or a `#` comment inside a fenced block, placed above a variable table hides the table: "holds no variable table".
- **Keep `|` out of every cell of a variable table.** The row pattern refuses one only in the third column; one in the value column is read silently into the value.
- **`TestNothingReportsToTheSupplier` reads every non-test Go file under `server/`** for five phrases, "licence token" among them (`supplier_test.go:14`). A comment that quotes Edit 4h in a Go file turns it red. The notice and the guide are not Go and are not read by it.
- **The story file, the notice and the guide are tracked, so both gates read them.** Do not write the gate's pattern literals, a database URL with a user and a host, or a whole digest that is not already in the tree.
- **The machine account cannot push to the template while it is at Read** (Ruling 1, option A). Finish and merge the first pull request before E2, and prepare the second on the local branch until E5.
- **The REST endpoint that generates from a template defaults to a public repository** (fact 9). With `gh repo create --template`, pass `--private`, and read the copy's visibility back before anything else.
- **A new organisation's repositories have started with Actions off** although the API reported it on; a push made before it was switched on never got its run. If the copy is made in a new place, look before concluding that CI is broken.
- **A push to the copy by an account with no linked Railway account waits for approval** in Railway (fact 8). Under Ruling 1's option A that is every push, since the copy's owner is the machine account. Record the approval as the operator's own action. Never push to the copy as the owner's GitHub account: its identity is a seed, the copy's CI would fail, and Wait for CI would skip the deploy.
- **A hand-built service deploys when it is created.** Set variables, settings and the instance's domain before connecting the repository (decision 4), or the first deployment fails on a missing origin.
- **Railway's screens changed between October and now.** Write what the setting is, then where it was found on the day.
- **`gh pr merge` and repository settings are the owner's.** The session's automatic check refuses them; do not route round it.

### Testing standards

- Go tests sit beside what they test, read files by relative path from the package, and plant from fixed in-test text, never from the live file.
- A test added here runs in the `test` job with the race detector. No test may skip.
- The deploy check is run locally before the pull request and read in CI after it: its verdict line is the evidence for AC 10.

### References

- The changeset: `docs/decisions/CHANGESET-private-template-2026-12-24.md` (Edit 4f for the acceptance text; cs:389-419 for its checks and its list of what lies outside the governing text).
- Story 2.9: decisions 2 to 6, 12 and 13; its record of the test deploy (2-9:612-621); its working rules (2-9:385-390).
- Story 2.10: decisions 9 to 13; tasks I2 and I4 (2-10:424-426); its "Owed" list (2-10:551 onward).
- The spine: AD-13 (spine:160-169), AD-20 (spine:212), AD-21 (spine:218), AD-24 (spine:236-240).
- The epics: FR-5 (epics:45), FR-6 (epics:46), FR-81 (epics:147), FR-90 (epics:156), FR-91 (epics:159), NFR-4 (epics:166).
- `docs/PLANNING-RECORD.md` for the archive and how to cite it.

## Owed to later stories

- **Whichever story writes the supplier's licence (G-1).** The licence itself; counsel's read of the notice; whether privately supplied source keeps the legal position the business model claims (Edit 1e).
- **The first accepted operator.** A deploy by an account that has never deployed this image, with a Railway account of its own (Ruling 1, option A's cost).
- **Story 11.3.** `AGENTS.md` and the walk start from the guide as this story leaves it; "fresh fork" at epics:1953 and "a fresh test fork" at epics:1965 are read under Edit 4a.
- **Story 11.4.** The walk verifies Wait for CI and the ruleset on the operator's copy, and says what it found when the plan allows no ruleset.
- **The Epic 3 story that adds the instance's GitHub App.** Unchanged from dw:358, with one addition: the App's commits are pushed by an identity with no linked Railway account, so Railway's deployment approval applies (fact 8).
- **Milestone two.** How an update reaches a copy that shares no history with the template, which the owner's ruling 7 calls a pull request and GitHub does not offer (fact 9); the licence token and the seat report (Edit 4h).
- **The owner.** Rulings 3, 4 and 6 if deferred; the image pins' refresh (dw:365), since the guide's Postgres pin is now one minor version behind Railway's newest tag.

## Dev Agent Record

### Agent Model Used

### Debug Log References

### Completion Notes List

### File List

### Change Log

- 24 December 2026: created against 80c4328; CHANGESET-private-template-2026-12-24 carried, APPROVED and unapplied; seven rulings listed for the owner's read; status drafted.
- 24 December 2026: the owner's read on pull request 7; Rulings 1 to 7 each option A, the reading on updates confirmed, decisions 1 to 9 endorsed; status ready-for-dev.
