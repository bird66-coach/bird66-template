---
baseline_commit: 3c72105
---

# Story 2.4: The scheduled schema and the schema gate

Status: done

<!-- Created 2 October 2026 by bmad-create-story against 3c72105, main after Story 2.3 merged (#128). Every cite below is against 3c72105 unless it names the archive.

Five parallel read-only extractions came first:
- the server code: the schema runner and every test in its package, the migrator, the test-database helper, every seam assertion that a new table, a new storage package or a new command meets, the required-checks file and the workflow's shape tests, the gate commands as patterns, `go.mod`, denyscan and the boundary gate on the clean tree;
- the governing text: the archived PRD's Appendix C whole, FR-3, FR-7, FR-41, FR-43, FR-44, FR-46, FR-57, FR-84, FR-85, D-1, D-2, D-4, D-10, D-11, D-12, NFR-7; the 27 September alignment changeset that amended Appendix C; the spine and its archived decision log and reviews; the readiness report; the requirements file; the changesets in the tree;
- a gap check of Appendix C against the spine, every later story's acceptance text, and the two sign-in libraries the spine pins (go-webauthn v0.18.2 and zitadel/oidc v3.51.8, read in the module cache);
- the prior stories' records, 1.3 to 2.3, and both deferred-work files, for everything owed to this story;
- experiments on a throwaway database on the local Postgres 17.11 server: what the catalogue reports for every kind of relation, type and object, how a column's types nest, what `information_schema` hides, what a role under `SET ROLE` can and cannot create, and how name tokens match.

The claims that decide the rulings were then read by hand: go-webauthn's backup-flag check, assertion 13's exemption list and its one member-scope table, the classifier prompt's comment on the Record's labels, the blank-database test's own note that the gate supersedes it, the required-checks header, the CI test job, the workflow test's pins, FR-57's and the glossary's wording, and the decision log's line recording the 27 September changeset.

Validation round one used two fresh-context agents: a combined citation check and skeptic, and a literal trial that built the story as written in a scratch clone, group by group, on the local server and on a throwaway cluster that checks passwords, and ran every mutation row. With its own smallest fixes the trial's tree was green on both runs (644 passes and nothing skipped on the password run; 642 and the two password tests skipped on the trust run), with 19 seam assertions, the gate at exit 0 ("24 tables, 126 columns as scheduled; self-test passed" on the original text's schedule), denyscan and the boundary gate clean, and only the retired test leaving the census.

Round one found 2 blockers, about 25 majors and about 15 minors:
- the self-test's plants ran with the superuser's default search path, so `ALTER TABLE revision` found no table and `CREATE TABLE` could not write to `public`; each plant transaction now sets the search path to the schema;
- the cleanup test asked for a lock key `Run` does not take, in a database whose name the test cannot know; `Run` now has two test hooks;
- splitting Appendix C's fields at every `"; "` broke two phrases that hold `"; "` inside parentheses, and the design's field labels were shortened, not verbatim; the split is at depth 0 and every label is the phrase;
- nothing tied a table to its Appendix C row, so any same-class field could sit in any table; every table now has a home row, and two AD-9 rules that `class` already covered are gone;
- the skeptic held that Ruling 1 option A sits against "Appendix C schedules every stored field" (D-12(7)) and that Ruling 5 option A sits against the governance rule; both now recommend option B;
- the re-keyed assertion 13 would not help Story 2.6 as claimed, since events are written through append functions whose statement names no table; the claim is gone and the mapping is owed to 2.5;
- retiring the blank-database test dropped its guards against a CHECK or a default coming back; it is rewritten, not retired;
- `summary`, `audio` and `recording` in every table would refuse what the PRD permits (a summary the member confirmed; operator voice assets); they now apply in member-linked and pseudonymous tables only. `tenant` alone missed the forms Story 2.2's key test refuses;
- the cleanup used a fresh background context, which assertion 14 refuses;
- B's real-schedule test and D's plant depended on later groups; the groups are reordered;
- the edit for the passkey's backup state and the edit naming the chain's three values were wider than the tree needs; both are dropped;
- several plants produce more than one difference, so "exactly its kind" could not be written; each plant now lists its set;
- the mutation table: row 33 could not go red (pgx prints no password), row 18 could not go red on built-in types, row 23 named a test with no such plant, row 35 named a test that does not fail, and rows 13, 14, 20 to 22 and 34 to 39 named too few reds; each is fixed, scoped or re-listed;
- the rest were cites, an owed item missed (dw:225), dw:220's limb that missed functions, and wording.

Validation round two used two fresh agents: a combined skeptic and citation check of the rewrite, with three probes on the local server, and a literal trial that brought round one's tree up to the rewrite. The trial built every group (seven commits) and stalled before it reported, so its findings are lost; its tree carries into round three. The skeptic found no blocker, 8 majors and 10 minors, every major in a mechanism round one's fixes introduced:
- `Read`'s pinned search path does nothing outside a transaction, so `Read` now takes a `*sql.Tx`; and the search-path test's path left out `pg_catalog`, which is then searched first, so the test could never go red;
- the read plants shared one database and were never rolled back; each now runs in its own rolled-back transaction;
- a materialised view has its own `_RETURN` rule, and a table's own row types made one superuser table three ownership lines; type ownership is now standalone types only, and every expected set is a set of kinds;
- the validator's base schedule of three rows could not pass the pseudonym and consent rules, and its `class` and `fields` plants tripped other rules; the base has four rows;
- mutation row 39 could not go red outside an exempt package, rows 45 and 46 could not go green past the pin, and the rewritten chain-shape test had lost the old guard against an extra index; each is fixed, and row 48 is new;
- the rest were reds listed that cannot go red, a fail-closed rule that could hide row 40, phrase counts and a column list the real-schedule test needs, the four kinds the order test holds, the sentinel words a storage package cannot import, the race in swapping package variables, a reworded decision 5, and two cites.

A narrow round three brought round two's tree up to the rewrite (the tree had departed from the text in eleven places, and the text was right each time), ran all 48 mutation rows, and read round two's changes as a skeptic. With its smallest fixes, both runs were green (652 passes and nothing skipped on the password run; 650 and the two password tests skipped on the trust run), "all 19 seam assertions pass", the gate at exit 0 ("24 tables, 124 columns as scheduled; self-test passed"), denyscan, the boundary gate and the required-checks tests clean, and only the retired test leaving the census. Every one of the 48 rows then went red in (a) and green in (b). It found 0 blockers, 5 majors and 9 minors:
- the `class` plant could not catch row 3's mutation; it plants a table whose row is no row too;
- rows 21, 22 and 24 left out `TestAScheduleBreachIsADifference`, which the failing self-test also reddens; row 21's (b) stayed red on the self-test test's "first plant"; that test now accepts any plant;
- row 35's column collided with a read plant's name, and rows 35 and 36 listed subtests whose sets already hold an added column;
- the rest were a comment naming a story, how the six roles' existence is checked, the sentinel's wrapping, a missing import, how "not an array type" is read, a test helper another package cannot import, three row notes, and the column count.

This revision carries every fix from rounds one, two and three. The owner's read on 3 October 2026 took all five rulings as recommended (1 B, 2 A, 3 A, 4 A, 5 B) and endorsed the twelve decisions. Status is `ready-for-dev`. -->

**This file names no other business and not the owner.** D-15 rules: "From then on, scaffold planning documents and stories name no other business" (prd:1027). The boundary gate and denyscan's secret scan both read this file. Material that left the tree is "the archived material"; the business it came from is "the archived business".

**How this file cites.** `docs/PLANNING-RECORD.md` has the forms. `prd:<line>` is the archived PRD. `spine:<line>` is `ARCHITECTURE-SPINE.md` in this tree. `memlog:<line>` is the spine's archived decision log, and `reviews/<file>:<line>` its archived review files. `alignment:<line>` is the archived `docs/decisions/CHANGESET-prd-architecture-alignment-2026-09-27.md`. `epics:<line>` is `epics.md` in this tree. `1-3:<line>` is Story 1.3's archived file; `1-8`, `2-1`, `2-2` and `2-3` are in this tree. `dw:<line>` is `deferred-work.md` in this tree. Code paths are relative to the repository root. A dependency's source is cited as `<module>@<version>/<file>:<line>` in the Go module cache. "The probe database" is the throwaway database on the local Postgres 17.11 server on which the fifth extraction ran its experiments; "the round-one trial" is the literal trial's tree. Neither exists now; their results are reported here as observed.

## What the tree holds that the acceptance text assumes

**Twenty facts decide this story's shape.**

1. **Appendix C maps columns to rows, and names no column.**
   - "Exact column names are the architecture's, and each must map to exactly one row here" (prd:1299). "Changing this appendix needs the owner's approval (D-12)" (prd:1299); "Appendix C schedules every stored field" (D-12(7), prd:1007).
   - The spine names no column. Its one column word is `status` on revisions (spine:141). It gives conventions only: snake_case (spine:273), typed identifiers (spine:270), `timestamptz` (spine:271), SHA-256 hex (spine:272).
   - So this story fixes every column name for the first time. → Ruling 5; decision 1.

2. **Some rows name no link to the row they belong to.**
   - Member credential schedules "passkey credential identifier and public key" (prd:1306), but no member identifier. The table is member-linked, deletion removes "credentials" with the member (spine:232), and go-webauthn looks a member's credentials up by member.
   - Configuration, Vendor and processor terms, and Pack overlays carry no revision identifier (prd:1328-1330). Only Content says "every row keyed by revision identifier" (prd:1327). Yet "A revision is a snapshot of all operator content and configuration" (spine:164), and the revision's "kind of change" includes configuration, overlay and processor terms (prd:1326).
   - Where Appendix C wants a link it writes one: Host link, Record and Course position list "member identifier", and Consent key writes its mapping with "→" (prd:1307-1310). Operator credential and setup-agent tokens sit in the Operator user row with the operator identifier (prd:1325).
   - → Ruling 1.

3. **The tree and the libraries need fields Appendix C does not schedule.** Each is literal in a governing text or a pinned library:
   - **the passkey's backup-eligible flag.** go-webauthn refuses a sign-in when the stored flag differs from the authenticator's: "Backup Eligible flag inconsistency detected during login validation" (`github.com/go-webauthn/webauthn@v0.18.2/webauthn/login.go:402-405`). A synced passkey reports the flag set, so a credential stored without it fails at its first sign-in after registration. The backup-state flag is not compared, and is not needed. The same holds for the operator's passkey (prd:1325);
   - **a revision's creation time.** A revision "records who, when, the content hash" (the glossary, prd:120); "Every accepted write is a revision: who, when, the content hash" (FR-57, prd:564); Story 3.2 stores "author, time, parent" (epics:752); and after a restart the instance finds the last passed snapshot to keep serving it (epics:790);
   - **the pack hash on the `pack_loaded` event.** "The pack version and hash are … written to the event log at start" (FR-7, prd:209; epics:658). The event log's only hash field is the "assembled prompt hash (session start only)" (prd:1316);
   - **AD-26's sequence numbers.** "Each entry carries a sequence number, and Postgres holds the high-water sequence" (spine:250). The tombstone row schedules "deleted member identifier; deleted at" (prd:1331), and nothing schedules a sequence on a token revocation or a key retirement;
   - **an identifier for each key.** A revocation marker holds "only random identifiers and dates" (spine:250), and re-applying one after a restore must find its row. ID tokens are "RS256 … from one active key rotated with overlap" (spine:192), which a verifier picks by key identifier. The Keys row lists no identifier (prd:1332).
   - The 27 September changeset was itself written because "The design needs to store some things Appendix C has no row for … the stories that need them cannot be built until this is decided" (alignment:12). → Ruling 2.

4. **A hash chain is one field and three values.** Each log "carries one hash chain in insertion order" (spine:150); Appendix C writes "hash chain" once per log row (prd:1316-1319). A verifier needs each row's place in the order and its link to the row before, so the field is three columns. Several columns may map to one phrase, as a declared country and a region do. → decision 9.

5. **The runner's own table is scheduled nowhere.** `schema_applied` (`server/storage/schema/schema.go:63-68`) has no Appendix C row. "exclude the runner's bookkeeping or amend Appendix C (owner approval, D-12(7)); put it at 2.4's read" (dw:41; 1-3:649-652; dw:156; dw:192). Ruling 1 of Story 2.3 kept Appendix C unchanged for the rotation record (2-3:895), which is a different question. → Ruling 3.

6. **The four revision-keyed rows are files.** "Uploads are stored and committed as extracted text" and "A revision is a snapshot of all operator content and configuration: canonical files under `content/` with a manifest of their SHA-256 hashes" (spine:163-164). "Each operator-writable kind has one `core` check function and one canonical serialisation used for its hash and its committed file" (spine:276). The Content row lists kinds, not fields: "courses, units, gate requirements" (prd:1327). The stories that define those kinds are in Epics 3, 4, 5, 6 and 7, and no kind's check exists yet. → Ruling 4.

7. **The never-scheduled list is longer in Appendix C than in the acceptance text.** Appendix C's has seven items, including "a summary not confirmed by the member as theirs (CCR-35)", "member audio (FR-15); operator voice assets are content" and "an email address, IP address, code or token in any log table" (prd:1336-1344). The acceptance text lists six and drops the summary (epics:623). The PRD permits "a summary marked as theirs" (FR-41, prd:470; D-10, prd:981), and operator voice assets as content (prd:1327). → decision 4.

8. **A name rule and a type rule catch different things, and neither sees a value.**
   - On the probe database, token matching (a name split on `_`) caught `risk_level`, `dial_position`, `interface_state`, `referral_flag`, `mental_state`, `date_of_birth`, `dob`, `member_audio`, `ip_address` and `client_ip`, and missed `clientip`, `ipaddr` and `dateofbirth`; substring matching caught those and also fired on `membership_id` and `recipient` (`ip`), `zip_code`, `dialog_turn` and `affected_rows`.
   - A recursive walk over each column's type (domain base, array element, composite member, range subtype) found an `inet` in every one of fourteen wrapped shapes. It cannot find an address held in `text`, `jsonb` or `bytea`.
   - So the equality of the schedule and the catalogue is the real guarantee; the never-scheduled list is a backstop that stops the schedule from naming a forbidden field. → decisions 4, 5.

9. **`information_schema` hides what the gate must see.** It omits materialised views and composite types, and as a role with only `USAGE` it returned no table at all while `pg_class` returned fourteen (the probe database). `pg_attribute` also returns system columns (`attnum <= 0`), dropped columns (`attisdropped`), and the columns of indexes and sequences. → decision 6.

10. **Columns, tables and other carriers.** A gate that compares tables and columns misses a view's literal, a function's body, a comment, an enum's labels, a sequence's value and a large object (the probe database). Large objects are per database and carry no schema; a role under `SET ROLE` made one. → decision 6.

11. **`SET ROLE` is not a boundary.** The migrator applies the chain under `SET ROLE "<prefix>owner"` (`server/storage/migrate/migrate.go:138-148`). On the probe database a file holding `RESET ROLE; CREATE TABLE public.escape2 (…)` succeeded, and the table belonged to the superuser. "The story that writes the next migrations adds a scan, or an ownership check over every relation after the chain" (dw:220). → decision 6.

12. **The test database is shared, and the owner role has no search path.** Every test has a private schema in one database (`server/storage/dbtest/dbtest.go:33-86`), so a gate that reads every schema would see other tests'. CI's database user is a superuser (`.github/workflows/ci.yml:92-102`), and so is the local developer's; both may create a database. The migrator sets a search path for the five serving roles only (`migrate.go:291-293`), so a session under `SET ROLE "<prefix>owner"` keeps the superuser's default path, `"$user", public`, finds no scheduled table, and cannot create in `public` (the round-one trial). → decisions 6, 7.

13. **A type renders by the session's search path.** `format_type` gave `mood` with the type's schema on the path and `g.mood` with only `pg_catalog` (the probe database). Built-in types render the same either way, so only a user-defined type can show the difference. → decision 6.

14. **Postgres 17 in CI, 18 in production.** CI runs `postgres:17` (`ci.yml:90`); the spine pins Postgres 18 (spine:296). From the release notes (not tested: 18 is not installed here): 18 makes a generated column `VIRTUAL` when the kind is omitted, and stores NOT NULL as a `pg_constraint` row with `contype = 'n'`; `attnotnull` is kept. The blank-database test already allows `contype = 'n'` (`server/storage/schema/schema_test.go:239-241`). → decisions 6, 10.

15. **The next migration breaks four pins, and one test holds what the gate will not.**
   - `version_test.go:11` names `0001_schema_applied.sql`.
   - `pins_test.go:14-16` pins every file's digest; a new file needs a row (dw:214).
   - `TestABlankDatabaseHoldsOnlyTheTrackingTable` (`schema_test.go:188-251`) pins the migrated schema to the tracking table; its comment says "The story that adds the next migration changes this test, and Story 2.4's schema gate supersedes it" (`:193-194`). Its limbs for constraints and column defaults (`:239-243`) are what holds FR-3's "no method-carrying CHECK" (prd:175) and `LINEAGE.md:13`'s "A blank database migrated from this chain holds none of these files' objects".
   - `TestTheLineageNamesEveryOldMigration` refuses a new file whose name the lineage lists (`schema_test.go:331-335`): `0002_content_strings.sql` would fail.
   - → decision 10.

