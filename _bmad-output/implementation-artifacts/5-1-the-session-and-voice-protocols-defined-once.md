---
baseline_commit: 5235d84
---

# Story 5.1: The session and voice protocols, defined once

Status: done

<!-- Created 24 December 2026 by bmad-create-story against 5235d84, which was `main` that day. Every cite below is against 5235d84 unless it names the archive or a URL. The first story of Epic 5. It starts before Epics 3 and 4 finish, as CHANGESET-build-order-2026-12-24 allows: it builds on nothing unbuilt.

What was read: epics:1079-1291 (Epic 5 whole) and every later mention of the protocol; the spine's paradigm, AD-1, AD-2, AD-4 to AD-7, AD-12, AD-21, AD-22, AD-24, AD-25, AD-28, the conventions, the stack, the seed and Deferred; the UX contract's M3 to M7; the archived PRD's FR-8, FR-11, FR-14 to FR-19, NFR-1 and D-10; `deferred-work.md`'s two items for this story; Story 2.1 on the voice port and Story 3.1 for the files both touch; the voice adapter, the voice service, the pack's embed, its copy script and its test, the seam check's graph, the required-checks file, its tests and the workflow. An earlier session of this step surveyed the clients and tried a CI job; its notes were used and its cites checked again.

What was tried, in a scratch worktree at 5235d84: the three Go package places of decision 4, each under the seam check (all 19 assertions pass), and one package shared by both sides (refused).

