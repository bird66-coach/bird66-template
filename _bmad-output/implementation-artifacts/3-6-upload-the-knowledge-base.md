---
baseline_commit: 499a995
---

# Story 3.6: Upload the knowledge base

Status: done

<!-- Created 25 December 2026 by bmad-create-story, in an unattended session, against 499a995, which is `main` after Story 3.4's create step (#18). Every cite is against 499a995 unless it names the archive or a branch; the archive is read at its own `main`, 0fe4d38.

Read by the session itself, with no extraction agents: this story's block in epics.md and the later stories that use the corpus (5.4, 5.5, 7.1); the spine's layers, AD-13, AD-16, AD-28, conventions, Stack and capability map; the UX contract's Knowledge base row and write pattern; the archived PRD's section 4.8, SM-6 and SM-C4; Story 3.5's file whole; Story 3.2's decisions, tests and working rules; Story 3.1's file and its unmerged branch at 4801f98; what Story 3.4's file says of snapshots.

Tried in a scratch export of Story 3.1's branch, deleted afterwards: two PDF libraries over PDFs made for the trial; the chosen one by compiler and by interpreter, in a read-only container with one CPU and several memory limits; damaged, locked and scanned files; a deadline; the seam check and denyscan with the library in the tree; extracted text through the prepared lists; a Word file by the standard library; every draft copy row under every list, with one plant; and, after validation, the cleaning order of decision 3 over three million random strings, and an endless loop stopped by a deadline under the interpreter, with and without the setting.

Validation: one round, two independent agents on the cheaper model. One checked every quote, path, line reference, count and figure and ran the changeset's checks on a copy of the spine; the other checked the claims about Stories 3.1 to 3.5, the agreement of decisions, tests, tasks and mutation table, and the cleaning rules. 30 distinct faults, 6 of them outright wrong (the cleaning's order, a soft hyphen at a line's end, equal findings in two documents made one, an apostrophe the copy table refuses, two mutation rows) and 24 imprecise; all 30 are answered here. No second round was run. **Not re-checked by any independent agent:** those fixes, among them the whole of decision 3's order, `Label` in the key of `CheckSnapshot`, `At`, the reason `too_much_text`, and the tests and mutation rows added with them. The session's own trial covers the cleaning order and the deadline alone. The agents did not re-run the extraction trials. -->

**This file names no other business and not the owner** (D-15; CCR-59).

**How this file cites.** `epics:N`, `spine:N`, `prd:N`, `ccr:N`, `ux:N`, `design:N`, `schedule:N`, `dw:N` and `3-1:N` mean what Story 3.2's file says they mean. "3.2's decision 9" is a numbered decision of Story 3.2's file, and so for 3.4 and 3.5. "Models page" is the model vendor's page "Models overview", read on 25 December 2026 (References).

## Rulings taken under delegation — 25 December 2026

The owner's standing instructions of 24 December 2026 say that no session waits on a question. Two questions were the owner's. Each is set out under "For the owner's read" with every option's cost; here each is taken.

**Delegated ruling 1: what reads a PDF.** Options: A, PDFium compiled to WebAssembly, run inside the instance by an interpreter; B, a small PDF reader written in Go; C, extraction in the operator's browser; D, no PDF until a later story.
- **Taken: A.** **Why:** it is the only one tried that keeps words whole. B split "anxiety" into two words, so the lexicon would have passed it. The document runs in a sandbox with no files, no network and a time limit. The spine names no library for this, so a changeset goes with it: `docs/decisions/CHANGESET-document-extraction-2026-12-25.md`.

**Delegated ruling 2: how much of the model's window the knowledge base may fill.** Options: A, half; B, all but a fixed reserve; C, a fixed 200,000 tokens whatever the model; D, a quarter.
- **Taken: A.** **Why:** the persona, the course, the conversation and the answer need the rest, and the size is an estimate that must be allowed to be wrong. For the default model it is about 277,000 words. **For the owner:** this is a ceiling on running cost too. Read the cost under Ruling 2 first.

## For the owner's read

**Already settled by the record, so not put.**
- **The original file is not kept** (spine:165; schedule:155). Only the text is.
- **An upload is held to the whole operator lexicon,** approval words included: a document with "approved", "safe", "doctor" or "This is not therapy." in it is refused, with the passage. The approval words are 3-1:178-179's; the others are in the lexicon's list of professional words. "Loosening the lexicon to cut refusals is not a fix" (prd:1181).
- **The whole corpus goes to the model;** there is no retrieval, no embedding and no connector (prd:444, prd:449).
- **The text is committed** to the operator's own repository when a revision is published (spine:165). AD-16's "no outbound channel except the model" (spine:187) is about what the running mentor sends, and AD-13 is the specific rule for the commit.
- **A removed document stays in the revisions that held it.** Revision rows are immutable except `status` (epics:823).

**Ruling 1: what reads a PDF** (AC 1, AC 6; facts 5 to 8).

The standard library reads Word files, Markdown and plain text. It does not read PDF.
- **Option A (recommended): `klippa-app/go-pdfium` v1.22.0 on `tetratelabs/wazero` v1.12.0, by interpreter.** **Cost:** two direct modules and one indirect; the instance's binary grows from 27.4 MB to 38.4 MB; an ordinary PDF takes one to two seconds and a very long one up to the two-minute limit; about 250 MB of memory while a file is read, on an instance that has one operator (NFR-7).
- **Option B: `ledongthuc/pdf`.** **Cost:** in the trial it wrote "any thing", "anx iety" and "de pres sion" and kept joined letters ("ﬁrst"), so a planted term passes and the model reads broken words. It has no tagged release.
- **Option C: the browser extracts, and sends text.** **Cost:** the setup agent has no browser (Story 11.1), and the instance would be told what a file says and not see it.
- **Option D: refuse PDFs for now.** **Cost:** the first criterion names PDF.

**Ruling 2: the context budget** (AC 4; fact 9).

FR-37 says "the model's context budget" and gives no figure. The default coach model's window is one million tokens (Models page).
- **Option A (recommended): half the window.** 500,000 tokens, about 277,000 words or 1.25 million characters. **Cost:** a full corpus is dear to run. At the listed price of $0.20 per million cached tokens it adds about $0.10 to every member turn, and at least $2.00 each time the cache is cold (the base input price of $4; the surcharge for writing a cache was not looked up).
- **Option B: the window less a reserve of, say, 100,000.** **Cost:** an estimate 11 per cent low overflows the window in front of a member.
- **Option C: 200,000 whatever the model.** About $0.04 a turn when full. **Cost:** it is not the model's budget, and most of the default model's room is refused.
- **Option D: a quarter.** 250,000 tokens, about $0.05 a turn. **Cost:** an operator with one long book is refused.

Changing the ruling is one constant in `core` and its tests.

## What the tree holds that the acceptance text assumes

**Brought up to date by the development, 25 December 2026.** The facts below are as the create step found them at 499a995. Since then:
- **Fact 1:** Stories 3.1 (its first pull request), 3.2, 3.3 and 3.5 were on `main` when the development began. Story 3.4 landed on `main` while it was under way and is merged into this branch. The names are as listed.
- **Fact 4 is out of date in one part:** the matcher now drops invisible format characters itself, so a soft hyphen or a zero-width space no longer hides a term. A line-end hyphen and a joined "fi" still did, so the clean and the second reading are needed as designed.
- **Fact 8:** `test` runs the extraction tests on CI's runner, as said. The figures of the finished reader are in the Dev Agent Record.
- **Fact 12 still holds:** Group S is not merged, so on a running instance every save answers 503 `checks_unavailable`.

