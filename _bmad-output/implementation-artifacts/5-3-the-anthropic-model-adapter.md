---
baseline_commit: c6d264d
---

# Story 5.3: The Anthropic model adapter

Status: done

<!-- Created 25 December 2026 by bmad-create-story, in an unattended session, against c6d264d, which is `main` after Story 4.8's create step (#34). Every cite is against c6d264d unless it names the archive, a package or a URL; the archive is read at its own `main`, 0fe4d38.

Read by the session itself, with no extraction agents: epics:1079-1169; the spine's AD-2, AD-4, AD-12, AD-13, AD-16, AD-18, AD-20, AD-25, AD-27, AD-28, conventions and Stack; the archived PRD's FR-9, FR-37, D-10 and Appendix C; the archived changeset on the model identifier; the lines of Stories 2.1, 3.2, 3.4 to 3.8, 4.1, 4.2 and 5.2 that this one meets; `deferred-work.md`'s items for it; all of `server/adapters/model`, `server/core/seams.go` and `prompt.go`, and the parts of `config`, `app`, `cmd/instance` and `cmd/seamcheck` it touches; the vendor's pages named under References; the SDK's source at v1.75.0.

Tried in a scratch copy: the move of the SDK pin with `go mod tidy`, after which `go vet ./...` and the tests of `adapters`, `core`, `config` and `cmd/seamcheck` pass unchanged; the SDK's streaming call against a local server, fourteen ways (facts 4 to 6). Not tried: any call to the vendor. No key is held here.

Validation: one round, three read-only agents: one on the cites and quotes, one on the design against the code and the sibling stories, one on the vendor, the SDK and Go. About 315 claims checked; the story statement and the seven criteria were copied from epics.md by script and found exact. 30 findings, three of them made twice; 6 called outright wrong, one of them this line before it was filled. The other five: the rule for an IP address, which missed one with a full stop or a port after it; the tests in `cmd/instance`, which 4.1's rule on hosts would have failed; the default, which no test held to its value; what the forbidden rule in the tree names; and the count of recorded faults. All were taken. The new address rule was written and run on 38 texts. No second round was run, so no agent has re-checked the fixes: decision 1's order of reasons, decision 2's place in `Save` and `Change.Model`, decision 7's rule, the logger's lists, the recording's own file, and the tests and mutation rows that go with them. -->

**This file names no other business and not the owner** (D-15; CCR-59).

**How this file cites.** `epics:` `epics.md`; `spine:` the architecture spine; `prd:` the archived PRD; `dw:` `deferred-work.md`; `4-1:` and the like, a story file in this tree. Code is `path:line` under the repository root.

## Rulings taken under delegation — 25 December 2026

The owner's standing instructions of 24 December 2026 say that no session waits on a question. Four questions were the owner's. Each is set out under "For the owner's read" with every option's cost; here each is taken.

**Delegated ruling 1: which model identifiers are accepted.** Options: A, a short list this software holds; B, a rule on the identifier's shape; C, whatever the vendor's own list returns.
- **Taken: A.** **Why:** a shape cannot tell a pinned identifier from a moving one: `claude-opus-5-5` is pinned and `claude-haiku-4-5` is not. **For the owner:** a new model waits for a release of this software.

**Delegated ruling 2: when the vendor's own answer is checked.** Options: A, on every reply, before its first word is passed on; B, A and also a question to the vendor at each save and start.
- **Taken: A.** **Why:** it is the check that stands between a changed model and a member, and it costs no call.

**Delegated ruling 3: an email address or IP address that a member says or types.** Options: A, it is replaced in what goes to the vendor, and the record keeps the member's own words; B, it is sent as said; C, the turn is refused.
- **Taken: A.** **Why:** the criterion fails on an email or IP "in any model request". **For the owner:** the mentor cannot read an address back to a member. An address spoken as words ("jane at example dot com") is not recognised, and is sent.

**Delegated ruling 4: the three `INSTANCE_MODEL_*` variables.** Options: A, all three go now; B, the coach's goes and the other two stay; C, all stay as fallbacks.
- **Taken: A.** **Why:** the record already says they go in this epic (dw:167), nothing reads the other two, and a model changed by a variable is a change no revision holds. **For the owner:** if one is set on a deployed instance, take it off before this version is deployed.

## Rulings taken under delegation at the code review — 25 December 2026

The review ran on another model than the development's (Claude Fable 5.1), as the owner's standing rule asks. Where a finding left a choice, it was taken here.

**Review ruling 1: whose prices a reply from another model is billed at.** Options: A, the row of the model asked for, as developed; B, the row of the model that answered, and the asked row where it has none; C, no figure.
- **Taken: B.** **Why:** the vendor bills for the model that answered, and `Model` already names it. With Sonnet answering for Opus, A reported twice the bill. C would lose the floor the port promises.

**Review ruling 2: a way of thinking that is none of `core`'s.** Options: A, sent as nothing, so the model takes its own default, as developed; B, refused before the call with the word `thinking`, as an effort that is none of `core`'s is.
- **Taken: B.** **Why:** `prepare` holds a request to what the vendor "would take and answer in another way than the caller meant"; a silent default is that. Only `core`'s closed set reaches here, so B costs no caller anything.

**Review ruling 3: the record of a save that brings the default model.** Options: A, the record names the field's checks alone, as developed; B, it names the model file's `shape` check too.
- **Taken: B.** **Why:** the record already names that same run when a profile switch rechecks a stored model file; a file the save wrote and checked, left out, is a gap in the audit trail.

**Review ruling 4: the vendor client follows a redirect** (fact 8 of Story 5.4). Options: A, refuse it here with the standard library's `ErrUseLastResponse`; B, leave it to Story 5.4, whose decision 3 names `ErrRedirected`, its test and its mutation row.
- **Taken: B.** **Why:** the construction predates this story and 5.4's design is written; a line here would be rewritten there. **Cost:** until 5.4, an operator's endpoint that redirects could pass the key and a member's words to the host it names. The vendor's own host does not redirect, and nothing calls the member path before Story 5.5. It stands in `deferred-work.md`.

**Review ruling 5: Ruling 3's reach, widened once more.** An address of the sixth version straight after a label made of hex letters or digits alone (`added:2001:db8::1`, `bad:…`, `12345:…`) went out whole: the label joined the run, nothing touched it on the left, and the label rule did not fire. What follows each colon is now tried alone, whether or not a word touches the run. The choice is unchanged; the owner-queue file says so.

## For the owner's read

**Already settled by the record, so not put.**
- **The default is Claude Opus 5.5** (FR-9).
- **What a pinned identifier is,** and that a stored one which stops conforming is flagged and not stopped (the archived changeset of 28 September 2026).
- **A change of weights under one identifier is a recorded residual** (spine:204). The vendor now says in writing that it makes none (fact 2). That is its word, and nothing here can check it.

**Ruling 1: which identifiers** (AC 3; facts 1 to 3).
- **Option A (recommended): a list.** It opens with three: `claude-opus-5-5`, `claude-sonnet-5-5` and `claude-haiku-4-5-20251001`. **Cost:** a new model needs a release. An operator whose vendor retires a model waits for one too, unless another row serves.
- **Option B: a rule on the shape.** **Cost:** it takes `claude-haiku-4-5` or refuses `claude-opus-5-5`; no pattern does both. Prices, and what each model accepts, would still need a list.
- **Option C: the vendor's list.** **Cost:** a call and a key before a save, and the answer can change under a stored revision. CI holds no vendor key, so CI could not check a revision.

**Ruling 2: when the answer is checked** (AC 3).
- **Option A (recommended): every reply, before its first word.** **Cost:** a model that moved is found when a member speaks, and that member hears nothing.
- **Option B: also at each save and start.** **Cost:** saving would need the vendor to be up, and so would starting. It could join Story 5.4's tab as a button.

