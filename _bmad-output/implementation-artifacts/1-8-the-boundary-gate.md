---
baseline_commit: db9f1d4
---

# Story 1.8: The boundary gate

Status: done

<!-- Created 30 September 2026 by bmad-create-story against db9f1d4 (#117, Story 1.7's development). Every cite below is against db9f1d4 unless it names the archive.

Four parallel read-only extractions came first:
- a census of every tracked file, text and binary, against the forms, and a candidate seed list built from the archive;
- the CI surface: the workflow, its shape test, requiredchecks, denyscan and seamcheck, with timings;
- the prior stories' records, 1.1 to 1.7, for everything owed to this story;
- the governing text: FR-81 and the requirements around it, D-12, D-15, AD-21, CCR-59, the rulings its Record lines cite.

The claims that decide the shape were then checked by hand with a scratch prototype of the normalisation, run over every tracked file's bytes and path:
- the proposed seeds fire only in the two client tests this story rewrites;
- any seed under eight characters matches font bytes;
- one practice-fixture identifier collides with agent tooling prose.

Validation round one used three fresh-context agents: a citation check, a skeptic of the rulings and decisions, and a literal trial. The trial built the gate as specified in a scratch clone and ran it on the real tree with the proposed seeds. It then ran every plant, the mutation table, the CI edits and the Android and iOS builds. The gate worked: 9 hits on 7 lines in the two client tests, and exit 0 after Group C.

Round one found 1 blocker, about 12 majors and about 25 minors:
- the blocker: C2's iOS range deleted the struct's closing brace;
- the (b) column of the mutation table could not go green;
- `requiredchecks_test.go` pinned "7 of 7" in four places;
- the owner's handle in its real casing escaped the list, and so did the joined lowercase form of any multi-word seed;
- the allow-list needed a full digest, and the output did not print it;
- facts 5 and 15 were false;
- two decisions settled questions that belong to counsel or the owner;
- decision 7 hid a coverage loss.

Validation round two used two fresh agents: a literal trial of the rewrite, with every task, every B test and all 27 mutation rows, and a combined skeptic and citation check. It found 0 blockers and about 10 majors, several of them in round one's own fixes:
- the generated joined forms blinded the self-test and mutation row 9 to the N3 split;
- row 23's (b) scanned an unstaged list;
- the plants check ran before Group C removed the hits it would see;
- nothing wrote the list header's archive commit;
- the changeset's check could not tell its two edits apart;
- a ruling missed FR-1's licence carve-out;
- a ruling mis-stated its cost and lacked an option.

A narrow round three re-trialled round two's eight mechanisms in a scratch clone. All eight worked as written. It found 1 major (the plants check under Ruling 2 option B) and 10 minors.

This revision carries every fix from all three rounds. Rulings went from two to four and now to three:
- the legal-tag ruling became decision 14;
- the recoverability question became decision 2's residual;
- Ruling 2 now asks only about the owner's own name forms.

The proposed seed table is in the archive at 0e25204 (local, not pushed). The owner's read on 30 September 2026 took all three rulings and endorsed the fourteen decisions, every one as recommended, and kept the seed table as it stands. Status is `ready-for-dev`. -->

**This file names no other business and not the owner.** D-15 rules: "From then on, scaffold planning documents and stories name no other business" (prd:1027). The gate this file specifies also scans this file, so it holds no seed in any form. The following never appear below:
- the business's names, its people's names, and the owner's name and handle;
- the working name;
- the removed method phrases;
- the gate's canary;
- the archive's address.

They are in `$ARCH/SEEDS-story-1-8.tsv`, never in the tree.

## What the tree holds that the acceptance text assumes

**Twenty-two facts decide this story's shape.** The names used in this section:
- "The census" is the scratch prototype described above.
- "The trials" are the literal trials of validation rounds one and two.
- "The forms" is `$ARCH/SCAN-FORMS-story-1-7.txt` (14 Perl patterns, archive 8050121), and "the plants" is `SCAN-PLANTS-story-1-7.txt` beside it.
- "The seed table" is `$ARCH/SEEDS-story-1-8.tsv`.
- "1-4" means Story 1.4's archived file, and so on. `1-7` is Story 1.7's file in this tree.

1. **The forms fire on 24 lines in 3 files today, all of them known.**
   - `SessionSurfaceContractTest.kt`, 20 lines:
     - comments at `:568`, `:576`, `:582`, `:584`;
     - the test name at `:602` and `:621`;
     - the needle list at `:604`;
     - the comment-stripper fixtures at `:628-631`, `:635`, `:640-644`, `:648`, `:652`, `:653`.
   - `SessionSurfaceContractTests.swift`, 3 lines: `:465`, `:481`, `:485`.
   - `.claude/skills/bmad-agent-analyst/customize.toml:43`: a management theorist's first name, which is also the owner's first name. This is a false hit.
   - Read as raw bytes, one form (the two-letter brand prefix) also matches six font files and `gradle-wrapper.jar`.
   - No form matches a tracked path.
   - This is 1.7's F1 result (1-7:888), unchanged.
   - The proposed seeds fire on fewer lines: 9 hits on 7 lines, in the two client tests only (the trials).
   - → decision 7; the seed rules.

2. **The client tests hold the names as needles, on purpose.**
   - **Android.** The sanitisation test and its KDoc are `SessionSurfaceContractTest.kt:567-614`, followed by a blank line at `:615`.
   - **iOS.** `sanitised()` and its doc comment are `SessionSurfaceContractTests.swift:464-491`. A blank line comes before them at `:463`, and `:492` closes the struct.
   - **What they do.** Each loops over three needles (the bare prefix and two spellings of the brand) over the client's source, with comments stripped.
   - **The ruling they record.** Their comments record an owner ruling of 9 September 2026: the scan is "SOURCE ONLY" and "is not a whole-artefact branding sweep".
   - **The stripper test.** Android's comment-stripper test (`:616-654`) uses a prefixed class name as its needle, and its KDoc names the sanitisation test twice (`:617`, `:621`). The stripper itself (`ClientSource.stripComments`) also serves the banned-element scan below it.
   - → decision 7.

3. **The gate is the first whole-tree scan with no exclusion that stays.** Stories 1.1 to 1.7 ran their name scans as one-off commands: "A committed test would put the old names back in the tree in cleartext, which 1.8's hashed seed list exists to avoid (FR-81, D-12)" (1-1:354).

4. **The owner's first name and surname are each a common name.** The first name alone is the analyst skill's false hit (fact 1). The full name, its joined form and the handle hit nothing in the tree. → the seed rules; Ruling 2.

5. **The working name's forms normalise to two seeds.**
   - 1-1b:503 lists seven forms: spaced, joined, kebab, snake, dotted, camel and the environment prefix.
   - After normalisation, every form with a separator or a case change becomes one two-word phrase. The joined lowercase form stays one token.
   - So the seed table's six working-name rows (C8 to C13) collapse to two seeds.
   - The two-word phrase is common English. The owner ruled that this story seeds the forms (epics:31; 1-1 Ruling 1, option A; "deciding at 1.8's read" rejected).
   - → decision 4.

6. **Short seeds match binary bytes.**
   - In the census, the two-letter prefix alone hit six fonts, and a two-token prefixed identifier of three characters hit two fonts.
   - No seed of eight characters or more (spaces excluded) hit any binary file.
   - → decision 1 (N5).

7. **The practice-fixture identifiers are live.**
   - **The first** (Story 1.2's "head-check"). `git grep -i -P 'head.check'` finds 51 lines in 9 files; the hyphenated literal alone finds 49. They include product code (`server/transport/transport.go:262`, `server/core/reply.go:131,133`, `server/cmd/practicemanifest/manifest.go:10,13,14`) and both clients' transport tests.
   - **The second** ("body-check") also sits in product comments (`SessionController.kt:190`, `SessionView.swift:771`) and at `prompt_test.go:343-344`.
   - **Why the second cannot be a seed.** Once normalised, it forms the same two words as agent tooling prose (`webhook-timeout-error.md:108`, and `api-request.md:369-370` across a line break) in each of nine `.claude/skills/bmad-*` folders.
   - Story 1.2 recorded "about 90 fixture lines".
   - → the seed rules.

8. **Some removed phrases are kept on purpose.**
   - "AI version of", with no name, is quoted:
     - by the requirements (`epics.md:442`, `:839`);
     - by the kept not-a-person row ("an AI version of one", `ci/permitted-denials.tsv:58`);
     - by a guard (`server/core/prompt_test.go:228`).
   - A four-word method sentence is a needle in `TestBlockACarriesNoArchivedMethod` (`prompt_test.go:227`).
   - Story 1.2 excluded "the sentences Block A keeps and the kept not-a-person row" (1-2:593-597; `deferred-work.md:26`).
   - → the seed rules.

9. **`LINEAGE.md` holds the old migration file names.** None of `ledger`, `lpg`, `ladder_judgement`, `block_a`, `briefing`, `briefings`, `manner` or `practice` may be a seed, "or the gate goes red on the lineage record" (1-3:641; `deferred-work.md:37`). None is.

10. **The legal tags stay under Story 1.7's Ruling 3.**
    - `git grep -P '\[LEG[A]L\b'` outside `_bmad-output/` and `docs/` finds 731 lines in 102 files.
    - 1.7 put "whether a legal tag's rule-number pattern is a seed" to this story's read (1-7:705; `deferred-work.md:84`).
    - G-4 now holds the question of whether such identifiers are a reference to the archived business at all (prd:1076, Story 1.7's Edit 5).
    - Story 1.6's review asked the same of the workflow's comments: "nothing holds B6's rule … unless 1.8 chooses to seed the rule labels" (1-6:750).
    - While the tags stay, seeding their pattern would turn the gate red on the tree, against FR-81's "passes on the tree" and its empty allow-list.
    - → decision 14.

11. **The signing team identifier stays in the tree.**
    - It is at `ios/Mentor.xcodeproj/project.pbxproj:274`, `:301`, `:327` and `:345`, and Epic 10 keeps it.
    - Story 10.7 "adds it to the seed list when it moves the ID out" (1-1:270).
    - → the seed rules; Owed.

12. **The default theme's values are in the tree by ruling.**
    - Eighteen distinct colour values are at `_bmad-output/planning-artifacts/ux-designs/ux-mentor-scaffold-2026-09-27/DESIGN.md:13-33`, mirrored in `Tokens.kt` and `Tokens.swift`.
    - The typefaces are Fraunces, Source Sans 3 and Source Serif 4 (FR-1, prd:146), and the icon font is Phosphor Light.
    - FR-81 as amended: "The seed list does not include the default theme's colour values or typeface names (FR-1)" (CHANGESET-default-theme-2026-09-27, C2).
    - The archived palette's NAME is a form. It hits nothing.

13. **The salt cannot be a secret, so the list can be confirmed.**
    - The workflow may hold no `secrets.` or `vars.` expression, comments included (`server/cmd/requiredchecks/workflow_test.go:442-453`).
    - A fork runs the workflow with no secret (FR-90), and ruling 5.7 has the operator's own CI run the gate.
    - So the salt ships in the tree. Anyone who holds a candidate phrase can hash it and learn whether it is a seed.
    - About half the seed rows come from material that was never public: the old identifiers, the design-system and fixture identifiers, and the method block of a private repository. The rest, the owner's full name among them, can be confirmed by anyone who holds the archived business's public text.
    - FR-81's own sentence says this is how "the gate itself carries no … material" (prd:694). D-12(8) endorsed "salted hashes" as the smallest thing that satisfies CCR-59 (prd:997-1008).
    - → decision 2; Ruling 2.

14. **A memory-hard hash is out of reach.**
    - The tree is 1,150 tracked files and 18.9 MB, and about 2.15 million tokens.
    - The trials' built gate hashes every window of the list's token counts (1 to 12) over the tree in about 3.0 s; a race-built binary takes 42 s.
    - An argon2 or scrypt hash per window would take hours.
    - `golang.org/x/crypto` is not a dependency (`server/go.mod`).
    - → decision 2.

15. **Unicode normalisation would add an import.** `golang.org/x/text v0.29.0` is an indirect requirement (`server/go.mod:23`) that the module never imports. NFKC or accent folding would make it a direct import. → decision 1 (N4).

16. **Some tracked files look binary but are source.**
    - `android/app/src/test/kotlin/example/mentor/ClientSource.kt:89` holds a literal NUL, so `git grep -I` and `file` call it binary (the census). `git grep -I` skips binaries (1-7:628).
    - `git grep -I` skips 11 tracked files: 8 fonts, the Gradle jar, `tts/voices/stock.wav` and that source file.
    - No UTF-16 file, symlink or submodule is tracked today. UTF-16 files are invisible to denyscan (`deferred-work.md:68`).
    - → decision 3.

17. **denyscan reads the working tree, not the index.**
    - "A staged key that has since been edited out on disk passes locally" (`deferred-work.md:69`, still open).
    - A directory reached through a symlink is scanned twice (`deferred-work.md:70`).
    - The gate is a new command and need not repeat either.
    - → decision 3.

18. **The workflow's shape test pins every job, and the verdict's tests pin the count.**
    - **Each job** needs an entry in `checkingLines` (`workflow_test.go:241-257`) and in `timeouts` (`:277-280`).
    - **One set.** The workflow's jobs, the build gate's one-line `needs:` (`.github/workflows/ci.yml:319`) and the rows of `ci/required-checks.tsv` must be one set (`workflow_test.go:322-367`). The order of the rows is compared too (`requiredchecks_test.go:351`).
    - **Key order.** `TestTheParsersSeeTheWorkflow` needs the seven existing keys contiguous and in order, with the list ending in `build-gate` (`workflow_test.go:542`). A new job after `android` satisfies this.
    - **What the workflow may not hold:** a job-level `if:`, a `permissions:` block outside the gate, or an unpinned action (`:182-236`, `:375-384`, `:455-475`).
    - **The count.**
      - `requiredchecks_test.go:18` pins `theSeven`.
      - Its helper `sevenRows` and four expected strings pin the count: "7 of 7" and "6 of 7" at `:128`, `:130`, `:140` and `:194`. Comments at `:36`, `:57` and `:193` say the same.
      - `TestTheRealFileLoads` (`:342-354`) compares the real file with `theSeven`.
    - → Group D.

19. **"A check that is one test" needs a proof nobody has built.**
    - `ci/required-checks.tsv:14-17` says such a check "gets a job of its own, and that job must fail when its test did not run … The first story that adds such a check builds that proof."
    - A gate that is a command, whose self-test runs inside the command on every run, is not one test.
    - → decision 5.

20. **Branch protection requires one check.** A read-only `gh api …/branches/main/protection` on 30 September showed:
    - `required_status_checks.contexts` is `["build gate"]`, and strict;
    - admins enforced, linear history, no force pushes.
    - A new job reaches branch protection through the build gate's verdict.

21. **The history holds every form, and the host holds the handle.**
    - **Commits and refs.** There are 481 commits across all refs, 127 of them on `main`. `git ls-remote origin` lists 70 branches and 120 `refs/pull/*` (61 and 113 on 29 September, 1-4:718-723).
    - **Forms.** Every one of the 14 forms is added or removed in some commit.
    - **The voice sample.** The removed macOS `say` sample, whose licence bars redistribution, is in that history too (1-4:723).
    - **The host.**
      - The repository's name on its host is the old working name (1-7:704).
      - It sits under the owner's personal account, whose name is the handle: "the account has no organisation" (1-4's read).
    - 1-4 decision 15 put the history question to this story's read, before Story 2.9 publishes.
    - → Ruling 1.

22. **`bmad-party-mode` writes tracked memory under `_bmad-output/`.**
    - `memory_dir = "{output_folder}/party-mode/memories"` (`.claude/skills/bmad-party-mode/customize.toml:68`).
    - The folder is not ignored, and does not exist yet.
    - 1.7's review deferred it: "→ Story 1.8's gate; or ignore the folder or move `memory_dir`" (`deferred-work.md:93`).
    - The form a party session is likeliest to write is the owner's first name, which is not a seed (fact 4).
    - → decision 11.

## Story

As an operator,
I want a build-failing gate that refuses the archived material if it ever returns, without carrying that material itself,
So that the template stays clean through every future change, including the supplier's updates.

## Acceptance Criteria

1. **Given** the tree after Stories 1.1, 1.1b and 1.2 to 1.7, **when** the boundary gate runs in the conformance workflow (added to the required-checks file from Story 1.6), **then** it scans every tracked file of every type for the seed list's phrases and identifiers, and passes on the tree (FR-81, SM-7).
   - *Reading:*
     - "Every tracked file of every type" is every path in the index, text and binary alike. The path is scanned as well as the content (decision 3).
     - "Passes on the tree" holds after Group C removes the needles in fact 2.
2. **And** the seed list includes the old module path, namespace and bundle identifier recorded by Story 1.1, and the working name's forms under Story 1.1's Ruling 1.
   - *Reading:* mutation rows 8 to 11, 24 and 25 plant each of these from its real cleartext.
3. **And** the seed list ships only as salted hashes of normalised phrases and identifiers, never as cleartext, and it does not include the default theme's colour values or typeface names (FR-81 as amended).
   - *Reading:* a test proves the absence by hashing each theme value and typeface name, and every bare word the record names, with the list's salt (decision 12).
4. **And** the allow-list exists and is empty (FR-81).
   - *Reading:*
     - `ci/boundary-allow.tsv` exists, the gate refuses to run without it, and on this tree it holds no row.
     - FR-81 says "empty on the scaffold". This story reads that as a state of the template, not a rule for an operator's fork, which may add rows (decision 6).
5. **And** a planted seed phrase in each of Go, SQL, Markdown, TSV, JSON, Swift, Kotlin and web code turns the gate red, one at a time (SM-7).
   - *Reading:* proved twice.
     - Go tests plant the canary in scratch repositories (B8).
     - Mutation rows 1 to 8 plant real seeds in the eight types:
       - a line of the plants file (rows 1, 2, 6, 7);
       - a cleartext seed (rows 3, 4, 5, 8).
     - `web/` does not exist yet; the only tracked `.html` files are agent tooling under `.claude/skills/`. So row 8's web plant is a new staged file.
6. **And** the gate's own self-test plants a phrase whose hash is on the list and asserts red.
   - *Reading:* the gate runs this self-test on every run, before it reads the tree, and exits 2 when the self-test does not fire (decision 5).
7. **And** bare common words (for example "practice", "stage") are not seeded, so the generic mechanism's names do not trip it.

## The gate, as this story builds it

The engineering decisions below are specified in this section: decisions 1 to 6, 8 to 10 and 13.

**Amended at the two code reviews (30 September 2026).** The subsections below state the gate as this story specified it. The reviews changed these points, and "Review Findings" has the detail:
- **N1:** a blob that starts with a UTF-16 mark is read both ways.
- **N6:** a one-token row is also matched inside a longer token, and as the first letters of several tokens run together.
- **The list:** a `runes` row follows the salt row, and the scan refuses a list without one. A one-token row is 8 to 256 runes.
- **The self-test:** six samples, not four.
- **Output:** a part prints as `matches "<part>" inside "<token>"` or `across "<tokens>"`. The summary ends `<rows> allow-list rows, <n> seed rows, <n> one-token lengths, self-test passed`. A path with anything unprintable is quoted.
- **Usage:** `-generate` takes `-remove`, and refuses to drop a row of the list file it replaces without it. It refuses a cleartext file with a NUL or an invalid byte.
- **Residuals:** the list in `normalise.go` replaces the one below.

### Files

- `server/cmd/boundary/` is `package main`, standard library only. It holds:
  - `main.go`, the command;
  - `normalise.go`;
  - `list.go`, the seed list and the allow-list;
  - `generate.go`;
  - their tests.
- `ci/boundary-seeds.tsv` is the salted-hash seed list.
- `ci/boundary-allow.tsv` is the allow-list: a header and no rows.

### Normalisation (N1 to N6)

The generator and the scanner call the same functions.

- **N1. Decoding.** Content is decoded from the blob's bytes.
  - A blob starting `FF FE` is UTF-16LE, and `FE FF` is UTF-16BE. Each is decoded after its BOM.
  - A UTF-8 BOM is dropped.
  - Everything else is read as UTF-8, and each invalid byte is a separator.
  - No file is skipped as binary. A NUL is a separator.
- **N2. Words.** A word is a maximal run of runes for which `unicode.IsLetter` or `unicode.IsDigit` is true.
  - Every other rune separates words.
  - `\n` advances the line count, and a `\r` is a separator.
- **N3. Tokens.** A word splits into tokens:
  - before an uppercase rune that follows a lowercase rune or a digit;
  - before an uppercase rune that follows an uppercase rune and precedes a lowercase one.
  - So `userID` gives `user`, `id`, and `HTTPServer` gives `http`, `server`.
- **N4. Case.** Each token is lowercased with `strings.ToLower`, in a statement of its own. Nothing else is folded: there is no NFKC and no accent stripping (fact 15).
- **N5. Seeds.** A seed is the tokens its cleartext normalises to, joined by one space. It has 1 to 12 tokens and at least 8 runes, spaces excluded (fact 6).
- **N6. Windows.** The gate hashes every window of *n* consecutive tokens, for each *n* the list holds.
  - Windows run over a file's whole content, so a phrase wrapped across lines matches. It is reported at its first token's line.
  - The file's path is scanned separately, and no window crosses from the path into the content.

**Residuals, recorded.** These escape N1 to N4:
- UTF-16 without a BOM;
- URL-encoding (`%20`);
- backslash escapes inside string literals (a `\n` joins the letter `n` to the next word; `\u` escapes);
- HTML entities;
- look-alike and accented letters.

A copy-paste of the archived material carries none of these, and each is visible to a reader.

### Digest

`hex(HMAC-SHA256(key = the salt's 32 bytes, message = the seed text))`, in lowercase, 64 characters.

### `ci/boundary-seeds.tsv`

- **Layout.**
  - `#` comment lines and blank lines are ignored.
  - Then one row `salt<TAB><64 hex>`.
  - Then seed rows `<n><TAB><64 hex>`, sorted by digest and unique, where *n* is the seed's token count.
- **The header.** It is written by the generator, never by hand, and says:
  - that the list is made by `boundary -generate` from a cleartext file the supplier keeps outside the tree, and that no row is edited by hand;
  - the archive commit of that cleartext, from the generator's `-archive` flag;
  - the rule Ruling 3 settles.
- **The loader exits 2**, naming `file:line`, on:
  - a list that is not in the index;
  - no salt row, a salt row that is not first, or a salt that is not 64 lowercase hex;
  - a row without exactly two columns;
  - an *n* outside 1 to 12;
  - a digest that is not 64 lowercase hex;
  - a duplicate, or rows out of order;
  - no seed row.

### `ci/boundary-allow.tsv`

- **Layout.**
  - `#` comment lines and blank lines are ignored.
  - Rows are `path<TAB>digest<TAB>reason`, where `digest` is the full 64-hex digest the gate prints.
  - A row allows hits of that digest in that exact tracked path, in its content or its path.
- **The run aborts with exit 2, before the self-test and the scan,** on:
  - an allow-list that is not in the index;
  - a row without exactly three columns;
  - an empty reason;
  - a duplicate (the same path and digest).
- **These row errors are collected during the run and printed after the hits, then exit 2:**
  - a path not tracked;
  - a digest not on the list, including one that is not 64 lowercase hex;
  - a row that allowed nothing in this run (a stale row). A row whose digest is not on the list is kept for this check, and is stale too.

**Both lists are read from the index**, like every other file. The blob ids come from `git ls-files -s -z -- ci/boundary-seeds.tsv ci/boundary-allow.tsv`. So what CI checks is what is committed, and a local edit must be staged to count. The loader reads a missing allow-list through one refusal condition, placed before an empty-list default, so that a mutation row can neuter the refusal alone.

### The canary and the self-test

- **The canary.** The dev agent chooses four invented words, together at least 24 runes, that name nothing.
  - It is **never written whole** in a tracked file, in a commit message on a branch that merges, or in a story file. E8 is the one exception: a commit on a scratch branch that never merges.
  - The gate's source holds it as one hex constant of its UTF-8 bytes. Tests decode that constant.
  - The generator writes the canary's two rows (its 4-token seed and its joined form) itself, apart from its joined-form code for other seeds.
- **The self-test.** On every run, before it reads the tree, the gate builds an in-memory sample holding the canary four ways:
  - as prose wrapped across a line break;
  - in camelCase, embedded between two other words in one identifier;
  - in SCREAMING_SNAKE_CASE;
  - joined in lowercase.
  - The first three must each hit the canary's 4-token digest. The fourth must hit its joined digest. Otherwise the gate exits 2 with `boundary: self-test failed`.
  - So on every run the self-test proves that the list loaded, that the salt matches, and that N2, N3, N4 and N6 and the hash agree with the generator's. Because the camelCase sample is embedded, it hits the 4-token digest only if N3 splits it.
- **Shared code.** The self-test calls the same normalise, window and match functions as the tree scan. The tree scan's reporting of a hit (the allow-list check, the print, the count) is code of its own, so a mutation row can neuter it without touching the self-test.

### Reading the tree

- **The index.** `git -C ROOT ls-files -s -z` lists it. The gate prints git's stderr and exits 2 when:
  - git fails;
  - nothing is tracked;
  - an entry is unmerged (stage above 0).
- **Blobs.**
  - A submodule entry (mode 160000) is scanned by path only.
  - Every other entry is scanned by path and by content. That includes a symlink, whose blob is its target.
  - Content is read from the object database through one `git cat-file --batch` process, by the blob id `ls-files` gave.
- **The git environment** is cleared exactly as denyscan's `gitEnv` clears it (`server/cmd/denyscan/history.go:186-200`). Copy its whole list into the new package; do not import it.
- **The index, not the working tree.** A change must be staged to be seen. CI's checkout index is the commit (decision 3).

### Output and exit

- **Paths.** Every path is printed relative to ROOT, never absolute. The absolute paths on this machine name the owner.
- **Hits** go to stdout.
  - A content hit prints `path:line: boundary seed <64 hex digest> matches "<the matched normalised tokens>"`.
  - A path hit prints `path: (path) boundary seed …`.
  - An allowed hit prints nothing, and counts as allowed.
- **Errors and the summary** go to stderr. The collected row errors come after all hits. The last line is:
  - `boundary: <files> files, <hits> unallowed hits, <allowed> allowed, <rows> allow-list rows, self-test passed`.
  - B7 checks the order with one writer shared by both streams.
- **Exit status.**
  - 0: no unallowed hit.
  - 1: at least one unallowed hit.
  - 2: untrusted input. An input error still exits 2, and it does not hide the hits printed before it.
- **Usage.**
  - `boundary ROOT` scans.
  - `boundary -generate -seeds FILE [-archive COMMIT] [-new-salt] ROOT` writes `ROOT/ci/boundary-seeds.tsv` to the working tree. Stage it to take effect.
  - CI and the mutation table run a built binary, never `go run`, which turns exit 2 into 1 (1-5:698).

### The generator

- **Input.** It reads one cleartext seed per line. `#` lines and blank lines are ignored.
- **The existing list.** It reads the list from the working tree (where it writes), validates it in full, and keeps its salt and its archive commit.
  - `-new-salt` takes 32 bytes from `crypto/rand` instead.
  - `-archive COMMIT` replaces the recorded commit.
  - With no existing list, it needs both `-new-salt` and `-archive`, and exits 2 without either.
  - An existing list that fails validation is refused (exit 2), even with `-new-salt`.
- **Refusals.** It normalises each line. It refuses, with exit 2, a line with no token (for example, punctuation only), with more than 12 tokens, or with fewer than 8 runes. It names the line by NUMBER only and never echoes it.
- **Joined forms.** For every seed of two or more tokens, it writes the seed's joined form: its tokens concatenated into one token. It then writes the canary's two rows itself.
- **The report.** It prints:
  - how many lines it read;
  - how many duplicates it collapsed;
  - the number of distinct seeds;
  - the number of joined forms added, and how many were already seeds;
  - the number of rows written;
  - when the salt was kept, how many digests were added and removed against the old list.
  - It prints no cleartext.

## The seed list

**The table.** The proposed seeds are in `$ARCH/SEEDS-story-1-8.tsv` (archive 0e25204): 131 rows. Each row has:
- an id and a verdict;
- the reason for any exclusion;
- a kind;
- the cleartext and its source.

**The counts.** The 97 `seed` rows normalise to 92 distinct seeds:
- the working name's six rows collapse to two (fact 5);
- the old namespace's path form equals the namespace.

The generator adds 80 joined forms, of 86 multi-token seeds (6 are already seeds), and the canary's two rows. So the list holds 174 seed rows. A1 extracts the 97 cleartext seed rows, and A3 generates the list from them.

### Seeded

- **The 14 forms' literals** (C1 to C4, C6, C7, C14 to C16, C19 to C21, C23, C24, C131):
  - the brand, spaced and joined;
  - the owner's full name and its joined form;
  - the handle, joined and in its real casing;
  - the repository slug, the reverse domain and the domains;
  - the archived palette's name;
  - the company;
  - the territory names.
- **AC 2:**
  - Story 1.1's old module path, namespace, its path form, and the old bundle identifier (C25 to C28);
  - Story 1.1b's old app, test target, theme, log tag, databases, secret name and command directory (C29 to C36);
  - the working name's forms (C8 to C13).
- **The domains and the joined method term** (C37 to C39).
- **The removed method text Story 1.2 owed:**
  - the phrase naming the AI version of the owner (C41);
  - fourteen distinctive sentences, images and vocabulary pairs from the method block Story 1.2 cut (C43 to C52, C54 to C57). They are taken from `server/core/prompt.go` at a3107f8, and none is a sentence Block A keeps (fact 8).
- **From the pathway document and the archive:** course and territory names, method tools, terms, products, companies and document names (C58 to C61, C68 to C75, C77 to C86, C88, C89, C92).
- **The voice-clone disclosure's wording** Story 1.4 owed (C64, C65).
- **Brand-prefixed identifiers** of the archived design system and fixtures that reach eight characters (C94 to C129, less the excluded).
- **The BMAD configuration line** a reinstall restores with the owner's first name (C130; 1-4:642). The phrase seeds the line, not the name, so the analyst skill does not trip.

Ruling 2 decides whether the owner's personal name forms (C6, C7, C19, C131, and C130) stay seeded.

### Excluded, each with its reason (34 rows)

- **Names:**
  - the owner's first name alone and surname alone (C17, C18; fact 4);
  - the archive repository's name, two generic words whose address the handle seed covers (C22).
- **Anything under eight characters** (fact 6):
  - the two-letter prefix alone (C5);
  - the three-letter method prefix and the course abbreviations (C76, C90, C91);
  - 20 short prefixed identifiers (C87, and 19 of C93 to C129).
- **Live in the tree:**
  - the signing team identifier (C40; fact 11; Story 10.7);
  - the practice-fixture identifiers (C62, C63; fact 7).
- **Fragments:**
  - the fragments the tree keeps on purpose (C42, C53; fact 8);
  - the disclosure's content key and a generic legal fragment, both live in the clients (C66, C67).

Beyond these rows:
- nothing the default theme holds is a seed (fact 12);
- nothing `LINEAGE.md` lists is one (fact 9);
- no legal-tag pattern is one (decision 14).

**Every plant is checked against the list** (E2), once Group C has removed the client tests' hits. Plants 3, 8, 9 and 13 plant excluded forms: the prefix, the first name, the surname and the archive's name. Under Ruling 2 option B, plants 4 and 10 also plant excluded forms, because they hit only C6 and C131. Every other plant must hit. A row the owner changes at A1 may change this list.

The owner may pull any row in or out at the read. To add a seed later:
1. commit one line to the archive's file;
2. run `-generate -archive <that commit>` without `-new-salt`.

## Earlier instructions this story does not follow

- **"the history scan and Story 1.8's gate read every commit a pull request brings"** (1-7:591).
  - No governing text says the gate reads history. FR-81 and AC 1 say it scans "the tree" and "every tracked file".
  - The gate reads the index (decision 3). Reading each push's range is owed to Story 2.9 (decision 10).
- **"about 90 fixture lines"** for the practice-fixture identifiers (1-2:596; `deferred-work.md:26`). Today it is 51 lines in 9 files (fact 7), and neither identifier is seeded.
- **The 9 September 2026 ruling that the client sanitisation scans are "SOURCE ONLY"** (fact 2).
  - That ruling set the scope of a needle scan, under the archived business's constitution, before the pivot.
  - The gate replaces that scan with a whole-tree scan, as 1-4 expected: "The gate's hashed seed list replaces them" (1-4:714-725).
  - Decision 7 records what the gate no longer catches.
- **"A seed list that normalises case and separators reduces them all to one phrase"** (1-1b:503). The forms reduce to two seeds. The generator's joined forms close the gap between them (fact 5).

## Tasks / Subtasks

### Preconditions

Stop and report if any of these fails.

- **P1.** `sprint-status.yaml` shows Story 1.7 as `done` (true at db9f1d4).
- **P2.** The owner's read is recorded in this file, with Rulings 1 to 3 taken. CHANGESET-boundary-seed-list-2026-09-30 is marked with the edit approved, if any.
- **P3.** The archive is ready:
  - `git config --get scaffold.archive` prints the archive clone's absolute path (`$ARCH`);
  - `git -C "$ARCH" status --porcelain --ignored` prints nothing;
  - `$ARCH` holds `SEEDS-story-1-8.tsv` at 0e25204, or at a later commit the owner names.
  - A2 pushes 0e25204 if it is not on the archive's remote.

### Working rules

- **Where to work.**
  - Use a new worktree, `$WT`, on a branch `story/1-8-the-boundary-gate` cut from `origin/main`. Record that commit as `$BASE`.
  - Keep scratch files under `$SCRATCH`, outside the tree.
- **Paths.** Write `$WT`, `$ARCH`, `$SCRATCH` and `$GATE` (the built binary, `$SCRATCH/boundary`), never literal paths. The paths on this machine carry the owner's name and the old working name (1-7 Trap 1).
- **Commits.**
  - One commit per group, staged by name, never with `git add -A`.
  - Check `git branch --show-current` in the same command as each commit.
- **The gate.** After every change to it, rebuild it with `go build -o "$GATE" ./cmd/boundary` from `$WT/server`, then run `"$GATE" "$WT"; echo "exit $?"`.
- **Scans.**
  - End every scan with `; echo "exit $?"`.
  - `git grep` exits 1 when clean, 0 on a hit, and 128 on a failed scan.
  - Use `-P`, never `-E`. Exclude with `':(exclude)…'`, never `:!`.
- **Seeds and the canary.**
  - Never commit a seed in any form.
  - Write the canary whole only in E8's scratch commit.
  - Stage plants, scan, then unstage and restore them. A seed in a branch commit stays in the pull request's run.

### Group A — the cleartext and the list (AC 2, 3, 7; decisions 4, 8, 12)

- [x] **A1.** Extract the seeds with `awk -F'\t' '!/^#/ && $2=="seed" {print $5}' "$ARCH/SEEDS-story-1-8.tsv" > "$SCRATCH/seeds.txt"`. Then:
  - add the rows the owner pulled in at the read;
  - remove the rows the owner pulled out, and apply Ruling 2.
  - Expect 97 lines, adjusted by those changes.
- [x] **A2.** Write the archive side:
  - Write `$ARCH/SEEDS-story-1-8.txt` as a copy of `$SCRATCH/seeds.txt`, so the next `-generate` run has its input.
  - Add a section to `$ARCH/README.md`. It says:
    - what the two files are;
    - that the template's list is generated from the `.txt`;
    - how to add a seed: commit one line in the archive, then run `-generate -archive <that commit>` without `-new-salt`;
    - that a new salt changes every row.
  - Commit both in one archive commit, then `git -C "$ARCH" push`. Record the commit as `$SEEDCOMMIT`.
- [x] **A3.** Once B1 to B6 have built the generator, run `"$GATE" -generate -seeds "$SCRATCH/seeds.txt" -archive "$SEEDCOMMIT" -new-salt "$WT"; echo "exit $?"`. Expect exit 0 and this report:
  - 97 lines read;
  - 5 duplicates collapsed;
  - 92 distinct seeds;
  - 80 joined forms added, 6 already seeds;
  - 174 seed rows written. The owner's changes may change these numbers.
- [x] **A4.** Write `ci/boundary-allow.tsv`: a header and no rows. Then `git add ci/boundary-seeds.tsv ci/boundary-allow.tsv`. Both lists are now in the index, and they are committed with Group B (B11). The list cannot be tested without the command.

### Group B — the command (AC 1, 3, 4, 6, 7; decisions 1 to 6, 8, 9, 12, 13)

- [x] **B1.** `normalise.go`: N1 to N6 as specified. Write one function from bytes to tokens with line numbers, and one from a cleartext line to a seed. Golden tests cover:
  - ASCII prose, the N3 splits (including a camelCase run embedded in a longer identifier), and digits;
  - multi-byte letters, an invalid UTF-8 byte and a NUL;
  - CRLF line counts;
  - UTF-16LE and UTF-16BE with their BOMs, and a UTF-8 BOM;
  - a window across a line break, reported at its first token's line;
  - a path;
  - one case per recorded residual, asserting that it does NOT match. That pins the residual, so a later change that closes it is seen.
- [x] **B2.** The digest. A test pins one digest for a fixed salt and a fixed neutral seed. Compute it once with `crypto/hmac` and write it in as a literal.
- [x] **B3.** `list.go`: the seed-list and allow-list loaders, both reading from the index.
  - A table test covers every refusal in "The gate, as this story builds it".
- [x] **B4.** `main.go`: the tree reader, the scan, the self-test, the output and the exit codes, as specified. The canary is one hex constant, and nothing else in the package holds it.
- [x] **B5.** `generate.go`: the generator as specified. It writes the list's header, including `-archive`'s commit and the sentence Ruling 3's option gives:
  - option A: "A seed is added freely; a seed is removed only with the owner's approval, recorded (FR-81)";
  - option B: "Every change to this list is a changeset the owner approves (FR-91)";
  - option C: "A removal is visible in the generator's report; review decides".

  Its tests:
  - A punctuation-only line, a 13-token line and a 7-rune line are each refused by number, and the line's text is absent from the output.
  - A blank line is ignored.
  - The salt and the archive commit are kept when their flags are absent, and replaced when present.
  - The whole old list is validated. With no list and no `-new-salt`, the generator exits 2.
  - Rows are sorted and unique.
  - Joined forms are written for other seeds, and the canary's two rows are written apart from them.
  - Duplicates are collapsed and counted, and the added and removed counts are right.
  - No output holds any cleartext.
- [x] **B6.** A scratch-repository helper, like denyscan's `plantTree` (`denyscan_test.go:71-88`).
  - It runs `git init` in `t.TempDir()` with a clean git environment: `GIT_CONFIG_GLOBAL=/dev/null`, `GIT_CONFIG_NOSYSTEM=1` and a fixed identity, as at `denyscan_test.go:1042-1055`.
  - It copies in the real `ci/boundary-seeds.tsv` and an empty allow-list, and stages them with the files the test names.
- [x] **B7.** Scratch-repository tests of the run:
  - A clean repository exits 0 and prints the summary.
  - The canary in a staged file exits 1, naming a relative `path:line` and the full digest.
  - The same canary unstaged in the working tree exits 0, because the index is what is read. A list broken on disk only still loads.
  - Each of these exits 2: a list not in the index, an allow-list not in the index, a list without the canary's rows (the self-test), and an unmerged entry.
  - An allow-list row that matches a hit exits 0, and counts the hit as allowed.
  - A stale row, an unknown digest and an untracked path each exit 2.
  - A row with two columns, beside a staged canary, exits 2 with no hit and no summary line: the abort class stops the run before the self-test.
  - Hits come before the collected errors, checked with one writer shared by stdout and stderr, and the errors do not hide them.
- [x] **B8.** The plants (AC 5). Use one scratch repository per case. Decode the canary from the constant, and write it in each language's own syntax. Each case must exit 1, naming its file and line.
  - **By language:**
    - `.go`: a string and a comment;
    - `.sql`: a comment and a string;
    - `.md`;
    - `.tsv`: a cell;
    - `.json`: a value;
    - `.swift`;
    - `.kt`;
    - web code: `.ts`, `.js`, `.svelte`, `.html` and `.css`.
  - **By form:**
    - in camelCase embedded in a longer identifier, and in PascalCase;
    - in snake_case, in SCREAMING_SNAKE_CASE as an environment prefix, in kebab-case, and dotted;
    - joined in lowercase (this proves the joined rows; only the embedded case and B1 prove N3);
    - as a path component of a file with an empty body, and as a submodule entry's path;
    - wrapped across a line break in Markdown;
    - in a UTF-16LE file;
    - after a NUL byte;
    - as a symlink's target.
- [x] **B9.** Load tests for the real files:
  - `TestTheRealListLoads`: the real `ci/boundary-seeds.tsv`, read from disk, loads. It holds a salt and the canary's two rows, and every row's *n* is 1 to 12.
  - `TestTheRealAllowListLoads`: the real allow-list loads.
- [x] **B10.** `TestTheListCarriesNoBareWordOrThemeName` (AC 3, 7; decision 12). It hashes each of the following with the real list's salt, as its normalised seed and as its joined form, and asserts that none is on the list:
  - the eighteen colour values of fact 12's `DESIGN.md` lines, and the four typeface names;
  - "practice", "stage", "method", "mentor", "coach", "course", "archive" and "session";
  - the eight old file names of fact 9;
  - the two practice-fixture identifiers;
  - the kept fragments of fact 8;
  - the neutral names Stories 1.1 and 1.1b chose: `mentor.example/server`, `example.mentor`, `example.mentor.app`, `Mentor`, `MentorTests`, `Theme.Mentor`, `INSTANCE_`, `mentor_test`, `mentor-scaffold`.
  - Names under eight characters are listed anyway, because the rule could change.
- [x] **B11.** `go vet ./...`, `gofmt -l .` and `go test -race -count=1 ./cmd/boundary/` pass. Commit Group B with A4's two files.

### Group C — the client tests and the party-mode folder (AC 1; decisions 7, 11)

- [x] **C1.** Android, `SessionSurfaceContractTest.kt`:
  - Delete `:567-615`: the sanitisation test, its KDoc and the blank line after it.
  - In the comment-stripper test and its KDoc (`:616-654`), replace the prefixed class needle with a neutral needle that is not a seed (for example `needle-x`), in every fixture and assertion. Keep every stripper case.
  - Point the KDoc's two references to the deleted test (`:617`, `:621`) at the banned-element scan below it, which also rests on the stripper.
- [x] **C2.** iOS, `SessionSurfaceContractTests.swift`: delete `:463-491` (the blank line, the doc comment and `sanitised()`). The closing brace at `:492` stays.
- [x] **C3.** `.gitignore`: add `_bmad-output/party-mode/`, with a comment citing decision 11.
- [x] **C4.** Run `git grep -n -i -I -P -f "$SCRATCH/forms.txt"; echo "exit $?"` with a scratch copy of the forms. Expect exit 0 and exactly one hit: `.claude/skills/bmad-agent-analyst/customize.toml:43`. That is form 8, the false hit the gate does not seed.
- [x] **C5.** Run the client tests:
  - Android: `./gradlew --no-daemon testDebugUnitTest --rerun-tasks`, with Android Studio's JDK and `ANDROID_HOME` set.
  - iOS: `xcodebuild test`, as CI runs it.
  - Both pass. Commit Group C.

### Group D — CI and the record of it (AC 1; decision 9)

- [x] **D1.** `.github/workflows/ci.yml`: add a job `boundary`, named "boundary gate".
  - Place it after `android` and before `build-gate`.
  - `runs-on: ubuntu-latest`, `timeout-minutes: 10`.
  - Use the same pinned checkout and setup-go steps the other jobs use, with the default `fetch-depth`.
  - Add one step whose `run: |` block holds two lines: `go build -o "$RUNNER_TEMP/boundary" ./cmd/boundary` and `"$RUNNER_TEMP/boundary" ..`. The default working directory is `server`.
  - Put a comment above the job citing FR-81 and saying what the job proves.
  - Add `boundary` after `android` in the build gate's `needs:`.
- [x] **D2.** `ci/required-checks.tsv`: a row after `android`:
  - job: `boundary`;
  - what: "no seed phrase or identifier of the archived material in any tracked file or path; the gate's self-test fired";
  - cite: "FR-81; SM-7; AD-21".
- [x] **D3.** `server/cmd/requiredchecks/workflow_test.go`:
  - add `checkingLines["boundary"]` holding D1's two lines;
  - add `timeouts["boundary"] = "10"`;
  - leave `:542` unchanged;
  - run `gofmt -w`, because the maps realign.
- [x] **D4.** `requiredchecks_test.go`:
  - `theSeven` becomes `theEight`, with `boundary` last and a comment naming Story 1.8.
  - `sevenRows` becomes `eightRows`.
  - The expected strings at `:128`, `:130`, `:140` and `:194` become "8 of 8" and "7 of 8". The comments at `:36`, `:57` and `:193` say eight.
  - `go test -race -count=1 ./cmd/requiredchecks/` passes.
- [x] **D5.** `README.md`:
  - Add the gate's two commands to the Test block: `go build -o /tmp/boundary ./cmd/boundary` and `/tmp/boundary ..`.
  - Add one line to the CI section: what the gate refuses, and that the supplier generates its list.
  - The header comment of `ci.yml` needs nothing, since it lists no jobs.
- [x] **D6.** Run actionlint on `ci.yml` if it is installed. It was not on this machine on 30 September; if it still is not, say so in the Dev Agent Record. Commit Group D.

### Group E — scans and proofs (AC 1 to 7)

- [x] **E1.** `"$GATE" "$WT"; echo "exit $?"` on the branch tip. Expect exit 0, and a summary showing 0 unallowed hits, 0 allowed and 0 allow-list rows.
- [x] **E2.** The plants check. For each line of the plants file:
  - stage it into a new scratch file in `$WT`;
  - run `"$GATE" "$WT"`;
  - unstage and delete the file.
  - Expect exit 1 for every line except 3, 8, 9 and 13, which exit 0. Under Ruling 2 option B, lines 4 and 10 also exit 0. Record each line number and its exit, never the text.
- [x] **E3.** Every row of the mutation table, (a) and (b), each read through the built binary or the named test.
- [x] **E4.** Run `go run ./cmd/denyscan ..` and the built denyscan's `-history HEAD -exclude "$BASE" ..`. Both pass. The secret scan reads the new list without a hit; its hex digests are covered by `TestDigestsAreNotSecrets` (`denyscan_test.go:928`).
- [x] **E5.** `go run ./cmd/seamcheck .` passes.
- [x] **E6.** The full `go test -race -count=1 ./...` passes, with `INSTANCE_REQUIRE_DB=1` and a scratch database. It includes seamcheck's `TestNoEmergencyNumberLiteralInGoSource` over the canary's hex.
- [x] **E7.** The development pull request's run: every job passes, and the verdict lists `boundary` as PASS.
- [x] **E8.** On GitHub (the owner's repository, its own CI), prove the job can fail:
  - Push a scratch branch `story/1-8-canary-proof` from the development branch, with one extra commit that adds the canary, written whole, to a new Markdown file. This is the one place the canary is written whole. It names nothing, and the commit is never merged.
  - Expect the `boundary` job to fail with exit 1 naming the file, and the `build gate (push)` verdict to list `boundary` as FAILED.
  - Record the run, then delete the branch with `git push origin --delete story/1-8-canary-proof`.

### Group F — the record and the changeset (AC 1 to 7; Ruling 3)

- [x] **F1.** If the owner approved an edit of CHANGESET-boundary-seed-list-2026-09-30:
  - apply it to the archived PRD in one archive commit;
  - run the changeset's checks;
  - mark the changeset APPLIED, with that commit.
  - If the session's classifier refuses the write, ask the owner once.
- [x] **F2.** The Dev Agent Record: the archive commits (A2, F1), the list's row count, every scan with its exit, the plants check, the mutation table's results, the E8 run, and the File List.
- [x] **F3.** `deferred-work.md`:
  - close the items this story closes, and carry the rest (the Owed section says which);
  - change `:11`'s pointer from "→ Story 10.7 and Story 1.8" to Story 10.7, noting that this gate now refuses the old bundle identifier.
- [x] **F4.** `sprint-status.yaml`: `review`. Commit Group F.

### Review Findings

Code review of 30 September 2026, over `1db0bee..9418055` (#119 and #120), by three fresh-context layers: a blind adversarial read, an edge-case walk and an acceptance audit. The audit found no acceptance criterion violated and nothing barred in the tree. Eight findings were dismissed: five as disclosed or as specified, one folded into the first decision, and two that were already recorded.

- [x] [Review][Decision] The gate misses a seed joined to other letters — N3 splits only on case, so a joined seed inside a longer lowercase token (a prefix or suffix, a plural, a trailing digit) is one token that equals no row. A seed of three or more tokens (55 of the 92) also passes when the tree joins only some of its words. The removed client tests matched by substring and caught the first shape. Neither is in the recorded residuals, and decision 7's recorded loss names only the two-letter prefix. [server/cmd/boundary/normalise.go:120]
- [x] [Review][Decision] Nothing guards the list against shrinking — a list regenerated from one line passes the gate, because the self-test proves only the canary's rows and the summary prints no seed count. The generator removes seeds with exit 0 and no flag. Ruling 3 option A endorsed a report of removals, not a refusal; whether to go further is the owner's. [server/cmd/boundary/main.go:200; server/cmd/boundary/generate.go:148]
- [x] [Review][Patch] `-new-salt` hides a removal: the report gives no added or removed count [server/cmd/boundary/generate.go:147]
- [x] [Review][Patch] An indented comment line becomes a seed, and ignored comment lines are not counted [server/cmd/boundary/generate.go:92]
- [x] [Review][Patch] A cleartext file with CR-only line endings or in UTF-16 is misread into wrong seeds [server/cmd/boundary/generate.go:87]
- [x] [Review][Patch] A blob that starts with FF FE or FE FF is read only as UTF-16, so plain text after those bytes is never seen [server/cmd/boundary/normalise.go:45]
- [x] [Review][Patch] `git cat-file`'s stderr bypasses the gate's own writer, and a dead `if ok` sits beside the allow-list refusal [server/cmd/boundary/main.go:346; server/cmd/boundary/main.go:154]
- [x] [Review][Patch] Allowing a path hit makes the allow-list's own row a hit, and the header does not say a second row is needed [ci/boundary-allow.tsv:3]
- [x] [Review][Patch] A tracked path holding a newline or a tab prints a hit line that names no file [server/cmd/boundary/main.go:245]
- [x] [Review][Patch] Residuals not recorded or pinned: a seed inside a compressed container, invisible and combining characters, a UTF-32 file, and a one-token seed written in camelCase [server/cmd/boundary/normalise.go:19]
- [x] [Review][Patch] The job's comment says a broken list cannot pass; the self-test proves the canary's rows only [.github/workflows/ci.yml:311]
- [x] [Review][Patch] `deferred-work.md` does not carry the Owed item on update pull requests [_bmad-output/implementation-artifacts/deferred-work.md:98]
- [x] [Review][Defer] The scan holds each blob and all its tokens in memory: a 27 MB blob took 14.5 s and about 1 GB [server/cmd/boundary/main.go:176] — deferred; the tree's largest blob is 1.2 MB, and the run fails closed
- [x] [Review][Defer] A seed row with the wrong token count never matches and nothing detects it [server/cmd/boundary/list.go:68] — deferred; only a hand edit can make one, and the header bars hand edits

**How each was resolved (30 September 2026).**

- **Decision 1: substring match.** The owner chose to match a one-token row inside a longer token, and to record partial joins of seeds of three or more tokens as a residual. The list gained a `runes` row: the distinct rune lengths of its one-token rows. The gate hashes every part of those lengths inside a longer token. The scan refuses a list with no `runes` row, and the self-test has a fifth sample that only the substring pass can hit. A hit prints the part and the token it sits in. On the tree it adds no hit and about one second.
- **Decision 2: flag and count.** The owner chose both. The generator exits 2, writing nothing, when a row of the list it replaces would go, unless run with `-remove`. It compares under the old list's salt, so a new salt reports and refuses the same way. The gate's summary line gained `<n> seed rows`.
- **Patches.** A blob that starts with a UTF-16 mark is read both ways. The generator decodes its file as a blob is decoded, ends a line at a lone CR, trims a line before the comment check, and counts comment lines. `git cat-file`'s stderr is collected and printed through the gate's writer when git exits. The `if ok` guard stays, with a comment: it is the empty-list default mutation row 18 needs. A path with a control character is quoted. The allow-list's header says a path hit needs a second row. The residuals list in `normalise.go` grew, and each new one is pinned. The job's comment no longer overstates the self-test. The Owed item on update pull requests is carried.
- **A fault the review's own patch made, caught before the commit.** Handing git the caller's writer let git's copier goroutine truncate the gate's output when both streams shared one buffer. Every run test went red. git's stderr now goes to a buffer of its own.
- **A stray binary.** A `go build` with no `-o` left `server/boundary`, and a staged copy of it turned the gate red on its embedded build paths. It was removed before the commit.

**The mutation table, re-run against the patched gate.** Every row reads as before, with these changes and additions:

| # | (a) | (b) |
|---|---|---|
| 9 | exit 1; N3 alone: exit 2, self-test failed | N3 and the self-test's exit neutered: still exit 1, because the substring pass catches the unsplit token. With the substring pass neutered too: exit 0 |
| 22 | exit 2, line 2 refused | the length check alone neutered: still exit 2, from the runes guard. With that neutered too: exit 0, the row written |
| 28 (new) a one-token row inside a longer token | exit 1, a new staged Kotlin file; the substring pass alone neutered: exit 2, self-test failed | the substring pass and the self-test's exit: exit 0 |
| 29 (new) plain text after a UTF-16 mark | exit 1 | the second reading: exit 0 |
| 30 (new) the generator refuses a removal | exit 2, "1 rows … would be removed", the list unchanged; the same with `-new-salt` | the refusal: exit 0, "0 digests added, 1 removed" |
| 31 (new) a list with no runes row | exit 2, "no runes row" | the refusal alone: exit 2, self-test failed; with the self-test's exit too: exit 0 |

Rows 20, 21 and 23 now restore the list with `-remove`; `git diff --exit-code ci/boundary-seeds.tsv` exited 0 after each.

**After the patches:** the gate on the tree exits 0 with `1163 files, 0 unallowed hits, 0 allowed, 0 allow-list rows, 174 seed rows, self-test passed`. No seed row changed: the regenerated list differs only in its header and the `runes` row. The plants check reads as at E2. `go vet`, `gofmt -l`, the full `go test -race -count=1 ./...` on a scratch database (12 packages, 0 skips), seamcheck and denyscan (tip and history) pass. The archive's README says removal needs `-remove` (archive commit recorded in the Change Log).

### Review Findings — second review, of the first review's patches

Code review of 30 September 2026, over `0397a0d..24e563b` (#121's patches), by three fresh-context layers: a blind adversarial read, an edge-case walk with experiments on a scratch copy and made-up seeds, and an acceptance audit. The audit found no acceptance criterion, ruling or project rule broken. Nine findings were dismissed: three as already ruled at the first review (no floor on seed rows in the gate, the kept `if ok`, the `runes` row's lengths being public), one as covered by the removal report and the seed count (`-remove` takes no number), two checked against the code and found false (a marked blob counted twice; the unpadded big-endian plant), and three as speculative or by design.

- [x] [Review][Decision] An affix on a seed of two or more tokens passes when the seed is written spaced, snake, kebab or camelCase — the substring pass looks inside one token for one-token rows, so a plural or a suffix on the last word, or a prefix on the first, makes a window that equals no row. Only the all-lowercase joined spelling is caught. Reproduced. The removed client tests caught the spaced shape by substring. It is not in the recorded residuals, and no test pins it. [server/cmd/boundary/normalise.go:238]
- [x] [Review][Patch] A `runes` row trimmed by hand passes the self-test and turns the substring pass off for every other length; the summary line does not change. The summary should print the number of lengths, held by review like the seed count [server/cmd/boundary/list.go:75; server/cmd/boundary/main.go:211]
- [x] [Review][Patch] A cleartext file in UTF-16 without a mark, or with invalid UTF-8, is written as wrong seeds with exit 0. The generator should refuse a NUL or an invalid byte [server/cmd/boundary/generate.go:97]
- [x] [Review][Patch] The git-stderr patch has no test that fails without it: a missing object is reported on stdout, so the test passes with the old code [server/cmd/boundary/main_test.go]
- [x] [Review][Patch] git's stderr prints after the summary line, because `close` is deferred; the README says the summary is the last line [server/cmd/boundary/main.go:138]
- [x] [Review][Patch] The absence test checks exact rows only; after Decision 1 a name also trips the gate when a one-token row sits inside it [server/cmd/boundary/real_test.go]
- [x] [Review][Patch] The README says the generator will not write a list that drops a row without `-remove`; with the list file deleted it does, and says only "no earlier list" [README.md:38; server/cmd/boundary/generate.go:63]
- [x] [Review][Patch] `printable` quotes control characters only: a line or paragraph separator, a direction override or an invalid byte prints raw, and the "is unmerged" refusal prints the raw path [server/cmd/boundary/main.go:269; server/cmd/boundary/main.go:354]
- [x] [Review][Patch] A substring hit prints the whole containing token, however long; and the deferred item's 14.5 s predates the substring pass (one 4 MB token: 26.3 s) [server/cmd/boundary/main.go:257; _bmad-output/implementation-artifacts/deferred-work.md:114]
- [x] [Review][Patch] The `runes` row accepts `+8` and `08`, which the generator never writes [server/cmd/boundary/list.go:81]
- [x] [Review][Patch] The UTF-32 residual is pinned for one of its three shapes [server/cmd/boundary/normalise_test.go:151]
- [x] [Review][Patch] The residual "an invisible character between words" is false: a soft hyphen or a zero-width space between the words of a spaced seed is a separator, and the seed matches. Nothing pins either direction [server/cmd/boundary/normalise.go:25]
- [x] [Review][Patch] Mutation row 19's recorded result names line 22 of the list; the header grew, and seed rows now start at line 24 [this file, the mutation table]
- [x] [Review][Patch] The `-remove` note does not fit row 23, where the neutered regeneration is the step that drops rows; the table's instructions still show no flag [this file, the mutation table]
- [x] [Review][Patch] The 256-rune upper bound on a one-token row is in the code and in no record; N5 and the generator's refusals name no upper bound [server/cmd/boundary/list.go; server/cmd/boundary/generate.go:182]
- [x] [Review][Patch] The story's normative sections still state the old behaviour (the summary and hit formats, "four ways", the list's layout, the usage, N1, the residuals) with no pointer to the review that changed them [this file]
- [x] [Review][Patch] `sprint-status.yaml` says "all 27 mutation rows"; the table has 31 [_bmad-output/implementation-artifacts/sprint-status.yaml]

**How each was resolved (30 September 2026).**

- **The decision: match at token boundaries.** The owner chose to match, not to record. A one-token row is now also a hit as the first letters of two or more tokens run together from a token's start, at each length on the `runes` row. So a seed with a plural, a suffix or a digit after its last word is a hit spaced, in snake, kebab, camelCase or capitals. The same pass closes four residuals the first review recorded: a seed with only some of its words joined, a one-token seed in camelCase, an invisible character inside a word, and a plain-ASCII seed in UTF-16 without a mark or in UTF-32. A seed written as listed is still one hit, by its own row. A hit prints the part and the tokens it runs across. The self-test has a sixth sample that only this pass can hit.
- **What still escapes it, recorded in `normalise.go` and pinned:** letters added anywhere but after the last word (a prefix on the first word, a plural on a middle word), unless the whole seed is one lowercase token; a seed with a letter outside ASCII in UTF-16 without a mark or in UTF-32; and the escapes, look-alikes and containers recorded before.
- **What it costs.** On the tree it adds no hit. The scan of the tree took 4.6 s before and 12.8 s after, on this machine: up to 28 more hashes per token.
- **The `runes` row.** The summary line gained `<n> one-token lengths`, held by review beside the seed count. It shows a trimmed row; it does not show a swapped one. The loader refuses a number the generator would not write (`+8`, `08`).
- **The generator** refuses a cleartext file that holds a NUL or an invalid byte, by line number, and writes nothing.
- **git's stderr.** The old test is renamed for what it proves. Two new tests fail without the patch: a loose object that does not inflate, and a wrapper that writes a line before it runs git. On a run that completes, git's lines now print above the summary.
- **Printing.** A path is quoted when it holds anything but printable runes and plain spaces, on hit lines, the unmerged refusal and the allow-list's untracked-path line. The tokens around a part are cut to 80 runes. A row that both readings of a marked blob hit is reported once.
- **The absence test** also scans each name as the gate does: alone, with a plural, inside a longer token, and all names in one line, with a control.
- **The README** says the list file the generator replaces. With that file deleted there is no list to compare against; the generator says "no earlier list", and that route stays open for a first generation.
- **The 256-rune bound.** A one-token row is 8 to 256 runes. The generator refuses a longer one and the loader refuses a longer length, so a hand-made `runes` row cannot cost a scan without end. N5 names no upper bound; this is the code's, recorded here.
- **The record.** The note at the head of "The gate, as this story builds it" lists what the two reviews changed. The mutation table's rows 20, 21 and 23 are corrected below. `sprint-status.yaml` and `deferred-work.md` follow.

**The mutation table, re-run against the patched gate.** Every plant here is the canary, in a scratch repository holding a copy of the list; no cleartext was read.

| # | (a) | (b) |
|---|---|---|
| 9 | exit 1; N3 alone: exit 2, self-test failed | as the first review recorded: N3 and the self-test's exit: still exit 1; with the substring pass too: exit 0. The pass across tokens does not change it |
| 19 | exit 2, `ci/boundary-seeds.tsv:25`, not sorted (the first two seed rows swapped; seed rows now start at line 24, not 22) | not re-run |
| 28 | exit 1; the substring pass alone: exit 2, self-test failed | the substring pass and the self-test's exit: exit 0. The pass across tokens does not change it |
| 32 (new) a plural on a spaced seed's last word | exit 1; the pass across tokens alone neutered: exit 2, self-test failed | the pass and the self-test's exit: exit 0 |
| 33 (new) a cleartext file in UTF-16 without a mark | exit 2, "line 1 holds a NUL or an invalid byte", nothing written | the refusal: exit 0, six wrong rows written |
| 34 (new) a `runes` row starting `+8` | exit 2, "not ascending numbers" | the check: exit 0 |

Rows 20, 21 and 23, corrected. In rows 20 and 21 the regeneration adds a row, and the restore drops it, so the restore needs `-remove`. In row 23 it is the neutered regeneration that drops the joined rows, so that step needs `-remove`, and the restore only adds. Shown with made-up seeds in a scratch root: the neutered generator exits 2 with "2 rows … would be removed" without the flag, exits 0 with it, and the restore exits 0 without it.

Each new test was also run against its guard neutered, in a scratch copy of the package with the list beside it, and each went red: git's stderr given `os.Stderr`, the early `close`, the one-report rule, `printable`, the cut, the unmerged line's quoting, the generator's refusal, the loader's check, and the pass across tokens. The unmodified copy passed.

**After the patches:** the gate on the tree exits 0 with `1163 files, 0 unallowed hits, 0 allowed, 0 allow-list rows, 174 seed rows, 28 one-token lengths, self-test passed`. `ci/boundary-seeds.tsv` and `ci/boundary-allow.tsv` did not change. The remaining checks are in the Change Log.

## Guards made to fail on purpose — the mutation table

Each row runs twice:
- **(a)** the product is mutated, and the guard must catch it;
- **(b)** the guard is neutered, with the mutation kept, and the run must go green.

A row whose (b) cannot go green proves nothing.

**How to run the rows.**
- Plants in real files are staged, scanned, unstaged and restored, never committed.
- A plant is either a line of the plants file or a cleartext seed from A1, chosen so that the line normalises to a seed. Each row says which.
- Neuterings are `if false && (…)` around a condition, or `if false {}` around a statement or loop. Never delete code (1-3:539; 1-5:584-595).
- The package must still build. A neutering that does not compile reads red falsely (1-5:578).
- Read every result through the built binary, never `go run`.

**Two guards on the normaliser.** The self-test runs the same normaliser and matcher as the tree scan. So neutering N3 or N4 alone makes the run exit 2 ("self-test failed"). That exit is recorded: it is the self-test catching the mutation, a second guard. Those rows' (b) neuters the step and the self-test's exit together.

| # | Guard | (a) Mutation | Expected red | (b) Neutering |
|---|---|---|---|---|
| 1 | the scan (Go) | a brand plant in a comment in `server/core/prompt.go`, staged | exit 1 naming `prompt.go` | the tree scan's reporting of a hit |
| 2 | the scan (SQL) | the same in a comment in `server/storage/schema/sql/0001_schema_applied.sql`, staged only, restored at once (migrations are immutable) | exit 1 naming the file | as row 1 |
| 3 | the scan (Markdown) | a method-text seed in `README.md` | exit 1 | as row 1 |
| 4 | the scan (TSV) | an old-identifier seed in a cell of `ci/permitted-denials.tsv` | exit 1 | as row 1 |
| 5 | the scan (JSON) | a seed as a value in `.claude/skills/bmad-prfaq/bmad-manifest.json` | exit 1 | as row 1 |
| 6 | the scan (Swift) | the working name in camelCase, from a plants line, in `ios/Mentor/Session/SessionView.swift` | exit 1 | as row 1 |
| 7 | the scan (Kotlin) | the owner's full name, from a plants line, in a comment in `android/…/session/SessionController.kt` | exit 1 | as row 1 (under Ruling 2 option B, use the brand plant instead) |
| 8 | the scan (web) | a new file `web/plant.ts`, staged, holding the old module path as a string | exit 1 | as row 1 |
| 9 | N3 | a type `struct <the working name in PascalCase>View {}` in `ios/Mentor/Session/SessionView.swift` | exit 1 | the N3 split with the self-test's exit (N3 alone: exit 2) |
| 10 | N4 | the working name as an environment prefix in SCREAMING_SNAKE_CASE, in a `ci.yml` comment | exit 1 | the lowercasing with the self-test's exit (N4 alone: exit 2) |
| 11 | the path scan | a new empty file named with the working name in kebab-case, staged | exit 1, "(path)" | the path scan |
| 12 | N6 across lines | a two-token seed wrapped across two lines of `README.md` | exit 1 at the first line | none: windows run over the whole token slice, so there is no condition to neuter; B1's golden case is the second proof |
| 13 | N1 (UTF-16) | a staged UTF-16LE file with a BOM, holding a seed | exit 1 | the BOM branch |
| 14 | N1 (NUL) | a seed after the NUL on `ClientSource.kt:89`'s line | exit 1 | none: there is no binary skip to neuter; the row proves its absence |
| 15 | the self-test | in a scratch repository, a list with the canary's rows removed | exit 2, "self-test failed" | the self-test's exit |
| 16 | the allow-list (stale) | in a scratch repository, a row for a tracked path with no hit | exit 2 | the stale-row check |
| 17 | the allow-list (digest) | a row whose digest is not on the list | exit 2 | the digest check and the stale-row check together (the row is stale too) |
| 18 | the allow-list (in the index) | `git rm --cached ci/boundary-allow.tsv`; restore with `git add ci/boundary-allow.tsv` | exit 2 | the not-in-the-index refusal; the loader then reads an empty list |
| 19 | the list loader | a seed row out of order, in a scratch copy staged in a scratch repository | exit 2 naming the line | the order check |
| 20 | B10 | add "practice" to a scratch copy of the cleartext, regenerate into `$WT` without `-new-salt`; restore with `-remove` | `TestTheListCarriesNoBareWordOrThemeName` red | its assertion |
| 21 | B10 | the same with the typeface name "Fraunces" | the same test red | its assertion |
| 22 | the generator | a cleartext line of one seven-rune token, generated into a scratch ROOT holding a copy of the list | exit 2 naming the line number | the length check; the row is then written |
| 23 | joined forms | a multi-token method seed, joined in lowercase, as a Kotlin identifier | exit 1 | the generator's joined-form writing. With the neutered binary, regenerate into `$WT` without `-new-salt` and with `-remove` (it drops the joined rows), `git add ci/boundary-seeds.tsv` and scan (exit 0). Then `git restore --staged ci/boundary-seeds.tsv` and regenerate with `$GATE`. |
| 24 | the scan (AC 2) | the old bundle identifier in `android/app/build.gradle.kts` | exit 1 | as row 1 |
| 25 | the scan (AC 2) | a new staged file with an empty body, under a directory named with the old namespace's path form | exit 1, "(path)" | the path scan |
| 26 | the shape test | drop `boundary` from the build gate's `needs:` | `TestEveryJobIsARequiredCheck` red | none: Story 1.6 proved it |
| 27 | the verdict | `NEEDS_JSON` with `boundary` failed | `requiredchecks` prints `FAILED boundary`, "7 of 8", exit 1 | none: Story 1.6 proved it |

After rows 20, 21 and 23, regenerate the real list from `$SCRATCH/seeds.txt` without `-new-salt`, and check `git diff --exit-code ci/boundary-seeds.tsv`. The generator keeps the salt and the archive commit, so the header does not change either.

## Dev Notes

### Governing documents, read at these versions

- **epics.md at db9f1d4:**
  - Story 1.8 (`:537-553`);
  - the working-name ruling (`:31`);
  - FR-81's line (`:147`);
  - Epic 1's order (`:397`);
  - Story 2.9 (`:698-716`);
  - Story 3.2 (`:740-756`);
  - Story 12.5 (`:2035-2048`);
  - Story 12.7 (`:2072-2084`).
- **The PRD (archive):**
  - FR-1 (`:145-153`, the licence carve-out at `:149`);
  - FR-4 (`:179-181`) and the §4.1 note (`:183`);
  - §4.15 (`:689-691`) and FR-81 (`:693-695`);
  - FR-87 (`:718-720`), FR-90 (`:729-731`) and FR-91 (`:735-737`);
  - D-12 (`:997-1009`) and D-15 (`:1025-1029`), with its rejected option at `addendum.md:115-117`;
  - the licence (`:1051`) and G-4 (`:1076`);
  - SM-7 and SM-8 (`:1167-1168`) and Appendix B (`:1272`).
- **The rulings (archive):**
  - RULINGS-rebaseline-scope-2026-09-24 §3 (`:82-84`) and 5.7 (`:178-187`);
  - REPORT-rebaseline-scope-2026-09-24 §2 surprise 6 (`:117`);
  - RULINGS-pivot-2026-09-26 items 2 and 11.
- **The spine:**
  - AD-21 (`:214-218`);
  - the conventions (`:262-278`), including "Planted self-tests: Every gate and check ships a planted violation that must turn it red";
  - the Structural Seed's `cmd/{seamcheck,denyscan,schemagate,…}/` (`:361`).
  - The spine does not specify the gate. Its review left the seed list to this story (reconcile-prd.md:191, archive).
- **CCR-59:** `docs/companion-chatbot-requirements.yaml:602-611`.
- **CHANGESET-default-theme-2026-09-27** (archive), C2.

### What this story is, and is not

- **It is:**
  - one command, two list files and one CI job;
  - removing the client needle scans the gate replaces;
  - ignoring one tooling folder;
  - proposing one changeset (Ruling 3).
- **It does not** rewrite history, rename the repository or publish anything (Ruling 1).
- **It does not** remove the legal tags (1.7 Ruling 3), and does not refuse them (decision 14).
- **It does not** build update pull requests, an operator's own seeds, the draft-time seed refusal, or the conformance report's row for the gate (Owed).

### Traps

1. **This file, the gate's source and its tests are scanned by the gate.**
   - Write no seed in any of them, and never the canary.
   - A test that needs a seed decodes the canary constant.
   - A comment that needs to name the archived material says "the archived material".
2. **The index, not the working tree.** This covers the list files too.
   - Plants and a regenerated list must be staged to be seen.
   - Restore a plant with `git restore --staged <f> && git restore <f>`. For a new file, use `git rm --cached` and delete it.
   - An unstaged plant reads green by design (B7).
3. **`go run` turns exit 2 into 1.** Build the binary.
4. **The count is pinned in `requiredchecks_test.go`** (fact 18, D4). `gofmt -w` realigns the maps D3 extends.
5. **`-new-salt` changes every row.** A3 uses it once. Every later run keeps the salt, or the diff hides what changed.
6. **The literal paths on this machine name the owner and the old working name** (1-7 Trap 1).
   - A literal path written into a tracked file would be a hit.
   - The gate prints paths relative to ROOT for this reason.
7. **The build never reads the archive.**
   - The generator reads a path the supplier passes by hand.
   - No test, CI step or `go:embed` reads `$ARCH`.
8. **`EXPERIENCE.md` must not change** (1-7 Trap 3). Android pins five of its lines.
9. **C2's range ends at `:491`.** `:492` closes the struct.
10. **Joined forms are seeds.**
    - A plant that only N3 can catch must embed the name inside a longer identifier (row 9; B8's embedded case).
    - Otherwise the unsplit identifier is itself a joined seed.

### Testing standards

- **No cached greens.** Run Go with `-count=1` and Gradle with `--rerun-tasks`. A cached green is not a run.
- **Exits.** Read every exit from a built binary, with `; echo "exit $?"`.
- **The mutation table.** Every row runs both (a) and (b), or says why it has no (b).
- **No test runs the gate over the real tree.**
  - The `boundary` job is that run.
  - A race-built gate over the tree would add about 42 s to the `test` job (fact 14).
  - B9 and B10 read the real list files only, from disk.

### Previous story intelligence

- **Story 1.5 (denyscan):**
  - exit codes 0, 1 and 2;
  - lists loaded fail-closed, naming `file:line`;
  - `git ls-files` for tracked files;
  - no matched value printed for secrets;
  - test values built from fragments at run time;
  - plants in temp git trees.
- **Story 1.6:**
  - the required-checks file, the verdict and the shape test;
  - one commit for job, row and `needs:` (1-6:750);
  - actionlint by hand.
- **Story 1.7:**
  - the forms and plants files as this list's start (1-7 decision 3);
  - F1's result (fact 1);
  - its own first draft tripped denyscan. A story file that names the forms trips this gate.

### Git intelligence

- **Recent:** #117 (Story 1.7's development), #116 (its create-story), then #98, #115 and #114.
- **Create-story pull requests** are titled "Story 1.x ready-for-dev: …". They carry the story file, `sprint-status.yaml` and any changeset.
- **Development pull requests** are titled "Story 1.x: …". They have one commit per group, are squash-merged, and come from `story/1-x-<slug>`.

### Project Structure Notes

- **New:**
  - `server/cmd/boundary/` (four source files and their tests);
  - `ci/boundary-seeds.tsv` and `ci/boundary-allow.tsv`;
  - `docs/decisions/CHANGESET-boundary-seed-list-2026-09-30.md`, from this story's creation;
  - in the archive: `SEEDS-story-1-8.txt` and a README section.
- **Modified:**
  - `.github/workflows/ci.yml`, `.gitignore` and `ci/required-checks.tsv`;
  - `server/cmd/requiredchecks/workflow_test.go` and `server/cmd/requiredchecks/requiredchecks_test.go`;
  - `README.md`;
  - `SessionSurfaceContractTest.kt` and `SessionSurfaceContractTests.swift`;
  - `deferred-work.md`, `sprint-status.yaml` and this file;
  - in the archive: the PRD, if F1 applies an edit.
- **Placement.** The spine's Structural Seed lists gate commands under `server/cmd/` (`:361`), so `boundary` sits there beside `denyscan`.

### References

- **Requirements:**
  - FR-81: prd:693-695.
  - SM-7: prd:1167.
  - D-12(8): prd:1008.
  - CCR-59: `docs/companion-chatbot-requirements.yaml:602-611`.
- **Owed to this story:**
  - 1-1:267-270; 1-1b:503; 1-2:593-597; 1-3:641; 1-4:714-725; 1-6:750; 1-7:700-705.
  - 1-5:768: "It scans `docs/` and `_bmad-output/`, which denyscan's dependency scan skips". It is met by reading the index.
  - `deferred-work.md:11`, `:26`, `:37`, `:54`, `:84` and `:93`.

## Owed to later stories

- **Story 2.9:**
  - **Publication.** The publication route and the host account, under Ruling 1.
  - **Push ranges.** The gate reads each push's range, as denyscan's history scan does. Once the template is public, every pull request's branch commits sit in public `refs/pull/*` whatever the route (decision 10).
  - **Legal tags.** They are due by then (1.7 Ruling 3), and so is any refusal of them (decision 14).
  - **Under Ruling 1 option A,** Story 2.9's create-story brings an epics changeset for the move.
- **Story 3.2.** The checked write path refuses a draft that holds a seed, by hashing its windows with the public list, as it refuses key-shaped text (1.6 Ruling 3). Under D-7, console content is committed to the operator's repository and the gate runs in their CI. An operator's persona copy that uses a seed would turn their build red, and a console user cannot write an allow-list row (fact 5).
- **Story 10.7:**
  - Seed the signing team identifier when it leaves the tree (1-1:270).
  - The check that the project keeps `$(MENTOR_BUNDLE_IDENTIFIER)` stays with Story 10.7 (`deferred-work.md:11`). This gate now refuses the old bundle identifier's return.
- **Story 12.5.** Its meta-test finds the gate's planted self-tests in B7, B8 and the runtime self-test.
- **Story 12.6.** The report shows the gate's allow-list row count from its summary line, so a non-empty allow-list on the scaffold is seen. Until then, review holds AC 4 (decision 6), and this is carried in `deferred-work.md`.
- **Whichever story writes the supplier's licence (G-1).** Under Ruling 2 option A, if the licence names the owner, that story removes the owner's name seeds (under Ruling 3's rule), or the licence names the supplier's entity instead (FR-1, prd:149).
- **Update pull requests** (out of this milestone, prd:1050). A new list version reaches a fork as a change to `ci/boundary-seeds.tsv`, like any other file. An operator's own seeds are out of scope.
- **Closed by this story.** F3 records these in `deferred-work.md`:
  - Story 1.2's seed item (`:26`). The fixture identifiers are not seeded (fact 7).
  - Story 1.3's item (`:37`).
  - Story 1.4's needles, candidates and configuration line (`:54`), but not the history, which Ruling 1 takes.
  - Story 1.7's items (`:84`): the list's start; the analyst skill's false hit, which is not seeded (fact 4); and the legal-tag question (decision 14).
  - The party-mode folder (`:93`; decision 11).
  - Story 1.6's workflow-comment item (1-6:750), carried with decision 14.

## Owner rulings taken at the read — 30 September 2026

- **Ruling 1: option A.** At Story 2.9, development moves once to a new repository, under an account or organisation whose name carries neither the handle nor any form. Its first commit is the green tip at that moment. This repository stays private and is never published. Story 2.9's create-story brings the epics changeset for the move, and the D-15 changeset if its sentence is read as meaning this repository.
- **Ruling 2: option A.** The owner's own name forms are seeds: C6, C7, C19, C131 and C130. When the supplier's licence is written (G-1), it names the supplier's entity, or that story removes these seeds under Ruling 3's rule.
- **Ruling 3: option A.** CHANGESET-boundary-seed-list-2026-09-30 Edit 1 is approved. Removing a seed needs the owner's approval, and adding one does not. This is the owner's approval under FR-91. Task F1 applies Edit 1 to the archived PRD. The list's header carries option A's sentence (B5).
- **The fourteen decisions are endorsed as recorded.** None was pulled out.
- **Step (c): the seed table is used as it stands.** No row is pulled in or out, so A1 extracts 97 lines, and E2 expects every plants line to hit except 3, 8, 9 and 13.

Rejected:
- Ruling 1 options B, C and D;
- Ruling 2 option B;
- Ruling 3 options B (Edit 2) and C.

## For the owner's read — three rulings, fourteen decisions, one step of your own

*Retained as put. Every item was taken above.*

### (a) The rulings, one at a time

**Ruling 1: how the template reaches the public, given its history** (fact 21).

Story 1.4 decision 15 put this here, to be settled before Story 2.9 publishes. D-15 decided that the planning record moves, and that "The repository is the template itself" (prd:1027). It said nothing about history. The gate reads the tree; the history is a separate question.

- **Option A (recommended): a one-time move at Story 2.9.** Development moves to a new repository, under an account or organisation whose name carries neither the handle nor any form. Its first commit is the tip at that moment, with the gate green. This repository stays private and is never published.
  - **How this sits with D-15.** Option A carries out D-15 in a new repository.
    - D-15 rejected "a clean template export built from a development repository" (prd:1029), whose named costs were "one more build step and a second repository" (addendum.md:116).
    - Option A takes on one of those costs (a second, frozen, private repository) but not the other: there is no standing export step. After the move, one repository is both the development repository and the template.
    - If you read D-15's sentence as meaning *this* repository, D-15 needs a changeset (FR-91).
  - **For it:**
    - The public repository then holds no archived material, handle or working name in any commit or ref. GitHub keeps 120 `refs/pull/*` here, and a force-push cannot remove them.
    - No purge is needed.
    - The voice sample whose licence bars redistribution never ships.
    - Nothing here is rewritten, so every commit the record and the archive's manifests cite still resolves.
  - **Cost:**
    - You create the organisation or account.
    - The new repository starts without history.
    - Story files that cite pull request numbers or commits point into this private repository.
    - Branch protection and settings are recreated.
    - Story 2.9's acceptance text holds none of this, so its create-story brings an epics changeset.
- **Option B: rewrite this repository's history in place.** Filter out every seed, force-push, rename the repository, move it to an account without the handle, and ask GitHub Support to purge the pull request refs and cached views.
  - **For it:** one repository throughout.
  - **Cost:**
    - Branch protection is lifted for the push.
    - Every commit the record and the archive's manifests cite is orphaned.
    - The `refs/pull/*` purge depends on GitHub Support.
    - A missed form survives in any existing clone.
- **Option C: publish this repository as it is,** under an account without the handle. The gate governs the tip only.
  - **Cost:**
    - Every clone carries the archived material, the owner's name and the working name in its history.
    - The voice sample's licence bars its redistribution.
    - Whether history falls inside CCR-59's "repository scan" pass is a legal reading. Under this option it goes to counsel on G-4, and publication waits on the answer.
- **Option D: defer the question to Story 2.9's read,** with these facts carried.

**Ruling 2: whether the owner's own name forms are seeds** (facts 4, 13).

The seed table seeds the owner's full name and its joined form (C6, C7), the handle in both casings (C19, C131), and the configuration line a BMAD reinstall writes with the first name (C130). Two things in the record pull against each other:
- FR-1's consequence: "A scan for the owner's name outside the licence returns nothing" (prd:149). That expects the owner's name in a licence that does not exist yet (prd:1051). FR-81's allow-list is empty on the scaffold, so a seeded name turns the gate red the day such a licence lands.
- The salt is public (fact 13). Anyone who suspects the connection can confirm the owner's name is on the list.

- **Option A (recommended): seed them.**
  - **For it:** the gate is the only standing guard for FR-1's owner-name clause. It also catches the BMAD reinstall, and any file that writes this repository's current address.
  - **Cost:**
    - The owner's name is confirmable from the list.
    - When the licence is written (G-1), either it names the supplier's entity rather than the person, or that story removes these seeds under Ruling 3's rule (Owed).
- **Option B: leave them out.** C6, C7, C19, C131 and C130 are excluded.
  - **For it:**
    - The list reveals nothing about the owner.
    - The licence's carve-out needs nothing.
  - **Cost:**
    - FR-1's owner-name clause rests on review and one-off scans.
    - A reinstall's first name, and the handle in a copied address, pass the gate.

**Ruling 3: who approves a change to the seed list** (CHANGESET-boundary-seed-list-2026-09-30).

When a pull request removes a seed, the diff shows only a digest, so a reviewer can see that a seed went but not which one. FR-87 has the forbidden-dependency list's rule: "Any row removed from the current list needs the owner's approval, as the file itself requires" (prd:719). FR-91's "That includes the forbidden-dependency list, the rulings files, and the … documents' bindings" (prd:736) reads as illustrative, so the seed list may already be governing. The record does not say.

- **Option A (recommended): removal needs your approval; addition does not.**
  - Edit 1 adds FR-87's rule to FR-81: "Any seed removed from the list needs the owner's approval, as the list itself states; a seed is added without it."
  - The list's header says the same.
  - The generator reports how many digests a regeneration added and removed.
  - **For it:** it matches FR-87, and it lets a new seed land in one step.
  - **Cost:** every removal is a changeset.
- **Option B: every change needs your approval.** Edit 2 names the seed list in FR-91.
  - **Cost:** every change is a changeset: a new seed, a new salt, a removal.
- **Option C: neither.** The header and the generator's report make a removal visible, and review decides.
  - **Cost:** a removal can merge without your word.

### (b) Engineering decisions to endorse as one batch

1. **Normalisation N1 to N6, as specified.**
   - Tokens split at camelCase boundaries and lowercased, with no Unicode folding beyond that (fact 15).
   - Windows run across lines, and paths are scanned separately.
   - Every seed has at least eight runes (fact 6).
   - The residuals are recorded, and pinned by B1.
2. **HMAC-SHA256, with a 32-byte salt kept in the list.**
   - A secret salt is impossible (fact 13), and a slow hash cannot scan 2.15 million tokens' windows (fact 14).
   - **Residual, recorded at full strength:** anyone who holds a candidate phrase can confirm whether it is on the list. That covers about half the seeds, the ones drawn from the archived business's public text. The record already accepts this: FR-81's own sentence names the hashed list as how the gate carries no material, and D-12(8) endorsed it as the smallest thing that satisfies CCR-59.
   - The owner's own name forms are Ruling 2.
3. **The gate reads the index.**
   - It scans every tracked path and every blob, binary or not.
   - UTF-16 is decoded, symlink targets are scanned as text, and submodules are scanned by path only (facts 16, 17).
   - It reads both list files from the index too.
   - Locally, a change must be staged to be seen.
4. **The seed rules and the proposed table,** as "The seed list" states.
   - The table: 97 seed rows, 92 distinct seeds, 80 generated joined forms, and 34 exclusions with reasons.
   - The cleartext lives only in the archive.
   - The working name's two-word phrase is seeded (epics:31). An operator whose own copy uses those two words will see their build go red at publish, and needs an allow-list row. The draft-time refusal that warns them first is owed to Story 3.2.
5. **A strict runtime self-test on every run,** with a canary of invented words held as hex.
   - Each of its four samples must hit its own digest, so the self-test sees a broken N2, N3, N4 or N6 as well as a missing list.
   - It is not a one-test check, so fact 19's proof is not needed.
6. **The allow-list.**
   - Rows are `path`, `digest` (the full 64 hex) and `reason`. Stale, unknown and untracked rows are refused.
   - That it is empty on this tree is proved at E1. After that it is held by review and by the row count every run prints, which Story 12.6's report will show.
   - No standing test asserts it empty. That is this story's reading of FR-81's "empty on the scaffold": it describes the template, not a rule for an operator's fork.
7. **Remove both clients' sanitisation tests, and re-needle Android's comment-stripper test** (fact 2).
   - The gate reads every file, resources and plists included.
   - **The coverage it does not keep, recorded:** the old scans refused any identifier starting with the two-letter prefix and a hyphen. The gate refuses only the listed prefixed identifiers of eight runes or more, so a new, unlisted prefixed identifier now passes.
   - Keeping the old scan would keep a form in the tree, and hashing a two-letter token protects nothing.
8. **A generator in the same command.**
   - It never prints cleartext.
   - It keeps the salt and the archive commit unless told otherwise.
   - It writes each multi-word seed's joined form, and the canary's rows on their own.
   - It sorts by digest, so row order reveals nothing.
   - It reports what a regeneration added and removed.
9. **`server/cmd/boundary`, and a job `boundary` after `android`.**
   - The job has a 10-minute timeout and runs a built binary.
   - `theSeven` becomes `theEight`, and the count strings change with it (fact 18).
10. **The index only, in this story.** Reading each push's range is owed to Story 2.9, whatever Ruling 1 decides (Owed).
11. **Ignore `_bmad-output/party-mode/` in `.gitignore`.** A party session's memory then never enters the tree. The gate could not see the form such a memory is likeliest to hold (fact 22).
12. **Absence is proved by hashing.** B10 hashes the theme's values, the bare words, `LINEAGE.md`'s names and the neutral names with the list's salt, and asserts none is on the list (AC 3, 7).
13. **Hits print the full digest and the matched normalised tokens, with paths relative to ROOT.**
    - The digest is what an allow-list row needs.
    - The text is already in the tree the hit points at.
14. **No refusal of the legal tags' pattern in this story** (fact 10).
    - FR-81's "passes on the tree" and its empty allow-list, with 1.7 Ruling 3 keeping the tags, leave no other course now.
    - When G-4 answers, or you re-rule, and the tags are gone, the story that removes the last one adds a refusal in whatever form the answer allows. That form is either hashed rule labels on this list or a plain pattern. Story 1.6's workflow-comment rule is carried with it.
    - Until then, review holds it.

### (c) A step of your own

1. **Read the proposed seed table** at `SEEDS-story-1-8.tsv` in the archive (committed locally at 0e25204, not yet pushed; A2 pushes it). Say which rows to pull in or out. This does not block the read: the default is the table as it stands.

## Dev Agent Record

### Agent Model Used

Claude Opus 5.5 (`claude-opus-5-5`), 30 September 2026.

### Debug Log References

- **Where.** The branch `story/1-8-the-boundary-gate` was cut from c8a7299, the tip of #118, not from `origin/main`: #118 carries this file and was open. `$BASE` is c8a7299. The development pull request is #119, stacked on #118. After #118 squash-merged as 1db0bee (the same tree as c8a7299), #119 was retargeted to `main` and `main` was merged in (9a259b8). #119 squash-merged as 0397a0d. This record's last lines (E7 and the status) came in a follow-up pull request.
- **A2.** Archive commit 879edce: `SEEDS-story-1-8.txt` (97 lines) and a README section, pushed with 0e25204. `$SEEDCOMMIT` is 879edce.
- **A3.** `-generate -new-salt -archive 879edce…`: exit 0; 97 lines read, 5 duplicates collapsed, 92 distinct seeds, 80 joined forms added, 6 already seeds, 174 seed rows written.
- **Before Group C,** the gate on the tree: exit 1, 9 hits on 7 lines, all in the two client tests; 3.4 s.
- **B11.** `go vet ./...` and `gofmt -l .` clean; `go test -race -count=1 ./cmd/boundary/` ok.
- **C4.** The forms scan: exit 0, one hit, the analyst skill's `customize.toml:43`.
- **C5.** Android `testDebugUnitTest --rerun-tasks`: exit 0, 149 tests, 0 failures, 0 skipped. iOS `xcodebuild test`, serial: the first run exited 65 on one rendering assertion in `PermissionSheetTests` (a pixel count), a file this story does not touch. That suite passed alone on the branch and on `$BASE`, and a second full run exited 0 with 171 tests passing. Recorded as load-dependent, not a branch fault.
- **D6.** actionlint is not installed on this machine; not run.
- **E1.** The gate on the tip: exit 0; `1163 files, 0 unallowed hits, 0 allowed, 0 allow-list rows, self-test passed`.
- **E2.** Plants lines 1 to 14, staged one at a time: exit 1 for lines 1, 2, 4, 5, 6, 7, 10, 11, 12 and 14; exit 0 for lines 3, 8, 9 and 13. As expected.
- **E4.** `go run ./cmd/denyscan ..`: exit 0. The built denyscan `-history HEAD -exclude $BASE ..`: exit 0, 3 commits and 2078 added lines scanned.
- **E5.** seamcheck: exit 0, all 10 assertions.
- **E6.** `INSTANCE_REQUIRE_DB=1 go test -race -count=1 ./...` on a scratch database: exit 0, 12 packages ok, 0 skips; `TestNoEmergencyNumberLiteralInGoSource` passes over the canary's hex.
- **E8.** Auto mode's safety check refused the agent's push of the scratch branch, so the owner ran it from a terminal outside auto mode. The commit was 853361a on `story/1-8-canary-proof`, adding the canary whole to `docs/canary-proof.md`. Run 36669374308 (push): the `boundary gate` job failed, printing `docs/canary-proof.md:5: boundary seed f02a4f60…` (the canary's 4-token row) and `1164 files, 1 unallowed hits`. Every other job passed. `build gate (push)` failed with `FAILED boundary` and "7 of 8 required checks passed; failed: boundary". The owner then deleted the branch; `git ls-remote` shows it gone.
- **F1.** Edit 1 applied in archive commit b4c14bb, pushed. Its check prints `1`, and Edit 2's prints `0`. The changeset is marked APPLIED.

**The mutation table (E3).** Neuterings were built from a scratch copy of the module, never in `$WT`; the tree was checked clean after every row. Every (a) and (b) read through a built binary, or the named test.

| # | (a) | (b) |
|---|---|---|
| 1 | exit 1, `server/core/prompt.go` | exit 0 |
| 2 | exit 1, `0001_schema_applied.sql` | exit 0 |
| 3 | exit 1, `README.md` | exit 0 |
| 4 | exit 1, `ci/permitted-denials.tsv` | exit 0 |
| 5 | exit 1, `bmad-prfaq/bmad-manifest.json` | exit 0 |
| 6 | exit 1, `SessionView.swift` | exit 0 |
| 7 | exit 1, `SessionController.kt` | exit 0 |
| 8 | exit 1, `web/plant.ts` | exit 0 |
| 9 | exit 1, `SessionView.swift`; N3 alone: exit 2, self-test failed | exit 0 |
| 10 | exit 1, `ci.yml`; N4 alone: exit 2, self-test failed | exit 0 |
| 11 | exit 1, `(path)` | exit 0 |
| 12 | exit 1 at the first of the two lines | none, as specified |
| 13 | exit 1, the UTF-16LE file, line 2 | exit 0 |
| 14 | exit 1, `ClientSource.kt:89` | none, as specified |
| 15 | exit 2, self-test failed | exit 0 |
| 16 | exit 2, stale row | exit 0 |
| 17 | exit 2, unknown digest and stale row; the digest check alone neutered still exits 2 (stale) | exit 0 |
| 18 | exit 2, not in the index | exit 0 |
| 19 | exit 2, `ci/boundary-seeds.tsv:22`, not sorted | exit 0 |
| 20 | `TestTheListCarriesNoBareWordOrThemeName` red, one name | green |
| 21 | the same test red, one name | green |
| 22 | exit 2, line 2 refused | exit 0, the row written |
| 23 | exit 1 | regenerated: 80 digests removed; the scan exits 0 |
| 24 | exit 1, `build.gradle.kts` | exit 0 |
| 25 | exit 1, `(path)` | exit 0 |
| 26 | `TestEveryJobIsARequiredCheck` red | none, as specified |
| 27 | `FAILED boundary`, "7 of 8", exit 1 | none, as specified |

After rows 20, 21 and 23 the list was regenerated from the cleartext without `-new-salt`, and `git diff --exit-code ci/boundary-seeds.tsv` exited 0 each time.

### Completion Notes List

- `server/cmd/boundary` is built as specified, standard library only. The canary is four invented words, held once as a hex constant (`canaryHex`). It is written whole nowhere in the tree.
- The matcher resets one HMAC per window rather than calling `digest`. `TestTheDigestIsPinned` holds the two to the same value, and the self-test does the same on every run.
- The generator refuses an `-archive` that is not a commit id in lowercase hex, so nothing else can reach the header.
- The B2 digest was computed once with an independent HMAC implementation and written in; the Go test agrees with it.
- The gate's summary counts every index entry as a file: 1163 on the tip.
- E7: #119's pull request run on 281ba21 (run 36669908410): every job passed, and the `build gate` verdict listed `PASS boundary` and "8 of 8 required checks passed". The boundary job printed `1163 files, 0 unallowed hits, 0 allowed, 0 allow-list rows, self-test passed`. #119 then auto-merged as 0397a0d.

### File List

New:
- `server/cmd/boundary/main.go`, `normalise.go`, `list.go`, `generate.go`
- `server/cmd/boundary/main_test.go`, `normalise_test.go`, `list_test.go`, `generate_test.go`, `real_test.go`
- `ci/boundary-seeds.tsv`, `ci/boundary-allow.tsv`

Modified:
- `.github/workflows/ci.yml`, `.gitignore`, `ci/required-checks.tsv`, `README.md`
- `server/cmd/requiredchecks/workflow_test.go`, `server/cmd/requiredchecks/requiredchecks_test.go`
- `android/app/src/test/kotlin/example/mentor/session/SessionSurfaceContractTest.kt`
- `ios/MentorTests/SessionSurfaceContractTests.swift`
- `docs/decisions/CHANGESET-boundary-seed-list-2026-09-30.md`
- `_bmad-output/implementation-artifacts/deferred-work.md`, `_bmad-output/implementation-artifacts/sprint-status.yaml`, this file

In the archive (pushed): `SEEDS-story-1-8.txt` and `README.md` (879edce); the archived PRD (b4c14bb).

### Change Log

- 30 September 2026: created against db9f1d4, status `drafted`.
- 30 September 2026: validation round one: a citation check, a skeptic, and a literal trial of the gate.
  - Every finding was carried.
  - Two rulings were added.
  - The seed table gained the handle's real casing and generated joined forms.
  - A changeset was drafted.
- 30 September 2026: validation round two: a literal trial of the rewrite, and a skeptic with a citation check.
  - Every finding was carried.
  - The self-test is strict, row 9's plant is embedded, row 23 stages its list, and the plants check moved after Group C.
  - The generator gained `-archive` and an added/removed report.
  - The legal-tag ruling became decision 14.
  - The recoverability ruling became decision 2's residual and the narrower Ruling 2.
  - The changeset now serves Ruling 3, with an option for removal alone.
- 30 September 2026: validation round three, a narrow trial of round two's mechanisms. All eight worked as written. One major (the plants check under Ruling 2 option B) and ten minors were carried.
- 30 September 2026: the owner's read. Rulings 1 to 3 were taken as option A, the fourteen decisions were endorsed, and the seed table was kept as it stands. CHANGESET-boundary-seed-list-2026-09-30 Edit 1 was approved. Status is `ready-for-dev`.
- 30 September 2026: developed from c8a7299 (#118) as #119. Groups A to D and F done, and E1 to E6. E7 is #119's run. E8 is left to the owner because auto mode refused its push.
- 30 September 2026: E7 recorded from #119's run; #119 merged as 0397a0d. Status is `review`.
- 30 September 2026: code review over `1db0bee..9418055`, three layers. Two decisions taken (substring match; the `-remove` flag and a seed count), ten patches applied, two items deferred, eight dismissed. The list's seed rows are unchanged; it gained a `runes` row. Archive 294d68a notes the `-remove` flag. Status is `done`.
- 30 September 2026: second code review, over `0397a0d..24e563b` (the first review's patches), three layers. One decision taken (a one-token row matches across tokens from a token's start), sixteen patches applied, nothing deferred, nine dismissed. The list files are unchanged. Mutation rows 32 to 34 added; rows 9, 19 and 28 re-run. After the patches: `gofmt -l` and `go vet ./...` clean; `go test -race -count=1 ./...` on a scratch database, 12 packages, 0 skips; seamcheck (10 assertions) and denyscan on the tip pass; the gate on the staged tree exits 0.
