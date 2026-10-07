---
baseline_commit: e84a839
---

# Story 1.7: Move the planning record that names another business to the archive

Status: done

<!-- Created 30 September 2026 by bmad-create-story against e7b37fa, and brought forward the same day to e84a839 (#115, Story 1.6's code review; #98, one line in the brief's memlog). Every cite below is against e84a839.

Four parallel read-only extractions came first:
- a census of every tracked file for the archived business's names, its people and the owner;
- a map of everything that reads, binds or cites a path under `docs/` or `_bmad-output/`;
- the prior stories' records;
- the governing text.

The claims that decide the rulings were verified by hand:
- the bindings' lines 12 and 16;
- the business model's line 39;
- the PRD's G-4 row;
- the legal-tag count, which version of the legal policy the tags cite, and that no test asserts a tag;
- the old-document section citations in code;
- the requirements file's criteria references;
- that a `git config --local` value is read by every worktree of the clone with `extensions.worktreeConfig` on;
- that `git grep -P -f <file>` reads a pattern file;
- the archive's state.

Validation round one used three fresh-context agents: a citation check, a skeptic of the rulings and decisions, and a literal trial of Groups A to F and every mutation row in scratch clones of the tree and the archive. It found 4 blockers:
- the story file spelled out a hosted database address with a password, so denyscan went red on the story itself (the unpushed commit was rewritten);
- `deferred-work.md` was on both the move list and the stay list;
- the index sent the legal tags to the wrong version of the legal policy;
- Ruling 3 misquoted epics:553.
It also found about 18 majors. Among them: Ruling 1 hid its departure from AC 1; the changeset claimed no rule changes while widening the governing record; the requirements file's criteria references were missed; four mutation rows could not read true.

Validation round two used two fresh agents on the rewrite: a literal trial of every task and all fourteen mutation rows, with a scratch database and the Android contract tests, and a skeptic and citation check. It found 1 blocker: F8's command read every column of the index, so it could not pass on a correct index. It also found 7 majors:
- the index sent the old PRD, constitution and legal-policy section citations in code to the wrong documents;
- Ruling 3 misread the epics (Epic 10 keeps most of the tagged client code);
- Ruling 3's counsel route had no vehicle;
- Edit 5's text was false once this story's changeset stays;
- the measurement plan's frontmatter was overstated as an owner decision about the tree;
- Ruling 1's grounds were uneven, and option C's costs were misstated.
Round two found about 20 minors besides.

A narrow round three re-ran round two's mechanisms in scratch clones: the new stay list, F8, the second archive commit, Edit 5 on the PRD, and the six checks. All of it ran as written. It found 4 majors in round two's text:
- the legal-policy section citations were sent to version 3.3 rather than version 2.15;
- Ruling 1 read the spine's line 20 as saying the spine stays, when it says the spine's sources move;
- the counsel route left out G-8, through which D-10 and D-14 went;
- Edit 5's question left out section citations.
It also found 9 minors, among them that Edit 2 could stop a workflow that needs nothing archived, and that mutation row 13 touched the owner's shared setting.

This revision carries every fix from all three rounds. The owner's read on 30 September 2026 took all three rulings and endorsed the eleven decisions, every one as recommended. Status is `ready-for-dev`. -->

**This file names no other business and not the owner, and it stays in the tree after this story.** D-15 rules: "From then on, scaffold planning documents and stories name no other business" (prd:1027), and AC 2 holds every scaffold document that stays to it. So the business's names, its people's names, the owner's name and handle, and the archive's address never appear below. They are "the forms", which task A1 writes into a file in the archive, never into the tree. The earlier stories spelled them out, and they move to the archive in this story.

## What the tree holds that the acceptance text assumes

**Twenty-three facts decide this story's shape.** Every cite is against e84a839. "The bindings" means the fourteen files `_bmad/custom/bmad-*.toml`. "1-4" means Story 1.4's file, and so on.

1. **Where the names are.** 1,232 tracked files; 76 carry a form.

   | Area | Tracked | With a form |
   |---|---|---|
   | root (`README.md`, `.gitignore`) | 2 | 0 |
   | `_bmad-output/` | 44 | 32 |
   | `docs/decisions/` | 49 | 38 |
   | `docs/` root | 3 | 2 |
   | `server/`, `ios/`, `android/` | 173 | 3 |
   | `.claude/` | 917 | 1, a false hit (a management theorist's first name, `.claude/skills/bmad-agent-analyst/customize.toml:43`) |
   | `_bmad/`, `.github/`, `ci/`, `tts/` | 44 | 0 |

   - The repository root holds only `README.md` and `.gitignore`, and neither names anything. The two files at the root of `docs/` that name the business are owed to this story (1-4:712; deferred-work.md:77).
   - The three code files:
     - two client tests hold the business's names as needles, string fixtures and comments (`SessionSurfaceContractTest.kt`, `SessionSurfaceContractTests.swift`), owed to Story 1.8 (deferred-work.md:78);
     - the third is fact 14.
   - → Ruling 1.

2. **Some of the documents AC 1 lists as moving name nothing.**
   - AC 1 lists "the PRD, the brief, the architecture spine and its reviews, the SPEC and every changeset and rulings file that name it" (epics:531).
   - Documents that name the business or the owner:
     - the PRD has 34 lines with a form, including the owner at `:7`;
     - `brief.md` has 14, including the owner at `:6`;
     - the brief's `.memlog.md` has 24.
   - `ARCHITECTURE-SPINE.md` and `SPEC.md` name nothing. Nor do 17 other files in the three locations: the PRD's `addendum.md`, the SPEC's `.memlog.md`, four of the spine's eight reviews, and eleven files in `docs/decisions/` (seven of them files of five scaffold changesets dated 27 to 29 September).
   - → Ruling 1.

3. **The approved spine was written to stay in the tree; the approved acceptance text moves it.**
   - The spine, approved on 27 September (spine:8-9), says of its sources: "(cited paths become the archive's once FR-1 lands, per D-15)" (spine:20).
   - Its memlog records the constraint it was written to: "the architecture names no other business and cites the PRD by its archived location" (spine `.memlog.md:10`), which is D-15's consequence for how the architecture is written (prd:1029). D-15's ruling sentence itself names `_bmad-output/` as a folder that moves (prd:1027).
   - On the other side:
     - AC 1, approved the same day (epics:531);
     - the readiness report: "From Story 1.7 on, the PRD, brief, spine and SPEC live in the private archive" (IRR:347);
     - the changeset the owner approved at Story 1.4's read reasons "from Story 1.7 on the scaffold's own governing record also lives in the archive (IRR:347)" (CHANGESET-persistent-facts-2026-09-29.md:80);
     - every earlier story file, each of which says it moves "with the rest of `_bmad-output/`" (fact 13).
   - The spine's companions line names its memlog and reviews "(this folder)", and a clean changeset it depends on (spine:21-24). No owner text keeps the SPEC in the tree.
   - → Ruling 1.

4. **Every later story cites the spine by identifier.** epics.md cites AD identifiers 242 times, FR 622 times and CAP 15 times, and says "FR, NFR, D and SM identifiers are the PRD's. AD identifiers are the spine's. CAP identifiers are the SPEC's" (epics:25). The readiness report anticipated that later stories would need the archive for all of them (IRR:347-348), and AC 4 exists to meet that. → Ruling 1.

5. **The recognition measurement plan names the owner and binds Story 5.12.**
   - Its frontmatter names the owner at `:6` and a harness repository address carrying the handle at `:8` (`asr-measurement-plan-2026-09-26.md`).
   - `:8` reads "(owner's decision, 26 September 2026); only this plan and the final report live in this repository". The owner's decision it cites is about the harness: the PRD memlog records that "the harness lives in a separate private repository" because it saves testers' audio (PRD `.memlog.md:31-32`). D-15 is recorded earlier in the same memlog (`:25`).
   - epics:1215 and prd:859 cite the plan at its tree path.
   - → Ruling 1.

6. **The documents AC 2 keeps.** "this epics file, the UX contract, `AGENTS.md`, the templates" (epics:532).
   - `epics.md`, `DESIGN.md` and `EXPERIENCE.md` name nothing.
   - `AGENTS.md` and `templates/` do not exist. Story 11.3 creates `AGENTS.md` (epics:1929) and Story 11.5 the templates (epics:1962). AC 2's limb for them is a standing rule for those stories (Owed).
   - `sprint-status.yaml` names nothing, and the sprint workflows read it.

7. **The build reads one planning path, and it stays.**
   - Android reads the UX contract: `android/app/build.gradle.kts:139` and `:146` (Gradle inputs), `TokenParityTest.kt:40`, `ContractLabelsTest.kt:46`.
   - `ContractLabelsTest.kt:24-30` pins lines 26, 57, 61, 73 and 77 of `EXPERIENCE.md`.
   - Nothing in `server/`, `ios/`, `tts/`, `ci/` or `.github/` reads a file under `docs/` or `_bmad-output/`. `LINEAGE.md`, read by `schema_test.go:302`, stays.
   - denyscan's dependency scan skips `docs/`, `_bmad/`, `_bmad-output/`, `_to_delete/` and `.claude/` at the root (`server/cmd/denyscan/main.go:202-203`). Its secret scan reads every tracked file.
   - → decision 5; Trap 3.

8. **The bindings name moving documents, and are governing.**
   - `:12` of each binding: "Until the scaffold's own constitution and architecture exist, the governing record is: the brief at _bmad-output/planning-artifacts/briefs/brief-mentor-scaffold-2026-09-24/ (brief.md, addendum.md, .memlog.md), the 61 requirements in docs/companion-chatbot-requirements.yaml as the legal floor, docs/AI-MENTOR-BUSINESS-MODEL-V2.md, and docs/decisions/RULINGS-rebaseline-scope-2026-09-24.md as amended by the owner's answers of 24 to 26 September in that memlog."
   - The brief and the rulings file move. The requirements file names nothing and stays. The business model is fact 9.
   - FR-91: "That includes the forbidden-dependency list, the rulings files, and the … documents' bindings" (prd:736).
   - The last changeset to these lines: "`:12`, the governing record's list, is unchanged. Story 1.7 moves those files and owes the matching edit" (CHANGESET-persistent-facts-2026-09-29.md:82).
   - `:16` of each binding is the governance rule: "Nothing in a governing document changes without the owner's approval, recorded. Prepare a changeset; do not edit." It becomes `:17` after Edit 2 inserts a line, so this story cites it by its text.
   - → Ruling 2.

9. **The business model names the business once, at `:39`.**
   - The sentence ends "the Keel scaffold does not inherit that". Its second clause is a rule. ("Keel" is the supplier's working name, not a form.)
   - The document is bound by `:12`.
   - "Those words are Story 1.7's and 1.8's to handle" (CHANGESET-persistent-facts-2026-09-29.md:83).
   - → Ruling 2, Edit 3.

10. **The legal requirements prose names the business three times** (`docs/COMPANION-CHATBOT-LEGAL-REQUIREMENTS-2026-09-23.md:3`, `:7`, `:199`). It is not bound, nothing reads it, and the requirements file is the floor. → Ruling 1.

11. **The route to the archive cannot be tracked.**
    - The archive's address carries the owner's handle: "no tracked file outside the planning record may name it" (1-4:751).
    - 1-4:708-709 says 1.7 may put the route in "the index it leaves, if the repository's full path (its owning account and its name) carries neither the owner's handle nor the business's name". Otherwise, per 1-4:710, it goes in "an untracked local configuration the dev loop reads".
    - BMAD's per-person layer, `_bmad/custom/<skill>.user.toml`, belongs to one checkout (`resolve_customization.py:58-61`). This project runs every story in a new worktree, which does not have it.
    - A clone's `git config --local` is shared by all its worktrees. This repository sets `extensions.worktreeConfig`, and `--local` still writes the shared file. Scratch tests on 30 September read one value from the main checkout, an existing worktree and new ones.
    - A fresh clone or a cloud session has neither the setting nor the archive.
    - → decision 2; Ruling 2, Edit 2; step (c)2.

12. **The archive is ready for a second move.**
    - It is at `2fd1cbc`, with 407 files and `MANIFEST-story-1-4.tsv`. Its README has two sections, "What it holds" and "The path rule".
    - Story 1.4's layout: "The interim folder's contents land at the archive's root, and everything else lands at its template path" (1-4:816).
    - It has no `docs/` folder. Under `_bmad-output/` it holds only four `planning-artifacts/safety-resources/` files, so nothing this story moves collides.
    - 1.4's manifest first recorded a branch tip as its source commit. The review proved the paths byte-identical at a commit on `main` (1-4:865).
    - → decision 1.

13. **Every earlier story file says this story moves it** (1-1:11, 1-1b:11, 1-2:11, 1-3:11, 1-4:28, 1-5:55, 1-6:72).
    - Story 1.6's code review has run (#115), and `sprint-status.yaml:67` shows it `done`.
    - `bmad-create-story` reads the previous story's file. For Story 1.8 that is this file, which stays.
    - → decision 6.

14. **A test brought the owner's name back outside the planning record.**
    - `server/cmd/denyscan/denyscan_test.go:950` holds a local database URL whose role is the owner's first name.
    - Story 1.5 added it (0c587af) after Story 1.4's owner-name scan passed.
    - It is one of eight lines in `TestDatabaseURLsThatAreNotSecrets` that must not match the database rule. The role name carries no meaning.
    - → decision 9.

15. **`deferred-work.md` names the business and the owner, and three workflows write to it.**
    - `bmad-code-review` (step 4), `bmad-dev-auto` and `bmad-quick-dev` read and append it.
    - Items owed to this story are at `:34` (Story 1.2's tag item), `:55` (Story 1.3's lineage item) and `:77` (Story 1.4's list). Story 1.8's are at `:78`, and many more items are owed to other stories.
    - Some items are the owner's own (for example `:41`, `:64`, `:76`). Others belong to stories that are done (for example `:16`).
    - → decision 7.

16. **Staying files cite moving files by path, and nothing reads those citations.**
    - epics.md: its frontmatter `inputDocuments` (`:4-13`), `:40` and `:440` (the scope report), `:1215` (the measurement plan);
    - `DESIGN.md:10` (`depends-on:` the default-theme changeset); `EXPERIENCE.md:8` and `:223` (the PRD);
    - the spine's `sources:` and companions (spine:13-24);
    - `ci/forbidden-dependencies.tsv`: 23 rows and one section comment cite "ruling 2.2" (§2.2 of RULINGS-rebaseline-scope-2026-09-24.md, `:54`), and `:347` and `:373` cite a spine review and the brief;
    - `LINEAGE.md`, `README.md:14`, `sprint-status.yaml:48` and `:63`;
    - `server/config/config.go:120` (CHANGESET-model-identifier-2026-09-28).
    - Each resolves to the same path in the archive. Fact 17 is the exception: citations by section, not by path.
    - → decision 5.

17. **Code written before 26 September cites the archived business's own documents by section.** The same words now name different scaffold documents.
    - 18 lines cite a PRD section. The older ones cite the archived business's PRD. For example, `[PRD FR-35]` at `MicrophoneAccess.kt:25` is that PRD's "in-app permission before vendor processing". The scaffold's FR-35 is a different requirement (prd:418).
    - Three of the 18 are `LINEAGE.md`'s "PRD §4.1", which cite this template's PRD.
    - 103 lines cite "Constitution §": the archived business's constitution, at the archive's root.
    - 14 lines cite the policy's short name with "§" or "v2.x": version 2.x of its legal policy. Their sections match version 2.15 in `legacy/archive/`, not version 3.3 at the root. For example, the short name's "§3" at `server/core/filter.go:14` is version 2.15's §3, the model runtime constraints; version 3.3's §3 is its forbidden functions.
    - These do not resolve by the path rule.
    - → Ruling 3; decision 4.

18. **731 lines hold legal-rule tags, and the tags cite the older version of the legal policy.**
    - `git grep -c -P '\[LEG[A]L\b'` outside `_bmad-output/` and `docs/` gives 102 files and 731 lines: android 257, ios 281, server 187, tts 6. Counting tags that name one rule alone, the commonest are S-05 (125), R-17 (61), R-13 (57), R-12 (55), S-08 (45) and D-01 (42).
    - The concordance: "Every legal tag in `server/`, `ios/`, `android/` … is v2.15's until this concordance is applied" (`docs/decisions/RULE-ID-CONCORDANCE-v2.15-to-v3.3-2026-09-21.md:3`). The concordance moves with `docs/decisions/`.
    - Version 3.3 is at the archive's root, and one rule number names a different rule there (`:725`) from the one it names in version 2.15, the archived policy's file under `legacy/archive/`, where it is the rule that capture closes at positions 2 and 3 (`:405`). The code's own comment on that rule matched 2.15 (`server/cmd/seamcheck/main.go:515`). (The policy's file name, and the rule's number, were taken out of this line at Story 2.10's review.)
    - Tags also sit in assertion messages (`CaptureEngineTest.kt:240`, `PermissionSheetTests.swift:163`) and in program output: seamcheck's assertion names (`main.go:568`) and the text a helper command writes (`render-practice-scripts/main.go:154`, `:160`). No test asserts that a tag exists.
    - 1-2:592: "about 560 legal-tag and legal-policy rule citations across the surviving code … They dangle once the legal policy is archived, and no story owns re-citing them. Raise it at 1.7's read."
    - → Ruling 3.

19. **The legal floor itself cites the archived business's criteria.**
    - 54 of the 61 rows in `docs/companion-chatbot-requirements.yaml` carry a `criteria_ref`, for example `EN-01 to EN-05, EN-07` at `:611`.
    - The prose that moves calls these the matching criteria of the archived business (`COMPANION-CHATBOT-LEGAL-REQUIREMENTS-2026-09-23.md:7`, `:199`).
    - The criteria document is at the archive's root, under a name that carries the business's name.
    - → Ruling 3.

20. **Where the governance rule is stated.**
    - the bindings (fact 8);
    - `ci/forbidden-dependencies.tsv:33-34` and `server/cmd/denyscan/main.go:36-37`, for that list only;
    - epics.md's FR-91 line (`:159`);
    - `SPEC.md:81`: "Governing documents (constitution, architecture, PRD) change only by an owner-approved changeset (FR-91)." The SPEC moves under Ruling 1 option A.
    - `README.md:5` says the governing record is under `_bmad-output/planning-artifacts/` "until Story 1.7 moves the record that names another business", which is false after this story.
    - → decisions 4, 8.

21. **CCR-59's legal reading has a counsel gate, and the PRD records how readings go to counsel.**
    - CCR-59: "no reference to any other business appears in product, code, terms or public material" (`docs/companion-chatbot-requirements.yaml:604-605`).
    - G-4 is the counsel question on CCR-59 (prd:1076).
    - D-10's legal readings "go to counsel under G-8, and the build proceeds on them meanwhile" (prd:966), and D-14's reading "joins D-10's CCR-42 reading under G-8" (prd:1023).
    - G-8 blocks serving a real member (prd:1080). G-4 blocks licensing, and the archived business as a customer (prd:1076). Neither blocks Story 2.9's publication.
    - D-15 rejected one counsel route for the planning record: "Exempt `docs/decisions/` and ask counsel" (addendum.md:117).
    - The bindings: "Where a requirement and a product decision appear to conflict, or the record is silent on a legal question, stop and escalate to the owner."
    - Story 2.9 publishes the template (epics:698-716), and Story 1.4's decision 15 set that as the deadline for the history question (deferred-work.md:78).
    - Epic 10 "kept where it fits (capture, playback, the session button, the bottom nav, the transcript sheet, …)" (epics:1775). The client files with the most tags are `SessionView.swift` (64 lines) and `SessionController.kt` (33).
    - → Ruling 3.

22. **Applying an approved changeset to the planning documents was refused once by the session's permission classifier** (Story 1.5, task A2), until the owner allowed it in chat. → Group E; step (c)1.

23. **Three open pull requests predate this story.** #86 and #88 add files under `docs/decisions/` and `_bmad-output/` that name the business; they go to the archive and are never merged into this tree (the owner's standing decision). #35 (August) touches `sprint-status.yaml` and a pre-pivot story file. None touches a path this story moves. → A3; Trap 10.

## Story

As the owner,
I want the planning record that names the archived business moved to the private archive, as D-15 rules,
So that the repository is the template itself, and every scaffold document from here on names no other business.

## Acceptance Criteria

1. **Given** D-15 and FR-1's third consequence, **when** every document in `docs/decisions/`, `_bmad-output/` and the root that names the archived business is moved to the archive, **then** the PRD, the brief, the architecture spine and its reviews, the SPEC and every changeset and rulings file that name it are in the archive, and the tree holds a short index saying where each went and how to cite it.
   - *As the story builds it (Ruling 1, option A as recommended):* the spine stays. Everything else under D-15's two folders moves, the SPEC and clean files included, and so does the legal requirements prose at the root of `docs/`. Edit 4 of the changeset brings this criterion's text into line.
   - "Where each went" is answered per document for what a story cites, and per file by the archive's manifests (decision 4).
2. **And** scaffold documents that stay (this epics file, the UX contract, `AGENTS.md`, the templates) name no other business and not the owner (CCR-59).
   - *Reading:* every file that stays under `_bmad-output/` and `docs/`, and every file this story writes, passes the forms scan with no exclusion (F1, F4). `AGENTS.md` and `templates/` do not exist yet (fact 6).
3. **And** the governance rule stays in the tree: a governing document changes only through an owner-approved changeset, never by an agent's edit (FR-91).
   - *Reading:* the bindings keep the rule's line unchanged, and the index states the rule (decision 4).
4. **And** the archive is readable by the build agents beside the tree, and the story file records how a later story reaches it.
   - *Reading:* "How a later story reaches the archive", below, is the record. It names a per-clone setting, not the address (decision 2).
5. **And** nothing in the build reads from the archive.

## What moves and what stays

This section follows Ruling 1 option A.

"The base" is the `origin/main` commit the development branch is cut from, called `$BASE`. It holds this story's file and changeset, so it has 1,234 tracked files, 76 of them with a form.

**Stays in the tree** (the literal stay list for task A3):

```
_bmad-output/planning-artifacts/epics.md
_bmad-output/planning-artifacts/ux-designs/ux-mentor-scaffold-2026-09-27/DESIGN.md
_bmad-output/planning-artifacts/ux-designs/ux-mentor-scaffold-2026-09-27/EXPERIENCE.md
_bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md
_bmad-output/implementation-artifacts/sprint-status.yaml
_bmad-output/implementation-artifacts/1-7-move-the-planning-record-that-names-another-business-to-the-archive.md
docs/companion-chatbot-requirements.yaml
docs/AI-MENTOR-BUSINESS-MODEL-V2.md
docs/decisions/CHANGESET-planning-record-2026-09-30.md
```

Why each stays:
- the epics and the UX contract: AC 2, and the Android build reads the contract (fact 7);
- the spine: it was written to stay (fact 3);
- `sprint-status.yaml`: the sprint workflows read it;
- this file: it is Story 1.8's previous story;
- this story's changeset: it names nothing;
- the requirements file: it is the legal floor;
- the business model: it is bound, and is clean after Edit 3.

**Archived: 89 files.** That is:
- the 44 files under `_bmad-output/` at e84a839, less the five there that stay (39);
- all 49 files in `docs/decisions/` at e84a839;
- the legal requirements prose (1).

Every census file under the two folders is among them, except the business model, which is edited to stay. Clean or not, the 89 include:
- the PRD's folder: the PRD, its addendum and memlog, five reconcile files and four reviews;
- the brief's folder;
- the spine's memlog and all eight reviews;
- the SPEC and its memlog;
- the readiness report and the measurement plan;
- both `SUPERSEDED.md` files and the party-mode memlog;
- Stories 1.1 to 1.6;
- the old `deferred-work.md`.

**Removed from the tree: 88.** `deferred-work.md` is archived, then replaced in place by a clean successor (decision 7). New in the tree: `docs/PLANNING-RECORD.md`.

**Under the other options:**

| Option | Archived | Removed | Archive total after A7 |
|---|---|---|---|
| B (the SPEC stays too) | 88 | 87 | 498 |
| C (the spine and the SPEC move) | 90 | 89 | 500 |
| D (only files with a form) | 71 | 70 | 481 |

## Earlier instructions this story does not follow

- **AC 1's list** (epics:531), and **"From Story 1.7 on, the PRD, brief, spine and SPEC live in the private archive"** (IRR:347, and the reasoning at CHANGESET-persistent-facts-2026-09-29.md:80). Under Ruling 1 option A the spine stays, and Edit 4 amends the criterion.
- **"`docs/decisions/` stays where it is, because it is the project's history"** (CHANGESET-scaffold-governance-pivot-2026-09-26.md:61). D-15, ruled the same day after it, moves `docs/decisions/` (prd:1027).
- **The index as the route's home** (1-4:708-709). The address carries the handle, so the other branch is taken (1-4:710; decision 2).
- **Scans "outside the planning record"** (1-1's F1 at 1-1:398, 1-1b AC 6, 1-4 AC 5). This story's scans exclude nothing (F1).

## Tasks / Subtasks

**Preconditions.** Stop and report if any fails.
- **P1.** `sprint-status.yaml` shows Story 1.6 as `done` (true at e84a839).
- **P2.** The owner's read is recorded in this file, and CHANGESET-planning-record-2026-09-30 is marked approved with the options taken.
- **P3.** `$ARCH` is the archive clone's **absolute** path (no `~`), and the clone is clean:
  - `git -C "$ARCH" status --porcelain --ignored` prints nothing;
  - `git -C "$ARCH" log -1 --format=%h` prints `2fd1cbc`, or the commit the owner names.
  - Take the path from Story 1.4's Dev Agent Record (1-4:863, still in the tree at `$BASE`), expanded, and set the route with it (E1) before Group A.

**Working rules.**
- Work in a new worktree, `$WT`, on a branch `story/1-7-<slug>` cut from `origin/main`. Record that commit as `$BASE`.
- Keep scratch files under `$SCRATCH`, outside the tree.
- Write paths as `$WT`, `$ARCH`, `$SCRATCH` and `$FORMS`, never as literals: the literal paths on this machine carry the owner's name (Trap 1).
- One commit per group, staged by name. Never `git add -A`. Check `git branch --show-current` in the same command as each commit.
- Scans end with `; echo "exit $?"`. Read the exit code:
  - `git grep` exits 1 when clean, 0 on a hit, and 128 on a failed scan;
  - for any other tool, an exit code other than 0 or 1 is a failure.
- Use `-P`, never `-E`. Exclude with `':(exclude)…'`, never `:!`.
- `git grep` reads tracked files only. Stage a plant before scanning for it, then unstage and restore it. Never commit one (Trap 2).

### Group A — the forms, the lists and the archive (AC 1, 5; decisions 1, 3)

- [x] **A1. Write the forms file into the archive, never into the tree:** `$FORMS` = `$ARCH/SCAN-FORMS-story-1-7.txt`. One Perl-compatible pattern per line, matched case-insensitively. Take the patterns from the records that still hold them at `$BASE`:
  - the business, its method and the owner's full name: 1-3:492's pattern, split at `|`. Write its two-letter method prefix only as a look-around line, `(?<![a-z0-9])…(?![a-z0-9])`. The file has no bare two-letter line, because a bare one matches bytes in six fonts and the Gradle wrapper jar;
  - the working name: 1-1b:369's pattern;
  - the old module path, namespace, domain and bundle identifier: 1-1:399's pattern and 1-1:63-66;
  - the owner's name, from 1-4:836, and the owner's GitHub handle;
  - the archived palette's name (1-4:81);
  - the owner's other company (`docs/decisions/decisions-register-session-3.md:19`);
  - the archive repository's name (1-4:863);
  - joined, spaced, hyphenated and camel forms of each two-word name, as one pattern with `[ ._-]?`.

  The owner's email domain gets no line: the joined business-name form covers it, and it appears nowhere in the tree.

  Also write `$ARCH/SCAN-PLANTS-story-1-7.txt`: one literal example per pattern line, in the same order.
- [x] **A2. Prove each form fires.** For each line of `$FORMS`, run `git grep -l -i -I -P -e "<line>" | wc -l` at `$BASE` and record the count.
  - Every line hits at least one tracked file, except the archive repository's name, which hits 1-4 only.
  - A line that hits nothing is wrong. Fix it before continuing.
- [x] **A3. The census, the lists and the open pull requests.**
  - Run `git grep -l -i -I -P -f "$FORMS" > "$SCRATCH/census.txt"; echo "exit $?"` at `$BASE`. It lists 76 files. Record any difference and why.
  - Write the stay list, exactly as in "What moves and what stays", to `$SCRATCH/stay.txt`.
  - `git ls-files -- _bmad-output docs | grep -v -x -F -f "$SCRATCH/stay.txt" > "$SCRATCH/archive.txt"`: 89 paths.
  - `grep -v -x -F '_bmad-output/implementation-artifacts/deferred-work.md' "$SCRATCH/archive.txt" > "$SCRATCH/remove.txt"`: 88 paths.
  - Every census path under `_bmad-output/` or `docs/` is in `archive.txt`, or is the business model.
  - No archived path is read by the build: `git grep -n -F -f "$SCRATCH/archive.txt" -- server ios android tts ci .github; echo "exit $?"` exits 1.
  - No open pull request touches an archived path. This prints nothing (fact 23):
    ```
    gh pr list --state open --json number,files --jq '.[]|.number as $n|.files[]|"\($n)\t\(.path)"' | awk -F'\t' 'NR==FNR{a[$0];next} ($2 in a){print $1}' "$SCRATCH/archive.txt" -
    ```
- [x] **A4. Copy at template paths**, from `$WT` at `$BASE`, before any edit:
  ```
  set -o pipefail; tr '\n' '\0' < "$SCRATCH/archive.txt" | rsync -a --from0 --files-from=- ./ "$ARCH"/
  ```
  - Check by list, not by timestamp. `while IFS= read -r f; do test -f "$ARCH/$f" || echo "MISSING $f"; done < "$SCRATCH/archive.txt"` prints nothing.
  - `git -C "$ARCH" status --porcelain -uall | wc -l` is 91: the 89 paths and the two A1 files.
- [x] **A5. The manifest**, `$ARCH/MANIFEST-story-1-7.tsv`, in 1-4's format, hashed from `$BASE`:
  ```
  { printf '# source repository: the mentor-scaffold template repository\n# source commit: %s\n# columns: archive path<TAB>source path<TAB>sha256\n' "$(git rev-parse "$BASE")"
    while IFS= read -r p; do printf '%s\t%s\t%s\n' "$p" "$p" "$(git show "$BASE:$p" | shasum -a 256 | cut -d' ' -f1)"; done < "$SCRATCH/archive.txt"
  } > "$ARCH/MANIFEST-story-1-7.tsv"
  ```
  - `$BASE` is on `main` (fact 12).
  - Verify three ways per row with `$SCRATCH/verify.sh`:
    ```
    st=0
    while IFS=$'\t' read -r a s h; do
      case "$a" in \#*) continue;; esac
      x=$(shasum -a 256 < "$ARCH/$a" | cut -d' ' -f1)
      y=$(git show "$BASE:$s" | shasum -a 256 | cut -d' ' -f1)
      [ "$x" = "$h" ] && [ "$y" = "$h" ] || { echo "MISMATCH $a"; st=1; }
    done < "$ARCH/MANIFEST-story-1-7.tsv"
    echo "exit $st"
    ```
  - It prints `exit 0`. Mutation row 8 proves it can fail.
- [x] **A6. The archive's README.** Add a section "Story 1.7" after "What it holds". It says:
  - what it holds: 89 files, and the forms and plants files;
  - that the path rule is unchanged: `docs/decisions/` and `_bmad-output/` are at their template paths;
  - the route: "The template reaches this repository through the clone's git setting `scaffold.archive`. No tracked file in the template names this repository."
  - The archive's address may appear here, because this README is in the archive.
- [x] **A7. One archive commit, then push.** Run `git -C "$ARCH" add -A`, then commit once with the subject "Story 1.7: 89 files moved from the template, with their SHA-256 manifest", then push. Then check:
  - `git -C "$ARCH" ls-files | wc -l` is 499 (407 + 89 + the forms file + the plants file + the manifest; the README is modified, not added);
  - `git -C "$ARCH" status --porcelain --ignored` prints nothing;
  - `verify.sh` against the committed copies prints `exit 0`, with its `x` line replaced by `x=$(git -C "$ARCH" show "HEAD:$a" | shasum -a 256 | cut -d' ' -f1)`.
  - Record this commit's hash as `$ARCH_MOVE`; F7 verifies against it.
  - If review of the template's pull request changes the lists, a further archive commit follows. No archive commit is ever rewritten (decision 11).

### Group B — the index and the README (AC 1, 3, 4; decisions 4, 8)

- [x] **B1. Write `docs/PLANNING-RECORD.md`** with exactly this text. Under a ruling option other than those recommended, change only the rows and sentences that option changes.

  ````markdown
  # The planning record

  This template was planned in documents that also named the business it was cut from. On the owner's ruling D-15, those documents left this tree for the owner's private archive when Story 1.7 landed. Nothing in the build, the tests or CI reads the archive. An operator's fork has no archive and needs none.

  ## Governance

  A governing document changes only through a changeset the owner approves. An agent never edits one (FR-91). The workflow bindings in `_bmad/custom/` name the governing record. Changesets are written to `docs/decisions/`, and name no other business (D-15; CCR-59).

  ## Where each document is

  Every file archived by Story 1.7 keeps its template path inside the archive. So a path citation such as `docs/decisions/RULINGS-rebaseline-scope-2026-09-24.md` resolves to the same path under the archive's root, and `prd:150` means line 150 of the archived PRD. The material Story 1.4 moved from the former interim folder under `docs/` is at the archive's root instead. The archive's manifests, `MANIFEST-story-1-4.tsv` and `MANIFEST-story-1-7.tsv`, list every file with its SHA-256. A file whose name carries the business's name is listed only there.

  | Document | Path in the archive | Cited as |
  |---|---|---|
  | The PRD, its addendum, memlog and reviews | `_bmad-output/planning-artifacts/prds/prd-mentor-scaffold-2026-09-26/` | FR, NFR, D, G and SM identifiers; "PRD Appendix C"; "prd:<line>" |
  | The brief, its addendum and memlog | `_bmad-output/planning-artifacts/briefs/brief-mentor-scaffold-2026-09-24/` | "the brief" |
  | The SPEC and its memlog | `_bmad-output/specs/spec-mentor-scaffold/` | CAP identifiers |
  | The spine's memlog and reviews | `_bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/` | by file name |
  | The rebaseline rulings | `docs/decisions/RULINGS-rebaseline-scope-2026-09-24.md` | "ruling 2.2" in the forbidden-dependency list is its §2.2 |
  | The pivot rulings | `docs/decisions/RULINGS-pivot-2026-09-26.md` | "pivot item N" |
  | The community rulings | `docs/decisions/RULINGS-community-2026-09-27.md` | by file name |
  | The scope report | `docs/decisions/REPORT-rebaseline-scope-2026-09-24.md` | "the scope report §2" |
  | Changesets and other decision records dated before 30 September 2026 | `docs/decisions/` | by file name |
  | The readiness report | `_bmad-output/planning-artifacts/implementation-readiness-report-2026-09-27.md` | "IRR:<line>" |
  | The recognition measurement plan | `_bmad-output/planning-artifacts/research/asr-measurement-plan-2026-09-26.md` | Story 5.12 |
  | Stories 1.1 to 1.6, and deferred work dated before 30 September 2026 | `_bmad-output/implementation-artifacts/` | "1-4:<line>"; "archived deferred-work.md:<line>" |
  | The legal requirements prose | `docs/COMPANION-CHATBOT-LEGAL-REQUIREMENTS-2026-09-23.md` | the requirements file is the floor |
  | The old migration chain | `legacy/story-1-3/server/storage/schema/sql/` | "LINEAGE.md" |
  | Legal tags in the code, the bracketed tag with rule X-nn | the archived policy's version 2.15 file under `legacy/archive/`, mapped to version 3.3 by `docs/decisions/RULE-ID-CONCORDANCE-v2.15-to-v3.3-2026-09-21.md` | rule X-nn of version 2.15 |
  | Section citations in code, "PRD FR-nn", "PRD §n" and "Constitution §n", except those in LINEAGE.md | the PRD of the business this template was cut from, under `planning/prds/`, and its constitution at the archive's root, listed in `MANIFEST-story-1-4.tsv` | not this template's PRD |
  | The policy's short name with "§n" or "v2.x", in code | the archived policy's version 2.15 file under `legacy/archive/` | section n of version 2.15 |
  | "criteria_ref" values in the requirements file | the operating criteria at the archive's root, listed in `MANIFEST-story-1-4.tsv` | criterion identifier |

  These stay in the tree: the architecture spine, the epics, the UX contract, `sprint-status.yaml`, the requirements file, the business model, this index, the story files from Story 1.7 on, the changesets dated 30 September 2026 or later, and the current `deferred-work.md`.

  ## Reaching the archive

  In the supplier's own development clone, `git config --get scaffold.archive` prints the archive's local path, and every worktree of the clone reads it. If it prints nothing, ask the owner for the archive, clone it outside this tree, and run `git config --local scaffold.archive <absolute path>`. Never write the archive's address into a tracked file.
  ````

  In the table, only the middle column wraps text in backticks, so F8 reads exactly the archive paths. The other columns quote with plain quotation marks.
- [x] **B2. Rewrite `README.md:5`:** "The planning documents in this tree are the architecture spine, the epics and the UX contract under `_bmad-output/planning-artifacts/`, and the requirements and business model under `docs/`. The workflow bindings in `_bmad/custom/` name the governing record. The rest of the planning record is in the owner's private archive, and `docs/PLANNING-RECORD.md` says where each document went and how to cite it." Under Ruling 1 option B, add the SPEC; under C, drop the spine.
- [x] **B3.** Stage both files, then run `git grep -n -i -I -P -f "$FORMS" -- docs/PLANNING-RECORD.md README.md; echo "exit $?"`. It exits 1.
- [x] **B4.** Commit.

### Group C — the new deferred-work file and the test fixture (decisions 7, 9)

- [x] **C1. Replace `deferred-work.md`** with a clean file at the same path. Read the old one at `$BASE`, and go through every item.
  - **Carry** each item that is still open for a later story, and each owner-only item still open (for example `:41`, `:64`, `:76`). In the new file:
    - restate the item without any form, using "the archived business" where a subject is needed;
    - cite its source as "archived deferred-work.md:<line>", the line number at `$BASE`, which the index explains;
    - keep its heading's story and date;
    - never name `scaffold.archive` (F6).
  - **Leave out** each item this story closes, and each item whose owning story is done and settled it (for example `:16`). Record every left-out item in the Dev Agent Record, one line each, with its reason.
  - This story closes:
    - `:77`'s route to the archive, its note on the interim folder's contents, the business names in the two `docs/` files, and its UX-contract paths;
    - `:55`'s lineage item: the index's PRD row lets a reader of `LINEAGE.md` follow its citations.
  - These are carried:
    - `:34`'s and `:77`'s legal-tag items, under Ruling 3, with the deadline Ruling 3 sets;
    - everything under `:78` (Story 1.8's).
- [x] **C2. The fixture.** In `server/cmd/denyscan/denyscan_test.go:950`, the local URL has host `localhost`, port 5432, database `scratch` and no password. Replace its role with `dev`.
  - From `server/`, run `go test -count=1 -run '^TestDatabaseURLsThatAreNotSecrets$' ./cmd/denyscan/`.
  - Mutation row 12 proves the case still guards.
  - Never write a hosted URL with a password into a tracked file, the Dev Agent Record or a commit message (Trap 8).
- [x] **C3.** Stage both files, and run the forms scan on them. It exits 1.
- [x] **C4.** Commit.

### Group D — removing the moved files (AC 1, 2)

- [x] **D1.** Remove the files: `tr '\n' '\0' < "$SCRATCH/remove.txt" | xargs -0 git rm -q --`.
- [x] **D2.** Check the staged removal:
  - `git diff --cached --diff-filter=D --name-only | sort` equals `sort "$SCRATCH/remove.txt"`, which is 88 paths;
  - `deferred-work.md` is not deleted.
- [x] **D3.** Commit: "Story 1.7 Group D: move the planning record to the archive (88 files removed, 89 archived)".

### Group E — the route and the changeset (AC 3, 4; Rulings 2, 3; decision 2)

This group comes before Group F, because F checks its result. Its first write to the bindings may be refused (fact 22). If it is, stop and ask the owner once, then continue.

- [x] **E1. The route.** On the owner's word at the read (step (c)2), set it first, before Group A: run `git config --local scaffold.archive "$ARCH"` in the main checkout, with the absolute path. Then check it:
  - run `git worktree add "$SCRATCH/route-check" HEAD` from `$WT`;
  - `git -C "$SCRATCH/route-check" config --get scaffold.archive` prints the absolute path;
  - `test -f "$(git -C "$SCRATCH/route-check" config --get scaffold.archive)/_bmad-output/planning-artifacts/prds/prd-mentor-scaffold-2026-09-26/prd.md"` succeeds;
  - remove the scratch worktree.

  If the setting is not there, stop and ask the owner. Never set it with `--worktree` (Trap 4).
- [x] **E2. Apply the changeset's approved tree edits** with one script, not fourteen hand edits:
  - Edit 1 or 1b replaces the governing-record line of all fourteen bindings;
  - Edit 2 inserts its element directly after that line;
  - Edit 3a or 3b changes the business model's `:39`;
  - Edit 4 replaces epics.md:531.
- [x] **E3. Apply Edit 5, under Ruling 3 option A, to the archived PRD.** In the same archive commit, add one line to the README's "Story 1.7" section: the PRD was amended after the move by CHANGESET-planning-record-2026-09-30 Edit 5, so the manifest's hash for it is the moved bytes. Commit as "Story 1.7: CHANGESET-planning-record-2026-09-30 Edit 5 applied to the archived PRD", and push.
- [x] **E4. Run the changeset's six checks,** and record their output.
  - Check 4's resolved list for `bmad-dev-auto` carries Edit 2. This is the "dev loop" the readiness report names (IRR:394).
  - Mark the changeset per edit. Replace its status line with `**Status:** APPROVED AND APPLIED. Approved <date>, <edits and options>, at Story 1.7's read. Applied <date> by Story 1.7's development: <edits>. <each check's output>.`
  - Keep `**Original status:** PROPOSED. Not applied.` beneath it.
- [x] **E5.** Commit, staged by name.

### Group F — the scans and the proofs (AC 1–5)

Run each on the branch tip with everything committed. F1, F3, F4, and F5's second and third scans also hit at `$BASE`. Run those there once, to see them fire.

- [x] **F1. The whole tree, text files.** Run `git grep -l -i -I -P -f "$FORMS" | sort; echo "exit $?"` with no pathspec. The verdict is the file set, not the exit status. It equals exactly:
  - `.claude/skills/bmad-agent-analyst/customize.toml`
  - `android/app/src/test/kotlin/example/mentor/session/SessionSurfaceContractTest.kt`
  - `ios/MentorTests/SessionSurfaceContractTests.swift`

  Record the line count per file as well: 1, 20 and 3 at `$BASE`.
- [x] **F2. Binary files.** Build `$SCRATCH/forms-long.txt` from `$FORMS` without the look-around line. Run `git grep -l -a -i -P -f "$SCRATCH/forms-long.txt"; echo "exit $?"`, then drop the three F1 files from its output. Nothing remains.
- [x] **F3. Paths.**
  ```
  git ls-files | perl -e 'open(my $f,"<",shift) or exit 2; chomp(my @p = grep /\S/, <$f>); my $n=0; while (my $l = <STDIN>) { for my $p (@p) { if ($l =~ /$p/i) { print $l; $n++; last } } } exit($n ? 0 : 1)' "$FORMS"; echo "exit $?"
  ```
  It exits 1. Do not use `grep -P`: macOS's `/usr/bin/grep` has no `-P`, and exits 2.
- [x] **F4. Everything that stays under `_bmad-output/` and `docs/`, and the README.** Run `git grep -n -i -I -P -f "$FORMS" -- _bmad-output docs README.md; echo "exit $?"`. It exits 1.
- [x] **F5. The route is not in the tree.** Run three `git grep -n -F -e <string>` scans, each with no pathspec. Each exits 1. The strings are:
  - the value `git config --get scaffold.archive` prints;
  - the archive's `owner/name` pair, from `git -C "$ARCH" remote get-url origin`;
  - the archive repository's name alone, taken from that URL rather than from `$ARCH`'s directory name.
- [x] **F6. Nothing in the build reads the archive** (AC 5).
  - `git grep -n -F -e scaffold.archive -e "<the repository name from F5>" -- server ios android tts ci .github; echo "exit $?"` exits 1.
  - `git grep -l -F scaffold.archive` lists exactly 17 files: the fourteen bindings, `docs/PLANNING-RECORD.md`, the changeset and this file.
- [x] **F7. The move is exact.**
  - `git diff --cached --diff-filter=D --name-only "$BASE" | sort` equals `sort "$SCRATCH/remove.txt"`.
  - `git diff --cached --diff-filter=M --name-only "$BASE"` includes `_bmad-output/implementation-artifacts/deferred-work.md`.
  - No path on the stay list is deleted.
  - `verify.sh` against the move commit prints `exit 0`: use A7's `x` line with `HEAD` replaced by `$ARCH_MOVE`. At the archive's `HEAD` it reports the PRD, which Edit 5 amended.
- [x] **F8. The index's paths exist.** Every path in the index's middle column exists in the archive:
  ```
  awk -F'|' '/^\| /{print $3}' docs/PLANNING-RECORD.md | grep -o '`[^`]*`' | tr -d '`' | while IFS= read -r p; do test -e "$ARCH/$p" || echo "MISSING $p"; done
  ```
  It prints nothing, in zsh and in bash.
- [x] **F9. The governance rule is present.**
  - `grep -c -F 'Nothing in a governing document changes without the owner' _bmad/custom/bmad-*.toml` gives 1 for each of the fourteen.
  - `grep -c -F 'An agent never edits one (FR-91)' docs/PLANNING-RECORD.md` gives 1.
- [x] **F10. The build.**
  - From `server/`:
    - `go build ./...` and `go vet ./...`;
    - with a scratch database, `INSTANCE_REQUIRE_DB=1 DATABASE_URL="postgres://$(whoami)@localhost:5432/<scratch>?sslmode=disable" go test -race -count=1 ./...`;
    - `go run ./cmd/seamcheck .`;
    - `go build -o "$SCRATCH/denyscan" ./cmd/denyscan`, then `"$SCRATCH/denyscan" ..` and `"$SCRATCH/denyscan" -history HEAD -exclude "$BASE" ..`. Read each exit status from the binary.
  - From `android/`, with Android Studio's JDK: `./gradlew testDebugUnitTest --rerun-tasks --tests '*TokenParityTest' --tests '*ContractLabelsTest'`.
  - Every one passes. CI runs the rest.
- [x] **F11. The mutation table.** Run every row, and record (a) and (b).

### Group G — the record (AC 1–5)

- [x] **G1. Fill the Dev Agent Record:**
  - the two archive commits and the file count;
  - `$BASE`;
  - each scan's command and exit status;
  - the mutation table's results;
  - C1's left-out items and reasons.
  - Name no form and not the archive's address.
- [x] **G2. `sprint-status.yaml`:** this story's row moves to `review`, with a comment that names nothing. `last_updated` moves forward.
- [x] **G3.** Update the Change Log and the File List.
- [x] **G4.** Commit.
- [x] **G5. The pull request.** It is squash-merged, the only method this repository allows. Its title and body name no form.

### Review Findings

*Code review, 30 September 2026. Three layers (a blind adversarial review, an edge-case hunt, an acceptance audit against this file, the changeset and the archive). The audit found no acceptance criterion violated: Edits 1 to 5 are verbatim, the manifest's 89 hashes match `$BASE` and the move commit, and the deletion set is exactly the manifest less `deferred-work.md`. 3 decisions (resolved at review: one deferred, two to patches), 5 patches, 3 deferred, 26 dismissed.*

- [x] [Review][Defer] An operator's fork cannot tell itself from a supplier clone without the setting [_bmad/custom/bmad-*.toml:13] — Edit 2 (every binding's new fact) says "if it prints nothing, stop and ask the owner", and also that a fork "has no archive and needs none"; an agent in a fork or a fresh clone has no test to tell which it is, and the unattended `bmad-dev-auto` would stop. Edit 1's governing-record line names two documents a fork can never read. Any fix is a changeset to the bindings (FR-91). No fork exists before Story 2.9 publishes the template. — deferred on the owner's decision at review: no fork exists before Story 2.9; due before 2.9 publishes, with Story 11.3's AGENTS.md
- [x] [Review][Patch] Two unbound workflows read documents that moved; on the owner's decision at review, prepare a changeset adding `bmad-correct-course.toml` and `bmad-retrospective.toml` with the same facts as the other fourteen, applied only on approval (FR-91) [docs/decisions/CHANGESET-two-workflow-bindings-2026-09-30.md] (prepared; its checks ran on scratch copies and were made to fail once; approved by the owner and applied on this story's pull request, 30 September 2026, so `scaffold.archive` is now in 19 tracked files, not F6's 17) — `bmad-correct-course` requires the PRD and halts without it (`SKILL.md:107`, `:126`); `bmad-retrospective` full-loads the PRD and reads every `1-N-*.md` story file by glob (`SKILL.md:89`, `:241`), so the Epic 1 retrospective would see Story 1.7 on and no PRD. Neither has a binding, so neither carries Edit 2's route. Adding bindings is a changeset (FR-91). The retrospective's archive read is owed in `deferred-work.md`, which the retrospective does not read.
- [x] [Review][Patch] The owner's optional model-identity check (archived deferred-work.md:41) was left out; on the owner's decision at review, carry it and correct the Completion Notes [_bmad-output/implementation-artifacts/deferred-work.md] — C1 names `:41` as an example of an owner-only item to carry; the Completion Notes drop it as settled because Story 1.2 merged, with no record that the check ran.
- [x] [Review][Patch] The Story 1.8 item drops the analyst skill's false hit, and the Story 5.12 item drops that the plan's harness is a separate private repository ["Owed to later stories"] [_bmad-output/implementation-artifacts/deferred-work.md:83]
- [x] [Review][Patch] The Completion Notes list `:34` and `:77` as not carried though both were carried (merged into the Story 1.7 item), and omit that `:15` was restated (its Story 1.2 limb, done, was dropped, and its `ci.yml` limb collapsed to a closed note) [_bmad-output/implementation-artifacts/1-7-move-the-planning-record-that-names-another-business-to-the-archive.md:919]
- [x] [Review][Patch] The index's row "deferred work dated before 30 September 2026" is wrong: the archived file holds Story 1.6's review items dated 30 September; the row should name the file Story 1.7 replaced [docs/PLANNING-RECORD.md:26]
- [x] [Review][Defer] The spine's memlog is archived, and `bmad-architecture`'s update intent resumes from a sibling `.memlog.md`, so a later spine update could start a fresh one in the tree [.claude/skills/bmad-architecture/SKILL.md:81] — deferred, a cost Ruling 1 option A accepted; owed to the next changeset that amends the spine
- [x] [Review][Defer] `bmad-party-mode` writes its memory under `_bmad-output/party-mode/memories/`, tracked and not ignored, so the next party session re-creates the moved memlog in the tree, unscanned for forms until Story 1.8's gate [.claude/skills/bmad-party-mode/customize.toml:68] — deferred, pre-existing; Story 1.8

## Guards made to fail on purpose — the mutation table

Each row runs twice:
- **(a)** the product is mutated, and the guard must catch it (red);
- **(b)** the guard is neutered, and the same mutation must then pass (green).

A row whose (b) cannot go green proves nothing. Plants go in tracked files, are staged, and are restored after.

"Neuter the forms" means: in a copy of `$FORMS`, replace **every** line that matches the plant with `(?!)`. The forms overlap: the full name contains the first name, and the handle contains it too. So for plants holding the owner's first name, F1's set in (b) also loses the analyst skill's false hit. For every plant, (b) is green when the planted file is absent from F1's set.

| # | Guard | (a) Mutation | Expected red | (b) Neutering |
|---|---|---|---|---|
| 1 | F1 | append the plants file's first line to `epics.md` | `epics.md` joins the set | neuter the forms for that plant |
| 2 | F1 | append each plant in turn to `docs/PLANNING-RECORD.md` | the index joins the set, for every plant | neuter the forms for that plant |
| 3 | F2 | copy a font to `$WT/scratch-font.ttf`, append a long-form plant, stage it | the copy is listed | run F2 with `-I` in place of `-a` |
| 4 | F3 | `git mv` the index to a name holding a plant | exit 0, the path printed | pipe `git ls-files -- server` instead |
| 5 | F4 | a plant in `docs/PLANNING-RECORD.md` | exit 0 | add `':(exclude)docs'` |
| 6 | F5 | write the configured archive path into `README.md` | exit 0 | scan for a different string |
| 7 | F6 | a comment naming `scaffold.archive` in `server/cmd/seamcheck/main.go` | exit 0 | drop `server` from the pathspec |
| 8 | A5 | append one byte to one archive copy, uncommitted | `MISMATCH`, `exit 1` | compare the archive copy with itself |
| 9 | F7 | `git checkout "$BASE" -- <one removed path>` | the path is missing from the deleted list | compare against the stay list instead |
| 10 | F8 | add an index row whose middle column names a path the archive lacks | `MISSING` | skip rows whose path is missing |
| 11 | F9 | delete the line holding the governance rule, found by its text, from one binding | 13, not 14 | count files matching another line of the facts block |
| 12 | C2 | assemble, in the working tree only, a URL with user `dev`, a real-looking password, host `db.example.com` and database `scratch`, and put it in place of the fixture | the test fails | comment out the loop's `t.Errorf` |
| 13 | E1 | in a scratch clone of the tree with its own `--local` setting, never the owner's clone: unset `scaffold.archive`, then run E1's check there | nothing printed, and `test -f` fails | have the check read `$ARCH` instead of the setting |
| 14 | changeset check 4 | remove one closing quote from one binding's Edit 2 element | `STDERR` and `FACT` for that skill | drop both of check 4's tests and read only the exit status |

Rows 1 to 7 and 12 hold a form or a key-shaped string only in the working tree. Never commit one: the history scan and Story 1.8's gate read every commit a pull request brings, and a squash does not remove a branch commit from the pull request's own run.

## Dev Notes

### Governing documents, read at these versions

- **epics.md at e84a839:**
  - Story 1.7 (`:521-535`);
  - Story 1.8 (`:537-553`);
  - Story 2.9 (`:698-716`);
  - Epic 10 (`:1775`);
  - Stories 11.3 and 11.5.
- **The PRD at e84a839:**
  - FR-1 (`:145-153`), FR-81 (`:693-695`) and FR-91 (`:733-737`);
  - D-10 (`:966`), D-14 (`:1023`) and D-15 (`:760`, `:1025-1029`);
  - G-4 (`:1076`);
  - its addendum's rejected options for D-15 (`addendum.md:115-117`).
- **The spine:** `:8-24`, and its memlog `:10`.
- **The SPEC:** `:81-82`.
- **The readiness report:** IRR:347-348 and :394.
- **CCR-59:** `docs/companion-chatbot-requirements.yaml:602-612`.
- **The bindings:** `:11-16`, and CHANGESET-persistent-facts-2026-09-29.md (`:80-83`).

### What this story is, and is not

- It moves documents, writes one index, and repoints the workflows' governing record. It also records how an agent reaches the archive.
- It rewrites no archived document. The one exception is Edit 5's counsel question, applied to the archived PRD by approved changeset.
- It edits no path citation in a staying document. The exceptions are the bindings (Edit 1), epics.md:531 (Edit 4) and `README.md:5` (B2).
- It does not touch git history (decision 10), the client tests' needles (Story 1.8), or the legal tags and section citations beyond what Ruling 3 decides.
- It does not write the scaffold's constitution. No story in the epics does: IRR:258 maps FR-91 to this story only (Owed).

### Traps

1. **The literal paths on this machine name the owner and the old working name.** That covers the home directory, the main checkout and every worktree. Write `$WT`, `$ARCH` and `$SCRATCH`. Never paste a path from `pwd` into a tracked file, a commit message or this file.
2. **A form in a commit stays in the pull request's run.** Plants are staged, scanned and restored, never committed. If one is committed on an unpushed branch, rewrite the branch before pushing, as Story 1.6 did.
3. **`EXPERIENCE.md` must not change.** `ContractLabelsTest` pins five of its lines, and an edit that changes the line count above line 77 breaks it. Its frontmatter's PRD citation stays (decision 5).
4. **`git config --worktree` writes a file that only one worktree reads.** A worktree added later from that same worktree inherits a copy; no other worktree sees it. Step (c)2 writes with `--local`, which every worktree reads.
5. **`git grep -I` skips binary files; `-a` reads them.** F2 drops the look-around line, which could match font bytes.
6. **A scan that prints nothing may have failed.** Read the exit status. A pattern file with a malformed line fails the whole scan.
7. **The archive copy comes from `$BASE`, never from the working tree after an edit.** A4 runs before any edit, and A5 hashes from `git show "$BASE:<path>"`.
8. **denyscan's secret scan reads the new files and this story's record.** A hosted database URL with a password matches its database rule, whatever the password. Write no such URL anywhere tracked or committed, and run the built binary on the branch before pushing (F10).
9. **Do not move the UX contract,** even though it sits under `_bmad-output/`. Gradle declares it as an input, and a missing input fails the Android build (fact 7).
10. **Never merge #86 or #88, and never copy files from them into the tree** (fact 23).
11. **CHANGESET-persistent-facts-2026-09-29.md is gone from the tree after Group D.** Read it with `git show "$BASE":docs/decisions/CHANGESET-persistent-facts-2026-09-29.md`, or from the archive. E4 gives the status form it shows.

### Testing standards

- Scans use `git grep` with `-P`, and record the exit status. Each is proved able to fire (A2 and the mutation table).
- Go runs with `-count=1`, and Gradle with `--rerun-tasks`. A cached green is not a run.
- Every row of the mutation table runs both (a) and (b).

### Previous story intelligence

- **Story 1.4:**
  - It moved 405 files in one archive commit, with a three-way SHA-256 manifest.
  - Its source commit had to be moved to one on `main` at review (fact 12).
  - Its scans excluded `_bmad-output/` and `docs/decisions/`. This story's scans exclude nothing.
  - Its decision 15 made no history rewrite, and put the question to Story 1.8's read before Story 2.9 publishes.
- **Story 1.5** added the fixture in fact 14 after Story 1.4's scan had passed. A clean scan is true only of the commit it ran on.
- **Story 1.6** found its own story file tripping the secret scan it built. This story's first draft did the same (task C2), and the unpushed commit was rewritten.
- **Story 1.5, task A2:** the classifier refused an approved changeset's write until the owner allowed it (fact 22).

### Git intelligence

- The last five commits are #98 (the brief's memlog) and Story 1.6's create-story, development, record and code-review pull requests.
- Create-story pull requests are titled "Story 1.x ready-for-dev: …". Each carries the story file, `sprint-status.yaml` and any changeset.
- Development pull requests are titled "Story 1.x: …", with one commit per group.
- Squash-merge is the only method. Branches are named `story/1-7-<slug>`.

### Project Structure Notes

- **New:**
  - `docs/PLANNING-RECORD.md`;
  - `docs/decisions/CHANGESET-planning-record-2026-09-30.md`, from this story's creation;
  - a new `_bmad-output/implementation-artifacts/deferred-work.md`.
- **Modified:**
  - the fourteen bindings;
  - `docs/AI-MENTOR-BUSINESS-MODEL-V2.md`;
  - epics.md:531;
  - `README.md`;
  - `server/cmd/denyscan/denyscan_test.go`;
  - `sprint-status.yaml`;
  - this file.
- **Removed:** the 88 files of `remove.txt`.
- **After this story:** `docs/decisions/` holds only changesets dated 30 September 2026 or later, and each names no other business.

### References

- **D-15:** prd:1025-1029.
- **FR-1's third consequence:** prd:150.
- **FR-91:** prd:735-737.
- **CCR-59:** `docs/companion-chatbot-requirements.yaml:602-612`.
- **G-4:** prd:1076.
- **The route owed:** 1-4:705-712, :751 and :863.
- **The legal tags owed:** 1-2:592; deferred-work.md:34.
- **`LINEAGE.md` owed:** 1-3:640.
- **"ruling 2.2" owed:** 1-5:764-767.

## How a later story reaches the archive

This section is AC 4's record. It names the mechanism, not the address.

1. In any checkout or worktree of the supplier's development clone, run `git config --get scaffold.archive`. It prints the archive's local path.
2. A path citation under `docs/` or `_bmad-output/` that is not in the tree resolves to the same path under that directory. For example, the PRD is at `<archive>/_bmad-output/planning-artifacts/prds/prd-mentor-scaffold-2026-09-26/prd.md`. The material Story 1.4 moved from the former interim folder under `docs/` is at the archive's root.
3. `docs/PLANNING-RECORD.md` lists the documents a story is likely to cite, including section citations in older code that point at the earlier business's documents. The manifests at the archive's root list every file.
4. If the setting prints nothing, stop and ask the owner. This happens on a fresh clone, in a cloud session, and in an operator's fork, which has no archive and needs none. Never guess a path, and never write the archive's address into a tracked file.
5. Nothing in the build, the tests or CI may read the archive. A story that needs an archived fact at build time copies the fact into the tree, cleanly, through the owner.

## Owed to later stories

- **Story 1.8:**
  - The seed list's source is `$ARCH/SCAN-FORMS-story-1-7.txt` and the plants file beside it, plus the phrases Story 1.2 owed (1-2:593-596).
  - The client tests' needles, fixtures and comments (fact 1), and the analyst skill's false hit.
  - The history question (1-4 decision 15), which now covers 89 more files, and the repository's own name on its host, which is the old working name.
  - Whether a legal tag's rule-number pattern is a seed. FR-81 seeds "phrases and identifiers" (prd:694), and epics:553 keeps only bare common words out. Under Ruling 3 option A the tree still holds the tags when Story 1.8 lands, so seeding them would turn the gate red.
- **Stories 11.3 and 11.5:** `AGENTS.md` and every template name no other business and not the owner (AC 2).
- **Story 5.12:** it reads the measurement plan from the archive. The plan's harness is a separate private repository.
- **The Epic 1 retrospective:** it reads Stories 1.1 to 1.6 from the archive.
- **Whichever change writes the scaffold's constitution:** the bindings' governing-record line changes again, by changeset (FR-91).
- **Under Ruling 3 option A:**
  - each story that rewrites a file drops or re-cites that file's legal tags and section citations;
  - the new `deferred-work.md` carries the item, due before Story 2.9 publishes the template, or the owner re-rules;
  - G-4 carries the counsel question (Edit 5).

## Owner rulings taken at the read — 30 September 2026

- **Ruling 1: option A.** The spine stays in the tree. The SPEC and everything else under `docs/decisions/` and `_bmad-output/` move, clean files included, with the legal requirements prose: 89 archived and 88 removed. Edit 4 amends AC 1's line to match.
- **Ruling 2: option A.** CHANGESET-planning-record-2026-09-30 is approved as Edits 1, 2, 3a, 4 (option A's text) and 5. This is the owner's approval under FR-91. The development pull request applies it (E2, E3) and marks it APPLIED.
- **Ruling 3: option A.** The legal tags, the section citations and the `criteria_ref` values stay for now. Edit 5 puts the CCR-59 reading on G-4, and the build proceeds meanwhile. The carried item is due before Story 2.9 publishes the template, or the owner re-rules.
- **The eleven decisions are endorsed as recorded.** None was pulled out.
- **Step (c)2: the dev agent sets the route.** On the owner's word, development begins by running `git config --local scaffold.archive "<the archive clone's absolute path>"` in the main checkout (E1). Step (c)1 stands: if the classifier refuses the changeset's write, the dev agent asks once.

Rejected: Ruling 1 options B, C and D; Ruling 2 options B (Edit 1b) and C (Edit 3b); Ruling 3's variant adding G-8, and options B and C.

## For the owner's read — three rulings, eleven decisions, two steps of your own

*Retained as put. Every item was taken above.*

### (a) The rulings, one at a time

**Ruling 1: which documents stay in the tree** (facts 2 to 6, 10).

The spine you approved was written to cite the archive from outside it: "(cited paths become the archive's once FR-1 lands, per D-15)" (spine:20; its memlog :10). That line concerns its sources; it does not say where the spine lives. AC 1, approved the same day, moves the spine (epics:531). So do:
- the readiness report (IRR:347);
- the reasoning in the changeset you approved at Story 1.4's read (CHANGESET-persistent-facts-2026-09-29.md:80);
- D-15's own ruling sentence, which moves `_bmad-output/` as a folder (prd:1027).

D-15's consequence, that the architecture is written without naming the business and cites the archived PRD (prd:1029), says how the spine is written. It does not say where the spine lives. D-15's addendum rejects exempting `docs/decisions/` (addendum.md:117).

The principle behind A: **D-15's folders move whole, except what AC 2 keeps (the epics and the UX contract, which the build reads), the spine, which was written to stay, and what this story and the sprint workflows need in place** (this story's file and changeset, and the sprint tracker).

- **A (recommended): the spine stays; everything else under the two folders moves, the SPEC and clean files included.**
  - **Stays:**
    - the epics and the UX contract (AC 2);
    - the spine (spine:20);
    - `sprint-status.yaml`, this file and its changeset;
    - the requirements file;
    - the business model, after Edit 3.
  - **Archived (89):**
    - the PRD with its companions, and the brief;
    - the SPEC and its memlog;
    - the spine's memlog and reviews;
    - the readiness report and the measurement plan;
    - Stories 1.1 to 1.6 and the old deferred-work file;
    - both `SUPERSEDED.md` files and the party-mode memlog;
    - all of `docs/decisions/` dated before today, the eleven clean files included;
    - the legal requirements prose.
  - **For it:**
    - the spine was written to cite the archive from outside it, so keeping it matches how it was written;
    - every later story cites AD identifiers, and a dev agent reads them without the archive.
  - **Cost:**
    - it departs from AC 1, IRR:347 and persistent-facts:80, and Edit 4 amends AC 1;
    - the spine's companions line (spine:21-24) names a memlog, reviews and a changeset that then sit in the archive at the same paths;
    - the PRD and the SPEC, which bind every story too, need the archive.
- **B: as A, and the SPEC stays too** (88 archived).
  - **For it:** it names nothing, and it calls itself the "canonical contract". Its 15 CAP identifiers and its constraints stay readable.
  - **Cost:** no owner text keeps it, and AC 1 names it as moving.
- **C: AC 1 as written.** The spine and the SPEC move (90 archived), and Edit 4 is not needed.
  - **For it:** it follows every approved text as written. The spine's line 20 stays true, because its cited paths are the archive's either way. The readiness report anticipated the archive dependency, and AC 4 and decision 2 exist to meet it.
  - **Cost:** every AD citation needs the archive, and the spine, written to cite the archive from outside, is archived with it.
- **D: move only files with a form** (71 archived).
  - **Cost:**
    - companions are split from their documents: the PRD's addendum stays and the PRD goes;
    - scaffold and pre-pivot records are mixed in `docs/decisions/`;
    - D-15 names folders, and its addendum rejects exempting `docs/decisions/`.

**Ruling 2: approve the changeset** (facts 8, 9, 11). `docs/decisions/CHANGESET-planning-record-2026-09-30.md` holds:
- **Edit 1:** the edit owed at persistent-facts:82. It repoints the brief and the rebaseline rulings to the archive at the same paths, and names the index. The list is unchanged.
- **Edit 1b (optional, in place of Edit 1):** it widens the governing record to the spine, the PRD and all three rulings files, and drops "and architecture" from the line's condition. **This changes what binds every workflow.**
- **Edit 2:** a new instruction in all fourteen bindings. When an agent needs to read a document cited at a path the tree no longer carries, the document is in the archive at the same path. A citation the agent does not need to follow is no reason to stop. `git config --get scaffold.archive` prints the archive's path in the supplier's own clone. If it prints nothing, the agent stops and asks you. The instruction also says never to write the archive's address into a tracked file, that a fork needs no archive, and that nothing in the build reads the archive.
- **Edit 3a or 3b:** the business model's `:39`.
  - **3a** keeps the rule without its subject: "The Keel scaffold does not inherit any one creator's reasons for going native."
  - **3b** deletes the sentence.
- **Edit 4:** epics.md:531, brought into line with Ruling 1.
- **Edit 5:** the counsel question on G-4, applied to the archived PRD. It applies under Ruling 3 option A.

The options:
- **A (recommended): approve Edits 1, 2, 3a and 4, and Edit 5 as Ruling 3 needs.**
  - Edits 1 and 3a change no rule.
  - Edit 2 adds a standing instruction that restates AC 5 and Story 1.4's decision.
  - Edit 4 changes an acceptance criterion only to match Ruling 1.
- **B: as A, with Edit 1b in place of Edit 1.**
  - **For it:** the workflows then name the architecture you approved on 27 September, the PRD whose identifiers they cite, and every rulings file the spine cites (spine:18). The SPEC already lists "constitution, architecture, PRD" as governing (SPEC.md:81).
  - **Cost:** it widens what binds every workflow. The epics, the UX contract and the SPEC stay unlisted.
- **C: as A, with Edit 3b in place of 3a.**
  - **Cost:** the business model loses the rule that the scaffold does not take on one creator's choice of tier.

**Ruling 3: the archived business's identifiers left in what stays** (facts 17, 18, 19, 21). Story 1.2 asked that this be raised here. There are three kinds:
- **legal tags, the bracketed tag with a rule X-nn,** on 731 lines in 102 code files, citing version 2.15 of the archived business's legal policy. Some sit in test messages and program output;
- **section citations in code:** 15 PRD lines (besides `LINEAGE.md`'s three, which cite this template's PRD), 103 constitution lines and 14 legal-policy lines. They cite the archived business's own documents, and some of the same words now name a different scaffold requirement;
- **`criteria_ref` values in 54 rows** of the requirements file, citing the archived business's operating criteria.

No operator can read any of these targets. Whether a bare rule, section or criterion identifier of another business is "a reference to any other business" under CCR-59 is a legal reading. G-4 is the CCR-59 counsel question.
- **A (recommended): the product course is to leave them as they are, and ask counsel.**
  - The index says where each kind resolves.
  - Edit 5 adds the question to G-4, the CCR-59 gate, which blocks licensing. The build proceeds meanwhile, as it did on D-10's and D-14's readings, which went to counsel through G-8, the gate that blocks serving a real member. You may prefer G-8, or both.
  - Each story that rewrites a file drops or re-cites that file's identifiers.
  - The new deferred-work file carries the item, due before Story 2.9 publishes the template, or you re-rule. That deadline is this story's own; neither gate blocks Story 2.9.
  - Whether a tag pattern is a boundary seed is Story 1.8's read.
  - **For it:** no identifier names a business, and the work is not done twice. Epic 10 replaces the transport and on-device recognition in the clients.
  - **Cost:**
    - Epic 10 keeps capture, playback and the session UI (epics:1775), where the most tags sit. How many tags survive until Story 2.9 is unmeasured, and may be most of them.
    - A fork carries citations to documents it cannot read until then.
    - If counsel reads CCR-59 the other way, whatever remains must go before Story 2.9.
    - You rejected "ask counsel" as the route for the planning record under D-15 (addendum.md:117). That was about whole documents that name the business; this is about bare identifiers.
    - If Story 1.8 seeds the tag pattern, its gate cannot pass until the tags are gone.
- **B: re-cite now.**
  - Map each tag and section citation to the CCR or FR it serves, or remove it where none, through the archived concordance.
  - Drop the `criteria_ref` column by changeset to the requirements file.
  - **Cost:** about 850 lines in some 105 files mapped by hand, 54 `criteria_ref` rows, and a changeset to the legal floor.
- **C: strip now.**
  - Remove every tag and section citation mechanically, keeping the prose, and list what was removed per file in the archive.
  - Drop the `criteria_ref` column by changeset.
  - **Cost:** the link from each guard to the rule it serves is lost until its rewrite, and test messages lose their rule numbers.

### (b) Engineering decisions to endorse as one batch

1. **The archive layout follows Story 1.4's decision 3** (fact 12):
   - template paths;
   - one archive commit for the move;
   - `MANIFEST-story-1-7.tsv` with a three-way SHA-256 check;
   - a source commit on `main`.
2. **The route is the clone's git setting `scaffold.archive`** (fact 11). It is untracked, every worktree of the clone reads it, and an agent without it stops. Step (c)2 sets it. Rejected:
   - BMAD's per-person files: each lives in one checkout, and every story runs in a new worktree;
   - an environment variable in a shell profile: it works on this machine, but it is tied to the machine rather than to the clone, and it is invisible to `git`;
   - naming the address in the index: the address carries your handle;
   - moving the archive to a neutral organisation so that the index could name it: that is your step, and every fork would then point at a private repository.
   - A fresh clone or a cloud session stops and asks, by design.
3. **The forms file and the plants file live in the archive, never in the tree.** Story 1.8's seed list starts from them.
4. **The index is `docs/PLANNING-RECORD.md`, with the text in B1.**
   - It states the governance rule, and points at the bindings for the governing record instead of writing a fourth list (fact 20).
   - It answers "where each went" per document for what stories cite, and per file through the manifests.
   - It routes the section citations of fact 17 away from the scaffold's PRD.
5. **No path citation in a staying document is edited,** except the bindings (Edit 1), epics.md:531 (Edit 4) and `README.md:5` (B2) (fact 16). Each other citation resolves at the same path in the archive, and `EXPERIENCE.md` cannot change without breaking a test.
6. **Stories 1.1 to 1.6 move, and this story's file stays** (fact 13). Each earlier file already says it moves.
7. **`deferred-work.md` is archived and replaced in place by a clean successor** (fact 15).
   - The successor holds only the items still open, each citing the archived copy.
   - Closed and stale items are recorded in the Dev Agent Record.
8. **`README.md:5` is rewritten** (fact 20). The README is not a governing document.
9. **The owner's name leaves the denyscan test fixture** (fact 14). The role becomes `dev`, and the case still guards.
10. **No history rewrite here.** Story 1.4's decision 15 put the question to Story 1.8's read.
11. **The archive is committed and pushed before the template's pull request is reviewed.** A change at review becomes a further archive commit, never a rewrite.

### (c) Steps of your own

1. **When development applies the changeset, allow the write if the session's classifier refuses it** (fact 22). The dev agent asks once, before Group F.
2. **Set the route, once, in your clone.** Run this in the repository's main checkout, with the archive clone's absolute path:

   ```bash
   git config --local scaffold.archive "<absolute path to the archive clone>"
   ```

   Or tell the dev agent at the read to run it. The setting lives in your clone's configuration, which other sessions on this machine share, so it is your call. E1 checks it.

## Dev Agent Record

### Agent Model Used

Claude Opus 5.5 (`claude-opus-5-5`), through bmad-dev-story, 30 September 2026.

### The archive (AC 1, 4, 5)

- **Base:** `$BASE` = `5369b7e` (main: #116, this story's ready-for-dev pull request). 1,234 tracked files, 76 with a form (A3).
- **Route:** on the owner's word at the read (step (c)2), `git config --local scaffold.archive` was set in the main checkout before Group A. E1 read it from a new worktree, and the PRD was reachable through it. The setting's value is not recorded here (F5).
- **Move commit:** `8050121` in the archive, 499 files (407 + 89 + the forms file + the plants file + `MANIFEST-story-1-7.tsv`; the README modified). Pushed. `verify.sh` against the committed copies printed `exit 0`.
- **Edit 5 commit:** `bd9c3fe` in the archive. The archived PRD's G-4 row gained the counsel question, and the README records the amendment. Pushed.
- **Forms file:** 14 lines. A1's list, plus one line for the archived method's territory names, which Story 1.2 owed to the seed list (archived `1-2:594`). A2's per-line file counts at the base: 51, 16, 20, 24, 37, 2, 3, 38, 25, 7, 2, 1, 1 (the archive's name: Story 1.4's file only), 3. Each plant matches its own line.

### Debug Log References

- A3: census `exit 0`, 76 files; `archive.txt` 89; `remove.txt` 88; the only census file under the two folders outside `archive.txt` is the business model; build-read scan `exit 1`; the open-pull-request filter printed nothing.
- A4: no path missing; `git -C "$ARCH" status --porcelain -uall` 91.
- A5: manifest 92 lines (3 header + 89); `verify.sh` `exit 0`; `$BASE` is an ancestor of `origin/main`.
- B3, C3: forms scan `exit 1` on the index, the README, the new `deferred-work.md` and the test file.
- D2: the deleted list equals `remove.txt` (88); `deferred-work.md` is not deleted. The tree holds 1,147 files.
- E2: one script (`e2.py`, in scratch) took every text verbatim from the changeset and asserted each current text before replacing it. The session's permission classifier did not refuse the write (fact 22).
- E4: the changeset's six checks printed `14`; `14`; `1`; no output; `exit 1`; `1`. `bmad-dev-auto`'s resolved facts carry Edit 2.
- F1: the file set is exactly the analyst skill (1 line), `SessionSurfaceContractTest.kt` (20) and `SessionSurfaceContractTests.swift` (3).
- F2: no binary file remains after dropping the F1 files.
- F3, F4: `exit 1`.
- F5: the configured path, the archive's owner/name pair and its name: `exit 1` each.
- F6: `exit 1`; `scaffold.archive` is in exactly 17 files.
- F7: deleted equals `remove.txt`; `deferred-work.md` modified; no stay-list path deleted; `verify.sh` against the move commit `exit 0`.
- F8: every middle-column path in the index exists in the archive (20 paths).
- F9: the governance rule is in each of the fourteen bindings once, and in the index once.
- F10:
  - `go build` and `go vet` clean;
  - `INSTANCE_REQUIRE_DB=1 go test -race -count=1 ./...` against a scratch database: 11 packages ok, none failed (the database was dropped afterwards);
  - seamcheck: all 10 assertions pass;
  - the built denyscan: tip `exit 0`, and `-history HEAD -exclude $BASE` `exit 0` (5 commits);
  - Android, with Android Studio's JDK and `--rerun-tasks`: `ContractLabelsTest` 2/2, `TokenParityTest` 8/8. The new worktree has no untracked `local.properties`, so `ANDROID_HOME` was set for the run.
- The branch's added lines and commit messages carry no form.

### The mutation table (F11)

| # | (a) mutated | (b) neutered |
|---|---|---|
| 1 | `epics.md` joins F1's set | absent |
| 2 | the index joins F1's set, for all 14 plants | absent, for all 14 |
| 3 | the planted font copy is listed | not listed with `-I` |
| 4 | `exit 0` | `exit 1` |
| 5 | `exit 0` | `exit 1` |
| 6 | `exit 0` | `exit 1` |
| 7 | `exit 0` | `exit 1` |
| 8 | `MISMATCH`, `exit 1` | `exit 0` (the copy compared with itself) |
| 9 | the deleted list differs | no stay-list path deleted |
| 10 | one `MISSING` line | none |
| 11 | 13 | 14 |
| 12 | the test fails (the URL assembled from pieces in the working tree only) | passes with `t.Errorf` commented out |
| 13 | nothing printed, and the check fails (run in a scratch clone of the tree with its own setting) | passes when reading `$ARCH` |
| 14 | `STDERR` and `FACT` for `bmad-spec` | nothing reported on exit status alone |

Row 8's first neutering compared against the recorded hash and so still went red; it was redone as the row specifies. Every plant was restored, and the tree was clean afterwards.

### Completion Notes List

- Everything the story asks is done, on Ruling 1, 2 and 3 option A and the eleven decisions as endorsed.
- **Items of the old `deferred-work.md` not carried** (C1), each with its reason:
  - `:10` closed at Story 1.5 (xcconfig scanning);
  - `:16` settled: Story 1.2 archived the gate the item concerned;
  - `:17` closed at Story 1.3 (run-dev.sh archived);
  - `:18` closed at Story 1.3 (migration 0035 archived);
  - `:31` settled: Story 1.3's record says Story 1.2's items for it all left with the old chain or the cascade (archived deferred-work.md:49);
  - `:32` closed at Story 1.4;
  - `:33` closed at Story 1.6;
  - `:45` closed at Story 1.4;
  - `:52` closed at Story 1.4;
  - `:53` closed at Story 1.5;
  - `:54` closed at Story 1.6;
  - `:55` closed by Story 1.7: the index's PRD row lets a reader of LINEAGE.md follow its PRD citations;
  - `:74` closed at Story 1.5;
  - `:75` closed at Story 1.6;
  - `:77` closed by Story 1.7 (the route, the UX-contract paths, the two docs/ files' names, the interim-folder note), except its legal-tag limb, which is carried.
- **Carried by merging:** `:34` and `:77`'s legal-tag limb are carried in the Story 1.7 section's identifiers item.
- Every other item was carried, each citing its line in the archived copy. Three were restated because they named a form (`:35`, `:64`, `:78`). `:15` was restated too: its limb for Story 1.2 (done) was dropped, and its `ci.yml` limb collapsed to a note that it closed at Story 1.6. Story 1.7's own carried items are in a new section at the end.
- **Corrected at code review:** `:41`, the owner's optional model-identity check, was first left out as settled because Story 1.2 had merged. C1 names it as an item to carry, and nothing records that the check ran, so it is carried as an open owner item.

### File List

- **New:** `docs/PLANNING-RECORD.md`.
- **Modified:**
  - `_bmad/custom/bmad-architecture.toml`, `bmad-check-implementation-readiness.toml`, `bmad-code-review.toml`, `bmad-create-architecture.toml`, `bmad-create-epics-and-stories.toml`, `bmad-create-prd.toml`, `bmad-create-story.toml`, `bmad-dev-auto.toml`, `bmad-dev-story.toml`, `bmad-edit-prd.toml`, `bmad-prd.toml`, `bmad-quick-dev.toml`, `bmad-spec.toml`, `bmad-validate-prd.toml` (Edits 1 and 2);
  - `docs/AI-MENTOR-BUSINESS-MODEL-V2.md` (Edit 3a);
  - `_bmad-output/planning-artifacts/epics.md` (Edit 4);
  - `docs/decisions/CHANGESET-planning-record-2026-09-30.md` (status);
  - `README.md` (B2);
  - `server/cmd/denyscan/denyscan_test.go` (C2);
  - `_bmad-output/implementation-artifacts/deferred-work.md` (replaced, C1);
  - `_bmad-output/implementation-artifacts/sprint-status.yaml`;
  - this file.
- **Removed:** 88 files, the paths in the archive's `MANIFEST-story-1-7.tsv` less `_bmad-output/implementation-artifacts/deferred-work.md`. One of them carries a form in its name, so the list is kept there and not here.
- **In the archive, not the tree:** the 89 moved files, `MANIFEST-story-1-7.tsv`, `SCAN-FORMS-story-1-7.txt`, `SCAN-PLANTS-story-1-7.txt`, the README's Story 1.7 section, and Edit 5 in the archived PRD.

### Change Log

- 30 September 2026: created against e7b37fa and brought forward to e84a839. Status `drafted`. CHANGESET-planning-record-2026-09-30 prepared (PROPOSED).
- 30 September 2026, validation round one: 4 blockers and about 18 majors.
  - The four blockers were fixed:
    - the story tripped its own secret scan (the unpushed commit was rewritten);
    - `deferred-work.md` was on both lists;
    - the index pointed the legal tags at the wrong policy version;
    - Ruling 3 misquoted epics:553.
  - Ruling 1 was re-framed, the changeset split its owed repoint from a widening, and Ruling 3 gained the criteria references and a counsel route.
- 30 September 2026, validation round two: 1 blocker, 7 majors and about 20 minors, all fixed.
  - The blocker was F8's command, which read every column of the index.
  - Ruling 1 now rests on the spine's own line 20, and the measurement plan moves: its frontmatter concerns the harness.
  - The changeset lost its measurement-plan edit, and its epics and counsel edits were renumbered 4 and 5. Edit 4 is limited by date, and Edit 5 puts the counsel question on G-4.
  - Ruling 3 covers a third kind (section citations in older code) and states Epic 10 correctly.
  - The index routes the older section citations, and F8 reads only the middle column.
  - Groups B and G gained commit steps.
  - The route setting became the owner's step (c)2.
  - Three mutation rows were corrected.
- 30 September 2026, validation round three (narrow): 4 majors and 9 minors, all fixed.
  - The index sends the short name's "§n" citations to version 2.15.
  - Ruling 1 now says the spine was written to cite the archive from outside it, and option C's costs are corrected.
  - Ruling 3 and Edit 5 name G-8 beside G-4, cover section citations, and say the Story 2.9 deadline is this story's own.
  - Edit 2 stops an agent only when it needs an archived document.
  - F7 verifies against the recorded move commit, and mutation row 13 runs in a scratch clone.
- 30 September 2026: the owner's read. Rulings 1, 2 and 3 were taken as option A, and all eleven decisions endorsed. The dev agent sets the route (step (c)2). Status `ready-for-dev`.
- 30 September 2026: developed from 5369b7e. The archive holds 89 moved files (commit 8050121) and Edit 5 (bd9c3fe). The tree lost 88 files and gained the index. The changeset was applied, and every scan and all fourteen mutation rows ran as recorded above. Status `review`.
- 30 September 2026: code review. Three layers; no acceptance criterion violated. Three decisions taken by the owner (the fork route deferred to before Story 2.9; a changeset for two missing bindings; `:41` carried), five patches applied (`deferred-work.md`'s Story 1.8, 5.12 and `:41` items; the Completion Notes; the index's deferred-work row, which now departs from B1's text; CHANGESET-two-workflow-bindings-2026-09-30 prepared, PROPOSED), three items deferred, 26 dismissed. Status `done`.
- 30 September 2026: the owner approved CHANGESET-two-workflow-bindings-2026-09-30. `_bmad/custom/bmad-retrospective.toml` and `bmad-correct-course.toml` were added, and its three checks passed in the tree.
