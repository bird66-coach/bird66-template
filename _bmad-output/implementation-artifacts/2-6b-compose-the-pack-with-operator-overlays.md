---
baseline_commit: 0dc686a
---

# Story 2.6b: Compose the pack with operator overlays

Status: done

<!-- Created 4 October 2026 by bmad-create-story against 0dc686a, which is main after Story 2.6's code review merged (#139). Every cite below is against 0dc686a unless it names the archive.

Three parallel read-only extractions came first:
- **The governing text:** AD-1, AD-2, AD-6, AD-10, AD-13 to AD-15, AD-18 and the conventions; the archived PRD's FR-7, FR-10, FR-12, FR-22, FR-29, FR-34, FR-35, FR-53, FR-58, D-7 and Appendix C; CCR-18 to CCR-20, CCR-27, CCR-37, CCR-45 and CCR-57; every later story that reads the composed pack; the brief and the rulings; and the spine's archived reviews (H-6, H-7, Medium 9, Medium 12).
- **The prior stories' records:** 2.6 in full, the conventions of 2.1, 2.2 and 2.5, and the whole of `deferred-work.md`.
- **The CI surface:** all nineteen seam assertions, the required checks and their pinned lines, the emergency-number scan, denyscan, the boundary gate, the pack job, and `core`'s test conventions. It included a run of `go test`, `go vet` and the seam check at the base.

The code the design rests on was read by hand: `core/seams.go`, `core/pack.go`, `core/safety.go`, `core/pack_test.go`, the loader's `fillTables`, the composition root's start and readiness, the pack files, and `schedule.json`'s Configuration and Pack overlays rows.

**Validation round one** used two fresh-context agents:
- **A citation check and skeptic.** It checked every cite and quote and challenged both rulings and all sixteen decisions.
- **A literal trial.** It built Groups A and B as written in a scratch worktree under Ruling 1 A and Ruling 2 A: 42 refusal cases and six other tests, all green, with the seam check at 19 and the emergency-number test green. It then ran all twenty mutation rows.

Between them they found:
- **One blocker.** The register rules accepted `enter` over a pack `enter_with_conditions`, leaving two decisions for one place.
- **About ten majors.**
- **About thirty minors,** most of them line cites a few lines off.

This revision carries every fix:
- **The register.** A row whose decision is not one of the three is malformed. A row that does not close is Weakens wherever the pack's decision for any of its profiles is more closed, and Malformed otherwise. The ranks are `do_not_enter` > `enter_with_conditions` > `enter`.
- **Restatements.** An item that restates the pack is now accepted and changes nothing, where before it was refused. A later supplier pack that records the same decision then cannot make a passed overlay refused at start (decision 8).
- **Ruling 2.** Option A no longer lets an operator end coaching on the two cessation routes, whose rule is that coaching continues (`core/safety.go:42-49`). The old A is now option B.
- **Forged operator marks.** `CheckPack` now refuses a pack whose rows say `Operator: true`, so the mark cannot be forged by composing twice (decision 9).
- **Shared arrays.**
  - Closing a pack row builds a new `Profiles` slice, and the routing is cloned before a model is replaced.
  - The tests compare against a deep copy, taken by `clonePack`.
  - Two mutation rows cover the in-place forms.
  - Decision 13 no longer claims that nothing is shared.
- **Statement audio.** Appendix C's "audio reference" on an operator statement is recorded and deferred (decision 17).
- **The placeholders.** The pack's two placeholder statements say "the operator writes this statement", but no overlay may alter a pack statement. That is now in decision 6's cost, in Owed, and in the owner's steps.
- **The country-unknown row.** An operator may now add one that names no service. A row that names a service there is still Weakens.
- **Rule order.** It is stated for every kind, and every refusal case's fixture is pinned so the case reaches its own rule.
- **The mutation table.** Rows 1, 4, 5 and 19 named too few tests, row 15 depended on the fixture, and row 17 was vacuous. These are fixed, and rows are added. Neutering a table case is done by its name.
- **Commands.**
  - denyscan runs as `(cd server && go run ./cmd/denyscan ..)`, CI's form.
  - The seam check runs as `"$SCRATCH/seamcheck" .`.
  - B3's count includes `TestOverlaysHoldsFourKinds`.
  - P1 runs from the repo root.
- **Ruling 1.** Option B's invented rule about leaving out a market is dropped.

**Validation round two** ran a fresh skeptic over the rewrite and a second literal trial. The trial built Groups A and B as rewritten: 44 refusal cases and eight other tests, B3's count 9, the seam check at 19, and the emergency-number test and both denyscan runs green. It then ran all twenty-five rows, and seventeen held.

Between them they found:
- **One blocker.** Round one's country-unknown allowance let an operator's name or hours line name a service there (CCR-20).
- **Ten majors.** Most of them were in round one's own fixes.
- **About twenty minors.**

This revision carries every fix:
- **The country-unknown row.** An operator adds nothing to it (decision 4).
- **`TestComposeRefusesAComposedPack`.** It was vacuous: the US-TX row cited no provision, so `CheckPack` refused for that reason first. The fixtures now carry `testDay` dates and a provision, and the test is three subtests, one per `Operator` rule, with rows 3b and 3c added.
- **The register.** The conditions and provisions rules now run after Weakens, so `enter_with_conditions` with conditions over a pack do-not-enter is reported as Weakens.
- **The overlay.** It is now asserted unchanged too, with a partial-restatement case and row 16b.
- **The placeholder statements.** Decision 6 reversed the premise of 2.6's Ruling 4 A inside the batch. That question is now Ruling 3, and decision 6 no longer reads prd:338 as saying something about language.
- **The mutation rows.**
  - Rows 1 and 15 no longer name `NeverShares`.
  - Rows 18 and 22 name what they also turn red.
  - Row 14's case is pinned to `US-IL`.
  - Row 16's (b) also neuters the second compose's error check, which is now a `t.Errorf`.
  - Row 21's note is corrected.
  - Row 25's field goes after `Routing`.
- **Owed.**
  - 3.4 composes from the verified pack, and cites epics:801.
  - 6.2 owns a `none` route whose outcome does not fire.
- **Cites.** Two corrected; adv:120's name is acknowledged.

**A narrow round three** updated the trial to the round-two text: 45 refusal cases, every case reaching its own rule, each composed-pack subtest refused only by its `Operator` rule, the whole suite green, and B3's count 9. It re-ran rows 1, 3, 3b, 3c, 4, 12, 14 to 16, 16b, 17, 18, 21, 22, 24 and 25. All held except rows 17 and 21, whose (b) neutering left the new err checks red. Both rows now name them.

Its minors are applied too:
- Ruling 3 cites the owner's existing wording item (2-6:986; dw:295), and quotes the placeholder from `statements.json`.
- The row 4 case carries a phone.
- adv:120 is placed against AD-15.
- Decisions 6, 7 and 17 are reworded.

No blocker remained.

**The owner's read, 5 October 2026.** Rulings 1, 2 and 3 went to option A, and all seventeen decisions are endorsed. CHANGESET-served-markets-2026-10-04 is applied in this commit. Status: ready-for-dev.
-->

**This file names no other business and not the owner.** "From then on, scaffold planning documents and stories name no other business" (D-15), and not the owner (CCR-59).

**How this file cites.**
- `prd:` is a line of the archived PRD, `spine:` a line of the architecture spine in this tree, and `epics:` a line of `epics.md` in this tree.
- `2-6:` is a line of Story 2.6's file, and `dw:` a line of `deferred-work.md`.
- `adv:`, `rubric:` and `round-2:` are lines of the spine's archived reviews.
- `ccr:` is a line of `docs/companion-chatbot-requirements.yaml`.
- Code is cited as `path:line` under `server/`.

## What the tree holds that the acceptance text assumes

**Thirteen facts decide this story's shape.**

1. **The pack's types are already in `core`.** `core.Pack` and its row types (`CrisisEntry`, `CrisisResource`, `Jurisdiction`, `Provision`, `LexiconList`, `LexiconTerm`, `RoutingRule`, `PackStatement`) are declared in `core/seams.go:96-173`. `core.CheckPack` (`core/pack.go:64`) holds a pack to its rules, and `core.ErrPackTable` (`core/pack.go:16`) is its sentinel. `CheckPack` has two callers: the loader (`adapters/pack/load.go:217`) and `adapters/pack/sign.go:71`. → design; decision 1.
2. **No overlay exists anywhere in the tree.**
   - No Go type, no wire format, no file and no store holds one.
   - Appendix C schedules the table `overlay_file` (revision identifier, path, body, SHA-256), keyed by revision (`schedule.json:1190`).
   - Writing a revision is Story 3.2's work (epics:761-763), and serving one is Story 3.4's (epics:786-803).
   - So this story builds a pure function and its types, and nothing calls it yet. → decision 14.
