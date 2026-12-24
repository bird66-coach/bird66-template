"""Checks a built image of the voice service by holding one session with it, then looking in the
container for anything it kept (FR-8, FR-11, FR-15, FR-17; CCR-05; AD-7, AD-22, AD-28).

    python3 -I voice/check/smoke.py IMAGE [docker run arguments ...]

IMAGE is the processor build (`docker build --target cpu`): its packages are held to
requirements-cpu.txt. It needs Python and Docker, and nothing else. It exits 0 when all is well; 1 with a finding;
and 2 when it could not run, or when something it planted was not found, which means that its
own reading is broken. Anything after IMAGE goes to every `docker run`, so a changed file can
be mounted over the image's own to see the check fail.
"""

import base64
import json
import pathlib
import re
import secrets
import subprocess
import sys
import threading
import time

VOICE = pathlib.Path(__file__).resolve().parent.parent

TESTS_AT_LEAST = 34  # the unit tests there are; raise it with them
# The recogniser's package at 0.10.2, the last release that carries no speaker model: how many
# source files it has, and the SHA-256 of their sorted paths, one to a line. No name is written
# here, since the dependency scan reads this file too.
RECOGNISER_FILES = (19, "c282edc40ca44a19625afdca7a30db92d4ec968a9509170c23acc7fe2753f31d")

# The detector's own scale of 0 to 1. In 140 utterances made on 25 December 2026 it read 0.97 or
# more on every marked one of a few words, once 0.70 on the single word (under a second of
# audio tells it less), and up to 0.65 on the same audio before the mark.
MARKED = 0.9  # at least, on every piece of the texts of more than a word
MARKED_ONE_WORD = 0.5  # at least, on the text of one word
UNMARKED = 0.8  # under, on the control
WORDS_HEARD = 0.9  # of the passage, in order
CHUNK_BYTES = 48_000
READY = re.compile(rb"^voice: ready, on \w+, in [\d.]+ s\n", re.M)


class Finding(Exception):
    """The image does not do what it must."""


class CannotRun(Exception):
    """The check could not be made, or cannot be trusted."""


def docker(*args: str, stdin: bytes | None = None, ok: bool = True) -> subprocess.CompletedProcess:
    try:
        r = subprocess.run(["docker", *args], input=stdin, capture_output=True)
    except OSError as e:
        raise CannotRun(f"docker could not be run: {e}") from e
    if ok and r.returncode:
        raise CannotRun(f"docker {args[0]} exited {r.returncode}: {r.stderr.decode(errors='replace')[-2000:]}")
    return r


def say(line: str) -> None:
    print(f"smoke: {line}", flush=True)


# Step 1: the unit tests, inside the image.


def unit_tests(image: str, extra: list[str]) -> None:
    r = docker(
        "run", "--rm", "--network", "none", "-v", f"{VOICE / 'tests'}:/app/tests:ro", *extra, image,
        "python", "-m", "unittest", "discover", "-s", "tests", ok=False,
    )  # fmt: skip
    said = (r.stdout + r.stderr).decode(errors="replace")
    if r.returncode == 125:
        raise CannotRun(f"the image could not be run: {said[-2000:]}")
    lines = [line for line in said.splitlines() if line.strip()]
    ran = re.search(r"^Ran (\d+) tests? in", said, re.M)
    if r.returncode or not lines or lines[-1] != "OK":  # "OK (skipped=1)" is not OK
        raise Finding(f"the unit tests did not pass in the image:\n{said[-6000:]}")
    if not ran or int(ran[1]) < TESTS_AT_LEAST:
        raise Finding(f"{ran[1] if ran else 'no'} unit tests ran, want at least {TESTS_AT_LEAST}")
    say(f"{ran[1]} unit tests pass in the image")


# Step 2: what is installed.

PACKAGES = """
import hashlib, importlib.metadata, importlib.util, json, pathlib
root = pathlib.Path(importlib.util.find_spec("onnx_asr").origin).parent
paths = sorted(p.relative_to(root).as_posix() for p in root.rglob("*.py"))
print(json.dumps({
    "packages": sorted([d.metadata["Name"], d.version] for d in importlib.metadata.distributions()),
    "files": [len(paths), hashlib.sha256("\\n".join(paths).encode()).hexdigest()],
}))
"""


