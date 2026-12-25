---
baseline_commit: 0614afb
---

# Story 4.3: Members register and use a passkey

Status: done

<!-- Created 25 December 2026 by bmad-create-story, in an unattended session, against 0614afb, which is `main` after Story 4.2's create step (#26). Every cite is against 0614afb unless it names the archive, which is read at its own `main`, 855e1b3.

Read by the session itself, with no extraction agents: this story's block in epics.md and Stories 4.2, 4.4, 4.5, 8.1, 8.4, 9.2, 10.1 and 10.4; the spine's AD-9, AD-10, AD-16, AD-17, AD-19, AD-20, AD-24, AD-26, AD-27 and its conventions; M1, M2 and M11 in the UX contract; the archived PRD's FR-45, FR-50, D-11 and Appendix C's Member credential row; CCR-42; Story 4.2's file whole; Story 2.8's door as built (`identity/operator`, `storage/operator`, `transport/console`, `web/console`) with its tests and its review's findings; the seam check's assertions 11 and 13; the grants in their three places; go-webauthn v0.18.2 in the module cache.

Tried in a scratch export of 0614afb:
- **The refusals of AC 4,** with the operator's door standing in for each side and a console and an app host in five arrangements, one host under the other among them. A passkey made for the one was planted in the other's table under the right user, so that only the relying-party check was left to refuse it. The relying-party hash alone and the origin alone each refused; the control passed.
- **The migration, the grants and the four statements of decision 3** under `go test ./storage/...` and the schema and isolation gates' tests: only the three tests of fact 6 failed. The statements ran as the identity role: a passkey for a member who is not there, a taken identifier and a short one were refused, and an insert that met a deletion in hand waited for it and was then refused, with no row left.
- **The seam check,** which passed those statements, a package under `identity` for the shared part, and one for the shared authenticator.
- **The browser,** headless Chromium with a virtual authenticator over plain HTTP: a passkey made and used on `app.localhost`; a second one refused by the exclude list; `localhost` and `app.localhost` each refused the other's relying-party ID.
- **The shared web module,** which the build put in one chunk for the app and the console, with every test of `transport/web` passing.
- **The 18 copy rows of decision 9** under the prepared lists, with no finding beside a planted claim that was found.

Not tried: the member service, its limits, the screens as Svelte, any other browser, a real authenticator, and anything on Railway.

Validation: one round, two independent agents on the cheaper model, about 250 items. One checked the quotes, cites, names and counts against the tree and the archive (about 150); the other the agreement of the rulings, decisions, tests, tasks and mutation table, the library's behaviour and Story 4.2's file (about 100). 11 distinct faults: 1 outright wrong (a mutation row whose test would have stayed green, because the library makes the same comparison) and 10 imprecise, among them two copy rows that sent a member to an email step that is not there when sign-in by email is closed, a missing answer, and four guards without a test. All are answered here. No second round was run. **Not re-checked by any independent agent:** those fixes, among them mutation rows 9 and 27 to 29, and the two copy rows, which the session put through the prepared lists again. The agents did not repeat the trials, and the prototypes are not in the tree. -->

**This file names no other business and not the owner** (D-15; CCR-59).

**How this file cites.** `epics:N`, `spine:N`, `prd:N`, `ux:N`, `0002:N` and `dw:N` mean what Story 3.2's file says they mean. `2-8:N` and `4-2:N` are lines of those stories' files. "4.2's decision 9" is a numbered decision of Story 4.2's file. The line numbers move: read a cite by its quoted text first.

**Three words.** A *passkey* is one credential in the member credential table and its private half in the member's device or password manager. A *ceremony* is one WebAuthn challenge and what the instance remembers with it until it is answered. A *fresh* sign-in is one from the last five minutes.

## Rulings taken under delegation — 25 December 2026

The owner's standing instructions of 24 December 2026 say that no session waits on a question. Four questions were the owner's. Each is set out under "For the owner's read" with every option's cost; here each is taken.

**Delegated ruling 1: taking a passkey away again.** Options: A, this story only adds passkeys, and says so on the screen before one is added; B, one button that removes all of a member's passkeys, now; C, a list with a name and a date for each, and a button beside each.
- **Taken: A.** **Why:** no criterion asks for it. B gives a serving path a power that AD-10 keeps for the deletion role, and a backup restore would bring the passkeys back unless each removal also wrote a marker that AD-26 does not yet name. C needs two new columns as well. The owner places the work; the owner-queue file asks.

**Delegated ruling 2: where a member adds a passkey.** Options: A, on one screen right after a sign-in by code, with "Not now"; B, in a lasting row of the account screen; C, both.
- **Taken: A.** **Why:** the story asks for it "after my first sign-in". A passkey is added on the device in hand, and a device without one is a device where the member has just used a code. B changes the UX contract's M11, UX-DR11 and Story 8.1, which each list the rows exactly.

**Delegated ruling 3: how recent the sign-in must be.** Options: A, adding a passkey needs a fresh sign-in, five minutes, the figure Story 8.1 uses; B, any signed-in browser may add one.
- **Taken: A.** **Why:** a sign-in lasts thirty days. Under B, anybody at a browser left signed in could add a passkey of their own and keep the account for good.

**Delegated ruling 4: what a passkey says about the member.** Options: A, it carries the member's email address as its name and the member identifier as its hidden handle; B, it carries a neutral name in place of the address; C, it carries the address, and a separate random handle in a new column.
- **Taken: A.** **Why:** the address goes only to the member's own device, at the member's request, so that two people who share a password manager can tell their passkeys apart. The identifier is random, says nothing, and is already in the same browser inside the sign-in token. The rule against sending account data out (FR-45; CCR-42) speaks of the instance's outbound channels, and this is none.

## For the owner's read

**Already settled by the record, so not put.**
- **The relying-party ID** is the origin's exact host (spine:210).
- **What is stored:** the identifier, the public key, the member and the backup-eligible flag (prd:1308). No sign count (dw:241), and no device name or date, which that row does not list.
- **Challenges in memory** (spine:240): a restart forgets a ceremony in hand, and the member presses the button again.
- **The token:** the same as an emailed code's, for thirty days (4.2's ruling 4).
- **An emailed code always works beside a passkey.** Nobody is locked out by losing a passkey.

**Ruling 1: taking a passkey away** (AC 1).
- **Option A (recommended).** **Cost:** a member whose phone is stolen cannot stop its passkey, short of deleting the account. The thief needs the phone's unlock as well. An operator cannot do it for them either. A member who moves to a new password manager leaves dead rows behind, and ten is the most one member can have (decision 5).
- **Option B.** **Cost:** the deletion role's pool and a store for it in the sign-in path, a grant it does not hold today, and a changeset for a marker in AD-26. Sign-ins already made with the passkey still last their thirty days.
- **Option C.** **Cost:** B's, a change to Appendix C and the schedule for the two columns, and a name the member types, which is one more field to export and delete.

