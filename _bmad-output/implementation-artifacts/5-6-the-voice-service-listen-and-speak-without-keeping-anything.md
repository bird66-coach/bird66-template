---
baseline_commit: 8121c68
---

# Story 5.6: The voice service: listen and speak without keeping anything

Status: done

<!-- Created 25 December 2026 by bmad-create-story, in an unattended session, against 8121c68, which is `main` after Story 3.3 (#17); it was read and drafted against 72dc4b1, and every cite into a file Story 3.3 changed was read again. Every cite is against 8121c68 unless it names the archive, a package or a URL; the archive is read at its own `main`, 0fe4d38.

Read by the session itself, with no extraction agents: epics:1079-1291; the spine's AD-2, AD-4, AD-5, AD-7, AD-21, AD-22, AD-24, AD-28, conventions, Stack, seed and Deferred; the archived PRD's FR-8, FR-11, FR-14 to FR-17, D-8 and D-10; the archived changeset on the recogniser's pin and the measurement plan; Story 5.1 whole and Story 5.2's lines on voice; `deferred-work.md`'s six items for this story; all of `tts/`, the voice adapter, the workflow and its tests.

Tried in a scratch directory, on an Apple Silicon Mac's processor: the four models in one process on the packages decision 3 names, at the versions of the table in fact 3 (facts 4 to 9); the three lock files resolved with hashes and wheels only; the CUDA part of three onnxruntime wheels read for the libraries it names; the dependency scan over the lock files. Not tried: a Linux image, a GPU, a GitHub runner.

Validation: one round, three read-only agents: one on the cites and quotes, one on the code and the checks, one on the packages and the models. About 255 claims checked; the story statement, the nine criteria and the changeset's two quotes compared by script and found exact. 32 findings, two of them made twice, 6 called outright wrong: the reason given for 1.24.4 (the recogniser's latest release allows what the one before refused); the recogniser's time limit; a trap about providers; the weights kept inside the tree, which the dependency scan would have refused; two rows of the Stack table left standing; and what CI's minutes cost. All 30 were taken. No second round was run, so no agent has read the fixes. The session itself read each source again for the first four, ran the changeset's edits and counts on a copy of the spine, and re-read the cites Story 3.3 moved. Not re-read by anyone: the new texts of decisions 3, 4, 7 and 8, the third edit's wording, and mutation row 17. -->

**This file names no other business and not the owner** (D-15; CCR-59).

**How this file cites.** `epics:` `epics.md`; `spine:` the architecture spine; `prd:` the archived PRD; `dw:` `deferred-work.md`; `5-1:` and the like, a story file in this tree. Code is `path:line` under the repository root.

**Not split, though size-flagged.** Listening and speaking share one image, one socket and one CI job, and each criterion below is about both.

## Rulings taken under delegation — 25 December 2026

The owner's standing instructions of 24 December 2026 say that no session waits on a question. Three questions were the owner's. Each is set out under "For the owner's read" with every option's cost; here each is taken.

**Delegated ruling 1: one voice image, or two.** Options: A, one image, on an older build of the recogniser's runtime; B, two containers, each on its newest build; C, one image, with the recogniser on the processor.
- **Taken: A,** as `docs/decisions/CHANGESET-voice-image-2026-12-25.md`. **Why:** one container to rent, start and hold a connection to, and every library the older build names is already in the image.

**Delegated ruling 2: what counts as proof, with no GPU to run on.** Options: A, the image's build proves the libraries load, and the first run on a GPU is Story 5.7's; B, this story waits until the owner's Modal account exists.
- **Taken: A.** **Why:** opening an account and paying are the owner's acts, and Story 5.7 needs this image first. **For the owner:** "proves one image" (epics:1186) is half met until 5.7 runs it.

**Delegated ruling 3: what CI runs on every push.** Options: A, the real models, fetched each time; B, the real models, kept in GitHub's cache; C, stand-ins on every push and the real models once a week.
- **Taken: A.** **Why:** the criteria are about what the real image writes, marks and holds. **For the owner:** it is the longest Linux job, on every push, and a private repository's minutes are counted against its plan.

## Rulings taken under delegation at the code review — 25 December 2026

The review ran on Fable 5.1 under the owner's standing instructions of 24 December 2026. Two of its choices were not routine; they are recorded here and in the owner-queue file. The routine ones are in the Code Review Record.

- **Review ruling 1: option A, taken. The image listens on every address of its container.** The service's default host is loopback and the image kept it, so a container run as built could be reached by nothing. The check passed `VOICE_HOST=0.0.0.0` on its own command line, which hid that; Story 5.7's deploy would have met it at the first connection.
  - **Option A (taken): the image sets `VOICE_HOST=0.0.0.0`** in the Dockerfile, with the reason beside it; the check passes nothing; a run on a laptop (`python server.py`) keeps loopback. Cost: a host that publishes the container's port with no token in front has the service open to its network, which decision 1 already says ("it guards no door of its own") and Story 5.7's token answers.
  - **Option B: leave loopback and tell every runner of the image to set the variable.** Cost: a default nothing can use, and a deploy that fails at its first connection when the variable is forgotten.
  - Reason: a default should be the one the image is for. Mutation row 54 holds it: the image put back on loopback alone gives the check no `ready` it can reach.
- **Review ruling 2: option A, taken. A file written and deleted within a session is a limit of the check, recorded; the read-only root is Story 5.7's.** The check reads `docker diff`, `/tmp`, `/dev/shm` and the log after the session; a write undone before the session ends leaves nothing for it to find.
  - **Option A (taken): record the limit** in decision 9 and in the list owed to 5.7, whose host runs the container with a read-only root, so that such a write becomes an error the instance hears. Cost: nothing today; the limit stands until 5.7.
  - **Option B: trace every `open` the service makes during the check.** Cost: another tool in the image, the service's timing changed by the tracing, and a trace to read in CI.
  - **Option C: a read-only root in the check's own container.** Cost: decision 9 keeps the disk writable on purpose, so that a write is seen and not turned into an error that hides what was written; a read-only check would show a write only as a crash.
  - Reason: AC 4 asks for a search after the session, which the check is and does; what it cannot see is now written where the next reader looks.

## For the owner's read

**Already settled by the record, so not put.**
- **The recogniser is provisional** (spine:310), and its own model card says it reads English only. Story 5.12 measures it for the owner's acceptance.
- **The end-of-turn detector listens to the voice** and gives finished or not finished, nothing else (prd:985).
- **The stock voice engine carries speaker-embedding code** that the operator's clone needs. AD-22 names it as the one exception (spine:228).

**Ruling 1: one image or two** (AC 6; facts 2 and 3).
- **Option A (recommended): one image, on `onnxruntime-gpu` 1.24.4.** **Cost:** a runtime from March 2026, six minor versions behind the table's pin, and held there for as long as the voice engine pins torch 2.6.0.
- **Option B: two containers.** **Cost:** two GPUs to rent and to start, or one shared in a way Modal does not offer by default; two connections from the instance; two states behind one "ready".
- **Option C: one image, the recogniser on the processor.** **Cost:** slower recognition, against marks of 250 ms at p50 and 500 ms at p95 (prd:849), on rented processor cores nobody has measured. It and B are the two ways out if A fails on the GPU.

**Ruling 2: the proof** (AC 6).
- **Option A (recommended): split it.** **Cost:** a fault that shows only on a GPU is found a story later, and may bring back option B or C of Ruling 1.
- **Option B: wait.** **Cost:** Stories 5.7, 5.8 and 5.10 to 5.12 wait with it.

**Ruling 3: CI** (AC 4, 5, 8).
- **Option A (recommended): real models, fetched each time.** **Cost:** about 3.6 GB fetched on each run, and a run for the push and one for the pull request. An estimate of 10 to 15 minutes a run; the job prints its own times. A failure of the model host turns the build red.
- **Option B: with a cache.** **Cost:** a new action to pin, most of the repository's cache allowance, and the workflow's first cache beyond Go's. It saves a minute or two. It is the next step if the host proves unreliable.
- **Option C: stand-ins daily, real weekly.** **Cost:** a change that logs a member's words could be on `main` for a week.

## What the tree holds that the acceptance text assumes

1. **`tts/` is an HTTP service that only speaks.** It has `/health` and `/v1/speak`, clones `voices/stock.wav` again on every request, logs each sentence's length and time (`tts/server.py:117-134`), and fetches its weights by `from_pretrained`, with no revision, when it starts (`:76`). Its requirements have versions and no hashes. No image is built from it. → decisions 1 to 6.
2. **Nothing calls the Go side's `Speak`.** `cmd/instance/wire.go:36` builds the client when an endpoint is set; no route and no use case uses it (`server/app/` holds a `doc.go`). So replacing `/v1/speak` breaks no running path. → decision 8.
3. **The CUDA question.** torch 2.6.0 brings CUDA 12.4 and cuDNN 9.1 in wheels of their own. On PyPI, read 25 December 2026:

   | `onnxruntime-gpu` | Built for | `onnx-asr`'s own requirements |
   |---|---|---|
   | 1.24.4 (17 March 2026) | CUDA 12 | every release allows it |
   | 1.25.0, 1.25.1, 1.26.0 | CUDA 12 | 0.12.0 refused each; 0.10.2, the pin, and 0.13.0, the latest, do not. No reason is given |
   | 1.27.0 and later, the spine's 1.30.0 among them | CUDA 13 | every release allows them |

   1.24.4's CUDA library names six libraries of NVIDIA's: `libcublas.so.12`, `libcublasLt.so.12`, `libcurand.so.10`, `libcufft.so.11`, `libcudart.so.12` and `libcudnn.so.9`. Each is in a wheel torch 2.6.0 pins. That is read from the files; **nothing has loaded it.** → decision 3, Ruling 1.
