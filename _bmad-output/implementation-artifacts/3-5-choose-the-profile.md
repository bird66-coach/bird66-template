---
baseline_commit: d18be6b
---

# Story 3.5: Choose the profile

Status: done

<!-- Created 24 December 2026 by bmad-create-story, in an unattended session, against d18be6b, which is `main` after Story 3.2's create step (#11). Every cite is against d18be6b unless it names the archive or a branch; the archive is read at its own `main`, 0fe4d38.

Read by the session itself, with no extraction agents: this story's block in epics.md and every later line of it that names the profile, the course position or insurance; the spine's AD-10, AD-13, AD-14, AD-20 and its Consistency Conventions; the UX contract's Business tab, write pattern, M2 and M8; CCR-35, CCR-38, CCR-61 and `schema.profile` in the requirements file; the business model's lines on the two profiles; the archived PRD's FR-31 to FR-33, FR-56 to FR-58, D-7, D-13, SM-4 and Appendix C's Configuration row; Story 3.2's file whole; Story 3.1's registry and scopes, in its file and on its unmerged branch at 1210c2d.

Tried in a scratch export of Story 3.1's branch, deleted afterwards: the prepared lists compiled and a course sentence holding "progress", "level" or "score" read under both profiles (fact 3); the canonical form of decision 2; the copy of decision 9 read under every list; the insurance scan of decision 10 over the server's 84 Go files that are not tests, with four plants.

Validation: one round, two independent agents on the cheaper model, checking every quote, path, line reference and count, the claims about Stories 3.1 and 3.2, and the agreement of the tests, the tasks and the mutation table. 13 distinct faults, 4 of them outright wrong (two cites, one mutation row whose named test would have stayed green, one departure from 3.2 not listed) and 9 imprecise; all 13 are answered here. **Not re-checked by any independent agent:** those fixes. The agents did not re-run the scratch trials. -->

**This file names no other business and not the owner** (D-15; CCR-59).

**How this file cites.** `epics:N`, `spine:N`, `prd:N`, `ccr:N`, `bm:N`, `ux:N`, `design:N`, `schedule:N`, `dw:N` and `3-1:N` mean what Story 3.2's file says they mean. "3.2's decision 9" is a numbered decision of `_bmad-output/implementation-artifacts/3-2-the-checked-write-path-draft-revisions-and-the-business-page.md`, cited by number and not by line. Code is `path:line` under the repository root. **The line numbers move:** read a cite by its quoted text first.

**The two names read backwards.** "The teaching profile" is the requirement set's `core`; "the wellbeing profile" is its `teaching_profile` (prd:106; spine:276). Every mention here gives the plain name, and the stored word beside it where the stored word matters.

## Rulings taken under delegation — 24 December 2026

The owner's standing instructions of 24 December 2026 say that no session waits on a question. Four questions were the owner's. Each is set out under "For the owner's read" with every option's cost; here each is taken.

**Delegated ruling 1: what an unchosen profile means.** Options: A, drafts are checked under the teaching profile until one is chosen, and the front door has no profile until a served snapshot carries one, so no member can sign up; B, the teaching profile everywhere until another is chosen; C, every save is refused until a profile is chosen; D, a snapshot with no profile cannot be published.
- **Taken: A.** **Why:** it keeps 3.2's delegated ruling 5 for drafts, and it stops a wellbeing business whose operator never opened the control from signing members up without the special-category consent CCR-38's row leads to. It asks nothing of publishing.

**Delegated ruling 2: how "a planted "progress" in a wellbeing instance's course wording" is proven before courses exist.** Options: A, a course sentence in the texts an operator can write today, through the save and through the switch, with the same plant owed to Story 7.1 in a unit; B, a course-wording kind registered here; C, the criterion left open until Story 7.1.
- **Taken: A.** **Why:** the rule under test is the lexicon under a profile, which reads every kind alike; the kind belongs to the story that builds its fields (3-1:260).

**Delegated ruling 3: "every failing passage listed", against 3.2's twelve.** Options: A, a refused switch lists every passage, each once for each rule it breaks, with no cut; B, twelve and a count of the rest, as a save does; C, twelve, with the rest read by a second request.
- **Taken: A.** **Why:** the acceptance text says "every". One entry per field, passage and rule keeps the answer in proportion to the content.

**Delegated ruling 4: whether choosing the wellbeing profile asks the operator for anything more.** The business model sells it "only under a heightened licence (operator attestation, creator's own insurance, jurisdiction gate)" (bm:23); FR-33 lets no setting depend on insurance. Options: A, nothing: the control sets the profile and says what it changes; B, a fixed line naming the licence's conditions; C, a stored attestation that the licence is held.
- **Taken: A.** **Why:** FR-33 is the specific rule and the PRD records it from the pivot's items 5 and 13 (prd:397); a licence between the supplier and an operator is no part of an instance that runs with the supplier switched off (FR-6). **For the owner:** if the heightened licence must show in the console, option B is one row of copy.

## Rulings taken under delegation at the code review — 25 December 2026

The code review ran unattended under the same instructions, on Fable 5.1. One question the review would have put to the owner was taken as follows; it is listed in the owner-queue file as item 5.

**Review ruling 1: a stored profile file that does not read.** Decision 3 has `head()` fail with `ErrStore` when `configuration/profile.json` is there and is not the canonical bytes of a valid setting (`server/app/write.go`, `head`; `server/core/profile.go`, `ParseProfile`), and `head()` is on the path of every read and every save of the tab, the save of `profile` included, though that save replaces the file and never reads it (`recheck` drops the replaced path). The file tables are immutable, so an instance whose head holds such a file answers 503 on every request of the tab until a revision is written by hand. Nothing writes such a file today: `Canonical` writes the form `TestTheProfileFormIsPinned` pins, and only a later release that changes the form, or a hand in the database, could.
- **The options:** A, keep decision 3 as built, and owe the story that next changes the profile file's form a reader of the older form or a repair road; B, let a save of `profile` through over an unreadable file, every other field still refused; C, read an unreadable file as teaching.
- **The choice:** A. B contradicts `TestAnUnreadableProfileIsNotTeaching`, which the create step wrote to hold that a `profile` save over such a file is refused, and it would store a revision whose parent's profile nobody could read, a hole in the record of what was checked under what. C is what decision 3 and the trap "never teaching" forbid. The pinned form means a change to it turns a test red in the release that makes it, which is where the older form's reader belongs.
- **Its cost:** an instance with a hand-broken profile file is mended by hand. Recorded in `deferred-work.md` for the story that next changes the form.

## For the owner's read

**Already settled by the record, so not put.**
- **The stored words** are `core` and `teaching_profile` (epics:874; spine:276), under the key `schema.profile` (prd:106; ccr:665-666).
- **The course position is always shown under the teaching profile** (prd:386), and the wellbeing operator decides (prd:1015, D-13).
- **Insurance gates nothing** (prd:395-397; epics:879). The report lists CCR-61 as attested or open, in Story 12.6 (epics:2132).
- **The special-category consent itself is Story 4.8's** (epics:1074), and Illinois is Story 4.7's (epics:1057).
- **No changeset is needed.** No two governing sentences conflict on anything this story builds, and the schedule already names what it stores (fact 5).

**Ruling 1: what an unchosen profile means** (AC 1, AC 5; fact 4).