**Ruling 2: where it is added** (AC 1).
- **Option A (recommended).** **Cost:** a member who chose "Not now" and changes their mind has to sign out and sign in again with a code. A member who always uses codes sees the question once in thirty days, at each sign-in.
- **Option B.** **Cost:** a changeset to the UX contract and two edits to the epics; nothing to press until Story 8.1 is built.
- **Option C.** **Cost:** B's, and two places to keep alike.

**Ruling 3: how recent** (AC 1).
- **Option A (recommended).** **Cost:** a member who leaves the question open for more than five minutes has to sign in again to add the passkey.
- **Option B.** **Cost:** as said above; and Story 8.1 would let that passkey count as the fresh sign-in that downloads and deletes.

**Ruling 4: what it says** (AC 1).
- **Option A (recommended).** **Cost:** the address and the identifier are synced wherever the member's password manager syncs. If the member's address changes one day, the name on an old passkey does not.
- **Option B.** **Cost:** two members on one device see two passkeys with the same name.
- **Option C.** **Cost:** a column, a changeset to Appendix C, and a lookup by handle, which is one more exception to the rule that a member's data is read by member identifier.

## What the tree holds that the acceptance text assumes

1. **Story 4.2 is designed and not built** (built since: the Dev Agent Record says what was found). This story stands on its token, its guard, its limiter, its store, its screens and its `transport/surface`. Every name below that is 4.2's is a name in its file and not yet in the tree. **Read each again on the merged tree before Group A** (task P1).
2. **The operator's door does the same ceremonies.** `identity/operator` holds the relying party's settings (`server/identity/operator/operator.go:121-132`), the bound of 64 live ceremonies (`:41`, `:427`), a challenge that is answered once (`:437`), the exclude list (`:272`) and the clone check (`:388`). A passkey is rebuilt from the stored columns with a sign count of 0 (`:484`), so the clone warning never rises. The software authenticator its tests use is private to them (`server/identity/operator/operator_test.go:170-295`), and `web/console/api.ts:42-126` holds the browser's half.
3. **The table stands bare.** `member_credential` is `(credential_id bytea, member_id text, public_key bytea, backup_eligible boolean)` with its primary key on `credential_id` (0002:22-28): no CHECK, no foreign key, and no grant to the identity role. AD-10 gives that role the credential (spine:142). The first writer brings the CHECKs and the grants (dw:246, dw:260).
4. **No new exception to the member-identifier rule is needed.** A passkey sign-in gives the member's handle beside the credential's identifier, so the lookup takes a `MemberID`, filters by it, and assertion 13 passes it as it stands (tried). The handle is a claim until the signature is checked against that row's key.
5. **Without a foreign key a passkey can outlive its member.** An insert that meets a deletion in hand leaves a row for a member who is gone. PostgreSQL's own check waits for the deletion and refuses (tried), and needs no grant for the identity role.
6. **What the migration turns red** (tried): `TestEveryMigrationIsPinned`, `TestTheChainHoldsOnlyTablesAndKeys` and `TestExpectedIsTheHighestEmbeddedName`, each meant to change with a migration. The chain-shape test also listed the foreign key's internal triggers; Story 3.2's change leaves those out (`NOT t.tgisinternal`), so on the merged tree only the constraints are new.
7. **The library compares both the host and the origin.** `ValidatePasskeyLogin` holds the relying-party hash to the configured host and the origin to the configured list. Either alone refuses the other door's passkey (tried). It also refuses a passkey whose backup-eligible flag differs from the stored one (`github.com/go-webauthn/webauthn@v0.18.2/webauthn/login.go:402-405`).
8. **An answer can be larger than 4 KiB.** The library takes a credential identifier of up to 1,023 bytes, and a registration carries it three times: about 5 KB. 4.2's routes take at most 4 KiB.
9. **The console's words and the member's are apart.** `passkey registered` and `passkey not registered` are the operator's log lines (`server/cmd/instance/logger.go:58-59`).
10. **No running instance opens sign-in by email yet.** Story 3.4 is on `main`, but nothing can be published until Story 3.1's Group S is merged (the signed word lists). Until then no member exists, so none can add a passkey, and the walk and the instance's tests fill what is served themselves. (Corrected at development, 25 December 2026.)

## Story

As a member,
I want to add a passkey after my first sign-in and use it from then on,
So that signing in is quick and needs no email each time.

## Acceptance Criteria

Word for word from epics.md, numbered here.

1. **Given** a signed-in member
   **When** they add a passkey
   **Then** the credential identifier and public key are stored in the member credential table, with the app origin's exact host as the relying-party ID (FR-50; AD-17, AD-19)
2. **And** later sign-ins by passkey issue the same kind of sign-in token as Story 4.2
3. **And** WebAuthn challenges are held in memory only (AD-24)
4. **And** a passkey registered on the console origin is refused on the app origin, and the reverse (AD-17)

**How each is read here.**
- **AC 1.** "Signed-in" is 4.2's member audience, with a fresh sign-in (ruling 3). The member identifier and the backup-eligible flag are stored too, since the table has them.
- **AC 2.** "The same kind" is the same function: the same header, claims, key, lifetime and cookie. Nothing in the token says how the member signed in.
- **AC 3.** No table, no file, no log line and no cookie holds a challenge.
- **AC 4.** Refused by the instance, whatever a browser would have done, with the passkey's row planted where the other door looks. Tested in both directions through the real routes.

## The design, as this story leaves it

```text
server/identity/
  passkey/                          NEW: the relying party's settings, the ceremonies in memory
  passkey/passkeytest/              NEW: the software authenticator, moved out of operator_test.go
  operator/operator.go              uses identity/passkey; nothing it answers changes
  member/                           gains passkeys: add, sign in, the fresh check
server/storage/
  member/                           four statements over member_credential and member
  schema/sql/<next>_member_passkeys.sql   NEW: two CHECKs and a foreign key
  migrate/migrate.go                two grants; the same in isolationgate and in migrate_test
server/transport/
  member/                           four routes, the first with the member audience
server/cmd/instance/logger.go       two new fixed messages
server/cmd/seamcheck/               four patterns join the list; assertion 11 names passkeytest
web/passkey/passkey.ts              NEW: the browser's half, used by the console and the app
web/app/                            Door.svelte, Offer.svelte, api.ts, copy.json, App.svelte
docs/setup-guide.md                 one paragraph
```

### Decisions

1. **The ceremonies move to `identity/passkey`,** and both doors use them. It holds the relying party's settings (one host, one origin; discoverable, user-verified, no attestation, five minutes, no metadata service), a bounded store of live ceremonies that gives each back once, the rebuilding of a passkey from its three stored columns, and the clone check. The signatures are the developer's; what must hold is that the operator's door answers as before, that its tests change only in the names of the authenticator and its parts, and that each door keeps its own bound. For that, package `operator` keeps `MaxCeremonies`, `CeremonyLifetime`, `ErrCloneWarning` and a `checkClone` that calls the shared one.
   - **`passkeytest`** is the authenticator of `operator_test.go`, exported, because three packages' tests need it. Assertion 11 already refuses `storage/dbtest` in product code (`server/cmd/seamcheck/layout.go:1018`); the same line now names this package too. Like today's line, it does not read `cmd`.
   - **Rejected: a second copy in `identity/member`.** AC 4 is a claim about both doors, and two copies drift.
   - **Cost:** the operator's door changes with no change in what it does. The member's settings follow the operator's, so a security key that has no PIN or fingerprint is refused for members too.

