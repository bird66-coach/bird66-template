---
baseline_commit: 5056d8a
---

# Story 4.5: The front door: disclosure, terms, adults only, suitability

Status: done

<!-- Created 25 December 2026 by bmad-create-story, in an unattended session, against 5056d8a, which is `main` after Story 4.4's create step (#29). Every cite is against 5056d8a unless it names the archive, which is read at its own `main`, 855e1b3.

Read by the session itself, with no extraction agents: this story's block in epics.md and the later stories that use what it leaves (4.6 to 4.8, 5.2, 5.9 to 5.11, 8.2, 8.4, 8.5, 9.3, 11.5, 12.5); the spine's AD-9, AD-10, AD-20, AD-24 and its conventions; M2, M11, the table of tabs and the sheet in the UX contract; the archived PRD's FR-18, FR-35, FR-49, FR-54, D-2, G-7 and Appendix C; the requirements' own rows; the files of Stories 3.2, 3.4, 3.5, 3.8 and 4.1 to 4.4 where they touch this one; the lines of deferred-work.md that name it; the migrations, the grants in their three places, the isolation gate, the seam check, the logger, `config` and the lexicon check's core.

Tried in a scratch export of 5056d8a, against a real Postgres:
- **The migration and the grants of decision 6,** with `storage`'s and `cmd`'s tests. What failed is what decision 6 and fact 11 name; with those changed, the isolation gate and its command passed. The schema package's lists and pin were seen red and not rewritten.
- **The store's statements of decision 4 but `PseudonymOf`,** as the identity role: a member with an address, one with a host link, one with neither, one who is gone, a consent pseudonym used twice; reads and changes the role must not have, each refused; both chains verified; the index used. The seam check passed them and refused two planted statements without a member.
- **The two logs' order,** with 200 made-up members, eight at once: ruling 1.
- **Every word this story ships,** under the lists prepared for signing, in both profiles: the 45 copy rows, the three fixed texts and the three drafts, with no finding beside a planted claim that was found. The sentences of fact 7 and ruling 2.
- **The changeset's three edits,** with its counts and `core`'s tests.

Not tried: the use case in `app`, the routes, the write path's fields, `PseudonymOf`, the screens, and anything on Railway.

Validation: one round, three independent agents on the cheaper model, about 465 items: the quotes, cites and counts, with the acceptance text by script (about 185); the claims about sibling stories and code (about 160); the agreement of the parts (121). 41 distinct faults: 12 outright wrong, the rest gaps or imprecise. The worst: an existing member could have been shown, and have accepted, terms without the intended-purpose statement above them; the page could not have known how many steps were left; three mutation rows would have stayed green; the new log messages would have been dropped in silence; the reader that Story 5.2 waits for was left to nobody; ruling 6 asked of Story 8.4 what its text forbids. All are answered here. No second round was run. **Not re-checked by any independent agent:** those fixes, among them the count in the sheet's answer, when the front door is closed (decision 7), `PseudonymOf`, the notice's written words, the buttons' table, and mutation rows 25, 29 and 33 to 36. The agents did not repeat the database trials, and the prototypes are not in the tree. -->

**This file names no other business and not the owner** (D-15; CCR-59).

**How this file cites.** `epics:N`, `spine:N`, `prd:N`, `ux:N`, `design:N`, `0002:N` and `dw:N` mean what Story 3.2's file says they mean. "4.2's decision 8" is a numbered decision of Story 4.2's file. The line numbers move: read a cite by its quoted text first.

**Six words.** The *front door* is what a member passes before a first session. A *sheet* is one step of it on the screen. A *press* is the member's yes to one sheet. A *run* is one member's way through the sheets, from the first press to the last, held in memory. The *documents* are the member terms, the privacy notice and the suitability statement, which the operator writes. A *draft default* is the text the scaffold ships in place of a document nobody has written yet.

## Rulings taken under delegation — 25 December 2026

The owner's standing instructions of 24 December 2026 say that no session waits on a question. Seven questions were the owner's. Each is set out under "For the owner's read" with every option's cost; here each is taken. **Read 1 and 2 first.**

**Delegated ruling 1: the two logs can be matched while a deleted member's consent is kept.** Options: A, write both records as the text asks, and give the finding to Story 8.4 and to counsel; B, write no `terms` event; C, write the consent records later, in a shuffled batch.
- **Taken: A.** **Why:** the acceptance text asks for each record, and CCR-08 for a "recorded terms-acceptance event". B does not close the gap, and C risks losing the proof of acceptance, which is the reason for the record.

**Delegated ruling 2: the suitability statement and the listed words.** Options: A, it is checked like all the operator's copy, so it cannot name a health condition or say "not therapy"; B, it gets a reading of its own that lets it name what the service is not for.
- **Taken: A.** **Why:** the lists and their rules are the owner's own rulings, and a wider reading for one document is a change to them. A statement can be written without the words (tried).

**Delegated ruling 3: a changed suitability statement.** Options: A, every member attests again before their next session; B, only a changed terms version asks again.
- **Taken: A.** **Why:** an attestation that no listed limitation applies says nothing of a limitation added later (CCR-26).

**Delegated ruling 4: the adults-only sheet has no record of its own.** Options: A, no event; the server's order proves it was passed; B, a changeset that adds an event type to Appendix C.
- **Taken: A.** **Why:** Appendix C lists no such event (prd:1318), and Story 4.6 puts the age band on this sheet and stores it. That is its record.

**Delegated ruling 5: what a member who declines leaves behind.** Options: A, the sign-in stays; B, the member's row is deleted when they decline.
- **Taken: A.** **Why:** the stop screen says "You can come back to this whenever you like." Deletion is Story 8.4's, with a role of its own.

**Delegated ruling 6: from when the retention period runs.** Options: A, from the acceptance; B, from the deletion of the account.
- **Taken: A.** **Why:** the text has the key "written to the consent key table with a retention date", so the date is known when it is written.

**Delegated ruling 7: one story or two.** Options: A, one; B, the console's documents first and the sheets after.
- **Taken: A.** **Why:** the first half alone shows a member nothing, and the second cannot be tried without the first.

## Rulings taken under delegation at the code review — 25 December 2026

The code review met four questions the skill would have put to the owner, and one of its own steps asked a fifth. Each is taken as the standing instructions say. In the first four the build stays as it is, so none has a patch; each has its cost here and its line in the owner-queue file.

**Review ruling 1: the sign-in role may append any event, not only the front door's.** Decision 6 gives the identity role EXECUTE on `append_event_log`, the one append function every event-writing role holds. That function takes any event type and any pseudonym, so code on the identity role's pool could append a session's or another member's event as well as the three it needs. Options: A, leave it, as AD-10's last rule has it ("Every role that writes an event holds EXECUTE on the event-log append function only"); B, a definer function of the front door's own that takes the three words alone, with the grant moved to it.
- **Taken: A.** **Why:** the changeset the build applied words the grant after AD-10's own rule, and the conversation and console roles hold the same function in the same way. B is a change to that rule for one role, which is a changeset and a migration, and nothing in this story is unsafe to build on without it. **Cost:** the identity role is the one a stranger's request reaches first, and what it could write into the event log is wider than what it does write. The store's statements take the pseudonym from the member's own row and name the three words alone; nothing but those statements holds the role to them. A line in `deferred-work.md` carries B to whichever story next changes the logs' functions.

**Review ruling 2: a decline that lands while the last sheet's write is with the database.** A member who presses "Continue" on the suitability sheet in one tab and "Not now" in another within the same moment is answered 204 for the decline, sees the stop screen, and is recorded as having attested: the press was first, and a log only grows. Options: A, leave it, as the development recorded it; B, hold a decline until the press in hand has answered, and then answer that the front door was passed.
- **Taken: A.** **Why:** the member did press, with the box ticked, and the record says what they did first. B changes only what the second tab shows. **Cost:** one screen that says "You can come back to this whenever you like" to a member who has in fact passed. A reload shows them signed in.

**Review ruling 3: the Overview has no "New members" row where the instance runs no app.** Decision 10 lists both rows without a condition; the development left the second out when `INSTANCE_APP_ORIGIN` is not set. Options: A, leave it out there; B, show it, with the six parts.
- **Taken: A.** **Why:** with no app nobody can sign up whatever is published, and a row that named six things to do would send the operator after the wrong one. The retention row is shown in both cases. **Cost:** an operator with no app sees "not set: no new member can sign up" and no list of the rest until the app has an address.

**Review ruling 4: `DRAFT` is refused as a word of its own.** Decision 10 says "the text holds the word `DRAFT` in capitals". The build refuses it only with no letter on either side, so "OVERDRAFT" and "DRAFTS" may stand. Options: A, as built; B, any run of the five capitals.
- **Taken: A.** **Why:** the rule is there to stop the scaffold's own drafts, each of which begins with the word alone and holds brackets besides; B would refuse a bank's terms for a word that has nothing to do with a draft. **Cost:** a text headed "DRAFTS" is taken.

**Review ruling 5: the review was not split, though the change is over 3,000 lines.** The skill offers to review a large change in groups. Options: A, one review of the whole; B, a review for each group of files.
- **Taken: A.** **Why:** the reviewers run once (instruction 7), and the faults worth finding here lie between the groups: the store against the use case, the routes against the page. **Cost:** each reviewer read about 6,000 lines of diff, with the built files and the planning notes left out.

## For the owner's read