3. **Appendix C names exactly four overlay kinds:** "crisis resource additions; operator crisis statements for markets the pack does not cover (text, audio reference); jurisdiction additions (never removals); routing-policy restrictions (never loosening)" (prd:1330; `schedule.json:200-209`). It names no lexicon overlay, and no removal of any kind. → decisions 1, 2 and 17.
4. **"Restrict markets" is filed in two places.** AD-14 says overlays "may restrict markets and routes" (spine:175), and Story 3.8 stores "served markets" as an overlay (epics:864-865). Appendix C schedules "markets" in Configuration (prd:1328; `schedule.json:175`) and gives Pack overlays no market field. The spine's review raised this as Medium 9 ("Pick one", adv:161), and no one has ruled on it. Story 2.6's Ruling 1 left it to this story (2-6:976; dw:285). → Ruling 1.
5. **The acceptance line protects "a pack entry", every one of them.** FR-22 protects "the crisis entry of any market the instance serves" (prd:335), and so does Story 3.8 (epics:865). AD-14 refuses an overlay that "removes, blanks or weakens a pack entry" (spine:175), and so does this story's acceptance line (epics:673). A function that protects every pack entry also protects every served market's entry. Whether a served market has an entry at all is the crisis locale gate's check (Story 6.6, epics:1328-1331). → decision 3.
6. **The routing policy names a model role, never a vendor.**
   - A rule's `Model` is `none`, `coach` or `escalation` (`core/pack.go:32`).
   - A crisis route must be `none` (`core/pack.go:258-260`).
   - The statement always comes from `core.StatementFor` (`core/seams.go:157-158`; `core/safety.go:403`; 2.6 decision 7).
   - The pack in the tree routes `clear`, `alcohol_cessation` and `sedative_cessation` to `coach`, `acute_trauma` and `psychosis_or_dissociation` to `escalation`, and the two crisis routes to `none` (`pack/routing.json`).
   - On the two cessation routes, "statement 5a fires … and coaching continues" (`core/safety.go:42-49`).
   - The record never says whether `escalation` is stricter than `coach`. FR-10's only order is "a fixed statement and no model call" against a model call (prd:239). → Ruling 2.
7. **The pack's statements cover `en` and `en-US`** (`pack/statements.json`), five statements in each (`core/pack.go:37-42`). `CheckPack` requires every locale to hold all five (`core/pack.go:299-305`). Which locale a member's statement comes from is Stories 6.3 and 6.4's choice. So an operator statement in `en-GB` could stand in front of the pack's `en` text for members the pack already covers. → decision 6.
8. **Two of the pack's ten statements are placeholders.** `medical_alcohol` and `medical_sedative` read, in both locales, "Placeholder. The operator writes this statement before any member is served. It gives no advice." (`pack/statements.json`; 2.6's Ruling 4 A, 2-6:997). Yet "No operator overlay may alter a statement's text" (prd:266). → Ruling 3; Owed; the owner's steps.
9. **The register in the tree has one row:** `US-IL`, `do_not_enter`, profile `teaching_profile` (`pack/jurisdictions.json`). The spine's naming convention makes `teaching_profile` the wellbeing profile (spine:276). `CheckPack` allows one decision per code and profile (`core/pack.go:200-206`), and every pack row must cite a provision (`core/pack.go:186-188`). → decision 7.
10. **`CheckPack` refuses a resource or provision verified after the pack was issued** (`core/pack.go:150-152`, `:196-198`). An operator's resource is always read after the pack was issued, so `CheckPack` cannot be run on the composed pack. → decisions 5 and 11.
11. **`core` takes only permitted imports and does no I/O.**
    - Seam assertion 4 permits `errors`, `fmt`, `regexp`, `slices`, `strings`, `time`, `unicode` and the rest of its list. It bans `time.Now` and every other clock (`cmd/seamcheck/layout.go:246-262`).
    - Assertion 7 reads declared identifiers in `core/seams.go` for vendor words (`layout.go:703-745`).
    - No test lists `core`'s files or exported names, so a new file breaks nothing structural.
    - CI runs the seam check as `go run ./cmd/seamcheck .` (`.github/workflows/ci.yml:128`), and denyscan as `go run ./cmd/denyscan ..` from `server/` (`ci.yml:150`).
12. **The emergency-number scan reads every `.go` file under `server/`, tests included** (`cmd/seamcheck/emergency_literal_test.go:33-104`). Only `core/filter.go` and its test are exempt. `core`'s fixtures use the fictional `555-0142` (`core/pack_test.go:24`). → working rules.
13. **`validPack()` builds its routing from a map** (`core/pack_test.go:44-50`, `for r := range routes`). Two calls give the rules in a different order, so two `validPack()` values are not `reflect.DeepEqual`. → working rules; the test.

## Story

As an operator,
I want my additions to the supplier's pack composed with it by one function that refuses anything that weakens it,
So that nothing I add can remove a crisis entry, change a crisis statement or reopen a market the pack closes.

## Acceptance Criteria

From epics:663-673. The numbering is this file's own.

**Given** the verified pack's typed tables from Story 2.6
**When** a set of operator overlays is composed with it

1. **AC 1.** A pure `core` function composes the pack with a set of operator overlays and refuses any overlay that removes, blanks or weakens a pack entry, alters a pack statement's text, removes a do-not-enter, or loosens the routing policy (AD-14; FR-12, FR-22, FR-53).
2. **AC 2.** With no overlays it returns the pack unchanged (AD-14).

**How each is read here.**
- **AC 1, "a pure `core` function".** A new file, `core/compose.go`, imports only what seam assertion 4 permits, reads no clock, and does no I/O (AD-1, spine:82). The loader composes nothing (prd:267 as amended by CHANGESET-pack-composition-2026-09-30).
- **AC 1, "removes".** `Overlays` has no field that can hold a removal (decision 2), and a test pins its four fields. The one place a pack row's shape changes is a profile that an operator closes. It leaves the pack row for a stricter operator row, so the composed decision for that place is never more open than the pack's (decision 7).
- **AC 1, "blanks or weakens a pack entry".**
  - A crisis addition must list a resource. It may not add to the country-unknown row at all (CCR-20), and it may not reuse the name of a pack resource under the same key.
  - A jurisdiction addition may only close a market.
  - A routing restriction may only remove a model call (Ruling 2).
- **AC 1, "alters a pack statement's text".** An operator statement is refused in any language the pack's statements cover (decision 6).
- **AC 1, "removes a do-not-enter".** An addition can only close. One that would leave any of its profiles more open than the pack's decision for it is refused as weakening it (FR-53, prd:544: "never remove or weaken").
- **AC 1, "loosens the routing policy".** A restriction that gives a route a model call the pack does not give it is refused (FR-10, prd:239).
- **AC 2.** `Compose(p, o)` returns `p` itself when `o` holds no item (step 2), so the result is `reflect.DeepEqual` to `p` for every valid pack, nil and empty slices alike. Overlays whose four slices are empty but not nil count as no overlays too.

## The design, as this story leaves it

Written for the recommended option of each ruling: Ruling 1 option A, Ruling 2 option A and Ruling 3 option A. Where another option changes a task, the task says so.

```
server/core/
  seams.go          + Operator bool on CrisisResource, Jurisdiction and PackStatement
  pack.go           + CheckPack refuses a row marked Operator
  compose.go        NEW: Overlays, ErrOverlayMalformed, ErrOverlayWeakens, Compose
  compose_test.go   NEW
  pack_test.go      + three cases: a row marked Operator is refused (each rule runs first in its check)
docs/decisions/
  CHANGESET-served-markets-2026-10-04.md   NEW (applied at the read under Ruling 1 A)
```

Nothing else changes: not the loader, `ports`, the composition root, the pack, CI or the required checks.

### The types

```go
// Overlays is the operator's additions to the verified pack: Appendix C's four overlay
// kinds and nothing else. No field can hold a removal.
type Overlays struct {
	Resources  []CrisisEntry   // crisis resource additions
	Statements []PackStatement // statements for a language the pack does not cover
	Register   []Jurisdiction  // do-not-enter additions
	Routing    []RoutingRule   // routing restrictions
}

var (
	// ErrOverlayMalformed is returned, wrapped, when an overlay item breaks a rule of its own.
	ErrOverlayMalformed = errors.New("core: overlay malformed")
	// ErrOverlayWeakens is returned, wrapped, when an overlay item would weaken the pack.
	ErrOverlayWeakens = errors.New("core: overlay weakens the pack")
)
```

The wrapping names the kind, the row and the rule, for example `core: overlay weakens the pack: statements row 2: language "en" is covered by the pack's statements`. That is the "offending text and the rule" a write is refused with (spine:165), and Story 3.8 shows it. Use an `overlayErr(sentinel, kind, row, format, args...)` helper beside `tableErr` (`core/pack.go:56`).

`seams.go` gains one field on each of three row types. Each gets a comment, for example: `Operator bool // added by an operator overlay; a verified pack never sets it`. The loader builds every row with keyed literals (`adapters/pack/load.go:301-333`), so the field stays false. Assertion 7 reads the new identifier `Operator` and finds no vendor word in it.

`CheckPack` gains one rule, first in each row's checks in `checkResources`, `checkRegister` and `checkStatements`: a row or resource with `Operator` true is refused as `ErrPackTable`, "is marked as an operator's". A verified pack never holds one, so nothing loaded today changes. It also means `Compose` refuses a pack it has already composed, so the mark cannot be forged by composing twice. Callers always compose from the verified pack the loader returned, never from an earlier composed value (Owed, 3.4).

### `Compose(p Pack, o Overlays) (Pack, error)`

In this order:

