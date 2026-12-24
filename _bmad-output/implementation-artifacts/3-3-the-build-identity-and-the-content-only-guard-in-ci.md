---
baseline_commit: 5235d84
---

# Story 3.3: The build identity and the content-only guard in CI

Status: done

<!-- Created 24 December 2026 by bmad-create-story against 5235d84, which is main after Story 2.11's code review merged (#10). Every cite below is against 5235d84 unless it names the archive or a URL. The extraction began at 7faeac7 and the draft was written at dad89e1, by a session that stopped before validating it. A second session brought the branch to 5235d84 and found again every cite the two later merges (#9, #10) could have moved; it was stopped before its validation answered. A third session ran the validation below, corrected what it found and shipped.

Six parallel read-only extractions, each made against the tree and none taken from an older draft:
- **The governing text:** the spine whole (AD-13, AD-20, AD-21 and the Consistency Conventions closely); the epics' Story 3.3 word for word, Epic 3 whole, and every later story that names the build identity, the report or the `conformance-reports` branch (3.4, 5.x's prompt hash, 11.3, 11.4, 12.6); the requirement lines FR-57, FR-60 to FR-63, FR-89, FR-90, NFR-3, NFR-4; the changesets under `docs/decisions/`.
- **The workflow and its verdict:** `.github/workflows/ci.yml` whole, `ci/required-checks.tsv`, `server/cmd/requiredchecks` whole (the program, its 13 tests and the 21 shape tests), the two `ci/` scripts, denyscan's and the boundary gate's rules as they bear on a workflow file and a shell script. Sixteen planned changes were each made on a scratch copy and the shape tests run against it.
- **The image, the instance and the deploy check:** the `Dockerfile` and `.dockerignore`, `server/cmd/deploysmoke` whole, `server/cmd/instance`'s start, logger and tests, `server/config`'s variable table, the tree's files by count, mode and size. A trial identity script, a trial linker flag and a trial Dockerfile stage were run in scratch.
- **The earlier records:** `deferred-work.md` whole; Story 1.6's file in the archive (what it owes this story, its decisions 3 to 9 and its rulings); Stories 2.9, 2.10, 2.11 and 3.1 for what each owes this story and for the rules every story file here obeys.
- **GitHub as documented today:** the contexts, events, workflow-syntax, permissions, `GITHUB_TOKEN`, GitHub Apps, rulesets, commit-status and Git Database pages, the push webhook's payload and the checkout action's README, all read 24 December 2026; and the repository's live state, read with GET requests only.
- **Railway, Docker, Go and the tools as documented today:** Railway's documentation whole (https://docs.railway.com/llms-full.txt), Docker's pages on the build context and `.dockerignore`, the Go linker's `-X`, and git's own pages for `diff`, `rev-list`, `ls-files` and gitignore, all read 24 December 2026.

**The owner's instruction.** The create step ran unattended under the owner's standing instructions of 24 December 2026: no session waits on a question; each question that is the owner's is set out with its options and their costs, the recommended option is taken, and it is recorded for him to ratify. Three such questions arose and are taken under "Rulings taken under delegation". Routine engineering choices are taken and recorded under "Decisions", each with its cost. No governing document is edited and none needs a changeset (fact 12). Status goes straight to `ready-for-dev`.

**Validation.** One round, on 24 December 2026, by three read-only agents on the cheaper model, each on its own part of this file and the owner-queue file, and a dry run by the session itself.
- **The code** (about 160 claims, about 148 held): 2 wrong, 6 imprecise, 4 trivial.
- **The governing text and the records** (about 170 claims, about 164 held): 2 wrong, one of them the skip count the code agent also found, and 4 imprecise. The acceptance criteria are word for word.
- **The outside documentation** (about 46 claims, 40 held): 1 wrong, 5 imprecise. Every quotation is word for word.
- **The dry run** took the three reference texts out of this file and ran them. The identity agreed in both modes and with the formula computed separately in Python. All 27 drafted guard cases and all eight drafted report cases answered as wanted. Two faults were found by cases the draft did not have: a refusal that listed many files died on a closed pipe before it said REFUSED (it still failed), and one failed fetch ended the report step without its other two tries. Both texts were corrected and run again, and both cases are now in the lists.
- **Wrong, and corrected:** the steps a failed guard skips (two, not three); `starting` called the instance's first log line; a cite of Story 1.6 (886, not 884); the shell the runner gives a step that names none (`bash -e`).
- **No second round was run.** The corrections were made by the session that found or received them, and no independent agent has read them; the two corrected scripts were run, not re-read. A first attempt at this round, by five agents, was stopped within two minutes and gave no answer. -->

**This file names no other business and not the owner.** "From then on, scaffold planning documents and stories name no other business" (D-15), and not the owner (CCR-59). It never writes the bracketed legal tag whole, nor the archived legal policy's three-letter short name as a word, since the boundary gate refuses both (Story 2.10, decision 3).

**How this file cites.**
- `spine:` the architecture spine, `_bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md`; `epics:` `_bmad-output/planning-artifacts/epics.md`.
- `dw:` `_bmad-output/implementation-artifacts/deferred-work.md`; `2-11:` and `3-1:` a story file in this tree; `1-6:` Story 1.6's file, which is in the archive at `$ARCH/_bmad-output/implementation-artifacts/1-6-a-conformance-workflow-that-posts-one-commit-status-and-fails-closed.md`.
- Code as `path:line` under the repository root; `ci.yml:` is `.github/workflows/ci.yml`; `guide:` is `docs/setup-guide.md`.
- `gh:` a page of GitHub's documentation by its title, and `rw:` a page of Railway's by its path under https://docs.railway.com/, each as read on 24 December 2026. "Not documented" means no page read that day says it.
- "Measured" means run that day on a scratch copy; nothing measured was written into the tree. The three reference texts under "Dev Notes" are what was run.

## Rulings taken under delegation — 24 December 2026

The owner's standing instructions of 24 December 2026 to every unattended session say that no session waits on a question: the options are set out with their costs, the recommended one is taken, and it is recorded for the owner to ratify. Three questions in this story are the owner's: each fixes how far a control of AD-13 reaches, or what a criterion's proof may be. Each is set out under "For the owner's read", taken below, and listed for ratification in this story's owner-queue file, `_bmad-output/implementation-artifacts/owner-queue/3-3-the-build-identity-and-the-content-only-guard-in-ci.md`.

**Delegated ruling 1: which pushes the guard holds to `content/`. Option A is taken: every push whose actor is a bot, on every branch.**
- **The options:** A, every bot's push on every branch; B, every bot's push to the default branch only; C, the pushes of one bot, named in a repository variable.
- **The reason:** the workflow file is the template's and cannot know the name of an App each operator registers later ("For the owner's read", ruling 1). Under B, a bot's push to a side branch would run that branch's own verdict program in the job that holds the write token (fact 1), which is the weakening AD-13 exists to prevent. Under C the workflow reads its first variable, and the guard is off wherever the variable is unset or misspelt.
- **Its cost:** any other bot that pushes code is refused too. An operator who switches on Dependabot sees a red `build gate (push)` on each of its branches, though its pull requests' `build gate` check is untouched; a merge queue cannot be used at all, which the guide already forbids (guide:211). Decision 8 carries it.

**Delegated ruling 2: the build gate's token gains `contents: write`. Option A is taken: the build gate job holds it, and the guard runs before anything from the tree.**
- **The options:** A, the gate holds `contents: write` beside `statuses: write`; B, a new job that runs nothing from the tree holds both and the gate holds neither; C, CI commits no report.
- **The reason:** Story 1.6's record puts the report's commit inside the build gate and says what that gives away (1-6:759). B is the stronger separation, and it rewrites what the owner endorsed at Story 1.6: "posted with the run's own token, by the build gate job alone" (1-6:875). C fails the second criterion.
- **Its cost:** a job that builds and runs the tree's own verdict program holds a token that can write any branch the repository's rulesets do not protect. The guard, placed first, keeps a bot's tree out of that job; a person's tree is the operator's own. Decisions 9 and 11 carry it, and B is the road not taken.

**Delegated ruling 3: what closes "a planted App push … turns the status red" while no App exists. Option A is taken: tests that run the workflow's own guard step against planted pushes, with the real bot push owed to Story 3.4.**
- **The options:** A, the tests of decision 14 now and one real push when Story 3.4 has made the App; B, the owner registers a throwaway App on a scratch copy now; C, the story stays open until Story 3.4.
- **The reason:** the instance's App is made by Story 3.4's flow (epics:855). Registering an App is the owner's act and is never done for him. The guard's logic, its place in the job and the expression that turns the status are all text in one file, and all three can be held now.
- **Its cost:** until that push is made, nobody has seen GitHub give a bot's push the `github.actor` and the `sender.type` the guard reads. Both are documented by example only (fact 8). The owner-queue file lists the push as a test waiting.

## Rulings taken under delegation at the code review — 25 December 2026

The code review ran unattended under the same instructions, on Fable 5.1. Three questions the review would have put to the owner were taken as follows; each is listed in the owner-queue file.

**Review ruling 1: delegated ruling 2's cost is wider than its record says, and option A is kept.** The guard holds pushes alone. A pull request's run, from a branch in this repository, builds and runs that branch's own verdict program and identity script in the build gate, whose token now carries `contents: write` beside `statuses: write`; so a branch a bot pushed, whose push the guard refused, has its code run beside the write token as soon as a pull request is opened from it. The story's Traps name the case (Dev Notes) and the README tells the operator not to open such a pull request.
- **The options:** A, keep the gate as it is and record the cost; B, build delegated ruling 2's option B now, a second job that holds both write permissions and runs nothing from the tree; C, make the guard also hold a pull request's run, which would refuse every person's pull request that changes code.
- **The choice:** A. B rewrites the job the owner endorsed at Story 1.6 and most of the shape tests, and is a story of its own; C fails the workflow's purpose. The exposure that `contents: write` adds is bounded by the one `statuses: write` already had: a forged report alone passes nothing at Story 3.4, which checks the report against the status's description.
- **Its cost:** the one recorded here, until option B is built. The owner-queue file carries it under decision 2.

**Review ruling 2: the guard compares a merge commit with its first parent alone, as decision 8 says, and a bot's merge of the default branch into its branch is refused.** The Edge Case Hunter showed the case: a person lands a code commit on the default branch, the bot merges that branch into its own and pushes; the two ends agree outside `content/`, but the merge against its first parent shows the person's code, and the push is refused. Accepting a merge that agrees with any one parent would pass it, and would still be safe, since every commit in the range is checked against its own parent.
- **The options:** A, keep the first-parent rule and record for Story 3.4 that the App must not push merges of the default branch; B, accept a merge that agrees with any one of its parents.
- **The choice:** A. It fails closed, it is what decision 8 and the planted case "a merge that brings code in through its second parent" pin, and Story 3.4 chooses the shape of the App's pushes and can ask for B then.

**Review ruling 3: every finding routed to a patch was applied, without a per-finding question.** The skill asks how to handle the patches; the standing instruction answers it: apply them all, each with a test that would have caught it, and record them below under "Review Findings".

**Review ruling 4: a third re-run of failed jobs without a change, on a third head commit.** 25 December 2026. The shipping rule allows a re-run without a change once, for a failure shown unrelated. `main` moved under the pull request four times; each merge of `origin/main` made a new head, and on three heads (0755ca7, 618efcc, 350334f) the Android job alone failed while fetching from Maven Central: an I/O error, an unresolved plugin artefact, then HTTP 429. The push run on 350334f was green on the same commit. Options: (A) read "once" as once per head commit and re-run the failed jobs once more; (B) push a commit that changes nothing, which costs a full run on both events; (C) stop with `blocked`. Choice: A. Reason: each failure was read and shown unrelated before its re-run, each head had exactly one, a re-run of two jobs is the cheapest path to a merge, and the rule's purpose, no blind or repeated re-runs, is kept. The Android job runs without a Gradle cache by a recorded choice (the job's comment in `.github/workflows/ci.yml`), so every run fetches its dependencies; recorded for the owner in the owner-queue file.

## For the owner's read

Three rulings. Each was taken under delegation as recorded above and can be overturned at the read; the owner-queue file says what overturning each would cost.

**Already settled by the record, so not put again.**
- **The status is `conformance`, posted with the run's own token, for a commit pushed to the default branch, and a pull request posts none** (1-6:875-882, endorsed at Story 1.6's read). This story changes the description and what the state waits for, and nothing else about the status.
- **The triggers carry no path filter and no tag pushes** (1-6:894; spine:166). The report's branch is ignored without touching them (decision 12).
- **The description carries the identity whole, and the summary shrinks to fit** (1-6:758).
- **Railway is configured by hand from the guide, and no file in the tree describes the project to Railway** (Story 2.11; guide:5). The watch paths are therefore words in the guide, not a file (decision 13).

1. **Ruling 1: which pushes does the guard hold to `content/`?** The acceptance text says "any push whose `github.actor` is the instance App's bot" (epics:841). The App does not exist until Story 3.4, each operator registers their own, and its name is theirs to choose and must be unique across GitHub (gh: "Registering a GitHub App"), so the template's workflow cannot spell it.
   - **Option A (recommended): every push whose actor is a bot, on every branch.** A bot is an actor whose login ends `[bot]` or whose event's `sender.type` is `Bot`. The instance's App is one of them whatever it is called.
     - **Cost:** every other bot is held too: Dependabot's branches show a red `build gate (push)`, a merge queue's pushes to the default branch are refused, and a coding agent that pushes as an App cannot push code. A person's push is never held, and a merge made by a person is a person's push.
   - **Option B: every bot's push to the default branch only.**
     - **Cost:** a bot's push to any other branch runs that branch's own `cmd/requiredchecks` in the build gate, a job whose token can post a `conformance` status on any commit (fact 1). An instance that pushed a side branch could mark its own commit passed.
   - **Option C: the pushes of the one bot named in a repository variable.**
     - **Cost:** the workflow reads its first variable, against its own header ("today reads no secret and no variable at all", ci.yml:16-17) and `TestTheWorkflowNamesNoSecret`; the guard is off until someone sets the variable, and stays off if it is misspelt; and nothing in CI can tell.