4. **All four models run in one process on a processor.** Peak memory was 3.75 GB in one run. 0.10.2 of `onnx-asr`, which predates the recogniser's present export, reads it: the full-precision and the 8-bit files both gave the stock sample's passage word for word.
5. **The stock voice is slower than speech on a processor.** On two threads of that Mac, 1.28 s of audio took 2.6 s and 2.84 s took 4.6 s. On one thread, 4.3 s and 5.7 s. **Importing `silero_vad` sets torch to one thread** (`silero_vad/model.py:3`), for the whole process. → a trap.
6. **The mark reads clearly, on short sentences too.** Through 16-bit PCM, on the detector's own scale of 0 to 1:

   | Text | Audio | Marked | The same, with the mark step taken out |
   |---|---|---|---|
   | "Yes." | 0.88 s | 0.97 | 0.002 |
   | "Tell me more about that." | 1.28 s | 1.0 | 0.019 |
   | "What did you practise this week, and how did it go?" | 2.84 s | 1.0 | 0.252 |

   Marking twice does no harm (0.99 to 1.0). `stock.wav` is itself marked, so it is no example of unmarked audio. → decision 5.
7. **The recogniser invents words.** Half a second of digital silence came back as "Yeah.", a fifth of a second of noise as "Mm.", and ten milliseconds of silence as a run of `<unk>`. → decision 4.
8. **The engine has three habits of its own.**
   - It stops after 1,000 speech tokens, about 40 seconds, and says nothing of it. The schema lets a request hold 16,000 characters. 623 characters made 28.9 s.
   - An empty text is spoken as "You need to add some text for me to talk."
   - It prints for every sentence: a progress bar with its token count on standard error, and a line on standard output (`s3gen/flow_matching.py:239`).
9. **What was written to disk, was written while loading.** Python's and numba's compiled files, and one temporary file of torch's. Synthesis and recognition wrote nothing that Python's own audit hook could see, and opened no connection it could see, with the weights given by path. The hook does not see what compiled code does; the check of decision 9 looks at the container from outside, and does.
10. **The engine installs a web interface it never uses.** `gradio` and `pre-commit` come through its requirements and bring 30-odd packages, a telemetry interface among them. Without them the same trial passes. → decision 3.
11. **The end-of-turn detector is not always sure.** It gave 0.93 to 0.99 for five finished sentences and 0.21 for a sixth, a finished seven-second one. So a turn needs a second way to end. → decision 4.
12. **The dependency scan reads hash-pinned files correctly.** The three lock files pass it, and one forbidden line added to one of them was found. No row of the list is made of hex digits alone, so no `--hash=sha256:` can match one by chance (dw:67). → task B3.
13. **`tts` is named in 27 lines outside its own directory,** the planning record and the changesets: `.dockerignore:20`; `.gitattributes:20`; `ci.yml:494`; `.gitignore:16`; `THIRD-PARTY-NOTICES.md:11`; `voice.go:38`; `voices_licence_test.go:15`, `:18`, `:20`, `:26`, `:32`, `:45`; `denyscan_test.go:352`, `:365`; `deploysmoke/ignore_test.go:200`, `:212`; `protocolcheck/schema.go:62`; `protocolcheck/sources_test.go:220`; `requiredchecks/workflow_test.go:273`; `config/config.go:127`; `config/voice_sample_test.go:13`, `:22`, `:24`, `:27`, `:29`, `:33`, `:36`. The names `INSTANCE_TTS_*` are not among them and stay.
14. **There are fourteen required checks.** A fifteenth touches, in one commit: the job and `needs:` (`ci.yml:567`); its row in `ci/required-checks.tsv`; `checkingLines` (`workflow_test.go:247`) and `timeouts` (`:313`); and in `requiredchecks_test.go` `theFourteen` (`:22`), `fourteenRows` (`:38`), the comments that say fourteen, and every "14 of 14" and "13 of 14" (`:170`, `:172`, `:182`, `:235-238`). Story 3.1, open as a pull request today, changes the same places. Whichever merges later counts again.

## Story

As an operator,
I want a voice service that turns speech to text and text to speech on my GPU, and keeps nothing,
So that my members' voices never persist anywhere, and every word the mentor speaks is marked as AI.

## Acceptance Criteria

As the epics give them (epics:1179-1189; the story statement is epics:1173-1175). The numbering is this file's own. Each criterion drops the epics' "Then" or "And", opens with a capital and ends with a full stop. No other word differs.

**Given** `tts/`, renamed `voice/`, on Python 3.12 with hash-pinned requirements (AD-28)
**When** the service is built

1. **AC 1.** It speaks only the `protocol/` voice schema, over one WebSocket, only with the Go service (AD-7).
2. **AC 2.** Listen runs Silero VAD 6.2.3, the Smart Turn v3.2 end-of-turn detector and Parakeet TDT 0.6B v2 on `onnx-asr` 0.10.2; speak runs Chatterbox 0.1.7 with the stock voice; every utterance passes Perth 1.0.1 before return (FR-11, FR-16; AD-7).
3. **AC 3.** The end-of-turn verdict is finished-or-not, held under a second, and never stored, logged or sent (D-10 FR-17 reading).
4. **AC 4.** It writes nothing to disk, database or log, receives no member, pseudonym or session identifier, and computes no feature describing the member; a test scans the container's filesystem and logs after a session and finds no audio or text (FR-15, FR-17; AD-7).
5. **AC 5.** Readiness is reported only when both listen and speak models are loaded (FR-8).
6. **AC 6.** The story proves one image (a CUDA 12 onnxruntime build) or splits listen and speak into two containers behind the same protocol, and records which (spine Deferred).
7. **AC 7.** Model weights are fetched and verified by upstream revision and SHA-256 at image build, never at runtime (AD-28).
8. **AC 8.** A CPU build of the service runs in CI, and the story records how long the stock voice takes on a GitHub runner (spine Deferred).
9. **AC 9.** No NeMo, sherpa-onnx or speaker-identification package is present, which the forbidden-dependency scan asserts (AD-22).

**How each is read here.**
- **AC 1.** One path, no health route, no other protocol. "Only with the Go service" is two things: the service refuses a connection that carries an `Origin`, as every browser's does, and Story 5.7 puts Modal's proxy token in front of it.
- **AC 4.** "Nothing" from the moment `ready` is printed until the process ends. What loading writes (fact 9) comes before any member.
- **AC 6.** One image. The loading half is this story's, the running half 5.7's (Ruling 2).
- **AC 7.** Two of the weights, Silero's and Perth's, are inside hash-pinned wheels. They are verified again by their own SHA-256.
- **AC 9.** "Speaker-identification package" as prd:986 reads it: Chatterbox is AD-22's one exception.

## The design, as this story leaves it

```text
docs/decisions/CHANGESET-voice-image-2026-12-25.md   APPLIED (task A0)
voice/                          was tts/
  server.py      REWRITTEN      the socket, the handshake, readiness, the two queues, silence after ready
  listen.py      NEW            speech detector, end of turn, recogniser; one Listener per connection
  speak.py       NEW            the stock voice, prepared once; mark(); one sentence to chunks
  voice_v1.py    MOVED          generated, not edited
  weights.json   NEW            each file's repository, revision, path, size and SHA-256, and its builds
  fetch_weights.py  NEW         standard library only: fetch, verify; -installed verifies the two inside wheels
  requirements.in, overrides.txt, lock.sh   NEW
  requirements-cpu.txt, -gpu.txt, -macos.txt   NEW, written by lock.sh; requirements.txt goes
  linkcheck.py   NEW            the CUDA half of onnxruntime loads
  Dockerfile, .dockerignore     NEW: targets cpu, gpu-libs, gpu
  tests/         NEW            unittest, on stand-in models
  check/smoke.py, check/probe.py   NEW: the CI check and its client
  voices/stock.wav, stock.LICENCE.md   MOVED; the licence's paths follow, and its lines 5, 7, 18 and 60, which
                                name VOICE_MODEL, a clone per request and requirements.txt, say what is now true
  README.md      REWRITTEN
protocol/voice.v1.json          five sentences of description; its copy and two sources rewritten
.github/workflows/ci.yml, ci/required-checks.tsv, server/cmd/requiredchecks/*_test.go   the voice job
the files of fact 13            the new path
THIRD-PARTY-NOTICES.md          the four models the image fetches, with the recogniser's attribution
README.md, this file, sprint-status.yaml, deferred-work.md, the owner-queue file
```

Nothing else changes: no Go behaviour, no port, no route, no variable of the instance, no migration, no screen, nothing under `ios/`, `android/` or `web/`.

### Decisions

