---
baseline_commit: da2cdff
---

# Story 2.5: Append-only logs, hash chains and the isolation gate

Status: done

<!-- Created 3 October 2026 by bmad-create-story against da2cdff, main after Story 2.4's code review merged (#133). Every cite below is against da2cdff unless it names the archive.

Four parallel read-only extractions came first:
- the server code: the migrations and the schedule, the schema runner and its chain-shape test, the migrator and its one grant, the roles, lifetime and test-database packages, the schema gate as the pattern a second gate follows, every seam assertion a new storage package and a new command meet, the required-checks file, the workflow and their pins, and denyscan's vocabulary against every word this story needs;
- the governing text: AD-8 to AD-12, AD-20, AD-21, AD-23, AD-24 and AD-26 and the conventions; the archived PRD's Appendix C log rows, FR-7, FR-23, FR-24, FR-41, FR-44, FR-46, FR-84, FR-85, D-2, D-4, D-10, D-12 and G-7; CCR-21 and every requirement that speaks of a log; every later story's acceptance text that writes or reads a log; the spine's archived decision log and reviews; the readiness report;
- the prior stories' records, 2.1 to 2.4, both halves of `deferred-work.md`, and the archived prior art for chains;
- experiments on a throwaway database on the local Postgres 17.11 server: who runs a definer trigger, what the advisory lock's two key spaces are, what a chain does under eight concurrent writers with and without the lock, how `to_jsonb` and `::text` render a time under different session settings, what bypasses a refusing trigger, and every read path a role can be given that `has_table_privilege` does not show.

The claims that decide the rulings were then read by hand: AD-10 and AD-11 whole, the migrator's run and its one grant, the four log tables and the consent key in 0002, the schedule's classes, and the schema gate's run and its plants.

Validation round one used two fresh-context agents: a combined citation check and skeptic, which probed every SQL mechanism on a throwaway database, and a literal trial that built Groups A to H as written in a scratch clone, on the local server and on a throwaway cluster that checks passwords, and ran most mutation rows. With its smallest fixes the trial's tree was green (738 passes and nothing skipped on the password run; 736 and the two password tests skipped on the trust run), "all 19 seam assertions pass", both gates at exit 0, and denyscan and the boundary gate clean. No SQL in the design failed. Round one found no blocker, 10 majors and about 30 minors:
- rows 9 and 10 could not go red, because the verifier's link check caught their shapes first; Group E gains a relinked edit and a relinked, rehashed removal;
- rows 3, 4, 5, 8, 13 to 20 and 28 to 30 had a (b) that could not go green or a red that does not happen; each is narrowed, re-scoped or re-listed;
- the gate missed a grant held with grant option, a grantee outside the six, a role the chain creates (dw:251) and role settings; each is now a limb, a plant and a row;
- the migrator's revoke needed `CASCADE` and `ALL ROUTINES`;
- export's EXECUTE on the verifier went beyond AD-10's "SELECT only"; no serving role runs it now;
- Ruling 2 left out the record's own expectation (dw:235, dw:251), and the required-checks row claimed "exactly AD-10's grants"; both are fixed;
- the lock-key test was an import cycle; the seam-check group came after the package it exempts, so two commits were red; both are reordered;
- the gate read no result type, so row 15 could not go red;
- Ruling 3 was composed by AD-10, AD-11, AD-23 and D-2; it is now decision 15;
- the rest were two cites, exact catalogue strings now quoted, a deterministic order case for row 7, a golden vector, the empty-log case, the grant step's place, and wording.

Validation round two used two fresh agents: a skeptic of the rewrite, which probed every new mechanism, and a literal trial that brought round one's tree up to the rewrite and ran all 43 mutation rows. The trial's tree was green (749 passes and nothing skipped on the password run, five times; 747 and the two password tests skipped on the trust run), with both gates at exit 0, the seam check, denyscan (19 commits) and the boundary gate clean, and no test leaving the census (413 at the base, 441 at the tip). Round two found no blocker and 8 majors, every one in round one's fixes:
- the stray-role test's role fell outside the name exception and was never dropped, so a gate running beside it under `go test ./...` failed (4 of 25 under stress; 0 of 25 with the fix); the stray now carries the run's prefix, and cleanup drops every role under it;
- the name exception reopened dw:251's own case (`CREATE ROLE t0_0_x SUPERUSER`); a new role with `SUPERUSER`, `REPLICATION` or `BYPASSRLS` is now a finding whatever its name;
- on a server whose zone is not UTC, E6's recomputed hashes were taken in that zone, so row 9 could never go red; E6 now sets UTC;
- rows 3, 5, 11, 16, 21, 24 and 29 listed too few reds or a (b) that could not go green; each is re-listed or re-cut;
- the rest were the cite round one moved the wrong way, the event log's count in E1, one-value lists, grants passed on by a role outside the six, column grant options, the macOS cluster recipe, and wording.

A narrow round three brought round two's tree up to the changes, ran the whole password suite three times (744 passes, nothing skipped, each time), stress-ran the stray-role cases beside the command's test, and re-ran rows 3, 5, 9 to 11, 16, 18, 21, 24, 29, 36 and 44. It found no blocker and 2 majors:
- the new SUPERUSER case committed its role, which every concurrent gate then reported (6 of 25 failed); the case now makes the role in a transaction it rolls back, read through a swapped `rolesAfter` (0 of 25 failed beside 150 runs);
- row 29 could not go red, because both of its plants replaced the one setting; they now add a second. Row 36's (b) missed the second role case;
- the grantor and grantable conditions had no plant of their own; F3 gains a pass-on case and row 45. The rest were stale wording.
Every other row re-run held.

This revision carries every fix from rounds one, two and three. The owner's read on 3 October 2026 took both rulings as recommended (1 A, 2 B) and endorsed the fifteen decisions. Status is `ready-for-dev`. -->

**This file names no other business and not the owner.** D-15 rules: "From then on, scaffold planning documents and stories name no other business" (prd:1027). The boundary gate and denyscan's secret scan both read this file. Material that left the tree is "the archived material"; the business it came from is "the archived business".

**How this file cites.** `docs/PLANNING-RECORD.md` has the forms. `prd:<line>` is the archived PRD. `spine:<line>` is `ARCHITECTURE-SPINE.md` in this tree. `memlog:<line>` is the spine's archived decision log, and `reviews/<file>:<line>` its archived review files. `epics:<line>` is `epics.md` in this tree. `2-1` to `2-4` are the story files in this tree. `dw:<line>` is `deferred-work.md` in this tree. `ccr:<line>` is `docs/companion-chatbot-requirements.yaml`. Code paths are relative to the repository root. "The probe database" is the throwaway database on which the fourth extraction ran its experiments; it no longer exists, and its results are reported here as observed.

## What the tree holds that the acceptance text assumes

**Eighteen facts decide this story's shape.**

1. **The four logs exist, with their chain columns and nothing else.**
   - `event_log`, `safety_log`, `suppression_log` and `consent_record` are in `server/storage/schema/sql/0002_scheduled_tables.sql:61-109`. Each has `chain_seq bigint NOT NULL` as its primary key, `prev_hash text NOT NULL`, `chain_hash text NOT NULL` and `recorded_at timestamptz NOT NULL`, and no default, sequence or identity.
   - The schedule maps the three chain columns to the one Appendix C field "hash chain" (2-4 decision 9), and all four tables are class `pseudonymous_append_only`. The consent key table (`0002:52-59`) is `member_linked` and has no chain.
   - So this story adds behaviour, not columns, and `schedule.json` does not change. Under 2.4's Ruling 5 B any change to it would need the owner. → design.

2. **0002 holds no vocabulary, so every log column is unbounded `text`.** "Columns, types, nullability, primary keys and unique keys, and nothing else … Each table's first writer brings its vocabulary" (`0002:5-7`). → Ruling 1.

3. **"Free text" has no governing definition.**
   - It appears at prd:111 (the safety log carries "no free text or member words"), prd:1312 (Appendix C's class heading, "no free text, no member words"), prd:704 (FR-84's plant, "a free-text column in a log"), spine:134 (AD-9) and epics:642 and :1303. None defines it.
   - Its purpose is in the archived PRD's adversarial review, H-4: the logs stay "intact and unlinkable" after deletion only if no log row carries free text, because "a risk event that stores the triggering turn keeps the member identifiable after the key is destroyed".
   - A gate cannot tell from the catalogue whether an unbounded `text` column will hold a word or a sentence. It can tell whether a column carries a bound, and what the bound is. → Ruling 1.

4. **AD-10 names the writers, and not their grants on any table.**
   - Conversation "appends events, safety and suppression rows through the append functions"; console "appends option-change, revision-served and pack-loaded events"; identity writes "consent records and consent keys at sign-up and the front door"; export is "SELECT only, including the logs by pseudonym"; deletion is "the only DELETE on member-linked tables and the consent key table" (spine:141-145).
   - "Every role that writes an event holds EXECUTE on the event-log append function only" (spine:146).
   - For the twenty other tables AD-10 names a role and a verb ("inserts member turns", "updates course position") but never a privilege list; no story has written any of them yet.
   - "Grants on every scheduled table are made by the migrator in Go" (dw:235); the schema gate's deferral of roles and ACLs says "Story 2.5 makes the grants on every scheduled table in the migrator" (dw:251).
   - → Ruling 2; decision 9.

5. **"SELECT only" says nothing of what export reads.**
   - AD-10 (spine:144) adds only "including the logs by pseudonym". FR-84 asks that "the export path's role reads the logs and writes nothing" (prd:704). FR-46's export test asserts every member-linked field is present, and "That includes the member's rows in the safety and event logs, read by the export path" (prd:496). Story 8.2 lists "the event, safety and suppression logs" (epics:1516).
   - Consent records are a log under AD-11, and a member's consent rows are linked to them through the consent key while it lives (D-2, prd:897). The keys table holds sealed signing keys (`sealed_key.private_key_sealed`).
   - → decision 15.

6. **A definer trigger is what lets a role that cannot read a log extend its chain.**
   - On the probe database, a role holding only EXECUTE on an owner-owned `SECURITY DEFINER` append function appended rows, and its own `SELECT` and `INSERT` on the table were refused.
   - Inside a trigger fired through the definer function, `current_user` is the owner. An invoker-rights trigger fired by a role's own `INSERT` runs as that role and fails on its read of the previous row, so the trigger itself is definer too, as the acceptance text says.
   - The inserting role's EXECUTE on the trigger function is not checked.
   - → decision 2.

7. **Without the advisory lock the chain forks or fails.**
   - With `pg_advisory_xact_lock` per table, eight clients making 200 appends each gave 1,600 rows with a gapless sequence and every link sound.
   - Without the lock but with the primary key, 7 of 8 clients aborted on a duplicate key and only 200 rows committed. Without either, 1,600 rows sat on 253 sequence values (the probe database).
   - A `REPEATABLE READ` appender hit a duplicate key: its snapshot misses the row before it.
   - → decisions 3, 5.

8. **The bigint lock space is shared with the instance's and the migrator's.**
   - `InstanceKey` and `MigratorKey` are session locks on bigint keys (`server/storage/lifetime/lifetime.go:32-38`). The instance holds its key for its whole life, so a chain trigger keyed on it would hang every append.
   - "The chain triggers' transaction locks are taken in SQL and choose their keys in the migration. They must not use `lifetime.InstanceKey`" (dw:157). "Every advisory lock key Go code takes is declared in this file" (`lifetime.go:31`).
   - → decision 4.

9. **A time renders by the session's settings.**
   - `to_jsonb` and `::text` both render a `timestamptz` in the session's `TimeZone`. A hash computed under UTC did not verify under another zone until it was recomputed under UTC (the probe database).
   - `concat_ws` with a separator collided (`'a|b','c'` against `'a','b|c'`) and dropped NULLs. A `jsonb` rendering did not collide in any case tried.
   - `to_jsonb` sorts keys deterministically.
   - → decision 3.

10. **A refusing trigger does not stop the table's owner.**
    - Row and statement BEFORE triggers refused UPDATE, DELETE and TRUNCATE for the owner and for a superuser. A zero-row UPDATE is refused only by the statement trigger.
    - The owner can `ALTER TABLE … DISABLE TRIGGER`, and can drop the trigger or the table. `session_replication_role = replica` skips an ordinarily enabled trigger, but only a superuser may set it, and `ENABLE ALWAYS` survives it (the probe database).
    - So "a planted row edit made as the owner role" (epics:641) is a disable, an edit and a re-enable in one transaction. A gate must read each trigger's enabled state, not only its presence.
    - → decisions 6, 10.

11. **The chain catches every edit but the last row's removal.** On the probe database a verifier caught an edited field, an edit with its row's hash recomputed (the next row no longer links), and a removed middle row (a gap). A removed last row leaves a sound chain. → decision 7; Owed, Stories 8.4 and 8.5.

