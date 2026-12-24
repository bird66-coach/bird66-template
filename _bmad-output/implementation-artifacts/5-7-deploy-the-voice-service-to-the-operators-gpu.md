---
baseline_commit: 1621d90
---

# Story 5.7: Deploy the voice service to the operator's GPU

Status: ready-for-dev

<!-- Created 25 December 2026 by bmad-create-story, in an unattended session, against 1621d90, which is `main` after Story 5.6 (#31). Every cite is against 1621d90 unless it names the archive, a package or a URL.

Read by the session itself, with no extraction agents: epics:1079-1225, :2001, :2020; the spine's AD-2, AD-4, AD-7, AD-18, AD-20, AD-28, Stack, environments and Deferred; the archived PRD's FR-8, D-8, D-14, A-2 and NFR-1, 2 and 6; M4 and the Overview row of the UX contract; all of `voice/`; the parts of `config`, `cmd/instance`, `transport/console`, `cmd/seamcheck` and `web/console` it touches; Stories 4.1, 4.8, 5.2 and 5.6 where they meet it; the setup guide and the test that holds it; Modal's documentation, terms and data processing addendum as they stood on 25 December 2026, and the source of its client at 1.5.5 and 1.7.1.

Tried here, with no account and no call to Modal: the app declared under both client versions (fact 3); how client 1.7.1 reads this Dockerfile and its `.dockerignore` (fact 5); a drop from root to the service's user with a listed environment, the file-size limit and the core-dump switch, in the image's own base under plain Docker (facts 4 and 6); a WebSocket client against 503, 401, 429, a redirect, and `starting` then `ready` (fact 8); the client's lock file under denyscan's dependency scan (fact 3). Not tried: anything at Modal, and anything on a GPU.

Validation: one round, three read-only agents: one on the cites and quotes, one on the design against the code and the sibling stories, one on the host's claims against its saved pages, terms, prices and client source. About 385 claims checked; the story statement and the eight criteria were copied from epics.md by script and found exact. 45 findings, some made by two of them; 13 called outright wrong. The ones that changed the design: the dump switch broke `smoke.py`'s own plant (tried afterwards, and so it does); the write test could not have failed; the service would have had root's home folder; there is no runner for tests of the page; a closed connection or an error before `ready` had no answer; a voice service on the developer's own machine would have been refused; the existing tests that decisions 6 and 9 break were not named. Nearly all were taken, the rest answered in the text. A second round was allowed and was not run, so no agent has re-checked the fixes: decision 1's hour, decision 2's home folder, decision 3's limits and the plant, decision 7's outcomes, decision 9's loopback rule and test field, decision 11's `door` and `probe.py`, and the tests and mutation rows that go with them. -->

**This file names no other business and not the owner** (D-15; CCR-59).

**How this file cites.** `epics:` `epics.md`; `spine:` the architecture spine; `prd:` the archived PRD; `ux:` `EXPERIENCE.md`; `dw:` `deferred-work.md`; `4-1:` and the like, a story file in this tree; `modal:` a page under `modal.com/docs/`. Code is `path:line` under the repository root. "The host" is Modal; "the service" is `voice/server.py`.

## Rulings taken under delegation — 25 December 2026

The owner's standing instructions of 24 December 2026 say that no session waits on a question. Five questions were the owner's. Each is set out under "For the owner's read" with every option's cost; here each is taken.

**Delegated ruling 1: what the service runs as at the host.** Options: A, a Modal Server; B, a Modal web Function, as Story 5.6 and the spine assumed; C, another GPU host.
- **Taken: A.** **Why:** Modal keeps what passes through a Function for up to seven days, which would be members' audio and words. It keeps nothing that passes through a Server. **For the owner:** it moves one pinned version and one sentence of AD-7, by `docs/decisions/CHANGESET-voice-host-2026-12-25.md`, and a Server has no timeout to set.

**Delegated ruling 2: memory snapshots.** Options: A, none; B, a snapshot of the processor's memory; C, one of the GPU's memory too.
- **Taken: A.** **Why:** the first cold start has not been measured, B leaves the load onto the GPU still to do, and C is an alpha feature. **For the owner:** if the measured wait is too long, this is the first thing to open again.

**Delegated ruling 3: whether opening the console starts the GPU.** Options: A, no: the Overview shows what the instance last saw, and a button asks; B, every opening asks; C, the GPU never sleeps.
- **Taken: A.** **Why:** the only way to ask a sleeping GPU is to wake it, and that is paid for. **For the owner:** the Overview can say "not asked since this instance started".

**Delegated ruling 4: where in the world the GPU runs.** Options: A, in the broad area that holds the routing region, at 1.15 times the price; B, anywhere, at the plain price; C, in one narrow region, at 1.75 times.
- **Taken: A.** **Why:** with B a member's voice can be processed on another continent, at a distance nobody chose. **For the owner:** about $1.11 an hour of running time in place of $0.96.

**Delegated ruling 5: how long an idle GPU stays up.** Options: A, five minutes; B, one minute, the host's default; C, twenty minutes.
- **Taken: A.** **Why:** it covers a member who comes straight back, and the gap between the service listening and its models being loaded. **For the owner:** about nine US cents after each last session.

## For the owner's read

Prices below are Modal's of 25 December 2026, for one L4, two processor cores and 16 GiB of memory: $0.000268 a second, which is $0.96 an hour, before any regional factor. They are floors: use above what is asked for is billed too.

**Already settled by the record, so not put.**
- **An L4, provisionally** (epics:1201; spine:404). The class is fixed after the latency measurement.
- **The deploy, the token and the terms are the owner's own acts.** This story builds what they need and proves all that can be proved without them. The first deploy, the first run on a GPU, the held connection and the cold-start figures wait in the owner-queue file.
- **No GPU, no session** (ux:69).

**Ruling 1: what the service runs as** (AC 1, AC 5; facts 1 to 3).
- **Option A (recommended): a Server.** **Cost:** the pinned client moves from 1.5.5 to 1.7.1. The host sets no timeout, so the service carries its own. A request that finds the GPU asleep is answered 503 and must be made again. This kind of app is six months old.
- **Option B: a web Function.** **Cost:** each session's audio and words sit at Modal for up to seven days, against AD-7 and FR-15.
- **Option C: another host.** **Cost:** the spine is written round Modal. The search, the terms and the deploy would begin again.

**Ruling 2: snapshots** (AC 4; fact 7).
- **Option A (recommended): none.** **Cost:** every cold start loads the models from the image. Nobody knows yet how long that takes.
- **Option B: the processor's memory.** **Cost:** it saves the imports and the reading of the weights, and not the load onto the GPU. A copy of the process is kept at the host for 30 days. The service would have to be split into a part before the snapshot and a part after.
- **Option C: the GPU's memory too.** **Cost:** alpha, by the host's own label.

**Ruling 3: the console and the GPU** (AC 6; fact 8).
- **Option A (recommended): a button.** **Cost:** what the Overview shows can be old, so it always shows its time. One press on a sleeping GPU costs about nine cents for the idle time and the start on top.
- **Option B: ask at each opening.** **Cost:** the same each time the console is opened, asked for or not.
- **Option C: always on.** **Cost:** about $810 a month.

**Ruling 4: where the GPU runs** (AC 2; fact 9).
- **Option A (recommended): the broad area.** `us`, `eu` or `ap`, by the routing region. **Cost:** 15 per cent more. Fewer machines to choose from, so a cold start may wait longer, and if the area has no L4 free the service does not start.
- **Option B: anywhere.** **Cost:** a session may cross an ocean twice in each turn, and its latency changes from one cold start to the next.
- **Option C: one narrow region.** **Cost:** 75 per cent more, and the smallest choice of machines.

**Ruling 5: the idle time** (AC 7).
- **Option A (recommended): five minutes.** **Cost:** about nine cents after the last session of each run.
- **Option B: one minute.** **Cost:** a member who drops and returns waits for a cold start. If loading takes over a minute with nobody connected, the host can stop the service before it is ready.
- **Option C: twenty minutes.** **Cost:** about 37 cents each time.

## What the tree and the host hold that the acceptance text assumes

1. **Modal keeps a Function's payloads.** Its data-retention table gives "Inputs and outputs" of Functions, web Functions among them, as "Up to 7 days, then deleted", and the payloads of Servers as "Not stored — proxied directly to the serving container" (`modal:guide/security`). Story 5.6 told this story to use `@modal.web_server` (5-6, "Owed to later stories"), which is a Function. → Ruling 1; decision 1.
2. **A Server has no timeout.** "Request timeouts cannot be customized within Modal and must be set by the client or server code" (`modal:guide/servers`). The page gives no limit on how long a connection may last, and does not say there is none. "The Modal function timeout" of AC 5 therefore has no setting to name. → decision 3; AC 5's reading.
3. **The pinned client has no cap for a Server.** `app.server()` in 1.5.5 refuses `max_concurrency` as an unknown argument; 1.7.1 takes it and `restrict_modal_access` (tried). 1.5.5 does let the word through under `experimental_options`, and nothing says whether the host then honours it. The client is not in the image. A lock of 1.7.1 alone holds 27 packages, and denyscan reads it and finds nothing to refuse; with `websockets` it is 28. → decision 4; the changeset.
4. **The host runs every container as root.** "Modal containers always run as root (uid 0)" and `USER` is ignored (`modal:guide/existing-images`). The image's `USER service` (`voice/Dockerfile:55`) does nothing there. A root process that starts the service as uid 10001, with no other groups and a listed environment, works in the image's own base: the service can write to its home and `/tmp` and nowhere else tried (tried). → decision 2.
5. **The host's builder has no stage to name.** `Image.from_dockerfile` takes no target, so it builds to the last stage, which is `gpu` (`voice/Dockerfile:49`). It reads `voice/.dockerignore` and would send the ten files that file allows (tried). It wants `python` and `pip` in the image, and the image has removed `pip`; for image builders after 2024.10 the client's source installs nothing into the image. → decision 1.
6. **No read-only root is offered** for a Server: `app.server()` has no such argument. A process can bind itself instead. With its file-size limit at zero, a write to a file fails with "File too large", and pipes, sockets and the null device still work. With its dumpable switch off, Linux makes no core dump, a piped one included (the switch was set and read back; no crash was tried). It also closes the process's `/proc` entries to others of the same user. All of this was tried under plain Docker, and the host runs containers under gVisor or small virtual machines (`modal:guide/security`). → decision 3; dw:491, dw:501.
7. **Snapshots:** the processor's are generally available, the GPU's are alpha, and both are kept for 30 days (`modal:guide/memory-snapshots`; `modal:guide/security`). → Ruling 2.
8. **A sleeping Server answers 503,** and the request that found it asleep starts it. A request with no token is answered 401 and starts nothing (`modal:guide/servers`). So the instance cannot learn that the GPU sleeps without waking it. At the cap the same page says 429, and the changelog's entry for 1.6.0 says 503. In the trial, a client that follows redirects sent the token on to a second server on the same host name. No page says how long an open WebSocket counts as one request, for the cap or for keeping a container up. → decisions 7 and 8.
9. **Six routing regions for Servers:** `us-east` (the default), `us-west`, `ca-central`, `eu-west`, `ap-south` and `ap-southeast-2`. A Function's "can only be set during the initial deployment"; the page on Servers says nothing either way. The client takes any word at all as a region (tried), so a slip of the pen is found by the host or by nobody. → decision 5.
10. **A Server's address may not end in `modal.run`.** The client's own help gives `https://user--my-app.us-west.modal.direct`, with the routing region in it. The seam check's list of vendor hosts has `modal.run` alone (`server/cmd/seamcheck/layout.go:800`). → decisions 8 and 10.
11. **The endpoint's host is on the outbound allow-list already** (`server/config/config.go:591`), and there is no variable for a token. The adapter in the tree still posts to `/v1/speak` (`server/adapters/voice/voice.go:100`), which the service no longer has, until Story 5.8 writes the client. → decisions 6 and 7.
12. **The Overview says only whether a GPU is configured** (`server/transport/console/console.go:95`; `server/cmd/instance/console.go:101`).
13. **From stories not on `main`, to be read again there.** 5.2: the session socket, the order of a start, the four-hour limit, the two constants of the `dev` build, and `coder/websocket` v1.8.17 in `go.mod`. It leaves `starting` and `voice_unavailable` to Story 5.8 (5-2:168, :409); AC 6 asks for them here. 4.1: the role `gpu_host`, the party with the endpoint's host, and `MayServe`. 4.8: "Publishing the GPU host's record asks every member again" (4-8:457). → decisions 9 and 10.
14. **Modal's terms answer what the record asks.** The agreement in force, "Effective May 2026", says Modal will not, without written consent, "train any AI model using Customer Data". Its own people may use customer data only to provide the service and mend it, or as the customer permits in writing. The data processing addendum is part of it (modal.com/legal/terms, /legal/dpa). → decision 10.

## Story

As the owner acting as operator,
I want the voice service deployed to a per-second GPU in my own Modal account, reachable only by my instance,
So that recognition and speech run on hardware I control, and the console tells me honestly when voice is ready.

## Acceptance Criteria

As the epics give them (epics:1199-1208; the story statement is epics:1193-1195). The numbering is this file's own. Each criterion drops the epics' "Then" or "And", opens with a capital and ends with a full stop. No other word differs.

**Given** the voice service from Story 5.6
**When** the operator runs the documented deploy command with their Modal credentials

1. **AC 1.** The service is deployed as a Modal app with a concurrency cap, authenticated by a Modal proxy token stored as an instance secret, on an L4 GPU provisionally (AD-7; spine Deferred).
2. **AC 2.** The routing region is set at first deploy to the one nearest the members, recorded, and cannot be changed afterwards (AD-4).
3. **AC 3.** The GPU host is recorded as a named processor with its processor terms record, and added to the outbound allow-list (D-14; AD-4).
4. **AC 4.** Memory snapshots are taken only before the first request (AD-7).
5. **AC 5.** The Modal function timeout exceeds the longest permitted session, and the story proves a WebSocket held beyond it (AD-7; spine Deferred).
6. **AC 6.** The console Overview shows the GPU state (not configured, starting, ready) and the provider account; a session request during a cold boot gets `starting` and no partial session (FR-8).
7. **AC 7.** Cold start from scale-to-zero to a ready session is measured and recorded for the owner (A-2).
8. **AC 8.** The deploy command and the proxy-token rotation are documented for the setup agent to walk (Epic 11).

**How each is read here.**
- **AC 1.** The command is built, documented and checked against the pinned client. Running it is the owner's act. "Stored as an instance secret" is the variable `INSTANCE_TTS_TOKEN` in the operator's hosting (AD-20).
- **AC 2.** "Recorded" is the region's own word in the app's name, and so in the address the instance holds. "Cannot be changed" is made true here: another region is another app (decision 5).
- **AC 3.** Story 4.1 builds the record and its tab, and this story gives its values. The allow-list entry follows from the endpoint, and is held by a test.
- **AC 4.** No snapshot is taken, so none is taken after a request (Ruling 2). A test holds the switch off.
- **AC 5.** The host has no such timeout (fact 2). The service has one instead, of four and a half hours, and Story 5.2's longest session is four. The proof is `check.py hold`, for four hours and ten minutes, on the owner's deployment. Here it runs for seconds against the real service with stand-in models.
- **AC 6.** The three states are shown, and two more that honesty needs: "not asked" and "failed", with a reason. A session request waits after `starting` and opens only once the service is ready.
- **AC 7.** `check.py cold` measures from the first refused request to `ready`, five times, each from a sleeping GPU. The figures are the owner's to run; the owner-queue file has the place for them.
- **AC 8.** Two sections of `docs/setup-guide.md`. Each step ends in something that can be seen.

## The design, as this story leaves it

```text
voice/host/
  app.py                    NEW   the Modal app: one Server, its limits, and the root process that starts the service
  check.py                  NEW   door, cold and hold, against a deployed service
  requirements.in, .txt     NEW   modal 1.7.1 and websockets 17.4 for the operator's machine, held to hashes
  tests/test_app.py, tests/test_check.py   NEW
voice/modal.sh              NEW   runs the pinned client
voice/lock.sh               one lock more
voice/server.py             a quiet limit, a longest connection, the file-size limit, no dumps
voice/check/probe.py, smoke.py   a token; `smoke.py -host`; the limit read back; the log's plant
voice/tests/                the new limits
server/config/config.go     INSTANCE_TTS_TOKEN
server/adapters/voice/
  host.go                   NEW   asks the host for the service, and keeps what it last saw
server/app/                 the gate at a session's start; `voiceOptional` beside 5.2's two constants
server/transport/session/   sends `starting`, then waits
server/transport/console/   the GPU's state; POST /v1/console/gpu/check
server/cmd/instance/        wire, the parties, the Overview, two messages and two keys of the log
server/cmd/seamcheck/       one vendor host, one route
web/console/                Overview.svelte, api.ts, copy.json; the built site
.github/workflows/ci.yml, server/cmd/requiredchecks/workflow_test.go   one line in the voice job, and its pin
docs/setup-guide.md, README.md, voice/README.md
the spine and epics.md      by the changeset
this file, sprint-status.yaml, deferred-work.md, the owner-queue file
```

Nothing else changes: no port, no migration, no grant, no schedule entry, no required check, no protocol message, nothing in the shells.

### Decisions

1. **The app is one file, `voice/host/app.py`,** with one class, `Voice`, under `@app.server(...)`. As literals: `gpu="L4"`, `cpu=2.0`, `memory=16384`, `port=8081`, `max_concurrency=4`, `scaledown_window=300`, `startup_timeout=300`, `exit_grace_period=3600`, `restrict_modal_access=True`, `enable_memory_snapshot=False`, `unauthenticated=False`. `target_concurrency` and every `_containers` argument stay unset.
   - **One container.** The host's page says that leaving `target_concurrency` unset is how to have a single one, and prefers it to `max_containers=1`, which would stop a new version from starting beside the old.
   - **Four connections.** Both models are shared and take turns (`voice/server.py`, `Service`), so more would only wait longer. Four is a guess until Story 5.12 measures.
   - **A deploy waits up to an hour for live connections,** the most the host allows, and then ends them. **Cost:** any session still going an hour after a deploy loses its voice then, however young it was. The guide says to deploy when nobody is talking.
   - The image is `Image.from_dockerfile` on `voice/Dockerfile` with `voice/` as its context. A test holds `gpu` as the last stage. `voice/modal.sh` sets `MODAL_IMAGE_BUILDER_VERSION=2026.10`, so that no older workspace setting asks for `pip`.
   - `VOICE_REGION` is read where the module loads, and the host loads the module again inside the container. So the Server is given the same variable by `env=`; without it the container would refuse to start.
   - Rejected: `modal server deploy --image`, which starts the image's own command. That command would run as root, and the image would have to be published first.

2. **The service does not run as root.** `@modal.enter()` starts `python server.py` in `/app` with `user=10001`, `group=10001`, `extra_groups=[]`. `@modal.exit()` sends SIGTERM and waits 20 seconds.
   - **`HOME` is set to `/home/service`,** never passed on: the starting process is root, whose home the service cannot write, and the voice's load writes its caches there before `ready` (dw:501).
   - The rest of its environment is a list: `PATH`, `LD_LIBRARY_PATH`, the names the Dockerfile sets, and those that begin `NVIDIA_` or `CUDA_`. The host's identity token and its `PYTHONPATH`, which would put the client's packages before the image's, do not pass. A test reads the Dockerfile and fails if it sets a name the list lacks. The host may also leave that token in a file; `restrict_modal_access` is what makes it worth nothing.
   - **If the service dies, the host replaces the container:** its health checks watch the port, not the process that started it (`modal:guide/servers`). Nothing here watches it a second time. A service that cannot load therefore starts over for as long as somebody asks, and a check stops asking after ten minutes.
   - `VOICE_PORT` is set to the port the Server names, from one constant.
   - **Cost:** whether uid 10001 may open the GPU's device files at this host is unknown until the first run. If not, the service says so before `ready`, in the host's log.

3. **What the service holds itself to,** in `voice/server.py`:
   - `LONGEST_SECONDS = 16_200`: a connection of four and a half hours is closed. This is the timeout of AC 5.
   - `QUIET_SECONDS = 300`: a connection from which nothing has come for five minutes, while the service was waiting to read, is refused with `message_invalid` and closed. It counts from `ready`: a connection waiting for the models may rightly be silent for longer. It closes dw:501's live connection that says nothing. Time spent holding a full queue is not counted. Story 5.8 sends silence while it waits (5-6, "Owed to later stories"), so a session never meets it.
   - In `silence()`, after `ready`: `RLIMIT_FSIZE` to zero, and on Linux `prctl(PR_SET_DUMPABLE, 0)`. The first stands in for the read-only root of dw:501, and CI shows it. The second answers dw:491: a dump is not made, so none can be piped anywhere.
   - **`smoke.py` changes with it.** It plants its log line through `/proc/1/fd` as the service's user, which the dump switch closes (tried: "Permission denied", for root in the container too). That one plant moves to an `exec` of its own with `--privileged`, which works (tried); the file plants stay as they are. The limit is read from `/proc/1/limits`, which stays open (tried): a write from a second process would show nothing, since the limit is the service's own.
   - **Cost:** a library that writes a file after `ready` now fails, and the session with it. CI's whole session shows that none does on a processor. On a GPU the driver may want shared memory after `ready`; the first run shows it. If it does, the limit comes off, and the drop to uid 10001 is what is left.
   - Rejected: a read-only root as `docker run --read-only` in CI. It would prove a setting the host does not have.

4. **The client is pinned and run by one script.** `voice/host/requirements.txt` is made by `lock.sh` for any platform, each package held to a hash (AD-28). `voice/modal.sh <arguments>` makes an environment outside the repository with `uv`, installs with `--require-hashes`, and passes its arguments to `modal`. `voice/modal.sh check …` runs `check.py` in the same environment.
   - The script reads and prints no credential. `modal setup` keeps the operator's in their home folder.
   - **Cost:** 28 packages and `uv` on the operator's machine.

5. **The region is the app's name.** `VOICE_REGION` is required and has no default. One of fact 9's six, or the deploy stops and lists them with the places they serve. The app is `mentor-voice-<region>` and the Server is `voice`.
   - So a deploy with another region makes a second app at a second address. It never moves the first, and the first goes on running until the operator stops it. The guide says so.
   - The container's area follows from a table: `us-east`, `us-west` and `ca-central` give `us`; `eu-west` gives `eu`; `ap-south` and `ap-southeast-2` give `ap` (Ruling 4). `VOICE_AREA` overrides it, with `anywhere` for Option B. The guide says that a Canadian operator's GPU runs in the United States unless `VOICE_AREA=ca` is set, at 1.75 times the price.
   - If a Server's address is built as a web Function's is, its first label holds 63 characters, which leaves 28 for the workspace's name with the longest region. The host's pages do not give a Server's form.
   - **Only the instance talks to the host,** so for latency its place counts, and AD-4 says "nearest the instance's members". The guide follows AD-4. Two apps can be measured side by side if the two differ.

6. **One variable, `INSTANCE_TTS_TOKEN`,** the host's token id and secret joined with a full stop, sent as `Authorization: Bearer`.
   - It must be 1 to 512 visible ASCII characters with no space, else `ErrInvalid`. When the endpoint is set and is not this machine, an empty token is `ErrMissing`, so an instance never starts with a voice service it cannot use. It is never logged and never in an error.
   - **One value and not two,** so that a rotation cannot be half made. Two tokens may be live at the host at once, so no `_PREVIOUS` is needed.
   - **Cost:** an instance that has an endpoint and no token stops at its next deploy. None is known.
   - The token opens every Server and web Function of the workspace that asks for one, and the guide says to keep the workspace for this alone.

7. **Asking the host: `adapters/voice/host.go`.** A concrete type, `Host` (AD-2), with three methods: `Seen()`, what was last seen and when; `Check()`, which starts a check in the background unless one is running; and `Wait(ctx)`, which joins the running check or starts one, and returns when it ends. `app` receives them as functions, as 5.2 has it, since it may not import an adapter.
   - **A check** opens the WebSocket at `/v1/voice`, sends `hello` with the protocol's major, and reads. A 503 is `starting`: wait two seconds and try again. An answer of `starting` is `starting`: keep reading. `ready` ends it, and the connection is closed. It ends as failed after ten minutes.
   - **A connection closed before `ready`, and a 502 or 504,** are `starting` too, and tried again: a container that fell over or was taken away is replaced. If it never comes, the ten minutes say so. An `error` message is `service_error`, and ends the check.
   - **The states:** `not_asked`, `starting`, `ready`, and `failed` with one of `token_refused` (401, 403), `full` (429), `no_answer` (no connection at all), `service_error`, `not_the_service` (anything else) and `too_long`.
   - **If the host answers 503 when it is full,** as its changelog says, a full host reads as starting, and the check gives up after ten minutes. `check.py door` finds out which of the host's two pages is right. Here one check runs at a time and nothing else is open, so the instance cannot fill the host. Story 5.8 holds one connection for each session, and counts them.
   - It uses `coder/websocket`, with the proxy variables ignored and **redirects refused**, so the token goes to the configured host and nowhere else. No `Origin` is sent, since the service refuses one.
   - It logs `voice host ready` with `waited_ms` and `cold`, and `voice host failed` with `reason`. `cold` is whether a 503 was seen.
   - `Client.Speak` is left as it is. Story 5.8 replaces it, and keeps the connection a check opened.
   - **Cost:** a session start asks each time, which adds a round trip or two when the GPU is awake.
   - Rejected: the host's management API, which could say "asleep" without waking it. It needs a credential for the whole account inside the instance.

8. **The Overview.** `GET /v1/console/overview` gives `gpu` as `state`, `reason`, `at`, `waited_ms`, `host`, `provider` and `account`; `state` gains `not_configured`, and `configured` goes. `POST /v1/console/gpu/check`, for a signed-in operator, starts a check and answers with the same object.
   - `provider` and `account` are read from the address by a function in `adapters/voice`: for a host that ends in `.modal.run` or `.modal.direct`, "Modal" and what stands before the first `--`. For any other host both are empty and the page shows the host.
   - The page reads the Overview again every three seconds while the state is `starting` and the page is in view. It never starts a check by itself (Ruling 3).
   - The words, each a row of `copy.json`: "not asked since this instance started"; "starting, asked at "; "ready when last asked, at "; ", after "; " seconds of starting"; "The GPU host refused the token."; "Every place on the GPU is in use."; "The GPU host did not answer."; "The voice service answered with an error."; "Something else answered at this address."; "The voice service was not ready within ten minutes."; "GPU host"; "account "; "Ask the GPU now"; "This starts the GPU if it is asleep, and you pay for the time it runs. It stops five minutes after the last session." The row `console.overview.gpu.not_configured` stays and `.configured` goes.
   - **Cost:** "ready" may be old, and only its time says so.

9. **The gate at a session's start.** Story 5.2's order (5-2, decision 5) gains one step after the jurisdiction gate and before the one session: the voice service. So a member whom another gate refuses never wakes the GPU.
   - No endpoint, or no complete terms record for the host: `error` with `voice_unavailable`, and nothing is asked. The reason is logged as a fixed word. **A service on this machine needs no record,** since 4.1 makes no party of it (4-1, decision 6).
   - Otherwise the instance asks. If `ready` comes within one second the start goes on. If not, it sends `starting` once and waits. When the service is ready **the whole order is asked again from the top,** then the event is written and `ready` sent. A failed check is `voice_unavailable`.
   - While it waits there is no session: no place taken, no event, no resume ticket. A client that leaves ends its own wait and not the check, which others may share.
   - In a `dev` build with no endpoint, a session opens without a voice, so that Story 5.5's work and its tests go on. It is a third constant, `voiceOptional`, beside 5.2's two, false in a release and held by `TestTheReleaseConstants`. `NewSessions` copies it to a field, as it does `sessionsOpen` (5-2, decision 10), so that `app`'s own tests go on opening sessions in an ordinary run. It goes when Story 6.11 removes its neighbour.
   - 5.2 gave these two words to Story 5.8. AC 6 asks for them here, so 5.8 finds them built.
   - **Cost:** a member waits up to ten minutes on "starting up" before hearing that voice is not available; from this story a release needs a GPU for every session, which is what ux:69 says.

10. **The host as a named processor.** Story 4.1's party already follows the endpoint, so nothing new decides it. The guide gives the record's values, for the operator to check against the pages and enter: role "GPU host"; the name "Modal"; the host exactly as in the address, and never `modal.run`, which would cover every customer's; the terms by their date ("Effective May 2026" on the day read); training, ruled out by the terms; who can read it, named people for stated reasons; the day the agreement came into force.
    - It says to publish the record before the first member joins, since publishing it later asks every member again (4-8, "Owed to later stories").
    - `vendorHosts` gains `modal.direct`, with a plant of its own in `TestVendorCallingCodeOnlyUnderAdapters`, whose one plant today is `modal.run`.

11. **The three checks a person runs,** all in `voice/host/check.py`, which needs `websockets` and nothing of the service's. It takes the address as its argument and the token from `VOICE_TOKEN` or a hidden prompt, and never prints it.
    - `door`: no token is 401; a wrong token is refused; a wrong path is 404; an `Origin` is 403; a `hello` with the largest reference sample is answered `message_invalid`, which shows that a message of that size passes the host; and with four connections open a fifth is refused, with 429 or with 503, and it says which.
    - `cold`: five times, wait seven minutes with nothing open, then time from the first 503 to `ready`. A first answer that is not 503 is reported as warm and not counted. It prints each figure, the middle one and the worst. About 45 minutes, and less than a dollar.
    - `hold`: one connection for 15,000 seconds, sending a second of silence each second, then one sentence asked for and heard. About $4.60. It fails with the second at which the host ended it. **One failure proves no limit:** the host can take a GPU away at any moment, and is likelier to the longer it runs. Run it again; two ends at about the same second are a limit.
    - The first run on a GPU is Story 5.6's own check: `smoke.py -host ADDRESS` runs `probe.py` with the token and judges what it brings back. It skips the search of the container, which it cannot reach. `probe.py` retries a 503 for as long as the ten minutes of decision 7: today it retries only when nothing answers (`voice/check/probe.py:127`), and a sleeping GPU would end it.

12. **The setup guide** gains "## The voice service on a GPU" and "## Rotating the voice token", after "## Rotating the secret".
    - The first: the workspace; `voice/modal.sh setup`; the region, chosen once, with the table; `VOICE_REGION=… voice/modal.sh deploy voice/host/app.py`; the token; the two variables on Railway; the terms record; "Ask the GPU now" until it reads ready; the three checks; what it costs; how to stop it (`voice/modal.sh app stop`).
    - The second: make a second token; set `INSTANCE_TTS_TOKEN` and apply it, which restarts the instance and ends its sessions; see "ready" in the Overview; delete the first token. In that order voice is never without a working token.
    - It says plainly that nobody has walked it yet, as the guide's last section does for Railway.
    - Neither heading joins `walkHeadings`: voice comes after the first deploy.

13. **CI.** The voice job gains one line. It runs `voice/host`'s tests in the image's own base, as root, with `requirements.txt` installed by hash. They need no account and no route to the host. The line joins `checkingLines`. No new job and no new required check.

### The tests

| Where | Test | What it holds |
|---|---|---|
| `voice/host` | `test_the_server_as_declared` | every argument of decision 1, as literals, caught at the call; and that the real client takes them |
| `voice/host` | `test_the_region_is_required` | unset, empty and `us-weast` stop with the six listed; each of the six gives its app name and area; `VOICE_AREA` overrides |
| `voice/host` | `test_the_module_loads_in_the_container` | loaded a second time with only what `env=` carries, as the host loads it |
| `voice/host` | `test_the_service_is_not_root` | as root, with a stand-in for the service: uid and group 10001, no other group; cannot write in `/app`; `HOME` is `/home/service` and can be written; the planted identity token and `PYTHONPATH` are absent |
| `voice/host` | `test_the_environment_list` | every name the Dockerfile's `gpu` build sets is on the list; the last stage is `gpu` |
| `voice/host` | `test_door`, `test_cold`, `test_hold` | each against a stand-in host that asks for a token and sleeps; each can fail: a door left open, a warm start, a connection cut early |
| `voice/tests` | `test_a_quiet_connection_is_let_go`, `test_the_longest_connection` | with the limits shortened; a full queue is not quiet, and neither is the wait before `ready` |
| `voice/tests` | `test_silence_after_ready` (extended) | a file written after `ready` fails, and one written before it does not; the dumpable switch reads 0 on Linux |
| `voice/check` | `smoke.py` | the service's own limit, read in the real container, is zero; the log line is still planted and found; `TESTS_AT_LEAST` raised |
| `config` | `TestTheVoiceToken` | required with an endpoint elsewhere and not with one on this machine; each refused shape; in no error (`TestNoErrorHoldsTheValueItRefused` gains it). It is asked for after the supplier's hosts are refused, so `TestASupplierHostIsRefused` still sees its own refusal |
| `config` | `TestTheAllowList` (extended) | the address of a deployed Server puts its exact host on the list; the three cases that set a voice endpoint gain a token |
| `adapters/voice` | `TestAsk` | 503 then `starting` then `ready`; a close before `ready`, a 502 and an `error`; each failure's reason; the ten minutes, by a clock the test moves |
| `adapters/voice` | `TestTheTokenStaysAtTheHost` | a redirect is not followed and a second server sees nothing; the token is in no error and no log line |
| `adapters/voice` | `TestOneCheckAtATime` | ten callers, one connection, and it is closed at the end |
| `adapters/voice` | `TestTheProviderAccount` | both endings; another host; a look-alike such as `modal.run.example` |
| `adapters/voice` | `TestTheHostOutlastsASession` | `LONGEST_SECONDS` in `server.py` is above `core`'s longest session |
| `app` | `TestTheReleaseConstants` (5.2's, extended) | `voiceOptional` is false in a release |
| `cmd/seamcheck` | `TestVendorCallingCodeOnlyUnderAdapters` (extended) | a planted `modal.direct` address |
| `app` | `TestTheVoiceGate` | its place in the order; the terms, and none asked for a service on this machine; the whole order asked again after a wait; a gate that closed meanwhile refuses |
| `transport/session` | `TestAColdStart` (`dev`) | `starting` once, then `ready`; no event and no place until then; a client that leaves; `voice_unavailable` |
| `cmd/instance` | `TestTheOverviewReadsThePackAndTheVoice` (changed) | the five states; the account; reading the Overview dials nothing |
| `cmd/instance` | `TestThePartiesInUse` (4.1's, extended) | a deployed Server's exact host is the `gpu_host` party |
| `transport/console` | the route tests | the new route: signed in only, and the origin rule its neighbours have |
| `cmd/deploysmoke` | `TestTheVoiceSection` | the guide's commands name files that exist, the six regions are the app's six, and the two headings are there once |

**The page has no test of its own.** The web tree has no test runner, and this story adds none. Its states, its words, that nothing is asked without a press, and that it stops reading again once ready, are B3's walk in a browser, written down in the Dev Agent Record.

## Settled by the record

- **The service makes no outbound call** (spine:100). Every weight is in the image, and `HF_HUB_OFFLINE=1`. The host offers no switch to cut a Server's network, so this rests on the code and on 5.6's run with no route out.
- **What the host logs.** Before `ready`, the service's own lines, which hold nothing of a member. After it, nothing (5-6). Modal keeps a container's log for a day on its smallest plan and 30 days on the next.
- **A GPU container can be taken away at any moment** by the host, and that cannot be switched off for a GPU (`modal:guide/preemption`). What a member hears then is Story 5.8's.
- **Sessions open only in a `dev` build** until Epic 6 closes (epics:1081).

## Tasks / Subtasks

### Preconditions

- [ ] **P1.** `origin/main` holds this file and the code of Stories 4.1 and 5.2. `git config user.name` prints the machine account; both gates exit 0 on the tip. Read again there everything fact 13 names.
- [ ] **P2.** Whether Stories 4.8, 5.3 and 5.5 are on `main`: decisions 9 and 10 touch files of theirs.
- [ ] **P3.** Modal's pages on Servers, security and existing images, and its terms, read again. If a Server's payloads are no longer "Not stored", stop: Ruling 1 falls.
- [ ] **P4.** The releases of `modal` since 1.7.1. Take the pinned one unless an advisory names it.

### Working rules

- **Nothing is deployed and Modal is not called.** The owner's credential file may be on the machine: do not open it. Run `modal` with an empty home folder, so that it cannot find one.
- One commit per group, files staged by name, the tree green at each. Every `go build` gets `-o "$SCRATCH/…"`.
- Paths in anything committed are `$WT`, `$SCRATCH` and `$ARCH`. **No token, and nothing shaped like one:** build a planted one from pieces, since `server/core/keyshapes.go:78` knows the shape.
- Before the push: gofmt, vet with and without `-tags dev`, `go test -race ./...` with a database, the seam check, denyscan and the boundary gate at the tip and over the range, and the forms scan, fired on a plant first.

### Group A — the host's side (AC 1, 2, 4, 5)

- [ ] **A0.** Apply the changeset, with its checks, and its line in the spine's memlog. The sprint row reads `in-progress`.
- [ ] **A1.** The lock, `voice/modal.sh`, `app.py` and its tests (decisions 1, 2, 4, 5).
- [ ] **A2.** `server.py`'s limits, their tests, and `smoke.py`'s write (decision 3). Run the whole smoke on this machine or let CI show it, and say which.
- [ ] **A3.** `check.py`, `probe.py`'s token and `smoke.py -host`, against stand-ins (decision 11).
- [ ] **A4.** The CI line and its pin (decision 13).

### Group B — the instance's side (AC 1, 3, 6)

- [ ] **B1.** The token, README's table (decision 6).
- [ ] **B2.** `host.go` and its tests (decision 7); the vendor host (decision 10).
- [ ] **B3.** The Overview, the route, the page, the built site (decision 8). Walk it in a browser against a stand-in host: every state, and the button.
- [ ] **B4.** The gate (decision 9), with and without the tag.

### Group C — the record (AC 7, 8)

- [ ] **C1.** The guide's two sections and their test (decisions 10 and 12); `voice/README.md`, whose "Nothing here has run on a GPU yet" stays true.
- [ ] **C2.** The mutation table, by one script.
- [ ] **C3.** `deferred-work.md`: dw:338 closed; of dw:166, dw:491 and dw:501 this story's parts closed, and what waits for the owner's run named; every line of "Owed" below.
- [ ] **C4.** The Dev Agent Record, the owner-queue file, status and sprint row `review`.

## Guards made to fail on purpose — the mutation table

**(a)** changes the product, and the named check goes red. **(b)** keeps the change and neuters the named assertion, and it goes green. Rows were reasoned, not run, when this was written; a row that behaves otherwise is corrected with what it showed.

| # | (a) Change | Expected red |
|---|---|---|
| 1 | `max_concurrency` is dropped from the app | `test_the_server_as_declared` |
| 2 | `unauthenticated=True` | `test_the_server_as_declared` |
| 3 | `enable_memory_snapshot=True` | `test_the_server_as_declared` |
| 4 | the app is a web Function again | `test_the_server_as_declared` |
| 5 | an unset region falls back to `us-east` | `test_the_region_is_required` |
| 6 | the region leaves the app's name | `test_the_region_is_required` |
| 7 | `env=` no longer carries the region | `test_the_module_loads_in_the_container` |
| 8 | the service is started without `user=` | `test_the_service_is_not_root` |
| 9 | it is given the whole environment | `test_the_service_is_not_root` |
| 10 | a stage is added after `gpu` in the Dockerfile | `test_the_environment_list` |
| 11 | the quiet limit counts a full queue | `test_a_quiet_connection_is_let_go` |
| 12 | `LONGEST_SECONDS` becomes 14,000 | `TestTheHostOutlastsASession` |
| 13 | the file-size limit is not set | `test_silence_after_ready`, `smoke.py` |
| 14 | the dumpable switch is not set | `test_silence_after_ready` |
| 15 | an endpoint elsewhere needs no token | `TestTheVoiceToken` |
| 16 | the token is in the refusal | `TestNoErrorHoldsTheValueItRefused` |
| 17 | redirects are followed | `TestTheTokenStaysAtTheHost` |
| 18 | a 503 ends the check as failed | `TestAsk` |
| 19 | a close before `ready` ends the check as failed | `TestAsk` |
| 20 | the service is given root's `HOME` | `test_the_service_is_not_root` |
| 21 | two callers make two checks | `TestOneCheckAtATime` |
| 22 | reading the Overview starts a check | `TestTheOverviewReadsThePackAndTheVoice` |
| 23 | `modal.run.example` reads as Modal | `TestTheProviderAccount` |
| 24 | the terms are not asked | `TestTheVoiceGate` |
| 25 | after a wait the order is not asked again | `TestTheVoiceGate` |
| 26 | the event is written before the voice is ready | `TestAColdStart` |
| 27 | `voiceOptional` is true in a release | `TestTheReleaseConstants` |
| 28 | `modal.direct` leaves the vendor hosts | `TestVendorCallingCodeOnlyUnderAdapters` |
| 29 | the new route is registered for `Door` | the route tests |
| 30 | the guide names a seventh region | `TestTheVoiceSection` |
| 31 | the CI line becomes an echo | `TestEveryJobRunsItsCheck` |

## Dev Notes

### Traps

- **`app.py` is loaded twice,** once on the operator's machine and once in the container, where the Dockerfile is not there. Nothing at the top of the file may need it. `modal.is_local()` tells the two apart.
- **The class must sit at the top of the module.** The client refuses one made inside a function.
- **Set the file-size limit last in `silence()`,** after the `ready` line: with standard output sent to a file, as a test may do, the line itself would fail.
- **Python ignores the signal a too-large write sends** and raises `OSError` 27. So does C code in the same process, but a library may handle the error badly. A crash after `ready` in the first GPU run points here first.
- **A new `exec` turns the dumpable switch on again.** It is set in the service, not in the process that starts it.
- **`coder/websocket` gives the response beside the error** when the upgrade is refused; read the status there. The error's text can hold the address, so it is never logged.
- **Go drops `Authorization` on a redirect to another domain, and keeps it on the same one.** Refuse the redirect (`http.ErrUseLastResponse`), and do not lean on this.
- **A check that ends must close its connection,** or it holds one of four places and keeps the GPU awake and billed.
- **The 503 while the port is not yet open and the `starting` while the models load are two different waits.** Both are `starting` to a member. The figures keep them apart.
- **Story 5.2's `hello` has its own time limit.** The wait after `starting` is not under it.
- **Never quote a token in the guide.** Its example is the words "the id, a full stop, the secret".
- **The scan of dependency files reads any name with "requirements" in it,** and the boundary gate reads every new file.

### Testing standards

- Every absence test has a planted control: a door left open, a write that succeeds before `ready`, a second server that would have seen the token.
- No test waits for real time to pass. Limits are arguments, or a clock the test moves.
- The stand-in host is one small server per language, which asks for a token, sleeps, and answers as fact 8 says the host does. It is written from the host's pages and says so.

### References

- [Source: epics.md:1079-1081, :1171-1225, :2001, :2020] Epic 5's note, Stories 5.6 to 5.8, the setup agent's walk and rotations.
- [Source: ARCHITECTURE-SPINE.md:88, :100, :121-122, :204, :216, :260-264, :311, :359, :404-408, :419]
- [Source: prd:213-222, :867, :1017-1025, :1035-1040, :1195] FR-8, D-8's network leg, D-14, NFR-1, 2 and 6, A-2. [Source: EXPERIENCE.md:66-69, :159]
- [Source: deferred-work.md:166, :338, :491, :501] [Source: 4-1: decisions 5 and 6; :356] [Source: 5-2: decisions 5, 7 and 10; :408-409]
- Modal, read 25 December 2026, all under `modal.com/docs/`: `guide/servers`, `guide/security`, `guide/existing-images`, `guide/region-selection`, `guide/data-residency`, `guide/webhook-proxy-auth`, `guide/memory-snapshots`, `guide/preemption`, `guide/resources`, `cli/latest/workspace`, the client's changelog. Also `modal.com/pricing`, `/legal/terms` and `/legal/dpa`.

## Owed to later stories

- **Story 5.8.** Keeps the connection a check opened instead of closing it, counts what is open, and never opens more than the app's cap of four. Sends silence while it waits, or is let go after five minutes. What a member hears when the host takes the container away, or a deploy ends the hour. The GPU's cost to `Spend.Add`, at the price above. `starting` and `voice_unavailable` are built.
- **Story 5.12.** The cap of four, the two cores and the 16 GiB, and the class of GPU, from its measurements.
- **Story 6.11.** `voiceOptional` goes with its neighbour.
- **Story 8.7.** The network trace meets the address of a deployed Server.
- **Story 11.3.** Walks the guide's two sections. The host's client prints a new token's secret once, on the screen: the agent must have the operator copy it, and not read it.
- **Whoever opens Ruling 2 again.** A snapshot of the processor's memory is taken when `@modal.enter(snap=True)` returns, so the service must be loaded and must have had no connection by then.

## Dev Agent Record

### Agent Model Used

### Debug Log References

### Completion Notes List

### File List

### Change Log

- 25 December 2026: created by an unattended session under the owner's standing instructions of 24 December 2026, against 1621d90. Five rulings listed for the owner's read and each taken under delegation; one changeset, not applied; the owner-queue file started. Status ready-for-dev.