1. **The write path is designed and not built.** Stories 3.1 to 3.5 are not on `main` as code. Every name below that is theirs is **to be read again on the merged tree before Group A** (task P1): from 3.1 the registry, `CheckKind`, `Finding` and `checkOneText`; from 3.2 `app.Writer`, `Save` and its seven steps, `Change`, `Refusal`, `Finding`, `Invalid`, the one table of fields, `core.KeyShapes`, the per-route body limit, `Refusal.svelte`; from 3.4 and 3.5 the path table with a reader for each path, `CheckSnapshot`, and the console's route count.
2. **3.5's path table is by exact path.** Documents need a row that matches a pattern (decision 4).
3. **No migration and no grant.** 3.2 gives the console role SELECT and INSERT on `content_file`, and its path CHECK allows `knowledge/<id>.txt`. The schedule's Content row already names the text (schedule:155).
4. **The matcher does not normalise.** Its words are runs of letters and digits, lower-cased (3-1:304), with no normalisation (3-1:308). Under the prepared lists, in the trial, each of these passed unseen: "anx-" at a line's end with "iety" on the next line; "anxiety" with a soft hyphen in it; "trauma" with a zero-width space in it; "certified" written with a joined "fi". "self-" with "harm" on the next line was found.
5. **PDFium's text needs cleaning.** It turns joined letters into plain ones. A break at a typographic hyphen comes out as U+2010 and a line feed. A break at a typed hyphen comes out as U+0002 with the line feed gone, whether the word is "anx-iety" or "self-harm". So neither joining nor keeping the hyphen is right for both.
6. **With line-end hyphens cleaned and two readings, all three plants are found.** Through PDFium and the prepared lists: the first reading found "self-harm", the second "reduce anxiety" and "certified".
7. **What the library does by itself is not what this story wants.** By default it gives the sandbox the whole file system (`WithDirMount("/", "/")`) and writes to the process's own output. An empty `wazero.NewFSConfig()` and `io.Discard` replace both, and it still works in the read-only image. It needs `api.CoreFeaturesV2 | experimental.CoreFeaturesExceptionHandling`. Without `WithCloseOnContextDone(true)` a deadline stops nothing.
8. **Compiler or interpreter,** one CPU, `linux/arm64`, the shipped base image:

   | | Compiler | Interpreter |
   |---|---|---|
   | a small PDF | 2.2 to 3.3 s | 1.4 s |
   | least memory it ran in | 384 MB (failed at 256) | 256 MB (failed at 128) |
   | 1,080 pages, 4.6 million characters | 22 s; needed 825 MB, killed at 512 MB | 1.29 million characters in 60 s, then stopped cleanly at 512 MB |

   The interpreter reads a whole budget's text in about a minute, so it is the choice. Under the race detector it is some 18 times slower: 2 s for a one-page file and 23 s for one of 25,000 characters.

   **Real `linux/amd64` was not tried.** Under this machine's emulator the run ended in a Go memory fault, and so did a plain Go program with no library in it, so the fault is the emulator's. The same code built for amd64 ran clean four times under macOS's own translation. CI's runner is the first real one: the `test` job runs the extraction tests there (`.github/workflows/ci.yml:115`).
9. **Nothing in the tree knows a model's window.** `config` has the coach model's name (`server/config/config.go:99`, `:139`: `claude-opus-5-5`; `:336`: `INSTANCE_MODEL_COACH`) and no size. The Models page: "1M tokens is roughly 555k words or 2.5M Unicode characters on the current tokenizer". An exact count is a call to the vendor.
10. **The gates pass with the library in.** On the scratch tree denyscan found no forbidden capability and the seam check's 19 assertions passed with `infra/extract` present. `app` may import `infra`, and `infra` imports nothing of the module (`server/cmd/seamcheck/layout.go:77-88`).
11. **The console takes JSON only.** 3.2 rejected multipart, since the guard and a test refuse it, and sends an image as base64 on a route with its own body limit (its decision 11). The server sets no write timeout (`server/cmd/instance/wire.go:54` sets the header's alone), so a two-minute answer is not cut by the instance. What the host's proxy does is not known.
12. **Running saves wait for Story 3.1's Group S.** Until then every save, this story's included, answers 503 `checks_unavailable`.

## Story

As the owner acting as operator,
I want to upload my documents and have each one checked before it is kept,
So that my mentor can range over my material, and nothing in it makes a claim I cannot make.

## Acceptance Criteria

As the epics give them (epics:889-896; the story statement is epics:883-885). The numbering is this file's own. Each criterion drops the epics' "Then" or "And", opens with a capital and ends with a full stop. No other word differs.

**Given** the Knowledge base tab
**When** the operator uploads a PDF, Word, Markdown or plain-text document

1. **AC 1.** It is extracted to text and checked against the profile's lexicon and claims rules before anything is stored; the original file is not kept (FR-36; AD-13).
2. **AC 2.** A planted clinical term (CCR-24) and a planted outcome claim (CCR-11) are each refused before storage, with the offending passage and the CCR named (FR-36; SM-6).
3. **AC 3.** An accepted upload is stored as extracted text in a draft revision (FR-36, FR-57).
4. **AC 4.** The tab shows the corpus size against the configured model's context budget (the default coach model from configuration until Epic 5 adds model selection), and refuses an upload that would exceed it, with the reason (FR-37).
5. **AC 5.** The operator can remove a document, as a revision.
6. **AC 6.** An extraction that fails is refused with a plain reason and stores nothing.

**How each is read here.**
- **AC 1.** "Word" is `.docx`. An older `.doc` is refused with a reason that says what to do. "The profile's" is the head draft's, as `Save` has it.
- **AC 2.** In each of the four formats, and across a line-end hyphen in a PDF.
- **AC 3.** One file in `content_file` for each document, in a revision whose `change_kind` is `content`.
- **AC 4.** The size is an estimate and the tab says "about". The budget is Ruling 2's.
- **AC 5.** The new revision lacks the file. Earlier ones keep it.
- **AC 6.** "Fails" takes in a damaged, locked, scanned, unreadable, unsupported or too slow file.

## The design, as this story leaves it

```text
server/infra/extract/      NEW
  extract.go         Text(ctx, data, maxText) (Result, error): the format by content; the sentinels
  pdf.go             the one file that imports go-pdfium and wazero
  docx.go            archive/zip and encoding/xml
  testdata/          three small PDFs of made-up words
server/core/
  document.go        NEW: Document, KindKnowledgeDocument registered, CleanDocument, its check, form and reader
  budget.go          NEW: Tokens, Budget, Words
  manifest.go        the path table gains the knowledge row
  lexicon's matcher, kinds.go, snapshot.go   Finding gains Label and At; the label in CheckSnapshot's key
server/config/config.go          the coach model's window
server/storage/console/          one read: the head's documents
server/app/
  write.go           two fields; the upload's steps; the document's name on a finding
  knowledge.go       NEW: the tab's read; one document's text
server/transport/console/        four routes
server/cmd/instance/             the extractor, the budget and the identifiers' randomness handed in
server/cmd/lexiconcheck/         the content row prints the label
server/cmd/seamcheck/            the route list; infra/extract in the required packages
server/go.mod, server/go.sum     two direct modules, one indirect
web/console/                     Knowledge.svelte, Frame.svelte, tabs.ts, Refusal.svelte, api.ts, unsaved.ts, copy.json
server/transport/web/static/     rebuilt and committed
```

Nothing else changes: no migration, no grant, no schedule entry, no required check, no pack file, no workflow, no change to the image's recipe.

### Decisions

1. **An upload is a save.** Two rows join `app`'s one table of fields: `document_add`, whose value is a new member of `Change`, `Document{Name string; Data []byte}`; and `document_remove`, a text holding a document's identifier. There is no second function (spine:165). For `document_add` 3.2's seven steps run in their order, with these inside them:
   - **Step 2, the shape:** the name's bounds; the file's size; the format; the extraction; the cleaning; whether there is text and whether it reads as words. A text longer than the whole budget is `too_much_text`, which needs no head.
   - **Step 3:** the key shapes, over the name and the text.
   - **Step 4, once the head is read:** the name against the names kept, the count against 200, the size against the room left. This is before the lexicon, so an operator over the budget is not first sent to mend passages.
   - **Step 5:** `CheckKind` on the new document alone, under the head's profile. Every finding refuses. 3.2's rule that a finding refuses only for the field being saved would let all of them through, since the save's field is `document_add` and the finding's is `document`. **Read again at the code review:** inexact. `app`'s `ownFindings` already gives a one-field kind's findings the saved field, so they would have refused under 3.2's rule as well; what this step settles is the finding's field, its label and its cut (row 28).
   - For `document_remove`, step 4 finds the identifier in the head, or answers `unknown_document`; steps 3 and 5 have nothing to read. Its checks record holds `shape` alone; an upload's holds `shape`, `key_shapes` and `lexicon`; the kind is `knowledge_document` (3.2's decision 7). A draft over its budget can always have a document removed, and other fields still save.
   - **One extraction at a time.** A second upload while one is read answers `ErrBusy` at once, 503 `busy`.
   - **Cost:** a stale `parent` is found after the file is read, up to two minutes in. The page keeps the chosen file and sends it again.