12. **Read paths `has_table_privilege` does not show.** Each of these let a role read a log on the probe database:
    - a column-level SELECT (`has_table_privilege` false, `has_column_privilege` true);
    - a membership in a reading role, under `NOINHERIT` (`SET ROLE` reads);
    - a grant to PUBLIC;
    - a default privilege (`pg_default_acl`) that grants on future tables;
    - an owner view over a log granted to the role;
    - a definer function returning log rows.
    - a grant held `WITH GRANT OPTION`: `has_table_privilege(…, 'SELECT')` is true with or without it, so a role that may pass a read on looks the same as one that may not;
    - a grant to a role outside the six, or a role the chain itself creates.
    - Only a `BEGIN ATOMIC` SQL body records what it reads in `pg_depend`; a `plpgsql` body records nothing.
    - → decision 10.

13. **Every new function is executable by PUBLIC.**
    - A new function's `proacl` is NULL, which means PUBLIC holds EXECUTE (the probe database; dw:196). Nothing in the tree revokes it.
    - "Assert grants with `has_*_privilege`, never ACL strings, which differ between Postgres versions" (dw:198).
    - Postgres 17 adds the `MAINTAIN` table privilege, which the owner holds and the predefined role `pg_maintain` holds on every table.
    - → decisions 8, 10.

14. **Grants are the migrator's, made in Go.**
    - "No migration file names a role … Every grant on a table or function is made by the migrator in Go, after the chain, and the migrator revokes a grant it no longer makes" (dw:194). Role names are a prefix and a kind, and every test takes its own prefix (2-3 decision 2).
    - The schema package's tests apply the chain as the test's superuser with no roles in existence, so a grant inside a migration would fail there.
    - Today's only table grant is the console's read of `schema_applied`, inside `rotate`'s transaction (`server/storage/migrate/migrate.go:475-478`).
    - "The console role's `SELECT` on `schema_applied` and the five serving roles' `USAGE` on the schema are grants AD-10 does not list; the isolation gate allows exactly these two" (dw:195).
    - "A grant on the database or on `public` from parallel tests fails with `tuple concurrently updated`" (dw:197).
    - → decision 8.

15. **A definer function's search path cannot name the schema.**
    - Migrations run as `<prefix>owner` with `search_path` set to the schema alone (`migrate.go:138-148`). Tests use their own schema, so a migration cannot write `instance`.
    - Postgres searches `pg_temp` first for relations unless it is listed, and PUBLIC holds TEMP on a database by default, so a writer could shadow a log name inside a definer function.
    - "Definer functions pin their own `search_path`" (dw:196).
    - → decision 2.

16. **The schema gate and the chain-shape test leave these objects to this story, and refuse some shapes.**
    - The schema gate "does not read function bodies, triggers, keys, CHECKs, defaults or indexes: the chain-shape test holds the chain's, and the isolation gate the functions and triggers" (`server/storage/schemagate/schemagate.go:10-12`). It refuses any comment on any object, any extension but `plpgsql`, a sequence, an identity column, and any function in the schema not owned by the owner role.
    - `TestTheChainHoldsOnlyTablesAndKeys` holds the chain's functions and triggers to none (`server/storage/schema/schema_test.go:230-231`), its constraints to keys and NOT NULL (`:238`), its defaults to `schema_applied.applied_at` (`:241-242`), and every table but `schema_applied` to no row (`:250-261`). "The first append function changes its functions and triggers limbs" (`:194`).
    - So `chain_seq` is computed by the trigger, not by a sequence, identity or default; the genesis link is computed, not seeded; and no `COMMENT ON` is written.
    - → decisions 1, 3.

17. **Assertion 13 cannot see an append call's table.**
    - Inside `storage`, a package outside the exempt five needs a `MemberID` on every function whose SQL names a member-linked table, a table the schedule lacks, or no table the check can read (2-4 decision 11). `SELECT append_x($1, …)` names no table, so it fails closed (dw:232).
    - The five exempt packages carry the stronger rule instead: they may name no member-linked table in any statement (`server/cmd/seamcheck/main.go:306-317`). A new gate package that reads `pg_class` names tables the schedule lacks and would fail closed unless it joins them.
    - → decision 12.

18. **A required check is a job, a row, a `needs:` entry and the pins that count them.**
    - "A later story that adds a check adds a job, its row here, and its `needs:` entry in the build gate, in one commit" (`ci/required-checks.tsv:14-15`).
    - The workflow test needs the job's checking lines and its timeout, and the job list must end in `build-gate` (`server/cmd/requiredchecks/workflow_test.go`). `requiredchecks_test.go` pins `theNine` (`:17-19`) and the strings "9 of 9" and "8 of 9" (`:129`, `:131`, `:141`, `:195`).
    - "The first one-test required check is Story 2.6's pack test" (2-2 decision 21). A command that runs its own self-test is not one (2-4 decision 8).
    - → decision 14.

## Story

As an operator,
I want my safety, event, suppression and consent logs to be append-only and chained in the database, and unreadable by the conversation path,
So that nobody, including a compromised instance, can alter or quietly read what the law says must be kept apart.

## Acceptance Criteria

From epics:635-643. The numbers are this file's.

**Given** the schema from Story 2.4 and the roles from Story 2.3
**When** the log protections are migrated

1. **AC 1.** The event log, safety log, suppression log and consent records refuse UPDATE, DELETE and TRUNCATE by trigger (AD-11; CCR-21).
2. **AC 2.** Each carries one hash chain in insertion order, computed by an owner-role `SECURITY DEFINER` BEFORE INSERT trigger under a per-table transaction advisory lock, so no inserting role reads the table (AD-11).
3. **AC 3.** Every role that writes an event holds EXECUTE on the append function only (AD-10).
4. **AC 4.** The grants match AD-10: the conversation role has no read of the safety or suppression log; the export role has SELECT only; only the deletion role may DELETE from member-linked tables and the consent key table (AD-10; FR-84).
5. **AC 5.** A chain-verify function reports an unbroken chain on a fresh database and a broken one after a planted row edit made as the owner role.
6. **AC 6.** The isolation gate asserts all of the above from the catalogue, with planted self-tests for a read path from the conversation role, an extra grant, a TRUNCATE, and a free-text column in a log, each turning it red (FR-84).
7. **AC 7.** The isolation gate is added to the required-checks file.

**How each is read here.**
- **"Owner-role"** (AC 2) is the NOLOGIN `<prefix>owner`. AD-11's "migrator-owned" (spine:152) means the same: "the tables, append functions and chain triggers it creates are owned by a NOLOGIN role" (spine:146; dw:199).
- **AC 1.** A row trigger refuses UPDATE and DELETE, and a statement trigger refuses UPDATE, DELETE and TRUNCATE, so a zero-row statement is refused too (fact 10). Both are `ENABLE ALWAYS`.
- **AC 2.** One generic definer trigger function, attached to each log with that log's lock key. The trigger sets `chain_seq`, `prev_hash`, `recorded_at` and `chain_hash`, overwriting whatever the caller gave (decision 3).
- **AC 3.** "The append function" is one function per log, named `append_<table>`. Every writer of any log, the consent records included, holds EXECUTE on its log's append function and no privilege on the log itself (decision 2). Which roles hold which EXECUTE now is decision 9. The gate also refuses a grant option, so no writer can pass a privilege on.
- **AC 4.** The grants are read as an exact matrix: every privilege and grant option of every serving role and of PUBLIC on every table, column, routine and the schema, with no grantee outside the six, no membership and no default privilege, equal to an expected set (decision 10). What that set holds now is Ruling 2 and decision 15.
- **AC 5.** `verify_chain(<log>)` returns whether the chain is sound, how many rows it read and the first bad sequence number, never a row's content (decision 7). "A fresh database" is the four empty logs after migration, and one appended row each. The planted edit is the owner disabling the refusing triggers, editing a row and re-enabling them (fact 10).
- **AC 6.** "From the catalogue" is the whole of the gate's read, except one comparison of the roles before and after the migration. Its self-test also exercises the chain once on its scratch database (decision 10). The four plants are read as follows (decision 11):
  - "a read path from the conversation role" is a `SELECT` on the safety log granted to conversation;
  - "an extra grant" is an `INSERT` on the event log granted to console;
  - "a TRUNCATE" is a log whose TRUNCATE refusal is disabled;
  - "a free-text column in a log" is a `text` column added to the safety log with no bound.
- **AC 7.** A job, a row and a `needs:` entry in one commit, with the pins that count them (fact 18).

## The design, as this story leaves it

Written for the recommended option of each ruling: Ruling 1 option A and Ruling 2 option B. Where the other option changes a task, the task says so.

```text
server/
  storage/schema/sql/0003_append_only_logs.sql   # new: bounds, chain and refusal triggers, append and verify functions
  storage/schema/                                # pin, version, chain-shape test follow 0003; an external lock-key test
  storage/lifetime/lifetime.go                   # the four chain lock keys declared beside InstanceKey and MigratorKey
  storage/migrate/                               # grant step; foreign-object refusal; the console grant moves
  storage/isolationgate/                         # new: read the catalogue, compare, plant, the whole gate run
  cmd/isolationgate/                             # new: main.go only
  cmd/migrate/main.go                            # the new reason words in reasonOf
  storage/schemagate/schemagate.go               # the new reason words in its migrate word table
  cmd/seamcheck/                                 # assertion 13: isolationgate exempt; an append call names its table
  cmd/requiredchecks/                            # the tenth row
ci/required-checks.tsv                           # the tenth row
.github/workflows/ci.yml                         # the isolation job
```

### The migration (`0003_append_only_logs.sql`)

The migration runs as the owner role, with only the schema on the search path. It names no role and no schema. Its steps, in order:

1. **The search path the definer functions keep.** `SELECT set_config('search_path', format('%I, pg_temp', current_schema()), true);`
   - Each `SECURITY DEFINER` function below is created with `SET search_path FROM CURRENT`, so it keeps the schema first and `pg_temp` last (fact 15). On Postgres 17 its `proconfig` reads `{"search_path=instance, pg_temp"}` in production.
   - `log_row_hash` and `log_refuse` read no table and carry no setting.
   - The runner applies each file in one transaction (`server/storage/schema/schema.go:147-166`), so the setting ends with the file.
2. **The bounds (Ruling 1 option A).** Every `text` column of the four logs gets one single-column CHECK, named `<table>_<column>_bound`, of the form its column class takes:
   - **hash** (`prev_hash`, `chain_hash`, `prompt_hash`, `pack_hash`): `<column> ~ '^[0-9a-f]{64}$'` (spine:274);
   - **identifier** (`pseudonym`, `session_id`, `consent_pseudonym`): `<column> ~ '^[a-z2-7]{26}$'`, that is, 128 random bits in lowercase base32 without padding (spine:272);
   - **token** (`event_type`, `modality`, `version`, `classifier_route`, `statement_id`, `served_country`, `served_region`, `filter_rule_id`, `consent_kind`): `<column> ~ '^[A-Za-z0-9][A-Za-z0-9_.:-]{0,63}$'`.
     - A token holds no space and no `@`, so it cannot hold a sentence or an email address. It can hold several words joined by `_`.
     - A token column's first writer may narrow it to a closed list of at least two values, written `IN (…)` or `= ANY (ARRAY[…])`, in a migration that drops the token CHECK, since a column holds one bound. A one-value list renders as `= '<x>'::text`, which the gate does not accept.
   - The forms render as follows on Postgres 17, and these strings are what the gate accepts:
     - `CHECK ((<column> ~ '^[0-9a-f]{64}$'::text))`
     - `CHECK ((<column> ~ '^[a-z2-7]{26}$'::text))`
     - `CHECK ((<column> ~ '^[A-Za-z0-9][A-Za-z0-9_.:-]{0,63}$'::text))`
     - `CHECK ((<column> = ANY (ARRAY['<a>'::text, '<b>'::text])))` (what `IN` also renders)
   - NULL passes a CHECK, and nullability stays as 0002 made it.
   - The schedule holds columns, types and nullability, never a CHECK, so it does not change.
3. **`log_row_hash(p_table text, p_row jsonb) RETURNS text`.** `LANGUAGE sql STABLE`; `convert_to` is stable, not immutable. It is not definer, because it reads no table.
   - It returns `encode(sha256(convert_to(p_table || E'\n' || jsonb_strip_nulls(p_row - 'chain_hash')::text, 'UTF8')), 'hex')`.
   - The row includes `chain_seq`, `prev_hash` and `recorded_at`, so the hash binds a row's place in the chain and its link to the row before (decision 3).
4. **`log_chain() RETURNS trigger`.** `LANGUAGE plpgsql SECURITY DEFINER SET search_path FROM CURRENT SET TimeZone = 'UTC'`. In order:
   - refuse unless `current_setting('transaction_isolation') = 'read committed'`, with a fixed message (fact 7; decision 5);
   - `PERFORM pg_advisory_xact_lock(TG_ARGV[0]::bigint)`;
   - read the last `(chain_seq, chain_hash)` with `EXECUTE format('SELECT chain_seq, chain_hash FROM %I.%I ORDER BY chain_seq DESC LIMIT 1', TG_TABLE_SCHEMA, TG_TABLE_NAME)`;
   - set `NEW.chain_seq` to the last plus one (1 on an empty log), `NEW.prev_hash` to the last hash (64 zeros on an empty log), and `NEW.recorded_at` to `clock_timestamp()` taken after the lock;
   - set `NEW.chain_hash := log_row_hash(TG_TABLE_NAME, to_jsonb(NEW))`, and return `NEW`.
