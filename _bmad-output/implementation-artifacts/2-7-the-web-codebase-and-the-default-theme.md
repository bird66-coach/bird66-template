---
baseline_commit: 7af6451
---

# Story 2.7: The web codebase and the default theme

Status: done

<!-- Created 5 October 2026 by bmad-create-story against 7af6451, which is main after Story 2.6b's code review merged (#142). Every cite below is against 7af6451, as amended by CHANGESET-ux-contract-2026-10-05 in this commit, unless it names the archive.

The sprint entry carried a condition: "owner reads the UX contract before this story is created" (sprint-status.yaml:81). Research ran while the owner read. Five parallel read-only extractions:
- **The code tree:** the Go layout, the pack's copy and its staleness test, the seam check's nineteen assertions, the native token mirrors and their parity tests, the fonts the shells bundle, `.gitignore` and `.gitattributes`.
- **The governing text:** AD-19, AD-22, AD-28, the Consistency Conventions, the Stack table, the UX-DR rows, the archived PRD's FR-1, FR-47, FR-58, FR-63, FR-64, FR-81, NFR-5 and G-4, the default-theme changeset, the brief's answers on the web codebase, and every later story that reads 2.7's work.
- **The prior stories' records:** 2.1 to 2.6b, `deferred-work.md`, and the shape of a story file.
- **The CI surface:** every job, the required-checks file and its shape tests, denyscan's scope (with a planted npm package and a planted built file), and the boundary gate (with planted licence texts and fonts). Branch protection requires only `build gate`.
- **The tool versions:** the npm registry and upstream repositories, read live.

The owner then read the contract and took seven rulings on its gaps, one at a time. CHANGESET-ux-contract-2026-10-05 writes them into DESIGN.md, EXPERIENCE.md and epics.md. The owner approved it, and it is applied in this commit. Android's `TokenParityTest` (8 tests) and `ContractLabelsTest` (2 tests) pass against the edited files, and a planted hex colour turns `TokenParityTest` red.

The claims the design rests on were checked by hand: every ratio in this file (recomputed from the hex values), the seam check's graph and whether it reads test files, `core`'s permitted imports, `@phosphor-icons/core`'s light SVGs (no `style=` attribute in 1,512 files), the upstream font files and their releases, setup-node v7.0.0's inputs, and Vite 8.3.1's `build.license` option.

**Validation round one** used two fresh-context agents:
- **A citation check and skeptic.** It confirmed the contract changeset was applied exactly, every ratio, the font sizes and the version claims, and challenged the ruling and all eighteen decisions.
- **A literal trial.** It built Groups A to E as written in a scratch worktree: a clean `npm install` (73 lockfile entries, both Linux bindings), two byte-identical builds, the three fonts at the stated sizes, 17 tests, denyscan and the boundary gate green, the seam check at 19, and the `web` job's lines run locally. It ran all 26 mutation rows.

Between them they found four blockers, about nineteen majors and about thirty minors.
- **Blockers.**
  - The origin check was red on an honest build: Svelte's runtime carries `https://svelte.dev/e/<code>` in its thrown errors, and the licence files carry their authors' addresses.
  - The DESIGN.md parser, as specified, refused the real file's comment lines and its unquoted `press-scale: 0.98`.
- **Majors.**
  - `server/adapters/web` departed from the spine, which keeps `adapters` for vendor and pack code (spine:43).
  - `tsconfig.json` was unspecified, and the obvious one fails `svelte-check --fail-on-warnings` on root components with no script.
  - The build ships Svelte's MIT runtime with no notice, and the record is silent.
  - Only three of the job's run lines were pinned.
  - Eight mutation rows turned more tests red than they named, or their (b) could not go green.
  - The icons' place in AC 3 was unstated.
  - F5's name scan cannot read font bytes.

This revision carries every fix:
- **The embed package** is `server/transport/web/` (spine:44: `transport` is HTTP delivery). The three theme tests that need `core`'s contrast function are `core` tests (decision 7).
- **The origin check** reads `.html`, `.js` and `.css` only, and allows Svelte's error-page prefix, matched by prefix and keyed as a literal (decision 16).
- **The parser** skips comment lines and reads a bare number.
- **`tsconfig.json`** is given in full, as the trial ran it.
- **Ruling 9** puts the third-party notices to the owner. Vite 8.3.1's `build.license` writes them.
- **CI** pins all five run lines and the cache input, reads `git status` into a file so a failing `git` fails the step, and places the job before the gate.
- **The mutation table.** Rows 1, 2, 6, 10 to 13, 15, 17 and 22 are fixed, and each neutering says where it goes.
- **Smaller fixes:** the Adobe paths, the licence literals, the host check's forms, two planted controls, the font digests as literals, the hex pattern, the `-text` lines, E3's scan, the count-word list, F5's scope, the Owed list, and Ruling 8 B's cost.

**Validation round two** ran a fresh skeptic over the rewrite and a second literal trial, which moved round one's tree to the new text:
- **The seam check** stayed at 19 with `core/theme_test.go` reading files and calling the clock, and `transport/web` embedding its directory.
- **The CI shape tests** match the seven pinned lines, accept the shell `if` inside a run line, and need the gate last.
- **The trial** found every spec buildable: the parser accepts DESIGN:11-109, the origin check passes on the real bundle (seven `svelte.dev/e/` codes), `build.license` writes a deterministic `licences/bundled.md` beside the four upstream files, D2's counts are 14 and 6, and denyscan, the boundary gate and the forms scan are green. The four icons render in a headless browser.
- **The mutation table.** 26 of 27 rows held exactly.

Between them they found no blocker, two majors and about twenty minors.
- **Majors.** Row 22's mutation was never caught, because the full-match pattern still refused the plant. Four guards had no row: the inline-style check, the `bundled.md` limb, the parser's refusal of an unknown line, and the lockfile's `resolved` check.

This revision carries every fix:
- Row 22 is now "the origin check skips `.html` files", and rows 28 to 31 cover the four guards.
- Fact 16 and Ruling 9 describe 2.7's real bundle: only `svelte` is bundled; `clsx` and `esm-env` fold away, and Phosphor joins `bundled.md` when an icon is drawn.
- The origin check gives its extraction pattern and its full-match pattern; the parser says how aliases resolve and where a block ends, and tracks the opening quote; the host check names the keyword, not a substring; the licence test keys on `bundled.md`'s heading.
- Rows 1, 2 and 4's neuterings are corrected; B4 keys on the exit code; C6 quotes the family names; E2 and E3 append `web` last and update the comment that lists the checks; two traps cover the XLink namespace and the `#`-number in comments.

**A narrow round three** moved round two's tree to this text and re-ran rows 1, 2, 4, 22 and 28 to 31: six held exactly. Row 30's neutering panicked, because the parser read the match before the refusal; the spec now handles the matched case first. Row 29's neutering named one of its two limbs. The malformed luminance case has no hex name. All three are fixed. Both new traps are accurate for svelte 5.57.1. No blocker remained.

**The owner's read, 5 October 2026.** Ruling 8 went to option A (embed only) and Ruling 9 to option A (Vite writes the notices). CHANGESET-web-toolchain-2026-10-05 is approved and applied in this commit. All eighteen decisions are endorsed. The titles are App, Embed and Console. Status: ready-for-dev. -->

**This file names no other business and not the owner.** "From then on, scaffold planning documents and stories name no other business" (D-15), and not the owner (CCR-59). The default theme's palette is described by its token names only.

**How this file cites.**
- `prd:` the archived PRD; `spine:` the architecture spine in this tree; `epics:` `epics.md`; `DESIGN:` and `EXPERIENCE:` the UX contract in this tree, as amended in this commit.
- `dw:` `deferred-work.md`; `2-6:` and the like, a story file in this tree.
- `ccr:` `docs/companion-chatbot-requirements.yaml`.
- Code as `path:line` under the repository root.

## What the tree holds that the acceptance text assumes

**Sixteen facts decide this story's shape.**

1. **Nothing web exists.** There is no `web/`, `package.json`, lockfile, Node pin or Node step in CI. The spine pins Svelte 5.57.1, Vite 8.3.1, TypeScript 6.0.3 and vite-plugin-pwa 1.3.0 (spine:313-316), and no Node version or package manager. Architecture ruling 5 chose plain Vite, no SvelteKit (archived spine `.memlog.md:36`). → decisions 1, 2.

2. **The pack is the copy-and-staleness precedent, and it cannot be copied as is.** `ci/copy-pack.sh` copies `pack/` into the committed `server/adapters/pack/pack/` through a sibling directory and a rename (`ci/copy-pack.sh:31-40`). `TestTheEmbeddedPackIsCurrent` compares names and bytes and names the script on failure (`server/adapters/pack/embed_test.go:13-53`). The web copy's source is a build, and no CI job has Node, so a Go test cannot rebuild it. The staleness check has to be a job that builds. → decision 6.

3. **The embed package goes under `transport`.** The spine's layer table gives `server/transport` "HTTP and WebSocket delivery" and keeps `server/adapters/{model,voice,pack}` for "the only code that calls a model vendor, a voice vendor or the GPU host, or reads the signed pack" (spine:43-44). Seam assertion 1 puts every Go file in a layout node (`server/cmd/seamcheck/layout.go:63-66`), and dw:124 owes 2.7 an embed directory inside one. Assertion 2's graph reads test files too (`layout.go:171-198`), and `transport` may import only `app` and `identity` (`layout.go:79`), so a test that needs `core` cannot sit in `transport`. → decisions 5, 7.

4. **`dist` and `build` cannot be the embed directory.** `.gitignore:6-7` ignores both at any depth, and denyscan skips both at any depth (`server/cmd/denyscan/main.go:220-225`). A copy named either would be untracked and unscanned. → decision 5.

5. **denyscan already reads web files, and needs no npm parser.** It scans `.json`, `.lock`, `.yaml`, `.js`, `.ts`, `.svelte`, `.html`, `.css` and `.webmanifest` as text (`main.go:118-135`). A planted `@sentry/browser` in `web/package.json` and in `web/package-lock.json` each went red on row `@sentry/` (`ci/forbidden-dependencies.tsv:229`). A planted `gtag(` in a built file under the embed directory went red too. `TestThePinnedStackIsNotForbidden` already holds svelte, vite, vite-plugin-pwa, workbox-build and @playwright/test clear of every row (`server/cmd/denyscan/denyscan_test.go:719-752`). Nothing checks that the lockfile pins every package. The trial's tree, with the lockfile and the built copy, passed denyscan. → decision 17; Group F.

6. **The boundary gate already passes the fonts and their licences.** The same three typefaces and the Phosphor Light icon font, with OFL and MIT licence texts, are tracked twice, in `ios/Mentor/DesignSystem/Fonts/` and `android/app/`, and the gate is green on them. It reads every tracked blob, binaries included, and opens no compressed container; WOFF2 is Brotli-compressed. FR-81 excludes the theme's colours and typeface names from the seed list (prd:694). The trial's staged WOFF2 files passed. The archive's forms file, which F5 uses, holds a two-letter pattern that matches the font bytes 28 times, so F5 reads text files only. → Group F.

7. **The shells took their fonts from upstream, unmodified.** `ios/Mentor/DesignSystem/Fonts/README.md:8-16` names undercasetype/Fraunces, adobe-fonts/source-serif and adobe-fonts/source-sans. Adobe's licences reserve the font name "Source" (`LICENSE-SourceSans3.md:1`). Under the OFL FAQ (2.6), subsetting or re-encoding a font makes a Modified Version, which may not use a reserved name. Adobe publishes its own variable WOFF2 files:
   - `WOFF2/VAR/SourceSerif4Variable-Roman.ttf.woff2` in adobe-fonts/source-serif at tag `4.005R`, 429,100 bytes;
   - `WOFF2/VF/SourceSans3VF-Upright.ttf.woff2` in adobe-fonts/source-sans at tag `3.052R`, 170,188 bytes.
   Fraunces reserves no name. Its repository carries `fonts/webfonts/variable/Fraunces[SOFT,WONK,opsz,wght].woff2`, 205,500 bytes, at commit `7ccdec31c6028118dce3e47fe864e3744460371d`, with `OFL.txt` beside the repository root. The fontsource npm packages are Google Fonts subsets whose Source licence files carry neither Adobe's notice nor the reserved name. → decision 12.

8. **Phosphor publishes its own SVGs.** `@phosphor-icons/core` 2.1.1 (MIT) carries 1,512 light-weight SVGs under `assets/light/`, named `<name>-light.svg`, each `fill="currentColor"`, none with a `style` attribute. Its package exports allow a `?raw` import. The shells use four Phosphor codepoints: microphone, question, user and gear (`ios/Mentor/DesignSystem/FontAssets.swift:148-152`). → decision 13.

