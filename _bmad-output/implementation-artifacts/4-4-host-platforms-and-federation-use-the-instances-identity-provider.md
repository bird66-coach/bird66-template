---
baseline_commit: 1c9638b
---

# Story 4.4: Host platforms and federation use the instance's identity provider

Status: done

<!-- Created 25 December 2026 by bmad-create-story, in an unattended session, against 1c9638b, which is `main` after Story 4.3's create step (#27). Every cite is against 1c9638b unless it names the archive, which is read at its own `main`, 855e1b3.

Read by the session itself, with one agent for the outside pages: this story's block in epics.md and Stories 4.5, 4.6, 4.8, 8.4, 8.5, 8.7, 9.3, 9.4 and 11.1; the spine's AD-4, AD-9, AD-10, AD-16 to AD-20, AD-24, AD-26 and its conventions; the tab's row and the write pattern in the UX contract; the archived PRD's FR-50, D-1, D-11, D-14 and Appendix C's Member, Host link, Configuration and Keys rows; the files of Stories 4.1 to 4.3, and the decisions of 3.2, 3.4, 3.5 and 3.8 that this one stands on; the lines of deferred-work.md that name this story; `config`, `cmd/instance`, the console's route group, the grants in their three places and the seam check; `zitadel/oidc` v3.51.6 and `go-oidc` v3.21.0 in the module cache.

Tried in a scratch export of 1c9638b:
- **The library,** with a store in memory and `go-oidc` as the platform: facts 10 to 12, its handlers called one by one, the claims it adds, a key rotation that `go-oidc` followed, and the keys answer, which holds no private part.
- **The cookies,** in headless Chromium, from one `.localhost` name to another and back: fact 8.
- **The three modules:** the build, the dependency scan and the 19 seam assertions.
- **The migration and the grants** under `go test ./storage/...`: only the eight tests of decision 8 failed. As the identity role: the sequence function twenty at once; twenty rotations at once, in a form the seam check passed; a retirement undone, put later or numbered lower, refused; the other columns and other tables refused; a link for a member who is not there refused; member and link in one statement; the same subject again refused, with no second member left.
- **The changeset's third edit,** with the schedule's, the schema gate's and the seam check's tests.
- **The 76 copy rows of decision 13** under the prepared lists, with no finding beside a planted claim that was found.
- **A clients file with a hash in it** under the secret scan, which passed it, and found a planted key beside it.

Not tried: any of the new packages as designed, the routes, the write path's fields, the screens, federation against a real provider, any real platform, Firefox and Safari, and anything on Railway.

Validation: one round, three independent agents on the cheaper model, about 400 items. One checked the quotes, cites, names and counts (about 220); one the agreement of the rulings, decisions, tests, tasks and mutation table (every row of each); one the library's source and the earlier stories' files (about 65). 28 distinct faults: 7 outright wrong, the rest gaps or imprecise. The worst: a member's yes on the continue screen could have gone to a second platform that began a sign-in meanwhile; the authorise route's refusals were not what the library gives; the ID token has three claims more than was said; an ID token would have opened userinfo; the rotation's first statement would have failed the seam check. All are answered here, and the session tried the four that turn on the library and the one on the seam check. No second round was run. **Not re-checked by any independent agent:** those fixes, among them mutation rows 38 to 45. The agents did not repeat the trials, and the prototypes are not in the tree. -->

**This file names no other business than the platforms and libraries its sources name, and not the owner** (D-15; CCR-59).

**How this file cites.** `epics:N`, `spine:N`, `prd:N`, `ux:N`, `0002:N` and `dw:N` mean what Story 3.2's file says they mean. "4.2's decision 9" is a numbered decision of Story 4.2's file. The line numbers move: read a cite by its quoted text first.

**Seven words.** A *platform* is a website that sends its members to this instance to sign in; the acceptance text calls it an OIDC client. The *provider* is the identity provider the operator already runs, to which this instance sends members to sign in: that is *federation*. The *library* is `zitadel/oidc`, which speaks for the instance to platforms. A *redirect address* is where a platform wants the member sent back. *PKCE* is a pair of values by which the site that began a sign-in proves it is the one that finishes it. A *pairwise subject* is an identifier for a member that only one platform gets. The *overlap* is the time in which both the old and the new key are accepted.

## Rulings taken under delegation — 25 December 2026

The owner's standing instructions of 24 December 2026 say that no session waits on a question. Five questions were the owner's. Each is set out under "For the owner's read" with every option's cost; here each is taken.

**Delegated ruling 1: a platform that does not send PKCE.** Options: A, it is refused, every one, with no exception; B, the operator may switch PKCE off for one platform.
- **Taken: A.** **Why:** the acceptance text and AD-17 both say that PKCE is required. B needs a change to each. Whether the two platforms the PRD names send it is not known: Circle's own page does not say, and Thinkific's could not be read. The owner-queue file holds the test.

**Delegated ruling 2: the provider names an email address that a member here already has.** Options: A, refuse, and say to sign in with a code; B, make a second account and say nothing; C, let the member join the two after a code from that address.
- **Taken: A.** **Why:** "never by email" rules out joining them silently. B leaves a person with two accounts and no way to see why. C is a way of linking that no criterion asks for.

**Delegated ruling 3: who lets a platform have the member's email address.** Options: A, the member, on the screen, each time; B, the operator, once for each platform.
- **Taken: A.** **Why:** AD-16 gives a platform "a pairwise subject and, if granted, the email" (spine:187), and only the member can grant what is theirs. B needs a new field in Appendix C.

**Delegated ruling 4: which hosts the instance may call at the provider.** Options: A, the issuer's host, and the hosts that its own discovery document names for its token and key addresses; B, the issuer's host alone.
- **Taken: A.** **Why:** large providers keep those addresses on other hosts, so B would shut them out. The issuer's document is fetched from the host the operator named, over TLS.

**Delegated ruling 5: the operator's own passkeys, sessions and address.** Options: A, leave them out and ask the owner to place them; B, build them here.
- **Taken: A.** **Why:** the record hands this story five pieces of work on the console's own door (dw:337, dw:344 to dw:347). No criterion of this story asks for any of them, and the story is already large.

## Rulings taken under delegation at the code review — 25 December 2026

The code review met five questions the skill would have put to the owner. Each is taken as the standing instructions say, with its options and their costs. Each is a patch on this story's branch, with a test.

**Review ruling 1: the provider is called before its terms are recorded.** The build read the provider's discovery document as soon as a snapshot named a provider, whether or not the served revision held a complete record for its host. Options: A, leave it: the call carries nothing of a member, and the tab can say that the provider answers before the terms are in; B, no call to the provider until its record is complete.
- **Taken: B.** **Why:** D-14 and AD-4 make a named processor of a party with a record, and the README says each "works only while the served revision holds complete terms for its host". Where the record is silent the facts of this repository say silence is not permission. **Cost:** the tab says nothing of the provider's state until its terms are published, and the hosts its document adds join the outbound list only then. The issuer's own host is on the list from the moment it is served, as decision 11 has it for a platform's.

**Review ruling 2: a provider that did not answer once.** Decision 9 has the document asked for again after a failure "at most once a minute, when somebody presses the button". The publish loop's own look waited a day after a failure, so one failure at the first serve left the tab saying "did not answer" until a member pressed. Options: A, as the text has it; B, the loop's look asks again too, at most once a minute.
- **Taken: B.** **Why:** the guide tells the operator to read that state straight after publishing, and nobody may be at the door then. **Cost:** while the provider is down the instance calls it once a minute, and the log says `provider not answering` as often.

**Review ruling 3: a return address with a query in it.** Decision 1 keeps a redirect address "byte for byte as typed", and a query is allowed in one. The library wrote the address again on the way back: the query sorted, a bare key given an `=`, a pair it could not read dropped. Options: A, refuse a query in a redirect address at the save; B, leave it; C, send the member to the address as it is registered, with the answer after it.
- **Taken: C.** **Why:** A turns away platforms whose return address has a query, and B sends the browser to an address the operator did not register. **Cost:** a platform whose registered query already holds `code`, `state` or `error` gets that name twice, its own first.

**Review ruling 4: the token, user-info and keys addresses while the instance is not ready.** Decision 4's table gives `not_ready` for authorise alone, and the build answered the other three whatever the instance's state, the keys address making the first key if none was there. Options: A, as built; B, each answers 503 while the instance is not ready, and a code is left where it is.
- **Taken: B.** **Why:** an instance that has lost its lock is not the one that serves, and must not make a key or tell a platform of a member. **Cost:** a platform that calls in that moment is told `temporarily_unavailable` and may try the same code again within its minute.

**Review ruling 5: two sign-ins at the provider begun in one browser.** The browser has one `__Host-provider` cookie. The first tab's return took the second tab's attempt out and failed, and then the second failed too. Options: A, as built: any return ends the attempt under the cookie; B, a return whose `state` is not the attempt's leaves the attempt where it is.
- **Taken: B.** **Why:** the later tab then works, and a page that sends a visitor to the return address with a made-up `state` can no longer end their sign-in. The `state` is 128 random bits, so leaving the attempt gives nobody a second guess worth having. **Cost:** none found.

Two smaller choices, taken without options because each has one sound answer: an ID token from the provider that names several audiences and no `azp` is refused (OpenID Connect Core, 3.1.3.7); and decision 14's reasons gain `library_fault`, logged as a warning when the library or the store under it falls, so that a fault of this instance's own does not read as a platform's bad request.

## For the owner's read

**Already settled by the record, so not put.**
- **RS256, one key that signs, a code that works once, and no refresh token** (spine:194-195, spine:198).
- **The secret's hash sits in the operator's repository.** Appendix C lists "client secret hash" among the configuration (prd:1330), and configuration is published there. The secret is 256 random bits made by the server, so nobody can find it from its hash.
- **The provider's own secret is a variable in the hosting,** since Appendix C lists only its issuer and client identifier (prd:1330) and secrets live "only in the operator's hosting and CI variables" (spine:216).
- **The sign-in key rotates from the console too.** AD-10 names both keys, "rotated when the console calls its rotation use case" (spine:142).
- **A member's code and passkey work beside the provider.** D-11 says the operator "may instead federate" (prd:773). Nothing in this story closes the instance's own way in.
- **The restore side of a revocation marker** is Story 8.5's. This story writes the marker's row.

**Ruling 1: no PKCE** (AC 1, AC 5).
- **Option A (recommended).** **Cost:** if Circle or Thinkific sends no PKCE, it cannot use this instance to sign members in, and Story 9.4 has no platform to stand on until that changes.
- **Option B.** **Cost:** a code stolen on its way to such a platform could be used by whoever holds that platform's secret; a changeset to AD-17 and to this story's text; a setting whose wrong use nobody sees.

