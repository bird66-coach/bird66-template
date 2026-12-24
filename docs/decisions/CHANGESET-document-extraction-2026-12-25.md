# Changeset: the package that reads an uploaded document, and its two libraries

**Date:** 25 December 2026
**Prepared by:** the agent, in Story 3.6's create step (`_bmad-output/implementation-artifacts/3-6-upload-the-knowledge-base.md`, delegated ruling 1)
**Status:** APPLIED 25 December 2026 by Story 3.6's development, under delegation (owner's instruction of 24 December 2026), awaiting the owner's ratification. Edits 1, 2 and 3: applied; the checks printed 2, 0, 1, 0 before and 0, 2, 1, 2 after.
**Original status:** APPROVED UNDER DELEGATION (owner's instruction of 24 December 2026), awaiting the owner's ratification. Not yet applied: Story 3.6's development applies it at task A0, with its checks.
**Authority:** the owner's standing instructions of 24 December 2026 to every unattended session: a changeset a story needs is written by its create step with this status and applied by its development, and the owner ratifies or overturns it afterwards. "Changes to governing documents are prepared as changesets for the owner, never edited by an agent" (FR-91). The three edits are to the architecture spine in this tree. Nothing else changes a governing document.

This file names no other business and not the owner (D-15; CCR-59).

## Why it exists

AD-13 has "Uploads are stored and committed as extracted text; the original file is not kept" (spine:165), and the spine names no place and no library for the extraction. Its capability map gives the knowledge base to "`app` write path, `core` checks, model adapter" (spine:392). `core` imports the standard library only (spine:40), and the standard library reads no PDF.

The infrastructure adapters are a closed list in two places: the layer table (spine:44) and the source tree (spine:367). The versions of what the server is built with are the Stack table's (spine:286 on). A package that reads documents is a third-party library behind a concrete type, which is what that layer holds, and it is on neither list.

## Edit 1: the layer table

**File:** `_bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md`, the `Infrastructure adapters` row (line 44 on 25 December 2026). Matched by its text, which occurs once.

Current text:

```text
`server/infra/{mail,github,geo}` | Postgres; HTTP and WebSocket delivery; member and operator sign-in; SMTP, GitHub, the local IP database. Concrete types, no vendor-swap interface. |
```

New text:

```text
`server/infra/{mail,github,geo,extract}` | Postgres; HTTP and WebSocket delivery; member and operator sign-in; SMTP, GitHub, the local IP database, the text of an uploaded document. Concrete types, no vendor-swap interface. |
```

## Edit 2: the source tree

**File:** the same, the tree under the Structural Seed (line 367). Matched by its text, which occurs once.

Current text:

```text
  transport/  identity/  infra/{mail,github,geo}/
```

New text:

```text
  transport/  identity/  infra/{mail,github,geo,extract}/
```

**The reason for both:** the layer's list is read as closed, and the new package belongs to it. `app` already may import `infra`, and `infra` imports nothing of the module, so no arrow of AD-1 moves.

## Edit 3: the Stack table

**File:** the same, the Stack table, after the `oschwald/maxminddb-golang` row (line 297). Matched by its text, which occurs once. Two rows are added after it.

Current text:

```text
| oschwald/maxminddb-golang | v2.6.0 |
```

New text:

```text
| oschwald/maxminddb-golang | v2.6.0 |
| klippa-app/go-pdfium | v1.22.0 (PDFium as WebAssembly, inside the module; no C code is linked) |
| tetratelabs/wazero | v1.12.0 (runs it, by interpreter) |
```

**The reason:** both are direct requirements of the module and one carries a compiled library, so a reader of the table should meet them. A third module, `jolestar/go-commons-pool/v2` v2.1.2, comes with the first and is indirect; the table lists no indirect module.

## What the edits do not change

- AD-13's rule, AD-16's rule, AD-1's arrows and the three ports.
- AD-28: the two modules are pinned by `go.sum`, the WebAssembly file is inside the first one, and "Nothing is fetched at runtime" (spine:264) holds.
- The epics' two lists of the same layout (epics:193, epics:586). They record what Story 1.1b was asked to build.
- The schedule, whose Content row already has "knowledge-base documents as extracted text (the original file is not kept)" (schedule:155).
- The spine's front matter, as in the revision-identifier changeset of 24 December 2026.

It does not touch the text that the revision-identifier changeset (the Identifiers row) or the published-commit changeset (AD-10 and AD-13) edits. The three can be applied in any order. Line numbers above may move by Edit 3's two lines.

**The spine's memlog** (`.memlog.md` in its folder, in the archive) gains one line in the form of its earlier `(change)` lines: that this changeset was approved under delegation on 25 December 2026, applied by Story 3.6's development, and awaits the owner's ratification.

## Checks for whoever applies it

Run each from the repository root. The gate is the printed count. `grep -c` exits 1 when it prints 0, so a check that expects 0 ends with exit 1; only exit 2 is a broken check.

```sh
S=_bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md

# Before the edits: 2, 0, 1, 0.
grep -c -F 'infra/{mail,github,geo}' "$S"
grep -c -F 'infra/{mail,github,geo,extract}' "$S"
grep -c -F '| oschwald/maxminddb-golang | v2.6.0 |' "$S"
grep -c -E 'klippa-app/go-pdfium|tetratelabs/wazero' "$S"

# After the edits: 0, 2, 1, 2, then one line reading "4", "2" and the path.
grep -c -F 'infra/{mail,github,geo}' "$S"
grep -c -F 'infra/{mail,github,geo,extract}' "$S"
grep -c -F 'the local IP database, the text of an uploaded document. Concrete types' "$S"
grep -c -E 'klippa-app/go-pdfium|tetratelabs/wazero' "$S"
git diff --numstat -- "$S"
```

After applying: the boundary gate and the secret scan run over the tree and the pushed range, and both pass. The status line of this file then reads "APPLIED" with the date, "under delegation (owner's instruction of 24 December 2026), awaiting the owner's ratification", and the line above is kept beneath it as the original status.

## If the owner does not ratify

Restore the three current texts. Without a PDF library, Story 3.6 takes Word, Markdown and plain text and refuses a PDF with a plain reason, which leaves its first criterion part met ("a PDF, Word, Markdown or plain-text document", epics:890): its decision 2 keeps the PDF reader in one file for this reason.

## Rejected

- **A package under `server/adapters`.** That layer is "The only code that calls a model vendor, a voice vendor or the GPU host, or reads the signed pack" (spine:43).
- **The library in `app`.** `app` holds use cases, and a third-party reader there would be the first.
- **The story recording the package alone, with no edit.** The next reader of the layer table would find a package the architecture does not name.