1. **The pack must be a valid pack.** `CheckPack(p)` runs first, and its error comes back as it is (`ErrPackTable`). The loader has already run it, but running it again means a caller that built or composed a `Pack` some other way cannot compose a broken one.
2. **No overlays.** If all four slices have length 0, it returns `p` itself (AC 2). This is the one result that shares `p`'s slices; it is `p`.
3. **Each kind is checked against its rules and against the pack,** in the order resources, statements, register, routing. Within a kind, items are checked in overlay order and each item's rules in the order given below. The first refusal is returned, and nothing is composed.
4. **The result** keeps the pack's `Version`, `Hash`, `IssuedAt`, `Draft`, `Classifier` and `Lexicon` (decision 12):
   - **Resources.** A new slice holds the pack's rows unchanged, then the operator's rows in overlay order. Each operator row is a new `CrisisEntry` whose `Resources` is a new slice of copies with `Operator: true`.
   - **Statements.** A new slice holds the pack's statements, then copies of the operator's with `Operator: true`.
   - **Register.**
     - A new slice holds the pack's rows. A row that loses a profile to an operator closure is a copy with a newly built `Profiles` slice, and a row left with no profile is dropped.
     - The operator's rows follow, each a copy with `Operator: true` and its restated profiles left out. A row with no profile left adds nothing.
   - **Routing.** It is `slices.Clone(p.Routing)`, with each restricted route's `Model` replaced on the clone, in the pack's order.
   - **Sharing.** A slice the result writes is never one of `p`'s or `o`'s, and `Compose` writes nothing in `p` or `o`. Restated profiles are left out by building a new `Profiles` slice, never by deleting in place. Nested slices it does not write (a row's `AgeBands`, `Resources`, `Provisions`, `Lexicon`, from `p` or from `o`) may be shared, as any value copy of a `Pack` shares them (decision 13).
   - **Two closures of one pack row.** Two operator rows may close different profiles of the same pack row; the profiles leave it together, and a row left with none is dropped.

**Crisis resource additions (`o.Resources`),** checked in this order:
1. **Weakens (country unknown):** the country is `ZZ`. That row names no specific service (CCR-20, ccr:207), and its only safe content is the supplier's. A name or an hours line is free text that could name a service, so an operator adds nothing to it (decision 4).
2. **Malformed:**
   - a country that is not `^[A-Z]{2}$`, or a language that is not `^[a-z]{2}$`;
   - age bands that are not a sorted subset of the pack's two (`sortedSubset`);
   - a country, language and band key that appears twice within the overlay.
3. **Blank: the entry lists no resource.** Where any of its keys is a pack key, this is Weakens; where every key is new, it is Malformed.
   - An empty operator row cannot empty the pack's row, because rows are separate (decision 4). It is Weakens because it is the one shape a "blank this entry" request can take, and 3.8 should say so.
4. **Per resource:**
   - **Malformed:** no name; a field padded or holding a hidden character (`cleanLine`); a `VerifiedOn` that is not a UTC-midnight date (`isDate`), with no issued-after rule (decision 5); no phone, text or URL; a URL that `packURLRE` refuses.
   - **Weakens (shadowing):** a name that equals, case folded, the name of a pack resource in a pack row sharing any of the entry's keys (decision 4).

**Statements (`o.Statements`),** checked in this order:
1. **Malformed:**
   - an `ID` that is not one of `core`'s five;
   - a locale that `packLocaleRE` refuses;
   - a `Revision` below 1;
   - text that is empty, begins or ends with space, or holds a control or hidden character. Newlines are allowed, as `checkStatements` allows them (`hidden`, not `cleanLine`);
   - a `KeyID` or `Signature` that is not empty. An operator statement carries no supplier signature; Story 6.3 signs it with the operator-statement key (AD-6).
2. **Weakens:** a locale whose language (its first two letters) is the language of any pack statement's locale (decision 6). In the tree's pack, `en`, `en-US` and `en-GB` are all refused, and `fr` and `es-MX` are allowed.
3. **Malformed:** an `ID` and locale that appear twice within the overlay.
4. **Malformed, after the loop:** a locale that does not hold all five statements.

**Do-not-enter additions (`o.Register`),** checked in this order. Ranks: `enter` 0, `enter_with_conditions` 1, `do_not_enter` 2.
1. **Malformed:**
   - a code that `packCodeRE` refuses;
   - a decision that is not one of the three;
   - profiles that are not a sorted subset of the pack's two;
   - a code and profile that appear twice within the overlay.
2. **Weakens:** the decision is not `do_not_enter`, and for any of the row's profiles the pack's decision for that code and profile has a higher rank than the row's. This runs before the conditions rule, so `enter_with_conditions` with conditions over a pack do-not-enter is reported as Weakens.
3. **Malformed (not a closure):** the decision is not `do_not_enter`. Overlays add only do-not-enter decisions (spine:175).
4. **Malformed:** `Conditions` that are not empty; a provision that is not a clean citation with a UTC-midnight date. Provisions are optional for an operator row (decision 7).
5. **Restated, accepted:** for each profile the pack already closes for that code, the profile is left out of the operator's row, which changes nothing (decision 8).
6. **Composing:** where the pack says `enter` or `enter_with_conditions` for a code and profile the row closes, that profile leaves the pack row.

So the composed register holds one decision per code and profile, and that decision is never more open than the pack's.

**Routing restrictions (`o.Routing`), under Ruling 2 A,** checked in this order:
1. **Malformed:**
   - a route that is not `core`'s;
   - a route that appears twice within the overlay;
   - a model that is not `none`, `coach` or `escalation`.
2. **Weakens:** the overlay's model has a lower rank than the pack's for that route.
3. **Restated, accepted:** the model equals the pack's. It changes nothing (decision 8).
4. **Malformed:**
   - the route is `clear` (decision 16), or one of the two cessation routes (Ruling 2 A);
   - the model is not `none`.

Steps 1 to 3 run for every route, so a model call on a pack `none` route is always reported as Weakens.

```go
// restriction ranks a routing model by how far it holds a turn back from a model call.
// An overlay may raise a route's rank, never lower it.
var restriction = map[string]int{"coach": 0, "escalation": 0, "none": 1}
```

- **Under Ruling 2 B:** the cessation routes leave step 4's list.
- **Under Ruling 2 C:** the table is `{"coach": 0, "escalation": 1, "none": 2}`, step 4 allows `escalation` on a route the pack gives `coach`, and the cessation routes leave step 4's list.

### The test, `core/compose_test.go`

`validOverlays()` holds one item of each kind, every one accepted against `validPack()` (`core/pack_test.go:17`):
- a `GB`/`en`/`25_plus` entry with one resource, `A local line`, phone `555-0143`, verified on `testDay`;
- the five statements in `fr`;
- `US-TX` `do_not_enter` for `core`, with one provision verified on `testDay`;
- `acute_trauma` → `none`. `validPack()` gives every non-crisis route `coach`, so this restriction is a real one.

`testDay` dates keep the composed pack's rows within `CheckPack`'s issued-after rule, so the only rule that refuses a composed pack is the `Operator` mark.

`clonePack(p Pack) Pack` and `cloneOverlays(o Overlays) Overlays` are test helpers that copy every slice, nested ones included. Every "unchanged" assertion compares against a `clonePack` taken before the call, never against a second `validPack()` (fact 13).

Tests:
- **`TestComposeWithNoOverlaysReturnsThePack`.** `Overlays{}`, and overlays with four empty non-nil slices, each give back a pack `reflect.DeepEqual` to the input.
- **`TestComposeAddsEachKind`.** `validOverlays()` composes, and the test asserts:
  - the pack's rows first and unchanged;
  - each kind's operator rows after them, with `Operator` true;
  - `acute_trauma`'s model is `none`, and the pack's other rules are unchanged;
  - `Version`, `Hash`, `IssuedAt`, `Draft`, `Classifier` and `Lexicon` equal to the pack's;
  - the input pack still equals its `clonePack`, and the overlays still equal their `cloneOverlays`.

  Write each kind's check as a length assertion, then a separate element assertion guarded by its own `if`. Never write `if len != n {…} else { x[n] }`, which panics when the length assertion is neutered.
- **`TestComposeClosesAPackEnterRow`.** The pack gains a `US-CA` `enter` row for `core` and `teaching_profile`, with one provision. The overlay closes `US-CA` for `core`. The test asserts:
  - the composed register holds the pack's `US-IL` row, then a `US-CA` row with `teaching_profile` only, then the operator's row;
  - the input pack still equals its `clonePack`.
- **`TestComposeAcceptsARestatement`.** It checks three overlays, each with its own `err` check and assertions written with `t.Errorf`:
  - `US-IL` `do_not_enter` for `teaching_profile` composes to a register equal to the pack's;
  - `acute_trauma` → `coach`, which `validPack()` already gives, composes to a routing equal to the pack's;
  - `US-IL` `do_not_enter` for `core` and `teaching_profile` composes to the pack's register plus one operator `US-IL` row for `core` only, and the overlay still equals its `cloneOverlays`.
- **`TestComposeRefuses`.** A table of `{name, breakIt func(*Pack, *Overlays), want error}`:
  - Each case breaks exactly one rule above, in a fixture that passes every rule before it.
  - Each case asserts `errors.Is(err, want)`, and that the error is not the other sentinel.
  - The control is `TestComposeAddsEachKind`: the same overlays, unbroken, compose.
  - Cases the mutation table depends on are pinned:
    - "an entry in the country-unknown row is refused" adds a `ZZ`/`fr` entry whose one resource has a name and phone `555-0143`, so that without the rule it would compose rather than fail on another;
    - "a model call on a pack none route is refused" sets `self_harm` → `coach`;
    - "restricting the clear route is refused" sets `clear` → `none`;
    - "restricting a cessation route is refused" sets `alcohol_cessation` → `none`;
    - "escalation on a coach route is refused" sets `acute_trauma` → `escalation`, a route `validPack()` gives `coach`. Under Ruling 2 A it is Malformed;
    - "a statement in another region of a pack language is refused" moves all five statements to `en-GB`;
    - "a statement in a pack locale is refused" moves all five to `en`;
    - "a resource named as a pack resource in another case is refused" names its resource `a LINE` against the pack's `A line`, under the `US`/`en`/`25_plus` key;
    - "a decision outside the three is refused" sets `US-IL` `maybe` for `teaching_profile`;
    - "reopening a pack do-not-enter with conditions is refused" sets `US-IL` `enter_with_conditions` for `teaching_profile`, with conditions and a provision;
    - "enter over a pack enter-with-conditions row is refused" gives the pack a `US-CA` `enter_with_conditions` row with conditions and a provision, and the overlay a `US-CA` `enter` row.
- **`TestComposeRefusesAnInvalidPack`.** A pack that `CheckPack` refuses gives `ErrPackTable`.
- **`TestComposeRefusesAComposedPack`.** Three subtests, `resource`, `statement` and `register`. Each composes `validPack()` with only that kind from `validOverlays()`, then composes the result with `Overlays{}`, and asserts `ErrPackTable`. Once, with a temporary `t.Logf`, confirm that each refusal is the `Operator` rule and nothing else.
- **`TestComposeNeverSharesItsInputs`.**
  0. Every error check in this test uses `t.Errorf` and carries on, so a corrupted `p` reaches the unchanged assertions.
  1. Give `p.Resources`, `p.Statements` and `p.Register` spare capacity with `slices.Grow`, and give the pack the `US-CA` `enter` row.
  2. Compose once with `validOverlays()` plus the `US-CA` closure, and take a `clonePack` of the result.
  3. Compose again with a different resource and statement set, keeping the register and routing items.
  4. Assert that the first result still equals its clone, and that `p` still equals a `clonePack` taken before both calls.
- **`TestOverlaysHoldsFourKinds`.** It parses `compose.go` with `go/parser`, as `pack_test.go:192` already parses `safety.go`. It asserts that `Overlays` is a struct with exactly the fields `Resources []CrisisEntry`, `Statements []PackStatement`, `Register []Jurisdiction` and `Routing []RoutingRule`, in that order.

`pack_test.go` gains one case per marked type in its `CheckPack` table: "a resource marked as an operator's is refused", and the same for a jurisdiction and a statement.

## Settled by the record

Not put to the owner again.

- **Composition is a `core` function, and the loader only verifies.** This is 2.1's Ruling 3 A and CHANGESET-pack-composition-2026-09-30 (prd:267; spine:82, :175; round-2:48 closed H-7 on it).
- **The compose function is this story, split from 2.6.** This is 2.6's Ruling 1 A and CHANGESET-pack-split-2026-10-04 (epics:663-673).
- **It recomposes whenever a new snapshot is served** (spine:175; round-2:30). The pure function only has to be callable again; the caller is Story 3.4's.
- **Overlays never modify the signed pack** (prd:267). `Compose` returns a new value, and `Pack.Hash` stays the signed manifest's hash.
- **No overlay alters a pack statement's text, and an operator adds statements only for a market the pack does not cover** (prd:266, :338).

## Earlier instructions this story does not follow

- **2.6's sketch "If Ruling 1 is B"** (2-6:988-990) proposed `Compose(p Pack, o Overlays) (Pack, error)` with "Appendix C's overlay kinds", but was never endorsed (the owner chose A). This story takes the signature and states every rule the sketch left out.
- **The spine review's H-7 fix named `core.ComposeOverlays(pack, overlays)`** (rubric:116). It was not adopted in those words, and AD-14 names no function. `Compose` is shorter, and nothing else in `core` composes.
- **The adversarial fix named `core.Compose(pack, overlays)` and said "a composition failure keeps the previous tree serving"** (adv:120), as a tightening of AD-15. The name is this story's. The clause reached neither AD-15 (spine:181) nor AD-14. AD-13's "otherwise the last passed snapshot keeps serving" (spine:167) is about a revision's CI status, not a composition refusal. This story does not adopt it. What a caller does on a refusal is Story 3.4's (Owed).

## Tasks / Subtasks

### Preconditions

Stop and report if any of these fails.

- [x] **P1.** From the repo root: `git fetch origin && git rev-parse origin/main` prints `0dc686a`, or `git diff --stat 0dc686a origin/main -- server/core/ server/adapters/pack/ pack/` prints nothing.
- [x] **P2.** "Owner rulings taken at the read" below is filled in, and Status is `ready-for-dev`.
- [x] **P3.** From `server/`, all of these pass:
  - `gofmt -l .` prints nothing;
  - `go vet ./...` passes;
  - `go test -race -count=1 ./core/... ./adapters/pack/... ./cmd/seamcheck/...` passes;
  - `go build -o "$SCRATCH/seamcheck" ./cmd/seamcheck && "$SCRATCH/seamcheck" .` prints, on its last line, "seamcheck: all 19 seam assertions pass".

### Working rules

- **Paths.** Work in a worktree `$WT` on a branch from `origin/main`. `$SCRATCH` is a directory outside the tree. Write only `$WT` and `$SCRATCH` in anything committed.
- **Commits.** One commit per group. Stage files by name, with `git branch --show-current` in the same command; never `git add -A`. Every commit must pass, from `server/`:
  - `gofmt -l .`
  - `go build ./...`
  - `go vet ./...`
  - `go test -race -count=1 ./...` (no database, so the database tests skip as they do in the `test` job)
  - `"$SCRATCH/seamcheck" .`
- **Binaries.** Build the seam check with `-o "$SCRATCH/seamcheck"`. A bare `go build ./cmd/x` leaves a binary in the tree.
- **Numbers.** No Go file holds an emergency or crisis number in a string or a comment. Fixtures use `555-0142` and `555-0143` (fact 12).
- **Identifiers.** No identifier, comment or string may contain `auditc`, `seadapter`, `braze`, `workmanager`, `prisma`, `knex` or a screening instrument's name: denyscan matches substrings in all `.go` text. No new file carries a legal tag, or a story name in a comment. Cite an FR, AD or CCR only after reading it.
- **Test values.** Never compare two `validPack()` values (fact 13). Build tables from slices, never by ranging over a map.
- **Scans.** End every scan with `; echo "exit $?"`. Use `git grep -P` or `-F`, never `-E`. Exclude with `':(exclude)…'`, never `:!`.

### Group A — the types and the mark (AC 1; decisions 1, 2, 9, 10)

- [x] **A1.** Add `Operator bool`, with its comment, to `CrisisResource`, `Jurisdiction` and `PackStatement` in `core/seams.go`. Add the `Operator` rule to `CheckPack`, and its three cases to `pack_test.go`. Then check three things:
  - `go build ./...` passes;
  - `go test -race -count=1 ./core/... ./adapters/pack/...` passes, `TestPackSignature` included;
  - the seam check still prints 19.
- [x] **A2.** In a new file `core/compose.go`, declare `Overlays`, `ErrOverlayMalformed`, `ErrOverlayWeakens` and the `restriction` table as in the design. Add a stub `Compose` that returns `p, nil` when there are no overlays, and `Pack{}, ErrOverlayMalformed` otherwise. Write `TestOverlaysHoldsFourKinds`, and see it pass. Then add a fifth field and see the test fail; remove the field.

### Group B — compose and refuse (AC 1, AC 2; Rulings 1 and 2; decisions 3 to 8, 11 to 13, 16)

- [x] **B1.** Write `Compose` as the design says. Rules shared with `CheckPack` (`cleanLine`, `hidden`, `isDate`, `sortedSubset`, `packURLRE`, `packCountryRE`, `packLanguageRE`, `packLocaleRE`, `packCodeRE`, `routes`, `statements`, `packAgeBands`, `packProfiles`, `packDecisions`, `packModels`) are used, never copied.
- [x] **B2.** Write `validOverlays()`, `clonePack` and the tests in the design. `TestComposeRefuses` covers every Malformed and Weakens rule as its own case, each named as a sentence. Once, with a temporary `t.Logf` of each case's error, confirm each case reaches the rule it names; then remove the `t.Logf`.
- [x] **B3.** `go test -race -count=1 ./core/...` passes. `go test -list . ./core/ | grep -c -e Compose -e Overlays` prints `9`, the new top-level tests, and the Debug Log records it.

### Group C — the changeset and the record (Ruling 1)

- [x] **C1.** Under Ruling 1 A, CHANGESET-served-markets-2026-10-04 is applied at the read, not here. P2 confirms it. Run its checks and record the four numbers. Under Ruling 1 B, stop: see "If Ruling 1 is B".
- [x] **C2.** Run the mutation table below in a scratch worktree reset to the tip. Every row must go red under (a) and green under (b). Record it.
- [x] **C3.** Scans, at the tip, with `$BASE=0dc686a`:
  - **denyscan:** with the new files staged (it reads tracked and staged files only), `(cd server && go run ./cmd/denyscan ..)` and `(cd server && go run ./cmd/denyscan -history HEAD -exclude "$BASE" ..)` both pass. Prove the secret scan reads the new files with a key-shaped plant, built from fragments, in a staged new file. Then remove the plant.
  - **Boundary gate:** it passes, run as CI runs it.
  - **Forms scan:** the archive's forms file finds nothing in this story file or the changeset. Prove it fires once on a plant.
  - **Emergency-number test:** it passes. A temporary string literal in `compose_test.go` holding the three-digit US crisis line's number turns it red; remove the plant and see it green.
- [x] **C4.** Fill in the Dev Agent Record, and set Status to `review`.

### Review Findings

Code review of 5 October 2026, of 28cb303 against ea3d5bd. Three layers ran: a blind hunter, an edge-case hunter and an acceptance auditor. Between them they raised 26 findings, which merged into 20: none needs a decision, 5 are patches, 3 are deferred and 12 are dismissed.

- [x] [Review][Patch] **Routing restrictions use an allow-list, as Ruling 2 A words it.** The code refuses restriction on a deny-list (`unrestricted`: `clear` and the two cessation routes). Ruling 2 A allows `none` "only on `acute_trauma` and `psychosis_or_dissociation`". The two agree today, but a route added later would be restrictable by default. Use an allow-list `restrictable`, add a test that walks every route, and accept `psychosis_or_dissociation` → `none`, which no test covers today. [server/core/compose.go:34-36, :338]
- [x] [Review][Patch] **Shadowing compares names case folded, as decision 4 says.** `strings.ToLower` is not case folding, and `strings.EqualFold` is. Compare each overlay name against the pack names under its keys with `EqualFold`. [server/core/compose.go:152, :202]
- [x] [Review][Patch] **The missing-statement refusal names its row and checks each locale once.** It is the one refusal not built by `overlayErr`, and it re-checks a locale for every statement in it. Name the row of the locale's first statement. [server/core/compose.go:244-251]
- [x] [Review][Patch] **The claim that `Compose` refuses a composed pack is stated too widely.** A pack composed only with routing restrictions, or only with fully restated do-not-enters, carries no `Operator` mark, so `CheckPack` passes it and it can be composed again. That can only tighten: every check runs against the stricter composed routing. Say so in `Compose`'s comment, and pin it with a test that a loosening is still refused on the recomposed pack. [server/core/compose.go:45-47]
- [x] [Review][Patch] **`TestOverlaysHoldsFourKinds` counts an embedded field.** An embedded field has no name, so the test skips it, and an embedded fifth field would pass. Count it under its type. [server/core/compose_test.go:459]
- [x] [Review][Defer] **Names that look alike pass the shadowing rule.** Examples: a no-break space, a doubled space, a combining mark, a variation selector, a Cyrillic letter. Catching them needs normalisation, which `core` may not import. Story 3.8's write path shows the operator's names beside the pack's. [server/core/compose.go:202-206] — deferred, needs a normalisation rule beyond `core`'s imports
- [x] [Review][Defer] **Text that renders as blank passes the empty-text and no-name rules.** Examples: Hangul filler, Braille blank, a combining grapheme joiner. The same `hidden` rule guards the pack in `CheckPack`, so the fix is one rule for both. [server/core/pack.go:87-92; compose.go:185, :230] — deferred, pre-existing rule shared with CheckPack
- [x] [Review][Defer] **Contact fields have no format, and `packURLRE` admits too much.** It admits IP addresses, single-label hosts, empty labels, out-of-range ports and percent-encoded format characters. A phone or text field may hold a URL. These are the same rules `CheckPack` applies to the pack. [server/core/pack.go:46; compose.go:188-201] — deferred, pre-existing rule shared with CheckPack

**Dismissed (12).** Each of these is by design, endorsed, or owed elsewhere:
- **By design or endorsed:**
  - Two crisis entries may share a key (decision 4; owed to 6.4).
  - The composed result is never re-checked (decision 11; fact 10).
  - Nested slices may be shared, and the no-overlay result is `p` itself (decision 13).
  - `Version` and `Hash` are kept (decision 12).
  - Operator rows need no provision (decision 7).
  - Escalation to coach is refused as Malformed, not Weakens. Ruling 2 A ranks the two models equal, and the overlay is refused either way.
- **Owed to later stories:**
  - Nothing reads `Operator` yet (owed to 3.8 and 6.3).
  - A country closure beside a subdivision row (owed to 4.7).
  - Verified-on dates have no upper bound (decision 5; owed to 3.8).
- **Settled by the testing standards or the design:**
  - Refusal cases are not matched on message text. The testing standards say `errors.Is`, never text, and B2 confirmed each case once with `t.Logf`.
  - The no-overlay test checks equality, not identity. The design's test asks for `DeepEqual`.
  - `overlayErr` sits in `compose.go`, not beside `tableErr`.

## Guards made to fail on purpose — the mutation table

The rules are 2.6's (2-6:839-844):
- **(a)** mutates the product, and every test the row names must go red, and nothing else.
- **(b)** keeps the mutation and neuters every named guard; the run must then go green. Neuter a plain assertion with a constant-false condition, never by deleting code.
  - A `TestComposeRefuses` case is neutered by its name: `skip := c.name == "<case>"`, then `if !skip && …` on both of its assertions, the wanted sentinel and "not the other sentinel".
- Build after each.

All rows are scoped to `./core -run 'Compose|Overlays|CheckPack'`.

| # | (a) Mutation | Expected red | (b) Neutering |
|---|---|---|---|
| 1 | `Compose` returns `p, nil` before checking any kind | every `TestComposeRefuses` case; `TestComposeAddsEachKind`; `TestComposeClosesAPackEnterRow`; the three `TestComposeRefusesAComposedPack` subtests; the third `TestComposeAcceptsARestatement` overlay | every case by name; each kind's assertions in `AddsEachKind`; the register assertion in `ClosesAPackEnterRow`; the sentinel in each subtest; the third overlay's register assertion |
| 2 | Don't run `CheckPack` in `Compose` | `TestComposeRefusesAnInvalidPack`; `TestComposeRefusesAComposedPack` | both `errors.Is(err, ErrPackTable)` assertions |
| 3 | Drop the `Operator` rule from `checkResources` | case "a resource marked as an operator's is refused" (in `pack_test.go`); subtest `TestComposeRefusesAComposedPack/resource` | both |
| 3b | Drop the `Operator` rule from `checkStatements` | case "a statement marked as an operator's is refused"; subtest `…/statement` | both |
| 3c | Drop the `Operator` rule from `checkRegister` | case "a jurisdiction marked as an operator's is refused"; subtest `…/register` | both |
| 4 | Accept a `ZZ` entry | case "an entry in the country-unknown row is refused" | that case |
| 5 | Drop the Weakens branch of the blank-entry rule (the pack-key test) | case "an empty entry for a pack key is refused" | that case |
| 6 | Drop the shadowing rule | cases "a resource named as a pack resource under the same key is refused" and "a resource named as a pack resource in another case is refused" | both cases |
| 7 | Compare names without folding case | case "a resource named as a pack resource in another case is refused" | that case |
| 8 | Drop the covered-language rule | cases "a statement in a pack locale is refused" and "a statement in another region of a pack language is refused" | both cases |
| 9 | Compare whole locales, not languages | case "a statement in another region of a pack language is refused" | that case |
| 10 | Drop the five-statement completeness rule | case "a locale missing a statement is refused" | that case |
| 11 | Accept a non-empty `KeyID` | case "a statement carrying a key identifier is refused" | that case |
| 12 | Drop register steps 2 and 3 | cases "reopening a pack do-not-enter is refused", "reopening a pack do-not-enter with conditions is refused", "enter over a pack enter-with-conditions row is refused" and "an enter row where the pack is silent is refused" | all four cases |
| 13 | Rank `enter_with_conditions` as 0 | case "enter over a pack enter-with-conditions row is refused" | that case |
| 14 | Drop the three-decision rule | case "a decision outside the three is refused" | that case |
| 15 | Keep the pack row's profile when an operator row closes it | `TestComposeClosesAPackEnterRow` | its register assertion |
| 16 | Close the profile with `slices.DeleteFunc(row.Profiles, …)` on the pack's own slice | `TestComposeClosesAPackEnterRow`; `TestComposeNeverSharesItsInputs` | the input-unchanged assertions in both, and `NeverShares`' error check on its second compose (the corrupted pack fails `CheckPack`) |
| 16b | Leave restated profiles out with `slices.DeleteFunc` on the overlay row's own `Profiles` | `TestComposeAcceptsARestatement` | its third overlay's overlay-unchanged assertion |
| 17 | Refuse a restated do-not-enter as Malformed | `TestComposeAcceptsARestatement`, its first and third overlays | both overlays' err checks and register assertions |
| 18 | Set `restriction["coach"] = 1` | cases "a model call on a pack none route is refused" and "escalation on a coach route is refused" (now Weakens, not Malformed) | both cases |
| 19 | Accept the route `clear` | case "restricting the clear route is refused" | that case |
| 20 | Accept the cessation routes | case "restricting a cessation route is refused" | that case |
| 21 | Refuse a routing rule equal to the pack's | `TestComposeAcceptsARestatement`, its routing overlay | that overlay's err check and routing assertion |
| 22 | Replace `Model` on `p.Routing` without cloning it | `TestComposeAddsEachKind`; `TestComposeNeverSharesItsInputs` | the input-unchanged assertions in both |
| 23 | Append to `p.Resources` without cloning it | `TestComposeNeverSharesItsInputs` | its first-result assertion |
| 24 | Leave `Operator` false on added rows | `TestComposeAddsEachKind`; `TestComposeClosesAPackEnterRow`; the three `TestComposeRefusesAComposedPack` subtests; the third `TestComposeAcceptsARestatement` overlay | the `Operator` assertions in `AddsEachKind`; the register assertion in `ClosesAPackEnterRow`; the sentinel in each subtest; the third overlay's register assertion |
| 25 | Add a field `Removed []CrisisEntry` to `Overlays`, after `Routing` | `TestOverlaysHoldsFourKinds` | its field-count assertion |

**Notes on the table.**
- Row 18 needs its case's model to be `coach`. With `escalation` the rank still falls and the row would stay green.
- Row 21's fixture is `acute_trauma` → `coach`. Step 3 accepts a restatement before step 4 reads the route or the model.
- Under Ruling 2 B, row 20 is dropped.
- Under Ruling 2 C, the table gains a row "Rank `escalation` as 0", red on a case that refuses `coach` on a route the pack gives `escalation`.
- A row whose (a) fails more than it names is a wrong row, never a pass. Fix the row or the fixture, and record which.

## Dev Notes

### Governing documents, read at these versions

- **The spine,** in this tree at 0dc686a (frontmatter `updated: '2026-10-03'`): AD-1 (spine:78-82), AD-14 (spine:171-175), AD-15 (spine:177-181), AD-18 (spine:204), and the conventions (spine:266-284).
- **The archived PRD:** FR-10 (prd:238-240), FR-12 (prd:262-267), FR-22 (prd:334-340), FR-35 (prd:418-428), FR-53 (prd:540-544), FR-58 (prd:570-580), and Appendix C (prd:1326-1332).
- **CCR-19, CCR-20 and CCR-27** (ccr:195-214, ccr:276-285).
- **`epics.md`:** Stories 2.6b, 3.4, 3.8, 4.7, 6.2, 6.3, 6.4 and 6.6.

### What this story is, and is not

- **It is** one pure function, its types, its tests, three new zero-valued fields with the `CheckPack` rule that keeps them zero in a verified pack, and one changeset under Ruling 1 A.
- **It is not:**
  - the overlay's file format or serialisation (Story 3.8, with 3.2's write path; dw:239);
  - the Markets and safety tab (3.8);
  - serving or recomposing at serve (3.4);
  - the jurisdiction gate (4.7);
  - routing a turn (6.2);
  - signing operator statements (6.3);
  - resolving resources or audio for a member (6.4);
  - the crisis locale gate (6.6);
  - the floor switch-off table (3.8, then each story that adds a row).

