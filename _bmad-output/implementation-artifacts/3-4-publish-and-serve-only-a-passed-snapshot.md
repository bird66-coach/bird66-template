---
baseline_commit: ab4502c
---

# Story 3.4: Publish, and serve only a passed snapshot

Status: done

<!-- Created 25 December 2026 by bmad-create-story, in an unattended session, against ab4502c, which is `main` after Story 3.5's create step (#14). Every cite is against ab4502c unless it names the archive; the archive is read at its own `main`, 0fe4d38.

Read by the session itself, with no extraction agents: this story's block in epics.md and every later line of it that names the App, the served snapshot, the assembled prompt hash or the report; the spine's AD-1, AD-3, AD-4, AD-10, AD-11, AD-13, AD-20, AD-21 and its Consistency Conventions; the UX contract's console section and the status label; CCR-45 and CCR-15; the archived PRD's FR-57 and D-7; the files of Stories 3.1, 3.2, 3.3 and 3.5; what Stories 1.6 and 2.6b owe this one; the server's config, console, instance, seam check, isolation gate, migrator and console store; the setup guide. GitHub's and Railway's documentation, on 24 and 25 December 2026, for the interfaces listed under References.

Tried: the changeset's two edits on a scratch copy of the spine, with its checks. Nothing here was tried against GitHub: no App exists, and registering one is the owner's act.

Validation: two rounds, on the cheaper model. **Round one:** three independent agents, on the cites into planning documents, on the cites into code and vendor pages, and on the story's own logic; about 235 claims checked. 34 distinct faults, 17 of them outright wrong: five in the design (the gate's order, a transition the trigger refuses, a served event for a revision not served, a waiting time with nothing to measure from, a stuck draft shown as publishable), the prompt hash's untestable signature, a connect state lost at sign-in, two mutations whose tests would have stayed green, and eight in cites, names or the owner's queue. **Round two,** because of those: one agent, on the corrected decisions, the tests and the mutations, by ten scenarios walked by hand. 6 faults, one called outright wrong (the search along the branch had no lower bound; the manifest already refused the case given, and the bound is now stated). All are answered here. **Not re-checked by any independent agent:** round two's six fixes, and the cites corrected after round one. -->

**This file names no other business and not the owner** (D-15; CCR-59).

**How this file cites.** `epics:N`, `spine:N`, `dw:N`, `ux:N` (EXPERIENCE.md), `design:N` (DESIGN.md), `ccr:N` and `guide:N` (`docs/setup-guide.md`) are files in this tree; `prd:N` and `1-6:N` are in the archive. `3-1:N`, `3-2:N`, `3-3:N`, `3-5:N` and `2-6b:N` are story files here; "3.2's decision 9" is a numbered decision, cited by number. `gh:` and `rw:` name a page of GitHub's or Railway's documentation. Code is `path:line` under the repository root. **The line numbers move:** read a cite by its quoted text first.

