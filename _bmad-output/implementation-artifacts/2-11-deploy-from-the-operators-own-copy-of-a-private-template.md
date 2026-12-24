---
baseline_commit: 80c4328
---

# Story 2.11: Deploy from the operator's own copy of a private template

Status: done

<!-- Created 24 December 2026 by bmad-create-story against 80c4328, which is main after Story 2.10's code review of Groups G to J merged (#3). Every cite below is against 80c4328 unless it names the archive, the changeset or a URL.

Four parallel read-only extractions, each made against the tree and none taken from an older draft:
- **The governing text:** every "current text" quote, count and line number in CHANGESET-private-template-2026-12-24 checked against the business model, the archived PRD, the spine and the epics; its ten checks run before application; what it does not edit.
- **The built tree:** the README, the setup guide, every test in `server/cmd/deploysmoke`, every other reader of the README or the guide, the workflow, `ci/required-checks.tsv` and its shape test, the deploy check, the root files, the boundary gate, `docs/PLANNING-RECORD.md`, `deferred-work.md`.
- **The earlier records:** Stories 2.9 and 2.10 whole (facts, decisions, records, what each left owed), Story 1.8's Rulings 2 and 3.
- **GitHub and Railway as documented today:** GitHub's pages on template repositories, rulesets, Actions billing, secret scanning and outside collaborators, and Railway's documentation whole (https://docs.railway.com/llms-full.txt), all read 24 December 2026.

**The owner's instruction.** The nine rulings of 24 December 2026 are settled and are not put again. The changeset they produced is APPROVED as written and is carried in this story's pull request unapplied: development applies it. A second changeset of two edits, for the two lines the first leaves, is carried beside it, PROPOSED and unapplied (delegated ruling 2). Routine engineering choices are taken and recorded below, each with its cost. Seven questions were the owner's and are listed under "For the owner's read". Status stayed `drafted` until the owner had read this file; the read was taken on 24 December 2026 and its rulings are recorded below. Four questions that were open after it are taken under the owner's standing instructions of the same day and recorded beside them.

**Validation.** Four rounds by independent read-only agents, 24 December 2026: two before the owner's read and two after it. Round one, three agents (every cite and count against the tree; the design as the developer meets it; the GitHub and Railway statements against the saved pages): about 300 cites and claims checked; 17 wrong, 33 imprecise or overstated, 2 blockers, 9 gaps and 3 owner-level points taken without saying so; all corrected. Round two, one agent on the revised text: about 185 items checked; 0 wrong, 5 inconsistent, 6 imprecise; all corrected. That agent also staged the notice of Ruling 5 in a scratch clone and ran both gates: each exit 0.

Round three, 24 December 2026, after the owner's read, four agents (the built tree; the changeset against the governing text; the earlier records; GitHub's and Railway's pages as they read that day, with the repository's live state): about 554 items checked; 3 wrong, 1 unsupported, 23 imprecise, 4 inconsistent and 9 gaps; all corrected. Where a correction falls in the section "For the owner's read" or in the record of the read, that text is left as it was put, and the correction is made in the fact it rests on and listed under "Rulings taken under delegation". Elsewhere the text is corrected where it stands, endorsed decisions included, and the same section says which.

Round four, 24 December 2026, three agents (the text changed since the read, against its sources; this file and the owner-queue file against themselves and each other; a developer's dry run of Groups A and B, the existing tests and the simulation, on copies): about 1,100 items checked; no blocker; 75 findings, some of them one point seen by two agents: 1 wrong, 2 unsupported, 11 imprecise, 7 inconsistent, 2 contradictions, 5 ambiguous, 5 miscounts, 2 dangling references, 6 leftovers and 34 gaps. All corrected. The dry run applied every sub-edit of the approved changeset to copies by text match and ran the 46 checks task A1 then held, before and after: each printed its stated count. Task A1 has since gained one, for Edit 1e's old text, which the shipping session ran: 1 today, 0 on the applied copy. This was the fourth round, the last the standing instructions allow, and it was not clean. Its corrections were made and checked by the session that shipped the step, and no further independent round has read them.

Every finding was applied or answered in this file, in the owner-queue file or in the residue changeset. -->

**This file names no other business and not the owner.** "From then on, scaffold planning documents and stories name no other business" (D-15), and not the owner (CCR-59).

**How this file cites.**
- `cs:N` is line N of `docs/decisions/CHANGESET-private-template-2026-12-24.md`; "Edit 4f" and the like are its sub-edits.
- `bm:N` is `docs/AI-MENTOR-BUSINESS-MODEL-V2.md`; `epics:N` is `_bmad-output/planning-artifacts/epics.md`; `spine:N` is the architecture spine; `prd:N` is the archived PRD (`docs/PLANNING-RECORD.md` says where).
- `guide:N` is `docs/setup-guide.md`; `readme:N` is `README.md`; `dw:N` is `_bmad-output/implementation-artifacts/deferred-work.md`; `1-8:N`, `2-9:N` and `2-10:N` are those story files.
- `GH:` is a page of GitHub's documentation and `RW:` a page of Railway's, each read 24 December 2026.
- Code as `path:line` under the repository root.
- Every `epics:N`, `bm:N`, `spine:N`, `prd:N`, `guide:N` and `readme:N` is a line at the baseline, before development. Group A's Edit 4 moved the epics' lines: of those cited here, 45 is now 61, 46 is 62, 147 is 163, 156 is 172, 159 is 175, 166 is 182, 392 is 408, 519 is 537, 727 is 745, 745 is 764, 1953 is 1994, 1960 is 2001, 1965 is 2006 and 2110 is 2151. Edit 2 moved the PRD's lines from its sub-edit 2g on. Group C rewrote the guide whole, and changed the README from its line 16.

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

Rejected: ruling 1 options B and C; ruling 2 option B; ruling 3 option B; ruling 4 options B and C; ruling 5 options B, C and D; ruling 6 option B; ruling 7 option B. Not put, because they are the owner's own steps and not rulings: unpublishing and deleting the Railway template, and the other steps listed under "Steps only the owner takes". The section "For the owner's read" below is kept as it was put.

## Rulings taken under delegation — 24 December 2026

The owner's standing instructions of 24 December 2026 to every unattended session say that no session waits on a question: the options are set out with their costs, the recommended one is taken, and it is recorded for the owner to ratify. The seven rulings of the read are the owner's own, and none is retaken here. Four questions were open in this file when the create step shipped: one that the read left, one that the standing instructions raise against Ruling 7, one that the third validation round raised after the read, and one that the fourth raised. Each is taken below, and each is listed for ratification in this story's owner-queue file, `_bmad-output/implementation-artifacts/owner-queue/2-11-deploy-from-the-operators-own-copy-of-a-private-template.md`.

**Delegated ruling 1: whether the business model gains a line on what an operator pays GitHub.** Ruling 2 left it the owner's to say.
- **Option A (taken): no line, and no changeset, in this story.** The guide's "What you need" states the paid plan and the cost of a run (Rulings 2 and 4), which is where an operator meets them. **Cost:** the business model goes on pricing the supplier's own charges only, and a reader of it alone does not learn that an operator also pays GitHub.
- **Option B: a changeset that adds the line.** **Cost:** an edit to the business model's pricing text that the owner has not asked for, worded by an agent, on a price that is GitHub's to change.
- **Why A:** nothing this story builds depends on the line, and the question stays open for the owner at no cost to development.

**Delegated ruling 2: how Ruling 7's residue changeset is written and approved while the owner is away.** The standing instructions have the create step write a changeset the story needs, give it the status "APPROVED UNDER DELEGATION (owner's instruction of 24 December 2026), awaiting the owner's ratification", and have development apply it. Ruling 7, option A, says of this one changeset that development prepares it, PROPOSED, and that it is applied "only once the owner approves it".
- **Option A (taken): the create step writes it now, PROPOSED, and it is applied only once the owner has approved it by name.** It is `docs/decisions/CHANGESET-epics-residue-2026-12-24.md`, carried in this file's pull request beside the approved changeset. Development does not write it. Development applies it in its second pull request if the file's status line on `main` then says the owner has approved it, and otherwise leaves it as it is (task A5). **Cost:** until the approval `epics.md` disagrees with the PRD on NFR-4, and Story 12.7's owner still deploys "from the button". The words proposed for Story 12.7 are an agent's choice among the approved changeset's own. If the approval comes after this story's pull requests have merged, applying it is owed, and the owner-queue file says so.
- **Option B: the delegated status, applied by development.** **Cost:** a governing document changed on an approval the owner kept by name at the read, with wording for epics:2110 that the owner has not seen.
- **Option C: left for development to write, as Ruling 7's words have it.** **Cost:** the owner has no text to approve until development's first pull request, and that pull request would carry a changeset to a governing document that no create step checked.
- **Why A:** an approval the owner kept by name is not one a general instruction hands on, and waiting costs two stale lines and nothing that is built. Writing it now departs from Ruling 7 only in who writes it and when, and puts the exact text before the owner sooner.

**Delegated ruling 3: whether Ruling 7's residue changeset widens to three places found after the read** (fact 3). They are Epic 1's title on ten lines of `epics.md`, the business model's sales hook at bm:95, and three lines of the archived SPEC kernel.
- **Option A (taken): it stays the two edits Ruling 7 put, and the three places are left and listed for the owner.** **Cost:** each stays as it reads until the owner says: an epic title that says "anyone" of a template now given by invitation, a sales step that offers a test the build order has put after the scaffold, and a SPEC that still presses a button.
- **Option B: they are added to the PROPOSED changeset, each as an edit the owner approves or refuses on its own.** **Cost:** an agent words an epic's title and a step of the owner's sales plan, on points the owner was never asked; and the SPEC sits in the archive, outside the four documents this story's changesets edit.
- **Why A:** whether "A template anyone can run" is stale at all is a judgement about what the title means, and the sales step is the owner's plan. Neither is a correction an agent can make by matching text.

**Delegated ruling 4: whose identity the archive's commit carries when an unattended session makes it** (task A3). Edit 2 and the two memlog lines are applied in the archive, which is a repository of its own. Its thirteen commits all carry one identity, the one `git config user.name` prints there, and it is not the machine account's. Task A3, as the owner read it, has the commit made under that identity. The standing instructions say that every commit an unattended session makes carries the machine account's.
- **Option A: as task A3 read.** **Cost:** a person's name on a commit that person did not make, written while they were away.
- **Option B (taken): the machine account's name and email, given to that one commit on its command line.** The archive's configuration is not touched and the commit is not pushed. **Cost:** the archive's log gains a second identity. The owner can amend the author before pushing; the record carries the identifier of the commit as it was made.
- **Option C: the three files are edited in the archive and left uncommitted for the owner.** **Cost:** AC 1's checks would rest on uncommitted files in a repository outside this one, and the changeset's status line would have no commit to name.
- **Why B:** a commit should say who made it. No gate of this repository reads the archive, so nothing refuses either identity, and the choice is only about what the log claims.

**Four more questions were met at development, on 24 December 2026, by the unattended session that built Groups A to D.** None was the owner's at the read, because none was known then; the fourth came from validation of the tests. Each is taken under the same standing instructions and listed for ratification in the owner-queue file.

**Delegated ruling 5: which Railway plan the guide asks for.** Fact 8 asked only for a plan that allows two volumes, which the trial and Hobby both are. Railway's page on outbound networking, read at development, says "SMTP is only available on the Pro plan and above", and that it is disabled on the Free, Trial and Hobby plans. The console's sign-in code goes by SMTP, through the operator's relay, and the first passkey cannot be made without a code.
- **Option A (taken): the guide asks for the Pro plan, quotes Railway's sentence, and says that this has not been tried.** Nothing in the instance changes. **Cost:** every operator pays Railway for a dearer plan than the earlier records assumed, on the strength of a page and not of a test: the deploy of 7 October 2026 sent no mail. Railway's page gives the price and the guide does not quote it. The business model has no line on what an operator pays Railway.
- **Option B: the guide asks only for a plan that allows two volumes, as fact 8 has it.** **Cost:** an operator on Hobby follows the guide to a sign-in page that, as documented, can never send them a code.
- **Option C: the instance gains a second way to send mail, over HTTPS, in this story.** **Cost:** a new outbound call and a new vendor in the instance, which the forbidden-dependency lists and the deploy check's closed network would have to admit: a design change no acceptance criterion of this story asks for, and one an agent cannot choose.
- **Why A:** a guide that leads to a console nobody can sign in to is worse than a guide that names a dearer plan. Whether to build option C, and whether the business model or the PRD needs a line on the plan, are left to the owner. Both are listed in the owner-queue file (its decision 5), and the first is also in `deferred-work.md`, under this story's "Owed to later stories".

**Delegated ruling 6: what the guide says about the database's version, and how the order of decision 4 is written.** Decision 4 has the database's image set to the guide's pinned one, and the built services created empty, set up, and only then connected. Railway's pages, read at development, add three things. They do not say which version a new database starts on, and the `latest` tag of Railway's image is PostgreSQL 16. Editing a database's tag across a major version "does **not** run `pg_upgrade`", and the database "will very likely refuse to start". And Railway's own walk for a repository of several services applies its empty services once before it connects a source.
- **Option A (taken): the guide has the operator read the new database's image first.** On 18 it is set to the pin, unless it already runs a newer 18, which is left alone. On an earlier version the operator uses Railway's own upgrade route, and the same rule then holds: an upgrade that ends on a newer 18 than the pin is left there. The guide says that a new database that starts on 18 is likely to be past the pin already, since Railway's newest 18 tag on the day read was `18.7`, and that the pin is then the record of the image last seen working. After development's validation round 2 it also says that a tag of `18` alone is the newest 18, names 18 as the upgrade's target, gives a database on `latest` its step before the upgrade, and gives the tag `18` as the way on if Railway cannot pull the pin. The two empty services are applied once when they are made, as Railway's walk does, and everything else is staged until the repository is connected. The guide's last section says that none of these screens has been seen. **Cost:** this part of the guide rests on documentation alone; an operator whose database already runs a newer 18 runs an image the guide does not pin; and one whose database is on the tag `18.6` is told to set an older build of the same version.
- **Option B: the pin alone, as decision 4's words have it.** **Cost:** if a new database starts on 16 or 17, the guide's own step leaves it unable to start, and the operator has nothing to go on.
- **Option C: no pin; the guide asks for "any 18".** **Cost:** the image is no longer the one the earlier deploy ran, against decision 4 and the pinning rule the Dockerfile's images follow.
- **Why A:** it keeps decision 4's pin and order, and adds only what the documentation says can go wrong on the way to them. Task F1 already records whether the image can be set before the database first starts, and corrects the guide from the screens.

**Delegated ruling 7: the owner-queue file's name, and the status word after the first pull request.** The standing instructions give the owner-queue file's path with this story's full key. The create step had written `owner-queue/2-11.md`. And this file says that after the first pull request `Status:` and the sprint row read `in-progress`, "unless the runner's instructions name another word"; they name `review`, in these words: "When the tasks are done: set the story's status to `review` in the file and in its sprint row", having said that a task that is the owner's act is left unticked with a line saying where it waits. Development's own tasks are done but for D4, which is finished after this file's last commit; the fourteen that wait on the owner's acts are unticked, and so is D4.
- **Option A (taken): the file is renamed to the path the instructions give, and the status is `review`.** The two places that named the old path, this section and the sprint row, are corrected. Every task that waits for the owner stays unticked, with a line under it saying where it waits. **Cost:** a status of `review` on a story whose Groups E, F and G are open; the sprint row's comment says so.
- **Option B: the old name is kept, or both files are kept.** **Cost:** the owner is told to look at a path that holds nothing, or two files drift apart.
- **Why A:** the instructions name one path and one word, and a reader who follows them should find what they describe.

**Delegated ruling 8: whether the links test refuses a match of decision 6's patterns inside another site's name.** Decision 6 refuses "any match" of its two patterns in the README and the guide. Read to the letter, that refuses `www.heritagerailway.com/deploy/timetable`, which is no address of Railway's. Development's validation round 1 reported that as a false refusal, and its round 2 reported the fix as a narrowing of the decision, not a widening.
- **Option A (taken): the test reads Railway's host only where a host name can begin.** The host opens the text, or follows a character that is no ASCII letter, digit or hyphen, or follows a hyphen that itself opens the text or follows no ASCII letter or digit. **Cost:** a Railway template address written straight after a letter, a digit, a percent-encoded slash, or a single hyphen that follows one of those is not refused, since it reads as another site's name; and another site whose name has two hyphens, an underscore or a letter outside ASCII straight before the word (`my--railway.com`) is read as Railway's, since a dash or opening emphasis before an address must not hide it. The comment in `links_test.go` names both.
- **Option B: any match, as the decision's words have it.** **Cost:** honest text about another site whose name ends in "railway" fails the build, with a message that calls it a template address.
- **Why A:** the decision is there so that no page sends an operator to a Railway template, and another host is not that. Nobody writes a Railway address joined to a letter by accident.