**Ruling 2: an address that is taken** (AC 4, AC 5).
- **Option A (recommended).** **Cost:** a member who began with codes cannot move to the provider. The refusal tells somebody who holds that address at the operator's provider that it is a member's here. A federated member's row holds no address, so they cannot use codes, and a platform that needs an address gets none. An address that the provider has not verified, or gives only at its user-info address and not in the ID token, is not compared, and that person gets a second account.
- **Option B.** **Cost:** two accounts for one person, with two consents, two histories and two exports.
- **Option C.** **Cost:** one more flow, with its own limits and refusals, and a changeset, since the two accounts would be found to be one by the address.

**Ruling 3: the address** (AC 1).
- **Option A (recommended).** **Cost:** the member sees one more screen at each sign-in to a platform, and may say no to a platform that cannot work without an address. A platform cannot ask silently whether a member is signed in: it is told that a sign-in is needed.
- **Option B.** **Cost:** the member learns of it from the privacy notice alone; a changeset to Appendix C and the schedule.

**Ruling 4: the provider's hosts** (AC 3, AC 4).
- **Option A (recommended).** **Cost:** whoever controls the provider's own document chooses up to two more hosts the instance will call. The list is complete only once that document has been read.
- **Option B.** **Cost:** providers whose addresses sit on more than one host cannot be used.

**Ruling 5: the operator's own door** (no AC).
- **Option A (recommended).** **Cost:** until the owner places it, an operator cannot remove a lost passkey, change the configured address after enrolment, or sign out everywhere except by a restart. Anyone who can reach the console's address can go on asking for codes at the known rate.
- **Option B.** **Cost:** two or three more groups of tasks in a story that already has seven.

## What the tree holds that the acceptance text assumes

1. **The stories before this one are designed and not built.** *Corrected 25 December 2026: at 794651b, where development began, all of 3.1 to 3.8 and 4.1 to 4.3 are on `main`, and every name below was found there.* At 1c9638b Stories 3.1 to 3.8 and 4.1 to 4.3 are `ready-for-dev`. This story stands on `app.Writer.Save`, its table of fields and its refusals (3.2); the path table, the strict readers and `configuration_file` (3.5); `Served.Current()`, column grants and the loop that serves a snapshot (3.4); `core.Party`, `MayServe` and the parties in use (4.1); `storage/member`, the token, the guard, `surface`, the limiter and the door's screens (4.2); the passkey offer (4.3). **Each of those names is to be read again on the merged tree before Group A** (task P1).
2. **The tab is a placeholder** (`web/console/tabs.ts:61` at 794651b), and its words are in `web/console/copy.json:72-75`. The UX contract gives it more than this story's work: embed origins, launch-token keys and setup-agent tokens belong to Stories 9.1, 9.3 and 11.1 (ux:166).
3. **The three libraries are pinned and not in `go.mod`:** `zitadel/oidc` v3.51.6, `coreos/go-oidc` v3.21.0 and `go-jose` v4.1.5 (spine:292-295). Added in a scratch export, with `golang.org/x/oauth2` v0.36.0, they bring 18 modules in all, 15 of them indirect. The OpenTelemetry interfaces are among them, with no exporter. The build, the dependency scan and all 19 seam assertions pass (20 since Story 5.3).
4. **`host_link` and `sealed_key` stand bare** (0002:30-35, 0002:205-213). 4.2 brings two CHECKs and SELECT and INSERT for `sealed_key`. `host_link` has no CHECK, no foreign key and no grant, though AD-10 gives the identity role the host link (spine:142). Its first writer brings them (dw:246, dw:260).
5. **The schedule permits a host link by D-1 alone** (prd:1309; `server/storage/schema/sql/schedule.json`, the `host_link` table). The changeset adds D-11 (dw:242).
6. **The allow-list is written to the log and enforced nowhere.** `config` builds it once from the environment (`server/config/config.go:680-689` at 794651b) and `cmd/instance` logs it (`server/cmd/instance/main.go:271`). AD-4 has it made of "configured vendors and named processors" (spine:100), and the platforms are not in the environment. The changeset has the union (dw:162).
7. **The high-water sequence has no maker.** It is the greatest of four columns in four tables (dw:245), and the identity role may read one of them.
8. **A visit from a platform carries no sign-in cookie.** 4.2's cookies are `SameSite=Strict`, so the browser leaves them off when another site sends it here, and off the redirect that follows. Tried in Chromium: the page's own script then sends both, the one set on the redirect included.
9. **The app's guard refuses any `Authorization` header and any POST that is not JSON from the app's own origin** (4.2's decision 11). A platform's server sends a form, no origin and often that header.
10. **The library does less than the acceptance text.** Tried against v3.51.6: a platform with a secret that sends no PKCE gets its tokens; the `plain` method is taken; `response_mode` `fragment` and `form_post`, `prompt=none` and a request without the `openid` scope are taken. Its own discovery document names addresses this instance does not serve, and `public` subjects. It logs through Go's default logger: the client identifier, the redirect address and `state` were in 81 lines of the trial. It does refuse another address, a trailing slash and an added query, each with a line of plain text and no redirect; of two redirect addresses in one query it takes the last. Its token handler also serves other grants, and its user-info handler takes an ID token in place of an access token when the store does not refuse it.
11. **A code is used once only if the store sees to it.** With a store that reads the code and leaves it, nine of forty exchanges sent at once each got tokens. With one that takes the code out as it reads it, one did.
12. **The ID token can lose its subject.** When the store's `SetUserinfoFromRequest` leaves `Subject` empty, the library writes that over the subject it had. The token then has no `sub`, and `go-oidc` takes it without complaint.

## Story

As an operator,
I want my host platform to be able to sign members in through my instance, and to federate my instance to an identity provider I already run,
So that members of a platform with custom SSO sign in once, and I can use my own provider if I have one.

## Acceptance Criteria

Word for word from epics.md, numbered here.

1. **Given** the Sign-in and hosts tab
   **When** the operator registers an OIDC client (client identifier, client secret shown once and stored hashed, exact redirect URIs, display name)
   **Then** the provider enforces exact redirect-URI match and PKCE, issues a pairwise subject per client, and signs RS256 ID tokens with one active key (FR-50; D-11; AD-17)
2. **And** the ID-token key rotates from the console with an overlap window, and a retirement writes a revocation marker (AD-20, AD-26)
3. **And** each registered client is a named processor, needs a complete processor terms record before it signs a member in, and is added to the outbound allow-list (D-14; AD-4)
4. **And** the operator can federate to an external provider they own; accounts link by issuer and subject, never by email (D-11; AD-17)
5. **And** tests cover a wrong redirect URI, a missing PKCE verifier, a replayed code and an email-matching federation attempt, each refused

**How each is read here.**
- **AC 1.** The server makes the client identifier and the secret; the operator types the name and the addresses. "The provider" there is the instance's own. A registration takes effect when its snapshot is served, as every other setting does.
- **AC 2.** "A revocation marker" is the row's retirement date and its sequence number. The file on the volume that carries it past a restore is Story 8.5's (epics:1624-1638).
- **AC 3.** A platform with several redirect hosts needs a record that covers each. The same is asked of the provider, whose record is for the issuer's host.
- **AC 4.** "They own" is the operator's to know. The instance checks the issuer and not who runs it.
- **AC 5.** Each through the real routes of the instance.

## The design, as this story leaves it

```text
docs/decisions/CHANGESET-outbound-list-and-federated-link-2026-12-25.md   APPLIED at A0
server/core/                        two kinds, two paths, the pairwise subject
server/config/config.go             gains OutboundHosts and INSTANCE_FEDERATION_CLIENT_SECRET
server/identity/
  provider/                         NEW: the library, its store in memory, the discovery document
  federation/                       NEW: go-oidc, and the one HTTP client under identity
  member/                           gains signing in by host identity; both keys' rotation
server/storage/
  member/                           the host link; rotation and retirement of a sealed key
  schema/sql/<next>_identity_provider.sql   NEW
  migrate/migrate.go                four grants; the same in isolationgate and in migrate_test
server/app/                         two fields; a client's secret in the save's answer
server/transport/
  member/                           twelve routes, five of them with a new audience, platform
  console/                          four routes
server/cmd/instance/                wiring, the union, the parties in use, the log
server/cmd/seamcheck/               assertion 13 takes the host identity; sixteen patterns
web/app/                            Continue.svelte, Return.svelte, Door.svelte, App.svelte, copy.json
web/console/                        SignInAndHosts.svelte, tabs.ts, api.ts, copy.json
docs/setup-guide.md, README.md      the variable; one section
```

### Decisions

1. **Two fields of the one write path, two files.** Both kinds are `Operator` true under `ScopeOperator`, in `configuration_file`, with 3.5's strict readers.
   - **`oidc_clients`** → `configuration/oidc-clients.json`: `{"clients": [ … ]}`, each `client_id`, `display_name`, `secret_sha256`, `redirect_uris`, sorted by `client_id`; no client, no file. One save holds one platform, and one of four acts: add, change its name and addresses, make a new secret, remove. A file with a client in it passes the secret scan of the operator's repository (tried with a hash in it).
   - **`federation`** → `configuration/federation.json`: `{"issuer", "client_id"}`, or no file.
   - **The bounds:** 20 platforms; a name of 1 to 80 characters with a letter or a digit; 1 to 10 addresses of at most 512 bytes; an issuer of at most 512; a client identifier at the provider of 1 to 255 printable characters with no space.
   - **A redirect address** is an absolute `https` address with a host name of at least two labels, no user part, no `#`, no `*` and no space, kept byte for byte as typed. `http` is taken for `localhost` and names under `.localhost`, and only when the app's own origin is `http`. The issuer has the same rule and no query. The reasons: `not_an_address`, `supplier_host` (equal to or under a supplier's domain), `own_host` (the app's or the console's), `no_addresses`, `duplicate_address`, `too_many_addresses`, `too_many_platforms`.
   - The key shapes read the name and the addresses. As for 4.1's records, nothing here is held to the lexicon: a platform's name is its own.
   - **Rejected: the operator choosing the client identifier.** The subject is made from it, so two uses of one name would give two platforms the same subject.
   - **Cost:** seven reason words. A leaked secret stops working only when the new one is published and has passed. Alone it opens nothing: a code and its PKCE value are needed too.

2. **The secret.** `crypto/rand` gives 32 bytes, shown as 43 characters. The file holds the SHA-256 of those characters. The save's answer carries the secret once, in a field no other answer has, with `Cache-Control: no-store`. No log line, error or revision record holds it. It is compared by hash, in constant time.
   - **Rejected: a slow hash.** That is for secrets a person chose.
   - **Cost:** an answer lost on the way means making another. One hash for each platform means a short break while the operator pastes a new secret there.