**Already settled by the record, so not put.**
- **The order of the sheets** is the PRD's (prd:95; ux:47-55), and the first of them says that the voice is synthetic.
- **The retention period has no default** and counsel sets it (D-2; G-7).
- **The scaffold does not write the documents for the operator** (FR-49, prd:513). It ships drafts with gaps to fill.
- **The disclosure and the adults-only words are not the operator's.** They are floor (FR-35), so they are the scaffold's own text.
- **The passkey offer comes before the first sheet** (4.3's decision 9). This story leaves it there.

**Ruling 1: matching the logs** (AC 3). D-2 has the logs unlinked at deletion and the consent record kept linked for a period. Each acceptance writes one row in each log in one transaction, so the two run in the same order. In a trial with 200 made-up members, eight at a time, the consent rows and the `terms` events were put side by side by order alone: **all 200 matched**. So until the consent key is destroyed, somebody who can read the whole database can go from a deleted member's address to their pseudonym, and from there to their events and safety events.
- **Option A (recommended).** **Cost:** D-2's promise that a deleted member's logs "can no longer be linked to anyone" holds against the app, the console and every serving role but the export's. It does not hold against somebody with the whole database until the period ends. Counsel should know it when setting the period, and the privacy notice should not promise more.
- **Option B.** **Cost:** the session's gate would have to read consent instead of events. The time still gives the match on a quiet instance, since the other sheets are recorded seconds before and after; with eight at once it gave 4 of 200.
- **Option C.** **Cost:** a crash before the batch loses the proof that somebody accepted. A changeset, since the text has the record made at the step.

**Ruling 2: the suitability statement's words** (AC 7, AC 8).
- **Option A (recommended).** **Cost:** "Do not use this if you have been told you have psychosis" is refused under CCR-24, and "this is not therapy" under CCR-10. The operator writes "not health care" and "care from a health professional" instead. A risk assessment that names a condition cannot be quoted, which may leave the statement less plain than it should be for the people it is meant to protect.
- **Option B.** **Cost:** a change to the ruled lists' reading, with the risk that a claim about a condition slips in under the form of a limit.

**Ruling 3: attesting again** (AC 7).
- **Option A (recommended).** **Cost:** correcting a comma asks every member again.
- **Option B.** **Cost:** a member goes on under an attestation that never covered the new limit.

**Ruling 4: the adults-only sheet** (AC 6).
- **Option A (recommended).** **Cost:** until Story 4.6 is built, the only trace is that an attestation exists, which the server never takes before this sheet.
- **Option B.** **Cost:** a changeset to Appendix C and the schedule, for a sheet that gains its own record one story later.

**Ruling 5: after a decline** (AC 9).
- **Option A (recommended).** **Cost:** the instance holds the address, or the platform's link, of somebody who said no, until they ask for deletion, and until Story 8.4 is built nobody can grant that in the app. What they had accepted before they stopped stays recorded, since the logs only grow.
- **Option B.** **Cost:** the identity role would need DELETE on members; one wrong press loses an account.

**Ruling 6: the period's start** (AC 4).
- **Option A (recommended).** **Cost:** Story 8.4's job destroys each key at its date, whether or not the person is still a member. While they are one, their `terms` events still show the acceptance, through their own row. If they delete their account after the date, no proof of it is left at all. A changed period changes new keys only.
- **Option B.** **Cost:** the deletion role would need UPDATE on the key, and a member who never deletes would have a key with no date, which the column does not allow (0002:57).

**Ruling 7: the size.**
- **Option A (recommended).** **Cost:** one large pull request.
- **Option B.** **Cost:** a split of the epic's text, with a tab whose documents go nowhere in between.

## What the tree holds that the acceptance text assumes

1. *(Corrected at development: all of them are on `main` at c694e26, from which the branch was cut, and every name below was found there.)* **The stories before this one are designed and not built.** At 5056d8a Stories 3.2, 3.4 to 3.8 and 4.1 to 4.4 are `ready-for-dev`. This story stands on `app.Writer.Save`, its table of fields and its refusals (3.2); the path table, the strict readers and `CheckSnapshot` (3.5); `Served.Current()` (3.4) and `Served.Profile()` (3.5); `core.PrivacyOptions`, the unknown-variable rule and the floor table (3.8); `storage/member`, the member guard, the state route, the verify table, `identity.Limiter` and `web/app` (4.2); the offer (4.3); `CreateLinked` and `host_link` with its grants (4.4). **Each of those names is to be read again on the merged tree before Group A** (task P1).
2. **The consent tables stand bare.** `consent_key` has a key and no CHECK (0002:52-59). `append_consent_record` exists and the identity role may run it (`server/storage/migrate/migrate.go:431`). Nothing calls it but tests and the isolation gate's own check. The first writer brings the vocabulary and the CHECKs (dw:246, dw:269).
3. **The identity role can neither write nor read an event.** AD-10 gives it consent records and keys "at sign-up and the front door" (spine:142) and no events, though the front door is where the member's events begin (spine:134). The changeset has both (dw:262).
4. **The event log and the consent log run in the same order.** Tried: ruling 1.
5. **Appendix C has no event for the adults-only sheet** (prd:1318). Ruling 4.
6. **No console tab holds the documents.** The schedule has them as content (prd:1329) and the contract's table of tabs does not name them (ux:155-168). The changeset puts them on Business.
7. **The lists know no denial for a profession or a condition.** Tried with the lists prepared for signing: "This is not therapy and the AI is not a doctor." is refused twice under CCR-10. "This is not health care and the AI is not a health professional." passes. A running instance refuses every save until the pack is signed again (3.2's Ruling 12), since the signed lists do not compile (`pack/lexicon.json:475`, an empty rule).
8. **The variable is optional when the instance starts** (dw:162): sign-up is refused until it is set, and the instance runs. 3.8's decision 14 refuses a variable it does not know, so this one joins the table.
9. **The sheet's ground is a fixed colour** (design:118), so an operator's own light ground would not reach it. 3.2 left the change to this story (3-2:677). The changeset has it.
10. **The address is taken before any notice is shown.** The sign-in screen asks for it, and the front door comes after. Decision 11.
11. **One test helper and one gate write values the new lists refuse.** `'voice'` and `'processing'` in `server/storage/isolationgate/logs_test.go:152` and `:158`, and `'gate_check'` as a consent kind in `server/storage/isolationgate/isolationgate.go:1225`. With `'audio'` and `'member_terms'` in their place the whole of `storage/isolationgate` and `cmd/isolationgate` passed.
12. **A log only grows.** Whatever a signed-in member can append, they can append for ever, so the presses need a limit.

## Story

As a member,
I want to be told plainly what I am talking to, and to accept the terms and confirm I am suitable, before anything else happens,
So that I start with a clear picture, and the operator has a record that I did.

## Acceptance Criteria

Word for word from epics.md, numbered here.

1. **Given** a signed-in member who has not completed the front door
   **When** they open the app
   **Then** the front door runs as cream sheets over the dimmed session screen, in the PRD's order, each recording its event before the next shows (UX-DR7; FR-54)
2. **And** step 1 shows the AI disclosure in text, including that the voice is synthetic, and a `disclosure` event is recorded with modality `text` and its version; the audio slot is present and filled in Epic 5 (FR-18; CCR-01, CCR-06)
3. **And** step 2 records member-terms acceptance with version and time as a consent record under the consent pseudonym, whose key is written to the consent key table with a retention date (FR-54; CCR-08; D-2)
4. **And** the consent retention period is an environment variable read by `config.Load`, with no default in the tree; member sign-up is refused until it is set, and the console shows it read-only, labelled "provisional — counsel sets this period (G-7)" (D-2; AD-20)
5. **And** rows for switching off disclosure, member terms and the suitability attestation are added to the floor switch-off table (FR-35)
6. **And** step 3 shows the adults-only and minor-suitability statement (CCR-07); the age questions on that sheet are Story 4.6's
7. **And** step 4 shows the suitability statement, derived from the operator's risk assessment, and records the member's attestation that no listed limitation applies (FR-54; CCR-26)
8. **And** the operator edits the member terms, privacy notice and suitability statement as content in the console, checked and revisioned; the scaffold ships a DRAFT default for each (Appendix C, Content)
9. **And** declining any step shows the quiet stop screen, records nothing further and leaves no partial state (EXPERIENCE.md M2)
10. **And** when the operator publishes a new member-terms version, a member who accepted an earlier version must accept the new one before their next session

**How each is read here.**
- **AC 1.** The session screen is Story 5.9's. Until then the ground behind the sheet is the theme's dark one, empty.
- **AC 2.** "The audio slot is present" is a field in the server's answer, always `null` here, and a place in the sheet that shows nothing while it is.
- **AC 3.** The step writes the `terms` event too: Appendix C has it, and Story 4.8's gate reads events. The two are one transaction.
- **AC 4.** "Sign-up" is the making of a member's row, by code or by link. A member who already has one can sign in.
- **AC 6.** The sheet records nothing of its own (ruling 4).
- **AC 7.** "Derived from the operator's risk assessment" is the operator's to do. The scaffold cannot check it; the draft says so, and the draft cannot be published.
- **AC 8.** "Ships a DRAFT default" is a text the operator sees in the field and starts from. No member ever sees one.
- **AC 9.** What earlier sheets recorded stays, because the logs only grow. "No partial state" is that nothing later counts it: the member starts at the first sheet they were asked for.
- **AC 10.** "Before their next session" is asked when the app is opened, here, and by Story 4.8's gate at session start.

## The design, as this story leaves it

```text
docs/decisions/CHANGESET-front-door-events-and-documents-2026-12-25.md   APPLIED at A0
server/core/
  frontdoor.go                      NEW: the four steps, what is left of them, the versions, the three fixed texts
  documents/*.txt                   NEW: the three draft defaults, embedded
  kinds, paths, readers             three kinds, three paths
server/config/config.go             gains INSTANCE_CONSENT_RETENTION_DAYS
server/app/
  frontdoor.go                      NEW: the runs, the presses, whether sign-up is open
  the table of fields; Served       three fields; the documents of the served snapshot
server/storage/
  member/                           four functions
  schema/sql/<next>_front_door.sql  NEW
  migrate/migrate.go                three grants; the same in isolationgate and in migrate_test
server/identity/member/             asks whether sign-up is open before a row is made
server/transport/member/            four routes; one field in the state's answer
server/transport/console/           three fields in Business; two rows in the Overview
server/cmd/instance/                wiring; three rows in the floor table; the logger's two lists
.github/workflows/ci.yml            the floor job names the new subtests
server/cmd/lexiconcheck/            six sources
web/app/                            FrontDoor.svelte, Sheet.svelte, Stopped.svelte, App.svelte, Door.svelte, copy.json
web/console/                        Business.svelte, Overview.svelte, api.ts, copy.json
docs/setup-guide.md, README.md      the variable; one section
```

### Decisions

1. **The steps are one pure function in `core`.** The four steps, in order: `disclosure`, `terms`, `adults_only`, `suitability`. `FrontDoorNext(recorded, passed, current) (Step, bool)` takes the newest recorded version of each event, the presses of the run in hand, and the current versions, and gives the first step that is left, or none.
   - **A member with no `attestation` event has never finished.** For them only the run in hand counts, so a member who stopped after the terms starts at the disclosure again.
   - **A member who has finished once** is asked for the terms if the newest `terms` version is not the current one, and for the suitability sheet if the newest `attestation` version is not (AC 10; ruling 3). The disclosure is not asked again: every session shows it (FR-18).
   - A version that changes while a run is in hand puts that sheet back.
   - Stories 4.6 to 4.8 add their steps to the same list.
   - **Rejected: a "front door done" column on the member.** It would be a second record beside the events, and Appendix C has no such field.
   - **Cost:** until 4.8, "finished" hangs on the attestation being the last event. 4.8 replaces that rule with its own.

2. **A version is the SHA-256 of the text, in hex.** 64 characters, which fits the logs' bound exactly. `core.TextVersion(parts ...string)` hashes each part behind its length, so that no two sets of parts can run into each other.
   - The disclosure: its heading and body. The adults-only sheet: its heading and body, compared at the press and recorded nowhere. The attestation: the suitability statement. **The terms: the intended-purpose statement and the member terms together,** since the sheet shows the first word for word above the second (CCR-09).
   - The sheet and the console show the first twelve characters.
   - **Rejected: a number the operator types.** It can be forgotten, and then members who accepted one text are on record for another.
   - **Rejected: the revision's identifier.** Every change of a colour would ask every member again.
   - **Cost:** any changed character asks again. To find the text behind an old version, somebody hashes the old revisions' files.

3. **`app.FrontDoor` runs it.** Built once in `cmd/instance` from the served snapshot, the store, the retention period, the clock, a function that makes an identifier, and a function that counts a press and says whether it is within the limit. The last two come from `identity` through `cmd`, since `app` may not import `identity`.
   - **A run** is in memory, by member: the steps passed and with which versions, for one hour after the last press; at most 10,000 at once. It is made, and takes its place among the 10,000, when the first press has passed the checks before the write, and goes again if that write fails. The last sheet, a decline, the hour or a restart ends it (AD-24).
   - **The count on the screen** comes from it: `total` is the steps passed in this run and the steps left, `number` is the steps passed and one. A member with one new sheet sees "Step 1 of 1", and one whose run has ended starts at 1 again.
   - **A press carries the version the member was shown.** If it is not the current one, or the step is not the next, nothing is recorded and the answer is `front_door_moved`; the page reads again and shows what is current.
   - **One press at a time for each member:** the run is marked under the lock before the database is asked, and a second press meanwhile is `front_door_moved`. A failed write leaves the run as it was.
   - **At most 40 writes a member in any 24 hours** (fact 12), counted before the write, a failed one included. The adults-only press writes nothing and is not counted.
   - **Rejected: the run in a table.** The schedule has none, and the acceptance text wants no partial state.
   - **Cost:** a restart in the middle sends a member back to the first sheet, with the disclosure and perhaps the terms recorded twice. Forty failed writes lock a member out for a day. The figures are this story's own.

4. **The store's four functions, in `storage/member`,** each taking a `MemberID`, each statement a literal. For the front door the pseudonym never leaves the database: each statement takes it from the member's row.
   - `FrontDoorEvents(ctx, MemberID)`: `SELECT e.event_type, e.version FROM member m CROSS JOIN LATERAL front_door_events(m.pseudonym) e WHERE m.member_id = $1`.
   - `AppendFrontDoorEvent(ctx, MemberID, …)`: `SELECT append_event_log(m.pseudonym, NULL, $2, $3, $4, NULL, NULL) FROM member m WHERE m.member_id = $1`. The disclosure has modality `text`; the attestation has none.
   - `AcceptTerms(ctx, MemberID, consent Pseudonym, version, until)`: one short READ COMMITTED transaction of three statements, in dw:275's order: the key, the event, the consent record. The key's identity comes from the member's row: the login identifier, or, when there is none, the host link's issuer and identifier.
   - **No row touched means the member is gone:** `ErrNoMember`, and nothing is written. A member with neither identity is refused by the CHECK, and the transaction leaves nothing.
   - Tried as the identity role, both kinds of member and each refusal, and the seam check passes all three.
   - **`PseudonymOf(ctx, MemberID) (Pseudonym, error)`** is the reader 4.2 leaves to this story and 5.2's task P2 looks for. Nothing in the front door calls it: `cmd/instance` hands it to 5.2's session start. It was not in the trial.
   - **Rejected: the front door reading the pseudonym into Go first.** A value that is not read cannot be logged.
   - **Cost:** the consent record's statement names no member, only the new consent pseudonym. The seam check lets that pass, so the store's own test holds the three together.

5. **Every acceptance makes a new consent pseudonym and a new key.** Neither is ever changed, so the identity role gets INSERT and no more. `retention_date` is the UTC date of the press plus the period.
   - **Rejected: one key for each member.** A new acceptance would have to move its date, which needs UPDATE, or keep the first date for a later record.
   - **Cost:** a member who accepts five versions has five keys, and Stories 8.2 and 8.4 must find them all, by login identifier or by host pair.

6. **The migration and the grants.** The next free number after the newest on the merged tree. In it:
   - `consent_key_consent_pseudonym_bound`, `^[a-z2-7]{26}$`; `consent_key_one_identity`, either a login identifier alone or a host issuer and host member identifier together.
   - `consent_record_consent_kind_bound` becomes `= ANY (ARRAY['member_terms', 'special_category'])`, the second for Story 4.8. `event_log_modality_bound` becomes `= ANY (ARRAY['text', 'audio'])`. **`event_type` stays open:** other stories bring its words.
   - `front_door_events(p_pseudonym text)`, SQL, STABLE, a definer function with its search path fixed as 0003's are: the newest version of `disclosure`, `terms` and `attestation` for that pseudonym, and no other column. EXECUTE is taken from PUBLIC.
   - The partial index `event_log_front_door` on `(pseudonym, event_type, chain_seq DESC)` for those three types. The planner used it with 3,000 other rows in the log.
   - **Three grants for the identity role,** in the three places together: INSERT on `consent_key`; EXECUTE on `append_event_log` and on `front_door_events`. `member` and `host_link` come from 4.2 and 4.4.
   - **What follows it:** the pin, the version test's name, the shape test's functions, constraints and indexes, the isolation gate's table of functions, and fact 11's three values. The gate's words "the eight functions" are 0003's count (`isolationgate.go:15`, `:772`, `schema_test.go:191`, `read_test.go:133`, `compare_test.go:150`). Stories 3.2, 3.4 and 4.4 add functions before this one, so follow what they made of the words.
   - **Cost:** a new kind of consent needs a migration. One more index, written for those three types only.

7. **The routes, on the app's host.** The first three have the member audience, the fourth the door's.

   | Pattern | Answer |
   |---|---|
   | `GET /v1/front-door` | 200, the next sheet, or `{"status": "passed"}`; the refusals are below |
   | `POST /v1/front-door/pass`, `{"step", "version", "attested"}` | 200, the same shape: what comes next |
   | `POST /v1/front-door/decline`, `{"step"}` | 204, the run is gone, if there was one; 400 `bad_request` for a word that is no step |
   | `GET /v1/privacy-notice` | 200 `{"version", "text"}`, or 404 `not_found` |

   A sheet is `{"status": "sheet", "step", "number", "total", "version", "heading", "body", "purpose", "audio"}`: `heading` for the two fixed texts only, `purpose` for the terms only, `audio` always `null` here. Every answer is `no-store`.

   A press is answered in this order:

   | Outcome | Answer |
   |---|---|
   | The instance is not ready | 503 `not_ready` |
   | The body does not read, or the step is `suitability` and `attested` is not `true` | 400 `bad_request` |
   | The front door is closed (below) | 503 `front_door_closed` |
   | The step is not the next one, the version is not the current one, or another press is in hand | 409 `front_door_moved` |
   | 10,000 runs are live and this would be one more | 503 `busy` |
   | More than 40 in a day | 429 `too_many_requests` |
   | The member's row has gone | 401 `signed_out`, the cookie cleared |
   | The database fails | 503 `unavailable`, and the run is as it was |
   | Recorded | 200, the next sheet or `passed` |

   - **When it is closed.** If nothing is served, or the served snapshot lacks the profile, the intended-purpose statement or one of the three documents, it is closed for everybody: there is nothing to compare with, and no terms may be shown without the statement above them (CCR-09). If only the period is not set, it is closed for a member with something left, and a member with nothing left is `passed`.
   - **The read** answers in the same order, without the press's own rows: `not_ready`, `front_door_closed`, `signed_out`, `unavailable`, or 200. A press in hand does not hold it up.
   - A decline is taken even when the front door is closed.
   - **Cost:** an answer lost after the write shows the next sheet when the page reads again, which is right.

8. **Sign-up is refused until six things are there:** the retention period, and in the served snapshot a profile (3.5's ruling 1), the intended-purpose statement and each of the three documents. `app.FrontDoor.Missing() []string` is the one answer, and decision 7 asks it too. `cmd/instance` hands it to `identity/member`, which may not import `app`.
   - **4.2's verify table gains a row** before the sign-up limit: right, a new address, and sign-up is closed: 503 `sign_up_closed`, the challenge as it was. The same is asked before `CreateLinked`, with the same code (4.4's list for this story). Both show `sign_in.no_sign_up`, on the code step and on 4.4's return page. `ByLogin` and `ByHostIdentity` come first, so an existing member is never refused.
   - **The state's answer gains `"sign_up"`,** so the door can say so before anybody types.
   - The Overview names what is missing (decision 10).
   - **Rejected: refusing the code itself.** It would tell a stranger which addresses are members.
   - **Cost:** somebody new gets a code and learns only after typing it that no account can be made, if they passed over the line on the door.

9. **The variable,** `INSTANCE_CONSENT_RETENTION_DAYS`: a whole number of days from 1 to 36,500, optional, with no fallback. Any other value stops the start, as every malformed variable does. Setting, changing or removing it takes a restart.
   - It joins `config`'s table, the README's and the guide's, each with "counsel sets this period (G-7)" and no suggested figure.
   - **Cost:** a period set too short cannot be repaired for the keys already written. The guide says so.

10. **The console.** On **Business**, after the intended-purpose statement, three multi-line fields, each with its own "save draft", under 3.2's write pattern.
    - **Three fields of the one write path:** `member_terms`, `privacy_notice` and `suitability_statement`, in `member-terms.txt`, `privacy-notice.txt` and `suitability-statement.txt`, in 3.1's text form, as `content_file` rows. Three kinds, each `Operator` true under `ScopeOperator`, with the strict reader 3.5 asks of every path.
    - **Bounds:** 15,000 characters for the terms and for the notice, 4,000 for the statement. Line feeds, and no other control character. The largest, at four bytes a character, fits the console's 64 KiB body.
    - **Two new reason words,** beside those the merged tree has. `still_a_draft`: the text holds the word `DRAFT` in capitals, `[` or `]`. `required`: an empty value, or one with no letter in it. These three fields cannot be cleared.
    - **The readers refuse the same two things,** so that a snapshot made by hand cannot carry a draft to a member.
    - With no stored value the field holds the draft default and the line `console.business.documents.default`. The tab's read gains the three texts, the three defaults, and the draft's version of the terms and of the statement. The notice shows none, since the instance writes a part of it.
    - **Overview:** "Consent retention period": "{n} days" or "not set: no new member can sign up", and in both cases "provisional — counsel sets this period (G-7)". "New members": "can sign up", or "cannot sign up yet:" and what is missing.
    - **Rejected: publishing refused while a document is missing.** An operator could then publish nothing at all before their lawyer had answered.
    - **Cost:** the documents are plain paragraphs, with no headings and no links. A text may use no square bracket. A snapshot can be published that lets nobody in, and only the Overview says why.

11. **The privacy notice** is the operator's text and, below it, a section the instance writes: decision 12's third text, which says that the voice is synthetic (CCR-06), and `core.PrivacyOptions` of the served options. Story 4.8 adds the recipients there.
    - It is shown on the terms sheet behind a button, and **on the sign-in screen,** since the address is asked for there (fact 10). It is not "accepted": the button says "I accept these terms".
    - Its version covers both parts. It is not recorded.
    - **Cost:** one route that anybody can read. An operator who has published no notice has a button on the sign-in screen that says there is none (`privacy.missing`), and there nobody new can sign up.

12. **The three fixed texts, in `core`,** the scaffold's own and read by the lexicon check:

    | Text | Words |
    |---|---|
    | the disclosure, heading | You are talking with an AI |
    | the disclosure, body | This mentor is an artificial intelligence. It is not a person, and it never becomes one during a session. |
    | | The voice is synthetic. A computer makes it. |
    | adults only, heading | For adults only |
    | adults only, body | This service is for people aged 18 and over. It may not be suitable for some minors. |
    | | If you are under 18, please stop here. |
    | the notice's written section, heading | What this service adds |
    | the notice's written section, first line | You talk with an AI, and its voice is synthetic. A computer makes it. |

    - Story 5.10 speaks the first with this version. Story 5.11 adds the clone's words, which makes a new version.
    - **Cost:** English only. An operator cannot soften or lengthen them.

13. **The three draft defaults,** `server/core/documents/`, embedded. Each begins with a line that starts `DRAFT` and has its gaps in square brackets, so each is refused by decision 10 as it stands. Their words are in "The draft defaults" below, checked under the prepared lists in both profiles.
    - **Cost:** they are not legal advice and say so. Story 11.5 puts drafts of the terms and the notice under `templates/` as well, so there will be two sets to keep alike.

14. **The screens, in `web/app/`.** `App.svelte` reads the front door where 4.2's signed-in view would show: after 4.3's offer, and at each load while signed in. **4.4's pages come first:** while a platform's request waits, the page shows 4.4's question and no sheet, since this story asks no complete front door of a platform sign-in.
    - **`Sheet.svelte`** (UX-DR7): the ground `bg`, the top corners `--radius-sheet`, the heading in `--type-sheet-heading`, the body in the serif, one full-width primary pill and a quiet text button. A `role="dialog"` with `aria-modal` and its heading as its name. The heading takes the focus at each step. It scrolls inside itself, and the text is a region that a keyboard can reach. Secondary text is `fg-3`.
    - **`FrontDoor.svelte`** shows each step from what the server sent: paragraphs parted at empty lines, always as text and never as markup. Under the terms: "Version" and twelve characters, and the privacy notice's button. On the suitability sheet a native checkbox; the button works without it and shows `front_door.attest_first`, so that nobody meets a dead button.
    - **The buttons:**

      | Sheet | Primary | Quiet |
      |---|---|---|
      | disclosure | `front_door.continue` | `front_door.not_now` |
      | terms | `front_door.accept` | `front_door.decline` |
      | adults only | `front_door.adult` | `front_door.not_now` |
      | suitability | `front_door.continue`, under the box `front_door.attest` | `front_door.not_now` |

    - **`Stopped.svelte`:** the UX contract's sentence, "Start again" and "Sign out". It is the page's own state: a reload shows the sheet that comes first for this member.
    - **After the last sheet** the signed-in view of 4.2 shows, until 5.9.
    - `front_door_moved` reads again, and shows `front_door.moved` above the sheet. `front_door_closed` shows `front_door.closed` with "Sign out". `too_many_requests` shows `front_door.too_many`; `not_ready` and `unavailable`, 4.2's `app.unreachable`; `busy`, `bad_request` and anything else, 4.2's `sign_in.failed`, with the sheet left as it is. `signed_out` shows the door.
    - **The copy,** each a row of `web/app/copy.json`:

      | Key | Words |
      |---|---|
      | `front_door.step` | Step {n} of {total} |
      | `front_door.continue` | Continue |
      | `front_door.not_now` | Not now |
      | `front_door.terms_heading` | The terms |
      | `front_door.purpose_heading` | What this service is for |
      | `front_door.version` | Version {version} |
      | `front_door.accept` | I accept these terms |
      | `front_door.decline` | I do not accept |
      | `front_door.adult` | I am 18 or over |
      | `front_door.suitability_heading` | Is this right for you? |
      | `front_door.attest` | I have read this, and none of it applies to me. |
      | `front_door.attest_first` | Tick the box if none of it applies to you. If any of it does, choose “Not now”. |
      | `front_door.moved` | This page was out of date. Here is where you are now. |
      | `front_door.closed` | This is not open yet. Please come back later. |
      | `front_door.too_many` | You have been through these steps many times today. Please come back tomorrow. |
      | `front_door.stopped` | You can come back to this whenever you like. |
      | `front_door.again` | Start again |
      | `privacy.open` | Privacy notice |
      | `privacy.close` | Close |
      | `privacy.missing` | There is no privacy notice here yet. |
      | `sign_in.no_sign_up` | New accounts are not open here yet. If you already have one, you can sign in. |

    - `{n}` and `{total}` are the server's `number` and `total`.
    - And in `web/console/copy.json`:

      | Key | Words |
      |---|---|
      | `console.business.documents.heading` | What members read before their first session |
      | `console.business.documents.terms` | Member terms |
      | `console.business.documents.privacy` | Privacy notice |
      | `console.business.documents.suitability` | Suitability statement |
      | `console.business.documents.terms_help` | Members accept these word for word, below your intended-purpose statement. When either changes, every member is asked again before their next session. |
      | `console.business.documents.privacy_help` | Members can read this when they sign in and beside the terms. The instance adds what it knows of its own settings. |
      | `console.business.documents.suitability_help` | Write this from your own risk assessment. When it changes, every member confirms it again before their next session. |
      | `console.business.documents.default` | This is the scaffold’s draft. Members never see it. |
      | `console.business.documents.version` | Version in your draft: {version} |
      | `console.business.invalid.still_a_draft` | This still has the word DRAFT or a square bracket in it. |
      | `console.business.invalid.required` | This cannot be empty. |
      | `console.overview.retention.label` | Consent retention period |
      | `console.overview.retention.days` | {n} days |
      | `console.overview.retention.not_set` | not set: no new member can sign up |
      | `console.overview.retention.provisional` | provisional — counsel sets this period (G-7) |
      | `console.overview.sign_up.label` | New members |
      | `console.overview.sign_up.open` | can sign up |
      | `console.overview.sign_up.closed` | cannot sign up yet: {missing} |
      | `console.overview.sign_up.missing_retention` | the consent retention period |
      | `console.overview.sign_up.missing_profile` | a published profile |
      | `console.overview.sign_up.missing_purpose` | a published intended-purpose statement |
      | `console.overview.sign_up.missing_terms` | published member terms |
      | `console.overview.sign_up.missing_privacy` | a published privacy notice |
      | `console.overview.sign_up.missing_suitability` | a published suitability statement |

    - **Cost:** the sheet lies over an empty dark page until 5.9.

15. **The floor table's three rows** (3.8's decision 18), each by its three routes, each naming its refusal; their two lines leave the owed list.

    | Item | By the console's route | In a snapshot's file | By a variable |
    |---|---|---|---|
    | the typed disclosure switched off | a field `disclosure`, `off`: `unknown_field` | a file `configuration/disclosure.json` | `INSTANCE_DISCLOSURE` |
    | the member terms switched off | `member_terms` empty: `required` | an empty `member-terms.txt` | `INSTANCE_MEMBER_TERMS` |
    | the suitability attestation switched off | `suitability_statement` empty: `required`; a field `attestation`, `off` | an empty `suitability-statement.txt` | `INSTANCE_ATTESTATION` |

    - A snapshot with no `member-terms.txt` at all is taken, and closes the front door. `TestTheFrontDoorNeedsEveryDocument` holds that.
    - The `floor` job names each subtest (3.8's decision 19), so its list in the workflow gains these rows'.

16. **The log.** Five fixed messages: `front door step recorded` (the step), `front door refused` (the answer's code), `front door declined` (the step), and at start and at each switch of the snapshot `member sign-up open` or `member sign-up closed` (the missing parts' names). None carries a member, a pseudonym, a consent pseudonym or a version.
    - The five messages join `fixedMessages`, and `step` and `missing` join `allowedKeys`, in `server/cmd/instance/logger.go`. Without that they are withheld or dropped without a word (dw:172).
    - **Cost:** the log cannot say which member met trouble.

### The draft defaults

Three files, each with one empty line between its paragraphs and one line feed at its end. The paragraphs are given here one to a line.

`member-terms.txt`

```text
DRAFT — not reviewed by a lawyer. Replace every part in [square brackets] and take legal advice before you publish.
These are the terms between you and [the legal name of your business], [its registered address], for your use of this service.
What the service does. You talk with an AI mentor that works from material we wrote. The statement above these terms says what it is for and what it is not for. It is not a person, and nothing it says is advice from a person.
Who can use it. You must be 18 or over. You must be able to say truthfully that none of the limits in the suitability statement applies to you.
Your account. You sign in with your email address, or through [the platform you came from]. Keep your sign-in to yourself.
What we ask of you. Do not use the service to harm anyone, to copy our material for sale, or to try to break it.
What the AI can get wrong. It can make mistakes. Check anything important with someone qualified before you act on it.
In an emergency. This is not an emergency service. If you or someone else is in danger now, call your local emergency number.
What it costs. [Say what a member pays, how, and how a refund is asked for. If a member pays nothing here, say so.]
Stopping. You can stop at any time and ask us to delete your account. [Say when you may close an account.]
Changes. When these terms change, you will be asked to accept the new ones before your next session.
The law. [Name the law and the courts that apply. Your consumer rights stay as they are.]
How to reach us. [An address a member can write to.]
```

`privacy-notice.txt`

```text
DRAFT — not reviewed by a lawyer. Replace every part in [square brackets] and take legal advice before you publish.
Who we are. [The legal name of your business and its address], reached at [an address for privacy requests]. [Name your representatives in the EU and the UK if you need them.]
What we hold. The address or platform account you sign in with. What you say in a session, as text. A record of what you were shown and what you accepted, with the version and the time.
What we do not keep. The sound of your voice is not stored. [Check this against your own set-up before you publish.]
Why we hold it. [Give the lawful basis for each kind, and the extra condition for anything sensitive a member may say.]
How long we hold it. [Give your periods. Say how long the record of your acceptance is kept after an account is deleted, and why.]
Where it is held. [Name the country or countries.]
What you can ask for. You can ask for a copy, a correction, or deletion. [Say how, and which regulator a member can complain to.]
```

`suitability-statement.txt`

```text
DRAFT — replace every part in [square brackets] from your own written risk assessment before you publish.
This service is not suitable for you if any of these applies:
You are under 18.
You need urgent help, or you are thinking about ending your life. Call your local emergency number or a crisis line.
You are looking for care from a health professional. This is an AI, and it does not replace one.
[Add each limit your risk assessment names.]
```

### The tests

| Where | Test | Holds |
|---|---|---|
| `core` | `TestWhatIsLeftOfTheFrontDoor` | every step for a new member, in order; one who stopped after each sheet starts at the first; one who finished is asked for new terms alone, a new statement alone, and both; a version changed in the middle of a run |
| `core` | `TestATextVersion` | a fixed example; one character moved between two parts changes it; 64 characters |
| `core` | `TestTheDraftDefaultsAreDrafts` | each file is refused by its reader as it stands; without its first line it is refused still, for its brackets |
| `core` | `TestTheFixedTexts` | decision 12's words byte for byte: an AI, not a person, a synthetic voice; 18 and over, and "may not be suitable for some minors" |
| `core` | 3.5's registry and path tests | gain three kinds and paths; each reader refuses an empty text, one with no letter, `DRAFT`, `[`, `]`, and a text one character over its bound, and takes one at it |
| `config` | `TestTheConsentRetentionPeriod` | unset; 1 and 36,500 taken; 0, 36,501, `-1`, `1.5`, `30d` and a space refused; no fallback in the table |
| `app` | `TestTheFrontDoorRuns` | a fake store and a set clock: each step in order; a press out of order, with an old version, and twice at once; a store that fails leaves the run, and leaves none after a first press; the last sheet, a decline and the hour end it; `number` and `total` for a new member, for one with one new sheet and one with two; the 40th and the 41st write, an adults-only press not counted; 10,000 runs and one more |
| `app` | `TestSignUpWaitsForEverything` | each of the six missing alone names itself; none missing opens it |
| `app` | `TestTheFrontDoorNeedsEveryDocument` | nothing served, no profile, no intended-purpose statement, and each document missing: closed for a new member and for one who has finished; the period alone missing: closed for the first, `passed` for the second |
| `app` | 3.2's `Save` tests | gain the three fields and the two reasons: `DRAFT` alone, `[` alone and `]` alone are each refused, and `draft` is not |
| `storage/member` | `TestTheFrontDoorIsRecorded` | as the identity role: each event under the member's own pseudonym, the disclosure with modality `text` and the attestation with none; terms with key, event and consent record, the versions equal, the consent record under the key's pseudonym and not the member's, the date the press plus the period; a second acceptance makes a second key; **a version the log refuses leaves no key**; a host-linked member's key holds the pair and no address; a member who is gone is `ErrNoMember`, and that and a member with neither identity leave no row in any of the three; `PseudonymOf` gives the member's own, and `ErrNoMember`; a taken consent pseudonym leaves none; both chains verify |
| `storage/member` | `TestTheNewestVersionIsRead` | two versions of each kind, the newest given; another member's never; another event type never |
| `storage/schema`, `migrate`, `isolationgate` | their pin, version, shape, functions' and grants' tests | decision 6; as the identity role, SELECT on the three tables, UPDATE and DELETE on the key, a kind and a modality not listed, a consent pseudonym of another shape and a key with both identities are refused |
| `identity/member` | 4.2's and 4.4's sign-in tests | gain a closed sign-up: a new address and a new link are refused, the challenge is as it was, no row; an existing member signs in |
| `transport/member` | `TestTheFrontDoorRoutes` | each row of decision 7's tables; the audience of each route; `no-store` on each answer; `audio` is there and `null`; no pseudonym in any answer; the state's `sign_up`, both ways and with no reason beside it |
| `transport/member` | `TestThePrivacyNoticeRoute` | before sign-in; both parts; 404 with none |
| `transport/console` | the Business and Overview tests | the fields, defaults and versions; both states of each Overview row; and, read from `web/console/copy.json`, AC 4's label byte for byte |
| `cmd/instance` | `TestAMemberPassesTheFrontDoor` | the real wiring and a database: sign up, four sheets, `passed`; three events, one consent record and one key; the disclosure's modality `text`; then new terms are served and the terms alone are asked; then a new intended-purpose statement alone, and the terms are asked; then a new suitability statement |
| `cmd/instance` | `TestDecliningLeavesNothingMore` | a decline at each sheet: no row after it, and the first sheet comes next |
| `cmd/instance` | `TestSignUpIsRefusedWithoutARetentionPeriod` | through the routes: unset, 503 and no member row; then set, and a row |
| `cmd/instance` | every earlier test that makes a member through the real wiring (4.2's `TestAMemberSignsIn` and its log scan, 4.3's, 4.4's) | gains the period and a served snapshot with a profile and all four texts, by one helper |
| `cmd/instance` | `TestTheFloorCannotBeSwitchedOff` (3.8's) | gains three rows; the owed list loses two lines |
| `cmd/instance` | the log scan's next path | each of the five messages is there, with its step or its missing parts; a member, a pseudonym, a consent pseudonym, an address and a version, through success and refusal; none is in the log |
| `cmd/lexiconcheck` | its table's tests | six sources more: the three fixed texts and the three defaults |
| `cmd/seamcheck` | `TestTheRouteListIsPinned` | four patterns more |

## Earlier instructions this story does not follow

- **3.2's decision 1 has an empty value clear a field.** Decision 10 refuses it for the three documents.
- **4.2's decision 8 answers a right code with a sign-in.** Decision 8 adds the closed sign-up.

## Tasks / Subtasks

### Preconditions

- [x] **P1.** Stories 3.8 and 4.4 are on `main`: `git grep -n 'func PrivacyOptions(' -- 'server/core/*.go'` and `git grep -n 'CreateLinked(' -- 'server/storage/member/*.go'` each find a line. If either does not, stop: write `failed: Story 3.8 or 4.4 is not on main` to the result file and change nothing else. Then read on the merged tree every name of fact 1, and record each difference.
- [x] **P2.** The newest migration's number; the seam check's patterns and assertions; the console's reason words; the state's answer; what 3.2, 3.4 and 4.4 made of the isolation gate's words "the eight functions".
- [x] **P3.** Whether Story 3.1's Group S is merged (3.2's task P9 says how to tell). If not, a running instance refuses every save, and the walk hands in its own lexicon.
- [x] **P4.** The branch is clean and cut from `main`; both gates exit 0 on that tip; Postgres, Node and Docker as 3.2's P5 to P7 ask. The acceptance text, read again at the heading "Story 4.5".

### Working rules

3.2's "Working rules" hold here word for word: one commit per group, staged by name, the tree green at each; the scans and both gates before and after a commit; a scratch database of the session's own; the web build and its committed copy in one commit; the walk on local hosts only.

### Group A0: the changeset

- [x] **A0.** Apply `docs/decisions/CHANGESET-front-door-events-and-documents-2026-12-25.md` with its checks, and change its status line as it says. If a write is refused, leave it, add it to the owner-queue file's acts, and stop before Group B: the grants of decision 6 rest on edit 1. The sprint row reads `in-progress`.

### Group A: the texts and the rules (AC 1, 2, 6 to 8, 10)

- [x] **A1.** `core`: the steps, the versions, the three fixed texts, the three defaults, the kinds, paths and readers (decisions 1, 2, 10, 12 and 13); the lexicon check's sources.
- [x] **A2.** `config`: the variable (decision 9).

### Group B: the schema and the store (AC 2, 3, 7)

- [x] **B1.** The migration, its pin, the shape, version and function lists, fact 11's three values, and the grants in the three places (decision 6).
- [x] **B2.** The store's four functions (decision 4).

### Group C: the front door runs (AC 1 to 4, 9, 10)

- [x] **C1.** `app`: the three fields, the documents in `Served`, `FrontDoor` (decisions 3, 5, 8 and 10).
- [x] **C2.** `identity/member`: sign-up asks first, by code and by link (decision 8).
- [x] **C3.** The four routes and the state's field; the patterns (decisions 7 and 11).
- [x] **C4.** `cmd/instance`: the wiring, the logger's lists, the floor rows and the `floor` job's names, and the helper for the earlier tests (decisions 15 and 16).

### Group D: the screens (AC 1, 2, 4, 6 to 9)

- [x] **D1.** The console's three fields and two rows (decision 10).
- [x] **D2.** The app's sheets, the stop screen, the notice; both builds and their committed copy (decision 14).
- [x] **D3.** The guide: the variable's row, and a section "What members agree to": write the three documents, set the period with counsel, publish, look at "New members" on the Overview. The README's table.

### Group E: proofs

- [x] **E1.** The mutation table, each row both ways, in a scratch worktree.
- [x] **E2.** The whole of 3.2's task G2, the lexicon check and the deploy check.
- [x] **E3.** The walk, with 4.2's scratch command. In Chromium and in Firefox, record what each showed: the Overview with nothing set, then each part added; a draft default refused as it stands, then a filled one saved and published; a new address refused while sign-up is closed, and the line on the door; the privacy notice before sign-in; the passkey offer, then the four sheets; each sheet declined, and "Start again"; a reload in the middle; the box not ticked; two tabs, one behind the other; new terms published, and the one sheet; a long document at 200% zoom and in a window 320 pixels wide; each sheet by keyboard alone; the operator's own `bg` on the sheet.
- [x] **E4.** The scans and both gates over the tip and the pushed range.

### Group F: the record

- [x] **F1.** The Dev Agent Record: what P1 found, each decision that changed in the building, the walk, the mutation table's results.
- [x] **F2.** `deferred-work.md`: dw:162's retention variable and dw:262 closed; dw:246, dw:260 and dw:269 met for the consent key, the consent kind and the modality; dw:275 followed by this store. New lines for what "Owed to later stories" gives 4.6, 4.8, 5.2, 5.10, 8.2, 8.4, 9.3, 11.5 and 12.5.
- [x] **F3.** The owner-queue file: what the walk leaves.
- [x] **F4.** Status `review`; the sprint row. An unattended session leaves its pull request open, green and unmerged: the code review merges it.

### Review Findings

Code review of 25 December 2026, on Fable 5.2. 52 findings came from the three reviewers (28, 13 and 11), 45 once the repeats were joined. Every one was read against the code before it was placed.

- [x] [Review][Decision] The identity role may append any event, not only the front door's: review ruling 1 [`server/storage/migrate/migrate.go`, the grants]
- [x] [Review][Decision] A decline during the last sheet's write leaves the member passed: review ruling 2 [`server/app/frontdoor.go`, `Press` and `Decline`]
- [x] [Review][Decision] No "New members" row where there is no app: review ruling 3 [`server/cmd/instance/console.go`]
- [x] [Review][Decision] `DRAFT` is refused only as a word of its own: review ruling 4 [`server/core/memberdocuments.go`, `holdsDraft`]
- [x] [Review][Patch] The sheet had no place for the audio (AC 2 as read here): the disclosure's sheet now holds one, hidden while the answer's `audio` is null [`web/app/FrontDoor.svelte`]
- [x] [Review][Patch] A sheet of a step the page has no words for broke the page: it is now no answer, and the sheet in hand stays with its message [`web/app/FrontDoor.svelte`, `show`]
- [x] [Review][Patch] A privacy notice answered without its text broke the page: it is now `unavailable` [`web/app/api.ts`, `privacyNotice`]
- [x] [Review][Patch] A first read that failed left "Sign out" alone: a read that failed can now be asked again from the stop screen; a closed front door still cannot [`web/app/FrontDoor.svelte`, `refused`]
- [x] [Review][Patch] "Start again" pressed twice began two reads: one at a time [`web/app/FrontDoor.svelte`]
- [x] [Review][Patch] The notice's button did not say whether it was open: `aria-expanded` [`web/app/Notice.svelte`]
- [x] [Review][Patch] A document's field named a description that was not on the page once the draft's line had gone [`web/console/Business.svelte`]
- [x] [Review][Patch] A door built without its sign-up question fell at the first stranger: `member.New` now refuses it, with `TestADoorIsNotMadeWithoutItsSignUpQuestion` [`server/identity/member/member.go`]
- [x] [Review][Patch] `TestNewFrontDoorNeedsItsSettings` left out three parts at once and so held none of them: it now tries each of the five alone [`server/app/frontdoor_test.go`]
- [x] [Review][Patch] No test held the names the Overview's two rows travel under: `TestTheOverviewsSignUpRowsOnTheWire`, both states of each row, against the page's own type [`server/transport/console/console_test.go`]
- [x] [Review][Patch] A kind of consent that is not listed and a key that names a person both ways were never tried as the identity role: both are, in `TestTheFrontDoorIsRecorded` [`server/storage/member/frontdoor_test.go`]
- [x] [Review][Patch] That a body which does not read is refused before a closed front door is asked was never tried: it is, with the period unset and with a document missing [`server/transport/member/frontdoor_test.go`]
- [x] [Review][Patch] The period's test said nothing of a value of spaces: the loader trims every variable, so spaces alone are no period and " 30 " is 30 days; the test now holds both [`server/config/retention_test.go`]
- [x] [Review][Patch] `TestAMemberPassesTheFrontDoor` counted keys through two names for one map, and was right by that accident: the count is cloned, and the three acceptances are counted as three [`server/cmd/instance/frontdoor_test.go`]
- [x] [Review][Patch] A failed cookie check printed the opposite of what it saw [`server/transport/member/frontdoor_test.go`]
- [x] [Review][Patch] The README told an operator nothing of the 40 steps a member may have recorded in a day [`README.md`]
- [x] [Review][Defer] The sheet says it is a modal dialog and holds nothing back: there is no focus trap, and what lies behind is not inert. Today nothing lies behind it [`web/app/Sheet.svelte`] — deferred to Story 5.9, which puts the session screen there
- [x] [Review][Defer] The count of a member's 40 writes is in memory: a restart forgets it, and so does the limiter once it holds 50,000 members [`server/cmd/instance/member.go`] — deferred, as the limits on codes are
- [x] [Review][Defer] A document that begins with an empty line shows an empty first paragraph, and its version covers the line [`web/app/Paragraphs.svelte`, `server/core/memberdocuments.go`] — deferred to whichever story next changes the sheets

Dismissed, 22, each read against the code. The larger ones and why:

- **The order of the two logs links a consent pseudonym to a member's.** Ruling 1 of the create step, in the owner-queue file.
- **A commit whose answer is lost is pressed again and recorded twice; a failed write is counted.** Decision 3's own costs.
- **Migration 0013 cannot apply where a log already holds another kind or modality.** No instance holds such a row: nothing on `main` writes a modality or a consent record but the tests and the gate, whose values this story changed.
- **A member with neither an address nor a link cannot accept; one with several links has the first by order in the key.** No code path makes the first; the second is in the development's record.
- **A platform's request is answered before the front door.** Decision 14, and owed to Story 4.8.
- **A finished member is refused while the purpose or a document is not served; a code is mailed while sign-up is closed; closed is 503.** Decisions 7 and 8 as written.
- **The period alone unset is answered after the store is asked.** It follows from decision 7's own rule that a member with nothing left is `passed`, which needs the read.
- **The store's two statements differ from decision 4's letters; "front door step recorded" is not written for the adults-only press.** Both in the development's record, and the seam check passes the statements.
- **A decline is logged with the step the page sent, for a member with no run.** A decline at the first sheet has no run to end, so the line cannot wait for one.
- **The floor rows refuse names nobody would choose; the label's test reads the page's source.** Both are the pattern of the stories before this one (3.8's decision 18; the story's own tests table).
- **After the last sheet the focus is lost.** It is not: the signed-in view takes it, seen in the walk.
- **The Overview says "can sign up" with no way to sign in open.** Already in `deferred-work.md` from the development.

## Guards made to fail on purpose — the mutation table

Each is broken once, the named test is seen red, and the break is undone.

| # | The break | Goes red |
|---|---|---|
| 1 | earlier events count for a member who never finished | `TestWhatIsLeftOfTheFrontDoor`, `TestDecliningLeavesNothingMore` |
| 2 | the terms' version is not compared | `TestWhatIsLeftOfTheFrontDoor`, `TestAMemberPassesTheFrontDoor` |
| 3 | the statement's version is not compared | `TestWhatIsLeftOfTheFrontDoor` |
| 4 | the terms' version leaves out the intended-purpose statement | `TestAMemberPassesTheFrontDoor` |
| 5 | the parts hashed without their lengths | `TestATextVersion` |
| 6 | a press is recorded with the current version and not compared with the one shown | `TestTheFrontDoorRuns` |
| 7 | the order of the steps not asked at a press | `TestTheFrontDoorRuns`, `TestTheFrontDoorRoutes` |
| 8 | the mark for a press in hand dropped | `TestTheFrontDoorRuns` |
| 9 | the step counted as passed before the write | `TestTheFrontDoorRuns` |
| 10 | a decline leaves the run | `TestDecliningLeavesNothingMore` |
| 11 | the limit on presses dropped | `TestTheFrontDoorRuns` |
| 12 | the key written outside the transaction | `TestTheFrontDoorIsRecorded` |
| 13 | the event left out of the terms step | `TestTheFrontDoorIsRecorded`, `TestAMemberPassesTheFrontDoor` |
| 14 | no row touched is taken as recorded | `TestTheFrontDoorIsRecorded` |
| 15 | the consent record under the member's own pseudonym | `TestTheFrontDoorIsRecorded` |
| 16 | the CHECK on the key's identity dropped | `TestTheFrontDoorIsRecorded`, the shape test |
| 17 | the function orders by oldest first | `TestTheNewestVersionIsRead` |
| 18 | the function does not filter by pseudonym | `TestTheNewestVersionIsRead` |
| 19 | EXECUTE on the function left to PUBLIC | the grants' tests |
| 20 | SELECT on `event_log` granted to identity | the grants' tests |
| 21 | a fallback of 365 days in `config`'s table | `TestTheConsentRetentionPeriod`, `TestSignUpIsRefusedWithoutARetentionPeriod` |
| 22 | the row made before sign-up is asked, by code | `TestSignUpIsRefusedWithoutARetentionPeriod` |
| 23 | the same by link | 4.4's sign-in tests |
| 24 | one missing document not asked | `TestSignUpWaitsForEverything`, `TestTheFrontDoorNeedsEveryDocument` |
| 25 | `[` allowed in a document, in the save and then in the reader | `Save`'s tests; `TestTheDraftDefaultsAreDrafts` and the readers' tests |
| 26 | the reader takes an empty document | the floor table |
| 27 | the floor row's route plant dropped | the floor table |
| 28 | `attested` not asked | `TestTheFrontDoorRoutes` |
| 29 | `modality` left out of the disclosure's event | `TestTheFrontDoorIsRecorded`, `TestAMemberPassesTheFrontDoor` |
| 30 | the generated section left out of the notice | `TestThePrivacyNoticeRoute` |
| 31 | the consent pseudonym in a log line | the log scan |
| 32 | a listed word in the disclosure | `lexiconcheck` |
| 33 | "The voice is synthetic." taken out of the disclosure | `TestTheFixedTexts` |
| 34 | the intended-purpose statement not asked when the front door opens | `TestTheFrontDoorNeedsEveryDocument` |
| 35 | `step` left out of the logger's keys | the log scan |
| 36 | a second acceptance uses the first key | `TestTheFrontDoorIsRecorded` |
| 37 | a decline while a press asks the store does not stop it (added at development) | `TestTheFrontDoorRuns` |
| 38 | a run that ran out while a press asks the store is begun again (added at development) | `TestTheFrontDoorRuns` |
| 39 | `member.New` takes a door with no sign-up question (added at the code review, as are the rows below) | `TestADoorIsNotMadeWithoutItsSignUpQuestion` |
| 40 | `NewFrontDoor` does not ask for its store, its limit, or what is served, each alone | `TestNewFrontDoorNeedsItsSettings` |
| 41 | the Overview's period, or its sign-up, travels under another name | `TestTheOverviewsSignUpRowsOnTheWire` |
| 42 | a third kind of consent in the CHECK | `TestTheFrontDoorIsRecorded` |
| 43 | a closed front door is answered before the body is read | `TestTheFrontDoorRoutes` |
| 44 | the loader does not trim the variable | `TestTheConsentRetentionPeriod` |
| 45 | the Overview says sign-up is open whatever is missing | `TestTheOverviewSaysWhetherAnybodyMaySignUp` |
| 46 | a hyphen for the dash in the provisional label | `TestTheRetentionPeriodIsLabelledProvisional` |
| 47 | a document that does not read is left out of the snapshot's documents and not refused | `TestSnapshotMemberDocuments`, `TestTheServedDocumentsAreTheSnapshots` |
| 48 | the CHECK on the consent pseudonym's shape dropped; a third modality in the CHECK | `TestTheFrontDoorVocabularyIsHeld`, `TestTheFrontDoorIsRecorded` |
| 49 | a bracket is no longer a draft's mark | `TestTheDraftDefaultsAreDrafts` |
| 50 | the privacy notice's route left off the pinned list | `TestTheRouteListIsPinned` |

## Dev Notes

### Traps

- **`SELECT append_event_log(…)` with no `FROM member`** would append an event with no pseudonym for a member who is gone. The statement's `FROM member … WHERE member_id = $1` is what stops it. Ask for the count of rows.
- **The consent record's `append` takes no member.** If the key's INSERT touched no row and the code went on, a consent record would stand under a pseudonym nobody can resolve. Stop at the first statement.
- **The three appends in one order,** key, event, consent, and nothing slow between them: each log's lock is held to the commit (dw:275).
- **READ COMMITTED.** The append functions refuse any other isolation level.
- **The isolation gate appends a consent record of its own** at each run. Its kind must be one of the two, or the gate says "a planted difference did not turn the gate red: the chain", which does not say why (seen in the trial).
- **A narrowed list needs two values at least,** and one bound for each column: drop 0003's CHECK in the same statement (dw:269).
- **The lists to try copy against.** Read them from `pack-awaiting-signature/lexicon.json` until the pack is signed again.
- **Curly apostrophes.** The copy uses `’`; the lists' reader was tried with it.
- **"DRAFT" in capitals only.** A text may say "draft".
- **`identity` may not import `app` or `core`.** Whether sign-up is open reaches it as a function from `cmd`.
- **The logger drops what it does not know,** in silence: a new key or message joins its lists first (dw:172).
- **The state route is asked by strangers.** `sign_up` is one yes or no, without the reasons.
- **Never "terms record" alone** (spine:278), in code, copy or a test's name.
- **Scaffold copy** may not hold "safe", "approved", "certified" or "compliant".

### Testing standards

3.2's hold: Go tests beside what they test, database tests under `INSTANCE_REQUIRE_DB=1` with none skipped, no JavaScript test runner. Time is a clock the test sets.

### References

- The acceptance text: the heading "Story 4.5" in epics.md. Its neighbours: Stories 4.6, 4.7, 4.8, 5.2, 5.9 to 5.11, 8.2, 8.4, 11.5 and 12.5.
- FR-18, FR-35, FR-49, FR-54, D-2, G-7 and Appendix C's Consent key, Event log, Consent record and Content rows in the archived PRD (prd:310, prd:420, prd:513, prd:548-552, prd:892-905, prd:1081, prd:1312, prd:1318, prd:1321, prd:1329). The front door's definition (prd:95).
- CCR-01, CCR-06 to CCR-09, CCR-26 in `docs/companion-chatbot-requirements.yaml`.
- AD-9, AD-10, AD-20, AD-24 and the conventions on logging, terms words and content kinds (spine:134, spine:140-146, spine:216, spine:240, spine:271, spine:278, spine:280).
- M2, M11, the table of tabs and the write pattern (ux:43-57, ux:116-126, ux:155-179); the sheet (design:118, design:186).

## Owed to later stories

- **Story 4.6.** The age questions on step 3, inside its press; the band is that sheet's record. Its refusal ends the run.
- **Story 4.7 and Story 4.8.** Their steps, in `core`'s list; "finished" then hangs on more than the attestation. The country the member declares is known only after sign-up.
- **Story 4.8.** The function that says a front door is complete, for the conversation role, over `front_door_events`, with its own grant. The kind `special_category`. The recipients in the notice's written section. `GET` of what the member accepted: the versions are in the events, the texts of older ones in the revisions. Whether a platform sign-in (4.4) asks for a complete front door: this story does not, so a member can sign in to a platform having accepted nothing here.
- **Story 5.2.** `PseudonymOf` in `storage/member`, on the identity role's pool.
- **Story 5.9.** The session screen under the sheet.
- **Story 5.10.** The `audio` field and the slot; the disclosure's version is `core`'s.
- **Story 5.11.** The clone's words in the disclosure and in the notice's written section.
- **Story 8.2.** A member's consent rows through every key that holds their login identifier or their host pair.
- **Story 8.4.** Ruling 1's finding: until the last key is gone, the logs' order gives a deleted member's pseudonym to whoever has the whole database. Ruling 6's: a member who deletes after a key's date leaves no proof of that acceptance.
- **Story 9.3.** A first launch token makes a member too, and must ask `Missing()` before the row, as `CreateLinked` does.
- **Story 11.5.** Its terms and privacy templates under `templates/` should take their words from `server/core/documents/`. Its list has no suitability statement; this story ships that draft.
- **Story 12.5.** It wants the intended-purpose statement "byte-identical in the terms template". This story's draft of the terms does not hold the statement: the sheet shows it above them, from the same snapshot. 11.5's template carries it, or 12.5 reads the sheet's answer.
- **The owner.** Seven rulings, one changeset, the period with counsel, and the tests, in the owner-queue file.

## Dev Agent Record

### Agent Model Used

claude-opus-5-6, in an unattended session on 25 December 2026.

### Debug Log References

- The mutation script and its results, and the walk's command, driver, output and pictures, are in the session's scratch directory and are not committed. What they showed is below.

### Completion Notes List

**What exists.** A signed-in member who has not finished the front door sees four sheets, one at a time: the AI disclosure, the operator's terms under the intended-purpose statement, adults only, and the suitability statement with a box to tick. The disclosure, the terms and the attestation are recorded before the next sheet shows; an acceptance also writes a consent key with its date and a consent record under a pseudonym of its own. Declining shows the stop screen. New terms, a new purpose or a new statement are asked again, alone. The operator writes the three documents on the Business tab, and the Overview shows the retention period and whether anybody new can sign up. Until the period is set and all is served, no new member is made, by code or by link.

**What the preconditions found.**

- P1: Stories 3.2 to 3.8 and 4.1 to 4.4 are all on `main` at c694e26, from which the branch was cut. Every name of fact 1 was found; its first sentence is marked as corrected. The line numbers this file cites have moved.
- P2: the newest migration was 0012, so this one is **0013**. The seam check has 20 assertions. The isolation gate's comment names each migration's functions, and this one's was added to it.
- P3: the pack's word lists still do not compile, so a running instance refuses every save. The walk hands in its own lists.
- P4: the branch was clean and both gates exited 0. The acceptance text is unchanged. `main` did not move while the work was done.

**Decided in the building, where the text left it open.**

- `DRAFT` counts only as a word of its own, so "OVERDRAFT" may stand in a document.
- `FrontDoorEvents` answers "no such member" apart from "no events", by a LEFT JOIN from `member`. `AcceptTerms` takes at most one host link.
- `front door step recorded` is logged only for the three steps that write. A step word the instance does not know is 400.
- The purpose is a part of `core.MemberDocuments`. `app` has names of its own for the member's identifier and the step, because `transport` may not import `core`.
- The Overview's "New members" row is absent when the instance has no app.
- "This page was out of date" stands inside the sheet, at its top: outside it `aria-modal` would hide it. The whole sheet scrolls, not the text alone. "The terms" stands again as a small heading under the purpose.
- A closed front door and a read that fails use the stop screen, without "Start again" unless the member had just been offered it.
- The door's line about new accounts shows only while a way to sign in is open.
- The floor's three rows post an empty document by the Business route.
- After the validation: a decline that lands while a press is asking the store stops that press, and a run whose hour ran out meanwhile is not begun again. A decline that lands during the write itself still finds that one step recorded, and the run ended.

**Verified, on this machine.**

- gofmt; vet (with `live` and `egressplant` too); `go test -race -count=1 -p 4 ./...` against Postgres with `INSTANCE_REQUIRE_DB=1`: all 45 packages with tests passed, none skipped for want of the database.
- The seam check (20 assertions), schema gate (24 tables, 124 columns), isolation gate, protocol check, pack and floor jobs as CI runs them; denyscan and the boundary gate over the tree and the commits; the forms scan over each commit with a line planted; `packsign verify`; the web check and build, equal to the committed copy.
- The deploy check: migrated, ready, console served, nothing reached outside, 3 of 3 planted calls caught.
- `go run ./cmd/lexiconcheck ..` exits 2 because the pack's lists do not compile. Its tests, which run over the prepared lists, pass.

**The mutation table: every row red in the end.** One script, in a scratch worktree, each file put back byte for byte. 52 breaks for the 36 rows; a second break for two of them; two more rows, 37 and 38, for the validation's fix.

- **Two breaks stayed green on the first run,** and in both a second layer took the break. Row 19: the migrator revokes every function from PUBLIC after the migrations, so an EXECUTE left open in the file alone never reaches a database; with that revoke broken as well, the grants' test and the isolation gate's are red, and the file's own line is held by its pin. Row 31: the break wrote through the standard library's default logger, which the instance discards; written through the instance's own logger, the pseudonym turns the log scan red. No test was changed.
- After the validation's fixes the rows that break `app/frontdoor.go` were run again with 37 and 38: all red.

**The validation: one round,** three independent agents on the cheaper model, over the finished code. 12 findings, 10 distinct. **Outright wrong, 1:** the focus ring on a sheet had the dark ground's colour, about 1.6 to 1 on the cream. The others were gaps or imprecise.

- Fixed: the ring; the early decline and the run out of its hour (rows 37 and 38); an answer cut short was taken as a front door passed; "Start again" vanished after one failed read; the open notice stayed old beside new terms; the door said twice that new accounts are closed; "this is the scaffold's draft" stood above the operator's own unsaved words; the README said that every sheet is recorded.
- Left: the Overview's "can sign up" does not ask whether a way to sign in is open, as decision 8 has it; the guide now says so. A document over 64 KiB is refused without saying that length is why. Both are in `deferred-work.md`.
- **Not re-checked by any independent agent:** all of those fixes. The early decline and the hour have a test seen red; the ring, the cut answer and "Start again" have walk steps; the notice, the door's double line and the draft's label have only the type check and the walk's general pass.

**The walk (E3).** Chrome and Firefox, both headless, at `localhost` and `app.localhost`, on a scratch command that serves the real routes: one instance with no period, one with 30 days. The whole walk was repeated in both after the validation's fixes. Both showed the same, but for the last row.

| Step | What was seen |
|---|---|
| The Overview with nothing set | "not set: no new member can sign up", the provisional label, and "cannot sign up yet:" with all six parts; each goes as it is added, the period last |
| The door while sign-up is closed | The line that new accounts are not open; the notice "missing" |
| A new address with the right code | Refused, and no member's row |
| Each draft saved as it stands (in Chrome); emptied; filled; with a listed word | Refused as a draft; "This cannot be empty."; saved, with its version; refused under CCR-10 |
| The Overview before and after the documents are served | What is missing; "can sign up" |
| The privacy notice before sign-in | The text, with the instance's own section |
| The passkey offer, then the four sheets | "Step 1 of 4" to "Step 4 of 4", the heading focused at each |
| The box not ticked | The message, and the focus on the box |
| Each sheet declined, and "Start again" | The stop screen, no row after it, and the first sheet again |
| A reload in the middle; after the last | The same sheet; signed in |
| New terms | The terms alone, "Step 1 of 1" |
| Two tabs, one behind; terms published under the sheet | "This page was out of date", and the sheet as it is now |
| A long document at 320 pixels and at 200% zoom | No sideways scroll; Page Down moves the text; the buttons reached |
| The operator's own `bg` | On the sheet, over the dark ground |
| The 41st write in a day; the notice withdrawn | Each in its words |
| An answer cut short; "Start again" with no network | The sheet stays, with a message; "Start again" stays and then works |
| The focus ring in the sheet | In Chrome, the light ground's ring. In Firefox none was drawn: its headless window never has the focus |
| Each sheet by keyboard alone | In Chrome, all four. In Firefox the driver presses no button, not even a plain one |

**Not verified.**

- Buttons by keyboard, and the focus ring, in Firefox; a screen reader; Safari and real phones. In the owner-queue file.
- A real publish: the walk put the head draft in service itself, since a publish needs GitHub. The publish path is held by the tests of `app` and `cmd/instance`.
- Nothing ran on a deployed instance. The iOS, Android and voice jobs were not run here, since nothing under them changed.

### Code Review Record

Code review of 25 December 2026 by an unattended session on claude-fable-5-2, a different model from the development's, on the development's branch and its pull request. `main` did not move while the review ran.

**Findings.** 52 from the three reviewers, 45 distinct: 4 decisions taken under delegation (the build kept in each), 16 patches, 3 deferred, 22 dismissed. A fifth ruling is the review's own: the change was reviewed whole. One round, counted in the rounds file; no second round, since nothing found was outright wrong: no finding changes what is recorded, refused or gated.

**Run by the review itself, and not taken from the record above.**

- On the development's tip, before any patch: gofmt, vet, and `go test -race -count=1 -p 4 ./...` against Postgres with `INSTANCE_REQUIRE_DB=1`: all 45 packages with tests passed.
- On the patched tree: the same suite, 45 packages passed. gofmt; vet, with `live` and `egressplant`; the seam check (20 assertions); denyscan and the boundary gate over the tree and over the commits; the schema gate (24 tables, 124 columns); the isolation gate; the protocol check; `packsign verify`; the floor and required-test lists as CI runs them (8 and 34 named tests ran, none skipped); the web check (0 errors, 0 warnings), build and committed copy.
- `go run ./cmd/lexiconcheck ..` exits 2, as the development found: the pack's lists do not compile until the pack is signed again. Its tests over the prepared lists pass.
- **Not run by the review:** the deploy check on this machine (the patches touch no deployment file; CI runs it on the pushed commit), and the iOS, Android and voice jobs, since nothing under them changed.

**The mutation table, whole and not sampled.** One script in a scratch worktree with the review's patches applied, each file put back byte for byte, the worktree clean at the end. 77 runs: the development's 57 for rows 1 to 38, and 20 for the review's rows 39 to 50. **74 red, none a build failure.** The three that stayed green are each a break that a second layer takes, and each has its paired run red:

- Row 19 in the migration file alone, against the isolation gate: the migrator's revoke takes it; red with that revoke broken too, and the file's own line is held by its pin.
- Row 31 through the standard library's logger, which the instance discards: red through the instance's own logger.
- Row 48's dropped CHECK on the key's pseudonym, against the store's test: the consent record's own bound refuses the same value; red in the schema's test.

Row 43 goes red at an assertion that was there before the review (a bad body reached the store), so the review's new assertions in that test, with the front door closed, have no break of their own.

**The walk, again, by the review.** The development's driver on the patched build, Chrome and Firefox headless at `localhost` and `app.localhost`, the two instances as before. Every row of the development's table was seen again as it is written there, with the same two limits in Firefox (no ring drawn and no button pressed by its driver's keyboard). And for the patches:

| Step | What was seen, in both unless said |
|---|---|
| The disclosure's sheet | The place of the audio is there, inside the text, hidden and of no height; the other three sheets have none |
| The notice's button on the terms | `aria-expanded` false, then true |
| A document's field, at the draft and once filled | It names its help, the draft's line and its answer; once filled, its help and its answer; none missing from the page |
| A first read that fails (Chrome, by blocking the route) | "This page cannot reach its instance right now." with "Start again" and "Sign out"; pressed while still blocked, the same; unblocked, the member's own state |
| A sheet of a step the page does not know | The sheet in hand stays, with "That did not work. Try again." |
| A notice answered without its text | The button, and that the page cannot reach its instance |

**Not re-checked by any independent agent:** every patch of this review. Each server patch has a test seen red under its break (rows 39 to 44); the web patches have the walk steps above and the type check, and no test of their own, since the tree has no JavaScript test runner.

### File List

New:

- `server/app/frontdoor.go`
- `server/app/frontdoor_test.go`
- `server/cmd/instance/frontdoor_test.go`
- `server/config/retention_test.go`
- `server/core/documents/member-terms.txt`
- `server/core/documents/privacy-notice.txt`
- `server/core/documents/suitability-statement.txt`
- `server/core/frontdoor.go`
- `server/core/frontdoor_test.go`
- `server/core/memberdocuments.go`
- `server/core/memberdocuments_test.go`
- `server/identity/member/signup_test.go`
- `server/storage/member/frontdoor.go`
- `server/storage/member/frontdoor_test.go`
- `server/storage/schema/frontdoor_test.go`
- `server/storage/schema/sql/0013_front_door.sql`
- `server/transport/member/frontdoor.go`
- `server/transport/member/frontdoor_test.go`
- `server/transport/web/static/assets/app-BuCYKlHW.js` (the code review's build; the development's was `app-CWbw53Th.js`)
- `server/transport/web/static/assets/app-_wISO3Bo.css`
- `server/transport/web/static/assets/console-CF305Bdv.js` (the code review's build; the development's was `console-DSZKNsAI.js`)
- `server/transport/web/static/assets/console-ZXfDTyIv.css`
- `server/transport/web/static/assets/disclose-version-CwdVfcHr.css`
- `server/transport/web/static/assets/disclose-version-DBcnriDW.js`
- `server/transport/web/static/assets/embed-CdIk7D2v.js`
- `web/app/FrontDoor.svelte`
- `web/app/Notice.svelte`
- `web/app/Paragraphs.svelte`
- `web/app/Sheet.svelte`
- `web/app/Stopped.svelte`

Changed:

- `.github/workflows/ci.yml`
- `README.md`
- `_bmad-output/implementation-artifacts/4-5-the-front-door-disclosure-terms-adults-only-suitability.md`
- `_bmad-output/implementation-artifacts/deferred-work.md`
- `_bmad-output/implementation-artifacts/owner-queue/4-5-the-front-door-disclosure-terms-adults-only-suitability.md`
- `_bmad-output/implementation-artifacts/sprint-status.yaml`
- `_bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md`
- `_bmad-output/planning-artifacts/ux-designs/ux-mentor-scaffold-2026-09-27/DESIGN.md`
- `_bmad-output/planning-artifacts/ux-designs/ux-mentor-scaffold-2026-09-27/EXPERIENCE.md`
- `docs/decisions/CHANGESET-front-door-events-and-documents-2026-12-25.md`
- `docs/setup-guide.md`
- `server/app/business.go`
- `server/app/served.go`
- `server/app/write.go`
- `server/app/write_test.go`
- `server/cmd/instance/business_test.go`
- `server/cmd/instance/console.go`
- `server/cmd/instance/console_test.go`
- `server/cmd/instance/floor_test.go`
- `server/cmd/instance/hosts_test.go`
- `server/cmd/instance/logger.go`
- `server/cmd/instance/markets_test.go`
- `server/cmd/instance/member.go`
- `server/cmd/instance/member_test.go`
- `server/cmd/lexiconcheck/check_test.go`
- `server/cmd/lexiconcheck/content_test.go`
- `server/cmd/lexiconcheck/main.go`
- `server/cmd/requiredchecks/workflow_test.go`
- `server/cmd/seamcheck/layout.go`
- `server/cmd/seamcheck/seamcheck_test.go`
- `server/config/config.go`
- `server/config/config_test.go`
- `server/core/kinds.go`
- `server/core/kinds_test.go`
- `server/core/manifest.go`
- `server/identity/member/host.go`
- `server/identity/member/member.go`
- `server/identity/member/member_test.go`
- `server/identity/member/membertest/membertest.go`
- `server/storage/isolationgate/compare_test.go`
- `server/storage/isolationgate/isolationgate.go`
- `server/storage/isolationgate/logs_test.go`
- `server/storage/member/member.go`
- `server/storage/migrate/migrate.go`
- `server/storage/migrate/migrate_test.go`
- `server/storage/schema/pins_test.go`
- `server/storage/schema/schema_test.go`
- `server/storage/schema/version_test.go`
- `server/transport/console/business_test.go`
- `server/transport/console/console.go`
- `server/transport/console/console_test.go`
- `server/transport/member/member.go`
- `server/transport/member/member_test.go`
- `server/transport/member/platform_test.go`
- `server/transport/web/static/app/index.html`
- `server/transport/web/static/console/index.html`
- `server/transport/web/static/embed/index.html`
- `web/app/App.svelte`
- `web/app/Continue.svelte`
- `web/app/Door.svelte`
- `web/app/api.ts`
- `web/app/copy.json`
- `web/app/words.ts`
- `web/console/Business.svelte`
- `web/console/Overview.svelte`
- `web/console/api.ts`
- `web/console/copy.json`
- `web/console/labels.ts`
- `web/console/unsaved.svelte.ts`
- `web/theme/base.css`

Gone, each a built file that a new one replaces:

- `server/transport/web/static/assets/app-BgcWD9gi.js`
- `server/transport/web/static/assets/app-DGotCX-F.css`
- `server/transport/web/static/assets/console-B4zaOYvx.js`
- `server/transport/web/static/assets/console-BozbINvL.css`
- `server/transport/web/static/assets/disclose-version-DHuCL53v.css`
- `server/transport/web/static/assets/disclose-version-DeQx2WDH.js`
- `server/transport/web/static/assets/embed-DUYI4S1g.js`

### Change Log

- 25 December 2026: created by an unattended session under the owner's standing instructions of 24 December 2026, against 5056d8a. Seven rulings listed for the owner's read and each taken under delegation; one changeset, written and not applied; the owner-queue file started. Status ready-for-dev.
- 25 December 2026: developed by an unattended session on claude-opus-5-6. The changeset applied. Corrected against the tree: fact 1's first sentence (the earlier stories are on `main`), and the migration's number, 0013. Rows 37 and 38 added to the mutation table. No new ruling. Status review.
- 25 December 2026: code review by an unattended session on claude-fable-5-2, on the development's branch. Five rulings taken under delegation at the review, the build kept in each; 16 patches; 3 findings deferred, 22 dismissed; the whole mutation table run again with 12 rows more; the walk repeated. Status done.