2. **The extractor is `server/infra/extract`,** a concrete package with no interface (spine:44). `Text` answers the text, the pages with none, and sentinel errors: unsupported, old Word, locked, unreadable, too slow, too much text.
   - **The format is read from the content, never from the name:** `%PDF-` in the first 1,024 bytes; a zip holding `word/document.xml`; the old Office signature (`old_word_format`); UTF-16, if it opens with that byte-order mark; otherwise text, if it is UTF-8 with no zero byte. Text that opens with `{\rtf`, `<!doctype html` or `<html`, in any case, is unsupported, and so is any other zip. Markdown is kept as it is written.
   - **PDF:** the settings of fact 7; the interpreter; 4,096 memory pages (256 MiB); a runtime made for the file and closed after it; pages read in order and joined by one line feed, so a phrase across two pages is read whole. Reading stops as soon as the text passes the whole budget (`too_much_text`). A page with no text is counted. A panic in the library is recovered and is "unreadable".
   - **Word:** `word/document.xml`, then footnotes and endnotes. Text in a run; a tab and a break inside a run; a no-break hyphen as "-"; a soft hyphen as nothing; a blank line after each paragraph, table cells included. Deleted and moved-away text, field instructions and the fallback copy of a drawing are left out; inserted text is in. Headers, footers and comments are left out. At most 64 MiB unpacked, measured as it is read and not as the archive states.
   - **The limit is 120 seconds,** on the request's context. It is twice what the interpreter needs for a full budget on one CPU.
   - **Rejected: the compiler** (fact 8). **Rejected: a worker process.** It would be a third binary in the image, with a pipe to keep between two of them.
   - **Cost:** numbered lists in Word lose their numbers, which are not in the text. A PDF's reading order is PDFium's. A deadline does not interrupt the library's start, which adds up to a second or two.
3. **`core.CleanDocument` decides what the text is,** and what is checked is exactly what is stored and what the model will read. In order:
   - every line ending, form feed and vertical tab, U+0085, U+2028 and U+2029 to a line feed;
   - removed: every control character but the tab, the line feed and U+0002; U+200B, U+FEFF, U+061C, U+200E, U+200F, U+202A to U+202E, U+2060 to U+2064 and U+2066 to U+2069;
   - every other space character to a space;
   - to "-" and a line feed: soft hyphens (U+00AD) at a line's end, and each U+0002 or U+FFFE, with the line feed that may follow it. Every other soft hyphen is removed;
   - U+2010 and U+2011 to "-"; U+FB00 to U+FB06 to their letters;
   - each run of U+200C and U+200D removed, unless a letter or a mark that is not Latin stands on both sides of it: other scripts need them;
   - spaces and tabs at a line's end removed; at most one blank line in a row; none at either end. Spaces at a line's start stay, since Markdown means something by them.

   No text left is `no_text`. More than one in twenty of the characters that are not spaces being U+FFFD or private-use is `unreadable_text`: a PDF whose font hides its letters. The order matters: cleaning twice must give what cleaning once gives, or the strict reader of decision 4 refuses a stored document. The create step ran this order over three million short random strings of these characters and found no difference; an earlier order of its own failed.
   - **The kind's check reads the text twice:** as it is, and with each "-" and line feed between two letters taken out, together with the spaces and tabs that open the next line (fact 6). A finding of the second reading is dropped when the first has one of the same rule whose passage is the same once spaces and hyphens are taken out of both, so one plain hit is one finding.
   - **Rejected: joining at the clean.** "self-harm" across a line would be stored as "selfharm" and pass.
   - **Cost:** a second reading of 1.25 million characters is under a tenth of a second. The second reading's passage shows the joined word. A term cut by Markdown's own marks (`anx**iety**`), a look-alike letter and a full-width letter still pass, as they do everywhere (3-1:308). So does a phrase broken twice, once at its own hyphen and once inside a word ("evidence-" / "based treat-" / "ment"): each reading sees half of it.
4. **One kind, one file for each document.** `KindKnowledgeDocument` (`knowledge_document`), `Operator` true, `ScopeOperator`, the outcome list as CCR-11. The value is `Document{Name, Text}`. The path is `knowledge/<id>.txt`, where `<id>` is a `DocumentID`: 128 random bits in lowercase base32, 26 characters (spine:272), the randomness handed in by `cmd`. `app` makes and encodes it; `core` holds only the shape, since its import list has no base32.
   - The bytes are the name, a line feed, an empty line, the text, a line feed. The reader is strict: bytes that are not their own canonical form are an error, the cleaning included.
   - The path table's row is a pattern, `knowledge/` and 26 characters of base32 and `.txt`. Its field name is `document`.
   - The name: one line, 1 to 120 characters, no control character. It is cleaned and checked as the text is. The page fills it from the file's own name without its ending, in composed form, and the operator may change it. A name that equals a kept one, case folded, is `name_in_use`.
   - **Rejected: the name in the path.** The path CHECK takes no space and no capital, and a rename would be a new document.
   - **Rejected: a JSON file.** The text is what a person reads in the repository's history.
   - **Cost:** the cleaning rules are now a stored form. A later change to them makes an older document unreadable, so it is a story with a plan for what is stored.
5. **A finding names its document.** `core.Finding` and `app.Finding` gain `Label`, empty for every other kind. For this one it is the document's name. `app` makes a switch's findings one when field, **label**, passage and rule are equal (`distinct`, in `write.go`; `CheckSnapshot` itself makes nothing one, as P1 found and the code review confirmed): without the label in that key, one sentence in two documents would name only the first. `lexiconcheck`'s content row prints the label. So a refused profile switch, and a red CI run, says which documents.
   - **An upload's findings are all listed, up to 200, and `More` counts the rest.** The operator mends the file elsewhere and each try is a whole upload, so twelve at a time would cost many.
   - **A document's passage is at most 400 characters,** in an upload's answer and in a switch's: a longer one is cut around the hit, at spaces, with "…" at each cut. The matcher knows where the hit begins and today does not say; `core.Finding` gains `At`, the offset in the passage. The finding's `Term` will not do, since it can be another form of the word or a construction's name (3-1:331).
   - **A switch's list stays uncut.** 3.5 asks this story to look again at its length: a document's entries are now short, and the operator needs them all.
   - A key shape is reported by its rule, withheld, as 3.2 has it. **Cost:** in a long document the operator is not told where it is.
6. **The size and the budget, in `core`.** `Tokens(n)` is the canonical bytes over 2.5, rounded up, in whole numbers. The corpus is the sum over the head's documents. `Budget(window)` is half. `Words(tokens)` is 555 for each thousand, for showing.
   - `config` maps the configured coach model to its window: `claude-opus-5-5` to 1,000,000. A model it does not know has 200,000, the smallest window on the Models page, and the tab says so. `cmd` hands the number in.
   - Bytes and not characters: they are equal for plain English, and higher for every other script, which leans to refusing.
   - `over_budget` carries the document's size and the room left. `too_much_text` carries neither: the reading stopped before the size was known.
   - **Rejected: the vendor's own count.** It sends the text to the vendor before the operator has published anything, and needs a key.
   - **Cost:** the estimate is wrong by some amount for every document. Half the window is what absorbs it.
7. **Four routes,** each through `g.guard(` and each for a signed-in operator:
   - `GET /v1/console/knowledge` answers `{"revision_id", "documents": [{"id", "name", "words"}], "words", "budget_words", "model_known", "limits": {"file_bytes", "documents"}}`, the documents by name.
   - `POST /v1/console/knowledge` takes `{"parent", "name", "data"}`, the file in base64. It alone takes a body of 14,680,064 bytes: a file of 10 MiB and its wrapping. It answers what a save answers, and `empty_pages`.
   - `POST /v1/console/knowledge/remove` takes `{"parent", "document"}`.
   - `GET /v1/console/knowledge/{file}` answers one document's stored text as `text/plain; charset=utf-8`, or 404. The original is gone, so this is how the operator sees what was kept. 3.2's route helper fills `{file}` as `a.js`, which is a 404 here: it gains a case that asks for the fake's own document (3-2's trap on the helper).
   - The refusals are 3.2's. `invalid` gains `size` and `room`, in words, for `over_budget` alone; a finding gains `label`.
   - **Rejected: multipart** (fact 11). **Cost:** a 10 MiB file is held about three times over while it is decoded, 40 MB beside the reader's 250.