**"The head"** has two meanings that must not be mixed. *The head draft* is the one revision no other names as parent (3.2's decision 9). *The branch head* is the newest commit of the repository's default branch.

## Rulings taken under delegation — 25 December 2026

The owner's standing instructions of 24 December 2026 say that no session waits on a question. Seven questions were the owner's. Each is set out under "For the owner's read" with every option's cost; here each is taken.

**Delegated ruling 1: how the commit is recorded**, when AD-10 lets no column of a revision change but `status`. Options: A, `commit_sha` is written by the publish and held by the same trigger, with a changeset to AD-10; B, a table of publish attempts, a schedule change; C, no record: the commit is found from the tag.
- **Taken: A.** **Why:** the schedule already gives the row a commit; the trigger can hold it as tightly as the status; and a checking or failed revision has no tag to be found by.

**Delegated ruling 2: what a restarted or newly deployed instance serves.** Options: A, the last passed snapshot, at once if this build has served it before, and otherwise as soon as a commit that carries it with this build has passed; B, only what GitHub confirms, at every start; C, the last passed snapshot always, whatever the build; D, nothing until the operator publishes again.
- **Taken: A,** with a changeset to AD-13. **Why:** it keeps "the last passed snapshot keeps serving" through a restart while GitHub is down and through a code deploy, and never serves a pairing of content and build that no CI run tested.

**Delegated ruling 3: how tightly a status is bound to the operator's own workflow.** Story 1.6 left this for the owner. Options: A, the newest `conformance` status, its creator `github-actions[bot]`, with the App's two permissions as they are; B, the App also gets "Actions: read" and the run is checked by its workflow file.
- **Taken: A.** **Why:** AD-13 and the acceptance text name two permissions and no third. Who can forge such a status can already push a workflow to the repository, which the operator controls.

**Delegated ruling 4: a re-run that turns a passed commit failed.** Options: A, `passed` is final and the snapshot goes on serving; B, the snapshot is withdrawn.
- **Taken: A.** **Why:** the evidence was complete when it was served, 3.2's trigger makes `passed` final, and B lets one flaky re-run stop the mentor.

**Delegated ruling 5: the seed refusal** (dw:103), owed first to Story 3.2 and then to this one. Options: A, CI's red `boundary` job is the refusal, shown as the reason, and an earlier one is owed on; B, the matcher and its list move into the instance here.
- **Taken: A.** **Why:** nothing unsafe is served either way, and B is a move of some 700 lines and a 174-row list that this story does not otherwise touch.

**Delegated ruling 6: what an overlay the pack refuses does to serving** (2-6b:549-553). Options: A, a publish is refused before any commit, and at start no snapshot is served and the console says why, while `/readyz` stays ready; B, the instance reports not ready; C, the older composition goes on.
- **Taken: A.** **Why:** it is as closed as B for members, since every member route needs a served snapshot; and under B Railway never routes to the console, so the operator could not remove the addition that caused it.

**Delegated ruling 7: whether to split the story.** The sprint file flags it by size. Options: A, one story in one pull request, built in the order of its groups; B, two stories, which needs an epics changeset.
- **Taken: A.** **Why:** its two halves are useless apart: a publish nothing serves, and a pass rule nothing can meet.

**Delegated ruling 8: an older failed revision whose own checks are later run again and pass** (taken by the develop step). Decision 10 judges a failed revision again only if it is the newest published. But a reason is not stored, so after a restart an older one has to be judged once for the history to say why it failed, and by then its checks may have been run again and passed. Options: A, it passes if it meets every condition of decision 7, and decision 9 says whether it is served: only if nothing newer has passed; B, that look reads the reason and never passes it.
- **Taken: A.** **Why:** the evidence is as whole as any other revision's, and B would leave members on an older snapshot than one CI approved. It is looked at once after a start, when its reason is read, and not again while the process runs.

## For the owner's read

**Already settled by the record, so not put.**
- **The App's permissions** are Contents write and Commit statuses read (epics:855; spine:166).
- **The console starts the flow** (epics:855). AD-13 has "the setup agent creates the operator's own App" (spine:166); Epic 11's agent works through the console's API, so both hold.
- **A missing report is not passed**, nor pending, missing, failed or skipped (epics:858).
- **A served snapshot needs no profile** (3.5's delegated ruling 1); only sign-up waits for one.
- **The report's place and shape** are Story 3.3's (3.3's decisions 6 and 7).

**Ruling 1: how the commit is recorded** (AC 2, AC 8; facts 3, 4).

"revision rows are immutable except `status`" (epics:823; AD-10 has the same rule in its own words, spine:143), and the Revisions tab lists the commit (epics:862). 3.2's delegated ruling 10 passed this here, "with the spine changeset that would need".
- **Option A (recommended): the trigger lets `commit_sha` change with the status and at no other time.** **Cost:** a changeset to AD-10; a second version of the trigger's function; a revision published twice keeps only its last commit, the earlier one being in git's history alone.
- **Option B: a table of attempts.** Every attempt is kept. **Cost:** a schedule change, which the schedule's own gate and the export then carry, for a history the repository already holds.
- **Option C: found from the tag.** **Cost:** a checking or failed revision shows no commit, which AC 8 asks for, and after a restart nothing says which commit to watch.

**Ruling 2: what a new process serves** (AC 4, AC 6; facts 6, 7).

The build identity covers every tracked file outside `content/` (epics:838), so a code deploy changes it, and the report of the commit that published the snapshot names the old build.
- **Option A (recommended).** If the event log already holds this revision served under this assembled prompt hash, which includes the build identity, it is served at once with no call to GitHub. Otherwise the instance looks along the default branch for a commit whose `content/` is this snapshot and whose passed run names this build. After a deploy that is the code commit itself, since it carries `content/` forward. **Cost:** a changeset to AD-10 (one yes-or-no read of the event log) and to AD-13 (that such a commit counts); a second form of tag; and on the first start of a new build nothing is served until GitHub has answered, a few seconds on an ordinary day, longer if GitHub is down. If somebody has changed `content/` by hand, no commit carries the snapshot with the new build, and nothing is served until the operator saves a change and that publish passes, or puts `content/` back by a code commit.
- **Option B: GitHub at every start.** **Cost:** a restart while GitHub is down stops the mentor, against D-7's "the mentor keeps serving the last passed revision" (prd:570).
- **Option C: always the last passed.** **Cost:** after a deploy the mentor serves content with a build no run tested it with: what AD-13 exists to prevent.
- **Option D: publish again after every deploy.** **Cost:** each code deploy stops the mentor until the operator acts.

**Ruling 3: binding the status** (AC 4; fact 8; 1-6:764).

Any workflow in the repository can post a status as `github-actions[bot]`. A person who can push a branch can therefore write one for any commit.
- **Option A (recommended): accept that, and say so.** The operator owns the repository; the App itself can write no status and no workflow file (gh: "Choosing permissions for a GitHub App", the Workflows permission). **Cost:** a collaborator with write access can make a commit read as passed. The report must still name the commit and this build, which the same person could also write.
- **Option B: "Actions: read" as well,** and the run looked up by its workflow file and commit. **Cost:** a third permission on every operator's App, a changeset to AD-13, and an operator who has already installed the App must approve the change. It narrows the gap and does not close it: the same person can edit the workflow on a branch.

**Ruling 4: a passed commit re-run red** (AC 6; 1-6:765).
- **Option A (recommended): `passed` stands.** **Cost:** if the first pass was the flaky one, a snapshot the gates now refuse goes on serving until the operator publishes another. The next code commit's run checks the same `content/` and goes red, which blocks publishing and shows on the Overview.
- **Option B: withdrawn.** **Cost:** the instance must watch the served commit for ever; a runner fault on a re-run takes the mentor off the snapshot; and which older snapshot to go back to is a new question.

**Ruling 5: the seed refusal** (fact 12).

dw:103 asks that an operator see a seed refused before their build goes red. 3.2's delegated ruling 8 passed it here.
- **Option A (recommended): shown after publishing.** **Cost:** the operator learns it minutes later, the seed is by then in their repository's history, and dw:103 stays open with no story's name on it. The owner may prefer to give it one.
- **Option B: built here.** **Cost:** `server/cmd/boundary/`'s normaliser and patterns move into `core`, the 174-row list joins the image, and the gate's own tests move with them, in the story that is already the epic's largest.

**Ruling 6: an overlay the pack refuses** (fact 9).

It can happen at a new build: a later pack comes to cover a language the operator wrote statements for. No story writes an overlay before 3.8, so today only a test can reach it.
- **Option A (recommended): nothing served, ready.** **Cost:** 2.6b's "report not ready, with the refusal as the reason" is not followed in its form. Every member route that later stories add must refuse when nothing is served; a route that forgot would run the pack without the operator's additions. Decision 9 makes the composed pack reachable only through the served snapshot, so there is nothing to forget.
- **Option B: not ready.** **Cost:** Railway's health check asks on `/readyz` (guide:144) and has already stopped the old deployment (guide:226), so the operator has no console and no mentor until the code is rolled back.
- **Option C: keep the older composition.** **Cost:** none exists in a new process.

**Ruling 7: one story or two** (ss: "Size-flagged stories").
- **Option A (recommended): one.** **Cost:** a large pull request; the groups are ordered so that each leaves the tree green.
- **Option B: 3.4a connects and publishes, 3.4b verifies and serves.** **Cost:** an epics changeset, a new sprint row, and a release in which an operator can publish and nothing ever passes.

## What the tree and GitHub hold that the acceptance text assumes

1. **Stories 3.1, 3.2 and 3.3 are created and none is on `main`.** This story stands on all three. Every cite of what they build is to their files, and **the developer checks each again on the merged tree** (task P1): from 3.1 the registry, `CheckKind` and the `lexiconcheck` sources table (3-1:355-364); from 3.2 `app.Writer`, the manifest, `revision_guard()`, the store's methods, the 17 console routes and `ServedTheme`; from 3.3 the report, the description's form, `buildIdentity` and the guide's "Watch paths". Until Story 3.1's Group S is signed the pack's lists do not compile and every save answers 503 (3-2:79, 3-2:198), so on a real instance there is nothing to publish before the owner signs. → tasks P1, P2.
2. **`infra/github` is an empty package** ("It holds no code yet", `server/infra/github/doc.go:1-3`), and `infra` may import nothing of the module (`server/cmd/seamcheck/layout.go:77-88`). `app` may import `core`, `ports`, `storage` and `infra`; `transport` only `app` and `identity`. No exported interface outside `ports`. → decisions 2, 3.
3. **The revision row can hold a commit and cannot be given one.** `commit_sha text` is nullable (`server/storage/schema/sql/0002_scheduled_tables.sql:143`), and 3.2's trigger refuses a change to any column but `status`, "`commit_sha` included" (3-2:172). → Ruling 1; decision 5.
4. **3.2's five arrows are what a publish needs:** `draft` to `publishing`; `publishing` to `passed`, `failed` or back to `draft`; `failed` to `publishing`. `passed` is final. The console role holds SELECT and INSERT on `revision` and no UPDATE, and a grant lives in three places: `migrate.go:425-439`, `isolationgate.go:221-237` and `wantPrivileges` (3-2:202). → decision 5.
5. **"The content manifest hash" is `content_hash`.** 3.2 left this to be confirmed (3-2:674). The revision identifier hashes the parent as well, so it differs between two revisions with the same files; the served prompt depends only on the files. The assembled prompt hash (spine:168) therefore takes `content_hash`. No function computes it today: `core.PromptBlockVersions()` gives the prompt-template version (`server/core/promptversions.go:50`), and Story 5.5 will record the hash in `session_start` (epics:1165). → decision 8.
6. **A `success` status always has its report.** 3.3 posts `success` only when the guard, the verdict and the report's commit all succeeded (3.3's decision 10). The description ends `; build ` and 64 characters, whatever the verdict; when the guard or the report failed it is a fixed sentence with no identity. The App can write the report's branch and cannot write a status, "So the identity the instance trusts is the one in the status's description, and the report is checked against it" (3-3:714). → decision 7.
7. **A code deploy restarts the instance and changes its identity; a content commit does neither.** Under the watch paths a commit that touches only `content/` is not deployed (epics:843). Railway stops the old deployment before it starts the new one, because of the volume (guide:226). → Ruling 2; decision 10.
8. **The statuses endpoint, not the combined one.** "Statuses are returned in reverse chronological order. The first status in the list will be the latest one" (gh: "Commit statuses"). The combined endpoint folds every context into one state. The archived version review named the combined one; Story 1.6 departs from it (1-6:763), and so does this story. → decision 7.
9. **`core.Compose` exists and nothing calls it with an overlay** (`server/core/compose.go:55`). With no additions it returns the pack as given, after checking it (`:56-60`). → Ruling 6; decision 9.
10. **The console's policy forbids any form.** `form-action 'none'` (`server/transport/console/console.go:139-140`), pinned word for word in `TestEveryConsoleResponseCarriesItsHeaders`. GitHub's flow starts with a `POST` of a form to `https://github.com/settings/apps/new`, or `/organizations/ORGANIZATION/settings/apps/new` for an organisation (gh: "Registering a GitHub App from a manifest"). Its return is a navigation from another site, and the session cookie is `SameSite=Strict` (`console.go:245`), so the browser does not send it with that first request. The page itself is a Door route and loads without one. → decision 1.
11. **The manifest flow answers once.** The code GitHub returns is exchanged at `POST /app-manifests/{code}/conversions` for "the GitHub App's id, pem (private key), and webhook_secret", and the whole flow must end "within one hour" (gh: the same page; "GitHub Apps" endpoints). The endpoint asks for no credential. The key is in PKCS#1 PEM (gh: "Managing private keys"). A key does not expire, and an App can hold up to 25, so one is rotated by adding a second. → decisions 1, 4.
12. **CI already refuses a seed in a published snapshot**: the `boundary` job reads every tracked file, and its list is not in the image (3-2:213). → Ruling 5.
13. **GitHub's limits on what the App may do.** Contents write covers blobs, trees, commits and tags. For creating or moving a reference the permissions page lists two sets, Contents alone and Contents with Workflows, and does not say when the second is asked for (gh: "Permissions required for GitHub Apps"). It is read here as: when the reference would bring in a changed workflow file. A publish changes none. A tag on a commit already on the branch should need none, and **that is not confirmed**: it is a test waiting for the owner. → decision 7; the owner-queue file.
14. **The branch's own rules would refuse a publish.** The guide has the operator protect the default branch with a pull request required and the bypass list "empty: no role, no team and no app" (guide:203). This repository's own tag ruleset refuses every tag with no bypass (3-3:718), so no publish is ever tried against it: the real tests run on a copy. dw:358: the App is added to the list, "which has no path scope". dw:396: Railway holds a push from an identity it does not know for approval; content pushes are not deployed at all, so there is nothing to approve. → decision 13.
15. **The outbound allow-list is built from the configuration** (`server/config/config.go:63`, `:607`) and dw:161 has this story add GitHub's API host. AD-4 names GitHub among the parties the Go service may call (spine:100). CI's deploy check runs the instance with no route out and fails on any name it looks up, so an instance with no App must call nobody by itself. → decisions 2, 4.
16. **The logger drops what is not on its lists** (`server/cmd/instance/logger.go:12`, `:32`). → decision 12.
17. **`content/` does not exist in the template** (3-3:99), and no job reads it as content. 3.1's table has the row, "inactive", for this story to make active (3-1:360, 3-1:651). "Whichever story first loads `content/` from a checkout … refuses anything under `content/` that is not a regular file" (3-3:719). → decision 11.
18. **Each default-branch commit's run is its own.** The workflow's concurrency group for a push to the default branch is the commit's SHA (`.github/workflows/ci.yml:39`), so a second publish cancels nothing. A run can still never report: a cancelled run and a failed post leave no status (1-6:766). → decision 7.

## Story

As the owner acting as operator,
I want to publish my draft and have it served only once my own CI has passed that exact commit,
So that everything my members meet carries the same evidence as code (CCR-45).

## Acceptance Criteria

Word for word from epics:853-862, numbered here; the first two lines open every criterion.

**Given** a draft revision and the CI steps from Story 3.3
**When** the operator connects GitHub and publishes

1. **Then** the console starts GitHub's App-from-manifest flow for the operator's own repository, requesting only Contents write and Commit statuses read; the flow shows the App's private key once, the operator stores it as a hosting variable, and the instance reads it only through `config.Load`, never storing it in Postgres (AD-13, AD-20)
2. **And** publish commits the whole snapshot to `content/` on the default branch with the App installation token, whose parent is the branch head and whose diff touches only `content/` (AD-13)
3. **And** the revision shows `checking` until a status arrives, then `passed` or `failed` with the reason (UX-DR15)
4. **And** the instance treats the revision as passed only on a `success` status created by GitHub Actions for that commit, verifies each stored file hash against the commit, tags it `revision-<id>`, reads that commit's report from the `conformance-reports` branch with the App's Contents permission and checks that the build identity it records matches the running binary, and then serves the snapshot; a missing report is not passed; pending, missing, failed or skipped is not passed (AD-13; FR-57)
5. **And** a `revision_served` instance event is written, and the served prompt's hash can be traced to the tagged commit (FR-57; CCR-45)
6. **And** until then, and whenever a revision fails, the last passed snapshot keeps serving
7. **And** while GitHub or CI is unreachable, publish is disabled with the reason and drafting continues; after a failed code commit, publish stays blocked until a code commit passes and deploys, and the Overview says so (D-7; AD-13; UX-DR15)
8. **And** the Revisions tab lists the history (author, time, content hash, checks, commit, status), append-only and exportable (FR-57; CCR-45)

### How each is read here

- **AC 1.** "For the operator's own repository": the manifest makes an App the operator's account owns, and the operator then installs it on the one repository; GitHub's flow has no field that names a repository. "Shows … once": the console's page shows it, from the one answer GitHub gives, and nothing keeps it (decision 1). That the operator stores it is the operator's act.
- **AC 2.** "The whole snapshot" is every stored file of the revision and its manifest. When the branch already holds exactly that snapshot there is nothing to commit, and the branch head is the revision's commit (decision 6).
- **AC 3.** `checking` is how the console shows the stored `publishing` (3-2:204). "With the reason" is read from the commit's status and is not stored (decision 7).
- **AC 4.** The conditions are all asked before the tag is made, so a tag is made only for a snapshot about to be served. The order differs from the sentence's; the set does not.
- **AC 5.** Epic 5 builds the served prompt. What is built here is the hash it will carry, the event that records it, and the tag whose message holds it.
- **AC 6.** Within one process the served snapshot is replaced only by a newer passed one. Across a restart and a deploy, delegated ruling 2.
- **AC 7.** "CI is unreachable" has no signal of its own: GitHub says only that a commit has no result. Publishing is disabled while the branch head has none, which is what an unreachable CI looks like. "The Overview says so": the publish state is a row of the Overview.
- **AC 8.** "Append-only" is 3.2's guard and unique key; this story shows that the new function keeps them. "Exportable" is a file the operator downloads.

## The design, as this story leaves it

```text
docs/decisions/CHANGESET-published-commit-2026-12-25.md   status line: APPLIED (task A0)
_bmad-output/planning-artifacts/architecture/…/ARCHITECTURE-SPINE.md   AD-10 and AD-13, by the changeset (task A0)
server/core/
  assembled.go       NEW: AssembledPromptHash
  snapshot.go        NEW, or 3.5's if it landed first: a reader per path, SnapshotProfile, CheckSnapshot; plus VerifySnapshot (files against manifest against identifier)
server/config/       three variables, their rules, the allow-list's new host
server/infra/github/
  doc.go             rewritten
  client.go          NEW: Client; the App's token; one request function; the error classes
  app.go             NEW: the manifest, the conversion
  repo.go            NEW: the branch head, statuses, the report, trees, blobs, commits, references, tags, compare
  githubtest/        NEW: a GitHub of the tests' own, over httptest, as storage/dbtest is for Postgres
server/storage/schema/sql/00NN_published_commit.sql   NEW: the next free number
server/storage/{schema,isolationgate,migrate}/   the pin and lists; the tenth function; the grants
server/storage/console/   five methods: the publishing rows, the history, a snapshot's files, the moves of status, whether served
server/app/
  publish.go         NEW: Publisher: State, Publish, Pass
  connect.go         NEW: Connector: Begin, Finish
  history.go         NEW: the Revisions tab's rows and the export
  served.go          3.2's ServedTheme becomes Served (or 3.5's Served gains the composed pack)
server/transport/console/console.go   six routes; form-action on the index alone
server/cmd/instance/   the client, the Publisher and its loop; the Overview's publish row; the logger's lists; the log scan
server/cmd/lexiconcheck/   the content row, active
server/cmd/seamcheck/      the route list + six, and its fixture
web/console/
  Revisions.svelte   NEW: publish, its state, the history, the export
  Connect.svelte     NEW: the App's flow
  Overview.svelte, tabs.ts, api.ts, copy.json, Console.svelte
server/transport/web/static/   rebuilt and committed
docs/setup-guide.md        "## Connect GitHub"; the bypass row; the operator's variables
README.md                  the Configuration table; the allow-list sentence
this file, sprint-status.yaml, deferred-work.md, the owner-queue file   the record
```

Nothing else changes: not the workflow or a CI job, not `ci/required-checks.tsv`, not the schedule, not the pack, not the member mux's routes. No `content/` directory is added to the template.

### Decisions

1. **The connect flow.** It lives in the Revisions tab, above publishing, while no App is configured.
   - **Begin.** `POST /v1/console/github/begin` takes `{"organisation": true|false}` and answers the form's address, the manifest as a JSON string and a `state`. The owner is the first half of `INSTANCE_GITHUB_REPOSITORY`; with that variable unset the answer is 409 `github_no_repository`, and the page says to set it. The page writes a form with the one field `manifest`, `method="post"`, and the state in the address, and the operator presses its button.
   - **The manifest:** `name` (the console's host, cut to the 34 characters GitHub allows; it must be unique across GitHub, and the operator can change it on GitHub's page), `url` the console's origin, `redirect_url` the console's index, `hook_attributes` with the console's origin and `active` false, `public` false, `default_permissions` `{"contents":"write","statuses":"read"}`, `default_events` empty. No other key.
   - **The state** is 128 random bits, held in memory under the operator's identifier and not the session's, so that signing in again does not lose it; for one hour, used once. A second Begin replaces it.
   - **The return.** GitHub sends the browser to the index with `code` and `state`. The page reads both, removes them from the address with `history.replaceState` before anything else, and posts them to `POST /v1/console/github/finish`. That request comes from the console's own page, so the Strict cookie goes with it. A signed-out operator is asked to sign in first, and the two values wait in the page's memory.
   - **Finish** compares the state in constant time, spends it, and calls the conversion. It answers the App's id, its slug's install address and the key; the webhook and client secrets are dropped as the answer is read. Nothing is stored or logged. The page shows the key in a read-only field with a copy control, says that it is shown once, names the two variables to set, and links to the installation page.
   - **The policy.** The index response alone carries `form-action https://github.com`; every other response keeps `'none'`. The other eight directives do not move.
   - **Cost:** an operator who closes the page before copying has an App with a key nobody holds: GitHub's page makes a new one, and the guide says so. The console's policy opens by one host on one response. The console sends `Referrer-Policy: no-referrer`, so the browser sends the form with `Origin: null`; whether GitHub's page accepts that is not documented and is the first of the waiting tests. If it does not, the index's referrer policy becomes `strict-origin`, one word on the same response.
   - **Rejected: GitHub's registration link with the settings in its address.** It needs no form and no change of policy, and it is not the manifest flow the criterion names; the operator would also have to make and download the key by hand.
   - **Rejected: sealing the key in Postgres.** AC 1 forbids it.

2. **The client.** `github.New(Settings) *Client`: the base address, the repository, the App's id, the parsed key, a clock. A concrete type (spine:88).
   - **The token.** A JWT, RS256, `iss` the App's id, `iat` sixty seconds back, `exp` nine minutes on (gh: "Generating a JSON Web Token": sixty seconds back is GitHub's own advice, and ten minutes the most). With it `GET /repos/{owner}/{repo}/installation`, then `POST /app/installations/{id}/access_tokens` with `repositories` naming the one repository and `permissions` naming the two, so the token is no wider than AD-13 even if the operator installed the App on everything or widened it. The token lives an hour, is held in memory and is replaced five minutes early.
   - **Every request** carries `Accept: application/vnd.github+json` (`…raw+json` for a blob or the report), `X-GitHub-Api-Version: 2026-03-10` and `User-Agent: mentor-instance`, which names no operator. Ten seconds each, one at a time, no proxy, no redirect followed, answers cut at 10 MiB.
   - **Three error classes and no more:** `ErrUnreachable` (no answer, a 5xx, a 429, a 403 that is a rate limit: `retry-after` present, `x-ratelimit-remaining` at 0, or a message that names one), `ErrRefused` (401, 403, 404, a redirect, and any answer that does not have its documented shape), `ErrMoved` (a reference that would not move). Each carries the call's fixed name and the status code; never an address, a body or a header.
   - **With no App configured there is no client.** The one call made before an App exists, the conversion of decision 1, is a function of its own that needs no credential and runs only when the operator finishes the flow.
   - **Cost:** some 500 lines against a published interface, with no library. A renamed repository answers with a redirect and reads as refused until the variable is changed.
   - **Rejected: a GitHub library.** One more dependency tree in the binary that holds the operator's keys, for some seventeen calls.
   - **Rejected: `git` over HTTPS.** The image has no `git` and no shell.

3. **Where the parts sit.** `app.Publisher` holds the client, the store, the snapshot check, the pack and `Served`, each given by `cmd/instance`. It has three entrances: `State()`, what the console shows, from memory; `Publish(ctx, operator, revision)`; and `Pass(ctx)`, one look at GitHub and the store. One mutex covers `Publish` and `Pass`. `app` declares the two or three methods it needs of the store as an unexported interface, so a test can fail one.

4. **Three variables.**
   - `INSTANCE_GITHUB_REPOSITORY`: `owner/name`. `INSTANCE_GITHUB_APP_ID`: digits. `INSTANCE_GITHUB_APP_PRIVATE_KEY`: the PEM text, RSA of at least 2048 bits, PKCS#1 or PKCS#8; a value with no newline and the two characters `\n` in it has them turned into newlines, since a `.env` or JSON paste carries it so. Railway takes a value of many lines (rw: "Variables").
   - The repository may stand alone, which is the state before the App exists. The id and the key come together or not at all, and need the repository; the missing one is named with `ErrMissing`, any bad one with `ErrInvalid`, never with its value.
   - `config` parses the key and holds the parsed form, so no struct holds the PEM text. `Config`'s own printing must not reach it: the log scan plants one.
   - `api.github.com` joins the allow-list when the App's id is set, **and when the repository alone is set**, since the conversion call is made then.
   - **Cost:** a wrong key stops the instance at start, as every bad value does, and on Railway that means a failed deploy until it is corrected.

5. **The migration.** The next free number on the day. In it:
   - `CREATE OR REPLACE FUNCTION revision_guard()`: 3.2's body, with these changes. The compared row leaves out `status` and `commit_sha`. On the arrows into `publishing` the new commit must be 40 lowercase hexadecimal characters; on `publishing` to `draft` it must be NULL; on every other arrow it must be what it was. A born row must have none. The messages stay fixed and quote no value.
   - `revision_commit_sha_bound`: a CHECK that `commit_sha` is NULL exactly when the status is `draft`, and otherwise 40 lowercase hexadecimal characters. Every row written before it is a draft with none.
   - `revision_was_served(p_revision_id text, p_prompt_hash text) RETURNS boolean`: `LANGUAGE sql`, `STABLE`, a definer with the search path from current, as the append functions are; whether an event of type `revision_served` has that version and that prompt hash. EXECUTE revoked from PUBLIC. A partial index on those two columns for that event type, so it does not read the whole log.
   - **The grants, in three places:** the console role gains UPDATE on `revision` and EXECUTE on `revision_was_served`. The UPDATE is at column level, on `status` and `commit_sha`, the first grant of that kind: the migrator's grant row gains an optional list of columns.
   - **With it:** the file's pin and name; the chain-shape test's functions, indexes and constraints; the isolation gate's expected functions (a tenth, with its signature and definer setting).
   - **The gate learns to name a column.** Its query for column privileges answers that a role holds a privilege on some column of a table, and not which (`isolationgate.go:286-290`), so a grant on `author` would look the same. It reads each column's own, and the matrix names `revision.status` and `revision.commit_sha`.
   - **Cost:** a change to a gate for two columns the trigger already holds. A grant on the whole table would need none, and would leave the trigger as the only guard.
   - **Rejected: the reason a revision failed, as a new column.** Decision 7.
   - A deployed instance reads `schema_behind` until the migrator has run, as after every migration.

6. **`Publish`, in order.** A refusal before step 8 changes nothing. A refusal at step 9 leaves the row `draft`, also for a revision that was `failed`: its last failure is then no longer shown.
   1. The lock is held and the instance is not stopping. The gate of decision 10 is read afresh from GitHub, not from memory.
   2. The revision named is the head draft, and its status is `draft` or `failed`; else `draft_moved`.
   3. No other revision is `publishing`, unless it is overdue (decision 7); else `revision_checking`.
   4. **The whole snapshot is checked.** `VerifySnapshot`: every file's bytes against its stored hash, the hashes against the rebuilt manifest, the manifest against the identifier; a fault here is the store's, 500, and is logged. `CheckSnapshot` under the snapshot's own profile with the pack's lexicon; findings answer 422 with 3.2's refusal shape, and no lexicon answers 503. `Compose` with the snapshot's overlays (Ruling 6).
   5. The branch head's commit and its root tree are read. If its `content` entry is already this snapshot (decision 7's comparison), that commit is the revision's: go to step 8 and skip step 9. If it is also the commit this revision already failed on, the answer is `rerun_needed`, with a link to the commit's checks: a second commit of the same bytes would show nothing new.
   6. One blob for each file and one for `content/manifest.json`; one tree of the whole of `content/`, made with no base; one root tree, based on the branch head's, whose single entry is that tree at `content`. So a file dropped from the snapshot is dropped from the branch, and nothing else can differ. The answer's root entries are compared with the branch head's all the same, and a difference outside `content` stops the publish.
   7. One commit: parent the branch head; the message `Publish revision ` and the identifier; no author and no committer, so GitHub fills in the App as both (gh: "Git commits"). The message is fixed but for the identifier and holds no skip directive.
   8. The store moves the row to `publishing` with the commit.
   9. The branch reference is moved, `force` false. If GitHub refuses, the row goes back to `draft` and the answer is `branch_moved` or `github_refused`. **If no answer came, the row stays**, and `Pass` finds out.
   - **The database before the reference** because the other order can lose a commit: a crash between them would leave the operator's branch with a commit no row names. This way a crash leaves a row whose commit is not on the branch, which `Pass` can see and undo.
   - The work is bounded at sixty seconds, does not end when the browser goes away, and ends when the instance stops.
   - **Cost:** two or three objects may be left in the repository by a publish that did not land; git drops them. Between steps 5 and 9 someone may merge: the reference then does not move, and the operator presses again.
   - **Rejected: the contents endpoint.** It makes one commit for each file.
   - **Rejected: retrying a moved branch by itself.** The new head is a commit the gate has not judged.

