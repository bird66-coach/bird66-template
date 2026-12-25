# Owner queue: Story 4.5

Everything Story 4.5 leaves for the owner, in one place. Started by the create step on 25 December 2026. A later step adds to it and marks what is done, with the date. The code review of 25 December 2026 added decisions 8 to 12 and changed nothing else: no act and no test was added or done.

"The story" below is `_bmad-output/implementation-artifacts/4-5-the-front-door-disclosure-terms-adults-only-suitability.md`. The *front door* is what a member passes before their first session. The *documents* are your member terms, privacy notice and suitability statement. This file names no other business and not the owner.

## Decisions to ratify

Seven, each taken under the standing instructions of 24 December 2026. Each is in the story's section "Rulings taken under delegation", and set out with every option's cost in "For the owner's read". Read the first two first.

1. **While a deleted member's proof of acceptance is kept, their logs can still be traced to them by somebody who has the whole database** (delegated ruling 1). You ruled that at deletion the logs are unlinked from the person and only the consent record stays linked for a period. But each acceptance writes one line in both logs, so the two run in the same order. In a trial with 200 made-up members, all 200 could be matched by order alone. Nobody can do it from the app or the console. It ends when the consent key is destroyed at the end of the period. **Please tell counsel this when you ask for the period, and do not promise more in your privacy notice.**
2. **Your suitability statement cannot name a health condition or say "this is not therapy"** (delegated ruling 2). The word lists you ruled refuse those words in all your copy, and the check does not see that a sentence is a warning. You can write "not health care" and "care from a health professional". If your risk assessment names conditions that members must be told about, this ruling should go the other way, and that is a change to the lists' rules.
3. **When your suitability statement changes, every member confirms it again** before their next session (delegated ruling 3). A corrected comma counts as a change, there and in the terms.
4. **The adults-only sheet leaves no record of its own** until Story 4.6 puts the age band on it (delegated ruling 4).
5. **Somebody who declines keeps their sign-in** until they ask for deletion (delegated ruling 5), so you hold the address of a person who said no.
6. **The retention period runs from each acceptance,** not from the deletion (delegated ruling 6). A period that is too short cannot be lengthened for records already made. And if somebody deletes their account after the period has run out, no proof that they accepted is left.
7. **The story is not split,** though it was marked as large (delegated ruling 7).

Five more, taken by the code review on 25 December 2026. Each is in the story's section "Rulings taken under delegation at the code review". In the first four the build was kept as the development left it.

8. **The sign-in role can append any kind of event, not only the front door's three** (review ruling 1). The architecture gives every role that writes an event the one append function, and the changeset below follows it. The code writes only the three. If you want the database itself to hold the role to them, that is a further changeset to AD-10 and a migration; a line in `deferred-work.md` carries it.
9. **A member who presses "Continue" on the last sheet and "Not now" in another tab at the same moment is recorded as having attested** (review ruling 2), and sees the stop screen until they reload.
10. **The Overview shows no "New members" row while the instance has no app address** (review ruling 3). The retention row is always shown.
11. **A document may hold "DRAFTS" or "OVERDRAFT"** (review ruling 4): only the word DRAFT on its own, or a square bracket, is refused.
12. **The review was made in one piece,** though the change is over 3,000 lines (review ruling 5).

Three things to know:

- **Nobody new can sign up** until the retention period is set and a snapshot is published with a profile, your intended-purpose statement and all three documents. The Overview will name what is missing.
- **The scaffold's drafts cannot be published as they are.** Each has gaps in square brackets, and the console refuses a text that still has one.
- **The disclosure and the adults-only words are the scaffold's** and cannot be edited, since they are part of the floor. They are in the story's decision 12. Please read them.

## Changesets to ratify

1. `docs/decisions/CHANGESET-front-door-events-and-documents-2026-12-25.md`. Three edits, applied on 25 December 2026 by the development. Its line in the archive's decision log is commit 7756b27 there, which is not pushed: see act 3. The architecture lets the sign-in role write the front door's events and read the newest version of each for one member. The console contract puts the three documents on the Business tab. The design contract lets the sheets follow your own light ground colour. If you do not ratify it, the file says what to put back.

## Acts waiting

1. **Ask counsel for the retention period and its legal basis** (G-7), with decision 1 above in hand. Then set it in your hosting as `INSTANCE_CONSENT_RETENTION_DAYS`, a whole number of days, and restart the instance. This works once the story is merged and deployed.
2. **Write the three documents,** with legal advice, and the suitability statement from your own risk assessment. Save them on the Business tab and publish. **No save works in the console until the supplier pack is signed again,** which is an act of yours from Story 3.1.
3. **Push the archive,** when you have ratified the changeset: commit 7756b27 there adds one line to the decision log.

The member app needs its own address first: act 1 in `owner-queue/4-2-members-sign-in-with-an-emailed-code.md`.

## Tests waiting

Each needs the story built and deployed, both acts above, and your relay's published record.

1. **The front door on your own phone.** Sign in with an address that is not a member's yet. After the offer of a passkey you should see four sheets in order: the AI disclosure, your terms with a version, adults only, and your suitability statement with a box to tick. After the last you are signed in, and a reload does not show them again.
2. **Saying no.** With another new address, decline at the second sheet. You should see "You can come back to this whenever you like." Choose "Start again": the first sheet should come back.
3. **New terms.** Change a word in your terms, save and publish. When it has passed, open the app again as the member of test 1. The terms alone should be asked.
4. **By keyboard in Firefox.** The automated Firefox could press no button by keyboard, and drew no focus ring. In Firefox on a computer, pass the four sheets using only Tab, Enter and the space bar. Every button and the box should work, and you should always see a clear outline on the one you are at.
5. **With a screen reader.** Turn on VoiceOver on your phone and pass the four sheets. At each it should say the sheet's heading first, and never read what is behind the sheet.
6. **A real publish.** Save a document, publish, and see that the Overview's "New members" changes when the revision is served. The tests cover this, but no real publish was made.