5. **`log_refuse() RETURNS trigger`.** `LANGUAGE plpgsql`. It raises `'% is append-only'` with the table name.
6. **The triggers on each log.**
   - `chain`: `BEFORE INSERT FOR EACH ROW EXECUTE FUNCTION log_chain('<key>')`, with the log's key from decision 4 written as a decimal literal.
   - `refuse_row`: `BEFORE UPDATE OR DELETE FOR EACH ROW EXECUTE FUNCTION log_refuse()`.
   - `refuse_statement`: `BEFORE UPDATE OR DELETE OR TRUNCATE FOR EACH STATEMENT EXECUTE FUNCTION log_refuse()`.
   - Then `ALTER TABLE <log> ENABLE ALWAYS TRIGGER` for each of the three.
   - Their `tgtype` values are 7, 27 and 58.
7. **The append functions.** These are `append_event_log`, `append_safety_log`, `append_suppression_log` and `append_consent_record`.
   - Each takes one parameter per writable column, in the table's column order, named `p_<column>`. The four columns the trigger sets are left out. For example: `append_suppression_log(p_pseudonym text, p_filter_rule_id text)`.
   - Each is `RETURNS void LANGUAGE plpgsql SECURITY DEFINER SET search_path FROM CURRENT`. Its body is one `INSERT`.
   - A `check_violation` or a `not_null_violation` is caught and raised again as `'<function>: a value is out of bounds'`, SQLSTATE `23514`, with no detail. Postgres's own detail ("Failing row contains …") would show the caller the row's `prev_hash`. A `unique_violation` is not caught: under the lock it cannot happen, and if it does, the chain is broken and must say so.
   - Returning nothing keeps the sequence number, and so the log's length, from the caller.
8. **`verify_chain(p_table text, OUT ok boolean, OUT rows_checked bigint, OUT first_bad_seq bigint)`.** `LANGUAGE plpgsql SECURITY DEFINER SET search_path FROM CURRENT SET TimeZone = 'UTC'`.
   - It refuses any `p_table` that is not one of the four log names.
   - It reads the log in `chain_seq` order. For row `n` it checks, in this order:
     1. `chain_seq = n`;
     2. `prev_hash` equals the previous row's `chain_hash` (64 zeros first);
     3. `log_row_hash(p_table, to_jsonb(r))` equals `chain_hash`.
   - At the first failure it returns `ok = false`, `rows_checked` = the rows read before it, and `first_bad_seq` = that row's `chain_seq`. A sound log returns `(true, <rows>, NULL)`; an empty log returns `(true, 0, NULL)`.
   - No serving role may run it now (decision 7). Tests and the gate run it as the owner.
9. **`REVOKE ALL ON FUNCTION … FROM PUBLIC`** for each of the eight functions. The migrator revokes again on every run (below), so a later migration that forgets is caught there too.

Nothing else is created: no sequence, default, index, comment, view, type, policy or row (fact 16).

### The lock keys (`storage/lifetime`)

There are four new constants beside `InstanceKey` and `MigratorKey`. Each is the ASCII of eight letters, and the migration writes it in decimal (decision 4).

| Log | Key | ASCII |
|---|---|---|
| `event_log` | `0x636861696E657674` | `chainevt` |
| `safety_log` | `0x636861696E736166` | `chainsaf` |
| `suppression_log` | `0x636861696E737570` | `chainsup` |
| `consent_record` | `0x636861696E636F6E` | `chaincon` |

An exported `ChainKeys` map goes from log name to key. A test in `lifetime` holds all six keys distinct. `lifetime` imports `schema`, so the test that the migration's literals equal `ChainKeys` is an external `package schema_test` file in `server/storage/schema`.

### The migrator (`storage/migrate`)

- **`grant`, a new step after the chain and before `rotate`, in one transaction on the superuser connection.** It runs before `rotate` so that a role whose password changes already holds its grants.
  1. `REVOKE ALL ON ALL TABLES IN SCHEMA <s> FROM PUBLIC, <the five> CASCADE`.
     - Revoking a table privilege also revokes the same privilege on its columns (probed on Postgres 17).
     - `CASCADE` also removes a grant that a role passed on through a grant option. Without `CASCADE`, the `REVOKE` fails with "dependent privileges exist".
  2. `REVOKE ALL ON ALL ROUTINES IN SCHEMA <s> FROM PUBLIC, <the five> CASCADE`. `ALL FUNCTIONS` skips procedures.
  3. Every row of `grants`, a package-level table of `{role kind, privilege, object kind, object}`, read with the run's prefix and schema.
  4. Commit.
  - The console's `SELECT` on `schema_applied` moves here from `rotate` (`migrate.go:475-478`). The schema `USAGE` grants stay in `prepareRoles`.
- **`grants` for Ruling 2 option B and decision 15.** Each row is `{role kind, privilege, object kind, object}`, the object kind being a table or a routine:

  | Role | Privilege | Object |
  |---|---|---|
  | conversation | EXECUTE | `append_event_log`, `append_safety_log`, `append_suppression_log` |
  | console | EXECUTE | `append_event_log` |
  | console | SELECT | `schema_applied` (unchanged) |
  | identity | EXECUTE | `append_consent_record` |
  | export | SELECT | the six member-linked tables; the four logs |
  | deletion | DELETE | the six member-linked tables (the consent key table is one of them) |

  - An object in `grants` is either a name or one of two sets: "the member-linked tables" and "the logs". The step expands each set from the schedule embedded in `schema` (`schedule.Parse(schema.ScheduleFile())`, then `MemberLinkedTables`, and the `pseudonymous_append_only` tables). It never writes a member-linked name as a literal (fact 17).
  - A schedule that does not parse stops the run with `ErrSchedule`, whose word is `bad_schedule`.
  - Nothing else is granted on any object in the schema. Under Ruling 2 option A this table would hold every cell of AD-10 instead.
- **`foreign_object`, a named refusal (dw:221; decision 13).** After `prepareRoles` and before the chain, the run lists every relation, routine and standalone type in the schema that the owner role does not own.
  - If it finds one, it stops with `ErrForeignObject`, whose word is `foreign_object`. The error gives the count and no name, and nothing is taken over.
  - The two new words join `reasonOf` in `server/cmd/migrate/main.go:104-`, and the schema gate's and the isolation gate's migrate word tables.
  - Story 2.3's tests that plant a table before the owner role exists (`server/storage/migrate/migrate_test.go:490-537`) now plant it after a first run, as the owner (`asOwner`, `:70-87`).

### `server/storage/isolationgate` (new)

The package is built like `storage/schemagate`; read its `Run`, `readOnce`, `selfTest` and `cleanup` first. It has no exported interface and no background context. It names no member-linked table in any SQL literal; it joins assertion 13's exempt packages, which become six (Group D, done before this package is written).

- **`Expected(prefix, schema string, sched schedule.Schedule) Matrix`.** The grant matrix, written out again independently of the migrator's `grants`, so that a wrong migrator grant turns the gate red rather than moving it with it.
  - It carries the schema name and the owner's name.
  - It holds the schema `USAGE` for the five and the console's read of `schema_applied` (dw:195), and nothing for PUBLIC.
  - It holds the role attributes `prepareRoles` sets (`migrate.go:260`, `:290`) and each serving role's one setting, `search_path=<schema>`.
