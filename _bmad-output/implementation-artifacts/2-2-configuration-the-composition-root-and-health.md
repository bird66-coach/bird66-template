---
baseline_commit: 693bcd6
---

# Story 2.2: Configuration, the composition root and health

Status: done

<!-- Created 1 October 2026 by bmad-create-story against 693bcd6, the tip of Story 2.1's development branch (PR #124, green and not yet merged when this file was written). Story 2.2 stands on 2.1's layout, so every cite below is against 693bcd6 unless it names the archive. If #124 merges with changes, the dev agent re-reads the files this story names before starting (precondition P1).

Four parallel read-only extractions came first:
- the server code: `config`, every reader of the environment, `transport`, `storage`, the adapters, logging, tenant words, outbound hosts, `go.mod`, and the last `cmd/instance` in history;
- the governing text: the spine's AD-1, AD-3, AD-4, AD-20, AD-24 and conventions, the archived PRD and addendum, the spine's archived decision log and reviews, the requirements file, the epics that touch this story, the readiness report;
- the prior stories' records, 1.1 to 2.1, for everything owed to this story;
- the check and CI surface: the workflow, the required-checks file and its shape tests, all eighteen seam assertions, denyscan's lists and secret rules, the boundary gate, with trials of the planned shapes in a scratch clone.

The claims that decide the rulings were then read by hand: the spine's layer table, AD-3, AD-4, AD-20, AD-24 and the conventions; `config.go` whole; `schema.go`'s head; `dbtest.go`'s head; the seam check's assertions 9 and 12 to 14; the route list and its test; the model adapter's `Config`; the vendor SDK's `NewClient`, `DefaultClientOptions` and `WithoutEnvironmentDefaults`; pgx's `parseEnvSettings`, its home-directory defaults and its cancellation path; the standard library's proxy reader.

Validation round one used three fresh-context agents: a citation check, a skeptic of the rulings and decisions, and a literal trial that built the story as written in a scratch clone, group by group, and ran every mutation row. With its own smallest fixes the trial's final tree was green on every gate with 19 assertions (denyscan, its history mode and the boundary gate included).

Round one found 5 blockers, about 20 majors and about 35 minors:
- eight mutation rows neutered the product rather than the test, so their (b) could not go green; two more were caught by a second limb; the stop-order row could not go red at all;
- a readiness probe that timed out or hung up would make pgx close the lock's connection and hand the lock to the waiting copy;
- the log scan's fourth path could not be written (it called an unexported function from another package), and no test drove `Load` itself, so the refusals could be dead in production with every test green;
- the ruling on the environment was built on a false premise: under this story's own decision the SDK's base-URL variable cannot move a call; the SDK offers an opt-out that the ruling did not show; and the refusal it recommended would stop the instance in every agent session, which sets that variable. It is now two rulings;
- the standard library's HTTP server and the SDK both write through the `log` package, past `slog` and its allow-list, and the server's panic line carries the client's IP;
- a trailing dot in a host passed the supplier refusal;
- the database hop had no TLS rule while every other endpoint did;
- the story broke an endorsed rule without saying so, by adding a one-test check with no job. The acceptance line does not make the log scan a required check, and Story 2.6's pack test is the first that is; that is now a decision with its evidence;
- the rest were cites, counts, owed items and fixture edits.

Validation round two used two fresh agents: a literal trial of the rewrite, built from the story alone in a new clone, and a combined skeptic and citation check. The trial built every group green; the final tree passed all 19 assertions, denyscan, its history mode and the boundary gate, and E3's refusals and the README's run behaved as written. Round two found 6 blockers, about 14 majors and about 25 minors:
- under the plainest reading, the maintenance loop's steps ran under the context the stop signal ends, so a stop landing mid-ping released the lock while the copy was still serving (36 of 60 stressed runs). The loop now runs its steps under a context the stop does not cancel, and a test with a tight loop catches it;
- eleven mutation rows still could not behave as written: other tests caught the same mutation, a case's values let it pass, a mutation could not be observed in process, or the product already did what the row mutated away (a failed ping already discards the connection; a planted key stops the SDK before it reads the header variable);
- the attribute allow-list let a user attribute keyed `msg`, `time` or `level` through, and the fact claiming the message is never filtered was wrong. Built-in keys are now checked by kind, and the message by a fixed list;
- a `host=` query parameter could send a loopback `DATABASE_URL` to a remote host in plain text;
- "readiness is at most one retry interval old" understated the window by up to ten seconds;
- the rest were counts, cites, missing seams the tests need (`newServer`, `redirectStandardLog`), time bounds, value choices and wording.

A narrow round three built only what round two's fixes introduced, on a copy of the round-two trial brought up to this text, and ran their rows. Every new mechanism worked: the stop-step test caught its mutation in 12 of 12 runs and passed 5 of 5 without it; the readiness mutation is now deterministic; the message filter, the standard-log redirection, the query-key rule and the subprocess bound all behaved as written. It found 0 blockers, 6 majors and 12 minors, all in the mutation table's red and neutering columns or in test values, none in the product design. The final tree passed every gate with 19 assertions.

This revision carries every fix from all three rounds. The owner's read on 1 October 2026 took all three rulings and endorsed the twenty-four decisions, every one as recommended. Status is `ready-for-dev`. -->

**This file names no other business and not the owner.** D-15 rules: "From then on, scaffold planning documents and stories name no other business" (prd:1027). The boundary gate and denyscan's secret scan both read this file. Material that left the tree is "the archived material"; the business it came from is "the archived business".

**How this file cites.** `docs/PLANNING-RECORD.md` has the forms. `prd:<line>` is the archived PRD. `spine:<line>` is `ARCHITECTURE-SPINE.md` in this tree. `memlog:<line>` is the spine's archived decision log, and `reviews/<file>:<line>` its archived review files. `epics:<line>` is `epics.md` in this tree. `1-3:<line>` is Story 1.3's archived file, and so on; `1-7`, `1-8` and `2-1` are in this tree. `dw:<line>` is `deferred-work.md` in this tree. Code paths are relative to the repository root. A dependency's source is cited as `<module>@<version>/<file>:<line>` in the Go module cache, and the standard library's as `$GOROOT/src/<file>:<line>`.

## What the tree holds that the acceptance text assumes

**Twenty-four facts decide this story's shape.**

1. **There is no composition root, and the last one is no model.**
   - `server/cmd/instance` was deleted at Story 1.3 (134d7e9), and the owner accepted "that there is no runnable server until Story 2.2" (1-3:659). The record: "`cmd/instance` is created, not moved" (dw:39).
   - Its last version (80233e6, kept in the archive under `legacy/story-1-3/`) had no health route, no readiness and no advisory lock. It applied the schema at start, logged through `log.Printf` beside a `slog` text handler, and stopped on `signal.NotifyContext` with a ten-second shutdown.
   - Applying the schema at start is now the migrator's alone (escalation 5, memlog:62; AD-20, spine:214). → "Settled by the record".
   - Story 1.3 also recorded "Story 2.2 writes `Open` again" (1-3:695), meaning the store opener. The opener this story writes is `lifetime.Open`; the role pools and typed stores are Story 2.3's (spine:44; epics:605).

2. **`config` exists, nothing imports it, and it does not do what AD-20 says.**
   - `Load` reads fourteen variables (`server/config/config.go:196-222`). No package imports `config` (README.md:43).
   - `envInt` returns the default on an unparseable or non-positive value (`:273-283`), so `Validate`'s two "must be positive" refusals cannot be reached through `Load`.
   - `INSTANCE_LOG_LEVEL` is not validated. `INSTANCE_VENDOR_API_KEY` is not required by `config`, though the README says "required at start" (README.md:53); only the adapter refuses an empty key.
   - Its errors are eight inline `errors.New` values (`:227-257`) and one sentinel, `ErrForbiddenModel` (`:192`). The spine's convention is sentinels wrapped with `%w` (spine:268).
   - `DevMemberID` and `DefaultDevMemberID` have no reader (dw:39; `:144`, `:201`).
   - Its comments carry the archived business's citations: the bare bracketed legal tag, "D-05 and D-15" (`:158`), "amendment F, 21 August 2026" (`:162`), "Architecture §12", "seam 6", "Constitution §3", `[TK-E1]`. The error text of `checkModelPermitted` carries "D-05/D-15 (amendment F, 21 Aug 2026)" (`:268`). → decision 1; task B6.

3. **Four packages outside `config` read the environment.** `storage/dbtest/dbtest.go:30`, `:32`, `:86`, `:88` (`DATABASE_URL`, `INSTANCE_REQUIRE_DB`); `cmd/requiredchecks/main.go:60` (`NEEDS_JSON`); and two whole-environment reads that filter `GIT_*` variables for a child git process, `cmd/boundary/main.go:476` and `cmd/denyscan/history.go:188`. The record lists them and leaves the rule to this story (dw:121). No seam assertion checks it. → Ruling 2.