2. **The relying party.** Its ID is the app origin's host without the port; its one origin is `INSTANCE_APP_ORIGIN`; its name is that host. No other origin is listed, and the instance serves no `/.well-known/webauthn`, which is how a browser would let another site use these passkeys.
   - **Rejected: the parent domain as the ID,** so that one passkey served the app and the console. AC 4 and AD-19 forbid it.
   - **Cost:** moving the app to another address makes every member's passkey useless. They sign in with a code and add a new one. The guide says so (task D2).

3. **The store, in `storage/member`.** Four statements, each a literal in its call and each taking a `MemberID`:
   - `PasskeyIDs(ctx, MemberID)`: the identifiers, for the exclude list and the count.
   - `Passkey(ctx, MemberID, credentialID)`: the key and the flag, `WHERE member_id = $1 AND credential_id = $2`.
   - `AddPasskey(ctx, MemberID, …)`: SQLSTATE 23505 is `ErrPasskeyTaken` and 23503 is `ErrNoMember`; any other failure goes the way of 4.2's store errors, the SQLSTATE and no text.
   - `LoginIdentifierOf(ctx, MemberID)`: the address, or empty for a member who has none.
   - **Cost:** none beyond the four.

4. **The migration and the grants.** The next free number after the newest on the merged tree. `member_credential_credential_id_bound`: 16 to 1,023 bytes. `member_credential_public_key_bound`: 1 to 1,024 bytes; an RSA key of 4,096 bits, the largest in ordinary use, is under 600. `member_credential_member_id_fkey`: `member_id` references `member (member_id)`, with no `ON DELETE`. `member_id` needs no CHECK of its own: it equals one that has it. SELECT and INSERT on `member_credential` for the identity role, in the three places together (`server/storage/migrate/migrate.go:425`, `server/storage/isolationgate/isolationgate.go:227-230`, `server/storage/migrate/migrate_test.go:790-793`).
   - **The algorithms offered** are the library's recommended three, EdDSA, ES256 and RS256 (`CredentialParametersRecommendedL3`). The operator's door keeps the library's default list.
   - **Rejected: `ON DELETE CASCADE`.** Story 8.4 says what deletion deletes, and its test should see each statement.
   - **Cost:** Story 8.4 must delete a member's passkeys before the member's row, in its one transaction; the other order is refused (tried).

5. **Adding one.** Both routes have the member audience.

   `POST /v1/member/passkey/begin`, body `{}`:

   | Outcome | Answer |
   |---|---|
   | The instance is not ready | 503 `not_ready` |
   | The sign-in is not fresh: the token's `iat` is five minutes old or more | 403 `passkey_stale` |
   | More than 20 begun by this member in an hour | 429 `too_many_requests` |
   | The member has ten passkeys | 409 `passkey_full` |
   | 10,000 registrations are live | 503 `busy` |
   | The member's row has gone since the guard read the token | 401 `signed_out`, the cookie cleared (added at the code review, 25 December 2026: the build had it, the table not) |
   | The database fails | 503 `unavailable` |
   | Otherwise | 200 `{"ceremony": …, "options": …}` |

   `POST /v1/member/passkey/finish`, body `{"ceremony": …, "credential": …}`:

   | Outcome | Answer |
   |---|---|
   | The instance is not ready | 503 `not_ready` |
   | The body does not read | 400 `bad_request` |
   | No such ceremony, expired, answered already, or another member's; the library refuses; the identifier is taken | 400 `passkey_failed` |
   | The member's row has gone | 401 `signed_out`, the cookie cleared |
   | The database fails | 503 `unavailable` |
   | Stored | 200 `{"status": "added"}` |

   - **One live registration for each member:** a new one replaces the one before. Registrations and sign-ins are counted apart, so that strangers who fill the one do not stop the other.
   - The options name the member by the address (ruling 4), or by the app's host when there is none, and carry the exclude list. The user handle is the member identifier's 26 characters.
   - The fresh check is one function on the token's `iat`, with its constant, which Story 8.1 uses too. It is asked at the beginning only; the ceremony's own five minutes bound the rest.
   - **Rejected: a mail that says a passkey was added.** AD-16 gives the relay "an address and a code" and nothing else (spine:187).
   - **Cost:** a member can end with eleven passkeys if a second `begin` counts while the first `finish` is still writing. A registration that the instance refuses at the end leaves a passkey in the member's password manager that opens nothing, as at the operator's door (dw:347).

6. **Signing in with one.** Both routes have the door audience.

   `POST /v1/sign-in/passkey/begin`, body `{}`: 503 `not_ready`; 429 `too_many_requests` past 100 an hour from one IP address, 4.2's limiter and its way of counting; 503 `busy` when 10,000 are live; otherwise 200 with the ceremony and the options, which name no passkey and no member.

   `POST /v1/sign-in/passkey/finish`, body as above:

   | Outcome | Answer |
   |---|---|
   | The instance is not ready | 503 `not_ready` |
   | The body does not read | 400 `bad_request` |
   | No live ceremony; a handle that is not 26 characters of the identifier's alphabet; no such passkey for that member; the library refuses | 401 `passkey_refused` |
   | The database fails | 503 `unavailable` |
   | Right | 200 `{"status": "signed_in"}` and 4.2's cookie |

   - The token comes from the one function 4.2's code path uses. A sign-in by passkey is as fresh as one by code.
   - All the refusals in the third row read alike from outside, and in the log.
   - **It does not ask whether the mail relay may serve members.** A passkey sign-in sends nothing to anybody, and AD-18 holds back processors, not members. So `open`, in 4.2's state, goes on meaning "sign-in by email".
   - **Rejected: the ceremony in a cookie.** The console carries it in the body; it is a random name that opens nothing by itself, and the origin check keeps other sites out.
   - **Rejected: offering passkeys in the address field as the page opens.** Every visit would begin a ceremony, and visitors who will never have a passkey would fill the store.
   - **Cost:** a hundred IP addresses can fill the 10,000 places, and then nobody signs in by passkey until some expire, five minutes at most; codes still work. A class behind one address starts at most 100 an hour. An operator who withdraws the relay's record stops new sign-ins by code and not those by passkey.

7. **The body limit.** The two `finish` routes take 64 KiB, the console's figure, and every other app route keeps 4.2's 4 KiB. The limit becomes the route's, given where the route is listed.
   - **Cost:** a stranger may send 64 KiB to one door route.

