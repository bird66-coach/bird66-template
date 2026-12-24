# Owner queue: Story 4.7

Everything Story 4.7 leaves for the owner, in one place. Started by the create step on 25 December 2026. A later step adds to it and marks what is done, with the date.

"The story" below is `_bmad-output/implementation-artifacts/4-7-the-jurisdiction-gate.md`. This file names no other business and not the owner.

## Decisions to ratify

Four, each taken under the standing instructions of 24 December 2026. Each is in the story's section "Rulings taken under delegation", and set out with every option's cost in "For the owner's read". Read the first two first.

1. **Either the member's word or their connection can refuse them** (delegated ruling 1). Somebody who says they live in Illinois is refused on a wellbeing instance, wherever they connect from. Somebody who says Ohio, but whose connection appears to come from Illinois, is refused for as long as that lasts, at sign-up and at every session. The price is that some honest people near a closed place are turned away, above all on phones, because a phone's address is often registered in another city. **Please put this reading to counsel with the other questions of G-8.**
2. **A member gives the place they live in once and cannot change it** (delegated ruling 2). So somebody who moves is shown the crisis services of the country they left, and somebody who chose the wrong line is stuck until their account is deleted. No planned story mends this. **I recommend adding one before you serve real members:** the member can change it when their connection agrees with the new place. It needs a line on the account screen, which is a change to the UX contract.
3. **When the instance cannot tell where a connection comes from, the member's word stands** (delegated ruling 3).
4. **The location data is a small table inside the program, made from DB-IP's free monthly file** (delegated ruling 4). DB-IP deletes each file after about two months, so a build that fetched it would soon stop working for every operator. The table is 4.6 MB, and each refresh adds about 2.6 MB to the repository for good.

Two things to know:

- **Nobody's location is verified.** A member can choose a false country and use a connection that hides where they are.
- **The table gets old.** The story says to make a new one at each release of the template, and at least each quarter. Please say if you want another rhythm. Nothing reminds you.

## Changesets to ratify

None.

## Acts waiting

1. **Name the proxy's header on your instance.** In the hosting's variables for the instance, `INSTANCE_CLIENT_IP_HEADER` must be `X-Real-IP` (Story 4.2 brings the variable). Without it the instance sees only the proxy, and the check of the connection does nothing. The log then says `connection not placed` at each sign-up.
2. **Choose the countries you serve,** in the console under Markets and safety (Story 3.8), and publish. Until then nobody can sign up.

## Tests waiting

Each needs the story built and deployed, and what the queues of Stories 4.5 and 4.6 ask for before anybody can sign up.

1. **The sheet on your own phone.** Sign up with a new address and go to the fifth sheet. Choose your country. You should pass, and the log should not say `connection not placed`.
2. **A refusal by your own word.** With another new address, choose a country you do not serve. You should see "This service is not offered there". Close the app and open it again: the same words. **That address keeps its answer** until its account is deleted, so take one you can spare.
3. **A refusal by connection.** In the console, close the country you are in and publish. Open the app as a member who lives elsewhere, or as yourself: it should refuse you. Take the closure away and publish again, and it should open.
