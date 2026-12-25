# Owner queue: Story 4.2

Everything Story 4.2 leaves for the owner, in one place. Started by the create step on 25 December 2026. A later step adds to it and marks what is done, with the date.

"The story" below is `_bmad-output/implementation-artifacts/4-2-members-sign-in-with-an-emailed-code.md`. This file names no other business and not the owner.

## Decisions to ratify

Seven, each taken under the standing instructions of 24 December 2026. The first four are in the story's section "Rulings taken under delegation", and set out with every option's cost in "For the owner's read"; 5 to 7 were taken at the code review on 25 December 2026 and are in "Rulings taken under delegation at the code review". Read the first two first.

1. **Someone who knows a member's address can use up that member's codes for a while** (delegated ruling 3). One address gets at most five codes an hour and ten a day, whoever asks. Past that the screen looks the same, no mail comes, and the new code step accepts nothing. A code already open in another browser still works. The screen states the limits to everybody. Saying more on the screen would tell a stranger that the address was used here within the hour or the day. A passkey, in Story 4.3, is the way round it.
2. **A member stays signed in for thirty days** (delegated ruling 4), counted from the sign-in and not extended by use. On a shared computer that is long. The alternatives are a shorter time for everybody, or a "keep me signed in" choice, which can be added later.
3. **This story builds the sign-in and not yet the way for other platforms to use it** (delegated ruling 1). Signing in to Circle or Thinkific through your instance comes whole with Story 4.4.
4. **One exception is written into the rule about member data** (delegated ruling 2): at sign-in, or once a member has confirmed a request with a code, the instance may look for that member by email address. The changeset below carries it.
5. **A counter that is full forgets its quietest entries instead of refusing new ones** (the code review's ruling 1). Each limit (codes per address, codes per internet address, and so on) is counted in memory for at most 50,000 addresses at a time. As developed, when all 50,000 places were taken, a new address was treated as over its limit: anyone with 50,000 addresses to type could have stopped every code to everybody not seen in the last day, with nothing on the screen and one line in the log. Now the quietest entries are forgotten to make room. The price: with 50,000 requests a stranger can make the instance forget how many codes one address has had, and ask for one more. Nobody can be stopped from signing in by filling the counter.
6. **An unfinished code is told "That code is not right. Check it and try again."** (the code review's ruling 2). A member who presses "Sign in" with fewer than six digits reads the words for a wrong code, since no words of their own exist for this. If you want a line of its own (such as "Give all six digits."), it is a copy change to `web/app/copy.json` and the screen, with a rebuild.
7. **A page for signed-in members answers "not ready" before the instance is ready** (the code review's ruling 3), as the sign-in screen's own state call already did, instead of "unavailable". No such page exists yet; Story 4.3 brings the first.

Five things to know:

- **Sign-in stays closed until your mail relay's record is published** (Story 4.1). Nothing can be published before the signed word lists of Story 3.1 are on `main`, which waits for you there. Until then the screen says "Sign-in is not open here yet."
- **A code works only in the browser that asked for it.** So nobody can use up a member's code by guessing. A member who asks on a laptop cannot type the code on a phone.
- **A member's row is made at the first sign-in, before the disclosure and the terms.** Somebody who stops there has an email address in your database. Story 4.5 decides what happens to it.
- **The limits are the story's own figures** (its decision 7). They leave somebody who keeps guessing at one member's address 1 chance in 20,000 a day. A group behind one internet connection can sign up at most 50 people an hour. Nothing limits the mail your whole instance sends.
- **Your console may refuse you on your own domain.** It turns away any browser that carries a cookie it did not set. A web-statistics tool on your ordinary website often sets one for the whole domain. This was so before Story 4.2, and the story records it for a later fix. The member app does not have the problem.

## Changesets to ratify

1. `docs/decisions/CHANGESET-member-lookup-at-sign-in-2026-12-25.md`: one sentence of the architecture's AD-9. **Applied on 25 December 2026** by Story 4.2's development, under delegation. It waits for your ratification. If you refuse it, the sentence comes out again, and the seam check's exception and `storage/member`'s lookup need another answer before sign-in can stay.

## Acts waiting

The story is built (25 December 2026). Once it is on `main` and deployed:

1. **Give the member app its own address.** In Railway, open the instance's service, then **Settings**, then **Networking**, and add a second domain on port 8080, such as `app.<your domain>`. Add the DNS record it shows you. Then set two variables on the instance: `INSTANCE_APP_ORIGIN` to `https://app.<your domain>`, and `INSTANCE_CLIENT_IP_HEADER` to `X-Real-IP`. The guide carries these steps, under "The app's origin". If Railway refuses a second domain on your plan, say so: the guide has a line open for it.

## Tests waiting

Development added tests 4 to 6 on 25 December 2026. It walked every screen in Chrome and Firefox without a window, with a stand-in for the relay. Tests 1 to 3 need the story deployed, the act above, and your relay's published record; tests 4 to 6 need the same, or a session that starts the app locally for you.

1. **A real code.** Open the app's address, give an address of your own and press "Send code". A mail with the subject "Your sign-in code" should come within a minute. Type the code: the screen should read "You are signed in". If no mail comes, look for `sign-in code not sent` in the instance's log. It is not yet known whether mail leaves Railway on every plan.
2. **Whether Railway replaces a client's own `X-Real-IP`.** Its page does not say. From a terminal, run this 61 times within an hour, with an address of your own as the email and a different last number in `192.0.2.1` each time. At most five mails come:

   ```sh
   curl -s -o /dev/null -w '%{http_code}\n' -X POST "https://app.<your domain>/v1/sign-in/code" \
     -H "Origin: https://app.<your domain>" -H 'Content-Type: application/json' \
     -H 'X-Real-IP: 192.0.2.1' -d '{"email":"<your address>"}'
   ```

   The last should print 429. If it still prints 202, the header can be written by anyone, and the limits by internet address do not hold on Railway.
3. **The screen on your own phone.** The code should be offered above the keyboard on an iPhone, and a pasted code should fill all six fields.
4. **A screen reader through the sign-in.** With VoiceOver on, send a code. It should read "If that address can receive mail, a code is on its way", then "Digit 1 of 6". The sentence appears at the same moment as the new screen, and some screen readers miss one that does. Then type a wrong code: it should read "That code is not right. Check it and try again."
5. **Firefox by keyboard alone.** On the sign-in screen use Tab, Enter and Space only. Each button should react to both keys. A Firefox without a window reacted to neither, on this page and on a plain one, so this could not be seen.
6. **Signing out.** Press "Sign out" on the signed-in screen. The sign-in screen should come back, and a screen reader should read its heading, "Sign in".
