# Changeset: the deploy as Railway builds it today, and publication as its own story

**Date:** 6 October 2026
**Prepared by:** the create-story agent, while creating Story 2.9 (`_bmad-output/implementation-artifacts/2-9-one-button-deploy-with-the-supplier-switched-off.md`)
**Status:** APPLIED 6 October 2026 by Story 2.9's development, Group A: Edits 1 to 4 and 8 in this tree, Edits 5 to 7 in the archive's commit a5f24d6; each of the eight checks printed its "after". APPROVED 6 October 2026 by the owner, at Story 2.9's read (questions 1 to 3, each approved).
**Original status:** PROPOSED. Not applied.
**Authority:** the owner's approval. "Any change to a governing document is prepared as a changeset for the owner and is not edited by an agent" (FR-91, prd:736). Edits 1 to 4 are to `epics.md` in this tree. Edits 5 to 7 are to the archived PRD, in an archive commit. Edit 8 is to the architecture spine in this tree. If the owner approves, Story 2.9's development applies them in its Group A, each edit with its check.

This file names no other business and not the owner (D-15; CCR-59).

## Why it exists

Three things the governing text says about the deploy are not true of Railway on 6 October 2026, and one obligation the record places on Story 2.9 is not in its acceptance text. Each was read from Railway's own documentation (https://docs.railway.com/llms-full.txt, read 6 October 2026), cited per page below.

