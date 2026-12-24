---
baseline_commit: 65f48a5
---

# Story 4.8: Who sees your words, special-category consent, and a complete front door

Status: ready-for-dev

<!-- Created 25 December 2026 by bmad-create-story, in an unattended session, against 65f48a5, which is `main` after Story 4.7's create step (#33). Every cite is against 65f48a5 unless it names the archive, which is read at its own `main`, ee7bf14.

Read by the session itself, with no extraction agents: this story's block in epics.md and the later stories that use what it leaves (5.2, 5.4, 5.7, 5.11, 8.1, 8.2, 8.4, 9.3); the spine's AD-9, AD-10, AD-16, AD-18 and its conventions; M2 and M11 in the UX contract; the archived PRD's FR-32, FR-35, FR-48, FR-54, D-2, D-14 and Appendix C; the requirements' own rows; the files of Stories 4.5, 4.6 and 4.7 whole, and of 2.5, 3.5, 3.8, 4.1, 4.2, 4.4 and 5.2 where they touch this one; the lines of deferred-work.md that name it; the migrations, the grants, the schedule file, the lexicon check and `config`'s parties.

Tried in a scratch export of 65f48a5:
- **The statements of decision 5 and the function of decision 6,** against a real Postgres 17, as a role with the identity role's rights, on Story 4.5's migration made from its text: a member with an address and one with a host link; two versions of the recipients, of which the newest is read; a member who is gone; each table the role may not read and the key it may not change, refused; both chains verified; the function's EXECUTE still there after it is replaced; the new index used, with 20,000 other rows in the log.
- **The rule of decision 1,** as a prototype: 2,916 states, in which the gate and the screen agree, and the order of the sheets in each profile.
- **Every text this story ships,** 23 pieces (each line, paragraph, heading and button), with made-up company names, under the lists prepared for signing, in both profiles: no finding, beside a planted claim that was found.
- **The changeset's edit to the schedule file,** with its counts and four packages' tests.

Not tried: the use case in `app`, the routes, the screens, and Postgres 18. The prototypes are not in the tree.

Validation: one round, three independent agents on the cheaper model, about 415 items: the quotes, cites and counts (about 180); the claims about sibling stories (about 130); the agreement of the parts (about 105). 21 distinct faults: 4 outright wrong, the rest gaps or imprecise. The worst: the consent told a member that what they say goes to the voice vendor, which receives only the mentor's words; a platform with one of its two hosts recorded would have been named though it receives nothing; a session's start could have passed while the front door was closed; and three mutation rows could have stayed green. All are answered here. No second round was run. **Not re-checked by any independent agent:** those fixes, among them the consent's third paragraph and the sheet's second first paragraph (both read again under the lists), the platform's rule and the missing list (decision 2), the closed gate (decision 7), `TestTheSheetNamesTheServedParties`, and mutation rows 8, 24 and 34 to 36. The agents did not repeat the trials. -->

**This file names no other business and not the owner** (D-15; CCR-59).

**How this file cites.** `epics:N`, `spine:N`, `prd:N`, `ux:N`, `0002:N` and `dw:N` mean what Story 3.2's file says they mean; `ccr:N` is `docs/companion-chatbot-requirements.yaml`. "4.5's decision 3" is a numbered decision of Story 4.5's file. The line numbers move: read a cite by its quoted text first.

**Five words.** A *party* is a vendor or a named processor, as Story 4.1 has it: a role, a vendor name if the role has one, and a host. A party *may serve* when its published processor terms record is complete. The *recipients* are the parties that may serve, by name. The *consent* is the special-category consent, asked for under the wellbeing profile alone. The *gate* is the question whether a member's front door is complete. A *sheet*, a *press*, a *run* and the *front door* are Story 4.5's words.

## Rulings taken under delegation — 25 December 2026

The owner's standing instructions of 24 December 2026 say that no session waits on a question. Five questions were the owner's. Each is set out under "For the owner's read" with every option's cost; here each is taken. **Read 1 and 2 first.**

**Delegated ruling 1: how a member withdraws the consent.** Options: A, by deleting the account, and the sheet says so; a control of its own waits for a story of its own; B, this story records a withdrawal too, and Story 8.1's screen gets the button; C, the sheet says nothing of it.
- **Taken: A.** **Why:** B needs an answer nobody has given: what happens to the words already kept. C leaves out what the law wants said before somebody consents.

**Delegated ruling 2: whether signing in to a platform asks for a complete front door.** Options: A, no; B, yes; C, no, but somebody refused for their age is refused there too.
- **Taken: A.** **Why:** the front door is "Everything a member passes before the first model turn" (prd:95), and a sign-in to a platform has no model turn in it. The member is told what the platform receives on Story 4.4's own screen, at the moment they say yes to it.

**Delegated ruling 3: who is asked again when the recipients change.** Options: A, every member, at any change of the list; B, only when a company is added; C, nobody: the notice changes and no more.
- **Taken: A.** **Why:** it is what 4.5's rulings do for the terms and the suitability statement, and one rule needs no list of what counts as a change.

