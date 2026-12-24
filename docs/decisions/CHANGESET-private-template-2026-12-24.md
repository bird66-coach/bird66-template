# Changeset: the template repository is private

**Date:** 24 December 2026
**Prepared by:** the agent, at the owner's request, after the owner's nine rulings of the same day
**Status:** APPLIED 24 December 2026 by Story 2.11's development, Group A, every sub-edit by exact text match: Edit 1 (1a to 1g) to the business model, in this tree; Edit 2 (2a to 2m) to the archived PRD, with the PRD's and the spine's memlog lines, in the archive's commit b81a2ef; Edit 3 (3a to 3c) to the spine, in this tree; Edit 4 (4a to 4h) to `epics.md`, in this tree. Each of the ten checks below, in the corrected form Story 2.11's task A1 gives, and each of that task's 37 further checks printed its "after". Sub-edit 2a took the form the PRD's `updated:` line already had: its entry is first inside the line's one bracket, and no bracket was added (Story 2.11, decision 1). APPROVED 24 December 2026 by the owner, all four edits, as written.
**Original status:** PROPOSED. Not applied.
**Authority:** the owner's approval. "Changes to governing documents are prepared as changesets for the owner, never edited by an agent" (FR-91). Edit 1 is to the business model, Edit 2 to the PRD (in the archive), Edit 3 to the architecture spine, Edit 4 to `epics.md`. Each edit is approved or refused on its own. Nothing here is applied until the owner approves it, and the approved edits are applied by Story 2.11's development (Edit 4f), each with its check.

This file names no other business and not the owner (D-15; CCR-59).

## Why it exists

Story 2.10 moved development to a public repository and published a Railway template from it. Since then the owner has made the repository private and ruled that it stays private. The governing documents still describe a public repository, a deploy button in the README, a marketplace listing and Railway's eject. A reader following them today reaches a button that deploys nothing for anyone but the supplier.

The owner ruled nine points on 24 December 2026, one at a time:

1. **Distribution.** Licensed private access. An accepted operator is given read access to the private template repository, deploys into their own hosting with their own keys, and remains the operator.
2. **Price of the source.** Nothing. Revenue stays on packs, updates and conformance reports.
3. **Deploy path.** The Railway template is unpublished and the README's button removed. An operator deploys their own copy. Eject is no longer a step.
4. **Boundary gate.** Unchanged. The repository gains an all-rights-reserved notice that names the supplier and no person, until the supplier's entity exists.
5. **The requirement set.** The 61 requirements stay open and public. Only the code is private.
6. **Build order.** Scaffold first, as the epics already run. The business model's "runner-first" is corrected, and the any-stack runner becomes a named later milestone.
7. **The operator's copy.** The repository is marked a GitHub template. An invited operator generates their own private repository from it, which starts with one commit and none of the supplier's history. Updates reach it as pull requests.
8. **Billing pieces.** The licence token, the seat report, pack updates by pull request and the supplier's creator accounts are a named later milestone, not this build.
9. **Commit identity.** Unchanged. The machine account stays the only author the gate accepts.

Rulings 4, 5 and 9 change no governing text. They are recorded in Edit 4a so the record shows they were put and answered.

**One thing this costs.** FR-5 promised that a deploy "reaches the console's sign-in ... with no manual step beyond the variables the template prompts for". Without a template, an operator creates the three services by following the setup guide. That is more steps, each of which the guide must name and Story 2.11 must prove. Epic 11's setup agent walks them later.

**One thing counsel has not seen.** The business model frames the scaffold as "source at zero price with revenue on the service". That framing was written for published source. Whether source supplied privately, by invitation and under a licence, keeps the same position is a question for counsel under G-1. Edit 1e records it as open and does not answer it.

## Edit 1 — the business model

**File:** `docs/AI-MENTOR-BUSINESS-MODEL-V2.md`.

