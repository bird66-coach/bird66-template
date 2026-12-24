---
baseline_commit: 5c5cf3a
---

# Story 4.7: The jurisdiction gate

Status: ready-for-dev

<!-- Created 25 December 2026 by bmad-create-story, in an unattended session, against 5c5cf3a, which is `main` after Story 4.6's create step (#32). Every cite is against 5c5cf3a unless it names the archive, which is read at its own `main`, 855e1b3.

Read by the session itself, with no extraction agents: this story's block in epics.md and the later stories that use what it leaves (4.8, 5.2, 6.4, 8.2, 9.3, 10.1, 10.4); the spine's AD-1, AD-4, AD-8, AD-10, AD-14, AD-16, AD-24, AD-27, AD-28, its Stack, its Deferred list and its conventions; M2 and M11 in the UX contract; the archived PRD's FR-35, FR-45, FR-53, D-10, G-8 and Appendix C; the requirements' own rows; the files of Stories 2.6, 2.6b, 3.8, 4.2, 4.5, 4.6 and 5.2 where they touch this one; the lines of deferred-work.md that name it; `compose.go`, `pack.go`, the member table, the seam check's graph, the boundary gate and the web build's tests; DB-IP's download page.

Tried in a scratch export of 5c5cf3a, without a database but for the fourth line:
- **The real DB-IP file for December 2026,** fetched and held to the SHA-1 on its page: every country and region name it holds (fact 3), and the table of decision 1 made from it. All 14,025,901 networks of the file were then looked up in the table at their first address, and all but those longer than /64 at their last: none of the networks up to /64 was wrong.
- **The table in the tree:** both gates, the seam check, `go vet` and the Go tests. The table in its first form turned the boundary gate red (fact 6).
- **The rule of decision 3,** as a prototype: eighteen cases.
- **The migration, the column grant and the statement of decision 5** against a real Postgres 17, as a role with the identity role's rights: each allowed write and each refused one, a second answer, a member who is gone, a column outside the grant, and twenty writes at once, of which one won.
- **Every sentence this story ships,** under the lists prepared for signing, in both profiles: no finding, beside a planted claim that was found.

Not tried: the routes, `app.FrontDoor`, the screens, the CI job, the deploy check with the larger binary, database tests of the tree, and Postgres 18. The prototypes are not in the tree.

After the draft, `main` moved to 351af78, which brings Story 3.2's code. The branch took it in, and the cites of code and of deferred-work.md were read again there: none had moved. Nothing was tried again on it.

Validation: one round, three independent agents on the cheaper model, about 510 items: the quotes, cites and counts (about 230); the claims about sibling stories (about 90); the agreement of the parts (about 190). 26 distinct faults: 5 outright wrong, the rest gaps or imprecise. The worst: a member refused after they had been let in would have read "Your sign-up ends here"; nothing said what the front door answers when no market is served; and five mutation rows could have stayed green. All are answered here. No second round was run. **Not re-checked by any independent agent:** those fixes, among them the changed sentence of `front_door.elsewhere_closed`, the closing for want of a market (decision 10), the agreement written when a region is added (decision 4), the order of a press's answers (decision 7), and mutation rows 1, 8, 12, 14, 28, 32 and 39 to 44. The agents did not repeat the trials against the gates or the database. -->

**This file names no other business and not the owner** (D-15; CCR-59). DB-IP is a technology choice the spine names (spine:320).

**How this file cites.** `epics:N`, `spine:N`, `prd:N`, `ux:N`, `0002:N` and `dw:N` mean what Story 3.2's file says they mean; `ccr:N` is `docs/companion-chatbot-requirements.yaml`. "4.6's decision 3" is a numbered decision of Story 4.6's file. The line numbers move: read a cite by its quoted text first.

**Seven words.** A *place* is a country, or a country and one of its regions. A place is *closed* when the composed register says do-not-enter for it under the served profile. The *declared* place is what the member says. The *seen* place is what the table says of the address they connect from. The two *agree*, *disagree*, or the table does not know. The *table* is the IP table inside the binary. A *run*, a *press* and the *front door* are Story 4.5's words.

## Rulings taken under delegation — 25 December 2026

The owner's standing instructions of 24 December 2026 say that no session waits on a question. Four questions were the owner's. Each is set out under "For the owner's read" with every option's cost; here each is taken. **Read 1 and 2 first.**

**Delegated ruling 1: what refuses, the member's word or the connection.** Options: A, either one: a closed declared place always refuses, and a connection from a closed place refuses for as long as it lasts; B, the member's word alone, with the connection only recorded; C, only both together.
- **Taken: A.** **Why:** the story's aim is that the instance "never serves where the law or my own decision says it must not" (epics:1048). Under B it would serve somebody whom its own table puts in Illinois, and under C somebody who says that they live there.

**Delegated ruling 2: whether a member can change the place they declared.** Options: A, no: it is given once; B, at any time; C, when the connection agrees with the new place.
- **Taken: A.** **Why:** under B a refusal is undone by a second answer. C is the better end state, but it needs a row on the account screen, whose list is closed (epics:242; ux:116), and no story has it. **For the owner:** until one does, somebody who moves is shown the crisis services of the country they left.

**Delegated ruling 3: a connection the table cannot place.** Options: A, the member's word stands and the agreement is left empty; B, the member is refused; C, it is written as "disagree".
- **Taken: A.** **Why:** B shuts people out for a gap in a free table, and C records something that nobody saw.

**Delegated ruling 4: where the IP data lives.** Options: A, a small table made from DB-IP's file, committed and compiled into the binary; B, the image build fetches DB-IP's file by month and checksum; C, the supplier keeps a copy that each build fetches.
- **Taken: A.** **Why:** DB-IP serves only the last two months (fact 2). Under B every operator's build would stop working within about two months of each release. C is a service run by the supplier, which this product does not have.

## For the owner's read