**Delegated ruling 4: how the recipients sheet and the consent are recorded.** Options: A, an event for each, by a changeset to Appendix C, and the consent record beside the second; B, both as consent records alone; C, no record of the recipients sheet.
- **Taken: A.** **Why:** being told is not consenting, so B would put a false word on the first. A consent record can also be read only through its key, which is destroyed at its date while the person may still be a member (4.5's ruling 6). C is against the text, which wants the version the member accepted.

**Delegated ruling 5: whose words the consent is.** Options: A, the scaffold's own fixed text; B, a fourth document that the operator writes.
- **Taken: A.** **Why:** the documents an operator writes are listed in Appendix C and the consent is not among them (prd:1329). It says what the instance does, and the instance knows that better than the operator.

## For the owner's read

**Already settled by the record, so not put.**
- **The order of the sheets** (prd:95; ux:47-53): recipients fifth, place sixth, consent seventh.
- **The consent is asked for under wellbeing alone** (epics:95-96).
- **The company that hosts the instance and its database is not on the list.** D-14 names four channels and it is not one (4.1's "Already settled"). The operator's own privacy notice can name it.
- **The lawful basis and the Article 9 condition are the operator's** (prd:390; CCR-38). This story records a consent. It does not say that consent is the condition the operator relies on.
- **The names come from the operator's records and no list reads them** (4.1's ruling 4).

**Ruling 1: withdrawal** (AC 3).
- **Option A (recommended).** **Cost:** withdrawing means losing the account, which is harder than pressing one button was. The GDPR says "It shall be as easy to withdraw as to give consent" (Article 7(3)), so **counsel should see this before a real member is served.** Until Story 8.4 is built the sentence on the sheet is not yet true in the app. **It needs a story of its own;** the shape I would give it is a button under "AI and your data" that records the withdrawal, closes sessions until the member consents again, and leaves the kept words to a second question.
- **Option B.** **Cost:** a route here that no screen uses, a third kind in the consent record, a change to Story 8.1's text, and an answer about the kept words.
- **Option C.** **Cost:** a consent given without being told that it can be withdrawn.

**Ruling 2: signing in to a platform** (no AC; 4.4, 4.5 and 4.6 left the question here).
- **Option A (recommended).** **Cost:** somebody whom the age gate refused can still use this instance to sign in to the operator's community site, and a platform can hold an identifier for somebody who accepted no terms here. Whom the platform admits is then the platform's own rule.
- **Option B.** **Cost:** somebody who wants the community site and never the mentor must attest that they are suited to a mentor, and on a wellbeing instance consent to it.
- **Option C.** **Cost:** an adult who mistyped a date of birth, whose account is shut for good (4.6's ruling 1), loses the community they may have paid for as well.

**Ruling 3: asking again** (AC 1, AC 2).
- **Option A (recommended).** **Cost:** adding a platform that ten members use asks all of them again, and so does correcting a company's name. An operator who sets up a speech host after launch asks everybody. Members may learn to press without reading.
- **Option B.** **Cost:** a member's accepted version is no longer the list they are under, and the gate has to compare lists and not versions.
- **Option C.** **Cost:** a company starts to receive a member's words, and the member finds out only by opening the notice.

**Ruling 4: the records** (AC 3, AC 4, AC 5).
- **Option A (recommended).** **Cost:** a changeset. The consent then runs in the same order in two logs, as the terms do, so 4.5's finding holds for it too: until the key is destroyed, somebody with the whole database can match the two. A member's event log shows that they were on a wellbeing instance.
- **Option B.** **Cost:** as above; and somebody who deletes their account and signs up again with the same address would find the old consent standing, since the key holds the address.
- **Option C.** **Cost:** nothing shows that a member was told.

**Ruling 5: the consent's words** (AC 3).
- **Option A (recommended).** **Cost:** the operator cannot fit it to their own case or to their counsel's wording, and it is in English only. Counsel's changes come through the supplier. The words are in decision 4: **please have counsel read them.**
- **Option B.** **Cost:** a changeset to Appendix C and to the console's contract, and an operator who could write a consent to anything.

## What the tree holds that the acceptance text assumes

1. **The stories before this one are designed and not built.** At 65f48a5 Stories 3.4 to 3.8 and 4.1 to 4.7 are `ready-for-dev`; 3.2 and 3.3 are done. This story stands on `core.Party`, `MayServe` and the parties in use (4.1); `TermsName` and the platforms and the provider among the parties (4.4); `core.FrontDoorNext`, `core.TextVersion`, the fixed texts, `app.FrontDoor`, `Missing()`, `FrontDoorEvents`, `AcceptTerms`, `front_door_events`, the notice's written section, the routes and `Sheet.svelte` (4.5); `AgeState` (4.6); `MayEnter`, the step `location` and `PlaceAtStart` (4.7); the floor table (3.8). **Each of those names is to be read again on the merged tree before Group A** (task P1).
2. **The parties in use come from the draft too.** 4.4's decision 11 has them "from the served snapshot **and** from the head draft", so that an operator can record a platform's terms before it is served. A member's sheet may show the served ones alone. Decision 2.
3. **Three parties are named by the environment and not by a revision:** the model vendor (until Story 5.4), the voice service's host and the mail relay (4.1's fact 4). Their names, though, stand in their records, which are in the revision.
4. **Nothing yet stops a member's front door on an instance whose model vendor has no record.** Such an instance cannot name who receives a member's words. Decision 3.
5. **`consent_record_consent_kind_bound` takes `special_category` already** (4.5's decision 6), and nothing writes it. `event_type` stays open. So the two new events need no change to a CHECK.
6. **`front_door_events` and its index know three kinds of event** (4.5's decision 6). An event of a fourth kind would be written and never read, and the member asked for ever.
7. **The conversation role was to have a reader of its own.** 2.5, 4.5 and dw:263 say so. The band and the place are on the member's row, which that role may not read, and 4.7 answers a session's start from the identity role's store. Decision 7.
8. **Two things of the retired client end here** (dw:57): a permission sheet with no body, whose code is in the archive, and a check that the consent's wording names the vendor. The check comes back as a test (decision 4).

## Story

As a member,
I want to be told who receives what I say, and, on a wellbeing instance, to give explicit consent, before my first session,
So that I know where my words go, and nothing starts until I have agreed to everything the law asks.

## Acceptance Criteria

Word for word from epics.md, numbered here.

1. **Given** the configured model vendor, voice vendor if selected, and named processors
   **When** the member reaches front-door step 5
   **Then** it names each recipient class of conversation content and member identity, generated from configuration, and the privacy notice carries the same list (FR-48; CCR-39; D-14)
2. **And** a change of vendor or processor changes this text in the same revision (FR-48)
3. **And** in the wellbeing profile, step 7 records special-category consent with its version as a consent record (FR-32; CCR-38)
4. **And** a `core` function reports whether a member's front door is complete (disclosure, terms, adults-only statement, age band and signal, suitability attestation, recipients, location, and in wellbeing the consent), and the session start that Epic 5 builds refuses without it (FR-54)
5. **And** the recipients, disclosure, terms and consent wording, with the versions the member accepted, are served by a member endpoint, so the account screen can show them under "AI and your data" (EXPERIENCE.md M2, M11)
6. **And** a test member completes the full front door in each profile, and a test with each step missing is refused

**How each is read here.**
- **AC 1.** "The same list" is one function's answer, used in both places. "Configured" is in use and may serve: a party without a complete record receives nothing (4.1), so naming it would say something untrue.
- **AC 2.** The text is made from the served snapshot each time it is asked for, and stored nowhere. So a record, a platform, a provider and, from Story 5.4, a model change it in the revision that changes them. A party that the environment names (fact 3) changes it when the instance restarts, and its name comes with the revision that holds its record.
- **AC 4.** The adults-only statement and the age signal have the band as their record (4.5's ruling 4; 4.6's decision 5, whose CHECK lets no band stand without a signal). "Refuses without it" is Story 5.2's; this story hands it the answer.
- **AC 5.** The endpoint and no screen: the account screen is Story 8.1's.
- **AC 6.** "Each step missing" is seven records under wellbeing and six under teaching, each left out alone.

## The design, as this story leaves it

```text
docs/decisions/CHANGESET-recipients-and-consent-events-2026-12-25.md   APPLIED at A0
server/storage/schema/sql/schedule.json   the changeset's edit
server/core/
  recipients.go                     NEW: the recipients, their lines, the sheet's text
  frontdoor.go                      two steps; what is left by the records alone; the consent's text;
                                    the recipients in the notice's section
server/app/
  frontdoor.go                      the two presses; the gate for a session's start; what a member agreed to;
                                    the eighth thing
                                    the served parties that may serve, by name, from one read of `Served`
server/storage/
  member/                           AcceptTerms becomes RecordConsent
  schema/sql/<next>_front_door_complete.sql   NEW: the function and the index, for five kinds
server/transport/member/            one route; two steps in a press
server/cmd/instance/                wiring; the served parties apart from the draft's; two floor rows
server/cmd/lexiconcheck/            two sources more
server/cmd/seamcheck/               the route list
.github/workflows/ci.yml            the floor job names the new subtests
web/app/                            FrontDoor.svelte, copy.json
web/console/copy.json               one line for the Overview
docs/setup-guide.md                 one paragraph
```

### Decisions

1. **What is left is judged by one function, for the gate and for the screen.** `core.FrontDoorLeft(records, current) []Step` takes what is on record for the member and what is current, and gives every step that is left, in order. `core.FrontDoorComplete` is that list being empty.

   | Step | Left when |
   |---|---|
   | `disclosure` | there is no `disclosure` event, of any version |
   | `terms` | the newest `terms` version is not the current one |
   | `adults_only` | the age state is not `declared` |
   | `suitability` | the newest `attestation` version is not the current one |
   | `recipients` | the newest `recipients` version is not the current one |
   | `location` | `MayEnter` says `incomplete` |
   | `special_category` | the served profile is wellbeing, and the newest `special_category` version is not the current one |

   - **A current version that cannot be made is an empty one, and an empty one is always left.** So nothing served, or no model vendor that may serve, can never read as complete. With no profile served, `special_category` is left too.
   - **`FrontDoorNext` keeps 4.5's and 4.7's rule for the screen.** A member who has finished, which is an attestation and a declared country, is asked for `FrontDoorLeft`'s first. For anybody else only the run in hand counts, with the band as 4.6 has it.
   - **"Finished" does not change,** though 4.7 leaves it to this story. The place comes after the recipients, so a member who has declared one has passed every sheet but the consent.
   - **What follows for the consent.** A member who signed up under teaching and finds wellbeing served is asked for the consent alone, as 3.5 asks. A new member who stops at the consent sheet has a place on record, so they too are asked for the consent alone when they come back. **Cost:** that is a second exception to "the member starts at the first sheet they were asked for" (4.5's AC 9), beside the band (4.6's ruling 4). What stands is what they pressed yes to, each with its version.
   - **On the screen** a new member sees 1 to 6 of 6 under teaching and 1 to 7 of 7 under wellbeing. One who declined at the place sees 1 to 5 of 5, or 1 to 6 of 6.
   - A member who had finished before this story is asked for the recipients, and under wellbeing the consent.
   - **Rejected: a rule of its own for the gate.** Two rules for one question part company in time. The prototype held the two equal in every state.
   - **Rejected: a "complete" mark on the member.** A publish would have to clear it for everybody.
   - **Cost:** the gate asks the database at each session's start.

2. **The recipients.** `core.Recipients(parties []NamedParty) RecipientList` puts them in two groups and in 4.1's order of roles, then by name; two parties with one role and one name are one line.
   - **Who is handed in:** the parties in use of the **served** snapshot and the environment, never the draft's (fact 2). `cmd/instance` gives `app` a function from a served snapshot to those parties, unfiltered. `app` asks `MayServe` and `TermsName` for each, all from one read of `Served`, so that a list never mixes two snapshots.
   - **A platform is one thing with several parties,** and is named only if `MayServe` says yes for every one, as 4.4's decision 11 has it. Until then no member can sign in to it, and it receives nothing.
   - **Without a `model_vendor` there is no list:** no text, and an empty version, whoever else may serve. Decision 3.
   - **The lines,** fixed texts of `core`, with the party's name in the place of `{name}`:

     | Role | Group | Line |
     |---|---|---|
     | `model_vendor` | words | {name} runs the AI model. It receives the text of what you say, and writes the mentor’s replies. |
     | `voice_vendor` | words | {name} makes the mentor’s voice. It receives the words the mentor speaks. |
     | `gpu_host` | words | {name} runs the computers that listen and speak. It receives the sound of your voice and the words the mentor speaks. |
     | `mail_relay` | identity | {name} sends our emails. It receives your email address and your sign-in codes. |
     | `oidc_client` | identity | {name} is a platform you can sign in to from here. If you do, it receives an identifier made for it and, if you agree, your email address. |
     | `identity_provider` | identity | {name} can sign you in here. If you use it, it knows that you signed in here, and when. |

   - For the relay, the platform and the GPU host they say what AD-16 lets each receive (spine:187); the other three follow 4.1's lines in the console. A role with no line is an error at start, so that a new role cannot be left out of the sheet in silence.
   - **The sheet:** heading "Who sees your words". Its body, a paragraph each:
     - "This service sends some of what you say, and some of what identifies you, to other companies, so that it can work. Here is each of them, and what it receives."
     - "What you say in a session:", and that group's lines.
     - "What identifies you:", and that group's lines. When that group is empty its label is left out, and the first paragraph is "This service sends some of what you say to other companies, so that it can work. Here is each of them, and what it receives."
     - "When this list changes, we show it to you again before your next session."
   - **Its version** is `core.TextVersion` over the heading and the body as shown.
   - Any run of spaces, line ends or control characters in a name becomes one space, so that a name cannot begin a paragraph of its own.
   - **Rejected: naming only the classes** ("an AI model company"). It meets CCR-39's test and the letter of AC 1. But the PRD wants "each named processor the operator configures" (prd:511), and 4.1 asks the operator for the "Name members will see".
   - **Rejected: naming a party in use that may not serve, by its host.** It receives nothing.
   - **Cost:** the lists are paragraphs, and a screen reader does not count them. When a record becomes complete, or stops being so, the list changes and everybody is asked. A relay moved to a new host leaves the list until its record is published, and then comes back: two askings.

3. **Without a model vendor that may serve, the front door is closed,** for everybody, as it is when a document is missing (4.5's decision 7): there is no list to show and nothing to compare with.
   - `Missing()` gains an eighth thing, `model_vendor`, and the Overview its words. No other party is waited for: without a speech host there is no voice, and without a relay no code.
   - 4.6's and 4.7's places in the order of answers stand: closed for everybody comes first.
   - **Rejected: letting people sign up under a list with no model vendor.** They would be told that nobody receives their words, and be asked again at the first record.
   - **Cost:** if that record is withdrawn or its host changes, members who had finished see "This is not open yet". No session could start then anyway.

4. **The consent sheet,** step `special_category`, under wellbeing alone. Fixed texts of `core`:

   | Text | Words |
   |---|---|
   | heading | Your consent |
   | body | What you say here may show something about your health, your beliefs, your sex life or another private part of your life. The law gives that kind of information special protection. |
   | | If you consent, we use it to hold these sessions with you, and we keep your own words with your account. |
   | | What you say, or what the mentor says to you, goes to: {names}. |
   | | You do not have to consent. Without your consent, no session can start. |
   | | You can withdraw your consent at any time by deleting your account. Your words are then deleted. The record that you gave consent is kept for a set period. |

   - **`{names}`** are the names of the words group, in the sheet's order, each once, parted by a comma and a space. **Its version covers them,** so a new company that receives words asks for consent again, and a new mail relay does not. This is the retired check of dw:57, come back as a test.
   - **The primary button says "I give my consent",** and is the member's clear act; there is no box to tick. The quiet one, "I do not consent", is 4.5's decline.
   - **Rejected: consent worded as part of the terms.** A consent hidden among other matters is not one.
   - **Cost:** a list of names inside a sentence, which grows long with four companies. A name with a comma in it reads as two.

5. **The store.** 4.5's `AcceptTerms` becomes `RecordConsent(ctx, MemberID, kind core.ConsentKind, consent Pseudonym, version, until)`: the same three statements in the same transaction and order, the key, the event, the consent record. `core` holds the two pairs: `member_terms` with the event `terms`, `special_category` with the event `special_category`. A kind outside them is `ErrConsentKind`, before any statement is sent.
   - The recipients go through 4.5's `AppendFrontDoorEvent`, with no modality.
   - The retention date is the press plus the one period, for both kinds.
   - **Rejected: one key for a member's two consents.** 4.5's decision 5: a key is never changed.
   - **Cost:** counsel may want another period for this consent than for the terms. There is one variable.

6. **The migration.** The next free number after the newest on the merged tree, `<next>_front_door_complete.sql`:
   - `CREATE OR REPLACE FUNCTION front_door_events(p_pseudonym text)`, with the same signature, `STABLE`, a definer, its search path fixed as before: for each of the five kinds, the version of the row with the highest `chain_seq`, by a `LATERAL … ORDER BY chain_seq DESC LIMIT 1` over the array of kinds. Replacing keeps the owner and the grant (tried).
   - The index `event_log_front_door` dropped and made again, with the five kinds in its condition.
   - **The kinds stand three times:** in the function's array, in its condition, which the planner needs to take the partial index, and in the index. Each is a literal.
   - **What follows it:** the pin, the version test's name, and the shape test's index. No grant and no constraint.
   - **Rejected: `DISTINCT ON`,** which reads every disclosure a member was ever shown, one for each session. The form above reads five rows.
   - **Cost:** a later kind of front-door event needs a migration like this one.

7. **A session's start asks `app.FrontDoor.CompleteAtStart(ctx, MemberID) (bool, []string, error)`.** It reads the events, the age state and the place through the identity role's store, takes one read of `Served`, and gives `core`'s answer and the names of the steps that are left. **Only `true` with no error starts a session.** When the front door is closed for everybody (4.5's decision 7, and decision 3 here) the answer is `false` with no step, whatever is on record, so that the gate is never open while the screen says closed.
   - `cmd/instance` hands it to 5.2, whose code is `front_door_incomplete`. It is asked beside `PlaceAtStart`, which says whether the member may enter; this one says only whether they have answered.
   - **The conversation role gets no reader here.** AD-10 lets it read "the front-door events it needs" (spine:141), and with this it needs none. It would have to be given the band and the place as well, which are not its to read.
   - **Rejected: the answer kept with the sign-in.** It would be out of date at the next publish.
   - **Cost:** the session path stands on a function that uses another role's store, as it does for the place. A session that is open when the list changes goes on to its end, under the list the member accepted.

8. **The routes.** `POST /v1/front-door/pass` takes the two new steps with `step` and `version` and no other field. The sheets carry `heading` and `body`; `purpose`, `age`, `place` and `audio` are `null`. 4.5's tables hold as they stand, with 4.6's and 4.7's rows.

   One route is new, for the member audience:

   `GET /v1/agreements` → 200, `no-store`:

   ```json
   {"agreements": [
     {"kind": "disclosure", "heading": "…", "body": "…", "purpose": null, "version": "…", "accepted": "…"}
   ]}
   ```

   - **The kinds, in this order:** `disclosure`, `terms`, `recipients`, and `special_category` when wellbeing is served.
   - `heading`, `body`, `purpose` and `version` are what is current, by the same functions as the sheets: `heading` is `null` for the terms and `purpose` for all but the terms. All four are `null` when the text cannot be made. `accepted` is the newest version on record for this member, or `null`.
   - **It answers whatever state the front door is in,** closed or refused included: what somebody agreed to is theirs to see. 503 `not_ready`, 401 `signed_out` and 503 `unavailable` are 4.5's.
   - **Rejected: the text of an older version.** The instance holds one snapshot. Where the two versions differ, Story 8.1 says so.
   - **Cost:** for a day or two after a change a member sees new words beside an old version, until they pass the sheet. The disclosure is not asked again, so there it can last.

9. **The privacy notice's written section** gains, after 4.7's lines, the heading "Who receives what" and the recipients' two groups, by the same function as the sheet. When there is no list (decision 2), both are left out.
   - **Cost:** anybody can read there which companies the operator uses. CCR-39 wants it in the notice.

10. **The screens, in `web/app/`.** `FrontDoor.svelte` shows both steps with `Sheet.svelte`, paragraphs as text.

    | Sheet | Primary | Quiet |
    |---|---|---|
    | recipients | `front_door.understood` | `front_door.not_now` |
    | special category | `front_door.consent` | `front_door.no_consent` |

    | Key | Words |
    |---|---|
    | `front_door.understood` | I understand |
    | `front_door.consent` | I give my consent |
    | `front_door.no_consent` | I do not consent |

    - `web/console/copy.json` gains `console.overview.sign_up.missing_model_vendor`, "a complete, published processor terms record for your model vendor".
    - **The guide** gains a paragraph in "What members agree to": that the list is made from the published records, that a change asks every member again, and that no one can sign up before the model vendor's record is published.

11. **The floor table's two rows** (3.8's decision 18). No list in the epics names them (epics:932, epics:1470). FR-35's floor is every FR that Appendix A maps to a CCR, and these are two (prd:421, prd:1245-1246).

    | Item | By the console's route | In a snapshot's file | By a variable |
    |---|---|---|---|
    | the recipients sheet switched off | a field `recipients`, `off`: `unknown_field` | a file `configuration/recipients.json` | `INSTANCE_RECIPIENTS` |
    | the special-category consent switched off | a field `special_category_consent`, `off`: `unknown_field` | that key in `options.json` | `INSTANCE_SPECIAL_CATEGORY_CONSENT` |

    - The `floor` job names the new subtests.
    - **Cost:** an operator can still choose the teaching profile for a business that should have wellbeing, and then no consent is asked for. No test can tell.

12. **The log.** No new message, so the logger's lists stay as they are. `front door step recorded` and `front door declined` carry the two new steps, and `member sign-up closed` the word `model_vendor`. No name of a party is logged.

13. **The lexicon check** gains two sources (3.1's table): the recipients sheet's texts, with a made-up name in each line, and the consent sheet's.

### The tests

| Where | Test | Holds |
|---|---|---|
| `core` | `TestWhatIsLeftByTheRecords` | each step missing alone, in each profile; an old version of each but the disclosure, which any version meets; an empty current version is left, the consent's under wellbeing among them; a refused age is left; the consent never left under teaching |
| `core` | `TestTheScreenAndTheGateAgree` | every state of the records, in both profiles: with no run in hand, nothing left on the screen exactly when the gate is open |
| `core` | `TestWhatIsLeftOfTheFrontDoor` (4.5's) | gains two steps: the order in each profile; one who stopped after each sheet; one who finished before this story; one who finished under teaching and finds wellbeing |
| `core` | `TestTheRecipients` | a line for each of 4.1's roles, and an error for a role with none; the groups and the order; one name twice; an empty group; a name with a line end; the version changed by a name, by a party added and by one taken away, and not by the order they come in; with no `model_vendor`, no text and an empty version |
| `core` | `TestTheConsentNamesWhoReceivesTheWords` | the words group's names and no other, a company with two roles named once; its version changed by a new model vendor and not by a new relay |
| `core` | `TestTheFixedTexts` (4.5's) | gains the lines, the sheet's other words and the consent, byte for byte |
| `storage/member` | `TestTheFrontDoorIsRecorded` (4.5's) | gains both kinds: the consent's key, event and record under the right pseudonyms, for a member with an address and for a host-linked one, the record's kind and version equal to what was pressed; the recipients with no modality and no key; a kind outside the two is `ErrConsentKind` and not the database's refusal; a second consent makes a second key; both chains verify |
| `storage/member` | `TestTheNewestVersionIsRead` (4.5's) | gains the two kinds, and a member with a hundred disclosures |
| `storage/schema`, `isolationgate` | their pin, version, shape and functions' tests | decision 6; conversation still has no EXECUTE on `front_door_events` |
| `app` | `TestTheFrontDoorRuns` (4.5's) | gains the two presses, `number` and `total` in each profile, a list that changes between the read and the press (`front_door_moved`), a decline at the consent and what comes after |
| `app` | `TestSignUpWaitsForEverything`, `TestTheFrontDoorNeedsEveryDocument` (4.5's) | gain the eighth thing: closed for a new member and for one who has finished |
| `app` | `TestTheListIsTheServedOne` | a party with an incomplete record is not named, nor a platform with one of two hosts recorded; a publish that adds, renames or takes away a party changes the list, the notice and the version, all three |
| `app` | `TestCompleteAtStart` | each answer; new terms, a new list and a new profile served in between; a store that fails, nothing served, a missing privacy notice, no profile, and a withdrawn record of the model vendor are not `true`, for a member with every record |
| `app` | `TestWhatAMemberAgreedTo` | each kind; a version accepted and another current; closed; nothing accepted; teaching has three |
| `transport/member` | `TestTheFrontDoorRoutes`, `TestThePrivacyNoticeRoute` (4.5's) | gain the two steps, a field of another step with them (400), and the list in the notice, equal to the sheet's |
| `transport/member` | `TestTheAgreementsRoute` | the shape; `no-store`; signed out; another member's versions never |
| `cmd/instance` | `TestAMemberPassesTheFrontDoor` (4.5's) | becomes two subtests, `teaching` and `wellbeing`, each through every sheet by the routes, then `CompleteAtStart` is `true`; under teaching six sheets, one consent record, one key and four events; under wellbeing seven sheets, two consent records of the two kinds, two keys and five events |
| `cmd/instance` | `TestTheSheetNamesTheServedParties` | the real wiring: the model vendor, a speech host and the relay from the environment and a platform from the served snapshot are named; a platform in the draft alone, whose record is served, is not |
| `cmd/instance` | `TestASessionNeedsEveryStep` | AC 6: for each profile, a member with every record but one, for each in turn: `CompleteAtStart` is not `true` and names that step alone, and the read shows that sheet or, for a member who has not finished, the first one |
| `cmd/instance` | `TestDecliningLeavesNothingMore` (4.5's) | gains the two sheets |
| `cmd/instance` | every earlier test that makes a member through the real wiring (4.2's to 4.7's), by 4.5's helper | gains the model vendor's record in the served snapshot; those that walk the sheets, the fifth |
| `cmd/instance` | the floor table; the log scan | decision 11; the names of the parties planted, and in no line |
| `cmd/lexiconcheck` | its table's tests | two sources more, read with a made-up name in each line |
| `cmd/seamcheck` | `TestTheRouteListIsPinned` | one pattern more |

## Earlier instructions this story does not follow

- **2.5, 4.5 and dw:263 give the conversation role a reader of the front door's events.** It gets none (decision 7).
- **4.7's decision 6:** a new member sees 1 to 5 of 5. They see 1 to 6 of 6, or 1 to 7 of 7.
- **4.5's decision 8 and 4.7's decision 10:** sign-up waits for six things, then seven. It waits for eight (decision 3).

## Tasks / Subtasks

### Preconditions

- [ ] **P1.** Story 4.7 is on `main`, and with it 4.1 to 4.6: `git grep -n 'PlaceAtStart(' -- 'server/app/*.go'` and `git grep -n 'TermsName(' -- 'server/app/*.go'` each find a line. If either does not, stop: write `failed: Story 4.7 or 4.4 is not on main` to the result file and change nothing else. Then read on the merged tree every name of fact 1, and record each difference.
- [ ] **P2.** The newest migration's number and what other stories have since done to `front_door_events` and its index; how the parties in use tell the served ones from the draft's; whether Story 5.4 is merged, which moves the model vendor into the revision; `Missing()`'s words; the helper that serves a snapshot in `cmd/instance`'s tests; how the isolation gate's table holds the function.
- [ ] **P3.** The branch is clean and cut from `main`; both gates exit 0 on that tip; Postgres, Node and Docker as 3.2's P5 to P7 ask. The acceptance text, read again at the heading "Story 4.8".

### Working rules

3.2's "Working rules" hold here word for word: one commit per group, staged by name, the tree green at each; the scans and both gates before and after a commit; a scratch database of the session's own; the web build and its committed copy in one commit; the walk on local hosts only.

### Group A0: the changeset

- [ ] **A0.** Apply `docs/decisions/CHANGESET-recipients-and-consent-events-2026-12-25.md` with its checks, and change its status line as it says. If a write is refused, leave it, add it to the owner-queue file's acts, and stop before Group B: the two events rest on it. The sprint row reads `in-progress`.

### Group A: the texts and the rule (AC 1, 3, 4)

- [ ] **A1.** `core`: the recipients, the two sheets' texts, the consent kinds, and their sources in the lexicon check (decisions 2, 4, 5 and 13).
- [ ] **A2.** `core`: `FrontDoorLeft`, `FrontDoorComplete`, and `FrontDoorNext` upon them (decision 1).

### Group B: the schema and the store (AC 3, 4)

- [ ] **B1.** The migration, its pin, and the shape and version lists (decision 6).
- [ ] **B2.** `RecordConsent`, and 4.5's caller with it (decision 5).

### Group C: the front door runs (AC 1 to 5)

- [ ] **C1.** `cmd/instance` and `app`: the served parties that may serve, by name, from one read of `Served` (decision 2).
- [ ] **C2.** `app.FrontDoor`: the presses, the eighth thing, `CompleteAtStart`, what a member agreed to, the notice's list (decisions 3, 7, 8 and 9).
- [ ] **C3.** The routes and the pattern (decision 8).
- [ ] **C4.** The helper for the earlier tests; the floor rows and the `floor` job's names (decision 11).

### Group D: the screens (AC 1, 3)

- [ ] **D1.** The two sheets, the Overview's word; both builds and their committed copy (decision 10).
- [ ] **D2.** The guide's paragraph.

### Group E: proofs (AC 6)

- [ ] **E0.** AC 6's tests: `TestAMemberPassesTheFrontDoor` in both profiles and `TestASessionNeedsEveryStep`; `TestTheSheetNamesTheServedParties`; the log scan's plants (decisions 7 and 12).
- [ ] **E1.** The mutation table, each row both ways, in a scratch worktree.
- [ ] **E2.** The whole of 3.2's task G2, the lexicon check and the deploy check.
- [ ] **E3.** The walk, with 4.2's scratch command, in Chromium and in Firefox; record what each showed. The Overview with no record for the model vendor, and the front door closed; the record published. Under each profile: a new address through every sheet; a decline at the recipients, at the place and at the consent, and what comes next each time; a party added and a party renamed while a member is through, and the sheets that follow; teaching changed to wellbeing; the privacy notice before sign-in beside the sheet; `GET /v1/agreements` in the browser's own network panel; a list of six parties with names of 80 characters at 200% zoom and in a window 320 pixels wide; both sheets by keyboard alone.
- [ ] **E4.** The scans and both gates over the tip and the pushed range.

### Group F: the record

- [ ] **F1.** The Dev Agent Record: what P1 found, each decision that changed in the building, the walk, the mutation table's results.
- [ ] **F2.** `deferred-work.md`: dw:57 closed; dw:263 closed for this story and open for 6.8. New lines for what "Owed to later stories" gives.
- [ ] **F3.** The owner-queue file: what the walk leaves.
- [ ] **F4.** Status `review`; the sprint row. An unattended session leaves its pull request open, green and unmerged: the code review merges it.

## Guards made to fail on purpose — the mutation table

Each is broken once, the named test is seen red, and the break is undone.

| # | The break | Goes red |
|---|---|---|
| 1 | each of the seven rows of decision 1 dropped in turn | `TestWhatIsLeftByTheRecords`, `TestASessionNeedsEveryStep` |
| 2 | an empty current version taken as met | `TestWhatIsLeftByTheRecords` |
| 3 | the consent asked under teaching | `TestWhatIsLeftByTheRecords`, `TestAMemberPassesTheFrontDoor` (`teaching`) |
| 4 | the consent asked only where its version can be made | `TestWhatIsLeftByTheRecords` |
| 5 | `FrontDoorNext` given a rule of its own for the recipients | `TestTheScreenAndTheGateAgree` |
| 6 | an old disclosure asked again | `TestWhatIsLeftByTheRecords` |
| 7 | the consent put before the place | `TestWhatIsLeftOfTheFrontDoor` |
| 8 | the draft's parties handed in | `TestTheSheetNamesTheServedParties` |
| 9 | `MayServe` not asked | `TestTheListIsTheServedOne` |
| 10 | the list kept from the first snapshot | `TestTheListIsTheServedOne`, `TestCompleteAtStart` |
| 11 | the line for `gpu_host` taken out | `TestTheRecipients` |
| 12 | a line end left in a name | `TestTheRecipients` |
| 13 | the parties not sorted | `TestTheRecipients` |
| 14 | the relay named in the consent | `TestTheConsentNamesWhoReceivesTheWords` |
| 15 | the names left out of the consent's version | `TestTheConsentNamesWhoReceivesTheWords` |
| 16 | the withdrawal sentence taken out of the consent | `TestTheFixedTexts` |
| 17 | the function's array left at three kinds | `TestTheNewestVersionIsRead`, `TestAMemberPassesTheFrontDoor` |
| 18 | the function's order turned round | `TestTheNewestVersionIsRead` |
| 19 | the index's condition left at three kinds | the shape test |
| 20 | EXECUTE on the function granted to conversation | the grants' tests |
| 21 | the consent written as an event alone | `TestTheFrontDoorIsRecorded`, `TestAMemberPassesTheFrontDoor` (`wellbeing`) |
| 22 | the consent written as a record alone | `TestTheFrontDoorIsRecorded`, `TestAMemberPassesTheFrontDoor` (`wellbeing`) |
| 23 | the consent recorded with the kind `member_terms` | `TestTheFrontDoorIsRecorded` |
| 24 | a kind outside the two let through | `TestTheFrontDoorIsRecorded` |
| 25 | the model vendor not waited for | `TestSignUpWaitsForEverything`, `TestTheFrontDoorNeedsEveryDocument` |
| 26 | a store that fails answered as complete | `TestCompleteAtStart` |
| 27 | the notice's list made without the identity group | `TestThePrivacyNoticeRoute` |
| 28 | the agreements closed with the front door | `TestWhatAMemberAgreedTo` |
| 29 | the current version given as the accepted one | `TestWhatAMemberAgreedTo` |
| 30 | a field of another step taken with `recipients` | `TestTheFrontDoorRoutes` |
| 31 | a floor row's variable plant dropped | the floor table |
| 32 | a party's name in a log line | the log scan |
| 33 | a listed word in the consent | `lexiconcheck` |
| 34 | a platform named when one of its hosts may serve | `TestTheListIsTheServedOne` |
| 35 | a list made without a model vendor | `TestTheRecipients`, `TestCompleteAtStart` |
| 36 | the gate not asking whether the front door is closed for everybody | `TestCompleteAtStart` |

## Dev Notes

### Traps

- **"The teaching profile" is stored as `core`, and "wellbeing" as `teaching_profile`** (spine:276). A test for `teaching_profile` asks for the consent where it is due. Use the constants.
- **An empty consent version can mean "not asked" or "cannot be made".** Ask the profile and never the version. Row 4 holds it.
- **Two reads of `Served` in one answer** can come from two snapshots. Take one value and pass it down.
- **`CREATE OR REPLACE FUNCTION` cannot change the names or types of the columns returned.** Keep 4.5's. `REVOKE … FROM PUBLIC` need not be repeated, but the migrator makes its grants again at every run.
- **The partial index needs its condition in the query, word for word as an array of literals.** Without the second line on `event_type` in the function, Postgres reads the whole log.
- **The three statements in one order,** key, event, consent record, and READ COMMITTED (4.5's decision 4; dw:275 for the two logs).
- **`SELECT append_event_log(…)` returns a row for each member touched.** Count them: none means the member is gone.
- **A session writes `disclosure` events too** (Story 5.10), some of them with modality `audio`. The rule asks only that there is one.
- **The parties of the tests.** 4.1's record needs a day for the agreement and a host that covers the model endpoint's. The helper's snapshot needs both, or every front-door test ends at `front_door_closed`.
- **A platform with redirect addresses on two hosts is two parties** (4.4's decision 11), often with one name: one line.
- **The names are not the scaffold's copy.** Hand the lexicon check a made-up name. A real company's name may hold a listed word.
- **Never "terms record" alone** (spine:278), in code, copy or a test's name.
- **Scaffold copy** may not hold "safe", "approved", "certified" or "compliant". No copy says that a company protects anything.

### Testing standards

3.2's hold: Go tests beside what they test, database tests under `INSTANCE_REQUIRE_DB=1` with none skipped, no JavaScript test runner. Time is a clock the test sets.

### Outside documentation

None is pinned. Article 7(3) of the GDPR is quoted under ruling 1.

### References

- The acceptance text: the heading "Story 4.8" in epics.md. Its neighbours: Stories 4.1, 4.4 to 4.7, 5.2, 5.4, 5.7, 5.10, 5.11, 8.1, 8.2, 8.4 and 9.3.
- FR-32, FR-35, FR-48, FR-54, D-2, D-14 and Appendix C's Event log, Consent record, Content and Vendor and processor terms rows in the archived PRD (prd:389-390, prd:420, prd:510-511, prd:548-552, prd:892-905, prd:1017-1021, prd:1318, prd:1321, prd:1329, prd:1331). The front door's definition (prd:95).
- CCR-38 and CCR-39 (ccr:351, ccr:360).
- AD-9, AD-10, AD-16 and the conventions (spine:134, spine:141-142, spine:187, spine:276-278).
- M2's fifth and seventh steps and M11 (ux:51, ux:53, ux:57, ux:116-126).

## Owed to later stories

- **Story 5.2.** `CompleteAtStart`: anything but `true` with no error is `front_door_incomplete`. Its list of functions has a place for it.
- **Story 5.4.** The model vendor then comes from the served snapshot, and the list with it. A fallback vendor that members' words can reach is a party in use and is named; a judge's vendor that sees no member is not.
- **Story 5.7.** Publishing the GPU host's record asks every member again. Better before the first member than after.
- **Story 5.9.** The words for `front_door_incomplete`: the page reads the front door again and shows what is left.
- **Story 5.11.** `voice_vendor` among the parties in use; its line is here. The clone sample is the operator's own voice and is not in the member's line; its text asks for the sample to be named, so it adds that. The clone's words go in the disclosure.
- **Story 6.8.** The conversation role's reader of the latest session start (CCR-02), if that story needs one, with its own grant. This story gives that role none (dw:263).
- **Story 8.1.** `GET /v1/agreements`. Where `accepted` is not `version`, the screen says that the words have changed since. `privacy-notice` has the rest of "terms and privacy".
- **Story 8.2.** The two events by the pseudonym, and the consent's rows through every key.
- **Story 8.4.** Deleting the account is the only way to withdraw the consent, and the sheet promises that the words go with it. 4.5's finding on the order of the logs holds for this consent too.
- **Story 9.3.** The launch token's host is a named processor and "is named at the front door" (epics). If it brings a role, the role needs a line, or the instance does not start.
- **Story 11.5.** Its privacy template should not list the recipients again: the instance writes them below it.
- **A story nobody has yet:** a member withdraws the consent and keeps the account (ruling 1).
- **The owner.** Five rulings, one changeset, the consent's words with counsel, and the tests, in the owner-queue file.

## Dev Agent Record

### Agent Model Used

### Debug Log References

### Completion Notes List

### File List

### Change Log

- 25 December 2026: created by an unattended session under the owner's standing instructions of 24 December 2026, against 65f48a5. Five rulings listed for the owner's read and each taken under delegation; one changeset, written and not applied; the owner-queue file started. Status ready-for-dev.