**Ruling 3: addresses in a member's words** (AC 5; fact 9).
- **Option A (recommended): replaced.** The vendor sees `[email address]` or `[IP address]`. **Cost:** as above. Four numbers of 0 to 255 with dots between them are replaced too, a version number among them. The operator's own material is not touched: a support address in the knowledge base is the operator's to publish.
- **Option B: sent.** **Cost:** AC 5 would hold for the account's data and not for the conversation, against "Identifiers are stripped before any call" (prd:235).
- **Option C: refused.** **Cost:** a member who mentions an address is not answered.

**Ruling 4: the variables** (AC 3; fact 8).
- **Option A (recommended): all three go.** **Cost:** until Story 5.4's tab, an operator has the default and no way to choose. Stories 6.1 and 6.2 give the classifier and the escalation their own place.
- **Option B: only the coach's goes.** **Cost:** two variables nothing reads, one with a default this story's own rule refuses.
- **Option C: fallbacks.** **Cost:** two sources for one answer, and a change of model with no revision and no CI run (CCR-46).

## What the tree holds that the acceptance text assumes

**Read again on 25 December 2026 at 3891fe4, where development began.** On `main`: 3.4, 3.5, 3.6 and 4.1. Not on it: 3.8 and 5.2. There were 19 seam assertions. So of fact 11, what this story builds on was there, under the names it gives; `Served.MayServe` takes a `core.Party`. 3.6 had put the windows of four models in `config`, with `CoachWindow`. The line numbers below are c6d264d's.

1. **One default conforms and one does not.** The vendor: "Every Claude model ID is a pinned snapshot, including the dateless IDs used from the 4.6 generation on", and "For models before the 4.6 generation, the alias is a convenience pointer that resolves to the dated ID" (Models overview). So `claude-opus-5-5` passes, and `claude-haiku-4-5`, today's classifier default (`server/config/config.go:141`), is refused for `claude-haiku-4-5-20251001`. → decision 1.
2. **The vendor promises the pin:** "Anthropic does not update the weights or configuration of an existing model ID" (Model IDs and versioning). The same page says the serving infrastructure may change.
3. **Models of one vendor differ.** Read 25 December 2026:

   | Identifier | Input | Cache write, 5 min | Cache read | Output | Adaptive thinking | Thinking off | Effort | Window |
   |---|---|---|---|---|---|---|---|---|
   | `claude-opus-5-5` | $4 | $5 | $0.20 | $20 | yes | refused | yes | 1M |
   | `claude-sonnet-5-5` | $2 | $2.50 | $0.10 | $10 | yes | refused | yes | 1M |
   | `claude-haiku-4-5-20251001` | $1 | $1.25 | $0.10 | $5 | no | yes | no | 200K |

   Prices are US dollars for a million tokens. "Refused" is a 400 from the vendor. Sonnet 5.5 has a third setting that thinks only between tool calls; nothing here offers it. The adapter reports the same three capabilities whatever the model (`server/adapters/model/model.go:165`). Fable 5, 5.1 and 5.2, Mythos 5, 5.1 and 5.2, and Opus 5.6 need 30-day retention, which the instance may not use: "every model call requires zero data retention" (`server/config/config.go:257-258`). The rule in the tree names `fable-5` alone (`:264-266`). → decisions 1 and 4.
4. **The adapter does not stream** (`model.go:132-139`). It makes one request and hands the reply over whole. The SDK's streaming call gives the answering model and the input tokens in its first event, before any text.
5. **A reply that was cut off looks finished.** When the stream closes early, in the middle of the text or just before its last event, `Next()` answers false and `Err()` answers nil. An empty body, and text before the first event, do the same. A dropped connection does give `unexpected EOF`. → decision 3.
6. **An error in mid-stream carries status 200,** so `describe` (`anthropic.go:245`) would call an overloaded vendor "failed (200)". Its `Type()` is `overloaded_error`. The error's text holds the vendor's whole message. An error event that is not JSON is quoted whole, and any other such event by one character. Before the reply begins the SDK tries three times, so today's ten-minute wait for a header (`anthropic.go:272`) can be thirty. → decisions 3 and 5.
7. **No production code builds a model request, or calls the model.** `Assemble` returns a `Prompt`; `core.ModelRequest` is filled only in the adapter's tests. `wire` builds the adapter and nothing uses it (`server/cmd/instance/wire.go:15`). → decisions 6 and 8.
8. **The model is a variable, not a revision's.** `INSTANCE_MODEL_COACH`, `_ESCALATION` and `_CLASSIFIER` (`config.go:336-347`; `README.md:176-178`) are checked against one fragment, `fable-5`. The rule stands twice, in `config` and in the adapter, with "change both together" (`model.go:66-68`; dw:121). → decisions 1, 2 and 9.
9. **Assembly takes the member's words as they are.** `PromptInput.Conversation` goes to the wire unread, and `TimeOfDay` is the client's own string (`server/core/prompt.go:62`, `:78`). The test on identity reads field names at the top level only (`model_test.go:138`; dw:147). → decision 7.
10. **Six faults are recorded for this story:** an empty reply that is no refusal comes back as silence; a full context window is not marked; an empty block drops its cache marker; no bound, no conversation or a leading mentor turn reach the vendor as a bare 400 (dw:145); a failed `emit` loses the usage (dw:146); cancelling a call in flight is not tested (dw:147). → decisions 3 to 5.
11. **What it builds on is not on `main`.** 4.1's `Party`, `Served.MayServe` and the parties in use; 3.5's configuration file, its path table and its `Served`; 3.4's `Snapshot`. Each name is **to be read again on the merged tree** (task P1). 5.2's `Spend.Add` takes millionths of a US dollar (5-2:196). 3.6 keeps a model's window in `config` (3-6:226), and 3.8 refuses an unknown `INSTANCE_` variable (3-8:247).
12. **CI counts a skipped test as a failure** where `testran` reads the run. A tagged file is seen by no job unless one vets it, as `ci.yml:580` does for `egressplant`. → decision 10.

## Story

As an operator,
I want my mentor's model behind the model port, pinned to an identifier that names one model version (the vendor's dated identifier where one is published; never one it resolves to another or documents as moving), called synchronously and sent the minimum,
So that a vendor-side change never reaches my members untested, and no member identifier ever reaches a vendor.

## Acceptance Criteria

As the epics give them (epics:1127-1135; the story statement is epics:1121-1123). The numbering is this file's own. Each criterion drops the epics' "Then" or "And", opens with a capital and ends with a full stop. No other word differs.

**Given** the `Model` port from Story 2.1
**When** the Anthropic adapter is implemented with `anthropic-sdk-go` v1.75.0