8. **The log.** `member passkey added`, and `member passkey not added` with the answer's code as its reason. A sign-in writes 4.2's `member signed in` or `sign-in refused` with `passkey_refused`. None carries an identifier, a credential, a challenge or an address.
   - **Cost:** the operator cannot tell a cancelled ceremony from a forged one.

9. **The screens, in `web/app/`.** All of it is hidden in a browser without `PublicKeyCredential`.
   - **The door** (M1). Under the email step's primary button: one line and a secondary button, "Sign in with a passkey". When sign-in by email is closed, `passkey.email_closed` takes the place of `sign_in.closed` and the button stays.
   - **The offer,** `Offer.svelte`, shown after a right code and before the signed-in view, from the page's own memory: a reload goes on to the signed-in view. The heading takes the focus. A primary "Add a passkey" and a text button "Not now". When one is added, the heading, one line and "Continue". It is not shown after a sign-in by passkey.
   - **Which words for which answer.** At the door: `passkey_refused` has its row; a browser that says `NotAllowedError` or gives nothing shows `passkey.cancelled`. At the offer: `passkey_stale` and `passkey_full` have rows; the browser's `InvalidStateError` shows `passkey.already`; any other error of the browser and `passkey_failed` show `passkey.not_added`. The rest are 4.2's rows.
   - **The shared module,** `web/passkey/passkey.ts`, turns the options into what the browser takes and the browser's answer into what the instance takes. It holds no word a person reads: the lexicon check reads the three copy tables and the page titles, and no script. `web/tsconfig.json` gains the folder.
   - **The copy,** each a row of `web/app/copy.json`:

     | Key | Words |
     |---|---|
     | `passkey.have` | If you have added a passkey here, you can use it instead of a code. |
     | `passkey.sign_in` | Sign in with a passkey |
     | `passkey.email_closed` | Sign-in by email is not open here right now. If you have added a passkey here, you can use it. |
     | `passkey.refused` | That passkey does not work here. Try another way to sign in. |
     | `passkey.cancelled` | No passkey was used. Try again, or sign in another way. |
     | `passkey.heading` | Add a passkey? |
     | `passkey.explain` | With a passkey you sign in with your fingerprint, your face or your screen lock. No email is needed. |
     | `passkey.kept` | This device or your password manager keeps it, under your email address. |
     | `passkey.own_device` | Add one only on a device that is yours alone. A passkey cannot be taken off your account here. |
     | `passkey.add` | Add a passkey |
     | `passkey.not_now` | Not now |
     | `passkey.added_heading` | Your passkey is added |
     | `passkey.added` | Next time, choose “Sign in with a passkey”. |
     | `passkey.continue` | Continue |
     | `passkey.already` | This device already has a passkey for you here. |
     | `passkey.not_added` | No passkey was added. Try again, or choose “Not now”. |
     | `passkey.stale` | It is more than five minutes since you signed in. To add a passkey, sign out and sign in again. |
     | `passkey.full` | You have ten passkeys here already, and that is the most. |

   - **Cost:** on a first visit the screen speaks of passkeys to somebody who has none.

### The tests

| Where | Test | Holds |
|---|---|---|
| `identity/passkey` | `TestACeremonyIsAnsweredOnce` | taken twice, the second finds none; gone at five minutes; the one past the bound is refused until one expires |
| `identity/operator` | its tests as they are | but for the authenticator's names; one new assertion: its options still offer the library's default algorithms |
| `storage/member` | `TestThePasskeyStore` | as the identity role: stored and read back with both flags; another member's identifier finds nothing; a taken identifier, a member who is not there, 15 and 1,024 bytes of identifier are refused; UPDATE and DELETE are refused; no error holds a value |
| `storage/member` | `TestAPasskeyDoesNotOutliveItsMember` | an insert that meets a deletion in hand waits and is refused, and no row is left; a member's row does not go before its passkeys |
| `storage/schema` | the pin, the version and the chain-shape tests | the file's name and pin; the two CHECKs and the foreign key |
| `storage/migrate`, `isolationgate` | the grants' tests | the two grants, in the three places |
| `identity/member` | `TestAPasskeyIsAddedAndUsed` | a fresh member adds one; the row holds the identifier, the key, the member and the flag; the options carry the app's host as ID and name, the address, the 26 characters, the exclude list, the three algorithms, a resident key and user verification both required, and no attestation; a sign-in with it |
| `identity/member` | `TestBothWaysIssueOneKindOfToken` | a token by code and one by passkey: the same header, the same claim names, issuer, audience, member and lifetime; both pass the one check |
| `identity/member` | `TestAddingNeedsAFreshSignIn` | 4 minutes 59 seconds passes, five minutes does not, by code and by passkey |
| `identity/member` | `TestARegistrationIsItsMembers` | another member's ceremony, a replaced, an expired and an answered one are refused; ten passkeys are full |
| `identity/member` | `TestAPasskeyIsRefusedAlike` | an unknown identifier, another member's handle with a real passkey, a handle that is no identifier, a bad signature, an unverified user, a changed backup flag and an answered ceremony: one error; a failing store is another; a handle that is no identifier never reaches the store |
| `identity/member` | `TestThePasskeyLimits` | each figure of decisions 5 and 6 at its last allowed and first refused event; a full sign-in store leaves registrations open |
| `transport/member` | `TestThePasskeyRoutes` | each row of decisions 5 and 6: status, code, cookie; begin and finish refuse a signed-out caller; neither `begin` sets a cookie; each `finish` reads a 6 KB answer and refuses one over 64 KiB, and `code` refuses 5 KB |
| `transport/member` | 4.2's guard tests, over the longer list | host, origin, JSON, an operator's cookie, the headers, `publickey-credentials-create` and `-get` for the app's own origin |
| `transport/member` | `TestNoTokenLeavesButInItsCookie` | gains a sign-in by passkey |
| `cmd/seamcheck` | `TestTheRouteListIsPinned`, assertion 11's test | four new patterns; `passkeytest` refused in product code and taken in a test |
| `cmd/instance` | `TestTheTwoDoorsRefuseEachOthersPasskeys` | the instance's own wiring and a database, both hosts: a passkey made at each door through its routes is refused at the other as it is; then its row is planted in the other table, under that door's own user, with the relying party's hash corrected and the origin not, and the reverse: refused each time; corrected in both, it signs in, which shows the plant was good. Once with two sibling hosts, once with the console's host under the app's |
| `cmd/instance` | `TestAMemberSignsInByPasskey` | code, add, sign out, passkey, state; the relay's record withdrawn: the passkey still signs in and the code does not; the member's row and passkeys deleted: refused |
| `cmd/instance` | `TestNoChallengeIsStored` | after a begin of each kind, no table of the schema has gained a row; a second service over the same database refuses the first's ceremony |
| `cmd/instance` | `TestNoSupplierOnTheMemberPath` | its list gains `identity/passkey` |
| `cmd/instance` | 4.2's log scan of the member app | gains the four routes: the challenge, the ceremony, the credential, the handle and the address planted, through success and refusal; none is in the log |
| `transport/web` | its tests as they are | the shared chunk inlines nothing and names no origin |