No text names a default. 3.2's delegated ruling 5 checks drafts under the teaching profile until this story's control exists, and its cost said a wellbeing operator's later switch may be refused. This story must say what the default means once the control exists, and the front door is where it matters: "Epic 4 adds special-category consent for wellbeing only" (epics:878). A silent default of teaching would leave that step out for an operator who never chose.
- **Option A (recommended): drafts are checked under the teaching profile until one is chosen; the front door has none.** The tab says that no profile is chosen and what follows. **Cost:** Epic 4's sign-up must refuse while there is no served profile, one more state for Stories 4.5 and 4.8; an operator can publish and find that no member can sign up, though the tab has said so.
- **Option B: teaching everywhere until another is chosen.** **Cost:** a wellbeing instance can take members with no special-category consent because nobody opened a control. The record is silent on this, and silence is not permission.
- **Option C: every save refused until a profile is chosen.** **Cost:** it reverses 3.2's ruling after its tests are built, and the first thing a new operator meets is a refusal on the name field.
- **Option D: no snapshot is published without a profile.** **Cost:** the rule lands in Story 3.4, whose own publish criteria do not name it.

**Ruling 2: the planted "progress" in course wording** (AC 3; fact 3).

SM-4 has the same sentence (prd:1166). No course can be written until Story 7.1, and "each other operator kind is registered by the story that builds it" (3-1:260), 7.1 among them.
- **Option A (recommended): the plant is a sentence of course wording in the fields that exist** ("See your progress through the three units."), refused through `Save` in a wellbeing instance, let through in a teaching one, and found by the switch. Story 7.1 plants it again in a unit, where every write already "runs the profile's checks" (epics:1488). **Cost:** SM-4 is shown on a course itself only at Story 7.1.
- **Option B: a course-wording kind registered here.** **Cost:** a kind with no fields, no file and no writer, which 7.1 would replace.
- **Option C: the criterion stays open until Story 7.1.** **Cost:** this story cannot close for four epics.

**Ruling 3: every failing passage** (AC 2).

3.2's decision 2 returns "At most twelve findings … with a count of the rest". The switch's criterion is "refusing the switch with every failing passage listed" (epics:875).
- **Option A (recommended): no cut on a switch.** Findings that share a field, a passage and a rule are one entry: the scratch trial gave five findings of one rule for one sentence. **Cost:** once Story 3.6 stores documents, a refused switch can be a long list.
- **Option B: the same twelve.** **Cost:** it is not "every", and an operator with forty passages meets four refusals.
- **Option C: a second request for the rest.** **Cost:** a refused switch stores nothing, so the list would have to be kept or made again.

**Ruling 4: the heightened licence** (AC 6; bm:23).

- **Option A (recommended): nothing in the instance.** **Cost:** an operator can choose the wellbeing profile with no reminder of the terms the supplier sells it under.
- **Option B: a fixed line beside the choice.** **Cost:** the words are the supplier's licence terms, which no document in the tree holds yet, and a line that names insurance beside a setting invites the reading FR-33 forbids.
- **Option C: a stored attestation.** **Cost:** a field no schedule row names, so a schedule change; and if it covers insurance, the very field AC 6 says must not exist.

## What the tree holds that the acceptance text assumes

1. **The write path is designed and not built.** Story 3.2 is `ready-for-dev` and Story 3.1 unmerged. Every name below that is theirs is **to be read again on the merged tree before Group A** (task P1): `app.Writer`, `Save` and its seven steps, `Change`, `Refusal`, `Finding`, `Invalid`, the table of fields; `core`'s content-path table, manifest and checks record; `storage/console`'s head and save; `app.ServedTheme`; `Business.svelte`, `Refusal.svelte`, `unsaved.ts`. Where the tree differs, the tree wins and the record says so.
2. **3.2 hands this story five things by name:** the profile's control; the configuration kind; "the `Writer`'s default replaced by the stored profile"; "the re-check of everything stored at a switch"; "`configuration_file`'s CHECKs and key vocabulary" (its "Owed to later stories").
3. **The lexicon already reads by profile.** On Story 3.1's branch `Profile` has two values, `ProfileTeaching` (`core`) and `ProfileWellbeing` (`teaching_profile`), and `CheckKind(kind, profile, value)` refuses any other with `ErrScope` for an operator's or a session's kind; the scaffold's and the prompts' kinds are read under every profile. Under the prepared lists "See your progress through the three units." gives nothing under teaching and one finding under wellbeing: CCR-11, or CCR-09 in the intended-purpose statement. "level" and "score" do the same. "stage" is in no prepared list (3-1:63).
4. **Nothing stores a profile and no text names a default.** In the server's Go code the names stand only in `packProfiles` (`server/core/pack.go:30`), which holds the pack's own rows to them.
5. **The table exists, bare, and the schedule needs no change.** `configuration_file` is `(revision_id, path, body, sha256)` (schedule:1069-1135). The Configuration row's fields include "profile" and "option values" (schedule:171-173); the wellbeing choice is an option value. 3.2's migration gives the table its foreign key and its two refusing triggers and leaves its CHECKs to this story (3.2's decision 8); no role holds a grant on it (`server/storage/migrate/migrate.go:425-439`).
6. **3.2's save writes and carries `content_file` alone** (its decision 9). Unless this story changes that, the first save after a profile is chosen drops the profile from the snapshot, and nothing fails.
7. **No kind can yet be read back from its file.** The registry has a check and a canonical form for each kind and no reader. A switch has to read stored bytes back into each kind's value, and so does Story 3.4's check of a snapshot, "each file by its kind, under the profile the snapshot's configuration names" (3-1:360).
8. **Nothing serves a snapshot before Story 3.4.** 3.2's `ServedTheme` holds what member surfaces show, and only a test calls its `Set`.
9. **No name in the build, the deploy, the schema or the server holds the word insurance today.** In the tracked tree outside the workflow tooling and the planning record, `insur` stands only in the business model and the requirements file.
10. **The console's running saves wait for Story 3.1's Group S.** Until then every save, this story's included, answers 503 `checks_unavailable` (3.2's delegated ruling 12).

## Story

As the owner acting as operator,
I want to choose the teaching or the wellbeing profile for my instance,
So that the front door, the copy rules and what members see of their course position fit what my business is.

## Acceptance Criteria

As the epics give them (epics:872-879; the story statement is epics:866-868). The numbering is this file's own. Each criterion drops the epics' "Then" or "And", opens with a capital and ends with a full stop. No other word differs.

**Given** the write path from Story 3.2
**When** the operator sets the profile in the Business tab

1. **AC 1.** It is stored in configuration under the requirement set's names (`core` for teaching, `teaching_profile` for wellbeing) and becomes a revision (FR-31, FR-32).
2. **AC 2.** Every later check runs with that profile's lexicon scope, and switching profile re-checks all existing content, refusing the switch with every failing passage listed (FR-32; SM-4).
3. **AC 3.** A planted "progress" in a wellbeing instance's course wording is refused (SM-4).
4. **AC 4.** In the wellbeing profile, the operator's choice whether to show the course position is stored as a configuration field, defaulting to hidden (D-13).
5. **AC 5.** The profile is exposed to the front door, so that Epic 4 adds special-category consent for wellbeing only (FR-32; CCR-38).
6. **AC 6.** No build, deploy, session or setting reads whether the operator holds insurance, and a test asserts no such field exists (FR-33; CCR-61).

**How each is read here.**
- **AC 1.** One file in `configuration_file`, in a revision whose `change_kind` is `configuration`.
- **AC 2.** "Every later check" is every save after the profile's revision, since all go through `Save`. "All existing content" is every file of the head draft, by its kind; older revisions are history and are not read. "Refusing" stores nothing. "Every failing passage" is Ruling 3.
- **AC 3.** Ruling 2.
- **AC 4.** The stored word is `hidden` or `shown`, present only under the wellbeing profile (decision 2).
- **AC 5.** The front door is given the served snapshot's profile and never a draft's. The step itself is Story 4.8's.
- **AC 6.** "Field" is a name something can read a value from (decision 10).

## The design, as this story leaves it

