---
baseline_commit: 0f20ffd
---

# Story 5.4: The OpenAI model adapter and choosing a model

Status: ready-for-dev

<!-- Created 25 December 2026 by bmad-create-story, in an unattended session, against 0f20ffd, which is `main` after Story 5.3's create step (#36). Every cite is against 0f20ffd unless it names the archive, a package or a URL; the archive is read at its own `main`.

Read by the session itself: this story's block in epics.md and Stories 5.3 and 5.5; the spine's AD-1 to AD-4, AD-13 to AD-28, conventions and Stack; the UX contract's console section; the archived PRD's FR-9, FR-48, FR-58, NFR-6, D-6a and its addendum's section 1.1; CCR-37, CCR-39, CCR-46; Story 5.3 whole; the decisions of Stories 3.6, 3.7, 3.8, 4.1, 4.8 and 5.2 that this one meets; `deferred-work.md`'s items for it; `server/adapters/model`, `server/core/seams.go`, `server/app/write.go`, the parts of `config`, `cmd/instance`, `cmd/seamcheck`, `transport/console` and `web/console` it touches; the SDK's source at v3.66.0. Two agents on the cheaper model read the vendor's and Microsoft's pages named under References.

Tried in scratch: both SDK pins with `go mod tidy`, after which denyscan and the seam check exit 0, `go vet ./...` is clean and the tests of `adapters`, `core`, `config` and `cmd/seamcheck` pass; the SDK's streaming call against a local server, thirteen ways (facts 5 to 7); a redirect through the Anthropic SDK at v1.75.0 (fact 8). Not tried: any call to OpenAI or to Azure. No key is held here.

Validation: one round, three read-only agents on the cheaper model: one on the cites, quotes and counts, one on the vendor's pages and the SDK, one on the design against the code and the sibling stories. About 340 claims checked; the story statement and the six criteria were copied from epics.md by script and found exact. 27 findings, two of them made twice; ten called outright wrong. Those ten: the number of refusals; the places that hold the key's variable; two line numbers; what the SDK's errors print; the count of Microsoft's Responses samples; a filter's verdict in a piece with no name, which would have read as a cut-off; the order of steps in `Save`; the Azure live test, which called four models on a deployment that has one; and a mutation row its test would not have caught. All 27 were taken. No second round was run, so no agent has re-checked the fixes: fact 14 and the default with no Anthropic key, decision 2's piece with no name, decision 5's `Request`, decision 8's order, decision 9's `fallback`, decision 11's files, decision 12's tab, and the tests and mutation rows that go with them. -->

**This file names no other business and not the owner** (D-15; CCR-59).

**How this file cites.** `epics:` `epics.md`; `spine:` the architecture spine; `prd:` the archived PRD; `dw:` `deferred-work.md`; `ux:` the UX contract's EXPERIENCE.md; `5-3:` and the like, a story file in this tree. Code is `path:line` under the repository root.

## Rulings taken under delegation — 25 December 2026

The owner's standing instructions of 24 December 2026 say that no session waits on a question. Four questions were the owner's. Each is set out under "For the owner's read" with every option's cost; here each is taken.

**Delegated ruling 1: what happens when the chosen vendor fails.** Options: A, nothing by itself: the operator switches, by a revision; B, the instance turns to the other vendor on its own.
- **Taken: A.** **Why:** the revision names one model and CI tests that one (AD-13, CCR-46). A second model that members can reach would need its own evidence and its own line in "who sees your words". **For the owner:** while your vendor is down the mentor does not answer, until your switch has passed CI.

**Delegated ruling 2: where the second vendor's key goes.** Options: A, today's three variables stay as they are and two new ones hold the second vendor; B, every vendor gets variables under its own name, and today's go.
- **Taken: A.** **Why:** an instance already deployed, the setup guide and the hosting template go on working untouched.

**Delegated ruling 3: a vendor whose terms are not complete.** Options: A, it is shown as "Fixtures only" and cannot be chosen; B, it can be chosen, and is refused when a member speaks.
- **Taken: A.** **Why:** the criterion says "offered for members only once" its record is complete, and B lets an operator publish a mentor that answers nobody.

**Delegated ruling 4: which name an Azure reply must carry.** Options: A, the model with its version date, and no other; B, the bare model name too, with the version resting on the operator's word.
- **Taken: A.** **Why:** B cannot see Azure move a deployment to a newer version, which is what the pin is for. **For the owner:** Microsoft's samples show both forms. If your resource answers with the bare name, Azure will not serve until a later release; the live test tells you before a member does.

## For the owner's read

