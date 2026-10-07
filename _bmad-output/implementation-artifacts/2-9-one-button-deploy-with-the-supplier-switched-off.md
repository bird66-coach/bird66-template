---
baseline_commit: 49e7487
---

# Story 2.9: One-button deploy with the supplier switched off

Status: done

<!-- Created 6 October 2026 by bmad-create-story against 49e7487, which is main after Story 2.8's code review merged (#149). Every cite below is against 49e7487 unless it names the archive or a URL.

Four parallel read-only extractions, each regenerated against the tree and none taken from an older draft:
- **The governing text:** epics:709-727 and every story that reads 2.9's work; the spine's AD-4, AD-13, AD-15, AD-19, AD-20, AD-21, AD-24, AD-26, AD-28, the Stack and the Structural Seed; the archived PRD's §4.2, UJ-1, D-14, D-15, NFR-2/4/6/8, §7.1 and SM-1; the brief, the business model and the rulings files on Railway; the CCRs.
- **The code tree:** `config`, `cmd/instance`, `cmd/migrate`, the adapters' transports, CI and its shape test, the copy scripts, the seam check, denyscan, the boundary gate, every test that reads outside `server/`, the legal tags.
- **Railway as it is today:** its documentation read whole on 6 October 2026 (https://docs.railway.com/llms-full.txt), the registries' tags and digests, Go's and Node's release lists.
- **What publishing owes:** Stories 1.6, 1.7 and 1.8's rulings and deferrals, every `deferred-work.md` line naming 2.9, the bindings, `docs/PLANNING-RECORD.md`.

**The owner's instruction.** The standing instruction of 5 October 2026 holds for this story: "take the story's routine decisions yourself … record each decision in the story file with the options, the choice and the reason … This does not lift the escalation and governing-document facts" (the workflow's persistent facts). Every engineering choice below is a decision taken and recorded. One thing is not routine: Railway no longer does three things the governing text says the button does, and the record makes this story's creation bring the epics changeset for the move to a new repository. Both go in one changeset, `docs/decisions/CHANGESET-deploy-and-publication-2026-10-06.md`, PROPOSED, for the owner's approval. Status stays `drafted` until the owner rules on it.

**Validation.** Three rounds, each by fresh read-only agents.
- **Round one, two skeptics.** One checked about 140 cites and claims against the tree, the archive, Railway's documentation and the registries, and found 4 wrong and 12 imprecise. The other attacked the design as the developer would meet it, and found 1 blocker, 7 wrong, 5 ambiguous and 13 minor.
- **Round two, on the rewrite.** One skeptic found 1 blocker, 6 wrong, 5 ambiguous and 13 minor, every one in a mechanism the rewrite added or in a leftover.
- **Round three, narrow.** It covered only what round two invented: `config.Variables()`, `roles.LoginRefused` against `Connect`'s inline match, the recorder's reply form, and dropping the exit-0 subprocess run.

Every finding was applied or answered in this file. -->

**This file names no other business and not the owner.** "From then on, scaffold planning documents and stories name no other business" (D-15), and not the owner (CCR-59).

**How this file cites.**
- `prd:` the archived PRD; `spine:` the architecture spine (`_bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md`); `epics:` `epics.md`.
- `dw:` `deferred-work.md`; `1-8:` and the like, a story file in this tree; `CS:` the changeset this story brings.
- `RW:` Railway's documentation, by page, read 6 October 2026.
- Code as `path:line` under the repository root.

## Owner rulings taken at the read — 6 October 2026

Put one at a time on PR #150, as below.
- **Question 1: approved.** Publication becomes Story 2.10, and Story 2.9's text says what Railway does today (CS Edits 1 to 4). This also moves Story 1.8's Ruling 1 from "At Story 2.9" to Story 2.10.
- **Question 2: approved.** The archived PRD says the same, and D-15's "the repository" is the new public one (CS Edits 5 to 7).
- **Question 3: approved.** AD-19's console origin is the service's generated domain on a fresh deploy (CS Edit 8).

Group A applies all eight edits. The section below is kept as it was put.

## For the owner's read

One changeset, three questions, put one at a time when this file's pull request opens. Nothing else here needs the owner.

1. **The split and Story 2.9's text (CS Edits 1 to 4).** Publication becomes Story 2.10, and Story 2.9's acceptance text says what Railway does today. Recommended.
2. **The PRD's deploy text and D-15 (CS Edits 5 to 7).** These say the same in the archived PRD, and read D-15's "the repository" as the new public one. Recommended.
3. **AD-19's console origin on a fresh deploy (CS Edit 8).** On a fresh deploy the console's origin is the service's generated domain, until the operator's `console.` host replaces it. Recommended.

If question 1 is refused, this file is rewritten with publication in it before development starts. If 2 or 3 is refused, the story is unchanged and the record keeps the contradiction CS names.

**Owner work that does not block development:**
- the supplier's domains for `config`'s list (dw:160; decision 9 makes the egress check independent of the list);
- creating and deploying the test template at Group F (decision 13).

## What the tree and Railway hold that the acceptance text assumes

**Eighteen facts decide this story's shape.**

1. **Railway no longer copies the repository.** "As of March 2024 … you will not automatically get a copy of the repository on deploy" (RW templates/deploy). The deployer's own copy comes from **Eject**, by hand. An un-ejected service never autodeploys: autodeploy needs "a connected GitHub account with contributor access to the repository" (RW deployments/github-autodeploys). → CS Edits 1, 3 to 6; decision 12.
2. **Repository config files are out.** "New services cannot opt into Config as Code", and existing files work only "until **2026-12-01** (hard cutoff)" (RW config-as-code; the same in RW infrastructure-as-code). Every template service is new. Its replacement, `.railway/railway.ts`, is applied only by Railway's CLI: "Railway doesn't read `.railway/` during deploys" (RW infrastructure-as-code). A template lives in Railway; the repository can only document it. → decision 2.
3. **One generated domain per service, and no `console.` host without DNS** (RW cli/domain; RW networking/domains/working-with-domains). `up.railway.app` is on the Public Suffix List (line 15441, read 6 October 2026), so each generated domain is a site of its own for cookies and WebAuthn. → CS Edit 8; decision 3.
4. **Railway's facts that the template settings rest on.**
   - A template sets per service: the source repository and root directory, variables, volume and mount path, public networking (HTTP or TCP proxy), start command and health-check path (RW templates/create). Each variable carries a description the deployer sees (RW templates/best-practices).
   - Not documented for the template composer: restart policy, Dockerfile path, pre-deploy command. → decisions 2, 13.
   - Template variable functions run once at deploy, `${{secret(length, alphabet)}}` among them (RW templates/create).
   - A service that references another waits for it on a template deploy, but "GitHub push deploys … each service deploys independently" (RW deployments/deployment-actions). → decisions 4, 5.
5. **Volumes and health checks.** "Replicas cannot be used with volumes", and Railway prevents "multiple deployments from being active and mounted to the same service", so a redeploy has a short gap (RW volumes/reference). Volumes mount as root (RW volumes). The health check polls the path on `PORT` at deploy start, for up to 300 s by default (`RAILWAY_HEALTHCHECK_TIMEOUT_SEC`; RW deployments/healthchecks). Private networking is runtime-only, and new environments resolve private names to IPv4 and IPv6 (RW networking/private-networking/how-it-works). → decision 6.
6. **Railway's Postgres.**
   - The image is `ghcr.io/railwayapp-templates/postgres-ssl`; `:18` is 18.6 (GHCR, read 6 October 2026).
   - It is "private by default"; a public TCP proxy exists only if added (RW databases/postgresql).
   - Its certificate is `CN=localhost`, with the private domain as a SAN, signed by a root CA the image generates on its volume, so a client without that root can use `sslmode=require` and not `verify-full` (the image's `init-ssl.sh`). Its server-side TCP keepalives are not documented.
   - Railway's Postgres database service brings its own variables (`PGHOST`, `PGPORT`, `PGUSER`, `PGPASSWORD`, `PGDATABASE`, `DATABASE_URL`), its generated password and its volume (RW databases/postgresql).
7. **The listen address.** The instance listens only on `INSTANCE_ADDR`, default `127.0.0.1:8080` (`server/config/config.go:304`; `server/cmd/instance/main.go:48`). `PORT` is read nowhere. → decision 6.
8. **What starts the instance.** Three variables are required: `INSTANCE_DATABASE_URL`, `INSTANCE_SECRET` and `INSTANCE_VENDOR_API_KEY`, and any non-empty key is accepted (`config.go:291`, `:298`, `:328`).
   - With `INSTANCE_CONSOLE_ORIGIN` set, `INSTANCE_OPERATOR_EMAIL`, `INSTANCE_MAIL_HOST` and `INSTANCE_MAIL_FROM` join them (`config.go:429-437`).
   - The migrator needs a credentialed `DATABASE_URL` and the same `INSTANCE_SECRET` (`config.go:446-464`).
9. **What the database URLs refuse.**
   - A non-loopback database host needs `sslmode=require` or stronger (`config.go:798-805`).
   - The instance refuses to start while *any* variable holds a Postgres URL with credentials (`config.go:578-616`).
   - Both commands refuse all 24 `PG*` variables (`config.go:227-252`, `:491-493`, `:514-516`).
   - → decision 4.
10. **Nothing refuses an outbound connection at run time, and the supplier list is empty.** `supplierDomains = []string{}` (`config.go:213`), and the allow-list "is a value: nothing refuses a connection with it at run time" (`config.go:61-62`). Both HTTP transports set `Proxy = nil` (`server/adapters/model/anthropic.go:267-274`; `server/adapters/voice/voice.go:74-79`), so a proxy sees nothing. → decision 9.
11. **There is no supplier call to catch.** The instance's only non-database call is the console's enrolment mail (`server/infra/mail/mail.go:86`). Its only periodic work is the five-second database maintenance loop (`main.go:264-300`). The plants are this story's own. → decision 10.
12. **Nothing reads a file or a volume at run time.** The pack, lexicon, schema and web build are embedded (`server/adapters/pack/embed.go:11`; `server/core/filter.go:112`; `server/storage/schema/schema.go:46`; `server/transport/web/embed.go:10`), and both copied folders are committed. A build from `server/` alone needs no Node, no `pack/` and no `web/`. → decision 7.
13. **No Dockerfile, deploy file, compose file or deploy section exists**, and CI runs no `docker` (`git ls-files`; `.github/workflows/ci.yml`). CI's Postgres is `postgres:17`, a floating tag, in three jobs (`ci.yml:90`, `:347`, `:385`), and the README says "Postgres 17" (`README.md:10`). → decision 8.
14. **A CI job costs five things in one commit** (`ci/required-checks.tsv:14-17`; `server/cmd/requiredchecks/workflow_test.go`):
    - its key in the build gate's one-line `needs:`;
    - a row in `ci/required-checks.tsv`;
    - an entry in `checkingLines` and one in `timeouts`;
    - no job-level `if:`, and no step-level `if:` beyond `stepIfs` (`workflow_test.go:221`);
    - every `uses:` pinned to a 40-hex SHA, and no `secrets` or `vars` expression (`workflow_test.go:530-563`).
15. **The seam check parses every `.go` file and reads no build tag** (`server/cmd/seamcheck/main.go:136`).
    - A command may use `net` and `net/http`; assertion 9(b) exempts `cmd` (`server/cmd/seamcheck/layout.go:820`).
    - No non-test file outside `adapters` and `config` may hold a vendor host literal (assertion 9(c), `layout.go:851`).
    - A command may not import another command (assertion 2).
    - `context.Background` is allowed only in `cmd/<name>/main.go` and tests (assertion 14).
    - The instance's graph reads the environment only through `config` (assertion 19).
16. **denyscan reads Dockerfiles, `.json`, `.toml`, `.yml` and `.sh`** (`server/cmd/denyscan/main.go:110-175`). None of its 558 patterns matched a sample of Dockerfile, Railway and Docker text (extraction B). Its secret scan does flag `postgres://user:pass@<host that is not local>`, Railway's `${{…}}` form included, unless the password is a placeholder (`main.go:436-472`).
17. **The migrator reads a refused login as `database_unreachable`** (`server/storage/migrate/migrate.go:124-137`; `server/cmd/migrate/main.go:105-137`). The instance tells them apart through `roles.ErrLoginRefused`, matched on SQLSTATE `28P01` and `28000` (`server/storage/roles/roles.go:72`, `:154-155`). → decision 11.
18. **The lifetime lock's session sets no keepalive** (`server/storage/lifetime/lifetime.go:145-167`). After a network partition, Postgres keeps a dead client's session, and its lock, until the server's own keepalive reaps it, by default about two hours (dw:182). → decision 11.

## Story

As an operator,
I want to deploy my own instance from a button in the README, and have it run with every supplier endpoint unreachable,
So that my mentor is mine from the first minute, and I can prove the supplier has no line into it.

## Acceptance Criteria

As CS Edit 1 would make them (epics:717-727 today). The numbering is this file's own.

**Given** the instance, the migrator and Postgres 18
**When** a Railway template, defined as the setup guide records it, is deployed

1. **AC 1.** Railway creates, in the operator's Railway project and from the template's repository, the Go service with a volume attached, the one-shot migrator, and Postgres 18 with its public TCP proxy off (FR-5; AD-20, AD-24).
2. **AC 2.** The template prompts only for the variables the setup guide lists, and a fresh deploy reaches the console sign-in on the service's generated domain with no other manual step (FR-5, SM-1).
3. **AC 3.** The setup guide records every service setting and variable of the template, and walks the operator's first steps after it: eject to their own GitHub, wait-for-CI, and the branch protection that keeps a commit CI never ran from deploying (FR-5; AD-13).
4. **AC 4.** The images pin Go modules by `go.sum`, web packages by lockfile and every fetched artefact by hash, and nothing is fetched at runtime (AD-28).
5. **AC 5.** The deploy smoke test, run in CI, starts the instance under an egress policy that blocks the supplier's domains, and passes (FR-6, SM-1).
6. **AC 6.** A planted supplier call at start-up, at request time and on a schedule each turns the egress check red (SM-1).
7. **AC 7.** No licence token, seat report or conformance upload exists (FR-6).
8. **AC 8.** What Railway reports to a template author (deploy counts, usage) is listed in the setup guide against what the supplier may hold, and no template update reaches a deployed project without the operator's own action (FR-5).
9. **AC 9.** Nothing under `server/` depends on Railway: a test builds and starts the instance with plain Docker and Postgres (NFR-4).

**How each is read here.**
- **AC 1.** "With a volume attached" is the instance's one-deployment guarantee (AD-24). Nothing writes to the volume yet; AD-26's file arrives with Story 8.5. "The one-shot migrator" is a service of its own, never a pre-deploy command on the instance: a pre-deploy command "ha[s] access to your application's environment variables" (RW deployments/pre-deploy-command), so the superuser URL would sit in the instance's environment (dw:206; AD-20).
- **AC 2.** "Prompts only for the variables the setup guide lists": the guide's template table is the list, and a test holds it to `config` (decision 2). "The console sign-in" is the door Story 2.8 built, served on the generated domain (decision 3). Signing in needs the code the operator's relay mails, which is the operator's act.
- **AC 3.** The skip-directive gap that Story 1.6's Ruling 2 left to this story closes here (decision 12).
- **AC 4.** "Every fetched artefact by hash" covers both images' base layers and the CI Postgres image. Nothing else is fetched: the image builds from the committed embed copies, so no `npm` runs in it (decision 7).
- **AC 5.** The egress policy blocks *every* destination except the database, not only the supplier's domains (decision 9). With `config`'s supplier list empty, blocking only the list would block nothing.
- **AC 6.** One planted image carries three calls, each to its own host. The check must name all three, so each plant is shown to turn it red on its own (decision 10).
- **AC 7.** No such code exists. The egress check holds it, since an upload or a token fetch is an outbound call. A source scan finds none of the three (decision 10).
- **AC 8.** "Listed in the setup guide" from RW templates/metrics, against §7.1's list (prd:1046). "No template update … without the operator's own action" holds by Railway's documentation: updates are opt-in (RW templates/updates), and an un-ejected service never autodeploys (fact 1). The guide cites both. Seeing it on a deploy needs an account that is not a contributor, which is Story 2.10's (CS Edit 2).
- **AC 9.** The CI deploy job is that test. It runs the image with plain Docker against the official Postgres image, with no Railway image or variable.

## The design, as this story leaves it

```text
Dockerfile                         NEW: one image, both binaries, distroless, every base by digest
.dockerignore                      NEW: the build context is server/ and pack/, and nothing else is sent
docs/setup-guide.md                NEW: the template, the first steps, what Railway reports
README.md                          + Deploy; Postgres 18; the rotation's first step on Railway
server/
  cmd/deploysmoke/                 NEW: the CI deploy check (run, watch, probe), its tests
  cmd/instance/plant.go            NEW: //go:build !egressplant — no plants
  cmd/instance/plant_egress.go     NEW: //go:build egressplant — three planted calls
  cmd/instance/main.go             + calls the plants at start, per request, on the loop
  cmd/migrate/main.go              + login_refused
  storage/migrate/migrate.go       + ErrLoginRefused
  storage/roles/roles.go           + LoginRefused, which Connect's inline match now calls
  go.mod                           + toolchain go1.26.8
  config/config.go                 + Variables(): the tables' names, for the guide test
  storage/lifetime/lifetime.go     + the lock's session sets its keepalives
  cmd/requiredchecks/workflow_test.go  + the deploy job; every Postgres image pinned
.github/workflows/ci.yml           + the deploy job; postgres:18.6 by digest in three jobs
ci/required-checks.tsv             + deploy
_bmad-output/…/epics.md, ARCHITECTURE-SPINE.md, sprint-status.yaml, deferred-work.md   the changeset, once approved
```

Nothing else changes: not `core`, not `config`'s rules, not the schema, not a route, not the web build, not the shells. `deploysmoke` is a command of its own: it imports no other command (assertion 2), and only its `run` mode calls Docker, so its unit tests need none.

### Decisions

1. **The changeset, and nothing built before it is ruled.** Group A applies CS once the owner approves it. If question 1 is refused, this file is rewritten first.

2. **The template lives in Railway, and the setup guide is its record.**
   - Config as code cannot configure a template's services (fact 2). `.railway/railway.ts` is never read by a deploy, and it would put a Railway file in the tree for nothing.
   - So `docs/setup-guide.md` holds a table per service: every setting and every variable the template defines, with its value or reference and the description the deployer sees.
   - The owner builds the template from that table (decision 13).
   - `config` gains one exported function, `Variables()`, returning the names in its instance table (`config.go:290`), its migrator table (`:447`) and its refusal list (`:227`), and the required set: the three always-required instance variables, `consoleGroup`'s (`:429`) and the migrator's. It reads only the existing slices, so assertion 3 (`config` imports only the standard library) and assertion 19 hold. Without it a test cannot see the tables, and `config` ignores an unknown variable, so rule 1 cannot be seen from behaviour.
   - A test in `cmd/deploysmoke`, `TestTheGuideMatchesConfig`, reads the guide's two variable tables and holds them to `Variables()` by four rules:
     1. every variable given to the instance that rule 3 does not refuse is in `config`'s instance table, and every such one given to the migrator in its migrator table, except `PORT`, the one platform variable, named in a one-entry allow-list citing decision 6;
     2. every variable `config` requires for a console-enabled instance, and every one it requires of the migrator, is given;
     3. no variable on `config`'s `PG*` refusal list is given to either service;
     4. no instance value holds a credentialed reference, and on the migrator only `DATABASE_URL` does. A credentialed reference is any `${{Postgres.X}}` with X one of `DATABASE_URL`, `DATABASE_PUBLIC_URL`, `PGPASSWORD`, `POSTGRES_PASSWORD` or `PGUSER`, or any text holding `://` and later `@`.
   - **Cost:** the template can drift from the guide in Railway's dashboard; only the owner's E-step at Group F sees the real one.

3. **The console is on the generated domain at first.** `INSTANCE_CONSOLE_ORIGIN` is `https://${{RAILWAY_PUBLIC_DOMAIN}}`, the instance's own generated domain (CS Edit 8). Story 2.8's `config` and host split take any host.
   - No member surface is mounted, so the generated domain serves the console and the probes.
   - At the domain step (Story 11.3), the operator moves the console to `console.<their domain>`.
   - **Cost:** the passkey registered on the generated domain does not work on the `console.` host. The operator registers a new one by an emailed code, which 2.8's decision 3 keeps open.

4. **The variables, per service.** The full table is in the setup guide. The rules:
   - **Postgres:** Railway's own Postgres database service, added in the template composer, which brings its variables, its generated password and its volume (fact 6). Its image tag is changed to `ghcr.io/railwayapp-templates/postgres-ssl:18.6`, pinned by digest if the field accepts one (decision 13 records which). No public networking and no TCP proxy. The guide names its variables and never writes the body of its `DATABASE_URL`.
   - **migrate:**
     - `DATABASE_URL` = `${{Postgres.DATABASE_URL}}?sslmode=require` (dw:207);
     - `INSTANCE_SECRET` = `${{secret(64, "abcdef0123456789")}}`, 32 random bytes in hex;
     - start command `/migrate`; restart policy On Failure, Railway's default, which does not restart a run that exits 0. Never is wrong: the migrator does not retry its first connection (`server/storage/migrate/migrate.go:120-131`), and on a cold first deploy Postgres may still be initialising when the migrator starts. Every failed run is safe to repeat: the migrator takes its lock and applies the chain in order;
     - no public networking and no volume.
   - **instance:**
     - `INSTANCE_DATABASE_URL` = `postgresql://${{Postgres.RAILWAY_PRIVATE_DOMAIN}}:5432/${{Postgres.PGDATABASE}}?sslmode=require`, which holds no credentials (dw:208);
     - `INSTANCE_SECRET` = `${{migrate.INSTANCE_SECRET}}`;
     - `PORT` = `8080`;
     - `INSTANCE_CONSOLE_ORIGIN` = `https://${{RAILWAY_PUBLIC_DOMAIN}}`;
     - prompted: `INSTANCE_VENDOR_API_KEY`, `INSTANCE_OPERATOR_EMAIL`, `INSTANCE_MAIL_HOST`, `INSTANCE_MAIL_USERNAME`, `INSTANCE_MAIL_PASSWORD` and `INSTANCE_MAIL_FROM`; `INSTANCE_MAIL_PORT` and `INSTANCE_MAIL_TLS` keep `config`'s defaults, with their descriptions saying so;
     - health check `/readyz`; HTTP public networking; a volume at `/data`.
   - **Why the secret sits on the migrator.** It is generated once, on the migrator, and the instance references it.
     - On the template deploy the reference starts the migrator before the instance, at best: what Railway counts as "finished" for a service that exits is not documented (decision 13 observes it). Readiness is the guarantee (decision 5).
     - The reverse reference would make the migrator wait for an instance whose health check waits for the migrator.
     - A rotation's first step sets the instance's own value, which replaces the reference (README, decision 14).
     - dw:209's "not shared" holds from the first rotation on.
   - **Cost:** until the first rotation, a change to the migrator's secret changes the instance's too. The README says never to change the migrator's first, which is already the rotation's order.

5. **The migrator is ordered by readiness, not by Railway.** On a later push the two services deploy independently (fact 4). The instance stays not ready (`schema_behind`) until the migrator records the version (`server/storage/lifetime/lifetime.go:134-141`). The health check's default 300 s covers a first migration. With the volume, Railway stops the old deployment before starting the new one (RW volumes/reference), so every redeploy has a gap, and a migration that fails leaves the instance not ready until a fixed migrator runs. The guide says so.
   - **Cost:** a deploy that carries a migration is down for the migration's length.

6. **The listen address is the image's, not `config`'s.**
   - The image sets `ENV INSTANCE_ADDR=:8080`, all addresses, IPv4 and IPv6, and `EXPOSE 8080`. The template sets `PORT=8080`, so Railway's routing and health check use the same port.
   - `config` reads no `PORT`, and its default stays loopback for a local run.
   - **Cost:** an operator who changes one of the two must change the other; the guide says so.

7. **One Dockerfile, at the root, built from `server/` and `pack/`.**
   - **The builder:** `golang:1.26.8-trixie@sha256:f9ba8b46015c33f916fbd7120a2a105dd4b8e77d739ec0642a659ac4f4efae24`, the Stack's toolchain (spine:290). It runs:
     - `GOTOOLCHAIN=local`, `CGO_ENABLED=0`, `GOFLAGS=-mod=readonly`;
     - `go mod download` then `go mod verify`;
     - `go build -trimpath` for `./cmd/instance` and `./cmd/migrate`;
     - `diff -r` of `pack/` against `server/adapters/pack/pack/`, the same rule `TestTheEmbeddedPackIsCurrent` holds (`server/adapters/pack/embed_test.go:11-13`), so an image never embeds a stale pack (dw:287);
     - `ARG EGRESS_PLANT`, declared just before the `go build` step and empty by default, passed as `-tags "$EGRESS_PLANT"` (decision 10). Not `TAGS`: Railway passes service variables as build arguments, and a generic name could collide.
   - **The runtime:** `gcr.io/distroless/static-debian13:nonroot@sha256:e2e927ec666bae08560abb3c55d0659eceabb657f56b6782ab500a9fc7f555e3`, holding `/instance` and `/migrate`. `CMD ["/instance"]` and no `ENTRYPOINT`, so Railway's start command `/migrate` replaces the command whole.
   - **What the Dockerfile may not hold:** a `--mount=type=cache` line (RW builds/dockerfiles: its id must name the service, which a template creates new), and a `RUN` that fetches anything but Go modules.
   - **The web copy is not rebuilt in the image.** CI's `web` job holds it current, and Railway deploys a commit CI passed once the operator's protection is on (decision 12). Building it would put Node and `npm` in the image for a copy CI already checks (dw:315).
   - **`.dockerignore`** sends `server/` and `pack/` only (the `diff` needs `pack/`).
   - **The toolchain.** `server/go.mod` gains `toolchain go1.26.8`, so setup-go in CI and the image build use the Stack's toolchain (spine:290). It touches no package.
   - **Cost:** a commit that changes `web/` without rebuilding the copy deploys the old console until CI goes red; protection stops that commit from merging.

8. **Postgres 18 in CI, by digest.** The `test`, `schema` and `isolation` jobs move from `postgres:17` to `postgres:18.6-trixie@sha256:6737476511d43c91c7cee9aa027b5d30458b7ed0f3af663ff8715c14ce4355b6`. The deploy job uses the same image, and the README's prerequisite says 18.
   - This closes dw:210, dw:237 and dw:271: both gates and `TestTheRowHashIsPinned` (`server/storage/isolationgate/logs_test.go:671`) run on 18, the version every deploy runs.
   - `workflow_test.go` gains `TestEveryPostgresImageIsPinned`: every `image:` line, and the deploy check's constant, name that one reference.
   - If `TestTheRowHashIsPinned` goes red on 18, stop: it says every deployed chain hashes differently from the tested one, which is a finding, not a pin to refresh. Record it and escalate.
   - **Cost:** a developer on a local Postgres 17 passes tests that CI then runs on 18.

9. **The egress policy blocks everything but the database, and records what was tried.**
   - **The network.** The deploy check creates a Docker network with `--internal --subnet <a /24 the check names>`; an internal network has "no default route" (https://docs.docker.com/reference/cli/docker/network/create/). On it run Postgres, a recorder (`deploysmoke watch`), the migrator, the instance, and a client (`deploysmoke probe`), each with `--ip`.
   - **The recorder's and probe's image.** `run` cross-builds itself once (`CGO_ENABLED=0 GOOS=linux GOARCH=<Docker's architecture>`, `-o` into a temporary directory) and runs `watch` and `probe` by bind-mounting that binary into the same pinned `distroless/static-debian13:nonroot` reference the Dockerfile uses, held as a constant in `deploysmoke`.
   - **Name resolution.** The migrator and the instance each resolve Postgres's name from `--add-host`. Every other name goes to the recorder, through a bind-mounted `/etc/resolv.conf` naming only the recorder's address. Go's resolver reads both files. So the migrator's egress is recorded too.
   - **The recorder.** It answers an A query with its own IPv4 address and an AAAA query with no answer (NODATA), and logs every query's name. It accepts and logs TCP on 80 and 443. Its listen addresses are flags, so its test binds `127.0.0.1:0`. The DNS parser is hand-written on the standard library, and no module is added. Go's resolver never compresses a query but adds an EDNS0 record to each one, so the parser reads one question and ignores the additional section. Replies set QR, AA and RA, copy RD, and echo the ID and the question; without AA or RA, Go reads an empty answer as a lame referral. Names are logged lower-cased, without the trailing dot.
   - **The verdict** reduces the log to the set of distinct names and the set of connections, since a lookup makes two queries and the request plant fires on every poll. Release: both sets empty. Planted: the names are exactly the three plants, and every connection came from the instance's address. Any other entry is red, and the line names it. The verdict does not read the supplier list, so it holds while that list is empty, and an allow-listed host (the model vendor, the relay) is refused here too. A blank instance calls none of them unasked.
   - The network is inspected after creation, and the check refuses to run unless `Internal` is true.
   - **If the planted run shows no names,** the resolver route failed. Stop and record it; do not switch to `--dns`, whose forwarding on an internal network is not to be relied on.
   - **Cost:** an instance that dials an IP address with no name is not logged by name. It is still blocked by the network.

10. **The plants are a build tag on `cmd/instance`.**
    - **The two files.** `plant.go` (`//go:build !egressplant`) returns a set of no-op hooks. `plant_egress.go` (`//go:build egressplant`) returns three:
      - at start, a dial to `start.plant.supplier.test:443`;
      - per request, a dial to `request.plant.supplier.test:443`, wrapping the root handler;
      - on the maintenance loop's tick, a dial to `schedule.plant.supplier.test:443`.
    - **Each dial** is bounded at two seconds under the context its hook is given, logs nothing and ignores its error.
    - **The hooks in `main.go`, pinned.**
      - Start: called in `run` after the server starts serving, under `run`'s context.
      - Request: `srv := newServer(hooks.Request(root), log)`. The planted wrapper dials with `r.Context()` bounded at two seconds, then calls `next.ServeHTTP(w, r)` with the same `r`, never `r.WithContext`, so `transport.AccessLog` keeps the route pattern (Story 2.8's trap). The no-op `Request` returns `root` itself, so the release chain is today's.
      - Schedule: through `run`'s existing `after` argument to `maintain`, as `func(c context.Context) { record(c); hooks.Tick(loop) }`, dialling under `loop`, which stops with the instance.
    - **The deploy check builds two images.** The release image builds with no build argument. The planted image builds with `--build-arg EGRESS_PLANT=egressplant` (decision 7).
    - **What each image must show:**
      - the release image's run records nothing;
      - the planted image's run records exactly the three names;
      - each name is asserted on its own.
    - **The release binary is checked by bytes:** `/instance`, copied out of the release image, contains no `plant.supplier.test`.
    - **CI also vets the plant:** `go vet -tags egressplant ./cmd/instance` runs, so the tagged file is checked too.
    - The seam check reads both files (fact 15). Neither holds a vendor host, reads the environment, or calls `context.Background`.
    - **AC 7's source scan.** A test in `cmd/deploysmoke` finds none of `licence token`, `license token`, `seat report`, `seat count` or `conformance upload` in any non-test Go file under `server/`, with a plant. The phrases live only in the `_test.go` file, so the scan cannot find its own list.
    - **Cost:** the product carries three hook calls that do nothing in a release.

11. **Two small server changes the deploy needs.**
    - **The migrator's `login_refused`** (dw:222). `storage/roles` gains `LoginRefused(err error) bool`, true when the error's SQLSTATE (read by the existing `code`, `server/storage/roles/roles.go:178`) is `28P01` or `28000` (`:154-155`); `Connect`'s inline match (`:170`) calls it, so the two cannot diverge. `storage/migrate`, which already imports `roles` (`server/storage/migrate/migrate.go:56`), returns `ErrLoginRefused` when the first connection fails that way. `cmd/migrate` maps it to `login_refused`. A wrong superuser password on Railway then reads as itself in the migrator's log.
    - **The lock's keepalives** (dw:182). After `take` gets its connection and before it asks for the lock, the session runs one statement: `SELECT set_config('tcp_keepalives_idle','30',false), set_config('tcp_keepalives_interval','10',false), set_config('tcp_keepalives_count','3',false)`. These settings need no grant. A partitioned instance's lock is then released within about a minute, not two hours. A failure is `ErrDatabaseUnreachable`, and the connection is discarded, as the lock query's failure is.
    - **Cost:** none found. Over a Unix socket the settings read 0, which Postgres documents; the tests use TCP.

12. **The skip-directive gap closes by branch protection, which the setup guide walks** (Story 1.6's Ruling 2, 1-6:798 in the archive; the gap as owed, 1-6:755).
    - **Where the gap is.** An un-ejected service never autodeploys (fact 1), so the gap opens only after eject.
    - **The steps, in the setup guide's order:**
      1. eject both services to the operator's own GitHub;
      2. switch on Railway's wait-for-CI on both;
      3. protect the default branch with a ruleset: a pull request required, the `build gate` check required, branches up to date before merging, and no bypass actor. Do not switch on a merge queue.
    - **Why that closes it.** With all three, every code commit on the default branch has a tree CI passed on its pull request, whatever its message says. A push run that a `[skip ci]` message skips then deploys a tree CI already ran.
    - **Epic 3's App.** The instance's GitHub App commits `content/` straight to the default branch (epics:797). Its story adds the App to the ruleset's bypass list. A ruleset bypass has no path scope; the path limit is CI's refusal of an App push that touches anything outside `content/` (epics:782), and a commit touching only `content/` does not rebuild (epics:784). That check runs after the push, and a skip directive in the App's own commit message would skip it, so that story also keeps any skip directive out of publish's commit message, and says what gap remains.
    - **Railway's documented cases.** Wait-for-CI documents skipped, neutral, failed and unfinished runs, not cancelled ones (1-6:755). A cancelled run on the default branch's head never finished; the commit's tree passed on its pull request, so at worst a deploy waits, which the guide says.
    - **Rejected: a build step that queries the commit's `conformance` status.** It needs a GitHub token in the build for a private fork and a network call at build time. It also needs a switch to build without it, and that switch would reopen the gap.
    - **Rejected: the workflow deploys with a Railway token.** It puts a secret in CI, and `TestTheWorkflowNamesNoSecret` would have to narrow.
    - **Cost:** it rests on the operator's repository settings, which nothing in CI can read without a token. Story 11.4's walk verifies them.

13. **The owner builds and deploys a test template at Group F, never published, never ejected.**
    - **Building it.** The owner builds the template in their own Railway workspace from the guide's table, sourcing this private repository, and deploys it once.
    - **What the deploy shows:**
      - the generated domain serves the console's sign-in;
      - the migrator ends `Completed` after `migrated version=4`;
      - the instance is ready;
      - Postgres has no TCP proxy;
      - the deploy prompted only for the guide's variables.
    - **What it settles that Railway's documentation does not:**
      - whether the Postgres service's image field takes a digest;
      - whether `RAILWAY_PUBLIC_DOMAIN` is set on the first deploy. If it is empty, the operator sets `INSTANCE_CONSOLE_ORIGIN` by hand once, AC 2's "no other manual step" is recorded as not met, and the owner rules then;
      - whether the start command replaces `CMD`. Neither binary reads its arguments, so `/migrate /instance` would still run the migrator;
      - what Railway counts as "finished" for the migrator: the instance's start time against the migrator's `Completed`;
      - that Postgres's volume holds the data, so a redeploy keeps the recorded schema version.
    - Each answer goes into the guide.
    - **No eject from this repository.** An eject would mirror this repository's history into another one, which Story 1.8's Ruling 1 keeps in one place. Eject is shown in Story 2.10 from the public repository.
    - **Cost:** AC 2 is shown on Railway only by an owner-run step. The CI deploy check shows everything else.

14. **The README and the guide.**
    - **The README gains a "Deploy" section.** It points to the guide. It also gets Postgres 18, and one sentence before the rotation: on Railway the template sets the instance's secret as a reference to the migrator's, and step 1 replaces it with a value of the instance's own.
    - **The guide holds:**
      - the template, per service (decision 4);
      - the first steps (decision 12);
      - what Railway reports to a template author, against §7.1's list;
      - the update rule and its two citations (AC 8);
      - the console's move to `console.` (decision 3);
      - the `PORT` pair (decision 6);
      - the volume, which nothing writes yet.
    - **Its copy** names no other business, no vendor's commercial terms beyond Railway's documented ones, and no approval word ("compliant", "safe", "certified", a percentage: spine:284). Railway's "15%" kickback rate is not quoted. The guide says the supplier receives the template-author share Railway pays, and links Railway's page.
    - **Cost:** none found.

15. **The new CI job, `deploy`.**
    - **Its shape.** `ubuntu-latest`, `timeout-minutes: 20`. Its steps are checkout, setup-go from `server/go.mod`, `go vet -tags egressplant ./cmd/instance`, then `go run ./cmd/deploysmoke run ..` from `server/`.
    - **What `run` does:**
      - removes any objects a previous run left, found by a label key every object it creates carries;
      - builds both images with `docker build`, and cross-builds itself (decision 9);
      - runs the release image, then the planted image, each on a fresh internal network with a fresh Postgres and a fresh password, which goes in by `-e` and is never printed;
      - waits for Postgres with `pg_isready -h 127.0.0.1` inside its container, over TCP so the initialisation server does not count, bounded at 60 s;
      - runs the migrator in the foreground and takes its exit status and output;
      - on any failure, prints the last lines of each container's log itself, since the workflow allows no step-level `if:`;
      - removes everything it created. `main` is `os.Exit(realMain())`, so cleanup runs.
    - **It prints and exits:**
      - one line per step, and the verdict `deploy check passed: migrated, ready, console served, nothing reached outside; planted calls caught: 3 of 3`;
      - exit 1 on any failure, naming it, a network that is not internal among them; exit 2 when it cannot run (no Docker, a usage error).
    - **The instance's variables in the check:** `INSTANCE_DATABASE_URL` to Postgres's name with `sslmode=require`, a generated `INSTANCE_SECRET` (the migrator's too), `INSTANCE_VENDOR_API_KEY=placeholder`, `INSTANCE_CONSOLE_ORIGIN=https://console.smoke.test`, `INSTANCE_OPERATOR_EMAIL` and `INSTANCE_MAIL_FROM` at `smoke.test`, and `INSTANCE_MAIL_HOST=relay.smoke.test`. No mail is sent, since no code is asked for.
    - **What the check shows against each image:**
      - the migrator exits 0 having logged `migrated`;
      - `/readyz` is 200 within 120 s;
      - `GET /` with the console's host answers 200 with HTML;
      - `GET /v1/console/state` answers `enrolled` false;
      - the recorder's log is empty (release) or exactly the three plants (planted).
    - **Its costs** are fact 14's five. Its `checkingLines` entry pins the `go vet` line and the `go run` line.
    - **Cost:** about five minutes of runner time a push.

### The tests

| Package | Test | Holds |
|---|---|---|
| `cmd/deploysmoke` | `TestTheGuideMatchesConfig` | decision 2's four rules, read from `docs/setup-guide.md` and `config`; one plant per rule fails, each caught by its own rule only: an extra variable that is not `PORT` (rule 1; a name neither `PG*` nor holding a credentialed value), a required variable missing (rule 2), `PGHOST` on the migrator (rule 3, and rule 1 skips refused names), `INSTANCE_MAIL_PASSWORD = ${{Postgres.PGPASSWORD}}` on the instance (rule 4) |
| `cmd/deploysmoke` | `TestEveryImageIsPinned` | every `FROM` in the Dockerfile, and every image reference in `deploysmoke`'s non-test source, ends `@sha256:` and 64 hex digits, and the recorder's image is the Dockerfile's runtime; no `--mount=type=cache`; no `ENTRYPOINT`; a plant of each fails |
| `cmd/deploysmoke` | `TestTheVerdict` | the recorder log reduced to sets: empty is green; any entry is red, naming it; the planted run needs exactly the three names; a missing or extra one is red; duplicated lines are one entry; a connection from an address other than the instance's is red |
| `cmd/deploysmoke` | `TestTheRecorderAnswersAndLogs` | `watch`, in process on `127.0.0.1:0`, queried through `net.Resolver{PreferGo: true}` dialling it: the lookup returns the recorder's address, the AAAA query gets no answer and no error, both names are logged in their logged form, and a TCP connect is logged |
| `cmd/deploysmoke` | `TestNothingReportsToTheSupplier` | AC 7's source scan, with a planted file |
| `cmd/deploysmoke` | `TestTheReleaseBinaryHasNoPlant` | the byte check's function on a planted and a clean byte slice |
| `cmd/requiredchecks` | `TestEveryPostgresImageIsPinned` | decision 8, with a plant of `postgres:17` |
| `cmd/requiredchecks` | existing tests | the `deploy` job in `needs:`, the TSV, `checkingLines`, `timeouts` |
| `cmd/migrate` | `TestARefusedLoginIsNamed` | a subprocess run of `main` with a superuser URL naming a role that does not exist exits 1 and logs `migration failed reason=login_refused`, asserted by the reason word only (CI's password authentication answers `28P01`, a local trust setup `28000`). No exit-0 run here: `main` hard-codes the production role prefix (`server/cmd/migrate/main.go:41-46`), which would create cluster-wide roles outside `dbtest.RolePrefix`'s cleanup. The deploy check runs the built migrator to exit 0 (closes dw:226) |
| `storage/roles` | `TestLoginRefusedMatchesBothCodes` | `*pgconn.PgError` values with `28P01` and with `28000`, wrapped by `fmt.Errorf("%w")`, are refused; `3D000`, `42501` and a plain error are not (pgx's `ConnectError` cannot be built in a test: its error field is unexported) |
| `storage/migrate` | `TestTheLoginRefusalIsItsOwnError` | against the scratch database: a URL naming a role that does not exist is `ErrLoginRefused`; a URL to a port nothing listens on is `ErrUnreachable` |
| `storage/lifetime` | `TestTheLockSessionSetsItsKeepalives` | over TCP, `SHOW tcp_keepalives_idle` on the held connection reads 30, and interval 10 and count 3 |
| CI `deploy` | the job | decision 15 |

## Settled by the record

Not put to the owner again.
- Railway first; the migrator is a separate one-shot service holding the only superuser URL (AD-20; dw:206).
- Postgres 18, `postgres-ssl:18` on Railway (spine:300), and Railway Postgres's public TCP proxy off (spine:216).
- One replica, enforced by the volume, with the advisory lock off Railway (AD-24).
- Modal for voice, deployed by the setup agent, not by the button (prd:187; spine:360).
- No vendor secret in CI, ever (Story 1.1b's Ruling 2).
- Development moves to a new repository (Story 1.8's Ruling 1). This story's part is the changeset, and Story 2.10 does the move.

## Earlier instructions this story does not follow

- **"Railway clones the repository into the operator's GitHub"** (epics:719; prd:187; prd:61), and "deploys into the operator's own Railway and GitHub accounts" (epics:45; prd:190). Railway has not copied a repository on deploy since March 2024 (fact 1). CS Edits 1 and 4 to 6 correct them.
- **"The template prompts for the console's eight variables; the console origin is the deploy's `console.` host"** (dw:332). Of those eight, five are prompted, two keep `config`'s defaults, and the origin is set by reference to the generated domain until the operator's domain is set (decisions 3, 4).
- **"`verify-full` cannot pass the image's `CN=localhost` certificate"** (dw:207). The reason is stale: the image's root CA signs a certificate with the private domain as a SAN, but the root lives on Postgres's volume, which no other service reads. `sslmode=require` stands.
- **"The image build runs `npm ci`, `npm run build` and `ci/copy-web.sh`, or checks the copy"** (dw:315). The check is CI's `web` job, and the image takes the committed copy (decision 7).
- **dw:209's "not shared".** Until the first rotation, the instance's secret is a reference to the migrator's (decision 4).
- **dw:276 and dw:253, a read of the deployed catalogue and the gate's diagnostics.** They stay owed. A read of the operator's deployed catalogue needs a credential the CI job does not hold. It belongs with the first conformance run against the operator's hosting (Story 11.4).

## Tasks / Subtasks

### Preconditions

- [x] **P1.** The owner has ruled on CS questions 1 to 3, and this file's status reads `ready-for-dev`.
- [x] **P2.** `git rev-parse origin/main` names this story's merge, and the seam check prints "all 19 seam assertions pass".
- [x] **P3.** A local Postgres answers for the database tests; CI runs them on 18.
- [x] **P4.** `docker info` answers. On 6 October 2026 this machine had no Docker engine. Installing one is the owner's act: ask once, with the one command. If the owner declines, do E1 to E3 before C's and D's Docker checks, verify C1, C2 and D3 from the `deploy` job's log on the story's draft pull request, and hand each Docker mutation row's push to the owner as one command (auto mode refuses pushing a deliberate plant), recording each run's identifier.

### Working rules

- Paths in anything committed are `$WT`, `$SCRATCH` and `$ARCH`.
- One commit per group, staged by name, with `git branch --show-current` in the same command. Never `git add -A`.
- Every `go build` gets `-o "$SCRATCH/…"`.
- Scans end with `; echo "exit $?"`, use `git grep -P` or `-F`, and are made to find a plant first.
- No identifier, comment or string names a business, the owner, a story, or a word denyscan forbids.
- No test value is key-shaped. Database URLs in tracked files use `localhost` or a `${VAR}` placeholder (fact 16).

### Group A — the changeset (decision 1)

- [x] **A1.** Apply CS Edits 1 to 4 and 8 in the tree, and Edits 5 to 7 in the archive in one archive commit. Run CS's eight checks, each printing its "after".
- [x] **A2.** Mark CS `APPLIED`, naming the archive commit. Add the 2.10 row to `sprint-status.yaml`. In `deferred-work.md`, re-point dw:83, :94, :101 and :102 to Story 2.10.
- [x] **A3.** Commit: "Story 2.9 group A: the deploy as Railway builds it, and publication as Story 2.10".

### Group B — the server changes (decision 11)

- [x] **B1.** `roles.LoginRefused`, `ErrLoginRefused` in `storage/migrate`, `login_refused` in `cmd/migrate`, and their two tests with the subprocess runs.
- [x] **B2.** The keepalive `SET`s in `lifetime.take`, and their test.
- [x] **B3.** `go vet ./...`, `gofmt -l .`, `go test ./...` on a scratch database, and the seam check.
- [x] **B4.** Commit: "Story 2.9 group B: the migrator names a refused login, and the lock's session keeps alive".

### Group C — the image (decisions 6, 7)

- [x] **C1.** `Dockerfile`, `.dockerignore`, and `toolchain go1.26.8` in `server/go.mod`. `docker build -t s29 .` succeeds from the root. After the toolchain line, a local Go 1.26.7 fetches go1.26.8 once on its next command; that is expected.
  - `docker run --rm s29 /migrate` exits 1 with `configuration refused`, naming `DATABASE_URL`.
  - `docker run --rm s29` exits 1, naming `INSTANCE_DATABASE_URL`.
- [x] **C2.** Break the copy: an edit to `pack/` not copied in makes the build fail at the `diff -r` step. Then restore it.
- [x] **C3.** Commit: "Story 2.9 group C: one image, both binaries, every base by digest".

### Group D — the plants and the deploy check (decisions 9, 10, 15)

- [x] **D1.** `plant.go`, `plant_egress.go` and the three hook calls in `main.go`.
  - `go vet -tags egressplant ./cmd/instance` passes.
  - The seam check passes.
- [x] **D2.** `cmd/deploysmoke`: `run`, `watch` and `probe`, and five of its six tests. `TestTheGuideMatchesConfig` comes with the guide, in F1.
- [x] **D3.** Locally, `go run ./cmd/deploysmoke run ..` prints the verdict line, then:
  - with one plant hook removed, it fails, naming that host;
  - with `--internal` dropped, it refuses to run.
  - Record which resolver route took (decision 9).
- [x] **D4.** Commit: "Story 2.9 group D: the deploy check and its three planted calls".

### Group E — CI (decisions 8, 15)

- [x] **E1.** In `ci.yml`, Postgres 18.6 by digest in `test`, `schema` and `isolation`, and the `deploy` job.
- [x] **E2.** The `deploy` row in `ci/required-checks.tsv`: "the image builds from pinned bases, migrates and becomes ready on Postgres 18 with no route out, serves the console, reaches nothing outside, and its three planted calls are caught", cited "FR-5; FR-6; SM-1; NFR-4; AD-4; AD-28".
- [x] **E3.** `workflow_test.go`: `checkingLines`, `timeouts`, `TestEveryPostgresImageIsPinned`. The requiredchecks tests pass.
- [x] **E4.** Commit: "Story 2.9 group E: the deploy job, and Postgres 18 in CI".

### Group F — the guide, the README and the owner's deploy (decisions 2, 3, 12 to 14)

- [x] **F1.** `config.Variables()`, `docs/setup-guide.md`, the README's changes, and `TestTheGuideMatchesConfig`, which passes. `config`'s own tests pass.
- [x] **F2.** Hand the owner the guide's template table and the deploy walk, one step at a time, as commands or clicks to run. The owner builds the template in their own Railway workspace, sourcing this repository, deploys it, and reports what decision 13 lists. Never eject, and never publish.
- [x] **F3.** Write the owner's answers into the guide (the digest, the first-deploy domain, the start command, what "finished" means for the migrator, the volume). If an answer contradicts a decision, record the departure.
- [x] **F4.** Commit: "Story 2.9 group F: the setup guide, the README and the deploy as seen".

### Group G — proofs and the record

- [x] **G1.** Run denyscan with `-history HEAD -exclude <base>`, the boundary gate, and the forms scan over every changed file.
- [x] **G2.** The mutation table, by a script in a scratch worktree reset to the tip.
- [x] **G3.** `deferred-work.md`:
  - close dw:182, :206 to :208, :210, :222, :226, :237, :271, :287 and :332, each with its decision;
  - close dw:209 as departed from until the first rotation (decision 4), and dw:315's image half, carrying its `_bmad-output/` half to Story 2.10;
  - close dw:160 except its supplier-domains limb, which stays the owner's;
  - mark dw:253 and dw:276 owed to Story 11.4;
  - add this story's Owed items.
- [x] **G4.** Push and record the CI run. Fill in the Dev Agent Record. Status `review`.

### Review Findings

Code review of 7 October 2026, on Fable 5.1 (claude-fable-5-1), over 89d8e13..eb4fc0b (PR #151, open at the review's start). Three layers ran in parallel, each on Fable 5.1: a reviewer of the diff alone, an edge-case hunter with the tree, and an acceptance auditor against this file and the tree. They raised 43 findings, which merge to 29. 18 are patched in four commits (the recorder's canary and the no-route count; the pins, the guide test, the image and the build context; the lock's keepalives; the guide), with a fifth for the record, 2 deferred, 9 dismissed. Under the owner's standing instruction of 5 October nothing was put as a decision: no finding touches the schedule, the spine or the epics, each patch has one right fix, and two departures from this file's decisions are recorded below as the review's own decisions. The reviewer's own checks before the layers reported: vet under both tag sets, gofmt, the full suite on a scratch database, the seam check, denyscan over the branch's ten commits, the archive forms scan over the 39 changed files and the commit messages with a plant fired first, the deploy check locally under Colima, and mutation rows 2, 6, 13 and 15 re-measured, plus an exploration that confirmed decision 9's stated cost: a dial to a bare address left no record.

- [x] [Review][Patch] **A recorder that was not recording read as a clean release.** A listener that failed stopped its loop in silence; nothing checked the recorder was still running when its log was read; `releaseVerdict` called an empty log green; the planted run uses a fresh recorder, so its control never covered the release's. The probe now ends by looking up a canary name and connecting to the recorder's port, both verdicts require that lookup and connection from the probe's address, a listener that fails logs an `error` line that reduces to red, and `deploy` inspects the recorder's state before reading its log [server/cmd/deploysmoke/watch.go:record, verdict.go:instrument, probe.go, run.go:deploy]
- [x] [Review][Patch] **A dial to a bare address, or over UDP, was unrecorded.** The internal network dropped it and no name or connection showed it; the reviewer's exploration confirmed it. The kernel counts every such packet in the namespace's `OutNoRoutes` (prototyped: TCP and UDP to an off-network address count, on-network traffic does not). A `counters` mode reads `/proc/net/snmp` and `/proc/net/snmp6` in the instance's namespace; the release must read 0, and the planted start hook also dials a TEST-NET-3 address so the planted run must read more than 0 [server/cmd/deploysmoke/counters.go, run.go:deploy, verdict.go; server/cmd/instance/plant_egress.go]
- [x] [Review][Patch] A DNS line carried no source, so a lookup by the migrator and one by the instance were one entry, and the planted verdict needed no connection at all. Lines are `dns FROM NAME` and `tcp FROM PORT`; the planted verdict requires every plant from the instance's address and at least one connection to the recorder's port [server/cmd/deploysmoke/watch.go, verdict.go:plantedVerdict]
- [x] [Review][Patch] A query the parser refused was dropped without a line. It is logged `dns FROM ?malformed`, which reduces to red [server/cmd/deploysmoke/watch.go:record]
- [x] [Review][Patch] The check's window (start, the probe's requests, two maintenance ticks) and what the instrument measures were nowhere stated; the job comment, the TSV row and the README said "reaches nothing outside". Each now says what is measured and within what window, and that the story that adds a longer schedule or a later event adds its plant [.github/workflows/ci.yml, ci/required-checks.tsv, README.md]
- [x] [Review][Patch] The guide said On Failure "restarts it until it connects"; Railway caps On Failure at ten restarts (deployments/restart-policy, read 7 October 2026). The guide states the bound, what the operator sees (`schema_behind`) and the remedy (redeploy `migrate`) [docs/setup-guide.md:The migrator]
- [x] [Review][Patch] The start-of-run sweep and the end-of-run cleanup both removed every labelled object of every run, and the fixed subnet's collision read as a product failure (exit 1). Every object now carries the run's tag as the label's value; the start sweep still clears whatever any run left, the end cleanup removes this run's only, and a network that cannot be created is `errCannotRun` (exit 2) [server/cmd/deploysmoke/run.go]
- [x] [Review][Patch] The cache-mount rule matched one option order; `--mount=target=/x,type=cache` passed. A regular expression matches `type=cache` anywhere in the mount, quoted or not, with plants for both [server/cmd/deploysmoke/pins.go]
- [x] [Review][Patch] Rule 4 was a deny-list of five Postgres variables: `${{Postgres.DATABASE_PRIVATE_URL}}`, a lower-case `${{postgres.PGPASSWORD}}` and `?password=` passed. It is an allow-list now (`RAILWAY_PRIVATE_DOMAIN` and `PGDATABASE` on the instance, nothing on the migrator but `DATABASE_URL`), case-insensitive on the service name, and refuses a `user`, `password` or `passfile` query key, with four new plants; a refused name is rule 3's alone, as in rule 1 [server/cmd/deploysmoke/guide_test.go:credentialed]
- [x] [Review][Patch] A table row whose first cell was in backticks but which did not match the three-column form was skipped in silence, so a variable the parser missed was one no rule saw; a CRLF file or a heading at byte 0 read as "no section". A loose match now stops the test naming the row, and the guide is normalised first [server/cmd/deploysmoke/guide_test.go:variableTable]
- [x] [Review][Patch] `FROM <stage>` would read as unpinned. A stage name is tracked and is pinned by its base [server/cmd/deploysmoke/pins.go]
- [x] [Review][Patch] `-tags "$EGRESS_PLANT"` compiled any tag a build argument carried. The Dockerfile refuses any value but empty or `egressplant` [Dockerfile]
- [x] [Review][Patch] The keepalives were set before the lock was asked for, so a session that lost the lock went back to the pool carrying them. They are set only on the session that holds the lock, after `locked` is true; a failure still discards the connection as `ErrDatabaseUnreachable`. **A departure from decision 11's placement, taken by the review** [server/storage/lifetime/lifetime.go:take]
- [x] [Review][Patch] `ConsoleRequired` hard-coded `"INSTANCE_CONSOLE_ORIGIN"` beside a table that named it too; one constant names both [server/config/config.go:consoleOriginVariable]
- [x] [Review][Patch] `.dockerignore` admitted `server/.env*` and the binary a bare `go build ./cmd/<name>` leaves beside its command; both are excluded by name [.dockerignore]
- [x] [Review][Patch] A recorder that failed to start was reported as "did not start" without its reason; the last lines of its stderr are printed [server/cmd/deploysmoke/run.go:deploy]
- [x] [Review][Patch] The byte check's step line read as an egress assertion; it is a check that the release was built with the plant file out, and says so [server/cmd/deploysmoke/run.go:byteCheck]
- [x] [Review][Patch] The guide did not say that `sslmode=require` makes Railway's private network the trust boundary, nor that the deploy check cannot test a verifying mode; it does [docs/setup-guide.md:Postgres]
- [x] [Review][Defer] Who refreshes the three digests (the builder's, the runtime's, Postgres's) and when is nowhere said; decision 1 kept pins to superseded builds by design [Dockerfile; server/cmd/deploysmoke/pins.go; docs/setup-guide.md] — deferred to `deferred-work.md`: a refresh is a routine change with the pin tests as its guard, and the owner decides its cadence
- [x] [Review][Defer] The egress check's window covers start, three requests and two five-second ticks: a call on a longer schedule, on a later event (first sign-in, first vendor call, first mail) or after a backoff is outside it [server/cmd/deploysmoke/run.go:deploy] — deferred to every story that adds a scheduled job or an outbound client: it adds its plant inside the window, or widens the window with it

Record items, no code: decision 4 said `INSTANCE_MAIL_PORT` and `INSTANCE_MAIL_TLS` sit in the template "with their descriptions saying so"; the guide omits them and says they keep their defaults, the same behaviour, recorded here as a departure. Dev decision 12's scratch branch `deploy-test-2-9` is still pushed, at d44d865; its deletion is the owner's, once the test project is removed, and is now in "Owed to later stories". Decision 15 says `main` is `os.Exit(realMain())`; it is `os.Exit(cli(...))`. Decision 13 expected `migrated version=4`; the real log form is the migration file's name.

Dismissed (9): the keepalive test on a Unix-socket URL (`dbtest.BaseURL` refuses any query key but `sslmode`); a `set_config` failure read as unreachable (Postgres never refuses a USERSET setting; a pooler in the lock's path is already forbidden by dw:182); `hooks.Start` blocking the main goroutine and `Tick` dialling under `loop` not `steps` (planted build only; decision 10 pins `loop`); the nonroot image against a root-owned volume (owed to Story 8.5 already); the phrase scan proving vocabulary not behaviour (this file names the egress run as AC 7's proof); the plants' clean tables drifting from the guide (the plants self-test the rules; the real guide is checked directly); decision 15's "last lines of each container's log" holding only inside `deploy` (precise enough: no container runs before it); a `\`-continued `FROM` (not in this Dockerfile, which is the one the test reads).

**Decisions taken by the review** (the owner's standing instruction; each can be overturned):

1. **The keepalives are set after the lock, not before** (departs from decision 11). Options: keep the placement and `discard` the unlocked session, costing a connection per lost race; or set the keepalives only on the session that wins. Chosen: after the lock, since the only session that needs them is the one that holds it, and the pooled sessions stay as Postgres gave them.
2. **The start plant dials a fourth address, a bare one.** Options: a fourth hook (which changes `main.go` and the three-hook narrative of AC 6); a bare address in an existing hook. Chosen: the start hook also dials `203.0.113.9:443` (TEST-NET-3, never routed). AC 6's three named calls stand; the verdict line still says "3 of 3"; the bare-address control is reported on its own step line.
3. **The no-route count is read from the instance's namespace, not from the containers' byte counters.** Options: `docker stats` or `/proc/net/dev` totals (which include the database and recorder traffic, so no clean zero exists); redirecting every address to the recorder (impossible on an internal network, which has no default route); the kernel's `OutNoRoutes`, which is exactly the packets the missing route refused. Chosen: `OutNoRoutes`, over IPv4 and IPv6, read by a sidecar sharing the instance's network namespace.
4. **The recorder's proof is a canary in every run, not a liveness probe alone.** Options: inspect the recorder's state only; have the probe exercise the recorder's two paths at the end of its run. Chosen: both, since a running recorder with a dead loop would pass the first.

## Guards made to fail on purpose — the mutation table

The rules are 2.6's: **(a)** mutates the product, and exactly the named tests go red; **(b)** keeps the mutation and neuters each named guard with a constant-false condition, and the run goes green. A mutation that does not compile is not a row (memory: mutation instruments lie). Rows 1 to 5 and 10d run the deploy check, which needs Docker; their "test" is the check's exit status and the line it names. Row 17 needs Docker too. Where no local Docker engine exists, those rows run in CI on a scratch branch, one push per row, each handed to the owner as one command (P4), and the run identifiers are recorded.

| # | (a) Mutation | Expected red | (b) Neutering |
|---|---|---|---|
| 1 | `plant.go`'s start hook dials `start.plant.supplier.test` (the release makes a call; removing the tag instead would not compile, two declarations) | the deploy check's release run, and its byte check | the recorder-empty assertion and the byte check |
| 2 | the start plant removed | the deploy check's planted run, naming `start.plant…` | its three-names assertion |
| 3 | the request plant removed | the same, naming `request.plant…` | the same |
| 4 | the schedule plant removed | the same, naming `schedule.plant…` | the same |
| 5 | the network created without `--internal` | the check's refusal to run | its `Internal` assertion |
| 6 | the verdict ignores a logged name | `TestTheVerdict` | its red-on-any-line case |
| 7 | the guide gives the migrator `PGHOST` | `TestTheGuideMatchesConfig` | rule 3 |
| 8 | the guide gives the instance `INSTANCE_MAIL_PASSWORD = ${{Postgres.PGPASSWORD}}` | `TestTheGuideMatchesConfig` | rule 4 |
| 9 | a Dockerfile `FROM` loses its digest | `TestEveryImageIsPinned` | its digest rule |
| 10 | a Dockerfile `RUN --mount=type=cache` | `TestEveryImageIsPinned` | its cache rule |
| 10a | the guide gives the instance an extra variable that `config` does not read | `TestTheGuideMatchesConfig` | rule 1 |
| 10b | the guide drops `INSTANCE_MAIL_FROM` | `TestTheGuideMatchesConfig` | rule 2 |
| 10c | a Dockerfile `ENTRYPOINT ["/instance"]` | `TestEveryImageIsPinned` | its entrypoint rule |
| 10d | the image's `ENV INSTANCE_ADDR` removed (the instance listens on loopback) | the deploy check, naming readiness | exploration, no (b): the readiness wait and both console probes need the same listener |
| 11 | CI's `test` job back to `postgres:17` | `TestEveryPostgresImageIsPinned` | its comparison |
| 12 | the `deploy` job dropped from `needs:` | `TestEveryJobIsARequiredCheck` | exploration, no (b): it is Story 1.6's guard |
| 13 | the migrator maps a refused login to `failed` | `TestARefusedLoginIsNamed` | its reason assertion |
| 14 | `28000` not matched in `roles.LoginRefused` | `TestLoginRefusedMatchesBothCodes` | its `28000` case |
| 15 | the keepalive `SET`s dropped | `TestTheLockSessionSetsItsKeepalives` | its three assertions |
| 16 | a non-test file under `server/` says "seat report" | `TestNothingReportsToTheSupplier` | its tree assertion |
| 17 | the image's `diff -r` step removed, and `pack/` edited without a copy | the image build | exploration: the build is the guard |

Rows 18 to 34 are the code review's (7 October 2026), one per guard it added. Rows 18 to 30 run without Docker; 31 to 33 run the deploy check; 34 is an exploration.

| # | (a) Mutation | Expected red | (b) Neutering |
|---|---|---|---|
| 18 | `releaseVerdict` no longer requires the canary lookup | `TestTheVerdict` | its three canary-lookup cases |
| 19 | `reduce` drops `error` lines | `TestTheVerdict`, `TestAListenerThatStopsIsLogged` | the two stopped-listener cases and the reduce count |
| 20 | a malformed query is dropped without a line | `TestTheRecorderAnswersAndLogs` | its `?malformed` want |
| 21 | a listener's error is not logged | `TestAListenerThatStopsIsLogged` | its two wants and the count |
| 22 | `noRoutes` reads `OutDiscards`' column | `TestTheCounters` | its four `noRoutes` assertions |
| 23 | the planted verdict accepts a zero no-route count | `TestTheVerdict` | its zero-count assertion |
| 24 | the release verdict ignores the no-route count | `TestTheVerdict` | its count assertion |
| 25 | the cache-mount rule back to one option order | `TestEveryImageIsPinned` | its type-last and type-quoted plants |
| 26 | rule 4 no longer reads a credential query key | `TestTheGuideMatchesConfig` | its query-key plant |
| 27 | the Postgres reference match case-sensitive again | `TestTheGuideMatchesConfig` | its lower-case plant |
| 28 | the keepalives after the lock dropped (row 15 on the patched tree) | `TestTheLockSessionSetsItsKeepalives` | its three assertions |
| 29 | a `FROM` naming a stage checked as an image | `TestEveryImageIsPinned` | its stage plant |
| 30 | the planted verdict needs no connection | `TestTheVerdict` | its no-connection plant |
| 31 | the bare-address dial removed from the start plant | the deploy check, "bare-address dial was not counted" | the planted verdict's no-route assertion |
| 32 | the probe's canary lookup and connection removed | the deploy check, "canary lookup was not recorded" on the release run | the instrument's two canary assertions |
| 33 | the recorder stopped before its log is read | the deploy check, "the recorder is not running" | the running check |
| 34 | the planted image built with `EGRESS_PLANT=other` | the image build | exploration: the build is the guard |

## Dev Notes

### Traps

- **Secret-shaped URLs.** denyscan flags `postgres://user:pass@<host>` unless the password is a placeholder or the host is local (fact 16). Railway's `${{…}}` form in the guide is flagged too: write the migrator's reference as `${{Postgres.DATABASE_URL}}`, which holds no `@`. Build the deploy check's URLs at run time from a generated password, never as a literal.
- **Key-shaped text.** The placeholder model key in the deploy check is the word `placeholder`. Nothing that looks like a vendor key goes in a tracked file (memory: story files trip the secret scan).
- **Postgres's TLS key.** The official image refuses a key that is readable by group or world and not owned by `postgres` or root. Generate the key and certificate in Go, mount them read-only, and have the container's command copy them into place with `chown postgres` and `chmod 600` before `exec docker-entrypoint.sh postgres -c ssl=on …`.
- **An internal network publishes no port to the runner.** Run the probe as a container on the network. The instance's console host goes in the `Host` header; nothing needs TLS inside the network.
- **The maintenance tick is five seconds.** Wait at least two ticks after ready before reading the recorder for the schedule plant.
- **`go build` without `-o` leaves a binary** that `git add` would stage, and the boundary gate goes red (memory).
- **zsh does not split a list.** Use arrays, and make every scan find a plant first (memory).
- **The seam check reads the tagged file.** It has no `context.Background`, no vendor host, no environment read and no route (fact 15).
- **The logger drops unknown keys and messages.** The plants log nothing. Any new instance or migrator log line goes on both of `logger.go`'s lists.

### Testing standards

- Every absence test has a planted control.
- Pins are literals.
- A test that reads a file fails when the file is missing.
- Database tests take `dbtest.RolePrefix`.
- The deploy check's own unit tests need no Docker; the job is the end-to-end proof.

### References

- [Source: epics.md:709-727; :1942; :45] Story 2.9, Story 11.3, FR-5.
- [Source: ARCHITECTURE-SPINE.md:100, :167-169, :180, :210, :216, :222, :240, :252, :264, :290, :300, :360] AD-4, AD-13, AD-15, AD-19, AD-20, AD-21, AD-24, AD-26, AD-28, the Stack, the environments.
- [Source: prd:61, :187-203, :1017, :1027, :1036, :1046-1051, :1161] UJ-1, §4.2, D-14, D-15, NFR-4, §7.1, SM-1.
- [Source: deferred-work.md:83, :94, :101, :102, :160, :182, :206-210, :222, :226, :237, :253, :271, :276, :287, :315, :332].
- [Source: 1-8-the-boundary-gate.md:984; 1-7-…md:555, :719] the rulings that publication carries.
- Railway: templates/deploy, templates/create, templates/updates, templates/metrics, templates/kickbacks, config-as-code, infrastructure-as-code, cli/domain, networking/domains/working-with-domains, networking/private-networking/how-it-works, volumes/reference, templates/best-practices, deployments/healthchecks, deployments/pre-deploy-command, deployments/deployment-actions, deployments/github-autodeploys, builds/dockerfiles, databases/postgresql (all under https://docs.railway.com/, read 6 October 2026).

## Owed to later stories

- **Story 2.10 (CS Edit 2).**
  - The move to the new repository.
  - The legal tags (673 lines in 90 files on 6 October 2026, across the server, iOS, Android, `tts/`, `docs/` and `_bmad-output/`), or the owner's re-ruling.
  - The bindings for a fork.
  - The boundary gate on push ranges.
  - Publishing under the supplier's account, and the README button.
  - Eject and the update rule, shown by a deploy from an account that is not a contributor.
  - Whether the new repository carries `_bmad-output/`. If it does not, `server/core/theme_test.go:16` and Android's parity tests need the UX contract's new home (dw:315).
  - Eject per service: whether ejecting the second service reuses the repository the first one created. Decision 13 forbids any eject here, so the guide's first step is first walked in 2.10.
- **Story 8.5.** The volume at `/data` is root-owned and the image runs as `nonroot`. Its first writer sets `RAILWAY_RUN_UID=0` in the guide, or runs the image as root, and says which.
- **Story 11.3.** The walk follows the setup guide, from eject on (CS Edit 3). At the domain step, the console moves to `console.` and the operator registers a new passkey.
- **Story 11.4.** The deployed catalogue's read (dw:276) and the gate's diagnostics (dw:253). The walk verifies the branch protection decision 12 rests on.
- **The Epic 3 story that adds the instance's GitHub App.** It adds the App to the default branch ruleset's bypass list, which has no path scope, keeps any skip directive out of publish's commit message, and the setup guide says so (decision 12).
- **Story 3.3.** The build identity is compiled into the image by the same Dockerfile.
- **The owner.** The supplier's domains (dw:160). The deploy check holds without them, and `config`'s refusal waits for them.

## Dev Agent Record

### Agent Model Used

Opus 5.5 (claude-opus-5-5), in a session of its own (the owner's standing instruction of 5 October 2026). The code review ran in another, on Fable 5.1 (claude-fable-5-1), 7 October 2026, on the branch `story/2-9-code-review` from the development PR's tip eb4fc0b; its three review layers ran on Fable 5.1 too.

### Debug Log References

- PR #151's first CI run, at 46b4eed: the deploy check passed in runs 37432027424 (push) and 37432034490 (pull request), with every step line, the verdict and "planted calls caught: 3 of 3". `go test -race` and the schema and isolation gates passed on Postgres 18.6, so `TestTheRowHashIsPinned`'s golden vector holds on 18 (decision 8's stop condition did not arise).
- Locally, Colima's Docker 29.5.2 on arm64, which the owner installed at P4: C1, C2 and D3 as recorded below, and mutation rows 1 to 5, 10d and 17.
- **The code review (7 October 2026).** Before the layers: the full suite on a scratch database (32 packages), the seam check, denyscan over the branch's ten commits, the forms scan, the deploy check locally (46 s, 3 of 3), rows 2, 6, 13 and 15 re-measured, and the exploration that confirmed decision 9's cost. After the patches: vet under both tag sets, gofmt, the full suite again (32 packages), the seam check, denyscan over the tree and over the review's commits, the forms scan over the 24 changed files with a plant fired first, the boundary gate (0 unallowed hits, 174 seed rows, self-test passed), and the deploy check locally (1 min 49 s: the canary recorded in both runs, the release's no-route count 0, the planted run's 1). The `OutNoRoutes` prototype: on an internal network a TCP dial to an off-network address read 1, a UDP send 2, and an on-network dial left it unchanged.

### Completion Notes List

**Preconditions.** P1: the owner's read of 6 October approved questions 1 to 3. P2: origin/main was 89d8e13 (#150 merged, so the branch is from main), and the seam check printed "all 19 seam assertions pass". P3: a local Postgres 17 answered for the database tests; CI ran them on 18.6. P4: no Docker engine at the start; the owner ran the one command (Colima), so C, D and the Docker rows ran locally, not in CI.

**Group A.** CS Edits 1 to 4 and 8 in the tree, Edits 5 to 7 in the archive's commit a5f24d6 (pushed), with the PRD's `updated` line. All eight checks printed their "after" (0, 1, 1, 0, 0, 0, 1, 1). CS marked APPLIED; 2.10's row added; dw:83, :94, :101 and :102 re-pointed to Story 2.10. Auto mode did not refuse the planning-document writes.

**Group B.** `roles.LoginRefused` is the one match, and `Connect` calls it; `migrate.ErrLoginRefused` and `login_refused`; the lock's session sets its keepalives. Tests: `TestLoginRefusedMatchesBothCodes`, `TestTheLoginRefusalIsItsOwnError`, `TestARefusedLoginIsNamed`, `TestTheLockSessionSetsItsKeepalives`. The full suite passed locally on a scratch database with two skips, the two password-authentication tests a trust server cannot run; CI ran them.

**Group C.** C1: `docker build -t s29 .` succeeded; `docker run --rm s29 /migrate` exited 1 with `configuration refused`, naming `DATABASE_URL`; `docker run --rm s29` exited 1, naming `INSTANCE_DATABASE_URL`. C2: a byte appended to `pack/routing.json` failed the build at `RUN diff -r`, naming the file; restored.

**Group D.** D1: `go vet -tags egressplant ./cmd/instance` and the seam check pass. D3, locally: "deploy check passed: migrated, ready, console served, nothing reached outside; planted calls caught: 3 of 3". With each plant removed, it fails naming that host (rows 2 to 4); with `--internal` dropped, it refuses to run (row 5). **The resolver route took:** the planted run caught all three names through the bind-mounted `resolv.conf`, locally and in CI, so decision 9's fallback was not needed.

**Group E.** Postgres 18.6 by digest in three jobs; the `deploy` job and row; `checkingLines`, `timeouts`, `TestEveryPostgresImageIsPinned`. actionlint 1.7.12 passed on the workflow.

**Group F.** F1: `config.Variables()` and its test, `docs/setup-guide.md`, the README, `TestTheGuideMatchesConfig`. F2 and F3, on 7 October 2026: the owner asked for the test template to be built and deployed through the browser, and gave each step that was theirs (installing Railway's GitHub app on this one repository; deleting an empty project of their own that the trial's resource limit needed). The agent built the template in the composer from the guide's tables. It is private and unpublished, and nothing was ejected. The agent deployed it once into a new project, with placeholders for the six prompted values, as the owner chose. **What Railway showed, recorded in the guide's "As seen on a test deploy":**
- the deploy prompted for exactly the guide's six;
- the image field took the digest;
- `RAILWAY_PUBLIC_DOMAIN` was set on the first deploy, and the generated domain served the console's sign-in page (`/readyz` ready, `enrolled` false), so AC 2 holds on Railway with no manual step;
- the start command replaced `CMD`, and the migrator logged `migrated version=0004…` on its first attempt and ended `Completed`;
- the instance stayed `Queued` until then;
- Postgres was unexposed;
- a Postgres redeploy kept the schema version, and the instance stayed ready.

No answer contradicts a decision, so no departure is recorded.

**Group G.** G1: `denyscan -history HEAD -exclude 89d8e13` found none in the branch's commits, and denyscan over the tree none. The boundary gate reported 0 unallowed hits, with 174 seed rows, 28 one-token lengths and its self-test passing. The forms scan (`git grep -i -I -P -f` with a scratch copy of the archive's forms file) found nothing in the 39 changed files or in the commit messages, and was first shown to fire on a planted line. G3: as listed in `deferred-work.md` under each line and in "Deferred from: story 2.9".

**The mutation table (G2).** Run in place in a worktree of its own, each row restored before the next, with the tree checked clean at the end. (a) mutates the product; (b) keeps the mutation and neuters the named guard.

| # | (a) red | (b) |
|---|---|---|
| 1 | the byte check: "the release image's /instance holds plant.supplier.test"; with the byte check neutered, the release run: "looked up start.plant.supplier.test; connected from 10.213.29.13 443" | both neutered: passed |
| 2 | "the planted call to start.plant.supplier.test was not caught" | passed |
| 3 | "… request.plant.supplier.test was not caught" | passed |
| 4 | "… schedule.plant.supplier.test was not caught" | passed |
| 5 | "the network … is not internal: it would have a route out, so the check refuses to run" | passed |
| 6 | `TestTheVerdict` only | passed |
| 7 | `TestTheGuideMatchesConfig` only | passed |
| 8 | `TestTheGuideMatchesConfig` only | passed |
| 9 | `TestEveryImageIsPinned` only | passed |
| 10 | `TestEveryImageIsPinned` only | passed |
| 10a | `TestTheGuideMatchesConfig` only | passed |
| 10b | `TestTheGuideMatchesConfig` only | passed |
| 10c | `TestEveryImageIsPinned` only | passed |
| 10d | the deploy check: "not ready within 2m0s … connection refused" | exploration, no (b) |
| 11 | `TestEveryPostgresImageIsPinned` only | passed |
| 12 | `TestEveryJobIsARequiredCheck` only | exploration, no (b) |
| 13 | `TestARefusedLoginIsNamed` only | passed |
| 14 | `TestLoginRefusedMatchesBothCodes`, and locally also `TestARefusedLoginIsNamed` and `TestTheLoginRefusalIsItsOwnError`: a local trust server answers a missing role with 28000, where CI's password server answers 28P01 | passed |
| 15 | `TestTheLockSessionSetsItsKeepalives` only | passed |
| 16 | `TestNothingReportsToTheSupplier` only | passed |
| 17 | exploration: with the `diff -r` step removed, a stale pack builds (exit 0); with it, C2's build fails | — |

How each (b) neutered: rows 7, 8, 10a and 10b skip their own rule's problems in the real-guide loop; rows 9, 10 and 10c skip their own kind of Dockerfile problem; the rest put `false &&` before the named condition. **The first run of rows 7, 8, 10a and 10b lied, in a nineteenth shape:** the guide test's planted cases started from the real guide, so a mutated guide leaked into every plant and (b) stayed red. The plants now start from a fixed clean table that is asserted clean (36a612a), and the four rows were re-run.

**The code review's mutation run (7 October 2026).** Rows 18 to 34 ran by a script in an rsync copy of the patched tree, each row restored before the next and the copy diffed clean at the end; rows 31 to 33 ran the deploy check three times each. Every (a) went red on the named test only, and every (b) went green; row 28 is row 15 re-measured on the moved statement. Four first-pass instruments lied in known shapes and held once corrected: rows 18, 23 and 24's neuterings lost to `||` precedence and panicked on the nil error (parenthesised); row 22's neutering left two sibling assertions standing that also catch the column (named and neutered); row 32's mutation did not compile (`bounded` unused) and its red was false (a `_ = bounded` added). Row 34: a build with `EGRESS_PLANT=other` fails at the Dockerfile's `test`. Before the patches, rows 2, 13 and 15 of the developer's table were re-measured and held; row 6's (a) held and its (b) was the reviewer's narrower instrument, not the row's.

**Decisions taken in development** (the owner's standing instruction of 5 October 2026; each can be overturned):

1. **The digests stay the story's.** `golang:1.26.8-trixie` and `postgres:18.6-trixie` had been re-pushed since the story was written: Docker Hub's tags now name other indexes. The story's two digests still resolve to multi-platform indexes in the registry (checked 6 October). Options: keep them, or take the tags' new digests. Kept: a pin exists so that a re-pushed tag changes nothing. The distroless digest is the tag's current one.
2. **The branch was moved into the session's own worktree.** The session's file hook refuses writes outside it, so the develop branch was checked out there after a first commit in a separate worktree; nothing was lost.
3. **A sixth cost of a CI job.** `requiredchecks_test.go` pins the file's rows (`theTwelve`), which fact 14 does not list. It is now `theThirteen`, and its counts read 13.
4. **`run` takes `-work`.** Docker in a virtual machine shares only the home directory, and the check bind-mounts its binary, certificate and `resolv.conf`. The default is the system's temporary directory, as CI uses; the README says when to pass it.
5. **`config.Variables()` returns `ConsoleRequired`** as `INSTANCE_CONSOLE_ORIGIN` plus `consoleGroup`'s three, since the origin is what makes an instance console-enabled; rule 2 reads that and `InstanceRequired`.
6. **The superuser URL is built with `net/url`.** denyscan flagged the `Sprintf` form's format string as a credentialed URL; the fix was folded into Group D's commit before any push.
7. **The byte check has a planted control.** `run` also asserts the planted image's `/instance` does hold the plant, so the check is seen to find one every run.
8. **The verdict reads a line it cannot parse as red,** in both runs. A recorder that logged something unexpected is not silence.
9. **Postgres's key goes into place with `install -o postgres -m 600`** in the container's `sh -c`, before `exec docker-entrypoint.sh postgres -c ssl=on …`, rather than a separate `chown` and `chmod`.
10. **Railway now documents a cancelled run.** Wait for CI blocks a deployment whose cancelled workflow is the only one on the commit (deployments/github-autodeploys, read 6 October). This repository has one workflow, and the default branch's runs are never cancelled, so at worst a deploy waits. The guide says so; decision 12 stands.
11. **Rows 7, 8, 10a and 10b's (b) neuter the real-guide loop, not the rule.** Neutering the rule would also turn the plant self-test red; the guard under test is the real guide's check.
12. **The test template sources a scratch branch, `deploy-test-2-9`, at the PR's tip.** The composer reads a repository URL's branch only up to its first `/`, so `story/2-9-develop` could not be named, and `main` has no Dockerfile until this PR merges. Options: wait for the merge, or push a slash-free branch at the same commit. Pushed; it is deleted once the owner has removed the test project.
13. **The test template's variables carry no descriptions.** The guide's tables hold them, and Story 2.10's published template enters them; a test template needs none.
14. **The guide pins the Postgres image by digest** (`postgres-ssl:18.6@sha256:3597…`), since the composer was shown to take one (decision 13's first question).

### File List

- `.dockerignore` (new)
- `.github/workflows/ci.yml`
- `Dockerfile` (new)
- `README.md`
- `_bmad-output/implementation-artifacts/2-9-one-button-deploy-with-the-supplier-switched-off.md`
- `_bmad-output/implementation-artifacts/deferred-work.md`
- `_bmad-output/implementation-artifacts/sprint-status.yaml`
- `_bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md`
- `_bmad-output/planning-artifacts/epics.md`
- `ci/required-checks.tsv`
- `docs/decisions/CHANGESET-deploy-and-publication-2026-10-06.md`
- `docs/setup-guide.md` (new)
- `server/cmd/deploysmoke/guide_test.go`, `main.go`, `pins.go`, `pins_test.go`, `probe.go`, `run.go`, `supplier_test.go`, `verdict.go`, `verdict_test.go`, `watch.go`, `watch_test.go` (all new)
- `server/cmd/instance/main.go`, `plant.go` (new), `plant_egress.go` (new)
- `server/cmd/migrate/main.go`, `main_test.go`
- `server/cmd/requiredchecks/requiredchecks_test.go`, `workflow_test.go`
- `server/config/config.go`, `config_test.go`
- `server/go.mod`
- `server/storage/lifetime/lifetime.go`, `lifetime_test.go`
- `server/storage/migrate/migrate.go`, `migrate_test.go`
- `server/storage/roles/roles.go`, `roles_test.go`
- In the archive: the PRD (commit a5f24d6)

Modified by the code review: `.dockerignore`; `.github/workflows/ci.yml`; `Dockerfile`; `README.md`; `ci/required-checks.tsv`; `docs/setup-guide.md`; `server/cmd/deploysmoke/guide_test.go`, `main.go`, `pins.go`, `pins_test.go`, `probe.go`, `run.go`, `verdict.go`, `verdict_test.go`, `watch.go`, `watch_test.go`, and `counters.go`, `counters_test.go` (new); `server/cmd/instance/plant_egress.go`; `server/config/config.go`; `server/storage/lifetime/lifetime.go`; this file, `deferred-work.md` and `sprint-status.yaml`.

### Change Log

- 7 October 2026 — code review on Fable 5.1: 18 patches in four commits, 2 deferred, 9 dismissed; four review decisions recorded; 33 of 34 mutation rows held two-sided and one explored (rows 18 to 34 added), after four instrument corrections; status done. The merge is the owner's.
- 7 October 2026 — the test template built and deployed on Railway (F2, F3), the guide's "As seen" written; status review.
- 6 October 2026 — developed (Groups A to E, F1, G1 to G3); status in-progress.
- 6 October 2026 — owner's read: questions 1 to 3 approved; CHANGESET-deploy-and-publication-2026-10-06 APPROVED, applied by Group A; status ready-for-dev.
- 6 October 2026 — created against 49e7487; three validation rounds; decisions taken at the owner's standing instruction; CHANGESET-deploy-and-publication-2026-10-06 PROPOSED; status drafted until the owner rules on it.
