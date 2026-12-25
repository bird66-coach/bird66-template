# mentor-scaffold

mentor-scaffold is a template repository for a voice-first AI mentor that any creator, school or agency deploys into their own hosting, under their own name, with their own keys.

The planning documents in this tree are the architecture spine, the epics and the UX contract under `_bmad-output/planning-artifacts/`, and the requirements and business model under `docs/`. The workflow bindings in `_bmad/custom/` name the governing record. The rest of the planning record is in the supplier's private archive, and `docs/PLANNING-RECORD.md` says where each document went and how to cite it.

## Prerequisites

- Go, at the version in `server/go.mod`.
- Postgres 18.
- Docker, for the deploy check and the voice service's image.
- Node 24, at 24.13.0 or later and below 25 (CI uses the version in `web/.node-version`), and the npm it ships with, for the web build.

## Deploy

An operator the supplier has accepted generates their own private repository from this template, a copy that starts with one commit and none of the supplier's history, and deploys it into their own Railway project by following `docs/setup-guide.md`. The guide walks it in order: generating the repository; creating Postgres 18, the one-shot migrator and the instance from it, the last two built from the `Dockerfile` at the root, with every service setting and variable; Wait for CI; the protection of the default branch; and the watch paths, which keep a commit that changes only `content/` from rebuilding anything. It also says what the supplier receives from Railway about an operator, which is nothing, and that no change in the template reaches that copy or that project without the operator's own action. The same image runs with plain Docker and Postgres; CI's deploy check does that on every push.

## Web

The web app, the embed frame and the console are one Svelte, Vite and TypeScript codebase in `web/`. It needs Node 24 and npm, as above. `.npmrc` refuses another Node major and runs no package's install script. The build is committed in `server/transport/web/static/`, which the instance embeds. The console and the member app are each served on their own origin (see "The console" and "The member app" below); the embed frame is not served yet. The commands are under "Test" below.

## Run the server

Make a scratch database and a secret (`openssl rand -hex 32` makes one). Then, from `server/`, run the migrator once with a local superuser's URL:

```sh
DATABASE_URL="postgres://$(whoami)@localhost:5432/<database>?sslmode=disable" INSTANCE_SECRET=<secret> go run ./cmd/migrate
```

It applies the schema, sets up the database roles and exits. Then run the instance, in a shell where `DATABASE_URL` is not set, with the same host and database and no user:

```sh
INSTANCE_DATABASE_URL="postgres://localhost:5432/<database>?sslmode=disable" INSTANCE_SECRET=<secret> INSTANCE_VENDOR_API_KEY=<key> go run ./cmd/instance
```

The instance refuses to start while any variable holds a database URL with a user or password, naming the variable. `/healthz` answers at once. `/readyz` answers 503 until the migrator has applied the schema this binary expects, and while the supplier pack the binary carries is refused or its `pack_loaded` event is not yet written (see "The supplier pack" below).

A `PG` variable in the shell (`PGHOST`, `PGOPTIONS` and the rest pgx reads) stops either command at start, naming it. Unset it first.

Stop it with Ctrl-C: `go run` does not pass `SIGTERM` on to the program it builds.

## The console

The operator's console is served only on its own origin, `INSTANCE_CONSOLE_ORIGIN`: in a deploy, a `console.` subdomain of your domain, or, on a fresh Railway deploy before the domain is set, the service's generated domain (see `docs/setup-guide.md`). With it unset no console is mounted, and the instance logs `console not configured`. With it set, the operator's address and the mail relay are required too (see "Configuration" below).

On the first visit the console offers to send a six-digit code to `INSTANCE_OPERATOR_EMAIL` through the relay. The code works once, for ten minutes, and sets up a passkey on the device. Later visits sign in with the passkey. The code path stays open, to set up a passkey on another device. The relay is used over TLS only: STARTTLS that must succeed, or implicit TLS.

