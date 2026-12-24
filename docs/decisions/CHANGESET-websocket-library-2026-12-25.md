# Changeset: the WebSocket library in the Stack table

**Date:** 25 December 2026
**Prepared by:** the agent, in Story 5.2's create step (`_bmad-output/implementation-artifacts/5-2-the-session-socket-and-the-session-lifecycle.md`, decision 3)
**Status:** APPROVED UNDER DELEGATION (owner's instruction of 24 December 2026), awaiting the owner's ratification. Not yet applied: Story 5.2's development applies it at task A0, with its checks.
**Authority:** the owner's standing instructions of 24 December 2026 to every unattended session: a changeset a story needs is written by its create step with this status and applied by its development, and the owner ratifies or overturns it afterwards. "Changes to governing documents are prepared as changesets for the owner, never edited by an agent" (FR-91). The one edit is to the architecture spine in this tree. Nothing else changes a governing document.

This file names no other business and not the owner (D-15; CCR-59).

## Why it exists

AD-5 has clients reach the instance over "One WebSocket per connection at one route" (spine:107), and the instance reach the voice service over another. Go's standard library has no WebSocket server, and the Stack table, which names the main libraries the server is built on, has none for it.

## The edit: one row

**File:** `_bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md`, the Stack table, after the `wneessen/go-mail` row (line 296 on 25 December 2026). Matched by its text, which occurs once.

Current text:

```text
| wneessen/go-mail | v0.8.1 |
```

New text:

```text
| wneessen/go-mail | v0.8.1 |
| coder/websocket | v1.8.17 |
```

**The reason.** It is a direct requirement of the module that reads input from outside, so a reader of the table should meet it. Its licence is ISC. It requires no other module. In a trial on this tree the seam check's graph and the forbidden-dependency scan passed with it in place.

## What the edit does not change

- AD-1's arrows: `server/transport` holds "HTTP and WebSocket delivery" already (spine:44).
- AD-22: its forbidden "WebRTC libraries" are another protocol.
- AD-28: the module is pinned by `go.sum`.

It does not touch the text of the other changesets of 24 and 25 December 2026. The document-extraction changeset adds two rows after the next line of the same table; the two can be applied in either order.

**The spine's memlog** (`.memlog.md` in its folder, in the archive) gains one line in the form of its earlier `(change)` lines.

## Checks for whoever applies it

Run each from the repository root. The gate is the printed count. `grep -c` exits 1 when it prints 0.

```sh
S=_bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md

# Before the edit: 1, 0.
grep -c -F '| wneessen/go-mail | v0.8.1 |' "$S"
grep -c -F 'coder/websocket' "$S"

# After the edit: 1, 1, then one line reading "1", "0" and the path.
grep -c -F '| wneessen/go-mail | v0.8.1 |' "$S"
grep -c -F '| coder/websocket | v1.8.17 |' "$S"
git diff --numstat -- "$S"
```

After applying: the boundary gate and the secret scan run over the tree and the pushed range, and both pass. The status line of this file then reads "APPLIED" with the date, "under delegation (owner's instruction of 24 December 2026), awaiting the owner's ratification", and the line above is kept beneath it as the original status.

## If the owner does not ratify

Remove the row. Story 5.2's decision 3 keeps the library inside `server/transport/session`, so another can take its place there.

## Rejected

- **`gorilla/websocket`.** Its last release is v1.5.3, of June 2024, and its reads, writes and upgrade take no context.
- **Frames written by hand.** The tree would own a parser of hostile input.
- **No edit, with the module in `go.mod` alone.** The table names the libraries a reader should know of, and this one reads input from outside.