2. **Ruling 2: may the build gate's token write the repository's contents?** The report is a commit to `conformance-reports`, and a commit needs `contents: write`.
   - **Option A (recommended): the build gate holds it.** The token is named only in the two inline steps that use it, the guard is the first step after the checkout, and on a refused push nothing from the tree runs in the job.
     - **Cost:** the verdict program is the tree's own code and runs in the same job before those two steps. GitHub documents that an earlier step can change what later steps of its job run (gh: "Workflow commands for GitHub Actions", `GITHUB_PATH`), so the separation inside the job is a convention and not a wall. The same was already true of `statuses: write`.
   - **Option B: a second job holds both write permissions and runs nothing from the tree.** The gate computes the verdict and the report and hands them on as job outputs; the new job runs the guard, commits the report and posts the status.
     - **Cost:** it undoes Story 1.6's decision 3 and re-pins most of the shape tests; the new job sits outside the required checks, so `TestEveryJobIsARequiredCheck` needs an exception; and the status would be posted by a job that is not the `build gate` check a pull request requires. It closes the cost of option A for good, and is the better design if this workflow is ever rebuilt.
   - **Option C: no report is committed by CI.**
     - **Cost:** the second criterion fails, and Story 3.4's "a missing report is not passed" (epics:858) could never be met.
3. **Ruling 3: what proves the planted App push while no App exists?**
   - **Option A (recommended): tests that take the guard's script out of the workflow file and run it** against scratch repositories with planted pushes, beside tests that pin the guard's place and the expression that turns the status; then one real push by Story 3.4's App.
     - **Cost:** the status itself is not seen red on a bot's push until Story 3.4.
   - **Option B: the owner registers a throwaway App on a scratch copy of the repository now**, installs it with Contents write, and pushes one file outside `content/` with its token.
     - **Cost:** an act of the owner's (an App, an installation, a private key to make and destroy), about half an hour, before development can close.
   - **Option C: hold the story open until Story 3.4.**
     - **Cost:** Story 3.4 cannot start, since it is given "the CI steps from Story 3.3" (epics:853).

**Not rulings, but the owner should know.**
- **Every commit outside `content/` rebuilds and redeploys the instance, a commit to a document included.** AD-13's identity covers "every tracked file outside `content/`" (spine:167), so a changed story file or guide changes it, and the instance can pass a publish only when it runs the binary CI's report names. The watch paths therefore cannot be narrowed to the code (decision 13), and the image's build now reads the whole tree, about 24 MB, where it read `server/` and `pack/` (decision 3).
- **The guard detects; it does not undo.** A refused push stays on its branch with a `failure` status. Nothing deploys and nothing is served from it, but the next commit a person merges on top carries it. The README says what the operator does (decision 15).
- **No governing document changes.** Four places where the governing texts sit loosely against each other are listed in fact 12, and none blocks this story.

## What the tree, GitHub and Railway hold that the acceptance text assumes

1. **The build gate is one job that builds and runs the tree's verdict program and then posts.** `build-gate` (ci.yml:526-579) runs `if: always()` (:530), needs the thirteen jobs (:531) and holds `contents: read` and `statuses: write` (:532-534); every other job has the workflow's `contents: read` (:42-43). Its steps are a checkout that does not keep the token (:536-540), `setup-go` (:541-544), the verdict step `id: verdict`, which builds `cmd/requiredchecks` from the tree and runs it (:545-551), and the post step (:556-579), which runs only on a push to the default branch that was not cancelled (:557) and is the only step given `GH_TOKEN` (:560; `github.token` appears once in the file). `STATE` is `success` only when the verdict step succeeded and said so (:561); `DESCRIPTION` falls back to "no verdict; see the required-checks step" (:562). The workflow runs on every push to every branch and on every pull request (:30-33), with `working-directory: server` as the default (:45-47). → decisions 9, 10, 11.
2. **The verdict program keeps a count, not a row.** `server/cmd/requiredchecks/main.go` takes one flag, `-output` (:70-74), and one file (:79); it reads `NEEDS_JSON` (:60). Its summary is "N of M required checks passed" (:134), followed by the kinds of failure and their jobs. It exits 1 when a row did not pass or a job is unlisted (:153), and appends `state=` and `description=` to the output file (:265) on exit 0 and 1, never on 2. `maxDescription` is 140 (:48), with the note that GitHub's REST page does not give the limit (:45-47); `cut` (:254) shortens with a final `…`. Measured with the real file: every check passing is 31 characters; one failed job, 50; thirteen failed, 136; thirteen cancelled, 139; thirteen with an unknown result, 144, cut to 140. Nothing it writes names a single row's result. → decisions 6, 7.
3. **The shape tests pin most of what this story changes.** `server/cmd/requiredchecks/workflow_test.go` reads the workflow as text. It holds: the triggers, exactly (`TestTheTriggersAreEveryPushAndPullRequest`, :171); no `paths:`, `tags:`, `branches-ignore:`, `pull_request_target`, `workflow_run` or `workflow_dispatch` anywhere outside a comment, an inline script included (`TestNoForbiddenTriggerOrFilter`, :182); exactly three step-level conditions, the two history steps' and the post step's (`stepIfs`, :221; ci.yml:162, :345, :557); each job's checking lines, the gate's two among them (:277-280); the gate's permissions as exactly `contents: read` and `statuses: write`, one `/statuses/`, `persist-credentials: false` on every checkout of the gate, and `postIf` and `postState` to the character (`TestTheStatusIsPostedOnceFromTheDefaultBranch`, :461; the constants at :30-32); no `secrets` or `vars` in any expression (`TestTheWorkflowNamesNoSecret`, :536). `DESCRIPTION` is pinned nowhere. Measured, one change at a time on a scratch copy: `fetch-depth: 0` on the gate's checkout, a new step with no `if:`, and new `env:` lines leave all 21 green; a fourth step-level `if:`, flags on the verdict line, `contents: write`, a changed `STATE`, a second `/statuses/`, a negated branch pattern and a `vars.` expression each turn one red. No test takes a step's script out of the file and runs it. → decisions 9, 10, 11, 14.
4. **None of the three things the criteria name exists yet.** The tree has no `content/` at its root: of 1,400 tracked files none is under it, and four paths under `android/` hold a `content` directory further down. The repository has no `conformance-reports` branch. No GitHub App is installed, and Story 3.4 makes the first (epics:855). All 1,400 files are regular files, four of them executable; there is no symbolic link, no submodule, and no path with a space, a backslash or a newline. → decisions 2, 7, 14.
5. **The image is built from `server/` and `pack/` alone.** `.dockerignore` is an allow-list: `*`, `!server/`, `!pack/`, then the test binaries, `server/.env*` and eleven stray binaries by name (:1-19). The `Dockerfile` has two stages: `build`, from a Go image pinned by digest (:8), which copies `server/` and `pack/` (:16-17), checks the embedded pack against the root pack (:20), takes one build argument, `EGRESS_PLANT` (:24-25), and builds both binaries with `-trimpath` and no linker flag (:26-27); and the distroless runtime (:29), which ends `CMD ["/instance"]` (:38). Its header says the context is "cut by .dockerignore to server/ and pack/" (:3). No test reads `.dockerignore`. `server/cmd/deploysmoke/pins.go` holds every `FROM` to a digest unless it names an earlier stage, refuses a cache mount and an `ENTRYPOINT`, and returns the last `FROM`'s image, which `pins_test.go:25` requires to be the one the recorder runs on. The deploy check builds the image twice from the repository's root with plain `docker build` (`server/cmd/deploysmoke/run.go:111-121`), copies `/instance` out to search its bytes (:179), and never reads the instance's own log on a run that succeeds. Railway passes a service's variables to a build as build arguments when the `Dockerfile` declares them (rw: builds/dockerfiles). → decisions 3, 5.
6. **The instance carries no stamp of the code it was built from, and takes none.** `server/cmd/instance` parses no flag and no argument; its tests run the test binary's own `main` with `-test.run=^$` (`main_test.go:31`), so a parser that refused unknown arguments would break them. Once it is listening it writes, once, `log.Info("starting", "addr", …, "vendor", …, "voice", …, "hosts", …)` (`main.go:210-214`), written by the standard library's text handler (`logger.go:64`). It is not the log's first line: the pack's and the console's come before it (`main.go:142`, `console.go:47`). The logger drops any attribute whose key is not in `allowedKeys` (`logger.go:12-28`) and withholds any message not in `fixedMessages` (:32-59). Seam assertion 19 forbids reading the environment anywhere but `config` for `cmd/instance`, `cmd/migrate` and all they import. Measured with the Go linker: `-X main.name=value` for a variable that does not exist, or one that is declared and never read, builds with exit 0 and leaves the value out of the binary; a variable that is read carries it. → decision 4.
7. **The `ci/` scripts are bash, and nothing runs them in a test.** `ci/copy-pack.sh` and `ci/copy-web.sh` open `#!/usr/bin/env bash`, a comment block, `set -euo pipefail` and `cd "$(dirname "$0")/.."`, and are the tree's only executable files besides Gradle's wrapper and one BMAD script. No Go test executes a shell script: `exec.Command` under `server/` runs only `git`, `go`, `docker` and, in some tests, the test binary itself. The scratch-repository helpers that exist belong to other commands' test packages (`server/cmd/boundary/main_test.go:21`, :65; `server/cmd/denyscan/denyscan_test.go:1042-1085`) and cannot be imported. A developer's Mac has bash 3.2 and BSD tools; the CI runner and the Go image have bash 5 and GNU tools. → decisions 1, 2, 14.
8. **What GitHub documents about a bot's push, and what it does not.**
   - **Documented.** `github.actor` is "The username of the user that triggered the initial workflow run", and a re-run keeps it (gh: "Contexts reference"). The push payload gives `before`, `after`, `created`, `deleted` and `forced` (gh: "Webhook events and payloads", push). "events triggered by the `GITHUB_TOKEN` will not create a new workflow run", with the example that "if a workflow run pushes code using the repository's `GITHUB_TOKEN`, a new workflow will not run" (gh: "GITHUB_TOKEN"). A run uses "the version of the workflow that is present in the associated commit SHA or Git ref of the event" (gh: "Workflows"). An App that must "access or edit Actions files in the `.github/workflows` directory" needs the "Workflows" permission (gh: "Choosing permissions for a GitHub App"), which AD-13's App does not have (spine:166). A job's `permissions` key sets its token's reach, and anything unnamed is `none` (gh: "Workflow syntax for GitHub Actions"). A step without a status function runs only when every earlier step succeeded; `!cancelled()` runs after a failure; `steps.<id>.outcome` is `success`, `failure`, `cancelled` or `skipped` (gh: "Evaluate expressions in workflows and actions"; "Contexts reference"). A ruleset's bypass list may hold a GitHub App (gh: "Creating rulesets for a repository").
   - **By example only.** That an App acts as `<name>[bot]`: "An installation token identifies the app as a GitHub App bot account, such as @jenkins[bot]" (gh: "Differences between GitHub Apps and OAuth apps"); Dependabot's reference page names its runs by `github.actor == 'dependabot[bot]'`. That `sender.type` is `Bot` for such a push: the API's schema lists `Bot` among a user's types, and no page says it of a push's sender.
   - **Not documented.** That `before` is all zeros when a push creates a branch; the limit of a commit status's description (140 is given only for deployment statuses, and the API answers 422 past it, as `main.go:45-47` records); what a status's `creator` is when the run's own token posts it (on this repository it reads `github-actions[bot]`, type `Bot`).
   → decisions 8, 10, 12.
9. **What Railway documents about watch paths, and what it does not.**
   - **Documented.** "Watch paths are gitignore-style patterns that can be used to trigger a new deployment based on what file paths have changed"; "any changes that don't match the patterns will skip creating a new deployment. Multiple patterns can be combined, one per line"; patterns "operate from `/`"; and its one example of a negation is `**` followed by `!/*.md`, with the note "negations will only work if you include files in a preceding rule" (rw: builds/build-configuration). A skipped deployment is listed under **Show Skipped**, and "If watch paths are configured, empty commits do not trigger a redeploy" (rw: deployments/github-autodeploys). A service deploys "when new commits are pushed to the connected branch" (the same page). A push by someone with no linked Railway account is held for approval (rw: services; dw:396).
   - **Not documented.** Which matcher reads the patterns; whether a push of several commits is judged by its last commit or its whole range; whether the watch paths are read before or after Wait for CI; where on the screen the setting sits (the page shows a picture of the field alone and does not name the section); what Railway's build context holds, and whether it adds or removes a file. That `.dockerignore` is honoured is only implied, by advice to use one against slow builds (rw: deployments/troubleshooting/slow-deployments).
   - **Measured with git's own matcher,** since Railway names gitignore: `**` with `!/content/**` still matches `content/x.md`, because the directory itself stays matched; `**`, `!/content/`, `!/content/**` matches everything but what is under `content/`, and does so under a plain last-match-wins matcher too.
   → decision 13; the owner-queue file's tests.
10. **Measured in scratch on 24 December 2026, with the reference texts under "Dev Notes".**
    - **The identity.** The reference script gave one identity for this tree in `git` mode, in `walk` mode over an export of the tracked files, in `walk` mode over a worktree whose `.git` is a file, and inside the pinned Go image over the same files sent as a build context: 1,400 files each time at dad89e1, the script among them. Run again at 5235d84 in `git` mode and over an export, both gave one answer, over 1,401 files. A byte appended, a file renamed, two files exchanging their contents, `server/content/x`, `Content/x`, and a root file named `content` each changed it. Files under `content/` and a changed mode did not. A symbolic link was refused. Hashing every file in one call took under half a second; one call per file took over four.
    - **A build whose `Dockerfile` is named from outside the context** (`docker build -f`) got a `.dockerignore` the Docker client had rewritten, and so a different identity. With the `Dockerfile` in the context the image's identity was the tree's.
    - **The guard.** The reference script was run against the 29 planted pushes "Dev Notes" lists, in scratch repositories, from the root and from a subdirectory, and answered each as listed. Taking `--no-renames` out changed none of the first 27.
    - **The report's commit.** The reference script was run against a bare repository on disk, nine cases: no report file; no branch yet; the same report again; a second commit; a changed report for the same commit; a push refused once; refused three times; a remote that does not answer; a fetch that fails once.
    - **The gates.** denyscan and the boundary gate, run over a scratch repository holding the planned wording, a 64-character hexadecimal string, `x-access-token`, `contents: write`, a report in JSON and a commit authored by `github-actions[bot]`, found nothing. The boundary gate does refuse a token shaped like a rule identifier of the archived requirement set (one of nine capital letters, a hyphen, two digits; `server/cmd/boundary/patterns.go:57`), and a few words and marks of that set (:53-68), anywhere in a workflow file.
    → decisions 1, 2, 3, 7, 8; the tasks.
