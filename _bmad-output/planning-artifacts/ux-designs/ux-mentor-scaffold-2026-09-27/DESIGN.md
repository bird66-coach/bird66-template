---
name: mentor-scaffold default theme
description: The visual system every blank instance starts with. A single warm ramp on cream and deep rosewood grounds, three open serif and sans typefaces, generous editorial spacing and restrained shapes. The operator overrides colours and logo in the console (FR-58).
status: approved
created: 2026-09-27
updated: 2026-10-05 (approved at the owner's read, with CHANGESET-ux-contract-2026-10-05)
owner: the project owner
source: a UI design handoff the owner supplied on 27 September 2026 (held outside the repository). Only its visual system and screen patterns are taken. Its business's name, marks, portrait, copy and pricing are not.
binds: the web app, the inline embed frame and takeover frame, the host-page launcher, the creator console, and the iOS and Android shells
depends-on: docs/decisions/CHANGESET-default-theme-2026-09-27.md (applied 27 September 2026; FR-1 carves out this theme)
colors:
  # Accent ramp: one warm ramp does every job. There is no secondary palette.
  accent-50: '#f4e6d6'
  accent-100: '#dec0a2'
  accent-200: '#c29878'
  accent-300: '#a87868'
  accent-400: '#8e5e4e'
  accent-500: '#6e4242'
  accent-600: '#4a2e30'
  accent-700: '#2e1c1e'
  # Warm neutrals
  neutral-white: '#fdf9f1'
  neutral-surface: '#f9f3e8'
  neutral-card: '#f3ecdd'
  neutral-border: '#e7decb'
  neutral-muted: '#7d6f60'
  neutral-secondary: '#54473a'
  neutral-primary: '#3a2d22'
  neutral-heading: '#4a2e30'
  # Dark-ground extras
  dark-alt: '#3a2326'
  dark-card: '#5a3a3c'
  muted-on-dark: '#b8a999'
  # Semantic, light ground (default)
  bg: '{colors.neutral-white}'
  bg-alt: '{colors.neutral-surface}'
  bg-card: '{colors.neutral-card}'
  fg-1: '{colors.neutral-heading}'
  fg-2: '{colors.neutral-primary}'
  fg-3: '{colors.neutral-secondary}'
  fg-muted: '{colors.neutral-muted}'
  border: '{colors.neutral-border}'
  border-control: '{colors.accent-300}'
  focus-ring: '{colors.accent-500}'
  link: '{colors.accent-500}'
  link-hover: '{colors.accent-600}'
  btn-primary-bg: '{colors.accent-500}'
  btn-primary-fg: '{colors.neutral-white}'
  btn-primary-hover: '{colors.accent-600}'
  # Semantic, dark ground
  bg-dark: '{colors.accent-600}'
  fg-1-dark: '{colors.accent-50}'
  fg-2-dark: '{colors.accent-200}'
  fg-muted-dark: '{colors.muted-on-dark}'
  border-dark: '{colors.accent-500}'
  border-control-dark: '{colors.accent-200}'
  focus-ring-dark: '{colors.accent-100}'
  # Semantic, dark card (a card on the dark ground)
  bg-card-dark: '{colors.dark-card}'
  fg-1-card-dark: '{colors.accent-50}'
  fg-muted-card-dark: '{colors.accent-100}'
  btn-primary-bg-dark: '{colors.accent-200}'
  btn-primary-fg-dark: '{colors.accent-600}'
  btn-primary-hover-dark: '{colors.accent-100}'
typography:
  display: { fontFamily: "'Fraunces', Georgia, serif", fontWeight: 340, lineHeight: 1.08, letterSpacing: '-0.02em' }
  h1: { fontFamily: "'Fraunces', Georgia, serif", fontSize: 'clamp(3rem, 2rem + 4vw, 5.5rem)', fontWeight: 340, lineHeight: 1.08, letterSpacing: '-0.02em' }
  h2: { fontFamily: "'Fraunces', Georgia, serif", fontSize: 'clamp(2.25rem, 1.6rem + 2.4vw, 3.75rem)', fontWeight: 360, lineHeight: 1.18, letterSpacing: '-0.01em' }
  h3: { fontFamily: "'Fraunces', Georgia, serif", fontSize: 'clamp(1.875rem, 1.5rem + 1.2vw, 2.5rem)', fontWeight: 380, lineHeight: 1.18, letterSpacing: '-0.01em' }
  h4: { fontFamily: "'Fraunces', Georgia, serif", fontSize: '1.75rem', fontWeight: 420, lineHeight: 1.18, letterSpacing: '-0.01em' }
  h5: { fontFamily: "'Source Sans 3', system-ui, sans-serif", fontSize: '1.375rem', fontWeight: 500 }
  h6: { fontFamily: "'Source Sans 3', system-ui, sans-serif", fontSize: '1.125rem', fontWeight: 500 }
  sheet-heading: { fontFamily: "'Fraunces', Georgia, serif", fontSize: '25px', fontWeight: 380, lineHeight: 1.18 }
  body: { fontFamily: "'Source Serif 4', Georgia, serif", fontSize: '1.125rem', fontWeight: 400, lineHeight: 1.65 }
  body-lg: { fontFamily: "'Source Serif 4', Georgia, serif", fontSize: '1.25rem', fontWeight: 380, lineHeight: 1.6 }
  statement: { fontFamily: "'Source Serif 4', Georgia, serif", fontSize: '21px', fontWeight: 450, lineHeight: 1.5 }
  transcript: { fontFamily: "'Source Serif 4', Georgia, serif", fontSize: '15.5px', fontWeight: 400, lineHeight: 1.6 }
  caption: { fontFamily: "'Source Sans 3', system-ui, sans-serif", fontSize: '0.875rem', lineHeight: 1.4 }
  ui: { fontFamily: "'Source Sans 3', system-ui, sans-serif", fontSize: '0.9375rem', lineHeight: 1.4 }
  label: { fontFamily: "'Source Sans 3', system-ui, sans-serif", fontSize: '0.875rem', fontWeight: 500, letterSpacing: '0.02em' }
  eyebrow: { fontFamily: "'Source Sans 3', system-ui, sans-serif", fontSize: '0.75rem', fontWeight: 500, letterSpacing: '0.18em' }
  nav-label: { fontFamily: "'Source Sans 3', system-ui, sans-serif", fontSize: '11px', fontWeight: 500 }
rounded:
  sm: '2px'
  md: '4px'
  sheet: '12px'
  full: '999px'
spacing:
  '1': '4px'
  '2': '8px'
  '3': '12px'
  '4': '16px'
  '5': '24px'
  '6': '32px'
  '7': '48px'
  '8': '64px'
  '9': '96px'
  '10': '128px'
  section: 'clamp(80px, 10vw, 160px)'
  container-max: '1200px'
  reading-max: '68ch'
  touch-min: '44px'
motion:
  duration-standard: '400ms'
  duration-floor: '200ms'
  duration-breathe: '600ms'
  duration-press: '80ms'
  press-scale: 0.98
  easing: 'cubic-bezier(0.2, 0, 0.2, 1)'
components:
  session-button: { size: '112px', rounded: '{rounded.full}', idle-fill: '{colors.accent-200}', idle-halo: '0 0 0 14px {colors.accent-200} at 12%, 0 0 0 30px {colors.accent-200} at 5%', live-border: '1.5px solid {colors.accent-200}', live-glyph: '14px square', live-halo: '0 0 0 22px {colors.accent-200} at 9%, 0 0 0 48px {colors.accent-200} at 4%' }
  button-primary: { rounded: '{rounded.full}', padding: '14px 28px', typography: '{typography.ui}', fontWeight: 500, bg: '{colors.btn-primary-bg}', fg: '{colors.btn-primary-fg}' }
  button-ghost: { rounded: '{rounded.full}', border: '1px solid {colors.accent-300}', bg: transparent }
  button-text: { padding: '8px 0', fg: '{colors.link}' }
  field: { rounded: '{rounded.sm}', padding: '14px 16px', border: '1px solid {colors.border-control}', focus: '{components.focus}', focus-halo: '0 0 0 3px {colors.focus-ring} at 18% (decoration only)' }
  card: { rounded: '{rounded.sm}', bg: '{colors.bg-card}', border: '1px solid {colors.border}', padding: '{spacing.6}' }
  card-elevated: { rounded: '{rounded.sm}', bg: '{colors.bg}', shadow: '0 1px 2px {colors.accent-700} at 4%, 0 8px 24px {colors.accent-700} at 6%' }
  sheet: { rounded: '12px 12px 0 0', bg: '{colors.neutral-white}', padding: '30px 28px 34px' }
  pointer-card: { rounded: '{rounded.sm}', bg: '{colors.dark-card}', border: '1px solid {colors.accent-500}' }
  bottom-nav: { icon: '23px, light weight', label: '{typography.nav-label}', active-dark: '{colors.accent-50}', inactive-dark: '{colors.muted-on-dark}', active-light: '{colors.accent-600}', inactive-light: '{colors.neutral-muted}', fill-dark: '{colors.accent-700} at 50%', hairline-dark: '{colors.accent-200} at 22%' }
  console-tab: { typography: '{typography.ui}', active-underline: '2px solid {colors.accent-500}' }
  focus: { outline: '2px solid {colors.focus-ring}', outline-offset: '2px', outline-dark: '2px solid {colors.focus-ring-dark}' }
---

# mentor-scaffold default theme

## Brand & Style

Literary, calm and unhurried. The theme reads as editorial, not SaaS: a warm serif voice, generous white space, flat grounds, one strong action per screen. It carries no business's identity. There is no wordmark, logo, portrait or tagline in the tree. The operator's own logo, colours and backdrop image fill those places from the console (FR-58). With none set, a blank instance shows the theme bare: plain grounds and no image.

This is the default an instance starts with, released to the scaffold by the owner on 27 September 2026 (see the changeset named in the frontmatter). It is the operator's to override.

## Colors

- **One warm ramp does every job.** `accent-50` to `accent-700` run from pale sand to deep rosewood. There is no secondary palette, no red and no green. Nothing on a member surface signals alarm by colour. A crisis statement is calm, not red.
- **Light ground is cream (`neutral-white`), never pure white. Dark ground is `accent-600`, never black.** `accent-700` is the deepest step and is used sparingly. Every region is either light or dark. Mid-tones are decorative only.
- **The session is dark. Administration is light.** The member's session surface, the statement view and the embed's takeover sit on the dark ground. Account, help, the front door's sheets, sign-in and the whole creator console sit on cream or `neutral-surface`.
- **Icons inherit text colour**: `accent-200` on dark, `neutral-secondary` on light. The one exception is the account list's row icons, which use `accent-400` (5.2:1 on cream). On the dark card, `accent-200` is for icons only (3.8:1, above the 3:1 non-text minimum). Text there uses the dark-card roles.

**Contrast deltas from the handoff (NFR-5, WCAG 2.2 AA).** Three pairs in the handoff fall short, and each is fixed by moving one step on the same ramp:

| Handoff pair | Ratio | Rule here |
|---|---|---|
| `muted-on-dark` text on `dark-card` | 4.36:1 | Muted text on the dark card uses `fg-muted-card-dark` (`accent-100`, 5.8:1). `muted-on-dark` is used only on `accent-600`, where it is 5.3:1. |
| `neutral-muted` text on `neutral-surface` | 4.41:1 | On `neutral-surface` and `neutral-card`, secondary text uses `neutral-secondary`. `neutral-muted` is used only on `neutral-white`, where it is 4.6:1. |
| `neutral-border` as an input's edge | 1.27:1 | Input, toggle and checkbox edges use `border-control` (`accent-300`, 3.6:1). `neutral-border` is for dividers and card edges only, which carry no state. |

Checked pairs that pass include the statement text (`accent-50` on `accent-600`, 9.9:1), body text on cream (12.7:1), the primary button on light (7.9:1) and on dark (4.7:1). The session button's fill against the dark ground is 4.7:1, which clears the 3:1 non-text minimum.

**Focus and control edges.** Every focusable control shows `components.focus`: a 2px solid `focus-ring` outline (`accent-500`, 7.9:1 on cream and 7.5:1 on `neutral-surface`) at a 2px offset, or `focus-ring-dark` on dark grounds (`accent-100`, 7.1:1 on `accent-600`). The field's soft halo is decoration only and never the sole focus mark. On dark grounds, control edges use `border-control-dark` (`accent-200`, 4.7:1). `border-dark` is for dividers only, which carry no state.

## Typography

- **Fraunces** (variable, optical sizing on) is for headlines, sheet headings and console page titles only. It is set tight. It is never used for statements, pull quotes or body text.
- **Source Serif 4** carries body text, **fixed statements** (21px, weight 450, roman, never italic) and the transcript. Body is 18px with a 1.65 line height on web. Native shells map `body` to the platform's body size with the same family.
- **Source Sans 3** carries interface text: labels, captions, navigation, eyebrows, buttons and console tables. Eyebrows are uppercase with 0.18em tracking. That is the only place capitals are used.
- **Self-hosted.** All three are open-licence typefaces. They are served from the instance's own origin with their licence files (AD-19), and bundled into the shells. They are never loaded from a font CDN. Each client falls back to the system serif or sans if they fail to load.

## Layout & Spacing

- **8px base scale** (`spacing.1` to `spacing.10`), with generous section padding. Two pieces of content per screen is often right.
- **Member surfaces on phones**: 390pt reference width, single column, content centred on the session screen, a bottom nav of three items.
- **Web app**: the same single column up to `container-max`, text kept to `reading-max`.
- **Inline embed**: fits its host container, 280px minimum width. It holds the disclosure eyebrow, the session button scaled to fit (minimum 72px) and the speaking graphic. It never navigates.
- **Creator console**: 980px reference width, `neutral-surface` ground, a top bar with an eyebrow and text tabs, list-and-detail two-column pages collapsing to one column below 768px.
- **Touch targets** are at least 44px on every surface.

## Elevation & Depth

Flat by default. One soft shadow exists (`card-elevated`) for sheets and dialogs over a dimmed ground. No layered shadows, no glow, no frosted-glass cards. A single optional 4% paper-grain overlay may sit on cream and dark grounds. It is an inline SVG data URI, never a fetched asset.

## Shapes

- **Buttons are full pills** (`rounded.full`).
- **Cards, inputs and the pointer card are almost square** (`rounded.sm`, 2px).
- **Sheets** have a 12px top radius only.
- **Never 8px to 16px rounding** on cards or inputs. It reads as SaaS.
- **The brushed circle** (a single hand-drawn ring, `accent-300` at 60% opacity) is the theme's one decorative mark. It is used as a section accent only, never as an icon, logo or button.

## Components

- **Session button** (`components.session-button`). Idle: filled `accent-200` disc, 112px, two soft halo rings, no label. Live: the same button as a 1.5px ring with a 14px square glyph, wider halo, and a slow 600ms opacity breathe. There is no waveform and no level meter.
- **Disclosure eyebrow.** Persistent, top-centre on every session state: `typography.eyebrow` (Source Sans 3, 500, 12px, 0.18em tracking), uppercase, `accent-200`. Tapping it opens the full disclosure.
- **Statement view.** Micro-eyebrow in `muted-on-dark`, statement text in `typography.statement`, `accent-50`, centred, 300px maximum width, then a 52px playback ring below it. The text is shown before the audio plays, and stays if the audio fails.
- **Pointer card** (`components.pointer-card`). Eyebrow plus the resource text for the member's locale, on the dark card. Its eyebrow and text use `fg-1-card-dark`, and muted text uses `fg-muted-card-dark` (see Colors).
- **Sheet** (`components.sheet`). Cream, 12px top radius, over a dimmed ground. Fraunces heading, Source Serif body, a full-width primary pill and a quiet text action.
- **Transcript sheet.** Cream sheet with a drag handle. Each turn is a caption (speaker and time of day only) and the turn's text in `typography.transcript`.
- **Bottom nav** (`components.bottom-nav`). Three items: session, help, account. Light-weight icons at 23px with 11px labels. It is translucent over the dark ground (`fill-dark` with `hairline-dark`, see the front matter) and cream on light screens. It fades out over 400ms during a live session.
- **Row list** (account, help). Rows of at least 44px, hairline `neutral-border` dividers, 20px row icons, Source Serif 16px labels, toggles on the right.
- **Buttons.** Primary, ghost and text, as in the frontmatter. Hover darkens on light (`accent-500` to `accent-600`) and lightens on dark (`accent-200` to `accent-100`). Press scales to `motion.press-scale` over `motion.duration-press` (0.98 over 80ms). Press feedback is exempt from the 200ms transition floor, and under reduced motion there is no press scale. There is no colour change on press.
- **Fields.** 2px radius, `border-control` edge, a focus ring as in the frontmatter, labels above in `typography.label`. An error is stated in text below the field. The edge does not turn red, and the text names the rule broken.
- **Console refusal block.** A `card` with an `accent-500` 2px left rule. It quotes the offending passage verbatim in Source Serif, then the rule identifier (for example `CCR-11`) and the rule's plain statement in Source Sans. It is used for every refused write (FR-36, FR-56).
- **Status label** (console). Text only, in Source Sans caption: `draft`, `checking`, `passed`, `failed`, `skipped`. There are no coloured pills or traffic lights. A `failed` or `skipped` label is paired with its reason.
- **Icons.** Phosphor, light weight (MIT licence, shipped with it), self-hosted, at 1em beside text. The web draws each icon as inline SVG from Phosphor's own package, bundling only the icons used. The shells bundle the Phosphor-Light icon font.

## Do's and Don'ts

- **Do** use sentence case everywhere, with em dashes for pauses. **Don't** use exclamation marks, emoji or bullet glyphs in product copy.
- **Do** keep the session screen identical on every visit. **Don't** show a greeting, a count, a streak, a day number, a summary or anything that reflects the member's state (CCR-29, CCR-30).
- **Do** show completed units in plain words in the teaching profile ("2 of 3 units completed"). **Don't** render completion as a progress bar, percentage, level, badge, score or ring anywhere (FR-42).
- **Do** keep the disclosure eyebrow visible in every session state, including the embed. **Don't** hide it behind a menu.
- **Do** keep crisis surfaces calm: no red, no alarm iconography, no modal that blocks the text. **Don't** animate the statement text.
- **Do** self-host every font, icon and image. **Don't** load anything from a third-party origin (AD-19, CCR-40).
- **Don't** put a price, a plan, an upgrade control or a purchase link on any client (ruling 2.2).
- **Don't** let scaffold copy say "compliant", "safe", "certified", or give a percentage.
- **Don't** ship any business's name, logo, portrait or copy in the tree. The operator supplies their own.