Locally, run the instance with `INSTANCE_CONSOLE_ORIGIN=http://localhost:<port>`, the port of `INSTANCE_ADDR`, and open that address in Chromium or Firefox. They treat `localhost` as secure, so its `__Host-` cookies and passkeys work over plain HTTP. The console refuses `127.0.0.1`: a passkey's relying-party ID cannot be an IP address. Codes, passkey challenges and sessions live in the instance's memory: a restart signs the operator out.

## The member app

Members sign in on the app's own origin, `INSTANCE_APP_ORIGIN`, which is never the console's host. With it unset no member route is mounted, and the instance logs `member app not configured`. A member gives an email address and gets a six-digit code through the operator's relay. The code works once, for ten minutes, in the browser that asked for it, and five wrong tries spend it. The first sign-in makes the member's row in the instance's own database. A member stays signed in on that browser for thirty days, or until they sign out.

After signing in with a code, or with the operator's own identity provider, a member is offered a passkey, and can add up to ten. A passkey signs in with no email. It belongs to the app's exact host, and the console refuses it, as the app refuses the operator's. The instance stores the passkey's identifier and public key; its challenges are held in memory only.

Sign-in is open only while the served revision holds a complete record of the mail relay's terms (the console's **Vendors and processors** tab). Until then no code can be asked for, and the page says so. A member who has a passkey can still use it.

A new member then passes the front door: the AI disclosure, the operator's terms, the adults-only notice and the suitability statement. The disclosure, the terms and the suitability statement are each recorded with their version and time in append-only logs; the adults-only notice leaves no record of its own. An acceptance of the terms is kept under a pseudonym of its own. Nobody new can sign up until the served revision holds a profile, the intended-purpose statement, the member terms, the privacy notice and the suitability statement, and `INSTANCE_CONSENT_RETENTION_DAYS` is set. The console's Overview names what is missing. `docs/setup-guide.md` walks it under "What members agree to".

The instance can also be the identity provider for other platforms, over OpenID Connect: a platform the operator registers in the console's **Sign-in and hosts** tab sends its members to the app to sign in. And members can sign in with one identity provider the operator already runs. Each works only while the served revision holds complete terms for its host, and the instance calls that provider and the hosts its discovery document names, and no other new host. `docs/setup-guide.md` walks both.

The limits on codes, attempts and new members are kept in memory, and a restart forgets them. They count by address and by the client's internet address, which is never logged or stored. The front door has a limit of its own, also in memory: a member can have at most 40 steps recorded in any 24 hours, and is then asked to come back the next day. Behind a proxy, set `INSTANCE_CLIENT_IP_HEADER` to the header in which that proxy gives the client's address: without it every visitor counts as one. Set it only to a header the proxy writes itself, since a client can send any header.

Locally, run the instance with the console on `http://localhost:<port>` and `INSTANCE_APP_ORIGIN=http://app.localhost:<port>`, the same port, and open both in Chromium or Firefox. A passkey works on `http://app.localhost:<port>` in Chromium. Cookies ignore ports, so `localhost` on another port would share the console's.

## Test

```sh
cd server
createdb mentor_test
INSTANCE_REQUIRE_DB=1 DATABASE_URL="postgres://$(whoami)@localhost:5432/mentor_test?sslmode=disable" go test -race -count=1 ./...
go run ./cmd/seamcheck .
go run ./cmd/denyscan ..
go run ./cmd/denyscan -history HEAD ..
go build -o /tmp/boundary ./cmd/boundary
/tmp/boundary ..
go build -o /tmp/schemagate ./cmd/schemagate
DATABASE_URL="postgres://$(whoami)@localhost:5432/mentor_test?sslmode=disable" /tmp/schemagate
go build -o /tmp/isolationgate ./cmd/isolationgate
DATABASE_URL="postgres://$(whoami)@localhost:5432/mentor_test?sslmode=disable" /tmp/isolationgate
go build -o /tmp/testran ./cmd/testran
(set -o pipefail; go test -count=1 -json -run '^(TestPackSignature|TestTheEmbeddedPackIsCurrent)$' ./adapters/pack | /tmp/testran TestPackSignature TestPackSignature/the_tree_pack TestPackSignature/ten_years_on TestPackSignature/retired_key TestPackSignature/refusals TestPackSignature/no_clock TestPackSignature/no_network TestTheEmbeddedPackIsCurrent)
go build -o /tmp/packsign ./cmd/packsign
/tmp/packsign verify -pack ../pack
go build -o /tmp/protocolcheck ./cmd/protocolcheck
/tmp/protocolcheck ..
go vet -tags egressplant ./cmd/instance
go vet -tags live ./adapters/model
go run ./cmd/deploysmoke run ..
docker build --target cpu -t voice:cpu ../voice
python3 -I ../voice/check/smoke.py voice:cpu
../ci/build-identity.sh git
```

