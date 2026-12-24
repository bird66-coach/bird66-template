"""Stand-ins for the models, so the tests need no weights. They are never in the image."""

import asyncio
import base64
import contextlib
import json
import threading

import numpy as np
from websockets.asyncio.client import connect

import listen
import server
import speak

RATE, FRAME = listen.RATE, listen.FRAME
SPOKEN = 1000  # a sample the stand-in speech detector takes for speech


def speech(frames: int) -> np.ndarray:
    return np.full(frames * FRAME, SPOKEN, "<i2")


def silence(frames: int) -> np.ndarray:
    return np.zeros(frames * FRAME, "<i2")


class Ears(listen.Ears):
    """Speech is any frame that is not zero. `finished` is one answer, or a list of them in
    order. `words` is what the recogniser writes, or a function of the audio."""

    def __init__(self, finished=True, words="hello there"):
        self.asked, self.read = [], []
        self._finished, self._words = finished, words
        super().__init__(lambda: lambda frame: float(frame.any()), self._answer, self._recognise)

    def _answer(self, audio):
        self.asked.append(audio)
        return self._finished.pop(0) if isinstance(self._finished, list) else self._finished

    def _recognise(self, audio):
        self.read.append(audio)
        return self._words(audio) if callable(self._words) else self._words


class Marker:
    """Adds a little to every sample, so marked audio can be told from unmarked."""

    def __init__(self, log=None):
        self.log = [] if log is None else log

    def apply_watermark(self, audio, sample_rate):
        assert sample_rate == speak.RATE
        self.log.append(("mark", len(audio)))
        return audio + 0.25


class Engine:
    """Half a second of 0.5 for any text. `held` keeps it from finishing until it is set."""

    def __init__(self, log=None, samples=speak.RATE // 2):
        self.log = [] if log is None else log
        self.samples = samples
        self.held = threading.Event()
        self.held.set()
        self.begun = threading.Event()

    def __call__(self, *args, **kwargs):
        self.log.append(("make", args, kwargs))
        self.begun.set()
        assert self.held.wait(10)
        return np.full(self.samples, 0.5, np.float32)


@contextlib.contextmanager
def marker(stand_in):
    before, speak._marker = speak._marker, stand_in
    try:
        yield stand_in
    finally:
        speak._marker = before


def service(ears=None, engine=None):
    return server.Service(lambda: ears or Ears(), lambda: speak.Voice(engine or Engine()))


@contextlib.asynccontextmanager
async def running(it: server.Service):
    """The service on a port of its own, as `run` serves it. Gives the address."""
    port = asyncio.get_running_loop().create_future()
    task = asyncio.ensure_future(server.run(it, "127.0.0.1", 0, port.set_result))
    await asyncio.wait((task, port), return_when=asyncio.FIRST_COMPLETED)
    if task.done():
        task.result()
    try:
        yield f"ws://127.0.0.1:{port.result()}{server.PATH}"
    finally:
        task.cancel()
        with contextlib.suppress(asyncio.CancelledError):
            await task


class Client:
    def __init__(self, socket):
        self.socket = socket

    async def send(self, **message):
        await self.socket.send(json.dumps(message))

    async def hear(self, samples):
        for at in range(0, len(samples), RATE):
            await self.send(type="speech_chunk", audio=base64.b64encode(samples[at : at + RATE].tobytes()).decode())

    async def next(self, seconds=5.0):
        async with asyncio.timeout(seconds):
            return json.loads(await self.socket.recv())

    async def quiet(self, seconds=0.2):
        """Whether nothing arrives for a while."""
        try:
            await self.next(seconds)
        except TimeoutError:
            return True
        return False


@contextlib.asynccontextmanager
async def client(address, hello=True):
    async with connect(address, compression=None) as socket:
        c = Client(socket)
        if hello:
            await c.send(type="hello", protocol=1)
            while (await c.next())["type"] != "ready":
                pass
        yield c
