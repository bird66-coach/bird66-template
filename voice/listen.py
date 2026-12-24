"""Listening: a member's audio in, the words of each finished turn out, and nothing kept.

Three models take part. The speech detector (Silero VAD) says of each 32 ms whether it is
speech. The end-of-turn detector (Smart Turn) says of a pause whether the member has finished,
yes or no. The recogniser (Parakeet, on onnx-asr) turns a turn's audio into words.

One Listener serves one connection and holds the only copy of the member's audio. The audio is
dropped as soon as it has been read, but for the last eight seconds of a turn still going on:
the end-of-turn detector may hear those again, and they go when the turn ends. The end-of-turn
answer is used on the line that asks for it and kept nowhere: it is in no field, no message and
no log. Nothing here works out anything about the member (AD-7; FR-15, FR-17).

Time is counted in samples, never by a clock.
"""

import collections
import itertools
import pathlib
from collections.abc import Callable

import numpy as np

import voice_v1

# Every number here is provisional and unmeasured on real speech. Story 5.12 sets them.
SPEECH = 0.5  # the speech detector's own scale: a frame at or above this is speech
FINISHED = 0.5  # the end-of-turn detector's own scale: above this the member has finished
OPEN_FRAMES = 8  # frames of speech in a row that open a turn: 256 ms
BEFORE_SECONDS = 0.5  # the audio kept from before a turn opens
PAUSE_FRAMES = 7  # frames of silence after which the end-of-turn detector is asked: 224 ms
END_FRAMES = 94  # frames of silence that end a turn whatever it answered: 3.0 s
TURN_CONTEXT_SECONDS = 8  # the most the end-of-turn detector hears: its model's own window
PIECE_SECONDS = 24  # the longest audio given to the recogniser at once
FULL_TURN_CHARACTERS = 15_000  # the words after which a turn is sent though it goes on

RATE = voice_v1.SPEECH_CHUNK_UP_AUDIO_SAMPLE_RATE
FRAME = 512  # samples: what the speech detector reads at a time at 16 kHz, 32 ms
BEFORE = int(BEFORE_SECONDS * RATE)
TURN_CONTEXT = TURN_CONTEXT_SECONDS * RATE
PIECE = PIECE_SECONDS * RATE

UNKNOWN = "<unk>"  # what the recogniser writes for a sound it has no word for


class Ears:
    """The three models, shared by every connection. `detector` makes one connection's own
    speech detector, which carries state from frame to frame."""

    def __init__(
        self,
        detector: Callable[[], Callable[[np.ndarray], float]],
        finished: Callable[[np.ndarray], bool],
        recognise: Callable[[np.ndarray], str],
    ):
        self.detector = detector
        self.finished = finished
        self.recognise = recognise