3. **`identity/provider` holds the library.** It gives `transport/member` five handlers and nothing else, so the library's other endpoints (introspection, revocation, end of session, device, health) have no route. The issuer is the app's origin (spine:210). CORS is off, and its encryption key is 32 random bytes made at start. Its option for a logger does nothing in this version: decision 14 silences it.
   - **Each handler is called by itself** (`op.Authorize`, `op.CodeExchange`, `op.Userinfo`, `op.Keys`), with the issuer put in the request's context by `op.ContextWithIssuer`: the library's own router does that, and without it the ID token has no `iss` (tried). `op.CodeExchange` and not `op.Exchange`, which also answers other grants; a `grant_type` other than `authorization_code` is refused before it.
   - **Its store** is in memory: at most 10,000 requests for ten minutes, codes for one minute, access tokens for five (AD-24; spine:240). Clients come from the served snapshot at each question, through a function that `cmd/instance` hands in. A token identifier it does not know, the empty one included, is refused. **A code is taken out as it is read,** under the lock (fact 11).
   - **The discovery document is this story's own,** static: the five addresses, `code`, `query`, `pairwise`, `RS256`, `S256`, the scopes `openid` and `email`, and the two ways to send the secret, `client_secret_basic` and `client_secret_post`.
   - **Rejected: a provider written here.** The spine pins the library.
   - **Cost:** 18 modules (fact 3). A restart forgets sign-ins in hand. A code presented with a wrong secret or a wrong PKCE value is spent, and the platform must send the member again.

4. **The five routes for platforms,** on the app's host, with the new audience `platform`: host check, no cookie read, no `Origin` asked, `Authorization` allowed, a form of at most 4 KiB on the one POST.

   | Pattern | What it does |
   |---|---|
   | `GET /.well-known/openid-configuration` | decision 3's document |
   | `GET /oidc/keys` | the public half of every live ID-token key |
   | `GET /oidc/authorize` | the table below |
   | `POST /oidc/token` | a code for an ID token and an access token |
   | `GET /oidc/userinfo` | the claims of decision 6, for an access token |

   `GET /oidc/authorize`:

   | Outcome | Answer |
   |---|---|
   | The instance is not ready | 503 `not_ready` |
   | More than 100 an hour from one IP address | 429 `too_many_requests` |
   | A query over 4 KiB, `client_id` or `redirect_uri` missing or given twice, a platform not served, or an address not byte for byte one of its own | 302 to `/continue`, the cookie of decision 5 cleared; nothing goes to the address given |
   | No `code_challenge`, one that is not 43 characters of its alphabet, or a method other than `S256` | back to the platform: `invalid_request` |
   | `response_mode` other than `query`; no `openid` scope; another `response_type`; a request object | back to the platform: the error OpenID Connect names |
   | `prompt=none` | back to the platform: `login_required` |
   | A record that is not complete, or 10,000 requests live | back to the platform: `temporarily_unavailable` |
   | Otherwise | 302 to `/continue`, with the cookie |

   - **The third row is this story's own check,** made before the library is called. The library would show the member a line of plain text and give no reason to log. It then compares the address a second time.
   - **The other checks the library lacks stand in the store's `CreateAuthRequest`,** which runs after the library has held the address to the client's list, and can answer with an error that goes back to the platform.
   - **The token endpoint** asks again: the client served, the record complete, the member's row there. A no is `invalid_grant`. It has no limit by IP address: a platform calls from one address for all its members.
   - **`max_age` and `prompt=login`** are kept: decision 5 asks for a sign-in younger than the one, or later than the request.
   - **Rejected: the POST form of authorise and userinfo,** which the standard also has. Neither platform's page asks for it.
   - **Cost:** a platform that uses either gets 405. A class behind one address starts at most 100 an hour. The first two rows show the member a bare line of JSON.

5. **The continue screen.** `GET /continue` is the app's page. The library is told to send the browser there.
   - **Bound to the browser.** The authorise route makes 128 random bits, sets them as `__Host-continue` (`HttpOnly`, `Secure`, `SameSite=Strict`, ten minutes) and files the request under them. Nothing is in the address. The page's script asks for the request, and that call carries the cookie (fact 8).

   | Pattern | Audience | Answer |
   |---|---|---|
   | `GET /v1/continue` | door | `{"waiting": false}`, or `request`, a second random value for this one request, with the platform's name, whether it may serve, whether the caller is signed in, whether they must sign in again, whether it asks for the address and whether there is one |
   | `POST /v1/continue`, `{"request": …, "share_email": …}` | member | 200 `{"location": …}`; 400 `continue_gone`; 403 `sign_in_again`; 409 `platform_closed`; 503 `not_ready` or `unavailable` |
   | `POST /v1/continue/cancel`, `{"request": …}` | door | 200 `{"location": …}` with `access_denied`; 400 `continue_gone` |

   - **The press names what the screen showed.** Another platform can begin a sign-in in another tab and replace the cookie while the first screen is open. A `request` that is not the one filed under the cookie is `continue_gone`, so a yes to one platform is never given to another.
   - Both POSTs ask again whether the platform is served and the address is still one of its own. If not, the request is dropped and the answer is `continue_gone`: no code goes to an address the operator has withdrawn.
   - Each POST takes the request out, so a second press finds none. The page goes to `location` with `location.assign`: the code is in that address, under PKCE, as AD-17 allows (spine:198). `form-action 'none'` stays.
   - `share_email` true with no address, or for a platform that did not ask, is 400 `bad_request`.
   - **Rejected: `SameSite=Lax` for the sign-in cookie.** Every link from another site would then carry it.
   - **Cost:** no silent sign-in, and one press each time. Two platforms begun in two tabs of one browser: the later one wins, and the earlier screen says there is nothing to finish.

6. **What a platform is told.** The ID token: `iss`, `sub`, `aud`, `exp` five minutes on, `iat`, `auth_time` (the token's own `iat` from 4.2), `nonce`, `at_hash`, and, if the member shared it, `email` with `email_verified` true. The library adds `azp`, `client_id` and `c_hash` by itself, and the store cannot stop it (tried): the first two repeat the client identifier, the third is a hash of the code. Userinfo: `sub` and the same two. No name: the instance has none.
   - **The subject** is `base64url(SHA-256("pairwise-subject/1" ‖ 0x00 ‖ client_id ‖ 0x00 ‖ member_id))`, 43 characters, a function in `core`. A member identifier is 128 random bits and goes to no platform, so nobody can work back from the subject or match two platforms' subjects.
   - **Rejected: a key in the hash.** The instance secret rotates, and every member would then be a stranger to every platform; Appendix C has no key for it.
   - **Rejected: the pseudonym,** which is the export's.
   - **Cost:** a platform removed and added again gets a new client identifier and so new subjects. Its members look new to it. The remove button says so. Whoever holds the database can work out every subject.

7. **The keys.** `sealed_key`, purpose `id_token`: RSA of 2,048 bits, in PKCS #8, sealed as 4.2 seals its seed. Made at the first need while a platform is served.
   - **Live** means `retired_at` is empty or still to come. The newest live key signs; every live key verifies and is in the keys answer. The rows are in memory, and are read again after a rotation.
   - **"Make a new key",** in one transaction: `SELECT next_revocation_seq() FROM sealed_key WHERE purpose = $1 LIMIT 1` first, whose lock puts two presses in a row; a 409 `rotation_in_hand` if an old key is still live; the new row; and on the old one `retired_at`, now and the overlap, with the number. The overlap is 24 hours for the ID-token key and 30 days, the longest a token lives, for the sign-in key.
   - **"Stop accepting the old key now"** moves `retired_at` to now, with a new number. For a key that has leaked, press both.
   - **`next_revocation_seq()`** is one more than the greatest of dw:245's four columns, under an advisory lock whose key joins `storage/lifetime`'s list. It runs as its owner, only under READ COMMITTED, and hands back a number and nothing else. Tried: twenty at once gave twenty numbers, one after another, above a planted tombstone's; and of twenty rotations at once one was made and nineteen were told that one is in hand.
   - **A guard on the table** refuses a retirement undone, put later, or given a lower number: the identity role's grant alone would allow it (seen, then refused, in the trial).
   - **Rejected: signing with the new key only after a day.** The standard has the reader fetch the keys again when it meets a key it does not know, and `go-oidc` did.
   - **Cost:** a platform that keeps the keys and does not fetch them again refuses sign-ins until it does. Retiring the old sign-in key at once signs out everybody who signed in before the new one.

8. **The migration and the grants.** The next free number. `host_link_host_issuer_bound`: printable ASCII with no space, 1 to 512 bytes. `host_link_host_member_id_bound`: 1 to 255 bytes. `host_link_member_id_fkey` to `member (member_id)`, with no `ON DELETE`. `sealed_key_retirement_whole`: the date and the number are both there or both empty. The function and the guard of decision 7. For the identity role: SELECT and INSERT on `host_link`; UPDATE of `retired_at` and `retirement_seq` alone on `sealed_key`; EXECUTE on the function. In the three places, as 4.2 did.
   - **Cost:** Story 8.4 deletes a member's host links before the member. Eight tests change with the migration and the grants (tried): three of `storage/schema`, two of `storage/migrate`, three of `storage/isolationgate`.

9. **`identity/federation`.** `go-oidc` and `oauth2`, with PKCE, `state` and `nonce`, the scopes `openid email`, and a secret when the variable is set.
   - **Its HTTP client** refuses any host but the issuer's and those of ruling 4, follows no redirect, uses no proxy, reads at most 1 MiB and gives up after ten seconds. A host from the document is held to decision 1's rule for the issuer, its exception for local names included, and may not be a supplier's. The document's own `issuer` must equal the configured one exactly.
   - **The document** is read when a snapshot with a provider is served, then each day, and after a failure at most once a minute, when somebody presses the button. Until it is read only this way in is shut.
   - **`INSTANCE_FEDERATION_CLIENT_SECRET`,** optional, 1 to 1,024 printable characters, kept as the mail password is. Unset, the instance proves itself by PKCE alone.
   - **Begin: `POST /v1/sign-in/provider/begin`, `{}`,** door audience. 503 `not_ready`; 429 past 100 an hour from one IP address; 409 `provider_closed` when no provider is served or its record is incomplete; 503 `provider_unavailable`; 503 `busy` at 10,000 live; else 200 `{"location": …}` and the cookie `__Host-provider`, under which state, nonce and PKCE value are kept for ten minutes. When the request under `__Host-continue` asks for a new sign-in (decision 4), the provider is sent `prompt=login`, so that it does not answer from an old one.
   - **The return: `GET /sign-in/return`** is the app's page. Its script takes `code` and `state` out of the address with `history.replaceState` before it does anything else, and posts them. This is 3.4's decision 1, for a member. An address with no `code`, which is how a provider says that the person cancelled, posts nothing and shows `provider.refused` with the door.
   - **Finish: `POST /v1/sign-in/provider/finish`, `{"code", "state"}`,** door audience:

     | Outcome | Answer |
     |---|---|
     | The instance is not ready | 503 `not_ready` |
     | No live attempt under the cookie, or another `state`; the provider refuses the code; the ID token's signature, issuer, audience, expiry or `nonce` is wrong; a subject that is empty or over 255 bytes | 400 `provider_refused` |
     | The provider's record is incomplete, or its issuer is no longer the one served | 409 `provider_closed` |
     | The provider does not answer | 503 `provider_unavailable` |
     | Nobody linked, and the verified address is a member's | 409 `provider_taken` |
     | Nobody linked, and 4.2's sign-up limit is reached | 429 `too_many_requests` |
     | The database fails | 503 `unavailable` |
     | Right | 200 `{"status": "signed_in"}` and 4.2's cookie |

   - The attempt is taken out as it is read. The claims are read from the ID token alone. The provider's tokens are then dropped: none is stored.
   - **Cost:** a provider whose document names an address on a private network is called there. It is the operator's own.

10. **Linking.** `type HostIdentity struct{ Issuer, Subject string }` in `storage/member`. `ByHostIdentity(ctx, HostIdentity) (MemberID, error)`, and `CreateLinked(ctx, MemberID, HostIdentity, Pseudonym, time.Time) error`, one statement that writes the member and the link together, so that a lost race leaves no member with no link (tried). After a lost race the service asks again and uses the member who is there.
    - **The order:** the link; if none, the address, only when the provider says `email_verified` true, tidied and lower-cased by the function 4.2's code door uses and of its shape; if a member has it, `provider_taken`. **The address is then forgotten:** the new row's `login_identifier` is empty. Stored, it would let an emailed code open the account, which is linking by email from the other side.
    - **Assertion 13 re-keyed** as 4.2's decision 3 left room for: in `storage/member` alone, a function with a parameter whose type is named `HostIdentity` passes when every statement in it names `host_link` and no other member-linked table. AD-9's text needs no edit: 4.2's changeset has this case.
    - **Rejected: comparing an address the provider has not verified.** Anybody could then learn who is a member.
    - **Cost:** a new issuer, or a provider that renumbers its people, makes everyone a new member. The tab says so for the issuer.

11. **Named processors, and the list.**
    - **A platform's parties** are `oidc_client` at each different host of its redirect addresses. It may serve when `MayServe` says yes for every one. **The provider's** is `identity_provider` at the issuer's host. A record for a parent host covers the hosts under it (4.1's decision 2).
    - **The name.** `Served` gains `TermsName(core.Party) string`, the `Name` in the served record that answers for a party, or nothing. 4.1's `MayServe` gives no name, and the door needs the provider's.
    - **Parties in use** gains both, from the served snapshot **and** from the head draft, so that the operator can record the terms in the draft that registers the platform, and publish once.
    - **The union:** `config.OutboundHosts(base, registered []string) ([]string, error)` joins, sorts, drops repeats and refuses a supplier's domain. `cmd/instance` calls it at start, each time another snapshot is served, and when the provider's document has been read, and logs the list as today. The federation client asks that list before each call.
    - **Cost:** a platform's host is on the list though the instance never calls it. The acceptance text asks for it, and the operator reads there whom their members' data can reach.

