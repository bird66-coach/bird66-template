# Changeset: the UX contract after the owner's read

**Date:** 5 October 2026
**Prepared by:** the dev agent, while creating Story 2.7 (`_bmad-output/implementation-artifacts/2-7-the-web-codebase-and-the-default-theme.md`, Rulings 1 to 7)
**Status:** APPLIED 5 October 2026 at Story 2.7's creation. Approved 5 October 2026 by the owner, after his read of the contract and his Rulings 1 to 7. All 14 edits are in this tree. The checks print 1, 1, 0, 0, 1 and 228. Android's `TokenParityTest` (8 tests) and `ContractLabelsTest` (2 tests) passed against the edited files, and a planted hex colour turned `TokenParityTest` red.
**Original status:** PROPOSED. Not applied.
**Authority:** the owner's approval. "Any change to a governing document is prepared as a changeset for the owner and is not edited by an agent" (FR-91, prd:736). Edits 1 to 12 are to the UX contract (`_bmad-output/planning-artifacts/ux-designs/ux-mentor-scaffold-2026-09-27/`, DESIGN.md and EXPERIENCE.md). Edits 13 and 14 are to `epics.md`. All are in this tree.

This file names no other business and not the owner (D-15; CCR-59).

## Why it exists

Story 2.7's sprint entry carried a condition: "owner reads the UX contract before this story is created". The owner read it on 5 October 2026. Seven gaps were found while preparing the story, and he ruled on each:

| Ruling | Gap | Owner's answer |
|---|---|---|
| 1 | Story 2.7 asks for "the motion tokens", but DESIGN.md's front matter has no motion key. The values are prose in EXPERIENCE.md §6. | A `motion:` block in DESIGN.md's front matter, holding EXPERIENCE.md §6's values. |
| 2 | "Never under 200ms" sits beside "press scales to 0.98 over 80ms" (EXPERIENCE.md:188, DESIGN.md:174, epics UX-DR17). | The 200ms floor governs fades and slides. Press feedback is its own 80ms token, exempt from the floor. |
| 3 | Delta 1 (muted text on the dark card uses `accent-100`) has no semantic role, and `accent-200` text on `dark-card` is 3.83:1. | Three dark-card roles. `accent-200` on the dark card is for icons only. |
| 4 | The field's focus halo (`accent-500` at 18% over cream) is about 1.33:1, below the 3:1 a focus indicator needs (WCAG 2.2, SC 1.4.11). The dark ground has no control-edge or focus role, and `border-dark` on `accent-600` is 1.46:1. | A 2px solid `focus-ring` outline with a 2px offset on every focusable control, the halo kept as decoration only, and two dark roles. `border-dark` is for dividers only. |
| 5 | The disclosure eyebrow is 10.5px in the prose (DESIGN.md:167), and the `eyebrow` token is 0.75rem (12px). | 12px. The token wins. |
| 6 | The session button's halos, the elevated card's shadow and the bottom nav's fill are literal `rgba()` values, which an operator's colours (FR-58) would not reach. | Each becomes a token at an opacity. The default renders the same. |
| 7 | DESIGN.md:178 leaves the icon set to "the first client story". | Phosphor, light weight (MIT): inline SVG on the web, and the icon font the shells already bundle. |

Each ratio in this file was recomputed from the hex values with the WCAG 2.2 relative-luminance formula (linearisation threshold 0.04045). Every ratio DESIGN.md already states was checked the same way, and all are correct.

The approved contract stays readable by the Android parity tests:
- `TokenParityTest` refuses a front-matter colour declared as a hex value it does not check, so every new role here is an alias (`'{colors.…}'`), never a new hex.
- `TokenParityTest` requires EXPERIENCE.md to contain "default 400ms, never under 200ms".
- `ContractLabelsTest` pins EXPERIENCE.md lines 26, 57, 61, 73 and 77.
- Edits 11 and 12 rewrite EXPERIENCE.md lines 188 and 189 in place, keep that phrase, and add no line.

## DESIGN.md

### Edit 1: status (the read)

`:4` and `:6`. Current:

> status: draft
> updated: 2026-09-27

New:

> status: approved
> updated: 2026-10-05 (approved at the owner's read, with CHANGESET-ux-contract-2026-10-05)

### Edit 2: dark-ground roles (Rulings 3 and 4)

After `:55` (`border-dark: '{colors.accent-500}'`) and before `btn-primary-bg-dark`, insert:

```yaml
  border-control-dark: '{colors.accent-200}'
  focus-ring-dark: '{colors.accent-100}'
  # Semantic, dark card (a card on the dark ground)
  bg-card-dark: '{colors.dark-card}'
  fg-1-card-dark: '{colors.accent-50}'
  fg-muted-card-dark: '{colors.accent-100}'
```

Ratios: `border-control-dark` is 4.67:1 on `accent-600` and 3.83:1 on `dark-card`. `focus-ring-dark` is 7.06:1 and 5.78:1. `fg-1-card-dark` is 8.14:1 on `dark-card`, and `fg-muted-card-dark` is 5.78:1.

### Edit 3: motion tokens (Rulings 1 and 2)

After the `spacing:` block (after `:96`, `touch-min: '44px'`) and before `components:`, insert:

```yaml
motion:
  duration-standard: '400ms'
  duration-floor: '200ms'
  duration-breathe: '600ms'
  duration-press: '80ms'
  press-scale: 0.98
  easing: 'cubic-bezier(0.2, 0, 0.2, 1)'
```

### Edit 4: the halos, the shadow and the nav fill follow tokens (Ruling 6)

`:98`, `components.session-button`, the two halo values. Current:

> idle-halo: '0 0 0 14px rgba(194,152,120,.12), 0 0 0 30px rgba(194,152,120,.05)'
> live-halo: '0 0 0 22px rgba(194,152,120,.09), 0 0 0 48px rgba(194,152,120,.04)'

New:

> idle-halo: '0 0 0 14px {colors.accent-200} at 12%, 0 0 0 30px {colors.accent-200} at 5%'
> live-halo: '0 0 0 22px {colors.accent-200} at 9%, 0 0 0 48px {colors.accent-200} at 4%'

`:104`, `components.card-elevated`. Current:

> shadow: '0 1px 2px rgba(46,28,30,0.04), 0 8px 24px rgba(46,28,30,0.06)'

New:

> shadow: '0 1px 2px {colors.accent-700} at 4%, 0 8px 24px {colors.accent-700} at 6%'

`:107`, `components.bottom-nav`: add two keys after `inactive-light`:

> fill-dark: '{colors.accent-700} at 50%', hairline-dark: '{colors.accent-200} at 22%'

`194,152,120` is `accent-200` and `46,28,30` is `accent-700`. "X at n%" is X with alpha n%. On the web it is `color-mix(in srgb, X n%, transparent)`, which renders the same as the old `rgba()` value.

### Edit 5: the field's focus (Ruling 4)

`:102`, `components.field`. Current:

> focus: '0 0 0 3px color-mix(in oklab, {colors.accent-500} 18%, transparent)'

New:

> focus: '{components.focus}', focus-halo: '0 0 0 3px {colors.focus-ring} at 18% (decoration only)'

After `:108` (`console-tab`), add a component:

```yaml
  focus: { outline: '2px solid {colors.focus-ring}', outline-offset: '2px', outline-dark: '2px solid {colors.focus-ring-dark}' }
```

### Edit 6: icons inherit text colour (Ruling 3)

`:124`. Current:

> - **Icons inherit text colour**: `accent-200` on dark, `neutral-secondary` on light. The one exception is the account list's row icons, which use `accent-400` (5.2:1 on cream).

New:

> - **Icons inherit text colour**: `accent-200` on dark, `neutral-secondary` on light. The one exception is the account list's row icons, which use `accent-400` (5.2:1 on cream). On the dark card, `accent-200` is for icons only (3.8:1, above the 3:1 non-text minimum). Text there uses the dark-card roles.

### Edit 7: delta 1 names its role (Ruling 3)

`:130`, the first delta row's third cell. Current:

> Muted text on the dark card uses `accent-100` (above 4.5:1). `muted-on-dark` is used only on `accent-600`, where it is 5.3:1.

New:

> Muted text on the dark card uses `fg-muted-card-dark` (`accent-100`, 5.8:1). `muted-on-dark` is used only on `accent-600`, where it is 5.3:1.

### Edit 8: focus and dark control edges (Ruling 4)

After `:134` (the "Checked pairs that pass" paragraph), insert one paragraph:

> **Focus and control edges.** Every focusable control shows `components.focus`: a 2px solid `focus-ring` outline (`accent-500`, 7.9:1 on cream and 7.5:1 on `neutral-surface`) at a 2px offset, or `focus-ring-dark` on dark grounds (`accent-100`, 7.1:1 on `accent-600`). The field's soft halo is decoration only and never the sole focus mark. On dark grounds, control edges use `border-control-dark` (`accent-200`, 4.7:1). `border-dark` is for dividers only, which carry no state.

### Edit 9: the disclosure eyebrow's size (Ruling 5)

`:167`. Current:

> - **Disclosure eyebrow.** Persistent, top-centre on every session state: Source Sans 3, 500, 10.5px, 0.18em tracking, uppercase, `accent-200`. Tapping it opens the full disclosure.

New:

> - **Disclosure eyebrow.** Persistent, top-centre on every session state: `typography.eyebrow` (Source Sans 3, 500, 12px, 0.18em tracking), uppercase, `accent-200`. Tapping it opens the full disclosure.

### Edit 10: the pointer card, the nav fill, the press and the icon set (Rulings 2, 3, 6 and 7)

`:169`. Current:

> - **Pointer card** (`components.pointer-card`). Eyebrow plus the resource text for the member's locale, on the dark card. Muted text inside it uses `accent-100` (see Colors).

New:

> - **Pointer card** (`components.pointer-card`). Eyebrow plus the resource text for the member's locale, on the dark card. Its eyebrow and text use `fg-1-card-dark`, and muted text uses `fg-muted-card-dark` (see Colors).

`:172`. Current:

> It is translucent over the dark ground (`rgba(46,28,30,.5)` with an `accent-200` hairline at 22%) and cream on light screens.

New:

> It is translucent over the dark ground (`fill-dark` with `hairline-dark`, see the front matter) and cream on light screens.

`:174`. Current:

> Press scales to 0.98 over 80ms. There is no colour change on press.

New:

> Press scales to `motion.press-scale` over `motion.duration-press` (0.98 over 80ms). Press feedback is exempt from the 200ms transition floor, and under reduced motion there is no press scale. There is no colour change on press.

`:178`. Current:

> - **Icons.** A light-weight outline icon set, self-hosted, at 1em beside text. The icon set is chosen by the first client story. The handoff's set is suggested, subject to its licence.

New:

> - **Icons.** Phosphor, light weight (MIT licence, shipped with it), self-hosted, at 1em beside text. The web draws each icon as inline SVG from Phosphor's own package, bundling only the icons used. The shells bundle the Phosphor-Light icon font.

## EXPERIENCE.md

### Edit 11: status (the read)

`:4` and `:6`. Current:

> status: draft
> updated: 2026-09-27 (aligned with the epics' reviewed stories during the readiness check)

New:

> status: approved
> updated: 2026-10-05 (approved at the owner's read, with CHANGESET-ux-contract-2026-10-05)

### Edit 12: motion (Rulings 1 and 2), edited in place

`:188`. Current:

> - **Motion:** default 400ms, never under 200ms, `cubic-bezier(0.2, 0, 0.2, 1)`. Fades and soft slides only. No bounce, spring or parallax. The live ring breathes in 600ms opacity cycles. Press scales to 0.98 over 80ms.

New:

> - **Motion:** default 400ms, never under 200ms for fades and slides, `cubic-bezier(0.2, 0, 0.2, 1)`. Fades and soft slides only. No bounce, spring or parallax. The live ring breathes in 600ms opacity cycles. Press scales to 0.98 over 80ms, which is press feedback and exempt from the floor. The values are DESIGN.md's `motion` tokens.

`:189`. Current:

> - **Reduced motion:** honour `prefers-reduced-motion`, and the platform equivalents on the shells. The breathing ring becomes static, and fades become instant.

New:

> - **Reduced motion:** honour `prefers-reduced-motion`, and the platform equivalents on the shells. The breathing ring becomes static, fades become instant, and a press does not scale.

## epics.md

### Edit 13: the contract is approved

`:214`. Current:

> From the UX design contract (`ux-designs/ux-mentor-scaffold-2026-09-27/`, DESIGN.md and EXPERIENCE.md, draft):

New:

> From the UX design contract (`ux-designs/ux-mentor-scaffold-2026-09-27/`, DESIGN.md and EXPERIENCE.md, approved 5 October 2026 with CHANGESET-ux-contract-2026-10-05):

### Edit 14: UX-DR17 (Ruling 2)

`:232`. Current:

> - UX-DR17: Motion: 400ms default, never under 200ms, the soft ease, fades and slides only, press at 0.98 over 80ms, and full `prefers-reduced-motion` and platform-equivalent support.

New:

> - UX-DR17: Motion, from DESIGN.md's `motion` tokens: 400ms default, never under 200ms for fades and slides, the soft ease, fades and slides only, press at 0.98 over 80ms (press feedback, exempt from the floor), and full `prefers-reduced-motion` and platform-equivalent support.

## What this does not change

- The three deltas stay three (UX-DR3). Edit 8 is a separate rule on focus and control edges, not a fourth delta.
- No hex value changes, so the shells' 21 colour tokens and both parity tests stay green.
- iOS draws the disclosure eyebrow at 10.5px (`ios/Mentor/DesignSystem/Tokens.swift:139-141`). Under Ruling 5 that becomes a shell fix, recorded in `deferred-work.md` by Story 2.7 and owed to the shells' own story. This changeset does not touch the shells.
- Which tokens an operator's colours set is Story 3.2's (FR-58). Edits 2 and 4 make sure the tokens exist to be set.

## Checks after applying

From the repository root:

```bash
grep -c "^status: approved" _bmad-output/planning-artifacts/ux-designs/ux-mentor-scaffold-2026-09-27/DESIGN.md _bmad-output/planning-artifacts/ux-designs/ux-mentor-scaffold-2026-09-27/EXPERIENCE.md
grep -c "rgba(" _bmad-output/planning-artifacts/ux-designs/ux-mentor-scaffold-2026-09-27/DESIGN.md
grep -c "10.5px" _bmad-output/planning-artifacts/ux-designs/ux-mentor-scaffold-2026-09-27/DESIGN.md
grep -c "default 400ms, never under 200ms" _bmad-output/planning-artifacts/ux-designs/ux-mentor-scaffold-2026-09-27/EXPERIENCE.md
wc -l < _bmad-output/planning-artifacts/ux-designs/ux-mentor-scaffold-2026-09-27/EXPERIENCE.md
```

Expected: 1 and 1, then 0, 0, 1 and 228 (unchanged). Android's `TokenParityTest` and `ContractLabelsTest` stay green.
