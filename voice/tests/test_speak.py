import pathlib
import sys
import types
import unittest
from unittest import mock

import numpy as np

import speak
import standins
from standins import client, running, service, silence, speech

LONG = " ".join(f"This is sentence number {n}, and it says nothing much at all." for n in range(1, 41))


def voice(log, **k):
    return speak.Voice(standins.Engine(log, **k))


class Speak(unittest.IsolatedAsyncioTestCase):
    async def test_every_utterance_is_marked(self):
        log = []
        with standins.marker(standins.Marker(log)):
            async with running(service(engine=standins.Engine(log))) as address, client(address) as c:
                for n, text in enumerate(("Yes.", LONG), 1):
                    log.clear()
                    await c.send(type="speech_request", utterance=n, text=text)
                    want = len(speak.cut(text))
                    # The mark is there before the first chunk is, and on every sample.
                    got = [await c.next()]
                    self.assertEqual([m[0] for m in log[:2]], ["make", "mark"])
                    while not got[-1]["last"]:
                        got.append(await c.next())
                    self.assertEqual([m[0] for m in log], ["make", "mark"] * want)
                    self.assertEqual(len(got), want)
                    for m in got:
                        pcm = np.frombuffer(standins.base64.b64decode(m["audio"]), "<i2")
                        self.assertTrue((pcm == int(0.75 * 32767)).all(), "a sample left unmarked")

    def test_the_engine_marks_nothing_itself(self):
        """load() takes the engine's own marker out, and mark() uses the one it made."""
        engine = mock.Mock(sr=speak.RATE)
        engine.watermarker = own = mock.Mock()
        made = standins.Marker()
        modules = {
            "perth": types.SimpleNamespace(PerthImplicitWatermarker=lambda: made),
            "chatterbox": types.ModuleType("chatterbox"),
            "chatterbox.tts_turbo": types.SimpleNamespace(
                ChatterboxTurboTTS=types.SimpleNamespace(from_local=lambda weights, device: engine)
            ),
        }
        with mock.patch.dict(sys.modules, modules), standins.marker(None):
            speak.load(pathlib.Path("/weights"), "cpu")
            self.assertIsNot(engine.watermarker, own)
            audio = np.zeros(8, np.float32)
            self.assertIs(engine.watermarker.apply_watermark(audio, sample_rate=speak.RATE), audio)
            speak.mark(audio)
            self.assertEqual(made.log, [("mark", 8)])
            engine.sr = 16000
            with self.assertRaises(RuntimeError):
                speak.load(pathlib.Path("/weights"), "cpu")

    async def test_the_voice_is_never_given_audio(self):
        """Over a whole session, on load()'s own code: the reference is set once, before the
        first connection, from the stock sample, and every later call holds text alone."""
        calls = []
        wave = mock.Mock()  # a tensor of one row, as the engine gives
        wave.squeeze.return_value.numpy.return_value = np.zeros(2400, np.float32)

        class Engine:
            sr = speak.RATE
            watermarker = None

            def prepare_conditionals(self, *args, **kwargs):
                calls.append(("reference", args, kwargs))

            def generate(self, *args, **kwargs):
                calls.append(("text", args, kwargs))
                return wave

        modules = {
            "perth": types.SimpleNamespace(PerthImplicitWatermarker=standins.Marker),
            "chatterbox": types.ModuleType("chatterbox"),
            "chatterbox.tts_turbo": types.SimpleNamespace(
                ChatterboxTurboTTS=types.SimpleNamespace(from_local=lambda weights, device: Engine())
            ),
        }
        with mock.patch.dict(sys.modules, modules), standins.marker(None):
            it = standins.server.Service(standins.Ears, lambda: speak.load(pathlib.Path("/weights"), "cpu"))
            async with running(it) as address:
                async with client(address):
                    pass
                stock = pathlib.Path(speak.__file__).resolve().parent / "voices" / "stock.wav"
                self.assertEqual(calls, [("reference", (str(stock),), {})])
                self.assertTrue(stock.is_file())
                calls.clear()
                async with client(address) as c:
                    for n in (1, 2):
                        await c.hear(speech(40))
                        await c.hear(silence(10))
                        self.assertEqual((await c.next())["type"], "transcript")
                        await c.send(type="speech_request", utterance=n, text="Tell me more.")
                        self.assertTrue((await c.next())["last"])
        self.assertEqual(calls, [("text", ("Tell me more.",), {})] * 2)

    async def test_long_and_empty_texts(self):
        texts = {
            "sentences": LONG,
            "no sentence": "one two three, " * 100,
            "no comma": "word " * 300,
            "no space": "a" * 1000,
            "quotes": 'He said "it is done." ' * 60,
            "exactly one piece": "a" * speak.PIECE_CHARACTERS,
            "one more": "a" * (speak.PIECE_CHARACTERS + 1),
        }
        for name, text in texts.items():
            with self.subTest(name):
                pieces = speak.cut(text)
                self.assertEqual("".join(pieces), text)
                self.assertTrue(all(0 < len(p) <= speak.PIECE_CHARACTERS for p in pieces))
        self.assertEqual(speak.PIECE_CHARACTERS, 400)
        self.assertTrue(all(p.rstrip().endswith(".") for p in speak.cut(LONG)))
        self.assertTrue(all(p.rstrip().endswith(",") for p in speak.cut(texts["no sentence"])[:-1]))
        self.assertTrue(all(p.endswith(" ") for p in speak.cut(texts["no comma"])))
        self.assertEqual(len(speak.cut(texts["exactly one piece"])), 1)

        log = []
        with standins.marker(standins.Marker(log)):
            engine = standins.Engine(log)
            async with running(service(engine=engine)) as address, client(address) as c:
                for n, text in enumerate((" ", "...", "?! —", "\n"), 1):
                    with self.subTest(text):
                        await c.send(type="speech_request", utterance=n, text=text)
                        self.assertEqual(
                            await c.next(), {"type": "speech_chunk", "utterance": n, "last": True, "audio": ""}
                        )
                self.assertEqual(log, [], "the engine was called for a text with nothing to speak")

                # A piece with nothing to speak in it is no call either, at the end or not.
                await c.send(type="speech_request", utterance=9, text="a" * 399 + ". " + "." * 500)
                self.assertTrue((await c.next())["last"])
                self.assertEqual([m[0] for m in log], ["make", "mark"])

                # An engine that makes no sound still ends the sentence.
                engine.samples = 0
                await c.send(type="speech_request", utterance=10, text="Yes.")
                self.assertEqual((await c.next())["last"], True)
