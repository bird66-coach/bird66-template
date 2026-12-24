# Changeset: the voice service runs as a Modal Server, on a client that can cap it

**Date:** 25 December 2026
**Prepared by:** the agent, in Story 5.7's create step (`_bmad-output/implementation-artifacts/5-7-deploy-the-voice-service-to-the-operators-gpu.md`, delegated ruling 1)
**Status:** APPROVED UNDER DELEGATION (owner's instruction of 24 December 2026), awaiting the owner's ratification. Not yet applied: Story 5.7's development applies it at task A0, with its checks.
**Authority:** the owner's standing instructions of 24 December 2026 to every unattended session: a changeset a story needs is written by its create step with this status and applied by its development, and the owner ratifies or overturns it afterwards. "Changes to governing documents are prepared as changesets for the owner, never edited by an agent" (FR-91). Four edits are to the architecture spine and one is to the epics, all in this tree. Nothing else changes a governing document.

This file names no other business and not the owner (D-15; CCR-59).

## Why it exists

The spine expects the voice service to run as a Modal Function, whose timeout is a setting. Modal's own pages, read on 25 December 2026, say two things that change this.

- **Modal keeps what passes through a Function.** The table under "Data retention" gives a Function's inputs and outputs, web Functions among them, as kept "Up to 7 days, then deleted" (`guide/security`). Those would be members' audio and the mentor's words. AD-7 exists to prevent "transcripts or audio persisting on the GPU host" (spine:121).
- **Modal does not keep what passes through a Server,** a kind of app it added in June 2026: "Not stored — proxied directly to the serving container" (the same table). A Server has no timeout to set: "Request timeouts cannot be customized within Modal and must be set by the client or server code" (`guide/servers`).

The pinned client, `modal` 1.5.5, can declare a Server but has no setting that caps it. The hard limit on connections, `max_concurrency`, came in 1.6.0. The switch that denies the container Modal's other resources, `restrict_modal_access`, came to Servers in 1.7.1. Both were tried here: 1.5.5 refuses the first as an unknown argument, and 1.7.1 takes both.

## Edit 1: AD-7, the timeout

**File:** `_bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md`, the last sentence of AD-7's rule (line 122 on 25 December 2026). Matched by its text, which occurs once.

Current text:

```text
The Modal function timeout exceeds the longest permitted session.
```

New text:

```text
The service is deployed as a Modal Server and never as a Modal Function: Modal keeps a Function's inputs and outputs for up to seven days, and a Server's not at all. A Server has no timeout to set, so the voice service ends each connection itself, at a limit that exceeds the longest permitted session.
```

**The reason:** the rule's purpose is that nothing of a member's stays on the host. The old sentence names a setting that only the kind of app which keeps payloads has.

## Edit 2: the Stack table

**File:** the same, the Stack table (line 311). Matched by its text, which occurs once.

Current text:

```text
| modal | 1.5.5 |
```

New text:

```text
| modal | 1.7.1 (the operator's deploy tool; not in the voice image) |
```

**The reason:** AD-7 asks for "a concurrency cap in the Modal app", and 1.5.5 has no documented way to set one on a Server.

## Edit 3: the epics' copy of the pin

**File:** `_bmad-output/planning-artifacts/epics.md`, the bullet "Stack pins" (line 223). Matched by its text, which occurs once.

Current text:

```text
Parakeet TDT 0.6B v2, modal 1.5.5, Svelte
```

New text:

```text
Parakeet TDT 0.6B v2, modal 1.7.1, Svelte
```

**The reason:** the bullet says "as the spine's Stack table", and must go on doing so.

## Edit 4: the deferred question

**File:** the spine, under "Deferred" (line 408). Matched by its text, which occurs once.

Current text:

```text
- **Modal WebSocket duration:** the voice story proves a socket held beyond the longest session.
```

New text:

```text
- **Modal WebSocket duration:** Modal documents no limit for a Server's connection, and none has been tried. `voice/host/check.py hold` holds one beyond the longest session on the operator's own deployment, before the first real member. If the host ends it at about the same moment twice, the longest session comes down to that; one early end may be a GPU taken away.
```

**The reason:** Story 5.7 builds the proof and cannot run it, since only the operator deploys. The entry says what is open and what follows if it fails.

## Edit 5: the routing region named in escalation 4

**File:** the spine, escalation 4 (line 419). Matched by its text, which occurs once.

Current text:

```text
through Railway Singapore and Modal's Mumbai routing:
```

New text:

```text
through Railway Singapore and Modal's routing region in Sydney (`ap-southeast-2`; Mumbai was the nearest when this was written):
```

**The reason:** Modal's page on Servers lists six routing regions, and `ap-southeast-2` is one. AD-4 asks for the one nearest the members.

## What the edits do not change

- **AD-4.** The region is still set at the first deploy and never changed. Modal's page says a Function's cannot be changed. It is silent on a Server's, and the story makes it so by giving each region an app of its own.
- **AD-7's other sentences,** the one on memory snapshots among them. The story takes none.
- **The acceptance text of Story 5.7,** which still says "the Modal function timeout". The story says how it is read.

The voice-image changeset of the same day also edited the Stack table and "Deferred", and is applied. The document-extraction and WebSocket-library changesets add rows elsewhere in the same table, so line numbers may move. The order does not matter.

**The spine's memlog** (`.memlog.md` in its folder, in the archive) gains one line in the form of its earlier `(change)` lines: that this changeset was approved under delegation on 25 December 2026, applied by Story 5.7's development, and awaits the owner's ratification.

## Checks for whoever applies it

Run each from the repository root. The gate is the printed count. `grep -c` exits 1 when it prints 0, so a check that expects 0 ends with exit 1; only exit 2 is a broken check.

```sh
S=_bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md
E=_bmad-output/planning-artifacts/epics.md

# Before the edits: 1, 0, 1, 0, 1, 0, 1, 0, 1, 0.
# After the edits:  0, 1, 0, 1, 0, 1, 0, 1, 0, 1.
grep -c -F 'The Modal function timeout exceeds the longest permitted session.' "$S"
grep -c -F 'The service is deployed as a Modal Server and never as a Modal Function' "$S"
grep -c -F '| modal | 1.5.5 |' "$S"
grep -c -F '| modal | 1.7.1 (' "$S"
grep -c -F 'Parakeet TDT 0.6B v2, modal 1.5.5, Svelte' "$E"
grep -c -F 'Parakeet TDT 0.6B v2, modal 1.7.1, Svelte' "$E"
grep -c -F 'the voice story proves a socket held beyond the longest session.' "$S"
grep -c -F 'Modal documents no limit for a Server' "$S"
grep -c -F "Modal's Mumbai routing:" "$S"
grep -c -F "Modal's routing region in Sydney" "$S"

# After the edits: "4 4" for the spine and "1 1" for the epics.
git diff --numstat -- "$S" "$E"
```

After applying: the boundary gate and the secret scan run over the tree and the pushed range, and both pass. The status line of this file then reads "APPLIED" with the date, "under delegation (owner's instruction of 24 December 2026), awaiting the owner's ratification", and the line above is kept beneath it as the original status.

## If the owner does not ratify

Restore the five current texts. The service then runs as a web Function on 1.5.5, with a timeout and an input limit set in the app, and Modal keeps each session's audio and words for up to seven days. AD-7's own purpose would have to change with it, and what members are told.

## Rejected

- **A Server on 1.5.5, with the cap in the voice service alone.** It needs no new pin. AD-7 puts the cap in the Modal app, and a limit the host holds still stands when the service's own code is wrong.
- **1.6.0, the first release with the cap.** It cannot deny the container Modal's other resources, and it is three months older for no gain.
