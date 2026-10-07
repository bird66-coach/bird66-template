---
baseline_commit: 05dc13f
---

# Story 2.3: The one-shot migrator and the five database roles

Status: done

<!-- Created 1 October 2026 by bmad-create-story against 05dc13f, main after Story 2.2 merged (#126). Every cite below is against 05dc13f unless it names the archive.

Four parallel read-only extractions came first:
- the server code: the schema runner and its tests, the test-database helper, the lifetime holder, `config`, the composition root and its tests, every seam assertion that names a storage package or a command, `go.mod`, denyscan's ORM and migration rows;
- the governing text: the spine's AD-8, AD-10, AD-11, AD-20, AD-24 and conventions; the archived PRD's Appendix C whole, NFR-4, NFR-8, D-12 and FR-84 to FR-85; the spine's archived decision log and its six review files; the readiness report; the requirements file;
- the prior stories' records, 1.3 to 2.2, and both deferred-work files, for everything owed to this story;
- the CI, pgx and Postgres surface: the workflow and its shape tests; pgx's connector, error chain and SCRAM code at the pinned version; Railway's Postgres template; and experiments on a throwaway Postgres 17 cluster with password authentication (concurrent role statements, a pre-computed SCRAM verifier, a password fallback through `database/sql`, session survival across a password change, what a text scan for dropped columns misses).

The claims that decide the design were then read by hand: `schema.go` whole, `dbtest.go` whole, `lifetime.go` whole, `config.go`'s variable table, database rule and `load`, `cmd/instance/main.go` and `wire.go`, assertions 13 and 19, pgx's `stdlib` option functions and its SCRAM normalisation, the standard library's `crypto/hkdf` and `crypto/pbkdf2` signatures, the local server's authentication rules, and the archived lines this file cites from the decision log, the security review, the third review round and Appendix C.

Validation round one used two fresh-context agents: a combined citation check and skeptic, and a literal trial that built the story as written in a scratch clone, group by group, on two databases (the local server, which trusts every login, and a throwaway cluster that checks passwords), and ran every mutation row. With its own smallest fixes the trial's tree was green on both runs (554 passes and nothing skipped on the password run), with 19 seam assertions, denyscan and the boundary gate clean.

Round one found 5 blockers or near-blockers, about 15 majors and about 30 minors:
- the migrator committed the new passwords before re-sealing, so a failure between the two split the rotation: the passwords moved, the sealed values did not, and the instance would read the rotation as done. Passwords and sealed values now move in one transaction;
- a server that checks passwords answers a missing role with "invalid password" (`28P01`), not "no such role" (`28000`); three tests and two mutation rows assumed otherwise;
- the test helper's role cleanup leaked roles whenever the owner's schema held an object another role owned (42 leaked roles in the trial's mutation runs);
- the re-seal would rewrite the same row position in every partition of a partitioned table;
- the malformed-verifier test could not reach the read-back it was meant to prove;
- the skeptic held that two decisions departed from AD-20's sentence and its so-that, and so were the owner's: they are now Rulings 1 and 2;
- 23 of the mutation table's 42 test rows named the wrong reds, two could not go green, and two could not go red;
- the rest were cites, test fixtures the text did not mention, signatures, a socket-path limit, and owed items.

Validation round two used two fresh agents: a literal trial of the rewrite, built from the story alone in a new clone on the same two kinds of database, and a combined skeptic and citation check. The trial built every group green (556 passes and nothing skipped on the password run; 19 seam assertions, denyscan and the boundary gate clean) and ran all 53 mutation rows. The machine restarted part way through; the trial rebuilt its environment from its checkpoint commits and finished. Round two found no blocker, about 8 majors and about 30 minors:
- the re-seal wrote each changed column by its own statement at the row's old position, so in a row with two sealed columns the second write matched nothing and was lost without a word (reproduced). Each row is now written once, and must report one row;
- the listing of sealed columns also picked up index and view columns, which fail at the lock, and missed tables in an inheritance tree;
- Ruling 2's recommended option left out its largest cost: a migrator that commits while the serving copy holds only the old secret takes that copy's database access away until its replacement is ready. The option now says so, and the README gives the order that avoids it;
- Ruling 1's options were reworded: a rotation row cannot gate the login fallback, since the instance must log in to read it;
- the decision that read a refused version read as "schema behind" rested on a reason that is false on a server that checks passwords; it is withdrawn, and `config` gains no second entry point for one test;
- the history scan's command scanned the base's commits, not the branch's, so it could never go red;
- the migrator's session left three settings on that print a statement's parse tree;
- four mutation rows named too few reds, and one could not go green;
- the rest were cites, signatures, test fixtures and owed items.

A narrow round three brought round two's build up to the rewrite and ran the fifteen mutation rows round two had introduced or changed, then read the changed sections as a skeptic. Both runs were green (559 passes and nothing skipped on the password run), every gate clean, and fourteen of the fifteen rows behaved as written. It found 0 blockers, 4 majors and 10 minors:
- the test of the migrator's logging settings started from the server's defaults, at which seven of the nine are already off, so removing seven of the nine settings left it green (proven); it now starts from values that log;
- the task that closes the deferred item still described the withdrawn reading of a refused version read;
- one mutation row could not go green as worded;
- Ruling 2 option C's cost was wrong for the one connection the instance pins, which never returns to the pool to age out;
- the rest were wording, a size, two notes on how to neuter combined and table-driven assertions without a panic, and one owed item.

This revision carries every fix from rounds one, two and three. The owner's read on 1 October 2026 took both rulings and endorsed the twenty-two decisions, every one as recommended. Status is `ready-for-dev`. -->

**This file names no other business and not the owner.** D-15 rules: "From then on, scaffold planning documents and stories name no other business" (prd:1027). The boundary gate and denyscan's secret scan both read this file. Material that left the tree is "the archived material"; the business it came from is "the archived business".

**How this file cites.** `docs/PLANNING-RECORD.md` has the forms. `prd:<line>` is the archived PRD. `spine:<line>` is `ARCHITECTURE-SPINE.md` in this tree. `memlog:<line>` is the spine's archived decision log, and `reviews/<file>:<line>` its archived review files. `epics:<line>` is `epics.md` in this tree. `1-3:<line>` is Story 1.3's archived file, and so on; `1-7`, `1-8`, `2-1` and `2-2` are in this tree. `dw:<line>` is `deferred-work.md` in this tree. Code paths are relative to the repository root. A dependency's source is cited as `<module>@<version>/<file>:<line>` in the Go module cache, and the standard library's as `$GOROOT/src/<file>:<line>`. "The probe cluster" is the throwaway Postgres 17.11 cluster with password authentication on which the fourth extraction and the round-one trial ran their experiments; it no longer exists, and its results are reported here as observed.

## What the tree holds that the acceptance text assumes

**Twenty-three facts decide this story's shape.**

1. **One URL, one pool, no role.**
   - The instance reads one `DATABASE_URL` (`server/config/config.go:214`) and opens one pool from it, capped at two connections, for the lifetime lock and the version read (`server/storage/lifetime/lifetime.go:60-68`; `server/cmd/instance/main.go:90`).
   - No role, grant, `CREATE ROLE` or `SET ROLE` exists in the tree, and none existed in the old chain (the record extraction's grep of all 75 archived files). "NO database roles or grants today: one role, one connection; FR-84's role-and-grant isolation is new work" (memlog:20).
   - The spine's composition root "opens one pool per database role" (spine:44). → the design.

2. **The readiness clause is already built, and so is the version.** The instance is ready only when `schema.Recorded` is at least `schema.Expected()` (`lifetime.go:109-118`), and "Story 2.3's clause (epics:605) is met here and kept there" (2-2:375). The version is `schema_applied`'s highest file name (dw:40; 1-3:648). → "Settled by the record".

3. **The runner makes its tracking table as whoever connects.**
   - `apply` runs `CREATE TABLE IF NOT EXISTS schema_applied` outside any transaction, before it reads a file (`server/storage/schema/schema.go:84`). Under a superuser URL that table, and every migration's objects, belong to the superuser.
   - A superuser can `SET ROLE` to a NOLOGIN role, and what it creates then belongs to that role (the probe cluster). Default privileges reach only objects created afterwards by their target role (the probe cluster; the `ALTER DEFAULT PRIVILEGES` page).
   - Since Postgres 15 the `public` schema belongs to `pg_database_owner` and PUBLIC holds no CREATE on it, so a NOLOGIN owner cannot create there unless it owns a schema (the probe cluster). → decisions 3, 4.

4. **Roles are cluster-wide, and the tests share one database.**
   - `dbtest` isolates each test by a private schema and nothing else (`server/storage/dbtest/dbtest.go:50-53`, `:125-134`). CI runs `go test -race -count=1 ./...` with no `-p` (`.github/workflows/ci.yml:112`), so two test binaries run at once on the private repository's two-core runner, and more on a laptop.
   - On the probe cluster, eight sessions running role statements on **distinct** roles ran 12,000 statements with no error. On the **same** role names they failed with `23505` and `XX000 tuple concurrently updated`. A GRANT on **one** schema or **one** database from parallel sessions failed with `XX000` even for distinct grantees. Neither class is retryable. Under one advisory lock, 19,200 statements ran clean.
   - Advisory locks are per database ("Advisory locks are local to each database", the `pg_locks` page; observed on the probe cluster).
   - No record mentions any of this (the record extraction). → decisions 2, 7.

5. **The local server trusts every login, and the two kinds of server answer a missing role differently.**
   - `pg_hba_file_rules` on this machine's server reads `trust` for local sockets, `127.0.0.1` and `::1`, so a wrong password logs in. CI's `postgres:17` image checks passwords on host connections when `POSTGRES_PASSWORD` is set (`ci.yml:91-94`; the image's documentation). A test that a wrong password is refused passes locally without testing anything.
   - A server that checks passwords answers a login as a role that does not exist with `28P01`, "password authentication failed", exactly as for a wrong password: it runs a mock authentication so as not to reveal which roles exist. A trusting server answers `28000`, "role does not exist" (the round-one trial, on both servers).
   - A NOLOGIN role is refused on either server, but on a server that checks passwords a role with no password is refused anyway, so a NOLOGIN test proves nothing there unless the role has a password (the round-one trial).
   - → decisions 11, 19.

6. **A password in DDL leaks, and a malformed verifier is silently accepted.**
   - `ALTER ROLE … PASSWORD $1` is refused (`42601`): the password is part of the statement text (the probe cluster).
   - With `log_statement = ddl`, the statement is logged verbatim. With logging off, a failing one is still logged under the default `log_min_error_statement = error`. Statements slower than `log_min_duration_statement` or `log_min_duration_sample`, or picked by `log_transaction_sample_rate`, are logged with their text, and `debug_print_parse`, `debug_print_rewritten` and `debug_print_plan` print a statement's parse tree with its constants (the Postgres 17 logging page). `pg_stat_statements` records the text when preloaded, and Railway's Postgres image preloads it (`init-ssl.sh` in Railway's postgres-ssl template). A superuser can switch off each of these for its own session, and `SET pg_stat_statements.track_utility = off` is accepted as a placeholder setting when the extension is not loaded (the probe cluster).
   - Postgres stores a SCRAM verifier "as-is regardless of `password_encryption`" (the `CREATE ROLE` page). A string with the verifier's shape whose keys are not 32 bytes is hashed as a plaintext password instead, with no error (the probe cluster).
   - → decision 5.

7. **A password change does not end a session.** A connection held across `ALTER ROLE … PASSWORD` kept working, and a role-in-database setting applies only to sessions started after it (the probe cluster; the `ALTER ROLE` page). → Ruling 2.

8. **What pgx offers at v5.10.0.**
   - A password is a field of the parsed configuration, with no callback (`github.com/jackc/pgx/v5@v5.10.0/pgconn/config.go:39`). `stdlib.GetConnector` and `stdlib.OpenDB` build a `database/sql` connector or handle from a parsed configuration, taken by value (`stdlib/sql.go:195`, `:228`), and `stdlib.OptionAfterConnect` runs a function on each new connection (`:152`). A hand-built configuration panics; it must come from `pgx.ParseConfig` (`conn.go:238`, `:252-255`).
   - A `driver.Connector` that tries one password and then another works through `sql.DB` (the probe cluster). A refused password reaches the caller as a `*pgconn.PgError` with code `28P01` through `errors.As` (`pgconn/errors.go:78`, `:92`). pgconn stops its own host fallbacks on `28P01`, `3D000` and `42501` (`pgconn/pgconn.go:273-288`). `database/sql` retries only `driver.ErrBadConn`.
   - pgx computes SCRAM only as a client, unexported (`pgconn/auth_scram.go:322`, `:353-370`). It normalises the password with SASLprep first, falling back to the raw string (`:195-201`), so a verifier computed from the raw password matches only when normalising leaves it unchanged. The standard library at the pinned Go has `crypto/hkdf` and `crypto/pbkdf2` (`$GOROOT/src/crypto/hkdf/hkdf.go:59`; `$GOROOT/src/crypto/pbkdf2/pbkdf2.go:40`; both since Go 1.24). A verifier computed from them was stored as-is, and pgx logged in with the plaintext (the probe cluster).
   - `ConnectError.Error()` names the user and database, never the password (`pgconn/errors.go:68-76`); `ParseConfigError` redacts it (`:140`). `ConnectError.Config` is exported and holds the password (`:62-65`).
   - → decisions 5, 11.

9. **The test helper and `config` disagree about `options`.** `dbtest` scopes each test through the URL's `options` parameter (`dbtest.go:131`), which `config` refuses (`config.go:419-423`), and `config` refuses every `PG` variable (`config.go:150-175`). So no test runs the instance on a URL `config` accepts (dw:184). A URL without a user makes pgx take the OS user and read `~/.pgpass` (dw:183). → decisions 3, 22.

10. **A missing grant misreads twice.** A failed version read becomes `database_unreachable` (`lifetime.go:110-113`; dw:183). Without USAGE on the schema, an unqualified `to_regclass('schema_applied')` returns NULL with no error, so `Recorded` returns "" and the copy reads `schema_behind` (the probe cluster). → decision 13.

11. **Railway injects a superuser URL with no TLS mode, and a pre-deploy step shares the instance's variables.**
    - Railway's Postgres template sets `DATABASE_URL` from `PGUSER`, the password and the private domain, with no `sslmode`; its user is `postgres`, the image's superuser (Railway's PostgreSQL guide and template repository).
    - "a pre-deploy command runs with the service's own variables, so it cannot keep the superuser URL off the instance"; "a one-shot service can use restart policy "Never""; "A reference variable orders the deploy, but it does not wait for the migration to finish" (reviews/review-round-3.md:11-12, :48).
    - The image's certificate is self-signed for `CN=localhost` (`init-ssl.sh` in Railway's postgres-ssl template), so `verify-full` against the private domain fails and `require` works.
    - The security review proposed: "The instance refuses to start if a superuser URL is present in its environment after bootstrap" (reviews/review-security-privacy.md:86). The spine did not carry the sentence; escalation 5 made the migrator a separate service so that the instance never holds it (memlog:62).
    - → decision 8; Owed, Story 2.9.

12. **Appendix C seals three keys, and schedules nothing that records a rotation.**
    - The Keys row: "ID-token signing keys, the member sign-in-token signing key and the operator-statement signing key, each sealed with the instance secret, with created and retired dates" (prd:1332).
    - No row schedules a role, a role password, the schema version, or a rotation record (prd:1297-1344). "Changing this appendix needs the owner's approval (D-12)" (prd:1299; D-12(7), prd:1007).
    - Every scheduled table arrives with Story 2.4 (epics:618; the one chain, epics:557); the keys' writers arrive with Stories 4.2, 4.4 and 6.3 (epics:898, :930, :1269). At this story nothing is sealed.
    - → Ruling 1; decision 12.

13. **The acceptance text and AD-20 name different fallbacks.** "the instance falls back to the previous secret for login until the rotation is recorded" (epics:606); "the instance falls back to the previous secret for login and unsealing until the migrator records the rotation" (spine:214). → Ruling 1; decision 21.

14. **The environment assertion follows one command by name.** `const instanceRoot = "cmd/instance"` (`server/cmd/seamcheck/environment.go:24`); a missing `cmd/instance` is a breach (`:37-43`). Ruling 2 bound "the instance and every package it imports" (2-2:719), and the readers it weighed did not include a migrator (2-2:747). A `cmd/migrate` would be unchecked. → decision 9.

15. **Where database code may live, and what a command may share.**
    - Only `storage` may import a Postgres driver, test files included (`server/cmd/seamcheck/main.go:190-221`).
    - Assertion 13 refuses any `storage` function that runs SQL without a `MemberID` parameter, except in three packages named by hand, which may not name the `members` table instead (`main.go:257-266`, `:397`). It sees SQL only as a call through a selector (`x.QueryContext(…)`); a call through a function value is not seen (the round-one trial).
    - `storage` may import only `core` and its own node; a command may not import another command (`server/cmd/seamcheck/layout.go:74-88`, `:181-186`). The instance's logger is in `package main` (`server/cmd/instance/logger.go`).
    - → decisions 1, 17.

16. **Nothing tests expand-only, and a text scan would miss contractions.** No test reads a migration for a drop or a rename. On the probe cluster a text scan for `DROP COLUMN` and `RENAME COLUMN` missed `ALTER TABLE t DROP x` and `RENAME x TO y` (the keyword `COLUMN` is optional), `DROP TYPE … CASCADE` and `DROP DOMAIN … CASCADE` dropping a column, and a `DO` block running `format(...)`. A comparison of `pg_attribute` before and after each migration caught every one. The runner takes any `fs.FS` (`schema.go:83`). → decision 18.

17. **Applied files' bytes are not pinned at build time.** `TestTheFirstMigrationIsTheTrackingTable` compares normalised SQL, so a comment edit to 0001 passes, and every database that applied 0001 then refuses to start with `ErrChanged` (`server/storage/schema/schema_test.go:178-186`; dw:49; 1-3:533). → "Settled by the record".

18. **denyscan reads Go comments as text.** Matching is "case-insensitive substring … Comments are text" (`ci/forbidden-dependencies.tsv:20-23`), and the ORM and migration rows include bare words (`:565-594`). A comment that names one fails the build. A package named `migrate` matches no row.

19. **CI reads no secret, and pins two of the test job's variables.** No `secrets.` or `vars.` expression may appear in the workflow (`server/cmd/requiredchecks/workflow_test.go:442-445`). `TestTheDatabaseFlagIsSet` requires `INSTANCE_REQUIRE_DB: '1'` and `DATABASE_URL: postgres://` in the test job (`:478-485`); nothing else in that job's environment is pinned. Every test secret is made by the test.

20. **"Without downtime" meets one replica.** The so-that: "I can rotate that secret without downtime" (epics:598). AD-24: Railway "accepts a few seconds of downtime per redeploy" (spine:238; memlog:61). That changing a hosting variable redeploys the service is Railway's behaviour, not something the record states. → Ruling 2.

21. **The pins lag the spine.** `go.mod` pins pgx v5.10.0 against the spine's v5.11.0, and Go 1.26.7 against toolchain 1.26.8 (dw:138; spine:286-287). Nothing here needs either to move.

22. **A re-seal by row position breaks on anything but a plain table, and on a second column.** A partition is itself an ordinary table, so a column is listed under the parent's name and the partition's; and `UPDATE parent … WHERE ctid = '(0,1)'` rewrote the row at that position in every partition (the round-one trial: `UPDATE 2`). A table with inheritance children behaves the same without `ONLY`. And an `UPDATE` moves its row to a new position, so a second `UPDATE` of the same row by its old position matches nothing (Postgres's MVCC; the round-two skeptic's trace). → decisions 12, 15.

23. **`DROP OWNED BY` defaults to RESTRICT.** It fails when a role's schema holds an object another role owns, and a `DROP ROLE` after it then fails too; the role outlives the test's schema, cluster-wide (the round-one trial: 42 leaked owner roles). → the test helper.

## Story

As an operator,
I want schema changes applied by a separate one-shot service holding the only superuser credential, and my instance to run as narrow roles derived from one secret,
So that a compromised instance cannot alter grants, triggers or chains, and I can rotate that secret without downtime.

## Acceptance Criteria

From epics:602-608. The numbers are this file's.

**Given** the new migration chain from Story 1.3
**When** `cmd/migrate` runs with the superuser URL

1. **AC 1.** It applies pending migrations, creates a NOLOGIN owner role for every table, function and trigger, creates the five serving login roles (conversation, identity, console, export, deletion) with passwords derived from the instance secret, records the schema version, and exits (AD-10, AD-20).
2. **AC 2.** The instance holds no superuser URL, opens one pool per serving role, and reports not-ready until the recorded schema version is at least the highest migration embedded in its binary (AD-20).
3. **AC 3.** With `INSTANCE_SECRET_PREVIOUS` set beside a new secret, the migrator's next run re-derives the role passwords and re-seals stored keys, and the instance falls back to the previous secret for login until the rotation is recorded; a test performs a rotation end to end (AD-20; NFR-8).
4. **AC 4.** Migrations are expand-only within a release, and a test fails on a migration that drops or renames a column (AD-8).
5. **AC 5.** No ORM or migration framework is added (AD-8; Story 1.5's scan).

**How each is read here.**
- **AC 1.** "A NOLOGIN owner role for every table, function and trigger" is one role that owns them all: "the tables, append functions and chain triggers it creates are owned by a NOLOGIN role" (spine:144). "Records the schema version" is the runner's `schema_applied` row (fact 2). "Exits" is exit status 0, or 1 with one named line.
- **AC 2.** "Holds no superuser URL" is three things: the instance has no variable that may carry a database credential; it refuses to start while any variable holds a Postgres URL with credentials (decision 8); and its roles cannot create roles or own anything (decision 6). The readiness half is Story 2.2's and is kept (fact 2); this story makes it true on the role pools, and a test runs the instance on a configuration that `config`'s own checks accepted (decision 22).
- **AC 3.** "Re-seals stored keys" is built over every column the schema names as sealed; none exists until Story 2.4, so the tests plant one (decision 12). "Until the rotation is recorded" is Ruling 1. "Without downtime" is Ruling 2.
- **AC 4.** "Within a release": the template has no release yet, so every migration is in the first, and the test refuses a drop, a rename or a change of type anywhere in the chain (decision 18).
- **AC 5.** The runner stays the hand-rolled one; denyscan's `orm-migration` rows hold it (fact 18; 1-5:769).

## The design, as this story leaves it

Written for the recommended options of Rulings 1 and 2. Where an option changes a task, the task says so.

```text
server/
  storage/secret/          # new: role passwords, SCRAM verifiers, seal and open; no SQL, no driver
  storage/roles/           # new: role names, the login connector with its fallback, the five pools; no SQL
  storage/migrate/         # new: the one-shot run
  storage/lifetime/        # Open takes the console pool; ErrLoginRefused; MigratorKey
  storage/dbtest/          # gains RolePrefix, BaseURL and RequirePasswordAuth
  storage/schema/          # unchanged code; new tests: expand-only, pins
  config/                  # the instance's database and secret variables, the credential refusal, LoadMigrator
  cmd/migrate/             # new: main.go (main, run, refused), logger.go
  cmd/instance/            # opens the pools; lifetime on the console pool; one new reason and two log lines
  cmd/seamcheck/           # assertion 13 exempts storage/migrate; assertion 19 follows cmd/migrate too
```

### `server/storage/secret` (new)

Pure derivation from the instance secret. Standard library only; no SQL, no driver. The labels below are fixed forever: changing one changes every password and every seal.

```go
// Secrets is the instance secret and, during a rotation, the secret before it.
type Secrets struct {
	Current  []byte
	Previous []byte // nil outside a rotation
}

var (
	ErrMalformed  = errors.New("secret: not a sealed value")
	ErrUnknownKey = errors.New("secret: sealed under a secret this process does not hold")
	ErrOpen       = errors.New("secret: the sealed value does not open")
)

func Password(secret []byte, role string) string
func Verifier(secret []byte, role string) string
func KeyID(secret []byte) []byte
func Seal(s Secrets, aad string, plaintext []byte) ([]byte, error)
func Open(s Secrets, aad string, sealed []byte) ([]byte, error)
func Reseal(s Secrets, aad string, sealed []byte) (out []byte, changed bool, err error)
```

- **`Password`** is `base64.RawURLEncoding` of `hkdf.Key(sha256.New, secret, nil, "instance role password v1 "+role, 32)`: 43 characters of `[A-Za-z0-9_-]`. SASLprep leaves such a string unchanged, so the verifier below matches what pgx sends (fact 8).
- **`Verifier`** is the SCRAM-SHA-256 verifier for that password:
  - salt = `hkdf.Key(sha256.New, secret, nil, "instance scram salt v1 "+role, 16)`;
  - salted = `pbkdf2.Key(sha256.New, Password(secret, role), salt, 4096, 32)`;
  - client key = HMAC-SHA-256(salted, `"Client Key"`); stored key = SHA-256(client key); server key = HMAC-SHA-256(salted, `"Server Key"`);
  - the result is `"SCRAM-SHA-256$4096:" + b64(salt) + "$" + b64(stored key) + ":" + b64(server key)`, with `base64.StdEncoding`.
  The salt is derived, not random, so a run with an unchanged secret sets the same verifier, and a run can tell a changed password from an unchanged one.
- **`KeyID`** is `hkdf.Key(sha256.New, secret, nil, "instance seal key id v1", 8)`.
- **The sealing key** is `hkdf.Key(sha256.New, secret, nil, "instance seal key v1", 32)`, used with AES-256-GCM.
- **`hkdf.Key` and `pbkdf2.Key` return an error** only for lengths this package never asks for, or under a FIPS-only mode it never runs in. An error panics, with a message saying so.
- **A sealed value** is `0x01`, then the sealing secret's key identifier (8 bytes), then a random 12-byte nonce, then the GCM output (ciphertext and 16-byte tag). The additional data is `aad`.
- **`Seal`** seals under `Current`.
- **`Open`**:
  - a value shorter than 37 bytes, or whose first byte is not `0x01`, is `ErrMalformed`;
  - the key identifier picks the secret: `Current`'s, or `Previous`'s when `Previous` is set; any other is `ErrUnknownKey`;
  - a GCM failure is `ErrOpen`.
  There is no trial decryption: the identifier says which secret sealed it (decision 21).
- **`Reseal`** opens the value. A value under `Current` comes back byte for byte, with `changed` false; one under `Previous` comes back sealed under `Current`, with `changed` true.
- The package declares no interface.

### `server/storage/roles` (new)

The role names, and the instance's side of logging in. It runs no SQL.

```go
// Prefix is the production prefix of every role name.
const Prefix = "instance_"

type Kind string

const (
	Owner        Kind = "owner"
	Conversation Kind = "conversation"
	Identity     Kind = "identity"
	Console      Kind = "console"
	Export       Kind = "export"
	Deletion     Kind = "deletion"
)

// Serving is the five serving roles, in this order.
func Serving() []Kind

// Name is a role's name under a prefix.
func Name(prefix string, k Kind) string

// ValidPrefix reports whether a prefix may name roles: Open and the migrator both check it.
func ValidPrefix(prefix string) bool

var ErrLoginRefused = errors.New("roles: the database refused the login")

type Pools struct{ /* one *sql.DB per serving role, and each pool's last-login flag */ }

// Open prepares one pool per serving role. It does not connect.
func Open(baseURL, prefix string, s secret.Secrets) (*Pools, error)

func (p *Pools) DB(k Kind) *sql.DB   // nil for Owner
func (p *Pools) UsingPrevious() bool // some pool's last successful login used Previous
func (p *Pools) Close() error
```

- **A prefix** matches `^[a-z][a-z0-9_]*_$` and is at most 48 bytes, which leaves room for the longest kind under Postgres's 63-byte limit.
- **`Open`** refuses a base URL that does not parse or that carries user information, and a prefix `ValidPrefix` refuses. Its errors are unnamed and carry no URL text.
- **Each role's connector** is built from the base URL with `url.UserPassword(Name(prefix, k), secret.Password(s.Current, Name(prefix, k)))` set as its user information (the password is derived from the role's full name, prefix included), then `pgx.ParseConfig`, then `stdlib.GetConnector(*cfg)`. With a user and a password in the URL, pgx reads neither the OS user nor `~/.pgpass` (fact 9). When `Previous` is set, a second connector is built the same way from `s.Previous`.
- **The fallback** is an unexported `driver.Connector`, `login{current, previous driver.Connector; …}`, which `Open` wraps in `sql.OpenDB`. Its `Connect`:
  - tries the current secret's connector; on success it records "current" for that pool;
  - on a `*pgconn.PgError` with code `28P01`, and only that code, tries the previous secret's connector when there is one; success records "previous";
  - returns a final `28P01`, or a `28000`, as `fmt.Errorf("%w: %w", ErrLoginRefused, err)`. A server that checks passwords answers a missing role with `28P01`, so before the migrator has run, the fallback is tried and refused too; a trusting server answers `28000` (fact 5);
  - returns any other error as it is. Codes `3D000` and `42501` are not password failures (fact 8).
- The pools set no connection cap and no lifetime. Nothing ever logs a connector's configuration: `ConnectError.Config` holds the password (fact 8).

### `server/storage/lifetime`

- **`func Open(db *sql.DB, key int64) *Holder`.** The holder pins its connection from the console role's pool, which `cmd/instance` owns. `SetMaxOpenConns(2)` goes, the error result goes (nothing can fail), and so does the blank driver import.
- **`Close() error`** discards the pinned connection, records `ErrClosed` and returns nil. It no longer closes the pool.
- **`ErrLoginRefused = errors.New("lifetime: the database refused the instance's login")`.** In `take`, a `db.Conn` error for which `errors.Is(err, roles.ErrLoginRefused)` holds records `ErrLoginRefused`; any other records `ErrDatabaseUnreachable`, as now.
- **A version read that fails is `ErrDatabaseUnreachable`, as now.** That includes a read refused because the console role lacks the grant. On a server that checks passwords this cannot follow a failed first run, since the roles then have no password and the login is refused first; it follows only a grant removed by hand, or a failed first run on a server that trusts every login.
- **`MigratorKey int64 = 0x6D69677261746F72`**, "migrator" in ASCII, beside `InstanceKey` (dw:173).
- The package comment says the pinned connection comes from the console role's pool.

### `server/storage/migrate` (new)

```go
// Schema is the production schema every table, function and trigger lives in.
const Schema = "instance"

type Options struct {
	SuperuserURL string
	Schema       string
	Prefix       string
	Secrets      secret.Secrets
	LockKey      int64
	LockWait     time.Duration
}

type Result struct {
	Applied  []string // migration files applied by this run, in order; returned with an error too
	Changed  int      // serving roles whose password this run changed
	Resealed int      // sealed values moved to the current secret
	Ended    int      // sessions ended because their role's password changed
	Version  string   // schema_applied's highest file name after the run
}

var (
	ErrUnreachable  = errors.New("migrate: the database cannot be reached")
	ErrNotSuperuser = errors.New("migrate: the database URL's role is not a superuser")
	ErrLockHeld     = errors.New("migrate: another migrator holds the lock")
	ErrName         = errors.New("migrate: a schema or role name is not a plain lower-case name")
	ErrSealedColumn = errors.New("migrate: a sealed column is not a bytea column of an ordinary table")
	ErrUnknownSeal  = errors.New("migrate: a sealed value is under a secret this run does not hold")
	ErrVerifier     = errors.New("migrate: a role's password was not stored as given")
)

func Run(ctx context.Context, o Options) (Result, error)
```

**`Run`, in order.** Each step's errors wrap a sentinel with `%w`; the runner's own errors (`schema.ErrChanged`, `schema.ErrOutOfOrder`, a migration's SQL error) are returned wrapped as they come.

1. **Names.** `o.Schema` matches `^[a-z][a-z0-9_]*$` and is at most 63 bytes, and `roles.ValidPrefix(o.Prefix)` holds, or `ErrName`. Identifiers are then written into statements double-quoted.
2. **Connect.** One `*sql.DB` on `o.SuperuserURL` with one pinned `*sql.Conn` for the whole run. A URL that does not parse, or a failure to connect, is `ErrUnreachable`.
3. **Superuser.** `SELECT rolsuper FROM pg_roles WHERE rolname = current_user` on the pinned connection; false is `ErrNotSuperuser` ("Settled by the record").
4. **The session's logging,** by `prepareSession` on the pinned connection, nine settings: `SET log_statement = 'none'`, `SET log_min_error_statement = 'panic'`, `SET log_min_duration_statement = -1`, `SET log_min_duration_sample = -1`, `SET log_transaction_sample_rate = 0`, `SET debug_print_parse = off`, `SET debug_print_rewritten = off`, `SET debug_print_plan = off`, `SET pg_stat_statements.track_utility = off` (fact 6).
5. **The lock.** `pg_try_advisory_lock(o.LockKey)` on the pinned connection, every 250 ms until `o.LockWait` has passed; then `ErrLockHeld`. The session lock lasts until the run's session ends.
6. **Roles and the schema, without passwords,** by `prepareRoles`, one transaction on the pinned connection:
   - the owner role: `CREATE ROLE "<prefix>owner" NOLOGIN` when `pg_roles` lacks it; then `ALTER ROLE … NOLOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS NOINHERIT CONNECTION LIMIT -1 VALID UNTIL 'infinity'`;
   - the schema: `CREATE SCHEMA IF NOT EXISTS "<schema>" AUTHORIZATION "<prefix>owner"`, then `ALTER SCHEMA "<schema>" OWNER TO "<prefix>owner"` (a test's schema already exists, made by `dbtest`);
   - each serving role, in `roles.Serving()` order: `CREATE ROLE "<name>" LOGIN` when `pg_roles` lacks it; `ALTER ROLE "<name>" LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS NOINHERIT CONNECTION LIMIT -1 VALID UNTIL 'infinity'`; `ALTER ROLE "<name>" IN DATABASE "<current_database()>" SET search_path = "<schema>"`; `GRANT USAGE ON SCHEMA "<schema>" TO "<name>"`;
   - every `pg_auth_members` row whose member is one of the six roles is revoked row by row with `REVOKE "<role>" FROM "<member>" GRANTED BY "<grantor>"` (from Postgres 16 a plain `REVOKE` removes only grants made by the current role); then `pg_auth_members` must hold none for the six, or the run stops;
   - no password is set here.
7. **The chain, as the owner.** A second `*sql.DB` on `o.SuperuserURL`, capped at one connection, opened through `stdlib.OpenDB` with `stdlib.OptionAfterConnect` running `SET ROLE "<prefix>owner"` and `SET search_path TO "<schema>"`. `schema.Apply` on it. Every table, function and trigger, `schema_applied` included, is the owner's from birth (fact 3). `Result.Applied` is what `Apply` returned, also when it returned an error.
8. **The rotation,** by `rotate(ctx, conn *sql.Conn, o Options, verifier func(secret []byte, role string) string) (changed []string, resealed int, err error)`, one transaction on the pinned connection; `Run` passes `secret.Verifier`, and `TestAMalformedVerifierIsRefused` another. Passwords and sealed values move together or not at all (Ruling 1):
   - **the sealed columns** (decision 15). Every attribute in `o.Schema` whose name ends in `_sealed` (`pg_attribute`, `attnum > 0`, not dropped; `right(attname, 7) = '_sealed'`), joined to its relation. The relations listed are tables, partitioned tables, materialised views and foreign tables: `relkind IN ('r', 'p', 'm', 'f')`. An index's, a view's or a composite type's columns carry the same names and are not listed (an index on a sealed column would fail at `LOCK TABLE`, and a view has no `ctid`). Of those listed, only a plain table qualifies: `relkind = 'r'`, not a partition (`relispartition`), with no inheritance parent or child (`pg_inherits`), and the column typed `bytea`. A `_sealed` column on any other listed relation (a partitioned table, a partition, an inheriting or inherited table, a materialised view, a foreign table), or of another type, is `ErrSealedColumn`, naming the table and column (fact 22). Then, per table in name order: `LOCK TABLE ONLY "<schema>"."<table>" IN EXCLUSIVE MODE`; one read, `SELECT ctid::text, <every sealed column> FROM ONLY "<schema>"."<table>"`; for each non-NULL value, `secret.Reseal(o.Secrets, table+"."+column, value)`. `secret.ErrUnknownKey` is `ErrUnknownSeal`, naming the table and column; any other error stops the run. Nothing is written yet;
   - **the passwords.** For each serving role: its verifier is computed once with `verifier(o.Secrets.Current, name)`; a verifier that does not match `^SCRAM-SHA-256\$4096:[A-Za-z0-9+/=]+\$[A-Za-z0-9+/=]+:[A-Za-z0-9+/=]+$` is `ErrVerifier`; `rolpassword` is read from `pg_authid`, and the role is `changed` when it differs; for a changed role, `ALTER ROLE "<name>" PASSWORD '<verifier>'`, then `rolpassword` is read back, and one that is not exactly the verifier sent is `ErrVerifier` (fact 6);
   - **the grant.** `GRANT SELECT ON "<schema>".schema_applied TO "<prefix>console"`;
   - **the writes.** For each row with at least one changed value, one statement sets every changed sealed column of that row: `UPDATE ONLY "<schema>"."<table>" SET "<a>" = $1, "<b>" = $2 … WHERE ctid = $n::tid`. It must report exactly one row, or the run stops (fact 22: a second statement by the old position would match nothing). `Result.Resealed` counts the changed values.
   - The transaction commits, and `Result.Changed` counts the changed roles. Any error rolls all of it back.
9. **Sessions.** When step 8 changed any role's password: `SELECT count(*) FILTER (WHERE pg_terminate_backend(pid, 5000)) FROM pg_stat_activity WHERE usename = ANY($1) AND pid <> pg_backend_pid()` with those roles' names. `Result.Ended` is the count (Ruling 2). A run that stops between step 8's commit and this step leaves those sessions open, and no later run ends them: the next run finds no password to change.
10. **The version.** `schema.Recorded` on the owner's handle is `Result.Version`.
11. **The end.** The pinned connection is discarded so that its session ends and the lock goes, and both handles close.

- `Run` writes nothing outside `o.Schema` except the roles, their settings and memberships, which are cluster objects. It grants nothing on the database or on `public` (fact 4).
- No role is named in a migration file: the names carry a prefix the tests vary, so every grant lives in `Run` (Owed, Story 2.5).
- Every statement that lists sealed columns is a selector call on a `*sql.Conn` or a `*sql.Tx`, never a function value, so assertion 13 sees it (fact 15).
- The package declares no interface. It imports `storage/schema`, `storage/roles`, `storage/secret`, pgx and pgx's `stdlib`, and not `storage/lifetime`: the lock key arrives in `Options.LockKey`, and `cmd/migrate` passes `lifetime.MigratorKey`.

### `server/storage/dbtest`

- **`RolePrefix(t testing.TB) string`** returns `"t<unix nanoseconds>_<0-999>_"`, a prefix no other test holds; it skips or fails as `Open` does. Its cleanup, on a fresh superuser connection: `pg_terminate_backend(pid, 5000)` for every session whose `usename` starts with the prefix; then, for every role whose `rolname` starts with it (`starts_with`, never `LIKE`, since `_` is a wildcard), `DROP OWNED BY "<role>" CASCADE` and `DROP ROLE "<role>"` (fact 23). A failure is reported with `t.Errorf`, naming the role. Cleanups run last first, so it is registered after `OpenWithURL`: the owner's schema goes with `DROP OWNED BY`, and `dbtest`'s own schema cleanup then finds nothing.
- **`BaseURL(t) string`** returns `DATABASE_URL` with its user information removed and its query reduced to `sslmode`, when present: the instance's database URL in a test. It skips or fails as `Open` does.
- **`RequirePasswordAuth(t testing.TB)`** makes a role with a password under its own prefix, and logs in as it with a wrong password. Then `decide(refused, required)`, where `refused` is that the login was refused with `28P01` and `required` is that `INSTANCE_REQUIRE_PASSWORD_AUTH` is non-empty, says `run`, `skip` or `fail`: refused is `run`; not refused and required is `fail`; not refused and not required is `skip`, with a message naming the variable. A login that fails for any other reason counts as not refused. The role is dropped.
- The package comment is rewritten: the package gives tests a private schema and roles under a private prefix, and runs schema and role statements and the probe's login, never a member-data statement. Its "seam 1" goes: a seam number is the archived business's identifier (dw:83; 2-2:64).

### `server/config`

**The instance's table.** `DATABASE_URL` leaves it. Three rows lead it, in this order, then the rest of Story 2.2's rows unchanged:

| Variable | Default | Required | Refused when |
|---|---|---|---|
| `INSTANCE_DATABASE_URL` | none | yes | Story 2.2's database rule refuses it; or its path is not `/` followed by one non-empty segment (the database's name) |
| `INSTANCE_SECRET` | none | yes | it is shorter than 32 bytes, or holds a byte outside `0x21`-`0x7E` |
| `INSTANCE_SECRET_PREVIOUS` | none: no rotation | no | as `INSTANCE_SECRET`; or it equals `INSTANCE_SECRET` |

- Story 2.2's database rule is unchanged: a lower-case `postgres://` or `postgresql://` scheme, a host, the three query keys, an `sslmode` word, and TLS unless the host is loopback.
- `Config.DatabaseURL` keeps its name and now holds this credential-free URL. `Config.Secret` is new: `SecretConfig{Current, Previous string}`.

**The credential refusal.** A new sentinel:
```go
ErrCredentialURL = errors.New("config: a variable holds a database URL with credentials")
```
- `load` becomes `load(lookup, environ, suppliers)`, with `environ func() []string`; `Load` passes `os.Environ`.
- After the dependency variables and before the table, every variable in the environment is read in name order. Its value, trimmed, is refused when it starts with `postgres://` or `postgresql://` compared case-insensitively, and either the part after `//`, up to the first `/`, `?` or `#`, holds an `@`, or its query holds a `user` or `password` key. The error names the variable.
- This covers `DATABASE_URL` under any name, and `INSTANCE_DATABASE_URL` carrying a user. A key and value string (`host=… password=…`) is outside it; Postgres hosts inject the URL form (fact 11).

**The migrator's configuration.**
```go
type MigratorConfig struct {
	DatabaseURL string // the superuser URL
	LogLevel    string
	Secret      SecretConfig
}

func LoadMigrator() (MigratorConfig, error) // loadMigrator(os.LookupEnv)
```
- `loadMigrator` refuses the dependency variables first, then walks its own table:

| Variable | Default | Required | Refused when |
|---|---|---|---|
| `DATABASE_URL` | none | yes | Story 2.2's database rule refuses it; or it carries no user name; or its path is not one database's name |
| `INSTANCE_SECRET` | none | yes | as for the instance |
| `INSTANCE_SECRET_PREVIOUS` | none | no | as for the instance |
| `INSTANCE_LOG_LEVEL` | `info` | no | as for the instance |

- It does not run the credential refusal: its one database variable carries the superuser's.
- The two secret rows and the log level share their check functions with the instance's table.
- The scope-word test reads the migrator's table and type as well.

### `server/cmd/migrate` (new)

- **`main.go`** holds `main`, `run` and `refused`, and every `context.Background()` the package needs.
  - `main`: `signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)`; `redirectStandardLog` first; `config.LoadMigrator()`; on an error, `refused` and exit 1. Otherwise the logger at the configured level, and exit with `run`'s result: 0, or 1.
  - `run(ctx, cfg config.MigratorConfig, log *slog.Logger, o options) error`, with `options{LockKey int64; LockWait time.Duration; Schema, Prefix string}`. `main` passes `lifetime.MigratorKey`, sixty seconds, `migrate.Schema` and `roles.Prefix`; tests pass a random key, a short wait, `dbtest`'s schema and a `RolePrefix`.
  - `run` calls `migrate.Run` and logs one `"applied"` line per file of `Result.Applied` (`file`), on success or failure. On success it then logs `"roles ready"` (`count`: the roles whose password changed), `"re-sealed"` (`count`), `"sessions ended"` (`count`) and `"migrated"` (`version`). On an error it logs one `"migration failed"` line with `reason`, a fixed word from the sentinel: `database_unreachable`, `not_superuser`, `lock_held`, `bad_name`, `sealed_column`, `unknown_seal`, `verifier_mismatch`, `changed_migration` (`schema.ErrChanged`), `out_of_order` (`schema.ErrOutOfOrder`), or `failed`. It adds `error`, the error's text, only for `changed_migration`, `out_of_order` and `failed`: the runner's errors name files, checksums and Postgres's message, never a credential.
- **`logger.go`** is its own copy of the instance's allow-list logger, with its own lists (decision 17):
  - keys: `error`, `reason`, `file`, `count`, `version`;
  - messages: `"configuration refused"`, `"applied"`, `"roles ready"`, `"re-sealed"`, `"sessions ended"`, `"migrated"`, `"migration failed"`, `"standard log output dropped"`;
  - the rest as the instance's: groups dropped, built-in keys kept only with values of their kind, any other message `"message withheld"`, the standard `log` package through one writer that logs the fixed line.

### `server/cmd/instance`

- `options` gains `Prefix string`; `main` passes `roles.Prefix`.
- **`run`**, after `wire`: `roles.Open(cfg.DatabaseURL, opts.Prefix, secrets)`, where `secrets` holds `cfg.Secret.Current` and, when set, `cfg.Secret.Previous`. Its error is logged as the fixed line `"database configuration refused"` with no text, as now. Then `lifetime.Open(pools.DB(roles.Console), opts.LockKey)`.
- **The stop order** is unchanged, and `"closed"` now follows `holder.Close()` and `pools.Close()`, in that order.
- **`maintain(ctx, holder, usingPrevious func() bool, retry, log)`** also reads `usingPrevious()` after each `Maintain`. When it becomes true it logs `"previous secret in use"`; when it becomes false after being true, `"previous secret no longer in use"`. Both join the fixed messages.
- **`reasonOf`** maps `lifetime.ErrLoginRefused` to `login_refused`.
- The start line is unchanged and logs nothing from the secret.

### The seam check

- **Assertion 13.** `storage/migrate` joins `storage/schema`, `storage/dbtest` and `storage/lifetime` under `checkHoldsNoMemberData`, and the comment above the list says why: the migrator's statements are role, schema and catalogue statements. `storage/roles` and `storage/secret` run no SQL and need no exemption.
- **Assertion 19.** The roots are `cmd/instance` and `cmd/migrate`. Each missing root is its own breach, and the walk runs from the roots that exist. `config` is left out as now. Its name becomes "the instance and the migrator read the environment only through config (AD-20)"; `TestTheRegistryCountIsPinned` names it by its constant and needs no edit.
- `registeredAssertions` stays 19.

## Settled by the record

Not put to the owner again.

- **The migrator is a separate one-shot service and the only holder of the superuser URL; the instance applies no migration** (spine:214; escalation 5, memlog:62; 2-2:374).
- **The migrator connects as a superuser.** AD-20 names "the Postgres superuser URL" (spine:214). The reconcile review asked that hosts restricting role creation be noted under Deferred with the Vercel and Cloudflare buttons (reviews/reconcile-ccr-rulings.md:186); the spine's Deferred defers the buttons (spine:404) without that note. The one thing new here is the check: a URL whose role is not a superuser stops the run with a named error.
- **One NOLOGIN role owns every table, function and trigger** (spine:144; memlog:64). The acceptance text's "a NOLOGIN owner role for every table, function and trigger" reads the same way.
- **Five serving roles, and only they derive passwords from the instance secret** (spine:138-144; reviews/review-round-3.md:44-60).
- **Ready means the recorded version is at least the expected one, and the version is the highest file name** (spine:214; dw:40; 2-2:375-376). Story 2.2 built it.
- **Every migration file's bytes are pinned in a test.** Story 1.3's review handed it to this story (dw:49; 1-3:533).
- **The prefix is `INSTANCE_`** (1-1b decision 2; 2-2:373).
- **The runner is not a migration framework** (AD-8, spine:126; `ci/forbidden-dependencies.tsv:562-564`).
- **0001 stays recorded although applying it changes nothing** (1-3 decision 7, 1-3:698; dw:40).

## Earlier instructions this story does not follow

- **AD-11's "migrator-owned" trigger** (spine:150). The migrator is not a role that can own anything; the owner role owns the triggers (AD-10, spine:144; epics:638 says "owner-role"). Story 2.5 builds them. No edit to the spine is made here.
- **AD-20's "until the migrator records the rotation"** (spine:214). Ruling 1.
- **The README's "Run the server", its configuration table and its claims about the environment** (`README.md:12-24`, `:51-73`). Rewritten in task H1.
- **`version_test.go`'s and the blank-database test's pins** do not change: this story adds no migration file.

## Tasks / Subtasks

### Preconditions

Stop and report if any of these fails.

- **P1.** `origin/main` is 05dc13f, or every file this story names is unchanged since it (`git diff 05dc13f origin/main -- server ci .github README.md`). If not, re-read what changed and report it before starting.
- **P2.** The owner's read is recorded in this file, with Rulings 1 and 2 taken.
- **P3.** `git config --get scaffold.archive`, run in a worktree of the main clone, prints the archive clone's path (`$ARCH`).
- **P4.** From `server/`, at the branch's base: `gofmt -l .` prints nothing; `go vet ./...` exits 0; `go test -count=1 ./...` exits 0 with the database; the seam check prints "all 19 seam assertions pass".
- **P5.** The module cache holds `github.com/jackc/pgx/v5@v5.10.0`, and `go.mod` still pins it.
- **P6.** `initdb`, `pg_ctl` and `psql` at Postgres 17 are on the path (the password run below).
- **P7.** Round three's trial tree (a detached worktree at 75816cb, the build that matched this text) may be kept by the session that created this file; a machine restart wipes it, and the commit stays in the repository. It is prior art only: diff it against this text before using any of it (2-1 and 2-2's records).

### Working rules

- **Where to work.** A new worktree, `$WT`, on a branch `story/2-3-the-migrator-and-the-roles` cut from `origin/main`. Record the commit as `$BASE`. Scratch files go under `$SCRATCH`, outside the tree.
- **Paths.** Write `$WT`, `$ARCH` and `$SCRATCH`, never literal paths. The paths on this machine carry the owner's name (1-7 Trap 1).
- **Commits.** One commit per group, staged by name, never with `git add -A`. Check `git branch --show-current` in the same command as each commit. Every commit passes `gofmt -l .`, `go build ./...`, `go vet ./...`, `go test -count=1 ./...` and the seam check as it stands at that commit.
- **Binaries.** Build only with `-o` into `$SCRATCH` (1-8:709).
- **Reading the check.** `go build -o "$SCRATCH/seamcheck" ./cmd/seamcheck`, then `"$SCRATCH/seamcheck" .; echo "exit $?"` from `$WT/server`.
- **Two databases.**
  - **The trust run.** The local server, a scratch database made for this story (`createdb s23_test`) and dropped after: `INSTANCE_REQUIRE_DB=1 DATABASE_URL="postgres://$(whoami)@localhost:5432/s23_test?sslmode=disable" go test -race -count=1 ./...`. The password tests skip here, by design.
  - **The password run.** A throwaway cluster that checks passwords, made under `$SCRATCH` and removed after:
    - `initdb -D "$SCRATCH/pg" -U s23 --auth=scram-sha-256 --pwfile=<a file holding a password you choose>`;
    - `LC_ALL=en_US.UTF-8 pg_ctl -D "$SCRATCH/pg" -o "-p 55432 -k /tmp" -l "$SCRATCH/pg.log" start`. The socket directory's path must stay short (macOS refuses a socket path over about 103 bytes, and `$SCRATCH` can be longer), and a shell with no locale stops the server at start;
    - `PGPASSWORD=<the password> createdb -h 127.0.0.1 -p 55432 -U s23 s23_test`, the variable for that one command only;
    - `INSTANCE_REQUIRE_DB=1 INSTANCE_REQUIRE_PASSWORD_AUTH=1 DATABASE_URL="postgres://s23:<the password>@127.0.0.1:55432/s23_test?sslmode=disable" go test -race -count=1 ./...`. No test may skip here;
    - at the end, `pg_ctl -D "$SCRATCH/pg" stop`, and remove the directory and the password file.
  - Never a database named `mentor_*`, and never the old local databases (2-2:408; 1-3:249).
  - Every run that a task records is a password run unless the task says otherwise; record both runs in I1.
  - At the end, no role whose name starts `t` followed by digits and `_` is left on either server (`SELECT rolname FROM pg_roles WHERE rolname ~ '^t[0-9]+_[0-9]+_'`).
- **Scans.** End every scan with `; echo "exit $?"`. Use `git grep -P` or `-F`, never `-E` with `\b`. Exclude with `':(exclude)…'`, never `:!`.
- **Identifiers.** Files this story creates carry no legal tag and no citation of the archived business's documents, rulings or story numbers (dw:83); in files it changes, the lines it writes follow the same rule. Re-cite to an FR, AD, D or CCR identifier only after reading it in the scaffold's PRD, spine or requirements file. Name no story in a comment. Never invent a citation.
- **Comments name no forbidden thing.** denyscan reads Go comments (fact 18). Say "a migration framework", never a product's name.
- **Test values.** No test value is key-shaped, and no tracked text holds a database URL with a password and a non-local host (denyscan's rules; 1-7:631). Test secrets are made by the test (`crypto/rand`, hex) or are plain words with a suffix and no space, at least 32 bytes, such as `LOGSCAN-SECRET-0001-xxxxxxxxxxxxxxxxxxxx`. No string starts `ak-`, `as-`, `wk-` or `ws-` followed by twenty letters or digits.
- **Locks.** Every test that runs the migrator passes a random `LockKey`, never `lifetime.MigratorKey`; every test that runs the instance passes a random `LockKey`, never `lifetime.InstanceKey` (2-2 Trap 1).

### Group A — `storage/secret` (AC 1, 3; decisions 5, 12, 21)

- [x] **A1.** `server/storage/secret/secret.go`, as specified.
- [x] **A2.** `secret_test.go`:
  - `TestEachRoleHasItsOwnPassword`: the six kinds' names under one prefix give six different passwords; one role under two secrets gives two;
  - `TestThePasswordIsASCII`: 43 characters, each in `[A-Za-z0-9_-]`;
  - `TestTheVerifierIsAFunctionOfTheSecretAndTheRole`: two calls agree; another role or secret differs; the result matches the verifier pattern;
  - `TestTheVerifierMatchesAnIndependentComputation`: a known-answer case for one fixed secret and role, computed once by an implementation that is not this one: Python's `hashlib.pbkdf2_hmac`, `hmac` and `hashlib.sha256`, with HKDF-SHA-256 written out with `hmac` (extract with 32 zero bytes as the salt, which is what Go's nil salt means; expand with the label as the info), and the same labels and steps. The script is recorded in the Dev Agent Record, not committed;
  - `TestASealedValueOpensOnlyForItsColumn`: sealed for `a.b_sealed`, it opens for that and is `ErrOpen` for `a.c_sealed`;
  - `TestAValueSealedUnderThePreviousSecretOpens`: sealed under `{A}`, it opens under `{B, A}`;
  - `TestAValueUnderAnUnknownSecretIsRefused`: sealed under `{A}`, it is `ErrUnknownKey` under `{C}` and under `{C, B}`;
  - `TestATamperedValueDoesNotOpen`: one flipped byte in the ciphertext is `ErrOpen`; 36 bytes, or a first byte of `0x02`, is `ErrMalformed`;
  - `TestResealLeavesACurrentValueAlone`: under `{A}`, `Reseal` returns the same bytes and `changed` false;
  - `TestResealMovesAPreviousValueToTheCurrentSecret`: sealed under `{A}`, `Reseal` under `{B, A}` returns `changed` true, its key identifier is `KeyID(B)`, and it opens under `{B}`. Its error check is `t.Errorf` and `return`, so that neutering it leaves the test returning, not panicking on a nil value;
  - `TestEachSecretHasItsOwnKeyID`.
- [x] **A3.** The commit checks. Commit.

### Group B — `storage/roles` (AC 2, 3; decisions 2, 11)

- [x] **B1.** `server/storage/roles/roles.go`, as specified.
- [x] **B2.** `roles_test.go`, internal, with stub connectors and no database. A stub's `Connect` returns a fixed error or a stub connection, and counts its calls. The tests build `login` from stubs directly, and read the flag through a `Pools` holding it.
  - `TestTheCurrentSecretIsTriedFirst`: the current stub succeeds; the previous stub is never called;
  - `TestThePreviousSecretLogsInWhenTheCurrentIsRefused`: current returns a `*pgconn.PgError` with code `28P01`; previous succeeds; `UsingPrevious` is true;
  - `TestThePreviousSecretIsTriedOnlyOnAnInvalidPassword`: for codes `28000`, `3D000` and `42501`, and for a plain error, the previous stub is never called, and the error comes back;
  - `TestARefusedLoginIsNamed`: `28P01` from both, `28P01` with no previous, and `28000` each satisfy `errors.Is(err, ErrLoginRefused)`; `3D000` does not;
  - `TestUsingPreviousFollowsTheLastLogin`: a previous login, then a current one, reads true, then false;
  - `TestTheBaseURLMayCarryNoCredentials`: `Open` refuses a base URL with a user, and one with a user and a password; it refuses a prefix with an upper-case letter, one without the trailing `_`, and one of 49 bytes.
- [x] **B3.** The commit checks. Commit.

### Group C — the migrator's package, and the test helpers (AC 1, 3; decisions 2 to 7, 12, 13, 15, 19; Rulings 1 and 2)

- [x] **C1.** `dbtest.RolePrefix`, `dbtest.BaseURL`, `dbtest.RequirePasswordAuth` and `decide`, as specified, with the package comment. `dbtest_test.go`:
  - `TestARolePrefixLeavesNoRole`: a subtest makes a role under a prefix and an object owned by the superuser in a schema the role owns; after the subtest, no role starts with the prefix;
  - `TestTheBaseURLCarriesNoCredentials`: it holds no `@` and no `options`;
  - `TestThePasswordVerdict`: `decide(true, false)` and `decide(true, true)` are `run`; `decide(false, true)` is `fail`; `decide(false, false)` is `skip`.
- [x] **C2.** `server/storage/migrate/migrate.go`, as specified.
- [x] **C3.** Assertion 13: `storage/migrate` joins the exemption, with `TestTheMigratorIsHeldToTheSchemaRunnersRule` (`server/cmd/seamcheck/migrate_test.go`): the lock query in `storage/migrate` passes; the same file naming the `members` table is red. Without this, C2 is red.
- [x] **C4.** `migrate_test.go`. `dbtest` imports neither `migrate` nor `roles`, so both internal and external tests may use it. Each test: `super, superURL := dbtest.OpenWithURL(t)`; its schema from `SELECT current_schema()`; `prefix := dbtest.RolePrefix(t)`; secrets made by the test; a random lock key; `LockWait` of five seconds.
  - `TestARunCreatesTheRolesAndOwnsEverything`, after one `Run`:
    - the owner role exists with `rolcanlogin` false;
    - each serving role exists with `rolcanlogin` true and `rolsuper`, `rolcreatedb`, `rolcreaterole`, `rolreplication` and `rolbypassrls` false;
    - none of the six is a member of any role;
    - the schema, `schema_applied`, and every relation, function and type in the schema belong to the owner;
    - each serving role has `USAGE` and not `CREATE` on the schema (`has_schema_privilege`, never an ACL string: they differ between versions);
    - the console role has `SELECT` and no `INSERT`, `UPDATE` or `DELETE` on `schema_applied`; the other four have none of them;
    - each serving role's `pg_db_role_setting` row for this database holds `search_path=<schema>` (Postgres stores it unquoted);
    - `Result.Version` is `schema.Expected()`, and `Result.Changed` is 5;
  - `TestTheOwnerCannotLogIn`: the test sets a password on the owner role, then logs in as it with that password; the login is refused, on either server (fact 5);
  - `TestAPasswordIsStoredAsTheVerifier`: each serving role's `pg_authid.rolpassword` equals `secret.Verifier(current, name)`;
  - `TestAMalformedVerifierIsRefused`: internal. After a `Run` under `{A}`, `rotate` runs with a verifier function returning `SCRAM-SHA-256$4096:AAAA$AAAA:AAAA`, which has the verifier's shape but keys that are not 32 bytes, so only the read-back can catch it; the result is `ErrVerifier`, and every `rolpassword` is still `A`'s verifier (the transaction rolled back);
  - `TestASecondRunChangesNothing`: a second `Run` with the same secret: `Applied` empty, `Changed` 0, `Resealed` 0, `Ended` 0, and every `rolpassword` unchanged;
  - `TestARunResetsTheServingRolesAttributes`: before `Run`, the test makes the conversation role with `CREATEROLE` and `CREATEDB`; after it, both are false;
  - `TestAStrayMembershipIsRevoked`: before a second `Run`, the test grants the owner role to the conversation role; after it, no membership remains;
  - `TestARunWithANewSecretEndsTheOldSessions` (Ruling 2, option A): after a `Run` under `{A}`, the test holds a connection as the console role from `roles.Open(dbtest.BaseURL(t), prefix, {A})` and runs a statement; `Run` under `{B, A}` has `Changed` 5 and `Ended` at least 1; the held connection's next statement fails;
  - `TestARunReSealsUnderTheCurrentSecret`: after a `Run` under `{A}`, the test makes a table `probe (v_sealed bytea, w text)` in the schema as the owner role (a `*sql.Conn`, `SET ROLE`, `RESET ROLE`) and inserts two rows sealed under `{A}` for `probe.v_sealed` and one NULL; `Run` under `{B, A}` has `Resealed` 2; each value's key identifier is `KeyID(B)` and opens under `{B}`;
  - `TestASealUnderAnUnknownSecretStopsTheRunBeforeAnyPasswordChanges`: as above, then `Run` under `{C}` is `ErrUnknownSeal` naming `probe.v_sealed`, and every `rolpassword` is still `A`'s verifier;
  - `TestASealedColumnMustBeBytea`: the superuser makes a table with `x_sealed text` in the schema before the first `Run`; `Run` is `ErrSealedColumn`;
  - `TestASealedColumnOutsideAPlainTableIsRefused`: four subtests, each with its own schema and prefix, in which the superuser makes, before the first `Run`: a partitioned table with `y_sealed bytea` and one partition; a table with `y_sealed bytea` and a child that inherits from it; a materialised view selecting a `bytea` column as `y_sealed`. Each of these `Run`s is `ErrSealedColumn`. The fourth makes a plain table with `y_sealed bytea` (no rows), an index on that column, and a view selecting it; its `Run` succeeds, because an index's and a view's columns are not listed;
  - `TestTheRunWaitsForTheLock`: the test holds `pg_advisory_lock(key)` on its own connection; `Run` with a `LockWait` of 500 ms is `ErrLockHeld` within two seconds; after the test releases it, `Run` succeeds;
  - `TestARunRefusesANonSuperuser`: the test makes a login role with a password under its prefix, without `SUPERUSER`; `Run` with that role's URL (`DATABASE_URL`'s host and database, that user and password) is `ErrNotSuperuser`;
  - `TestABadNameIsRefused`: a schema `Bad-Name`, and a prefix `x`, are each `ErrName`, before any connection. Its `SuperuserURL` names a closed loopback port, so that with the check skipped the run reads `ErrUnreachable` and makes no role the cleanup cannot find;
  - `TestTheMigratorsSessionLogsNoPassword`: internal. On one connection the test first sets each of the nine to a value that logs (`log_statement = 'all'`, `log_min_error_statement = 'info'`, `log_min_duration_statement = 0`, `log_min_duration_sample = 0`, `log_transaction_sample_rate = 1`, the three `debug_print_*` on, `pg_stat_statements.track_utility = on`), since most of the nine are already off by default and a test from the defaults could not fail; then `prepareSession`; then `SHOW` on the same connection reads `none`, `panic`, `-1`, `-1`, `0`, `off`, `off`, `off` and `off`;
  - `TestARowWithTwoSealedColumnsIsResealedWhole`: after a `Run` under `{A}`, a table `probe2 (v_sealed bytea, x_sealed bytea)` made as the owner, with one row sealed under `{A}` in both columns; `Run` under `{B, A}` has `Resealed` 2, and both values carry `KeyID(B)`;
  - `TestTheServingRolesLogInOnlyWithTheirPassword` (calls `dbtest.RequirePasswordAuth(t)` first): after a `Run` under `{A}`, each of the five pools from `roles.Open(base, prefix, {A})` pings; under `{B}`, the console pool's ping satisfies `errors.Is(err, roles.ErrLoginRefused)`; under `{B, A}`, it pings and `UsingPrevious` is true.
- [x] **C5.** The commit checks, both runs. Commit.

### Group D — configuration, the lifetime holder and the composition root (AC 2, 3; decisions 8, 10, 11, 13, 14, 16, 22)

These change together: the configuration's fields and `lifetime.Open`'s signature are read by `cmd/instance`.

- [x] **D1.** `config.go`: the instance's three new rows, `DATABASE_URL` out of the instance's table, `Config.Secret`, `ErrCredentialURL`, the `environ` parameter and the refusal, `MigratorConfig`, `LoadMigrator` and `loadMigrator`.
- [x] **D2.** `config_test.go`. Every test calls `load` or `loadMigrator` with a map; none reads the environment.
  - The test helpers change first: `base()` holds `INSTANCE_DATABASE_URL` as `postgres://localhost:5432/app` (no user: a user trips the credential refusal) and an `INSTANCE_SECRET`; the map's environ is passed too; the echoes table's `DATABASE_URL` row moves to `INSTANCE_DATABASE_URL`;
  - `TestTheDatabaseURL` now drives `INSTANCE_DATABASE_URL`, and adds: a path `/` → `ErrInvalid`; `/a/b` → `ErrInvalid`; no path → `ErrInvalid`;
  - Every test URL that carries a password uses a loopback host, or denyscan's database rule fires on the test file (1-7:631).
  - `TestACredentialURLAnywhereIsRefused`: `ErrCredentialURL` naming the variable for `DATABASE_URL=postgres://u:p@localhost/d`, for `OTHER_URL=postgresql://u@db.example.test/d`, for `X=POSTGRESQL://u:p@localhost/d`, for `Y=postgres://localhost/d?user=u&password=p`, and for `INSTANCE_DATABASE_URL=postgres://u@localhost/d`; accepted: `X=postgres://localhost/d`, `X=https://u:p@example.test/`, `X=postgres-notes`; two credential variables → the first by name is named;
  - `TestTheSecret`: 31 bytes, a space inside the value (values are trimmed), and a byte `0x80` in `INSTANCE_SECRET` → `ErrInvalid` naming it; 32 bytes accepted; the same three for `INSTANCE_SECRET_PREVIOUS`; a previous equal to the current → `ErrInvalid` naming `INSTANCE_SECRET_PREVIOUS`;
  - `TestARequiredVariableUnsetOrEmptyIsMissing`'s list becomes `INSTANCE_DATABASE_URL`, `INSTANCE_SECRET`, `INSTANCE_VENDOR_API_KEY`;
  - `TestTheMigratorsConfiguration`: `DATABASE_URL` unset → `ErrMissing`; without a user (`postgres://localhost/d`) → `ErrInvalid`; a non-loopback host without `sslmode` → `ErrInvalid`; `PGOPTIONS` set → `ErrDependencyVariable`; the secret rows as above; a valid set loads, with the log level's default;
  - `TestNoErrorHoldsTheValueItRefused` covers every new row and the credential refusal, each with its plant absent from the error. The plants are chosen so that each guard's mutation would accept them: `INSTANCE_SECRET` a 31-byte sentinel; `INSTANCE_SECRET_PREVIOUS` equal to the current secret; the credential refusal under `OTHER_URL`, a loopback URL whose password is the sentinel; the migrator's `DATABASE_URL` a loopback URL with no user whose database name is the sentinel;
  - `TestNoConfigurationKeyCarriesATenantScope` reads both tables and both types;
  - `TestTheDefaults` is updated for the new fields.
- [x] **D3.** `lifetime.go`: `Open(db, key)`, `Close`, `ErrLoginRefused`, `MigratorKey`, the comment. `lifetime_test.go`:
  - each test opens its handle with `sql.Open("pgx", url)` on `dbtest.OpenWithURL`'s URL (two holders on one schema need two handles) and passes it;
  - `TestReadyAfterCloseIsClosedAndTheLockIsFree` also checks that the handle still pings after `Close`;
  - new `TestARefusedLoginIsReportedAsSuch`: a handle from `sql.OpenDB` over a stub connector returning `fmt.Errorf("%w: x", roles.ErrLoginRefused)`; `Maintain` and `Ready` are `ErrLoginRefused`.
- [x] **D4.** `cmd/instance`: `options.Prefix`, the pools, the holder on the console pool, the stop order, `maintain`'s new parameter and its two log lines, `reasonOf`.
- [x] **D5.** `cmd/instance` tests:
  - a helper `migrated(t) (super *sql.DB, base, prefix, superURL, schema string)` in `instance_test.go` sets a test up; a test calls `migrate.Run` itself when it wants the schema. A `cmd` test may call `sql.Open("pgx", …)`: the storage packages it imports register the driver;
  - `testConfig(base string, s secret.Secrets)` fills `DatabaseURL` and `Secret`; `start` gains the prefix: `start(t, cfg, prefix, key)`. Tests with no database pass a fixed valid prefix, `t1_1_`;
  - `TestOneCopyBecomesReadyWhenTheSchemaIsApplied` keeps its name and builds its configuration with `config.Load` (decision 22): after its `dbtest` calls it sets `DATABASE_URL` to empty with `t.Setenv` (a credential URL there would be refused), sets `INSTANCE_DATABASE_URL` to `dbtest.BaseURL(t)`, `INSTANCE_SECRET` to a test secret and `INSTANCE_VENDOR_API_KEY` to a placeholder, the same way. It runs without `t.Parallel`. `/readyz` is 503 for twenty intervals before `migrate.Run`, and the captured log shows `reason=login_refused`; after it, 200 within ten intervals;
  - the two-copy, probe, stop-order and stop-step tests run `migrate.Run` first, and are otherwise unchanged;
  - `TestAnUnreachableDatabaseIsNotReadyAndDoesNotExit`'s URL loses its user;
  - `stop_test.go`'s `closedDatabase` becomes a base URL to a closed loopback port with no user; `TestAMaintainEndingAfterTheStopLogsNothing` opens its holder on `roles.Open(…).DB(roles.Console)` and calls `maintain` with its new parameter;
  - `TestTheLoginRefusalHasItsReason`: `reasonOf(lifetime.ErrLoginRefused)` is `login_refused`;
  - `main_test.go`: `valid()` sets `INSTANCE_DATABASE_URL` (a closed loopback port, no user) and `INSTANCE_SECRET`; `TestMainRefusesAMissingDatabaseURL` deletes and names `INSTANCE_DATABASE_URL`; new `TestMainRefusesACredentialURL` (`DATABASE_URL` holding a planted password sentinel: exit 1; stderr holds `credentials: DATABASE_URL"`, so that `INSTANCE_DATABASE_URL` cannot satisfy it; the sentinel absent) and `TestMainRefusesAShortSecret` (a 31-byte sentinel: named, absent);
  - `logscan_test.go` path 3 plants the secret and the previous secret as sentinels, and the code sentinel as the database's name in `INSTANCE_DATABASE_URL`; none appears.
- [x] **D6.** The commit checks, both runs. Commit.

### Group E — `cmd/migrate` and the environment assertion (AC 1; decisions 9, 17)

- [x] **E1.** `server/cmd/migrate/main.go` and `logger.go`, as specified.
- [x] **E2.** `main_test.go`, as the instance's: `TestMain` runs `main()` when `MIGRATE_TEST_RUN_MAIN` is `1`; each case runs the test binary under `exec.CommandContext` with a ten-second bound and an environment holding only what the case sets. Every case's `DATABASE_URL` names a closed loopback port, so that a mutation that lets a case through never runs the migrator against a real database with the production names. Each asserts exit status 1, the variable named on stderr, and the planted value absent:
  - `TestMainRefusesAMissingDatabaseURL`;
  - `TestMainRefusesADatabaseURLWithoutAUser`;
  - `TestMainRefusesADependencyVariable` (`PGOPTIONS`);
  - `TestMainRefusesAShortSecret`.
- [x] **E3.** `run_test.go`, with the database:
  - `TestARunLogsTheVersion`: `run` on a fresh schema and prefix returns nil; the captured log holds one `applied` line per row of `schema.History` on that schema, `roles ready count=5`, and `migrated version=<schema.Expected()>`;
  - `TestAFailedRunNamesItsReason`: a run while the test holds the lock key logs `migration failed reason=lock_held` and returns an error;
  - `TestTheMigratorLogsNoSecret`:
    - path 1, the logger: each plant below under its natural key (`secret`, `previous`, `password`, `verifier`, `url`) at the top level and in a group, under `msg`, `time` and `level`, and as a message of its own;
    - path 2, a run with a valid schema and prefix (so that it reaches the connection) on a closed loopback port whose URL carries the password plant;
    - path 3, a successful run;
    - the plants: the current and previous secrets; path 2's password; for path 3, the superuser URL's password when it carries one, and every serving role's password and verifier as `secret` derives them. None appears;
    - **controls:** path 1's `reason` plant appears; path 2's `reason=database_unreachable` appears; path 3's `migrated` line appears.
- [x] **E4.** Assertion 19: the two roots, as specified, and the comment above `registeredAssertions` (`server/cmd/seamcheck/main.go:578`), which calls assertion 19 "the instance reads the environment only through config", follows the new name. `environment_test.go` gains: `os.Getenv` in a new file `cmd/migrate/run.go` → red; `os.Getenv` in `storage/migrate` → red (reached from `cmd/migrate`); no `cmd/migrate` → red with its own detail, and a breach in a package `cmd/instance` reaches is still reported; `storage/dbtest` reading the environment → still clean.
- [x] **E5.** The seam check built and run: "all 19 seam assertions pass". The commit checks, both runs. Commit.

### Group F — a rotation, end to end (AC 3; decisions 11, 12, 16; Rulings 1 and 2)

- [x] **F1.** `server/cmd/instance/rotation_test.go`, `TestARotationEndToEnd`. It calls `dbtest.RequirePasswordAuth(t)` first. Secrets `A`, `B` and `C` are made by the test. Each instance copy runs `run` in a goroutine with its own captured log, a random lock key, and a `Retry` of 50 ms.
  1. `migrate.Run` under `{A}`.
  2. As the owner role, the test makes `rotation_probe (v_sealed bytea)` in the schema and inserts one value sealed under `{A}` for `rotation_probe.v_sealed`.
  3. A copy under `{B, A}` starts before any migrator run under `B`. It becomes ready, and its log holds `previous secret in use`.
  4. The test holds a connection as the console role under `{A}` and runs a statement.
  5. `migrate.Run` under `{B, A}`: `Changed` 5, `Resealed` 1, `Ended` at least 2.
  6. The held connection's next statement fails. A fresh pool under `{A}` alone is refused: `errors.Is(err, roles.ErrLoginRefused)`.
  7. Within ten intervals the copy's log holds `previous secret no longer in use`; then `/readyz` answers 200 within ten intervals (an earlier 200 can be the state from before the lost session).
  8. The probe's value carries `KeyID(B)` and opens under `{B}`.
  9. The copy stops. `migrate.Run` under `{B}`: `Changed` 0, `Resealed` 0, `Ended` 0. A copy under `{B}` becomes ready, and its log never holds `previous secret in use`; it stops.
  10. `migrate.Run` under `{C}` is `migrate.ErrUnknownSeal`, and the console role's `rolpassword` is still `B`'s verifier.
  Under Ruling 2 option B, steps 5 to 7 read: `Ended` 0; the held connection still works; the copy keeps `previous secret in use` until it stops, and step 7's line is not asserted.
- [x] **F2.** The commit checks, both runs. Commit.

### Group G — expand-only and the pins (AC 4; decision 18)

- [x] **G1.** `server/storage/schema/expand_test.go`:
  - `checkExpandOnly(ctx, db, source fs.FS, dir string) error` applies the chain's files one at a time with `apply` over a growing `fstest.MapFS`, on one private schema. Before each file after the first it snapshots `pg_attribute` for every ordinary or partitioned table in `current_schema()`: key `(attrelid, attnum)`, value `(relname, attname, format_type(atttypid, atttypmod))`, for `attnum > 0` and not dropped. After the file, every key of the snapshot must still exist with an equal value. A missing key and a changed value are each their own error, naming the file, the table and the column; a missing key is never compared against a zero value.
  - `TestTheChainOnlyExpands`: the embedded chain passes. With one file it compares nothing; it starts to bite at the second migration, and the plant tests below prove it now.
  - `TestExpandOnlyRefusesEachContraction`: a chain of 0001 (the tracking table, as the embedded one), 0002 (`CREATE TABLE probe (a int, b text)`, and a domain `d AS int` with `CREATE TABLE probe2 (m d)`), and one 0003 per subtest. Each is refused, naming 0003:
    - `ALTER TABLE probe DROP COLUMN b`; `ALTER TABLE probe DROP b`;
    - `ALTER TABLE probe RENAME COLUMN b TO c`; `ALTER TABLE probe RENAME b TO c`;
    - `ALTER TABLE probe RENAME TO probe_old`;
    - `ALTER TABLE probe ALTER COLUMN a TYPE bigint`;
    - `DROP TABLE probe; CREATE TABLE probe (a int, b text)`;
    - `DROP DOMAIN d CASCADE`;
    - `DO $$ BEGIN EXECUTE format('ALTER TABLE %I DROP COLUMN %I', 'probe', 'b'); END $$`.
  - `TestAnAdditionIsAnExpansion`: 0003 adding a column, a table and an index passes.
- [x] **G2.** `server/storage/schema/pins_test.go`, `TestEveryMigrationIsPinned`: a map of every migration file's SHA-256 over its bytes, starting with `"0001_schema_applied.sql": "3ba3fbce85860178c178de871c6d8360fb62755390ef18a5620c10497ea62fe1"`. Every embedded `.sql` file has a pin equal to its bytes' digest, and every pin names an embedded file. The comment says: a row is added with each migration, and never changed.
- [x] **G3.** The commit checks. Commit.

### Group H — the documents and CI (AC 1 to 5; decision 19)

- [x] **H1.** `README.md`:
  - "Run the server": a scratch database; then `go run ./cmd/migrate` from `server/` with `DATABASE_URL` (a local superuser URL) and `INSTANCE_SECRET`; then `go run ./cmd/instance` with `INSTANCE_DATABASE_URL` (the same host and database, no user), `INSTANCE_SECRET` and `INSTANCE_VENDOR_API_KEY`, in a shell where `DATABASE_URL` is not set; one line that the instance refuses a database URL with credentials in any variable; the lines about `PG` variables and Ctrl-C stay. The line "the migrator does not exist" goes. A secret can be made with `openssl rand -hex 32`.
  - "Configuration": "`config.Load` … No other code in the instance reads the environment" (`README.md:53`) becomes a sentence about both commands; the `~/.pgpass` sentence (`:55`) now concerns the migrator's `DATABASE_URL` without a password, since the instance's logins always carry one; the instance's table from this file, and a second table for the migrator; one paragraph on rotating the secret, in this order: set `INSTANCE_SECRET_PREVIOUS` to the old value and `INSTANCE_SECRET` to a new one on the instance; wait until it logs `previous secret in use`; then set the same two on the migrator, whose next run moves the roles and the sealed values to the new secret in one step and ends the old secret's sessions; once the migrator has logged `migrated` and the instance has logged `previous secret no longer in use` (or never logged `previous secret in use`), remove `INSTANCE_SECRET_PREVIOUS` from both. A variable shared by both services changes both at once, which breaks the order. Under Ruling 2 option B the signal is the migrator's `migrated` line alone.
  - "Test": one line that the password tests skip on a server that does not check passwords unless `INSTANCE_REQUIRE_PASSWORD_AUTH=1`, which CI sets.
- [x] **H2.** `.github/workflows/ci.yml`: the test job's `env` gains `INSTANCE_REQUIRE_PASSWORD_AUTH: '1'`. `TestTheDatabaseFlagIsSet` (`server/cmd/requiredchecks/workflow_test.go:478`) requires it in an `if` of its own, so that neutering it leaves the other two in place. `go test -count=1 ./cmd/requiredchecks/` passes.
- [x] **H3.** `deferred-work.md`: close dw:40, dw:49, dw:155, dw:183 and dw:184 with "**Closed by Story 2.3**" and what closed each (dw:183: the role URLs carry their user and password, and the console role is granted the read; a refused read still reads as `database_unreachable`, which on a server that checks passwords follows only a grant removed by hand); add every item of "Owed to later stories" under a new heading, each standing alone, without this file's fact or decision numbers.
- [x] **H4.** Commit.

### Group I — scans and proofs

- [x] **I1.** From `$WT/server`: `gofmt -l .`; `go build ./...`; `go vet ./...`; the trust run and the password run (record the skip count of each: the password tests skip on the trust run and nothing skips on the password run); the seam check; `go run ./cmd/denyscan ..`; `go run ./cmd/denyscan -history HEAD -exclude "$BASE" ..` (CI's form; `-history "$BASE"` alone would scan the base's own commits, not this branch's); the boundary gate built into `$SCRATCH` and run on `..` with the work staged. Record each result line, and the role check from the working rules.
- [x] **I2. The test census.** `go test -list '.*' ./...` at `$BASE` and at the tip, with the package beside each name. No test leaves.
- [x] **I3. The mutation table,** every row, (a) and (b), on the password run, recorded as "RED n | GREEN" or in the row's own words.
- [x] **I4. The identifier scan** over every file this story creates, and the lines it writes elsewhere: `git grep -n -P '\[LEG[A]L|[Cc]onstitution|[Aa]rchitecture §|§\s?\d|\bL[P]G\b|owner amendment|amendment [A-Z]\b|owner ruling|PRD (FR|§)|[Ss]tory \d+\.\d+|\bAR-\d|\bTK-[A-Z]|\b(NFR|FR|M|S|F|R|G|V|D)-\d|seam [1-6]\b' -- <the new files>; echo "exit $?"`, proven first to fire on a planted line. **Expected honest hits:** each re-cited FR, NFR, D or CCR identifier, listed with the line it was read at; nothing else. Then the archive's forms scan over the same paths.
- [x] **I5. The environment scan.** `git grep -n -P '\bos\.(Getenv|LookupEnv|Environ|ExpandEnv)\b' -- server ':(exclude)*_test.go'; echo "exit $?"` lists only `config`, `storage/dbtest`, the CI verdict command and the two gates.
- [x] **I6. The ORM scan.** `go run ./cmd/denyscan ..` above is the proof for AC 5; record that `go.mod` and `go.sum` did not change (`git diff --stat "$BASE" -- server/go.mod server/go.sum`).

### Group J — the record

- [x] **J1.** `sprint-status.yaml` and this file's status to `review`, the Dev Agent Record, the File List. Commit. Open the pull request.

### Review Findings

Code review, 2 October 2026, of b62d084 against fa1dbda (`main` after #127), the diff of #128; three layers: blind, edge-case, acceptance. 1 decision-needed, 9 patch, 7 defer, 15 dismissed. Decision 1 was taken as option A at the review, and is the tenth patch. The owner chose to apply every patch; all ten are applied in a115408.

**The review's evidence**, at a115408, from `$WT/server`: `gofmt -l .` empty; `go build ./...` and `go vet ./...` exit 0; the password run (a fresh `scram-sha-256` cluster) **563 passes, 0 skips**; the trust run 561 passes and the two password tests skipping by design; "all 19 seam assertions pass"; denyscan and the boundary gate clean; no test role left on either server. The census: 380 → 384 tests, no test leaves; new: `TestAPasswordUnderAnUnknownSecretStopsTheRun`, `TestASealedValueThatDoesNotOpenStopsTheRunBeforeAnyPasswordChanges`, `TestAShortSecretIsRefused`, `TestAConnectFailureAnywhereReadsAsUnreachable`.

**Mutation rows re-run at a115408**, the twelve the patches touched and seven new, each (a) and (b) on the password run as before:

| # | (a) | (b) | Note |
|---|---|---|---|
| 2 | RED 13 | RED 8 | A random salt now also trips the unknown-password guard on every second run: `TestAStrayMembershipIsRevoked`, `TestAPasswordUnderAnUnknownSecretStopsTheRun`, `TestARunWithANewSecretEndsTheOldSessions`, `TestARunReSealsUnderTheCurrentSecret`, `TestARowWithTwoSealedColumnsIsResealedWhole`, `TestASecondRunChangesNothing`, `TestAMalformedVerifierIsRefused` and `TestARotationEndToEnd` stop at `Run`. With every named assertion neutered, (b) stays red on the product's own guard: proven by (a), as row 12. |
| 13 | RED 2 | GREEN | as before |
| 14 | RED 1 | GREEN | as before |
| 15 | RED 1 | GREEN | the mutation re-keyed to the new `case "user", "password", "passfile"` |
| 16 | RED 1 | GREEN | (b) now also neuters the `passfile` case, which is a query case too |
| 21 | RED 3 | GREEN | as before |
| 25 | RED 1 | GREEN | (b) also neuters the new "members of the owner" assertion |
| 28 | RED 1 | GREEN | the test now holds A as the previous secret, so the read-back is reached |
| 29 | RED 2 | GREEN | the mutation re-worded: `changed` is appended before the `continue`, so the run reaches the assertions (`TestASecondRunChangesNothing`, `TestARotationEndToEnd` step 9: `Changed` 5 and `Ended` > 0); the earlier wording (`if false && stored == v`) now stops at the unknown-password guard |
| 31 | RED 3 | GREEN | the mutation re-keyed to skip all three refusal blocks; (b) also neuters row 57's assertion |
| 32 | RED 3 | GREEN | as before |
| 47 | RED 1 | GREEN | as before |
| 56 | RED 1 | GREEN | memberships *in* the six not revoked → `TestAStrayMembershipIsRevoked` ("1 roles are still members of the owner") |
| 57 | RED 1 | GREEN | `ErrSealedValue` not mapped → `TestASealedValueThatDoesNotOpenStopsTheRunBeforeAnyPasswordChanges` (both subcases read `failed`'s text) |
| 58 | RED 1 | GREEN | `Run` accepts a 31-byte secret → `TestAShortSecretIsRefused` |
| 59 | RED 1 | GREEN | `roles.Open` accepts a 31-byte secret → `TestTheBaseURLMayCarryNoCredentials` |
| 60 | RED 1 | GREEN | `passfile` not refused → `TestACredentialURLAnywhereIsRefused` (its `Z` case) |
| 61 | RED 1 | GREEN | the unknown-password check skipped → `TestAPasswordUnderAnUnknownSecretStopsTheRun` (the error, the `rolpassword` assertions, and `Changed` 0 on the follow-up run) |
| 62 | RED 1 | GREEN | `unreachable` returns the error unchanged → `TestAConnectFailureAnywhereReadsAsUnreachable` |

Rows 48 to 52 (the seam check) were not re-run: no file the check reads changed in a way that touches them.

- [x] [Review][Patch] (Decision 1, option A taken 2 October 2026) A migrator run without `INSTANCE_SECRET_PREVIOUS` whose stored verifiers match neither secret rewrites every password — `rotate` changes a role's password whenever the stored verifier differs from the current secret's, so a mistyped `INSTANCE_SECRET` on the migrator (and no previous) moves all five roles to the typo; the instance under the real secret reads `login_refused` until the operator works out which secret the database now holds and supplies it as the previous one. `ErrUnknownSeal` is the only guard, and it fires only once a sealed value exists (none until Story 4.2). Ruled: a stored verifier that matches neither the current nor the previous secret stops the run before any password changes, with a named reason (`ErrUnknownPassword`, `unknown_password`), as `ErrUnknownSeal` does for values. [server/storage/migrate/migrate.go:423]
- [x] [Review][Patch] The `failed` reason logs the error's text, and an owner-pool connect failure's text names the superuser and the host (`failed to connect to \`user=… database=…\`: <host>`): a `*pgconn.ConnectError` anywhere in `Run`'s errors should read as `ErrUnreachable`, and log-scan path 3 should also assert the superuser URL's user name is absent [server/storage/migrate/migrate.go:137; server/cmd/migrate/main.go:90]
- [x] [Review][Patch] `prepareRoles` revokes the memberships the six roles hold, not the memberships *in* them: `GRANT "<prefix>owner" TO someone` is never listed, never revoked, and the "none remain" check passes, so `someone` can `SET ROLE` to the owner of every table; revoke both directions and plant the reverse grant in `TestAStrayMembershipIsRevoked` [server/storage/migrate/migrate.go:286]
- [x] [Review][Patch] A sealed value that does not open (`secret.ErrOpen`, or `ErrMalformed` for an empty or foreign `bytea`) stops every future run under the catch-all reason `failed`, and nothing names the row's column: give it a sentinel, `ErrSealedValue`, and the reason `sealed_value`, naming the table and column; the run still stops [server/storage/migrate/migrate.go:395]
- [x] [Review][Patch] `migrate.Run` and `roles.Open` accept an empty secret, from which HKDF derives five deterministic passwords; only `config` stands in the way: refuse a `Current` shorter than 32 bytes in both [server/storage/migrate/migrate.go:92; server/storage/roles/roles.go:77]
- [x] [Review][Patch] The credential refusal ignores a `passfile` query key (`postgres://host/d?passfile=…` names a credential file) [server/config/config.go:492]
- [x] [Review][Patch] `RequirePasswordAuth`'s failure says "the server accepted a wrong password" when the probe's login failed for another reason; say what the probe saw [server/storage/dbtest/dbtest.go:311]
- [x] [Review][Patch] `TestARotationEndToEnd` step 2 inserts the sealed value as the superuser, where the story says "as the owner role" [server/cmd/instance/rotation_test.go:63]
- [x] [Review][Patch] The Story 2.9 owed item in deferred work lost its clause "and runs Postgres 18 while CI's test job runs 17" [_bmad-output/implementation-artifacts/deferred-work.md:210]
- [x] [Review][Patch] The Dev Agent Record names 93c8c6a as the tip and the Change Log omits the record commit (beef692) and the merge of `main` (b62d084); the tree under `server`, `README.md` and `.github` is unchanged since 93c8c6a, which the record should say [_bmad-output/implementation-artifacts/2-3-the-one-shot-migrator-and-the-five-database-roles.md:982]
- [x] [Review][Defer] A migration file containing `RESET ROLE`, `SET ROLE` or `SET SESSION AUTHORIZATION` runs the rest of the chain as the superuser; `OptionAfterConnect` sets the role once per connection and nothing scans the SQL for these [server/storage/migrate/migrate.go:127] — deferred to Story 2.5, which writes the next migrations
- [x] [Review][Defer] Objects already in the schema and owned by another role (hand-made DDL) are neither reassigned to the owner nor named; a later migration that touches one fails as `failed` with a permission error [server/storage/migrate/migrate.go:243] — deferred to Story 2.4
- [x] [Review][Defer] The migrator reads a refused superuser login (a wrong password, a missing role) as `database_unreachable`; the instance distinguishes the two, the migrator does not [server/storage/migrate/migrate.go:102] — deferred to Story 2.9
- [x] [Review][Defer] Every sealed value of the schema is re-sealed in memory, and every sealed table locked, before any write [server/storage/migrate/migrate.go:356] — deferred to the first story that writes a sealed key (Stories 4.2, 4.4, 6.3)
- [x] [Review][Defer] An instance whose `INSTANCE_DATABASE_URL` names a different database from the migrator's `DATABASE_URL` on the same cluster logs in (roles are cluster-wide) but has no `search_path`, so it reads `schema_behind` for ever with nothing pointing at the database name [server/storage/migrate/migrate.go:270] — deferred to Story 2.8
- [x] [Review][Defer] `dbtest.BaseURL` reduces the query to `sslmode`, so a developer's socket URL (`?host=/var/run/postgresql`) makes every instance test dial TCP localhost without a message naming the dropped key [server/storage/dbtest/dbtest.go:240] — deferred to the next story that touches `dbtest`
- [x] [Review][Defer] No subprocess test runs `cmd/migrate`'s `main` to exit 0, or to exit 1 with a `migration failed` line; `main_test.go` covers configuration refusals only [server/cmd/migrate/main_test.go] — deferred to Story 2.9's smoke test

## Guards made to fail on purpose — the mutation table

Each row runs twice:
- **(a)** the product is mutated, and the named guard must fail;
- **(b)** the guard is neutered, with the mutation kept, and the run must go green.

The guard in (b) is the test assertion or the seam-check limb that caught (a), never the product. A row whose (b) cannot go green proves nothing.

- Mutations are made in the working tree and restored. Nothing is committed.
- A neutering makes the failing assertion or the breach unreachable and leaves every other statement in place: a constant-false condition around the `t.Fatal`/`t.Error` call or the statement that appends the breach. Never delete code, and never wrap a `continue` or a `return` that the test needs (2-2's review).
- A mutation or neutering that does not compile reads red falsely. Build after each. A bare `return true` fails `go vet`; write `if len(x) >= 0 { return true }`. A mutation that removes a variable's last use keeps `_ = x`.
- A mutation that a later statement undoes reads green: mutate every place that sets the property (row 23).
- "The check" is the built seam check on `$WT/server`.
- Where one mutation fails more than one assertion, (b) neuters every one, and the record lists them. Where the failing assertion is a helper call that both acts and asserts (`eventually`, `within`, a `refusal` helper), the neutering wraps the call; where table-driven cases share one assertion, it neuters that assertion for the named cases with a case condition, or for all of them with a constant false, wrapping only the `t.Errorf` and never the `continue` after it (`TestNoErrorHoldsTheValueItRefused` reads the error after that `continue`, and would panic on a nil one); where one condition joins several values, the neutering is a constant false on the named limb (`… || (res.Ended < 2 && false)`), or on the whole condition when every limb is named. The record says which. Where a row names a scope, (a) and (b) run in that scope; the record still lists what the full suite showed.
- Every row runs on the password run.

| # | (a) Mutation | Expected red | (b) Neutering |
|---|---|---|---|
| 1 | `Password` ignores the role | `TestEachRoleHasItsOwnPassword`, `TestTheVerifierMatchesAnIndependentComputation` | both |
| 2 | `Verifier` draws a random salt | `TestTheVerifierIsAFunctionOfTheSecretAndTheRole`, `TestTheVerifierMatchesAnIndependentComputation`, `TestAPasswordIsStoredAsTheVerifier`, `TestASecondRunChangesNothing`, `TestAMalformedVerifierIsRefused` (its `rolpassword` assertion), `TestASealUnderAnUnknownSecretStopsTheRunBeforeAnyPasswordChanges` (its `rolpassword` assertion), `TestARotationEndToEnd` (step 9's `Changed`, step 10's `rolpassword`) | every one |
| 3 | `Verifier`'s stored key is the client key, not its SHA-256. Scope: `./storage/secret ./storage/migrate`, `-run '^(TestTheVerifierMatchesAnIndependentComputation\|TestTheServingRolesLogInOnlyWithTheirPassword)$'` | both | both. (Across the full suite every test that logs in as a serving role is red too, and a neutered held-connection check panics on a nil connection: the scope keeps (b) honest.) |
| 4 | `Seal` and `Open` pass no additional data | `TestASealedValueOpensOnlyForItsColumn` | that assertion |
| 5 | `Open` accepts only the current secret's key identifier. Scope: `./storage/secret` | `TestAValueSealedUnderThePreviousSecretOpens`, `TestResealMovesAPreviousValueToTheCurrentSecret` | both. (Across the full suite `Run` refuses with `ErrUnknownSeal` in the migrator and rotation tests.) |
| 6 | `Reseal` re-seals a value already under the current secret | `TestResealLeavesACurrentValueAlone`; `TestARotationEndToEnd` (step 9's `Resealed`) | both |
| 7 | the fallback runs on any error | `TestThePreviousSecretIsTriedOnlyOnAnInvalidPassword` | its call-count and error assertions |
| 8 | the fallback never runs | `TestThePreviousSecretLogsInWhenTheCurrentIsRefused`, `TestUsingPreviousFollowsTheLastLogin`, `TestTheServingRolesLogInOnlyWithTheirPassword`, `TestARotationEndToEnd` (step 3's readiness and line, step 5's counts, step 7's line) | every one |
| 9 | `UsingPrevious` is never set | `TestThePreviousSecretLogsInWhenTheCurrentIsRefused`, `TestUsingPreviousFollowsTheLastLogin`, `TestTheServingRolesLogInOnlyWithTheirPassword`, `TestARotationEndToEnd` (step 3's line, step 7's line) | every one |
| 10 | a `28000` is not read as a refused login | `TestARefusedLoginIsNamed` | its `28000` case |
| 11 | `take` reads a refused login as an unreachable database | `TestARefusedLoginIsReportedAsSuch`; `TestOneCopyBecomesReadyWhenTheSchemaIsApplied` (its `login_refused` line) | both |
| 12 | `rotate` writes each changed column by its own `UPDATE` at the row's old position, and accepts a statement that matched no row | `TestARowWithTwoSealedColumnsIsResealedWhole` | its key-identifier assertions. (With the one-row check kept, the run itself stops: that is the product's own guard, proven by (a) alone.) |
| 13 | the credential refusal reads only `DATABASE_URL` | `TestACredentialURLAnywhereIsRefused` (its other-name cases); `TestNoErrorHoldsTheValueItRefused` (its other-name echo) | every one |
| 14 | the credential refusal compares the scheme case-sensitively | `TestACredentialURLAnywhereIsRefused` | its upper-case case |
| 15 | the credential refusal needs a password, not a user | `TestACredentialURLAnywhereIsRefused` | its user-only cases |
| 16 | the credential refusal ignores the query | `TestACredentialURLAnywhereIsRefused` | its query case |
| 17 | the secret's length is not checked | `TestTheSecret`, `TestTheMigratorsConfiguration`, `TestNoErrorHoldsTheValueItRefused`; `TestMainRefusesAShortSecret` in both commands | every one |
| 18 | a previous secret equal to the current one is accepted | `TestTheSecret`, `TestTheMigratorsConfiguration`, `TestNoErrorHoldsTheValueItRefused` | every one |
| 19 | the migrator's `DATABASE_URL` needs no user | `TestTheMigratorsConfiguration`, `TestNoErrorHoldsTheValueItRefused`; `cmd/migrate`'s `TestMainRefusesADatabaseURLWithoutAUser` | every one |
| 20 | `loadMigrator` skips the dependency variables | `TestTheMigratorsConfiguration`; `cmd/migrate`'s `TestMainRefusesADependencyVariable` | both |
| 21 | the instance's `load` skips the credential refusal | `TestACredentialURLAnywhereIsRefused`, `TestNoErrorHoldsTheValueItRefused`; `TestMainRefusesACredentialURL` | every one |
| 22 | the owner's pool omits `SET ROLE` | `TestARunCreatesTheRolesAndOwnsEverything` (ownership) | its ownership assertions |
| 23 | the owner's `CREATE ROLE` and its reset `ALTER ROLE` both say `LOGIN` | `TestARunCreatesTheRolesAndOwnsEverything` (owner limb); `TestTheOwnerCannotLogIn` | both |
| 24 | the serving roles' `ALTER ROLE` omits `NOCREATEROLE` | `TestARunResetsTheServingRolesAttributes` | its `CREATEROLE` assertion |
| 25 | memberships are not revoked, and the check that none remains is skipped | `TestAStrayMembershipIsRevoked` | that assertion |
| 26 | the serving roles' `search_path` is not set | `TestARunCreatesTheRolesAndOwnsEverything` (setting limb); `TestOneCopyBecomesReadyWhenTheSchemaIsApplied`; the two-copy, probe, stop-order and stop-step tests; `TestARotationEndToEnd` | every one |
| 27 | the console role is not granted `SELECT` on `schema_applied` | `TestARunCreatesTheRolesAndOwnsEverything` (grant limb); `TestOneCopyBecomesReadyWhenTheSchemaIsApplied`; the two-copy, probe, stop-order and stop-step tests; `TestARotationEndToEnd` | every one |
| 28 | `rotate` skips the read-back | `TestAMalformedVerifierIsRefused` | its `ErrVerifier` and `rolpassword` assertions |
| 29 | `changed` is always true | `TestASecondRunChangesNothing`; `TestARotationEndToEnd` (step 9's `Changed`) | both |
| 30 | sessions are never ended (Ruling 2 A) | `TestARunWithANewSecretEndsTheOldSessions`; `TestARotationEndToEnd` (step 5's `Ended`, step 6's held connection, step 7's line) | every one |
| 31 | a sealed value that does not open is skipped, not refused | `TestASealUnderAnUnknownSecretStopsTheRunBeforeAnyPasswordChanges`; `TestARotationEndToEnd` (step 10) | every one |
| 32 | `rotate` writes no re-sealed value | `TestARunReSealsUnderTheCurrentSecret`, `TestARowWithTwoSealedColumnsIsResealedWhole`; `TestARotationEndToEnd` (step 8, and step 9's migrator run, which then refuses the unmoved value) | every one |
| 33 | a sealed column's type is not checked | `TestASealedColumnMustBeBytea` | that assertion |
| 34 | of the listed relations, every one qualifies: no relkind, partition or inheritance test | `TestASealedColumnOutsideAPlainTableIsRefused` (its three refusal subtests) | their assertions |
| 35 | the run takes no lock | `TestTheRunWaitsForTheLock`; `cmd/migrate`'s `TestAFailedRunNamesItsReason` | both |
| 36 | the superuser check is skipped | `TestARunRefusesANonSuperuser` | its `ErrNotSuperuser` assertion |
| 37 | `prepareSession` does not set `log_min_error_statement` | `TestTheMigratorsSessionLogsNoPassword` | that assertion |
| 38 | the name check is skipped | `TestABadNameIsRefused` | both of its cases |
| 39 | the expand-only check compares keys, not values | `TestExpandOnlyRefusesEachContraction`: the two rename-column subtests, the rename-table subtest and the type subtest | those subtests' assertions |
| 40 | the expand-only check skips (`continue`) a key missing after the file | `TestExpandOnlyRefusesEachContraction`: the two drop subtests, the drop-and-recreate subtest, the domain subtest and the `DO` subtest | those subtests' assertions |
| 41 | 0001's first comment line gains a word | `TestEveryMigrationIsPinned` | its digest assertion |
| 42 | `reasonOf` has no `login_refused` | `TestTheLoginRefusalHasItsReason`; `TestOneCopyBecomesReadyWhenTheSchemaIsApplied` | both |
| 43 | `run` drops `cfg.Secret.Previous` | `TestARotationEndToEnd` (step 3's readiness and line, step 5's `Ended`, step 7's line) | every one |
| 44 | `maintain` never logs the previous-secret lines | `TestARotationEndToEnd` (its log assertions) | every one |
| 45 | the migrator's logger admits every key | `TestTheMigratorLogsNoSecret` path 1 | that path's assertion |
| 46 | `run` logs the superuser URL under `error` on a failed connection | `TestTheMigratorLogsNoSecret` path 2 | that path's assertion |
| 47 | `decide` skips when the flag is set | `TestThePasswordVerdict` | its `fail` case |
| 48 | a new file `cmd/migrate/run.go` holding `var _ = os.Getenv("X")` | the check: exit 1 | assertion 19's breach statement |
| 49 | `os.Getenv("X")` in `storage/migrate/migrate.go` | the check: exit 1 | assertion 19's breach statement |
| 50 | `cmd/migrate` removed | the check: exit 1, "there is no cmd/migrate" | assertion 19's missing-root breach |
| 51 | a statement naming `members` in `storage/migrate` | the check: exit 1 | the `checkHoldsNoMemberData` breach |
| 52 | the clean tree | exit 0 | — (a clean-case row) |
| 53 | `INSTANCE_REQUIRE_PASSWORD_AUTH` removed from the test job | `TestTheDatabaseFlagIsSet` | its new `if` |
| 54 | the listing includes indexes and views | `TestASealedColumnOutsideAPlainTableIsRefused` (its fourth subtest) | that subtest's assertion |
| 55 | `prepareSession` sets only `log_min_error_statement` | `TestTheMigratorsSessionLogsNoPassword` (its other eight settings) | those eight assertions |

## Dev Notes

### Governing documents, read at these versions

- **The architecture spine,** `_bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md` at 05dc13f. The layer table spine:44; AD-8 spine:126; AD-10 spine:134-144; AD-11 spine:150; AD-20 spine:210-214; AD-24 spine:238; the conventions spine:264-280; the pins spine:286-296; the seed's `cmd/migrate` spine:362.
- **The PRD,** archived. Appendix C prd:1297-1344, its Keys row prd:1332; D-12(7) prd:1007; NFR-4 prd:1036; NFR-8 prd:1040; FR-84 and FR-85 prd:703-707.
- **The spine's decision log and reviews,** archived: memlog:20, :40, :61, :62, :64; reviews/review-security-privacy.md:78-86; reviews/review-round-3.md:11-12, :44-60; reviews/review-round-2.md:159-165; reviews/reconcile-ccr-rulings.md:186.
- **`docs/companion-chatbot-requirements.yaml`.** No requirement names roles, keys or rotation; CCR-21 (`:215-224`) is the isolation gate's, Story 2.5's.

### What this story is, and is not

It is: the migrator; the six roles and their attributes; the passwords and their rotation; the sealed-value format and the re-seal; the instance's five pools and its fallback login; the lifetime holder on the console role; the credential refusal; expand-only and the pins; two seam-check changes.

It is not:
- any scheduled table, or the schema gate (Story 2.4);
- any grant beyond schema `USAGE` for the five and `SELECT` on `schema_applied` for the console; the append functions, triggers, chains, or the isolation gate (Story 2.5);
- a typed store (the first story that writes a scheduled table);
- any writer of a sealed key (Stories 4.2, 4.4, 6.3);
- the Railway template, its services and variables (Story 2.9);
- a new CI job, a new migration file, or a change to `go.mod`.

### Traps

1. **Roles are cluster-wide.** Two tests with one prefix collide with errors no retry fixes (fact 4). Every test that makes roles takes `dbtest.RolePrefix(t)`.
2. **A GRANT on a shared object collides too.** Never grant on the database or on `public` from a test or from `Run`; parallel tests on the one database fail with `tuple concurrently updated` (fact 4).
3. **The local server accepts any password, and answers a missing role differently.** A test that a password is refused proves nothing there; it calls `dbtest.RequirePasswordAuth(t)`. A server that checks passwords answers a missing role with `28P01`, a trusting one with `28000` (fact 5).
4. **A malformed verifier is stored as a password, silently.** Read it back (fact 6).
5. **`ALTER ROLE … PASSWORD` takes no bind parameter.** The verifier is written into the statement; check its characters first. The plaintext never is.
6. **Without `USAGE`, `to_regclass` returns NULL with no error,** and readiness reads `schema_behind` (fact 10).
7. **A password change keeps old sessions alive,** and a role-in-database setting reaches only new sessions (fact 7). A test that a new password works opens a new pool.
8. **`ConnectError.Config` holds the password.** Log an error's text, never its configuration (fact 8).
9. **`LIKE` treats `_` as a wildcard.** Match role names with `starts_with`.
10. **`DROP OWNED BY` needs `CASCADE`** when another role's object sits in a schema the role owns (fact 23).
11. **`dbtest`'s URL carries `options`.** It is fine for the migrator's superuser URL in a test: `Run` sets its own `search_path`. The instance's test URL comes from `dbtest.BaseURL`.
12. **A `cmd/instance` or `cmd/migrate` test may not import a Postgres driver** (assertion 12 binds test files). `roles` and `dbtest` register what it needs.
13. **`dbtest` imports neither `migrate` nor `roles`,** so both internal and external tests of `migrate` may import it.
14. **Comments are scanned by denyscan** (fact 18).
15. **`gofmt` realigns neighbours** after a removed field.
16. **A dropped column stays in `pg_attribute`** as `........pg.dropped.N........` with `attisdropped`; filter it. And a key missing from a map compares unequal to every value, so "compare values" alone hides "the key is gone" (row 40).
17. **A mutation a later reset restores reads green** (row 23).
18. **The password cluster's socket path and locale** (the working rules).
19. **SQL through a function value is invisible to assertion 13** (fact 15).

### Testing standards

- `-count=1` on every run.
- A planted seam test asserts the breach's assertion name.
- Every absence test has a control.
- Every test that runs the migrator or the instance cleans up its roles through `dbtest.RolePrefix`.

### Previous story intelligence

- **Story 2.2** built readiness, the lifetime lock, the logger's allow-list and the subprocess test of `main`. Its traps 1 to 18 still hold. Its review found a mixed-case scheme read by pgx as key and value pairs; the credential refusal compares the scheme case-insensitively for that reason.
- **Story 2.1** bound every command to the `cmd` node and test files to the graph (2-1 decision 1).
- **Story 1.3** kept the runner and wrote 0001 as the tracking table, held equal by a normalised comparison; this story adds the byte pin it owed.
- **Story 1.6**: a new CI check is a job, a row and a `needs:` entry in one commit. This story adds none.

### Git intelligence

The last commits are Story 2.2's create, development and review. They added `config`'s table, `storage/lifetime`, `transport/health.go`, `cmd/instance`, and assertion 19. No commit has touched `storage/schema/sql/`.

### Project Structure Notes

- `cmd/migrate` is the Structural Seed's one-shot migrator (spine:362).
- `storage/secret`, `storage/roles` and `storage/migrate` sit in the `storage` node, which may import only `core` and itself (`layout.go:83`).

### References

- Acceptance text: epics:594-608. Epic 2: epics:555-557.
- AD-8, AD-10, AD-11, AD-20, AD-24: as above.
- The record owed here: dw:40, :49, :155, :183, :184; 1-3:533, :648; 1-5:769; 2-2:688-692, :549-550.

## Owed to later stories

- **Story 2.4.**
  - The scheduled tables live in the schema `instance`, owned by the owner role, because migrations run as it.
  - A sealed column is named `<name>_sealed`, typed `bytea`, in a plain table: not partitioned, not a partition, not part of an inheritance tree. The migrator finds the Keys row's sealed keys by that name and refuses anything else. The convention fails open: a sealed column named otherwise is never re-sealed. The schema gate refuses an Appendix C sealed field that breaks it, and Story 2.4's create-story prepares the spine changeset that adds the convention to the Consistency Conventions ("Exact column names are the architecture's", prd:1299).
  - The schema gate's subject is the schema `instance`; `schema_applied` is still unscheduled (dw:41).
  - Assertion 13's member-data limbs are re-keyed to the schedule (dw:122).
- **Story 2.5.**
  - No migration file names a role: role names carry a prefix the tests vary. Every grant on a table or function is made by the migrator, after the chain, and the migrator revokes a grant it no longer makes.
  - The console role's `SELECT` on `schema_applied` and the five roles' schema `USAGE` are grants AD-10 does not list; the isolation gate allows exactly these two.
  - New functions grant `EXECUTE` to PUBLIC by default; the chain revokes it. Definer functions pin their own `search_path`.
  - A grant on the database or on `public` from parallel tests fails with `tuple concurrently updated`.
  - Assert grants with `has_*_privilege`, never ACL strings, which differ between Postgres versions.
  - "Migrator-owned" in AD-11 means owned by the owner role.
  - No UPDATE-refusing trigger on a table with a `_sealed` column: the migrator's re-seal updates it.
- **The first story that writes a sealed key (Stories 4.2, 4.4, 6.3).** Seal with `secret.Seal` under the current secret, with `"<table>.<column>"` as the additional data. A value written under the old secret by an old process after the migrator's run is moved on the next run while `INSTANCE_SECRET_PREVIOUS` is still set. The migrator's `LOCK TABLE ONLY … IN EXCLUSIVE MODE` runs with no `lock_timeout`, so an instance transaction left open on a sealed table holds the migrator at the lock; that story keeps such transactions short or sets a bound.
- **The first story that uses a second pool.** `Pools.UsingPrevious` is any pool's last login; a pool that logged in on the previous secret and then idles keeps it true. Make the flag reflect open connections, or read only the pools in use.
- **The first story that writes a scheduled table.** The first typed store, and the assertion 11 limb that holds `storage` to "built only by its `New…` or `Open…` function" (dw:122).
- **The first story that hardens assertion 13.** SQL run through a function value (`q := conn.QueryContext; q(…)`) is not seen.
- **Story 2.8, a suggestion for its read.** The console shows readiness's `login_refused`, and "previous secret in use", with the instruction to remove `INSTANCE_SECRET_PREVIOUS` once it reads false. This adds to Story 2.8's acceptance text, so it is the owner's to take.
- **Story 2.9.**
  - The migrator is a separate Railway service with restart policy Never: a pre-deploy command would put the superuser URL in the instance's environment (reviews/review-round-3.md:12). A reference variable orders the deploys but not the migration's end (reviews/review-round-3.md:11, :48); readiness is the safeguard.
  - The migrator's `DATABASE_URL` is Postgres's own with `?sslmode=require` added: Railway's has none, and `config` refuses a non-loopback host without it. `verify-full` cannot pass the image's `CN=localhost` certificate.
  - The instance's `INSTANCE_DATABASE_URL` is composed from the private domain and the database name, with `sslmode=require`, never from Postgres's `DATABASE_URL`.
  - `INSTANCE_SECRET` is generated once by the template. It is set on each service, not shared between them: a rotation changes the instance's first and the migrator's after the instance logs `previous secret in use` (Ruling 2), and a shared variable changes both at once. Whatever reference variable orders routine deploys (migrator before instance) must not carry `INSTANCE_SECRET` or `INSTANCE_SECRET_PREVIOUS`: a rotation needs the instance first.
  - The smoke test runs the migrator before the instance, and runs Postgres 18 while CI's test job runs 17.
- **Story 5.2.** Under Ruling 2 option A, a statement in flight on a session the migrator ends fails once; the session path retries or reports it.
- **Story 11.4.** The setup agent walks the rotation as the README's paragraph says (epics:1950).
- **Out of this milestone: other Postgres hosts.** The migrator needs a superuser to read `pg_authid`, end other roles' sessions and switch off its own statement logging. A host without one (reviews/reconcile-ccr-rulings.md:186) needs another way to tell a changed password from an unchanged one.
- **Any story that adds a migration** adds its pin to `pins_test.go`, and runs it under the expand-only test.
- **Any story whose Go code takes an advisory lock** declares its key in `storage/lifetime/lifetime.go` (dw:173); `MigratorKey` is there.

## Owner rulings taken at the read — 1 October 2026

- **Ruling 1, option A.** No separate record of a rotation: the migrator's one transaction, which moves every role password and every sealed value to the new secret together or not at all, is the record. Appendix C does not change. Rejected: a rotation row (an Appendix C amendment); a record outside a table.
- **Ruling 2, option A.** A run that changes a role's password ends that role's open sessions. "Without downtime" is read as: a copy holding the new secret beside the old one never loses the ability to log in, given the order the README sets (the instance first, the migrator second). Rejected: leaving the sessions alone; leaving them with a thirty-minute connection lifetime.
- **The twenty-two engineering decisions** are endorsed as one batch, as listed.

What this fixes in the tasks: every task, test and mutation row written for an option is carried out for A and A; the other options' text is retained as put and is not carried out.

## For the owner's read — two rulings, twenty-two decisions

Retained as put. Every item was taken above.

### (a) The rulings, one at a time

**Ruling 1: what records a rotation** (facts 12, 13).

AD-20: "the instance falls back to the previous secret for login and unsealing until the migrator records the rotation" (spine:214). Nothing in the schedule can hold such a record: Appendix C has no table for it, and changing Appendix C needs your approval (prd:1299).

- **Option A (recommended): no separate record; the migrator's one transaction is the record.**
  - One transaction sets every role's password from the new secret and moves every sealed value to it. Either all of it happens or none does.
  - From the commit, a login with the new secret succeeds, so new logins stop falling back then; one login that straddles the commit can be refused once. Sessions already open on the previous secret end straight after the commit under Ruling 2 option A, and live on under option B.
  - Unsealing opens each value with the secret its identifier names. After the commit every stored value names the new secret, so the previous secret opens nothing more, unless an old process writes under it after the commit; the next run moves such a value while `INSTANCE_SECRET_PREVIOUS` is still set.
  - **Cost:** nothing in the database says "rotation complete". The record is the role passwords and the values' key identifiers, which Appendix C does not schedule either (fact 12). The signal to remove the previous secret is the migrator's `migrated` line, then the instance's `previous secret no longer in use`, or no instance line at all if it never fell back (it started after the migrator's run). Appendix C does not change.
- **Option B: a rotation row.** The migrator writes the current secret's key identifier and the time to a one-row table; the instance, once logged in, reads it and stops opening values under the previous secret's identifier. Login still falls back on a refused password: the instance must log in before it can read the row.
  - **Cost:** an Appendix C amendment for your approval, and a row in Story 2.4's schema gate. In return, the console (Story 2.8) can show "rotation complete" from the database. This story is regenerated around the new table before development.
- **Option C: a record outside a table,** in a schema comment or a database setting.
  - **Cost:** one more unscheduled value whose only job is to repeat what the role passwords already say, plus a read by the instance; a database setting is readable by every role. Option A's record is also unscheduled cluster state, so option C adds a second copy, not a new kind of thing. Not recommended.

**Ruling 2: does a rotation end the sessions opened with the old secret?** (facts 7, 20).

Postgres keeps a session alive after its role's password changes. The so-that asks for a rotation "without downtime" (epics:598). AD-24 accepts "a few seconds of downtime per redeploy" (spine:238), and on Railway changing a hosting variable redeploys the service.

- **Option A (recommended): yes. The migrator ends every session of each role whose password it changed.**
  - "Without downtime" is then read as: a copy of the instance holding the new secret beside the old one never loses the ability to log in, before, during or after the migrator's run, except for one login that straddles the commit (Ruling 1). The redeploy's few seconds are AD-24's.
  - That holds only if that copy is serving before the migrator's run commits, so the README gives the order: set both variables on the instance; wait for `previous secret in use`; then set them on the migrator.
  - **Cost:**
    - during the run that rotates (not every run), the instance's connections drop once; its readiness can read not-ready for up to one check interval, five seconds in production; a statement in flight fails once (Story 5.2);
    - if the rotating run commits while the copy serving holds only the old secret (both services changed at once, or the migrator first), that copy loses every session and cannot log in until its replacement is ready: downtime beyond AD-24's few seconds;
    - a migrator that stops between its commit and ending the sessions leaves them open, and no later run ends them.
- **Option B: no. Sessions are left alone.**
  - **Cost:** a session opened with a leaked secret keeps working after the rotation, for as long as it stays connected. The instance's pools set no connection lifetime, so that can be indefinitely. The instance's own lifetime connection also stays on the old secret, so `previous secret no longer in use` never appears; the signal to remove it is the migrator's `migrated` line alone. In return, a copy still on the old secret when the migrator runs keeps serving on the sessions it already has.
- **Option C: no, but the pools retire connections after thirty minutes.** The pools set `SetConnMaxLifetime(30 * time.Minute)`; the end-to-end test reads as under option B.
  - **Cost:** the instance's pooled sessions age out, but not the lifetime lock's connection, which is pinned and never returns to the pool (`$GOROOT/src/database/sql/sql.go:1171-1185`): it stays on the previous secret until the copy restarts, so, as under option B, `previous secret no longer in use` never appears. A session someone else opened with the leaked secret does not age out either.

### (b) Engineering decisions to endorse as one batch

1. **Three new packages under `storage`.** `secret` derives and seals and runs no SQL; `roles` names the roles and logs in and runs no SQL; `migrate` is the one-shot run, and joins the schema runner's rule in the seam check (it may not name the member table). Only `storage` may hold database code (fact 15).
2. **Role names are a prefix and a kind.** Production uses `instance_owner`, `instance_conversation` and so on; every test takes its own prefix and drops its roles at the end, because roles are cluster-wide (fact 4). **Cost:** instances on one Postgres cluster share role names, so they must share one secret and rotate together. And because the tests vary the names, no migration file can name a role: every grant in AD-10's list (Story 2.5) is made by the migrator in Go, so the migration files alone no longer describe the database.
3. **Everything lives in one schema, `instance`, owned by the owner role, and each serving role's search path is set to it.** The instance names no schema and needs no `options` in its URL, which `config` refuses (fact 9); the tests use the same mechanism with their private schemas.
4. **Migrations run as the owner role.** The migrator switches to it before applying the chain, so every table, function and trigger is the owner's from birth (fact 3). Anything that needs a superuser cannot be a migration.
5. **Passwords never reach the database in plain text.**
   - Each role's password is derived from the instance secret by HKDF, with its own label. This was the security review's proposal (reviews/review-security-privacy.md:86).
   - The migrator sends Postgres the SCRAM verifier, computed in Go, then reads it back.
   - It switches off, for its own session, the nine settings that would put a statement's text in the server's log or statistics (fact 6).
   - The verifier's salt is also derived from the secret, so an unchanged secret sets an unchanged verifier. A routine deploy's migrator run therefore changes no password and ends no session.
6. **The migrator resets every role's attributes on every run, and revokes every membership the six hold.** That is what "cannot alter grants, triggers or chains" rests on.
   - The owner cannot log in.
   - No serving role can create roles or databases, bypass row security, replicate, become another role, expire, or run out of connections.
   - From Postgres 16 a membership must be revoked naming who granted it. The migrator does so row by row, and checks that none is left.
7. **One migrator at a time.** It takes an advisory lock, declared beside the instance's, and waits up to sixty seconds for it.
8. **The instance's database variable carries no credentials, and the instance refuses to start while any variable holds a Postgres URL with credentials.**
   - `INSTANCE_DATABASE_URL` names the host and the database; the instance adds each role's name and password itself. `DATABASE_URL` becomes the migrator's.
   - The refusal goes further than the security review's proposal: it refuses any Postgres URL with a user or password, in the address or the query, under any variable name.
   - **Cost:** another integration's Postgres URL with credentials cannot sit in the instance's environment. A developer's shell with a database URL exported cannot start the instance, as with the `PG` variables today.
9. **The migrator reads its configuration through `config`, and the seam check's environment rule follows the migrator as well as the instance.**
   - Ruling 2 of Story 2.2 bound "the instance and every package it imports" (2-2:719). The readers it weighed did not include a migrator, which did not exist yet. This widens it to the one other deployed service, which holds the most powerful credential.
   - "Every package" stays rejected. Pull this out if you read that ruling as exhaustive.
10. **The instance secret is at least 32 printable characters without spaces; the previous one follows the same rule and must differ.**
11. **The instance tries the current secret first, and the previous one only when the database says the password is wrong.** A refused login is its own readiness reason, `login_refused`, not "unreachable". A server that checks passwords answers a missing role as a wrong password, so before the migrator's first run the fallback is tried and refused too (fact 5).
12. **Sealed values are built now, though nothing is sealed yet.** The acceptance text asks for the re-seal.
    - The format is AES-256-GCM, with a key and key identifier derived from the secret, and the table and column as additional data.
    - A column is sealed when its name ends in `_sealed`, in a plain table (decision 15).
    - The tests plant sealed columns.
    - **Cost:**
      - the format and its labels are fixed before anything uses them;
      - the naming convention fails open, so a sealed column named otherwise is never re-sealed (Story 2.4's gate and the spine changeset close this);
      - one sealing key serves every column. The security review asked for "a distinct label … per key-sealing purpose" (reviews/review-security-privacy.md:86). The additional data binds each value to its table and column, which is what a label per purpose would do, and keeps one key identifier per secret.
13. **The instance's lifetime connection is the console role's,** granted read on the schema version table, the one table grant it needs. The console role already writes the instance's own events (AD-10), and Story 2.2 asked this story to choose (2-2:690). **Cost:** a version read refused for want of that grant still reads as "unreachable". On a server that checks passwords it can follow only a grant removed by hand, because a failed first run leaves the roles without passwords and the login is refused first.
14. **Readiness proves the console role's login.** The migrator sets all five passwords in one transaction, so a console login proves the secret all five derive from. A role whose login alone fails is found at its first use.
15. **The re-seal reads and writes plain tables only, and each row once.** A `_sealed` column must sit in a table that is not partitioned, not a partition and not part of an inheritance tree, read and written with `ONLY`; each changed row is written by one statement setting all its changed columns, which must report exactly one row (fact 22). **Cost:** a sealed key can never live in a partitioned table (Owed, Story 2.4). The foreign-table limb has no test: making a foreign table needs an extension.
16. **The instance says when it is running on the previous secret,** in one log line when that starts and one when it stops, so the operator knows when to remove it.
17. **The migrator has its own copy of the instance's allow-list logger.** A command may not import another command (fact 15), and a shared logger package would sit in `infra`, whose packages the spine lists as mail, GitHub and the IP database (spine:42, :360). **Cost:** two copies of a security filter, about eighty lines each, which can drift.
18. **Expand-only refuses any dropped, renamed or retyped column anywhere in the chain.** No release exists yet, so every migration is in the first. The test compares the catalogue before and after each file, which a text scan cannot (fact 16). **Cost:** the first story that needs to remove a column defines what a release is.
19. **Tests that prove a password is refused need a server that checks passwords.** They skip on one that does not, unless a new flag is set; CI sets it, and its shape test requires it. This machine's server trusts every login (fact 5).
20. **Nothing else moves.** No CI job, no migration file, no grant on the database, no change to `go.mod`.
21. **Unsealing never guesses.** A sealed value names the secret that sealed it, so the instance and the migrator open it with that one. The previous secret opens only values whose identifier names it; after the migrator's commit none remains (Ruling 1). AD-20's "falls back … for login and unsealing" holds without trying both.
22. **One test runs the instance on a configuration `config.Load` itself accepted.** It sets the variables with `t.Setenv` and empties `DATABASE_URL`, so `config` gains no second entry point (fact 9; AD-20 prevents "a second configuration source"). **Cost:** that test cannot run in parallel, and a developer's shell holding another credential URL or a `PG` variable fails it, naming the variable, as the instance itself would.

### (c) Steps of your own

None for the build.

## Dev Agent Record

### Agent Model Used

Claude Opus 5.5 (`claude-opus-5-5`), 1 October 2026, through bmad-dev-story.

### Debug Log References

**Where it was built.** Worktree `$WT` on `story/2-3-the-migrator-and-the-roles`. #127 (this file's own pull request) was still open, so the branch was cut from `origin/story/2-3-create-story` (a86f644), stacked on it, not from `origin/main`; `$BASE` for every scan is 05dc13f, `origin/main`, so the scans cover the story's own two commits too. Merge #127 first, alone.

**Preconditions.**
- P1: `origin/main` is 05dc13f; `git diff 05dc13f origin/main -- server ci .github README.md` empty.
- P2: the owner's read is recorded (Rulings 1 A and 2 A; twenty-two decisions endorsed).
- P3: `git config --get scaffold.archive` prints the archive's path.
- P4 at 05dc13f: `gofmt -l .` empty; `go vet ./...` exit 0; `go test -count=1 ./...` exit 0 (trust run); "all 19 seam assertions pass".
- P5: pgx v5.10.0 in the module cache and in `go.mod`.
- P6: `initdb`, `pg_ctl`, `psql` 17.11 on the path.
- P7: round three's trial tree was not used.

**Two databases.** The trust run: the local server, database `s23_test`, made for this story. The password run: a throwaway cluster made by `initdb --auth=scram-sha-256` under `$SCRATCH`, port 55432, socket `/tmp`, database `s23_test`. For the mutation table's four parallel suites its `max_connections` was raised from 100 to 600.

**One slip, caught before any push.** Group D's first commit staged `server/cmd/instance/instance`, a binary left by a bare `go build .` in that directory. It was removed from the index and the file deleted, and the commit amended (2955e60); no pushed commit holds it.

**The known-answer script** (`TestTheVerifierMatchesAnIndependentComputation`), Python 3's standard library, not committed:

```python
import hmac, hashlib, base64
def hkdf(secret, info, n):
    prk = hmac.new(b"\x00"*32, secret, hashlib.sha256).digest()
    out, t, i = b"", b"", 1
    while len(out) < n:
        t = hmac.new(prk, t + info.encode() + bytes([i]), hashlib.sha256).digest()
        out += t; i += 1
    return out[:n]
secret = b"KNOWN-ANSWER-SECRET-0001-xxxxxxxxxxxxxxxx"
role = "instance_console"
pw = base64.urlsafe_b64encode(hkdf(secret, "instance role password v1 " + role, 32)).rstrip(b"=").decode()
salt = hkdf(secret, "instance scram salt v1 " + role, 16)
salted = hashlib.pbkdf2_hmac("sha256", pw.encode(), salt, 4096, 32)
ck = hmac.new(salted, b"Client Key", hashlib.sha256).digest()
sk = hashlib.sha256(ck).digest()
srv = hmac.new(salted, b"Server Key", hashlib.sha256).digest()
b = lambda x: base64.b64encode(x).decode()
print(pw)
print("SCRAM-SHA-256$4096:%s$%s:%s" % (b(salt), b(sk), b(srv)))
```

**I1, the gates at the tip** (93c8c6a, the last code commit before the record; beef692 adds this record and b62d084 merges `main` after #127, and `server`, `README.md` and `.github` are unchanged since 93c8c6a; from `$WT/server`):
- `gofmt -l .` empty; `go build ./...` exit 0; `go vet ./...` exit 0.
- The password run, `go test -race -count=1 ./...` with `INSTANCE_REQUIRE_PASSWORD_AUTH=1`: exit 0, **559 passes, 0 skips, 0 failures**.
- The trust run, the same without the flag: exit 0, 557 passes, **2 skips**, the two password tests by design (`TestTheServingRolesLogInOnlyWithTheirPassword`, `TestARotationEndToEnd`).
- The seam check: "seamcheck: all 19 seam assertions pass", exit 0.
- `go run ./cmd/denyscan ..`: "1208 tracked files scanned for secrets"; "no forbidden capability present in the build graph or in source, and no secret in a tracked file (AD-22)", exit 0.
- `go run ./cmd/denyscan -history HEAD -exclude 05dc13f ..`: "10 commits and 4690 added lines scanned for secrets; none found", exit 0.
- The boundary gate, built into `$SCRATCH`: "1208 files, 0 unallowed hits, 0 allowed, 0 allow-list rows, 174 seed rows, 28 one-token lengths, self-test passed", exit 0.
- The role check, `SELECT rolname FROM pg_roles WHERE rolname ~ '^t[0-9]+_[0-9]+_'`: 0 rows on both servers, after both runs and after the mutation table.
- Every group's commit passed `gofmt`, `go build`, `go vet`, the seam check, denyscan and the password run as it stood at that commit; groups C to E also the trust run.

**I2, the test census.** `go test -list '.*' ./...` with the package beside each name: 321 at 05dc13f, 380 at the tip. **No test leaves.** 59 are new: 4 in `cmd/instance`, 7 in `cmd/migrate`, 2 in `cmd/seamcheck`, 3 in `config`, 3 in `storage/dbtest`, 1 in `storage/lifetime`, 18 in `storage/migrate`, 6 in `storage/roles`, 4 in `storage/schema`, 11 in `storage/secret`.

**I3, the mutation table**, every row on the password run, (a) and (b) each a full `go test -count=1 ./...` except rows 3 and 5 (in their scope) and row 53 (`./cmd/requiredchecks`). Mutations and neuterings were exact text replacements applied by a script in four detached worktrees and reverted after each run; nothing was committed. Neuterings are constant-false conditions on the failing assertion (`if (…) && false {`), a case condition for table-driven cases (`… && c.name != "28000"`), a false limb in a joined condition (`(res.Ended < 2 && false)`), or `if false { … }` around a helper that acts and asserts (`eventually`, `within`, `refused`, `refusal`, `runMigrator`); no `continue` or `return` was wrapped. Every row behaved as written: each (a) went red with exactly the tests the row names, and each (b) went green.

| # | (a) | (b) | (a)'s reds |
|---|---|---|---|
| 1 | RED 2 | GREEN | `TestEachRoleHasItsOwnPassword`, `TestTheVerifierMatchesAnIndependentComputation` |
| 2 | RED 7 | GREEN | `TestAPasswordIsStoredAsTheVerifier`, `TestAMalformedVerifierIsRefused`, `TestASecondRunChangesNothing`, `TestASealUnderAnUnknownSecretStopsTheRunBeforeAnyPasswordChanges`, `TestTheVerifierIsAFunctionOfTheSecretAndTheRole`, `TestTheVerifierMatchesAnIndependentComputation`, `TestARotationEndToEnd` |
| 3 | RED 2 | GREEN | `TestTheVerifierMatchesAnIndependentComputation`, `TestTheServingRolesLogInOnlyWithTheirPassword` |
| 4 | RED 1 | GREEN | `TestASealedValueOpensOnlyForItsColumn` |
| 5 | RED 2 | GREEN | `TestAValueSealedUnderThePreviousSecretOpens`, `TestResealMovesAPreviousValueToTheCurrentSecret` |
| 6 | RED 2 | GREEN | `TestResealLeavesACurrentValueAlone`, `TestARotationEndToEnd` |
| 7 | RED 1 | GREEN | `TestThePreviousSecretIsTriedOnlyOnAnInvalidPassword` |
| 8 | RED 4 | GREEN | `TestThePreviousSecretLogsInWhenTheCurrentIsRefused`, `TestUsingPreviousFollowsTheLastLogin`, `TestTheServingRolesLogInOnlyWithTheirPassword`, `TestARotationEndToEnd` |
| 9 | RED 4 | GREEN | `TestThePreviousSecretLogsInWhenTheCurrentIsRefused`, `TestUsingPreviousFollowsTheLastLogin`, `TestTheServingRolesLogInOnlyWithTheirPassword`, `TestARotationEndToEnd` |
| 10 | RED 1 | GREEN | `TestARefusedLoginIsNamed` |
| 11 | RED 2 | GREEN | `TestOneCopyBecomesReadyWhenTheSchemaIsApplied`, `TestARefusedLoginIsReportedAsSuch` |
| 12 | RED 1 | GREEN | `TestARowWithTwoSealedColumnsIsResealedWhole` |
| 13 | RED 2 | GREEN | `TestNoErrorHoldsTheValueItRefused`, `TestACredentialURLAnywhereIsRefused` |
| 14 | RED 1 | GREEN | `TestACredentialURLAnywhereIsRefused` |
| 15 | RED 1 | GREEN | `TestACredentialURLAnywhereIsRefused` |
| 16 | RED 1 | GREEN | `TestACredentialURLAnywhereIsRefused` |
| 17 | RED 5 | GREEN | `TestNoErrorHoldsTheValueItRefused`, `TestTheSecret`, `TestTheMigratorsConfiguration`, `TestMainRefusesAShortSecret`, `TestMainRefusesAShortSecret` |
| 18 | RED 3 | GREEN | `TestNoErrorHoldsTheValueItRefused`, `TestTheSecret`, `TestTheMigratorsConfiguration` |
| 19 | RED 3 | GREEN | `TestMainRefusesADatabaseURLWithoutAUser`, `TestNoErrorHoldsTheValueItRefused`, `TestTheMigratorsConfiguration` |
| 20 | RED 2 | GREEN | `TestTheMigratorsConfiguration`, `TestMainRefusesADependencyVariable` |
| 21 | RED 3 | GREEN | `TestNoErrorHoldsTheValueItRefused`, `TestACredentialURLAnywhereIsRefused`, `TestMainRefusesACredentialURL` |
| 22 | RED 1 | GREEN | `TestARunCreatesTheRolesAndOwnsEverything` |
| 23 | RED 2 | GREEN | `TestARunCreatesTheRolesAndOwnsEverything`, `TestTheOwnerCannotLogIn` |
| 24 | RED 1 | GREEN | `TestARunResetsTheServingRolesAttributes` |
| 25 | RED 1 | GREEN | `TestAStrayMembershipIsRevoked` |
| 26 | RED 7 | GREEN | `TestOneCopyBecomesReadyWhenTheSchemaIsApplied`, `TestARunCreatesTheRolesAndOwnsEverything`, `TestASecondCopyNeverBecomesReady`, `TestProbesCannotMoveTheLock`, `TestTheStopOrder`, `TestAStopCannotCutAStepShort`, `TestARotationEndToEnd` |
| 27 | RED 7 | GREEN | `TestOneCopyBecomesReadyWhenTheSchemaIsApplied`, `TestARunCreatesTheRolesAndOwnsEverything`, `TestASecondCopyNeverBecomesReady`, `TestProbesCannotMoveTheLock`, `TestTheStopOrder`, `TestAStopCannotCutAStepShort`, `TestARotationEndToEnd` |
| 28 | RED 1 | GREEN | `TestAMalformedVerifierIsRefused` |
| 29 | RED 2 | GREEN | `TestASecondRunChangesNothing`, `TestARotationEndToEnd` |
| 30 | RED 2 | GREEN | `TestARunWithANewSecretEndsTheOldSessions`, `TestARotationEndToEnd` |
| 31 | RED 2 | GREEN | `TestASealUnderAnUnknownSecretStopsTheRunBeforeAnyPasswordChanges`, `TestARotationEndToEnd` |
| 32 | RED 3 | GREEN | `TestARunReSealsUnderTheCurrentSecret`, `TestARowWithTwoSealedColumnsIsResealedWhole`, `TestARotationEndToEnd` |
| 33 | RED 1 | GREEN | `TestASealedColumnMustBeBytea` |
| 34 | RED 1 | GREEN | `TestASealedColumnOutsideAPlainTableIsRefused` (subtests: a partitioned table, an inheritance tree, a materialised view) |
| 35 | RED 2 | GREEN | `TestAFailedRunNamesItsReason`, `TestTheRunWaitsForTheLock` |
| 36 | RED 1 | GREEN | `TestARunRefusesANonSuperuser` |
| 37 | RED 1 | GREEN | `TestTheMigratorsSessionLogsNoPassword` |
| 38 | RED 1 | GREEN | `TestABadNameIsRefused` |
| 39 | RED 1 | GREEN | `TestExpandOnlyRefusesEachContraction` (subtests: rename column, rename without COLUMN, rename table, change type) |
| 40 | RED 1 | GREEN | `TestExpandOnlyRefusesEachContraction` (subtests: drop column, drop without COLUMN, drop and recreate, drop domain cascade, drop in a DO block) |
| 41 | RED 1 | GREEN | `TestEveryMigrationIsPinned` |
| 42 | RED 2 | GREEN | `TestOneCopyBecomesReadyWhenTheSchemaIsApplied`, `TestTheLoginRefusalHasItsReason` |
| 43 | RED 1 | GREEN | `TestARotationEndToEnd` |
| 44 | RED 1 | GREEN | `TestARotationEndToEnd` |
| 45 | RED 1 | GREEN | `TestTheMigratorLogsNoSecret` |
| 46 | RED 1 | GREEN | `TestTheMigratorLogsNoSecret` |
| 47 | RED 1 | GREEN | `TestThePasswordVerdict` |
| 48 | exit 1 | exit 0 |  |
| 49 | exit 1 | exit 0 |  |
| 50 | exit 1 | exit 0 |  |
| 51 | exit 1 | exit 0 |  |
| 52 | exit 0 | exit 0 |  |
| 53 | RED 1 | GREEN | `TestTheDatabaseFlagIsSet` |
| 54 | RED 1 | GREEN | `TestASealedColumnOutsideAPlainTableIsRefused` (subtests: an index and a view on a plain table) |
| 55 | RED 1 | GREEN | `TestTheMigratorsSessionLogsNoPassword` |
Notes on rows:
- Row 2's `TestARotationEndToEnd` reds are step 9's `Changed` and step 10's `rolpassword`; row 6's is step 9's `Resealed`; row 8's are step 3's readiness and line, step 5's `Ended` and step 7's line; row 9's are steps 3 and 7's lines; row 30's are step 5's `Ended`, step 6's held connection and step 7's line; row 31's are step 10's error and `rolpassword`; row 32's are step 5's `Resealed`, step 8's two assertions and step 9's migrator run (refused on the unmoved value); its (b) wraps that `runMigrator` call and so neuters step 9's whole condition, which then reads the earlier result; row 43's is step 3's readiness (the copy never logs in), and its (b) neuters step 3's readiness and line, step 5's `Ended` and step 7's line; row 44's are steps 3 and 7's lines.
- Row 3, in its scope: across the full suite every test that logs in as a serving role is red too.
- Row 5, in its scope: across the full suite the migrator and rotation tests refuse with `ErrUnknownSeal`.
- Row 12's (b) neuters the key-identifier assertion; with the one-row check kept the run itself stops, the product's own guard.
- Row 17's two `TestMainRefusesAShortSecret` are the instance's and the migrator's.
- Row 26's `TestARunCreatesTheRolesAndOwnsEverything` red is the setting query finding no row (a `Fatalf`); its (b) wraps that query and neuters the setting assertion. Rows 26 and 27's instance reds are the readiness waits, each neutered by wrapping the `eventually` or `within` call.
- Row 34's materialised-view subtest goes red on "cannot lock relation" rather than on a silent success; it is red either way.
- Row 54's red names `plain_view.y_sealed`: the view's column, listed once the relkind filter goes.
- Rows 48 to 51's breach lines: 48 `cmd/migrate/run.go uses os.Getenv`; 49 `storage/migrate/migrate.go uses os.Getenv`; 50 "there is no cmd/migrate to follow; the assertion would pass on nothing there"; 51 `storage/migrate/migrate.go queries the member-scope table "members"`.

**I4, the identifier scan.** The pattern fired first on a planted line. Over the fourteen files this story creates: no hit (exit 1). Over the lines it writes in changed files: hits only in `deferred-work.md`, whose closures and owed items name stories by that record's own convention; none in code, tests, README or CI. No FR, NFR, D or CCR identifier was re-cited. The archive's forms scan (`SCAN-FORMS-story-1-7.txt`, as PCRE, case-insensitive), proven on a plant first, over every path the branch changes: no hit (exit 1).

**I5, the environment scan.** Non-test files reading the environment: `cmd/boundary/main.go`, `cmd/denyscan/history.go`, `cmd/requiredchecks/main.go`, `config/config.go`, `storage/dbtest/dbtest.go`. Nothing else.

**I6.** denyscan above is AC 5's proof; `git diff --stat 05dc13f -- server/go.mod server/go.sum` is empty.

### Completion Notes List

- **AC 1.** `cmd/migrate` runs `migrate.Run`: one NOLOGIN owner role owns the schema `instance` and everything the chain creates (the chain runs as that role); the five serving roles log in with SCRAM verifiers derived from `INSTANCE_SECRET`, sent as verifiers and read back; attributes are reset and memberships revoked on every run; `schema_applied` records the version; exit 0, or 1 with one "migration failed" line and a fixed reason.
- **AC 2.** The instance reads `INSTANCE_DATABASE_URL`, which carries no credentials, and refuses to start while any variable holds a Postgres URL with a user or password; it opens one pool per serving role; the lifetime holder pins the console role's connection and is ready only when the recorded version reaches the binary's. `TestOneCopyBecomesReadyWhenTheSchemaIsApplied` runs on a configuration `config.Load` accepted, and reads `login_refused` before the migrator's run.
- **AC 3.** With `INSTANCE_SECRET_PREVIOUS` set, the migrator's next run moves the five passwords and every `_sealed` value to the new secret in one transaction (Ruling 1 A), then ends the changed roles' sessions (Ruling 2 A); the instance tries the previous secret only on a wrong password, and logs when it starts and stops using it. `TestARotationEndToEnd` walks the rotation in the README's order.
- **AC 4.** `TestTheChainOnlyExpands` compares the catalogue before and after each migration; nine planted contractions are refused, and an addition passes. Every migration's bytes are pinned.
- **AC 5.** No dependency added; denyscan clean; `go.mod` unchanged.
- **Small things the story did not spell out, done this way:** `RequirePasswordAuth` makes its probe role under its own throwaway prefix and drops it on return; `TestTheBaseURLMayCarryNoCredentials` also checks that `DB(Owner)` is nil and `DB(Console)` is not; `TestTheSecret` also checks that an accepted previous secret is kept; `TestAStopCannotCutAStepShort`'s loop variable `base` became `addr`, since `migrated` now returns a `base`; `deferred-work.md`'s owed list has one item beyond this file's: a new log key or message in the migrator goes in `cmd/migrate/logger.go`'s lists.
- **For CI.** The test job now sets `INSTANCE_REQUIRE_PASSWORD_AUTH: '1'`. If its Postgres service turns out to trust the runner's logins, the two password tests fail there by design, naming the variable; they never skip silently.
- Merge order: #127 (this story's file) first, alone; then this branch.

### File List

New:
- `server/storage/secret/secret.go`, `server/storage/secret/secret_test.go`
- `server/storage/roles/roles.go`, `server/storage/roles/roles_test.go`
- `server/storage/migrate/migrate.go`, `server/storage/migrate/migrate_test.go`
- `server/storage/schema/expand_test.go`, `server/storage/schema/pins_test.go`
- `server/cmd/migrate/main.go`, `server/cmd/migrate/logger.go`, `server/cmd/migrate/main_test.go`, `server/cmd/migrate/run_test.go`
- `server/cmd/instance/rotation_test.go`
- `server/cmd/seamcheck/migrate_test.go`

Modified:
- `server/config/config.go`, `server/config/config_test.go`
- `server/storage/dbtest/dbtest.go`, `server/storage/dbtest/dbtest_test.go`
- `server/storage/lifetime/lifetime.go`, `server/storage/lifetime/lifetime_test.go`
- `server/cmd/instance/main.go`, `server/cmd/instance/logger.go`, `server/cmd/instance/instance_test.go`, `server/cmd/instance/main_test.go`, `server/cmd/instance/stop_test.go`, `server/cmd/instance/logscan_test.go`
- `server/cmd/seamcheck/main.go`, `server/cmd/seamcheck/environment.go`, `server/cmd/seamcheck/environment_test.go`
- `server/cmd/requiredchecks/workflow_test.go`
- `.github/workflows/ci.yml`
- `README.md`
- `_bmad-output/implementation-artifacts/deferred-work.md`
- `_bmad-output/implementation-artifacts/sprint-status.yaml`
- this file

### Change Log

- 2 October 2026: code review (three layers) of b62d084: one decision taken (A: a password under a secret the run does not hold stops the run), ten patches applied (a115408), seven deferred to the stories that own them, fifteen dismissed; twelve mutation rows re-run and seven added, all as recorded; status `done`.
- 1 October 2026: developed. Groups A to H in eight commits (484c3c1, 205ceb6, 28052b2, 2955e60, ae7f3ef, 6401801, 59345b5, 93c8c6a), then the record (beef692); the gates, the census, the scans and all 55 mutation rows as recorded above; status `review`. #127 merged as a squash, and b62d084 merges `main` into this branch (the story file and sprint-status kept as this branch has them).
