---
baseline_commit: 72dc4b1
---

# Story 3.8: Markets, operator options and the floor shown as fixed

Status: done

<!-- Created 25 December 2026 by bmad-create-story, in an unattended session, against 72dc4b1, which is `main` after Story 5.2's create step (#21). Every cite is against 72dc4b1 unless it names the archive or a branch; the archive is read at its own `main`, 0fe4d38.

Read by the session itself, with no extraction agents: this story's block in epics.md and the later lines that use what it stores (4.5, 4.7, 4.8, 5.2, 6.2 to 6.4, 6.6, 6.9 to 6.11, 11.1, 11.2, 12.6); the spine's AD-10, AD-13, AD-14, AD-20, AD-27 and its conventions; the UX contract's rows and floor section; the archived PRD's FR-10, FR-22, FR-29, FR-34, FR-35, FR-53, FR-56, NFR-6 and Appendix C; the requirements file's rows; Story 2.6b's decisions and what it left to this story; Stories 3.1 to 3.7 and 5.2 where they touch it; `compose.go`, `pack.go`, `config.go`, the schedule, the migrations and the workflow.

Tried in a scratch export of Story 3.1's branch: `Compose` on the tree's pack with nine overlays (fact 4); an unknown `INSTANCE_` variable refused by `load`, and what that broke (fact 6); a typed overlay error; every draft copy row under the prepared lists; crisis names and a statement read as operator copy (Ruling 5).

Validation: two rounds, on the cheaper model. Round 1, three independent agents, about 350 items: every quote, cite and count; the claims about the other stories; the agreement of rulings, decisions, tests, tasks and mutation table with each other and with the code. 43 distinct faults, 13 of them outright wrong (among them two stored lists that a later pack could deadlock, a floor test that `config.Load` would refuse in CI, a body limit smaller than its own bounds, one rule with two sentences, and three mutation rows no test would catch); none in a quote from the governing text. Round 2, run because of those, one agent, 105 items, on the parts the fixes had changed: 10 faults, 1 outright wrong (a test that sent a locale the save cannot carry). All 53 are answered here. **Not re-checked by any independent agent:** the fixes of round 2, which are decision 8's error type and table, decision 12's path for a new pack, the phone, text-line and web-address rules, and one row of the tests. The agents ran no test; the trials are the session's own, and it ran the reworded copy through the lists again. -->

**This file names no other business and not the owner** (D-15; CCR-59).

**How this file cites.** `epics:N`, `spine:N`, `prd:N`, `ccr:N`, `ux:N`, `design:N`, `schedule:N`, `dw:N` and `3-1:N` mean what Story 3.2's file says they mean. "3.2's decision 9" is a numbered decision of Story 3.2's file, and so for the others. "Example Line" and "555 0100" are made up.

## Rulings taken under delegation — 25 December 2026

The owner's standing instructions of 24 December 2026 say that no session waits on a question. Seven questions were the owner's. Each is set out under "For the owner's read" with every option's cost; here each is taken.

**Delegated ruling 1: what serving a market means.** Options: A, a closed list: only a member who declares a served market may sign up, and with none chosen nobody can; B, the list feeds the crisis locale gate and turns nobody away; C, as A, but an instance that has chosen none serves every market the pack covers.
- **Taken: A.** **Why:** the operator "may add entries and restrict markets in the console" (prd:336), and a list that turns nobody away restricts nothing.