```text
server/core/
  profile.go         NEW: ProfileSetting, KindProfile registered, its check, form and reader; ShowsCoursePosition
  snapshot.go        NEW: the reader beside each content path; CheckSnapshot; SnapshotProfile
  manifest.go        the path table gains the configuration row
server/storage/schema/sql/<next>_configuration_vocabulary.sql   NEW: two CHECKs
server/storage/schema/           the file's pin and name; two constraints in the chain-shape test
server/storage/isolationgate/, server/storage/migrate/          two grants, in 3.2's three places
server/storage/console/          the head and the save read, write and carry both file tables
server/app/
  write.go           the stored profile in place of the default; two fields; the switch
  business.go        the read gains `profile` and `course_position`
  served.go          one holder for the served colours and the served profile
server/transport/console/        the read's two keys; no new route
server/cmd/instance/             TestNoFieldHoldsInsurance; the holder's name
web/console/                     Business.svelte, Refusal.svelte, api.ts, unsaved.ts, copy.json
server/transport/web/static/     rebuilt and committed
```

Nothing else changes: no route, no schedule entry, no required check, no pack file, no workflow.

### Decisions

1. **The profile is a field of the one write path.** Two rows join `app`'s table of fields: `profile` and `course_position`, both text, both of the new kind `KindProfile` (`profile`, `Operator` true, `ScopeOperator`). `POST /v1/console/business` takes them as it takes a name.
   - `profile` takes `core` or `teaching_profile`. Anything else, the empty string included, is `*Invalid` with the new reason `not_a_profile`: a profile once chosen can be changed and never unset.
   - `course_position` takes `hidden` or `shown`; anything else is `not_a_position_choice`. Under a head whose profile is not wellbeing it is `not_in_this_profile`, which is answered at step 5, since it needs the head.
   - Both are closed words, so step 3's key shapes do not read them.
   - **Rejected: a route of its own.** A second way in is what AD-13 prevents.
   - **Cost:** three reason words and their copy rows join 3.2's thirteen.
2. **One file, `configuration/profile.json`,** in the structured form:

   ```json
   {
     "schema": {
       "profile": "teaching_profile"
     },
     "course_position": "hidden"
   }
   ```

   `schema.profile` is the key the PRD and the requirements file name. `course_position` is present exactly when the profile is wellbeing. The reader is strict: an unknown key, a missing one, a `course_position` under `core`, trailing data, or bytes that are not their own canonical form are errors.
   - Choosing wellbeing writes `hidden`. Leaving wellbeing drops the choice, and coming back starts at `hidden` again.
   - `ProfileSetting.ShowsCoursePosition()` is the one place the rule is read: true under teaching, and under wellbeing only when `shown`.
   - **Rejected: a boolean always present.** Under teaching, `false` would sit in a file while the position is shown.
   - **Rejected: one file for all configuration.** "Each operator-writable kind has one `core` check function and one canonical serialisation" (spine:280); the options, markets and model each bring a kind.
   - **Cost:** an operator who tries teaching and returns must choose `shown` again. That is the safe side.
3. **`Save` reads the head's profile.** The head's `configuration/profile.json` is among the bodies step 4 reads. With no such file the profile is teaching (Ruling 1). A file that is there and does not read is `ErrStore`, never teaching. That profile goes to `CheckKind` at step 5 and into the checks record. 3.2's constant default stays in one place, the function that answers "no file".
4. **The switch.** For the field `profile`, step 5 is `core.CheckSnapshot(lexicon, new profile, the head's files)`: each file by its path's kind, read back, checked under the new profile, in path order. Any finding refuses, whatever its field: 3.2's rule that a finding elsewhere does not refuse is for a save, not for a switch. Findings equal in field, passage and rule become one, and the list is not cut (Ruling 3); `More` is 0.
   - The first choice is a switch too, and so is wellbeing to teaching: one road, no special case. Teaching's terms are a part of wellbeing's, so the second finds only what the lists or the pairs have come to refuse since it was saved.
   - Choosing the profile already stored answers `Unchanged` before the re-check.
   - A path the table does not hold is an error and not a file passed over.
   - **The checks record** of a switch has `field` `profile`, `profile` the new one, and `results` as `shape` for the kind `profile`, then for each file in path order the checks its kind runs, in 3.2's four words: `lexicon` and `contrast` for `business`, `lexicon` for the statement, `shape` for an image. A `course_position` save records `shape` alone.
   - **Rejected: re-checking only the texts.** "All existing content" has no exception, and one function serves Story 3.4 as well.
   - **Cost:** a switch reads every stored byte and decodes the images. A colour pair gone stale refuses a switch it has nothing to do with; the refusal names it.
5. **Each content path gains its reader.** The table that maps a path to its kind also holds which file table the path lives in, a function from bytes to the kind's value, and the field name a one-text kind's findings carry. `CheckSnapshot` returns `core.Finding`s with `Field` always set. Paths under `configuration/` live in `configuration_file` and no others do. Every later kind adds its reader with its path; a test walks the table and refuses a row without one.
   - **If Story 3.4 is merged first** and brought a reader or a snapshot check of its own, this story uses it and adds none.