Without `INSTANCE_REQUIRE_DB=1`, a test that needs the database skips when `DATABASE_URL` is unset. The tests that prove a wrong password is refused skip on a server that does not check passwords, as a default local install does not, unless `INSTANCE_REQUIRE_PASSWORD_AUTH=1` is set, which CI sets.

The web app, the embed frame and the console are one codebase in `web/`. The instance embeds its build from `server/transport/web/static/`, which is committed. After any change under `web/`, rebuild and copy it in, from the repository root:

```sh
cd web && npm ci && npm run check && npm run build && ../ci/copy-web.sh
```

`npm run check` type-checks with no warning allowed. The `web` job in CI builds on Linux and fails if the copy it writes differs from the committed one. A build on macOS has so far matched Linux byte for byte. If the job is red on a copy built elsewhere, the job's log lists the files that differ: build on Linux, or diff the two builds, before changing anything else.

The deploy check needs Docker. It builds the image twice, once as released and once with three planted outbound calls, and runs each on an internal Docker network with Postgres 18, a recorder that logs every name looked up and every connection to its ports with its source, and a probe, which ends by looking up a canary name and connecting to the recorder so the run shows the recorder recording. It also reads the instance's own count of packets sent with no route, which catches a dial to a bare address that no name would show. Its window is the instance's start, the probe's requests and two maintenance ticks; a call on a longer schedule or a later event is outside it, and the story that adds one adds its plant. It prints one line per step and a verdict. Docker must be able to bind-mount from the system's temporary directory; where it cannot, as with a virtual machine that shares only the home directory, pass `-work` naming a directory it can.

The deploy check also holds the image's build identity to the tree's, so it needs `bash` and a git work tree with no untracked file in it that `.dockerignore` does not name: such a file enters the image's build context and changes the image's answer. `ci/build-identity.sh git` prints the tree's identity as CI computes it, `ci/build-identity.sh walk` prints it over every file present outside `content/`, and either with `list` after the mode prints the hashes behind it, one line per file, to find the one that differs. The tests of the workflow's own scripts, in `server/cmd/requiredchecks`, run them with `bash` and `git` and fail on a machine without either.

The voice service's check needs Docker with 8 GB of memory and 15 GB of disk free, and Python 3 on the machine. Its image is for Linux on x86-64 and holds 3.6 GB of model files, which the build fetches. `voice/README.md` says what the check does, and how to run the service on a Mac without Docker.

The schema gate and the isolation gate each make a scratch database and its roles on the server `DATABASE_URL` names, and drop both when they end, so their user must be a superuser, as the migrator's is.

The last of these vets the model adapter's live test and does not run it. The live test calls the vendor with a key of yours, one short call for each model the instance accepts, and costs less than five US cents. No job runs it, and without a key it fails. From `server/`:

```sh
LIVE_MODEL_KEY=… go test -tags live -count=1 -run TestLive -v ./adapters/model
```

With `-record` after the package, it also writes the first reply to `server/adapters/model/testdata/recorded.sse`, which the ordinary tests then read. The other files there are written by hand, as `testdata/README.md` says.

## CI

`.github/workflows/ci.yml` runs on every push to every branch and on every pull request.