7. **How a commit is judged.** One function, `judge(revision, commit)`, used for a publish and for a start. It only reads. It answers *passed*, *failed* with a reason, or *waiting* with a reason.
   1. **The status.** `GET …/commits/{sha}/statuses`, a hundred at a time, for the first entry whose `context` is exactly `conformance`. None: waiting. Its creator must be `github-actions[bot]` of type `Bot`: another creator's newest entry is waiting, reason `status_not_ci`, and the search does not go past it. `pending`: waiting. `failure` or `error`: failed, the description as the reason. Any other word is waiting.
   2. **The build.** The 64 characters after the description's last `; build ` must equal this binary's identity; else waiting, `other_build`. A binary whose identity is `none` passes nothing.
   3. **The report.** `<commit>/report.json` on `conformance-reports`, at most 1 MiB, unknown keys allowed (Story 12.6 adds some): `schema` 1, `commit` this commit, `build_identity` this binary's, `state` `success`. Missing or different: waiting, `report_missing` or `report_differs`.
   4. **The files.** The commit's `content` tree, read recursively and not truncated: its paths are exactly the snapshot's and `manifest.json`; each entry a blob of mode `100644`; each blob's bytes fetched and their SHA-256 equal to the stored one, the manifest's to the revision identifier. A difference is failed, `commit_differs`.
   - **What follows a pass.** For a `publishing` or `failed` revision that is not the newest to pass, only the status moves, to `passed`: it is not tagged, no event is written and it is not served. For the newest, in this order: `Compose` (a refusal moves the status to `passed` and serves nothing new, with its reason); the tag of decision 8 (refused: waiting, `tag_refused`, and nothing moves); one transaction, in which the status moves to `passed` **unless it already is**, since the trigger refuses any update of a passed row, and last the `revision_served` event is appended, unless `revision_was_served` is already true; then the swap in memory.
   - **Which commits.** First the revision's own. If that does not pass, and its status names another build or this build has not served the revision, then the default branch from its head back to the revision's own commit and never past it, twenty commits at most, stopping at the first that passes. An older commit cannot be the evidence for a newer revision, even with the same files; the manifest, which holds the parent, would refuse it too. So a revision that failed on a runner's fault, and whose content a later code commit carried through a green run, passes on that commit. A revision fails only on its own commit, and its row keeps that commit; the tag's suffix names the other.
   - **The reason** for a failed or waiting revision is held in memory. After a restart it is found by judging the revision again, one failed row a pass, newest first; until then the row says it has not been read. For most it is the status's description; for `commit_differs`, whose status reads `success`, it is the judgement's own word. **Why not stored:** no column is the reason's, and `checks` is immutable and holds the write-time checks. That closes dw:238's remainder.
   - **`skipped`** (design:193): a failed revision whose report has a `skipped` result and no result other than `success` and `skipped` is labelled `skipped`, with the same reason. The stored word is `failed`.
   - **A failed revision that is still the head draft or the newest published is looked at again** once a minute. If a re-run makes it pass every step, `failed` to `publishing` to `passed` is written in the one transaction above; nothing is written before.
   - **Overdue.** The row holds no time of its publish, so the wait is counted in memory: from the publish, or from the first pass that sees the row after a restart, which starts the hour again. After sixty minutes the revision is overdue: the row says so, with the link to the commit's checks and how to run them again, and a newer draft may be published.
   - **Cost:** sixty minutes and twenty commits are this file's own figures. Bytes are fetched again for each judgement, at most the snapshot's size. A commit further back than twenty is not found: the operator then saves a change and publishes, since a passed revision cannot be published twice.
   - **Rejected: comparing git's object identifiers.** They are SHA-1, and AC 4 asks for the stored hash, which is SHA-256.