**Found at the third and fourth validation rounds, after the read, in the text that was put.** The section "For the owner's read" and the record of the read above are not reworded. Where a round found a statement in them wrong or loose, the correction is here and in the fact it rests on. Two bear on a ruling and are in the owner-queue file. None changes what a ruling chose; one changes a figure the guide gives (Ruling 4, below).
- **Ruling 1, option A.** Bears on the ruling: GitHub's terms say a machine account "is used exclusively for performing automated tasks" (fact 10). Option A has a person sign in as it in a browser, own the copy and install Railway's app, and that cost was not among the four put. Also, the conversion and its undoing are more acts than were put: convert, set Read, invite and reinstate, accept, set Write. Converting keeps the account's repository role, so Read is set separately, and membership comes back by an invitation the account accepts (tasks E2 and E5).
- **Ruling 2.** "such a commit gets no run at all" is not what GitHub's page says: it calls the workflow skipped and leaves its checks pending (fact 12). Railway's page can then be read two ways, deployed at once or held and dropped after two hours, and says neither of such a commit. Either way nothing documented stops it, which is the ruling's reason. In option B, "Story 11.4's walk" follows the earlier records; the epics put that step in Story 11.3 ("Owed to later stories").
- **Ruling 3.** Not every request answers with the upgrade message: the branch-protection read answers 404 to the machine account (fact 11).
- **Ruling 4.** Bears on the ruling's sizing, not on its choice: "$0.43" and "about 70%" are the 7 October run's. The four runs of this pull request's first two pushes, on 24 December, cost $0.29 to $0.35 each, the macOS job 41% to 53% of it. So $12 covers 27 to 41 runs, and option B's example would save between two fifths and seven tenths of a run. The paid plans that Rulings 2 and 3 chose include $18 a month, not $12 (fact 13). GitHub's word for the spending limit is a budget. In option C, "no run starts" is not something GitHub's page says: it says that use "is blocked". The guide gives the cost of a run as the range, with its dates (decision 4, section 1).
- **Ruling 5.** The second notice's commit was refused for its `author` line, one line with three hits (fact 15).
- **The owner's steps.** The Railway template's deployment count is noted before the template is unpublished, not after (task E1). "Merge each pull request" names no account: a merge made by hand is made signed in as the machine account, for the reason the Working rules give, and an unattended session merges its own (below).
- **The reading on updates.** "milestone two (Edit 4h)": Edit 4h names pack updates by pull request, and Edit 3c is the line that puts "update PRs" in milestone two.
- **How the read was held.** Pull request 7 carries no comment and no review. The read's answers are recorded in this file and in the sprint row, as the session that took them wrote them.
- **Text corrected where it stands, after the read.** Outside those two sections the two rounds' corrections were made in place, and that includes text the owner endorsed in one answer. Decision 1: Edit 2a replaces its anchor; where Edit 4f's block sits; the form of the memlog lines, and that the developer words them; the anchors the changeset gives only by line; the form of the status line. Decision 3: what each gate reads. Decision 4: the paid plan and the run's cost in section 1; why section 3 has its order, and its two fallbacks; that the first pull request places each setting by Railway's documentation; what the last section says until Group F. Decision 6: the spellings its two patterns do not refuse. Decision 7: its cost names option A's four, and the one found after the read. Decision 8: further places that keep "fork". The Working rules: who merges, and as which account; the scan's files and command. None changes what a decision chooses. The owner-queue file lists this for the owner.

