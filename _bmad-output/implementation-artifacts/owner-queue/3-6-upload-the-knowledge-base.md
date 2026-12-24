# Owner queue: Story 3.6

Everything Story 3.6 leaves for the owner, in one place. Started by the create step on 25 December 2026. A later step adds to it and marks what is done, with the date.

"The story" below is `_bmad-output/implementation-artifacts/3-6-upload-the-knowledge-base.md`. This file names no other business and not the owner.

## Decisions to ratify

Two, each taken under the standing instructions of 24 December 2026. Each is in the story's section "Rulings taken under delegation", and set out with every option's cost in "For the owner's read". Read the first one first.

1. **The knowledge base may fill half of the model's window** (delegated ruling 2). For the default model that is about 277,000 words. It is also a ceiling on running cost: a full knowledge base adds about $0.10 to every member turn, and at least $2.00 each time the vendor's cache has gone cold. If that is too much, a quarter or a fixed 200,000 tokens is one constant. The size shown is an estimate.
2. **PDFs are read inside the instance by PDFium, in a sandbox** (delegated ruling 1). It adds two libraries and 11 MB to the program. The smaller library that was tried split words, so a refused term could have passed. To do without it is to refuse PDFs, which the first criterion names.

Three things to know, each settled by the record and not by this story:

- **Expect refusals.** A document is held to the same word lists as your own copy. "doctor", "safe", "approved" and "This is not therapy." are each refused, with the passage. You change the document, not the list.
- **A removed document stays in the earlier revisions that held it,** and in the repository's history once published.
- **A scanned PDF is refused.** There is no text in it to check.

## Changesets to ratify

1. `docs/decisions/CHANGESET-document-extraction-2026-12-25.md`: three edits to the architecture spine. The new package joins the infrastructure layer in the table and in the tree, and the two libraries join the Stack table. Not yet applied: the story's development applies it.

## Acts waiting

None from the create step.

## Tests waiting

1. **Real documents on a deployed instance.** It needs this story built and deployed, and the signed pack of Story 3.1's Group S: until then every save answers that the checks are unavailable. In the console's Knowledge base tab, upload one of your own PDFs and one Word file. Each should be listed with its size, and its text should open and read as the document does. Then upload the longest PDF you mean to use. It should finish within two minutes. If the page shows a connection error before that, the host's proxy cut the request: note the seconds.
2. **A planted claim.** Add "The method reduces anxiety." to a copy of one document and upload it. It should be refused, with that sentence quoted and the rule CCR-11, and the list should not change.
