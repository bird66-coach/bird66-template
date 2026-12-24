"""What the service writes once it is ready, seen from outside a real process."""

import pathlib
import subprocess
import sys
import unittest

HERE = pathlib.Path(__file__).resolve().parent

CHILD = """
import ctypes, logging, os, sys, threading, warnings
sys.path[:0] = [{voice!r}, {tests!r}]
import server, speak, standins

SECRET = "the words of a member"
speak._marker = standins.Marker()

def shout():
    print(SECRET)
    print(SECRET, file=sys.stderr, flush=True)
    sys.stdout.flush()
    logging.getLogger("x").error(SECRET)
    warnings.warn(SECRET)
    os.write(1, SECRET.encode())
    os.write(2, SECRET.encode())
    libc = ctypes.CDLL(None)
    libc.puts(SECRET.encode())
    libc.fflush(None)
    os.system("echo " + SECRET)

class Loud(standins.Engine):
    def __call__(self, *a, **k):
        shout()
        return super().__call__(*a, **k)

print("loading may print", flush=True)
os.environ.update(VOICE_WEIGHTS="/nowhere")
# A core limit above zero first, so that the service is seen to set it to zero.
import resource
hard = resource.getrlimit(resource.RLIMIT_CORE)[1]
assert hard != 0, "control: the core limit cannot be raised here, so this cannot show it set to 0"
resource.setrlimit(resource.RLIMIT_CORE, (1 << 20 if hard == resource.RLIM_INFINITY else hard, hard))
server.fetch_weights.present = lambda directory, build: None
server.listen.load = lambda weights, device: standins.Ears()
server.speak.load = lambda weights, device: speak.Voice(Loud())

real = server.run
async def run(service, host, port):
    import asyncio
    found = asyncio.get_running_loop().create_future()
    serving = asyncio.ensure_future(real(service, host, 0, found.set_result))  # a port of the system's choosing
    async with standins.client(f"ws://127.0.0.1:{{await found}}{{server.PATH}}") as c:
        await c.send(type="speech_request", utterance=1, text=SECRET)
        assert (await c.next())["last"]
    import resource
    assert resource.getrlimit(resource.RLIMIT_CORE)[0] == 0, "a core dump would hold a member's audio"
    {ending}
server.run = run
server.main()
"""


def child(ending):
    code = CHILD.format(voice=str(HERE.parent), tests=str(HERE), ending=ending)
    return subprocess.run([sys.executable, "-c", code], capture_output=True, text=True, timeout=60)


class Silence(unittest.TestCase):
    def test_silence_after_ready(self):
        r = child("return")
        self.assertRegex(r.stdout, r"\Aloading may print\nvoice: ready, on cpu, in \d+\.\d s\n\Z")
        self.assertEqual((r.returncode, r.stderr), (0, ""))

        r = child("raise MemoryError(SECRET)")
        self.assertEqual((r.returncode, r.stderr), (1, "MemoryError\n"))
        self.assertNotIn("member", r.stdout)

    def test_an_error_before_ready_is_shown(self):
        """The control: before anyone has been heard the whole error is there to read."""
        code = CHILD.format(voice=str(HERE.parent), tests=str(HERE), ending="return").replace(
            "server.listen.load = lambda weights, device: standins.Ears()",
            "server.listen.load = lambda weights, device: 1 / 0",
        ).replace("async with standins.client", "await serving\n    async with standins.client")
        r = subprocess.run([sys.executable, "-c", code], capture_output=True, text=True, timeout=60)
        self.assertEqual(r.returncode, 1)
        self.assertIn("ZeroDivisionError", r.stderr)
        self.assertIn("Traceback (most recent call last)", r.stderr, "the whole error, not its type alone")
        self.assertNotIn("voice: ready", r.stdout)