- Its build gate posts one commit status, `conformance`, on each commit pushed to the default branch. It is `success` only when every required check ran and passed, the content-only guard let the push through, and the commit's report is on its branch.
- The description of a status that carries a verdict ends in the build identity: 64 characters, the SHA-256 that `ci/build-identity.sh` computes over every tracked file outside `content/`. The image build compiles the same value into the instance, which logs it as `build_identity` on its `starting` line, so a running instance can be matched to the commit CI checked. A plain `go build` carries none, and logs `none`.
- For each commit pushed to the default branch, passed or failed, the build gate commits a report to the branch `conformance-reports`, at `<commit>/report.json`: the commit, the build identity, the state, and each required check with its result. A push the guard refused gets none, since no verdict is reached. CI does not run on that branch, and nothing deploys from it. No ruleset may stop the workflow's own token from writing it: without its report a commit's status is `failure`.
- Its content-only guard holds every push made by a bot that starts a run, on every branch, to `content/`. The instance's own GitHub App is a bot, and so is any other app that pushes, such as Dependabot; a person's push is never held. The guard is the build gate's first step after the checkout. It refuses a push that changes any file outside `content/`, even in one commit that a later one reverts; a forced push; and a push it cannot read.
- When a `conformance` status fails with the guard's sentence, "the content-only guard refused this push or did not run", open the run's `build gate (push)` job and read the guard step. If it says `REFUSED`, a bot pushed outside `content/` or in a way the guard could not read. The guard cannot take the push back, and the next commit to pass would carry it. Revert it by a pull request before you merge anything else. On a branch other than the default one no status is posted, and the red `build gate (push)` check is the sign: do not open a pull request from that branch.
- A pull request's verdict is its `build gate` check, which branch protection should require. A pull request posts no status.
- The required checks are the rows of `ci/required-checks.tsv`. A new check is a new job, a new row and a new `needs:` entry in the build gate, in one commit.
- Its boundary gate refuses any phrase or identifier of the material this template was cut from, in any tracked file or path. It reads `ci/boundary-seeds.tsv`, which holds only salted hashes; the supplier generates that list with `boundary -generate`, and a staged change is what the gate sees. Its last line prints how many seed rows and how many one-token lengths the list holds; the generator will not write a list that drops a row of the list file it replaces unless it is run with `-remove`.
- Its schema gate, beside the boundary gate, migrates a scratch database from the chain and fails unless it holds exactly the tables and columns of `server/storage/schema/sql/schedule.json`, the machine-readable copy of the PRD's Appendix C, and nothing on its never-scheduled list.
- Its isolation gate migrates another scratch database and fails unless the serving roles hold exactly the grants it expects, and the event, safety, suppression and consent logs refuse every change, chain every insert and hold no free text.
- Its web job builds `web/` from the lockfile on Linux, type-checks it, copies the build into `server/transport/web/static/`, and fails unless the committed copy is unchanged.
- Its pack signature check verifies the signed pack in the tree under the compiled supplier keys, checks that a pack issued ten years ago verifies as one issued today does, and fires every refusal. It fails unless `testran` reads that the pack test and each of its named subtests ran and passed, that nothing was skipped and that no package failed.
- Its protocol drift check fails unless the Go, TypeScript and Python sources written from the schemas in `protocol/`, and the copy the instance embeds, are exactly what the schemas make them. It plants a difference of each kind first and fails if it does not see one (see "The protocol" below).
- Its voice service check builds the voice service's processor image, holds one session with the real models on a network with no route out, and fails unless the service hears the stock sample, marks every utterance it speaks, and leaves no word or sample of the session in the container or its log. It then plants five things, a sentence, the samples in each form its search knows and a log line, and fails if its own search misses one. It prints how long the voice takes. It fetches 3.6 GB on every run, so a failure of the model host turns it red.
- Its deploy check builds the image with plain Docker and runs it on an internal network against Postgres 18: the migrator must exit 0, the instance become ready and serve the console's sign-in, and within the check's window nothing be looked up, connected to or sent off the network, while the recorder is shown recording. The image's build identity must be the one CI computes for the tree. The same image built with three planted outbound calls and a bare-address dial must have each caught.
- The workflow needs none of the owner's secrets.