def packages(image: str, extra: list[str]) -> None:
    def key(name: str) -> str:
        return re.sub(r"[-_.]+", "-", name).lower()

    lock = (VOICE / "requirements-cpu.txt").read_text("utf-8")
    want = {(key(n), v) for n, v in re.findall(r"^([A-Za-z0-9][\w.-]*)==(\S+)", lock, re.M)}
    if not want:
        raise CannotRun("the lock names no package: its reading has failed")
    r = json.loads(docker("run", "--rm", "--network", "none", *extra, image, "python", "-c", PACKAGES).stdout)
    got = {(key(n), v) for n, v in r["packages"]}
    if got != want:
        raise Finding(f"the image's packages are not the lock's: only in the image {sorted(got - want)}, only in the lock {sorted(want - got)}")
    if tuple(r["files"]) != RECOGNISER_FILES:
        raise Finding(f"the recogniser's package holds {r['files']}, want {list(RECOGNISER_FILES)}")
    say(f"the image holds the lock's {len(want)} packages and no other, and the recogniser's package is the one pinned")


# Step 3 to 5: one session.


class Container:
    """The service, on a network with no route out."""

    def __init__(self, image: str, extra: list[str]):
        self.image, self.extra = image, extra
        self.name = f"voice-smoke-{secrets.token_hex(4)}"

    def __enter__(self) -> "Container":
        docker("network", "create", "--internal", self.name)
        try:
            docker(
                "run", "-d", "--name", self.name, "--network", self.name, "--network-alias", "voice",
                *self.extra, self.image,
            )  # fmt: skip
        except CannotRun:
            self.__exit__()
            raise
        return self

    def __exit__(self, *_) -> None:
        docker("rm", "-f", f"{self.name}-probe", ok=False)
        docker("rm", "-f", self.name, ok=False)
        docker("network", "rm", self.name, ok=False)

    def running(self) -> bool:
        return docker("inspect", "-f", "{{.State.Running}}", self.name, ok=False).stdout.strip() == b"true"

    def log(self) -> bytes:
        # Into one pipe: read apart, what went to standard error would seem to follow the rest.
        r = subprocess.run(["docker", "logs", self.name], stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
        if r.returncode:
            raise CannotRun(f"docker logs exited {r.returncode}: {r.stdout.decode(errors='replace')[-2000:]}")
        return r.stdout

    def run(self, script: str, stdin: object, user: str) -> object:
        """Runs a script inside the container, writing no file, with one JSON value in and one
        out."""
        r = docker(
            "exec", "-i", "-u", user, self.name, "python", "-I", "-B", "-c", script, stdin=json.dumps(stdin).encode()
        )
        return json.loads(r.stdout or b"null")

    def probe(self) -> subprocess.Popen:
        return subprocess.Popen(
            [
                "docker", "run", "--rm", "-i", "--name", f"{self.name}-probe", "--network", self.name,
                "-v", f"{VOICE / 'check'}:/app/check:ro", *self.extra, self.image,
                "python", "check/probe.py", "ws://voice:8081/v1/voice",
            ],
            stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.PIPE,
        )  # fmt: skip


def line_from(probe: subprocess.Popen, what: str) -> dict:
    line = probe.stdout.readline()
    if not line:
        probe.wait()
        raise Finding(f"the probe ended before {what}:\n{probe.stderr.read().decode(errors='replace')[-4000:]}")
    return json.loads(line)


def words(text: str) -> list[str]:
    return re.sub(r"[^\w\s']", " ", text.lower()).split()


def in_order(want: list[str], got: list[str]) -> int:
    """How many of the words wanted were heard, in their order."""
    row = [0] * (len(got) + 1)
    for w in want:
        before = row[:]
        for j, g in enumerate(got):
            row[j + 1] = before[j] + 1 if w == g else max(before[j + 1], row[j])
    return row[-1]


def judge(found: dict) -> None:
    want, got = words(found["passage"]), words(" ".join(found["heard"]))
    n = in_order(want, got)
    if n < WORDS_HEARD * len(want):
        raise Finding(f"the service heard {n} of the passage's {len(want)} words in order: {found['heard']}")
    say(f"heard {n} of {len(want)} words in order, in {len(found['heard'])} transcripts, {found['heard_in']:.1f} s after they were sent")
    if (texts := len({s["name"] for s in found["spoke"] if not s["again"]})) != 4:
        raise CannotRun(f"the probe asked for {texts} texts, want 4")
    for s in found["spoke"]:
        name, sizes = s["name"], s["sizes"]
        if set(s["utterances"]) != {s["utterance"]}:
            raise Finding(f"{name}: the chunks carry the numbers {s['utterances']}, want {s['utterance']}")
        if s["lasts"] != [False] * (len(sizes) - 1) + [True]:
            raise Finding(f"{name}: `last` is {s['lasts']}")
        if not all(0 < b <= CHUNK_BYTES and b % 2 == 0 for b in sizes):
            raise Finding(f"{name}: the chunks hold {sizes} bytes")
        # Only the piece count may be asked for again, and only when two pieces ran together.
        if len(s["marks"]) != s["want_pieces"] and not (s["again"] and 0 < len(s["marks"]) < s["want_pieces"]):
            raise Finding(f"{name}: {len(s['marks'])} pieces were spoken, want {s['want_pieces']}")
        floor = MARKED if " " in s["text"] else MARKED_ONE_WORD
        if min(s["marks"]) < floor:
            raise Finding(f"{name}: the mark reads {s['marks']}, want {floor} or more on every piece")
        seconds = sum(sizes) / 48_000
        say(
            f"spoke {name!r}, {len(s['text'])} characters: {seconds:.2f} s of audio in {s['seconds']:.2f} s, "
            f"{s['seconds'] / seconds:.2f} times its length, the first piece after {s['first_seconds']:.2f} s; "
            f"the mark reads {', '.join(f'{m:.2f}' for m in s['marks'])}"
        )
    if max(s["want_pieces"] for s in found["spoke"]) < 2:
        raise CannotRun("no text was long enough to be spoken in two pieces")


# Step 7: what the container holds afterwards.

# Every file of the paths given, and every one under /tmp and /dev/shm, with its size and hash.
# `docker diff` does not see a tmpfs, and /dev/shm is one.
HASHES = """
import hashlib, json, os, sys
paths = set(json.load(sys.stdin))
for top in ("/tmp", "/dev/shm"):
    for where, dirs, files in os.walk(top):
        paths.update(os.path.join(where, n) for n in dirs + files)
out = {}
for p in sorted(paths):
    if os.path.isfile(p) and not os.path.islink(p):
        body = open(p, "rb").read()
        out[p] = [len(body), hashlib.sha256(body).hexdigest()]
    else:
        out[p] = "gone" if not os.path.lexists(p) else "no file"
json.dump(out, sys.stdout)
"""

# Which of the needles each file holds.
SEARCH = """
import base64, json, os, sys
asked = json.load(sys.stdin)
needles = [(kind, base64.b64decode(n)) for kind, n in asked["needles"]]
out = []
for p in asked["paths"]:
    if os.path.isfile(p):
        body = open(p, "rb").read()
        folded = body.lower()
        for kind in sorted({k for k, n in needles if n in (folded if k == "words" else body)}):
            out.append([p, kind])
json.dump(out, sys.stdout)
"""

# Writes the plants as the service's own user, and a line to the descriptor the service kept.
PLANT = """
import base64, json, os, sys
import numpy as np
asked = json.load(sys.stdin)
for path, body in asked["files"].items():
    with open(path, "wb") as f:
        f.write(base64.b64decode(body))
for path, body in asked["floats"].items():  # as listen.py makes them, not as the check does
    with open(path, "wb") as f:
        f.write((np.frombuffer(base64.b64decode(body), "<i2").astype(np.float32) / 32768.0).tobytes())
for fd in os.listdir("/proc/1/fd"):
    if os.readlink("/proc/1/fd/" + fd).startswith("pipe:"):
        with open("/proc/1/fd/" + fd, "w") as f:
            f.write(asked["line"] + "\\n")
json.dump(True, sys.stdout)
"""


def needles_of(found: dict) -> list[tuple[str, bytes]]:
    """What to look for: every run of four words sent or heard, and pieces of the audio sent
    and heard as 16-bit samples, as 32-bit floats and in base64."""
    out: set[tuple[str, bytes]] = set()
    for text in [*found["heard"], *(s["text"] for s in found["spoke"])]:
        run = text.lower().split()
        for at in range(max(1, len(run) - 3)):
            if len(phrase := " ".join(run[at : at + 4])) >= 12:
                out.add(("words", phrase.encode()))
    for encoded in [found["sent"], *(s["audio"] for s in found["spoke"])]:
        pcm = base64.b64decode(encoded)
        for at in range(0, len(pcm) - 48, 9_600):
            piece = pcm[at : at + 48]
            if len(set(piece)) < 16:
                continue  # near silence: any file may hold it
            out.add(("samples", piece))
            whole = [int.from_bytes(piece[i : i + 2], "little", signed=True) for i in range(0, 48, 2)]
            out.add(("samples", as_floats(whole)))
            for shift in range(3):  # base64 of a stream depends on where in three bytes it starts
                out.add(("samples", base64.b64encode(piece[shift : shift + 45])[:56]))
    if len(out) < 100:
        raise CannotRun(f"only {len(out)} things to search for: the session's own record is not what it should be")
    return sorted(out)


def as_floats(samples: list[int]) -> bytes:
    import struct

    return struct.pack(f"<{len(samples)}f", *(s / 32768 for s in samples))


class Reading:
    """What the container holds, against what it held when it became ready."""

    def __init__(self, it: Container):
        self.it = it
        self.before = self.files()
        self.needles: list[tuple[str, bytes]] = []

    def files(self) -> dict:
        diff = docker("diff", self.it.name).stdout.decode().splitlines()
        changed = [line.split(" ", 1)[1] for line in diff if line[:1] in "ACD"]
        return self.it.run(HASHES, changed, "0")

    def findings(self) -> list[str]:
        """Every trace of the session. The same reading is made with the plants in place."""
        out = []
        after = self.files()
        for p in sorted(set(self.before) | set(after)):
            if self.before.get(p) != after.get(p):
                out.append(f"{p} changed after ready: {self.before.get(p)}, then {after.get(p)}")
        encoded = [(kind, base64.b64encode(n).decode()) for kind, n in self.needles]
        for p, kind in self.it.run(SEARCH, {"paths": sorted(after), "needles": encoded}, "0"):
            out.append(f"{p} holds {kind} of the session")
        log = self.it.log()
        ready = READY.search(log)
        if not ready:
            raise CannotRun("the log lost its ready line")
        if after_ready := log[ready.end() :]:
            out.append(f"the log goes on after the ready line, with {len(after_ready)} bytes")
        if any(kind == "words" and n in log.lower() for kind, n in self.needles):
            out.append("the log holds words of the session")
        return out


def end_with_the_service(it: Container, probe: subprocess.Popen) -> None:
    """The probe waits for the service for as long as it takes, so one that has ended must end
    the probe too: again and again, since the probe's container may not be there yet. No time
    limit is set here: the job's own is the limit."""
    while probe.poll() is None:
        if not it.running():
            docker("rm", "-f", f"{it.name}-probe", ok=False)
        time.sleep(2)


def session(image: str, extra: list[str]) -> None:
    with Container(image, extra) as it:
        try:
            hold(it)
        except Finding as e:
            log = it.log().decode(errors="replace")
            raise Finding(f"{e}\nthe service {'runs' if it.running() else 'has ended'}, and its log reads:\n{log[-4000:]}") from None


def hold(it: Container) -> None:
    probe = it.probe()
    threading.Thread(target=end_with_the_service, args=(it, probe), daemon=True).start()
    state = line_from(probe, "the service answered hello")
    while state.get("state") != "ready":
        if state.get("state") != "starting":
            raise Finding(f"the service answered hello with {state}")
        state = line_from(probe, "ready")
    ready = READY.search(it.log())
    if not ready:
        raise Finding("the service answered ready and its log has no ready line")
    say(f"with no route out: {ready[0].decode().strip()}")

    reading = Reading(it)
    probe.stdin.write(b"go\n")
    probe.stdin.flush()
    found = line_from(probe, "the session was over")
    probe.communicate()
    reading.needles = needles_of(found)
    if not it.running():
        raise Finding("the service ended with the session")
    # Read before judging: a fault of either kind is worth knowing by its own name.
    kept = reading.findings()
    if kept:
        raise Finding("the session left something behind:\n  " + "\n  ".join(kept))
    judge(found)
    say(f"the container holds nothing of the session: {len(reading.before)} paths and the log read, {len(reading.needles)} things searched for")
    plants(it, reading, found)


# Step 8: the plants.


def plants(it: Container, reading: Reading, found: dict) -> None:
    """One plant for each form the search knows: words, and the samples as 16-bit PCM, as the
    32-bit floats listen.py holds, and as the base64 of the message. The floats are made in the
    container by listen.py's own arithmetic, not by the check's, so that a check whose float
    form drifts from the service's is shown up here."""
    text = found["spoke"][-1]["text"]
    audio = found["spoke"][-1]["audio"]
    where = {
        "/home/service/planted-words": base64.b64encode(text.encode()).decode(),
        "/dev/shm/planted-samples": audio,
        "/home/service/planted-base64": base64.b64encode(found["sent"].encode()).decode(),
    }
    user = docker("inspect", "-f", "{{.Config.User}}", it.name).stdout.decode().strip()
    it.run(PLANT, {"files": where, "floats": {"/dev/shm/planted-floats": found["sent"]}, "line": "a planted line"}, user)
    time.sleep(1)  # the log is written by Docker, not by the container
    got = reading.findings()
    for want in (
        "/home/service/planted-words changed after ready",
        "/home/service/planted-words holds words",
        "/dev/shm/planted-samples changed after ready",
        "/dev/shm/planted-samples holds samples",
        "/dev/shm/planted-floats changed after ready",
        "/dev/shm/planted-floats holds samples",
        "/home/service/planted-base64 changed after ready",
        "/home/service/planted-base64 holds samples",
        "the log goes on after the ready line",
    ):
        if not any(line.startswith(want) for line in got):
            raise CannotRun(f"a plant was not found: no line says {want!r} in {got}")
    say("the planted words, samples in each of their three forms, and log line were each found by the same reading")


def control(image: str, extra: list[str]) -> None:
    """The detector must read low on the same voice when nothing marked it: made in a container
    of its own, after the service's has gone, since each holds the whole voice in memory."""
    r = docker(
        "run", "--rm", "--network", "none", "-v", f"{VOICE / 'check'}:/app/check:ro", *extra, image,
        "python", "check/probe.py", "-control",
    )  # fmt: skip
    got = json.loads(r.stdout)["control"]
    if got >= UNMARKED:
        raise CannotRun(f"the detector reads {got:.2f} on audio nothing marked, want under {UNMARKED}: it tells nothing")
    say(f"the control, the same voice with the mark left out, reads {got:.2f}")


def main(args: list[str]) -> int:
    if not args or args[0].startswith("-"):
        print(__doc__, file=sys.stderr)
        return 2
    image, extra = args[0], args[1:]
    started = time.monotonic()
    try:
        unit_tests(image, extra)
        packages(image, extra)
        session(image, extra)
        control(image, extra)
    except Finding as e:
        say(f"FINDING: {e}")
        return 1
    except CannotRun as e:
        say(f"COULD NOT RUN: {e}")
        return 2
    say(f"passed in {time.monotonic() - started:.0f} s")
    return 0


if __name__ == "__main__":
    try:
        sys.exit(main(sys.argv[1:]))
    except Exception as e:  # a fault of this file is never a finding
        say(f"COULD NOT RUN: {type(e).__name__}: {e}")
        sys.exit(2)
