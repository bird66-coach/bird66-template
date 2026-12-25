# Owner queue: Story 4.3

Everything Story 4.3 leaves for the owner, in one place. Started by the create step on 25 December 2026. A later step adds to it and marks what is done, with the date.

"The story" below is `_bmad-output/implementation-artifacts/4-3-members-register-and-use-a-passkey.md`. This file names no other business and not the owner.

## Decisions to ratify

Four, each taken under the standing instructions of 24 December 2026. Each is in the story's section "Rulings taken under delegation", and set out with every option's cost in "For the owner's read". Read the first one first.

1. **A member can add a passkey and cannot remove one** (delegated ruling 1). Somebody whose phone is stolen cannot stop its passkey, short of deleting their account; the thief would need the phone's unlock too. The screen says so before a passkey is added. **No planned story brings the removal, so please say whether you want it.** The simple form is one button, "Remove all my passkeys". The fuller form is a list with a name and a date for each, and needs two more columns of member data. Either needs a changeset.
2. **The passkey is offered on one screen, right after a sign-in by code** (delegated ruling 2), with "Not now". Somebody who changes their mind signs out and in again. A lasting place in the account screen would change the UX contract and two lines of the epics.
3. **Adding a passkey needs a sign-in from the last five minutes** (delegated ruling 3), so that nobody can add their own to a browser that somebody left signed in. The code review (25 December 2026) asks you to read this one with the first: inside those five minutes, somebody at a browser the member just left, or holding a cookie stolen then, can add a passkey that nobody can take away again, and the member is not told, since the story sends no mail about it. The screen's warning is the only guard. If that is too little, the mends are the removal (decision 1) or a mail when a passkey is added, which is a change to AD-16.
4. **A passkey carries the member's email address as its name** (delegated ruling 4), and the member's random identifier inside it. Both go to the member's own device or password manager, wherever that syncs, and to nobody else.

Four things to know:

- **Choose the app's address before members join.** A passkey belongs to the exact address it was made on. If the app moves, every passkey stops working; members sign in with a code and add a new one.
- **A passkey signs a member in even while sign-in by email is closed,** for example after you withdraw your mail relay's record, because it sends nothing to anybody.
- **If the app moves, a member's old passkeys still count towards their ten,** though none works, and nobody can remove one. A member who has ten goes on with codes. This is one more reason to settle decision 1.
- **The limits are the story's own figures** (its decisions 5 and 6): ten passkeys for each member, and 100 passkey sign-ins begun in an hour from one internet address.

## Changesets to ratify

None.

## Acts waiting

None of this story's own. The member app needs its own address first: act 1 in `owner-queue/4-2-members-sign-in-with-an-emailed-code.md`.

## Tests waiting

The story is built and reviewed (25 December 2026). Each needs it deployed, that act, and your relay's published record, which waits for Story 3.1's signed word lists. The rest was walked in Chrome with a simulated authenticator, and in Firefox as far as it goes without one, by the development and again by the code review on the reviewed code.

1. **A passkey on your own phone.** Open the app's address, sign in with a code and press "Add a passkey". The phone should ask for your face, fingerprint or screen lock, and the screen should then read "Your passkey is added". Sign out, press "Sign in with a passkey", and you should be signed in with no email.
2. **The same passkey on a second device.** On another device with the same password manager, press "Sign in with a passkey". It should work there without adding anything.
3. **The console and the app apart.** On the console's address, press "Sign in with a passkey". Your browser should offer the console's passkey and not the app's.
4. **Safari, and a screen reader.** Neither was used. On an iPhone or a Mac, do test 1 in Safari; with VoiceOver on, the offer's heading should be read out when it appears.
