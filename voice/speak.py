"""Speaking: a sentence in, marked audio out.

The voice is Chatterbox Turbo's, cloned once, while loading, from the stock sample in
voices/. After that the engine is given text and nothing else: no audio a member sent ever
reaches it.

Every utterance leaves through mark(), which holds the only Perth marker (CCR-05; AD-7). The
engine has a marker of its own, inside generate; it is replaced by one that does nothing, so
audio is marked once and in one place.
"""

import pathlib
import re
from collections.abc import Callable, Iterator

import numpy as np

import voice_v1

STOCK_VOICE = "stock"  # voices/stock.wav, whose licence is stock.LICENCE.md beside it
STOCK_SAMPLE = pathlib.Path(__file__).resolve().parent / "voices" / f"{STOCK_VOICE}.wav"

# The most characters the engine is given at once. It stops after about 40 seconds of speech
# and does not say so; this many characters make about half of that.
PIECE_CHARACTERS = 400

RATE = voice_v1.SPEECH_CHUNK_DOWN_AUDIO_SAMPLE_RATE
CHUNK_BYTES = voice_v1.SPEECH_CHUNK_DOWN_AUDIO_MAX_BYTES

# Where a long text may be cut, best first: after a sentence, after a comma, after a space.
CUTS = (re.compile(r"[.!?…]+[\"'”’)\]]*\s+"), re.compile(r"[,;:]\s+"), re.compile(r"\s+"))

_marker = None


def mark(audio: np.ndarray) -> np.ndarray:
    """Puts the Perth mark on one utterance's audio. Every audio this service returns has
    been through here."""
    return _marker.apply_watermark(audio, sample_rate=RATE)


class _NoMarker:
    """Stands in for the engine's own marker: mark() does the marking."""

    def apply_watermark(self, audio: np.ndarray, sample_rate: int) -> np.ndarray:
        return audio


def cut(text: str) -> list[str]:
    """The text in pieces of at most PIECE_CHARACTERS, which join to the text."""
    pieces = []
    while len(text) > PIECE_CHARACTERS:
        at = PIECE_CHARACTERS
        for where in CUTS:
            if ends := [m.end() for m in where.finditer(text, 0, PIECE_CHARACTERS)]:
                at = ends[-1]
                break
        pieces.append(text[:at])
        text = text[at:]
    return [*pieces, text]


class Voice:
    """The stock voice, shared by every connection. `engine` turns one piece of text into
    audio at RATE, unmarked."""

    def __init__(self, engine: Callable[[str], np.ndarray]):
        self._engine = engine

    def pieces(self, text: str) -> list[str]:
        """What of the text there is to speak. A piece with no letter or digit in it is left
        out: the engine makes a noise of its own for one."""
        return [p.strip() for p in cut(text) if any(c.isalnum() for c in p)]

    def say(self, piece: str) -> bytes:
        """One piece as marked 16-bit samples."""
        audio = np.clip(mark(self._engine(piece)), -1.0, 1.0)
        return (audio * 32767.0).astype("<i2").tobytes()


def chunks(pcm: bytes) -> Iterator[bytes]:
    for at in range(0, len(pcm), CHUNK_BYTES):
        yield pcm[at : at + CHUNK_BYTES]


def load(weights: pathlib.Path, device: str) -> Voice:
    """The real engine and the real marker. `weights` is the directory fetch_weights.py
    filled."""
    global _marker
    import perth
    from chatterbox.tts_turbo import ChatterboxTurboTTS

    engine = ChatterboxTurboTTS.from_local(weights / "voice", device)
    if engine.sr != RATE:
        raise RuntimeError(f"the engine speaks at {engine.sr} Hz, want {RATE}")
    if not hasattr(engine, "watermarker"):
        raise RuntimeError("the engine has no `watermarker` to replace: audio might be marked elsewhere")
    engine.watermarker = _NoMarker()
    engine.prepare_conditionals(str(STOCK_SAMPLE))
    _marker = perth.PerthImplicitWatermarker()

    return Voice(lambda piece: engine.generate(piece).squeeze(0).numpy())
