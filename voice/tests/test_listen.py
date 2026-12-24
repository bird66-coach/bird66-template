import unittest

import numpy as np

import listen
import voice_v1
from standins import FRAME, RATE, Ears, silence, speech

TURN = np.concatenate([speech(20), silence(7)])


def hear(listener, *parts, each=700):
    """Gives the audio in pieces that are no whole frames, as the socket does."""
    audio, out = np.concatenate(parts), []
    for at in range(0, len(audio), each):
        out += listener.hear(audio[at : at + each])
    return out


class Listen(unittest.TestCase):
    def test_a_turn(self):
        ears = Ears(finished=True)
        self.assertEqual(hear(listen.Listener(ears), speech(20), silence(6)), [])
        self.assertEqual(ears.asked, [])
        l = listen.Listener(ears)
        self.assertEqual(hear(l, TURN), ["hello there"])
        self.assertEqual(len(ears.asked), 1)
        self.assertEqual(hear(l, silence(200)), [], "one turn gives one transcript")
        self.assertEqual(hear(l, TURN), ["hello there"], "a second turn is heard")

        ears = Ears(finished=False)
        l = listen.Listener(ears)
        self.assertEqual(hear(l, speech(20), silence(93)), [])
        self.assertEqual(len(ears.asked), 1, "asked once for one pause")
        self.assertEqual(hear(l, silence(1)), ["hello there"], "3.0 s of silence ends it")
        self.assertAlmostEqual(listen.END_FRAMES * FRAME / RATE, 3.0, places=1)
        self.assertEqual(listen.PAUSE_FRAMES * FRAME, int(0.224 * RATE))

        ears = Ears(finished=[False, True])
        got = hear(listen.Listener(ears), speech(20), silence(30), speech(5), silence(7))
        self.assertEqual((got, len(ears.asked)), (["hello there"], 2), "asked again at the next pause")

    def test_what_the_models_are_given(self):
        ears = Ears()
        # Distinct samples, so that what arrives can be compared with what was sent.
        before, said = silence(40), np.arange(1, 12 * RATE + 1, dtype="<i2") // 2 + 1
        said = said[: len(said) - len(said) % FRAME]
        hear(listen.Listener(ears), before, said, silence(7))
        sent = np.concatenate([before, said, silence(7)]).astype(np.float32) / 32768.0
        self.assertEqual(len(ears.asked[0]), 8 * RATE)
        np.testing.assert_array_equal(ears.asked[0], sent[-8 * RATE :])
        turn = ears.read[0]
        np.testing.assert_array_equal(turn, sent[-len(turn) :])
        lead = len(turn) - len(said) - 7 * FRAME
        self.assertTrue(0.5 * RATE <= lead < 0.5 * RATE + FRAME, "the half second before a turn is read with it")

        # A turn over 24 seconds has been read and cut by the time it pauses. The detector
        # still hears its last eight seconds, wherever the cut fell.
        said = np.arange(30 * RATE, dtype=np.int64) % 30_000 + 1
        for name, frames in {"cut just before the pause": 750, "cut a while before": 800}.items():
            for pause in ((), (400,)):
                with self.subTest(name, pause=pause):
                    turn = said[: frames * FRAME].astype("<i2")
                    for at in pause:
                        turn[at * FRAME : (at + 8) * FRAME] = 0
                    ears = Ears(finished=False)
                    hear(listen.Listener(ears), turn, silence(7))
                    self.assertTrue(ears.read, "control: the turn was cut")
                    sent = np.concatenate([turn, silence(7)]).astype(np.float32) / 32768.0
                    np.testing.assert_array_equal(ears.asked[-1], sent[-8 * RATE :])

    def test_no_speech_no_words(self):
        ears = Ears()
        l = listen.Listener(ears)
        self.assertEqual(hear(l, silence(500), speech(7), silence(200), speech(6), silence(100)), [])
        self.assertEqual((ears.read, ears.asked), ([], []), "224 ms of speech is no turn")
        self.assertLessEqual(self.held(l), 0.5 * RATE + FRAME, "only half a second is held before a turn")
        self.assertEqual(hear(l, speech(8), silence(7)), ["hello there"], "256 ms is one")

        # Silence left over from a long turn is speech nobody spoke, and is not read either.
        ears = Ears(finished=False)
        hear(listen.Listener(ears), speech(749), silence(300))
        self.assertTrue(all(a.any() for a in ears.read))

        # Nor is a pause that follows a cut which emptied the held audio, though the speech
        # after the pause is: the next cut falls at that pause (code review).
        for pause in (7, 20, 93):
            with self.subTest(pause=pause):
                ears = Ears(finished=False)
                hear(listen.Listener(ears), speech(750), silence(pause), speech(743), silence(7))
                self.assertEqual([bool(a.any()) for a in ears.read], [True, True])
                self.assertEqual(len(ears.read[1]), 750 * FRAME, "the speech after the pause is read whole")

    def held(self, listener):
        """Every sample the Listener can reach."""
        return sum(self.samples(v) for v in vars(listener).values())

    def samples(self, value):
        if isinstance(value, np.ndarray):
            return value.size
        if isinstance(value, (list, tuple, set)) or type(value).__name__ == "deque":
            return sum(self.samples(v) for v in value)
        if isinstance(value, dict):
            return sum(self.samples(v) for v in value.values())
        return 0

    def test_the_audio_is_dropped(self):
        l = listen.Listener(Ears())
        hear(l, speech(20))
        self.assertGreater(self.held(l), 20 * FRAME - 1, "control: a turn's audio is seen while it is held")
        self.assertEqual(l.hear(silence(7)), ["hello there"])
        self.assertEqual(self.held(l), 0)

        # Ten minutes of speech: unbroken, then with a pause every seven seconds.
        for name, second in {"unbroken": speech(31), "paused": np.concatenate([speech(210), silence(10)])}.items():
            with self.subTest(name):
                l = listen.Listener(Ears(finished=False, words=lambda audio: "word " * (len(audio) // 5000)))
                most, got, sent = 0, [], 0
                while sent < 600 * RATE:
                    got += l.hear(second)
                    sent += len(second)
                    most = max(most, self.held(l))
                got += hear(l, silence(94))
                self.assertLessEqual(most, 32.5 * RATE, "a piece, and the eight seconds before it")
                self.assertGreater(most, 10 * RATE, "control: the audio was seen")
                self.assertTrue(got and all(len(t) <= 16_000 for t in got))

    def test_a_long_turn_is_read_whole_and_in_order(self):
        """Every sample of speech is read once, in order, in pieces of at most 24 seconds."""
        ears = Ears(finished=False)
        said = np.concatenate(
            [np.concatenate([np.full(FRAME * 200, n, "<i2"), silence(8)]) for n in range(1, 13)]
        )
        hear(listen.Listener(ears), said, silence(94))
        self.assertGreater(len(ears.read), 2)
        self.assertTrue(all(len(a) <= 24 * RATE for a in ears.read))
        read = np.concatenate(ears.read) * 32768
        np.testing.assert_array_equal(read[read != 0], said[said != 0])
        for a in ears.read[:-1]:
            self.assertFalse(a[-7 * FRAME :].any(), "a piece is cut at a pause")

    def test_a_turn_of_very_many_words(self):
        """At 15,000 characters the words go, and none is lost."""
        count = iter(range(10**6))
        ears = Ears(finished=False, words=lambda audio: " ".join(f"w{next(count)}" for _ in range(1200)))
        l = listen.Listener(ears)
        got = hear(l, *[speech(750)] * 6, silence(94), each=RATE)
        self.assertGreater(len(got), 1)
        self.assertTrue(all(len(t) <= voice_v1.TRANSCRIPT_TEXT_MAX_LENGTH for t in got))
        self.assertEqual(" ".join(got).split(), [f"w{n}" for n in range(next(count))])
        self.assertEqual(hear(l, silence(94)), [])

        got = hear(listen.Listener(Ears(words="a" * 33_000)), TURN)
        self.assertEqual([len(t) for t in got], [16_000, 16_000, 1_000], "one word too long is cut")

    def test_the_verdict_is_kept_nowhere(self):
        def state(l):
            """Every attribute, sized where it holds audio or words."""
            return {k: len(v) if hasattr(v, "__len__") else v for k, v in vars(l).items()}

        def changed(before, after):
            self.assertEqual(set(before), set(after), "an attribute came or went")
            return {k for k in before if before[k] != after[k]}

        # The frame on which the detector is asked and says no. What it may change, and why:
        frame = {
            "_frames": "the frame itself",
            "_held": "the frame's length",
            "_silence": "one more frame of silence",
            "_cut": "the pause is long enough to cut a long turn at",
            "_cut_spoken": "whether the audio before that pause has speech in it",
        }
        ears = Ears(finished=False)
        l = listen.Listener(ears)
        hear(l, speech(20), silence(6), each=FRAME)
        before = state(l)
        l.hear(silence(1))
        self.assertEqual(len(ears.asked), 1)
        self.assertEqual(changed(before, state(l)), set(frame))
        self.assertEqual(state(l)["_silence"], 7)

        # After a whole turn, whichever way it ended, nothing is left of it.
        for finished, pause in ((True, 7), (False, 94)):
            with self.subTest(finished=finished):
                ears = Ears(finished=finished)
                l = listen.Listener(ears)
                before = state(l)
                self.assertEqual(hear(l, speech(20), silence(pause), each=FRAME), ["hello there"])
                self.assertEqual(len(ears.asked), 1)
                self.assertEqual(changed(before, state(l)), set())

    def test_an_empty_transcript_is_not_sent(self):
        for words in ("", "<unk>", " <unk><unk> ", ".", "... ?", "\n"):
            with self.subTest(words=words):
                self.assertEqual(hear(listen.Listener(Ears(words=words)), TURN), [])
        self.assertEqual(hear(listen.Listener(Ears(words="Yes <unk> I did.")), TURN), ["Yes I did."])
        self.assertEqual(hear(listen.Listener(Ears(words="7")), TURN), ["7"])
