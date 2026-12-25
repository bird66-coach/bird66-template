# Owner queue: Story 3.8

Everything Story 3.8 leaves for the owner, in one place. Started by the create step on 25 December 2026. A later step adds to it and marks what is done, with the date.

"The story" below is `_bmad-output/implementation-artifacts/3-8-markets-operator-options-and-the-floor-shown-as-fixed.md`. This file names no other business and not the owner.

## Decisions to ratify

Eight, each taken under the standing instructions of 24 December 2026. Each is in the story's section "Rulings taken under delegation", and set out with every option's cost in "For the owner's read". Read the first three first.

1. **Only members in a market you serve can sign up** (delegated ruling 1). Until you choose a market, nobody can. Each market needs a crisis service for both adult age bands before it can be chosen. The pack covers the United States only, so for Australia or the United Kingdom you add the services first. If a later pack no longer fits what you added, the update's checks fail and name the list or the market. You mend it, publish, and then take the update.
2. **The spend ceiling starts at 50 US dollars a day** (delegated ruling 3). You can set 1 to 10000, and there is no way to have none. From Story 5.2 on, when a day's spend reaches it, no new session starts until the next day (UTC); a restart of the instance starts the count again. Fifty is a guess: nothing has been measured yet.
3. **The instance refuses to start if it finds an `INSTANCE_` variable it does not know** (delegated ruling 4). This is how a variable that tries to switch off a safety rule "fails at start". A misspelt or left-over variable stops it too, and the log names the variable.
4. **Routing restrictions wait for Story 6.2** (delegated ruling 2).
5. **The word lists do not read your crisis services and statements** (delegated ruling 5), because they refused real services in a trial, such as "Eating disorder support line". Form, numbers and dates are checked. Nobody checks what a statement says, so have a professional you trust write yours.
6. **The privacy notice's section on options is worked out from the options** and not stored (delegated ruling 6).
7. **The story is not split** (delegated ruling 7).
8. **The third fixed option has other words than the acceptance text** (delegated ruling 8, taken by the develop step on 25 December 2026). The text says "strict: no voiceprints". The scan that keeps forbidden capabilities out of the code refuses that word, so the tab says "Strict: nothing that recognises a member by voice". It means the same.

Three figures are the story's own: the 50 dollars above, the shortest break prompt (5 minutes), and the regions that can be closed one by one (only in the United States, Canada, Australia and the United Kingdom; elsewhere the whole country).

## Changesets to ratify

None. The amendment that adds the approval-words option to this story's text is Story 3.1's, already approved, and its development applies it.

## Acts waiting

None from the create step, and none from the develop step. The signed pack of Story 3.1's Group S, already in that story's list, is what every save on a running instance waits for.

## Tests waiting

1. **Your own markets on a deployed instance.** It needs this story built and deployed, and the signed pack of Story 3.1's Group S: until then every save answers that the checks are unavailable. In the console's Markets and safety tab, first add a real crisis service for each country the pack does not cover, with a number you have read on its own page that day, and the five statements if its language is not English. Then choose the countries you mean to serve. You should see "saved as draft". If a real service is refused, note its name and the reason shown.

2. **The tab with a screen reader.** With the console open (on the local stack the story's working rules describe, or on your deployed instance), turn VoiceOver on macOS or NVDA on Windows on, and move through the Markets and safety tab by keyboard alone. You should hear each group's heading, each field's label, and each fixed block read as plain text with its reason and with no control in it; when a save is refused, the reason should be announced without you moving to it. Note anything read twice or not at all.

The develop step, 25 December 2026, walked the whole tab in a browser on a local host, with a test pack and made-up services. What each step showed is in the story's Dev Agent Record. The review step, 25 December 2026, on a different model, ran the whole suite, every gate, the mutation table and three independent reviewers again, patched three small faults in the form rules and the option texts, and took no decision that is yours. Not tried by either step: a real instance, and a screen reader (the two tests above).