11. **The guide and the README say nothing of this yet.** `docs/setup-guide.md` names no watch path, no `content/` and no `conformance-reports`. Its sections that an operator walks are pinned by heading, once each and in order (`walkHeadings`, `server/cmd/deploysmoke/guide_test.go:399-405`): "Your own private repository", "The Railway project", "Wait for CI", "Protect your default branch", "What the supplier receives". Its opening paragraph gives that order in words (guide:3); "Connect the repository and deploy" tells the operator to "Do the next two sections before you push to your default branch" (guide:178); the ruleset's target is "the default branch" (guide:204); it tells the operator not to switch on a merge queue (guide:211); it has the operator leave **Include all branches** unselected when the repository is generated (guide:27); and its last section, "As seen on a test deploy" (guide:250), is the one Story 2.11's second pull request rewrites. The README's "CI" section (README.md:87-100) describes the status in one bullet and has no word of an identity, a report or a guard. → decisions 13, 15, 16.
12. **Four places where the governing texts sit loosely against each other. None is changed here, and no changeset is carried.**
    - **Who makes the App.** AD-13 has "the setup agent creates the operator's own App from a manifest" (spine:166); Story 3.4 has "the console starts GitHub's App-from-manifest flow" (epics:855). Story 3.4's to read.
    - **When the report exists.** Story 11.4 says "when the report exists (Epic 12) the walk ends at its location on the `conformance-reports` branch" (epics:2019). From this story on a minimal report exists there, and Epic 12's is the same file enriched (epics:839).
    - **Branch and artefact.** AD-13 has reports "committed to the `conformance-reports` branch and kept as CI artefacts" (spine:168), and FR-89 "stored only on the conformance-reports branch and in CI artefacts" (epics:171). This story's criterion names the branch alone (epics:839), and Story 12.6 names both (epics:2137). The artefact is left to Story 12.6 (decision 7).
    - **"Which CI and deploys ignore" beside "every push to every branch".** Both hold: the report is pushed with the run's own token, which starts no run, and the branch's tree holds no workflow file (decision 12).
    → decisions 7, 12.
