"""The voice service: listens and speaks for one instance, and keeps nothing.

It speaks the voice schema of protocol/ over one WebSocket, at /v1/voice, and nothing else.
The instance opens every connection with `hello`. The service answers `ready` once both of its
halves are loaded, and `starting` before that. Then audio comes up and transcripts go down,
sentences come up and marked audio goes down, and one model never holds up the other's work;
a full queue slows the sender.

It is told no member, pseudonym or session, and it writes nothing: from the moment it prints
`voice: ready` its standard output and error point at the null device, whatever library writes
to them (FR-15; AD-7). It filters nothing: the instance's output filter runs before text
arrives here.

    VOICE_WEIGHTS   the directory fetch_weights.py filled; required
    VOICE_DEVICE    cpu, cuda or mps; cpu when unset
    VOICE_HOST      the address to listen on; loopback when unset
    VOICE_PORT      8081 when unset
"""

import asyncio
import base64
import concurrent.futures
import http
import json
import os
import pathlib
import resource
import signal
import sys
import time
from collections.abc import Callable

import numpy as np
from websockets.asyncio.server import Request, Response, ServerConnection, serve
from websockets.exceptions import ConnectionClosed

import fetch_weights
import listen
import speak
import voice_v1

PATH = "/v1/voice"

# The largest message taken, in bytes: above the 1,280,000 characters of a reference sample
# with the frame around it, and under the 2 MiB the GPU host passes.
MESSAGE_BYTES = 1_400_000

# What may wait on one connection. When either is full the service stops reading, which slows
# the sender.
HEARD_WAITING = 8  # speech chunks of at most a second
SPEAK_WAITING = 32  # sentences

# How long a connection may take to say hello. The instance says it at once; anything else
# holding a connection open is let go, with an error and a close like any other refusal.
HELLO_SECONDS = 10.0

DEVICES = ("cpu", "cuda", "mps")


class Refused(Exception):
    """A message the service does not take. Its one argument is the error code to send."""


INVALID: voice_v1.ErrorCode = "message_invalid"


def whole(value: object) -> bool:
    """Whether a JSON value is an integer. Python's True is an int; JSON's true is not."""
    return type(value) is int


def parse(frame: str | bytes) -> dict:
    """One JSON object with a `type`, or a refusal."""
    if not isinstance(frame, str):
        raise Refused(INVALID)
    try:
        message = json.loads(frame)
    except (ValueError, RecursionError):
        raise Refused(INVALID) from None
    if not isinstance(message, dict) or not isinstance(message.get("type"), str):
        raise Refused(INVALID)
    return message


def check_hello(message: dict) -> None:
    if message["type"] != "hello":
        raise Refused(INVALID)
    major = message.get("protocol")
    if not whole(major) or major < voice_v1.HELLO_PROTOCOL_MINIMUM:
        raise Refused(INVALID)
    if major != voice_v1.MAJOR:
        raise Refused("protocol_unsupported")
    if "reference_sample" in message:
        # A clone needs the licence and consent Story 5.11 builds. Speaking in the stock
        # voice instead would hide that the sample was not used.
        raise Refused(INVALID)


def samples_of(message: dict) -> np.ndarray:
    audio = message.get("audio")
    if not isinstance(audio, str):
        raise Refused(INVALID)
    try:
        pcm = base64.b64decode(audio, validate=True)
    except ValueError:
        raise Refused(INVALID) from None
    if len(pcm) % 2 or len(pcm) > voice_v1.SPEECH_CHUNK_UP_AUDIO_MAX_BYTES:
        raise Refused(INVALID)
    return np.frombuffer(pcm, "<i2")


def request_of(message: dict) -> tuple[int, str]:
    utterance, text = message.get("utterance"), message.get("text")
    if not whole(utterance) or utterance < voice_v1.SPEECH_REQUEST_UTTERANCE_MINIMUM:
        raise Refused(INVALID)
    if not isinstance(text, str):
        raise Refused(INVALID)
    if not voice_v1.SPEECH_REQUEST_TEXT_MIN_LENGTH <= len(text) <= voice_v1.SPEECH_REQUEST_TEXT_MAX_LENGTH:
        raise Refused(INVALID)
    try:
        text.encode()  # half of a surrogate pair is no text
    except UnicodeEncodeError:
        raise Refused(INVALID) from None
    return utterance, text


def silence(line: str) -> int:
    """Prints the last line the service writes, then points standard output and standard error
    at the null device, for Python and for every library under it. Returns a descriptor of the
    old standard error, which the service writes one word to if it dies."""
    resource.setrlimit(resource.RLIMIT_CORE, (0, 0))
    print(line, flush=True)
    sys.stderr.flush()
    kept = os.dup(2)
    null = os.open(os.devnull, os.O_WRONLY)
    os.dup2(null, 1)
    os.dup2(null, 2)
    os.close(null)
    return kept