1. **Railway no longer copies the repository.** "As of March 2024, the default behavior for deploying templates, is to attach to and deploy directly from the template repository. Therefore, you will not automatically get a copy of the repository on deploy" (https://docs.railway.com/templates/deploy.md). The deployer gets a copy in their own GitHub only by **Eject**, a manual step in the service's settings. The epics (`:719`) and the PRD (§4.2 description, prd:187; UJ-1, prd:61) say the button clones the repository into the operator's GitHub, and the epics (`:45`) and FR-5 (prd:190) that it deploys "into the operator's own Railway and GitHub accounts". An un-ejected deploy also never autodeploys: "Autodeploy works only when at least one project member has a connected GitHub account with contributor access to the repository" (https://docs.railway.com/deployments/github-autodeploys.md). So the operator's own copy, which AD-13's publishing and AD-21's conformance need, is the first step of the setup walk, not something the button does.
2. **A fresh deploy has no `console.` host.** A service has "One Railway-provided domain per service" (https://docs.railway.com/cli/domain.md), of the form `<name>.up.railway.app`, and a `console.` host needs the operator's own domain with a `CNAME` and a `TXT` record, "Both records are required" (https://docs.railway.com/networking/domains/working-with-domains.md). AD-19 serves the console "on its own origin (a `console.` subdomain)" (spine:210), while the button must reach the console's sign-in "with no other manual step" (epics:721). Both hold if the console's origin on a fresh deploy is the service's generated domain, which is an origin of its own: `up.railway.app` is on the Public Suffix List (line 15441, read 6 October 2026), so each generated domain is its own site for cookies and WebAuthn. The operator's `console.` host replaces it at the domain step.
3. **Repository config files are being retired.** "Config as Code is deprecated" and "New services cannot opt into Config as Code" (https://docs.railway.com/config-as-code.md), and "Existing Config as Code files stop being read on 2026-12-01" (https://docs.railway.com/infrastructure-as-code.md). Every service a template creates is new, so a template's settings live in the template Railway stores, and the repository can only document them. This changes no governing text; it is why Story 2.9 writes the template's definition into the setup guide.
4. **Publication is a story of its own.** Story 1.8's Ruling 1 (option A) moves development "At Story 2.9 … once to a new repository", under a neutral account or organisation, whose "first commit is the green tip at that moment", and says "Story 2.9's create-story brings the epics changeset for the move, and the D-15 changeset if its sentence is read as meaning this repository" (1-8:984). Five more obligations fall due when the template is published:
   - the legal tags, "due before Story 2.9 publishes the template, or the owner re-rules" (Story 1.7 Ruling 3, 1-7:719; dw:83), 673 lines in 90 files on 6 October 2026, most in the server, iOS and Android;
   - the bindings changeset on how a fork tells itself from a supplier clone (1-7:555; dw:94);
   - the boundary gate reading each push's range (1-8 decision 10, :1109; dw:101);
   - the template published under the supplier's account (epics:720);
   - a deploy from the published template by someone who is not a contributor, which is the only way to see what the button does for an operator.

   None of these is engineering the deploy needs, and the legal tags alone touch 90 files, most of them in the server, iOS and Android. Edit 2 gives them a story after 2.9.

## Edit 1 — Story 2.9's acceptance text

**File:** `_bmad-output/planning-artifacts/epics.md`, Story 2.9 (`:709-727`).

**Current text, lines `:717-727`:**

> **Given** the instance, the migrator and Postgres 18
> **When** the Railway template button in the README is pressed
> **Then** Railway clones the repository into the operator's GitHub and creates, in the operator's Railway project, the Go service with a volume attached, the one-shot migrator, and Postgres 18 with its public TCP proxy off (FR-5; AD-20, AD-24)
> **And** the template is published under the supplier's Railway template account, whose template-author revenue share is the only supplier income from it (FR-5)
> **And** the template prompts only for the variables the setup guide lists, and a fresh deploy reaches the console sign-in with no other manual step (FR-5, SM-1)
> **And** the images pin Go modules by `go.sum`, web packages by lockfile and every fetched artefact by hash, and nothing is fetched at runtime (AD-28)
> **And** the deploy smoke test, run in CI, starts the instance under an egress policy that blocks the supplier's domains, and passes (FR-6, SM-1)
> **And** a planted supplier call at start-up, at request time and on a schedule each turns the egress check red (SM-1)
> **And** no licence token, seat report or conformance upload exists (FR-6)
> **And** what Railway reports to a template author (deploy counts, usage) is listed in the setup guide against what the supplier may hold, and no template update reaches a deployed project without the operator's own action (FR-5)
> **And** nothing under `server/` depends on Railway: a test builds and starts the instance with plain Docker and Postgres (NFR-4)

**New text:**

> **Given** the instance, the migrator and Postgres 18
> **When** a Railway template, defined as the setup guide records it, is deployed
> **Then** Railway creates, in the operator's Railway project and from the template's repository, the Go service with a volume attached, the one-shot migrator, and Postgres 18 with its public TCP proxy off (FR-5; AD-20, AD-24)
> **And** the template prompts only for the variables the setup guide lists, and a fresh deploy reaches the console sign-in on the service's generated domain with no other manual step (FR-5, SM-1)
> **And** the setup guide records every service setting and variable of the template, and walks the operator's first steps after it: eject to their own GitHub, wait-for-CI, and the branch protection that keeps a commit CI never ran from deploying (FR-5; AD-13)
> **And** the images pin Go modules by `go.sum`, web packages by lockfile and every fetched artefact by hash, and nothing is fetched at runtime (AD-28)
> **And** the deploy smoke test, run in CI, starts the instance under an egress policy that blocks the supplier's domains, and passes (FR-6, SM-1)
> **And** a planted supplier call at start-up, at request time and on a schedule each turns the egress check red (SM-1)
> **And** no licence token, seat report or conformance upload exists (FR-6)
> **And** what Railway reports to a template author (deploy counts, usage) is listed in the setup guide against what the supplier may hold, and no template update reaches a deployed project without the operator's own action (FR-5)
> **And** nothing under `server/` depends on Railway: a test builds and starts the instance with plain Docker and Postgres (NFR-4)

What changes:
- the **When** no longer names the README button, which Story 2.10 adds once the template is published;
- "Railway clones the repository into the operator's GitHub" becomes "from the template's repository" (why, item 1);
- the publication line moves to Story 2.10 word for word;
- "the console sign-in" gains "on the service's generated domain" (why, item 2);
- one line is new, the setup guide's record of the template and the operator's first steps (why, items 1 and 3; Story 1.6's Ruling 2, which closes the skip-directive gap "in Story 2.9, where the deploy is configured").

## Edit 2 — Story 2.10, publication

**File:** `_bmad-output/planning-artifacts/epics.md`, inserted after Story 2.9's last line (`:727`) and before `## Epic 3` (`:729`).

**New text:**

> ### Story 2.10: Publish the template from a new repository
>
> As an operator,
> I want the template I deploy to come from a public repository that holds nothing of any other business in any commit,
> So that I can fork it, deploy it and show it to anyone without inheriting another business's history.
>
> **Acceptance Criteria:**
>
> **Given** the deploy from Story 2.9, green on the development repository
> **When** the template is published
> **Then** development moves once to a new repository under an account or organisation whose name carries neither the owner's handle nor any form the boundary gate seeds, its first commit is the development repository's green tip at that moment, and the development repository stays private and is never published (Story 1.8's Ruling 1)
> **And** before that commit, the legal tags, the section citations in code and the `criteria_ref` values that cite the archived material are removed or re-cited, unless the owner has re-ruled (Story 1.7's Ruling 3), and the boundary gate refuses the tags' pattern in the form G-4's answer allows (Story 1.8's decision 14)
> **And** the workflow bindings tell an agent in an operator's fork that it has no archive and needs none, without telling it to stop and ask the owner, by a changeset to the bindings (FR-91; the fork route owed by Story 1.7's code review)
> **And** the boundary gate reads each push's range, as the secret scan does (FR-81; Story 1.8's decision 10)
> **And** the template is published under the supplier's Railway template account, whose template-author revenue share is the only supplier income from it (FR-5)
> **And** the README carries the template's deploy button
> **And** a deploy from the published template by an account that is not a contributor to the repository reaches the console sign-in, and a later push to the repository reaches that deploy only through the operator's own action (FR-5, SM-1)

Each line comes from the record, cited beside it. The publication line is Story 2.9's, moved word for word. The first line carries Story 1.8's Ruling 1, whose "At Story 2.9" this edit moves to Story 2.10, because Story 2.9 no longer publishes; the ruling's substance is unchanged. The fork-route line is the deferral recorded at 1-7:555 and dw:94. The last line is FR-5's "no template update reaches a deployed project without the operator's own action", which only a deploy by a non-contributor can show.

## Edit 3 — Story 11.3's walk starts with the operator's own copy

**File:** `_bmad-output/planning-artifacts/epics.md`, Story 11.3 (`:1942`).

**Current text:**

> **Then** the walk covers, in order, each step ending in a state the agent verifies: the Railway button and variables; Railway watch paths and wait-for-CI;

**New text:**

> **Then** the walk covers, in order, each step ending in a state the agent verifies: the Railway button and variables; ejecting the services to the operator's own GitHub, and the branch protection the setup guide names; Railway watch paths and wait-for-CI;

The rest of the line is unchanged. Eject must come before wait-for-CI, because wait-for-CI applies only to a service that autodeploys from a repository the operator contributes to (why, item 1).

## Edit 4 — the epics' restatement of FR-5

**File:** `_bmad-output/planning-artifacts/epics.md`, `:45`.

**Current text:**

> - FR-5: A Railway template button deploys into the operator's own Railway and GitHub accounts and reaches a signed-in console with no step beyond the prompted variables. What Railway reports to a template author is listed in the setup guide.

**New text:**

> - FR-5: A Railway template button deploys into the operator's own Railway account and reaches the console's sign-in with no step beyond the prompted variables; the operator's own GitHub copy is made by Railway's eject, the first step of the setup walk. What Railway reports to a template author is listed in the setup guide.

"A signed-in console" becomes "the console's sign-in", as Story 2.9 already reads (epics:721) and UJ-1 says ("The first page the instance serves is the operator's sign-in", prd:61): signing in needs the code the relay mails, which is the operator's act, not a deploy step.

## Edit 5 — the PRD's §4.2 description and FR-5

**File:** the archived PRD, `prd.md`, §4.2 (prd:187) and FR-5 (prd:190, :192).

**Current text, prd:187, first sentence:**

> A Railway deploy button clones the repository into the operator's GitHub and builds the instance in the operator's Railway account.

**New text:**

> A Railway deploy button builds the instance in the operator's Railway account from the template's repository; the operator's own GitHub copy is made by Railway's eject, the first step of the setup walk.

**Current text, prd:190:**

> An operator can deploy an instance from a Railway template button in the README, into their own Railway and GitHub accounts.

**New text:**

> An operator can deploy an instance from a Railway template button in the README, into their own Railway account, and eject it to their own GitHub account.

**Current text, prd:192:**

> - A fresh deploy from the button reaches a signed-in console with no manual step beyond the variables the template prompts for.

**New text:**

> - A fresh deploy from the button reaches the console's sign-in, on the service's generated domain, with no manual step beyond the variables the template prompts for.

## Edit 6 — UJ-1

**File:** the archived PRD, `prd.md`, UJ-1 (prd:61).

**Current text:**

> Railway clones the repository into the owner's GitHub and asks for the variables the setup agent's guide lists:

**New text:**

> Railway deploys from the template's repository and asks for the variables the setup agent's guide lists:

And after "The first page the instance serves is the operator's sign-in, not a mentor.", insert:

> The owner then ejects the services to their own GitHub, the first step of the setup walk.

## Edit 7 — D-15 names the repository

**File:** the archived PRD, `prd.md`, D-15 (prd:1027).

**Current text:**

> The repository is the template itself.

**New text:**

> The repository is the template itself: since Story 1.8's Ruling 1, the public repository development moves to at Story 2.10, whose first commit is the development repository's green tip; the development repository stays private.

Story 1.8's Ruling 1 asked for this edit "if its sentence is read as meaning this repository". The sentence was written on 26 September, when there was one repository, so it is read that way, and the edit is made.

## Edit 8 — AD-19's console origin on a fresh deploy

**File:** `_bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md`, AD-19 (`:210`).

**Current text:**

> The console is served on its own origin (a `console.` subdomain) with `frame-ancestors 'none'`.

**New text:**

> The console is served on its own origin (a `console.` subdomain of the operator's domain; on a fresh deploy, before the domain is set, the service's generated domain, which is its own site under the Public Suffix List) with `frame-ancestors 'none'`.

What it costs: a passkey's relying-party ID is its exact host (the same rule), so the passkey the operator registers on the generated domain does not work on the `console.` host. The operator registers a new passkey there by an emailed code, which Story 2.8's decision 3 keeps open for that case. Story 11.3's walk says so at the domain step.

## Checks for whoever applies it

Each command runs from the tree's root, or from the archive's root for Edits 5 to 7, and prints the count shown.

| Edit | Command | Prints before | Prints after |
|---|---|---|---|
| 1 | `grep -c -F 'Railway clones the repository' _bmad-output/planning-artifacts/epics.md` | 1 | 0 |
| 2 | `grep -c -F '### Story 2.10: Publish the template from a new repository' _bmad-output/planning-artifacts/epics.md` | 0 | 1 |
| 3 | `grep -c -F 'ejecting the services to the operator' _bmad-output/planning-artifacts/epics.md` | 0 | 1 |
| 4 | `grep -c -F "deploys into the operator's own Railway and GitHub accounts" _bmad-output/planning-artifacts/epics.md` | 1 | 0 |
| 5 | `grep -c -F 'clones the repository into the operator' _bmad-output/planning-artifacts/prds/prd-mentor-scaffold-2026-09-26/prd.md` | 1 | 0 |
| 6 | `grep -c -F 'clones the repository into the owner' _bmad-output/planning-artifacts/prds/prd-mentor-scaffold-2026-09-26/prd.md` | 1 | 0 |
| 7 | `grep -c -F 'the public repository development moves to' _bmad-output/planning-artifacts/prds/prd-mentor-scaffold-2026-09-26/prd.md` | 0 | 1 |
| 8 | `grep -c -F "the service's generated domain, which is its own site" _bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md` | 0 | 1 |

## And, outside the governing text

- `sprint-status.yaml` gains `2-10-publish-the-template-from-a-new-repository: backlog` after Story 2.9's row, with the comment "added 6 October 2026 by CHANGESET-deploy-and-publication-2026-10-06".
- The PRD's frontmatter `updated` line names this changeset, as it names the others.
- The deadlines that the record ties to "Story 2.9 publishes the template" (1-7:719; 1-7:555; dw:83, :94, :101, :102) follow publication to Story 2.10: each was set by the act of publishing, and Story 2.9 no longer publishes. Story 1.8's Ruling 1 names its story ("At Story 2.9"), so approving Edit 2 also moves that ruling's timing to Story 2.10; nothing else in any ruling changes. `deferred-work.md` re-points each one.

## Rejected

- **Keep publication in Story 2.9.** One story would hold the deploy, the move, 673 legal-tag lines in 90 files and a bindings changeset. The move cannot be verified until the deploy is green, so the two run in sequence anyway.
- **Keep "clones the repository" and treat eject as part of the button.** The button cannot eject. Eject needs the operator's GitHub organisation chosen in Railway's dashboard, so the acceptance text would ask for something no deploy does.
- **A `console.` subdomain on a fresh deploy through a second Railway service.** A second service is a second process, with its own deploy and its own domain. AD-24's one deployment and the console's host split from Story 2.8 would both have to change.
- **Leave AD-19 and read "`console.` subdomain" as the target shape.** Story 2.9's acceptance text would then contradict the spine, and a later reviewer would have nothing to cite for the generated domain.
