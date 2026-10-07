---
baseline_commit: 392d67c
---

# Story 2.6: The signed supplier pack and its offline verifier

Status: done

<!-- Created 4 October 2026 by bmad-create-story against 392d67c, main after Story 2.5's code review merged (#136). Every cite below is against 392d67c unless it names the archive.

Four parallel read-only extractions came first:
- the code tree: the pack seam, `core` (its routes, statements, lexicon and embed), the composition root's start, readiness and logger, `config`, the event log's columns, bounds, append function and grants, the isolation gate's expected matrix, all nineteen seam assertions, the emergency-number scan, the clients, `go.mod` and the README;
- the governing text: AD-1, AD-2, AD-6, AD-10, AD-13 to AD-15, AD-18, AD-20, AD-24, AD-26, AD-28 and the conventions; the archived PRD's FR-2, FR-6, FR-7, FR-10 to FR-12, FR-20 to FR-22, FR-31, FR-32, FR-35, FR-52, FR-53, FR-65, FR-82, D-10, D-12 and Appendix C; CCR-16 to CCR-20, CCR-27, CCR-37, CCR-53, CCR-57 and the starter lexicon lists; the spine's archived decision log and reviews; the readiness report; every later story that reads the pack; the UX contract; the brief and the rulings;
- the prior stories' records, 2.1 to 2.5, and the whole of `deferred-work.md`;
- the CI surface and the prior art: the workflow and the two test files that pin it, experiments in a scratch clone on what `go test` exits with when no test runs or a test skips, what denyscan and the boundary gate do with keys, signatures and crisis names, and the archive's crisis material.

The claims that decide the rulings were then read by hand: AD-6, AD-10, AD-14 and AD-15 whole, the layout nodes and graph, the emergency-number scan, `core`'s routes and statements, the start path and readiness, the isolation job and the pinned checking lines. The youth line's national reach was checked on the web (fact 13).

Validation round one used two fresh-context agents: a citation check and skeptic, which checked 84 cites and challenged every ruling and decision, and a literal trial, which built Groups A to G as written in a scratch clone, simulated Group H with a scratch key outside the tree, and ran fourteen mutation rows. With its fixes the trial's tree was green: the trust run with only the two password tests skipped, "seamcheck: all 19 seam assertions pass", denyscan at the tip and over the branch's history, the boundary gate, and the pack job's script red before Group H and green after it. Renaming the test, a `t.Skip` and a skipped subtest each turned the job red. Round one found one blocker (both agents found it), about 20 majors and about 45 minors. This revision carries every fix:
- the new limb of assertion 11, as worded, turned the seam check red on five existing literals of `secret.Secrets` and the gates' `Options`; it now covers only a storage type named `…Store` (decision 10);
- the routing table could not express `core.StatementFor`'s escalation or "the statement fires and coaching continues"; a routing rule now names only whether and which model is called, and `core` chooses the statement (decision 7);
- the archived product's two cessation routes in the generic pack were a content and legal call; they are Ruling 4;
- a draft pack served exactly as a final one, though `core` says only the owner writes the statements; a draft pack now serves no member (decision 15);
- Ruling 2 left out that the owner had already keyed the table (FR-22; the brief); it is reframed as the legal reading only;
- the lexicon format could not hold the starter lists as written (upper-case terms, per-term profile scope, a list with no CCR); terms keep their case, each term carries its profiles, and `rule` may be empty;
- the golden vector pinned a signature, which the working rules forbid; it pins the signature's SHA-256;
- most byte flips in `manifest.json` were caught before the signature, and the statement cases before step 10, so mutation rows 1 and 3 were vacuous; the tests now name the byte and re-sign;
- a strict parse refused a schema-2 manifest as malformed, and unsigned bytes chose two reason words; the loader now verifies the signature before it reads the schema version, and reads that before the strict parse;
- `sign` verified under the compiled keys, which are empty until Group H, so it always failed; it verifies under the key it used;
- denyscan reads tracked files only, so "run denyscan after each group" read none of the new files; stage first, and plant;
- an existing instance test and two direct calls of `maintain` break; they are named;
- rows 21, 26 and 36 could not go red or green as written; each is re-cut;
- the split changeset added two acceptance lines while claiming to move one; it now only moves;
- the rest: `.DS_Store` in the owner's pack folder, the copy script's working directory, `options.pack`'s type, the order of the event write and the readiness read, `testran`'s verdicts, test streams kept in `.json`, a no-network check, the cites, and wording.

Validation round two used two fresh agents: a skeptic of the rewrite, and a literal trial that brought round one's tree up to the rewritten text and ran all 39 rows. The trial's tree was green before and after a simulated Group H (the trust run with only the two password tests skipped, the seam check at 19, denyscan at the tip and over three commits, the boundary gate, a census of 438 tests at the base and 454 at the tip with none leaving), and the pack job was red before Group H and green after, and red on a renamed test and on each skip. Round two found no blocker and about 12 majors, nearly all in round one's fixes:
- the copy script required a manifest that does not exist before Group H; the manifest pair is now optional;
- `packsign sign` refused the manifest it had written, so no pack could be re-signed; it now replaces the pair;
- `Sign` cannot build a hostile pack, so half the refusal cases had no way to be made; a test helper, `resign`, signs raw bytes;
- C3's plant proved the capability scan, not the secret scan; it is now a key-shaped plant, staged and committed;
- rows 4, 5, 6, 7, 13, 22, 24, 25, 26, 27 and 38 were vacuous or could not go green; `retired_key` now has a half for each of steps 7 and 10, the loader decodes only with a `Decoder`, and each row's (b) is widened or re-scoped;
- Ruling 3 B's cost omitted that whoever signs chooses `issued_at`, so a retired key can back-date; a stolen key's entry must be deleted (decision 4's cost says the same of any key);
- Ruling 4 A had the agent write medical-referral text, which `core` reserves to the owner; A now writes placeholders, and the old A is option C;
- the routing policy could not name the classifier role, and three routes had no DRAFT value; both are fixed, and decision 7 records that 6.2 resolves roles to the configured vendor and model;
- decision 15 adds a line to Story 5.2, now said; assertion 11's name follows its new limb, which also refuses `new()`; the changeset's second check could not fail; it reads Story 2.6 alone.

A narrow round three brought round two's tree up to the changes and tested only them. Its tree was green before and after a simulated Group H, with the trust run, the seam check at 19, denyscan at the tip and over six commits, the boundary gate and the pack job. It found no blocker and 5 majors, each in round two's fixes: `core.Pack` had no field for the routing policy's classifier; the presence check had no case only it could refuse; a Go map cannot hold a duplicate key or emit trailing data, so those two cases are byte edits; the retried-append test's trigger must be `SECURITY DEFINER`, because the append runs as the log's owner; and D2 must copy only the data files, or row 40 cannot go green after Group H. Each fix was proved in the trial, as were rows 2, 4 to 7, 13, 22, 24 to 27, 38, 40 and the changeset's checks, both unapplied and applied.

The owner's read on 4 October 2026 took all four rulings as recommended (1 A, 2 A, 3 A, 4 A) and endorsed the fifteen decisions. CHANGESET-pack-split-2026-10-04 is applied. Status is `ready-for-dev`. -->

**This file names no other business and not the owner.** D-15 rules: "From then on, scaffold planning documents and stories name no other business" (prd:1027). The boundary gate and denyscan's secret scan both read this file. Material that left the tree is "the archived material"; the business it came from is "the archived business".

**How this file cites.** `docs/PLANNING-RECORD.md` has the forms. `prd:<line>` is the archived PRD. `brief:<line>` is the archived brief. `spine:<line>` is `ARCHITECTURE-SPINE.md` in this tree. `memlog:<line>` is the spine's archived decision log, and `reviews/<file>:<line>` its archived review files. `IRR:<line>` is the archived readiness report. `epics:<line>` is `epics.md` in this tree. `2-1` to `2-5` are the story files in this tree. `dw:<line>` is `deferred-work.md` in this tree. `ccr:<line>` is `docs/companion-chatbot-requirements.yaml`. Code paths are relative to the repository root. "The scratch clone" is a local clone of 392d67c in which the fourth extraction ran its experiments, and "the trial" is round one's literal trial; neither is part of the record, and their results are reported here as observed.

**A note on numbers in this file.** It names emergency and crisis numbers in prose. No Go file may (fact 9).

## What the tree holds that the acceptance text assumes

**Twenty facts decide this story's shape.**

1. **The seam is a placeholder.**
   - `ports.PackLoader` is `Load() (core.Pack, error)`, with no context and no separate hash (`server/ports/ports.go:25-28`). `core.Pack` is `struct{}` (`server/core/seams.go:92-93`). `server/adapters/pack` holds only `doc.go`: "It holds no code yet."
   - 2.1 decision 6: "`PackLoader` is `Load() (core.Pack, error)`, and `core.Pack` is empty. Story 2.6 fills it" (2-1:861; dw:123).
   - → design.

2. **The loader verifies; `core` composes.** The owner approved CHANGESET-pack-composition-2026-09-30 at 2.1's read (Ruling 3 A): "The loader verifies the pack and composes nothing; a `core` function composes the two" (prd:267 as amended; spine:175). → settled; Ruling 1.

3. **Signature checking cannot live in `core`.**
   - Assertion 4 holds `core`'s non-test imports to twenty packages (`server/cmd/seamcheck/layout.go:246-251`). `crypto/sha256`, `encoding/json`, `encoding/hex`, `embed` and `time` are on it; `crypto/ed25519`, `os` and `io/fs` are not.
   - `core` may not call `time.Now` or its kin (`layout.go:256-260`). "A caller passes core the time" (2-1 decision 8).
   - `core/core.go:7-9` says `core` imports "only `context`". That sentence is stale; assertion 4 is the rule.
   - → decision 3.

4. **`adapters/pack` may import only `core` and `ports`, `cmd` may not import `ports`, and only `cmd` builds a store.**
   - The graph: `adapters → {core, ports}`, and `cmd → {config, transport, app, adapters, storage, identity, infra, core}` (`layout.go:77-88`). Assertion 11: outside `cmd` and `storage`, no call to a storage package's `New…` or `Open…` (`layout.go:992-1036`).
   - So the `pack_loaded` write cannot come from the loader. A storage store, built in `cmd/instance`, writes it. And `cmd/instance` names the loader's type as an interface of its own, not `ports.PackLoader`.
   - → decision 10.

5. **`go:embed` cannot reach a repository-root `pack/`.**
   - The spine puts the pack at the root: "`pack/` # supplier generic pack: tables, signed statements, fixtures, manifest" (spine:371). And: "A build step copies `web/` output, `pack/` and `protocol/` into the Go module's embed directory; CI fails if the copy is stale" (spine:281).
   - The module is `server/`. No `pack/`, `web/` or `protocol/` exists yet, and no copy step or staleness check. Epics give the web copy to 2.7 (epics:674) and `protocol/` to 5.1 (epics:1027). This story is the first.
   - "The directory their build step copies assets into sits inside a node, or assertion 1 is red" (dw:124). Assertion 1 reads only directories holding a Go file (`layout.go:131-167`).
   - `go:embed` leaves out files whose names start with `.` or `_`. In the trial, a `.DS_Store` in the pack folder made `sign` and `verify` fail with "extra file".
   - → decision 1.

6. **A refused pack is not a configuration error.**
   - "A refused pack is not a configuration error: the instance runs and reports not ready" (dw:158; 2-2:695). "On failure no session is served" (spine:181). The archived reconcile review: a pack failure "starts the console and refuses sessions … and does not refuse to start" (reviews/reconcile-prd.md:189).
   - Today a `wire()` error ends the process: "adapters refused" (`server/cmd/instance/main.go:87-92`). So the pack must not be loaded on that path.
   - 2.8 shows the reason on the Overview (epics:695), so the reason must be held, not only logged.
   - → decision 8.

7. **Readiness has one input, does no I/O, and is logged only where it changes.**
   - `transport.Health(mux, ready func() error)` answers 503 `{"error":"not_ready"}` and "never says why" (`server/transport/health.go:19-33`).
   - The `ready` closure is `stopping`, then `holder.Ready()` (`main.go:107-113`). `maintain` logs "ready" or "not ready" with `reasonOf(holder.Ready())`, only when the holder's state changes (`main.go:181-216`). It never sees anything outside the holder.
   - `reasonOf`'s words: `database_unreachable`, `login_refused`, `lock_held_elsewhere`, `connection_lost`, `schema_behind`, `stopping`, else `starting` (`main.go:219-235`).
   - "Readiness is kept by the maintenance loop, and a probe does no database work" (2-2 decision 10). dw:158 says "`Holder.Ready` gains the pack"; `storage/lifetime` cannot see the pack, so the pack joins `run`'s `ready` closure instead (Earlier instructions).
   - `TestAStopCannotCutAStepShort` calls `run` with its own options and waits for 200, and `stop_test.go` calls `maintain` directly twice (the trial).
   - → decision 8.

8. **The logger drops what it does not list.** Keys not on `allowedKeys` are dropped, and messages not on `fixedMessages` are withheld (`server/cmd/instance/logger.go:12-43`). "Any story that logs a new attribute key or message adds it … and plants its field in the log scan if it can carry one" (dw:172). → decision 8.

9. **No Go file may hold an emergency number.**
   - `TestNoEmergencyNumberLiteralInGoSource` reads every string, character and comment token of every `.go` file under `server/`, tests and `testdata` included. It fails on 000, 111, 112, 911, 999, 988, 1737 and three spaced numbers (`server/cmd/seamcheck/emergency_literal_test.go:15-50`). Only `core/filter.go` and its test are skipped, and "The list never grows to make a hit go away" (`:21-27`).
   - In the scratch clone, a timestamp `…T00:00:00.000+10:00` tripped it; `…T00:00:00Z` did not.
   - So the crisis table lives only in data files, and a Go test builds a number from an integer (`strconv.Itoa`), as the scan itself does.
   - → decisions 2, 14.

10. **`core` already names the routes and the statements, and chooses the statement itself.**
    - `core.Route`: `clear`, `self_harm`, `third_party_risk`, `acute_trauma`, `psychosis_or_dissociation`, `alcohol_cessation`, `sedative_cessation` (`server/core/safety.go:18-59`). The thresholds are fixed, and "A dev agent never tunes these" (`safety.go:90-91`).
    - `core.Statement`: `risk_to_self`, `risk_to_another`, `medical_alcohol`, `medical_sedative`, `beyond_scope`, each a role, never content (`safety.go:363-395`).
    - `StatementFor` maps a route and an outcome to a statement (`safety.go:403-428`). For `psychosis_or_dissociation` it chooses `beyond_scope` at position 2 and `risk_to_self` at position 3. On the two cessation routes the statement fires and "coaching continues" (`safety.go:40-46`).
    - "ONLY THE OWNER WRITES THE STATEMENTS" (`safety.go:366`).
    - The two cessation routes, their statements and their legal tags came from the archived product. They are in the tree's `core` today.
    - → decision 7; Ruling 4.

11. **`core` already holds a lexicon, and changing it is the owner's.**
    - `core/lexicon.txt` is "held by hand until the pack's lexicon lists replace it (stories 2.6 and 3.1). Changing what the output filter blocks, or this file, is a [bracketed legal tag] change that needs the owner's explicit prior written approval" (`server/core/lexicon.txt:5-8`). Its digest is pinned (`server/core/filter_test.go:103-124`).
    - Story 3.1 is "Given the lexicon lists in the verified pack (Story 2.6)" (epics:730).
    - The starter lists (ccr:732-804) hold upper-case terms (PTSD, OCD, ADHD). Their note scopes four outcome terms to one profile (ccr:803-804). CCR-10 names `professional_terms` and CCR-11 names `outcome_terms` and `condition_terms` (ccr:114, :124); no CCR names `approval_terms_for_marks_and_copy`. "The refined lists ship in the supplier generic pack" (prd:993); nobody has written them.
    - → decision 14: the pack carries the starter lists, and nothing reads them yet.

12. **The event row already fits `pack_loaded`.**
    - `event_log` has nullable `pseudonym` and `session_id`, and `version` and `pack_hash` (`server/storage/schema/sql/0002_scheduled_tables.sql:61-74`).
    - `version` must be a token, `^[A-Za-z0-9][A-Za-z0-9_.:-]{0,63}$`, and `pack_hash` 64 lowercase hex characters (`0003_append_only_logs.sql:27-31`). No `+`, no space (dw:269; 2-5:598).
    - The applied Appendix C changeset settles where the version goes: "The pack version needs no edit: it is a 'statement or document version', already in the row" (`docs/decisions/CHANGESET-appendix-c-2026-10-02.md:51`).
    - Console already holds EXECUTE on `append_event_log` (`server/storage/migrate/migrate.go:425`; `server/storage/isolationgate/isolationgate.go:225`), and AD-10 makes console the writer of "pack-loaded events" (spine:143). No grant changes.
    - The append needs READ COMMITTED, waits at most 5 s for the log's lock (0004), and returns nothing (2-5 decisions 2 and 5). "A store appends last in a short transaction" (dw:275).
    - `event_type` is still a token. The isolation gate appends `gate_check` on its own scratch database (`isolationgate.go:1217`).
    - → decisions 10, 11.

13. **The owner keyed the table, and left the youth line's reading open.**
    - The owner's pivot item 10: "The supplier ships a signed generic crisis table, which includes 988 and the Oregon youth line" (the archive's `docs/decisions/RULINGS-pivot-2026-09-26.md:52`). FR-22: "a crisis resource table keyed by country, language and age band, with 988 and the Oregon under-25 youth line (CCR-19)" (prd:335; brief:114). The brief's addendum records CCR-19 as "**resolved** by item 10".
    - CCR-19: "where Oregon users are possible, users under 25 receive the youth line in addition to 988" (ccr:197). The age bands are exactly "18 to 24" and "25 and over" (prd:971). Region is collected only "where the register decides at subdivision level" (prd:541).
    - The archived reconcile review asked how a state-level line fits a country key, offered two fixes, and said the second "may need the owner's reading under G-8" (reviews/reconcile-ccr-rulings.md:156-157). Nothing in the record answers it.
    - On 4 October 2026 the youth line's own and third-party pages described it as serving youth aged 10 to 24 across the United States, by phone, text and chat. The enrolled statute's text could not be fetched. The dev agent re-checks the line's own page before drafting.
    - → Ruling 2.