8. **The assembled prompt hash, the event and the tag.**
   - `core.AssembledPromptHash(contentHash, packHash, template, buildIdentity string) (string, error)`: SHA-256, in lowercase hex, over five lines each ending in a newline: `assembled-prompt 1`, `content ` and the content hash, `pack ` and the pack's hash, `template ` and the template version, for which every caller passes `PromptBlockVersions()`, `build ` and the build identity. A hash that is not 64 lowercase hexadecimal characters, or a template that is empty or holds a newline, is an error. It takes nothing a member has a part in (spine:168).
   - **The event:** `revision_served`, version the revision identifier, prompt hash the above, pack hash the pack's; no pseudonym, session or modality. One for each pair of revision and prompt hash; a restart of the same build writes none.
   - **The tag:** annotated, `revision-<id>` on the commit in the revision's row. For any other commit it passed on (Ruling 2), `revision-<id>-` and that commit's first twelve characters. The message is four lines: the prompt hash, the content hash, the pack hash, the build identity. A tag that exists and points at the same commit is taken as made; at another, refused.
   - **The trace** (AC 5): from a session's prompt hash to the event with that hash, to its revision, to the tag whose message holds the hash, to the commit. A test walks it.
   - **Cost:** the tag's message is fixed when it is made. A tag named `revision-<id>` that the operator deletes is made again only if the revision is judged again.

9. **What is served.** `Served` holds one value: the revision, its content hash, the assembled prompt hash, the colours, the profile (3.5) and the composed pack. It is replaced whole under one lock. `Current() (Snapshot, bool)` is the only way to a composed pack; false means nothing is served.
   - Before any snapshot is served `GET /v1/theme.css` answers the default theme, as 3.2 left it, and **no route may start a member session**. None is mounted today (`server/cmd/instance/console.go`, `overviewOf`); the rule is owed to Epic 5.
   - 2.6b has this story call `Compose` "with no overlays before any snapshot is served" (2-6b:550). With no snapshot there is no member turn to compose for, so the call is not made; the instance's own Overview goes on reading the verified pack.
   - `/readyz` does not ask whether a snapshot is served. A new instance has none, and Railway would never route to the console that makes the first.
   - **Which is served:** the newest `passed` revision in the history's order. An older one that passes late is recorded as passed and does not replace a newer.

10. **The loop and the gate.**
    - **The loop** is a goroutine of `cmd/instance`. With no App it asks GitHub nothing, and still serves what this build has served before. It runs `Pass` every 15 seconds while a revision is `publishing` and not overdue, and every 60 otherwise, so that a run that never reports does not spend GitHub's hourly allowance. It runs only while the lock is held, the schema is current and the pack verified. It stops with the maintenance loop, before the lock is released.
    - **`Pass`, in order:** serve the newest passed revision if `revision_was_served` says so and it is not the one served, which asks GitHub nothing; move back to `draft` each `publishing` row whose commit is not on the branch (`GET …/compare/{commit}...{branch}`: `ahead` or `identical` means it is); judge each `publishing` row that is on it, and the newest published if it `failed`; judge the newest passed revision if it is still not the one served; refresh the gate. A step that GitHub fails ends that step and not the pass.
    - **The gate** is why publishing is off, or nothing. The first that applies:

      | Word | When | The console says |
      |---|---|---|
      | `github_not_connected` | no App is configured | Connect GitHub to publish. Drafts are kept. |
      | `build_unknown` | the binary's identity is `none` | This build carries no identity, so no check can be matched to it. |
      | `github_unreachable` | `ErrUnreachable` | GitHub did not answer. Publishing is off until it does. Drafts are kept. |
      | `github_refused` | `ErrRefused` | GitHub refused the instance's App. Check that it is installed on this repository and that its key is current. |
      | `revision_checking` | a revision is `publishing` and not overdue | A revision is being checked. |
      | `code_checking` | the commit read has no result | The newest commit is still being checked. |
      | `code_failed` | the commit read failed, and its status names another build or none | The newest code commit failed its checks. Publishing is blocked until a code commit passes and deploys. |
      | `code_not_deployed` | the commit read passed, and its status names another build | The newest commit passed and is not running yet. |
      | `nothing_to_publish` | the head draft is `passed` or `publishing`, or there is none | There is no draft to publish. |

    - **"The commit read"** is the branch head, or, while the branch head is the commit of an overdue revision, its parent, and so on back. A publish changes no code, so the parent answers for the code; without this a run that never reports would block every later publish.
    - **A failed commit that names this build is not a failed code commit:** the code is what is running, and the failure is a content commit's. Publishing stays open, or the operator could never publish the correction.
    - **A failed commit that names no build** (the guard or the report failed) reads as `code_failed`. If it was only a runner's fault, running the checks again clears it, and the sentence's link leads there.
    - **Cost:** a merge of any file outside `content/`, a README line included, changes the identity and closes the gate until it deploys. The gate shown can be a minute old; `Publish` reads its own.