16. **Where a gate's code may live.**
   - Only `storage` may import a Postgres driver, test files included (assertion 12, `server/cmd/seamcheck/main.go:192-221`).
   - A `storage` package outside four named ones that runs SQL needs a `MemberID` parameter on every function that does (assertion 13, `main.go:257-283`). The four (`storage/schema`, `storage/dbtest`, `storage/lifetime`, `storage/migrate`) may instead name no member-scope table (`:264`), and today that list is `[]string{"members"}` (`:398`). Table names are read with their schema qualifier kept (`:441-455`), so `instance.member_turn` would not match `member_turn`.
   - `context.Background` and `context.TODO` are allowed outside tests only in a `main.go` directly under `cmd/<name>/` (assertion 14); `context.WithoutCancel` is allowed and printed (`main.go:494-529`).
   - No exported interface outside `ports` (assertion 8).
   - A command may import `storage`, not another command (`layout.go:75-83`).
   - → decisions 7, 11.

17. **Assertion 13 is owed its re-keying.** "AD-9 has three classes of table, so it is re-keyed to member-linked tables when the schedule lands (Story 2.4), and its `Handle()` limb is re-keyed or retired with it" (dw:122; dw:193). Its scratch trees are built by one helper (`server/cmd/seamcheck/seamcheck_test.go:19-41`). Events are written only through an append function (AD-10, spine:144; AD-11, spine:150), whose call names no table. → decision 11; Owed, Story 2.5.

18. **A new required check is a job, a row and a `needs:` entry, and seven more pins.**
   - "A later story that adds a check adds a job, its row here, and its `needs:` entry in the build gate, in one commit" (`ci/required-checks.tsv:14-15`).
   - The workflow test needs the job's checking lines (`server/cmd/requiredchecks/workflow_test.go:241-257`) and its timeout (`:277-280`); the job, `needs:` and file sets must be equal (`:323-368`); the parse guard needs the first seven keys contiguous and the list ending in `build-gate` (`:544-557`).
   - `requiredchecks_test.go` pins `theEight` (`:17-19`), the row order (`:343-355`), and "8 of 8" and "7 of 8" (`:129`, `:131`, `:141`, `:195`).
   - Only the `test` job has a Postgres service (`ci.yml:88-100`).
   - "A check that is one test gets a job of its own, and that job must fail when its test did not run … The first story that adds such a check builds that proof" (`required-checks.tsv:15-17`). A command whose self-test runs inside it on every run is not one test (1-8 fact 19).
   - → decision 8.

19. **denyscan reads JSON and Go; it does not read SQL.** Pattern rows match lower-case substrings of `.go`, `.json` and `.yml` files, comments included (`server/cmd/denyscan/main.go:118-135`, `:773-806`). `.sql`, `.tsv` and `.md` are read by the secret scan only. Every word of Appendix C, and every word this story needs (`audio`, `emotion`, `score`, `risk`, `mental`, `ip`, `birth`, `email`, `token`, `tenant`, `summary`, `pseudonym`, `consent`, `tombstone`), matches no row; `voiceprint`, `speaker_embedding`, `storekit`, `health_connect` and `phq9` do (round one checked every pattern against prd:1297-1344). → working rules.

20. **The classifier prompt's comment promises what the Record cannot hold.** "the transcript's labels are fixed next by the Record's schedule and the schema gate (Story 2.4)" (`server/core/classifierprompt.go:64-66`). The Record holds "the member's own words, verbatim" (prd:1308): it has no speaker column, so it fixes no label. → Owed, Story 5.5.

## Story

As an operator,
I want my database to hold exactly the fields the approved schedule permits, and the build to fail on any other,
So that I can show a regulator that nothing about a member is stored beyond what the law allows.

## Acceptance Criteria

From epics:618-625. The numbers are this file's.

**Given** PRD Appendix C as amended on 27 September 2026
**When** a machine-readable copy of Appendix C is written beside the migrations and the migrations creating every scheduled table are added to the chain

1. **AC 1.** Every column maps to exactly one Appendix C row, and every table is classed member-linked, pseudonymous append-only, or operator-and-instance (AD-8, AD-9).
2. **AC 2.** The per-member pseudonym exists only as a field of the member row, and the consent pseudonym's only mapping is the consent key table (AD-9).
3. **AC 3.** The schema gate compares the live catalogue with the machine-readable schedule and fails on any difference: an added table, an added column, or a missing one (FR-85; CCR-28, CCR-35, CCR-36, CCR-41).
4. **AC 4.** The gate also fails on any column matching the "never scheduled" list: a dial position, interface state or referral flag against a member; a mental state, risk level, emotion or score; member audio; an IP address; a date of birth; an email, code or token in a log table (FR-44, FR-85).
5. **AC 5.** Planted self-tests add one extra column, one extra table, and one "never scheduled" column, and each turns the gate red.
6. **AC 6.** The schema gate is added to the required-checks file.

**How each is read here.**
- **"As amended on 27 September 2026"** is the archived PRD's Appendix C, which carries every edit of the alignment changeset (memlog:66; alignment:5). Under Rulings 1 to 3 it is also amended by `docs/decisions/CHANGESET-appendix-c-2026-10-02.md` before development; the schedule copies Appendix C as amended then.
- **AC 1.** Every table has one home row, and every one of its columns maps to that row and to one or more of its field phrases, verbatim. "Exactly one row" is checked on the schedule by the validator (decision 2), and the gate holds the database to the schedule.
- **AC 2.** Two validator rules on the schedule (decision 3).
- **AC 3.** "Any difference" covers more than the three named: a column's type or nullability, a relation of any kind (view, materialised view, foreign table, partition), a sequence, a standalone type, a comment, a large object, an object in any other schema, and an object not owned by the owner role (decision 6). The live catalogue is a database the gate migrates from the chain, as AD-21 runs every gate "against an ephemeral instance" (spine:220).
- **AC 4.** Appendix C's list, all seven items, including the summary the acceptance text leaves out (fact 7; decision 4); as name tokens, and for an address as types too. It runs on the schedule and on the catalogue.
- **AC 5.** The gate plants each on every run, in a transaction it rolls back, before it reports, and exits 2 if a plant does not turn its comparison red (decision 7). Go tests plant the same, and more.
- **AC 6.** A job, a row and a `needs:` entry, in one commit (fact 18; decision 8).

## The design, as this story leaves it

Written for the recommended option of every ruling: Ruling 1 option B, Ruling 2 option A, Ruling 3 option A, Ruling 4 option A, Ruling 5 option B. Where another option changes a task, the task says so.

```text
server/
  storage/schema/sql/0002_scheduled_tables.sql   # new: every scheduled table
  storage/schema/sql/schedule.json               # new: the machine-readable copy of Appendix C
  storage/schema/                                # embeds schedule.json too; pins, version, lineage and the chain-shape test follow 0002
  storage/schedule/                              # new: parse and validate the schedule, the never-scheduled list; no SQL
  storage/schemagate/                            # new: read the catalogue, compare, plant, the whole gate run
  storage/dbtest/                                # gains Database; BaseURL refuses a query key it would drop
  cmd/schemagate/                                # new: main.go only
  cmd/seamcheck/                                 # assertion 13 re-keyed to the schedule; storage/schemagate exempt
  cmd/requiredchecks/                            # the ninth row
ci/required-checks.tsv                           # the ninth row
.github/workflows/ci.yml                         # the schema job
docs/decisions/                                  # two changesets, applied before development
```

### The tables (`0002_scheduled_tables.sql`)

Every table is created in the migrator's search path, never schema-qualified: the migrator applies the chain as the owner role in the schema `instance` (tests: a private schema) (`migrate.go:138-148`; 2-3:864). No table names a role. No CHECK, foreign key, default, index beyond the keys below, function, trigger, view, sequence, type or comment.

The **Phrase** column is the field phrase of the table's home row, verbatim from Appendix C as amended (the tags A1 to A7 and B1, B2 are the changeset's edits). A phrase cut short here with "…" is written whole in the schedule.

**Member-linked**

| Table (home row) | Column | Type | Null | Phrase |
|---|---|---|---|---|
| `member` (Member) | `member_id` | text | no, key | member identifier |
| | `login_identifier` | text | yes, unique | login identifier (email; absent for a member known only through a host link) |
| | `age_band` | text | yes | declared age band (18 to 24, 25 and over) |
| | `declared_country` | text | yes | declared country and, where the register decides at that level, region |
| | `declared_region` | text | yes | the same |
| | `region_agreement` | text | yes | IP-region agreement (agree or disagree) |
| | `age_signal_kind` | text | yes | kind of age signal used |
| | `pseudonym` | text | no, unique | pseudonym key |
| | `created_at` | timestamptz | no | created at |
| `member_credential` (Member credential) | `credential_id` | bytea | no, key | passkey credential identifier and public key |
| | `member_id` | text | no | member identifier (B1) |
| | `public_key` | bytea | no | passkey credential identifier and public key |
| | `backup_eligible` | boolean | no | backup-eligible flag (A1) |
| `host_link` (Host link) | `host_issuer` | text | no, key with the next | host issuer |
| | `host_member_id` | text | no | opaque host member identifier → member identifier |
| | `member_id` | text | no | the same |
| `member_turn` (Record: member turns) | `member_id` | text | no | member identifier |
| | `session_id` | text | no | session identifier |
| | `words` | text | no | the member's own words, verbatim |
| | `said_at` | timestamptz | no | time |
| `course_position` (Course position) | `member_id` | text | no, key with the next | member identifier |
| | `course_id` | text | no | course identifier |
| | `completed_unit_ids` | text[] | no | completed unit identifiers |
| | `updated_at` | timestamptz | no | updated at |
| `consent_key` (Consent key) | `consent_pseudonym` | text | no, key | consent pseudonym → login identifier, or host issuer and opaque host member identifier |
| | `login_identifier` | text | yes | the same |
| | `host_issuer` | text | yes | the same |
| | `host_member_id` | text | yes | the same |
| | `retention_date` | date | no | retention date |

**Pseudonymous, append-only**

| Table (home row) | Column | Type | Null | Phrase |
|---|---|---|---|---|
| `event_log` (Event log) | `chain_seq` | bigint | no, key | hash chain |
| | `pseudonym` | text | yes | pseudonym (absent for instance events) |
| | `session_id` | text | yes | session identifier (the same identifier the Record uses, …) |
| | `event_type` | text | no | event type (disclosure, terms, attestation, …) |
| | `modality` | text | yes | modality (text, audio) for disclosure events |
| | `version` | text | yes | statement or document version |
| | `prompt_hash` | text | yes | assembled prompt hash (session start only) |
| | `pack_hash` | text | yes | pack hash (pack loaded only) (A3) |
| | `recorded_at` | timestamptz | no | time |
| | `prev_hash` | text | no | hash chain |
| | `chain_hash` | text | no | hash chain |
| `safety_log` (Safety log) | `chain_seq` | bigint | no, key | hash chain |
| | `pseudonym` | text | no | pseudonym |
| | `event_type` | text | no | event type (risk, referral, false positive) |
| | `classifier_route` | text | yes | classifier route |
| | `statement_id` | text | yes | statement identifier |
| | `served_country` | text | yes | served jurisdiction (country, and region where the register decides at that level) |
| | `served_region` | text | yes | the same |
| | `recorded_at`; `prev_hash`, `chain_hash` | as `event_log` | | time; hash chain |
| `suppression_log` (Suppression log) | `chain_seq` | bigint | no, key | hash chain |
| | `pseudonym` | text | no | pseudonym |
| | `filter_rule_id` | text | no | filter rule identifier |
| | `recorded_at`; `prev_hash`, `chain_hash` | as `event_log` | | time; hash chain |
| `consent_record` (Consent record) | `chain_seq` | bigint | no, key | hash chain |
| | `consent_pseudonym` | text | no | consent pseudonym |
| | `consent_kind` | text | no | consent kind |
| | `version` | text | no | version |
| | `recorded_at`; `prev_hash`, `chain_hash` | as `event_log` | | time; hash chain |

**Operator and instance**