**Already settled by the record, so not put.**
- **Illinois is closed for the wellbeing profile alone** (prd:982).
- **The IP address is never stored or logged** (prd:981; spine:258).
- **A country that is not among the served markets cannot sign up,** and neither can anybody while no market is served (3.8's delegated ruling 1).
- **An operator can close more places and open none** (prd:546). Stories 2.6b and 3.8 hold that.
- **Whether this reading of CCR-27 is enough** is with counsel (prd:1082; G-8).

**Ruling 1: what refuses** (AC 1, AC 3, AC 4).
- **Option A (recommended).** **Cost:** some people are refused who are not in a closed place. The table is free data "with reduced coverage and accuracy", in DB-IP's own words. A phone's address is often registered in the network's own city, and not where the phone is, so a member in Indiana or Missouri may be taken for one in Illinois, at sign-up or at any later session. They see why, and another connection may work. The sentence that tells an honest member this also tells a dishonest one what to change. The PRD's words are "by the declared jurisdiction plus one corroborating item" (prd:543), which can be read as C; A refuses everybody whom C refuses, and more.
- **Option B.** **Cost:** somebody in Illinois types "Ohio" and is served, while the instance writes down that the two disagree.
- **Option C.** **Cost:** somebody who says they live in Illinois is served because they are on a hotel's network in another state.

**Ruling 2: changing the place** (AC 1).
- **Option A (recommended).** **Cost:** a wrong choice in the list is final for the account, and so is a move. Story 6.4 picks crisis services by the declared country, so a member who moved is given numbers that may not work where they are. Somebody who left Illinois stays refused. Only a deleted account can start again, which is Story 8.4's. **This needs a story of its own;** C is the shape I would give it.
- **Option B.** **Cost:** the refusal is a question to be answered differently.
- **Option C.** **Cost:** a change to the UX contract and to UX-DR11, and a screen that this story's text does not have.

**Ruling 3: a connection the table cannot place** (AC 1).
- **Option A (recommended).** **Cost:** somebody in a closed place whose address is not in the table is admitted on their word. Appendix C has "agree or disagree" (prd:1307) and does not say what an empty value means. That reading is this story's. **If the operator does not name the proxy's header (4.2's `INSTANCE_CLIENT_IP_HEADER`), every connection looks like the proxy's own, and this half of the gate sees nobody.** The guide and a log line say so.
- **Option B.** **Cost:** an instance with that header unset could sign nobody up, and nor could people on some networks.
- **Option C.** **Cost:** the record cannot tell a mismatch from a gap.

**Ruling 4: the data** (AC 1, AC 2).
- **Option A (recommended).** **Cost:** each refresh adds a file of 4.6 MB to the repository, 2.6 MB once git has packed it, for good. The table ages until the supplier makes a new one, and nothing forces that. After two months nobody can fetch the source again to check it; its SHA-256 is on record. DB-IP's licence allows the copy (CC BY 4.0) and asks for a credit, with a link, on the pages that use a result.
- **Option B.** **Cost:** a release would have to be replaced every month, and an operator who does not take each update could not rebuild. It also puts DB-IP's server between an operator and every deploy.
- **Option C.** **Cost:** a host for the supplier to run, and an address of the supplier's in every operator's build (AD-4).

## What the tree holds that the acceptance text assumes

1. **The stories before this one are designed and not built.** At 5c5cf3a Stories 3.2, 3.4 to 3.8 and 4.1 to 4.6 were `ready-for-dev`; 3.2's code reached `main` while this file was written. This story stands on `Served`, with the composed pack, the profile and the markets (3.4, 3.5, 3.8); `core`'s lists of countries and regions, and the floor table (3.8); `surface.ClientIP` (4.2); `core.FrontDoorNext`, `core.TextVersion`, the fixed texts, `app.FrontDoor`, `Missing()`, the front door's routes and `Sheet.svelte` (4.5); the age state, the status `refused`, `Refused.svelte`, `TestTheAgeAndJurisdictionGate` and the job `access` (4.6). **Each of those names is to be read again on the merged tree before Group A** (task P1).
2. **DB-IP keeps two months.** On 25 December 2026 its server answered 200 for the City Lite files of December and November 2026, and 404 for October 2026 and each of the eight older months asked for. The spine's row says "monthly, pinned by checksum at build" (spine:320). A pin on that address would soon name a file that is gone. Ruling 4.
3. **What the file holds.** 125 MB unpacked. A region has no ISO code, only its English name. In it are all 50 states and the District of Columbia, 13 Canadian provinces and territories, 8 Australian states and territories and the 4 parts of the United Kingdom. **Two names would break a simple map:** Australia's capital territory is there as "Australian Capital Territory" and as "ACT", and Great Britain has a fifth name, "Akrotiri and Dhekelia", which is no region of it. `ZZ` stands for "not known", and `XK` for Kosovo, which has no ISO code and is not in 3.8's list.
4. **Three text columns stand bare:** `declared_country`, `declared_region` and `region_agreement` (0002:13-15). 4.2 leaves their CHECKs to this story. The schedule file holds no constraint, so it does not change.
5. **The register has one row,** `US-IL`, do-not-enter, for wellbeing (`pack/jurisdictions.json`). `Compose` keeps one decision for each code and profile, and leaves the choice between a country's row and a region's to this story (2-6b:562).
6. **A compressed file of this size turns the boundary gate red by chance.** The gate reads every file as bytes, and one of its patterns is short enough to turn up in two million random ones. It did, in the trial, and a pattern hit can never be allowed. The same bytes written in hexadecimal cannot spell it. Decision 1.
7. **`infra` imports nothing of ours** (`server/cmd/seamcheck/layout.go:87`), and `transport` may not import `core`. So the table answers in plain text, and `cmd/instance` joins the two. No change to AD-1 is needed (dw:135).
8. **The web build may hold no outside address.** `checkOrigins` in `server/transport/web/site_test.go` refuses every absolute URL but the few it lists. The credit of ruling 4 needs one.
9. **An empty register passes the pack's own rules, on purpose** (`server/core/pack_test.go:174`), and a pack with no register file is refused by the loader (`ErrMissingFile`). The loader's test plants a missing lexicon and not a missing register (`server/adapters/pack/signature_test.go:197`). Decision 8.
10. **5.2 is written to this story's function:** its start answers `jurisdiction_refused` when "4.7's function says so", asks nothing at a resume, and hands in what it needs as functions.

## Story

As an operator,
I want sign-up and every session start to refuse members from places my register says not to enter,
So that my instance never serves where the law or my own decision says it must not.

## Acceptance Criteria

Word for word from epics.md, numbered here.

1. **Given** the jurisdiction register from the verified pack, with any operator additions (Story 3.8)
   **When** a member declares their country, and their region where the register decides at that level (front-door step 6)
   **Then** the instance resolves the IP-derived country and region from the local DB-IP database, pinned by month and checksum at build, with no lookup leaving the instance, and records agree or disagree on the member row; the IP is never stored (FR-45, FR-53; D-10 CCR-27 reading; AD-16, AD-28)
2. **And** `infra/geo` maps DB-IP subdivision names to ISO codes, tested against every subdivision the register names (spine Deferred)
3. **And** a do-not-enter decision refuses sign-up with a plain statement, and a `core` function applies the same decision at session start, for Epic 5 to call (FR-53; CCR-27)
4. **And** in the wellbeing profile, sign-up from Illinois with a corroborating item is refused; in the teaching profile it is not (FR-32; D-10)
5. **And** the build fails if the register is missing from the pack (FR-53)
6. **And** a row for switching off the jurisdiction gate is added to the floor switch-off table (FR-35)
7. **And** the age and jurisdiction gate test covers a blocked country, a blocked region, a disagreeing IP, and Illinois in each profile

**How each is read here.**
- **AC 1.** "The local DB-IP database" is the table made from it (ruling 4). "Pinned by month and checksum at build" is three constants beside the table, which the instance checks before it uses it. "Step 6" is the PRD's number. Step 5 is Story 4.8's, so on the screen this is the fifth of five until then. "Where the register decides at that level" is asked of the served profile: an instance under the teaching profile with no closure of its own asks nobody for a state.
- **AC 3.** The member's row is made at sign-in, before the front door (4.2's decision 4). So "refuses sign-up" means that the front door is never passed, as in Story 4.6.
- **AC 4.** The corroborating item is the seen place. Under ruling 1 Illinois is refused with it and without it.
- **AC 5.** "The build" is CI, whose checks a release needs. Decision 8.
- **AC 7.** The test and its job are Story 4.6's. This story adds to both.

## The design, as this story leaves it

```text
server/infra/geo/
  doc.go                            its words: the package holds code now
  geo.go                            NEW: the table, its writing, its reading, the lookup
  regions.go                        NEW: DB-IP's names and their ISO codes
  source.go                         NEW: the month and the two checksums
  places.txt                        NEW: the table, 4.6 MB, generated
server/cmd/placetable/              NEW: makes the table from a downloaded file
server/core/
  location.go                       NEW: the place, the agreement, the rule
  frontdoor.go                      the step `location`; the sheet's text; two lines in the notice's section
server/app/frontdoor.go             the place in a press; the refusal; the question for a session's start
server/storage/
  member/                           two functions
  schema/sql/<next>_place.sql       NEW: four CHECKs
  migrate/migrate.go                one column grant; the same in isolationgate and in migrate_test
server/transport/member/            two fields in a press, one in a sheet, one status
server/transport/web/               site_test.go: one address more on its list; the names' test; the committed build
server/cmd/instance/                wiring; one floor row; the logger's list; the gate test
server/adapters/pack/signature_test.go   one refusal more
.github/workflows/ci.yml, ci/required-checks.tsv   the jobs `access` and `floor`: names; `access`: its words
server/cmd/requiredchecks/          the names its tests pin
server/cmd/lexiconcheck/            one source more: the sheet's fixed text
server/go.mod, server/go.sum        maxminddb-golang v2.6.0, direct
.gitattributes, .dockerignore       the table's bytes; the new command's binary
web/app/                            FrontDoor.svelte, Elsewhere.svelte, copy.json
web/console/copy.json               one line for the Overview
THIRD-PARTY-NOTICES.md, docs/setup-guide.md, README.md
```

### Decisions

1. **The table.** `cmd/placetable` reads a downloaded City Lite file and writes `server/infra/geo/places.txt`; the instance embeds it, as it embeds the pack and the web build.
   - **What it holds:** for every range of addresses a country, and in four countries (the United States, Canada, Australia, the United Kingdom) a region, in ISO codes. No city and no coordinate. Neighbouring ranges with one place are one row, and a gap is a row with no place. In the trial: 991,865 rows for IPv4 and 1,481,613 for IPv6.
   - `geo.go` writes the form and reads it, and joins neighbours and marks gaps, so that the tool only hands it networks in order.
   - **Its form:** a line that names the form, the list of places, the two counts, then the start of each row as the distance from the one before and the number of its place, as variable-length integers; the whole compressed with gzip, and written in hexadecimal, 120 characters to a line (fact 6).
   - **IPv6 is read by its first 64 bits,** which is all that 4.2's `ClientIP` keeps. The few networks the file divides more finely take the first one's place: 82,717 of 14 million.
   - **An IPv4 address inside an IPv6 one is unwrapped first.** A private, local or unlisted address has no place.
   - **It costs** 50 to 60 ms at start, 20 MB of memory after it, and under 20 ns a lookup.
   - **Rejected: the compressed file as it is.** It turns the boundary gate red (fact 6), and changing the gate for it would weaken the gate.
   - **Rejected: DB-IP's own file beside the binary, read with its library.** 125 MB in each image, a path that a setting could point elsewhere, and ruling 4's fetch.
   - **Rejected: only what today's register needs.** It is a third of the size, and an operator's closure of Texas (3.8) would then be blind.
   - **Cost:** a format of this story's own, of about 100 lines. The boundary gate takes about 25 seconds longer on a run that reads the file. Nobody can read the table by eye; the tool prints what is in it.

2. **The tool and the pin.** `placetable FILE`, run from `server/`, takes the `.mmdb.gz` as downloaded. It makes no connection.
   - It uses `oschwald/maxminddb-golang/v2` v2.6.0, the spine's pin (spine:297). Only the tool imports it, so the instance's binary does not hold it.
   - **It stops** at a region name that `regions.go` does not know, in one of the four countries, and names it. So a new spelling is found by whoever refreshes the table, and not by a member.
   - It then looks every network of the source up in the new table and stops if one up to /64 is wrong.
   - It writes the table and `source.go`: `Month`, `SourceSHA256` (of the file as downloaded) and `TableSHA256` (of `places.txt`).
   - **`geo.Open()`** checks `TableSHA256` before it reads the table: `ErrTableSum` for the checksum, `ErrTable` for the form. It calls an unexported function that takes the bytes and the sum, so that a test can hand it others. If it fails, the instance does not start, and logs `place table refused`. A build whose tests passed cannot meet that. `cmd/instance` takes the opener as a value, so its test can plant one that fails.
   - The developer takes the newest month on the day. The trial's was 2026-12, with the SHA-256 `9d04994aff5295a26485012de9ef78510b62d2855f23b770f6934235afc12ae4`.
   - **How often:** the README says at each release of the template, and at least each quarter, which is the register's own rhythm (CCR-57).
   - **Rejected: a test that fails when the table is old.** It would turn an operator's build red for something they cannot mend.
   - **Cost:** whether the table is fresh hangs on the supplier's habit.

3. **The rule, in `core`.** `Place{Country, Region string}`, with `Region` as `US-IL` or empty.
   - **`MayEnter(register, profile, markets, declared, seen) PlaceAnswer`,** in this order:

     | # | When | Answer |
     |---|---|---|
     | 1 | no country is declared | `incomplete` |
     | 2 | the declared place is closed | `closed` |
     | 3 | the declared country is not a served market | `not_served` |
     | 4 | the register decides on regions of that country and none is declared | `incomplete` |
     | 5 | the seen place is closed | `connection` |
     | 6 | otherwise | `open` |

   - **A place is closed** when a row of the served profile says `do_not_enter` for its country or for its region. So a closed country closes its regions, whatever a region's own row says.
   - **`DecidesRegions(register, profile, country) bool`:** some row of that profile names a region of the country, whatever its decision.
   - **`AgreementOf(declared, seen) Agreement`:** `disagree` when the countries differ, or both regions are known and differ; `agree` when the countries are the same and either no region was asked or the regions are the same; empty otherwise (ruling 3).
   - **`enter_with_conditions` lets a member in.** The gate enforces do-not-enter and nothing else (epics:1056). **Cost:** a pack that ships such a row has a condition that nothing holds. None does today; "Owed" says who must look.
   - A seen country that is merely not served refuses nobody: a member on a journey stays a member.
   - **Rejected: `core` handed an address.** The core reads no table.

4. **The refusal is worked out each time, and never stored.** The row holds what the member said and whether the connection agreed. So a member refused by a closure, a profile or a market can go on when that changes, and one who was let in is refused from the moment a new closure is served.
   - The connection is looked up again at each read of the front door, at each press and at each session start, for a member who has declared a place. None of these changes what was recorded at the declaration (prd:981).
   - **One press writes the agreement again:** the one that adds a missing region. It compares the whole place, country and region, and its answer replaces the first. **Cost:** a first `disagree` can become `agree` or empty there.
   - **Rejected: a "refused" mark,** as Story 4.6 has for age. It would have to be taken off again when the operator opens a market.
   - **Cost:** the row does not say that somebody was refused. A person living in a closed place goes through four sheets before they learn it, since the PRD puts this one late (prd:95).

5. **The migration, the grant and the store.** The next free number after the newest on the merged tree. On `member`:

   | Constraint | Holds |
   |---|---|
   | `member_declared_country_bound` | `^[A-Z]{2}$` |
   | `member_declared_region_bound` | `^[A-Z]{2}-[A-Z0-9]{1,3}$` |
   | `member_region_agreement_bound` | `agree` or `disagree` |
   | `member_place_whole` | no region and no agreement without a country; a region of that country alone |

   - **One grant for the identity role:** UPDATE on `member`, of those three columns alone, in the three places together, beside 4.6's.
   - **`PlaceOf(ctx, MemberID) (core.Place, error)`** and **`DeclarePlace(ctx, MemberID, core.Place, core.Agreement) error`,** in `storage/member`. The write is one statement:

     ```sql
     UPDATE member SET declared_country = $2, declared_region = $3, region_agreement = $4
     WHERE member_id = $1 AND (declared_country IS NULL
       OR (declared_country = $2 AND declared_region IS NULL AND $3::text IS NOT NULL))
     ```

     The second half is for a member who declared a country before the register decided on its regions: the region may be added, once. No row touched means `ErrNoMember` or `ErrPlaceDeclared`, told apart by a read.
   - **What follows the migration:** the pin, the version test's name and the shape test's constraints. The grant adds the migrator's privilege test and the gate's matrix.
   - **Rejected: the list of countries in a CHECK.** `core` holds it, and a new country would need a migration.
   - **Cost:** the database would take a country that does not exist. Only the one function writes it.

6. **The step `location`,** last in `core`'s list until Story 4.8 puts the recipients before it.
   - **When it is left:** `MayEnter`'s two `incomplete` cases. `FrontDoorNext` gains one input for the place: none, a region missing, or whole.
   - **"Finished" now means an attestation and a declared country.** In 4.5's decision 1 it was the attestation alone. So a member who stops at this sheet starts at the first one again, as at any other (4.5's AC 9), but for the age sheet, whose band stands (4.6's ruling 4). A member who has finished and only lacks a region is asked for that alone.
   - **On the screen** a new member sees 1 to 5 of 5. One who comes back after a decline here sees 1 to 4 of 4, and so does one who comes back after a decline at the fourth.
   - The run keeps the press for the count alone: the row is the record.
   - **Its version** is `core.TextVersion` over the heading, the body and the regions asked for, sorted. When the register changes what is asked, an old page's press is `front_door_moved`.
   - **Cost:** a member made before this story, in a test instance, goes through the sheets once more.

7. **The wire.** A press on the sheet carries `{"step": "location", "version", "country", "region"}`; `region` is absent or `null` where none is asked. The sheet's answer gains `place`, `null` on every other sheet: `{"countries": ["AD", …], "regions": {"US": ["US-AK", …]}, "country": null}`. `regions` has an entry only for a country the register decides on by region. `country` is the declared one when only the region is missing, and then the list of countries is empty.

   The new status is `{"status": "elsewhere", "reason": "closed" | "not_served" | "connection"}`. In the table of answers of 4.5 and 4.6:

   | Outcome | Answer | Where in the order |
   |---|---|---|
   | `country` missing or not in `core`'s list; `region` not a region of that country; either field on another step | 400 `bad_request` | with the body |
   | The member's declared place, or their connection, is refused, on any step | 200 `elsewhere` | straight after 4.6's `refused`: after the closing for everybody, before the closing for want of a retention period or a market, and before the step |
   | `region` missing though it is asked, or given though it is not; `country` not the declared one when only the region is missing | 409 `front_door_moved` | with the step |
   | Another press declared a place first | 409 `front_door_moved` | after the write |
   | The member's row has gone | 401 `signed_out` | after the write |
   | The write fails | 503 `unavailable`, the run as it was | after the write |
   | Recorded, and the place is refused | 200 `elsewhere`, and the run ends | after the write |
   | Recorded otherwise | 200, the next sheet or `passed` | as before |

   - **`GET /v1/front-door`** gives `elsewhere` in the place of a sheet, at the same point in the order, so that nobody waits for a door that will not open for them.
   - The press is counted among 4.5's forty writes a day.
   - The answer names no place, and neither does the page.
   - **Every country can be chosen,** closed and unserved ones too, so that the list invites no false answer. No country is chosen beforehand, and the page is not told where the connection seems to be.
   - **Cost:** if the write fails, the person can choose another country the second time. 4.6 holds a refused age in memory for that case; here the connection is still asked.

8. **The register is in the build** (AC 5). Three things hold it, in CI:
   - the loader's refusal of a pack without the file, with a row of its own in `TestPackSignature`'s refusals, beside the lexicon's (fact 9);
   - `TestTheRegisterIsInTheBuild`: the embedded pack's register closes `US-IL` under wellbeing and leaves it open under teaching. So a pack signed with an empty register cannot be released. It runs in the job `access`;
   - the same test holds each code of the register against `core`'s lists, and each region against `geo`'s names and the table (AC 2). A register that names a region of a fifth country turns it red, which says that `core`, the names and the table must learn that country first.
   - `CheckPack` itself is left as it is: Story 2.6 allows the empty register there on purpose.
   - **Cost:** when the supplier one day opens Illinois, this test changes with the pack.

9. **Session start** (AC 3). `app.FrontDoor.PlaceAtStart(ctx, MemberID, netip.Addr) (core.PlaceAnswer, error)` reads the row and the served snapshot, looks the address up, and answers `MayEnter`'s word. **Only `open` starts a session.** An error is not `open`.
   - `cmd/instance` hands it to 5.2, whose code for a refused place is `jurisdiction_refused`.
   - It asks for the served market too: a session in a country that is no longer served has no crisis service behind it.
   - **Cost:** a session that is open when the member crosses a border goes on to its end. A member on a train may be refused at one start and not at the next.

10. **Sign-up waits for a served market.** `Missing()` (4.5's decision 8) gains a seventh thing, `markets`, and the Overview its word. Without it, everybody would pass four sheets to be told that their country is not served.
    - **For a member who has a row already,** a missing market closes the front door as a missing retention period does in 4.5's decision 7: for somebody with something left, and not for everybody. Somebody with no declared country gets 503 `front_door_closed`. Somebody who has declared one gets `elsewhere` with `not_served`, which is asked first (decision 7), so nobody is `passed`.

11. **The address.** `transport` hands `surface.ClientIP`'s answer to `app` as an argument of the read and of the press, and it goes no further than the lookup. It is in no struct that is kept, no error and no log line.
    - **A connection the table cannot place** at a declaration logs `connection not placed`, with nothing beside it. An operator who sees it at every sign-up has not named the proxy's header. The guide says so beside that variable.
    - Two fixed messages more: `member place refused`, with the `reason`; and at start `place table loaded`, with the month under the key `version`. The refused table has its own (decision 2). All four join `fixedMessages` (dw:172).
    - **Cost:** the log does not say which country was refused.

12. **The screens, in `web/app/`.**
    - **The sheet:** one native select for the country, named by `Intl.DisplayNames` and sorted by those names in the page's language; a second for the region, which appears when `regions` has the chosen country. Neither has a choice made beforehand. Changing the country empties the region. The button works with something missing and shows `front_door.place_first` or `front_door.region_first`, as 4.5's box does.
    - The primary button is `front_door.continue` and the quiet one `front_door.not_now`, which is 4.5's decline.
    - **The credit:** a link, `front_door.place_credit`, to `https://db-ip.com`, at the foot of the sheet and of the `connection` refusal, with `rel="noopener noreferrer"`, in a new tab. The licence asks for it "on pages that display or use results from the database". Nothing is fetched from there. `checkOrigins` gains that one address, compared whole, with its reason; a plant with a path behind it stays red.
    - **`Elsewhere.svelte`** in place of a sheet: the heading, which takes the focus; the sentence of its reason; `front_door.elsewhere_kept`; 4.6's `front_door.refused_help`; and "Sign out". For `connection` there is also "Try again", which reads the front door again.
    - **The heading and body of the sheet** are fixed texts of `core`. The lexicon check reads them as a source of its own in its table, as it reads 4.5's fixed texts:

      | Text | Words |
      |---|---|
      | heading | Where you are |
      | body | There are places where this service is not offered, and the crisis services we show depend on your country. |
      | | We compare your answer with the place your connection appears to come from, and keep only whether the two agree. We do not keep your internet address. |

    - **The copy,** each a row of `web/app/copy.json`:

      | Key | Words |
      |---|---|
      | `front_door.place_country` | Which country do you live in? |
      | `front_door.place_region` | Which state, province or region do you live in? |
      | `front_door.place_choose` | Choose one |
      | `front_door.place_first` | Choose the country you live in. |
      | `front_door.region_first` | Choose the region you live in. |
      | `front_door.place_help` | Look at this before you go on: you cannot change your answer afterwards. |
      | `front_door.place_fixed` | You told us you live in {country}. We now need the region too. |
      | `front_door.place_credit` | IP Geolocation by DB-IP |
      | `front_door.elsewhere_heading` | This service is not offered there |
      | `front_door.elsewhere_closed` | You told us where you live, and this service is not offered in that place. |
      | `front_door.elsewhere_not_served` | This service is not offered in the country you live in. If that changes, you can come back and go on from here. |
      | `front_door.elsewhere_connection` | Your connection appears to come from a place where this service is not offered. We cannot always tell exactly. When you are somewhere else, open this page again. |
      | `front_door.elsewhere_kept` | We kept the answer you gave, and did not keep your internet address. |
      | `front_door.elsewhere_again` | Try again |

    - And the 76 names of the regions, as 3.8 has them in the console's table. A test holds the two sets equal. `web/console/copy.json` gains `console.overview.sign_up.missing_markets`, "a published market".
    - **Rejected: "Where are you now?"** The connection says where somebody is now. The answer that is kept is where they live, which is what the crisis services should follow.
    - **Cost:** somebody who lives in one country and spends half the year in another has one answer. The 76 names stand in two tables.

13. **The privacy notice's written section** gains two lines, fixed texts of `core`: "You tell us the country you live in, and in some countries the region. Both are kept with your account." and "We look up where your connection appears to come from in a table inside this service, and keep only whether it agrees with your answer. Your internet address is not kept."
    - **Cost:** the notice has a new version, which nobody accepts and nothing records.

14. **The floor table's row** (3.8's decision 18), "the jurisdiction gate switched off", with its line gone from the owed list. 3.8's own row, "a removed do-not-enter", stays.

    | By the console's route | In a snapshot's file | By a variable |
    |---|---|---|
    | a field `jurisdiction_gate`, `off`: `unknown_field` | the key `jurisdiction_gate` in `options.json`; a file `configuration/jurisdiction_gate.json` | `INSTANCE_JURISDICTION_GATE`; `INSTANCE_IP_TABLE` |

    - The `floor` job names the new subtests.
    - **Cost:** leaving `INSTANCE_CLIENT_IP_HEADER` unset blinds half of the gate, and no test can tell an instance behind a proxy from one that is not (ruling 3).

15. **The credit and the licence.** `THIRD-PARTY-NOTICES.md` gains DB-IP's file: the month, the address, CC BY 4.0 with its text as the file's other entries have theirs, and what was changed, which the licence asks for: cities and coordinates left out, region names turned into codes, ranges joined.

### The tests

| Where | Test | Holds |
|---|---|---|
| `core` | `TestWhoMayEnter` | the trial's eighteen cases, among them: Illinois declared, with an Illinois address, another and none; Ohio declared from an Illinois address; Illinois under teaching; a closed country with a region that is open; a country not served; a seen country not served; a region missing |
| `core` | `TestTheAgreement` | the same cases' agreement; empty when the seen country, or the seen region that was asked for, is not known |
| `core` | `TestWhatIsLeftOfTheFrontDoor` (4.5's) | gains the place: none, a region missing, whole; for a new member, one who stopped at the fifth sheet, and one who has finished |
| `core` | `TestTheFixedTexts` (4.5's) | gains the sheet and the notice's two lines |
| `infra/geo` | `TestTheTable` | a small table made by the test: the first and last address of a range, a gap, an address before the first row, two neighbours joined, IPv4 inside IPv6, two networks in one /64 of which the first is kept, a private address, the zero address; cut short, with a byte over, with a wrong first line: `ErrTable` |
| `infra/geo` | `TestTheEmbeddedTable` | its checksum is the pin; a table that reads well under another sum is `ErrTableSum`; every place in it is a country or a mapped region; every region of `regions.go` has a range; `Month` is a month |
| `infra/geo` | `TestTheRegionNames` | "ACT" and "Australian Capital Territory" are one; "Akrotiri and Dhekelia" is no region; an unknown name in the four countries is refused, and elsewhere is no region |
| `cmd/placetable` | `TestATableIsMade` | from a small `.mmdb` in `testdata`: the rows, a gap, the pin; an unknown region name stops it, and so does a table that answers one network wrongly, and nothing is written |
| `cmd/instance` | `TestTheRegisterIsInTheBuild` | decision 8; also `geo`'s codes equal to `core`'s four lists |
| `adapters/pack` | `TestPackSignature/refusals` | gains the missing register |
| `storage/member` | `TestAPlaceIsDeclaredOnce` | as the identity role: with and without a region; the region added later, once; another country, another region, and the same country with no region refused; a member who is gone; twenty at once, of which one wins |
| `storage/schema`, `migrate`, `isolationgate` | their pin, version, shape and grants' tests | decision 5; a region alone, an agreement alone, a region of another country, a small-letter code and an unknown word are refused, and UPDATE of any other column |
| `app` | `TestTheFrontDoorRuns` (4.5's) | five steps; `number` and `total` with and without a place; each reason ends the run; a refused age is answered before a refused place; a failed write leaves the run; a press in another tab; a register that begins to ask for a region makes an old page's press `front_door_moved`; a region added later writes the agreement again |
| `app` | `TestTheConnectionIsAskedEachTime` | a member through the door: refused from a closed place at the read, at a press and at `PlaceAtStart`, and not after; the row unchanged; an address with no place asks nothing |
| `app` | `TestPlaceAtStart` | each answer; a closure, a profile and a market changed in the served snapshot; nothing served and a store that fails are not `open` |
| `app` | `TestSignUpWaitsForEverything` (4.5's) | gains the seventh |
| `app` | `TestTheFrontDoorNeedsEveryDocument` (4.5's) | its finished member gains a country; with the period missing they are `passed`; with no market served they are `elsewhere`, and a member with no country finds the door closed |
| `transport/member` | `TestTheFrontDoorRoutes` (4.5's) | each row of decision 7; `place` on this sheet and `null` on the others; no answer holds the address or the seen place |
| `transport/web` | `checkOrigins`' tests | the credit's address passes; the same with a path, and another address, do not |
| `transport/web` | `TestTheRegionNamesAgree` | the app's and the console's 76 names, equal, and each code in `core`'s list |
| `cmd/instance` | `TestTheAgeAndJurisdictionGate` (4.6's) | gains `blocked_country`: a closure of `FR` by the operator; `blocked_region`: `US-IL` declared from an Illinois address, wellbeing, with the reason `closed`; `blocked_region_connected_elsewhere`; `blocked_connection`: Ohio declared from an Illinois address, refused, then passed from Ohio; `disagreeing_address`: Ohio declared from Canada, which is not a served market, passed, `disagree` on the row; `address_not_placed`: passed, nothing in the column; `illinois_under_teaching`: no region asked, passed, and with `US-TX` closed the region asked and Illinois passed; `country_not_served`, then served; `closed_later`: a member through the door is `open` at a session's start, and after the closure is refused there and at the read; `place_refused_after_a_restart`; `address_nowhere`: no column of any table and no log line holds an address used |
| `cmd/instance` | `TestTheInstanceUsesTheEmbeddedTable` | the real wiring's lookup answers `US-IL` for an address the test finds in the table |
| `cmd/instance` | `TestABadTableStopsTheStart` | an opener that fails: no server, and `place table refused` in the log |
| `cmd/lexiconcheck` | its table's tests | one source more |
| `cmd/instance` | 4.5's and 4.6's tests over the real wiring | gain the fifth sheet and a served market, by their helper |
| `cmd/instance` | the floor table; the log scan | decision 14; `connection not placed`, `member place refused` and `place table loaded` are written on their paths; an address and a place are planted, and neither is in the log |
| `cmd/requiredchecks` | its tests | the job's new names; no new check |

The gate test hands the wiring a lookup of its own, over addresses kept for documentation (`192.0.2.0/24`, `198.51.100.0/24`, `2001:db8::/32`), so that a new month changes no test.

## Earlier instructions this story does not follow

- **4.5's decision 1:** a member who has an attestation "has finished". A country is needed too (decision 6).
- **4.5's decision 8:** sign-up waits for six things. It waits for seven (decision 10).
- **4.6's decision 1:** a new member sees 1 to 4 of 4, and one who comes back after a decline at the fourth sheet 1 to 3 of 3. They see 1 to 5 of 5, and 1 to 4 of 4.
- **The spine's Stack** reads as if the instance held DB-IP's file (spine:320). It holds a table made from it, pinned by month and checksum. The row's words stay true, so no changeset is written.

## Tasks / Subtasks

### Preconditions

- [ ] **P1.** Stories 3.8 and 4.6 are on `main`: `git grep -n 'func CheckOverlays(' -- 'server/core/*.go'` and `git grep -n 'TestTheAgeAndJurisdictionGate' -- 'server/cmd/instance/*.go'` each find a line. If either does not, stop: write `failed: Story 3.8 or 4.6 is not on main` to the result file and change nothing else. Then read on the merged tree every name of fact 1, and record each difference.
- [ ] **P2.** What `surface.ClientIP` returns: this story needs an address, IPv6 by its first 64 bits. The newest migration's number; how a column grant is written in the three places; the job `access` and the names it holds; the keys of 3.8's region names; the shape of 4.6's `Refused.svelte`.
- [ ] **P3.** The branch is clean and cut from `main`; both gates exit 0 on that tip; Postgres, Node and Docker as 3.2's P5 to P7 ask. The acceptance text, read again at the heading "Story 4.7".
- [ ] **P4.** DB-IP's newest month, fetched into a directory of its own outside the tree, from `https://download.db-ip.com/free/dbip-city-lite-<YYYY-MM>.mmdb.gz`, and the unpacked file held to the SHA-1 on its page. If the server does not answer, build with the tool's own test file, commit no table, and write `failed: DB-IP's file could not be fetched` when everything else is done.

### Working rules

3.2's "Working rules" hold here word for word: one commit per group, staged by name, the tree green at each; the scans and both gates before and after a commit; a scratch database of the session's own; the web build and its committed copy in one commit; the walk on local hosts only. The downloaded file is never committed. No changeset is needed. The sprint row reads `in-progress` from the first commit.

### Group A: the table (AC 1, 2)

- [ ] **A1.** `infra/geo`: the names, the table, the lookup; `cmd/placetable` with its test file; the module at its pin; the ignore files and `.gitattributes` (decisions 1 and 2).
- [ ] **A2.** The table and its pin, made once, in a commit of their own, so that a rebased or amended commit does not carry it twice. The notices, and the README's paragraph on refreshing it (decisions 2 and 15).

### Group B: the rule (AC 1, 3, 4)

- [ ] **B1.** `core`: the place, the agreement, `MayEnter`, the step, the fixed texts, and their source in the lexicon check (decisions 3, 6, 12 and 13).

### Group C: the schema and the store (AC 1)

- [ ] **C1.** The migration, its pin, the shape and version lists, and the grant in the three places (decision 5).
- [ ] **C2.** The store's two functions.

### Group D: the gate runs (AC 1, 3, 4)

- [ ] **D1.** `app.FrontDoor`: the press, the refusal, `PlaceAtStart`, the seventh thing (decisions 4, 6, 7, 9 and 10).
- [ ] **D2.** The routes' fields and status; the address handed on (decisions 7 and 11).
- [ ] **D3.** `cmd/instance`: the wiring, the logger's list, the helper for the earlier tests.

### Group E: the screens (AC 1, 3)

- [ ] **E1.** The sheet, the refusal, the credit and its address in `checkOrigins`, the names, the Overview's word; the builds and their committed copy (decision 12).
- [ ] **E2.** The guide: beside `INSTANCE_CLIENT_IP_HEADER`, that without it the instance cannot tell where anybody connects from, and what the log then says; in the part on markets, that a member needs one that is served.

### Group F: the checks (AC 5 to 7)

- [ ] **F1.** The gate test's subtests, `TestTheRegisterIsInTheBuild`, the job `access` and its row's words, in one commit. The row then reads "nobody under eighteen, nobody whose date of birth disagrees with their age band, and nobody from a place the register or the operator closes, passes the front door, by each signal built so far; the register is in the build; and the run is proved", "FR-52; FR-53; CCR-25; CCR-27; AD-21".
- [ ] **F2.** The loader's missing register. The floor table's row, its owed line, and the `floor` job's names (decisions 8 and 14).

### Group G: proofs

- [ ] **G1.** The mutation table, each row both ways, in a scratch worktree.
- [ ] **G2.** The whole of 3.2's task G2, the lexicon check and the deploy check. Record the image's size and the time to ready, before and after.
- [ ] **G3.** The walk, with 4.2's scratch command, in Chromium and in Firefox; record what each showed. The command names a client-address header, so that the walk can send one: a table address in Illinois, one in Ohio, one in Canada, and none. Under each profile: Illinois, Ohio, a country not served; nothing chosen; the country changed after the region; a reload, a sign-out and a restart after each refusal; "Try again" from another address; a closure published while a member is through; the credit's link; the sheet by keyboard alone, at 200% zoom and in a window 320 pixels wide.
- [ ] **G4.** The scans and both gates over the tip and the pushed range.

### Group H: the record

- [ ] **H1.** The Dev Agent Record: what P1 found, the month taken, each decision that changed in the building, the walk, the mutation table's results.
- [ ] **H2.** `deferred-work.md`: dw:246 and dw:260 met for the member's place columns; dw:135 and dw:289 closed for this story. New lines for what "Owed to later stories" gives.
- [ ] **H3.** The owner-queue file: what the walk leaves.
- [ ] **H4.** Status `review`; the sprint row. An unattended session leaves its pull request open, green and unmerged: the code review merges it.

## Guards made to fail on purpose — the mutation table

Each is broken once, the named test is seen red, and the break is undone.

| # | The break | Goes red |
|---|---|---|
| 1 | the declared place not asked | `TestWhoMayEnter`, `TestTheAgeAndJurisdictionGate` (`blocked_region`) |
| 2 | the seen place not asked | `TestWhoMayEnter`, `TestTheAgeAndJurisdictionGate` (`blocked_connection`) |
| 3 | a declared closed place refused only when the connection agrees | `TestWhoMayEnter`, `TestTheAgeAndJurisdictionGate` (`blocked_region_connected_elsewhere`) |
| 4 | the profile not compared | `TestWhoMayEnter`, `TestTheAgeAndJurisdictionGate` (`illinois_under_teaching`) |
| 5 | a country's closure not applied to a declared region | `TestWhoMayEnter` |
| 6 | the markets not asked | `TestWhoMayEnter`, `TestTheAgeAndJurisdictionGate` (`country_not_served`) |
| 7 | a missing region passed as `open` | `TestWhoMayEnter` |
| 8 | a seen country that is not served refused | `TestWhoMayEnter`, `TestTheAgeAndJurisdictionGate` (`disagreeing_address`) |
| 9 | an address with no place written as `disagree` | `TestTheAgreement`, `TestTheAgeAndJurisdictionGate` (`address_not_placed`) |
| 10 | the agreement always `agree` | `TestTheAgreement`, `TestTheAgeAndJurisdictionGate` (`disagreeing_address`) |
| 11 | the search one row off at the start of a range | `TestTheTable` |
| 12 | gaps not written as rows, in `geo`'s writer | `TestTheTable`, `TestATableIsMade` |
| 13 | IPv4 inside IPv6 not unwrapped | `TestTheTable` |
| 14 | the table's checksum not compared | `TestTheEmbeddedTable` |
| 15 | "ACT" taken out of the names | `TestTheRegionNames` |
| 16 | the tool passes over an unknown name | `TestATableIsMade` |
| 17 | `US-IL` taken out of the names | `TestTheRegisterIsInTheBuild` |
| 18 | the register's file left out of what the loader needs | `TestPackSignature/refusals` |
| 19 | an embedded pack with an empty register (a test's pack in its place) | `TestTheRegisterIsInTheBuild` |
| 20 | the condition on an empty country left out of `DeclarePlace` | `TestAPlaceIsDeclaredOnce` |
| 21 | its second half left out | `TestAPlaceIsDeclaredOnce` |
| 22 | no row touched taken as recorded | `TestAPlaceIsDeclaredOnce` |
| 23 | `member_place_whole` dropped, then each of the other three | the shape test, the refusals of decision 5 |
| 24 | UPDATE granted on the whole table | the grants' tests |
| 25 | "finished" on the attestation alone | `TestWhatIsLeftOfTheFrontDoor` |
| 26 | the connection asked at the declaration alone | `TestTheConnectionIsAskedEachTime` |
| 27 | a store that fails answered as `open` at a start | `TestPlaceAtStart` |
| 28 | `PlaceAtStart` keeps the first snapshot it saw | `TestPlaceAtStart`, `TestTheAgeAndJurisdictionGate` (`closed_later`) |
| 29 | a refused place answered before a refused age | `TestTheFrontDoorRuns` |
| 30 | the seen place put in the sheet's answer | `TestTheFrontDoorRoutes` |
| 31 | a region of another country taken from the body | `TestTheFrontDoorRoutes` |
| 32 | the regions left out of the sheet's version | `TestTheFrontDoorRuns` |
| 33 | the address in a log line | `TestTheAgeAndJurisdictionGate` (`address_nowhere`), the log scan |
| 34 | `markets` left out of `Missing()` | `TestSignUpWaitsForEverything` |
| 35 | `checkOrigins` takes any address that begins with the credit's | `checkOrigins`' tests |
| 36 | the floor row's variable plant dropped | the floor table |
| 37 | one subtest's name leaves the job's line | the required-checks tests |
| 38 | a listed word in the refusal's copy | `lexiconcheck` |
| 39 | each of the four messages left out of `fixedMessages` | the log scan; `TestABadTableStopsTheStart` for `place table refused` |
| 40 | the wiring given a lookup that answers nothing | `TestTheInstanceUsesTheEmbeddedTable` |
| 41 | the tool's own look-up of every network left out | `TestATableIsMade` |
| 42 | the last network of a /64 kept in place of the first | `TestTheTable` |
| 43 | the start goes on after a refused table | `TestABadTableStopsTheStart` |
| 44 | a missing market closes the door for nobody | `TestTheFrontDoorNeedsEveryDocument` |

## Dev Notes

### Traps

- **"The teaching profile" is stored as `core`, and "wellbeing" as `teaching_profile`** (spine:276). The register's row for Illinois names `teaching_profile`, which is wellbeing. Use the constants.
- **A CHECK that gives NULL passes.** `left(declared_region, 2) = declared_country` alone lets a region with no country through. The constraint's text, as tried: `(declared_country IS NOT NULL OR (declared_region IS NULL AND region_agreement IS NULL)) AND (declared_region IS NULL OR left(declared_region, 2) = declared_country)`.
- **A CHECK's error quotes the whole row,** the address of sign-in included ("Failing row contains …"). Wrap the store's errors as 4.2 does, and never log one.
- **`$3` needs its cast** in `$3::text IS NOT NULL`, or Postgres cannot tell its type.
- **`UK` is not a code.** The country is `GB`, and its regions are `GB-ENG`, `GB-NIR`, `GB-SCT` and `GB-WLS`.
- **Puerto Rico is a country of its own** in the table and in 3.8's list, and not a region of the United States. A closure of `US` does not close `PR`.
- **`XK` can be seen and never declared.** It disagrees with everything, and that is all.
- **The two IPv6 rows of one /64.** The file has networks longer than /64. Take the first, and do not let a second open a new row at the same start.
- **Go's gzip may write other bytes in another version of Go.** So a remade table can differ from the committed one byte for byte and hold the same rows. Compare what is unpacked.
- **Do not name the boundary gate's pattern** in a comment that explains the hexadecimal: the comment would be a hit.
- **Each command's binary has its line in `.dockerignore`** (`server/lexiconcheck` and its like), and in no `.gitignore`. Without the new line, a binary left by a bare `go build` would change the build identity.
- **`go get` marks the module `// indirect`.** `cmd/placetable` imports it, so take the mark off. Do not run `go mod tidy`: it reports differences that are other stories' (dw:138).
- **The member's identifier does not go into `transport`'s calls beside the address** in any log. The access log already leaves both out.
- **`Intl.DisplayNames` names codes that are not countries.** The list comes from the server.
- **`identity` may not import `app` or `core`.** `Missing()` still reaches it as a function from `cmd`.
- **The log scan plants `192.0.2.77`** (`server/cmd/instance/logscan_test.go:27`). Give the scan's own wiring a lookup that places it, or the lines of a refusal are never reached.
- **Scaffold copy** may not hold "safe", "approved", "certified" or "compliant". No copy, name or comment says that a location was verified.

### Testing standards

3.2's hold: Go tests beside what they test, database tests under `INSTANCE_REQUIRE_DB=1` with none skipped, no JavaScript test runner. No test goes to DB-IP's server.

### Outside documentation

- **DB-IP, "IP to City Lite"** (https://db-ip.com/db/download/ip-to-city-lite, read on 25 December 2026): monthly; "licensed under a Creative Commons Attribution 4.0 International License"; "In the case of a web application, you must include a link back to DB-IP.com on pages that display or use results from the database", with the words "IP Geolocation by DB-IP".
- **`oschwald/maxminddb-golang/v2` v2.6.0,** ISC. In the trial it read the file with `Open`, `Networks`, `Lookup` and `Decode`.

### References

- The acceptance text: the heading "Story 4.7" in epics.md. Its neighbours: Stories 3.8, 4.5, 4.6, 4.8, 5.2, 6.4, 8.2, 9.3, 10.1 and 10.4.
- FR-35, FR-45, FR-53, D-10, G-8 and Appendix C's Member row in the archived PRD (prd:426, prd:493, prd:542-546, prd:981-982, prd:1082, prd:1307); the gate test (prd:1285); the order of the front door (prd:95).
- CCR-27 and CCR-57 (ccr:250, ccr:525); the gate test (ccr:604-606); the register's key (ccr:629).
- AD-1, AD-10, AD-14, AD-16, AD-24, AD-27, AD-28 and the conventions (spine:82, spine:142, spine:175, spine:187, spine:240, spine:258, spine:264, spine:271, spine:276, spine:284); the pins (spine:297, spine:320); the deferred map of names (spine:410).
- M2's sixth step and M11 (ux:52, ux:116-126).

## Owed to later stories

- **Story 4.8.** The recipients' sheet goes before `location`. The front door is complete, as far as this sheet goes, when `MayEnter` is not `incomplete`; whether the member may enter is asked beside it, by `PlaceAtStart`, and only `open` starts a session. "Finished" is that story's to redefine. The recipients need not name DB-IP: nothing is sent to it.
- **Story 5.2.** `PlaceAtStart`: `closed`, `not_served` and `connection` are `jurisdiction_refused`; `incomplete` is `front_door_incomplete`; an error starts nothing. It needs the client's address, which 5.2's file does not carry from the socket's route into the start: its list of functions and its order of the start have no place for one.
- **Story 5.9.** The words for `jurisdiction_refused` on the session screen: the page reads the front door again, and shows what that answers.
- **Story 6.4.** The crisis services follow the declared country, and a member who moved has the old one (ruling 2).
- **Story 8.2.** The export shows the declared place and the agreement; an empty agreement is to be put in words.
- **Story 8.4.** Deleting the account is the only way to declare another place.
- **Story 9.3.** A member who comes by a launch token passes this sheet too. The inline embed's own front door needs the credit, and a link that opens outside the frame.
- **Stories 10.1 and 10.4.** The sheet, the refusal and the credit in each shell.
- **The first pack that says `enter_with_conditions`.** Nothing reads the condition (decision 3).
- **Every refresh of the table.** `placetable`, then the gates, in one commit.
- **A story nobody has yet:** a member changes the place they live in (ruling 2).
- **The owner.** Four rulings, the table's rhythm, the copy and the tests, in the owner-queue file.

## Dev Agent Record

### Agent Model Used

### Debug Log References

### Completion Notes List

### File List

### Change Log

- 25 December 2026: created by an unattended session under the owner's standing instructions of 24 December 2026, against 5c5cf3a. Four rulings listed for the owner's read and each taken under delegation; no changeset; the owner-queue file started. Status ready-for-dev.