**1a. Line 3, the status line.** Append one sentence after "Working name for the business is Keel.":

```text
 Amended 24 December 2026 by CHANGESET-private-template-2026-12-24: the template repository is private, and the build order is scaffold first.
```

**1b. Line 12, the second sentence of "Model".**

Current text:

```text
A template repo (mentor scaffold, connectors, crisis handling, conformance suite, prompt library, deploy config) that a Vercel or Cloudflare deploy button clones into the creator's own GitHub and builds in the creator's own hosting account, and that a Railway template builds in the creator's own Railway account, with their own model and voice keys; on Railway the creator's own GitHub copy is made by eject, the first step of the setup walk.
```

New text:

```text
A private template repo (mentor scaffold, connectors, crisis handling, conformance suite, prompt library, deploy config) that an accepted creator is invited to read. The creator generates their own private repository from it, a copy that starts with one commit and none of Keel's history, and builds that copy in their own hosting account, on Railway first, with their own model and voice keys. Access to the source costs nothing. No deploy button and no marketplace listing exists.
```

**1c. Line 15, the Railway sentence of the first research bullet.** The sentence on Vercel and Cloudflare before it, and the sentence on BYOC tools after it, stay.

Current text:

```text
Railway templates deploy into the deployer's own Railway account from the template's own repository, the deployer's copy is made by eject, and Railway pays template authors a share of deployer usage.
```

New text:

```text
Railway templates deploy into the deployer's own Railway account from the template's own repository, and Railway pays template authors a share of deployer usage; that route was closed when the repository became private (owner, 24 December 2026), and the creator deploys their own copy instead.
```

**1d. Line 69, in the funnel's second step.**

Current text:

```text
Requires the runner, consistent with runner-first build order.
```

New text:

```text
Requires the runner, which is built after the scaffold (owner, 24 December 2026).
```

**1e. Line 83, the first bullet of "Further legal hardening".**

Current text:

```text
- Frame the subscription as an information and testing **service**, not supply of a product; publish the scaffold as source at zero price with revenue on the service.
```

New text:

```text
- Frame the subscription as an information and testing **service**, not supply of a product; supply the scaffold as source at zero price, by invitation to a private repository and under a licence, with revenue on the service. Counsel has not reviewed whether source supplied privately under a licence keeps the position that published source had (G-1).
```

**1f. Line 92, the first sentence of "Not yet true".**

Current text:

```text
Scaffold and runner do not exist.
```

New text:

```text
The scaffold is part built: a blank instance deploys, and no member session runs yet. The runner does not exist. The licence token, the seat report, pack updates by pull request and creator accounts are milestone two and are not built.
```

**1g. Line 95, the second sentence of "Next step".**

Current text:

```text
Build order fixed as runner-first.
```

New text:

```text
Build order: the scaffold first, then the runner as a named later milestone (owner, 24 December 2026; this reverses runner-first).
```

