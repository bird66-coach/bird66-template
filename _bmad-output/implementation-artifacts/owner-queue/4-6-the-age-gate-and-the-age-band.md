# Owner queue: Story 4.6

Everything Story 4.6 leaves for the owner, in one place. Started by the create step on 25 December 2026. A later step adds to it and marks what is done, with the date.

"The story" below is `_bmad-output/implementation-artifacts/4-6-the-age-gate-and-the-age-band.md`. The *band* is the age group a member chooses: 18 to 24, or 25 and over. This file names no other business and not the owner.

## Decisions to ratify

Four, each taken under the standing instructions of 24 December 2026. Each is in the story's section "Rulings taken under delegation", and set out with every option's cost in "For the owner's read". Read the first one first.

1. **Somebody who is refused stays refused, and you keep their account** (delegated ruling 1). Your text asks for no second try, so the instance has to remember the refusal. It keeps neither the date of birth nor the reason. But you go on holding the email address, and the record that they accepted your terms, of a person who may be a child, until the account is deleted. Story 8.4 builds deletion. An adult who mistypes their date of birth is shut out in the same way, and you cannot let them back in: only a deleted account can start again. (One narrow gap is left: if the database fails at the very moment of the refusal and the instance restarts before the person returns, they can answer again.) **Please ask counsel how long you may keep a refused person's address,** with the other questions of G-8. If the answer is "not long", Story 8.4 can delete such accounts by itself after a set time.
2. **If you use your own identity provider, it can vouch for a member's age** by one claim, `age_over_18`, set to `true` (delegated ruling 2). The instance believes it. How your provider knows is yours to answer for.
3. **If your provider says `false`, that person cannot sign in through it** (delegated ruling 3). Nothing about them is stored, so they could still try to sign up with an emailed code and a false date of birth. A provider that says `false` when it only does not know would shut out everybody.
4. **The band is kept as soon as it is given,** also when the member then stops at the next sheet (delegated ruling 4).

Three things to know:

- **Nobody's age is verified.** Without a provider's claim, a member chooses an age group and types a date of birth that must match it. Somebody who types a false one passes. That is the reading you endorsed (D-10), and counsel has it under G-8, with Colorado's rule from 1 January 2027.
- **A refused person can still use your instance to sign in to another platform** (Story 4.4) until Story 4.8 decides about that.
- **Please read the refusal's words** in the story's decision 8. They end with "If you need help right now, call your local emergency number.", which this story added.

## Changesets to ratify

None.

## Acts waiting

None is needed for the gate itself. Only if you use your own identity provider and want it to vouch for age: once the story is built, have it add `age_over_18` to this client's ID token, as the setup guide will show.

## Tests waiting

Each needs the story built and deployed, and what Story 4.5's queue asks for before anybody can sign up.

1. **The sheet on your own phone.** Sign in with an address that is not a member's yet and go to the third sheet. Choose your age group and fill in your date of birth. The date should be shown back in words. After "Continue" the suitability sheet should come.
2. **A refusal.** With another new address, give a date of birth under 18. You should see "Your sign-up ends here". Close the app, open it again and sign in with the same address: the same words should come, with no way back. **That address cannot be used on this instance again** until its account is deleted, so take one you can spare.
3. **Your provider's claim,** if you use one: sign in through it with the claim set. The third sheet should ask for the age group and no date of birth.