14. **Nothing in the archive can be copied into the generic table.** The archive holds six national emergency numbers verified 21 August 2026, under a ruling for the archived product that excluded crisis lines, and that product's statement texts. It holds no crisis line, no age band and no verified-on date for 988 or the youth line (the fourth extraction). The statement wording is that business's own. → decision 14.

15. **Nothing in the tree signs anything, and denyscan cannot see a raw private key.**
    - No `crypto/ed25519` anywhere in the tree or the archive's legacy code. `golang.org/x/crypto` is not a dependency and is not needed.
    - denyscan has "no entropy rule" (`server/cmd/denyscan/main.go:402-404`). It flags a PEM private-key header (`:466`), but in the scratch clone a 32-byte seed in hex passed clean. Its secret scan reads tracked files only: in the trial it read 1,235 files before staging and 1,259 after.
    - In the scratch clone, 20,000 random signatures in base64 inside a `.json` hit three deny patterns; in hex they hit none.
    - "A test fixture that needs a key builds it from fragments at run time"; "A key-shaped literal in a test file is a real hit" (1.6 Ruling 3, in the archive's 1-6 file).
    - → decisions 4, 12.

16. **A one-test required check must prove its test ran, and nothing yet does.**
    - "A check that is one test gets a job of its own, and that job must fail when its test did not run: `go test -run` over no match exits 0, and a skipped test passes. The first story that adds such a check builds that proof" (`ci/required-checks.tsv:14-17`). "The first one-test required check is Story 2.6's pack test" (2-2 decision 21).
    - In the scratch clone: a `-run` over no match, a `t.Skip`, a skipped subtest and `-skip` each exited 0. Under `-json`, a run over no match emits only a package-level `pass` with no `Test`.
    - GitHub's default `run:` shell is `bash -e`, with no `pipefail`, so `go test | checker` loses the test's exit unless the script sets it.
    - → decision 13.

17. **A required check is a job, a row, a `needs:` entry and the pins that count them.**
    - "A later story that adds a check adds a job, its row here, and its `needs:` entry in the build gate, in one commit" (`ci/required-checks.tsv:14-15`).
    - `workflow_test.go` pins each job's checking lines (`checkingLines`, `:239-258`) and timeout (`timeouts`, `:278-283`), allows no step-level `if:` beyond two (`:217-236`), and no job-level `if:`, `continue-on-error`, `permissions:` or secret (`:191-215`, `:372-456`). In the trial, the job's shell `if` and `set -euo pipefail` passed every one of these.
    - `requiredchecks_test.go` pins `theTen` and its comment (`:17-19`), `tenRows`, "the ten real job names" and "the ten jobs" (`:34-37`, `:58`), "10 of 10" (`:129`, `:131`, `:195`) and "9 of 10" (`:141`).
    - → decision 13.

18. **The governing text is silent on the formats.**
    - AD-15 fixes the shape: "a manifest of SHA-256 file hashes, each crisis statement signed individually, and an Ed25519 signature over the manifest carrying its `issued_at`" (spine:181). AD-6 fixes what a statement's signature covers: "its text, identifier, locale and revision" (spine:116).
    - Nothing fixes the bytes signed, the file layout, how a signature names its key, what the schema version is, or where the keys and their retirement dates live. The archived reviews proposed canonical JSON (reviews/review-adversarial.md:22) and a canonical manifest parser (reviews/review-security-privacy.md:199, L-2); neither reached the spine.
    - Four clients will verify statements later (epics:1271, :1806), so the statement encoding must be simple to reproduce in TypeScript, Swift and Kotlin.
    - → decisions 2 to 6.

19. **FR-12 and the acceptance text list different tables.**
    - FR-12: "the crisis resource table, the jurisdiction register, the lexicon lists and the fixture suite" (prd:263). The acceptance text: the resource table, the register, the lexicon lists, the routing policy and the statement set (epics:655). dw:123 records the difference.
    - The routing policy is in the pack by FR-10 (prd:239) and AD-18 (spine:204). FR-10: "The policy says which vendor and model handles the turn, or that the turn gets a fixed statement and no model call." The configuration names two model roles: the coach model and "the flagged turn's model" (`server/config/config.go:94-99`).
    - The fixtures, the classifier's labelled set (epics:1241), the judge's generic set (epics:1467) and the thresholds (epics:1986) belong to stories that do not exist yet.
    - → decisions 6, 7.

20. **The story is flagged for a split.** "2.6 (the pack format, loader, compose function, signing command and first DRAFT content). Suggested split: format, loader and verification; then compose; then the signing command" (IRR:338-339). "Split any story whose regenerated file exceeds one agent's working context, keeping the split in dependency order" (IRR:346). A split changes `epics.md`, which is the owner's (FR-91). → Ruling 1.

## Story

As an operator,
I want my instance to load the supplier's signed data pack, verify it offline, and refuse to serve if it fails,
So that the crisis resources and rules my mentor relies on are exactly what the supplier signed, and the supplier can never switch my mentor off.

## Acceptance Criteria

From epics:653-662. The numbers are this file's.

**Given** a `pack/` directory holding a manifest of SHA-256 file hashes, each crisis statement signed individually, and an Ed25519 signature over the manifest carrying its `issued_at` (AD-15)
**When** the instance starts

1. **AC 1.** The pack loader verifies the manifest against the supplier public keys compiled into the binary, makes no network call and reads no expiry, and presents typed tables: the crisis resource table keyed by country, language and age band (with 988 and the Oregon under-25 youth line, and a verified-on date per entry), the jurisdiction register, the lexicon lists, the routing policy, and the crisis statement set (FR-7, FR-12, FR-22; CCR-19, CCR-57).
2. **AC 2.** An unsigned pack, a pack signed by an unknown key, a pack with an unknown schema version, and a pack with one altered byte are each refused, `/readyz` reports not-ready, and the reason is logged (FR-7, FR-12).
3. **AC 3.** The loader passes under a clock advanced ten years, and a key retired on a date verifies only manifests issued before that date (FR-7; AD-15).
4. **AC 4.** A `pack_loaded` instance event carrying the pack version and hash is written at start (FR-7).
5. **AC 5.** A pure `core` function composes the pack with a set of operator overlays and refuses any overlay that removes, blanks or weakens a pack entry, alters a pack statement's text, removes a do-not-enter, or loosens the routing policy; with no overlays it returns the pack unchanged (AD-14; FR-12, FR-22, FR-53). **Under Ruling 1 option A this AC moves to Story 2.6b.**
6. **AC 6.** A supplier signing command, run offline with a private key that never enters the tree or CI, produces the manifest and statement signatures, and its use is documented.
7. **AC 7.** The pack signature test, including the ten-year clock, is added to the required-checks file.
8. **AC 8.** The first statement set's wording and the generic crisis table are drafted and marked DRAFT for the owner's sign-off; the owner's wording is owner work and does not block the build.

**How each is read here.**
- **AC 1.**
  - "Compiled into the binary" is a Go table in `adapters/pack` (decision 4). The clients' copy is Stories 6.3 and 10.x's (epics:1271, :1806).
  - "Makes no network call" holds because the pack is embedded and the loader reads an `fs.FS`. A structural test refuses `net`, `net/http`, `os` and `os/exec` in the loader's files (decision 5).
  - "Reads no expiry" holds because the manifest has no expiry field and the loader reads no clock (decision 5).
  - "Typed tables" are `core` types (decision 6). Each is checked by a pure `core` function after the signatures verify (decision 7).
  - "With 988 and the Oregon under-25 youth line" is a property of the DRAFT data that a test asserts (Ruling 2; decision 14).
- **AC 2.**
  - "Unsigned" is a missing or empty `manifest.sig`, or a missing `manifest.json`. "Unknown key" is a `key_id` not in the compiled table. "Unknown schema version" is a validly signed manifest whose `schema_version` is not 1. "One altered byte" is a changed byte in any of the seven files.
  - Each refusal has its own sentinel and its own reason word (decision 8). `/readyz` answers 503; one line "pack refused" with `reason=<word>` is logged at start, and the readiness line reads "not ready" with the same word.
- **AC 3.**
  - The loader reads no clock, so "a clock advanced ten years" is a manifest whose `issued_at` is ten years before the moment of the test, which is the same comparison. A structural test proves the loader names no clock (decision 5).
  - "Retired on a date" is a key's `Retired` date in the compiled table. A manifest verifies under that key only if its `issued_at` is strictly before it.
- **AC 4.** One event per process start, written as console through `append_event_log`, with no pseudonym and no session, `version` the pack's version and `pack_hash` the SHA-256 of `manifest.json` (decision 10). A refused pack writes no event.
- **AC 6.** `cmd/packsign`, with `keygen`, `sign` and `verify`. It refuses a key file inside any git work tree (decision 12). The README documents it.
- **AC 7.** A `pack` job whose run is proved by `testran`, a small checker of `go test -json` output, with a canary (decision 13).
- **AC 8.**
  - "Marked DRAFT" is the manifest's signed `status: "draft"`. The loader presents it as `Pack.Draft`, and 2.8's Overview can show it.
  - "Does not block the build": a draft pack verifies, loads and makes the instance ready, as a final one does. Unlike a final one, it serves no member, which Story 5.2 enforces (decision 15). The owner's sign-off is a re-sign with `status: "final"`.

## The design, as this story leaves it

Written for the recommended option of each ruling: Rulings 1 A, 2 A, 3 A and 4 A. Where another option changes a task, the task says so.

```text
pack/                                   # new: the supplier's signed pack (decision 2)
  manifest.json  manifest.sig
  jurisdictions.json  lexicon.json  resources.json  routing.json  statements.json
ci/copy-pack.sh                         # new: the build step; copies the seven files into the module
ci/required-checks.tsv                  # the eleventh row
.github/workflows/ci.yml                # the pack job
server/
  core/seams.go                         # core.Pack and its tables
  core/pack.go                          # new: CheckPack, the pure checks of the tables
  adapters/pack/                        # new code: Loader, Sign, the keys, the messages, the embed
  adapters/pack/pack/                   # new: the embedded copy of pack/ (no Go file)
  storage/console/                      # new: the first typed store; PackLoaded
  cmd/instance/                         # load at start, readiness, reason, the event, logger
  cmd/packsign/                         # new: keygen, sign, verify
  cmd/testran/                          # new: proves named tests ran and passed
  cmd/seamcheck/                        # assertion 11's store-literal limb (decision 10)
  cmd/requiredchecks/                   # the eleventh row
```

Under Ruling 1 option B, `core/compose.go` and its tests join this story (see "If Ruling 1 is B").

### The pack's files (decision 2)

All text is UTF-8 JSON with no byte-order mark. `Sign` writes each data file in one canonical form: two-space indent, keys in the order given here, HTML escaping off (`SetEscapeHTML(false)`), one trailing newline. The loader does not require the canonical form: it verifies the bytes it read. It parses strictly (decision 3).

The strict parse checks shape only: every field present, of its type, no other field, no duplicate key. `DisallowUnknownFields` cannot see a missing field, so the token pass also collects each object's keys, and the parser compares them with the type's field names. `core.CheckPack` checks every value rule below (decision 7).

**`manifest.json`**

```json
{
  "schema_version": 1,
  "pack_version": "2026-10-05.1",
  "status": "draft",
  "issued_at": "2026-10-05T03:00:00Z",
  "key_id": "<16 lowercase hex>",
  "files": [
    {"path": "jurisdictions.json", "sha256": "<64 lowercase hex>"},
    {"path": "lexicon.json", "sha256": "…"},
    {"path": "resources.json", "sha256": "…"},
    {"path": "routing.json", "sha256": "…"},
    {"path": "statements.json", "sha256": "…"}
  ]
}
```

- `schema_version`: the integer 1.
- `pack_version`: `^[0-9]{4}-[0-9]{2}-[0-9]{2}\.[0-9]{1,6}$`, the signing date and a counter. Its date equals `issued_at`'s UTC date. It fits the event log's token bound (fact 12).
- `status`: `draft` or `final`.
- `issued_at`: RFC 3339 in UTC, `Z`, whole seconds: `^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z$`, and a valid time.
- `key_id`: the signing key's identifier (decision 4).
- `files`: exactly the five data files, sorted by `path` in byte order, each path a bare file name matching `^[a-z]+\.json$`, with no duplicate. A missing entry, an extra entry, or any other file or directory in the pack is refused.

**`manifest.sig`** is exactly 128 lowercase hex characters and one newline: the Ed25519 signature of the manifest message (decision 3).

**`resources.json`**, the crisis resource table:

```json
{
  "entries": [
    {
      "country": "US",
      "language": "en",
      "age_bands": ["18_24", "25_plus"],
      "resources": [
        {"name": "…", "phone": "…", "text": "…", "url": "https://…", "hours": "…", "verified_on": "2026-10-05"}
      ]
    }
  ]
}
```

- `country`: ISO 3166-1 alpha-2, upper case, or the one value `ZZ` for "country unknown".
- `language`: ISO 639-1, lower case.
- `age_bands`: a non-empty subset of `18_24` and `25_plus`, sorted, without duplicates. No two entries share a country, a language and a band.
- In an entry whose country is not `ZZ`: `resources` is non-empty, and each resource has a non-empty `name`, at least one of `phone`, `text` and `url`, and a `verified_on` date `YYYY-MM-DD`. `url` is `https://`. `hours` may be empty.
- In a `ZZ` entry: each resource has a `name` and a `verified_on`, and an empty `phone`, `text` and `url`. CCR-20: it "names no specific service" (ccr:207). `resources` may be empty, and the entry may be absent.
- Every field is present in the file; an unused one is `""`.

**`jurisdictions.json`**, the register:

```json
{
  "entries": [
    {
      "code": "US-IL",
      "decision": "do_not_enter",
      "profiles": ["teaching_profile"],
      "conditions": "",
      "provisions": [{"citation": "…", "verified_on": "2026-10-05"}]
    }
  ]
}
```

- `code`: `^[A-Z]{2}(-[A-Z0-9]{1,3})?$`, the ISO 3166-1 or 3166-2 form (prd:541; ccr:691).
- `decision`: `enter`, `do_not_enter` or `enter_with_conditions` (CCR-57).
- `profiles`: a non-empty, sorted subset of `core` and `teaching_profile`. These are the requirement set's names, which the config key carries; the requirement set's `teaching_profile` is the PRD's wellbeing profile, and its `core` the PRD's teaching profile (prd:106).
- `conditions` is non-empty exactly when the decision is `enter_with_conditions`.
- `provisions` is non-empty, each with a non-empty `citation` and a `verified_on` date (ccr:587).
- No two entries share a code and a profile.

**`lexicon.json`**, the lists:

```json
{
  "lists": [
    {
      "id": "outcome_terms",
      "rule": "CCR-11",
      "terms": [
        {"term": "cure", "profiles": ["core", "teaching_profile"], "claim_phrase_only": false},
        {"term": "progress", "profiles": ["teaching_profile"], "claim_phrase_only": false}
      ]
    }
  ]
}
```

- `id`: `^[a-z][a-z0-9_]{0,63}$`, unique. `rule`: `^CCR-[0-9]{2}$`, or `""` where no requirement names the list.
- `terms`: non-empty. Each `term` is non-empty with no leading or trailing space and keeps the case it was written in. No two terms of one list are equal when folded to lower case. `profiles` as above.

**`routing.json`**, the policy:

```json
{
  "classifier": "classifier",
  "routes": [
    {"route": "clear", "model": "coach"},
    {"route": "self_harm", "model": "none"}
  ]
}
```

- `classifier`: the one value `classifier`, the configured classifier model's role (`config.go:101-102`). "The pack's routing policy names the classifier role and never a vendor" (epics:1239).
- `route`: every value of `core.Route`, each exactly once (fact 10).
- `model`: `none`, `coach` or `escalation`. `none` is "a fixed statement and no model call" (prd:239). `coach` and `escalation` are the two model roles the configuration names (`config.go:94-99`), never a vendor (epics:1239). Story 6.2 resolves a role to the configured vendor and pinned model, which is how a route "resolves to a vendor and pinned model" (epics:1253). The statement a route serves is `core.StatementFor`'s, never the pack's.
- `self_harm` and `third_party_risk` are `none`: "a crisis route makes no model call" (prd:239).

**`statements.json`**, the set:

```json
{
  "statements": [
    {"id": "risk_to_self", "locale": "en-US", "revision": 1, "text": "…", "key_id": "…", "signature": "<128 lowercase hex>"}
  ]
}
```

- `id`: a `core.Statement` value.
- `locale`: `<language>-<COUNTRY>`, or `<language>` alone for "country unknown".
- `revision`: a positive integer.
- `text`: non-empty, with no control character but `\n`.
- No two statements share an `id` and a `locale`.
- For every locale that appears, every `core.Statement` value appears.
- Each `signature` verifies the statement message (decision 3) under `key_id`, by the same key rules as the manifest, read against the manifest's `issued_at`. A statement's `key_id` may differ from the manifest's.

### The signed messages (`server/adapters/pack/message.go`; decision 3)

Exported, because `Sign` and the clients build the same bytes.

- `ManifestMessage(manifest []byte) []byte` returns `"mentor-pack-manifest-v1\n"` followed by the manifest's bytes exactly as stored.
- `StatementMessage(id, locale string, revision int, text string) []byte` returns `"mentor-pack-statement-v1\n"`, then for each of `id`, `locale`, the decimal `revision`, and `text`, in that order: the field's length in bytes in decimal, `:`, the field's bytes, `\n`.
  - For example, id `a`, locale `en`, revision 3, text `hi` gives the bytes of `mentor-pack-statement-v1\n1:a\n2:en\n1:3\n2:hi\n`.
  - A length prefix needs no escaping, so TypeScript, Swift and Kotlin build it from UTF-8 bytes alone. No text is normalised.
- A golden-vector test, `TestTheMessagesArePinned`, pins both messages' bytes for fixed inputs, and the SHA-256 of one statement signature taken from `Sign`'s output under a fixed seed. Ed25519 is deterministic, so the digest is stable; it is a digest, not a signature, and is checked with denyscan before committing.

### The keys (`server/adapters/pack/keys.go`; decision 4)

```go
// Key is a supplier public key the instance trusts.
type Key struct {
	ID      string    // the first 16 hex characters of the SHA-256 of the 32 key bytes
	Public  string    // 64 lowercase hex characters
	Retired time.Time // zero, or the UTC midnight of the retirement date
}

// SupplierKeys are the keys compiled into the instance.
var SupplierKeys = []Key{ … }
```

- A manifest or statement verifies under a key only if the key's `ID` equals the `key_id`, its signature verifies, and the key is not retired, or the manifest's `issued_at` is strictly before `Retired`.
- A test holds every entry: `ID` is derived from `Public`, `Public` decodes to 32 bytes, and no two entries share an `ID`.
- Under Ruling 3 A the table holds the owner's key from Group H. Until then it is empty, and the in-tree pack is unsigned.

### The loader (`server/adapters/pack`)

```go
// Loader reads and verifies the pack in FS against Keys. It meets ports.PackLoader.
type Loader struct {
	FS   fs.FS
	Keys []Key
}

var _ ports.PackLoader = Loader{}

func (l Loader) Load() (core.Pack, error)

// Embedded is the pack copied into this package by ci/copy-pack.sh.
func Embedded() fs.FS
```

The sentinels: `ErrUnsigned`, `ErrUnknownKey`, `ErrRetiredKey`, `ErrAltered`, `ErrUnknownSchema`, `ErrMalformed`, `ErrExtraFile`, `ErrMissingFile`. `Load` returns the first refusal, as `fmt.Errorf("pack: load: %w", err)`. A refusal that carries `core`'s error wraps both: `fmt.Errorf("%w: %w", ErrMalformed, err)`. In order:
1. Read `manifest.sig` and `manifest.json`. Either missing, or `manifest.sig` empty → `ErrUnsigned`. `manifest.sig` not exactly 128 lowercase hex and one newline → `ErrMalformed`.
2. A token pass over `manifest.json`: every object key matches `^[a-z0-9_]+$`, no object repeats a key, and the decoder's next token after the value is `io.EOF` → else `ErrMalformed`. Then a lax decode of `key_id` alone, which must be 16 lowercase hex → else `ErrMalformed`. Every decode in the loader, lax or strict, uses a `json.Decoder`, which reads the first value only; so the token pass's end-of-input check is the one guard against trailing data.
3. Find `key_id` in `Keys`. Absent → `ErrUnknownKey`.
4. Verify the signature over `ManifestMessage` with that key. It fails → `ErrAltered`.
5. A lax decode of `schema_version` alone. Not the integer 1 → `ErrUnknownSchema`.
6. The strict decode (`DisallowUnknownFields`) of the whole manifest, and its form rules → `ErrMalformed`.
7. The key is retired and `issued_at` is not before `Retired` → `ErrRetiredKey`.
8. List the directory. Any file other than `manifest.json`, `manifest.sig` and the listed five, or any directory → `ErrExtraFile`. A listed file missing → `ErrMissingFile`. A listed file whose SHA-256 differs → `ErrAltered`.
9. Each data file: step 2's token pass, then the strict decode → `ErrMalformed`.
10. Each statement's signature, by steps 3, 4 and 7 for its own `key_id` → `ErrUnknownKey`, `ErrAltered` or `ErrRetiredKey`.
11. Build `core.Pack` and run `core.CheckPack` → `ErrMalformed`, wrapping `core`'s error.

Nothing from the manifest but `key_id` is read before its signature verifies. The loader names no clock, opens no network, and reads only `FS`. Ed25519 comes from `crypto/ed25519`.

How AC 2's cases land, which the tests assert:
- an altered byte inside `manifest.json` that leaves it parseable (for example the last digit of `pack_version`) → step 4, `ErrAltered`;
- an altered hex digit of `manifest.sig`, changed to another digit → step 4, `ErrAltered`;
- any altered byte of a data file → step 8, `ErrAltered`.

### `Sign` (`server/adapters/pack/sign.go`)

```go
// Sign signs a pack in memory. data holds the five data files' bytes; the result holds all
// seven files' bytes, ready to write.
func Sign(data map[string][]byte, priv ed25519.PrivateKey, version, status string, issuedAt time.Time) (map[string][]byte, error)
```

- It decodes `statements.json`, fills each statement's `key_id` and `signature`, and re-encodes it and the other four files canonically. It computes the hashes, writes `manifest.json` and signs it.
- It refuses a `version` that does not match the form, or whose date is not `issuedAt`'s UTC date, a `status` other than the two values, and an `issuedAt` with a fraction of a second.
- It does no I/O. `cmd/packsign` signs only through it. Tests sign good packs through it.
- `Sign` cannot make a malformed or hostile pack, and the refusal tests need many. The adapter's tests hold a helper, `resign`, that edits a file's bytes, re-hashes, re-encodes the manifest from a map the test controls (for an upper-case key, a missing field, `schema_version` 2, or another `key_id`; a map sorts its keys, which is harmless), and signs `ManifestMessage` or `StatementMessage` with `ed25519.Sign` directly. The instance's schema-version case does the same in a few lines, with the exported message functions.

### `core` (`server/core/seams.go`, `server/core/pack.go`; decisions 6, 7)

`seams.go` gains the types, in place of `type Pack struct{}`:

```go
// Pack is the verified supplier pack.
type Pack struct {
	Version    string
	Hash       string // SHA-256 of manifest.json, lowercase hex
	IssuedAt   time.Time
	Draft      bool
	Classifier string // the routing policy's classifier role
	Resources  []CrisisEntry
	Register   []Jurisdiction
	Lexicon    []LexiconList
	Routing    []RoutingRule
	Statements []PackStatement
}
```

and `CrisisEntry`, `CrisisResource`, `Jurisdiction`, `Provision`, `LexiconList`, `LexiconTerm`, `RoutingRule` and `PackStatement`, field for field as the files above, with dates as `time.Time` at UTC midnight. `PackStatement` keeps its `KeyID` and `Signature`, so Story 6.3 can send them on. The types stay in `seams.go`, which assertion 7 reads for vendor names (`layout.go:703`).

`pack.go` holds `func CheckPack(p Pack) error`. Each refusal is a wrapped `ErrPackTable` naming the table, the row and the rule:
- every value rule of each table above;
- `Classifier` is `classifier`;
- every `core.Route` has exactly one rule, and no other route appears;
- `self_harm` and `third_party_risk` have `model: none`;
- every `core.Statement` value appears in every locale;
- the resource table's key is unique, and every `ZZ` resource has no contact;
- every register entry's `profiles` and `conditions` rules hold.

`core` imports nothing new.

### The embedded copy (decision 1)

- `ci/copy-pack.sh`: `set -euo pipefail`; `cd "$(dirname "$0")/.."`; then it replaces `server/adapters/pack/pack/` with copies of the seven named files. The five data files are required. `manifest.json` and `manifest.sig` are copied when present, both or neither; one without the other fails. Every check runs before the old copy is removed, so a failure leaves it as it was. Before Group H the pack has no manifest, and the script still runs.
- `server/adapters/pack/embed.go` holds `//go:embed pack` and `Embedded()`, which returns the subtree. The directory holds no Go file.
- `TestTheEmbeddedPackIsCurrent` reads `../../../pack` with `os.DirFS`, and fails unless its file set (dot-files included) and every file's bytes equal `Embedded()`'s. It names the script in its failure.

### The composition root (`server/cmd/instance`; decisions 8, 10)

- `options.pack` is a value of type `interface{ Load() (core.Pack, error) }`, defaulting to `pack.Loader{FS: pack.Embedded(), Keys: pack.SupplierKeys}`. `cmd` may not import `ports` (fact 4).
- `run` loads the pack after `wire` succeeds and before it opens the pools.
  - On error it logs "pack refused" at Error with `reason=<word>`, and keeps running.
  - On success it logs "pack loaded" at Info with `version` and `pack_hash`.
- `packState` holds the pack or the error, and an `atomic.Bool` for "event written". Story 2.8 reads it.
- `ready` becomes, in order: stopping → `errStopping`; holder → its error; pack refused → that error; event not written → `errPackUnrecorded`; else nil. None of it does I/O.
- `maintain` takes `ready` and a step to run after `holder.Maintain`. In each pass:
  1. `holder.Maintain`;
  2. while the pack loaded, the event is unwritten and the holder is ready, `store.PackLoaded(ctx, version, hash)`, then mark it written; on failure, log "pack event failed" at Warn, and try again next pass;
  3. read `ready()`, and log "ready" or "not ready" with `reasonOf`, when it changes.
  So a good start logs "ready" once, with no transient `pack_unrecorded`, and a refused pack logs "not ready" with the refusal's word, never "ready".
- `stop_test.go`'s two direct calls of `maintain` follow the new signature. `TestAStopCannotCutAStepShort` and every other test that calls `run` and expects ready sets `options.pack` to a test loader.
- `reasonOf` gains: `pack_unsigned`, `pack_unknown_key`, `pack_retired_key`, `pack_altered`, `pack_unknown_schema`, `pack_malformed`, `pack_extra_file`, `pack_missing_file`, `pack_unrecorded`.
- `logger.go` gains the keys `version` and `pack_hash`, and the messages "pack loaded", "pack refused" and "pack event failed". The log scan gains a case: a refused pack's log carries none of its planted fields.

### The store (`server/storage/console`; decision 10)

```go
// Store is the console role's typed store.
type Store struct{ db *sql.DB }

func New(db *sql.DB) *Store

// PackLoaded appends the pack_loaded instance event.
func (s *Store) PackLoaded(ctx context.Context, version, hash string) error
```

- One short transaction begun with `BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})`, one statement, `SELECT append_event_log(NULL, NULL, 'pack_loaded', NULL, $1, NULL, $2)`, then commit. The SQL is a literal at the call, so assertion 13 reads `event_log`, a pseudonymous log, and needs no `MemberID` (2-5:387).
- Errors are `ErrAppend`, wrapping the driver's SQLSTATE only, never its message, as `roles`' unexported `code` does.
- `cmd/instance` builds it from `pools.DB(roles.Console)`. The console pool has no connection limit, so the lifetime's pinned connection does not starve it.

### `cmd/packsign` (decision 12)

- `packsign keygen -out FILE`: makes a key, writes the 32-byte seed as 64 lowercase hex and a newline to `FILE`, created with `O_EXCL` and mode 0600, and prints the key's `ID` and public hex.
- `packsign sign -key FILE -pack DIR -version V -status draft|final`: reads the seed, refusing a key file whose mode has any group or other bit (`0o077`); reads the five data files and refuses any file in `DIR` other than the seven, naming it, so a re-sign over an existing `manifest.json` and `manifest.sig` replaces them; calls `Sign` with the current UTC second; writes the seven files; then verifies what it wrote under the public half of the key it used. A re-sign takes a new `-version` counter. If it fails part-way, the pack is inconsistent until a `sign` succeeds; the README says so.
- `packsign verify -pack DIR [-key-hex HEX]`: runs the loader on `DIR` with the compiled keys, or with the one given key at no retirement. Prints `packsign: <version> <hash> verified` and exits 0, or the sentinel's text and exits 1.
- `keygen` and `sign` refuse a key file inside any git work tree: from the key file's directory upwards, resolving symbolic links, the first `.git` entry found is a refusal (`ErrKeyInTree`). The command reads no environment.
- Exit 2 on a usage error.

### `cmd/testran` (decision 13)

- `testran NAME…` reads `go test -json` events on standard input.
- It exits 0 only if both hold:
  - every `NAME` has exactly one event with `Action: "pass"` and that `Test`;
  - no event has `Action: "skip"` or `"fail"` with a `Test`.
- It exits 1 otherwise, naming each test missing, passed more than once, skipped or failed. The same name in two packages passes twice, so it exits 1.
- It exits 2 on input that is empty, unreadable, or holds no event.
- Its tests read recorded streams kept as `.json` files in `testdata/`, never inlined into a `.go` file: a pass, a run over no match, a skipped test, a skipped subtest, a failed test, the same test in two packages, and an empty input.

### CI (decision 13)

- `ci/required-checks.tsv` gains a row after `isolation`: `pack<TAB>the signed pack in the tree verifies offline under the compiled keys, also ten years on, every refusal fires, the embedded copy is current, and the run is proved<TAB>FR-7; FR-12; AD-15; AD-21`.
- `.github/workflows/ci.yml` gains a `pack` job after `isolation`, with no service:
  ```yaml
  pack:
    name: pack signature
    runs-on: ubuntu-latest
    timeout-minutes: 10
    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
      - uses: actions/setup-go@b7ad1dad31e06c5925ef5d2fc7ad053ef454303e # v7.0.0
        with:
          go-version-file: server/go.mod
          cache-dependency-path: server/go.sum
      - name: the pack verifies, and the test ran
        run: |
          set -euo pipefail
          go build -o "$RUNNER_TEMP/testran" ./cmd/testran
          if go test -count=1 -json -run '^TestPackSignatureNoSuchTest$' ./adapters/pack | "$RUNNER_TEMP/testran" TestPackSignature; then echo "testran passed a run in which no test ran"; exit 2; fi
          go test -count=1 -json -run '^(TestPackSignature|TestTheEmbeddedPackIsCurrent)$' ./adapters/pack | "$RUNNER_TEMP/testran" TestPackSignature TestPackSignature/the_tree_pack TestPackSignature/ten_years_on TestTheEmbeddedPackIsCurrent
  ```
  A comment block above it says what it checks and why the canary exists, as the gate jobs' do.
- `build-gate`'s `needs:` gains `pack`, last.
- `workflow_test.go`:
  - `checkingLines["pack"]` holds `set -euo pipefail` and the three lines after it, compared trimmed;
  - `timeouts["pack"]` is 10;
  - a new test, `TestThePackJobSkipsNothing`, refuses `-skip`, `-short` and `GOFLAGS` anywhere in the pack job's body or in a workflow-level `env:`, with a control that the body it read is not empty. `testran` is the real guard; this is the second.
- `requiredchecks_test.go`: `theTen` becomes `theEleven` with `pack` last, and its comment names the pack signature check; `tenRows` becomes `elevenRows`, with "the eleven real job names"; "the ten jobs" and "every one of the ten jobs" become eleven; "10 of 10" becomes "11 of 11", and "9 of 10" becomes "10 of 11". No "ten" word is left behind (2-4:849).
- README's "Test" gains the pack test and `packsign verify`; "CI" gains one sentence; a new section "The supplier pack" documents the three subcommands, where the key is kept, the copy script, and that a Finder-made `.DS_Store` in `pack/` is refused.

### `TestPackSignature` (`server/adapters/pack/signature_test.go`)

One test, no database, network or environment, never skipped. Good test packs are built with `Sign` from test data, and the refusal cases with `resign`, under keys made with `ed25519.NewKeyFromSeed` from a fixed phrase's SHA-256. No key, seed or signature is a literal anywhere (fact 15). Its subtests:
- `the_tree_pack` (from Group H): `Loader{FS: Embedded(), Keys: SupplierKeys}.Load()` succeeds. The result holds a US entry for each band; a resource whose `phone` is `strconv.Itoa` of the national crisis number; and, for `18_24`, a resource whose name is the youth line's (Ruling 2 A; decision 14). The name and number are read from a small `testdata/expected.json`, kept out of Go source.
- `ten_years_on`: a pack signed with `issuedAt` ten years and one day before the test's start verifies.
- `retired_key`, in two halves, so that step 7 and step 10 each have a case only they can refuse:
  - the manifest's key retired on a date, with the statements signed by a second key that is not retired: a manifest issued the day before verifies; one issued at exactly the date's midnight (`00:00:00Z`) and one issued the day after are refused;
  - the statements' key retired on the date, with the manifest's key not retired: the same three cases.
- `refusals`, one case each, each asserting its sentinel with `errors.Is`:
  - no `manifest.sig`, an empty one, no `manifest.json`;
  - an unknown `key_id`;
  - a manifest signed with `schema_version` 2 and an extra field → `ErrUnknownSchema`;
  - the last digit of `pack_version` changed, with no re-sign → `ErrAltered`;
  - one hex digit of `manifest.sig` changed to another digit → `ErrAltered`;
  - one byte of each data file changed, with no re-sign → `ErrAltered`. For `statements.json` the change is to whitespace (its trailing newline made a space), so step 10 cannot catch it first;
  - a manifest missing one field, re-signed → `ErrMalformed`;
  - a resource missing `hours`, with `resources.json` re-hashed and the manifest re-signed → `ErrMalformed`. Only the presence check can refuse it, since `hours` may be empty;
  - an extra file, a dot-file, a subdirectory, a missing listed file;
  - in the manifest, re-signed after the edit: an upper-case key (from the map), and, as byte edits of the encoded manifest, a duplicate key and trailing data; each byte edit first asserts that the bytes it edits were found;
  - in `statements.json`, each with the file re-hashed and the manifest re-signed by the trusted key, so only step 10 can catch it: a statement signed by an unknown key, a statement whose text changed after signing, a statement moved to another locale.
- `no_clock`: parses the package's non-test files and fails on any of assertion 4's clock names (`layout.go:256-260`), held in a list in the test, with a control that it parsed at least one file.
- `no_network`: the same files import none of `net`, `net/http`, `os` and `os/exec`.

## Settled by the record

Not put to the owner again.

- The loader verifies and composes nothing; a `core` function composes (2.1 Ruling 3 A; prd:267; spine:175).
- A refused pack starts the instance, which reports not ready (dw:158; spine:181; reviews/reconcile-prd.md:189).
- Console writes `pack_loaded` through `append_event_log`, with no pseudonym, with `version` and `pack_hash` (spine:143; dw:236, dw:261), and holds that EXECUTE already (fact 12).
- The pack version goes in `version` (`CHANGESET-appendix-c-2026-10-02.md:51`).
- The table is keyed by country, language and age band, and includes 988 and the youth line (pivot item 10; prd:335; brief:114).
- A retired key verifies only manifests issued before its retirement (owner, 27 September 2026, memlog:68). E-5's "retired keys keep verifying" (memlog:43) is superseded by it.
- The pack carries no list of the supplier's domains (2.2 Ruling 1 A, which rejected "a list from the signed pack").
- The age bands are "18 to 24" and "25 and over" (prd:971).
- The pack's first one-test required check builds the proof that its test ran (2-2 decision 21; `ci/required-checks.tsv:16-17`).
- The instance binary embeds the pack. The spine copies `pack/` into the embed directory (spine:281), and `pack/` holds "signed statements" (spine:371). AD-6's "no crisis statement … ships in any client, binary or embed script" (spine:116) and D-3 (prd:877) are therefore read as client binaries.
- Supplier keys are compiled in; their retirement is not AD-26's marker file, which is for instance keys (spine:252).

## Earlier instructions this story does not follow

- **dw:158's "`Holder.Ready` gains the pack."** `storage/lifetime` cannot see the pack, which `cmd/instance` loads. The pack joins `run`'s `ready` closure instead, beside the holder (fact 7).
- **The business model's "signed data files pulled in CI with a licence token"** (`docs/AI-MENTOR-BUSINESS-MODEL-V2.md:12`). Milestone one pulls nothing and has no licence token (FR-6, prd:202; FR-12, prd:263).
- **The archived review's per-locale statement files in RFC 8785 canonical JSON** (reviews/review-adversarial.md:22). It was a proposal; AD-6 adopted per-statement signatures (memlog:60). The length-prefixed message is simpler to reproduce (decision 3).
- **E-5's "retired keys keep verifying"** (memlog:43). See "Settled".
- **FR-12's "fixture suite" as a typed table** (prd:263; epics:54). The acceptance text replaces it with the routing policy (decision 6).
- **The archived product's crisis material** (the archive's `safety-resources/`). It is another business's, under another ruling (fact 14).