9. **The contract's tokens are its front matter, and Android parses it with regexes.** `TokenParityTest.kt` refuses a front-matter colour declared as hex that its table lacks (`:134-143`). The amended front matter adds five dark roles as aliases and a `motion:` block (DESIGN:56-61, :103-109). The colour block holds indented `#` comment lines, and `press-scale: 0.98` is an unquoted number (DESIGN:108). The native mirrors hold 21 primitives and no semantic role (`ios/Mentor/DesignSystem/Tokens.swift:18-51`). → decision 10.

10. **The only WCAG code in the tree is an iOS test** (`ios/MentorTests/ColourContractTests.swift:20-29`). Story 3.2 owes a check that "rejects a colour pair that would fall below AA, with the reason" (epics:766). `core` holds the checks every write passes (spine:43, :280). → decision 8.

11. **Svelte 5 runs transitions through the Web Animations API**, so a CSS `prefers-reduced-motion` rule does not reach them (svelte 5.57.1, `src/internal/client/dom/elements/transitions.js`). A Svelte transition takes its duration as a JavaScript option. → decision 14; Owed.

12. **A Vite build emits no inline script by default.** The modulepreload polyfill is bundled into the entry chunk, and `build.modulePreload.polyfill: false` removes it. Assets under 4,096 bytes become `data:` URIs unless `build.assetsInlineLimit` is 0. A static `style="…"` attribute in a Svelte template ends up as an inline style; Svelte's `css: 'injected'` adds `<style>` elements; vite-plugin-svelte's default `emitCss: true` writes external CSS. The trial's build put the theme's CSS in a shared chunk (`assets/legacy-<hash>.css`) linked from every entry. → decisions 4, 16.

13. **The built bundle carries absolute URLs that are never fetched.** Svelte's runtime names the SVG, XHTML and MathML namespaces, and throws its production errors as `new Error('https://svelte.dev/e/<code>')` (svelte 5.57.1, `src/internal/shared/errors.js:84`). The trial's shared chunk held seven such codes, and an eighth appeared once the icons rendered. The upstream licence files name their authors' web addresses. → decision 16.

14. **A new required check touches five places in one commit.** They are the job, its row in `ci/required-checks.tsv`, its `needs:` entry (`.github/workflows/ci.yml:448`), its `checkingLines` and `timeouts` entries (`server/cmd/requiredchecks/workflow_test.go:241-291`; the lines are compared trimmed, `- run: ` included), and every count word in `requiredchecks_test.go` (`theEleven` at `:17-19`, `elevenRows` at `:34-37`, "11 of 11" and "10 of 11"). Every `uses:` is pinned to a 40-character commit (`workflow_test.go:535-553`). No `paths:` filter is allowed (`:171-189`). The gate must be the file's last job. The default working directory is `server` (`ci.yml:45-47`). setup-node v7.0.0 is commit `820762786026740c76f36085b0efc47a31fe5020`; it caches automatically when `package.json` names a package manager, and `package-manager-cache: false` turns that off. → decision 6; Group E.

15. **The instance serves only `/healthz` and `/readyz`** (`server/cmd/instance/main.go:188-190`). No code holds a static handler, a CSP header, an app or console origin, or a host-origin allow-list. Story 2.8 builds the console origin, its `frame-ancestors 'none'` and its cookies (epics:703); Story 5.9 the installable app (epics:1178); Story 9.1 the embed's framing allow-list (epics:1629). → Ruling 8.

16. **The bundle carries third-party code under a licence that asks for its notice.** The trials' shared chunk holds Svelte's client runtime, MIT. Two of Svelte's dependencies, `clsx` and `esm-env`, fold away in 2.7's build, and Phosphor (MIT) joins the bundle when a surface draws an icon. Nothing in the record says how a built web bundle carries its notices. Vite 8.3.1 has `build.license`, which writes every bundled dependency's licence to a file in the output ("Whether to emit a `.vite/license.md` file that includes all bundled dependencies' licenses. Pass an object to customize the output file name", `vite/dist/node/index.d.ts`). → Ruling 9.

## Story

As an operator,
I want one web codebase, built into static files the instance serves, carrying the default theme with its fonts on my own origin,
So that every web surface looks finished from the first deploy and loads nothing from a third party.

## Acceptance Criteria

From epics:675-690. The numbering is this file's own.

**Given** DESIGN.md (default theme) and AD-19
**When** `web/` is created as one Svelte 5 + Vite + TypeScript codebase with `app/`, `embed/` and `console/` entry points, and a framework-free `host/` folder

1. **AC 1.** The build emits static files with no inline script and no third-party origin, and a build step copies them into the Go module's embed directory, with a CI check that fails if the copy is stale (AD-19; Consistency Conventions).
2. **AC 2.** Every DESIGN.md token is a CSS custom property, and each surface reads colours through the semantic roles so an operator's colours can override them at runtime (UX-DR1).
3. **AC 3.** Fraunces, Source Serif 4, Source Sans 3 and the icon set are self-hosted with their licence files, with system-font fallbacks (UX-DR2).
4. **AC 4.** An automated contrast test covers every token pair used for text and controls, and fails below WCAG 2.2 AA; the three DESIGN.md deltas are applied (UX-DR3; NFR-5).
5. **AC 5.** The motion tokens and a global `prefers-reduced-motion` rule are in place (UX-DR17).
6. **AC 6.** The web lockfile pins every package, and the forbidden-dependency scan covers `web/` (AD-28, AD-22).

**How each is read here.**
- **AC 1.** "No inline script" is read with its neighbours: no inline style, no event-handler attribute, no `javascript:` URL and no `data:` URI either, so a strict per-surface policy (AD-19) can be set later without loosening (decision 16). "No third-party origin" means nothing in the site loads from another origin: the check reads markup, scripts and styles, and allows only absolute URLs that are never fetched (fact 13). "The instance serves" is read under Ruling 8: the files are embedded in the binary and checked; the routes that serve them, and their headers, are each surface's story.
- **AC 2.** "Every DESIGN.md token" is the front matter's `colors`, `typography`, `rounded`, `spacing` and `motion`, which are UX-DR1's list plus the motion block. `components` is component anatomy, built by each component's story (decision 10). "Through the semantic roles" is enforced as: no literal colour anywhere in `web/` outside `theme/tokens.css` (decision 11). 2.7 builds no screen.
- **AC 3.** The fonts are in the build and their licences are served at `licences/`. The icon set is pinned by the lockfile, its licence is served at `licences/`, and an icon enters the build when a surface first draws one; 2.7 draws none, so each icon is checked by hand here (C5) and by its first surface after (decision 13).
- **AC 4.** "Every token pair used" is the pair table in decision 9, which is what DESIGN.md prescribes. The three deltas are applied by the amended roles (DESIGN:144-146, :150), and the handoff's failing pairs are kept as controls the check must fail.
- **AC 5.** The motion tokens are DESIGN.md's `motion:` block (DESIGN:103-109; Rulings 1 and 2).
- **AC 6.** "Covers `web/`" is already true of denyscan's scope (fact 5). This story proves it on the real tree and on the embedded copy, and adds the lockfile-pinning test that nothing holds today.

## The design, as this story leaves it

Written for the recommended options of Rulings 8 and 9. Where another option changes a task, the task says so.

```text
web/                                   NEW
  .node-version                        24.21.0 (CI's Node; decision 1)
  .npmrc                               ignore-scripts, engine-strict, save-exact
  package.json  package-lock.json      six devDependencies, exact (decision 2)
  tsconfig.json  svelte.config.js  vite.config.ts
  app/index.html  app/main.ts  app/App.svelte
  embed/index.html  embed/main.ts  embed/Embed.svelte
  console/index.html  console/main.ts  console/Console.svelte
  host/host.ts                         framework-free; built by 9.1
  theme/tokens.css                     every token as a custom property
  theme/fonts.css                      three @font-face rules
  theme/base.css                       grounds, focus, reduced motion
  theme/fonts/*.woff2  theme/fonts/README.md
  theme/icons/Icon.svelte  theme/icons/icons.ts
  public/licences/*                    four licence files, copied verbatim
ci/copy-web.sh                         NEW: web/dist → server/transport/web/static
server/core/contrast.go  contrast_test.go  theme_test.go     NEW
server/transport/web/embed.go  *_test.go                     NEW
server/transport/web/static/                                 NEW: the committed build
.github/workflows/ci.yml               + the `web` job, + `web` in the gate's needs
ci/required-checks.tsv                 + the `web` row
server/cmd/requiredchecks/*_test.go    + the job's pins; count words eleven → twelve
server/cmd/denyscan/denyscan_test.go   + the new packages in the pinned stack
.gitattributes                         + the copy and the licences, -text
README.md                              + a web section (its own commit)
```

Nothing else changes: not `cmd/instance`, not `transport`'s routes, not the seam check's assertions or route list, not the shells.

### The build

One Vite build with its root at `web/`. Three HTML inputs go to `web/dist/`. Each entry's `main.ts` imports `../theme/tokens.css`, `../theme/fonts.css` and `../theme/base.css`, and mounts its root component with Svelte's `mount`.

`vite.config.ts`, as the trial ran it, with the licence option added under Ruling 9 A:

```ts
import { defineConfig } from 'vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';

export default defineConfig({
  root: '.',
  base: '/',
  publicDir: 'public',
  plugins: [svelte()],
  build: {
    outDir: 'dist',
    emptyOutDir: true,
    assetsInlineLimit: 0,
    modulePreload: { polyfill: false },
    sourcemap: false,
    license: { fileName: 'licences/bundled.md' },
    rolldownOptions: {
      input: {
        app: 'app/index.html',
        embed: 'embed/index.html',
        console: 'console/index.html',
      },
    },
  },
});
```

No `codeSplitting` groups and no manual chunks: Rolldown's split groups were non-deterministic until rolldown#10886 (closed 28 September 2026).

`svelte.config.js` holds only `preprocess: vitePreprocess()` (imported from `@sveltejs/vite-plugin-svelte`). It sets no `compilerOptions.css`, so vite-plugin-svelte's default `emitCss: true` stands.

`tsconfig.json`, as the trial ran it to "0 errors and 0 warnings":

```json
{
  "compilerOptions": {
    "target": "es2022",
    "module": "esnext",
    "moduleResolution": "bundler",
    "lib": ["es2022", "dom", "dom.iterable"],
    "strict": true,
    "noEmit": true,
    "isolatedModules": true,
    "verbatimModuleSyntax": true,
    "skipLibCheck": true,
    "allowJs": true,
    "checkJs": true,
    "types": ["svelte", "vite/client"]
  },
  "include": ["app", "embed", "console", "host", "theme"]
}
```

`allowJs` is there because a root component with no `<script>` is JavaScript to TypeScript; without it `svelte-check` refuses the import. TypeScript 6 defaults `types` to none, so the list is explicit.

The output is `app/index.html`, `embed/index.html`, `console/index.html`, `assets/*` (hashed JS, CSS and three WOFF2 files), `licences/*` (the four upstream files and, under Ruling 9 A, `bundled.md`). `host/` is type-checked and not built; Story 9.1 builds it to a stable name.

The three roots render no text. `App.svelte` and `Embed.svelte` put their root element in `.ground-dark`, and `Console.svelte` in `.ground-alt`, as EXPERIENCE:26-30 assigns the grounds. Each `index.html` has `<html lang="en">` and a `<title>` holding the owner's draft chrome copy: `App`, `Embed` and `Console`.

### The theme

**`theme/tokens.css`** declares every token on `:root`, named by this map:

| DESIGN.md key | Custom property | Value |
|---|---|---|
| `colors.<name>` | `--<name>` | a hex value as written, or `var(--<target>)` for an alias |
| `typography.<role>.<field>` | `--type-<role>-<field>`, the field in kebab case (`font-family`, `font-size`, `font-weight`, `line-height`, `letter-spacing`) | as written |
| `rounded.<name>` | `--radius-<name>` | as written |
| `spacing.<name>` | `--space-<name>` | as written |
| `motion.<name>` | `--motion-<name>` | as written |

It declares nothing else. Values are written exactly as DESIGN.md writes them, quotes removed (`'400ms'` → `400ms`; `"'Fraunces', Georgia, serif"` → `'Fraunces', Georgia, serif`; `0.98` stays `0.98`).

**`theme/fonts.css`** holds three `@font-face` rules, each with `font-display: swap`, `font-style: normal` and a relative `url()` to its WOFF2:

| family | file | `font-weight` |
|---|---|---|
| `Fraunces` | `fonts/Fraunces-VF.woff2` (the upstream file, renamed only to drop the brackets) | `100 900` |
| `Source Serif 4` | `fonts/SourceSerif4Variable-Roman.ttf.woff2` | `200 900` |
| `Source Sans 3` | `fonts/SourceSans3VF-Upright.ttf.woff2` | `200 900` |

No italic is shipped: no type role in the front matter sets an italic style, and DESIGN:155 keeps statements roman. The fallbacks are DESIGN.md's own stacks (`Georgia, serif`; `system-ui, sans-serif`), which `--type-*-font-family` carries. `font-optical-sizing` is left at its default (`auto`), which drives Fraunces' and Source Serif 4's `opsz` axis.

**`theme/base.css`** holds, and nothing else:
- `body`: margin 0, `font-family: var(--type-body-font-family)`, `color: var(--fg-2)`, `background: var(--bg)`.
- Ground classes: `.ground-light` (`--bg`, `--fg-2`), `.ground-alt` (`--bg-alt`, `--fg-2`), `.ground-dark` (`--bg-dark`, `--fg-1-dark`) and `.ground-card-dark` (`--bg-card-dark`, `--fg-1-card-dark`), each setting `background` and `color`.
- `:focus-visible { outline: 2px solid var(--focus-ring); outline-offset: 2px; }`, and `.ground-dark :focus-visible, .ground-card-dark :focus-visible { outline-color: var(--focus-ring-dark); }` (DESIGN:150).
- The reduced-motion rule:

```css
@media (prefers-reduced-motion: reduce) {
  :root { --motion-press-scale: 1; }
  *, *::before, *::after {
    animation-duration: 0.01ms !important;
    animation-iteration-count: 1 !important;
    transition-duration: 0.01ms !important;
    scroll-behavior: auto !important;
  }
}
```

`0.01ms` makes a fade instant (EXPERIENCE:189) and still fires `transitionend`, so a handler waiting on it is not stranded. `--motion-press-scale: 1` is "a press does not scale" (DESIGN:190). Lightning CSS rewrites units in the built file (`400ms` becomes `.4s`); the test reads property names, not values.

**`theme/icons/`.** `icons.ts` maps four names to Phosphor's light SVGs, imported with Vite's `?raw` suffix: `import microphone from '@phosphor-icons/core/assets/light/microphone-light.svg?raw'`, and likewise `question`, `user` and `gear`, the shells' four (fact 8). `Icon.svelte` takes a `name` typed as that map's keys and renders the SVG with `{@html}` inside a `<span class="icon" aria-hidden="true">`; `.icon :global(svg) { width: 1em; height: 1em; }` sizes it (DESIGN:194). Nothing renders an icon in 2.7.

**`theme/fonts/README.md`** records each WOFF2: its file name, upstream repository, the tag or commit it came from, the path there, and its SHA-256. It names `ios/Mentor/DesignSystem/Fonts/README.md` as the shells' record. The digests are also literals in the pin test (decision 12).