**Left as it is.** Decision 9 (the requirement set published open and ungated) stands, confirmed by ruling 5. "Fork-holders" in lines 49 and 50 means those running the scaffold from their own copy, however the copy was made (Edit 4a's reading). The financial score's "if the runner is built first" is a conditional and stays true as written.

## Edit 2 — the PRD

**File, in the archive:** `_bmad-output/planning-artifacts/prds/prd-mentor-scaffold-2026-09-26/prd.md`.

**2a. Frontmatter, the `updated:` line.** Insert at the start of its value, before "2026-10-06 (":

```text
2026-12-24 (CHANGESET-private-template-2026-12-24 applied, approved by the owner; earlier 
```

and close the added bracket at the end of the line, as the earlier entries do.

**2b. Line 39.** "presses the deploy button, and gets a blank instance" becomes "deploys their own copy of the template, and gets a blank instance".

**2c. Line 60, the journey's title.**

Current text:

```text
**UJ-1. The owner presses the button and gets a blank instance.**
```

New text:

```text
**UJ-1. The owner deploys their own copy and gets a blank instance.**
```

**2d. Line 61, two replacements.**

Current text:

```text
The owner opens the repository's README and presses the Railway deploy button. Railway deploys from the template's repository and asks for the variables the setup agent's guide lists:
```

New text:

```text
The owner generates their own private repository from the template and, following the setup guide, creates the services in their own Railway project from that repository, setting the variables the guide lists:
```

Current text:

```text
The owner then ejects the services to their own GitHub, the first step of the setup walk.
```

New text:

```text
The services deploy the owner's own repository from the first deploy.
```

**2e. Line 185, the section heading.** "### 4.2 Deploy: a blank instance from a button" becomes "### 4.2 Deploy: a blank instance from the operator's own copy".

**2f. Line 187, the description's first sentence.**

Current text:

```text
A Railway deploy button builds the instance in the operator's Railway account from the template's repository; the operator's own GitHub copy is made by Railway's eject, the first step of the setup walk.
```

New text:

```text
The operator generates their own private repository from the template and builds the instance in their own Railway account from that repository, following the setup guide.
```

**2g. Lines 189 to 195, FR-5, replaced whole.**

Current text:

```text
#### FR-5: One-button deploy to Railway
An operator can deploy an instance from a Railway template button in the README, into their own Railway account, and eject it to their own GitHub account.
**Consequences (testable):**
- A fresh deploy from the button reaches the console's sign-in, on the service's generated domain, with no manual step beyond the variables the template prompts for.
- The Railway template is published under the supplier's template account. Template-author revenue share is the only supplier income from it.
- What Railway reports to a template author (deploy counts, usage for the revenue share) is listed in the setup guide and checked against what the supplier may hold (§7.1). No template update reaches a deployed project without the operator's own action.
**Record:** memlog 24 September (Railway first; Vercel and Cloudflare later).
```

New text:

```text
#### FR-5: Deploy to Railway from the operator's own copy
An operator with read access to the private template repository can generate their own private repository from it and deploy an instance from that repository into their own Railway account, by following the setup guide.
**Consequences (testable):**
- A fresh deploy made by following the setup guide reaches the console's sign-in, on the service's generated domain, with no step the guide does not name.
- The operator's repository starts with one commit and none of the supplier's history. The services deploy from it, and never from the supplier's repository.
- The template repository is private. Access is by the supplier's invitation and costs nothing.
- No Railway template is published. The supplier receives nothing from Railway about an operator: no deploy count, no usage and no revenue share. No change in the supplier's repository reaches an operator's repository or project without the operator's own action.
**Record:** memlog 24 September (Railway first; Vercel and Cloudflare later). Owner, 24 December 2026 (the repository is private; CHANGESET-private-template-2026-12-24).
```

**2h. Line 766.** "a blank instance from the button has none" becomes "a blank instance has none".

**2i. Line 1027, one sentence.**

Current text:

```text
The repository is the template itself: since Story 1.8's Ruling 1, the public repository development moves to at Story 2.10, whose first commit is the development repository's green tip; the development repository stays private.
```

New text:

```text
The repository is the template itself: since Story 1.8's Ruling 1, the repository development moved to at Story 2.10, whose first commit is the development repository's green tip. It was public until the owner made it private, and it stays private (owner, 24 December 2026): an accepted operator is invited to read it and generates their own copy. The development repository stays private.
```

**2j. Line 1036, NFR-4.**

Current text:

```text
Nothing in the instance depends on Railway beyond the template. A Vercel or Cloudflare button can follow without code change to the core `[ASSUMPTION A-7]`.
```

New text:

```text
Nothing in the instance depends on Railway. A deploy to another host can follow without code change to the core `[ASSUMPTION A-7]`.
```

**2k. Line 1119.** "- The Railway button." becomes "- The deploy to Railway from the operator's own copy."

**2l. Line 1161, SM-1.** "A deploy-button clone builds a blank instance in the owner's account" becomes "A copy generated from the template, deployed by the setup guide, builds a blank instance in the owner's account". The rest of the line stays.

**2m. Line 1186.** "The Railway template's variable list and GPU provider, in the architecture." becomes "The deploy's variable list and GPU provider, in the architecture."

**The PRD's memlog** (`.memlog.md` beside it) gains one line recording the nine rulings and this changeset, in the form of its earlier `(change)` lines.

## Edit 3 — the architecture spine

**File:** `_bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md`. No AD changes. Three lines that describe the deploy change.

**3a. Line 360, the "Operator production" row.** "the button deploys Go, the migrator and Postgres;" becomes "the operator, following the setup guide, deploys Go, the migrator and Postgres from their own repository;".

**3b. Line 386, the §4.2 row.** "Railway template, `voice/` Modal app, `cmd/instance`" becomes "the setup guide's Railway deploy, `voice/` Modal app, `cmd/instance`".

**3c. Line 411, the out-of-milestone line.**

Current text:

```text
- **Retrieval, connectors, a speech-vendor listen implementation, the in-page model; starter platform, update PRs, licence tokens, control plane; Vercel and Cloudflare buttons:** out of milestone; none may call the supplier (AD-4) or depend on Railway in `server/` (NFR-4).
```

New text:

```text
- **Retrieval, connectors, a speech-vendor listen implementation, the in-page model; starter platform, update PRs, licence tokens, the seat report, control plane, the any-stack conformance runner; a deploy button on any host:** out of milestone; none may call the supplier (AD-4) or depend on Railway in `server/` (NFR-4). The licence token, the seat report, update PRs, the control plane and the runner are milestone two (owner, 24 December 2026).
```

**The spine's memlog** (`.memlog.md` in its folder) gains one line recording the ruling and these three edits.

## Edit 4 — the epics

**File:** `_bmad-output/planning-artifacts/epics.md`.

**4a. After line 32, a new section** following the 27 September rulings:

```text
## Owner rulings of 24 December 2026 — the template repository is private

Applied by CHANGESET-private-template-2026-12-24. The owner took each one at a time.

- **Distribution.** Licensed private access: an accepted operator is invited to read the private template repository, deploys into their own hosting and remains the operator. Rejected: the supplier hosts instances; undecided; the supplier's own use only.
- **Price of the source.** Nothing; revenue stays on the service. Rejected: access with the subscription; a one-off licence fee; left open for counsel.
- **Deploy path.** The Railway template is unpublished and the README's button removed; the operator deploys their own copy, and eject is no longer a step. Rejected: a private template link; leaving the listing up.
- **Boundary gate.** Unchanged. An all-rights-reserved notice names the supplier and no person until the supplier's entity exists. Rejected: the owner's name allowed in the notice only; the owner's name forms removed from the seeds; the gate retired.
- **The requirement set** stays open and public. Rejected: private with the code; decided later.
- **Build order.** Scaffold first, as these epics run. Rejected: the runner first; the scaffold to a first session, then the runner.
- **The operator's copy.** The repository is a GitHub template, and an invited operator generates their own private repository from it, with no history. Rejected: a private fork; a copy the supplier makes by hand; decided at the first customer.
- **Billing pieces.** The licence token, the seat report, pack updates by pull request and the supplier's creator accounts are milestone two. Rejected: adding them to this build; a flat fee in place of per-seat pricing.
- **Commit identity.** Unchanged: the machine account is the only author the gate accepts. Rejected: the owner's account allowed too; the identity check dropped.

**Reading.** In this document, the PRD, the spine and the workflow bindings, "fork" means the operator's own copy of the template, however it was made. Since 24 December 2026 it is made by generating a repository from the template. No text is reworded for this alone.
```

**4b. Line 45, FR-5 in the requirements inventory.**

Current text:

```text
- FR-5: A Railway template button deploys into the operator's own Railway account and reaches the console's sign-in with no step beyond the prompted variables; the operator's own GitHub copy is made by Railway's eject, the first step of the setup walk. What Railway reports to a template author is listed in the setup guide.
```

New text:

```text
- FR-5: An operator with read access to the private template repository generates their own private repository from it and, following the setup guide, deploys it into their own Railway account and reaches the console's sign-in with no step the guide does not name. No Railway template is published, and the supplier receives nothing from Railway about an operator.
```

**4c. Epic 2's title, all ten occurrences** (lines 242 to 244, 249, 250, 288, 321, 322, 337 and 555). "A blank instance from one button, supplier switched off" becomes "A blank instance from the operator's own copy, supplier switched off".

**4d. Lines 338 and 557, the epic's summary.** "The owner presses the deploy button and reaches a signed-in, empty console." becomes "The owner deploys their own copy and reaches a signed-in, empty console.", both times.

**4e. Stories 2.9 and 2.10 keep their text.** Both are done, and their acceptance text was true when they were done. One line is added after each story's last acceptance line (after line 727 and after line 745):

After Story 2.9:

```text
**Superseded in part, 24 December 2026:** the Railway template, its prompted variables, eject, and what Railway reports to a template author no longer apply. Story 2.11 replaces them (CHANGESET-private-template-2026-12-24). The other lines stand.
```

After Story 2.10:

```text
**Superseded in part, 24 December 2026:** the repository is private, the template is unpublished and the README carries no button. Story 2.11 replaces the publication, the button and the deploy by a non-contributor (CHANGESET-private-template-2026-12-24). The move, the identity pass and the gate's reading of each push stand.
```

**4f. A new story, after Story 2.10 and before "## Epic 3".**

```text
### Story 2.11: Deploy from the operator's own copy of a private template

As an operator the supplier has accepted,
I want to generate my own private repository from the template and deploy it by following the setup guide,
So that my mentor is built from a repository only I control, and nothing depends on a public listing.

**Acceptance Criteria:**

**Given** the private template repository, green on its main branch
**When** CHANGESET-private-template-2026-12-24's approved edits are applied
**Then** the business model, the PRD, the spine and this document read as the changeset's "new text", each check printing it (FR-91)
**And** the repository is marked a GitHub template and stays private, and the Railway template is unpublished, each done by the owner or on the owner's recorded word
**And** the README carries no deploy button and no marketplace address, and the setup guide walks, in order: generating a private repository from the template; creating Postgres 18, the one-shot migrator and the instance in the operator's own Railway project from that repository, with every service setting and variable; wait-for-CI; and the branch protection that keeps a commit CI never ran from deploying (FR-5; AD-13, AD-20, AD-24)
**And** the setup guide no longer describes eject or what Railway reports to a template author, and says that the supplier receives nothing from Railway about an operator (FR-5)
**And** a repository generated from the template by an account with read access only holds one commit and none of the supplier's history, and its CI runs to a meaningful result with no secrets configured (FR-5, FR-90)
**And** a deploy of that generated repository, made by that account following the setup guide and nothing else, reaches the console's sign-in on the service's generated domain; every step it needed is in the guide (FR-5, SM-1). This replaces the second person's deploy and eject that Story 2.10 left owed
**And** a later push to the template repository reaches that deploy only through the operator's own action (FR-5)
**And** the repository carries an all-rights-reserved notice that names the supplier and no person, its wording marked for counsel (G-1), and the boundary gate passes with it and still refuses a planted seed (FR-81)
**And** every test that pinned the button, the marketplace address or the guide's eject step now pins the new text, and each is shown to fail when that text is removed
**And** the deploy smoke test, the egress check and the plain-Docker start are unchanged and green (FR-6; NFR-4)
```

**4g. Line 1960, Story 11.3's walk.**

Current text:

```text
the Railway button and variables; ejecting the services to the operator's own GitHub, and the branch protection the setup guide names;
```

New text:

```text
generating the operator's own private repository from the template; creating the Railway services from it with the variables the setup guide lists, and the branch protection the guide names;
```

**4h. After line 392, the "Order" paragraph, one new paragraph.**

```text
**Milestone two, named and not planned here (owner, 24 December 2026):** the licence token and the seat report; pack updates by pull request; the supplier's creator accounts; and the any-stack endpoint runner with the free crisis-and-handoff test. FR-6 holds until then: no licence token, seat report or conformance upload exists.
```

## Checks for whoever applies it

Run each from the repository root (Edit 2 from the archive's root). Each must print the count shown, and the old text must print 0. Gate every check on the command's exit status, not on empty output.

| Edit | Check | Expect |
|---|---|---|
| 1 | `grep -c "No deploy button and no marketplace listing exists" docs/AI-MENTOR-BUSINESS-MODEL-V2.md` | 1 |
| 1 | `grep -c -E "runner-first build order\|made by eject\|Build order fixed as runner-first" docs/AI-MENTOR-BUSINESS-MODEL-V2.md` | 0 |
| 2 | `grep -c "FR-5: Deploy to Railway from the operator's own copy" prd.md` | 1 |
| 2 | `grep -c -i -E "deploy button\|template button\| eject\|deploy-button\|The Railway button\|revenue share is the only" prd.md` | 0 |
| 3 | `grep -c "the button deploys" ARCHITECTURE-SPINE.md` | 0 |
| 3 | `grep -c "are milestone two (owner, 24 December 2026)" ARCHITECTURE-SPINE.md` | 1 |
| 4 | `grep -c "A blank instance from the operator's own copy, supplier switched off" _bmad-output/planning-artifacts/epics.md` | 10 |
| 4 | `grep -c "from one button" _bmad-output/planning-artifacts/epics.md` | 0 |
| 4 | `grep -c "^### Story 2.11: " _bmad-output/planning-artifacts/epics.md` | 1 |
| 4 | `grep -c "Superseded in part, 24 December 2026" _bmad-output/planning-artifacts/epics.md` | 2 |

The PRD check searches for " eject" with a leading space, because the bare word also matches "reject" and "rejected" on three lines this changeset does not touch. On 24 December 2026 the spaced form matched lines 61, 187 and 190 only.

After applying: the boundary gate and the secret scan run over the tree and the pushed range, and both pass.

## And, outside the governing text

These are not governing documents. Story 2.11 does them, and they are listed so nothing is missed.

- `README.md` lines 16 and 18: the button and the marketplace paragraph.
- `docs/setup-guide.md`: line 9 (the marketplace address), lines 95 to 97 (eject), line 111 onward (what Railway shows a template's author) and line 126 (template updates).
- The tests that pin the README's button and the guide's text.
- `_bmad-output/implementation-artifacts/sprint-status.yaml`: a `2-11-...: backlog` row under Epic 2, added when the story is created.
- The sixteen workflow bindings keep "an operator's fork", under Edit 4a's reading.
- **The owner's own actions:** unpublishing the template on Railway, and marking the repository a template on GitHub. Neither is done by an agent without the owner's word at the time.

## Rejected

- **Rewriting Stories 2.9 and 2.10.** Both are done and reviewed against their text. Changing it would make the record say they proved something they did not. A new story carries the change.
- **Rewording every "fork".** More than twenty lines across four documents and sixteen bindings, for no change in meaning. Edit 4a's reading covers them.
- **A private Railway template in place of the guide's walk.** The owner refused it at ruling 3. It would also have needed proof that Railway builds a private repository for an account outside the supplier's organisation, which was not established.
- **Answering the legal question in the text.** Whether privately supplied source keeps the published-source position is counsel's (G-1). Edit 1e records it as open.
