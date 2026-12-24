"""One session with a running voice service, as an instance would hold it. smoke.py runs this
in a second container of the service's own image; on a developer's machine it runs beside the
service:

    python check/probe.py ws://127.0.0.1:8081/v1/voice
    python check/probe.py -control      one sentence without the mark, from the engine itself

It connects, says when the service is ready, and waits for a line on its standard input. Then
it speaks the stock sample to the service, asks for four texts, reads the mark on everything
that comes back, and prints what it found as one line of JSON. It judges nothing: smoke.py does.
"""

import base64
import json
import os
import pathlib
import sys
import time

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parent.parent))

import librosa
import numpy as np
import perth
from websockets.sync.client import connect

import listen
import speak

TEXTS = {
    "short": "Yes.",
    "middle": "Tell me more about that.",
    "sentence": "What did you practise this week, and how did it go?",
    "long": (
        "Most people find that the first week is the easiest, because the plan is still new. "
        "The second week is where it gets harder, and that is not a sign that anything is wrong. "
        "Pick one small thing you can do on a bad day, and write it down where you will see it. "
        "When the bad day comes, do only that, and count it as a day you kept your promise. "
        "Then tell me about it next time, and we will decide together what to change, if anything at all."
    ),
}
# What the stock sample says (voices/stock.LICENCE.md).
PASSAGE = (
    "This is the stock voice that ships with the template. "
    "It reads a short passage so that the voice service has something to work from. "
    "The words are plain on purpose, and they name no one."
)
SILENCE_SECONDS = 4
CONNECT_SECONDS = 120  # to reach the service, which listens from its first moment, loaded or not
QUIET_SECONDS = 90  # with no transcript for this long, there are no more


# The libraries print. Only what the probe says itself goes to standard output.
SAY, sys.stdout = sys.stdout, sys.stderr


def say(**line) -> None:
    print(json.dumps(line), file=SAY, flush=True)


def reading(marker, pcm: bytes) -> float:
    audio = np.frombuffer(pcm, "<i2").astype(np.float32) / 32768.0
    return float(np.mean(marker.get_watermark(audio, sample_rate=speak.RATE, round=False)))


class Session:
    def __init__(self, socket):
        self.socket, self.heard, self.sent = socket, [], b""
        self.heard_at = 0.0  # when the last transcript came

    def send(self, **message) -> None:
        self.socket.send(json.dumps(message))

    def next(self, timeout=None) -> dict:
        message = json.loads(self.socket.recv(timeout))
        if message["type"] == "error":
            raise SystemExit(f"probe: the service answered {message}")
        if message["type"] == "transcript":
            self.heard.append(message["text"])
            self.heard_at = time.monotonic()
        return message

    def speak_to_it(self, enough) -> None:
        sample, _ = librosa.load(speak.STOCK_SAMPLE, sr=listen.RATE)
        pcm = (np.clip(sample, -1, 1) * 32767).astype("<i2").tobytes()
        self.sent = pcm
        pcm += bytes(SILENCE_SECONDS * listen.RATE * 2)
        for at in range(0, len(pcm), 2 * listen.RATE):
            self.send(type="speech_chunk", audio=base64.b64encode(pcm[at : at + 2 * listen.RATE]).decode())
        while not enough(self.heard):
            try:
                self.next(QUIET_SECONDS)
            except TimeoutError:
                return

    def ask(self, utterance: int, text: str) -> tuple[list[dict], float, float]:
        started, first, got = time.monotonic(), 0.0, []
        self.send(type="speech_request", utterance=utterance, text=text)
        while not got or not got[-1]["last"]:
            message = self.next()
            if message["type"] == "speech_chunk":
                first = first or time.monotonic() - started
                got.append(message)
        return got, first, time.monotonic() - started


def pieces_of(chunks: list[bytes]) -> list[bytes]:
    """The pieces the service spoke: each ends in a chunk shorter than a full one. A piece of
    whole seconds does not, and runs into the next."""
    out = [b""]
    for c in chunks:
        out[-1] += c
        if len(c) < speak.CHUNK_BYTES:
            out.append(b"")
    return [p for p in out if p]


def session(address: str) -> None:
    def enough(heard: list[str]) -> bool:
        return len(" ".join(heard).split()) >= len(PASSAGE.split())

    asked = time.monotonic()
    while True:
        try:
            socket = connect(address, compression=None, max_size=None, ping_timeout=None)
            break
        except OSError:
            if time.monotonic() - asked > CONNECT_SECONDS:
                raise SystemExit(f"probe: nothing answered at {address} in {CONNECT_SECONDS} s")
            time.sleep(0.2)
    with socket:
        s = Session(socket)
        s.send(type="hello", protocol=1)
        state = s.next()["type"]
        say(state=state)
        while state != "ready":
            state = s.next()["type"]
            say(state=state)
        sys.stdin.readline()

        started = time.monotonic()
        s.speak_to_it(enough)
        heard_in = (s.heard_at or time.monotonic()) - started  # not the wait for more, if any
        marker = perth.PerthImplicitWatermarker()
        spoke, utterance = [], 0
        for name, text in TEXTS.items():
            want = len(speak.cut(text))
            for attempt in (1, 2, 3):  # two pieces may run together: see pieces_of
                utterance += 1
                got, first, took = s.ask(utterance, text)
                pcm = [base64.b64decode(m["audio"], validate=True) for m in got]
                pieces = pieces_of(pcm)
                again = len(pieces) != want and attempt < 3
                spoke.append({
                    "name": name, "text": text, "want_pieces": want, "utterance": utterance, "again": again,
                    "utterances": [m["utterance"] for m in got], "lasts": [m["last"] for m in got],
                    "sizes": [len(p) for p in pcm], "marks": [reading(marker, p) for p in pieces],
                    "first_seconds": first, "seconds": took, "audio": base64.b64encode(b"".join(pcm)).decode(),
                })
                if not again:
                    break
        say(passage=PASSAGE, heard=s.heard, heard_in=heard_in, spoke=spoke, sent=base64.b64encode(s.sent).decode())


def control() -> None:
    """What the detector reads on the same sentence when mark() is left out."""
    voice = speak.load(pathlib.Path(os.environ["VOICE_WEIGHTS"]), os.environ.get("VOICE_DEVICE", "cpu"))
    marker, speak._marker = speak._marker, speak._NoMarker()
    say(control=reading(marker, voice.say(TEXTS["sentence"])))


if __name__ == "__main__":
    if sys.argv[1:] == ["-control"]:
        control()
    elif len(sys.argv) == 2:
        session(sys.argv[1])
    else:
        sys.exit(__doc__)
