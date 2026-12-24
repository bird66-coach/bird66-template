import asyncio
import base64
import gc
import json
import threading
import typing
import unittest
import weakref
from unittest import mock

from websockets.asyncio.client import connect
from websockets.exceptions import ConnectionClosed, InvalidStatus

import standins
import listen
import server
import speak
import voice_v1
from standins import client, running, service, silence, speech

SAMPLES = base64.b64encode(b"\0\0" * 160).decode()


class Server(unittest.IsolatedAsyncioTestCase):
    def setUp(self):
        held = standins.marker(standins.Marker())
        held.__enter__()
        self.addCleanup(held.__exit__, None, None, None)

    async def refused(self, address, code, *frames, hello=True):
        """Sends the frames, and wants one error of this code and then a closed connection."""
        async with client(address, hello) as c:
            for f in frames:
                await c.socket.send(f)
            self.assertEqual(await c.next(), {"type": "error", "code": code})
            with self.assertRaises(ConnectionClosed):
                await c.next()

    async def test_the_handshake(self):
        may_load = threading.Event()
        ears = standins.Ears()
        it = server.Service(lambda: may_load.wait(10) and ears, lambda: speak.Voice(standins.Engine()))
        async with running(it) as address:
            async with client(address, hello=False) as c:
                await c.send(type="hello", protocol=1)
                self.assertEqual(await c.next(), {"type": "starting"})
                self.assertTrue(await c.quiet())
                may_load.set()
                self.assertEqual(await c.next(), {"type": "ready"})
            async with client(address, hello=False) as c:
                await c.send(type="hello", protocol=1)
                self.assertEqual(await c.next(), {"type": "ready"})
            major_2 = json.dumps({"type": "hello", "protocol": 2})
            await self.refused(address, "protocol_unsupported", major_2, hello=False)
            await self.refused(address, "message_invalid", "no JSON", hello=False)
            await self.refused(address, "message_invalid", "no JSON")

    async def test_a_model_that_raises(self):
        def fail(audio):
            raise RuntimeError("the words of a member")

        async with running(service(standins.Ears(words=fail))) as address, client(address) as c:
            await c.hear(speech(10))
            await c.hear(silence(10))
            self.assertEqual(await c.next(), {"type": "error", "code": "internal_error"})
            with self.assertRaises(ConnectionClosed):
                await c.next()

    async def test_ready_needs_both(self):
        for missing in ("ears", "voice"):
            with self.subTest(missing=missing):
                may_load = threading.Event()
                self.addCleanup(may_load.set)
                there = {"ears": standins.Ears(), "voice": speak.Voice(standins.Engine())}

                def half(name, missing=missing, may_load=may_load, there=there):
                    return lambda: (name != missing or may_load.wait(10)) and there[name]

                it = server.Service(half("ears"), half("voice"))
                if missing == "voice":
                    it.ears = there["ears"]  # the voice loads first: show the other half alone
                async with running(it) as address, client(address, hello=False) as c:
                    await c.send(type="hello", protocol=1)
                    self.assertEqual(await c.next(), {"type": "starting"})
                    self.assertTrue(await c.quiet(0.3), "an answer came with one half loaded")
                    may_load.set()
                    self.assertEqual(await c.next(), {"type": "ready"})

    async def test_a_load_that_fails_ends_the_service(self):
        def fail():
            raise RuntimeError("no weights")

        for it in (
            server.Service(fail, lambda: speak.Voice(standins.Engine())),
            server.Service(standins.Ears, fail),
        ):
            with self.assertRaisesRegex(RuntimeError, "no weights"):
                async with asyncio.timeout(10):  # a service that serves on is a failure, not a wait
                    await server.run(it, "127.0.0.1", 0)
            # Nothing of the service is left waiting: a task destroyed while pending is reported
            # at the loop's close, after every test.
            left = [t.get_coro().__qualname__ for t in asyncio.all_tasks() if t is not asyncio.current_task()]
            self.assertEqual(left, [])

    async def test_a_connection_that_ends_leaves_no_audio(self):
        """However it ends, in the middle of a turn, its audio is gone with it and does not wait
        for the garbage collector."""

        def broken(audio):
            raise MemoryError

        async def leave(c):
            await c.socket.close()

        async def offend(c):
            await c.send(type="nonsense")
            self.assertEqual(await c.next(), {"type": "error", "code": "message_invalid"})

        async def fail(c):
            await c.hear(standins.silence(7))
            self.assertEqual(await c.next(), {"type": "error", "code": "internal_error"})

        held = []

        def samples_of(message, real=server.samples_of):
            samples = real(message)
            held.append(weakref.ref(samples))
            return samples

        def listener(ears, real=listen.Listener):
            it = real(ears)
            held.append(weakref.ref(it))
            return it

        self.addCleanup(gc.enable)
        for end in (leave, offend, fail):
            with self.subTest(end.__name__):
                held.clear()
                gc.collect()
                gc.disable()
                ears = standins.Ears(words=broken)
                with mock.patch.object(server, "samples_of", samples_of), mock.patch.object(listen, "Listener", listener):
                    async with running(service(ears)) as address, client(address) as c:
                        await c.hear(standins.speech(20))
                        async with asyncio.timeout(5):
                            while len(held) < 2:  # the Listener, and the audio
                                await asyncio.sleep(0.01)
                        self.assertTrue(any(h() is not None for h in held), "control: something is held")
                        await end(c)
                        for _ in range(100):
                            if not any(h() is not None for h in held):
                                break
                            await asyncio.sleep(0.02)
                        self.assertEqual([type(h()).__name__ for h in held if h() is not None], [])
                gc.enable()

    async def test_what_is_refused(self):
        hello = {"type": "hello", "protocol": 1}
        first = {
            "a binary frame": b"{}",
            "an array": "[]",
            "no type": "{}",
            "a type that is no string": '{"type": 1}',
            "speech before hello": {"type": "speech_chunk", "audio": SAMPLES},
            "no protocol": {"type": "hello"},
            "protocol 0": {"type": "hello", "protocol": 0},
            "protocol true": {"type": "hello", "protocol": True},
            "protocol 1.0": {"type": "hello", "protocol": 1.0},
            "a reference sample": {**hello, "reference_sample": SAMPLES},
            "an empty reference sample": {**hello, "reference_sample": ""},
        }

        def chunk(audio):
            return {"type": "speech_chunk", "audio": audio}

        def request(utterance=1, text="Yes."):
            return {"type": "speech_request", "utterance": utterance, "text": text}

        limit = voice_v1.SPEECH_CHUNK_UP_AUDIO_MAX_BYTES
        later = {
            "a binary frame": b"{}",
            "no JSON": "{",
            "deep JSON": "[" * 100_000,
            "a type it does not know": {"type": "goodbye"},
            "a second hello": hello,
            "no audio": {"type": "speech_chunk"},
            "audio that is a number": chunk(1),
            "audio that is no base64": chunk("AA*A"),
            "audio without padding": chunk("AAA"),
            "half a sample": chunk(base64.b64encode(b"\0" * 3).decode()),
            "too much audio": chunk(base64.b64encode(b"\0" * (limit + 2)).decode()),
            "no utterance": {"type": "speech_request", "text": "Yes."},
            "utterance 0": request(0),
            "utterance true": request(True),
            "utterance 1.0": request(1.0),
            "no text": {"type": "speech_request", "utterance": 1},
            "text that is a number": request(text=1),
            "an empty text": request(text=""),
            "too long a text": request(text="a" * (voice_v1.SPEECH_REQUEST_TEXT_MAX_LENGTH + 1)),
            "half a surrogate pair": request(text="\ud800"),
        }

        def frame(message):
            return json.dumps(message) if isinstance(message, dict) else message

        async with running(service()) as address:
            for name, message in first.items():
                with self.subTest(first=name):
                    await self.refused(address, "message_invalid", frame(message), hello=False)
            for name, message in later.items():
                with self.subTest(later=name):
                    await self.refused(address, "message_invalid", frame(message))

            with self.subTest("what is not refused"):
                async with client(address, hello=False) as c:
                    await c.send(**hello, colour="blue")
                    self.assertEqual((await c.next())["type"], "ready")
                    await c.send(**chunk(base64.b64encode(b"\0" * limit).decode()), colour="blue")
                    await c.send(**chunk(""))
                    await c.send(**request(text="a" * voice_v1.SPEECH_REQUEST_TEXT_MAX_LENGTH), colour="blue")
                    self.assertEqual((await c.next())["type"], "speech_chunk")

    async def test_a_connection_that_never_says_hello_is_let_go(self):
        with mock.patch.object(server, "HELLO_SECONDS", 0.3):
            async with running(service()) as address, client(address, hello=False) as c:
                self.assertEqual(await c.next(), {"type": "error", "code": "message_invalid"})
                with self.assertRaises(ConnectionClosed):
                    await c.next()

    async def test_a_chunk_is_dropped_once_heard(self):
        """While the connection stays open: once a chunk has been heard, and a turn's words
        sent, nothing holds them but what the Listener still needs of them."""
        held = []

        def samples_of(message, real=server.samples_of):
            samples = real(message)
            held.append(weakref.ref(samples))
            return samples

        self.addCleanup(gc.enable)
        gc.collect()
        gc.disable()
        with mock.patch.object(server, "samples_of", samples_of):
            async with running(service()) as address, client(address) as c:
                await c.hear(speech(10))
                await c.hear(silence(10))
                self.assertEqual((await c.next())["type"], "transcript")
                self.assertEqual(len(held), 2, "control: both chunks were seen")
                for _ in range(100):
                    if not any(h() is not None for h in held):
                        break
                    await asyncio.sleep(0.02)
                self.assertEqual([h() for h in held if h() is not None], [], "a chunk is held after its turn was sent")

    async def test_anything_before_ready_is_refused(self):
        may_load = threading.Event()
        self.addCleanup(may_load.set)
        it = server.Service(standins.Ears, lambda: may_load.wait(10) and speak.Voice(standins.Engine()))
        async with running(it) as address, client(address, hello=False) as c:
            await c.send(type="hello", protocol=1)
            self.assertEqual(await c.next(), {"type": "starting"})
            await c.send(type="speech_chunk", audio=SAMPLES)
            self.assertEqual(await c.next(), {"type": "error", "code": "message_invalid"})
            with self.assertRaises(ConnectionClosed):
                await c.next()

    async def test_the_door(self):
        async with running(service()) as address:
            root = address.removesuffix(server.PATH)
            for where in ("/", "/health", server.PATH + "/", server.PATH + "?a=1", "/v1/speak"):
                with self.subTest(path=where), self.assertRaises(InvalidStatus) as e:
                    async with connect(root + where):
                        pass
                self.assertEqual(e.exception.response.status_code, 404)
            for origin in ("https://example.com", "null", ""):
                with self.subTest(origin=origin), self.assertRaises(InvalidStatus) as e:
                    async with connect(address, additional_headers={"Origin": origin}):
                        pass
                self.assertEqual(e.exception.response.status_code, 403)
            async with client(address):
                pass

    async def test_a_message_as_large_as_a_reference_sample_is_read(self):
        """It is refused by its code, and not by a closed line: the limit is above it."""
        sample = "A" * 1_280_000
        async with running(service()) as address:
            hello = json.dumps({"type": "hello", "protocol": 1, "reference_sample": sample})
            await self.refused(address, "message_invalid", hello, hello=False)

    def conforms(self, message):
        """Holds one message to its type in voice_v1.py: its fields, their kinds and limits."""
        types = {
            typing.get_args(typing.get_type_hints(t)["type"])[0]: t
            for t in typing.get_args(voice_v1.FromVoiceService)
        }
        shape = types[message["type"]]
        self.assertEqual(set(message), set(shape.__annotations__), message["type"])
        match message["type"]:
            case "transcript":
                low, high = voice_v1.TRANSCRIPT_TEXT_MIN_LENGTH, voice_v1.TRANSCRIPT_TEXT_MAX_LENGTH
                self.assertTrue(low <= len(message["text"]) <= high)
            case "speech_chunk":
                self.assertIs(type(message["utterance"]), int)
                self.assertIs(type(message["last"]), bool)
                pcm = base64.b64decode(message["audio"], validate=True)
                self.assertEqual(len(pcm) % 2, 0)
                self.assertLessEqual(len(pcm), voice_v1.SPEECH_CHUNK_DOWN_AUDIO_MAX_BYTES)
            case "error":
                self.assertIn(message["code"], typing.get_args(voice_v1.ErrorCode))

    async def test_the_messages_are_the_schemas(self):
        seen = set()
        may_load = threading.Event()
        ears = standins.Ears(words="word " * 7000)
        engine = standins.Engine(samples=int(speak.RATE * 2.5))
        it = server.Service(lambda: may_load.wait(10) and ears, lambda: speak.Voice(engine))
        async with running(it) as address, client(address, hello=False) as c:

            async def take():
                message = await c.next()
                self.conforms(message)
                seen.add(message["type"])
                return message

            await c.send(type="hello", protocol=1)
            await take()
            may_load.set()
            await take()
            await c.hear(speech(10))
            await c.hear(silence(10))
            await take()  # 35,000 characters: three transcripts, each within the limit
            await take()
            await take()
            await c.send(type="speech_request", utterance=7, text="Yes.")
            got = [await take() for _ in range(3)]
            self.assertEqual([m["last"] for m in got], [False, False, True])
            self.assertEqual({m["utterance"] for m in got}, {7})
            await c.send(type="hello", protocol=1)
            await take()
        self.assertEqual(seen, {"starting", "ready", "transcript", "speech_chunk", "error"})

    async def test_listening_goes_on_while_speaking(self):
        engine = standins.Engine()
        engine.held.clear()
        self.addCleanup(engine.held.set)
        async with running(service(engine=engine)) as address, client(address) as c:
            await c.send(type="speech_request", utterance=1, text="Yes.")
            await c.hear(speech(10))
            await c.hear(silence(10))
            self.assertEqual(await c.next(2), {"type": "transcript", "text": "hello there"})
            self.assertTrue(engine.begun.is_set())
            engine.held.set()
            self.assertEqual((await c.next())["type"], "speech_chunk")

    async def test_two_connections_take_turns(self):
        """One sentence is made at a time, and a connection that closes takes its waiting
        sentences with it."""
        log = []
        engine = standins.Engine(log)
        engine.held.clear()
        self.addCleanup(engine.held.set)
        async with running(service(engine=engine)) as address, client(address) as other:
            async with client(address) as c:
                await c.send(type="speech_request", utterance=1, text="One.")
                await c.send(type="speech_request", utterance=2, text="Two.")
                self.assertTrue(await c.quiet())
                await other.send(type="speech_request", utterance=1, text="Three.")
                self.assertTrue(await other.quiet())
                self.assertEqual([m[1] for m in log], [("One.",)])
            engine.held.set()
            self.assertEqual((await other.next())["last"], True)
            self.assertEqual([m[1] for m in log], [("One.",), ("Three.",)])
