# Owner queue: Story 3.1

Everything Story 3.1 leaves for the owner, in one place. Started by the create step on 24 December 2026. A later step adds to it and marks what is done, with the date.

The story file is `_bmad-output/implementation-artifacts/3-1-the-lexicon-and-claims-checks.md`; "the story" below means that file. This file names no other business and not the owner.

In the commands, `$ARCH` is what `git config --get scaffold.archive` prints in the template's checkout. `<KEY>` is the owner's signing key file, which stays outside every repository. `<OUT>` is the absolute path of any directory outside every repository: the build line runs from `server/` and the others from the root, and the build makes the directory if it is not there.

## Decisions to ratify

Six, each taken under the standing instructions of 24 December 2026: four by the create step, and the fifth and sixth by the development step. Each is recorded in the story's section "Rulings taken under delegation", with its options and their costs. Rulings 1 to 4 and the endorsement batch were the owner's own, at the read of 8 October 2026, and none of them is retaken.

1. **The pack's signature moves from the first commit of one pull request to the first commit of a second, and development ships in the two** (delegated ruling 1). Ruling 3 had the pack "re-signed by the owner as the development pull request's first commit". The standing instructions say a session never signs for the owner and builds everything that does not need the signature.
   - **What is built without it, in the first pull request:** the approved changeset applied; the five edits made to a copy of the lists that waits beside the pack, `pack-awaiting-signature/lexicon.json`; the whole matcher and the kinds in `core`; Block A reworded; the web copy tables; the check as a command, with its tests. A test inside the existing `test` job runs the whole check over the tree's prompts and built copy under the prepared lists, so a planted claim turns CI red from then on.
   - **What waits for the signature, in the second:** the signed pack itself, the instance compiling the lists when it loads the pack, and the `lexicon` job as a required check. Until then the instance enforces no list, as today, and the story stays `in-progress`.
   - **The cost while it waits:** the archived PRD says "stage" is in no list while the signed lists still hold it, and Story 3.2 can go only as far as needs no lexicon in a running instance.
   - **A faster road was not taken, and is the owner's to choose** (option C in the story). The instance and the check would read the prepared lists ahead of the signature, for as long as the loaded pack is exactly today's, and the whole story would land in one pull request. It was not taken because it has an instance enforce legal lists that no signature covers, on the strength of a record of the read that an agent wrote. To have it: say so, and development takes that road instead.
   - To keep the ruling as taken: nothing to do but act 1 below, when convenient.
2. **An unattended session commits to the archive as the machine account, and does not push** (delegated ruling 2). The approved changeset's Edits 1 and 2 are made in the archived PRD at task A0.3. This follows Story 2.11's delegated ruling 4, taken the same day. To have it otherwise: say so before development starts, or amend the commit before pushing it (act 2).
3. **The archived PRD's `updated:` line is left as it is** (delegated ruling 3). That line names the changesets applied to the PRD, and each of the last three changesets carried its own instruction to add its name there. The changeset approved at the read carries none, so development applies its three edits and does not touch the line. The other road was a second changeset, approved by an agent, for a line of bookkeeping. To have the name there: add it to the commit before pushing it (act 2).
4. **"nothing here is guaranteed" is refused** (delegated ruling 4). Decision 4, which the owner endorsed at the read, has a rule for when a negation lets a guarantee word pass, and a list of sentences that pass. The list held this sentence and the rule refuses it, because "here" is not one of the twelve words the rule lets stand between. The rule was kept and the sentence moved to the refused list; "nothing is guaranteed here" passes. The other road was to let "here" stand between, which loosens the guard. To have that instead: say so, and development adds the word.
5. **The negation guard ends at every full stop, question mark and exclamation mark** (delegated ruling 5, taken at development). Decision 4, which the owner endorsed, says that a "no" or a "not" never excuses a claim in another sentence. The sentence splitter reads on when the next word is lower case, so "no. guaranteed results" passed. It is refused now. The cost is that a disclaimer with a stop inside it ("this is not... guaranteed") is refused too. To have it otherwise: say so; the rule is one condition in `server/core/claims.go`.
6. **The Android CI job fetches its test runtime in a step of its own** (delegated ruling 6, taken at development). The tests used to download it from Maven Central while they ran. Maven Central limits some of the addresses CI runs from, for a day at a time, and that turned three of the first six runs on this pull request red, and one of `main`'s. The step goes on to Google's mirror of Maven Central when refused, and checks the file against a fixed digest, so the bytes are the same from either. The tests are the same. To have it otherwise: remove the step, and the tests download for themselves again.