**What the standing instructions change in this file's own rules.** This file was written, and read by the owner, without them. In a session the autopilot runner starts, the runner's instructions hold wherever this file says otherwise, with one exception: the residue changeset stays PROPOSED and unapplied until the owner approves it by name, whatever status the instructions give a changeset written under them (delegated ruling 2). The places are:
- **Merging.** "merges are the owner's" (Working rules), "The owner merges" (tasks D4 and F5), "Merge each pull request" (the owner's steps) and the trap that `gh pr merge` is the owner's. Such a session merges its own pull request once every CI job on the head commit has succeeded, by squash, and keeps the branch. It merges as the machine account, which is what its `gh` runs as: a merge made as the owner's own account would write that account's name into the squash commit, and the gate would refuse it (Working rules). If the session's automatic check refuses the merge, that is recorded and the pull request waits for the owner. Repository settings stay the owner's.
- **Asking.** "Ask once, naming the changeset" (Working rules) has nobody to answer it. A write that the session's automatic check refuses is recorded in the Dev Agent Record and under "Acts waiting" in the owner-queue file, and is not routed round. If the refused write is one of Group A's, AC 1 waits with it, and Groups B to D are not shipped ahead of it: the first pull request carries Groups A to D together (decision 2). The session pushes its branch, opens no pull request for a part, and ends as the runner's instructions say a blocked step does.
- **The owner's steps wait.** Tasks E1, E2 and E5, the browser steps and the Railway deploy of Ruling 1's option A, the plan and the payment method of Rulings 3 and 4, and the push of the archive's commit are the owner's acts, and such a session does none of them. Groups A to D need none of them: AC 1 needs the archive's commit and not its push. Groups E and F do, and with them AC 2, AC 5, AC 6 and AC 7 and the second and third pull requests of decision 2: they wait, each with its place in the owner-queue file. AC 3's ruleset step is written in the first pull request and stays unshown until task F3. Acts left waiting for the owner do not make the step a blocked one: the standing instructions have them wait in the owner-queue file.
- **The archive's commit.** Task A3's "under the identity the archive's earlier commits carry" gives way to delegated ruling 4: such a session commits there as the machine account, and does not push.
- **The record of Groups A to D goes in the first pull request.** Decision 2 puts the record in a third pull request, which now waits. So the first carries this file's Dev Agent Record, File List and Change Log for Groups A to D, with their boxes ticked, and whatever of tasks G1 and G2 those groups make true; the rest of Group G waits with the third. After it merges, `Status:` and the sprint row read `in-progress`, unless the runner's instructions name another word, and the row's comment says what waits and where. The session adds to the owner-queue file what it leaves: the archive commit's identifier beside the push that waits, and anything refused.
- **What a local run can show meanwhile is run, and is called a simulation.** A repository of one commit, made in `$SCRATCH` from `git archive` of the development branch's tip and committed under the machine account's identity, with both gates run on its tree and both history scans run with an exclusion that does not resolve, as on a new branch's first push (fact 16). It shows what a generated copy's first run would read. It is not AC 5's evidence: only a copy that GitHub generates is. It is run after task D3, and its four exits go in the Dev Agent Record under that name. Three things the words above leave open: a new repository takes this machine's global identity, which is not the machine account's, so the name and email are set in it before the commit; its one commit takes every file, staged from the tip's own file list with `git add --pathspec-from-file`; and the exclusion is the all-zero identifier.
- **No screen changes.** The design below touches nothing under `web/`, `ios/` or `android/`, so this story owes no simulator run and no browser walk of its own. The sign-in that AC 6 reaches is on the owner's hosting, and waits with the deploy.

## Rulings taken under delegation at the code review — 24 December 2026

The code review ran on 24 December 2026 as an unattended session under the owner's standing instructions of that day, on Fable 5.1 (`claude-fable-5-1`), not the model that developed the story. One question the review would have put to the owner was taken under instruction 1, and is listed for ratification in the owner-queue file as its decision 9.

**Delegated ruling 9: whether the guide keeps its two sentences on the author of a published template.** AC 4 says the guide "no longer describes eject or what Railway reports to a template author". The guide's "What the supplier receives", as the first pull request left it, said: "Railway shows totals to the author of a published template (templates/metrics). Your project is not made from a template, so it is in no such total." Development's validation had read the clause as met by wording, left whether it tolerates the sentences to the owner, and the owner-queue file carried that under "Two readings for the owner". The review's acceptance auditor and its blind hunter both raised it: the sentences describe what Railway reports to a template author, which is what the clause says the guide no longer does, and the walk test's third phrase, `template('s)?[ -]author`, was written in the one form that this sentence passed; the Traps below said so in as many words.
- **Option A (taken): the two sentences are cut, and the walk test refuses the phrase turned round as well.** The section keeps its first sentence, which the test requires, and its reason: the project is built in the operator's own Railway account from their own repository, and no page of Railway's gives a repository's owner any report of deploys that other accounts make. The test's third phrase now takes the plural and the possessive with any apostrophe, and between the words spaces, no-break spaces, hyphens or one line break; a fourth takes "author" or "authors" followed within three words by "template" or "templates". Eight plants and six honest controls hold them. **Cost:** the guide no longer says, in so many words, that the operator's project is in no template's total, which was true and was the sentences' point; and honest text such as "the author of the template repository's README" is refused and must be reworded. The owner can restore the two sentences by saying so: the fourth phrase and the third's widening then go with them, and the owner-queue file says how.
- **Option B: the sentences stay, and the phrase stays as it was.** **Cost:** AC 4 is met by a wording that goes round its own test, and a guide for an operator who is no template author tells them about template authors' totals.
- **Why A:** the acceptance text is plain, and a test written so that the one such sentence in the guide passes it holds nothing. The reason the supplier receives nothing is stated without the sentences.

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

1. **The changeset's quotes are exact.** Every "current text" and anchor in every sub-edit occurs at its stated line: 28 strings, FR-5's seven lines as one block among them. Each occurs once in its file, except Epic 2's title (ten times, Edit 4c) and the epic's summary (twice, Edit 4d). Its line numbers are all pre-application. In the epics they go stale as soon as Edit 4a is applied, which adds lines above the rest; in the PRD from Edit 2g on, which makes seven lines eight; in the business model and the spine they do not move. → decision 1.
2. **Its checks table has four faults.** → decision 1.
   - The two `-E` checks are written with `\|`, the escape a Markdown table needs. Copied as written they print 0 before any edit: a pass that proves nothing. With a plain `|` they print 4 (business model) and 7 (PRD) today.
   - "Run each from the repository root (Edit 2 from the archive's root)" (cs:391) is wrong for four of them: the PRD checks name a bare `prd.md` and the spine checks a bare `ARCHITECTURE-SPINE.md`, so each exits 2 where the changeset says to run it.
   - `grep -c` exits 1 when it prints 0. A check that expects 0 therefore ends with exit 1, and a missing file with exit 2. The gate is the printed number, with exit 2 a failure.
   - The table tests none of Edits 1a, 1e, 1f, 2a, 2c, 2e, 2h, 2i, 2j, 2m, 3b, 4a, 4b, 4d, 4g or 4h, nor either memlog line.
3. **It leaves two lines of the old model in `epics.md`:** epics:166 and epics:2110. → Ruling 7; delegated ruling 2.
   - Three further places were seen at the third validation round, after the read, and are left as they are (delegated ruling 3): Epic 1's title, "A template anyone can run", on ten lines of `epics.md`; the business model's sales step "with the free crisis-and-handoff test as the hook" during the build (bm:95), while Edit 1d says that test needs the runner, built after the scaffold; and the archived SPEC kernel, an input of the epics (epics:4), which still speaks of a deploy button on three lines.
4. **The spine's memlog is not in this tree.** The spine's folder holds one file. The memlog is in the archive at the spine folder's same relative path; the PRD's memlog is in the archive too, beside the PRD. Each is the hidden file `.memlog.md`, ends today with a `- (change)` line of 28 September, and kept its frontmatter's `updated:` as it was when that line was added. Edit 3's three text edits land here; its memlog line lands in the archive. Edit 2a's "close the added bracket at the end of the line, as the earlier entries do" describes a form prd:6 does not have: the earlier entries sit inside one bracket. → decision 1.
5. **One test requires the button the changeset removes.** `TestTheRailwayLinksCarryNoQuery` (`server/cmd/deploysmoke/links_test.go:54`) fails with "README.md holds 0 deploy buttons, want exactly one" (`:80-82`) once readme:16 goes, and stops with "no Railway link was read" (`:67-69`) if no Railway link is left in the README or the guide. The guide's `https://docs.railway.com/` (guide:5) is such a link. → decision 6.
6. **The other guide test pins only the two variable tables.** `TestTheGuideMatchesConfig` (`guide_test.go:152`) needs the exact lines `### The migrator` and `### The instance`, and three-column rows with a backticked upper-case name. Its four rules: every name given is one `config` reads for that service, `PORT` excepted, and a refused `PG` name, which the third rule reports (`:102-113`); every required name is given; no `PG` variable; and no credential in any instance value, nor in any migrator value but `DATABASE_URL`, which must itself read as a credentialed reference (`:137-148`, `:160`). It reads no other heading, no "Source" row, no "prompted" and no prose. No other test, script or workflow reads the root README or the guide by name; the two gates read them as tracked files. → decisions 4, 6.
7. **The guide is written for a template throughout**, not only where the changeset points (cs:415). Besides the marketplace address (guide:9), eject (guide:95-97, and again at guide:126), the author's table (guide:109-120) and template updates (guide:124-126), it has: the intro (guide:3); the heading "The template" (guide:7); the maintainer's note (guide:11); "The template has three services" (guide:13); the heading "Your first steps after the deploy" (guide:93); "added in the template composer" (guide:17); two "Source" rows naming the supplier's repository (guide:35, :55); the column "Description shown to the deployer" (guide:43, :63); a secret made by a template function (guide:46); six values that read "prompted" (guide:69-74); "On a template deploy, a service that references another waits for it" (guide:80); "the template sets" (guide:87, :107); and the whole of "As seen on a test deploy" (guide:128-144). readme:18, readme:46 and readme:176 repeat parts of it. → decision 4.
8. **Railway, read 24 December 2026.** → decisions 4, 5.
   - **Template functions are template-only as documented.** `secret()` is described as generating a value when a template is deployed (RW templates/create; RW variables/reference), and once more as a `generator` in the configuration file Railway's command line applies (RW infrastructure-as-code/reference). No page says a function typed into an ordinary service's variable in the dashboard is evaluated, and none says it is not.
   - **References work on any service:** `${{service.VARIABLE}}` (RW variables).
   - **Ordering.** On a push each service deploys on its own, with no ordering. Reference-variable ordering applies to four batch deploys: a template deploy, applying staged changes, duplicating an environment and a pull-request environment (RW deployments/deployment-actions). Networking changes are not staged and apply at once (RW deployments/staged-changes).
   - **A hand-built project.** A service is created from a GitHub repository, a local directory or a Docker image (RW services), and a database from Railway's own (RW databases). Its settings hold the branch (RW deployments/github-autodeploys), the root directory (RW deployments/monorepo), the start command, the health check (RW deployments/healthchecks) and the restart policy (RW deployments/restart-policy). A public domain is generated only on request (RW networking/domains/working-with-domains). A volume is attached with a mount path (RW volumes).
   - **A private repository** needs Railway's GitHub app with that repository in its scope (RW templates/create, on private repositories, a sentence written of deploying a template; RW services; no page speaks of connecting a private repository to an ordinary service), and autodeploy needs a project member whose connected GitHub account has contributor access (RW deployments/github-autodeploys).
   - **Plans.** The free plan allows one project of up to three services and one volume a project, and its services sleep; this project needs two volumes. The trial allows three, the Hobby plan ten (RW pricing/free-plan; RW volumes/reference). Found at development: outbound SMTP is available only on the Pro plan and above and is disabled on the Free, Trial and Hobby plans (RW networking/outbound-networking), so the plan the guide names is Pro (delegated ruling 5).
   - **A push by a member of the repository who has no linked Railway account is not deployed by default:** Railway holds it until a user approves it (RW services, "Approving a deployment"). No limit to a plan or to public repositories is stated.
   - **Repository configuration files are still on their way out.** Railway's pages say new services cannot opt into them, and that existing files stop being read on 1 January 2027 (RW config-as-code; RW infrastructure-as-code). Story 2.9 read 1 December 2026 on the same page (2-9 fact 2). Nothing changes here: the guide stays the record.
   - **Unpublishing** is the author's own act, on the workspace's Templates page. It removes the template from the marketplace and leaves a draft in the workspace (RW cli/templates), and a draft has an address "to share with others" (RW templates/create). So the address probably keeps working; no sentence says so of a template that was once published. Deleting it is the sure way.
   - **Nothing in Railway's documentation gives a repository's owner any report of deploys made from it by other accounts.** A template's author is shown totals (RW templates/metrics); with no published template there is no author.
9. **GitHub's template repositories, read 24 December 2026.** → Ruling 1; decision 7.
   - Marking a repository a template needs admin rights. No page limits it to public repositories or to a plan.
   - **Who may generate.** The web page's text says anyone with access to the template, and its box on who can use the feature says read access. The REST page says that for a template that is not public the user "must own or be a member of an organization that owns the repository". An outside collaborator is not a member. Not settled by reading.
   - The new repository "starts with a single commit", takes the default branch only unless "Include all branches" is chosen, and its visibility is chosen at creation. The REST default is public.
   - **Creating a repository from a template fires a `push` run** (GH events that trigger workflows). What `before` it carries is not documented.
   - Histories are unrelated, so no pull request can be opened between the template and a copy. That no built-in route carries a later template commit to a copy is an inference from that, which no page states.
   - What is not copied (settings, rulesets, secrets, the template flag itself) is not listed anywhere.
10. **The supplier's accounts.** The organisation has two members, the owner's account and the machine account, and reports two filled seats. The organisation's list of outside collaborators answers only to an organisation owner; the template's own list of them reads empty to the machine account. The machine account holds Write on the template. GitHub's terms allow one free account per person or entity and one machine account besides, and say that a machine account "is used exclusively for performing automated tasks". Railway allows one account per person (RW access/accounts). → Ruling 1.
11. **Rulesets on a private repository need a paid plan**, Pro for a personal account or Team for an organisation; the same for protected branches (GH about rulesets; GH about protected branches). Seen on this repository on 24 December 2026, as the machine account: the rulesets and rules requests each answer 403 "Upgrade to GitHub Pro or make this repository public to enable this feature", the branch-protection request answers 404, and the branch reads `"protected": false`. Secret scanning and push protection on a private repository need a paid add-on on Team. → Rulings 2, 3.
12. **Wait for CI, read 24 December 2026** (RW deployments/github-autodeploys). → Ruling 2; decision 4.
    - A deployment waits until every GitHub Actions check suite on its commit has finished; checks from other GitHub apps are ignored. A failed run skips the deployment; "A workflow that is **skipped** or reports **neutral** never blocks"; a cancelled run blocks only if no other run on the commit succeeded; after two hours unfinished, the deployment is skipped.
    - The switch appears in a service's settings once the repository has a workflow that runs on `push`; the feature also needs the GitHub app's updated permissions accepted.
    - A commit for which no run ever starts is not covered by any sentence. GitHub's page on skipping runs says that when a workflow is skipped for a commit message its checks "will remain in a "Pending" state" (GH skipping workflow runs). Railway's page can be read two ways for such a commit. Its sentence on a skipped workflow would let the deployment go at once. Its sentences on waiting "until every GitHub Actions check suite on the commit has finished", and on skipping the deployment after two hours, would hold it and then drop it. Neither page says which, and this story does not test it: a session of this repository writes no commit that carries a skip directive.
    - With an operator deploying from their own repository the services autodeploy from the first deploy, unless the project lacks its GitHub permissions, no project member's connected GitHub account has contributor access to the repository, a member has switched autodeploy off, or the push is held for approval (fact 8). So the skip-directive gap that Story 2.9's decision 12 placed "only after eject" (2-9:271) is open from the first deploy.
13. **Actions on a private repository is charged.** Linux two-core $0.006 a minute, macOS $0.062, each job rounded up to a minute; the free plans include $12 a month and GitHub Pro and Team $18, and with no payment method on file use is blocked once that is spent (GH Actions billing; GH runner pricing). This workflow's last run on `main`, 7 October 2026, took about 20 Linux minutes over thirteen jobs and 5 macOS minutes once each job is rounded up: about $0.12 and $0.31. Before this story's own pull request the last runs of any kind were on 10 October 2026. That pull request's first two pushes, on 24 December 2026, made four runs: 27 to 30 Linux minutes and 2 or 3 macOS minutes each, about $0.29 to $0.35 a run, the macOS job 41% to 53% of it. So a run has cost between $0.29 and $0.43 at the listed rates. What was charged is on the organisation's billing page, which the machine account cannot read. → Ruling 4.
14. **No licence or notice of the supplier's own exists.** `git ls-files` holds no root `LICENSE`, `NOTICE` or `COPYING`; the README does not mention a licence. `.dockerignore` admits only `server/` and `pack/`, so a root notice enters neither the build context nor the image. The boundary gate reads every tracked file and path once staged, and denyscan's secret scan reads every tracked file. → decision 3.
15. **The gate keeps no list of accepted authors.** Its history scan reads each commit object whole and refuses any seed in it (`server/cmd/boundary/history.go:115-125`); the owner's name forms are seeds (Story 1.8, Ruling 2). So "the only author the gate accepts" (cs:25) means: of the supplier's two identities, only the machine account's passes. An operator's own identity passes unless it happens to match a seed. The second notice proposed on 10 October (Ruling 5) passed the tip scan and failed the history scan with three seed hits on the commit object's `author` line, as its branch's push run shows; the pull request's own run reads the test merge commit too and shows six. → decision 3; AC 5.
16. **A generated copy's first run meets nothing the workflow cannot handle, as far as the tree shows.** The workflow names no secret and no variable (`TestTheWorkflowNamesNoSecret`, `server/cmd/requiredchecks/workflow_test.go:536-545`), and, as read, no repository, which no test holds. On a push to the default branch the history steps are handed GitHub's `before` as the exclusion: all-zero for a new branch, and not documented for a generated copy (fact 9). An exclusion that does not resolve is dropped, and every commit reachable from the tip is read, which is the one commit (`server/cmd/boundary/history.go:62-69`). The build gate posts `conformance` on that commit with the run's own token. Two things the tree cannot show: whether Actions is on for the copy's first push (a new organisation's repositories once started with it off although the API said otherwise), and the identity GitHub writes into the copy's one commit, which the gate will read. → decision 7.
17. **The copy carries the whole tree** (Story 2.10, decision 6; dw:315): `docs/`, `docs/decisions/`, `_bmad/`, `_bmad-output/` and the clients. → Ruling 6.

## Story

As an operator the supplier has accepted,
I want to generate my own private repository from the template and deploy it by following the setup guide,
So that my mentor is built from a repository only I control, and nothing depends on a public listing.

## Acceptance Criteria

As Edit 4f gives them (cs:355-366; the story statement is cs:349-351). The numbering is this file's own. Each criterion drops the changeset's "Then" or "And", opens with a capital and ends with a full stop, and AC 1 says "the epics" where the changeset, written into that document, says "this document". No other word differs.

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
- **AC 1.** "Each check printing it" is the changeset's table, corrected and widened (decision 1). For a check of old text, the number printed before application is the proof that the scan fires; a check of new text prints 0 before and is proved by its count after. Both are in task A1.
- **AC 2.** Both are settings no file in the tree holds. The record is the owner's word with its date, and what the API and Railway's page show afterwards (`is_template` true and `private` true; the template absent from the marketplace).
- **AC 3.** "In order" is the order of the guide's top-level sections, which a test holds (decision 6). "No marketplace address" covers the button's image as well as its target, in the README and the guide. The ruleset step is a requirement, on a paid plan (Ruling 2, option A).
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
server/cmd/deploysmoke/guide_test.go      the walk's order, AC 4's sentence, the refused phrases (decision 6)
Dockerfile, server/cmd/deploysmoke/run.go, server/cmd/boundary/history.go   comments only (decision 8)
docs/decisions/CHANGESET-epics-residue-2026-12-24.md      carried from the create step, PROPOSED; untouched unless the owner approves it (delegated ruling 2)
_bmad-output/implementation-artifacts/deferred-work.md, sprint-status.yaml, this file   the record
$ARCH/.../prd.md and two memlogs          Edit 2 and the memlog lines, in the archive
```

### Decisions

1. **The changeset is applied as written, by text match, and checked by a corrected table.**
   - Each sub-edit finds its quoted current text or anchor by exact match, required to occur exactly as often as fact 1 found it. Line numbers are not used to place an edit: they move. Where the changeset gives an anchor only as a line number (epics:32 for Edit 4a, epics:392 for Edit 4h, epics:727 and epics:745 for Edit 4e), that line is read from the unedited file before any edit and then matched by its text; each of the four occurs once.
   - Most sub-edits replace. Edit 1a appends after its anchor sentence; its text opens with a space and Edit 2a's ends with one, and both spaces are part of the edit. The block insertions 4a and 4h go after their anchor line's text, and 4f where the next bullet says, with one blank line before each inserted block. Edit 4e's two notes go directly under their anchor lines, epics:727 and epics:745.
   - Edit 4f names no anchor line and shares its place with 4e's second note. The order is: that note directly under epics:745, a blank line, the Story 2.11 block, then the blank line and the "## Epic 3" heading that are there today.
   - Edit 2a is applied in the form prd:6 already has: its anchor, `2026-10-06 (`, is replaced by 2a's text and no bracket is added, so that the new entry is first inside the one bracket and the earlier ones follow "; earlier". The line then opens `updated: 2026-12-24 (CHANGESET-private-template-2026-12-24 applied, approved by the owner; earlier CHANGESET-deploy-and-publication-2026-10-06 applied,`. The line's two earlier amendments in the archive were made the same way. The record says this departs from 2a's words and why (fact 4).
   - The checks are the changeset's ten with a plain `|`, run from the repository root with full paths, plus one per sub-edit the table misses (task A1 lists them). Each is run before and after, and the gate is the printed count, with exit 2 a failure.
   - The two memlog lines go to the archive. Each is appended as the last line of its `.memlog.md`, in the form of the `- (change)` line that ends it today, and the frontmatter is left as it is. The changeset gives neither line's words (cs:262, cs:286): the developer writes them from those two sentences, and the record quotes both.
   - The changeset file's status line is then changed to say which edits are applied and where, in the form the changeset of 6 October 2026 has: Edits 1, 3 and 4 in this tree, Edit 2 and the two memlog lines in the archive's commit, named by its identifier, and that each check printed its "after". A commit cannot name itself, and a squash merge leaves no branch commit on `main`, so no commit of this tree is named. Its body is not touched.
   - **Cost:** the archive gets a commit that this repository's CI never sees. The record carries its identifier.
2. **Three pull requests.**
   - **The first** carries Groups A to D: the changeset applied, the notice, the README, the guide and the tests. It must merge before the template is marked and a copy generated, since the copy must hold the new guide.
   - **The second** carries what Groups E and F found: the guide's fixes and its last section, and the residue changeset applied if it is approved. Its merge is AC 7's "later push".
   - **The third** carries the record alone (Group G), AC 7's evidence in it.
   - **Cost:** between the first and the second the guide is merged but unproven. Its last section says so until the second lands.
3. **The notice is a root file named `LICENSE`, with the wording Ruling 5 gives.**
   - GitHub and most tools look for that name. `NOTICE` would suggest an Apache-style attribution file.
   - It is staged, and both gates are run, before it is committed: the boundary gate reads the index, and denyscan reads the staged file's working copy. The commit is the machine account's (fact 15).
   - The README's "Licence" section points to it and to `THIRD-PARTY-NOTICES.md`, and carries the sentence that the wording awaits counsel. The marker is in the README and not inside the notice, so the notice reads as a notice.
   - No seed is removed and no allow-list row is added: the text names the supplier and no person, the branch of Story 1.8's Ruling 2 that needs neither.
   - **Cost:** a `LICENSE` file that grants no licence may be misread by tools that classify repositories. The first line says what it is.
4. **The guide is rewritten whole, in the order AC 3 gives.** Its sections:
   1. **What you need.** A GitHub account on a paid plan (Ruling 2, option A); a Railway account on a plan that allows two volumes (fact 8), which development found must be the Pro plan if mail is to leave (delegated ruling 5); the model vendor's key; a mail relay; what a CI run costs (Ruling 4), given as the range in fact 13 with its dates.
   2. **Your own private repository.** "Use this template", the owner chosen, Private chosen, "Include all branches" left off. The first CI run is read and must be green before anything is deployed.
   3. **The Railway project.** Railway's GitHub app given access to that one repository, and a project member whose connected GitHub account has contributor access to it (fact 8). Then the three services, under the headings `### Postgres`, `### The migrator` and `### The instance`, the last two of which fact 6 requires to stay as they are. Each has its settings table and, for the two built services, its three-column variable table. The third column becomes "What it is".
      - The "Source" rows read "your repository, on its default branch".
      - Postgres is Railway's own database service with its image set to the guide's pinned one, as at Story 2.9. Railway says that changing its database service's image "makes the database yours to manage", and that point-in-time recovery does not support a minor-version pin (RW databases/postgresql; RW volumes/point-in-time-recovery); the guide says both.
      - The six values that read "prompted" become "yours: ..." with what to enter.
      - The order within the section is stated, because a service created straight from a repository builds at once if Deploy Now is chosen: "**Deploy Now** will immediately start to build and deploy your selected repo" (RW quick-start). Railway's own walk for a repository of several services says to "Start from empty services rather than deploying the repo directly, so you can set each service's root directory and variables before its first deploy" (RW deployments/monorepo). So: create each built service empty, set its variables and settings, generate the instance's public domain on port 8080, and only then connect the repository and apply. `INSTANCE_CONSOLE_ORIGIN` reads the generated domain, which exists only once it is asked for (fact 8), and `config` refuses an origin with no host.
      - Railway's walk generates its domains after the services have deployed. For a service not yet deployed, a port chosen as the domain is generated is documented only for the command line (RW cli/domain); in the dashboard a single port is detected from the running service, and a list is offered when it listens on several (RW networking/domains/working-with-domains). The dashboard lets the target port be edited afterwards, and a `PORT` variable on the service is the other documented way (RW networking/domains/working-with-domains; RW deployments/monorepo). Group F records whether Railway allows the order given here, with those as the fallbacks, and the guide gives the order that worked.
   4. **Wait for CI**, on both built services.
   5. **Protect your default branch**, a requirement on a paid plan (Ruling 2, option A).
   6. **What a deploy does**, **Rotating the secret** and the three notes (listen address, volume, console's origin), kept and reworded where they say "the template sets".
   7. **What the supplier receives.** Nothing from Railway about an operator (fact 8), and nothing from the instance (guide:122, kept).
   8. **Updates.** Nothing reaches the copy unless the operator brings it in: the copy shares no history with the template (fact 9). How the supplier offers updates is milestone two (Edits 3c and 4h) and the guide says only that.
   9. **As seen on a test deploy**, rewritten at Group F from what this story's deploy showed. Story 2.9's observations that still hold for a hand-built project are kept and marked with their date. Until Group F, the section opens by saying that the walk above has not yet been made on a copy (decision 2).
   - Dropped: the maintainer's note (guide:11), which protected a template's link; "Building the template" (guide:140-144).
   - **Cost:** the guide grows, and its Railway steps name screens that Railway can rename. Each step says what the setting is as well as where it was on the day. In the first pull request nobody has yet seen the screens: each setting is placed as Railway's documentation of 24 December 2026 places it, and Group F corrects it from the screens.
5. **The instance secret is made by the operator, once, on the migrator; the instance keeps its reference.**
   - The migrator's `INSTANCE_SECRET` value becomes "yours: the output of `openssl rand -hex 32`", the same shape as Story 2.9's 32 random bytes in hex, and the form the README already gives (readme:26).
   - The instance's stays `${{migrate.INSTANCE_SECRET}}`. A reference works on any service (fact 8), the table test accepts it today, and the rotation's text stands unchanged.
   - Applying the first staged changes is a batch deploy, so the reference may order the migrator first as the template deploy did. If it does not, readiness covers it as on every later push (2-9 decision 5). The record says which was seen.
   - **Rejected: a template function typed into the value.** Not documented to work in a service's variable outside a template (fact 8). The command-line configuration file's generator would work, and is rejected with the file itself (2-9 decision 2). If Group F finds it does, the guide may offer it as a second way, and says it was seen once.
   - **Cost:** as Story 2.9's decision 4: until the first rotation, changing the migrator's secret changes the instance's.
6. **The tests.**
   - **`TestTheRailwayLinksCarryNoQuery` is turned round.** It still requires at least one Railway link across the README and the guide, and none with a query. It now refuses, in either file:
     - a deploy button: any match of `(?i)railway\.(?:com|app)/button\.svg`;
     - a template address: any match of `(?i)railway\.(?:com|app)/(?:deploy|new/template|template)(?:[^A-Za-z0-9_-]|$)`, on any subdomain. It leaves `/deployments` and `/templates` alone; a documentation link whose path opens with `/deploy/` would be refused, and the guide has none. Run at validation, it does not refuse a port after the host, a doubled slash or `/./` before `deploy`, or a percent-encoded letter in `deploy`; the button pattern above has the same gap for a port and a doubled slash. The developer widens both, or the test's comment says that these are left.
     - Every planted control in the file today becomes a control that must be refused: the prose line (`links_test.go:91`), the seven former button targets, wrapped as buttons as `:103` wraps them (`:94-111`; a bare link to Railway's front page stays allowed), and the two formerly accepted ones (`:112-116`). The four planted links with queries stay as they are. The second half of the header comment's one sentence, on the template-author share (`:12-13`), goes; its first half, the reason a query is refused, stays, reworded.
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
   - **Cost:** the four that Ruling 1's option A states, and the one found after the read: what GitHub's terms say of a machine account (fact 10).
8. **Comments that speak of a template are reworded; behaviour is not touched.** `Dockerfile:6`, `server/cmd/deploysmoke/run.go:207` and `:435`, and `server/cmd/boundary/history.go:6-7` ("once the template is public"). The sixteen bindings keep "an operator's fork" under Edit 4a's reading (cs:418). By this story's own choice, on the same reading, so do the places the changeset does not name: the workflow's comments, `docs/PLANNING-RECORD.md` (its lines 3 and 35), `ci/boundary-allow.tsv:20`, and `ci/boundary-seeds.tsv:19` with the generator that writes that header (`server/cmd/boundary/generate.go:43`).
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
- **dw:379** (moving the Railway template to the entity's workspace, and its community thread). The template is to be unpublished (AC 2; task E1).
- **dw:383's "The walk starts from the README's button and from eject as I4 saw it".** Story 11.3's walk starts from the guide as this story leaves it (Edit 4g).
- **dw:385's "the public repository's clone".** The repository is private; the rest of that line stands.
- **The changeset's own words in five places** (decision 1): its `\|`, its bare file names for the PRD and the spine, its "from the archive's root", its gating "on the command's exit status" where a printed count is what tells the two states apart, and Edit 2a's bracket, with its anchor, which is replaced and not inserted before.

## Tasks / Subtasks

### Preconditions

- [x] **P1.** The owner has read this file and ruled on Rulings 1 to 7. Status is `ready-for-dev`. (24 December 2026.)
- [x] **P2.** `git status -sb` is clean on the development branch (`story/2-11-develop`, or the one the runner names) cut from `main` after this file's pull request merged; `git config --get scaffold.archive` prints the archive's path; `git config user.name` prints the machine account's name.
- [x] **P3.** The gates are green on that tip, locally: the boundary gate and denyscan built to `$SCRATCH` and run on the tree, each read by its exit status.
- [x] **P4.** A Docker engine runs, for AC 10. If none does and nobody is there to start one, record that, and read AC 10 from the `deploy` job of the pull request's run.
- [x] **P5.** What Rulings 3 and 4 need from GitHub is in place (the Team plan, a payment method and a budget for Actions: the owner-queue file's acts), or the record says it is not and what that leaves unshown.
- [x] **P6.** A local Postgres answers for the database tests (readme:56-57). CI runs them on 18, as at Story 2.9 (2-9:380).

### Working rules

- Paths in anything committed are `$WT`, `$SCRATCH` and `$ARCH`.
- One commit per group, staged by name, with `git branch --show-current` in the same command. Never `git add -A`.
- Every `go build` gets `-o "$SCRATCH/..."`.
- Scans end with `; echo "exit $?"`, use `/usr/bin/grep` or `git grep -P`, take file lists as arrays, and are made to find a plant first. The session's own `grep` is a wrapper and is not used in a recorded check.
- No file, commit message or pull-request body names another business, the owner, the owner's handle or the archive's address. No commit message and no pull-request title or body carries a skip directive: a squash commit's message is the pull request's title and its commits' messages (2-10:523). Earlier files quote one as an example; nothing this story writes does.
- The forms scan from the archive is run over every changed file, the commit messages and the pull-request body before each push, after it has been shown to fire on a planted line. Its forms are `$ARCH/SCAN-FORMS-story-1-7.txt` and its plants `$ARCH/SCAN-PLANTS-story-1-7.txt` (dw:84). Copy what is to be scanned into an empty folder under `$SCRATCH`, plant one line, and run `git grep --no-index -n -i -I -P -f "$ARCH/SCAN-FORMS-story-1-7.txt" -- .` there: exit 0 naming the plant; then, the plant deleted, exit 1.
- Nothing planted is ever pushed, and no output that quotes a plant is recorded. No key-shaped text is written whole; an image digest is not key-shaped.
- Pushes and pull requests are the machine account's; merges are the owner's. Whoever merges does it by squash, signed in as the machine account and never as the owner's own account: a squash commit carries the merging account's name as its author (2-10:677), and the gate reads it (fact 15; dw:385).
- A write to a governing document under an approved changeset may be refused by the session's automatic check until the owner allows it in chat. Ask once, naming the changeset.

### Group A: the changeset applied (AC 1)

- [x] **A1.** Run every check before applying, from `$WT`, with `/usr/bin/grep -c`, and record each count. `$PRD` is `$ARCH/_bmad-output/planning-artifacts/prds/prd-mentor-scaffold-2026-09-26/prd.md` (the archive holds other files of that name; `docs/PLANNING-RECORD.md:15` gives this one), and `$SPINE` is the spine's full path. The changeset's ten, corrected, with today's count and the count expected after:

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
  - PRD: `-i button` (13, 1: prd:131's launcher stays), the old-text check for 2c, 2e, 2h and 2j; `The Railway template's variable list` (1, 0), for 2m; the old sentence of 2i, taken from the changeset's quote (1, 0); `CHANGESET-private-template-2026-12-24 applied` (0, 1), for 2a.
  - Spine: `Railway template` (1, 0), for 3b.
  - Epics: `A Railway template button deploys` (1, 0); `The owner presses the deploy button` (2, 0); `the Railway button and variables` (1, 0); `## Owner rulings of 24 December 2026` (0, 1); `**Milestone two, named and not planned here` (0, 1).
  - Business model: `Scaffold and runner do not exist.` (1, 0), for 1f; `publish the scaffold as source at zero price` (1, 0), for 1e. Edit 1a appends and has no old text.
  - Each memlog: `CHANGESET-private-template-2026-12-24` on a line that opens `- (change)` (0, 1). For each `.memlog.md`, by its full path: `/usr/bin/grep -c -e '^- (change).*CHANGESET-private-template-2026-12-24'`, without `-E`. Under `-E` the bracket becomes a group and a correct edit prints 0.

  And the new text itself, for every sub-edit that has no check above, or whose check shows only that the old text is gone. Each is searched with `-F` in its edit's file, prints 0 today and 1 after, and 4d's prints 2. The one for 2k opens with a hyphen, so it is given with `-e`.

  ```text
  1a   Amended 24 December 2026 by CHANGESET-private-template-2026-12-24
  1c   that route was closed when the repository became private
  1d   which is built after the scaffold
  1e   by invitation to a private repository and under a licence
  1f   The scaffold is part built
  1g   this reverses runner-first
  2b   deploys their own copy of the template, and gets a blank instance
  2c   UJ-1. The owner deploys their own copy and gets a blank instance.
  2d   creates the services in their own Railway project from that repository
  2d   The services deploy the owner's own repository from the first deploy.
  2e   ### 4.2 Deploy: a blank instance from the operator's own copy
  2f   builds the instance in their own Railway account from that repository, following the setup guide.
  2h   a blank instance has none
  2i   It was public until the owner made it private
  2j   A deploy to another host can follow
  2k   - The deploy to Railway from the operator's own copy.
  2l   A copy generated from the template, deployed by the setup guide
  2m   The deploy's variable list and GPU provider
  3a   the operator, following the setup guide, deploys Go
  3b   the setup guide's Railway deploy
  4b   No Railway template is published, and the supplier receives nothing from Railway about an operator.
  4d   The owner deploys their own copy and reaches a signed-in, empty console.
  4g   generating the operator's own private repository from the template; creating the Railway services from it
  ```

  Search the starred milestone string with `-F`. Run mutation row 18 here, in `$SCRATCH`, and record both runs. Confirm each "today" count before trusting its "after". The counts above were run on 24 December 2026, except the one marked as taken from the changeset's quote, which the developer runs first. The new-text block was run that day on the files as they stand and on copies with the changeset applied in a scratch folder.
- [x] **A2.** Apply Edit 1 to the business model, Edit 3 to the spine and Edit 4 to the epics, by text match (decision 1). The commit comes at A4.
- [x] **A3.** Apply Edit 2 to `$PRD`, and the PRD's and the spine's memlog lines, in the archive. Commit there on its `main`, staged by name. A session the owner attends commits under the identity the archive's earlier commits carry (its log shows it), on the owner's word. An unattended session commits as the machine account (delegated ruling 4): it gives that one `git -C "$ARCH" commit` the name and email that `git config` prints in `$WT`, each with `-c` placed before the word `commit`, and leaves the archive's configuration as it is. The archive is the owner's private repository and no gate of this one reads it. Do not push it: pushing the archive is the owner's. Record the commit's identifier, here and in the owner-queue file beside the push that waits.
- [x] **A4.** Run every check again. Record each count beside its expectation. Change the changeset's status line to the form decision 1 gives. Then commit Group A in this tree, once: the three governing documents and the changeset's status line.
- [x] **A5.** Nothing to write. `docs/decisions/CHANGESET-epics-residue-2026-12-24.md` came with this file's pull request, PROPOSED, with its two edits and their checks (Ruling 7, option A; delegated ruling 2). Read its status line on `main`. Unless that line says the owner has approved it, apply nothing, leave the file as it is, and leave it listed in the owner-queue file. If it does say so, apply the two edits in the second pull request by text match, run its checks before and after, and change its status line as A4 does.

### Group B: the notice (AC 8)

- [x] **B1.** Write the root `LICENSE` with the wording the owner chose at Ruling 5, whose text is in that ruling. Stage it. Run the boundary gate and denyscan; both exit 0.
- [x] **B2.** In a scratch clone under `$SCRATCH`, stage one line from the archive's plants file (not line 3, 8, 9 or 13, which plant excluded forms and exit 0; 1-8:465; 1-8:660) into a copy of the notice and run the gate: exit 1, with the gate's summary line printed in both runs. That line opens `boundary:`, ends with the self-test's verdict and goes to stderr; a hit line goes to stdout. Record the plant's line number in the plants file, each run's exit, and each run's summary line. Never record the hit line: it quotes the plant, and the gate would then refuse this file (1-8:660). Delete the clone with a plain command that names its full path; if that is refused, record it and leave the clone, which is under `$SCRATCH`.
- [x] **B3.** Add the README's "Licence" section, as its last section (decision 3). Two sentences, for instance: "All rights are reserved: see `LICENSE`, and `THIRD-PARTY-NOTICES.md` for the components that keep their own licences. The notice's wording awaits counsel's review." Commit B1 and B3 together.

### Group C: the README and the guide (AC 3, AC 4)

- [x] **C1.** Rewrite the README's "Deploy" section: no button, no address; three sentences on what the guide walks; the plain-Docker sentence kept. Reword readme:46 ("on a fresh Railway deploy") only if it no longer reads true, and readme:176 ("the template sets") to decision 5.
- [x] **C2.** Rewrite `docs/setup-guide.md` as decision 4 lays out. Every Railway and GitHub statement cites its page and the date read. Write the migrator's database reference as `${{Postgres.DATABASE_URL}}` followed by the query, with no `@` in that value (2-9:188; 2-9:541). The guide's last section opens by saying the walk has not yet been made on a copy (decision 4, section 9).
- [x] **C3.** Reword the four comments of decision 8.
- [x] **C4.** After D1: `git grep -n -i -P` over the README, the guide and `server/` for decision 6's five patterns, after a plant shows each fires. What remains is only in `links_test.go` and `guide_test.go`: their patterns, messages and planted controls. Today every hit under `server/` is in `links_test.go`, its header comment among them, which D1 removes.

### Group D: the tests (AC 9, AC 10)

- [x] **D1.** Turn `TestTheRailwayLinksCarryNoQuery` round, add `TestTheGuideWalksTheOperatorsOwnCopy`, and add the fifth rule to `TestTheGuideMatchesConfig` with its fixed tables updated (decision 6).
- [x] **D2.** Run the mutation table's rows 1 to 16 and 19. Record (a) and (b) for each.
- [x] **D3.** From `server/`: `go vet ./...`, `gofmt -l .`, `go test -race ./...` with the database tests not skipped (readme:56-57 says how), `go run ./cmd/deploysmoke run ..`, the seam check, both gates and both history scans (`-history HEAD -exclude origin/main`). Record the deploy check's verdict line. An unattended session then runs the simulation that "What the standing instructions change in this file's own rules" describes, and records its four exits.
- [x] **D4.** Open the first pull request as the machine account. Confirm a run started; read every job. If no run starts, see whether Actions use is blocked (fact 13); if it is, record that and point to the payment act in the owner-queue file. The owner merges.
  - **Where it waits (24 December 2026).** Not the owner's, and not ticked from inside this file: the pull request is opened, its run read and the merge made after this file's last commit, so its number and each job's verdict are on the pull request itself and in the session's closing report. An unattended session merges it ("What the standing instructions change in this file's own rules"). The next step that edits this file ticks the box.
  - **Done (24 December 2026; ticked at the code review, the next step that edited this file).** Pull request 8, opened by the develop session as the machine account; every one of its 28 checks passed; merged by squash as `dad89e1` at 07:53 UTC, the branch kept; the run on `main` at that commit (51540088520) succeeded.

### Group E: the template flag and the copy (AC 2, AC 5)

- [ ] **E1.** *Owner:* mark the repository a template; note the Railway template's deployment count, then unpublish it (Railway offers a template's metrics while it is published; RW templates/metrics), and delete it or say it stays. Record each with its date, and what `gh api` and the marketplace page then show.
  - **Where it waits (24 December 2026).** Waits for the owner: acts 4 and 5 of the owner-queue file; what is then seen is its test 1.
- [ ] **E2.** *Owner:* put Ruling 1's account in place. Converting a member to an outside collaborator leaves the account's repository role as it was, so Read is set as a second step (GH converting an organization member to an outside collaborator).
  - **Where it waits (24 December 2026).** Waits for the owner: act 6 of the owner-queue file. Development on the template pauses from that act until act 8.
- [ ] **E3.** Generate the private copy from `main`, by Ruling 1's route (decision 7). Record what each route did (fact 9), and read the copy's visibility back.
  - **Where it waits (24 December 2026).** Waits for acts 4, 6 and 7 of the owner-queue file, in one sitting the owner attends; what is then seen is its test 2.
- [ ] **E4.** Record AC 5's evidence (decision 7). If no run started, record that, start one with an empty commit pushed by the copy's owner, and write what an operator must do into the guide's second section.
  - **Where it waits (24 December 2026).** Waits with E3: test 2 of the owner-queue file.
- [ ] **E5.** *Owner:* restore the machine account's membership and Write. The membership comes back by an invitation that the machine account accepts. Confirm with `gh api` before any further push to the template.
  - **Where it waits (24 December 2026).** Waits for the owner: act 8 of the owner-queue file.

### Group F: the deploy (AC 6, AC 7)

- [ ] **F1.** Make the deploy from the copy, following the guide as the development branch holds it and keeping the list of actions (AC 6's reading). Under Ruling 1's option A the owner gives each step that is theirs, and the agent drives the browser on the owner's word. Record whether the Postgres image can be set before the database's first start; if it cannot, the pin is refreshed to the image Railway starts with, and the guide says so. Record also: whether Railway allows decision 4's order; whether the instance's reference made the migrator deploy first (decision 5); and, if tried, whether a template function typed into a variable was evaluated.
  - **Where it waits (24 December 2026).** Waits for the owner: act 9 of the owner-queue file, after acts 7 and 8; what is then seen is its test 3. The two notes the develop step left at act 9 say what F1 writes down, and that seeing a sign-in code arrive needs Railway's Pro plan (delegated ruling 5).
- [ ] **F2.** Record what the deploy showed (decision 7), and each thing the guide left out. Fix the guide on the branch, and repeat the walk from the first fixed step.
  - **Where it waits (24 December 2026).** Waits with F1: act 9 and test 3 of the owner-queue file.
- [ ] **F3.** Switch on Wait for CI on both services, and add the ruleset if the copy's plan allows it. Record what each screen showed; if the plan does not allow the ruleset, record that the ruleset step was not shown, and on which account it could be.
  - **Where it waits (24 December 2026).** Waits with F1: act 9 of the owner-queue file; the ruleset on the copy is its test 4.
- [ ] **F4.** Rewrite the guide's "As seen on a test deploy" from F1 to F3. Read the copy's commits and the project's deployments, and record both lists.
  - **Where it waits (24 December 2026).** Waits for F1 to F3. Until then the guide's last section opens by saying the walk has not been made on a generated copy, and lists what nobody has seen.
- [ ] **F5.** Open the second pull request as the machine account, with the guide's fixes and, if approved, the residue changeset applied. Confirm its run started. The owner merges.
  - **Where it waits (24 December 2026).** Waits for F1 to F4: the second pull request, and the first half of test 5 of the owner-queue file.
- [ ] **F6.** Read the copy's commits and the project's deployments again: nothing new. Then bring the merged guide into the copy by hand, push it as the copy's owner, and record Railway's hold, the approval and the deployment that follows (AC 7).
  - **Where it waits (24 December 2026).** Waits for the owner: act 10 of the owner-queue file, after the second pull request has merged; what is then seen is its test 5.

### Group G: the record

- [ ] **G1.** `deferred-work.md`: close dw:354's two open limbs and dw:382 as replaced; mark dw:378 closed in part (the README is no longer silent on a licence; the licence is still G-1's); annotate dw:107 and leave it open (the notice names the supplier's organisation and no person and removes no seed; what the licence names is still owed); reword dw:209, dw:356, dw:357, dw:371, dw:383 and dw:385; in dw:379 mark the template's move and its community thread overtaken and keep the mailbox limb; in dw:380 strike the wait on the second person's deploy and keep the deletion owed to the owner, with dw:361's scratch branch that falls due with it; add to dw:381, the deploy-wizard candidate, that it would now build the services and not deploy a template; add this story's "Owed" section. Each note is made in that file's own way, a bold-labelled sentence appended on the item's own line, and nothing is struck. Of dw:354 and dw:382, the eject limb closes outright with the first pull request; the deploy limb is replaced then, and shown only by Groups E and F.
  - **Where it waits (24 December 2026).** Done in the first pull request, 24 December 2026: every note this task lists is made in `deferred-work.md`, each as a bold-labelled sentence on the item's own line, and this story's "Deferred from" section is added. What is said there as closed is only what Groups A to D close: the eject limb of dw:354 and dw:382, the README's silence on a licence (dw:378, in part), and the template's move (dw:379, overtaken by the owner's ruling). Waits with the third pull request: the notes that say Groups E and F showed the deploy from a copy, which nobody has yet seen.
- [ ] **G2.** `sprint-status.yaml`: this story's row, and the Epic 2 comment's title (line 72), which still reads "from one button". Its `last_updated`, on lines 2 and 52, moves with them.
  - **Where it waits (24 December 2026).** Done in the first pull request, 24 December 2026: the Epic 2 comment's title, this story's row (`review`, with what the pull request carries and what waits where) and `last_updated` on both lines. Waits with the third pull request: the row's last state.
- [ ] **G3.** This file's Dev Agent Record, File List and Change Log, with AC 7's evidence. Open the third pull request as the machine account; confirm its run started.
  - **Where it waits (24 December 2026).** Done in the first pull request, 24 December 2026: the Dev Agent Record, File List and Change Log for Groups A to D. Waits for Groups E and F: AC 2, AC 5, AC 6 and AC 7's evidence, and the third pull request.

### Review Findings

Code review of 24 December 2026 on Fable 5.1 (`claude-fable-5-1`), of pull request 8 (`dad89e1`, merged) read against its parent `7faeac7`, on `story/2-11-review`, by an unattended session under the owner's standing instructions of that day. Three layers, each a fresh read-only agent of the same model: a blind hunter and an edge-case hunter on the diff, and an acceptance auditor on this file against the tree, GitHub and the archive. Beside them: a transcription check of the changeset against the four documents and the archive's commit, three agents that ran the mutation table's rows 1 to 16 and 19 and tried twenty further changes to the checking code, and the session's own run of rows 17 and 18 and of every local check. Each finding was verified by the session before triage; the ones below stood, and ten more were dismissed (the Code Review Record lists them). "The guide" is `docs/setup-guide.md`; line numbers are the first pull request's.

- [x] [Review][Decision] AC 4's clause on what Railway reports to a template author was met by wording: the guide's "What the supplier receives" said that Railway shows totals to the author of a published template, in the one form the walk test's third phrase did not read — taken as delegated ruling 9, option A: the two sentences cut, the phrase widened and a fourth added, with eight plants and six honest controls [docs/setup-guide.md:242; server/cmd/deploysmoke/guide_test.go:410]
- [x] [Review][Patch] The links test's own query clause, `strings.Contains(l, "?")`, was held by no control: a "?" inside a fragment (`#?referralCode=abc`), which Go's parser calls no query, was refused by that clause alone, and the clause removed left every planted control green; three controls now hold it [server/cmd/deploysmoke/links_test.go:163]
- [x] [Review][Patch] `railwayLink` required a non-empty userinfo part, so `https://@railway.com/?referralCode=abc` was no Railway link to it and carried its query past the test [server/cmd/deploysmoke/links_test.go:26]
- [x] [Review][Patch] Rule 5 read `prompted` only as the bare word with spaces round it, so `*prompted*`, `**Prompted**`, `(prompted)`, `"prompted"`, `_prompted_`, `prompted.` and `prompted` followed by a no-break space passed as values; `placeholderWrap` is trimmed first, and seven plants hold it [server/cmd/deploysmoke/guide_test.go:64]
- [x] [Review][Patch] The table parser skipped in silence a row it could not read as a variable row (tight pipes, an indented row, no outer pipes, the name in bold, the name without backticks, more than the name in the first cell), so a variable written that way was held to no rule: its loose reading saw only a backticked first cell behind an outer pipe; `readVariableTable` now returns an error, and `TestTheVariableTableParserRefusesWhatItCannotRead` holds sixteen such rows and three section cases [server/cmd/deploysmoke/guide_test.go:52]
- [x] [Review][Patch] The row pattern's lazy second cell let a row of four cells, and a value holding ` | `, be read with the extra cell or the pipe's remainder taken into the value in silence, which the Traps recorded as a limit to live with; the cells are `[^|]+`, and such a row stops the test [server/cmd/deploysmoke/guide_test.go:62]
- [x] [Review][Patch] The walk test required AC 4's sentence anywhere in the guide, so the sentence moved under another heading passed; it must sit under `## What the supplier receives`, and a plant moves it [server/cmd/deploysmoke/guide_test.go:432]
- [x] [Review][Patch] The links test's header gave no reason a query string on a Railway link is refused, where decision 6 and Story 2.10's decision 10 both rest it on FR-5 [server/cmd/deploysmoke/links_test.go:14]
- [x] [Review][Patch] The owner-queue file's test 2 waited on acts 4 and 6, while its own "Do" line and task E3 need act 7, the browser sign-in, as well [_bmad-output/implementation-artifacts/owner-queue/2-11-deploy-from-the-operators-own-copy-of-a-private-template.md:110]
- [x] [Review][Patch] The README's "Deploy" paragraph speaks of the operator in the third person and then of "your copy or your project without your own action" [README.md:16]
- [x] [Review][Defer] `credentialed` reads a database credential only in a reference to the Postgres service by name, so `${{shared.PGPASSWORD}}`, a shared variable holding the password, passes rule 4 as a plain string [server/cmd/deploysmoke/guide_test.go:43] — deferred, pre-existing: the rule and its reader are Story 2.9's, the guide's tables hold no shared variable, and a shared variable is a setting an operator makes by hand outside the guide
- [x] [Review][Defer] The refused phrases can be dodged at the glyph level: a zero-width or soft-hyphen character inside a word, or emphasis inside it (`**e**ject`) [server/cmd/deploysmoke/guide_test.go:410] — deferred: nobody writes it by accident, the comment on the phrases says it is left, and an agent that writes the guide is held by the rule against hiding text, not by this test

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
| 19 | Repeat the heading `## Wait for CI` lower in the guide | walk test: heading twice |

Rows 17 and 18 are run in `$SCRATCH` and never committed. Row 3's old sentence also turns the walk test red, for its word "marketplace"; the row is read from the links test.

## Dev Notes

### Traps

- **The changeset's line numbers are stale after its first insertion.** Match text (fact 1).
- **The checks as printed in the changeset pass before anything is done** (fact 2). Use task A1's forms.
- **`grep -c` printing 0 exits 1.** Compare the number; treat only exit 2 as a broken check.
- **Two of the changeset's texts carry a space that matters:** Edit 1a's opens with one (cs:40) and Edit 2a's ends with one (cs:136). An editor that trims either changes the edit.
- **Each memlog is a hidden file,** `.memlog.md`. A plain listing of the PRD's folder shows another file with "memlog" in its name, which is not it.
- **The guide's two `###` headings are read by a test** as exact whole lines, and any line in those sections that opens with a backticked cell must be a three-column variable row (fact 6). A settings row such as `` | `PORT` | ... | `` in a two-column table would stop the test. Since the code review the same holds for a row whose first cell holds an upper-case name of three characters or more, with or without backticks, indented or not, with or without its outer pipes: "holds a row the parser cannot read as a variable row".
- **The table parser ends a section at the first later line that opens with `#`** (`guide_test.go:65`). A `####` sub-heading, or a `#` comment inside a fenced block, placed above a variable table hides the table: "holds no variable table".
- **Keep `|` out of every cell of a variable table.** Since the code review the test stops on one in either column, escaped or not, and on a row of two or four cells: "holds a row the parser cannot read as a variable row". Before it, a pipe with a space on each side moved the column boundary and was read silently into the value.
- **`TestNothingReportsToTheSupplier` reads every non-test Go file under `server/`** for five phrases, "licence token" among them (`server/cmd/deploysmoke/supplier_test.go:14`). A comment that quotes Edit 4h in a Go file turns it red. The notice and the guide are not Go and are not read by it.
- **The story file, the notice and the guide are tracked, so both gates read them.** Do not write the gate's pattern literals or a database URL with a user and a host. A digest is not refused: denyscan has no entropy rule (`server/cmd/denyscan/main.go:402-404`).
- **The machine account cannot push to the template while it is at Read** (Ruling 1, option A). Finish and merge the first pull request before E2, and prepare the second on the local branch until E5.
- **The REST endpoint that generates from a template defaults to a public repository** (fact 9). With `gh repo create --template`, pass `--private`, and read the copy's visibility back before anything else.
- **A new organisation's repositories have started with Actions off** although the API reported it on; a push made before it was switched on never got its run. If the copy is made in a new place, look before concluding that CI is broken.
- **A push to the copy by an account with no linked Railway account waits for approval** in Railway (fact 8). Under Ruling 1's option A that is every push, since the copy's owner is the machine account. Record the approval as the operator's own action. Never push to the copy as the owner's GitHub account: its identity is a seed, the copy's CI would fail, and Wait for CI would skip the deploy.
- **A service created straight from a repository builds at once if Deploy Now is chosen.** Create it empty, and set variables, settings and the instance's domain before connecting the repository (decision 4), or the first deployment fails on a missing origin.
- **Railway's screens changed between October and now.** Write what the setting is, then where it was found on the day.
- **`gh pr merge` and repository settings are the owner's.** The session's automatic check refuses them; do not route round it. An unattended session merges its own pull request, as "What the standing instructions change in this file's own rules" says; repository settings stay the owner's there too.
- **The gate's hit line quotes what it matched.** Pasted into this file, the record of task B2 would itself be refused. Record line numbers, exits and summary lines.
- **Fact 8's own words turn the walk test red.** "A template's author is shown totals" matches the refused phrase, and since the code review so does "the author of a published template", the form the first pull request's guide used and the review cut (delegated ruling 9). In "What the supplier receives", give the reason without naming an author: the project is built in the operator's own account from their own repository, and no page gives a repository's owner any report of other accounts' deploys.
- **Task C4's scan holds the README to all five patterns,** though no test holds it to "marketplace" or "eject". Edit 1b's "no marketplace listing exists" is not echoed there.
- **A new repository under `$SCRATCH` takes this machine's global identity,** which is not the machine account's. Set the name and email in it before its first commit (the simulation).

### Testing standards

- Go tests sit beside what they test, read files by relative path from the package, and plant from fixed in-test text, never from the live file.
- A test added here runs in the `test` job with the race detector. No test may skip.
- The deploy check is run locally before the pull request and read in CI after it: its verdict line is the evidence for AC 10.

### References

- The changeset: `docs/decisions/CHANGESET-private-template-2026-12-24.md` (Edit 4f for the acceptance text; cs:389-419 for its checks and its list of what lies outside the governing text).
- Story 2.9: decisions 2 to 6, 12 and 13; its record of the test deploy (2-9:612-621); its working rules (2-9:385-390).
- Story 2.10: decisions 9 to 13; tasks I2 and I4 (2-10:424 and 2-10:426); its "Owed" list (2-10:551 onward).
- The spine: AD-13 (spine:160-169), AD-20 (spine:212), AD-21 (spine:218), AD-24 (spine:236-240).
- The epics: FR-5 (epics:45), FR-6 (epics:46), FR-81 (epics:147), FR-90 (epics:156), FR-91 (epics:159), NFR-4 (epics:166).
- `docs/PLANNING-RECORD.md` for the archive and how to cite it.

## Owed to later stories

- **Whichever story writes the supplier's licence (G-1).** The licence itself; counsel's read of the notice; whether privately supplied source keeps the legal position the business model claims (Edit 1e).
- **The first accepted operator.** A deploy by an account that has never deployed this image, with a Railway account of its own (Ruling 1, option A's cost).
- **Story 11.3.** `AGENTS.md` and the walk start from the guide as this story leaves it; "fresh fork" at epics:1953 and "a fresh test fork" at epics:1965 are read under Edit 4a.
- **Stories 11.3 and 11.4.** The epics put the branch protection and wait-for-CI in Story 11.3's walk (epics:1960, as Edit 4g leaves it); the earlier records give the protection's verification to Story 11.4 (2-9:581; dw:357). Whichever story walks them verifies both on the operator's copy, and says what it found when the plan allows no ruleset.
- **The Epic 3 story that adds the instance's GitHub App.** Unchanged from dw:358, with one addition: the App's commits are pushed by an identity with no linked Railway account, so Railway's deployment approval applies (fact 8).
- **Milestone two.** How an update reaches a copy that shares no history with the template, which the owner's ruling 7 calls a pull request and GitHub does not offer (fact 9); the licence token and the seat report (Edits 3c and 4h).
- **The owner.** What this story's owner-queue file lists: the plan and its payment (Ruling 3), the payment method and the budget (Ruling 4), the delegated rulings to ratify, the residue changeset to approve or refuse, and the acts and tests that wait. The image pins' refresh (dw:365) is listed there too, though it is an older debt: the guide's Postgres pin is now one minor version behind Railway's newest tag.

## Dev Agent Record

### Agent Model Used

Claude Fable 5.2 (`claude-fable-5-2`), in one unattended session that the autopilot runner started on 24 December 2026 under the owner's standing instructions of that day. Its sub-agents ran on the same model: four checkers that brought this file up to date; three that ran the mutation table, three more that ran it again after validation round 1 changed the tests, and one that ran it a third time after round 2; and the validators of each round. After rounds 3 and 4 the session replayed the table with a script of its own. No question was put to anyone during the session, and nobody answered one.

### Debug Log References

Nothing is logged in the tree. The session kept its outputs under `$SCRATCH`, which is not committed:

- `a1-before.txt` and `a1-after.txt`: task A1's 47 checks, before and after application; `verify-live.txt`: the transcription check.
- `uptodate/1-changeset.md` to `uptodate/4-external.md`: the four checkers' findings. `uptodate/railway-docs/` and `uptodate/github-docs/` hold Railway's and GitHub's pages as saved on 24 December 2026, which are what the guide cites.
- `mutation/`, `mutation2/`, `mutation3/`, `mutation4/`, `mutation5/` and `mutation6/`: the mutation table's reports, from the first run and from the runs after validation rounds 1, 2, 3 and 4. The first three were written by agents; `mutation4/` holds the session's replay script and its reports on de8be56 and 233fc35, `mutation5/` its report on a32a8da, and `mutation6/` its report on the merge of the default branch (52522cc). Each holds every row's two outputs. `mutr2.out`, `mutr2b.out`, `mutr3.out` and `mutr4.out`: the further changes to the checking code tried after rounds 2, 3 and 4.
- `d3/`, `d3b/`, `d3c/`, `d3d/` and `d3e/`: the local checks' outputs, on the tip after Group D, on the tips that carry round 2's, round 3's and round 4's fixes, and on the merge of the default branch, the deploy check's runs among them. `p5-reread.txt`: precondition P5's readings. `sim-*`: the simulation's four outputs.
- `validate/`: each validation round's findings, as its agents wrote them.

Six things went wrong on the way, and none is left standing:

1. **The deploy check's first local run failed**, exit 1, with "deploy check FAILED: release: Postgres was not ready within 60 s"; the database container's log said it could not find the key the check mounts. This machine's Docker engine runs in a virtual machine that shares only the home directory, and the check's default work directory is the system's temporary one, as CI uses. The README says to pass `-work` then (2-9:660). Run again with `-work` naming a folder under the home directory, made for the run and removed after it: exit 0. No line of the check changed.
2. **An exit status was once read through a pipeline**, against the Working rules. The command was run again with its output sent to a file and its own exit read; every exit recorded below was read that way.
3. **The script that was to apply validation round 1's fixes to the two test files stopped on a quoting error of its own** before it wrote anything. The fixes were then made as plain edits. The tests had been run between the two and passed, against test files that had not changed; they were run again after the edits, and that run is the one recorded.
4. **One of the fifteen deletions tried on the checking code after round 1 was itself wrong**: it changed the pattern's groups as well as removing the clause, so the test failed for another reason. It was made again with the groups kept, and failed for the reason intended.
5. **Two calls to the registry failed**, with "docker: unknown command: docker buildx": this machine's Docker has no such command. The registry was asked again with `docker manifest inspect`, and those answers are the ones note 6 gives.
6. **Two of the 25 changes tried on the checking code after round 2 survived at first**, and a third had been made wrongly: it failed on a compile error and not on a control. A control was added for each of the two, the third was made again another way, and all three were then caught (`mutr2.out`, then `mutr2b.out`). Note 9 gives the count.

### Completion Notes List

**1. What this pull request carries, and what it does not.** It is the first of decision 2's three. It carries Groups A to D: the approved changeset applied (AC 1), the notice (AC 8), the README and the guide (AC 3, AC 4), and the tests (AC 9, AC 10); and, as "What the standing instructions change in this file's own rules" has it, the record of those groups and the parts of tasks G1 and G2 that they make true. It does not carry Groups E and F. AC 2, AC 5, AC 6 and AC 7 are not met and are not claimed: each needs an act of the owner's, and each waits in the owner-queue file under the act and the test its task names. The status is `review` because the runner's instructions name that word (delegated ruling 7). The review step is the runner's to start; this workflow's closing offer of one was not made, since nobody is there to take it.

**2. This file was brought up to date during development.** Four independent checkers were started as development began, and read this file against the tree at 6ad9877. They ran while all four groups were built. The first checker's dry run of the changeset was in hand before the changeset was applied. Its report was written just before Group B's commit, and the second and third just after it; the fourth was written at 15:57, when Group D's tests had been run red and Group C's README and guide were already rewritten, three minutes before Group C was committed. Their corrections were written into this file after Group D was committed. Nothing they found changed what Groups A and B had built: it added three checks to Group A (note 4) and corrected the wording of tasks A3 and B2. What they found:

- the changeset against the four documents: 28 of 28 quoted anchors exact, each line anchor unique, a dry run on copies matching; nothing wrong;
- the built tree: about 82 cites, none wrong, 5 loose, 11 gaps;
- the prior records: 84 cites, none wrong, 10 loose, 7 gaps;
- Railway's and GitHub's pages, fetched and saved that day: 962 quoted passages checked, 961 found; no statement of this file contradicted, 8 differences of precision, and several things this file did not have, the largest being that Railway allows outbound SMTP only on its Pro plan and above.

Nothing in the design had to change. Seventeen corrections were made to this file where the tree or the pages had moved or the wording was loose, each listed in the Change Log; what the fourth checker found in Railway's and GitHub's pages went into the guide as Group C wrote it; and three questions that arose were taken as delegated rulings 5 to 7.

**3. Preconditions.**

- **P2.** `git status -sb` clean on `story/2-11-develop` at 6ad9877; `scaffold.archive` set; `git config user.name` printed the machine account's name.
- **P3.** Boundary gate on the tree: exit 0, "1395 files, 0 unallowed hits, 0 pattern hits, ... self-test passed". Denyscan: exit 0.
- **P4.** A Docker engine answered (29.5.2).
- **P5.** Read with `gh api` as the machine account, at the start and again after validation round 2, when the output was kept (`p5-reread.txt`), with the same answers both times: the organisation's plan is `team`, with two seats, both filled; the repository's rulesets are `main` (a branch ruleset, active) and `tags` (a tag ruleset, active); `main` reads `protected: true`; the machine account's permission is `write`; `is_template` is false; the branch-protection request still answers 404. Fact 11, the paragraph on the free plan under "For the owner's read" and act 1 of the owner-queue file give the same requests as the create step saw them earlier that day, refused and `"protected": false`: the plan was moved between the two steps, so of what "Owed to later stories" leaves the owner, the plan is done. Whether a payment method or a budget for Actions is in place could not be read: the billing pages are closed to the machine account. That leaves act 2 of the owner-queue file unconfirmed, and it matters from the day the repository is private again.
- **P6.** A local Postgres answered. It is 17.11; CI runs the database tests on 18.6.

**4. Group A (AC 1): the changeset applied.**

- **Before (A1).** All 47 checks printed their "today" count, each read from `/usr/bin/grep -c` with exit 2 treated as a broken check. Mutation row 18 held: (a) with the PRD's path pointed at a file that does not exist, each of the eighteen checks that read the PRD exited 2 and was read as broken, and the script exited 1; (b) with the path restored, each printed its count and the script exited 0. The two outputs are on file (`row18-a.txt`, `row18-b.txt`); the script's two exits were read at the time and not kept. A dry run on copies was byte-identical to the first checker's.
- **Applied (A2, A3).** Edits 1a to 1g to the business model, 3a to 3c to the spine and 4a to 4h to the epics, in this tree, by exact text match, each anchor's count asserted before it was replaced. The epics grew from 2,113 lines to 2,154. Edit 2a to 2m to the PRD, and one line appended to each of the PRD's and the spine's memlogs, in the archive.
- **The archive's commit** is `b81a2ef520c15a81ce4ec118f30be195cfea707d`, on the archive's `main`, made as the machine account by name and email given on that one command (delegated ruling 4). It is not pushed: the archive is one commit ahead of its remote, and pushing it is act 3 of the owner-queue file. The archive now has fourteen commits and two identities, so fact 4's "ends today with a `- (change)` line of 28 September" and delegated ruling 4's "thirteen commits all carry one identity" describe it as it was before task A3.
- **After (A4).** All 47 checks printed their "after" count. Before and after, by the labels of the session's script, which runs the checks task A1 lists:
  - business model: T1 0→1; T2 4→0; 1f's old text 1→0; 1e's old text 1→0; the new text of 1a, 1c, 1d, 1e, 1f and 1g each 0→1;
  - PRD: T3 0→1; T4 7→0; the button's word, any case, 13→1; the old text of 2m and 2i each 1→0; 2a's entry 0→1; the new text of 2b, 2c, 2d (two), 2e, 2f, 2h, 2i, 2j, 2k, 2l and 2m each 0→1;
  - spine: T5 1→0; T6 0→1; 3b's old text 1→0; the new text of 3a and 3b each 0→1;
  - epics: T7 0→10; T8 10→0; T9 0→1; T10 0→2; the old text of 4b 1→0, of 4d 2→0, of 4g 1→0; 4a's and 4h's new text each 0→1; the new text of 4b 0→1, of 4d 0→2, of 4g 0→1;
  - the two memlog lines: each 0→1.
- **Three checks more than task A1 lists**, which the first checker asked for because no A1 check sees them: the two significant spaces of Edits 1a and 2a, and the form of 2a's entry. The counts are the first checker's, taken on its copies before and after its dry run: 0, 0, 1 and then 1, 1, 0. The session kept no run of its own; round 2's auditor ran the three on the documents at `origin/main` and at the branch's tip, and on the archive's PRD before and after its commit, and found the same.
- **The transcription check**: every fenced block and inline pair of the changeset compared with the four documents as they now stand: 39 fenced blocks, 10 inline pairs, none bad.
- **Where the PRD's Edit 2a sits.** Its entry is first inside the one bracket of the frontmatter's `updated:` line, which is the form that line's earlier amendments took and the one decision 1 gives; the memlog line says so. This departs from Edit 2a's own words, which have the added bracket closed at the end of the line: that line has one bracket and no such place (fact 4). The entry's text is 2a's as written, and only where it sits differs.
- **The changeset's status line** now reads APPLIED, in decision 1's form, and names the archive's commit.
- **The two memlog lines**, as this session worded them (decision 1 leaves the wording to the developer). The PRD's:

  > - (change) 24 Dec, owner approved CHANGESET-private-template-2026-12-24 as written, all four edits, after nine rulings taken one at a time the same day: licensed private access to a private template repository; the source at no price; the Railway template unpublished, the README's button removed and eject no longer a step; the boundary gate unchanged, with an all-rights-reserved notice that names the supplier and no person; the requirement set open and public; scaffold first; the repository a GitHub template, from which an invited operator generates a private repository with one commit and none of the supplier's history; the licence token, the seat report, pack updates by pull request and creator accounts as milestone two; the machine account the only author the gate accepts. Story 2.11's development applied Edit 2 to this PRD, every sub-edit as written (2a to 2m): FR-5 (2g) is now "Deploy to Railway from the operator's own copy", with no Railway template published and nothing reported to the supplier by Railway; UJ-1 (2c, 2d), s4.2's heading and first sentence (2e, 2f), NFR-4 (2j) and SM-1 (2l) follow it, and so do the five other lines that named the button, the template or a public repository (2b, 2h, 2i, 2k, 2m). 2a's entry is first inside the one bracket of the frontmatter's updated line, the form that line's earlier amendments took. Reason: the owner made the template repository private and ruled that it stays private, and the PRD still described a public repository, a deploy button, a marketplace listing and eject. Rejected: rewriting Stories 2.9 and 2.10; rewording every "fork"; a private Railway template in place of the guide's walk; answering in the text whether source supplied privately keeps the position published source had (counsel's, G-1). Status left final

  The spine's:

  > - (change) 24 Dec, owner approved CHANGESET-private-template-2026-12-24 as written, after ruling the same day, in nine rulings taken one at a time, that the template repository is private, the Railway template is unpublished and an operator deploys their own copy. Story 2.11's development applied Edit 3 to the spine, in the template repository's tree, every sub-edit as written and no AD changed: the "Operator production" row (3a) has the operator, following the setup guide, deploy Go, the migrator and Postgres from their own repository, where the button deployed them; the s4.2 row (3b) names the setup guide's Railway deploy, where it named a Railway template; the out-of-milestone line (3c) gains the seat report, the any-stack conformance runner and a deploy button on any host, and says that the licence token, the seat report, update PRs, the control plane and the runner are milestone two. Reason: with the repository private and no template published, no button deploys anything, and the spine still said one did. Rejected: a private Railway template in place of the guide's walk; rewording every "fork". Status left final

- **A5.** `docs/decisions/CHANGESET-epics-residue-2026-12-24.md` read on `origin/main`: PROPOSED. Nothing was applied and the file is untouched. It stays listed in the owner-queue file.
- **No write was refused.** The session's automatic check let every write to a governing document through, so act 14 of the owner-queue file has nothing under it.

**5. Group B (AC 8): the notice.**

- `LICENSE` is new at the root, eleven lines, in the wording of Ruling 5. It names the supplier's organisation and no person. The README's last section, "Licence", is two sentences: one points to the notice and to `THIRD-PARTY-NOTICES.md`, and one says that the notice's wording awaits counsel's review (G-1), which is where decision 3 puts that mark.
- **B1.** With the notice staged: boundary gate exit 0 ("1396 files, 0 unallowed hits, ... self-test passed"); denyscan exit 0.
- **B2, mutation row 17: held.** In a scratch clone, line 1 of the archive's plants file was staged in a copy of the notice. (a) Exit 1; summary line "boundary: 1396 files, 1 unallowed hits, 0 pattern hits, 0 allowed, 0 allow-list rows, 174 seed rows, 28 one-token lengths, self-test passed". (b) With the plant removed: exit 0, the same line with 0 unallowed hits. The hit line is not recorded. The clone was deleted by a plain command naming its path, and nothing planted was committed. The row was run twice: at task B2, when only run (b)'s output was kept on file, and again after validation on the tip that carries round 1's fixes, with both runs' exits and summary lines kept. Both times it held, with the same two lines; of the first run, (a)'s line and exit are as the session read them, and only (b)'s is on file.

**6. Group C (AC 3, AC 4): the README and the guide.**

- **The README.** Its "Deploy" section has no button and no address: a paragraph on what the guide walks, and the plain-Docker sentence kept. The sentence on the instance secret in "Configuration" follows decision 5. The sentence "on a fresh Railway deploy" still reads true and is left. The first paragraph's "any creator, school or agency deploys" is left as it reads, and is listed for the owner beside the three places of delegated ruling 3.
- **The guide** is rewritten whole, in the nine sections of decision 4 and with decision 5's secret. Its statements about Railway and GitHub cite the page each was read on, and the pages are the ones saved on 24 December 2026. Validation did not find one of them wrong against a page; what it found unsupported, miscited or loose, and what was done, is in note 9. Three things in it go beyond decision 4's words, each under a delegated ruling or recorded here:
  - it asks for Railway's Pro plan, because of mail (delegated ruling 5);
  - its Postgres step reads the new database's version first, and treats the pinned image as the end state only where the database is not already on a newer 18 (delegated ruling 6). On 24 December 2026 the public registry still answered for the pinned digest when asked by digest (`docker manifest inspect`, exit 0; the answer is kept in `pin-old.out`, which carries neither the reference asked for nor the exit, so this one reading rests on the session's word); the tag `18.6` had been rebuilt and pointed at another digest; the tags `18` and `18.7` shared a third. The pin is kept, the guide says it is an older build, and its refresh stays owed (dw:365; the owner-queue file);
  - its last section, "As seen on a test deploy", opens by saying that nobody has followed these steps on the screens, lists twelve things that are therefore unseen, and keeps from the deploy of 7 October 2026 only what still bears on a project built by hand.
- **AC 4's sentence** is in the guide word for word, with "Railway's documented behaviour as read on 24 December 2026" beside it. The paragraph also says, once, that Railway shows totals to the author of a published template, in the words the Traps give so that the walk test does not refuse them. The first validator of the guide noted that the test is met by wording, left whether AC 4's clause tolerates it to the owner, and judged it tolerable. It is the story's own prescription, and is left for the owner to read.
- **C3.** The four comments of decision 8 are reworded: one in the `Dockerfile`, two in `server/cmd/deploysmoke/run.go`, one in `server/cmd/boundary/history.go`. With every comment line removed, each of the three files is identical at `origin/main` and on this branch; the second validator of round 1 compared them.
- **C4.** Decision 6's five patterns were each shown to fire on a planted line in a scratch folder (exit 0, one line each; the folder then deleted). Over the README, the guide and `server/`, each then hit only `links_test.go` (the button's image and the template address) or `guide_test.go` (the three phrases): patterns, messages and planted controls, and nothing else.

**7. Group D (AC 9, AC 10): the tests.**

- **Red first.** The three tests were written before Group C changed the README and the guide, and failed against the old text as intended: the table test with seven lines of rule 5 (six values `prompted`, the migrator's secret a template function); the walk test with five headings missing, the sentence missing and nine refused phrases; the links test with the button's image and three template addresses.
- **Green.** After Group C: `go test ./cmd/deploysmoke/ -run` of the three, exit 0; again after each later change to the guide or the tests.
- **What the tests do beyond decision 6's words,** each a routine choice and each pinned by a control or a plant:
  - the links test reads a template address and the button's image from the address's path as well as from the text, so that a numbered port, a doubled slash, a dot segment, a percent-encoded letter and a backslash are not ways past it, with or without a sentence's punctuation after them (decision 6 allowed widening or saying they are left);
  - it refuses a bare template address that is followed by underscores or hyphens with no letter or digit straight after them, or by two hyphens: decision 6's pattern lets an underscore or a hyphen continue the word, so closing emphasis or a dash hid the address, with or without a sentence's punctuation after it (the last was closed after round 4);
  - it reads the button's image only as the first thing in the path; it reports a link Go's parser cannot read as unread, where the older code called it a query string; and a link whose host goes on after Railway's name as another site's is not counted as the one Railway link it requires, nor held to the query rule;
  - the walk test's first phrase is refused after anything but an ASCII letter, so Markdown's underscore emphasis does not hide it, and its third takes a typeset apostrophe;
  - rule 5 reads `prompted` in any case with space round it, and a function call that opens a reference's braces.
- **Where the links test does less than decision 6's words.** Decision 6 refuses "any match" of its two patterns. The test reads Railway's host only where a host name can begin, so a match inside another site's name is not refused, and neither is a Railway address written straight after a letter, a digit, a percent-encoded slash, or a single hyphen that follows one of those. Round 1 asked for the first, and rounds 2 and 3 named the rest; it is delegated ruling 8.
- **What the tests are not held to,** as decision 6 has it or as validation found and this session left. The comment in `links_test.go` names the spellings that pass: a backslash escape or a character reference inside a Markdown address; a dot after the host or a colon with no port; a line break or tab inside an HTML attribute; a percent-encoded or mapped character in the host; a character that ends the reading inside the address; a malformed escape beside a percent-encoded letter, in an address written with no scheme; and, for the query rule, a link with no scheme, with a scheme and no two slashes, or with two "@". A button whose image is not Railway's own file passes. The README is held to no phrase. Rule 5 reads `prompted` as a whole value only, and `secret (32)`, with a space and outside a reference's braces, passes it. A walk heading is an exact line. Honest text that the patterns refuse, as given: "GitHub Marketplace", "template authoring", "nothing to eject", a documentation path that opens `/deploy/` or `/deploy--`, an operator's own domain with the path `/deploy`, a value that says "secret(s)", another site named `my--railway.com` or with an underscore or a letter outside ASCII straight before the word, another site whose name goes on with a letter outside ASCII straight after Railway's, and, from Story 2.10's query rule, an example of the operator's own domain with a query and a question that ends on a link. The guide's one Railway link is not counted, and the test then says that no Railway link was read, if it is written in underscore emphasis with no slash after the host, or straight before a dash typed as two hyphens and a word. A refusal quotes the address with any punctuation that follows it, and no test reads the wording of a message. The guide's page citations, 29 different Railway paths as it stands, are bare paths that no test reads; each was found in the pages saved that day. These are in `deferred-work.md` under this story.
- **D2: the mutation table. All nineteen rows held.** Rows 17 and 18 are in notes 5 and 4. Rows 1 to 16 and 19 were run by three agents, one to a test, each in its own scratch copy of the branch's tip, (a) with the mutation and (b) restored and compared byte for byte:

  | Row | (a) exit, and what the test said | (b) exit |
  |---|---|---|
  | 1 | 1: "a deploy button is present", and "a template address is present" for its target | 0 |
  | 2 | 1: "a deploy button is present" | 0 |
  | 3 | 1: "a template address is present" | 0 |
  | 4 | 1: "a template address is present" | 0 |
  | 5 | 1: "no Railway link was read" | 0 |
  | 6 | 1: "carries a query string" | 0 |
  | 7 | 1: `order:` | 0 |
  | 8 | 1: `heading missing:` | 0 |
  | 9 | 1: `sentence missing:` | 0 |
  | 10 | 1: `refused phrase:` | 0 |
  | 11 | 1: `refused phrase:` | 0 |
  | 12 | 1: `refused phrase:` | 0 |
  | 13 | 1: "a template address is present" | 0 |
  | 14 | 1: the guide has no "### The migrator" section | 0 |
  | 15 | 1: rule 5, and no other rule | 0 |
  | 16 | 1: rule 5, and no other rule | 0 |
  | 19 | 1: `heading twice:` | 0 |

  Row 5 rests on one link: the README and the guide hold a single link to Railway between them, the documentation's front page in the guide's third paragraph, and the test's floor is a count over both files. Row 3's sentence also turns the walk test red, for its word "marketplace", as the first and third runs showed; the row is read from the links test.

  **Run five times.** The table above is the second run's, and the later runs' rows read the same (below). The first was against the branch's tip after Group D (8da19b5), and all seventeen rows held. Validation round 1 then changed both test files and the guide (note 9), so three fresh agents ran the same seventeen rows again against the tip that carries those changes (fceb602), each in a new scratch copy: seventeen of seventeen held, each (a) printing one problem line of the kind named and no other kind, row 1 excepted, which prints the button and its target. Probes made beside the rows, not counted as rows: `Prompted` in capitals with spaces is still rule 5; renaming `### The instance` stops the test with "no ... section"; a bare `secret(32)` is rule 5; and the honest value "yours: a new secret (the output of `openssl rand -hex 32`)" passes, which before round 1 it did not.

  Validation round 2 changed the guide and both test files again, so the seventeen rows were run a third time against the tip that carries those changes (de8be56), by one agent in three new scratch copies, one to a test: seventeen of seventeen held. Each (a) exited 1 and printed one problem line of the kind named and no other, row 1 excepted as before; each (b) was compared byte for byte with the tip and exited 0. The same probes came out the same, and row 3's sentence, put into the guide, turned the walk test red for its word "marketplace" and for nothing else.

  Validation round 3 changed the same three files once more, so the seventeen rows were run a fourth time, against the tip that carries those changes (233fc35). This run was made by a script this session wrote (`mutation4/replay.py`) and not by an agent, in one scratch copy made from the commit: for each row it puts the change in, runs the row's test, takes the change out, compares the file byte for byte with the commit's, and runs the test again. The script was first tried against de8be56, where it agreed row for row with the third run. On 233fc35, seventeen of seventeen held: each (a) exited 1 with a problem line of the kind named and no other kind, row 1 excepted as before; each (b) compared identical and exited 0; and the three tests passed unmutated before the first row and after the last. The probes beside the rows were not made again in this run. Round 4's auditor of this record ran the script again on the same commit and got the same report, line for line.

  Validation round 4 changed the two test files, so the script ran the seventeen rows a fifth time, against the tip that carries those changes (a32a8da; `mutation5/replay.md`): seventeen of seventeen held, in the same way, and the three tests passed unmutated before and after. It ran them once more on the merge of the default branch that note 8 gives (52522cc; `mutation6/replay.md`), which changes none of the three files: seventeen of seventeen again.

- **D3: the local checks,** from `server/`, each read by its own exit. All of them were run four times, with the same results: on the tip after Group D (8da19b5; outputs in `d3/`, where the first run's `gofmt` output and its exits other than the deploy check's were read at the time and not kept), and on each of the three tips that carry validation's fixes, with every output and exit kept: round 2's (de8be56; `d3b/`), round 3's (233fc35; `d3c/`) and round 4's (a32a8da; `d3d/`). The default branch then moved, and was merged into this branch before the push (52522cc; note 8). The merge brings four files under `_bmad-output/` and `docs/decisions/`, none of which these checks read; all of them were run a fifth time on it all the same, with the same results (`d3e/`). No commit after the merge changes a file these checks read, other than this record.
  - `gofmt -l .`: exit 0, nothing listed. `go build ./...`: exit 0. `go vet ./...`: exit 0. `go vet -tags egressplant ./cmd/instance`: exit 0.
  - `go run ./cmd/seamcheck .`: exit 0, "seamcheck: all 19 seam assertions pass".
  - `go test -race -count=1 ./...` with `INSTANCE_REQUIRE_DB=1` and a fresh local database each time: exit 0; 32 packages ok, 5 with no test files, none failing. `INSTANCE_REQUIRE_PASSWORD_AUTH` is CI's and was not set here, so a test that needs password authentication may have skipped locally.
  - **The deploy check** (AC 10), `go run ./cmd/deploysmoke run -work <a folder under the home directory> ..`: exit 0 all five times. Its verdict line: "deploy check passed: migrated, ready, console served, nothing reached outside; planted calls caught: 3 of 3". Its very first run, without `-work`, failed for the reason the Debug Log gives.
  - Between the first two full runs, after round 1's fixes (fceb602): `gofmt` and `go vet` on the package, the three tests, and four packages with `-race` (`cmd/deploysmoke`, `cmd/boundary`, `cmd/requiredchecks`, `cmd/denyscan`), each exit 0. `cmd/seamcheck`, whose own test reads every Go file under `server/`, was not among them then; it is in each later full run, and round 2's auditor ran it at fceb602 and saw it pass. After round 4's fixes and before the fourth full run, the same was done with `cmd/seamcheck` as a fifth package: each exit 0.
  - The schema, isolation and pack checks and the web, iOS and Android suites were not run: nothing this story changes reaches them, and it touches nothing under `web/`, `ios/` or `android/`. CI runs them all on the pull request.
- **The simulation** (not AC 5's evidence: only a repository GitHub generates is). A repository of one commit, made in `$SCRATCH` from `git archive` of the branch's tip as it stood after Group D, 1,396 files staged from the tip's own file list, committed under the machine account's name and email, the commit with no parent. Its four exits: boundary gate on the tree 0; denyscan on the tree 0; boundary history scan with the all-zero exclusion 0 ("1 commits, 1396 blobs, 1396 paths, 1 commit objects read, 0 unallowed hits"); denyscan history scan with the same exclusion 0 ("1 commits and 461271 added lines scanned for secrets; none found"). What it shows: a first commit that holds this tree under an accepted identity passes both gates as a new branch's first push would be scanned. What it cannot show: the identity GitHub writes into a generated repository's first commit, and whether that commit's run starts.
- **D4** is not ticked: see the line under it.

**8. Every commit's gates.** Before each commit the files were staged by name, the boundary gate and denyscan were run on the tree, and the archive's forms scan was run over the changed files and the commit message in an empty folder, first with one line of the plants file planted (exit 0, naming the plant's file and no other) and then with the plant deleted (exit 1). After each commit both history scans were run with `-history HEAD -exclude origin/main`. Every one of those exits was as it should be:

| Commit | Boundary, tree | Denyscan, tree | Forms scan | Boundary, history | Denyscan, history |
|---|---|---|---|---|---|
| Group A, ea98b13 | 0 | 0 | pass | 0 (1 commit) | 0 (66 added lines) |
| Group B, d096c8c | 0 | 0 | pass | 0 (2 commits) | 0 (81) |
| Group C, 63d5ee8 | 0 | 0 | pass | 0 (3 commits) | 0 (268) |
| Group D, 8da19b5 | 0 | 0 | pass | 0 (4 commits) | 0 (642) |
| Round 1's fixes, fceb602 | 0 | 0 | pass | 0 (5 commits) | 0 (771) |
| Round 2's fixes, de8be56 | 0 | 0 | pass | 0 (6 commits) | 0 (930) |
| Round 3's fixes, 233fc35 | 0 | 0 | pass | 0 (7 commits) | 0 (1009) |
| Round 4's fixes, a32a8da | 0 | 0 | pass | 0 (8 commits) | 0 (1044) |
| The default branch merged in, 52522cc | 0 | 0 | pass | 0 (9 commits) | 0 (1864) |

The last row is a merge and not a rebase. While this step ran the default branch moved from 6ad9877 to 7faeac7, which is Story 3.1's create step: its story file, its owner-queue file, its sprint row and one changeset. It was merged before the push, so that the one push starts CI once. Nothing conflicted. The sprint file's other rows are as the default branch has them, and this story's row and the Epic 2 title are set in the commit that carries this record. The merge's history scans read the four files it brings as well, which is why the count of added lines jumps.

The commit that carries this record is the branch's last before it is pushed, and it was gated in the same way before and after it was made. A file cannot hold the result of scans made after it was committed, so those exits are in the pull request's text.

**9. Validation by independent agents.**

Each round's agents were new to the work, read this tree without writing to it, and made their experiments in scratch copies. The counts are the agents' own. The standing instructions allow four rounds.

- **Round 1** (two agents, on the tip after Group D, 8da19b5).
  - The guide against the saved pages: 126 statements checked; none wrong, 1 unsupported, 1 miscited, 3 loose, and 8 gaps in the walk.
  - The tests against decision 6: 409 items checked, and 76 changes made to the checking code, of which 54 were caught; 13 findings: no blocker, 4 to fix, 9 minor.
  - All were acted on in fceb602, but for three minor ones that are as decision 6 has them and are noted in `deferred-work.md`. Fifteen changes to the checking code were then tried in a scratch copy, and all were caught.
- **Round 2** (three agents, on fceb602 and on this record as it then stood).
  - The guide: 167 statements checked, 161 standing; 14 findings: none wrong against a page, none miscited, 2 unsupported, 4 loose, 6 gaps in the walk, and 2 of round 1's fixes incomplete. One of the unsupported was a fallback this session had added in round 1, at that round's own suggestion: an instance left to fail and then redeployed, where Railway's pages say a redeploy repeats the deployment as it was. The largest gap was older: the guide named `schema_behind` as the reason an instance is not ready on a first deploy, where the tree's own test requires `login_refused`.
  - The tests: 726 items checked, and 124 changes made to the checking code, of which 76 were caught; 11 findings: no blocker by weight, 4 to fix, 7 minor. One of the four is a blocker by the letter of decision 6, whose "any match" the test no longer held for a host that follows a letter, a digit or a hyphen; the dash was closed and the rest became delegated ruling 8.
  - This record: about 310 claims and 354 changed lines checked; 32 findings: 2 wrong, 2 unsupported, 5 inconsistent, 5 incomplete and 18 loose, none of hygiene. None was about the tree; both of the wrong ones were about what the record said of itself.
  - All 14 on the guide and findings 1 to 10 on the tests were acted on in de8be56. Then 25 changes to the checking code were tried in a scratch copy: 22 were caught at once, two survived and had a control added for each, one had been made wrongly and was made again, and all 25 were then caught. Finding 11 on the tests, two honest sentences that Story 2.10's query rule refuses, is left and noted in `deferred-work.md`. Of the record's 32, 31 were corrected in these four files. One was not acted on: it asked that the words "private again" be backed by a reading of the repository's visibility, and they stand as written under the standing instructions.
- **Round 3** (two agents, on de8be56; this record was being corrected from round 2's audit and was not read again in this round).
  - The guide: the 44 statements that round 2's fixes added or changed, each checked, and the whole guide read again for what they broke; all 14 of round 2's findings answered; 4 findings: 1 wrong against the tree, 1 broken step, 2 refinements; nothing wrong, miscited or unsupported against a page. Both faults were in wording round 2 had proposed and this session had taken as given: that the database roles "do not exist" before the migrator has finished, where the migrator makes them first and gives them their passwords last; and a fallback that said to leave a variable off which the step before had staged.
  - The tests: 362 link texts, 133 edits to the README and the guide and 166 changes to the checking code, of which 131 were caught; 9 findings: no blocker, 3 to fix, 6 minor. The first of the three was a regression: round 2's host check dropped a Railway link whose host is followed by a comma or by a character a browser drops, from the count and from the query rule.
  - All four on the guide were corrected, and of the tests' nine, the three to fix and what could be held of the minor ones, in 233fc35; ten more changes to the checking code were tried in a scratch copy and all were caught. Left, and noted in `deferred-work.md`: messages that no test reads, unlikely honest text that is refused, and clauses of small weight that no control holds.
- **Round 4** (three agents, on 233fc35 and on this record as it then stood; the last round the standing instructions allow).
  - The guide: the 21 statements in the six lines round 3's fixes changed, each checked against the page it cites or against the tree, and the whole guide read again for what they broke (29 cross-references, 15 numbers, the main path and three fallback paths; the 29 Railway paths, 11 GitHub titles and 10 quotations checked again). All four of round 3's findings answered, and each answer right. No finding, and no change proposed; three things were weighed and not raised.
  - The tests: 466 link texts, 144 edits to the README and the guide, and 231 changes to the checking code, of which 200 ran and 156 were caught; 5 findings: no blocker, 2 to fix, 3 minor. The first to fix: a bare template address in underscore emphasis, with a sentence's punctuation after the closing underscore, passed, while a comment said it could not. The second: six comment sentences, four untrue as written and two loose.
  - This record: about 520 claims checked, and the session's replay script run again with the same report. Of round 2's 32 findings, 29 answered, one in part (the markers then still open) and two not (the one left on purpose, and the date that is set at the commit). 11 findings: none wrong, 2 unsupported, 3 inconsistent, 2 incomplete and 4 loose, none of hygiene. Nothing was wrong about the tree, the commits or the numbers.
  - The round was not clean, and no further round is allowed. The tests' two to fix, and controls for three of the clauses found unheld, were taken as the reviewer had tried them, in a32a8da, with one more comment sentence made exact at the record auditor's word. Eleven changes to the corrected code were then tried in a scratch copy and all were caught, and the mutation table, the local checks and the deploy check were run again on that tip (note 7). The record's eleven were corrected in these four files. Left, and noted in `deferred-work.md`: unlikely texts that one tip reads differently from the one before, two spellings in which the guide's one Railway link is not counted, and clauses of small weight that no control holds. **No independent agent has read round 4's corrections,** to the tests or to this record: the session checked its own work, and the review step is their next reader.

**10. Choices made without a ruling,** each routine and each open to the review step:

- the tests' widenings in note 7, and the choice to name the remaining spellings in a comment and not chase them;
- the Postgres pin kept though its tag has been rebuilt (note 6);
- the guide's citations of GitHub by page title and of Railway by page path, with one link to Railway in all, its documentation's front page;
- the mutation table run by agents the first three times, each test in its own scratch copy, and by the session's own script the fourth and fifth times, in one copy; rows 17 and 18 run by the session itself, since each needs the archive;
- task D4 left unticked for the reason under it;
- `deferred-work.md` annotated in that file's own way, nothing struck.

**11. What was not verified.**

- **No screen was seen.** Nobody has followed the guide on GitHub's or Railway's pages. Every step in it rests on documentation read on one day, and its last section lists what is therefore unseen.
- **AC 2, AC 5, AC 6 and AC 7** wait for the owner's acts.
- **Mail.** That a sign-in code needs Railway's Pro plan is Railway's page, not a test: no sign-in code has been seen to leave Railway on any plan.
- **Payment.** Whether a payment method and a budget for Actions are in place (precondition P5).
- **The database tests on PostgreSQL 18** were not run locally: the local Postgres is 17.11. CI runs them on 18.6.
- **The ruleset step** is written from GitHub's pages. The repository's own ruleset was read as active; an operator's, on a generated repository, has not been made.
- **The archive's commit** is local to the archive until the owner pushes it.

**12. The acceptance criteria, one by one.**

| AC | State after this pull request | Evidence |
|---|---|---|
| 1 | met | note 4: 47 checks before and after, the transcription check, the archive's commit |
| 2 | waits | owner-queue acts 4 and 5, test 1 |
| 3 | met as text; the walk unseen | note 6; the links and walk tests; rows 1 to 8, 13 and 19 |
| 4 | met, with one clause left to the owner's reading | note 6; the owner-queue file; the walk test; rows 9 to 12 |
| 5 | waits | owner-queue acts 4, 6 and 7, test 2; the simulation is not its evidence |
| 6 | waits | owner-queue act 9, test 3 |
| 7 | waits | owner-queue act 10, test 5 |
| 8 | met | note 5; row 17 |
| 9 | met | note 7; rows 1 to 16 and 19 |
| 10 | met locally; CI's `deploy` job is the standing proof | note 7, the deploy check's verdict line; note 6, C3 |

### File List

Changed in this tree by the first pull request, against `origin/main` at 6ad9877:

- `docs/AI-MENTOR-BUSINESS-MODEL-V2.md`: modified (Edit 1a to 1g).
- `_bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md`: modified (Edit 3a to 3c).
- `_bmad-output/planning-artifacts/epics.md`: modified (Edit 4a to 4h).
- `docs/decisions/CHANGESET-private-template-2026-12-24.md`: modified (its status line only).
- `LICENSE`: new.
- `README.md`: modified (the "Deploy" section, one sentence of "Configuration", the new "Licence" section).
- `docs/setup-guide.md`: rewritten.
- `Dockerfile`: modified (one comment).
- `server/cmd/deploysmoke/run.go`: modified (two comments).
- `server/cmd/boundary/history.go`: modified (one comment).
- `server/cmd/deploysmoke/links_test.go`: modified.
- `server/cmd/deploysmoke/guide_test.go`: modified.
- `_bmad-output/implementation-artifacts/2-11-deploy-from-the-operators-own-copy-of-a-private-template.md`: modified (this file).
- `_bmad-output/implementation-artifacts/owner-queue/2-11-deploy-from-the-operators-own-copy-of-a-private-template.md`: renamed from `owner-queue/2-11.md`, and extended.
- `_bmad-output/implementation-artifacts/deferred-work.md`: modified (thirteen items annotated; this story's section added).
- `_bmad-output/implementation-artifacts/sprint-status.yaml`: modified (this story's row, the Epic 2 comment's title, `last_updated`).

Changed outside this tree, in the archive (`$ARCH`), by its commit b81a2ef, which is not pushed:

- the PRD (`prd.md`, Edit 2a to 2m), and the PRD's and the spine's `.memlog.md`, one line appended to each.

Not changed, though the tasks name it: `docs/decisions/CHANGESET-epics-residue-2026-12-24.md` (task A5: PROPOSED, nothing applied).

Changed by the code review, in its own pull request against `main` at `acd7172` (`dad89e1` and one commit after it, Story 3.1's build-order changeset, which this branch took by fast-forward):

- `docs/setup-guide.md`: modified (two sentences cut from "What the supplier receives"; delegated ruling 9).
- `README.md`: modified (one sentence of "Deploy").
- `server/cmd/deploysmoke/links_test.go`: modified (the header's reason; the userinfo part; three controls).
- `server/cmd/deploysmoke/guide_test.go`: modified (the table parser and its new test; rule 5's wrap; the walk test's phrases and section; their plants and controls).
- `_bmad-output/implementation-artifacts/2-11-deploy-from-the-operators-own-copy-of-a-private-template.md`: modified (this file: the status, delegated ruling 9, task D4, Review Findings, three traps, the Code Review Record, this list, the Change Log).
- `_bmad-output/implementation-artifacts/owner-queue/2-11-deploy-from-the-operators-own-copy-of-a-private-template.md`: modified (decision 9; the "Two readings" paragraph; a note under "The same at development"; test 2's acts; the header's note from the review step).
- `_bmad-output/implementation-artifacts/deferred-work.md`: modified (the review's section; two notes on this story's "Noted at validation" items).
- `_bmad-output/implementation-artifacts/sprint-status.yaml`: modified (this story's row; `last_updated`).

## Code Review Record

### Agent Model Used

Claude Fable 5.1 (`claude-fable-5-1`), 24 December 2026, in one unattended session that the autopilot runner started under the owner's standing instructions of that day, in a worktree of its own on `story/2-11-review` cut from `main` at `dad89e1`. The story was developed on Fable 5.2, so the review ran on another model, as the runner requires. Its agents ran on the review's model: three reviewers (a blind hunter, an edge-case hunter, an acceptance auditor), one transcription checker, three mutation agents in round 1 and three in round 2, and one validator of the review's own patches in round 2. No question was put to anyone during the session, and nobody answered one.

### What the review read

Pull request 8 had merged before the review began, so the change under review is `7faeac7..dad89e1`, the squash of the first pull request against its parent, and the review's patches go in a pull request of this branch's own. Nothing the developer wrote was taken on trust. The changeset's application was re-checked against the four documents and the archive's commit: 33 sub-edits exact, none differing, no hunk of the diff unaccounted for, the status line in the form Story 2.10's review set, and the archive's `b81a2ef` touching exactly the PRD and the two memlog files, made by the machine account and not pushed. Task A1's 47 checks were run again on `dad89e1` with the counts expected. The comment-only changes to `Dockerfile`, `run.go` and `history.go` were read as comment-only, and `LICENSE` is byte for byte Ruling 5's text. Every check of note 7 was run again on `dad89e1`, and again on the patched tree. Every row of the mutation table was run by an agent that did not write the tests.

### What the review found, and did

Twenty-two findings stood after verification, and one ruling was taken: 10 patched, 2 deferred, 10 dismissed. Each patch is listed under Review Findings with the plant or control that would have caught it. In sum:

- **The guide.** Delegated ruling 9: the two sentences on the author of a published template are cut from "What the supplier receives".
- **The walk test.** The third refused phrase takes the plural, the possessive with any apostrophe, and between the words spaces, no-break spaces, hyphens or one line break (not a blank line, not a list marker); a fourth takes "author(s) of", up to three words, "template(s)"; the phrases are read over the whole guide, so one broken over a line break is found and the line reported is the match's; AC 4's sentence must sit under `## What the supplier receives`. Eight plants and six honest controls hold them.
- **The table test.** `readVariableTable` returns an error for a row it cannot read; the cells are `[^|]+`; `looseRow` sees a first cell holding a backticked name or an upper-case name however the row is spaced; `placeholderWrap` trims emphasis, brackets, quotes, punctuation and spaces of either kind round `prompted`. Seven plants for rule 5, and the new `TestTheVariableTableParserRefusesWhatItCannotRead`, with a fixture of a settings table, a variable table, a prose line and a second section, sixteen rows it must refuse and three section cases.
- **The links test.** The userinfo part may be empty; three planted controls hold the query clause that Go's parser does not (an empty userinfo, and a "?" inside the fragment, twice); the header gives the reason a query string is refused.
- **The README and the owner-queue file.** The person switch in the "Deploy" paragraph; test 2's acts.
- **The record.** Task D4 ticked; three traps; this record; the owner-queue file's decision 9 and the paragraph it replaces; the deferred-work file's section; the sprint row.

**Deferred, two**, in `deferred-work.md` under "Deferred from: code review of" this story: `credentialed` reads only a reference to the Postgres service by name, so a shared variable holding the password passes rule 4 (pre-existing, Story 2.9's); and the refused phrases' glyph-level dodges, which the comment on them already leaves.

**Dismissed, ten**, each after the session read the code or the text in question:
1. a Railway documentation link whose path opens `/deploy/` is refused: by design, decision 6's second pattern, and development's record lists it under honest text refused;
2. the reading of where a host name can begin counts bytes, not runes: the hosts in question are ASCII, and a letter outside ASCII before the word is a cost delegated ruling 8 lists;
3. the LICENSE's wording: counsel's, by Ruling 5, and the file is byte-identical to the ruling's text;
4. over-refusals of honest text that nobody writes ("template authoring", "nothing to eject", a value that says "secret(s)"): each already in the deferred-work file's "Honest text those tests refuse";
5. a `%5C` escape inside an address: the same list;
6. a walk heading in another case, or the exact heading line inside a code fence: recorded by development as a limit and left;
7. "GitHub Marketplace" refused by the second phrase: recorded by development and left;
8. `secret(` in prose, outside a table: rule 5 reads values, not prose, and no acceptance criterion asks the walk test to;
9. a soft hyphen inside Railway's name in a link: a glyph-level dodge of the kind deferred, which nobody writes by accident, and the test already refuses one written straight after the host;
10. a comma after an address is quoted with it in the links test's message: development's record says so; the message's text, not what the test holds.

**On the status.** The runner's instruction for this step sets the story to `done` when the review's findings are resolved, and they are. Groups E, F and G are still open: AC 2, AC 5, AC 6 and AC 7 wait on the owner's acts, each in the owner-queue file, whose "How the story goes on" says how the rest is started; the sprint row's comment says so too. The word means that what an unattended session can do for this story is done and reviewed.

### The checks, on `dad89e1` and on the patched tree

On `dad89e1`, from `server/`, each exit read on its own:

- `gofmt -l .` printed nothing; `go build ./...`, `go vet ./...` and `go vet -tags egressplant ./cmd/instance`: exit 0; `go run ./cmd/seamcheck .`: "all 19 seam assertions pass", exit 0.
- `INSTANCE_REQUIRE_DB=1 go test -race -count=1 ./...` on a fresh local database (PostgreSQL 17.11; CI runs 18.6): exit 0, 32 packages ok, 5 with no test files, no `SKIP` line.
- The deploy check, `go run ./cmd/deploysmoke run -work <a folder under the home directory> ..`: exit 0, "deploy check passed: migrated, ready, console served, nothing reached outside; planted calls caught: 3 of 3". The review changed no file the check reads; CI's `deploy` job runs it on the head commit.
- The boundary gate on the tree: exit 0, "boundary: 1399 files, 0 unallowed hits, 0 pattern hits, 0 allowed, 0 allow-list rows, 174 seed rows, 28 one-token lengths, self-test passed". Denyscan on the tree: exit 0.
- Row 17, in a one-commit scratch clone with a line of the plants file appended to the notice and staged: the gate exit 1, "1 unallowed hits"; the plant removed, exit 0; the clone deleted. Row 18: `grep -c` against a missing path, exit 2; against the real path, 0 printed and exit 1.

After the patches, on the tree as committed, each run again from `server/` and each exit read on its own: `gofmt -l .` printed nothing; `go build ./...`, `go vet ./...` and `go vet -tags egressplant ./cmd/instance` exit 0; the seam check "all 19 seam assertions pass", exit 0; `INSTANCE_REQUIRE_DB=1 go test -race -count=1 ./...` on a fresh local database exit 0, 32 packages ok, 5 with no test files, no `FAIL` and no `SKIP` line; the boundary gate on the tree exit 0, "boundary: 1400 files, 0 unallowed hits, 0 pattern hits, 0 allowed, 0 allow-list rows, 174 seed rows, 28 one-token lengths, self-test passed" (the file more than before is Story 3.1's changeset, taken from `main`); denyscan on the tree exit 0, "1400 tracked files scanned for secrets". The forms scan over the changed files, the commit message and the pull request's text, in an empty scratch folder: exit 0 naming the plant, then exit 1 with the plant deleted. Both gates' history scans (`-history HEAD -exclude origin/main`) run after the commit, and their exits are on the pull request. The deploy check was not run again locally: the review changed no file it reads, and CI's `deploy` job runs it on the head commit.

### The mutation table, run by the review

Rows 1 to 16 and 19 were run on `dad89e1` by three agents, one to a test, each in a scratch copy of the tree: all seventeen held, each (a) exiting 1 with one problem line of the kind the row names (row 1 also naming the button's target, as the row allows), each (b) restored byte for byte and exiting 0. Rows 17 and 18 are above. After the patches, three fresh agents ran the seventeen rows again on the patched tree, with thirteen further rows beside them (the seven new rule 5 and parser plants as guide edits, the four new phrase plants, AC 4's sentence moved, and two honest lines that must pass): all held. One restore in round 2 was redone from the pristine copy after a harness error of the agent's own, and the (b) recorded is the redone one.

**Changes to the checking code, beyond the table.** Round 1 tried twenty on `dad89e1`: seven on the links test, seven on the walk test, six on the table test. Eighteen turned a plant red. One did not: the links test's query clause removed (its K5), which is the first patch above. One further row of the table agent's, a pipe with spaces in a value, was read in silence, which is the sixth patch. The walk agent's K3 as first written did not compile and was made again as intended. Round 2 tried fourteen on the patched tree against the new controls: two on the links test (the query clause removed; the userinfo part back to non-empty), six on the walk test (the first phrase on `\b`, the duplicate-heading branch deleted, the fourth phrase deleted, the third narrowed to its old form, the sentence read over the whole guide, the line break dropped from the third's separator), six on the table test (`TrimSpace` for `placeholderWrap`, the old row pattern, the old loose pattern, the loose refusal dropped, the duplicate check dropped, the section cut only at a level-2 heading): all fourteen caught, each restore byte-identical and green.

### Validation rounds

Two, the counts in `.autopilot/rounds-review`. Round 1 (18:58): the three reviewers, the transcription check, the mutation table and the local checks, on `dad89e1`. Round 2 (19:24): an independent read of the review's patches as they then stood (the two test files, the guide's cut, the README, the owner-queue line) against five claims this record makes, further changes to the checking code against the new controls, and the mutation table's seventeen rows on the patched tree. The validator held all five claims and the seventeen rows, and found four things in the patches: F1, the `(?m)` flag on the first refused phrase was dead syntax (the session had claimed it mattered; it did not): removed; F2, the widened third phrase over-reached, joining "template" at the end of a heading or paragraph to "author" or a list item opening the next, and matching "template authority" and "template authored": bounded to one line break with spaces only, and to the words "author" and "authors", with six honest controls; F3, the fourth phrase refuses "the author of the template repository's README", which the validator called acceptable: left, and the cost is recorded in delegated ruling 9; F4, `looseRow` missed a first cell holding more than a backticked name or a name without backticks, and `placeholderWrap` lacked the no-break space: both fixed, with four parser cases and one plant. Nothing was outright wrong, so no third round was held. **F1, F2 and F4's fixes were tested locally (`gofmt -l`, `go vet` and `go test -race -count=1` on the package) and re-read by no independent agent.**

### The acceptance criteria, as the review leaves them

| AC | State | Evidence |
|---|---|---|
| 1 | met | the transcription check (33 sub-edits exact); task A1's checks re-run; the archive's commit read |
| 2 | waits for the owner | owner-queue acts 4 and 5, test 1 |
| 3 | met as text; the walk unseen | the links and walk tests; rows 1 to 8, 13 and 19 held by the review's agents |
| 4 | met | delegated ruling 9; rows 9 to 12; the eight new plants |
| 5 | waits for the owner | owner-queue acts 4, 6 and 7, test 2 |
| 6 | waits for the owner | owner-queue act 9, test 3 |
| 7 | waits for the owner | owner-queue act 10, test 5 |
| 8 | met | row 17 run by the review; `LICENSE` byte-identical to Ruling 5's text |
| 9 | met | all 19 rows held; the review's ten patches close what its agents found in the tests |
| 10 | met locally; CI's `deploy` job on the head commit is the standing proof | the deploy check's verdict line |

### Change Log

- 24 December 2026: created against 80c4328; CHANGESET-private-template-2026-12-24 carried, APPROVED and unapplied; seven rulings listed for the owner's read; status drafted.
- 24 December 2026: the owner's read on pull request 7; Rulings 1 to 7 each option A, the reading on updates confirmed, decisions 1 to 9 endorsed; status ready-for-dev.
- 24 December 2026: the create step shipped by an unattended session under the owner's standing instructions of that day. Four rulings taken under delegation; validation rounds three and four, with their corrections; the residue changeset written, PROPOSED and unapplied; the owner-queue file started. Status unchanged.
- 24 December 2026: an unattended session brought this file up to date during development, with four independent checkers started as development began (the changeset, the built tree, the prior records, Railway's and GitHub's pages as fetched that day); their corrections were written in after Group D was committed. No cite or statement was found wrong. Seventeen corrections were made where the tree or the pages had moved or the wording was loose:
  - "How this file cites" gains a line: every line number is the baseline's, with the fourteen epics lines that Edit 4 moved, and the PRD, the guide and the README named as moved too;
  - the owner-queue file's path, in "Rulings taken under delegation" (delegated ruling 7);
  - fact 6: a refused `PG` name is the third rule's to report, with `PORT`;
  - fact 8: Railway's sentence on private repositories is written of deploying a template, and no page speaks of connecting a private repository to an ordinary service; and its "Plans" line gains outbound SMTP, which Railway allows only on its Pro plan and above (delegated ruling 5);
  - fact 9: GitHub's page is quoted more closely on who can use a template, and that no built-in route carries a later template commit to a copy is marked as an inference no page states;
  - fact 12: the quotation is "will remain in a "Pending" state";
  - fact 16: the test at `workflow_test.go:536-545` holds no secret and no variable; that the workflow needs no repository of another name is as read, and no test holds it;
  - decision 4, section 1: the plan that allows two volumes must be the Pro plan if mail is to leave;
  - decision 6: of the header comment, the second half of one sentence goes (`:12-13`), and its first half stays, reworded;
  - "Earlier instructions this story does not follow": the template "is to be unpublished (AC 2; task E1)", where it said it was;
  - Working rules: the sentence on skip directives names the pull request's title as well as its body, and says that earlier files quote one and this story writes none;
  - task A3: each `-c` is placed before the word `commit`;
  - task B2: the cites are 1-8:465 and 1-8:660; the gate's summary line opens `boundary:`, ends with the self-test's verdict and goes to stderr, and a hit line goes to stdout;
  - task C2: the cites are 2-9:188 and 2-9:541;
  - task G1: each note is a bold-labelled sentence on the item's own line and nothing is struck; of dw:354 and dw:382 the eject limb closes with the first pull request and the deploy limb is shown only by Groups E and F;
  - task G2: `last_updated` moves, on lines 2 and 52;
  - the mutation table: row 3's sentence also turns the walk test red, and the row is read from the links test.
- 24 December 2026: three rulings taken under delegation at development and recorded above: 5, the guide asks for Railway's Pro plan because of mail; 6, the guide's Postgres step and the order of decision 4; 7, the owner-queue file's name and the status word. Delegated ruling 6 was reworded after development's validation round 1, to say that a new database that starts on 18 is likely to be past the pin already, and after round 2, with what the guide then gained and one more cost. Rulings 5 and 7 were reworded after round 2's audit of the record: what fact 8 asks, where the two open questions are listed, and the runner's words on the status. A fourth was taken after round 2's read of the tests, and its cost was completed after round 3's and again after round 4's: 8, the links test reads Railway's host only where a host name can begin.
- 24 December 2026: Groups A to D developed from 6ad9877 by the same session, in one commit a group and further commits for what validation found. Tasks P2 to P6, A1 to A5, B1 to B3, C1 to C4 and D1 to D3 ticked. Tasks D4, E1 to E5, F1 to F6 and G1 to G3 left unticked, each with a line under it saying where it waits. All nineteen mutation rows held. Four rounds of validation by independent agents, the most the standing instructions allow (note 9): the fourth found nothing in the guide, 5 things in the tests and 11 in this record, none a blocker and none wrong about the tree; they were corrected, and no independent agent has read those last corrections. Dev Agent Record and File List filled for Groups A to D. Status: review, the word the runner's instructions name (delegated ruling 7); AC 2, AC 5, AC 6 and AC 7 wait for the owner's acts in the owner-queue file.
- 24 December 2026: the default branch moved to 7faeac7 while the step ran (Story 3.1's create step) and was merged into this branch before the push, in 52522cc; not rebased. The checks of note 7 were run again on the merge.
- 24 December 2026: code review by an unattended session on Fable 5.1, under the owner's standing instructions of that day, of pull request 8 (`dad89e1`) against `7faeac7`. Three reviewers, a transcription check and the mutation table run by agents that did not write the tests. Twenty-two findings stood: 10 patched, each with a plant or control, 2 deferred, 10 dismissed; one ruling taken under delegation (9: AC 4's two sentences cut from the guide, the walk test's phrase widened). All 19 mutation rows held on `dad89e1`, and rows 1 to 16 and 19 again on the patched tree; thirty-four changes to the checking code tried over two rounds, two surviving in round 1 and both patched. Two validation rounds; the second's three fixes (F1, F2, F4) tested locally and re-read by no independent agent. Task D4 ticked (pull request 8 merged as `dad89e1`, every job green). The branch took `main`'s one later commit (`acd7172`) by fast-forward before the push. Status: done, the word the runner's instruction for this step names; AC 2, AC 5, AC 6 and AC 7 still wait for the owner's acts in the owner-queue file.
