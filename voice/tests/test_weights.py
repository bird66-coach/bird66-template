import contextlib
import functools
import hashlib
import http.server
import io
import os
import pathlib
import re
import subprocess
import sys
import tempfile
import threading
import unittest
from unittest import mock

import fetch_weights

VOICE = pathlib.Path(fetch_weights.__file__).resolve().parent
GOOD = b"weights " * 1000


class Quiet(http.server.SimpleHTTPRequestHandler):
    def log_message(self, *args):
        pass


class Weights(unittest.TestCase):
    def setUp(self):
        self.dir = pathlib.Path(self.enterContext(tempfile.TemporaryDirectory()))
        (self.dir / "host/who/what/resolve/abc").mkdir(parents=True)
        self.there = self.dir / "host/who/what/resolve/abc/model.bin"
        self.there.write_bytes(GOOD)
        web = http.server.ThreadingHTTPServer(
            ("127.0.0.1", 0), functools.partial(Quiet, directory=str(self.dir / "host"))
        )
        threading.Thread(target=web.serve_forever, daemon=True).start()
        self.addCleanup(web.server_close)
        self.addCleanup(web.shutdown)
        self.entry = {
            "path": "model.bin", "size": len(GOOD), "sha256": hashlib.sha256(GOOD).hexdigest(), "builds": ["cpu"],
        }
        source = {"repository": "who/what", "revision": "abc", "directory": "voice", "files": [self.entry]}
        for name, value in {
            "HOST": f"http://127.0.0.1:{web.server_port}",
            "PAUSE": 0,
            "manifest": lambda: {"fetched": [source], "installed": []},
        }.items():
            self.enterContext(mock.patch.object(fetch_weights, name, value))
        self.to = self.dir / "weights"

    def fetch(self, *args):
        out, err = io.StringIO(), io.StringIO()
        with contextlib.redirect_stdout(out), contextlib.redirect_stderr(err):
            code = fetch_weights.main([str(a) for a in args or ("cpu", self.to)])
        return code, out.getvalue() + err.getvalue()

    def test_a_right_file_is_fetched_and_kept(self):
        self.assertEqual(self.fetch()[0], 0)
        self.assertEqual((self.to / "voice/model.bin").read_bytes(), GOOD)
        fetch_weights.present(self.to, "cpu")
        self.there.unlink()
        code, said = self.fetch()
        self.assertEqual(code, 0)
        self.assertIn("already here", said)

    def test_what_is_refused(self):
        for name, body, want in (
            ("a wrong size, short", GOOD[:-1], "could not be fetched"),
            ("a wrong size, long", GOOD + b"x", "bytes, want"),
            ("a wrong hash", b"W" + GOOD[1:], "has SHA-256"),
        ):
            with self.subTest(name):
                self.there.write_bytes(body)
                code, said = self.fetch()
                self.assertEqual(code, 1)
                self.assertIn(want, said)
                self.assertEqual(list(self.to.rglob("model.bin*")), [], "a refused file, or a part of one, was kept")
        with self.subTest("a file that is not there"):
            self.there.unlink()
            code, said = self.fetch()
            self.assertEqual(code, 1)
            self.assertIn("try 3 of 3", said)
            self.assertEqual(list(self.to.rglob("model.bin*")), [])
        with self.subTest("a build that is none"):
            self.assertEqual(self.fetch("tpu", self.to)[0], 1)

    def test_a_target_inside_the_repository_is_refused(self):
        for marker in (".git", "ci/forbidden-dependencies.tsv"):
            with self.subTest(marker):
                repo = self.dir / marker.replace("/", "-")
                (repo / marker).parent.mkdir(parents=True)
                (repo / marker).write_text("")
                for to in (repo, repo / "voice/weights", repo / "voice/../w"):
                    code, said = self.fetch("cpu", to)
                    self.assertEqual(code, 1)
                    self.assertIn("inside the repository", said)
                self.assertEqual(list(repo.rglob("model.bin*")), [])

    def test_the_service_checks_the_weights_before_it_starts(self):
        self.fetch()
        fetch_weights.present(self.to, "cpu")
        there = self.to / "voice/model.bin"
        there.write_bytes(GOOD[:-1])
        with self.assertRaises(fetch_weights.Refused):
            fetch_weights.present(self.to, "cpu")
        there.unlink()
        with self.assertRaises(fetch_weights.Refused):
            fetch_weights.present(self.to, "cpu")

        for env, want in (
            ({"VOICE_WEIGHTS": str(self.dir / "none")}, "is not a directory"),
            ({"VOICE_WEIGHTS": str(self.to)}, "is missing"),
            ({"VOICE_WEIGHTS": ""}, "is not set"),
            ({"VOICE_WEIGHTS": str(self.to), "VOICE_PORT": "0"}, "is not a port"),
            ({"VOICE_WEIGHTS": str(self.to), "VOICE_PORT": "65536"}, "is not a port"),
            ({"VOICE_WEIGHTS": str(self.to), "VOICE_DEVICE": "tpu"}, "is not one of"),
        ):
            with self.subTest(**env):
                r = subprocess.run(
                    [sys.executable, str(VOICE / "server.py")],
                    env={**os.environ, **env}, capture_output=True, text=True, timeout=60,
                )
                self.assertEqual(r.returncode, 1)
                self.assertIn(want, r.stderr)


class Manifest(unittest.TestCase):
    def test_every_file_is_named_by_revision_and_hash(self):
        m = fetch_weights.manifest()
        files = []
        for source in m["fetched"]:
            self.assertRegex(source["revision"], r"\A[0-9a-f]{40}\Z")
            files += source["files"]
        for source in m["installed"]:
            self.assertRegex(source["version"], r"\A\d+\.\d+\.\d+\Z")
            files += source["files"]
        for f in files:
            self.assertRegex(f["sha256"], r"\A[0-9a-f]{64}\Z")
            self.assertGreater(f["size"], 0)
            self.assertTrue(f["builds"] and set(f["builds"]) <= set(fetch_weights.BUILDS))
        self.assertEqual(len(files), 20)
        self.assertEqual([len(fetch_weights.wanted(b)) for b in fetch_weights.BUILDS], [14, 15])

    def test_the_packages_inside_are_the_locks(self):
        """The version of each package that carries a weight is the one every lock pins."""
        locks = sorted(VOICE.glob("requirements-*.txt"))
        self.assertTrue(locks)
        for lock in locks:
            for source in fetch_weights.manifest()["installed"]:
                self.assertTrue(
                    re.search(rf"(?m)^{source['package']}=={re.escape(source['version'])} ", lock.read_text()),
                    f"{lock.name} does not pin {source['package']} {source['version']}",
                )