**Text the owner read that was corrected afterwards.** The validation of 24 December ran after the read. The section "For the owner's read" and the record of the read were left word for word, and the story lists, under "Text corrected where it stands, after the read", the places in them that are wrong in a line number or a name, each with its correction. Elsewhere the corrections were made where the text stands.

Decisions 3 and 4, which the owner endorsed, changed in three places. Decision 4's "nothing here is guaranteed" is now refused (decision 4 to ratify, above). A statement's words that decision 4 quoted wrongly, as "call your doctor", were corrected. Decision 3 gained one sentence saying that its `for` and `than` rule holds in both of its frames, which its own list of passes needs. No other correction changes what a ruling or a decision chooses.

These corrections change what development builds, and are worth a look:

- **Two new types are renamed.** `Lexicon` becomes `CompiledLexicon` and `Turn` becomes `TranscriptTurn`, because `core` already has a function and a type of those names.
- **The new list field needs a second change in the loader.** The strict decoder refuses a missing field whatever its tag, so it learns that a field tagged as optional may be absent. Without that the pack as signed would stop loading.
- **Three plain labels move into the console's copy table, not two,** and nine one-word state values in the templates are named as not copy.
- **The README gains the new check,** at Group S: a sentence in its CI section, the two lines that run it in its Test block, and in its pack section where the detail of a `pack_lexicon` refusal is found, since `packsign verify` answers "verified" on a pack whose lists do not compile.
- **The console's walk in a browser** is done against a mock of its API, before and after the strings move, and compared; a real local instance is walked signed out. A signed-in walk on a real instance is done only if a container makes it possible without the owner's keychain; otherwise it is listed under "Tests waiting" by the development step.
- **Text the setup agent writes always takes both approval lists,** whatever the operator's option says, as Ruling 4 D has it. The option that marks such text did not say so.
- **How the code tells the lists apart.** A list ruled CCR-12 is an approval list, and the three CCR lists are known by their rules. A list with any other rule, or the operator's option on a list that is not an approval list, is refused when the lists are compiled.
- **The build's ignore file gains a row** for the new command's binary, as each of the eleven commands has one.
- **The first pull request is pushed after its record is written,** not before, so the record is inside it.
- **Smaller ones, in the web copy tables and the tests.** Each run of words in the Overview's pack line is its own key, and no table value is empty. The source scan also reads the theme's directory, block tags, event handlers and every attribute's expression. The test of the prompt list takes more inputs, and holds that every listed text was emitted. The committed web copy is built in a Linux container on the pinned Node. The instance's tests are run with a database. The mutation table gained seven rows, and several rows name one more test.

**What no independent agent has re-read.** The validation of 24 December ran four rounds, which is as many as the standing instructions allow, and the story's header gives each round's counts. The fourth found nothing false and eight places that were loose or incomplete. The session that shipped the step corrected them, and nobody has read the corrections since:

- **Task S6:** the deploy check's `-work` directory, for a machine where Docker runs in a virtual machine; act 1 marked done but for its last line, which follows the merge and stays the owner's; the last commit's message; and the closing of the `deferred-work.md` item that says what waits on the signature.
- **Precondition P4 and task D3:** the machine's own Node builds the web copy for the checks, and a Linux container on the pinned Node builds the copy that is committed; the `web` job's own test can be seen locally only once that copy is committed.
- **Mutation rows 20 and 22** name every assertion that goes red, three and two.
- **Fact 17** names one more README cite, and the header's record of round three names what its third agent read.
- **In this file:** the "Seen" line of the third test waiting.