class Listener:
    """One connection's listening. `hear` takes the next audio and gives the transcripts that
    it finished, most often none."""

    def __init__(self, ears: Ears):
        self._ears = ears
        self._detect = ears.detector()
        self._rest = np.empty(0, np.float32)  # less than a frame, waiting for the rest of it
        self._frames: collections.deque[np.ndarray] = collections.deque()  # the audio held
        self._held = 0  # samples in _frames
        self._tail: list[np.ndarray] = []  # of the open turn, its last frames already read
        self._open = False  # a turn is open
        self._run = 0  # frames of speech in a row, before a turn opens
        self._silence = 0  # frames of silence in a row, inside a turn
        self._spoken = False  # the audio held has speech in it
        self._cut = 0  # frames up to the end of the last pause: where a long turn is cut
        self._cut_spoken = False  # the audio up to _cut has speech in it
        self._words = ""  # the words of the open turn already read

    def hear(self, samples: np.ndarray) -> list[str]:
        """Takes 16-bit samples at 16 kHz."""
        audio = np.concatenate([self._rest, samples.astype(np.float32) / 32768.0])
        whole = len(audio) - len(audio) % FRAME
        self._rest = audio[whole:].copy()
        out: list[str] = []
        for at in range(0, whole, FRAME):
            out += self._frame(audio[at : at + FRAME].copy())
        return out

    def _frame(self, frame: np.ndarray) -> list[str]:
        speech = self._detect(frame) >= SPEECH
        self._frames.append(frame)
        self._held += FRAME
        if not self._open:
            self._wait(speech)
            return []

        if speech:
            self._silence = 0
            self._spoken = True
        else:
            self._silence += 1
            if self._silence >= PAUSE_FRAMES:
                # Where a long turn may be cut, and whether the audio before it has speech: what
                # follows the pause says nothing about what came before it.
                self._cut, self._cut_spoken = len(self._frames), self._spoken
        if self._silence == PAUSE_FRAMES and self._ears.finished(self._last(TURN_CONTEXT)):
            return self._end()
        if self._silence >= END_FRAMES:
            return self._end()
        if self._held + FRAME > PIECE:
            return self._read_a_piece()
        return []

    def _wait(self, speech: bool) -> None:
        """Before a turn: holds half a second, and the frames of speech that may open one."""
        self._run = self._run + 1 if speech else 0
        if self._run >= OPEN_FRAMES:
            self._open, self._run = True, 0
            self._silence, self._spoken, self._cut = 0, True, 0
            return
        while self._held - FRAME >= BEFORE + self._run * FRAME:
            self._frames.popleft()
            self._held -= FRAME

    def _last(self, samples: int) -> np.ndarray:
        """The end of the turn's audio, with what was read before a long turn was cut."""
        frames: list[np.ndarray] = []
        for frame in reversed([*self._tail, *self._frames]):
            frames.append(frame)
            if len(frames) * FRAME >= samples:
                break
        return np.concatenate(frames[::-1])[-samples:]

    def _read(self, frames: int, spoken: bool) -> None:
        """Reads the first `frames` of the audio held into words, and drops them. Audio with no
        speech in it (`spoken`) is dropped unread: the recogniser invents words for silence."""
        audio = [self._frames.popleft() for _ in range(frames)]
        self._held -= frames * FRAME
        self._cut, self._cut_spoken = 0, False
        if spoken:
            words = " ".join(self._ears.recognise(np.concatenate(audio)).replace(UNKNOWN, " ").split())
            self._words = f"{self._words} {words}".strip()

    def _read_a_piece(self) -> list[str]:
        """A long turn: reads up to its last pause or, with none, all that is held."""
        cut = self._cut or len(self._frames)
        spoken = self._cut_spoken if self._cut else self._spoken
        self._tail = [*self._tail, *itertools.islice(self._frames, cut)][-TURN_CONTEXT // FRAME :]
        self._read(cut, spoken)
        # What is left after a pause that has ended is speech. After any other cut nothing is
        # left, and the turn has speech in it again when the detector next hears some.
        self._spoken = bool(self._frames)
        if len(self._words) < FULL_TURN_CHARACTERS:
            return []
        return self._send()

    def _end(self) -> list[str]:
        self._read(len(self._frames), self._spoken)
        self._open, self._silence, self._spoken = False, 0, False
        self._tail = []
        return self._send()

    def _send(self) -> list[str]:
        """The words so far as transcripts, each within the schema's limit, or none when there
        is no letter or digit in them."""
        words, self._words = self._words, ""
        out = []
        while words:
            at = len(words)
            if at > voice_v1.TRANSCRIPT_TEXT_MAX_LENGTH:
                at = words.rfind(" ", 1, voice_v1.TRANSCRIPT_TEXT_MAX_LENGTH + 1)
                if at < 0:
                    at = voice_v1.TRANSCRIPT_TEXT_MAX_LENGTH
            part, words = words[:at], words[at:].lstrip()
            if any(c.isalnum() for c in part):
                out.append(part)
        return out


def load(weights: pathlib.Path, device: str) -> Ears:
    """The three real models. `weights` is the directory fetch_weights.py filled."""
    import onnxruntime
    import torch

    # Importing silero_vad sets torch to one thread, for the whole process.
    threads = torch.get_num_threads()
    import silero_vad

    torch.set_num_threads(threads)

    import onnx_asr
    from transformers import WhisperFeatureExtractor

    cuda = device == "cuda"
    if cuda:
        onnxruntime.preload_dlls()
    cpu = "CPUExecutionProvider"
    providers = ["CUDAExecutionProvider", cpu] if cuda else [cpu]

    def took(session: onnxruntime.InferenceSession, what: str) -> onnxruntime.InferenceSession:
        # onnxruntime falls back to the processor without failing, so the provider is read back.
        if session.get_providers()[0] != providers[0]:
            raise RuntimeError(f"{what} runs on {session.get_providers()[0]}, want {providers[0]}")
        return session

    def detector() -> Callable[[np.ndarray], float]:
        model = silero_vad.load_silero_vad(onnx=True)  # on the processor, by its own choice
        return lambda frame: float(model(torch.from_numpy(frame), RATE))

    detector()  # fails here, while loading, if it cannot be made

    directory = weights / "recogniser"
    if not directory.is_dir():
        # onnx-asr downloads, at no revision, when the directory it is given is not there.
        raise FileNotFoundError(f"{directory} is not a directory")
    recogniser = onnx_asr.load_model(
        "nemo-parakeet-tdt-0.6b-v2",
        directory,
        quantization=None if cuda else "int8",
        providers=providers,
    )
    took(recogniser.asr._encoder, "the recogniser")
    took(recogniser.asr._decoder_joint, "the recogniser's decoder")

    options = onnxruntime.SessionOptions()
    options.inter_op_num_threads = 1
    model = weights / "end-of-turn" / f"smart-turn-v3.2-{'gpu' if cuda else 'cpu'}.onnx"
    end_of_turn = took(onnxruntime.InferenceSession(model, options, providers=providers), "the end-of-turn detector")
    features = WhisperFeatureExtractor(chunk_length=TURN_CONTEXT_SECONDS)

    def finished(audio: np.ndarray) -> bool:
        padded = np.pad(audio, (TURN_CONTEXT - len(audio), 0))  # at the front: its model's habit
        heard = features(
            padded,
            sampling_rate=RATE,
            return_tensors="np",
            padding="max_length",
            max_length=TURN_CONTEXT,
            truncation=True,
            do_normalize=True,
        ).input_features.astype(np.float32)
        return bool(end_of_turn.run(None, {"input_features": heard})[0].item() > FINISHED)

    return Ears(detector, finished, lambda audio: recogniser.recognize(audio, sample_rate=RATE))
