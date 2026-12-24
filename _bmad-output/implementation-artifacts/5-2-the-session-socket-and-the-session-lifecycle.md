---
baseline_commit: 3688ef8
---

# Story 5.2: The session socket and the session lifecycle

Status: ready-for-dev

<!-- Created 25 December 2026 by bmad-create-story, in an unattended session, against 3688ef8, which is `main` after Story 5.1's review (#16). Every cite is against 3688ef8 unless it names the archive or a URL; the archive is read at 0fe4d38.

Read by the session itself, with no extraction agents: this story's block in epics.md, Epic 4's stories, and Stories 3.8, 5.1, 5.3, 5.5 to 5.10, 6.10 and 6.11; the spine's layers, every AD, the conventions, the Stack and Deferred; the UX contract's M4, M5 and session state machine; the archived PRD's FR-8, FR-18, FR-19, FR-29, FR-53, FR-54, NFR-6 and D-10; Story 5.1's file whole; what 2.2, 2.3, 2.6, 3.2 and 3.4 leave to this story; `deferred-work.md`'s items for it; the instance's composition root, logger and stop order, the transport package, the seam check's layout assertions, the event log's migration, the setup guide and its test.

Tried in a scratch export of 3688ef8: `coder/websocket` v1.8.17 behind the tree's access log, its origin check, read limit and ping; the server's timeouts and `Shutdown` with a socket open; the seam check, denyscan and `go vet` with and without `-tags dev`; the old turn route deleted.

Validated once, by two independent agents on the cheaper model. One checked about 150 quotations, paths, line references, counts and versions against the tree: 1 wrong (what goes red when the old turn route is deleted), 3 imprecise. The other checked about 90 claims of the story against itself, the governing text and the code: 4 wrong (the tagged tests CI would not have run, a constant's assertion under the wrong tag, a log scan that could not fire, a resumed connection ending its session), 6 gaps (a start and an end in flight at the stop, an old socket's reach, the timer, three guards without a test, a resume while not ready), 3 imprecise. All 17 are fixed in the text. No second round was run: no independent agent has re-checked the fixes, which are in fact 4, decisions 1 to 5 and 7 to 10, the tests table and mutation rows 14, 28, 32 and 35 to 40. The session checked them itself. The eight criteria match the epics word for word by script. Not re-run by an agent: the trial's own observations (facts 5, 7 and 8). -->

**This file names no other business and not the owner** (D-15; CCR-59).

**How this file cites.** `spine:N` the architecture spine; `epics:N` `epics.md`; `prd:N` the archived PRD; `ux:N` the UX contract's `EXPERIENCE.md`; `dw:N` `deferred-work.md`; `2-6:N` and the like, a story file in this tree. "3.4's decision 9" is a numbered decision of that story's file. Code is `path:line` under the repository root.

## Rulings taken under delegation — 25 December 2026

The owner's standing instructions of 24 December 2026 say that no session waits on a question. Four questions were the owner's. Each is set out under "For the owner's read" with every option's cost; here each is taken. All four are in the owner-queue file.

- **Ruling 1: option C, taken. A second session is refused while the first is connected, and replaces it once it has dropped.** Reason: it is the only option that neither lets a second device cut off a live conversation nor locks a member out for two minutes after a page reload.
- **Ruling 2: option A, taken. A session lasts at most four hours.** Reason: AD-7 speaks of "the longest permitted session" and nothing sets it; four hours still lets the three-hour disclosure (CCR-04) happen inside one session.
- **Ruling 3: option A, taken. The spend ceiling is an amount in US dollars for one UTC day, and a restart starts the count again.** Reason: the count is in memory by AD-27, and a day keeps what a restart forgets small.
- **Ruling 4: option A, taken. A `dev` binary opens sessions on a draft pack; a release never does.** Reason: the tree's pack is a draft until the owner signs a final one, and no Epic 5 story could be tried before then.

Rejected: Ruling 1 options A and B; Ruling 2 options B and C; Ruling 3 options B and C; Ruling 4 option B.

## For the owner's read

**Already settled by the record, so not put.**
- **No release build opens a session** until Story 6.11 (epics:1081, epics:1117). Until then only a `dev` binary does, with test members.
- **An open session is never cut off by the spend ceiling.** The criterion refuses "a new session" (epics:1114).
- **A redeploy ends every open session.** They live in one process's memory (spine:240).

1. **Ruling 1: a member who is already in a session starts another.** AD-27 allows "one concurrent session per member" (spine:258) and does not say which one wins.
   - **Option A: refuse the new one, always.** **Cost:** a member who reloads the page has lost the resume ticket, since nothing is kept on the device (AD-6), and waits two minutes.
   - **Option B: the new one ends the old one, always.** **Cost:** opening the app on a second device silently ends a conversation in progress on the first.
   - **Option C (recommended): refuse while the first is connected; end the first if it has dropped.** **Cost:** a phone that vanishes without closing still counts as connected until a ping goes unanswered, so a new session can be refused for up to 30 seconds.
2. **Ruling 2: the longest session.**
   - **Option A (recommended): four hours.** **Cost:** a member still talking then is told the session has ended, and starts another.
   - **Option B: one hour.** **Cost:** the three-hour disclosure and most break prompts could never happen inside a session.
   - **Option C: no limit.** **Cost:** AD-7's rule on the GPU host's timeout has nothing to exceed, and a phone left open holds a session for ever.
