---
baseline_commit: c6d264d
---

# Story 5.3: The Anthropic model adapter

Status: ready-for-dev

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
   - **A row is never removed.** If the vendor later publishes a dated form, the row gains `Fuller`: a new save of it is refused as `model_alias`, a stored revision still reads and serves, and `cmd/instance` logs `model_pin_superseded` with the identifier each time it begins to serve one. `logger.go` drops any message and key it does not know, so both join its lists (`server/cmd/instance/logger.go:12`, `:37`). Before 3.4 nothing is served and nothing is logged.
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
   - **A revision always names its model.** When `Save` stores a snapshot that has no such file, it adds the default, `DefaultCoachModel`. The place is after the test for an unchanged save: the file joins `files` and `draft.Written`, `ContentHash` is made again, and only then `RevisionID` (`server/app/write.go`, `Save`). So a later release with another default moves no instance: the operator changes the model, and CI runs on it.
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
   - **An error after the first event comes back with the model, the usage and the cost so far.** So does an error from `emit`, which ends the call. The vendor sends the output count at the end, so that figure is a floor.
   - The port's sentence on `emit` is rewritten to say all this.
   - Cost: a caller may have passed on half a reply when the call fails. Holding the text until the end would undo the streaming.
4. **Capabilities are per model.** `Capabilities(model string)`, answered from the list. `thinking` means adaptive thinking; a new one, `thinking_off`, means it can be turned off. An effort or adaptive thinking that the model does not take is left out of the request, as the port says. `ThinkingOff` on a model without `thinking_off` is refused before the call: leaving it out would let the model think, and be slow, unseen.
   - Cost: a port method changes. Nothing outside the tests and the seam check's scratch module calls it.