8. **Fourteen reasons join 3.2's:** `no_name`, `name_in_use`, `file_too_large`, `unsupported_format`, `old_word_format`, `password_needed`, `unreadable_file`, `no_text`, `unreadable_text`, `took_too_long`, `too_much_text`, `over_budget`, `too_many_documents`, `unknown_document`. `not_utf8`, `too_long`, `not_one_line` and `control_character` are 3.2's own, for the name.
9. **Nothing of a document reaches a log:** not its name, not a passage, not the library's own message, which can quote the file. A refused upload logs 3.2's fixed message with the field `document_add` and the count. An `*Invalid` holds the reason's word and drops the library's error, so nothing downstream can log it.
10. **The tab.** `Knowledge.svelte` replaces the tab's placeholder, which is held in `Frame.svelte`, `tabs.ts` and the copy table. From the top: what may be uploaded, the size line, the file and name controls with "save draft", the list. Each row has the name, its size in words, a link to its text, and "remove", which asks once. Draft copy, each a row of `copy.json`, read under every list and both profiles with no finding in the trial:
    - "Your mentor ranges over the documents you keep here. Upload a PDF, a Word document (.docx), a Markdown file or a plain-text file, up to 10 MB." "Each file is turned into text and checked. Only the text is kept, so keep your own copy of the file." "Do not upload anything about a member, or a document you have no right to use."
    - "About {used} words kept, of about {budget} this model has room for." "This model’s size is not known here, so a smaller limit is used." "Your documents no longer fit this model. Remove a document, or have a model with more room set."
    - "Reading the file. A long PDF can take two minutes." "{n} pages held no text and were left out." "Another file is being read. Try again when it has finished." "Remove {name} from the draft? Earlier revisions keep its text."
    - The reasons, in decision 8's order: "Give the document a name." "A document with this name is already kept. Remove it first, or use another name." "This file is larger than 10 MB." "This file is not a PDF, a Word document (.docx), a Markdown file or a plain-text file." "This is an older Word file (.doc). Save it as .docx and upload that." "This file is locked with a password. Upload a copy without one." "This file could not be read. It may be damaged or cut short." "No text was found. A scanned page is a picture of words, and only text can be read here." "The text in this file comes out as symbols and not as words. Save it again from the program that made it, or paste the text into a plain-text file." "Reading this file took too long. Split it into smaller files." "This document alone is longer than the {budget} words this model has room for. Upload a shorter one." "This document is about {size} words, and there is room for about {room}. Remove a document or upload a shorter one." "There are already 200 documents. Remove one first." "That document is no longer in the draft."
    - The size is never a percentage (spine:284), and it is not drawn as a bar, which would be one. The form reads the file's size before it sends. A refusal shows `Refusal.svelte` under the control, and the chosen file and name stay.
    - A finding that carries a label shows it beside its field, in the Business tab's switch too.
11. **The seam check** gains the four routes, and `infra/extract` in `requiredPackages`, once the changeset is applied.

### The tests

| Package | Test | What it holds |
|---|---|---|
| `infra/extract` | `TestEachFormatIsRead` | the same sentences from a PDF, a Word file, Markdown and plain text, UTF-8 with a mark and UTF-16 both ways |
| `infra/extract` | `TestAFormatIsToldByItsContent` | a PDF with bytes before its header, an old Word signature, a spreadsheet's zip, RTF, HTML and a file with zero bytes: each its own answer, from the bytes alone |
| `infra/extract` | `TestABadFileIsRefusedByItsReason` | a PDF cut short, noise after `%PDF-`, a locked PDF, a zip cut short, a Word file with broken XML: each its sentinel, no text and no panic |
| `infra/extract` | `TestWordTextIsWhatAReaderSees` | inserted in; deleted, moved away, instructions, fallback, header and comment out; footnotes in; tab definitions are not tabs; a soft and a no-break hyphen |
| `infra/extract` | `TestTheReaderIsBounded` | a deadline already near stops a PDF as too slow; text past the bound stops as too much; a Word part whose bulk is an XML comment past 64 MiB is "unreadable", and one just under is read |
| `infra/extract` | `TestADeadlineReachesTheSandbox` | an endless loop, a WebAssembly module of some forty bytes written in the test, run under the reader's own settings, stops at a 200 ms deadline; the test has a ten-second guard of its own |
| `infra/extract` | `TestAHyphenAtALinesEnd` | the typeset PDF gives U+2010 and U+0002 where fact 5 says, so a new release of the library that changes this is seen |
| `infra/extract` | `TestTheSandboxHasNothing` | the settings: no directory mounted; nothing on the process's output while a damaged file is read |
| `infra/extract` | `TestEmptyPagesAreCounted` | a page of text and two without: the text, and 2 |
| `core` | `TestCleanDocument` | each line of decision 3 with its input and output; a few hundred thousand random strings of its characters, each cleaned twice; a joiner kept in Persian and removed in English |
| `core` | `TestUnreadableText` | one in twenty passes and one more does not; empty and all-space are `no_text` |
| `core` | `TestADocumentIsReadTwice` | "anx-" / "iety", the same with a soft hyphen and with the second line indented, "self-" / "harm" and "certi-" / "fied" each found; one plain hit in a sentence with a line-end hyphen is one finding; the label is the name; a term in the name |
| `core` | `TestTheDocumentFormIsPinned`, 3.5's `TestEveryContentPathReadsBack` | golden bytes; reads back; an uncleaned text, a missing blank line and a bad path are errors |
| `core` | `TestTheBudget` | the estimate at 0, 1, 2, 3 and 5 bytes; half; words; the figures of Ruling 2 |
| `core` | 3.1's `TestEveryKindHasOneCheckAndOneSerialisation` and the tests that walk the registry | gain the kind |
| `core` | `TestAFindingNamesItsDocument` | one refused sentence in two documents is two findings of `CheckSnapshot`, each with its label; a passage of 1,000 characters is cut around its hit, for a list's term in another form and for a construction |
| `config` | `TestTheCoachModelsWindow` | the default's; an unknown model's, marked as not known |
| `storage/console` | `TestTheHeadsDocuments` | the head's documents and no other revision's, no other content file |
| `app` | `TestAPlantInAnUploadIsRefused` | for each of the four formats: a condition term as CCR-24 and an outcome claim as CCR-11, each with its passage and the document's name, and no row stored; the same for the typeset PDF, whose claim is cut by a line-end hyphen; the same file without them is stored |
| `app` | `TestAnUploadIsARevision` | the path, the bytes, `content`, the parent; no byte sequence of the uploaded file in any row; a later name save still carries the document |
| `app` | `TestAnUploadUsesTheStoredProfile` | "See your progress through the three units." is stored under teaching and refused under wellbeing; the switch to wellbeing is refused and names the document |
| `app` | `TestTheBudgetRefusesAnUpload` | one token under is stored and one over is `over_budget` with its size and the room; over the budget with a plant in it is still `over_budget`; a draft over its budget takes a removal and a name |
| `app` | `TestRemovingADocumentIsARevision` | the file gone from the new head and present in its parent; an identifier not in the head is `unknown_document`; a path or an empty text is too |
| `app` | `TestEveryUploadReasonStoresNothing` | thirteen of decision 8's fourteen reasons, each by its word and field, with no row (`unknown_document` is `TestRemovingADocumentIsARevision`'s); the answer's own text holds the word and nothing of the library's; `ErrBusy` while one upload is held open |
| `app` | `TestAnUploadListsItsFindings` | 201 passages: 200 and `More` 1; the switch lists all 201 |
| `app` | `TestTheTabsRead` | the head's documents by name, with their words, the sum, the budget and whether the model is known; an empty draft; one document's text; another revision's document is not found |
| `transport/console` | 3.2's tests that walk the routes; `TestTheKnowledgeRoutes` | four more; the keys of decision 7; a body of 13 MiB is read whole here, and 3.2's `TestTheImageRouteTakesALargerBody` leaves this route out by name and holds every other; text as `text/plain`; 404; 503 `busy` |
| `cmd/lexiconcheck` | 3.4's `TestTheContentRow` | a refused sentence in a document is printed with the document's name |
| `cmd/instance` | the log scan | an uploaded name and passage planted; neither in the log |

## Earlier instructions this story does not follow