## Earlier instructions this story does not follow

- **4.2's decision 11 gives every app route a body of at most 4 KiB.** Decision 7 raises it for two (fact 8).

## Tasks / Subtasks

### Preconditions

- [x] **P1.** Story 4.2 is on `main`: `git grep -n 'type LoginIdentifier' -- 'server/storage/member/*.go'` finds it. If it does not, stop: write `failed: Story 4.2 is not on main` to the result file and change nothing else. Then read on the merged tree, and record each difference: the function that issues the token; the guard, its member audience and what it hands the route; the limiter; `Settings` and whether the app's configuration holds the host without its port, as `ConsoleConfig.RPID` does (`server/config/config.go:159`), and add it if not; the store's error; where the body limit is given; `Door.svelte`, `Home.svelte` and `App.svelte`; the log scan's path number.
- [x] **P2.** The newest migration's number, the seam check's patterns and assertions, and whether Story 3.4 is on `main`. If it is not, the walk and the instance's tests fill what is served themselves, as 4.2's do.
- [x] **P3.** The branch is clean and cut from `main`; both gates exit 0 on that tip; Postgres, Node and Docker as 3.2's P5 to P7 ask. The acceptance text, read again at the heading "Story 4.3".

### Working rules

3.2's "Working rules" hold here word for word: one commit per group, staged by name, the tree green at each; the scans and both gates before and after a commit; a scratch database of the session's own; the web build and its committed copy in one commit; the walk on local hosts only.

### Group A: the schema and the store (AC 1)

- [x] **A1.** The migration, its pin, the version test's name and the chain-shape list; the two grants in the three places (decision 4). The sprint row reads `in-progress`.
- [x] **A2.** The four statements with their tests (decision 3).

### Group B: the shared ceremonies (AC 3)

- [x] **B1.** `passkeytest`, with the operator's tests on it and nothing else changed; assertion 11 (decision 1).
- [x] **B2.** `identity/passkey` with its test, and the operator's door on it.

### Group C: the member's passkeys (AC 1 to 4)

- [x] **C1.** Adding and signing in, the fresh check, the limits (decisions 5 and 6).
- [x] **C2.** The four routes, the body limit, the seam check's patterns (decisions 5 to 7).
- [x] **C3.** `cmd/instance`: the wiring, the two messages, the log scan, and the three tests of the table that need the whole instance (decision 8).

### Group D: the screens (AC 1, AC 2)

- [x] **D1.** `web/passkey/passkey.ts`, with `web/console/api.ts` on it; the app's two screens and its copy rows; the build and its committed copy (decision 9).
- [x] **D2.** The guide, after 4.2's paragraph "The app's origin": a member's passkey belongs to the app's exact address; choose it before members join; after a change they sign in with a code and add a new one. The README's local-run lines: a passkey works on `http://app.localhost:<port>` in Chromium.

### Group E: proofs

- [x] **E1.** The mutation table, each row both ways, in a scratch worktree.
- [x] **E2.** The whole of 3.2's task G2, the lexicon check and the deploy check. The image runs with no app origin, as before.
- [x] **E3.** The walk, with 4.2's scratch command, in Chromium with a virtual authenticator set through the browser's debugging protocol (`WebAuthn.enable`, `WebAuthn.addVirtualAuthenticator`, as Story 3.1's walk did for the console). Record what each showed: the door with the line and the button; a code, then the offer; "Not now"; the offer again after a sign-out and a new code; a passkey added; signed out and in again with it; adding a second on the same device; an authenticator that does not verify its user; a passkey whose row was deleted; the offer left for five minutes (the command's clock moved); ten passkeys; sign-in by email closed, and the passkey used all the same; the console's door, whose passkey still works after Group B; each screen by keyboard alone, at 200% zoom and in a narrow window. In Firefox, the door and the offer as far as they go without an authenticator.
- [x] **E4.** The scans and both gates over the tip and the pushed range.

### Group F: the record

- [x] **F1.** The Dev Agent Record: what P1 found, each decision that changed in the building, the walk, the mutation table's results.
- [x] **F2.** `deferred-work.md`: dw:336 closed; dw:125 for this story's routes; dw:241 read and met, nothing more being stored; dw:246 and dw:260 met for `member_credential`; dw:347 holds for members too. Two new lines. Unplaced, for the owner to place: a member cannot remove a passkey (ruling 1), with what B and C each need. For Story 8.4: passkeys are deleted before the member's row, and the deletion role needs a column SELECT to filter by member, as dw:267 says for Story 8.3.
- [x] **F3.** The owner-queue file: what the walk leaves.
- [x] **F4.** Status `review`; the sprint row. An unattended session leaves its pull request open, green and unmerged: the code review merges it.

## Guards made to fail on purpose — the mutation table

Each is broken once, the named test is seen red, and the break is undone.

| # | The break | Goes red |
|---|---|---|
| 1 | the app's relying party also lists the console's origin | `TestTheTwoDoorsRefuseEachOthersPasskeys` |
| 2 | the app's relying-party ID is the console's host | `TestTheTwoDoorsRefuseEachOthersPasskeys`, `TestAPasskeyIsAddedAndUsed` |
| 3 | the console's relying party also lists the app's origin | `TestTheTwoDoorsRefuseEachOthersPasskeys` |
| 4 | the passkey's token lives a day less | `TestBothWaysIssueOneKindOfToken` |
| 5 | the passkey's token gains a claim | `TestBothWaysIssueOneKindOfToken` |
| 6 | a ceremony stays after it is answered | `TestACeremonyIsAnsweredOnce` |
| 7 | ceremonies have no bound | `TestACeremonyIsAnsweredOnce` |
| 8 | the fresh check is dropped | `TestAddingNeedsAFreshSignIn` |
| 9 | `finish` does not compare the ceremony's member with the signed-in one, and builds the user from the ceremony (with the user built from the caller, the library's own comparison still refuses) | `TestARegistrationIsItsMembers` |
| 10 | an eleventh passkey is taken | `TestARegistrationIsItsMembers` |
| 11 | user verification is only preferred, at a sign-in; and at a registration | `TestAPasskeyIsRefusedAlike`; `TestARegistrationIsItsMembers` |
| 12 | the lookup drops `member_id` | `TestThePasskeyStore` |
| 13 | an unknown passkey answers with a code of its own | `TestThePasskeyRoutes` |
| 14 | a failing store reads as a refused passkey | `TestAPasskeyIsRefusedAlike` |
| 15 | the backup flag is stored as false | `TestAPasskeyIsAddedAndUsed` |
| 16 | the foreign key is dropped | `TestAPasskeyDoesNotOutliveItsMember` |
| 17 | one grant is missing in the migrator | the grants' tests |
| 18 | the add routes have the door audience | `TestThePasskeyRoutes` |
| 19 | `finish` keeps the 4 KiB limit | `TestThePasskeyRoutes` |
| 20 | each figure of decisions 5 to 7, one higher, and each hour a minute | `TestThePasskeyLimits`; five minutes: `TestAddingNeedsAFreshSignIn`, `TestACeremonyIsAnsweredOnce`; the body: `TestThePasskeyRoutes` |
| 21 | the two kinds of ceremony share one bound | `TestThePasskeyLimits` |
| 22 | a passkey sign-in asks for the relay's record | `TestAMemberSignsInByPasskey` |
| 23 | the refusal's log line carries the handle as its `reason` | the log scan |
| 24 | the member service imports `passkeytest` | the seam check |
| 25 | the exclude list is left out | `TestAPasskeyIsAddedAndUsed` |
| 26 | a challenge is written to a table | `TestNoChallengeIsStored` |
| 27 | a handle's shape is not checked before the store is asked | `TestAPasskeyIsRefusedAlike` |
| 28 | `begin` also sets the ceremony as a cookie | `TestThePasskeyRoutes` |
| 29 | the member's options offer the library's default algorithms | `TestAPasskeyIsAddedAndUsed` |