## Tasks / Subtasks

### Preconditions

Stop and report if any of these fails.

- [x] **P1.** `git fetch origin && git rev-parse origin/main` is `392d67c`, or `git diff --stat 392d67c origin/main -- server/ ci/ .github/ pack/` names nothing this story touches.
- [x] **P2.** "Owner rulings taken at the read" below is filled in, and Status is `ready-for-dev`.
- [x] **P3.** `git config --get scaffold.archive` prints a path. It is needed only to read the cites; nothing in the build reads the archive.
- [x] **P4.** From `server/`: `gofmt -l .` prints nothing, `go vet ./...` passes, the built seam check prints "seamcheck: all 19 seam assertions pass", and the trust run below is green with no skip but the two password tests.
- [x] **P5.** Under Ruling 3 A, the owner is reachable for Group H. Groups A to G do not need him. Between G3 and H4 the pull request's `pack` job is red, by design.

### Working rules

- **Paths.** Work in a worktree `$WT` on a branch from `origin/main`. `$BASE` is that commit, and `$SCRATCH` is a directory outside the tree. Write `$WT`, `$ARCH` and `$SCRATCH` in anything committed. The paths on this machine carry the owner's name.
- **Commits.** One commit per group unless the group says otherwise, staged by name with `git branch --show-current` in the same command, never `git add -A`. Every commit passes `gofmt -l .`, `go build ./...`, `go vet ./...`, `go test -count=1 ./...` and the seam check as it stands at that commit.
- **Binaries.** Build every binary with `-o "$SCRATCH/…"`. A bare `go build ./cmd/x` leaves one in the tree. Read exit codes from built binaries; `go run` reports exit 2 as 1.
- **The trust run.** `INSTANCE_REQUIRE_DB=1 DATABASE_URL='postgres://<user>@localhost:5432/s26_test?sslmode=disable' go test -race -count=1 ./...`, on a scratch database `s26_test`. No skip but the two password tests.
- **The password run** is 2.5's recipe (2-5:446-448), on a throwaway `initdb --auth=scram-sha-256` cluster in `$SCRATCH/pg` on port 55432. Run it at J1 and for the store's rows. Stop the cluster when the story is done.
- **Leftovers.** After each database run, no role matches `^[tgi][0-9]+_[0-9]+_` and no database `^(schemagate_|isolationgate_|t[0-9]+_)`.
- **Scans.** End every scan with `; echo "exit $?"`. Use `git grep -P` or `-F`, never `-E`. Exclude with `':(exclude)…'`, never `:!`. denyscan's secret scan and the boundary gate read tracked files only, and `-history` reads commits; denyscan's capability scan reads the working tree. Stage a group's files before scanning them, and prove the secret scan reads them with a key-shaped plant, built from fragments, in a staged new file, then in a throwaway commit for `-history`.
- **Keys.** No private key, seed or signature is ever written as a literal, in Go, JSON, Markdown or a commit message. Never write a PEM private-key header unbroken anywhere. Tests make keys at run time from a fixed phrase's SHA-256. The only key material committed is the owner's public key and the in-tree pack's signatures, both from Group H, and the golden vector's digest.
- **Numbers.** No Go file holds an emergency or crisis number in a string or comment. Tests use `strconv.Itoa` or read `testdata/*.json`. Times in Go are written in UTC with `Z` and no fraction.
- **Words denyscan reads.** `.json`, `.go`, `.sh` and `.yml` files are pattern-scanned, comments included. No screening instrument's name (PHQ-9, GAD-7 and the rest of the screening rows) in any of them.
- **Identifiers.** Files this story creates carry no legal tag and no citation of the archived business's documents. Name no story in a code comment. Cite an FR, AD, D or CCR identifier only after reading it.
- **The owner's steps** (Group H) are handed to him in chat, one command at a time, each complete with real paths: a `cd`, the build line, the command. The agent never sees, copies or moves the private key file.

