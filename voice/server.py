"""Self-hosted Chatterbox speech synthesis.

The synthesiser is Chatterbox, self-hosted. This runs it locally, so clone quality and
latency can be checked on a development machine before any GPU is rented.

It is a separate process on purpose. The server talks to it over HTTP, so relocating it
to a GPU box later is a change to INSTANCE_TTS_ENDPOINT and nothing else: there is no
second version of the app, and the same discipline applies to the model
vendor.

What this service deliberately does not do:
  - It never sees a member identifier. It receives a sentence of text and a voice name.
    Nothing member-identifying crosses to a vendor or a provider.
  - It stores nothing. No request text is written to disk, no audio is cached. The
    transcript store is the server's, and it is the only place a turn is recorded.
  - It adds no watermark of its own. Chatterbox applies the Perth watermark inside
    `generate`, so every clip it returns carries it; this service adds nothing on top
    (CCR-05).
  - It does no filtering. The instance's output filter (Story 6.7) runs before text ever
    arrives here.

Run:
    source .venv/bin/activate
    python server.py
"""

import io
import logging
import os
import time
import wave

import numpy as np
import torch
from fastapi import FastAPI, HTTPException
from fastapi.responses import Response
from pydantic import BaseModel

from chatterbox.tts import ChatterboxTTS
from chatterbox.tts_turbo import ChatterboxTurboTTS

logging.basicConfig(level=logging.INFO, format="%(asctime)s %(levelname)s %(message)s")
log = logging.getLogger("tts")

VOICES_DIR = os.path.join(os.path.dirname(os.path.abspath(__file__)), "voices")
DEVICE = os.environ.get("VOICE_DEVICE", "mps")

# Which Chatterbox to load, as configuration rather than an import decision.
#
# Turbo is the default and is what the product runs. It is the 350M low-latency model
# Resemble publishes at 75ms latency and 6x faster than real time on a GPU; the original
# is 500M and carries creative controls this product has no use for. The variant is
# selectable only so the two can be measured against each other on the same machine,
# which is how a latency figure can be traced to the model rather than to the hardware.
VARIANTS = {"turbo": ChatterboxTurboTTS, "original": ChatterboxTTS}
VARIANT = os.environ.get("VOICE_MODEL", "turbo").strip().lower()

app = FastAPI(title="voice service")
model = None


class SpeakRequest(BaseModel):
    text: str
    voice: str = "stock"


@app.on_event("startup")
def load_model() -> None:
    """Load once. The deliberate session-start moment absorbs
    connect and cold-start cost, but only if the cost is paid at startup and not
    per turn."""
    global model
    if VARIANT not in VARIANTS:
        raise RuntimeError(f"VOICE_MODEL={VARIANT!r}; expected one of {sorted(VARIANTS)}")
    started = time.time()
    model = VARIANTS[VARIANT].from_pretrained(device=DEVICE)
    log.info("chatterbox-%s loaded on %s in %.1fs (sample rate %d)",
             VARIANT, DEVICE, time.time() - started, model.sr)


def voice_path(name: str) -> str:
    # Deliberately not os.path.join with raw input: a voice name is a short identifier
    # chosen by configuration, and a path separator in it has no legitimate meaning.
    if not name or "/" in name or "\\" in name or name.startswith("."):
        raise HTTPException(status_code=400, detail=f"invalid voice name: {name!r}")
    path = os.path.join(VOICES_DIR, f"{name}.wav")
    if not os.path.isfile(path):
        raise HTTPException(status_code=404, detail=f"no such voice: {name}")
    return path


def to_wav(waveform: torch.Tensor, sample_rate: int) -> bytes:
    """Encode to 16-bit PCM WAV in memory. Nothing touches disk."""
    audio = waveform.detach().to("cpu").numpy()
    if audio.ndim > 1:
        audio = audio[0]
    audio = np.clip(audio, -1.0, 1.0)
    pcm = (audio * 32767.0).astype("<i2")

    buf = io.BytesIO()
    with wave.open(buf, "wb") as w:
        w.setnchannels(1)
        w.setsampwidth(2)
        w.setframerate(sample_rate)
        w.writeframes(pcm.tobytes())
    return buf.getvalue()


@app.get("/health")
def health() -> dict:
    return {"ok": model is not None, "device": DEVICE, "model": VARIANT}


@app.post("/v1/speak")
def speak(req: SpeakRequest) -> Response:
    if model is None:
        raise HTTPException(status_code=503, detail="model still loading")
    text = req.text.strip()
    if not text:
        raise HTTPException(status_code=400, detail="nothing to speak")

    started = time.time()
    waveform = model.generate(text, audio_prompt_path=voice_path(req.voice))
    audio = to_wav(waveform, model.sr)

    took = time.time() - started
    spoken_seconds = waveform.shape[-1] / model.sr
    # Latency shapes how the grace window feels (story 1.2 Dev Notes), so it is worth
    # seeing per turn in dev. The text itself is never logged: it is a member's session.
    log.info(
        "spoke %d chars in %.2fs (%.2fs audio, %.2fx realtime)",
        len(text), took, spoken_seconds, took / max(spoken_seconds, 0.001),
    )
    return Response(content=audio, media_type="audio/wav")


if __name__ == "__main__":
    import uvicorn

    uvicorn.run(
        app,
        # Loopback only. The dev posture is this running on the owner's own Mac,
        # and it is not a service anything else may reach.
        host=os.environ.get("VOICE_HOST", "127.0.0.1"),
        port=int(os.environ.get("VOICE_PORT", "8081")),
        log_level="info",
    )
