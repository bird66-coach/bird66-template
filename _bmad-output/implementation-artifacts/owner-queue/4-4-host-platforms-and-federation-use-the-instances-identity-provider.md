# Owner queue: Story 4.4

Everything Story 4.4 leaves for the owner, in one place. Started by the create step on 25 December 2026. A later step adds to it and marks what is done, with the date.

"The story" below is `_bmad-output/implementation-artifacts/4-4-host-platforms-and-federation-use-the-instances-identity-provider.md`. A *platform* is a website that sends its members to your app to sign in. The *provider* is an identity provider you already run, which your app can send its members to. This file names no other business than the platforms the PRD names, and not the owner.

## Decisions to ratify

Ten, each taken under the standing instructions of 24 December 2026. The first five were taken when the story was written. Each is in the story's section "Rulings taken under delegation", and set out with every option's cost in "For the owner's read". Read the first two first.

1. **A platform that does not send PKCE is refused** (delegated ruling 1). PKCE is a check that the site which began a sign-in is the one that finishes it, and both the epics and the architecture require it. **Circle's own page does not say whether Circle sends it, and Thinkific's pages could not be read.** If one of them does not, it cannot sign its members in through your app, and Story 9.4 has nothing to stand on for it. Test 1 below settles it.
2. **The console's own door is left as it is** (delegated ruling 5). The record had handed this story five pieces of work on it: listing and removing your own passkeys, signing out everywhere, changing your address after enrolment, a tidier enrolment, and a limit on strangers asking for codes at the console's address. None is in this story's text. **No planned story brings them now, so please say where they go.** The suggestion is Story 11.1, which adds tokens that can be taken back to the same tab.
3. **A person whose address is already a member's here is not joined to that account when they arrive from your provider** (delegated ruling 2). They are told to sign in with a code. It also means a member who came with a code cannot move over to your provider. If your provider does not vouch for the address, or does not put it in the sign-in itself, the check cannot be made and the person gets a second account.
4. **The member decides, each time, whether a platform gets their email address** (delegated ruling 3). Circle matches people by address, so a member who says no, or who came through your provider and has no address here, may not get in there.
5. **Your provider's own document may name up to two more hosts that your instance will call** (delegated ruling 4). Large providers keep their addresses on several hosts.

Five more, taken at the code review on 25 December 2026. Each is in the story's section "Rulings taken under delegation at the code review", with its options and costs.

6. **Your provider is not called until its terms are recorded and published** (review ruling 1). Until then the tab says nothing of whether it answers.
7. **A provider that did not answer is asked again once a minute** (review ruling 2), and not only when a member presses its button, so the tab's line about it is at most a minute old.
8. **A platform gets its members back at the return address exactly as you registered it** (review ruling 3), a query in it included, with the answer after it.
9. **While the instance is not ready it answers no platform** (review ruling 4): the token, user-information and keys addresses say 503, as the sign-in's start already did.
10. **Two sign-ins at your provider begun in two tabs of one browser: the later one now works** (review ruling 5). Before, both failed.

Four things to know:

- **A platform needs its terms recorded before it can sign anybody in,** under Vendors and processors, one record for each host it uses. The same holds for your provider.
- **The hash of each platform's secret is published in your repository** with the rest of your configuration, as the schedule has it. The secret cannot be found from it.
- **Removing a platform and adding it again makes its members look new to it.**
- **A member who came through your provider has no other way in,** unless they add a passkey. If you change or remove the provider, they cannot come back to that account.

- **If your provider is down, a member who presses its button may see the browser's own error page.** Your app sends them to the provider's address from what it last read there. They can go back and use a code.

## Changesets to ratify

1. `docs/decisions/CHANGESET-outbound-list-and-federated-link-2026-12-25.md`. Three edits, applied on 25 December 2026 by the development step and awaiting your ratification. The architecture's list of hosts the instance may call takes in the platforms and the provider you register in the console. The schedule's Host link row names D-11 beside D-1, in the archived PRD and in the schedule file, so that it covers a member who came through your provider. If you do not ratify it, the file says what to put back.

## Acts waiting

1. **Push the archive.** The changeset's second edit and one line in the architecture's change log are one commit there, 5b0aa93, made on its `main` and not pushed.

The member app needs its own address first: act 1 in `owner-queue/4-2-members-sign-in-with-an-emailed-code.md`.

## Tests waiting

Each needs the story built and deployed, that act, Story 3.4 and your relay's published record. A test platform and a test provider cover the rest.

1. **Circle or Thinkific signs a member in through your app.** It needs a plan there that has custom sign-in, which is your choice to pay for. In your console, open "Sign-in and hosts", add the platform with the return address it shows you, and copy the secret. Record its terms under "Vendors and processors" and publish. Paste the addresses, the client identifier and the secret into the platform. Then open its sign-in page as a member. You should see your app's sign-in, then a screen that names the platform, and then be back there, signed in. If you are sent back with an error at once, look in the instance's log for `platform sign-in refused` and its reason: the reason `no_pkce` answers decision 1.
2. **Your own provider, if you have one.** Register the return address the tab shows. Put the provider's secret in the hosting as `INSTANCE_FEDERATION_CLIENT_SECRET`. Fill in the issuer and the client identifier, record its terms and publish. The app's sign-in screen should then have "Continue with" and your provider's name. Use it twice: the second time should bring you to the same account.
3. **A new key while a platform is connected.** Press "Make a new key" for platforms, and sign in from the platform again at once. It should work. If it does not, that platform keeps the old key for a time; note how long.
4. **The buttons by keyboard in Firefox.** The automated Firefox could not press any button by keyboard, though it could move between them; Chrome did both. In Firefox, sign in from a platform using only Tab, Enter and the space bar. Every button should work.
