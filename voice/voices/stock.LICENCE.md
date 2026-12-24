# stock.wav — the stock voice sample and its licence

## What the file is

`stock.wav` is a render of the built-in voice of Chatterbox **Turbo**, the one model this voice service speaks with (`speak.py`). It is 9.96 seconds of 16-bit PCM, mono, at 24 kHz.

It is used as the **reference clip**. `speak.py` clones `voices/stock.wav` once, while the service loads, so a member hears Turbo's clone of this clip speaking the instance's words. A member never hears the file itself.

SHA-256 of `stock.wav`:

```
7afef3a694868c5864cbd0bb0ebb3662d06a1b1a4828e1e953991b20bd6f4763
```

## Where the voice comes from

- The model repository: `ResembleAI/chatterbox-turbo` on Hugging Face (huggingface.co/ResembleAI/chatterbox-turbo), at snapshot revision `749d1c1a46eb10492095d68fbcf55691ccf137cd`.
- The package: `chatterbox-tts==0.1.7` (`voice/requirements.in`).
- The built-in voice is the `conds.pt` file in that snapshot. The render passes no `audio_prompt_path`, so `generate` conditions on `conds.pt` alone.

`from_pretrained`, which the render called, resolves the repository's `main` with no revision pin; the service loads the files `voice/weights.json` names, by revision and hash. The render used the cached snapshot above with `HF_HUB_OFFLINE=1`. SHA-256 of every file in that snapshot that the load reads:

| File | SHA-256 |
|---|---|
| `conds.pt` | `b1852099306fd6a7814eb9d0bd10186caba7249596cc23868f78a0eefbfa5033` |
| `t3_turbo_v1.safetensors` | `fcf1f8c1d651bb7e3acd69ee5be269b4ac10c02980b7708213d598bc9f7cdf87` |
| `s3gen_meanflow.safetensors` | `d65cb687a2ed581ee6cc297e919ffefa63386944f42364ae13b78a594945514f` |
| `ve.safetensors` | `f0921cab452fa278bc25cd23ffd59d36f816d7dc5181dd1bef9751a7fb61f63c` |
| `vocab.json` | `f6bd25a65e4e63ca31360e9fb11c7e4f9a391a78385d640acd814092dd6eee4f` |
| `merges.txt` | `1ce1664773c50f3e0cc8842619a93edc4624525b728b188a9e0be33b7726adc5` |
| `tokenizer_config.json` | `bca16a2ac1ddbd78b8d6228f0031884cc74b6ea54b967d6f6d2ebae9ccde23e6` |
| `special_tokens_map.json` | `92ba8063bf40aa163eadebbfe0de07c2aebe44cf0d4a9e8726580b0781fd2640` |
| `added_tokens.json` | `72e4ab6acb0d9309ac3df4b526ae5fd80a2da5bc5ab7bb02d85096a374f69193` |

The snapshot also holds `s3gen.safetensors` (`2b78103c654207393955e4900aac14a12de8ef25f4b09424f1ef91941f161d4e`), which Turbo's loader does not read.

## The licence

- **The weights.** The model repository `ResembleAI/chatterbox-turbo` carries the Hugging Face licence tag "mit" (read on 29 September 2026, at revision `749d1c1a46eb10492095d68fbcf55691ccf137cd`). `conds.pt` and the other weights above come from that repository, not from the pip package.
- **The package.** The `LICENSE` file of `chatterbox-tts==0.1.7` is the MIT licence, and its copyright notice reads:

  > Copyright (c) 2025 Resemble AI

## What the vendor says about provenance

The vendor names no speaker behind the built-in voice. Its only statement on where its prompts come from is one sentence under the model card's Disclaimer heading (huggingface.co/ResembleAI/chatterbox-turbo, read 29 September 2026):

> Prompts are sourced from freely available data on the internet.

That sentence is the vendor's general disclaimer. It does not name `conds.pt`, and it is not a statement about this voice in particular.

## What was rendered

The passage was written for this repository. It is plain and names no one:

> This is the stock voice that ships with the template. It reads a short passage so that the voice service has something to work from. The words are plain on purpose, and they name no one.

## How it was rendered

On 29 September 2026, on an Apple Silicon Mac (macOS 26.6.2, arm64), device `mps`, torch 2.6.0, Python 3.12, in a fresh venv installed from the pinned requirements file this directory then held, which the lock files have replaced. The seed is `torch.manual_seed(0)`, set immediately before `generate` and after the model load. The environment set `HF_HUB_OFFLINE=1`. The command ran inside that venv, from a scratch directory outside the repository, with a scratch output path:

```bash
HF_HUB_OFFLINE=1 python render_stock.py <scratch>/stock.wav
```

The script, in full:

```python
"""Render voice/voices/stock.wav from Chatterbox Turbo's built-in voice.

Run from the service's directory (tts/ then, voice/ now) inside its venv, with HF_HUB_OFFLINE=1:
    HF_HUB_OFFLINE=1 python render_stock.py voices/stock.wav
"""
import io
import sys
import wave

import numpy as np
import torch
from chatterbox.tts_turbo import ChatterboxTurboTTS

TEXT = (
    "This is the stock voice that ships with the template. "
    "It reads a short passage so that the voice service has something to work from. "
    "The words are plain on purpose, and they name no one."
)

model = ChatterboxTurboTTS.from_pretrained(device="mps")
torch.manual_seed(0)
waveform = model.generate(TEXT)  # no audio_prompt_path: the built-in voice (conds.pt)

# The same encoding as the service's (now speak.py's say): 16-bit PCM, mono, at the model's rate.
audio = waveform.detach().to("cpu").numpy()
if audio.ndim > 1:
    audio = audio[0]
audio = np.clip(audio, -1.0, 1.0)
pcm = (audio * 32767.0).astype("<i2")
buf = io.BytesIO()
with wave.open(buf, "wb") as w:
    w.setnchannels(1)
    w.setsampwidth(2)
    w.setframerate(model.sr)
    w.writeframes(pcm.tobytes())
open(sys.argv[1], "wb").write(buf.getvalue())
print(f"sample rate {model.sr}, {len(pcm) / model.sr:.2f} s, torch {torch.__version__}")
```

The output was copied to `voice/voices/stock.wav` unchanged. Two renders in separate processes gave byte-identical files. The render is reproducible only on the same device, torch version and script: round two's validation trial found that a CPU render differs, and so does a render seeded before the model load.

## The watermark

The render was marked by Chatterbox itself, which applies the Perth watermark inside `generate`. The service marks what it speaks in `speak.py`'s `mark()` instead (CCR-05). `perth.PerthImplicitWatermarker().get_watermark(wav, sample_rate=24000)` scores `stock.wav` **1.0**. The file it replaces scored 0.0.

## The CCR-60 residual

CCR-60 reads: "A written, scope-limited, non-sublicensable licence exists from any individual whose voice or likeness is used." The weights' MIT licence is not such a licence from an individual, and the vendor names no individual behind its built-in voice, so this residual is recorded here and not closed (Story 1.4, Ruling 2 option A).
