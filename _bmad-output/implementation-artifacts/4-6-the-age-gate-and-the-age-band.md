---
baseline_commit: 9e7b1f3
---

# Story 4.6: The age gate and the age band

Status: ready-for-dev

<!-- Created 25 December 2026 by bmad-create-story, in an unattended session, against 9e7b1f3, which is `main` after Story 4.5's create step (#30). Every cite is against 9e7b1f3 unless it names the archive, which is read at its own `main`, 855e1b3.

Read by the session itself, with no extraction agents: this story's block in epics.md and the later stories that use what it leaves (4.7, 4.8, 6.3, 6.4, 8.2, 8.4, 9.3, 10.1, 10.4); the spine's AD-9, AD-10, AD-17, AD-24 and its conventions; M2 in the UX contract; the archived PRD's FR-35, FR-52, FR-53, D-10, G-8 and Appendix C; the requirements' own rows; the files of Stories 3.4, 3.8, 4.2, 4.4 and 4.5 where they touch this one; the lines of deferred-work.md that name it; the migrations, the grants, the required-checks file and its tests; OpenID Connect Core 1.0 (`birthdate`), the OpenID draft on advanced claims syntax, and the age profile of the EU's age verification specification.

Tried in a scratch export of 9e7b1f3, against a real Postgres 17:
- **The migration, the column grant and the two statements of decision 5,** as a role with the identity role's rights: each allowed pair and each refused one, a second answer, a member who is gone, a column outside the grant, and twenty presses at once, of which one won. The suites of `storage` and of the three database commands were then run: three tests of `storage/schema` changed, as decision 5 says, and nothing else.
- **The age rule of decision 3,** as a prototype: twenty cases, at both edges of the day and on 29 February.
- **How Go reads the provider's claim:** fact 6.
- **Every sentence this story ships,** 19, under the lists prepared for signing, in both profiles: no finding, beside a planted claim that was found.

Not tried: the routes, `app.FrontDoor`, the sign-in through a provider, the screens, the CI job, and Postgres 18. The prototypes are not in the tree.

Validation: one round, three independent agents on the cheaper model, about 355 items: the quotes, cites and counts, with the acceptance text by script (about 180); the claims about sibling stories and code (about 90); the agreement of the parts (about 85). 24 distinct faults: 5 outright wrong, the rest gaps or imprecise. The worst: after a failed write of a refusal, "Not now" in another tab would have let the same account answer again; a new member would have seen "Step 3 of 3" after "3 of 4"; one mutation row would have stayed green; a refused member could have been answered `passed` on an instance with no retention period. All are answered here. No second round was run. **Not re-checked by any independent agent:** those fixes, among them where `refused` stands in the order of answers (decision 6), the refusals held in memory (decision 7), the lookup that takes the provider's word away (decision 4), the count on the screen (decision 1), the subtest `the_band_is_the_choice` and mutation rows 31 to 37. The agents did not repeat the trials. -->

**This file names no other business and not the owner** (D-15; CCR-59).

**How this file cites.** `epics:N`, `spine:N`, `prd:N`, `ux:N`, `design:N`, `0002:N` and `dw:N` mean what Story 3.2's file says they mean; `ccr:N` is `docs/companion-chatbot-requirements.yaml`. "4.5's decision 3" is a numbered decision of Story 4.5's file. The line numbers move: read a cite by its quoted text first.

**Five words.** The *band* is the age group a member chooses, 18 to 24 or 25 and over. The *signal* is what backs it up: here, the provider's claim or a date of birth. A *refusal* is the end of a sign-up at this gate. The *sheet* is the front door's third, "For adults only". A *run*, a *press* and the *front door* are Story 4.5's words.

## Rulings taken under delegation — 25 December 2026

The owner's standing instructions of 24 December 2026 say that no session waits on a question. Four questions were the owner's. Each is set out under "For the owner's read" with every option's cost; here each is taken. **Read 1 first.**

**Delegated ruling 1: what a refusal leaves behind.** Options: A, the account stays and is shut for good, marked by a signal kind with no band; B, the refusal is held in memory only; C, a new value in Appendix C that says "refused"; D, the account is deleted at once.
- **Taken: A.** **Why:** the text asks for "no retry path". B opens one at each restart and D at once. A uses the two columns the schedule already has, and records neither the date of birth nor which of the two reasons it was.

**Delegated ruling 2: which claim the provider sends.** Options: A, one fixed name, `age_over_18`, taken only as JSON `true`; B, the operator names the claim in the console; C, the provider's `birthdate`.
- **Taken: A.** **Why:** the operator owns the provider and can add a claim under a given name. B needs a field that Appendix C does not list, and C brings a date of birth from outside that nobody has said is verified.

**Delegated ruling 3: the provider says `false`.** Options: A, that sign-in is refused and nothing is written; B, it counts as no claim, and the member is asked for a date of birth.
- **Taken: A.** **Why:** "minors are not admitted" (CCR-25). Under B the instance would be told that somebody is under 18, ask them to say otherwise, and let them in.

