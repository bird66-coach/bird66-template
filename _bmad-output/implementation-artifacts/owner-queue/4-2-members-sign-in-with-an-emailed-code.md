# Owner queue: Story 4.2

Everything Story 4.2 leaves for the owner, in one place. Started by the create step on 25 December 2026. A later step adds to it and marks what is done, with the date.

"The story" below is `_bmad-output/implementation-artifacts/4-2-members-sign-in-with-an-emailed-code.md`. This file names no other business and not the owner.

## Decisions to ratify

Four, each taken under the standing instructions of 24 December 2026. Each is in the story's section "Rulings taken under delegation", and set out with every option's cost in "For the owner's read". Read the first two first.

1. **Someone who knows a member's address can use up that member's codes for a while** (delegated ruling 3). One address gets at most five codes an hour and ten a day, whoever asks. Past that the screen looks the same, no mail comes, and the new code step accepts nothing. A code already open in another browser still works. The screen states the limits to everybody. Saying more on the screen would tell a stranger that the address was used here within the hour or the day. A passkey, in Story 4.3, is the way round it.
2. **A member stays signed in for thirty days** (delegated ruling 4), counted from the sign-in and not extended by use. On a shared computer that is long. The alternatives are a shorter time for everybody, or a "keep me signed in" choice, which can be added later.
3. **This story builds the sign-in and not yet the way for other platforms to use it** (delegated ruling 1). Signing in to Circle or Thinkific through your instance comes whole with Story 4.4.
4. **One exception is written into the rule about member data** (delegated ruling 2): at sign-in, or once a member has confirmed a request with a code, the instance may look for that member by email address. The changeset below carries it.

Five things to know:

- **Sign-in stays closed until your mail relay's record is published** (Story 4.1), and until Story 3.4 is built. The screen then says "Sign-in is not open here yet."
- **A code works only in the browser that asked for it.** So nobody can use up a member's code by guessing. A member who asks on a laptop cannot type the code on a phone.
- **A member's row is made at the first sign-in, before the disclosure and the terms.** Somebody who stops there has an email address in your database. Story 4.5 decides what happens to it.
- **The limits are the story's own figures** (its decision 7). They leave somebody who keeps guessing at one member's address 1 chance in 20,000 a day. A group behind one internet connection can sign up at most 50 people an hour. Nothing limits the mail your whole instance sends.
- **Your console may refuse you on your own domain.** It turns away any browser that carries a cookie it did not set. A web-statistics tool on your ordinary website often sets one for the whole domain. This was so before Story 4.2, and the story records it for a later fix. The member app does not have the problem.

## Changesets to ratify

1. `docs/decisions/CHANGESET-member-lookup-at-sign-in-2026-12-25.md`: one sentence of the architecture's AD-9. Written and not applied. Story 4.2's development applies it.

## Acts waiting

None can be done before the story is built. Then:

1. **Give the member app its own address.** In Railway, open the instance's service, then **Settings**, then **Networking**, and add a second domain on port 8080, such as `app.<your domain>`. Add the DNS record it shows you. Then set two variables on the instance: `INSTANCE_APP_ORIGIN` to `https://app.<your domain>`, and `INSTANCE_CLIENT_IP_HEADER` to `X-Real-IP`. The guide will carry these steps.

## Tests waiting

Each needs the story built and deployed, the act above, Story 3.4, and your relay's published record.

1. **A real code.** Open the app's address, give an address of your own and press "Send code". A mail with the subject "Your sign-in code" should come within a minute. Type the code: the screen should read "You are signed in". If no mail comes, look for `sign-in code not sent` in the instance's log. It is not yet known whether mail leaves Railway on every plan.
2. **Whether Railway replaces a client's own `X-Real-IP`.** Its page does not say. From a terminal, run this 61 times within an hour, with an address of your own as the email and a different last number in `192.0.2.1` each time. At most five mails come:

   ```sh
   curl -s -o /dev/null -w '%{http_code}\n' -X POST "https://app.<your domain>/v1/sign-in/code" \
     -H "Origin: https://app.<your domain>" -H 'Content-Type: application/json' \
     -H 'X-Real-IP: 192.0.2.1' -d '{"email":"<your address>"}'
   ```

   The last should print 429. If it still prints 202, the header can be written by anyone, and the limits by internet address do not hold on Railway.
3. **The screen on your own phone.** The code should be offered above the keyboard on an iPhone, and a pasted code should fill all six fields.