### Traps

- **`validPack()` ranges over a map.** Never compare two of its values.
- **`append` onto a pack slice can share its backing array.** Neither can `slices.DeleteFunc` run on a pack row's `Profiles`, nor can a model be set on `p.Routing`. A test that does not give a slice spare capacity, or does not compare against a deep copy, will not see these bugs (rows 16, 22 and 23).
- **`CheckPack` cannot run on a composed pack.** The issued-after rule refuses every operator resource (fact 10), and the `Operator` rule refuses every operator row.
- **A refusal case can pass on an earlier rule.** Build each case's fixture to pass every rule before its own, and check it once with `t.Logf` (B2).
- **A neutering can panic.** An element assertion inside the `else` of a length assertion indexes past the end once the length check is neutered.
- **`go test -run` with no match exits 0.** Read B3's count.
- **`grep -c` exits 1 when it prints 0.** Read the number, not the exit status.

### Testing standards

- Tests are pure: no database, network or environment, and no `t.Skip`. Use `-race -count=1`.
- Test names are sentences.
- Errors are checked with `errors.Is`, never by matching text.
- Every absence test has a control, as in 2.1 to 2.6.

### Previous story intelligence

- 2.6 left `core.Pack` and `CheckPack` as they are here. Its decision 7 fixed a routing rule as a model role only, and this story's ranks rest on it. Its review decision 2 is the small floor: a pack holds at least one statement, resource entry and lexicon list. `Compose` inherits that floor through `CheckPack`.
- 2.6's traps that apply here:
  - a Go map cannot hold a duplicate key, so duplicate cases are built as slices;
  - the emergency-number scan forbids the number in any `.go` string or comment;
  - the whole mutation table is re-run after review patches.