3. **Ruling 3: what the spend ceiling counts.** The schedule has "instance spend ceiling" and no unit or period (`schedule.json:180`). Story 3.8 stores and shows it, and is not yet created.
   - **Option A (recommended): US dollars a day, UTC.** **Cost:** each restart allows up to one more day's amount; a busy day can close the doors early while the month is cheap.
   - **Option B: US dollars a calendar month.** **Cost:** every redeploy forgets the month so far, so the ceiling would rarely hold.
   - **Option C: turns or minutes in place of money.** **Cost:** the operator is billed in money and must convert.
   - If Story 3.8 has settled a unit or a period by the time this is developed, 3.8's stands and the difference is recorded.
4. **Ruling 4: the draft pack.** Story 2.6 ruled "A draft pack serves no member" (2-6:1089, decision 15), and the tree's pack is a draft (`pack/manifest.json:4`).
   - **Option A (recommended): a `dev` binary may open on a draft.** **Cost:** what is tried in development runs on unsigned-off crisis wording. No member meets it: the binary never reaches a release.
   - **Option B: refuse in every build.** **Cost:** every story from here to Epic 6 tries its sessions only in tests with a pack of their own, or waits for the signature.

**One changeset**, `docs/decisions/CHANGESET-websocket-library-2026-12-25.md`: one row in the spine's Stack table. Not applied: development applies it (task A0).

## What the tree holds that the acceptance text assumes

