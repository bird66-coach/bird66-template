# Owner queue: Story 4.3

Everything Story 4.3 leaves for the owner, in one place. Started by the create step on 25 December 2026. A later step adds to it and marks what is done, with the date.

"The story" below is `_bmad-output/implementation-artifacts/4-3-members-register-and-use-a-passkey.md`. This file names no other business and not the owner.

## Decisions to ratify

Four, each taken under the standing instructions of 24 December 2026. Each is in the story's section "Rulings taken under delegation", and set out with every option's cost in "For the owner's read". Read the first one first.

1. **A member can add a passkey and cannot remove one** (delegated ruling 1). Somebody whose phone is stolen cannot stop its passkey, short of deleting their account; the thief would need the phone's unlock too. The screen says so before a passkey is added. **No planned story brings the removal, so please say whether you want it.** The simple form is one button, "Remove all my passkeys". The fuller form is a list with a name and a date for each, and needs two more columns of member data. Either needs a changeset.
2. **The passkey is offered on one screen, right after a sign-in by code** (delegated ruling 2), with "Not now". Somebody who changes their mind signs out and in again. A lasting place in the account screen would change the UX contract and two lines of the epics.
3. **Adding a passkey needs a sign-in from the last five minutes** (delegated ruling 3), so that nobody can add their own to a browser that somebody left signed in.
4. **A passkey carries the member's email address as its name** (delegated ruling 4), and the member's random identifier inside it. Both go to the member's own device or password manager, wherever that syncs, and to nobody else.

Three things to know:

- **Choose the app's address before members join.** A passkey belongs to the exact address it was made on. If the app moves, every passkey stops working; members sign in with a code and add a new one.
- **A passkey signs a member in even while sign-in by email is closed,** for example after you withdraw your mail relay's record, because it sends nothing to anybody.
- **The limits are the story's own figures** (its decisions 5 and 6): ten passkeys for each member, and 100 passkey sign-ins begun in an hour from one internet address.

## Changesets to ratify

None.

## Acts waiting

None of this story's own. The member app needs its own address first: act 1 in `owner-queue/4-2-members-sign-in-with-an-emailed-code.md`.

## Tests waiting

Each needs the story built and deployed, that act, Story 3.4 and your relay's published record. A simulated authenticator covers the rest.

1. **A passkey on your own phone.** Open the app's address, sign in with a code and press "Add a passkey". The phone should ask for your face, fingerprint or screen lock, and the screen should then read "Your passkey is added". Sign out, press "Sign in with a passkey", and you should be signed in with no email.
2. **The same passkey on a second device.** On another device with the same password manager, press "Sign in with a passkey". It should work there without adding anything.
3. **The console and the app apart.** On the console's address, press "Sign in with a passkey". Your browser should offer the console's passkey and not the app's.