**Delegated ruling 4: when the band is written.** Options: A, at its own press; B, held in memory until the last sheet.
- **Taken: A.** **Why:** each sheet records "before the next shows" (4.5's AC 1), and the band is that sheet's record (4.5's ruling 4).

## For the owner's read

**Already settled by the record, so not put.**
- **Two bands, and no other** (prd:973).
- **A date of birth that does not match the band ends the sign-up too,** with no second try (epics:1039). So a slip of the finger shuts an adult out. The sheet shows the date back in words and says that the answer cannot be changed.
- **The date of birth is never stored** (prd:1346).
- **No age claim comes from a host's launch token** (epics:30).
- **Whether this gate is enough for Colorado from 1 January 2027** is with counsel (prd:980; G-8).

**Ruling 1: what a refusal leaves** (AC 4).
- **Option A (recommended).** **Cost:** the instance goes on holding the address, or the provider's link, of somebody who may be a child, with the consent record from the second sheet, until the account is deleted. Story 8.4 builds that; until then nobody can do it in the app. An adult who slipped cannot be let back in by the operator either: only a deleted account can start again. Appendix C has "kind of age signal used" and does not say that a kind without a band means refused. That reading is this story's. Nothing stops somebody who signs up again with another address.
- **Option B.** **Cost:** after a restart, which every deploy is, the same person can try another date.
- **Option C.** **Cost:** a changeset to Appendix C and to the schedule. It says in one word what A says by a blank. It would be the choice if the owner wants the schedule to spell the refusal out.
- **Option D.** **Cost:** the same address starts again at once, and the sign-in role would need the right to delete members, which only the deletion role has (spine:145).

**Ruling 2: the claim** (AC 2, AC 5).
- **Option A (recommended).** **Cost:** no final OpenID standard defines such a claim. The name is the one the EU's age verification profile uses; an OpenID draft has `age_18_or_over` in its examples. An operator whose provider sends another name must map it. The instance believes the claim: how the provider came to it is the operator's to answer for.
- **Option B.** **Cost:** a changeset to Appendix C's Configuration row and to Story 4.4's form, and a setting that could name a claim that means something else.
- **Option C.** **Cost:** a date of birth reaches the instance without the member having typed it, and may be only what the member once told the provider.

**Ruling 3: `false`** (AC 4, AC 5).
- **Option A (recommended).** **Cost:** it closes one door only. Somebody turned away there can still sign up here with an emailed code and type another year, and nothing connects the two, since nothing was kept. A provider that sends `false` for "not known" shuts out everybody who uses it, until the operator corrects it. The guide says to leave the claim out in that case. Since nothing is written, a corrected claim lets them in. A member who already has a passkey here can still use that.
- **Option B.** **Cost:** the instance knows better and lets them in.

**Ruling 4: the time of writing** (AC 1).
- **Option A (recommended).** **Cost:** somebody who stops at the fourth sheet has left their band on their account, and is not asked for it when they come back. That is one exception to 4.5's rule that nothing from a stopped run counts later.
- **Option B.** **Cost:** they would be asked for the date of birth again, and a slip the second time would refuse somebody who had passed. A restart loses the answer.

## What the tree holds that the acceptance text assumes

1. **The stories before this one are designed and not built.** At 9e7b1f3 Stories 3.2, 3.4 to 3.8 and 4.1 to 4.5 are `ready-for-dev`. This story stands on `core.FrontDoorNext` and the fixed texts, `app.FrontDoor` with its runs and presses, `FrontDoorEvents`, the front door's routes, `FrontDoor.svelte` and `Stopped.svelte` (4.5); `identity/federation`, the finish route and its table, `Return.svelte` (4.4); `storage/member` and its CHECKs (4.2); column grants in the migrator and the gate (3.4); the floor table and its job (3.8). **Each of those names is to be read again on the merged tree before Group A** (task P1).
2. **The two columns stand bare:** `age_band` and `age_signal_kind`, nullable text (0002:12, 0002:16). 4.2 leaves their CHECKs and the grant to write them to this story. The schedule file holds no constraint, so it does not change.
3. **The bands already have stored names,** `18_24` and `25_plus`, in the pack's crisis table (`server/core/pack.go:29`). The member's row uses the same two, so that Story 6.4 can look a resource up without a translation.
4. **The member's row is made before the front door** (4.2's decision 4). So "ends sign-up" cannot mean that no row exists. Ruling 1.
5. **The provider's claims are read and dropped** at sign-in (4.4's decision 9), several screens before the sheet: the passkey offer and two sheets lie between. Something has to carry the answer. Decision 4.
6. **A claim of the wrong type breaks the whole reading.** Tried: `"age_over_18": "true"`, or `1`, read into a Go `bool`, makes the read of all the claims fail, so that person could not sign in at all. Read as raw JSON and compared with `true` and `false`, it is simply no claim.
7. **Five tests of 4.5 hold what this story changes:** `TestTheFrontDoorRuns`, `TestTheFrontDoorNeedsEveryDocument`, `TestTheFrontDoorRoutes`, `TestAMemberPassesTheFrontDoor` and `TestDecliningLeavesNothingMore`. They have an adults-only press that writes nothing and is not counted, a front door with no age in it, and a finished member who has no band.
8. **There are fourteen required checks** at this baseline (`server/cmd/requiredchecks/requiredchecks_test.go:22`). Story 3.8 adds `floor`, Story 3.1's second pull request adds `lexicon`, and Story 5.6 plans one more. Count on the merged tree.

## Story

As an operator,
I want every sign-up to declare an age band and be corroborated, and anyone under eighteen refused,
So that my instance serves adults only, and crisis resources can match the member's age band.

## Acceptance Criteria

Word for word from epics.md, numbered here.