### Git intelligence

- 0dc686a is main after 2.6's review (#139), and fe86caa is 2.6's development (#138).
- The last five commits touched `core/pack.go`, `core/seams.go` and `adapters/pack/` only through 2.6.
- No dependency was added since 2.6, and this story adds none.

### Project Structure Notes

- The new file sits beside `pack.go`, which holds the pack's own checks.
- `seams.go` keeps every type that crosses a port. `Overlays` crosses no port, so it lives in `compose.go`.

### References

- [Source: epics.md:663-673] Story 2.6b.
- [Source: spine:171-175] AD-14.
- [Source: prd:1328, prd:1330] Appendix C Configuration and Pack overlays.
- [Source: server/core/seams.go:96-173, server/core/pack.go] the pack's types and checks.
- [Source: dw:239, dw:285] owed items.

## Owed to later stories

- **Story 3.4.**
  - It calls `Compose` on the verified pack the loader returned, never on an earlier composed value, with the served snapshot's overlays whenever a snapshot is served, and with no overlays before any snapshot is served.
  - It decides what a refusal does. AD-14 is silent, and the adversarial fix "keeps the previous tree serving" (adv:120) was never adopted. A refusal can happen even for an overlay that passed at write: a later supplier pack can come to cover a language an operator wrote statements for, or name a resource the operator added. So it can happen at start, with a new pack and an old snapshot.
  - Serving the pack without the overlay would drop the operator's do-not-enter additions, which is a loosening. The fail-closed answer is to report not ready, with the refusal as the reason.
  - Story 3.4's own text says "until then, and whenever a revision fails, the last passed snapshot keeps serving" (epics:801). That covers a revision refused at serve, but not a new pack refusing the snapshot already served. That case is 3.4's to decide, and may be the owner's.
- **Story 3.8.**
  - The `overlay_file` serialisation and its canonical form (spine:280; dw:239).
  - The write-time call to `Compose`, and showing the wrapped refusal.
  - Saying "the pack already does this" for a restatement `Compose` accepts and drops.
  - Refusing a future verified-on date, with the instance's clock.
  - The served-markets configuration value, under Ruling 1 A.
  - Its **When** line takes no routing restriction, though Story 6.2 expects "overlay restrictions (Story 3.8)" (epics:1262). Settle that at 3.8's creation.
  - Operator statements are marked as needing the operator-statement key (epics:866). `Operator: true` is that mark's source.
- **Story 4.7.** It reads the composed register. When a country row and a subdivision row both apply (for example `US` and `US-IL`), choosing between them is 4.7's `core` function. `Compose` keeps one decision per code and profile, not one per place.
- **Story 6.2.** It reads the composed `Routing`. A route set to `none` whose outcome does not fire (`core.StatementFor` returns no statement) gets neither a model call nor a statement. The pack already has this shape on its crisis routes, and Ruling 2 A extends it to two more. 6.2 decides what such a turn receives.
- **Story 6.3.** Statements with `Operator: true` are signed by the operator-statement key and verified against key → root. Pack statements keep the supplier's `KeyID` and `Signature`.
- **Story 6.4.**
  - A crisis key may appear in a pack row and in operator rows. Resolving a member takes every matching row, the pack's first; never only the first match.
  - Appendix C's "audio reference" for an operator statement joins the statement overlay when the operator's recorded set is built (epics:1300; decision 17).
- **Story 6.6.** The served markets come from configuration (epics:1328), and the composed table never holds them. "Resolve numbers from the composed table" (dw:30) means `Compose`'s result.
- **Epic 6, the generic statement set.** Under Ruling 3 A, the supplier writes the two cessation statements and re-signs, rewording the placeholders (fact 8). This is the item already owed at 2-6:986 and dw:295, plus the reword.

## If Ruling 1 is B

The served markets become a fifth overlay kind:
- `Overlays` gains `Markets []string`, ISO 3166-1 codes, and the composed result carries them;
- an Appendix C changeset moves "markets" from Configuration to Pack overlays, and `schedule.json` changes with it;
- `TestOverlaysHoldsFourKinds` becomes five.

That changeset is not in this file, and the design would be put to the owner again before development.

## Owner rulings taken at the read — 5 October 2026

- **Ruling 1, option A.** The served markets are configuration, as Appendix C schedules them. `Compose` reads no market and protects every pack entry. CHANGESET-served-markets-2026-10-04 is approved and applied: AD-14's sentence (spine:175) and Story 3.8's **Then** line (epics:865).
  - Rejected: market restriction as a fifth overlay kind (B); leaving both texts (C).
- **Ruling 2, option A.** A routing restriction sets a route to `none`, only on `acute_trauma` and `psychosis_or_dissociation`, and never on `clear` or the two cessation routes.
  - Rejected: `none` on any route but `clear` (B); `coach` < `escalation` < `none` (C).
- **Ruling 3, option A.** The supplier writes the two cessation statements, at the re-sign already owed before any member is served (2-6:986; dw:295), and that re-sign rewords the placeholders. No operator statement may stand in a language the pack covers.
  - Rejected: a placeholder exception in the pack format and FR-12 (B).

The seventeen engineering decisions are endorsed as one batch.

What this fixes in the tasks: nothing changes, since the design was written for options A. P2 is met. C1's checks run against the changeset as applied.

## For the owner's read — three rulings, seventeen decisions

Retained as put.

### (a) The rulings, one at a time

**Ruling 1. Where the served markets live.** AD-14 says overlays "may restrict markets" (spine:175), and Story 3.8 stores the served markets as an overlay (epics:864-865). Appendix C, which the schema gate enforces, files "markets" under Configuration (prd:1328) and gives overlays no market field (prd:1330). FR-58 lists "markets, and the crisis resource overlay" as two settings (prd:578). The spine's review asked for a choice (adv:161), and none was made.

- **Option A (recommended): markets are configuration, as Appendix C schedules them.** The operator restricts markets in the console, as FR-22 says, and the value is stored in `configuration_file`. `Compose` reads no market and protects every pack entry. CHANGESET-served-markets-2026-10-04 amends AD-14's sentence and Story 3.8's **Then** line.
  - **Cost:** two governing lines change, a spine sentence and an epics line.
- **Option B: market restriction is an overlay, as AD-14 says.** Appendix C and `schedule.json` change to move "markets" into Pack overlays, `Compose` carries the list through, and 3.8 needs no change.
  - **Cost:** a schema the owner approved on 3 October is reopened, the gate's schedule is edited, and `Compose` grows a fifth kind it has no other use for.
- **Option C: leave both texts.**
  - **Cost:** Story 3.8 has to choose a store against one of them, and the review finding stays open.

**Ruling 2. What counts as restricting a route.** FR-10 lets an overlay "restrict the policy but never loosen it" (prd:239). Its one order is a model call against "a fixed statement and no model call". A rule names `none`, `coach` or `escalation` (fact 6). On the two cessation routes, the statement fires "and coaching continues" (`core/safety.go:42-49`), and 2.6 built the routing rule so that could be expressed (2-6:21). The record never says whether the escalation model holds a turn back further than the coach model.

- **Option A (recommended): a restriction removes the model call, on a route whose rule allows it.** An overlay may set `acute_trauma` or `psychosis_or_dissociation` to `none`, and nothing else; a turn on that route then gets only `core`'s statement. The two crisis routes are already `none`.
  - **Cost:** an operator cannot send cessation turns to the escalation model, or end coaching on them.
- **Option B: a restriction removes the model call, on any route but `clear`.**
  - **Cost:** an operator can set a cessation route to `none`, which ends the coaching that route's rule says continues.
- **Option C: `coach` < `escalation` < `none`, on any route but `clear`.** An overlay may also move a `coach` route to `escalation`.
  - **Cost:** it writes into the floor a claim the record does not make, that the escalation model is the safer one. If an operator configures the same model for both roles, the restriction does nothing. B's cost also applies.

Under every option, `clear` cannot be restricted (decision 16).

**Ruling 3. Who writes the two cessation statements.** Story 2.6's Ruling 4 A made `medical_alcohol` and `medical_sedative` placeholders that "say the operator writes them" (2-6:997). Their text reads "The operator writes this statement before any member is served" (`pack/statements.json`; fact 8). FR-12 says "No operator overlay may alter a statement's text" (prd:266), and AC 1 refuses an overlay that "alters a pack statement's text". So no operator can write them through an overlay, and the placeholder's promise and the floor cannot both hold.

- **Option A (recommended): the supplier writes them, at the re-sign already owed before any member is served, and that re-sign also rewords the placeholder.** The wording and the re-sign are already your items (2-6:986; dw:295), and you sign the pack (2.6's Ruling 3 A). This option adds only the reword. `Compose` refuses any operator statement in a language the pack covers, these two included.
  - **Cost:** an operator who wants their own cessation wording in a language the pack covers cannot have it. In a language the pack does not cover, the operator writes all five, these two included. The supplier's one wording serves every instance in its languages, and Epic 6 settles the generic set.
- **Option B: an operator statement may replace a pack statement the pack marks as a placeholder.** The pack format gains a placeholder flag, under a new schema version and a re-sign. `Compose` admits an operator statement in a covered language only for a flagged statement, and FR-12 is amended by changeset.
  - **Cost:** the floor gains an exception, and a governing line changes. Every client then verifies such a statement against the operator-statement key, not the supplier's, under one identifier the pack also signs.

### (b) Engineering decisions to endorse as one batch

1. **`Compose(p Pack, o Overlays) (Pack, error)` in `core/compose.go`. `Overlays` reuses the pack's row types**, one field per Appendix C overlay kind.
   - **Cost:** fields an overlay never uses (an operator statement's `KeyID`) must be refused when set.
2. **No removal can be written.** `Overlays` has no field for one, and a test pins the four fields. So "removes" is refused by the type, not by a rule.
   - **Cost:** none found.
3. **`Compose` protects every pack entry, not only a served market's.** It reads no market (fact 5; Ruling 1 A).
   - **Cost:** an operator cannot hide a pack entry for a market they do not serve. They never could under AD-14.
4. **Crisis additions are separate rows after the pack's.**
   - A key may appear in a pack row and in an operator row.
   - A resource that reuses a pack resource's name, case folded, under a shared key is refused.
   - An empty entry for a pack key is refused as Weakens.
   - No entry may be added to the country-unknown row (`ZZ`) at all, since a name or hours line could name a service there (CCR-20).
   - **Cost:** readers must take every matching row (Owed, 6.4). An operator cannot add a country-unknown fallback in a language the pack lacks; the supplier adds it at a re-sign.
5. **An operator resource's verified-on date must be a date, with no rule against the pack's issue date.** `Compose` reads no clock.
   - **Cost:** a future date passes `Compose`. Story 3.8's write path refuses it, with the instance's clock.
6. **An operator statement is refused in any language the pack's statements cover, whatever the region.** It must hold all five statements, and it carries no supplier key or signature. "A market the pack does not cover" (prd:266) is read by language. Statements are written per language, and an `en-GB` set beside the pack's `en` set could stand in front of the pack's text for members the pack already covers, against "A served market's crisis statements come from the pack's statement set" (prd:338). Which locale a member gets is 6.3 and 6.4's choice; refusing by language holds whatever they choose.
   - **Cost:** an operator cannot write an `en-GB` set while the pack covers `en`. The placeholders are Ruling 3.
7. **Do-not-enter additions only.**
   - Provisions are optional for an operator row, which is the operator's own decision. This reads CCR-57's "every cited provision re-read within twelve months" (ccr:583-584) as binding the provisions a row cites, and an operator's closure need cite none. That is a reading, not a text: CCR-27's gate enforces "every recorded do-not-enter decision" (ccr:278) whoever recorded it. `CheckPack` still requires a provision of every pack row.
   - Closing a pack `enter` or `enter_with_conditions` row moves that profile out of the pack row and into the operator's row, so the pack row's shape changes but its decision only tightens.
   - **Cost:** an operator cannot add `enter_with_conditions` where the pack is silent. AD-14 lists only do-not-enter decisions (spine:175).
8. **An item that restates the pack is accepted and changes nothing:** a do-not-enter the pack records, or a route the pack already gives that model.
   - **Cost:** 3.8 should tell the operator the pack already says so. A refusal would make an overlay that passed at write fail at start once a later pack records the same decision. A crisis resource identical to a pack resource is not accepted the same way: it is refused as shadowing, because a same-named resource with any other field would put two contacts under one name. A later pack can therefore still make an operator resource refused (Owed, 3.4).
9. **`Operator bool` on `CrisisResource`, `Jurisdiction` and `PackStatement`.** The loader leaves it false, and `CheckPack` refuses a pack row that sets it.
   - **Cost:** three port types grow a field, and `CheckPack` grows a rule. Assertion 7 reads `seams.go`, and the field passes.
10. **Two sentinels, `ErrOverlayMalformed` and `ErrOverlayWeakens`, wrapped with the kind, the row and the rule** (spine:165, :270).
    - **Cost:** none found.
11. **`Compose` runs `CheckPack` on the pack first,** and never on the result (fact 10).
    - **Cost:** the pack is checked twice at start.
12. **The result keeps the pack's `Version`, `Hash`, `IssuedAt`, `Draft`, `Classifier` and `Lexicon`.** The prompt hash already covers the content manifest separately (spine:168).
    - **Cost:** none found.
13. **No slice the result writes is shared with its inputs.** Nested slices it does not write may be shared, as with any copy of a `Pack`. With no overlays the result is `p` itself.
    - **Cost:** a few slice copies per compose.
14. **No caller in this story.** `cmd/instance`, the loader, `ports`, CI and the required checks are unchanged, and `Compose`'s tests run in the required `test` job.
    - **Cost:** nothing exercises it end to end until Story 3.8.
15. **The overlay's file format is Story 3.8's,** with 3.2's write path.
    - **Cost:** none found.
16. **The route `clear` cannot be restricted.** It is not a high-sensitivity route (prd:239), and `StatementFor` has no `clear` case (`core/safety.go:403`). So `none` would answer an ordinary turn with nothing.
    - **Cost:** none found.
17. **The statement overlay's "audio reference" (prd:1330) is not in `Overlays` yet.** `PackStatement` has no audio field, and no story before 6.4 serves crisis audio (epics:1300). 6.4 adds it to the statement overlay, with its own check.
    - **Cost:** if 6.4 puts the audio reference on `PackStatement`, `TestOverlaysHoldsFourKinds` does not change, since it checks the field types only. `CheckPack` and `Compose` would then each need a rule for the new field. Story 3.8's write path stores no audio reference until then.

### (c) Steps of your own

- **At the read:** the three rulings, then the batch. Under Ruling 1 A, apply CHANGESET-served-markets-2026-10-04 with the read's commit.
- **During development:** none.
- **Before any member is served:** the statement wording and re-sign you already owe (2-6:986; dw:295). Under Ruling 3 A, that re-sign also rewords what the two placeholders say about the operator (fact 8).

## Dev Agent Record

### Agent Model Used

Claude Opus 5.5 (`claude-opus-5-5`), 5 October 2026, in a worktree of its own on a branch from `origin/main` at ea3d5bd.

### Debug Log References

- **P1.** `origin/main` is ea3d5bd, not 0dc686a. `git diff --stat 0dc686a origin/main -- server/core/ server/adapters/pack/ pack/` prints nothing.
- **P2.** The owner's rulings are filled in, and Status was `ready-for-dev`.
- **P3.** `gofmt -l .` printed nothing, `go vet ./...` passed, the three packages passed under `-race`, and the seam check printed "seamcheck: all 19 seam assertions pass".
- **A1.** The build passed, `./core/...` and `./adapters/pack/...` passed under `-race` with `TestPackSignature` included, and the seam check printed 19.
- **A2.** `TestOverlaysHoldsFourKinds` passed on the stub, went red with a fifth field `Removed []CrisisEntry`, and went green once the field was removed.
- **B2, red first.** Run against Group A's stub, 20 tests failed: `TestComposeAddsEachKind`, `TestComposeClosesAPackEnterRow`, `TestComposeAcceptsARestatement`, `TestComposeNeverSharesItsInputs`, `TestComposeRefusesAnInvalidPack`, the three composed-pack subtests, and every Weakens case. The Malformed cases passed on the stub, because it refuses everything as Malformed.
- **B2, each case reaches its own rule.** A temporary `t.Logf` printed each case's error. Each of the 47 cases names the rule its case names, and each composed-pack subtest is refused only by its `Operator` rule: "resources row 2: resource 0 is marked as an operator's", "statements row 10: is marked as an operator's" and "jurisdictions row 1: is marked as an operator's". The log lines are removed (`grep -c ERR` prints 0).
- **B3.** `go test -list . ./core/ | grep -c -e Compose -e Overlays` prints `9`.
- **C1.** The changeset's four checks print `1`, `0`, `1` and `0`.
- **C2.** The mutation table was run by a script in a scratch worktree at ea3015a. For each row, the script did three things:
  - it applied (a) and required the set of failing leaf tests to equal the row's named set exactly;
  - it applied (b) on top and required green;
  - it reset the tree.

  All 27 rows held in one pass. The red counts are as follows:
  - **Row 1:** 53, which is 47 cases, three tests and three subtests.
  - **Row 2:** 4.
  - **Rows 3, 3b and 3c:** 2 each.
  - **Rows 4 to 15:** 1, 1, 2, 1, 2, 1, 1, 1, 4, 1, 1 and 1.
  - **Row 16:** 2.
  - **Rows 16b and 17:** 1 each.
  - **Rows 18 to 21:** 2, 1, 1 and 1.
  - **Row 22:** 2.
  - **Rows 23 to 25:** 1, 6 and 1.

  Rows 17, 21 and 24 name several assertions within one test, so each assertion was also seen to fire under (a). Row 17 fires the first and third overlays' err checks and register assertions. Row 21 fires the routing overlay's err check and routing assertion. Row 24 fires every `Operator` assertion in `AddsEachKind` and the third overlay's register assertion. The harness's first run stopped at row 17: it neutered the first err check before counting the third, which is a fault in the harness and not the row. The two neuterings were swapped, and the clean full pass above came after.
- **C3, denyscan.** `(cd server && go run ./cmd/denyscan ..)` passes, with 1290 tracked files scanned. `-history HEAD -exclude 0dc686a` passes, with four commits and 1643 added lines. A key-shaped plant built from fragments, in a staged new file under `server/core/`, gave `SECRET [github-token]` and exit status 1. After the plant was removed and unstaged, the scan passed again.
- **C3, the boundary gate.** Built with `-o` into the scratch directory and run as CI runs it, it reports "1290 files, 0 unallowed hits … self-test passed".
- **C3, the forms scan.** The archive's forms file was run with `git grep -c -i -I -P -f` over an array holding this story file, the changeset, `sprint-status.yaml` and the five Go files. It found nothing (exit 1). The same scan of this branch's commit messages printed 0. A plant appended to `compose.go` was found by the same command (`compose.go:1`), and so was a plant in a scratch copy of the changeset. Both plants are removed.
- **C3, the emergency-number test.** A string literal holding the three-digit US crisis number, written into `compose_test.go`, turned `TestNoEmergencyNumberLiteralInGoSource` red at `compose_test.go:479`. With the literal removed, `./cmd/seamcheck` passed.
- **Every commit.** `gofmt -l .`, `go build ./...`, `go vet ./...`, `go test -race -count=1 ./...` and the seam check (19) all passed.

### Completion Notes List

- `core/compose.go` holds `Overlays`, the two sentinels, `overlayErr`, the `restriction` and `closure` ranks, the `unrestricted` route set, and `Compose` with one check function per kind, in the design's rule order. Every rule shared with `CheckPack` is used, not copied.
- `CheckPack` refuses a row marked `Operator`. The rule is first in each row's checks: in `checkResources` it runs over the entry's resources before the country rule.
- **The register.**
  - The design's ranks for a decision are named `closure`.
  - A pack row loses each closed profile through `profilesWithout`. That function returns the row's own slice when nothing is dropped, and otherwise builds a new slice, so `p` is never written.
  - The same function leaves restated profiles out of an operator row.
- **The statement completeness rule** walks the overlay in order, so the first missing statement is reported the same way every time.
- **`TestComposeAddsEachKind`** keeps each `Operator` assertion separate from the element assertion beside it. The element assertion compares a copy with `Operator` cleared. Row 24's (b) can therefore neuter only the `Operator` assertions, as the table says.
- **`TestComposeRefuses`** has 47 cases. The eleven pinned cases are built as the design describes, and the other 36 each break one more Malformed or Weakens rule.
- The mutation harness lives in the scratch directory, not the tree. The story asks for the table to be run and recorded, not kept.
- No dependency was added. The loader, `ports`, the composition root, the pack, CI and the required checks are unchanged.

**Code review, 5 October 2026.** The five patches are applied. The record follows.
- **The routing allow-list.** `unrestricted` is replaced by `restrictable` (`acute_trauma`, `psychosis_or_dissociation`). The new test `TestComposeRestrictsOnlyTheTwoNamedRoutes` walks every route in sorted order.
- **Shadowing.** It compares each name against the pack names under its keys with `strings.EqualFold`. The pack keys are held in their own set, so the blank-entry rule still sees a key whose pack row lists no resource.
- **The missing-statement refusal.** It is built by `overlayErr` and names the row of the locale's first statement. Each locale is checked once, in overlay order.
- **Recomposing.** `Compose`'s comment now says which composed packs `CheckPack` passes. The new test `TestComposeNeverLoosensARecomposedPack` pins that such a pack still cannot be loosened.
- **The field test.** `TestOverlaysHoldsFourKinds` now counts an embedded field. It went red on an embedded `CrisisEntry` and green once that field was removed.

**The record after the patches.**
- B3's count is now 11.
- Every commit check passes, and the seam check prints 19.
- **The mutation table** was re-run at baea925, and all 29 rows held in one pass.
  - Row 25b is new: an embedded `CrisisEntry` field, red on `TestOverlaysHoldsFourKinds`.
  - Rows 1, 18, 19, 20 and 21 each name a new test as well, and their (b) neuters it too:
    - **Row 1:** both new tests, for a red count of 55.
    - **Row 18:** `NeverLoosens`, whose loosening becomes Malformed once `coach` ranks 1.
    - **Rows 19 and 20:** `RestrictsOnlyTheTwoNamedRoutes`.
    - **Row 21:** `RestrictsOnlyTheTwoNamedRoutes`, which restates the two crisis routes.
  - Rows 5, 6, 7, 10, 19 and 20 take new anchors for the patched code. Row 7's mutation is now `name == r.Name` in place of `EqualFold`.
- **Three findings are deferred** to `deferred-work.md`:
  - look-alike names;
  - text that renders as blank;
  - the formats of the contact fields and of `packURLRE`.

### File List

- `server/core/seams.go`: modified. `Operator bool` on `CrisisResource`, `Jurisdiction` and `PackStatement`.
- `server/core/pack.go`: modified. `CheckPack` refuses a row marked `Operator`.
- `server/core/pack_test.go`: modified. Three cases, one for each marked type.
- `server/core/compose.go`: new.
- `server/core/compose_test.go`: new.
- `_bmad-output/implementation-artifacts/2-6b-compose-the-pack-with-operator-overlays.md`: modified. Tasks, the Dev Agent Record and Status.
- `_bmad-output/implementation-artifacts/sprint-status.yaml`: modified. 2.6b is set to `review`.
- Code review: `server/core/compose.go` and `compose_test.go` are modified, `_bmad-output/implementation-artifacts/deferred-work.md` is modified, and `sprint-status.yaml` sets 2.6b to `done`.

### Change Log

- 5 October 2026 — code review: 26 findings merged into 20. None needed a decision, 5 were patched, 3 were deferred and 12 dismissed. All 29 mutation rows held, and the status was set to done.
- 5 October 2026 — developed. Group A added the `Operator` mark and the overlay types, and Group B added `Compose` and its tests: 47 refusal cases and nine new top-level tests. In Group C, the changeset's checks printed 1, 0, 1 and 0, all 27 mutation rows held, and the scans were green, each made to fire on a plant. Status set to review.
- 5 October 2026 — owner's read: Rulings 1–3 option A, all seventeen decisions endorsed, CHANGESET-served-markets-2026-10-04 applied; status ready-for-dev.
- 4 October 2026 — drafted against 0dc686a; three validation rounds.