- **"At most twelve findings are returned"** (3.2's decision 2), for an upload (decision 5).
- **"a finding refuses the save only when its field is the field being saved"** (3.2's decision 2), for an upload (decision 1).
- **Each later kind "sets `Field` to a name the operator can find: the document, the unit"** (3.5's "Owed to later stories"). `Field` is the fixed word `document`, and the name is in `Label`: a field name is a key of the copy table, and the operator's own text cannot be one.
- **"The image route alone takes a body"** over 64 KiB (3.2's decision 11): two routes do.
- **`Change` takes "one of the three members"** (3.2's decision 1): there are four.
- **"Do not split on newlines before matching"** (3-1:619) is kept. The second reading is an addition to it.
- **A text's own canonical form** (3.1's `canonicalText`) is not used, nor the structured form 3.1 names for a kind with fields: a document has a name and is cleaned, and its file is for reading.

## Tasks / Subtasks

### Preconditions

- [x] **P1.** Stories 3.2 and 3.5 are on `main`: `git grep -n 'Writer) Save(' -- 'server/app/*.go'` and `git grep -n 'CheckSnapshot(' -- 'server/core/*.go'` each find the function. If either does not, stop: write `failed: Story 3.2 or 3.5 is not on main` to the result file and change nothing else. Then read every name of fact 1 and record each difference.
- [x] **P2.** Whether Story 3.4 is on `main`, for the route count and for what reads a snapshot in CI. Whether Story 3.1's Group S is merged (3.2's task P9 says how to tell).
- [x] **P3.** The counts of the day: console routes, the seam check's routes and assertions. This story adds four routes and no assertion.
- [x] **P4.** go-pdfium's and wazero's releases since v1.22.0 and v1.12.0, and any advisory against them. A newer version is a change to the changeset: record it, and take the pinned one unless an advisory names it.
- [x] **P5.** The coach model's name in `config`, and its window on the Models page. If either has moved, decision 6's table follows the page.
- [x] **P6.** The branch is clean and cut from `main`; both gates exit 0 on that tip; Postgres, Node and Docker as 3.2's P5 to P7 ask. The acceptance text, read again at the heading "Story 3.6".

### Working rules

3.2's "Working rules" hold here word for word: one commit per group, staged by name, the tree green at each; the scans and both gates before and after a commit; a scratch database of the session's own; the web build and its committed copy in one commit; the walk on `localhost` only.

### Group A0: the changeset (delegated ruling 1)

- [x] **A0.** Apply `docs/decisions/CHANGESET-document-extraction-2026-12-25.md` to the spine with its checks, and move its status line. The sprint row reads `in-progress`. If the write is refused, record it, leave the changeset unapplied, put the edit in the owner-queue file, and carry on.

### Group A: the extractor (AC 1, 6)

- [x] **A1.** The two modules. `go.mod` gains them and one indirect, and `go mod tidy` raises three `golang.org/x` modules. denyscan and the seam check pass.
- [x] **A2.** `extract.go`, `docx.go`, `pdf.go` and their tests. Word files and simple PDFs are built in the test. The three PDFs in `testdata/` are the ones a test cannot build simply: one typeset by a browser with a hyphen at a line's end, one locked, one with a page that is only an image. Their words are made up.
- [x] **A3.** Time the package under `-race`. It should add no more than a minute to the `test` job; if it does, use fewer files, not a skipped test.

### Group B: `core` and `config` (AC 1 to 4)

- [x] **B1.** `CleanDocument` and the unreadable test (decision 3).
- [x] **B2.** The kind, its two readings, its form, its reader, the pattern row, `Label` and `At`, the key of `CheckSnapshot`, and `lexiconcheck`'s line (decisions 4 and 5).
- [x] **B3.** The estimate and the budget; the model's window (decision 6).

### Group C: the store and `app` (AC 1 to 6)

- [x] **C1.** The head's documents, one literal statement. Run the seam check.
- [x] **C2.** The two fields, the steps inside `Save`, the reasons, `ErrBusy`, the findings' limits (decisions 1, 5 and 8).
- [x] **C3.** The tab's read and one document's text. The `app` tests of the table.

### Group D: the console (AC 1 to 6)

- [x] **D1.** The four routes, the body limit, the seam check's lists, the log scan (decisions 7, 9 and 11).
- [x] **D2.** The tab, the refusal's label, the copy rows (decision 10). Rebuild, copy and commit the static site.
- [x] **D3.** `cmd/instance` hands in the extractor, the budget and the randomness.

### Group E: proofs

- [x] **E1.** The mutation table, by one script, each row both ways, in a scratch worktree.
- [x] **E2.** Every check CI runs, as 3.2's task G2 lists them. The deploy check if Docker runs, and in that image, on `linux/arm64` or a real amd64 machine and not an emulated one, a PDF read with 512 MB and one CPU. Record the time, the memory and the binary's size.
- [x] **E3.** The walk, by 3.2's decision 18's scratch command. Record what each showed: the empty tab; one file of each format saved and listed, with its text opened; a PDF with a planted condition term and a planted claim refused with both passages and both identifiers; the same with the term cut by a hyphen at a line's end; a scanned, a locked and a damaged PDF, each with its reason; a file over the room left, with the budget handed in small; a document removed, and the size line following; the switch to wellbeing refused with the document named; the page used by keyboard alone.
- [x] **E4.** The scans and both gates over the tip and the pushed range.

### Group F: the record

- [x] **F1.** The Dev Agent Record: what P1 to P5 found, each decision that changed, the walk, the mutation results, the figures of A3 and E2.
- [x] **F2.** `deferred-work.md`: dw:239 met for this kind; every line of "Owed to later stories" below.
- [x] **F3.** The owner-queue file. Status and the sprint row `review`.

### Review Findings

Code review, 25 December 2026, on `claude-fable-5-1`: three reviewers in parallel (Blind Hunter 7, Edge Case Hunter 6, Acceptance Auditor 3), 16 findings, 15 after one merge, each read against the code by the reviewer before it was rated: 8 patched (5 in code, 3 in this file), 4 deferred, 3 dismissed. The record of the review is under "Dev Agent Record".

- [x] [Review][Patch] A key a PDF's width broke across two lines passed the key-shape gate: `KeyShapes` read the text as it was, and no shape has a line feed in it [server/core/keyshapes.go] — the text is read unwrapped as well, with and without its format characters; `TestAKeyWrappedAtALineIsFound` and the case "wrapped in the text" of `TestEveryUploadReasonStoresNothing` hold it.
- [x] [Review][Patch] A text file that quotes `%PDF-` in its first 1,024 bytes was refused as an unreadable PDF (two reviewers; the validation round had left it) [server/infra/extract/extract.go] — when PDFium cannot read a file whose mark is not at its very start, the file is read as text; two cases of `TestAFormatIsToldByItsContent` hold it, one of them bytes that quote the mark and are no text.
- [x] [Review][Patch] A browser that went away while its file was read, up to two minutes in, was logged as "draft not saved" at `Error`, as if the store had failed, and answered 503 to no one [server/transport/console/console.go, server/app/write.go] — `Save` passes the context's own error on, and the transport logs "draft save abandoned" at `Info`; `TestAnAbandonedUploadIsNotAStoreFailure`, in `app` and in the console's transport, holds it.
- [x] [Review][Patch] `NewWriter` took a zero `DocumentSettings` and failed inside the first upload's request, on a nil function [server/app/write.go] — it refuses at construction, as the instance does a missing pack loader; `TestNewWriterNeedsItsSettings` holds it, and `cmd/instance`'s `publish_test.go` passes the settings.
- [x] [Review][Patch] Nothing held that the deadline reaches the sandbox itself, as distinct from the reader's own loop [server/infra/extract/pdf.go] — `TestACancelledSandboxReadsNothing` is a canary: a sandbox made on a cancelled context reads nothing.
- [x] [Review][Patch] This file said `CheckSnapshot` makes findings one, named one test for the owner where there are three, and counted fourteen reasons in a test that holds thirteen [this file] — corrected in decision 5, under "Owed to later stories" and in the tests table; and, from the review's own mutation run, row 28 and the note in decision 1.
- [x] [Review][Defer] `name_in_use`, `too_many_documents` and a moved draft are told only after the file is read, with the one extraction slot held [server/app/write.go] — deferred, decision 1's accepted cost; in `deferred-work.md`.
- [x] [Review][Defer] The profile switch's refusal list is uncut, and 200 documents can make a response of megabytes [server/app/write.go] — deferred, pre-existing from Story 3.5 and kept by decision 5; a design question, in `deferred-work.md`.
- [x] [Review][Defer] Two names equal under Unicode normalisation are both kept [server/app/knowledge.go] — deferred, in `deferred-work.md`.
- [x] [Review][Defer] A `.docx` whose main part is not at `word/document.xml` is refused as unsupported (suspected, not tried) [server/infra/extract/docx.go] — deferred, in `deferred-work.md`.

Dismissed, each read against the code: an oversize body and a malformed one are both 400, so the tab says "larger than 10 MB" for either (Story 3.2's convention; the form checks the size first, and a PDF of no pages told as unreadable, a nit inside the `%PDF-` finding, is right); the window figures, read again on the vendor's page (one million tokens for the default model, 200,000 the smallest, "roughly 555k words"); the PDFium licence notice, already in `deferred-work.md`. The publisher's refusal built without `distinct`, which the auditor saw beside a record finding, is pre-existing from Story 3.4 and is in `deferred-work.md`.

## Guards made to fail on purpose — the mutation table

3.2's rules: **(a)** mutates the product and exactly the named tests go red; **(b)** keeps the mutation, neuters the guard, and the suite goes green.

| # | Mutation | Must fail |
|---|---|---|
| 1 | An upload is stored without `CheckKind` | `TestAPlantInAnUploadIsRefused`, `TestAnUploadUsesTheStoredProfile`, `TestAnUploadListsItsFindings` |
| 2 | The check reads the text once, as it is | `TestADocumentIsReadTwice`, `TestAPlantInAnUploadIsRefused` |
| 3 | The check reads only the joined text | `TestADocumentIsReadTwice` |
| 4 | The clean removes U+0002 with the other control characters | `TestCleanDocument` |
| 5 | The clean leaves the soft hyphen | `TestCleanDocument`; also `TestTheDocumentFormIsPinned`, `TestTheTabsRead`, `TestUnreadableText` |
| 6 | The document's name is not checked | `TestADocumentIsReadTwice` |
| 7 | The upload is checked under teaching whatever is stored | `TestAnUploadUsesTheStoredProfile` |
| 8 | The finding carries no label | `TestADocumentIsReadTwice`, `TestAFindingNamesItsDocument`, `TestAPlantInAnUploadIsRefused`, `TestAnUploadUsesTheStoredProfile`, `TestTheContentRow`, `TestADocumentIsPublished` |
| 9 | The budget is not asked | `TestTheBudgetRefusesAnUpload`, `TestEveryUploadReasonStoresNothing` |
| 10 | The budget is asked after the lexicon | `TestTheBudgetRefusesAnUpload` |
| 11 | The budget is the whole window | `TestTheBudget`; also `TestEveryUploadReasonStoresNothing`, `TestTheBudgetRefusesAnUpload`, `TestTheTabsRead` |
| 12 | An unknown model takes the default model's window | `TestTheCoachModelsWindow` |
| 13 | A removal is refused while the draft is over its budget | `TestTheBudgetRefusesAnUpload` |
| 14 | A removal keeps the file | `TestRemovingADocumentIsARevision`; also `TestADocumentIsPublished`, `TestTheBudgetRefusesAnUpload`, `TestTheTabsRead` |
| 15 | The uploaded bytes are stored in place of the text | `TestAnUploadIsARevision`; also `TestADocumentIsPublished`, `TestAPlantInAnUploadIsRefused`, `TestAnUploadListsItsFindings`, `TestAnUploadUsesTheStoredProfile`, `TestEveryUploadReasonStoresNothing`, `TestRemovingADocumentIsARevision`, `TestTheBudgetRefusesAnUpload`, `TestTheTabsRead` |
| 16 | A locked PDF reads as an empty one | `TestABadFileIsRefusedByItsReason` |
| 17 | The runtime is made without `WithCloseOnContextDone` | `TestADeadlineReachesTheSandbox`; also `TestTheReaderIsBounded` |
| 18 | The library's own file system setting is left | `TestTheSandboxHasNothing` |
| 19 | The 64 MiB limit is taken off | `TestTheReaderIsBounded` |
| 20 | Word's deleted text is kept | `TestWordTextIsWhatAReaderSees` |
| 21 | The format is taken from the first two bytes, `PK` | `TestAFormatIsToldByItsContent` |
| 22 | The list is cut at twelve | `TestAnUploadListsItsFindings` |
| 23 | The larger body limit is given to every route | `TestTheImageRouteTakesALargerBody` |
| 24 | An `*Invalid` keeps the library's message | `TestEveryUploadReasonStoresNothing` |
| 25 | The reader takes a text that is not clean | `TestTheDocumentFormIsPinned` |
| 26 | The joiners are read before the other marks are removed | `TestCleanDocument` |
| 27 | The label is left out of the key by which `app` makes a switch's findings one | `TestAnUploadUsesTheStoredProfile` |
| 28 | An upload's findings refuse only for the field `document_add` | `TestAPlantInAnUploadIsRefused`, `TestAnUploadListsItsFindings`; `TestAnUploadUsesTheStoredProfile` stays green, since `ownFindings` gives the findings the saved field anyway (seen at the code review) |
| 29 | Word's hidden text is read | `TestWordTextIsWhatAReaderSees` |
| 30 | The bound on one XML token is taken off | `TestTheReaderIsBounded` |
| 31 | The bound on XML depth is taken off | `TestTheReaderIsBounded` |
| 32 | The clean leaves the variation selectors | `TestCleanDocument` |
| 33 | Two files are read at once | `TestEveryUploadReasonStoresNothing` |
| 34 | The deadline's own error is handed on | `TestTheReaderIsBounded` |
| 35 | A cut passage may lose part of its hit | `TestAFindingNamesItsDocument` |
| 36 | `lexiconcheck` does not print the label | `TestAFindingsLabelIsPrinted`, `TestTheContentRow` |
| 37 | `app`'s finding drops the label | `TestADocumentIsPublished`; also `TestAPlantInAnUploadIsRefused`, `TestAnUploadUsesTheStoredProfile` |
| 38 | The name's bound is one more | `TestADocumentsNameIsOneShortLine` |
| 39 | A stored document that does not read is let through | `TestAStoredDocumentThatDoesNotReadIsAStoreFailure` |
| 40 | The head's documents are every file of the revision, not `knowledge/` alone | `TestTheHeadsDocuments` |
| 41 | An empty page is not counted | `TestEmptyPagesAreCounted` |
| 42 | The upload route has no body limit of its own | `TestTheKnowledgeRoutes` |
| 43 | UTF-16 big-endian text is not decoded | `TestEachFormatIsRead` |
| 44 | The threshold for unreadable text moves by one twentieth | `TestUnreadableText` |
| 45 | The key-shape gate does not read the text unwrapped (the review's patch) | `TestAKeyWrappedAtALineIsFound`; in `app`, `TestEveryUploadReasonStoresNothing` |
| 46 | `Save` treats the caller's cancelled context as any other error (the review's patch) | `TestAnAbandonedUploadIsNotAStoreFailure`, `app` |
| 47 | The transport logs an abandoned save as not saved (the review's patch) | `TestAnAbandonedUploadIsNotAStoreFailure`, console |
| 48 | `NewWriter` takes a zero `DocumentSettings` (the review's patch) | `TestNewWriterNeedsItsSettings` |
| 49 | A file PDFium cannot read is never read as text (the review's patch) | `TestAFormatIsToldByItsContent` |
| 50 | The sandbox is made on the background context, not the caller's (the review's patch) | `TestACancelledSandboxReadsNothing` |

A row that turns another test red as well is recorded with that test's name, and the table is amended.

**Result, 25 December 2026: all 37 rows, (a) red and (b) green.** Rows 29 to 37 were added by the development: 29 to 35 for what the validation round found, 36 and 37 for the label's last two steps. Row 27 was moved from `core` to `app`, where findings are in fact made one.

**At the code review, the same day:** all 37 run again by the review's own script in a scratch worktree, each file put back byte for byte, the worktree clean at the end; 36 red in every test named, and row 28 red in two of its three (amended above). Rows 38 to 44 are the review's, for tests the table named no row for; 45 to 50 are for its patches. All 13 red. (b) was not run again at the review. `TestAHyphenAtALinesEnd` has no row: it is a canary on the library's output, not on this code.

## Dev Notes

### Traps

- **The pack as signed has no rule for a condition term.** `core` and `app` tests build their own lists, as 3.2's do: 3.1's `testLexicon` is private to `cmd/lexiconcheck` and reads through `adapters/pack`, which `app` may not import.
- **CCR-11 needs a claim, CCR-24 only a term.** "The method reduces anxiety." is CCR-11 and "It helps with trauma." is CCR-24. "Anxiety is a common word." is no finding at all, so it is no plant.
- **One word can hide the test.** "This is a cure" is found with or without the cleaning. The hyphen tests need a term that is found only when joined.
- **A list with no full stops reads as one sentence** (3-1:331), so a passage can be a whole page. That is what the cut at 400 is for.
- **The library's text can end with odd bytes.** Check UTF-8 after the extraction and before the clean.
- **`w:tab` means two things in a Word file:** a tab in a run, and a tab stop in a paragraph's settings.
- **Never test the time limit with a large file.** Under `-race` it is minutes. A short deadline on a small file proves the same.
- **An emulated amd64 container faults by itself** (fact 8). It is not evidence against the library.
- **The database and the page count words differently from a word processor.** The tab says "about" everywhere.
- **Scaffold copy** may not hold "progress", "level", "score" or "safe", or a percentage. The tab's natural words are among them.
- **A test's plants are built from fragments,** and no fixture names a real business or person.

### Testing standards

3.2's hold: Go tests beside what they test, database tests under `INSTANCE_REQUIRE_DB=1` with none skipped, "nothing stored" proven by counting rows beside a control that stores, no JavaScript test runner. The `app` tests use the real extractor for the four formats and a stand-in function where only a reason is wanted.

### References

- The acceptance text: the heading "Story 3.6" in epics.md. Later: the model, and so the budget, is chosen in Story 5.4 (epics:1143-1150); the corpus is used in Story 5.5 (epics:1164-1172) and Story 7.1 (epics:1487).
- FR-36, FR-37, section 4.8, SM-6 and SM-C4 in the archived PRD (prd:432-449, prd:1168, prd:1181).
- The layers, AD-13, AD-16, AD-28, the Content kinds and Copy conventions, the capability map (spine:40-46, spine:165, spine:187, spine:260-264, spine:280, spine:284, spine:392). The tab's row and the write pattern (ux:161, ux:172-179); the refusal block (design:192).
- Models page: platform.claude.com, "Models overview", read 25 December 2026: the default coach model's window, its prices, and the sentence quoted in fact 9.
- `github.com/klippa-app/go-pdfium` v1.22.0 (MIT), `github.com/tetratelabs/wazero` v1.12.0 (Apache-2.0), `github.com/jolestar/go-commons-pool/v2` v2.1.2 (Apache-2.0), read in the module cache on 25 December 2026. The PDFium file inside the first is 6,000,059 bytes, and the module carries no copy of PDFium's own licence.

## Owed to later stories

- **Story 5.4.** The window of the chosen model, from the vendor's own page or list, and what happens when a chosen model is smaller than the corpus: the tab already shows it and still allows removal. A real token count, if one is wanted, in place of the estimate.
- **Story 5.5.** Prompt blocks from the stored text and name, in a fixed order, marked off as the operator's material so that a sentence in a document is not read as an instruction. Identifiers stripped. The fixture whose answer draws on an uploaded document.
- **Story 7.1.** A unit whose content is "chosen from the knowledge base" names a `DocumentID`. That story decides what removing a document in use does; today nothing uses one.
- **Story 11.1.** The setup agent uploads through the same `Save`, with its own author.
- **A later schedule change.** Every revision stores every document again, a change of name included: up to 1.25 MB a save. 3.2 recorded the cure, a table of bodies keyed by hash.
- **Whoever first distributes a built image.** The binary carries PDFium, whose licence asks that its text go with it. `THIRD-PARTY-NOTICES.md` covers what the repository carries, and no Go module is listed there. This is a question for all of them at once.
- **The owner.** The two rulings, the changeset and three tests, in the owner-queue file.

## Dev Agent Record

### Agent Model Used

`claude-opus-5-6`, one unattended session, with two read-only agents on the cheaper model for the validation round.

### Debug Log References

**What the preconditions found** (25 December 2026).

- **P1.** Holds. `Save` and `CheckSnapshot` are there. Differences: fact 4's (above); and the function that makes a switch's findings one is `app`'s, not `CheckSnapshot`, so the label joined the key there too.
- **P2.** Story 3.4 was not on `main` at the start and landed during the step. It was merged in (3674065). A published revision carries its documents, and CI's reading of `content/` checks them and names the document. Story 3.1's Group S is not merged.
- **P3.** At the start: 17 console routes, 25 on the seam list, 19 assertions. Now, with 3.4's: 27 routes, 35 on the list, 19 assertions.
- **P4.** No newer release of either module, and no advisory against either version in the OSV database.
- **P5.** `claude-opus-5-5`, one million tokens, "1M tokens is roughly 555k words or 2.5M Unicode characters"; the smallest window on the page is 200,000. As decision 6 has it.
- **P6.** The tip was clean and both gates exited 0. Postgres 17.11, Node v24.13.0, Docker 29.5.2 on `linux/arm64`.

**The figures.**

| What | Figure |
|---|---|
| A3: `infra/extract` under `-race` | 49.3 s at the last run, under the minute allowed; about 5 s without it |
| E2: 300 pages, 507,189 bytes of text, in the built image, `linux/arm64`, 512 MB, one CPU, no network | 12.6 s; 336 MB at the peak |
| The same for the typeset PDF, and for the scanned one | 0.4 s and 215 MB; 0.2 s and 229 MB |
| `/instance`, `linux/arm64` | 37.9 MB; `main`'s, built the same way, is 27.1 MB |

The reads in the image were made by a small scratch program that calls the same `extract.Text`, mounted into the image, since a running instance cannot save until Group S. Memory is that program's own, without a running instance's few tens of megabytes. **Real `linux/amd64` is tried by CI's `test` job only.**

**The mutation table (E1).** One script in a scratch worktree, each file put back byte for byte; the worktree was clean at the end. (b) ran the failing packages again with the red tests skipped. After the merge of `main`, rows 7, 8, 14, 15, 22, 27, 28 and 36 were run again and 37 for the first time. The others' code had not changed since their run.

**The local checks (E2),** at the merge, 3674065. What came after it is records only.

| Check | Result |
|---|---|
| `gofmt -l .`; `go build ./...`; `go vet ./...`; `go vet -tags egressplant ./cmd/instance` | nothing listed; each exit 0 |
| `go test -race -count=1` over every package, in two runs, with the database required | all pass |
| the seam check; the schema gate; the isolation gate; the protocol check; `voice_v1.py`; the pack's tests by `testran` | 19 of 19; 24 tables and 124 columns; grants as expected; agree; exit 0; 8 ran, none skipped |
| `npm ci`, `npm run check`, `npm run build`, the copy | no error, no warning; the committed copy equals the build |
| the boundary gate and denyscan, on the tree and over the branch's commits | no hit, exit 0 |
| the scan for the archive's forms, over each commit's files and message | exit 0 naming the plant alone; exit 1 without it |
| the deploy check, from a clean worktree at 3674065 | "deploy check passed: migrated, ready, console served, nothing reached outside; planted calls caught: 3 of 3" |

The iOS, Android and voice jobs run only in CI: this story touches none of their files. The local cluster is Postgres 17 and CI's is 18.6; the deploy check used 18.

**The walk (E3).** Headless Chrome on `localhost`, the real routes, `Save` and store, a stand-in for the door, and the lists that wait for signature. Made on the finished tab, and again after the merge with the same results.

| Step | What was seen |
|---|---|
| The empty tab | "About 0 words kept, of about 277,500 this model has room for."; "No document is kept yet." |
| A PDF, a .docx, a .md and a .txt | each "saved as draft" and listed with its words; the PDF's empty page reported; each text opened as plain text |
| A PDF with a planted condition term and a planted claim | refused, both passages quoted, CCR-24 and CCR-11 |
| The typeset PDF, both plants cut by a line-end hyphen | refused for both |
| Scanned; locked; damaged; `.doc`; `.xlsx`; over 10 MiB; a key shape; no name; a name in use; no file | each its own sentence; the revision unchanged |
| A small window handed in | the unknown-model line; over the room, with the size and the room; longer than the whole; a draft that no longer fits |
| Removing | asks once; "Keep it" keeps; "Remove" removes, and the size line follows |
| A second file while one is read; a change of tab meanwhile | "Another file is being read. …"; the reading and its answer are still there on return |
| A draft moved elsewhere; a session that ended | the chosen file and name kept, and sent again |
| The switch to wellbeing | refused, naming both documents |
| The keyboard alone | every control reached in order; upload, ask, keep and remove by Enter; the focus seen, and not lost |
| 320 pixels wide | no sideways scroll. Two faults of layout were found here and mended (ba237e8) |
| The Revisions tab, with lists that changed after the save (`githubtest` for GitHub) | the publish refused: "Document: Reading list", the passage, CCR-24 |

The browser's console held a missing favicon and the refusals' own 4xx and 5xx lines. The walks' databases and roles were dropped.

**The validation round.** One, by two read-only agents over the finished code: 10 findings, 7 in the reader and `core` and 3 in the tab; none in the save path or the routes. Nine were mended (4660452):
- a hostile Word file of 58 KB took 2.6 GB of memory: one XML token is now at most 4 MiB and the depth at most 1,000;
- invisible characters the clean let through hid a term: variation selectors, U+034F, the blank Hangul letters and others are now removed;
- Word's hidden text was read as if shown, and a symbol character joined two words;
- a deadline could come back as another error, and a file read just in time was refused;
- finding the hits already seen took the square of their number;
- a cut passage could lose part of its hit;
- in the tab: an answer lost on a change of tab, the focus lost after a refusal, and a stale list after a failed read.

One was left: a text file that quotes `%PDF-` in its first 1,024 bytes is refused as unreadable. That is decision 2's own rule for telling a PDF. **No independent agent re-checked the mends, nor the merge of Story 3.4.** They have tests and, for most, mutation rows.

**One slip in the working rules.** In 57273c6 the built site was staged with `git add -A` on its own folder, against "never `git add -A`". The folder was then compared with the build and held nothing else. Every later commit was staged by name.

**The code review** (25 December 2026, `claude-fable-5-1`, one unattended session; round one of one). Three reviewers once, in parallel, over `git diff origin/main...HEAD` at b09feb1 and this file: an adversarial reader, an edge-case reader and an acceptance auditor; the reviewer read every finding against the code before rating it, and took no ruling. `origin/main` had not moved since the merge. What was found is under "Review Findings".

The checks, on the patched tree: `gofmt -l .` nothing; `go vet ./...`, and with `egressplant`, exit 0; `go test -race -count=1 ./...` with the database required, every package ok (`infra/extract` 55.7 s, `app` 51.2 s, `cmd/instance` 56.3 s); the seam check 19 of 19; the schema gate 24 tables and 124 columns; the protocol check; denyscan and the boundary gate over the tree and over the branch's commits; `npm ci`, `npm run check` with no error and no warning, `npm run build`, and the committed copy equals the build (no web file changed at the review); the deploy check from a clean worktree at the review's commit; the scan for the archive's forms, two folders, before each commit.

The walk, again, on the patched code: headless Chrome on `localhost`, the real routes and store, the stand-in door, the lists that wait for signature, a fresh database dropped afterwards with its roles.

| Step | What was seen |
|---|---|
| The empty tab; a PDF, a .docx, a .md and a .txt | as the development's walk: "About 0 words kept, of about 277,500 …"; each "saved as draft", the PDF's empty page reported, each text opened as plain text |
| A Markdown file that quotes `%PDF-1.4` in its second line (the review's patch) | "saved as draft"; its text opens with the quote in it |
| The key wrapped at a line feed in a .txt, and across two lines of a PDF (the review's patch) | each refused, `aws-access-key-id`, "The passage is not repeated here."; the one-line key likewise |
| The planted PDF; no name; a name already kept, in another case | both passages, CCR-24 and CCR-11; "Give the document a name."; "A document with this name is already kept. …"; the revision unchanged through every refusal |
| Removing | asks once; "Remove" removes, and the size line follows |
| A page that starts a read and is closed while the file is held (the review's patch) | "Reading the file. …", then the page gone; the server's log holds `draft save abandoned` at `Info` and no `Error`; the next upload from another page is "saved as draft" |

The browser's console held the missing favicon and the refusals' own 422 lines. The server's log held seven lines, four of them the refusals.

The mutation table: rows 38 to 50 and the paragraph under it, above.

**The merge of `main` at the review's end.** Story 4.1 (#41) landed on `main` while this review's checks ran, and the pull request would no longer merge. `main` was merged into the branch, never the other way. Both stories' routes, kinds, paths, tabs and words are kept: 29 console routes, 37 on the seam list. The write path takes 4.1's form, in which a field's `shape` takes the writer's time, its `texts` name the parts the key shapes read and its `bar` sees the change, with this story's documents inside it: an upload's text is read for keys as one part under its field's name, and an `*Invalid` with no field is the field's, where 4.1's name a part. `FaultNoName`, which both stories declared, is 4.1's one declaration in `shape.go`. The web bundle was built again. The suite, the gates and the deploy check were run again on the merge; the mutation rows and the walk were not.

**Not re-checked by any independent agent:** the review's five patches and their tests, this file's corrections, and the merge. The reviewers read the tree before the patches; the suite, the gates, the mutation rows and the walk are the reviewer's own.

### Completion Notes List

**What was built.** The Knowledge base tab takes a PDF, a Word file, Markdown or plain text, turns it into text in a sandbox, cleans it, and holds it to the profile's lexicon and claims rules, twice over, before anything is stored. An accepted document is one text file in a new draft revision; the original is not kept. The tab shows the size against half the model's window and refuses what does not fit. A document is removed as a revision. Each failure has its sentence and stores nothing. With Story 3.4 merged, a published revision carries its documents.

**What was not verified.** A save on a running instance (Group S); a document of the owner's own; the time a host's proxy allows; real `linux/amd64` outside CI.

**No ruling was taken by the development.** The two of the create step stand.

**Where the code departs from this file, or says more than it.**

- Groups C and D are one commit: a finding's new member reaches the console's answer, so C alone would not have been green.
- A password-protected Word file is `password_needed` too: it is an older container with an encrypted package inside.
- The clean removes more than decision 3 lists (above), and turns a soft hyphen followed by spaces at a line's end into a hyphen.
- Word's text boxes are written after the paragraph that holds them. Text hidden on the run itself is left out; text hidden by a style is still read.
- The tab's read has one key more, `over_budget`, so that the page need not compare rounded words.
- Key shapes in an upload are cut at twelve, as 3.2 has it; only the passages go to 200.
- A refused publish keeps 3.4's cut at twelve and carries the label.
- The tab keeps its state while the operator is on another tab, the chosen file included.
- Rows of copy beyond decision 10: the headings, the list's words, one empty page, and what is said when the list cannot be read. The placeholder's three rows were removed.
- `extracttest` builds the tests' PDFs and Word files, for `app` and the console's tests as well.
- Tests beyond the table: `TestADocumentsNameIsOneShortLine`, `TestAStoredDocumentThatDoesNotReadIsAStoreFailure`, `TestAFindingsLabelIsPrinted`, `TestADocumentIsPublished`. No test holds the figure of the 120-second limit itself.

**Outside this repository.** One line was added to the spine's `.memlog.md` in the archive, as Stories 3.2 and 3.4 did: commit `6f0e823` on its `main`, not pushed.

### File List

New: `server/app/knowledge.go`, `server/app/knowledge_test.go`, `server/core/budget.go`, `server/core/budget_test.go`, `server/core/document.go`, `server/core/document_test.go`, `server/infra/extract/docx.go`, `server/infra/extract/extract.go`, `server/infra/extract/extract_test.go`, `server/infra/extract/extracttest/extracttest.go`, `server/infra/extract/pdf.go`, `server/infra/extract/testdata/locked.pdf`, `server/infra/extract/testdata/scanned.pdf`, `server/infra/extract/testdata/typeset.pdf`, `server/transport/console/knowledge_test.go`, `web/console/Knowledge.svelte`.

Changed: `_bmad-output/implementation-artifacts/3-6-upload-the-knowledge-base.md`, `_bmad-output/implementation-artifacts/deferred-work.md`, `_bmad-output/implementation-artifacts/owner-queue/3-6-upload-the-knowledge-base.md`, `_bmad-output/implementation-artifacts/sprint-status.yaml`, `_bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md`, `docs/decisions/CHANGESET-document-extraction-2026-12-25.md`, `server/app/publish.go`, `server/app/write.go`, `server/app/write_test.go`, `server/cmd/instance/business_test.go`, `server/cmd/instance/console.go`, `server/cmd/instance/publish_test.go`, `server/cmd/lexiconcheck/check_test.go`, `server/cmd/lexiconcheck/content_test.go`, `server/cmd/lexiconcheck/main.go`, `server/cmd/seamcheck/layout.go`, `server/cmd/seamcheck/seamcheck_test.go`, `server/config/config.go`, `server/config/config_test.go`, `server/core/copy.go`, `server/core/keyshapes.go` (code review), `server/core/keyshapes_test.go` (code review), `server/core/kinds.go`, `server/core/kinds_test.go`, `server/core/manifest.go`, `server/core/snapshot.go`, `server/go.mod`, `server/go.sum`, `server/storage/console/revision.go`, `server/storage/console/revision_test.go`, `server/transport/console/business_test.go`, `server/transport/console/console.go`, `server/transport/console/console_test.go`, `server/transport/console/publish_test.go`, `web/console/Business.svelte`, `web/console/Frame.svelte`, `web/console/Refusal.svelte`, `web/console/Revisions.svelte`, `web/console/api.ts`, `web/console/copy.json`, `web/console/tabs.ts`, `web/console/unsaved.svelte.ts`.

Built and committed: `server/transport/web/static/`, its three pages and its hashed scripts and styles.

### Change Log

- 25 December 2026: created by an unattended session under the owner's standing instructions of 24 December 2026, against 499a995. Two rulings listed for the owner's read and each taken under delegation; one changeset written and not applied; the owner-queue file started. Status ready-for-dev.
- 25 December 2026: developed by an unattended session on Opus 5.6. Facts 1, 4, 8 and 12 brought up to date; the changeset applied to the spine; Groups A0 to F done; `main` with Story 3.4 merged in; the mutation table amended and grown from 28 rows to 37; one validation round. Status review.
- 25 December 2026: reviewed on Fable 5.1; status `done`. Five patches in code, each with a test and a mutation row: a key wrapped across lines, a text that quotes a PDF's mark, an abandoned upload, a zero `DocumentSettings`, a canary on the sandbox's context. This file corrected in decision 5, the tests table, row 28, decision 1's note and the owner's tests. Four items deferred, three dismissed. 50 mutation rows run, all red. The tab walked again on the patched code.
- 25 December 2026: `main` merged into the branch at the review's end, Story 4.1 having landed on it meanwhile. The write path takes 4.1's form with this story's documents inside it; both stories' routes, kinds, paths and tabs kept; the one `FaultNoName`; the web bundle built again. The suite, the gates and the deploy check run again on the merge.