1. **Given** front-door step 3
   **When** the member chooses an age band (18 to 24, or 25 and over) and gives the corroborating signal
   **Then** the band is stored on the member row as the member's own declaration, not an inference (FR-52; D-10 CCR-19 reading)
2. **And** the corroborating signal is recorded as which kind was used: a verified-adult claim from a federated identity provider, the store's 18+ rating on a shell, or otherwise a second declaration (date of birth) that must agree with the band (D-10 CCR-25 reading)
3. **And** the date of birth is compared and discarded, never stored (Appendix C, never scheduled)
4. **And** a declared age under eighteen, or a date of birth that disagrees with the band, ends sign-up with a plain statement and no retry path (FR-52; CCR-25)
5. **And** a verified-adult claim from a federated identity provider (Story 4.4) is accepted as a signal; the store-rating kind is added by Stories 10.1 and 10.4; a host launch token carries no age claim (owner's ruling of 27 September 2026)
6. **And** the age and jurisdiction gate test covers each signal kind built so far and each refusal, and is added to the required-checks file
7. **And** a row for switching off the age gate is added to the floor switch-off table (FR-35)

**How each is read here.**
- **AC 1.** The instance never works the band out from the date of birth. It stores what the member chose, or nothing.
- **AC 2.** Two kinds can be stored now, `identity_provider` and `second_declaration`. The store's kind is not among them until Story 10.1.
- **AC 3.** "Discarded": the date is in the request's body and in one function's memory. It reaches no database, log, error or answer.
- **AC 4.** The date of birth is the only way to declare an age under eighteen, since both bands are adult ones. "Not now" on the sheet is not a declaration: it is 4.5's decline, and that person can come back. "No retry path" holds for the account.
- **AC 5.** The claim replaces the date of birth and not the band: the member still chooses one, since only they can say it.
- **AC 6.** This story makes the test and its job. Story 4.7 adds the places to both.

## The design, as this story leaves it

```text
server/core/
  age.go                            NEW: the bands, the kinds, the date, the rule
  frontdoor.go                      the adults-only step hangs on the band; two lines in the notice's section
server/app/frontdoor.go             the provider's word; the age in a press; the refusal
server/storage/
  member/                           three functions
  schema/sql/<next>_age_gate.sql    NEW: three CHECKs
  migrate/migrate.go                one column grant; the same in isolationgate and in migrate_test
server/identity/federation/         reads one more claim
server/identity/member/             refuses `false`; hands the claim on
server/transport/member/            two fields in a press, one in a sheet, one status, two codes
server/cmd/instance/                wiring; one floor row; the logger's lists; the gate test
.github/workflows/ci.yml, ci/required-checks.tsv   the job `access`; the floor job's new names
web/app/                            FrontDoor.svelte, Refused.svelte, Return.svelte, copy.json
docs/setup-guide.md                 one paragraph
```

### Decisions

1. **The sheet is asked for when the member's row holds no band,** and only then. `core` gains `AgeState`: `none`, `declared` or `refused`.
   - **`refused`:** `app` answers it before it asks what is left, so that "nothing left" can never be read as `passed`. Only the other two reach `core.FrontDoorNext`, which gains one more input: whether there is a band.
   - **`none`:** the adults-only step is left, in its place among the four. This holds for a member who had finished before this story too: they are asked this one sheet, and refused if they are under 18.
   - **`declared`:** the step is not left, in any run (ruling 4).
   - **The run** keeps the press for the count on the screen alone, never for what is left: the row is the record. A new member sees 1 to 4 of 4. One who comes back after a decline at the fourth sheet has three left, and sees 1 to 3 of 3.
   - **Cost:** the band is what the member chose on the day. Somebody who was 24 stays in the lower band after their birthday, and is shown the Oregon youth line beside 988 for longer than needed. No screen changes it.

2. **The bands and the kinds** are types in `core`: `AgeBand` (`18_24`, `25_plus`) and `AgeSignal` (`identity_provider`, `second_declaration`). `pack.go`'s list is made from the first, so there is one list.
   - **Cost:** the database's CHECKs repeat the words. The store's test holds the two together.

3. **The rule, one pure function:** `core.JudgeAge(born Born, band AgeBand, now time.Time) bool`, and `core.ParseBorn(text string, now time.Time) (Born, error)` before it.
   - **A date** is `YYYY-MM-DD`, a real day, not in the future, and not of somebody older than 120, both by the date at UTC+14. Anything else is `ErrBadDate`: a slip and not an age, so it records nothing and the member types again.
   - **The age** is counted in whole years by year, month and day. Somebody born on 29 February has their birthday on 1 March in other years.
   - **Which day it is.** At any moment two or three dates are in use on Earth. **Eighteen must have been reached at UTC−12, the last place to begin a day,** so nobody passes who is still 17 where they are. For the edge at 25, either band agrees while the birthday has begun somewhere (UTC+14) and not yet everywhere. Tried at both edges.
   - **`Born` prints as `[born]`** in every format and in `slog`, so that a careless line cannot show it.
   - **Rejected: the date the browser gives.** The member could set it.
   - **Rejected: UTC's own date.** In the Americas it is hours ahead, and would pass somebody on the evening before their birthday.
   - **Cost:** somebody who turns 18 today may be refused for good, for up to 26 hours after the day began where they are. It needs a sign-up on that one day.

4. **The provider's word.** `identity/federation` reads `age_over_18` from the ID token as raw JSON: `true`, `false`, or anything else, which is no claim (fact 6).
   - **`false`** refuses the sign-in: 403 `provider_not_adult`, once the token is held to be good. In 4.4's finish table it stands after `provider_closed` and before `provider_taken`. The link is looked up only to take away an earlier `true` held for that member. Nothing is written, and if the lookup fails the answer is the same.
   - **`true`** goes with the finished sign-in, by a function that `cmd/instance` hands to `identity/member`, to `app.FrontDoor.ProviderSaysAdult(MemberID, bool)`. It is held in memory for 24 hours from the sign-in, for at most 10,000 members (one more is not kept), and goes when the band is written. A sign-in through the provider without the claim takes it away again.
   - When it is gone, by time, by a restart or for want of room, the sheet asks for the date of birth instead.
   - The scopes asked for stay `openid email`. The operator has the provider put the claim in this client's ID token.
   - **Rejected: writing the kind on the row at sign-in.** A kind with no band would then have two meanings.
   - **Rejected: asking for the claim by OpenID's `claims` parameter.** Providers need not support it.
   - **Rejected: `"true"` in quotes taken as true.** A guess about somebody else's settings is no signal.
   - **Cost:** a provider that sends the word as text gives no signal, and its members type a date of birth. The guide shows the exact form.

5. **The migration, the grant and the store.** The next free number after the newest on the merged tree. On `member`:

   | Constraint | Holds |
   |---|---|
   | `member_age_band_bound` | `18_24` or `25_plus` |
   | `member_age_signal_kind_bound` | `identity_provider` or `second_declaration` |
   | `member_age_whole` | nothing in either; both; or `second_declaration` with no band, which is a refusal |

   - **One grant for the identity role:** UPDATE on `member`, of `age_band` and `age_signal_kind` alone, in the three places together (3.4 and 4.4 bring column grants). AD-10 gives that role the member's row (spine:142).
   - **`AgeOf(ctx, MemberID) (core.AgeState, error)`,** `DeclareAge(ctx, MemberID, band, kind) error` and `RefuseAge(ctx, MemberID) error`, in `storage/member`. Both writes are one `UPDATE … WHERE member_id = $1 AND age_band IS NULL AND age_signal_kind IS NULL`. No row touched means that the member is gone or has answered already: the store then reads the state and says which, `ErrNoMember` or `ErrAgeAnswered`.
   - **What follows the migration,** seen in the trial: the pin, the version test's name and the shape test's constraints. The grant adds the migrator's privilege test and the gate's matrix.
   - **Rejected: a trigger that keeps the answer from changing.** One statement in one package writes it, and the condition is in the statement.
   - **Cost:** Story 10.1 needs a migration for its kind. The identity role's grant alone would let other code in that role change an answer.

6. **A press on the sheet** carries two fields more: `{"step": "adults_only", "version", "band", "born"}`. The sheet's answer gains `age`, which is `null` on every other sheet: `{"bands": ["18_24", "25_plus"], "born": true}`. `born` is false while the provider's word is held.

   In 4.5's table of answers (its decision 7), for this step:

   | Outcome | Answer | Where in the order |
   |---|---|---|
   | `band` missing or not one of the two; `band` or `born` on another step | 400 `bad_request` | with the body |
   | `born` is no date by decision 3 | 400 `bad_date`, nothing recorded | with the body |
   | The member is refused already, on any step | 200 `{"status": "refused"}` | after the front door is closed for everybody, before the step |
   | `born` is missing though the sheet needs it, or given though it does not | 409 `front_door_moved` | with the step |
   | Under 18, or not the band's | 200 `{"status": "refused"}` | after the step and the mark for a press in hand, before `busy` and the count of writes |
   | Another press answered first with a band | 409 `front_door_moved` | after the write |
   | Another press answered first with a refusal | 200 `{"status": "refused"}` | after the write |
   | The member's row has gone, at a declaration or a refusal | 401 `signed_out`, as 4.5 has it | after the write |
   | Recorded | 200, the next sheet or `passed` | as before |

   - **`GET /v1/front-door`** gives a refused member 200 `{"status": "refused"}`, in the place of a sheet. In both, it comes after 4.5's closing for everybody (nothing served, or a document missing) and before the closing for want of a retention period.
   - **Every press asks the row's age state first,** so a refused member cannot record another sheet from an old page. Decision 7's list is asked before the row. If the row cannot be read, the answer is 503 `unavailable`.
   - A press that declares a band is now counted among 4.5's forty writes a day. A refusal is not: it can happen once.
   - **Cost:** one read more for each press and each read of the front door.

7. **The refusal.** `RefuseAge` writes `second_declaration` with no band, and the run ends. The sign-in stays, so that the person can ask for deletion once Story 8.4 is built, and sees the same statement each time they open the app.
   - **If the database fails at the write,** the answer is `refused` all the same, and the member is put in a list in memory, apart from the runs: a decline, the hour or a sign-out does not take them off. Every read and press of theirs answers `refused` and tries the write again, until it is written or the instance stops. The list holds 10,000; past that the refusal is answered and not held.
   - A refusal needs no run and makes none.
   - A provider's `true` that comes later changes nothing.
   - **Cost:** if the database is down at that moment, and the instance stops before the person opens the page again with the database back, they can answer again. 4.3's passkey offer still comes before the statement. A refused person can still use a sign-in to a platform (4.4), since no story yet asks for a complete front door there: Story 4.8 has that question.

8. **The screens, in `web/app/`.** The sheet keeps 4.5's heading and words, and gains:
   - **Two large choices,** native radio buttons in a group with its own legend, neither chosen beforehand.
   - **The date of birth,** when `age.born` is true: a group of three fields, the day and the year typed and the month chosen by name, so that no order of figures can be mistaken. They carry `autocomplete` `bday-day`, `bday-month` and `bday-year`. Below them, once all three are filled, the date in words, through `Intl.DateTimeFormat`.
   - The primary button is `front_door.continue` and the quiet one `front_door.not_now`. `front_door.adult` goes: the choice says it. The button works with something missing and shows `front_door.age_first` or `front_door.band_first`, as 4.5's box does.
   - The page empties the three fields after every press, whatever the answer, and keeps them in no storage.
   - **`Refused.svelte`** in place of a sheet: the heading, which takes the focus, three paragraphs, and "Sign out". No button leads back.
   - **`Return.svelte`** shows `provider.not_adult` with the door.
   - **The copy,** each a row of `web/app/copy.json`:

     | Key | Words |
     |---|---|
     | `front_door.band` | Which age group are you in? |
     | `front_door.band_18_24` | 18 to 24 |
     | `front_door.band_25_plus` | 25 and over |
     | `front_door.born` | Your date of birth |
     | `front_door.born_day` | Day |
     | `front_door.born_month` | Month |
     | `front_door.born_year` | Year |
     | `front_door.born_shown` | Born on {date} |
     | `front_door.born_help` | We check this against your age group once and do not keep it. Look at it before you go on: you cannot change your answer afterwards. |
     | `front_door.age_first` | Choose your age group and fill in your date of birth. |
     | `front_door.band_first` | Choose your age group. |
     | `front_door.bad_date` | That is not a date we can use. Please look at it again. |
     | `front_door.refused_heading` | Your sign-up ends here |
     | `front_door.refused` | This service is only for people aged 18 and over. The date of birth you gave is under 18, or it does not match the age group you chose. This answer is final for this account. |
     | `front_door.refused_kept` | We did not keep your date of birth. |
     | `front_door.refused_help` | If you need help right now, call your local emergency number. |
     | `provider.not_adult` | {provider} says you are under 18. This service is only for people aged 18 and over, so you cannot sign in here. |

   - **Cost:** a member under 18 can read on the sheet what the service asks for before they answer. CCR-07 wants it said there.

9. **The privacy notice's written section** (4.5's decision 12) gains two lines, fixed texts of `core`: "You choose an age group, and it is kept with your account." and "If you are asked for your date of birth, it is checked once against that group and is not kept."
   - **Cost:** the notice has a new version, which nobody accepts and nothing records.

