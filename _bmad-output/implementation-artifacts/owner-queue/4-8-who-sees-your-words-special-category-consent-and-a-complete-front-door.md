# Owner queue: Story 4.8

Everything Story 4.8 leaves for the owner, in one place. Started by the create step on 25 December 2026. A later step adds to it and marks what is done, with the date.

"The story" below is `_bmad-output/implementation-artifacts/4-8-who-sees-your-words-special-category-consent-and-a-complete-front-door.md`. The *front door* is what a member passes before their first session. The *recipients* are the companies that receive what a member says or who they are. The *consent* is the one a wellbeing instance asks for, because members may speak of their health or other private matters. This file names no other business and not the owner.

## Decisions to ratify

Five, each taken under the standing instructions of 24 December 2026. Each is in the story's section "Rulings taken under delegation", and set out with every option's cost in "For the owner's read". Read the first two first.

1. **A member can withdraw the consent only by deleting their account** (delegated ruling 1). The sheet tells them so. European law says that withdrawing must be as easy as consenting, and this is not. No planned story mends it. **I recommend adding one before you serve real members on a wellbeing instance,** and putting this to counsel. That story has to settle what happens to the words you already hold when somebody withdraws and stays.
2. **Signing in to your community platform through this instance does not ask for the front door** (delegated ruling 2). So somebody the age gate turned away here can still sign in there. The platform's own rules decide whom it admits. The other way would make everybody who only wants the community answer the mentor's questions first.
3. **When the list of recipients changes, every member is shown it again** before their next session (delegated ruling 3). A corrected company name counts as a change. Record your companies before your first member, and you ask nobody twice.
4. **The event log gets two new kinds of entry,** one for the recipients sheet and one for the consent (delegated ruling 4). That is the changeset below.
5. **The consent's words are the scaffold's and you cannot edit them** (delegated ruling 5). They are in the story's decision 4. **Please have counsel read them.**

Two things to know:

- **Nobody can sign up until your model vendor's record is complete and published.** Without it the instance cannot say who receives a member's words. The Overview will name it.
- **The company that hosts your instance is not on the list,** because your ruling D-14 did not count it. Name it in your own privacy notice.

## Changesets to ratify

1. `docs/decisions/CHANGESET-recipients-and-consent-events-2026-12-25.md`. Two edits, not applied yet: Appendix C and its copy in the tree name the two new kinds of event. No table changes. If you do not ratify it, the file says what to put back.

## Acts waiting

1. **Record the terms of every company you use,** in the console under Vendors and processors (Story 4.1), and publish. The model vendor's record is the one that sign-up waits for. Type each name as you want members to read it.
2. **Put the consent's words and ruling 1 to counsel,** with the retention period (G-7) and the readings of G-8.

## Tests waiting

Each needs the story built and deployed, and what the queues of Stories 4.5, 4.6 and 4.7 ask for before anybody can sign up.

1. **The list on your own phone.** Sign up with a new address and go to the fifth sheet, "Who sees your words". Every company you use should be there by name, under what you say or what identifies you, and none you do not use. The privacy notice should show the same list.
2. **The consent.** On an instance with the wellbeing profile, the seventh sheet should ask for your consent and name the companies that receive your words. Choose "I do not consent", then "Start again": it should ask for the consent alone.
3. **A changed list.** Change one company's name in its record and publish. Open the app again as the same member: the list should be shown again, and nothing else, unless the company receives your words and the profile is wellbeing. Then the consent is asked again too.