1. **The socket is the `websockets` library, 17.4, and nothing else.** One path, `/v1/voice`. Any other path, and any request with an `Origin` header, is refused at the upgrade. The largest message is 1,400,000 bytes: above the 1,280,000 characters of a reference sample with its frame, and under Modal's 2 MiB.
   - Three variables: `VOICE_HOST` (loopback by default; the image sets every address of the container, since a container's loopback is reachable by nothing: code review ruling 1), `VOICE_PORT` (8081; 1 to 65535, since the code review: 0 passed, and the service then listened on a port nothing knew), `VOICE_DEVICE` (`cpu`, `cuda` or `mps`). `VOICE_WEIGHTS` names the weights' directory. `VOICE_MODEL` goes: the product runs one engine.
   - Cost: no health route, so an operator reads readiness from the protocol, as FR-8 has it.
   - Rejected: FastAPI and uvicorn, which bring 20-odd packages for one route.

2. **The conversation on the socket.**
   - The first message is `hello`, within ten seconds (`HELLO_SECONDS`; since the code review, so that a connection that says nothing is not held for ever), else it is refused like any other. The service answers `starting` if it is still loading, then `ready` once **both** models are loaded, or `ready` at once. It accepts connections while it loads, in a thread of its own; if a load fails the process exits.
   - A `protocol` that is a whole number above 1 gets `protocol_unsupported`; one below 1, or not a whole number, is out of bounds. Everything else out of order or out of bounds gets `message_invalid`: a binary frame, text that is not one JSON object, a type it does not know, a second `hello`, anything before `ready`, audio that is not base64 of whole samples within the limit, an `utterance` below 1 or not an integer (`true` is not one), a text that is empty or over the limit. A model that raises gets `internal_error`. **After any error the service closes the connection,** as the convention has it (spine:279).
   - A field it does not know is ignored, as the schema says.
   - **A `hello` with a `reference_sample` is refused with `message_invalid` until Story 5.11,** which builds the licence and consent a clone needs (epics:1270). Speaking in the stock voice instead would hide the fault. Cost: 5.11 opens it.
   - Two bounded queues, one to listen and one to speak, so a long sentence never stops the listening. A full queue stops the reading, which slows the sender. When the connection closes, both are dropped; a sentence being made is finished and thrown away.
   - Models are shared. One lock for listening and one for speaking: two connections take turns at each. Story 5.7 sets the number of connections.
   - **`protocol/voice.v1.json`'s descriptions gain five statements, in four sentences:** a voice service that offers no clone refuses a `reference_sample` with `message_invalid`; after an error the voice service closes the connection; anything but `hello` before `ready` is refused with `message_invalid`; the instance sends silence as well as speech while it waits for a transcript, since a turn ends on silence it hears; and a text with nothing to speak gets one last chunk with no audio. No shape changes, so major 1 stands (5-1's decision 7). Run `protocolcheck -write` and the copy in the same commit.

3. **Packages: three lock files, one source.** `lock.sh` runs `uv pip compile` over `requirements.in`, with `--generate-hashes` and `--only-binary :all:`, for Linux with torch's processor build, Linux with CUDA 12, and Apple silicon. The processor build is `2.6.0+cpu`, which PyPI does not hold: that lock needs torch's own index, `https://download.pytorch.org/whl/cpu`, as an extra one and uv's `--index-strategy unsafe-best-match`, and so does its install in the Dockerfile. The hashes are what make a second index safe. The installs use `--no-deps --require-hashes`.
   - Direct pins: `chatterbox-tts` 0.1.7, `torch` and `torchaudio` 2.6.0, `resemble-perth` 1.0.1, `onnx-asr` 0.10.2, `silero-vad` 6.2.3, `websockets` 17.4, `setuptools` below 82, and `onnxruntime` or `onnxruntime-gpu` 1.24.4. Today's other pins are kept as constraints, except `setuptools`, which moves from 80.10.2 to 81.0.0, and `omegaconf`, which moves to 2.4.0: 2.3.1 needs a package that ships no wheel, and building it would fetch an unpinned build tool.
   - `overrides.txt` leaves out `gradio` and `pre-commit` (fact 10).
   - The trial's locks held 97 packages for the GPU and 83 for the processor.
   - Cost: `pip check` reports the two missing packages; the smoke check compares the image with the lock instead. A new engine release means checking the two are still unused.
   - Rejected: `onnxruntime` 1.26.0, the newest for CUDA 12. One release of the recogniser's package ruled it out and the next let it back, neither saying why, and the trial ran on 1.24.4. It is the first thing to try if 1.24.4 fails on the GPU.
   - Rejected: one lock for all three. torch's processor build has its own version name and index.

4. **Listening.** One `Listener` per connection holds the only copy of the member's audio. It counts time in samples, never by a clock, so a test is exact.
   - 512-sample frames (32 ms) go to the speech detector, on the processor. **A turn opens** after 8 frames of speech (256 ms), with the 500 ms before them. Until then only those 500 ms are held.
   - **At 7 frames of silence (224 ms)** the end-of-turn detector is asked once, on the last 8 seconds of the turn, padded at the front. (Development: those 8 seconds are kept when a long turn is cut, and go when it ends.) Finished: the turn ends. Not finished: it goes on, and ends in any case at 94 frames of silence (3.0 s).
   - The verdict is a returned value used on the next line. It is in no field, no message and no log (AC 3).
   - **When a turn ends,** the recogniser reads it, `<unk>` is taken out, the audio is dropped, and a `transcript` goes out if any letter or digit is left. If none is, nothing is sent.
   - **A long turn** is read in pieces of at most 24 seconds, cut at the last silence of 224 ms or, with none, at 24 s. The words are kept and the audio goes. At 15,000 characters the words are sent and the turn goes on (corrected in development from "the turn ends": closing it would drop the sound that waits for the next one to open), so that one more piece does not pass the schema's 16,000; any text past 16,000 goes in a second transcript. The recogniser's own card allows segments of up to 399 seconds, memory permitting; 24 is a choice, for memory and for how long one reading takes, and near the 20 to 30 its package advises for most models.
   - **Only a turn the speech detector opened reaches the recogniser** (fact 7). Nor does the silence of a pause that follows a cut which emptied the held audio, though the speech after that pause does (corrected at the code review: the flag that says the held audio has speech in it described the speech after the pause, not the audio before it, so up to three seconds of silence could reach the recogniser, which invents words for it).
   - The files: 8-bit for the processor build, full precision for the GPU. Smart Turn's `cpu` and `gpu` files likewise.
   - Cost: every number here is provisional and unmeasured on real speech. They are constants at the head of `listen.py`, for Story 5.12 to set. A sentence the detector doubts waits three seconds (fact 11).
   - Rejected: reading the words while the member still speaks, as the measurement plan allows. It may save the recogniser's time at the end; 5.12 says whether it is needed.

5. **Speaking.** At load, the engine is built from the weights' directory and prepares `voices/stock.wav` once. After that it is given text and nothing else.
   - **Every utterance leaves through one function, `mark()`,** which holds the only Perth marker. The engine's own marker is replaced by one that does nothing, so audio is marked once, in one place the tests can point at, and Story 5.11 sends ElevenLabs' audio through the same function (AD-7).
   - A text over 400 characters is spoken in pieces, cut at a sentence's end, else a comma, else a space (fact 8). Each piece is marked on its own. A text that is not empty but has no letter or digit makes no call and gets one last chunk with no audio.
   - Chunks are at most 48,000 bytes. The last one says `last`.
   - Cost: replacing an attribute of the engine, which a new release may rename; the smoke check reads every utterance with the detector, so an unmarked or silent one fails there.
   - Rejected: relying on the engine's own marker. It works today (fact 6), and leaves 5.11 a second path to audio.

6. **Silence after `ready`.** Loading may print. When both models are loaded the service prints one line, `voice: ready`, with the device and the seconds it took. Then it points standard output and standard error at the null device, whatever library writes to them. It sets no core dump. If the process dies it writes one word, the error's type, to the kept descriptor.
   - Cost: the GPU host's log cannot say why one session failed. The instance hears `internal_error` and logs that.
   - Rejected: a line per sentence with its length and time, as today. Lengths and times of a member's session are a record of it, and AD-7 has "nothing".

