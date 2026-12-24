# Owner queue: Story 3.6

Everything Story 3.6 leaves for the owner, in one place. Started by the create step on 25 December 2026. A later step adds to it and marks what is done, with the date.

**Code review, 25 December 2026:** read whole and found complete. Nothing added: the review took no ruling, and what it left is in `deferred-work.md`, none of it a decision for the owner. The three tests below still wait.

"The story" below is `_bmad-output/implementation-artifacts/3-6-upload-the-knowledge-base.md`. This file names no other business and not the owner.

## Decisions to ratify

Two, each taken under the standing instructions of 24 December 2026. Each is in the story's section "Rulings taken under delegation", and set out with every option's cost in "For the owner's read". Read the first one first.

1. **The knowledge base may fill half of the model's window** (delegated ruling 2). For the default model that is about 277,000 words. It is also a ceiling on running cost: a full knowledge base adds about $0.10 to every member turn, and at least $2.00 each time the vendor's cache has gone cold. If that is too much, a quarter or a fixed 200,000 tokens is one constant. The size shown is an estimate.
2. **PDFs are read inside the instance by PDFium, in a sandbox** (delegated ruling 1). It adds two libraries and 11 MB to the program (27.1 to 37.9 MB as built), and used up to 336 MB of memory while it read a 300-page file in 13 seconds on one processor. The smaller library that was tried split words, so a refused term could have passed. To do without it is to refuse PDFs, which the first criterion names.

Three things to know, each settled by the record and not by this story:

- **Expect refusals.** A document is held to the same word lists as your own copy. "doctor", "safe", "approved" and "This is not therapy." are each refused, with the passage. You change the document, not the list.
- **A removed document stays in the earlier revisions that held it,** and in the repository's history once published.
- **A scanned PDF is refused.** There is no text in it to check.

## Changesets to ratify

1. `docs/decisions/CHANGESET-document-extraction-2026-12-25.md`: three edits to the architecture spine. The new package joins the infrastructure layer in the table and in the tree, and the two libraries join the Stack table. **Applied on 25 December 2026** by the story's development. To overturn it is to take the three edits out again and refuse PDFs.

## Acts waiting

None that is this story's own. One act of another story holds it up, and one is a matter of housekeeping:

1. **Signing the word lists** (Story 3.1's Group S, in that story's owner-queue file). Until then every upload on a running instance answers that the checks are unavailable.
2. **Pushing the archive's `main`,** if you want its notes kept elsewhere: the development added one line to the spine's `.memlog.md` there (commit `6f0e823`), as Stories 3.2 and 3.4 did.

## Tests waiting

1. **Real documents on a deployed instance.** It needs this story built and deployed, and the signed pack of Story 3.1's Group S: until then every save answers that the checks are unavailable. In the console's Knowledge base tab, upload one of your own PDFs and one Word file. Each should be listed with its size, and its text should open and read as the document does. Then upload the longest PDF you mean to use. It should finish within two minutes. If the page shows a connection error before that, the host's proxy cut the request: note the seconds. The proxy must allow a request of two minutes. If the instance restarts while it reads, it ran out of memory: give it more. 512 MB was enough for the reading alone.
2. **A planted claim.** Add "The method reduces anxiety." to a copy of one document and upload it. It should be refused, with that sentence quoted and the rule CCR-11, and the list should not change.
3. **A published document.** Once Story 3.4's tests in its own owner-queue file pass, publish a draft that holds a document. The repository should hold it as `content/knowledge/<letters>.txt`, its first line the document's name.
