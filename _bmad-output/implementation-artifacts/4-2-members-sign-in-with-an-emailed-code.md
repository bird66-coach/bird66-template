---
baseline_commit: 9e47392
---

# Story 4.2: Members sign in with an emailed code

Status: done

<!-- Created 25 December 2026 by bmad-create-story, in an unattended session, against 9e47392, which is `main` after Story 4.1's create step (#25). Every cite is against 9e47392 unless it names the archive, which is read at its own `main`, 855e1b3.

Read by the session itself, with one page of the host's documentation fetched by an agent and no extraction agents: this story's block in epics.md and Stories 4.3 to 4.8, 8.1, 9.2, 9.4, 9.10 and 10.1; the spine's AD-4, AD-6, AD-9, AD-10, AD-16 to AD-20, AD-24, AD-26, AD-27, its conventions and its Stack table; M1 and the sheet in the UX contract; the archived PRD's FR-50, FR-54, D-1, D-11, D-14 and Appendix C; Story 2.8's file and the console door as built (`identity/operator`, `transport/console`, `cmd/instance`); `server/config/config.go`; the seam check; the migrator's and the isolation gate's grants; Stories 3.2, 3.4, 3.5, 4.1 and 5.2 where they touch this one.

Tried in a scratch export of 9e47392: `__Host-` cookies over plain HTTP on `localhost` and `app.localhost`, in Chrome 159 and Firefox 149, kept by each host and never sent to the other; a prototype of the three member packages under the seam check, whose one breach was the lookup by login identifier, then the re-keyed rule of decision 3, which passed it and refused two plants; the migration and the grants of decision 4 under every storage test, where only the three tests named in fact 9 failed; the insert of decision 4 under exactly those grants; the copy rows of decision 13 and the mail's words under the prepared lists, with no finding beside a planted claim that was found. Not tried: the token's code, the limits, the screens, and anything on Railway.

Validation: two rounds. The first: three independent agents on the cheaper model, about 470 items (quotes, cites and counts, with the acceptance text; the claims about sibling stories, rules and code; the agreement of the parts). 41 distinct faults, 13 outright wrong. The gravest were in the design: a code that was never mailed could still be guessed and would sign a stranger in; the cookie showed that an address's share was used up; the order of the sending steps contradicted itself; the store could not return the row of a lost race; one mutation row would have stayed green; the console's tests would not have compiled. The rest were cites and claims about code and other stories. The second and last round, for that reason: one agent over the rewritten parts, about 170 items, 18 faults, one outright wrong (a used-up address gave its place in the send queue back at once, which could be seen from outside). All are answered here. **Not re-checked by any independent agent:** the fixes of the second round, among them the empty job of decision 6, the lock's extent in decision 8, five tests or tests' rows, mutation rows 23, 36, 37 and 38, and the changeset's sentence as it now stands, whose checks the session ran on a copy. -->

**This file names no other business and not the owner** (D-15; CCR-59).

**How this file cites.** `epics:N`, `spine:N`, `prd:N`, `ux:N`, `design:N`, `0002:N` and `dw:N` mean what Story 3.2's file says they mean. `2-8:N`, `4-1:N` and `5-2:N` are lines of those stories' files. "4.1's decision 5" is a numbered decision of Story 4.1's file. The line numbers move: read a cite by its quoted text first.

**Three words.** A *challenge* is one emailed code and the browser that asked for it. The *sign-in token* is the member's, for at most thirty days. The *app origin* is where members use the instance's own app, and never the console's.

## Rulings taken under delegation — 25 December 2026

The owner's standing instructions of 24 December 2026 say that no session waits on a question. Four questions were the owner's. Each is set out under "For the owner's read" with every option's cost; here each is taken.

**Delegated ruling 1: how much of the OIDC provider is built now.** Options: A, the sign-in and its token, with the app origin as issuer; the protocol's endpoints and its library come with Story 4.4, which registers the first client; B, the whole provider now.
- **Taken: A.** **Why:** nothing can use the endpoints before a client is registered, and 4.4's own criteria are the first that test them (redirect address, PKCE, pairwise subject, RS256). Under B a public token endpoint would stand open for two stories with nobody to serve.

**Delegated ruling 2: finding a member by email address.** AD-9 says "Member-linked statements take a `MemberID`" (spine:134). At sign-in there is no member identifier yet. Options: A, a changeset that names this one exception, and the seam check admits it in one package under one typed parameter; B, no changeset: the function is handed a new identifier it does not need, so the check passes; C, the whole package is left out of the check.
- **Taken: A.** **Why:** B keeps the check green and makes it untrue. C would let a later statement in that package read any member's row unseen.

**Delegated ruling 3: when an address has had its share of codes.** Options: A, the answer stays the same, no more mail goes out until the hour or the day has passed, and a code step opened then takes no code (one already open in another browser still does); B, the screen says that this address has had too many.
- **Taken: A.** **Why:** B tells anyone who types an address that somebody has lately been signing in with it. For a coaching app that is worth hiding. The screen states both limits in plain words to everybody instead.

**Delegated ruling 4: how long a member stays signed in.** Options: A, thirty days from sign-in, not extended by use; B, shorter for all, such as seven days; C, a "keep me signed in" choice, with a short session otherwise.
- **Taken: A.** **Why:** AD-17 allows "at most thirty days" (spine:195) and each new sign-in costs a mail until passkeys exist (4.3). Downloading, correcting or deleting one's data asks for a fresh sign-in anyway (Story 8.1).

## Rulings taken under delegation at the code review — 25 December 2026

**Ruling 1: what a limiter does when it is full.** Decision 2 had it refuse a new key as one over its limit, and its cost line said that a sender with 50,000 addresses could stop the mail to every address not yet counted for a day, with nothing on the screen; two of the review's three readers found that route independently. Options: A, make room for the new key by dropping the keys past the window and then the quietest, in a batch of 500 so that a full limiter is not read through for each new key; B, keep the refusal and answer `busy` so that the outage is at least visible; C, keep the design.
- **Taken: A.** **Why:** under C 50,000 requests buy a silent day-long outage of sign-in. Under B the outage is visible and still there. Under A the same 50,000 requests buy one key's early forgetting, so a stranger can ask for a code at one address more often than its share allows, at 50,000 requests a code; nobody is stopped from being counted or from being sent a code. The limiter's test holds both halves (nothing stale, some stale), and mutation rows 40 to 42.

**Ruling 2: the words for an unfinished code.** The screen tells a member who presses "Sign in" with fewer than six digits "That code is not right. Check it and try again." (the row `sign_in.code_wrong`), and the record left a row of its own to the owner without putting it in the queue. Options: A, keep the shared row; B, a row of its own, such as "Give all six digits.", which changes `copy.json`, the screen and the committed build.
- **Taken: A.** **Why:** the words are true of an unfinished code, the web build is not otherwise touched by this review, and the owner can ask for B as a copy change at any time. It is in the owner-queue file's decisions.

**Ruling 3: a member route before the instance is ready.** The guard checked the token on a member route before asking whether the instance was ready, where the state asks first; a not-ready instance would have answered `unavailable` instead of `not_ready`. Options: A, ask readiness first on member routes too; B, leave it to Story 4.3, whose routes are the first with that audience.
- **Taken: A.** **Why:** the guard is built and tested here for that audience, and the change is four lines with a test; leaving it would hand 4.3 an inconsistency to find.

## For the owner's read

**Already settled by the record, so not put.**
- **The code:** six digits, five attempts, over mandatory TLS (spine:194). Ten minutes and single use are the operator's door's figures (`server/identity/operator/operator.go:31`), taken here too.
- **No refresh token** (spine:195), and no password anywhere (D-11).
- **The relay's record is needed for members only.** The operator's own code is sent without it (4-1:352).
- **The first sign-in makes the member row, before the front door.** "The front door runs after sign-in, so every member event has a pseudonym" (spine:134). So a person who stops at the disclosure already has a row. Story 4.5 decides what happens to it.
- **An unknown address gets a code like any other.** Signing up and signing in are one screen, so there is no "no such account".

**Ruling 1: the provider's extent** (AC 1).
- **Option A (recommended).** **Cost:** after this story the instance cannot yet sign anybody in to another platform, and has no discovery document. "Acting as its own OIDC provider" is met by the sign-in, the issuer and the token, and in full by 4.4.
- **Option B.** **Cost:** `zitadel/oidc`, `go-jose` and the OpenTelemetry modules the library brings (2-8:55) enter now, with a store for clients that has no rows and routes that no criterion of this story tests.

**Ruling 2: the lookup** (AC 3).
- **Option A (recommended).** **Cost:** one more changeset to ratify, and one exception to a rule that had none.
- **Option B.** **Cost:** the next reader trusts a check that was got round.
- **Option C.** **Cost:** the check no longer guards the table with the email addresses in it.

**Ruling 3: an address's share is used up** (AC 1, AC 6).
- **Option A (recommended).** **Cost:** someone who knows a member's address can ask for five codes an hour in that member's name, and ten a day. The member gets mail they did not ask for, and cannot sign in by code while the share is used up, except with a code already asked for in the same browser. A passkey (Story 4.3) is the way round it. A member who asked too often themselves waits for a mail that does not come, and the code of the time before stops working; the screen states the limits.
- **Option B.** **Cost:** the same person can also find out whether an address has been used here within the hour or the day.

**Ruling 4: thirty days** (AC 4).
- **Option A (recommended).** **Cost:** on a shared computer, whoever opens the browser within thirty days is the member, unless the member signed out. The screen says how long it lasts, and "Sign out" is on the first screen.
- **Option B.** **Cost:** a mail and a code each week.
- **Option C.** **Cost:** one more control on the first screen, and a choice most people do not read. It can be added later without changing the token.

## What the tree holds that the acceptance text assumes

