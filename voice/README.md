# Speech synthesis — self-hosted Chatterbox

The synthesiser is **Chatterbox, self-hosted**. This directory runs it locally, so clone quality and latency can be checked on a development machine before any GPU is rented.

It runs as a **separate process**, reached over HTTP. That is the point: relocating it to a GPU box later changes `INSTANCE_TTS_ENDPOINT` and nothing else, so there is no second version of the app — the same discipline applies to the model vendor.

## Running it

```bash
cd tts && source .venv/bin/activate && python server.py
```

It listens on `127.0.0.1:8081` — **loopback only**. In development it is a local process; it is not a service anything else may reach.

First start loads the model (a few seconds on Apple Silicon via MPS). The model itself is cached under `~/.cache/huggingface` and is not in this repo.

## Setting it up from scratch

```bash
cd tts && uv venv --python 3.12 .venv && source .venv/bin/activate && uv pip install -r requirements.txt
```

## Which model

`VOICE_MODEL` selects the Chatterbox variant. **`turbo` is the default and is what the product runs.**

| Variant | Params | Why |
|---|---|---|
| `turbo` | 350M | The low-latency model. Resemble publishes 75ms latency and "6× faster than real-time on a GPU". |
| `original` | 500M | Creative controls this product has no use for, and materially slower. |

The variant is selectable only so the two can be measured against each other on the same machine, which is how a latency figure can be traced to the model rather than to the hardware.

## Voices

`voices/<name>.wav` is the reference clip Chatterbox clones. The instance names the voice in each request, from its own `INSTANCE_TTS_VOICE` setting; this server reads no variable for it.

`voices/stock.wav` is the template's **stock voice**: a render of Chatterbox Turbo's built-in voice, used as the reference clip for every request until an operator supplies a consented clone. What it is, where its weights come from, how it was rendered and its licence are recorded beside it in `voices/stock.LICENCE.md`.

## What this service deliberately does not do

- **It never sees a member identifier.** It receives a sentence of text and a voice name.
- **It stores nothing.** No request text written to disk, no audio cached. The transcript store is the server's, and is the only place a turn is recorded. Synthesis text is never logged — only its length and timing.
- **It adds no watermark of its own.** Chatterbox applies the Perth watermark inside `generate`, so every clip it returns carries it; this service adds nothing on top (CCR-05).
- **It does not filter.** The instance's output filter (Story 6.7) runs before text ever arrives here.

## Deny-list scanning

`requirements.txt` and every `.py` file are scanned by `denyscan` like any other dependency manifest and source (AD-22) — the requirement file is the *declaration*, which is what has to be readable. The installed `.venv/` is not scanned, on the same principle that `go.mod` and `go.sum` are scanned rather than the module cache: the declaration is the thing under change control.

## API

```
GET  /health      → {"ok": true, "device": "mps"}
POST /v1/speak    {"text": "...", "voice": "stock"} → audio/wav (16-bit PCM mono)
```

One sentence per request. The server splits replies into sentences (`core.Sentences`) so the member hears the first while the second is still synthesising, and so "only what was actually spoken" has a unit it can be true about.