7. **The image and the weights.** Base `python:3.12.16-slim-trixie`, by digest. It runs as a user of its own, with `HF_HUB_OFFLINE=1` and `TQDM_DISABLE=1`.
   - `cpu`: the processor lock and 3.6 GB of weights. `gpu-libs`: the GPU lock, and `linkcheck.py` as the last build step: it imports torch, lets onnxruntime preload the CUDA libraries and opens its CUDA part, and fails the build if one library is missing. No GPU is needed for that. `gpu`: that and 5.5 GB of weights.
   - **Weights live outside the tree,** on a developer's machine too. The dependency scan reads files, not git's index, and the voice model's `vocab.json` holds ordinary words that are on its list; and an untracked file would enter the instance's own image build and change its build identity. `fetch_weights.py` refuses a target inside the repository, unless it is run in the image's build.
   - `weights.json` is the table below. `fetch_weights.py` fetches each file by revision, three tries, and refuses a wrong size or SHA-256, leaving no part of a refused file on the disk (since the code review).

   | From | Revision | Files | Build |
   |---|---|---|---|
   | `ResembleAI/chatterbox-turbo` (MIT) | `749d1c1a46eb10492095d68fbcf55691ccf137cd` | the nine of `stock.LICENCE.md`'s table | both |
   | `istupakov/parakeet-tdt-0.6b-v2-onnx` (CC-BY-4.0) | `13288b36e8b7a7e90d46f10cae60d9c5ec7b1d45` | `config.json` `eaab520009b972fb278a2ecdadb80661031aac7d14cda8b23b6a89eefe1ddd1c`; `vocab.txt` `ec182b70dd42113aff6c5372c75cac58c952443eb22322f57bbd7f53977d497d` | both |
   | the same | the same | `encoder-model.int8.onnx` `4aa078000b297e76b2620d1d07becfb1fd612971845fd3e27fcca35e9114d89d`; `decoder_joint-model.int8.onnx` `097d6c656ab40d266b8030c369a4d836934cb7f3aaea7b8827a37784a1b6ee19` | cpu |
   | the same | the same | `encoder-model.onnx` `81107a685fe531b58219307cc59d10028d9253c65eade7aafac4f5c1827c86e9`; `encoder-model.onnx.data` `82da3f8696afb2aabf0502061d585caedb1ed66219d9d5953d5b24fa1ffeafe0`; `decoder_joint-model.onnx` `4ded50ac400a360b8a31eee9ea1598799a42ca94475aa997fb58ae41cc502276` | gpu |
   | `pipecat-ai/smart-turn-v3` (BSD-2-Clause) | `f766f81d3cfdf7737ac64aad813d91bbfd56bf93` | `smart-turn-v3.2-cpu.onnx` `2bb026316b14a660486a75b1733cd3fbab8c2fd0314dc9af7be49f8cca967e4f` | cpu |
   | the same | the same | `smart-turn-v3.2-gpu.onnx` `ab8dc64b88713f90b571c15b714bd1330e6c883cad8763dacf65c9376dc539be` | gpu |
   | inside the `silero-vad` wheel (MIT) | 6.2.3 | `silero_vad.onnx` `1a153a22f4509e292a94e67d6f9b85e8deb25b4988682b7e174c65279d8788e3` | both |
   | inside the `resemble-perth` wheel (MIT) | 1.0.1 | `perth_net_250000.pth.tar` `a15bce457ebc53ce5e6c9c3f11df78cf7ee2bf9cdab0a798902135b4c4027670` | both |

   - **The recogniser's export was made again in December 2026,** after the owner's dry run. This pins the new one: its author says it reads better, and the trial passed on it. Cost: the dry run's figures are evidence for neither file, as they already were for the runtime. Story 5.12 measures what ships.
   - Its licence asks for attribution. `THIRD-PARTY-NOTICES.md` gives it, with the other three. The repository carries no weights.

8. **The Go client stays as it is until Story 5.8.** It declares no speak or listen capability: the declaration is the instance's, and it says what the instance can use, so 5.8 makes it with the call (dw:131). Its `Speak` posts to `/v1/speak`, which is gone, and gets an error. Nothing calls it (fact 2). Only its comment's path changes here, and `dw:148`'s four faults pass to 5.8, which replaces the call.
   - Cost: until then no code in Go speaks to the service; the smoke check's client stands in for it.
   - Rejected: writing the Go half here. It needs the listen call on the port, which is 5.8's (dw:131).

9. **The CI job.** `voice`, named `voice service`, after `protocol`, thirty minutes. Its one other step is the pinned `actions/checkout` every job has. Its checking lines:

   ```text
   - run: docker build --target cpu -t voice:cpu ../voice
   - run: python3 -I ../voice/check/smoke.py voice:cpu
   ```

   `smoke.py` needs Python and Docker alone. It exits 0, 1 for a finding, 2 when it could not run or a plant was not found. In order:
   1. The unit tests, inside the image with no network, from `voice/tests` mounted read-only: the image holds none of them. The last line must be `OK` with nothing skipped, and the count at least the number `smoke.py` holds.
   2. The packages in the image are the lock's, name and version, no more and no fewer. `onnx_asr` holds 19 `.py` files over all its folders, and their sorted paths have the hash `smoke.py` holds.
   3. The service starts on an internal Docker network, which has no route out. `probe.py`, in a second container of the same image, connects at once.
   4. The probe reads `starting` or `ready`, and sends the stock sample at 16 kHz, then 4 s of silence. The transcripts must hold at least nine in ten of the passage's words, in order.
   5. It asks for four texts: "Yes.", the two longer ones of fact 6 and one of over 400 characters. It checks each chunk's size, number and `last`. The detector must read 0.9 or more on every piece and on nothing less. As a control it reads the same sentence made without `mark()`, which must be under 0.8. (Corrected in development from 0.9 on every piece and 0.5: over 140 utterances the detector read 0.97 or more on every marked text of a few words; but on "Yes.", under a second long, it read 0.70, 0.82 and 0.87 three times in 86, and up to 0.65 before the mark. So the one-word text must read 0.5 or more. The bars first written would have failed a sound image about one run in thirteen.)
   6. It prints, for each, the seconds of audio and the seconds taken (AC 8).
   7. `docker logs` holds not one byte after the ready line. `docker diff`, and the size and SHA-256 of every file it names, are the same as at `ready`; so are `/tmp` and `/dev/shm`. Every such file is searched for the words sent and heard, and for the samples, raw and in base64.
   8. **The plants.** It writes a sentence to a file in the container, the samples in each of the three forms the search knows (16-bit PCM; the 32-bit floats `listen.py` holds, made in the container by `listen.py`'s own arithmetic and not the check's; the base64 of the message) to three more, and a line to the log's stream; the same reading must report all five, or it exits 2. (The floats and the base64 since the code review: before it only the PCM form had a plant, so two of the three forms were never shown to find anything.)
   - The row: `voice`, then "the voice service's processor image builds from hash-pinned packages and verified weights, holds no package its lock does not name, becomes ready with no route out, hears and speaks one session, marks every utterance, and leaves no audio, word or log line behind; the check's plants were found", then `FR-8; FR-11; FR-15; FR-17; CCR-05; AD-7; AD-22; AD-28`.
   - **The container keeps a writable disk on purpose.** A read-only one would stop a write and hide the fault.
   - **What the check cannot see** (code review ruling 2): a file written and deleted within the session leaves nothing for `docker diff` or the walk afterwards. AC 4 asks for a scan after the session, and that is what this is. A read-only root on the GPU host would turn such a write into an error the instance hears; that is Story 5.7's to set, and is recorded there.
   - **What the service writes before `ready`,** seen at the code review in `docker diff` after the voice's load alone on the ARM image: numba's cache of librosa's compiled functions (`_localmax`, `__peak_pick`, the pitch and zero-crossing wrappers) and a diffusers version file, under `/home/service/.cache`. They are compiled code and a version number, written while the stock sample is prepared; `mark()` uses the same functions, so nothing is compiled after `ready`. (A stand-in voice that did no such work at load made the check report the first utterance's compilation as a write after `ready`: the check doing what it is for.)
   - The `protocol` job's third line follows the file to `../voice/voice_v1.py`.

### The tests

In `voice/tests`, on stand-in models, unless said. A stand-in speech detector reads speech in any frame that is not zero.

| Test | Holds |
|---|---|
| `test_the_handshake` | `starting` then `ready`; `ready` at once when loaded; major 2 gets `protocol_unsupported`; each error is followed by a close |
| `test_ready_needs_both` | with either model unloaded, no `ready` |
| `test_what_is_refused` | one case for each refusal of decision 2, each by its code; an unknown field is not one |
| `test_the_door` | another path and any `Origin` are refused at the upgrade |
| `test_the_messages_are_the_schemas` | every message sent has exactly the fields of its type in `voice_v1.py`, and within its limits |
| `test_a_turn` | speech and 224 ms of silence with "finished" give one transcript; with "not finished", none until 3.0 s |
| `test_no_speech_no_words` | silence and 200 ms of speech never reach the recogniser; nor does the silence of a pause that follows a cut which emptied the held audio, while the speech after it does (code review) |
| `test_the_audio_is_dropped` | after a transcript the `Listener` holds no samples of the turn; over ten minutes of speech it never holds more than 32.5 s (24.5 s as first written; the 8 s kept for the end-of-turn detector came with the validation round), and no transcript passes 16,000 characters |
| `test_the_verdict_is_kept_nowhere` | after a turn, no attribute of the `Listener` changed but those a table names, and none is the verdict or its number |
| `test_an_empty_transcript_is_not_sent` | `<unk>`, punctuation and nothing |
| `test_every_utterance_is_marked` | a stand-in engine and marker: each piece goes through `mark()` once, before any chunk |
| `test_the_voice_is_never_given_audio` | over a whole session the engine's reference is set once, before the first connection, from `voices/stock.wav`; every later call holds text alone |
| `test_long_and_empty_texts` | pieces of at most 400 characters that join to the text; nothing to speak is one empty last chunk and no call |
| `test_listening_goes_on_while_speaking` | a sentence held in the engine does not hold a transcript |
| `test_silence_after_ready` | in a child process, with the core limit raised first so that its setting to zero is seen: a `print`, a logger, a warning and a write to descriptor 2 after `ready` all come to nothing; a fatal error leaves its type and not its words |
| `test_a_connection_that_never_says_hello_is_let_go` | code review: with no `hello` in `HELLO_SECONDS`, `message_invalid` and a close |
| `test_a_chunk_is_dropped_once_heard` | code review: while the connection stays open, once a turn's transcript has gone no frame of the service holds the chunks that made it |
| `test_weights` | a wrong size, a wrong hash, a missing file and a target inside the repository are each refused, and a refused download leaves no part of itself behind (code review); the service refuses to start on a weights directory that is not there, on port 0 or 65536, and on a device it does not know (code review); `weights.json` names every file by a 40-digit revision or a package version, and a 64-digit hash |
| Go: `TestTheVoiceLocks` (`server/config`) | each lock holds the direct pins and a hash for every package; the GPU lock's `nvidia-` packages end in `cu12`; no `gradio` |
| Go: `TestTheDefaultVoiceHasASample`, `TestEveryVoiceSampleHasItsLicenceBesideIt` | re-keyed: `voice/voices/`, and `STOCK_VOICE = "stock"` in `voice/speak.py` |
| Go: `TestHashesDoNotMatchShortPatterns` | gains: no row is hex digits alone |