12. **The console's routes.** `GET` and `POST /v1/console/hosts`, and `POST /v1/console/keys/rotate` and `/retire`, body `{"key": "id_token"}` or `sign_in_token`. All for a signed-in operator, all through `g.guard(`.
    - **The read:** the platforms and the provider of the draft, each with its hosts and what their records lack; which of them is served; the four addresses to paste and the provider's return address; whether the secret variable is set, never its value; the state of the provider's document and the hosts it added; for each key its date and, in an overlap, the old one's end.
    - With no app origin the read answers `app_origin` empty, and the tab shows one sentence and no form.
    - The keys are not part of a snapshot: a rotation takes effect at once, with no draft. Rotate answers 200, 409 `no_key` before the first key is made, or 409 `rotation_in_hand`; retire answers 200, or 409 `nothing_to_retire` when no old key is live, so that the only key is never taken away. Both answer 409 `no_app_origin` without one, and 503 `unavailable`. The page shows each button only when it can work; an answer that comes all the same shows the console's general failure line.
    - **Cost:** two kinds of button in one tab. The words beside each say when it takes effect.

13. **The screens.**
    - **`Continue.svelte`.** Not signed in: `continue.heading`, `continue.first` and the door. Signed in: what the platform receives, and the buttons. With an address asked for and there, "Continue and share my email address" and "Continue without sharing it" have equal weight. "Cancel" is always there. The heading takes the focus.
    - **The door** gains "Continue with {provider}" when the state's new `provider` holds a name: the name in the served record of terms. Without a complete record there is no button. When email is closed and the provider is open, `provider.email_closed` stands in for `sign_in.closed` or `passkey.email_closed`.
    - **After any sign-in** the page asks `GET /v1/continue`. 4.3's passkey offer comes first, after a sign-in by the provider too: it is the only other way in such a member can have. For them `passkey.kept_no_email` stands in for `passkey.kept`.
    - **The app's copy,** each a row of `web/app/copy.json`:

      | Key | Words |
      |---|---|
      | `continue.heading` | Sign in to {platform} |
      | `continue.receives` | {platform} gets an identifier for you that no other site gets. |
      | `continue.asks_email` | It also asks for your email address. |
      | `continue.no_email` | It also asks for an email address. Your account here has none, so none is shared. |
      | `continue.first` | Sign in here first. Then you go back to {platform}. |
      | `continue.again` | {platform} asks you to sign in once more. |
      | `continue.go` | Continue |
      | `continue.go_email` | Continue and share my email address |
      | `continue.go_without` | Continue without sharing it |
      | `continue.cancel` | Cancel |
      | `continue.none` | There is no sign-in to finish here. Go back to the site you came from and try again. |
      | `continue.closed` | {platform} cannot sign you in from here right now. |
      | `provider.go` | Continue with {provider} |
      | `provider.returning` | Finishing your sign-in. |
      | `provider.refused` | That sign-in did not work. Try again, or choose another way to sign in. |
      | `provider.taken` | An account here already uses that email address. Sign in with a code sent to it. |
      | `provider.unavailable` | {provider} does not answer right now. Try again later, or choose another way to sign in. |
      | `provider.email_closed` | Sign-in by email is not open here right now. You can use {provider}. |
      | `passkey.kept_no_email` | This device or your password manager keeps it, under this app’s address. |
    - **`SignInAndHosts.svelte`:** three groups: platforms, the provider, the keys. Stories 9.1, 9.3 and 11.1 add theirs. A secret is shown in a box with a copy button until the page is left; it is in no other state of the page. The rows, each with `console.` before its key:

      | Key | Words |
      |---|---|
      | `hosts.no_app` | Set INSTANCE_APP_ORIGIN first. Without the app’s address nobody can sign in from here. |
      | `hosts.platforms` | Platforms that sign members in through this instance |
      | `hosts.platforms_intro` | A platform here can send its members to your app to sign in. It works once the draft is published and passes, and the platform’s terms are recorded. |
      | `hosts.pkce` | The platform must send PKCE with S256. One that does not is refused. |
      | `hosts.name` | Name members will see |
      | `hosts.addresses` | Return addresses |
      | `hosts.addresses_help` | One on each line, exactly as the platform gives it. A difference of one character is refused. |
      | `hosts.add` | save draft and make a secret |
      | `hosts.save` | save draft |
      | `hosts.new_secret` | save draft with a new secret |
      | `hosts.new_secret_help` | The old secret works until the draft is published and passes, and then stops. |
      | `hosts.remove` | remove this platform |
      | `hosts.removed` | This platform is gone from your draft. Once the draft is published, its members cannot sign in through here. |
      | `hosts.secret` | Copy this secret now. It is shown once, and this instance keeps only its hash. |
      | `hosts.client_id` | Client identifier |
      | `hosts.client_secret` | Client secret |
      | `hosts.paste` | Give the platform these addresses |
      | `hosts.paste_discovery` | Discovery |
      | `hosts.paste_authorize` | Authorization |
      | `hosts.paste_token` | Token |
      | `hosts.paste_userinfo` | User information |
      | `hosts.terms_missing` | No complete terms are recorded and published for {host}, so this platform cannot sign members in. Record them under Vendors and processors. |
      | `hosts.provider_terms_missing` | No complete terms are recorded and published for {host}, so nobody can sign in with this provider. Record them under Vendors and processors. |
      | `hosts.terms_complete` | Its terms are recorded. |
      | `hosts.none` | No platform is registered. |
      | `hosts.provider` | Your own identity provider |
      | `hosts.provider_intro` | Members can also sign in with a provider you already run. An account is matched by the provider’s own identifier for the person, and never by email address. |
      | `hosts.issuer` | Issuer |
      | `hosts.issuer_help` | The provider’s address, exactly as its discovery document gives it. |
      | `hosts.provider_client` | Client identifier at the provider |
      | `hosts.provider_secret_set` | INSTANCE_FEDERATION_CLIENT_SECRET is set. |
      | `hosts.provider_secret_unset` | INSTANCE_FEDERATION_CLIENT_SECRET is not set. The provider is asked with PKCE alone. |
      | `hosts.provider_return` | Return address to register at the provider |
      | `hosts.provider_remove` | remove this provider |
      | `hosts.provider_removed` | Once the draft is published, members who have only this way to sign in cannot come back, unless they have added a passkey. |
      | `hosts.provider_moved` | A new issuer is a new provider. Members who signed in through the old one get a new account. |
      | `hosts.provider_state_ok` | The provider answered. This instance also calls {hosts}. |
      | `hosts.provider_state_down` | The provider did not answer. |
      | `hosts.keys` | Signing keys |
      | `hosts.keys_id_token` | The key that signs what platforms receive |
      | `hosts.keys_sign_in` | The key that keeps members signed in |
      | `hosts.key_since` | In use since {date}. |
      | `hosts.key_until` | The key before it is still accepted until {date}. |
      | `hosts.rotate` | Make a new key |
      | `hosts.rotate_id_token_help` | The old key is accepted for one more day, so platforms have time to read the new one. |
      | `hosts.rotate_sign_in_help` | The old key is accepted for thirty more days, so nobody is signed out. |
      | `hosts.retire` | Stop accepting the old key now |
      | `hosts.retire_id_token_help` | Do this if the old key may have been seen by somebody. |
      | `hosts.retire_sign_in_help` | Every member who signed in before the new key was made is signed out. |
      | `hosts.reason.not_an_address` | Give an address that starts with https:// and has no # in it. |
      | `hosts.reason.supplier_host` | That address belongs to the scaffold’s supplier and cannot be used here. |
      | `hosts.reason.own_host` | That address is this instance’s own. |
      | `hosts.reason.no_addresses` | Give at least one return address. |
      | `hosts.reason.duplicate_address` | This address is given twice. |
      | `hosts.reason.too_many_platforms` | There is no room for another platform. Remove one you no longer use. |
      | `hosts.reason.too_many_addresses` | A platform can have at most ten return addresses. |
      | `hosts.reason.rotation_in_hand` | The key before this one is still accepted. Wait until it ends, or stop accepting it now. |
    - **Which words for which answer.** On the continue screen: `continue_gone`, and nothing waiting when the page is opened at `/continue`, show `continue.none`; `platform_closed`, `continue.closed`; `sign_in_again`, `continue.again` and the door. At the door and at the return: `provider_refused`, `provider_taken` and `provider_unavailable` have their rows; `provider_closed` shows `provider.refused`. The rest are 4.2's.
    - **Cost:** a member meets three screens on a first visit from a platform: the door, the passkey offer, the question.