6. **The store holds one snapshot over two tables.** The head's files, the written files and the carried files each cover `content_file` and `configuration_file`; the manifest and the content hash are over the union, sorted by path in byte order. Each statement stays a literal that names its table (seam assertion 13), so the carry is two statements in the one transaction. The console role gains SELECT and INSERT on `configuration_file`, in 3.2's three places. A profile or position save writes `change_kind` `configuration`; every other save stays `content`.
   - **Cost:** the next file table (3.8's overlays) makes it three statements.
7. **One migration, two CHECKs,** at the next free number, named as 3.2's are: `configuration_file_path_bound`, 3.2's path rule and a first segment of `configuration`; `configuration_file_sha256_bound`, 64 lowercase hex characters. No grant, no row, no comment on an object. Its pin, its name in the version test and the two constraints in `TestTheChainHoldsOnlyTablesAndKeys` go in the same commit (dw:246).
   - **Cost:** an instance reads `schema_behind` until the migrator has run.
8. **The front door is given the served profile.** 3.2's `ServedTheme` becomes `Served`: one `Set` takes a snapshot's colours and its `ProfileSetting`, or none, checks both, and swaps them under one lock, so a member never meets one revision's colours with another's profile (spine:163). `Profile() (core.ProfileSetting, bool)` is what Epic 4 reads; false means no snapshot is served or the served one carries no profile, and sign-up is then refused by the story that builds it (Ruling 1). Nothing outside a test calls `Set` until Story 3.4.
   - **Rejected: `core` deciding the consent step here.** The steps and their order are Epic 4's.
   - **Cost:** 3.2's type changes its name in the story after it.
9. **The tab.** Two groups join `Business.svelte`, each a `fieldset` with a `legend`, native radio inputs and its own "save draft". The stored words are never shown. Draft copy, each a row of `copy.json`, read under every list with no finding in the scratch trial:
   - The group: "Profile"; "Teaching" with "Members see which units they have completed. Teaching words are allowed in your copy."; "Wellbeing" with "Members give explicit consent to the use of sensitive data before their first session. Words that describe an outcome or a rank are refused in your copy."
   - While none is chosen, no radio is set and the group says: "No profile is chosen yet. Until one is, your copy is checked under the teaching profile, and no member can sign up."
   - Under the choice: "Changing the profile checks everything you have saved again. If any passage does not pass, the profile stays as it is and every such passage is listed."
   - Shown only when the stored profile is wellbeing: "Course position"; "Hidden"; "Shown"; "Whether members see which units they have completed. It is hidden unless you choose to show it."
   - The reasons: "Choose teaching or wellbeing."; "Choose hidden or shown."; "This choice belongs to the wellbeing profile only."
   - A refused switch shows the refusal block under the group, opened by "The profile stays as it was. These passages do not pass under the one you chose." Its passages sit in other fields, so each carries its field's label: `Refusal.svelte` takes one for a finding whose field is not the one saved. The operator's selection is kept on screen, and the group still says which profile is stored.
   - **Cost:** the wellbeing line describes a step Story 4.8 builds. No member is served before it.
10. **The insurance test, `TestNoFieldHoldsInsurance`, reads names and not prose.** It walks the tracked tree from the module's parent and fails on `insur`, `underwrit` or `indemni`, in any case, in:
    - the server's Go files that are not tests: every identifier, every struct tag, and every string literal shaped as a name (lower-case letters, digits, `_`, `.`, `-`; or upper-case letters, digits, `_`), which takes in environment variables, columns, JSON keys and routes;
    - `schedule.json` whole, and the migrations outside their `--` comments;
    - the keys of `web/console/copy.json` and of every JSON file under `pack/`;
    - whole: `Dockerfile`, the workflow and `ci/` outside `#` comments, and the sources under `web/`, `ios/`, `android/` and `tts/` that are not copy tables or generated.

    It counts what it read in each group and fails on a group that is empty. Its own plants, built from fragments: a struct field, a tag, an environment variable, a column, a copy key, a workflow line; and one sentence of prose that must pass.
    - **Rejected: the bare word anywhere.** Story 12.6's report must print that CCR-61 is attested or open.
    - **Rejected: the schedule alone.** An environment variable is a setting.
    - **Cost:** a field that hides under another word (`cover_held`) passes. The word list is the test's limit, and the test's comment says so.
11. **No event is appended.** The revision is the record, as 3.2's decision 17 has it. FR-34's options, whose changes write `option_change`, are Story 3.8's, and the course-position choice is not among those FR-34 lists.

### The tests

| Package | Test | What it holds |
|---|---|---|
| `core` | `TestTheProfileFormIsPinned` | golden bytes for teaching, wellbeing hidden and wellbeing shown; each reads back to its value |
| `core` | `TestTheProfileReaderIsStrict` | each error of decision 2, and a third profile name |
| `core` | `TestShowsCoursePosition` | teaching true; wellbeing hidden false; wellbeing shown true |
| `core` | `TestEveryContentPathReadsBack` | every row of the path table has a kind, a table and a reader; canonical bytes read back and written again are the same bytes; `configuration/` and `configuration_file` go together, both ways |
| `core` | `TestCheckSnapshotReadsEveryFile` | a plant in the business file and one in the statement are both found, each with its field, in path order; an unknown path is an error; the same snapshot passes under teaching |
| `core` | 3.1's `TestEveryKindHasOneCheckAndOneSerialisation` and the tests that walk the registry | gain the kind; it holds no text, so it is left out by name where a plant or a sentence is wanted |
| `storage/schema` | the chain-shape test, the pins, the version; `TestTheConfigurationVocabularyIsHeld` | the two CHECKs by name; each refuses its bad value, a path outside `configuration/` among them |
| `storage/isolationgate`, `storage/migrate` | the expected matrix, `wantPrivileges` | two more rows each |
| `storage/console` | `TestASnapshotSpansBothTables` | a profile saved, then a name: the head holds both files; the manifest rebuilt from both tables gives the stored identifier; a profile changed leaves one configuration row |
| `app` | `TestTheProfileIsARevision` | the file's bytes and path; `change_kind` `configuration`; the parent; a later name save is `content` and still carries the profile |
| `app` | `TestLaterSavesUseTheStoredProfile` | the course sentence is saved under teaching and with no profile; after wellbeing is chosen a clean name is saved, and then the sentence is refused in the tagline as CCR-11 and in the statement as CCR-09, with the passage; the checks record names the profile used |
| `app` | `TestASwitchListsEveryFailingPassage` | plants in the name, the tagline and the statement, more than twelve distinct passages in all, and one sentence that breaks one rule twice: every passage once, `More` 0, no row stored in any of the three tables; the passages mended, the same switch is stored |
| `app` | `TestASwitchChecksUnderTheNewProfile` | from wellbeing to teaching with clean content is stored, and the course sentence then saves |
| `app` | `TestTheCoursePositionStartsHidden` | choosing wellbeing stores `hidden`; `shown` is stored; teaching drops the key; back to wellbeing is `hidden`; the field under teaching and under no profile is `not_in_this_profile` |
| `app` | `TestAnUnreadableProfileIsNotTeaching` | a head whose profile file is not canonical answers `ErrStore`, and no row |
| `app` | 3.2's `TestAnInvalidValueIsNamedByItsReason`, `TestTheChecksRecordNamesWhatRan`, `TestAnUnchangedSaveStoresNothing`, `TestAStaleParentIsRefused`, `TestTheReadGivesTheHeadTheValuesAndTheDefaults` | gain the two fields: an empty profile is `not_a_profile`; the record of a switch byte for byte; the stored profile chosen again is `Unchanged`, even with a stale field in the head |
| `app` | `TestServedHoldsColoursAndProfileTogether` | before `Set`, no profile; after, both; a snapshot with no profile gives none; a bad colour leaves the old profile as well as the old colours |
| `transport/console` | 3.2's `TestARefusalCarriesItsFindings` | the read's thirteen keys; more than twelve findings pass through whole |
| `cmd/instance` | `TestNoFieldHoldsInsurance` | decision 10 |
| `cmd/instance` | 3.2's `TestADraftSaveLeavesTheServedStylesheet` | gains a profile draft: the served holder still answers no profile |

## Earlier instructions this story does not follow

- **"At most twelve findings are returned"** (3.2's decision 2), on a switch (delegated ruling 3).
- **"a finding refuses the save only when its field is the field being saved"** (3.2's decision 2), on a switch: the acceptance text refuses for any passage.
- **"an empty value clears the field"** (3.2's decision 1), for `profile` and `course_position`: an empty value is refused (decision 1).
- **`*Invalid` is answered at step 2, and step 3 reads "the text a text save hands in"** (3.2's decision 1). `not_in_this_profile` is answered at step 5, since it needs the head, and the two closed words skip step 3 (decision 1).
- **"a planted "progress" in a wellbeing instance's course wording"** (epics:876) is planted in the fields that exist (delegated ruling 2).

## Tasks / Subtasks

### Preconditions

- [x] **P1.** Story 3.2 is on `main`: `git grep -n 'Writer) Save(' -- 'server/app/*.go'` finds the method. If it does not, stop: write `failed: Story 3.2 is not on main` to the result file and change nothing else. Then read every name of fact 1 and record each difference.
- [x] **P2.** Whether Story 3.4 is on `main`, and if so what it built of decisions 5, 6 and 8: a reader per path, a snapshot check, the served holder. Use what is there.
- [x] **P3.** Whether Story 3.1's Group S is merged (3.2's task P9 says how to tell). If not, a running instance refuses every save, and the walk hands in its own lexicon.
- [x] **P4.** The newest migration's number, and the counts of routes, seam assertions and required checks. This story adds one migration and none of the others.
- [x] **P5.** The branch is clean and cut from `main`; the boundary gate and denyscan exit 0 on that tip; Postgres, Node and Docker as 3.2's P5 to P7 ask.
- [x] **P6.** The acceptance text, read again at the heading "Story 3.5".

### Working rules

3.2's "Working rules" hold here word for word: one commit per group, staged by name, the tree green at each; the scans and both gates before and after a commit; a scratch database of the session's own, never `mentor_test` and never `go run ./cmd/migrate`; the web build and its committed copy in one commit; the walk on `localhost` only.

### Group A: `core` (AC 1, 2, 4)

- [x] **A1.** `profile.go`: the value, the kind with its check, form and reader, `ShowsCoursePosition` (decision 2), with its three tests. The sprint row reads `in-progress`.
- [x] **A2.** The path table's table, reader and field; `CheckSnapshot`; `SnapshotProfile`, which answers the setting and whether there is one (decisions 3 to 5), with their tests. `core` reads by path through the same table everywhere.
- [x] **A3.** The registry's tests gain the kind.

### Group B: the schema and the grants (AC 1)

- [x] **B1.** The migration, its pin, its name and the chain-shape test's list (decision 7), with `TestTheConfigurationVocabularyIsHeld`.
- [x] **B2.** The two grants in the three places. Both gates exit 0 against a database.

### Group C: the store (AC 1)

- [x] **C1.** The head, the save and the carry over both tables (decision 6), with `TestASnapshotSpansBothTables`. Run the seam check after each statement.

### Group D: `app` (AC 1 to 5)

- [x] **D1.** The stored profile in `Save` and in the checks record; the two fields and the three reasons (decisions 1 and 3).
- [x] **D2.** The switch (decision 4).
- [x] **D3.** The read's two values; `Served` (decision 8).
- [x] **D4.** The `app` tests of the table.

### Group E: the console (AC 1, 2, 4)

- [x] **E1.** The read's two keys and the route tests.
- [x] **E2.** `Business.svelte`'s two groups, `Refusal.svelte`'s field label, `api.ts`, `unsaved.ts`, the copy rows (decision 9). Rebuild, copy and commit the static site.

### Group F: insurance (AC 6)

- [x] **F1.** `TestNoFieldHoldsInsurance` with its plants (decision 10).

### Group G: proofs

- [x] **G1.** The mutation table, by one script, each row both ways, in a scratch worktree.
- [x] **G2.** Every check CI runs, as 3.2's task G2 lists them, and the deploy check if Docker runs.
- [x] **G3.** The walk, by 3.2's decision 18's scratch command. Record what each showed: the tab with no profile chosen; the course sentence saved as the tagline and a second in the statement; the switch to wellbeing refused with both passages, each under its field's label, and the stored profile unchanged after a reload; both mended and the switch saved; the course-position group appearing, set to hidden; `shown` saved and read back; the course sentence refused in the tagline; back to teaching, and the group gone; two tabs saving on one parent; the radios by keyboard alone; no policy violation in the browser's console. Delete the command, the database and its roles.
- [x] **G4.** The scans and both gates over the tip and the pushed range.

### Group H: the record

- [x] **H1.** The Dev Agent Record: what P1 to P3 found, each decision that changed, the walk, the mutation results.
- [x] **H2.** `deferred-work.md`: dw:239, dw:246 and dw:260 met for `configuration_file` and open for the tables left; every line of "Owed to later stories" below.
- [x] **H3.** The owner-queue file. Status and the sprint row `review`.

### Review Findings

Code review of 25 December 2026, on Fable 5.1. Three reviewers in parallel, once (the Blind Hunter, the Edge Case Hunter and the Acceptance Auditor): 15 raw findings (8, 4 and 3), 15 after merging. Each was read against the tree before it was rated. The Acceptance Auditor found no behaviour the story requires and the code lacks.

- [x] [Review][Patch] A path standing in both file tables of one revision was listed twice by `Head` and read as either by `Files`, with no word [`server/storage/console/revision.go`] — 0005's bound admits `configuration/…` into `content_file` and 0006 bounds only the other direction; nothing writes such a row, but a stray would have given the manifest a duplicate and a switch half a snapshot. Both reads now answer `ErrRevision` naming the path; `TestAPathInBothTablesIsRefused`; mutation row 30. The CHECK on `content_file` stays deferred to the story that next adds a migration to the file tables.
- [x] [Review][Patch] The insurance scan's name shape took a lower-case or an upper-case word and passed a camel-cased or capitalised string literal, so a field read as `"insuranceHeld"` would have been read as prose [`server/cmd/instance/insurance_test.go`] — one word of letters, digits, `_`, `.` and `-` in any case is a name now; two plants added (a camel-cased key, a capitalised variable); the tree still passes; mutation row 31.
- [x] [Review][Defer] A stored profile file that is not its canonical bytes locks the tab, and the `profile` save that would replace it is refused with the rest [`server/app/write.go`, `head`] — taken as review ruling 1: kept as decision 3 has it; the story that next changes the profile file's form owes a reader of the older form or a repair road. In `deferred-work.md`.
- [x] [Review][Defer] A stored image that no longer decodes within `imageLimits` makes every switch of the profile answer 503 `store_unavailable`, with no finding naming the slot [`server/core/brandimage.go`, `checkBrandImage`; `server/app/write.go`, `recheck`] — the check answers an error and not a finding, by Story 3.2's design; the limits are constants and a stored image passed them when saved, so only a release that tightens them brings it about. Deferred to whichever story next changes the limits: keep the older images readable, or map the fault to a refusal entry naming the slot. The same road for a path no kind owns is decision 4's own choice and stands.
- [x] [Review][Defer] Pressing the profile group's "save draft" with the stored profile still chosen lets go of an unsaved course-position choice, though the profile did not change [`web/console/Business.svelte`, `saveChoice`] — the release runs on an unchanged save as on a switch; the radio snaps back to the stored choice and the operator chooses again. One line (release the position only when the profile read before the save differs) for the story that next touches the tab; no JavaScript test runner holds the tab, so it is not patched here.
- [x] [Review][Defer] A switch of the profile is refused for a stored passage that the lists have come to refuse under both profiles, or for a stale colour pair, and a stored colour role the running release no longer knows makes it answer 503 rather than a refusal [`server/app/write.go`, `recheck`; `server/core/business.go`] — the first two are decision 4's choice, with its cost named there, and the passage does fail under the chosen profile as the copy says; the third is the fault Story 3.2's review deferred on every text save, which the switch now reaches as a second road. The entry in `deferred-work.md` says so.
- Dismissed, 9: the refused profile kept selected on screen (decision 9 says so, and the group names the stored one); the `draft_moved` branch deciding on a stale draft after a failed re-read (the position group is shown only while the draft's profile is wellbeing, so the stale draft reads wellbeing, the branch does not fire, and the frame marks the store unavailable); the recheck covering two of the four file tables (`TestEveryContentPathReadsBack` refuses a path whose table is neither and `SaveDraft` a file with no table, so the next file table's story cannot pass it by); the insurance test reading untracked files and needing `git` (declared in the Change Log, and CI reads its checkout); `"maybe"` under teaching answered `not_a_position_choice` before `not_in_this_profile` (decision 1 puts the shape at step 2 and the bar at step 5); SQL block comments and a mark glued to code in the migrations' scan (no migration uses either, and a false hit is a red test, not a silent pass); `ErrServedProfile`, an exported error decision 8 does not name (decision 8 says `Set` "checks both"); the atomic swap of one struct in place of "one lock" (the same guarantee, differently worded); the screen-reader test waiting on a person at a Mac rather than the owner as such (it stays in the owner-queue file, where the owner is that person).

## Guards made to fail on purpose — the mutation table

3.2's rules: **(a)** mutates the product and exactly the named tests go red; **(b)** keeps the mutation, neuters the guard, and the suite goes green. A row that changes the migration also updates its pin.

| # | Mutation | Must fail |
|---|---|---|
| 1 | `Save` checks under teaching whatever is stored | `TestLaterSavesUseTheStoredProfile` |
| 2 | The switch checks under the old profile | `TestASwitchListsEveryFailingPassage` |
| 3 | The switch refuses only for its own field | `TestASwitchListsEveryFailingPassage` |
| 4 | The switch's list is cut at twelve | `TestASwitchListsEveryFailingPassage` |
| 5 | Equal findings are not made one | `TestASwitchListsEveryFailingPassage` |
| 6 | `CheckSnapshot` passes over a path it does not know | `TestCheckSnapshotReadsEveryFile` |
| 7 | `CheckSnapshot` stops at the first file with a finding | `TestCheckSnapshotReadsEveryFile`, `TestASwitchListsEveryFailingPassage` |
| 8 | The save does not carry `configuration_file` | `TestASnapshotSpansBothTables`, `TestTheProfileIsARevision`, `TestLaterSavesUseTheStoredProfile` |
| 9 | The manifest and the content hash leave the configuration rows out | `TestASnapshotSpansBothTables`, `TestTheProfileIsARevision` and the other `app` tests that choose a profile (the save reads as `Unchanged`) |
| 10 | An unreadable profile file is read as teaching | `TestAnUnreadableProfileIsNotTeaching` |
| 11 | Choosing wellbeing stores `shown` | `TestTheCoursePositionStartsHidden` |
| 12 | Leaving wellbeing keeps the choice | `TestTheCoursePositionStartsHidden` |
| 13 | `course_position` is taken under teaching | `TestTheCoursePositionStartsHidden` |
| 14 | `ShowsCoursePosition` is false under teaching | `TestShowsCoursePosition` |
| 15 | The reader takes an unknown key | `TestTheProfileReaderIsStrict` |
| 16 | A profile save writes `change_kind` `content` | `TestTheProfileIsARevision` |
| 17 | The two stored names are exchanged | `TestTheProfileFormIsPinned` |
| 18 | The path CHECK drops its first segment | `TestTheConfigurationVocabularyIsHeld` |
| 19 | `Served.Set` keeps a new profile when the colours are refused | `TestServedHoldsColoursAndProfileTogether` |
| 20 | `Served` answers teaching when it holds no profile | `TestServedHoldsColoursAndProfileTogether`, `TestADraftSaveLeavesTheServedStylesheet` |
| 21 | An environment variable named for insurance is read in `config.Load` | `TestNoFieldHoldsInsurance` |
| 22 | *exploration:* the console role's INSERT on `configuration_file` is left out of the migrator alone | the isolation gate; the migrator's privilege tests |
| 9b | *added in development:* the configuration file a save writes is left out of its own manifest | `TestTheProfileIsARevision`, `TestLaterSavesUseTheStoredProfile`, `TestASwitchListsEveryFailingPassage`, `TestTheCoursePositionStartsHidden` |
| 23 | *added:* choosing the stored profile again resets the course position | `TestAnUnchangedSaveStoresNothing` |
| 24 | *added:* the switch to the profile already stored is re-checked | `TestAnUnchangedSaveStoresNothing` |
| 25 | *added:* the re-check's runs are left out of the checks record | `TestTheChecksRecordNamesWhatRan` |
| 26 | *added:* the console's read leaves the profile out | `TestTheReadAnswersTheTabsKeys` |
| 27 | *added:* a business file with more after it is read | `TestCheckSnapshotReadsEveryFile` |
| 28 | *the review:* the profile's path is put in `content_file` | `TestEveryContentPathReadsBack` |
| 29 | *the review:* the transport cuts a refusal's findings at twelve | `TestARefusalCarriesItsFindings` |
| 30 | *the review:* `Head` and `Files` take a path met in both tables | `TestAPathInBothTablesIsRefused` |
| 31 | *the review:* the insurance scan's name shape loses the mixed-case word | `TestNoFieldHoldsInsurance` |

A row that turns another test red as well is recorded with that test's name, and the table is amended.

## Dev Notes

### Traps

- **The names read backwards.** `core` is teaching and `teaching_profile` is wellbeing. A test that writes the literal words, and not the constants, is what catches an exchange (row 17).
- **The carry is where a profile is lost** (fact 6). Every save, not only this story's, must carry both tables.
- **An empty lexicon would pass everything, so `core` refuses one** (`ErrLexicon` on Story 3.1's branch). A switch on an instance with no compiled lexicon is `ErrChecksUnavailable` at step 1, like any save.
- **The outcome list's hit has two identifiers:** CCR-11 in a tagline, CCR-09 in the intended-purpose statement (3-1:331). A test that wants CCR-11 for both is wrong.
- **"stage" is no plant.** It is in the pack as signed, which does not compile, and in no prepared list.
- **Scaffold copy is read under every profile.** No string of the tab may hold "progress", "level" or "score", though the teaching profile allows an operator those words.
- **`TestTheRuleFollowsTheKind` on Story 3.1's branch walks every kind with a planted text,** and its `valueFor` stops at a kind it does not know. The profile kind has no text, so it is left out there by name, and so it is wherever a test wants a sentence in the canonical bytes (`TestEveryKindHasOneCheckAndOneSerialisation` does on that branch). 3.2's file does not say how it treats `brand_image` in the first: read the merged tests.
- **A strict reader in Go needs three things:** `DisallowUnknownFields`, a check that nothing follows the value, and the comparison with the canonical bytes, which also catches a repeated key.
- **A test's plants are built from fragments,** the insurance test's among them.
- **Nothing of a passage reaches a log.** A refused switch logs the field `profile` and the count, by 3.2's fixed message.
- **A profile is not a floor item.** It appears as a control; Story 3.8's floor table gains no row from here.

### Testing standards

3.2's hold: Go tests beside what they test, database tests under `INSTANCE_REQUIRE_DB=1` with none skipped, "nothing stored" proven by counting rows beside a control that stores, no JavaScript test runner. A switch's "nothing stored" counts `revision`, `content_file` and `configuration_file`.

### References

- The acceptance text: the heading "Story 3.5" in epics.md. Later readers of the profile: epics:1057, epics:1074, epics:1437, epics:1551, epics:1983.
- FR-31 to FR-33, FR-56 to FR-58, D-7, D-13, SM-4 and Appendix C's Configuration row in the archived PRD; CCR-35, CCR-38, CCR-61 and `schema.profile` in the requirements file.
- AD-13, AD-14 and the Naming and Content kinds conventions (spine:160-176, spine:276, spine:280). The Business tab's row, the write pattern and M8 (ux:160, ux:172-179, ux:97-105).
- No outside page is pinned: this story adds no package and no interface from outside the tree.

## Owed to later stories

- **Story 3.4.** Calls `Served.Set` with the snapshot's colours and profile together, when a snapshot is served and at start. CI's check of `content/` uses `CheckSnapshot` under `SnapshotProfile`, and commits `configuration/profile.json` with the rest. A served snapshot with no profile is served; only sign-up waits.
- **Stories 3.6 to 3.8, 4.1, 4.5, 5.4, 5.11, 7.1 and 7.2.** Each adds its path's reader with its kind, so that a switch reads it, and sets `Field` to a name the operator can find: the document, the unit. Story 3.6 looks again at the length of a refused switch's answer.
- **Stories 4.5 and 4.8.** Sign-up is refused while there is no served profile. Whether a member's front door is complete is decided under the profile served at that moment, so that a member who signed up under teaching gives the special-category consent before the next session once wellbeing is served.
- **Story 4.7.** Reads the served profile at sign-up and at session start, so a switch to wellbeing closes Illinois to members already signed up.
- **Story 6.9.** The fixed scope refusal per profile reads the same holder (epics:1437).
- **Story 7.1.** Plants "progress" in a unit's wording in a wellbeing instance (SM-4; delegated ruling 2).
- **Story 7.5.** Reads `ShowsCoursePosition` and nothing else to decide whether completion is shown.
- **Story 11.2.** The copy check runs under the head draft's profile, as `Save` does.
- **Story 12.6.** Lists CCR-61 as attested or open in prose and by its identifier. A field named for insurance turns `TestNoFieldHoldsInsurance` red, by design.
- **The owner.** The four rulings, in the owner-queue file.

## Dev Agent Record

### Agent Model Used

Claude Opus 5.6 (`claude-opus-5-6`), 25 December 2026, in an unattended session on `story/3-5-develop`. Two read-only reviewers on the cheaper model made the one validation round.

### Debug Log References

**What the preconditions found.**

- **P1.** Story 3.2 is on `main` as 351af78 (#28), with `Writer.Save` in `server/app/write.go`. The names of fact 1 that differ: the console's store of unsaved edits is `unsaved.svelte.ts`, not `unsaved.ts`, and the read's keys are held by `TestTheReadAnswersTheTabsKeys`, not by `TestARefusalCarriesItsFindings`.
- **P2.** Story 3.4 is not on `main`, so this story adds the reader for each path, the snapshot check and the served holder itself.
- **P3.** Story 3.1's Group S is not merged: `server/cmd/lexiconcheck` holds `TestTheTreesPackAwaitsItsSignature`. Every save on a running instance answers 503, and the walk handed in the prepared lists.
- **P4.** Newest migration 0005, 19 seam assertions, 14 required checks. After: 0006, 19 and 14, with no route added.
- **P5.** The branch was clean and both gates exited 0. Postgres 17.11 here (CI and the deploy check run 18), Node 24.13.0, a Docker engine running.
- **P6.** No word of the acceptance text differs from this file's; the heading is at epics:864.

**The mutation table (task G1).** One script in a scratch worktree at a55e8b6: each edit made, its packages tested, the red tests skipped, the packages tested again, the files restored, `git status` clean at the end. All 27 rows (1 to 26, and 9b) went red in every test they name; the 26 that have a (b) went green in it (row 22 is an exploration). Row 27 came from the validation round: its test was run red against the unmended reader, then green.

| Rows | (a) went red in |
|---|---|
| 4, 5, 7, 8, 10, 13, 14, 16, 19, 20, 21, 23, 24, 25 | exactly the tests named |
| 1, 2 | and `TestASwitchChecksUnderTheNewProfile`, `TestTheChecksRecordNamesWhatRan` |
| 3, 12 | and `TestASwitchChecksUnderTheNewProfile`, `TestAnUnchangedSaveStoresNothing` |
| 6 | and `TestASwitchFailsOnAFileNoKindOwns` |
| 9, 9b, 11, 17 | and the other `app` tests that choose a profile; 11 and 17 also turn `core`'s form tests red |
| 15 | and `TestAnUnreadableProfileIsNotTeaching` |
| 18 | and `TestASnapshotSpansBothTables` |
| 22 | the isolation gate (exit 4), `TestARunRevokesEveryGrantItDoesNotMake`, `TestTheGrantsAreExactlyTheMatrix`, and every test that saves as the console role |
| 26 | and `TestADraftSaveLeavesTheServedStylesheet` |

**The local checks (task G2),** on edf29cd, which holds `main` at 65f48a5. `gofmt -l .` empty; `go build ./...`, `go vet ./...` and `go vet -tags egressplant ./cmd/instance` exit 0; `go test -race -count=1 ./...` with `INSTANCE_REQUIRE_DB=1`, all 35 packages; the seam check, 19 of 19; the schema gate, 24 tables and 124 columns; the isolation gate, "grants as expected"; the protocol check; `packsign verify`; the pack job's named tests and its canary; the web type check with no warning and the build equal to the committed copy. The deploy check, from a clean scratch worktree at the same commit: "deploy check passed: migrated, ready, console served, nothing reached outside; planted calls caught: 3 of 3".

**The walk (task G3).** Headless Chrome on `localhost`, a scratch command mounting the real routes, the prepared lists compiled, a stand-in door and passkey call. Made twice, the second time after the validation round's mend.

| Step | What was seen |
|---|---|
| No profile chosen | no radio set, the sentence that none is chosen, no position group; saving so answers "Choose teaching or wellbeing." |
| The course sentence as the tagline, a second in the statement | both saved |
| Wellbeing chosen | refused, both passages, under "Tagline" (CCR-11) and "Intended-purpose statement" (CCR-09); the choice stayed on screen; after a reload the same revision and no profile |
| Both mended, wellbeing again | saved; "Course position" appeared, set to Hidden |
| Shown | saved and read back; choosing wellbeing again kept it and made no revision |
| The course sentence in the tagline | refused, CCR-11 |
| Back to teaching | saved, the group gone, the sentence saves |
| Two tabs on one parent | the older one is told the draft changed, keeps its choice, and its next save goes through |
| The position saved from a page older than a switch to teaching | the group goes, and the profile group says "This choice belongs to the wellbeing profile only." |
| Keyboard alone | Tab, arrows, Space and Enter, with a visible ring |
| 390 pixels wide | no overflow |
| The session ended, then a sign-in | the choice kept, and saved |
| The browser's console | the network lines for 404 (favicon), 401, 409 and 422; no policy violation |

The command, its database and its roles are deleted, and none is in the tree.

**The validation round.** One, on 25 December 2026, by two independent agents over 029aa20: one on `core`, `app` and `storage`, one on the console, the served holder and the insurance test. Neither found anything wrong against this file; between them, four minor points.

- *Mended:* `ParseBusiness` took a file with more after it when the next byte closed a bracket, so a switch could pass a file it had not read whole (Story 3.2's reader; row 27).
- *Mended:* a course position saved from a page older than a switch to teaching lost its answer with its group.
- *Deferred:* `content_file` takes a path under `configuration/` (`deferred-work.md`). No code writes one.
- *Dismissed:* a refused switch's whole list is part of the profile group's description, which a screen reader may read again. Every field of the tab is built so, and the list is what the operator returns to mend.

**No independent agent re-checked the two mends.** Each was run by the session: the first by its test and the race suite, the second by the walk.

### Completion Notes List

- **AC 1.** The profile is `configuration/profile.json` in `configuration_file`, written by the one write path as a revision whose `change_kind` is `configuration`. Migration 0006 holds the table's path and hash.
- **AC 2.** Every save is checked under the head draft's profile, and under teaching while none is chosen. A switch reads every file of the head under the new profile and is refused with every failing passage, uncut, storing nothing.
- **AC 3.** The planted course sentence is refused in the tagline (CCR-11) and in the statement (CCR-09) under wellbeing. The plant in a unit is Story 7.1's (delegated ruling 2).
- **AC 4.** The choice is stored as `hidden` or `shown` under wellbeing only, starts at `hidden`, and is dropped on leaving.
- **AC 5.** `app.Served` holds the served snapshot's colours and profile together, and `Profile()` answers that there is none until Story 3.4 sets one. Nothing serves a profile yet.
- **AC 6.** `TestNoFieldHoldsInsurance` reads the names of the server, the schema, the pack, the clients, the build and the workflow. Its limit is its three words.
- **Not verified:** anything on a deployed instance, which refuses every save until the pack is signed (Group S), and a screen reader, which was not run.
- **No ruling was taken in development,** and no governing document was changed.
- **The skill's closing step** offers a review as a task of its own; that tool is not in this session, and the runner starts the review.

### File List

**Added**

- `server/app/profile_test.go`
- `server/cmd/instance/insurance_test.go`
- `server/core/profile.go`
- `server/core/profile_test.go`
- `server/core/snapshot.go`
- `server/core/snapshot_test.go`
- `server/storage/schema/sql/0006_configuration_vocabulary.sql`
- `server/transport/web/static/assets/app-8IcA3YE-.js`
- `server/transport/web/static/assets/console-DleuzN6M.js`
- `server/transport/web/static/assets/console-IoOHgcH_.css`
- `server/transport/web/static/assets/disclose-version-B0z2yFYT.js`
- `server/transport/web/static/assets/embed-CBVDqTf0.js`
- `server/transport/web/static/assets/legacy-BeD2BrcK.js`

**Changed**

- `_bmad-output/implementation-artifacts/3-5-choose-the-profile.md`
- `_bmad-output/implementation-artifacts/deferred-work.md`
- `_bmad-output/implementation-artifacts/owner-queue/3-5-choose-the-profile.md`
- `_bmad-output/implementation-artifacts/sprint-status.yaml`
- `server/app/business.go`
- `server/app/served.go`
- `server/app/write.go`
- `server/app/write_test.go`
- `server/cmd/instance/business_test.go`
- `server/cmd/instance/console.go`
- `server/cmd/instance/main.go`
- `server/core/brandimage.go`
- `server/core/business.go`
- `server/core/kinds.go`
- `server/core/kinds_test.go`
- `server/core/manifest.go`
- `server/core/shape.go`
- `server/storage/console/revision.go`
- `server/storage/console/revision_test.go`
- `server/storage/isolationgate/isolationgate.go`
- `server/storage/isolationgate/revision_test.go`
- `server/storage/migrate/migrate.go`
- `server/storage/migrate/migrate_test.go`
- `server/storage/schema/pins_test.go`
- `server/storage/schema/revision_test.go`
- `server/storage/schema/schema_test.go`
- `server/storage/schema/version_test.go`
- `server/transport/console/business_test.go`
- `server/transport/console/console.go`
- `server/transport/theme.go`
- `server/transport/theme_test.go`
- `server/transport/web/static/app/index.html`
- `server/transport/web/static/console/index.html`
- `server/transport/web/static/embed/index.html`
- `web/console/Business.svelte`
- `web/console/Refusal.svelte`
- `web/console/api.ts`
- `web/console/copy.json`
- `web/console/unsaved.svelte.ts`

**Removed**

- `server/transport/web/static/assets/app-B3uPmOUI.js`
- `server/transport/web/static/assets/console-CoFVRSsV.js`
- `server/transport/web/static/assets/console-DUgQosez.css`
- `server/transport/web/static/assets/disclose-version-YOOgXBZv.js`
- `server/transport/web/static/assets/embed-DLukifkQ.js`
- `server/transport/web/static/assets/legacy-Bbrfjz0z.js`

### Code Review Record

**Model and session.** Claude Fable 5.1 (`claude-fable-5-1`), 25 December 2026, one unattended session on `story/3-5-develop`, the development's branch, against pull request #35 before its merge. `main` had not moved since the development's last merge of it (c6d264d).

**Run by the review itself, not taken from the record.** `gofmt -l .` (nothing), `go build ./...`, `go vet ./...` and `go vet -tags egressplant ./cmd/instance`; `go test -race -count=1 ./...` with `INSTANCE_REQUIRE_DB=1` against a local Postgres (35 packages ok) before the patches, and the patched packages after them; the web's `npm ci`, `npm run check` (no error, no warning) and `npm run build`, after which `git status` over `server/transport/web/static` was clean, so the committed site equals a fresh build; the seam check (19 of 19); the protocol check; the schema gate (24 tables, 124 columns) and the isolation gate ("grants as expected") against the local database; the pack job's canary and its eight named tests, and `packsign verify` over the tree's pack; denyscan and the boundary gate over the tree and with `-history HEAD -exclude origin/main`, before and after each commit; the deploy check from a clean scratch worktree at the patch commit ("deploy check passed: migrated, ready, console served, nothing reached outside; planted calls caught: 3 of 3"). The owner-queue file was read against the story: the four rulings are there, no act and no changeset was taken in development, and the two tests waiting each need the owner's deployed instance or a person at a screen reader.

**After the merge of `main` that followed the first green run:** Story 5.6 (#31) landed meanwhile and moved the voice service from `tts/` to `voice/`, so `TestNoFieldHoldsInsurance` failed in CI and locally with "the scan read nothing of tts/", its own guard against a group that reads nothing. The test reads `voice/` in that group now (decision 10 names the tree's directories, and the tree wins); the whole suite was run again on the merged tree before the push.

**The three reviewers,** in parallel, once, as `.autopilot/rounds-review` records: the Blind Hunter (8 findings), the Edge Case Hunter (4) and the Acceptance Auditor (3, none of them a behaviour the story requires and the code lacks; it read every decision, every row of the tests table, the Change Log's departures and the copy strings word for word). What became of each is under "Review Findings". No second round: the first found nothing outright wrong, and the owner's instruction allows the second only then.

**The mutation table (instruction 7), by one script in a scratch worktree at 89fc4ec,** each row's edit applied, the named tests run, the files restored byte for byte and `git status` clean at the end: 19 runs. The review's four rows (28 to 31) and fifteen of the developer's: every fifth (5, 10, 15, 20, 25) and every row that guards a refusal, a gate or the floor (1, 2, 3, 4, 7, 13, 18, 21, 22, 27). Every run went red in exactly the tests its row names; the script's first edit for row 15 left a variable unused and did not compile, and the corrected edit went red. The thirteen rows not run (6, 8, 9, 9b, 11, 12, 14, 16, 17, 19, 23, 24, 26) stand on the developer's record.

**The walk was not made again.** The owner's instruction has the review repeat the simulated runs of a story that touches `ios/` or `android/`; this story touches neither. The review's patches touch no line the console runs, the fresh web build equals the committed copy, and the three reviewers read the tab's code; the development's walk stands on its record, and the owner-queue file's first test waiting is the same walk on the deployed instance.

**Counts.** Findings: 15 raw from the three reviewers, 15 after merging; 1 taken as a review ruling; 2 patched, each with a test and a mutation row; 4 deferred (1 of them the ruling's); 9 dismissed. Mutation rows: 32 in the table, 19 run by the review, 19 red. Validation rounds: one, the three reviewers in parallel; no second round. **No independent agent re-read the review's two patches or its records;** their tests, the mutation rows 30 and 31 and the race suite of their packages did.

**What the review leaves as it found it.** Every save on a running instance answers 503 until the pack is signed and Story 3.1's Group S merges; nothing serves a profile until Story 3.4 calls `Served.Set`. An operator who leaves wellbeing and comes back finds the course position hidden (decision 2). A switch is refused for any stored passage that fails under the chosen profile, a stale colour pair included (decision 4). The four items marked deferred under "Review Findings".

**The pull request.** Merged by the review by squash once every CI job on its head had succeeded, as the owner's standing instructions have it; `gh pr view 35 --json state,mergeCommit` gives the squash commit.

### Change Log

- 24 December 2026: created by an unattended session under the owner's standing instructions of that day, against d18be6b. Four rulings listed for the owner's read and each taken under delegation; no changeset; the owner-queue file started. Status ready-for-dev.
- 25 December 2026: developed by an unattended session on `story/3-5-develop`. Status review. Where the tree or the code differs from this file:
  - `unsaved.ts` is `unsaved.svelte.ts`, and the read's thirteen keys are held by `TestTheReadAnswersTheTabsKeys` (P1).
  - The switch's re-check leaves out the profile file it replaces, which is read strictly at the head step, so the record has the kind `profile` once (decision 4).
  - The store gains `Files`, which reads one revision's bodies from both tables; `ChecksRecord` takes the runs; `Served.Set` takes a pointer, nil for no profile, since `transport` may not import `core`; `routes` takes the holder (decisions 4, 6 and 8).
  - The profile group stands first in the tab, and says which profile the draft has in one copy row beyond decision 9's, `console.business.profile.stored`. Choosing the stored profile again keeps the course position. Saving a profile lets go of an unsaved position choice (decision 9).
  - The insurance test also reads `protocol/`, the names in Android's `strings.xml`, and files not yet tracked (decision 10).
  - One test beyond the list, `TestASwitchFailsOnAFileNoKindOwns`, and six mutation rows, 9b and 23 to 27.
  - Story 3.2's `ParseBusiness` now refuses anything after the file, from the validation round.
- 25 December 2026: reviewed by an unattended session on Fable 5.1 on `story/3-5-develop`, against pull request #35. Status done. Two patches, each with a test and a mutation row (rows 30 and 31): the store refuses a path met in both file tables, and the insurance scan reads a mixed-case name; two mutation rows for tests that had none (28 and 29); one review ruling (a stored profile file that does not read stays a store failure, the mend road owed to the story that next changes the form); four deferrals in `deferred-work.md`; the owner-queue file gains the ruling as item 5. After Story 5.6's merge the voice service is `voice/` and not `tts/`, and the insurance test reads `voice/` in its place (decision 10). The pull request merged by the review.