11. **CI's reading of `content/`.** 3.1's row becomes active in `lexiconcheck`. With no `content/` directory it prints `no published snapshot in this checkout` and passes: that is the template. With one: everything under it is a regular file and not a link; `manifest.json` is read, its canonical form rebuilt and compared; its list is exactly the files present, each hash right; then `CheckSnapshot` under `SnapshotProfile`. One finding exits 1; an unreadable file, a file no kind reads, or a missing manifest exits 2. The self-test plants one refused sentence and one wrong hash.
    - **Cost:** the row runs in CI only from Story 3.1's Group S, when the `lexicon` job exists. Before that no revision can be saved on a real instance either (fact 1).

12. **The routes, the wire and the log.** Six on the console, all Operator, all through `g.guard(`: `GET /v1/console/revisions`, `GET /v1/console/revisions/export`, `GET /v1/console/publish`, `POST /v1/console/publish`, `POST /v1/console/github/begin`, `POST /v1/console/github/finish`. Refusals are 3.2's shapes: 422 with findings, 409 with a word of decisions 6 and 10, 503 for no lexicon or GitHub unreachable. Every answer is `no-store`.
    - **Logged:** `revision published`, `revision passed`, `revision failed`, `revision served`, `github call failed`, `publish refused`; keys `revision`, `commit`, `call`, and the `status` and `reason` that exist. The reason is always a word of this file and never GitHub's text. **Never logged:** the key, a JWT, a token, the code, the state, an address with a query, a description. The log scan plants each.
    - **GitHub's description is shown, so it is treated as text:** cut at 140 characters, control characters dropped, rendered as a text node.

13. **The guide and the README.** A section `## Connect GitHub`, after "What a deploy does" and so outside the walk's five pinned headings: set `INSTANCE_GITHUB_REPOSITORY`; make the App from the console; copy the key into the variable, sealed if the operator wishes (rw: "Variables"); install it on the one repository; add it to the ruleset's bypass list with "Always allow"; if a ruleset covers tags, add it there too; publish; replace the key; what to do when a revision waits or fails, and when a failed content commit lies under a code commit (Traps). The bypass row of "Protect your default branch" reads "empty until you connect GitHub; then the App you made, and nothing else", with what that costs: the App may push past the pull request rule to any path, the guard turns such a push red, and Wait for CI keeps it from deploying. The guide says once that GitHub's push rulesets can hold the App to `content/` at the push itself on plans that have them (3-3:717), and that nobody has yet tried the two together.

14. **The Revisions tab.** At the top the gate's sentence or the button "publish", with the head draft's time and its checks; under it the revision being checked, with the link to its commit. Then the history, newest first, two hundred rows and a count of the rest: author (`operator`, or `setup agent`), time, the first twelve characters of the content hash with the whole in the row's detail, the checks with their results, the commit as a link, the status label with its reason. The served one is marked `served`. The tab asks again every fifteen seconds while one is `checking` and is visible, and not otherwise.
    - **The export** is one JSON file, `revisions.json`: `{"schema":1,"revisions":[…]}`, oldest first, each with the row's nine columns under the schedule's names and `files`, the path and hash of each. It is streamed. It holds no file's bytes: a published revision's are in the repository at its commit. **Cost:** a draft's words are not in the export.
    - Copy is in `web/console/copy.json`; the statuses are text only (design:193). The Overview gains one row, "Publishing": the gate's sentence, or that a draft is ready to publish, and which revision is served or that none is.

### The tests

Every GitHub test runs against `githubtest`, which keeps blobs, trees, commits, references, statuses and tags in memory, answers in GitHub's documented shapes, checks the JWT's signature and claims, refuses a call the token's permissions do not cover, and can be told to stop answering at a named call. No test calls GitHub.