1. **The record this story asks is designed and not built.** Stories 3.2, 3.4, 3.5 and 4.1 are `ready-for-dev` and none is on `main` as code. Theirs are `Served`, `MayServe(p core.Party) (bool, []core.TermsItem)` (4.1's decision 5), `Current()` (3.4's decision 9) and `GET /v1/theme.css` (3.2's decision 12). **Read each again on the merged tree before Group A** (task P1).
2. **Until Story 3.4 nothing is served, so nobody can sign in.** `MayServe` answers no "with nothing served" (4.1's decision 5). Without 3.4 this story can be built and proved, and a running instance tells every visitor that sign-in is not open.
3. **The console's door is the pattern.** `identity/operator` holds codes, limits and sessions under one lock with a clock a test can set; `transport/console` guards each route by audience; `storage/operator` drops the database's message and keeps its SQLSTATE (`storeErr`, `server/storage/operator/operator.go:140`). The console's headers, refusals, cookies and file serving are private to its package; its host check, `HostMatches`, is exported and `split` uses it (`server/transport/console/console.go:142-292`).
4. **The console refuses members already, by shape.** `memberCredential` (`:214`) refuses `X-Member-ID`, any `Authorization` header and any cookie the console does not set, and `TestEveryConsoleRouteRefusesAMemberCredential` plants made-up ones (`server/transport/console/console_test.go:113`). This story makes them real (dw:335).
5. **The instance has one mux for every host but the console's.** It carries the two probes and nothing else (`server/cmd/instance/main.go:207-208`), and `split` sends the console's host elsewhere (`server/cmd/instance/console.go:53`).
6. **The mail relay is configured with the console and only with it** (`consoleGroup`, `server/config/config.go:433`), and joins the outbound allow-list there (`:593-595`).
7. **`identity` and `transport` may not import `core`** (assertion 2). `core.MemberID` exists (`server/core/core.go:30`); a storage package may re-export it as an alias. The spine's `Pseudonym` type (spine:272) does not exist yet.
8. **Assertion 13 refuses the lookup.** Any function in `storage` whose SQL names a member-linked table needs a parameter whose type is named `MemberID` (`server/cmd/seamcheck/main.go:327`). dw:126 and dw:240 leave the change to this story. Assertion 10 takes a pattern once however many packages register it (tried): the app and the console may both have `GET /{$}`.
9. **`member` and `sealed_key` stand bare** (0002:9-20, 0002:205-213): keys only, no CHECK, no grant to the identity role. Their first writer brings both (dw:246, dw:260). In the trial the CHECKs and grants of decision 4 broke `TestEveryMigrationIsPinned`, `TestTheChainHoldsOnlyTablesAndKeys` and `TestExpectedIsTheHighestEmbeddedName`, which are meant to be changed with a migration, and no other storage test.
10. **The identity role may write both tables.** AD-10 gives it the member, and the ID-token and sign-in-token keys (spine:142). `sealed_key` will also hold the operator-statement key, which AD-10 does not give it; the grant is on the table, so the role will be able to read that sealed row. Its value is sealed under the instance secret, which the process holds in any case. Story 6.3 is told.
11. **No CHECK's message may reach a log.** PostgreSQL's detail quotes the failing row, address included (seen in the trial). The store does what `storeErr` does: the SQLSTATE, or a cancelled or expired context, and nothing else.
12. **The supplier list is empty** (`server/config/config.go:213`): "No configured outbound host may equal one or sit under one". An origin is not an outbound host, so nothing holds the app origin to it today.
13. **A fresh deploy has one generated domain, and the console is on it** (`docs/setup-guide.md`, "The console's origin"). The member app needs a second host name, which the operator gives it.
14. **Behind the host's proxy the connection's address is the proxy's.** Railway's page says "`X-Real-IP` for identifying client's remote IP." (https://docs.railway.com/networking/public-networking/specs-and-limits, read on 25 December 2026). It does not say whether a value sent by the client is replaced.
15. **`web/app/` is an empty page** with one row of copy, and there is no JavaScript test runner. The built `assets/` folder is one for the three surfaces, and holds no secret.

## Story

As a member,
I want to sign in to the operator's own app with a code sent to my email,
So that I can start without a third-party account, and my identity stays with the operator.

## Acceptance Criteria

Word for word from epics.md, numbered here.

1. **Given** a mail relay whose processor terms record is complete (Story 4.1)
   **When** a member enters their email on the sign-in screen (M1)
   **Then** the instance, acting as its own OIDC provider with the app origin as issuer, sends a six-digit code over mandatory TLS through the operator's relay, and the response is identical whether or not the address exists (FR-50; AD-17)
2. **And** a code allows at most five attempts and then is spent, and the screen says so plainly (AD-17)
3. **And** a first sign-in creates the member row with its pseudonym field, and member identities stay in the instance's Postgres (D-11; AD-9)
4. **And** a successful sign-in issues a sign-in token signed by the sealed sign-in-token key, valid at most thirty days, checked against an existing member row on every request; there is no refresh token (AD-17)
5. **And** no supplier identity endpoint is configured or reachable from the member path, which a structural test asserts (FR-50)
6. **And** in-memory limits apply to code sends per address and per IP, verification attempts and sign-ups; the IP is used in memory only (AD-27)
7. **And** no token or code appears in a URL or a log, which the log scan asserts (AD-17)
8. **And** M1 follows EXPERIENCE.md, in the default theme (UX-DR10)

**How each is read here.**
- **AC 1.** "Complete" is `Served.MayServe` for the `mail_relay` at the configured host. When it says no, every address gets the same answer: sign-in is not open. "Identical" covers the status, the body, the headers but for the random value of one cookie, and the work done before the answer (decision 6). "OIDC provider" is ruling 1.
- **AC 2.** The fifth wrong attempt spends the code and gets its own answer, `code_spent`, and its own line on the screen.
- **AC 2 and AC 8, on the screen.** There is no JavaScript test runner, so the walk (task E3) is what shows them; the answers behind the screen have Go tests.
- **AC 4.** "On every request" is every request to a route that serves a signed-in member. "At most thirty days" is thirty days from the sign-in, never moved.
- **AC 5.** Two things: the configuration refuses the supplier's domains for the app origin, and the member packages can call nobody.
- **AC 6.** "Used in memory only" means that no log line, row or error holds an IP address.
- **AC 8.** The passkey button of M1 is Story 4.3's, the "continue as …" of a launch token or a launcher Stories 9.3's and 9.10's, and the shells' return to this screen Epic 10's.

## The design, as this story leaves it

```text
docs/decisions/CHANGESET-member-lookup-at-sign-in-2026-12-25.md   APPLIED at A0
server/core/core.go                 gains type Pseudonym
server/config/config.go             gains INSTANCE_APP_ORIGIN and INSTANCE_CLIENT_IP_HEADER
server/identity/
  identity.go                       NEW: NewID, Digits, the Limiter; the operator's door uses the first two
  member/                           NEW: challenges, limits, the signing key, the sign-in token
server/storage/
  member/                           NEW: the identity role's store over member and sealed_key
  schema/sql/<next>_member_sign_in.sql   NEW: five CHECKs
  migrate/migrate.go                four grants; the same in isolationgate and in migrate_test
server/transport/
  surface/                          NEW: what the console and the app share, moved out of console.go
  member/                           NEW: the app's route group and its guard
  console/console.go                uses surface; nothing it answers changes
server/cmd/instance/
  member.go                         NEW: mountMember; console.go hands it the relay
  main.go                           closes the member service after the server and before the pools
  logger.go                         new fixed messages
server/cmd/seamcheck/               assertion 13 re-keyed; four patterns join the list
server/cmd/lexiconcheck/            the member mail's words become a source
web/app/                            Door.svelte, Home.svelte, api.ts, copy.json, App.svelte
docs/setup-guide.md, README.md      the two variables, and the app's own domain
```

### Decisions

1. **Two variables.**
   - **`INSTANCE_APP_ORIGIN`**, optional. Unset, no member route is mounted and the instance logs `member app not configured`. Its form is the console origin's, by the same function, with one difference: `http` is taken for `localhost` and for any name under `.localhost`. It is refused without a console, since the relay is configured there; when its host name equals the console's, whatever the ports, because cookies ignore ports; and when it equals or sits under a supplier domain (`ErrSupplierHost`).
   - **`INSTANCE_CLIENT_IP_HEADER`**, optional: the name of the one header in which the host's proxy gives the client's address. Unset, or when a request's value is not one IP address, the connection's own address is used. The guide sets `X-Real-IP`.
   - **Rejected: reading `X-Real-IP` always.** On an instance with no proxy in front, any client could write its own address.
   - **Rejected: the app on the console's host.** AD-17 and AD-19 keep the two origins apart.
   - **Cost:** the operator needs a second host name before a member can sign in. If the variable is unset behind a proxy, all visitors share one limit. If the proxy passes a client's own header through, the per-IP limits can be got round; the per-address limits still hold.

2. **What the two surfaces share moves to `transport/surface`:** `HostMatches`, the headers (each surface gives its own `Permissions-Policy`), `Refuse`, `Reply`, `Decode`, the cookie writer, the check of a POST (`Origin`, JSON, and a body limit each surface gives), the file, asset and licence handlers, and `ClientIP`. Package `identity` gets `NewID` and `Digits` from the operator's door, and a new `Limiter`: at most n events in a window for each key, read and counted in one step under its lock, over at most 50,000 keys. When it is full it makes room for a new key: it drops the keys that are past the window, and when those are too few, the keys that have been quiet longest (the code review's ruling 1; it was "treats a new key as one over its limit").
   - **Rejected: `transport/member` importing `transport/console`.** The member's package would depend on the operator's.
   - **Cost:** the console's code changes with no change in what it answers. Its tests prove that and stay as they are but for two changes: decision 11 plants real credentials in one, and the three lines that call `HostMatches` directly (`server/transport/console/console_test.go:165-167`) move to `surface` with the function, and `split` calls it there. The operator's door keeps its own send limits. A sender with 50,000 addresses to name, or with 50,000 IP addresses, which a single large IPv6 allocation holds, can make the limiter forget a key sooner than its window would, and so ask for a code at an address more often than its share allows, at the price of 50,000 requests for each code; it cannot stop anyone from being counted, or from being sent a code.

3. **The store, `storage/member`.** `type MemberID = core.MemberID`, `type Pseudonym = core.Pseudonym` and `type LoginIdentifier string`. `ByLogin(ctx, LoginIdentifier) (MemberID, error)`; `Create(ctx, MemberID, LoginIdentifier, Pseudonym, time.Time) error`; `Exists(ctx, MemberID) (bool, error)`; `SigningKeys(ctx)` and `AddSigningKey(ctx, …)` on `sealed_key` for purpose `sign_in_token`. Each statement is a literal in its call.
   - **Assertion 13 re-keyed:** in `storage/member` alone, a function with a parameter whose type is named `LoginIdentifier` passes when every statement in it names `member` and no other member-linked table. Everywhere else, and for a plain `string`, the rule is as before. The changeset says the same in AD-9's words, and leaves room for the lookup by host link, on the `host_link` table, which the story that adds it re-keys itself.
   - **Rejected:** ruling 2's B and C.
   - **Cost:** the check reads the parameter's type name and not that the statement filters by it; the store's own test covers that. The identity role now has two store packages, this and `storage/operator`, on its one pool, so that neither door holds the other's statements.

4. **The migration and the grants.** The next free number after the newest on the merged tree. Five CHECKs, named as 0003 names its bounds: `member_member_id_bound` and `member_pseudonym_bound`, `^[a-z2-7]{26}$`; `member_login_identifier_bound`, printable ASCII without spaces, equal to its own `lower()`, at most 254 characters, NULL allowed for a host-linked member; `sealed_key_key_id_bound`, `^[a-z2-7]{26}$`; `sealed_key_purpose_bound`, one of `sign_in_token`, `id_token`, `operator_statement`. SELECT and INSERT on `member` and on `sealed_key` for the identity role, in the three places together (`server/storage/migrate/migrate.go:425`, `server/storage/isolationgate/isolationgate.go:227-230`, `server/storage/migrate/migrate_test.go:790-793`).
   - **A first sign-in:** `ByLogin` finds none, the sign-up limit is read, `INSERT … ON CONFLICT (login_identifier) DO NOTHING`, and then the service asks `ByLogin` and uses the identifier that answers, never the one it made. Two first sign-ins at once end with one row, and both get its identifier.
   - The other columns of `member` keep no CHECK: Stories 4.6 and 4.7 write them first. The schedule file holds no constraint, so it does not change.
   - **Cost:** a purpose word added later needs a migration. No UPDATE grant exists, so a changed address and a key's retirement wait for the stories that need them.

5. **A challenge belongs to the browser that asked.** Asking sets `__Host-sign-in`, a new 128 random bits every time, for ten minutes, `HttpOnly`, `Secure`, `SameSite=Strict`. In memory, under that value: the address, the expiry, the wrong attempts, and the code **or nothing**. The code works only with that cookie.
   - **A challenge with no code** is made when no mail goes out for it. It can never succeed. Until it expires it answers any six digits as a wrong code: `code_wrong` four times, then `code_spent`. From outside it cannot be told from one whose code was mailed.
   - **So** nobody can spend a member's code by guessing from another browser, nobody can guess at a code that was never mailed, and a code read out to a stranger opens nothing for them unless they asked for it themselves.
   - Asking again in the same browser drops the challenge before it, whatever comes of the new one. At most 10,000 challenges are live; past that the answer is 503 `busy`.
   - **Rejected: codes keyed by address,** as the operator's door has them. Any visitor could spend any member's code with five guesses.
   - **Rejected: keeping the earlier code when the address's share is used up.** Its age, its attempts or its cookie would then differ from a new challenge's, and a stranger could read from that what ruling 3 hides.
   - **Cost:** a code asked for on a laptop cannot be typed on a phone, and the mail says so. A restart forgets every live code. A sender with many IP addresses can fill the 10,000 places, and then nobody can ask for a code until some expire.

6. **Sending: `POST /v1/sign-in/code`, body `{"email": "…"}`.** In this order:
   1. The address is trimmed, lower-cased and held to a shape: ASCII, at most 254 characters, a host name with a dot after the `@`, and before it any character an address may hold unquoted, an apostrophe among them. Otherwise 400 `bad_address`. The operator's rule in `config` (`emailAddress`, `server/config/config.go:914`) is narrower and stays the operator's.
   2. The instance is ready, or 503 `not_ready`. The relay may serve members, or 503 `sign_in_closed`. Both are the same for every address.
   3. The per-IP limit, or 429 `too_many_requests`. Then a place for a challenge and a place among the sends are taken, or 503 `busy`.
   4. The per-address limit is read and counted. Within it, the challenge gets a code and the mail is handed to its goroutine. Past it, the challenge gets no code, and its place among the sends is held by an empty job that sends nothing and lasts as long as the last real mail took.
   5. The answer is 202 `{"status": "requested"}` with the challenge's cookie, the same in both cases. **No statement is run at any step,** so nothing here knows whether the address has a member. Nothing in the answer says which case it was.
   - **The send** runs under the request's context without its cancellation and with a fifteen-second timeout, at most eight at once and a hundred waiting. A panic in it is recovered and logged. When the instance stops, the sends in hand get the rest of the shutdown's time.
   - **A send that fails still counts,** and its code stays guessable like any other. If it were given back, a relay that is down would lift the limit on guessing.
   - **The mail:** subject "Your sign-in code"; body "Your sign-in code is NNNNNN.", an empty line, "It works once, for ten minutes, in the browser that asked for it. If you did not ask for a code, ignore this message: nobody is signed in without it." No code in the subject, which a locked phone shows. No business name: AD-16 gives the relay "an address and a code" (spine:187).
   - **Rejected: waiting for the relay before answering.** The time would tell a refused recipient from an accepted one.
   - **Cost:** a member whose relay is down sees the ordinary screen and gets no mail, and five tries use up the hour. The operator sees `sign-in code not sent` in the log. A slow relay fills the hundred places, and then everybody gets `busy`. The empty job hides a used-up share from somebody who fills the queue and counts; it takes about as long as a mail and not exactly as long, so a patient observer of a quiet instance may still learn something from timing.

7. **The limits,** all in memory and all this story's figures:

   | What | By address | By IP |
   |---|---|---|
   | Codes sent | 5 an hour, 10 a day | 60 an hour |
   | Attempts at a code | 5 for each code | 100 an hour |
   | New members | — | 50 an hour |

   - An IPv4 address is its own key, and an IPv6 address counts by its first 64 bits.
   - The sign-up limit is read after a right code, before the row is made. Past it the answer is 429 and the code stays as it was; after an hour's wait the member needs a new one.
   - **Cost:** ten codes a day with five attempts each let one address be guessed at 50 times a day, 1 chance in 20,000 a day for somebody who keeps at it, while the member gets ten mails a day that they did not ask for. A class behind one IP address signs up at most 50 an hour. There is no limit for the whole instance, so a sender with many IP addresses can still use up the relay's quota. A restart forgets every count.

8. **Entering the code: `POST /v1/sign-in/verify`, body `{"code": "…"}`.** `ready` and the relay's record are asked first, as in decision 6's step 2, so a record withdrawn stops sign-in at once.

   | Outcome | Answer |
   |---|---|
   | Not six digits | 400 `bad_request`, no attempt spent |
   | Too many attempts from this IP | 429 `too_many_requests` |
   | No live challenge: none, expired, used or replaced | 400 `code_gone` |
   | Another request is using this challenge | 503 `busy`, no attempt spent |
   | Wrong, or a challenge with no code, the first to the fourth time | 400 `code_wrong` |
   | The same, the fifth time | 400 `code_spent`, and the challenge is gone |
   | Right, a new address, and the sign-up limit is reached | 429 `too_many_requests`, and the challenge is as it was |
   | Right, but the database fails | 503 `unavailable`, and the challenge is as it was |
   | Right | 200 `{"status": "signed_in"}`, the token's cookie, the challenge's cookie cleared |

   - The comparison and the count of a wrong attempt are one step under the lock, so guesses sent at once cannot pass five. The code is compared in constant time, and a challenge with no code is compared with one made for the comparison and then refused. A right code marks its challenge as in use under the lock before the database is asked, so two requests cannot both use it. The mark is taken off if the database or the sign-up limit says no, and nothing is put back if the browser has asked for a new code meanwhile.
   - **Cost:** whoever holds the code learns whether the address was new only through what the app shows next, which is theirs to know. Somebody past an address's share types five codes for nothing.

9. **The sign-in token.** A compact JWS written with the standard library: `header.claims.signature`, Ed25519.
   - The header is exactly `{"alg":"EdDSA","typ":"sign-in+jwt","kid":"<key_id>"}`. A check builds that text for each live key and compares bytes. It never reads an algorithm from the token.
   - The claims: `iss` and `aud`, the app origin; `sub`, the member identifier; `iat`, the moment of the sign-in; `exp`, `iat` and thirty days.
   - **The check, on every request to a member route:** at most 1,024 bytes; a known header; the signature; issuer and audience equal to the configuration's; `iat` not in the future; `exp` in the future and no more than thirty days after `iat`; then `Exists` on the member. A failed check is 401 `signed_out` and clears the cookie. A database that does not answer is 503 `unavailable` and leaves it.
   - The guard hands the route the member identifier and `iat`, the moment of the last sign-in, which Story 8.1 needs.
   - **The key:** a 32-byte seed made at the first sign-in that finds none, sealed with `secret.Seal` under `"sealed_key.private_key_sealed"` (dw:201), in one short statement (dw:201). The newest that is not retired signs; every one that is not retired verifies. The rows are read once and kept in memory.
   - **Rejected: a random session value stored in a table.** AD-17 says signed, and the schedule has no such table.
   - **Rejected: `go-jose` for one fixed form.** It arrives with 4.4.
   - **Cost:** signing out clears the browser's copy. A copy taken from the browser before that works until it expires or the member's row is gone. Moving the app to another origin signs everybody out. Rotating this key has no screen: AD-10 speaks of the console calling its rotation, AD-20's list of keys the console rotates leaves it out, and Story 4.4 settles it.

10. **Where the browser keeps it.** The cookie `__Host-member`: `HttpOnly`, `Secure`, `SameSite=Strict`, `Path=/`, thirty days. Never in a body, a header the page can read, a URL or browser storage.
    - `Strict` holds because the page is static and asks for its state itself, from its own origin.
    - **Cost:** the shells cannot use a cookie of a web view. Story 10.1 adds the bearer form, 9.2 the embed's own cookie, and 4.4 and 9.4 decide what a visit from another site needs.

11. **The routes, on the app's host only.** `Routes` lists each with its audience, as the console's does.

    | Pattern | Audience |
    |---|---|
    | `GET /{$}`, `GET /assets/{file}`, `GET /licences/{file}` | door |
    | `GET /v1/member/state` → `{"signed_in": …, "open": …}` | door |
    | `POST /v1/sign-in/code`, `POST /v1/sign-in/verify` | door |
    | `POST /v1/sign-out` → 204, the cookie cleared | door |

    - **The guard,** in order: the host, or 404; an `Authorization` header, `X-Member-ID` or either of the console's cookies is 403 `wrong_audience`, and any other cookie is ignored; for a POST, `Origin` equal to the app origin and a JSON body of at most 4 KiB; for the member audience, decision 9's check. **No route of this story has the member audience;** the guard is built and tested for it here, on a route of the test's own, and Story 4.3's are the first to use it.
    - **The state** runs decision 9's check itself when the cookie is there: a token that fails is `signed_in` false and its cookie is cleared; a database that does not answer is 503 `unavailable` and leaves it.
    - **Signing out asks nothing.** It clears the cookie whether the token is live, expired or unreadable, and with the database down, so that a member can always leave a shared computer.
    - `open` is the relay's record alone, so the page can say that sign-in is not open before anyone types. An instance that is not ready answers the state with 503 `not_ready`.
    - `GET /v1/theme.css` is 3.2's route on the same mux. 3.2 links it from the page; the developer confirms that it answers on this host.
    - The policy is the console's, `frame-ancestors 'none'` included (AD-19), with camera, microphone and geolocation off. Story 5.9 opens the microphone.
    - **The console:** its guard test now also sends a real `__Host-member` cookie and the same token as a bearer, and is refused. The app's guard test sends a console session. Neither host answers the other's routes.
    - **Rejected: refusing every cookie the app does not set,** as the console does. A web-statistics cookie set for the operator's whole domain by their ordinary website reaches the app's host too, and every visitor of that website would be locked out.
    - **Cost:** the two guards differ. The console keeps the strict rule, and so an operator whose browser holds such a cookie is refused at a console on their own domain (`server/transport/console/console.go:218-222`). That was so before this story; task F2 records it.

12. **No supplier on the member path (AC 5).**
    - `config.load` refuses an app origin at a supplier domain, tried with the planted list its tests use, since the real one is empty.
    - `TestNoSupplierOnTheMemberPath`, in `cmd/instance`, takes `config.SupplierDomains()` as a value (dw:162). Over the non-test files of `identity`, `identity/member`, `storage/member`, `transport/member` and `transport/surface` it asserts: no use of an `http` client, transport or request constructor, or of a `net` dial; no string holding an address with a host (`scheme://host`; the bare `://` that `HostMatches` cuts at is not one); no listed domain. It plants one of each in a source of its own and sees each found.
    - The built page is held by the site tests' origin rule (`TestTheSiteNamesNoOtherOrigin`, `server/transport/web/site_test.go:222`) and by `connect-src 'self'`.
    - **Cost:** a call through another package of the tree would pass this test; the outbound allow-list is what stops it at run time.

13. **M1, in `web/app/`.** `App.svelte` asks for the state and shows the door or the signed-in view. The ground is cream (design:137), with the theme's sheet, a label above each field, errors in text below it, 44px targets and one full-width primary button.
    - **The email step:** one field, `type="email"`, `autocomplete="email"`. **The code step:** a labelled group of six inputs of one digit, `inputmode="numeric"`, the first with `autocomplete="one-time-code"` and no `maxlength`. Six digits that arrive in any one field, by a paste or by the phone's own offer of the code, are spread over the six from the first. A digit moves on, Backspace in an empty field moves back, and the sixth digit sends nothing by itself: the button does. After `code_spent` and `code_gone` the fields are disabled and only a new code is offered.
    - **Which words for which answer:** `code_wrong`, `code_spent`, `code_gone`, `bad_address` and `too_many_requests` have rows of their own; `sign_in_closed` shows `sign_in.closed`; `not_ready` and `unavailable` show `app.unreachable`; `busy`, `bad_request` and anything else show `sign_in.failed`. `signed_out` shows the door.
    - **"Send a new code"** appears after 30 seconds, and at once after `code_spent` or `code_gone`. Status lines are in a polite live region. No countdown.
    - **Signed in:** one sentence and "Sign out", until Story 5.9 brings the session screen.
    - **The copy,** each a row of `web/app/copy.json`:

      | Key | Words |
      |---|---|
      | `sign_in.heading` | Sign in |
      | `sign_in.intro` | Give your email address. A six-digit code comes to it, and there is no password. |
      | `sign_in.email` | Email |
      | `sign_in.send` | Send code |
      | `sign_in.closed` | Sign-in is not open here yet. |
      | `sign_in.code_heading` | Enter your code |
      | `sign_in.sent` | If that address can receive mail, a code is on its way. It works once, for ten minutes, in this browser. |
      | `sign_in.share` | One address gets at most five codes in an hour, and ten in a day. |
      | `sign_in.code` | Six-digit code |
      | `sign_in.digit` | Digit {n} of 6 |
      | `sign_in.stay` | You stay signed in on this browser for 30 days, or until you sign out. |
      | `sign_in.verify` | Sign in |
      | `sign_in.again` | Send a new code |
      | `sign_in.other` | Use another address |
      | `sign_in.code_wrong` | That code is not right. Check it and try again. |
      | `sign_in.code_spent` | That was the fifth wrong try, so this code no longer works. Send a new one. |
      | `sign_in.code_gone` | That code no longer works. Send a new one. |
      | `sign_in.bad_address` | Give one email address, such as name@mail.example. |
      | `sign_in.too_many` | Too many tries from here. Wait an hour, then try again. |
      | `sign_in.failed` | That did not work. Try again. |
      | `app.unreachable` | This page cannot reach its instance right now. Reload to try again. |
      | `app.loading` | Loading. |
      | `home.heading` | You are signed in |
      | `home.empty` | There is nothing else here yet. |
      | `home.sign_out` | Sign out |

    - **Rejected: sending at the sixth digit.** A mistyped last digit would cost one of five attempts.
    - **Cost:** the page shows no passkey until 4.3. The record gives the app's mounting to Story 5.9 (dw:318); this story mounts the page, its policy and these two views, and leaves the rest of that line to 5.9.

14. **The log.** New fixed messages: `member app mounted`, `member app not configured`, `sign-in code sent`, `sign-in code not sent` (reason `relay_failed`, `address_limit` or `panic`), `member signed in`, `sign-in refused` (reason: the answer's code), `sign-in key created`. None carries an address, an IP, a member or whether the member was new. The access log writes the route's pattern already.
    - **Cost:** an operator cannot see from the log who had trouble signing in, nor that one IP address caused it.

15. **The mail's words are checked.** `lexiconcheck`'s table gains a source, "the member's sign-in mail", of kind `KindScaffoldCopy`, read from exported constants of `identity/member`.
    - **Cost:** none beyond one row. The operator's own code mail stays unread, as today.

### The tests

| Where | Test | Holds |
|---|---|---|
| `config` | `TestTheAppOrigin` | the forms taken and refused; no console, the console's host name on another port, and a planted supplier domain each refused; `http://app.localhost:8080` taken |
| `config` | `TestTheClientIPHeader` | a header name taken; a space, a colon and 65 characters refused |
| `identity` | `TestTheLimiter` | the window slides; the 50,001st key is refused while none is stale, and taken once one is |
| `identity/member` | `TestTheAnswerIsTheSameForEveryAddress` | known, unknown and used-up addresses: the same result, a new challenge value each time, and a store that counts sees no call |
| `identity/member` | `TestACodeNeverMailedNeverSignsIn` | past an address's share: a challenge is made, no mail goes; every one of a small set of codes the test's own source would give is wrong; the fifth is `code_spent`; its answers, attempts and expiry equal a mailed challenge's step for step |
| `identity/member` | `TestTheAddressShape` | capitals and spaces around are tidied; `o'neil+a@mail.example` is taken; two addresses, a display name, a quoted part, a line break, a host with no dot and 255 characters are refused |
| `identity/member` | `TestACodeAllowsFiveAttempts` | four wrong then right signs in; fifty wrong at once are four `code_wrong`, one `code_spent` and the rest `code_gone`; the fifth wrong answers `code_spent`, and the right code after that is `code_gone` |
| `identity/member` | `TestACodeBelongsToItsBrowser` | two browsers, one address: the one's right code is wrong in the other; five wrong there leave this one live |
| `identity/member` | `TestACodeIsUsedOnce` | twenty right attempts while the store is held give one token and nineteen `busy`; expired and replaced codes are `code_gone`; a new code asked for while the store is held is not undone by its failure |
| `identity/member` | `TestALostRaceUsesTheRowThatIsThere` | a store that answers the first lookup with none, then takes no row because another is there: the token names the other's identifier |
| `identity/member` | `TestThereIsRoomForSoMany` | the 10,001st challenge, and the 109th send with a relay that hangs, are `busy`; an address past its share takes a place like any other, and holds it |
| `identity/member` | `TestAFailedStoreLeavesTheCode` | the store fails, 503; it recovers, and the same code signs in |
| `identity/member` | `TestTheLimitsOfDecision7` | each cell of the table at its last allowed and its first refused event, and again after the window; the sends' limit by address changes no answer |
| `identity/member` | `TestAFailedSendCounts` | five failures use up the hour; a panic in the sender is recovered; a stop waits for a send in hand |
| `identity/member` | `TestTheToken` | each claim, the header, the signature and the length altered in turn is refused; tokens signed with the live key but with another `iss`, another `aud`, an `iat` in the future, or an `exp` thirty-one days after `iat`, are each refused; `alg` `none` and an RS256 header are refused; the twenty-ninth day passes and the thirty-first does not |
| `identity/member` | `TestTheTokenNeedsItsMember` | the row is gone: `signed_out`; the store fails: `unavailable` |
| `identity/member` | `TestTheSigningKey` | made once under two first sign-ins; sealed and not readable in the column; a second service reads the same key; a retired key's token is refused |
| `storage/member` | `TestTheMemberStore` | as the identity role: a row created with a pseudonym that is not its identifier; the same address twice is one row; a lookup finds its own row and no other; an UPDATE is refused; no error holds the address |
| `storage/schema` | the pin, the version and the chain-shape tests | the file's name and pin; the five CHECKs in the list |
| `storage/migrate`, `isolationgate` | the grants' tests | the four grants, in the three places |
| `cmd/seamcheck` | `TestAMemberIsFoundByLoginInOnePlace` | taken in `storage/member` with the typed parameter; refused with a `string`, with a second member-linked table, with a query held in a variable, and in another package |
| `cmd/seamcheck` | `TestTheRouteListIsPinned` | four new patterns |
| `transport/member` | `TestEveryAppRouteIsGuarded`, `TestTheAppRefusesAnOperator`, `TestTheAppAnswersOnlyOnItsHost`, `TestPostsNeedTheAppOrigin`, `TestEveryAppResponseCarriesItsHeaders`, `TestASignedOutTokenClearsItsCookie` | the console's tests, for the app; each cookie's attributes; an unknown cookie is ignored |
| `transport/member` | `TestTheSendAnswersAreTheSameOverHTTP` | the real service behind the real routes: status, body and every header equal for a known, an unknown and a used-up address, but for the cookie's value, which is new each time |
| `transport/member` | `TestNoTokenLeavesButInItsCookie` | a successful sign-in, a state and a sign-out: no body, no other header and no `Location` holds the token, the challenge or the code |
| `transport/member` | `TestSigningOutNeedsNothing` | live, expired and unreadable tokens, and a store that fails: 204 and the cookie cleared |
| `transport/surface` | `TestHostMatches` | the console test's three lines, moved |
| `transport/surface` | `TestClientIP` | the header unset, set, absent, a list, not an address; IPv6 by its first 64 bits |
| `transport/console` | its tests as they are but for the lines moved; `TestEveryConsoleRouteRefusesAMemberCredential` | gains the real cookie and a bearer token |
| `cmd/instance` | `TestAMemberSignsIn` | the instance's own wiring and a database: closed with nothing served; a snapshot with the relay's record served; code, verify, state, sign-out; the record withdrawn between code and verify stops it; two browsers with one new address at once end with one row and one identifier; the row, a pseudonym that is not its identifier, and no log row |
| `cmd/instance` | `TestNoSupplierOnTheMemberPath` | decision 12 |
| `cmd/instance` | `TestLogScanTheMemberApp` | decision 14: the code, the token, the challenge, the address and the IP planted through success and every refusal; none is in the log, and no request line holds one |
| `cmd/lexiconcheck` | its table's tests | the new source is read; a planted claim in it is found |

## Earlier instructions this story does not follow

- **dw:335's words "the console guard's member forms … become real credentials"** are followed for the cookie. The bearer form becomes real in Story 10.1; until then the app refuses it too, and the console's test plants a real token in it.
- **2-8:55 says the OIDC library "waits for the members' provider (Story 4.2)".** Ruling 1 moves it to 4.4.

## Tasks / Subtasks

### Preconditions

- [x] **P1.** Story 4.1 is on `main`: `git grep -n 'MayServe(' -- 'server/app/*.go'` finds the method. If it does not, stop: write `failed: Story 4.1 is not on main` to the result file and change nothing else. Then read every name of fact 1 and record each difference.
- [x] **P2.** Which of Stories 3.4, 3.8, 5.3 and 5.4 are on `main`. If 3.4 is not, the walk and `TestAMemberSignsIn` fill `Served` themselves, as 4.1's walk does, and the record says that no running instance opens sign-in yet.
- [x] **P3.** The newest migration's number; the console's routes (12 at 9e47392), the seam check's patterns (19) and assertions (19). This story adds one migration and four patterns, and no assertion.
- [x] **P4.** The branch is clean and cut from `main`; both gates exit 0 on that tip; Postgres, Node and Docker as 3.2's P5 to P7 ask. The acceptance text, read again at the heading "Story 4.2".

### Working rules

3.2's "Working rules" hold here word for word: one commit per group, staged by name, the tree green at each; the scans and both gates before and after a commit; a scratch database of the session's own; the web build and its committed copy in one commit; the walk on local hosts only.

### Group A0: the changeset (delegated ruling 2)

- [x] **A0.** Apply `docs/decisions/CHANGESET-member-lookup-at-sign-in-2026-12-25.md` with its checks, and change its status line as it says. If the write is refused, leave it, add it to the owner-queue file's acts and carry on: no code depends on it. The sprint row reads `in-progress`.

### Group A: the schema, the store and the check (AC 3)

- [x] **A1.** `core.Pseudonym`. The migration, its pin, the version test's name and the chain-shape list; the four grants in the three places (decision 4).
- [x] **A2.** Assertion 13 with its test, then `storage/member` with its test (decision 3). Close dw:126 and dw:240.

### Group B: shared parts and configuration (AC 5, AC 6)

- [x] **B1.** `transport/surface` and package `identity`'s functions, with the operator's tests untouched and the console's changed only as decision 2 says.
- [x] **B2.** The two variables and their tests; the README's table and local-run lines (decision 1).

### Group C: the sign-in (AC 1 to 4, 6)

- [x] **C1.** Challenges, sending and the limits (decisions 5 to 7).
- [x] **C2.** The key and the token (decision 9). The verify path (decision 8).
- [x] **C3.** `transport/member`, the seam check's patterns and the console's guard test (decisions 10 and 11).
- [x] **C4.** `cmd/instance/member.go`: the store, the relay's `Send`, `ready`, and a function that asks `Served.MayServe` for the relay's party. The service closes after the server's shutdown and before the pools. The logger's messages. `TestAMemberSignsIn`, the log scan's next path (3.4 takes 7) and `TestNoSupplierOnTheMemberPath` (decisions 12 and 14).
- [x] **C5.** The lexicon check's source (decision 15).

### Group D: the screen (AC 2, AC 8)

- [x] **D1.** `web/app/`, the copy rows, the build and its committed copy (decision 13).
- [x] **D2.** The guide: the two rows of the instance's table; a paragraph "The app's origin" after "The console's origin" (a second domain on the instance's service, port 8080, for the app alone); two lines in "As seen on a test deploy" (whether a client's own `X-Real-IP` is replaced; whether a service takes a second domain on the plan). `TestTheGuideMatchesConfig` stays green.

### Group E: proofs

- [x] **E1.** The mutation table, each row both ways, in a scratch worktree.
- [x] **E2.** The whole of 3.2's task G2, the lexicon check and the deploy check. The image runs with neither variable, as before.
- [x] **E3.** The walk, with 3.2's decision 18's scratch command: the real routes, service and store, `http://localhost:<port>` for the console and `http://app.localhost:<port>` for the app, `Served` holding a snapshot with the relay's record, and a sender that writes the mail to a file under `$SCRATCH`. In Chrome and in Firefox, record what each showed: sign-in not open, before the record is served; a bad address; the code step for a new and for a known address, and that the two look the same; a pasted code; each digit's focus by keyboard alone; four wrong and a right one; five wrong; "send a new code" at 30 seconds and the new code; the sixth code in an hour, which does not come; a code asked for in one browser and typed in the other; signed in, reloaded, and after a restart of the command; sign out; a member's row deleted while signed in; 200% zoom and a narrow window.
- [x] **E4.** The scans and both gates over the tip and the pushed range.

### Group F: the record

- [x] **F1.** The Dev Agent Record: what P1 found, each decision that changed in the building, the walk, the mutation table's results.
- [x] **F2.** `deferred-work.md`: dw:125 for this story's routes; dw:318's first words, for what this story mounted; dw:126, dw:240 and dw:335 closed; dw:162 for the structural test, its other parts open; dw:201 and dw:223 met for the sign-in key and open for the others; dw:246 and dw:260 met for `member`'s three columns and for `sealed_key`. Three new lines: the console refuses any cookie it did not set, so a cookie for the operator's whole domain locks the operator out of a console on it (decision 11); a mail may outlive its context in `infra/mail`; and the stop with a mail in hand, which no test sees until a running instance can open sign-in (the words "One new line" were corrected at the code review).
- [x] **F3.** The owner-queue file: what the walk leaves, each with the screen and what should be seen.
- [x] **F4.** Status `review`; the sprint row. An unattended session leaves its pull request open, green and unmerged: the code review merges it.

## Guards made to fail on purpose — the mutation table

Each is broken once, the named test is seen red, and the break is undone.

| # | The break | Goes red |
|---|---|---|
| 1 | the send asks the store whether the address exists | `TestTheAnswerIsTheSameForEveryAddress` |
| 2 | the address's limit answers 429 | `TestTheAnswerIsTheSameForEveryAddress`, `TestTheSendAnswersAreTheSameOverHTTP` |
| 3 | sign-in opens whatever `MayServe` says | `TestAMemberSignsIn` |
| 4 | a sixth attempt is allowed | `TestACodeAllowsFiveAttempts` |
| 5 | the fifth wrong attempt answers `code_wrong` | `TestACodeAllowsFiveAttempts` |
| 6 | codes are kept by address | `TestACodeBelongsToItsBrowser` |
| 7 | a right code does not mark its challenge before the store is asked | `TestACodeIsUsedOnce` |
| 8 | a failed store spends the code | `TestAFailedStoreLeavesTheCode` |
| 9 | the service gives the member identifier as the pseudonym | `TestAMemberSignsIn` |
| 10 | `ON CONFLICT` is dropped | `TestTheMemberStore` |
| 11 | the token's signature is not checked | `TestTheToken` |
| 12 | `exp` is not held to thirty days after `iat` | `TestTheToken` |
| 13 | the member row is not asked for | `TestTheTokenNeedsItsMember` |
| 14 | a failed store reads as signed out | `TestTheTokenNeedsItsMember` |
| 15 | the key is stored unsealed | `TestTheSigningKey` |
| 16 | a key is made at every start | `TestTheSigningKey` |
| 17 | an app origin at a supplier's domain is taken | `TestTheAppOrigin` |
| 18 | an app origin with the console's host name and another port is taken | `TestTheAppOrigin` |
| 19 | the member service fetches a URL | `TestNoSupplierOnTheMemberPath` |
| 20 | each cell of decision 7's table, one higher | `TestTheLimitsOfDecision7` |
| 21 | IPv6 addresses count whole | `TestClientIP` |
| 22 | the log line for a refusal carries the address as its `reason`, a key the logger keeps | `TestLogScanTheMemberApp` |
| 23 | the token is also in the verify answer's body | `TestNoTokenLeavesButInItsCookie` |
| 24 | the member cookie loses `HttpOnly` | `TestEveryAppResponseCarriesItsHeaders` |
| 25 | one app route is registered without the guard | `TestEveryAppRouteIsGuarded` |
| 26 | the console admits `__Host-member` | `TestEveryConsoleRouteRefusesAMemberCredential` |
| 27 | the app admits the console's session cookie | `TestTheAppRefusesAnOperator` |
| 28 | assertion 13's exception is for every storage package | `TestAMemberIsFoundByLoginInOnePlace` |
| 29 | the exception ignores the other tables a statement names | `TestAMemberIsFoundByLoginInOnePlace` |
| 30 | one grant is missing in the migrator | the grants' tests |
| 31 | a claim is planted in the mail's words | the lexicon check |
| 32 | the address's shape takes a line break | `TestTheAddressShape` |
| 33 | a challenge past the address's share gets a code | `TestACodeNeverMailedNeverSignsIn` |
| 34 | a failed send is given back | `TestAFailedSendCounts` |
| 35 | the challenge's cookie value is kept when nothing is sent | `TestTheAnswerIsTheSameForEveryAddress`, `TestTheSendAnswersAreTheSameOverHTTP` |
| 36 | the service uses the identifier it made after a lost race | `TestALostRaceUsesTheRowThatIsThere` |
| 37 | an address past its share gives its place among the sends back at once | `TestThereIsRoomForSoMany` |
| 38 | a wrong attempt is counted after the lock is let go | `TestACodeAllowsFiveAttempts` |
| 39 | signing out asks the store | `TestSigningOutNeedsNothing` |

Added at the code review (25 December 2026), one for each test above that had no row, and four for the review's own patches:

| # | The break | Goes red |
|---|---|---|
| 40 | a full limiter makes no room, and grows past 50,000 keys | `TestTheLimiter` |
| 41 | a full limiter drops the loudest keys, not the quietest | `TestTheLimiter` |
| 42 | the window does not slide: every event counts | `TestTheLimiter` |
| 43 | a member route is not refused before readiness | `TestASignedOutTokenClearsItsCookie` |
| 44 | a dead token's cookie is not cleared | `TestASignedOutTokenClearsItsCookie` |
| 45 | the guard skips the host check | `TestTheAppAnswersOnlyOnItsHost` |
| 46 | a POST from any origin is admitted | `TestPostsNeedTheAppOrigin` |
| 47 | `code_spent` answers 401 | `TestTheDoorsRefusalsHaveTheirStatus` |
| 48 | the header's name takes a colon | `TestTheClientIPHeader` |
| 49 | `NewID` is 120 bits | `TestTheForms` |
| 50 | the mail loses its empty line | `TestTheMail` |
| 51 | a code is asked for while the instance is not ready or sign-in is closed | `TestWhatRefusesEveryAddressAlike` |
| 52 | a stop does not wait for a send in hand | `TestAStopWaitsForASendInHand` |
| 53 | the default ports are swapped between the schemes | `TestHostMatches` |
| 54 | the pseudonym's CHECK is dropped from the migration | `TestTheSignInVocabularyIsHeld` |
| 55 | the migration's text changes | `TestEveryMigrationIsPinned` |
| 56 | a route leaves the pinned list | `TestTheRouteListIsPinned` |
| 57 | the console's host takes every request | `TestEachHostServesItsOwnRoutes` |
| 58 | the app is never mounted | `TestARunningInstanceMountsTheApp` |
| 59 | the mail source is not read by the lexicon check | `TestTheCheckReadsEverySource` |

## Dev Notes

### Traps

- **`SameSite` and `__Host-` do not separate ports.** `localhost:8080` and `localhost:8081` share cookies. Locally the app is `app.localhost`, on the same port as the console.
- **Safari keeps no `Secure` cookie over plain HTTP,** and does not resolve `app.localhost` by itself. Walk in Chromium and Firefox, as the README says for the console.
- **The seam check prints a line for each `context.WithoutCancel`** and does not fail on it. Say in a comment beside it why the send outlives its request. `context.Background()` there does fail.
- **Never compare the header by decoding it.** A decoded `alg` is an attacker's choice.
- **Read `ready` and `MayServe` before the address's limit,** and never return early on the address after step 1 of decision 6. The case past the limit must do what the other does: a new challenge, a new cookie value, the same answer.
- **A challenge with no code holds no code.** Do not give it a random one that was never mailed: that one can be guessed.
- **`http.MaxBytesReader` and the JSON check come from the console's guard.** Move them once; do not write a second version.
- **`split` compares hosts for the console.** The app's guard does its own comparison: a request for any third host still reaches the probes, and must find no member route.
- **The health check's host is neither origin.** The probes stay unguarded.
- **Zero-length and repeated cookies.** `r.Cookie` returns the first of two with one name; both came from this host, so take the first and do not try the second.
- **An address may hold `'`, `+` and `%`.** It is a JSON value and never part of a path or a query.
- **Do not log the relay's error text.** A relay's own words can quote the recipient. `mail.ErrSend` carries none of them (`server/infra/mail/mail.go:17-19`); log the reason `relay_failed` and no error.
- **`transport` cannot name a `core` type.** The guard hands on `storage/member`'s identifier through `identity/member`; do not import `storage` in `transport`.
- **Scaffold copy** may not hold "safe", "approved", "certified" or "compliant".

### Testing standards

3.2's hold: Go tests beside what they test, database tests under `INSTANCE_REQUIRE_DB=1` with none skipped, no JavaScript test runner. Time in this story's tests is a clock the test sets, never a sleep.

### References

- The acceptance text: the heading "Story 4.2" in epics.md. Its neighbours: Stories 4.3 to 4.5, 4.7, 8.1, 9.2, 9.4 and 10.1.
- FR-50, FR-54, D-1, D-11 and Appendix C's Member and Keys rows in the archived PRD (prd:529-534, prd:548, prd:766-776, prd:1307, prd:1334).
- AD-9, AD-10, AD-16, AD-17, AD-19, AD-20, AD-24, AD-27 and the conventions (spine:134, spine:142, spine:187, spine:194-198, spine:210, spine:216, spine:240, spine:258, spine:270-284).
- M1 (ux:36-41); the ground (design:137); the heading and button (design:73, design:112).
- The host's page of fact 14, read on 25 December 2026.

## Owed to later stories

- **Story 4.3.** A passkey ends in the same token. The relying-party ID is the app origin's host, `app.localhost` locally. dw:336's two refusals. The first routes with the member audience: the guard refuses them before readiness as it refuses the state, and `web/app/words.ts` has no row for `signed_out` yet, so a refused member call shows `sign_in.failed`'s words until that story brings the door back on it, as decision 13 says.
- **Story 4.4.** The OIDC library and endpoints, with this issuer (ruling 1); the rotation of the sign-in key, which its own text does not name (it speaks of the ID-token key), and the UPDATE grant for its retirement, with what an operator does about a key row that does not open, which today stops every sign-in and which the identity role cannot mend; assertion 13 if federation finds a member by issuer and subject; what a visit from another site's authorise request needs, since the cookie is `Strict`; `MayServe` for each client.
- **Story 4.5.** A member row may exist with no front door begun. Refuses sign-up until consent retention is set (dw:162), which has to come before the row is made. Adds the pseudonym's reader to `storage/member`, by `MemberID`: this story writes the field and reads it nowhere. Gives the signed-in view its first screen.
- **Story 4.6.** The CHECKs for the member's age columns, and the grant to write them.
- **Story 4.7.** `surface.ClientIP`, for the country lookup; the CHECKs for the place columns.
- **Story 5.2.** The member guard, `INSTANCE_APP_ORIGIN` and `surface.ClientIP`, three of the names its task P2 looks for. The pseudonym's reader is 4.5's, and the rest are other stories'.
- **Story 5.9.** The session screen in place of `Home.svelte`, and the microphone in the app's `Permissions-Policy`.
- **Story 6.3.** Purpose `operator_statement`; the identity role can read that sealed row (fact 10).
- **Story 8.1.** Freshness from the token's `iat`.
- **Story 8.4.** Deleting the member's row signs them out everywhere, at the next request.
- **Story 8.6.** The operator's request for a login identifier: the same lookup, after the member's code. The changeset's sentence covers it. The per-address limits are the member's and the operator's together unless that story says otherwise.
- **Story 9.3.** The lookup by host link, and assertion 13 for it.
- **Stories 9.2, 9.4 and 10.1.** The embed's cookie, the pop-up that recognises a member, the shells' bearer token.
- **Story 11.3.** The setup agent asks for the app's domain and sets the two variables.
- **The owner.** Four rulings, one changeset, one act and three tests, in the owner-queue file.

## Dev Agent Record

### Agent Model Used

claude-opus-5-6, in an unattended session on 25 December 2026.

### Debug Log References

- The mutation runs, the walk's command, its script and its output are in the session's scratch directory and are not committed. What they showed is below.

### Completion Notes List

**What exists.** A member signs in to the operator's own app with a six-digit code sent through the operator's relay, on a host of the app's own. The first sign-in makes the member's row with its pseudonym. The sign-in is a token under a sealed Ed25519 key, good for thirty days, kept in a cookie no script reads, and checked against the member's row each time. The screen is M1 with the code step, and an empty signed-in view with "Sign out". Two variables configure it, and without them nothing is mounted.

**No running instance opens sign-in yet.** `MayServe` answers from the published snapshot, and nothing can be published until Story 3.1's Group S is merged (the signed word lists; `lexicon()` is nil until then). Until that, every visitor reads "Sign-in is not open here yet."

**What the preconditions found.**

- P1: `MayServe` is at `server/app/served.go:73`, on `app.Served`. Stories 3.2, 3.4, 3.5 and 4.1 were on `main` as code when the branch was cut at 5499c19, so facts 1 and 2 are out of date. `GET /v1/theme.css` is `transport.Theme`, on the instance's own mux, and answers on the app's host. The log scan's path 7 was taken (Story 3.2), so this story's is a test of its own.
- P2: Story 3.4 was there. Stories 3.8, 5.3 and 5.4 are `ready-for-dev`. The walk and `TestAMemberSignsIn` still fill `Served` themselves, for the reason above.
- P3: the newest migration was 0008, so this one is 0009. Console routes were 25, the seam check's patterns 33 and its assertions 19. This story added four patterns to the list and no assertion.
- P4: the branch was clean at 5499c19 and both gates exited 0 on it.
- Story 3.6 reached `main` during the work and was merged in before the validation round. Its four console routes answer through `transport/surface` like the others, and the pinned list is 41 patterns.

**Where the build differs from the decisions' wording.**

- Decision 1: `INSTANCE_APP_ORIGIN` without a console is refused as `INSTANCE_CONSOLE_ORIGIN` missing.
- Decision 2: a `Limiter` takes several rules and counts them in one step, so that the hour and the day of one address cannot disagree. A full one is swept only when something in it can be out of date.
- Decision 3: the store seals and opens the key itself, since assertion 11 keeps `secret` out of `identity`. `identity/member/membertest` is a store in memory, added because no test in `transport` may import `storage`.
- Decision 5: a new request drops the challenge before it only when it gets one of its own. A refused request (busy, too many, sign-in closed) leaves the earlier code good. "Whatever comes of the new one" is read as "with a code or without".
- Decision 6: the fifteen seconds are the context each mail is given. The relay's client holds to that while it connects, and then gives each stage of the session as long again; see "Not mended".
- Decision 8: whether sign-in is open is asked before the shape of the code. An address before the `@` is a dot-atom.
- Decision 9: the signing key is kept in memory only once there is one, so a process that finds none looks again.
- Decision 11: the app refuses every cookie whose name starts with `__Host-console-`.
- Decision 12: the relay is made once, by `newRelay`, for the operator's door and the member's.
- Decision 13: an unfinished code is not sent, since it would be refused, and the screen shows the words for a wrong one. A request the network lost reads "cannot reach its instance". Once a code is spent or gone, "Send a new code" is the main button and "Sign in" is hidden. A reload at the code step goes back to the email step. After a sign-out the focus is on the sign-in screen's heading.
- Decision 14: a body that does not read is logged as `sign-in refused` with `bad_request`, like the door's own.

**Verified, on this machine.**

- On the commit before this record: gofmt, vet (with `egressplant` as well), `go test -race -count=1 -p 4 ./...` against Postgres with `INSTANCE_REQUIRE_DB=1` (42 packages), the seam, schema (24 tables, 124 columns), isolation, protocol, voice and pack checks, denyscan and the boundary gate over the tree and over the branch's commits, the forms scan over each commit, the web check and build with no difference from the committed copy, and the deploy check (migrated, ready, console served, nothing reached outside, 3 of 3 planted calls caught; the image ran with neither variable).
- The same suite without `-p 4` failed twice in one test, `TestMainPassesOnTheChain`: the gate's findings were right, and dropping its scratch database took longer than its 30 seconds while another job was busy on the same machine. Alone it takes 4 seconds, and with `-p 4` it passes.
- `lexiconcheck` run as a command still exits on the tree because the owner's lists are not signed; its tests pass, with the mail's words among the sources.

**The mutation table: every row red.** Each named test was seen green first, then red with the break made, and each file was put back byte for byte.

- All 39 rows were run at 776e87d. Row 20 is six cells, one for each figure; rows 2, 30 and 35 are each seen in two tests.
- Row 16 (a key made at every start) stayed green the first time. The test now has a second process sign in first, and it is red.
- After the merge and the mends, rows 2, 3, 9, 17, 18, 19, 22 to 29, 31, 35 and 39 were run again, since their code or tests had changed. All red. The others were not run again.
- Two rows of the session's own, at the same time: the header that names the client is not handed on (red in `TestLogScanTheMemberApp`), and a body that does not read is logged with the token (red in the same).

**The validation round.** One, with three independent agents on the cheaper model: the sign-in's logic, 3 findings; the transport, configuration and wiring, 4; the screen, 5. Twelve in all, two called outright wrong by the agents.

- Mended, 6: a refused "Send a new code" still said that a code was on its way (outright wrong); the email field was called invalid when the fault was not the address; signing out lost the focus; a body that does not read left no log line; no test held the client's header to its wiring; the log scan did not go through the guard's refusals.
- Not mended, 6, with the reason:
  - The mail's time limit (called outright wrong, low). The relay's client asks its context only while it connects. A relay that answers each stage just inside fifteen seconds can hold one of the eight places for about a minute. Closing the connection from outside was tried in `infra/mail` and taken back: with a dialler of our own the client no longer knows that an implicit-TLS session is encrypted and refuses to authenticate. The comments now say what holds, and the rest is in `deferred-work.md`.
  - A sign-up that fails in the database counts against the fifty an hour. The limit is read before the insert by decision 4.
  - The challenge that a refused request leaves good: decision 5 as read above.
  - An unfinished code is called "not right": there is no row of copy for it, and a new one is the owner's to ask for.
  - No test holds that `run` closes the member service with a mail in hand: a running instance has no open sign-in, so there is no such mail to send. In `deferred-work.md`.
  - Whether a screen reader reads "a code is on its way" the first time: in the owner's queue, with a screen reader.
- **Not re-checked by any independent agent:** the six mends. They were tested, walked and mutated by this session.

**The walk (task E3).** Chrome 159 and Firefox 149, both headless, at `http://app.localhost:8742` with the console at `http://localhost:8742`, by a scratch command with the real routes, service and store. Walked in full, and in full again after the merge and the mends, with the same output.

| Step | What was seen, in both |
|---|---|
| Before the record is served | "Sign in", "Sign-in is not open here yet." and no form |
| A bad address | "Give one email address, such as name@mail.example.", the focus on the field, the field marked invalid |
| The code step, for a new and for a known address | The same words, letter for letter; the focus on "Digit 1 of 6"; the first field `one-time-code` |
| By keyboard | A digit moves on; a letter is dropped; Backspace moves back; Tab goes on; an unfinished code is not sent and is told in words |
| Four wrong and a right one | "That code is not right. Check it and try again." four times, then signed in |
| A code pasted with words and a space round it, and one filled whole in the first field | Six digits spread, nothing sent until "Sign in" |
| Signed in | "You are signed in", the focus on it; one cookie, `__Host-member`, HttpOnly, Secure, Strict, 30 days; a script reads no cookie and no storage |
| Reloaded, and after a restart of the command | Still signed in; the console beside it unaffected |
| Signed out | The sign-in screen, no cookie, the focus on its heading |
| The member's row deleted while signed in | Signed out at the next load, the cookie cleared |
| Five wrong | "That was the fifth wrong try, so this code no longer works. Send a new one."; the fields off; the focus on "Send a new code"; the new code works from there |
| "Send a new code" | Appears after 30 seconds; the code before it is then wrong |
| "Send a new code" with the instance gone | "This page cannot reach its instance right now.", and no word of a code on its way; with it back, the new code comes |
| The sixth code in an hour | The same screen, no mail, and any code is "not right" |
| A code asked for in one browser and typed in the other | "not right"; each browser's own code signs it in |
| 320 pixels wide, and 200% zoom | No sideways scroll; every target at least 44 pixels |
| Sign-in closed again while signed in | Still signed in |
| The browser's console | No policy violation: a missing favicon, and the refusals the walk provoked |

In the headless Firefox a button did not react to Enter or Space, and neither did one on a plain page of its own; the script clicked the buttons there. Enter in a field works.

**Not verified.** No mail went through a real relay. Nothing ran on a deployed instance with an app origin, so whether Railway replaces a client's `X-Real-IP`, and whether a service takes a second domain on the plan, are open. No phone offered a code above its keyboard, no screen reader was used, and buttons by keyboard in a Firefox with a screen were not seen. The iOS, Android and voice image jobs were not run here, since nothing under them changed.

**For the owner.** The changeset to AD-9 is applied and waits for ratification. No further ruling was taken in development. What waits is in the owner-queue file.

### Code review

**Model.** claude-fable-5-1, in an unattended session on 25 December 2026, on the development's own branch and pull request (#44); `main` had not moved since the development's last merge of it.

**What was run.** The skill's three readers once, in parallel (the adversarial Blind Hunter, the Edge Case Hunter and the Acceptance Auditor), over `git diff origin/main...HEAD` and this file: the one line of `.autopilot/rounds-review`. Before any patch: gofmt, vet, and the story's own packages under the race detector against Postgres, all green. After the patches: the whole Go suite under the race detector against Postgres with `INSTANCE_REQUIRE_DB=1` (42 packages, all green), gofmt and vet, the seam, deny, boundary, protocol, schema and pack checks over the tree, deny and boundary over the pushed range, and the mutation table. Not run here: the deploy check, the voice image and the iOS and Android jobs, which nothing in the review touches and which CI runs on the pushed commit; the walk of the screens, which the review did not change; and the web build, since no web file changed.

**Findings.** Blind Hunter 11, Edge Case Hunter 6, Acceptance Auditor 1 confirmed and 7 imprecisions; 24 distinct once the two readers' limiter finding was merged. Each was read in the code before it was rated. Patched in code 2, patched in the record 3, deferred 2, dismissed 17.

- **Patched in code.**
  1. **A full limiter refused every new key** (`identity.Limiter`), so 50,000 distinct addresses, posted within a day from a few dozen internet addresses, would have stopped the mail to every address not seen in that day, with the ordinary screen and one fixed log line; decision 2 had named it as a cost. The limiter now makes room for a new key, in batches of 500, dropping the keys past the window and then the quietest, so a sweep is not run for each new key either (the Edge Case Hunter's second finding). Ruling 1 below; `TestTheLimiter` holds both halves; rows 40 to 42.
  2. **A member route checked the token before readiness** where the state asks readiness first, so a not-ready instance would have said `unavailable` on one and `not_ready` on the other. The guard asks first now, for Story 4.3's routes. Ruling 3; `TestASignedOutTokenClearsItsCookie`; row 43.
- **Patched in the record.** The record said a row of copy for an unfinished code was the owner's to ask for, and the owner-queue file had no such item: ruling 2 takes it and the queue carries it. Decision 13's "`signed_out` shows the door" has no row in `words.ts` yet and no route can answer it: noted under what is owed to 4.3. Task F2's "One new line" in `deferred-work.md` was three: corrected.
- **Deferred,** into "Owed to later stories": the signing keys are read once and kept, so a key retired or added while the process runs is seen at the next start, which is Story 4.4's rotation; and a key row that does not open stops every sign-in, and the identity role cannot mend it, which that story's retirement should answer.
- **Dismissed, with the reason.** A client-address header the proxy writes in another form puts every visitor in one bucket: decision 1's cost, and the owner's test 2 is the check on the host. An empty job holds a place as long as the last mail took, failed mails included: a real mail holds one as long, so nothing is gained over sending real mails, and the next real mail resets it. The challenge and queue bounds answer `busy` to everyone when filled: decisions 5 and 6. The per-address and per-internet-address quotas are counted before the place and challenge refusals: the order decisions 6 and 8 give. A fresh instance with no key reads the store for every junk cookie on the state route: one indexed read, ended by the first sign-in. Signing out does not revoke a copied token: decision 9's cost. The `__Host-` cookie over `http://app.localhost` has no test here: the create step tried it and the development walked it. After a successful verify with the state still signed out the screen's buttons stay disabled: the two cookies have the same attributes, so a browser that kept the challenge's keeps the member's, and a state call that fails shows "cannot reach"; not reachable. Full-width digits and an IME's composition in the code fields: `inputmode="numeric"` on the devices that have them; a nicety that would need a web rebuild, left out. Decision 5's "whatever comes of the new one": the development's reading, that a refused request leaves the earlier code good, is the safer one and is recorded. `membertest` is not read by the structural test: a test-only store with no network import. "Use another address" stays beside "Send a new code" after a spent code: both lead to a new code. The mail's trailing newline; `TestAFailedSendCounts`'s third clause living in `TestAStopWaitsForASendInHand`; a header given twice read as not one address: wording.

**The mutation table.** 66 rows run by one script, which applied each break, ran the one test, restored the file from the bytes it had read and checked the restore: the developer's 39 as 46 runs (rows 2, 15, 20 and 35 split by test, by store or by cell) and the 20 of the review's own above. Every row red, each with `--- FAIL: <its test>` in the output. Rows 40 and 57 did not compile at the first try (an unused variable, an unused import) and were rewritten and run again. `git status` showed only the review's own changes when it ended.

**Rulings.** Three, under "Rulings taken under delegation at the code review", each in the owner-queue file's decisions as items 5 to 7.

**Not re-checked by any independent agent:** the two code patches and the record's corrections. They were tested, mutated and gated by this session, and no second round was run.

### File List

**New**

- `server/cmd/instance/member.go`
- `server/cmd/instance/member_test.go`
- `server/config/app_test.go`
- `server/identity/identity.go`
- `server/identity/identity_test.go`
- `server/identity/member/member.go`
- `server/identity/member/member_test.go`
- `server/identity/member/membertest/membertest.go`
- `server/identity/member/token.go`
- `server/identity/member/token_test.go`
- `server/storage/member/member.go`
- `server/storage/member/member_test.go`
- `server/storage/schema/member_test.go`
- `server/storage/schema/sql/0010_member_sign_in.sql` (0009 until the code review merged `main`, where Story 3.8's 0009 had landed first)
- `server/transport/member/member.go`
- `server/transport/member/member_test.go`
- `server/transport/surface/surface.go`
- `server/transport/surface/surface_test.go`
- `web/app/Door.svelte`
- `web/app/Home.svelte`
- `web/app/api.ts`
- `web/app/words.ts`

**Changed**

- `README.md`
- `_bmad-output/implementation-artifacts/4-2-members-sign-in-with-an-emailed-code.md`
- `_bmad-output/implementation-artifacts/deferred-work.md`
- `_bmad-output/implementation-artifacts/owner-queue/4-2-members-sign-in-with-an-emailed-code.md`
- `_bmad-output/implementation-artifacts/sprint-status.yaml`
- `_bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md`
- `docs/decisions/CHANGESET-member-lookup-at-sign-in-2026-12-25.md`
- `docs/setup-guide.md`
- `server/cmd/instance/business_test.go`
- `server/cmd/instance/console.go`
- `server/cmd/instance/logger.go`
- `server/cmd/instance/main.go`
- `server/cmd/instance/parties.go`
- `server/cmd/instance/publish_test.go`
- `server/cmd/lexiconcheck/check_test.go`
- `server/cmd/lexiconcheck/content_test.go`
- `server/cmd/lexiconcheck/main.go`
- `server/cmd/seamcheck/assertion13_test.go`
- `server/cmd/seamcheck/layout.go`
- `server/cmd/seamcheck/main.go`
- `server/cmd/seamcheck/seamcheck_test.go`
- `server/config/config.go`
- `server/config/config_test.go`
- `server/core/core.go`
- `server/identity/doc.go`
- `server/identity/operator/operator.go`
- `server/storage/isolationgate/isolationgate.go`
- `server/storage/migrate/migrate.go`
- `server/storage/migrate/migrate_test.go`
- `server/storage/schema/pins_test.go`
- `server/storage/schema/schema_test.go`
- `server/storage/schema/version_test.go`
- `server/transport/console/console.go`
- `server/transport/console/console_test.go`
- `server/transport/console/processors.go`
- `server/transport/console/publish.go`
- `web/app/App.svelte`
- `web/app/copy.json`
- `server/transport/web/static/`: the build of `web/`, its hashed assets and three pages

### Change Log

- 25 December 2026: created by an unattended session under the owner's standing instructions of 24 December 2026, against 9e47392. Four rulings listed for the owner's read and each taken under delegation; one changeset, to AD-9, written and not applied; the owner-queue file started. Status ready-for-dev.
- 25 December 2026, development, corrections where the tree has moved since 9e47392 (the text above is left as written): Stories 3.2, 3.4, 3.5, 3.6 and 4.1 are on `main` as code (facts 1 and 2); `MayServe` is on `app.Served`, at `server/app/served.go:73`; the migration is 0009; the console had 25 routes and the seam check 33 patterns, not 12 and 19, and the list is 41 with Story 3.6's and this story's; the console's origin check in `config.go` is `surfaceOrigin`, now used for both origins; path 7 of the log scan was taken; what keeps a running instance's sign-in closed is Story 3.1's Group S, not Story 3.4.
- 25 December 2026: developed by an unattended session. The changeset to AD-9 applied, awaiting ratification. 39 mutation rows red, two more of the session's own, one validation round with 12 findings, 6 of them mended. Walked in Chrome and Firefox. Status review.
- 25 December 2026: reviewed by an unattended session on Fable 5.1. 24 findings: 2 patched in code (a full limiter makes room for a new key instead of refusing it; a member route is refused before readiness), 3 in the record, 2 deferred to Story 4.4, 17 dismissed. 66 mutation rows red, the review's 20 among them. Three rulings under delegation. Status done.
- 25 December 2026, at the code review's merge of `main` before shipping: Story 3.8 had landed with migration 0009, so this story's became 0010 (its header, pin and the version test with it; the grants and CHECKs unchanged); the web bundle was rebuilt from the merged sources and the stale assets removed by name; the console's new markets routes call the shared `surface` helpers this story moved; the seam check's pinned route count is 43.