| Table (home row) | Column | Type | Null | Phrase |
|---|---|---|---|---|
| `operator_user` (Operator user) | `operator_id` | text | no, key | operator identifier |
| | `login_identifier` | text | no, unique | login identifier |
| | `role` | text | no | role |
| `operator_credential` (Operator user) | `credential_id` | bytea | no, key | operator passkey credential identifier and public key |
| | `operator_id` | text | no | operator identifier |
| | `public_key` | bytea | no | operator passkey credential identifier and public key |
| | `backup_eligible` | boolean | no | operator passkey backup-eligible flag (A2) |
| `setup_agent_token` (Operator user) | `token_hash` | text | no, key | setup-agent tokens (token hash, scope, expiry, revoked at, revocation sequence number) (A2) |
| | `operator_id` | text | no | operator identifier |
| | `scope`, `expires_at`, `revoked_at`, `revocation_seq` | text not null; timestamptz not null; timestamptz null; bigint null | | the setup-agent tokens phrase |
| `revision` (Revision) | `revision_id` | text | no, key | revision identifier |
| | `parent_id` | text | yes | parent |
| | `author` | text | no | author (operator or setup agent) |
| | `change_kind` | text | no | kind of change (content, configuration, overlay, processor terms) |
| | `content_hash` | text | no | content hash |
| | `checks` | text | yes | checks run and results |
| | `commit_sha` | text | yes | commit |
| | `status` | text | no | status (draft, publishing, passed, failed) |
| | `created_at` | timestamptz | no | created at (A4) |
| `content_file` (Content) | `revision_id` | text | no, key with `path` | every row keyed by revision identifier |
| | `path`, `body`, `sha256` | text; bytea; text, all not null | | every other phrase of the row |
| `configuration_file` (Configuration) | `revision_id` | text | no, key with `path` | every row keyed by revision identifier (B2) |
| | `path`, `body`, `sha256` | as `content_file` | | every other phrase of the row |
| `processor_terms_file` (Vendor and processor terms) | as `configuration_file` | | | the same, of its row |
| `overlay_file` (Pack overlays) | as `configuration_file` | | | the same, of its row |
| `deletion_tombstone` (Deletion tombstone) | `deleted_member_id` | text | no, key | deleted member identifier |
| | `deleted_at` | timestamptz | no | deleted at |
| | `tombstone_seq` | bigint | no, unique | sequence number (A5) |
| `host_verification_key` (Keys) | `key_id` | text | no, key | a key identifier for each key below, and a retirement sequence number for each retired key (A6) |
| | `host_issuer`, `public_key`, `created_at`, `retired_at` | text not null; bytea not null; timestamptz not null; timestamptz null | | host launch-token verification keys (public only, …), per host issuer, with rotation dates |
| | `retirement_seq` | bigint | yes | the A6 phrase |
| `used_launch_token` (Keys) | `host_issuer` | text | no, key with the next | used launch tokens (host issuer, token identifier) and their expiry |
| | `token_id`, `expires_at` | text not null; timestamptz not null | | the same |
| `sealed_key` (Keys) | `key_id` | text | no, key | the A6 phrase |
| | `purpose`, `private_key_sealed`, `created_at`, `retired_at` | text not null; bytea not null; timestamptz not null; timestamptz null | | ID-token signing keys, the member sign-in-token signing key and the operator-statement signing key, each sealed with the instance secret, with created and retired dates |
| | `retirement_seq` | bigint | yes | the A6 phrase |
| `statement_key_certificate` (Keys) | `key_id` | text | no, key | the A6 phrase |
| | `certificate` | bytea | no | the operator-statement key's certificate from the operator's statement root (public data; the root's private half is never stored) |
| `schema_applied` (Schema version) | `filename`, `checksum`, `applied_at` | text key; text not null; timestamptz not null | | migration file name; checksum; applied at (A7, Ruling 3) |

- `0002` does not create `schema_applied`: `0001` and the runner do (`schema.go:63-68`, `:84`). Its default `now()` on `applied_at` is the one default in the chain.
- **Nullability:** a column is NOT NULL when its row's text makes the field present whenever the row is written (an identifier, a time, a log's event type, a chain value), and nullable when the field is optional or filled by a later step (the front door's answers on `member`, the commit on `revision`). A writing story that tightens one changes the schedule with the migration (decision 10).
- A table whose writer writes many rows per key (`member_turn`) has no key: the Record schedules no turn identifier, and how a member deletes one turn (epics:1531) is Story 8.3's (Owed).
- **Under Ruling 1 option A,** `member_credential.member_id` maps to the Member row's "member identifier" and the three `revision_id` columns to the Revision row's "revision identifier", as links; the validator gains the `link` rule (decision 2), and edits B1 and B2 are not applied. **Under Ruling 2 option B,** every column tagged A1 to A6 is left out and owed to its story. **Under Ruling 3 option B,** `schema_applied` is not in the schedule, and the gate exempts it by name.

### The schedule (`server/storage/schema/sql/schedule.json`)

Beside the migrations, as AD-8 says (spine:126). The runner reads only `*.sql` (`schema.go:46-47`, `:235-252`), so the file is never applied. `storage/schema` embeds it with a second directive and exports it:

```go
//go:embed sql/schedule.json
var scheduleFile []byte

// ScheduleFile is the machine-readable copy of Appendix C beside the migrations.
func ScheduleFile() []byte
```

The file's shape, every key required:

```json
{
  "rows": [
    {
      "row": "Member",
      "class": "member_linked",
      "fields": ["member identifier", "login identifier (email; absent for a member known only through a host link)", "…"],
      "permitted_by": "D-11; CCR-19, CCR-25, CCR-27 readings (D-10); D-2"
    }
  ],
  "tables": [
    {
      "name": "member",
      "row": "Member",
      "columns": [
        {"name": "member_id", "type": "text", "not_null": true, "fields": ["member identifier"]}
      ]
    }
  ]
}
```

- **`rows`** holds Appendix C's rows in its order, as amended. Each row's Fields cell is split into phrases at every `"; "` that is outside parentheses: the Member row's "login identifier (email; absent for …)" and the Keys row's "(public data; the root's private half is never stored)" each stay one phrase. A phrase is copied verbatim, arrows (`→`) included. The tombstone row's cell ends its fields with a full stop, which is dropped, and its sentence about the volume file is not a field (prd:1331; alignment:121-123). `permitted_by` is the row's "Permitted by" cell, verbatim. Classes: `member_linked`, `pseudonymous_append_only`, `operator_and_instance`, as Appendix C's three headings (prd:1301, :1312, :1321); under Ruling 3 option A the Schema version row is last, `operator_and_instance`.
- **`tables`** in the order `0002` creates them, then `schema_applied`. A table's class is its home row's. Each column's `type` is `format_type`'s rendering with only `pg_catalog` on the search path: `text`, `bytea`, `boolean`, `bigint`, `date`, `timestamp with time zone`, `text[]`.
- A file table's `path`, `body` and `sha256` each name every phrase of their row except the revision key.

### `server/storage/schedule` (new)

Pure: standard library only, no SQL. It runs no statement, so assertion 13 does not apply.

```go
type Class string

const (
	MemberLinked        Class = "member_linked"
	Pseudonymous        Class = "pseudonymous_append_only"
	OperatorAndInstance Class = "operator_and_instance"
)

type Row struct {
	Row, PermittedBy string
	Class            Class
	Fields           []string
}

type Column struct {
	Name, Type string
	NotNull    bool
	Fields     []string
}

type Table struct {
	Name, Row string
	Columns   []Column
}

type Schedule struct {
	Rows   []Row
	Tables []Table
}

var ErrMalformed = errors.New("schedule: the file is not a schedule")

// Parse decodes the file strictly. It returns ErrMalformed for an unknown key, trailing
// data, a missing key, or a wrong type. It does not validate.
func Parse(b []byte) (Schedule, error)

// Breach is one rule a schedule breaks.
type Breach struct {
	Rule          string // a fixed word, below
	Table, Column string
	Detail        string
}

// Validate checks the schedule against every rule below and returns every breach.
func Validate(s Schedule) []Breach

// Never reports the never-scheduled item a name matches. An empty column means the table
// name is checked. The class decides the class-bound entries.
func Never(table string, class Class, column string) (item string, matched bool)

// IPType reports whether a type name is one of the address types.
func IPType(name string) bool

// ClassOf is a table's class, from its home row; "" for a table the schedule lacks.
func (s Schedule) ClassOf(table string) Class

// MemberLinkedTables is the names of the member-linked tables, in schedule order.
func (s Schedule) MemberLinkedTables() []string
```

- **`Parse`** uses `encoding/json` with `DisallowUnknownFields` and refuses trailing data (`dec.Token()` must return `io.EOF`). It checks that every required key is present (a missing `not_null` would otherwise read as false). Go's decoder accepts duplicate keys and matches keys case-insensitively (the probe database's Go trial), so `Validate` checks every value itself. Under `ErrMalformed`, the error names the key or the offset, never a value.
- **`Validate`'s rules**, each a fixed word:
  - `name`: every row name is non-empty; every table and column name matches `^[a-z][a-z0-9_]*$` and is at most 63 bytes; no two rows, tables, or columns of one table share a name;
  - `class`: every row's class is one of the three, and every table's `row` is a row of the schedule;
  - `fields`: every column names at least one field, each a phrase of its table's home row, none twice. This is AC 1's "exactly one row": a column can name phrases of its home row only;
  - `type`: every type is one of the seven above. `json`, `jsonb`, `xml` and `hstore` are refused by name (decision 5);
  - `pseudonym_key`: exactly one column names the Member row's phrase "pseudonym key", and its table's home row is Member (AD-9, spine:132: "The per-member pseudonym is a field of the member row and exists nowhere else as a mapping");
  - `consent_mapping`: exactly one table has Consent key as its home row (AD-9: "the consent pseudonym's only mapping is the consent key table");
  - `sealed`: a column whose name ends `_sealed` is `bytea` (the migrator's convention, `migrate.go:513-546`; 2-3:865). Every scheduled table is a plain table, so the rest of the convention holds by construction;
  - `never`: no table or column name matches the never-scheduled list, for the table's class;
  - `rows_used`: every row of the schedule is some table's home row, so no Appendix C row is left without a table.
  - Under Ruling 1 option A only, `link`: a column may instead name one phrase of another row of its table's class, and only a phrase ending `identifier`; each such column is reported nowhere else. Under option B there is no `link` rule.
- The rows `class` and `fields` already make AD-9's "Log rows carry no member identifier, login identifier, email, IP, free text or member words" (spine:132) hold for every field a log row could name: a log table can name only its own log row's phrases.
- **The never-scheduled list** is a fixed table in this package, each entry citing its Appendix C item (prd:1338-1344) or NFR-7. A name is lower-cased and split at every character outside `[a-z0-9]` into tokens; an entry matches a run of consecutive tokens.
  - **In any table:** `dial`; `interface state`; `referral`; `mental`; `risk`; `emotion`, `emotions`, `emotional`, `mood`, `sentiment`, `affect`, `feeling`, `feelings`; `score`, `scores`, `scoring`; `ip`, `ipaddr`, `ipaddress`, `clientip`, `inet`; `birth`, `birthdate`, `birthday`, `birthyear`, `dob`, `dateofbirth`; `tenant`, `tenants`, `tenancy`, `org`, `orgs`, `organisation`, `organization` (NFR-7; the forms Story 2.2's key test refuses, `server/config/config_test.go:448`).
  - **In a member-linked or pseudonymous table, also:** `summary`, `summaries` (a summary a member confirmed has no Appendix C field, and one not confirmed is never scheduled); `audio`, `recording`, `recordings` (member audio; operator voice assets are content, and sit in operator tables).
  - **In a pseudonymous table, also:** `email`, `code`, `codes`, `token`, `tokens`, `otp`.
  - There is no exemption. A column is named for what it holds: the Member row's "IP-region agreement" holds agree or disagree, never an address, and its column is `region_agreement`.
- `IPType` is true for `inet`, `cidr`, `macaddr` and `macaddr8`.

### `server/storage/schemagate` (new)

The gate. It may run SQL because it joins the exempt packages of assertion 13 (decision 11).

```go
type Kind string

const (
	AddedTable     Kind = "added_table"
	MissingTable   Kind = "missing_table"
	AddedColumn    Kind = "added_column"
	MissingColumn  Kind = "missing_column"
	ColumnType     Kind = "column_type"
	Nullability    Kind = "nullability"
	NeverScheduled Kind = "never_scheduled"
	AddressType    Kind = "address_type"
	Stray          Kind = "stray"     // any other object the gate refuses
	NotOwned       Kind = "not_owned" // an object in the schema not owned by the owner role
	ScheduleBreach Kind = "schedule"  // a Validate breach
)

type Difference struct {
	Kind          Kind
	Table, Column string
	Detail        string
}

type Column struct {
	Name, Type string
	NotNull    bool
	Generated  bool
	Address    bool // the column's type, walked, holds an address type
}

type Relation struct {
	Schema, Name string
	Kind         byte // pg_class.relkind
	Columns      []Column
}

// Catalogue is what the gate reads from one database.
type Catalogue struct {
	Relations []Relation
	Strays    []string // one line per stray object, naming its kind and name
	NotOwned  []string // one line per object in the schema owned by another role
}

// Read reads the whole database's catalogue, every non-system schema, inside the
// caller's transaction: its search path is pinned for that transaction only.
func Read(ctx context.Context, tx *sql.Tx, schema, owner string) (Catalogue, error)

// Compare is pure: the schedule's breaches, then every difference between the schedule's
// tables in `schema` and the catalogue, in a fixed order.
func Compare(s schedule.Schedule, c Catalogue, schema string) []Difference

type Options struct {
	SuperuserURL string // a postgres:// URL to a database on the cluster
	Schedule     []byte
	Log          io.Writer
}

type Result struct {
	Database, Prefix string // the scratch database and role prefix this run made
	Tables, Columns  int
	Differences      []Difference
}

var (
	ErrURL         = errors.New("schemagate: DATABASE_URL is not a postgres:// URL")
	ErrUnreachable = errors.New("schemagate: the database cannot be reached")
	ErrSetup       = errors.New("schemagate: the scratch database could not be made or migrated")
	ErrSelfTest    = errors.New("schemagate: a planted difference did not turn the gate red")
)

// Run makes a scratch database, migrates it, runs the self-test, reads and compares it,
// and removes the database and its roles on every path.
func Run(ctx context.Context, o Options) (Result, error)
```

**`Read`**, on the caller's transaction, which it first pins with `SELECT set_config('search_path', 'pg_catalog', true)` (fact 13), never through `information_schema` (fact 9). `set_config(…, true)` lasts to the transaction's end and does nothing outside one (round two's probe), which is why `Read` takes a `*sql.Tx` and no connection: every caller, the self-test, the clean read and every test, reads inside a transaction.
- **schemas:** every `pg_namespace` row except `pg_catalog`, `information_schema`, `pg_toast` and names matching `^pg_(toast_)?temp_`. A schema other than `schema` and `public` is a stray.
- **relations** of kind `r`, `p`, `v`, `m`, `f` in any of those schemas, with their columns (`pg_attribute`, `attnum > 0`, not `attisdropped`; type by `format_type(atttypid, atttypmod)`; `attnotnull`; `attgenerated <> ''`).
- **address types,** by the recursive walk of fact 8 per column, through domain base types, array elements, composite members, range subtypes and multirange ranges, with a cycle guard and a depth bound of 20.
- **strays,** each one line naming its kind and name, read in every schema the first bullet keeps:
  - a partition (`relispartition`), or a table with an inheritance parent or child;
  - a sequence (`S`) not tied to a column of its table by `pg_depend.deptype = 'i'` (identity);
  - a standalone composite type (a `pg_class` row of relkind `c`; never `pg_type.typtype = 'c'`, which also matches every table's own row type); a domain, enum, range or multirange type;
  - a function or procedure (`pg_proc`) in any schema other than `schema` (Story 2.5's append functions live in `schema`, and their ownership is checked below);
  - a comment (`pg_description`) on any object whose OID is 16384 or more (a user object);
  - a policy (`pg_policy`); a rule (`pg_rewrite`) other than the `_RETURN` rule of a view or a materialised view (each has one, round two's probe); an extended statistics object (`pg_statistic_ext`); an extension (`pg_extension`) other than `plpgsql`; any large object (`pg_largeobject_metadata`).
- **ownership:** the schema itself, every relation, every standalone type (`typrelid = 0`, and no other type's `typarray` is it, `NOT EXISTS (SELECT 1 FROM pg_type e WHERE e.typarray = t.oid)`; never `typcategory <> 'A'`, which a domain over an array also has (round three's probe); a table's own row type and its array go with the table) and every function in `schema`, owned by `owner`; any other owner is one `NotOwned` line per object (fact 11; dw:220).
- `Read` does not read function bodies, triggers, keys, CHECKs, defaults or indexes: `TestTheChainHoldsOnlyTablesAndKeys` holds the chain's (decision 10), and Story 2.5's isolation gate holds functions and triggers (decision 6).
- **Every expected set in this story is a set of kinds:** two lines of one kind for one plant (an ownership line for the table and one for its standalone type, say) read as that kind once.

**`Compare`**, pure, in this order:
1. `schedule.Validate`'s breaches, each as `ScheduleBreach`, with the rule in `Detail`.
2. For each scheduled table: missing from `schema` is `MissingTable`; else each scheduled column missing is `MissingColumn`, a different type `ColumnType`, a different `not_null` `Nullability`; each catalogue column not scheduled is `AddedColumn`.
3. Each relation in any schema that the schedule does not hold in `schema` is `AddedTable` (a view or materialised view too).
4. Every relation's name and every column's name in the catalogue is checked with `schedule.Never`, under the relation's scheduled class, or under the pseudonymous class for a relation the schedule lacks, which is the strictest; a match is `NeverScheduled`, naming the item. Every column whose walked type holds an address type is `AddressType`. A generated column is `Stray`.
5. Each stray line is `Stray`; each ownership line `NotOwned`.
- One object can produce several differences; all are reported. The expected set for each plant is listed with its test.

**`Run`**, in order; every step's error wraps its sentinel with `%w` and carries no URL, user, host or password:
1. `schedule.Parse(o.Schedule)`; an error is returned as it is (`ErrMalformed`), before any connection.
2. `o.SuperuserURL` must parse with `net/url` with scheme `postgres` or `postgresql`, or `ErrURL`: a `key=value` string cannot have its database replaced.
3. Connect with one pinned connection; a failure is `ErrUnreachable`, wrapping a fixed sentence and never pgx's error, whose text names the user and host (2-3's review).
4. A scratch database `schemagate_<unix nanos>_<0-999>` with `CREATE DATABASE … TEMPLATE template0`, outside a transaction; a role prefix `g<unix nanos>_<0-999>_` (`roles.ValidPrefix` holds); a secret of 32 random bytes as hex; a random lock key. `onScratch(database, prefix)` is then called (a package variable, a no-op outside tests). A `CREATE DATABASE` failure is `ErrSetup`.
5. `migrateRun` (a package variable holding `migrate.Run`) on the scratch database's URL (`o.SuperuserURL` with its path replaced), with `migrate.Schema`, the prefix, the secret, the lock key and a five-second lock wait. An error is `ErrSetup`, which wraps the one `migrate` sentinel `errors.Is` finds (`migrate.ErrUnreachable`, `ErrLockHeld`, …), and whose text names it by a word from `storage/schemagate`'s own table (`database_unreachable`, `not_superuser`, `lock_held`, …: the words `cmd/migrate` logs, at `cmd/migrate/main.go:104-133`, which a storage package may not import), never `migrate`'s error text, which can carry pgx's.
6. **The self-test.** On a connection to the scratch database, each plant in its own transaction: `SET LOCAL ROLE "<prefix>owner"`; `SET LOCAL search_path TO "instance"` (fact 12); the plant; `Read`; `compare` (a package variable holding `Compare`); `ROLLBACK`. Each plant must produce its kind on its table and column, or the run is `ErrSelfTest` naming the plant:
   - **an extra column:** `ALTER TABLE revision ADD COLUMN gate_plant text` → `AddedColumn` on `revision.gate_plant`;
   - **an extra table:** `CREATE TABLE gate_plant (a integer)` → `AddedTable` on `gate_plant`;
   - **a never-scheduled column:** `ALTER TABLE revision ADD COLUMN risk_level text` → `NeverScheduled` on `revision.risk_level`;
   - **a missing column:** `ALTER TABLE revision DROP COLUMN author` → `MissingColumn` on `revision.author`;
   - **the list alone,** without the database: the clean catalogue, with `risk_level text` added both to `revision` in the catalogue and to the schedule's `revision` table, mapped to the phrase "status (draft, publishing, passed, failed)" → `compare` reports `ScheduleBreach` (rule `never`) and `NeverScheduled`, and no `AddedColumn`.
   The plants name only `revision`, an operator table: assertion 13 refuses a member-linked table's name in this package's SQL (fact 16).
7. `Read` and `compare` the clean database, in a transaction. `Result` counts the scheduled tables and columns, and holds the differences, the database and the prefix.
8. On every path after step 4's `CREATE DATABASE`, a cleanup on `context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)` (assertion 14 refuses a background context here): `DROP DATABASE … WITH (FORCE)` on the first connection, then `DROP ROLE IF EXISTS` for each of the six names under the prefix (`roles.Name`; a failed `migrate.Run` may have made only some). A cleanup failure is written to `o.Log`, naming the database or role, and the run's own result is kept.

- It imports `storage/schedule`, `storage/migrate`, `storage/roles`, `storage/secret` (for `migrate.Options.Secrets`) and pgx's `stdlib`; not `storage/dbtest`.
- Every statement is a selector call on a `*sql.Conn` or a `*sql.Tx`, so assertion 13 sees it (dw:204).
- The three package variables (`onScratch`, `migrateRun`, `compare`) are swapped only by tests that do not call `t.Parallel`, and each restores its variable with `t.Cleanup`: under `-race` a swapped variable read by a parallel test is a data race.

### `server/cmd/schemagate` (new)

`main.go` only: assertion 14 allows `context.Background` there and nowhere else in the package.
- `main`: `signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)`; `DATABASE_URL` from `os.Getenv` (a gate, not a root of assertion 19); unset or empty → `schemagate: DATABASE_URL is not set`, exit 2.
- `schemagate.Run` with `schema.ScheduleFile()`, writing to stdout. Then:
  - an error: its text, which already starts `schemagate:` or `schedule:`, and exit 2;
  - differences: one line each, `<kind> <table>[.<column>] <detail>`, with the kind as its lower-case `Kind` value; then `schemagate: <n> differences`; exit 1;
  - none: `schemagate: <t> tables, <c> columns as scheduled; self-test passed`, exit 0.

### `server/storage/dbtest`

- **`Database(t testing.TB) string`** makes a database `t<unix nanos>_<0-999>` from `template0` on `DATABASE_URL`'s server, and returns `DATABASE_URL` with its path replaced. Its cleanup drops it `WITH (FORCE)`, reporting a failure with `t.Errorf`. It skips or fails as `Open` does. Its comment says: a test that also takes `RolePrefix` calls `RolePrefix` first, so that the database, holding the roles' objects, is dropped before the roles (cleanups run last first; `DROP OWNED BY` acts on the connected database only, `dbtest.go:224-233`). That is the reverse of the order `RolePrefix`'s comment gives for `OpenWithURL` (`dbtest.go:175-178`), which stays right for a private schema.
- **`BaseURL`** fails the test, naming the key, when `DATABASE_URL`'s query holds a key other than `sslmode` that it would drop (dw:225).

### `server/storage/schema`

- `schedule.json` embedded and `ScheduleFile` exported, as above.
- **`TestABlankDatabaseHoldsOnlyTheTrackingTable` becomes `TestTheChainHoldsOnlyTablesAndKeys`.** On the migrated private schema it keeps the old limbs for functions, triggers, types (other than the tables' own row types and their arrays), comments, rules, policies and extended statistics (each: none); constraints (only primary keys, unique keys, and `contype = 'n'` for Postgres 18); indexes (each is some primary or unique key's own index, `pg_constraint.conindid` with `contype` `p` or `u`: the old relations limb, `schema_test.go:232`, was what caught an extra index); column defaults (only `schema_applied.applied_at`); and rows (equal to the chain's names). Its tables and columns limbs go: the gate holds those. Its comment says it holds what the gate does not read, and that the first append function changes its functions and triggers limbs (no story is named in a comment).
- `version_test.go:11` names `0002_scheduled_tables.sql`.
- `pins_test.go` gains `0002`'s row.
- `LINEAGE.md:13`'s parenthesis names `TestTheChainHoldsOnlyTablesAndKeys` and the schema gate instead of the retired name.

### The seam check

- **Assertion 13, re-keyed** (dw:122; fact 17):
  - `load` reads `storage/schema/sql/schedule.json` under the root, when present, with `schedule.Parse`, into the source tree.
  - The member-scope tables are the schedule's member-linked tables (`MemberLinkedTables`), replacing `memberScopeTables`.
  - A table name read from SQL has any schema qualifier stripped before it is matched (fact 16).
  - The exempt packages gain `storage/schemagate`; each still may not name a member-scope table.
  - Any other `storage` function that runs SQL must take a `MemberID` unless every table its SQL literals name is a scheduled table, none is member-linked, and its literals name at least one table. SQL naming no table the check can read, or a table the schedule lacks, still needs a `MemberID`: the rule fails closed.
  - A tree with a `storage` package that runs SQL and no schedule, or a schedule `Parse` refuses, is a breach naming the file.
  - The `Handle()` limb is unchanged: nothing in the tree calls `Handle()`, and the limb holds a future one to `schema.Apply`'s argument.
  - Its name stays "every member-data statement takes a member identifier (AD-9)". `registeredAssertions` stays 19.
- **The test helper** `tree` writes a minimal schedule holding one member-linked table, `members` (home row "Member"), unless the files given hold `storage/schema/sql/schedule.json`; a key `storage/schema/sql/schedule.json` with the value `"-"` writes no schedule at all, for the no-schedule case.

### CI

- **`ci/required-checks.tsv`** gains, after `boundary`:
  `schema` · `the migrated schema equals the schedule, holds nothing on the never-scheduled list, and the gate's self-test fired` · `FR-85; FR-44; AD-8; AD-9`
- **`.github/workflows/ci.yml`** gains a job `schema` after `boundary`, named `schema gate`, `timeout-minutes: 10`, with the same `services: postgres` block as `test`, `env: DATABASE_URL` as `test`'s, the checkout and setup-go steps as `boundary`'s, a comment citing FR-85, and:
  ```yaml
      - run: |
          go build -o "$RUNNER_TEMP/schemagate" ./cmd/schemagate
          "$RUNNER_TEMP/schemagate"
  ```
  A built binary, because `go run` reports exit 2 as 1 (`ci.yml`'s boundary comment). `schema` joins the build gate's `needs:` after `boundary`.

## Settled by the record

Not put to the owner again.

- **The whole schedule is created in this story, in one chain** (epics:557; IRR:334; 1-3:673).
- **The machine-readable copy sits beside the migrations, and the gate compares the live catalogue with it** (AD-8, spine:126).
- **The gate runs on a database migrated in CI, not on the operator's live one.** AD-21: "the five gates and the Appendix B checks run in the operator's GitHub Actions against an ephemeral instance" (spine:220); FR-86's job "never runs against the operator's live instance" (prd:716).
- **Three classes, as Appendix C's headings** (AD-9, spine:132; prd:1301, :1312, :1321).
- **The tables live in the schema `instance`, owned by the owner role** (2-3:864; dw:190).
- **The gate's subject is `instance`** (dw:192). It also reads every other non-system schema, to refuse what is there (decision 6).
- **A sealed column is named `<name>_sealed`, `bytea`, in a plain table** (2-3:865; dw:191). This story's spine changeset records it (Ruling 5).
- **Every migration file's bytes are pinned, and every migration runs under the expand-only test** (dw:214).
- **The runner is not a migration framework, and nothing here adds one** (AD-8; `ci/forbidden-dependencies.tsv:562-594`).
- **The table half of "no table carries a tenant or operator scope" is the schema gate's** (dw:156; 2-2 decision 17). "Operator", "account" and "workspace" are not refused (2-2:788); the forms Story 2.2's key test refuses are.
- **No value is stored for the member's language, launcher nonces, codes, challenges, session tickets or rate counters** (alignment:17-20; spine:238). Nothing here schedules them.

## Earlier instructions this story does not follow

- **`TestABlankDatabaseHoldsOnlyTheTrackingTable`'s tables and columns limbs** (`schema_test.go:230-235`). The gate holds them; the test is rewritten (fact 15).
- **`classifierprompt.go`'s comment** that the Record's schedule fixes the transcript's labels (`:64-66`). The Record holds no speaker label (fact 20). This story does not edit `core`; Owed, Story 5.5.
- **FR-84's "the pseudonym and consent key tables"** (prd:704). The pseudonym is a field of the member row (AD-9; reviews/reconcile-prd.md:120-122); the schedule follows AD-9. No edit to the PRD is made for it here.
- **The adversarial review's closed event-type enumeration "mirrored in the Appendix C copy"** (reviews/review-adversarial.md:39). The spine did not adopt it; the schedule holds columns, not values (decision 10).
- **dw:221's choice between taking over and refusing hand-made objects in `instance`, owed to this story.** The gate refuses any object in its scratch database not owned by the owner role, which covers the chain (dw:220). A hand-made object in a production database is outside the chain, and the choice is a change to the migrator, which this story does not touch; a named refusal would also change Story 2.3's tests, which plant tables as the superuser before the owner role exists (`migrate_test.go:490-537`). Carried to Story 2.5, the next story that changes the migrator (decision 12).

## Tasks / Subtasks

### Preconditions

Stop and report if any of these fails.

- **P1.** `origin/main` is 3c72105, or every file this story names is unchanged since it (`git diff 3c72105 origin/main -- server ci .github README.md docs/decisions _bmad-output/planning-artifacts`). If not, re-read what changed and report it before starting.
- **P2.** The owner's read is recorded in this file, with Rulings 1 to 5 taken.
- **P3.** `git config --get scaffold.archive`, run in a worktree of the main clone, prints the archive clone's path (`$ARCH`).
- **P4.** From `server/`, at the branch's base: `gofmt -l .` prints nothing; `go vet ./...` exits 0; the password run exits 0 with no skip; the seam check prints "all 19 seam assertions pass".
- **P5.** `initdb`, `pg_ctl` and `psql` at Postgres 17 are on the path.
- **P6.** Both changesets are marked APPROVED by the owner's read, for the options taken.
- **P7.** Round three's trial tree (a detached worktree at ab6865b, which matched this text with round three's fixes) may be kept by the session that created this file; a machine restart wipes it, and the commit stays in the repository. It is prior art only: diff it against this text before using any of it.

### Working rules

- **Where to work.** A new worktree, `$WT`, on a branch `story/2-4-the-scheduled-schema` cut from `origin/main`. Record the commit as `$BASE`. Scratch files go under `$SCRATCH`, outside the tree.
- **Paths.** Write `$WT`, `$ARCH` and `$SCRATCH`, never literal paths. The paths on this machine carry the owner's name (1-7 Trap 1).
- **Commits.** One commit per group, staged by name, never with `git add -A`. Check `git branch --show-current` in the same command as each commit. Every commit passes `gofmt -l .`, `go build ./...`, `go vet ./...`, the password run and the seam check as it stands at that commit.
- **Binaries.** Build only with `-o` into `$SCRATCH` (1-8:709). `go build ./cmd/schemagate` without `-o` leaves a binary in the tree.
- **Two databases,** exactly as Story 2.3's working rules (2-3:473-483): the trust run on a scratch database on the local server (`createdb s24_test`), and the password run on a throwaway `scram-sha-256` cluster under `$SCRATCH`, port 55432, socket `/tmp`, `LC_ALL` set, with `INSTANCE_REQUIRE_DB=1 INSTANCE_REQUIRE_PASSWORD_AUTH=1`. No test may skip on the password run. For a parallel mutation table raise `max_connections` (100 → 600).
- **The gate locally.** `go build -o "$SCRATCH/schemagate" ./cmd/schemagate`, then `DATABASE_URL=<the password run's URL> "$SCRATCH/schemagate"; echo "exit $?"`.
- **At the end,** no role whose name starts `t` or `g` followed by digits and `_`, and no database whose name starts `schemagate_` or `t` followed by digits, is left on either server (`SELECT rolname FROM pg_roles WHERE rolname ~ '^[tg][0-9]+_[0-9]+_'`; `SELECT datname FROM pg_database WHERE datname ~ '^(schemagate_|t[0-9]+_)'`).
- **Scans.** End every scan with `; echo "exit $?"`. Use `git grep -P` or `-F`, never `-E` with `\b`. Exclude with `':(exclude)…'`, never `:!`.
- **Identifiers.** Files this story creates carry no legal tag and no citation of the archived business's documents, rulings or story numbers (dw:83); in files it changes, the lines it writes follow the same rule. Cite an FR, AD, D, NFR or CCR identifier only after reading it. Name no story in a comment.
- **Words denyscan reads.** `schedule.json` and every `.go` file are pattern-scanned, comments included (fact 19). Never write `voiceprint`, `speaker_embedding`, `storekit`, `health_connect` or `phq9` in either; run denyscan after each group.
- **Test values.** No test value is key-shaped, and no tracked text holds a database URL with a password and a non-local host (denyscan's rules; 1-7:631).
- **Locks.** Every test that runs the migrator passes a random lock key (2-2 Trap 1).
- **Governing documents.** The two changesets are applied only as the owner approved them, by Group A; nothing else in the spine, the PRD or the epics is edited. Applying an approved changeset to the spine is refused in auto mode: finish the rest, then ask once (the records of 2.1 and 2.2).

### Group A — the changesets applied (Rulings 1 to 3, 5)

- [x] **A1.** Apply `CHANGESET-appendix-c-2026-10-02.md`'s approved edits to the archived PRD's Appendix C in `$ARCH`, in one archive commit naming the changeset; run its checks; record the commit. Mark the changeset APPLIED with the commit.
- [x] **A2.** Apply `CHANGESET-schedule-conventions-2026-10-02.md`'s approved edits to the spine in this tree; its `updated` date and companions list follow. Run its checks. Mark it APPLIED.
- [x] **A3.** Commit.

### Group B — `storage/schedule` (AC 1, 2, 4; decisions 2 to 5)

- [x] **B1.** `server/storage/schedule/schedule.go`, as specified.
- [x] **B2.** `schedule_test.go`, with schedules built in the test (no file):
  - `TestParseIsStrict`: an unknown key, trailing data, a column without `not_null`, a string where a list belongs → `ErrMalformed`; the error holds no value from the input;
  - `TestEachRuleFires`: a valid base schedule of four rows and four tables passes: Member (with "pseudonym key") and Consent key, both member-linked, one log row and one operator row, each the home row of one table. Then one plant per rule, each giving its rule's breach and no other: `name` (an upper-case column; a 64-byte name; a duplicate column), `class` (a row with an unknown class; a table whose `row` is no row of the schedule), `fields` (a phrase of another row of the schedule; no field; one twice), `type` (`jsonb`; `uuid`), `pseudonym_key` (none; two), `consent_mapping` (two tables whose home row is Consent key), `sealed` (`x_sealed text`), `never` (a column `risk_level`), `rows_used` (a row no table names);
  - `TestTheNeverListMatchesTokens`: each any-table entry fires on a column made of it (`dial_position`, `interface_state`, `referral_flag`, `mental_state`, `risk_level`, `emotion`, `mood_label`, `score`, `ip_address`, `client_ip`, `clientip`, `ipaddr`, `date_of_birth`, `dateofbirth`, `dob`, `birth_year`, `tenant_id`, `org_id`) and on a table made of it (`risk_log`, the empty column); `member_summary`, `member_audio` and `call_recording` fire in a member-linked and in a pseudonymous table and not in an operator table; `email`, `code_hash`, `token_id` and `otp` fire in a pseudonymous table and in no other; none of these fires anywhere: `course_position`, `statement_id`, `backup_eligible`, `region_agreement`, `scope`, `recorded_at`, `membership`, `recipient`, `zip`, `description`, `age_band`, `filter_rule_id`, `classifier_route`, `served_country`, `organ_donor`. Each match reports its Appendix C item;
  - `TestTheAddressTypes`: `inet`, `cidr`, `macaddr`, `macaddr8` are; `text` and `bytea` are not.
- [x] **B3.** The commit checks. Commit.

### Group C — the chain and the schedule (AC 1, 2; decision 10)

- [x] **C1.** `0002_scheduled_tables.sql` and `schedule.json`, as specified. The SQL file's header comment says it creates every table of the schedule, and that a column added later is added to the schedule in the same change. Every phrase in `rows` is copied from Appendix C as amended at A1, verbatim; a short script may do the split, and is recorded in the Dev Agent Record, not committed.
- [x] **C2.** `storage/schema`: the second embed, `ScheduleFile`, `TestTheChainHoldsOnlyTablesAndKeys`, `version_test.go`, `pins_test.go` (the digest of `0002`'s bytes), `LINEAGE.md`'s parenthesis.
- [x] **C3.** `storage/schedule`'s `TestTheRealScheduleIsValid`: `schema.ScheduleFile()` parses and has no breach; it holds 19 rows (18 under Ruling 3 option B), with each row's phrase count written out in the test (Member 8; Keys 5 under edit A6; the rest as the split gives them, recorded once by C1's script); the 24 tables of the design (23 under option B) in order; `MemberLinkedTables` is the six member-linked tables in order; and every table's column names equal a list written out in the test, the design's columns. It is the test that fails first when the file loses a table, a column, a row or a phrase.
- [x] **C4.** The password run. `TestTheChainOnlyExpands` now compares across two files; the migrator's tests (`migrate_test.go:211-221`: every relation and type owned by the owner) cover the new tables; `TestTheLineageNamesEveryOldMigration` passes on the new name.
- [x] **C5.** The commit checks. Commit.

### Group D — assertion 13 re-keyed (decision 11)

- [x] **D1.** The seam check's `load`, the member-linked set, the qualifier stripping, the fail-closed rule, the missing-schedule breach, `storage/schemagate` in the exemption list, and the test helper's minimal schedule, as specified.
- [x] **D2.** `seamcheck` tests, each with a schedule holding `member_turn` member-linked and `event_log` pseudonymous:
  - a function in `storage/store` running `SELECT count(*) FROM event_log` with no `MemberID` → clean;
  - the same naming `member_turn` → red; with a `MemberID` parameter → clean; naming `instance.member_turn` → red;
  - a statement naming a table the schedule lacks → red; one whose query is a variable (`ExecContext(ctx, q)`) → red;
  - `storage/schemagate` naming `member_turn` → red; naming `instance.member_turn` → red (the qualifier case row 39 rests on: in an exempt package an unstripped name matches nothing, so only stripping keeps it red); naming `revision`, or holding a catalogue query → clean;
  - no schedule file (the `"-"` key), with a storage package whose SQL-running function takes a `MemberID` (so the fail-closed rule cannot keep the case red) → red, the breach's detail naming `storage/schema/sql/schedule.json`; a malformed one → red, naming the file;
  - the existing exempt-package tests for `storage/lifetime` and `storage/migrate`, and `TestSeamOneCatches…`, keep passing on the helper's minimal schedule;
  - the real tree passes: "all 19 seam assertions pass".
- [x] **D3.** The commit checks. Commit.

### Group E — `dbtest` and `storage/schemagate` (AC 3, 4, 5; decisions 6, 7)

- [x] **E1.** `dbtest.Database` and `BaseURL`'s refusal, with `TestADatabaseIsMadeAndDropped` (the database exists in the subtest; after its cleanup it does not) and `TestBaseURLRefusesAKeyItWouldDrop` (through an internal helper that takes the URL: `?host=/tmp` fails naming `host`; `?sslmode=disable` passes).
- [x] **E2.** `server/storage/schemagate/schemagate.go`, as specified.
- [x] **E3.** `compare_test.go`, pure, with catalogues built in the test against a copy of B2's valid four-row base schedule, written again in this package (another package's test helper cannot be imported; so no `Validate` breach joins a set unless the case plants one). `TestEachKind`, one case per kind, each with its exact set of kinds:
  - a table the catalogue lacks → {`MissingTable`};
  - a column the catalogue lacks → {`MissingColumn`};
  - an extra column `extra` → {`AddedColumn`};
  - an extra relation `extra_table` (kind `r`), and one of kind `v` → {`AddedTable`} each;
  - a type changed → {`ColumnType`}; nullability changed → {`Nullability`};
  - an extra column `risk_level` → {`AddedColumn`, `NeverScheduled`};
  - `risk_level` in both schedule and catalogue → {`ScheduleBreach`, `NeverScheduled`};
  - an extra column `token_id` in an unscheduled relation → {`AddedTable`, `NeverScheduled`}, the class rule for an unscheduled relation;
  - a scheduled column whose catalogue entry has `Address` set → {`AddressType`};
  - a scheduled column whose catalogue entry has `Generated` set → {`Stray`};
  - a stray line → {`Stray`}; an ownership line → {`NotOwned`};
  - the clean pair → {}.
  - `TestTheOrderIsFixed`: one catalogue with a missing table, a missing column, an added column and an added table gives them in that step order, twice.
- [x] **E4.** `read_test.go`, with the database. Each test calls `dbtest.RolePrefix(t)`, then `dbtest.Database(t)` (that order: E1's note), opens the scratch database as the superuser, and runs `migrate.Run` with `migrate.Schema`, once per test. Each case then runs in its own transaction, rolled back at its end (DDL, a new schema and a large object all roll back): `SET LOCAL ROLE "<prefix>owner"` and `SET LOCAL search_path TO instance` unless the case says the superuser; the plant; `Read` on that transaction; `Compare`. So no case sees another's plant:
  - `TestTheMigratedChainMatchesTheSchedule`: `Read` and `Compare` give {};
  - `TestReadSeesEachPlant`, one subtest per plant, each giving exactly its set:
    - an added column `extra text` on `revision` → {`AddedColumn`};
    - an added table → {`AddedTable`};
    - a dropped column (`revision.author`) → {`MissingColumn`};
    - `revision.checks` retyped to `varchar(10)` → {`ColumnType`};
    - `revision.checks` made NOT NULL → {`Nullability`};
    - an added column `risk_level text` on `revision` → {`AddedColumn`, `NeverScheduled`};
    - a view → {`AddedTable`}; a materialised view → {`AddedTable`};
    - a sequence → {`Stray`};
    - a table with an identity column → {`AddedTable`} (its sequence is no stray);
    - a domain over `text` → {`Stray`}; an enum → {`Stray`}; a composite type → {`Stray`};
    - a comment on `revision` → {`Stray`};
    - a large object (`SELECT lo_from_bytea(0, '\x00')`) → {`Stray`};
    - a table in `public`, made by the superuser → {`AddedTable`};
    - a table in a new schema, made by the superuser → {`AddedTable`, `Stray`};
    - a table in `instance`, made by the superuser → {`AddedTable`, `NotOwned`};
    - a function in `instance`, made by the superuser → {`NotOwned`};
    - a stored generated column on `revision` → {`AddedColumn`, `Stray`};
    - a column `x inet` on `revision` → {`AddedColumn`, `AddressType`};
    - a column of a domain over `inet`, of an array of that domain, and of a composite holding `inet` → {`AddedColumn`, `AddressType`, `Stray`} each (the type's own stray once per type);
    - a policy → {`Stray`}; a rule → {`Stray`}; an extended statistics object → {`Stray`};
  - `TestReadPinsTheSearchPath`: in one transaction, a domain named `text` over `varchar` made in `instance`, a column of it added to `revision`, then `SET LOCAL search_path TO instance, pg_catalog` (`pg_catalog` named after `instance`: when it is left out it is searched first, and the bare `text` would still be the built-in, round two's probe); `Read` still reports that column's type as `instance.text`.
- [x] **E5.** `run_test.go`, with the database:
  - `TestTheGatePassesOnTheChain`: `Run` with `dbtest`'s superuser URL and the real schedule: no difference; the schedule's table and column counts; and, through `onScratch` (the database's and the prefix's names, at step 4) and a `migrateRun` wrapper that calls `migrate.Run` and then checks (the six roles exist only after it), the database and the roles existed during the run (the control) and none remains after;
  - `TestTheSelfTestCatchesAGateThatSeesNothing`: internal; `compare` replaced by a function returning nothing: `ErrSelfTest`, naming a plant (any: a mutation that silences one plant's check moves the name to the next); and nothing remains after;
  - `TestAScheduleBreachIsADifference`: `Run` with a schedule naming `revision.risk_level` mapped to "status (draft, publishing, passed, failed)" (and no migration for it): {`ScheduleBreach`, `MissingColumn`} on that column;
  - `TestAMalformedScheduleStopsTheRun`: `ErrMalformed`, and `onScratch` was never called;
  - `TestAKeyValueURLIsRefused`: `host=localhost dbname=x` → `ErrURL`, and `onScratch` was never called;
  - `TestTheCleanupRunsOnFailure`: internal; `migrateRun` replaced by one returning `migrate.ErrLockHeld`: `ErrSetup` naming `lock_held`; through `onScratch`, the database existed during the run; after it, no database and no role under the prefix.
- [x] **E6.** The commit checks, both runs. Commit.

### Group F — `cmd/schemagate` (AC 3, 5)

- [x] **F1.** `server/cmd/schemagate/main.go`, as specified.
- [x] **F2.** `main_test.go`, as `cmd/migrate`'s (`TestMain` runs `main()` under a flag variable; each case runs the test binary under `exec.CommandContext` with a bound and an environment holding only what the case sets):
  - `TestMainRefusesAMissingURL`: exit 2, the line;
  - `TestMainPassesOnTheChain` (with the database): exit 0, the passing line;
  - `TestMainNamesNoCredential`: `DATABASE_URL` is a closed loopback port, with the user `PLANTEDUSER0001` and the password `PLANTEDPASS0001`: exit 2, `schemagate: the database cannot be reached` on stdout, and neither plant on stdout or stderr. The control: a run of the same with `ErrUnreachable` wrapping pgx's error prints `user=PLANTEDUSER0001` (row 34 proves it).
- [x] **F3.** The gate run locally on the password cluster: exit 0, and the line recorded.
- [x] **F4.** The commit checks. Commit.

### Group G — CI (AC 6; decision 8)

- [x] **G1.** `ci/required-checks.tsv`, `ci.yml`, `workflow_test.go` (`checkingLines["schema"]` holding the run step's two lines; `timeouts["schema"] = "10"`), `requiredchecks_test.go` (`theEight` → `theNine` with `schema` last; "9 of 9" and "8 of 9"; the row order). `go test -count=1 ./cmd/requiredchecks/` passes. actionlint, if installed, is clean.
- [x] **G2.** README: under "Test", the gate's two commands and one sentence: it makes and drops a scratch database and its roles on the server `DATABASE_URL` names, which must let it create both. Under "CI", one sentence naming the schema gate beside the boundary gate.
- [x] **G3.** Commit G1 and G2 together, with nothing else (fact 18).

### Group H — the record and owed items

- [x] **H1.** `deferred-work.md`: close dw:41, dw:122 (the assertion 13 half; the assertion 11 half stays with the first store), dw:156, dw:190-193, dw:220 and dw:225 with "**Closed by Story 2.4**" and what closed each (dw:220 is taken early from Story 2.5: its "or an ownership check over every relation after the chain" is the gate's ownership limb); mark dw:221 "carried to Story 2.5"; add every item of "Owed to later stories" under a new heading, each standing alone, without this file's fact or decision numbers.
- [x] **H2.** Commit.

### Group I — scans and proofs

- [x] **I1.** From `$WT/server`: `gofmt -l .`; `go build ./...`; `go vet ./...`; the trust run and the password run (record each skip count: the password tests skip on the trust run and nothing skips on the password run); the seam check; the gate on the password cluster; `go run ./cmd/denyscan ..`; `go run ./cmd/denyscan -history HEAD -exclude "$BASE" ..`; the boundary gate built into `$SCRATCH` and run on `..` with the work staged; the role and database checks of the working rules.
- [x] **I2. The test census.** `go test -list '.*' ./...` at `$BASE` and at the tip. One test leaves by name, `TestABlankDatabaseHoldsOnlyTheTrackingTable`, renamed `TestTheChainHoldsOnlyTablesAndKeys`; name it and no other.
- [x] **I3. The mutation table,** every row, (a) and (b), on the password run.
- [x] **I4. The identifier scan** over every file this story creates, and the lines it writes elsewhere, as Story 2.3's I4 (2-3:657), proven first on a planted line. Then the archive's forms scan over the same paths.
- [x] **I5. The environment scan.** `git grep -n -P '\bos\.(Getenv|LookupEnv|Environ|ExpandEnv)\b' -- server ':(exclude)*_test.go'; echo "exit $?"` lists only `config`, `storage/dbtest`, the CI verdict command, the two gates and `cmd/schemagate`.
- [x] **I6. The PR's CI.** The `schema` job passes and the build gate lists `schema` as PASS with "9 of 9".

### Group J — the record

- [x] **J1.** `sprint-status.yaml` and this file's status to `review`, the Dev Agent Record, the File List. Commit. Open the pull request.

### Review Findings

Code review, 3 October 2026, of 8181422 against 9923096 (`main` after #131), the diff of #132; three layers: blind, edge-case, acceptance. 0 decision-needed, 23 patch, 3 defer, 15 dismissed. The acceptance layer found no breach of an acceptance criterion, a design item, a task or a working rule. Severities are the review's own, by consequence for the operator the gate protects.
The owner chose to apply every patch; all 23 are applied in 11978f6, and I6 and J1 are ticked above: #132's two runs at 8181422 passed every check, the `schema` job in 1m3s and 1m4s, and the build gate read "9 of 9 required checks passed".

**The review's evidence**, at 11978f6, from `$WT/server`: `gofmt -l .` empty; `go build ./...` and `go vet ./...` exit 0; the password run **670 passes, 0 skips** (650 before the review); the trust run 668 passes and the two password tests skipping by design; "all 19 seam assertions pass"; the gate on the password cluster `schemagate: 24 tables, 124 columns as scheduled; self-test passed`, exit 0; denyscan clean on the tip; the boundary gate 1224 files, 0 hits, self-test passed; the archive's forms scan clean over the 17 changed files, after firing on its plant; no scratch database or role left on either server. Two of the review's own guards caught defects in the patches before they were committed: the whitespace-row rule cascaded into `class` and `rows_used` until the row was registered, and `LOCK TABLE x` made `tableRef` capture `table` as the name until the keyword took an optional `TABLE`.

**Mutation rows at 11978f6**, all 48 re-run and 26 added (49 to 74), each (a) and (b) on the password run as before. Every row RED in (a) and GREEN in (b). Where a row's record changed:

| # | (a) | (b) | Note |
|---|---|---|---|
| 1 | RED 3 | GREEN | the decoder and the new key pre-pass both refuse an unknown key, and a case-variant key is unknown to the pre-pass: (a) now mutates both, (b) neuters both cases |
| 3 | RED 3 | GREEN | `TestAnUnknownRowIsHeldToTheStrictestClass` reddens too (`[class never]` → `[never]`); (b) neuters it |
| 11 | RED 1 | GREEN | (b) re-keyed to the row table's new class column |
| 15 | RED 2 | GREEN | the unknown-row test reddens too; (b) neuters it |
| 17 | RED 2 | GREEN | as before: the red is `readAfter`'s Read assertion, since `Read` fails closed on a dropped column |
| 18 | RED 4 | GREEN | the new "view where a table is scheduled" case reddens too (the view goes unread, so the table is missing); (b) neuters it |
| 21 | RED 15 | GREEN | the new "identity column on a scheduled table" case reddens too |
| 22 | RED 16 | GREEN | the new "unlogged table" case reddens too |
| 24 | RED 9 | GREEN | the new "token_id in a scheduled table whose row is unknown" case reddens too |
| 26 | RED 5 | GREEN | the view case ({`Nullability`, `Stray`}) reddens too |
| 31 | RED 1 | GREEN | re-keyed: an identity column is now itself a `Stray`, so the sequence limb is proven by the new `TestAnIdentitySequenceIsNoStray` (a `sequence` line among the strays) |
| 33 | RED 2 | GREEN | as before; the leftovers (four databases, twelve roles over (a) and (b)) dropped by hand |
| 37 | RED 4 | GREEN | the six new exempt-package cases (quoted, quoted qualified, `TRUNCATE`, `TRUNCATE TABLE`, `COPY`, `LOCK TABLE`) redden too |
| 38 | RED 2 | GREEN | re-keyed to the per-call rule (`named == 0` ignored); the two "beside a query held in a variable / built from pieces" cases redden too |
| 39 | RED 1 | GREEN | the quoted qualified case reddens too |
| 49 | RED 3 | GREEN | `Compare` skips the relkind check → `TestEachKind` (view, materialised view), `TestReadSeesEachPlant` (view where a table is scheduled) |
| 50 | RED 2 | GREEN | `Read` drops `attidentity` → both identity read cases |
| 51 | RED 3 | GREEN | `Compare` skips `Identity` → `TestEachKind` (identity), both identity read cases |
| 52 | RED 1 | GREEN | the unlogged limb dropped → the unlogged read case |
| 53 | RED 1 | GREEN | the collations limb dropped → the collation read case |
| 54 | RED 1 | GREEN | the publications limb dropped → the publication read case |
| 55 | RED 1 | GREEN | `Run` accepts a query naming the database → `TestAURLNamingItsDatabaseIsRefused` |
| 56 | RED 1 | GREEN | the scheme read case-insensitively → the same test (`POSTGRES://`) |
| 57 | RED 1 | GREEN | the depth bound a silent false again → `TestADeepTypeNestIsAnError` |
| 58 | RED 1 | GREEN | `Run` ignores a cancelled context → the same test's cancelled case |
| 59 | RED 3 | GREEN | the key pre-pass skipped → `TestParseIsStrict` (repeated key, repeated key in a column, case-variant key) |
| 60 | RED 1 | GREEN | `checkName` reads the table's name for an empty column → `TestEachRuleFires` (empty column name) |
| 61 to 64 | RED 1 each | GREEN | the whitespace-row, `permitted_by`, empty-phrase and no-column rules each skipped → their `TestEachRuleFires` cases |
| 65 | RED 1 | GREEN | `Validate` holds an unknown row to class `""` → `TestAnUnknownRowIsHeldToTheStrictestClass` |
| 66 | RED 1 | GREEN | `Compare` holds an unknown row to `ClassOf`'s `""` → `TestEachKind` (token_id in a scheduled table whose row is unknown) |
| 67 | RED 1 | GREEN | the seam check skips the schedule's name and class rules → `TestSeamOneRefusesATreeWithoutASchedule` (a class typo) |
| 68 | RED 1 | GREEN | a call with no literal passes when another call named a table → the two "beside" cases |
| 69 | RED 1 | GREEN | quotes kept → the two quoted cases |
| 70 | RED 1 | GREEN | `TRUNCATE`, `COPY`, `MERGE INTO`, `LOCK TABLE` dropped from the keywords → the four statement cases |
| 71 | RED 1 | GREEN | the Record row reclassed pseudonymous in `schedule.json` → `TestTheRealScheduleIsValid` (the class pin and the member-linked list both redden; (b) neuters both) |
| 72 | RED 1 | GREEN | `scratchURL` accepts a database key → `TestAScratchURLRefusesADatabaseKey` |
| 73 | RED 1 | GREEN | `stripURL` reads `u.Query()` again → `TestBaseURLRefusesAKeyItWouldDrop` (the `;` case) |
| 74 | RED 1 | GREEN | 0002 gains an `INSERT` → `TestTheChainHoldsOnlyTablesAndKeys` (tables holding rows) |

Three patches have no mutation row, because no test distinguishes them: cleanup on the pool rather than the one connection (a lost connection cannot be staged in a test); the byte-ordered catalogue (one server has one collation); and the command's line for a table-less difference. Each is read in review.


- [x] [Review][Patch] **high** A `DATABASE_URL` whose query names a database (`?dbname=` or `?database=`) makes the gate migrate and plant on that database, not its scratch one — pgx applies the path, then every query key over it (`pgconn/config.go:668-674`), so `scratch.Path = "/" + res.Database` is overridden; cleanup then drops the empty scratch and the real database has been migrated into `instance`. `Run` refuses such a URL with `ErrURL` before any connection, and `dbtest.Database` fails the test naming the key. [server/storage/schemagate/schemagate.go:566; server/storage/dbtest/dbtest.go:313]
- [x] [Review][Patch] **high** A view, materialised view, foreign table or partitioned table with a scheduled table's name and columns satisfies the schedule — `Compare` matches `inSchema` by name and never reads `Relation.Kind`, so `DROP TABLE revision; CREATE VIEW revision AS …` exits 0; a materialised view holds data of its own. A scheduled name whose relkind is not `r` is a `Stray` naming the kind; planted in `TestEachKind` and `TestReadSeesEachPlant`. [server/storage/schemagate/schemagate.go:349]
- [x] [Review][Patch] **high** An identity column on a scheduled table is invisible — `Read` does not read `attidentity`, and the sequences limb excludes exactly an identity's sequence, so `ALTER TABLE event_log ALTER COLUMN chain_seq ADD GENERATED ALWAYS AS IDENTITY` is green against 0002's "no sequence" and the chain trigger's design. `Column` gains `Identity`, which `Compare` reports as `Stray`; the read case "an identity column" then gives {`AddedTable`, `Stray`} (a change to E4's listed set, recorded here). [server/storage/schemagate/schemagate.go:136; :171]
- [x] [Review][Patch] **high** Quoted identifiers and statements outside `sqlKeyword` evade the exempt packages' stronger assertion — `tableRef` wants `[a-z_]` right after the keyword, so `FROM "member_turn"` names no table and `FROM instance."member_turn"` names `instance`; `TRUNCATE`, `COPY`, `MERGE INTO`, `LOCK TABLE` and bare `TABLE` match no keyword, so the literal is not an SQL literal at all. The non-exempt path fails closed on the same inputs; the five exempt packages do not. Double quotes are stripped before matching, and the keyword lists gain `truncate`, `copy`, `merge into` and `lock table`; each planted in the seam tests. [server/cmd/seamcheck/main.go:490; :519; :537]
- [x] [Review][Patch] **medium** `namesOnlyUnlinkedTables` counts named tables across every literal in the function, so one literal naming `event_log` beside a query held in a variable (or built with `+`) passes with no `MemberID` — the "no table this check can read" case the rule says fails closed. The rule is applied per executor call: each call's query must be a string literal naming at least one scheduled, unlinked table; planted. [server/cmd/seamcheck/main.go:346]
- [x] [Review][Patch] **medium** The seam check parses the schedule and never validates it — a class typo (`member-linked`) parses, `MemberLinkedTables` omits the table, and `FROM member_turn` becomes identifier-free in the seams job while only the schema job goes red. A `class` or `name` breach of the schedule is read as no schedule; planted. [server/cmd/seamcheck/main.go:157]
- [x] [Review][Patch] **medium** A row's class is free text with no pin — giving the Record row `pseudonymous_append_only` in `schedule.json` passes `Validate`, passes the gate (no migration changes) and unlocks identifier-free reads of `member_turn` in the same change. `TestTheRealScheduleIsValid` pins each row's class with its phrase count. [server/storage/schedule/real_test.go:23]
- [x] [Review][Patch] **medium** An unlogged table passes — `relpersistence` is not read, so `CREATE UNLOGGED TABLE member_turn (…)` with the scheduled columns is green and loses its rows on a crash. `u` is a `Stray`; planted. [server/storage/schemagate/schemagate.go:110]
- [x] [Review][Patch] **medium** The stray limbs are not exhaustive — nothing reads collations, casts, operators and operator classes, text-search objects, conversions, event triggers, publications, subscriptions, foreign servers and wrappers, or a user base or shell type (`typtype = 'b'`, `typrelid = 0`); `CREATE COLLATION instance.c FROM "C"` or `CREATE PUBLICATION p FOR ALL TABLES` in a migration is green. Each gains a limb over user objects (`oid >= 16384`); a collation and a publication are planted. [server/storage/schemagate/schemagate.go:186]
- [x] [Review][Patch] **medium** Rows a migration inserts are invisible — no limb counts rows, and the rewritten chain-shape test's `rows` limb reads `schema_applied` only, so `INSERT INTO operator_user VALUES (…)` in a migration passes both. `TestTheChainHoldsOnlyTablesAndKeys` gains a limb: every other table of the chain is empty. [server/storage/schema/schema_test.go:249]
- [x] [Review][Patch] **medium** `Parse` accepts duplicate and case-variant keys — `encoding/json` neither reports a repeated key nor treats `"NOT_NULL"` as unknown, so `"tables":[<what a reviewer reads>],"tables":[<what applies>]` and `"not_null":true,"not_null":false` parse clean, last wins. A token pre-pass refuses a repeated key in one object and a key that is not exactly a known lower-case name; planted. [server/storage/schedule/schedule.go:95]
- [x] [Review][Patch] **medium** A column with an empty name is validated as its table — `checkName` and `Never` read the table name when the column is `""`, so a nameless column passes `Validate` and `TestTheRealScheduleIsValid` (Compare still reports it). Likewise a `null` phrase decodes to `""` and matches a `""` field, and a table with no columns passes. `name` refuses an empty column name and an empty phrase; `fields` refuses a table with no column. [server/storage/schedule/schedule.go:284]
- [x] [Review][Patch] **medium** Cleanup is bound to the one admin `*sql.Conn` — a connection lost between `CREATE DATABASE` and the deferred cleanup makes every `DROP` fail with a bad connection (a dedicated `Conn` never reconnects), and the scratch database and six roles leak with six log lines. Cleanup runs on the pool, which reconnects. [server/storage/schemagate/schemagate.go:686]
- [x] [Review][Patch] **medium** The type walker memoises a truncated walk as a definite negative — at depth 21 `holdsAddress` returns false and every type on the way up is memoised false, so a column one domain over `inet` read after a 21-deep chain is not `AddressType`. A type nested past the bound is an error of `Read`, never a silent false. [server/storage/schemagate/schemagate.go:252]
- [x] [Review][Patch] **low** A scheduled table whose row the schedule lacks is held to the loosest class, not the strictest — `ClassOf` is `""` and the class-bound never entries never fire, in `Compare` and in `Validate`'s `never` rule (`home.Class` is the zero value). An unknown class reads as pseudonymous. [server/storage/schemagate/schemagate.go:391; server/storage/schedule/schedule.go:229]
- [x] [Review][Patch] **low** A row name with surrounding whitespace is a distinct row, so the `Member` and `Consent key` exact-match rules silently stop applying, and an empty `permitted_by` passes. `name` refuses an untrimmed row name and an empty `permitted_by`. [server/storage/schedule/schedule.go:208]
- [x] [Review][Patch] **low** `POSTGRES://…` is reported as unreachable, not `ErrURL` — `url.Parse` lowercases the scheme and pgx's prefix test does not; and a context already cancelled at entry is reported as unreachable too. The scheme is read from the raw string, and `ctx.Err()` is returned as it is. [server/storage/schemagate/schemagate.go:525]
- [x] [Review][Patch] **low** `stripURL` drops a query it cannot parse — `u.Query()` skips any `&`-segment holding `;`, so `?host=/var/run/postgresql;sslmode=disable` loses both keys silently, the case the refusal was written for in another spelling. `url.ParseQuery`'s error fails the test. [server/storage/dbtest/dbtest.go:258]
- [x] [Review][Patch] **low** The list-alone self-test checks the breach's kind, not its rule — a `fields` breach on the same column would satisfy it. The check reads the `never` rule word in `Detail`. [server/storage/schemagate/schemagate.go:655]
- [x] [Review][Patch] **low** The catalogue's order follows the server's collation — `ORDER BY n.nspname, c.relname` can differ between CI and a developer's machine. `COLLATE "C"` on every ordering, as the runner orders. [server/storage/schemagate/schemagate.go:111]
- [x] [Review][Patch] **low** `theEight` became `theNine`, and `eightRows`, "the eight jobs" and "every one of the eight jobs" stayed. [server/cmd/requiredchecks/requiredchecks_test.go:34]
- [x] [Review][Patch] **low** A `Stray` or `NotOwned` line has no table, so the command prints `stray  <detail>` with two spaces. [server/cmd/schemagate/main.go:45]
- [x] [Review][Patch] **low** Three sentences overstate the gate: the README says its user "must be allowed to create databases and roles" (the migrator needs a superuser); the package comment says it "plants each difference it must catch" (it plants the acceptance text's three, a missing column and the list alone); dw:220's closure says a file that resets the role "and creates an object is red" (an object in `instance`, or a relation, type or schema elsewhere: a role, a grant or a setting is not read). [README.md:49; server/storage/schemagate/schemagate.go:4; _bmad-output/implementation-artifacts/deferred-work.md:220]
- [x] [Review][Defer] Roles, role memberships, role settings and ACLs are not read — `RESET ROLE; CREATE ROLE x SUPERUSER`, `GRANT ALL ON ALL TABLES IN SCHEMA instance TO PUBLIC` or `ALTER ROLE "<prefix>owner" SUPERUSER` in a migration is green; roles are cluster-wide and unprefixed, so neither the ownership limb nor cleanup sees them. [server/storage/schemagate/schemagate.go:186] — deferred to Story 2.5, which makes the grants on every scheduled table in the migrator and so fixes what the gate must expect of `relacl` and `nspacl`; the chain is pinned and reviewed meanwhile.
- [x] [Review][Defer] The never-scheduled list's tokens stop at the forms the story listed — `login_identifier`, `mail`, `address`, `remote_addr`, `ipv4`, `ipv6`, `anxiety`, `distress`, `severity`, `crisis_level`, `wav`, `pcm`, `account_id`, `workspace` match nothing, a digit glued to a token (`ip4`, `dob2`, `score1`) matches nothing, and `country_code` or `status_code` in a log table is refused though the item reads "code or token". [server/storage/schedule/schedule.go:355] — deferred, by design: the list is decision 4 as endorsed, a backstop under the schedule's equality; a story that needs a token puts it to the owner with its schedule change.
- [x] [Review][Defer] `readOnce` discards `Read`'s error text — every catalogue failure reads "the catalogue could not be read", so a permission error on one catalogue or a timeout cannot be told apart from the gate's output. [server/storage/schemagate/schemagate.go:655] — deferred to the first story that runs the gate against an operator's hosting (Story 2.9's smoke test), where the diagnostic earns its place and the credential rule for its text is decided with it.

**Dismissed (15):** `readOnce`'s `SET LOCAL ROLE NONE` before `Read` (the clean read is the superuser's too; harmless and now in the step's comment); `storage/schemagate` importing `storage/schema` (the word table needs its two sentinels, as `cmd/migrate`'s does); the three package variables unsynchronised (decision 7, by design; swapped only by tests that never call `t.Parallel`); a failed cleanup as a log line, not a failure (the design, step 8); column defaults not read by the gate (`TestTheChainHoldsOnlyTablesAndKeys` holds them, decision 6); the self-test planting four kinds, not eleven (AC 5 names three; the rest are unit-tested); `member_turn` without a key (owed to Story 8.3 in the design); the gate on Postgres 17 only (owed to Story 2.9); the `RolePrefix`-before-`Database` order as a comment (a wrong order is loud, not silent); `stripURL` refusing `connect_timeout` and `sslrootcert` (dw:225 asked for a refusal naming the key); `FOR UPDATE` read as a table named `skip` (fails closed; no such SQL in the tree); `decodeError` naming an unknown key (the design says the error names the key); SQL built with `fmt.Sprintf` in an exempt package (no static check can read it; the exempt set is five named packages under review); the fail-closed no-schedule rule reading Go call sites only (embedded `.sql` is the chain's, not a store's); `storage/schemagate`'s three overclaiming words in `deferred-work.md:124` ("every scheduled table is a plain table") once the relkind and persistence limbs land.

## Guards made to fail on purpose — the mutation table

The rules are Story 2.3's (2-3:715-729), unchanged:
- **(a)** the product is mutated, and the named guard must fail; **(b)** the guard is neutered, with the mutation kept, and the run must go green. The guard in (b) is the test assertion or the seam-check limb that caught (a), never the product. A row whose (b) cannot go green proves nothing.
- A neutering is a constant-false condition around the failing `t.Fatal`/`t.Error` call or the statement that appends the breach; never delete code, never wrap a `continue` or `return` the test needs. A mutation or neutering that does not compile reads red falsely: build after each. Where one mutation fails more than one assertion, (b) neuters every one, and the record lists them.
- **Scope.** A row with a scope runs (a) and (b) in that scope: many rows also redden every test that runs the real chain through the gate, which the scope keeps out. The record still lists what the full suite showed for (a).
- Where the gate's own self-test is a guard, (b) neuters the self-test's check for that plant too.
- Every row runs on the password run.

| # | (a) Mutation | Scope | Expected red | (b) Neutering |
|---|---|---|---|---|
| 1 | `Parse` drops `DisallowUnknownFields` | `./storage/schedule` | `TestParseIsStrict` (unknown key) | that case |
| 2 | `Parse` skips the trailing-data check | `./storage/schedule` | `TestParseIsStrict` (trailing data) | that case |
| 3 | `class` accepts a table whose `row` is not a row | `./storage/schedule` | `TestEachRuleFires` (class) | that case |
| 4 | `fields` accepts a phrase of another row | `./storage/schedule` | `TestEachRuleFires` (fields) | that case |
| 5 | the type list admits `jsonb` | `./storage/schedule` | `TestEachRuleFires` (type) | that case |
| 6 | `pseudonym_key` accepts two | `./storage/schedule` | `TestEachRuleFires` (pseudonym_key, two) | that case |
| 7 | `consent_mapping` skipped | `./storage/schedule` | `TestEachRuleFires` (consent_mapping) | that case |
| 8 | `sealed` skipped | `./storage/schedule` | `TestEachRuleFires` (sealed) | that case |
| 9 | `rows_used` skipped | `./storage/schedule` | `TestEachRuleFires` (rows_used) | that case |
| 10 | `Parse` reads a missing `not_null` as false | `./storage/schedule` | `TestParseIsStrict` (no `not_null`) | that case |
| 11 | the split at `"; "` ignores parentheses (C1's script, and the file regenerated) | `./storage/schedule` | `TestTheRealScheduleIsValid` (the Member and Keys rows' phrase counts) | those assertions |
| 12 | the never list matches by substring | `./storage/schedule` | `TestTheNeverListMatchesTokens` (its must-not-fire names) | those cases |
| 13 | the never list loses `risk` | `./storage/schedule ./storage/schemagate` | `TestTheNeverListMatchesTokens` (`risk_level`, `risk_log`); `TestEachRuleFires` (never); `TestEachKind` (both `risk_level` cases); `TestReadSeesEachPlant` (`risk_level`); `TestAScheduleBreachIsADifference`; the self-test's never plant and list-alone plant (`TestTheGatePassesOnTheChain` reads `ErrSelfTest`) | every one |
| 14 | the log-only words apply in every class | `./storage/schedule`, `-run '^TestTheNeverListMatchesTokens$'` | `TestTheNeverListMatchesTokens` (operator and member-linked classes). (Across the full suite the real schedule breaks on `token_hash`, `token_id` and `used_launch_token`, and every test that runs the real chain is red: the scope keeps (b) honest.) | that case |
| 15 | the log-only words never apply | `./storage/schedule` | `TestTheNeverListMatchesTokens` (pseudonymous class) | those cases |
| 16 | `summary`, `audio` and `recording` apply in every class | `./storage/schedule` | `TestTheNeverListMatchesTokens` (`member_summary`, `member_audio`, `call_recording` in an operator table) | those cases |
| 17 | `Read` drops the `attisdropped` filter | `./storage/schemagate`, `-run '^TestReadSeesEachPlant$'` | its dropped-column subtest (the dropped name reads as added) | that subtest |
| 18 | `Read` lists relkinds `r` and `p` only | `./storage/schemagate`, `-run '^TestReadSeesEachPlant$'` | its view and materialised-view subtests | those subtests |
| 19 | `Read` keeps the session's search path | `./storage/schemagate` | `TestReadPinsTheSearchPath` | its type assertion |
| 20 | the address walk skips composites | `./storage/schemagate`, `-run '^TestReadSeesEachPlant$'` | its composite subtest | that subtest |
| 21 | `Compare` skips `AddedColumn` | `./storage/schemagate` | `TestEachKind` (extra column; `risk_level` added); `TestTheOrderIsFixed`; `TestReadSeesEachPlant` (every subtest whose set holds it); the self-test's extra-column plant (`TestTheGatePassesOnTheChain`, `TestAScheduleBreachIsADifference`) | every one, and `TestTheSelfTestCatchesAGateThatSeesNothing`'s naming assertion if it names a plant by position |
| 22 | `Compare` skips `AddedTable` | `./storage/schemagate` | `TestEachKind` (both relations; `token_id`); `TestTheOrderIsFixed`; `TestReadSeesEachPlant` (every subtest whose set holds it); the self-test's extra-table plant (`TestTheGatePassesOnTheChain`, `TestAScheduleBreachIsADifference`) | every one |
| 23 | `Compare` skips `MissingColumn` | `./storage/schemagate` | `TestEachKind` (missing column); `TestTheOrderIsFixed`; `TestReadSeesEachPlant` (dropped column); `TestAScheduleBreachIsADifference`; the self-test's missing-column plant | every one |
| 24 | `Compare` skips `NeverScheduled` | `./storage/schemagate` | `TestEachKind` (the three never cases); `TestReadSeesEachPlant` (`risk_level`); the self-test's never plant and list-alone plant (`TestTheGatePassesOnTheChain`, `TestAScheduleBreachIsADifference`) | every one |
| 25 | `Compare` skips `ColumnType` | `./storage/schemagate` | `TestEachKind` (type); `TestReadSeesEachPlant` (retyped) | both |
| 26 | `Compare` skips `Nullability` | `./storage/schemagate` | `TestEachKind` (nullability); `TestReadSeesEachPlant` (NOT NULL) | both |
| 27 | `Read` skips the ownership check | `./storage/schemagate`, `-run '^TestReadSeesEachPlant$'` | its two superuser-in-`instance` subtests | those subtests |
| 28 | `Read` reads only `schema` | `./storage/schemagate`, `-run '^TestReadSeesEachPlant$'` | its `public` and new-schema subtests | those subtests |
| 29 | `Read` skips comments | `./storage/schemagate`, `-run '^TestReadSeesEachPlant$'` | its comment subtest | that subtest |
| 30 | `Read` skips large objects | `./storage/schemagate`, `-run '^TestReadSeesEachPlant$'` | its large-object subtest | that subtest |
| 31 | `Read` counts an identity sequence as a stray | `./storage/schemagate`, `-run '^TestReadSeesEachPlant$'` | its identity subtest | that subtest |
| 32 | `Run` skips the self-test | `./storage/schemagate` | `TestTheSelfTestCatchesAGateThatSeesNothing` | its `ErrSelfTest` assertion |
| 33 | `Run` skips the cleanup on failure | `./storage/schemagate` | `TestTheCleanupRunsOnFailure`; `TestTheSelfTestCatchesAGateThatSeesNothing` (its absence assertion) | every one; the leftovers are dropped by hand after the row |
| 34 | `Run`'s `ErrUnreachable` wraps pgx's error | `./cmd/schemagate` | `TestMainNamesNoCredential` (the user plant) | its user-plant assertion |
| 35 | `0002` gains a column the schedule lacks (`revision.row_mutant text`: a name no plant uses) | `./storage/schemagate ./cmd/schemagate ./storage/schema` | `TestTheGatePassesOnTheChain`; `TestTheMigratedChainMatchesTheSchedule`; `TestMainPassesOnTheChain`; `TestEveryMigrationIsPinned`; `TestAScheduleBreachIsADifference`; every `TestReadSeesEachPlant` subtest whose set lacks `AddedColumn` (the added column joins it) | every one |
| 36 | `schedule.json` drops a column `0002` creates (`member.created_at`) | `./storage/schemagate ./cmd/schemagate ./storage/schedule` | `TestTheGatePassesOnTheChain`; `TestTheMigratedChainMatchesTheSchedule`; `TestMainPassesOnTheChain`; `TestTheRealScheduleIsValid` (its column list); `TestAScheduleBreachIsADifference`; every `TestReadSeesEachPlant` subtest whose set lacks `AddedColumn` | every one |
| 37 | assertion 13's member-linked set is empty | `./cmd/seamcheck` | D2's member-linked cases; the `storage/lifetime`, `storage/migrate` and `storage/schemagate` exempt-package tests; `TestSeamOneCatches…` | every one |
| 38 | assertion 13 accepts SQL naming no table | `./cmd/seamcheck` | D2's variable-query case; `storage/lifetime`'s "lock query in another storage package" case | both |
| 39 | assertion 13 keeps the schema qualifier | `./cmd/seamcheck` | D2's `storage/schemagate` `instance.member_turn` case | that case |
| 40 | assertion 13 ignores a missing schedule | `./cmd/seamcheck`, `-run` the no-schedule case alone | the no-schedule case | that case |
| 41 | `storage/schemagate` left out of the exemption | `./cmd/seamcheck` | the check: exit 1 on the real tree; `TestTheRealTreePasses`; D2's `storage/schemagate` `revision` and catalogue-query cases | the tests only: the built check's guard is the mutated limb itself, so the binary stays at exit 1, proven by (a) |
| 42 | `schema` dropped from the build gate's `needs:` | `./cmd/requiredchecks` | `TestEveryJobIsARequiredCheck` | its set assertion |
| 43 | the `schema` job's run line replaced by `echo` | `./cmd/requiredchecks` | `TestEveryJobRunsItsCheck` | its line assertion |
| 44 | `0002`'s first comment line gains a word | `./storage/schema` | `TestEveryMigrationIsPinned` | its digest assertion |
| 45 | `0002` gains a CHECK on `revision.status` | `./storage/schema`, `-run '^TestTheChainHoldsOnlyTablesAndKeys$'` (the pin also goes red, outside the scope) | `TestTheChainHoldsOnlyTablesAndKeys` (constraints) | that limb |
| 46 | `0002` gains a default on `revision.created_at` | `./storage/schema`, `-run '^TestTheChainHoldsOnlyTablesAndKeys$'` (the pin also goes red, outside the scope) | `TestTheChainHoldsOnlyTablesAndKeys` (defaults) | that limb |
| 47 | `BaseURL` drops `host` without failing | `./storage/dbtest` | `TestBaseURLRefusesAKeyItWouldDrop` | its `host` case |
| 48 | `0002` gains `CREATE INDEX ON revision (status)` | `./storage/schema`, `-run '^TestTheChainHoldsOnlyTablesAndKeys$'` (the pin also goes red, outside the scope) | `TestTheChainHoldsOnlyTablesAndKeys` (indexes) | that limb |

## Dev Notes

### Governing documents, read at these versions

- **The architecture spine,** at 3c72105: AD-8 spine:122-126; AD-9 spine:128-132; AD-10 spine:134-144; AD-11 spine:146-150; AD-13 spine:158-167; AD-17 spine:187-196; AD-20 spine:210-214; AD-21 spine:216-220; AD-26 spine:246-250; the conventions spine:264-280; the pins spine:286-296; the seed spine:355-372.
- **The PRD,** archived: the glossary's Revision prd:120; FR-3 prd:172-177; FR-7 prd:209; FR-41 prd:469-471; FR-44 prd:480-482; FR-46 prd:493-500; FR-57 prd:563-564; FR-84 prd:703-704; FR-85 prd:706-707; FR-86 prd:709-716; D-2 prd:888-903; D-4 prd:923-932; D-10 prd:966-981; D-12 prd:997-1009; NFR-7 prd:1039; Appendix C prd:1297-1344.
- **The alignment changeset,** archived: alignment:5, :12, :17-20, :34-164, :248.
- **The spine's decision log and reviews,** archived: memlog:38, :41, :50, :53, :58, :61, :64, :66; reviews/review-adversarial.md:39, :85-90; reviews/reconcile-prd.md:120-122, :149; reviews/review-round-2.md:117-125; reviews/review-round-3.md:33-39; reviews/review-rubric.md:40.
- **`docs/companion-chatbot-requirements.yaml`:** CCR-21 `:215-224`, CCR-28 `:286-295`, CCR-33 `:336-345`, CCR-35 `:356-366`, CCR-36 `:367-376`, CCR-41 `:418-427`, CCR-42 `:428-437`.

### What this story is, and is not

It is: the schedule and its validator; every scheduled table, as columns and keys; the gate, its self-test and its CI job; the chain-shape test; assertion 13 re-keyed; two changesets applied.

It is not:
- any grant on a scheduled table, the append functions, the chain triggers, the append-only triggers, or the isolation gate (Story 2.5);
- any typed store or any write to a scheduled table (each table's writing story);
- any CHECK, foreign key, default or value vocabulary (decision 10);
- a change to the migrator (dw:221 carried to 2.5);
- the gate's run on Postgres 18 (Story 2.9's smoke test).

### Traps

1. **`information_schema` hides by privilege and kind** (fact 9). Read `pg_class` and `pg_attribute`.
2. **`pg_attribute` holds index, sequence, system and dropped columns.** Filter by relkind, `attnum > 0`, `NOT attisdropped`.
3. **A type's name depends on the search path** (fact 13). Pin it in every `Read`; `set_config(…, true)` lasts only to the transaction's end.
4. **The owner role has no search path** (fact 12). Every plant transaction sets it.
5. **`SET ROLE` is not a boundary** (fact 11). The ownership check is what holds the chain.
6. **The test database is shared** (fact 12). Every gate test makes its own database.
7. **`CREATE DATABASE` cannot run in a transaction,** and `DROP DATABASE … WITH (FORCE)` needs Postgres 13 or later.
8. **`RolePrefix` before `Database`** in a test that takes both (E1's note); the other order leaves roles that own objects in a database not yet dropped.
9. **Go's JSON decoder accepts duplicate keys and any letter case** (the probe database's Go trial). Validate every value.
10. **Postgres 18 makes an unqualified generated column virtual** (fact 14). The schedule has none; the gate refuses any.
11. **Postgres 18 stores NOT NULL in `pg_constraint`.** Read nullability from `attnotnull` only; the chain-shape test allows `contype = 'n'`.
12. **A lineage name is refused as a new file name** (fact 15).
13. **The gate's SQL may not name a member-linked table** (fact 16). Plant on `revision`.
14. **The cleanup may not use `context.Background`** (fact 16). Use `context.WithoutCancel(ctx)` with a timeout.
15. **denyscan reads `schedule.json` and every comment** (fact 19).
16. **pgx's connect error names the user and host, never the password** (row 34). A test of a leaked credential plants the user.
17. **Roles are cluster-wide** (2-3 Trap 1). The gate's prefix is its own; its cleanup drops its roles with `IF EXISTS`.

### Testing standards

- `-count=1` on every run.
- A planted seam test asserts the breach's assertion name.
- Every absence test has a control.
- Every test that makes a database or roles cleans them up through `dbtest`, or, for the gate, through `Run`'s own cleanup, checked with `onScratch`.

### Previous story intelligence

- **Story 2.3** built the migrator, the owner role and the schema `instance`; expand-only and the pins; the two-database working rules; and the mutation-table method this story reuses. Its review found that a migrator error's text can name the superuser and the host: the gate wraps a fixed sentence for that reason.
- **Story 2.2** built readiness on `schema.Expected()`; adding `0002` moves the expected version, and every instance test already runs the migrator first.
- **Story 1.8** built the pattern of a gate that runs its own self-test on every run and exits 2 when it does not fire.
- **Story 1.6**: a new check is a job, a row and a `needs:` entry in one commit.

### Git intelligence

The last commits are Story 2.3's create, development and review, and an iOS test-stub fix. They added `storage/secret`, `storage/roles`, `storage/migrate`, `cmd/migrate`, the expand-only and pin tests. No commit has added a migration after `0001`.

### Project Structure Notes

- `cmd/schemagate` is the Structural Seed's (spine:363); "storage/ … appendix-c schedule" (spine:359).
- `storage/schedule` and `storage/schemagate` sit in the `storage` node, which may import only `core` and itself (`layout.go:83`).

### References

- Acceptance text: epics:610-625. Epic 2: epics:555-557.
- The record owed here: dw:41, :122, :156, :190-193, :214, :220, :221, :225; 1-3:649-652; 2-3:863-867.

## Owed to later stories

- **Story 2.5.**
  - Events are written through append functions, whose call names no table. Re-keyed assertion 13 then still demands a `MemberID` for an instance event (Story 2.6's `pack_loaded`): 2.5 maps each append function to its log table for the check, or the check reads the function's name as its table.
  - The gate does not read function bodies or triggers; the isolation gate holds them. `TestTheChainHoldsOnlyTablesAndKeys`'s functions and triggers limbs change with 2.5's first function.
  - The chain columns `chain_seq`, `prev_hash` and `chain_hash` are NOT NULL and have no default: the BEFORE INSERT trigger sets all three.
  - Grants on every scheduled table are made by the migrator in Go (dw:194).
  - dw:221: objects already in `instance` and owned by another role (hand-made DDL) are neither taken over nor refused by the migrator. Decide with the migrator's next change; a named refusal changes Story 2.3's tests that plant tables before the owner role exists.
- **Story 2.6.** The `pack_loaded` event writes `version` and `pack_hash`, with no pseudonym.
- **Story 2.9.** The smoke test runs the schema gate against Postgres 18 too: CI's gate runs on 17.
- **Story 3.2 and Story 3.4.** A revision's `checks` and status vocabulary, and whether a failure reason is one of the checks' results.
- **Epics 3 to 7, each kind's story.** A revision-keyed file's fields are held by its kind's `core` check and canonical serialisation, not by the gate (Ruling 4). Until a kind's check exists, nothing refuses an unscheduled field inside its file; no kind may be written before its check.
- **Story 4.2.** The identity provider's lookups by login identifier run on `member` without a `MemberID` (dw:126); assertion 13's rule must admit them before then.
- **Story 4.3 and Story 2.8.** The passkey tables hold the credential, its public key and the backup-eligible flag; a sign count, the backup-state flag, transports or an attestation format would each need an Appendix C change.
- **Story 4.4.** A federated member's link (issuer and subject) has no row of its own; the Host link row is "permitted by D-1". The story decides whether federation links fit it. OIDC client registrations sit in a configuration file, which is committed to the operator's repository (AD-13); the story decides whether a client secret's hash belongs there.
- **Story 5.5.** The classifier prompt's comment (`server/core/classifierprompt.go:64-66`) expects the Record's schedule to fix the transcript's labels; the Record holds the member's words only, with no speaker label.
- **Story 8.3.** The Record has no turn identifier; deleting one turn finds it by member, session and time.
- **Story 8.4 and Story 8.5.** The high-water sequence is the greatest of `deletion_tombstone.tombstone_seq`, `setup_agent_token.revocation_seq`, `host_verification_key.retirement_seq` and `sealed_key.retirement_seq`; a sequence object shared by them is a stray to the gate unless the schedule admits it.
- **Every story that writes a scheduled table.** The table's CHECKs and value vocabulary, and any tighter nullability, come with its first writer, as a migration, a schedule change and a change to `TestTheChainHoldsOnlyTablesAndKeys` together.
- **Any story that adds a column.** It adds the column to `schedule.json`, mapped to its home row's phrase, in the same change as the migration; a field Appendix C does not schedule needs the owner's approval first (D-12(7)); and, under Ruling 5, the column name needs it too.

## Owner rulings taken at the read — 3 October 2026

- **Ruling 1, option B.** Each table holds only its own row's fields; the four links are added to Appendix C (edits B1 and B2). Rejected: a column holding another row's identifier maps to that row (option A).
- **Ruling 2, option A.** Appendix C is amended now by edits A1 to A6, and the schedule copies it as amended. Rejected: each writing story brings its own edit; leaving the affected tables out.
- **Ruling 3, option A.** A new Appendix C row, "Schema version" (edit A7). Rejected: the gate exempting `schema_applied` by name.
- **Ruling 4, option A.** One file table per revision-keyed row, `(revision_id, path, body, sha256)`. Rejected: typed tables per kind, designed now.
- **Ruling 5, option B.** Every change to the schedule file is a change to the architecture, and needs the owner's approval. Rejected: a delegation for columns whose field Appendix C already schedules.
- **The twelve engineering decisions** are endorsed as one batch, as listed.
- **Both changesets are approved** for those options: `CHANGESET-appendix-c-2026-10-02.md` edits B1, B2 and A1 to A7; `CHANGESET-schedule-conventions-2026-10-02.md` Edit 1, and Edit 2 in its Ruling 1 option B and Ruling 5 option B text. Group A applies them.

What this fixes in the tasks: the design is already written for these options; the other options' text is retained as put and is not carried out. The `link` rule (Ruling 1 option A) is not built.

## For the owner's read — five rulings, twelve decisions

Retained as put. Every item was taken above.

### (a) The rulings, one at a time

**Ruling 1: may a column hold another row's identifier, as a link?** (fact 2)

Appendix C: "each must map to exactly one row" (prd:1299), and "Appendix C schedules every stored field" (D-12(7), prd:1007). Where Appendix C wants a link it writes one: Host link, Record and Course position list "member identifier" (prd:1307-1309). Member credential lists none; Configuration, Vendor and processor terms, and Pack overlays list no revision identifier.

- **Option A: yes. A column that holds another row's identifier, and nothing else, maps to that row.** The validator gains a `link` rule: such a column may name only a phrase ending "identifier" of a row of its table's class.
  - **Cost:** a reader of Appendix C alone does not see that credentials are stored per member, or that configuration is kept per revision; the schedule says it. Every later link is made without your read. It sits against the Appendix C's own habit of writing its links, and against "schedules every stored field".
- **Option B (recommended): no. Each table holds only its own row's fields; the four links are added to Appendix C.** Edits B1 (Member credential: "member identifier") and B2 (Configuration, Vendor and processor terms, Pack overlays: "every row keyed by revision identifier").
  - **Cost:** two more edits for your approval now, and every later link needs one too. In return every column names a phrase of its own table's row, and the validator has one rule fewer.

**Ruling 2: amend Appendix C now for the fields the tree already needs?** (fact 3)

`docs/decisions/CHANGESET-appendix-c-2026-10-02.md` holds the edits:
- **A1, A2.** Member credential and Operator user: the passkey's backup-eligible flag. go-webauthn refuses a synced passkey's first sign-in after registration without it.
- **A2** also: the setup-agent token's revocation sequence number (AD-26), in the Operator user row where the tokens sit.
- **A3.** Event log: "pack hash (pack loaded only)" (FR-7).
- **A4.** Revision: "created at" (FR-57: "who, when, the content hash").
- **A5.** Deletion tombstone: "sequence number" (AD-26).
- **A6.** Keys: "a key identifier for each key below, and a retirement sequence number for each retired key" (AD-26, AD-17).

- **Option A (recommended): approve A1 to A6; the schedule copies Appendix C as amended.**
  - **Cost:** six edits to read now. None adds a kind of member data: the one member-linked addition says whether a passkey is synced, and nothing about the member.
- **Option B: build from Appendix C as it stands; each writing story brings its own edit.**
  - **Cost:** the tables are built without these columns; Stories 2.6, 2.8, 3.2, 4.3, 4.4, 8.4 and 11.1 each stop for an Appendix C edit before they can write their table, and an expand-only migration then adds the column. `sealed_key`, `host_verification_key` and `statement_key_certificate` are built with no key.
- **Option C: leave the affected tables out of this story.**
  - **Cost:** the acceptance text asks for every scheduled table (epics:619), and the gate fails on a scheduled table no migration creates. Not recommended.

**Ruling 3: the runner's own table** (fact 5)

`schema_applied` records which migrations ran, and readiness reads it. Appendix C has no row for it (dw:41).

- **Option A (recommended): a new Appendix C row, "Schema version", operator and instance: migration file name; checksum; applied at** (edit A7). The gate then holds every table to the schedule with no exception.
  - **Cost:** one more edit to approve.
- **Option B: the gate exempts `schema_applied` by name.**
  - **Cost:** a named hole in "the whole persistent schema equals the schedule" (FR-85, prd:707), held only by the runner's own test of `0001` (`schema_test.go:178-186`).

**Ruling 4: the four revision-keyed rows as files** (fact 6)

Content, Configuration, Vendor and processor terms, and Pack overlays are each kept per revision as canonical files (spine:164, :276).

- **Option A (recommended): one table per row, each `(revision_id, path, body, sha256)`.** The table holds the revision's files of that row, byte for byte as committed. What a file may hold is the business of its kind's `core` check and canonical serialisation (AD-13).
  - **Cost:**
    - the gate sees that a file belongs to a row, not what is inside it. `body` is `bytea`, which can hold anything; decision 5 refuses only the named free-form types, so nothing in the validator holds `body`, and the kind's check must;
    - no kind's check exists until its story (Epics 3 to 7), and until then nothing but review refuses an unscheduled field inside a file; no kind may be written before its check (Owed);
    - an operator's upload ("knowledge-base documents as extracted text") is operator content, but if it held a member's data the gate would not see it;
    - the instance reads its configuration, OIDC client registrations included, by parsing a file.
- **Option B: a typed table per kind, designed now.** Courses, units, gate examples, branding, member documents, voice assets, configuration fields, overlays and terms, each with its columns.
  - **Cost:** the shapes are guessed now for stories not yet written, and every wrong guess costs a migration, a schedule change and, under Ruling 5 option B, your read; each kind's committed file is still the canonical copy, so the table repeats it; `audio` in an operator voice-asset column is allowed by decision 4, but every typed table needs its own names. This story is regenerated around the new tables.

**Ruling 5: the spine changeset — where column names live, and who approves a new one** (facts 1, 2)

`docs/decisions/CHANGESET-schedule-conventions-2026-10-02.md` adds two rows to the spine's Consistency Conventions:
- **Edit 1, "Sealed values":** a column holding a value sealed with the instance secret is named `<name>_sealed`, typed `bytea`, in a plain table, and the migrator re-seals every such column on a rotation (2-3:865).
- **Edit 2, "Table and column names":** the exact names are those in `server/storage/schema/sql/schedule.json`, the machine-readable copy of Appendix C; every column maps to one Appendix C row and to fields of that row.

The choice is in Edit 2's last sentence:
- **Option A: a story may add or rename a column for a field Appendix C already schedules, in review, with its migration. Only a change to Appendix C needs your approval.**
  - **Cost:** column names change without your read. Appendix C makes them "the architecture's" (prd:1299), and "Nothing in a governing document changes without the owner's approval" (`_bmad/custom/bmad-create-story.toml:17`): approving A is a standing delegation of that approval, which you may grant.
- **Option B (recommended): every change to the schedule file is a change to the architecture, and needs your approval.**
  - **Cost:** every story that writes a table puts its columns to you. You already read every story before it is developed, so the columns ride on that read.

### (b) Engineering decisions to endorse as one batch

1. **The schedule is JSON, beside the migrations, embedded by `storage/schema`.** Appendix C's rows are copied in verbatim, each split into its field phrases at depth 0; each table names its home row, and each column its phrases. Go has no YAML reader in its standard library, and the module carries none directly (`workflow_test.go:15-16`).
2. **A pure package parses and validates the schedule,** with every rule a fixed word and a plant: names, classes, home-row fields, types, the pseudonym and consent rules, sealed columns, the never-scheduled list, every row used. **Cost:** the rules are this story's reading of AD-8 and AD-9; pull out any you read otherwise.
3. **AD-9's two sentences are two rules on the schedule,** with the home-row rule doing the rest. The pseudonym key is one column, of the member table; one table is the consent key table; and since a log table can name only its own log row's phrases, no log holds a member identifier, a login identifier or member words.
4. **The never-scheduled list is Appendix C's, all seven items, matched by name token, plus the tenant forms.**
   - In every table: dial, interface state, referral, mental, risk, emotion and its kin, score, address forms, birth forms, and the tenant forms Story 2.2's key test refuses (NFR-7).
   - In member-linked and log tables only: `summary`, `audio`, `recording`. A summary the member confirmed is permitted (FR-41) and operator voice assets are content (prd:1341), so an operator table may use those words.
   - In log tables only: `email`, `code`, `token`, `otp`.
   - It includes "a summary not confirmed by the member as theirs", which the acceptance text leaves out, because Appendix C says the gate fails on it (prd:1340). A confirmed summary, when a story schedules one, changes this list with it.
   - No exemption exists: a column is named for what it holds (`region_agreement`, not `ip_region_agreement`).
   - **Cost:** a name rule cannot see a forbidden value under a neutral name; the equality of schedule and catalogue is what does (fact 8).
5. **The named free-form types are never scheduled.** `json`, `jsonb`, `xml` and `hstore` are refused by the validator, and an address type is refused however it is wrapped. `text` and `bytea` are allowed in every table, and can hold anything: a revision's `checks` is `text`, holding the canonical serialisation its writer defines, and under Ruling 4 option A the four file tables' `body bytea` is held by its kind's check, not by the validator.
6. **The gate compares more than tables and columns.** Types and nullability; views, materialised views, foreign tables and partitions; sequences other than an identity's; standalone types; functions outside the schema; comments; policies; rules; extended statistics; extensions; large objects; any object in another schema; and ownership of every relation, type and function in the schema by the owner role, which closes the `RESET ROLE` gap (dw:220). It reads the catalogue directly, under a pinned search path. It does not read function bodies, triggers, keys, CHECKs, defaults or indexes. **Cost:** a function body or a trigger can still hold a literal; Story 2.5's gate owns them.
7. **The gate is a command, and makes its own database.** `cmd/schemagate` makes a scratch database, migrates it with the real migrator into `instance`, runs its five plants in rolled-back transactions, compares, and drops the database and its roles on every path. It exits 2 when a plant does not fire, as the boundary gate does. Its code sits in `storage/schemagate`, which joins assertion 13's exempt packages; two package variables let its tests reach the scratch database and fail the migration. **Cost:** it needs a server on which it may create databases and roles; CI's and a developer's are.
8. **The gate is its own CI job with its own Postgres service,** a row and a `needs:` entry in one commit. A command that runs its own self-test is not a one-test check, so the proof the required-checks header asks of a one-test job is not built here.
9. **A hash chain is three columns of its one phrase:** `chain_seq`, `prev_hash` and `chain_hash`, as a declared country and region are two columns of one phrase (fact 4). Story 2.5's trigger fills them.
10. **One migration file, `0002_scheduled_tables.sql`, with no CHECK, foreign key, default or value vocabulary.** Columns, types, nullability, primary keys and the uniqueness the rows' arrows imply. The file is pinned and runs under expand-only. The blank-database test becomes the chain-shape test, which keeps its guards against a CHECK, a default, a function, a trigger or a type coming back (FR-3); the gate takes its tables and columns. Each table's first writer adds its vocabulary. **Cost:** until then, the database accepts any text in `age_band` or `event_type`; nothing writes them yet.
11. **Assertion 13 is re-keyed to the schedule's member-linked tables, and fails closed.** A statement naming only pseudonymous or operator tables needs no member identifier; one naming a member-linked table, a table the schedule lacks, or no table the check can read, does; a schema qualifier is stripped first. **Cost:** the check reads table names from SQL literals, so SQL built at run time, and a call to an append function, still needs a member identifier (Owed, Story 2.5).
12. **dw:221 is carried to Story 2.5.** The gate holds the chain's ownership; the choice for hand-made objects in a production schema is a migrator change, and 2.5 is the next story that changes the migrator.

### (c) Steps of your own

- Rulings 1 to 3: the Appendix C changeset is applied to the archived PRD in the archive, by task A1, on your approval.
- Ruling 5: the spine changeset is applied in this tree, by task A2, on your approval.

## Dev Agent Record

### Agent Model Used

Claude Opus 5.5 (claude-opus-5-5), 3 October 2026, through bmad-dev-story.

### Debug Log References

- **Preconditions.** P1: `origin/main` was 9923096, and `git diff 3c72105 origin/main` over the named paths showed only the two changesets #131 added. P2, P6: the read and both APPROVED statuses are recorded. P3: `$ARCH` resolved. P4 at the base: `gofmt -l .` empty, `go vet ./...` 0, the password run 563 passes with nothing skipped, "all 19 seam assertions pass". P5: Postgres 17.11 tools on the path. P7: round three's trial tree was not used.
- **A first false red, mine:** the first password run failed `TestOneCopyBecomesReadyWhenTheSchemaIsApplied` because the shell exported a variable holding the cluster's credentialed URL, which `config` rightly refuses. Unexported, the run was green.
- **The auto-mode classifier refused task A2** (the spine edit), as it has for every approved changeset applied to a governing document. Everything else was built first; the owner allowed A2 by one question, and Group A's commit was made last of the groups (222013a).
- **C1's script** (`gen.py` in `$SCRATCH`, not committed) reads Appendix C from the archived PRD at 16f9661, splits each Fields cell at every `"; "` at parenthesis depth 0, drops the tombstone row's full stop and its sentence about the volume file, and writes `schedule.json` and `0002_scheduled_tables.sql` from one table list. Its phrase counts, recorded once: Member 8, Member credential 3, Host link 2, Record: member turns 4, Course position 4, Consent key 2, Event log 9, Safety log 7, Suppression log 4, Consent record 5, Operator user 6, Revision 9, Content 9, Configuration 12, Vendor and processor terms 7, Pack overlays 5, Deletion tombstone 3, Keys 5, Schema version 3. 24 tables, 124 columns.
- **Three test-side changes the mutation table needed** (commit 78ba276): assertion 13's two limbs now read one member-linked set (row 37's mutation otherwise reached only the exempt limb); the self-test test names a plant only when there is an error to name (row 32's (b) otherwise panicked); the credential test reads the fixed sentence as a prefix (row 34's (a) otherwise also reddened the sentence check).
- **Mutation instruments that read red falsely, caught by compiling first:** rows 14, 15, 16 (an unused variable) and 24 (an unused `item`) did not compile on their first cut and were re-cut to mutate the declaration.

### Completion Notes List

- **AC 1, AC 2.** `schedule.json` copies Appendix C as amended (19 rows, verbatim phrases) and schedules 24 tables and 124 columns; every column names phrases of its own home row only (`fields`), every row has a table (`rows_used`), one column is the pseudonym key and lives in `member` (`pseudonym_key`), and one table is the consent key table (`consent_mapping`). `TestTheRealScheduleIsValid` holds the file to all of it, with every row's phrase count and every table's column list written out.
- **AC 3, AC 4.** `storage/schemagate` reads `pg_class`, `pg_attribute` and the rest of the catalogue under a pinned search path, and `Compare` reports added, missing and retyped columns, nullability, any relation the schedule lacks in any schema, every never-scheduled name by token and class, address types however wrapped, generated columns, sequences other than an identity's, standalone types, functions outside the schema, comments, policies, rules, extended statistics, extensions, large objects, other schemas, and every object in `instance` not owned by the owner role.
- **AC 5.** `Run` plants an extra column, an extra table, a never-scheduled column and a missing column, each in a rolled-back transaction under the owner role, and checks the list alone in memory; `ErrSelfTest` (exit 2) when one does not fire. `TestTheSelfTestCatchesAGateThatSeesNothing` proves it.
- **AC 6.** The `schema` job, its row and its `needs:` entry are one commit (66d3b58).
- **Assertion 13** is re-keyed to the schedule's member-linked tables, strips a schema qualifier, fails closed, refuses a tree that runs SQL with no schedule, and exempts `storage/schemagate`. "all 19 seam assertions pass".
- **The gate on the password cluster:** `schemagate: 24 tables, 124 columns as scheduled; self-test passed`, exit 0.
- **I1.** `gofmt -l .` empty; `go build ./...` and `go vet ./...` 0. The password run: 650 passes, nothing skipped. The trust run: 648 passes, 2 skipped (`TestTheServingRolesLogInOnlyWithTheirPassword`, `TestARotationEndToEnd`, by design). Seam check: all 19 pass. Gate: exit 0, the line above. denyscan: clean; `-history HEAD -exclude 9923096`: 7 commits, no secret (before Group A's and the record's commits; re-run on the PR by CI). Boundary gate: 1224 files, 0 hits, self-test passed. No `schemagate_*` or `t<digits>_` database and no `[tg]<digits>_<digits>_` role is left on either server (with a control).
- **I2.** One test leaves by name, `TestABlankDatabaseHoldsOnlyTheTrackingTable`, renamed `TestTheChainHoldsOnlyTablesAndKeys`; 25 tests are new.
- **I4.** The identifier scan fired on its plant; its hits in new files and written lines are the FR, NFR, D and CCR identifiers copied verbatim from Appendix C's cells (`schedule.json`'s `permitted_by`, the never-scheduled items, the test fixtures) and FR-85, FR-3, FR-44, AD-8 and AD-9, each read in the PRD or the spine; nothing else. The archive's forms scan fired on its plant and found nothing in the 28 changed files or the commit messages.
- **I5.** The environment scan lists `cmd/boundary`, `cmd/denyscan`, `cmd/requiredchecks`, `cmd/schemagate`, `config` and `storage/dbtest`, as required.
- **I3, the mutation table, on the password cluster:** every row (a) RED on its named guards and (b) GREEN. What differs from the table as written:
  - Row 11: the naive split gives Member 9 and Keys 6 phrases; the column mappings still validate, so only the counts redden.
  - Row 13: RED 10 (the never list, rule `never`, both `TestEachKind` cases, the read plant, `TestAScheduleBreachIsADifference`, and `TestTheGatePassesOnTheChain` by `ErrSelfTest`); (b) neutered each, the self-test's never plant and the list-alone check included.
  - Row 14: in scope RED 1 | GREEN; across `./storage/schedule` unscoped, `TestTheRealScheduleIsValid` is red too (`token_hash`, `token_id`, `used_launch_token`).
  - Row 17: `Read` fails closed on the dropped column (its type is 0, and the type walk finds no row), so the subtest reddens on `readAfter`'s Read assertion, not by reading the column as added; (b) neutered that assertion and the kinds assertion for that case.
  - Rows 21 to 24: RED 14, 15, 7 and 8, each including the self-test through `TestTheGatePassesOnTheChain` and `TestAScheduleBreachIsADifference`; (b) neutered the self-test's check for that kind too.
  - Row 32: (b) also neutered the naming assertion, which has no error to name when the self-test is skipped.
  - Row 33: RED 2 | GREEN; the leftovers (four databases, twelve roles over (a) and (b)) were dropped by hand.
  - Rows 35, 36: RED 26 each; (b) neutered the read kinds assertion for every subtest rather than those lacking `AddedColumn` alone, plus `TestAScheduleBreachIsADifference`'s other-column loop, which the added column also reddens.
  - Row 37: RED in all four tests (`TestSeamOneIsKeyedToTheSchedule`, the lifetime and migrator exempt tests, `TestSeamOneCatchesAnIdentifierFreeQuery`).
  - Row 41: the built check exits 1 on the real tree (7 breaches in `storage/schemagate`); `TestTheRealTreePasses` and the catalogue-query case red. The `revision` case stays clean under (a): outside the exemption, a statement naming only an operator table needs no member identifier.
  - Rows 42 to 48: RED 1 | GREEN each.
- **Not done here:** I6 (the PR's CI) and J1's pull request, recorded below when they land.

### File List

- `.github/workflows/ci.yml` (modified)
- `README.md` (modified)
- `_bmad-output/implementation-artifacts/2-4-the-scheduled-schema-and-the-schema-gate.md` (modified)
- `_bmad-output/implementation-artifacts/deferred-work.md` (modified)
- `_bmad-output/implementation-artifacts/sprint-status.yaml` (modified)
- `_bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md` (modified)
- `ci/required-checks.tsv` (modified)
- `docs/decisions/CHANGESET-appendix-c-2026-10-02.md` (modified)
- `docs/decisions/CHANGESET-schedule-conventions-2026-10-02.md` (modified)
- `server/cmd/requiredchecks/requiredchecks_test.go` (modified)
- `server/cmd/requiredchecks/workflow_test.go` (modified)
- `server/cmd/schemagate/main.go` (new)
- `server/cmd/schemagate/main_test.go` (new)
- `server/cmd/seamcheck/assertion13_test.go` (new)
- `server/cmd/seamcheck/main.go` (modified)
- `server/cmd/seamcheck/seamcheck_test.go` (modified)
- `server/storage/dbtest/dbtest.go` (modified)
- `server/storage/dbtest/dbtest_test.go` (modified)
- `server/storage/schedule/real_test.go` (new)
- `server/storage/schedule/schedule.go` (new)
- `server/storage/schedule/schedule_test.go` (new)
- `server/storage/schema/pins_test.go` (modified)
- `server/storage/schema/schema.go` (modified)
- `server/storage/schema/schema_test.go` (modified)
- `server/storage/schema/sql/0002_scheduled_tables.sql` (new)
- `server/storage/schema/sql/LINEAGE.md` (modified)
- `server/storage/schema/sql/schedule.json` (new)
- `server/storage/schema/version_test.go` (modified)
- `server/storage/schemagate/compare_test.go` (new)
- `server/storage/schemagate/read_test.go` (new)
- `server/storage/schemagate/run_test.go` (new)
- `server/storage/schemagate/schemagate.go` (new)
- In the archive, not this tree: the archived PRD's Appendix C (commit 16f9661).

### Change Log

- 3 October 2026: code review (three layers) of 8181422: no decision needed, twenty-three patches applied (11978f6), three deferred to the stories that own them, fifteen dismissed; all 48 mutation rows re-run and 26 added, every one red in (a) and green in (b); status `done`.
- 3 October 2026: developed from 9923096 on `story/2-4-the-scheduled-schema`: both changesets applied (archive 16f9661; spine 222013a); `storage/schedule`; `0002_scheduled_tables.sql` and `schedule.json`; assertion 13 re-keyed; `storage/schemagate` and `dbtest.Database`; `cmd/schemagate`; the `schema` required check; deferred work closed and owed; the mutation table, all 48 rows; status `review`.
- 3 October 2026: the owner's read: Rulings 1 B, 2 A, 3 A, 4 A, 5 B; twelve decisions endorsed; both changesets approved; status `ready-for-dev`.
- 2 October 2026: created against 3c72105; validation rounds one to three applied; status `drafted`.