## Dev Notes

### Traps

- **The library keeps its own clock.** `SessionData.Expires` is set and read with `time.Now`. The ceremony store's clock is the service's, which a test sets. A test that moves only the service's clock proves the store's bound and not the library's, and one set far from the real day still passes the library's.
- **Move the authenticator first, and run the operator's tests, before the door moves.** Two moves in one commit hide which one broke it.
- **`ValidatePasskeyLogin` wraps the handler's error.** The operator's door keeps its own in a variable (`server/identity/operator/operator.go:343-383`), so that a failing store is not read as a refused passkey. Keep that.
- **The handle is what the browser sent.** Check its shape before the database sees it, and take the member from the row and the signature, not from the handle alone.
- **`options` holds the challenge, the address and the identifier.** It goes to the browser and to no log line, and no error quotes the browser's answer.
- **A passkey button must be pressed by the member.** Safari refuses `navigator.credentials` without a click in hand: call it straight after the one request that begins the ceremony, with nothing else awaited between.
- **`InvalidStateError` comes only from `create`,** and only once the member has shown they are there. It tells the page that this device has one, which the member knows.
- **Local hosts.** `app.localhost` and `localhost` are different relying parties, and a passkey of the one is not offered on the other. An IP address cannot be a relying-party ID.
- **Do not name the shared module's errors in words.** It throws codes; each surface's table has the words.
- **The console's committed build changes too,** since its passkey code moves to a shared chunk. Commit the whole copy.
- **Scaffold copy** may not hold "safe", "approved", "certified" or "compliant".

### Testing standards

3.2's hold: Go tests beside what they test, database tests under `INSTANCE_REQUIRE_DB=1` with none skipped, no JavaScript test runner. Time in this story's own code is a clock the test sets, never a sleep.

### References

- The acceptance text: the heading "Story 4.3" in epics.md. Its neighbours: Stories 4.2, 4.4, 4.5, 8.1, 8.4, 10.1 and 10.4.
- FR-45, FR-50, D-11 and Appendix C's Member credential row in the archived PRD (prd:488-491, prd:529-534, prd:758, prd:1308); CCR-42.
- AD-9, AD-10, AD-16, AD-17, AD-19, AD-24, AD-26, AD-27 and the conventions (spine:134, spine:142, spine:187, spine:194-196, spine:210, spine:240). The library's pin (spine:293).
- M1 and M11 (ux:36-41, ux:116-124).
- Story 2.8's decisions 3 and 5 and its code review (2-8:132-139, 2-8:339-359).
- go-webauthn v0.18.2, read in the module cache. No outside page is pinned.

## Owed to later stories

- **Story 4.4.** The operator's own passkeys, listed and removed (dw:337), over `identity/passkey`. A member who signs in to authorise another platform may use a passkey.
- **Story 4.5.** The offer comes before the front door's first sheet. That story may move it after the last one; the five minutes then run out for most, so it would need a fresh sign-in or a longer figure.
- **Story 5.9.** Replaces the signed-in view and keeps the offer before it.
- **Story 8.1.** The fresh check and its constant. If the owner takes ruling 1's B or C, or ruling 2's B, the row belongs on that screen.
- **Story 8.2.** The export holds the member's passkeys: identifier, public key, flag.
- **Story 8.4.** Passkeys before the member's row (decision 4), and the deletion role's column SELECT.
- **Story 9.2.** No passkey in the embed: its criterion asks for the code.
- **Stories 10.1 and 10.4.** The shells use the same relying-party ID. Each needs the file by which the app's host names the shell (Apple's associated domains; Android's asset links), and Android's answers carry an origin made from the app's signing key, which must join the relying party's origins, for that door only.
- **The owner.** Four rulings, one piece of work to place, and three tests, in the owner-queue file.

## Dev Agent Record

### Agent Model Used

claude-opus-5-6, in an unattended session on 25 December 2026.

### Debug Log References

- The mutation runs, the walk's command, its script and its output are in the session's scratch directory and are not committed. What they showed is below.

### Completion Notes List

**What exists.** After signing in with a code a member is offered a passkey on one screen. With one, they sign in by one button and no email, for the same thirty days, by the same token and cookie. The instance stores the passkey's identifier, public key and backup-eligible flag under the member. Challenges are in memory only. A passkey of the console does not work in the app, nor the reverse. The operator's door runs its ceremonies through the same code.

**No running instance opens sign-in by email yet** (fact 10), so no member can add a passkey on one today.

**What the preconditions found.**

- P1: Story 4.2 was on `main` at af574c2, from which the branch was cut. The token comes from `Service.token` (`server/identity/member/token.go`); the guard hands a route `door.Session`, the member and the moment of the sign-in, by `sessionOf`, and asks whether the instance is ready before it reads the token; the limiter is `identity.Limiter` with `identity.Rule`, and makes room when it is full; the body limit was one constant. `AppConfig` did not hold the host without its port, so it gained `RPID`. The log scan of the member app is a test of its own, `TestLogScanTheMemberApp`. An in-memory store for the tests was there, `identity/member/membertest`.
- P2: the newest migration was 0010, so this one is **0011**. The seam check pinned 43 route patterns, now 47; its assertions were 19, and are 20 since Story 5.3. Story 3.4 was on `main`.
- P3: the branch was clean and both gates exited 0 on it. The acceptance text is unchanged. PostgreSQL 17.11, Node 24.13.0.
- Story 5.3 reached `main` during the work. It was merged in with no conflict, after the mutation table and before the full checks.

**Where the build differs from the text.**