## Settled by the record

- **No message carries the verdict** (5-1's fact 10), and **no identifier can be sent:** the schema's property names are a closed list.
- **The mark is Perth's** (prd:972). The provenance test over all three voices is Story 5.11's required check (epics:1275).
- **The proxy token, the region, the concurrency cap, the timeout and the Modal app** are Story 5.7's.
- **The recogniser's pin** is held at 0.10.2 by the archived changeset of 29 September 2026, which asks this story for three checks: the image holds no speaker module (decision 9, step 2), member audio never reaches the engine's reference (`test_the_voice_is_never_given_audio`), and 0.10.2 against this recogniser (fact 4).

## Tasks / Subtasks

### Preconditions

- [x] **P1.** `origin/main` holds this file; `git config user.name` prints the machine account; both gates exit 0 on the tip.
- [x] **P2.** Fact 13's list by `git grep`, and fact 14's counts: Story 3.1 may have merged.
- [x] **P3.** Docker runs, and the disk has 15 GB free. `uv` 0.12 or later.
- [x] **P4.** The four upstream revisions still answer, and the base image's digest is that of `3.12.16-slim-trixie`.

### Working rules

- One commit per group, files staged by name, the tree green at each. Every `go build` gets `-o "$SCRATCH/…"`.
- Paths in anything committed are `$WT`, `$SCRATCH` and `$ARCH`. No weight, no virtual environment and no recording is committed.
- This story has no screen and touches neither shell: no browser walk and no simulator run.
- Before the push: gofmt, vet, `go test -race ./...` with a database, the seam check, denyscan and the boundary gate at the tip and over the range, `protocolcheck`, `npm run check` (the protocol's TypeScript is not touched, so nothing should move), the image and `smoke.py`, and the forms scan, fired on a plant first.

### Group A — the move (AC 1)

- [x] **A0.** Apply `docs/decisions/CHANGESET-voice-image-2026-12-25.md`, with its checks, and move its status line. The sprint row reads `in-progress`. If the archive's write is refused, record it and carry on.
- [x] **A1.** `git mv tts voice`; every line of fact 13; `tts/out` leaves `.gitignore` and `.dockerignore` together, which `TestTheIgnoreFilesAgree` holds to each other. `denyscan_test.go:726` takes 1.24.4. `protocolcheck` passes, and `git grep` finds `tts/` only in the planning record.

### Group B — packages and weights (AC 6, 7, 9)

- [x] **B1.** `requirements.in`, `overrides.txt`, `lock.sh` and the three locks. Running `lock.sh` twice gives the same bytes.
- [x] **B2.** `weights.json`, `fetch_weights.py`, `test_weights`.
- [x] **B3.** `TestTheVoiceLocks`; the new assertion for dw:67.
- [x] **B4.** The notices.

### Group C — the service (AC 1 to 5)

- [x] **C1.** `listen.py` and its tests. **C2.** `speak.py` and its tests. **C3.** `server.py` and its tests, the schema's five sentences, the sources and the copy.
- [x] **C4.** On the machine itself, from the Apple silicon lock: the probe's session against the running service.

### Group D — the image and the check (AC 4 to 9)

- [x] **D1.** The Dockerfile, `cpu` first. `smoke.py` and `probe.py` over it.
- [x] **D2.** `linkcheck.py` and `gpu-libs`, built once for `linux/amd64`. If this machine cannot (memory, disk or emulation), say so, record the reading of fact 3 made again by script over the locked wheels, and put the build in the owner-queue file beside 5.7's first run.
- [x] **D3.** In one commit: the job, its `needs:` entry, its row, and every place fact 14 names.

### Group E — proofs and the record

- [x] **E1.** The mutation table, by one script. Rows marked **image** share as few builds as they can: a mutation of one `.py` file is mounted over the image, not built into it.
- [x] **E2.** `voice/README.md`: running it on a Mac, building the image, changing a pin, the variables. The root `README.md`: the Test block, the CI list, one line where it says nothing speaks either protocol yet.
- [x] **E3.** `deferred-work.md`: dw:58 and dw:67 met for this story; dw:131, dw:148 and dw:166 for this story's part; dw:422 closed; every line of "Owed" below.
- [x] **E4.** The Dev Agent Record, the owner-queue file, status and sprint row `review`. Push.
- [x] **E5.** When CI is green, copy the job's printed times into this file (AC 8) and into the owner-queue file, and push that commit: the one planned second push.

## Guards made to fail on purpose — the mutation table

**(a)** changes the product, and the named check goes red. **(b)** keeps the change and neuters the named assertion, and it goes green. Rows were reasoned, not run, when this was written; a row that behaves otherwise is corrected with what it showed.

| # | (a) Change | Expected red |
|---|---|---|
| 1 | `ready` sent when the voice alone is loaded | `test_ready_needs_both` |
| 2 | an error does not close the connection | `test_the_handshake` |
| 3 | `true` taken as an `utterance` | `test_what_is_refused` |
| 4 | a `reference_sample` ignored instead of refused | `test_what_is_refused` |
| 5 | a request with an `Origin` let in | `test_the_door` |
| 6 | the transcript carries a `confidence` | `test_the_messages_are_the_schemas` |
| 7 | the verdict kept on the `Listener` | `test_the_verdict_is_kept_nowhere` |
| 8 | the three-second end removed | `test_a_turn` |
| 9 | a turn opens on the first frame of speech | `test_no_speech_no_words` |
| 10 | the turn's audio kept after its transcript | `test_the_audio_is_dropped` |
| 11 | `mark()` returns its input | step 5 of the smoke check, **image** |
| 12 | one piece sent without `mark()` | `test_every_utterance_is_marked` |
| 13 | member audio given to the engine as its reference | `test_the_voice_is_never_given_audio` |
| 14 | the 400-character cut removed | `test_long_and_empty_texts` |
| 15 | an empty text passed to the engine | `test_long_and_empty_texts` |
| 16 | listening and speaking share one lock | `test_listening_goes_on_while_speaking` |
| 17 | the transcript printed after `ready`; then the same with the silence of decision 6 removed | the first: nothing, since the descriptors point nowhere. The second: step 7, naming the words, **image**. The silence removed alone: `test_silence_after_ready` |
| 18 | the turn's samples written to `/tmp` | step 7, **image** |
| 19 | one hex digit of a weight's hash changed | `docker build`, at the fetch, **image** |
| 20 | one package added to the image beyond the lock | step 2, **image** |
| 21 | the weights' directory emptied, so the engine must fetch | step 3: no `ready`, **image** |
| 22 | step 7's reading made to find nothing | the smoke check, exit 2, naming the plant, **image** |
| 23 | a forbidden package added to a lock | denyscan |
| 24 | `gradio` back in a lock | `TestTheVoiceLocks` |
| 25 | the `voice` job's run line replaced with an echo | `TestEveryJobRunsItsCheck` |
| 26 | the `voice` row removed | `TestTheRealFileLoads` |
| 27 | added in development: the finished tasks left holding each other after a connection | `test_a_connection_that_ends_leaves_no_audio` |
| 28 | added in development: the end-of-turn detector given only what came since the last cut | `test_what_the_models_are_given` |
| 29 | added in development: a core dump allowed | `test_silence_after_ready`, once the review made it raise the limit first: on a Mac and on GitHub's runners the soft limit is 0 before the service touches it |
| 30 | review: the silence of a pause that follows a cut which emptied the held audio, given to the recogniser | `test_no_speech_no_words` |
| 31 | review: a connection that never says `hello` kept for ever | `test_a_connection_that_never_says_hello_is_let_go` |
| 32 | review: port 0 let through | `test_weights`, the server's variables |
| 33 | review: a refused download's `.part` kept | `test_weights` |
| 34 | review: the last chunk held in a frame after its turn | `test_a_chunk_is_dropped_once_heard` |
| 35 | a model that raises sends no `error` | `test_a_model_that_raises` |
| 36 | a half that fails to load does not end the service | `test_a_load_that_fails_ends_the_service`, which hung on this row until the review bounded it to ten seconds |
| 37 | a message before `ready` swallowed | `test_anything_before_ready_is_refused` |
| 38 | the message limit under a reference sample | `test_a_message_as_large_as_a_reference_sample_is_read` |
| 39 | two sentences made at once | `test_two_connections_take_turns` |
| 40 | pieces of 30 seconds | `test_a_long_turn_is_read_whole_and_in_order` |
| 41 | a transcript over 16,000 characters | `test_a_turn_of_very_many_words` |
| 42 | the engine's own marker left in place | `test_the_engine_marks_nothing_itself` |
| 43 | an error before `ready` reduced to its type | `test_an_error_before_ready_is_shown`, which stayed green on this row until the review made it ask for the traceback |
| 44 | a file already right fetched again | `test_a_right_file_is_fetched_and_kept` |
| 45 | a target inside the repository taken | `test_a_target_inside_the_repository_is_refused` |
| 46 | the start-up check of each weight's size removed | `test_the_service_checks_the_weights` |
| 47 | a weight named by a branch, not a revision | `test_every_file_is_named_by_revision_and_hash` |
| 48 | a packaged weight's version not the lock's | `test_the_packages_inside_are_the_locks` |
| 49 | a deny-list row of hex digits alone | `TestHashesDoNotMatchShortPatterns` |
| 50 | the stock voice renamed in `speak.py` alone | `TestTheDefaultVoiceHasASample` |
| 51 | the recogniser's pin moved in one lock | `TestTheVoiceLocks` |
| 52 | review: the float form of the samples broken in step 7's search (`/ 32767`) | step 8, the planted floats not found, **image**. Green while the plant was made by the same `as_floats` as the needles; red once the container makes it by `listen.py`'s arithmetic |
| 53 | review: the base64 form broken | step 8, the planted base64 not found, **image** |
| 54 | review: the image put back on loopback alone | step 3: no `ready` the probe can reach, **image** |
| 55 | review: the wait for a signal left pending when a load fails | `test_a_load_that_fails_ends_the_service` |

## Dev Notes

### Traps

- **`import silero_vad` sets torch to one thread.** Import it first, then set the threads back. The CI runner has few, and one thread takes a quarter to two thirds longer than two (fact 5).
- **The word list reads this directory.** No `.py` file may name the speaker modules, not even in a list of what must be absent: hash the names (decision 9, step 2). `onnx_asr/models` holds one such name honestly.
- **Give the speech detector its own state per connection.** `load_silero_vad(onnx=True)` returns an object that holds it. Its class picks the processor by itself. Name the providers everywhere else, and read back which one a session took.
- **`prepare_conditionals` wants a file of more than five seconds,** and keeps the result on the engine object. That object is shared.
- **Perth hides why it is missing:** `perth.PerthImplicitWatermarker` is `None` if `pkg_resources` cannot be imported, and the engine then fails at load with "'NoneType' object is not callable". `setuptools` stays below 82.
- **The unmarked control is not always near zero:** 0.25 in fact 6, and 0.58 once on a GitHub runner. Hold it under 0.8, not under 0.1.
- **`ulimit -c` is already 0 in a Mac's shell and on GitHub's runners,** so a test that the service sets the core limit to zero proves nothing unless it raises the limit first (code review: mutation row 29 stayed green until it did).
- **`python -m unittest` exits 5 when it ran nothing,** from Python 3.12, and 0 when tests were skipped.
- **`onnxruntime` 1.24.4 has a wheel for macOS 14 and later only.** `lock.sh` sets `MACOSX_DEPLOYMENT_TARGET=14.0`, or the resolver finds none.
- **The recogniser is asked for by path.** With the directory there it fetches nothing, and raises if a file is missing. **With the directory itself missing it downloads,** at no revision. The image is offline; a Mac is not. So the service checks the directory first.
- **A weight copied between build stages is stored twice.** A runner's disk is small: fetch in the stage that keeps it.
- **`docker diff` does not see a tmpfs,** so `/dev/shm` is listed from inside.
- **The numbers of fact 5 are a Mac's.** Set no time limit in the smoke check from them; the job's own thirty minutes is the limit.

### Testing standards

- Every absence test has a planted control. Pins are literals.
- The stand-in models are in `voice/tests` and never in the image's own directory.
- No recording of a person enters the tree. The only speech used is the stock sample and what the service itself says.

### References

- [Source: epics.md:1171-1189, :1191-1225, :1260-1291] Stories 5.6 to 5.8, 5.11 and 5.12.
- [Source: ARCHITECTURE-SPINE.md:100, :122, :222, :228, :264, :271, :279, :283, :299-312, :358-359, :371, :407-408]
- [Source: prd:213-219, :243-252, :283-302, :849, :985-986, :1035] FR-8, FR-11, FR-15 to FR-17, D-8, D-10, NFR-1.
- [Source: deferred-work.md:58, :67, :131, :148, :166, :422] [Source: 5-1: decisions 2, 3, 7, facts 10, 12.]
- PyPI's records of the packages of fact 3, and the four repositories of decision 7, read 25 December 2026. Modal, "Webhooks": WebSockets work with `@modal.web_server`, one call per connection, messages up to 2 MiB.

## Owed to later stories

- **Story 5.7.** Deploys the `gpu` target, by `@modal.web_server`, `VOICE_HOST` on every address. **Its first run is the other half of AC 6:** the probe's session on the GPU, with the recogniser's CUDA provider shown in use, since onnxruntime falls back to the processor without failing. Any snapshot is taken after loading and before a connection. The concurrency cap; the 5.5 GB of weights in the cold start. **From the code review:** a read-only root for the container, so that a file written and deleted within a session (which the check cannot see) becomes an error; the `gpu` target itself has never been built, only `gpu-libs`, so its first build is 5.7's; a bound on a connection whose peer is gone (the service lets go one that never says `hello`, and the library's pings catch a dead line; a live one that sends nothing is the host's to time out).
- **Story 5.8.** The Go client over `voicev1`, both directions, with dw:148's four faults. It sends silence while it waits. `INSTANCE_TTS_VOICE` has no place in the protocol: retire it or give it to 5.11. The seam check's outbound limb (dw:131). The endpoint rule for a voice container reached by name in CI (dw:166). **From the code review:** a frame over `MESSAGE_BYTES`, or one that is not UTF-8, is closed by the library with code 1009 or 1007 and no `error` message, so the client must take a close during a turn as a fault; `utterance` has no maximum length in the schema, and the message limit alone bounds it.
- **Story 5.11.** Opens `reference_sample`: the engine reads a file or a file-like object, and keeps one reference for all connections, so a clone needs its own beside the stock voice's. ElevenLabs' audio goes through `mark()`. The provenance check takes step 5 of `smoke.py`.
- **Story 5.12.** Every constant at the head of `listen.py`; the three-second wait; full or half precision; words read while the member speaks.
- **Story 12.5 and the conformance story.** The time AC 8 records decides whether the whole voice runs there (spine:408).

## Dev Agent Record

### Agent Model Used

Claude Opus 5.6 (`claude-opus-5-6`), 25 December 2026, in one unattended session on `story/5-6-develop`.

### Debug Log References

**The story against the tree, before the first edit.** `origin/main` was the branch's own base, so every cite stood. P1 to P4 held: fourteen checks, `uv` 0.12.0, 32 GB free, the three repositories answering at their revisions with the hashes written here, and the base digest that of `3.12.16-slim-trixie`. Main was merged once before the push, with Story 3.1's first pull request and four created stories; it adds no required check, so the count is fifteen. The only conflict was the sprint file's date.

**The machine.** Docker here is a Linux VM on ARM with 5.8 GB of memory, shared with other sessions, and the service holds 4.3 GB once it is ready. The service and the check's second container do not fit in it together. So the image was proved here in parts, and CI is the first machine to run the whole check at once:

| What ran | Where | Result |
|---|---|---|
| The `cpu` target, built whole | linux/amd64, emulated | packages by hash, weights verified. The final code was laid over it, since only the code had changed |
| The unit tests and the package list | that image | 32 pass; 83 packages, the lock's and no other |
| `smoke.py`'s session, plants included, with the real ears and a light voice (the stock sample itself) | that image, and an ARM build of the same Dockerfile | pass: 36 of 36 words; nothing left behind; each plant found |
| The same with the real voice and a light recogniser, and the control | the ARM build | pass: every piece reads 1.00; the control 0.33; nothing left behind |
| The service and the probe, all models real | the Mac itself, from `requirements-macos.txt`, on the processor and on its GPU | pass: 36 of 36 words; marks 0.98 to 1.0 |
| The `gpu-libs` target, built whole | linux/amd64, emulated | `linkcheck.py`: the six CUDA 12 libraries each load once, from their wheels, and the recogniser's CUDA part opens |

The `gpu` target adds the weights and the code to `gpu-libs` and was not built. No GPU has run any of it (delegated ruling 2).

**The mutation table (task E1).** Run by one script: each edit made, the named check run, the files restored byte for byte. (a) is red and says what is expected, (b) is green, for every row as the table now stands. Rows 19, 20, 21, 23 and 26 have no (b): the check is the build, the scan or the loader itself. Row 22's (a) exits 2. What the first run showed that the table did not say:

- **Row 11** stayed green with the light voice, which is the stock sample, and that is marked already (fact 6). With the real voice "Yes." reads 0.01 and the check is red.
- **Row 15** was red for row 14's reason once: Python had reused a compiled file of the same size and second. All unit rows were run again with no compiled files.
- **Rows 27, 28 and 29** are new, for what the validation round found. All the rows whose code it changed were run again after it.

**What the checks found in the code, each fixed.**

- On ARM, torch's oneDNN lists the code it compiles in `/tmp/perf-1.map`: names and addresses, nothing of a member's. The Dockerfile turns it off, so "writes nothing" holds there too. The amd64 build does not do it.
- `smoke.py` read the container's two output streams apart, so what a library wrote while loading seemed to follow the ready line.
- The bars for the mark (decision 9, step 5), measured and moved. The first run on a GitHub runner read 0.58 on the control: over the 0.5 first written, and nearer than liked to the 0.7 it was pushed with, so it is 0.8. A marked sentence has never read under 0.97.

**The validation round.** One, by two read-only agents on the cheaper model, over the finished code, checks and sentences: about 90 claims, 12 findings. Three were called wrong. Two of them the agent had reproduced; each is fixed and held by a test that fails on the code before:
- **A connection that ended in the middle of a turn left its audio in memory** until a garbage collection happened to run: an error and the finished tasks held each other.
- **After a long turn was cut, the end-of-turn detector heard only what came since.** With a pause right after the cut, that was silence alone.
- Also taken: the third, a session check that could wait for ever if the service died before the probe began; files deleted after `ready` left out of the comparison; answers the probe asked for again left unjudged; each connection's speech detector loaded on the event loop; three sentences that claimed more than is so.
- Not changed: a frame that is not UTF-8, or is over the size limit, is closed by the socket library with its own close code and no `error` message; and the kernel's own rule that a `core_pattern` pipe is not held to the core limit, which goes to Story 5.7.
- No second round was run. No independent agent has read the fixes; the tests, the mutation rows and the sessions above were run over them.

**CI's local half.** gofmt, `go build`, `go vet` with and without `egressplant`, `go test -race -count=1 ./...` with `INSTANCE_REQUIRE_DB=1`, the seam check (19 of 19), the schema, isolation and pack gates, `protocolcheck`, `voice_v1.py`, the web check, and the deploy check from a clean worktree: all passed on the merge with main. denyscan and the boundary gate on the tree and over the range, and the forms scan, at every commit. Neither shell is touched, so neither suite was run here.

**Two ways this differs from the working rules.** The forms scan reads two new folders, one with the plant and one without, in place of deleting the plant from one: a removal by script needs a person's approval here. The archive's commit (70ebdd4, one line in the spine's memory log) carries the machine account's identity, given on the command line, since the archive's own setting is another's; it is not pushed.

### Completion Notes List

- **AC 1.** `voice/server.py`: one path, `/v1/voice`, no health route, a connection with an `Origin` refused. The schema gained five statements, in four sentences, saying what the service does, and no field.
- **AC 2.** `voice/listen.py`, `voice/speak.py`, on the versions named. Every piece passes `mark()`, and the check reads the mark back.
- **AC 3, AC 4.** The verdict is used on the line that asks for it. Nothing is written once `ready` is printed. `smoke.py` searches every file the container changed, `/tmp`, `/dev/shm` and the log, and finds its three plants.
- **AC 5.** `ready` waits for both halves.
- **AC 6.** One image. The loading half is proved; the first run on a GPU is Story 5.7's.
- **AC 7.** `voice/weights.json`, `voice/fetch_weights.py`: a file that differs fails the build, and the service refuses to start on a directory that is not complete.
- **AC 8.** The `voice` job, the fifteenth required check. **How long the stock voice takes on a GitHub runner** (`ubuntu-latest`, x86-64, 25 December 2026, the first run, on e493d33):

  | Text | Audio | Taken | Times its length | First piece after |
  |---|---|---|---|---|
  | "Yes." | 0.88 s | 3.27 s | 3.71 | 3.27 s |
  | "Tell me more about that." | 1.48 s | 3.98 s | 2.69 | 3.98 s |
  | "What did you practise this week, and how did it go?" | 2.92 s | 6.34 s | 2.17 | 6.34 s |
  | 438 characters, two pieces | 26.44 s | 51.99 s | 1.97 | 42.84 s |

  So about twice as long to make as to hear, and more for a short sentence. The second run (4ffbdf0, read at the code review) took 4.74, 4.06, 2.95 and 2.29 times the length of the same four texts, ready in 24.6 s, the words in 8.2 s: two to five times, and nearer five for a word on its own. Loading took 22.2 s. The stock sample's 10 s were in words 7.5 s after they were sent, 36 of 36. The marks all read 1.00. The whole job took 5 minutes 26 seconds: 3 for the image, the weights among them, and 2 minutes 22 for the check.
- **AC 9.** The three locks pass denyscan, and `TestTheVoiceLocks` holds them.
- **One file more than the story lists:** `voice/constraints.txt` holds the pins of packages that others ask for, so that `lock.sh` gives the same bytes on a later day. **The container's user is `service`:** Debian already has a group named `voice`.
- **A limit worth knowing.** On a sound under a second long the mark reads less surely (0.70 once in 86). It is there; a detector that hears only one "Yes." may doubt it. Story 5.11 is told.
- **The skill's last step,** which offers a code review, was not taken: the runner starts the review itself.

### File List

**Changed at the code review (25 December 2026):** `voice/server.py`, `voice/listen.py`, `voice/fetch_weights.py`, `voice/Dockerfile`, `voice/check/smoke.py`, `voice/check/probe.py`, the four test files, `voice/README.md`, `voice/voices/stock.LICENCE.md`, `README.md`, `.github/workflows/ci.yml` (a comment), this file, `deferred-work.md`, the owner-queue file and the sprint row.

- Changed: `.dockerignore`
- Changed: `.gitattributes`
- Changed: `.github/workflows/ci.yml`
- Changed: `.gitignore`
- Changed: `README.md`
- Changed: `THIRD-PARTY-NOTICES.md`
- Changed: `_bmad-output/implementation-artifacts/5-6-the-voice-service-listen-and-speak-without-keeping-anything.md`
- Changed: `_bmad-output/implementation-artifacts/deferred-work.md`
- Changed: `_bmad-output/implementation-artifacts/sprint-status.yaml`
- Changed: `_bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md`
- Changed: `ci/required-checks.tsv`
- Changed: `docs/decisions/CHANGESET-voice-image-2026-12-25.md`
- Changed: `protocol/voice.v1.json`
- Changed: `server/adapters/voice/voice.go`
- Changed: `server/adapters/voice/voices_licence_test.go`
- Changed: `server/adapters/voice/voicev1/frames.go`
- Changed: `server/cmd/denyscan/denyscan_test.go`
- Changed: `server/cmd/deploysmoke/ignore_test.go`
- Changed: `server/cmd/protocolcheck/schema.go`
- Changed: `server/cmd/protocolcheck/sources_test.go`
- Changed: `server/cmd/requiredchecks/requiredchecks_test.go`
- Changed: `server/cmd/requiredchecks/workflow_test.go`
- Changed: `server/config/config.go`
- Added: `server/config/voice_locks_test.go`
- Changed: `server/config/voice_sample_test.go`
- Changed: `server/transport/protocol/schemas/voice.v1.json`
- Removed: `tts/README.md`
- Removed: `tts/server.py`
- Added: `voice/.dockerignore`
- Added: `voice/Dockerfile`
- Added: `voice/README.md`
- Added: `voice/check/probe.py`
- Added: `voice/check/smoke.py`
- Moved: `tts/requirements.txt` to `voice/constraints.txt`
- Added: `voice/fetch_weights.py`
- Added: `voice/linkcheck.py`
- Added: `voice/listen.py`
- Added: `voice/lock.sh`
- Added: `voice/overrides.txt`
- Added: `voice/requirements-cpu.txt`
- Added: `voice/requirements-gpu.txt`
- Added: `voice/requirements-macos.txt`
- Added: `voice/requirements.in`
- Added: `voice/server.py`
- Added: `voice/speak.py`
- Added: `voice/tests/standins.py`
- Added: `voice/tests/test_listen.py`
- Added: `voice/tests/test_server.py`
- Added: `voice/tests/test_silence.py`
- Added: `voice/tests/test_speak.py`
- Added: `voice/tests/test_weights.py`
- Moved: `tts/voice_v1.py` to `voice/voice_v1.py`
- Moved: `tts/voices/stock.LICENCE.md` to `voice/voices/stock.LICENCE.md`
- Moved: `tts/voices/stock.wav` to `voice/voices/stock.wav`
- Added: `voice/weights.json`
- Changed: `_bmad-output/implementation-artifacts/owner-queue/5-6-the-voice-service-listen-and-speak-without-keeping-anything.md`

### Change Log

- 25 December 2026: reviewed by an unattended session on Fable 5.1. Twenty-seven findings: thirteen patched in code, each with a guard; seven in the record; three deferred; four dismissed. Two rulings taken under delegation (the image's host; what the check cannot see). The mutation table has fifty-five rows; the review ran forty-six of them, each red, the image rows on a native ARM build. Status `done`; the record is the Code Review Record below.
- 25 December 2026: developed by an unattended session. Nothing in the tree had moved. Corrected in this file, each marked where it stands: the bars for the mark (decision 9, step 5); what the end-of-turn detector hears after a cut, and what happens at 15,000 characters (decision 4); the most a `Listener` holds (the test table); three mutation rows added. `CHANGESET-voice-image-2026-12-25.md` applied. Status review.
- 25 December 2026: created by an unattended session under the owner's standing instructions of 24 December 2026, against 8121c68. Three rulings listed for the owner's read and each taken under delegation; one changeset written and not applied; the owner-queue file started. Status ready-for-dev.

## Code Review Record — 25 December 2026

### Model and method

Fable 5.1 (`claude-fable-5-1`), an unattended session under the owner's instructions of 24 December 2026, reviewing the development on Opus 5.6 in pull request #31 against this file. The change reviewed was `git diff origin/main...HEAD` after `origin/main` (Story 4.6's creation) was merged in at 4cf78db; the one conflict was the sprint file's date. One validation round, counted in `.autopilot/rounds-review`: the skill's three reviewers (adversarial, edge-case, acceptance) over the diff and this file, read-only, each once; every finding was then verified by reading or by running it before anything was changed.

### Run by the review before any patch

gofmt and vet on the Go change; the Go tests of `config`, `adapters/voice`, `cmd/denyscan`, `cmd/deploysmoke`, `cmd/protocolcheck` and `cmd/requiredchecks`; the voice's 32 unit tests in a Python 3.12 environment made from `requirements-macos.txt`; both CI runs on the head (push and pull request) green, and the `voice` job's log read: 32 tests, 83 packages, ready in 24.6 s, 36 of 36 words in 8.2 s, the four texts and their marks, 65 paths and 885 needles, the control at 0.08, the check in 165 s, the job in 5 m 58 s.

The image could not be built here as CI builds it: this machine has no `buildx`, and the legacy builder cannot cross-build a multi-stage file. The rows marked **image** ran on a native ARM build of the same Dockerfile from a scratch context, with the wheels' hashes stripped (the processor lock pins x86-64 wheels, so the ARM wheels' hashes are not in it), `libgomp1` added for the plain `torchaudio` wheel, and the weights mounted from the Mac, where `fetch_weights.py cpu` filled the directory: 3.0 GB linked from the Hugging Face cache and 0.65 GB fetched, every hash held. The voice in those rows was a stand-in of `speak.py` that keeps the real `mark()` and the real marker over deterministic noise, so that the service fits beside the probe in a 5.8 GB VM; the ears were the real models.

### Findings

Twenty-seven: twenty-six from the three layers after merging, and one from the review's own run of the tests.

**Patched in code, thirteen**, each with a test or a mutation row that would have caught it:
1. The silence of a pause that follows a cut which emptied the held audio was given to the recogniser: the flag that said the held audio had speech in it described the audio after the pause, not before it, and the recogniser invents words for silence. Shown by running: a 750-frame turn, a three-second pause and another turn gave the recogniser a second read of 3,584 samples with no speech in them. `_cut_spoken`; row 30.
2. A connection that never said `hello` was held for ever. `HELLO_SECONDS`, ten seconds; row 31.
3. `VOICE_PORT=0` passed, and the service listened on a port nothing knew. 1 to 65535; row 32.
4. The last chunk of a turn, its words and the text of an utterance stayed referenced by the idle loop's frame until the next message came. `_hear` and `_say` hold them for the call alone; row 34.
5. A refused download left its `.part` on the disk. Unlinked on refusal; row 33.
6. The image listened on loopback, which nothing in a container can reach; the check set the variable itself and so could not see it. Review ruling 1; row 54.
7. The check planted the samples in one of the three forms its search knows, so the float and base64 limbs were never shown to find anything. Three plants; rows 52 and 53. The first float plant was made by the check's own `as_floats`, and row 52 stayed green against it: a plant that shares the needles' arithmetic cannot show the arithmetic wrong. The container now makes it by `listen.py`'s own expression.
8. The probe's time to the first words included its wait for the service to start, and the probe waited for ever for a service that never answered. `heard_at`; `CONNECT_SECONDS`, 120 s.
9. The core-limit test could not fail: the soft limit is already 0 in a Mac's shell and on GitHub's runners, so setting it to 0 proved nothing. The test raises it first; row 29 was green and is red.
10. The recogniser's decoder was not read back for its provider, only its encoder; a decoder left on the processor would pass on a GPU host. Both are read back, and the service loads on the ARM image with the check in place.
11. A failed load left the wait for a signal pending, destroyed at the loop's close with a report, seen in the image's test run and under `-X dev`. Cancelled; row 55.
12. `smoke.py`'s docstring said the check ran on any image; it is the processor build's.
13. `server.py`'s docstring said one model never holds up the other's work; a full queue slows the sender, which is what the code does and what it now says.

**Patched in the record and the words, seven:** `deferred-work.md`'s sentence for Story 5.12 described the detector hearing only what came since the last cut, which the development had corrected; the owner-queue file omitted four things the owner would want (the control's bar at 0.8, the 32.5 s of audio held in a long turn, that 15,000 characters no longer end a turn, and that the `gpu` target has never been built); the Traps said hold the control under 0.5 where the check holds 0.8; "five sentences" are five statements in four; "a `protocol` other than 1" where a fraction is out of bounds and only a larger whole number unsupported; the AC 8 note said twice the length where the second run read up to 4.7 times for a word; the licence's script comment named `server.py`'s `to_wav`, which is `speak.py`'s `say`.

**Deferred, three:** to Story 5.8, that a frame over `MESSAGE_BYTES` or not UTF-8 is closed by the library with code 1009 or 1007 and no `error` message, and that `utterance` has no maximum length in the schema; to Story 5.7, the read-only root of review ruling 2. Each in `deferred-work.md` and the Owed list.

**Dismissed, four**, each with its reason in `deferred-work.md`'s "Noted, and left": the one-word bar of 0.5 (recorded already, in decision 9 and the owner-queue); `protocol: 1.0` refused as out of bounds rather than unsupported (the schema says a whole number); the container's baseline reading, taken before any connection, holds no member data; a plant that cannot be written fails the check loud rather than passing it.

### The mutation table, run by the review

One script in the review's scratch directory for the unit and Go rows, over this worktree, every file restored byte for byte after each row and `git status` clean of it at the end; a second for the image rows, which mount a changed file over the ARM image, or change the check in place and restore it. Sampled from the development's rows: every fifth and every row that guards a refusal or a gate (3, 4, 5, 7, 10, 12, 13, 15, 17, 29; the Go rows 23 to 26); then one row for each of the fourteen tests the development added without a row (35 to 48) and its three Go tests (49 to 51); then the review's own (30 to 34, 52 to 55); row 19 on the Mac against the staged weights; and the image rows 18, 20, 21, 22 and the second half of 17.

| Rows | (a) | (b) |
|---|---|---|
| 3, 4, 5, 7, 10, 12, 13, 15, 17 | red, each naming its case | green |
| 29 | green as written: the soft limit was 0 before the service set it. Red once the test raises it first | green |
| 23 to 26, 49 to 51 | red: denyscan names the lock; the four Go tests fail naming the case | green |
| 30 to 34, 55 | the named test red, naming the case | green |
| 35, 37 to 42, 44 to 48 | the named test red | green |
| 36 | the test hung, awaiting a service that served on; red in ten seconds once bounded | green |
| 43 | green as written: it checked the type's name alone, which the mutation kept. Red once it asks for the traceback | green |
| 19 | `fetch_weights.py cpu` refused, naming the file and both hashes, and left no part of it | the same directory passes |
| the image's baselines | the unit tests: 34 pass in the image (the tree's lock mounted over the ARM build's, which has no hashes, since one test reads the lock's shape). The packages: the lock's 83 and no other, the recogniser's package the one pinned. The session: ready in 13 s, 36 of 36 words in 6.2 s, the four texts marked at 1.00, 53 paths and the log read, 1,165 needles, the three plants and the log line found. The control: 0.00 | |
| 20 | red: "the image's packages are not the lock's: only in the image [('planted-pkg', '1.0')]" | green |
| 17, second half; 18 | red: "the log goes on after the ready line, with 187 bytes" and "the log holds words of the session"; "/tmp/turn.raw holds samples of the session" | green |
| 21 | red: the service ended, "voice/conds.pt is missing from /weights" | green |
| 22 | exit 2: "a plant was not found: no line says '/home/service/planted-words holds words'" | green |
| 11 | red at step 5: "short: the mark reads [0.0009], want 0.5 or more on every piece" (the stand-in voice's `mark()` is the real one, and the row takes it off) | green |
| 52 | exit 2: the planted floats not found. Green twice before: first while the plant shared the needles' arithmetic; then, with the container making the plant, because the review's own script reloaded the check from a stale bytecode cache (an edit that keeps a file's size within the same second is not seen). Run without the cache (`-B`): red | green |
| 53 | exit 2: "no line says '/home/service/planted-base64 holds samples'" | green |
| 54 | red: "probe: nothing answered at ws://voice:8081/v1/voice in 120 s", the service running | green |

The stand-in voice first made the check report the first utterance's compilation of librosa's numba functions as a write after `ready`, since it did no such work at load where the real voice does (decision 9); it now warms the marker at load, as the real load does in effect, and the row is the real voice's fault to find, not the stand-in's.

### After the patches

gofmt and vet clean; `go test -race -count=1 ./...` with a database of its own and `INSTANCE_REQUIRE_DB=1`, 34 packages ok; the voice's 34 unit tests under `-X dev`, with no task left pending; denyscan (1,511 tracked files, nothing forbidden, no secret), the boundary gate (1,511 files, 0 unallowed hits, self-test passed) and `protocolcheck ..` ("2 schemas, 19 messages, 4 sources and the embedded copy agree; self-test passed") on the tree, and the two history scans over the branch after the commit; the forms scan with its plant over the changed files and the commit's text, before the commit; the image rows above, on the patched check. The `voice` job on the real image is the push's to run, and the merge waits for it.

### What no independent agent has re-read

The review's patches and this record. The review's tests and mutation rows ran over the patches; no second round was run: the instruction for this review runs the reviewers once, and the second line of `.autopilot/rounds-review` is for a round that would find more than the first did.

### Decisions taken at the review, routine

- Ten seconds for `hello`: a client sends it at once, and a bound of seconds catches a stuck connection without touching a slow one.
- The probe's connect deadline is 120 s where the check allows the service 90 s to be ready: the probe is started after the service and must outlast its wait.
- The plants in three forms stay one step (step 8), not three.
- The check's `TESTS_AT_LEAST` rises to 34 with the two tests.
- `_cut_spoken` is a second flag beside `_cut`, not a pair, so that the test which holds every attribute of the listener to its initial value names it.
- The image's host is set in the Dockerfile, not in `server.py`'s default: a run on a laptop keeps loopback.
- The ARM build used for the image rows is the review's scratch, not the tree's: the Dockerfile in the tree stays as CI builds it.