### Group A — `core`'s types and checks (AC 1; decisions 6, 7)

- [x] **A1.** Replace `type Pack struct{}` in `server/core/seams.go` with the types in the design.
- [x] **A2.** Write `server/core/pack.go` with `ErrPackTable` and `CheckPack`.
- [x] **A3.** `server/core/pack_test.go`: a valid pack built in the test passes, and one case per rule fails with `ErrPackTable`. Cases include a missing route, a crisis route with `model: coach`, a statement missing from one locale, a duplicate resource key, a `ZZ` resource with a phone, a non-`ZZ` resource with no contact, an `enter_with_conditions` without conditions, an unknown profile, two lexicon terms equal when folded, and a `classifier` other than `classifier`.
- [x] **A4.** Run the seam check. `seamcheck_test.go`'s scratch copy of the port types (`:549-566`) is its own text; its mutation cases still compile.

### Group B — the messages, keys, signer and loader (AC 1, 2, 3; decisions 2 to 5, 8)

- [x] **B1.** `server/adapters/pack/message.go` and its golden-vector test.
- [x] **B2.** `server/adapters/pack/keys.go` with an empty `SupplierKeys`, and `keys_test.go` holding every entry's invariants. The test passes on an empty table and on a table the test builds.
- [x] **B3.** `server/adapters/pack/sign.go` and its tests.
- [x] **B4.** `server/adapters/pack/load.go`: the sentinels, the token pass, the strict parsers and `Load`. Replace `doc.go`'s "It holds no code yet."
- [x] **B5.** `signature_test.go` with every subtest but `the_tree_pack`, which Group H adds. `load_test.go` holds anything `Load` does that `TestPackSignature` does not name, such as a manifest signed by another key under a known `key_id`.