5. **Checks before the call, and names for its failures.**
   - `ErrRequest`, with a fixed word, for: no model or one with no row; a bound under 1; no conversation once empty turns are dropped; a first or last turn that is not the member's; more than four cache markers, the vendor's limit; an effort that is none of `core`'s; thinking off, for a model that cannot.
   - **An empty block's cache marker moves to the last block before it that is not empty.** If none is before it, it is dropped.
   - **No error carries the vendor's text.** A vendor error is named by its type, or by its status when it has no type, with the request's identifier: credential, rate limit, overloaded, model not found, request refused, other. A context error is wrapped, so `errors.Is` finds it. Anything else gives its Go type and no more.
   - The wait for a header is 60 seconds (`TestTheModelTransportIgnoresProxyVariables` holds today's ten minutes, `environment_test.go:105`), and the retries are set to 2 in words, so that a new SDK cannot move them. A whole call, retries included, ends at five minutes, for a stream that goes quiet. Story 5.5 sets a member turn's own, shorter limit through the context.
   - Cost: a fault in the vendor's reply is harder to read from the log. The request's identifier finds it in the vendor's console.
6. **A request is built in one place,** `Prompt.Request(model string, with CallSettings) ModelRequest`. `CallSettings` is the bound, the effort and the thinking. **Seam assertion 20** holds three things in files that are not tests:
   1. `core.ModelRequest` is named only in `ports` and `adapters/model`, and built in neither;
   2. `ports.Model` is named only in `adapters/model` and `app/membermodel.go`. A judge joins the list by name, in the story that builds it;
   3. nothing selects `Batches`.

   `registeredAssertions` goes from 19 to 20 (`server/cmd/seamcheck/main.go:720`), or one past whatever it is by then.
7. **Addresses are taken out in `Request`,** from every turn of the conversation, the time band's line included. The stored record is written from the member's own words and never from the request.
   - **An email address** is a run of letters, digits and `` .!#$%&'*+/=?^_`{|}~- ``, an `@`, and a host with a dot in it.
   - **An IP address** is found in a run of hex digits, dots and colons that holds a digit. Dots are trimmed from both ends, and one colon where there are not two. If no letter or digit touches what is left and `netip.ParseAddr` accepts it, it is replaced, with any `%zone` after it. If not, each group of numbers joined by dots inside the run is tried alone, which finds `10.0.0.1:8080`.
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
| `core` | `TestTheRequestIsStripped` | addresses at the start, middle and end of a turn, and decision 7's 38 texts; two in one turn; the system blocks are unchanged byte for byte; the input is not altered |
| `core` | `TestTheRequestsShape` | every field of `PromptInput`, `CallSettings` and `ModelRequest`, at every depth, is on a list; a field added to `Exchange` or `Block` is seen |
| `core` | 3.5's path-table and reader tests | gain the row |
| `adapters/model` | `TestAReplyStreams` | the pieces arrive before the vendor has finished; joined they are `Text`; space at both ends |
| `adapters/model` | `TestAnotherModelsAnswerIsRefused` | `ErrModelMoved`, no `emit`, the name that answered |
| `adapters/model` | `TestAReplyThatWasCutOff` | both places, an empty body, a dropped connection; usage kept |
| `adapters/model` | `TestHowAReplyEnds` | each stop reason, with text and without |
| `adapters/model` | `TestARefusalInMidReply` | `Text` empty, `refused`, usage kept, no error |
| `adapters/model` | `TestVendorFailuresAreNamed`, `TestAVendorErrorDoesNotCarryTheMemberTurn` | gain the errors in mid-stream, planted with a sentence that must not appear |
| `adapters/model` | `TestStreamHonoursCancellation`, `TestAnEmitErrorIsReturned` | gain a cancel after the first piece, within a second; the usage |
| `adapters/model` | `TestRequestsRefusedBeforeTheCall` | each word of decision 5, and the server saw no request |
| `adapters/model` | `TestAnEmptyBlocksMarkerMoves` | in the middle, at the end, at the start |
| `adapters/model` | `TestCapabilitiesPerModel`, in place of `TestCapabilitiesReportsAllThree` | AC 2: each row's set as a literal; an identifier with no row has none |
| `adapters/model` | `TestWhatEachModelIsSent` | for each row, each effort and thinking: the body's keys, and no others |
| `adapters/model` | `TestTheAddressAndTheHeaders` | one path, `/v1/messages`; the headers are a literal list |
| `app` | `TestMemberModelRefuses` | each refusal in order, with the port never called; a record withdrawn between two calls |
| `app` | `TestTheCostIsReported` | after a reply, a refusal and a failure; the figure from the list |
| `app` | `TestARevisionNamesItsModel` | the default added once, inside the stored content hash; not to an unchanged save; a stored pin is kept when the default differs |
| `app` | `TestAModelIsSaved` | the bytes, the path, `change_kind` `configuration`, the checks record; each reason word; an empty value |
| `cmd/instance` | `TestNoAccountValueReachesTheVendor` | AC 5, below |
| `cmd/instance` | `TestTheMemberModelIsWired` | with no terms record the vendor's server sees no request; with one it does |
| `cmd/instance` | `TestASupersededPinIsLogged` | the message and the identifier reach the log's output |
| `cmd/seamcheck` | `TestModelCalls` | each of the three limbs, planted; a test file is not read |

**The payload test.** One member's four values, planted where a careless line would find them: in the context the call is given, beside the conversation, and, for the email and the IP, in the member's own words. The call goes `Assemble`, `MemberModel`, the real adapter, a local server that keeps the request line, every header and the body. None of the four may be found, as written, in base64 or percent-encoded. **In both tests of `cmd/instance` the endpoint is written `http://localhost:<port>`,** and the terms record's host is `localhost`: 4.1 lets no address in numbers have a record. **Its control** builds the same request by hand with each value in it, and must find all four. A list of literals holds the body's keys: `model`, `max_tokens`, `messages`, `stream`, `system`, `thinking`, `output_config`.

## Settled by the record

- **No tools, ever.** The comment and `TestNoToolsEverReachTheVendor` stay.
- **Only `config` reads the environment,** and the SDK is told to read none (`option.WithoutEnvironmentDefaults()`). Without that, v1.75.0 takes its address, key, token, profile, federation settings and headers from the environment, and a profile from the home directory. `TestTheSDKTakesNoAddressOrKeyFromTheEnvironment` and its neighbour stay, and gain any variable of `client.go` they lack (dw:164).
- **The SDK pin is v1.75.0** (spine:298), though later releases exist, a second major version among them.
- **Sessions open only in a `dev` build** until Epic 6 closes (epics:1081).

## Tasks / Subtasks

### Preconditions

- [ ] **P1.** `origin/main` holds this file and Story 4.1's code. `git config user.name` prints the machine account; both gates exit 0 on the tip. Read again there every name of fact 11.
- [ ] **P2.** Which of 3.4, 3.6, 3.8 and 5.2 are on `main`: decisions 2, 8 and 9 differ by it. How many seam assertions there are.
- [ ] **P3.** The vendor's three pages of References, read again. If a price or a rule has moved, the list takes the new one with its date.

### Working rules

- One commit per group, files staged by name, the tree green at each. Every `go build` gets `-o "$SCRATCH/…"`.
- Paths in anything committed are `$WT`, `$SCRATCH` and `$ARCH`. No key, and nothing shaped like one, in a test or a stream.
- No screen changes, so no browser walk. No call to the vendor is made.
- Before the push: gofmt, vet with and without the tag, `go test -race ./...` with a database, the seam check, denyscan and the boundary gate at the tip and over the range, and the forms scan, fired on a plant first.

### Group A — the list, the pin and the request (AC 3, 4, 5)

- [ ] **A1.** `models.go` and its tests (decisions 1 and 12). The sprint row reads `in-progress`.
- [ ] **A2.** The kind, the path, the field and the default pin (decision 2).
- [ ] **A3.** `request.go` and its tests (decisions 6 and 7).

### Group B — the adapter (AC 1, 2, 7)

- [ ] **B1.** The SDK pin and `go mod tidy`, alone in a commit, with fact 6's reads checked again.
- [ ] **B2.** The port, the response and the capabilities (decisions 3 and 4), with every caller.
- [ ] **B3.** The streams, the streaming call, the checks and the errors (decisions 3 and 5).
- [ ] **B4.** The live test and its vet line (decision 10).

### Group C — the way in for members (AC 5, 6)

- [ ] **C1.** `MemberModel`, the served pin, `wire`, the flag at start (decision 8).
- [ ] **C2.** The variables go (decision 9), with README's three rows and the tests that name them.
- [ ] **C3.** Assertion 20. The payload test.

### Group D — proofs and the record

- [ ] **D1.** The mutation table, by one script.
- [ ] **D2.** README: what the model list is, how the live test is run, that a new model needs a release.
- [ ] **D3.** `deferred-work.md`: dw:28, dw:121, dw:128, dw:138's SDK part, dw:145, dw:146, dw:147, dw:164, and of dw:167 the variables, closed (its other half, the choice in the console, is 5.4's), or their remainder passed on; every line of "Owed" below.
- [ ] **D4.** The Dev Agent Record, the owner-queue file, status and sprint row `review`.