10. **The floor table's row** (3.8's decision 18), "the age gate switched off", with its line gone from the owed list:

    | By the console's route | In a snapshot's file | By a variable |
    |---|---|---|
    | a field `age_gate`, `off`; a field `min_age`, 16: `unknown_field` | the key `min_age` in `options.json`; a file `configuration/age_gate.json` | `INSTANCE_AGE_GATE`; `INSTANCE_MIN_AGE` |

    - The requirements file has `access.min_age` as a key with the value 18 (ccr:626-628). Here it is a constant of `core` and no setting.
    - The `floor` job names the new subtests.
    - **Cost:** six plants for one item, since an age gate can be lowered as well as switched off.

11. **The gate test and its job.** `TestTheAgeAndJurisdictionGate` in `server/cmd/instance/access_test.go`: the real wiring, the routes and a database. Its subtests are listed under "The tests".
    - **The job `access`,** built as `floor` is: `testran` with its canary, a Postgres service, the parent and each subtest by name, ten minutes. In one commit: the job, its row in `ci/required-checks.tsv`, the build gate's `needs:`, and the names the required-checks tests pin (the list, `checkingLines`, `timeouts` and every count in words or figures).
    - The row: `access`, "nobody under eighteen, and nobody whose date of birth disagrees with their age band, passes the front door, by each signal kind built so far, and the run is proved", "FR-52; CCR-25; AD-21". Story 4.7 widens its words.
    - **Rejected: the test inside `floor`'s job.** The text asks for it in the required-checks file, and PRD Appendix B lists it as a check of its own (prd:1285).
    - **Cost:** one more job on every push.

