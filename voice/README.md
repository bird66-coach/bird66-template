# The voice service

It turns a member's speech into text and the mentor's text into speech, on the operator's own GPU, and keeps nothing. One process does both, over one WebSocket, in the messages of `protocol/voice.v1.json`. Only the Go instance talks to it.

- **Listening** (`listen.py`): Silero VAD finds the speech, Smart Turn v3.2 says whether a pause ends the turn, and Parakeet TDT 0.6B v2 writes the words. It reads English only, by its own model card.
- **Speaking** (`speak.py`): Chatterbox Turbo, in the stock voice of `voices/stock.wav`. Every utterance passes the Perth mark, in one function, `mark()`.
- **The socket** (`server.py`): the handshake, readiness, and one queue each way, so a long sentence never stops the listening.

## What it does not do

- **It is told no member, pseudonym or session.** The schema has no field for one.
- **It writes nothing.** From the moment it prints `voice: ready`, its standard output and error point at the null device. If an error ends it, it writes one word, the kind of error; if the system kills it, nothing. So a session that failed shows in the instance's log and not here. A member's audio is dropped once it has been read, all of it by the end of the turn, and the end-of-turn answer is kept nowhere.
- **It does not filter.** The instance's output filter runs before text arrives here.
- **It clones no other voice yet.** A `hello` with a `reference_sample` is refused.
- **It guards no door of its own** beyond refusing browsers, which send an `Origin`, and letting go a connection that says no `hello` within ten seconds. It listens on loopback unless told otherwise. On a GPU host, the host's own token stands in front of it.

## Running it on a Mac

It needs [uv](https://docs.astral.sh/uv/), an Apple silicon Mac on macOS 14 or later, and 3.7 GB for the weights. **Keep the weights outside the repository:** the dependency scan reads every file in the tree, and the fetcher refuses a directory inside it.

From this directory:

```sh
uv venv --python 3.12 .venv
uv pip install --no-deps --require-hashes -r requirements-macos.txt
.venv/bin/python fetch_weights.py cpu ~/voice-weights
VOICE_WEIGHTS=~/voice-weights VOICE_DEVICE=mps HF_HUB_OFFLINE=1 .venv/bin/python server.py
```

In another shell, one whole session with it (press Return when it says `ready`):

```sh
.venv/bin/python check/probe.py ws://127.0.0.1:8081/v1/voice
```

The unit tests use stand-in models and need no weights:

```sh
.venv/bin/python -m unittest discover -s tests
```

| Variable | Default | What it is |
| --- | --- | --- |
| `VOICE_WEIGHTS` | none, required; `/weights` in the image | the directory `fetch_weights.py` filled |
| `VOICE_DEVICE` | `cpu`; `cuda` in the GPU image | `cpu`, `cuda` or `mps`. With `mps` only the voice runs on the Mac's GPU |
| `VOICE_HOST` | `127.0.0.1`; every address in the image | the address to listen on. A container's loopback is reachable by nothing, so the image listens on all of the container's |
| `VOICE_PORT` | `8081` | the port, 1 to 65535 |

## The image

From the repository root:

```sh
docker build --target cpu -t voice:cpu voice
python3 -I voice/check/smoke.py voice:cpu
```

`smoke.py` is what CI runs. It runs the unit tests in the image, compares the installed packages with the lock, holds one session on a network with no route out, and then searches the container and its log for anything the session left. It plants five things for the same search to find (a sentence, the samples as PCM, as floats and as base64, and a log line), so a search that sees nothing fails. It prints how long the voice took. Arguments after the image's name go to `docker run`, so `-v "$PWD/voice/speak.py:/app/speak.py:ro"` checks a changed file without a build.

`--target gpu` builds the image an operator's GPU runs, with full-precision models. `--target gpu-libs` is that image without its weights; its last step fails unless the recogniser's CUDA runtime loads on the libraries torch brings. That needs no GPU. **Nothing here has run on a GPU yet:** Story 5.7 does that first.

The images are for Linux on x86-64. On an Apple silicon Mac add `--platform linux/amd64` to the build; it is slow.

## Changing a package or a model

Every package is held to a hash and every weight to a SHA-256: those that are fetched at a revision, and the two that come inside a package at its version.

- **A package.** Change its pin in `requirements.in`, or in `constraints.txt` if something else asks for it, and run `./lock.sh`. It writes the three locks: `requirements-cpu.txt`, `requirements-gpu.txt` and `requirements-macos.txt`. `overrides.txt` leaves out two packages the voice engine declares and never uses, so `pip check` reports them missing. Before a new release of the engine, check that they are still unused and that its `watermarker` is still where `speak.py` replaces it.
- **The recogniser's package** stays at `onnx-asr` 0.10.2, the last release with no speaker model in it. `smoke.py` holds its list of files.
- **The recogniser's runtime** stays on a CUDA 12 build for as long as the voice engine pins torch 2.6.0.
- **A model.** Change its row in `weights.json`: revision, size and SHA-256.

`voice_v1.py` is written from the schema by `protocolcheck` and never edited by hand (see "The protocol" in the root `README.md`).

## Licences

The models' licences are in `THIRD-PARTY-NOTICES.md`. The stock sample's is `voices/stock.LICENCE.md`.