## Guards made to fail on purpose — the mutation table

**(a)** changes the product, and the named check goes red. **(b)** keeps the change and neuters the named assertion, and it goes green. Rows were reasoned, not run, when this was written; a row that behaves otherwise is corrected with what it showed.

| # | (a) Change | Expected red |
|---|---|---|
| 1 | `claude-haiku-4-5` gets a row | `TestTheModelList`, `TestCheckModelPin` |
| 2 | the default becomes `claude-sonnet-5-5` | `TestTheModelList` |
| 3 | the retention rule is asked last | `TestCheckModelPin` |
| 4 | `CheckSnapshot` refuses a row with `Fuller` | `TestASupersededPin` |
| 5 | cost rounds down | `TestCost` |
| 6 | a member's turn is sent unstripped | `TestTheRequestIsStripped`, `TestNoAccountValueReachesTheVendor` |
| 7 | the system blocks are stripped too | `TestTheRequestIsStripped` |
| 8 | `Exchange` gains `MemberID` | `TestTheRequestsShape` |
| 9 | the reply is handed over once, at the end | `TestAReplyStreams` |
| 10 | the space at the end is passed on | `TestAReplyStreams` |
| 11 | the first event's model is not compared | `TestAnotherModelsAnswerIsRefused` |
| 12 | it is compared at the end of the reply | `TestAnotherModelsAnswerIsRefused` |
| 13 | the missing last event is ignored | `TestAReplyThatWasCutOff` |
| 14 | an empty reply is no error | `TestHowAReplyEnds` |
| 15 | a refusal keeps its half reply in `Text` | `TestARefusalInMidReply` |
| 16 | errors are named by status alone | `TestVendorFailuresAreNamed` |
| 17 | the SDK's error is wrapped | `TestAVendorErrorDoesNotCarryTheMemberTurn` |
| 18 | a failed `emit` returns no usage | `TestAnEmitErrorIsReturned` |
| 19 | a last turn of the mentor's is sent | `TestRequestsRefusedBeforeTheCall` |
| 20 | an empty block's marker is dropped | `TestAnEmptyBlocksMarkerMoves` |
| 21 | `ThinkingOff` is sent to Opus 5.5; then left out in silence | `TestWhatEachModelIsSent`, `TestRequestsRefusedBeforeTheCall` |
| 22 | the member's identifier is sent as the vendor's `metadata.user_id` | `TestNoAccountValueReachesTheVendor`, `TestWhatEachModelIsSent` |
| 23 | the payload test's search looks for nothing | its own control |
| 24 | the message `model_pin_superseded` is left out of `logger.go` | `TestASupersededPinIsLogged` |
| 25 | the terms are asked once, when `MemberModel` is made | `TestMemberModelRefuses` |
| 26 | the terms are not asked | `TestMemberModelRefuses`, `TestTheMemberModelIsWired` |
| 27 | the cost is reported only on success | `TestTheCostIsReported` |
| 28 | a served snapshot with no pin takes the default | `TestMemberModelRefuses` |
| 29 | `Save` adds the default over a stored pin | `TestARevisionNamesItsModel` |
| 30 | `cmd/instance` builds a `core.ModelRequest` | the seam check; neutered: `TestModelCalls` |
| 31 | the adapter calls `client.Messages.Batches` | the seam check; neutered: `TestModelCalls` |
| 32 | the `live` vet line is taken out of `ci.yml` | `TestEveryJobRunsItsCheck` |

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

### Debug Log References

### Completion Notes List

### File List

### Change Log

- 25 December 2026: created by an unattended session under the owner's standing instructions of 24 December 2026, against c6d264d. Four rulings listed for the owner's read and each taken under delegation; no changeset; the owner-queue file started. Status ready-for-dev.