- Decision 1: the shared registration asks whose passkey it is only once the browser's answer has been read, which keeps the order of the operator's answers. A relying party with an empty host or origin is refused at once; the library takes one and then refuses every ceremony.
- Decision 1 again: **one answer of the operator's door changed.** When the store fails on the last of the three reads of a console sign-in, the answer is now `store_unavailable`, as for the first two. It was `sign_in_refused`, which told the operator that a good passkey was bad. A test holds it.
- Decision 3: the store names its bounds, so that a credential outside them answers `passkey_failed`; the database's refusal would have read as `unavailable`.
- Decision 5: ten passkeys are counted when a registration begins, so registrations that overlap can pass ten by a few.
- Decision 9, at the offer: an instance that does not answer shows "That did not work. Try again." and not "Reload to try again", since a reload loses the offer. After "Too many tries" only "Not now" is left.
- Decision 9, at the door: a page that was open when sign-in by email closed says so with `passkey.email_closed`, not with "Sign-in is not open here yet".
- `newDoor` in `cmd/instance` takes its sender as `newMembers` does, so that a test can put both doors over one database.
- **The settings refuse more origins, for the app and the console.** A host of one label (but `localhost`), a last label that is a number, a label over 63 characters and a name over 253 cannot be a passkey's relying party. The instance would have stopped later without naming the variable, as it already did for the console.

**Verified, on this machine.**

- On the merge of `main` before this record: gofmt, vet (with `egressplant` as well), `go test -race -count=1 -p 3 ./...` against Postgres with `INSTANCE_REQUIRE_DB=1` (43 packages), the seam check (20 assertions), schema (24 tables, 124 columns), isolation, protocol, voice schema and pack checks, the required-checks and lexicon tests, denyscan and the boundary gate over the tree and the branch's commits, the forms scan over each commit, the web check and build with no difference from the committed copy, and the deploy check (migrated, ready, console served, nothing reached outside, 3 of 3 planted calls caught; the image ran with no app origin).
- The operator's tests were moved to the shared authenticator first and run green before the door itself was moved.

**The mutation table: every row red.** Each named test was seen green first, then red with the break made and with the words expected of it, and each file was put back. 45 breaks at f068bf1, by one script: the 29 rows (rows 2, 11, 18, 19 and 28 each two ways; row 20 ten cells) and two of the session's own, the settings' new refusal and the operator's unread passkeys. Row 24's first run was red with other words than the script expected; the words were put right and the row run again. The table was not run again after Story 5.3 was merged, which touched two of the files the table breaks and none of the lines.

**The validation round.** One, with three independent agents on the cheaper model: the server's code, 3 findings; the tests, 8; the screens and documents, 5. One was named by two of them, so 15 in all. None was outright wrong in what a member can do.

- Mended, 15: the origins the settings let through; the comment on the ten passkeys; the five of the screens and the guide (three in the differences above, a door left disabled when the browser keeps no sign-in, and that old passkeys still count after the app has moved); the hour of both limits; the operator's changed answer, kept and tested; the driver's error in a store error's chain; a handle nobody has, at the routes; another member's ceremony left alone; a failing read of the address; every part of a credential in the log scan; and mutation row 11, which is now two.
- **Not re-checked by any independent agent:** those mends. They were tested, walked and mutated by this session. No second round was run.

**The walk (task E3).** Chrome and Firefox, both headless, at `http://app.localhost:8743` with the console at `http://localhost:8743`, by a scratch command with the real routes, services and store. Chrome had a virtual authenticator that keeps passkeys and verifies its user.

| Step | What was seen in Chrome |
|---|---|
| Sign-in by email closed | "Sign-in by email is not open here right now. If you have added a passkey here, you can use it." and the button |
| The door | The email step, then the line and "Sign in with a passkey" |
| The button with no passkey on the device | "No passkey was used. Try again, or sign in another way.", the focus on the button |
| A code | The offer, the focus on "Add a passkey?" |
| "Not now"; a reload of the offer | "You are signed in" |
| A new code after a sign-out | The offer again |
| A passkey added, by keyboard alone | "Your passkey is added", the focus on it; a row for the member; the passkey is for `app.localhost`, named by the address, with a handle of 26 characters |
| Signed out, and in with it by keyboard | "You are signed in" with no offer; one cookie, `__Host-member`, HttpOnly, Secure, Strict, 30 days; a script reads no cookie and no storage |
| A second on the same device | "This device already has a passkey for you here." |
| A user the authenticator does not verify | At the door "No passkey was used…", at the offer "No passkey was added…" |
| The offer left for six minutes | "It is more than five minutes since you signed in…"; only "Not now" is left, with the focus |
| Ten passkeys | "You have ten passkeys here already, and that is the most."; only "Not now" |
| Closed to email, with a passkey | Signed in |
| A passkey whose row was deleted | "That passkey does not work here. Try another way to sign in." |
| The member deleted under the offer | The door, the focus on its heading, no cookie |
| Email closed under an open door; the twenty-first try in an hour; a browser that keeps no sign-in | Each in its words, and no button left off |
| The instance gone at the door; at the offer, and back | "This page cannot reach its instance right now…"; "That did not work. Try again.", and the next press adds the passkey |
| A browser with no passkeys | No line, no button, no offer; closed, "Sign-in is not open here yet." |
| The console's door | A code, a passkey made, signed out, signed in with it; it is for `localhost`, and the app does not take it |
| 320 pixels wide, and 200% zoom | No sideways scroll; every target at least 44 pixels |

In Firefox: the door, the offer, "Not now", both sizes, and the button with no authenticator, which answered "No passkey was used…". Nothing was made or used there.

**Not verified.** No real authenticator, phone or password manager was used, no Safari, and no screen reader. Nothing ran on a deployed instance. The iOS, Android and voice image jobs were not run here, since nothing under them changed.

### Code review

**Reviewed 25 December 2026 by an unattended session on Fable 5.1 (claude-fable-5-1), on `story/4-3-develop`, pull request #46,** in two sessions: the first ran the three reviewers and wrote the patches, and stopped at a usage limit before committing anything; the second read its transcript and its uncommitted patches, checked each against the tree, and ran every check again. The change reviewed is `git diff origin/main...HEAD`, with `main` at b2e925e (Story 3.7) merged in at 2370af5 before the record.

**One round** (`.autopilot/rounds-review`, 12:39): the skill's three parallel readers, each on Fable 5.1, over the whole diff against this file. 15 findings, 13 distinct (two were raised by two readers). No second round: nothing was outright wrong in what a member can do.

- **Patched, 7,** each with the test that would have found it (89868d5):
  - The seam check's rule that `passkeytest` is for tests alone skipped the trees under `cmd` and `storage` along with the store limb, and `cmd` is what becomes the binary. It reads every non-test file now; two planted files hold it. (Two readers.)
  - `relyingParty` read a numeric last label by `ParseUint` in base 0 alone, which lets `08` and a label past uint64 through. A numeric label is now digits alone, however many, or what Go reads as an integer in any base: the library's own check (`protocol.ValidateRPID`). Rows for both, and the console's origin is held to the same refusals as the app's, with rows of its own. (Two readers.)
  - The shared `FinishGet` handed a find that named nobody, with no error, to the library as a nil pointer, which the library would have taken as a user. It is refused; `TestNobodyFoundIsRefused`.
  - The routes' body test named `verify` where the table above says `code`; it names both, and reads 64 KiB exactly and refuses one byte over.
  - The two-doors test's comment named AC 3; it holds AC 4.
  - The console's origin had no test rows for the refusals the record claims for both doors.
  - Decision 5's `begin` table lacked the `signed_out` row the build has; added above.