**Already settled by the record, so not put.**
- **The second vendor is OpenAI,** at its own API or in the operator's Azure (D-6a), and Azure is an address and not a vendor (4-1:75).
- **The software holds a list of the models it accepts** (5.3's ruling 1). This story adds rows to it.
- **A tested fallback is the operator's obligation;** the console shows whether one is set up (prd:233).

**Ruling 1: the fallback** (AC 3; fact 11).
- **Option A (recommended): shown, never used by itself.** **Cost:** a vendor's outage is the mentor's outage, for as long as a switch and its CI run take.
- **Option B: automatic.** **Cost:** members' words can go to either vendor at any turn, so both are named to every member. The voice of the mentor changes in mid-conversation. Every fixture must run and pass on both models at every publish.

**Ruling 2: the variables** (AC 3; facts 9 and 10).
- **Option A (recommended): `INSTANCE_SECOND_VENDOR_API_KEY` and `INSTANCE_SECOND_VENDOR_ENDPOINT` join the three.** The second vendor is the one `INSTANCE_VENDOR` does not name. **Cost:** the names do not say which company, and `INSTANCE_VENDOR` now says whose key the first is, not who serves. The tab and the README say so.
- **Option B: `INSTANCE_ANTHROPIC_API_KEY`, `INSTANCE_OPENAI_API_KEY` and so on.** Clearer. **Cost:** every deployed instance stops at its next version until its variables are renamed, and the hosting template must be changed by the owner.

**Ruling 3: choosing before the terms** (AC 2).
- **Option A (recommended): not possible.** The tab names what is missing and where to record it. **Cost:** an operator cannot prepare a draft on a vendor before its agreements are recorded in that draft.
- **Option B: possible.** **Cost:** one press on "publish" can take a serving mentor off the air.

**Ruling 4: Azure's name** (AC 3; fact 4). As above. **Option B's cost:** a deployment left on automatic upgrade moves to an untested model and nothing here notices.

## What the tree holds that the acceptance text assumes

1. **What this builds on is not on `main`.** Story 5.3 (the list, the pin, `MemberModel`, the streaming port, the stripping, the payload test), 4.1 (`Party`, `MayServe`, the tab of records), 3.7 (the Persona and voice tab), 4.8 (the recipients), 3.4 (`Snapshot`), 3.6 (the budget), 3.8 (the Overview's ceiling) and 5.2 (`Spend`) are created and not merged. Every name of theirs below is a description, **to be read again on the merged tree** (task P1).
2. **OpenAI publishes no dated form of its current models.** Read 25 December 2026: the pages of all four below list one identifier each and no dated one. Two of them name it as their own "Default snapshot". Earlier models did have dated snapshots, so a later release may.

   | Identifier | Input | Cache write, 30 min | Cache read | Output | Reasoning can be off | Effort |
   |---|---|---|---|---|---|---|
   | `gpt-6.3-astra` | $8 | $10 | $0.40 | $40 | no | yes |
   | `gpt-6.2-sol` | $2 | $2.50 | $0.10 | $10 | no | yes |
   | `gpt-6.1-terra` | $1 | $1.25 | $0.05 | $5 | yes | yes |
   | `gpt-6-luna` | $0.10 | $0.125 | $0.01 | $0.50 | yes | yes |

   US dollars for a million tokens. Each takes at most 922,000 tokens in, of a window of 1,050,000. **"Above 272,000 input tokens, Long rates apply to all input and output tokens in that request":** the three input prices double and the output price is one and a half times. → decision 4.
3. **Azure publishes the versions as dates:** `gpt-6.3-astra` 2026-12-11, `gpt-6.2-sol` 2026-11-17, `gpt-6.1-terra` 2026-10-26, `gpt-6-luna` 2026-09-22. A request there names the operator's **deployment**, not the model. The address is `https://<resource>.openai.azure.com/openai/v1/` or the same path under `services.ai.azure.com`, and no API version is sent. → decisions 5 and 6.
4. **No page says what an Azure reply calls its model.** Microsoft's Chat Completions samples show `gpt-5-2025-08-07`; its two Responses samples show `gpt-5`. → decision 1, Ruling 4.
5. **A reply that was cut off looks finished here too.** With the stream closed in mid-text, with an empty body, with a page of HTML under status 200, and with `[DONE]` but no `finish_reason`, `Next()` answers false and `Err()` nil. → decision 2.
6. **Two of the SDK's errors print the vendor's text:** `*openai.Error` prints the address and the body's `error` object, and `*ssestream.StreamError` the event's, the vendor's message in both. A 503 is tried three times. → decision 3.
7. **`openai.NewClient` reads seven variables** from the environment (`client.go:74-92` in the package), `OPENAI_BASE_URL` and `OPENAI_CUSTOM_HEADERS` among them, and v3.66.0 exports no general option to stop it. `openai.NewChatCompletionService(opts…)` reads none: with four planted, the request went to the given address with the given key and thirteen headers. → decision 1.
8. **The Anthropic client follows a redirect to another host, with the key and the member's words.** Tried at v1.75.0: a 307 sent the whole body and `X-Api-Key` to a second server. The OpenAI SDK refuses the same redirect itself. The HTTP client is this tree's (`server/adapters/model/model.go:112`). → decision 3.
9. **`config` holds one vendor and one key.** `vendors` maps a name to a host (`server/config/config.go:204`), `INSTANCE_VENDOR` picks it, and `INSTANCE_VENDOR_API_KEY` is required (`:318-335`). `BaseURL` puts `https://` before the host (`:118`); OpenAI's address needs `/v1` after it. The outbound list is made from that one (`:584-589`). → decision 6.
10. **The key's variable is written in seven places outside `config`:** `README.md:33` and `:175`, `docs/setup-guide.md:157`, `server/cmd/deploysmoke`'s `run.go:314` and `guide_test.go:236`, and two tests of `server/cmd/instance`. Ruling 2 leaves them all true.
11. **Nothing uses a second vendor.** 5.3's `MemberModel` holds one port and one party, and answers `ErrVendorNotConfigured` for a pin of any other vendor.
12. **The Overview shows the pack, the GPU and the sessions** (`server/transport/console/console.go:78-82`; `web/console/Overview.svelte`). 3.8 adds the ceiling and one line on what spending follows; 5.2 adds the day's sum. Neither counts tokens.
13. **The seam check knows both vendors' SDKs and hosts already** (`server/cmd/seamcheck/layout.go:787`, `:800`), except `services.ai.azure.com`.
14. **5.3 gives every revision a Claude model.** Its `Save` adds `claude-opus-5-5` to the first revision that has no pin (5-3:161). On an instance that holds only an OpenAI key, that names a vendor nothing can reach. → decision 8.

## Story

As the owner acting as operator,
I want to choose between two model vendors in the console, and see whether I have a tested fallback,
So that I am not tied to one vendor, and the evidence covers whichever I choose.

## Acceptance Criteria

As the epics give them (epics:1145-1152; the story statement is epics:1139-1141). The numbering is this file's own. Each criterion drops the epics' "Then" or "And", opens with a capital and ends with a full stop. No other word differs.

**Given** the `Model` port and Story 5.3's conventions
**When** the OpenAI adapter is implemented with `openai-go` v3.66.0, pointing at OpenAI's API or the operator's Azure OpenAI resource (D-6a)

1. **AC 1.** It meets every criterion of Story 5.3 that is not Anthropic-specific, and its prompt caching stays within zero data retention (D-6a).
2. **AC 2.** It is offered for members only once its processor terms record includes zero retention or modified abuse monitoring and a DPA; until then it is labelled "fixtures only" (FR-9; D-6a; AD-18).
3. **AC 3.** The Persona and voice tab lets the operator choose the vendor and a model pinned to an identifier that names one model version (the vendor's dated identifier where one is published; never one it resolves to another or documents as moving), and shows whether a credentialled fallback vendor is configured (FR-9, FR-58).
4. **AC 4.** The choice is a revision, and the "who sees your words" text changes in the same revision (FR-48).
5. **AC 5.** The Overview shows the model spend drivers the operator controls, from in-process counters (NFR-6).
6. **AC 6.** A routing-free text turn completes against each vendor's recorded fake.

**How each is read here.**
- **AC 1.** 5.3's seven criteria, one by one, are in "5.3's criteria, met again" below. "Stays within zero data retention" is what the request says and does not say: nothing is stored, and the cache is asked for at its shortest. The vendor says that "All prompt caching features are compatible with" zero retention. Thirty minutes is the least a cache lives; the vendor's most is 24 hours.
- **AC 2.** The label and the gate are 4.1's. "Offered" is that it can be chosen (Ruling 3). The rule is the same for both vendors (prd:231); OpenAI's record has one item more.
- **AC 3.** "Credentialled" is that the instance holds a key for it. The tab also says whether its terms are complete, because a key alone could not take over. "Tested", in the story statement, is the CI run that any switch goes through.
- **AC 4.** The text is 4.8's, made from the served snapshot. It changes when the revision is served, not when it is saved.
- **AC 5.** The drivers are the model, the length of the knowledge base, and what the replies used. "In-process" is in memory: a restart starts them again.
- **AC 6.** "Routing-free" is with no classifier and no safety route, which are Epic 6's. "Recorded" is as 5.3 has it: written by hand from what the vendor publishes, and labelled so, until the live test can record one.

**5.3's criteria, met again.**

| 5.3's | Here |
|---|---|
| streams, synchronous, no batch | decision 2; assertion 20 already refuses any `Batches` |
| capabilities, never vendor-named fields | decisions 1 and 4: the rows answer; no field of the port names a vendor |
| the pin, and what is refused | decisions 4 and 5; the reply's own name is checked on every reply |
| the default is Claude Opus 5.5 | Anthropic-specific: it stands wherever Anthropic has a key (decision 8) |
| built by `core`, nothing of the member's account | decision 1; the payload test runs against this adapter too |
| serves members only with complete terms | decisions 7 and 8 |
| a recorded fake, and a live test with a key | decision 11 |

## The design, as this story leaves it

```text
server/core/
  models.go         eight rows; the long price; a row's own-deployment mark; the pin's two new keys
  request.go        `Request` takes the pin, so its deployment reaches the wire
  seams.go          ModelRequest gains Deployment
server/adapters/model/
  openai.go         NEW   the second client
  model.go          its case; what both clients share; the redirect refusal
  live_test.go, testdata/   the second vendor's
server/config/config.go     two variables; a list of vendors; OpenAI's row; what an Azure address is
server/app/
  membermodel.go    one entry for each configured vendor; reports what each call used
  modeluse.go       NEW   the day's counts
  model.go          NEW   the tab's read
  write.go          the field `model` takes the two keys and seven refusals more; when the default is added
server/transport/console/   two routes; the Overview's row
server/cmd/instance/        wire builds up to two adapters; the parties in use follow the served pin
server/cmd/seamcheck/       one host; the route list
web/console/        ModelChoice.svelte, PersonaAndVoice.svelte, Overview.svelte, api.ts, unsaved, copy.json
server/transport/web/static/   rebuilt and committed
server/go.mod, go.sum       openai-go v3.66.0
README.md, docs/setup-guide.md, this file, sprint-status.yaml, deferred-work.md, the owner-queue file
```

Nothing else changes: no migration, no grant, no schedule entry, no governing document, no required check, no pack file, nothing in `voice` or the shells.

### Decisions

1. **One client for OpenAI and Azure, over Chat Completions.** `openai.NewChatCompletionService` with this tree's HTTP client, a base address and a key; `NewStreaming`.
   - **Why this interface and not Responses:** every piece of its stream names the model, and Microsoft's dated samples are of this one (fact 4). It keeps no state between calls. All four models support it. Nothing here uses tools, which is where the vendor steers to Responses.
   - **The body has these keys and no others:** `model`, `messages`, `max_completion_tokens`, `store`, `stream`, `stream_options`, `reasoning_effort` and `prompt_cache_options`.
     - `store` is always `false`. Left out, it follows a setting of the operator's project.
     - The system blocks are one `developer` message, first, with one text part for each block that is not empty. The conversation follows as `user` and `assistant`.
     - A block's cache mark is `prompt_cache_breakpoint` on its part, and `prompt_cache_options` is `{"mode": "explicit", "ttl": "30m"}`. "Explicit" stops the vendor adding a mark of its own on the member's last words, and then billing it as a cache write.
     - **Never sent:** `prompt_cache_key`, `prompt_cache_retention`, `safety_identifier`, `user`, `metadata`, `tools`. The vendor suggests a hashed member identifier for some of these, and AD-16 lets none out.
   - Effort is `reasoning_effort` in `core`'s three words. `ThinkingAdaptive` sends nothing more: these models reason unless told not to. `ThinkingOff` is `reasoning_effort: "none"`, in place of any effort, and only for a row with `thinking_off`.
   - Cost: the vendor's newest features come to Responses first. The SDK brings `coder/websocket` into the build unused, and the instance's binary grows from 28 to 39 MB.
   - Rejected: the SDK's `azure` package. It writes the older address with an API version, and brings Azure's sign-in libraries. Rejected: Responses for one address and this for the other: two clients to hold right.
2. **How a reply is read.** What 5.3 decided for the port holds word for word: pieces as they come, joined they are `Text`, space at both ends, `Stop`, a refusal's empty `Text`, the usage on an error. That code moves from `anthropic.go` to one place both clients use. For this vendor:
   - **The model's name.** The first name must be the one expected, and it must come before any text. A later piece with another name is `ErrModelMoved` too. **A piece with no name is not held to one, and everything else in it is still read:** Azure sends one first with its filter's results, and in its asynchronous mode the filter's verdict itself, `finish_reason: "content_filter"`, comes in a piece with no name.
   - **`finish_reason` ends a reply, and nothing else does.** `stop` is `end`; `length` is `length`; `content_filter` is `refused`; any other is an error. A stream without one is `ErrCutOff`.
   - Any `refusal` text makes the reply `refused`, and is never passed on.
   - **The usage comes last, in a piece with no choices.** `Uncached` is the prompt's tokens less those read and written, never under nought. If the piece is missing the reply stands and its cost is nothing: every word has already been said.
   - **A prompt that Azure's filter stops is a 400 with the code `content_filter`.** It is `refused`, with no text, no model and no usage, and not an error, as a refusal from the other vendor is.
   - `Stop` is never `context` here: too long a request is a 400 before the reply.
   - Cost: a lost usage piece is not counted against the ceiling.
3. **Errors, for both clients.** Named as 5.3's are, from the code or the status and never from the text: credential (401, 403); no credit left (`insufficient_quota`); rate limit (429); model or deployment not found (404); too long (`context_length_exceeded`); overloaded (500, 502, 503, 529); request refused (400); a redirect; other. The request's identifier is `x-request-id`, printed only if it is at most 128 letters, digits, `-` and `_`.
   - **No redirect is followed.** The adapter's one `http.Client` gets a `CheckRedirect` that returns `ErrRedirected`, which the adapter's error wraps so that `errors.Is` finds it. So fact 8 ends for both vendors: AD-4's list holds only if a listed host cannot pass a request on.
   - The time limits and the retries are 5.3's.
4. **The rows.** The four of fact 2 for OpenAI's own API, and the four of fact 3 for an operator's deployment, whose identifiers are the model and the date: `gpt-6.1-terra-2026-10-26`. All eight have caching, effort and thinking; `gpt-6.1-terra` and `gpt-6-luna`, in both forms, have `thinking_off`.
   - A row gains `OwnDeployment`, and `LongOver` with its four long prices as literals. `Cost` takes the long prices for the whole call when read, written and uncached input together pass `LongOver`. The three Claude rows have none.
   - **The window of these rows is 922,000,** the most a request may hold, so 3.6's budget is 461,000 tokens.
   - The four rows on OpenAI's API are the one published name, so a change of weights under that name is not seen: the residual FR-9 and AD-18 already record. A dated form, once published, goes into `Fuller`.
   - Cost: the Azure rows carry OpenAI's list prices, because Azure's were not read. The figure is the instance's estimate and the tab calls it one. The same holds for regional surcharges and an account's own discounts.
   - Not taken: the vendor's cyber models, which need a safety process of their own, and the models before these.
5. **The pin on an operator's deployment** (5.3's decision 11, built). `ModelPin` gains `Deployment` and `Upgrades`, and the file two keys, present together or not at all:

   ```json
   {
     "deployment": "mentor-coach",
     "model": "gpt-6.1-terra-2026-10-26",
     "upgrades": "off",
     "vendor": "openai"
   }
   ```

   - A row with `OwnDeployment` needs both, and any other row takes neither: the kind's check holds it, so CI does too. A file from before this story reads as it did. `deployment` is 1 to 64 letters, digits, `.`, `_` and `-`, a bound of this story's own. `upgrades` has one word, `off`: the operator's statement that the deployment is set to "Opt out of automatic model version upgrades".
   - 5.3's `Prompt.Request(model string, …)` becomes `Prompt.Request(pin ModelPin, …)`, since assertion 20 lets nothing else fill a request. The request carries the deployment as `ModelRequest.Deployment`, which goes to the wire as `model`. The reply must name the row's identifier (Ruling 4). The Anthropic client refuses a request that has one (`ErrRequest`).
   - Cost: a deployment opted out stops answering on the day its version is retired. `gpt-6.1-terra`'s is 26 October 2027.
6. **Configuration** (Ruling 2). `ModelConfig` becomes a list of one or two vendors, each with a name, an address, a key and `OwnDeployment`. The first is `INSTANCE_VENDOR`'s, which may now be `openai`.
   - `INSTANCE_SECOND_VENDOR_API_KEY` is optional and makes the other vendor configured. `INSTANCE_SECOND_VENDOR_ENDPOINT` without it is `ErrMissing`, naming the key.
   - The vendor table holds each vendor's whole default address: `https://api.anthropic.com` and `https://api.openai.com/v1`.
   - **An address is an operator's deployment when its host ends in `.openai.azure.com` or `.services.ai.azure.com`.** Its path must then be `/openai/v1`, with or without a last slash, and its vendor `openai`; if not, it is `ErrInvalid` at start. A regional address of OpenAI's own is an ordinary one.
   - Each configured vendor's host joins the outbound list, and the refusal of the supplier's domains names the variable it came from.
   - `services.ai.azure.com` joins the seam check's hosts.
   - Cost: Azure's separate national clouds are not known by name here, and so cannot be used.
7. **`MemberModel` holds one entry for each configured vendor:** the port, 4.1's `Party` and `OwnDeployment`. The pin picks the entry. No entry, or a pin with a deployment on an address that has none, or the reverse, is `ErrVendorNotConfigured`. The rest of 5.3's order stands, `MayServe` on every call included.
   - **It never tries a second entry** (Ruling 1).
   - What it reports after each call, whether or not it failed, is the pin and the response. `wire`'s function gives the cost to `Spend.Add` and the whole to the counts of decision 10.
8. **Choosing is the field `model`** of the one `Save`, as 5.3 leaves it, with seven refusals more.
   - **At step 2, on the value alone:** 5.3's four reasons, then `no_deployment`, `not_a_deployment` and `upgrades_not_off` for the two keys.
   - **At step 4, once the head is read.** A choice equal to the head's skips what follows, and step 6 answers `Unchanged`. Otherwise, in this order: `vendor_not_configured`, no key for it; `wrong_address`, a deployment's row on an ordinary address or the reverse; `terms_incomplete`, when the vendor differs from the head's and **the draft's** record for it is not complete, with the missing items; `model_too_small`, when the knowledge base is larger than the new model's budget, with both sizes in words. The last is asked only if 3.6 is merged.
   - The last two read what will be published together with the choice. The gate for a member stays `Served.MayServe`.
   - **The default is added only where Anthropic has a key.** Elsewhere a revision is stored with no pin until the operator chooses: `MemberModel` answers `ErrNoModel`, sign-up stays closed, and the tab says that no model is chosen. The default asks no terms, as 5.3 has it: a new instance must be able to store its first revision.
   - `Writer` is handed the configured vendors: name, party, `OwnDeployment`. It is never handed a key.
   - Cost: an operator may still remove a chosen vendor's record afterwards. 4.1's tab says what that does. A stored pin that has been superseded, saved again, answers `model_alias` and not `Unchanged`.
   - **Rejected: OpenAI's own default** where it alone has a key. FR-9 names one default, and a model the operator did not choose would spend their money.
   - **Rejected: asking the vendor at the save** (5.3's ruling 2, option B). A wrong key is still found when a member speaks. It is in "Owed" as a button.
9. **Two routes and the tab.** `GET` and `POST /v1/console/model`, each through `g.guard(` and for a signed-in operator.
   - **The read:** `{"revision_id", "chosen", "served", "vendors", "fallback"}`. `chosen` is the draft's pin and `served` the served one, or null, each with `superseded`. `vendors` has one row for each vendor the software knows: `vendor`, `configured`, `host`, `own_deployment`, `label` (4.1's, from the served records), `missing` (the draft's items), and `models`, the rows its address can use, each with its identifier, prices and size in words. `fallback` is `{"vendor", "state"}`, `state` being `none`, `no_terms` or `ready` by the draft's record: the configured vendor that the draft does not choose. It is null when the draft has no pin, or one whose vendor has no key: nothing runs that could be fallen back from. **No key, nor any part of one, is in it.**
   - **The save:** `{"parent", "vendor", "model", "deployment", "upgrades"}`, five JSON strings. It answers what a save answers, and `missing` or the sizes with the two refusals of step 4.
   - **The page.** `ModelChoice.svelte`, a second form in the Persona and voice tab with its own "save draft". A group of radio inputs for the vendor, each with its label in text; one that cannot be chosen is disabled, with the reason in words beside it. Then a group for the model, with its prices. Then, for a deployment alone, a text field and a checkbox. Nothing is chosen for the operator when they change vendor. 3.7's line that the model will come here leaves the page; the voice's half stays for 5.11.
   - **Draft copy,** each a row of `copy.json`, read under 3.1's lists:
     - "The model your mentor runs on. A change is a new revision: it is checked before it serves, and each member is asked to read who sees their words again." The second half only when the vendor changes.
     - "No model is chosen yet, so your mentor cannot answer. Choose one below." "There is no key for the vendor you chose, so your mentor cannot answer."
     - Where the draft's record is complete and the served one is not, the label still reads "Fixtures only" and the vendor can be chosen. 4.1's line stands beside it: "Complete in your draft. It takes effect when the draft is published and passes."
     - "Fixtures only: record its terms under Vendors and processors before members can use it." "No key is set for this vendor. Add one in your hosting, as {variable}."
     - "About ${input} for a million tokens in, ${output} out. A token is about half a word." "Above about {words} words in one request, this model costs about twice as much."
     - "Deployment name": "The name you gave the model’s deployment in your own Azure resource." "I have set this deployment to opt out of automatic model version upgrades."
     - "Fallback": "None. If your vendor stops answering, your mentor stops too. To have one, add a second vendor’s key in your hosting and record its terms." "{vendor} has a key, but its terms are not complete, so it could not take over." "{vendor} is ready. Your mentor does not switch by itself: choose it here and publish."
     - The flag of 5.3's superseded pin: "The vendor now publishes a fuller name for this model. Your mentor still runs. Choose the fuller one when you next publish."
     - The reasons, 5.3's four first: `model_unknown`, "This version of the software does not know that model."; `model_alias`, "This name can come to mean another model. Choose its full name."; `model_moving`, "This name moves to newer models. Choose one that does not."; `model_retention`, "This vendor keeps what is sent to this model, so it cannot be used here."; then `vendor_not_configured`, "There is no key for this vendor."; `wrong_address`, "This model is not offered at the address your instance uses."; `no_deployment`, "Give the deployment’s name."; `not_a_deployment`, "Use letters, digits, full stops, hyphens and underscores, 64 at most."; `upgrades_not_off`, "Turn automatic upgrades off for this deployment, then confirm it here."; `terms_incomplete`, "Its terms are not complete in your draft. Missing:"; `model_too_small`, "Your knowledge base is about {used} words, and this model has room for about {budget}. Remove a document or choose a larger model."
10. **What the model uses, on the Overview.** `app.ModelUse` keeps, for one UTC day in memory, for each pin: the calls, the four token counts and the cost. It is one mutex and a map, with the clock `Spend` uses, and it holds no member, session or time of a call.
    - The Overview's read gains `model`: `{"served": {"vendor", "model"} or null, "knowledge_words", "today": [{"vendor", "model", "calls", "input", "cached", "written", "output", "cost_micros"}], "since"}`. `since` is the later of the day's start and the process's.
    - The row "Model": the served model; then for each of today's, "{calls} calls, about ${cost} since {time}", "{input} tokens sent, {cached} of them read again at the lower price", "{output} tokens in replies". Then "What moves this: the model you choose, and the length of your knowledge base, now about {words} words, which goes with every reply." With no call: "No call today." And "A restart starts the count again. Your vendor’s bill is the true figure."
    - If 5.2's sum is there, it stays the total for the ceiling and this row sits under it.
    - "The console shows no per-member metric, no session counts per member and no return rates" (ux:170): these are the instance's calls. **Cost:** with a single member they are that member's.
    - Nothing of it is stored, logged or sent.
11. **Tests on the wire.** 5.3's way: `testdata/openai/*.sse` and two JSON errors, served byte for byte through the real client, with a line for each in the `README.md` there. A good reply with a comment line in it; one after an Azure opening piece; each `finish_reason`; a refusal before text and after; two cut-offs; an error event in mid-stream; an event that is not JSON; another model's name first and later; no usage piece; the 400 of a filter.
    - One stream has a filter's verdict in a piece with no name, after some text. One is a deployment's reply under the bare model name, which is `ErrModelMoved`.
    - `live_test.go` gains `LIVE_OPENAI_KEY`, and for Azure `LIVE_AZURE_KEY`, `LIVE_AZURE_ENDPOINT`, `LIVE_AZURE_DEPLOYMENT` and `LIVE_AZURE_MODEL`. Its tests become `TestLiveAnthropic`, `TestLiveOpenAI` and `TestLiveAzure`, each failing with a plain sentence when its variables are missing, so that one can be run alone. The first two make one call for each of their rows; Azure's makes one, to the deployment, for the row `LIVE_AZURE_MODEL` names. OpenAI's and Azure's also make one call twice with a marked block of over 1,024 tokens, whose second reading must report tokens from the cache. `-record` writes `testdata/recorded.sse` for Anthropic as 5.3 has it, `testdata/openai/recorded.sse` for OpenAI and `testdata/openai/recorded-deployment.sse` for Azure, and each is served through its own client if it is there.
    - Cost: until the owner runs it, nothing shows that these names answer as themselves.
12. **Who sees your words.** The function that lists the parties in use (4.1's decision 6) takes the model vendor from the pin it is given and that vendor's configured address: the served pin for 4.8's text and the gate; for the tab of records, the served pin's vendor and the draft's, so that while a switch is unpublished both show as in use. A configured vendor that is not chosen is **not** in use, and is not named to members. 4.1's tab lists it all the same, among the other records, so that its record can be made before it is chosen.
    - A served snapshot whose vendor has no key, or that has no pin, has no model vendor in use, so sign-up stays closed (4-8:196).

### The tests

| Package | Test | Holds |
|---|---|---|
| `core` | 5.3's `TestTheModelList` | the eight rows as literals, prices and long prices |
| `core` | 5.3's `TestTheRequestIsStripped` | gains a pin with a deployment, which reaches the request |
| `core` | 5.3's `TestCost` | at `LongOver` and one over; the long price on all four counts; a row with none |
| `core` | `TestADeploymentsPin` | both keys with an own-deployment row and with no other; each bound; `upgrades` with another word; a file without the keys reads; golden bytes for both forms |
| `core` | 5.3's `TestTheRequestsShape`, `TestCheckModelPin` | the new field; OpenAI's moving and unknown names |
| `config` | `TestTheVendors` | one vendor and two, in both orders; the second's address without its key; an Azure address with each wrong path, and for `anthropic`; a look-alike host, `x.openai.azure.com.example`; both hosts on the outbound list; a supplier's domain as the second address |
| `adapters/model` | `TestTheOpenAIBody` | for each row, each effort and thinking: the whole body as a literal, so its keys and its values: `store`, `mode`, `ttl`, `reasoning_effort` with `none`, the `developer` role, the cache mark's place, the deployment as `model` |
| `adapters/model` | `TestTheOpenAIReply` | decision 2 over every stream of `testdata/openai` |
| `adapters/model` | `TestTheOpenAIFailures` | each name of decision 3, with a planted sentence that must not appear in the error |
| `adapters/model` | `TestNoRedirectIsFollowed` | for both vendors: 307 and 302 to a second server, which sees no request |
| `adapters/model` | the two environment tests | the seven `OPENAI_*` variables planted |
| `adapters/model` | 5.3's tests of the port: streaming, cancelling, a failed `emit`, the checks before a call, a moved cache mark | run over both clients, from one table |
| `app` | `TestMemberModelPicksTheVendor` | each pin reaches its own port and never the other, a failing vendor's included; the two mismatches of address |
| `app` | `TestChoosingAModel` | each refusal, with no row stored; a complete record in the draft and not served is enough; a change of model within one vendor asks no terms; the head's own pin is `Unchanged` when its vendor has no key or no terms; the knowledge base one token over |
| `app` | 5.3's `TestARevisionNamesItsModel` | the default is added with Anthropic's key first, second or alone, and not with OpenAI's alone |
| `app` | `TestTheModelsUse` | two pins; midnight UTC; a failed call; the race detector |
| `transport/console` | `TestTheModelRead` | both vendors; the label from the served record and the missing items from the draft's, with a record complete in the draft alone; each state of the fallback, and null for no pin and for a pin with no key; no four characters in a row of either planted key are in the answer |
| `cmd/instance` | 5.3's `TestNoAccountValueReachesTheVendor` | over both vendors and a deployment |
| `cmd/instance` | `TestTheOverviewShowsTheModel` | AC 5: the served model and never the draft's; the words of the knowledge base; `since` after a start in mid-day |
| `cmd/instance` | the log scan (`logscan_test.go:143`) | the second vendor's key is planted too |
| `cmd/instance` | `TestATurnOnEachVendor` | AC 6: `Assemble`, `MemberModel`, the real adapter and a recorded stream, for Anthropic, OpenAI and a deployment; the text, the cost, the Overview's count |
| `cmd/instance` | `TestTheChoiceChangesWhoSeesYourWords` | AC 4: the text names the first vendor while the change is a draft, the second once it is served, and never the fallback; with OpenAI's key alone and nothing chosen there is no text; the tab of records shows both vendors in use while the change is a draft |
| `cmd/seamcheck` | the host test, the route list | the new host planted in `storage` |

## Settled by the record

- **No tools, ever,** and no web search (`ci/forbidden-dependencies.tsv:402-408`). 5.3's `TestNoToolsEverReachTheVendor` runs over this client too.
- **The SDK pin is v3.66.0** (spine:299), though later releases exist. Its module path ends in `/v3`.
- **Zero retention is a property of the operator's account.** The vendor grants it on request, and nothing in a reply shows it. The record of 4.1 is the operator's statement.
- **Colours, spacing and labels** are the console's own (`web/theme/tokens.css`); a status is text only (UX-DR15).

## Tasks / Subtasks

### Preconditions

- [ ] **P1.** `origin/main` holds this file and the code of Stories 5.3, 4.1, 3.7 and 4.8. `git config user.name` prints the machine account; both gates exit 0 on the tip. Read again there every name of theirs in this file, and every line cited in fact 9, 12 and 13.
- [ ] **P2.** Which of 3.6, 3.8 and 5.2 are merged. Without 3.6 there is no `model_too_small` and no `knowledge_words`; without 5.2 the cost goes to decision 10's counts alone; `coder/websocket` keeps the later version of the two.
- [ ] **P3.** The vendor's and Microsoft's pages of References, read again. A price, a date or an identifier that moved goes into the list with its date. If OpenAI now publishes a dated form of a row, the dated form is the row.

### Working rules

- One commit per group, files staged by name, the tree green at each. Every `go build` gets `-o "$SCRATCH/…"`. The static site is rebuilt and committed with the pages.
- Paths in anything committed are `$WT`, `$SCRATCH` and `$ARCH`. No key, and nothing shaped like one, in a test or a stream.
- No call to either vendor is made.
- Before the push: gofmt, vet with and without the `live` tag, `go test -race ./...` with a database, the web build and its type check, the seam check, denyscan and the boundary gate at the tip and over the range, and the forms scan, fired on a plant first.

### Group A — the list, the pin and the configuration (AC 1, 3)

- [ ] **A1.** The rows, the long price and `Cost` (decision 4). The sprint row reads `in-progress`.
- [ ] **A2.** The pin's two keys and `ModelRequest.Deployment` (decision 5).
- [ ] **A3.** The vendors in `config`, the seam check's host, README's rows (decision 6).

### Group B — the adapter (AC 1)

- [ ] **B1.** The SDK pin and `go mod tidy`, alone in a commit, with fact 7's reads checked again.
- [ ] **B2.** What both clients share moves to one place, with 5.3's tests still green; the redirect refusal (decision 3).
- [ ] **B3.** `openai.go`, its streams and its tests (decisions 1 to 3).
- [ ] **B4.** The live tests (decision 11).

### Group C — choosing (AC 2, 3, 4)

- [ ] **C1.** `MemberModel` over the vendors; `wire`; the parties in use (decisions 7 and 12).
- [ ] **C2.** The field's refusals and the tab's read (decision 8).
- [ ] **C3.** The routes and the page (decision 9). 4.1's tab lists a configured vendor that is not chosen.

### Group D — the Overview (AC 5, 6)

- [ ] **D1.** `ModelUse`, the Overview's read and its row (decision 10).
- [ ] **D2.** `TestATurnOnEachVendor`, `TestTheChoiceChangesWhoSeesYourWords`, the payload test over both.

### Group E — proofs and the record

- [ ] **E1.** The mutation table, by one script.
- [ ] **E2.** The walk, in a browser on a local development host, by 3.2's decision 18's scratch command with two vendors whose addresses are local servers, and a third run in which the command sets `OwnDeployment` on the second by hand, since no local address is an Azure one. Record what each showed: the tab with OpenAI's key alone and nothing chosen; with Anthropic's alone; with both; the second vendor "Fixtures only" and not choosable; its record completed under Vendors and processors, and the vendor then chosen; a deployment's two fields, each refused once; each state of the fallback; a model too small for the knowledge base; the Overview with no call and after some; the tab by keyboard alone.
- [ ] **E3.** README: the two variables, what `INSTANCE_VENDOR` now means, the three live tests. The setup guide: one paragraph on a second vendor and one on Azure, outside the table that `guide_test.go` reads.
- [ ] **E4.** `deferred-work.md`: dw:28, dw:129, dw:165 and the rest of dw:167 closed, this story's part of dw:496 closed; every line of "Owed" below.
- [ ] **E5.** The Dev Agent Record, the owner-queue file, status and sprint row `review`.

## Guards made to fail on purpose — the mutation table

**(a)** changes the product, and the named check goes red. **(b)** keeps the change and neuters the named assertion, and it goes green. Rows were reasoned, not run, when this was written; a row that behaves otherwise is corrected with what it showed.

| # | (a) Change | Expected red |
|---|---|---|
| 1 | the long price starts at `LongOver` instead of over it | `TestCost` |
| 2 | the long price is taken on the input alone | `TestCost` |
| 3 | an own-deployment row is read with no deployment | `TestADeploymentsPin` |
| 4 | `upgrades` takes any word | `TestADeploymentsPin` |
| 5 | an Azure host is found by `.openai.azure.com` anywhere in it | `TestTheVendors` |
| 6 | the second vendor's host is left off the outbound list | `TestTheVendors` |
| 7 | `store` is left out | `TestTheOpenAIBody` |
| 8 | the cache mode is left out, and `ttl` kept | `TestTheOpenAIBody` |
| 9 | the pseudonym is sent as `safety_identifier` | `TestTheOpenAIBody`, `TestNoAccountValueReachesTheVendor` |
| 10 | the client is made by `openai.NewClient` | the environment tests |
| 11 | a missing `finish_reason` is ignored | `TestTheOpenAIReply` |
| 12 | only the first piece's name is compared | `TestTheOpenAIReply` |
| 13 | a piece with no name is passed over whole | `TestTheOpenAIReply` |
| 14 | the bare model name passes for a deployment | `TestTheOpenAIReply` |
| 15 | the refusal's text is passed on | `TestTheOpenAIReply` |
| 16 | the filter's 400 is an error | `TestTheOpenAIReply` |
| 17 | the SDK's stream error is wrapped | `TestTheOpenAIFailures` |
| 18 | `CheckRedirect` is taken off | `TestNoRedirectIsFollowed`, its Anthropic half |
| 19 | a failed call is tried on the other vendor | `TestMemberModelPicksTheVendor` |
| 20 | the pin's deployment is not held to the address | `TestMemberModelPicksTheVendor` |
| 21 | the terms are not asked at the save | `TestChoosingAModel` |
| 22 | they are asked of the served records | `TestChoosingAModel` |
| 23 | the knowledge base is held to the old model's budget | `TestChoosingAModel` |
| 24 | the count does not start again at midnight | `TestTheModelsUse` |
| 25 | the read carries the key's last four characters | `TestTheModelRead` |
| 26 | the parties in use read the draft's pin for members | `TestTheChoiceChangesWhoSeesYourWords` |
| 27 | every configured vendor is a party in use | `TestTheChoiceChangesWhoSeesYourWords` |
| 28 | the default is added whatever keys there are | `TestARevisionNamesItsModel` |
| 29 | the label is read from the draft's record | `TestTheModelRead` |
| 30 | the Overview names the draft's model | `TestTheOverviewShowsTheModel` |

## Dev Notes

### Traps

- **`Err()` is nil after a cut-off, and after `[DONE]`.** The two cannot be told apart. Keep a flag that only `finish_reason` sets.
- **Do not use the SDK's accumulator.** The usage and the name are read from the pieces themselves, and `Text` is what was passed on.
- **`x.JSON.Usage.Valid()` tells a usage piece from a zero one.** Every other piece has a null there.
- **The reasoning counts against `max_completion_tokens`,** and is billed as output. A small bound gives `length` with no text, which is an error by 5.3's decision 3.
- **A cache mark under 1,024 tokens does nothing,** and says nothing.
- **The top-level `instructions` of the Responses API are never cached on the newest models.** That is one more reason the text goes in a message.
- **The SDK sends thirteen headers,** the operating system and Go's version among them. Hold them by name.
- **The SDK's own redirect refusal is the SDK's.** The test must fail for Anthropic without this story's line; for OpenAI it may pass without it.
- **Test the deployment through the adapter's `Config`,** with a local address: `config` knows Azure by its host, which no local server has.
- **`localhost` by name in the tests of `cmd/instance`:** 4.1 lets no address in numbers have a record.
- **Changing vendor asks every member to read step 5 again** (4-8:39-43, 4-8:187-189). Say so before the save, not after.
- **`GPT`, `openai` and `azure` may not stand in a port's type or name** (`server/cmd/seamcheck/layout.go:653`). `Deployment` may.

### Testing standards

- Every absence test has a planted control. Pins, prices, body keys and header names are literals in the tests, never read from the list they check.
- Every stream goes through the real client.
- 3.2's hold for the write path: database tests with none skipped, "nothing stored" proven by counting rows beside a control that stores, no JavaScript test runner.

### References

- [Source: epics.md:1119-1169] Stories 5.3 to 5.5. [Source: ARCHITECTURE-SPINE.md:84, :96, :160, :183, :200, :212, :254, :260, :271, :284, :299]
- [Source: prd:226-237, :510-511, :572-585, :792-803, :1040, :1330] FR-9, FR-48, FR-58, D-6a, NFR-6, Appendix C; its addendum:14-29. [Source: requirements file:341, :360, :424] CCR-37, CCR-39, CCR-46.
- [Source: EXPERIENCE.md:51, :159, :163, :165, :170-179]
- [Source: deferred-work.md:28, :129, :165, :167, :496] [Source: 5-3: decisions 1 to 12] [Source: 4-1: decisions 1, 2, 5, 6, 8] [Source: 4-8:168-196, :456] [Source: 3-6: decision 6] [Source: 3-7: decisions 8, 10] [Source: 3-8: decision 16] [Source: 5-2:196]
- OpenAI, read 25 December 2026, all under `developers.openai.com/api/docs/`: `models` and the page of each of the four; `pricing`; `guides/prompt-caching`; `guides/your-data`; `guides/reasoning`; `guides/streaming-responses`; `deprecations`. No shutdown date is listed for the four.
- Microsoft, read the same day, all under `learn.microsoft.com/en-us/azure/foundry/`: `openai/api-version-lifecycle`; `foundry-models/concepts/model-versions`; `openai/how-to/working-with-models`; `openai/how-to/reasoning`; `openai/how-to/prompt-caching`; `openai/concepts/abuse-monitoring`; `openai/concepts/content-streaming`; `openai/concepts/model-retirement-schedule`; `responsible-ai/openai/data-privacy`. **"For models first made available on or after January 15, 2027, Modified Abuse Monitoring will no longer be available."** The page keeps it for older models "for customers with an existing approval". So an operator who has none by that day may not be able to get one, and a later Azure row could not meet AD-18 by that road.

**Not stated on a page of OpenAI's:** that Chat Completions takes a cache mark, and that each of the four takes `low`, `medium` and `high` there. The first is in the SDK's types and on Microsoft's page; the second is said of `gpt-6.3-astra` by name and of the rest in general. The live test shows both.

## Owed to later stories

- **Story 5.5.** The caller of `MemberModel` with the served pin; what a member is told when the vendor fails, since no fallback takes over; effort and bound for each vendor's models, reasoning included.
- **Story 5.11.** The voice joins the tab, and the page's last line about what will come leaves it.
- **Stories 6.1 and 6.2.** `gpt-6.1-terra` and `gpt-6-luna` can have their reasoning off, which suits a classifier. A classifier on the other vendor is a second party in use, and is named to members.
- **Story 8.7.** The payload test over a list of vendors.
- **Stories 7.1, 12.1 and 12.2.** The judges need both vendors' keys in CI; a vendor not chosen is still configured here. The judge's list joins assertion 20's. The fixtures on both vendors are the evidence that a fallback is fit.
- **Story 11.3.** The setup walk asks for a second key and, for Azure, the resource's address; it can read whether modified abuse monitoring is on (`ContentLogging` is `false` in the resource's JSON).
- **Nobody yet.** A button that asks a vendor's list whether the chosen model is there, so that a wrong key is found before a member speaks. Azure's own prices.

## Dev Agent Record

### Agent Model Used

### Debug Log References

### Completion Notes List

### File List

### Change Log

- 25 December 2026: created by an unattended session under the owner's standing instructions of 24 December 2026, against 0f20ffd. Four rulings listed for the owner's read and each taken under delegation; no changeset; the owner-queue file started. Status ready-for-dev.