14. **The log.** New fixed messages: `platform sign-in completed`; `platform sign-in refused` and `provider sign-in refused`, with a reason: the answer's code, or for the authorise route one of `unknown_platform`, `redirect_uri`, `no_pkce`, `bad_request`, `prompt_none`, `no_record`, `busy`; `provider not answering`; `identity key created`; `signing key rotated` and `signing key retired`, with the purpose; `outbound hosts`, with the list as `main.go:224` writes it. None holds a member, a subject, an address, a code, a `state`, a secret or a redirect address.
    - **`slog.SetDefault` gets a logger that discards, before `redirectStandardLog` runs.** The library writes to the default one (fact 10); setting it also turns the standard logger, which `redirectStandardLog` then sets back.
    - **Cost:** an operator who mistyped an address sees the reason `redirect_uri` and not which address came.

### The tests

| Where | Test | Holds |
|---|---|---|
| `core` | 3.5's registry and path tests | gain the two kinds and paths; each strict reader refuses an unknown key, a missing one, a bound passed, unsorted clients |
| `core` | `TestThePairwiseSubject` | a fixed example; another client or another member changes it; the parts cannot run into each other; 43 characters |
| `config` | `TestOutboundHosts` | joined, sorted, no repeats; a planted supplier's domain and a host under it refused |
| `config` | `TestTheFederationSecret` | unset, taken, a control character and 1,025 characters refused; no error holds it |
| `app` | `TestAPlatformIsSaved` | the four acts; the secret is in the answer to add and to a new secret, and in no other; the file holds its hash; the client identifier stays through a change and a new secret; each reason of decision 1 at its bound |
| `app` | `TestTheProviderIsSaved` | set, changed, removed; the issuer's rule |
| `storage/member` | `TestTheHostLink` | as the identity role: member and link made together; a repeat leaves no member; a lookup finds its own and no other issuer's; a member who is not there, an empty subject and one of 256 bytes, a space in the issuer and one of 513 bytes refused; the member's row does not go before its links |
| `storage/member` | `TestAKeyIsRetired` | rotation and retirement with rising numbers above a planted tombstone's; twenty keys retired at once, each writing its number, no number twice; twenty rotations at once make one key; a rotation in an overlap refused; a date without a number refused; the only key not retired; a retirement undone, put later or numbered lower refused; no other column can be updated; REPEATABLE READ refused |
| `storage/schema`, `migrate`, `isolationgate` | their pin, version, shape and grants' tests | decision 8 |
| `identity/provider` | `TestThePlatformsRequestIsHeld` | every row of decision 4's authorise table, with its reason; among the addresses a trailing slash, an added query, another case, and two in one query |
| `identity/provider` | `TestACodeWorksOnce` | used again; forty at once give one; a missing and a wrong verifier, another platform's secret and a wrong redirect address are refused, and each spends the code; the secret in the header and in the form both work; the member's row gone, `invalid_grant`; another `grant_type` never reaches the library |
| `identity/provider` | `TestEachThingExpires` | a request at ten minutes, a code at one, an access token at five |
| `identity/provider` | `TestUserinfo` | the address only when shared; an ID token, an unknown token and one of a member who is gone are refused |
| `identity/provider` | `TestTheIDToken` | read by `go-oidc`: each claim of decision 6, the library's three, and no other; **`iss` and `sub` compared by value**; RS256 with a key of 2,048 bits; one key signs; the address only when shared; the same member at two platforms has two subjects |
| `identity/provider` | `TestTheKeysOverlap` | after a rotation the new key signs and both are listed; at 24 hours the old one is gone; retired now, gone at once; no private part in the answer |
| `identity/provider` | `TestTheDiscoveryDocument` | its bytes; each address in it is a mounted route, and `go-oidc` reads it |
| `identity/provider` | `TestThereIsRoomForSoMany` | 10,000 requests; the next is refused until one expires |
| `identity/member` | `TestTheSignInKeyRotates` | an old token passes for 30 days after a rotation and not once the old key is retired; a new one is signed by the new key |
| `identity/federation` | `TestTheProviderIsHeld` | against the library itself as the provider: PKCE, `state` and `nonce` each wrong; another issuer, audience, key and an expired token; `none` and HS256; each refused; `prompt=login` is sent when a waiting request asks for a new sign-in, and not otherwise |
| `identity/federation` | `TestItCallsOnlyItsHosts` | the issuer's own host when the outbound list does not hold it, a third host, a redirect to an allowed host, a supplier's host in the document, an address in numbers, `http`, 1 MiB and one byte, and a proxy variable: none is followed |
| `identity/federation` | `TestTheDocumentIsReadAgain` | after a day; after a failure at most once a minute; a provider that hangs is given up after ten seconds |
| `identity/member` | `TestAnAccountIsNeverLinkedByEmail` | a verified address a member has, in small letters and in capitals: `provider_taken`, no row, no link; the same address not verified: a new member, and the lookup by address never asked; a new member's row holds no address; the same address at the code door then makes no way into that account; a lost race uses the member who is there |
| `transport/member` | `TestTheContinueRoutes`, `TestTheProviderRoutes` | each row of decisions 5 and 9: status, code, cookies and their attributes; a second press finds nothing; a press that names the first platform after a second has begun is `continue_gone` and gives nobody anything; so is one after the address, or the platform, has left the served snapshot; each audience |
| `transport/member` | `TestThePlatformAudience` | a form with `Authorization` and no origin is taken on its five routes and on no other; a member's cookie changes nothing there; 4 KiB |
| `transport/member` | 4.2's guard and token tests, over the longer list | |
| `transport/console` | the guard's tests over the longer list; `TestTheHostsRoutes` | the read never holds the secret variable's value; a save's answer has `no-store`; each answer of rotate and retire |
| `cmd/seamcheck` | `TestTheRouteListIsPinned`; `TestAMemberIsFoundByHostIdentityInOnePlace` | sixteen patterns; the typed parameter taken in `storage/member`, and refused as a `string`, with a second member-linked table, and elsewhere |
| `cmd/instance` | `TestAPlatformSignsAMemberIn` | the whole path with the instance's own wiring and a database: register, record the terms, serve; a test platform built on `go-oidc` and `oauth2`; signed in by code, continue, tokens, userinfo; then three of AC 5's refusals through the routes: a wrong redirect address, a missing verifier, a code used again |
| `cmd/instance` | `TestAPlatformNeedsItsRecord` | no record; of two hosts the first alone recorded, then the second alone; the record withdrawn before the member continues, and after that but before the token: each refused; complete: signed in |
| `cmd/instance` | `TestTheProviderSignsAMemberIn` | a second instance's provider as the operator's: first time, second time with the same member, its record withdrawn, the provider down, and codes still working; and AC 5's fourth refusal through the routes: a member who came by code, and the provider naming their verified address |
| `cmd/instance` | `TestTheOutboundListFollowsTheServedSnapshot` | at start, after a switch that adds and one that removes, and after the document is read |
| `cmd/instance` | `TestThePartiesInUse` (4.1's) | gains both roles, from the draft and from the served |
| `cmd/instance` | `TestOnlyTheListedEndpointsAnswer` | the library's own paths for introspection, revocation, end of session, device and health are 404 |
| `cmd/instance` | `TestNoSupplierOnTheMemberPath` (4.2's) | its list gains `identity/provider`; `identity/federation` is held to every rule but the HTTP client's |
| `cmd/instance` | the log scan's next path | each message and reason of decision 14 is there; a member, a subject, the address, a code, a `state`, a nonce, both secrets, a redirect address and the provider's tokens planted through success and refusal; none is in the log; the library's own line is not there |

## Earlier instructions this story does not follow

- **3.2's decision 1 gives `Change` three members, of which a save sends one.** Decision 1 adds two, as 4.1 added its own.
- **4.1's decision 6 takes the platforms and the provider "from the served snapshot".** Decision 11 reads the draft as well.
- **4.2's decision 9 has every key "that is not retired" verify, and its decision 11 refuses any `Authorization` header.** Decision 7 lets a key verify until its retirement date comes; decision 4 opens five routes to the header.
- **4.3's decision 9 shows the offer after a right code.** Decision 13 shows it after a sign-in by the provider too.
- **dw:337 and dw:344 to dw:347 give this story the console's own door.** Ruling 5 leaves it out.
- **dw:162's "a union computed at start and on each revision switch"** is followed, and computed once more when the provider's document has been read.

## Tasks / Subtasks

### Preconditions

- [x] **P1.** Stories 4.3 and 3.4 are on `main`: `git grep -n 'PasskeyIDs(' -- 'server/storage/member/*.go'` and `git grep -n 'Current() (' -- 'server/app/*.go'` each find a line. If either does not, stop: write `failed: Story 4.3 or 3.4 is not on main` to the result file and change nothing else. Then read on the merged tree every name of fact 1, and record each difference.
- [x] **P2.** The newest migration's number; the seam check's patterns and assertions; the console's reason words; which fields the state's answer has.
- [x] **P3.** The branch is clean and cut from `main`; both gates exit 0 on that tip; Postgres, Node and Docker as 3.2's P5 to P7 ask. The acceptance text, read again at the heading "Story 4.4".

### Working rules

3.2's "Working rules" hold here word for word: one commit per group, staged by name, the tree green at each; the scans and both gates before and after a commit; a scratch database of the session's own; the web build and its committed copy in one commit; the walk on local hosts only.

### Group A0: the changeset

- [x] **A0.** Apply `docs/decisions/CHANGESET-outbound-list-and-federated-link-2026-12-25.md` with its checks, and change its status line as it says. If a write is refused, leave it, add it to the owner-queue file's acts and carry on: no code depends on it. The sprint row reads `in-progress`.

### Group A: the schema, the store and the check (AC 2, AC 4)

- [x] **A1.** The migration, its pin, the version test's name and the shape list; the grants in the three places; the lock's key in `storage/lifetime` (decisions 7 and 8).
- [x] **A2.** Assertion 13 with its test, then the host link and the keys in `storage/member` (decisions 7 and 10).

### Group B: what the operator registers (AC 1, AC 3, AC 4)

- [x] **B1.** The two kinds and paths, the two fields, the secret in the answer (decisions 1 and 2).
- [x] **B2.** `config.OutboundHosts` and the variable; the README's table (decisions 9 and 11).

### Group C: the provider for platforms (AC 1, AC 2, AC 5)

- [x] **C1.** `go.mod` with the three libraries at their pins; no change to `THIRD-PARTY-NOTICES.md`, which lists no Go module today; the dependency scan.
- [x] **C2.** `identity/provider`, the subject, the key and both rotations (decisions 3, 6 and 7).
- [x] **C3.** The platform audience and its five routes; the continue routes; the patterns (decisions 4 and 5).

### Group D: federation (AC 4, AC 5)

- [x] **D1.** `identity/federation` with its client (decision 9).
- [x] **D2.** Signing in by host identity; the two routes and the return page (decisions 9 and 10).
- [x] **D3.** `cmd/instance`: the wiring, the union, the parties, the log, and the tests of the table that need the whole instance (decisions 11 and 14).

### Group E: the screens (AC 1 to 4)

- [x] **E1.** The console's four routes and `SignInAndHosts.svelte` (decisions 12 and 13).
- [x] **E2.** The app's screens and copy; both builds and their committed copy (decision 13).
- [x] **E3.** The guide: the variable's row; a section "Sign-in for another platform" after 4.2's paragraph "The app's origin": register, record the terms, publish, paste the four addresses; a second one for the provider: the return address, the variable; what a rotation does.

### Group F: proofs

- [x] **F1.** The mutation table, each row both ways, in a scratch worktree.
- [x] **F2.** The whole of 3.2's task G2, the lexicon check and the deploy check.
- [x] **F3.** The walk, with 4.2's scratch command and beside it a scratch platform and a scratch provider, each on its own `.localhost` name. In Chromium and in Firefox, record what each showed: the tab with no app origin; a platform added, its secret shown once and gone after a reload; its terms missing, then recorded; from the platform to the app, signed out: the door, a code, the passkey offer, the question, and back, signed in there; the same again while signed in; shared and not shared; cancelled; the page left for ten minutes (the clock moved); an address the platform does not have; a new key, then the old one stopped, for each kind; the provider's button, a first and a second sign-in; an address that is taken; the provider switched off; the back button after the return, with no code left in the address; each screen by keyboard alone, at 200% zoom and in a narrow window.
- [x] **F4.** The scans and both gates over the tip and the pushed range.

### Group G: the record

- [x] **G1.** The Dev Agent Record: what P1 found, each decision that changed in the building, the walk, the mutation table's results.
- [x] **G2.** `deferred-work.md`: dw:125 for this story's routes; dw:162's union and dw:242 closed; dw:201, dw:223, dw:246 and dw:260 met for `host_link` and the ID-token key; dw:245 met by the function, its marker still 8.5's; dw:337 and dw:344 to dw:347 stay open, without a story until the owner places them. New lines for what "Owed to later stories" gives 4.5, 8.4, 8.5 and 9.3.
- [x] **G3.** The owner-queue file: what the walk leaves.
- [x] **G4.** Status `review`; the sprint row. An unattended session leaves its pull request open, green and unmerged: the code review merges it.

### Review Findings

Code review of 25 December 2026, on Fable 5.2. 48 findings came from the three reviewers (25, 11 and 12), 42 once the repeats were joined; the review's own mutation run added one. Every one was read against the code before it was placed.

- [x] [Review][Decision] The provider is called before its terms are recorded: review ruling 1 [`server/identity/federation/federation.go`, `Look` and `mayCall`]
- [x] [Review][Decision] One failure leaves the tab saying "did not answer" for a day: review ruling 2 [`server/identity/federation/federation.go`, `Look`]
- [x] [Review][Decision] A return address with a query is written again on the way back: review ruling 3 [`server/identity/provider/provider.go`, `answerAt`, `asRegistered`]
- [x] [Review][Decision] Token, user-info and keys answer while the instance is not ready: review ruling 4 [`server/identity/provider/handlers.go`]
- [x] [Review][Decision] Two sign-ins at the provider begun in one browser both fail: review ruling 5 [`server/identity/federation/federation.go`, `Finish`]
- [x] [Review][Patch] A reload after the return from the provider loses the platform's request: the page now asks for a waiting request on every load [`web/app/App.svelte`]
- [x] [Review][Patch] A redirect address withdrawn after the member's yes was still honoured at the exchange and at user-info [`server/identity/provider/store.go`, `stands`]
- [x] [Review][Patch] An ID token with several audiences and no `azp` was taken [`server/identity/federation/federation.go`, `Finish`]
- [x] [Review][Patch] A fall of the library was answered and never logged [`server/identity/provider/provider.go`, `answered`]
- [x] [Review][Patch] No test asked the instance's own routes for the addresses its discovery document gives [`server/cmd/instance/hosts_test.go`, `TestOnlyTheListedEndpointsAnswer`]
- [x] [Review][Patch] `TestAKeyOfAnotherKindIsNotRead` could not fail for a key of another length or kind: it now reads an RSA key of 1,024 bits and an Ed25519 key [`server/identity/provider/provider_test.go`]
- [x] [Review][Patch] The owner-queue file's first test named "a reason that names PKCE"; the log's word is `no_pkce`
- [x] [Review][Defer] The limit on sign-ins begun counts a request before it is read, on an address any page can send a browser to; and the 10,000 places can be filled with public values [`server/identity/provider/provider.go`, `Authorize`] — deferred, the design of decision 4, in `deferred-work.md`
- [x] [Review][Defer] A new sign-in asked of the provider is taken on trust: its `auth_time` is not read [`server/identity/federation/federation.go`, `Finish`] — deferred
- [x] [Review][Defer] The document's lock is held while the provider is called [`server/identity/federation/federation.go`, `read`] — deferred
- [x] [Review][Defer] The log scan does not reach the reason `busy`, and does not plant the provider's own tokens [`server/cmd/instance/hosts_test.go`] — deferred
- [x] [Review][Defer] `identity/federation`'s tests hold a stand-in for the address rule, and "no proxy" as a field's value [`server/identity/federation/federation_test.go`] — deferred
- [x] [Review][Defer] A token answer that cannot be read is logged as the provider not answering [`server/identity/federation/federation.go`, `Finish`] — deferred, with the shared count the development left
- [x] [Review][Defer] The guard on `sealed_key` does not hold a first retirement's number to the sequence, and nothing in the schema holds a purpose to one key that signs [`server/storage/schema/sql/0012_identity_provider.sql`] — deferred to Story 8.5
- [x] [Review][Defer] No test proves `main.go` hands the publish loop its hook — deferred, as the development recorded
- [x] [Review][Defer] If sign-in by email closes at the code step the words name the provider, whose button is one step back — deferred, as the development recorded

Dismissed, 22: what the story's own decisions and their costs already state (a code spent by a wrong secret; bare JSON at the first two rows of authorise; `max_age` measured from the request; a platform with no record still sent its refusal; a private address named by the operator's own provider; the subject with no key in it; `provider_taken` saying that an address is a member's; user-info by GET alone; the foreign key with no cascade, which is Story 8.4's), what is harmless (an attempt left on the shelf after a cancelled return; a query for the keys while no key exists; 10,000 live access tokens; the reason word for an over-long query; the guide's section two paragraphs lower than the task said; one copy row, declared), and the names of tests that differ from the table's while the clauses are held.

## Guards made to fail on purpose — the mutation table

Each is broken once, the named test is seen red, and the break is undone.

| # | The break | Goes red |
|---|---|---|
| 1 | the first check forgives a trailing slash, and the library is given the address that came as the platform's own | `TestThePlatformsRequestIsHeld` |
| 2 | the PKCE check in `CreateAuthRequest` dropped | `TestThePlatformsRequestIsHeld` |
| 3 | `plain` taken | `TestThePlatformsRequestIsHeld` |
| 4 | the code read and not taken out | `TestACodeWorksOnce` |
| 5 | a code lives ten minutes | `TestACodeWorksOnce` |
| 6 | the subject leaves out the client identifier | `TestThePairwiseSubject`, `TestTheIDToken` |
| 7 | `SetUserinfoFromRequest` leaves `Subject` empty | `TestTheIDToken` |
| 8 | the address told without the member's yes | `TestTheIDToken` |
| 9 | the old key goes on signing after a rotation | `TestTheKeysOverlap` |
| 10 | a retired key stays in the keys answer | `TestTheKeysOverlap` |
| 11 | the overlap of the sign-in key is 24 hours | `TestTheSignInKeyRotates` |
| 12 | the function reads three of the four columns (the tombstones left out) | `TestAKeyIsRetired` |
| 13 | the function's lock dropped | `TestAKeyIsRetired` |
| 14 | the guard on `sealed_key` dropped | `TestAKeyIsRetired` |
| 15 | UPDATE granted on the whole of `sealed_key` | the grants' tests |
| 16 | the foreign key dropped | `TestTheHostLink` |
| 17 | member and link written in two statements | `TestTheHostLink` |
| 18 | an address that is taken links the two | `TestAnAccountIsNeverLinkedByEmail` |
| 19 | the provider's address stored as the login identifier | `TestAnAccountIsNeverLinkedByEmail` |
| 20 | an address compared though not verified | `TestAnAccountIsNeverLinkedByEmail` |
| 21 | the lookup leaves out the issuer | `TestTheHostLink` |
| 22 | `nonce` not compared | `TestTheProviderIsHeld` |
| 23 | the federation client follows a redirect to an allowed host | `TestItCallsOnlyItsHosts` |
| 24 | the federation client asks no list | `TestItCallsOnlyItsHosts` |
| 25 | `MayServe` asked for the first redirect host only | `TestAPlatformNeedsItsRecord` |
| 26 | `MayServe` not asked at the token exchange | `TestAPlatformNeedsItsRecord` |
| 27 | the provider's record not asked | `TestTheProviderSignsAMemberIn` |
| 28 | the union computed at start alone | `TestTheOutboundListFollowsTheServedSnapshot` |
| 29 | the library's whole router mounted | `TestOnlyTheListedEndpointsAnswer` |
| 30 | the library's own discovery document served | `TestTheDiscoveryDocument` |
| 31 | the secret stored as it is | `TestAPlatformIsSaved` |
| 32 | the console's read gives the secret variable's value | `TestTheHostsRoutes` |
| 33 | the request filed under a value in the address instead of the cookie | `TestTheContinueRoutes` |
| 34 | a second press on "Continue" gives a second code | `TestTheContinueRoutes` |
| 35 | a member's route is given the platform audience | `TestThePlatformAudience` |
| 36 | the discarding logger not set | the log scan |
| 37 | `ByHostIdentity` takes two strings | the seam check |
| 38 | the press's `request` is not compared | `TestTheContinueRoutes` |
| 39 | the address is not asked again at the press | `TestTheContinueRoutes` |
| 40 | the store takes an empty token identifier at userinfo | `TestUserinfo` |
| 41 | `op.Exchange` in place of `op.CodeExchange`, and no check of the grant | `TestACodeWorksOnce` |
| 42 | the issuer left out of the context | `TestTheIDToken` |
| 43 | the provider's address compared as it came | `TestAnAccountIsNeverLinkedByEmail` |
| 44 | "Stop accepting" retires the only key | `TestAKeyIsRetired` |
| 45 | each figure of decisions 1, 3, 4 and 9, one higher | `TestAPlatformIsSaved`, `TestTheProviderIsSaved`, `TestEachThingExpires`, `TestThereIsRoomForSoMany`, `TestThePlatformsRequestIsHeld`, `TestTheDocumentIsReadAgain`, `TestItCallsOnlyItsHosts`, `TestTheProviderRoutes` |

## Dev Notes

### Traps

- **An ID token opens userinfo if the store lets it.** The library reads a token it cannot decrypt as a signed one, and then asks the store with an empty identifier (tried).
- **The order in `main`:** `slog.SetDefault` first, then `redirectStandardLog` (`server/cmd/instance/logger.go:123-127`). The other way round the standard logger, the HTTP server's own included, loses its writer.
- **A store that returns `Subject` empty** gives a token with no `sub`, and the reader in the tests does not mind (fact 12). Compare the value.
- **`AuthRequestByCode` is asked before the secret and the PKCE value are checked** (`pkg/op/token_code.go`). Taking the code out there is what makes it single-use.
- **Do not add the library's `HasRedirectGlobs`** to the client type. It turns exact addresses into patterns.
- **A PostgreSQL pattern repeats at most 255 times:** `'^[!-~]{1,512}$'` is refused with SQLSTATE 2201B. Use `octet_length` for the bound (seen in the trial).
- **`next_revocation_seq()` comes first in the transaction, in a statement of its own that names `sealed_key`.** Reading whether an overlap runs before the lock is held lets two presses both pass. A bare `SELECT next_revocation_seq()` names no table, and assertion 13 refuses it; the form in decision 7 passes (tried).
- **`go-oidc` reads a whole answer into memory.** The bound of 1 MiB belongs in the client's transport.
- **The variables' prefix.** 3.8's decision 14 refuses a variable it does not know: add this one to its list.
- **`identity` may not import `core`, `app` or `config`** (4.2's fact 7; the graph in `server/cmd/seamcheck/layout.go`). The subject, the served platforms, `MayServe` and the outbound list reach `identity/provider` and `identity/federation` as functions from `cmd`, not as interfaces.
- **The library's errors carry causes.** Answer a browser with this story's codes, and a platform with the standard's error word and no description of this instance's own.
- **`app.localhost` is `http`.** The library takes such an issuer only with `op.WithAllowInsecure()`. Pass it when the origin is `http`, which 4.2 takes for local names alone.
- **`location.assign`, never `history.pushState`,** to go back to the platform; and strip the return address before the first request, so that no later request has it as its referrer.
- **The two overlaps are not one constant.** The sign-in key's must equal a token's life.
- **Scaffold copy** may not hold "safe", "approved", "certified" or "compliant".

### Testing standards

3.2's hold: Go tests beside what they test, database tests under `INSTANCE_REQUIRE_DB=1` with none skipped, no JavaScript test runner. Time in this story's own code is a clock the test sets. The library has its own clock: where its expiry is the thing tested, test this story's store and not the library.

### What outside pages say, read on 25 December 2026

- **Circle,** `https://help.circle.so/p/sso-and-integrations/sso/set-up-custom-sso`: "Circle supports single sign-on (SSO) via OAuth 2.0." It asks for a client identifier, a secret, a scope, and the authorise, token and user-info addresses. It matches people by email address. It says nothing of PKCE. Another of its pages says it is "currently not compatible with the OpenID Connect Protocol" and does not take JSON Web Tokens; it reads the member from the user-info address, which this story serves.
- **Thinkific,** `https://apps.thinkific.com/apps/openid-connect-client`: an OpenID Connect app for its Plus plan. Its help pages refused the reader, so its fields, its algorithms and PKCE are not known.

Story 9.4 has the question of the algorithms (spine:418).

### References

- The acceptance text: the heading "Story 4.4" in epics.md. Its neighbours: Stories 4.5, 4.6, 4.8, 8.4, 8.5, 8.7, 9.3, 9.4 and 11.1.
- FR-50, D-1, D-11, D-14 and Appendix C's Host link, Configuration and Keys rows in the archived PRD (prd:529-534, prd:766-776, prd:1017-1025, prd:1309, prd:1330, prd:1334).
- AD-4, AD-9, AD-10, AD-16, AD-17, AD-18, AD-19, AD-20, AD-24, AD-26 (spine:100, spine:134, spine:142, spine:187, spine:194-198, spine:204, spine:210, spine:216, spine:240, spine:248).
- The Sign-in and hosts row and the write pattern (ux:166, ux:172-179).
- `zitadel/oidc` v3.51.6 and `go-oidc` v3.21.0, read in the module cache and run.

## Owed to later stories

- **Story 4.5.** A member can sign in to a platform before their front door is complete here, and the platform then has an identifier for somebody who has accepted nothing. That story or 4.8 decides whether authorise asks for a complete front door. Its refusal of sign-ups until consent retention is set must stand before `CreateLinked` too.
- **Story 4.6.** A verified-adult claim from the provider: the claims are read in `identity/federation` and dropped. That story names the claim and takes it from there.
- **Story 4.8.** Names each platform and the provider from their served records.
- **Story 8.2.** The export holds a member's host links.
- **Story 8.4.** Host links go before the member's row. It takes its tombstone's number from `next_revocation_seq()`.
- **Story 8.5.** The marker's file for each retired key: identifier, date and number. A restore to before a rotation brings back the old key without its retirement and loses the new one: the markers retire it, and the next need makes another.
- **Story 9.3.** `HostIdentity` and `ByHostIdentity` serve a launch token's issuer and subject. It must refuse a host issuer equal to the provider's, or the one could speak for the other's members. It takes its keys' numbers from the same function.
- **Story 9.4.** Whether Circle and Thinkific send PKCE and what each accepts; the embed's pop-up over these routes.
- **Story 11.1.** The setup-agent token's number from the same function; and, if the owner says so, ruling 5's five pieces of work.
- **The owner.** Five rulings, one changeset, one piece of work to place, and the tests, in the owner-queue file.

## Dev Agent Record

### Agent Model Used

claude-opus-5-6, in an unattended session on 25 December 2026.

### Debug Log References

- The mutation script and its results, the walk's command, driver, output and pictures are in the session's scratch directory and are not committed. What they showed is below.

### Completion Notes List

**What exists.** An operator registers platforms, and one provider, in the console's "Sign-in and hosts" tab. A platform's members sign in at the app, are asked whether the platform may have their email address, and go back signed in. Members can also come in through the provider. Both signing keys can be replaced from the same tab. The list of hosts the instance may call follows the served snapshot.

**What the preconditions found.**

- P1: Stories 3.1 to 3.8 and 4.1 to 4.3 are all on `main` at 794651b, from which the branch was cut, so fact 1 was out of date; its names were all found. Facts 1, 2, 3, 5 and 6 are corrected in place.
- P2: the newest migration was 0011, so this one is **0012**. The seam check has 20 assertions, where this file said 19, and its route list now holds 65 patterns.
- P3: the branch was clean and both gates exited 0. The acceptance text is unchanged.
- `main` did not move while the work was done.

**Where the build differs from the text.**

- Decision 13: `hosts.reason.not_an_address` reads "Give an address that starts with https and has no # in it.", because the site test refuses an `https` address in a bundle. The rows for copying a value and for the provider's state on its own were added, and the tab's three placeholder rows went.
- Decision 8: the guard on `sealed_key` leaves columns other than the retirement alone, which the grants already hold; `next_revocation_seq()` waits at most five seconds for its lock.
- `identity` may not import `core`, so `cmd/instance` hands the provider its platforms and the subject function.
- Decision 1: the local `http` rule follows the app origin's scheme, and only the save asks it; the reader of a stored file takes a local `http` address.
- Decision 3: `max_age` and `prompt=login` are measured from the platform's request. A `max_age` of thirty days or more asks for nothing, since no sign-in here is older. An exchange that fails spends the code. Every refusal at userinfo is 401 `invalid_token`.
- Decision 3 again, after the validation rounds: the library is handed an allow-list of parameters. One given twice is refused; one sent empty counts as not sent; `id_token_hint` is ignored; `request` and `request_uri` are refused with the protocol's words. A panic in the library (a token whose claims are the word `null` causes one in v3.51.6) is an ordinary refusal.
- Decision 5: `GET /v1/continue` may answer 503, and a refusal leaves the continue cookie in place.
- Decision 9: `email_verified` is taken as `true` or `"true"`; `azp` must be this client when it is there; the last good document stands in while the provider does not answer. An answer cut short and a 429 count as no answer. The provider may not name this instance's own hosts.
- Decision 11: the list is worked out at each question and not stored, so there is no switch to miss.
- Groups C and D and the console's routes are one commit, since the seam check pins one list of routes.
- `TestNoSupplierOnTheMemberPath` lists both new identity packages.

**Verified, on this machine.**

- gofmt; vet (with `egressplant` and `live` too); `go test -race -count=1 -p 3` over all 54 packages against Postgres with `INSTANCE_REQUIRE_DB=1` (45 have tests, all passed). The one later change, an empty parameter, was followed by the race tests of `identity/...` and of `cmd/instance` and `transport/...`.
- The seam check (20 assertions), schema gate (24 tables, 124 columns), isolation gate, protocol, pack, floor, required-checks and lexicon tests; denyscan and the boundary gate over the tree and the commits; the forms scan over each commit; the web check and build, equal to the committed copy.
- The deploy check: migrated, ready, console served, nothing reached outside, 3 of 3 planted calls caught.
- `go run ./cmd/lexiconcheck ..` exits 2 on this tree and on `main`, because the pack's lists are unsigned drafts. Its tests pass.

**The mutation table: every row red in the end.** One script, 70 breaks for the 45 rows, each file put back byte for byte.

- **On the first run 14 breaks stayed green:** rows 3 and 5, and twelve of row 45's figures. The tests had read the figures from the code they hold. The tests now state the figures, and all 14 are red.
- Rows added for the validation's fixes, all red: 46a (the recover removed), 46b (`id_token_hint` passed on), 46c (the raw query passed on), 47 (the console's own host taken as the provider's), 48 (an answer cut short taken as a refusal), 49 (the state of an earlier issuer).
- All rows were run again after those fixes, and all were red.
- The empty-parameter test was seen to fail before its fix, and pass after it. The table was not run again after that change.

**The validation rounds: two, the most allowed.**

- **Round one,** three independent agents on the cheaper model, over about 200 items of the finished code. **Outright wrong, 7:** two crashes of the library, at userinfo and at authorise, that a crafted token causes; a bad `max_age` and another `response_type` answered with the wrong word; an old refusal shown again after signing out; a guide sentence; wrong words at the code step. The rest were gaps or imprecise. Fixed, but for one left as it is: the count of the provider's failed calls is shared, so one visitor's failure can turn another's bad token into "does not answer".
- **Round two,** one agent, over those fixes alone, two findings. One outright wrong: `max_age` sent with no value asked for a new sign-in, and an empty `request` was refused. Fixed in 18c42f0. One imprecise, left: if sign-in by email closes while a member is at the code step, the words name the provider, whose button is one step back, behind "Use another address".
- **Not re-checked by any independent agent:** the fix in 18c42f0.

**The walk (F3).** Chrome and Firefox 149, both headless, at `localhost` and `app.localhost`, with a scratch platform and a second instance as the provider, each on its own port. The whole walk was repeated in both after round one's fixes.

| Step | What was seen |
|---|---|
| The tab with no app origin | The line that says the app needs its address first |
| A platform added | The secret, 43 characters, shown once with the focus on it; gone after a reload |
| Its terms | "No complete terms are recorded…", then "Its terms are recorded." |
| From the platform, signed out | The door, a code, the passkey offer, the question, and back, signed in |
| The same, signed in | The question at once |
| Shared; not shared | The platform has the address; it has the identifier alone |
| Cancelled | Back at the platform with `access_denied` |
| No PKCE | Back with `invalid_request` |
| `prompt=login` | The door again, though signed in |
| Left for eleven minutes, the clock moved | "There is no sign-in to finish here…" |
| An address the platform does not have | "There is no sign-in to finish here…", and no redirect |
| Each key replaced, then the old one stopped | Sign-in works throughout; a member signed in under the old key is signed out only at the stop |
| The provider, first and second time | The same member both times |
| An address that is taken | "An account here already uses that email address. Sign in with a code sent to it."; it is gone after a sign-in and a sign-out |
| Cancelled at the provider; a return nobody began | Each in its words |
| The provider switched off | "does not answer" at the return, and the tab says so. **If its document is already held, the browser is sent to the provider's address and shows its own error page** |
| The issuer changed; the provider removed | The warning; the button gone |
| A platform renamed; given a new secret; removed | The new name; the old secret works until the draft is published; no sign-in to finish |
| Back, after the return | No code in the address |
| 1100 and 320 pixels wide, and 200% zoom | No sideways scroll, no control under 44 pixels |
| By keyboard alone | In Chrome, the whole walk once more with every button given the focus and pressed by Enter, to the same results. In Firefox, the address and code forms and the Tab order |

**Not verified.**

- Pressing a button by keyboard in Firefox: its headless driver does not press even a plain one. In the owner-queue file.
- No real platform and no real provider was used, no Safari and no screen reader. Nothing ran on a deployed instance.
- No test proves that `main.go` hands the running instance's publish loop the function that follows the served snapshot; the loop's hook and the function are each tested.
- The iOS, Android and voice image jobs were not run here, since nothing under them changed.

### Code Review Record

**Reviewer.** claude-fable-5-2, in an unattended session on 25 December 2026; the story was developed on claude-opus-5-6. The review was made on the development's own branch and pull request, before anything of this story reached `main`. `main` had not moved when the review began, and moved once while it ran; it was merged in before the last run of the suite.

**The three reviewers** (Blind Hunter, Edge Case Hunter, Acceptance Auditor) ran once, at once, on the reviewer's model. The Acceptance Auditor found no criterion and no delegated ruling broken. **Counts:** 48 findings raised, 42 distinct, and 1 of the review's own; 5 taken as rulings and patched, 7 more patched, 9 deferred, 22 dismissed. No finding was of high severity, and none is left that makes the story unsafe to build on.

**Run by the reviewer, on this machine.**

- Before any patch: gofmt, vet, and `go test -race -count=1 -p 4 ./...` against Postgres with `INSTANCE_REQUIRE_DB=1`: all 45 packages with tests passed.
- After the patches, and again after `main` was merged in (it had moved by one change, to the deploy check): gofmt, vet, and the same suite, all 45 packages passed; the seam check (20 assertions), the schema gate (24 tables, 124 columns), the protocol check, the boundary gate and denyscan; the web check and build, equal to the committed copy.
- **The mutation table, by one script over two scratch worktrees, each file put back byte for byte: 111 rows, all red in the end.** 76 are the development's breaks, every one run again on the patched tree (the sample the instruction asks for was not drawn: the whole table ran in under five minutes). 16 are for the review's patches. 19 are for tests the development added with no row. On the first pass 109 were red. `TestAKeyOfAnotherKindIsNotRead` stayed green when the check of the key's length was taken out: it tried only bytes that are no key, and it is mended above. One of the review's own rows was red at a later line than the one it named, because two guards hold the same thing; it was rewritten to take both out, and is red at its line.
- **The walk, again,** with the development's driver and scratch command on the patched tree, in headless Chrome and Firefox: every line the development recorded was seen again, word for word, but for dates and identifiers. One step was added for the reload patch: back from the provider with a platform's request waiting, the page is at the app's own address and offers a passkey; opened again there, it shows the platform's question in both browsers. In Firefox the one press by keyboard timed out, as the development found; the test for it waits in the owner-queue file.

**Not run by the reviewer:** the deploy check and the iOS, Android and voice jobs, which CI runs and nothing under them changed; a real platform, a real provider, Safari and a screen reader, which wait for the owner.

**Rounds.** One, the three reviewers; no second. **Not re-checked by any independent agent:** the twelve patches above. Each has a test or a walk step, and each new test was seen red against its break.

### File List

New:

- `server/app/hosts.go`
- `server/app/hosts_test.go`
- `server/cmd/instance/hosts_test.go`
- `server/config/hosts_test.go`
- `server/core/hosts.go`
- `server/core/hosts_test.go`
- `server/identity/federation/federation.go`
- `server/identity/federation/federation_test.go`
- `server/identity/member/host.go`
- `server/identity/member/host_test.go`
- `server/identity/member/keys.go`
- `server/identity/provider/handlers.go`
- `server/identity/provider/provider.go`
- `server/identity/provider/provider_test.go`
- `server/identity/provider/store.go`
- `server/identity/shelf.go`
- `server/identity/shelf_test.go`
- `server/storage/member/host_test.go`
- `server/storage/schema/identity_test.go`
- `server/storage/schema/sql/0012_identity_provider.sql`
- `server/transport/console/hosts.go`
- `server/transport/console/hosts_test.go`
- `server/transport/member/platform.go`
- `server/transport/member/platform_test.go`
- `web/app/Continue.svelte`
- `web/app/Return.svelte`
- `web/app/arrival.ts`
- `web/console/SignInAndHosts.svelte`

Changed:

- `README.md`
- `_bmad-output/implementation-artifacts/4-4-host-platforms-and-federation-use-the-instances-identity-provider.md`
- `_bmad-output/implementation-artifacts/deferred-work.md`
- `_bmad-output/implementation-artifacts/owner-queue/4-4-host-platforms-and-federation-use-the-instances-identity-provider.md`
- `_bmad-output/implementation-artifacts/sprint-status.yaml`
- `_bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md`
- `docs/decisions/CHANGESET-outbound-list-and-federated-link-2026-12-25.md`
- `docs/setup-guide.md`
- `server/app/processors.go`
- `server/app/served.go`
- `server/app/write.go`
- `server/cmd/instance/console.go`
- `server/cmd/instance/floor_test.go`
- `server/cmd/instance/logger.go`
- `server/cmd/instance/main.go`
- `server/cmd/instance/member.go`
- `server/cmd/instance/member_test.go`
- `server/cmd/instance/publish.go`
- `server/cmd/instance/publish_test.go`
- `server/cmd/seamcheck/assertion13_test.go`
- `server/cmd/seamcheck/layout.go`
- `server/cmd/seamcheck/main.go`
- `server/cmd/seamcheck/seamcheck_test.go`
- `server/config/config.go`
- `server/config/config_test.go`
- `server/core/kinds.go`
- `server/core/kinds_test.go`
- `server/core/manifest.go`
- `server/go.mod`
- `server/go.sum`
- `server/identity/member/member.go`
- `server/identity/member/membertest/membertest.go`
- `server/identity/member/token.go`
- `server/identity/member/token_test.go`
- `server/storage/isolationgate/compare_test.go`
- `server/storage/isolationgate/isolationgate.go`
- `server/storage/isolationgate/read_test.go`
- `server/storage/lifetime/lifetime.go`
- `server/storage/member/member.go`
- `server/storage/member/member_test.go`
- `server/storage/migrate/migrate.go`
- `server/storage/migrate/migrate_test.go`
- `server/storage/schema/lockkeys_test.go`
- `server/storage/schema/pins_test.go`
- `server/storage/schema/schema_test.go`
- `server/storage/schema/sql/schedule.json`
- `server/storage/schema/version_test.go`
- `server/transport/console/console.go`
- `server/transport/console/console_test.go`
- `server/transport/console/publish_test.go`
- `server/transport/member/member.go`
- `server/transport/member/member_test.go`
- `server/transport/web/static/app/index.html`
- `server/transport/web/static/console/index.html`
- `server/transport/web/static/embed/index.html`
- `server/transport/web/static/licences/bundled.md`
- `web/app/App.svelte`
- `web/app/Door.svelte`
- `web/app/Offer.svelte`
- `web/app/api.ts`
- `web/app/copy.json`
- `web/app/main.ts`
- `web/app/words.ts`
- `web/console/Frame.svelte`
- `web/console/api.ts`
- `web/console/copy.json`
- `web/console/tabs.ts`
- `web/console/unsaved.svelte.ts`

Replaced by the web build: the hashed files under `server/transport/web/static/assets/`.

### Change Log

- 25 December 2026: created by an unattended session under the owner's standing instructions of 24 December 2026, against 1c9638b. Five rulings listed for the owner's read and each taken under delegation; one changeset, written and not applied; the owner-queue file started. Status ready-for-dev.
- 25 December 2026: brought up to date against 794651b before development. Fact 1: the stories it stands on are built. Facts 2, 5 and 6: cites moved. Fact 3: 20 seam assertions, not 19. No design changed for it. Other cites are left as written at 1c9638b, to be found by their quoted text.
- 25 December 2026: developed by an unattended session on Opus 5.6. The changeset applied; migration 0012; tasks P1 to G4 done; two validation rounds; no new ruling. Status review.
- 25 December 2026: code review by an unattended session on Fable 5.2, on the development's branch. Five rulings taken under delegation at the review; twelve patches, each with a test or a walk step; nine findings deferred; 111 mutation rows red. Status done.