The read's answers are recorded in the story file and the sprint row only: pull request 4 carries no comment and no review. If any is recorded wrongly, say so.

## Changesets to ratify

None is carried as approved under delegation.

- `docs/decisions/CHANGESET-approval-words-and-stage-2026-10-08.md` needs nothing more: the owner approved its three edits at the read of 8 October 2026, and development applies them at task A0.3, each by its quoted text. One note for whoever reads the result: Edit 2's new bullet is placed after the bullet that closes FR-34's strict rules, not between the four strict rules and that bullet. The PRD's `updated:` line is not edited (decision 3 above).

## Acts waiting

The signature first, since Group S waits on it; the push can be made as soon as development's first pull request is up. None is done by an agent.

**Merging is not among them.** A session the runner starts merges its own pull request as the machine account, by squash, once every CI job has succeeded.

1. **Sign the pack with the five approved edits** (Ruling 3; delegated ruling 1; story, task S1). Signing is the owner's. It comes after development's first pull request has merged: a `packsign` built before then refuses the edited lists.
   - Where: the template's own checkout, the one `git worktree list` names first, on `main` and pulled so that it holds that merge, at its root. The session that builds Group S looks there. Another checkout of `main` will do, if its path is given in the instruction that starts that session.
   - Build the signer from that checkout, and see that the pack as it stands verifies:
     - `cd server && go build -o <OUT>/packsign ./cmd/packsign && cd ..`
     - `<OUT>/packsign verify -pack pack`
     - Seen: two lines, "packsign: 2026-10-04.2 <hash> verified" and "packsign: under the compiled keys".
   - Put the prepared lists in place and sign as a draft:
     - `cp pack-awaiting-signature/lexicon.json pack/lexicon.json`
     - `<OUT>/packsign sign -key <KEY> -pack pack -version "$(date -u +%F).1" -status draft`
     - The date is the UTC day, which `date -u +%F` prints, and it is not always the local day. A second signing on the same UTC day takes `.2`.
     - Seen: "packsign: <version> <hash> signed and verified", and no line that begins "packsign: note:". Such a line means the key that signed is not in the compiled table: stop, and restore with `git checkout -- pack server/adapters/pack/pack`.
   - Refresh the embedded copy and verify again:
     - `ci/copy-pack.sh`
     - `<OUT>/packsign verify -pack pack`
     - Seen: "copy-pack: copied 7 files into server/adapters/pack/pack", then the two lines again, with the new version.
   - Then seen in `git status --short`: `pack/lexicon.json`, `pack/manifest.json`, `pack/manifest.sig`, and the same three under `server/adapters/pack/pack/`. Nothing else. If `statements.json` shows as changed, a different key signed: stop, and restore with `git checkout -- pack server/adapters/pack/pack`.
   - Commit nothing. Leave the six changed files in that checkout, and have Story 3.1's development started again: that session copies the six into its own worktree, commits them as the machine account and builds the rest of Group S. It writes nothing in the owner's checkout. A commit made under the owner's own name is refused by the boundary gate.
   - After the second pull request has merged, that checkout still shows the six files as changed, and a pull would stop on them. First `git checkout -- pack server/adapters/pack/pack`, then `git pull`.
   - What `sign` can refuse, and why: a stray file in `pack/`, a Finder `.DS_Store` among them ("remove it"); a key file inside any git work tree; a key file that anyone but its owner may read or write (the message names the mode found, and 0600).
   - A stray `.DS_Store` stops the first `verify` before `sign` is reached, with the line "pack: load: pack: extra file: .DS_Store". `git status` does not list such a file, because the repository ignores it; `ls -A pack` does.