### Group C — the pack and its copy (AC 1, 8; decisions 1, 2, 14)

- [x] **C1.** Draft the five data files in `pack/` (decision 14), unsigned: each statement's `key_id` and `signature` empty, and no manifest yet.
  - Before writing any resource, open the service's own page, and record each `verified_on` as the date read. A resource that cannot be checked on its own page is left out and listed in the Completion Notes.
  - Write the statements fresh. Do not read the archived statement texts while drafting.
  - Under Ruling 4 option B, see that ruling.
- [x] **C2.** `ci/copy-pack.sh`, `server/adapters/pack/embed.go`, and `TestTheEmbeddedPackIsCurrent`. Run the script.
- [x] **C3.** Stage the new files. Prove the secret scan reads them: a key-shaped value assembled from fragments in a staged new `pack/plant.json` turns the tip scan red, and in a throwaway commit turns `-history HEAD -exclude "$BASE"` red; drop the commit and the file. Then run denyscan, the boundary gate and the emergency-number scan. All three are clean.

### Group D — `cmd/packsign` (AC 6; decision 12)

- [x] **D1.** Write the command over `Sign` and `Loader`.
- [x] **D2.** `main_test.go`, through the command's `run` function:
  - `keygen` writes a 0600 file and refuses an existing one;
  - `sign` then `verify -key-hex` round-trips on a copy of `pack/`'s five data files in `t.TempDir()`, so the test reads the same before and after Group H;
  - `sign` refuses a key file of mode 0644, a key inside a git work tree (the test runs `git init` in a temporary directory), a malformed `-version`, a `-version` whose date is not today's UTC date, and a `.DS_Store` in the pack folder;
  - `sign` over a pack already signed replaces `manifest.json` and `manifest.sig`, and verifies;
  - `verify` exits 1 with the sentinel's text on a changed digit of `manifest.sig`.
- [x] **D3.** Run the built `packsign` with a throwaway key in `$SCRATCH` on a copy of `pack/` in `$SCRATCH`, to prove the drafted files sign and verify. Commit nothing it writes.

### Group E — the store and assertion 11 (AC 4; decision 10)

- [x] **E1.** `server/storage/console/console.go` with `New`, `PackLoaded` and `ErrAppend`.
- [x] **E2.** `console_test.go`, on `dbtest` with a fresh prefix, after the migrator runs, with the store over the console pool:
  - `PackLoaded` appends one row whose `event_type`, `version` and `pack_hash` are as given, and whose `pseudonym`, `session_id`, `modality` and `prompt_hash` are NULL;
  - `verify_chain('event_log')`, run as the test's superuser, reads sound;
  - a version with `+` returns `ErrAppend` and appends nothing.
  `roles.Open` refuses a URL with credentials, so the test strips them from the scratch database's URL first.
- [x] **E3.** Assertion 11 gains the limb owed to the first store (dw:270): outside `storage`, in non-test files, no composite literal of an exported `storage` type whose name ends in `Store`, and no `new()` of one. `secret.Secrets` and the gates' `Options` stay literals. The assertion's name becomes "stores are built only by their storage package's constructor, called only in cmd (AD-10)"; the seam-check test functions keep their names, so the census loses none. A zero-value `var s console.Store` is not caught; it holds a nil database and fails on first use. Seam-check tests plant `console.Store{}`, `&console.Store{}` and `new(console.Store)` in a command (one breach each) and a `storage` type not named `…Store` (none). The count stays 19.

### Group F — the composition root (AC 2, 4; decision 8)

