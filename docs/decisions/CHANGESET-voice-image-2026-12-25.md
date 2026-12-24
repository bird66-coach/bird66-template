# Changeset: one voice image, on the CUDA 12 build of the recogniser's runtime

**Date:** 25 December 2026
**Prepared by:** the agent, in Story 5.6's create step (`_bmad-output/implementation-artifacts/5-6-the-voice-service-listen-and-speak-without-keeping-anything.md`, delegated ruling 1)
**Status:** APPLIED 25 December 2026 by Story 5.6's development at task A0, all three edits as written, under delegation (owner's instruction of 24 December 2026), awaiting the owner's ratification.
**Original status:** APPROVED UNDER DELEGATION (owner's instruction of 24 December 2026), awaiting the owner's ratification. Not yet applied: Story 5.6's development applies it at task A0, with its checks.
**Authority:** the owner's standing instructions of 24 December 2026 to every unattended session: a changeset a story needs is written by its create step with this status and applied by its development, and the owner ratifies or overturns it afterwards. "Changes to governing documents are prepared as changesets for the owner, never edited by an agent" (FR-91). All three edits are to the architecture spine in this tree. Nothing else changes a governing document.

This file names no other business and not the owner (D-15; CCR-59).

## Why it exists

The spine pins two packages that want different versions of NVIDIA's libraries, and leaves the voice story to settle it: "the voice story proves one image (a CUDA 12 onnxruntime build) or splits listen and speak into two containers" (spine:407).

- The voice engine pins torch 2.6.0, whose Linux wheels bring CUDA 12.4 and cuDNN 9.1.
- `onnxruntime-gpu` targets CUDA 13 from 1.27.0. The table's 1.30.0 is one of those.
- The newest CUDA 12 build is 1.26.0. It is not the one to take yet: `onnx-asr` 0.12.0 refused 1.24.1, every 1.25 and 1.26.0 in its own requirements, and 0.13.0 of 11 December 2026 allows them again. Neither says why. 1.24.4 is the newest CUDA 12 build that no release has refused, and the one the story's trial ran on.
- The six CUDA and cuDNN libraries that 1.24.4's CUDA part names are each inside a wheel that torch 2.6.0 already installs, at the same major version.

So one image holds both, on an older runtime than the table names.

## Edit 1: the Stack table

*Applied 25 December 2026, by exact text match.*

**File:** `_bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md`, the Stack table (line 307 on 25 December 2026). Matched by its text, which occurs once.

Current text:

```text
| onnxruntime-gpu | 1.30.0 (CUDA 13; see Deferred) |
```

New text:

```text
| onnxruntime-gpu | 1.24.4 (CUDA 12, on the libraries torch 2.6.0 brings; `onnxruntime` 1.24.4 in the CPU build) |
```

**The reason:** the row must name what the image runs.

## Edit 2: what serves the socket

*Applied 25 December 2026, by exact text match.*

**File:** the same table (lines 302 and 303). Two rows, matched together, become one.

Current text:

```text
| FastAPI | 0.141.1 |
| uvicorn | 0.52.4 (repo pin; 0.54.0 current) |
```

New text:

```text
| websockets (Python) | 17.4 |
```

**The reason:** the service speaks one WebSocket and has no HTTP route left, so it needs neither package. Nothing else in the tree uses them.

## Edit 3: the deferred question

*Applied 25 December 2026, by exact text match.*

**File:** the same, under "Deferred" (line 407). Matched by its text, which occurs once.

Current text:

```text
- **One voice image or two:** chatterbox pins CUDA 12 and onnxruntime-gpu 1.30 targets CUDA 13; the voice story proves one image (a CUDA 12 onnxruntime build) or splits listen and speak into two containers behind the same protocol. Either obeys AD-7.
```

New text:

```text
- **One voice image, still to run on a GPU:** Story 5.6 chose one image, on the CUDA 12 build of onnxruntime. The image's build fails unless that build loads on the libraries torch brings. Story 5.7 runs it on the operator's GPU for the first time; if it fails there, the choice opens again: two containers behind the same protocol, or the recogniser on the processor. Each obeys AD-7.
```

**The reason:** the choice is made, and the half that needs a GPU is still open. The entry says both.

## What the edits do not change

- AD-7, AD-22 and AD-28. The recogniser's runtime stays `onnx-asr` 0.10.2, the last release without speaker embedding.
- The epics. They name no version of this package, and list the question among those left to a story (epics:224), as it was.
- "CPU voice in CI" (spine:408), which belongs to the conformance story. Story 5.6 records the time it needs.

It does not touch the text that the other changesets of 24 and 25 December 2026 edit. The document-extraction and WebSocket-library changesets each add rows elsewhere in the same table, so line numbers may move. The order does not matter.

**The spine's memlog** (`.memlog.md` in its folder, in the archive) gains one line in the form of its earlier `(change)` lines: that this changeset was approved under delegation on 25 December 2026, applied by Story 5.6's development, and awaits the owner's ratification.

## Checks for whoever applies it

Run each from the repository root. The gate is the printed count. `grep -c` exits 1 when it prints 0, so a check that expects 0 ends with exit 1; only exit 2 is a broken check.

```sh
S=_bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md

# Before the edits: 1, 0, 1, 1, 0, 1, 0.
grep -c -F '| onnxruntime-gpu | 1.30.0 (CUDA 13; see Deferred) |' "$S"
grep -c -F '| onnxruntime-gpu | 1.24.4 (CUDA 12' "$S"
grep -c -F '| FastAPI | 0.141.1 |' "$S"
grep -c -F '| uvicorn | 0.52.4 (repo pin; 0.54.0 current) |' "$S"
grep -c -F '| websockets (Python) | 17.4 |' "$S"
grep -c -F '**One voice image or two:**' "$S"
grep -c -F '**One voice image, still to run on a GPU:**' "$S"

# After the edits: 0, 1, 0, 0, 1, 0, 1, then one line reading "3", "4" and the path.
grep -c -F '| onnxruntime-gpu | 1.30.0 (CUDA 13; see Deferred) |' "$S"
grep -c -F '| onnxruntime-gpu | 1.24.4 (CUDA 12' "$S"
grep -c -F '| FastAPI | 0.141.1 |' "$S"
grep -c -F '| uvicorn | 0.52.4 (repo pin; 0.54.0 current) |' "$S"
grep -c -F '| websockets (Python) | 17.4 |' "$S"
grep -c -F '**One voice image or two:**' "$S"
grep -c -F '**One voice image, still to run on a GPU:**' "$S"
git diff --numstat -- "$S"
```

After applying: the boundary gate and the secret scan run over the tree and the pushed range, and both pass. The status line of this file then reads "APPLIED" with the date, "under delegation (owner's instruction of 24 December 2026), awaiting the owner's ratification", and the line above is kept beneath it as the original status.

## If the owner does not ratify

Restore the two current texts. The service then runs as two containers: one with torch and the voice, one with the recogniser on `onnxruntime-gpu` 1.30.0. Both speak the same protocol, and the listening code and the speaking code are separate files already (`listen.py` and `speak.py`). The instance would hold two connections, and Story 5.7 would deploy and pay for two containers.

## Rejected

- **1.26.0, the newest CUDA 12 build.** One release of the recogniser's package refused it, and nobody has said why. It is the first thing to try if 1.24.4 fails on the GPU.
- **Both CUDA versions in one image.** About 1.3 GB more of libraries, and two versions of one library loaded in one process.
- **The recogniser on the processor and the voice on the GPU.** It needs no CUDA build at all, and it is one of the two ways out if 1.24.4 fails on the GPU. The spine has recognition on the GPU, and its speed there is what the owner's latency marks were set on.