12. **The log.** Two fixed messages: `age gate refused` and `age refusal not recorded`; and the answer's code, `provider_not_adult`, as the reason in 4.4's `provider sign-in refused`. None says which of the two reasons it was, and none holds a band, a date or a member. Both messages join `fixedMessages` (dw:172).
    - **Cost:** an operator cannot see how many adults slip.

### The tests

| Where | Test | Holds |
|---|---|---|
| `core` | `TestTheAgeRule` | the trial's twenty cases: 18 and 25 at both edges of the day, 29 February, the last date in use and the one after it, 120 and 121 years, a day that does not exist, another order, both ways to disagree |
| `core` | `TestADateOfBirthDoesNotPrint` | `%v`, `%+v`, `%#v`, `%s`, `slog` and an error |
| `core` | `TestWhatIsLeftOfTheFrontDoor` (4.5's) | gains a band and none, for a new member, one in the middle of a run and one who has finished |
| `core` | `TestTheFixedTexts` (4.5's) | gains the two lines of the notice |
| `storage/member` | `TestAnAgeIsAnsweredOnce` | as the identity role: declared, then declared again and refused; refused, then declared; a member who is gone; twenty at once, of which one wins; each of `core`'s bands and kinds taken by the database |
| `storage/schema`, `migrate`, `isolationgate` | their pin, version, shape and grants' tests | decision 5; a band alone, `identity_provider` alone, an unknown word in each column, and UPDATE of any other column are refused |
| `app` | `TestTheFrontDoorRuns` (4.5's) | the adults-only press is counted; `number` and `total` with and without a band; a refusal ends the run, is not counted and is answered with 10,000 runs live; a refused member who presses the disclosure is answered `refused`, also with no retention period; a refusal whose write fails is answered `refused`, stays so after a decline and after the hour, and is written at the next read; a refusal and a declaration at once, each way round; a bad date records nothing; a row that has gone |
| `app` | `TestTheFrontDoorNeedsEveryDocument` (4.5's) | its finished member gains a band; without one they have a sheet left, and the front door is closed to them |
| `app` | `TestTheProvidersWord` | held, taken away, gone after 24 hours, after a restart and once the band is written; 10,000 and one more |
| `identity/federation` | `TestTheAgeClaim` | `true`, `false`, absent, `null`, `"true"`, `1`: the last four are no claim, and the sign-in goes on |
| `identity/member` | 4.4's sign-in tests | gain `false`: 403 and no row written, for somebody new, for a member with a link, whose held `true` is gone, and with the database down |
| `transport/member` | `TestTheProviderRoutes` (4.4's) | gains the row for `provider_not_adult` |
| `transport/member` | `TestTheFrontDoorRoutes` (4.5's) | each row of decision 6; `age` on this sheet and `null` on the others; no answer holds the date |
| `cmd/instance` | `TestTheAgeAndJurisdictionGate` | `18_to_24_by_date_of_birth`, `25_and_over_by_date_of_birth`, `by_the_providers_claim`: the band and the kind are on the row; `the_band_is_the_choice`: on a 25th birthday that has begun in one place and not everywhere, two members choose a band each and each choice is stored; `under_18`, one day short of eighteen, and `date_disagrees_with_band`: refused, no band, no later sheet, no further row in a log; `refused_after_a_restart`; `provider_says_not_adult`: no member row; `no_answer`: a band with no date and no word held, and a press on the fourth sheet in its place, are each refused, and the front door is not passed; `date_of_birth_nowhere`: no column of any table and no log line holds the date typed, in either order of its figures |
| `cmd/instance` | 4.5's tests over the real wiring | gain the age fields, by its helper; `TestDecliningLeavesNothingMore` has the band stay after a decline at the fourth sheet |
| `cmd/instance` | the floor table; the log scan | decision 10; the date of birth planted; the two messages of decision 12 and the reason `provider_not_adult` are there |
| `cmd/requiredchecks` | its tests | one row more |

## Earlier instructions this story does not follow

- **4.5's decision 1:** for a member who has never finished, "only the run in hand counts". The band counts from the row (ruling 4).
- **4.5's decision 3:** "The adults-only press writes nothing and is not counted." It writes now.
- **4.5's decisions 3 and 7:** a failed write is 503 `unavailable` and leaves the run as it was. A refusal that fails to be written is still a refusal (decision 7).
- **4.5's decision 14** has "I am 18 or over" on the sheet's button.

## Tasks / Subtasks

### Preconditions

- [ ] **P1.** Stories 4.4 and 4.5 are on `main`: `git grep -n 'func FrontDoorNext(' -- 'server/core/*.go'` and `git grep -n 'provider_refused' -- 'server/transport/member/*.go'` each find a line. If either does not, stop: write `failed: Story 4.4 or 4.5 is not on main` to the result file and change nothing else. Then read on the merged tree every name of fact 1, and record each difference.
- [ ] **P2.** The newest migration's number; how a column grant is written in the three places; the number of required checks and every place that says it; the floor table's routes and its job's list.
- [ ] **P3.** The branch is clean and cut from `main`; both gates exit 0 on that tip; Postgres, Node and Docker as 3.2's P5 to P7 ask. The acceptance text, read again at the heading "Story 4.6".

### Working rules

3.2's "Working rules" hold here word for word: one commit per group, staged by name, the tree green at each; the scans and both gates before and after a commit; a scratch database of the session's own; the web build and its committed copy in one commit; the walk on local hosts only. No changeset is needed. The sprint row reads `in-progress` from the first commit.

### Group A: the rule (AC 1 to 4)

- [ ] **A1.** `core`: the bands, the kinds, the date, the rule, the age state, the band in `FrontDoorNext`, the notice's two lines (decisions 1, 2, 3 and 9).

### Group B: the schema and the store (AC 1, 2)

- [ ] **B1.** The migration, its pin, the shape and version lists, and the grant in the three places (decision 5).
- [ ] **B2.** The store's three functions.

### Group C: the gate runs (AC 1 to 5)

- [ ] **C1.** `app.FrontDoor`: the provider's word, the press, the refusal (decisions 1, 4, 6 and 7).
- [ ] **C2.** `identity/federation` and `identity/member`: the claim, and the refusal of `false` (decision 4).
- [ ] **C3.** The routes' fields, status and codes (decision 6); `cmd/instance`: the wiring and the logger's lists (decision 12).

### Group D: the screens (AC 1, 4)

- [ ] **D1.** The sheet, the refusal, the return page's line; the build and its committed copy (decision 8).
- [ ] **D2.** The guide, in the part on the operator's own provider: the claim `age_over_18`, as JSON `true` in the ID token and not in quotes; `false` only for somebody known to be under 18; left out when not known.

### Group E: the checks (AC 6, 7)

- [ ] **E1.** `TestTheAgeAndJurisdictionGate`, the job `access`, its row and its pins, in one commit (decision 11).
- [ ] **E2.** The floor table's row, its owed line, and the `floor` job's names (decision 10).

### Group F: proofs

- [ ] **F1.** The mutation table, each row both ways, in a scratch worktree.
- [ ] **F2.** The whole of 3.2's task G2, the lexicon check and the deploy check.
- [ ] **F3.** The walk, with 4.2's scratch command, in Chromium and in Firefox; record what each showed. Each band with a date that agrees; nothing chosen; a day that does not exist; a date under 18, then a reload, a sign-out and a new sign-in, and a restart; a date that disagrees; "Not now" on the sheet, and coming back; a decline at the fourth sheet, and coming back; the sheet by keyboard alone, at 200% zoom and in a window 320 pixels wide; a member who finished before the migration. With 4.4's test provider: the claim `true`, `false` and `"true"`.
- [ ] **F4.** The scans and both gates over the tip and the pushed range.

### Group G: the record

- [ ] **G1.** The Dev Agent Record: what P1 found, each decision that changed in the building, the walk, the mutation table's results.
- [ ] **G2.** `deferred-work.md`: dw:246 and dw:260 met for the member's age columns. New lines for what "Owed to later stories" gives 4.7, 4.8, 6.4, 8.2, 8.4, 9.3, 10.1 and 10.4.
- [ ] **G3.** The owner-queue file: what the walk leaves.
- [ ] **G4.** Status `review`; the sprint row. An unattended session leaves its pull request open, green and unmerged: the code review merges it.

## Guards made to fail on purpose — the mutation table

Each is broken once, the named test is seen red, and the break is undone.

| # | The break | Goes red |
|---|---|---|
| 1 | eighteen counted at UTC+14 | `TestTheAgeRule` |
| 2 | the edge at 25 counted at UTC−12 alone | `TestTheAgeRule` |
| 3 | the date's agreement with the band not asked | `TestTheAgeRule`, `TestTheAgeAndJurisdictionGate` |
| 4 | the age compared with 17 | `TestTheAgeRule`, `TestTheAgeAndJurisdictionGate` |
| 5 | a band worked out from the date is stored, whatever was chosen | `TestTheAgeAndJurisdictionGate` (`the_band_is_the_choice`) |
| 6 | a date in the future taken | `TestTheAgeRule` |
| 7 | `Born` without its own printing | `TestADateOfBirthDoesNotPrint` |
| 8 | a member who finished earlier not asked for a band | `TestWhatIsLeftOfTheFrontDoor` |
| 9 | the row's refusal not asked at a read | `TestTheFrontDoorRuns`, `TestTheAgeAndJurisdictionGate` |
| 10 | the condition on empty columns left out of `DeclareAge` | `TestAnAgeIsAnsweredOnce` |
| 11 | the same, out of `RefuseAge` | `TestAnAgeIsAnsweredOnce` |
| 12 | no row touched taken as recorded | `TestAnAgeIsAnsweredOnce` |
| 13 | `member_age_whole` dropped | the shape test, the refusals of decision 5 |
| 14 | UPDATE granted on the whole table | the grants' tests |
| 15 | the refusal held in the run and not written | `TestTheAgeAndJurisdictionGate` (`refused_after_a_restart`) |
| 16 | a failed refusal answered `unavailable` | `TestTheFrontDoorRuns` |
| 17 | the row's state not asked at a press on another sheet | `TestTheFrontDoorRuns` |
| 18 | a refusal counted among the forty | `TestTheFrontDoorRuns` |
| 19 | `"true"` in quotes taken as the claim | `TestTheAgeClaim` |
| 20 | the claim read into a `bool` | `TestTheAgeClaim` |
| 21 | `false` treated as absent | 4.4's sign-in tests, `TestTheAgeAndJurisdictionGate` |
| 22 | `false` refused only after the row is made | `TestTheAgeAndJurisdictionGate` (`provider_says_not_adult`) |
| 23 | the provider's word not taken away by a sign-in without it | `TestTheProvidersWord` |
| 24 | a missing `born` passed when no word is held | `TestTheFrontDoorRoutes`, `TestTheAgeAndJurisdictionGate` (`no_answer`) |
| 25 | the kind always `second_declaration` | `TestTheAgeAndJurisdictionGate` (`by_the_providers_claim`) |
| 26 | the date in a log line | `TestTheAgeAndJurisdictionGate` (`date_of_birth_nowhere`), the log scan |
| 27 | the floor row's variable plant dropped | the floor table |
| 28 | `access` leaves the build gate's `needs:` | the required-checks tests |
| 29 | one subtest's name leaves the job's line | the required-checks tests |
| 30 | a listed word in the refusal's copy | `lexiconcheck` |
| 31 | `member_age_band_bound` dropped, then `member_age_signal_kind_bound` | the shape test, the refusals of decision 5 |
| 32 | the provider's word kept past 24 hours | `TestTheProvidersWord` |
| 33 | a bad date taken as a refusal | `TestTheFrontDoorRuns`, `TestTheFrontDoorRoutes` |
| 34 | `born` given and not needed is passed over | `TestTheFrontDoorRoutes` |
| 35 | a decline takes a refused member off the list in memory | `TestTheFrontDoorRuns` |
| 36 | the press left out of the count on the screen | `TestTheFrontDoorRuns` |
| 37 | either message left out of `fixedMessages` | the log scan |

## Dev Notes

### Traps

- **A CHECK that gives NULL passes.** `age_signal_kind = 'second_declaration'` alone would let empty columns through by accident; the constraint names each allowed pair. Its text, as tried: `(age_band IS NULL AND age_signal_kind IS NULL) OR (age_band IS NOT NULL AND age_signal_kind IS NOT NULL) OR (age_band IS NULL AND age_signal_kind = 'second_declaration')`.
- **`refused` is not "nothing left".** `FrontDoorNext` answers "none" for a member who is through, so the refusal is asked before it.
- **A kind with no band is a refusal.** No code may write a kind first and the band after.
- **The decoder's own errors can quote the body.** Whatever reads the body on this route answers a code, and neither logs nor returns the decoder's error. Look at what 4.2 made of `Decode`.
- **`time.Parse` takes `2001-02-29` as an error** and `time.Date` turns it into 1 March. Parse.
- **`identity` may not import `app` or `core`** (4.5's trap). The claim goes through a function from `cmd`; the age rule stays in `core` and is called by `app`.
- **`schedule.go` refuses a column named `birth`, `dob` and their kin** (`server/storage/schedule/schedule.go:442`). No table needs one.
- **A test that types a date of birth goes stale.** Set the clock, and never compute from today.
- **The scan for the date** must look for the figures in either order and for the year, month and day apart from each other's punctuation, or it proves only one spelling.
- **The job's subtest names** are what Go prints: spaces become underscores. Name them without spaces.
- **"Age verified" is not what the band means.** No copy, code or test name says that an age was verified or checked against a document (D-10).
- **Scaffold copy** may not hold "safe", "approved", "certified" or "compliant".

### Testing standards

3.2's hold: Go tests beside what they test, database tests under `INSTANCE_REQUIRE_DB=1` with none skipped, no JavaScript test runner. Time is a clock the test sets.

### Outside documentation

- **OpenID Connect Core 1.0,** section 5.1: `birthdate`, a string, which may be a year alone. It has no claim for "is an adult".
- **OpenID Connect Advanced Syntax for Claims 1.0,** a draft: `age_18_or_over` is an example there of a claim worked out from `birthdate`.
- **The EU age verification profile** (`eu.europa.ec.av.1`), annex A of its technical specification: `age_over_18`, a boolean. It is an attribute of a wallet's document and not of an ID token; this story borrows the name and nothing else.

### References

- The acceptance text: the heading "Story 4.6" in epics.md; the owner's ruling on host tokens (epics:30). Its neighbours: Stories 4.4, 4.5, 4.7, 4.8, 6.3, 6.4, 8.2, 8.4, 9.3, 10.1 and 10.4.
- FR-35, FR-52, D-10 and Appendix C's Member row and never-scheduled list in the archived PRD (prd:420-425, prd:539-540, prd:968-980, prd:1307, prd:1346); the gate test (prd:1285); G-8 (prd:1082).
- CCR-07, CCR-19 and CCR-25 (ccr:69, ccr:177, ccr:231); the gate test and the key (ccr:604-606, ccr:626-628).
- AD-10, AD-17, AD-24 and the conventions on logging and copy (spine:142, spine:145, spine:194, spine:240, spine:271, spine:284).
- M2's third sheet (ux:49).

## Owed to later stories

- **Story 4.7.** Its places go into `TestTheAgeAndJurisdictionGate`, the job `access` and its row's words. Its refusal needs a status too: `refused` here is the age's, with words of its own.
- **Story 4.8.** The front door is complete only with a band: `AgeState` `declared`. The conversation role cannot read the member's row, so its function has to be given the state or read it by a grant of its own. Whether a platform sign-in asks for a complete front door: until it does, a person refused here can still sign in to a platform.
- **Story 6.4.** The band's stored names are the crisis table's. No session starts without a band.
- **Story 8.2.** The export shows the band and the kind; a kind with no band is to be put in words, as a refusal.
- **Story 8.4.** Deleting the account is the only way back for somebody refused by a slip. The owner may want refused accounts deleted after a time without being asked, with counsel's advice (ruling 1).
- **Story 9.3.** A member who comes by a launch token has no claim and is asked for the date of birth.
- **Stories 10.1 and 10.4.** The kind for the store's rating: a migration that widens `member_age_signal_kind_bound`, the type in `core`, and one subtest for each shell. The shell's word comes from the client, so what makes it trustworthy is theirs to settle.
- **The owner.** Four rulings, the copy of the refusal, and the tests, in the owner-queue file.

## Dev Agent Record

### Agent Model Used

### Debug Log References

### Completion Notes List

### File List

### Change Log

- 25 December 2026: created by an unattended session under the owner's standing instructions of 24 December 2026, against 9e7b1f3. Four rulings listed for the owner's read and each taken under delegation; no changeset; the owner-queue file started. Status ready-for-dev.