- **Deferred, 2,** in `deferred-work.md` under this review: no index on `member_credential.member_id`, which every lookup filters by; and `Fresh` measures a sign-in's age by the wall clock, so a host clock stepped back reopens the five minutes by as much.
- **To the owner, 1:** inside the five minutes, a browser left signed in or a cookie stolen then can add a passkey nobody can remove, and the member is not told. Written under decision 3 in the owner-queue file, to be read with decision 1.
- **Dismissed, 3.** That refusing a one-label host misreads the library and tightens the console undocumented: the library's `ValidateRPID` refuses a one-label host but `localhost`, a numeric last label, a label over 63 and a name over 253 (`protocol/utils.go`, `validateDomainString`), so the settings only move a refusal the instance would make anyway to one that names the variable, and the guide's path for the console is `console.<your domain>`. That a browser-side failure at a registration is not logged: it never reaches the instance, and the owner's first test shows a misconfigured origin. That the door writes state after a passkey sign-in may have unmounted it: Svelte 5 drops the write, and the words show only where the door still stands.

**Checked by the second session, on the merged tree:** gofmt, vet, `go test -race -count=1 -p 4 ./...` against Postgres with `INSTANCE_REQUIRE_DB=1` (43 packages ok), the seam check (20 assertions), schema (24 tables, 124 columns), isolation, protocol and pack checks, denyscan and the boundary gate over the tree and over the branch's commits, the forms scan before each commit, the web check and build with the committed copy identical to it. Not run here: the deploy check and the iOS, Android and voice jobs, which CI runs on the head commit.

**The mutation table, run again by the second session:** 58 rows, every one red with the FAIL line of its named test, in two scratch worktrees at 2370af5, each left clean. The developer's 29 rows as 43 breaks, every row, since nearly every one guards a refusal, a gate or a floor item; 8 for the tests the table named no row for (`TestEveryAppResponseCarriesItsHeaders`, `TestNoTokenLeavesButInItsCookie`, `TestTheRouteListIsPinned`, `TestNoSupplierOnTheMemberPath`, `TestAPartyNeedsItsSettings`, `TestTheConsoleOffersTheLibrarysAlgorithms`, `TestEveryMigrationIsPinned`, and the identifier CHECK dropped against `TestThePasskeyStore`); 7 for the review's patches (the seam check skipping `cmd` again; the numeric label by `ParseUint` alone; a nil user handed on; `code` taking 8 KiB; one label, a label over 63 and no numeric label admitted for the console).

**The walk, repeated on the merged tree** with the development's driver, in headless Chrome with a virtual authenticator and in Firefox without one: every row of the table above showed the same words, and the console's door made and used its passkey with Story 3.7's Persona and voice tab now in its menu. Nothing on a real device, in Safari or with a screen reader.

**Not re-checked by any independent agent:** the patches. The session that wrote them stopped before committing; the second read each, ran its tests and its mutation rows, and committed them.

### File List

New:

- `server/cmd/instance/passkey_test.go`
- `server/identity/member/passkey.go`
- `server/identity/member/passkey_test.go`
- `server/identity/passkey/passkey.go`
- `server/identity/passkey/passkey_test.go`
- `server/identity/passkey/passkeytest/passkeytest.go`
- `server/storage/member/passkey_test.go`
- `server/storage/schema/sql/0011_member_passkeys.sql`
- `server/transport/web/static/assets/app-CS8uY7TN.css`
- `server/transport/web/static/assets/app-CaGUhvxk.js`
- `server/transport/web/static/assets/console-DyRkaLB2.js`
- `server/transport/web/static/assets/passkey-C-M1T3Ii.js`
- `web/app/Offer.svelte`
- `web/passkey/passkey.ts`

Changed:

- `README.md`
- `docs/setup-guide.md`
- `server/cmd/instance/console.go`
- `server/cmd/instance/logger.go`
- `server/cmd/instance/main.go`
- `server/cmd/instance/member.go`
- `server/cmd/instance/member_test.go`
- `server/cmd/seamcheck/layout.go`
- `server/cmd/seamcheck/seamcheck_test.go`
- `server/config/app_test.go`
- `server/config/config.go`
- `server/identity/doc.go`
- `server/identity/identity.go`
- `server/identity/identity_test.go`
- `server/identity/member/member.go`
- `server/identity/member/member_test.go`
- `server/identity/member/membertest/membertest.go`
- `server/identity/operator/operator.go`
- `server/identity/operator/operator_test.go`
- `server/storage/isolationgate/isolationgate.go`
- `server/storage/member/member.go`
- `server/storage/migrate/migrate.go`
- `server/storage/migrate/migrate_test.go`
- `server/storage/schema/pins_test.go`
- `server/storage/schema/schema_test.go`
- `server/storage/schema/version_test.go`
- `server/transport/console/console_test.go`
- `server/transport/member/member.go`
- `server/transport/member/member_test.go`
- `server/transport/web/static/app/index.html`
- `server/transport/web/static/console/index.html`
- `web/app/App.svelte`
- `web/app/Door.svelte`
- `web/app/api.ts`
- `web/app/copy.json`
- `web/app/words.ts`
- `web/console/api.ts`
- `web/tsconfig.json`

Removed, stale built files:

- `server/transport/web/static/assets/app-Cz_YkqWf.css`
- `server/transport/web/static/assets/app-D15Hu3jC.js`
- `server/transport/web/static/assets/console-DRjxQXh9.js`

And this file, `deferred-work.md`, `sprint-status.yaml` and the owner-queue file.

### Change Log

- 25 December 2026: created by an unattended session under the owner's standing instructions of 24 December 2026, against 0614afb. Four rulings listed for the owner's read and each taken under delegation; no changeset; the owner-queue file started. Status ready-for-dev.
- 25 December 2026: developed by an unattended session (claude-opus-5-6) on `story/4-3-develop`, from af574c2. Corrected against the tree: facts 1 and 10; the migration's number is 0011; mutation rows 11 and 20 name every test that holds them. Every task done; the owner's three tests wait in the owner-queue file. No further ruling. Status review.
- 25 December 2026: reviewed by an unattended session (claude-fable-5-1) on `story/4-3-develop`, PR #46: 13 findings, 7 patched, 2 deferred, 1 to the owner, 3 dismissed; 58 mutation rows red; `main` with Story 3.7 merged in; the walk repeated. Decision 5's `begin` table gains its `signed_out` row. No ruling taken. Status done.
