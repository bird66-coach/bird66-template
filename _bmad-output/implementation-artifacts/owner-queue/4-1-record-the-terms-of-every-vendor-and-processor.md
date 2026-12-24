# Owner queue: Story 4.1

Everything Story 4.1 leaves for the owner, in one place. Started by the create step on 25 December 2026. A later step adds to it and marks what is done, with the date. The code review of 25 December 2026 read it whole: it added decisions 5 and 6 and the sentence at the end of decision 1, and nothing else.

"The story" below is `_bmad-output/implementation-artifacts/4-1-record-the-terms-of-every-vendor-and-processor.md`. This file names no other business and not the owner.

## Decisions to ratify

Six, each taken under the standing instructions of 24 December 2026: four at the create step, in the story's section "Rulings taken under delegation" and set out with every option's cost in "For the owner's read", and two at the code review, in "Rulings taken under delegation at the code review". Read the first two first.

1. **A record is tied to the host name it was made for** (delegated ruling 2). If you point the instance at another mail relay, voice host or model address, the old record no longer counts. Sign-in by email, or sessions, stop until you publish a record for the new one. The alternative is that a new company receives your members' data under the old company's record. Nothing asks this answer yet: Story 4.2 asks it for the relay before a code is sent, and Epic 5 for the model and the voice; until they are built, a missing record stops nothing (the story's fact 7).
2. **There is no "I run this myself" answer** (delegated ruling 3). For a mail relay or an identity provider you run, you record the company whose machines it runs on. An operator who runs an identity provider on a machine of their own, with no company behind it, cannot use it for members. If you want that to be possible, option B is the way.
3. **Every party must answer the training question, and three kinds may answer "does not apply"** (delegated ruling 1): a mail relay, a host platform and an identity provider. They receive an address, a code or an identifier, and none of a member's words.
4. **The word lists do not read a record** (delegated ruling 4). They refused three of five made-up company names in a trial, such as "Certified Mail Company", and the front door must be able to name the company you use.
5. **A host's labels are not held to 63 characters** (review ruling 1). The Business tab's domain rule holds them; a record's host follows the rule the configuration has for the relay, as the story's decision 1 says, so a label of any length is taken up to 253 characters in all. A name no DNS can hold matches nothing real.
6. **The code review's acceptance auditor ran on the cheaper model** (review ruling 2), under your instruction 7, where the review skill asks for the session's own; the two reviewers that judge code ran on the reviewer's model, and every finding was read against the code before it was acted on.

Four things to know:

- **A record counts once it is published,** not when it is saved.
- **Nothing reads a vendor's terms for you.** The console asks for the answers and checks that all are there. It cannot tell whether they are true.
- **The company that hosts your instance and its database has no record here.** Your ruling D-14 names four channels and it is not one of them, though it holds everything your members say. Whether the front door should name it is a question for you and counsel.
- **Three figures are the story's own:** 40 records, 80 characters for a name, 120 for a terms version.

## Changesets to ratify

None.

## Acts waiting

None. The development step of 25 December 2026 added no changeset and no act, and the code review of the same day added none either.

## Tests waiting

1. **Your own mail relay's record on a deployed instance.** It needs this story deployed (built on 25 December 2026), publishing connected to your repository (Story 3.4's owner-queue file), and the signed pack of Story 3.1's Group S: until then every save answers that the checks are unavailable. In the console's Vendors and processors tab, find your relay under "In use on this instance". Fill in its record from the relay's own terms and save. You should see nothing left under "Missing", and a line saying that it takes effect when the draft is published and passes. If a question cannot be answered from the relay's terms, note which one: that is the most useful thing you can report about this story. After the publish has passed, the relay should read "May serve members".
2. **The tab in a screen reader.** The walk in a browser reached and used every control by keyboard, and each has a name; no screen reader was run. On the same tab, listen to one record's form and to one refused save, and note anything that is not read out.

The code review of 25 December 2026 walked the tab again in a headless browser, through a save in every state, a served record, a refused day and a removal, and adds no test: the two above stand.