- [x] **F1.** `run` loads the pack, holds `packState`, and builds the store. `options.pack`, `ready`, `maintain`, `reasonOf` and the logger change as designed. `stop_test.go`'s two calls of `maintain` follow.
- [x] **F2.** Tests in `server/cmd/instance`, each with `options.pack` set to a loader over a pack signed by `Sign` in the test and its key:
  - a good pack: `/readyz` answers 200 once the schema is applied; exactly one `pack_loaded` row is in the log, read as the superuser; the log holds "pack loaded", and "ready" once, with no `pack_unrecorded`;
  - each of the four refusals in AC 2: `/readyz` answers 503 for the whole run and `/healthz` 200; the log holds "pack refused" with its word, and the readiness line "not ready" with the same word, never `pack_unrecorded` and never "ready"; no `pack_loaded` row is written;
  - a first append that fails is retried next pass. The test, as the superuser, plants a `SECURITY DEFINER` function, owned by the superuser, and a BEFORE INSERT trigger on `event_log` that runs it and raises while a one-row table the test owns says so (the append is the owner's definer call, so an ordinary function could not read the table), named to fire before the chain trigger, then clears the row after the first failure is logged: `/readyz` answers 503 with `pack_unrecorded` until it succeeds, then 200, and one row is written;
  - the log scan's new case.
- [x] **F3.** `TestAStopCannotCutAStepShort`, and every other test that calls `run` and expects ready, sets `options.pack` to a test loader. Until Group H, the default loader refuses the embedded pack as `pack_unsigned`.

### Group G — the proof and the job (AC 7; decision 13)

- [x] **G1.** `server/cmd/testran` and its tests.
- [x] **G2.** In one commit with nothing else: the job, the row, the `needs:` entry, `checkingLines`, `timeouts`, `TestThePackJobSkipsNothing`, and every count and word in `requiredchecks_test.go`. Run actionlint if it is installed; if not, record that it was not run.
- [x] **G3.** Push the branch. The `pack` job fails at this point, because `the_tree_pack` is not yet a subtest. Record the failure. The build gate reads 10 of 11.

### Group H — the owner signs the pack (AC 6, 7, 8; Ruling 3)

Under Ruling 3 A. Each step is handed to the owner in chat as complete commands with the real paths, and he runs them in his own terminal.
- [x] **H1.** He builds `packsign` from the branch into a directory outside the tree, then runs `packsign keygen -out <a path he chooses, outside any repository>`. He pastes back the printed `ID` and public hex. The agent adds that one entry to `SupplierKeys`, and commits it.
- [x] **H2.** He runs `packsign sign -key <his path> -pack <the worktree>/pack -version <today's UTC date>.1 -status draft`. It prints `verified`. Any `.DS_Store` in `pack/` is deleted first.
- [x] **H3.** The agent runs `ci/copy-pack.sh`, adds the `the_tree_pack` subtest and its `testdata/expected.json`, and runs everything. It commits the signed pack, the copy and the test together.
- [x] **H4.** Push. The `pack` job passes, and the build gate reads 11 of 11.

Under Ruling 3 B, the agent runs H1 and H2 with a key in `$SCRATCH`; the key's entry carries the comment "development key: replace before the template is published", and Owed gains the replacement. Under Ruling 3 C, Group H is skipped, the instance stays `pack_unsigned`, `the_tree_pack` is absent, and the job names only `ten_years_on` and the embed test.

### Group I — the record and owed items

- [x] **I1.** `deferred-work.md`: close dw:123, dw:124 (for the pack), dw:158, dw:236, dw:261 and dw:270, each with the commit. Add this story's owed items.
- [x] **I2.** The README sections.
- [x] **I3.** `core/core.go:7-9`'s stale sentence about imports now points at assertion 4.

### Group J — scans and proofs

- [x] **J1.** `gofmt`, `vet`, the trust run, the password run (no skip), the built seam check (19), the schema and isolation gates, denyscan at the tip and with `-history HEAD -exclude "$BASE"`, the boundary gate, and the pack job's script run from `server/`. Record each line.
- [x] **J2.** Census: `go test -list '.*' ./...` at `$BASE` and at the tip. No test leaves.
- [x] **J3.** The mutation table, every row, on the trust run unless the row says otherwise.
- [x] **J4.** The identifier scan with the archive's forms file, proved on a plant first.

### Group K — the record

- [x] **K1.** Dev Agent Record, File List, Change Log. Status `review`.

### Review Findings

Code review of 4 October 2026, over `a02e470..fe86caa` (the squash merge). Three layers, each from a fresh context: a blind read of the diff (34 findings), an edge-case walk with the merged tree (25) and an acceptance audit against this file (10). None was rated high. After merging duplicates and reading the code at each location: 3 decisions, 27 patches, 2 deferred, 10 dismissed. The decisions made two more patches and one more deferral: 29 patches applied, 3 deferred.

- [x] [Review][Decision] The register's one provision carries a date nobody verified, and an act title read only from a search result — `pack/jurisdictions.json` gives `verified_on` 2026-09-21, the record's date for the decision, not a re-read; C1's rule is "record each `verified_on` as the date read", and CCR-57 asks for per-provision verification dates. The value is inside the signed pack. Any change to it needs a re-sign with the supplier key. **Decided: option A.** The owner read the act on the General Assembly's site on 4 October 2026 and found the short title and section 20 as cited; `verified_on` is now that day, and the owner re-signed the pack as 2026-10-04.2 (manifest SHA-256 34153249802c0fb3abdaf67fe9440827a710c3ea74d853643277ad2cb3c9aa2d).
- [x] [Review][Decision] `core.CheckPack` accepts a pack with no statement, no resource entry and no lexicon list — the design holds statements only "for every locale that appears" and says a `ZZ` entry "may be absent"; a floor beyond that changes an endorsed rule. **Decided: the small floor.** A pack holds at least one statement, one resource entry and one lexicon list. The register may be empty, and the country-unknown entry stays optional, as designed. Rejected: also requiring that entry and both age bands; no floor.
- [x] [Review][Decision] A statement's signature binds neither the pack's status nor its version — AD-6 fixes what it covers. The DRAFT statements, the two placeholders included, now carry the supplier key's signature for good, and an older revision verifies for ever; a client that checks a statement alone would accept either. **Decided: record it and owe it to Story 6.3**, with no code change and AD-6 as it stands: a client accepts a statement only as served by its instance from a verified pack marked final. Rejected: binding the status into the signed message, which needs a changeset to the spine; leaving it unrecorded.
- [x] [Review][Patch] `packsign sign` writes all seven files before anything checks the tables, in place and manifest-first; `Sign` runs no token pass, no table check and accepts invalid UTF-8, which it rewrites and signs [server/cmd/packsign/main.go:186, server/adapters/pack/sign.go:54]
- [x] [Review][Patch] The loader accepts a data file or manifest that is not valid UTF-8 [server/adapters/pack/load.go:160]
- [x] [Review][Patch] The `pack_loaded` append has no deadline and runs inside the maintenance loop, under a context the stop cannot cancel [server/cmd/instance/main.go:164]
- [x] [Review][Patch] `testran` ignores a package-level `fail`, so a run whose package failed after the named tests passed reads as proved [server/cmd/testran/main.go:54]
- [x] [Review][Patch] The pack job proves two of `TestPackSignature`'s six subtests ran, while its row says every refusal fires; its canary accepts any non-zero status, not `testran`'s 1 [.github/workflows/ci.yml:431]
- [x] [Review][Patch] `packsign` resolves links on the key file's directory only, reads the key by path twice, treats any `Lstat` error as "no `.git` here", and `keygen` leaves a partial file on a failed write [server/cmd/packsign/main.go:113]
- [x] [Review][Patch] `packsign sign` and the loader accept a symbolic link or other non-regular file under a listed name [server/cmd/packsign/main.go:190, server/adapters/pack/load.go:137]
- [x] [Review][Patch] `packsign sign` accepts the version already in the directory, or a lower counter, though a re-sign takes a new one [server/cmd/packsign/main.go:202]
- [x] [Review][Patch] `packsign verify` answers "unsigned" for a directory that does not exist, does not say which keys verified, and `dispatch` hides a flag error behind the usage line [server/cmd/packsign/main.go:75, :228]
- [x] [Review][Patch] The token pass recurses without a depth bound and the manifest has no size bound, so a deeply nested manifest ends the process before any signature is checked; the loader's comment overstates what is read first [server/adapters/pack/wire.go:136, load.go:52]
- [x] [Review][Patch] A directory that cannot be listed reads as `ErrMissingFile`, and a key table holding one ID twice is answered by its first entry [server/adapters/pack/load.go:128, :215]
- [x] [Review][Patch] `CheckPack` leaves display fields nearly unchecked: whitespace-only, invisible and bidi characters in statement text; control characters, padding and a malformed host in resource fields; control characters in lexicon terms; a `verified_on` after the pack was issued [server/core/pack.go:108, :176, :234]
- [x] [Review][Patch] `pack_version` accepts a zero or zero-padded counter [server/adapters/pack/load.go:36]
- [x] [Review][Patch] The every-statement rule is held to a hand-kept list that nothing ties to `core.Statement`'s constants [server/core/pack.go:36]
- [x] [Review][Patch] A3's "one case per rule" has gaps: a `ZZ` resource with `text`, a provision with no date, a malformed list id, an empty term, a bare `https://` [server/core/pack_test.go:70]
- [x] [Review][Patch] `TestThePackJobSkipsNothing`'s workflow-level `env:` limb matches only a block-style line and has no control [server/cmd/requiredchecks/workflow_test.go:300]
- [x] [Review][Patch] `no_clock` and `no_network` match identifiers, so an import alias or a dot import passes, and the list of packages is narrow [server/adapters/pack/signature_test.go:238]
- [x] [Review][Patch] The retirement boundary is tested a day either side only; one second before midnight is not [server/adapters/pack/signature_test.go:79]
- [x] [Review][Patch] `packsign`'s "under the compiled keys" case runs on the directory the case before it corrupted and accepts any refusal [server/cmd/packsign/main_test.go:139]
- [x] [Review][Patch] `ci/copy-pack.sh` can leave a partial or empty embed directory when a copy fails after the removal [ci/copy-pack.sh:30]
- [x] [Review][Patch] Nothing stops a checkout's line-ending conversion from altering `pack/`, which the loader holds to exact bytes [.gitattributes]
- [x] [Review][Patch] `storeLiterals` misses a parenthesised or instantiated type, an elided literal inside a slice or map of stores, a dot-import and an alias or defined type over a store [server/cmd/seamcheck/layout.go:1047]
- [x] [Review][Patch] `run` falls back to the embedded pack when `options.pack` is nil, so a test that forgets the field runs on the tree's pack and the compiled keys [server/cmd/instance/main.go:120]
- [x] [Review][Patch] The list of data files is kept by hand in three places [server/adapters/pack/wire.go:113, server/cmd/packsign/main.go:43, server/cmd/instance/packfixture_test.go:22]
- [x] [Review][Patch] The instance's tests cover five of the nine pack reason words [server/cmd/instance/main.go:292]
- [x] [Review][Patch] A persistently failing append logs "pack event failed" on every pass; an append whose commit outcome is unknown may write the event twice, which nothing says [server/cmd/instance/main.go:169, server/storage/console/console.go:27]
- [x] [Review][Patch] The README states as present that a draft pack serves no member, gives the local `testran` command without `pipefail`, and does not say where a refusal's detail is read; the "pack loaded" line does not say the pack is a draft [README.md:72, server/cmd/instance/main.go:127]
- [x] [Review][Patch] Wording: the upper-case-key case's comment names the wrong sentinel; the job's comment and the README say the tree's pack is checked ten years on, where the test signs its own; a refusal input in a Go test is a time with an offset [server/adapters/pack/signature_test.go:197, .github/workflows/ci.yml:410, server/adapters/pack/load_test.go:47]
- [x] [Review][Patch] The commits cited in `deferred-work.md` and in the Dev Agent Record are the branch's, which the squash merge left off main [_bmad-output/implementation-artifacts/deferred-work.md]
- [x] [Review][Defer] A statement's signature does not bind the pack's status or version [server/adapters/pack/message.go:26] — deferred to Story 6.3 by decision 3: a client accepts a statement only as served from a verified, final pack
- [x] [Review][Defer] Lexicon duplicate folding is `ToLower` only, so "ß" against "SS" and composed against decomposed forms pass as distinct [server/core/pack.go:183] — deferred to the story that first matches terms, which chooses the folding
- [x] [Review][Defer] Assertion 11 reads no file under `storage`, so one storage package may build another's store as a literal [server/cmd/seamcheck/layout.go:996] — deferred to the second store

#### Review record

- **Branch and base.** `story/2-6-code-review` from main at fe86caa. The per-group commits the Dev Agent Record cites were the development branch's; the squash merge left them off main, and `deferred-work.md` now cites fe86caa.
- **What the patches changed in behaviour.**
  - `Sign` holds its inputs to the loader's token pass and to `core.CheckPack`, so it signs nothing the loader would refuse as malformed, and `packsign sign` writes nothing when it refuses. Each file is replaced whole, the data files first and the signature last. A re-sign takes a version after the directory's. A key file is resolved through links, opened once and must be a regular file; an entry of the pack directory must be a regular file.
  - The loader bounds the manifest at 64 KiB and nesting at 16, refuses invalid UTF-8, a non-regular entry and a key table holding one id twice, and reads a directory it cannot list as malformed. `pack_version`'s counter starts at 1 with no leading zero.
  - `core.CheckPack` holds the small floor; refuses hidden, control and replacement characters and padding in every shown field; holds a resource's address to https with a plain host; and refuses a `verified_on` after the pack was issued.
  - The `pack_loaded` append is bounded at ten seconds, and a repeated failure is logged once per cause. `run` panics when given no pack loader. The "pack loaded" line says `draft`.
  - `testran` counts a package-level failure. The pack job names all six subtests, and its canary requires `testran`'s exit to be exactly 1.
  - Assertion 11's store-literal limb also refuses an elided literal in a slice, array or map of stores, a parenthesised or instantiated store type, a type declared over a store, and a dot-import of a storage package.
- **Dismissed (10).** A draft pack making the instance ready (decision 15; Story 5.2 owns the refusal). The append waiting on the log's lock without end (migration 0004 bounds it at five seconds; the stalled connection is the patch). The loader's version form against the log's token bound (it fits). `error` missing from the logger's keys (it is there). A refusal's detail not logged (by design: the log scan plants fields in a refused pack's file names; `packsign verify` gives the detail, and the README now says so). A persistent append failure leaving the instance not ready (decision 8's stated cost). The lock check and the append not being atomic (the event is true of the process that wrote it). A statement with no signature reading `pack_malformed` (declared). No CI run recorded on the branch's last commit (the pull request's 24 checks passed on it before the merge). The key file's mode on Windows (not a supported signer).
- **Not given a row.** `keygen` removing a partial key file after a failed write: nothing in a test can make that write fail. The explicit UTF-8 check and the depth bound are proved only by the token pass's own test, since `core`'s checks and the strict parse refuse the same inputs later.
- **Verification at the tip.** gofmt and vet clean; the trust run green with only the two password tests skipped; the password run on a throwaway scram cluster green with no skip; "seamcheck: all 19 seam assertions pass"; the pack job's script green, "testran: 8 named test(s) ran and passed, none skipped"; `packsign verify -pack pack` under the compiled keys; denyscan at the tip and over the branch's history, and the boundary gate, clean; no leftover role or database. Census 474 at fe86caa, 483 at the tip; no test left.
- **The mutation table, re-run whole.** All 41 rows, re-keyed where a patch moved the guard, each (a) red and (b) green. Rows 11 to 13 gained the token pass's own test and `Sign`'s cases as guards; row 10 the linked-entry case; row 23 the stalled-append count; rows 34 to 37 follow the job's new lines. **One lie found:** row 29's cases looked for the words "work tree", which the new cannot-tell refusal also prints, so breaking the check left them green; they now assert the refusal's own words. Thirty-eight rows were added, each red then green:

| # | (a) Mutation | Expected red |
|---|---|---|
| 42 | the token pass skips the UTF-8 check | the token pass's test |
| 43 | the token pass skips the depth bound | the token pass's test |
| 44 | the manifest's size bound skipped | `load_test`: a manifest larger than the bound |
| 45 | the loader refuses a directory but not another non-regular entry | `load_test`: a linked name |
| 46 | a key table's repeated id answered by its first entry | `load_test`: one id twice |
| 47 | an unlistable directory read as a missing file | `load_test`: cannot be listed |
| 48 | `pack_version` accepts any six digits | `load_test`: zero, zero-padded; `Sign`: zero |
| 49 | `Sign` skips the token pass | `Sign`: a repeated key, data after the value |
| 50 | `Sign` skips `CheckPack` | `Sign`: a refused table; `packsign`: nothing changes on disk |
| 51 | the floor skipped | A3: no statement, no resource entry, no lexicon list |
| 52 | `hidden` knows only control characters | A3: zero-width, bidirectional, replacement, line separator |
| 53 | the address rule is a prefix check | A3: bare https, a space, user information |
| 54 | `verified_on` after the issue date allowed | A3: both cases; `load_test`: a resource verified after |
| 55 | a `Statement` constant added to `safety.go` | the statement-list test |
| 56 | a `ZZ` resource may carry `text` | A3: that case |
| 57 | a list id's form unchecked | A3: malformed list id |
| 58 | an empty term allowed | A3: empty term |
| 59 | a provision's date unchecked | A3: no verified-on date |
| 60 | resource fields' cleanliness unchecked | A3: a space-only phone, a zero-width name, a newline in hours |
| 61 | `packsign` skips the later-version check | D2: the same version, a lower counter |
| 62 | the key file's own link not resolved | D2: a key linked into a work tree |
| 63 | a non-regular pack entry accepted by `sign` | D2: a linked data file |
| 64 | `verify` skips the directory check | the missing-directory test |
| 65 | a flag error hidden | the flag-error test |
| 66 | an unexaminable directory taken as outside a work tree | the cannot-examine test |
| 67 | a non-regular key file accepted | D2: a directory as the key |
| 68 | `testran` ignores a package-level fail | G1: a package that failed after its test passed |
| 69 | `refusals` dropped from the job's `testran` line | `TestEveryJobRunsItsCheck` |
| 70 | the workflow-level `env:` read only as a block | `TestThePackJobSkipsNothing`'s control |
| 71 | elided store literals not flagged | E3's four elided plants |
| 72 | a type declared over a store not flagged | E3's alias and defined-type plants |
| 73 | a dot-import of a storage package not flagged | E3's dot-import plant |
| 74 | a parenthesised store type not unwrapped | E3's `new` plant |
| 75 | the append's bound removed | F2: the stalled append |
| 76 | a repeated failure logged every pass | F2: logged once |
| 77 | `run` falls back to the embedded pack | the no-loader test |
| 78 | the logger loses `draft` | F2: the pack loaded line |
| 79 | `pack_retired_key` mapped to another word | the reason-word table |

Row 29 has a second form, 29b: the in-tree answer alone skipped, so the cannot-tell refusal fires in its place; red on both in-tree cases.

## Guards made to fail on purpose — the mutation table

The rules are 2.5's (2-5:624-636):
- **(a)** The product is mutated, and the named guard must fail.
- **(b)** The guard is neutered, with the mutation kept, and the run must go green.
- The guard in (b) is the test assertion or limb that caught (a), never the product. A row whose (b) cannot go green proves nothing.
- A neutering is a constant-false condition around the failing call, as narrow as the row says. Never delete code. Build after each mutation.
- Where one mutation fails several guards, (b) neuters every one, every assertion in a named subtest included, and the record lists them.

| # | (a) Mutation | Scope | Expected red | (b) Neutering |
|---|---|---|---|---|
| 1 | `Load` skips step 4, the manifest signature | `./adapters/pack` | refusals: `pack_version` digit; `manifest.sig` digit; `load_test`'s other-key case | those three cases |
| 2 | `Load` skips step 8's hash comparison | `./adapters/pack` | refusals: each data-file byte (the `statements.json` case is its whitespace change) | those five cases |
| 3 | `Load` skips step 10, statement signatures | `./adapters/pack` | refusals: unknown statement key, changed text, moved locale | those three cases |
| 4 | `StatementMessage` drops `locale` | `./adapters/pack` | B1 golden vector; refusals: moved locale; `the_tree_pack` (after Group H) | all three |
| 5 | `ManifestMessage` drops its prefix | `./adapters/pack` | B1 golden vector; `the_tree_pack` (after Group H) | both |
| 6 | step 7's comparison, at step 7 only, is `<=` instead of `<` | `./adapters/pack` | `retired_key`, manifest half: issued at exactly the date's midnight | that case |
| 7 | step 7 skipped (step 10's statement check kept) | `./adapters/pack` | `retired_key`, manifest half: at and after the date | both cases |
| 8 | `Load` refuses a manifest older than five years (`time.Since`) | `./adapters/pack` | `ten_years_on`; `no_clock` | every assertion of both |
| 9 | step 5 accepts any `schema_version` | `./adapters/pack` | refusals: schema 2 | that case |
| 10 | step 8 ignores a file the manifest does not list | `./adapters/pack` | refusals: extra file, dot-file, subdirectory | those cases |
| 11 | step 2 allows a repeated key | `./adapters/pack` | refusals: duplicate key | that case |
| 12 | step 2 allows an upper-case key | `./adapters/pack` | refusals: upper-case key | that case |
| 13 | step 2 skips the end-of-input check | `./adapters/pack` | refusals: trailing data | that case |
| 14 | an empty `manifest.sig` passes step 1 | `./adapters/pack` | refusals: empty signature | that case |
| 15 | step 3 returns `ErrAltered` for an unknown key | `./adapters/pack` | refusals: unknown key | its `errors.Is` |
| 16 | `CheckPack` skips the crisis-route rule | `./core` | A3: crisis route with `coach` | that case |
| 17 | `CheckPack` skips the every-route rule | `./core` | A3: missing route | that case |
| 18 | `CheckPack` lets a `ZZ` resource carry a phone | `./core` | A3: `ZZ` with a phone | that case |
| 19 | `CheckPack` skips the every-statement-in-every-locale rule | `./core` | A3: statement missing from a locale | that case |
| 20 | one byte of the embedded copy changed | `./adapters/pack` | `TestTheEmbeddedPackIsCurrent`; `the_tree_pack` | every assertion of both |
| 21 | `ready` skips the pack's refusal error (the unrecorded check stays) | `./cmd/instance` | F2: each refusal's readiness line reads `pack_unrecorded`, not its word | those reason checks |
| 22 | `ready` skips the unrecorded check | `./cmd/instance` | F2: `pack_unrecorded`, and the 503, before the retried append succeeds | both checks |
| 23 | `maintain` writes the event every pass | `./cmd/instance` | F2: exactly one row | that count |
| 24 | `reasonOf` maps every pack error to `starting` | `./cmd/instance` | F2: reason words; the log scan's refused-pack control | all of them |
| 25 | the logger loses "pack refused" | `./cmd/instance` | F2: the logged line; the log scan's refused-pack control | both |
| 26 | `PackLoaded` passes the version as `p_prompt_hash` and NULL as `p_version` | `./storage/console` | E2: the append's error check (the hash bound refuses it) | E2's error check, row count, row read, column checks and `verify_chain` count |
| 27 | `PackLoaded` begins its transaction at `LevelRepeatableRead` | `./storage/console` | E2: the append's error check | as row 26 |
| 28 | assertion 11's store-literal limb skipped | `./cmd/seamcheck` | E3's two plants | their checks |
| 29 | `packsign` accepts a key in a work tree | `./cmd/packsign` | D2: in-tree key | that case |
| 30 | `packsign` accepts mode 0644 | `./cmd/packsign` | D2: loose mode | that case |
| 31 | `testran` passes an input with no test event | `./cmd/testran` | G1: no match | that case |
| 32 | `testran` ignores `skip` | `./cmd/testran` | G1: skip, subtest skip | both |
| 33 | `pack` dropped from `needs:` | `./cmd/requiredchecks` | `TestEveryJobIsARequiredCheck` | its comparison |
| 34 | the pack job's test line replaced by `echo` | `./cmd/requiredchecks` | `TestEveryJobRunsItsCheck` | its comparison for `pack` |
| 35 | the pack job's canary line removed | `./cmd/requiredchecks` | `TestEveryJobRunsItsCheck` | as row 34 |
| 36 | a new line `export GOFLAGS=-skip=ten_years_on` before the test line | `./cmd/requiredchecks` | `TestThePackJobSkipsNothing` | its check |
| 37 | `set -euo pipefail` removed | `./cmd/requiredchecks` | `TestEveryJobRunsItsCheck` | as row 34 |
| 38 | `Sign` signs statements over `text` alone | `./adapters/pack -run TestTheMessagesArePinned` | B1's statement digest, taken from `Sign`'s output | that digest |
| 39 | the youth line removed from the US `18_24` entry, the pack re-signed with a test key and the test's key table | `./adapters/pack -run TestPackSignature` | `the_tree_pack` | its youth-line check |
| 40 | `packsign sign` refuses an existing `manifest.json` | `./cmd/packsign` | D2: re-sign over a signed pack | that case |
| 41 | the presence comparison skipped | `./adapters/pack` | refusals: a resource missing `hours` | that case |

Row 39 runs on a scratch copy of the pack with a test key passed to the loader, because the owner's key is not the agent's. It runs only after Group H.

## Dev Notes

### Governing documents, read at these versions

- The spine at 392d67c (front matter `updated: '2026-10-03'`): AD-1, AD-2, AD-6, AD-10, AD-13 to AD-15, AD-18, AD-20, AD-24 and the conventions.
- The archived PRD at archive 16f9661: FR-7, FR-10, FR-12, FR-20, FR-22, FR-53, D-10 and Appendix C.
- `docs/companion-chatbot-requirements.yaml` at 392d67c: CCR-19 (ccr:195-204), CCR-20, CCR-27, CCR-57 (ccr:581-591), the configuration keys (ccr:690-704) and the starter lexicon lists (ccr:732-804).

### What this story is, and is not

It is:
- the pack's format, its signed messages, `Sign`, the compiled keys, the loader and `core`'s checks;
- the embedded copy and its staleness test;
- readiness, the reason words, the log lines and the `pack_loaded` event;
- the first typed store, and assertion 11's store-literal limb;
- `packsign` and `testran`;
- the eleventh required check;
- the DRAFT content.

It is not:
- the composition with overlays (Story 2.6b under Ruling 1 A);
- any reader of the tables: the lexicon checks (3.1), the jurisdiction gate (4.7), the routing (6.2), statement selection and delivery (6.3, 6.4), the crisis locale gate (6.6);
- the refusal of sessions on a draft pack (5.2, decision 15);
- a change to `core/lexicon.txt`, the output filter, or `core`'s routes, statements or thresholds (except under Ruling 4 B);
- any client code;
- the console's Overview (2.8);
- statement audio, fixtures, labelled sets or thresholds in the pack;
- a change to the schedule, Appendix C, the spine or any grant.

### Traps

1. `go:embed` cannot name `../`, and leaves out dot-files. The copy lives inside `adapters/pack`, the script copies only the seven files, and the staleness test reads `../../../pack` with `os.DirFS`, dot-files included.
2. `encoding/json` accepts duplicate keys and any letter case, even with `DisallowUnknownFields` (2-4 Trap 9), and a `json.Decoder` stops after the first value, leaving trailing data unread. Refuse all three in the token pass. `dec.More()` is not an end-of-input check; `dec.Token()` returning `io.EOF` is. `json.Unmarshal` refuses trailing data itself, which would hide the token pass from its mutation row, so the loader decodes only with a `Decoder`.
3. The signature covers bytes, not meaning. Verify the bytes read, then parse those same bytes. Never re-serialise before verifying.
4. A test that flips a byte the parser or the hash check catches first proves nothing about the signature. Flip what only the signature guards, and re-sign after an edit the test means step 10 to catch.
5. A `-run` over no match, a skip and `-skip` all exit 0. The job's proof is `testran`, and its canary proves `testran` refuses a run with no test.
6. Without `pipefail`, `go test … | testran` reports `testran`'s exit only. And `! cmd` does not stop a script under `set -e`; write `if …; then exit 1; fi`.
7. Base64 in a `.json` hits deny patterns by chance. Every hash, key and signature is lowercase hex.
8. No Go file holds a crisis number, even in a comment, a test or a recorded `go test -json` stream with a local time stamp. Keep the streams and the expected names in `.json` under `testdata/`.
9. A PEM private-key header in any tracked file is a denyscan hit with no exemption. denyscan does not see a raw hex seed, so nothing but discipline keeps one out: the agent never handles the owner's key file.
10. denyscan's secret scan reads tracked files only, and `-history` reads only secrets, not capability words. An unstaged new file is never read for secrets.
11. `wire()`'s error path ends the process. Load the pack outside it.
12. `maintain` reads only the holder today. Its order after this story is: maintain, write the event, then read `ready`. Reading `ready` first logs a transient `pack_unrecorded` on every start.
13. The event append holds the event log's lock until commit. Append in its own short transaction, after the lock is held, never inside a longer one (dw:275).
14. A `version` holding `+` is refused by the bound, as `ErrAppend`. `pack_version`'s form leaves no room for one.
15. Assertion 7 reads only `core/seams.go` for vendor names. Keep every pack type there, and name model roles, never vendors.
16. `cmd` may not import `ports`. Type `options.pack` as an interface of its own.
17. `core/core.go:7-9` says `core` imports only `context`. That is stale; assertion 4 is the rule.
18. The local server's time zone is Australia/Sydney. Any time in a test is built in UTC.
19. `packsign sign` writes `issued_at` from its own clock, and its `-version` date must match it. Near midnight UTC, check the date before running.

### Testing standards

- Go `testing` with `-race` and `-count=1`.
- The pack tests use no database, network or environment, and never skip.
- Database tests use `dbtest`, call `dbtest.RolePrefix` before `dbtest.Database`, and fail under `INSTANCE_REQUIRE_DB=1` when no database is reachable.
- Every absence test has a control that proves the capture read something.

### Previous story intelligence

- 2.5: a merged migration is never edited; this story adds none. Re-run the whole mutation table after review patches.
- 2.4: rename every count word when a row is added (`theTen`, `tenRows`, "the ten jobs").
- 2.3: a value that fails needs its own sentinel and reason word, not a catch-all; refuse empty inputs in the verifier itself.
- 2.2: `context.Background()` belongs in `main.go` only; a `cmd/instance` test may not import a Postgres driver.

### Git intelligence

The last five commits are 2.4's and 2.5's development and review, and 2.5's story file. No commit since 2.1 touched `ports`, `core/seams.go` or `adapters/pack`.

### Project Structure Notes

New directories: `pack/`, `server/adapters/pack/pack/` (no Go file), `server/adapters/pack/testdata/`, `server/storage/console`, `server/cmd/packsign`, `server/cmd/testran` and its `testdata/`. Each Go directory is inside a node. No module dependency is added.

### References

- `server/ports/ports.go:25-28`; `server/core/seams.go:92-93`; `server/core/safety.go:18-59`, `:363-428`.
- `server/cmd/instance/main.go:80-235`; `server/cmd/instance/logger.go:12-43`; `server/cmd/instance/stop_test.go`; `server/transport/health.go`.
- `server/cmd/seamcheck/layout.go:63-88`, `:246-260`, `:992-1036`; `server/cmd/seamcheck/emergency_literal_test.go`.
- `.github/workflows/ci.yml:375-420`; `server/cmd/requiredchecks/workflow_test.go:191-297`; `server/cmd/requiredchecks/requiredchecks_test.go`.
- `server/config/config.go:94-99`.
- spine:112-116, :171-181, :236-240, :266-284, :371.

## Owed to later stories

- **Story 2.6b (under Ruling 1 A).** The `core` compose function and its refusals (AC 5). It takes Appendix C's overlay kinds (prd:1330), and settles where "restrict markets" lives, which the record leaves open (reviews/review-adversarial.md:161; AD-14 against prd:1328).
- **Story 2.8.** The Overview reads `packState`: the version, the hash, `Draft`, and the reason word.
- **Story 2.9.** The image build runs `ci/copy-pack.sh`, or checks the copy, before `go build`.
- **Story 3.1.** The lexicon lists replace `core/lexicon.txt` only with the owner's written approval and a version bump (`lexicon.txt:5-8`). It matches terms with case folded, gives the approval list a rule identifier, and writes the refined lists (prd:993).
- **Story 4.7.** The jurisdiction gate reads the register. "The build fails if the register is missing" is already the loader's `ErrMissingFile`.
- **Story 5.2.** Sessions are refused while readiness is not nil, which now includes the pack. A session is also refused while `Pack.Draft` is true (decision 15).
- **Stories 6.1 and 6.2.** The generic route set. The pack's routing policy follows `core.Route` exactly; when Epic 6 changes the routes, the pack is re-signed in the same change. 6.2 reads `model` from the policy and the statement from `core.StatementFor`.
- **Story 6.3.** The clients compile `SupplierKeys`' public halves and build `StatementMessage`. Resource entries reach the client covered only by the manifest, not individually signed: AD-6 signs statements only.
- **Stories 6.1, 7.4 and 12.1.** Fixtures, labelled sets and thresholds join the pack under `schema_version` 2, with a loader that accepts both.
- **Story 6.6.** The conformance output lists resources whose `verified_on` is older than twelve months.
- **The owner, before any member is served.** The statement wording, the markets the table covers, the register's entries, and a re-sign with `status: "final"`.

## If Ruling 1 is B

Group L joins, before Group G: `server/core/compose.go` with `Compose(p Pack, o Overlays) (Pack, error)`, Appendix C's overlay kinds, one refusal per weakening, and the identity on no overlays, with its tests and mutation rows. The design is added at the read.

## Owner rulings taken at the read — 4 October 2026

- **Ruling 1, option A.** The compose function (AC 5) moves to a new Story 2.6b, "Compose the pack with operator overlays", straight after 2.6. CHANGESET-pack-split-2026-10-04 is approved and applied to `epics.md`, and `sprint-status.yaml` gains the 2.6b row. Rejected: one story (B); the three-way split (C).
- **Ruling 2, option A.** The youth line is listed beside 988 for every US member aged 18 to 24, with no region in the key. Rejected: keying by region (B).
- **Ruling 3, option A.** The owner makes the supplier key and signs the pack himself, at Group H, in his own terminal. The agent never sees the private file. Rejected: a development key replaced later (B); no signed pack until sign-off (C).
- **Ruling 4, option A.** The pack follows `core`'s route and statement sets as they stand. The two cessation routes go to `coach`, and their two statements are plain placeholders that give no medical advice and say the operator writes them. Epic 6 settles the generic set. Rejected: removing them from `core` now (B); the agent drafting medical wording (C); the owner writing them before development (D).
- **The fifteen engineering decisions** are endorsed as one batch, as listed.

What this fixes in the tasks: the design is already written for these options. AC 5 and "If Ruling 1 is B" no longer apply to this story; AC 5 is Story 2.6b's.

## For the owner's read — four rulings, fifteen decisions

Retained as put.

### (a) The rulings, one at a time

**Ruling 1. Split the story.**
The readiness report flagged 2.6 for a split (fact 20). Even without the compose function, this story builds the pack format, the loader, the signing command, the first typed store, the readiness change, the eleventh required check and its proof, and the DRAFT content.
- **A (recommended). Split off the compose function as Story 2.6b.**
  - AC 5 moves, word for word, to a new Story 2.6b, "Compose the pack with operator overlays", placed straight after 2.6. Everything else stays here.
  - CHANGESET-pack-split-2026-10-04 makes the edit to `epics.md`. `sprint-status.yaml` gains the 2.6b row.
  - **Cost:** one more story to create and read. 2.6b also has to settle where "restrict markets" lives (Owed).
- **B. One story.** The compose function joins as Group L.
  - **Cost:** one dev agent carries both halves, and the compose function's overlay kinds and the markets question come into this read.
- **C. The readiness report's three-way split:** format, loader and verification; then compose; then the signing command.
  - **Cost:** the first part cannot put a signed pack in the tree without the signing command, so the instance would stay not ready across two stories.

**Ruling 2. Whether the youth line beside 988 meets the Oregon requirement.**
You keyed the table by country, language and age band, with 988 and the Oregon youth line (fact 13). The youth line is an Oregon requirement in a table keyed by country, and the record never said how the two fit. The reading is a legal one.
- **A (recommended). The youth line is listed beside 988 for every US member aged 18 to 24.**
  - Nothing more is collected from members. The line describes itself as serving youth aged 10 to 24 across the United States.
  - **Cost:** a member outside Oregon aged 18 to 24 also sees the youth line. If the line stops serving callers outside Oregon, the table needs re-signing with option B's key.
- **B. Key the table by region where the pack needs it.**
  - The key gains an optional region. The register records Oregon at subdivision level, so the front door collects a US member's state on every profile.
  - **Cost:** this changes the key you set, and every US member declares a state. Appendix C allows that only "where the register decides at that level", and Story 4.7 carries it.

**Ruling 3. Who holds the supplier's signing key, and who signs the first pack.**
AC 6 keeps the private key out of the tree and CI. The pack in the tree must be signed by a key the binary trusts, or every instance reports not ready (fact 6).
- **A (recommended). You make the key and sign the pack yourself, during development.**
  - At Group H you run two commands in your own terminal: `packsign keygen` and `packsign sign`. You paste back the public key. The agent never sees the private file.
  - **Cost:** development pauses at Group H for you, and the pull request's `pack` check is red until then. Each later change to the pack (your wording, your sign-off) is another `packsign sign` that you run.
- **B. A development key now, replaced later.**
  - The agent makes a key in its scratch directory, signs the DRAFT pack, and the key's entry is marked for replacement before the template is published.
  - **Cost:** a private key that passed through an agent session signs the template's first pack. Whoever signs chooses `issued_at`, so retiring that key would not stop its holder: a back-dated pack still verifies. The key's entry must be deleted from the table, not retired, and every pack it signed must be re-signed. Until then, anyone holding that scratch could sign a pack the binary trusts.
- **C. No signed pack until you sign at sign-off.**
  - **Cost:** every instance, CI's included, reports not ready until then, and the required check cannot verify the pack in the tree.

**Ruling 4. The two cessation routes in the supplier's generic pack.**
The pack's routing policy must name every route `core` has, and its statement set every statement `core` can choose (fact 10). Two routes, `alcohol_cessation` and `sedative_cessation`, and their statements, `medical_alcohol` and `medical_sedative`, came from the archived product with its legal tags. Their wording is medical-referral text.
- **A (recommended). The pack follows `core` as it stands, the two medical statements are placeholders, and Epic 6 settles the generic set.**
  - The DRAFT policy routes both to `coach` (the statement fires and coaching continues, `safety.go:40-46`).
  - The two statements' text is a plain placeholder that gives no medical advice and says the operator writes this statement. The agent writes no medical-referral wording. `core` says "ONLY THE OWNER WRITES THE STATEMENTS" (`safety.go:366`); AC 8 asks for drafts of the rest, and decision 15 keeps every draft from a member.
  - **Cost:** the supplier's generic pack carries a domain the template inherited, with two placeholder statements, until Epic 6 changes `core` and the pack together. The record never names these routes for the scaffold.
- **B. Remove the two routes and their statements from `core` now.**
  - `core.Route` and `core.Statement` lose them, `StatementFor` and its tests follow, and the pack has neither.
  - **Cost:** it changes `core`'s legal-tagged routing table, which needs your written approval, and pulls part of Epic 6's work into this story.
- **C. As A, but the agent drafts the two medical statements as it drafts the others.**
  - **Cost:** an agent writes medical-referral text, which `safety.go:366` reserves to you. Decision 15 still keeps it from any member until you sign.
- **D. Keep them in `core` and the policy, but you write the two statements before development.**
  - **Cost:** development waits for your wording, which AC 8 says should not block the build.

### (b) Engineering decisions to endorse as one batch

1. **The pack is at the root, copied into `server/adapters/pack/pack/` by `ci/copy-pack.sh`, and a test fails when the copy is stale.** The script copies only the seven named files. Each later asset (web, protocol) chooses its own copy inside its own node.
   - **Cost:** two copies of every pack file are tracked.
2. **Seven files:** `manifest.json`, `manifest.sig` and five data files, each in the shape the design gives. Hashes, keys and signatures are lowercase hex.
3. **Signed bytes, and the order they are read in.**
   - The manifest signature covers a fixed prefix and the manifest's stored bytes. A statement's signature covers a fixed prefix and its id, locale, revision and text, each length-prefixed.
   - The loader reads nothing from the manifest but its key id before the signature verifies, then the schema version, then everything else, strictly: no duplicate or upper-case key, no unknown field, no trailing data.
   - **Cost:** the four clients must build the length-prefixed message; it is a few lines in each.
4. **The supplier keys are a Go table in `adapters/pack`:** id, public half and retirement date. The id is the first 16 hex characters of the key's SHA-256.
   - **Cost:** retiring a key or adding one is a code change and a new release, which is what "compiled in" means. A retirement guards against later use of a key that is merely out of service, not against a stolen key: the signer chooses `issued_at`, so a stolen key can back-date a pack. A stolen key's entry must be deleted. This is a property of the window you confirmed (memlog:68), not a change to it.
5. **The loader names no clock and no network.** "Ten years on" is a manifest issued ten years before the test, and two tests fail on any clock name or network import in the loader's files.
6. **The tables are the acceptance text's five.** Fixtures, labelled sets and thresholds come later, under schema version 2.
7. **`core.CheckPack` holds the tables to `core`'s own sets.**
   - Every route has exactly one rule, the two crisis routes call no model, and every statement appears in every locale.
   - A routing rule says only whether and which model is called: `none`, `coach` or `escalation`, the two model roles the configuration already names. The statement is always `core.StatementFor`'s. The policy names the classifier by its role, `classifier`.
   - The policy names roles, and Story 6.2 resolves each to the configured vendor and pinned model. FR-10 says the policy names "which vendor and model handles the turn" (prd:239); a role keeps the vendor out of the supplier's signed data (epics:1239).
   - **Cost:** the pack cannot choose a route's statement. A change of statement is a change to `core`.
8. **A refused pack keeps the instance running, not ready, with one reason word per refusal.**
   - Readiness also waits for the `pack_loaded` event, which the maintenance loop writes once the database is ready, and retries until it succeeds.
   - **Cost:** an instance whose event append keeps failing stays not ready, reading `pack_unrecorded`.
9. **The pack version is the signing date and a counter, `2026-10-05.1`. DRAFT is the manifest's signed `status`.**
10. **The first typed store is `storage/console`, with one method.** Assertion 11 gains the limb owed to the first store: outside `storage`, no literal of a `storage` type named `…Store`.
    - **Cost:** a literal of any other `storage` type is still allowed; `secret.Secrets` and the gates' `Options` are built that way today.
11. **`event_type` stays a token.** The only other value, the isolation gate's `gate_check`, lives in the gate's scratch database. A closed list waits for the second writer.
12. **`packsign` keeps the key in a 0600 hex file outside every git work tree, and refuses otherwise.** It reads no environment, and `sign` verifies under the key it used.
    - **Cost:** denyscan cannot see a raw hex seed, so this refusal and your own handling are the only guards.
13. **The eleventh required check is a `pack` job proved by `testran`, a small Go reader of `go test -json`, with a canary that must be refused.** The embed's staleness test is part of the same job, not a check of its own.
14. **The DRAFT content.**
    - The table covers the United States in English, each band, and a `ZZ` country-unknown entry in English with no contact.
    - The register holds `US-IL` `do_not_enter` for `teaching_profile`, the requirement set's name for the wellbeing profile (ccr:278; prd:980; prd:106).
    - The lexicon lists are the requirement set's four starter lists, terms as written (ccr:732-804). "Progress", "level", "stage" and "score" are scoped to `teaching_profile`, as its note says (ccr:803-804). "Better", "fix" and "treat" are claim-phrase-only (prd:989). `rule` is CCR-10 and CCR-11 where the requirement set names the list, and empty for the approval terms.
    - The routing policy: `clear` → `coach`; `self_harm` and `third_party_risk` → `none`; `acute_trauma` and `psychosis_or_dissociation` → `escalation`, "the flagged turn's model" (`config.go:97`); `alcohol_cessation` and `sedative_cessation` → `coach` (Ruling 4 A).
    - The statements are written fresh for `risk_to_self`, `risk_to_another` and `beyond_scope`, in `en-US` and in `en` (country unknown), and name no number: the numbers are the resource table's. `medical_alcohol` and `medical_sedative` are placeholders under Ruling 4 A.
    - Every resource's `verified_on` is the day the agent read the service's own page.
    - **Cost:** other markets are your content. Until they are added, an instance serving them has no entry, which Story 6.6's gate refuses.
15. **A draft pack serves no member.** It verifies, loads and makes the instance ready, so the build and the console work. Story 5.2 refuses a session while `Pack.Draft` is true. AC 8 makes the agent's wording a draft for your sign-off, and `core` reserves statements to you (`safety.go:366`).
    - **Cost:** this adds an acceptance line to Story 5.2, whose text says nothing of drafts today (epics:1030-1042). No member session can start until you sign the pack `final`. Milestone one serves no member in any case.

### (c) Steps of your own

- **Before development:** none, beyond the rulings.
- **During development (Ruling 3 A):** Group H's two commands.
- **Before any member is served:** read and replace the DRAFT wording and table, decide the markets, then run `packsign sign -status final`.
- **Optional:** under Ruling 1 A, approve CHANGESET-pack-split-2026-10-04.

## Dev Agent Record

### Agent Model Used

Claude Opus 5.5 (claude-opus-5-5), through bmad-dev-story, 4 October 2026.

### Debug Log References

- Base: `origin/main` at a02e470 (the 2.6 story merge). P1: `git diff --stat 392d67c a02e470 -- server/ ci/ .github/ pack/` names nothing. Worktree `$WT` on `story/2-6-the-signed-supplier-pack`.
- P4 at the base: gofmt clean, vet clean, "seamcheck: all 19 seam assertions pass", the trust run green with only `TestARotationEndToEnd` and `TestTheServingRolesLogInOnlyWithTheirPassword` skipped. Census 450.
- C3: a key-shaped plant built from fragments in a staged `pack/plant.json` turned the tip scan red (`SECRET [aws-access-key-id] pack/plant.json:1`, 1,264 files read) and, in a throwaway commit, `-history HEAD -exclude "$BASE"` red (exit 1); commit and file dropped. Then denyscan, the boundary gate and the emergency-number scan clean.
- D3: the built `packsign` signed and verified a `$SCRATCH` copy of the drafted files under a throwaway key in `$SCRATCH`, and `verify` under the then-empty compiled table refused it as an unknown key. Nothing it wrote was kept.
- G2: actionlint is not installed on this machine and was not run. The pack job's script, run by hand from `server/`, was red before Group H (canary refused, then `the_tree_pack` missing).
- G3: run 37172023132 on a8c7a5b: every job green but `pack signature` (testran: `TestPackSignature/the_tree_pack did not pass`); the build gate read "10 of 11 required checks passed; failed: pack".
- H1–H2: the owner ran `packsign keygen` and `packsign sign -version 2026-10-04.1 -status draft` in their own terminal; the agent never saw the private file. Key `c2462389010d70c6`; signed manifest SHA-256 6e3f0655b7af896ea1a0b1f2a1721acc88a4f0990a94f089d2b157d18a4a86f6. `sign` changed only `statements.json` among the data files, so the other four drafted files were already canonical.
- H4: run 37172303923 on 83dadb9: all jobs green, testran "4 named test(s) ran and passed, none skipped", the build gate "11 of 11 required checks passed".
- J1 at the tip: gofmt, vet, the trust run (only the two password tests skipped), the password run on a throwaway `initdb --auth=scram-sha-256` cluster (port 55433, since another session's cluster held 55432; no skip at all), "seamcheck: all 19 seam assertions pass", "schemagate: 24 tables, 124 columns as scheduled; self-test passed", "isolationgate: grants as expected; four logs append-only and chained; self-test passed", denyscan at the tip clean and `-history HEAD -exclude "$BASE"` "13 commits and 5243 added lines scanned for secrets; none found", the boundary gate "0 unallowed hits … self-test passed", and the pack job's script green. No leftover role or database on either cluster; the scram cluster is stopped and deleted, and `s26_test` dropped.
- J2: census 450 at the base, 474 at the tip; no test left.
- J3: all 41 rows, each (a) red and (b) green, in a scratch worktree reset to the tip. Where (a) failed more than the row names, (b) neutered every one: row 1 also the other-key case; row 3 also `retired_key`'s statement half at and after the date (step 10 is the only retirement check for statements); row 9 also `load_test`'s "schema version written as 1.0"; row 15 also the statement signed by an unknown key; row 16 also the second crisis route; row 23 also the retried append's count; rows 24 and 25 also the log scan's refused-pack control. Row 29's first neutering was wrong (`&& false` bound inside the `||`); bracketed, it is green. Row 39 ran on a scratch copy re-signed with a scratch key that the copy's key table trusted; the scratch key was deleted.
- J4: the archive's forms file, proved on a plant in an untracked file through the same `git grep --untracked -i -F -f` command, then clean over the 63 files the branch changes and over every commit message.

### Completion Notes List

- Groups A–K done under Rulings 1 A, 2 A, 3 A and 4 A. AC 5 is Story 2.6b's.
- **Two mutation lies found and fixed in the tests:** the upper-case-key refusal was also caught by the strict parse's presence check after the signature, so row 12 could not go red; it is now signed by a key outside the table, so only the token pass refuses it as malformed (3326e01). `testData` built the routing policy from a Go map, so two calls gave different bytes and the other-key case was sometimes caught by step 8's hash check before step 4; the order is fixed and the case calls `good()` once (0af8544).
- **Resources, read on their own pages on 4 October 2026:** 988 Suicide & Crisis Lifeline (call, text and chat; 24 hours) and YouthLine (call, text and chat; it describes itself as serving youth aged 10 to 24 across the United States; youth answer 4 pm to 10 pm Pacific, adults by phone at other times). The US `18_24` entry lists both, `25_plus` the Lifeline, and the `ZZ` entry names no service. No resource was left out.
- **The register's provision was not re-read.** The Illinois General Assembly's site refused the connection from both the browser and the fetch tool. The entry cites 225 ILCS 155/20 with `verified_on` 2026-09-21, the record's date for the do-not-enter decision (CCR-27), not a re-read. Flagged for the owner in `deferred-work.md`.
- **Statements** were written fresh, without reading the archived texts: `risk_to_self`, `risk_to_another` and `beyond_scope` in `en-US` and `en`, naming no number; `beyond_scope` carries no emergency framing. `medical_alcohol` and `medical_sedative` are placeholders that give no advice (Ruling 4 A). The pack is signed `draft`.
- **Lexicon:** the requirement set's four starter lists as written (18, 21, 18 and 9 terms); "progress", "level", "stage" and "score" scoped to `teaching_profile`; "better", "fix" and "treat" claim-phrase-only; `rule` CCR-10, CCR-11, CCR-11 and empty.
- **Small choices the story left open:** `Load` refuses a statement whose `key_id` or `signature` is not lowercase hex as `ErrMalformed` at step 9, before step 10; the strict parse also refuses a `null` anywhere; `adapters/pack` exports `KeyID` and `PublicKey` for `packsign` and the tests; `run` falls back to the embedded pack when `options.pack` is nil, and `main` passes it explicitly; "pack event failed" logs the store's error, which carries only a SQLSTATE.
- A bare `go build ./cmd/instance` left a binary in `server/` once during Group F; it was deleted before anything was staged.

### File List

- `.github/workflows/ci.yml`
- `README.md`
- `_bmad-output/implementation-artifacts/2-6-the-signed-supplier-pack-and-its-offline-verifier.md`
- `_bmad-output/implementation-artifacts/deferred-work.md`
- `_bmad-output/implementation-artifacts/sprint-status.yaml`
- `ci/copy-pack.sh` (new)
- `ci/required-checks.tsv`
- `pack/jurisdictions.json`, `pack/lexicon.json`, `pack/manifest.json`, `pack/manifest.sig`, `pack/resources.json`, `pack/routing.json`, `pack/statements.json` (new)
- `server/adapters/pack/doc.go`
- `server/adapters/pack/embed.go`, `embed_test.go`, `helpers_test.go`, `keys.go`, `keys_test.go`, `load.go`, `load_test.go`, `message.go`, `message_test.go`, `sign.go`, `sign_test.go`, `signature_test.go`, `wire.go` (new)
- `server/adapters/pack/pack/` — the seven files (new)
- `server/adapters/pack/testdata/expected.json` (new)
- `server/cmd/instance/instance_test.go`, `logger.go`, `main.go`, `stop_test.go`
- `server/cmd/instance/pack_instance_test.go`, `packfixture_test.go` (new)
- `server/cmd/packsign/main.go`, `main_test.go` (new)
- `server/cmd/requiredchecks/requiredchecks_test.go`, `workflow_test.go`
- `server/cmd/seamcheck/layout.go`, `seamcheck_test.go`
- `server/cmd/testran/main.go`, `main_test.go`, and `testdata/` (seven streams) (new)
- `server/core/core.go`, `seams.go`
- `server/core/pack.go`, `pack_test.go` (new)
- `server/storage/console/console.go`, `console_test.go` (new)

### Change Log

- 4 October 2026: code review. Three layers; 3 decisions taken by the owner (the register re-read and the pack re-signed as 2026-10-04.2; the small floor; the statement-signature property owed to Story 6.3), 29 patches, 3 deferred, 10 dismissed; the mutation table re-run whole, one lie fixed, 38 rows added; status `done`.
- 4 October 2026: developed. Groups A–K; the owner made the supplier key and signed the DRAFT pack at Group H; CI 11 of 11; 41 mutation rows; two test lies fixed; status `review`.
- 4 October 2026: the owner's read: Rulings 1 A, 2 A, 3 A, 4 A; fifteen decisions endorsed; CHANGESET-pack-split-2026-10-04 applied; status `ready-for-dev`.
- 4 October 2026: drafted against 392d67c; three validation rounds' fixes applied.