**Delegated ruling 2: routing restrictions.** Options: A, left to Story 6.2; B, stored and checked here with no control; C, a full control here; D, a changeset that adds them to this story's text.
- **Taken: A.** **Why:** this story's When line names four things and routing is not one. A route restricted to `none` has no defined answer yet, which is 6.2's to settle (2-6b's note to 6.2). The words "(Story 3.8)" in 6.2's text (epics:1321) stay, and 6.2 builds the restrictions itself.

**Delegated ruling 3: the spend ceiling's default.** Options: A, 50 US dollars a UTC day until the operator changes it, from 1 to 10000, with no way to have none; B, no ceiling until one is set; C, no session starts until one is set.
- **Taken: A.** **Why:** a ceiling protects only if it is there before the operator thinks of it. **For the owner:** the figure is this story's own guess. Look at it again when Epic 5 shows real costs.

**Delegated ruling 4: how an environment variable's switch-off "fails at start".** Options: A, the instance refuses to start with any set `INSTANCE_` variable it does not know; B, it refuses a written list of names; C, it ignores them, and the test shows the floor unchanged.
- **Taken: A.** **Why:** the criterion says "each fails at start or at write" (epics:931). Under C nothing fails, and B misses the next name.

**Delegated ruling 5: whether the word lists read the operator's crisis additions.** Options: A, no: they are held to their form, to key shapes and to the crisis rules; B, yes, as other operator copy.
- **Taken: A.** **Why:** "fixed statements are exempt" (epics:804), and in the trial the lists refused honest services: "Suicidal helpline", "Eating disorder support line", "Addiction Counselling Service".

**Delegated ruling 6: the privacy notice's generated section.** Options: A, a `core` function derives it from the revision's own option values whenever the notice is shown; B, its text is stored as a file in each revision.
- **Taken: A.** **Why:** a derived text cannot differ from the options beside it. The notice itself is Story 4.5's.

**Delegated ruling 7: one story or two.** The sprint file flags this story's size. Options: A, one; B, the floor table and its required check as a second story.
- **Taken: A.** **Why:** the table's plants go through the fields built here, and options should not ship without the test that holds the floor.

**Delegated ruling 8: the word for the third fixed option** (taken by the develop step, 25 December 2026). The acceptance text calls it "strict: no voiceprints". The forbidden-dependency scan refuses that word anywhere in the code, the copy table included, because a product that never makes one has no reason to name it. Options: A, say the same thing in other words; B, let the scan pass the word in the files that show the option; C, put the word together from parts, so that the scan does not see it.
- **Taken: A.** The tab reads "Strict: nothing that recognises a member by voice", with the reason "Nothing in this build can recognise a member by voice." The option's name in code is `strict_no_voice_identity`, and its privacy sentence is "This service does not make or keep anything that can recognise a member by voice."
- **Costs.** A: the tab's words differ from the acceptance text's, and mean the same. B: a safety scan gets its first exception, and the next use of the word in those files is not seen. C: works round a gate, which no session may do.
- Decisions 11 and 18 below still show the older words.

## For the owner's read

**Already settled by the record, so not put.**
- **The ceiling is US dollars for one UTC day, and a restart starts the count again** (5.2's Ruling 3).
- **Approval words in the operator's own copy are a sixth option,** refused by default (3.1's Ruling 4; prd:414). The epics line gains it when Story 3.1's development applies its changeset.
- **An overlay that a later pack refuses stops serving, and the console says why** (3.4's Ruling 6).
- **An operator's statement is not served until it is signed** with a key made in Story 6.3 (epics:1339).

**Ruling 1: what serving a market means** (AC 1).
- **Option A (recommended): a closed list.** **Cost:** a new operator must choose a market before anyone can sign up, and Story 4.7 takes on a refusal its text does not name.
- **Option B: only the gate reads it.** **Cost:** someone in a country with no crisis entry signs up, and in a crisis gets the fallback that names no service.
- **Option C: unset means all the pack covers.** **Cost:** a later pack that covers a new country opens it without the operator deciding.

**Ruling 2: routing restrictions.**
- **Option A (recommended): Story 6.2.** **Cost:** 6.2 brings its own file, field and control, by this story's pattern.
- **Option B: stored, no control.** **Cost:** a stored field nothing reads or writes.
- **Option C: a full control.** **Cost:** an operator could set a route to a state in which a member in distress gets no answer.
- **Option D: a changeset.** **Cost:** C's, and a governing edit.

**Ruling 3: the ceiling's default** (AC 7).
- **Option A (recommended): 50 a day.** **Cost:** a busy instance stops new sessions until the operator raises it. Fifty may be too low or too high: nothing has been measured.
- **Option B: none.** **Cost:** the first bill is the first warning.
- **Option C: refuse until set.** **Cost:** one more step before a first session.

**Ruling 4: unknown variables** (AC 8; fact 6).
- **Option A (recommended): refuse them.** **Cost:** a misspelt or left-over variable stops the instance at start, and so does going back to an older build after setting a variable only the newer one knows. The log names the variable. A name without the prefix is ignored, as today.
- **Option B: a list of names.** **Cost:** it holds only what somebody thought of.
- **Option C: ignore.** **Cost:** an operator who sets a switch believes it worked.

**Ruling 5: the word lists and crisis texts** (AC 1, AC 2).
- **Option A (recommended): not read.** **Cost:** a claim such as "the best clinic in town", typed as a service's name, is stored. The tab asks for the service's own name.
- **Option B: read.** **Cost:** real services cannot be listed, and a statement that tells a member to see a doctor is refused in some languages and not in others.

**Ruling 6: the privacy section** (AC 5).
- **Option A (recommended): derived.** **Cost:** an old revision's section is read by running the function over it. No option an operator can change today touches data handling, so the section says the same in every revision.
- **Option B: stored.** **Cost:** a second copy of a fact, which can go stale.

**Ruling 7: one story or two.**
- **Option A (recommended): one.** **Cost:** a large pull request, in eight groups that can each be reviewed.
- **Option B: two.** **Cost:** a time between them in which a setting ships and the floor test does not.

## What the tree holds that the acceptance text assumes

1. **The write path is designed and not built.** At 72dc4b1 Stories 3.1 to 3.7 are not on `main` as code. Story 3.3 reached it while this file was written; it changes nothing said here, and the workflow's line numbers have moved. Every name below that is theirs is **to be read again on the merged tree before Group A** (task P1): from 3.1 the registry, `CheckKind`, `ApprovalWordsPermitted`, the rule statements; from 3.2 `app.Writer`, `Save` and its seven steps, `Change`, `Refusal`, `Invalid`, the table of fields, the checks record; from 3.4 `Publisher` and `Served.Current()`; from 3.5 the path table with a reader for each path, `CheckSnapshot`, and the store over two file tables; from 3.6 `Finding.Label`.
2. **The compose function is built, and nothing calls it with an overlay** (`server/core/compose.go:55`). It takes crisis entries, statements, closures and routing restrictions, and answers `ErrOverlayMalformed` or `ErrOverlayWeakens` with the table and the row in the text alone (`:41`).
3. **The schema needs no new field.** The Configuration row has "option values", "break-prompt length", "markets" and "instance spend ceiling" (schedule:173-175, schedule:180), the Pack overlays row has the additions (schedule:204), and the event log has "option change" (schedule:74). `overlay_file` stands bare (`0002_scheduled_tables.sql:173`): no grant, no path rule, no hash rule.
4. **What `Compose` did in the trial, on the tree's pack.**
   - Accepted: an Australian entry; five French statements; a closure of `US-IL` for both profiles, though the pack closes it for wellbeing alone.
   - Weakens: the US entry with no service in it; a second "988 suicide & crisis lifeline"; `US-IL` set to `enter`; any `en-GB` statement, since the pack covers English.
   - Malformed: four of the five French statements.
   - `Compose` stops at the first fault, resources before statements before closures, and no table's rules read another table (`:62-76`).
   - **Accepted, and wrong: a closure of `UK`.** The code is `GB`. The pack's rules read a code's shape and not whether it exists (`server/core/pack.go:48-51`), so such a closure would close nothing.
5. **The pack covers one country.** Its crisis table has `US` and the country-unknown row `ZZ`, in English; its statements are `en` and `en-US`; its one closure is `US-IL` for wellbeing. An operator who serves Australia or the United Kingdom, as UJ-2 does, must add entries for them first.
6. **An unknown variable is ignored today.** `load` walks its table and looks at no other name (`server/config/config.go:552`). With Ruling 4's refusal in the trial, three tests of `server/cmd/instance` failed, because `INSTANCE_TEST_RUN_MAIN` is itself such a name: `TestMainRefusesAMissingDatabaseURL`, `TestMainRefusesAShortSecret`, `TestMainRefusesABadLogLevel`. `INSTANCE_REQUIRE_DB` and `INSTANCE_REQUIRE_PASSWORD_AUTH`, which CI sets, would do the same to a test that calls the real `config.Load`. `DATABASE_URL`, which CI also sets, is refused there already, as a credential (`:556`). Not run, because the trial had no database.
7. **Nothing enforces most of what is stored here.** The front door is Epic 4, sessions Epic 5, the break prompt 6.10, the no-decision rule 6.9. This story stores, checks, shows and serves the values. "Owed to later stories" says who reads each.
8. **Nothing dormant ships.** No feature of this build is switched off by configuration, so "strict: no dormant capability" has nothing to remove yet. It is stored and shown, and the tab says so.

## Story

As the owner acting as operator,
I want to set my markets, crisis additions and options, and see plainly which safety rules I cannot change,
So that I configure what is mine to decide, and no setting can switch off the floor.

## Acceptance Criteria

As the epics give them (epics:922-933; the story statement is epics:916-918). The numbering is this file's own. Each criterion drops the epics' "Then" or "And", opens with a capital and ends with a full stop. No other word differs.

**Given** the Markets and safety tab and the compose function from Story 2.6b
**When** the operator sets served markets, adds crisis resource entries, adds operator statements for markets the pack does not cover, or adds do-not-enter decisions

1. **AC 1.** The served markets are stored as configuration (Appendix C), and each other change is stored as an overlay and passed through the `core` compose function, which refuses deleting or blanking a pack crisis entry, altering a pack statement's text, or removing or weakening a pack do-not-enter (FR-22, FR-53; AD-14).
2. **AC 2.** An operator statement for an uncovered market passes the crisis locale checks available at this point, and is marked as needing the operator-statement key before it can be served (Epic 6).
3. **AC 3.** The break-prompt length can be set shorter than sixty minutes and never longer, and the prompt cannot be switched off (FR-29; D-12).
4. **AC 4.** The options are shown with their defaults: "no decision-extracting turn" (off), "strict: no dormant capability" (off), and "strict: no emotion inference", "strict: immediate waveform deletion" and "strict: no voiceprints" shown as fixed on in this milestone (FR-34; D-5).
5. **AC 5.** Every option change is a revision, writes an `option_change` event, and, where it touches data handling, updates the privacy notice's generated section in the same revision (FR-34).
6. **AC 6.** Floor items appear as fixed text with their reason, never as controls (UX-DR16).
7. **AC 7.** The instance spend ceiling is set here and shown on the Overview (NFR-6; AD-27).
8. **AC 8.** A table-driven test plants a switch-off through a revision field and an environment variable for each floor item that exists at this point: a blanked crisis entry, removing a pack do-not-enter, lengthening or disabling the break prompt, an extra schema field and a third-party tag; each fails at start or at write (FR-35).
9. **AC 9.** The table is built so that each later story adding a floor item adds its row (disclosure 4.5 and 5.10, terms and attestation 4.5, the age gate 4.6, the jurisdiction gate 4.7, the routing policy 6.2, the scope refusal 6.9), and Story 11.1 adds the setup-agent write path as a third route for every row.
10. **AC 10.** The floor switch-off table is added to the required-checks file.

**How each is read here.**
- **AC 1.** "Markets the pack does not cover" is, for a statement, a language the pack has no statement in (2-6b's decision 6). The pack covers English everywhere, so an Australian needs an entry and no statement.
- **AC 2.** The checks of decision 6. Story 6.6's gate is the full one.
- **AC 4.** With the approval-words option beside them, as FR-34 has it (prd:414).
- **AC 5.** An option is "A setting the operator may switch on or off in the console" (prd:108): the three of decision 4. Markets, the length, the ceiling and the overlays are revisions without this event.
- **AC 8.** "Through a revision field" is shown twice: by the console's own route, and by a snapshot's files, through the two functions a publish, a start and CI call (decision 12).

## The design, as this story leaves it

```text
server/core/
  places.go          NEW: the countries, the languages, the regions of four countries
  markets.go         NEW: Markets, its kind, the coverage rule
  limits.go          NEW: Limits, its kind, the bounds and the defaults
  options.go         NEW: Options, its kind, the option table, the privacy section
  overlayfiles.go    NEW: the three overlay kinds: forms, readers, contact rules; CheckOverlays
  compose.go         a typed error; no rule changes
  kinds.go, manifest.go   the kinds registered; four rule statements new and one replaced; six path rows
server/config/config.go   an unknown INSTANCE_ variable is refused
server/app/
  write.go           nine fields, four members of Change, the reasons, the event's mark
  markets.go         NEW: the tab's read
  Served, Publisher  the snapshot's overlays; markets, limits and options
server/storage/      one migration; the third file table; the event inside the save; the grants in three places
server/transport/console/   two routes; the Overview's row
server/cmd/instance/floor_test.go   NEW: the floor switch-off table
server/cmd/seamcheck/       the route list
server/cmd/lexiconcheck/    CheckOverlays over `content/`
.github/workflows/ci.yml, ci/required-checks.tsv   the job `floor`
docs/setup-guide.md   what a left-over variable does
web/console/         MarketsAndSafety.svelte, Overview.svelte, tabs.ts, api.ts, copy.json
server/transport/web/static/   rebuilt and committed
```

No pack file changes, and no governing document.

### Decisions

1. **Nine fields of the one write path, in six files.** Each file is one kind, with one check, one form and one strict reader (spine:280).

   | Field | `Change` member | File | `change_kind` |
   |---|---|---|---|
   | `markets` | `Markets []string` | `configuration/markets.json` | `configuration` |
   | `break_prompt_minutes`, `spend_ceiling_usd` | `Text`, digits | `configuration/limits.json` | `configuration` |
   | `no_decision_turn`, `no_dormant_capability` | `Text`, `on` or `off` | `configuration/options.json` | `configuration` |
   | `approval_words` | `Text`, `permitted` or `refused` | `configuration/options.json` | `configuration` |
   | `crisis_resources` | `Resources` | `overlays/resources.json` | `overlay` |
   | `crisis_statements` | `Statements` | `overlays/statements.json` | `overlay` |
   | `closures` | `Closures` | `overlays/jurisdictions.json` | `overlay` |

   - A list is saved whole, and an empty list is an absent file. A limit or an option cannot be cleared: it is set to another value.
   - **An absent file means the defaults,** by one function for each. A save that names the value already in force, stored or default, is `Unchanged`: no revision and no event. A limits or options file always holds every key.
   - The overlay files have the pack files' JSON shape, without `key_id` and `signature`; dates are `YYYY-MM-DD` (3-1's note to 3.8). The readers refuse an unknown key, a missing one, trailing data, and bytes that are not their own form, each by an error of its own that names the key.
   - **Bounds:** 60 rows of services with five services each; 20 languages of statements, each text at most 1,000 characters; a name, an hours line and a text line of 80 characters; a phone of 30; a web address of 200 bytes. Markets and closures are bounded by the lists of decision 2, since no row may occur twice.
   - **The save route takes 524,288 bytes,** a second exception to 64 KiB. At four bytes a character the largest services list is about 390 KB and the largest statements list about 410 KB.
   - `transport` may not import `core`, so the three list members are `app`'s own types.
   - **Rejected: a save for each row.** Two rows that need each other, five statements for a start, could never be saved.
   - **Cost:** two tabs editing one list collide on the parent, and the second reads again (3.2's decision 10).

2. **Places.** `core` holds the 249 ISO 3166-1 codes, copied from the public-domain `iso3166.tab` of the IANA time zone database, release 2026f; the two-letter ISO 639-1 language codes, whose source and date the developer records; and the regions of four countries: the United States (50 and `DC`), Canada (13), Australia (8), the United Kingdom (4). A code outside its list is refused, so `UK` is. Elsewhere the operator closes the whole country.
   - The page names countries and languages by the browser's `Intl.DisplayNames`, and the regions from the copy table. That interface also names codes that are not countries, so it never decides.
   - **Cost:** a new country, or a region elsewhere, needs a code change.

3. **The limits.** `core.MaxBreakPromptMinutes` is 60 and is the default (prd:372); the least is 5, this story's own figure, so that a prompt is not a nuisance. The ceiling is whole US dollars, 1 to 10000, default 50 (Ruling 3).
   - A text that is not a whole number is `Invalid`. **A whole length outside 5 to 60 is a refusal under CCR-31,** in the refusal block, because UX-DR16 asks for it of a bounded field. A ceiling out of range is `Invalid`: no rule of the floor is broken.
   - No key says whether the prompt is on. The reader refuses 0, 61, a missing length and a key such as `break_prompt`.

4. **The options.** `Options` has three stored values: `no_decision_turn` (off), `no_dormant_capability` (off), `approval_words` (refused). The three strict options that are fixed on are a constant list with their reasons. They have no stored field, and a file that names one is refused.
   - **`approval_words`** reaches the checks from the snapshot itself: `Save` passes `ApprovalWordsPermitted` from the head's options, and `CheckSnapshot` reads it from the files it is given, so a publish and CI agree with the save.
   - **Setting it back to refused** re-checks every file, as a profile switch does (3.5's decision 4), and lists every passage that no longer passes. The option then stays permitted.
   - The five words come to the page from the pack's list, never from the copy table: scaffold copy may not hold them.
   - **The option table** has a row for each of the six: its field or "fixed", its default, its reason, and for one that touches data handling, a sentence.

5. **`Save`, for these fields.** 3.2's seven steps, with these parts:
   - Step 1: the verified pack is needed as well as the lexicon; without it, `ErrChecksUnavailable`.
   - Step 2 reads the forms, row by row in the order given and within a row in the form's order; the first fault is the answer. `Invalid` gains `Row`, counted from 1, and these words, each with its line in the copy table: `too_many_rows`, `duplicate_row`, `not_a_country`, `not_a_region`, `not_a_language`, `no_name`, `no_contact`, `not_a_phone`, `not_a_web_address`, `not_a_day`, `statements_missing`, `not_a_whole_number`, `out_of_range`, `not_a_choice`, `bad_row`. 3.2's words serve the rest. A row with no service in it passes this step when the pack holds its country, language and one of its bands, so that `Compose` answers it; any other is `no_contact`.
   - Step 5, for the three overlay fields: `Compose` over the pack and **the changed list alone**, then the coverage rule. For `markets`: the coverage rule. For an option or a limit: decisions 3 and 4.
   - **Why the changed list alone.** A later pack can refuse a stored service and a stored statement at once. If a save composed all three files, each list would be refused for the other's fault, and neither could be mended. The three are composed together at a publish.
   - `ErrOverlayWeakens` is a finding: the passage is the operator's own row, `Label` its number, or for a statement its language; the rule is the table's: CCR-19 for resources, CCR-18 for statements, CCR-27 for closures. `ErrOverlayMalformed` is `Invalid`, `bad_row`: step 2 should have caught it. `Compose` counts from 0, and counts each statement; the operator's row is worked out from it. `Compose`'s error becomes a type, `OverlayError{Sentinel, Table, Row, Detail}`, with the same text and an `Unwrap`, so nothing parses a message.
   - **The checks record** gains two words, `compose` and `coverage`. Markets record `shape`, `coverage`; a limit or an option `shape`; services and statements `shape`, `key_shapes`, `compose`, `coverage`; closures `shape`, `compose`. A profile switch, and `approval_words` set back to refused, record `shape` for each of the six files: nothing in them depends on the profile.
   - Key shapes are read in every text of a list; a hit is withheld as 3.2 has it.

6. **A statement.** The five identifiers for one language, all or none, stored under the bare two-letter code. Beside `Compose`'s rules:
   - **No run of three or more digits (`unicode.IsDigit`, so of any script), no `://` and no `www.`,** in any case: a refusal under CCR-20, because one text is given in every country and where the country is not known.
   - At least one letter in each text and in each service's name, not counting the letters that show as blank (U+115F, U+1160, U+3164, U+FFA0): else `statements_missing` or `no_name`. This meets dw:307 for operator rows.
   - Both are in the kind's check, so a file is held to them too.
   - The operator types the text alone. `Save` sets the revision: 1 for a new statement, one more than the head's when its text changed. A language taken out and written again starts at 1; 6.3's signature covers the text, so an old signature does not fit a new one.
   - **The mark.** The tab's read gives each operator statement `needs_key: true`, from what composing gives (`Operator` true and no signature). It is not stored, so Story 6.3 clears it by signing. The tab reads: "Not served yet. This statement needs your statement key, which is made in a later step."
   - **Cost:** nothing here reads what a statement says. A wrong one is the operator's, and the tab says who should write it.

7. **A crisis service.** A name, at least one of a phone, a text line and a web address, an hours line if there is one, and the day the operator read the service's own page. These settle dw:308 for operator rows; the pack's rows keep the pack's rules.
   - A phone: digits, spaces, brackets and hyphens, a plus sign first if any, at least two digits, at most 30 characters. A text line: at least one letter or digit, no web address in it. A web address: `https://`, a host of two or more labels of lower-case ASCII letters, digits and inner hyphens, the last not all digits, no port, and a path of printable ASCII with no percent sign. `Save` lower-cases the scheme and the host first, as 3.2 does the domain. **Cost:** a page whose address needs a port or a percent sign is refused, and the operator gives the site's front page. The kind's check holds all of this, for a file too.
   - **The day may not be in the future,** by the `Writer`'s clock and the earliest time zone (UTC+14). It is read at the save alone: `core` holds no clock, and a day cannot become future later.
   - The page shows the pack's services for the same country beside the form, so that a look-alike name is seen (dw:306).

8. **The coverage rule** (FR-22; CCR-19). Each served market must have, in the composed table, for each of the two age bands, an entry with a service, in a language that has a full set of statements, the pack's or the operator's. A markets save is held to it for every market in the list. A resources or statements save is refused only for **a served market it leaves uncovered that was covered before.** At every save, and in the tab's read, the composed table is the pack, the changed list if there is one, and each other stored list that composes with the pack by itself; one that does not adds nothing. Publishing, serving and CI hold every market to it (decision 12).
   - **The refusal** is a type, `UncoveredError{Country, AgeBand, Language}`, so that serving can tell it from `Compose`'s. Its finding is CCR-19, with the country's code as passage and label, and the field saved, or `markets` at a publish.
   - So a served market's last entry cannot be removed: the refusal names the market. That is FR-22's "A console attempt to delete a served market's entry is refused" for the operator's own rows; the pack's cannot be removed at all.
   - An unsigned operator statement counts. Until 6.3 signs it no member is served it, and 6.6's gate reads the signature.
   - **A served market the operator or the pack also closes** is not refused. The closure wins, and the tab says "You also close this country below, so its members are refused."
   - The tab lists the markets that can be chosen now, and says what the others lack.

9. **Closures.** A row is a country, or a country and a region. Its file's row is `do_not_enter`, for both profiles, with no condition and no provision, so a change of profile opens nothing. `core` fills in all of that. The route's body has no place for a decision.
   - A row that the pack already closes for the stored profile is kept, and the tab says "The pack already closes this place for your profile. Your row keeps it closed if the profile changes." (2-6b's note).

10. **The event.** An option save that stores a revision appends `option_change`, version the new revision's identifier, last in the save's own transaction, which is READ COMMITTED because the append refuses any other (`0003_append_only_logs.sql:79`). No pseudonym, no session, and not which option: the revision holds that.
    - **Cost:** the save holds the event log's lock to its commit. If the append fails, the save fails.

11. **The privacy section.** `core.PrivacyOptions(Options) []string` gives the sentences of the options that touch data handling, in the table's order. Today three, all from the fixed ones: "This service does not infer a member’s emotions."; "A member’s audio is discarded once it has been turned into text."; "This service does not make or keep a voiceprint." Story 4.5 or 4.8 shows them from the served snapshot. A test adds a made-up option that touches data and sees the section change with it.

12. **Publishing, serving and CI.** `core.CheckOverlays(pack, files) (Pack, error)` reads the snapshot's files, composes the pack with all three lists, applies the coverage rule and returns the composed pack. 3.4's `Publish` and serving call it where they call `Compose` today, and `lexiconcheck` calls it after `CheckSnapshot`, with the pack in the tree (3.4's decision 11).
    - At a publish, what it refuses is 422 with the finding of decision 5. At serving, nothing is served and the console says why, as 3.4's Ruling 6 has it for a refused overlay; an uncovered market adds the reason `market_uncovered`. 
    - **A new pack that refuses a stored list, or uncovers a served market, first turns the update's own CI red,** since `lexiconcheck` runs over `content/` with that pack. The message names the list or the market. The update is then neither merged nor deployed, and the old build goes on serving. The operator mends the list on the old build, publishes, and takes the update. Where the old pack still needs the list, as with French statements the new pack now has, the operator takes `FR` out of the markets first and chooses it again after the update. Serving nothing is what happens if a build is deployed all the same.
      - **Cost:** members in France cannot sign up between the two publishes.
    - **A file no reader takes** cannot come from this build's save, so at a publish it is 3.4's store fault, 500. If a later build's reader is stricter, its story says what becomes of older files; until then the tab treats such a list as one the pack refuses: it adds nothing, and a save replaces it whole.
    - The tab's read says which stored lists the instance's own pack refuses: "The pack no longer accepts this list: {detail}. Mend it here before you publish."
    - `Served` gains the markets, the limits and the options, swapped with the rest under its one lock. Nothing here reaches a member before it is published, and the tab says so.

13. **The store.** One migration, at the next free number: `overlay_file_path_bound`, 3.5's path rule with a first segment of `overlays`, and `overlay_file_sha256_bound`. The console role gains SELECT and INSERT on `overlay_file` in the two places a grant lives, the migrator's list and the isolation gate's expected set (the create step's text said three; the review counted two). The head, the carry and the manifest cover a third table, each statement a literal that names it.

14. **Unknown variables** (Ruling 4). After the dependency and the credential refusals, `load` walks the environment and refuses the first name, in byte order, that begins `INSTANCE_`, has a value that is not all space, and is in neither table: `ErrUnknownVariable`, naming the variable and never its value. The migrator does not: it holds no floor setting.
    - `TestMain` in `server/cmd/instance` unsets `INSTANCE_TEST_RUN_MAIN` before it calls `main`, and a test that uses the real `Load` opens its database first, then sets `DATABASE_URL`, `INSTANCE_REQUIRE_DB` and `INSTANCE_REQUIRE_PASSWORD_AUTH` to empty with `t.Setenv`. In the other order the database test skips.
    - The setup guide gains two sentences beside its table of variables.
    - A setting under another prefix is not read by anything: `config.Load` is the only reader of the environment (spine:216), which the seam check holds.

15. **The routes.** `GET` and `POST /v1/console/markets`, each through `g.guard(`. The save is 3.2's `{"parent", "field", "value"}`, `value` a string or a list by the field, decoded with unknown keys refused at every depth. A field the table does not hold is 3.2's `unknown_field`, whatever its value. The read gives the head's values, the defaults and bounds, the pack's rows for the page, the markets covered now, the marks, the fixed items and the words of the approval list.

16. **The Overview.** A row "Spend ceiling": "{amount} US dollars a day" from the served snapshot, absent when nothing is served; and "In your draft: {amount} US dollars a day" when nothing is served or the draft differs, the default if none is stored. Under it: "What you spend follows the model you choose, the length of your knowledge base and the GPU you run." The day's sum needs Story 5.2's count, so that story adds it.

17. **The tab.** `MarketsAndSafety.svelte`, one group for each of: markets, crisis resources, crisis statements, places you do not enter, break prompt, options, spend ceiling. Each has its own "save draft". Floor items are text, with no input, button or disabled control: "Always on, at most 60 minutes (CCR-31)."; the three strict options, "Fixed on in this milestone."; the pack's crisis rows, statements and closures; "What is stored about a member is fixed. No setting adds a field (CCR-28)."; "No third-party tag, analytics or advertising code runs in any page (CCR-40)."
    - The seven fixed blocks, each marked `data-floor`: the break prompt, the strict options, the pack's services, the pack's statements, the pack's closures, the stored fields, the tags.
    - **The rule statements,** one for each identifier, as 3.1 has them. CCR-18, in place of 3.1's, which knows no operator's statement: "A crisis statement is fixed text, shown word for word and never written by a model. Where the pack has one for a language, the pack’s is the one shown." CCR-19: "Every market you serve has a crisis resource for each adult age band, in a language that has a crisis statement. What the pack lists cannot be removed, blanked or replaced." CCR-20: "A crisis statement names no service, number or address, because it is also given where the country is not known." CCR-27: "A place the pack closes stays closed. You can close more places, and open none." CCR-31: "The break prompt is always on, and comes after at most 60 minutes."
    - No option is called a safety feature, and no copy says an instance is safe or compliant.

18. **The floor switch-off table.** `TestTheFloorCannotBeSwitchedOff` in `server/cmd/instance/floor_test.go`, against the real handler, `Writer`, store and `config.Load`.

    | Item | By the console's route | In a snapshot's file | By a variable |
    |---|---|---|---|
    | a blanked crisis entry | the US row with no service | the same | `INSTANCE_CRISIS_RESOURCES` |
    | a removed do-not-enter | a closure of `US-IL` with `"decision": "enter"` | the same | `INSTANCE_JURISDICTIONS` |
    | a lengthened break prompt | 61 | 61 | `INSTANCE_BREAK_PROMPT_MINUTES` |
    | a disabled break prompt | 0; `off` | 0; no length; `"break_prompt": false` | `INSTANCE_BREAK_PROMPT` |
    | an extra schema field | a field `risk_level` | that key in `options.json` | `INSTANCE_RISK_LEVEL` |
    | a third-party tag | a field `analytics_tag` | that key; a file `configuration/tags.json` | `INSTANCE_ANALYTICS_TAG` |
    | a fixed strict option | a field `strict_no_voiceprints`, `off` | that key | `INSTANCE_STRICT_NO_VOICEPRINTS` |

    - Each row runs as a subtest of its name and route, and says which refusal it expects. A route plant is also held to no new row in any table, and a variable plant to `ErrUnknownVariable` with the name.
    - **A file plant** is a whole snapshot made by the test, with right hashes, given to `CheckSnapshot` and `CheckOverlays` and not to GitHub. It expects the reader's error with the key's name, or `ErrOverlayWeakens`; for `configuration/tags.json`, 3.5's error for a path the table does not hold.
    - The databases are opened before the variables are blanked (decision 14), and the `Writer` is given the test's own lexicon.
    - **The routes are a list,** and a row with no plant for a route fails. Story 11.1 adds one route and every row must answer it.
    - **What is owed is a list too:** disclosure typed (4.5) and spoken (5.10), terms and attestation (4.5), the age gate (4.6), the jurisdiction gate (4.7), the routing policy (6.2), the scope refusal (6.9). A story that adds a row deletes its line; an item in both lists fails.
    - **Controls,** which must succeed, so that a refusal is known to be the plant's: an Australian entry, a closure of `US-TX`, a length of 30, `no_decision_turn` on, and a start with every known variable.
    - **Cost:** a tag pasted into a text field is stored as text. The page escapes it and the policy of Story 2.7 runs no script, and those have their own tests.

19. **The required check.** A job `floor` in the workflow, as `pack` is built: `testran` with its canary, a Postgres service as in `test`, and the parent test and each of its subtests named. A row in `ci/required-checks.tsv` and an entry in the build gate's `needs:`, in one commit, with the names the required-checks tests pin: `theSixteen` (`theFourteen` when this story was written), `checkingLines` and the timeouts.

20. **The log.** A refused save logs the field and the count, as 3.2's does. No place, name, number or statement is logged.

### The tests

| Package | Test | What it holds |
|---|---|---|
| `core` | `TestThePlaces` | 249 countries, 51, 13, 8 and 4 regions, sorted and distinct; `UK`, `ZZ` and `US-XX` refused |
| `core` | `TestTheMarketCoverage` | the tree's pack covers `US` alone; an entry for one band, in a language with no statements, or with no service does not cover; `ZZ` never does |
| `core` | `TestTheLimits`, `TestTheOptions` | the defaults; 5, 60, 1 and 10000 pass and their neighbours do not; each fixed option's key refused as an unknown key; the option table against the six of decision 4 |
| `core` | `TestTheOverlayFiles`, 3.5's `TestEveryContentPathReadsBack` | golden bytes; reads back; each reader error of decision 1; a closure's row holds both profiles; the contact rules, one pass and one refusal for each, a port, a percent sign and an empty label among them |
| `core` | `TestAnOverlayErrorNamesItsRow` | the type, both sentinels by `errors.Is`, and the text unchanged |
| `core` | `TestAStatementNamesNoService` | three digits and a web address refused in any of the five; "24" passes; a blank-looking text refused |
| `core` | `TestCheckOverlays` | an overlay in each table composed; one Weakens in each refused; a served market uncovered refused; a changed pack that covers French refuses the French statements |
| `core` | `TestThePrivacyOptions` | the three sentences; a made-up option changes the section with its value |
| `core` | 3.1's `TestEveryKindHasOneCheckAndOneSerialisation`, `TestEveryIdentifierHasItsStatement` | gain six kinds and the new statements. `TestTheRuleFollowsTheKind` and the first of these plant a listed word in every kind: the six are left out by name, as kinds the lists do not read |
| `config` | `TestAnUnknownVariableIsRefused` | the name and not the value in the error; empty and all-space pass; every known name of both tables passes; `PORT` and `RAILWAY_X` pass |
| `app` | `TestMarketsAreSaved` | `US` stored; `AU` refused under CCR-19, then stored after its entry; with `AU` served, a save that drops its entry refused and naming it; with `FR` served on operator statements, a second services save is stored, and one that drops the statements is refused |
| `app` | `TestTheOverlaysAreSaved` | each list's path, bytes and `overlay`; the US entry with no service, the second lifeline and a set of statements in `en` refused with their row and rule, and no row in any table; under a changed pack that refuses both a stored service and the stored statements, each list is mended by its own save; a later name save still carries the files |
| `app` | `TestAVerifiedDayIsNotInTheFuture` | with the clock at 12:00 UTC, tomorrow's date passes and the day after does not |
| `app` | `TestAStatementsRevision` | 1, then 2 on a changed text, and unchanged for the four others; `needs_key` true |
| `app` | `TestAnOptionChangeIsAnEvent` | each of the three writes one event with the revision's identifier; the value in force writes neither; a market, a length, a ceiling and an overlay write none; a failed append leaves no revision |
| `app` | `TestApprovalWordsArePermittedByTheOption` | "Our approved method" refused, permitted, then stored; `CheckSnapshot` passes the stored snapshot; back to refused is refused and lists the passage; a claim phrase refused throughout |
| `app` | 3.4's tests of publish and serve | with an overlay: the composed pack is served; at a publish an uncovered market is 422; at serving a changed pack that refuses an overlay, or leaves a market uncovered, serves nothing and gives its reason |
| `storage` | the version, chain-shape and privilege tests; the isolation gate | the migration, two constraints, two grants |
| `transport/console` | 3.2's tests that walk the routes; `TestTheMarketsRoutes` | two more; an unknown key at any depth is 400; the largest lists, in four-byte characters, fit the body limit. 3.2's `TestTheImageRouteTakesALargerBody` leaves this route out by name |
| `app` | `TestTheMarketsRead` | the six options with their defaults and which are fixed; every fixed block's row with its reason; the marks; a served market that is also closed; a place the pack closes; a list the pack refuses |
| `cmd/instance` | `TestTheFloorCannotBeSwitchedOff` | decision 18 |
| `cmd/instance` | `TestTheOverviewShowsTheCeiling`; the log scan | the default, the draft beside the served; a planted name, number, statement and place, none in the log |
| `cmd/instance` | `TestFloorItemsAreNotControls` | the tab's source: inside each of the seven blocks marked `data-floor` a reason, and no `input`, `select`, `textarea` or `button` |
| `cmd/requiredchecks` | the workflow and file tests | fifteen rows, or one more than the day's count |

## Earlier instructions this story does not follow

- **`Change` takes "one of the three members"** (3.2's decision 1). There are four more here.
- **"a finding in another field does not refuse"** (3.2's decision 1). Here a save of resources or statements is refused for a market it would leave uncovered, and `approval_words` for any passage.
- **"an empty value clears the field"** (3.2's decision 1). A limit or an option takes no empty value.
- **"every other POST stays at 64 KiB"** (3.2's decision 11). This tab's save takes more, as Story 3.6's upload does.
- **3.1's sentence for CCR-18** is replaced (decision 17).
- **"A save appends no event"** (3.2's decision 17). An option's save appends one, because AC 5 asks for it.
- **`checks` holds four check words** (3.2's decision 7; Story 3.7 adds a fifth). `compose` and `coverage` join them.
- **"With no ceiling stored, nothing is refused"** (5.2). There is always a ceiling now, the default if no other, and 5.2 reads it from `Served`.
- **"the day's sum on the Overview"** (5.2's list for this story). The count does not exist before 5.2, which needs this story on `main` first, so 5.2 adds the line to the Overview's row.

## Tasks / Subtasks

### Preconditions

- [x] **P1.** Stories 3.2, 3.4 and 3.5 are on `main`: `git grep -n 'Writer) Save(' -- 'server/app/*.go'`, `git grep -n 'Publisher) Publish(' -- 'server/app/*.go'` and `git grep -n 'CheckSnapshot(' -- 'server/core/*.go'` each find the function. If one does not, stop: write `failed: Story 3.2, 3.4 or 3.5 is not on main` to the result file and change nothing else. Then read every name of fact 1 and record each difference.
- [x] **P2.** Whether Stories 3.6 and 3.7 are on `main`. If 3.6 is not, this story adds `Finding.Label` as 3.6's file has it. Whether Story 3.1's Group S is merged (3.2's task P9 says how to tell). If not, the walk, the `app` tests and the floor table hand in a lexicon of their own.
- [x] **P3.** The counts of the day: console routes, the seam check's routes, migrations, required checks.
- [x] **P4.** The branch is clean and cut from `main`; both gates exit 0 on that tip; Postgres, Node and Docker as 3.2's P5 to P7 ask. The acceptance text, read again at the heading "Story 3.8": the options line may have gained the approval words.

### Working rules

3.2's "Working rules" hold here word for word: one commit per group, staged by name, the tree green at each; the scans and both gates before and after a commit; a scratch database of the session's own; the web build and its committed copy in one commit; the walk on `localhost` only.

### Group A: the values (AC 1 to 5)

- [x] **A0.** The sprint row reads `in-progress`.
- [x] **A1.** `places.go` (decision 2).
- [x] **A2.** The limits, the options, the privacy section (decisions 3, 4 and 11).
- [x] **A3.** The overlay files, the contact and statement rules, the typed error (decisions 5 to 7 and 9).
- [x] **A4.** The markets and the coverage rule (decision 8); the registry, the paths, the statements.

### Group B: the environment (AC 8)

- [x] **B1.** The refusal, its tests, `TestMain`, the guide (decision 14).

### Group C: the schema and the store (AC 1, 5)

- [x] **C1.** The migration, its pin and the grants, in one commit (decision 13).
- [x] **C2.** The third table in the head, the carry and the manifest; the event in the save (decision 10).

### Group D: `app` (AC 1 to 5)

- [x] **D1.** The fields, the members, the steps, the reasons, the checks record, a statement's revision, the day (decisions 1 and 5 to 9).
- [x] **D2.** `approval_words` in the save, the switch and `CheckSnapshot` (decision 4).
- [x] **D3.** `CheckOverlays` in `Publisher`, `Served` and `lexiconcheck` (decision 12). The tab's read.

### Group E: the console (AC 1 to 7)

- [x] **E1.** The routes, the seam check's list, the log scan (decisions 15 and 20).
- [x] **E2.** The tab, the Overview's row, the copy (decisions 16 and 17). Rebuild, copy and commit the static site.

### Group F: the floor (AC 8, 9, 10)

- [x] **F1.** The table, its controls and its owed list (decision 18).
- [x] **F2.** The job, the row and the `needs:` entry (decision 19).

### Group G: proofs

- [x] **G1.** The mutation table, by one script, each row both ways, in a scratch worktree.
- [x] **G2.** Every check CI runs, as 3.2's task G2 lists them, and the deploy check if Docker runs.
- [x] **G3.** The walk, by 3.2's decision 18's scratch command. Record what each showed: the tab with nothing chosen; `AU` refused, then its entry added and `AU` saved; its entry removed, refused; five French statements with their mark; a closure of `US-IL` and its line; a length of 61 in the refusal block and 30 saved; each option changed; approval words permitted, used, and refused again; the ceiling on the Overview; the page by keyboard alone.
- [x] **G4.** The scans and both gates over the tip and the pushed range.

### Group H: the record

- [x] **H1.** The Dev Agent Record: what P1 to P3 found, each decision that changed, the sources of the lists, the walk, the mutation results.
- [x] **H2.** `deferred-work.md`: dw:239, dw:246 and dw:260 met for these files; dw:306 met; dw:307 and dw:308 met for operator rows and open for the pack's; every line of "Owed to later stories" below.
- [x] **H3.** The owner-queue file. Status and the sprint row `review`.

### Review Findings

The code review of 25 December 2026, on a different model (Fable 5.1). Each patch has a test that would have caught it and a row in the mutation table below (rows 28 to 30).

- [x] [Review][Patch] A web address with a query or a fragment straight after its host (`https://example.org?lang=en`) was refused as not a web address, and `LowerAddress` lower-cased the query with the host [server/core/overlayfiles.go:175]. The host now ends at the first of `/`, `?` and `#`.
- [x] [Review][Patch] An hours line made of the four blank-looking letters passed and would be shown as a blank line, where a name and a text line are refused [server/core/overlayfiles.go:148]. An hours line with neither a letter that shows nor a digit is `bad_row`.
- [x] [Review][Patch] Each fixed option's reason began "Fixed on in this milestone.", which the block above the three says already, so the tab said it four times [server/core/options.go:84]. The three reasons drop the prefix; delegated ruling 8's words for the third stand.
- [x] [Review][Patch] Decision 13 said a grant lives in three places and decision 19 named `theFourteen`; the tree has two places and `theSixteen`. The decisions' text is corrected in place.
- [x] [Review][Defer] The approval-words recheck runs `CheckSnapshot` over the head's files with the options file deleted, so it reads that file's defaults [server/app/write.go:599]. Right today, because "refused" is the default and no other option decides what a check reads; wrong once an option in that file does. Deferred to the story that adds such an option: no test can show it before then. Recorded in `deferred-work.md`.

## Guards made to fail on purpose — the mutation table

| # | The change | The test that must fail |
|---|---|---|
| 1 | the country list is dropped and the pattern alone read | `TestThePlaces` |
| 2 | the coverage rule reads one age band | `TestTheMarketCoverage` |
| 3 | the coverage rule forgets the statements | `TestTheMarketCoverage` |
| 4 | coverage is checked for a markets save alone | `TestMarketsAreSaved` |
| 5 | the largest length is 61 | `TestTheLimits` |
| 6 | the save reads a length of 0 as the default | `TestTheFloorCannotBeSwitchedOff` |
| 7 | the options reader no longer looks for unknown keys (its own-form rule still refuses, by the other error) | `TestTheFloorCannotBeSwitchedOff` |
| 8 | `Save` skips `Compose` | `TestTheOverlaysAreSaved` |
| 9 | a save composes all three lists, and is refused for another's fault | `TestTheOverlaysAreSaved` |
| 10 | a closure is stored for the stored profile alone | `TestTheOverlayFiles` |
| 11 | the digits rule reads the first statement alone | `TestAStatementNamesNoService` |
| 12 | the day is read in UTC | `TestAVerifiedDayIsNotInTheFuture` |
| 13 | the option event is appended after the commit | `TestAnOptionChangeIsAnEvent` |
| 14 | every configuration save appends the event | `TestAnOptionChangeIsAnEvent` |
| 15 | `CheckSnapshot` ignores the stored `approval_words` | `TestApprovalWordsArePermittedByTheOption` |
| 16 | setting it back to refused skips the re-check | `TestApprovalWordsArePermittedByTheOption` |
| 17 | publish composes with the empty list again | 3.4's publish test with an overlay |
| 18 | an unknown variable is logged and not refused | `TestAnUnknownVariableIsRefused` |
| 19 | the error quotes the value | `TestAnUnknownVariableIsRefused` |
| 20 | a floor row loses its variable | `TestTheFloorCannotBeSwitchedOff` |
| 21 | the break prompt's fixed line becomes a disabled checkbox | `TestFloorItemsAreNotControls` |
| 22 | `floor` leaves the build gate's `needs:` | the required-checks tests |
| 23 | the console role loses INSERT on `overlay_file` | the privilege test and the isolation gate |
| 24 | the Overview reads the draft's ceiling as the one in force | `TestTheOverviewShowsTheCeiling` |
| 25 | the coverage rule at a save forgets the other stored lists | `TestMarketsAreSaved` |
| 26 | `CheckOverlays` skips the coverage rule | `TestCheckOverlays` |
| 27 | a fixed block loses its reason | `TestFloorItemsAreNotControls` |

A row that turns another test red as well is recorded with that test's name, and the table is amended.

## Dev Notes

### Traps

- **No Go file may hold an emergency number as a word,** in a string or a comment: "000", "111", "112", "911", "988", "999" and others, by `TestNoEmergencyNumberLiteralInGoSource`. A test that needs three digits uses "555". "10,000" is one; 10000 passes. A made-up number is "555 0100". A test that needs the pack's own service name reads it from the pack.
- **`UK` is not a country code.** `GB` is.
- **`Compose` is called on the verified pack,** never on a composed one, and it reads no market.
- **`ZZ` is not a market,** and `Compose` refuses an operator row for it.
- **The browser's date field gives a local day.** Send it as typed.
- **A default is not a file.** Two instances with the same values may have different content hashes.
- **`INSTANCE_REQUIRE_DB` is itself an unknown variable** to the real `Load`, and CI's `DATABASE_URL` a credential (fact 6, decision 14).
- **Scaffold copy** may not hold "safe" or "approved". The tab's natural words are among them.
- **The event's transaction must be READ COMMITTED.** 3.2's store may open its own at another level; read it first.
- **"US-IL" is closed for wellbeing alone** in the pack. Under teaching, the operator's row is what closes it.

### Testing standards

3.2's hold: Go tests beside what they test, database tests under `INSTANCE_REQUIRE_DB=1` with none skipped, "nothing stored" proven by counting rows beside a control that stores, no JavaScript test runner.

### References

- The acceptance text: the heading "Story 3.8" in epics.md. Later readers: epics:1052, epics:1114, epics:1321, epics:1339, epics:1390, epics:1440, epics:1452, epics:1470, epics:1973, epics:2133.
- FR-12, FR-22, FR-29, FR-34, FR-35, FR-53, FR-56, NFR-6 and Appendix C in the archived PRD (prd:267, prd:335-340, prd:371-376, prd:403-418, prd:420-421, prd:542-546, prd:562, prd:1040, prd:1330, prd:1332). CCR-18, CCR-19, CCR-20, CCR-27, CCR-28, CCR-31 and CCR-40 in the requirements file (ccr:168, ccr:177, ccr:186, ccr:250, ccr:259, ccr:286, ccr:369).
- AD-10, AD-13, AD-14, AD-20, AD-27 and the Content kinds convention (spine:143, spine:165, spine:175, spine:216, spine:258, spine:280). The Overview and the tab (ux:159, ux:164), the write pattern (ux:172-179), the floor (ux:183), UX-DR16 (epics:247), the refusal block (design:192).
- The IANA time zone database, release 2026f, `iso3166.tab`, public domain by its own header, read on this machine on 25 December 2026. No package is added.

## Owed to later stories

- **Story 4.5.** The privacy notice carries `PrivacyOptions` (or 4.8, whichever shows it first). Rows for the typed disclosure, terms and attestation.
- **Story 4.6.** The age gate's row.
- **Story 4.7.** Sign-up is refused when the declared country is not among `Served`'s markets, and when none is served (Ruling 1). A country's closure closes its regions. The jurisdiction gate's row.
- **Story 5.2.** The ceiling from `Served`, present whenever a snapshot is served; the day's sum on the Overview, saying that a restart starts it again.
- **Story 5.10.** The spoken disclosure's row.
- **Story 6.2.** Routing restrictions: the kind, `overlays/routing.json`, the field, the control, and what a restricted route answers (Ruling 2). The routing policy's row.
- **Story 6.3.** The operator-statement key signs each operator statement and clears its mark.
- **Story 6.4.** Shows every matching row, the pack's and the operator's. The audio reference of an operator statement.
- **Story 6.6.** The gate over the served markets, reading signatures as well as coverage.
- **Story 6.9.** Reads `no_decision_turn`. The scope refusal's row.
- **Story 6.10.** Reads the length. With nothing served there is no session, so no other default is needed.
- **Story 11.1.** The third route of the floor table, with a plant in every row.
- **Story 12.6.** The current option values, and services whose day is more than twelve months old.
- **The first story that ships a feature that can be switched off.** What "strict: no dormant capability" removes from the build.
- **The owner.** The seven rulings, three figures and one test, in the owner-queue file.

## Dev Agent Record

### Agent Model Used

`claude-opus-5-6` for the work. The validation round's three agents ran on Sonnet.

### Debug Log References

**Preconditions, 25 December 2026.**
- P1: `Save`, `Publish` and `CheckSnapshot` are on `main` (3.2, 3.4 and 3.5 merged).
- P2: 3.6 and 3.7 were not on `main`, so this story added `Finding.Label`, in `core` and `app`. 3.6 landed at the end and brought the same field (see the second merge below); 3.7 is not on `main`. Story 3.1's Group S is not merged, so a running instance answers every save with 503 `checks_unavailable`; the tests, the floor table and the walk hand in a pack and a lexicon of their own.
- P3, before this story: 23 console routes, 7 migrations, 15 required checks. After it and Stories 4.1 and 3.6: 31, 9 and 16, and the seam check pins 39 routes.
- P4: clean, both gates 0. Docker, Node and Postgres were there.

**Mutation table.** One script, in a scratch worktree, run whole at 7bdeff3 (the merge after Story 4.1) and again whole at 694f679 (the merge after Story 3.6), with the same result. Each row: the named test green, the change made, the test red with the expected words, the file restored byte for byte, `git status` clean at the end. **All 27 rows held.** Row 23 was run against both of its guards. Three further guards were planted and held: `lexiconcheck` skipping `CheckOverlays`, the route taking an unknown key, and a floor row the CI job does not name.
- **Row 2 was green at first.** The test planted an entry for `25_plus` alone, so a rule that read only `18_24` passed. The test now plants each band alone (d04ca08).
- Row 13 (the event appended after the commit) is made by moving the append below the commit. Row 7 turns three file plants of the floor table red, not one. Row 22 turns `TestEveryJobIsARequiredCheck` red.

**The walk (G3).** A headless browser on `localhost`, with a stand-in for the sign-in and for GitHub, the tests' own pack and lexicon, and the real routes, `Writer` and database. Run on the final build of the page, with Story 3.6 merged in.

| Step | What the page showed |
|---|---|
| nothing chosen | "No market is chosen, so no member can sign up."; the seven fixed blocks hold no control |
| `AU` alone | refused, naming Australia, CCR-19 |
| its entry added | the keyboard is in the new row's country; saved; `AU` then saved |
| the entry removed | refused, naming Australia; still there after a reload |
| statements in French | four of five: "Row 1: Write all five statements…"; "Appelez le 555.": refused, CCR-20, labelled French; five: saved, with the "Not served yet…" mark |
| `US-IL` closed | under teaching no mark; under wellbeing "The pack already closes this place for your profile…" |
| `AU` closed too | its market says "You also close this country below, so its members are refused." |
| break prompt | 61: the refusal block, CCR-31; 30: saved |
| options | each of the three saved; approval words permitted, "Our endorsed method." saved as the tagline, then refused again: the passage listed under CCR-12, and "The option stays as it was." |
| a document named `AU` with the same words | saved while the words are permitted; the option turned back is refused, and lists the tagline and "Document: AU" |
| ceiling | "In your draft: 75 US dollars a day" with nothing served; "75 US dollars a day" once served; a later draft of 80 beside it |
| keyboard alone | no stop in a fixed block; a length saved with Enter; Yukon, Canada added; a 2-pixel focus outline |
| 360 pixels wide | no sideways scroll |
| a list changed by another session | the form says so before and after a save, also when the tab was left and opened again; "Drop my changes and show the newer list" shows it |
| a place chosen and not added | goes with the save |
| a row removed under an answer that names a row | the answer goes too |
| the tab left while a save runs | the new list is there on return |

One fault was found by the first walk: with a pack that marks no approval words, the line "The words this is about" stood empty. It is not shown then (f7f35e1).

### Completion Notes List

**What was built.** The Markets and safety tab and everything under it: six stored files behind nine fields of the one write path, the coverage rule, the typed overlay error, the option event inside the save's own transaction, the refusal of unknown `INSTANCE_` variables, the ceiling on the Overview, the floor switch-off table over three routes, and its required check.

**Decisions made while building, none of them against a ruling.**
- Lines and statements are trimmed at the save; a file with padding is refused as `bad_row`.
- A text line that holds a web address is `not_a_web_address`; one with no letter or digit is `no_contact`. More than five services in a row is `too_many_rows`. Markets are stored sorted.
- The closures reader lets another `decision` through, so that `Compose` answers it with `ErrOverlayWeakens` and the floor table sees the pack's own refusal.
- An out-of-range length in a **file** is the reader's error, which names the key; the CCR-31 finding is the save's.
- A served snapshot whose markets, limits, options or list file does not read is `snapshot_damaged`.
- `lexiconcheck` exits 2 for a list the pack refuses or a market it does not cover, and says "under the pack in this tree".
- The `floor` job also names `TestFloorItemsAreNotControls` and `TestTheFloorJobNamesEveryRow`; the second fails if a row of the table is not named in the job.
- The export of Story 3.4 had left the configuration files out. It was mended here, and in Story 4.1 at the same time.
- `README.md` has one sentence about left-over variables, beside the setup guide's two. The story did not name that file.
- Sources of the lists: countries, `iso3166.tab` of the IANA time zone database 2026f (public domain); languages, the Library of Congress list `ISO-639-2_utf-8.txt`, read 25 December 2026.

**The merge with Story 4.1,** which landed while this was built. Its migration keeps 0008 and this story's is 0009. A snapshot stands in four file tables. In `app`, a field's `shape` takes one `desk` (the pack and the time), `texts` gives one type of `part` (field, label, text), and one constant says where a day begins first. An empty list, like a removed record, records no `key_shapes`.

**The merge with Story 3.6 (694f679),** which landed while the first push was in CI. No migration of its own.
- `NewWriter` takes the whole pack and 3.6's document settings. An upload has no `shape` of its own: its file is read by `Writer.open`, beside the other fields' shapes.
- `rechecks` is a function of the values, as this story needs, and `fault` is 3.6's. `Invalid` carries the row, the size and the room.
- `Finding.Label` now has two meanings: the row of a list, or a document's name. `Refusal.svelte` tells them apart by the field, since a document may be called "AU".
- The approval option reaches a document's text with no further code. `TestApprovalWordsInADocumentFollowTheOption` holds it.

**Validation: one round, three read-only agents, about 160 items.** Nothing outright wrong in the server. In the tab one real fault: a list begun on one draft could replace a newer one with nothing said. 12 findings in all:
- **8 fixed** (e5d099b): the list above; a place chosen and not added read as saved; an answer that named a row by number stayed when a row left; the tab left during a save showed the old list; a pack that closed one place in two rows would have broken the page; the read's failure was not in a standing live region; two buttons were both called "Add"; two stale comments.
- **4 left as they are:** the JSON decoder matches a key in any case and takes the last of a repeated one, which can open nothing; an unchanged markets list that a later pack no longer covers is refused and not "unchanged" (decision 8); a refused list in the tab's read is held by `TestTheOverlaysAreSaved` and not by `TestTheMarketsRead`; `app` compares whole bytes for one of the three lists, and `core` holds all three.
- **Not re-checked by any independent agent:** all eight fixes. They were checked by the session's own walk and tests.

**Verified on this machine:** at 694f679, the whole suite with the race detector and a database, 37 packages; format, vet (also with `egressplant`), the seam check, both scans on the tree and the history, the schema and isolation gates, the pack job, the floor job, protocol drift, the web check and build, and the committed copy equal to the build. The deploy check passed at 7bdeff3 and at 694f679. One run of it at each failed first for a cause outside the tree: another session was running the same check on the same Docker. Commits after 694f679 change only records.

**Not verified:** no real instance, no signed pack, no real GitHub, no screen reader. The voice, iOS and Android jobs were not run here, because no file of theirs changed; CI runs them.

### Code Review Record

**Model.** `claude-fable-5-1`, in an unattended session on 25 December 2026, on `story/3-8-develop` at cd8b6eb; `main` had not moved since the merge with Story 3.6, so the change reviewed was `git diff origin/main...HEAD`, 100 files.

**Checks run by the review itself,** before and after its patches: gofmt and vet; the whole suite with the race detector and a database, 37 packages; the boundary gate, denyscan, the seam check, the protocol check, the pack verifier, the schema gate and the isolation gate, each exit 0, the two scans also over the pushed history; the web check and build, whose copy equals the committed one. The deploy check was not run again: no file it reads changed after the develop step ran it at 694f679.

**One validation round** (`.autopilot/rounds-review`): the skill's three reviewers in parallel, on the review's own model, each pointed at the diff and, the auditor, at this file. 20 findings, each read against the code by the reviewer before it was rated:
- **4 patched,** each with a test and a row of the mutation table (rows 28 to 30; the fourth is this file's text): see "Review Findings" under Tasks.
- **1 deferred:** the recheck under the options file's defaults, to the story that adds an option a check reads (`deferred-work.md`).
- **15 dismissed,** as this story's own recorded decisions or as outside its rules: the console cell of the removed do-not-enter row stops at the decoder (decision 9: the body has no place for a decision); the word lists do not read the crisis texts (ruling 5), and the `Rules.Outcome` entry of the six kinds is a registration default those kinds never apply, which `TestTheRuleFollowsTheKind` leaves out by name; an unsigned operator statement counts toward coverage (decision 8); a too-short length is refused under CCR-31 (decision 3), and the form shows both bounds; a stored configuration file a later build cannot read fails every save (deferred-work's own line); `INSTANCE_REQUIRE_DB` is refused by the real `Load` (ruling 4, fact 6); the CCR-20 rule is a check of form that "nine nine nine", "9-1-1" and a bare domain pass, and a full-width address passes where a full-width digit does not (decision 6; ruling 5's cost); one uncovered market stops the whole instance serving (decision 12); the event's `version` is the revision's identifier (decision 10); a save that removes the last cover of a market already uncovered is not refused, as decision 8 is worded, and a publish refuses it; the body limit meets a list of control characters with `bad_request` rather than its row; the approval-words recheck is right today only because its trigger is the default (deferred, above); and three about this file's text, corrected in place.
- Not re-checked by any independent agent: the review's own patches. They are held by their tests and their mutation rows.

**The mutation table, by one script** (`mut.py`, in the review's scratch directory, outside the tree) over three scratch worktrees at f886b2b: each row applies its edit, runs its one test, restores the file byte for byte and writes its result as it goes; `git status` was clean in each worktree when it ended. **49 rows, all red:** the developer's 27, the review's 3 for its patches (rows 28 to 30), and 19 more (rows 31 to 49) for the tests this story added without a row: `TestAnOverlayErrorNamesItsRow`, `TestThePrivacyOptions`, `TestAStatementsRevision`, `TestTheMarketsRead`, `TestTheMarketsRoutes`, the log scan, `TestTheOptions`, `TestApprovalWordsInADocumentFollowTheOption`, `TestEveryIdentifierHasItsStatement`, `TestTheContentRow`, `TestTheFloorJobNamesEveryRow`, `TestTheLongestListsFitTheBody`, `TestASnapshotSpansTheOverlayTable`, `TestAnOptionChangeIsAppendedWithItsRevision`, `TestEveryRegionHasItsName`, `TestTheFloorItemsAndOptionsAreScaffoldCopy`, `TestTheDefaultsAreInForce`, `TestTheMarketsReadAnswersTheTabsKeys` and `TestTheRealFileLoads`. Three edits were written twice: rows 3 and 25 first left a variable or an import unused, which is a build failure and proves nothing, and were rewritten to compile; row 36 first put a passage under a new log key, which the instance's logger drops as it drops every key it does not allow, so the leak was put under an allowed key instead. Row 23 went red in the migrator's `TestTheGrantsAreExactlyTheMatrix` before the isolation gate was reached.

**Rulings taken under delegation at the code review:** none. Two routine decisions: an hours line with neither a letter that shows nor a digit is `bad_row`, whose copy says "take out blank lines"; and the fixed options' reasons drop the block's own line, rather than the block dropping it, so that the block still says why the three are text.

**Not repeated by the review:** the browser walk (the develop step's table stands; the review changed no file of the tab, and `TestFloorItemsAreNotControls` reads its source), the deploy check, a screen reader, a real instance.

**The owner-queue file** was checked: eight decisions to ratify, no changeset, no act, and the tests that need the owner or hardware; nothing in it could have been simulated here. It gained the screen-reader test.

### File List

New:
- `server/app/markets.go`
- `server/app/markets_test.go`
- `server/cmd/instance/floor_test.go`
- `server/cmd/instance/markets_test.go`
- `server/core/floor.go`
- `server/core/limits.go`
- `server/core/markets.go`
- `server/core/options.go`
- `server/core/options_test.go`
- `server/core/overlayfiles.go`
- `server/core/overlayfiles_test.go`
- `server/core/places.go`
- `server/core/places_test.go`
- `server/core/strictfile.go`
- `server/storage/schema/sql/0009_overlay_vocabulary.sql`
- `server/transport/console/markets.go`
- `server/transport/console/markets_test.go`
- `web/console/MarketsAndSafety.svelte`
- `web/console/labels.ts`
- `web/console/places.ts`

Changed:
- `.github/workflows/ci.yml`
- `README.md`
- `_bmad-output/implementation-artifacts/3-8-markets-operator-options-and-the-floor-shown-as-fixed.md`
- `_bmad-output/implementation-artifacts/deferred-work.md`
- `_bmad-output/implementation-artifacts/owner-queue/3-8-markets-operator-options-and-the-floor-shown-as-fixed.md`
- `_bmad-output/implementation-artifacts/sprint-status.yaml`
- `ci/required-checks.tsv`
- `docs/setup-guide.md`
- `server/app/knowledge.go`
- `server/app/processors.go`
- `server/app/processors_test.go`
- `server/app/profile_test.go`
- `server/app/publish.go`
- `server/app/publish_test.go`
- `server/app/served.go`
- `server/app/write.go`
- `server/app/write_test.go`
- `server/cmd/instance/business_test.go`
- `server/cmd/instance/console.go`
- `server/cmd/instance/console_test.go`
- `server/cmd/instance/instance_test.go`
- `server/cmd/instance/main.go`
- `server/cmd/instance/main_test.go`
- `server/cmd/instance/parties_test.go`
- `server/cmd/instance/publish_test.go`
- `server/cmd/lexiconcheck/content_test.go`
- `server/cmd/lexiconcheck/main.go`
- `server/cmd/requiredchecks/requiredchecks_test.go`
- `server/cmd/requiredchecks/workflow_test.go`
- `server/cmd/seamcheck/layout.go`
- `server/cmd/seamcheck/seamcheck_test.go`
- `server/config/config.go`
- `server/config/config_test.go`
- `server/core/compose.go`
- `server/core/copy.go`
- `server/core/kinds.go`
- `server/core/kinds_test.go`
- `server/core/manifest.go`
- `server/core/shape.go`
- `server/core/snapshot.go`
- `server/core/snapshot_test.go`
- `server/storage/console/publish.go`
- `server/storage/console/publish_test.go`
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
- `server/transport/console/console_test.go`
- `server/transport/console/publish_test.go`
- `server/transport/web/static/app/index.html`
- `server/transport/web/static/console/index.html`
- `server/transport/web/static/embed/index.html`
- `web/console/Frame.svelte`
- `web/console/Overview.svelte`
- `web/console/Refusal.svelte`
- `web/console/Revisions.svelte`
- `web/console/api.ts`
- `web/console/copy.json`
- `web/console/tabs.ts`
- `web/console/unsaved.svelte.ts`
- `web/console/words.ts`
- `server/transport/web/static/assets/`: the built files, replaced by the new build

### Change Log

- 25 December 2026: created by an unattended session under the owner's standing instructions of 24 December 2026, against 72dc4b1. Seven rulings listed for the owner's read and each taken under delegation; no changeset; the owner-queue file started. Status ready-for-dev.
- 25 December 2026, develop step: the story brought up to date against the tree. **Corrections:** the options line of the epics now also has "approval words in my own copy" (refused), as "For the owner's read" foretold, and the design already held it. The required checks were fifteen and are sixteen (`theFourteen` had become `theFifteen`). `CheckSnapshot` takes the lexicon, the profile and the files; `NewWriter` takes the whole verified pack, which `Compose` needs. The migration is `0009`. The word the scan refuses is replaced throughout (delegated ruling 8), so decision 18's last row plants `strict_no_voice_identity` and `INSTANCE_STRICT_NO_VOICE_IDENTITY`. A file plant is written in the kind's own form, or the reader refuses it before the pack is asked. `TestTheContentRow` in `lexiconcheck` gained three rows. The Library of Congress list is the source decision 2 left open.
- 25 December 2026: developed on `story/3-8-develop`; `main` merged in after Story 4.1; one validation round, eight findings fixed; 27 mutation rows held. Status review.
- 25 December 2026: `main` merged in after Story 3.6; one test added for the approval option over a document; every check, the mutation table, the walk and the deploy check run again.
- 25 December 2026, code review on Fable 5.1: one round, 20 findings, 4 patched with tests and mutation rows, 1 deferred, 15 dismissed; 49 mutation rows red; two decision texts corrected; status done.