**Validation, 24 December 2026.** One round, two fresh read-only agents on the cheaper model, about 280 items.
- **Cites, quotes and counts,** about 150 items: 1 wrong (Ruling 2 said all eight comments sit in code that goes; two do not), 5 imprecise. The six criteria hold word for word, as do fact 8's and fact 9's line numbers.
- **The file against itself, the governing text and the code it touches,** about 130 items: 5 wrong, all in the mutation table (rows whose neutering could not go green, or whose change would not compile), 4 imprecise (the self-test's plants met the rules first; a read limit given to the wrong socket; the language's place in `hello`; row 16's second test), 1 gap (the resume ticket stood in for the session ticket, which AD-5 does not allow).
- Every finding was applied. **No independent agent has re-read the corrections:** the mutation table, the two tickets on a reconnection, the self-test's wording and the Owed items of 5.2, 5.8, 6.3, 10.2 and 10.5. No second round was run.
-->

**This file names no other business and not the owner** (D-15; Story 1.7's AC 2).

**How this file cites.** `spine:` the architecture spine; `epics:` `epics.md`; `prd:` the archived PRD at the archive's commit 0fe4d38; `ux:` the UX contract's `EXPERIENCE.md`; `dw:` `deferred-work.md`; `2-1:` and the like, a story file in this tree. Code is `path:line` under the repository root.

## Rulings taken under delegation — 24 December 2026

The owner's standing instructions of that day say no unattended session waits on a question: the options are set out with their costs, the recommended one is taken, and it is recorded here for the owner to ratify. Both are in `owner-queue/5-1-the-session-and-voice-protocols-defined-once.md`.

- **Ruling 1: option A, taken.** Audio travels as base64 text inside the JSON message. Reason: one frame is then one whole message that the schema describes and the drift check covers, in five languages; the cost is a third more bytes, which decision 2's one-second limit keeps off the wait for the first sound.
- **Ruling 2: option B, taken.** The stale comments in the two shells pass to Stories 10.2 and 10.5. Six of the eight sit in the turn transport and its tests, which those stories replace; two sit in files that may stay (`CaptureEngine.kt`, `TokenParityTest.kt`), and are corrected there. Reason: correcting them now changes no behaviour and costs both app builds and a run on both simulators.

Rejected: Ruling 1 options B and C; Ruling 2 option A.

## Rulings taken under delegation at the code review — 25 December 2026

The review ran on Fable 5.1 under the owner's standing instructions of 24 December 2026. One of its choices was not routine; it is recorded here and in the owner-queue file. The routine ones are in the Code Review Record.

- **Ruling 3: option A, taken. The limits the schemas state are constants in every generated source.** Two review layers found that the reader parses every `minLength`, `maxLength` and `minimum` and keeps none, so a limit changed in the schema alone drifted nowhere; the development had seen it and left it noted (`deferred-work.md`, "Noted, and left").
  - **Option A (taken): emit each limit as a constant** beside the types (`SessionAuthTicketMaxLength`; `SESSION_AUTH_TICKET_MAX_LENGTH`), and plant a changed limit in the self-test. Cost: about sixty lines across the reader, the three emitters and the self-test, and longer generated files; nothing imports them yet, so nothing else moved.
  - **Option B: leave it to the receiver stories.** Story 5.2 would write 512 and 16,000 itself, and a later change to the schema alone would pass the check green: the drift this story exists to catch. Cost of leaving it: nothing today, one silent drift later.
  - Reason: AC 4 wants the check to fail on a mismatch between the schemas and the sources that use them, and a source cannot mismatch a number it never carries. The emitters already carried the audio figures on the same reasoning.

## For the owner's read

Two questions, as they were put. Everything else in this file is a decision taken and recorded, and can be overturned.

1. **Ruling 1: how audio travels on the two sockets.** AD-5 fixes the audio's format (spine:110) and says every message type is a JSON Schema (spine:107). It does not say how sound sits in a message. The choice reaches every client, and changing it after a shell has shipped is a new protocol major.
   - **Option A (recommended): base64 text in the JSON message.** Every frame is one JSON message.
     - Cost: a third more bytes. Up, 32,000 bytes a second become about 42,700. Down, 48,000 become 64,000, about 0.5 Mbit a second while the mentor speaks.
     - Cost: one encode and one decode per chunk on each side.
   - **Option B: a JSON message that announces a binary frame, which follows it.** No extra bytes.
     - Cost: a message is then two frames that must stay paired across five languages and a dropped connection. The binary half is outside the schema, so the drift check cannot see it.
   - **Option C: one binary frame with a small header of our own.** No extra bytes and no pairing.
     - Cost: a second format, written by hand in each language, that no JSON Schema describes. AD-5 would need an edit.
2. **Ruling 2: the stale comments `dw:42` gives this story.** It names three, and the same fault stands in five more. The eight, in the two shells, name a test file: seven by a path it left (`server/storage/client_wire_vocabulary_test.go`; it is in `server/transport/`), and one by its bare name. Three of them also say it checks the capture mode, which it no longer does (fact 9).
   - **Option A: correct them here.** Cost: this story then touches `ios/` and `android/`, so it owes both builds, both unit suites and a walk on both simulators, for comments.
   - **Option B (recommended): pass them to Stories 10.2 and 10.5**, which replace that turn transport with the session socket (epics:1845, :1873, :1921), and correct the two that stand in files they keep. Cost: the comments stay wrong until then.

**No changeset.** Nothing here departs from a governing document. The spine's "Every message type … is a JSON Schema", its error convention and its copy step are followed as written.

## What the tree holds that the acceptance text assumes

1. **`protocol/` does not exist.** The acceptance text's "empty `protocol/` directory" is a directory this story makes. Git holds no empty directory.
2. **No client, instance or service speaks a socket today.** The shells post turns as JSON to `/v1/turn` and read frames of text then WAV; `web/app/App.svelte` and `web/embed/Embed.svelte` are one empty `div` each; the voice adapter posts `{"text","voice"}` to `/v1/speak` and reads a WAV (`server/adapters/voice/voice.go:93-126`; `tts/server.py:114-134`). This story leaves all of it as it is. → decision 1.
3. **The two sides cannot share a Go package.** `transport` may import `app` and `identity`; `adapters` may import `core` and `ports` (`server/cmd/seamcheck/layout.go:77-88`). Tried: an adapter importing a package under `transport` breaks assertion 2. A package under each passes all 19. → decision 4.
4. **The embed directory must sit inside a node** (dw:124; assertion 1). `go:embed` cannot name a path outside the module, so the pack is copied by `ci/copy-pack.sh` and held by `TestTheEmbeddedPackIsCurrent` (`server/adapters/pack/embed_test.go:13`). → decision 5.
5. **No JSON Schema validator is in `go.mod`.** `invopop/jsonschema` is there indirectly and only writes schemas. → decision 3.
6. **Python has no job, no test and no linter in CI**, and `tts/server.py` imports `torch` at its head (`:33-40`), so a message module must not live in it. The spine's Python is 3.12 (spine:301). → decisions 4 and 7.
7. **`web/tsconfig.json`'s `include` is a closed list** (`:16`): a new directory is not type-checked until it is added. `server/transport/web/source_test.go` walks all of `web/` (`:21-50`), and a test in it refuses a literal colour in a `.ts` file, so no comment there may hold `#` followed by three, four, six or eight hex digits. → decision 4.
8. **A required check is wired in several places**, all in one commit: the job in `ci.yml` and its place in `needs:` (`:531`); the row in `ci/required-checks.tsv`, in the workflow's order; `checkingLines` (`workflow_test.go:241`) and `timeouts` (`:301`); and in `requiredchecks_test.go` `theThirteen` (`:20`), `thirteenRows` (`:36`), "# the thirteen jobs" (`:38`), "13 of 13" (`:130`, `:132`, `:195`, `:196`), "12 of 13" (`:142`) and the comments at `:17-19`, `:35` and `:59`. **Story 3.1's Group S adds a job to the same places.** Whichever merges second counts again. → decision 6.
9. **The comments of `dw:42`** stand at `TurnTransport.swift:43`, `:49`; `CaptureEngine.kt:107`; `TurnTransport.kt:118`, `:673`; `TurnTransportTest.kt:36`; `TurnTransportDeviceTest.kt:245`; and, by bare name, `TokenParityTest.kt:32`. The test pins the engine-state words and the header names (`server/transport/client_wire_vocabulary_test.go`), and no capture mode. → Ruling 2.
10. **The end-of-turn verdict may not be a message.** It is "held under a second and never stored, logged or sent" (spine:122; prd:985). The PRD's addendum once outlined a listen call that returns "final transcripts with end-of-turn timing" (quoted at 2-1:813). → decision 2, and Owed to 5.8.
11. **AD-24 puts the GPU's state in the session's `starting` frame**, never in readiness (spine:240). FR-8 asks for "a plain 'starting up' state and no partial session" (prd:216). M4 also needs "voice isn't available on this instance yet" when no GPU is configured (ux:69). → decision 2.
12. **Limits a message must fit.** Modal: "WebSocket messages can be up to 2 MiB each" (modal.com/docs/guide/webhooks, read 24 December 2026). The Go library `coder/websocket` is reported to read at most 32,768 bytes a message unless told otherwise (its package page, read through a summary; check it if 5.2 picks it). JSON Schema 2020-12 treats `contentEncoding` as a note, not a check, on the same terms. → decisions 2 and 3.
13. **The stock voice sample is 24 kHz mono 16-bit, 9.96 seconds** (`tts/voices/stock.wav`), the format decision 2 gives a clone's reference sample.
14. **Nothing this story builds on is unmerged.** Story 3.1 is `ready-for-dev` and unbuilt; its source scan, when it lands, refuses a string literal that holds a letter and a space in some directories of `web/` (3-1:344), and the generated file holds none.

## Story

As an operator,
I want every message between clients, the instance and the voice service defined once as a versioned schema,
So that four clients and two services can never drift into different dialects of the same conversation.

## Acceptance Criteria

As epics:1091-1098 hold them. The numbering is this file's own. Each criterion drops the epics' "Then" or "And", opens with a capital where it can, and ends with a full stop.

**Given** an empty `protocol/` directory
**When** the session and voice protocols are written as JSON Schemas, versioned by major number

1. **AC 1.** The session schema defines at least `session_auth`, `hello`, `starting`, `ready`, `speech_chunk` (up and down), `transcript`, `disclosure`, `closing` and `error`, with snake_case names (AD-5; Consistency Conventions).
2. **AC 2.** The voice schema defines the Go-to-voice-service messages, carrying audio, text to speak and, for a clone, a reference sample, and no member, pseudonym or session identifier (AD-7).
3. **AC 3.** Audio up is 16 kHz mono 16-bit PCM, audio down 24 kHz mono 16-bit PCM per sentence with its text frame first (AD-5).
4. **AC 4.** A drift test compares the schemas with the Go, Python and web sources that use them, and fails on a mismatch; Swift and Kotlin join the test when their clients are rebuilt (Epic 10).
5. **AC 5.** A build step copies `protocol/` into the Go embed directory, with the stale-copy check (Consistency Conventions).
6. **AC 6.** The drift test is added to the required-checks file.

**How each is read here.**
- **AC 1.** The nine names, in decision 2's tables. `speech_chunk` and `closing` go both ways and have one shape each way. The messages of later stories are added by those stories (Owed).
- **AC 2.** Both directions of that socket. "No identifier" is a closed list of the property names the voice schema may hold (decision 3).
- **AC 3.** The formats are numbers in the schema that the check reads. "Text frame first" is an order between messages, which no JSON Schema can state: the schema's description states it, the shared `utterance` number makes it checkable, and Story 5.8 tests it on the wire.
- **AC 4.** The sources are written from the schemas by the command that checks them (decision 3). "Sources that use them" are today the four generated files; nothing imports them until 5.2, 5.6 and 5.9.
- **AC 5.** `ci/copy-protocol.sh`, and the check compares the copy byte for byte.
- **AC 6.** A job and a row named `protocol`.

## The design, as this story leaves it

```text
protocol/session.v1.json                     NEW: the session protocol, major 1
protocol/voice.v1.json                       NEW: the voice protocol, major 1
server/cmd/protocolcheck/                    NEW: reads the schemas; -write writes the sources; else compares, self-test first
  main.go  schema.go  emit_go.go  emit_ts.go  emit_py.go  selftest.go  and their tests
server/transport/protocol/embed.go           NEW: Schemas() fs.FS over the copy
server/transport/protocol/schemas/*.json     NEW: the copy ci/copy-protocol.sh writes
server/transport/sessionv1/frames.go         NEW, generated
server/adapters/voice/voicev1/frames.go      NEW, generated
web/protocol/session_v1.ts                   NEW, generated
tts/voice_v1.py                              NEW, generated; moves with tts/ at Story 5.6
ci/copy-protocol.sh                          NEW
web/tsconfig.json                            include gains "protocol"
.github/workflows/ci.yml, ci/required-checks.tsv, server/cmd/requiredchecks/*_test.go   the protocol job, its row and its pins
.gitattributes                               protocol/**, the copy and (code review) the four sources, -text
.dockerignore                                server/protocolcheck, the binary a bare build leaves
README.md                                    the Test block, the CI list, a short section on the protocol
this file, sprint-status.yaml, deferred-work.md, the owner-queue file   the record
```

Nothing else changes: no route, no port, no adapter behaviour, no schema of the database, no built web file, no image, no dependency.

### Decisions

1. **This story defines and generates; it connects nothing.** The old turn route, `/v1/speak` and the shells' transport stay until the stories that replace them (5.2, 5.6, 5.8, 10.2, 10.5).
   - Cost: the generated types have no caller until then, and the embedded copy is in no binary until 5.2 imports it.
   - Rejected: a trial socket here. It would be 5.2's work without 5.2's tickets, origin check and `dev` guard.

2. **The messages.** Every message is one JSON object in one WebSocket text frame, with a constant `type`. Fields are required unless marked. No other field is allowed.

   **Session, client to instance**

   | `$defs` key | `type` | Fields |
   |---|---|---|
   | `session_auth` | `session_auth` | `ticket`: string, 1 to 512 characters. The single-use session ticket, on a first connection and on a reconnection alike |
   | `hello` | `hello` | `protocol`: integer, at least 1, the client's major; `resume_ticket`, optional: string, 1 to 512, the one the last `ready` carried, on a reconnection |
   | `speech_chunk_up` | `speech_chunk` | `audio`: 16 kHz, at most 1 second |
   | `closing_up` | `closing` | none. The member ended the session |

   **Session, instance to client**

   | `$defs` key | `type` | Fields |
   |---|---|---|
   | `starting` | `starting` | none. The voice service is not ready; no session exists yet |
   | `ready` | `ready` | `resume_ticket`: string, 1 to 512; `resumed`: boolean |
   | `transcript` | `transcript` | `utterance`: integer, at least 1; `speaker`: `member` or `mentor`; `text`: string, 1 to 16,000 |
   | `disclosure` | `disclosure` | `utterance`: integer, at least 1; `text`: string, 1 to 16,000 |
   | `speech_chunk_down` | `speech_chunk` | `utterance`: integer, at least 1; `last`: boolean; `audio`: 24 kHz, at most 1 second |
   | `closing_down` | `closing` | `reason`: `instance_stopping` or `session_ended` |
   | `error` | `error` | `code`: `ticket_refused`, `protocol_unsupported`, `message_invalid`, `voice_unavailable` or `internal_error` |

   **Voice, instance to voice service**

   | `$defs` key | `type` | Fields |
   |---|---|---|
   | `hello` | `hello` | `protocol`: integer, at least 1; `reference_sample`, optional: 24 kHz, at most 20 seconds, a clone's sample, sent once per connection |
   | `speech_chunk_up` | `speech_chunk` | `audio`: 16 kHz, at most 1 second |
   | `speech_request` | `speech_request` | `utterance`: integer, at least 1; `text`: string, 1 to 16,000. One sentence to speak |

   **Voice, voice service to instance**

   | `$defs` key | `type` | Fields |
   |---|---|---|
   | `starting` | `starting` | none |
   | `ready` | `ready` | none. Both models are loaded |
   | `transcript` | `transcript` | `text`: string, 1 to 16,000. One finished member turn |
   | `speech_chunk_down` | `speech_chunk` | `utterance`: integer, at least 1; `last`: boolean; `audio`: 24 kHz, at most 1 second, marked |
   | `error` | `error` | `code`: `protocol_unsupported`, `message_invalid` or `internal_error` |

   What the tables rest on:
   - **`utterance`** counts the session's texts from 1, the member's and the mentor's together, and runs on across a resumed connection. A mentor's or a disclosure's text frame goes first; the `speech_chunk`s that speak it carry the same number, and the last says `last`. On the voice socket it is the number the instance gave its request. It names a sentence within one conversation, and no person or session.
   - **Audio** is signed 16-bit little-endian PCM, one channel, no header, whole samples, in standard base64 with padding. At most one second a message: `maxLength` is 42,668 for 16 kHz, 64,000 for 24 kHz, and 1,280,000 for the 20-second sample, which fits Modal's 2 MiB (fact 12). A sentence goes down as several chunks, so its first second plays before the rest arrives.
   - **No message carries an end-of-turn verdict, a confidence, a level, a language guess or any other reading of the voice** (fact 10; AD-7; AD-22). A finished turn is known by its `transcript` arriving.
   - **No session identifier goes to the client.** It holds a resume ticket, and the instance looks the session up.
   - **A reconnection sends both tickets.** AD-5 has every connection open with `session_auth` and a session ticket fetched over HTTPS from the sign-in (spine:108), and a session survive through a resume ticket (spine:109). So the client fetches a new session ticket, sends it first, and puts the resume ticket in `hello`. A stolen resume ticket alone resumes nothing. Cost: one HTTPS request on each reconnection. Rejected: the resume ticket in place of the session ticket, which would need AD-5 edited.
   - **What stays the same in every major:** `session_auth` with its `ticket`, `hello` with its `protocol`, and `error` with its `code` and the value `protocol_unsupported`. Optional fields may join them, as decision 7 allows, and the member's language joins `hello` that way (AD-6; Owed to 6.3). An old client must be able to be told it is old. The client holds the plain upgrade words; the wire carries the code, as the convention has it (spine:279).
   - Rejected: `sentence` within `turn`, two counters where one orders everything; a `message` text in `error`, since copy belongs to the checked copy tables (Story 3.1); a second type name for the client's ending.

3. **One command writes the sources and checks them: `server/cmd/protocolcheck`.** `protocolcheck -write ROOT` writes the four generated files from the schemas. `protocolcheck ROOT` renders them again in memory, compares each byte for byte, compares the embedded copy with `protocol/`, and prints what differs.
   - **It reads a strict subset of draft 2020-12** and refuses anything else by name: `$schema`, `title`, `description`, `$defs`, `$ref`, `oneOf`, `type`, `const`, `enum`, `properties`, `required`, `additionalProperties`, `minLength`, `maxLength`, `minimum`, `contentEncoding`, and one keyword of our own, `x-audio`: `{"sample_rate", "channels", "bits", "byte_order", "max_seconds"}`. A misspelt keyword is an error, where a general validator would ignore it. There is no `$id`, which would need an address.
   - **It refuses a schema that breaks a rule of this file:** a message with no constant `type`, or without `additionalProperties: false`; a name that is not snake_case; a message or property with no `description`; a message in neither direction list, or in both; two messages of one direction with the same `type`; an `x-audio` that is not mono, 16-bit and little-endian, or whose `maxLength` is not the base64 length of `max_seconds` of it; a file in `protocol/` that the command's table does not name. Added at development: a key written twice in one object, and two types the sources would write under one name. Added at the code review: an optional boolean or integer, which `omitempty` would leave out of a Go frame when false or 0; a limit below 0, or a `minLength` above its `maxLength`; and a property name that is a Python keyword, which the Python source could not load.
   - **The voice schema's property names are a closed list in the command:** `type`, `protocol`, `reference_sample`, `audio`, `utterance`, `text`, `last`, `code`. A new one is refused until the list is changed in the same commit, with its reason (AC 2; AD-7).
   - **Its table** names, per schema, each output and its language. A Swift or Kotlin row, and its emitter, is Epic 10's to add.
   - **Self-test, before every check.** It changes the parsed schemas in memory, after the rules have passed them, so no rule stands in a plant's way: it adds a field, renames a type, drops a `required`, changes a sample rate and (code review) changes a limit in each schema, and changes one byte of the copy. Each must show as a difference in every source made from that schema, or in the copy. If one does not, it exits 2. The self-test and the check call one comparison function; the check's own verdict is a line apart from the self-test's, so the mutation table can neuter either.
   - **Exit codes:** 0 when all agree, with a line such as `protocolcheck: 2 schemas, 19 messages, 4 sources and the embedded copy agree; self-test passed`; 1 with one line per difference, naming the file and the command that repairs it; 2 when it could not run, a schema is refused, or a plant did not fire. A missing source or copy is a difference, not a pass.
   - Cost: about 500 lines of Go with their tests, and a schema subset to widen when a later story needs another keyword.
   - Rejected: **sources written by hand and a test that parses them.** It needs a Python reader and a TypeScript reader, later a Swift and a Kotlin one, each able to miss a form it was not taught. **A general generator from npm or PyPI:** one tool per language, each its own pin and its own reading of the schema. **`testran` and a one-test job:** this is a command-run check like the schema gate, and its self-test is its proof of running.
   - What it cannot see: a hand-written second copy of a message beside the generated one. Stories 5.2, 5.6, 5.8 and 5.9 use the generated types and add none.

4. **Where each source lives, and its form.** Each generated file opens with `Code generated by protocolcheck from protocol/<file>; DO NOT EDIT.` and carries each description as a comment. A second major is a second file or package beside the first, since the instance accepts the current and the previous.
   - **Go:** `package sessionv1` and `package voicev1`. A constant `Major = 1`; a constant per type (`TypeSessionAuth`); a struct per message, named from its `$defs` key (`SpeechChunkUp`), JSON tags as the schema's names, `Type string` first; audio as `[]byte`, which `encoding/json` writes as standard base64; an optional field with `omitempty`; string constants per enum value (`ErrorCodeTicketRefused`); integer constants per audio field for its rate and its longest length in bytes, and (code review, Ruling 3) per limit a field states: `SessionAuthTicketMaxLength`, `HelloProtocolMinimum`. The text passes through `go/format`. No interface is exported (assertion 8).
   - **TypeScript:** `web/protocol/session_v1.ts`. `export type` per message with a literal `type`, enums as unions of literals, `FromClient` and `FromInstance` unions, `export const` for the major, the rates, the lengths and the limits. Single quotes, two spaces, semicolons, as the tree has. It is a new directory because both `app/` and `embed/` will use it, as `theme/` is.
   - **Python:** `tts/voice_v1.py`. `TypedDict` per message with a `Literal` type, `NotRequired` for an optional field, `FromInstance` and `FromVoiceService` unions, `Final` constants. Standard library only, so it imports without `torch`. It needs 3.11 or later.
   - Rejected: one Go package in `core`, which both sides could reach only through `app`. A wire format is delivery, not policy (AD-1).

5. **The copy.** `ci/copy-protocol.sh` copies `protocol/*.json` into `server/transport/protocol/schemas/`, by the pack script's method: into a directory beside the old copy, then replace. It fails if `protocol/` holds no schema or holds any other file. `embed.go` names the directory with `//go:embed schemas/*.json` and exports `Schemas() fs.FS`. The stale check is `protocolcheck`'s; `go test` runs it too (`TestTheTreeAgrees`).
   - Cost: both schemas are in the one copy, so the voice schema sits under `transport`, which does not use it. One directory is what the convention asks for.
   - The image build is unchanged: it carries `server/`, and so the copy. The `protocol` job is what holds the copy current, as the `web` job does for the web build.

6. **The job.** `protocol`, named `protocol drift`, between `pack` and `web`, ten minutes, no database. Its checking lines:

   ```text
   go build -o "$RUNNER_TEMP/protocolcheck" ./cmd/protocolcheck
   "$RUNNER_TEMP/protocolcheck" ..
   - run: python3 -I ../tts/voice_v1.py
   ```

   - It runs a built binary, because `go run` reports exit 2 as 1.
   - The last line loads the generated Python with the runner's `python3`, so a file that does not parse fails (`ubuntu-latest` carries Python 3.12; the file needs 3.11). The `web` job type-checks the TypeScript. The `vet` job compiles the Go.
   - The row: `protocol`, then "the session and voice schemas in protocol/ keep this repository's rules, the Go, Python and web sources written from them are current, the embedded copy equals protocol/, and the check's self-test fired", then `AD-5; AD-7; AD-21; Consistency Conventions`.
   - Rejected: a step in the `test` job. The epics ask for a row of its own, and a row is a job.

7. **What may change within a major.** These rules go in each schema's top `description`, so they reach every generated file:
   - Within a major, a schema may gain an optional field, a new message or a new enum value, and nothing else.
   - A receiver ignores a field it does not know. A client also ignores a message type it does not know, and treats an unknown `reason` as `session_ended` and an unknown `code` as `internal_error`. The instance answers a client, and the voice service answers the instance, with `message_invalid` for an unknown type. The instance has no error to send on the voice socket: there it ignores an unknown type (corrected at development).
   - Anything else is a new major, in a new file.
   - `additionalProperties: false` says what a sender may send. It does not tell a receiver to refuse.
   - Until the first shell ships (Story 10.7) no client is out of the operator's reach, so a story of Epic 5, 6 or 9 may still change major 1 in place, in one commit with its sources. Nothing enforces the freeze after that (Owed to 10.7).

### The tests

In `server/cmd/protocolcheck`, unless said.

| Test | Holds |
|---|---|
| `TestTheTreeAgrees` | the check over the repository's root returns 0 |
| `TestTheSessionMessages` | AC 1's nine names are in the real schema, `speech_chunk` and `closing` in both directions |
| `TestTheAudioFormats` | every `x-audio` of the real schemas is the rate decision 2 gives it: 16,000 up, 24,000 down and for the sample |
| `TestTheVoiceSchemaCarriesNoIdentifier` | the real schema passes the closed list; planted `member_id`, `pseudonym` and `session_id` are each refused |
| `TestTheSubsetIsStrict` | one planted schema per refusal of decision 3, each naming its rule |
| `TestTheEmitters` | a small schema of the test's own, holding every feature, renders to a literal expected text in each language |
| `TestTheGoTypesMatch` | by reflection over `sessionv1` and `voicev1`: each message's fields, JSON names and `omitempty` equal the schema's properties and `required`. Go cannot list a package's types, so the test holds a table that names each struct, and a message with no entry fails. It reads the schema with `encoding/json` directly and not through the command's own reader, so a fault in the reader or emitter shows |
| `TestAudioRoundTrips` | one second of samples in `SpeechChunkUp` marshals to 42,668 characters of audio, and back unchanged |
| `TestADriftIsNamed` | in a scratch tree: a hand edit in each source, a missing source, a stale copy and an extra file in the copy each give exit 1 and name the file |
| `TestASilentSelfTestFails` | with a comparison that never differs, the command exits 2 |
| `TestTheSelfTestReadsEverySource` | blind to one file at a time, the self-test misses its plant there and names the file, for every source and every file of the copy (added at development) |
| `TestWriteRepairsTheSources` | what `-write` writes, the check passes (added at development) |
| `TestItCannotRun` | no root, two roots, a flag for a root, no `protocol/`, `-write` with no root: each exits 2 with a reason (added at development) |
| `TestTheSourcesKeepTheirBytes` | `.gitattributes` marks `-text` every file the check compares byte for byte: the two schemas, their copies and the four sources; a planted control is not covered (added at the code review) |

## Settled by the record

- **One drift test over five languages, three of them now** (spine:107; epics:1096). Swift joins at Story 10.2 and Kotlin at 10.5 (epics:1873, :1921).
- **The host-frame protocol is Story 9.1's** (epics:1689), as a third schema and a row in the table.
- **The voice port is not touched.** Story 5.8 adds the listen call (2-1, Ruling 2 option C).
- **`tts/` is renamed at Story 5.6** (epics:1179), which moves the Python file and its table row.

## Tasks / Subtasks

### Preconditions

- [x] **P1.** `origin/main` holds this file. `git config user.name` prints the machine account. The seam check prints "all 19 seam assertions pass".
- [x] **P2.** Re-read facts 7 and 8 against the tree: Story 3.1 may have merged. If its Group S has, the counts start at fourteen.

### Working rules

- One commit per group, files staged by name. Every `go build` gets `-o "$SCRATCH/…"`. Push once, at the end.
- Paths in anything committed are `$WT`, `$SCRATCH` and `$ARCH`.
- Before the push: gofmt, vet, `go test -race ./...` with a database, the seam check, denyscan and the boundary gate at the tip and over the range, `protocolcheck`, `npm run check` and the web build with its copy, and the forms scan, fired on a plant first.
- This story has no screen, and touches neither `ios/` nor `android/`: no browser walk and no simulator run.

### Group A — the schemas and the command (AC 1, 2, 3)

- [x] **A1.** `protocol/session.v1.json` and `protocol/voice.v1.json`, as decision 2's tables and decision 7's rules. Each is `$defs` for the messages, a `$defs` list per direction (`from_client`, `from_instance`; `from_instance`, `from_voice_service`), each a `oneOf` of `$ref`s, and a top `oneOf` of the two.
- [x] **A2.** `schema.go`: the strict reader and every refusal of decision 3, with `TestTheSubsetIsStrict`, `TestTheSessionMessages`, `TestTheAudioFormats` and `TestTheVoiceSchemaCarriesNoIdentifier`.
- [x] **A3.** `.gitattributes`: `protocol/** -text` and `server/transport/protocol/schemas/** -text`, with a comment that says why.

### Group B — the sources and the copy (AC 4, 5)

- [x] **B1.** The three emitters and `TestTheEmitters`. Output order is the schema file's order, so read `$defs` and `properties` in order: a Go map loses it.
- [x] **B2.** `main.go` and `selftest.go`: `-write`, the check, the self-test, the exit codes.
- [x] **B3.** `ci/copy-protocol.sh`, executable, and `server/transport/protocol/embed.go`.
- [x] **B4.** Run `-write` and the copy. Commit the four sources and the copy.
- [x] **B5.** `web/tsconfig.json` gains `protocol`. `npm ci`, `npm run check`, `npm run build` and `ci/copy-web.sh` leave `server/transport/web/static/` unchanged, since nothing imports the new file. If it changes, find out why before going on.
- [x] **B6.** `TestTheTreeAgrees`, `TestTheGoTypesMatch`, `TestAudioRoundTrips`, `TestADriftIsNamed`, `TestASilentSelfTestFails`.
- [x] **B7.** Load `tts/voice_v1.py` with Python 3.12 or later: `python3 -I tts/voice_v1.py`, exit 0.

### Group C — CI and the words (AC 6)

- [x] **C1.** In one commit: the `protocol` job, its `needs:` entry, its row, and every place of fact 8.
- [x] **C2.** `.dockerignore`: `server/protocolcheck`, in the list's order.
- [x] **C3.** `README.md`: two lines in the Test block (build, run); a line in the CI list; a short section, "The protocol", with the two commands to run after a schema changes: `protocolcheck -write ..` from `server/`, then `ci/copy-protocol.sh` from the root.

### Group D — proofs and the record

- [x] **D1.** The mutation table, by one script, with `git status` clean at its end.
- [x] **D2.** `deferred-work.md`: close dw:124 (its last part was the protocol's copy); move dw:42 to Stories 10.2 and 10.5 with fact 9's list; add the Owed items below that are not already there.
- [x] **D3.** The Dev Agent Record, the owner-queue file, status and sprint row `review`.

## Guards made to fail on purpose — the mutation table

**(a)** changes the product, and the named check or test goes red. **(b)** keeps the change and neuters what is named, and it goes green. Each row runs only the check or the test it names (`-run '^Name$'`): other tests may go red too, and a row says nothing of them. A change that does not compile is not a row. "The check" is the built `protocolcheck ROOT` over a scratch copy of the tree.

| # | (a) Change | Expected red | (b) Neutered |
|---|---|---|---|
| 1 | a field renamed in `sessionv1/frames.go` | the check, exit 1, naming the file | the check's own verdict on sources |
| 2 | an enum value removed in `web/protocol/session_v1.ts` | the check, exit 1, naming the file | the same |
| 3 | a rate constant changed in `tts/voice_v1.py` | the check, exit 1, naming the file | the same |
| 4 | an optional field added to `protocol/session.v1.json` alone | the check, exit 1, naming both session sources and the copy | the check's own verdicts on sources and on the copy |
| 5 | one byte changed in the embedded copy | the check, exit 1, naming the copy | the check's own verdict on the copy |
| 6 | the rule on a file the table does not name removed from `schema.go` | `TestTheSubsetIsStrict`, that case | that case's assertion |
| 7 | the closed list of voice property names no longer consulted | `TestTheVoiceSchemaCarriesNoIdentifier` | its three planted cases |
| 8 | `closing_up` taken out of `protocol/session.v1.json`, both its `$defs` entry and its `$ref` in `from_client`, sources left as they are | `TestTheSessionMessages` | its direction assertion. (Corrected at the code review: with the `$ref` left, the reader refuses the schema and the test is red by `t.Fatal`, which no neutering of the assertion turns green; the review ran it both ways.) |
| 9 | 16,000 made 24,000 for `speech_chunk_up`, with `maxLength` to match, sources left | `TestTheAudioFormats` | its rate assertion |
| 10 | the rule that `maxLength` fits its `x-audio` removed | `TestTheSubsetIsStrict`, that case | that case's assertion |
| 11 | the rule that a message is closed removed | `TestTheSubsetIsStrict`, that case | that case's assertion |
| 12 | unknown keywords let through | `TestTheSubsetIsStrict`, the misspelt keyword | that case's assertion |
| 13 | the Go emitter leaves out `omitempty`, sources rewritten | `TestTheGoTypesMatch`, and `TestTheEmitters` | each one's assertion |
| 14 | the shared comparison made to find nothing | the check, exit 2, naming the plant that did not fire | the self-test's verdict |
| 15 | the self-test's verdict ignored | `TestASilentSelfTestFails` | its assertion |
| 16 | the `protocol` job's run line replaced with an echo | `TestEveryJobRunsItsCheck` | its assertion |
| 17 | the `protocol` row removed from `ci/required-checks.tsv` | `TestTheRealFileLoads` | its assertion |
| 18 | the comparison no longer sees an extra file in the copy (development) | `TestADriftIsNamed`, that case | its assertion |
| 19 | two types the sources would write under one name let through (development) | `TestTheSubsetIsStrict`, that case | that case's assertion |
| 20 | the self-test reads only the first source of each schema (development) | `TestTheSelfTestReadsEverySource`, naming the other two sources | its assertion |
| 21 | a field renamed in `sessionv1/frames.go` (code review; the test had no row) | `TestTheTreeAgrees` | its assertion |
| 22 | `SpeechChunkUpAudioMaxBytes` halved in `sessionv1/frames.go` (code review) | `TestAudioRoundTrips` | its two length assertions |
| 23 | `-write` drops the first byte of each source (code review) | `TestWriteRepairsTheSources` | its assertion |
| 24 | a usage error exits 1 (code review) | `TestItCannotRun` | its assertion |
| 25 | a `minimum` changed in `protocol/session.v1.json` alone (code review) | the check, exit 1, naming both session sources and the copy | the check's own verdicts on sources and on the copy |
| 26 | the Go emitter leaves the limits out, sources rewritten (code review) | the check, exit 2, naming "a changed limit" read in `sessionv1/frames.go`; and `TestTheEmitters` | the self-test's verdict; the test's assertion |
| 27 | an optional boolean or integer let through (code review) | `TestTheSubsetIsStrict`, both cases | those cases |
| 28 | a limit below 0 let through (code review) | `TestTheSubsetIsStrict`, that case | that case |
| 29 | a `minLength` above its `maxLength` let through (code review) | `TestTheSubsetIsStrict`, that case | that case |
| 30 | a Python keyword let through as a property name (code review) | `TestTheSubsetIsStrict`, that case | that case |
| 31 | `tts/voice_v1.py -text` removed from `.gitattributes` (code review) | `TestTheSourcesKeepTheirBytes`, naming the file | its assertion |
| 32 | an empty schema file reported as `EOF` again (code review) | `TestTheSubsetIsStrict`, that case | that case's assertion |
| 33 | the `maxLength` refusal names `x-audio` again (code review) | `TestTheSubsetIsStrict`, "audio whose limit does not fit" | that case's expected text, widened |

Rows 1 to 17 were reasoned, not run, when the story was written. Development ran them, added 18 to 20, and recorded the results in the Dev Agent Record. The code review ran rows 5, 6, 7, 8 (as written and as corrected), 10, 11, 12, 14, 15, 16, 17, 19 and 20 again by its own script, and rows 21 to 33 for its own guards and for the four tests that had no row: the results are in the Code Review Record. A row that does not behave as written is corrected here, with what it showed.

## Dev Notes

### Traps

- **A second `speech_chunk`.** One wire type has two shapes by direction. A reader picks the shape by which end it is, never by trying both.
- **The end-of-turn verdict** looks like a useful message. It may not be sent (fact 10).
- **`json.Decoder` keeps no key order in a map.** Read `$defs` and `properties` token by token, or generated files change order between runs.
- **`encoding/json` escapes `<`, `>` and `&`.** The emitters write text, not JSON; quote strings per language.
- **`contentEncoding` checks nothing** in a general validator (fact 12). Whoever reads a frame decodes the audio and refuses an odd number of bytes.
- **A description in a schema lands in Go, TypeScript and Python comments.** Keep it on one line, with no `*/`, no `"""`, and no `#` before hex digits (fact 7).
- **A `.py` run by path writes no cache file, but an import does.** Commit no `__pycache__`.
- **The word list.** No identifier or comment names a package denyscan forbids (`ci/forbidden-dependencies.tsv`).
- **Fact 8's numbers move together.** In `requiredchecks_test.go`, 23 lines hold `theThirteen` or `thirteenRows`. Rename them once, by script.

### Testing standards

- Every absence test has a planted control. Pins are literals. Scratch trees come from `t.TempDir()`.
- A test that reads the repository's root finds it by a marker file, as `repoRootForClient` does (`server/transport/client_wire_vocabulary_test.go`).
- The command reads no environment variable and no network.

### References

- [Source: epics.md:1079-1291, :1689, :1845, :1873, :1921] Epic 5, Stories 9.1, 10.2 and 10.5.
- [Source: ARCHITECTURE-SPINE.md:102-122, :271-283] AD-5, AD-6, AD-7, the conventions.
- [Source: EXPERIENCE.md:59-96, :187] M3 to M7 and the client's states.
- [Source: prd:213-219, :243-250, :279-319, :985, :1035] FR-8, FR-11, FR-14 to FR-19, D-10 on FR-17, NFR-1.
- [Source: deferred-work.md:42, :124] [Source: 2-1:78-81, :746, :758-760, :805-820].

## Owed to later stories

- **Story 5.2.** Uses `sessionv1` and `Schemas()`; sets the instance's read limit on the session socket above 42,668 characters of audio plus the frame; reads the resume ticket from `hello`; adds its refusal codes (front door, jurisdiction, spend ceiling, a session already open) to `error`. Says, in the session schema's description, what follows an `error` (whether its sender closes the connection) and what the instance does with a `speech_chunk` before `ready`: the code review found both unsaid, and left them to the story that builds the socket.
- **Stories 5.2 and 5.8.** A nil `Audio` marshals as `null`, which the schema refuses: a message with no samples left sends an empty slice that is not nil (recorded at development in `deferred-work.md`; the second trap there, an optional boolean or integer under `omitempty`, is closed by the reader's refusal at the code review).
- **Story 5.5.** A member's turn as text has no message here. It adds one.
- **Story 5.6.** Moves `tts/voice_v1.py` with the directory and changes the command's table row; brings a Python job, which may take over the job's third line; checks its server's own message limit against the reference sample.
- **Story 5.8.** Sets the instance's read limit on the voice socket above 64,000 characters of audio plus the frame. Tests text-before-audio on the wire. End of speech to first audio is measured without an end-of-turn message (fact 10). If a member speaking over the mentor must stop playback, it adds that message.
- **Story 5.10.** `disclosure` carries the text; its audio is `speech_chunk`s of the same `utterance`.
- **Story 5.11.** Converts a clone's sample to 24 kHz mono 16-bit, at most 20 seconds. ElevenLabs audio must pass the voice service's mark step (AD-7), and no message here carries audio to be marked: it adds one.
- **Stories 6.3, 6.4, 6.8 and 6.10.** Add the statement set, `crisis_statement`, the member's language (an optional field of `hello`) and the break prompt.
- **Story 9.1.** The host-frame schema, as a third row; the self-test's sample-rate and limit plants learn to be left out of a schema with no place for them.
- **Stories 10.2 and 10.5.** Each shell sets its read limit above 64,000 characters of audio plus the frame. The Swift and Kotlin emitters and rows; the comments of fact 9 (Ruling 2).
- **Story 10.7.** Before the first shell ships, major 1 is frozen: a check that a released schema changes only as decision 7 allows.

## Dev Agent Record

### Agent Model Used

Opus 5.6 (`claude-opus-5-6`), 24 December 2026, an unattended session.

### Debug Log References

**The mutation table,** run by one script over a scratch copy of the tree at the commit that ends the code, each file restored byte for byte. "Red" is the expected exit code with the expected text; "green" is exit 0 with the named verdict or assertion neutered.

| Rows | (a) | (b) |
|---|---|---|
| 1, 2, 3, 5 | the check, exit 1, naming the file | green |
| 4 | the check, exit 1, naming both session sources and the copy | green |
| 6 to 12 | the named test red, naming the case | green |
| 13 | `TestTheGoTypesMatch` red, and `TestTheEmitters` red | green, each with its own assertion neutered |
| 14 | the check, exit 2, naming "an added field in session.v1.json" | green |
| 15, 16, 17 | the named test red | green |
| 18, added: the comparison no longer sees an extra file | `TestADriftIsNamed` red, that case | green |
| 19, added: two types under one name let through | `TestTheSubsetIsStrict` red, that case | green |
| 20, added: the self-test reads only the first source of each schema | `TestTheSelfTestReadsEverySource` red, naming the other two sources | green |

Rows 11 and 12 each turn more than one case red (two and three), so their (b) neuters all of them. Row 20's first neutering did not switch its assertion off, by a slip in the script; corrected, it went green.

### Completion Notes List

**Built.** The two schemas (11 and 8 messages); `protocolcheck`, which reads, writes and checks; the four generated sources; the copy, its script and its embed; the `protocol` job, its row and its pins, so the required checks are fourteen; the README's words. Nothing imports the generated types or the copy yet (decision 1).

**The story against the tree, before the work.** Between 5235d84 and the branch's base only planning files changed, so every fact stood. Story 3.1 had not merged, so the counts started at thirteen.

**Decisions taken at development,** each open to being overturned:
1. **An unknown type on the voice socket.** Decision 7 had the instance answer it with `message_invalid`, and decision 2 gives the instance no `error` there. Options: add an `error` from the instance; or have it ignore the message, as a client does. Taken: ignore. A new voice message then does not break an older instance, and no message is added that nothing would read.
2. **Groups A and B are one commit.** The command does not build without its emitters.
3. **Two refusals beyond decision 3's list:** a key written twice in one object, which `encoding/json` lets the last one win; and two types the sources would write under one name, which Python would let pass in silence. A name part after an underscore must open with a letter, for the same reason.
4. **In Go, each direction's messages are a comment,** since Go has no union to carry the direction's description.

**Verified.**
- `go test -race ./...` with a database of its own and `INSTANCE_REQUIRE_DB=1`: passes, before the validation round's corrections and again on the finished code.
- gofmt, vet, the seam check (all 19), the schema gate, the isolation gate, denyscan and the boundary gate over the tree and over the range; actionlint 1.7.12 on the workflow.
- The deploy check, in full: passes with `-work` naming a directory under the home directory. Without it two runs failed before reaching the image, because this machine's Docker cannot mount the system's temporary directory, which the README describes.
- `npm ci`, `npm run check`, `npm run build` and the web copy: `static/` unchanged. A type error planted in `session_v1.ts` turned `npm run check` red, so the new directory is read.
- `python3 -I tts/voice_v1.py`: exit 0, on Python 3.14.
- A general JSON Schema validator (Python's `jsonschema`, in a scratch environment, not in the tree) accepts both schemas as draft 2020-12, nine good messages, and refuses seven bad ones.

**Validation.** One round, one read-only agent on the cheaper model, about 150 items: 2 outright wrong, 1 correction not yet recorded (decision 1 above), 2 inputs that passed with a wrong source, 2 gaps in the tests.
- Fixed: the rule that major 1 may still change was in neither description; the Go sources left out the directions' descriptions; names that become one; nine refusals with no planted case; no test that the self-test reads every source.
- Left, in `deferred-work.md`: an absurd sample rate overflows.
- **No independent agent has re-read the fixes.** The tests and the whole mutation table ran again over them.

**Not verified.** The generated Python on 3.11 or 3.12 before CI, which runs 3.12. No message has crossed a socket: that is Stories 5.2 and 5.8. No simulator or browser run: the story has no screen and touches neither app. (Code review: CI's `protocol` job on fbbf19b ran the Python line on ubuntu-latest, Python 3.12, and passed.)

### File List

New:
- `protocol/session.v1.json`, `protocol/voice.v1.json`
- `ci/copy-protocol.sh`
- `server/cmd/protocolcheck/`: `main.go`, `schema.go`, `selftest.go`, `emit_go.go`, `emit_ts.go`, `emit_py.go`, `schema_test.go`, `emit_test.go`, `sources_test.go`
- `server/transport/protocol/embed.go`, `server/transport/protocol/schemas/session.v1.json`, `server/transport/protocol/schemas/voice.v1.json`
- `server/transport/sessionv1/frames.go`, `server/adapters/voice/voicev1/frames.go`, `web/protocol/session_v1.ts`, `tts/voice_v1.py` (generated)

Changed:
- `.github/workflows/ci.yml`, `ci/required-checks.tsv`, `server/cmd/requiredchecks/workflow_test.go`, `server/cmd/requiredchecks/requiredchecks_test.go`
- `.gitattributes`, `.dockerignore`, `web/tsconfig.json`, `README.md`
- this file, `sprint-status.yaml`, `deferred-work.md`, `owner-queue/5-1-the-session-and-voice-protocols-defined-once.md`

### Change Log

- 24 December 2026: created on Opus 5.6 (claude-opus-5-6) against 5235d84 by an unattended session under the owner's standing instructions of that day; two rulings taken under delegation; status `ready-for-dev`.
- 24 December 2026: developed on Opus 5.6; status `review`. Two corrections to the text above: decision 7's sentence on an unknown message type, and the note under the mutation table, which now points to its results.
- 25 December 2026: reviewed on Fable 5.1 (claude-fable-5-1) by an unattended session under the owner's standing instructions; nineteen findings, eleven patched (six in code), one deferred to Story 5.2, seven dismissed; one ruling taken under delegation (Ruling 3, the limits as constants). Corrections to the text above: decision 3's refusal list and self-test, decision 4's constants, the design block's `.gitattributes` line, the tests table, mutation rows 8 and 18 to 33, and the Owed items of 5.2 and 9.1. Status `done`.

## Code Review Record — 25 December 2026

### Model and method

Fable 5.1 (`claude-fable-5-1`), an unattended session under the owner's instructions of 24 December 2026, reviewing the development on Opus 5.6 in pull request #16 against this file. The change reviewed was `git diff origin/main...HEAD` at fbbf19b; `main` had not moved. One validation round, counted in `.autopilot/rounds-review`: the three review layers of `bmad-code-review` (the adversarial review, the edge-case walk and the acceptance audit) ran once, in parallel, over the diff and the tree; the review then read the code at every finding before rating it, and ran what the finding claimed where a run could settle it.

### Run by the review before any patch

Every check CI runs, on this machine: gofmt; vet; `go test -race ./...` with a database of its own and `INSTANCE_REQUIRE_DB=1` (33 packages, all ok); the seam check (all 19); denyscan and the boundary gate on the tree and over the range; `protocolcheck ..` (exit 0, the summary line as decision 3 gives it); `python3 -I tts/voice_v1.py` (exit 0, Python 3.14); `npm ci`, `npm run check`, `npm run build` and `ci/copy-web.sh`, with `static/` unchanged. CI on fbbf19b: every job green on the push and on the pull request, the `protocol` job included, whose Python line ran on ubuntu-latest's 3.12, the run the development had left unverified. The deploy check was not run on this machine; its CI job on fbbf19b and on the review's head is the run.

### Findings

Nineteen, after the three layers' reports were merged (two layers found the same three things).

**Patched in code, six**, each with a test or a mutation row that would have caught it:
1. The schemas' limits were parsed and discarded, so a `minLength`, `maxLength` or `minimum` changed alone drifted nowhere. Ruling 3; mutation rows 25 and 26; the self-test's fifth plant.
2. An optional boolean or integer was accepted and given `omitempty`, so a Go sender could not say false or 0. The reader refuses one; row 27.
3. A limit below 0, and a `minLength` above its `maxLength`, were accepted. Refused; rows 28 and 29.
4. A property named by a Python keyword rendered a Python source that could not load, while the check passed. Refused; row 30. Latent today: the voice schema's closed list holds no keyword.
5. The four generated sources were not `-text` in `.gitattributes`, so a checkout that converts line endings would fail the check for them. Marked, with `TestTheSourcesKeepTheirBytes`; row 31.
6. A refusal of an audio field's `maxLength` named its `x-audio`, and an empty schema file was reported as `EOF`. Both now say the right thing; rows 32 and 33.

**Patched in the record and the words, five:** the tests table lacked three tests the tree holds, and gains the review's one; the owner-queue file now says where the develop step's routine decisions are, and that CI's Python run is the one test the development had left unverified; this file's Owed list and `deferred-work.md` agree again; mutation row 8 as written could not go green, since the reader refuses the schema before the assertion runs, and now names both edits; the README's "The protocol" wrote the sources with `go run`, against decision 6's reason, and now builds the binary as the Test block does.

**Deferred, one**, to Story 5.2 in `deferred-work.md` and the Owed list: neither schema's description says what follows an `error` (whether its sender closes the connection) or what the instance does with a `speech_chunk` before `ready`, so two clients could read the file differently. That is the socket's behaviour, which 5.2 builds and this story does not.

**Dismissed, seven**, each with its reason in `deferred-work.md`'s "Noted, and left" or already recorded there: the self-test does not exercise the reading of the tree (decision 3's design; `TestADriftIsNamed` holds it in the required `test` job); the TypeScript type named `Error` shadows the built-in in a module that imports it by name (the name AC 1 fixes; alias on import); a zero-value required `Audio` marshals as `null` (the recorded trap for 5.2 and 5.8); the self-test exits 2 on a schema with no place for a plant (owed to 9.1); a `.DS_Store` in `protocol/` fails the local check and the copy script (decision 3's rule, deliberately; CI never sees one); `distinct()` misses a message name that collides with a Go constant (the `vet` job reports it); the copy script's comment says a failure leaves the copy as it was, which its last two lines do not quite keep (the pack's script has the same shape; left).

### The mutation table, run by the review

One script in the review's scratch directory, over this worktree, every file restored byte for byte after each row and `git status` clean at the end. Sampled from the development's rows: every fifth, every row that guards a refusal or a gate, and row 8 for the auditor's finding. Then the review's own rows, and one for each of the four tests that had none.

| Rows | (a) | (b) |
|---|---|---|
| 5, 6, 7, 10, 11, 12, 14, 15, 16, 17, 19, 20 | red as the table says | green |
| 8 as written | red by the reader's refusal: `from_client: it names closing_up, which $defs does not hold` | red still: the row could not go green, as the auditor said |
| 8 as corrected | red, `from_client holds no closing message` | green |
| 21 to 24 | red, each naming its case | green |
| 25 | the check, exit 1, naming both session sources and the copy | green |
| 26 | the check, exit 2, naming "a changed limit in session.v1.json, read in server/transport/sessionv1/frames.go"; `TestTheEmitters` red on `small.go` | green, each |
| 27 to 33 | the named test red, naming the case | green |

Row 28's first plant, a `maxLength` of -9, went red by the min-above-max rule instead, so its test case now plants a `minLength` of -1, which only the rule under test catches. Three neutering edits of the script did not compile at first (an unused variable each) and were corrected; no row went red for a reason other than its guard.

### After the patches

gofmt; vet; `go test -race ./...` with the database (33 packages, all ok); the seam check (all 19); `protocolcheck ..` (exit 0, "2 schemas, 19 messages, 4 sources and the embedded copy agree; self-test passed"); `python3 -I tts/voice_v1.py` (exit 0); `npm run check` (0 errors, 0 warnings), `npm run build` and `ci/copy-web.sh` with `static/` unchanged; denyscan and the boundary gate on the tree before each commit and over the range after; the forms scan fired on a plant and then clean before each commit. The pull request is merged only once every CI job on the review's head commit has passed (the owner's instruction 6).

### What no independent agent has re-read

The review's patches and this record. The review's tests and mutation rows ran over the patches; no second round was run, as instruction 7b has it: the first round found gaps in what the reader refuses and in what the sources carry, and nothing wrong in what the tree held.

### Decisions taken at the review, routine

- What follows an `error` is deferred to Story 5.2 rather than written into the descriptions here: it is the socket's behaviour, which 5.2 builds.
- The TypeScript `Error` name stays: renaming the `$defs` key would part it from the wire name AC 1 fixes, for a shadowing that an alias on import avoids.
- The develop step's decisions 2 to 4 stay out of the owner-queue's items to ratify: they are routine, as the standing instruction of 5 October 2026 has it, and the queue now says where they are.
- The copy script keeps its comment and its last two lines, which match the pack's script; a half-removed copy is named by the next check and restored by `git checkout`.
