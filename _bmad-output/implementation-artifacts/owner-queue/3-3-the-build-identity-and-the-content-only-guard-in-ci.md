# Owner queue: Story 3.3

Everything Story 3.3 leaves for the owner, in one place. Started by the create step on 24 December 2026. A later step adds to it and marks what is done, with the date.

The story file is `_bmad-output/implementation-artifacts/3-3-the-build-identity-and-the-content-only-guard-in-ci.md`; "the story" below means that file. This file names no other business and not the owner.

**Developed on 25 December 2026.** The three decisions below are built as recorded, and nothing new came up for the owner to decide. The guide's section "Watch paths" now holds the lines act 1 gives. The guard's tests plant 32 pushes, not 29. The act and the four tests still wait.

Nothing here holds development back. The three decisions are taken and development builds on them; the one act and the four tests come after development has merged, and three of the four need a Railway project.

## Decisions to ratify

Three, each taken under the standing instructions of 24 December 2026. Each is recorded in the story's section "Rulings taken under delegation", and set out with its options and their costs under "For the owner's read".

1. **The guard holds every bot's push to `content/`, on every branch** (delegated ruling 1). The acceptance text says "the instance App's bot". The App is made later, by each operator, under a name of their choosing, so the template's workflow cannot spell it. The guard therefore holds any push whose actor's login ends `[bot]` or whose sender GitHub marks as a bot.
   - **What it costs:** every other bot is held as well. Dependabot's branches show a red `build gate (push)`, though its pull requests can still be merged by a person; a merge queue cannot be used; a coding agent that pushes as an App cannot push code. A person's push is never held.
   - **The roads not taken:** the default branch only, which would let a bot's push to a side branch run that branch's own verdict program beside the token that posts the status; and one bot named in a repository variable, which leaves the guard off until someone sets the variable and makes the workflow read its first variable.
   - To have it otherwise: say which. The second road can be added later without undoing the first, as a narrowing that applies only when the variable is set.
2. **The build gate's token may write the repository's contents** (delegated ruling 2). The report is a commit, so the job that makes it needs `contents: write`. It is given to the build gate, which already holds `statuses: write`, as Story 1.6's record said it would be.
   - **What it costs:** the build gate builds and runs the tree's own verdict program before the two steps that use the token. The guard runs first, so a bot's tree never runs there; a person's tree is the operator's own code. The token can write any branch the repository's rulesets do not protect.
   - **The road not taken:** a second job that holds both write permissions and runs nothing from the tree. It is the stronger design. It was not taken because it rewrites what was endorsed at Story 1.6 (the status is posted "by the build gate job alone") and most of the tests that hold the workflow's shape.
   - To have the second job: say so before development starts, or ask for it as a story of its own afterwards.
3. **"A planted App push turns the status red" is closed by tests now and by one real push at Story 3.4** (delegated ruling 3). No App exists until Story 3.4 makes one, and registering one is the owner's act. The tests take the guard's script out of the workflow file and run it against 29 planted pushes, and pin its place in the job and the expression that turns the status.
   - **What it costs:** until Story 3.4, nobody has seen GitHub hand a bot's push the two values the guard reads. GitHub documents both by example only.
   - **The roads not taken:** the owner registers a throwaway App on a scratch copy now (about half an hour, and a private key to make and destroy); or the story stays open until Story 3.4, which cannot start without it.
   - To have the real push now: do test 4 below with any App of the owner's own, and say so.

**Three things that are not decisions, and the owner should know** (the story, under "For the owner's read"):

- Every commit outside `content/` rebuilds and redeploys the instance, a commit to a document included. The architecture's formula covers every tracked file outside `content/`, so the watch paths cannot be narrowed to the code.
- The guard detects and does not undo. A refused push stays on its branch with a `failure` status, and the next commit merged on top would carry it. The README says that the operator reverts it first.
- A refused push's other jobs still run its tree, each with a read-only token, and can write the Actions cache that later runs read. Nothing in the architecture covers that. It is recorded in `deferred-work.md`, under Story 3.3's development, for the owner to place.

## Changesets to ratify

None. The story edits no governing document and needs no edit to one. Four places where the governing texts sit loosely against each other are listed in the story's fact 12; none blocks the story, and each is left to the story it belongs to.

## Acts waiting

One. It is not done by an agent.

**Merging is not among them.** A session the runner starts merges its own pull request as the machine account, by squash, once every CI job has succeeded.

1. **Set the watch paths on both services of the owner's Railway test project** (AC 6; the story's decision 13). After development has merged, and after the test project's repository holds a commit that carries this story: that repository shares no history with the template, so the commit is brought in by hand, as Story 2.11's queue describes for the guide.
   - Where: the project of Story 2.11's test deploy, if the owner keeps it; otherwise the next project built from a copy of the template.
   - The screen: in Railway, click the service's tile on the canvas, open its Settings, and find the watch paths. Railway's page shows the field alone and does not name the section it sits in.
   - The setting, in each of `migrate` and `instance`, three lines:
     ```text
     **
     !/content/
     !/content/**
     ```
   - If Railway collects the change as a staged change, apply it.

## Tests waiting

None can be run by an unattended session: the first three need the owner's Railway project, and the fourth needs a GitHub App.

1. **The identity Railway builds is the identity CI computed.** After act 1's repository holds this story and has deployed.
   - Do: read the `conformance` status of the deployed commit on GitHub, and the instance's deploy log on Railway, at the one line whose message is `starting`.
   - Seen: the status's description ends `; build ` and 64 characters; that line carries `build_identity=` and the same 64 characters. If they differ, Railway's build context is not the repository's tracked files: tell development, with both values. `ci/build-identity.sh git list` prints what CI hashed, file by file.
2. **A commit that changes only `content/` rebuilds nothing.** After act 1.
   - Do: merge a pull request that adds one file under `content/` and touches nothing else.
   - Seen: no new deployment on `migrate` or on `instance`; each service's deployment list shows one skipped, under **Show Skipped**. A deployment that builds means the three lines do not do on Railway what they do under git's own matcher: tell development what was seen.
3. **The report's branch deploys nothing.** After act 1.
   - Do: after any merge to the default branch, look at the repository's branches and at both services' deployment lists.
   - Seen: a branch `conformance-reports` holding `<commit>/report.json` for that merge; no workflow run for that branch; no deployment that names it.
4. **A real bot's push outside `content/` turns the status red.** Owed with Story 3.4, whose flow makes the instance's App; it can be done sooner with any GitHub App of the owner's own that holds Contents write on a copy of the repository.
   - Do: with the App's installation token, push one commit to a scratch branch that changes a file outside `content/`.
   - Seen: the push's run shows `build gate (push)` failed at its guard step, whose log names the actor, ending `[bot]`, the sender's type, `Bot`, and the file. Pushed to the default branch instead, the commit's `conformance` status reads `failure` with the guard's sentence, and nothing deploys. Then delete the scratch branch, or revert the commit by a pull request.