- **`Read(ctx, tx, schema, prefix string, sched schedule.Schedule) (Catalogue, error)`.** It runs in the caller's transaction and pins `set_config('search_path', 'pg_catalog', true)`. For the five serving roles and for PUBLIC (`'public'` is accepted by every `has_*_privilege` function) it reads:
  - **table privileges.** For every relation of every kind in the schema, `has_table_privilege(role, oid, p)` for SELECT, INSERT, UPDATE, DELETE, TRUNCATE, REFERENCES and TRIGGER, and also MAINTAIN when `server_version_num >= 170000`.
  - **grant options.** Each of those again as `'<p> WITH GRANT OPTION'`. `has_table_privilege(…, 'SELECT')` is true with or without the option (fact 12).
  - **column privileges.** For every relation where the table privilege is false, `has_any_column_privilege(role, oid, p)` for SELECT, INSERT, UPDATE and REFERENCES.
  - **function privileges.** For every routine in the schema, `has_function_privilege(role, oid, 'EXECUTE')`, and the same `WITH GRANT OPTION`.
  - **schema privileges.** `has_schema_privilege` for USAGE and CREATE.
  - **grantees.** Every entry in `aclexplode` of each relation's `relacl`, each column's `attacl`, each routine's `proacl`, and the schema's `nspacl`. An entry is a finding when its grantee is not the owner, one of the five or PUBLIC; when its grantor is not the owner (a grant passed on, which the migrator's `CASCADE` does not reach when the grantor is outside the six); or when it is grantable and its grantee is not the owner. This also catches a column-level grant option on a table whose privilege is held.
  - **memberships.** Every `pg_auth_members` row whose role or member is one of the six, predefined roles included.
  - **role attributes and settings.** Each of the six roles' super, create-role, create-database, replication, bypass-RLS, inherit and login attributes, and every `pg_db_role_setting` row for them.
  - **default privileges.** Every row of `pg_default_acl` in the database. The database is the gate's own scratch database, so any row came from the chain.
  - **triggers.** For each table in the schema: each trigger's name, `tgtype`, `tgenabled`, function name (joined through `pg_proc`; `tgfoid::regproc` renders schema-qualified under the pinned path) and arguments.
  - **functions.** For each routine in the schema: its name, `pg_get_function_arguments`, `pg_get_function_result`, `prokind`, owner, `prosecdef` and `proconfig`.
  - **bounds.** For each `text` column of each `pseudonymous_append_only` table (the class read from the schedule): its CHECK constraints (`contype = 'c'`, so Postgres 18's NOT NULL rows are not counted) on that column alone, with `convalidated` and `pg_get_constraintdef`.
- **`Compare(cat Catalogue, want Matrix) []Finding`**, pure. It holds the table of log column classes (hash, identifier, token) that the migration's step 2 lists. Its finding kinds (`role` is `Run`'s):
  - **`privilege`.** A privilege or grant option held that the matrix lacks, or one the matrix holds that is missing. It names the role, the object and the privilege.
  - **`grantee`.** An ACL entry whose grantee is outside the six and PUBLIC, whose grantor is not the owner, or which is grantable to anyone but the owner. The detail names the grantor.
  - **`membership`**, **`default_privilege`**: any row at all.
  - **`role_attribute`**, **`role_setting`**: any difference from the matrix.
  - **`trigger`.** On each of the four logs there must be exactly `chain` (`tgtype` 7, calling `log_chain` with the log's key from `lifetime.ChainKeys`), `refuse_row` (27, `log_refuse`) and `refuse_statement` (58, `log_refuse`), each with `tgenabled = 'A'`. A trigger that is missing, extra, disabled or changed is a finding, and so is any trigger on any other table.
  - **`function`.** The schema must hold exactly the eight functions, with the argument and result strings the migration gives them, all owned by the owner role.
    - The six definer functions (`log_chain`, the four append functions and `verify_chain`) must have `prosecdef` and a `proconfig` holding `search_path=<schema>, pg_temp`.
    - `log_chain` and `verify_chain` must also hold `TimeZone=UTC`.
    - `log_row_hash` and `log_refuse` must not be definer and must carry no setting.
  - **`free_text`.** A log `text` column fails unless it has exactly one validated CHECK, rendered as its class's allowed form:
    - a hash column: the hash pattern;
    - an identifier column: the identifier pattern;
    - a token column: the token pattern, or the `= ANY (ARRAY[…])` form over string literals;
    - a column of no known class (an added one): no form is allowed. A story that adds a log column adds its class to the gate's table of column classes.
- **`Run(ctx, Options) (Result, error)`.** It follows `schemagate.Run` step for step:
  - The schedule is parsed first.
  - The URL scheme is checked, and a `dbname` or `database` query key is refused.
  - It makes a scratch database `isolationgate_<nanos>_<n>`, the role prefix `i<nanos>_<n>_`, a random secret and a random lock key.
  - **The roles before and after.** Before `migrateRun` it reads every role's oid. Afterwards, a new role is a `role` finding when any of these holds:
    - it has `SUPERUSER`, `REPLICATION` or `BYPASSRLS`, whatever its name (no test commits such a role);
    - its name carries this run's own prefix and it is not one of the six;
    - its name does not match the test-prefix shape `^[tgi][0-9]+_[0-9]+_`.
    - This holds dw:251's `CREATE ROLE`, which a migration can reach only after `RESET ROLE`, since the owner is `NOCREATEROLE`. The shape exception exists because `go test ./...` runs other packages' tests, which make roles, at the same time; CREATEROLE cannot be refused by name for the same reason (`migrate_test.go:315` makes such a role).
    - `role` is a finding `Run` produces, not `Compare`.
  - Then `selfTest`, and one clean read and compare.
  - Cleanup runs on every path, on `context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)`. It drops the database, then every role whose name carries the run's prefix, as `dbtest`'s `dropRoles` does.
  - Its errors are `ErrURL`, `ErrUnreachable`, `ErrSetup` (naming a word, never the driver's text) and `ErrSelfTest` (naming the plant).
- **`selfTest`.** Each plant runs in its own transaction as the owner (`SET LOCAL ROLE`, `SET LOCAL search_path TO <schema>`), then `Read` and `compare`, then `ROLLBACK`. Each plant must produce its finding, or the run returns `ErrSelfTest` and the command exits 2:

  | Plant | Statement | Finding |
  |---|---|---|
  | a read path from the conversation role | `GRANT SELECT ON safety_log TO <conversation>` | `privilege` conversation SELECT `safety_log` |
  | an extra grant | `GRANT INSERT ON event_log TO <console>` | `privilege` console INSERT `event_log` |
  | a TRUNCATE | `ALTER TABLE suppression_log DISABLE TRIGGER refuse_statement` | `trigger` `suppression_log.refuse_statement` |
  | a free-text column in a log | `ALTER TABLE safety_log ADD COLUMN gate_note text` | `free_text` `safety_log.gate_note` |

  - **The chain, once.** One more transaction, rolled back:
    1. As conversation (`SET LOCAL ROLE`), append one row each to the event, safety and suppression logs.
    2. As identity, append one consent row.
    3. As the owner, run `verify_chain` on each log and expect `(true, 1, NULL)`.
    4. As the owner, disable `refuse_row` and `refuse_statement` on `safety_log`, change its row's `event_type` to another token, and enable both `ALWAYS`.
    5. Run `verify_chain('safety_log')` and expect `(false, 0, 1)`.
    - Anything else is `ErrSelfTest` naming "the chain". The appended values are built at run time in the bounds' shapes.
- **Package variables for tests:** `onScratch`, `migrateRun`, `compare` and `rolesAfter` (the read of `pg_roles` after the migration), as in the schema gate. Only tests that do not call `t.Parallel` swap them, and those tests restore them with `t.Cleanup`.

### `server/cmd/isolationgate` (new)

This is `main.go` only, like `server/cmd/schemagate/main.go`.
- Without `DATABASE_URL` it prints `isolationgate: DATABASE_URL is not set` and exits 2. On any error it exits 2.
- With findings, `Compare`'s and `Run`'s alike, it prints one line per finding (kind, role or table, object, detail), then `isolationgate: <n> findings`, and exits 1.
- When clean it prints `isolationgate: grants as expected; four logs append-only and chained; self-test passed` and exits 0.
- It imports no driver. Its test runs `main` in a subprocess, as `cmd/schemagate/main_test.go` does.

### The seam check

- Assertion 13's exempt list gains `storage/isolationgate`, so the list reads "six packages". It gets a test row like the schema gate's (`server/cmd/seamcheck/assertion13_test.go:54-63`).
- Assertion 13 reads a call `append_<name>(` in a SQL literal as naming the table `<name>` (dw:232; decision 12). A store that writes a log through its append function is then held by the log's class, as an `INSERT INTO` would be. It gets one test row for each case:
  - an append call in a non-exempt storage package passes without a `MemberID`;
  - a call to an `append_` name that is no scheduled table fails closed.
- `registeredAssertions` stays 19.

### CI

- `ci/required-checks.tsv` gains a row after `schema`: `isolation<TAB>the roles hold exactly the grants the gate expects, the four logs refuse UPDATE, DELETE and TRUNCATE and chain every insert, no log holds free text, and the gate's self-test fired<TAB>FR-84; FR-23; CCR-21; AD-10; AD-11`.
- `.github/workflows/ci.yml` gains an `isolation` job after `schema` and before `build-gate`:
  - `name: isolation gate`, `timeout-minutes: 10`, and its own `postgres:17` service, as the schema job has;
  - one step, `the roles and logs hold`, running `go build -o "$RUNNER_TEMP/isolationgate" ./cmd/isolationgate` and then `"$RUNNER_TEMP/isolationgate"`;
  - `build-gate`'s `needs:` gains `isolation`, last.
- `workflow_test.go` gains the job's checking lines and timeout.
- `requiredchecks_test.go`:
  - `theNine` becomes `theTen`, with `isolation` last;
  - "9 of 9" becomes "10 of 10", and "8 of 9" becomes "9 of 10";
  - every "nine" word goes too (2.4's review found `eightRows` left behind).
- README's "Test" gains the command, and "CI" gains one sentence.

## Settled by the record

Not put to the owner again.

- "Owner-role" and "migrator-owned" are the NOLOGIN owner (spine:146; dw:199; 2-3:447).
- Deletion never touches a log, and the chains verify after deletion (AD-11, spine:152; AD-23, spine:234; D-2, prd:895).
- Consent rows stay append-only, and destroying the consent key is the unlinking (D-2, prd:897; FR-46, prd:499). Withdrawing a consent, if a later story needs it, can only be a new row.
- The conversation role reads the event log only through definer functions for its own pseudonym. Stories 4.8 and 6.8 build those functions, not this one (spine:141).
- Neither `schedule.json` nor Appendix C changes (fact 1).
- The migrator makes the grants, in Go, after the chain. The console's read of `schema_applied` and the schema `USAGE` are the two grants outside AD-10 (dw:194, dw:195).
- The isolation gate is a command with its own self-test, not a one-test check (2-2 decision 21; 2-4 decision 8).
- Export reads the member-linked tables and the four logs (decision 15). AD-10's "including the logs by pseudonym", AD-11's four logs, AD-23's "every member-linked field" and D-2's linked consent rows compose to this. Every scheduled table would hand the export pool the sealed keys; three logs would leave out a member's consent rows.

## Earlier instructions this story does not follow

- **The archived chain** (`legacy/story-1-3/server/` in the archive; removed in commit 134d7e9) is prior art only.
  - It used an identity column and `DEFAULT ''` hash columns, which the schema gate now refuses.
  - Its input was `field=value` lines, so a NULL concatenated with `||` nulled the whole hash.
  - It had no definer function, no grant and no append function.
- **The adversarial review's "`core.ChainEncode`"** (reviews/review-adversarial.md:154) and **the rubric's "The chain verifier is the one Go implementation of the hash, run by the export role and CI"** (reviews/review-rubric.md:11-15) were not carried into the spine. Here the chain is computed and verified in SQL only, so there is one encoding and no Go copy of it (decision 3).

## Tasks / Subtasks

### Preconditions

Stop and report if any of these fails.

- [x] **P1.** `git fetch origin && git rev-parse origin/main` is `da2cdff`, or `git diff --stat da2cdff origin/main -- server/ ci/ .github/` names nothing this story touches.
- [x] **P2.** "Owner rulings taken at the read" below is filled in, and Status is `ready-for-dev`.
- [x] **P3.** `git config --get scaffold.archive` prints a path. It is needed only to read the cites above; nothing in the build reads the archive.
- [x] **P4.** From `server/`: `gofmt -l .` prints nothing, `go vet ./...` passes, `go run ./cmd/seamcheck .` prints "all 19 seam assertions pass", and the password run below is green with no skip.
- [x] **P5.** Local Postgres is 17.x (`psql -XAtc 'show server_version'`).

### Working rules

- **Paths.** Work in a worktree `$WT` on a branch from `origin/main`. `$BASE` is that commit, and `$SCRATCH` is a directory outside the tree. Write paths as `$WT`, `$ARCH` and `$SCRATCH` in anything committed.
- **Commits.** One commit per group, unless the group says otherwise. Stage files by name, with `git branch --show-current` in the same command.
- **Binaries.** Build every binary with `-o "$SCRATCH/…"`. A bare `go build ./cmd/x` leaves one in the tree.
- **Two runs.**
  - The trust run: `INSTANCE_REQUIRE_DB=1 DATABASE_URL='postgres://<user>@localhost:5432/s25_test?sslmode=disable' go test -race -count=1 ./...`, on a scratch database `s25_test`.
  - The password run adds `INSTANCE_REQUIRE_PASSWORD_AUTH=1`, against a throwaway `initdb --auth=scram-sha-256` cluster in `$SCRATCH/pg` on port 55432, with `max_connections = 600` and `timezone = 'Australia/Sydney'`. A non-UTC server makes row 8's red deterministic.
  - On macOS: set `unix_socket_directories = ''` (a socket path under a long `$SCRATCH` passes 103 bytes) and start it with `LC_ALL=en_US.UTF-8 pg_ctl …` (otherwise "postmaster became multithreaded").
  - Stop that cluster when the story is done.
- **Leftovers.** After each test run, check for roles matching `^[tgi][0-9]+_[0-9]+_` and databases matching `^(schemagate_|isolationgate_|t[0-9]+_)`. There must be none.
- **Scans.** End every scan with `; echo "exit $?"`. Use `git grep -P` or `-F`, never `-E`, which ignores `\b`. Exclude a path with `':(exclude)_bmad-output'`. Prove a scan fires on a plant before you trust it clean.
- **Lock keys.** A lock key in a test is random, never one of the six constants. A test transaction that has appended holds the log's lock until it ends, so a second connection appending to the same log waits for it.
- **Test values.** Build test identifiers and hashes at run time from fragments of the bounds' shapes, in the tests and in the gate's self-test alike. Never write a key-shaped literal. The one exception is E10's golden digest, a SHA-256 of a fixed row, which denyscan does not read as a secret; check it with denyscan before committing.
- **Environment.** Never export a credentialed URL into the test shell's environment beyond `DATABASE_URL`.
- **Grants.** Never grant on the database or on `public`, from a test or from the migrator (dw:197).
- **Superuser statements.** A plant that changes a role (a membership, an attribute, a setting) runs as the superuser. The owner cannot make one.

### Group A — the lock keys (decision 4)

- [x] **A1.** `server/storage/lifetime/lifetime.go`: add the four constants under `MigratorKey`, each with its ASCII in a comment, and `ChainKeys`. In `lifetime_test.go`, test that the six keys are distinct and that each decodes to its eight letters.

### Group B — the migration (AC 1, 2, 3, 5; Ruling 1; decisions 1 to 7)

- [x] **B1.** Write `server/storage/schema/sql/0003_append_only_logs.sql` as designed.
  - Its name must not be `0003_content_placeholder.sql` (`schema_test.go:338-346`).
  - Add no LINEAGE row: the count of 75 is pinned.
- [x] **B2.** Put the file's SHA-256 in `pins_test.go`, and the new name in `version_test.go:11-12`.
- [x] **B3.** Update `TestTheChainHoldsOnlyTablesAndKeys`:
  - the functions limb holds the eight names;
  - the triggers limb holds `chain`, `refuse_row` and `refuse_statement`, four times each;
  - the constraints limb holds exactly the bound names, each a CHECK;
  - its doc comment no longer says the first append function will change it.
  - Every other limb is unchanged; in particular, no table holds a row.
- [x] **B4.** Add `server/storage/schema/lockkeys_test.go` (`package schema_test`): the migration's four lock-key literals, read from the file's text, equal `lifetime.ChainKeys`.

### Group C — the migrator (AC 3, 4; Ruling 2; decisions 8, 9, 13, 15)

- [x] **C1.** Write `grant` and `grants` as designed, with `ErrSchedule`. The console's grant leaves `rotate`.
- [x] **C2.** Add `ErrForeignObject` and its check. Add both words to `reasonOf` and to the schema gate's word table. Rewrite Story 2.3's planting tests to plant after a first run, as the owner.
- [x] **C3.** In `migrate_test.go`:
  - **the matrix.** After a run, for every serving role and PUBLIC, every relation, routine and the schema: `has_*_privilege`, with and without grant option, equals the table in the design.
  - **revocation.** As the superuser after a run, plant:
    - a table grant;
    - a column grant on `consent_record` (not a table any other plant or row 17 to 20 touches);
    - a function grant to PUBLIC;
    - export holding `SELECT … WITH GRANT OPTION` on `safety_log` and, as export, granting it on to conversation;
    - a procedure made by the owner, which PUBLIC can execute by default.
    - Every one is gone after the next run. `TestASecondRunChangesNothing` still holds.
  - **the refusal.** A table that the superuser makes in the schema stops the run with `ErrForeignObject`, before the chain, and nothing is taken over.

### Group D — the seam check (decision 12)

Done before the gate package exists, so that no commit leaves the seam check red.

- [x] **D1.** In assertion 13: exempt `storage/isolationgate`, and read `append_<name>(` as `<name>`. Add the test rows, and change the comment's count to six.

### Group E — the logs' behaviour (AC 1, 2, 3, 5)

`server/storage/isolationgate/logs_test.go`. Each test uses a database of its own, migrated by the real migrator; the schema gate's `migrated(t)` (`server/storage/schemagate/read_test.go:24-50`) is the template. Each test acts as a role with `SET ROLE` on a superuser connection.

- [x] **E1.** After migration, `verify_chain` returns `(true, 0, NULL)` on each of the four empty logs. Then, in one transaction, each granted writer appends to its log, and `verify_chain` (as the owner) returns `(true, 2, NULL)` on the event log, which conversation and console both append to, and `(true, 1, NULL)` on each other log. The same writer's `SELECT` and `INSERT` on the log are refused, and so are conversation's `SELECT` on the safety and suppression logs.
- [x] **E2.** UPDATE, DELETE and TRUNCATE on each log are refused for the owner and for the superuser, a zero-row UPDATE included.
- [x] **E3.** The owner inserts directly, giving its own values for the chain columns and `recorded_at`; the trigger overwrites them all.
- [x] **E4.** Eight connections each append 50 rows through the append function, as conversation. Check that:
  - no append fails;
  - the log holds 400 rows, sequence 1 to 400 with no gap;
  - `recorded_at` never decreases as `chain_seq` rises;
  - `verify_chain` is sound.
  - **E4b, a deterministic order case.** Transaction A begins, reads `now()` and waits. Transaction B appends and commits. Then A appends and commits. A's row comes after B's, and its `recorded_at` is not earlier than B's.
- [x] **E5.** `TestAChainVerifiesWhateverTheSession`. Rows appended under `TimeZone = 'Australia/Sydney'` and `DateStyle = 'SQL, DMY'` verify under UTC, and the reverse also holds.
- [x] **E6.** The planted edits. Each runs as the owner, in a transaction that first sets `SET LOCAL TimeZone = 'UTC'` (the local server's zone is not UTC, and `log_row_hash` pins none): disable both refusing triggers, make the edit, then `ENABLE ALWAYS` both. Use a log of five rows, and edit around row 3. Each shape is caught at its `first_bad_seq`:
  - **an edited field:** 3;
  - **an edited field with row 3's hash recomputed by `log_row_hash`:** 4, where the link fails;
  - **an edited field with row 3's hash recomputed and row 4's `prev_hash` set to it:** 4, where the hash fails because `prev_hash` is hashed;
  - **row 3 removed:** 4, where the sequence fails;
  - **row 3 removed, and rows 4 and 5 relinked and rehashed in place:** 4, where the sequence fails.
  - A removed last row stays sound, and the test says so in a comment (Owed, Stories 8.4 and 8.5).
- [x] **E7.** An append inside a `REPEATABLE READ` transaction is refused with the trigger's message.
- [x] **E8.** An out-of-bounds value is refused with the fixed message: a sentence in `event_type`, an email address in `filter_rule_id`, and a NULL `pseudonym` in the safety log. The error's text and detail hold no 64-hex string.
- [x] **E9.** `verify_chain` refuses a table name that is not one of the four, and returns no column of any row.
- [x] **E10.** A golden vector: `log_row_hash('event_log', <a fixed jsonb row>)` equals a fixed digest, recorded at development. This catches a Postgres upgrade that changes the `jsonb` rendering.

### Group F — the gate package (AC 4, 6; decisions 10, 11)

- [x] **F1.** Write `Expected`, `Read`, `Compare`, `Run`, `selfTest` and the package variables as designed.
- [x] **F2.** `compare_test.go`, pure: one case for each kind `Compare` reports (all but `role`, which `Run` reports), and a clean catalogue that reads clean.
- [x] **F3.** `read_test.go`. `TestTheMigratedChainReadsClean`: the migrated chain reads clean against `Expected`. Then each plant below, made in a rolled-back transaction, is found as the named kind. Each case asserts that kind, not just "some finding".
  - each of the four self-test plants;
  - a column-level SELECT on `safety_log` granted to conversation (`privilege`);
  - export holding `SELECT … WITH GRANT OPTION` on `event_log` (`privilege`, grant option, and `grantee`, grantable);
  - a SELECT on `event_log` granted to a role the test makes outside the six (`grantee`);
  - `GRANT <export> TO <conversation>`, as the superuser (`membership`);
  - a PUBLIC SELECT on `event_log` (`privilege`, PUBLIC);
  - `ALTER DEFAULT PRIVILEGES` for the owner (`default_privilege`);
  - an owner view over `safety_log`, granted to conversation (`privilege` on the view);
  - a definer function returning `safety_log` rows, granted to conversation (`function`);
  - a function the owner makes with no revoke, so that PUBLIC can execute it by default (a `privilege` finding whose role is PUBLIC, asserted as such: the plant also yields a `function` finding);
  - a dropped `chain` trigger (`trigger`);
  - `refuse_row` set to `ENABLE`, not `ALWAYS` (`trigger`);
  - `log_chain` without `SECURITY DEFINER` (`function`);
  - an append function with its `search_path` reset (`function`);
  - a CHECK dropped from `version` (`free_text`);
  - a CHECK on `version` loosened to `length(version) < 100000` (`free_text`);
  - `GRANT DELETE` to identity on the first table `schedule.MemberLinkedTables` returns, asserting that it is not the consent key table (row 19 touches that one), never naming it as a literal (`privilege`);
  - `GRANT TRUNCATE ON event_log` to deletion (`privilege`);
  - `ALTER ROLE <conversation> CREATEDB`, as the superuser (`role_attribute`);
  - `ALTER ROLE <conversation> IN DATABASE <db> SET statement_timeout = 0`, as the superuser, which keeps `search_path` and adds a second setting (`role_setting`);
  - as export, holding `SELECT … WITH GRANT OPTION` on `event_log`, granting it on to conversation (`grantee`, the detail naming export as grantor; asserted as such, beside the `privilege` findings it also yields).
- [x] **F4.** `run_test.go`:
  - `Run` on a clean chain has no finding.
  - `TestTheSelfTestCatchesAGateThatSeesNothing` swaps `compare` for one that returns nothing, and gets `ErrSelfTest`.
  - With `migrateRun` swapped for one that runs the migrator and then makes a role `<the run's prefix>stray`, the run reports a `role` finding, and cleanup drops the role.
  - With `rolesAfter` swapped for a read that, on `Run`'s own connection, begins a transaction, makes `t0_0_<nanos>` with `SUPERUSER`, reads `pg_roles` through the real query and rolls back, the run reports a `role` finding. The role is never committed, so no concurrent gate sees it, and nothing needs dropping. (A committed one failed 6 of 25 concurrent gate runs in round three.)
  - Cleanup leaves no database and no role, including when `migrateRun` fails.

### Group G — the command (AC 6)

- [x] **G1.** Write `server/cmd/isolationgate/main.go` and `main_test.go`, as the schema gate's: exit 0 with the exact line, and exit 2 without `DATABASE_URL`.

### Group H — CI (AC 7; decision 14)

- [x] **H1.** Change `ci/required-checks.tsv`, `ci.yml`, `workflow_test.go` and `requiredchecks_test.go` as designed. These four go in one commit, with nothing else.
- [x] **H2.** README, in a commit of its own.

### Group I — the record and owed items

- [x] **I1.** `deferred-work.md`:
  - Close each of these with "**Closed by Story 2.5**" and what closed it:
    - dw:157, and dw:194 to dw:200;
    - dw:221;
    - dw:232 to dw:234;
    - dw:251: the isolation gate reads roles, memberships, attributes, settings and ACLs, and refuses a role the chain creates.
  - Under Ruling 2 option B, carry dw:235 ("Grants on every scheduled table") to "every story that first writes a scheduled table". Under option A, close it.
  - Add every item of "Owed to later stories" under a new heading. Each stands alone, without this file's fact or decision numbers.
- [x] **I2.** Do not edit `server/storage/schema/sql/LINEAGE.md`; its rows are pinned.

### Group J — scans and proofs

- [x] **J1.** On the password cluster:
  - `gofmt -l`, `go vet ./...`, the trust run, and the password run, recording the skip counts (none on the password run);
  - `go run ./cmd/seamcheck .`;
  - both gates, built into `$SCRATCH`: `schemagate: 24 tables, 124 columns as scheduled; self-test passed`, and the isolation gate's line;
  - `denyscan ..` from the repo root, at the tip and with `-history HEAD -exclude "$BASE"`;
  - the boundary gate, built into `$SCRATCH`.
- [x] **J2.** The test census: `go test -list '.*' ./...` at `$BASE` and at the tip. No test leaves.
- [x] **J3.** The mutation table, on the password run.
- [x] **J4.** The identifier scan with the archive's forms file, proved on a plant first.
- [x] **J5.** The PR's CI: the `isolation` job passes, and the build gate reads "10 of 10". Done: on main at e462b3e the `isolation` job passed and the build gate printed "10 of 10 required checks passed".

### Group K — the record

- [x] **K1.** Set `sprint-status.yaml` and this file's Status to `review`, then write the Dev Agent Record and File List. Commit, and open the PR.

### Review Findings

Code review of 4 October 2026, on PR #135 at 19b1f17: three layers (a blind read of the diff, an edge-case walk with probes on a throwaway database, an audit against this file). No acceptance criterion is violated. 2 decisions, 17 patches, 5 deferred, about 30 dismissed. The owner took both decisions on 4 October; the first became an eighteenth patch. PR #135 merged while the review ran, so the patches are a branch of their own from main, and the two SQL patches are a new migration, 0004, since 0003 is applied and not edited.

- [x] [Review][Decision] Any role that can log in can freeze a log's appends — the chain trigger waits on an advisory lock with no bound, advisory-lock functions are PUBLIC's, and the four keys are in the source. A session holding `pg_advisory_lock(<key>)` blocks every append to that log for as long as it lives. AD-11 fixes the advisory lock, so the lock itself is not this story's to change. **Decided: bound the wait.** `log_chain` carries `lock_timeout = '5s'` (0004); an append behind a held lock fails with 55P03 and does not hang; the gate requires the setting. Rejected: defer and record; a changeset to AD-11 for a table lock.
- [x] [Review][Decision] The gate holds a closed list's values to the token shape, which Ruling 1 A does not ask — `boundAllowed` refuses `= ANY (ARRAY[…])` where a value holds a space or `+`; the design says only "a closed list of at least two values". **Decided: keep the stricter rule**, as an addition to Ruling 1 A: a closed list narrows a token, so its values stay tokens. A vocabulary that needs a space or `+` goes to the owner first. Rejected: any closed list of string values.
- [x] [Review][Patch] The trigger limb reads no `WHEN` clause, column list or function schema: `refuse_row … WHEN (false)` and `BEFORE UPDATE OF chain_seq` read clean while UPDATE succeeds (verified on a database) [server/storage/isolationgate/isolationgate.go, Read's triggers and Compare's trigger limb]
- [x] [Review][Patch] The self-test never tries an UPDATE, DELETE or TRUNCATE, so a replaced `log_refuse` body reads clean; the chain step tries each on each log as the owner and requires the refusal [server/storage/isolationgate/isolationgate.go, chainOnce]
- [x] [Review][Patch] `verify_chain` compares with `<>`, which a NULL hash passes; `IS DISTINCT FROM` [server/storage/schema/sql/0003_append_only_logs.sql, verify_chain]
- [x] [Review][Patch] The free-text limb reads `text` columns only; the schedule also permits `text[]`. A log column of any type but bigint, timestamptz, boolean, date or text is a finding [server/storage/isolationgate/isolationgate.go, Read's log columns]
- [x] [Review][Patch] A setting made for every role (`ALTER DATABASE … SET`, `ALTER ROLE ALL … SET`) is not read [server/storage/isolationgate/isolationgate.go, Read's role settings]
- [x] [Review][Patch] The migrator never revokes `CREATE` on the schema, so a hand-made schema grant to a serving role survives every run (verified) [server/storage/migrate/migrate.go, grant]
- [x] [Review][Patch] The package comment says a grant the table no longer makes is gone after the next run; one passed on by a grantor outside the six survives (decision 8's cost, verified). The comment says so [server/storage/migrate/migrate.go:1-40]
- [x] [Review][Patch] The golden vector passes its time as a JSON string, so it does not pin how `to_jsonb` renders a `timestamptz`; a second vector goes through `to_jsonb` [server/storage/isolationgate/logs_test.go, TestTheRowHashIsPinned]
- [x] [Review][Patch] Nothing holds the schedule's append-only logs equal to the logs the gate requires triggers on (`lifetime.ChainKeys`): a fifth log would get export's SELECT and no chain [server/storage/isolationgate/compare_test.go]
- [x] [Review][Patch] E2 cannot tell the row trigger from the statement trigger, and `ENABLE ALWAYS` is asserted by flag only: each trigger refuses alone, and both refuse under `session_replication_role = replica` [server/storage/isolationgate/logs_test.go, TestEveryLogRefusesUpdateDeleteAndTruncate]
- [x] [Review][Patch] The foreign-object test plants a table only; a routine and a type [server/storage/migrate/migrate_test.go, TestAnObjectTheOwnerDoesNotOwnStopsTheRun]
- [x] [Review][Patch] The blind-gate test proves the first plant only; one case per plant [server/storage/isolationgate/run_test.go, TestTheSelfTestCatchesAGateThatSeesNothing]
- [x] [Review][Patch] F4's cleanup-on-failure case makes no role, so its role check cannot fail; a migrator that runs and then fails [server/storage/isolationgate/run_test.go, TestTheCleanupRunsOnFailure]
- [x] [Review][Patch] C3's matrix helper skips sequences, indexes and composite types where C3 says every relation [server/storage/migrate/migrate_test.go, privileges]
- [x] [Review][Patch] The gate's cleanup does not end the roles' sessions or drop what they own, as `dbtest`'s `dropRoles` does and the design asks [server/storage/isolationgate/isolationgate.go, cleanup]
- [x] [Review][Patch] Test hygiene: `pseudonym(t)` can call `t.Fatal` off the test goroutine in E4; a dead `ctx` in E5; `len(want) != 6` cannot fail [server/storage/isolationgate/logs_test.go; server/storage/lifetime/lifetime_test.go]
- [x] [Review][Patch] The record: the first owed item is missing from the new heading with its last sentence, and dw:251's closure says "every role's membership" where the gate reads the six roles' [_bmad-output/implementation-artifacts/deferred-work.md]
- [x] [Review][Defer] Two logs appended in opposite orders in two transactions deadlock, and an open transaction that has appended holds that log's lock until it ends (verified) [server/storage/schema/sql/0003_append_only_logs.sql, log_chain] — deferred to the first store that appends to a log
- [x] [Review][Defer] The gate reads only its own scratch database, so drift on a deployed database (a grant through an outside grantor, a disabled trigger) is seen by nothing [server/storage/isolationgate/isolationgate.go, Run] — deferred to Story 2.9's smoke test
- [x] [Review][Defer] The chain and the grants are two transactions: a run that fails between them leaves the version recorded and the grants unmade, and the instance reads ready [server/storage/migrate/migrate.go, Run] — deferred; the migrator exits non-zero and the next run makes them
- [x] [Review][Defer] A row's hash covers every non-NULL column, so a log column added later with a non-NULL default breaks every existing chain; and rows reloaded through the trigger (a data-only restore) are rechained with new times [server/storage/schema/sql/0003_append_only_logs.sql, log_row_hash, log_chain] — deferred to any story that adds a log column, and to the restore story
- [x] [Review][Defer] Assertion 13 reads `FROM verify_chain(` as a table the schedule lacks, so its first caller fails closed [server/cmd/seamcheck/main.go, tableRef] — deferred to Stories 8.4 and 8.5

## Guards made to fail on purpose — the mutation table

The rules:
- **(a)** The product is mutated, and the named guard must fail.
- **(b)** The guard is neutered, with the mutation kept, and the run must go green.
- The guard in (b) is the test assertion or the gate's limb that caught (a), never the product. A row whose (b) cannot go green proves nothing.
- A neutering is a constant-false condition around the failing call, or around the statement that appends the finding. It is as narrow as the row says: one role and object, one trigger, one function. Never delete code.
- A mutation that does not compile reads red falsely, so build after each one.
- Where one mutation fails more than one guard, (b) neuters every one, and the record lists them. Where the gate's self-test is a guard, (b) neuters its check for that plant too.
- A mutation of the migration file changes its pin, so every migration row's (a) and (b) also update `pins_test.go`'s digest. Otherwise the pin test is the only red.
- A row with a scope runs (a) and (b) in that scope.
- "For that cell" names a role, an object and a privilege; a neutering keyed to role and object alone blinds the grant-option cases too.
- F4's clean `Run` goes red wherever F3's clean read does, through the same limb; the (b) that neuters the limb turns both green. The rows do not repeat it.
- A row whose run leaks roles or databases (row 38) is followed by dropping them by hand.
- Every row runs on the password run, whose server time zone is not UTC.

| # | (a) Mutation | Scope | Expected red | (b) Neutering |
|---|---|---|---|---|
| 1 | `refuse_statement` drops `TRUNCATE` | `./storage/...` | E2's TRUNCATE checks; F3 clean read (`trigger`) | E2's TRUNCATE checks; the `tgtype` comparison for `refuse_statement` |
| 2 | `refuse_row` attached `AFTER` | `./storage/isolationgate` | F3 clean read (`trigger`) | the `tgtype` comparison for `refuse_row` |
| 3 | `ENABLE ALWAYS` removed for `refuse_row` on one log | `./storage/isolationgate` | F3 clean read (`trigger`) | the enabled-state comparison for `refuse_row` only, and F3's "`refuse_row` set to `ENABLE`" case |
| 4 | `log_chain` without `SECURITY DEFINER` | `./storage/isolationgate` | F3 clean read (`function`) | the `prosecdef` comparison for `log_chain`, and F3's "`log_chain` without `SECURITY DEFINER`" case |
| 5 | the advisory lock removed from `log_chain` | `./storage/isolationgate -run` E4's test | E4: appends fail on a duplicate key | E4's per-append error check, count check, gap check, and the row count its `verify_chain` check compares |
| 6 | `event_log`'s `chain` trigger takes `InstanceKey`'s value | `./storage/...` | B4; F3 clean read (`trigger` argument) | B4's comparison; the argument comparison for `event_log` |
| 7 | `recorded_at` set from `now()` instead of `clock_timestamp()` | `./storage/isolationgate -run` E4's test | E4b | E4b's order check, and E4's time-order check |
| 8 | `log_chain`'s `SET TimeZone` removed | `./storage/isolationgate -run 'TestAChainVerifiesWhateverTheSession\|TestTheMigratedChainReadsClean'` | E5; F3 clean read (`function`, `proconfig`) | E5's comparison; the `TimeZone` comparison for `log_chain` |
| 9 | `log_row_hash` drops `prev_hash` from the row | `./storage/isolationgate -run` E6's test | E6's third shape | E6's third shape |
| 10 | `verify_chain` skips the sequence check | `./storage/isolationgate -run` E6's test | E6's fifth shape (the fourth is still caught by the link) | E6's fifth shape |
| 11 | `verify_chain` skips the hash recomputation | `./storage/...` | E6's first and third shapes; the gate's chain self-test (F4: `ErrSelfTest`) | E6's first and third shapes; the self-test's "not sound" check |
| 12 | the isolation-level refusal removed | `./storage/isolationgate -run` E7's test | E7 | E7's check |
| 13 | an append function's exception handler removed | `./storage/isolationgate -run` E8's test | E8: message and no-hash checks | E8's message check and no-hash check |
| 14 | the token pattern allows a space | `./storage/...` | E8 sentence case; F3 clean read (`free_text`) | E8's sentence case; the token-form match; F2's and F3's loosened-bound cases |
| 15 | `append_event_log` `RETURNS bigint`, with `INSERT … RETURNING chain_seq INTO v; RETURN v` | `./storage/isolationgate` | F3 clean read (`function`, result) | the result comparison for `append_event_log` |
| 16 | one function's `REVOKE … FROM PUBLIC` removed from 0003, and the migrator's step 2 removed | `./storage/...` | C3 matrix (PUBLIC, and the five through PUBLIC); C3 revocation (the function-to-PUBLIC and procedure plants); F3 clean read (`privilege`) | C3's checks for that function; C3's function-to-PUBLIC and procedure plants; the privilege comparison for that function |
| 17 | `grants` gives conversation `SELECT` on `suppression_log` | `./storage/...` | C3 matrix; F3 clean read; E1's refusal | C3's check, the privilege comparison and E1's refusal, each for that role and log only |
| 18 | `grants` gives export `INSERT` on `event_log` | `./storage/...` | C3; F3 | as row 17, for that cell |
| 19 | `grants` gives identity `DELETE` on the consent key table | `./storage/...` | C3; F3 | as row 17, for that cell |
| 20 | `grants` drops export's `SELECT` on `safety_log` | `./storage/...` | C3; F3 (missing) | as row 17, for that cell, and any F2 case built on it |
| 21 | the migrator's two `REVOKE ALL` statements removed | `./storage/migrate` | C3 revocation | C3's planted-grant checks, and the revocation test's closing matrix check |
| 22 | `CASCADE` removed from the migrator's table revoke | `./storage/migrate` | C3 revocation: the run fails on "dependent privileges exist" | C3's grant-option plant |
| 23 | `ALL ROUTINES` changed to `ALL FUNCTIONS` | `./storage/migrate` | C3's procedure plant | that plant's check |
| 24 | the `ErrForeignObject` check skipped | `./storage/migrate` | C3 refusal | C3's refusal check, and its "nothing applied before the refusal" check |
| 25 | `Read` drops the column-privilege query | `./storage/isolationgate` | F3 column-grant case | that case |
| 26 | `Read` drops the grant-option queries | `./storage/isolationgate` | F3 grant-option case | that case |
| 27 | `Read` drops the grantee limb | `./storage/isolationgate` | F3 outside-role case | that case |
| 28 | `Read` drops `pg_auth_members` | `./storage/isolationgate` | F3 membership case | that case |
| 29 | `Compare` reports only a missing role setting, never a changed or extra one | `./storage/isolationgate` | F3 setting case (an extra setting) | that case, and F2's `role_setting` case (which also adds an extra entry) |
| 30 | `Read` reads PUBLIC from `relacl` and `proacl` alone, without `acldefault` (in place of `has_*_privilege('public', …)`) | `./storage/isolationgate` | F3's case of a function with no revoke (`privilege`, PUBLIC) | that case |
| 31 | `Read` skips `pg_default_acl` | `./storage/isolationgate` | F3 default-privileges case | that case |
| 32 | `Read` reads relations of kind `r` only | `./storage/isolationgate` | F3 view case | that case |
| 33 | `Compare` ignores functions outside the eight | `./storage/isolationgate` | F3 definer-function case | that case, and any F2 `function` case it trips |
| 34 | `Compare` ignores `role_attribute` | `./storage/isolationgate` | F3 `CREATEDB` case | that case, and F2's `role_attribute` case |
| 35 | `Compare` accepts any CHECK as a bound | `./storage/isolationgate` | F3 loosened-CHECK case | that case, and F2's loosened-bound case |
| 36 | `Run` skips the roles-before-and-after limb | `./storage/isolationgate` | F4's two role cases | both cases |
| 37 | `selfTest` skips the plants | `./storage/isolationgate` | F4 `ErrSelfTest` check | that check |
| 38 | cleanup skips `DROP ROLE` | `./storage/isolationgate` | F4 cleanup | F4's role check |
| 39 | the command prints a different success line | `./cmd/isolationgate` | G1 | G1's line check |
| 40 | assertion 13's exempt list drops `storage/isolationgate` | seam check | `go run ./cmd/seamcheck .` exits 1 | the line appending assertion 13's breach, for that one package |
| 41 | assertion 13 stops reading `append_<name>(` | `./cmd/seamcheck` | D1's append rows | D1's rows |
| 42 | `isolation` dropped from the build gate's `needs:` | `./cmd/requiredchecks` | `TestEveryJobIsARequiredCheck` | its comparison |
| 43 | the `isolation` job's run line replaced by `echo` | `./cmd/requiredchecks` | `TestEveryJobRunsItsCheck` | its comparison |
| 44 | `Run`'s role limb drops the attribute condition | `./storage/isolationgate` | F4's SUPERUSER case | that case |
| 45 | `Read`'s grantee limb drops its grantor and grantable conditions | `./storage/isolationgate` | F3's pass-on case (its `grantee` assertion) | that assertion |

## Dev Notes

### Governing documents, read at these versions

- The spine at da2cdff (front matter `updated: '2026-10-03'`): AD-8 to AD-12, AD-20, AD-21, AD-23, AD-24 and AD-26, and the conventions.
- The archived PRD at archive 16f9661: Appendix C as amended by both changesets of 2 October 2026, applied 3 October.
- `docs/companion-chatbot-requirements.yaml` at da2cdff: CCR-21 (ccr:215-224) and `isolation_test` (ccr:656-658).

### What this story is, and is not

It is:
- the four logs' triggers, chains, bounds, append functions and verifier;
- the migrator's grant step and its refusal of a foreign object;
- the isolation gate;
- the required check.

It is not:
- any store, use case or Go writer of a log (Stories 2.6, 3.4, 4.5, 5.2 and the rest);
- any definer read function for conversation (Stories 4.8 and 6.8);
- the referral count (Story 6.5);
- a caller of `verify_chain` (Stories 8.4 and 8.5);
- a closed vocabulary for any log column (each column's first writer);
- the grants on tables no story writes yet (Ruling 2 option B);
- the high-water sequence or the start-up chain check (Stories 8.4 and 8.5);
- a change to Appendix C, the schedule or the spine.

### Traps

1. A grant inside a migration fails in the schema package's tests, which have no roles. Grants live in `migrate`.
2. `REVOKE ALL ON ALL ROUTINES IN SCHEMA` reaches only the routines that exist when it runs, so the migrator revokes on every run, after the chain. `ALL FUNCTIONS` skips procedures. A revoke without `CASCADE` fails when a grant was passed on.
3. `has_table_privilege` is false for a column grant, so read `has_any_column_privilege` too. It is true whether or not a grant option is held, so ask `'<p> WITH GRANT OPTION'` separately.
4. A NULL `proacl` is the default ACL, which gives PUBLIC EXECUTE. `has_function_privilege('public', …)` sees it; `aclexplode(proacl)` alone does not.
5. `MAINTAIN` exists only from Postgres 17, so check `server_version_num` before asking for it.
6. A `jsonb` rendering of a time depends on the session's `TimeZone`. `log_chain` and `verify_chain` pin it; `log_row_hash` does not, so a test that calls it directly sets `TimeZone` to UTC first. Never hash `::text` of a row.
7. Concatenating a NULL with `||` gives NULL. `jsonb_strip_nulls` drops NULL keys instead.
8. A plpgsql body records no dependency, so the gate cannot see which tables a function reads. It holds the exact set of functions instead.
9. Superuser `SET LOCAL ROLE` to a serving role works on a trust server and a password server alike, NOLOGIN owner included. A login as a serving role needs the derived password, so use `roles.Open(dbtest.BaseURL(t), prefix, secrets)` only where the test is about logins.
10. Plants and literals in `storage/isolationgate` name only the four logs and operator tables. A member-linked name comes from the schedule at run time (fact 17).
11. `session_replication_role` belongs to the superuser alone. `ENABLE ALWAYS` keeps the triggers firing under it.
12. A `COMMENT ON` anything turns the schema gate red. Comments go in the SQL file as `--` lines.
13. A mutation of 0003 changes its digest. Update `pins_test.go` in both (a) and (b), or the pin test is the only red.
14. pgx applies a URL's `?dbname=` over its path. The gate refuses it, as the schema gate does.
15. `tgfoid::regproc` renders schema-qualified under the gate's pinned `pg_catalog` path, so join `pg_proc` for the name. A `text[]` such as `setconfig` does not scan into a Go `[]string` through `database/sql` with pgx; `unnest` it.
16. A transaction that has appended holds the log's advisory lock until it ends.
17. The local server's time zone is Australia/Sydney, not UTC. A test that hashes under the session's zone passes on a UTC CI runner and fails locally.

### Testing standards

- Go `testing` with `-race`.
- Database tests use `dbtest`, and fail under `INSTANCE_REQUIRE_DB=1` when no database is reachable.
- No test grants on the database or on `public`.
- No parallel test swaps a package variable.
- Each new test that needs roles calls `dbtest.RolePrefix` before `dbtest.Database`.

### Previous story intelligence

- 2.4: re-run the whole mutation table after review patches. A guard a patch adds changes the (b) of every row it also catches.
- 2.4: `set_config(…, true)` does nothing outside a transaction. The owner role has no search path of its own, so a plant under `SET ROLE` sets one.
- 2.3: role names are a prefix and a kind; the password-cluster recipe; `max_connections = 600` for parallel suites.
- 2.2: one advisory key space per database; random keys in tests.

### Git intelligence

The last five commits are 2.3's and 2.4's development and review, and two iOS test-stub fixes (#129, #130). The migrator, the schema gate and the seam check were last changed by #132 and #133.

### Project Structure Notes

There are two new directories, `server/storage/isolationgate` and `server/cmd/isolationgate`, inside the layout's `storage` and `cmd` nodes. No new module dependency is added.

### References

- `server/storage/schemagate/schemagate.go`: the shape to follow.
- `server/storage/migrate/migrate.go`: the run.
- `server/storage/schema/schema_test.go:188-262`: the chain-shape test.
- `server/cmd/seamcheck/main.go:263-598`: assertion 13.
- `ci/required-checks.tsv`.
- spine:136-152.

## Owed to later stories

- **Every story that first writes a scheduled table.** It adds its role's grants on that table to the migrator's `grants`, and the same entries to the isolation gate's `Expected`, in one change (Ruling 2 option B; dw:235 carried). A grant AD-10 does not list goes to the owner.
- **Story 2.6.** The console role writes `pack_loaded` through `append_event_log`, with no pseudonym, and with `p_version` and `p_pack_hash`.
- **Story 4.5.** The front door's events (disclosure, attestation) need a writer. If it is identity, identity gains EXECUTE on `append_event_log`. Consent records go through `append_consent_record`. The consent key's `INSERT` is identity's.
- **Stories 4.8 and 6.8.** Conversation's definer reads, for its own pseudonym only: of the event log, and through the consent key, of consent records. Each story adds its function to the gate's exact set, with conversation's EXECUTE on it.
- **Story 6.5.** The referral count is a definer function that returns counts only. Whoever runs it is a new row in the matrix, and AD-10 lists no console read of the safety log; put that to the owner at 6.5's read.
- **Story 7.4.** The judge's "met" or "not met" is a token, such as `not_met`; a token holds no space.
- **Story 8.2.** The export reads through the export role's SELECT. Consent records are found through the consent key.
- **Story 8.3.** The deletion role's `correction` event needs EXECUTE on `append_event_log`. Its `DELETE … WHERE` needs a column SELECT on the key columns it filters by.
- **Stories 8.4 and 8.5.**
  - These stories choose who runs `verify_chain`. No serving role may run it until then. Export reads every log already; any other role is a ruling.
  - `verify_chain` cannot see a removed last row. The start-up check must compare each log's last sequence and hash with a record kept outside the log, such as the volume file AD-26 keeps, or the gap stays.
  - The scheduled job that destroys consent keys runs as deletion.
- **Every story that brings a log column's vocabulary.** It narrows the column's token CHECK to `= ANY (ARRAY[…])` in a new migration, and the chain-shape test's constraints limb follows. A version string holding `+` (build metadata) does not fit the token; such a story writes its versions without one, or puts the form to the owner.
- **The first store story.** Assertion 11's limb that holds `storage` to building a store only by its `New…` or `Open…` function (dw:122).
- **Story 2.9.** Both gates run against Postgres 18 in the smoke test, since CI runs them on 17. E10's golden vector shows whether 18 renders `jsonb` the same way.

## Owner rulings taken at the read — 3 October 2026

- **Ruling 1, option A.** Every text column of a log carries a bound: hashes and identifiers to the conventions' shapes, every other column a token until its first writer narrows it to a closed list. The gate refuses a log text column without one. This amends 2.4 decision 10 and dw:246 for the logs. Rejected: free text as an unscheduled column (B); closed vocabularies now (C).
- **Ruling 2, option B.** Grant now only what this story's acceptance text tests; each later story adds its own role's grants when it first writes a table. dw:235 is carried, not closed. Rejected: the whole AD-10 matrix now (A).
- **The fifteen engineering decisions** are endorsed as one batch, as listed.

What this fixes in the tasks: the design is already written for these options. Group I1 carries dw:235 under option B. No changeset is needed.

## For the owner's read — two rulings, fifteen decisions

Retained as put.

### (a) The rulings, one at a time

**Ruling 1. What "free text" in a log is, and how the gate sees it.**
The governing text forbids free text in a log and never defines it (fact 3). Every log column is unbounded `text` today (fact 2).
- **A (recommended). Every text column of a log carries a bound, and the gate refuses one without.**
  - Hashes must be 64 lowercase hex characters, and identifiers 26 lowercase base32 characters, as the conventions fix them.
  - Every other text column must be a token of at most 64 letters, digits and `_ . : -`, with no space and no `@`, until its first writer narrows it to a closed list.
  - **Cost:** this story writes the first CHECKs in the chain. That amends your endorsed 2.4 decision 10 and dw:246, which left each table's CHECKs and vocabulary to its first writer. Those writers now narrow a token instead of adding a bound. A token can still hold several words joined by `_`, and a version string with `+` does not fit.
- **B. Free text is a log column the schedule does not hold.** The gate refuses an extra column on a log.
  - **Cost:** this repeats the schema gate. A scheduled `text` column could still hold a sentence, which is the risk the PRD review's H-4 named.
- **C. Closed vocabularies now for every log column.**
  - **Cost:** this story would invent every event type, route, rule identifier and consent kind that Stories 2.6 to 8.6 define.

**Ruling 2. Grants on the tables no story writes yet.**
AD-10 names who writes what, but gives no privilege list. No story has written any of the twenty tables beyond the logs (fact 4). The record expected this story to make "the grants on every scheduled table" (dw:235, dw:251).
- **A. The whole AD-10 matrix now.**
  - Conversation gets INSERT on `member_turn` and UPDATE on `course_position`. Identity gets INSERT, SELECT and UPDATE on the member, credential, host-link, operator and key tables. Console gets the same on content, revisions, files and keys. And so on.
  - **Cost:** every cell is a guess at a statement no one has written. Does identity UPDATE a member? Does console read a key? Each later story corrects the guesses, and meanwhile the gate enforces them.
- **B (recommended). Grant now only what this story's acceptance text tests, and let each later story add its own role's grants when it first writes a table.** The grants made now are:
  - the append EXECUTEs that AD-10 names;
  - export's SELECT (decision 15);
  - deletion's DELETE on member-linked tables;
  - the console's read of the version.
  - **Cost:** the matrix grows story by story, and each change touches the migrator and the gate together. dw:235 is carried forward, not closed.

### (b) Engineering decisions to endorse as one batch

1. **One migration, `0003_append_only_logs.sql`.** It holds the bounds, the triggers and the functions, and names no role and no schema.
2. **One append function per log, `append_<table>`: definer, returning nothing.**
   - No serving role holds a privilege on a log, except export's SELECT.
   - A CHECK or NOT NULL violation is raised again without detail.
   - Every definer function pins `search_path` to the schema, then `pg_temp`.
3. **The chain.**
   - The hash is the SHA-256 hex of the table name, a newline, and the row's `jsonb` without `chain_hash` and without NULL keys, rendered under UTC.
   - The first link is 64 zeros, and the sequence runs from 1 without a gap.
   - The trigger sets the chain columns, and sets `recorded_at` from `clock_timestamp()` after the lock.
   - The chain is computed and verified in SQL only, and a golden vector pins the rendering.
   - **Cost:** a later Go verifier would have to reproduce Postgres's `jsonb` text rendering.
4. **Four lock keys: the ASCII of `chainevt`, `chainsaf`, `chainsup` and `chaincon`.** They are declared in `lifetime.go` and passed as trigger arguments.
5. **The chain trigger refuses every isolation level but READ COMMITTED.**
   - **Cost:** a writer may not append inside a `REPEATABLE READ` or `SERIALIZABLE` transaction.
6. **Row and statement refusal triggers, both `ENABLE ALWAYS`.**
7. **`verify_chain` reports sound or not, the rows read and the first bad sequence, and no serving role may run it yet.** Tests and the gate run it as the owner. Who runs it in service is Stories 8.4 and 8.5's to decide.
   - **Cost:** a removed last row is not seen (Owed, 8.4 and 8.5).
8. **On every run, before `rotate`, the migrator revokes every table and routine privilege in the schema from PUBLIC and the five, with `CASCADE`, then grants its table, in one transaction.** The console's grant moves into that step.
   - **Cost:** a grant that a role outside the six passed on to one of the five survives the revoke. The gate refuses it, because its grantor is not the owner.
9. **Writers granted now.** Conversation gets the event, safety and suppression append functions; console the event append; identity the consent append. Identity's and deletion's event writes come with Stories 4.5 and 8.3.
10. **The isolation gate compares an exact matrix, read from the catalogue.**
    - It covers table, column, routine and schema privileges, with grant options, for the five and PUBLIC.
    - It allows no other grantee, no membership and no default privilege, and checks the six roles' attributes and settings.
    - It refuses any role the chain creates.
    - On each log it requires exactly the three triggers, enabled always.
    - It requires exactly the eight functions, with their signatures, definer flags and settings.
    - It requires a bound on every log text column.
    - Its expected matrix is written independently of the migrator's. Its self-test also runs the chain once and plants one edit.
11. **The four plants mean what AC 6's reading says.** "A TRUNCATE" is a log whose TRUNCATE refusal is disabled; a TRUNCATE grant is one of Group F's further cases.
12. **Assertion 13 exempts the gate's package, and reads `append_<name>(` as naming `<name>`.**
13. **dw:221 is a named refusal, `foreign_object`, not a takeover.**
    - **Cost:** an operator with a hand-made object in the schema must remove it before the migrator runs. Story 2.3's planting tests change.
14. **The gate is its own CI job: a command with its own self-test, and a required check.**
15. **Export may SELECT the six member-linked tables and the four logs, and nothing else.** This is composed from AD-10, AD-11, AD-23 and D-2 (see "Settled by the record").

### (c) Steps of your own

- None are needed before development.
- Optional: AD-10 does not say what export may read. If you want decision 15 written into the spine, say so and a changeset will be prepared.
- For counsel's list, next time it is opened: the logs are kept for the life of the instance, and nothing can remove a row (AD-11). No log retention period is set anywhere. Appendix C sets none, and G-7 covers only how long consent records stay linked.

## Dev Agent Record

### Agent Model Used

Claude Opus 5.5 (claude-opus-5-5), 3 October 2026. The work was done in a worktree of its own, on `story/2-5-append-only-logs`, from `origin/main` e79d785; nothing under `server/`, `ci/` or `.github/` had changed since da2cdff.

### Debug Log References

- **The password cluster:** `initdb --auth=scram-sha-256` in the scratchpad, on port 55432, with `max_connections = 600`, `timezone = 'Australia/Sydney'` and no socket directory. The trust server is the local Postgres 17.11, also on Australia/Sydney.
- **Ordering by collation:** Postgres refuses `ORDER BY 1 COLLATE "C"`, since an ordinal cannot carry a collation. The chain-shape test orders by the expression instead.
- **Function settings:** Postgres's collation sorts `search_path=…` before `TimeZone=UTC`, and Go sorts them the other way. `Compare` sorts its own copy of a function's settings.
- **The mutation harness:** it applies text replacements for (a) and (b) and recomputes the 0003 pin after each. It ran in a detached scratch worktree at the tip, so the dev tree stayed still.

### Completion Notes List

- **A.** `lifetime.go` gains `EventLogKey`, `SafetyLogKey`, `SuppressionLogKey` and `ConsentRecordKey`, the ASCII of `chainevt`, `chainsaf`, `chainsup` and `chaincon`, and `ChainKeys`. A test holds the six keys distinct and checks that each spells its name.
- **B.** `0003_append_only_logs.sql` is as designed:
  - 26 bounds;
  - `log_row_hash`, with an SQL-standard body;
  - `log_chain` and `verify_chain`, both definer, each setting `search_path` and `TimeZone = 'UTC'`;
  - `log_refuse`;
  - the three triggers on each log, `ENABLE ALWAYS`, with tgtype 7, 27 and 58;
  - four append functions, definer and returning nothing;
  - `REVOKE ALL … FROM PUBLIC` on the eight functions.
  - Two SQLSTATEs were chosen here: the trigger's isolation refusal raises 25000, and `verify_chain` refuses a name that is not a log with 22023.
  - The pin is `9bbf3aed…`. The expected version and the chain-shape test's functions, triggers and constraints limbs follow it.
  - `lockkeys_test.go` is `package schema_test` and reads the migration from disk, since `files` is unexported.
- **C.** The migrator:
  - **The `grant` step** runs after the chain and before `rotate`. It runs `REVOKE ALL ON ALL TABLES` and `REVOKE ALL ON ALL ROUTINES … CASCADE`, then makes the `grants` table's grants. Its sets expand from the schedule, and the console's read of the version moves out of `rotate`.
  - **`ErrSchedule`** has the word `bad_schedule`.
  - **`refuseForeignObjects`** runs after `prepareRoles`. It counts relations, routines and standalone types the owner does not own, and stops the run with `ErrForeignObject` (`foreign_object`), giving the count only.
  - Both new words are in `reasonOf` and in the schema gate's word table.
  - 2.3's three planting tests now plant after a first run, as the owner.
  - **New tests:**
    - `TestTheGrantsAreExactlyTheMatrix`;
    - `TestARunRevokesEveryGrantItDoesNotMake`, with all five plants, each proven to have taken before the run;
    - `TestAnObjectTheOwnerDoesNotOwnStopsTheRun`.
- **D.** Assertion 13 exempts `storage/isolationgate`, so the list reads six packages, and it reads `append_<name>(` as naming `<name>`. Test rows cover the gate's exemption and four append-call cases. There are still 19 assertions.
- **E.** `logs_test.go` holds eleven tests, E1 to E10, with E4b as its own test, `TestALaterTransactionsRowIsNotEarlier`.
  - E9 also refuses `instance.event_log`, `EVENT_LOG` and NULL.
  - E10's golden digest, `d1d21d8e…`, was recorded on Postgres 17.11. It was checked against a SHA-256 of the documented encoding computed outside Postgres.
- **F.** `isolationgate.go` holds:
  - `Expected`, `Read`, `Compare` and `Run`;
  - `selfTest`: the four plants, then the chain once;
  - `cleanup`: the database first, then every role under the prefix;
  - the four seams.
  - **How findings name their object:** a privilege finding names its object as `<kind> <name>`, such as `table safety_log`. A trigger or bound finding names `<table>.<name>`.
  - **One check beyond the design:** a token column's closed list must hold token-shaped literals, since the list narrows a token.
  - **The tests:**
    - F2 (`compare_test.go`): 14 kind cases, a clean catalogue, and the closed-list cases;
    - F3 (`read_test.go`): the clean read and 24 plants, each asserting its kind, role, object and privilege;
    - F4 (`run_test.go`): a clean run, a blind gate, the stray role, the uncommitted SUPERUSER role, a malformed schedule, refused URLs, and cleanup on failure.
- **G.** `cmd/isolationgate/main.go` and its subprocess test. A finding prints as `kind role object privilege detail`, leaving out empty fields.
- **H.** One commit holds the `isolation` job, its row, its `needs:` entry (last), the run lines and timeout, `theTen`, and "10 of 10" and "9 of 10". The README is in a commit of its own.
- **I.** In `deferred-work.md`, dw:157, dw:194 to dw:200, dw:221, dw:232 to dw:234 and dw:251 are closed, and dw:235 is carried under Ruling 2 B. The owed list is added. `LINEAGE.md` is untouched.
- **J1.**
  - gofmt and vet are clean.
  - The trust run: 748 passes, with 2 skipped (the two password tests).
  - The password run: 750 passes, nothing skipped.
  - The seam check prints "all 19 seam assertions pass".
  - The schema gate prints `schemagate: 24 tables, 124 columns as scheduled; self-test passed`.
  - The isolation gate prints `isolationgate: grants as expected; four logs append-only and chained; self-test passed`.
  - denyscan at the tip, denyscan with `-history HEAD -exclude e79d785` (10 commits), and the boundary gate (1234 files) all exit 0.
  - No run left a role or a database behind.
- **J2.** 413 tests at the base and 444 at the tip; none left the census.
- **J3. The mutation table: all 45 rows hold** on the password run. Each (a) went red, each (b) went green, and every mutated tree compiled. Where a (b) neutered more than its row lists, the difference is below:
  - rows 1 and 2: F3's self-test TRUNCATE case and its `refuse_row` case also went red, because the gate reports the tgtype finding before the enabled-state one. The row's tgtype neutering turned them green.
  - row 3: F2's "a trigger enabled on origin only" case was also neutered, since it uses `refuse_row`.
  - row 5: the verify check was neutered for its row count only (`sound(got.rows)`).
  - row 7: run on both E4 and E4b, which are separate tests here.
  - row 16: the function was `verify_chain`. The closing matrix check also needed the procedure's lines neutered, because the migrator's step 2 also guards the procedure plant.
  - row 22: the grant-option plant and its two "the plant took" checks were neutered.
  - row 23: the closing matrix's procedure lines were also neutered, as in row 16.
  - row 27: the grant-option and pass-on cases' `grantee` assertions also went red and were neutered, since dropping the ACL read blinds all three.
  - row 37: the "names a plant" check was neutered with the ErrSelfTest check, since a nil error names no plant.
  - row 38: 25 roles were dropped by hand after each of (a) and (b).
  - row 40: (a) printed "8 seam assertion(s) failed"; (b) skipped the breach for that one package.
  - row 45: the grant-option case's `grantee` assertion, and F2's pass-on and grantable cases, also went red and were neutered.
- **J4.** The identifier scan fired on its plant first. Its hits in new files and written lines are all expected:
  - FR-84, CCR-21, AD-10 and AD-11, which the acceptance text itself cites;
  - "Story 2.5" in the migration's header, as `cmd/boundary`'s header names Story 1.8;
  - FR-3 in the chain-shape test's existing comment;
  - `deferred-work.md`'s story names, by that record's convention.
  - The archive's forms scan fired on its plant and found nothing in the 26 changed paths, their added lines or the commit messages.

### Code review record — 4 October 2026

Reviewed by Claude Fable 5.1 (claude-fable-5-1), a different model from the one that developed the story.

- **The patches.** All eighteen are applied, on `story/2-5-code-review` from main at e462b3e.
  - **0004_log_lock_bound_and_verifier.sql:** `ALTER FUNCTION log_chain() SET lock_timeout = '5s'`, and `verify_chain` replaced with `IS DISTINCT FROM` in its three comparisons. `CREATE OR REPLACE` keeps its owner and privileges. Its pin and the expected version follow.
  - **The gate** now reads a trigger's `WHEN` clause, its `UPDATE OF` columns and whether its function is in the schema. It reads every log column's type, and a type other than bigint, timestamptz, boolean, date or text is a `free_text` finding. It reads a setting made for every role, reported under the role `*`. It requires `lock_timeout=5s` on `log_chain`. Its chain step tries an UPDATE, a DELETE and a TRUNCATE on each log as the owner and requires each refused. Its cleanup ends the roles' sessions and drops what they own before the roles.
  - **The migrator** revokes `CREATE` on the schema from PUBLIC and the five in the grant step. Its package comment says which passed-on grant survives a run.
  - **New tests:** `TestEachRefusingTriggerRefusesAlone`, `TestTheRefusalsSurviveReplicaMode`, `TestAHeldLockFailsAnAppendAndDoesNotHangIt`, `TestTheScheduledLogsAreTheChainedLogs`, `TestTheSelfTestCatchesAGateBlindToAPlant`, `TestTheChainStepCatchesARefusalThatRefusesNothing`.
  - **Changed tests:** E6 gains two NULL shapes; E10 gains a second vector through `to_jsonb` of a `timestamptz` (`afb36a11…`, also computed outside Postgres); F2 gains six cases and F3 six plants; the cleanup-on-failure case runs the migrator before it fails; the foreign-object test covers a table, a function, a type and a sequence; C3's helper reads every relation; the revocation test plants a schema `CREATE`.
  - **The held-lock test takes a log's real key**, against the working rule that a test's lock key is random. The real key is the case under test, and the database is the test's own.
- **One CI failure, fixed before the merge (fe1badc).** `TestOneHolderTakesTheLockAndASecondWaits` failed once on the pull-request run. `Close` ends the lock's session and returns before the server has released the lock. Three lifetime tests now retry while the lock is held. The product is unchanged.
- **Proofs on the review branch.**
  - gofmt and vet are clean. The trust run: 776 passes, 2 skipped (the two password tests). The password run: 778 passes, nothing skipped.
  - "all 19 seam assertions pass"; both gates exit 0 with their lines.
  - The census: 444 tests at the merged tip, 450 here; none left.
  - **The mutation table, re-run whole: 60 of 60 rows hold.** Rows 1 to 45 are the story's; where a patch added a guard that also catches a row's mutation, the row's (b) neuters it too (row 1: the TRUNCATE checks of the two new refusal tests and of the gate's chain step; row 11: the NULL-hash shape). Rows 10, 11 and 47 mutate 0004, where `verify_chain` now lives. Row 37 now skips the last plant only. Rows 46 to 60 are new:
    - 46: the lock bound removed (the held-lock test; the gate's setting check);
    - 47: `<>` restored in the verifier (the two NULL shapes);
    - 48 to 50: the gate's read of `WHEN`, of the column list, and of the function's schema, each dropped (its F3 plant);
    - 51: the chain step's refusals skipped (`TestTheChainStepCatchesARefusalThatRefusesNothing`);
    - 52: the log-column read limited to `text` again (the `text[]` plant);
    - 53: the every-role settings read dropped (its plant);
    - 54: the schema `CREATE` revoke removed (the revocation test);
    - 55, 56: the foreign-object count's routine limb and type limb, each dropped (its case);
    - 57: a chain key removed (`TestTheScheduledLogsAreTheChainedLogs`);
    - 58: `refuse_row` not created on one log (`TestEachRefusingTriggerRefusesAlone`);
    - 59: `ENABLE ALWAYS` removed from both refusing triggers on one log (`TestTheRefusalsSurviveReplicaMode`);
    - 60: the row hash's separator changed (both golden vectors).
  - **Not mutated:** the cleanup's `DROP OWNED BY`. The six roles own nothing once the scratch database is dropped, so no test can tell it from its absence.

### File List

- `.github/workflows/ci.yml` (modified)
- `README.md` (modified)
- `_bmad-output/implementation-artifacts/2-5-append-only-logs-hash-chains-and-the-isolation-gate.md` (modified)
- `_bmad-output/implementation-artifacts/deferred-work.md` (modified)
- `_bmad-output/implementation-artifacts/sprint-status.yaml` (modified)
- `ci/required-checks.tsv` (modified)
- `server/cmd/isolationgate/main.go` (new)
- `server/cmd/isolationgate/main_test.go` (new)
- `server/cmd/migrate/main.go` (modified)
- `server/cmd/requiredchecks/requiredchecks_test.go` (modified)
- `server/cmd/requiredchecks/workflow_test.go` (modified)
- `server/cmd/seamcheck/assertion13_test.go` (modified)
- `server/cmd/seamcheck/main.go` (modified)
- `server/storage/isolationgate/compare_test.go` (new)
- `server/storage/isolationgate/isolationgate.go` (new)
- `server/storage/isolationgate/logs_test.go` (new)
- `server/storage/isolationgate/read_test.go` (new)
- `server/storage/isolationgate/run_test.go` (new)
- `server/storage/lifetime/lifetime.go` (modified)
- `server/storage/lifetime/lifetime_test.go` (modified)
- `server/storage/migrate/migrate.go` (modified)
- `server/storage/migrate/migrate_test.go` (modified)
- `server/storage/schema/lockkeys_test.go` (new)
- `server/storage/schema/pins_test.go` (modified)
- `server/storage/schema/schema_test.go` (modified)
- `server/storage/schema/sql/0003_append_only_logs.sql` (new)
- `server/storage/schema/sql/0004_log_lock_bound_and_verifier.sql` (new, code review)
- `server/storage/schema/version_test.go` (modified)
- `server/storage/schemagate/schemagate.go` (modified)

### Change Log

- 4 October 2026: code review. 2 decisions taken by the owner, 18 patches applied, 5 deferred; the mutation table re-run whole, 60 of 60; status `done`.
- 3 October 2026: developed. Groups A to I, J1 to J4 and K1 are done, and the status is `review`. J5 waits on the PR's CI.
- 3 October 2026: the owner's read recorded: Rulings 1 A and 2 B; fifteen decisions endorsed; status `ready-for-dev`.
- 3 October 2026: drafted against da2cdff, for the owner's read; three validation rounds, three literal trials.