1. **Nothing of Epic 4 exists, and the "Given" line is Epic 4.** Stories 4.2 (sign-in), 4.7 (jurisdiction) and 4.8 (front door) are `backlog`, and so is 3.8 (the ceiling). Stories 3.2 and 3.4 are created and not built. **Development cannot start until 3.4, 3.8, 4.2, 4.7 and 4.8 are on `main`** (task P1). Every name of theirs below is a description, to be read again on the merged tree.
2. **What each is to bring,** in its own words: a sign-in token "checked against an existing member row on every request" (4.2, epics:968); "a `core` function applies the same decision at session start, for Epic 5 to call" (4.7, epics:1056); "a `core` function reports whether a member's front door is complete" (4.8, epics:1075); `Served.Current()`, false when nothing is served (3.4's decision 9).
3. **`app` may not import `identity`, and `transport` may not import `core`** (`server/cmd/seamcheck/layout.go:77-88`). So `app` receives the member lookup and the two gates as functions from `cmd/instance`, and gives `transport` types of its own. No arrow of AD-1 moves; the changeset `dw:127` allowed for is not needed. → decision 1.
4. **The old turn route is unmounted code.** `transport.go` (1,023 lines) declares five routes that no command registers; `cmd/instance` mounts only the probes and the console (`server/cmd/instance/main.go:197-199`). Deleting it with `transport_test.go` and `client_wire_vocabulary_test.go` leaves the tree building and vetted. The seam check and `TestTheRealTreePasses` are then red until the five routes leave `routes` in `layout.go`, and `TestTheRouteListIsPinned` (`server/cmd/seamcheck/seamcheck_test.go:781`), whose fixture names them, until it follows. → decision 9.
5. **The access log blocks an upgrade.** `statusRecorder` (`server/transport/health.go:93`) hides the connection: in the trial the upgrade answered 501, "http.ResponseWriter does not implement http.Hijacker". An `Unwrap` method cures it.
6. **The library's own origin check is not the criterion's.** It allows any origin whose host is the request's host, whatever its scheme: in the trial `ftp://` with the same host was accepted, and so was the app origin with a path after it. → decision 3.
7. **The library reads at most 32,768 bytes a message unless told otherwise,** and one second of speech is 42,668 characters. With 65,536 set, a 42,700-byte message was read. A ping needs a read running at the same time, or it times out.
8. **`Shutdown` returns at once with a socket open** and leaves it open (trial). `ReadTimeout` neither closes an upgraded socket nor stops a handler that has read its body: with one second set, a three-second handler finished and a socket lived on. So the server can have a read limit (dw:178). → decision 8.
9. **The default host gives a stopping instance no time.** Railway: "By default, it is given 0 seconds to gracefully shutdown before being forcefully stopped with a SIGKILL" (docs.railway.com/reference/deployments, read 25 December 2026). The setup guide sets nothing, so on Railway no `closing` frame would be sent. → decision 8.
10. **The stop signal ends `run`'s context first,** and the seam check refuses `context.Background()` outside a `main.go`, where `run` also builds the handlers (dw:179). → decision 8.
11. **The event log is ready for this story.** The conversation role may execute `append_event_log` (`server/storage/migrate/migrate.go:426`), and the bounds admit a pseudonym, a session identifier, a type and a prompt hash (`server/storage/schema/sql/0003_append_only_logs.sql:24-33`). No migration, no grant and no schedule entry is needed.
12. **No `dev` tag exists in the code.** The image refuses any build tag but the deploy check's own (`Dockerfile:25`), so a released image cannot carry it. Two files of one constant, one per tag, pass the seam check and `go vet` both ways.
13. **The assembled prompt hash is Story 5.5's criterion** (epics:1165), and `session_start` is written here. An event is never changed afterwards. → decision 6.
14. **Rotating the instance secret ends the database sessions once** (dw:211): one statement in flight can fail.
15. **5.1 left two sentences for this story to add to the schema:** what follows an `error`, and what a `speech_chunk` before `ready` means (dw:419). → decision 4.

## Story

As a member,
I want my session to open securely, survive a brief dropped connection, and end cleanly,
So that a flaky phone signal does not lose my place, and nobody else can take over my session.

## Acceptance Criteria

As epics:1108-1117 hold them. The numbering is this file's own. Each criterion drops the epics' "Then" or "And", opens with a capital and ends with a full stop. No other word differs.

**Given** a signed-in member whose front door is complete (Story 4.8) and who is not in a do-not-enter location (Story 4.7)
**When** the client asks over HTTPS for a session ticket and opens the one session WebSocket route

1. **AC 1.** The upgrade is refused unless its `Origin` is the app origin or absent (a native shell), and the console origin is refused (AD-5).
2. **AC 2.** The first frame must be `session_auth` with a single-use ticket valid at most sixty seconds, the second `hello` with the protocol major; the current and previous majors are accepted and others refused with a plain upgrade message (AD-5).
3. **AC 3.** Session start re-checks the front door and the jurisdiction gate, and refuses with a named error if either fails (FR-53, FR-54).
4. **AC 4.** The session is server-side state with a server-generated identifier, survives a dropped socket for up to two minutes through an in-memory resume ticket, and its clocks run on the session, not the socket (AD-5).
5. **AC 5.** One concurrent session per member, a per-member turn rate and the instance spend ceiling are enforced in memory, and a new session is refused with a plain reason when the ceiling is reached (AD-27; NFR-6).
6. **AC 6.** Before the instance stops it sends each open session a `closing` frame and ends it (AD-24).
7. **AC 7.** A `session_start` and a `session_end` event are written under the member's pseudonym (Appendix C).
8. **AC 8.** Session start is refused in any binary not built with the `dev` tag until Epic 6 removes this guard, which a test asserts (Epic 5 note).

**How each is read here.**
- **AC 1.** The whole origin is compared, scheme and port included. `null` is refused.
- **AC 2.** "A plain upgrade message" is the code `protocol_unsupported`; the client holds the words (5.1's decision 2). Major 1 has no previous, so today one major is accepted, and the rule is tested with numbers of the test's own.
- **AC 3.** Both are asked at every start, and neither on a resume: a resume is not a start.
- **AC 4.** The ticket alone resumes nothing. The client also needs a fresh session ticket from the same member's sign-in.
- **AC 5.** The turn rate is a function with its count and its refusal. Nothing sends a turn until Story 5.5, which calls it; here it is tested directly. The ceiling likewise counts what Stories 5.3 to 5.8 report, and nothing here costs money.
- **AC 6.** For a session whose socket has dropped, there is no one to send to: it is ended and its event written.
- **AC 7.** A process killed outright writes no `session_end`. A start with no end means that.
- **AC 8.** The ticket route, the socket and the start each refuse.

## The design, as this story leaves it

```text
protocol/session.v1.json, its copy, sessionv1/frames.go, web/protocol/session_v1.ts   eight error codes, two rules in the description
server/core/session.go            NEW: the limits, MayStart, Window; SessionID and Pseudonym if Epic 4 has not typed them
server/app/sessions.go            NEW: Sessions: tickets, start, resume, drop, end, close
server/app/spend.go               NEW: the day's count
server/app/sessionsopen_release.go, sessionsopen_dev.go   NEW: the guard, one constant file per tag
server/storage/conversation/      NEW: the conversation role's typed store: two appends
server/transport/session/         NEW: the ticket route, the upgrade, the frames
server/transport/health.go        statusRecorder gains Unwrap; the package comment moves here
server/transport/transport.go, transport_test.go, client_wire_vocabulary_test.go   REMOVED
server/cmd/instance/handlers.go   NEW: the handler builder, out of main.go
server/cmd/instance/{main,wire,logger}.go   the stop order, the timeouts, the messages
server/cmd/seamcheck/             the route list and its test
server/cmd/deploysmoke/guide_test.go, docs/setup-guide.md   the drain time
server/go.mod, server/go.sum      coder/websocket v1.8.17, direct
.github/workflows/ci.yml, server/cmd/requiredchecks/workflow_test.go   two lines in existing jobs, and their pins
README.md                         the Test block; how to run a dev binary
the spine                         one Stack row, by the changeset
```

Nothing else changes: no migration, no grant, no schedule entry, no required check, no port, no screen, no file under `ios/`, `android/` or `voice`'s side.

### Decisions

1. **Policy in `core`, state in `app`, frames in `transport`.**
   - `core.MayStart(StartFacts) StartRefusal` takes plain facts and answers the first refusal, in decision 5's order. It reads no clock.
   - `app.Sessions` holds every ticket and session in memory under one lock, which is never held during a database call or a socket write.
   - It is built from functions `cmd/instance` hands in: readiness, the served snapshot, the member by identifier, the front door, the jurisdiction gate, the ceiling, the clock, a timer and the randomness. `app` exports no interface.
   - **The timer is handed in beside the clock,** so a test fires the lapse and the four-hour end itself. Both deadlines are also compared with the clock at every start and resume, so a late timer changes nothing.
   - **Cost:** a list of functions where an interface would be one name. Assertion 8 refuses the interface.

2. **The ticket route: `POST /v1/session/ticket`,** no body, behind 4.2's member guard. It answers `{"ticket": "…", "expires_in": 60}` with `no-store`.
   - A ticket is 128 random bits in the tree's base32, kept only as its SHA-256, bound to the member, and removed by the first attempt to use it. It is accepted at exactly sixty seconds and refused after.
   - **A new ticket voids the member's last one,** so memory holds one a member.
   - **At most sixty a member in ten minutes,** then 429 `too_many_requests`. Each start and each reconnection spends one, so this is also AD-27's limit on session starts. **Cost:** a line that drops more than once every ten seconds for ten minutes is refused.

3. **The socket route: `GET /v1/session`,** on the app's mux only, so the console's host answers 404. In order:
   1. A build that opens no session answers 503 `sessions_closed`, with no upgrade.
   2. **The origin, by this package's own comparison:** absent, or equal to the configured app origin as a string. Anything else is 403 `origin_refused`. Two `Origin` headers are refused. The library is then given the same origin, and does its own check second.
   3. At most 200 sockets may be waiting to authenticate; the next is 503. Each has ten seconds for `session_auth` and ten for `hello`.
   4. The read limit is 4,096 bytes until `ready`, then 65,536. Compression stays off, the library's default.
   - **The library is `coder/websocket` v1.8.17** (ISC, no dependencies of its own, 18 December 2026). The standard library has no WebSocket server. **Rejected:** `gorilla/websocket`, whose last release is v1.5.3 of June 2024 and whose reads, writes and upgrade take no context; and frames written by hand, a parser of hostile input this tree would own.

4. **The wire.** Eight codes join `error`, in one commit with the sources:

   | Code | When |
   |---|---|
   | `sessions_closed` | this build opens no session (AC 8) |
   | `not_ready` | at a start: the instance is not ready, serves no snapshot, or in a release holds a draft pack. At a start or a resume: it is stopping |
   | `front_door_incomplete` | 4.8's function says so |
   | `jurisdiction_refused` | 4.7's function says so |
   | `spend_ceiling_reached` | the day's count is at the ceiling |
   | `session_already_open` | Ruling 1 |
   | `resume_refused` | the resume ticket is unknown, lapsed, or another member's |
   | `turn_rate_exceeded` | decision 7 |

   The schema's description gains two rules. **"After an error the instance closes the connection, and a session open on it ends."** So a client that keeps sending nonsense cannot hold a session. The one exception is decision 7's: an error on a connection that is no longer the session's own closes that connection alone. **"A speech_chunk before ready is refused with message_invalid."**
   - A refused resume never starts a new session in its place: the member is told the connection was lost (ux:77) and taps again.
   - `starting` and `voice_unavailable` are not sent here. Asking the voice service is Story 5.8's.
   - After `ready`, a `speech_chunk` is decoded, checked (whole samples, at most one second) and dropped. Nothing listens until 5.8, and nothing is kept.
   - Binary frames, text that is not JSON and unknown types are `message_invalid`. Unknown fields are ignored.

5. **The start, in this order:** the build; readiness; the draft pack; a served snapshot; the ceiling; the member's row; the front door; the jurisdiction gate; the one session. Then the event, then `ready`.
   - **The member's place is taken before the event is written** and given back if anything fails, so two starts at once cannot both pass.
   - **The stop is asked again after the event is written.** A start that finds the instance stopping ends what it opened, with its `session_end`, and answers `not_ready`.
   - The session keeps the snapshot it began with until it ends.
   - **A resume asks three things:** the build, the stop, and the two tickets. An instance that is not ready for another reason still lets a member back into an open session.
   - The identifier is 128 random bits and is never sent to the client or logged.
   - **A failed `session_start` opens nothing:** `internal_error`, and the member taps again. It is not tried twice, since a lost reply would leave two starts for one session.
   - **Cost of the order:** a member who would be refused for two reasons hears the first.

6. **The events.** `storage/conversation` writes `session_start` with the pseudonym, the session identifier and the served snapshot's assembled prompt hash, and `session_end` with the pseudonym and the identifier.
   - **The hash is written now,** though 5.5 has the criterion (fact 13): the snapshot is in hand, and a start without it could never be put right.
   - `session_end` is tried twice, two seconds apart (fact 14). Two ends for one session say nothing false. After that one line is logged, with no identifier.
   - Why a session ended is logged as a fixed word and not stored: the schedule has no field for it.

7. **The life of a session.**
   - **Connected.** A ping every 20 seconds, with ten to answer. A socket that fails, or whose 64-message queue is full, has dropped.
   - **Dropped.** Two minutes from the moment the instance sees the drop. Then it lapses: ended, event written.
   - **Resumed** by a fresh session ticket and the resume ticket in `hello`. The session is found by the resume ticket's SHA-256, and its member is then compared with the session ticket's. `ready` says `resumed`. The resume ticket stays the same for the session's life: were it changed at each `ready`, a `ready` lost with the connection would lock the member out. **Cost:** none that the second ticket does not cover.
   - **A resume wins over its own old socket,** which may still look alive. The takeover closes the old socket. Each connection has a number, and everything a connection can do to a session (drop it, end it by `closing` or an `error`, send a turn) is ignored unless its number is the current one.
   - **A new start** follows Ruling 1. The dropped session is ended first, with its event.
   - **Ended** once, by the member's `closing`, a lapse, an `error`, four hours (Ruling 2, `closing` with `session_ended`), a replacement or the stop.
   - A session's first connection lost before its `ready` was sent ends the session: the client holds no ticket to resume with. A resumed connection lost at the same point only drops again, with its two minutes, since the client still holds the ticket.
   - **The clock.** `Elapsed(now)` counts from the start and does not stop during a drop. Stories 6.8 and 6.10 read it.
   - **The turn rate:** at most 20 turns a member in any 60 seconds, counted by member, so a new session does not reset it. Over it: `turn_rate_exceeded`, which as an `error` ends the session. A person speaking cannot reach it.
   - **The spend:** `Spend.Add` takes millionths of a dollar and `Spend.Today` answers the UTC day's sum. A start is refused when the sum is at or over the ceiling. With no ceiling stored, nothing is refused.

8. **The stop, and the server's limits.**
   - Order: not ready; **sessions closed**; maintenance stopped; served; closed. New starts are refused from the first step.
   - Closing sends every connected session `closing` with `instance_stopping`, all at once with two seconds each, writes every `session_end`, then closes the sockets. The whole has five seconds. What is left is counted and logged.
   - **Closing also waits, inside its five seconds, for work already under way:** a start still writing its event, and a `session_end` being written or waiting for its second try. Otherwise the pools close under it and the event is lost.
   - Sessions run under a context made in `main.go`, separate from the stop signal's (fact 10). The handler builder moves to `handlers.go`, where the seam check reads it.
   - `ReadTimeout` and `IdleTimeout` are two minutes. No `WriteTimeout`: Story 3.6 answers an upload after up to two minutes, and its upload has two minutes to arrive.
   - **The setup guide gives the instance `RAILWAY_DEPLOYMENT_DRAINING_SECONDS` = `30`,** and its test's `platformVariables` gains the name. **Cost:** a redeploy's gap can be up to 30 seconds longer. An instance already deployed needs it set by hand: the owner-queue file has the act.

9. **The old turn route goes,** as 5.1's decision 1 said this story would do: `Route`, its five handlers, `Turn`, `Reply`, `Segment`, the headers, and the two test files. The route list becomes the sixteen that remain: the two here, the two probes and the console's twelve, plus what Epics 3 and 4 have added.
   - **Cost:** nothing pins the shells' old words any more. The shells post to a route no command registers (fact 4), and Stories 10.2 and 10.5 replace that code.
   - `core`'s time-of-day field and assertion 18 stay: dw:132 gives the assertion to this story or Story 6.4, and its subject in `core` is still there. Story 6.4 has it. `client_absence_test.go` reads the shells, and is untouched.

10. **The guard (AC 8)** is `sessionsOpen`, a constant of package `app`, false without the tag. `NewSessions` copies it to an unexported field, so `app`'s own tests can open sessions in an ordinary run and no other package can. **So the tests of `transport/session` that need an open session carry the `dev` tag,** and so do the instance's; the assertions on the two constants as a release compiles them carry `!dev`.
    - A second constant in the same two files, `draftPackServes`, is Ruling 4. Story 6.11 removes the first and keeps the second.
    - **CI:** the `vet` job gains `go vet -tags dev ./...`; the `test` job gains `go test -race -count=1 -tags dev ./app ./transport/session ./cmd/instance`. Whole packages, because `-run` over no match passes. Both lines join `checkingLines`.
    - **Rejected:** an environment variable. A setting could then open sessions in a release.

11. **What is logged:** "session refused" and "session ended", each with a fixed `reason`; "session started"; "session event failed". No identifier, ticket, origin, address or close text from a client. The access log prints one line when a socket ends, and its `ms` is the connection's length.

### The tests

| Package | Test | What it holds |
|---|---|---|
| `core` | `TestMayStart` | each refusal alone, and each pair answering the earlier |
| `core` | `TestTheWindow` | the last allowed and the first refused, and allowed again as the oldest leaves |
| `core` | `TestTheSessionLimits` | 60 seconds, two minutes, four hours, 20 a minute, 60 in ten minutes, as literals |
| `app` | `TestATicketIsSpentOnce` | a second use, a use one millisecond after 60 seconds, a voided ticket, an unknown one: each refused; the control at exactly 60 is not |
| `app` | `TestTicketsAreLimited` | the 61st in ten minutes; another member is not affected |
| `app` | `TestStartAsksEveryGate` | each function answering no gives its code, no event and no session; both gates asked at a start and neither at a resume |
| `app` | `TestADraftPackServesNoMember` | refused with the field false, open with it true |
| `app`, `!dev` | `TestTheReleaseConstants` | `sessionsOpen` and `draftPackServes` are both false as compiled |
| `app` | `TestTwoStartsAtOnce` | the event store held open: one start passes, one is `session_already_open` |
| `app` | `TestASecondStart` | refused while connected; after a drop it replaces, and the first has its one end |
| `app` | `TestADroppedSessionResumes` | at 1:59 yes, at 2:01 `resume_refused` and one `session_end`, with the timer fired and with it never fired; the same identifier and snapshot; a resumed connection lost before `ready` can resume again, a first one cannot |
| `app` | `TestAResumeNeedsBothTickets` | another member's session ticket with the right resume ticket; the right one with a wrong resume ticket |
| `app` | `TestAResumeTakesOverItsOldSocket` | the old socket is closed; its late failure, `closing`, `error` and turn each leave the session as it was |
| `app` | `TestTheClockRunsThroughADrop` | `Elapsed` after a 90-second gap includes it |
| `app` | `TestTheLongestSession` | ended at four hours, also across a drop |
| `app` | `TestTheTurnRate` | the 21st in a minute; not reset by a new session |
| `app` | `TestTheSpendCeiling` | one millionth under, at, and over; an open session goes on and resumes; the next UTC day; no ceiling |
| `app` | `TestASessionEndsOnce` | every ending of decision 7, two at the same moment included: one event each |
| `app` | `TestAFailedStartOpensNothing` | the store fails: no session, the member's place free again |
| `app` | `TestTheStopEndsEverySession` | connected, dropped and half-open; a socket that never takes its frame does not hold the others |
| `app` | `TestTheStopWaitsForWorkUnderWay` | the event store held open: a start in flight at the stop opens nothing and has its end; an end in flight, or waiting for its second try, is written before closing returns; a resume during the stop is `not_ready` |
| `storage/conversation` | `TestTheSessionEvents` | both rows as the conversation role writes them: pseudonym, identifier, types, hash; the chain verifies |
| `storage/conversation` | `TestAnEndIsTriedTwice` | a connection ended between; a third failure is returned with its SQLSTATE and no text |
| `transport/session`, `dev` | `TestTheOriginIsExact` | absent and exact pass; the console's, `null`, another scheme, another port, a path, the request's own host, two headers: 403 |
| `transport/session`, `dev` | `TestTheFirstTwoFrames` | any other frame first, `hello` twice, silence for ten seconds, a binary frame: refused and closed |
| `transport/session`, `dev` | `TestTheMajorRule` | with a current of 3: 2 and 3 pass, 1 and 4 do not; with 1: only 1 |
| `transport/session`, `dev` | `TestTheReadLimits` | 4,097 bytes before `ready`; a full second of audio after it; 65,537 bytes |
| `transport/session`, `dev` | `TestEveryRefusalHasItsCode` | every `app` refusal maps to a code the schema's enum holds, then the connection closes |
| `transport/session`, `dev` | `TestASilentSocketIsDropped` | an unanswered ping; a reader that stops reading |
| `transport/session`, `dev` | `TestSpeechIsCheckedAndDropped` | before `ready`, an odd byte, over a second: `message_invalid` |
| `transport/session`, `dev` | `TestTheTicketRoute` | the shape, `no-store`, 401 without a sign-in, 429 |
| `transport/session`, `dev` | `TestTheWaitingSocketsAreBounded` | with the cap lowered to two: the third socket is 503, and one that authenticates frees its place |
| `transport/session`, `!dev` | `TestAReleaseAnswersClosed` | both routes answer 503 `sessions_closed`, the socket before its origin is read |
| `transport` | `TestTheAccessLogLetsAnUpgradeThrough` | 101 through `AccessLog`, and one line with the route |
| `cmd/instance`, `!dev` | `TestNoSessionOpensInARelease` | with every other gate passing: the ticket and the socket both answer 503 `sessions_closed`, and no event |
| `cmd/instance`, `dev` | `TestASessionEndToEnd` | sign-in, ticket, socket, `ready`, a cut connection, a resume, `closing`, two events |
| `cmd/instance`, `dev` | `TestTheStopSendsClosing` | the frame arrives, the end is written, and the steps are in decision 8's order |
| `cmd/deploysmoke` | `TestTheGuideGivesTheInstanceTimeToStop` | the guide's instance table holds the drain time, longer than the stop's own limits added together |
| `cmd/instance` | `TestTheServerHasItsLimits` | `newServer`'s `ReadTimeout` and `IdleTimeout` are two minutes and its `WriteTimeout` is zero |
| `cmd/instance`, `dev` | `TestTheSessionLogScan` | a real session run to its end, closed by the client with a planted close text: the ticket, the resume ticket, the identifier, the pseudonym, the audio and the close text are none of them in the log, and "session ended" is |

## Earlier instructions this story does not follow

- **"Adds the messages `transport.go`'s five handlers log to `cmd/instance/logger.go`'s list"** (dw:163): those handlers go.
- **"passes `Hijacker` and `Flusher` through"** (dw:163): `Unwrap` alone, which the standard library and this one both follow.
- **"Story 5.5 records the snapshot's assembled prompt hash in `session_start`"** (3.4's "Owed to later stories"): written here (decision 6). 5.5 keeps the criterion and its test.
- **"Sessions are refused while readiness is not nil"** (dw:163): starts are. A resume is refused only while the instance is stopping (decision 5).
- **"A session is also refused while `Pack.Draft` is true"** (2-6:981): in a release (Ruling 4).

## Tasks / Subtasks

### Preconditions

- [ ] **P1.** Stories 3.4, 3.8, 4.2, 4.7 and 4.8 read `done` in `sprint-status.yaml` on `main`, and each one's function of fact 2 is in the tree. If one is missing, stop: write `failed: Story <n> is not on main` to the result file and change nothing else.
- [ ] **P2.** Read each of those names on the merged tree and record where it differs from facts 1 and 2: the member guard, the app origin's variable, the client's address behind the host's proxy, the pseudonym's reader and its role, the two gates, the ceiling's unit and period (Ruling 3), `Served`.
- [ ] **P3.** Recount: the route list, the seam assertions, the stop steps, the required checks. Read `dw` by its words, not by the line numbers here.
- [ ] **P4.** `coder/websocket`'s releases since v1.8.17 and any advisory. Take the pinned one unless an advisory names it; a newer one changes the changeset, and is recorded.
- [ ] **P5.** `git config user.name` prints the machine account; both gates exit 0 on the tip; Postgres runs. Read the acceptance text again at the heading "Story 5.2".

### Working rules

- One commit per group, files staged by name, the tree green at each. Every `go build` has `-o "$SCRATCH/…"`. One push, at the end.
- Clocks in tests are handed in. No test sleeps for a limit; a socket test uses limits of its own, in milliseconds.
- This story has no screen and touches neither shell: no browser walk and no simulator run. Task F2 drives a running `dev` binary in their place.

### Group A0: the changeset

- [ ] **A0.** Apply `docs/decisions/CHANGESET-websocket-library-2026-12-25.md` with its checks, and move its status line. If the write is refused, record it, put the edit in the owner-queue file, and carry on.

### Group A: the wire (AC 2, 3, 5, 8)

- [ ] **A1.** The eight codes and the two rules in `protocol/session.v1.json`; `protocolcheck -write`; `ci/copy-protocol.sh`; the check exits 0; the web build leaves `static/` unchanged.
- [ ] **A2.** Remove the old turn route and its two test files; the package comment; the route list and `TestTheRouteListIsPinned`, whose fixture names routes that are gone.

### Group B: `core` and the store (AC 3, 5, 7)

- [ ] **B1.** `core/session.go` and its tests.
- [ ] **B2.** `storage/conversation` and its tests. The store is built only in `cmd/instance`.

### Group C: `app` (AC 2 to 8)

- [ ] **C1.** The guard's two files, tickets, start, `TestStartAsksEveryGate`.
- [ ] **C2.** Drop, resume, lapse, replacement, the longest session, the clock, one end.
- [ ] **C3.** The turn rate, the spend, the stop and what it waits for.

### Group D: `transport` (AC 1, 2)

- [ ] **D1.** `Unwrap`, and the module in `go.mod`.
- [ ] **D2.** The ticket route and the socket route, with their tests, run with `-tags dev` and without. Both patterns join the seam check's list with their reason.

### Group E: the instance (AC 6, 8)

- [ ] **E1.** `handlers.go`; the wiring; the timeouts; `TestTheServerHasItsLimits`; the logger's messages.
- [ ] **E2.** The stop order. The three tests that pin the steps gain one: `instance_test.go:369`, `stop_test.go:85` and `:139`.
- [ ] **E3.** The tagged tests, `TestTheSessionLogScan` among them, the two CI lines and their pins.
- [ ] **E4.** The setup guide's row, `platformVariables` and `TestTheGuideGivesTheInstanceTimeToStop`; the README.

### Group F: proofs and the record

- [ ] **F1.** The mutation table, by one script, with `git status` clean at its end.
- [ ] **F2.** Drive a `dev` binary on localhost with a client that is not Go (Node 24 has a WebSocket client built in): sign in a test member, open, cut the connection, resume, wait out a lapse, open twice, stop the instance while connected. Then a release binary: the ticket refused. Record what each showed and the event log's rows.
- [ ] **F3.** Every check CI runs, both gates over the tip and the range, the forms scan fired on a plant first.
- [ ] **F4.** The Dev Agent Record; `deferred-work.md` (close dw:127, :163, :178, :179, :211, :290 and :419 for this story; add "Owed to later stories"); the owner-queue file; status and sprint row `review`.

## Guards made to fail on purpose — the mutation table

**(a)** changes the product and the named test goes red. **(b)** keeps the change, neuters the named assertion, and it goes green. A row runs only its named test, with the tag the tests table gives it. A change that does not compile is not a row.

| # | Change | Must fail |
|---|---|---|
| 1 | the origin check removed, the library's left | `TestTheOriginIsExact` |
| 2 | the origin compared by host alone | `TestTheOriginIsExact` |
| 3 | a ticket is not removed when used | `TestATicketIsSpentOnce` |
| 4 | a ticket's life made 61 seconds | `TestATicketIsSpentOnce`, `TestTheSessionLimits` |
| 5 | the ticket limit not asked | `TestTicketsAreLimited` |
| 6 | `hello` accepted first | `TestTheFirstTwoFrames` |
| 7 | the previous major refused | `TestTheMajorRule` |
| 8 | every lower major accepted | `TestTheMajorRule` |
| 9 | the front door not asked at the start | `TestStartAsksEveryGate` |
| 10 | the jurisdiction gate not asked at the start | `TestStartAsksEveryGate` |
| 11 | the resume window made three minutes | `TestADroppedSessionResumes` |
| 12 | a resume does not compare the member | `TestAResumeNeedsBothTickets` |
| 13 | a refused resume starts a new session | `TestADroppedSessionResumes` |
| 14 | the connection number not compared when a connection ends the session | `TestAResumeTakesOverItsOldSocket` |
| 15 | the clock restarts at a resume | `TestTheClockRunsThroughADrop` |
| 16 | the member's place is taken after the event | `TestTwoStartsAtOnce` |
| 17 | a second start always replaces | `TestASecondStart` |
| 18 | the four-hour end removed | `TestTheLongestSession` |
| 19 | the turn rate counted by session | `TestTheTurnRate` |
| 20 | the ceiling refuses only above it | `TestTheSpendCeiling` |
| 21 | the ceiling also refuses a resume | `TestTheSpendCeiling` |
| 22 | `closing` not sent at the stop | `TestTheStopSendsClosing`, `TestTheStopEndsEverySession` |
| 23 | sessions closed after the server | `TestTheStopSendsClosing` |
| 24 | `session_end` written without the once | `TestASessionEndsOnce` |
| 25 | `session_start` written with no pseudonym | `TestTheSessionEvents` |
| 26 | a failed start event ignored | `TestAFailedStartOpensNothing` |
| 27 | `sessionsOpen` true in the release file | `TestNoSessionOpensInARelease` |
| 28 | `draftPackServes` true in the release file | `TestTheReleaseConstants` |
| 29 | `Unwrap` removed | `TestTheAccessLogLetsAnUpgradeThrough` |
| 30 | the read limit left at the library's | `TestTheReadLimits` |
| 31 | one refusal mapped to a code the schema lacks | `TestEveryRefusalHasItsCode` |
| 32 | "session ended" logs the client's close text as its `reason` | `TestTheSessionLogScan` |
| 33 | the `dev` test line in CI replaced with an echo | `TestEveryJobRunsItsCheck` |
| 34 | the drain time removed from the setup guide | `TestTheGuideGivesTheInstanceTimeToStop` |
| 35 | the stop not asked again after the start's event | `TestTheStopWaitsForWorkUnderWay` |
| 36 | closing does not wait for an end under way | `TestTheStopWaitsForWorkUnderWay` |
| 37 | the deadline not compared at a resume, only the timer | `TestADroppedSessionResumes` |
| 38 | the cap on waiting sockets not asked | `TestTheWaitingSocketsAreBounded` |
| 39 | `ReadTimeout` removed | `TestTheServerHasItsLimits` |
| 40 | a resumed connection lost before `ready` ends the session | `TestADroppedSessionResumes` |

Reasoned, not run: no code exists yet. A row that behaves otherwise is corrected here with what it showed. Rows 27, 28 and their tests are read without the tag: under `-tags dev` both constants are true.

## Dev Notes

### Traps

- **A socket's request context is no signal.** After the upgrade it does not end when the client goes. The read loop's error is the signal.
- **A session outlives its request.** Nothing it starts may hang from `r.Context()`, or a resumed session dies with its first socket.
- **A ping needs a read in progress** (fact 7). The library's close handshake needs one too, so close with a bound.
- **The lapse timer races a resume.** It takes the lock and checks that the session is still dropped, on the same connection number.
- **Never write to a socket under the lock.** One stalled phone would stop every member.
- **The event log's append takes a lock until it commits** (`server/storage/console/console.go`, on `PackLoaded`). One short transaction for each event, and never one for many.
- **A nil `Audio` marshals as `null`** (dw:420).
- **`encoding/json` ignores the case of a key and takes the last of two.** That is harmless here: the ticket is checked, not trusted.
- **A `closing` goes both ways** with different shapes. Pick the type by direction.
- **`allowedKeys` drops a log key it does not know,** so a leak under a new key shows nothing. Row 32 uses `reason`, which must be on the list.
- **`-tags dev` changes what `./...` compiles.** Run the seam check and denyscan as they are: both read every file.
- **`Origin` can be sent by a native client too.** It proves nothing about a shell; the ticket does.
- **Do not say "safe" in any message** (the Copy convention, spine:284).

### Testing standards

3.2's hold: tests beside what they test, database tests under `INSTANCE_REQUIRE_DB=1` with none skipped, "nothing written" proven by counting rows beside a control that writes. Socket tests run a real server on a loopback port. Every absence test has a planted control.

### References

- The acceptance text: the heading "Story 5.2" in epics.md. Epic 5's note (epics:1081); 5.5 (epics:1154), 5.8 (epics:1210), 6.10 (epics:1444), 6.11 (epics:1459).
- AD-1 (spine:76), AD-5 (spine:102-110), AD-7 (spine:122), AD-10 (spine:141), AD-12, AD-24 (spine:240), AD-27 (spine:258), the conventions (spine:271-284), the Stack (spine:288 on).
- FR-53, FR-54 (prd:542-552); NFR-6 (prd:1040); CCR-02 and CCR-04 (prd:970-971); the event log's row (prd:1318).
- `github.com/coder/websocket` v1.8.17, read in the module cache. Railway, "Deployments", read 25 December 2026.

## Owed to later stories

- **Story 3.8.** The ceiling's unit and period (Ruling 3); its default; the day's sum on the Overview, from `Spend.Today`, saying that a restart starts it again.
- **Stories 5.3 and 5.4.** Each model call reports its cost to `Spend.Add`, from the token counts and a price table with its date.
- **Story 5.5.** The member's turn as text: a new message; calls the turn rate, whose refusal ends the session (decision 7); stores nothing while a session is ended. The prompt hash is already written (decision 6). What becomes of a reply in progress when the socket drops: nothing here replays a frame.
- **Story 5.7.** The host's function timeout exceeds four hours (Ruling 2).
- **Story 5.8.** `starting` and `voice_unavailable`, asked before the start; the use of `speech_chunk`; a limit on audio sent faster than it is spoken; the GPU's cost to `Spend.Add`; whether a silent open session is ended sooner than four hours.
- **Story 5.9.** The words for the eight codes, checked by Story 3.1's lists. Drafts: `spend_ceiling_reached` "no new sessions can start today — please come back tomorrow"; `session_already_open` "a session is open on another device — end it there first"; `resume_refused` as M5 has it, "the connection was lost". A page reload starts a new session.
- **Stories 6.8 and 6.10.** Read `Elapsed`. The break prompt and the disclosure run through a drop.
- **Story 6.11.** Deletes `sessionsOpen` and its test, keeps `draftPackServes`, and changes the Overview's "no session can start" (`web/console/Overview.svelte`), which is true of every release until then.
- **Story 8.4.** Deleting a member ends their live session and voids their ticket: `Sessions` ends one by member already, for Ruling 1.
- **Stories 10.2 and 10.5.** The shells' old transport has no server side any more.

## Dev Agent Record

### Agent Model Used

### Debug Log References

### Completion Notes List

### File List

### Change Log

- 25 December 2026: created by an unattended session under the owner's standing instructions of 24 December 2026, against 3688ef8. Four rulings listed for the owner's read and each taken under delegation; one changeset written and not applied; the owner-queue file started. Status ready-for-dev.