class Service:
    """Both halves, and every connection. `load_ears` and `load_voice` each load one half;
    `when_loaded` runs once, after both and before anyone is told `ready`."""

    def __init__(
        self,
        load_ears: Callable[[], listen.Ears],
        load_voice: Callable[[], speak.Voice],
        when_loaded: Callable[[], None] = lambda: None,
    ):
        self._load_ears, self._load_voice, self._when_loaded = load_ears, load_voice, when_loaded
        self.ears: listen.Ears | None = None
        self.voice: speak.Voice | None = None
        self._ready = asyncio.Event()
        # One thread for each direction, shared by every connection: two connections take
        # turns at a model, and a long sentence never stops the listening.
        self._listening = concurrent.futures.ThreadPoolExecutor(1, "listen")
        self._speaking = concurrent.futures.ThreadPoolExecutor(1, "speak")

    @property
    def loaded(self) -> bool:
        return self.ears is not None and self.voice is not None

    async def load(self) -> None:
        """Loads both halves. The service takes connections meanwhile."""
        loop = asyncio.get_running_loop()
        self.voice = await loop.run_in_executor(self._speaking, self._load_voice)
        self._check()
        self.ears = await loop.run_in_executor(self._listening, self._load_ears)
        self._check()

    def _check(self) -> None:
        if self.loaded and not self._ready.is_set():
            self._when_loaded()
            self._ready.set()

    def door(self, connection: ServerConnection, request: Request) -> Response | None:
        """Refuses, at the upgrade, any other path and every browser: a browser always sends
        an Origin, and the instance never does."""
        if request.path != PATH:
            return connection.respond(http.HTTPStatus.NOT_FOUND, "")
        if "Origin" in request.headers:
            return connection.respond(http.HTTPStatus.FORBIDDEN, "")
        return None

    async def converse(self, socket: ServerConnection) -> None:
        """One connection, from its hello to its end. After any error it is closed."""
        code: voice_v1.ErrorCode | None = None
        try:
            await self._hello(socket)
            await self._session(socket)
        except ConnectionClosed:
            return
        except Refused as e:
            code = e.args[0]
        except Exception:
            code = "internal_error"
        if code is not None:
            try:
                await send(socket, voice_v1.Error(type="error", code=code))
            except ConnectionClosed:
                pass
        await socket.close()

    async def _hello(self, socket: ServerConnection) -> None:
        try:
            async with asyncio.timeout(HELLO_SECONDS):
                first = await socket.recv()
        except TimeoutError:
            raise Refused(INVALID) from None
        check_hello(parse(first))
        if not self._ready.is_set():
            await send(socket, voice_v1.Starting(type="starting"))
            early = asyncio.ensure_future(socket.recv())
            ready = asyncio.ensure_future(self._ready.wait())
            try:
                await asyncio.wait((early, ready), return_when=asyncio.FIRST_COMPLETED)
                if early.done():
                    early.result()  # raises if the connection closed
                    raise Refused(INVALID)
            finally:
                await stop(early, ready)
        await send(socket, voice_v1.Ready(type="ready"))

    async def _session(self, socket: ServerConnection) -> None:
        heard: asyncio.Queue[np.ndarray] = asyncio.Queue(HEARD_WAITING)
        wanted: asyncio.Queue[tuple[int, str]] = asyncio.Queue(SPEAK_WAITING)
        tasks = [
            asyncio.ensure_future(work)
            for work in (read(socket, heard, wanted), self._listen(socket, heard), self._speak(socket, wanted))
        ]
        try:
            await asyncio.wait(tasks, return_when=asyncio.FIRST_COMPLETED)
            for task in tasks:
                if task.done():
                    task.result()  # raises: none of the three ends on its own
        finally:
            await stop(*tasks)
            # An error holds this frame, which holds the tasks, which hold the error and all
            # the audio not yet read: a circle that only a later collection would free.
            task = None
            tasks.clear()

    async def _listen(self, socket: ServerConnection, heard: asyncio.Queue) -> None:
        loop = asyncio.get_running_loop()
        # In the thread: it loads this connection's own speech detector from its file.
        listener = await loop.run_in_executor(self._listening, listen.Listener, self.ears)
        while True:
            # Each chunk in a call of its own, so that no frame here holds the audio, or the
            # words read from it, once they have been dealt with.
            await self._hear(socket, listener, await heard.get())

    async def _hear(self, socket: ServerConnection, listener: listen.Listener, samples: np.ndarray) -> None:
        loop = asyncio.get_running_loop()
        for words in await loop.run_in_executor(self._listening, listener.hear, samples):
            await send(socket, voice_v1.Transcript(type="transcript", text=words))

    async def _speak(self, socket: ServerConnection, wanted: asyncio.Queue) -> None:
        while True:
            await self._say(socket, *await wanted.get())

    async def _say(self, socket: ServerConnection, utterance: int, text: str) -> None:
        loop = asyncio.get_running_loop()
        pieces = self.voice.pieces(text)
        for n, piece in enumerate(pieces, 1):
            pcm = await loop.run_in_executor(self._speaking, self.voice.say, piece)
            parts = list(speak.chunks(pcm))
            if not parts and n == len(pieces):
                parts = [b""]
            for m, part in enumerate(parts, 1):
                await send(socket, down(utterance, n == len(pieces) and m == len(parts), part))
        if not pieces:
            await send(socket, down(utterance, True, b""))


