---
baseline_commit: 32c0808
---

# Story 2.1: The hexagonal layout, the three ports and the seam check

Status: done

<!-- Created 30 September 2026 by bmad-create-story against 32c0808 (#122, Story 1.8's second code review). Every cite below is against 32c0808 unless it names the archive.

Four parallel read-only extractions came first:
- the server code: every package's imports, exported surface, relative paths in tests, and every reference a move would leave stale;
- the check and CI surface: the seam check's ten assertions and their tests, the workflow, the required-checks file and its shape tests, with a trial of the planned package names against denyscan and the boundary gate in a scratch clone;
- the prior stories' records, 1.1 to 1.8, for everything owed to this story;
- the governing text: FR-9 to FR-13, D-6a, D-6b, D-9, AD-1, AD-2, AD-10, the spine's decision log and its six finalize reviews, with every conflict and silence between them.

The claims that decide the shape were then read by hand: the seam check's source, the model client, the voice client, `config`, `core`'s declarations, the workflow's `seams` job and the shape test's pins.

Validation round one used three fresh-context agents: a citation check, a skeptic of the ruling and decisions, and a literal trial. The trial built the story as written in a scratch clone, group by group, and ran every mutation row. With its own smallest fixes the final tree was green on every gate with 18 assertions.

Round one found 7 blockers, about 14 majors and about 30 minors:
- under Ruling 1 option A, the voice group's commit did not build: the practice command still imported the old package;
- three new assertions were red on the honest tree: the layout check on `storage`, the vendor-name check on an ordinary word in `core`, and the vendor-host check on the seam check's own list;
- three mutation rows could not produce what the table said;
- three decisions narrowed text the owner had approved: the model call's streaming (AD-18, E-10), the voice seam's listen direction (D-9), and where overlays compose (FR-12). They are now Rulings 2 and 3;
- the forbidden-model move lost the start-time refusal for two of three identifiers. `config` is now left untouched;
- the identifier scan missed most of the archived identifiers in the files it covered;
- Ruling 1 misdescribed the two commands' standing in the record and the cost of each option;
- several new assertions were wider than any governing sentence. Each is now narrowed or recorded as a decision.

Validation round two used two fresh agents: a literal trial of the rewrite, built from the story alone in a new clone, and a combined skeptic and citation check. The trial found no blocker: every group's commit was green, the final tree passed all 18 assertions, denyscan and the boundary gate, and all 33 mutation rows behaved as the table says. Round two found about 12 majors and about 25 minors:
- the stale-name scan was red on an honest line in `core`'s tests;
- the story told the dev to write a story number into a file its own identifier scan refuses, and to leave a comment in `config` that the story makes false;
- reading AD-1's diagram strictly commits the owner to a changeset for each later command that calls `core`, against AD-1's own sentence that CI calls `core`. It is now Ruling 4, with a changeset;
- withdrawing E-11's one-signature rule was in the decision batch. It is now stated in Ruling 2;
- two rulings mis-stated an option's cost;
- the vendor words and hosts were described, not listed.

A narrow round three checked only what round two's revision added: Ruling 4 and its changeset, the second changeset's new edits, and every reworded passage. It found 0 blockers, 2 majors and 19 minors:
- Ruling 4 overstated how many later commands the record says will call `core`: one for certain, three likely;
- the one thing the check refuses in the practice command follows from a choice that was not put, that each command is its own node. It is now in decision 1;
- the rest were cites, counts and wording.

This revision carries every fix from all three rounds. Rulings went from one to three and now to four. The owner's read on 30 September 2026 took all four rulings and endorsed the thirteen decisions, every one as recommended. Status is `ready-for-dev`. -->

**This file names no other business and not the owner.** D-15 rules: "From then on, scaffold planning documents and stories name no other business" (prd:1027). The boundary gate and denyscan's secret scan both read this file. Material that left the tree is "the archived material"; the business it came from is "the archived business".

**How this file cites.** `docs/PLANNING-RECORD.md` has the forms. `prd:<line>` is the archived PRD. `spine:<line>` is `ARCHITECTURE-SPINE.md` in this tree. `memlog:<line>` is the spine's archived decision log. `epics:<line>` is `epics.md` in this tree. `1-3:<line>` is Story 1.3's archived file, and so on; `1-7` and `1-8` are in this tree. `dw:<line>` is `deferred-work.md` in this tree. `REPORT:<line>` is the archived scope report of 24 September 2026 that prd:143 names. `addendum:<line>` is the archived PRD's addendum. Code paths are relative to the repository root.

## What the tree holds that the acceptance text assumes

**Twenty-two facts decide this story's shape.**

1. **The layout the acceptance text names mostly does not exist.**
   - `server/` holds `core`, `coach`, `config`, `storage/{schema,dbtest}`, `transport`, `tts`, and six commands: `boundary`, `denyscan`, `practicemanifest`, `render-practice-scripts`, `requiredchecks`, `seamcheck`.
   - There is no `ports`, `app`, `adapters`, `identity`, `infra` or `cmd/instance`.
   - `cmd/instance` left at Story 1.3, and the record gives its return to Story 2.2: "`cmd/instance` is created, not moved" (dw:39; 1-3:647). Under that story's Ruling 1 the owner accepted that "`cmd/instance` and every store are written fresh by Stories 2.2 to 2.5" (1-3:676).
   - → "Settled by the record".

2. **No interface type is declared anywhere in the server's production code.** `git grep -n -P 'interface\s*\{|type \w+ interface' -- 'server/*.go' ':(exclude)*_test.go'` exits 1. The spine's log recorded the model client the same way: "no Go interface yet (FR-9 needs one)" (memlog:22). → decisions 2, 7.

3. **The model client is `server/coach`.**
   - One exported call: `func (a *Adapter) Complete(ctx context.Context, req Request) (Response, error)` (`coach.go:231`).
   - It declares its own `Block` and `Exchange` (`coach.go:56`, `:65`), which repeat `core.Block` and `core.Exchange` field for field (`server/core/prompt.go:25`, `:37`).
   - The call does not stream: one `client.Messages.New` (`anthropic.go:92`).
   - Its request carries `Effort` as a free string passed straight to the vendor (`anthropic.go:80-84`), and `Thinking` as one of two of the vendor's own words (`coach.go:118-126`).
   - Nothing outside the package imports it. `git grep -n -F 'server/coach' -- . ':(exclude)_bmad-output'` finds two string literals in the seam check and nothing else.
   - → Ruling 2; decisions 3, 4.

4. **The model client imports `config`, which the graph forbids.**
   - It takes `config.CoachConfig` (`coach.go:181`, `:193`; `anthropic.go:60`) and calls `config.IsForbiddenCoachModel` (`coach.go:249`).
   - The spine: "every other package receives configuration values from `cmd`, never the `config` package" (spine:72).
   - The forbidden-model rule is enforced twice today: `config`'s `Validate` refuses it in all three model settings at load (`server/config/config.go:254-261`), and the adapter refuses it before each call (`coach.go:238`).
   - The rule is the archived business's, and its future is Story 5.4's (1-2:607, :782).
   - → decision 4.

5. **The voice client is `server/tts`, and it only speaks.**
   - `func (c *Client) Speak(ctx context.Context, sentence string) ([]byte, error)` (`server/tts/tts.go:77`). It posts to the voice service's `/v1/speak` (`:90`).
   - No listen code exists in Go. Recognition ran on the device until the spine moved it to the instance (memlog:21; AD-7).
   - The voice protocol that will shape a listen call is Story 5.1's (epics:1024-1025).
   - `server/tts` is the Go client. `tts/` at the repository root is the Python service, which Story 5.6 renames (dw:58).
   - → Ruling 2; decision 5.

6. **No pack loader exists, and two governing texts disagree about what it does.**
   - Story 2.6 builds it (epics:653-661).
   - FR-12: "They never modify the signed pack, and the loader composes the two at load" (prd:267).
   - AD-14: "A `core` function composes the verified pack with the served snapshot's overlays" (spine:171). AD-15 gives the loader verification only (spine:177). The spine's finalize review raised this point and closed it in the spine's favour: "AD-15 only verifies" (its round-two table, row H-7), and the PRD sentence was never changed. The PRD's addendum has the same wording: "composed at load" (addendum:126).
   - Story 2.6's own text follows the spine: "a pure `core` function composes the pack with a set of operator overlays" (epics:659).
   - FR-12 and Story 2.6 also list different tables: FR-12 has the fixture suite (prd:263), and epics:655 has the routing policy in its place.
   - → Ruling 3; decision 6.

7. **Two commands have no consumer and do not fit the layout.**
   - `server/cmd/render-practice-scripts` renders script text to audio files through the voice service. It imports `config`, `tts` and `cmd/practicemanifest`. It reads the environment itself (`main.go:249`), makes its own HTTP call to the voice service (`main.go:124`), and holds the voice engine's and the watermark's names (`main.go:88-101`).
   - `server/cmd/practicemanifest` is a library under `cmd/` with one importer, the command above.
   - Nothing in the workflow, the README or a client build uses either (dw:38).
   - **Their standing in the record.** The scope report classed `practicemanifest` as scaffold and `render-practice-scripts` as split (REPORT:87-88). Story 1.2's endorsed decision 12 found the split part was comments only: "its variants and watermark are generic (FR-1 keeps Chatterbox and Perth)" (1-2:779). Story 1.3 kept both (1-3:695, decision 4) and gave the practice path they served no later story (1-3:213). The record left them here: "**Story 2.1.** `render-practice-scripts` holds the tree's only explicit Perth code; `practicemanifest` has no consumer" (dw:55).
   - **What the spine already says about the code as written.** "`config.Load` is the only reader of the environment" (AD-20, spine:212). The only code that calls a voice vendor or the GPU host is under `adapters` (spine:40).
   - → Ruling 1.

8. **One test sits in the wrong package.** `server/storage/client_wire_vocabulary_test.go` is `package storage_test`, imports `transport` (`:10`), and pins the clients' wire words against `transport`'s constants. The half that read `storage` left at Story 1.3. The record: "Moving the file to `transport/` is Story 2.1's layout work" (1-3:696). It finds the repository root by walking up to a marker (`:43-58`), so a move does not break it. After the move, `server/storage` holds no Go file of its own, only `schema/` and `dbtest/`. → task E2; assertion 1.

9. **The seam check asserts none of what the acceptance text lists.** `server/cmd/seamcheck` registers ten assertions (`main.go:823-834`, `registeredAssertions = 10` at `:807`). A scratch trial planted a fourth interface in a new `ports` package and an import of it from `core`: the check printed "all 10 seam assertions pass" and exited 0.
   - Assertion 1 is a deny list of fragments (`main.go:194-207`), not "standard library only". A non-standard import it does not list passes.
   - Its fragments are keyed on `/server/…` and match by substring (`:217`), so a stale fragment matches nothing and passes (1-1:23-27).
   - The filter assertion has the same defect: it matches `/coach` and `/tts` (`filter_isolation.go:75`), which match nothing once those packages move.
   - → the seam check, as this story builds it.

10. **Four of the ten scopes pass silently, or scan nothing real.**
    - Capture isolation skips a missing platform directory with `continue` (`capture_isolation.go:106-110`) and never notices a missing engine file. This gap is owed here (1-1:283-287; dw:16).
    - The filter assertion passes when `core/filter.go` is missing (`filter_isolation.go:67-70`).
    - Assertion 3's statement limb scans no file: `server/storage` holds one test file, `schema` and `dbtest`, and the last two take another limb (`main.go:303-306`).
    - Assertion 3's `Handle()` limb has nothing to find: the type it guarded left at Story 1.3 (dw:38).
    - → registry rows 13, 15, 16; task F6.

11. **The names the check prints cite the archived business's documents.** Registry and breach names 1 to 3, 5 and 6 carry "constitution §4a" or an owner ruling of the archived record, and name 4 carries an owner amendment and a legal tag (`main.go:219`, `:253`, `:317`, `:375`, `:381`, `:446`, `:568`, `:682`, `:699`, `:739`, `:824-829`). Names 8 to 10 carry rule numbers of the archived business's PRD and legal policy (`:831-833`). The record owes the renames here (dw:38). Story 1.7's Ruling 3 covers the rest: "Each story that rewrites a file drops or re-cites that file's identifiers" (dw:83). → "Settled by the record"; decision 13; task H4.

12. **Assertions 9 and 10 guard things no scaffold gate replaces yet.**
    - Assertion 9 holds `core/prompt.go`'s fixed block to one constant placed unconditionally (`filter_isolation.go:158-161`). The record keeps this prompt half for now; the filter half it pairs with returns with the session path (1-3:221; Story 6.7).
    - Assertion 10 keeps the statement selector from reading the client's time-of-day band (`filter_isolation.go:277-281`).
    - The record owes their archiving "as the scaffold gates replace them" (1-2:599; dw:27).
    - → "Settled by the record".

13. **The route check pins a count, and the owner endorsed a named list.** `const transportRoutes = 5` (`main.go:588`). E-11: "the route check pins a named route list, not a count" (memlog:49, endorsed at memlog:53). The five registrations are `server/transport/transport.go:471-475`, and nothing in production calls `transport.Route`. → "Settled by the record".

14. **`core` imports ten standard packages and reads nothing at run time.**
    - Its non-test imports are `context`, `crypto/sha256`, `embed`, `encoding/hex`, `encoding/json`, `errors`, `fmt`, `regexp`, `strings`, `sync`.
    - `embed` includes `lexicon.txt` at build time (`server/core/filter.go:112`).
    - No governing text defines "performs no I/O" (spine:78 is the only sentence).
    - → decision 8.

15. **The `seams` job and its row already exist.**
    - `.github/workflows/ci.yml:114-125` runs `go run ./cmd/seamcheck .`.
    - `ci/required-checks.tsv:23` is `seams`, added by Story 1.6, citing this story's acceptance line.
    - Story 1.6: "2.1 keeps the row, and moves or renames the job only with the row" (1-6:751).
    - The shape test pins the job's command (`server/cmd/requiredchecks/workflow_test.go:245`) and timeout (`:279`). The row's `what` and `cite` text is pinned nowhere.
    - → AC 6 is met by keeping the job, its command and the row.

16. **denyscan excludes only Go files directly in `server/cmd/denyscan` and `server/cmd/seamcheck`** (`server/cmd/denyscan/main.go:844-862`). The seam check names three deny-listed patterns today (`main.go:237`, `:238`; `capture_isolation.go:99`). A sub-package or a non-Go fixture under it would be scanned. → Trap 4.

17. **The planned names trip neither gate.** The round-one trial's final tree, built from this story's first draft with the same package names, port names and eighteen assertions, passed denyscan (158 source files, exit 0) and the boundary gate (1171 files, 0 hits).

18. **Two tests name files in `core` by path.** `server/cmd/seamcheck/emergency_literal_test.go:25-28` skips `core/filter.go` and `core/filter_test.go` and fails if either is missing. `core`'s existing files do not move, so it holds.

19. **`go.mod` is behind the spine's pins, and no story is assigned to move them.**
    - `go 1.26.7`; pgx `v5.10.0`; the model SDK `v1.66.0`, marked `// indirect` though `coach` imports it directly.
    - The spine: Go toolchain 1.26.8, pgx v5.11.0, the model SDK v1.75.0 (spine:284-292). Story 5.3 names the SDK (epics:1058). Nothing names the other two.
    - `go mod tidy -diff` reports a difference today (the SDK's marker and four `go.sum` lines). The workflow runs no tidy check.
    - → decision 12.

20. **The diagram lacks arrows the spine's own text will need.** None is needed by this story's code.
    - The diagram's only command node is `cmd/instance` (spine:49). AD-1 says CI calls `core` functions too (spine:78), and the Structural Seed lists gate commands (spine:361). The diagram has no `cmd → core` arrow.
    - `identity` has no arrow to `core`, but the capability map puts the front door in "`identity`, `core`, `infra/geo`" (spine:386).
    - `transport` has no arrow to `core`, `infra` has no outgoing arrow, and `app` has no arrow to `identity`.
    - "No arrow may be added without amending AD-1" (spine:72).
    - → Ruling 4; decision 1; Owed to later stories.

21. **FR-13 names a seam with nothing to assert yet.** "The seam check asserts exactly three adapter interfaces and the six engineering seams" (prd:270). The six are listed at spine:78. One is "the record is canonical and everything else is derived and discarded". No record exists: it left at Story 1.2, and its seam assertions went with it. This story's acceptance line lists what the check asserts, and that seam is not on it (epics:571). → decision 10.

22. **The model port's streaming is ruled, and today's adapter does not stream.** AD-18: "every model call is synchronous and streams its reply" (spine:200). E-10: "synchronous streaming calls so speech starts after the first sentence" (memlog:48). Story 5.3 starts from this story's port: "**Given** the `Model` port from Story 2.1" (epics:1057). → Ruling 2.

## Story

As an operator,
I want the server laid out as a pure core behind exactly three vendor ports, with a check that fails if that shape drifts,
So that every vendor I choose plugs in one place, and policy can never leak into a handler or an adapter.

## Acceptance Criteria

From epics:567-574. The numbers are this file's.

**Given** the server after Epic 1
**When** it is reorganised into `core`, `ports`, `app`, `config`, `adapters/{model,voice,pack}`, `storage`, `transport`, `identity`, `infra/{mail,github,geo}` and `cmd/instance` (Structural Seed) — **AC 1**

1. **AC 2.** `ports` declares exactly `Model`, `Voice` (one interface with a speak capability set and a listen capability set) and `PackLoader`, whose signatures use only `core` types (AD-2; D-9).
2. **AC 3.** Capabilities an implementation may lack are capability values it reports, never vendor-named fields (AD-2; FR-9).
3. **AC 4.** The seam check asserts the dependency graph in AD-1's diagram, that `core` and `config` import only the standard library, that `core` does no I/O, that routes are registered only in `transport`, that no package outside `cmd` constructs a store, and that vendor-calling code exists only under `adapters` (FR-13; AD-1, AD-10).
4. **AC 5.** A planted fourth interface in `ports` (for example a recognition or retrieval interface) turns the seam check red, and so does a planted import from `core` to any non-standard package (FR-13).
5. **AC 6.** The seam check is added to the required-checks file and runs in the conformance workflow.
6. **AC 7.** The existing Go tests pass after the move.

**How each is read here.**
- **AC 1.** Every library package in the list exists after this story. `cmd/instance` is Story 2.2's to create (fact 1).
- **AC 2.** "Only `core` types" is read as: a predeclared type other than `any`, `context.Context`, a type declared in `core`, or a slice, array, pointer, map, channel or function type built from those. What `Voice` declares beyond the two capability sets is Ruling 2.
- **AC 6.** Already true (fact 15). This story keeps the job, its command and the row, and rewrites the row's description.
- **AC 7.** Tests whose subject this story replaces are rewritten, and each is listed (task H2). Under Ruling 1 option A, the practice command's two tests leave the tree with it. That is a withdrawal of AC 7 for those two, and the ruling says so.

## The layout, as this story leaves it

Written for the options the owner took: Ruling 1 A, Ruling 2 C, Ruling 3 A, Ruling 4 A. The other options' task text is retained below as put and is not carried out.

```text
server/
  core/                  # unchanged files, plus seams.go
  ports/ports.go         # Model, Voice, PackLoader. Nothing else.
  app/doc.go
  config/                # unchanged but for two comments
  adapters/
    model/               # was server/coach
    voice/               # was server/tts
    pack/doc.go
  storage/{schema,dbtest}/
  transport/             # gains client_wire_vocabulary_test.go
  identity/doc.go
  infra/{mail,github,geo}/doc.go
  cmd/{boundary,denyscan,requiredchecks,seamcheck}/
```

Each `doc.go` is a package clause and one comment saying what the spine's layer table gives the package (spine:35-43), and that it holds no code yet. It names no story.

### `server/core/seams.go` — the types the ports use

```go
// ModelRequest is one model call: the assembled prompt and nothing about the member.
type ModelRequest struct {
	Model        string     // the pinned identifier; empty means the adapter's default
	System       []Block    // in the caller's order
	Conversation []Exchange // oldest first
	MaxTokens    int
	Effort       Effort   // ignored by an implementation that does not report CapabilityEffort
	Thinking     Thinking // ignored by an implementation that does not report CapabilityThinking
}

// ModelChunk is one piece of a reply as it arrives.
type ModelChunk struct{ Text string }

type ModelResponse struct {
	Text      string
	Model     string // the identifier that answered
	Truncated bool
	Usage     ModelUsage
}

type ModelUsage struct{ Cached, Uncached, CacheWrite, Output int }

type Effort string

const (
	EffortLow    Effort = "low"
	EffortMedium Effort = "medium"
	EffortHigh   Effort = "high"
)

type Thinking string

const (
	ThinkingAdaptive Thinking = "adaptive"
	ThinkingOff      Thinking = "off"
)

type ModelCapability string

const (
	CapabilityCaching  ModelCapability = "caching"
	CapabilityEffort   ModelCapability = "effort"
	CapabilityThinking ModelCapability = "thinking"
)

type ModelCapabilities []ModelCapability // with Has(ModelCapability) bool

type SpeakCapability string
type ListenCapability string
type SpeakCapabilities []SpeakCapability
type ListenCapabilities []ListenCapability

// VoiceCapabilities is the voice seam's two capability sets (D-9).
type VoiceCapabilities struct {
	Speak  SpeakCapabilities
	Listen ListenCapabilities
}

// Pack is the verified supplier pack. It holds no table yet.
type Pack struct{}
```

- `Block` and `Exchange` are `core`'s own (`prompt.go:25`, `:37`). The adapter's copies go.
- `Effort` and `Thinking` are `core`'s words. Each adapter maps them to its vendor's.
  - The model adapter sends nothing for an empty `Effort` and refuses one that is none of the three with an error. The vendor's SDK accepts two higher values that `core` does not declare; no caller or test uses them.
  - An empty or unknown `Thinking` sends nothing, as today (`anthropic.go:153-165`).
- The reason `Thinking` is set per request moves onto the field's comment, in plain words: one adapter serves calls to models that accept different reasoning settings, and a refused classifier call ends the turn with nothing said (`coach.go:99-114` has it today).
- `Response.Stubbed` (`coach.go:145`) goes. Nothing sets it, and one test reads it (`coach_test.go:29`); that line goes with it.
- No speak or listen capability constant is declared. The first story that builds one declares it.

### `server/ports/ports.go`

```go
package ports

import (
	"context"

	"mentor.example/server/core"
)

type Model interface {
	// Stream makes one call. It hands each piece of the reply to emit as it arrives,
	// and returns the whole reply when the call ends. An error from emit ends the call.
	Stream(ctx context.Context, req core.ModelRequest, emit func(core.ModelChunk) error) (core.ModelResponse, error)
	Capabilities() core.ModelCapabilities
}

type Voice interface {
	Speak(ctx context.Context, sentence string) ([]byte, error)
	Capabilities() core.VoiceCapabilities
}

type PackLoader interface {
	Load() (core.Pack, error)
}
```

The file holds its imports, these three declarations and their comments. It holds no function, variable, constant or other type.

### `server/adapters/model`

- `git mv server/coach server/adapters/model`; `coach.go` becomes `model.go` and `coach_test.go` becomes `model_test.go`; the other three files keep their names. The package is `model`.
- `Config` is the adapter's own struct: `Vendor`, `Endpoint`, `APIKey`, `DefaultModel`. `Validate` requires a vendor and a default model, and refuses a forbidden default.
- `New(cfg Config) (*Adapter, error)`, `Stream`, `Capabilities` (returns all three model capabilities), `Config()`.
- **`Stream` today.** It makes the vendor call exactly as `Complete` does now, calls `emit` once with the whole reply's text, and returns the response. A nil `emit` is permitted and means the caller wants only the return value. The method's comment says the vendor call does not stream yet, and names no story. A refusal or an empty reply calls `emit` not at all. When `emit` returns an error, `Stream` returns that error and a zero response.
- **The forbidden-model rule** gets a copy here: an unexported fragment list and predicate, and `ErrForbiddenModel`. `Stream` refuses a forbidden identifier before the call, as `Complete` does today. `config` keeps its own copy and its own refusal at load. The two lists are one entry each, and a comment on each names the other (decision 4).
- `var _ ports.Model = (*Adapter)(nil)` sits beside the type.
- Error prefixes change from `coach:` to `model:`.
- The package imports `core`, `ports` and the vendor SDK. It does not import `config`. Its tests write model identifiers as literals.

### `server/adapters/voice`

- `git mv server/tts server/adapters/voice`; `tts.go` becomes `voice.go` and `tts_test.go` becomes `voice_test.go`. The package is `voice`.
- `Client`, `Config`, `New` and `Speak` keep their shape. `Capabilities` returns the zero `core.VoiceCapabilities`.
- `var _ ports.Voice = (*Client)(nil)`.
- Error prefixes change from `tts:` to `voice:`.

### `server/config`

Two comments change, and no code.
- `voice_sample_test.go:15` names a test by its old package.
- `config.go:176-178` says both enforcements call one function "so the two can never drift apart". After this story the adapter carries a copy. The comment is rewritten to say so, and to name the adapter's file.

Its keys, struct names, `Load` and the forbidden-model rule are Story 2.2's and Story 5.4's (dw:39; 1-2:607).

## The seam check, as this story builds it

It stays one command, `server/cmd/seamcheck`, standard library only, every file directly in that directory (fact 16). Its command line, its `-list` flag, its exit codes and its summary line's form do not change. `go run ./cmd/seamcheck .` stays the job's command.

### What it reads

- **The module path** comes from `go.mod`'s `module` line, read once in `load`. A missing `go.mod` or module line is exit 2. No assertion matches on a fragment of a module path.
- **A package's node** is its directory's first element under the module root, or the first two for `cmd/<name>`. The nodes are `core`, `ports`, `app`, `config`, `adapters`, `storage`, `transport`, `identity`, `infra` and each `cmd/<name>`.
- **An import is standard** when its first path element holds no dot and it is not under the module path.
- **Which files each assertion reads.** Assertions 2, 3 and 9(a) read test files too, and so does assertion 1's "nothing sits outside" limb. Every other new limb reads non-test files only.

### The registry: eighteen assertions

`registeredAssertions` goes from 10 to 18. The names below are what `-list` and a breach print.

| # | Name | What it asserts | Was |
|---|---|---|---|
| 1 | the layout exists and nothing sits outside it (AD-1) | Each of `core`, `ports`, `app`, `config`, `adapters/model`, `adapters/voice`, `adapters/pack`, `storage`, `transport`, `identity`, `infra/mail`, `infra/github`, `infra/geo` holds at least one non-test Go file, directly or in a package beneath it. Every directory with a Go file, test or not, is under a node. A Go file directly in `cmd/` is a breach. | new |
| 2 | the dependency graph (AD-1) | Every import of a module package follows the table below. | new |
| 3 | core and config import only the standard library (AD-1) | Every import in `core` and `config`, tests included, is standard, or is a package importing itself from its external tests. | 1, replaced |
| 4 | core does no I/O (AD-1) | Every standard import in a non-test `core` file is on the permitted list, and no such file uses a name on the clock list. A non-standard import is assertion 3's. | new |
| 5 | ports declares exactly Model, Voice and PackLoader (AD-2) | `ports`' non-test files hold exactly three interface types, declared under those names, and no declaration other than imports. | 6, replaced |
| 6 | port signatures use only core types, and Voice reports two capability sets (AD-2, D-9) | Every type in a port method's signature is permitted (below). `ports` imports only `context` and `core`. `Voice` has a `Capabilities` method returning `core.VoiceCapabilities`, which has exactly the fields `Speak` and `Listen`, of the types `core.SpeakCapabilities` and `core.ListenCapabilities`. | new |
| 7 | no vendor name in a port or a port type (AD-2, FR-9) | No identifier declared in `ports` or in `core/seams.go` contains a word on the vendor-name list, and a missing `core/seams.go` is a breach. | new |
| 8 | no exported interface outside ports (AD-2) | No non-test file outside `ports` and `cmd` declares an exported interface type. | new |
| 9 | vendor-calling code only under adapters (AD-2) | Three limbs, below. | new |
| 10 | routes are registered only in transport, and they are the named list (AD-1, E-11) | Every route registration is in `transport`. Each registration in `transport` resolves to a string, and the set of those strings equals the pinned list. | 5, replaced |
| 11 | no package outside cmd constructs a store (AD-10) | Two limbs, below. | new |
| 12 | only storage imports a Postgres driver (AD-1) | As assertion 2 today. | 2 |
| 13 | every member-data statement takes a member identifier (AD-9) | As assertion 3 today. | 3 |
| 14 | no background context on a request path | As assertion 4 today. | 4 |
| 15 | capture isolation | As assertion 7 today, and a missing platform directory or engine file is a breach. | 7 |
| 16 | the output filter never asks a model | Assertion 8's name limb, with `Stream` added to the names, and a missing `core/filter.go` is a breach. Its import limb goes: assertions 3 and 4 cover every import in `core`. | 8 |
| 17 | the fixed prompt block cannot be configured off the path | As assertion 9 today. | 9 |
| 18 | the statement selector never reads the time-of-day band | As assertion 10 today. | 10 |

`TestTheRegistryCountIsPinned` keeps requiring "capture isolation" by name, and now also requires the names of 1 to 11.

**The graph (assertion 2).** A package may import its own node. Beyond that:

| Node | May import |
|---|---|
| `cmd/<name>` | `config`, `transport`, `app`, `adapters`, `storage`, `identity`, `infra`, and `core` under Ruling 4 option A |
| `transport` | `app`, `identity` |
| `app` | `core`, `ports`, `storage`, `infra` |
| `identity` | `storage`, `infra` |
| `adapters` | `core`, `ports` |
| `storage` | `core` |
| `ports` | `core` |
| `core`, `config`, `infra` | nothing |

This is spine:47-70 arrow for arrow, with Ruling 4's one addition. The dotted "implement" arrow is read as an import edge (decision 1).

**Permitted signature types (assertion 6).** A predeclared type other than `any`; `context.Context`; `core.X` where `X` is a type declared in a non-test `core` file and, unless it is a struct, built only from permitted types (an alias or a defined type is followed to what it names, so a `core` name over `any` is refused); a slice, array, pointer, map or channel of permitted types; a function type whose parameters and results are all permitted. The check parses `core`'s type declarations itself. It needs no type checker.

**The permitted imports and the clock list (assertion 4).**
- Imports: `bytes`, `cmp`, `context`, `crypto/sha256`, `embed`, `encoding/hex`, `encoding/json`, `errors`, `fmt`, `maps`, `math`, `regexp`, `slices`, `sort`, `strconv`, `strings`, `sync`, `time`, `unicode`, `unicode/utf8`. That is today's ten and ten more that read nothing.
- Names: `time.Now`, `time.Since`, `time.Until`, `time.Sleep`, `time.After`, `time.Tick`, `time.NewTimer`, `time.NewTicker`, `time.AfterFunc`, `time.LoadLocation`, `time.Local`, `context.WithTimeout`, `context.WithTimeoutCause`, `context.WithDeadline`, `context.WithDeadlineCause`, `fmt.Print`, `fmt.Printf`, `fmt.Println`, `fmt.Scan`, `fmt.Scanf`, `fmt.Scanln`, and the builtins `print` and `println`. A name is matched wherever the selector appears, as a call or as a value.
- A story that needs another package in `core` adds it to the list with its reason.

**The vendor-name list (assertion 7).** Nine words: `anthropic`, `claude`, `openai`, `gpt`, `azure`, `elevenlabs`, `chatterbox`, `parakeet`, `modal`. Eight are the vendors, engines and hosts the record names (spine:292-293, :298, :304-306; prd:226, :792). `gpt` is added for the second vendor's model family, which the record does not name. An identifier is split into words at camel-case boundaries, underscores and the edges of a run of digits, case-insensitively, and a vendor word matches a run of adjacent words joined, whole: `OpenAIOrg`, `ElevenLabsVoice` and `GPT4Mode` are each caught. The list is one variable in the check's source. Whole-word matching matters: the last word sits inside the ordinary word "modality", which `core` already uses in an identifier (`server/core/filter.go:61`) and which a port type may use one day.

**Vendor-calling code (assertion 9).**
- **(a) SDK imports.** An import under `github.com/anthropics/` or `github.com/openai/` appears only under `adapters`, tests included.
- **(b) Outbound calls.** In non-test code, `http.Client`, `http.DefaultClient`, `http.Transport`, `http.DefaultTransport`, `http.NewRequest`, `http.NewRequestWithContext`, `http.Get`, `http.Post`, `http.PostForm`, `http.Head`, `smtp.SendMail`, and any `Dial…` of `net`, `crypto/tls`, `net/smtp`, `net/rpc` or `net/rpc/jsonrpc` appear only under `adapters`, `infra`, `identity` and `cmd`.
- **(c) Vendor hosts.** In non-test code, a string literal holding `api.anthropic.com`, `api.openai.com`, `openai.azure.com`, `api.elevenlabs.io` or `modal.run` appears only under `adapters` and `config`. The check's own directory is skipped, since the list lives there.

**Store construction (assertion 11).** In non-test code outside `cmd` and `storage`:
- **(a)** no call to an exported function of a `storage` package whose name begins `New` or `Open`;
- **(b)** no import of `storage/dbtest`.

The convention this rests on: a store is built only by its `New…` or `Open…` function.

**The route list (assertion 10).** The pinned list is the five patterns `transport` declares today (`transport.go:334-359`). A registration is a call of `Handle` or `HandleFunc` with two arguments, as today (`main.go:671-678`). Its pattern is a string literal, or an identifier that resolves to a string constant declared in the registering file's own package under `transport`. Anything else is a breach.

### What the new assertions find on the real tree today

Assertions 8, 9(c), 11 and 13's statement limb have nothing to find after this story: no exported interface, vendor host literal outside `adapters`, store or member-data statement exists. Their planted tests run on every build. The first store and the session path give them subjects.

### Tests

- The `tree` helper (`seamcheck_test.go:14-31`) writes a `go.mod` into every scratch tree, under a module path that is not the real one. Every planted test therefore also proves that no assertion depends on the real module path.
- Every assertion has a planted-violation test in `seamcheck_test.go`, with a clean case beside each plant.
- The two plants AC 5 names are tests of their own:
  - `TestAFourthInterfaceInPortsIsCaught` plants a recognition interface in `ports`, and separately a retrieval interface.
  - `TestANonStandardImportInCoreIsCaught` plants one import under the module path and one under a dotted host, neither on the old deny list.
- Assertion 7's test plants a field named `Modality` in a scratch `core/seams.go` as a clean case.
- `TestTheRealTreePasses` stays as it is. The capture test gains the direction it promised and never had: a marker with no client trees beneath it is a breach (1-1:285).

## Settled by the record

These are not put to the owner again. Each is applied as the record says.

- **`cmd/instance` is Story 2.2's** (fact 1). The check binds it from its first file.
- **The route check pins a named list** (E-11; fact 13).
- **Assertions 17 and 18 stay until their replacements land,** under plain names (fact 12).
- **Every file this story creates, moves or rewrites loses its archived identifiers** (dw:83). Task H4 lists the files. `core`'s existing files, `transport.go` and `config` keep theirs: this story does not rewrite them.

## Earlier instructions this story does not follow

- **"Archive seamcheck assertions 9–20 per E-11"** (dw:27). Nine of those twelve retired at Story 1.3 (dw:36). Of the three survivors, now 8, 9 and 10, the record's remaining archive is 9 and 10 (dw:38), and they stay until their replacements land.
- **E-11's "keeps generic rules 1-8"** (memlog:49). Ruling 2 and decision 9.
- **The acceptance text's `cmd/instance`** (fact 1).
- **"rename their 'constitution §4a' and 'owner ruling' names"** (dw:38) names assertions 9 and 10. Those phrases are in other names (fact 11). This story renames all of them.

## Tasks / Subtasks

### Preconditions

Stop and report if any of these fails.

- **P1.** `sprint-status.yaml` shows Story 1.8 as `done` (true at 32c0808).
- **P2.** The owner's read is recorded in this file, with Rulings 1 to 4 taken, and both changesets are marked APPROVED (true at this file's commit).
- **P3.** `git config --get scaffold.archive` prints the archive clone's path (`$ARCH`), and `git -C "$ARCH" status --porcelain --ignored` prints nothing.
- **P4.** From `server/`, at the branch's base: `gofmt -l .` prints nothing; `go vet ./...` exits 0; `go test -count=1 ./...` exits 0; the seam check prints "all 10 seam assertions pass".

### Working rules

- **Where to work.** A new worktree, `$WT`, on a branch `story/2-1-the-hexagonal-layout` cut from `origin/main`. Record that commit as `$BASE`. Scratch files go under `$SCRATCH`, outside the tree.
- **Paths.** Write `$WT`, `$ARCH` and `$SCRATCH`, never literal paths. The paths on this machine carry the owner's name (1-7 Trap 1).
- **Commits.** One commit per group, staged by name, never with `git add -A`. Check `git branch --show-current` in the same command as each commit. Every commit passes `gofmt -l .`, `go build ./...`, `go vet ./...`, `go test -count=1 ./...` and the seam check as it stands at that commit.
- **Binaries.** Build only with `-o` into `$SCRATCH`. A bare `go build ./cmd/x` leaves a binary that gets staged (1-8:709).
- **Reading the check.** `go build -o "$SCRATCH/seamcheck" ./cmd/seamcheck`, then `"$SCRATCH/seamcheck" .; echo "exit $?"` from `$WT/server`. `go run` hides exit code 2 (1-5:170).
- **Scans.** End every scan with `; echo "exit $?"`. `git grep` exits 1 when clean, 0 on a hit and 128 on a failed scan. Use `-P` or `-F`, never `-E` with `\b`. Exclude with `':(exclude)…'`, never `:!`.
- **Moves.** Use `git mv`. A file rewritten as heavily as `model.go` may still show as a delete and an add.
- **Identifiers.** Every file task H4 lists ends with no legal tag and no citation of the archived business's documents, rulings or story numbers (dw:83).
  - A reason worth keeping is restated in plain words.
  - Re-cite to an FR, AD, D or CCR identifier only after reading that identifier in the scaffold's PRD, spine or requirements file and finding it says the same thing. **Almost every FR, NFR and D number in these files today is the archived business's numbering.** The scaffold reuses many of the numbers for different rules, so a number that looks right is not evidence. Two files carry scaffold citations today: `voices_licence_test.go`, which Story 1.4 wrote, and the seam check's `emergency_literal_test.go`, which cites the scaffold's FR-20 and scaffold story numbers.
  - Name no story in a comment. Say what is not built yet, not which story builds it.
  - Never invent a citation. When none fits, keep the reason and drop the cite.

### Group A — the port types and the ports (AC 2, 3; Ruling 2; decisions 2, 3, 5, 6)

- [x] **A1.** Write `server/core/seams.go` as specified. Add `Has` to `ModelCapabilities`, and a test for it.
- [x] **A2.** Write `server/ports/ports.go` as specified.
- [x] **A3.** The commit checks. The seam check is still ten assertions and still green. Commit.

### Group B — the two practice commands (Ruling 1)

- [x] **B1. Option A.**
  1. Copy `server/cmd/practicemanifest` and `server/cmd/render-practice-scripts` to `$ARCH/legacy/story-2-1/server/cmd/`, beside Story 1.3's `legacy/story-1-3/`.
  2. Write `$ARCH/MANIFEST-story-2-1.tsv` in the form of `MANIFEST-story-1-7.tsv`: the source commit, then archive path, source path and SHA-256 for each file.
  3. Commit in the archive and push it. Record the archive commit.
  4. `git rm -r` both directories from the tree.
  5. `git grep -n -F -e practicemanifest -e render-practice-scripts -- . ':(exclude)_bmad-output'; echo "exit $?"` prints exit 1.
- [ ] **B1. Option B.** Leave both. In Group D, change the command's import to the new path with an alias other than `tts`, such as `voiceclient`: a local variable named `voice` shadows the package (`main.go:186-188`). In Group F, the graph table gains one row, `cmd/render-practice-scripts` may also import `cmd/practicemanifest`. Assertion 9(b) already permits `cmd`.
- [ ] **B1. Option C.** This work moves to the end of Group D, since `adapters/voice` does not exist before it. Rewrite the command: its two settings become flags, its health call moves into `adapters/voice` as a method, and `practicemanifest` moves into the command's own package. Its files join task H4's list. Until then, Group D changes the command's import as under option B.
- [x] **B2.** The commit checks. Commit.

### Group C — the model adapter (AC 1, 3, 7; Ruling 2; decisions 3, 4)

- [x] **C1.** `git mv server/coach server/adapters/model`; rename `coach.go` and `coach_test.go`. Change the package clause in all five files.
- [x] **C2.** Replace `Request`, `Response`, `Block`, `Exchange`, `Usage` and the two thinking constants with `core`'s types throughout. Map `core.Effort` and `core.Thinking` to the vendor's values. Delete `Stubbed`.
- [x] **C3.** Rename `Complete` to `Stream` with the `emit` parameter, as specified. Tests pass a collecting `emit` and assert both what it received and what was returned. Add one test that a nil `emit` is accepted, and one that `emit`'s error is returned.
- [x] **C4.** Add `Config`, its `Validate`, the rule's copy, `ErrForbiddenModel`, `Capabilities` and the `ports.Model` assertion. Remove the `config` import. Add a test that a forbidden default model is refused at `New`, beside the two per-call refusals already there (`coach_test.go:43`, `:99`).
- [x] **C5.** In the seam check: delete `checkCoachOneSignature`, `isModelCallSignature`, `flatten`, the registry entry and `TestCoachOneSignatureCatchesASecondModelCall`. `registeredAssertions` 10 → 9. Without this, the old assertion fails on the moved tree with "expected exactly one … found 0" (`main.go:741`).
- [x] **C6.** Change the error prefixes. Rewrite the package comment and every comment the identifier rule reaches in the five files.
- [x] **C7.** The commit checks (nine assertions, green). Commit.

### Group D — the voice adapter (AC 1, 7; Ruling 1; decision 5)

- [x] **D1.** `git mv server/tts server/adapters/voice`; rename `tts.go` and `tts_test.go`. Change the package clause in all three files; `voices_licence_test.go` keeps its name.
- [x] **D2.** Add `Capabilities` and the `ports.Voice` assertion. Add a test that the zero value is what it reports.
- [x] **D3.** Change the error prefixes, and the two comments in `server/config` (`voice_sample_test.go:15`; `config.go:176-178`).
- [x] **D4.** Rewrite comments under the identifier rule. The commit checks. Commit.

### Group E — the rest of the layout (AC 1)

- [x] **E1.** Write the six `doc.go` files: `app`, `identity`, `adapters/pack`, `infra/mail`, `infra/github`, `infra/geo`.
- [x] **E2.** `git mv server/storage/client_wire_vocabulary_test.go server/transport/`. It stays an external test package, renamed `transport_test`. Rewrite its comments under the identifier rule. Run it.
- [x] **E3.** The commit checks. Commit.

### Group F — the seam check (AC 4, 5; Rulings 2, 4; decisions 1, 7 to 11)

- [x] **F1.** `load` reads the module path from `go.mod`. The `tree` helper writes a `go.mod`. Add the node function. Delete `coreForbidden` and `checkCorePurity`.
- [x] **F2.** Assertions 1 to 4, each with its clean case and plants.
- [x] **F3.** Assertions 5 to 8, with AC 5's first named test.
- [x] **F4.** Assertion 9's three limbs and assertion 11's two limbs.
- [x] **F5.** Assertion 10: replace `transportRoutes` and its comment with the named list. Rewrite `TestTransportRouteCountIsPinned` as the list's test: a sixth route, a missing route, a renamed route, a route outside `transport`, and a pattern that does not resolve.
- [x] **F6.** Assertions 15 and 16: the existence checks, the capture test's missing direction, and assertion 16's import limb removed with the four import cases in `TestFilterNeverAsksAModelCatchesEachBreach` (`seamcheck_test.go:400-403`). Capture breaches report the path relative to the repository root: an absolute path carries the machine's user name into logs.
- [x] **F7.** Rename assertions 12 to 18 and every breach string, header comment and test message under the identifier rule, in all five files of the directory. Rewrite `main.go`'s header and the registry's comment: the eighteen, and the concordance in "Previous story intelligence".
- [x] **F8.** `registeredAssertions` = 18. Extend `TestTheRegistryCountIsPinned`.
- [x] **F9.** Build the binary and run it on `$WT/server`: exit 0, and the summary reads "all 18 seam assertions pass". Run `-list`. The commit checks. Commit.

### Group G — the record of the check (AC 6; Rulings 3, 4)

- [x] **G1.** `ci/required-checks.tsv`: the `seams` row's second column becomes "the layout, the dependency graph, the three ports and the seam assertions hold", and its third "FR-13; AD-1; AD-2; AD-10". The job key, the workflow and the shape test do not change.
- [x] **G2.** `go test -count=1 ./cmd/requiredchecks/` passes.
- [x] **G3. Ruling 3, option A.** Apply CHANGESET-pack-composition-2026-09-30's Edits 1 and 2 to the archived PRD and its addendum in one archive commit, and Edit 3 to `epics.md` in this tree. Run the changeset's checks, and mark the changeset APPLIED with the commit. If the session's classifier refuses the write, ask the owner once.
- [x] **G4. Ruling 4, option A.** Apply CHANGESET-ad1-commands-2026-09-30's Edit 1 to the spine in this tree, run the changeset's check, and mark the changeset APPLIED. If the session's classifier refuses the write, ask the owner once.
- [x] **G5.** Commit.

### Group H — scans and proofs (AC 1 to 7)

- [x] **H1.** From `$WT/server`: `gofmt -l .` prints nothing; `go build ./...`; `go vet ./...`; `go test -race -count=1 ./...` with `INSTANCE_REQUIRE_DB=1` and a scratch database (the README's Test section has the command); the seam check; `go run ./cmd/denyscan ..`; the boundary gate built into `$SCRATCH` and run on `..` with the work staged. Record each result line.
- [x] **H2. The test census.** `go test -list '.*' ./...` at `$BASE` and at the tip, with the package beside each name. Record the difference. Every test that disappears from a package is on this list, with its successor, or the census fails:
  - `TestSeamThreePurityCatchesAForbiddenImport` → assertion 3's tests;
  - `TestCoachOneSignatureCatchesASecondModelCall` → assertion 5's tests;
  - `TestTransportRouteCountIsPinned` → assertion 10's test;
  - the two tests in `storage`'s wire-vocabulary file → the same names in `transport`;
  - every test in `coach` and `tts` → the same name in `adapters/model` and `adapters/voice`, or a name that differs only by `Complete` → `Stream` and `Coach` → `Model`, each listed;
  - under Ruling 1 option A, `TestAnUnreachableEndpointIdentifiesNothing` and `TestTheSidecarClaimsThePerthWatermarkOnlyWhenChatterboxRenderedTheFile`, archived with their command.
- [x] **H3. The mutation table,** every row, (a) and (b). Record each as "RED n | GREEN 0". Record the clean-case rows and the test rows (2, 6a, 27, 32, 33) in the words their rows use.
- [x] **H4. The identifier scan.** The files: `server/adapters/**`, `server/ports/**`, `server/core/seams.go` and its test, `server/cmd/seamcheck/*.go`, the six `doc.go` files, `server/transport/client_wire_vocabulary_test.go`.
  - `git grep -n -P '\[LEG[A]L|[Cc]onstitution|[Aa]rchitecture §|§\s?\d|\bL[P]G\b|owner amendment|amendment [A-Z]\b|owner ruling|PRD (FR|§)|[Ss]tory \d+\.\d+|\bAR-\d|\bTK-[A-Z]|\b(NFR|FR|M|S|F|R|G|V|D)-\d|seam [1-6]\b' -- <those paths>; echo "exit $?"`
  - Every hit is either removed, or is a scaffold identifier the dev agent has read at its source and lists in the Dev Agent Record with the line it was read at. Fixtures in `seamcheck_test.go` that need such a string to test a rule build it by concatenation.
  - **Expected honest hits:** "D-9" in assertion 6's name and "FR-9" in assertion 7's, wherever the name is written; "D-9" in `seams.go`'s comment on `VoiceCapabilities`; FR-1 in `voices_licence_test.go` and FR-20 in `emergency_literal_test.go`, where they are kept. Keep each assertion name in one constant, so tests do not repeat the string. "AD-1", "AD-2", "AD-9", "AD-10" and "E-11" do not match the pattern.
  - Prove the scan fires first, on `server/transport/transport.go`.
  - Run the archive's forms scan over the same files, as Story 1.8's working rules have it.
- [x] **H5. The stale-name scan.** `git grep -n -P 'server/coach|server/tts|package (coach|tts)\b|\bcoach\.(Adapter|Request|Response|New)\b|\btts\.(New|Config|Client)\b' -- . ':(exclude)_bmad-output'; echo "exit $?"` prints exit 1, or every hit is a fixture in `seamcheck_test.go` written on purpose. Then the old error prefixes, in the adapters only: `git grep -n -P '"(coach|tts): ' -- server/adapters; echo "exit $?"` prints exit 1.

### Group I — the record

- [x] **I1.** `deferred-work.md`:
  - close dw:16's capture limb, and its existence check for the capture and filter scopes, with "**Closed by Story 2.1**" and what closed it;
  - close dw:55 under Ruling 1 option A or C; under option B, record the ruling against it;
  - dw:27 and dw:38's seam-check limbs: closed in part, saying which part stays (assertions 17 and 18; assertion 13's two limbs that scan no real file, carried to Stories 2.3 to 2.5; `transport`'s routes whose handlers left, carried to Story 5.2);
  - add this file's "Owed to later stories" under a new heading, and the pins of fact 19.
- [x] **I2.** `README.md`: no change is expected. If H5 finds a stale name there, fix it.
- [x] **I3.** `sprint-status.yaml`, the Dev Agent Record, the File List. Commit. Open the pull request.

### Review Findings

Code review, 1 October 2026, of f397763 against 0016e1f: Blind Hunter, Edge Case Hunter and Acceptance Auditor, then triage against the code. 0 decision-needed, 16 patch, 8 defer, 8 dismissed.

- [x] [Review][Patch] Assertion 7 cannot match the usual Go spellings of four vendor words. The splitter gives `OpenAI` → `open`+`ai`, `ElevenLabs` → `eleven`+`labs`, and keeps digits on (`GPT4` → `gpt4`, `Claude3` → `claude3`); fields `OpenAIOrg`, `ElevenLabsVoice`, `GPT4Mode` and `Claude3Hint` in `core.ModelRequest` pass all 18. Split at letter–digit boundaries too, and match a vendor word against every run of adjacent words joined, still whole; plant the four and keep the `Modality` clean case; restate the matching rule in "The vendor-name list" [server/cmd/seamcheck/layout.go:577]
- [x] [Review][Patch] Assertion 7 passes on nothing when `core/seams.go` is renamed or missing. Make a missing file a breach, as assertions 15 and 16 now do [server/cmd/seamcheck/layout.go:605]
- [x] [Review][Patch] Assertion 6 accepts `any` through a `core` alias: `type Blob = any` and `Raw(v core.Blob) core.Blob` on a port pass all 18. Resolve a `core` alias to the type it names before permitting it [server/cmd/seamcheck/layout.go:440]
- [x] [Review][Patch] Assertion 6's capability limb reads field names only: `Speak bool; Listen bool` passes. Require the field types `core.SpeakCapabilities` and `core.ListenCapabilities` [server/cmd/seamcheck/layout.go:515]
- [x] [Review][Patch] Assertion 10 resolves route constants by bare name across every package under `transport`, so a same-named constant in a sub-package walked first can hide an unlisted route. Key constants by directory and resolve in the registering file's own directory [server/cmd/seamcheck/layout.go:774]
- [x] [Review][Patch] Assertion 9(b) misses `http.DefaultTransport` and `http.Transport` (a `RoundTrip` outside `adapters` passes), and the dial calls of `net/smtp` and `net/rpc`. Add them to the names and to limb (b)'s text [server/cmd/seamcheck/layout.go:678]
- [x] [Review][Patch] Assertion 4's clock list misses `time.Local`, `context.WithTimeout` and `context.WithDeadline`, each of which reads the host's clock or zone. Add them; nothing in `core` uses them [server/cmd/seamcheck/layout.go:254]
- [x] [Review][Patch] Assertion 1's "a Go file directly in `cmd/` is a breach" has no plant. Add `cmd/x.go` to its test [server/cmd/seamcheck/seamcheck_test.go:555]
- [x] [Review][Patch] Filter assertion's comment says assertion 3 holds `core`'s imports; the network and database packages the removed limb refused are standard library, and only assertion 4 refuses them. Name both [server/cmd/seamcheck/filter_isolation.go:25]
- [x] [Review][Patch] `withFiles`'s comment names another function and says a nil value deletes; an empty string does [server/cmd/seamcheck/seamcheck_test.go:487]
- [x] [Review][Patch] Archived wording survives in files task H4 covers: the fixed block's old letter label in five test labels, and "coach" in two comments [server/cmd/seamcheck/seamcheck_test.go:324; server/adapters/model/anthropic.go:44]
- [x] [Review][Patch] The default-model fallback is untested: every test sets `Model`, and the fake vendor answers the same identifier whatever was sent. Add a test with an empty `Model` that reads the model off the request body [server/adapters/model/model.go:145]
- [x] [Review][Patch] `Validate` trims the vendor name and `newClient` does not, so `" anthropic"` passes validation and fails as unsupported. Normalise once [server/adapters/model/model.go:116]
- [x] [Review][Patch] `TestAnUnknownEffortIsRefused` writes its call counter on the server's goroutine and reads it on the test's, a race report on the regression it exists to catch. Use an atomic [server/adapters/model/model_test.go:222]
- [x] [Review][Patch] The dot-import gap is recorded for assertion 4 only. It also hides names from 9(b), 10 and 11(a), and a method value (`hf := mux.HandleFunc`) hides a route from 10. Extend the deferred-work line [_bmad-output/implementation-artifacts/deferred-work.md:134]
- [x] [Review][Patch] Mutation row 25 is recorded as run in a function beside `transport.Route`, a substitute for the named plant. `Route` has `mux` in scope; run the row as named, (a) and (b), and record that [this file, Debug Log, H3 row 25]
- [x] [Review][Defer] The walk sees only `.go` files it reaches: it skips `testdata` and `vendor` (a `testdata` package imported by path compiles and is never read), does not follow a directory symlink, reads no assembly, and counts `import "C"` and a dotless module wired by `replace` as standard [server/cmd/seamcheck/main.go:115] — deferred, pre-existing
- [x] [Review][Defer] Syntactic indirection passes the name-matching limbs: an alias or defined type over an interface (8), a host split across a concatenation (9c), an aliased `context` import (14). Decision 11 holds these to review [server/cmd/seamcheck/layout.go:659] — deferred, pre-existing
- [x] [Review][Defer] Assertion 14 treats a `main.go` at any depth under `cmd/` as an entrypoint, which matters once `cmd/instance` has sub-packages [server/cmd/seamcheck/main.go:180] — deferred, pre-existing
- [x] [Review][Defer] Moved model client: an empty reply that is not a refusal returns silence with no error; a context-window stop is not marked truncated; an empty block drops its cache marker; no guard on a zero token bound, an empty conversation or a leading assistant turn [server/adapters/model/anthropic.go:88] — deferred, pre-existing
- [x] [Review][Defer] Moved tests read shallowly: the structural request tests read top-level fields only, and the cancellation test reaches only the pre-check [server/adapters/model/reflect_test.go] — deferred, pre-existing
- [x] [Review][Defer] Moved voice client: its error carries up to 2 KB of the service's body; a 200 that is not audio is returned as audio; a blank sentence is sent; a trailing slash on the endpoint doubles it [server/adapters/voice/voice.go:103] — deferred, pre-existing
- [x] [Review][Defer] `Adapter.Config()` returns the credential with the rest of the configuration, and `Config` has no redacting formatter [server/adapters/model/model.go:172] — deferred, pre-existing
- [x] [Review][Defer] An error from `emit` returns a zero response, so a billed call's usage is lost. This story's contract says so; it matters once the vendor call streams [server/adapters/model/model.go:151] — deferred, the story's own contract

## Guards made to fail on purpose — the mutation table

Each row runs twice:
- **(a)** the product is mutated, and the guard must catch it;
- **(b)** the guard is neutered, with the mutation kept, and the run must go green.

A row whose (b) cannot go green proves nothing.

**How to run the rows.**
- Mutations are made in the working tree and restored with `git checkout -- <file>` or by deleting the planted file. Nothing is committed.
- A neutering makes the guard's reporting unreachable and leaves every other statement in place: a constant-false condition around the statement that appends the breach. Never delete code (1-3:539), and never disable a loop's `continue`.
- The seam check's own package must still build after a neutering. A neutering that does not compile reads red falsely (1-5:578). Build the binary after each and read its exit.
- "The check" is the built binary run on `$WT/server`.
- Several plants break the Go build of the package they are planted in: an import cycle, an adapter that no longer meets its port, a missing field. That is expected: the check parses source and does not need the build.
- Where a plant trips two assertions, the row says so, and (b) neuters both.

| # | Guard | (a) Mutation | Expected red | (b) Neutering |
|---|---|---|---|---|
| 1 | assertion 1, existence | delete `server/infra/geo/doc.go` | exit 1 naming `infra/geo` | assertion 1's existence limb |
| 2 | assertion 1, a node with only sub-packages | the clean tree | exit 0: `storage` passes through `schema` and `dbtest` | — (a clean-case row) |
| 3 | assertion 1, outside the layout | add `server/helpers/x.go`, `package helpers` | exit 1 naming `helpers` | assertion 1's node limb |
| 4 | assertion 2 | `import _ "mentor.example/server/config"` in `adapters/model/model.go` | exit 1 naming `adapters → config` | assertion 2 |
| 5 | assertion 2, tests bound | the same import in `adapters/model/model_test.go` only | exit 1 naming the test file | assertion 2 |
| 6 | assertion 2, transport | `import _ "mentor.example/server/storage/schema"` in `transport/transport.go` | exit 1 | assertion 2 |
| 6a | assertion 2, a command and `core` (Ruling 4) | `import _ "mentor.example/server/core"` in `cmd/boundary/main.go` | option A: exit 0, and this is a clean-case row; option B: exit 1 naming `cmd/boundary → core` | under option B, assertion 2 |
| 7 | assertion 3, module import (AC 5) | `import _ "mentor.example/server/ports"` in a new `core/planted.go` | exit 1, two breaches: assertions 2 and 3 | assertions 2 and 3 |
| 8 | assertion 3, outside import (AC 5) | `import _ "golang.org/x/text/language"` in `core/planted.go` | exit 1 naming assertion 3 | assertion 3 |
| 9 | assertion 3, config | `import _ "mentor.example/server/core"` in `config/config.go` | exit 1, two breaches: assertions 2 and 3 | assertions 2 and 3 |
| 10 | assertion 3, tests bound | a dotted-host import in a new `config/planted_test.go` | exit 1 naming the test file | assertion 3 |
| 11 | assertion 4, import | `import _ "os"` in `core/planted.go` | exit 1 | assertion 4's import limb |
| 12 | assertion 4, clock | `var _ = time.Now` with `import "time"` in `core/planted.go` | exit 1 naming `time.Now` | assertion 4's name limb |
| 13 | assertion 5, fourth interface (AC 5) | `type Recognition interface{ Recognise() }` in `ports/ports.go` | exit 1 | assertion 5 |
| 14 | assertion 5, a missing port | rename `PackLoader` to `Loader` | exit 1, two breaches under assertion 5: an extra, a missing | assertion 5 |
| 15 | assertion 5, other declarations | `func Helper() {}` in `ports/ports.go` | exit 1 | assertion 5's other-declaration limb |
| 16 | assertion 6, signature | add `Raw(v any)` to `Model` | exit 1 naming `any` | assertion 6's signature limb |
| 17 | assertion 6, imports | `import _ "os"` in `ports/ports.go` | exit 1 | assertion 6's import limb |
| 18 | assertion 6, two sets | remove the `Listen` field from `core.VoiceCapabilities` | exit 1 | assertion 6's capability limb |
| 19 | assertion 7 | add a field named for a model vendor to `core.ModelRequest` | exit 1 naming the field | assertion 7 |
| 20 | assertion 8 | `type Retriever interface{ Retrieve() }` in `app/doc.go` | exit 1 | assertion 8 |
| 21 | assertion 9(a) | the model SDK's import in a new `app/planted.go` | exit 1 | assertion 9's limb (a) |
| 22 | assertion 9(a), tests bound | the same import in a new `app/planted_test.go` | exit 1 | assertion 9's limb (a) |
| 23 | assertion 9(b) | `var _ = http.DefaultClient` with the import in `transport/transport.go` | exit 1 | assertion 9's limb (b) |
| 24 | assertion 9(c) | a string constant holding a model vendor's API host in `app/planted.go` | exit 1 | assertion 9's limb (c) |
| 25 | assertion 10, a sixth route | `mux.Handle("GET /v1/extra", nil)` in `transport.Route` | exit 1 naming the pattern | assertion 10's list limb |
| 26 | assertion 10, outside transport | `http.HandleFunc("/x", nil)` in `app/planted.go` | exit 1, one breach: the list compares only `transport`'s registrations | assertion 10's package limb |
| 27 | assertion 11(a) | its test's plant: a scratch tree where `app` calls `storage.NewThing()` | the test passes; with limb (a) neutered the test fails | run as described |
| 28 | assertion 11(b) | `import _ "mentor.example/server/storage/dbtest"` in `app/planted.go` | exit 1 naming assertion 11 (the graph lets `app` import `storage`) | assertion 11's limb (b) |
| 29 | assertion 15, missing platform | point the iOS entry's `dir` (`capture_isolation.go:91`) at a name that does not exist | exit 1 | the new breach on a missing directory, with the `continue` kept |
| 30 | assertion 16, missing file | point `filterFile` at a name that does not exist | exit 1 | the new existence check |
| 31 | the registry count | register a nineteenth entry without raising the count | the binary exits 2 | raise the count |
| 32 | the forbidden model, per call | neuter the adapter's per-call refusal | the two per-call tests fail | — (a test row: the mutation is the neutering) |
| 33 | the forbidden model, at construction | neuter `Config.Validate`'s refusal | the construction test fails | — |

## Dev Notes

### Governing documents, read at these versions

- **The PRD,** archived, final, approved 26 September 2026, as amended to 30 September 2026. §4.3 is prd:221-272. D-6a, D-6b and D-9 are prd:790-829.
- **The architecture spine,** `_bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md`, final, approved 27 September 2026, updated 28 September. AD-1 is spine:74-78, the diagram spine:47-72, AD-2 spine:80-84, AD-10 spine:132-142, AD-18 spine:196-200.
- **The spine's decision log,** archived. E-10 is memlog:48, E-11 memlog:49, the endorsement memlog:53.
- **`docs/companion-chatbot-requirements.yaml`.** CCR-37 (`:377`) binds what reaches a model vendor. This story moves the client and changes no payload.

### What this story is, and is not

It is: the package layout; the three port declarations and the `core` types they use; the two existing vendor clients moved behind them; the seam check rebuilt to assert the shape.

It is not:
- the composition root, `config`'s keys, health or the outbound allow-list (Story 2.2);
- any store, role, pool or migration (Stories 2.3 to 2.5);
- the pack loader, its tables or overlay composition (Story 2.6);
- a vendor call that streams, a second model vendor, the pin check or a newer SDK (Stories 5.3, 5.4);
- a listen call, the mark step, a clone (Stories 5.6, 5.8, 5.11);
- the session socket or any change to `transport`'s routes or wire words (Stories 5.1, 5.2);
- a change to any client;
- a change to `go.mod` or `go.sum` (decision 12).

### Traps

1. **Every commit stays green.** Group B comes before Group D so that no command imports a package that has moved. C5 is in Group C's commit so the old one-signature assertion does not fail on the moved tree.
2. **`gofmt` realigns neighbours.** After any removed field or map entry, run `gofmt -l .` before committing (1-2:162).
3. **The registry is positional.** `-list` numbers by position, and records cite those numbers. The concordance below is the only mapping; put it in `main.go`'s comment.
4. **denyscan reads everything outside two directories.** Keep every vendor word, SDK prefix and host literal in a `.go` file directly in `server/cmd/seamcheck`. Do not add a sub-package, a `testdata` directory or a non-Go fixture there.
5. **The secret scan excludes nothing.** A fixture that needs a key-shaped string builds it by concatenation (1-5 decision 14). This story should need none.
6. **The boundary gate reads the index.** Run it on staged changes before each push.
7. **Assertion 7 matches whole words.** A fragment match would be red on any port type with "modality" in a name. Keep the clean case in the test.
8. **Assertion 4's clock list reads names, not imports.** `time.Duration` and `time.Time` as data are permitted.
9. **`embed` needs its file.** `core/filter.go` embeds `lexicon.txt`, whose digest is pinned (1-2:891). Do not touch either.
10. **Tests in `adapters/model` used `config`'s defaults.** Write the identifiers as literals. Do not import `config` from a test: assertion 2 binds tests (mutation row 5).
11. **`go vet` on a package that is only `doc.go`** passes. `go test` prints "no test files". Neither is a failure.
12. **Old story numbers in surviving comments are the archived backlog's.** Outside the files task H4 lists, do not "fix" them (1-3:595).
13. **`cp -R` of a worktree copies its `.git` file** (1-2:516). Make scratch copies with `git worktree add` or `git clone --local`.
14. **`modelCallNames` gains `Stream`.** Check first that `core/filter.go` declares or calls nothing of that name.
15. **The identifier rule is about 460 comment lines,** most of them in the seam check (the round-one trial's count). The old route-count comment's per-route reasons survive in `transport.go`'s own comments; do not carry them into the check.

### Testing standards

- `-count=1` on every run. A cached green is not a run (1-8:899).
- The database tests need `INSTANCE_REQUIRE_DB=1` and a scratch database, never a development one. Without the variable seven tests in `storage/schema` skip.
- The seam check's own tests run in the `test` job under `-race`. Its plants are scratch trees.
- A planted test asserts the breach's assertion name, not only that something failed.

### Previous story intelligence

- **The assertion concordance.** For any record citing a number from before this story:

  | Before | After |
  |---|---|
  | 1 (core purity) | replaced by 3 and 4 |
  | 2 (storage exclusivity) | 12 |
  | 3 (member identifier) | 13 |
  | 4 (request context) | 14 |
  | 5 (route count) | replaced by 10 |
  | 6 (one model signature) | replaced by 5 |
  | 7 (capture isolation) | 15 |
  | 8 (filter never asks a model) | 16 |
  | 9 (fixed prompt block) | 17 |
  | 10 (time-of-day band) | 18 |

  dw:36 holds the mapping from the numbers before Story 1.3.
- **Story 1.6** fixed how a check reaches the status: a job, its row and its `needs:` entry in one commit (1-6:750). This story adds no job.
- **Story 1.8** ran its proofs through a built binary and staged plants (1-8:497-514).
- **Story 1.1b** showed eight scopes passing on stale paths, and named capture isolation as the ninth (1-1b:33-48). The eight left with their assertions. The ninth is closed by assertion 15 here.

### Git intelligence

The last five commits on `main` are Story 1.7's development and Story 1.8's create-story, development and two reviews. None touches `server/core`, `server/coach`, `server/tts`, `server/config` or `server/transport`. `server/cmd/seamcheck` last changed at Story 1.6, which removed a workflow shape test from it; its assertion code last changed at Story 1.3.

### Project Structure Notes

- The layout is the spine's Structural Seed (spine:353-361).
- `storage/schema` and `storage/dbtest` stay where they are; both are in the `storage` node.
- The four gate commands import nothing from the module, so the graph does not bind them yet.
- The Python service's directory, the clients, `ci/` and the workflow do not move.

### References

- Acceptance text: epics:559-574. Epic 2: epics:555-557.
- FR-9 to FR-13: prd:225-272. The glossary's two seam entries: prd:123-124.
- D-9's trade-off, which assertion 6 carries: prd:829.
- AD-1, AD-2, AD-10: spine:74-84, :132-142. The layer table: spine:35-43.
- E-10, E-11: memlog:48-49.
- The record owed here: dw:16, :27, :36, :38, :55; 1-1:283-287; 1-3:221, :696.

## Owed to later stories

- **Story 2.2.**
  - Creates `server/cmd/instance`. The graph binds it from its first file.
  - `config` is its to rebuild. The model adapter's `Config` is filled from it there. A predicate passed in by the composition root could give the forbidden-model rule one source again.
  - Adds `/healthz` and `/readyz` to assertion 10's list (epics:589).
  - The seam check does not yet assert "`config.Load` is the only reader of the environment" (AD-20). Story 2.2's acceptance text owns it (epics:586). Readers outside `config` today: `cmd/requiredchecks/main.go:60`, `storage/dbtest/dbtest.go:30-32` and `:86-88`, and two scans of the whole environment at `cmd/boundary/main.go:476` and `cmd/denyscan/history.go:188`.
  - Its tests in `transport` cannot import `storage/dbtest`: tests are bound by the graph.
- **Under Ruling 4 option B, any story whose command calls `core`** (the copy check at 11.2 for certain; likely the lexicon check at 3.1, the judge validation command at 7.4 and the gate commands of Epic 12) brings its own changeset to AD-1's diagram.
- **Stories 2.3 to 2.5.**
  - The first store makes assertions 11 and 13 find real code.
  - Assertion 11 rests on a convention nothing enforces yet: a store is built only by its `New…` or `Open…` function, and its fields are unexported, so a literal built elsewhere is useless. The first store story adds the limb that holds `storage` to it.
  - Assertion 13 demands a member identifier on every statement in `storage`. AD-9 has three classes of table, so it is re-keyed to member-linked tables when the schedule lands (Story 2.4). Its `Handle()` limb is re-keyed or retired with it.
- **Story 2.6.** Fills `core.Pack` and writes the loader under `adapters/pack`. FR-12 and epics:655 list different tables (fact 6).
- **Stories 2.6, 2.7 and 5.1.** The directory their build step copies assets into (spine:275) sits inside a node, or assertion 1 is red.
- **Stories 2.7, 2.8 and 4.2 to 4.4.** Each route they add joins assertion 10's list. The assertion sees only the standard library's `Handle` and `HandleFunc`; routes a mounted provider registers inside itself are outside it.
- **Story 4.2.** The identity provider's storage and sign-in by email run statements with no member identifier. Assertion 13 is re-keyed before then.
- **Story 5.2.** Replaces assertion 10's route list and carries dw:38's dead routes. Brings an AD-1 changeset if `transport` needs `core`'s types.
- **Story 5.3.**
  - Makes the vendor call stream, without changing `Stream`'s signature.
  - May add fields and capabilities the port types lack: a stop reason or refusal flag on the response, which per-sentence filtering will need once text is handed out before the call ends (AD-25), and the judge's structured output (addendum:124).
  - Moves the SDK pin and runs `go mod tidy` with it.
  - `ModelUsage`'s four figures are one vendor's shape; FR-9 forbids a vendor-specific column in session metrics (prd:228).
  - Capabilities are reported per adapter. Effort and thinking are refused by some models of one vendor, so the report may need to be per model.
- **Story 5.4.** Decides the forbidden-model rule's future, and gives it one home (1-2:607). Until then it has two copies.
- **Story 5.5.** "The record is canonical" gets its assertion when a record exists again (fact 21).
- **Stories 5.6, 5.8, 5.11.** Each declares the speak or listen capability it builds. Under Ruling 2 option C, Story 5.8 adds the listen call to `Voice`. It never adds a second interface: assertion 5 refuses one.
- **Story 5.8.** The Go-to-GPU link is a WebSocket (spine:339; AD-5). Assertion 9(b) reads the standard library's dial and client names only, so a WebSocket library's dial outside `adapters` would pass. That story extends the limb when it picks the library.
- **Story 5.11.** The commercial voice vendor's SDK is pinned as a Python package (spine:305), and AD-4 says only the Go service calls a voice vendor (spine:96). The seam check reads Go only. That story settles where the call lives.
- **Stories 5.5 and 6.7.** Retire assertions 17 and 16's subjects as the session path replaces them. Story 5.2 or 6.4 retires assertion 18 with the client's band.
- **Story 6.4.** Under Ruling 1 option A, the archived practice command is prior art for its freeze command (epics:1289).
- **Any story that puts new work in `core`.** Assertion 4's permitted list is expected to grow: typed identifiers rendered in base32 (spine:268) and canonical serialisation (spine:274) will each need a package that is not on it.
- **Epic 4, Story 4.7, Story 8.4.** Each brings its own AD-1 changeset if it needs `identity → core`, `infra → core` or `app → identity` (fact 20).
- **Story 12.5.** Its meta-test finds this check's planted tests in `seamcheck_test.go`.
- **Epic 10.** Assertion 15's client capture modules leave with on-device recognition (E-14).
- **Whichever story first needs them.** The toolchain and pgx pins (fact 19).

## Owner rulings taken at the read — 30 September 2026

- **Ruling 1, option A.** Both practice-script commands move to the archive under `legacy/story-2-1/`. AC 7 is withdrawn for their two tests. Rejected: keeping both as they are; keeping both and rewriting them.
- **Ruling 2, option C.** The model port declares the streaming call now, and today's client hands over its reply as one piece until Story 5.3. The voice port declares speak and reports both capability sets; the listen call joins the same interface at Story 5.8. E-11's one-signature rule is withdrawn and replaced by assertion 5. Rejected: declaring only what today's code does; declaring the listen call now.
- **Ruling 3, option A.** CHANGESET-pack-composition-2026-09-30 is approved, Edits 1 to 3. Task G3 applies it. Rejected: the loader composes; leaving both texts.
- **Ruling 4, option A.** CHANGESET-ad1-commands-2026-09-30 is approved, Edit 1. Task G4 applies it. Rejected: the diagram as drawn.
- **The thirteen engineering decisions** are endorsed as one batch, as listed.

What this fixes in the tasks: B1 is option A's steps only; the graph table's `cmd` row includes `core`; mutation row 6a is a clean-case row.

## For the owner's read — four rulings, thirteen decisions, and no step of your own unless a changeset write is refused

Retained as put. Every item was taken above.

### (a) The rulings, one at a time

**Ruling 1: the two practice-script commands** (fact 7).

`render-practice-scripts` turns script text into audio files through the voice service. `practicemanifest` reads the script list it works from. Nothing uses either: no build, no workflow, no client.

The record treats them as the scaffold's own code, not as archived material. The scope report classed one as scaffold and one as split, and Story 1.2 found the split part was comments only (1-2:779). You kept both at Story 1.3, and the practice path they served has no later story (1-3:213). The record left them to this story (dw:55).

The seam check this story builds would be red on one thing: the command imports a library under `cmd/`, which the check refuses because it treats each command as its own node (decision 1). The command also reads its settings from the environment and calls the voice service itself. The spine gives those to `config` and to an adapter (spine:212, :40), but this story's check does not assert the first, and it permits outbound calls from commands.

- **Option A (recommended): move both to the private archive.**
  - They are kept under `legacy/story-2-1/`, as prior art for Story 6.4's freeze command: "synthesised once by a freeze command and frozen, marked when frozen" (epics:1289).
  - The check has no exemption on its first day.
  - **Cost:** the template loses 366 lines of scaffold-classed code and 168 lines of tests that pass today. AC 7, "the existing Go tests pass after the move", is withdrawn for those two tests.
- **Option B: keep both as they are.**
  - The check permits one import by name.
  - **Cost:** one named exception in the check from its first day, for code nothing uses. Story 2.2 inherits one more reader of the environment; the tree already has others (Owed, Story 2.2).
- **Option C: keep both and rewrite them to fit.** The two settings become flags, the health call moves into the voice adapter, and the library moves into the command.
  - **Cost:** new work, and a new method on the voice adapter, for a command nothing uses.

**Ruling 2: how much of the spine's shape the ports declare now** (facts 3, 5, 22).

The ports this story declares are what Stories 5.3 to 5.8 build against. Two of your rulings describe more than today's code does.

- **The model call streams.** AD-18: "every model call is synchronous and streams its reply" (spine:200); E-10 (memlog:48). Today's client makes one call and returns the whole reply.
- **The voice seam listens.** D-9: "The voice seam has two directions, **speak** and **listen**, in one interface" (prd:821). Today's client only speaks.

- **Option A: declare only what today's code does.** The model port is today's one call. The voice port is today's speak call. Both report capability sets.
  - **Cost:** the model port is not the one AD-18 describes, and Story 5.3 changes a port other code already depends on. The voice port has one direction until Story 5.8.
- **Option B: declare both now.** The model port's call takes a function that receives the reply in pieces. The voice port gains a listen call taking audio and returning transcripts.
  - **Cost:** the PRD's addendum gives the listen call's outline: "'Listen' takes a stream and returns final transcripts with end-of-turn timing" (addendum:125). The messages it carries are Story 5.1's, so its types would be fixed before that schema exists, and today's client would answer it with an error.
- **Option C (recommended): the streaming call now, the listen call at Story 5.8.**
  - The model port has AD-18's shape from the start. Today's client does not stream: it hands over its reply as one piece, and its comment says so. Story 5.3 can make the vendor call stream without changing the call's signature. Later stories may still add fields to the types it carries.
  - No member hears the non-streaming client: sessions open only in dev builds until Epic 6 closes (epics:1011).
  - The voice port declares speak and reports both capability sets, with the listen set empty. The check refuses a separate recognition interface, which is the failure D-9 and FR-13 name.
  - **Cost:** until Story 5.8, D-9's "two directions" is a capability set with nothing in it, not a call.

**Under every option, one endorsed rule is withdrawn.** E-11 says the check "keeps generic rules 1-8" (memlog:49), and one of the eight is that the model client exposes exactly one call (`main.go:715-718`). FR-9 requires two implementations of the model seam, and each carries the call. The rule is replaced by "`ports` declares exactly three interfaces". You accepted a withdrawal of another of the eight at Story 1.3, when its subject left the tree (1-3:678). Here the subject stays, and a different rule replaces the old one.

**Ruling 3: FR-12's sentence on where overlays are composed** (fact 6; CHANGESET-pack-composition-2026-09-30).

FR-12 says "the loader composes the two at load" (prd:267). AD-14 says a `core` function composes them, and AD-15 gives the loader verification only (spine:171, :177). You approved the spine after the PRD, and Story 2.6's acceptance text follows the spine (epics:659). The PRD sentence was never changed. The port this story declares takes no overlays, so it follows the spine.

- **Option A (recommended): approve the changeset.** Edit 1 aligns FR-12's sentence with AD-14, Edit 2 aligns the addendum's, and Edit 3 aligns the summary line in `epics.md`. None changes behaviour.
- **Option B: the loader composes, as FR-12 says.** The port takes the overlays, and the spine needs a changeset to AD-1, AD-14 and AD-15.
  - **Cost:** it reopens a point the spine's review closed, and puts a policy decision in an adapter.
- **Option C: leave both texts.** The port follows the spine, and Story 2.6 brings the question.
  - **Cost:** this story fixes the port against the PRD's words without your approval of the change.

**Ruling 4: whether a command may import `core`** (fact 20; CHANGESET-ad1-commands-2026-09-30).

AD-1's diagram draws one command, the instance, with no arrow to `core`. AD-1's rule says more: every policy decision "is a `core` function that both the session path and CI call" (spine:78). CI runs commands. The diagram also says "No arrow may be added without amending AD-1" (spine:72). The check this story builds makes the diagram binding for the first time, so the gap has to be settled one way.

No command imports `core` today. The first that will is likely Story 3.1's CI lexicon check (epics:737). Story 11.2's copy-check command certainly will (epics:1913).

- **Option A (recommended): approve the changeset.** Edit 1 adds one arrow, `cmd → core`, and one sentence saying every command under `cmd/` is bound by the `cmd` node's arrows.
  - **For it:** it makes the diagram say what AD-1's rule already says.
  - **Cost:** the composition root may import `core` too, which the diagram did not draw.
- **Option B: the diagram as drawn.** The check refuses `cmd → core`.
  - The check still reads every command as the diagram's `cmd` node, which the spine then does not state.
  - **Cost:** each story whose command calls `core` brings you its own AD-1 changeset. The record names one outright: Story 11.2's copy-check command "runs the `core` lexicon and claims checks" (epics:1913). Story 3.1's CI lexicon check "runs the same function" (epics:737), and Story 7.4's judge validation command (epics:1467) and Epic 12's gate commands are likely.

Neither option adds the other arrows fact 20 lists. Each of those waits for the story that needs it.

### (b) Engineering decisions to endorse as one batch

1. **The check enforces the diagram as drawn, with Ruling 4's answer.**
   - The dotted "implement" arrow is read as an import: `adapters` may import `ports`, so each adapter carries a compile-time line proving it meets its port.
   - Each command is its own node. A command may import what the `cmd` node's arrows allow, and not another package under `cmd/`. The diagram draws one command node, so this is stricter than drawn.
   - Test files are bound too. A test in `transport` cannot reach the database helper.
2. **Each port also reports its capabilities,** as a set of values declared in `core`. Three model capabilities are declared: caching, effort, thinking (prd:228). The addendum also lists streaming, which Ruling 2 makes the call's shape, not a capability, and structured output for the judge (addendum:124); the story that builds the judge declares that one. No voice capability is declared until a story builds one.
3. **Effort and thinking are `core`'s own words, and each adapter translates them.** FR-9: "The interface carries no vendor-shaped knob" (prd:228). Today the request passes one vendor's strings through. `core` declares three effort levels; the vendor has two higher ones that nothing uses.
4. **The forbidden-model rule has two copies until Story 5.4.**
   - `config` keeps its rule and its refusal of all three model settings at load.
   - The adapter may not import `config` (spine:72), so it carries a copy for its refusal when it is built and before each call.
   - **What is lost:** one source. Today both places call one function. No test in `config` or in the adapter can tie the two copies together, because neither may import the other. A test under a command could, and none is written here. Each is one fragment long, and a comment on each names the other.
   - The rule is the archived business's, and Story 5.4 decides whether the scaffold keeps it (1-2:607). Moving it into `core` would give it a standing the scaffold's PRD does not. Story 2.2's composition root could pass the rule in and restore one source.
5. **The voice port's speak call keeps today's shape** until Story 5.6 returns marked audio.
6. **`PackLoader` is `Load() (core.Pack, error)`, and `core.Pack` is empty.** Story 2.6 fills it.
7. **Two assertions go beyond the acceptance line's list.**
   - Assertion 7 refuses a vendor's name in a port or in the file of port types. AC 3 says "never vendor-named fields". A port type declared in another `core` file is not read; review holds that.
   - Assertion 8 refuses an exported interface anywhere outside `ports` and the commands. AD-2 says infrastructure is "concrete types" (spine:84). A fourth seam declared in `app` would otherwise pass. It will also refuse ordinary shapes, such as an interface shared by a pool and a transaction; a story that needs one argues it and amends the assertion.
8. **"`core` does no I/O" is a list of twenty permitted imports and a list of forbidden names.** `embed` is permitted: it includes a file at build time and reads nothing at run time. The clock is not: a caller passes `core` the time. The list is expected to grow, each addition with its reason.
9. **The deny-list purity rule gives way to "standard library only",** which the acceptance text requires. It is one of E-11's eight, and the new rule is stricter. The other replaced rule is in Ruling 2.
10. **Five of the six engineering seams are asserted, and the sixth is owed.** "The record is canonical" has no subject until a record exists (fact 21). The acceptance line's own list omits it (epics:571).
11. **"Vendor-calling code" is three checks, and they do not close the question.**
    - SDK imports only under `adapters`. Outbound-call code only under `adapters`, `infra`, `identity` and the commands. Five vendor host names only under `adapters` and `config`.
    - **What would pass:** a vendor or the GPU host reached by a plain web call from `infra`, `identity` or a command, or through a WebSocket library from anywhere. Review holds that until Story 5.8 extends the check.
    - **Store construction has the same kind of gap:** the check sees calls to `New…` and `Open…` functions, not a store built another way (Owed, Stories 2.3 to 2.5).
12. **No pin moves.** `go.mod` and `go.sum` are unchanged. The SDK pin is Story 5.3's. The toolchain and pgx pins have no story (fact 19); they are recorded in `deferred-work.md` for the first story that needs them.
13. **The constant assertion 17 reads keeps its name.** The record left the name to this story, "if it renames" (1-2:600). The assertion's printed name changes; the constant is in `core/prompt.go`, which this story does not otherwise touch.

### (c) A step of your own

None, unless the session refuses a changeset write. Then the dev agent asks you once (tasks G3, G4).

## Dev Agent Record

### Agent Model Used

Claude Fable 5.1 (`claude-fable-5-1`), 30 September 2026.

### Debug Log References

**Where the work was done.** A worktree on `story/2-1-the-hexagonal-layout`, cut from `main` at 0016e1f (`$BASE`; the story's own merge, whose tree under `server/` is 32c0808's). One commit per group: A ec01768, B 0969e49, C c582398, D 9dd2cb8, E 04d4d78, F 25756f6, G 963eff5, then the record.

**How it was built.** The round-two literal trial's tree was the draft for each group. Every file was then read against this file's final text, and the code was compared with the base with comments stripped. Seven things the trial had differently were changed, because the trial predates the round-two and round-three revisions:
- the graph's `cmd` row gained `core` (Ruling 4, option A);
- the vendor-name list had a cloud host in place of `azure`; it is now the nine words as listed;
- assertion 9(a) matched two SDK module paths; it now matches the two prefixes `github.com/anthropics/` and `github.com/openai/`;
- assertion 9(c) had three hosts; it now has the five;
- assertion 6 refused an array type; arrays of permitted types are now permitted, as the text says;
- capture breaches reported an absolute path; they now report the path relative to the repository root (task F6);
- `config.go`'s comment on the two enforcements was not rewritten; it now is (task D3).

Two things were added beyond the trial: assertion 6 counts an embedded field of `core.VoiceCapabilities` as a field, so "exactly `Speak` and `Listen`" cannot be widened by embedding; and the concordance row for old assertion 1 reads "replaced by 3 and 4".

**Preconditions.** P1 to P4 held at the base: `gofmt -l .` empty, `go vet` exit 0, `go test -count=1 ./...` exit 0, "all 10 seam assertions pass", the archive clean.

**H1, at the tip.**
- `gofmt -l .`: nothing. `go build ./...`: exit 0. `go vet ./...`: exit 0.
- `go test -race -count=1 -v ./...` with `INSTANCE_REQUIRE_DB=1` and a scratch database: exit 0; 436 PASS lines, 0 SKIP, 0 FAIL.
- The seam check, built binary on `$WT/server`: exit 0, "seamcheck: all 18 seam assertions pass".
- `go run ./cmd/denyscan ..`: exit 0, "1173 tracked files scanned for secrets", "no forbidden capability present in the build graph or in source, and no secret in a tracked file (AD-22)".
- The boundary gate, built into `$SCRATCH`, on the staged tree: exit 0, "1173 files, 0 unallowed hits, 0 allowed, 0 allow-list rows, 174 seed rows, 28 one-token lengths, self-test passed".

**H2, the test census.** 254 tests at `$BASE`, 271 at the tip. Every test that left a package:
- `cmd/seamcheck` `TestSeamThreePurityCatchesAForbiddenImport` → `TestCoreAndConfigImportOnlyTheStandardLibrary`, `TestANonStandardImportInCoreIsCaught`, `TestCoreDoesNoIO`;
- `cmd/seamcheck` `TestCoachOneSignatureCatchesASecondModelCall` → `TestAFourthInterfaceInPortsIsCaught`, `TestPortsDeclaresExactlyTheThree`;
- `cmd/seamcheck` `TestTransportRouteCountIsPinned` → `TestTheRouteListIsPinned`;
- `storage` `TestClientEngineStateVocabulary`, `TestClientHeaderVocabulary` → the same names in `transport`;
- `coach`, fourteen tests → `adapters/model`, eleven under the same name and three renamed: `TestAdapterCompletesThroughOneSignature` → `TestAdapterStreamsThroughOneSignature`; `TestCompleteHonoursCancellation` → `TestStreamHonoursCancellation`; `TestTheCoachCallHasNoToolCapability` → `TestTheModelCallHasNoToolCapability`;
- `tts`, five tests → the same names in `adapters/voice`;
- `cmd/render-practice-scripts` `TestAnUnreachableEndpointIdentifiesNothing` and `TestTheSidecarClaimsThePerthWatermarkOnlyWhenChatterboxRenderedTheFile` → archived with their command (Ruling 1, option A).

New: six in `adapters/model` (`TestAForbiddenDefaultModelIsRefusedAtConstruction`, `TestANilEmitIsAccepted`, `TestAnEmitErrorIsReturned`, `TestAnUnknownEffortIsRefused`, `TestCapabilitiesReportsAllThree`, `TestEffortAndThinkingAreMappedToTheVendorsWords`), one in `adapters/voice` (`TestCapabilitiesReportsTheZeroValue`), one in `core` (`TestModelCapabilitiesHas`), and in `cmd/seamcheck` the thirteen layout tests and `TestLoadRefusesATreeWithNoModule`.

**H3, the mutation table.** Run in a scratch worktree at the tip, through the built binary, each row restored before the next. A neutering wrapped the one `append` that reports the breach in `if false { }`; the check built after every neutering.

| Row | Result |
|---|---|
| 1 | RED 1 \| GREEN 0 |
| 2 | clean case: exit 0, `storage` passes through `schema` and `dbtest` |
| 3 | RED 1 \| GREEN 0 |
| 4 | RED 1 \| GREEN 0, naming `adapters → config` |
| 5 | RED 1 \| GREEN 0, naming `model_test.go` |
| 6 | RED 1 \| GREEN 0 |
| 6a | clean case under Ruling 4 option A: exit 0 |
| 7 | RED 2 \| GREEN 0 (assertions 2 and 3, both neutered) |
| 8 | RED 1 \| GREEN 0 |
| 9 | RED 2 \| GREEN 0 (assertions 2 and 3, both neutered) |
| 10 | RED 1 \| GREEN 0, naming the test file |
| 11 | RED 1 \| GREEN 0 |
| 12 | RED 1 \| GREEN 0, naming `time.Now` |
| 13 | RED 1 \| GREEN 0 |
| 14 | RED 2 \| GREEN 0 (an extra and a missing, both limbs neutered) |
| 15 | RED 1 \| GREEN 0 |
| 16 | RED 1 \| GREEN 0, naming `any` |
| 17 | RED 1 \| GREEN 0 |
| 18 | RED 1 \| GREEN 0 |
| 19 | RED 1 \| GREEN 0, naming the field |
| 20 | RED 1 \| GREEN 0 |
| 21 | RED 1 \| GREEN 0 |
| 22 | RED 1 \| GREEN 0 |
| 23 | RED 1 \| GREEN 0 |
| 24 | RED 1 \| GREEN 0 |
| 25 | RED 1 \| GREEN 0, naming the pattern, planted inside `transport.Route` as the row names it (re-run at the code review of 1 October 2026; the first run planted it in a function beside `Route`) |
| 26 | RED 1 \| GREEN 0, one breach |
| 27 | the test passes; with limb (a) neutered it fails on two plants |
| 28 | RED 1 \| GREEN 0 |
| 29 | RED 1 \| GREEN 0, the `continue` kept; the breach names the tree relative to the repository root |
| 30 | RED 1 \| GREEN 0 |
| 31 | the binary exits 2; with the count raised it exits 0 |
| 32 | both per-call tests fail |
| 33 | the construction test fails |

**H4, the identifier scan.** Proven to fire first on `server/transport/transport.go` (105 lines). Over the listed files it finds three lines, all expected:
- `layout.go`, assertion 6's name constant, "D-9": read at prd:821, "The voice seam has two directions, **speak** and **listen**, in one interface";
- `layout.go`, assertion 7's name constant, "FR-9": read at prd:225 and :228, "The interface carries no vendor-shaped knob";
- `core/seams.go`, the comment on `VoiceCapabilities`, "D-9": as above.

Each assertion name is one constant; no test repeats the string. `voices_licence_test.go` and `emergency_literal_test.go` no longer carry an FR number. The archive's forms scan, all 14 patterns, over the same files: exit 1 on every pattern, after proving it fires on its one known hit elsewhere in the tree.

**H5, the stale-name scan.** Exit 1. The old error prefixes under `server/adapters`: exit 1. No fixture needed an old name.

**Group B.** Archive commit f08e484: three files under `legacy/story-2-1/server/cmd/`, with `MANIFEST-story-2-1.tsv` (source commit 0016e1f). The scan for both names outside `_bmad-output`: exit 1.

**Group G.** The session refused the write to the governing documents, as task G3 foresaw. The owner was asked once and answered "Yes, apply both". Archive commit 531cf36 holds Edits 1 and 2. All eight of the changesets' checks print what they should: `1`, `0`, `1`, `0`, `1`, `0`, and `1`, `1`.

### Completion Notes List

- **AC 1.** Every library package in the list exists. `cmd/instance` is Story 2.2's.
- **AC 2, AC 3.** `ports` declares `Model`, `Voice` and `PackLoader` and nothing else. Their signatures use `core`'s types. Capabilities are values declared in `core`; effort and thinking are `core`'s words, and the model adapter translates them. An effort that is none of `core`'s three is refused before the vendor is called.
- **AC 4, AC 5.** The seam check holds eighteen assertions. The two plants AC 5 names are tests of their own, and mutation rows 13, 7 and 8 run them through the binary on the real tree.
- **AC 6.** The `seams` job, its command and its row are kept; the row's description is rewritten.
- **AC 7.** Every existing test passes or has a named successor (H2). Withdrawn for the two tests archived with the practice command, under Ruling 1.
- **`Stream` does not stream yet.** It makes the vendor call as before and hands the whole reply to `emit` once. A refusal or an empty reply calls `emit` not at all; a nil `emit` is accepted; an error from `emit` is returned with a zero response.
- **The forbidden-model rule has two copies,** in `config` and in `adapters/model`, each one fragment long, each comment naming the other. Nothing ties them together (decision 4).
- **`Thinking`'s off value changed on the Go side** from the vendor's word to `core`'s. The wire still carries the vendor's word; `TestEffortAndThinkingAreMappedToTheVendorsWords` reads it off the request body.
- **Two unchecked boxes remain by design:** task B1's options B and C, which the owner's ruling rejected. Their text is retained as put.
- **One gap found and recorded, not fixed:** a dot import in `core` would hide a clock name from assertion 4's name limb. Nothing in `core` uses one. It is in `deferred-work.md`.
- **`go.mod` and `go.sum` are unchanged** (decision 12).
- **No client, workflow or `README.md` change.** H5 found no stale name in the README.

### File List

Added:
- `server/core/seams.go`, `server/core/seams_test.go`
- `server/ports/ports.go`
- `server/adapters/model/model.go`, `server/adapters/model/model_test.go`, `server/adapters/model/anthropic.go`
- `server/adapters/pack/doc.go`, `server/app/doc.go`, `server/identity/doc.go`, `server/infra/geo/doc.go`, `server/infra/github/doc.go`, `server/infra/mail/doc.go`
- `server/cmd/seamcheck/layout.go`

Moved, then changed:
- `server/coach/anthropic_test.go` → `server/adapters/model/anthropic_test.go`
- `server/coach/reflect_test.go` → `server/adapters/model/reflect_test.go`
- `server/tts/tts.go` → `server/adapters/voice/voice.go`
- `server/tts/tts_test.go` → `server/adapters/voice/voice_test.go`
- `server/tts/voices_licence_test.go` → `server/adapters/voice/voices_licence_test.go`
- `server/storage/client_wire_vocabulary_test.go` → `server/transport/client_wire_vocabulary_test.go`

Changed:
- `server/cmd/seamcheck/main.go`, `capture_isolation.go`, `filter_isolation.go`, `seamcheck_test.go`, `emergency_literal_test.go`
- `server/config/config.go`, `server/config/voice_sample_test.go` (one comment each)
- `ci/required-checks.tsv`
- `_bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md`
- `_bmad-output/planning-artifacts/epics.md`
- `docs/decisions/CHANGESET-pack-composition-2026-09-30.md`, `docs/decisions/CHANGESET-ad1-commands-2026-09-30.md`
- `_bmad-output/implementation-artifacts/deferred-work.md`, `_bmad-output/implementation-artifacts/sprint-status.yaml`, this file

Deleted (rewritten under a new name, which git shows as a delete and an add):
- `server/coach/coach.go`, `server/coach/anthropic.go`, `server/coach/coach_test.go`

Deleted (archived at f08e484):
- `server/cmd/practicemanifest/manifest.go`
- `server/cmd/render-practice-scripts/main.go`, `server/cmd/render-practice-scripts/render_test.go`

In the archive: `legacy/story-2-1/` and `MANIFEST-story-2-1.tsv` (f08e484); the PRD and its addendum (531cf36).

### Change Log

- 1 October 2026. Code review: three layers, then triage against the code. Sixteen patches applied, eight deferred to `deferred-work.md`, eight dismissed; each new guard proven by undoing its fix, and mutation row 25 re-run as named. Status: done.
- 30 September 2026. Developed. The server is laid out as the Structural Seed names it; `ports` declares the three seams over `core`'s types; the model and voice clients sit behind them; the seam check asserts the layout, AD-1's graph and the ports in eighteen assertions. Both approved changesets applied. Status: review.
