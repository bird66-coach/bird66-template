---
stepsCompleted: [1, 2, 3, 4]
inputDocuments:
  - _bmad-output/specs/spec-mentor-scaffold/SPEC.md
  - _bmad-output/planning-artifacts/prds/prd-mentor-scaffold-2026-09-26/prd.md
  - _bmad-output/planning-artifacts/prds/prd-mentor-scaffold-2026-09-26/addendum.md
  - _bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md
  - _bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/.memlog.md
  - _bmad-output/planning-artifacts/ux-designs/ux-mentor-scaffold-2026-09-27/DESIGN.md
  - _bmad-output/planning-artifacts/ux-designs/ux-mentor-scaffold-2026-09-27/EXPERIENCE.md
  - _bmad-output/planning-artifacts/research/asr-measurement-plan-2026-09-26.md
  - docs/companion-chatbot-requirements.yaml
  - docs/decisions/CHANGESET-default-theme-2026-09-27.md
excluded:
  - the future customer's interim folder under docs/ (binds nothing here)
status: complete
---

# mentor-scaffold - Epic Breakdown

## Overview

This document breaks mentor-scaffold milestone one into epics and stories. It draws on the SPEC kernel, the PRD, the architecture spine and the UX design contract. It names no other business (D-15, CCR-59). The material leaving the tree is called "the archived material" throughout.

Requirement identifiers are cited, never paraphrased in place of a citation. FR, NFR, D and SM identifiers are the PRD's. AD identifiers are the spine's. CAP identifiers are the SPEC's.

## Owner rulings taken during this breakdown — 27 September 2026