2. **Push the archive's commit** (delegated ruling 2; story, task A0.3). Pushing the archive is the owner's. The commit is `0fe4d38726b027fa187baaa58a36f1fa497601fc`, made on 24 December 2026 by the development step as the machine account: the changeset's Edits 1 and 2 in the archived PRD, that file alone, three lines in and two out. It is not pushed, and it sits on top of Story 2.11's b81a2ef, so the archive's `main` is two commits ahead of its remote.
   - Look first: `git -C "$ARCH" log -2 --format='%H %an %s'`. Story 2.11's commit (b81a2ef when this was written) sits below this one, unpushed as well. To put a commit under the archive's usual identity before it is pushed: `git -C "$ARCH" commit --amend --reset-author --no-edit` amends the newest only. An amended commit has a new identifier, and the changeset's status line and this file name the old one: say so, and the next session corrects both.
   - The PRD's `updated:` line, its line 6, will not name this changeset (decision 3 above). To add the name: edit that line, stage the file (`git -C "$ARCH" add _bmad-output/planning-artifacts/prds/prd-mentor-scaffold-2026-09-26/prd.md`), then amend the commit as above, before pushing.
   - Then: `git -C "$ARCH" push origin main`.
   - Seen: the push accepted, and `git -C "$ARCH" status -sb` showing the branch level with its remote.
3. **Two readings for counsel, with G-8's** (story, "Owed to later stories"). Sending anything to anyone is the owner's.
   - Ruling 2 reads the floor's "every prompt file" as "every prompt a member can hear".
   - Ruling 3 A puts the approval words under CCR-12, whose text is about outcome guarantees; the story names this as a stretch.

4. **Let Xcode install its components on the build machine.** Xcode was updated there, to 27.3, and has not finished: any use of a simulator starts an installer that asks for an administrator's password. No session gives one. This stops every story's iOS tests and simulator walks on that machine, not only this story's.
   - Do: open Xcode once and accept the install it offers, or run `sudo xcodebuild -runFirstLaunch`.
   - Seen: `xcodebuild -checkFirstLaunchStatus; echo $?` prints 0 (it printed 69 on 24 December 2026), and `xcrun simctl list runtimes` answers at once. If it lists no iOS runtime, `xcodebuild -downloadPlatform iOS` fetches one.

**An older debt that the story's "Owed" list repeats:** the pack's re-sign as final, with these edits inside it, before any member is served (dw:295). Act 1 signs a draft.

## Tests waiting

The first three need act 1, and nothing else of the owner: the session that builds Group S runs each and records what it saw. None of the three can be run by an unattended session before it. The fourth needs act 4. The console's signed-in walk on a real instance is not here: the development step did it on 24 December 2026, in containers, and the story's record says what it showed.

1. **The tree's own pack compiles, and the instance says so** (story, tasks S2 to S4). After act 1.
   - Seen: `pack/lexicon.json` equal to the prepared file byte for byte; the pack job's two tests green on the signed pack; the tripwire test `TestTheTreesPackAwaitsItsSignature` red, as written, and replaced; an instance on the signed pack answering `/readyz` with 200, and one on a pack with a rule-less list reporting `pack_lexicon`.
2. **The `lexicon` job as a required check** (AC 6's second half; story, tasks S3, S5 and S6). After act 1.
   - Seen: the job in the workflow and its row in `ci/required-checks.tsv`; the built command over the tree exiting 0 with every row's count or "not read until" line; a planted claim in the console's copy table turning it red in a scratch worktree.
3. **The deploy check on an instance that compiled its lists** (story, task S6). After act 1.
   - Seen: the deploy check green on the session's machine before the push (`go run ./cmd/deploysmoke run ..`, from `server/`, with `-work` and a directory Docker can mount where Docker runs in a virtual machine); the `deploy` job's run on the second pull request's head is named in that pull request's description.
4. **The iOS unit tests on the build machine** (story, task G2). After act 4. CI's `ios` job runs the same suite on every push, on the Xcode the project pins, so this shows only that the build machine can run it again.
   - Do, from `ios/`: `xcodebuild test -project Mentor.xcodeproj -scheme Mentor -destination "id=<a simulator's id from xcrun simctl list devices>" -parallel-testing-enabled NO CODE_SIGNING_ALLOWED=NO`.
   - Seen: "TEST SUCCEEDED". On 24 December 2026 the app and its tests built there, and were not run.