| Test | Where | Holds |
|---|---|---|
| `TestTheAssembledPromptHash` | core | a fixed vector; each of the four parts moves it; a malformed part is an error |
| `TestVerifySnapshot` | core | a changed byte, a changed hash, a file added, a file missing, another parent |
| `TestCheckSnapshotReadsEveryKind` | core | each registered path has a reader; an unknown path is refused (if 3.5 landed, its `TestCheckSnapshotReadsEveryFile` is this test: extend it) |
| `TestTheGitHubVariables` | config | each alone and in pairs; the PEM with newlines and with `\n`; a short key; a public key; the error names no value; the allow-list with and without |
| `TestTheAppToken` | infra/github | the claims' times against a set clock; the narrowed request; replaced five minutes early |
| `TestTheErrorClasses` | infra/github | each status code and a cut connection; no error text holds the address, the body or the token |
| `TestNoRedirectIsFollowed` | infra/github | the second host is never called |
| `TestTheGuardLetsTheCommitChangeOnlyWithTheStatus` | storage/schema | every pair of statuses with a commit set, changed, cleared; every other column refused, alone and together with an allowed arrow; DELETE and TRUNCATE still refused |
| `TestRevisionWasServed` | storage/schema | true for the pair, false for either half; the answer is a boolean and no row of the log. That no other role may call it, and that the console role still cannot read the log, is `TestTheConsoleRoleMovesOnlyStatusAndCommit`'s (corrected at the code review) |
| `TestTheGateNamesTheColumn` | storage/isolationgate | a grant on `revision.author` turns the gate red and names it; the two expected ones do not |
| `TestTheConsoleRoleMovesOnlyStatusAndCommit` | storage/migrate | an UPDATE of `author` as the console role is refused by privilege |
| `TestPublishCommitsTheWholeSnapshot` | app | one commit, its parent the head, the diff only under `content/`, a dropped file gone, the bytes as stored, no skip directive |
| `TestPublishRefuses` | app | each word of decision 10 and of decision 6's steps 1 to 5, a finding (422), no lexicon (503) and a stored byte that does not match (500); no object is made and no row moves. And what must stay open: a failed head that names this build, and a head whose revision is overdue. Step 9's `branch_moved` and a refused move are `TestAPublishThatDoesNotLand`'s, and `not_ready` and `stopping` are `TestACopyWithoutTheLockPublishesNothing`'s (corrected at the code review) |
| `TestAPublishThatDoesNotLand` | app | another commit landed between steps 5 and 9, and still there afterwards; no answer from the move, landed and not landed; a stop between steps 8 and 9 |
| `TestOnlyAPassedCommitIsServed` | app | each condition of decision 7 broken by itself, with the older snapshot still served; `none` planted in the binary, the status and the report together |
| `TestTheStatusIsReadStrictly` | app | another context, another creator, a newer pending over a success, a success on the second page |
| `TestAPassWritesTheTagTheEventAndTheStatus` | app | the order; the transaction whole or not at all; a second pass writes nothing |
| `TestTheServedPromptTracesToTheTag` | app | from the hash to the commit, by AC 5's walk |
| `TestARestartServesWithoutGitHub` | app | same build: served with GitHub silent, also with another revision `publishing`. Another build: nothing until it answers |
| `TestACodeDeployCarriesTheSnapshot` | app | a revision already `passed` is served by the code commit: tagged with its suffix, its row untouched, one event |
| `TestAReRun` | app | the same files saved back as a new revision wait for their own commit's run; failed then passed is served; passed then failed changes nothing; an older revision that passes late is `passed`, with no tag, no event and not served; a failed revision passes on a later code commit |
| `TestAnOverlayThePackRefuses` | app | at publish: refused before a commit. At start: nothing served, and the fault shown on the newest passed row alone. Readiness is not the publisher's to change, so no test asks `/readyz` (corrected at the code review) |
| `TestTheConnectFlow` | transport/console, app | the manifest's exact keys; a state wrong, stale, used; a new session of the same operator is accepted; the key in the one answer and in no log line or later answer |
| `TestTheIndexAloneMayPostToGitHub` | transport/console | the policy of every route |
| `TestTheLoopStopsBeforeTheLock` | cmd/instance | the order of the stop, with a GitHub call hung (corrected at the code review) |
| `TestTheLoopIsWaitedFor` | cmd/instance | a publish in hand ends unconfirmed at the stop, the loop ends with the instance, and GitHub is asked nothing after (the develop step's test, named here at the code review) |
| `TestAnUnconnectedInstanceCallsNobody` | cmd/instance | several passes of the loop with no App: no request to the fake |
| `TestLogScanPath7GitHub` | cmd/instance | the plants of decision 12 |
| `TestTheContentRow` | cmd/lexiconcheck | absent, whole, and each fault of decision 11 with its exit status |
| `TestWhatTheRevisionsTabIsTold` | app, transport/console | `checking` for `publishing`; `passed`; `failed` and `skipped` each with a reason; an overdue wait; a reason not yet read after a restart; the served mark |
| `TestTheExport` | transport/console, app | the shape, the order, every row, no bytes; a reader that fails is told of in words that hold nothing of what it said (the last added at the code review) |
| `TestACopyWithoutTheLockPassesNothing` | app | a pass that loses the lock while GitHub is asked writes no tag, no status and no event, puts no publish back and moves none to `failed`; the copy that holds the lock does, on its own pass (added at the code review) |

**By hand, in the develop step:** a browser walk of the connect page, a publish, `checking`, `passed`, `failed`, a blocked gate and the export, on a local stack against `githubtest`, signed in with test values only, at 320, 768 and 1280 pixels and with the keyboard alone.

## Settled by the record

- One checked write path: publishing stores no new content and calls no second set of rules (spine:163-165).
- The instance is one process under one lock, so one mutex is enough (2.2's lifetime lock).
- An event is appended last in a short READ COMMITTED transaction, under the log's advisory lock.
- An error on the wire is one code (spine:279), and no secret, token or code is ever logged (spine:271).
- Status labels are text only, with no colour (design:193).

## Earlier instructions this story does not follow

- **"report not ready, with the refusal as the reason"** (2-6b:552): delegated ruling 6.
- **`Compose` "with no overlays before any snapshot is served"** (2-6b:550): decision 9.
- **The seed refusal in the write path** (dw:103; 3-2:674): delegated ruling 5.
- **The combined status endpoint** of the archived version review: Story 1.6 already departed from it (1-6:763).
- **AC 4's order of steps:** the tag comes after the report is read and not before.

## Tasks / Subtasks

### Preconditions

- [x] **P1.** Stories 3.1 (its first pull request), 3.2 and 3.3 are on `main`. If one is not, stop: this story is blocked by it. Read what each built against fact 1's list, and write every difference in the Completion Notes before Group A.
- [x] **P2.** Whether 3.5 is on `main` (it brings `core/snapshot.go` and `Served`), and whether 3.1's Group S is. Use what is there; build the rest.
- [x] **P3.** The numbers on the day: console routes, the seam list, migrations, the isolation gate's functions, required checks. Every "17", "tenth" and "00NN" here is to be read from the tree.
- [x] **P4.** Read the GitHub pages under References once more for the shapes `githubtest` answers in. If one has changed, the page wins, and the change is written down.

### Working rules

- One group at a time; the tree is green at the end of each: `go build ./...`, `go vet ./...`, `go test ./...`, the seam check, the isolation and schema gates, `npm run check` and a fresh web build where the web moved.
- A test that needs Postgres uses `storage/dbtest`. Keys for tests are made at run time and never written in a file.
- No session registers an App, changes a repository's settings or publishes to a real repository. Those are the owner's, and are in the queue.

### Group A0: the changeset (delegated rulings 1 and 2)

- [x] **A0.1** Run the "before" counts of `docs/decisions/CHANGESET-published-commit-2026-12-25.md`, make its two edits, run the "after" counts, and set its status line as it says.

### Group A: `core` and `config` (AC 1, 4, 5)

- [x] **A1.** `AssembledPromptHash`. **A2.** `VerifySnapshot`; `CheckSnapshot` and its readers unless 3.5 brought them. **A3.** The three variables, the allow-list, the README's table.

### Group B: the schema and the store (AC 3, 5, 8)

- [x] **B1.** The migration, its pin and the chain-shape lists. 3.2's `TestRevisionRowsAreImmutableExceptStatus` moves `draft` to `publishing` with no commit, which is now refused: it sets one, and its name and comment say what is now true. **B2.** The isolation gate and the grants, in three places, with a plant for each new privilege. **B3.** The store's five methods; the move to `passed` and the event in one transaction, the append last.

### Group C: the client (AC 1, 2, 4)

- [x] **C1.** `githubtest`. **C2.** The token and the request function. **C3.** The repository's calls. **C4.** The manifest and the conversion. **C5.** `doc.go`.

### Group D: publishing (AC 2, 3, 7)

- [x] **D1.** The gate. **D2.** `Publish`. **D3.** The settling of a publish that did not land.

### Group E: judging and serving (AC 4, 5, 6)

- [x] **E1.** `judge`. **E2.** The tag and the event. **E3.** `Served` and what a start serves. **E4.** The re-run and the late pass. **E5.** The loop, its place in the ordered stop, and its log lines.

### Group F: the console (AC 1, 3, 7, 8)

- [x] **F1.** The six routes, the seam list, the index's policy. **F2.** `Connect.svelte`. **F3.** `Revisions.svelte` and the export. **F4.** The Overview's row. **F5.** The static build.

### Group G: CI, the guide and proofs (AC 4, 7)

- [x] **G1.** `lexiconcheck`'s content row. **G2.** The guide and its tests. **G3.** The mutation table, each row run and its red written down. **G4.** The browser walk.

### Group H: the record

- [x] **H1.** `deferred-work.md`: dw:103 stays open with this story's reading; dw:161 and dw:358 closed; dw:238's remainder closed; dw:396 narrowed to code pushes, which the App does not make. **H2.** 3.1's sources table row, if the file is the record of it. **H3.** The owner-queue file. **H4.** The sprint row, `review`. The develop step does not merge.

### Review Findings

Code review, 25 December 2026, on `claude-fable-5-1`: three reviewers in parallel (Blind Hunter 10, Edge Case Hunter 6, Acceptance Auditor 8), 24 findings, 23 after one merge, each read against the code by the reviewer before it was rated: 10 patched, 1 deferred, 12 dismissed. The record of the review is under "Dev Agent Record".

- [x] [Review][Patch] An export cut short by its reader logged the writer's own error, which names the peer's address [server/app/history.go:164] — `ErrExportCut` stands in for whatever the writer said; `TestTheExport` holds it.
- [x] [Review][Patch] `Pass` wrote to the store and to GitHub without asking whether this copy still holds the lock, where `Publish` asks twice [server/app/pass.go:300] — `mayWrite` before the tag, before the move back to `draft` and before the move to `failed`; `TestACopyWithoutTheLockPassesNothing` holds it.
- [x] [Review][Patch] The tests table named four tests for content that lives in others, and the record left out words and readings the code adds [this file] — corrected in the table and under "Where the code departs from this file".
- [x] [Review][Defer] GitHub calls in one pass are bounded only by the design's figures, and grow with the `publishing` rows that never settle and the commits after each [server/app/pass.go:232] — deferred: a design figure for the owner, in `deferred-work.md`.

## Guards made to fail on purpose — the mutation table

Each is broken in the code, seen red by the test named, and put back.

| # | The change | Red in |
|---|---|---|
| 1 | `judge` takes the newest status of any context | `TestTheStatusIsReadStrictly` |
| 2 | `judge` does not read the creator | the same |
| 3 | `judge` skips a pending entry to an older success | the same |
| 4 | the description's identity is not compared | `TestOnlyAPassedCommitIsServed` |
| 5 | a missing report is let through | the same |
| 6 | the report's commit is not compared | the same |
| 7 | a file under `content/` that the snapshot does not have is ignored | the same |
| 8 | a blob's hash is not compared | the same |
| 9 | a link or an executable file is let through | the same |
| 10 | an identity of `none` equals a description of `none` | the same |
| 11 | the content tree is made on the old one, so a dropped file stays | `TestPublishCommitsTheWholeSnapshot` |
| 12 | the reference is moved with `force` | `TestAPublishThatDoesNotLand` |
| 13 | the row moves after the reference | the same |
| 14 | a move with no answer puts the row back to `draft` | the same |
| 15 | the gate treats every failed branch head as code | `TestPublishRefuses` |
| 16 | the gate ignores a head that names another build | the same |
| 17 | the whole-snapshot check is left out of `Publish` | the same |
| 18 | `failed` is written over the served snapshot in memory | `TestOnlyAPassedCommitIsServed` |
| 19 | an older revision that passes late is served | `TestAReRun` |
| 20 | a new build serves on the old build's event | `TestARestartServesWithoutGitHub` |
| 21 | the event is appended before the status moves, in its own transaction | `TestAPassWritesTheTagTheEventAndTheStatus` |
| 22 | the prompt hash leaves out the build | `TestTheAssembledPromptHash` |
| 23 | the trigger lets the commit change on `publishing` to `passed` | `TestTheGuardLetsTheCommitChangeOnlyWithTheStatus` |
| 24 | the trigger lets `author` change with the status | the same |
| 25 | the console role is granted UPDATE on `revision.author` as well | `TestTheGateNamesTheColumn` |
| 26 | `form-action` opens on every response | `TestTheIndexAloneMayPostToGitHub` |
| 27 | the state is not spent | `TestTheConnectFlow` |
| 28 | the manifest asks for a third permission | the same |
| 29 | the client's error wraps the response body | `TestTheErrorClasses` |
| 30 | the key is logged at start | `TestLogScanPath7GitHub` |
| 31 | `Pass` builds a client when no App is configured | `TestAnUnconnectedInstanceCallsNobody` |
| 32 | the loop is not waited for at the stop | `TestTheLoopStopsBeforeTheLock` |
| 33 | the content row passes a `content/` with no manifest | `TestTheContentRow` |
| 34 | a passed revision's status is moved again on a new build | `TestACodeDeployCarriesTheSnapshot` |
| 35 | the gate reads the overdue commit itself and not its parent | `TestPublishRefuses` |
| 36 | a revision that passes late is given an event | `TestAReRun` |
| 37 | the search along the branch goes past the revision's own commit, and the manifest is not compared | `TestAReRun` |
| 38 | `Publish` does not ask at the start whether this copy holds the lock | `TestACopyWithoutTheLockPublishesNothing` |
| 39 | it does not ask again before the row moves | the same |
| 40 | a publish that GitHub refuses leaves the gate open | `TestARefusedPublishClosesTheGate` |
| 41 | the fault of one revision is shown on another | `TestAnOverlayThePackRefuses` |
| 42 | `Pass` writes without asking whether this copy may still write: before the tag, before the move back to `draft`, before the move to `failed` (three edits, each a row of the review's script) | `TestACopyWithoutTheLockPassesNothing` |
| 43 | the export passes the writer's own error on | `TestTheExport` |

## Dev Notes

### Traps

- **A failed content commit under a code commit.** The code commit carries the bad `content/`, so its run fails too, and it reads as a failed code commit: publishing is blocked, and no code commit can pass until `content/` is right. The way out is a code commit that also puts `content/` back to the last passed tag's. The guide says so. It should be rare: the write path runs the checks CI runs.
- **The branch head is not always the commit that is running.** Between a merge and its deploy they differ. Compare identities, never commits.
- **A tag is not a commit.** An annotated tag's reference points at a tag object; follow it once before comparing.
- **GitHub writes `[bot]` as part of the login.** Compare the whole string, and the type as well.
- **`base_tree` and an entry of type `tree`.** Entries given "will overwrite items from `base_tree` with the same `path`" (gh: "Git trees"); the mode of a directory is `040000`, with its leading zero.
- **The key is a value of many lines in a table of trimmed values.** `config` trims the ends only. `pem.Decode` does not need the last newline.
- **No example of a key is written whole** in a test, a fixture or the guide: the secret scan reads the tree.
- **A 404 from GitHub can mean "not installed", "not permitted" or "not there".** For the report it means missing; for the installation it means refused. The caller decides, not the client.
- **`content/manifest.json` is not a stored file.** It is made from the row. A stored path that would collide is impossible while kinds own their paths; `VerifySnapshot` refuses one all the same.
- **Two stylesheets.** `GET /v1/theme.css` is the member surfaces' and changes at the moment of serving; `GET /v1/console/theme.css` is the head draft's and does not (3.2's decision 12).
- **The page keeps the key in memory only.** No browser storage; leaving the page loses it, and the page says so before the operator leaves.
- **The assembled hash's template line** moves when Story 3.1 or a later one changes a prompt text's version. The fixed vector passes its own template string and does not call `PromptBlockVersions()`.

### Testing standards

Go tests only, beside the code; table-driven where there are more than two cases; Postgres through `storage/dbtest`, on the version CI runs. A test that waits uses a set clock and never sleeps. There is no JavaScript test runner: the web is held by `npm run check`, the static-build comparison and the walk. A new test in a required job is one `testran` can see.

### References

- The changeset: `docs/decisions/CHANGESET-published-commit-2026-12-25.md`.
- The spine: AD-1 (the graph), AD-4 (:100), AD-10 (:135-146), AD-11, AD-13 (:160-169), AD-20, AD-21; the Consistency Conventions (:271-281).
- The epics: Story 3.4 (:845-862), Story 3.3 (:828-843), Story 3.2 (:820-823), 5.5 (:1165), 12.6 (:2134-2139), FR-57 (:133), UX-DR15 (:246). The requirement: CCR-45 (ccr:415-423).
- The UX: the Revisions row and the write pattern (ux:153-179); the status label (design:193).
- GitHub's documentation, read 24 and 25 December 2026: "Registering a GitHub App"; "Registering a GitHub App from a manifest"; "Generating a JSON Web Token (JWT) for a GitHub App"; "Generating an installation access token for a GitHub App"; "Managing private keys for GitHub Apps"; "Choosing permissions for a GitHub App"; "Permissions required for GitHub Apps"; the REST pages for GitHub Apps, commit statuses, and Git blobs, trees, commits and references; "Best practices for using the REST API"; "Rate limits for the REST API" (5,000 requests an hour for an installation); "Creating rulesets for a repository".
- Railway's documentation, read 25 December 2026: "Variables" (sealed and multiline); "Healthchecks".

## Owed to later stories

- **Story 3.5.** If it lands second: `Served` holds the profile beside the colours; `CheckSnapshot` and `SnapshotProfile` are here and are extended.
- **Story 3.8.** The snapshot's overlays reach `Compose` at publish and at serving, where today the list is empty. An overlay file with no reader is refused at publish.
- **Every story that adds an operator kind** gives its path a reader, or a snapshot that holds it cannot be published.
- **Epic 4 and Epic 5.** A member route asks `Served.Current()` and refuses when it is false. Story 5.5 records the snapshot's assembled prompt hash in `session_start`. A session keeps the snapshot it began with, or says why not.
- **Epic 10.** How a shell takes the served colours stays with 10.1 and 10.4.
- **Story 11.3 and 11.4.** The setup agent walks the connect flow through the console's API; the key is never in the agent's transcript, so that step is the operator's own.
- **Story 12.6.** The report keeps its place, `schema`, `commit`, `build_identity` and `state`. Its assembled prompt hash is `core.AssembledPromptHash`. The Overview's headline is that story's.
- **No story yet: the seed refusal at draft time** (dw:103), and the Actions cache that a refused push's other jobs can write (3.3's queue).

## Dev Agent Record

### Agent Model Used

`claude-opus-5-6`, one unattended session, with two read-only agents on the cheaper model for the validation round.

### Debug Log References

**What the preconditions found** (25 December 2026, `main` at 351af78).

- **P1.** Holds. 3.1's first pull request, 3.2 and 3.3 are on `main`. What each built is what fact 1 lists, with one difference: the instance gave the member transport a literal `ServedTheme` and kept no handle to it. `ServedTheme` is replaced by `app.Served`, which the publisher holds and the stylesheet reads.
- **P2.** Story 3.5 is not on `main`, so `core/snapshot.go` and `Served` were built here. 3.1's Group S is not there either, so on a real instance every save still answers 503 and there is nothing to publish.
- **P3.** Before: 17 console routes, 25 patterns on the seam list, migrations to 0005, nine functions in the isolation gate, 14 required checks. After: 23, 31, 0006 (0007 once `main` was merged: Story 3.5's 0006 had landed first), ten, and 14.
- **P4.** GitHub's pages were read again on 25 December 2026. Their shapes are as this file has them.

**The mutation table (task G3).** One script: each row's edit made, the named test run, the files restored byte for byte. All 41 rows are red in the test they name. In the first run 10, 18, 32 and 37 stayed green and 8 did not compile. For 10, 32 and 37 the tests were too weak and were strengthened; 18's edit was mended by the same pass, so the edit now stops the mending too; 8's edit was corrected. Rows 38 to 41 hold what the validation round found; 38 stayed green once, and its test was strengthened. After the validation fixes, rows 11, 13 to 20, 30 to 32 and 35 to 37 were run again, all red; the others' code had not changed. The tree's hash was the same before and after.

**The local checks,** on `main` merged in at c6d264d and the code at 1028d9d.

| Check | Result |
|---|---|
| `gofmt -l .`; `go build ./...`; `go vet ./...`; `go vet -tags egressplant ./cmd/instance` | nothing listed; each exit 0 |
| `go test -race -count=1 ./...` with the database required | three runs, the first two before the one test was mended. First: `TestOneCopyBecomesReadyWhenTheSchemaIsApplied` failed (below). Second: `TestARunningInstanceServesWhatPassed` failed (below). Third, after its mend: 36 packages, all pass |
| the seam check; the schema gate; the isolation gate; the protocol check; `voice_v1.py` | 19 of 19; 24 tables and 124 columns; grants as expected; agree; exit 0 |
| `npm run check`; the build copied into the server | no error, no warning; the copy unchanged |
| the boundary gate and denyscan, on the tree and over the branch's commits | no hit, exit 0 |
| the scan for the archive's forms, over each commit's files and message | exit 0 naming the plant alone; exit 1 without it |
| the deploy check, from a clean worktree at 1028d9d, on Postgres 18 | "deploy check passed: migrated, ready, console served, nothing reached outside; planted calls caught: 3 of 3" |

`lexiconcheck` on the tree exits 2, as on `main`, until the owner signs the lists; its content row is held by `TestTheContentRow`. The iOS and Android jobs run only in CI.

- **The first failure is an old one.** The test waits a fixed half second, is noted by Story 3.2 in `deferred-work.md`, and passed six times in six alone.
- **The second was this story's test, and not the instance.** The test made its pack twice, and the fixture signs the second it is made in. A run that crossed a second restarted on another pack, which this build has not served, so it rightly served nothing without GitHub. The test now keeps one pack: 60 runs of 60 pass under the load where at least 12 of 48 had failed.
- **The forms scan was done in two folders,** one with the plant and one that never held it, in place of one folder with the plant deleted: a command that removed a folder named by a variable was refused, and was not tried another way.

**The walk (task G4).** Headless Chrome on a local instance's own routes, with `githubtest` for GitHub, a stand-in door and test values.

| Step | What was seen |
|---|---|
| No repository named; a repository and no App | the sentence and the variable's name; the question "a person or an organisation" |
| The form, prepared for an organisation | the organisation's address on github.com, and the manifest with two permissions |
| The return, signed out and then signed in | the address cleaned to `#revisions`; after sign-in, the key, once, in a field that cannot be typed in |
| The key | kept over a change of tab; gone after a reload and after sign-out; the browser's storage empty throughout |
| A wrong state | refused, with what to do |
| The gate: head with no result, failed code commit, GitHub silent, no draft | each its own sentence beside a disabled button |
| A publish | `checking`; `overdue` after the hour; then `passed` and `served`, by the tab's own asking |
| A failed one, one with the same content again, a skipped one | the reason; "run the checks again"; the reason |
| Details and the export | the hash, commit and checks; the file downloaded |
| The Overview | "not connected", and later the revision served |
| The keyboard alone | reaches "publish", and Enter publishes; after the validation fixes the focus goes to the answer, and to "Make the App on GitHub" after the form is prepared |
| 320, 768 and 1280 pixels wide | no sideways scroll. The key screen was 5 pixels too wide at 320, and was mended |

The browser's console held two 409 lines, both asked for. While the clock was moved on an hour the gate read "GitHub refused the App": the stand-in ages its tokens by its own clock, so this is the walk's doing.

**The validation round.** One, by two read-only agents, over 1536e6a: publishing, judging, the store and the migration; and the client, the connect flow, the routes, the screens and the guide. Three faults were outright wrong: a copy that does not hold the lock could publish (decision 6, step 1); one revision's fault was shown on every passed row not served; and the guide's recovery from a failed content commit, by a pull request of content alone, would have deployed nothing. Smaller ones: the gate stayed open after GitHub refused a publish; the tab could stop asking too soon; no sentence for an App already connected; the focus, and status regions hidden while empty; a stale sentence in "Watch paths". All were mended in 6be6929. **No independent agent re-checked the fixes.** New tests, rows 38 to 41 and a short second walk hold them.

### Completion Notes List

**What was built.** An operator makes the GitHub App from the console, sees its key once, and publishes the head draft as one commit to `content/`. The instance watches that commit's status, checks the report, the build and every file, tags it, writes `revision_served`, and only then serves it. A restart of the same build serves again without GitHub. A new build waits for a commit that carries the snapshot and passed with it. The Revisions tab holds the connection, the button, the history and the export, and the Overview says where publishing stands.

**Nothing was tried against GitHub itself.** Every call was made to `githubtest`, which answers in the shapes GitHub's pages give. What only GitHub can show is in the owner-queue file: that it takes the form, that two permissions are enough for the tag, what an App's push looks like to the guard, and that a publish deploys nothing.

**Where the code departs from this file, or says more than it.**

- `State` reads the store each time and takes only GitHub's part from memory.
- Words beyond decisions 6 and 10: `not_read_yet`, `not_ready`, `overlay_refused`, `colours_refused`, `profile_refused` (from the merge of Story 3.5), `snapshot_damaged`, `stopping`, `not_landed`, `github_connected`, `conversion_refused`, `state_refused`. Reasons beyond decision 7: `status_pending`, `not_read`, `checks_failed`. Each that reaches a screen has its sentence in `copy.json`.
- Log messages beyond decision 12's six: `revision not served`, `publish failed`, `publish pass failed`, `export cut short`.
- `Publish` takes no operator argument: the revision's author is the draft's, and no field holds a publisher. The state of the connect flow is only in the address and in memory. Beginning is refused while an App is configured.
- An export that is cut short ends the connection, so a short file is not kept as a whole one. The access log also calls that `handler panicked`.
- The default branch is read from the repository's own endpoint, which needs the metadata read GitHub adds by itself.
- A 401 makes the client forget its token. A 404 from the comparison is confirmed against the repository before a row is put back to `draft`.
- The publish button is shown disabled beside the gate's sentence (UX-DR15). The tab is one column of rows with details, not a list and a detail, and its three placeholder rows of copy were removed. It asks once more after `checking` ends.
- The ordered stop has one more step, `publishing_stopped`. `options.looped` is a test's own hook.
- Found at the code review and recorded here: the reason `no_status` as well; the transport's own three errors, `not_published` (500), `not_begun` and `not_finished` (503); the build identity must end the description, which is stricter than decision 7's "after the last `; build `" and is what CI writes; the description shown to the operator has its `; build ` suffix removed as well as being cut; the tag's four lines are labelled `assembled-prompt`, `content`, `pack` and `build`.
- Added at the code review: `app.ErrExportCut`, what `Export` returns when its reader stops taking it, in place of the writer's own error; and `Pass` asks `Ready` before each of its three writes, as `Publish` does.

**Outside this repository.** One line was added to the spine's `.memlog.md` in the archive, as Story 3.2 did: commit `ee7bf14` on its `main`, not pushed (act 6 of the owner-queue file).

### File List

**Added (37)**

- `server/app/connect.go`
- `server/app/history.go`
- `server/app/judge.go`
- `server/app/pass.go`
- `server/app/publish.go`
- `server/app/publish_test.go`
- `server/cmd/instance/publish.go`
- `server/cmd/instance/publish_test.go`
- `server/cmd/lexiconcheck/content.go`
- `server/cmd/lexiconcheck/content_test.go`
- `server/config/github_test.go`
- `server/core/assembled.go`
- `server/core/snapshot.go`
- `server/core/snapshot_test.go`
- `server/infra/github/app.go`
- `server/infra/github/client.go`
- `server/infra/github/github_test.go`
- `server/infra/github/githubtest/githubtest.go`
- `server/infra/github/repo.go`
- `server/storage/console/publish.go`
- `server/storage/console/publish_test.go`
- `server/storage/isolationgate/column_test.go`
- `server/storage/migrate/console_test.go`
- `server/storage/schema/published_test.go`
- `server/storage/schema/sql/0007_published_commit.sql` (0006 until `main` was merged)
- `server/transport/console/publish.go`
- `server/transport/console/publish_test.go`
- `server/transport/web/static/assets/app-DKVMrBe2.js`
- `server/transport/web/static/assets/console-BYNjR8Rw.js`
- `server/transport/web/static/assets/console-CIf6IXyu.css`
- `server/transport/web/static/assets/disclose-version-DL_84oEr.js`
- `server/transport/web/static/assets/embed-tUzco9sW.js`
- `server/transport/web/static/assets/legacy-Cwl9A2NV.js`
- `web/console/Connect.svelte`
- `web/console/Revisions.svelte`
- `web/console/connection.svelte.ts`
- `web/console/words.ts`

**Changed (49)**

- `README.md`
- `_bmad-output/implementation-artifacts/3-1-the-lexicon-and-claims-checks.md`
- `_bmad-output/implementation-artifacts/3-4-publish-and-serve-only-a-passed-snapshot.md`
- `_bmad-output/implementation-artifacts/deferred-work.md`
- `_bmad-output/implementation-artifacts/owner-queue/3-4-publish-and-serve-only-a-passed-snapshot.md`
- `_bmad-output/implementation-artifacts/sprint-status.yaml`
- `_bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md`
- `docs/decisions/CHANGESET-published-commit-2026-12-25.md`
- `docs/setup-guide.md`
- `server/app/served.go`
- `server/app/write_test.go`
- `server/cmd/deploysmoke/guide_test.go`
- `server/cmd/instance/business_test.go`
- `server/cmd/instance/console.go`
- `server/cmd/instance/console_test.go`
- `server/cmd/instance/instance_test.go`
- `server/cmd/instance/logger.go`
- `server/cmd/instance/main.go`
- `server/cmd/instance/stop_test.go`
- `server/cmd/lexiconcheck/check_test.go`
- `server/cmd/lexiconcheck/main.go`
- `server/cmd/seamcheck/layout.go`
- `server/cmd/seamcheck/seamcheck_test.go`
- `server/config/config.go`
- `server/core/manifest.go`
- `server/infra/github/doc.go`
- `server/storage/console/console.go`
- `server/storage/isolationgate/isolationgate.go`
- `server/storage/isolationgate/read_test.go`
- `server/storage/isolationgate/revision_test.go`
- `server/storage/migrate/migrate.go`
- `server/storage/migrate/migrate_test.go`
- `server/storage/schema/pins_test.go`
- `server/storage/schema/revision_test.go`
- `server/storage/schema/schema_test.go`
- `server/storage/schema/version_test.go`
- `server/transport/console/console.go`
- `server/transport/console/console_test.go`
- `server/transport/theme.go`
- `server/transport/theme_test.go`
- `server/transport/web/static/app/index.html`
- `server/transport/web/static/console/index.html`
- `server/transport/web/static/embed/index.html`
- `web/console/Console.svelte`
- `web/console/Frame.svelte`
- `web/console/Overview.svelte`
- `web/console/api.ts`
- `web/console/copy.json`
- `web/console/tabs.ts`

**Removed (6)**

- `server/transport/web/static/assets/app-B3uPmOUI.js`
- `server/transport/web/static/assets/console-CoFVRSsV.js`
- `server/transport/web/static/assets/console-DUgQosez.css`
- `server/transport/web/static/assets/disclose-version-YOOgXBZv.js`
- `server/transport/web/static/assets/embed-DLukifkQ.js`
- `server/transport/web/static/assets/legacy-Bbrfjz0z.js`

### Code review record

**Reviewed 25 December 2026 on `claude-fable-5-1`,** in an unattended session on `story/3-4-develop`, as the diff against `origin/main` at 0f20ffd, which had not moved. Not the model that developed the story.

**Run by the reviewer before the record was trusted:** `gofmt -l`, `go build ./...`, `go vet ./...`, `go vet -tags egressplant ./cmd/instance`, and `go test -race -count=1 ./...` with the database required: 36 packages, all pass. `npm ci`, `npm run check` (0 errors, 0 warnings) and `npm run build`: the committed bundle is byte for byte the fresh build. Read whole: the publisher, the judge, the pass, the connect flow, the history and the export, the client and its repository calls, the manifest, the store's publish half, the migration, the transport's routes, the configuration's GitHub half and the loop; the grants, the gate's column query and the console policy by their hunks. Nothing was tried against GitHub, as in development.

**One round, as instruction 7b allows:** the skill's three reviewers in parallel, once (Blind Hunter 10 findings, Edge Case Hunter 6, Acceptance Auditor 8), each finding read against the code by the reviewer before it was rated. 24 findings, 23 after one merge. **Patched, 10:** two in code, each with a test and mutation rows (an export cut short by its reader logged the writer's own error, which names the peer: `ErrExportCut` now stands in for it; `Pass` wrote to the store and GitHub without asking whether this copy still holds the lock, where `Publish` asks twice: `mayWrite` now stands before each of its three writes); eight in this file (four test-table rows that named a test for content another holds; the departures the record left out). **Deferred, 1:** the GitHub calls in one pass are bounded by the design's figures alone (`deferred-work.md`). **Dismissed, 12,** each with its reason:

- a failed revision's own commit is judged without asking whether it is still on the branch, so an operator who rewinds their protected branch and re-runs the old run could serve from a commit off it: the evidence AC 4 names is complete, and the rewind is the operator's own act against the rules the guide sets;
- a revision that passes on a later code commit keeps its own commit in the row, and the tag's suffix names the other: delegated ruling 8 and decision 7, recorded;
- a report over 1 MiB, or a blob over 10 MiB, is `ErrRefused` each pass and the shown reason stays stale: a size no report of Story 3.3's approaches;
- an abandoned publish holds the gate for an hour again after each restart: decision 7's "starts the hour again";
- a publishing revision whose run never reports has no end but the operator's re-run: decision 7's overdue is the design's own escape;
- the gate reads a newest `conformance` status that CI did not post as `code_checking`: fail-closed, and CI's own status supersedes it when the workflow runs;
- an export cut short is also logged as `handler panicked`: the develop step's recorded departure;
- a browser that gives up while waiting for the turn is logged at Error: a log level;
- `lookAt` compares the description's build without asking first that the binary's is an identity: unreachable, since `build_unknown` is read before it and `buildNamed` never answers `none`;
- a content commit whose run fails before the mark (the guard, the report) closes the gate as `code_failed`: decision 10's own sentence, with the link to run the checks again;
- a renamed repository reads as `github_refused`: decision 2's recorded cost;
- a failed revision published again and refused at the move goes back to `draft`, its failed commit gone from the row: decision 6's recorded cost.

**The mutation table.** One script in the review's scratch directory: each row's edit made, the one test run, the files restored byte for byte and checked. 41 rows: 15 of the developer's sampled (5, 10, 15, 16, 17, 20, 25, 26, 27, 28, 29, 30, 35, 40 and 41: every fifth, and every row that guards a gate or a refusal); one for each of the 22 tests the table named no row for; rows 42 (three edits, one each) and 43 for the review's own patches. **All 41 red** in the test named. Three went red only in a second form: row 30's first edit logged the key under a message not on the logger's fixed list, which the logger withheld before the scan could meet it, so the edit was moved under an allowed message and key; the trigger test's row named the schema package where the test is the isolation gate's; the colours row's first edit let one finding by where the failing pair raises two.

**The owner-queue file** was read against the story: the eight rulings, the one changeset, the six acts and the seven tests are there, and the review adds nothing to it. Test 7, the copy button, could be simulated with a clipboard permission granted over the browser's debugging protocol; it is left, since the owner presses the button during act 2 in any case.

**Not verified here:** anything only GitHub can show; the browser walk, which was not repeated (the story has no `ios/` or `android/`). **No independent agent re-checked the two patches:** the review step is the independent check, and instruction 7b allows no further round.

### Change Log

- 25 December 2026: created, ready for development. Seven rulings taken under delegation; one changeset, not applied.
- 25 December 2026: developed; status `review`. The changeset applied (task A0). One ruling taken in development (8). Corrected against the tree, each set out under "Completion Notes": the words, log messages and stop step added to the story's own; `Publish` without an operator argument; the gate's sentence beside a disabled button; the Revisions tab in one column; how a stopped or cut call is told from GitHub's silence. Four rows added to the mutation table (38 to 41) and one validation round, whose fixes no independent agent re-checked.
- 25 December 2026: reviewed on Fable 5.1; status `done`. Two patches in code, each with a test and mutation rows; the tests table and the departures corrected; one item deferred; 41 mutation rows run, all red; nothing tried against GitHub.
- 25 December 2026: `main` merged into the branch at the review's end, Story 3.5 having landed on it meanwhile. The migration is 0007, since 3.5's 0006 was applied first. The snapshot check is 3.5's registry-driven one, with this story's two image guards kept and `CheckedUnder` added for the profile a whole snapshot is checked under; the served `Snapshot` carries the profile with the colours, and `Served.Profile()` reads it; the store reads a snapshot from both file tables; a profile file that does not read at serve time is `profile_refused`. Each with a test.