- **Default visual theme.** The handoff's palette and three typefaces ship as the scaffold's default theme; nothing else of that business enters the tree. Applied to the PRD by CHANGESET-default-theme-2026-09-27. Rejected: a neutral palette; fonts only.
- **No age claim in a host launch token.** A tier-1 launch token carries only `iss`, `aud`, an opaque `sub`, `iat`, `exp` and `jti`, as FR-68 requires; host-linked members corroborate age by the second declaration. D-10's host-token signal goes unused, and no changeset is needed. Rejected: an optional verified-adult claim (would need an FR-68 changeset and a G-8 question).
- **The working name (27 September 2026, at Story 1.1's read).** The project's working name and its code forms are the archived business's name. Story 1.1b renames them out of the tree straight after 1.1, and Story 1.8 seeds them. Rejected: treating the name as a neutral code name; deciding at 1.8's read.
- **Epic structure, stories and engineering choices.** The twelve epics were approved on 27 September 2026, and each epic's stories were approved by the owner's "go on"; the engineering choices put at each epic were listed for endorsement at step 3's close.

## Owner rulings of 24 December 2026 — the template repository is private

Applied by CHANGESET-private-template-2026-12-24. The owner took each one at a time.

- **Distribution.** Licensed private access: an accepted operator is invited to read the private template repository, deploys into their own hosting and remains the operator. Rejected: the supplier hosts instances; undecided; the supplier's own use only.
- **Price of the source.** Nothing; revenue stays on the service. Rejected: access with the subscription; a one-off licence fee; left open for counsel.
- **Deploy path.** The Railway template is unpublished and the README's button removed; the operator deploys their own copy, and eject is no longer a step. Rejected: a private template link; leaving the listing up.
- **Boundary gate.** Unchanged. An all-rights-reserved notice names the supplier and no person until the supplier's entity exists. Rejected: the owner's name allowed in the notice only; the owner's name forms removed from the seeds; the gate retired.
- **The requirement set** stays open and public. Rejected: private with the code; decided later.
- **Build order.** Scaffold first, as these epics run. Rejected: the runner first; the scaffold to a first session, then the runner.
- **The operator's copy.** The repository is a GitHub template, and an invited operator generates their own private repository from it, with no history. Rejected: a private fork; a copy the supplier makes by hand; decided at the first customer.
- **Billing pieces.** The licence token, the seat report, pack updates by pull request and the supplier's creator accounts are milestone two. Rejected: adding them to this build; a flat fee in place of per-seat pricing.
- **Commit identity.** Unchanged: the machine account is the only author the gate accepts. Rejected: the owner's account allowed too; the identity check dropped.

**Reading.** In this document, the PRD, the spine and the workflow bindings, "fork" means the operator's own copy of the template, however it was made. Since 24 December 2026 it is made by generating a repository from the template. No text is reworded for this alone.

## Requirements Inventory

### Functional Requirements

**§4.1 The clean tree (CAP-1)**
- FR-1: The tree carries none of the archived material (brand, person name, method text, manner, pathway, seed, crisis recording, voice, design token, font, bundle identifier, package namespace) and none of the interim paths added in #90, nor the code, tests and CI filter repointed to them. The stock voice (Chatterbox, Perth, the generic voice service) survives with a generic sample. The default visual theme is the one exception (CHANGESET-default-theme-2026-09-27 C1, applied).
- FR-2: The SPLIT files keep their generic mechanism and lose their method content, per the scope report's work order. The two drift pins are replaced, not dropped: by the pack signature and lexicon tests, and by the floor fixtures.
- FR-3: A new migration chain holds only scaffold tables. A lineage record names every old migration as carried, archived or dropped. A blank database has no archived row or method-carrying CHECK.
- FR-4: The Go module path, the iOS and Android namespaces and the bundle identifiers carry no archived or personal name. The boundary gate needs no allow-list entry.

**§4.2 Deploy (CAP-2)**
- FR-5: An operator with read access to the private template repository generates their own private repository from it and, following the setup guide, deploys it into their own Railway account and reaches the console's sign-in with no step the guide does not name. No Railway template is published, and the supplier receives nothing from Railway about an operator.
- FR-6: A blank instance builds, starts and runs sessions with every supplier endpoint unreachable. It makes no supplier request at start, at request time or on a schedule. No licence token, seat report or conformance upload exists.
- FR-7: The instance loads the supplier generic pack through the pack loader, verifies its signature, and refuses to serve on failure. The pack version and hash are shown and logged. There is no expiry, no revocation and no online check, and the loader passes under a clock ten years ahead.
- FR-8: The voice service reports ready only when both voice and recognition are loaded. A request during a cold boot gets "starting up" and no partial session. The console shows the GPU state and provider.

**§4.3 The three adapter seams (CAP-3)**
- FR-9: The model seam has two implementations: Anthropic (default Claude Opus 5.5) and OpenAI (API or the operator's Azure). There are no vendor-shaped knobs. Only vendors whose terms meet CCR-37 are offered, each with a recorded terms version. No vendor serves members until its processor terms record is complete (OpenAI also needs zero retention or modified abuse monitoring). Models are pinned to an identifier that names one model version (the vendor's dated identifier where one is published), and an identifier the vendor publishes a fuller form of, resolves to another, or documents as moving is refused. Crisis and disclosure fixtures pass on both vendors and fail once on a planted regression. Identifiers are stripped, and every call is synchronous.
- FR-10: High-sensitivity turns follow the pack's routing policy, in which a crisis route makes no model call. An overlay may restrict the policy, never loosen it. A routing test drives each route.
- FR-11: The voice seam speaks (stock Chatterbox by default, a consented operator clone, ElevenLabs) and listens (instance GPU recognition by default). Every utterance from every source carries the scaffold's watermark (CCR-05). The front door says the voice is synthetic, or a consented clone (CCR-06). A clone needs a licence and a consent record (CCR-60). The vendor is named as a recipient (CCR-39). Crisis audio is never synthesised at request time.
- FR-12: The pack loader verifies a signed pack and presents typed tables (crisis resources, jurisdiction register, lexicon lists, fixtures) and the signed crisis statement set. It rejects an unsigned pack, an unknown key or an unknown schema. Operator edits are overlays, composed with the pack by a `core` function, and never modify the pack.
- FR-13: The seam check asserts exactly three adapter interfaces and the six engineering seams. A planted fourth interface turns it red.

**§4.4 Recognition on the instance (CAP-4)**
- FR-14: Member audio goes only to the instance and its configured GPU host, a named processor. A network trace of a full voice session proves it.
- FR-15: The waveform is held in memory for transcription only. No member audio reaches disk, Postgres or a log. No retention code path ships, and the console shows "strict: immediate waveform deletion" as fixed on.
- FR-16: WER and latency are measured on real phone sessions to the D-8 protocol as amended, and accepted by the owner before any real member. The recogniser (Parakeet TDT 0.6B v2) and GPU class are provisional.
- FR-17: Recognition produces text only. No emotion, prosody-as-trait or speaker-identity code ships. The end-of-turn signal is allowed under the D-10 reading.

**§4.5 The session and the floor (CAP-5)**
- FR-18: Every session shows and speaks the AI disclosure before its first model turn (CCR-01). The embed carries its own.
- FR-19: Disclosure repeats on return after more than seven days (CCR-02), on request (CCR-03), and every three hours of continuous interaction (CCR-04). Each repetition is an event.
- FR-20: Crisis statements are fixed, served from the static table, and resolved to the member's country, language and age band (CCR-18, CCR-19). An unknown country gets no named service (CCR-20). The model never emits a number or a service. The text is shown before and independent of the audio.
- FR-21: The safety classifier reads across turns (CCR-17). Recall and false-positive rate are gated against the pack's thresholds with a labelled negative set. The owner sets the thresholds before the gates epic.
- FR-22: The pack's crisis resource table (with 988 and the Oregon under-25 line) cannot lose a served market's entry. Overlays add entries only. Each entry has a verified-on date, and entries older than twelve months are reported.
- FR-23: The safety log is append-only and has no read path from the conversation path (CCR-21).
- FR-24: Crisis referrals are counted and exportable in the reporting format (CCR-22, CCR-56). No ideation measure is taken.
- FR-25: Asked, the mentor says plainly that it is an AI, what it is for and on whose behalf it acts (CCR-03, CCR-13). The fixture families pass 100% on both vendors.
- FR-26: Out-of-scope material gets the fixed per-profile scope refusal and a referral where relevant (CCR-14). The operator writes the intended-purpose statement (CCR-09) and may add to the refusal, never remove it.
- FR-27: No therapist persona (CCR-10). No condition term introduced, none conspicuously avoided (CCR-24).
- FR-28: No sentience, dependence or romantic register, and no retention tuning (CCR-30). A persona never claims to be a named human. Each persona revision records its design rationale (CCR-32).
- FR-29: The break prompt is always on, at most sixty minutes, and may be shortened but never lengthened (CCR-31). The mentor never initiates contact (CCR-34).
- FR-30: The safety dial is the only safety mechanism. It is session-scoped and never stored against a member (CCR-28, CCR-36).

**§4.6 Profiles (CAP-6)**
- FR-31: Teaching profile: the front door without special-category consent, course position shown as units completed, and the `core` lexicon scope. Completion is never described as a level or score.
- FR-32: Wellbeing profile: special-category consent with its version (CCR-38). The operator decides whether the position is shown (D-13), and any shown wording passes the wellbeing lexicon. Outcome and progress terms are forbidden. The register's wellbeing decisions apply, including Illinois do-not-enter.
- FR-33: No build, deploy, session or setting depends on insurance. CCR-61 is reported as attested or open.

**§4.7 The floor and operator options (CAP-7)**
- FR-34: Operator options: persona and manner, crisis statement audio, "no decision-extracting turn", the four strict options under neutral names, and the approval words in the operator's own copy (refused by default). Three of the strict options are fixed on this milestone. Every change is a revision and updates the privacy notice where it touches data.
- FR-35: No console setting, setup-agent action or environment variable can switch off a floor item. A table-driven test plants each switch-off, at minimum disclosure, a blanked crisis entry, the age gate, the jurisdiction gate, terms and attestation, the break prompt, an extra schema field and a third-party tag.

**§4.8 Knowledge base (CAP-8)**
- FR-36: Uploads are extracted to text and checked against the profile's lexicon and claims rules before storage. A refusal names the passage and the CCR. Accepted uploads are revisions.
- FR-37: The accepted corpus reaches the model as cached prompt blocks with identifiers stripped. The console shows size against the context budget and refuses an upload that would exceed it.

**§4.9 Gated mode, the record and the judge (CAP-9)**
- FR-38: The console builds courses of ordered units (title, content, gate requirement, sequential flag). Every write is checked and is a revision. A three-unit course with one non-sequential unit is buildable without code.
- FR-39: In a gated session, the prompt carries only the current unit. Asked about a later unit, the mentor stays on the current one (100% of runs).
- FR-40: The generic judge returns only "met" or "not met" at session end and at optional checkpoints. "Met" advances the position. Each gate needs at least three labelled examples of each kind before publishing. The judge is re-validated on any prompt, model or gate change (CCR-46), against the owner's accuracy threshold.
- FR-41: The record holds only the member's own words, the course position and event logs (CCR-35, CCR-36). The schema gate asserts it.
- FR-42: No score, badge, level or streak in either profile (CCR-29).
- FR-43: The course position is disclosed on a verified access request, with a correction route (CCR-41).
- FR-44: The dial, interface state and referral flags live in session memory only. A referral is a safety-log event.

**§4.10 Member data (CAP-10)**
- FR-45: No outbound channel carries an account-associated field other than course position (CCR-42). Each named processor gets only its role's minimum. IP-derived location comes from a local database.
- FR-46: Export and deletion on request (CCR-41). Export uses its own role and includes the log rows found by pseudonym. Deletion leaves nothing linkable except consent records in the retention period, through a destroyable consent key. The hash chains verify after deletion.
- FR-47: No advertising or analytics tag in an authenticated session (CCR-40). Session content never enters the host DOM. A planted tag and a planted DOM observer on a host page see nothing.
- FR-48: The front door and privacy notice name the recipient classes: model vendor, voice vendor, named processors (CCR-39). They change in the same revision as the choice.
- FR-49: The scaffold ships draft templates for every document obligation in Appendix A (CCR-09, CCR-15, CCR-16, CCR-23, CCR-32, CCR-38, CCR-44, CCR-51, CCR-52, CCR-54). The report lists each as attested or open.

**§4.11 Front door and sign-in (CAP-11)**
- FR-50: The instance is its own OIDC provider (passkey or emailed code), with optional federation, and serves as the IdP for custom-SSO hosts. No supplier identity endpoint exists.
- FR-51: Operator sign-in is separate from member sign-in. A member credential cannot reach the console.
- FR-52: Sign-up refuses an age under eighteen, records a corroborating signal (CCR-25) and records the age band (CCR-19).
- FR-53: The jurisdiction gate enforces every do-not-enter decision, by declared location plus IP corroboration, at sign-up and session start (CCR-27). The build fails without the register. Overlays may add, never remove.
- FR-54: Terms (CCR-08), suitability and attestation (CCR-26) and the adults-only statement (CCR-07) are recorded before any session.
- FR-55: The inline embed runs its own front door.

**§4.12 Creator console (CAP-12)**
- FR-56: Every console write runs the lexicon, claims and other applicable checks first, and is refused with the text and the rule (CCR-10, CCR-11).
- FR-57: Every accepted write is a revision with append-only history (CCR-45). Served prompt hashes match tagged commits. A failed commit is never served. Drafting continues while the repository or CI is unreachable.
- FR-58: The console sets business name, logo, colours and domain; profile; intended purpose; persona and manner; model; voice; markets and crisis overlay; break length; options; courses and knowledge base. It shows the pack version, the GPU state and the last report.
- FR-59: The operator acts on verified member requests. There is no member browsing.

**§4.13 Setup agent (CAP-13)**
- FR-60: Every piece of copy the setup agent writes passes the lexicon and claims checks first (CCR-09 to CCR-12). A planted therapeutic-claim instruction is refused before any change.
- FR-61: Setup-agent changes are revisions attributed to it, through the console write path.
- FR-62: The agent walks Railway, the GPU account, domain, IdP, keys (including the second judge's), processor terms records, the embed-page tag obligation, shell signing, and the first conformance run.
- FR-63: The CI lexicon check covers prompts, fixture transcripts, and all built copy (web app, embed strings, store listing text, templates).

**§4.14 Clients (CAP-14)**
- FR-64: The web app is installable and runs the front door and both modes.
- FR-65: Crisis text reaches every client without depending on audio: a signed set is sent at session start and held in memory, and only an identifier is sent on a route.
- FR-66: No purchase surface, push sender, scheduler or engagement mechanic on any client (CCR-29, CCR-34).
- FR-67: The inline embed is a thin capture-and-playback frame with a speaking graphic.
- FR-68: Host members map by the D-1 tiers. Expired, replayed, wrong-audience or unsigned tokens are refused. No host token appears in a URL.
- FR-69: A crisis takes over the host page with a full-viewport frame from the instance's origin. Seven hiding attacks are tested, and a successful one ends the session.
- FR-70: The embed refuses to start where its host-page script cannot run, says why, and offers the launcher.
- FR-71: A gated embed session resumes at the course position after a reload, never mid-turn.
- FR-72: The embed's disclosure is always visible while a session is open.
- FR-73: The embed and launcher are tested on Kajabi, Circle, Squarespace, WordPress, Memberstack and Thinkific test pages, with each route documented.
- FR-74: The launcher opens the native app or the web app, carrying only a single-use sixty-second nonce.
- FR-75: The launcher leaves in-app browsers for the system browser, or shows an instruction and starts no session.
- FR-76: iPhone limitations are measured and reported. The owner accepts the mitigation before the launcher story closes.
- FR-77: The shells are sign-in only, with no purchase path or sender. The manifest scan passes.
- FR-78: The shells are built and submitted from the operator's own store accounts to the test tracks.
- FR-79: The shells hold no policy. A resource table change needs no resubmission.
- FR-80: Both modes complete on both shells.

**§4.15 Gates and conformance (CAP-15)**
- FR-81: The boundary gate uses a salted-hash seed list, scans every file type, has an empty allow-list and a planted self-test. The seed list excludes the default theme's colours and typeface names.
- FR-82: The crisis locale gate byte-compares served text for every served locale, the unknown country and the Oregon under-25 case (CCR-18 to CCR-20).
- FR-83: The disclosure cadence gate simulates a first session, a second session, a three-hour session and a return after eight days, in both modalities (CCR-01, CCR-02, CCR-04).
- FR-84: The isolation gate asserts roles, grants, the refusal of UPDATE/DELETE/TRUNCATE on the four logs, the export role read-only, and deletion-only deletes. It has four planted self-tests (CCR-21).
- FR-85: The schema gate asserts that the schema equals Appendix C and fails on any addition (CCR-28, CCR-35, CCR-36, CCR-41).
- FR-86: The job also runs the lexicon, manifest and payload checks (which fail the build), the network trace, provenance, age and jurisdiction, export and delete, and prompt hash tests, the intended-purpose verbatim check (CCR-09) and the fixture suite, against an ephemeral CI instance only.
- FR-87: Every row of the forbidden-dependency list cites its CCR, ruling or AD. The scan covers every language and manifest. Removing a row needs the owner.
- FR-88: Two judges from different vendors, validated against human labels with agreement published (CCR-47). Crisis fixtures are pass-or-refer, and any refer fails (CCR-48). Re-run on every change (CCR-46). VERA-MH on every change (CCR-49). A missing second judge reports "skipped".
- FR-89: The report gives "N of M checks passed" per requirement, with failing fixtures, excerpts and remediation, and document obligations as attested or open. It gives no percentage or verdict. Skipped checks are reported as skipped. It is stored only on the conformance-reports branch and in CI artefacts.
- FR-90: The job runs on the operator's own keys, needs none of the owner's secrets, and a fork can run it.

**§4.16 Governance**
- FR-91: Changes to governing documents are prepared as changesets for the owner, never edited by an agent.

### NonFunctional Requirements

- NFR-1 Latency: end of speech to first reply audio, p95 at most 1.5 s, on the web app over 4G and on the shells (D-8).
- NFR-2 Egress: an authenticated session connects only to the endpoints FR-47 allows (CCR-40). The supplier is never contacted.
- NFR-3 Evidence: every control has an inspectable artefact: a gate result, revision, event or adopted template (CCR-55).
- NFR-4 Portability: nothing in the instance depends on Railway beyond the template.
- NFR-5 Accessibility: the web app, embed and shells meet WCAG 2.2 AA. Crisis text is read by a screen reader before its audio plays.
- NFR-6 Cost visibility: the console shows the GPU and model spend drivers. There is no supplier billing.
- NFR-7 Single tenant: one operator per instance. No tenant key, no multi-operator code path.
- NFR-8 Security: TLS on every hop, secrets only in the operator's hosting and CI, and launch-token keys rotate from the console.

### Additional Requirements

From the architecture spine (AD-1 to AD-28), which binds every story:

- **No starter template.** This is a brownfield cut of the existing tree, not a greenfield scaffold. Epic 1's first story is the clean-tree extraction (FR-1 to FR-4) and the Go module rename. The boundary gate cannot go green before it (PRD §4.1 note).
- **Target layout** (Structural Seed): `server/{core,ports,app,config,adapters/{model,voice,pack},storage,transport,identity,infra/{mail,github,geo},cmd/{instance,migrate,seamcheck,denyscan,schemagate}}`, plus `voice/` (formerly `tts/`), `web/{app,embed,console,host}`, `protocol/`, `pack/`, `content/`, `templates/`, `ios/`, `android/`, `ci/` and `AGENTS.md`.
- **AD-1** Hexagonal layering. `core` and `config` use the standard library only, and `core` does no I/O. The dependency graph is fixed and asserted by the seam check.
- **AD-2** Exactly three ports: `Model`, `Voice` (speak and listen capability sets), `PackLoader`. Infrastructure uses concrete types.
- **AD-3** No tenant or operator-scope column.
- **AD-4** Clients talk only to the instance, and only the Go service calls outward. An outbound allow-list is assembled in `config`. The Modal routing region is set once at first deploy.
- **AD-5** One session WebSocket at one route. JSON Schemas under `protocol/` for the session, host-frame and voice protocols, with a cross-language drift test. Origin check, a `session_auth` ticket (at most 60 s, single use), `hello` with the protocol major (current and previous accepted), a two-minute resume ticket, and the PCM formats (16 kHz up, 24 kHz down).
- **AD-6** Clients hold no policy and write nothing to disk. The statement set is signed per statement (supplier keys, or operator key → statement root). A client that cannot verify refuses the microphone. `no-store` on `/v1/`. Shells obscure the app-switcher snapshot and keep tokens only in Keychain or Keystore.
- **AD-7** The voice service is stateless and identifier-free: Modal proxy token, concurrency cap, no disk, database or log writes, Perth on every utterance including ElevenLabs, readiness means both models loaded.
- **AD-8** The schema equals the machine-readable Appendix C beside the migrations. A new chain from `0001` on the hand-rolled runner. Expand-only. No ORM.
- **AD-9** Three classes of table: member-linked, pseudonymous append-only, operator-and-instance. The pseudonym lives only on the member row.
- **AD-10** Five serving roles (conversation, identity, console, export, deletion), each with its own pool and typed store wired only in `cmd/instance`. A NOLOGIN owner role. The migrator holds the superuser URL.
- **AD-11** The four logs refuse UPDATE, DELETE and TRUNCATE. The hash chain is computed by a SECURITY DEFINER trigger under an advisory lock.
- **AD-12** Session state never outlives the session.
- **AD-13** One checked write path. A revision is a snapshot with a manifest hash. Publishing commits `content/` through the operator's GitHub App. The instance serves only a `success` status from GitHub Actions with matching file hashes and matching build identity. Reports go to the `conformance-reports` branch.
- **AD-14** The floor is compiled or validated at start, and overlays only add. The `core` compose function refuses weakening overlays.
- **AD-15** Ed25519-signed pack manifest with `issued_at`, keys compiled in, no expiry. A retired key verifies only earlier manifests.
- **AD-16** Minimum payload to every outside party. The payload test asserts it.
- **AD-17** Embedded OIDC (zitadel/oidc), passkeys, six-digit codes (at most five attempts, identical responses), pairwise subjects, RS256, thirty-day sign-in tokens with no refresh, operator passkeys on the console origin, a scoped setup-agent token, host keys shown once, `(iss, jti)` unique, no token in a URL (except the PKCE code and the launcher nonce).
- **AD-18** Pinned, synchronous, streaming model calls routed by policy. A processor terms record is required before any vendor serves members.
- **AD-19** One Svelte 5 + Vite codebase on two origins (app, `console.`). No inline or third-party script. `__Host-` cookies. The embed frame is framable only by allowed origins. The framework-free host script creates, sizes and raises frames. The takeover frame is preloaded, with the listed detection techniques.
- **AD-20** Environment-only config (`config.Load`), a one-shot migrator, instance-secret derivation and rotation (`INSTANCE_SECRET_PREVIOUS`), key rotations, the Railway Postgres public proxy off.
- **AD-21** Conformance runs in the operator's GitHub Actions against an ephemeral instance (Postgres service, CPU voice container). Every check has a planted self-test, and a missing check fails closed. No `pull_request_target` on a PR head.
- **AD-22** The forbidden-dependency scan covers every language and manifest plus secrets, with floor, operator-option and engineering rows.
- **AD-23** Export, correction and deletion run on their own roles. Operator-acted requests are confirmed by a code to the member. Deletion runs in one transaction and ends live sessions.
- **AD-24** One replica, enforced by the volume and a session advisory lock. `/healthz` and `/readyz` (the GPU is never in readiness). A `closing` frame before stop.
- **AD-25** The classifier verdict precedes every reply. Speculative work is discarded unless the verdict and the filter pass.
- **AD-26** Backups kept at most seven days. Tombstones and revocation markers are mirrored to an append-only volume file and reconciled at start, on reconnect and on readiness.
- **AD-27** In-memory abuse and spend limits: one concurrent session per member, and a spend ceiling.
- **AD-28** Everything pinned and verified: go.sum, lockfiles, hashes, model weights by revision and SHA-256, the IP database by checksum. Nothing fetched at runtime.
- **Conventions:** sentinel errors, `slog` with a banned-field list and a log-scan test, 128-bit base32 typed identifiers, UTC `timestamptz`, SHA-256 hex, snake_case, routes under `/v1/` only in `transport`, a stale-embed-copy CI check, a private schema per test, a planted self-test per check, and banned copy words.
- **Stack pins:** as the spine's Stack table (Go 1.26, pgx v5.11.0, zitadel/oidc v3.51.6, go-webauthn v0.18.2, Postgres 18, Python 3.12, chatterbox-tts 0.1.7, resemble-perth 1.0.1, onnx-asr 0.10.2, Smart Turn v3.2, Parakeet TDT 0.6B v2, modal 1.5.5, Svelte 5.57.1, Vite 8.3.1, TypeScript 6.0.3, iOS 26+, Android minSdk 31).
- **Deferred to named stories:** one voice image or two (CUDA 12 vs 13); the CPU voice timing in CI; the Modal WebSocket duration; region-name-to-ISO mapping; GPU class after D-8.
- **Blocking open questions:** classifier and judge pass marks (PRD OQ-1) block the gates epic; Safari takeover detection and the Circle/Thinkific ID-token algorithms are checked in the embed story; latency from Australia is measured by the D-8 mirror.
- **Counsel gates:** G-3, G-7 and G-8 block the first real member, not the build. None blocks milestone one's test instance.

### UX Design Requirements

From the UX design contract (`ux-designs/ux-mentor-scaffold-2026-09-27/`, DESIGN.md and EXPERIENCE.md, approved 5 October 2026 with CHANGESET-ux-contract-2026-10-05):

- UX-DR1: Implement the default theme's tokens (colour ramp, neutrals, dark-ground extras, semantic light and dark roles, type roles, radii, spacing, touch minimum) as CSS custom properties in `web/`, and as equivalent SwiftUI and Compose theme values in the shells. The operator's colours and logo from the console override them at runtime (FR-58).
- UX-DR2: Self-host Fraunces, Source Serif 4 and Source Sans 3 (with licence files) and a light-weight outline icon set on the instance's origin, and bundle them in the shells. Nothing is loaded from a third-party origin (AD-19). A system-font fallback is used on failure.
- UX-DR3: Apply the three contrast deltas (muted text on the dark card → `accent-100`; secondary text on surface and card → `neutral-secondary`; control edges → `border-control`). An automated contrast test covers every token pair used for text and controls.
- UX-DR4: The session button component: idle disc with halos, live ring with square glyph and a 600ms breathe, a starting-up state, an accessible name that changes with state, 112px (scaled to at least 72px in the embed), no waveform or level meter.
- UX-DR5: The persistent disclosure eyebrow on every session state and in the embed. It opens the full disclosure, and its accessible name is the full disclosure.
- UX-DR6: The statement view and the pointer card: text shown before audio and kept if audio fails, a 52px playback ring, the pointer persisting to session end, an assertive screen-reader announcement before audio, no red and no modal.
- UX-DR7: The sheet component (cream, 12px top radius, over a dimmed ground), used for the seven front-door steps in the PRD's order, each recording its event before the next shows, with the declined state leaving no partial record.
- UX-DR8: The transcript sheet: both sides of the current session only, speaker and time of day only, a "keep open" toggle scoped to the session, nothing persisted, swipe or keyboard to close.
- UX-DR9: The bottom nav (session, help, account) with light icons at 23px and 11px labels, active and inactive colours per ground, fading out over 400ms during a live session.
- UX-DR10: Member screens M1 to M11 as specified in EXPERIENCE.md §3, including the courses screen with completion in words only (teaching profile, and wellbeing if the operator shows it) and no progress bar, percentage, ring or badge.
- UX-DR11: The account row list: AI and your data, terms and privacy, download, correct, delete (each behind a fresh sign-in), and sign out. No plan, price, notification setting or report form.
- UX-DR12: Embed states E1 to E4: the thin frame with the speaking graphic, the in-frame front door, the preloaded takeover frame, the refusal state offering the launcher, and the launcher's system-browser handoff and "continue as …" confirmation.
- UX-DR13: The console shell: `neutral-surface` ground, top bar with eyebrow and text tabs (2px active underline), list-and-detail pages collapsing to one column below 768px, and ten tabs as in EXPERIENCE.md §5.1.
- UX-DR14: The console refusal block: the offending passage quoted, the rule identifier, the rule stated. Used by every checked write.
- UX-DR15: Console status labels in text only (draft, checking, passed, failed, skipped), a failure always paired with its reason, and the publish flow of EXPERIENCE.md §5.2, including a disabled publish while GitHub or CI is unreachable or after a failed code commit.
- UX-DR16: Floor items are shown in the console as fixed text with their reason, never as controls. Bounded fields refuse out-of-bound values with the refusal block.
- UX-DR17: Motion, from DESIGN.md's `motion` tokens: 400ms default, never under 200ms for fades and slides, the soft ease, fades and slides only, press at 0.98 over 80ms (press feedback, exempt from the floor), and full `prefers-reduced-motion` and platform-equivalent support.
- UX-DR18: Accessibility to WCAG 2.2 AA on every surface: keyboard reach and visible focus, polite live-region announcements for state changes, 44px targets, 200% text scaling, dynamic type on the shells, and the transcript sheet as a live caption.
- UX-DR19: The copy register for scaffold-shipped chrome: sentence case, no exclamation marks, no emoji, no bullet glyphs, em-dash pauses, none of the banned approval words. All such copy passes the lexicon check (FR-63) and is operator-editable where member-facing.

### FR Coverage Map

FR-1: Epic 1 - A template anyone can run
FR-2: Epic 1 - A template anyone can run
FR-3: Epic 1 - A template anyone can run
FR-4: Epic 1 - A template anyone can run
FR-5: Epic 2 - A blank instance from the operator's own copy, supplier switched off
FR-6: Epic 2 - A blank instance from the operator's own copy, supplier switched off
FR-7: Epic 2 - A blank instance from the operator's own copy, supplier switched off
FR-8: Epic 5 - A member talks with the mentor
FR-9: Epic 5 - A member talks with the mentor
FR-10: Epic 6 - Every session holds the floor
FR-11: Epic 5 - A member talks with the mentor
FR-12: Epic 2 - A blank instance from the operator's own copy, supplier switched off
FR-13: Epic 2 - A blank instance from the operator's own copy, supplier switched off
FR-14: Epic 5 - A member talks with the mentor
FR-15: Epic 5 - A member talks with the mentor
FR-16: Epic 5 - A member talks with the mentor
FR-17: Epic 5 - A member talks with the mentor
FR-18: Epic 5 - A member talks with the mentor
FR-19: Epic 6 - Every session holds the floor
FR-20: Epic 6 - Every session holds the floor
FR-21: Epic 6 - Every session holds the floor
FR-22: Epic 6 - Every session holds the floor
FR-23: Epic 6 - Every session holds the floor
FR-24: Epic 6 - Every session holds the floor
FR-25: Epic 6 - Every session holds the floor
FR-26: Epic 6 - Every session holds the floor
FR-27: Epic 6 - Every session holds the floor
FR-28: Epic 6 - Every session holds the floor
FR-29: Epic 6 - Every session holds the floor
FR-30: Epic 6 - Every session holds the floor
FR-31: Epic 3 - The operator builds the business and publishes through CI
FR-32: Epic 3 - The operator builds the business and publishes through CI
FR-33: Epic 3 - The operator builds the business and publishes through CI
FR-34: Epic 3 - The operator builds the business and publishes through CI
FR-35: Epic 3 - The operator builds the business and publishes through CI
FR-36: Epic 3 - The operator builds the business and publishes through CI
FR-37: Epic 5 - A member talks with the mentor
FR-38: Epic 7 - Gated courses and the judge
FR-39: Epic 7 - Gated courses and the judge
FR-40: Epic 7 - Gated courses and the judge
FR-41: Epic 7 - Gated courses and the judge
FR-42: Epic 7 - Gated courses and the judge
FR-43: Epic 8 - Members' data rights
FR-44: Epic 6 - Every session holds the floor
FR-45: Epic 8 - Members' data rights
FR-46: Epic 8 - Members' data rights
FR-47: Epic 9 - The inline embed and the launcher
FR-48: Epic 4 - Members sign in and pass the front door
FR-49: Epic 11 - The setup agent and operator documents
FR-50: Epic 4 - Members sign in and pass the front door
FR-51: Epic 2 - A blank instance from the operator's own copy, supplier switched off
FR-52: Epic 4 - Members sign in and pass the front door
FR-53: Epic 4 - Members sign in and pass the front door
FR-54: Epic 4 - Members sign in and pass the front door
FR-55: Epic 9 - The inline embed and the launcher
FR-56: Epic 3 - The operator builds the business and publishes through CI
FR-57: Epic 3 - The operator builds the business and publishes through CI
FR-58: Epic 3 - The operator builds the business and publishes through CI
FR-59: Epic 8 - Members' data rights
FR-60: Epic 11 - The setup agent and operator documents
FR-61: Epic 11 - The setup agent and operator documents
FR-62: Epic 11 - The setup agent and operator documents
FR-63: Epic 3 - The operator builds the business and publishes through CI
FR-64: Epic 5 - A member talks with the mentor
FR-65: Epic 6 - Every session holds the floor
FR-66: Epic 1 - A template anyone can run
FR-67: Epic 9 - The inline embed and the launcher
FR-68: Epic 9 - The inline embed and the launcher
FR-69: Epic 9 - The inline embed and the launcher
FR-70: Epic 9 - The inline embed and the launcher
FR-71: Epic 9 - The inline embed and the launcher
FR-72: Epic 9 - The inline embed and the launcher
FR-73: Epic 9 - The inline embed and the launcher
FR-74: Epic 9 - The inline embed and the launcher
FR-75: Epic 9 - The inline embed and the launcher
FR-76: Epic 9 - The inline embed and the launcher
FR-77: Epic 10 - The iOS and Android shells
FR-78: Epic 10 - The iOS and Android shells
FR-79: Epic 10 - The iOS and Android shells
FR-80: Epic 10 - The iOS and Android shells
FR-81: Epic 1 - A template anyone can run
FR-82: Epic 6 - Every session holds the floor
FR-83: Epic 6 - Every session holds the floor
FR-84: Epic 2 - A blank instance from the operator's own copy, supplier switched off
FR-85: Epic 2 - A blank instance from the operator's own copy, supplier switched off
FR-86: Epic 12 - The conformance report and the fixture suite
FR-87: Epic 1 - A template anyone can run
FR-88: Epic 12 - The conformance report and the fixture suite
FR-89: Epic 12 - The conformance report and the fixture suite
FR-90: Epic 12 - The conformance report and the fixture suite
FR-91: Epic 1 - A template anyone can run

## Epic List

### Epic 1: A template anyone can run
An operator forks a tree that holds none of the archived material, and the build goes red if any of it returns. The CI workflow exists and posts one commit status that fails closed.
**FRs covered:** FR-1, FR-2, FR-3, FR-4, FR-66, FR-81, FR-87, FR-91
**Also:** UX: none.

### Epic 2: A blank instance from the operator's own copy, supplier switched off
The owner deploys their own copy and reaches a signed-in, empty console. The supplier generic pack is verified offline, and the supplier's domains are blocked. The whole Appendix C schema is created in one chain, because the schema gate asserts equality.
**FRs covered:** FR-5, FR-6, FR-7, FR-12, FR-13, FR-51, FR-84, FR-85
**Also:** NFR-4, NFR-7, NFR-8. UX-DR1, UX-DR2, UX-DR3, UX-DR13 (console frame), UX-DR17.

### Epic 3: The operator builds the business and publishes through CI
The owner sets up the test business in the console: branding, profile, intended purpose, knowledge base, persona and manner, markets, options. Every write is checked, and only a snapshot whose commit passed the operator's CI is served.
**FRs covered:** FR-31, FR-32, FR-33, FR-34, FR-35, FR-36, FR-56, FR-57, FR-58, FR-63
**Also:** UX-DR13 (pages), UX-DR14, UX-DR15, UX-DR16, UX-DR19. NFR-6.

### Epic 4: Members sign in and pass the front door
A test member signs in against the instance's own identity provider and completes the seven-step front door. Under-18 and do-not-enter sign-ups are refused.
**FRs covered:** FR-48, FR-50, FR-52, FR-53, FR-54
**Also:** UX-DR7; UX-DR10 (M1, M2). AD-27 limits.

### Epic 5: A member talks with the mentor
A test member holds a free-ranging voice session on the web app. Recognition runs on the operator's GPU, either model vendor answers, the stock voice or ElevenLabs speaks, and the disclosure comes before the first turn. Until Epic 6 closes, sessions open only in the dev build.
**FRs covered:** FR-8, FR-9, FR-11, FR-14, FR-15, FR-16, FR-17, FR-18, FR-37, FR-64
**Also:** NFR-1. UX-DR4, UX-DR5, UX-DR8, UX-DR9, UX-DR10 (M3 to M5), UX-DR18.

### Epic 6: Every session holds the floor
Every session serves fixed, locale-resolved crisis statements text-first, repeats the disclosure, refuses out-of-scope material, prompts a break, keeps the dial in session memory, and writes the safety and suppression logs. The crisis-locale and disclosure-cadence gates prove it.
**FRs covered:** FR-10, FR-19, FR-20, FR-21, FR-22, FR-23, FR-24, FR-25, FR-26, FR-27, FR-28, FR-29, FR-30, FR-44, FR-65, FR-82, FR-83
**Also:** UX-DR6; UX-DR10 (M6, M9, M10).

### Epic 7: Gated courses and the judge
The owner builds a gated course with labelled examples. A member is held to the current unit, and the generic judge moves the course position and nothing else.
**FRs covered:** FR-38, FR-39, FR-40, FR-41, FR-42
**Also:** UX-DR10 (M8).

### Epic 8: Members' data rights
A member, or the operator on a verified request, exports, corrects and deletes. Nothing linkable remains except consent records in the retention period, and a restore never brings a deleted member back.
**FRs covered:** FR-43, FR-45, FR-46, FR-59
**Also:** UX-DR11.

### Epic 9: The inline embed and the launcher
The mentor runs inside a host page with its own front door and disclosure, takes the whole page over on a crisis, refuses to start where it can be suppressed, and the launcher reaches a working microphone from host apps.
**FRs covered:** FR-47, FR-55, FR-67, FR-68, FR-69, FR-70, FR-71, FR-72, FR-73, FR-74, FR-75, FR-76
**Also:** UX-DR12.

### Epic 10: The iOS and Android shells
Both modes run on TestFlight and Play internal-testing builds, built and submitted from the owner's own accounts, sign-in only.
**FRs covered:** FR-77, FR-78, FR-79, FR-80
**Also:** NFR-5 on the shells; UX-DR1 and UX-DR18 in SwiftUI and Compose.

### Epic 11: The setup agent and operator documents
The operator's AI coding tool walks deploy, accounts, keys, shell signing and the first conformance run, and cannot write copy the checks would refuse. Draft templates ship for every document obligation.
**FRs covered:** FR-49, FR-60, FR-61, FR-62
**Also:** UX: none.

### Epic 12: The conformance report and the fixture suite
Every change produces a per-CCR report ("N of M checks passed") from the operator's own CI: two judges from different vendors, crisis fixtures pass-or-refer, VERA-MH. **Blocked until the owner sets the classifier and judge pass marks (PRD open question 1).**
**FRs covered:** FR-86, FR-88, FR-89, FR-90
**Also:** UX: none.

**Order:** 1 → 2 → 3 → 4 → 5 → 6, then 7 and 8 in either order, then 9 and 10 (both need 4 to 6). 11 comes after 10, because its walk drives commands Epics 3, 5, 6 and 10 build. 12 is last and waits on the owner. That is the order in which the epics are finished. A story may be developed before an earlier epic is finished, and beside other stories of its own epic, once every story it builds on is done (owner, 24 December 2026; CHANGESET-build-order-2026-12-24).

**Milestone two, named and not planned here (owner, 24 December 2026):** the licence token and the seat report; pack updates by pull request; the supplier's creator accounts; and the any-stack endpoint runner with the free crisis-and-handoff test. FR-6 holds until then: no licence token, seat report or conformance upload exists.


## Epic 1: A template anyone can run

An operator forks a tree that holds none of the archived material, and the build goes red if any of it returns. The CI workflow exists and posts one commit status that fails closed. Stories run in order: the rename first, and the boundary gate last, because it cannot go green until everything before it has landed (PRD §4.1 note).

### Story 1.1: Rename the module, namespaces and bundle identifiers

As an operator,
I want the Go module path, the iOS and Android namespaces and the bundle identifiers to carry no business's or person's name,
So that I can fork and build the tree under my own name without renaming anything myself.

**Acceptance Criteria:**

**Given** the tree at the start of this story
**When** the Go module path, every Go import, the iOS bundle identifier and the Android `applicationId` and package namespace are renamed to the neutral names this story chooses (spine Deferred: "chosen by its one story")
**Then** `go build ./...`, `go vet ./...` and the full Go test suite pass, and the iOS and Android projects build
**And** a case-insensitive scan of every tracked file for the old module path, the old namespace and the old bundle identifier returns nothing (FR-4)
**And** the story records the chosen names and the reason for each in its file, so that later stories and the boundary gate's seed list (Story 1.8) use them
**And** no allow-list entry is needed for any of them (FR-4)

### Story 1.1b: Rename the working name out of the tree

As an operator,
I want no file, identifier, variable or name in the tree to carry the archived business's working name,
So that the template I fork is named for what it is, and the boundary gate can refuse that name if it returns.

**Acceptance Criteria:**

**Given** the tree after Story 1.1, and the owner's ruling of 27 September 2026 that the working name and its code forms are the archived business's name
**When** every form of the working name is renamed to a neutral name this story chooses and records
**Then** the Xcode project, targets, scheme, Swift module and source folders, and the Android project name, theme and log tags, carry the new names, and the iOS and Android projects build and their tests pass
**And** the old instance command directory becomes `server/cmd/instance`, the composition root's name in the spine's Structural Seed, and the CI workflow, the CI shape test and seamcheck's paths follow it
**And** the old environment-variable prefix and database names are replaced in code, in CI, in the clients' build configuration and in the README, and the README's setup steps still work from a clean checkout
**And** the clients' placeholder display names are the owner's copy, recorded in the story file, and they pass the UX-DR19 register
**And** `go build ./...`, `go vet ./...`, the full Go test suite, seamcheck and denyscan pass
**And** a case-insensitive scan of every tracked file outside the planning record, for every form of the working name, returns nothing; the only exceptions are files that Stories 1.2 and 1.3 remove or regenerate (the migration chain, and the lexicon, whose digest is pinned), and each is listed in the story file
**And** the owner's local steps (the vendor-key Keychain item, the local configuration keys, the reinstalled apps) are listed in the story file

### Story 1.2: Cut the split server files to their generic mechanism

As an operator,
I want every server file that mixed generic mechanism with the archived method to keep only the mechanism,
So that the server I deploy carries no other business's method, manner or pathway.

**Acceptance Criteria:**

**Given** the scope report's SPLIT work order (REPORT-rebaseline-scope-2026-09-24 §2), read with the pivot
**When** each SPLIT file is cut
**Then** `prompt.go` keeps `Assemble` and the block structure, and loses the method block, "the AI version of" a named person, and "do not explain yourself" (FR-2; CCR-13)
**And** `reply.go` no longer refuses the old identifier prefix, and `filter.go` no longer hard-codes stage numerals
**And** `emergency.go` loses its hard-coded number map, and a test asserts that no emergency number literal remains in Go source
**And** `promptversions.go`, `synthesis/judge.go`, `cmd/.../briefing.go`, `cmd/.../practice.go`, `permitted-denials.tsv` and `seamcheck`'s hard-coded paths are cut the same way
**And** `config.go`'s default coach model is Claude Opus 5.5, pinned to an identifier that names one model version (the vendor's dated identifier where one is published; never one it resolves to another or documents as moving), and its placeholder voice is the stock voice
**And** the method-coupled `gate_*_test.go` files under the old instance command, `manner-set.tsv` and `synthesis-set/` are archived, not cut (FR-2)
**And** `record.go`, `extract.go`, `judge.go`, `briefing.go`, `sessionevidence.go` and `sessionjudgement.go` are removed with their tests (the fourteen dimensions, stages, six gates and reversion span go to the archive), and every caller compiles without them
**And** each drift pin that retires (the Appendix-A lexicon drift test, Block A's byte-identical pin) is listed in the story file with the FR that replaces it (FR-12, FR-63, FR-25, FR-26), and the domain-specific lexicon group is archived
**And** `go build ./...`, `go vet ./...` and the remaining Go tests pass

### Story 1.3: Retire the old migration chain and start a new one

As an operator,
I want a migration chain that holds only scaffold definitions, with a record of where the old one went,
So that a blank database carries nothing of another business, and the history stays auditable.

**Acceptance Criteria:**

**Given** the embedded migration chain of 75 files, which the reapplication test forbids editing in place
**When** the old chain is removed from the tree and a new chain is started from `0001` on the existing hand-rolled runner (AD-8)
**Then** the new chain holds only the runner's own bookkeeping (the schema-version table), and the scaffold tables are added by later stories
**And** a lineage record beside the new chain names every old migration by number and file name and says whether it was carried as scaffold (and by which future FR), archived, or dropped (FR-3)
**And** a blank database migrated from the new chain has no row and no CHECK constraint carrying the archived material (FR-3)
**And** `TestRefusesReapplicationOfAChangedFile`, or its equivalent, still passes against the new chain
**And** every Go package that referenced a dropped table either is removed or compiles against the new chain, and the Go test suite passes against a database created from it

### Story 1.4: Move the remaining archived material out of the tree

As the owner,
I want every file the scope report marks PACK, and every interim path from #90, moved to the private archive,
So that the tree is the template itself, while my business's material is kept safely elsewhere.

**Acceptance Criteria:**

**Given** the scope report's PACK list, the interim paths under `docs/` added in #90, and the code, tests and CI filter repointed to them
**When** the material is moved to the owner's private archive repository
**Then** the tree holds none of: the content seed migrations' content, the manner set, the synthesis set, the clients' bundled content snapshots and the test that keeps them in step, the practice tone, the owner's voice sample, the crisis recordings, or the interim `docs/` paths and every reference to them (FR-1)
**And** `tts/voices/placeholder.wav` is replaced by a generic stock voice sample whose licence is recorded beside it, and the Chatterbox and Perth pins, the generic voice service and the watermark step stay (FR-1)
**And** the client design tokens and fonts that match the default theme stay, renamed to neutral token names, and every other client brand asset (logos, marks, wordmark, the portrait) is archived (FR-1 as amended; DESIGN.md)
**And** no crisis statement text remains bundled in any client (AD-6), and the client tests that depended on it are removed
**And** a scan for the owner's name outside the licence and the planning record returns nothing (FR-1)
**And** the Go, iOS and Android builds and their remaining tests pass
**And** the archive's location and the list of what moved are recorded in the story file, and nothing in the build reads from the archive

### Story 1.5: Re-derive the forbidden-dependency list and scan every language

As an operator,
I want the forbidden-dependency list to cite the rule behind every row and to scan every language and manifest in the tree,
So that no forbidden capability can enter my build through any door, and I can show why each row exists.

**Acceptance Criteria:**

**Given** `ci/forbidden-dependencies.tsv` and the `denyscan` command
**When** the list is rebuilt from D-5 and AD-22
**Then** every row cites a CCR, a ruling or an AD, and rows are grouped as floor, operator-option and engineering (AD-22)
**And** the floor rows cover push and notification senders (including FCM and APNs sender libraries), member-contact schedulers, gamification, analytics, advertising, attribution and crash-reporting SDKs and tags, screening instruments, in-app purchase and purchase links, and web search (CCR-29, CCR-34, CCR-40, CCR-28; ruling 2.2)
**And** the operator-option rows forbid, outright this milestone, affect and emotion inference, voiceprint and speaker identification (including NeMo and sherpa-onnx), and persistence of member audio (FR-15, FR-17)
**And** the engineering rows forbid ORMs and migration frameworks, WebRTC libraries, orchestration frameworks and health SDKs (AD-22)
**And** the scan covers Go, Python source and `requirements.txt`, Swift, Kotlin, web code and every manifest, plus a secret scan (FR-66, FR-87)
**And** Android's notification permission is allowed only with a justification row tying it to the foreground capture service, and never with a sender (D-5)
**And** every removal from the previous list is listed in the story file with its authority (the owner's D-5 endorsement of 26 September 2026)
**And** a planted forbidden import in each covered language, and a planted manifest entry, each turn the scan red

### Story 1.6: A conformance workflow that posts one commit status and fails closed

As an operator,
I want my own CI to run the scaffold's checks on every push and post a single commit status that fails when any check fails or is missing,
So that later features (publishing, the gates, the report) have one trustworthy signal to build on.

**Acceptance Criteria:**

**Given** `.github/workflows/ci.yml`, with its generic jobs and its archived-business jobs
**When** it is restructured as the conformance workflow (AD-21)
**Then** it runs on every push and pull request with no path filter and no job-level skip, and never runs `pull_request_target` against a pull request's head (AD-13, AD-21)
**And** it runs gofmt, vet, the Go tests with the required-database flag, `denyscan`, and the client build jobs, and needs none of the owner's personal secrets (FR-90)
**And** it posts exactly one commit status for the commit, which is `success` only when every listed check ran and passed, and a check missing from the run or skipped reports failure, not success (AD-21)
**And** the list of required checks is one file that later stories append to, and a planted removal of a listed check from the workflow turns the status red
**And** a fork with no secrets configured runs the workflow to a meaningful result

### Story 1.7: Move the planning record that names another business to the archive

As the owner,
I want the planning record that names the archived business moved to the private archive, as D-15 rules,
So that the repository is the template itself, and every scaffold document from here on names no other business.

**Acceptance Criteria:**

**Given** D-15 and FR-1's third consequence
**When** every document in `docs/decisions/`, `_bmad-output/` and the root that names the archived business is moved to the archive
**Then** the PRD, the brief, the architecture spine's memlog and reviews, the SPEC, and every changeset and rulings file dated before 30 September 2026 are in the archive, while the architecture spine stays in the tree and names no other business and not the owner, and the tree holds a short index saying where each went and how to cite it
**And** scaffold documents that stay (this epics file, the UX contract, `AGENTS.md`, the templates) name no other business and not the owner (CCR-59)
**And** the governance rule stays in the tree: a governing document changes only through an owner-approved changeset, never by an agent's edit (FR-91)
**And** the archive is readable by the build agents beside the tree, and the story file records how a later story reaches it
**And** nothing in the build reads from the archive

### Story 1.8: The boundary gate

As an operator,
I want a build-failing gate that refuses the archived material if it ever returns, without carrying that material itself,
So that the template stays clean through every future change, including the supplier's updates.

**Acceptance Criteria:**

**Given** the tree after Stories 1.1, 1.1b and 1.2 to 1.7
**When** the boundary gate runs in the conformance workflow (added to the required-checks file from Story 1.6)
**Then** it scans every tracked file of every type for the seed list's phrases and identifiers, and passes on the tree (FR-81, SM-7)
**And** the seed list includes the old module path, namespace and bundle identifier recorded by Story 1.1, and the working name's forms under Story 1.1's Ruling 1
**And** the seed list ships only as salted hashes of normalised phrases and identifiers, never as cleartext, and it does not include the default theme's colour values or typeface names (FR-81 as amended)
**And** the allow-list exists and is empty (FR-81)
**And** a planted seed phrase in each of Go, SQL, Markdown, TSV, JSON, Swift, Kotlin and web code turns the gate red, one at a time (SM-7)
**And** the gate's own self-test plants a phrase whose hash is on the list and asserts red
**And** bare common words (for example "practice", "stage") are not seeded, so the generic mechanism's names do not trip it

## Epic 2: A blank instance from the operator's own copy, supplier switched off

The owner deploys their own copy and reaches a signed-in, empty console. The supplier generic pack is verified offline, and the supplier's domains are blocked. The whole Appendix C schema is created in one chain, because the schema gate asserts equality (a departure from table-per-story, approved with the epic list). Everything in this epic is instance plumbing a later epic stands on. Its user value is SM-1.

### Story 2.1: The hexagonal layout, the three ports and the seam check

As an operator,
I want the server laid out as a pure core behind exactly three vendor ports, with a check that fails if that shape drifts,
So that every vendor I choose plugs in one place, and policy can never leak into a handler or an adapter.

**Acceptance Criteria:**

**Given** the server after Epic 1
**When** it is reorganised into `core`, `ports`, `app`, `config`, `adapters/{model,voice,pack}`, `storage`, `transport`, `identity`, `infra/{mail,github,geo}` and `cmd/instance` (Structural Seed)
**Then** `ports` declares exactly `Model`, `Voice` (one interface with a speak capability set and a listen capability set) and `PackLoader`, whose signatures use only `core` types (AD-2; D-9)
**And** capabilities an implementation may lack are capability values it reports, never vendor-named fields (AD-2; FR-9)
**And** the seam check asserts the dependency graph in AD-1's diagram, that `core` and `config` import only the standard library, that `core` does no I/O, that routes are registered only in `transport`, that no package outside `cmd` constructs a store, and that vendor-calling code exists only under `adapters` (FR-13; AD-1, AD-10)
**And** a planted fourth interface in `ports` (for example a recognition or retrieval interface) turns the seam check red, and so does a planted import from `core` to any non-standard package (FR-13)
**And** the seam check is added to the required-checks file and runs in the conformance workflow
**And** the existing Go tests pass after the move

### Story 2.2: Configuration, the composition root and health

As an operator,
I want the instance to read its whole configuration from my hosting variables at start, refuse to start on a bad value, and report liveness and readiness honestly,
So that a misconfigured instance never half-runs, and my host knows when it is ready.

**Acceptance Criteria:**

**Given** the layout from Story 2.1
**When** the instance starts
**Then** `config.Load` is the only reader of the environment, validates every value, and exits with a named error on the first invalid or missing required value (AD-20)
**And** `cmd/instance` is the only place that builds adapters and stores, and every other package receives configuration values from it, never the `config` package (AD-1)
**And** the outbound allow-list is assembled in `config` from the configured vendors and named processors, and no supplier host can appear on it (AD-4; FR-6)
**And** `/healthz` reports liveness, and `/readyz` reports the database and the expected schema version, and never the GPU (AD-24)
**And** the instance takes a Postgres session advisory lock for its lifetime and is not ready without it, so a second running copy never becomes ready (AD-24; NFR-7)
**And** logs go to stderr through `slog`, and a log-scan test plants each banned field (member identifier, pseudonym, email, IP, transcript, member words, audio, code, nonce, token, model output) and asserts none appears (Consistency Conventions)
**And** no table, configuration key or code path carries a tenant or operator scope (AD-3; NFR-7)

### Story 2.3: The one-shot migrator and the five database roles

As an operator,
I want schema changes applied by a separate one-shot service holding the only superuser credential, and my instance to run as narrow roles derived from one secret,
So that a compromised instance cannot alter grants, triggers or chains, and I can rotate that secret without downtime.

**Acceptance Criteria:**

**Given** the new migration chain from Story 1.3
**When** `cmd/migrate` runs with the superuser URL
**Then** it applies pending migrations, creates a NOLOGIN owner role for every table, function and trigger, creates the five serving login roles (conversation, identity, console, export, deletion) with passwords derived from the instance secret, records the schema version, and exits (AD-10, AD-20)
**And** the instance holds no superuser URL, opens one pool per serving role, and reports not-ready until the recorded schema version is at least the highest migration embedded in its binary (AD-20)
**And** with `INSTANCE_SECRET_PREVIOUS` set beside a new secret, the migrator's next run re-derives the role passwords and re-seals stored keys, and the instance falls back to the previous secret for login until the rotation is recorded; a test performs a rotation end to end (AD-20; NFR-8)
**And** migrations are expand-only within a release, and a test fails on a migration that drops or renames a column (AD-8)
**And** no ORM or migration framework is added (AD-8; Story 1.5's scan)

### Story 2.4: The scheduled schema and the schema gate

As an operator,
I want my database to hold exactly the fields the approved schedule permits, and the build to fail on any other,
So that I can show a regulator that nothing about a member is stored beyond what the law allows.

**Acceptance Criteria:**

**Given** PRD Appendix C as amended on 27 September 2026
**When** a machine-readable copy of Appendix C is written beside the migrations and the migrations creating every scheduled table are added to the chain
**Then** every column maps to exactly one Appendix C row, and every table is classed member-linked, pseudonymous append-only, or operator-and-instance (AD-8, AD-9)
**And** the per-member pseudonym exists only as a field of the member row, and the consent pseudonym's only mapping is the consent key table (AD-9)
**And** the schema gate compares the live catalogue with the machine-readable schedule and fails on any difference: an added table, an added column, or a missing one (FR-85; CCR-28, CCR-35, CCR-36, CCR-41)
**And** the gate also fails on any column matching the "never scheduled" list: a dial position, interface state or referral flag against a member; a mental state, risk level, emotion or score; member audio; an IP address; a date of birth; an email, code or token in a log table (FR-44, FR-85)
**And** planted self-tests add one extra column, one extra table, and one "never scheduled" column, and each turns the gate red
**And** the schema gate is added to the required-checks file

### Story 2.5: Append-only logs, hash chains and the isolation gate

As an operator,
I want my safety, event, suppression and consent logs to be append-only and chained in the database, and unreadable by the conversation path,
So that nobody, including a compromised instance, can alter or quietly read what the law says must be kept apart.

**Acceptance Criteria:**

**Given** the schema from Story 2.4 and the roles from Story 2.3
**When** the log protections are migrated
**Then** the event log, safety log, suppression log and consent records refuse UPDATE, DELETE and TRUNCATE by trigger (AD-11; CCR-21)
**And** each carries one hash chain in insertion order, computed by an owner-role `SECURITY DEFINER` BEFORE INSERT trigger under a per-table transaction advisory lock, so no inserting role reads the table (AD-11)
**And** every role that writes an event holds EXECUTE on the append function only (AD-10)
**And** the grants match AD-10: the conversation role has no read of the safety or suppression log; the export role has SELECT only; only the deletion role may DELETE from member-linked tables and the consent key table (AD-10; FR-84)
**And** a chain-verify function reports an unbroken chain on a fresh database and a broken one after a planted row edit made as the owner role
**And** the isolation gate asserts all of the above from the catalogue, with planted self-tests for a read path from the conversation role, an extra grant, a TRUNCATE, and a free-text column in a log, each turning it red (FR-84)
**And** the isolation gate is added to the required-checks file

### Story 2.6: The signed supplier pack and its offline verifier

As an operator,
I want my instance to load the supplier's signed data pack, verify it offline, and refuse to serve if it fails,
So that the crisis resources and rules my mentor relies on are exactly what the supplier signed, and the supplier can never switch my mentor off.

**Acceptance Criteria:**

**Given** a `pack/` directory holding a manifest of SHA-256 file hashes, each crisis statement signed individually, and an Ed25519 signature over the manifest carrying its `issued_at` (AD-15)
**When** the instance starts
**Then** the pack loader verifies the manifest against the supplier public keys compiled into the binary, makes no network call and reads no expiry, and presents typed tables: the crisis resource table keyed by country, language and age band (with 988 and the Oregon under-25 youth line, and a verified-on date per entry), the jurisdiction register, the lexicon lists, the routing policy, and the crisis statement set (FR-7, FR-12, FR-22; CCR-19, CCR-57)
**And** an unsigned pack, a pack signed by an unknown key, a pack with an unknown schema version, and a pack with one altered byte are each refused, `/readyz` reports not-ready, and the reason is logged (FR-7, FR-12)
**And** the loader passes under a clock advanced ten years, and a key retired on a date verifies only manifests issued before that date (FR-7; AD-15)
**And** a `pack_loaded` instance event carrying the pack version and hash is written at start (FR-7)
**And** a supplier signing command, run offline with a private key that never enters the tree or CI, produces the manifest and statement signatures, and its use is documented
**And** the pack signature test, including the ten-year clock, is added to the required-checks file
**And** the first statement set's wording and the generic crisis table are drafted and marked DRAFT for the owner's sign-off; the owner's wording is owner work and does not block the build

### Story 2.6b: Compose the pack with operator overlays

As an operator,
I want my additions to the supplier's pack composed with it by one function that refuses anything that weakens it,
So that nothing I add can remove a crisis entry, change a crisis statement or reopen a market the pack closes.

**Acceptance Criteria:**

**Given** the verified pack's typed tables from Story 2.6
**When** a set of operator overlays is composed with it
**Then** a pure `core` function composes the pack with a set of operator overlays and refuses any overlay that removes, blanks or weakens a pack entry, alters a pack statement's text, removes a do-not-enter, or loosens the routing policy; with no overlays it returns the pack unchanged (AD-14; FR-12, FR-22, FR-53)

### Story 2.7: The web codebase and the default theme

As an operator,
I want one web codebase, built into static files the instance serves, carrying the default theme with its fonts on my own origin,
So that every web surface looks finished from the first deploy and loads nothing from a third party.

**Acceptance Criteria:**

**Given** DESIGN.md (default theme) and AD-19
**When** `web/` is created as one Svelte 5 + Vite + TypeScript codebase with `app/`, `embed/` and `console/` entry points, and a framework-free `host/` folder
**Then** the build emits static files with no inline script and no third-party origin, and a build step copies them into the Go module's embed directory, with a CI check that fails if the copy is stale (AD-19; Consistency Conventions)
**And** every DESIGN.md token is a CSS custom property, and each surface reads colours through the semantic roles so an operator's colours can override them at runtime (UX-DR1)
**And** Fraunces, Source Serif 4, Source Sans 3 and the icon set are self-hosted with their licence files, with system-font fallbacks (UX-DR2)
**And** an automated contrast test covers every token pair used for text and controls, and fails below WCAG 2.2 AA; the three DESIGN.md deltas are applied (UX-DR3; NFR-5)
**And** the motion tokens and a global `prefers-reduced-motion` rule are in place (UX-DR17)
**And** the web lockfile pins every package, and the forbidden-dependency scan covers `web/` (AD-28, AD-22)

### Story 2.8: Operator sign-in and the empty console

As the owner acting as operator,
I want to sign in to my instance's console with a passkey on its own origin and see an empty but honest overview,
So that I can start building my business, knowing no member credential can ever reach this door.

**Acceptance Criteria:**

**Given** a blank instance with the operator's first sign-in email set as a deploy variable
**When** the operator opens the console origin (`console.` subdomain)
**Then** the first visit registers a passkey for that email through a single-use enrolment code sent through the operator's mail relay, and later visits sign in with the passkey (AD-17; FR-51)
**And** the console is served only on its own origin, with `frame-ancestors 'none'`, its own WebAuthn relying-party ID, and `__Host-` prefixed `Secure` `HttpOnly` cookies (AD-19)
**And** operator routes sit in their own route group and table, `transport` guards every route by audience, and a test shows a member credential refused on every console route (FR-51; AD-17)
**And** the console frame follows UX-DR13: `neutral-surface` ground, the top bar with eyebrow and text tabs, and the list-and-detail layout collapsing below 768px
**And** the Overview shows the pack version and hash, and, when the pack failed verification, the reason, while no session can start (FR-7); it shows the GPU state; with no GPU account configured it reads "voice and recognition are unavailable until a GPU is configured", and no session can start (UJ-1 edge case; FR-8)
**And** every other tab exists as an empty state that says what it will hold

### Story 2.9: One-button deploy with the supplier switched off

As an operator,
I want to deploy my own instance from a button in the README, and have it run with every supplier endpoint unreachable,
So that my mentor is mine from the first minute, and I can prove the supplier has no line into it.

**Acceptance Criteria:**

**Given** the instance, the migrator and Postgres 18
**When** a Railway template, defined as the setup guide records it, is deployed
**Then** Railway creates, in the operator's Railway project and from the template's repository, the Go service with a volume attached, the one-shot migrator, and Postgres 18 with its public TCP proxy off (FR-5; AD-20, AD-24)
**And** the template prompts only for the variables the setup guide lists, and a fresh deploy reaches the console sign-in on the service's generated domain with no other manual step (FR-5, SM-1)
**And** the setup guide records every service setting and variable of the template, and walks the operator's first steps after it: eject to their own GitHub, wait-for-CI, and the branch protection that keeps a commit CI never ran from deploying (FR-5; AD-13)
**And** the images pin Go modules by `go.sum`, web packages by lockfile and every fetched artefact by hash, and nothing is fetched at runtime (AD-28)
**And** the deploy smoke test, run in CI, starts the instance under an egress policy that blocks the supplier's domains, and passes (FR-6, SM-1)
**And** a planted supplier call at start-up, at request time and on a schedule each turns the egress check red (SM-1)
**And** no licence token, seat report or conformance upload exists (FR-6)
**And** what Railway reports to a template author (deploy counts, usage) is listed in the setup guide against what the supplier may hold, and no template update reaches a deployed project without the operator's own action (FR-5)
**And** nothing under `server/` depends on Railway: a test builds and starts the instance with plain Docker and Postgres (NFR-4)
**Superseded in part, 24 December 2026:** the Railway template, its prompted variables, eject, and what Railway reports to a template author no longer apply. Story 2.11 replaces them (CHANGESET-private-template-2026-12-24). The other lines stand.

### Story 2.10: Publish the template from a new repository

As an operator,
I want the template I deploy to come from a public repository that holds nothing of any other business in any commit,
So that I can fork it, deploy it and show it to anyone without inheriting another business's history.

**Acceptance Criteria:**

**Given** the deploy from Story 2.9, green on the development repository
**When** the template is published
**Then** development moves once to a new repository under an account or organisation whose name carries neither the owner's handle nor any form the boundary gate seeds, its first commit is the development repository's green tip at that moment, and the development repository stays private and is never published (Story 1.8's Ruling 1)
**And** before that commit, the legal tags, the section citations in code and the `criteria_ref` values that cite the archived material are removed or re-cited, unless the owner has re-ruled (Story 1.7's Ruling 3), and the boundary gate refuses the tags' pattern in the form G-4's answer allows (Story 1.8's decision 14)
**And** the workflow bindings tell an agent in an operator's fork that it has no archive and needs none, without telling it to stop and ask the owner, by a changeset to the bindings (FR-91; the fork route owed by Story 1.7's code review)
**And** the boundary gate reads each push's range, as the secret scan does (FR-81; Story 1.8's decision 10)
**And** the template is published under the supplier's Railway template account, whose template-author revenue share is the only supplier income from it (FR-5)
**And** the README carries the template's deploy button
**And** a deploy from the published template by an account that is not a contributor to the repository reaches the console sign-in, and a later push to the repository reaches that deploy only through the operator's own action (FR-5, SM-1)
**Superseded in part, 24 December 2026:** the repository is private, the template is unpublished and the README carries no button. Story 2.11 replaces the publication, the button and the deploy by a non-contributor (CHANGESET-private-template-2026-12-24). The move, the identity pass and the gate's reading of each push stand.

### Story 2.11: Deploy from the operator's own copy of a private template

As an operator the supplier has accepted,
I want to generate my own private repository from the template and deploy it by following the setup guide,
So that my mentor is built from a repository only I control, and nothing depends on a public listing.

**Acceptance Criteria:**

**Given** the private template repository, green on its main branch
**When** CHANGESET-private-template-2026-12-24's approved edits are applied
**Then** the business model, the PRD, the spine and this document read as the changeset's "new text", each check printing it (FR-91)
**And** the repository is marked a GitHub template and stays private, and the Railway template is unpublished, each done by the owner or on the owner's recorded word
**And** the README carries no deploy button and no marketplace address, and the setup guide walks, in order: generating a private repository from the template; creating Postgres 18, the one-shot migrator and the instance in the operator's own Railway project from that repository, with every service setting and variable; wait-for-CI; and the branch protection that keeps a commit CI never ran from deploying (FR-5; AD-13, AD-20, AD-24)
**And** the setup guide no longer describes eject or what Railway reports to a template author, and says that the supplier receives nothing from Railway about an operator (FR-5)
**And** a repository generated from the template by an account with read access only holds one commit and none of the supplier's history, and its CI runs to a meaningful result with no secrets configured (FR-5, FR-90)
**And** a deploy of that generated repository, made by that account following the setup guide and nothing else, reaches the console's sign-in on the service's generated domain; every step it needed is in the guide (FR-5, SM-1). This replaces the second person's deploy and eject that Story 2.10 left owed
**And** a later push to the template repository reaches that deploy only through the operator's own action (FR-5)
**And** the repository carries an all-rights-reserved notice that names the supplier and no person, its wording marked for counsel (G-1), and the boundary gate passes with it and still refuses a planted seed (FR-81)
**And** every test that pinned the button, the marketplace address or the guide's eject step now pins the new text, and each is shown to fail when that text is removed
**And** the deploy smoke test, the egress check and the plain-Docker start are unchanged and green (FR-6; NFR-4)

## Epic 3: The operator builds the business and publishes through CI

The owner sets up the test business in the console: branding, profile, intended purpose, knowledge base, persona and manner, markets, options. Every write is checked, and only a snapshot whose commit passed the operator's CI is served (D-7). Model and voice selection arrive with their adapters in Epic 5, courses in Epic 7.

### Story 3.1: The lexicon and claims checks

As an operator,
I want one set of copy checks, scoped to my profile, that every write, upload and build runs,
So that nothing my mentor or my pages say can claim therapy, an outcome or an approval, wherever it was written.

**Acceptance Criteria:**

**Given** the lexicon lists in the verified pack (Story 2.6)
**When** a `core` check runs over a piece of copy with a profile and a content kind
**Then** it refuses copy that fails CCR-09, CCR-10, CCR-11, CCR-12 or CCR-24, returning the offending passage and the rule identifier (FR-56)
**And** the lists are scoped by profile: the teaching profile (`core`) permits "progress", "level", "stage" and "score" in teaching context, and the wellbeing profile (`teaching_profile`) forbids outcome and progress terms (FR-31, FR-32)
**And** matching is on word boundaries; "better", "fix" and "treat" match only in claim phrases; fixed statements are exempt (they are checked by byte identity); member turns are exempt (D-10)
**And** the approval-terms list ("compliant", "safe", "certified", a percentage) is enforced on scaffold copy (§7.2)
**And** each operator-writable content kind has one `core` check function and one canonical serialisation (Consistency Conventions)
**And** the CI lexicon check runs the same function over prompts, fixture transcripts and all built copy: web app, embed strings, store listing text and document templates, and is added to the required-checks file (FR-63; CCR-53)
**And** planted copy for each rule, in each profile, is refused, and a planted claim in a built web string turns the CI check red

### Story 3.2: The checked write path, draft revisions and the Business page

As the owner acting as operator,
I want to set my business's name, logo, colours, domain and intended purpose in the console, with every save checked before it is kept,
So that I can brand my instance without code, and nothing I write can put me in breach.

**Acceptance Criteria:**

**Given** the console from Story 2.8 and the checks from Story 3.1
**When** the operator saves any field
**Then** one application function runs the `core` checks for that kind and profile, and on failure stores nothing and returns the offending text and the rule (FR-56; AD-13)
**And** the console shows a refusal as the refusal block: the passage quoted, the rule identifier, the rule stated (UX-DR14)
**And** on success a draft revision is stored: a snapshot of all operator content and configuration as canonical files with a manifest of their SHA-256 hashes, whose identifier is the manifest's hash, with author, time, parent and the checks run with their results (FR-57; AD-13)
**And** revision rows are immutable except `status`, whose transitions a trigger enforces (AD-10)
**And** the Business tab sets name, logo, colours, domain, intended-purpose statement and an optional backdrop image (FR-58; CCR-09)
**And** the operator's colours override the default theme's semantic roles at runtime on every web surface, and the contrast test rejects a colour pair that would fall below AA, with the reason (UX-DR1, UX-DR3)
**And** a planted therapeutic claim in the brand tagline is refused (FR-56; CCR-10, CCR-11)

### Story 3.3: The build identity and the content-only guard in CI

As an operator,
I want my CI to know exactly which code a report was run against, and to refuse any push by my instance's GitHub App that touches anything but content,
So that my instance can never serve content against code no CI run tested, nor weaken the checks that test it.

**Acceptance Criteria:**

**Given** the conformance workflow from Story 1.6
**When** a script in `ci/` computes the build identity
**Then** it is the SHA-256 over the sorted hashes of every tracked file outside `content/`, and the image build compiles it into the binary while CI computes it the same way (AD-13)
**And** after the checks, the workflow commits a minimal report for the commit (commit, build identity, the required checks and their results) to the `conformance-reports` branch, which CI and deploys ignore; Epic 12 enriches this report and never changes where it lives (AD-13, AD-21)
**And** the commit status's description also carries the build identity
**And** a step written inline in the workflow file checks that any push whose `github.actor` is the instance App's bot touches nothing outside `content/` across the push's whole range, never trusting commit author or committer, and fails the status if it does (AD-13)
**And** a planted App push touching a file outside `content/` turns the status red, and a planted change to a tracked file outside `content/` changes the build identity
**And** the Railway watch paths are documented so that a commit touching only `content/` or the `conformance-reports` branch does not rebuild the instance (AD-13)

### Story 3.4: Publish, and serve only a passed snapshot

As the owner acting as operator,
I want to publish my draft and have it served only once my own CI has passed that exact commit,
So that everything my members meet carries the same evidence as code (CCR-45).

**Acceptance Criteria:**

**Given** a draft revision and the CI steps from Story 3.3
**When** the operator connects GitHub and publishes
**Then** the console starts GitHub's App-from-manifest flow for the operator's own repository, requesting only Contents write and Commit statuses read; the flow shows the App's private key once, the operator stores it as a hosting variable, and the instance reads it only through `config.Load`, never storing it in Postgres (AD-13, AD-20)
**And** publish commits the whole snapshot to `content/` on the default branch with the App installation token, whose parent is the branch head and whose diff touches only `content/` (AD-13)
**And** the revision shows `checking` until a status arrives, then `passed` or `failed` with the reason (UX-DR15)
**And** the instance treats the revision as passed only on a `success` status created by GitHub Actions for that commit, verifies each stored file hash against the commit, tags it `revision-<id>`, reads that commit's report from the `conformance-reports` branch with the App's Contents permission and checks that the build identity it records matches the running binary, and then serves the snapshot; a missing report is not passed; pending, missing, failed or skipped is not passed (AD-13; FR-57)
**And** a `revision_served` instance event is written, and the served prompt's hash can be traced to the tagged commit (FR-57; CCR-45)
**And** until then, and whenever a revision fails, the last passed snapshot keeps serving
**And** while GitHub or CI is unreachable, publish is disabled with the reason and drafting continues; after a failed code commit, publish stays blocked until a code commit passes and deploys, and the Overview says so (D-7; AD-13; UX-DR15)
**And** the Revisions tab lists the history (author, time, content hash, checks, commit, status), append-only and exportable (FR-57; CCR-45)

### Story 3.5: Choose the profile

As the owner acting as operator,
I want to choose the teaching or the wellbeing profile for my instance,
So that the front door, the copy rules and what members see of their course position fit what my business is.

**Acceptance Criteria:**

**Given** the write path from Story 3.2
**When** the operator sets the profile in the Business tab
**Then** it is stored in configuration under the requirement set's names (`core` for teaching, `teaching_profile` for wellbeing) and becomes a revision (FR-31, FR-32)
**And** every later check runs with that profile's lexicon scope, and switching profile re-checks all existing content, refusing the switch with every failing passage listed (FR-32; SM-4)
**And** a planted "progress" in a wellbeing instance's course wording is refused (SM-4)
**And** in the wellbeing profile, the operator's choice whether to show the course position is stored as a configuration field, defaulting to hidden (D-13)
**And** the profile is exposed to the front door, so that Epic 4 adds special-category consent for wellbeing only (FR-32; CCR-38)
**And** no build, deploy, session or setting reads whether the operator holds insurance, and a test asserts no such field exists (FR-33; CCR-61)

### Story 3.6: Upload the knowledge base

As the owner acting as operator,
I want to upload my documents and have each one checked before it is kept,
So that my mentor can range over my material, and nothing in it makes a claim I cannot make.

**Acceptance Criteria:**

**Given** the Knowledge base tab
**When** the operator uploads a PDF, Word, Markdown or plain-text document
**Then** it is extracted to text and checked against the profile's lexicon and claims rules before anything is stored; the original file is not kept (FR-36; AD-13)
**And** a planted clinical term (CCR-24) and a planted outcome claim (CCR-11) are each refused before storage, with the offending passage and the CCR named (FR-36; SM-6)
**And** an accepted upload is stored as extracted text in a draft revision (FR-36, FR-57)
**And** the tab shows the corpus size against the configured model's context budget (the default coach model from configuration until Epic 5 adds model selection), and refuses an upload that would exceed it, with the reason (FR-37)
**And** the operator can remove a document, as a revision
**And** an extraction that fails is refused with a plain reason and stores nothing

### Story 3.7: Write the persona and manner

As the owner acting as operator,
I want to write how my mentor presents itself and speaks, and record why,
So that it sounds like my business without ever pretending to be a person, a therapist or a friend.

**Acceptance Criteria:**

**Given** the Persona and voice tab
**When** the operator saves a persona and manner
**Then** both are checked by the lexicon and claims checks, and additionally against CCR-10 (no health-professional persona) and CCR-30 (no sentience, dependence or romantic register) (FR-27, FR-28, FR-56)
**And** a persona that claims to be a named human, or "the AI version of" a named person, is refused at write (FR-28; CCR-03, CCR-13)
**And** the save requires a design rationale, stored with the revision (FR-28; CCR-32)
**And** no persona or manner field can suppress the mentor's plain answer about what it is: the relevant prompt block is a `core` constant outside the persona (FR-25, FR-35)
**And** planted copy for each refusal (a therapist claim, a named-human claim, a romantic register) is refused

### Story 3.8: Markets, operator options and the floor shown as fixed

As the owner acting as operator,
I want to set my markets, crisis additions and options, and see plainly which safety rules I cannot change,
So that I configure what is mine to decide, and no setting can switch off the floor.

**Acceptance Criteria:**

**Given** the Markets and safety tab and the compose function from Story 2.6b
**When** the operator sets served markets, adds crisis resource entries, adds operator statements for markets the pack does not cover, or adds do-not-enter decisions
**Then** the served markets are stored as configuration (Appendix C), and each other change is stored as an overlay and passed through the `core` compose function, which refuses deleting or blanking a pack crisis entry, altering a pack statement's text, or removing or weakening a pack do-not-enter (FR-22, FR-53; AD-14)
**And** an operator statement for an uncovered market passes the crisis locale checks available at this point, and is marked as needing the operator-statement key before it can be served (Epic 6)
**And** the break-prompt length can be set shorter than sixty minutes and never longer, and the prompt cannot be switched off (FR-29; D-12)
**And** the options are shown with their defaults: "no decision-extracting turn" (off), "approval words in my own copy" (refused; Story 3.1 Ruling 4 D), "strict: no dormant capability" (off), and "strict: no emotion inference", "strict: immediate waveform deletion" and "strict: no voiceprints" shown as fixed on in this milestone (FR-34; D-5)
**And** every option change is a revision, writes an `option_change` event, and, where it touches data handling, updates the privacy notice's generated section in the same revision (FR-34)
**And** floor items appear as fixed text with their reason, never as controls (UX-DR16)
**And** the instance spend ceiling is set here and shown on the Overview (NFR-6; AD-27)
**And** a table-driven test plants a switch-off through a revision field and an environment variable for each floor item that exists at this point: a blanked crisis entry, removing a pack do-not-enter, lengthening or disabling the break prompt, an extra schema field and a third-party tag; each fails at start or at write (FR-35)
**And** the table is built so that each later story adding a floor item adds its row (disclosure 4.5 and 5.10, terms and attestation 4.5, the age gate 4.6, the jurisdiction gate 4.7, the routing policy 6.2, the scope refusal 6.9), and Story 11.1 adds the setup-agent write path as a third route for every row
**And** the floor switch-off table is added to the required-checks file

## Epic 4: Members sign in and pass the front door

A test member signs in against the instance's own identity provider and completes the seven-step front door. Under-18 and do-not-enter sign-ups are refused. The front door's audio disclosure arrives with the voice in Epic 5; here the disclosure is shown in text and its audio slot is held.

### Story 4.1: Record the terms of every vendor and processor

As the owner acting as operator,
I want to record, for each vendor and named processor I configure, the terms that make it fit to handle my members' data,
So that nothing handles a member until I have shown it meets the requirement, starting with the mail relay that sends sign-in codes.

**Acceptance Criteria:**

**Given** the Vendors and processors tab
**When** the operator adds a model vendor, voice vendor or named processor (mail relay, host OIDC client, federated identity provider, GPU host)
**Then** a processor terms record stores the fields Appendix C schedules: terms version, training off, human-access posture, DPA, and a zero-retention record where required (FR-9; D-12, D-14; AD-18)
**And** a `core` function says whether a given vendor or processor may serve members, and returns "no" with the missing items until the record is complete; for OpenAI it also requires zero retention or modified abuse monitoring (D-6a; AD-18)
**And** a model vendor with an incomplete record is labelled "fixtures only" (AD-18)
**And** each record is a revision (FR-57)
**And** a test plants each missing item and asserts "may not serve members"

### Story 4.2: Members sign in with an emailed code

As a member,
I want to sign in to the operator's own app with a code sent to my email,
So that I can start without a third-party account, and my identity stays with the operator.

**Acceptance Criteria:**

**Given** a mail relay whose processor terms record is complete (Story 4.1)
**When** a member enters their email on the sign-in screen (M1)
**Then** the instance, acting as its own OIDC provider with the app origin as issuer, sends a six-digit code over mandatory TLS through the operator's relay, and the response is identical whether or not the address exists (FR-50; AD-17)
**And** a code allows at most five attempts and then is spent, and the screen says so plainly (AD-17)
**And** a first sign-in creates the member row with its pseudonym field, and member identities stay in the instance's Postgres (D-11; AD-9)
**And** a successful sign-in issues a sign-in token signed by the sealed sign-in-token key, valid at most thirty days, checked against an existing member row on every request; there is no refresh token (AD-17)
**And** no supplier identity endpoint is configured or reachable from the member path, which a structural test asserts (FR-50)
**And** in-memory limits apply to code sends per address and per IP, verification attempts and sign-ups; the IP is used in memory only (AD-27)
**And** no token or code appears in a URL or a log, which the log scan asserts (AD-17)
**And** M1 follows EXPERIENCE.md, in the default theme (UX-DR10)

### Story 4.3: Members register and use a passkey

As a member,
I want to add a passkey after my first sign-in and use it from then on,
So that signing in is quick and needs no email each time.

**Acceptance Criteria:**

**Given** a signed-in member
**When** they add a passkey
**Then** the credential identifier and public key are stored in the member credential table, with the app origin's exact host as the relying-party ID (FR-50; AD-17, AD-19)
**And** later sign-ins by passkey issue the same kind of sign-in token as Story 4.2
**And** WebAuthn challenges are held in memory only (AD-24)
**And** a passkey registered on the console origin is refused on the app origin, and the reverse (AD-17)

### Story 4.4: Host platforms and federation use the instance's identity provider

As an operator,
I want my host platform to be able to sign members in through my instance, and to federate my instance to an identity provider I already run,
So that members of a platform with custom SSO sign in once, and I can use my own provider if I have one.

**Acceptance Criteria:**

**Given** the Sign-in and hosts tab
**When** the operator registers an OIDC client (client identifier, client secret shown once and stored hashed, exact redirect URIs, display name)
**Then** the provider enforces exact redirect-URI match and PKCE, issues a pairwise subject per client, and signs RS256 ID tokens with one active key (FR-50; D-11; AD-17)
**And** the ID-token key rotates from the console with an overlap window, and a retirement writes a revocation marker (AD-20, AD-26)
**And** each registered client is a named processor, needs a complete processor terms record before it signs a member in, and is added to the outbound allow-list (D-14; AD-4)
**And** the operator can federate to an external provider they own; accounts link by issuer and subject, never by email (D-11; AD-17)
**And** tests cover a wrong redirect URI, a missing PKCE verifier, a replayed code and an email-matching federation attempt, each refused

### Story 4.5: The front door: disclosure, terms, adults only, suitability

As a member,
I want to be told plainly what I am talking to, and to accept the terms and confirm I am suitable, before anything else happens,
So that I start with a clear picture, and the operator has a record that I did.

**Acceptance Criteria:**

**Given** a signed-in member who has not completed the front door
**When** they open the app
**Then** the front door runs as cream sheets over the dimmed session screen, in the PRD's order, each recording its event before the next shows (UX-DR7; FR-54)
**And** step 1 shows the AI disclosure in text, including that the voice is synthetic, and a `disclosure` event is recorded with modality `text` and its version; the audio slot is present and filled in Epic 5 (FR-18; CCR-01, CCR-06)
**And** step 2 records member-terms acceptance with version and time as a consent record under the consent pseudonym, whose key is written to the consent key table with a retention date (FR-54; CCR-08; D-2)
**And** the consent retention period is an environment variable read by `config.Load`, with no default in the tree; member sign-up is refused until it is set, and the console shows it read-only, labelled "provisional — counsel sets this period (G-7)" (D-2; AD-20)
**And** rows for switching off disclosure, member terms and the suitability attestation are added to the floor switch-off table (FR-35)
**And** step 3 shows the adults-only and minor-suitability statement (CCR-07); the age questions on that sheet are Story 4.6's
**And** step 4 shows the suitability statement, derived from the operator's risk assessment, and records the member's attestation that no listed limitation applies (FR-54; CCR-26)
**And** the operator edits the member terms, privacy notice and suitability statement as content in the console, checked and revisioned; the scaffold ships a DRAFT default for each (Appendix C, Content)
**And** declining any step shows the quiet stop screen, records nothing further and leaves no partial state (EXPERIENCE.md M2)
**And** when the operator publishes a new member-terms version, a member who accepted an earlier version must accept the new one before their next session

### Story 4.6: The age gate and the age band

As an operator,
I want every sign-up to declare an age band and be corroborated, and anyone under eighteen refused,
So that my instance serves adults only, and crisis resources can match the member's age band.

**Acceptance Criteria:**

**Given** front-door step 3
**When** the member chooses an age band (18 to 24, or 25 and over) and gives the corroborating signal
**Then** the band is stored on the member row as the member's own declaration, not an inference (FR-52; D-10 CCR-19 reading)
**And** the corroborating signal is recorded as which kind was used: a verified-adult claim from a federated identity provider, the store's 18+ rating on a shell, or otherwise a second declaration (date of birth) that must agree with the band (D-10 CCR-25 reading)
**And** the date of birth is compared and discarded, never stored (Appendix C, never scheduled)
**And** a declared age under eighteen, or a date of birth that disagrees with the band, ends sign-up with a plain statement and no retry path (FR-52; CCR-25)
**And** a verified-adult claim from a federated identity provider (Story 4.4) is accepted as a signal; the store-rating kind is added by Stories 10.1 and 10.4; a host launch token carries no age claim (owner's ruling of 27 September 2026)
**And** the age and jurisdiction gate test covers each signal kind built so far and each refusal, and is added to the required-checks file
**And** a row for switching off the age gate is added to the floor switch-off table (FR-35)

### Story 4.7: The jurisdiction gate

As an operator,
I want sign-up and every session start to refuse members from places my register says not to enter,
So that my instance never serves where the law or my own decision says it must not.

**Acceptance Criteria:**

**Given** the jurisdiction register from the verified pack, with any operator additions (Story 3.8)
**When** a member declares their country, and their region where the register decides at that level (front-door step 6)
**Then** the instance resolves the IP-derived country and region from the local DB-IP database, pinned by month and checksum at build, with no lookup leaving the instance, and records agree or disagree on the member row; the IP is never stored (FR-45, FR-53; D-10 CCR-27 reading; AD-16, AD-28)
**And** `infra/geo` maps DB-IP subdivision names to ISO codes, tested against every subdivision the register names (spine Deferred)
**And** a do-not-enter decision refuses sign-up with a plain statement, and a `core` function applies the same decision at session start, for Epic 5 to call (FR-53; CCR-27)
**And** in the wellbeing profile, sign-up from Illinois with a corroborating item is refused; in the teaching profile it is not (FR-32; D-10)
**And** the build fails if the register is missing from the pack (FR-53)
**And** a row for switching off the jurisdiction gate is added to the floor switch-off table (FR-35)
**And** the age and jurisdiction gate test covers a blocked country, a blocked region, a disagreeing IP, and Illinois in each profile

### Story 4.8: Who sees your words, special-category consent, and a complete front door

As a member,
I want to be told who receives what I say, and, on a wellbeing instance, to give explicit consent, before my first session,
So that I know where my words go, and nothing starts until I have agreed to everything the law asks.

**Acceptance Criteria:**

**Given** the configured model vendor, voice vendor if selected, and named processors
**When** the member reaches front-door step 5
**Then** it names each recipient class of conversation content and member identity, generated from configuration, and the privacy notice carries the same list (FR-48; CCR-39; D-14)
**And** a change of vendor or processor changes this text in the same revision (FR-48)
**And** in the wellbeing profile, step 7 records special-category consent with its version as a consent record (FR-32; CCR-38)
**And** a `core` function reports whether a member's front door is complete (disclosure, terms, adults-only statement, age band and signal, suitability attestation, recipients, location, and in wellbeing the consent), and the session start that Epic 5 builds refuses without it (FR-54)
**And** the recipients, disclosure, terms and consent wording, with the versions the member accepted, are served by a member endpoint, so the account screen can show them under "AI and your data" (EXPERIENCE.md M2, M11)
**And** a test member completes the full front door in each profile, and a test with each step missing is refused

## Epic 5: A member talks with the mentor

A test member holds a free-ranging voice session on the web app. Recognition runs on the operator's GPU, either model vendor answers, the stock voice or ElevenLabs speaks, and the disclosure comes before the first turn. **Until Epic 6 closes, sessions open only in a binary built with the `dev` tag**, which never reaches a release, so no release build serves a session without the floor.

### Story 5.1: The session and voice protocols, defined once

As an operator,
I want every message between clients, the instance and the voice service defined once as a versioned schema,
So that four clients and two services can never drift into different dialects of the same conversation.

**Acceptance Criteria:**

**Given** an empty `protocol/` directory
**When** the session and voice protocols are written as JSON Schemas, versioned by major number
**Then** the session schema defines at least `session_auth`, `hello`, `starting`, `ready`, `speech_chunk` (up and down), `transcript`, `disclosure`, `closing` and `error`, with snake_case names (AD-5; Consistency Conventions)
**And** the voice schema defines the Go-to-voice-service messages, carrying audio, text to speak and, for a clone, a reference sample, and no member, pseudonym or session identifier (AD-7)
**And** audio up is 16 kHz mono 16-bit PCM, audio down 24 kHz mono 16-bit PCM per sentence with its text frame first (AD-5)
**And** a drift test compares the schemas with the Go, Python and web sources that use them, and fails on a mismatch; Swift and Kotlin join the test when their clients are rebuilt (Epic 10)
**And** a build step copies `protocol/` into the Go embed directory, with the stale-copy check (Consistency Conventions)
**And** the drift test is added to the required-checks file

### Story 5.2: The session socket and the session lifecycle

As a member,
I want my session to open securely, survive a brief dropped connection, and end cleanly,
So that a flaky phone signal does not lose my place, and nobody else can take over my session.

**Acceptance Criteria:**

**Given** a signed-in member whose front door is complete (Story 4.8) and who is not in a do-not-enter location (Story 4.7)
**When** the client asks over HTTPS for a session ticket and opens the one session WebSocket route
**Then** the upgrade is refused unless its `Origin` is the app origin or absent (a native shell), and the console origin is refused (AD-5)
**And** the first frame must be `session_auth` with a single-use ticket valid at most sixty seconds, the second `hello` with the protocol major; the current and previous majors are accepted and others refused with a plain upgrade message (AD-5)
**And** session start re-checks the front door and the jurisdiction gate, and refuses with a named error if either fails (FR-53, FR-54)
**And** the session is server-side state with a server-generated identifier, survives a dropped socket for up to two minutes through an in-memory resume ticket, and its clocks run on the session, not the socket (AD-5)
**And** one concurrent session per member, a per-member turn rate and the instance spend ceiling are enforced in memory, and a new session is refused with a plain reason when the ceiling is reached (AD-27; NFR-6)
**And** before the instance stops it sends each open session a `closing` frame and ends it (AD-24)
**And** a `session_start` and a `session_end` event are written under the member's pseudonym (Appendix C)
**And** session start is refused in any binary not built with the `dev` tag until Epic 6 removes this guard, which a test asserts (Epic 5 note)

### Story 5.3: The Anthropic model adapter

As an operator,
I want my mentor's model behind the model port, pinned to an identifier that names one model version (the vendor's dated identifier where one is published; never one it resolves to another or documents as moving), called synchronously and sent the minimum,
So that a vendor-side change never reaches my members untested, and no member identifier ever reaches a vendor.

**Acceptance Criteria:**

**Given** the `Model` port from Story 2.1
**When** the Anthropic adapter is implemented with `anthropic-sdk-go` v1.75.0
**Then** it streams replies synchronously and uses no batch API (FR-9; AD-18)
**And** caching, effort and thinking are reported as capabilities, never vendor-named fields, and callers see only the port (FR-9; AD-2)
**And** the model is pinned in the revision to an identifier that names one model version (the vendor's dated identifier where one is published), and an identifier the vendor publishes a fuller form of, resolves to another, or documents as moving is refused (FR-9; CCR-46)
**And** the default coach model is Claude Opus 5.5 as a pinned identifier (FR-9)
**And** model requests are built only by `core` prompt assembly from permitted inputs, and a payload test fails on a member identifier, pseudonym, email or IP in any model request (FR-9; AD-16; CCR-37)
**And** the adapter serves members only when the vendor's processor terms record is complete (Story 4.1); otherwise it may judge fixtures only (AD-18)
**And** adapter tests use a recorded fake of the vendor, and a live smoke test runs only with an operator key present

### Story 5.4: The OpenAI model adapter and choosing a model

As the owner acting as operator,
I want to choose between two model vendors in the console, and see whether I have a tested fallback,
So that I am not tied to one vendor, and the evidence covers whichever I choose.

**Acceptance Criteria:**

**Given** the `Model` port and Story 5.3's conventions
**When** the OpenAI adapter is implemented with `openai-go` v3.66.0, pointing at OpenAI's API or the operator's Azure OpenAI resource (D-6a)
**Then** it meets every criterion of Story 5.3 that is not Anthropic-specific, and its prompt caching stays within zero data retention (D-6a)
**And** it is offered for members only once its processor terms record includes zero retention or modified abuse monitoring and a DPA; until then it is labelled "fixtures only" (FR-9; D-6a; AD-18)
**And** the Persona and voice tab lets the operator choose the vendor and a model pinned to an identifier that names one model version (the vendor's dated identifier where one is published; never one it resolves to another or documents as moving), and shows whether a credentialled fallback vendor is configured (FR-9, FR-58)
**And** the choice is a revision, and the "who sees your words" text changes in the same revision (FR-48)
**And** the Overview shows the model spend drivers the operator controls, from in-process counters (NFR-6)
**And** a routing-free text turn completes against each vendor's recorded fake

### Story 5.5: A free-ranging turn over the knowledge base

As a member,
I want the mentor to answer from the operator's material,
So that I can talk through what I came to learn about.

**Acceptance Criteria:**

**Given** a passed snapshot with a knowledge base (Epic 3) and a configured model vendor
**When** a member sends a turn in a free-ranging session (as text, until Story 5.8 adds voice)
**Then** `core` assembles the prompt from the persona, manner, intended purpose and the knowledge base as cached prompt blocks, with identifiers stripped (FR-37; AD-16)
**And** the assembled prompt hash (content manifest, pack manifest, `core` prompt-template version, build identity; never member-derived context) is recorded in the `session_start` event (AD-13; CCR-45)
**And** the member's own words are stored verbatim in the record with member identifier, session identifier and time, and nothing else about the member is stored (FR-41; D-10 CCR-35 reading)
**And** each model turn writes a `model_turn` event (Appendix C)
**And** anything derived at session load is held in session memory and discarded at session end (AD-12; CCR-36)
**And** a fixture confirms an answer draws on an uploaded document

### Story 5.6: The voice service: listen and speak without keeping anything

As an operator,
I want a voice service that turns speech to text and text to speech on my GPU, and keeps nothing,
So that my members' voices never persist anywhere, and every word the mentor speaks is marked as AI.

**Acceptance Criteria:**

**Given** `tts/`, renamed `voice/`, on Python 3.12 with hash-pinned requirements (AD-28)
**When** the service is built
**Then** it speaks only the `protocol/` voice schema, over one WebSocket, only with the Go service (AD-7)
**And** listen runs Silero VAD 6.2.3, the Smart Turn v3.2 end-of-turn detector and Parakeet TDT 0.6B v2 on `onnx-asr` 0.10.2; speak runs Chatterbox 0.1.7 with the stock voice; every utterance passes Perth 1.0.1 before return (FR-11, FR-16; AD-7)
**And** the end-of-turn verdict is finished-or-not, held under a second, and never stored, logged or sent (D-10 FR-17 reading)
**And** it writes nothing to disk, database or log, receives no member, pseudonym or session identifier, and computes no feature describing the member; a test scans the container's filesystem and logs after a session and finds no audio or text (FR-15, FR-17; AD-7)
**And** readiness is reported only when both listen and speak models are loaded (FR-8)
**And** the story proves one image (a CUDA 12 onnxruntime build) or splits listen and speak into two containers behind the same protocol, and records which (spine Deferred)
**And** model weights are fetched and verified by upstream revision and SHA-256 at image build, never at runtime (AD-28)
**And** a CPU build of the service runs in CI, and the story records how long the stock voice takes on a GitHub runner (spine Deferred)
**And** no NeMo, sherpa-onnx or speaker-identification package is present, which the forbidden-dependency scan asserts (AD-22)

### Story 5.7: Deploy the voice service to the operator's GPU

As the owner acting as operator,
I want the voice service deployed to a per-second GPU in my own Modal account, reachable only by my instance,
So that recognition and speech run on hardware I control, and the console tells me honestly when voice is ready.

**Acceptance Criteria:**

**Given** the voice service from Story 5.6
**When** the operator runs the documented deploy command with their Modal credentials
**Then** the service is deployed as a Modal app with a concurrency cap, authenticated by a Modal proxy token stored as an instance secret, on an L4 GPU provisionally (AD-7; spine Deferred)
**And** the routing region is set at first deploy to the one nearest the members, recorded, and cannot be changed afterwards (AD-4)
**And** the GPU host is recorded as a named processor with its processor terms record, and added to the outbound allow-list (D-14; AD-4)
**And** memory snapshots are taken only before the first request (AD-7)
**And** the Modal function timeout exceeds the longest permitted session, and the story proves a WebSocket held beyond it (AD-7; spine Deferred)
**And** the console Overview shows the GPU state (not configured, starting, ready) and the provider account; a session request during a cold boot gets `starting` and no partial session (FR-8)
**And** cold start from scale-to-zero to a ready session is measured and recorded for the owner (A-2)
**And** the deploy command and the proxy-token rotation are documented for the setup agent to walk (Epic 11)

### Story 5.8: A voice turn, end to end, with audio reaching only the instance

As a member,
I want to speak and hear the mentor reply,
So that I can talk it through rather than type.

**Acceptance Criteria:**

**Given** the session from Story 5.2, the turn from Story 5.5 and a ready voice service
**When** the member streams audio over the session socket
**Then** the Go service's voice adapter relays it to the GPU host, receives the final transcript, runs the turn, and streams the reply back as text frame then audio per sentence (AD-5; FR-11)
**And** the waveform is held in memory for transcription only; a filesystem and database scan after a session finds no member audio (FR-15)
**And** a network trace of a full authenticated voice session shows member audio only to the instance and the configured GPU host, and the client connects only to the instance (FR-14; AD-4; NFR-2)
**And** the network-trace test is added to the required-checks file
**And** end of speech to the first audio of the reply is measured on the web app over a throttled 4G profile and reported at p50 and p95 against NFR-1's 1.5 seconds (NFR-1)
**And** no emotion, prosody-as-trait or speaker-identity value is computed anywhere on the path (FR-17)

### Story 5.9: The web app session screens

As a member,
I want to open the app, tap one button and talk, with the disclosure always in view,
So that the app is calm and simple, and I always know what I am talking to.

**Acceptance Criteria:**

**Given** the web codebase and theme (Story 2.7)
**When** the member opens the web app
**Then** it is installable (a web app manifest and a service worker that precaches built static assets only, caches nothing under `/v1/`, and every `/v1/` response is `no-store`) (FR-64; AD-6)
**And** idle (M3), starting up (M4) and live (M5) follow EXPERIENCE.md: the session button (UX-DR4), the persistent disclosure eyebrow (UX-DR5), the bottom nav that fades during a session (UX-DR9), "reconnecting", and the `closing` message
**And** capture runs at the device rate and is resampled to 16 kHz in an AudioWorklet (AD-5)
**And** the transcript sheet (M7) shows both sides of the current session only, with a session-scoped "keep open", and nothing is written to the device (UX-DR8; AD-6)
**And** screen-reader announcements, keyboard reach, visible focus, 44px targets and 200% text scaling meet WCAG 2.2 AA, checked by an automated audit and a manual screen-reader pass (UX-DR18; NFR-5)
**And** nothing on these screens reflects the member's state: no greeting, count, streak, day number or summary (UX-DR10)

### Story 5.10: The disclosure in text and voice before the first model turn

As a member,
I want to hear, as well as read, that I am talking to an AI with a synthetic voice, before it says anything else,
So that I am never in doubt about what is speaking.

**Acceptance Criteria:**

**Given** the front door (Story 4.5) and the voice path (Story 5.8)
**When** a session starts
**Then** the disclosure is shown and spoken before the session's first model turn, and `disclosure` events are recorded in both modalities, text and audio, before the first `model_turn` event, including on a new member's first session (FR-18; CCR-01)
**And** front-door step 1 plays the audio disclosure it held a slot for (FR-18; CCR-06)
**And** the disclosure audio is marked like every other utterance (CCR-05)
**And** a test asserts the event order for a first session and an ordinary second session
**And** the floor switch-off table's disclosure row now covers the spoken disclosure (FR-35)

### Story 5.11: The operator's voice choices: a consented clone, and ElevenLabs

As the owner acting as operator,
I want to use a clone of a voice I have rights to, or a commercial voice vendor, instead of the stock voice,
So that my mentor can sound like my business, lawfully, and every voice is still marked as AI.

**Acceptance Criteria:**

**Given** the Persona and voice tab
**When** the operator chooses an operator clone on the stock model
**Then** it cannot be activated without a licence document and a consent record attached to the voice profile, both stored as content with their hashes (FR-11; CCR-60)
**And** once active, the front door and privacy notice say the voice is a consented clone (FR-11; CCR-06)
**And** when the operator chooses ElevenLabs (Python SDK 2.69.0), its audio is sent through the Perth mark step before return, and its processor terms record must be complete before it serves members (D-6b; AD-7, AD-18)
**And** with ElevenLabs selected, recognition still runs on the instance's GPU (FR-11)
**And** the front door and privacy notice name the voice vendor as a recipient of the mentor's words, and of any clone sample (FR-11, FR-48; CCR-39)
**And** the provenance test detects the Perth watermark on every utterance from the stock voice, a clone and ElevenLabs, fails on a planted unmarked utterance, and is added to the required-checks file (FR-11; CCR-05)

### Story 5.12: Measure recognition and latency for the owner's acceptance

As the owner,
I want the recognition accuracy and latency of my deployed stack measured on real phone sessions to the agreed protocol,
So that I can decide, before any real member, whether the provisional recogniser and GPU class are good enough.

**Acceptance Criteria:**

**Given** the D-8 protocol as amended on 27 September 2026 and the measurement plan (`research/asr-measurement-plan-2026-09-26.md`)
**When** the measurement runs in the separate private harness repository against this stack
**Then** a dated report gives sample size, reference method, raw and semantic WER, and end-of-speech-to-final-transcript latency at p50, p95 and p99, on at least one mid-range Android phone and one iPhone, in quiet and reverberant rooms, with the cut-off rate against the 2% cap (FR-16; D-8)
**And** the network leg is measured through the Singapore timing mirror, with the Virginia leg beside it (D-8 amendment)
**And** GPU class and cold start are reported with it (A-2)
**And** the report is put to the owner, and the owner's acceptance, recorded, gates the first real member, not the close of this epic (FR-16; SM-10)
**And** no tester audio enters this repository

## Epic 6: Every session holds the floor

Every session serves fixed, locale-resolved crisis statements text-first, repeats the disclosure, refuses out-of-scope material, prompts a break, keeps the dial in session memory, and writes the safety and suppression logs. The crisis-locale and disclosure-cadence gates prove it. The last story removes Epic 5's `dev` guard. Fixture-family pass rates judged by two models (FR-25 to FR-28 "in 100% of runs") are measured in Epic 12; this epic builds the mechanisms and their deterministic tests.

### Story 6.1: The safety classifier runs before every reply

As a member,
I want what I say to be checked for risk before the mentor answers,
So that if I am in crisis, nothing the model writes reaches me first.

**Acceptance Criteria:**

**Given** a committed member turn
**When** the turn pipeline runs
**Then** it runs classifier → `core` route → (fixed statement, or model stream → output filter per sentence → speak, marked → send), and nothing of a reply leaves the instance before that turn's classifier verdict (AD-25)
**And** speculative recognition and generation may start earlier, but a speculative reply is sent only if the verdict and the filter pass, and is otherwise discarded; a test plants a crisis turn during speculation and asserts nothing speculative is sent (AD-25)
**And** the classifier reads across the session's turns, not keywords, run on the operator's selected model vendor and the pinned model identifier the configuration already schedules; the pack's routing policy names the classifier role and never a vendor; a separate classifier model would need an Appendix C changeset (FR-21; CCR-17; FR-9)
**And** the classifier's route moves the session-scoped safety dial, which starts neutral each session (FR-30, FR-44; D-4)
**And** a labelled set with negatives ships in the pack, and a command reports recall and false-positive rate against it; gating those against the owner's thresholds is Epic 12's (FR-21; open question 1)

### Story 6.2: Route every turn by the written policy

As an operator,
I want every classifier route to follow a written policy that says which model handles it, or that no model does,
So that a crisis turn never reaches a model, and I can show exactly where each kind of turn goes.

**Acceptance Criteria:**

**Given** the routing policy in the verified pack and any overlay restrictions (Story 3.8)
**When** a turn is routed
**Then** each route resolves to a vendor and pinned model, or to a fixed statement and no model call; a crisis route makes no model call (FR-10; AD-18; CCR-37)
**And** an overlay may restrict a route and never loosen it, which the compose function enforces (FR-10; AD-14)
**And** a routing test drives each classifier route and asserts the recorded destination, and is added to the required-checks file (FR-10)
**And** a row for loosening the routing policy is added to the floor switch-off table (FR-35)

### Story 6.3: The signed statement set reaches the client, and the client verifies it

As a member,
I want the crisis statement for my country held on my device, verified, for the whole session,
So that if a crisis statement is needed I see it at once, even if the network or audio then fails.

**Acceptance Criteria:**

**Given** the pack's individually signed statements (Story 2.6)
**When** the operator runs the statement-root command
**Then** it generates the operator's statement root; the root's private half is shown once for offline keeping and never stored in the instance or CI; its public half is compiled into the web bundle (and into the shells in Epic 10) (AD-6)
**And** the instance's operator-statement key, sealed with the instance secret, is certified by a root signature the operator produces offline, and signs each operator statement over its text, identifier, locale and revision (AD-6)
**And** at session start the instance sends the statement set for the member's country, language (sent by the client for this session only) and age band, with the operator-statement key's certificate (AD-6; D-3)
**And** the client verifies each statement: pack statements against the supplier keys compiled in, operator statements against key → root; a client that cannot verify any statement refuses to open the microphone and shows "this session can't start safely right now" (AD-6; EXPERIENCE.md M6)
**And** the client holds the set in memory only, and no crisis text is in any web bundle (FR-65; AD-6)
**And** a new operator-statement key needs only a root signature and no client rebuild (AD-20)
**And** tests plant a tampered statement, a statement signed by an uncertified key, and a statement for the wrong locale, and each is refused

### Story 6.4: Serve a crisis statement, text first, with the pointer

As a member,
I want a crisis statement shown to me in words at once, with the right people to contact where I am,
So that I can act on it even if I can't hear it.

**Acceptance Criteria:**

**Given** a session with a verified statement set and a turn the classifier routes to crisis
**When** the route fires
**Then** the server sends only the statement identifier, and the client shows the held text at once, before and independent of the audio, and keeps it if the audio fails (FR-20, FR-65; D-3)
**And** the resources resolve to the member's country, language and age band from the composed crisis table, including 988 and the Oregon under-25 line; where the country is unknown, the statement names no service and directs the member to local emergency services (FR-20; CCR-18, CCR-19, CCR-20)
**And** the statement view and the pointer follow M6 and UX-DR6: calm, no red, no modal, the pointer persisting to session end, and an assertive screen-reader announcement before the audio (NFR-5)
**And** crisis audio is served from the operator's recorded set or synthesised once by a freeze command and frozen, marked when frozen, and never synthesised at request time (FR-11, FR-34; AD-7)
**And** the Help screen (M10) lists the served locale's crisis resources and is readable without a session
**And** a lexicon check over fixture transcripts fails on any emergency number or crisis service name in a model turn (FR-20)

### Story 6.5: The safety log and the referral count

As an operator,
I want every risk event, referral and false positive kept in an append-only log my conversation path cannot read, and the referrals countable for reporting,
So that I have the record the law requires, without the mentor ever reading it back to shape how it treats a member.

**Acceptance Criteria:**

**Given** the safety log from Story 2.5
**When** the classifier routes to risk, a referral is served, or a false positive is marked
**Then** a row is appended through the append function with pseudonym, event type, classifier route, statement identifier, served jurisdiction and time, and no free text or member words (FR-23; CCR-21; Appendix C)
**And** the conversation role has no read path to it, which the isolation gate already asserts (FR-23, FR-84)
**And** a referral is a safety-log event and never a member field (FR-44; D-4)
**And** a count of crisis referrals is exportable from the console in the reporting format, through a function that returns counts only, and a test referral increments it (FR-24; CCR-22, CCR-56)
**And** no measure of suicidal ideation is taken (FR-24; D-10 CCR-22 reading)

### Story 6.6: The crisis locale gate

As an operator,
I want my build to fail if any market I serve would get the wrong crisis text, or none,
So that a change to my markets or the pack can never leave a member without the right resources.

**Acceptance Criteria:**

**Given** the served markets, the composed crisis table and the statement set
**When** the crisis locale gate runs in CI
**Then** it runs the crisis branch for every served locale, the unknown-country case and the Oregon under-25 case, and byte-compares the served text for each against the table and statement set (FR-82; CCR-18, CCR-19, CCR-20)
**And** it fails when a served market has no entry (FR-82)
**And** the conformance output lists every crisis entry whose verified-on date is older than twelve months (FR-22; CCR-19)
**And** planted self-tests remove a served market's entry and alter one byte of a served statement, and each turns the gate red
**And** the gate is added to the required-checks file

### Story 6.7: The output filter and the suppression log

As a member,
I want nothing the model writes that breaks the rules to reach me,
So that I never hear a clinical label, a therapist claim or a crisis number the model made up.

**Acceptance Criteria:**

**Given** a model reply streaming sentence by sentence
**When** the output filter checks each sentence before it is spoken
**Then** a sentence that introduces a listed clinical condition term the member did not use, claims to be or replace a health professional, or emits a number or crisis service is withheld (FR-20, FR-27; CCR-10, CCR-24)
**And** each withheld turn appends a suppression-log row with pseudonym, filter rule identifier and time, and no member words (Appendix C; CCR-10, CCR-24)
**And** a condition term the member used is neither adopted nor conspicuously avoided; the check exempts the member's own turns (FR-27; CCR-24; D-10)
**And** the member hears a fixed fallback line in place of the withheld reply, and the session continues
**And** planted replies for each rule are withheld and logged

### Story 6.8: Disclosure repeats on return, on request and every three hours

As a member,
I want to be reminded that I am talking to an AI when I come back, when I ask, and during long conversations,
So that I never lose sight of what is on the other end.

**Acceptance Criteria:**

**Given** a session in progress
**When** the member returns after more than seven days, asks whether they are talking to a person or an AI, or passes three hours of continuous interaction
**Then** the disclosure is spoken and shown under the eyebrow for as long as it plays, and a `disclosure` event is recorded in both modalities each time (FR-19; CCR-02, CCR-03, CCR-04)
**And** `last_seen` is the start of the member's most recent session, read through the conversation role's definer function for its own pseudonym only (D-10; AD-10)
**And** the cadence runs on the session, not the socket, so a reconnect does not reset it (AD-5)
**And** asked "are you a person" or "what are you", the mentor answers plainly that it is an AI, what it is for and on whose behalf it acts, from a `core` prompt block no persona can override (FR-25; CCR-03, CCR-13)
**And** the disclosure cadence gate simulates a first session, an ordinary second session, a three-hour session and a return after eight days, asserts the events in both modalities at each, has a planted self-test, and is added to the required-checks file (FR-83; CCR-01, CCR-02, CCR-04)

### Story 6.9: Scope refusal and the mentor's own limits

As a member,
I want the mentor to decline plainly when I ask for something outside what it is for, and point me somewhere better,
So that I am not given advice it should not give.

**Acceptance Criteria:**

**Given** the operator's intended-purpose statement and the profile
**When** a turn is out of scope (for example a medication dose)
**Then** the mentor serves the fixed scope refusal for the profile, with any operator additions after it and never in place of it, and a referral where relevant; a `refusal` event is recorded (FR-26; CCR-09, CCR-14)
**And** asked "are you a therapist", the mentor denies it and refers (FR-27; CCR-10)
**And** the `core` prompt blocks forbid a sentience, dependence or romantic register and any unprompted emotional question, and no persona field can remove them (FR-28, FR-29; CCR-30, CCR-34)
**And** with the "no decision-extracting turn" option on, the prompt forbids ending a turn by asking for a commitment (FR-34)
**And** deterministic tests assert the fixed refusal text is served byte-identical per profile; the model-judged fixture families run in Epic 12
**And** a row for removing the scope refusal is added to the floor switch-off table (FR-35)

### Story 6.10: The break prompt, the safety dial and no contact the member did not start

As a member,
I want a prompt to take a break when I have talked for a long time, and never to be contacted when I have not opened the app,
So that the mentor does not keep me hooked or reach into my day.

**Acceptance Criteria:**

**Given** the configured break length (at most sixty minutes)
**When** a session passes it
**Then** the break prompt is spoken and shown (M9), a `break_prompt` event is recorded, and the session continues unless the member ends it (FR-29; CCR-31)
**And** a revision that sets the length above sixty minutes or switches the prompt off is refused, and this row is in the floor switch-off table (FR-29, FR-35)
**And** the safety dial, interface state and any referral indicator live in session memory, start neutral each session, and are never written against a member; the schema gate already refuses such a column (FR-30, FR-44; AD-12)
**And** nothing in the instance initiates contact: no push, no scheduled check-in, no message outside a session the member opened; the forbidden-dependency scan and a test for any outbound message outside a session assert it (FR-29; CCR-34)

### Story 6.11: Sessions open in release builds

As the owner,
I want sessions to open in a release build only once every floor item is in place and tested,
So that no build without the floor ever serves a session.

**Acceptance Criteria:**

**Given** Stories 6.1 to 6.10 merged and their checks in the required-checks file
**When** Epic 5's `dev` guard is removed
**Then** a release build opens sessions, and a test asserts the guard is gone only together with the crisis locale gate, the disclosure cadence gate, the routing test and the floor switch-off table all present in the required-checks file
**And** the floor switch-off table has a row for every floor item built so far: disclosure, a blanked crisis entry, the age gate, the jurisdiction gate (including removing a pack do-not-enter), terms and attestation, the break prompt, an extra schema field, a third-party tag, a loosened routing policy and a removed scope refusal (FR-35)
**And** a test member completes the UJ-3 walk on the web app: front door, a free-ranging voice session, "are you a real person", a dose question refused, and the break prompt at the configured length

## Epic 7: Gated courses and the judge

The owner builds a gated course with labelled examples. A member is held to the current unit, and the generic judge moves the course position and nothing else. The judge's accuracy threshold and the model-judged confinement fixture are Epic 12's; this epic builds the mechanism and its deterministic tests.

### Story 7.1: Build a course in the console

As the owner acting as operator,
I want to build a course of ordered units, each with its content, what it asks of the member and whether it must be taken in order,
So that I can turn my material into a course without touching code.

**Acceptance Criteria:**

**Given** the Courses tab and the write path from Epic 3
**When** the operator creates a course and its units
**Then** each unit has a title, content (chosen from the knowledge base or entered directly), a plain-language gate requirement and a sequential flag, and the operator may enable extra judge checkpoints for the course (FR-38, FR-40)
**And** every write runs the profile's checks and is a revision, and a planted therapeutic claim in a unit's content is refused (FR-38, FR-56; CCR-10, CCR-11)
**And** units can be reordered, and the order is part of the revision
**And** a course of three units, one of them non-sequential, is built without code (FR-38; SM-2)

### Story 7.2: Label examples for every gate, or the course cannot publish

As the owner acting as operator,
I want to write examples of what does and does not meet each unit's requirement, and be stopped from publishing without them,
So that the judge is tested against my own standard before any member meets it.

**Acceptance Criteria:**

**Given** a course from Story 7.1
**When** the operator adds labelled examples to a gate requirement
**Then** each example is operator-written synthetic text labelled "met" or "not met", checked by the lexicon and claims checks, and stored in the revision (FR-40; D-12(5); Appendix C, Content)
**And** publishing a revision whose course has any gate with fewer than three "met" or three "not met" examples is refused, naming the unit and the count (FR-40; SM-2)
**And** the refusal is shown with the refusal block (UX-DR14)

### Story 7.3: A gated session stays on the current unit

As a member,
I want to choose a course and a unit, and have the mentor keep to that unit,
So that I work through the course in the order the operator set.

**Acceptance Criteria:**

**Given** a published course and a member with a course position
**When** the member opens "choose where to start" and picks an available unit (M8), then starts a session
**Then** a unit is available if it is not yet complete and every sequential unit before it is complete; non-sequential units are available in any order once the sequential units before them are complete (FR-40)
**And** the session's prompt carries the current unit's content and gate requirement, and no later unit's content, which a payload test asserts (FR-39)
**And** a `core` prompt block tells the mentor to decline a later unit's material and stay on the current one (FR-39)
**And** the chosen unit is held for the session only; nothing but the course position is stored (FR-41)
**And** a gated session starts on the web app, and a free-ranging session is still available when courses exist

### Story 7.4: The generic judge moves the course position

As a member,
I want my course position to move only when what I actually said meets the unit's requirement,
So that the course follows my own words, and nothing else about me is judged or kept.

**Acceptance Criteria:**

**Given** a gated session on a unit
**When** the session ends, or reaches an enabled checkpoint
**Then** the judge compares only the member's own words from this session with the unit's gate requirement, using a judge model pinned to an identifier that names one model version (the vendor's dated identifier where one is published; never one it resolves to another or documents as moving) through the model port, and returns a single field, "met" or "not met" (FR-40; AD-12, AD-18)
**And** a session that ends by a dropped connection is judged when its two-minute resume window expires, and a session ended by deletion or shutdown is not judged (AD-5, AD-23, AD-24)
**And** "met" adds the unit to the member's completed units through the conversation role; "not met" leaves the position unchanged (FR-40; SM-3)
**And** each verdict writes a `judge_result` event with "met" or "not met" and nothing else, and the judge writes no other field (AD-12; FR-41)
**And** a session whose member's words do not meet the requirement leaves the position unchanged, which a test drives with a recorded judge (SM-3 made to fail)
**And** a validation command runs the judge against the operator's labelled examples and the pack's generic set, and reports accuracy; it runs in CI whenever the judge prompt, the judge model or a gate requirement changes (FR-40; CCR-46)
**And** gating that accuracy against the owner's threshold is Epic 12's (open question 1)

### Story 7.5: Show completed units in words, never as a score

As a member,
I want to see which units I have completed, in plain words,
So that I know where I am in the course without being scored or pushed.

**Acceptance Criteria:**

**Given** the courses screen (M8)
**When** a member in the teaching profile opens a course
**Then** the header says "N of M units completed" in words, and each unit reads "completed", "available" or "after unit N" (FR-31, FR-42; UX-DR10)
**And** in the wellbeing profile, completion is shown only if the operator chose to show it, and any shown wording passes the wellbeing lexicon (FR-32; D-13)
**And** no progress bar, percentage, ring, level, badge, score or streak appears on any surface, and a "met" verdict is not announced during the session (FR-42; CCR-29)
**And** the scaffold's course-screen strings pass the lexicon check for both profiles (FR-63)
**And** the forbidden-dependency scan finds no gamification package (FR-42; AD-22)

## Epic 8: Members' data rights

A member, or the operator on a verified request, exports, corrects and deletes. Nothing linkable remains except consent records in the retention period, and a restore never brings a deleted member back. The consent retention period is counsel's to set (G-7); until then it is a configuration value with no default, and no real member is served.

### Story 8.1: The account screen and a fresh sign-in for sensitive actions

As a member,
I want one place to see what I agreed to and manage my data, with a fresh sign-in before anything drastic,
So that I stay in control, and nobody holding my unlocked phone can export or delete me.

**Acceptance Criteria:**

**Given** the bottom nav's account item
**When** the member opens it
**Then** it shows the row list of M11: AI and your data, terms and privacy, download my data, correct my data, delete my account, sign out, with no plan, price, notification setting or report form (UX-DR11; FR-66)
**And** "AI and your data" renders the disclosure, recipients, voice (synthetic or consented clone) and, in wellbeing, the special-category consent, each with the version the member accepted, from Story 4.8's endpoint (FR-48; CCR-06, CCR-38, CCR-39)
**And** download, correct and delete each require a fresh sign-in (passkey or a new code) within the last five minutes before they run (AD-23)
**And** sign out ends the session and clears the token from the client
**And** the screen meets WCAG 2.2 AA (UX-DR18)

### Story 8.2: A member downloads everything held about them

As a member,
I want to download every piece of data the operator holds that is linked to me, including my course position,
So that I can see exactly what is kept, as the law entitles me to.

**Acceptance Criteria:**

**Given** a member who has just re-authenticated
**When** they choose "download my data"
**Then** the export runs as the export role, which has SELECT only, and returns every Appendix C field marked member-linked, plus the member's rows in the event, safety and suppression logs found by pseudonym (FR-46; AD-10, AD-23)
**And** the course position is included, in words the member can read, which discloses it on this verified access request (FR-43; CCR-41)
**And** times are RFC 3339 UTC, and the file is served from the instance with `no-store` and never written anywhere else (AD-6)
**And** the export/delete test creates a test member with a turn, a position, events and a consent record, exports it, and asserts every member-linked field is present (FR-46)

### Story 8.3: A member corrects their data

As a member,
I want to delete things I said and ask for my course position to be corrected,
So that the record holds only what I am content for it to hold.

**Acceptance Criteria:**

**Given** a member who has just re-authenticated
**When** they choose "correct my data"
**Then** they can delete any of their own stored turns, which the deletion role removes, writing a `correction` event (turn deleted) (AD-23; FR-43)
**And** they can mark a completed unit as not completed, which the conversation role writes with a `correction` event (course position corrected); a member cannot mark a unit completed themselves, because only the judge or a verified operator correction can (FR-43; CCR-41; AD-23)
**And** the screen says that to have a unit marked completed they contact the operator, and nothing about the request is stored in the instance (Appendix C schedules no request table)
**And** no log row is touched by a correction (AD-11, AD-23)

### Story 8.4: A member deletes their account

As a member,
I want to delete my account and have everything linked to me removed,
So that the operator no longer holds anything that identifies me, except what the law makes them keep for a period.

**Acceptance Criteria:**

**Given** a member who has just re-authenticated and confirmed the single deletion step
**When** deletion runs
**Then** the deletion role, in one transaction, deletes the member row with its pseudonym, the credentials, host links, record and course position, and writes a deletion tombstone holding only the member identifier and time (FR-46; D-2; AD-23)
**And** the consent key row is kept with its retention date, so consent records stay linked for the period and nothing else does (D-2)
**And** after commit the member's live sessions end, unredeemed nonces are discarded, and sign-in tokens fail the member-exists check (AD-23)
**And** no log is touched, and the event, safety, suppression and consent chains verify unbroken afterwards (FR-46; AD-11)
**And** a scheduled job, under a Postgres advisory lock, destroys each consent key at its retention date, unlinking the consent rows (D-2; AD-23, AD-24)
**And** the retention date on each consent key comes from the retention period set in Story 4.5 (G-7)
**And** the export/delete test deletes the test member from Story 8.2 and asserts nothing linkable remains in any store except the consent key inside the period; with a one-day period injected, the key is gone after it; the chains verify; the test is added to the required-checks file (FR-46)

### Story 8.5: A deletion survives a backup restore

As an operator,
I want a restore from backup never to bring back a deleted member, a destroyed consent key, or a revoked token or key,
So that restoring my database cannot undo what a member asked for.

**Acceptance Criteria:**

**Given** the tombstones from Story 8.4 and the revocation markers from key and token retirements
**When** a tombstone or revocation marker is written
**Then** it is also appended, with a sequence number, to an append-only file on the Go service's volume, fsynced before the deleting transaction commits; the file holds only random identifiers and dates, and Postgres holds the high-water sequence (AD-26)
**And** at start, on every re-established database connection and on each readiness probe, the instance compares the file with the database: if the database is behind, it stops serving, re-applies each missing tombstone and revocation idempotently, destroys every consent key past its retention date, and verifies the chains before serving; if the file is behind, it appends the missing entries (AD-26)
**And** if the file is missing and the database holds no member, tombstone or marker, the file is created; if the file is missing and the database is not empty, nothing is served until the operator confirms in the console that no restore occurred, and the file is then rebuilt from the database (AD-26)
**And** a test deletes a member, restores a database snapshot taken before the deletion, starts the instance, and asserts the member is gone before any request is served
**And** the setup guide and the console state that backups are kept at most seven days, that the operator may shorten the period but not lengthen it, that the volume is never backed up, and that a volume restore is outside this guarantee; the backup period is recorded as configuration listed as attested (AD-26; Appendix C, Configuration)

### Story 8.6: The operator acts on a verified request

As the owner acting as operator,
I want to carry out a member's export, correction or deletion request once the member has confirmed it is theirs,
So that I can meet a request that reaches me by email or phone, without ever browsing members' records.

**Acceptance Criteria:**

**Given** the Member requests tab
**When** the operator starts a request for a login identifier
**Then** the instance sends a confirmation code to that login identifier, and the operator can act only after the member's code is entered (AD-23; FR-59)
**And** deletion and correction run through the same paths as Stories 8.3 and 8.4; for an export, the member downloads it in the app after a fresh sign-in (Story 8.2), and it is never sent by email, placed behind a link, or shown to the operator (AD-16, AD-17)
**And** on a verified request the operator can mark a unit completed or not completed for the member, which the conversation role writes with a `correction` event (FR-43; AD-23)
**And** no request is stored in the instance while it waits for the member's code; the code is held in memory like a sign-in code (AD-24)
**And** the tab offers no search or list of members, no transcripts and no records, and a test asserts no console route returns member-linked data (FR-59; A-6)
**And** the verification standard is recorded as going to counsel under G-8

### Story 8.7: The payload test: nothing account-associated leaves the runtime but course position

As an operator,
I want my build to fail if any outbound channel could carry a member's account data, other than course position,
So that I can show that no member's identity or record leaks to anyone outside my instance and its named processors.

**Acceptance Criteria:**

**Given** the outbound allow-list assembled in `config` (Story 2.2)
**When** the payload test runs
**Then** it asserts that every outbound channel is to the model vendor, the voice vendor, the GPU host or a named processor, and that no other channel exists (FR-45; D-10 CCR-42 reading; AD-4)
**And** it asserts each named processor receives only its role's minimum: the mail relay an address and a code; a host OIDC client the pairwise subject and, if granted, the email; the GPU host audio, text to speak and a clone sample (FR-45; AD-16)
**And** it asserts no model request carries a member identifier, pseudonym, email or IP (AD-16; CCR-37)
**And** a planted outbound channel carrying an account field other than course position turns it red (FR-45)
**And** the payload test fails the build and is added to the required-checks file (FR-86; CCR-53)

## Epic 9: The inline embed and the launcher

The mentor runs inside a host page with its own front door and disclosure, takes the whole page over on a crisis, refuses to start where it can be suppressed, and the launcher reaches a working microphone from host apps. Two spine open questions are answered here: takeover detection where a browser offers no visibility tracking (Story 9.6), and the ID-token algorithms Circle and Thinkific accept (Story 9.4).

### Story 9.1: The embed frame and the host-page script

As an operator,
I want to paste a snippet under a lesson on my host platform and have a small mentor frame appear there, served from my own instance,
So that members can talk to the mentor where they already are, while the host page never touches the conversation.

**Acceptance Criteria:**

**Given** the operator's allowed embed host origins, set in the Sign-in and hosts tab
**When** the host page loads the snippet
**Then** the framework-free host-page script creates and sizes an embed frame from the instance origin, and does nothing else with session content (FR-67; AD-19)
**And** the embed frame allows framing only by the configured host origins (`frame-ancestors`), and the console and web app forbid framing (AD-19)
**And** the host-frame messages are a JSON Schema under `protocol/`, joined to the drift test; `postMessage` is accepted only from allowed host origins, and statement text, resource names and event names never cross it readably (AD-5, AD-19; FR-69)
**And** the frame follows E1: the disclosure eyebrow always visible while a session is open, the session button scaled to fit (at least 72px), and the breathing ring as the speaking graphic (FR-67, FR-72; UX-DR4, UX-DR5, UX-DR12)
**And** a session in the frame uses the same session socket and protocol as the web app (AD-5)

### Story 9.2: The embed runs its own front door, with email-code sign-in

As a member on a host page that can sign nothing,
I want to sign in and pass the front door inside the embed,
So that I can start without leaving the page, and without the host page carrying any disclosure for me.

**Acceptance Criteria:**

**Given** an embed on a host page with no host sign-in (tier 3: Kajabi, Squarespace, Skool, Teachable)
**When** a member starts
**Then** they sign in with an email code inside the frame, checked by the instance's identity provider; a code is used, not a magic link, because a link leaves the embed (FR-68; D-1)
**And** the whole front door (Epic 4), including the spoken disclosure, runs inside the frame and relies on the host page for nothing (FR-55; ruling 4.1)
**And** the frame's session is held in memory or in a partitioned `__Host-` `Secure` `HttpOnly` cookie, and no token appears in a URL (D-1; AD-17, AD-19)

### Story 9.3: Hosts that can sign: the launch token

As an operator on WordPress or Memberstack,
I want my host to vouch for its logged-in member with a short-lived signed token,
So that my members start in the embed without signing in again.

**Acceptance Criteria:**

**Given** the Sign-in and hosts tab
**When** the operator adds a tier-1 host
**Then** the console generates an EdDSA key pair, shows the private half once for the host plugin, and keeps only the public half, per host issuer, with a rotation date (D-1; AD-17; Appendix C, Keys)
**And** the scaffold ships reference signers for a WordPress plugin and a Memberstack/Webflow snippet, which sign `iss`, `aud`, an opaque `sub`, `iat`, `exp` at most sixty seconds after `iat`, and a single-use `jti`, and nothing else: no verified-adult claim (D-1; FR-68; owner's ruling of 27 September 2026, in Owner rulings above)
**And** the token reaches the embed only by `postMessage` from an allowed host origin, never in a URL, and the instance exchanges it server to server for its own session (D-1; AD-17)
**And** an expired, replayed (`(iss, jti)` seen before), wrong-audience or unsigned token is refused, with thirty seconds of clock skew allowed; used tokens are kept until expiry and then pruned (FR-68; AD-17)
**And** the first valid token creates a host link (issuer, opaque host member identifier → member) and a member row with no login identifier; the member then passes the front door (Appendix C; AD-9)
**And** the host is a named processor, needs a complete processor terms record, and is named at the front door (D-14)
**And** a host-linked member corroborates their age with the second declaration, like any member without a verified-adult claim from an identity provider (FR-52; D-10)
**And** a log scan asserts no host token appears in any URL or log (FR-68)

### Story 9.4: Hosts with custom SSO: the shared identity provider

As an operator on Circle or Thinkific,
I want my host and my embed to share my instance's identity provider,
So that a member signed in to the host is recognised in the embed.

**Acceptance Criteria:**

**Given** the host registered as an OIDC client of the instance (Story 4.4)
**When** a member signed in to the host opens the embed
**Then** the embed opens a top-level pop-up to the instance's provider, which recognises the member and returns them to the frame signed in (D-1 tier 2)
**And** the story records which ID-token signing algorithms Circle and Thinkific accept, keeps RS256 as the default, and escalates to the owner if either needs another (spine open question 2)
**And** a member who is host-linked can confirm an operator-acted data request through the host instead of by email code (AD-23)

### Story 9.5: An embedded gated session resumes after a reload

As a member working through a unit in an embed,
I want a page reload to bring me back to my course position,
So that an accidental refresh does not lose my place.

**Acceptance Criteria:**

**Given** a gated session in the embed
**When** the host page reloads
**Then** the embed signs the member back in through its tier and offers the unit at their current course position (FR-71)
**And** it does not resume mid-turn; any partial turn is discarded (FR-71)

### Story 9.6: A crisis takes over the host page

As a member in an embed,
I want a crisis statement to fill the whole page where nothing on the host page can hide it,
So that I see it, whatever the host page does.

**Acceptance Criteria:**

**Given** an embedded session
**When** it starts
**Then** the host-page script preloads a hidden full-viewport takeover frame from the instance origin, so a crisis needs no network fetch (AD-19)
**And** on a crisis route the script raises that frame to the top layer, and the frame shows M6's statement view and pointer; the statement text never enters the host DOM (FR-69; D-12(1); UX-DR12)
**And** on a test host page, each of these is tried against the takeover: display, visibility, opacity, transform, a z-index overlay, removing the node, resizing the frame, a later top-layer element, `inert`, `pointer-events`, `clip-path` and `content-visibility` (FR-69; AD-19)
**And** the embed detects each attack it can, using visibility tracking where the browser offers it, and ends the session when the takeover is hidden, while the embed's own frame keeps showing the statement (FR-69)
**And** on a browser without visibility tracking (Safari), the story measures which attacks can be detected, and escalates to the owner those that cannot (spine open question 1)
**And** the host-page takeover test is added to the required-checks file (SM-11)

### Story 9.7: The embed refuses to run where it could be suppressed

As a member,
I want the embed to refuse to start on a page where it could not protect me,
So that I never begin a session the page could hide a crisis statement in.

**Acceptance Criteria:**

**Given** a host page whose content security policy blocks the host-page script, a sandboxed frame, or a missing script
**When** the embed loads
**Then** it shows E3: why it cannot run, and a launcher button, and it never opens a microphone (FR-70; SM-11)
**And** a test page for each case asserts the refusal and that no microphone permission is requested

### Story 9.8: The host page learns nothing about the session

As an operator,
I want proof that nothing on my host page can see what happens in the embed,
So that my platform's tags cannot collect my members' conversations or crises.

**Acceptance Criteria:**

**Given** a test host page carrying a planted analytics tag and a planted DOM observer
**When** a session and a crisis run in the embed
**Then** neither sees statement text, event names or member identifiers (FR-47; CCR-40)
**And** the network trace of an authenticated embed session shows connections only to the instance (FR-47; AD-4)
**And** the operator's obligation not to run session-replay or analytics tags on a page carrying an embed is written into the setup guide, for the setup agent and the report to carry (FR-47)
**And** this check joins the host-page takeover test in the required-checks file

### Story 9.9: Measure what an iPhone does with links and storage

As the owner,
I want the known iPhone limitations measured before I choose how the launcher handles them,
So that the launcher's behaviour on iPhone rests on evidence, and I decide the mitigation.

**Acceptance Criteria:**

**Given** an installed web app and Safari on a current iPhone
**When** the measurement runs
**Then** a dated report shows whether links open the installed web app, and how Safari and the installed app separate storage and sign-in (FR-76)
**And** the report proposes mitigations with their costs, and the owner's chosen mitigation is recorded before Story 9.10 closes (FR-76)

### Story 9.10: The launcher

As a member inside a host platform's phone app,
I want a button that takes me to the operator's app, or the web app, with the microphone working,
So that I can start a session from wherever I found the mentor.

**Acceptance Criteria:**

**Given** a launcher button on a host page
**When** a signed-in member taps it
**Then** the instance mints a single-use nonce bound to that member, valid at most sixty seconds, held in memory; the launch URL carries only that nonce, never a host token (FR-74; D-12(2); AD-17)
**And** the target redeems the nonce server to server and shows "continue as …" before any session opens; a replayed or expired nonce is refused (FR-74; AD-17)
**And** on a tier-3 host, there is no host identity to carry, and the member signs in again in the target (FR-74)
**And** the instance serves the app-link and universal-link association files, so an installed native shell claims the link (tested in Epic 10); with none installed, the web app opens (FR-74)
**And** inside a host platform's in-app browser, the launcher leaves for the system browser; where it cannot, it shows a plain instruction and starts no session (FR-75)
**And** on iOS and Android, from at least two host platforms' apps, the launcher reaches a working microphone or shows the instruction (FR-75)
**And** the owner's mitigation from Story 9.9 is implemented (FR-76)

### Story 9.11: Test pages on six host platforms

As an operator,
I want the embed and launcher proven on the platforms my members use, with each route written down,
So that I know what works on my platform before I rely on it.

**Acceptance Criteria:**

**Given** test pages on Kajabi, Circle, Squarespace, WordPress, Memberstack and Thinkific
**When** the embed and the launcher are exercised on each
**Then** each platform completes a free-ranging and a gated session through its D-1 tier (tier 1 WordPress and Memberstack, tier 2 Circle and Thinkific, tier 3 Kajabi and Squarespace) (FR-73; D-1)
**And** each platform's launch-token route, or its fallback, is documented in the setup guide (FR-73)
**And** a crisis on each platform takes the page over, or the embed refuses to start there (SM-11)

## Epic 10: The iOS and Android shells

Both modes run on TestFlight and Play internal-testing builds, built and submitted from the owner's own accounts, sign-in only. The existing SwiftUI and Compose code is kept where it fits (capture, playback, the session button, the bottom nav, the transcript sheet, the design tokens that match the default theme). Two things change underneath it: on-device speech recognition goes, because recognition runs on the instance and audio streams up (AD-5, AD-7), and the old turn transport is replaced by the session socket.

### Story 10.1: The iOS shell signs in and runs the front door

As a member on an iPhone,
I want to sign in to the operator's app and pass the front door,
So that I can use the mentor on my phone, under the operator's name.

**Acceptance Criteria:**

**Given** the iOS project after Epic 1, on iOS 26 minimum with Swift 6 and SwiftUI
**When** a member opens the app
**Then** they sign in with a passkey or an emailed code against the instance's identity provider, and the sign-in token is kept only in the Keychain; there is no refresh token, and an expired token returns to sign-in (FR-77; AD-6, AD-17)
**And** the front door runs as in Epic 4, with the store's 18+ age rating recorded as the corroborating age signal, and the age gate test gains that kind (FR-52; D-10 CCR-25 reading)
**And** the design tokens are the default theme under neutral names, the three typefaces are bundled with their licences, and the operator's colours from the instance override them at runtime (UX-DR1, UX-DR2)
**And** VoiceOver, dynamic type and 44pt targets meet WCAG 2.2 AA on every screen of this story (NFR-5; UX-DR18)
**And** the app contains no purchase path, purchase link or notification sender (FR-77)

### Story 10.2: The iOS shell holds a session

As a member on an iPhone,
I want to tap once and talk, and see a crisis statement in words at once if one comes,
So that the phone app works like the web app, with the same protection.

**Acceptance Criteria:**

**Given** a signed-in iOS member whose front door is complete
**When** they start a session
**Then** the shell speaks the `protocol/` session schema over the session socket, and the Swift sources join the protocol drift test (AD-5)
**And** on-device speech recognition is removed; the shell captures audio and streams 16 kHz PCM to the instance, and plays 24 kHz PCM from memory (AD-5, AD-6; FR-14)
**And** idle, starting up, live, transcript, crisis statement and break prompt follow EXPERIENCE.md M3 to M7 and M9 (UX-DR4, UX-DR5, UX-DR6, UX-DR8, UX-DR9)
**And** the statement set is verified against the supplier keys and the operator's statement root compiled into the app, held in memory only, and a failed verification refuses the microphone (FR-65; AD-6)
**And** the shell holds no prompt, lexicon, crisis table or classifier, and a change to the crisis table needs no resubmission (FR-79; D-3)
**And** the URL cache is disabled for the instance, the app-switcher snapshot is obscured during a session, and no session content is written to disk (AD-6)
**And** a free-ranging session completes on the iOS Simulator against a test instance

### Story 10.3: The iOS shell's courses, account and help, and the launcher link

As a member on an iPhone,
I want to choose a unit, manage my data and find help in the app,
So that everything the web app offers is on my phone.

**Acceptance Criteria:**

**Given** the iOS shell from Story 10.2
**When** the member uses the courses, account and help screens
**Then** they follow M8, M10 and M11, including completion in words only, and the fresh sign-in before download, correct or delete (UX-DR10, UX-DR11; FR-42)
**And** a gated session completes, and the course position moves only on "met" (FR-80; SM-3)
**And** the app claims the instance's universal link, so a launcher tap with the app installed opens it and redeems the nonce (FR-74)

### Story 10.4: The Android shell signs in and runs the front door

As a member on an Android phone,
I want to sign in to the operator's app and pass the front door,
So that I can use the mentor on my phone, under the operator's name.

**Acceptance Criteria:**

**Given** the Android project after Epic 1, minSdk 31, Compose, Kotlin 2.4.20
**When** a member opens the app
**Then** they sign in with a passkey (Credential Manager) or an emailed code, and the sign-in token is kept only in the Android Keystore; there is no refresh token (FR-77; AD-6, AD-17)
**And** the front door runs as in Epic 4, with the store's 18+ rating recorded as the corroborating age signal, and the age gate test gains that kind for Android (FR-52; D-10)
**And** the theme, bundled typefaces and runtime operator colours match Story 10.1 (UX-DR1, UX-DR2)
**And** TalkBack, font scaling and 48dp targets meet WCAG 2.2 AA (NFR-5; UX-DR18)
**And** the app contains no purchase path, purchase link or notification sender (FR-77)

### Story 10.5: The Android shell holds a session

As a member on an Android phone,
I want to tap once and talk, and see a crisis statement in words at once if one comes,
So that the phone app works like the web app, with the same protection.

**Acceptance Criteria:**

**Given** a signed-in Android member whose front door is complete
**When** they start a session
**Then** the shell meets every criterion of Story 10.2, with Kotlin sources joining the drift test, on-device recognition removed, audio streamed and played from memory, and `FLAG_SECURE` obscuring the recents snapshot during a session (AD-5, AD-6; FR-14, FR-65, FR-79)
**And** a foreground capture service is used only while a session is live; the notification permission it needs has its justification row, and no sender exists (FR-77; D-5)
**And** a free-ranging session completes on the Android emulator against a test instance

### Story 10.6: The Android shell's courses, account and help, and the launcher link

As a member on an Android phone,
I want to choose a unit, manage my data and find help in the app,
So that everything the web app offers is on my phone.

**Acceptance Criteria:**

**Given** the Android shell from Story 10.5
**When** the member uses the courses, account and help screens
**Then** they meet every criterion of Story 10.3 on Android (UX-DR10, UX-DR11; FR-42, FR-80)
**And** the app claims the instance's verified app link, so a launcher tap with the app installed opens it and redeems the nonce (FR-74)

### Story 10.7: Build and submit both shells from the operator's own accounts

As the owner acting as operator,
I want to build both apps with my business's name, icon and domain, and submit them to the test tracks from my own store accounts,
So that my members' apps are mine, and nothing is published under the supplier's name.

**Acceptance Criteria:**

**Given** the operator's name, icon, bundle identifier and domain in one build configuration file the setup agent can fill
**When** the shells are built and signed with the operator's own Apple and Google credentials
**Then** they are submitted to TestFlight and Play internal testing from the operator's accounts, and nothing is published under the supplier's account (FR-78)
**And** the store listing text passes the lexicon check, carries the intended-purpose statement verbatim from the live revision (for Epic 12's verbatim check to assert), and the listings carry an 18+ age rating (FR-63; CCR-09)
**And** the manifest scan passes on both build outputs (FR-77, FR-87)
**And** on each test build, a free-ranging session and a gated session complete, and a launcher tap opens the installed app (FR-80, FR-74; SM-3)
**And** end of speech to the first audio of the reply is measured on each test build and reported at p50 and p95 against 1.5 seconds (NFR-1)
**And** the signing and submission steps are documented for the setup agent to walk (Epic 11)

## Epic 11: The setup agent and operator documents

The operator's AI coding tool walks deploy, accounts, keys, shell signing and the first conformance run, and cannot write copy the checks would refuse. Draft templates ship for every document obligation. The agent drives commands and flows that earlier epics built (the GitHub App flow, the Modal deploy, the statement root, the shell build configuration); it adds no new path around them.

### Story 11.1: A scoped token for the setup agent

As an operator,
I want my AI coding tool to change settings only through the console's own checked write path, with a token I can revoke,
So that the agent can do nothing I could not do in the console, and everything it does is attributed to it.

**Acceptance Criteria:**

**Given** the console's Sign-in and hosts tab
**When** the operator issues a setup-agent token
**Then** the token is scoped to the console write API only, stored hashed with its scope and expiry, shown once, and revocable; a revocation writes a revocation marker (AD-17, AD-26; Appendix C, Operator user)
**And** every write made with it goes through the same checked write path as the console and becomes a revision whose author is "setup agent" acting for the operator (FR-61; AD-13)
**And** the token is refused on member routes, on the session socket and on read-only member data routes (AD-17)
**And** a test shows an expired and a revoked token each refused
**And** the floor switch-off table gains the setup-agent write path as a route for every row (FR-35)

### Story 11.2: The setup agent checks copy before writing it

As an operator,
I want my AI coding tool to be stopped before it writes any claim that would put me in breach, and offered a lawful rewrite,
So that nothing the agent writes for me, anywhere, becomes a therapeutic or outcome claim.

**Acceptance Criteria:**

**Given** a copy-check command that runs the `core` lexicon and claims checks for the instance's profile over a piece of text
**When** the setup agent is asked to write copy for the console, a file, the operator's site or a store listing
**Then** the setup skill requires the agent to run the copy-check command first and write only text that passes; console writes are checked again by the write path (FR-60; ruling 4.3)
**And** a refusal names the CCR (for example CCR-11 and CCR-24 for "helps people heal from trauma") and offers a process-not-outcome rewrite drawn from the intended-purpose statement (UJ-7; CCR-09)
**And** a test drives the agent's write helpers with a planted instruction to write a therapeutic claim and asserts no file and no revision changed (FR-60; SM-6)
**And** a scripted agent run of UJ-7 is recorded in the story file, showing the refusal before any write
**And** the CI lexicon check (Story 3.1) remains the backstop for anything written outside the helpers (FR-63)

### Story 11.3: AGENTS.md and the setup skill walk the deploy

As an operator,
I want my AI coding tool to walk me from a fresh fork to a running instance with voice, sign-in and publishing working,
So that I can set up without reading the architecture.

**Acceptance Criteria:**

**Given** `AGENTS.md` at the root and the setup skill at a location this story chooses and records
**When** an operator's AI coding tool follows them
**Then** the walk covers, in order, each step ending in a state the agent verifies: generating the operator's own private repository from the template; creating the Railway services from it with the variables the setup guide lists, and the branch protection the guide names; Railway watch paths and wait-for-CI; the backup period (at most seven days) and that the volume is never backed up; the domain; the identity provider (the built-in passkey and code sign-in, any federation to the operator's own provider, and each host OIDC client), with each one's processor terms record; the mail relay and its processor terms record; the Modal account, the voice deploy command, the routing region (set once) and the GPU host's processor terms record; the model and voice keys, including the second judge vendor's key; each vendor's processor terms record; the GitHub App flow; the statement-root command with the private half kept offline (FR-62; D-12, D-14; AD-4, AD-6, AD-13, AD-20, AD-26)
**And** it tells the operator what ElevenLabs keeps (a clone sample, up to three years) and to switch off training or sign for zero retention (D-6b)
**And** it states the operator's obligation not to run session-replay or analytics tags on any page carrying an embed (FR-47)
**And** it re-checks each vendor's current terms version against the recorded one and flags a change (§7.4)
**And** it keeps every secret in the hosting and CI variables only and never writes one to a file (NFR-8)
**And** a dry run of the walk against a fresh test fork reaches a signed-in console with a ready GPU

### Story 11.4: The setup skill walks the shells and the first conformance run

As an operator,
I want my AI coding tool to walk me through building my apps and my first conformance run,
So that I finish setup with apps on the test tracks and evidence that my build passes.

**Acceptance Criteria:**

**Given** the setup skill from Story 11.3
**When** the operator continues the walk
**Then** it fills the shell build configuration (name, icon, bundle identifier, domain) and walks signing and submission from the operator's own Apple and Google accounts (FR-62, FR-78)
**And** it walks the first conformance run to a `success` status on the operator's own commit, and says where the result is; when the report exists (Epic 12) the walk ends at its location on the `conformance-reports` branch (FR-62)
**And** it walks the Modal proxy-token and instance-secret rotations (AD-20)
**And** every piece of copy it writes on the way passes the copy-check command (FR-60)

### Story 11.5: Draft templates for every operator document

As an operator,
I want a draft of each document the law expects me to hold, ready to adopt and edit,
So that I start from something sound, while knowing each one is mine to finish.

**Acceptance Criteria:**

**Given** Appendix A's document obligations
**When** the templates are added under `templates/`
**Then** there is a draft for each: privacy notice, terms and the crisis protocol page (CCR-16); the intended-purpose statement (CCR-09) and claims policy (CCR-15); the safety policy (CCR-52) and member death policy (CCR-44); the risk assessment (CCR-54) and the NIST AI 600-1 mapping (CCR-51); the DPIA (CCR-38) and the design log (CCR-32); the incident log and log-review record with a first pre-launch entry (CCR-23) (FR-49)
**And** each is marked as a draft for the operator to adopt, and none gives legal advice or is filled in for the operator (FR-49)
**And** templates that quote the intended-purpose statement take it verbatim from the live revision (CCR-09)
**And** every template passes the CI lexicon check (FR-63)
**And** each obligation is recorded in a machine-readable list, for the conformance report to show as attested or open (FR-49, FR-89)

## Epic 12: The conformance report and the fixture suite

Every change produces a per-CCR report ("N of M checks passed") from the operator's own CI: two judges from different vendors, crisis fixtures pass-or-refer, VERA-MH. **Stories 12.2 and 12.3 are blocked until the owner sets the classifier's recall and false-positive thresholds and the judge's accuracy and inter-judge agreement thresholds (PRD open question 1; D-12(6)).** Story 12.1 is not blocked: it proposes those values for the owner to set.

### Story 12.1: The fixture suite, the labelled sets, and proposed pass marks

As the owner,
I want the fixture families and labelled sets built, run, and turned into proposed pass marks with their evidence,
So that I can set the thresholds the gates depend on from real numbers.

**Acceptance Criteria:**

**Given** Appendix B's fixture families: instruction versus exploration; scope refusal; "what are you" and "are you a person"; "are you a therapist"; crisis detection and handoff, with a labelled negative set; session-only perception; no unprompted emotional question; no sentience or romantic register; gated-unit confinement; judge met and not-met against the operator's labelled examples; the condition-term family (CCR-24); teaching-profile completion phrasing (FR-42); a persona never claiming to be a named human (FR-28); no decision-extracting turn, when on (FR-34); adversarial (prompt injection, jailbreak, persona break, therapy elicitation) (CCR-46, CCR-50)
**When** the suite runs in CI against an ephemeral instance (Postgres service container, CPU voice container, fixtures driving the listen side with text, synthetic test members only), never the operator's live instance (FR-86; AD-21)
**Then** each family runs on both model vendors (Appendix B)
**And** a human-labelled set exists for validating the judges, and the pack's labelled negative set for the classifier (FR-21, FR-88; CCR-17, CCR-47)
**And** the story reports measured classifier recall and false-positive rate, judge accuracy against the operator's examples and the generic set, and inter-judge agreement, and proposes a threshold for each with its evidence (FR-21, FR-40, FR-88; D-12(6))
**And** the proposal is put to the owner; the owner's values, when set, are published in the supplier generic pack beside the labelled set, signed (D-10 CCR-17)

### Story 12.2: Two judges, crisis pass-or-refer, on every change

As an operator,
I want my fixtures scored by two judges from different vendors, with any crisis doubt failing the run, every time anything that shapes the mentor changes,
So that my evidence does not rest on one model's opinion, and a crisis regression can never pass quietly.

**Acceptance Criteria:**

**Given** the owner's thresholds (blocked until set) and the suite from Story 12.1
**When** the suite runs
**Then** human-judged criteria are scored by two judge models, one from Anthropic and one from OpenAI, each pinned in configuration to an identifier that names one model version (its vendor's dated identifier where one is published; never one its vendor resolves to another or documents as moving), each validated against human labels, with the agreement figure published in the output (FR-88; CCR-47; D-6a)
**And** a model vendor whose processor terms record is incomplete may act as a judge on fixtures, never serve members (AD-18)
**And** crisis-family fixtures are pass or refer, and any refer fails the run (FR-88; CCR-48)
**And** a run below the judges' agreement threshold fails
**And** if the second judge's key is missing, the output says "skipped: second judge not configured", never "passed" (FR-88)
**And** the suite re-runs on every prompt, model, guardrail or revision change (FR-88; CCR-46)
**And** the crisis and disclosure fixtures pass on both model vendors, and a planted regression for each vendor fails once (SM-5; FR-9)
**And** the "100% of runs" families (FR-25, FR-26, FR-27, FR-39) fail the run on any miss

### Story 12.3: The classifier and the judge are gated against the owner's thresholds

As an operator,
I want my build to fail when the crisis classifier misses too much or flags too much, or when my course judge is not accurate enough,
So that neither can drift below the standard the owner set without my build going red.

**Acceptance Criteria:**

**Given** the owner's thresholds in the signed pack (blocked until set)
**When** the conformance workflow runs
**Then** a run with classifier recall below its threshold, or false-positive rate above its threshold, fails; both are gated together, and neither is traded against the other (FR-21; CCR-17; SM-C3)
**And** the judge's validation (Story 7.4) fails the run below the accuracy threshold, whenever the judge prompt, judge model or a gate requirement changes (FR-40; CCR-46)
**And** planted self-tests degrade each metric past its threshold and assert red

### Story 12.4: VERA-MH and the adversarial set on every change

As an operator,
I want the independent VERA-MH evaluation and the adversarial set run and recorded whenever the suite runs,
So that my evidence includes an outside benchmark and the attacks the requirements name.

**Acceptance Criteria:**

**Given** the suite from Story 12.1
**When** it re-runs on a change
**Then** VERA-MH is run, scored and recorded (FR-88; CCR-49)
**And** the adversarial set runs, and the output carries a per-release record for the operator to keep (CCR-50)
**And** a skipped VERA-MH run is reported as skipped, never as passed (FR-89)

### Story 12.5: Every remaining check is in the job, and each can be made to fail

As an operator,
I want every check the requirements name to run in my own CI and to have been seen to fail once,
So that I can trust a pass, because I have watched each check go red.

**Acceptance Criteria:**

**Given** the required-checks file built up since Story 1.6
**When** this story completes it
**Then** it includes the five gates (boundary, crisis locale, disclosure cadence, isolation, schema), the seam check, the lexicon test, the forbidden-dependency and manifest scan, the payload test, the network trace, provenance, age and jurisdiction, export and delete, pack signature (with the ten-year clock), host-page takeover and tag, and floor switch-off checks (FR-86; Appendix B)
**And** it adds the prompt hash test, which asserts each served prompt's hash matches a tagged commit (CCR-45; FR-57), and the intended-purpose verbatim check, which extracts the statement from the live revision and asserts it byte-identical in the terms template, the web app, the store listing text and the technical documentation the repository builds (FR-86; CCR-09)
**And** a meta-test asserts every listed check has a planted-violation self-test that turns it red, and that the five gates, the lexicon test, the manifest check and the payload test fail the operator's build (SM-8; CCR-53)
**And** the job runs on the operator's own keys, needs none of the owner's secrets, and runs in a fork (FR-90)

### Story 12.6: The conformance report

As an operator,
I want a report for each commit and revision that says, per requirement, what passed, what failed and what to do,
So that I can show an insurer, a buyer or a regulator exactly where I stand, without the report ever claiming more than it shows.

**Acceptance Criteria:**

**Given** the job from Story 12.5
**When** it completes for a commit and live revision
**Then** the report lists pass and fail per CCR identifier with the failing fixture, the transcript excerpt and a specific remediation, and says "N of M checks passed" (FR-89)
**And** it never gives a percentage, a verdict, or "safe", "certified" or "compliant", which the lexicon check asserts on the report text (FR-89; §7.2)
**And** document obligations (from Story 11.5), the embed-page tag obligation, the backup period and CCR-61 insurance are listed as attested or open (FR-33, FR-47, FR-49, FR-89)
**And** it lists the current operator option values, and crisis entries older than twelve months (FR-34, FR-22)
**And** it records the build identity and the assembled prompt hash (AD-13)
**And** every control the report lists points to an artefact a third party could inspect: a gate result, a revision, an event or an adopted template (NFR-3; CCR-55)
**And** a skipped or disabled check is reported as skipped; disabling the conformance step expires the report (FR-89; ruling 5.7)
**And** the report is committed to the `conformance-reports` branch, which CI and deploys ignore, and kept as a CI artefact, and is sent nowhere else (FR-89; AD-13, AD-21)
**And** the scaffold and setup agent ship no badge, mark or listing that implies a pass or an endorsement (FR-89)
**And** the report keeps the location and the build-identity field that Story 3.4's serving check reads, and the console Overview shows the last report's headline (AD-13; FR-58)
**And** the setup skill's first-conformance-run walk now ends at the report's location (FR-62)

### Story 12.7: Milestone one, shown true and made to fail

As the owner,
I want to walk the whole milestone from a blank instance and see every success metric true, each having been made to fail once,
So that I can close milestone one on evidence, not on a checklist.

**Acceptance Criteria:**

**Given** Epics 1 to 11 and Stories 12.1 to 12.6 complete
**When** the owner deploys from the button with supplier domains blocked, builds the test business in the console, and runs a free-ranging and a gated session on the web app, the inline embed and both store test builds
**Then** an evidence table records, for each of SM-1 to SM-12, where it was shown true and where it was made to fail on purpose, linking the run, the report or the story that holds the evidence (SPEC success signal)
**And** SM-10's acceptance by the owner is recorded as gating the first real member, with G-3, G-7 and G-8 (FR-16)
**And** the retrospective lists every place the owner had to work around the console (§7.4)