13. **Two other pieces of work touch the same files, and neither is on `main` yet.**
    - **Story 3.1** is in development on `story/3-1-develop` (read at e6123ef; no pull request yet). It comes in two pull requests. The first adds a row to `.dockerignore`, `server/lexiconcheck`, for the binary a bare build of its new command leaves. The second waits for the owner's signature on the pack, and adds the `lexicon` job, a fourteenth row to `ci/required-checks.tsv`, a `needs:` entry (ci.yml:531) and the fixtures that spell "13 of 13" in `requiredchecks_test.go`. The first also adds a root `.gitattributes` and a tracked directory, `pack-awaiting-signature/`: both are outside `content/`, so both enter the identity and its file count, and nothing in the design changes for them. This story adds no job and no row, and rewrites `.dockerignore` whole, so it carries every row it finds there.
    - **Story 2.11** is `done` after its code review (#10), with two pull requests still to come after acts of the owner's. One rewrites the guide's last section and may touch the README.
    - **The order of building.** The epics' Order line (epics:408) lets a story be developed before an earlier epic is finished "once every story it builds on is done", and CHANGESET-build-order-2026-12-24 names this story as one that builds on Story 1.6 alone and may be built beside Stories 2.11, 3.1 and 3.2.
    - **So the developer finds these cites again by their quoted text before relying on them:** every `ci.yml:` line from :493 on, since the new job goes in before `deploy`; `workflow_test.go` and `requiredchecks_test.go` by test name; every `guide:` and `README.md:` line; the count of thirteen jobs and rows, which may be fourteen; `.dockerignore`'s lines.
    → preconditions P1 and P7.
14. **The repository as it stands.** Two rulesets are active: one on the default branch (no deletion, no forced push, linear history, a pull request required with no approval, the `build gate` check required and the branch up to date), with no bypass actor; and one that refuses the creation, update and deletion of every tag, with no bypass actor. Neither targets another branch. The `conformance` status on 5235d84 is `success`, "13 of 13 required checks passed", created by `github-actions[bot]`. The account that merges pull requests is of type `User`, and the run on 5235d84 has an actor of that type. → decision 8; Group H; "Owed to later stories".

## Story

As an operator,
I want my CI to know exactly which code a report was run against, and to refuse any push by my instance's GitHub App that touches anything but content,
So that my instance can never serve content against code no CI run tested, nor weaken the checks that test it.

## Acceptance Criteria

As epics:836-843 hold them today. The numbering is this file's own. Each criterion drops the epics' "Then" or "And", opens with a capital and ends with a full stop.

**Given** the conformance workflow from Story 1.6
**When** a script in `ci/` computes the build identity

1. **AC 1.** It is the SHA-256 over the sorted hashes of every tracked file outside `content/`, and the image build compiles it into the binary while CI computes it the same way (AD-13).
2. **AC 2.** After the checks, the workflow commits a minimal report for the commit (commit, build identity, the required checks and their results) to the `conformance-reports` branch, which CI and deploys ignore; Epic 12 enriches this report and never changes where it lives (AD-13, AD-21).
3. **AC 3.** The commit status's description also carries the build identity.
4. **AC 4.** A step written inline in the workflow file checks that any push whose `github.actor` is the instance App's bot touches nothing outside `content/` across the push's whole range, never trusting commit author or committer, and fails the status if it does (AD-13).
5. **AC 5.** A planted App push touching a file outside `content/` turns the status red, and a planted change to a tracked file outside `content/` changes the build identity.
6. **AC 6.** The Railway watch paths are documented so that a commit touching only `content/` or the `conformance-reports` branch does not rebuild the instance (AD-13).

**How each is read here.**
- **AC 1.** "The sorted hashes of every tracked file" is one line per file, the file's SHA-256 and its path, the lines sorted (decision 1). "Outside `content/`" is outside the directory of that name at the repository's root, and nowhere else (decision 2). "The image build compiles it into the binary" is a stage of the `Dockerfile` that runs the script and a linker flag on the instance's build (decisions 3 and 4). "CI computes it the same way" is the same script run by the build gate, and the deploy check holding the image's answer to the tree's (decisions 5 and 6).
- **AC 2.** "After the checks" is after the verdict step. "A minimal report" is the JSON of decision 6. "For the commit" is the commit pushed to the default branch, the one commit that gets a status (1-6:882). "Which CI … ignore" needs no trigger change (decision 12). "Which … deploys ignore" is Railway's connected branch, and the guide says so (decision 13). "Never changes where it lives" fixes the branch and the path now (decision 7).
- **AC 3.** The description ends `; build ` and the 64 characters (decision 6).
- **AC 4.** "The instance App's bot" is read as any bot (delegated ruling 1). "The push's whole range" is the difference between what the branch held and what it holds, and each commit between them (decision 8). "Never trusting commit author or committer" is that the guard reads the event's actor and sender and no commit's metadata. "Fails the status" is the post step's `STATE` (decision 10).
- **AC 5.** The first half is delegated ruling 3: the tests of decision 14 now, a real push at Story 3.4. The second half is the identity's test.
- **AC 6.** A section of the guide with the three lines, for both services (decision 13). Setting them on a Railway project is the operator's act, and seeing Railway skip a deployment is a test that waits for the owner.

## The design, as this story leaves it

```text
ci/build-identity.sh           NEW, mode 100755: the build identity, in two modes, `git` and `walk`
Dockerfile                     + a first stage, `identity`, that runs the script over the whole context;
                               the instance is built a second time with the linker flag; the header is rewritten
.dockerignore                  rewritten: no longer an allow-list; it names what is not tracked
server/cmd/instance/           identity.go NEW: the linker's variable, its check, `none`; main.go: the
                               `starting` line carries it; logger.go: + the key and one message
server/config/                 config_test.go: no configuration key sets the build identity
server/cmd/deploysmoke/        identity.go NEW: the tree's identity (the script, `git` mode) and the
                               image's (the instance's own log); run.go: the release image must carry
                               the tree's; ignore_test.go NEW; pins_test.go: the Dockerfile's identity
                               lines; guide_test.go: the watch paths
server/cmd/requiredchecks/     main.go: three more flags, the identity in the description, the report;
                               requiredchecks_test.go: the helper and the new cases; workflow_test.go:
                               the re-pins and the new shape tests; guard_test.go, reportstep_test.go,
                               identity_test.go NEW: the workflow's two inline scripts and the ci/ script, run
.github/workflows/ci.yml       the build gate: fetch-depth 0, the guard, the identity, the report step,
                               the new STATE and DESCRIPTION, contents: write; the comments made true
docs/setup-guide.md            + "## Watch paths", and one clause in the opening paragraph
README.md                      the CI section: the identity, the report, the guard and what to do when
                               it refuses; the Test section: the script
this file, sprint-status.yaml, deferred-work.md, the owner-queue file   the record
```

Nothing else changes: no trigger, no job, no row of `ci/required-checks.tsv`, no route, no schema, no configuration variable, the migrator's binary, the pack. No `content/` directory and no `conformance-reports` branch is made by hand: the first is Story 3.4's, and the second is made by the first run on `main` after this story merges.

### Decisions

1. **The identity is the SHA-256 of a list with one line per file: the file's SHA-256 in lowercase hexadecimal, two spaces, the file's path from the repository's root, a newline; the lines sorted bytewise.** That is the form `sha256sum` prints, so the list can be made and checked by hand. The hashes are sorted, as AD-13 says, and each carries its path. The identity is written as 64 lowercase hexadecimal characters (spine:274).
   - **Cost:** none in time. It is a reading of "the sorted hashes": with the hashes alone, a renamed file, or two files that exchanged their contents, would leave the identity as it was, and the fifth criterion's planted change is not the only change that matters.
   - Rejected: the hashes alone; git's own tree or commit hash, which the image's build cannot compute without the repository and which covers `content/`.
2. **One script, `ci/build-identity.sh`, with the mode named by its caller: `git` or `walk`.** `git` lists the tracked files with `git ls-files` and reads each one's bytes from the working tree. `walk` reads every file under the tree it sits in, but for `.git` at the root. Both leave out the directory `content/` at the root and nothing else called `content`. Both refuse, with exit 1 and a line on standard error: a path that is not a regular file (a symbolic link, a submodule, a tracked file missing from the working tree); a path holding a newline, a carriage return or a backslash; and an empty list. It prints the identity and a newline on standard output and `build-identity: mode=… files=N` on standard error. A second argument, `list`, prints the sorted list instead, for finding which file differs. Anything else is a usage error, exit 2. It pins `LC_ALL=C`, runs under bash 3.2 and bash 5, and hashes every file in one call of whichever of `sha256sum` and `shasum` the machine has.
   - **Cost:** a file's mode is not hashed, so making a script executable changes no identity: git records the mode, but a build context and a checkout on another system need not agree on it. The script reads the working tree, so an edit not yet committed changes the answer, which is what a local image build would carry.
   - **Cost:** `walk` trusts that the tree it reads holds the tracked files and no other. Where that is false the two modes differ, and the deploy check says so (decision 5). Railway's build context is not documented (fact 9), so equality on Railway is a test that waits for the owner.
   - Rejected: guessing the mode from whether `.git` exists, which picks `walk` silently when the script is run from an export, and `git` in a build context that happens to carry `.git`.
3. **The image computes the identity in a stage of its own and takes it in at the link.**
   - A first stage, `identity`, from the same pinned Go image as `build`, copies the whole context to `/tree`, runs `bash /tree/ci/build-identity.sh walk > /identity` and fails unless `/identity` is exactly 64 lowercase hexadecimal characters. It comes first because `TestEveryImageIsPinned` requires the last `FROM` to be the runtime image (fact 5).
   - `build` keeps its two builds as they stand, which leaves the stage's build cache holding every package. It then copies `/identity` from the first stage and builds the instance once more with `-ldflags "-X main.buildIdentity=$(cat /identity)"`, which only links again. The migrator carries no identity: Story 3.4 compares the report with "the running binary" (epics:858), and that is the instance.
   - The identity is never a build argument. Railway hands a service's variables to any `ARG` a `Dockerfile` declares (fact 5), so an `ARG` would let a hosting variable set it.
   - `.dockerignore` stops being an allow-list. It names `.git`, `content`, each pattern of `.gitignore` in the form Docker reads (`**/node_modules` for `node_modules/`, and so on), and the lines it has today for `server/.env*` and the eleven stray binaries. `TestTheIgnoreFilesAgree` holds the two files together: a `.gitignore` line with no counterpart turns it red.
   - **Cost:** the build context grows from `server/` and `pack/`, under 3 MB, to every tracked file, about 24 MB, and every commit outside `content/` links the instance again, a document's commit included. The second build of the instance is two lines that look redundant and are not.
   - **Cost:** a local build in a tree that holds a file neither ignore file names carries an identity that is not the tree's, and the deploy check fails there. The runner's own worktree holds such a folder, so the deploy check is run locally from a scratch worktree (task F2).
   - Rejected: passing the identity in from outside the build, which Railway's own build could not do; computing it in the `build` stage, which would rebuild every package on any commit; a cache mount, which `pins.go` refuses.
4. **The instance holds the identity in one variable the linker sets, checks it at start, and logs it.** `var buildIdentity string` in `server/cmd/instance`. Empty is allowed, and is what a plain `go build` or a test gives: FR-6's blank instance must run (epics:62). A value that is not exactly 64 lowercase hexadecimal characters stops the start with the fixed message "build identity refused". The `starting` line gains `build_identity`, the value or the word `none`. The key and the message join the logger's two lists (dw:172). No flag, no argument and no configuration variable can set it, and `TestNoConfigurationKeySetsTheBuildIdentity` holds the last.
   - **Cost:** one more way for the instance to refuse to start, reachable only through a broken `Dockerfile`. A wrong value that was quietly read as `none` would instead surface at Story 3.4 as a publish that never passes.
   - **Cost:** nothing else reads the variable yet. Story 3.4 takes it from the same function to compare with the report; this story builds no path for it through `wire`.
5. **The deploy check holds the image's identity to the tree's.** After the release image's instance is ready, the check reads that container's log, finds its one `starting` line, and compares `build_identity` with the script's `git` answer over the tree it built from. `none`, a second `starting` line, no such line, or a difference fails the check, with both values in the message. Its verdict gains a line saying the two agree.
   - **Cost:** the deploy check now needs `bash` and `git` and a tree that is a git work tree. It is the only place where the image's answer and CI's meet before Railway, so it is what closes "CI computes it the same way".
6. **The verdict program takes the commit and the identity, puts the identity in the description, and writes the report.** Three flags, required together with the file: `-commit` (40 lowercase hexadecimal characters), `-build-identity` (64) and `-report` (a path). A missing or malformed one is a usage error, exit 2, with nothing written.
   - **The description** is the summary cut to 68 characters, then `; build `, then the identity: 140 at most (fact 2), with the identity always whole (1-6:758). Story 3.4 reads it as the 64 characters that end the description after `; build `.
   - **The report** is one JSON object, keys in this order, snake_case (spine:276), ending in a newline, with no date and no run number, so that a second run with the same results writes the same bytes:
     ```json
     {
       "schema": 1,
       "commit": "<40 hex>",
       "build_identity": "<64 hex>",
       "state": "success",
       "checks": [
         {"job": "format", "result": "success"}
       ],
       "unlisted": []
     }
     ```
     `checks` has one entry for each row of `ci/required-checks.tsv`, in the file's order, with the job's result as the run gave it, or `missing`. `unlisted` names any job the run needed that the file does not list, sorted. `state` is the verdict's. It is written on exit 0 and on exit 1, and never on exit 2.
   - **Cost:** every caller must pass all three, so `requiredchecks_test.go`'s helper changes once. A red verdict is now on record past the run's log (dw:77).
   - Rejected: a count where the rows are, which is not "the required checks and their results"; a date in the report, which would make every re-run a new commit.
7. **The report lives at `<commit>/report.json` on the branch `conformance-reports`, and is committed by an inline step with git itself.** The commit is the 40 characters of the commit the run tested. The step runs under the post step's own condition and before it: only for a push to the default branch, never in a cancelled run. It fails when the verdict wrote no report. It reads the branch's head; when there is none it makes a first commit with no parent; it adds the one file, and stops with success when the tree is already what it would write; it pushes without force, and tries three times in all. The author and committer are `github-actions[bot]`, with the address the checkout action's README gives for it. The token goes to git as a header in the environment and appears on no command line.
   - **A directory for each commit** leaves Epic 12 room to put excerpts beside the report without moving it.
   - **Cost:** a branch whose tree grows by one small file for each commit to `main`, fetched at depth 1 on each run. Epic 12, which makes the file larger, is where that is watched.
   - **Cost:** no CI artefact is kept by this story (fact 12). Until Story 12.6 a pull request's report is written on the runner and goes nowhere.
   - Rejected: the REST API's blob, tree, commit and reference calls, which no test here can run and for which "starts no workflow" is an inference (decision 12); a file per commit at the branch's root; the report on every branch's push, when only the default branch's commit is ever served.
8. **The guard holds a bot's push to `content/`, and refuses what it cannot read (delegated ruling 1).**
   - **Who.** The event is a push, and either `github.actor` ends `[bot]` or `github.event.sender.type` is `Bot`. Either is enough. A pull request's run and a person's push pass at once.
   - **What passes.** A deleted branch, which has no commit to read. A push that builds on what the branch held, whose two ends agree outside `content/`, and each of whose commits agrees with its first parent outside `content/`. For a branch the push created, "what the branch held" is its merge base with the default branch.
   - **What is refused.** A forced push. A push whose earlier commit is not in the checkout, or is not an ancestor of the new one. A new branch with no history in common with the default branch. A commit with no parent. Any difference outside `content/`, whether between the two ends or in one commit, so a change and its own revert in one push are refused. Any comparison git cannot make.
   - **How.** `git diff --quiet` with the pathspecs `':(top)'` and `':(top,exclude)content/'`, read by its exit status alone: 0 agrees, 1 differs, anything else is refused. No pipeline decides anything. Every value from the event reaches the script through `env:` and none is written into the script (gh: "Script injections"; "Secure use reference"). The guard prints the actor, the sender's type and which way it went.
   - **Cost:** delegated ruling 1's: other bots. And the guard holds paths, not kinds: a symbolic link committed under `content/` passes it, and whichever story loads `content/` from a checkout refuses anything but a regular file.
   - **Cost:** a commit message that carries one of GitHub's skip directives starts no run, so no guard runs. That gap is Story 1.6's (1-6:755), is closed for the default branch by the ruleset (guide:215), and is Story 3.4's for the App, whose commits must carry none (dw:358).
9. **The guard is the build gate's second step, straight after the checkout, and nothing from the tree runs before it.** The checkout gains `fetch-depth: 0`, as the two history jobs have (ci.yml:139, :330), and keeps `persist-credentials: false`. The guard has an `id`, no `if:` and no `continue-on-error`, and sets `working-directory: .`. When it fails, `setup-go` and the verdict step, which computes the identity too, are skipped by GitHub's default, and the report and post steps run because their condition says `!cancelled()`.
   - **Why here.** The gate is the job that holds the write token, and the verdict it runs is the pushed tree's own program reading the pushed tree's own list. A guard in any other job would leave a bot's tree running in this one.
   - **Cost:** it departs from Story 1.6's note that the guard is "a step inside a listed job, so its failure fails that job and the status" (1-6:760). It still fails its job and the status. See "Earlier instructions this story does not follow".
   - **Cost:** the other twelve jobs still run a refused push's tree, each with a read-only token. They can post nothing. What such a run leaves in the Actions cache is not closed here ("Owed to later stories").
    - **Cost:** a run uses the workflow file of the commit that was pushed (fact 8), so a branch a bot starts from a commit older than this story runs the older workflow, with no guard in it. Such a run posts no status, since the branch is not the default one. An operator's repository begins with one commit generated from the template (guide:19-27), so once the template holds this story no operator's history has such a commit.
10. **The state waits for the guard and the report as well, and the description says which failed.**
    - `STATE` is `success` only when the guard's outcome is `success`, the verdict step's outcome is `success` and it said `success`, and the report step's outcome is `success`. So a `success` status always has its report on the branch, which Story 3.4 relies on (epics:858).
    - `DESCRIPTION` is, in this order: a fixed sentence when the guard did not succeed; "no verdict; see the required-checks step" when the verdict wrote no description; a fixed sentence when the report was not committed; else the verdict's description. Each fixed sentence is under 140 characters and holds none of the words the copy rule forbids (spine:284).
    - Both lines are pinned to the character by the shape tests; `DESCRIPTION` is pinned for the first time.
    - **Cost:** the post step now reads three outcomes where it read one. The verdict is still decided once, by the verdict step (1-6:700); the two additions are facts that step cannot know.
11. **The build gate's permissions become `contents: write` and `statuses: write`, and the token is named in two steps (delegated ruling 2).** The workflow's own `contents: read` stays, and no other job may declare permissions. `github.token` appears exactly twice in the file: in the report step's `env:` and the post step's. `TestTheStatusIsPostedOnceFromTheDefaultBranch` is re-pinned and a new shape test counts the token.
    - **Cost:** delegated ruling 2's. On an operator's repository the guide's ruleset stops this token writing the default branch (guide:197-209); nothing stops it writing another branch or a tag.
    - **Cost:** a ruleset that targets every branch, or one that restricts creating branches, refuses the report's push, and every status then reads `failure`. The guide says to target the default branch alone, and its new section says why that matters (decision 13).
12. **No trigger changes: the report's branch starts no run because of how it is written and what it holds.** The step pushes with the run's own token, and GitHub's page gives exactly that case: "if a workflow run pushes code using the repository's `GITHUB_TOKEN`, a new workflow will not run" (fact 8). The branch's tree holds only reports, so even a person's push to it finds no workflow file at its commit (gh: "Workflows").
    - **Cost:** none. `TestTheTriggersAreEveryPushAndPullRequest` stays as it is.
    - Rejected: `'!conformance-reports'` among the branches, which that test refuses and AD-13's "no path filter and no job-level skip" does not need.
13. **The watch paths are three lines, set on both services, and the guide gains a section for them.**
    ```text
    **
    !/content/
    !/content/**
    ```
    - **Both services,** because "The migrator deploys under the same watch paths and wait-for-CI as the instance" (spine:216).
    - **Three lines,** because the two-line form does not leave `content/` out under git's matcher, which is the one Railway names (fact 9).
    - **Never narrower.** The first line stays `**`: a commit outside `content/` changes the identity, and an instance that was not rebuilt from it could pass no later publish.
    - **The section** is `## Watch paths`, placed after "Protect your default branch" and before "What a deploy does". It gives the three lines in a fenced block, names both services, says why the first line is not narrowed, says where a skipped deployment is listed and that an empty commit no longer redeploys (fact 9), and says of `conformance-reports`: CI writes it, no service is ever connected to it, it is not deleted, and no ruleset targets it. It ends with what has not been seen on Railway. The opening paragraph gains one clause for it (guide:3). `TestTheGuideGivesTheWatchPaths` holds the heading, once and in its place, the block, both service names and the branch's name.
    - **Cost:** the section's "not yet seen" list is a second such list in the guide, beside the last section's. It is kept inside the new section so that this story and Story 2.11's second pull request do not edit the same lines (fact 13).
    - **Cost:** the documentation does not name the place on the screen (fact 9), so the section says what the setting is called, that it is a service's setting, and that Railway's page does not say where.
    - Rejected: `watchPatterns` in a `railway.json`, which Railway stops reading on 1 January 2027 (guide:5); placing the section before "Protect your default branch", which would make "the next two sections" (guide:178) and "these two sections" (guide:217) false.
14. **The workflow's own scripts are run by tests (delegated ruling 3).** A helper in `workflow_test.go` takes a named step's `run:` block out of the file. `guard_test.go` writes that text to a file and runs it under `bash -e`, as the runner does for a step that names no shell, in scratch repositories with the event's values planted in the environment: the 29 cases under "Dev Notes", from the repository's root and again from a subdirectory. `reportstep_test.go` does the same for the report step against a bare repository on disk, reached by pointing `GITHUB_SERVER_URL` and `GITHUB_REPOSITORY` at it: the nine cases. `identity_test.go` runs `ci/build-identity.sh` in scratch repositories and holds its answer for this tree to one computed in Go from `git ls-files` and `crypto/sha256`.
    - **Cost:** `go test ./cmd/requiredchecks` now needs `bash` and `git`, starts some hundreds of short processes and takes seconds, where it took one. The tests cannot skip (Testing standards), so a machine without bash fails them.
    - **Cost:** what the tests cannot show is GitHub's part: the values it gives a bot's push, and that a failed step's outcome reads as the expression expects. Story 3.4's first real push shows both.
15. **The README says what a refusal means and what to do.** The guard cannot take a refused push back (see "For the owner's read"). The CI section gains: what the guard holds and for whom; that a `failure` status with the guard's sentence means a bot pushed outside `content/`, or pushed in a way the guard could not read; and that the operator reverts that push by a pull request before merging anything else, because the next commit to pass would carry it.
    - **Cost:** a rule the operator must follow by hand, which no check enforces.
16. **Every sentence this story makes false is made true in the same commit as the change.** In `ci.yml`: the header's account of the status (:9-14), "no step-level `if:` beyond the three" (:20-21), the gate's comment (:520-525), the checkout's comment about what the token can write (:538-539), and the post step's comment (:552-555). In `workflow_test.go`: the comment on `stepIfs` (:217-220). In the `Dockerfile`: the header (:3). In `.dockerignore`: its first line. In the README: the CI section's first bullet and the Test section, which gains the script. Each new text names what it describes and no story number that a reader of the template would have to look up.
    - **Cost:** none beyond the reading.

### The tests

| Test | Where | Holds |
|---|---|---|
| `TestTheBuildIdentity` | `server/cmd/requiredchecks/identity_test.go` | the script in scratch repositories: `git` and `walk` agree on an export; each planted change of fact 10 changes it or does not, as listed; the refusals; `list`; the usage errors; the answer does not depend on the caller's locale or directory |
| `TestTheBuildIdentityOfThisTree` | the same | `git` mode over the repository equals the same formula computed in Go |
| `TestTheDescriptionCarriesTheBuildIdentity`, `TestTheDescriptionFits` | `requiredchecks_test.go` | the ending, the 68, the 140, for every kind of failure |
| `TestTheReportIsTheVerdict` | the same | the keys and their order, one entry per row in order, `missing`, `unlisted`, the state, the final newline, written on exit 0 and 1 and not on 2, the same bytes twice |
| `TestTheFlagsComeTogether` | the same | each flag missing or malformed is exit 2 with nothing written |
| `TestTheCopyClaimsNothing` | the same | extended to the report's bytes and the workflow's fixed sentences |
| `TestNoStepIsSkipped`, `TestEveryJobRunsItsCheck`, `TestTheStatusIsPostedOnceFromTheDefaultBranch` | `workflow_test.go` | re-pinned: four conditions; the gate's three checking lines; the permissions, `STATE` and `DESCRIPTION` |
| `TestTheGuardComesFirst` | the same | the gate's first step is the checkout, with `fetch-depth: 0` and `persist-credentials: false`; its second is the guard, with an `id`, no `if:`, no `continue-on-error`, its `env:` lines exactly, and no `${{` in its script |
| `TestTheTokenIsNamedInTwoSteps` | the same | `github.token` twice, in the report step and the post step |
| `TestTheReportIsCommittedBeforeTheStatus` | the same | the report step comes after the verdict and before the post step, carries `postIf`, names the branch once, and holds no forced push |
| `TestTheGuardHoldsABotsPush` | `guard_test.go` | the workflow's own guard script, 32 cases (the 29 and three more), from two directories, and REFUSED in the last line of every refusal |
| `TestTheReportStepCommitsTheReport` | `reportstep_test.go` | the workflow's own report script, nine cases |
| `TestTheIgnoreFilesAgree` | `server/cmd/deploysmoke/ignore_test.go` | `.dockerignore` against `.gitignore`; `.git` and `content` named; no allow-list |
| `TestEveryImageIsPinned`, `TestTheImageTakesItsIdentityFromTheTree` | `pins_test.go` | the stage, its three lines, the linker flag on the instance's build alone, and no `ARG` but `EGRESS_PLANT` |
| `TestTheLoggedIdentityIsRead` | `server/cmd/deploysmoke/identity_test.go` | one `starting` line with 64 characters is read; `none`, two lines, no line and a short value are errors |
| `TestTheGuideGivesTheWatchPaths` | `guide_test.go` | decision 13's pins |
| `TestTheBuildIdentityIsChecked`, `TestTheStartingLineCarriesTheBuildIdentity` | `server/cmd/instance` | empty is `none`; 64 lowercase is kept; anything else is refused; the logger writes the key |
| `TestNoConfigurationKeySetsTheBuildIdentity` | `server/config/config_test.go` | no variable's name holds `BUILD` or `IDENTITY`, after the form of `TestNoConfigurationKeyCarriesATenantScope` (:466) |
| the deploy check | the `deploy` job | the release image's identity is the tree's |

## Settled by the record

- **The status's context, token, branch and commit** (1-6:875-882). Unchanged.
- **The report is committed inside the build gate, with the run's own token** (1-6:759). Followed.
- **"The summary must shrink to fit, not the identity"** (1-6:758). Followed.
- **"The build identity is compiled into the image by the same Dockerfile"** (dw:359). Followed.
- **A log key or message the instance writes is added to the logger's lists** (dw:172). Followed in decision 4.
- **The required checks are jobs, and a new check is a job, a row and a `needs:` entry** (1-6:886). This story adds no check: the guard, the identity and the report are steps of the gate, and the identity's and the scripts' tests run in the `test` job.
- **Every publish runs the whole workflow, the iOS job included** (1-6:761). Unchanged and not this story's to shorten.

## Earlier instructions this story does not follow

- **"The inline App guard is a step inside a listed job, so its failure fails that job and the status" (1-6:760).** The guard is a step of the build gate, which is not a listed job. A listed job's failure reaches the status only through the verdict program, and that program is part of the tree a bot's push could have changed. In the gate, the guard's outcome reaches the status through an expression in the workflow file, which the App cannot edit, and it stops the pushed tree's program from running beside the write token (decision 9). The note's purpose, that a refusal fails a job and the status, is kept.
- **"No step-level `if:` beyond the three the shape test names" (ci.yml:20-21).** There are four: the report step carries the post step's condition. The rule's purpose is that no check's step can be skipped while its job reports success; the report step is not a check, and when it does not succeed the status is `failure` (decision 10).
- **"Never compute the state a second time in the post step" (1-6:700).** The verdict's state is still computed once. The post step now also requires the guard's and the report's outcomes, which are not verdicts on the checks (decision 10).

## Tasks / Subtasks

### Preconditions

- [x] **P1.** `origin/main` holds this file's pull request and the status here reads `ready-for-dev`. Whatever else has merged since 5235d84 is read first: Story 3.1's two pull requests and Story 2.11's second (fact 13). The cites that fact names are found again by their quoted text.
- [x] **P2.** `git status -sb` is clean on the development branch the runner names, cut from `main`. `git config --get scaffold.archive` prints the archive's path. `git config user.name` prints the machine account's name.
- [x] **P3.** The gates are green on that tip, locally: the boundary gate and denyscan built to `$SCRATCH` and run on the tree, each read by its own exit status. The seam check prints that all its assertions pass.
- [x] **P4.** A Docker engine answers. Note which builder it has: this machine's has no `buildx`, so a local `docker build` is the legacy builder, and CI's is BuildKit. The `Dockerfile` must build under both, so it uses no `RUN --mount` and no here-document.
- [x] **P5.** `bash --version` and `git --version` print. On a Mac the first is 3.2, and every script this story writes runs under it.
- [x] **P6.** A local Postgres answers for the database tests (`README.md`, "Test").
- [x] **P7.** `go test -count=1 ./cmd/requiredchecks/ ./cmd/deploysmoke/ ./cmd/instance/ ./config/` passes on the tip before anything is changed, from `server/`.

### Working rules

- Paths in anything committed are `$WT`, `$SCRATCH` and `$ARCH`.
- One commit per group, staged by name, with `git branch --show-current` in the same command. Never `git add -A`. Groups F and H commit nothing of their own: their findings are written into Group G's record.
- Every `go build` gets `-o "$SCRATCH/…"`.
- Scans end with `; echo "exit $?"`, use `git grep -P` or `-F`, take file lists as arrays, and are made to find a plant first.
- No file, commit message or pull-request text names another business, the owner, the owner's handle or the archive's address, and none carries a skip directive. No key-shaped text is written whole: a commit hash and a build identity are not key-shaped, and a token never appears.
- The forms scan from the archive is run over every changed file, the commit messages and the pull-request body before the push, after it has been shown to fire on a planted line. Copy what is to be scanned into an empty folder under `$SCRATCH`, plant one line that holds a form, and run `git grep --no-index -n -i -I -P -f "$ARCH/SCAN-FORMS-story-1-7.txt" -- .` there: exit 0 naming the plant; then, the plant deleted, exit 1.
- Before the push: the built boundary gate and denyscan at the tip, and each again with `-history HEAD -exclude origin/main ..`, each read by its own exit status.
- Nothing planted is ever pushed: every mutation of the table below is made in a scratch worktree, and no output that quotes a plant is recorded.
- The workflow file holds no rule identifier of the archived requirement set and no word `TestNoForbiddenTriggerOrFilter` refuses, in a script or a comment (fact 3; fact 10). After every edit to it, run the shape tests, and `actionlint` by hand if the machine has it (`workflow_test.go:16-18`).
- `sprint-status.yaml` moves with the story: `in-progress` at Group A, `review` at Group G.
- One push, when every group is done and every local check passes.

### Group A: the script (AC 1; decisions 1 and 2)

- [x] **A1.** Write `ci/build-identity.sh`, mode 100755, in the form of its two siblings (fact 7). The reference text under "Dev Notes" meets decision 2 and may be kept, bettered or rewritten; decisions 1 and 2 are what bind.
- [x] **A2.** Write `identity_test.go` in `server/cmd/requiredchecks`: a scratch-repository helper of the package's own, with git's configuration shut out (`GIT_CONFIG_GLOBAL=/dev/null`, `GIT_CONFIG_NOSYSTEM=1`, the author and committer in the environment); the script copied into each scratch repository's `ci/`; the cases of the tests table. The planted changes are built in the test, not read from the tree.
- [x] **A3.** `TestTheBuildIdentityOfThisTree`: compute the formula in Go over `git ls-files -z` from the repository's root and compare. Run it once with `LC_ALL` set to a locale the machine has that does not sort as C, and see it still agree.
- [x] **A4.** Run both from `server/` and from the root. Record the tree's identity and its file count in the record.

### Group B: the verdict program (AC 2, AC 3; decision 6)

- [x] **B1.** `main.go`: the three flags, their checks and the usage line; keep each row's result as the loop reads it; the description; the report, marshalled from a struct so the key order is the struct's.
- [x] **B2.** `requiredchecks_test.go`: the helper passes the three flags; the fixtures that read a whole description gain the ending; the new tests of the table. `TestBadArgumentsAreRefused` gains the missing and malformed flags.
- [x] **B3.** Measure again the lengths of fact 2 with the identity appended, and record them.

### Group C: the workflow (AC 2, AC 3, AC 4; decisions 7 to 12, 14, 16)

- [x] **C1.** The gate's checkout gains `fetch-depth: 0`. Its comment says what the token can now write.
- [x] **C2.** The guard step, second, as decision 9 gives it. Its `env:` carries the event's name, `github.actor`, `github.event.sender.type`, `github.event.deleted`, `github.event.created`, `github.event.forced`, `github.event.repository.default_branch`, `github.event.before` and `github.event.after`. Its script is the reference text or better.
- [x] **C3.** The verdict step computes the identity on a line of its own, `identity="$(../ci/build-identity.sh git)"`, so that the script's failure fails the step, then builds and runs the program with `-commit "$GITHUB_SHA"`, `-build-identity "$identity"` and `-report "$RUNNER_TEMP/report.json"`.
- [x] **C4.** The report step, `id: report`, between the verdict and the post step, with the post step's `if:` to the character, `working-directory: .`, and `GH_TOKEN` in its `env:`.
- [x] **C5.** The post step's `STATE` and `DESCRIPTION` as decision 10 gives them. The gate's permissions as decision 11 gives them.
- [x] **C6.** `workflow_test.go`: the helper that takes a step's `run:` block out of the file by the step's `id`; the re-pins; the three new shape tests. `guard_test.go` and `reportstep_test.go`, each running the workflow's own text.
- [x] **C7.** The comments of decision 16 that sit in the workflow and in `workflow_test.go`.
- [x] **C8.** Run the whole package. Then read the file once as GitHub will: the guard's failure must skip two steps, `setup-go` and the verdict, and on a push to the default branch run two, the report and the post.

### Group D: the image, the instance and the deploy check (AC 1; decisions 3, 4, 5)

- [x] **D1.** `server/cmd/instance/identity.go`, the `starting` line, the logger's two lists, and the two tests. `server/config/config_test.go`'s test.
- [x] **D2.** `.dockerignore`, rewritten as decision 3 gives it, and `TestTheIgnoreFilesAgree`. Check that no tracked file matches a line of it: `git ls-files -ci --exclude-standard` prints nothing today, and the new file must leave `walk` over a build context equal to `git` over the tree.
- [x] **D3.** The `Dockerfile`: the `identity` stage first; the second build of the instance; the header. `TestTheImageTakesItsIdentityFromTheTree`.
- [x] **D4.** `server/cmd/deploysmoke/identity.go` and its test; `run.go` reads the release instance's log before the containers are removed and compares.
- [x] **D5.** Build the image locally and read the identity off the instance's `starting` line by hand, once, before trusting the check.

### Group E: the guide and the README (AC 6; decisions 13, 15, 16)

- [x] **E1.** `docs/setup-guide.md`: the section and the opening paragraph's clause. Every Railway statement in it carries its page, in the guide's own way of citing (guide:7). `TestTheGuideGivesTheWatchPaths`. The guide's other tests stay green: the walk's five headings, the links, the variable tables.
- [x] **E2.** `README.md`: the CI section and the Test section.

### Group F: proofs

- [x] **F1.** The mutation table, every row, in a scratch worktree: (a) and (b), recorded by row number with the test that went red and the line that named the fault.
- [x] **F2.** The deploy check, locally, from a scratch worktree of the branch's tip (`git worktree add --detach "$SCRATCH/wt" HEAD`; the runner's own worktree holds a folder that is not tracked). Record its verdict lines. If Docker runs in a virtual machine here, the check needs its `-work` directory where that machine can read it, and outside the tree (3-1's record of the same).
- [x] **F3.** The whole of CI's local half: formatting, `go vet`, `go test -race ./...` with `INSTANCE_REQUIRE_DB=1`, the seam check, both gates.
- [ ] **F4.** After the push, read the pull request's two runs. In the push run's build gate: the guard's line saying the push is not a bot's; the identity; the verdict's description ending in it. In the `deploy` job: the line saying the image's identity is the tree's, under CI's builder. Record the identity and the two run numbers.
  - Left unticked here: it can only be read once this file is pushed, and a push to record it would change the identity it records. What it showed is in the pull request's description, for the review step.

### Group G: the record

- [x] **G1.** This file's Dev Agent Record: what was built, what each proof showed, what differs from this file and why. `deferred-work.md`: dw:77 and dw:359 marked closed by this story, and the items under "Owed to later stories" added. The owner-queue file: anything new for the owner, and what is done marked with its date.
- [x] **G2.** `sprint-status.yaml`: this story's row to `review`, both `last_updated` lines.

### Group H: after the merge

Not done by development, which does not merge. The code review step merges, then reads and ticks these four.

The report and post steps run only for a push to the default branch, so their first real run is the merge of this story's own pull request. Whichever session is running then reads it, and the code review step checks that it was read.

- [x] **H1.** The run on `main` for the merge commit ends green. Its status reads `success`, and its description ends `; build ` and 64 characters equal to F4's identity for that tree. Read 25 December 2026, after the merge of pull request 17 as 8121c68: run 51609565883 on `main` ended green; the `conformance` status reads `success`, posted by `github-actions[bot]`, and its description is "14 of 14 required checks passed; build 4779aaadd1a176f42c94d92a514b17ce0ae8a6e46d6171da967720d17377a0d6", which is the formula's answer over that tree's 1,449 files when the script is run here in git mode. (F4's identity in the pull request was the branch's tree before four merges of `main`.)
- [x] **H2.** `conformance-reports` exists, with one commit that has no parent, authored by `github-actions[bot]`, holding `<merge commit>/report.json` and nothing else. The report's `commit`, `build_identity` and `state` are the status's. Read 25 December 2026: the branch holds one commit, fb51862, with no parent, author and committer `github-actions[bot]`, subject "report for 8121c6881ae6efa456817ca9b79d4dbf1252eb51", and one file, `8121c6881ae6efa456817ca9b79d4dbf1252eb51/report.json`. The report's `commit`, `build_identity` and `state` (`success`) are the status's; its fourteen checks each read `success` and `unlisted` is empty.
- [x] **H3.** No workflow run exists for the report's commit or for the `conformance-reports` branch (`gh run list --branch conformance-reports` prints nothing). Read 25 December 2026: it prints nothing, and `gh run list --commit fb51862…` prints nothing.
- [x] **H4.** If the report step failed, the status reads `failure` and `main` is red: fix forward at once, in a pull request of its own, and record what GitHub answered. This is the one part of the story no local test can run. Read 25 December 2026: the report step did not fail. Its log reads "committed the report for 8121c6881ae6efa456817ca9b79d4dbf1252eb51" at the first attempt, and the status step's reads "posted conformance: success" at the first attempt; nothing to fix forward.

### Review Findings

Code review of 25 December 2026, on Fable 5.1. Three reviewers in parallel, once (the Blind Hunter, the Edge Case Hunter and the Acceptance Auditor), 24 raw findings, merged into 18, and one of the review's own from the mutation runs. Each was read against the tree before it was rated.

- [x] [Review][Decision] Delegated ruling 2's cost reaches pull-request runs — taken as review ruling 1, option A kept; recorded for the owner under decision 2 of the owner-queue file.
- [x] [Review][Decision] A bot's merge of the default branch is refused by the first-parent rule — taken as review ruling 2, the rule kept; owed to Story 3.4 in `deferred-work.md`.
- [x] [Review][Patch] `.dockerignore` can keep a tracked file out of the build context in a form `.gitignore` allows, and no test saw it [`server/cmd/deploysmoke/ignore_test.go`] — Docker's patterns know neither a directory from a file (`**/build` keeps out a tracked file named `build`; `content` a tracked root file of that name) nor a tracked file from an ignored one. `TestTheIgnoreFilesAgree` now reads every `.dockerignore` line as Docker does over every tracked file, with planted controls for each form of line; mutation rows 41 and 42.
- [x] [Review][Patch] `ci/build-identity.sh` in `git` mode hashed an unmerged index once per stage and exited 0 [`ci/build-identity.sh`] — reproduced: a conflicted path listed three times, `files=4`, an identity no formula gives. The script refuses an index that holds an unmerged path; `TestTheBuildIdentity` plants a conflicted merge; mutation row 43.
- [x] [Review][Patch] The guide said a report is committed for every push to the default branch, passed or failed [`docs/setup-guide.md`, "Watch paths"] — a push the guard refused reaches no verdict and gets none, as the README says. One sentence added.
- [x] [Review][Patch] `TestTheLoggedIdentityIsRead` accepted the generic "not 64 characters" sentence for `none` as well as the dedicated one [`server/cmd/deploysmoke/identity_test.go`] — found by the review's mutation run (row 36, in the form that drops the sentence about the linker's flag). The `none` case now expects that sentence; mutation row 44.
- [x] [Review][Patch] The guard stands only while the App cannot edit the workflow file, and no record of this story said so — fact 8 and the spine (spine:166) give the App no Workflows permission; written into `deferred-work.md` for Story 3.4 and into the owner-queue file.
- [x] [Review][Patch] An App that pushed with a user-to-server token would arrive as a person — written into `deferred-work.md` for Story 3.4: the App pushes with its installation token.
- [x] [Review][Patch] The owner-queue file and the tests table said 29 planted pushes where the code holds 32 — both corrected; decision 14's 29 stands as the create step's text, with the departure declared in the record.
- [x] [Review][Patch] `TestTheIgnoreFilesAgree` reads the repository, which the testing standards allowed to one test alone — the standard now names both.
- [x] [Review][Patch] The controls of `TestTheImageTakesItsIdentityFromTheTree` plant into the live `Dockerfile`'s text, against the testing standards' "never from the live file" — declared below under "What the review leaves as it found it"; each control checks its anchor occurs once, and a rewrite over a fixed text would change nothing the test proves.
- [x] [Review][Defer] The guide forbids every ruleset on `conformance-reports`, and a bot's deletion of a branch passes the guard, so the record Story 3.4 reads is deletable by anything holding `contents: write` [`docs/setup-guide.md`] — deferred to the owner's read and Story 12.6: a ruleset that only restricts deletions and force pushes would not refuse the report step's fast-forward push, but none has been tested.
- Dismissed, 7: the report step's sleep after its last attempt (the post step has the same, since Story 1.6); a local deploy check in a worktree that holds `.autopilot/` fails on the identity (the check is run from a scratch worktree, as task F2 says, and the message names the cause); symbolic links and gitlinks under `content/` pass the guard (decision 8's cost, already owed to the story that loads `content/`); `walk` mode's exit code for an unreadable file is the hasher's (the `Dockerfile`'s check still fails the build); three absence checks without a planted control (`${{` absent from two scripts, no `planted` file: string checks that cannot fail silently); decision 2's "one call" of the hasher (`xargs` may split past the argument limit; the lines are sorted afterwards, so the answer is the same); and the Acceptance Auditor's doubt that mutation row 29 would not go red on its named cases (it did: the file, the link and the submodule named `content`).

## Guards made to fail on purpose — the mutation table

Each row is run twice: (a) with the mutation, the named test or check must fail and name the fault; (b) restored, it must pass. A row whose (a) passes is a finding, not a result. Every row is run in a scratch worktree.

| # | Mutation | Must fail |
|---|---|---|
| 1 | The script prints the hashes without their paths | `TestTheBuildIdentity`: the renamed file and the exchanged contents; `TestTheBuildIdentityOfThisTree` |
| 2 | `LC_ALL=C` taken out of the script | `TestTheBuildIdentityOfThisTree`, run under a locale that sorts otherwise (task A3; on a machine with no such locale, record that) |
| 3 | The script no longer leaves `content/` out | `TestTheBuildIdentity`: files under `content/` |
| 4 | The script leaves out any path with a `content` directory in it | `TestTheBuildIdentity`: `server/content/x` |
| 5 | The script no longer refuses a path that is not a regular file | `TestTheBuildIdentity`: the symbolic link, and the tracked file missing from the working tree |
| 6 | `walk` no longer prunes `.git` | `TestTheBuildIdentity`: the worktree whose `.git` is a file |
| 7 | The script picks its mode from whether `.git` exists when none is given | `TestTheBuildIdentity`: the usage errors |
| 8 | The linker flag taken off the instance's build | `TestTheImageTakesItsIdentityFromTheTree`; the deploy check: `none` |
| 9 | `.dockerignore` gains `docs` | the deploy check: the two identities differ |
| 10 | `.dockerignore` loses `**/node_modules` | `TestTheIgnoreFilesAgree` |
| 11 | The `Dockerfile` declares `ARG BUILD_IDENTITY` | `TestTheImageTakesItsIdentityFromTheTree` |
| 12 | The instance's check accepts capitals | `TestTheBuildIdentityIsChecked` |
| 13 | `build_identity` taken out of `allowedKeys` | `TestTheStartingLineCarriesTheBuildIdentity` |
| 14 | The description without the identity | `TestTheDescriptionCarriesTheBuildIdentity` |
| 15 | The summary cut to 140, not 68 | `TestTheDescriptionFits` |
| 16 | The report lists only the rows that failed | `TestTheReportIsTheVerdict` |
| 17 | The report written on exit 2 | `TestTheFlagsComeTogether` for a bad flag; `TestTheReportIsTheVerdict` for a bad checks file and a bad `NEEDS_JSON` |
| 18 | A date added to the report | `TestTheReportIsTheVerdict`: the same bytes twice |
| 19 | The guard moved below `setup-go` | `TestTheGuardComesFirst` |
| 20 | The guard given `continue-on-error: true` | `TestNoJobIsSkippedOrAdvisory`, which stands today (`workflow_test.go:191`) and refuses the words anywhere; `TestTheGuardComesFirst` |
| 21 | `steps.guard.outcome == 'success'` taken out of `STATE` | `TestTheStatusIsPostedOnceFromTheDefaultBranch` |
| 22 | The gate's permissions back to `contents: read` | `TestTheStatusIsPostedOnceFromTheDefaultBranch` |
| 23 | `GH_TOKEN` added to the verdict step | `TestTheTokenIsNamedInTwoSteps` |
| 24 | The report step moved below the post step | `TestTheReportIsCommittedBeforeTheStatus` |
| 25 | The guard reads the sender's type alone | `TestTheGuardHoldsABotsPush`: a `[bot]` login with sender type `User`, code changed |
| 26 | The guard reads the login alone | the same: sender type `Bot`, a login without the suffix, code changed |
| 27 | The guard compares the two ends only | the same: a change and its revert |
| 28 | The guard's pathspecs without `top` | the same, from the subdirectory: a content-only push is refused |
| 29 | The guard's exclusion written `content` with no slash | the same: `content/` replaced by a file, or by a link, named `content` |
| 30 | The guard lets a forced push through | the same: the forced push that would otherwise pass |
| 31 | The guard drops the ancestor check | the same: the content-only rewind |
| 32 | The guard treats a failed `git diff` as agreement | the same: a commit whose tree is missing |
| 33 | The report step tries once | `TestTheReportStepCommitsTheReport`: refused once |
| 34 | The report step commits even when nothing changed | the same: the same report again |
| 35 | The report step pushes with force | `TestTheReportIsCommittedBeforeTheStatus` |
| 36 | The deploy check's reader accepts `none` | `TestTheLoggedIdentityIsRead` |
| 37 | `!/content/` taken out of the guide's block | `TestTheGuideGivesTheWatchPaths` |
| 38 | The guide's section moved above "Wait for CI" | the same |
| 39 | `\|\| true` taken off the guard's listing of files | `TestTheGuardHoldsABotsPush`: thousands of files changed; the step fails without saying REFUSED |
| 40 | A failed fetch ends the report step | `TestTheReportStepCommitsTheReport`: a fetch that fails once |
| 41 | `.dockerignore` and `.gitignore` both name `static`, a tracked directory, in agreement | `TestTheIgnoreFilesAgree`: the line keeps a tracked file out of the build context (code review) |
| 42 | `.dockerignore` gains `docs` | `TestTheIgnoreFilesAgree`, before Docker is started (code review; row 9 at the test) |
| 43 | The unmerged-index refusal taken out of the script | `TestTheBuildIdentity`: an unmerged index (code review) |
| 44 | The deploy check's reader drops its sentence for `none` | `TestTheLoggedIdentityIsRead` (code review) |
| 45 | A fixed sentence of `DESCRIPTION` gains the word "safe" | `TestTheCopyClaimsNothing` (code review) |
| 46 | The identity's line taken out of the verdict step | `TestEveryJobRunsItsCheck` (code review) |
| 47 | A configuration variable named `INSTANCE_BUILD_IDENTITY` | `TestNoConfigurationKeySetsTheBuildIdentity` (code review) |
| 48 | `git` mode lists with `find` | `TestTheBuildIdentity`: git reads the tracked files alone (code review) |
| 49 | The deploy check's reader takes the first of two `starting` lines | `TestTheLoggedIdentityIsRead` (code review) |

Rows 30 and 31 bite only on the cases as listed. A forced push that rewrites history is refused by the ancestor check as well, and a rewind that drops a code commit by the comparison of the two ends, so each case is planted to break one rule alone.

## Dev Notes

### Traps

- **A command substitution inside another command's argument does not fail the step.** `echo "identity=$(script)"` succeeds when the script fails. The assignment on a line of its own does fail (task C3). The verdict program's check of the 64 characters is the second line of defence, not the first.
- **A linker flag for a variable that is never read is dropped without a word** (fact 6). The instance must read `buildIdentity` on its way to the `starting` line, and the deploy check's `none` is what shows a build that lost the flag.
- **The first build of the instance carries no identity.** The second overwrites it (decision 3). Do not tidy the two into one without moving the identity's copy above the first build, which makes every commit recompile.
- **`docker build -f` from outside the context rewrites `.dockerignore`** (fact 10). The image is always built with the `Dockerfile` at the context's root, as the deploy check and Railway both do.
- **A line of the workflow that holds the text `paths:` or `tags:` turns a shape test red, in a script or a string** (fact 3). So does `${{ secrets.` in a comment inside `run:`. A script line with ` # ` in it is cut there by the tests' reader and cannot be pinned whole.
- **The boundary gate reads the whole workflow file for tokens shaped like the archived requirement set's rule identifiers** (fact 10). "AD-13" and "FR-90" are not of that shape; one of nine capital letters, a hyphen and two digits standing alone is (`server/cmd/boundary/patterns.go:57`).
- **`git diff --quiet` answers 0, 1 or more than 1.** Only 0 is agreement. A script under `set -e` that calls it bare dies on 1 before it can say why, so the reference text collects the status.
- **`git diff A B | grep` and `git log --name-only` both fail open:** a pipeline's status is its last command's unless `pipefail` is set, and a merge commit lists no file. Neither is used.
- **The guard runs with `working-directory: .`, and the tests also run it from a subdirectory**, because the workflow's default directory is `server` and a pathspec without `top` means something else there (mutation row 28).
- **`github.actor` and the event's sender survive a re-run** (fact 8). A person who re-runs a bot's refused push gets the same refusal.
- **A pull request opened by a person from a branch a bot pushed runs that branch's code in the build gate**, because a pull request's run is not a push. The red `build gate (push)` on that branch is the warning. Do not open a pull request from a branch whose push the guard refused.
- **The report step's remote is built from `GITHUB_SERVER_URL` and `GITHUB_REPOSITORY`.** The test points both at a directory on disk. No variable of the story's own names the remote: one would be a way to send the report elsewhere.
- **`git ls-remote --exit-code` answers 2 for "no such branch" and something else for "no answer"** (measured). Only 2 may lead to a first commit with no parent; anything else is tried again.
- **The instance's tests start the test binary's own `main` with a test flag** (fact 6). Nothing in the identity's code may parse arguments.
- **`server/cmd/deploysmoke/supplier_test.go` refuses the words "conformance upload" in any Go file under `server/` that is not a test.** The report is committed to the operator's own repository and is uploaded nowhere; do not describe it with that phrase.
- **The copy rule covers the report and every sentence the status can carry** (spine:284): no "compliant", "safe", "certified", and no percentage.
- **Story 3.1 may have added a fourteenth job** (fact 13). Nothing here counts jobs, but the fixtures of `requiredchecks_test.go` do.

### Testing standards

- Go tests sit beside what they test, read files by relative path from the package, and plant from fixed in-test text, never from the live file. The two tests that run the workflow's scripts are the exception by design: the text they run is the workflow's own, taken from the file.
- A test added here runs in the `test` job with the race detector. No test may skip: a machine without `bash` or `git` fails.
- Every absence test has a planted control.
- A scratch repository shuts out the machine's git configuration and names its author in the environment; no test reads or writes the repository it runs in, but for `TestTheBuildIdentityOfThisTree` and `TestTheIgnoreFilesAgree`, which only read (the second lists the tracked files).
- The deploy check is run locally before the pull request and read in CI after it.

### Reference texts, run on 24 December 2026

These three are what fact 10 measured. They are a starting point that is known to work under bash 3.2 and under the Go image's bash 5, and the decisions are what bind. Each is shown as it ran; the workflow's two go inside `run: |` blocks, indented.

**`ci/build-identity.sh`** (the body; the comment block is the developer's to write):

```bash
#!/usr/bin/env bash
set -euo pipefail
export LC_ALL=C
cd "$(dirname "$0")/.."

usage() { echo "usage: build-identity.sh git|walk [list]" >&2; exit 2; }
mode="${1:-}"
form="${2:-identity}"
case "$mode" in git | walk) ;; *) usage ;; esac
case "$form" in identity | list) ;; *) usage ;; esac
[ "$#" -le 2 ] || usage

if command -v sha256sum >/dev/null 2>&1; then hasher=(sha256sum); else hasher=(shasum -a 256); fi

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

if [ "$mode" = git ]; then
	git ls-files -z >"$tmp/found"
else
	find . -path ./.git -prune -o -type d -path ./content -prune -o ! -type d -print0 >"$tmp/found"
fi

n=0
: >"$tmp/names"
while IFS= read -r -d '' p; do
	p="${p#./}"
	case "$p" in content/*) continue ;; esac
	case "$p" in *$'\n'* | *$'\r'* | *\\*)
		echo "build-identity: a path holds a newline, a carriage return or a backslash" >&2
		exit 1
		;;
	esac
	if [ -L "$p" ] || [ ! -f "$p" ]; then
		echo "build-identity: not a regular file: $p" >&2
		exit 1
	fi
	printf './%s\0' "$p" >>"$tmp/names"
	n=$((n + 1))
done <"$tmp/found"
if [ "$n" -eq 0 ]; then
	echo "build-identity: no file to hash" >&2
	exit 1
fi

xargs -0 "${hasher[@]}" <"$tmp/names" | sed 's|^\([0-9a-f]\{64\}\)  \./|\1  |' | sort >"$tmp/list"
good="$(grep -c '^[0-9a-f]\{64\}  .' "$tmp/list" || true)"
if [ "$good" -ne "$n" ] || [ "$(wc -l <"$tmp/list" | tr -d ' ')" -ne "$n" ]; then
	echo "build-identity: the hasher did not answer for every file" >&2
	exit 1
fi
echo "build-identity: mode=$mode files=$n" >&2
if [ "$form" = list ]; then
	cat "$tmp/list"
else
	"${hasher[@]}" <"$tmp/list" | cut -c1-64
fi
```

Each path is hashed as `./path` and the prefix is taken off the line afterwards, so a file whose name opens with a hyphen is never read as an option.

**The guard's script.** Its `env:` gives it `EVENT`, `ACTOR`, `SENDER_TYPE`, `DELETED`, `CREATED`, `FORCED`, `DEFAULT_BRANCH`, `BEFORE` and `AFTER`:

```bash
set -euo pipefail
if [ "$EVENT" != push ]; then
  echo "not a push: nothing to hold"
  exit 0
fi
bot=no
case "$ACTOR" in *'[bot]') bot=yes ;; esac
if [ "$SENDER_TYPE" = Bot ]; then bot=yes; fi
echo "pushed by $ACTOR (sender type: ${SENDER_TYPE:-none given})"
if [ "$bot" = no ]; then
  echo "not a bot's push: nothing to hold"
  exit 0
fi
if [ "$DELETED" = true ]; then
  echo "a bot deleted a branch: no commit to read"
  exit 0
fi
refuse() {
  echo "REFUSED: $1"
  exit 1
}
if [ "$FORCED" = true ]; then refuse "a bot forced the branch"; fi
git cat-file -e "$AFTER^{commit}" 2>/dev/null || refuse "the pushed commit is not in the checkout"
if [ "$CREATED" = true ]; then
  base="$(git merge-base "$AFTER" "origin/$DEFAULT_BRANCH" 2>/dev/null)" || refuse "the new branch shares no history with the default branch"
else
  git cat-file -e "$BEFORE^{commit}" 2>/dev/null || refuse "the commit the branch held before the push is not in the checkout"
  git merge-base --is-ancestor "$BEFORE" "$AFTER" || refuse "the push does not build on what the branch held"
  base="$BEFORE"
fi
# 0: the two trees agree outside content/. 1: they differ there. Anything else is refused.
outside() {
  local rc=0
  git diff --quiet "$1" "$2" -- ':(top)' ':(top,exclude)content/' || rc=$?
  case "$rc" in
    0) return 1 ;;
    1) return 0 ;;
    *) refuse "git could not compare $1 with $2" ;;
  esac
}
if outside "$base" "$AFTER"; then
  git diff --name-status --no-renames "$base" "$AFTER" -- ':(top)' ':(top,exclude)content/' | head -n 20 || true
  refuse "the push changes a file outside content/"
fi
commits="$(git rev-list "$base..$AFTER")" || refuse "git could not list the push's commits"
count=0
for c in $commits; do
  parent="$(git rev-parse --verify --quiet "$c^1")" || refuse "commit $c has no parent"
  if outside "$parent" "$c"; then refuse "commit $c changes a file outside content/"; fi
  count=$((count + 1))
done
echo "held to content/: $count commits, nothing outside it"
```

The one pipeline in it only prints which files differ, after the decision is made. Its `|| true` matters: with many files `head` closes the pipe, `git` dies of it, and under `pipefail` the step would end there without its sentence.

The 29 cases it was run against, each a bot's push unless it says otherwise, with the answer wanted:

| Passes (exit 0) | Refused (exit 1) |
|---|---|
| one commit under `content/` | a code change in the last commit |
| the same push by a person | sender type `Bot`, a login without the suffix, code changed |
| an event that is not a push | a `[bot]` login, sender type `User`, code changed |
| a `[bot]` login with sender type `User`, content only | a `[bot]` login, no sender type, code changed |
| a person's push that changes code | a code change and its revert in one push |
| a deleted branch | a file moved from `server/` into `content/` |
| a new branch with a commit under `content/` | `content/` replaced by a file named `content` |
| a merge of two lines that each change only `content/` | `content/` replaced by a symbolic link |
| | a directory whose name only begins with `content` |
| | `server/content/x` |
| | a workflow file |
| | an earlier commit the checkout does not hold |
| | an earlier commit of all zeros on a push that is not a creation |
| | a push marked forced that is otherwise content only and builds on what the branch held |
| | a new branch with a code commit |
| | a new branch with no history in common |
| | a content-only rewind not marked as forced |
| | a merge that brings code in through its second parent |
| | a default branch's name holding a space, a quote and a command |
| | several thousand files changed, REFUSED still the last line |
| | a range one of whose commits has its tree object missing from the checkout |

**The report step's script.** Its `env:` gives it `GH_TOKEN`; the runner gives it the rest:

```bash
set -euo pipefail
report="$RUNNER_TEMP/report.json"
if [ ! -s "$report" ]; then
  echo "no report was written: nothing to commit"
  exit 1
fi
branch=refs/heads/conformance-reports
remote="${GITHUB_SERVER_URL}/${GITHUB_REPOSITORY}.git"
# The token goes to git as a header in the environment, never on a command line.
export GIT_CONFIG_COUNT=1
export GIT_CONFIG_KEY_0=http.extraheader
export GIT_CONFIG_VALUE_0="AUTHORIZATION: basic $(printf 'x-access-token:%s' "$GH_TOKEN" | base64 | tr -d '\n')"
export GIT_AUTHOR_NAME='github-actions[bot]' GIT_AUTHOR_EMAIL='41898282+github-actions[bot]@users.noreply.github.com'
export GIT_COMMITTER_NAME="$GIT_AUTHOR_NAME" GIT_COMMITTER_EMAIL="$GIT_AUTHOR_EMAIL"
work="$RUNNER_TEMP/conformance-reports"
rm -rf "$work"
git init --quiet "$work"
cd "$work"
blob="$(git hash-object -w "$report")"
for attempt in 1 2 3; do
  parent=""
  seen=0
  git ls-remote --exit-code "$remote" "$branch" >/dev/null || seen=$?
  case "$seen" in
    0)
      if ! git fetch --quiet --depth 1 "$remote" "$branch"; then
        echo "the branch could not be fetched (attempt $attempt of 3)"
        sleep $((attempt * 10))
        continue
      fi
      parent="$(git rev-parse FETCH_HEAD)"
      git read-tree "$parent"
      ;;
    2) git read-tree --empty ;;
    *)
      echo "the remote did not answer (attempt $attempt of 3)"
      sleep $((attempt * 10))
      continue
      ;;
  esac
  git update-index --add --cacheinfo "100644,$blob,$GITHUB_SHA/report.json"
  tree="$(git write-tree)"
  if [ -n "$parent" ] && [ "$tree" = "$(git rev-parse "$parent^{tree}")" ]; then
    echo "the report for $GITHUB_SHA is already on the branch"
    exit 0
  fi
  if [ -n "$parent" ]; then
    commit="$(git commit-tree "$tree" -p "$parent" -m "report for $GITHUB_SHA")"
  else
    commit="$(git commit-tree "$tree" -m "report for $GITHUB_SHA")"
  fi
  if git push --quiet "$remote" "$commit:$branch"; then
    echo "committed the report for $GITHUB_SHA"
    exit 0
  fi
  echo "the push was refused (attempt $attempt of 3)"
  sleep $((attempt * 10))
done
exit 1
```

The nine cases, against a bare repository on disk with `sleep` replaced so that nothing waits: no report file (exit 1); no branch yet (a commit with no parent, one file); the same report again (exit 0, still one commit); a second commit's report (a child commit, two files); a changed report for the same commit (the file replaced, a third commit); a push refused once by the repository's own hook (exit 0 on the second try); refused three times (exit 1); a remote that is not there (exit 1); a fetch that fails once, by a `git` put first on the path (exit 0 on the second try). A machine whose git has `safe.bareRepository` set to `explicit` refuses `git -C` into the bare repository, so a test reads it with `--git-dir`. What no test here shows is the header authenticating to GitHub: Group H is where that is seen.

### References

- The spine: AD-13 (spine:160-169), AD-20 (spine:216), AD-21 (spine:222), the Consistency Conventions (spine:274, :276, :283, :284), the deploy table (spine:360), the tree (spine:375).
- The epics: Story 3.3 (epics:828-843), Story 3.4 (epics:845-862), Story 11.4 (epics:2019), Story 12.6 (epics:2134-2137), FR-57 (epics:133), FR-89 (epics:171), FR-90 (epics:172).
- Story 1.6, in the archive: what it owes this story (1-6:757-761) and Story 3.4 (1-6:762-765); its decisions 3 to 9 (1-6:875-896); its trap on the state (1-6:700).
- `deferred-work.md`: dw:77, dw:172, dw:358, dw:359, dw:396.
- GitHub's pages, by title, as fact 8 cites them; Railway's, by path, as fact 9 cites them.

## Owed to later stories

- **Story 3.4.**
  - One real push by the instance's App that changes a file outside `content/`, on a scratch branch, with the status and the guard's log read (delegated ruling 3; the owner-queue file's test). The same push shows what `github.actor` and `sender.type` hold for an App.
  - The report is at `<commit>/report.json` on `conformance-reports`, and its `build_identity` and `state` are decision 6's. The App can write that branch, since it holds Contents write, and cannot write a status, since it holds statuses read only (spine:166). So the identity the instance trusts is the one in the status's description, and the report is checked against it.
  - The running binary's identity is the instance's `buildIdentity`; `none` can pass nothing.
  - A publish made between a code commit's merge and its deploy is checked against a binary that is not yet the one CI named, and waits.
  - The App's commits carry no skip directive, the App joins the ruleset's bypass list (dw:358), and Railway is expected to hold its pushes for approval (dw:396; Railway's page speaks of a repository's members and not of an App). GitHub's push rulesets can refuse a path at the push itself, on the Team plan and for a private or internal repository (gh: "Available rules for rulesets", restrict file paths; "About rulesets"); whether that can stand beside the App's bypass is Story 3.4's to read.
  - This repository's tag ruleset refuses every tag's creation, with no bypass (fact 14), and Story 3.4 tags `revision-<id>` (epics:858).
- **Whichever story first loads `content/` from a checkout.** It refuses anything under `content/` that is not a regular file (decision 8).
- **Story 11.3.** Its walk sets the watch paths the guide's new section gives, on both services (epics:2001).
- **Story 11.4.** Its walk can end at the report from now on (fact 12).
- **Story 12.6.** The report keeps its branch and its path and gains its content; the CI artefact; the branch's growth (decision 7).
- **Any story that rebuilds the workflow's last job.** Delegated ruling 2's option B.
- **Unplaced.** A refused push's other jobs run its tree with a read-only token and can write the Actions cache, which later runs on the same branch read (decision 9). Nothing in AD-13 covers it. It goes into `deferred-work.md` at Group G for the owner to place.
- **The owner.** What the owner-queue file lists: three delegated rulings to ratify, the watch paths to set on his own test project, and four things to see.

## Dev Agent Record

### Agent Model Used

Claude Opus 5.6 (`claude-opus-5-6`), 24 and 25 December 2026, in one unattended session on `story/3-3-develop`.

Code review: Claude Fable 5.1 (`claude-fable-5-1`), 25 December 2026, in one unattended session on the same branch.

### Debug Log References

**The story against the tree, before the first edit.** `git diff 5235d84 HEAD` held documents only (Stories 3.2's and 3.3's files and one changeset), so every cite of code, workflow, guide and README stood as written, and nothing in this file was corrected. Neither Story 3.1's pull requests nor Story 2.11's second had merged: there are thirteen jobs and rows, and no `server/lexiconcheck` row. P1 to P7 held; the Docker engine is a virtual machine with the legacy builder and no `buildx`.

**The lengths of fact 2 with the identity appended (task B3).** Every check passing, 103 characters, 31 of them before the identity. One failed job, 118. One missing, 117; one skipped, 119; one cancelled, 121; one unknown, 126. All thirteen failed, skipped, cancelled or unknown: 140, the summary cut to 68. The longest summaries of the tests: 140.

**The identity (task A4).** At the validated code's commit, 0958ac5: `b74448b550e7b9c5a0378e38bd5fb7444d5099e7d6e2bd3387f7e57d9e892226` over 1,414 files, and the release image built from that commit logged the same. At 25cf947 the script gave one answer under bash 3.2 on macOS and under bash 5.2 in the pinned Go image on Linux. This record changes the identity, as every tracked file outside `content/` does; the pushed commit's is in the pull request.

**The mutation table (task F1).** Run by one script in a scratch worktree: each row's edit made, its test run, the file restored byte for byte, the test run again; `git status` clean at the end. (a) is red and names the fault, (b) is green, for every row but 2 as written.

| Rows | (a) went red in | Result |
|---|---|---|
| 1 | `TestTheBuildIdentity` (renamed, exchanged, and others); `TestTheBuildIdentityOfThisTree` | as listed |
| 2 | `TestTheBuildIdentity`, "the caller's directory and locale change nothing" | **a finding:** the test the table names stayed green. The lines sort by hash first, so a locale only shows between files of the same bytes, and this tree's such files happen to sort alike in the locale used (`fa_IR`). The scratch repository plants three files of the same bytes that do not, and that case is what holds the row. On a machine with no locale that sorts otherwise (the Go image's Debian) nothing does |
| 3, 4, 5, 6, 7 | `TestTheBuildIdentity`, the case named | as listed |
| 8 | `TestTheImageTakesItsIdentityFromTheTree`; the deploy check: "the instance logged build_identity=none" | as listed |
| 9 | the deploy check: "the image's build identity is … and the tree's is …" | as listed; `TestTheIgnoreFilesAgree` refuses it too |
| 10, 11, 12, 13 | the test named | as listed |
| 14, 15, 16, 17, 18 | the test named; 17 in both tests | as listed |
| 19, 20, 21, 22, 23, 24 | the test named; 20 in both tests | as listed |
| 25, 26, 27, 28, 29, 30, 31, 32, 39 | `TestTheGuardHoldsABotsPush`, the case named; 28 from the subdirectory | as listed |
| 33, 34, 40 | `TestTheReportStepCommitsTheReport`, the case named | as listed |
| 35 | `TestTheReportIsCommittedBeforeTheStatus` | as listed |
| 36, 37, 38 | the test named | as listed |

Nine more rows were run the same way, each red and then green: `--ignore-submodules=none` taken out (the submodule case); a commit with no parent passed over (the unrelated merge); the report's outcome taken out of `STATE`; the guard's sentence shown only for `failure`, not for `skipped`; `docs` in `.dockerignore` against `TestTheIgnoreFilesAgree`; the report left behind when the output cannot be written; a refused identity that does not stop the start; the guard's exclusion written `content/` (the submodule named `content`); the nested `.gitignore`'s line taken out of `.dockerignore`. After the validation round's corrections the 24 rows whose files had changed in substance were run again with the same results, row 2 included; the rest were not.

**The deploy check (task F2),** run from a scratch worktree with `-work` in the home directory, which the virtual machine can read. At 25cf947 and again at 0958ac5 it ended "deploy check passed: migrated, ready, console served, nothing reached outside; planted calls caught: 3 of 3", with the line "release: the image's build identity is the tree's". The second run had ignored files planted in the worktree (`web/node_modules/`, `android/app/build/`, `.env`, `_bmad/custom/me.user.toml`, `server/instance`) and one file under `content/`: the two answers still agreed. One run between them failed because another session's deploy check was running on the same Docker engine: the check removes every run's labelled objects when it starts, so two runs on one machine break each other. That is how it was before this story, and it probably broke the other session's run as well; it was run again once the engine was quiet.

**CI's local half (task F3).** gofmt, `go build`, `go vet` with and without `egressplant`, `go test -race -count=1 ./...` with `INSTANCE_REQUIRE_DB=1` against a local Postgres, the seam check (19 of 19), the schema and isolation gates, denyscan and the boundary gate on the tree: all passed.

**The validation round.** One, by two read-only agents on the cheaper model, over the finished code and its sentences (35 claims and about 110). Reported as wrong: 7. Reported as imprecise: 11, three of them the same sentences the other agent called wrong. The two that mattered were each reproduced before they were fixed:
- **A bot's push that replaced `content/` with a submodule named `content` passed the guard.** Git reads the trailing slash of `':(top,exclude)content/'` as matching a submodule of that name. The status would still have been `failure`, because the identity script refuses a submodule, but by accident and with the wrong sentence. The exclusion is now `':(top,exclude,glob)content/**'`, and the push is a planted case.
- **`_bmad/custom/.gitignore` ignores `*.user.toml` and `.dockerignore` did not name it,** so such a file would have entered the image's identity and not CI's. `.dockerignore` names it, and `TestTheIgnoreFilesAgree` reads every tracked `.gitignore`.
- The rest were sentences in the guide, the README, the workflow and two comments that claimed the identity or the report where there is no verdict, or a push to the default branch deploying always; and `build-identity.sh git identity`, which was taken and is now a usage error. No second round was run, and no independent agent has re-read these corrections; the tests and the mutation rows above were run over them.

### Completion Notes List

- **AC 1.** `ci/build-identity.sh`; the `Dockerfile`'s first stage runs it over the context and the instance is linked with its answer; the build gate runs it over the tracked files; the deploy check holds the two together. Verified on this machine; not on Railway (the owner's queue).
- **AC 2.** `requiredchecks` writes the report and the build gate's report step commits it to `conformance-reports`. Verified against a bare repository on disk, nine cases. Not verified: the push to GitHub, which the first run on `main` makes (Group H).
- **AC 3.** The description of a verdict ends `; build ` and the 64 characters. The three fixed sentences carry none, since in those cases there is no verdict or no report to match it to.
- **AC 4.** The guard, the build gate's second step.
- **AC 5.** `TestTheGuardHoldsABotsPush` and the shape tests for the first half, `TestTheBuildIdentity` for the second. A real bot's push is Story 3.4's (delegated ruling 3).
- **AC 6.** The guide's "Watch paths". Setting them, and seeing Railway skip a deployment, wait for the owner.
- **No simulator and no browser run:** the story touches no app and no screen.

**What differs from this file, and why.**
- The guard's script departs from the reference text in two places: `--ignore-submodules=none`, since a `.gitmodules` with `ignore = all` makes git call a moved submodule no change at all; and the exclusion's form, above. There are 32 planted pushes, the 29 and three more.
- The guard's fixed sentence says it "refused this push or did not run", because the guard is also `skipped` when the checkout before it fails, and a sentence that blamed a bot would then be false.
- `TestTheIgnoreFilesAgree` also refuses a line of `.dockerignore` that nothing says git does not track, so mutation row 9 is caught before Docker is started.
- When the output file cannot be written, the program takes the report back, so exit 2 leaves none.
- Groups B and C are one commit: the program's new flags and the workflow line that passes them are not true apart. The validation round's corrections are a commit of their own.
- F4 is read after the push and recorded in the pull request; Group H is the review step's.

### Code Review Record

**Model and session.** Claude Fable 5.1 (`claude-fable-5-1`), 25 December 2026, one unattended session on `story/3-3-develop`, the development's branch, against pull request #17 before its merge. `main` had not moved since the development's merge of it.

**Run by the review itself, not taken from the record.** `go test -count=1` on the four touched packages, then `go test -race -count=1 ./...` with `INSTANCE_REQUIRE_DB=1` against a local Postgres (32 packages ok); gofmt, `go vet` with and without `egressplant`; the seam check (19 of 19); the boundary gate and denyscan on the tree and with `-history HEAD -exclude origin/main` (0 hits each); the deploy check from a scratch worktree of the review's commit, which ended "deploy check passed … planted calls caught: 3 of 3" with "release: the image's build identity is the tree's", and once more with `docs` added to `.dockerignore` (mutation row 9 at the deploy check), which ended "deploy check FAILED: release: the image's build identity is … and the tree's is …", as wanted. CI on the development's head, bd41b82: every job green on both runs, read on GitHub. No simulator and no browser: the story touches no app and no screen.

**The mutation sample (instruction 7), by one script in scratch worktrees,** each row's edit applied, its one test run, the file restored byte for byte and `git status` clean at the end: 36 runs. Every fifth row (5, 10, 15, 20, 25, 30, 35, 40), every row that guards the gate or a refusal (7, 12, 17, 19 to 24, 26 to 29, 31 to 34, 36, 39), row 9 both at the test (`TestTheIgnoreFilesAgree`) and at the deploy check, and one row for each test the development added without a row: the copy rule over a fixed sentence (`TestTheCopyClaimsNothing`), the identity's line taken out of the verdict step (`TestEveryJobRunsItsCheck`), a configuration variable named `INSTANCE_BUILD_IDENTITY` (`TestNoConfigurationKeySetsTheBuildIdentity`), `git` mode listing with `find` (`TestTheBuildIdentity`), and a reader that takes the first of two `starting` lines (`TestTheLoggedIdentityIsRead`). 35 went red naming the fault. One did not: row 36 in the form that drops the reader's sentence for `none` stayed green, because the test accepted the generic sentence too; the test now pins the dedicated one (the fourth patch), and in the form that returns `none` as an identity the row was red before and after. Row 29 went red on its named cases. The review's own rows 41 to 44 were run on its commit, red then green. Rows whose code the review did not change were not run again.

**Counts.** Findings: 24 raw from the three reviewers, 18 after merging, plus 1 of the review's own; 2 taken as review rulings, 9 patched (4 in code or a test, 5 in the records), 1 deferred, 7 dismissed. Mutation rows: 36 run, 35 red at first, 1 finding, fixed. Validation rounds: one, the three reviewers in parallel, as `.autopilot/rounds-review` records; no second round. **No independent agent re-read the review's patches or its records:** the four code patches were run (their tests, the mutation rows above, the deploy check and the whole suite), not re-read.

**What the review leaves as it found it.** The controls of `TestTheImageTakesItsIdentityFromTheTree` plant into the live `Dockerfile`'s text; decision 14's "29 cases" stands as the create step's text, with 32 in the code and the record; the report step sleeps after its last attempt, as the post step has since Story 1.6; the guard compares a merge with its first parent (review ruling 2).

**Group H** is read after this pull request's merge, in a pull request of its own that ticks H1 to H4 and records what GitHub showed, since the ticks cannot be written before the merge they describe.

**Group H, read after the merge.** Pull request 17 was merged by squash as 8121c68 on 25 December 2026, after four merges of `origin/main` into the branch (618efcc, 350334f, 59fb8fc, eed4081: Stories 3.4, 3.6, 5.1, 3.7 and 5.2 landed under it) and three re-runs of failed jobs without a change, all of the Android job's Maven Central fetches (review ruling 4). Every check run on each merged head succeeded before the merge. The first run on `main` was then read: H1 to H4 hold, as each tick records, and nothing needed fixing forward. The report's branch and the status were read with `gh api`, `git fetch` of `refs/heads/conformance-reports` and `gh run list`; the identity was recomputed here from the merge commit's tree.

### File List

- `.dockerignore` (rewritten)
- `.github/workflows/ci.yml`
- `Dockerfile`
- `README.md`
- `ci/build-identity.sh` (new)
- `docs/setup-guide.md`
- `server/cmd/deploysmoke/guide_test.go`
- `server/cmd/deploysmoke/identity.go` (new)
- `server/cmd/deploysmoke/identity_test.go` (new)
- `server/cmd/deploysmoke/ignore_test.go` (new)
- `server/cmd/deploysmoke/pins_test.go`
- `server/cmd/deploysmoke/run.go`
- `server/cmd/instance/identity.go` (new)
- `server/cmd/instance/identity_test.go` (new)
- `server/cmd/instance/logger.go`
- `server/cmd/instance/main.go`
- `server/cmd/requiredchecks/guard_test.go` (new)
- `server/cmd/requiredchecks/identity_test.go` (new)
- `server/cmd/requiredchecks/main.go`
- `server/cmd/requiredchecks/reportstep_test.go` (new)
- `server/cmd/requiredchecks/requiredchecks_test.go`
- `server/cmd/requiredchecks/workflow_test.go`
- `server/config/config_test.go`
- `_bmad-output/implementation-artifacts/deferred-work.md`
- `_bmad-output/implementation-artifacts/owner-queue/3-3-the-build-identity-and-the-content-only-guard-in-ci.md`
- `_bmad-output/implementation-artifacts/sprint-status.yaml`
- this file

### Change Log

- 24 December 2026: created by an unattended session under the owner's standing instructions of that day, against dad89e1, brought to 5235d84 by a second session and validated and shipped by a third, the same day. Three rulings taken under delegation. No governing document edited and no changeset carried. Status `ready-for-dev`.
- 25 December 2026: developed. The tree had not moved under the story's cites, and none was corrected. Every task but F4 and Group H is done; one validation round, seven faults and eleven imprecisions reported and corrected, no second round. Status `review`.
- 25 December 2026: code review on Fable 5.1, unattended. Three reviewers once; 19 findings, 9 patched, 2 taken as review rulings, 1 deferred, 7 dismissed; 36 mutation rows run, one finding, fixed. Group H owed to a pull request after the merge. Status `done`.
- 25 December 2026: Group H read after the merge of pull request 17 as 8121c68, in a pull request of its own. H1 to H4 hold: status `success` with the tree's identity, one parentless report commit by `github-actions[bot]`, no run on its branch, nothing to fix forward. Three re-runs of the Android job for Maven Central failures recorded as review ruling 4.