4. **The instance's dependencies read the environment and the home directory themselves.** Nothing in the record mentions this.
   - **The model vendor's SDK.** `NewClient` prepends `DefaultClientOptions()` to the caller's options (`github.com/anthropics/anthropic-sdk-go@v1.66.0/client.go:209-216`). That function reads `ANTHROPIC_BASE_URL`, `ANTHROPIC_API_KEY`, `ANTHROPIC_AUTH_TOKEN` and `ANTHROPIC_PROFILE` (`client.go:59-86`); then, with none of those, six federation names (`internal/auth/constants.go:32-37`), a fallback profile file located through `ANTHROPIC_CONFIG_DIR`, `XDG_CONFIG_HOME`, `APPDATA` or the home directory (`config/config.go:415-432`), and `ANTHROPIC_WEBHOOK_SIGNING_KEY` and `ANTHROPIC_CUSTOM_HEADERS` (`client.go:115-118`). A profile can carry a base URL and a credential.
     - Caller options are applied after the defaults, so an explicit base URL and key win (`client.go:216`). Under decision 7, which always passes both, the base-URL variable cannot move a call. The federation path, the profile file and the custom headers remain.
     - The SDK can be told to read none of it: `option.WithoutEnvironmentDefaults()` makes `NewClient` skip `DefaultClientOptions` and keep only the production default (`option/requestoption.go:494-506`; `client.go:211-212`). The federation path also writes through the standard `log` package (`internal/auth/logging.go:26`).
     - Agent sessions on this machine set `ANTHROPIC_BASE_URL` (the round-one trial's shell).
   - **pgx.** `parseEnvSettings` reads twenty-four `PG` variables (`github.com/jackc/pgx/v5@v5.10.0/pgconn/config.go:578-610`), merged beneath the connection string's own settings, so each applies wherever the URL is silent (`:324-363`). Among them: `PGOPTIONS`, `PGTARGETSESSIONATTRS`, `PGSSLROOTCERT`, `PGSERVICEFILE`. pgx has no switch to stop this. It also looks in the home directory for five files (`pgconn/defaults.go:12-38`): `~/.pgpass` when the URL carries no password; `~/.pg_service.conf` when a service is named; `~/.postgresql/postgresql.crt` and `postgresql.key` when TLS is on; and `~/.postgresql/root.crt` always, whose presence turns `sslmode=require` into a certificate check (`pgconn/config.go:803-829`). A query parameter in the URL also overrides its host: `?host=` (`pgconn/config.go:670-672`).
   - **The standard library.** An `http.Client` without its own transport routes through `HTTP_PROXY`, `HTTPS_PROXY` and `NO_PROXY`, in either case (`$GOROOT/src/vendor/golang.org/x/net/http/httpproxy/proxy.go:84-95`). The voice adapter builds such a client (`server/adapters/voice/voice.go:69`). The SDK's default client is a clone of the standard transport with a ten-minute response-header bound (`default_http_client.go:23-30`); under the opt-out below it falls back to `http.DefaultClient` (`internal/requestconfig/requestconfig.go:176`). Both honour the proxy variables.
   - → Ruling 3.

5. **The routes have no health pair, and none can be added outside `transport`.**
   - `transport` registers five routes through `Route` (`server/transport/transport.go:470-476`). Their handlers left with the old composition root (1-3:659); nothing in production calls `Route`.
   - Assertion 10 refuses a registration anywhere else, and pins the list (`server/cmd/seamcheck/layout.go:881-887`, `:933-943`). A trial registering `/healthz` in `cmd/instance/main.go` went red twice.
   - `TestTheRouteListIsPinned` builds its scratch tree from exactly the five, and its "a missing route" case slices `five[:4]` (`server/cmd/seamcheck/seamcheck_test.go:769-797`), so the list, the fixture and that slice change together.
   - `transport` may import only `app` and `identity` (`layout.go:79`). Readiness reaches it as a value.
   - `Route` has seven call sites in `transport_test.go`. `TestTheTransportIsStillFiveRoutesAndNoMore` (`:483-500`) pins `Route`'s five constants, not a count of registrations.
   - → decisions 12, 13.

6. **No production code opens the database, and the seam check shapes where it may.**
   - The only Postgres driver import is `storage/dbtest/dbtest.go:19`. Assertion 12 allows one only under `storage`, test files included (`server/cmd/seamcheck/main.go:191-219`). So the pool and the lock live there, and a `cmd/instance` test cannot import the driver.
   - Assertion 13 refuses any function under `storage` that runs SQL without a `MemberID` parameter, except in `storage/schema` and `storage/dbtest`, which instead may not name the `members` table (`main.go:240-283`). A trial put the lock query in `storage/lock.go` and went red; the same code in `storage/schema` passed.
   - Outside `storage`, `.Handle()` is allowed only as `schema.Apply`'s argument (`main.go:282-346`).
   - → decision 9.

7. **The schema runner cannot say what version it expects.** `storage/schema` exports two functions, `Apply` and `History` (`schema.go:79`, `:161`); the embedded file list is unexported (`:46-47`). Its comment already names AD-20's readiness rule (`:13-17`). The chain holds one file, `0001_schema_applied.sql`. `TestABlankDatabaseHoldsOnlyTheTrackingTable` pins a blank database to that one table (`schema_test.go:195-255`); an advisory lock creates none. `dbtest.Open` and `dbtest.URL` each make a new private schema (`dbtest.go:27-123`), so no helper gives a pool and its URL on one schema.

8. **Advisory locks are database-wide, and the tests share one database.** `dbtest` gives each test a private schema in one database, and `go test ./...` runs packages in parallel. Two packages taking one fixed key would contend. Under `database/sql` a session-level lock lives on one physical connection: `(*sql.Conn).Close` returns it to the pool with the lock still held, and pgx's `ResetSession` only pings (`github.com/jackc/pgx/v5@v5.10.0/stdlib/sql.go:553-575`). Only ending the session releases it. No advisory lock exists anywhere in the tree, and no text numbers a key (spine:150 and :238 name three kinds of lock). → decision 9.

9. **pgx closes a connection whose context ends mid-read.** Its default context handler sets a deadline on the socket (`pgconn/config.go:373-375`), and a failed read closes the connection (`pgconn/pgconn.go:1595-1602`). The driver's `Ping` closes it on any error, an already-ended context included (`github.com/jackc/pgx/v5@v5.10.0/stdlib/sql.go:532-543`). A readiness probe that times out, or a prober that hangs up, while a statement runs on the lock's connection would end the session and release the lock. So would a stop signal landing during the maintenance loop's ping, if the ping ran under the context the signal ends. → decisions 10, 19.

10. **Assertion 14 exempts a `main.go` at any depth under `cmd/`.** `isEntrypoint` (`server/cmd/seamcheck/main.go:173-182`). A trial put `context.Background()` in `cmd/instance/health/main.go`, a non-main package, and it passed. The record offers two answers and leaves the choice here: name no sub-package file that way, "or the limb is tightened to `cmd/<name>/main.go`" (dw:144). Every other file in `cmd/instance` may not call `context.Background()`; `context.WithoutCancel` is permitted anywhere and printed (`main.go:500-511`). → decision 23.

11. **Logging has no guard at all, and not everything logs through `slog`.**
    - `log/slog` is imported by one production file, `transport.go`, which logs through a logger it is given. No redaction, no `ReplaceAttr`, no log-scan test exists.
    - The standard library's HTTP server writes through the `log` package when its `ErrorLog` is nil, and its panic line carries the client's address (`$GOROOT/src/net/http/server.go:1898`); a panic with `http.ErrAbortHandler` is not logged (`:1894`). The SDK's federation path writes through the `log` package too (fact 4).
    - `slog`'s `ReplaceAttr` is called for each attribute inside a group with the group's names, and for the built-in `time`, `level` and `msg` keys (`$GOROOT/src/log/slog/handler.go:147-166`, `:307-313`). A user attribute keyed `msg`, `time` or `level` cannot be told from the built-in by its key alone.
    - The convention's list includes "request body", which the acceptance line's list omits, and fixes the access log's shape: "method, route pattern, status, milliseconds" (spine:269). The spine's log records "log/slog text to stderr" (memlog:23).
    - → decisions 15, 16.

12. **`/readyz` is described three ways.** AD-24: "reports the database and a verified pack, never the GPU" (spine:238). The acceptance line: "the database and the expected schema version, and never the GPU" (epics:589). AD-20 defines the version: expected is "the highest migration embedded in its binary; it is ready when the recorded version is at least that" (spine:214). Story 2.3 claims the same clause (epics:605), and Story 2.6 adds the pack (epics:656). → "Settled by the record".

13. **No text names the supplier's hosts.**
    - FR-6: the smoke test "blocks the supplier's domains", and "The instance makes no request to any supplier host" (prd:200-201). FR-50: "A structural test asserts that no supplier identity endpoint is configured or reachable from the member path" (prd:530).
    - The supplier is defined by a working name only (prd:88). No domain appears in the PRD, the spine, the epics or the tree. `vendorHosts` in the seam check lists vendors, not the supplier (`layout.go:800`).
    - The spine's review proposed "a federation issuer or OIDC endpoint on the supplier's domain list is refused at config load" (reviews/reconcile-ccr-rulings.md:182). The spine did not carry it.
    - Only `cmd` may import `config` (`layout.go:77-88`), so any other package that needs the list receives it as a value.
    - → Ruling 1.

14. **AD-4 builds the allow-list from sources that do not all live in the environment.** "The outbound allow-list is assembled in `config` from the configured vendors and named processors" (spine:98). Named processors are the mail relay, host OIDC clients, a federated provider and the GPU host (prd:113). OIDC client registrations and federation settings are console configuration in Postgres (prd:1328). The spine's review raised this and proposed a union computed at start and on each revision switch (reviews/reconcile-prd.md:142-144); the spine did not carry it. AD-4 also names GitHub as an outbound party (spine:98), which is neither a vendor nor a named processor. At this story the only configured outbound hosts are the model vendor's and the voice service's, both environment values. → decision 8; Owed.

15. **Three failures must not stop the process.** A missing GPU account: "the instance starts and the console says plainly that voice and recognition are unavailable" (prd:61; epics:695). A refused pack: "On failure no session is served" (spine:179), with the console up to say why (prd:208). The consent retention period, with "no default in the tree" and sign-up refused until set (epics:948). Today's voice endpoint defaults to a loopback address (`config.go:149`), so an instance with no voice service configured looks configured. → decision 3.

16. **Model selection is console configuration in the schedule.** Appendix C's Configuration row holds "model and voice selection with pinned model identifier" and "judge model identifiers, pinned" (prd:1328). Epic 3's preamble: "Model and voice selection arrive with their adapters in Epic 5" (epics:720). Today the three model identifiers are environment values. → decision 1; Owed, Epic 5.

17. **The model adapter takes one model; `config` holds three.** `adapters/model.Config` is `Vendor`, `Endpoint`, `APIKey`, `DefaultModel` (`server/adapters/model/model.go:35-47`); it passes a base URL only when one is set (`anthropic.go:52-55`). `config` holds coach, escalation and classifier identifiers and a classifier timeout. The adapter's copy of the forbidden-model rule and `config`'s are tied by nothing (dw:129; 2-1 decision 4). The adapter's `Config()` returns the credential whole (dw:149). The voice adapter defaults a zero timeout to thirty seconds itself (`voice.go:66-68`).

18. **Nothing carries a tenant or operator scope today.** No identifier, column or key names a tenant or organisation (the code extraction's scan). "Operator" appears only in prose. Later variables will name accounts and workspaces on the vendor side: the GPU provider account and the mail account (prd:61), and the operator's first sign-in email (epics:689). Appendix C's operator row carries an operator identifier (prd:1325): identity, not scope. The only table is `schema_applied`. → decision 17.

19. **This repository's CI holds no vendor key, by ruling.** 1-1b Ruling 2A deleted it and created no replacement (1-1b:521; 1-6:776). No test may call a vendor, and a test that starts the instance uses a placeholder key.

20. **The prefix is settled.** 1-1b decision 2, endorsed: "`INSTANCE_` for the server's environment, matching the spine's `INSTANCE_SECRET_PREVIOUS`" (1-1b:561); "Story 2.2 rebuilds the key set but does not revisit the prefix" (1-1b:63). `DATABASE_URL` is unprefixed today.

21. **The database hop has no TLS rule, and the spine pins an image that serves TLS.** NFR-8: "TLS on every hop" (prd:1040). The spine pins Postgres to "Railway image `postgres-ssl:18`" (spine:296). pgx's default `sslmode` is `prefer`, which falls back to plain text. → decision 6.

22. **A one-test check gets a job, but the acceptance line does not make the log scan one.** The required-checks file: "A check that is one test gets a job of its own … The first story that adds such a check builds that proof" (`ci/required-checks.tsv:14-17`; 1-6 decision 5). Every story that adds a required check says so in its acceptance text: the schema gate (epics:625), the isolation gate (epics:643), the pack signature test (epics:661). Story 2.2's acceptance text does not (epics:584-592). → decision 21.

23. **The acceptance line cites NFR-7 for the lock; AD-24 ties it to NFR-4.** NFR-7 is single tenant (prd:1039). AD-24: "so the one-deployment rule holds off Railway too (NFR-4)" (spine:238). → "Earlier instructions".

24. **The health routes are named outside `/v1/`, and the planned names trip neither gate.** The naming convention: "HTTP routes under `/v1/`, registered only in `transport`" (spine:273). AD-24 names `/healthz` and `/readyz` (spine:238), and so does the acceptance line. AD-17: "`transport` guards every route by audience" (spine:194); a probe has none. The round-one trial's final tree, with every name this story uses, passed denyscan and the boundary gate (1185 files, 0 hits). → decision 24; Owed, Story 2.8.

## Story

As an operator,
I want the instance to read its whole configuration from my hosting variables at start, refuse to start on a bad value, and report liveness and readiness honestly,
So that a misconfigured instance never half-runs, and my host knows when it is ready.

## Acceptance Criteria

From epics:584-592. The numbers are this file's.

**Given** the layout from Story 2.1
**When** the instance starts

1. **AC 1.** `config.Load` is the only reader of the environment, validates every value, and exits with a named error on the first invalid or missing required value (AD-20).
2. **AC 2.** `cmd/instance` is the only place that builds adapters and stores, and every other package receives configuration values from it, never the `config` package (AD-1).
3. **AC 3.** The outbound allow-list is assembled in `config` from the configured vendors and named processors, and no supplier host can appear on it (AD-4; FR-6).
4. **AC 4.** `/healthz` reports liveness, and `/readyz` reports the database and the expected schema version, and never the GPU (AD-24).
5. **AC 5.** The instance takes a Postgres session advisory lock for its lifetime and is not ready without it, so a second running copy never becomes ready (AD-24; NFR-7).
6. **AC 6.** Logs go to stderr through `slog`, and a log-scan test plants each banned field (member identifier, pseudonym, email, IP, transcript, member words, audio, code, nonce, token, model output) and asserts none appears (Consistency Conventions).
7. **AC 7.** No table, configuration key or code path carries a tenant or operator scope (AD-3; NFR-7).

**How each is read here.**
- **AC 1.** "The only reader" is Rulings 2 and 3. "Named error" is a sentinel of `config`, wrapped with the variable's name (decision 1). A value that must not stop the process (fact 15) is optional, not required. The instance exits with status 1 on a refused configuration.
- **AC 2.** Already true of the graph: assertion 2 lets only `cmd` import `config` (`layout.go:77-88`). This story makes `cmd/instance` the first importer. "Builds adapters" is the model adapter always and the voice adapter when a voice service is configured (decision 3).
- **AC 3.** The vendors configured at this story are the model vendor and the voice service. No named processor is configurable yet (fact 14). "No supplier host can appear" is Ruling 1's list; while the list is empty, this half holds only in the tests.
- **AC 4.** Ready means: the lifetime lock is held on a live connection, and the recorded schema version is at least the expected one, as the maintenance loop last found them. The pack joins at Story 2.6 (fact 12).
- **AC 5.** The citation is read as NFR-4 (fact 23). "Never becomes ready" is tested with two running copies on one database.
- **AC 6.** The list is the acceptance line's eleven plus the convention's "request body". Each is planted through every path the instance writes to stderr by (decision 16).
- **AC 7.** The key half is a test; the table half has one table today and belongs to Story 2.4's schema gate after it; the code-path half is review (decision 17).

## The design, as this story leaves it

Written for the recommended options of Rulings 1 to 3. Where an option changes a task, the task says so.

```text
server/
  config/config.go             # rebuilt: variables, validation, sentinels, allow-list, refusals
  config/config_test.go        # rewritten
  config/voice_sample_test.go  # unchanged
  storage/schema/schema.go     # gains Expected and Recorded
  storage/dbtest/dbtest.go     # gains OpenWithURL
  storage/lifetime/            # new: the pinned connection, the lock, the readiness state
  adapters/model/anthropic.go  # reads nothing from the environment (Ruling 3)
  adapters/voice/voice.go      # a transport that ignores proxy variables (Ruling 3)
  transport/health.go          # new: HealthPath, ReadyPath, Health, AccessLog
  cmd/instance/main.go         # new: main, run, refused
  cmd/instance/wire.go         # new: builds the adapters from config values
  cmd/instance/logger.go       # new: the stderr logger, its key allow-list, the log-package writer
  cmd/instance/*_test.go       # new: start, readiness, the stop order, the log scan, main's refusals
  cmd/seamcheck/               # assertion 10's list, 13's exemption, 14's entrypoint, new 19
```

### `server/config`

**The variables.** Every value is trimmed of surrounding white space; an empty value counts as unset.

| Variable | Default | Required | Refused when |
|---|---|---|---|
| `DATABASE_URL` | none | yes | it does not parse as a URL with scheme `postgres` or `postgresql` and a host; or its query holds a key other than `sslmode`, `connect_timeout` and `application_name`; or `sslmode` is not one of pgx's six words; or `connect_timeout` is not a whole number; or its host is not loopback and its `sslmode` is not `require`, `verify-ca` or `verify-full` |
| `INSTANCE_ADDR` | `127.0.0.1:8080` | no | `net.SplitHostPort` fails, or the port is not a number from 0 to 65535 |
| `INSTANCE_LOG_LEVEL` | `info` | no | it is not `debug`, `info`, `warn` or `error` |
| `INSTANCE_VENDOR` | `anthropic` | no | it is not a vendor in `config`'s vendor table |
| `INSTANCE_VENDOR_ENDPOINT` | the vendor's default | no | it is not an endpoint URL (below) |
| `INSTANCE_VENDOR_API_KEY` | none | yes | — |
| `INSTANCE_MODEL_COACH` | `claude-opus-5-5` | no | the forbidden-model rule matches it |
| `INSTANCE_MODEL_ESCALATION` | `claude-opus-5-5` | no | as above |
| `INSTANCE_MODEL_CLASSIFIER` | `claude-haiku-4-5` | no | as above |
| `INSTANCE_CLASSIFIER_TIMEOUT_SECONDS` | `12` | no | it is not a whole number from 1 to 600 |
| `INSTANCE_TTS_ENDPOINT` | none: no voice service | no | it is not an endpoint URL |
| `INSTANCE_TTS_VOICE` | `stock` | no | it does not match `^[a-z0-9][a-z0-9_-]{0,63}$` |
| `INSTANCE_TTS_TIMEOUT_SECONDS` | `30` | no | it is not a whole number from 1 to 600 |

The table is one unexported ordered slice in `config`, `variables`, of name, default, required flag and check; `load` walks it in order, and the scope-word test reads it.

`INSTANCE_DEV_MEMBER_ID` and `DefaultDevMemberID` go (decision 2). The variable names are unchanged; the Go names change: `Coach` → `Model` (`ModelConfig`), `TTS` → `Voice` (`VoiceConfig`) (decision 1). `DefaultTTSVoice` keeps its name: `voice_sample_test.go` reads it.

**A host,** wherever `config` compares or lists one, is lower-cased with one trailing `.` removed.

**An endpoint URL** parses; has scheme `https`, or `http` with a loopback host (`localhost`, `127.0.0.1`, `::1`); has a host; and carries no user information, no query (not even an empty `?`) and no fragment (not even an empty `#`).

**Loopback,** for `DATABASE_URL`, is the same three hosts. A Unix-socket URL has no host and is refused. The query-key list refuses `host`, `hostaddr`, `service`, `servicefile`, `passfile` and `options`, each of which would let the URL's query override what the rule checked.

**The vendor table** is one unexported map in `config`: vendor name → the vendor's API host. It holds one row, `anthropic` → `api.anthropic.com`, the one vendor the model adapter builds. `ModelConfig.BaseURL()` returns the configured endpoint, or `https://` joined to the table's host. The composition root always passes that value to the adapter (decision 7).

**The sentinels.**
```go
var (
	ErrMissing            = errors.New("config: a required variable is unset")
	ErrInvalid            = errors.New("config: a variable holds a value it may not")
	ErrForbiddenModel     = errors.New("config: the model is forbidden")
	ErrSupplierHost       = errors.New("config: an outbound host is the supplier's")
	ErrDependencyVariable = errors.New("config: a variable a dependency would read is set")
)
```
Each is wrapped as `fmt.Errorf("%w: %s", ErrX, name)`, where `name` is the variable's name. No error carries a value: a value may be a secret pasted into the wrong variable.

**`Load`.** `func Load() (Config, error)` is one line: `return load(os.LookupEnv, supplierDomains)`. Tests call `load` with a map's lookup and a list. The checks run in this order, and the first failure is returned:
1. **Dependency variables** (Ruling 3). Under option A′, each of pgx's twenty-four names (fact 4), in the list's order, that is set to anything but the empty string (pgx applies any non-empty value, spaces included) is refused with `ErrDependencyVariable` naming it. The names sit in one unexported slice; its comment cites `github.com/jackc/pgx/v5@v5.10.0/pgconn/config.go:583-606` and says a pgx upgrade re-reads it.
2. **The variables,** in the table's order.
3. **The allow-list,** then the supplier refusal (below).

**The allow-list.** `Config.AllowList` is a sorted, de-duplicated `[]string` of hosts, without ports: the host of `ModelConfig.BaseURL()`, and the voice endpoint's host when one is configured. Under Ruling 1 option A, a host equal to a supplier domain, or ending in `.` joined to one, is refused with `ErrSupplierHost` naming the variable it came from: `INSTANCE_VENDOR_ENDPOINT`, `INSTANCE_VENDOR` for the vendor table's host, or `INSTANCE_TTS_ENDPOINT`. The list is a value: nothing refuses a connection at run time (decision 8).

**The supplier's domains** (Ruling 1, option A). One unexported `var supplierDomains = []string{…}` in `config`, and an exported `SupplierDomains() []string` returning a copy. `cmd` passes the value to anything else that needs it, such as Story 2.9's smoke test or FR-50's check. Its entries are the owner's (step (c)). While it holds none, its comment says the refusal is empty in production and proven only by the tests' planted list.

**The forbidden-model rule** stays in `config` and in the adapter, two copies (2-1 decision 4; dw:129). Its comment is restated in plain words: the model named is not offered under zero data retention, which the model call requires. `ErrForbiddenModel`'s text loses the archived citation.

**Scope words** (decision 17). A variable name is split at `_`, and a field name of `Config` or its parts at camel-case boundaries. No word may be `TENANT`, `TENANTS`, `TENANCY`, `ORG`, `ORGS`, `ORGANISATION` or `ORGANIZATION`, compared case-insensitively. `OPERATOR`, `ACCOUNT` and `WORKSPACE` are not refused: the GPU provider account, a vendor workspace and the operator's sign-in email are later variables, and none is a scope.

### `server/storage/schema`

```go
// Expected returns the highest migration file name embedded in this binary.
func Expected() string

// Recorded returns the highest file name schema_applied records, or "" when the
// table does not exist or holds no row.
func Recorded(ctx context.Context, db *sql.DB) (string, error)
```
- `Recorded` checks `to_regclass('schema_applied')` first, so a database the migrator has not reached reads as "", not as an error. It reads `max(filename COLLATE "C")`.
- Versions compare as byte strings. File names carry a four-digit prefix (`0001_…`), so string order is number order up to `9999`. A comment says so.
- Neither writes. `TestABlankDatabaseHoldsOnlyTheTrackingTable` does not change.

### `server/storage/dbtest`

`OpenWithURL(t *testing.T) (*sql.DB, string)` returns a handle and its URL on one fresh private schema, dropped when the test ends, with `Open`'s skip-or-fail rule. `Open` and `URL` keep their behaviour.

### `server/storage/lifetime` (new)

The instance's own connection: it holds the lifetime lock and keeps the readiness state. It serves no member data, and assertion 13 holds it to the schema runner's stronger rule (below).

```go
// InstanceKey is the key of the instance's lifetime lock: "instance" in ASCII.
// Every advisory lock key Go code takes is declared in this file.
const InstanceKey int64 = 0x696E7374616E6365

var (
	ErrStarting            = errors.New("lifetime: not yet checked")
	ErrDatabaseUnreachable = errors.New("lifetime: the database cannot be reached")
	ErrLockHeldElsewhere   = errors.New("lifetime: another running copy holds the lock")
	ErrConnectionLost      = errors.New("lifetime: the lock's connection is lost")
	ErrSchemaBehind        = errors.New("lifetime: the recorded schema version is behind this binary's")
	ErrClosed              = errors.New("lifetime: closed")
)

type Holder struct{ /* *sql.DB, key, mutex, the pinned *sql.Conn or nil, the last state */ }

// Open prepares the pool. It does not connect and does not take the lock.
func Open(databaseURL string, key int64) (*Holder, error)

// Maintain takes the lock if it is not held and checks it if it is, reads the
// schema version, and records the state Ready reports. Call it from one goroutine,
// with a context nothing but the process's end cancels.
func (h *Holder) Maintain(ctx context.Context) error

// Ready returns the state Maintain last recorded: nil, or one of the sentinels.
// It does no I/O.
func (h *Holder) Ready() error

// Close ends the lock's session and closes the pool.
func (h *Holder) Close() error
```
- **The pool.** `sql.Open("pgx", url)` through `_ "github.com/jackc/pgx/v5/stdlib"`, capped at two connections: the pinned one and one for reads.
- **Every step is bounded.** Each network step in `Maintain` runs under its own five-second bound derived from `Maintain`'s context. The mutex guards the fields only and is never held across I/O. A ping slower than its bound closes the lock's connection (fact 9) and is read as a lost connection; that is the bound's cost.
- **Taking the lock.** With no lock held: take a `*sql.Conn` and run `SELECT pg_try_advisory_lock($1)`. A failure to connect records `ErrDatabaseUnreachable`. `false` returns that connection (it holds no lock) and records `ErrLockHeldElsewhere`. `true` keeps the connection.
- **Keeping it.** With the lock held: ping the pinned connection. A failed ping records `ErrConnectionLost` and forgets the connection; the driver has already closed it (fact 9). The next `Maintain` tries to take the lock again. Nothing else unlocks: a session lock lasts as long as its session.
- **Discarding.** Wherever the holder lets go of a live lock-holding connection (`Close`, and any later path), it discards it: `conn.Raw(func(any) error { return driver.ErrBadConn })`, then `conn.Close()`, tolerating `sql.ErrConnDone`. A plain `Close` would return the lock-holding session to the pool. The one function that does this is `discard`.
- **The version.** With the lock held on a live connection: `schema.Recorded` on the pool, never on the pinned connection, compared with `schema.Expected()`. Behind records `ErrSchemaBehind`; otherwise nil.
- **Why `Ready` does no I/O.** A statement on the pinned connection under a probe's context would, if the probe timed out or hung up, make pgx close the connection and release the lock (fact 9). `Ready` reads what `Maintain` last recorded. Readiness is therefore up to one retry interval plus one `Maintain` old: with the defaults, about fifteen seconds. In that window, after a lock loss, this copy can still answer ready while a waiting copy takes the lock (decision 10's cost).
- **Close** discards the pinned connection, closes the pool, and records `ErrClosed`. A `Maintain` after `Close` changes nothing and returns `ErrClosed`.
- The package declares no interface and imports `storage/schema`, the driver and the standard library.

### `server/adapters` (Ruling 3, option A′)

- Each adapter has an unexported `newTransport()`: a clone of `http.DefaultTransport` with `Proxy` set to nil. The two are copies; the graph lets neither import the other's package.
- **The model adapter** passes `option.WithoutEnvironmentDefaults()` and `option.WithHTTPClient` with a client on that transport, whose `ResponseHeaderTimeout` is ten minutes, the SDK's own default (fact 4). It keeps the client in a field a same-package test can read. It already passes the key and, from the composition root, always a base URL. The SDK then reads nothing from the environment or the home directory.
- **The voice adapter** builds its client on its `newTransport()`.
- Each adapter's `Config` and signatures are unchanged.

### `server/transport/health.go` (new)

```go
const (
	HealthPath = "GET /healthz"
	ReadyPath  = "GET /readyz"
)

// Health registers the two probes. ready is asked on every readiness probe and
// must not block.
func Health(mux *http.ServeMux, ready func() error)

// AccessLog logs one line per request: method, route pattern, status, milliseconds.
func AccessLog(next http.Handler, log *slog.Logger) http.Handler
```
- `/healthz` answers 200 with `{"status":"live"}` whenever the process serves HTTP.
- `/readyz` calls `ready`. `nil` answers 200 with `{"status":"ready"}`; an error answers 503 with `{"error":"not_ready"}`, the spine's wire form (spine:275). The reason never goes in the body.
- Both set `Content-Type: application/json` and `Cache-Control: no-store`, and answer `HEAD` as the standard library does for a `GET` pattern.
- `AccessLog` logs `method`, `route` (the request's `Pattern` after the mux has served it, or `unmatched`), `status` and `ms`. It never logs the path, the query, a header, the body or the remote address. Its message is `"request"`. It recovers a handler's panic, logs one line (`"handler panicked"`, `route`), and re-panics with `http.ErrAbortHandler`, which the server aborts without logging.
- `Route` and `transport.go` are not touched.

### `server/cmd/instance` (new)

- **`main.go`** holds `main`, `run` and `refused`, and every `context.Background()` the package needs (assertion 14).
  - `main`: `signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)`; `redirectStandardLog(logger)` first; `config.Load()`; on an error, `refused(logger, err)` and exit 1. Otherwise build the logger at the configured level, listen on `cfg.Addr` (a failure logs `"listen failed"` with `error`, and exits 1), and exit with `run`'s result: 0 on a clean stop, 1 otherwise.
  - `refused(log, err)` writes one `error` line: `"configuration refused"`, `error`.
  - `run(ctx, cfg config.Config, log *slog.Logger, ln net.Listener, opts options) error`, with `options{LockKey int64; Retry time.Duration; step func(string)}`. `main` passes `lifetime.InstanceKey`, five seconds and nil; tests pass a random key, a short interval and a recorder.
  - The order: build the adapters (`wire.go`; a refusal logs `"adapters refused"` with `error` and returns); `lifetime.Open`, whose error is logged as the fixed line `"database configuration refused"` with no error text (the driver's error quotes the connection string) and returns; a `http.ServeMux` with `transport.Health`; `newServer`; one start line; the maintenance goroutine; `Serve`.
  - **The maintenance goroutine** calls `Maintain(context.WithoutCancel(ctx))` at once and then every `Retry`, and checks for the stop only between calls, so no step is ever cut short by the stop signal (fact 9). The seam check prints its `WithoutCancel` line, which asks to confirm the use is bookkeeping; this one is work, and is permitted because cutting a step short would release the lock early, which is the failure the line guards against in the other direction. Stopping waits for at most one `Maintain`. The goroutine logs one line when `Ready()`'s value changes: `"ready"`, or `"not ready"` with `reason`. The reasons are fixed words mapped from the sentinels: `starting`, `database_unreachable`, `lock_held_elsewhere`, `connection_lost`, `schema_behind`, and `stopping` after the context ends.
  - **Readiness** handed to `transport.Health` is `Ready()`, or the stopping error once the context has ended.
  - An unreachable database at start is not a configuration error. The instance starts, reports not ready, and keeps trying (decision 11).
  - **The stop, in order:** readiness answers `stopping`; the maintenance goroutine is stopped and waited for; `Shutdown` under a ten-second bound; `Holder.Close`. So a waiting copy can take the lock only after this one has stopped serving. Each step calls `opts.step` when it is set (`"not_ready"`, `"maintenance_stopped"`, `"served"`, `"closed"`). One stop line.
- **`wire.go`** holds `newServer(h http.Handler, log *slog.Logger) *http.Server`: `transport.AccessLog(h, log)` as the handler, `ReadHeaderTimeout: 10 * time.Second`, and `ErrorLog` on the `logWriter`. It also builds the model adapter from `cfg.Model` (`Vendor`, `BaseURL()`, `APIKey`, `DefaultModel: CoachModel`), and the voice adapter when `cfg.Voice.Endpoint` is set, passing its timeout in full. It returns the adapters in an unexported struct; nothing uses them until the session path exists.
- **`logger.go`**:
  - `newLogger(w io.Writer, level slog.Level) *slog.Logger` is `slog.NewTextHandler` with `ReplaceAttr: allowOnly`.
  - `allowOnly` drops every attribute inside any group. At the top level it keeps `time` only when its value is a time, `level` only when its value is a `slog.Level`, and `msg` only when it is one of the fixed messages; any other message is replaced with `"message withheld"`. It keeps the keys on one list and drops every other attribute. The list at this story: `error`, `addr`, `vendor`, `voice`, `hosts`, `reason`, `method`, `route`, `status`, `ms`.
  - The fixed messages at this story: `"configuration refused"`, `"listen failed"`, `"adapters refused"`, `"database configuration refused"`, `"starting"`, `"ready"`, `"not ready"`, `"stopped"`, `"request"`, `"handler panicked"`, `"standard log output dropped"`.
  - `logWriter{log}` is an `io.Writer` that logs one `error` line, `"standard log output dropped"`, for each write, and drops the text. `redirectStandardLog(log)` points the standard `log` package at it; the server's `ErrorLog` writes through it too. Nothing calls `slog.SetDefault`.
- **The start line** (`"starting"`) logs `addr`, `vendor`, `voice` (`true` or `false`) and `hosts` (the allow-list). Nothing else from the configuration is logged.

### The seam check

- **Assertion 10.** `routes` gains `"GET /healthz"` and `"GET /readyz"`. `TestTheRouteListIsPinned`'s five become seven, one through a constant as now, and its "a missing route" case slices the first six.
- **Assertion 13.** `storage/lifetime` joins `storage/schema` and `storage/dbtest` under `checkHoldsNoMemberData`. Its planted test: the lock query in `storage/lifetime` passes; the same file naming the `members` table is red; the lock query in a new `storage/other` is red as before.
- **Assertion 14.** `isEntrypoint` becomes "`main.go` directly in `cmd/<name>/`" (dw:144). A planted `cmd/instance/health/main.go` calling `context.Background()` is red.
- **Assertion 19, new: "the instance reads the environment only through config (AD-20)".** Under Ruling 2 option A:
  - The scope is `cmd/instance` and every module package its non-test files reach by import, transitively, less `config`. Non-test files only.
  - A breach is a use of `os.Getenv`, `os.LookupEnv`, `os.Environ`, `os.ExpandEnv`, `os.Setenv`, `os.Unsetenv`, `os.Clearenv`, `os.UserHomeDir`, `os.UserConfigDir`, `os.UserCacheDir`, `os.TempDir`, `syscall.Getenv`, `syscall.Environ`, `syscall.Setenv`, `syscall.Unsetenv` or `syscall.Clearenv`, called or taken as a value, through whatever name the file imports `os` or `syscall` under. A dot import of either is a breach in itself.
  - A missing `cmd/instance` is a breach.
  - `registeredAssertions` goes from 18 to 19, and `TestTheRegistryCountIsPinned` requires the new name.
  - Under option B, the scope is every non-test file under `server/` outside `config`, with no exemption.
- dw:134's other name-matching gaps (method values and dot imports in assertions 4, 9(b), 10 and 11(a)) are not taken up here.

## Settled by the record

Not put to the owner again.

- **The prefix is `INSTANCE_`** (1-1b decision 2, endorsed; fact 20). `DATABASE_URL` keeps its name here; Story 2.3 replaces it.
- **The instance applies no migration.** The migrator is "the only holder of the Postgres superuser URL; it applies migrations" (spine:214; escalation 5, memlog:62). Until Story 2.3 builds it, a real instance stays not ready; tests record the version through `schema.Apply`.
- **Ready means the recorded version is at least the expected one** (spine:214). This story builds it. Story 2.3's clause (epics:605) is met here and kept there.
- **The schema version is the highest file name** (dw:40), compared as a byte string over four-digit prefixes.
- **The GPU is never in readiness** (spine:237-238). The voice service's state is the console's (Story 2.8) and the session's `starting` frame.
- **The forbidden-model rule keeps two copies until Story 5.4** (2-1 decision 4; dw:129). This story does not pass a predicate in; the rule's future is 5.4's.
- **No test calls a vendor, and none holds a real key** (fact 19).

## Earlier instructions this story does not follow

- **The acceptance line's "(AD-24; NFR-7)" for the lock.** Read as NFR-4 (fact 23). No edit to `epics.md` is made here; the next epics changeset carries it.
- **AD-24's "a verified pack" in `/readyz`.** Story 2.6 adds it (epics:656); nothing here stubs it.
- **The README's configuration table and "Run the server".** Rewritten in task F1.
- **"`mentor_dev` and `mentor_test` are not needed until Story 2.2; create them then"** (1-3:721). No task here needs either: tests use a scratch database. The owner's optional step stays optional.
- **Story 2.1 left the adapters as they are.** Under Ruling 3 option A′ both change their HTTP client, and nothing else.

## Tasks / Subtasks

### Preconditions

Stop and report if any of these fails.

- **P1.** Story 2.1's pull request is merged, or its branch tip is still 693bcd6. If it merged with changes after 693bcd6, re-read every file this story names and report what differs before starting.
- **P2.** The owner's read is recorded in this file, with Rulings 1 to 3 taken.
- **P3.** `git config --get scaffold.archive`, run in a worktree of the main clone, prints the archive clone's path (`$ARCH`). The setting is the clone's own; a fresh `git clone` does not carry it.
- **P4.** From `server/`, at the branch's base: `gofmt -l .` prints nothing; `go vet ./...` exits 0; `go test -count=1 ./...` exits 0; the seam check prints "all 18 seam assertions pass".
- **P5.** The module cache holds `github.com/anthropics/anthropic-sdk-go@v1.66.0` and `github.com/jackc/pgx/v5@v5.10.0`, and `go.mod` still pins those versions.

### Working rules

- **Where to work.** A new worktree, `$WT`, on a branch `story/2-2-configuration-and-health` cut from `origin/main` (or from 2.1's branch if it has not merged; say which). Record the commit as `$BASE`. Scratch files go under `$SCRATCH`, outside the tree.
- **Paths.** Write `$WT`, `$ARCH` and `$SCRATCH`, never literal paths. The paths on this machine carry the owner's name (1-7 Trap 1).
- **Commits.** One commit per group, staged by name, never with `git add -A`. Check `git branch --show-current` in the same command as each commit. Every commit passes `gofmt -l .`, `go build ./...`, `go vet ./...`, `go test -count=1 ./...` and the seam check as it stands at that commit.
- **Binaries.** Build only with `-o` into `$SCRATCH`. A bare `go build ./cmd/x` leaves a binary that gets staged (1-8:709).
- **Reading the check.** `go build -o "$SCRATCH/seamcheck" ./cmd/seamcheck`, then `"$SCRATCH/seamcheck" .; echo "exit $?"` from `$WT/server`. `go run` hides exit code 2.
- **Database tests.** `INSTANCE_REQUIRE_DB=1 DATABASE_URL="postgres://$(whoami)@localhost:5432/<scratch>?sslmode=disable" go test -race -count=1 ./...` with a scratch database made for this story and dropped after. Never a database named `mentor_*`. Check the run shows no skip.
- **Scans.** End every scan with `; echo "exit $?"`. Use `git grep -P` or `-F`, never `-E` with `\b`. Exclude with `':(exclude)…'`, never `:!`.
- **Identifiers.** The files this story creates, and `config.go` and `config_test.go`, which it rewrites whole, carry no legal tag and no citation of the archived business's documents, rulings or story numbers (dw:83). In every other file it changes, the lines it writes follow the same rule; the rest keep theirs. A reason worth keeping is restated in plain words. Re-cite to an FR, AD, D or CCR identifier only after reading it in the scaffold's PRD, spine or requirements file. Name no story in a comment. Never invent a citation.
- **Test values.** No test value is key-shaped or a database URL with a password and a non-local host (denyscan's rules; 1-7:631). Sentinels are plain words with a suffix and no space, such as `LOGSCAN-EMAIL-0001`. No identifier or string starts `ak-`, `as-`, `wk-` or `ws-` followed by twenty letters or digits.

### Group A — the schema version and the lifetime connection (AC 4, 5; decisions 9, 10)

- [x] **A1.** `schema.Expected` and `schema.Recorded`, as specified. Tests: `Expected` is `0001_schema_applied.sql` today and is the maximum of the embedded names; `Recorded` on a fresh private schema is "" with no error; after `Apply` it equals `Expected()`; with a planted row `9999_later.sql` it is that name.
- [x] **A2.** `dbtest.OpenWithURL`, and a test that a table made through the handle is visible through a second connection opened from the URL.
- [x] **A3.** `server/storage/lifetime`, as specified, with its tests. Each test takes a random key (`rand.Int63()`), never `InstanceKey`.
  - the lock cases run on a private schema `schema.Apply` has migrated, so a held lock reads as nil, not `ErrSchemaBehind`;
  - before any `Maintain`, `Ready` is `ErrStarting`;
  - one holder takes the lock; a second on the same database and key gets `ErrLockHeldElsewhere` from `Maintain` and from `Ready`;
  - the first `Close`s; the second's next `Maintain` returns nil;
  - a holder's backend is ended from a third connection: find its pid in `pg_locks` where `locktype = 'advisory'`, `granted`, `classid = key >> 32` and `objid = key & 0xffffffff`, then `pg_terminate_backend(pid, 5000)`. The holder's next `Maintain` returns `ErrConnectionLost`, and the one after takes the lock again;
  - `discard`: with the holder's pool open, a same-package test takes a lock on a pooled `*sql.Conn` and discards it; a second holder on the same key then takes the lock at its first `Maintain`;
  - with the lock held on a fresh schema, `Ready` is `ErrSchemaBehind`; after `schema.Apply` and one `Maintain` it is nil; with a planted later row it is still nil ("at least");
  - a database at a closed local port: `Maintain` returns `ErrDatabaseUnreachable` within the step bound;
  - `Ready` after `Close` is `ErrClosed`, a `Maintain` after `Close` returns `ErrClosed` and leaves it so, and a second holder then takes the lock.
- [x] **A4.** Assertion 13: add `storage/lifetime` to the exemption, and its planted test. Without this, A3's file is red.
- [x] **A5.** The commit checks, with the database. Commit.

### Group B — configuration (AC 1, 3, 7; Rulings 1, 3; decisions 1 to 8, 17, 22)

- [x] **B1.** Rewrite `server/config/config.go` as specified: the variables, the sentinels, `load`, the vendor table, `BaseURL`, the allow-list, the supplier list and its refusal, the dependency list, the forbidden-model rule restated. `DevMemberID` and `DefaultDevMemberID` go.
- [x] **B2.** Ruling 1: under option A, the supplier list holds what the owner gave at the read, or nothing, as the read records. Under option B, no list, no `ErrSupplierHost`, no `SupplierDomains`; the allow-list test instead asserts every entry traces to a named variable or the vendor table. Under option C, no list here; the refusal is Story 2.6's.
- [x] **B3.** Ruling 3: under option A′, the dependency list is pgx's twenty-four names, read from the cited lines. Under option A, the list also refuses every `ANTHROPIC_` name and the proxy variables, and the adapters are not changed. Under option B, no list and no `ErrDependencyVariable`.
- [x] **B4.** Rewrite `config_test.go`. Every test calls `load` with a map; none calls `Load` or `t.Setenv`, so the CI job's own variables cannot reach it.
  - **Kept:** the forbidden-model rule in all three slots, under case and dated variants (`TestTheForbiddenModelIsRefusedInEverySlot`, replacing both old tests); the defaults.
  - **Retired without successor:** `TestVendorSwapIsConfigurationOnly`. The vendor table refuses a vendor it does not hold; a second vendor is a row Story 5.4 adds.
  - "naming it" means the error's text contains the variable's name;
  - each required variable unset → `ErrMissing` naming it; set to empty or to spaces → the same;
  - each "refused when" row → `ErrInvalid` naming it, with these values where a row needs one: `INSTANCE_TTS_TIMEOUT_SECONDS=abc`, `=0` and `=601`; `INSTANCE_CLASSIFIER_TIMEOUT_SECONDS=0`; `INSTANCE_LOG_LEVEL=verbose`; `INSTANCE_TTS_VOICE=../x`; `INSTANCE_TTS_ENDPOINT=https://h.test/?`; `INSTANCE_ADDR=x`;
  - `DATABASE_URL`: a non-loopback host with no `sslmode`, and with `sslmode=prefer` → `ErrInvalid`; with `sslmode=require` → accepted; `localhost` with no `sslmode` → accepted; a Unix-socket URL → `ErrInvalid`; `localhost` with `?host=db.example.test&sslmode=disable`, with `?service=x`, with `?options=x`, with `?sslmode=bogus` and with `?connect_timeout=abc` → `ErrInvalid`; `localhost` with `?connect_timeout=5&application_name=x` → accepted;
  - two bad variables, `INSTANCE_ADDR=x` and `INSTANCE_TTS_VOICE=../x` → `INSTANCE_ADDR` is named;
  - endpoints: `http://example.com` → `ErrInvalid`; `http://127.0.0.1:9` → accepted; with user information, with `?`, with `#` → `ErrInvalid`;
  - no error's text holds the value it refused: plant a distinct value per case and assert it is absent from `err.Error()`;
  - the allow-list: the vendor default host with no endpoint; the endpoint's host when set; the voice host when set; sorted and unique (no trailing dot in this case's values); and, as a case of its own, `HTTPS://API.EXAMPLE.TEST.` listed as `api.example.test`;
  - Ruling 1 option A, with a planted list `{"supplier.test"}`: the vendor endpoint `https://api.supplier.test` → `ErrSupplierHost` naming `INSTANCE_VENDOR_ENDPOINT`; `https://supplier.test` and `https://api.supplier.test.` → the same; `https://notsupplier.test` → accepted; the voice endpoint `https://voice.supplier.test` → naming `INSTANCE_TTS_ENDPOINT`;
  - Ruling 3 option A′: `PGSSLMODE` and `PGOPTIONS` each set → `ErrDependencyVariable` naming it; `PGOPTIONS` set to spaces → the same; `PGOPTIONS` set to empty → accepted; two set → the first in the list's order; `GODEBUG` and `ANTHROPIC_BASE_URL` set → accepted;
  - scope words: reads `variables`' names and `Config`'s field names by reflection, never the dependency list; none holds a refused word; a planted variable `INSTANCE_TENANT` fails the test.
  - **Retired, with successors** (G2): `TestFableFiveIsUnconfigurable` and `TestFableFiveIsUnconfigurableUnderAnyIdentifier` → `TestTheForbiddenModelIsRefusedInEverySlot`; `TestDefaultModelIDs` and `TestPermittedModelsStillLoad` → `TestTheDefaults`; `TestValidateRejectsIncompleteConfiguration` → the missing-variable test.
- [x] **B5.** `voice_sample_test.go` still passes.
- [x] **B6.** The identifier scan (G4's pattern) over `server/config/config.go` and `config_test.go`. Proven to fire first on today's `config.go`.
- [x] **B7.** The commit checks. Commit.

### Group C — the adapters read nothing from the environment (Ruling 3; decision 7)

Under Ruling 3 option A′ only. Under A or B, skip this group and its mutation rows.

- [x] **C1.** The model adapter: `option.WithoutEnvironmentDefaults()`, `newTransport()` and its own client, as specified. Tests, with `t.Setenv` in the adapter's own test file:
  - **(i) address and key:** `ANTHROPIC_BASE_URL` set to a closed local port and `ANTHROPIC_API_KEY` to a different placeholder: a call reaches the configured test server with the configured key;
  - **(ii) the header variable:** `ANTHROPIC_API_KEY`, `ANTHROPIC_AUTH_TOKEN` and `ANTHROPIC_PROFILE` set to empty, `ANTHROPIC_CONFIG_DIR` to `t.TempDir()`, and `ANTHROPIC_CUSTOM_HEADERS` to `X-Planted: LOGSCAN-HEADER-0001`: the call reaches the test server without the planted header. Without the opt-out the SDK reaches that variable only when it finds no key or profile first (`client.go:64-118`), which is why this case clears them;
  - the client's transport is a `*http.Transport` with a nil `Proxy`, and a `ResponseHeaderTimeout` of ten minutes (a same-package test).
- [x] **C2.** The voice adapter: its `newTransport()`, and the same nil-`Proxy` test.
- [x] **C3.** The commit checks. Commit.

### Group D — the probes and the access log (AC 4, 6; decisions 12 to 14, 24)

- [x] **D1.** `server/transport/health.go` as specified.
- [x] **D2.** `health_test.go`: `/healthz` 200 with its body while `ready` errors; `/readyz` 200 and 503 with each body; the error's text absent from the 503 body; `HEAD` on each; `Cache-Control`; `AccessLog` logs the four keys for a matched route, `route=unmatched` for a 404, and none of a planted path segment, query value, header value, body or remote address; a panicking handler yields one `"handler panicked"` line with the route and no server log line.
- [x] **D3.** Assertion 10's list and `TestTheRouteListIsPinned` gain both routes; the missing-route case slices the first six.
- [x] **D4.** The commit checks. Commit.

### Group E — the composition root (AC 1, 2, 4, 5, 6; Ruling 2; decisions 3, 7, 10, 11, 15, 16, 18, 19, 22, 23)

- [x] **E1.** `server/cmd/instance`: `main.go`, `wire.go`, `logger.go`, as specified.
- [x] **E2.** `instance_test.go`, with the database, each test on its own random key and a `Retry` of 50 ms, each listening on `127.0.0.1:0`. `DatabaseURL` comes from `dbtest.OpenWithURL(t)`; the handle applies the schema.
  - Each test waits for the listener to accept a connection, not for `/healthz`.
  - **one copy:** `/healthz` 200; `/readyz` 503 on every probe for twenty retry intervals before `schema.Apply` runs on the same private schema, then 200 within a few retries;
  - **two copies on one key:** the first ready; the second's `/readyz` 503 on every probe for twenty retry intervals; the first's context ends; the second becomes ready;
  - **probes cannot move the lock:** with two copies as above, send five hundred `/readyz` requests to the first over raw TCP, each connection closed with `SetLinger(0)` as soon as the request is written; the second stays 503 for twenty intervals;
  - **a stop cannot cut a step short:** twenty times over, a first copy with a `Retry` of one millisecond, a second waiting on the same key, a request held open on the first, the first's context ended; the second stays 503 while the request is open;
  - **an unreachable database:** `/healthz` 200, `/readyz` 503, no exit;
  - **the stop order:** a second copy waits on the same key; a raw TCP connection to the first sends an unfinished request header; the first's context ends; the second's `/readyz` stays 503 for twenty intervals while that request is open (a connection with an unfinished header counts as busy for five seconds of `Shutdown`, `$GOROOT/src/net/http/server.go:3207-3212`, so the window stays under five seconds); the header is finished; `run` returns; the second becomes ready. The recorder saw `not_ready`, `maintenance_stopped`, `served`, `closed`, in that order.
- [x] **E3.** `main_test.go`: main's refusals, through the real `Load` (decision 22). `TestMain` runs `main()` when the variable `INSTANCE_TEST_RUN_MAIN` is `1`, and the tests otherwise. Each case runs the test binary as a subprocess under `exec.CommandContext` with a ten-second bound (a timeout fails the case), with an explicit environment holding only what the case sets, so the CI job's variables cannot reach it. Each case sets every required variable that comes before its own in the order `load` checks, so the variable named is the planted one: `DATABASE_URL` at a closed loopback port, a placeholder `INSTANCE_VENDOR_API_KEY` and `INSTANCE_ADDR=127.0.0.1:0`, unless the case removes one. Each asserts exit status 1, the variable's name on stderr, and the planted value absent:
  - `DATABASE_URL` unset;
  - `INSTANCE_LOG_LEVEL` set to `LOGSCAN-LEVEL-0001`;
  - under Ruling 3 option A′, `PGOPTIONS` set to `LOGSCAN-PGOPTIONS-0001`;
  - under Ruling 1 option A, for each entry of `config.SupplierDomains()`, the vendor endpoint on it. With no entries the loop runs zero times and logs that it did.
- [x] **E4.** `logscan_test.go` (AC 6). No database: `DatabaseURL` points at a closed local port.
  - **The plants.** Twelve sentinels, one per field: member identifier, pseudonym, email, IP (`192.0.2.77`, a documentation address), transcript, member words, audio, code, nonce, token, model output, request body.
  - **Path 1, the logger.** Four plants, each with its own absence assertion: (i) each sentinel under its natural key (`member_id`, `pseudonym`, `email`, `ip`, `transcript`, `words`, `audio`, `code`, `nonce`, `token`, `output`, `body`) at the top level; (ii) each inside a group; (iii) each inside a group under an allowed key (`reason`); (iv) each under the keys `msg`, `time` and `level`, and each as a message of its own. **Control:** a planted value under `reason` at the top level appears, and so does `"message withheld"`.
  - **Path 2, the access log.** Through `AccessLog` wrapping the real mux, with `httptest.NewRequest`: a request to each probe and one to an unmatched path, carrying the sentinels in the path, the query, a header, `X-Forwarded-For`, `X-Real-IP`, a cookie and the body, with `RemoteAddr` set to the IP sentinel. **Control:** `status=200` for a probe appears.
  - **Path 3, start.** `run` with a configuration whose API key is the token sentinel and whose database URL carries the code sentinel as its password (built by concatenation, host `127.0.0.1`). **Control:** the start line's `addr` appears.
  - **Path 4, the standard `log` package and the server's error log.** The test sets `log.SetOutput` to a writer that fails the test, calls `redirectStandardLog` with the capturing logger, and restores the output and `log.Flags()` in `t.Cleanup`; then `log.Print` of each sentinel, and a write of each through `newServer`'s `ErrorLog`. The package's tests that touch the standard `log` package do not run in parallel. **Control:** the fixed `"standard log output dropped"` line appears.
  - **Path 5, a refused configuration,** is E3's: its assertions are the same absence and control.
  - **The assertion.** The captured output of paths 1 to 4 holds none of the twelve.
- [x] **E5.** Assertion 14's entrypoint, and its planted test.
- [x] **E6.** Assertion 19, under Ruling 2's option, with its tests:
  - clean: the real shape, `config` reading the environment and `cmd/instance` importing it;
  - `os.Getenv` in `cmd/instance/wire.go`; `os.LookupEnv` in `transport`; `os.Environ` taken as a value in `storage/lifetime`; `os.UserHomeDir` in `adapters/model`: each red;
  - `import sys "os"` and `sys.Getenv` in `transport`: red; `import . "os"` in `transport`: red;
  - `os.Getenv` in `storage/dbtest` and in `cmd/requiredchecks`: clean under option A (outside the instance's graph), red under B;
  - a package the instance does not import reading the environment: clean under A;
  - no `cmd/instance`: red.
- [x] **E7.** The seam check built and run: "all 19 seam assertions pass". The commit checks, with the database. Commit.

### Group F — the documents (AC 1 to 7)

- [x] **F1.** `README.md`: the configuration table from this file's; "Run the server" with the one command (`go run ./cmd/instance` from `server/` with the required variables), one line saying it stays not ready until the migrator exists, one line saying a `PG` variable in the shell stops it at start (Ruling 3), and one saying to stop it with Ctrl-C: `go run` does not pass `SIGTERM` on to the program it builds. The line "No command calls it until Story 2.2 builds the composition root" goes.
- [x] **F2.** `ci/required-checks.tsv`: the `seams` row's third column gains `AD-20`. `go test -count=1 ./cmd/requiredchecks/` passes.
- [x] **F3.** `deferred-work.md`: close dw:39, dw:121, dw:144 and dw:149 with "**Closed by Story 2.2**" and what closed each; add every item of "Owed to later stories" under a new heading, each written to stand alone, without this file's fact, decision or trap numbers.
- [x] **F4.** Commit.

### Group G — scans and proofs

- [x] **G1.** From `$WT/server`: `gofmt -l .`; `go build ./...`; `go vet ./...`; `go test -race -count=1 ./...` with the database (no skip); the seam check; `go run ./cmd/denyscan ..`; `go run ./cmd/denyscan -history "$BASE" ..`; the boundary gate built into `$SCRATCH` and run on `..` with the work staged. Record each result line.
- [x] **G2. The test census.** `go test -list '.*' ./...` at `$BASE` and at the tip, with the package beside each name. Every test that leaves `config` is one of B4's retired tests, with the successor B4 names, or is `TestVendorSwapIsConfigurationOnly`.
- [x] **G3. The mutation table,** every row, (a) and (b), recorded as "RED n | GREEN 0" or in the row's own words.
- [x] **G4. The identifier scan** over `server/config/config.go`, `server/config/config_test.go`, `server/storage/lifetime/`, `server/transport/health.go`, `server/transport/health_test.go` and `server/cmd/instance/`: `git grep -n -P '\[LEG[A]L|[Cc]onstitution|[Aa]rchitecture §|§\s?\d|\bL[P]G\b|owner amendment|amendment [A-Z]\b|owner ruling|PRD (FR|§)|[Ss]tory \d+\.\d+|\bAR-\d|\bTK-[A-Z]|\b(NFR|FR|M|S|F|R|G|V|D)-\d|seam [1-6]\b' -- <those paths>; echo "exit $?"`. Prove it fires first on today's `config.go`. **Expected honest hits:** none; "AD-20" does not match. An FR or NFR number kept in a comment is listed with the line it was read at in the PRD. Then the archive's forms scan over the same paths.
- [x] **G5. The environment scan.** `git grep -n -P '\bos\.(Getenv|LookupEnv|Environ|ExpandEnv)\b' -- server ':(exclude)*_test.go'; echo "exit $?"` lists only `config`, `storage/dbtest`, the CI verdict command and the two gates.

### Group H — the record

- [x] **H1.** `sprint-status.yaml` and this file's status to `review`, the Dev Agent Record, the File List. Commit. Open the pull request.

### Review Findings

Code review, 1 October 2026, of c710903 against 28c5746 (three layers: blind, edge-case, acceptance). 0 decision-needed, 15 patch, 7 defer, 14 dismissed. The owner chose to apply every patch; all fifteen are applied in 69f99f6.

- [x] [Review][Patch] `run` never returns when `Serve` fails before a stop: the maintenance loop ends only on the signal's context, so the copy keeps the lock while serving nothing [server/cmd/instance/main.go:125]
- [x] [Review][Patch] A `DATABASE_URL` whose scheme is not lower case passes the TLS rule but pgx parses it as keyword/value pairs: `Postgres://localhost/a=b host=db.example.test sslmode=disable` connects to a remote host in plain text (reproduced) [server/config/config.go:423]
- [x] [Review][Patch] The access log writes the client's method verbatim: any token-shaped method (a planted `LOGSCAN-TOKEN-0001`) reaches stderr; log a known method or `other` [server/transport/health.go:63]
- [x] [Review][Patch] A `Shutdown` that hits its ten-second bound goes straight to releasing the lock with connections still open, and the stop error is returned without a log line [server/cmd/instance/main.go:137]
- [x] [Review][Patch] A look-alike Unicode endpoint host (`api.ｓupplier.test`) passes the supplier refusal while the transport dials its ASCII form (reproduced); endpoint hosts must be ASCII, and the supplier list's own entries are checked [server/config/config.go:391]
- [x] [Review][Patch] The model adapter's proxy test reads the field `New` sets, so it stays green if the SDK is no longer handed the hardened client [server/adapters/model/environment_test.go:93]
- [x] [Review][Patch] `https://.` passes the endpoint rule and puts an empty host on the allow-list [server/config/config.go:391]
- [x] [Review][Patch] An endpoint port above 65535 is accepted [server/config/config.go:386]
- [x] [Review][Patch] The README says nothing else in the instance reads the environment, which the Go runtime's settings and pgx's home-directory defaults contradict (Ruling 3's stated cost); its `INSTANCE_ADDR` row is stricter than the rule [README.md:53]
- [x] [Review][Patch] Log-scan path 3 waits for `database_unreachable` but never asserts it, so the planted password is not shown to travel the readiness path [server/cmd/instance/logscan_test.go:144]
- [x] [Review][Patch] The "within the bound" test uses a refused port and returns at once; nothing reaches the step bound [server/storage/lifetime/lifetime_test.go:127]
- [x] [Review][Patch] A `ready` line can follow `not ready reason=stopping` when a step finishes after the stop [server/cmd/instance/main.go:170]
- [x] [Review][Patch] The one-copy test allows a hundred intervals where E2 says "within a few retries" [server/cmd/instance/instance_test.go:184]
- [x] [Review][Patch] The echo test covers only the variable table, not the supplier and dependency refusals [server/config/config_test.go:151]
- [x] [Review][Patch] A comment refers to "the values the story names" [server/config/config_test.go:116]
- [x] [Review][Defer] The server sets only `ReadHeaderTimeout`: an idle keep-alive or a body that never arrives holds a connection, and `Shutdown` does not track hijacked connections [server/cmd/instance/wire.go:54] — deferred to Story 5.2
- [x] [Review][Defer] Assertion 14 exempts the whole of `cmd/instance/main.go`, where `run` builds the handlers [server/cmd/seamcheck/main.go:181] — deferred to Story 5.2
- [x] [Review][Defer] Assertion 19 watches only `os` and `syscall`; `http.Get`, the default client and transport, `os/exec`, `os/user` and `x509` read the environment unseen [server/cmd/seamcheck/environment.go:17] — deferred to the first story adding an outbound client
- [x] [Review][Defer] The database host is on neither the allow-list nor the supplier check [server/config/config.go:348] — deferred to Story 5.8
- [x] [Review][Defer] A session advisory lock behind a transaction pooler is unsafe, and after a partition a dead session can hold the lock until the server's keepalive reaps it [server/storage/lifetime/lifetime.go:96] — deferred to Story 2.9
- [x] [Review][Defer] A schema read refused for another reason (a missing grant) reads as `database_unreachable`; a `DATABASE_URL` without a user takes the role from the OS [server/storage/lifetime/lifetime.go:110] — deferred to Story 2.3
- [x] [Review][Defer] No end-to-end test runs with a URL `config` accepts: `dbtest` scopes its schema through `options`, which `config` refuses [server/storage/dbtest/dbtest.go:55] — deferred to Story 2.3

## Guards made to fail on purpose — the mutation table

Each row runs twice:
- **(a)** the product is mutated, and the named guard must fail;
- **(b)** the guard is neutered, with the mutation kept, and the run must go green.

The guard in (b) is the test assertion or the seam-check limb that caught (a), never the product. A row whose (b) cannot go green proves nothing.

- Mutations are made in the working tree and restored. Nothing is committed.
- A neutering makes the failing assertion or the breach unreachable and leaves every other statement in place: a constant-false condition around the `t.Fatal`/`t.Error` call or the statement that appends the breach. Never delete code.
- A mutation or neutering that does not compile reads red falsely. Build after each.
- "The check" is the built seam check on `$WT/server`.
- Where one mutation fails two assertions, (b) neuters both, and the row says so.

| # | (a) Mutation | Expected red | (b) Neutering |
|---|---|---|---|
| 1 | `load` treats an unset `DATABASE_URL` as set | B4's missing-variable case | that case's assertion |
| 2 | the whole-number parser returns the default on a parse error or a value below 1, as the old `envInt` did | B4's `abc`, classifier `0` and TTS `0` cases | the three assertions |
| 3 | the level check accepts any word | B4's `verbose` case, and E3's level case (its configuration is then valid, and the case times out) | B4's assertion and every assertion of E3's level case |
| 4 | the loopback test in the endpoint rule returns true for every host | B4's `http://example.com` case | that case's assertion |
| 5 | the variable errors are wrapped with `%s: %q` of the value | B4's echo assertion, and E3's absence assertion for the level case | both assertions |
| 6 | the supplier comparison is equality only (Ruling 1 A) | B4's `api.supplier.test`, `api.supplier.test.` and `voice.supplier.test` cases | the three assertions |
| 7 | the host keeps its trailing `.` (Ruling 1 A) | B4's `api.supplier.test.` case and its `HTTPS://API.EXAMPLE.TEST.` allow-list case | both assertions |
| 8 | the dependency list loses `PGOPTIONS` (Ruling 3 A′) | B4's two `PGOPTIONS` cases, and E3's (it times out) | the assertions of all three |
| 9 | the `sslmode` rule accepts `prefer` | B4's `sslmode=prefer` case | that assertion |
| 10 | the query-key list admits `host` | B4's `?host=` case | that assertion |
| 11 | `INSTANCE_TENANT` added to `variables` | B4's scope test | that test's failure |
| 12 | `Load` passes a lookup that finds nothing (keeping `_ = os.LookupEnv` so the file compiles) | E3's level and `PGOPTIONS` cases | both cases' name assertions |
| 13 | `Maintain` treats `pg_try_advisory_lock`'s `false` as taken | A3's second-holder case; E2's two-copy, probe, stop-step and stop-order tests | A3's two assertions and the 503 assertions of the four E2 tests |
| 14 | `Maintain` skips the ping when the lock is held | A3's terminated-backend case | that case's `ErrConnectionLost` assertion |
| 15 | `discard` is a plain `conn.Close()` | A3's `discard` case: the returned session keeps the lock, and the second holder cannot take it | that case's assertion |
| 16 | `Maintain` skips the version comparison | A3's two fresh-schema assertions (`Maintain`'s and `Ready`'s), and E2's one-copy 503 assertion | the three assertions |
| 17 | the comparison is equality | A3's later-row case | that assertion |
| 18 | `Ready` pings the pinned connection under an already-ended context before answering | A3's `ErrSchemaBehind` case (its `Maintain` after `Apply` finds the connection lost); E2's two-copy, probe, stop-step and stop-order tests | that A3 assertion and the 503 assertions of the four E2 tests |
| 19 | the maintenance goroutine passes `Maintain` the run's own context | E2's stop-step test | that test's assertion |
| 20 | `/healthz` calls `ready` | D2's liveness case, and E2's one-copy and unreachable-database `/healthz` assertions | the three assertions |
| 21 | the 503 body is `err.Error()` | D2's body and absence cases | both assertions |
| 22 | `AccessLog` logs `r.URL.String()` as `route` | D2's matched-route, unmatched, planted-path and planted-query cases, and E4's path 2 | the five assertions |
| 23 | `allowOnly`'s key list admits every key | E4's path 1 (i) | that plant's assertion |
| 24 | `allowOnly` keeps attributes inside a group | E4's path 1 (iii) | that plant's assertion |
| 25 | `allowOnly` keeps any `msg` | E4's path 1 (iv) and the `"message withheld"` control | both |
| 26 | `redirectStandardLog` sets no output | E4's path 4: the failing writer is reached (the control still appears, through `newServer`'s `ErrorLog`) | the failing writer's assertion |
| 27 | `AccessLog` does not recover | D2's panic case: no `"handler panicked"` line, and the server's own line | both assertions of the panic case |
| 28 | the start line logs `cfg.Model.APIKey` under `hosts` | E4's path 3 | the path 3 assertion |
| 29 | the capture is pointed at a discarded writer | E4's controls | the controls (a test row: the mutation is in the test) |
| 30 | `Holder.Close` runs before `Shutdown` | E2's stop-order test | its 503-while-open assertion and its order assertion |
| 31 | the model adapter drops `WithoutEnvironmentDefaults` (Ruling 3 A′) | C1's case (ii) | that assertion |
| 32 | the model adapter's transport keeps the default `Proxy` (Ruling 3 A′) | C1's transport test | that assertion |
| 33 | the voice adapter's transport keeps the default `Proxy` (Ruling 3 A′) | C2's transport test | that assertion |
| 34 | `Health` does not register `/readyz` | the check: exit 1 naming the pattern | assertion 10's list limb |
| 35 | a statement naming `members` in `storage/lifetime` | the check: exit 1 | the `checkHoldsNoMemberData` breach |
| 36 | `context.Background()` in a new `cmd/instance/health/main.go`, package `health` | the check: exit 1 | the new entrypoint rule's breach |
| 37 | `os.Getenv("X")` in `cmd/instance/wire.go` | the check: exit 1 | assertion 19 |
| 38 | `import sys "os"` and `sys.Getenv` in `transport/health.go` | the check: exit 1 | assertion 19's breach for that file |
| 39 | `os.Getenv` in `storage/lifetime/lifetime.go` | the check: exit 1 | assertion 19 |
| 40 | the clean tree, with `storage/dbtest` and three commands reading the environment (Ruling 2 A) | exit 0 | — (a clean-case row) |
| 41 | a twentieth entry registered without raising the count | the binary exits 2 | raise the count |

## Dev Notes

### Governing documents, read at these versions

- **The architecture spine,** `_bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md` at 693bcd6. The layer table spine:36-44; AD-1's note spine:74; AD-3 spine:88-92; AD-4 spine:94-98; AD-20 spine:210-214; AD-24 spine:234-238; the conventions spine:264-280; the Postgres pin spine:296.
- **The PRD,** archived, final, as amended to 30 September 2026. FR-6 prd:197-203; FR-50 prd:527-533; NFR-4, NFR-7, NFR-8 prd:1036-1040; UJ-1 prd:61; Appendix C's Configuration row prd:1328.
- **The spine's decision log and reviews,** archived: memlog:23, :62, :64; reviews/reconcile-prd.md:142-144; reviews/reconcile-ccr-rulings.md:182.
- **`docs/companion-chatbot-requirements.yaml`.** CCR-40's network trace (`:408-413`) is the allow-list's eventual consumer. Nothing here sends a payload.

### What this story is, and is not

It is: the configuration and its refusals; the composition root; the two probes; the lifetime lock; the stderr logger, its allow-list and the log scan; the adapters' HTTP clients under Ruling 3; four seam-check changes.

It is not:
- the migrator, the five roles, their pools, `INSTANCE_SECRET` or rotation (Story 2.3);
- any scheduled table, or the schema gate (Story 2.4);
- the pack or its place in readiness (Story 2.6);
- the console, the audience guard, the operator's sign-in variable, the mail relay (Story 2.8);
- the Railway template, its variables, `PORT`, the smoke test (Story 2.9);
- the session routes, their handlers, the `closing` frame (Story 5.2);
- any call to a vendor, a second vendor, the GPU host's own configuration (Epic 5);
- a runtime refusal of an outbound host (decision 8);
- a new CI job (decision 21);
- a change to `go.mod`, `go.sum`, `transport.go` or any client.

### Traps

1. **One advisory lock key per database.** A test that takes `InstanceKey` contends with every other package's test on the CI database. Random keys everywhere; `InstanceKey` appears in `main` only.
2. **A session lock lives on one physical connection.** Take it on a `*sql.Conn` and keep that connection. `(*sql.Conn).Close` returns the connection, lock and all, to the pool; discard through `Raw` with `driver.ErrBadConn` to end the session.
3. **No statement on the lock's connection under a context that someone else can end.** pgx closes the connection when a read's context ends. Only `Maintain`, under its own bound, touches it; the version read goes through the pool.
4. **`context.Background()` belongs in `main.go` only.** The shutdown bound's fresh context is in `main.go` for that reason. `wire.go` and `logger.go` receive what they need.
5. **Assertion 13 reads every function in `storage` that runs SQL.** Put nothing that runs SQL in a new `storage` package other than `lifetime` without re-reading the assertion.
6. **The route check sees any two-argument `Handle` call.** A delegating `slog.Handler` whose `Handle(ctx, r)` is called outside a test is read as a route (the CI extraction's trial). The logger filters through `ReplaceAttr`; it wraps no handler.
7. **`ServeMux` sets `Pattern` on the request it serves.** `AccessLog` reads it after `next.ServeHTTP` returns. A middleware between them that calls `r.WithContext` hides it.
8. **The CI job's environment is not empty, and neither is an agent's shell.** CI sets `DATABASE_URL` and `INSTANCE_REQUIRE_DB`; an agent session sets `ANTHROPIC_BASE_URL`. `config`'s tests call `load` with a map, `cmd/instance`'s in-process tests build a `config.Config`, and E3 runs `main` with an explicit environment.
9. **A `cmd/instance` test may not import the Postgres driver** (assertion 12 binds test files). It opens the database through `dbtest` and `lifetime`, which register it.
10. **The secret scan reads this story's tests.** A database URL in a test with a password and a non-local host is red whatever the password; the log scan's is built by concatenation on `127.0.0.1`.
11. **`gofmt` realigns neighbours** after a removed field. Run it before each commit.
12. **Old story numbers in lines this story does not write are the archived backlog's.** `transport.go`, `schema.go`'s head and the seam check keep their comments.
13. **`slog.TextHandler` quotes values with spaces.** The log scan searches for each sentinel's bare text, so sentinels hold no space.
14. **A dependency bump moves the dependency list.** Its comment names the version it was read at.
15. **A loopback request never goes through a proxy.** The standard library skips the proxy for `localhost` and loopback addresses, so C1 and C2 assert the transport's `Proxy` field, not a request's route.
16. **Never call `slog.SetDefault`.** After `redirectStandardLog` it would route the `log` package's text into the handler as a message.
17. **`transport_test.go` already declares `serve`.** Name `health_test.go`'s helpers otherwise.
18. **A mutation written as a bare `return true` fails `go vet`** with "unreachable code". Write `if len(v) >= 0 { return true }`.

### Testing standards

- `-count=1` on every run. A cached green is not a run.
- The database tests need a scratch database. With `DATABASE_URL` unset, the database tests in A1, A3 and E2 skip, or fail under `INSTANCE_REQUIRE_DB=1`.
- A planted seam test asserts the breach's assertion name, not only that something failed.
- Every absence test has a control that proves the capture read something.

### Previous story intelligence

- **Story 2.1** laid out the nodes and made the graph binding; `cmd` may import `core` (Ruling 4 A). Its decision 1: each command is its own node, and test files are bound by the graph.
- **Story 2.1 and its review** found name-matching limbs leak through method values, dot imports and aliases (dw:134, :143). Assertion 19 resolves aliases, refuses dot imports of `os` and `syscall`, and catches a method value of `os.Getenv` as a value.
- **Story 1.6**: a new CI check is a job, a row and a `needs:` entry in one commit. This story adds no job (decision 21).
- **Story 1.3** kept the old composition root in the archive. Its shutdown shape is sound; its schema-at-start and `log.Printf` are not carried.

### Git intelligence

The last commits on 2.1's branch are its eight groups and its code review. They moved `coach` and `tts` to `adapters/model` and `adapters/voice`, added `ports`, `core/seams.go` and the eighteen-assertion seam check, and changed `config` in one comment. No commit since Story 1.3 has touched a Go file in `storage/schema` or `storage/dbtest`.

### Project Structure Notes

- `cmd/instance` is the Structural Seed's composition root (spine:361).
- `storage/lifetime` sits in the `storage` node. The layer table gives `storage` "Postgres" (spine:42).
- `transport/health.go` is a second file in `transport`; the package's public surface grows by two constants and two functions.

### References

- Acceptance text: epics:576-592. Epic 2: epics:555-557.
- AD-1, AD-3, AD-4, AD-20, AD-24, conventions: as above.
- The record owed here: dw:39, :121, :144, :149; 1-1b:63, :561; 1-3:659, :695, :721; 2-1 decision 4 and "Owed to later stories".

## Owed to later stories

- **Story 2.3.**
  - Replaces `DATABASE_URL` with the role pools, and says how the instance learns the database host without the superuser URL. Railway's database template injects a superuser URL (reviews/review-security-privacy.md:83).
  - Says which role holds the lifetime connection.
  - Records the version the maintenance loop reads. Its readiness clause (epics:605) is built here.
  - Adds `INSTANCE_SECRET` and `INSTANCE_SECRET_PREVIOUS` to `config`.
- **Story 2.4.** `schema_applied` against Appendix C (dw:41). The schema gate carries AC 7's table half.
- **Story 2.5.** The chain triggers' transaction locks are taken in SQL (spine:150). They choose their keys in the migration and must not use `InstanceKey`.
- **Story 2.6.** `Ready` gains the pack, and is the first one-test required check (epics:661): it builds the proof that a single test ran. A refused pack is not a configuration error: the instance runs and reports not ready (spine:179; epics:656).
- **Story 2.8.** The audience guard exempts the two probes, and sits where it does not hide `Pattern` from `AccessLog`. The mail relay's variables and allow-list entry (epics:691). The operator's sign-in variable passes AC 7's test by design. The console's "voice configured" comes from the composition root, not from `config`.
- **Story 2.9.**
  - Railway's `PORT` against `INSTANCE_ADDR`.
  - `DATABASE_URL` carries `sslmode=require` or stronger on Railway's network (decision 6).
  - The template references no `PG` variable, which `config` refuses (Ruling 3).
  - The smoke test sets a placeholder model key, reads the supplier list from `config` (Ruling 1 A), and needs a non-empty list to block anything; it runs Postgres 18, while CI's test job runs 17 (`ci.yml:90`).
- **Epic 3.** The story that adds the GitHub App adds GitHub's API host to the allow-list: AD-4 names GitHub as an outbound party (spine:98).
- **Epic 4.** FR-50's structural test receives the supplier list as a value from `cmd` (Ruling 1 A). OIDC clients registered in the console are named processors (epics:931) while AD-4 assembles the list in `config` from the environment; Story 4.4 brings the changeset the spine's review proposed (reviews/reconcile-prd.md:142-144). The consent retention variable is optional at load (4.5).
- **Story 5.2.** Mounts the session routes in `run`. `AccessLog`'s status recorder passes `Hijacker` and `Flusher` through for the WebSocket. Sessions are refused while `Ready()` is not nil, since "not ready" alone does not stop a host's traffic. Sends the `closing` frame before `Shutdown`.
- **Story 5.3.** A new SDK version re-reads the adapter's client construction for any new environment read.
- **Story 5.4.** The forbidden-model rule's one home. A second vendor joins the vendor table.
- **Stories 5.6 and 5.7.** The GPU host's variables and its allow-list entry. A CI voice container reached over plain HTTP by a container name is refused by the endpoint rule; the story that runs it settles how.
- **Epic 5.** Model selection moves to the console's configuration (Appendix C, prd:1328). The three model variables and their names go then.
- **Story 5.8.** The network-trace test asserts against `Config.AllowList` (epics:1152).
- **Story 8.5.** The tombstone comparison joins the maintenance loop, never a probe.
- **Story 8.7.** The payload test's "Given" is this allow-list (epics:1595).
- **Epic 10.** `ios/Mentor/Transport/README.md:69` names the removed dev member variable. The Android device test names variables no server reads (`TurnTransportDeviceTest.kt`).
- **Any story that logs a new attribute key or message** adds it to `logger.go`'s lists, and plants its field in the log scan if it can carry one. The messages `transport.go`'s five handlers log are not on the list; Story 5.2, which mounts them, adds them.
- **Any story whose Go code takes an advisory lock** declares its key in `storage/lifetime/lifetime.go` beside `InstanceKey`.

## Owner rulings taken at the read — 1 October 2026

- **Ruling 1, option A.** One list of the supplier's domains in `config`, refused at load, passed by the composition root to Story 2.9's smoke test and FR-50's test. Step (c): **none yet** — the list ships empty; the refusal is proven by the tests' planted list, and the owner gives the domains before Story 2.9. Rejected: no list now; a list from the signed pack.
- **Ruling 2, option A.** AD-20's "only reader" binds the instance and every package it imports; the new seam assertion follows the instance's imports. The CI commands and the test-database helper sit outside it, held by review. Rejected: every package in `server/`.
- **Ruling 3, option A′.** The model adapter uses the SDK's `WithoutEnvironmentDefaults`; both adapters use a proxy-free transport; `config.Load` refuses pgx's twenty-four `PG` variables. Rejected: refusing every such variable by name; nothing for the dependencies.
- **The twenty-four engineering decisions** are endorsed as one batch, as listed.

What this fixes in the tasks: B2, B3 and every task and mutation row marked for an option are carried out for A, A and A′; Group C runs; the other options' text is retained as put and is not carried out.

## For the owner's read — three rulings, twenty-four decisions, and one step of your own

Retained as put. Every item was taken above.

### (a) The rulings, one at a time

**Ruling 1: where the supplier's domains are listed** (fact 13).

The acceptance line says no supplier host can appear on the allow-list. FR-6's smoke test blocks "the supplier's domains", and FR-50 needs a test that no supplier identity endpoint is configured. No document lists those domains, so nothing can refuse one.

- **Option A (recommended): one list in `config`, refused at load.**
  - Any configured outbound host equal to a listed domain, or under one, stops the instance with a named error.
  - The composition root passes the same list to Story 2.9's smoke test and to FR-50's test, so there is one list.
  - Its entries are yours to give: step (c). Until you give them it is empty. Then the refusal does nothing in production, this half of the acceptance line holds only in the tests, and Story 2.9's smoke test has nothing to block.
  - **Cost:** the tree names the supplier's domains. The boundary gate refuses your name forms (1-8 Ruling 2), so a domain carrying one cannot be listed; that is the supplier's entity question, the one 1-8 Ruling 2 raised for the licence. A refusal at load sees only hosts in the environment, not a federation issuer entered in the console later; FR-50's test covers that path.
- **Option B: no list now.** The allow-list is built only from your variables and one vendor host, and a test shows every entry traces to one of them. The list arrives with Story 2.9's egress policy.
  - **Cost:** "no supplier host can appear" is true only while you do not type one in. FR-50's test and 2.9 each build their own list.
- **Option C: the list comes from the signed pack** (Story 2.6).
  - **Cost:** the supplier signs the list of its own domains that the instance blocks, and the refusal waits for 2.6.

**Ruling 2: which of the tree's own code "`config.Load` is the only reader of the environment" binds** (fact 3).

AD-20 binds "all" (spine:212). Besides `config`, three commands and one test helper read the environment: the CI verdict command reads its input; the two gates read the environment to strip the git settings that would redirect git, and hand git the rest; the test-database helper reads the database address and the flag that turns a missing test database into a failure, as the spine's test-database convention requires (spine:278). None of these is part of the instance.

- **Option A (recommended): the instance and everything it imports.** A new seam assertion follows the instance's imports and refuses any environment read on the way, `config` aside. The commands and the test helper are outside it.
  - **Cost:** "all" is read as "the running instance". A command or helper that reads the environment is held by review, not by the check.
- **Option B: every package.** The assertion covers all of `server/`.
  - **Cost:** the CI verdict command takes its input another way (the workflow sets it as a variable today); the two gates can no longer strip git's redirecting settings, so git either inherits the whole environment unfiltered or runs with none; the test helper's database address and required-database flag move out of the environment, and the workflow and every local test command change with them.

**Ruling 3: the instance's dependencies read the environment and the home directory themselves** (fact 4).

Three dependencies read settings that never pass through `config`, so none is validated:
- The model vendor's SDK reads its own variables and, when it finds no key in them, a profile file under your home directory. A profile can carry an address and a key. The composition root always passes both, and those win; but the SDK's federation path and its extra-headers variable still apply.
- pgx reads twenty-four `PG` variables, and up to five files under the home directory: one of them, a root certificate, whenever it exists, which turns `sslmode=require` into a certificate check. A `PG` variable applies wherever `DATABASE_URL` is silent: for example `PGOPTIONS` sets session settings, and `PGSSLROOTCERT` changes which certificates are trusted. pgx has no switch to turn this off.
- Go's HTTP client sends calls through a proxy named in `HTTPS_PROXY`, a host the allow-list does not know.

- **Option A′ (recommended): switch off what can be switched off, and refuse the rest.**
  - The model adapter tells the SDK to read nothing from the environment (the SDK's own option for this), and both adapters use an HTTP client that ignores proxy variables.
  - `config.Load` stops the instance when any of pgx's twenty-four `PG` variables is set, naming it.
  - **Cost:** both adapters change their HTTP client (nothing else in them). pgx's home-directory files stay outside the rule; the instance's container has none, and a developer's machine might. The `PG` names are read from pgx at its pinned version, and each upgrade re-reads them. The Go runtime's own settings (`GODEBUG`, `GOMAXPROCS`, the certificate paths) stay outside too: they are the runtime's, and no option here reaches them.
- **Option A: refuse every such variable by name.** `config.Load` stops the instance when any `ANTHROPIC_` variable, any `PG` variable, or a proxy variable is set. The adapters do not change.
  - **Cost:** every agent session on this machine sets an `ANTHROPIC_` variable, so the instance will not start from one; nor from a developer's shell with the vendor's key exported. The SDK's profile file is still read. Two lists to re-read on each upgrade.
- **Option B: nothing for the dependencies.**
  - **Cost:** a `PG` variable can change the database session or the certificates it trusts, and a proxy variable can route vendor calls through a host the allow-list does not know, with nothing validated.

### (b) Engineering decisions to endorse as one batch

1. **The variable set keeps its names and tightens its checks.** Every value is trimmed and validated; a bad whole number is refused, not defaulted; the log level is one of four words; the model key is required, as the README already says. Errors are five sentinels wrapped with the variable's name and never its value; the first failure in the table's order is returned; the instance exits 1. The Go fields `Coach` and `TTS` become `Model` and `Voice`. The variable names wait for Epic 5 (fact 16).
2. **The dev member variable goes.** It has had no reader since Story 1.3, and the identifier convention trusts no client-supplied identifier (spine:270).
3. **No voice service is a state, not an error.** The loopback default goes: unset means none configured, the instance starts, and no voice adapter is built (prd:61).
4. **The model key is required at start.** UJ-1 lists it among the template's variables (prd:61), and the adapter already refuses an empty one. CI has none by ruling, so tests use a placeholder and never call.
5. **Endpoints are `https`, or `http` to a loopback host only** (NFR-8), with no user information, query or fragment. Hosts are lower-cased and lose a trailing dot before any comparison.
6. **The database connection carries TLS unless it is on the same machine.** A non-loopback `DATABASE_URL` needs `sslmode=require` or stronger. NFR-8 says "TLS on every hop", the spine pins a Postgres image that serves TLS (spine:296), and pgx's default falls back to plain text. Unix-socket URLs are refused.
7. **`config` holds one vendor table, and the composition root always passes a base URL.** The allow-list and the adapter's calls then agree by construction.
8. **The allow-list is a value, not a gate.** It is assembled and logged at start. AD-4 names the network-trace test as what asserts it (spine:98); nothing refuses a connection at run time. A refusing dialer would reach into both adapters' transports and every later outbound client; no text asks for one.
9. **The lifetime connection is its own package under `storage`,** held to the schema runner's rule in assertion 13 (it may not name the `members` table). Its lock key is "instance" in ASCII, declared in the one file every later Go-side lock key joins. Tests use random keys.
10. **Readiness is kept by the maintenance loop, and a probe does no database work.** A probe that timed out mid-statement would make pgx close the lock's connection (fact 9). The loop checks every five seconds, under a context the stop signal does not cancel, and the version is read on the pool's other connection. **Cost:** readiness is up to about fifteen seconds old (one interval plus one check's two five-second bounds). After a lock loss, this copy can answer ready in that window while a waiting copy takes the lock.
11. **An unreachable database is not a configuration error.** The instance starts, answers liveness, reports not ready and retries.
12. **The probes are registered by a new `transport.Health`,** not by `Route`: the five routes whose handlers left are not mounted, and `Route`'s seven test call sites do not change. Readiness reaches `transport` as a function.
13. **`/readyz` answers 503 with `{"error":"not_ready"}` and never the reason.** The reason is logged when the state changes, in fixed words.
14. **The access log is in `transport`,** with the convention's four fields; the route is the matched pattern, never the path. It recovers a handler's panic and aborts the response without the server's log line, which carries the client's address.
15. **The standard `log` package and the HTTP server's error log go through one writer that logs a fixed line and drops the text.** Both would otherwise write past `slog` (fact 11).
16. **The logger is the standard library's text handler to stderr,** as the spine's log records (memlog:23), with an allow-list of attribute keys and of messages: an attribute not on the list is dropped, so is every attribute inside a group, the built-in keys are kept only with values of their own kind, and a message not on the list is replaced with "message withheld". A deny-list would pass a banned field under a new key. **Cost:** a story that logs a new key or message adds it, or it is silently dropped or withheld.
17. **AC 7 is three checks.** A test over `config`'s variable words and field words for tenant and organisation; the table half is Story 2.4's schema gate, since the schedule has no such column; the code-path half is review. "Operator", "account" and "workspace" are not refused.
18. **Assertion 19 resolves import aliases, refuses dot imports of `os` and `syscall`, and counts the home, cache, config and temp directory lookups as environment reads.** It reads Go source only: a dependency's own reads are Ruling 3's.
19. **The shutdown order is: not ready, stop the loop, stop serving, release the lock.** A waiting copy becomes ready only after this one stops. The session `closing` frame is Story 5.2's.
20. **No pin moves.** pgx is already a direct requirement; `go.mod` and `go.sum` do not change.
21. **The log scan and the health tests run in the `test` job; no new job.** The acceptance line does not add them to the required-checks file, while every story that adds a required check says so (fact 22). The first one-test required check is Story 2.6's pack test, which builds the proof that a single test ran.
22. **`config`'s tests never read the environment, and one test drives the real `main`.** E3 runs `main` in a subprocess with an explicit environment. That proves `Load` passes the environment and the supplier list to the checks, which no in-process test can, and that the refusal line carries the variable's name and not its value.

23. **Assertion 14's entrypoint becomes `cmd/<name>/main.go`.** The record offers this or a naming rule for sub-package files (dw:144); a rule in the check holds where a naming rule needs review.
24. **The probes are `/healthz` and `/readyz`, outside `/v1/`.** AD-24 names them (spine:238), and so does the acceptance line; the general naming convention puts routes under `/v1/` (spine:273). The specific name is taken over the general rule.

### (c) A step of your own

- **Under Ruling 1 option A:** the supplier's domains, as host names, or "none yet". Each must pass the boundary gate. This does not block the build: an empty list ships, and the tests prove the refusal with a planted one.

## Dev Agent Record

### Agent Model Used

Claude Opus 5.5 (`claude-opus-5-5`), 1 October 2026.

### Debug Log References

- **Preconditions.** P1: #124 merged as b034359; `git diff 693bcd6 origin/main -- server` is empty, so nothing this story names changed. P2: the read is recorded above. P3: the archive setting prints a path in the main clone's worktree. P4 at `$BASE` = 28c5746 (`origin/main`): `gofmt -l .` empty, `go vet ./...` 0, `go test -race -count=1 ./...` 0 with the database and 0 skips, "all 18 seam assertions pass". P5: both modules are in the cache; `go.mod` pins v1.66.0 and v5.10.0.
- **Where.** Branch `story/2-2-configuration-and-health`, cut from `origin/main` at 28c5746 (2.1 had merged). Scratch database `s22_test`, made for this story.
- **Prior art.** Round three's literal trial tree was read file by file against this text before any of it was used. Where it differed from the text, the text won (Completion Notes, "Departures from the trial").
- **G1, at the tip** (from `$WT/server`): `gofmt -l .` empty; `go build ./...` ok; `go vet ./...` ok; `go test -race -count=1 ./...` exit 0 with the database, 0 `--- SKIP` in a verbose run; seam check "all 19 seam assertions pass", exit 0, printing the one `context.WithoutCancel` line at `cmd/instance/main.go:162` that the design anticipates; `denyscan ..` "1192 tracked files scanned for secrets … no secret in a tracked file", exit 0; `denyscan -history 28c5746 ..` "134 commits and 558903 added lines scanned for secrets; none found", exit 0; boundary gate "1192 files, 0 unallowed hits … self-test passed", exit 0.
- **G2, the census.** 273 tests at `$BASE`, 315 at the tip. The six that left are all in `config`: `TestDefaultModelIDs` and `TestPermittedModelsStillLoad` (→ `TestTheDefaults`), `TestFableFiveIsUnconfigurable` and `TestFableFiveIsUnconfigurableUnderAnyIdentifier` (→ `TestTheForbiddenModelIsRefusedInEverySlot`), `TestValidateRejectsIncompleteConfiguration` (→ `TestARequiredVariableUnsetOrEmptyIsMissing`), and `TestVendorSwapIsConfigurationOnly`, retired without successor. Every successor exists.
- **G4.** The pattern fires 32 times on `config.go` at `$BASE` and finds nothing at the tip over every listed path (exit 1). No FR or NFR number is kept in a comment. The archive's forms file was proven against an archived document that names the business (4 lines), then found nothing over the listed paths or any file this branch changes (exit 1).
- **G5.** `os.(Getenv|LookupEnv|Environ|ExpandEnv)` outside tests: `config/config.go:300`, `storage/dbtest/dbtest.go` (four), `cmd/requiredchecks/main.go:60`, `cmd/boundary/main.go:476`, `cmd/denyscan/history.go:188`. Nothing else.
- **A live run.** The built binary, started from an agent shell that sets `ANTHROPIC_BASE_URL`, with a loopback `DATABASE_URL` on a database the migrator has not reached: `/healthz` 200 `{"status":"live"}`, `/readyz` 503 `{"error":"not_ready"}`, log lines `starting … hosts=[api.anthropic.com]`, `not ready reason=schema_behind`, two `request` lines with the route pattern; SIGTERM gave `not ready reason=stopping`, `stopped`, exit 0.

#### G3, the mutation table

Run by one script over a detached worktree at the group F tip (3ded1e2), with the database. Each row backs up its files byte for byte, applies (a), requires the touched packages to compile (`go vet`), runs every package the mutation can reach (the mutated package and `cmd/instance`, its only importer) and requires a `--- FAIL` and each named red; then applies (b) with the mutation kept, requires it to compile, and requires the same packages green; then restores. The worktree was clean after the run. Neuterings are constant-false conditions around the assertions that fired; row 36's makes the exemption constant-true, which makes the same breach statement unreachable.

| # | Mutation | (a) | (b) | Tests red in (a) |
|---|---|---|---|---|
| 1 | load treats an unset DATABASE_URL as set | RED 1 | GREEN | `TestARequiredVariableUnsetOrEmptyIsMissing` |
| 2 | the whole-number parser returns the default on a parse error or a value below 1 | RED 2 | GREEN | `TestEachRefusedValueIsInvalid`, `TestNoErrorHoldsTheValueItRefused` |
| 3 | the level check accepts any word | RED 3 | GREEN | `TestEachRefusedValueIsInvalid`, `TestMainRefusesABadLogLevel`, `TestNoErrorHoldsTheValueItRefused` |
| 4 | the loopback test in the endpoint rule returns true for every host | RED 1 | GREEN | `TestAnEndpointIsHTTPSOrLoopback` |
| 5 | the variable errors are wrapped with %s: %q of the value | RED 2 | GREEN | `TestMainRefusesABadLogLevel`, `TestNoErrorHoldsTheValueItRefused` |
| 6 | the supplier comparison is equality only | RED 1 | GREEN | `TestASupplierHostIsRefused` |
| 7 | the host keeps its trailing dot | RED 2 | GREEN | `TestASupplierHostIsRefused`, `TestTheAllowList` |
| 8 | the dependency list loses PGOPTIONS | RED 2 | GREEN | `TestADependencyVariableIsRefused`, `TestMainRefusesADependencyVariable` |
| 9 | the sslmode rule accepts prefer | RED 1 | GREEN | `TestTheDatabaseURL` |
| 10 | the query-key list admits host | RED 1 | GREEN | `TestTheDatabaseURL` |
| 11 | INSTANCE_TENANT added to variables | RED 1 | GREEN | `TestNoConfigurationKeyCarriesATenantScope` |
| 12 | Load passes a lookup that finds nothing | RED 2 | GREEN | `TestMainRefusesABadLogLevel`, `TestMainRefusesADependencyVariable` |
| 13 | Maintain treats pg_try_advisory_lock's false as taken | RED 5 | GREEN | `TestASecondCopyNeverBecomesReady`, `TestAStopCannotCutAStepShort`, `TestOneHolderTakesTheLockAndASecondWaits`, `TestProbesCannotMoveTheLock`, `TestTheStopOrder` |
| 14 | Maintain skips the ping when the lock is held | RED 1 | GREEN | `TestATerminatedBackendIsLostAndRetaken` |
| 15 | discard is a plain conn.Close() | RED 1 | GREEN | `TestDiscardEndsTheSession` |
| 16 | Maintain skips the version comparison | RED 2 | GREEN | `TestOneCopyBecomesReadyWhenTheSchemaIsApplied`, `TestTheSchemaVersionIsAtLeastTheExpectedOne` |
| 17 | the comparison is equality | RED 1 | GREEN | `TestTheSchemaVersionIsAtLeastTheExpectedOne` |
| 18 | Ready pings the pinned connection under an already-ended context before answering | RED 5 | GREEN | `TestASecondCopyNeverBecomesReady`, `TestAStopCannotCutAStepShort`, `TestProbesCannotMoveTheLock`, `TestTheSchemaVersionIsAtLeastTheExpectedOne`, `TestTheStopOrder` |
| 19 | the maintenance goroutine passes Maintain the run's own context | RED 1 | GREEN | `TestAStopCannotCutAStepShort` |
| 20 | /healthz calls ready | RED 3 | GREEN | `TestAnUnreachableDatabaseIsNotReadyAndDoesNotExit`, `TestLivenessAnswersWhileReadinessFails`, `TestOneCopyBecomesReadyWhenTheSchemaIsApplied` |
| 21 | the 503 body is err.Error() | RED 1 | GREEN | `TestReadinessAnswersEachState` |
| 22 | AccessLog logs r.URL.String() as route | RED 2 | GREEN | `TestLogScanPath2TheAccessLog`, `TestTheAccessLogCarriesOnlyItsFourFields` |
| 23 | allowOnly's key list admits every key | RED 1 | GREEN | `TestLogScanPath1TheLogger` |
| 24 | allowOnly keeps attributes inside a group | RED 1 | GREEN | `TestLogScanPath1TheLogger` |
| 25 | allowOnly keeps any msg | RED 1 | GREEN | `TestLogScanPath1TheLogger` |
| 26 | redirectStandardLog sets no output | RED 1 | GREEN | `TestLogScanPath4TheStandardLogAndTheServer` |
| 27 | AccessLog does not recover | RED 1 | GREEN | `TestAPanickingHandlerIsLoggedOnceAndTheServerLogsNothing` |
| 28 | the start line logs cfg.Model.APIKey under hosts | RED 1 | GREEN | `TestLogScanPath3Start` |
| 29 | the capture is pointed at a discarded writer (a test row) | RED 4 | GREEN | `TestLogScanPath1TheLogger`, `TestLogScanPath2TheAccessLog`, `TestLogScanPath3Start`, `TestLogScanPath4TheStandardLogAndTheServer` |
| 30 | Holder.Close runs before Shutdown | RED 2 | GREEN | `TestAStopCannotCutAStepShort`, `TestTheStopOrder` |
| 31 | the model adapter drops WithoutEnvironmentDefaults | RED 1 | GREEN | `TestTheSDKTakesNoHeaderFromTheEnvironment` |
| 32 | the model adapter's transport keeps the default Proxy | RED 1 | GREEN | `TestTheModelTransportIgnoresProxyVariables` |
| 33 | the voice adapter's transport keeps the default Proxy | RED 1 | GREEN | `TestTheVoiceTransportIgnoresProxyVariables` |
| 34 | Health does not register /readyz | RED exit 1 | GREEN | seam check exit 1 |
| 35 | a statement naming members in storage/lifetime | RED exit 1 | GREEN | seam check exit 1 |
| 36 | context.Background() in a new cmd/instance/health/main.go, package health | RED exit 1 | GREEN | seam check exit 1 |
| 37 | os.Getenv("X") in cmd/instance/wire.go | RED exit 1 | GREEN | seam check exit 1 |
| 38 | import sys "os" and sys.Getenv in transport/health.go | RED exit 1 | GREEN | seam check exit 1 |
| 39 | os.Getenv in storage/lifetime/lifetime.go | RED exit 1 | GREEN | seam check exit 1 |
| 40 | the clean tree, with storage/dbtest and three commands reading the environment | exit 0 — seamcheck: all 19 seam assertions pass | — | — |
| 41 | a twentieth entry registered without raising the count | exit 2 | exit 0 — seamcheck: all 20 seam assertions pass | — |

Where the run departs from the table as written:
- **Rows 2 and 3** also redden `TestNoErrorHoldsTheValueItRefused`: its planted value is now accepted, and this test now fails on an accepted value (Completion Notes). (b) also neuters that assertion.
- **Row 16**: A3's first fresh-schema assertion is a `t.Fatalf`, so (a) shows only it; (b) neuters both, and the second then holds.
- **Row 17**: the later-row case has two assertions, `Maintain`'s and `Ready`'s; (b) neuters both.
- **Row 18**, first run: (b) stayed red. Under the mutation every probe ends the lock's connection, so with a one-millisecond retry the stop-step test's first copy never stays ready, and its precondition `eventually(… 200)` timed out. The row was amended to neuter that precondition too, and re-run: (a) RED 5, (b) GREEN. A3's `Ready after Apply` also fires once `Maintain after Apply` is neutered; (b) neuters both.
- **Row 30**, first run: (b) stayed red. Releasing the lock before `Shutdown` is also caught by the stop-step test, which holds a request open across the stop. The row was amended to list it and neuter it, and re-run: (a) RED 2, (b) GREEN.
- **Row 13** runs in 16 seconds rather than about 65: under the mutation both copies are ready at once, so the E2 tests stop early. Its (b) has no failure.
- Every other row behaved as written, first time.

#### The code review's patches, and the table again

At 69f99f6, the same script re-ran all 41 rows and ran eleven new rows, one for each guard the patches added. All 52 behave as written: every (a) red with its named tests, every (b) green, the worktree clean after the run. Rows 1–41 match the table above, except where the new tests also catch a mutation:
- **Row 6** also reddens `TestNoErrorHoldsTheValueItRefused`, whose supplier echo case is a subdomain that equality accepts.
- **Row 8** also reddens it, through its `PGOPTIONS` echo case.
- **Row 30** also reddens the two new stop tests' step order (RED 4).

All three rows' (b) neuter the extra assertions. Rows 6 and 8 were re-run after one instrument slip of mine: my first neutering of the new echo case wrapped its `continue` too, so the test panicked on a nil error; it now neuters only the `t.Errorf`.

The table for the eleven new rows:

| # | Mutation | (a) | (b) | Tests red in (a) |
|---|---|---|---|---|
| 42 | the maintenance loop runs under the signal's context only (serving failing does not stop it) | RED 1 | GREEN | `TestAServeFailureStopsTheInstance` |
| 43 | DATABASE_URL's scheme is not matched in lower case | RED 1 | GREEN | `TestTheDatabaseURL` |
| 44 | the access log names the method as the client sent it | RED 2 | GREEN | `TestLogScanPath2TheAccessLog`, `TestTheAccessLogCarriesOnlyItsFourFields` |
| 45 | a shutdown overrun does not close the remaining connections | RED 1 | GREEN | `TestAShutdownPastItsBoundClosesConnectionsBeforeTheLockGoes` |
| 46 | an endpoint host need not be ASCII | RED 1 | GREEN | `TestASupplierHostIsRefused` |
| 47 | the model adapter does not hand the SDK its own client | RED 1 | GREEN | `TestTheVendorCallGoesThroughTheAdaptersClient` |
| 48 | an endpoint's host is checked before it is normalised | RED 1 | GREEN | `TestAnEndpointIsHTTPSOrLoopback` |
| 49 | an endpoint's port is not checked | RED 1 | GREEN | `TestAnEndpointIsHTTPSOrLoopback` |
| 50 | a Maintain that ends after the stop still logs | RED 1 | GREEN | `TestAMaintainEndingAfterTheStopLogsNothing` |
| 51 | taking the lock has no step bound | RED 1 | GREEN | `TestASilentDatabaseIsGivenUpAfterTheBound` |
| 52 | the dependency refusal is wrapped with the value | RED 2 | GREEN | `TestMainRefusesADependencyVariable`, `TestNoErrorHoldsTheValueItRefused` |

After the patches: `gofmt` empty; `go vet` ok; `go test -race -count=1 ./...` exit 0 with the database, 0 skips; seam check "all 19 seam assertions pass"; the one-copy test, now bound to ten intervals, passed 15 of 15 runs under the race detector.

### Completion Notes List

- **AC 1.** `config.Load` is one line over `load`, which refuses pgx's twenty-four `PG` variables, then walks one ordered table of thirteen variables, then builds the allow-list and refuses a supplier host. Five sentinels, each wrapped with the variable's name and never its value. `cmd/instance` exits 1 with one `configuration refused` line. `TestMainRefuses…` drive the real `main` in a subprocess with an explicit environment.
- **AC 2.** `cmd/instance` is the only importer of `config` and the only place adapters and the lifetime holder are built; `wire.go` fills `model.Config` and `voice.Config` from configuration values.
- **AC 3.** `Config.AllowList` holds the model vendor's host (the endpoint's, or the vendor table's) and the voice host when one is configured, normalised, sorted and unique. `supplierDomains` ships empty (Ruling 1, step (c): none yet); the refusal is proven by the tests' planted list, and E3's loop logged that it ran zero times.
- **AC 4.** `transport.Health` registers `GET /healthz` and `GET /readyz`; readiness is the lifetime holder's last recorded state (the lock on a live connection and the recorded schema version at least `schema.Expected()`), never the GPU, and a probe does no I/O.
- **AC 5.** `storage/lifetime` takes a session advisory lock on `InstanceKey` on a pinned connection and discards that connection to release it. E2 shows a second copy on the same key never ready, not even under five hundred probes hung up mid-request, nor during a stop with a request open.
- **AC 6.** One `slog` text handler on stderr with an allow-list of keys and of messages; the standard `log` package and the server's error log go through one writer that logs a fixed line. The log scan plants twelve fields through the logger (four ways), the access log, the start line, the standard log and the server's error log, with a control on each path; E3 is the fifth path.
- **AC 7.** `TestNoConfigurationKeyCarriesATenantScope` over the variable names and `Config`'s field names; the table half is Story 2.4's, the code-path half review.
- **Ruling 3, A′.** The model adapter passes `option.WithoutEnvironmentDefaults()` and its own client; both adapters' transports ignore the proxy variables. `TestTheSDKTakesNoHeaderFromTheEnvironment` shows a planted extra-headers variable no longer reaches a call.
- **Departures from the trial,** each a fix to meet this text:
  - `logger.go`'s fixed messages lacked `"listen failed"` and `"adapters refused"`, both on the design's list; without them those lines would have printed as "message withheld".
  - `TestNoErrorHoldsTheValueItRefused` passed silently when a planted value was accepted; it now fails then, since an accepted value proves nothing about the error's text.
  - B4's `?connect_timeout=abc` (refused) and `?connect_timeout=5&application_name=x` (accepted) cases were missing.
  - E3's base set lacked `INSTANCE_ADDR=127.0.0.1:0`.
  - The one-copy and unreachable-database tests now wait for the listener before probing (E2).
  - The README lacked F1's Ctrl-C line.
  - `deferred-work.md`'s new section carried six of the owed items; it now carries all of them.
  - `lifetime.Maintain`'s comment restored the design's "with a context nothing but the process's end cancels".
  - `TestTheRouteListIsPinned`'s fixture slice is named `seven`, since it holds seven.
- **Not done here,** as the story says: the migrator, role pools and the instance secret (2.3); the pack in readiness (2.6); the audience guard (2.8); Railway's variables (2.9); the session routes (5.2). No CI job was added (decision 21) and `go.mod` did not change (decision 20).

### File List

- `README.md` (modified)
- `ci/required-checks.tsv` (modified)
- `_bmad-output/implementation-artifacts/deferred-work.md` (modified)
- `_bmad-output/implementation-artifacts/sprint-status.yaml` (modified)
- `_bmad-output/implementation-artifacts/2-2-configuration-the-composition-root-and-health.md` (modified)
- `server/adapters/model/anthropic.go` (modified)
- `server/adapters/model/model.go` (modified)
- `server/adapters/model/environment_test.go` (new)
- `server/adapters/voice/voice.go` (modified)
- `server/adapters/voice/proxy_test.go` (new)
- `server/cmd/instance/main.go` (new)
- `server/cmd/instance/wire.go` (new)
- `server/cmd/instance/logger.go` (new)
- `server/cmd/instance/instance_test.go` (new)
- `server/cmd/instance/main_test.go` (new)
- `server/cmd/instance/logscan_test.go` (new)
- `server/cmd/seamcheck/environment.go` (new)
- `server/cmd/seamcheck/environment_test.go` (new)
- `server/cmd/seamcheck/entrypoint_test.go` (new)
- `server/cmd/seamcheck/lifetime_test.go` (new)
- `server/cmd/seamcheck/layout.go` (modified)
- `server/cmd/seamcheck/main.go` (modified)
- `server/cmd/seamcheck/seamcheck_test.go` (modified)
- `server/config/config.go` (rewritten)
- `server/config/config_test.go` (rewritten)
- `server/storage/dbtest/dbtest.go` (modified)
- `server/storage/dbtest/dbtest_test.go` (new)
- `server/storage/lifetime/lifetime.go` (new)
- `server/storage/lifetime/lifetime_test.go` (new)
- `server/storage/schema/schema.go` (modified)
- `server/storage/schema/version_test.go` (new)
- `server/transport/health.go` (new)
- `server/transport/health_test.go` (new)

### Change Log

- 1 October 2026: developed from 28c5746 in seven commits (groups A to F, then this record). All seven acceptance criteria met under Rulings 1 A, 2 A and 3 A′; nineteen seam assertions; all 41 mutation rows as recorded above, two of them amended and re-run. Status `review`.
- 1 October 2026, code review: three layers on c710903. 15 patches applied in 69f99f6, 7 deferred (`deferred-work.md`), 14 dismissed. Two of the patches matter most. A `DATABASE_URL` whose scheme was not in lower case could reach a remote host in plain text past the TLS rule. `run` never returned when serving failed before a signal. All 52 mutation rows as recorded. Status `done`.
