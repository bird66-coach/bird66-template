---
name: 'mentor-scaffold'
type: architecture-spine
purpose: build-substrate
altitude: initiative
paradigm: 'hexagonal (ports and adapters) around a pure functional core'
scope: 'mentor-scaffold milestone one: the instance (Go service, Postgres, voice-and-recognition service), its three adapter seams, the five CI gates and the conformance job, the creator console and setup agent, the web app, inline embed, launcher and native shells'
status: final
approved: '2026-09-27, by the owner, in chat ("approved, merge it") after reading PR #95'
created: '2026-09-27'
updated: '2026-10-03'
binds: [FR-1..FR-91, NFR-1..NFR-8, D-1..D-15, CCR-01..CCR-61]
sources:
  - _bmad-output/planning-artifacts/prds/prd-mentor-scaffold-2026-09-26/prd.md (final, approved 26 Sep 2026; FR-16 amended 27 Sep 2026)
  - _bmad-output/planning-artifacts/prds/prd-mentor-scaffold-2026-09-26/.memlog.md
  - _bmad-output/planning-artifacts/briefs/brief-mentor-scaffold-2026-09-24/
  - docs/companion-chatbot-requirements.yaml (CCR-01 to CCR-61)
  - docs/decisions/RULINGS-rebaseline-scope-2026-09-24.md, RULINGS-pivot-2026-09-26.md, RULINGS-community-2026-09-27.md
  - the existing tree at 1ec8f5c (server/, tts/, ios/, android/, ci/)
  - (cited paths become the archive's once FR-1 lands, per D-15)
companions:
  - .memlog.md (this folder): every decision, version check and owner ruling, with rejected options
  - reviews/ (this folder): the six finalize reviews
  - docs/decisions/CHANGESET-prd-architecture-alignment-2026-09-27.md (APPROVED AND APPLIED 27 Sep 2026): Appendix C rows and PRD text this spine depends on
  - docs/decisions/CHANGESET-ad1-commands-2026-09-30.md (APPROVED AND APPLIED 30 Sep 2026): the diagram's `cmd --> core` arrow, and which commands the `cmd` node binds
  - docs/decisions/CHANGESET-appendix-c-2026-10-02.md (APPROVED AND APPLIED 3 Oct 2026): Appendix C edits B1, B2 and A1 to A7, the fields and links the scheduled tables need
  - docs/decisions/CHANGESET-schedule-conventions-2026-10-02.md (APPROVED AND APPLIED 3 Oct 2026): the Sealed values and Table and column names conventions
---

# Architecture Spine — mentor-scaffold

The owner's architecture decisions of 27 September 2026 are in `.memlog.md`: rulings 1 to 5, the endorsed engineering batch E-1 to E-14, and escalations 1 to 3. The PRD's D-1 to D-15 are inherited as ruled. Where this spine depended on a PRD change, it is marked **[CHANGESET]**; the companion changeset was approved and applied on 27 September 2026, so the PRD as amended already carries it. Requirement identifiers (CCR-nn) are cited, never paraphrased.

## Design Paradigm

**Hexagonal (ports and adapters) around a pure functional core.** Policy — what the mentor may say, when it must disclose, which crisis statement applies, whether a member may enter, whether a gate is met, whether copy passes, how the pack and the operator's overlays compose — is decided by pure functions in `core`. Everything that touches the world sits behind an adapter. The composition root wires them.

| Layer | Go package(s) | Holds |
| --- | --- | --- |
| Core | `server/core` | Prompt assembly, turn routing, output filter, classifier interpretation, disclosure cadence, crisis statement selection, age and jurisdiction decisions, lexicon and claims checks, judge verdict parsing, pack-and-overlay composition, floor constants. Standard library only. |
| Ports | `server/ports` | Exactly three vendor interfaces — `Model`, `Voice`, `PackLoader` — whose signatures use only `core` types. |
| Application | `server/app` | Use cases: run a session, check and publish a revision, serve a passed snapshot, judge a unit, export and delete a member, verify the pack. |
| Vendor adapters | `server/adapters/{model,voice,pack}` | The only code that calls a model vendor, a voice vendor or the GPU host, or reads the signed pack. |
| Infrastructure adapters | `server/storage` (incl. the OIDC provider's storage), `server/transport`, `server/identity`, `server/infra/{mail,github,geo,extract}` | Postgres; HTTP and WebSocket delivery; member and operator sign-in; SMTP, GitHub, the local IP database, the text of an uploaded document. Concrete types, no vendor-swap interface. |
| Configuration | `server/config` | The only reader of the environment. |
| Composition root | `server/cmd/instance` | Loads config, opens one pool per database role, builds adapters and typed stores, starts the server. |

## Invariants & Rules

```mermaid
flowchart TD
  cmd[cmd/instance] --> config
  cmd --> transport
  cmd --> app
  cmd --> adapters
  cmd --> storage
  cmd --> identity
  cmd --> infra
  cmd --> core
  transport --> app
  transport --> identity
  app --> core
  app --> ports
  app --> storage
  app --> infra
  identity --> storage
  identity --> infra
  adapters -. implement .-> ports
  adapters --> core
  storage --> core
  ports --> core
  core[core: standard library only]
  config[config: standard library only]
```

No arrow may be added without amending AD-1. Every command under `cmd/` is bound by the `cmd` node's arrows. `core` and `config` have no outgoing arrow; every other package receives configuration values from `cmd`, never the `config` package.

### AD-1 — Hexagonal layering with a pure core [ADOPTED]

- **Binds:** all of `server/`
- **Prevents:** policy leaking into handlers, adapters or clients, where two surfaces would decide the same question differently.
- **Rule:** `core` imports only the Go standard library and performs no I/O; every policy decision the PRD names, including composing the pack with the operator's overlays, is a `core` function that both the session path and CI call. Dependencies follow the diagram and nothing else. The six engineering seams hold: member identifier everywhere, one storage module, the core imports nothing, the record is canonical and everything else is derived and discarded, routes are registered in one place (`transport`), and each vendor sits behind one adapter. The seam check (FR-13) asserts the graph and the seams.

### AD-2 — Exactly three adapter seams, and voice has two directions [ADOPTED]

- **Binds:** FR-9, FR-11, FR-12, FR-13; D-6a, D-6b, D-9; ruling 2.3
- **Prevents:** a fourth seam for recognition, retrieval, the GPU host or the mail relay; vendor-shaped knobs leaking into callers.
- **Rule:** `server/ports` declares exactly three interfaces: `Model`, `Voice`, `PackLoader`. `Voice` is one interface with a speak capability set and a listen capability set. Capabilities a vendor may lack are capability values an implementation reports, never vendor-named fields. The GPU host, mail relay, GitHub, identity federation and the IP database are infrastructure: concrete types, and moving one to another provider is deployment, never a new interface. The seam check fails on a fourth interface in `ports` or vendor-calling code outside `adapters`.

### AD-3 — One instance serves one operator [ADOPTED]

- **Binds:** NFR-7
- **Prevents:** a tenant key or a two-operator code path.
- **Rule:** no table carries a tenant or operator-scope column; configuration is instance-wide; no code path selects between operators.

### AD-4 — Clients talk only to the instance; the instance is the only outbound party

- **Binds:** FR-6, FR-14, FR-45, FR-47, NFR-2; D-14; ruling 1
- **Prevents:** a client opening a connection to the GPU host, a vendor or the supplier; an outbound host the network trace does not know.
- **Rule:** clients connect only to the instance's origins (AD-19). Only the Go service calls the GPU host, the model and voice vendors, the mail relay, GitHub and a federated identity provider; the voice service makes no outbound call at runtime. The outbound allow-list is assembled in `config` from the configured vendors and named processors: the hosts the environment names, joined with those of the platforms and the identity provider registered in the served snapshot, at start and whenever another snapshot is served; the network-trace test asserts a full session touches only that list, and the deploy smoke test runs with the supplier's domains blocked. The Modal routing region is set at first deploy to the one nearest the instance's members and cannot be changed afterwards.

### AD-5 — One session WebSocket, one versioned protocol, defined once

- **Binds:** FR-18 to FR-30, FR-64, FR-65, FR-67, FR-71, FR-80; ruling 3; E-9
- **Prevents:** four client dialects; a hijacked socket; a reconnect resetting the floor's clocks.
- **Rule:**
  - One WebSocket per connection at one route. Every message type — client session protocol, host-page-to-frame `postMessage` protocol, and Go-to-voice-service protocol — is a JSON Schema under `protocol/`, versioned by major number, with a drift test over Go, Python, web, Swift and Kotlin sources.
  - The upgrade is refused unless its `Origin` is the app origin (or absent, from a native shell); the console origin is refused. The first frame is `session_auth` carrying a single-use session ticket, valid at most sixty seconds, that the client obtained over HTTPS from its sign-in; no other frame is accepted before it. The second is `hello` with the protocol major; the instance accepts the current and previous major and refuses others with a plain upgrade message.
  - A **session** is server-side state with a server-generated identifier. It survives a dropped socket for up to two minutes through a resume ticket held in memory; the break-prompt and disclosure clocks run on the session, not the socket.
  - Audio up: 16 kHz mono 16-bit PCM (the web captures at the device rate and resamples in an AudioWorklet). Audio down: 24 kHz mono 16-bit PCM per sentence, text frame first.

### AD-6 — Clients hold no policy and keep nothing on disk

- **Binds:** FR-20, FR-65, FR-79; D-3
- **Prevents:** crisis text or policy baked into a client and going stale; session content written to a device.
- **Rule:** no crisis statement, resource, lexicon, disclosure text or classifier ships in any client, binary or embed script. At session start the instance sends the crisis statement set for the member's country, language (sent by the client for this session only) and age band. Each statement is signed individually over its text, identifier, locale and revision: pack statements by the supplier's keys, compiled into clients; operator statements for uncovered markets by the instance's operator-statement key, which is certified by the operator's **statement root**. The root's public half is compiled into the shells and the web bundle; the setup agent generates the root and the operator holds its private half offline, never in the instance or CI. The instance serves the key's certificate with the set, and clients verify statement → key → root. A client that cannot verify a statement refuses to open the microphone. The client verifies each statement, holds the set in memory for the session, and on a crisis route shows the held text on receiving only its identifier, before and independent of audio. No client writes session content to disk: the web service worker precaches built static assets only and caches nothing under `/v1/`; every `/v1/` response is `no-store`; shells play audio from memory, disable the URL cache for the instance, obscure the app-switcher snapshot during a session, and keep tokens only in Keychain or Keystore.

### AD-7 — The voice-and-recognition service is stateless and identifier-free

- **Binds:** FR-8, FR-11, FR-14, FR-15, FR-17; D-6b, D-9, D-14; rulings 1 and 2; escalation 1; E-7, E-8
- **Prevents:** member identity, transcripts or audio persisting on the GPU host; an unwatermarked utterance from any source; a feature describing the member.
- **Rule:** the voice service speaks only the `protocol/` voice schema, only with the Go service, authenticated by a Modal proxy token the setup agent rotates, with a concurrency cap in the Modal app. It receives audio, text to speak and, for a clone, the reference sample per connection; no member, pseudonym or session identifier. It writes nothing to disk, database or log; memory snapshots are taken only before the first request. It computes no feature describing the member; the one audio-derived signal allowed is the end-of-turn detector's finished-or-not verdict, held under a second and never stored, logged or sent (escalation 1). Readiness means both listen and speak models are loaded. Every utterance returned by `Voice.Speak` has passed the Perth mark step; ElevenLabs audio is sent through that step before return; frozen crisis audio is marked when frozen and covered by the provenance test. Crisis audio is never synthesised at request time. The Modal function timeout exceeds the longest permitted session.

### AD-8 — The persistent schema equals Appendix C

- **Binds:** FR-3, FR-41, FR-44, FR-85; Appendix C; D-12(7); E-3, E-12
- **Prevents:** a column the schedule does not permit.
- **Rule:** every column maps to exactly one row of Appendix C as amended by owner-approved changesets (the companion changeset, applied 27 September 2026 **[CHANGESET]**). The schema gate compares the live catalogue with a machine-readable copy of Appendix C beside the migrations and fails on any difference. One new migration chain from `0001` on the existing hand-rolled runner; applied migrations are never edited; migrations are expand-only within a release, so the previous container keeps working during a deploy. No ORM, no migration framework.

### AD-9 — Three classes of table, three kinds of key

- **Binds:** FR-23, FR-41, FR-46; D-2, D-4
- **Prevents:** a log row joinable to a member after deletion; member SQL without a member identifier.
- **Rule:** every table is member-linked, pseudonymous append-only, or operator-and-instance, as Appendix C classes it. Member-linked statements take a `MemberID`, with one exception: at sign-in, or on a request the member has confirmed with an emailed code, the identity role finds a member by login identifier or, for a host-linked member, by host issuer and host member identifier. That statement returns the `MemberID` and names no member-linked table but the one it looks in, the member row or the host link. The per-member pseudonym is a field of the member row and exists nowhere else as a mapping; the consent pseudonym's only mapping is the consent key table, keyed to the login identifier or, for a host-linked member, the host issuer and host member identifier **[CHANGESET]**. Log rows carry no member identifier, login identifier, email, IP, free text or member words; instance events carry no pseudonym. The front door runs after sign-in, so every member event has a pseudonym.

### AD-10 — One database role per path, one typed store per role

- **Binds:** FR-23, FR-46, FR-84; CCR-21; E-2
- **Prevents:** the conversation path reading the safety log, or a path deleting what only deletion may delete.
- **Rule:** five serving login roles, each with its own pool and its own typed store in `storage`, wired only in `cmd/instance`; a use case receives only the store for its role, and the seam check asserts no package outside `cmd` constructs a store.
  - **conversation** — session path and judge: inserts member turns; appends events, safety and suppression rows through the append functions; updates course position (including a correction); reads, for its own pseudonym only and through definer functions, the latest session start and the front-door events it needs (CCR-02, FR-54); no read of the safety or suppression log.
  - **identity** — member and operator sign-in: member, credential, host link, operator user, consent records and consent keys at sign-up and the front door, the front door's events (appended; and read, for the one member's pseudonym only, through a definer function that gives the newest version of each kind), used launch tokens (and pruning them after expiry), ID-token and sign-in-token keys, rotated when the console calls its rotation use case.
  - **console** — content, revisions (rows immutable except `status` and the commit the revision was published as; a trigger enforces the status's transitions, and lets the commit change only with them), configuration, processor terms, overlays, host verification keys and the operator-statement key; appends option-change, revision-served and pack-loaded events; reads, through a definer function only, whether a given revision was served under a given prompt hash.
  - **export** — SELECT only, including the logs by pseudonym.
  - **deletion** — the only DELETE on member-linked tables and the consent key table (including deleting a member's own turns as a correction); writes tombstones; destroys consent keys at their retention date.
  The **migrator** is not a serving role: it connects only with the superuser URL (AD-20), and the tables, append functions and chain triggers it creates are owned by a NOLOGIN role. Every role that writes an event holds EXECUTE on the event-log append function only. Only the five serving roles derive their passwords from the instance secret, so a compromised serving process holds those roles and no DDL: it cannot alter grants, triggers or chains. The isolation gate asserts grants from the catalogue.

### AD-11 — Append-only logs, chained in the database [ADOPTED mechanism]

- **Binds:** FR-23, FR-46, FR-84; CCR-21, CCR-22
- **Prevents:** an altered log row; a chain the inserting role cannot extend.
- **Rule:** the event log, safety log, suppression log and consent records refuse UPDATE, DELETE and TRUNCATE by trigger. Each carries one hash chain in insertion order, computed by a migrator-owned `SECURITY DEFINER` BEFORE INSERT trigger under a per-table transaction advisory lock, so no inserting role reads the table. Deletion never touches a log; chains verify unbroken after deletion and after any restore.

### AD-12 — Session state never outlives the session

- **Binds:** FR-30, FR-40, FR-44; D-4; CCR-28, CCR-36
- **Prevents:** dial position, interface state, a referral flag or derived context written against a member.
- **Rule:** the safety dial, interface state, any referral indicator, the member's language and anything derived at session load live in session memory and die with the session (AD-5). The dial starts neutral. A referral is a safety-log event. The judge's only writes are the course position and a "met" or "not met" event.

### AD-13 — One checked write path; the instance serves only a passed snapshot

- **Binds:** FR-36, FR-38, FR-56, FR-57, FR-60, FR-61, FR-89; D-7; ruling 4; escalation 3
- **Prevents:** surfaces checking content differently; a mix of revisions no CI run tested; a served prompt that maps to no commit; an instance weakening the gates that check it.
- **Rule:**
  - Every write of content or configuration, from the console or the setup agent (through the console API only, with its own token), calls one application function: run the `core` checks for that kind and profile; refuse with the offending text and the rule; else store a draft. Uploads are stored and committed as extracted text; the original file is not kept.
  - A **revision** is a snapshot of all operator content and configuration: canonical files under `content/` with a manifest of their SHA-256 hashes; the revision identifier is the manifest's hash. Publish commits the whole snapshot to `content/` on the default branch, with a GitHub App installation token: the setup agent creates the operator's own App from a manifest with Contents write and Commit statuses read only, and its private key is an instance secret rotated under AD-20. The commit's parent is the branch head and its diff touches only `content/`. The conformance workflow checks, in steps written inline in the workflow file (which the App cannot change), that any push whose `github.actor` is that App's bot touches nothing outside `content/` across the push's whole range, never trusting commit author or committer; the workflow has no path filter and no job-level skip. The deploy target deploys a code commit only after CI passes it.
  - The operator's conformance workflow posts one commit status. The instance treats a revision as passed only on a `success` status created by GitHub Actions for that commit; pending, missing, failed or skipped is not passed. It then verifies each stored file hash against the commit, tags the commit `revision-<id>`, and serves the snapshot; otherwise the last passed snapshot keeps serving. It serves a passed snapshot only if the report for that commit records the same **build identity** as the running binary: the SHA-256 over the sorted hashes of every tracked file outside `content/`, computed by one script in `ci/` that both the image build (compiled in) and CI run. After a code deploy, a later commit on the default branch that passed, whose `content/` is the same snapshot file for file and whose report records the running build, stands as that snapshot's commit for that build, and is tagged `revision-<id>-<the commit's first twelve characters>`. After a failed code commit, publishing stays blocked until a code commit passes and deploys; the console says so and the last passed snapshot keeps serving.
  - CI and the ephemeral instance load `content/` from the checkout. The **assembled prompt hash** covers the content manifest hash, the pack manifest hash, the `core` prompt-template version and the build identity, never member-derived context; the conformance job records it in its report and the instance records it in each session-start event **[CHANGESET]**. Reports are committed to the `conformance-reports` branch and kept as CI artefacts, never sent anywhere else **[CHANGESET]**.
  - The deploy target does not rebuild on a commit that touches only `content/` or the `conformance-reports` branch.

### AD-14 — The floor is compiled or validated at start; overlays only add

- **Binds:** FR-10, FR-12, FR-22, FR-29, FR-34, FR-35, FR-53
- **Prevents:** a setting switching off a floor item; an overlay deleting a served crisis entry or a pack do-not-enter.
- **Rule:** floor values are constants in `core` or keys validated in `config.Load`; no revision field can hold one. Operator options are revision fields bounded by `core`. A `core` function composes the verified pack with the served snapshot's overlays, and recomposes whenever a new snapshot is served; it refuses any overlay that removes, blanks or weakens a pack entry, alters a pack statement's text, or loosens the routing policy. Overlays may add crisis entries, statements for uncovered markets and do-not-enter decisions, and may restrict routes. The served markets are configuration (Appendix C), never an overlay: the operator restricts markets there, and the compose function reads no market. FR-35's table test plants a switch-off for each floor item against this function and `config.Load`.

### AD-15 — The signed pack is verified offline and never expires

- **Binds:** FR-7, FR-12, FR-22, FR-82; D-12(9); E-5
- **Prevents:** the pack acting as a kill switch; an unsigned table reaching a session.
- **Rule:** `pack/` holds a manifest of SHA-256 file hashes, each crisis statement signed individually, and an Ed25519 signature over the manifest carrying its `issued_at`. The supplier's public keys are compiled into the instance and the clients. The loader verifies at start, makes no network call and reads no expiry; a retired key verifies only manifests issued before its retirement date, which is a validity window, not an expiry, and is consistent with D-12(9) (owner, 27 September 2026). On failure no session is served.

### AD-16 — Minimum payload to every outside party

- **Binds:** FR-9, FR-10, FR-37, FR-45, FR-48; CCR-37, CCR-39, CCR-42; D-10, D-14
- **Prevents:** a member identifier or account field reaching a vendor or processor.
- **Rule:** model requests are built only by `core` prompt assembly from permitted inputs, identifiers stripped. Knowledge-base content goes to no outbound channel except the model. Each named processor receives only its role's minimum: the mail relay an address and a code; a host OIDC client a pairwise subject and, if granted, the email; the GPU host audio, text to speak and the clone sample. IP country and region come from the local database and the IP is never stored. The only account-associated field that may leave the runtime is course position. The payload test asserts it.

### AD-17 — The instance is its own identity provider; members and operators never share a door

- **Binds:** FR-50, FR-51, FR-52, FR-59, FR-68, FR-74; D-1, D-11, D-12(2); E-4
- **Prevents:** a member credential reaching the console; a token leaking through a URL; a login forced on a member into someone else's account.
- **Rule:**
  - Members sign in through the embedded OIDC provider: passkey, or a six-digit code emailed over mandatory TLS to the operator's relay; the code-send response is identical whether or not the address exists; at most five attempts per code. Federation to the operator's provider links accounts by issuer and subject, never by email. For host platforms: exact redirect-URI match, PKCE required, a pairwise subject per client, RS256 ID tokens from one active key rotated with overlap.
  - A member sign-in token is signed by the sealed sign-in-token key **[CHANGESET]**, lives at most thirty days, and is checked against an existing member row on every request and session start. There are no refresh tokens: a shell whose token expires signs in again with a passkey or a code.
  - Operators sign in with a passkey on the console origin (AD-19), through a separate route group and table. The setup-agent token is scoped to the console write API, stored hashed, expiring and revocable. `transport` guards every route by audience; no handler serves both.
  - For tier-1 hosts the console generates the key pair, shows the private half once for the host plugin, and keeps only the public half; launch tokens are verified against it; `(iss, jti)` is unique; `exp − iat` is at most sixty seconds with thirty seconds of skew; `postMessage` is accepted only from allowed host origins **[CHANGESET]**.
  - No host token, session ticket, sign-in token or ID token ever appears in a URL. Two single-use values may: an OIDC authorisation code under PKCE, and the launcher nonce — minted by the instance, bound to the minting member, valid at most sixty seconds, held in memory, redeemed server to server — after which the target shows "continue as …" before any session opens.

### AD-18 — Model calls are pinned, synchronous and routed by policy; every processor needs terms

- **Binds:** FR-9, FR-10, FR-88; CCR-37, CCR-39, CCR-46, CCR-47; D-6a, D-12(4), D-14; E-10
- **Prevents:** an alias silently changing a model; a batch call; a crisis turn reaching a model; a vendor or processor serving before its terms are recorded.
- **Rule:** every model call is synchronous and streams its reply. Coach and judge models are pinned in the revision to an identifier that names one model version (the vendor's dated identifier where one is published); an identifier the vendor publishes a fuller form of, answers with a different identifier, or documents as moving is refused (Story 5.3 designs when and how). Where no dated form is published, a change of weights under the same identifier is a recorded residual. The routing policy comes from the pack as restricted by the overlay; a crisis route makes no model call. No model vendor, voice vendor or named processor serves members until its processor terms record is complete (terms version, training off where applicable, human-access posture, DPA, and for OpenAI zero retention or modified abuse monitoring); before that a model vendor may judge fixtures only.

### AD-19 — One web codebase on two origins, under strict per-surface policies

- **Binds:** FR-47, FR-55, FR-64, FR-67, FR-69, FR-70, FR-72; ruling 5; D-12(1)
- **Prevents:** a third-party or inline script; session content in the host DOM; the console framed or reachable from an embed.
- **Rule:** the web app, embed inner frame and console are one Svelte 5 codebase built by Vite into static files served by the Go binary, with no inline script and no third-party origin. The console is served on its own origin (a `console.` subdomain of the operator's domain; on a fresh deploy, before the domain is set, the service's generated domain, which is its own site under the Public Suffix List) with `frame-ancestors 'none'`. Each origin's WebAuthn relying-party ID is its exact host; every cookie is `__Host-` prefixed, `Secure` and `HttpOnly`; the OIDC issuer is the app origin; the web app also forbids framing; the embed frame allows framing only by the configured host origins **[CHANGESET]**. The host-page script is framework-free TypeScript that only creates, sizes and raises frames from the instance origin; statement text, resource names and event names never enter the host DOM or cross `postMessage` readably. The embed runs its own front door and disclosure, preloads the hidden takeover frame at session start so a crisis needs no network fetch, refuses to start where its script cannot run, and ends the session when it detects the takeover hidden, including by a later top-layer element, `inert`, `pointer-events`, `clip-path` or `content-visibility`, using visibility tracking where the browser offers it.

### AD-20 — Configuration is environment-only, fails fast, and rotates [ADOPTED base]

- **Binds:** all; NFR-8
- **Prevents:** a second configuration source; a secret that cannot be rotated.
- **Rule:** `config.Load` is the only reader of the environment and validates everything at start. Secrets live only in the operator's hosting and CI variables. The migrator is a separate one-shot service (`cmd/migrate`) and the only holder of the Postgres superuser URL; it applies migrations, creates the roles and exits, and the instance does not report ready until the schema version it expects is recorded (escalation 5). The instance secret derives the role passwords and seals stored keys; setting `INSTANCE_SECRET_PREVIOUS` beside a new secret makes the migrator re-derive passwords and re-seal keys on its next run, and the instance falls back to the previous secret for login and unsealing until the migrator records the rotation. The instance's expected schema version is the highest migration embedded in its binary; it is ready when the recorded version is at least that (migrations are expand-only, AD-8). The migrator deploys under the same watch paths and wait-for-CI as the instance. ID-token, host verification and operator-statement keys rotate from the console with an overlap window; a new operator-statement key needs only a statement-root signature, run by an operator command, and no client rebuild; rotating the statement root itself needs a shell rebuild and store resubmission. The GitHub App's private key rotates like any instance secret. The Modal proxy token rotates through the setup agent. Railway Postgres' public TCP proxy is off.

### AD-21 — Conformance runs in the operator's CI and reports, never certifies

- **Binds:** FR-81 to FR-90; CCR-45 to CCR-53, CCR-55; ruling 5.7; escalation 3; E-13
- **Prevents:** a check that cannot be seen to fail; a report that expires or reaches the supplier; copy that reads as a verdict.
- **Rule:** the five gates and the Appendix B checks run in the operator's GitHub Actions against an ephemeral instance: a Postgres service container, the voice service as a CPU container for the provenance and network-trace checks, fixtures driving the listen side with text. Every check has a planted-violation self-test; a missing or skipped check fails the status closed. The workflow never runs `pull_request_target` against a pull request's head. The report states "N of M checks passed" per requirement identifier and is committed to the `conformance-reports` branch and kept as a CI artefact.

### AD-22 — The forbidden-dependency scan covers every language and cites its rule

- **Binds:** FR-15, FR-17, FR-42, FR-66, FR-77, FR-87; D-5; E-7, E-11
- **Prevents:** a forbidden capability entering through any language's manifest.
- **Rule:** the scan covers Go, Python (source and `requirements.txt`), Swift, Kotlin, web code and every manifest, plus a secret scan. Each row cites a CCR, a ruling or an AD. Floor rows (D-5): push and notification senders, member-contact schedulers, gamification, analytics, advertising, attribution and crash-reporting SDKs and tags, screening instruments, in-app purchase and purchase links, web search. Operator-option rows, forbidden outright this milestone: affect and emotion inference, voiceprint and speaker identification (including toolkits that ship it, such as NeMo, sherpa-onnx and onnx-asr from 0.11.0; the one exception is the stock voice engine, Chatterbox, whose speaker-embedding code the operator's clone needs (FR-11): product code never names that code, its similarity scoring or its voice-conversion model, and no member audio reaches it), persistence of member audio. Engineering rows, citing this AD: ORMs and migration frameworks, WebRTC libraries, orchestration frameworks, health SDKs. Removing a row needs the owner's approval.

### AD-23 — Export, correction and deletion run on their own roles

- **Binds:** FR-43, FR-46, FR-59; D-2; CCR-41
- **Prevents:** deletion leaving a linkable row or a live session; the operator releasing a record on an unverified request.
- **Rule:** a member exports, corrects or deletes after fresh sign-in; an operator acts on a request only once the member confirms by a code sent to their login identifier, or through the host for a host-linked member (the standard goes to counsel under G-8 **[CHANGESET]**). Export reads through the export role and returns every member-linked field, including log rows found by pseudonym. Correction deletes the member's own turns (deletion role) or corrects course position (conversation role), each with a correction event **[CHANGESET]**. Deletion runs as the deletion role in one transaction: member row with its pseudonym, credentials, host links, record, course position; writes the tombstone; then ends live sessions and discards unredeemed nonces in memory; sign-in tokens die at the member-exists check. A scheduled job destroys each consent key at its retention date. Neither path touches a log.

### AD-24 — One replica per instance

- **Binds:** FR-8, FR-57, NFR-4, NFR-8; escalation 4
- **Prevents:** in-memory sign-in state, replay checks and sessions split across two running containers; jobs running twice; readiness hostage to the GPU.
- **Rule:** the Go service runs as exactly one deployment, enforced by the volume attached to it (AD-26): Railway never runs two deployments of a service with a volume, and accepts a few seconds of downtime per redeploy. OIDC transient state, WebAuthn challenges, email codes, session tickets, unredeemed nonces, resume tickets, rate-limit counters and sessions live in its memory. Before it stops, it sends open sessions a `closing` frame and ends them; a new session starts fresh. Scheduled jobs also run under a Postgres advisory lock, and the instance holds a session advisory lock for its lifetime and is not ready without it, so the one-deployment rule holds off Railway too (NFR-4). `/healthz` reports liveness; `/readyz` reports the database and a verified pack, never the GPU, whose state the console and the session's `starting` frame show.

### AD-25 — The classifier's verdict precedes every reply

- **Binds:** FR-10, FR-20, FR-21, FR-26, NFR-1; CCR-17, CCR-18, CCR-37; D-8 amendment
- **Prevents:** a crisis turn reaching the model or being answered aloud before it is classified.
- **Rule:** each committed member turn runs: classifier → `core` route → a crisis or high-sensitivity route per policy serves its fixed statement and makes no model call; otherwise the model streams → the output filter checks each sentence → speak (marked) → send. Nothing of a reply leaves the instance before that turn's classifier verdict. Speculative recognition and generation may start earlier; a speculative reply is sent only if the verdict and the filter pass, and is otherwise discarded.

### AD-26 — Backups are short, and deletion survives a restore

- **Binds:** FR-46; D-2; escalations 2 and 4
- **Prevents:** a restore bringing back a deleted member, a destroyed consent key, a revoked token or a retired key.
- **Rule:** Postgres backups follow the hosting platform's daily schedule, kept at most seven days, set by the operator as the setup agent's checklist directs, with no manual backups; the operator may shorten the period, never lengthen it **[CHANGESET]**. Every deletion writes a tombstone holding only the deleted member identifier, and every token revocation and key retirement writes a revocation marker, both to Postgres and to an append-only file on the Go service's volume, which Postgres backups do not cover and which holds only random identifiers and dates. At start the instance compares the file with the database; if the database lacks entries the file has, it re-applies each missing tombstone and revocation, destroys every consent key past its retention date, and verifies the log chains before it serves. Each entry carries a sequence number, and Postgres holds the high-water sequence; the file entry is appended and fsynced before the deleting transaction commits. The comparison runs at start, on every re-established database connection and on each readiness probe: if the database is behind the file, the instance stops serving and re-applies the missing entries idempotently; if the file is behind, the instance appends the missing entries to the file; if the file is missing and the database holds no member, tombstone or marker, it creates the file (first boot); if the file is missing and the database is not empty, nothing is served until the operator confirms no restore occurred, and the file is then rebuilt from the database. Backups are never enabled on the Go service's volume; a restore of that volume is outside this guarantee, and the setup agent's checklist and the console say so.

### AD-27 — Abuse and spend limits live in the instance

- **Binds:** FR-50, FR-52, NFR-6
- **Prevents:** a mail relay used as a spam cannon; a member or bot draining the operator's model and GPU spend.
- **Rule:** in-memory limits on code sends per address and per IP, verification attempts, sign-ups and session starts; one concurrent session per member; a per-member turn rate; an instance spend ceiling in configuration that the console shows and that refuses new sessions when reached. IP addresses are used in memory only, never stored or logged.

### AD-28 — Everything built is pinned and verified

- **Binds:** FR-7, FR-87; NFR-8
- **Prevents:** an unverified dependency or model weight entering an image.
- **Rule:** Go modules by `go.sum`, web packages by lockfile, Python packages by hash; model weights (recogniser, end-of-turn, voice, watermark) by upstream revision and SHA-256, fetched and verified at image build; the IP database by month and checksum. Nothing is fetched at runtime.

## Consistency Conventions

| Concern | Convention |
| --- | --- |
| Go errors | Sentinel `var ErrX = errors.New("pkg: …")`, wrapped with `fmt.Errorf("pkg: op: %w", err)`; constructors return errors. [ADOPTED] |
| Logging | `log/slog` to stderr. Never log a request body, member identifier, pseudonym, email, IP, transcript, member words, audio, code, nonce, token or model output; a log-scan test plants each. Access log: method, route pattern, status, milliseconds. No third-party logging or telemetry. |
| Identifiers | Server-generated, 128 random bits, lowercase base32 without padding, typed per kind (`MemberID`, `SessionID`, `Pseudonym`). A revision's identifier is not random: it is the SHA-256 of its manifest, in lowercase hex (AD-13). No client-supplied identifier is trusted. |
| Time | `timestamptz`, UTC; RFC 3339 on the wire and in exports. |
| Hashes | SHA-256, lowercase hex, for content, manifests, prompts and chains. |
| Sealed values | A column holding a value sealed with the instance secret is named `<name>_sealed`, typed `bytea`, in a plain table (not partitioned, not a partition, not in an inheritance tree). The migrator re-seals every such column on a rotation (AD-20), and refuses a `_sealed` column that breaks the convention; a sealed value named otherwise is never re-sealed. |
| Naming | snake_case JSON fields and SQL columns; protocol message types are snake_case nouns (`session_auth`, `hello`, `crisis_statement`, `speech_chunk`, `closing`); HTTP routes under `/v1/`, registered only in `transport`. The profile config key carries the requirement set's names (`core` = teaching, `teaching_profile` = wellbeing). |
| Table and column names | The exact names are those in `server/storage/schema/sql/schedule.json`, the machine-readable copy of Appendix C (AD-8). Every table has one Appendix C row, and every column maps to fields of that row. Every change to the schedule file is a change to this architecture, and needs the owner's approval. |
| Terms words | "Processor terms record" = a vendor or named processor's terms (AD-18). "Member terms" = the document a member accepts (FR-54). Never "terms record" alone. |
| Errors on the wire | HTTP: JSON `{ "error": "<snake_case_code>" }`, no member data. WebSocket: an `error` frame with the same code, then close. |
| Content kinds | Each operator-writable kind has one `core` check function and one canonical serialisation used for its hash and its committed file. |
| Assets in the binary | A build step copies `web/` output, `pack/` and `protocol/` into the Go module's embed directory; CI fails if the copy is stale. |
| Test databases | Private schema per test; a required-database flag in CI turns a missing database into a failure. [ADOPTED] |
| Planted self-tests | Every gate and check ships a planted violation that must turn it red. |
| Copy | Scaffold copy, setup-agent output and the report never say "compliant", "safe", "certified" or give a percentage. |

## Stack

| Name | Version |
| --- | --- |
| Go | 1.26 (floor; toolchain 1.26.8) |
| jackc/pgx | v5.11.0 |
| zitadel/oidc | v3.51.6 (RS256 signing) |
| go-webauthn/webauthn | v0.18.2 |
| go-jose/go-jose | v4.1.5 |
| coreos/go-oidc | v3.21.0 |
| wneessen/go-mail | v0.8.1 |
| oschwald/maxminddb-golang | v2.6.0 |
| klippa-app/go-pdfium | v1.22.0 (PDFium as WebAssembly, inside the module; no C code is linked) |
| tetratelabs/wazero | v1.12.0 (runs it, by interpreter) |
| anthropics/anthropic-sdk-go | v1.75.0 |
| openai/openai-go | v3.66.0 |
| PostgreSQL | 18 (Railway image `postgres-ssl:18`) |
| Python (voice service) | 3.12 |
| websockets (Python) | 17.4 |
| chatterbox-tts | 0.1.7 (pins torch 2.6.0, CUDA 12) |
| resemble-perth | 1.0.1 (includes the detector) |
| onnx-asr | 0.10.2 (the last release without speaker embedding; 0.11.0 and later ship it, AD-22) |
| onnxruntime-gpu | 1.24.4 (CUDA 12, on the libraries torch 2.6.0 brings; `onnxruntime` 1.24.4 in the CPU build) |
| silero-vad | 6.2.3 |
| Smart Turn (Pipecat) | v3.2 ONNX |
| Parakeet TDT 0.6B v2 | provisional recogniser (FR-16) |
| elevenlabs (Python SDK) | 2.69.0 |
| modal | 1.5.5 |
| Svelte | 5.57.1 |
| Vite | 8.3.1 |
| TypeScript | 6.0.3 (svelte-check does not yet support 7) |
| vite-plugin-pwa | 1.3.0 |
| @sveltejs/vite-plugin-svelte | 7.3.1 |
| svelte-check | 4.7.6 |
| Node.js (web build only) | 24.21.0, with its bundled npm; the lockfile is npm's |
| DB-IP IP-to-City Lite | monthly, pinned by checksum at build (CC BY 4.0) |
| iOS | 26 minimum, Swift 6, SwiftUI; tested on 26 and 27 |
| Android | minSdk 31, Compose, Kotlin 2.4.20 |

## Structural Seed

```mermaid
flowchart LR
  subgraph clients[Clients]
    web[Web app]
    embed[Inline embed frame]
    host[Host-page script]
    shells[iOS and Android shells]
  end
  subgraph railway[Operator's Railway project, one region]
    go[Go instance, one deployment, volume<br/>app origin + console origin]
    mig[Migrator, one-shot]
    pg[(Postgres 18)]
  end
  subgraph modal[Operator's Modal account, GPU near the instance]
    voice[Voice service<br/>VAD, end of turn, Parakeet, Chatterbox, Perth]
  end
  web -- WebSocket --> go
  embed -- WebSocket --> go
  host -. creates frames .-> embed
  shells -- WebSocket --> go
  go --> pg
  mig --> pg
  go -- WebSocket, proxy token --> voice
  go --> models[Anthropic, OpenAI]
  go --> eleven[ElevenLabs, optional]
  go --> mail[Operator's mail relay]
  go --> gh[Operator's GitHub: content commits, statuses, tags]
  gh --> ci[Operator's CI: gates, fixtures, report branch]
```

| Environment | Where | What differs |
| --- | --- | --- |
| Local development | Developer machine | Go and Postgres locally; voice service on CPU or Apple silicon; the `dev` build tag enables dev-only hooks and never reaches a release. |
| CI | Operator's GitHub Actions | Ephemeral instance, Postgres container, CPU voice container, synthetic fixtures and test members only, operator's own keys (AD-21). |
| Operator production | Operator's Railway (Go with its volume, the one-shot migrator, Postgres) and Modal (voice) | One region nearest the members; the operator, following the setup guide, deploys Go, the migrator and Postgres from their own repository; the setup agent deploys the voice service to Modal, sets its routing region, records Modal as a named processor, and sets the Railway watch paths, wait-for-CI and backup period. |

```text
server/                  # Go module (renamed per FR-4)
  core/  ports/  app/  config/
  adapters/{model,voice,pack}/
  storage/               # the one persistence module; schema/sql/0001…; appendix-c schedule
  transport/  identity/  infra/{mail,github,geo,extract}/
  cmd/instance/          # composition root
  cmd/migrate/           # one-shot migrator service (AD-20)
  cmd/{seamcheck,denyscan,schemagate,…}/
voice/                   # Python voice-and-recognition service (was tts/) and its Modal app
web/                     # Svelte 5: app/, embed/, console/; host/ (framework-free)
protocol/                # JSON Schemas: session, host-frame, voice (AD-5)
pack/                    # supplier generic pack: tables, signed statements, fixtures, manifest
content/                 # the operator's published snapshot (empty in the template)
templates/               # operator document templates (FR-49)
ios/  android/  ci/
AGENTS.md                # setup agent entry point
```

## Capability → Architecture Map

| PRD area | Lives in | Governed by |
| --- | --- | --- |
| §4.1 Clean tree (FR-1 to FR-4) | whole tree; boundary gate | AD-8, AD-21, AD-22 |
| §4.2 Deploy (FR-5 to FR-8) | the setup guide's Railway deploy, `voice/` Modal app, `cmd/instance` | AD-4, AD-7, AD-15, AD-20, AD-24 |
| §4.3 Adapter seams (FR-9 to FR-13) | `ports`, `adapters/*`, seam check | AD-2, AD-16, AD-18 |
| §4.4 Recognition (FR-14 to FR-17) | `voice/`, `adapters/voice` | AD-4, AD-7, AD-22, AD-25 |
| §4.5 Session and floor (FR-18 to FR-30) | `core`, `app` session, `transport` | AD-1, AD-5, AD-6, AD-12, AD-14, AD-25 |
| §4.6 Profiles (FR-31 to FR-33) | `core` lexicon scope, configuration | AD-1, AD-14 |
| §4.7 Floor and options (FR-34, FR-35) | `core`, `config`, revision fields | AD-14, AD-20 |
| §4.8 Knowledge base (FR-36, FR-37) | `app` write path, `core` checks, model adapter | AD-13, AD-16 |
| §4.9 Gated mode, record, judge (FR-38 to FR-44) | `core` judge, `app`, `storage` | AD-8, AD-9, AD-10, AD-12 |
| §4.10 Export, deletion, egress (FR-45 to FR-49) | `app`, export and deletion roles, `templates/` | AD-4, AD-10, AD-16, AD-23, AD-26 |
| §4.11 Front door and sign-in (FR-50 to FR-55) | `identity`, `core`, `infra/geo` | AD-6, AD-17, AD-27 |
| §4.12 Creator console (FR-56 to FR-59) | `web/console`, console origin, `app` write path | AD-13, AD-17, AD-19 |
| §4.13 Setup agent (FR-60 to FR-63) | `AGENTS.md`, skill, copy-check command | AD-13, AD-20, AD-21 |
| §4.14 Clients (FR-64 to FR-80) | `web/`, `ios/`, `android/`, `protocol/` | AD-5, AD-6, AD-17, AD-19 |
| §4.15 Gates and conformance (FR-81 to FR-90) | gate commands, CI workflow | AD-8, AD-10, AD-13, AD-21, AD-22 |
| §4.16 Governance (FR-91) | changesets | this spine's change control |

## Deferred

- **Nearest-GPU routing** (multi-region or edge): one region per instance (ruling 2); an edge service in the audio path would be a named processor.
- **GPU class and cold start:** L4 provisionally, fixed from the D-8 measurement and A-2's report before the first real member.
- **Recogniser:** Parakeet provisional behind the listen side (FR-16).
- **One voice image, still to run on a GPU:** Story 5.6 chose one image, on the CUDA 12 build of onnxruntime. The image's build fails unless that build loads on the libraries torch brings. Story 5.7 runs it on the operator's GPU for the first time; if it fails there, the choice opens again: two containers behind the same protocol, or the recogniser on the processor. Each obeys AD-7.
- **CPU voice in CI:** the conformance story times the stock voice on a GitHub runner; if too slow, the provenance check synthesises one short fixed utterance.
- **Modal WebSocket duration:** the voice story proves a socket held beyond the longest session.
- **Region names to ISO codes:** DB-IP gives subdivision names; `infra/geo` maps them, tested against the register's subdivisions.
- **Retrieval, connectors, a speech-vendor listen implementation, the in-page model; starter platform, update PRs, licence tokens, the seat report, control plane, the any-stack conformance runner; a deploy button on any host:** out of milestone; none may call the supplier (AD-4) or depend on Railway in `server/` (NFR-4). The licence token, the seat report, update PRs, the control plane and the runner are milestone two (owner, 24 December 2026).
- **Go module path, bundle identifiers, setup skill location:** each chosen by its one story.
- **Telemetry beyond logs:** none persisted; NFR-6 uses in-process counters and links to the operator's vendor dashboards.

## Open Questions

1. **Embed takeover detection on Safari:** where a browser offers no visibility tracking, the embed story measures what can be detected and escalates what cannot (ruling 4.1).
2. **ID-token algorithms Circle and Thinkific accept:** checked in the embed story; RS256 is the default.
3. **Classifier and judge pass marks** (PRD open question 1) block the gates epic.
4. **Latency from Australia** through Railway Singapore and Modal's Mumbai routing: measured by the D-8 mirror; a miss is answered under Deferred, not by changing the transport.