1. **AC 1.** It streams replies synchronously and uses no batch API (FR-9; AD-18).
2. **AC 2.** Caching, effort and thinking are reported as capabilities, never vendor-named fields, and callers see only the port (FR-9; AD-2).
3. **AC 3.** The model is pinned in the revision to an identifier that names one model version (the vendor's dated identifier where one is published), and an identifier the vendor publishes a fuller form of, resolves to another, or documents as moving is refused (FR-9; CCR-46).
4. **AC 4.** The default coach model is Claude Opus 5.5 as a pinned identifier (FR-9).
5. **AC 5.** Model requests are built only by `core` prompt assembly from permitted inputs, and a payload test fails on a member identifier, pseudonym, email or IP in any model request (FR-9; AD-16; CCR-37).
6. **AC 6.** The adapter serves members only when the vendor's processor terms record is complete (Story 4.1); otherwise it may judge fixtures only (AD-18).
7. **AC 7.** Adapter tests use a recorded fake of the vendor, and a live smoke test runs only with an operator key present.

**How each is read here.**
- **AC 1.** "Synchronously" is one request answered on its own connection while the caller waits.
- **AC 3.** Three times: a save refuses; a snapshot whose file names an unknown identifier is refused, in CI too; and each reply is checked before its first word (Ruling 2). "Documents as moving" is read from the vendor's pages into the list, by a person, on the list's date.
- **AC 5.** The four kinds are looked for in the whole request: address, headers and body. Those four are the account's own values. Ruling 3 covers what the member says.
- **AC 6.** "Serves members" is any call that carries a member's words. Judging fixtures carries none, and is built in Stories 7.1 and 12.2.
- **AC 7.** "Recorded" is, for now, written by hand from the event streams the vendor publishes, and labelled so: there is no key here to record with. The live test can write a true recording beside them (decision 10).

## The design, as this story leaves it

```text
server/core/
  models.go         NEW   the list of models; ModelPin; KindModel, its check, form and reader; Cost
  request.go        NEW   Prompt.Request, the one place a ModelRequest is built; the address stripping
  seams.go                ModelResponse gains Stop and CostMicros and loses Truncated; one capability more
  kinds.go, manifest.go   the kind; the path configuration/model.json
server/ports/ports.go     Capabilities takes the model
server/adapters/model/
  model.go                no default model, no forbidden list of its own; the request's checks; the time limit
  anthropic.go            the streaming call; errors by type; what each model accepts
  live_test.go      NEW   //go:build live
  testdata/         NEW   event streams, and a README that says where each came from
server/app/
  membermodel.go    NEW   MemberModel, the one way to call a model for a member
  write.go                the field `model`; a revision always names its model
  served.go               the served pin
server/config/            the three model variables, their defaults and the fragment rule go
server/cmd/instance/      wire builds a MemberModel; the flag at start; logger.go's two lists
server/cmd/seamcheck/     assertion 20; `net/netip` joins core's imports; the scratch port
server/go.mod, go.sum     the SDK at v1.75.0
.github/workflows/ci.yml, server/cmd/requiredchecks/workflow_test.go   one vet line
README.md, this file, sprint-status.yaml, deferred-work.md, the owner-queue file
```

Nothing else changes: no route, no screen, no migration, no log row, no required check, nothing in `voice` or the shells.

### Decisions

1. **One list of models, in `core`.** A row holds the vendor, the identifier, the capabilities, the window, the four prices and `Fuller`, the identifier that replaces it, empty for a row that conforms. The list carries the date it was read. It opens with fact 3's three; newer ones exist, and join when a story reads their pages.
   - `CheckModelPin(vendor, model)` answers nothing or one reason word, asked in this order: `model_retention`, for one that holds `fable-`, `mythos-` or `opus-5-6`; `model_alias`, for one in a short table of known aliases, which gives the fuller form and opens with `claude-haiku-4-5`; `model_moving`, for one that ends in `-latest`; `model_unknown`, for one with no row; and `model_alias` again, for a row with `Fuller`. Case and outer spaces are ignored in choosing the reason. **Only the row's exact string passes.**
   - **A row is never removed.** If the vendor later publishes a dated form, the row gains `Fuller`: a new save of it is refused as `model_alias`, a stored revision still reads and serves, and the publisher logs `model_pin_superseded` with the identifier each time it begins to serve one (`server/app/pass.go`, `serve`). `logger.go` drops any message and key it does not know, so both join its lists (`server/cmd/instance/logger.go:12`, `:37`). Before 3.4 nothing is served and nothing is logged.
   - It sits in `core` because a save, CI and the adapter all ask it. The seam check's rule on vendor names binds the ports and their types (`server/cmd/seamcheck/layout.go:27`), and this file declares neither.
   - Cost: `core` names a vendor's models and prices, and a price change needs a release.
   - Rejected: the list in the adapter, with a predicate passed in. CI's check of a snapshot would have to build an adapter.
2. **The pin is a file of the revision:** `configuration/model.json`, kind `model`, written by the one `Save` as the field `model`, whose value is a vendor and an identifier.

   ```json
   {
     "model": "claude-opus-5-5",
     "vendor": "anthropic"
   }
   ```

   - `Change` gains `Model *core.ModelPin`, and `fits` its case. An empty vendor or identifier is refused: a pin is changed and never cleared. A save records the check `shape` alone, and so does 3.5's profile switch for this file. `change_kind` is `configuration`.
   - The reader is strict, as 3.5's is. `CheckSnapshot` refuses an identifier with no row.
   - **A revision always names its model.** When `Save` stores a snapshot that has no such file, it adds the default, `DefaultCoachModel`. The place is after the test for an unchanged save: the file joins `files` and `draft.Written`, `ContentHash` is made again, and only then `RevisionID` (`server/app/write.go`, `Save`). The checks record then names that file's `shape` check beside the field's own (review ruling 3). So a later release with another default moves no instance: the operator changes the model, and CI runs on it.
   - A served snapshot from before this story has no pin. `MemberModel` refuses it as `ErrNoModel`; the operator's next save that changes anything, once published, mends it.
   - No route takes the field and no tab shows it: both are Story 5.4's. Its four reason words go to 5.4's copy, unless a test of 3.2's holds every reason to a copy row, and then they come here.
   - Cost: the first save after this story stores a file the operator did not touch, and the tests of Epic 3 that list a revision's files gain a line.
   - Rejected: "no file means the default", as 3.8 has it for limits. The model would then change with a release and no revision.
3. **The call streams.** `Messages.NewStreaming`, read event by event, with the SDK's `Accumulate` for the totals.
   - **The first event must name the model that was asked for.** Another name is `ErrModelMoved`, and nothing is passed on. Text before that event is an error.
   - **Each piece of text goes to `emit` as it comes.** Space at the head of the reply is dropped, and space at the end is held until more text follows. **The pieces joined are `Text`, byte for byte.**
   - **Only the vendor's last event ends a reply.** A stream that closes without `message_stop` is `ErrCutOff`.
   - `Stop` says how it ended: `end`, `length`, `context` or `refused`. `length` and `context` with no text, `end` with no text, and any other reason are errors.
   - **A refusal has an empty `Text`, whatever was passed on before it.** The caller drops what it has. AD-25's filter sits between the two (spine:242), and Story 5.8 must stop speaking.
   - **An error after the first event comes back with the model, the usage and the cost so far.** So does an error from `emit`, which ends the call. The vendor sends the output count at the end, so that figure is a floor. The cost is at the prices of the model that answered, and at the asked model's where the answering one has no row (review ruling 1).
   - The port's sentence on `emit` is rewritten to say all this.
   - Cost: a caller may have passed on half a reply when the call fails. Holding the text until the end would undo the streaming.
4. **Capabilities are per model.** `Capabilities(model string)`, answered from the list. `thinking` means adaptive thinking; a new one, `thinking_off`, means it can be turned off. An effort or adaptive thinking that the model does not take is left out of the request, as the port says. `ThinkingOff` on a model without `thinking_off` is refused before the call: leaving it out would let the model think, and be slow, unseen.
   - Cost: a port method changes. Nothing outside the tests and the seam check's scratch module calls it.
5. **Checks before the call, and names for its failures.**
   - `ErrRequest`, with a fixed word, for: no model or one with no row; a bound under 1; no conversation once empty turns are dropped; a first or last turn that is not the member's; more than four cache markers, the vendor's limit; an effort that is none of `core`'s; a way of thinking that is none of `core`'s (review ruling 2); thinking off, for a model that cannot. A call whose context had ended before any of this is refused with the context's error wrapped, so that every error of the adapter's says where it is from.
   - **An empty block's cache marker moves to the last block before it that is not empty.** If none is before it, it is dropped.
   - **No error carries the vendor's text.** A vendor error is named by its type, or by its status when it has no type, with the request's identifier: credential, rate limit, overloaded, model not found, request refused, other. When the caller's context has ended, its error is wrapped, so `errors.Is` finds it. That is asked of the context and not of the error, because a vendor that is slow to send a header makes an error that also says it is a deadline's. Anything else gives its Go type and no more.
   - **A connection that drops after the reply began is `ErrCutOff`,** whatever the protocol calls it. HTTP/2, which the vendor speaks, has an error type of its own for a reset.
   - **A pause of more than ten seconds that the vendor asks for is not waited for.** The SDK sets no bound on `Retry-After`, so one long pause would use up the whole call, and the rate limit's name would be lost.
   - The wait for a header is 60 seconds (`TestTheModelTransportIgnoresProxyVariables` holds today's ten minutes, `environment_test.go:105`), and the retries are set to 2 in words, so that a new SDK cannot move them. A whole call, retries included, ends at five minutes, for a stream that goes quiet. Story 5.5 sets a member turn's own, shorter limit through the context.
   - Cost: a fault in the vendor's reply is harder to read from the log. The request's identifier finds it in the vendor's console.
6. **A request is built in one place,** `Prompt.Request(model string, with CallSettings) ModelRequest`. `CallSettings` is the bound, the effort and the thinking. **Seam assertion 20** holds three things in files that are not tests:
   1. `core.ModelRequest` is named only in `ports` and `adapters/model`, and built in neither;
   2. `ports.Model` is named only in `adapters/model` and `app/membermodel.go`. A judge joins the list by name, in the story that builds it;
   3. nothing selects `Batches`, or a batch service made by itself (`NewMessageBatchService`).

   Beside the first two: nothing but `app/membermodel.go` calls `Request` with two arguments, since a holder of the adapter could hand it the result and name no type; nor holds it as a method value, nor calls the method expression `core.Prompt.Request` with three (the review's addition); `core` and `ports` are not dot-imported; and the adapter package is imported by `cmd/instance/wire.go` alone among files that are not tests, so no other file can hold the adapter by its own type (the review's addition). What the assertion still does not see is in `deferred-work.md`.

   `registeredAssertions` goes from 19 to 20 (`server/cmd/seamcheck/main.go:720`), or one past whatever it is by then.
7. **Addresses are taken out in `Request`,** from every turn of the conversation, the time band's line included. The stored record is written from the member's own words and never from the request.
   - **An email address** is a run of letters, digits and `` .!#$%&'*+/=?^_`{|}~- ``, an `@`, and a host with a dot in it. The curly apostrophe that phones write is one of the marks.
   - **An IP address** is found in a run of hex digits, dots and colons that holds a digit. Dots are trimmed from both ends, and one colon where there are not two. If no letter or digit touches what is left and `netip.ParseAddr` accepts it, it is replaced, with any `%zone` after it. If not, each group of numbers joined by dots inside the run is tried alone, which finds `10.0.0.1:8080`.
   - **A label can run into the address:** in `IPv6:2001:db8::1` the 6 is a hex digit, and in `Node:fe80::1` the d and the e are; in `added:2001:db8::1` the whole label is. So when a letter or digit touches the run on its left, or the run is not one address whole, what follows each colon is tried alone, and the first that is an address stands (review ruling 5).
   - **Each number of a version 4 address may be filled out with zeros,** as routers show them: `192.168.001.010`. `netip` refuses those, so the zeros are taken off first.
   - This was tried on 38 texts: a full stop, a port, `IP:` before it, brackets, both versions and a zone are found; `10:30`, `10:30:15`, `25.12.2026`, `1.2.3`, `1.2.3.4.5`, `std::vector` and `::` stay.
   - `net/netip` does no I/O and joins the list at `layout.go:246`.
   - The system blocks are left alone (Ruling 3). FR-37's "with identifiers stripped" for the knowledge base is Story 5.5's to read.
   - Cost: Ruling 3's.
8. **`app.MemberModel` is the only way to a model for a member.** It is made of the port, `Served`, the vendor as a `core.Party`, and a function that takes a cost.

   ```go
   func (m *MemberModel) Stream(ctx context.Context, pin core.ModelPin, p core.Prompt, with core.CallSettings, emit func(core.ModelChunk) error) (core.ModelResponse, error)
   ```

   - In order: no pin is `ErrNoModel`; a pin whose vendor is not the configured one is `ErrVendorNotConfigured`; `Served.MayServe(party)` is asked **on every call**, and a no is `*MayNotServe` with the missing items; then the request, the call, and the cost, reported whether or not the call failed.
   - It takes a `Prompt` and never a request, so no caller can hand it one. The pin is the caller's, from the snapshot its session began with (3-4:497). The terms are those served now, so a vendor whose record is withdrawn stops at the next turn.
   - `wire` returns it in place of the adapter, so nothing in `cmd/instance` holds the bare port. The party is 4.1's, from the one function that lists the parties in use.
   - **The cost goes to 5.2's `Spend.Add`.** If 5.2 is not on `main`, `wire` passes a function that drops it, and `deferred-work.md` gives 5.2 the line.
   - `Served.Model() (core.ModelPin, bool)`, or the same on 3.4's `Snapshot`.
   - Cost: a development build needs a complete terms record as well.
9. **The variables go** (Ruling 4), with their three defaults, `ForbiddenCoachModelFragments`, `IsForbiddenCoachModel` and `ErrForbiddenModel` in `config`, and the adapter's own copy. The rule then has one home, which dw:121 had left to Story 5.4. `INSTANCE_CLASSIFIER_TIMEOUT_SECONDS` stays.
   - If 3.6 is on `main`, its window moves to the list, and its budget reads the draft's pin, or the default's row when there is none.
   - If 3.8 is not, a variable still set is ignored in silence. The owner-queue file says to take it off.
10. **Tests on event streams, and one live test.**
    - `testdata/*.sse` are served byte for byte by a local server, through the real client: a good reply with a ping and an unknown event in it, a refusal before any text and one after, each stop reason, a cut-off in two places, an overloaded vendor in mid-stream, an event that is not JSON, and another model's name.
    - `live_test.go` has the build tag `live` and reads `LIVE_MODEL_KEY`. Without the key it fails and says so: whoever asks for the tag asks for the call. For each row it asks the vendor's model list for the identifier, and makes one call of at most 1,024 tokens, since thinking counts against the bound; each must answer as itself. It also asks the list for `claude-haiku-4-5`, which must answer with the dated form. `-record` writes the first reply to `testdata/recorded.sse`. A test serves that file if it is there, and holds only that its pieces join to its `Text` and that it ends well: the hand-made streams keep their planted events.
    - No job runs it. The `vet` job gains `go vet -tags live ./adapters/model`, so that it goes on compiling, and `checkingLines` gains the line (`workflow_test.go:249`).
    - Cost: until the owner runs it, nothing shows that `claude-opus-5-5` answers as itself.
11. **The pin on an operator's own deployment,** which FR-9 leaves to this story (prd:232), for Story 5.4 to build. On Azure it is three things together: the file names the vendor's dated identifier, and beside it the deployment's name; the deployment is set to "Opt out of automatic model version upgrades"; and each reply's model name must be the dated identifier, as in decision 3. That option is for Azure's standard deployments; its provisioned ones are managed another way, for 5.4 to read. The second is the operator's statement, because the instance holds no credential for Azure's management interface. The third would find it untrue. That Azure's replies carry the dated name is not checked here.
12. **Cost in one figure.** `CostMicros` is millionths of a US dollar, rounded up, from the row's prices and the four counts. The vendor does not bill some refusals made before any text, so the figure can be a little high there. `ModelUsage` keeps its four. FR-9 forbids "a vendor-specific column" in the session's metrics (prd:229), so Story 5.5 writes neutral ones.

### The tests

| Package | Test | Holds |
|---|---|---|
| `core` | `TestTheModelList` | the three rows as literals, prices and all; no row needs 30-day retention; `DefaultCoachModel` is the literal `claude-opus-5-5` (AC 4), with a row and no `Fuller` |
| `core` | `TestCheckModelPin` | each reason with two cases or more, in upper case and with spaces round it too; `CLAUDE-OPUS-5-5` and ` claude-opus-5-5` do not pass; another vendor's row is `model_unknown` |
| `core` | `TestASupersededPin` | with `Fuller` set on a row, a check refuses it and `CheckSnapshot` reads it |
| `core` | `TestCost` | each price alone, all four together, rounding up, nothing for nothing |
| `core` | `TestTheRequestIsStripped` | addresses at the start, middle and end of a turn, and decision 7's 38 texts; two in one turn; the system blocks are unchanged byte for byte; the input is not altered; the review added an address behind a label of hex letters or digits alone, three ways, and two texts that only look like one |
| `core` | `TestTheRequestsShape` | every field of `PromptInput`, `CallSettings` and `ModelRequest`, at every depth, is on a list; a field added to `Exchange` or `Block` is seen |
| `core` | 3.5's path-table and reader tests | gain the row |
| `adapters/model` | `TestAReplyStreams` | the pieces arrive before the vendor has finished; joined they are `Text`; space at both ends |
| `adapters/model` | `TestAnotherModelsAnswerIsRefused` | `ErrModelMoved`, no `emit`, the name that answered, the cost at its prices, and at the asked model's for a name with no row |
| `adapters/model` | `TestAReplyThatWasCutOff` | both places, an empty body, a dropped connection; usage kept |
| `adapters/model` | `TestHowAReplyEnds` | each stop reason, with text and without |
| `adapters/model` | `TestARefusalInMidReply` | `Text` empty, `refused`, usage kept, no error |
| `adapters/model` | `TestVendorFailuresAreNamed`, `TestAVendorErrorDoesNotCarryTheMemberTurn` | gain the errors in mid-stream, planted with a sentence that must not appear |
| `adapters/model` | `TestStreamHonoursCancellation`, `TestAnEmitErrorIsReturned` | gain a cancel after the first piece, within a second; the usage |
| `adapters/model` | `TestRequestsRefusedBeforeTheCall` | each word of decision 5, `thinking` among them, and the server saw no request |
| `adapters/model` | `TestAnEmptyBlocksMarkerMoves` | in the middle, at the end, at the start |
| `adapters/model` | `TestCapabilitiesPerModel`, in place of `TestCapabilitiesReportsAllThree` | AC 2: each row's set as a literal; an identifier with no row has none |
| `adapters/model` | `TestWhatEachModelIsSent` | for each row, each effort and thinking: the body's keys, and no others |
| `adapters/model` | `TestTheAddressAndTheHeaders` | one path, `/v1/messages`; the headers are a literal list |
| `app` | `TestMemberModelRefuses` | each refusal in order, with the port never called; a record withdrawn between two calls |
| `app` | `TestTheCostIsReported` | after a reply, a refusal and a failure; the figure from the list |
| `app` | `TestARevisionNamesItsModel`, `TestTheChecksRecordNamesWhatRan` | the default added once, inside the stored content hash; not to an unchanged save; a stored pin is kept when the default differs; the save's record names the default's check |
| `app` | `TestAModelIsSaved` | the bytes, the path, `change_kind` `configuration`, the checks record; each reason word; an empty value |
| `cmd/instance` | `TestNoAccountValueReachesTheVendor` | AC 5, below |
| `cmd/instance` | `TestTheMemberModelIsWired` | with no terms record the vendor's server sees no request; with one it does |
| `cmd/instance` | `TestASupersededPinIsLogged` | the message and the identifier reach the log's output |
| `cmd/seamcheck` | `TestModelCalls` | each of the three limbs, planted; a test file is not read; a method value, the method expression and a parenthesised method of `Request`; the adapter imported outside its wiring; the standard library's `Request` passes |

**The payload test.** One member's four values, planted where a careless line would find them: in the context the call is given, beside the conversation, and, for the email and the IP, in the member's own words. The call goes `Assemble`, `MemberModel`, the real adapter, a local server that keeps the request line, every header and the body. None of the four may be found, as written, in base64 or percent-encoded. **In both tests of `cmd/instance` the endpoint is written `http://localhost:<port>`,** and the terms record's host is `localhost`: 4.1 lets no address in numbers have a record. **Its control** builds the same request by hand with each value in it, and must find all four. A list of literals holds the body's keys: `model`, `max_tokens`, `messages`, `stream`, `system`, `thinking`, `output_config`.

## Settled by the record

- **No tools, ever.** The comment and `TestNoToolsEverReachTheVendor` stay.
- **Only `config` reads the environment,** and the SDK is told to read none (`option.WithoutEnvironmentDefaults()`). Without that, v1.75.0 takes its address, key, token, profile, federation settings and headers from the environment, and a profile from the home directory. `TestTheSDKTakesNoAddressOrKeyFromTheEnvironment` and its neighbour stay, and gain any variable of `client.go` they lack (dw:164).
- **The SDK pin is v1.75.0** (spine:298), though later releases exist, a second major version among them.
- **Sessions open only in a `dev` build** until Epic 6 closes (epics:1081).

## Tasks / Subtasks

### Preconditions

- [x] **P1.** `origin/main` holds this file and Story 4.1's code. `git config user.name` prints the machine account; both gates exit 0 on the tip. Read again there every name of fact 11.
- [x] **P2.** Which of 3.4, 3.6, 3.8 and 5.2 are on `main`: decisions 2, 8 and 9 differ by it. How many seam assertions there are.
- [x] **P3.** The vendor's three pages of References, read again. If a price or a rule has moved, the list takes the new one with its date.

### Working rules

- One commit per group, files staged by name, the tree green at each. Every `go build` gets `-o "$SCRATCH/…"`.
- Paths in anything committed are `$WT`, `$SCRATCH` and `$ARCH`. No key, and nothing shaped like one, in a test or a stream.
- No screen changes, so no browser walk. No call to the vendor is made.
- Before the push: gofmt, vet with and without the tag, `go test -race ./...` with a database, the seam check, denyscan and the boundary gate at the tip and over the range, and the forms scan, fired on a plant first.

### Group A — the list, the pin and the request (AC 3, 4, 5)

- [x] **A1.** `models.go` and its tests (decisions 1 and 12). The sprint row reads `in-progress`.
- [x] **A2.** The kind, the path, the field and the default pin (decision 2).
- [x] **A3.** `request.go` and its tests (decisions 6 and 7).

### Group B — the adapter (AC 1, 2, 7)

- [x] **B1.** The SDK pin and `go mod tidy`, alone in a commit, with fact 6's reads checked again.
- [x] **B2.** The port, the response and the capabilities (decisions 3 and 4), with every caller.
- [x] **B3.** The streams, the streaming call, the checks and the errors (decisions 3 and 5).
- [x] **B4.** The live test and its vet line (decision 10).

### Group C — the way in for members (AC 5, 6)

- [x] **C1.** `MemberModel`, the served pin, `wire`, the flag at start (decision 8).
- [x] **C2.** The variables go (decision 9), with README's three rows and the tests that name them.
- [x] **C3.** Assertion 20. The payload test.

### Group D — proofs and the record

- [x] **D1.** The mutation table, by one script.
- [x] **D2.** README: what the model list is, how the live test is run, that a new model needs a release.
- [x] **D3.** `deferred-work.md`: dw:28, dw:121, dw:128, dw:138's SDK part, dw:145, dw:146, dw:147, dw:164, and of dw:167 the variables, closed (its other half, the choice in the console, is 5.4's), or their remainder passed on; every line of "Owed" below.
- [x] **D4.** The Dev Agent Record, the owner-queue file, status and sprint row `review`.

### Review Findings

Three reviewers (adversarial, edge-case, acceptance) raised 18 findings, 16 distinct; each was read against the tree before it was rated. None is a violation of an acceptance criterion.

- [x] [Review][Patch] A reply from another model was billed at the asked model's prices [`server/adapters/model/anthropic.go`, `soFar`] — review ruling 1; row 51
- [x] [Review][Patch] A way of thinking that is none of `core`'s went out as nothing, where an unknown effort is refused [`server/adapters/model/model.go`, `prepare`] — review ruling 2; row 52
- [x] [Review][Patch] The refusal before a call returned the bare context error, the one error of the adapter's that did not say where it was from [`server/adapters/model/model.go`, `Stream`] — row 53
- [x] [Review][Patch] An IPv6 address behind a label made of hex letters or digits alone was sent whole [`server/core/request.go`, `withoutIPs`] — review ruling 5; row 54
- [x] [Review][Patch] Assertion 20 did not see a method value or the method expression of `Request`, and let any file hold the adapter by its concrete type [`server/cmd/seamcheck/model_calls.go`] — the method forms and the adapter's import are now limbs; rows 55 and 56; what remains is deferred
- [x] [Review][Patch] The record of the save that brought the default model named no check over that file [`server/app/write.go`, `Save`] — review ruling 3; row 57
- [x] [Review][Patch] Ten tests were added without a mutation row [this file] — rows 41 to 50, run
- [x] [Review][Defer] The vendor client follows a redirect, with the key and the member's words [`server/adapters/model/model.go:112`] — deferred, pre-existing; Story 5.4's decision 3 (review ruling 4)
- [x] [Review][Defer] A save takes a pin of a vendor this instance does not call, which fails only at the member's turn as `ErrVendorNotConfigured` [`server/app/write.go`, the `model` field] — deferred, latent: the list holds one vendor until Story 5.4

Dismissed, with the reason, 7: a quoted mailbox name, an underscore or a bare hyphen in a host (not a mailbox the rule names, and not valid hosts); a mailbox name before an IP-literal host or inside a URL's user part (the host and the password go, the name is not an address); words glued to an address without a space in either direction (over-redaction on the safe side; the design names a spoken address only); the adapter's own five-minute limit told as the caller's deadline (deliberate, tested, and Story 5.5 sets the shorter limit); a superseded row's identifier in another case answering `model_unknown` and not `model_alias` (the four words have none for a misspelling, and only the row's exact string passes); the stop reasons made by replacement in one stream rather than one file each (form, not coverage); the list's date in a comment (nothing reads it).

## Guards made to fail on purpose — the mutation table

**(a)** changes the product, and the named check goes red. **(b)** keeps the change and neuters the named assertion, and it goes green. Rows were reasoned, not run, when this was written; a row that behaves otherwise is corrected with what it showed. Rows 33 to 40 were added in development, for what the check of the finished code found.

**Every row was run, on 25 December 2026, by one script.** For (b), each report that failed was turned into a log line, at the line that made it, until the test was green. In rows 30, 31, 32, 39 and 40 the assertion was edited by hand instead. In all 40 rows the test or the check was then green. Every file was put back byte for byte.

**The code review ran its own script over 43 rows, on 25 December 2026:** of the development's 40, every fifth and every one that guards a floor item, a gate or a refusal (3, 5, 6, 7, 8, 10, 11, 12, 15, 19, 20, 21, 22, 23, 25, 26, 28, 29, 30, 31, 32, 34, 35, 36, 39, 40: 26 rows); rows 41 to 50, for the tests the development added without a row; and rows 51 to 57, for what the review patched. Every row went red by the test or the check named, and the tree was clean when the script ended. Row 40's edit was rewritten to keep the file building against the review's code; a build failure is not red. Rows 34 and 36 were run against the review's code (decision 7 as the review leaves it). Row 22 was run as the fixed identifier, the one the payload test plants, so both tests went red. The live tests (`TestLiveTheListIsTheVendors`, `TestLiveEachModelAnswersAsItself`) have no row: they need the owner's key.

| # | (a) Change | Expected red | (a), run 25 December 2026 |
|---|---|---|---|
| 1 | `claude-haiku-4-5` gets a row | `TestTheModelList` | `TestTheModelList` red. `TestCheckModelPin` stays green: the alias table answers before the list is asked, so the row changes no answer. Corrected here |
| 2 | the default becomes `claude-sonnet-5-5` | `TestTheModelList` | red |
| 3 | the retention rule is asked last | `TestCheckModelPin` | red |
| 4 | `CheckSnapshot` refuses a row with `Fuller` | `TestASupersededPin` | red |
| 5 | cost rounds down | `TestCost` | red |
| 6 | a member's turn is sent unstripped | `TestTheRequestIsStripped`, `TestNoAccountValueReachesTheVendor` | both red |
| 7 | the system blocks are stripped too | `TestTheRequestIsStripped` | red |
| 8 | `Exchange` gains `MemberID` | `TestTheRequestsShape` | red |
| 9 | the reply is handed over once, at the end | `TestAReplyStreams` | red, the vendor that waits to be heard among its cases |
| 10 | the space at the end is passed on | `TestAReplyStreams` | red |
| 11 | the first event's model is not compared | `TestAnotherModelsAnswerIsRefused` | red |
| 12 | it is compared at the end of the reply | `TestAnotherModelsAnswerIsRefused` | red |
| 13 | the missing last event is ignored | `TestAReplyThatWasCutOff` | red |
| 14 | an empty reply is no error | `TestHowAReplyEnds` | red |
| 15 | a refusal keeps its half reply in `Text` | `TestARefusalInMidReply` | red |
| 16 | errors are named by status alone | `TestVendorFailuresAreNamed` | red |
| 17 | the SDK's error is wrapped | `TestAVendorErrorDoesNotCarryTheMemberTurn` | red |
| 18 | a failed `emit` returns no usage | `TestAnEmitErrorIsReturned` | red |
| 19 | a last turn of the mentor's is sent | `TestRequestsRefusedBeforeTheCall` | red |
| 20 | an empty block's marker is dropped | `TestAnEmptyBlocksMarkerMoves` | red |
| 21 | `ThinkingOff` is sent to Opus 5.5; then left out in silence; adaptive thinking is sent to Haiku 4.5 | `TestWhatEachModelIsSent`, `TestRequestsRefusedBeforeTheCall` | three changes: sent, and left out in silence, turn `TestRequestsRefusedBeforeTheCall` red; adaptive thinking sent to Haiku 4.5 turns `TestWhatEachModelIsSent` red |
| 22 | the member's identifier is sent as the vendor's `metadata.user_id` | `TestNoAccountValueReachesTheVendor`, `TestWhatEachModelIsSent` | from the context: `TestNoAccountValueReachesTheVendor` red; a fixed one: `TestWhatEachModelIsSent` red |
| 23 | the payload test's search looks for nothing | its own control | red |
| 24 | the message `model_pin_superseded` is left out of `logger.go` | `TestASupersededPinIsLogged` | red |
| 25 | the terms are asked once, when `MemberModel` is made | `TestMemberModelRefuses` | red |
| 26 | the terms are not asked | `TestMemberModelRefuses`, `TestTheMemberModelIsWired` | both red |
| 27 | the cost is reported only on success | `TestTheCostIsReported` | red |
| 28 | a served snapshot with no pin takes the default | `TestMemberModelRefuses` | red |
| 29 | `Save` adds the default over a stored pin | `TestARevisionNamesItsModel` | red |
| 30 | `cmd/instance` builds a `core.ModelRequest` | the seam check; neutered: `TestModelCalls` | the seam check exits 1; neutered it exits 0 and `TestModelCalls` is red |
| 31 | the adapter calls `client.Messages.Batches` | the seam check; neutered: `TestModelCalls` | the seam check exits 1; neutered it exits 0 and `TestModelCalls` is red |
| 32 | the `live` vet line is taken out of `ci.yml` | `TestEveryJobRunsItsCheck` | red; (b) with the line out of `checkingLines` too |
| 33 | a header that comes late is told as the caller's deadline | `TestASlowVendorIsNotTheCallersDeadline` | red |
| 34 | what follows a label's colon is not tried alone | `TestTheRequestIsStripped` | red |
| 35 | an address filled out with zeros is not read | `TestTheRequestIsStripped` | red |
| 36 | the curly apostrophe is no mailbox character | `TestTheRequestIsStripped` | red |
| 37 | a reset in a reply gives its Go type | `TestAResetIsACutOff` | red |
| 38 | a pause of any length is waited for | `TestACallIsTriedThreeTimes` | red |
| 39 | assertion 20 does not look at calls of `Request` | `TestModelCalls` | red |
| 40 | assertion 20 does not look for a batch service made by itself | `TestModelCalls` | red |
| 41 | a save takes any pin without asking the list | `TestAModelIsSaved` | red (review) |
| 42 | every model reports the same three capabilities | `TestCapabilitiesPerModel` | red (review) |
| 43 | a header is added to every call | `TestTheAddressAndTheHeaders` | red (review) |
| 44 | the stream is opened on a context the caller cannot cancel | `TestStreamHonoursCancellation` | red (review) |
| 45 | a model file that does not read is served as none | `TestTheServedModel` | red (review) |
| 46 | the budget is one window whatever the pin | `TestTheBudgetFollowsTheModel` | red (review) |
| 47 | the model file's reader takes any spelling of the pin | `TestTheModelFileIsPinnedAndStrict` | red (review) |
| 48 | the pieces do not join to `Text`, with `reply.sse` planted as `recorded.sse` | `TestTheRecordedReply` | green with the plant alone, red with the change (review) |
| 49 | every turn is sent as the member's | `TestTheConversationIsLabelled` | red (review) |
| 50 | the bound sent is a fixed one | `TestTheModelAndTheBoundAreTheRequests` | red (review) |
| 51 | another model's reply is priced at the asked row | `TestAnotherModelsAnswerIsRefused` | red (review) |
| 52 | a way of thinking that is none of `core`'s is sent in silence | `TestRequestsRefusedBeforeTheCall` | red (review) |
| 53 | the refusal before a call is the bare context error | `TestStreamHonoursCancellation` | red (review) |
| 54 | what follows a colon is tried only when a word touches the run | `TestTheRequestIsStripped` | red (review) |
| 55 | assertion 20 does not see a method value or the method expression of `Request` | `TestModelCalls` | red (review) |
| 56 | assertion 20 lets any file import the adapter | `TestModelCalls` | red (review) |
| 57 | the default model's check is not recorded | `TestARevisionNamesItsModel`, `TestTheChecksRecordNamesWhatRan` | both red (review) |

## Dev Notes

### Traps

- **`Err()` is nil after a cut-off.** Keep a flag that only `message_stop` sets.
- **`Accumulate` does not put text out.** Read the text from the delta events, and use it for the totals and the stop reason.
- **`Message.Model` and the input counts are in the first event;** the output count there is a small first figure, and the true one comes near the end, cumulative.
- **The SDK drops pings and events it does not know** before `Next` answers, so neither can serve as a sign of life.
- **`Close` the stream on every way out,** or a cancelled `emit` leaves the connection open.
- **Test the streaming with a server that waits:** it sends one piece, flushes, and sends the next only once `emit` was called. A clock proves nothing.
- **The SDK's error prints the address and the vendor's body.** `%w` on it is the leak, and so is `%v`.
- **An SDK request carries fourteen headers,** the operating system and Go version among them. They describe the server and no member. Hold the list by name; the values change with the machine.
- **A `text/event-stream` line that starts with a colon is a comment,** but where a stream came from goes in `testdata/README.md`, so that `-record` does not erase it.
- **Haiku 4.5 does not support an effort;** Opus 5.5 and Sonnet 5.5 refuse `disabled`.
- **Keep every known-bad identifier in the tests.** `config_test.go:108-109` has seven spellings of one: they move to `TestCheckModelPin`.
- **The seam check's own scratch module declares the port** (`seamcheck_test.go:531`) and follows its new signature.

### Testing standards

- Every absence test has a planted control. Pins, prices and header names are literals in the tests, never read from the list they check.
- Every stream goes through the real client. No test puts a stand-in behind `clientFunc` where the wire is the point.

### References

- [Source: epics.md:1079-1081, :1119-1169] Epic 5's note, Stories 5.3 to 5.5.
- [Source: ARCHITECTURE-SPINE.md:84-88, :160-166, :183-187, :200-204, :212-216, :242-246, :298]
- [Source: prd:226-237, :443-447, :983, :1330] FR-9, FR-37, D-10, Appendix C. [Source: requirements file:341, :424] CCR-37, CCR-46.
- [Source: deferred-work.md:28, :121, :128, :138, :145-147, :164, :167] [Source: 4-1: decisions 1, 2, 5, 6; :355] [Source: 5-2:196, :406]
- The vendor, read 25 December 2026, all under `platform.claude.com/docs/en/`: `models/overview`; `about-claude/models/model-ids-and-versions`; `build-with-claude/streaming`; the pages on pricing, data retention and adaptive thinking.
- Microsoft, "Model versioning in Microsoft Foundry Models", updated 16 December 2026: a deployment that opts out of upgrades stops answering when its model is retired.

## Owed to later stories

- **Story 5.4.** The tab, the route and the four reason words' copy; the flag of a superseded pin beside the choice; rows for OpenAI, and for newer Claude models that need no 30-day retention, each read from the vendor's page first; decision 11's deployment; 3.6's budget when the chosen window is smaller. A button that asks the vendor's list, if Ruling 2's B is wanted.
- **Story 5.5.** The first caller. The turn's time limit, its bound and effort; `TimeOfDay` as a closed set; the knowledge base "with identifiers stripped"; the count of cache markers, four at most (3-7:362); neutral names in `model_turn`; what a member is told on each error, `ErrModelMoved` and `*MayNotServe` first.
- **Story 5.8 and Epic 6's filter.** On a refusal, a cut-off or an error, what was not yet spoken is dropped. A call the member interrupts is billed for more than its floor says.
- **Stories 6.1 and 6.2.** Where the classifier's and the escalation's models are pinned. The defaults that went were `claude-haiku-4-5`, whose conforming form has a row, and `claude-opus-5-5`. Both call through the terms gate.
- **Stories 7.1 and 12.2.** The judge calls the bare port on fixtures, joins assertion 20's list by name, and asks for its structured output (dw:128).
- **Story 8.7.** The payload test's search and control, over every outside party.

## Dev Agent Record

### Agent Model Used

Claude Opus 5.6 (`claude-opus-5-6`), in one unattended session. Two read-only agents (Sonnet) checked the finished code, once.

### Debug Log References

- **The save that adds a default broke an abandoned upload.** The budget now reads the head for its pin, so an upload whose caller had gone came back as a failure of the store. It is asked for its context first (`server/app/knowledge.go`).
- **The check of the finished code raised 9 findings, 2 of them outright wrong.** A vendor slow to send a header was reported as the caller's own deadline. `IPv6:2001:db8::1` went out whole, because the label's last characters are hex digits. Both are fixed, with six smaller ones: an address filled out with zeros; a curly apostrophe; a reset in mid-reply; a long `Retry-After`; and two gaps in assertion 20. Rows 33 to 40 hold them. The ninth, a branch of the console's copy that can no longer be reached, is Story 5.4's, since this story changes no screen.
- **No second round was run.** After the fixes the address rule was run once over 3,120 texts: 8 addresses behind 26 labels and before 15 endings. What stayed was an address with a third colon run into it, and `::1`, a machine's own address, straight after a label made of hex letters.
- **Row 30's first change did not compile, and the seam check passed it:** it reads names through a file's imports. With the import it is red.

### Completion Notes List

**What was built**

- **The list and the pin** (AC 3, 4). `core` holds three models with their prices, windows and capabilities. A save refuses any other identifier with one of four reasons; CI's check of a snapshot refuses one with no row. The pin is `configuration/model.json`, and a revision whose operator chose none gets Claude Opus 5.5 written into it.
- **The request** (AC 5). `Prompt.Request` is the one place it is built, and it replaces email and IP addresses in the conversation. Assertion 20 holds that.
- **The adapter** (AC 1, 2, 7). It streams; it compares the first event's model with the one asked for before a word is passed on; only the vendor's last event ends a reply; every failure has a name, and none carries the vendor's text. Capabilities are per model.
- **The way in for members** (AC 5, 6). `app.MemberModel` asks the served terms at every call, and reports the cost of every call. `wire` returns it, so nothing in `cmd/instance` holds the bare adapter.
- **The variables are gone,** with the old rule on fragments. The budget for the knowledge base follows the draft's pin.

**Beyond the design:** a snapshot whose pin does not read is never served (`ErrServedModel`), and the publisher refuses it as `model_refused`. A superseded pin is logged by the publisher, whose settings take the question as a function (`Fuller`) so that a test can answer it. Tests added to the story's list: `TestTheServedModel`, `TestTheBudgetFollowsTheModel`, `TestTheModelFileIsPinnedAndStrict`, `TestACallIsTriedThreeTimes`, `TestTheRecordedReply`, `TestAResetIsACutOff` and `TestASlowVendorIsNotTheCallersDeadline`.

**What was verified, and how**

- The race suite over the whole module with a database; vet, plain and with the tags `live` and `egressplant`; gofmt; the seam check, 20 assertions; denyscan and the boundary gate, on the tree and over the branch's history; the protocol check; the pack's signature; the forms scan on every commit, fired on a plant first.
- The mutation table, all 40 rows.
- The deploy check, from a clean checkout: migrated, ready, the console served, nothing reached outside, and its three planted calls caught.
- The vendor's pages, read again on 25 December 2026 (P3). Prices, windows and rules are as the list has them. The overview now calls all three models legacy, and gives Claude Haiku 4.5 a retirement "not sooner than October 15, 2026", which is past.

**What was not**

- **No call to the vendor was made.** The event streams in `testdata` are written by hand from the vendor's published ones. That `claude-opus-5-5` answers as itself, and that `claude-haiku-4-5` stands for the dated form, waits for the live test and the owner's key. Without a key that test fails and says so, which was seen.
- No screen changed, so no browser walk. Nothing in `voice` or the shells changed, so their checks were left to CI.

### Code Review

**Reviewed on 25 December 2026 by an unattended session on Claude Fable 5.1 (`claude-fable-5-1`),** against `origin/main...HEAD` of `story/5-3-develop` (pull request #45), with the `bmad-code-review` skill: three reviewers in one round (adversarial, edge-case, acceptance), each finding read against the tree by the reviewer before it was rated. `main` moved twice while the review ran, by Story 3.8 and then by Story 4.2; each was merged in before the push.

- **Findings:** 18 raised, 16 distinct; 7 patched, 2 deferred, 7 dismissed (above, under Review Findings). No acceptance criterion is violated; the story's tests table and File List matched the tree; the owner-queue file holds every decision, act and deferred test, and nothing in it could have been simulated.
- **Patches:** one commit, with a test for each: the bill at the answering model's row; the word `thinking`; the wrapped pre-call error; the label rule over every colon; assertion 20's method-value, method-expression and import limbs; the default model's check in the record. Rows 51 to 57 hold them.
- **Run by the review itself:** `gofmt`, `go vet` plain and with the tags `live` and `egressplant`; the tests of `core`, `adapters/model`, `app`, `cmd/instance` and `cmd/seamcheck` against a database of the review's own; the race suite over the whole module with a database; the seam check, 20 assertions; denyscan, the boundary gate and the protocol check on the tree, and the first two over the branch's history; the forms scan on each commit, fired on a plant first; 43 mutation rows, every one red (the table says which).
- **Merge:** Story 3.8 (markets, operator options and the floor shown as fixed) landed on `main` during the review and touched the same lists: `core.Kinds`, the manifest, `app.Change`, `Served`, the writer's field handler and the instance's console wiring. Resolved by hand: the model kind, path and field stand beside 3.8's six, the manifest in byte order; the field handler takes 3.8's `desk`; the model window 5.3 took out of `DocumentSettings` stays out, and the writer takes the verified pack. Four of 3.8's `app` tests learned that the first save brings the default model, whose check is recorded, and that a recheck of the whole draft reads the model file with the rest (`server/app/markets_test.go`); 3.8's floor test hands the publisher the served snapshot. Story 4.2 (members sign in with an emailed code) followed: the routes take the members beside the served snapshot, the members are made from that snapshot, the forbidden-model error 5.3 took out stays out, and 4.2's member test hands the publisher the served snapshot too. Every check above was run again on each merged tree.
- **Not run:** the live tests, which need the owner's key (owner-queue, tests waiting); the deploy check, which the development ran from a clean checkout and CI runs on every push; nothing in `ios/`, `android/` or a web screen changed.
- **Rounds:** one. No second round was run and no independent agent re-checked the seven patches; the owner's limit of two rounds was not reached. The step after this one has nothing to re-read: this story is done.

### File List

- `.github/workflows/ci.yml`
- `README.md`
- `_bmad-output/implementation-artifacts/5-3-the-anthropic-model-adapter.md`
- `_bmad-output/implementation-artifacts/deferred-work.md`
- `_bmad-output/implementation-artifacts/owner-queue/5-3-the-anthropic-model-adapter.md`
- `_bmad-output/implementation-artifacts/sprint-status.yaml`
- `server/adapters/model/anthropic.go`
- `server/adapters/model/anthropic_test.go`
- `server/adapters/model/environment_test.go`
- `server/adapters/model/live_test.go` (new)
- `server/adapters/model/model.go`
- `server/adapters/model/model_test.go`
- `server/adapters/model/request_test.go` (new)
- `server/adapters/model/stream_test.go` (new)
- `server/adapters/model/testdata/README.md` (new)
- `server/adapters/model/testdata/another-model.sse` (new)
- `server/adapters/model/testdata/cut-before-the-end.sse` (new)
- `server/adapters/model/testdata/cut-midway.sse` (new)
- `server/adapters/model/testdata/error-not-json.sse` (new)
- `server/adapters/model/testdata/not-json.sse` (new)
- `server/adapters/model/testdata/overloaded-midway.sse` (new)
- `server/adapters/model/testdata/refused-at-once.sse` (new)
- `server/adapters/model/testdata/refused-midway.sse` (new)
- `server/adapters/model/testdata/reply.sse` (new)
- `server/adapters/model/testdata/silent.sse` (new)
- `server/adapters/model/testdata/text-first.sse` (new)
- `server/app/knowledge.go`
- `server/app/knowledge_test.go`
- `server/app/membermodel.go` (new)
- `server/app/membermodel_test.go` (new)
- `server/app/model_test.go` (new)
- `server/app/pass.go`
- `server/app/processors_test.go` (the review: the first record's checks)
- `server/app/publish.go`
- `server/app/publish_test.go`
- `server/app/served.go`
- `server/app/write.go`
- `server/app/write_test.go`
- `server/cmd/instance/business_test.go`
- `server/cmd/instance/console.go`
- `server/cmd/instance/instance_test.go`
- `server/cmd/instance/logger.go`
- `server/cmd/instance/main.go`
- `server/cmd/instance/membermodel_test.go` (new)
- `server/cmd/instance/parties.go`
- `server/cmd/instance/publish.go`
- `server/cmd/instance/publish_test.go`
- `server/cmd/instance/wire.go`
- `server/cmd/requiredchecks/workflow_test.go`
- `server/cmd/seamcheck/layout.go`
- `server/cmd/seamcheck/main.go`
- `server/cmd/seamcheck/model_calls.go` (new)
- `server/cmd/seamcheck/model_calls_test.go` (new)
- `server/cmd/seamcheck/seamcheck_test.go`
- `server/config/config.go`
- `server/config/config_test.go`
- `server/core/kinds.go`
- `server/core/kinds_test.go`
- `server/core/manifest.go`
- `server/core/models.go` (new)
- `server/core/models_test.go` (new)
- `server/core/request.go` (new)
- `server/core/request_test.go` (new)
- `server/core/seams.go`
- `server/go.mod`
- `server/go.sum`
- `server/ports/ports.go`

### Change Log

- 25 December 2026: created by an unattended session under the owner's standing instructions of 24 December 2026, against c6d264d. Four rulings listed for the owner's read and each taken under delegation; no changeset; the owner-queue file started. Status ready-for-dev.
- 25 December 2026: developed. Corrected against the tree at 3891fe4: which stories are on `main` and how many seam assertions there were (under fact 1's heading); who logs a superseded pin (decision 1); the ways a call fails (decision 5); assertion 20's further limbs (decision 6); the address rule (decision 7, which widens Ruling 3's reach and not its choice); mutation rows 1 and 21, and rows 33 to 40 added. `baseline_commit` is the create step's. Status review.
- 25 December 2026: reviewed on Claude Fable 5.1 under the owner's standing instructions of 24 December 2026. 16 distinct findings: 7 patched with tests and mutation rows 51 to 57, 2 deferred to Story 5.4, 7 dismissed; rows 41 to 50 added for the tests that had none; 43 rows run. Five rulings taken under delegation at the review. Status done.