def down(utterance: int, last: bool, pcm: bytes) -> voice_v1.SpeechChunkDown:
    return voice_v1.SpeechChunkDown(
        type="speech_chunk", utterance=utterance, last=last, audio=base64.b64encode(pcm).decode("ascii")
    )


async def send(socket: ServerConnection, message: voice_v1.FromVoiceService) -> None:
    await socket.send(json.dumps(message))


async def read(socket: ServerConnection, heard: asyncio.Queue, wanted: asyncio.Queue) -> None:
    """Everything after hello. A field it does not know is ignored; a type it does not know is
    refused."""
    while True:
        message = parse(await socket.recv())
        match message["type"]:
            case "speech_chunk":
                await heard.put(samples_of(message))
            case "speech_request":
                await wanted.put(request_of(message))
            case _:
                raise Refused(INVALID)


async def stop(*tasks: asyncio.Future) -> None:
    """Ends what is still going. A sentence being made is finished in its thread and thrown
    away."""
    for task in tasks:
        task.cancel()
    await asyncio.gather(*tasks, return_exceptions=True)


async def run(service: Service, host: str, port: int, listening: Callable[[int], None] = lambda port: None) -> None:
    """Serves until it is told to stop, or until a half fails to load."""
    loop, told = asyncio.get_running_loop(), asyncio.Event()
    for s in (signal.SIGTERM, signal.SIGINT):
        loop.add_signal_handler(s, told.set)
    async with serve(
        service.converse,
        host,
        port,
        process_request=service.door,
        max_size=MESSAGE_BYTES,
        compression=None,
        server_header=None,
        # A ping keeps the line open. An answer late because this side stopped reading is no
        # reason to close it.
        ping_timeout=None,
    ) as server:
        listening(server.sockets[0].getsockname()[1])
        loading = asyncio.ensure_future(service.load())
        waiting = asyncio.ensure_future(told.wait())
        try:
            await asyncio.wait((loading, waiting), return_when=asyncio.FIRST_COMPLETED)
            if loading.done():
                loading.result()
            await waiting
        finally:
            for task in (loading, waiting):
                task.cancel()  # whichever is still waiting has nothing left to wait for


def configuration() -> tuple[pathlib.Path, str, str, int]:
    weights = os.environ.get("VOICE_WEIGHTS", "").strip()
    if not weights:
        raise SystemExit("voice: VOICE_WEIGHTS is not set: it names the directory fetch_weights.py filled")
    device = os.environ.get("VOICE_DEVICE", "").strip() or "cpu"
    if device not in DEVICES:
        raise SystemExit(f"voice: VOICE_DEVICE is not one of {', '.join(DEVICES)}")
    port = os.environ.get("VOICE_PORT", "").strip() or "8081"
    if not port.isascii() or not port.isdigit() or not 1 <= int(port) <= 65535:
        raise SystemExit("voice: VOICE_PORT is not a port")
    try:
        fetch_weights.present(pathlib.Path(weights), "gpu" if device == "cuda" else "cpu")
    except fetch_weights.Refused as e:
        raise SystemExit(f"voice: {e}") from None
    return pathlib.Path(weights), device, os.environ.get("VOICE_HOST", "").strip() or "127.0.0.1", int(port)


def main() -> None:
    weights, device, host, port = configuration()
    started, kept = time.monotonic(), None

    def loaded() -> None:
        nonlocal kept
        kept = silence(f"voice: ready, on {device}, in {time.monotonic() - started:.1f} s")

    service = Service(lambda: listen.load(weights, device), lambda: speak.load(weights, device), loaded)
    try:
        asyncio.run(run(service, host, port))
    except BaseException as e:
        if kept is None:
            raise  # nothing has been heard yet, so the whole error may be shown
        os.write(kept, f"{type(e).__name__}\n".encode())
        os._exit(1)
    os._exit(0)  # a sentence still being made is not waited for


if __name__ == "__main__":
    main()