**`public/licences/`** holds `LICENSE-Fraunces.txt` (upstream `OFL.txt` at the same commit), `LICENSE-SourceSerif4.md` and `LICENSE-SourceSans3.md` (Adobe's `LICENSE.md` at each release tag), and `LICENSE-Phosphor.txt` (the `LICENSE` inside `@phosphor-icons/core` 2.1.1). Each is byte for byte the upstream file. The Adobe files may differ from the iOS copies, which came from other releases.

### The copy and the embed

`ci/copy-web.sh` follows `ci/copy-pack.sh`: `set -euo pipefail`; `cd` to the repository root; refuses unless `web/dist/` holds the three `index.html` files; copies `web/dist/` whole into `server/transport/web/static.new`; swaps it in with `rm -rf` and `mv`; and cleans up on a trap, so a failure leaves the old copy as it was.

`server/transport/web/embed.go`, its doc comment on the package clause:

```go
// Package web holds the built web app, embed frame and console (web/), copied in by
// ci/copy-web.sh. It serves nothing: each surface's story mounts what it needs.
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:static
var static embed.FS

// Static is the built site, rooted at the build's output directory.
func Static() fs.FS {
	sub, err := fs.Sub(static, "static")
	if err != nil {
		panic(err) // the directive above names the directory, so this cannot fail
	}
	return sub
}
```

`all:` keeps any file a later build names with a leading `.` or `_`. There is no `doc.go`.

### The tests

All in Go, so they run in the `test` job with everything else (decision 7).

**`server/core/contrast.go`** exports:
- `RelativeLuminance(hex string) (float64, error)`: WCAG 2.2's formula, sRGB channels linearised at or below 0.04045 by `c/12.92`, otherwise `((c+0.055)/1.055)^2.4`, weighted 0.2126, 0.7152, 0.0722. It accepts `#rrggbb` only, and returns `ErrNotAColour` otherwise.
- `ContrastRatio(a, b string) (float64, error)`: `(L1+0.05)/(L2+0.05)`, the lighter as L1.
- `MinTextContrast = 4.5`, `MinLargeTextContrast = 3.0`, `MinNonTextContrast = 3.0` (SC 1.4.3, SC 1.4.11).
- `MeetsContrast(ratio, min float64) bool`: `ratio >= min`, never rounded.

**`server/core/contrast_test.go`:**
- `TestRelativeLuminance`: a table of cases, each a subtest named by its hex value: `#000000` is 0 and `#ffffff` is 1; `#0a0a0a` is 0.003035270 and `#0b0b0b` is 0.003346536, each within 1e-9 (the channel values 10 and 11 sit on each side of 0.04045); a malformed value returns `ErrNotAColour`, in a subtest named by the value quoted (`%q`).
- `TestContrastRatio`: black on white is 21; `#f4e6d6` on itself is 1; the order of the arguments does not matter; `#f4e6d6` on `#4a2e30` is 9.9361 within 1e-4.
- `TestTheThresholdsAreAA`: the three constants equal 4.5, 3.0 and 3.0, keyed as literals; `MeetsContrast(4.5, 4.5)` and `MeetsContrast(3.0, 3.0)` are true; `MeetsContrast(4.4999, 4.5)` and `MeetsContrast(2.9999, 3.0)` are false.

**`server/core/theme_test.go`** reads `../../web/theme/tokens.css` and `../../_bmad-output/planning-artifacts/ux-designs/ux-mentor-scaffold-2026-09-27/DESIGN.md`. Tests may read files; assertion 4 holds only `core`'s non-test files (`layout.go:267`).

| Test | Holds |
|---|---|
| `TestTheTokensAreDesignMD` | Every key under `colors`, `typography`, `rounded`, `spacing` and `motion` in DESIGN.md's front matter has its custom property in `tokens.css` with the value the map gives, and `tokens.css` declares no other property. |
| `TestEveryTextAndControlPairMeetsAA` | Each pair in decision 9's table, resolved through `tokens.css` (aliases followed), meets its minimum by `MeetsContrast`. One subtest per pair, named `<fg> on <bg>`. |
| `TestTheHandoffPairsFailTheCheck` | The four control pairs in decision 9 each fail it. One subtest per pair. |

The DESIGN.md parser reads only the front matter between the first two `---` lines, and only the five blocks; a block runs from its unindented `<name>:` line to the next unindented line. Inside them it skips a blank line and a line whose first non-space character is `#`. A token line is `  <key>: '<value>'`, `  '<key>': '<value>'` or `  <key>: <number>`. A colour value `'{colors.<target>}'` is an alias, written `var(--<target>)`. A typography line is `  <role>: { <field>: <value>, … }`, split on commas outside quotes and parentheses; the splitter tracks which quote character opened a value, so `"'Fraunces', Georgia, serif"` stays whole. Any other line in those blocks fails the test, naming its line number, so a reshaped contract is caught rather than skipped. The loop handles each matched form first (`if m := …; m != nil { …; continue }`) and reaches the refusal only when no form matched, so neutering the refusal never reads a nil match.

The `tokens.css` reader takes each `--<name>: <value>;` declaration inside `:root { … }` and fails on a duplicate name.

**`server/transport/web/`** tests read the committed site through `Static()` and the sources at `../../../web/`:

| Test | Holds |
|---|---|
| `TestTheSiteHoldsTheThreeEntries` | `app/index.html`, `embed/index.html` and `console/index.html` exist; every other file is under `assets/` or `licences/`; `assets/` holds exactly three `.woff2` files; no `.map` file. |
| `TestTheSiteRunsNoInlineScript` | In every `.html` file, every `<script` tag has a `src=` attribute; no attribute named `on…`; no `javascript:`. |
| `TestTheSiteCarriesNoInlineStyle` | No `.html` file holds `<style` or a `style=` attribute. |
| `TestTheSiteInlinesNoAsset` | No `.html` or `.css` file holds `data:`. |
| `TestTheSiteNamesNoOtherOrigin` | In every `.html`, `.js` and `.css` file, every match of ``https?://[^\s"'`()<>]*`` either equals one of three namespace URIs (`http://www.w3.org/2000/svg`, `http://www.w3.org/1999/xhtml`, `http://www.w3.org/1998/Math/MathML`) or fully matches `^https://svelte\.dev/e/[a-z_]+$`. Each of the four is a literal in the test. No `src=`, `href=` or CSS `url(` value starts with `//`. `licences/` is not read: its files are the upstream texts. |
| `TestTheSiteChecksCatchAPlant` | Each of the four checks above runs against an `fstest.MapFS` holding one planted breach, and must report it. One subtest per check. |
| `TestEveryEntryCarriesTheReducedMotionRule` | For each entry, the stylesheets it links under `/assets/` are read and joined, whitespace removed. The joined text holds `@media(prefers-reduced-motion:reduce)`, and the block that follows holds `transition-duration`, `animation-duration` and `--motion-press-scale:1`. The joined text also declares `--motion-duration-standard`. The test finds the block by index and fails when it is absent; it never slices on a missing index. A link outside `/assets/` is not read. |
| `TestEveryFontAndIconHasItsLicenceInTheSite` | The site's `licences/` holds `LICENSE-Fraunces.txt`, `LICENSE-SourceSerif4.md`, `LICENSE-SourceSans3.md` and `LICENSE-Phosphor.txt`, each name a literal, each equal to `web/public/licences/`'s byte for byte. Under Ruling 9 A it also holds `bundled.md`, and that file holds the line `## svelte - 5.57.1 (MIT)`, a literal. |
| `TestNoSourceWritesALiteralColour` | No `.svelte`, `.css`, `.ts` or `.html` file under `web/` (not under `node_modules/` or `dist/`, and not `theme/tokens.css`) matches `(?i)#(?:[0-9a-f]{3,4}\|[0-9a-f]{6}\|[0-9a-f]{8})\b`, `rgb(`, `rgba(`, `hsl(` or `hsla(`. A subtest plants each form in a string and requires the scanner to find it. A CSS id that reads as hex is renamed. |
| `TestNoTemplateCarriesAStyleAttribute` | No `.svelte` file under `web/` (not under `node_modules/`) holds `style=`. A subtest plants one and requires the scanner to find it. |
| `TestEveryFontIsPinnedToItsSource` | The three `.woff2` files under `web/theme/fonts/` are exactly the three named in the test, and each one's SHA-256 equals its literal in the test. `README.md` carries the same three digests. |
| `TestTheHostScriptImportsNothing` | No line of a file under `web/host/` has the keyword `import` as its first word after indentation, or holds `import(`, `require(` or an `export … from` clause. A comment saying the script "imports nothing" passes. A subtest plants each form and requires the scanner to find it. |
| `TestTheWebLockfilePinsEveryPackage` | See decision 17. |
| `TestTheSpinePinsAreThePackageVersions` | `web/package.json` names `svelte` `5.57.1`, `vite` `8.3.1` and `typescript` `6.0.3`, each a literal (spine:313-315). |

### CI

A twelfth job, `web` ("web build and copy"), `ubuntu-latest`, `timeout-minutes: 10`, job-level `defaults: run: working-directory: web`, placed after `pack` and before the gate:

```yaml
steps:
  - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
  - uses: actions/setup-node@820762786026740c76f36085b0efc47a31fe5020 # v7.0.0
    with:
      node-version-file: web/.node-version
      package-manager-cache: false
  - run: npm ci
  - run: npm run check
  - run: npm run build
  - run: ../ci/copy-web.sh
  - run: git status --porcelain --untracked-files=all -- ../server/transport/web/static > "$RUNNER_TEMP/web-status"
  - run: if [ -s "$RUNNER_TEMP/web-status" ]; then cat "$RUNNER_TEMP/web-status"; exit 1; fi
```

The last two lines are the check: a fresh Linux build, copied in, must leave the committed copy unchanged. Writing the status to a file first means a failing `git` fails its own step rather than reading as an empty status. `npm run check` is `svelte-check --fail-on-warnings`; `npm run build` is `vite build`. `with:` paths are relative to the workspace, not to `working-directory`. A comment block above the job says what it checks and why it builds on Linux; it does not name the Gradle setup action, whose name `TestTheWrapperIsValidated` reads in the raw file.

`checkingLines["web"]` pins, trimmed: `package-manager-cache: false`, `- run: npm ci`, `- run: npm run check`, `- run: npm run build`, `- run: ../ci/copy-web.sh`, and the last two `- run:` lines.

## Settled by the record

Not put to the owner again.
- Svelte 5 built by plain Vite, three entries, a framework-free host script, static files the Go binary serves from embedded assets (architecture ruling 5, archived spine `.memlog.md:36`).
- The palette and three typefaces are the default theme (epics:29; CHANGESET-default-theme-2026-09-27, archived).
- Fonts and icons are self-hosted, never from a CDN (AD-19; DESIGN:157, :203).
- Rulings 1 to 7 of 5 October 2026 on the contract, and CHANGESET-ux-contract-2026-10-05, applied in this commit.
- `protocol/` is Story 5.1's (epics:1027), and the image build's copy step is Story 2.9's (2-6:978).
- The installable manifest and service worker are Story 5.9's (epics:1178); vite-plugin-pwa is not installed here.

## Earlier instructions this story does not follow

- The epics' Target layout names `web/{app,embed,console,host}` (epics:177). This story adds `web/theme/` and `web/public/` beside them. Both are the build's own, not surfaces.
- UX-DR1 says the shells carry "equivalent SwiftUI and Compose theme values" (epics:216). The shells' new roles and their eyebrow size are Epic 10's (Owed); this story touches no shell.
- The spine's layer table names `transport`'s packages without a `web` subpackage (spine:44). `server/transport/web` is a package under `transport`, in its layer: it holds what `transport` will deliver.

## Tasks / Subtasks

### Preconditions

Stop and report if any of these fails.

- [x] **P1.** `git rev-parse origin/main` prints the merge of this story's ready-for-dev PR, and `git diff --stat 7af6451 origin/main -- server/ ci/ .github/ .gitignore .gitattributes` prints only what that PR and any later merged story changed. Read any such change before starting.
- [x] **P2.** "Owner rulings taken at the read" below is filled in, and Status is ready-for-dev.
- [x] **P3.** From `server/`, `go build -o "$SCRATCH/seamcheck" ./cmd/seamcheck && "$SCRATCH/seamcheck" .` prints "all 19 seam assertions pass".
- [x] **P4.** `node --version` prints v24 (24.13.0 or later) and `npm --version` prints 11.3.0 or later.

### Working rules

- **Paths.** Write `$WT`, `$SCRATCH` and `$ARCH` in anything committed. The paths on this machine carry the owner's name.
- **Commits.** One commit per group, staged by name with `git branch --show-current` in the same command. Never `git add -A`.
- **Binaries.** Build every Go binary with `-o "$SCRATCH/…"`. A bare `go build ./cmd/x` leaves one in the tree.
- **Scans.** End every scan with `; echo "exit $?"`. Use `git grep -P` or `-F`, never `-E`. Exclude with `':(exclude)…'`, never `:!`. In zsh, pass a file list as an array.
- **Words.** No identifier, comment or string under `web/` or `server/` holds a business's name, a legal tag, a story name, or a word denyscan forbids. denyscan reads `.ts`, `.svelte`, `.css`, `.html` and `.json` as it reads Go, comments included.
- **Copy.** No member-facing text is written in this story beyond the three titles, which are the owner's: `App`, `Embed` and `Console`.
- **No key-shaped text.** Write any key-shaped example in fragments, here and in tests.

### Group A — the contrast function (AC 4; decision 8)

- [x] **A1.** Write `server/core/contrast.go` and `server/core/contrast_test.go` as "The tests" describes. `go test ./core/ -run 'Luminance|ContrastRatio|Thresholds'` passes, and `go test -list . ./core/ | grep -c -e Luminance -e ContrastRatio -e Thresholds` prints `3`.
- [x] **A2.** The seam check still prints "all 19 seam assertions pass". `math`, `strconv`, `strings` and `errors` are on `core`'s list (`layout.go:246-250`).
- [x] **A3.** Commit: "Story 2.7 group A: the WCAG contrast function in core".

### Group B — the web codebase (AC 1, 2, 5, 6; decisions 1 to 4, 10, 11, 14)

- [x] **B1.** Create `web/` as "The design" lays it out: `.node-version` (`24.21.0`), `.npmrc` (`ignore-scripts=true`, `engine-strict=true`, `save-exact=true`), `package.json` (`"private": true`, `"type": "module"`, `"engines": {"node": ">=24.13.0 <25"}`, scripts `check` and `build`), `tsconfig.json`, `svelte.config.js` and `vite.config.ts` as given (leave `build.license` out until Ruling 9 is known if it is not A), the three entries, `host/host.ts`, `theme/tokens.css` and `theme/base.css`.
- [x] **B2.** From a `web/` with no `node_modules`, install the six devDependencies with `npm install --save-dev --save-exact`: `svelte@5.57.1`, `vite@8.3.1`, `@sveltejs/vite-plugin-svelte@7.3.1`, `typescript@6.0.3`, `svelte-check@4.7.6` and `@phosphor-icons/core@2.1.1`. Nothing else. A lockfile written over an existing `node_modules` can drop other platforms' bindings (npm/cli#4828); if one is ever regenerated, delete `node_modules` first.
- [x] **B3.** `host/host.ts` holds a module comment saying Story 9.1 builds the host-page script here under AD-19, and `export {};`. It imports nothing.
- [x] **B4.** `npm run check` exits 0, reporting 0 errors and 0 warnings (outside a terminal it prints `COMPLETED … 0 ERRORS 0 WARNINGS`). `npm run build` exits 0 and writes `dist/` as "The build" describes.
- [x] **B5.** Build twice from a clean `dist/` into two scratch copies and compare: `diff -r` prints nothing.
- [x] **B6.** Serve `dist/` locally (`npx --no-install vite preview`) and open each entry in a browser with DevTools. Confirm: no request leaves the origin, the console shows no load error, and the ground is the one "The build" assigns (app and embed `rgb(74, 46, 48)`, console `rgb(249, 243, 232)`). Record what was seen in the Debug Log.
- [x] **B7.** Commit: "Story 2.7 group B: the web codebase, its tokens and its lockfile".

### Group C — fonts, icons and licences (AC 3; decisions 12, 13)

- [x] **C1.** Fetch the three WOFF2 files from the paths, tags and commit in fact 7, with `curl -fsSL` from `https://raw.githubusercontent.com/<owner>/<repo>/<ref>/<path>` into `web/theme/fonts/`. Rename only Fraunces' file, to `Fraunces-VF.woff2`. Check each byte count against fact 7.
- [x] **C2.** Fetch `OFL.txt` (Fraunces, same commit) and `LICENSE.md` (each Adobe repository, same tag) into `web/public/licences/` under the names "The theme" gives. Copy `node_modules/@phosphor-icons/core/LICENSE` to `web/public/licences/LICENSE-Phosphor.txt`.
- [x] **C3.** Write `web/theme/fonts/README.md` (file, upstream, tag or commit, path, SHA-256 from `shasum -a 256`) and `web/theme/fonts.css`. Import `fonts.css` from each `main.ts`.
- [x] **C4.** Write `web/theme/icons/icons.ts` and `Icon.svelte`. `npm run check` passes with them.
- [x] **C5.** In a scratch copy of `App.svelte` (not committed), render each of the four icons once, load it in the preview, and confirm each draws at 1em in the text colour, with `aria-hidden`. Record it in the Debug Log, then restore `App.svelte`.
- [x] **C6.** Rebuild. `dist/assets/` holds exactly three `.woff2` files. In the preview, `await document.fonts.load('1em "Fraunces"')`, `'1em "Source Serif 4"'` and `'1em "Source Sans 3"'` each resolve to a loaded face, and every request stays on the origin. The roots render no text, so a font is not fetched until asked for.
- [x] **C7.** Before committing, stage the new font and licence files and run the boundary gate as CI does: `go build -o "$SCRATCH/boundary" ./cmd/boundary && "$SCRATCH/boundary" ..` from `server/`. It prints 0 unallowed hits.
- [x] **C8.** Commit: "Story 2.7 group C: self-hosted fonts, icons and their licences".

### Group D — the copy, the embed and the tests (AC 1 to 6; decisions 5, 7, 9, 15 to 17)

- [x] **D1.** Write `ci/copy-web.sh` (mode 755) and run it. Write `server/transport/web/embed.go`. Add `server/transport/web/static/** -text` and `web/public/licences/** -text` to `.gitattributes`.
- [x] **D2.** Write `server/core/theme_test.go` and the `server/transport/web/` tests in "The tests" tables. From `server/`, `go test ./core/ ./transport/web/` passes; `go test -list . ./transport/web/ | grep -c '^Test'` prints `14`; `go test -list . ./core/ | grep -c -e Luminance -e ContrastRatio -e Thresholds -e TokensAreDesignMD -e TextAndControlPair -e HandoffPairs` prints `6`.
- [x] **D3.** `go vet ./...` and `gofmt -l .` print nothing. The seam check prints "all 19 seam assertions pass".
- [x] **D4.** Commit: "Story 2.7 group D: the embedded copy and its tests".

### Group E — the required check (AC 1; decision 6)

- [x] **E1.** Add the `web` job to `.github/workflows/ci.yml` as "CI" describes, after `pack` and before the gate, with its comment block, and add `web` last in the gate's `needs:`.
- [x] **E2.** Append, as the file's last row, `web<TAB>the web build, run on Linux from the lockfile, equals the committed copy in server/transport/web/static<TAB>AD-19; AD-28; Consistency Conventions` to `ci/required-checks.tsv`.
- [x] **E3.** In `server/cmd/requiredchecks/workflow_test.go`, add `web` to `checkingLines` with the seven lines "CI" lists, and to `timeouts` at 10. In `requiredchecks_test.go`, append `web` last to the job list (`TestTheRealFileLoads` compares the order, `:343-354`), add the web check to the comment that names the checks (`:17-18`), and rename every count word: `theEleven` → `theTwelve`, `elevenRows` → `twelveRows`, "the eleven jobs" → "the twelve jobs", "11 of 11" → "12 of 12", "10 of 11" → "11 of 12", and every comment that counts the jobs. Then `git grep -n -i -P 'eleven|11 of 11|10 of 11' -- server/cmd/requiredchecks; echo "exit $?"` prints nothing and exit 1.
- [x] **E4.** `go test ./cmd/requiredchecks/` passes. Run actionlint on the workflow if it is installed, and record whether it was.
- [x] **E5.** Commit: "Story 2.7 group E: the web job joins the required checks".

### Group F — scans and proofs (AC 1, 6)

- [x] **F1.** Add `@sveltejs/vite-plugin-svelte`, `svelte-check`, `typescript` and `@phosphor-icons/core` to `TestThePinnedStackIsNotForbidden`'s list (`server/cmd/denyscan/denyscan_test.go:735-740`). `go test ./cmd/denyscan/ -run TestThePinnedStackIsNotForbidden` passes.
- [x] **F2.** `(cd server && go run ./cmd/denyscan ..); echo "exit $?"` prints exit 0 on the tree with `web/package-lock.json` and the embedded copy in it. If any row matches a real package or the built bundle, stop: that is the owner's question, never a narrowed row (`ci/forbidden-dependencies.tsv:8-10`).
- [x] **F3.** Plant `"@sentry/browser": "8.0.0"` in `web/package.json`'s devDependencies (unstaged): denyscan exits 1 naming `@sentry/` at `web/package.json`. Remove it. Plant `gtag(` at the end of one file under `server/transport/web/static/assets/`: denyscan exits 1 naming that file. Restore it.
- [x] **F4.** `(cd server && go run ./cmd/denyscan -history HEAD -exclude "$BASE" ..); echo "exit $?"`, with `BASE` the merge of this story's ready-for-dev PR, prints exit 0.
- [x] **F5.** The boundary gate on the staged tree prints 0 unallowed hits; it is the check for the font bytes. The forms scan, using the archive's forms file (`git config --get scaffold.archive`), runs with `git grep -I` (text files only) over every new tracked text file and this file, and finds nothing, after a plant in a scratch copy proves it fires once.
- [x] **F6.** Run the mutation table below by a script in a scratch worktree reset to the tip. Record each row's (a) and (b) in the Debug Log.
- [x] **F7.** Commit: "Story 2.7 group F: the pinned stack, and the record of the scans".

### Group G — the record

- [x] **G1.** README: a "Web" section under the prerequisites (Node 24, npm), and under "Test" the commands `cd web && npm ci && npm run check && npm run build && ../ci/copy-web.sh`. Its own commit.
- [x] **G2.** `deferred-work.md`: close dw:124 for the web; amend dw:125 to say 2.7 added no route; add the Owed items below.
- [x] **G3.** Push; the PR's CI run shows the `web` job passing and the gate printing "12 of 12 required checks passed". Record the run.
- [x] **G4.** Fill in the Dev Agent Record, and set Status to `review`.

### Review Findings

Code review of 5 October 2026, over f37b4c9..874a273 (PR #145, merged before the review). Three layers ran: a reviewer of the diff alone, an edge-case hunter with the tree, and an acceptance auditor against this file. They raised 55 findings, which merge to 33. 22 are patched in commit 7d5403e, 2 deferred, 9 dismissed. The owner asked for every recommended change to be applied without a question, so nothing was put as a decision.

- [x] [Review][Patch] copy-web.sh could delete both copies between its `rm` and `mv`. The old copy is now moved aside, the new one renamed in, and only then is the old one removed; the trap puts it back on any failure. Checked by hand: an unreadable `dist/licences` made the copy fail, and the old copy stayed whole with no `.new` or `.old` left [ci/copy-web.sh:24]
- [x] [Review][Patch] The web job's status could not see ignored files: the root `.gitignore` reaches `static/` (`*.test`, `.DS_Store`, `dist/`, `build/`). The status line now passes `--ignored`, which updates the pinned line, and the job's comment says why [.github/workflows/ci.yml:465]
- [x] [Review][Patch] A `>` inside a quoted value ended the tag early (`<img alt="x>" onerror=…>`), an attribute after `/` was missed (`<svg/onload=…>`, `<p/style=…>`), and `src` inside another value read as a source (`<script nonce="a src=b">`). Tags are now read past quoted values, and attributes are matched with their values emptied [server/transport/web/site_test.go:56]
- [x] [Review][Patch] The script and style checks read only `.html`. They now read `.svg` too. The `data:` check reads `.html`, `.svg`, `.css` and `.js`, in any case. The origin check reads `.html`, `.svg`, `.js`, `.css`, `.json` and `.webmanifest` [server/transport/web/site_test.go:30]
- [x] [Review][Patch] The site's `assets/` accepted any file and `licences/` any file. `assets/` now holds only `.js`, `.css` and `.woff2`, and `licences/` only `.md` and `.txt` [server/transport/web/site_test.go:TestTheSiteHoldsTheThreeEntries]
- [x] [Review][Patch] The origin check was case-sensitive and web-only. It now matches `http`, `https`, `ws` and `wss` in any case, with slashes plain or escaped as a JavaScript string writes them. The protocol-relative check adds `srcset`, `action`, `formaction`, `poster`, `data`, CSS `@import`, and a JavaScript string starting `//` [server/transport/web/site_test.go:130]
- [x] [Review][Patch] The plant test gains thirteen plants, one per new form above; 17 in all [server/transport/web/site_test.go:TestTheSiteChecksCatchAPlant]
- [x] [Review][Patch] The reduced-motion check read property names, not values, and "declares the motion tokens" was met by a `var()` use. It now requires `transition-duration` and `animation-duration` at `.01ms !important`, `--motion-press-scale:1` as a whole value, and a declaration of `--motion-duration-standard` [server/transport/web/site_test.go:reducedMotion]
- [x] [Review][Patch] The literal-colour scan missed `hwb(`, `lab(`, `lch(`, `oklab(`, `oklch(`, `color(` and `color-mix(`, and skipped `.js` files. Both are fixed, with a plant per form. Named colours stay a review point (decision 11) [server/transport/web/source_test.go:52]
- [x] [Review][Patch] The style-attribute scan missed `style = "…"` and source `.html` files [server/transport/web/source_test.go:84]
- [x] [Review][Patch] The host scan missed an import after `;`, `import (`, `import.meta`, `importScripts(`, `new Worker(` and `new SharedWorker(`, and read only three extensions. It now reads every file under `web/host/`, with a plant per form [server/transport/web/source_test.go:143]
- [x] [Review][Patch] The lockfile test let a range or an override in `optionalDependencies`, `peerDependencies` or `overrides` pass. It now refuses those fields [server/transport/web/source_test.go:TestTheWebLockfilePinsEveryPackage]
- [x] [Review][Patch] `.npmrc` was checked for the line, not the effective value, so a later `ignore-scripts=false` would win. It now holds exactly the three settings. The lines are trimmed, so a CRLF checkout reads the same [server/transport/web/source_test.go:TestTheWebLockfilePinsEveryPackage]
- [x] [Review][Patch] The lockfile test held the Linux bindings only. It now holds `@rolldown/binding-darwin-arm64` and `lightningcss-darwin-arm64` too, for a developer's `npm ci` on Apple silicon [server/transport/web/source_test.go:TestTheWebLockfilePinsEveryPackage]
- [x] [Review][Patch] The `tokens.css` reader read the first `:root {` to the first `}` and skipped any line it could not read. The file must now be, comments aside, one `:root` block of one declaration per line. Any other line fails, upper-case names included [server/core/theme_test.go:cssTokens]
- [x] [Review][Patch] The DESIGN.md parser had several gaps. It took a key with an unbalanced quote, and a quoted key before a bare number. It read a column-0 `#` line or a tab-indented line as a block header. It read a one-line block as empty, ignored an unknown block, and never checked an alias's target. Each now fails, naming the line [server/core/theme_test.go:designTokens]
- [x] [Review][Patch] The roots carried `.root { min-height: 100vh }`, which the design does not give them. This made three per-entry stylesheets, made row 8's plant a second `<style>`, and used `100vh`. The roots are now the bare ground element the design describes [web/app/App.svelte:1]
- [x] [Review][Patch] `tsconfig.json`'s `include` left the build's own configs unchecked. It now includes `vite.config.ts` and `svelte.config.js`, and `svelte-check` reads 141 files with 0 errors and 0 warnings [web/tsconfig.json:16]
- [x] [Review][Patch] The README had no "Web" section, its Node wording missed the `<25` bound, and it did not say what to do when the job is red on a copy built elsewhere [README.md]
- [x] [Review][Patch] The File List miscounted `assets/`. It now reads eight files after the patches, and the static count is 16 [this file]
- [x] [Review][Patch] Row 23's record said "line 5", a zero-based index. It means the job's sixth `run:` line, the check [this file]
- [x] [Review][Patch] G3, G4, the status and the Change Log were left open by the merge before the review [this file]
- [x] [Review][Defer] Four role pairs below AA are forbidden by DESIGN.md only in prose: `fg-muted` on `bg-alt` (4.41:1) and on `bg-card` (4.14:1), and `fg-2-dark` (3.83:1) and `fg-muted-dark` (4.36:1) on `bg-card-dark`. The pair table checks the pairs the contract prescribes; a component that puts a role on the wrong ground is the first surface's to check [server/core/theme_test.go:themePairs] — deferred to 2.8 and each surface's first screen
- [x] [Review][Defer] A `style` key passed through a spread is set as an attribute and not seen by the source scan [server/transport/web/source_test.go:84] — deferred to 5.9, the first surface that spreads props

Dismissed (9):
- The pair table written by hand (decision 9's recorded cost).
- Named colours (decision 11's).
- `#add`-shaped anchors flagged (a trap this file names).
- The spine pins keyed on literals, not read from the spine (the testing standard).
- `MeetsContrast` never rounding: no `#rrggbb` pair computes to exactly 4.5 or 3.0.
- Svelte compiling a template's style into JS (the source scan holds it).
- `100vh` on mobile (gone with the roots' style).
- The `package.json` name and the `#root` guard (recorded calls).
- `--motion-press-scale:1.05` reading as `1` (fixed by the whole-value match).

**The mutation table after the patches.** The table was re-run by a script in a scratch worktree reset to 7d5403e. The row texts above are 874a273's; where a patched test moved a neutering, the script follows the code. Seven rows cover the new guards:
- row 32: two declarations on one `tokens.css` line;
- row 33: an unknown block in DESIGN.md;
- row 34: `ignore-scripts=false` appended to `.npmrc`;
- row 35: an `overrides` field;
- row 36: an ignored file in the build, run through the job's lines, with (b) dropping `--ignored`;
- row 37: a reduced-motion duration of 1s;
- row 38: the darwin-arm64 binding removed.

38 of 38 held:
  - row 1: (a) red ['TestRelativeLuminance'] | (b) green | HELD
  - row 2: (a) red ['TestContrastRatio', 'TestTheHandoffPairsFailTheCheck'] | (b) green | HELD
  - row 3: (a) red ['TestTheThresholdsAreAA'] | (b) green | HELD
  - row 4: (a) red ['TestTheHandoffPairsFailTheCheck', 'TestTheThresholdsAreAA'] | (b) green | HELD
  - row 5: (a) red ['TestEveryTextAndControlPairMeetsAA', 'TestTheTokensAreDesignMD'] | (b) green | HELD
  - row 6: (a) red ['TestTheTokensAreDesignMD'] | (b) green | HELD
  - row 7: (a) red ['TestTheTokensAreDesignMD'] | (b) green | HELD
  - row 8: (a) red ['TestNoSourceWritesALiteralColour'] | (b) green | HELD
  - row 9: (a) red ['TestNoTemplateCarriesAStyleAttribute'] | (b) green | HELD
  - row 10: (a) red ['TestTheSiteRunsNoInlineScript'] | (b) green | HELD
  - row 11: (a) red ['TestTheSiteNamesNoOtherOrigin'] | (b) green | HELD
  - row 12: (a) red ['TestTheSiteHoldsTheThreeEntries', 'TestTheSiteInlinesNoAsset'] | (b) green | HELD
  - row 13: (a) red ['TestEveryEntryCarriesTheReducedMotionRule'] | (b) green | HELD
  - row 14: (a) red ['TestEveryFontIsPinnedToItsSource'] | (b) green | HELD
  - row 15: (a) red ['TestEveryFontAndIconHasItsLicenceInTheSite'] | (b) green | HELD
  - row 16: (a) red ['TestTheHostScriptImportsNothing'] | (b) green | HELD
  - row 17: (a) red ['TestTheSpinePinsAreThePackageVersions', 'TestTheWebLockfilePinsEveryPackage'] | (b) green | HELD
  - row 18: (a) red ['TestTheWebLockfilePinsEveryPackage'] | (b) green | HELD
  - row 19: (a) red ['TestTheWebLockfilePinsEveryPackage'] | (b) green | HELD
  - row 20: (a) red ['TestTheWebLockfilePinsEveryPackage'] | (b) green | HELD
  - row 21: (a) red ['TestTheSiteChecksCatchAPlant'] | (b) green | HELD
  - row 22: (a) red ['TestTheSiteChecksCatchAPlant'] | (b) green | HELD
  - row 23: (a) job failed at its run line 6 (M server/transport/web/static/assets/legacy-DHuCL53v.css) | (b) green | HELD
  - row 24: (a) red ['TestEveryJobIsARequiredCheck'] | (b) green | HELD
  - row 25: (a) red ['TestEveryJobRunsItsCheck'] | (b) green | HELD
  - row 26: (a) red ['TestEveryActionIsPinnedToACommit'] | (b) green | HELD
  - row 27: (a) red ['TestEveryJobRunsItsCheck'] | (b) green | HELD
  - row 28: (a) red ['TestTheSiteCarriesNoInlineStyle'] | (b) green | HELD
  - row 29: (a) red ['TestEveryFontAndIconHasItsLicenceInTheSite'] | (b) green | HELD
  - row 30: (a) red ['TestTheTokensAreDesignMD'] | (b) green | HELD
  - row 31: (a) red ['TestTheWebLockfilePinsEveryPackage'] | (b) green | HELD
  - row 32: (a) red ['TestEveryTextAndControlPairMeetsAA', 'TestTheHandoffPairsFailTheCheck', 'TestTheTokensAreDesignMD'] | (b) green | HELD
  - row 33: (a) red ['TestTheTokensAreDesignMD'] | (b) green | HELD
  - row 34: (a) red ['TestTheWebLockfilePinsEveryPackage'] | (b) green | HELD
  - row 35: (a) red ['TestTheWebLockfilePinsEveryPackage'] | (b) green | HELD
  - row 36: (a) job failed at its run line 6 (!! server/transport/web/static/x.test) | (b) green | HELD
  - row 37: (a) red ['TestEveryEntryCarriesTheReducedMotionRule'] | (b) green | HELD
  - row 38: (a) red ['TestTheWebLockfilePinsEveryPackage'] | (b) green | HELD

## Guards made to fail on purpose — the mutation table

The rules are 2.6's (2-6:839-844): **(a)** mutates the product, and every test the row names must go red, and nothing else. **(b)** keeps the mutation and neuters every named guard with a constant-false condition, never by deleting code; the run must then go green. Build after each. A row marked "rebuilt" runs `npm run build && ../ci/copy-web.sh` from `web/` after the mutation and before the tests. Go rows run `go test ./core/ ./transport/web/ ./cmd/requiredchecks/` from `server/`. Where a site test and `TestTheSiteChecksCatchAPlant` share a check function, (b) neuters at the site test's call, never inside the shared function. A table-driven case is neutered by its subtest name.

| # | (a) Mutation | Expected red | (b) Neutering |
|---|---|---|---|
| 1 | `RelativeLuminance`'s threshold 0.04045 → 0.045 (channel 11 crosses it; no theme colour has an `0b` channel) | `TestRelativeLuminance` | its `#0b0b0b` subtest |
| 2 | `ContrastRatio` drops the `+0.05` from both terms | `TestContrastRatio`; `TestTheHandoffPairsFailTheCheck` | the 21 and 9.9361 assertions; the three control subtests that now pass |
| 3 | `MeetsContrast` uses `>` | `TestTheThresholdsAreAA` | its two "meets at exactly the minimum" assertions |
| 4 | `MinTextContrast` 4.5 → 4.3 | `TestTheThresholdsAreAA`; `TestTheHandoffPairsFailTheCheck` | the constant's 4.5 literal comparison; the two text-pair subtests at 4.36 and 4.41 |
| 5 | `tokens.css`: `--fg-muted-card-dark: var(--accent-200)` | `TestTheTokensAreDesignMD`; `TestEveryTextAndControlPairMeetsAA` | the value comparison; that pair's subtest |
| 6 | `tokens.css` drops `--motion-duration-press` | `TestTheTokensAreDesignMD` | its "every key has a property" assertion and its value comparison |
| 7 | `tokens.css` adds `--extra: 1px` | `TestTheTokensAreDesignMD` | its "no other property" assertion |
| 8 | `App.svelte` gains `<style>.x { color: #fdf9f1; }</style>` | `TestNoSourceWritesALiteralColour` | its tree assertion (the plant subtests stay) |
| 9 | `App.svelte`'s root element gains `style="color: var(--fg-1)"` | `TestNoTemplateCarriesAStyleAttribute` | its tree assertion (the plant subtest stays) |
| 10 | `app/index.html` gains `<script>window.x=1</script>` (rebuilt) | `TestTheSiteRunsNoInlineScript` | its call's result |
| 11 | `console/index.html` gains a `<link rel="stylesheet">` to a font CDN's `https://` address (rebuilt) | `TestTheSiteNamesNoOtherOrigin` | its call's result |
| 12 | `build.assetsInlineLimit` → 1,000,000 (rebuilt) | `TestTheSiteInlinesNoAsset`; `TestTheSiteHoldsTheThreeEntries` | the `data:` call's result; the `.woff2` count |
| 13 | `base.css` loses its reduced-motion block (rebuilt) | `TestEveryEntryCarriesTheReducedMotionRule` | its `@media` assertion and the three assertions on the block |
| 14 | one byte of `Fraunces-VF.woff2` changed | `TestEveryFontIsPinnedToItsSource` | the digest comparison |
| 15 | `public/licences/LICENSE-Phosphor.txt` deleted (rebuilt) | `TestEveryFontAndIconHasItsLicenceInTheSite` | its read of the source file and its "site lacks" assertion, for that name |
| 16 | `host/host.ts` gains `import { mount } from 'svelte';` | `TestTheHostScriptImportsNothing` | its tree assertion (the plant subtests stay) |
| 17 | `package.json`: `"svelte": "^5.57.1"` | `TestTheWebLockfilePinsEveryPackage`; `TestTheSpinePinsAreThePackageVersions` | the exact-version assertion and the root-devDependencies comparison; the svelte case |
| 18 | `package-lock.json`: one package's `integrity` removed | `TestTheWebLockfilePinsEveryPackage` | the integrity assertion |
| 19 | `package-lock.json`: the `node_modules/@rolldown/binding-linux-x64-gnu` entry removed | `TestTheWebLockfilePinsEveryPackage` | the Linux-binding assertion |
| 20 | `.npmrc` loses `ignore-scripts=true` | `TestTheWebLockfilePinsEveryPackage` | the `.npmrc` assertion |
| 21 | the inline-script check always reports clean | `TestTheSiteChecksCatchAPlant` | its inline-script subtest |
| 22 | the origin check skips `.html` files | `TestTheSiteChecksCatchAPlant` | its origin subtest |
| 23 | one byte of a file under `server/transport/web/static/assets/` changed, committed in the scratch worktree | the `web` job's last line, run locally after the job's other lines | that line replaced by `true` |
| 24 | `web` dropped from the gate's `needs:` | `TestEveryJobIsARequiredCheck` | its comparison |
| 25 | the `web` job's `npm run check` line replaced by `echo` | `TestEveryJobRunsItsCheck` | its comparison |
| 26 | setup-node's `uses:` pinned to `@v7.0.0` | `TestEveryActionIsPinnedToACommit` | its pattern assertion |
| 27 | setup-node's `package-manager-cache: false` removed | `TestEveryJobRunsItsCheck` | its comparison |
| 28 | `app/index.html` gains `<style>body{}</style>` (rebuilt) | `TestTheSiteCarriesNoInlineStyle` | its call's result |
| 29 | `build.license` removed from `vite.config.ts` (rebuilt) | `TestEveryFontAndIconHasItsLicenceInTheSite` | its read of `licences/bundled.md` and its `## svelte - 5.57.1 (MIT)` line assertion |
| 30 | DESIGN.md, in the scratch worktree only, gains the line `  ease-out: fast` inside `motion:` | `TestTheTokensAreDesignMD` | its unknown-line `t.Fatalf`, wrapped in `if false` |
| 31 | `package-lock.json`: one entry's `resolved` points to a host other than the npm registry | `TestTheWebLockfilePinsEveryPackage` | the `resolved` assertion |

**Notes on the table.**
- A row whose (a) fails more than it names is a wrong row, never a pass. Fix the row or the fixture, and record which.
- Row 11's address is assembled in the scratch tree only; the committed file names no font CDN. The reduced-motion test reads only `/assets/` links, so it stays green on row 11.
- Row 30 edits the contract in the scratch worktree only; the committed contract changes only by changeset.
- Row 23 is the check AC 1 asks for, made to fail. It runs in the scratch worktree because the line reads git's view of the committed copy.

## Dev Notes

### Governing documents, read at these versions

- The spine at 7af6451: the layer table (spine:38-47), AD-19 (spine:206-210), AD-22 (spine:224-228), AD-28 (spine:260-264), the Consistency Conventions (spine:266-284), the Stack table (spine:286-319).
- The UX contract as amended in this commit: DESIGN.md's front matter (DESIGN:11-122), Colors (DESIGN:135-150), Typography (DESIGN:152-157), Components (DESIGN:180-194); EXPERIENCE.md §2 and §6 (EXPERIENCE:22-32, :185-189).
- epics:675-690 (2.7), :216-234 (UX-DR rows), :692-707 (2.8), :751-766 (3.2), :1168-1183 (5.9), :1618-1631 (9.1).
- The archived PRD: FR-1 (prd:146), FR-47 (prd:503), FR-58 (prd:570-583), FR-63 (prd:612), NFR-5 (prd:1037), G-4 (prd:1076).

### What this story is, and is not

It is the codebase, its build and copy, the theme as custom properties, the fonts and icons with their licences, and the tests that hold them. It is not a screen, a route, a header, an origin, a service worker, a manifest, a lexicon check, an operator override, or a shell change. Each of those is named under Owed.

### Traps

- **`go:embed` drops `.` and `_` files without `all:`**, and fails on a directory with no embeddable file. The committed build is the directory's content, so no placeholder is needed; never commit an empty `static/`.
- **The lockfile and the Linux bindings.** npm can leave other platforms' optional bindings out of a lockfile written over an existing `node_modules` (npm/cli#4828). `TestTheWebLockfilePinsEveryPackage` holds the Linux entries.
- **macOS builds and Linux checks.** Rolldown and Lightning CSS run as native binaries per platform. The `web` job is the cross-platform proof; B5 is the same-platform proof. If the job is red on a clean push, diff the two builds before suspecting anything else.
- **Svelte's error links grow with the features used.** An icon render added `async_derived_orphan` to the trial's bundle. The origin check allows the prefix, not a list of codes.
- **Two absolute URLs Svelte can bring later.** `hydrate()` carries the bare `https://svelte.dev/e/` prefix (`client/render.js:128`), and an `xlink:` attribute brings `http://www.w3.org/1999/xlink` (`dom/operations.js:299`). Neither is in 2.7's bundle. A surface that brings one adds it to the check's literals with its reason.
- **No `#` followed by hex-like characters in a comment under `web/`.** An issue reference such as npm/cli `#4828` matches the literal-colour scan. Write "issue 4828".
- **A `style=` attribute is an inline style**, even in a Svelte template, and a `style` key passed through a spread becomes `setAttribute('style')`. Use classes and `style:--name` directives.
- **`{@html}` in `Icon.svelte`** takes only the closed map's strings, which are files from a pinned package. Never pass it anything else.
- **CSS `url()` inside `fonts.css` must stay relative** so Vite hashes and copies the file.
- **The shared chunk.** The theme's CSS lands in a chunk every entry links (`assets/legacy-<hash>.css` in the trial), so the reduced-motion test joins an entry's stylesheets rather than reading one named file.
- **The `test` job runs from `server/`.** `core` tests reach the sources at `../../web/` and `transport/web` tests at `../../../web/`. A test that cannot find a file it reads fails, never skips.
- **`npm run check` reads `host/` too.** `tsconfig.json` includes it.
- **`setup-node` reads `web/.node-version` from the workspace root.** The job's `defaults: run: working-directory: web` applies to `run:` steps only.
- **Counting words.** 2.4's review found `eightRows` left behind after a rename. E3's scan exists for that.

### Testing standards

- Every test that reads a file fails when the file is missing.
- Every absence test has a control: each site check, the literal-colour scanner, the style-attribute scanner and the host scanner carry a planted case that must be found.
- Pins are keyed on literals (the three spine versions, the four allowed URLs, the font digests, the licence names), never on a constant the product also reads.
- The whole mutation table is re-run after any review patch.

### Previous story intelligence

- 2.6: the copy-and-staleness pattern, `.gitattributes -text` for byte-exact copies, and `all:` for dot-files (2-6:491-492, :923). 2.6 decision 1: "Each later asset (web, protocol) chooses its own copy inside its own node" (2-6:1055).
- 2.5 and 2.6: a new required check is one commit across five files, and every count word is renamed (2-5:403; 2-6:953).
- 2.6b: run the mutation table by a script that requires the failing set to equal the row's named set exactly; neuter `if init; cond` after the `;`; neuter the later of repeated anchors first.
- 1.8: the boundary gate reads binaries, and short seeds have matched font bytes before (1-8:19, :78). Run it on staged files before committing fonts.

### Git intelligence

The last five commits are 2.6 and 2.6b. Each story ran as three PRs: ready-for-dev (the story, sprint status and any approved changeset), development, and code review. A source and its embedded copy changed in the same commit.

### Project Structure Notes

- `web/` is new at the repository root, where the spine's tree puts it (spine:369).
- `server/transport/web/` is a new package in the `transport` node. It imports only the standard library.
- `ci/copy-web.sh` sits beside `ci/copy-pack.sh`.

### References

- [Source: epics.md:675-690] Story 2.7.
- [Source: docs/decisions/CHANGESET-ux-contract-2026-10-05.md] Rulings 1 to 7, applied.
- [Source: docs/decisions/CHANGESET-web-toolchain-2026-10-05.md] The Stack rows, for the read.

## Owed to later stories

- **Story 2.8.** Mounts the console's files from `transport/web.Static()` on the `console.` origin, with its headers (`frame-ancestors 'none'` and the rest of its policy), and adds its routes to assertion 10's list (dw:125). Its tabs are the first use of `Icon`.
- **Story 2.9.** The image build runs `npm ci`, `npm run build` and `ci/copy-web.sh`, or checks the copy, before `go build`, as it does for the pack (2-6:978). If the new template repository does not carry `_bmad-output/`, `TestTheTokensAreDesignMD` and Android's parity tests need the contract's new home.
- **Story 3.1.** The lexicon check reads the three titles and every later built string.
- **Story 3.2.** Decides which tokens an operator's colours set. DESIGN.md's components name primitives (the session button's `accent-200`), so the mapping must reach them too. Its pair check calls `core.ContrastRatio` and `core.MeetsContrast`.
- **Story 5.9.** Mounts the app with its policy; adds the manifest and service worker. Its first Svelte transition takes its duration from `--motion-*` and zeroes it under `prefersReducedMotion` from `svelte/motion` (fact 11). The bottom nav's labels sit on a translucent fill (`fill-dark`); their contrast is measured over the composited colour, and a pair joins decision 9's table. The paper-grain overlay, if used, is a `data:` image and needs `img-src data:` in its policy (DESIGN:170). If its policy ever requires Trusted Types, Svelte's `{@html}` needs a named policy.
- **Story 9.1.** Builds `host/` to a stable file name, mounts the embed with its framing allow-list, and keeps the host script import-free.
- **Epic 10.** The shells gain the five new roles, the motion tokens by name, and the 12px disclosure eyebrow; iOS draws it at 10.5px today (`ios/Mentor/DesignSystem/Tokens.swift:139-141`). Android's `TokenParityTest` checks the new roles once they are mirrored.
- **Node 26.** Node 26 becomes the active LTS on 28 October 2026. Moving `.node-version` and `engines` is a one-line change and a rebuild, recorded with the Stack row.

## Owner rulings taken at the read — 5 October 2026

- **Ruling 8, option A.** Embed only. `transport/web.Static()` holds the build and nothing is mounted; 2.8, 5.9 and 9.1 each mount their surface with its own policy and routes.
  - Rejected: serving all three entries now on one origin under one policy (B).
- **Ruling 9, option A.** Vite's `build.license` writes every bundled dependency's licence to `licences/bundled.md`, served beside the font and icon licences.
  - Rejected: a notices file in the repository only (B); no notice (C).
- **CHANGESET-web-toolchain-2026-10-05** is approved and applied: the Stack table gains Node.js 24.21.0, @sveltejs/vite-plugin-svelte 7.3.1 and svelte-check 4.7.6. Its checks print 1 and 1.
- **The eighteen engineering decisions are endorsed as one batch.**
- **The titles** are `App`, `Embed` and `Console`, in sentence case. The owner chose them over the lowercase proposal.

Rulings 1 to 7, on the UX contract, were taken earlier the same day, before this story was created (CHANGESET-ux-contract-2026-10-05).

## For the owner's read — two rulings, one changeset, eighteen decisions

Retained as put.

### (a) The rulings, one at a time

**Ruling 8. Does 2.7 serve the built files, or only embed them?** The user story says the files are ones "the instance serves" (epics:678). The acceptance text asks only that a build step copy them into the embed directory and that CI check the copy (epics:685). Architecture ruling 5 has the Go binary serve them from embedded assets, and says nothing about when. AD-19 gives each surface its own policy: the console on its own origin with `frame-ancestors 'none'`, the web app forbidding framing, the embed framable only by the configured hosts (spine:210). No origin, host list or header exists in the tree (fact 15).

- **Option A (recommended): embed only.** `transport/web.Static()` holds the build; nothing is mounted. Story 2.8 mounts the console on its origin with its headers, 5.9 the app, 9.1 the embed, each adding its routes to the seam check's list.
  - **Cost:** after 2.7 a deployed instance still serves no page; the first page appears at 2.8.
- **Option B: serve now, on the instance's one origin.** 2.7 adds a static handler in `transport` for all three entries under one strict policy, with `frame-ancestors 'none'` on every entry, and adds its routes to assertion 10.
  - **Cost:** 2.8 has to split the handler by origin and set the console's own policy, and 9.1 has to loosen the embed's framing to its allow-list.

**Ruling 9. How does the site carry the notices of the code it bundles?** The built JavaScript holds Svelte's runtime, MIT, and will hold Phosphor's icons, MIT, once a surface draws one (fact 16). The MIT licence asks that its notice be included "in all copies or substantial portions of the Software". The record is silent on third-party notices for the web bundle; the fonts and icons have their own licence files under AC 3.

- **Option A (recommended): Vite writes them into the site.** `build.license` writes every bundled dependency's licence to `licences/bundled.md`, served beside the font and icon licences. The test requires the file and that it names `svelte`.
  - **Cost:** one more file in the site, regenerated by every build. In the trials it was 1.23 kB, deterministic, and listed `svelte - 5.57.1 (MIT)`, and `@phosphor-icons/core - 2.1.1 (MIT)` once icons were drawn.
- **Option B: a notices file in the repository only.** `web/THIRD-PARTY-NOTICES.md` holds the texts, and the site carries none.
  - **Cost:** a member's browser receives the code without its notice; the file must be kept in step with the lockfile by hand.
- **Option C: no notice.**
  - **Cost:** reads the MIT condition as not reaching a minified bundle, which nothing in the record supports.

### (b) The changeset

**CHANGESET-web-toolchain-2026-10-05** adds three rows to the spine's Stack table: Node.js 24.21.0 (the web build's toolchain; npm 11 bundled), @sveltejs/vite-plugin-svelte 7.3.1, and svelte-check 4.7.6. The last two were checked in the spine's version review (archived `reviews/review-versions.md:39`, `:49`) and never entered the table. The packages are pinned by the lockfile either way (AD-28); the rows record them where the toolchain is read.

### (c) Engineering decisions to endorse as one batch

1. **npm, and Node 24.21.0 in CI.** `web/.node-version` holds `24.21.0`; `engines` allows `>=24.13.0 <25` so a developer's Node 24 runs the build. npm is the one hint in the record (archived CHANGESET-forbidden-dependencies-2026-09-29:133) and ships with Node.
   - **Cost:** Node 24 leaves active LTS on 20 October 2026 (security fixes until April 2028); the move to 26 is owed.
2. **Six devDependencies, exact, and nothing else.** svelte 5.57.1, vite 8.3.1, @sveltejs/vite-plugin-svelte 7.3.1, typescript 6.0.3, svelte-check 4.7.6, @phosphor-icons/core 2.1.1. Vite stays at the spine's 8.3.1 although 8.3.2 exists; moving it is a spine change.
   - **Cost:** none found.
3. **`.npmrc`: `ignore-scripts`, `engine-strict`, `save-exact`; setup-node with `package-manager-cache: false`, pinned.** Rolldown and Lightning CSS ship their binaries as optional dependencies, so no install script is needed. No cache: the workflow adds no caching beyond setup-go's, and the Gradle setup action was refused over the terms of its caching component (`workflow_test.go:600-601`).
   - **Cost:** about a minute of install on every run.
4. **One Vite build: three HTML inputs, `base: '/'`, no inlined assets, no modulepreload polyfill, no source maps, no split groups.** `host/` is type-checked, not built.
   - **Cost:** every surface shares one `assets/` folder; a surface served alone carries the others' files in the binary.
5. **The embed is `server/transport/web/static/`, by `//go:embed all:static`, copied by `ci/copy-web.sh` and committed, with `-text` lines in `.gitattributes`.** `transport` is HTTP delivery (spine:44).
   - **Cost:** the build is tracked as output beside its source.
6. **The staleness check is a twelfth required job that builds on Linux and requires `git status` to show the committed copy unchanged.** It is not a one-test check, so it needs no `testran` proof; its failure is a non-empty status, and a failing `git` fails its own step.
   - **Cost:** a developer on macOS who commits a build that differs on Linux sees red until the builds agree.
7. **Every test is a Go test, and the three theme tests that need `core.ContrastRatio` are `core` tests.** They read files; none needs a DOM. They run in the `test` job, which already has its proof of running. No JavaScript test runner is added. `transport` cannot import `core` (fact 3), so the pair and parity tests sit beside the function they use.
   - **Cost:** `core`'s tests read files under `web/` and `_bmad-output/`; `core`'s non-test code still does no I/O.
8. **The WCAG function lives in `core`.** Story 3.2's check of an operator's colours is a `core` check and calls it.
   - **Cost:** none found.
9. **The pair table.** Text pairs at 4.5:1; control edges, focus rings and icons at 3:1:
   - on `--bg`: `--fg-1`, `--fg-2`, `--fg-3`, `--fg-muted`, `--link`, `--link-hover` (text); `--border-control`, `--focus-ring`, and `--accent-400` for row icons (3:1);
   - on `--bg-alt` and on `--bg-card`: `--fg-1`, `--fg-2`, `--fg-3`, `--link` (text); `--border-control`, `--focus-ring` (3:1);
   - `--btn-primary-fg` on `--btn-primary-bg` and on `--btn-primary-hover` (text);
   - on `--bg-dark`: `--fg-1-dark`, `--fg-2-dark`, `--fg-muted-dark` (text); `--border-control-dark`, `--focus-ring-dark`, and `--accent-200` for the session button's fill (3:1);
   - `--btn-primary-fg-dark` on `--btn-primary-bg-dark` and on `--btn-primary-hover-dark` (text);
   - on `--bg-card-dark`: `--fg-1-card-dark`, `--fg-muted-card-dark` (text); `--border-control-dark`, `--focus-ring-dark`, and `--accent-200` for icons (3:1).
   - **Controls that must fail:** `--muted-on-dark` on `--dark-card` (4.36:1) and `--neutral-muted` on `--neutral-surface` (4.41:1) as text; `--neutral-border` on `--neutral-white` (1.27:1) as a control edge; `--accent-200` on `--dark-card` (3.83:1) as text.
   - Every ratio was recomputed; the lowest passing pair is `--border-control` on `--bg-card` at 3.22:1. `--dark-alt` carries no text in the contract, and the nav's translucent fill is owed to 5.9.
   - **Cost:** a pair DESIGN.md adds later must be added here by hand.
10. **The tokens are the five blocks, by the naming map; `components` is not tokenised.** UX-DR1's list names colours, type roles, radii, spacing and the touch minimum (epics:216), and Ruling 1 added motion.
    - **Cost:** a component's values (the halos, the shadow) are written by its story, from the tokens.
11. **"Through the semantic roles" is enforced as "no literal colour outside `tokens.css`".** DESIGN.md's components name primitives (the session button's `accent-200`), so a roles-only rule would contradict the contract.
    - **Cost:** the test does not catch a named colour (`white`); named colours are a review point.
12. **Fonts are the upstream, unmodified WOFF2 files, roman only, `font-display: swap`, pinned by SHA-256 literals in the test.** No subsetting, so Adobe's reserved name "Source" is not used for a modified font (fact 7). The fontsource packages are not used.
    - **Cost:** 805 KB of fonts against perhaps 150 KB subsetted.
13. **Icons are inline SVG from `@phosphor-icons/core`, through a closed four-icon map; none is drawn in 2.7.** Later stories add names to the map. The first surface that draws one checks it renders.
    - **Cost:** the four imports are proved only by C5's hand check until then.
14. **`base.css` holds the grounds, the focus outline and the reduced-motion rule, and nothing else.** Reduced motion uses `0.01ms` and resets `--motion-press-scale` to 1.
    - **Cost:** Svelte transitions are not reached by it; owed to 5.9 (fact 11).
15. **The three roots render no text; `lang="en"`; the titles are draft chrome copy.**
    - **Cost:** none found.
16. **The built site carries no inline script or style, no event attribute, no `data:` URI, and in its markup, scripts and styles no absolute URL other than three namespace URIs and Svelte's error pages (`https://svelte.dev/e/` and a code of `[a-z_]+`, matched whole).** Each check carries a plant. `licences/` is not read by the origin check.
    - **Cost:** a later surface that needs `data:` (the paper grain) changes the test with its policy.
17. **The lockfile test.** `package.json`'s versions are exact `x.y.z`; `package-lock.json` is version 3; its root entry's devDependencies equal `package.json`'s; every other entry has a `version`, a `resolved` URL under `https://registry.npmjs.org/` and a `sha512-` integrity, and none is a link; the entries `node_modules/@rolldown/binding-linux-x64-gnu` and `node_modules/lightningcss-linux-x64-gnu` exist; `.npmrc` holds the three lines; `.node-version` is an exact version whose major equals `engines`' major.
    - **Cost:** none found.
18. **No route, no header, no origin** (follows Ruling 8 A).
    - **Cost:** as Ruling 8 A.

### (d) Steps of your own

- **At the read.** The three titles are your copy: proposed `app`, `embed` and `console`, lowercase, as the contract's own interface labels are (EXPERIENCE:26, :153). They pass UX-DR19's register and Story 3.1 will scan them. Say if you want other words.
- **During development.** Nothing; no step needs your terminal.
- **Before any member is served.** Nothing new.

## Dev Agent Record

### Agent Model Used

Claude Opus 5.5 (claude-opus-5-5), in a worktree of its own (`$WT`), 5 October 2026.

### Debug Log References

- P1: origin/main f37b4c9 (#144). `git diff --stat 7af6451 origin/main -- server/ ci/ .github/ .gitignore .gitattributes` empty (#143 touched only the Android shell). P3: 19 seam assertions. P4: node v24.13.0, npm 11.6.2.
- A1: 3 tests; seam check 19.
- B2: lockfile v3, 73 entries, both linux-x64-gnu bindings, every resolved under registry.npmjs.org.
- B4: svelte-check "COMPLETED 89 FILES 0 ERRORS 0 WARNINGS"; build writes three index.html, assets (shared chunk legacy-<hash>.js/.css), licences/bundled.md (1.23 kB, "## svelte - 5.57.1 (MIT)").
- B5: two clean builds, diff -r empty.
- B6: vite preview, each entry loaded in the in-app browser: app and embed root `ground-dark` bg rgb(74, 46, 48) fg rgb(244, 230, 214); console `ground-alt` bg rgb(249, 243, 232) fg rgb(58, 45, 34); titles App/Embed/Console, lang en; every resource request on http://localhost:4173; no console error.
- C1: fetched at fact 7's refs; byte counts 205,500 / 429,100 / 170,188 as fact 7 states.
- C5: scratch App.svelte drew all four icons (microphone, question, user, gear) in the preview: each span aria-hidden="true", svg 16px x 16px at a 16px font size (1em), fill currentColor, computed colour rgb(244, 230, 214) equal to the text colour. Svelte error codes in the bundle rose from 7 to 8 and bundled.md gained @phosphor-icons/core, as the story foresaw. App.svelte restored (git diff empty).
- C6: dist/assets holds 3 .woff2. In the preview, document.fonts.load for Fraunces (100 900), Source Serif 4 (200 900), Source Sans 3 (200 900) each returned one face with status loaded; before the loads no font was requested; every request on http://localhost:4173.
- C7: boundary on the staged tree: 1325 files, 0 unallowed hits, self-test passed.
- D1: `ci/copy-web.sh` copied 19 files. `git ls-files --eol` shows `attr/-text` on the copy.
- D2: `go test ./core/ ./transport/web/` passes; `go test -list` counts 14 and 6. The pair test runs 36 subtests. The origin check reads seven `https://svelte.dev/e/<code>` addresses and the XHTML namespace in the committed bundle, all allowed, and no `data:` in any `.html` or `.css`.
- D3: `go vet ./...` and `gofmt -l .` print nothing; the seam check prints "all 19 seam assertions pass".
- E3: the count-word scan prints nothing (exit 1). The one other "eleventh" in the tree is in `docs/decisions/CHANGESET-pack-split-2026-10-04.md`, a dated record, and is left alone.
- E4: `go test ./cmd/requiredchecks/` passes. actionlint is not installed on this machine, so it was not run. The shape tests parse the workflow.
- F1: `TestThePinnedStackIsNotForbidden` passes with the four packages.
- F2: denyscan exit 0 (1349 tracked files).
- F3: planted `"@sentry/browser": "8.0.0"` → exit 1, `@sentry/` found at `../web/package.json:14`; planted `gtag(` at the end of the shared JS chunk under `server/transport/web/static/assets/` → exit 1, found at that file. Both restored; `git status` clean.
- F4: `denyscan -history HEAD -exclude f37b4c9 ..` → exit 0 (5 commits, 9701 added lines).
- F5: the boundary gate on the staged tree: 1349 files, 0 unallowed hits, self-test passed. The forms scan (`git grep -i -I -P -f`, a scratch copy of the archive's forms file, 14 lines) over the 64 files changed since f37b4c9, this file included, found nothing (exit 1). A literal form planted in a scratch copy of `web/host/host.ts` was found once (`host.ts:1`).
- F6: the mutation table, by a Python script in a scratch worktree reset to eaa580c before every row. The baseline was 127 top-level tests passing in `./core/ ./transport/web/ ./cmd/requiredchecks/`. Each (a) required the failing top-level set to equal the row's named set exactly, with no package failing to build; each (b) required a green run. Rebuilt rows ran `npm run build && ../ci/copy-web.sh`. Row 23 committed the mutation in the scratch tree and ran the job's six `run:` lines in order with a scratch `RUNNER_TEMP`. Row 11's address was assembled in the script only. 31 of 31 rows held:
  - row 1: (a) red ['TestRelativeLuminance'] | (b) green | HELD
  - row 2: (a) red ['TestContrastRatio', 'TestTheHandoffPairsFailTheCheck'] | (b) green | HELD
  - row 3: (a) red ['TestTheThresholdsAreAA'] | (b) green | HELD
  - row 4: (a) red ['TestTheHandoffPairsFailTheCheck', 'TestTheThresholdsAreAA'] | (b) green | HELD
  - row 5: (a) red ['TestEveryTextAndControlPairMeetsAA', 'TestTheTokensAreDesignMD'] | (b) green | HELD
  - row 6: (a) red ['TestTheTokensAreDesignMD'] | (b) green | HELD
  - row 7: (a) red ['TestTheTokensAreDesignMD'] | (b) green | HELD
  - row 8: (a) red ['TestNoSourceWritesALiteralColour'] | (b) green | HELD
  - row 9: (a) red ['TestNoTemplateCarriesAStyleAttribute'] | (b) green | HELD
  - row 10: (a) red ['TestTheSiteRunsNoInlineScript'] | (b) green | HELD
  - row 11: (a) red ['TestTheSiteNamesNoOtherOrigin'] | (b) green | HELD
  - row 12: (a) red ['TestTheSiteHoldsTheThreeEntries', 'TestTheSiteInlinesNoAsset'] | (b) green | HELD
  - row 13: (a) red ['TestEveryEntryCarriesTheReducedMotionRule'] | (b) green | HELD
  - row 14: (a) red ['TestEveryFontIsPinnedToItsSource'] | (b) green | HELD
  - row 15: (a) red ['TestEveryFontAndIconHasItsLicenceInTheSite'] | (b) green | HELD
  - row 16: (a) red ['TestTheHostScriptImportsNothing'] | (b) green | HELD
  - row 17: (a) red ['TestTheSpinePinsAreThePackageVersions', 'TestTheWebLockfilePinsEveryPackage'] | (b) green | HELD
  - row 18: (a) red ['TestTheWebLockfilePinsEveryPackage'] | (b) green | HELD
  - row 19: (a) red ['TestTheWebLockfilePinsEveryPackage'] | (b) green | HELD
  - row 20: (a) red ['TestTheWebLockfilePinsEveryPackage'] | (b) green | HELD
  - row 21: (a) red ['TestTheSiteChecksCatchAPlant'] | (b) green | HELD
  - row 22: (a) red ['TestTheSiteChecksCatchAPlant'] | (b) green | HELD
  - row 23: (a) job failed at its sixth run line, the check (M server/transport/web/static/assets/legacy-DHuCL53v.css) | (b) green | HELD
  - row 24: (a) red ['TestEveryJobIsARequiredCheck'] | (b) green | HELD
  - row 25: (a) red ['TestEveryJobRunsItsCheck'] | (b) green | HELD
  - row 26: (a) red ['TestEveryActionIsPinnedToACommit'] | (b) green | HELD
  - row 27: (a) red ['TestEveryJobRunsItsCheck'] | (b) green | HELD
  - row 28: (a) red ['TestTheSiteCarriesNoInlineStyle'] | (b) green | HELD
  - row 29: (a) red ['TestEveryFontAndIconHasItsLicenceInTheSite'] | (b) green | HELD
  - row 30: (a) red ['TestTheTokensAreDesignMD'] | (b) green | HELD
  - row 31: (a) red ['TestTheWebLockfilePinsEveryPackage'] | (b) green | HELD

### Completion Notes List

- Built as the story specifies, with Rulings 8 A and 9 A: one Vite build with three entries; the theme as custom properties; three upstream WOFF2 fonts and four licence files; the Phosphor map; the embedded copy in `server/transport/web/static/`; 3 `core` contrast tests, 3 `core` theme tests and 14 `transport/web` tests; and the twelfth required job.
- Calls made during development. The owner asked for no questions, so these were not put to them.
  - Each root component's `.root` class set `min-height: 100vh`. The code review removed it: the roots are the bare ground element the design gives them.
  - `package.json` carries `"name": "mentor-scaffold-web"` beside the fields the story lists. npm uses it to name the lockfile's root.
  - Each `main.ts` throws if the page has no `#root` element, rather than mounting into null.
  - `fonts.css` is imported from each `main.ts` in Group C, where the file is written, not in Group B, so Group B's commit builds.
  - The tokens file was generated once from DESIGN.md by a scratch script. `TestTheTokensAreDesignMD` is what holds it.
  - The site checks find tags with a case-insensitive `<[a-z][^>]*>` pattern. An event-handler attribute is matched as `\son[a-z]+\s*=`, and a protocol-relative address as a `src`/`href` value or a CSS `url(` that starts with `//`.
  - The `bundled.md` assertion splits the file on newlines and requires the exact line.
- The README gains Node under Prerequisites, the web commands and their reason under Test, and the web job under CI.
- `deferred-work.md`: dw:124 closed for the web; dw:125 records that 2.7 added no route; a "Deferred from: story 2.7" section holds the Owed list.

### File List

New:
- `ci/copy-web.sh`
- `server/core/contrast.go`, `server/core/contrast_test.go`, `server/core/theme_test.go`
- `server/transport/web/embed.go`, `server/transport/web/site_test.go`, `server/transport/web/source_test.go`
- `server/transport/web/static/` (the committed build: three `index.html`, eight files under `assets/` after the code review (three fonts, four scripts, one stylesheet), five under `licences/`)
- `web/.node-version`, `web/.npmrc`, `web/package.json`, `web/package-lock.json`, `web/tsconfig.json`, `web/svelte.config.js`, `web/vite.config.ts`
- `web/app/index.html`, `web/app/main.ts`, `web/app/App.svelte`
- `web/embed/index.html`, `web/embed/main.ts`, `web/embed/Embed.svelte`
- `web/console/index.html`, `web/console/main.ts`, `web/console/Console.svelte`
- `web/host/host.ts`
- `web/theme/tokens.css`, `web/theme/fonts.css`, `web/theme/base.css`
- `web/theme/fonts/Fraunces-VF.woff2`, `web/theme/fonts/SourceSerif4Variable-Roman.ttf.woff2`, `web/theme/fonts/SourceSans3VF-Upright.ttf.woff2`, `web/theme/fonts/README.md`
- `web/theme/icons/icons.ts`, `web/theme/icons/Icon.svelte`
- `web/public/licences/LICENSE-Fraunces.txt`, `web/public/licences/LICENSE-SourceSerif4.md`, `web/public/licences/LICENSE-SourceSans3.md`, `web/public/licences/LICENSE-Phosphor.txt`

Modified:
- `.gitattributes`
- `.github/workflows/ci.yml`
- `ci/required-checks.tsv`
- `server/cmd/requiredchecks/workflow_test.go`, `server/cmd/requiredchecks/requiredchecks_test.go`
- `server/cmd/denyscan/denyscan_test.go`
- `README.md`
- `_bmad-output/implementation-artifacts/deferred-work.md`
- `_bmad-output/implementation-artifacts/sprint-status.yaml`
- `_bmad-output/implementation-artifacts/2-7-the-web-codebase-and-the-default-theme.md`

### Change Log

- 5 October 2026 — code review: 22 patches (7d5403e), 2 deferred, 9 dismissed; 38 of 38 mutation rows held; status done.
- 5 October 2026 — G3: PR #145's run 37248252841 showed `web build and copy` passing and the gate printing "12 of 12 required checks passed"; merged as 874a273.
- 5 October 2026 — developed: Groups A to G; 31 of 31 mutation rows held; status review once the PR's CI run is green.
- 5 October 2026 — owner's read: Rulings 8 and 9 option A, CHANGESET-web-toolchain-2026-10-05 applied, all eighteen decisions endorsed, titles App, Embed, Console; status ready-for-dev.
- 5 October 2026 — drafted against 7af6451 after the owner's read of the UX contract (Rulings 1 to 7; CHANGESET-ux-contract-2026-10-05 applied); three validation rounds, three literal trials.