## The protocol

`protocol/` holds every message between a client, the instance and the voice service, as JSON Schemas versioned by major number: `session.v1.json` for a client and the instance, `voice.v1.json` for the instance and the voice service. Each file's description says what may change within a major. The voice service in `voice/` speaks the voice protocol; the instance speaks neither yet.

The Go, TypeScript and Python types are written from the schemas and are never edited by hand, and the instance embeds a copy of the schemas. Each source carries the schema's limits as constants beside its types, so a receiver that holds a frame to one writes no number of its own. After any change to a schema, write both again. From `server/`:

```sh
go build -o /tmp/protocolcheck ./cmd/protocolcheck
/tmp/protocolcheck -write ..
```

Then, from the repository root:

```sh
ci/copy-protocol.sh
```

`protocolcheck` reads a small part of JSON Schema and refuses any other keyword by name. It also refuses a new property name in the voice schema until the name is added to its closed list: the voice service is told no member, pseudonym or session identifier (AD-7).

## The supplier pack

`pack/` at the repository root is the supplier's signed data: the crisis resource table, the jurisdiction register, the lexicon lists, the routing policy and the crisis statements, with `manifest.json`, which lists each file's SHA-256, and `manifest.sig`, the Ed25519 signature over it. Each statement is signed on its own as well. The instance verifies the pack offline at start against the supplier public keys compiled into `server/adapters/pack/keys.go`. Nothing expires and nothing is fetched. A refused pack does not stop the instance: it runs, `/readyz` answers 503, and the log names the reason as one word, such as `reason=pack_unsigned`. The log carries no more than the word; `packsign verify -pack pack` says which file or rule refused it. A pack marked `draft` loads and the instance reports ready, so the build and the console work, and the log line `pack loaded` says `draft=true`. A draft is not for members: the session path, when it is built, refuses a member session until the pack is re-signed `final`. Nothing enforces that yet, and this milestone serves no member.

`go:embed` cannot reach outside the Go module, so the instance embeds a copy. After any change to `pack/`, run:

```sh
ci/copy-pack.sh
```

It copies the seven files into `server/adapters/pack/pack/`, and a test fails while the copy is stale.

The supplier signs with `packsign`, offline, on its own machine. Build it outside the tree:

```sh
cd server
go build -o ~/.mentor-supplier/packsign ./cmd/packsign
```

- `packsign keygen -out FILE` makes a key. It writes the private seed as hex to `FILE`, mode 0600, and prints the key's `ID` and `Public` hex, which go into `SupplierKeys`. Keep `FILE` outside every repository: `keygen` and `sign` refuse a key file inside a git work tree, a link to one included, and refuse one readable by anyone but its owner. The key never enters the tree or CI.
- `packsign sign -key FILE -pack DIR -version YYYY-MM-DD.N -status draft|final` checks the five data files in `DIR` as the instance's loader would, signs them, writes all seven, and verifies what it wrote. If a check fails it writes nothing. The version's date is today's UTC date, and a re-sign takes a counter higher than the one in `DIR`. It refuses any other file in `DIR`, a Finder-made `.DS_Store` included, and any of the seven that is a symbolic link; delete it first. Each file is replaced whole and the signature is written last, so a run that stops part-way leaves a pack that does not verify, never one that verifies with mixed contents; run `sign` again. It says so when the signing key is not in `SupplierKeys`.
- `packsign verify -pack DIR [-key-hex HEX]` runs the instance's loader on `DIR`, under the compiled keys or the one public key given, and prints the version, the manifest's hash and which keys it verified under.

Retiring a key in `SupplierKeys` stops it verifying packs issued on or after the date. It does not guard against a stolen key, whose holder chooses the issue date: a stolen key's entry is deleted, and every pack it signed is re-signed.

## Configuration

`config.Load` in `server/config/config.go` reads the instance's variables at start, and `config.LoadMigrator` the migrator's. No other code in either command reads the environment, and the seam check holds both to that. Every value is trimmed; an empty value counts as unset. A bad value stops the command with exit status 1 and one line naming the variable, never its value.

