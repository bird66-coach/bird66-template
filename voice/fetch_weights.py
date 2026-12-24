"""Fetches the model weights weights.json names, and verifies every byte of them.

    python fetch_weights.py cpu DIRECTORY    the processor build's files, into DIRECTORY
    python fetch_weights.py gpu DIRECTORY    the GPU build's
    python fetch_weights.py -installed       verifies the two files that come inside packages

A file is fetched by its repository's revision, never by a branch, and one of the wrong size
or SHA-256 is refused. A file already there and right is kept. The image's build runs this;
the service never does.

DIRECTORY must be outside the repository. The dependency scan reads every file in the tree,
tracked or not, and the voice model's vocabulary holds words that are on its list; and an
untracked file would enter the instance's own image build. Standard library only.
"""

import hashlib
import http.client
import importlib.metadata
import json
import os
import pathlib
import sys
import time
import urllib.error
import urllib.request

HOST = "https://huggingface.co"
TRIES = 3
PAUSE = 5.0  # seconds before the second try, and twice that before the third
BUILDS = ("cpu", "gpu")


class Refused(Exception):
    """A weight, or a place to put one, that is not what it must be."""


def manifest() -> dict:
    return json.loads(pathlib.Path(__file__).with_name("weights.json").read_text("utf-8"))


def wanted(build: str) -> list[tuple[str, dict]]:
    """Each file of a build: its address, and its entry with `path` under the directory."""
    if build not in BUILDS:
        raise Refused(f"{build!r} is no build; there are {' and '.join(BUILDS)}")
    out = []
    for source in manifest()["fetched"]:
        for f in source["files"]:
            if build in f["builds"]:
                url = f"{HOST}/{source['repository']}/resolve/{source['revision']}/{f['path']}"
                out.append((url, {**f, "path": f"{source['directory']}/{f['path']}"}))
    return out


def outside_the_repository(directory: pathlib.Path) -> None:
    here = directory.resolve()
    for d in (here, *here.parents):
        if (d / ".git").exists() or (d / "ci" / "forbidden-dependencies.tsv").exists():
            raise Refused(f"{directory} is inside the repository at {d}: keep weights outside it")


def verify(path: pathlib.Path, entry: dict) -> None:
    """Holds one file to its size and its SHA-256."""
    if not path.is_file():
        raise Refused(f"{entry['path']} is missing")
    size = path.stat().st_size
    if size != entry["size"]:
        raise Refused(f"{entry['path']} is {size} bytes, want {entry['size']}")
    with path.open("rb") as f:
        got = hashlib.file_digest(f, "sha256").hexdigest()
    if got != entry["sha256"]:
        raise Refused(f"{entry['path']} has SHA-256 {got}, want {entry['sha256']}")


def present(directory: pathlib.Path, build: str) -> None:
    """What the service checks when it starts: every file is there, at its size. The hashes
    were checked when the files were fetched, and reading gigabytes again would hold the
    start up."""
    if not directory.is_dir():
        raise Refused(f"{directory} is not a directory: fetch the weights first")
    for _, entry in wanted(build):
        path = directory / entry["path"]
        if not path.is_file():
            raise Refused(f"{entry['path']} is missing from {directory}")
        if path.stat().st_size != entry["size"]:
            raise Refused(f"{entry['path']} in {directory} is not {entry['size']} bytes")


def fetch_one(url: str, path: pathlib.Path, entry: dict) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    part = path.with_name(path.name + ".part")
    try:
        fetch_part(url, part, entry)
    except Refused:
        part.unlink(missing_ok=True)  # a wrong file is not left on the disk
        raise
    os.replace(part, path)


def fetch_part(url: str, part: pathlib.Path, entry: dict) -> None:
    for attempt in range(1, TRIES + 1):
        try:
            with urllib.request.urlopen(url, timeout=60) as answer, part.open("wb") as f:
                while block := answer.read(1 << 20):
                    f.write(block)
                    if f.tell() > entry["size"]:
                        break
            if part.stat().st_size < entry["size"]:
                raise OSError(f"the answer ended at {part.stat().st_size} bytes")
            break
        except (OSError, http.client.HTTPException) as e:  # URLError is an OSError
            print(f"fetch: {entry['path']}, try {attempt} of {TRIES}: {e}", file=sys.stderr)
            if attempt == TRIES:
                raise Refused(f"{entry['path']} could not be fetched from {url}") from e
            time.sleep(PAUSE * attempt)
    verify(part, entry)


def fetch(build: str, directory: pathlib.Path) -> None:
    outside_the_repository(directory)
    for url, entry in wanted(build):
        path = directory / entry["path"]
        try:
            verify(path, entry)
            print(f"fetch: {entry['path']} is already here and right", flush=True)
            continue
        except Refused:
            pass
        started = time.monotonic()
        fetch_one(url, path, entry)
        print(f"fetch: {entry['path']}, {entry['size']} bytes in {time.monotonic() - started:.0f} s", flush=True)


def installed() -> None:
    """The weights that come inside hash-pinned packages, held to their own SHA-256."""
    for source in manifest()["installed"]:
        got = importlib.metadata.distribution(source["package"])
        if got.version != source["version"]:
            raise Refused(f"{source['package']} is {got.version}, want {source['version']}")
        for entry in source["files"]:
            verify(pathlib.Path(got.locate_file(entry["path"])), entry)
            print(f"fetch: {entry['path']}, inside {source['package']}, is right", flush=True)


def main(args: list[str]) -> int:
    try:
        if args == ["-installed"]:
            installed()
        elif len(args) == 2 and not args[0].startswith("-"):
            fetch(args[0], pathlib.Path(args[1]))
        else:
            print(__doc__, file=sys.stderr)
            return 2
    except Refused as e:
        print(f"fetch: REFUSED: {e}", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