Two things outside the commands' own code still read the environment or the home directory, and `config` does not validate them. The Go runtime reads its own settings, such as `GODEBUG`, `SSL_CERT_FILE` and `SSL_CERT_DIR`. pgx reads files under the home directory: `~/.pgpass` when the migrator's `DATABASE_URL` carries no password (the instance's logins always carry one), and `~/.postgresql/`. The model adapter tells its SDK to read nothing from the environment, and both adapters ignore the proxy variables.

A database URL starts with `postgres://` or `postgresql://`, in lower case, and parses as a URL with a host; its query holds no key other than `sslmode`, `connect_timeout` and `application_name`; `sslmode` is one of pgx's six words and `connect_timeout` a whole number; its host is loopback or its `sslmode` is `require`, `verify-ca` or `verify-full`; and its path names one database.

The instance reads these. It also refuses to start while any variable, under any name, holds a `postgres://` or `postgresql://` URL with a user or password in its address or its query. And it refuses to start while a variable whose name begins `INSTANCE_` is set and is not in this table or the migrator's.

| Variable | Default | Required | Refused when |
| --- | --- | --- | --- |
| `INSTANCE_DATABASE_URL` | none | yes | it is not a database URL, or it carries a user or password: the instance logs in as each database role itself |
| `INSTANCE_SECRET` | none | yes | it is shorter than 32 bytes, or holds a character that is not printable ASCII, or a space |
| `INSTANCE_SECRET_PREVIOUS` | none: no rotation | no | as `INSTANCE_SECRET`; or it equals `INSTANCE_SECRET` |
| `INSTANCE_ADDR` | `127.0.0.1:8080` | no | it does not split into a host and a port, or the port is not a number from 0 to 65535 |
| `INSTANCE_LOG_LEVEL` | `info` | no | it is not `debug`, `info`, `warn` or `error` |
| `INSTANCE_VENDOR` | `anthropic` | no | it is not a vendor in `config`'s vendor table |
| `INSTANCE_VENDOR_ENDPOINT` | the vendor's default | no | it is not an endpoint URL |
| `INSTANCE_VENDOR_API_KEY` | none | yes | — |
| `INSTANCE_CLASSIFIER_TIMEOUT_SECONDS` | `12` | no | it is not a whole number from 1 to 600 |
| `INSTANCE_TTS_ENDPOINT` | none: no voice service | no | it is not an endpoint URL |
| `INSTANCE_TTS_VOICE` | `stock` | no | it does not match `^[a-z0-9][a-z0-9_-]{0,63}$` |
| `INSTANCE_TTS_TIMEOUT_SECONDS` | `30` | no | it is not a whole number from 1 to 600 |
| `INSTANCE_CONSOLE_ORIGIN` | none: no console | no | it is not `https://` with a host name (not an IP address, no trailing dot) and an optional port, or `http://localhost` with an optional port; or it carries a path, query, fragment or user information. The scheme's default port (`443`, `80`) is dropped, as a browser drops it |
| `INSTANCE_OPERATOR_EMAIL` | none | with the console | it is not one plain address |
| `INSTANCE_MAIL_HOST` | none | with the console | it is not a host name (an IP address is refused: the relay's certificate is checked against the name); it joins the outbound allow-list |
| `INSTANCE_MAIL_PORT` | `587` | no | it is not a port from 1 to 65535 |
| `INSTANCE_MAIL_TLS` | `starttls` | no | it is not `starttls` or `implicit` |
| `INSTANCE_MAIL_USERNAME` | none: no authentication | no | — |
| `INSTANCE_MAIL_PASSWORD` | none | with a username | it is set without a username, or unset with one |
| `INSTANCE_MAIL_FROM` | none | with the console | it is not one plain address |
| `INSTANCE_APP_ORIGIN` | none: no member app | no | as `INSTANCE_CONSOLE_ORIGIN`, except that `http://` is also taken for a name under `.localhost`; or its host name is the console's, on any port; or it is the supplier's domain or sits under one; or it is set without `INSTANCE_CONSOLE_ORIGIN`, since codes go out through the console's relay |
| `INSTANCE_CLIENT_IP_HEADER` | none: the connection's own address | no | it is not a header name of letters, digits and hyphens, at most 64 |
| `INSTANCE_FEDERATION_CLIENT_SECRET` | none: the instance proves itself to your identity provider with PKCE alone | no | it is longer than 1,024 characters, or holds one that is not printable ASCII |
| `INSTANCE_CONSENT_RETENTION_DAYS` | none: nobody new can sign up to the member app; counsel sets this period (G-7) | no | it is not a whole number of days from 1 to 36,500, in digits alone |
| `INSTANCE_GITHUB_REPOSITORY` | none: nothing can be published | with either of the two below | it is not `owner/name` as GitHub writes them. With it set, `api.github.com` joins the outbound allow-list |
| `INSTANCE_GITHUB_APP_ID` | none: no GitHub App is connected | with the private key | it is not a number, or it is set without the private key |
| `INSTANCE_GITHUB_APP_PRIVATE_KEY` | none | with the App's id | it is not the PEM text of an RSA private key of at least 2048 bits, or it is set without the id. A value on one line may write its line breaks as `\n` |

An endpoint URL is `https`, or `http` to `localhost`, `127.0.0.1` or `::1`, with an ASCII host, a port from 1 to 65535 when one is given, and no user information, query or fragment.

The migrator reads these, and nothing else:

| Variable | Default | Required | Refused when |
| --- | --- | --- | --- |
| `DATABASE_URL` | none | yes | it is not a database URL, or it carries no user name: it is a superuser's |
| `INSTANCE_SECRET` | none | yes | as for the instance |
| `INSTANCE_SECRET_PREVIOUS` | none | no | as for the instance |
| `INSTANCE_LOG_LEVEL` | `info` | no | as for the instance |

The instance secret derives every database role's password and the key that seals stored keys. On Railway you generate the secret once, on the migrator, and the setup guide sets the instance's as a reference to it; step 1 below replaces that reference with a value of the instance's own (see `docs/setup-guide.md`). To rotate it, in this order:

1. On the instance, set `INSTANCE_SECRET_PREVIOUS` to the old value and `INSTANCE_SECRET` to a new one, and wait until it logs `previous secret in use`.
2. Then set the same two on the migrator. Its next run moves the roles' passwords and every sealed value to the new secret in one step, and ends the sessions opened with the old one.
3. Once the migrator has logged `migrated`, and the instance has logged `previous secret no longer in use` (or never logged `previous secret in use`), remove `INSTANCE_SECRET_PREVIOUS` from both.

Set the two variables on each service separately: a variable shared by both changes both at once, which breaks the order. A migrator run whose secret matches neither the roles' stored passwords nor, during a rotation, the previous secret stops before changing anything, with the reason `unknown_password`: a mistyped secret moves nothing. Supply the secret the roles are under as `INSTANCE_SECRET_PREVIOUS`.

### The model

No variable names the model. It is part of a revision, in the file `configuration/model.json`, so a change of model is saved, checked and published like any other change. A revision whose operator has chosen none gets the default, Claude Opus 5.5, written into it, so a later release with another default moves no instance. There is no tab for the choice yet.

The instance accepts the models listed in `server/core/models.go` and no others. Each row holds an identifier that names one model version, what the model takes, its context window and its prices, read from the vendor's own pages on the date given there. A name the vendor points at newer models, a short name that has a dated form, and a model that needs its prompts kept for 30 days are refused, each with its reason. A new model, or a new price, needs a release of this software. A row is never removed, because a stored revision that names it must go on reading; when the vendor publishes a fuller form of one, the row records it, a new save must use the fuller form, and an instance that still serves the old one logs `model_pin_superseded`.

## Licence

All rights are reserved: see `LICENSE`, and `THIRD-PARTY-NOTICES.md` for the components that keep their own licences. The notice's wording awaits counsel's review (G-1).
