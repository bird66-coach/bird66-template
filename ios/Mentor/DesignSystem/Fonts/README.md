# Bundled typefaces and icon font

Self-hosted as bundled assets. **There is no runtime font service and no network call
fetches a typeface** (UX-DR2, DESIGN.md "Fonts are self-hosted in production (no runtime
Google Fonts dependency)"). A font arriving over the network would be a third-party
request from a member's device, which the policy does not permit.

| File | Family (CoreText) | Upstream | Licence |
|---|---|---|---|
| `Fraunces.ttf` | `Fraunces` | github.com/undercasetype/Fraunces | SIL OFL 1.1 — `LICENSE-Fraunces.txt` |
| `SourceSerif4Variable-Roman.ttf` | `Source Serif 4 Variable` | github.com/adobe-fonts/source-serif | SIL OFL 1.1 — `LICENSE-SourceSerif4.md` |
| `SourceSans3VF-Upright.ttf` | `SourceSans3VF` | github.com/adobe-fonts/source-sans | SIL OFL 1.1 — `LICENSE-SourceSans3.md` |
| `Phosphor-Light.ttf` | `Phosphor-Light` | github.com/phosphor-icons/web | MIT — `LICENSE-Phosphor.txt` |

Downloaded 22 August 2026. The licence files are bundled alongside the fonts because the
OFL requires the licence to travel with the font.

## Why variable fonts, and why the axes are always set explicitly

All three text families ship here as **variable** fonts, which is what lets DESIGN.md's
"optical sizing on, light weights (340–420)" be honoured literally rather than
approximated by the nearest static cut.

The catch, and the reason `FontAssets.swift` exists: **the default instance of two of
these three files is not the weight the design asks for.** Measured with CoreText on the
actual files:

- `Fraunces` — axes `opsz` 9–144 (default **9**), `wght` 100–900 (default **900**, Black).
  Asking for "Fraunces" and taking what you get yields Black at the smallest optical size.
- `SourceSans3VF` — axis `wght` 200–900, default **200** (ExtraLight).
- `Source Serif 4 Variable` — axes `wght` 200–900 (default 400) and `opsz` 8–60
  (default 20). This one's defaults are benign; it is resolved the same way regardless.

So every role sets its axes explicitly. Nothing in the token layer relies on a default
instance.

## Family names are not guessable

`Font.custom` matches on the family or PostScript name **inside** the file, not on the
filename. Two of these differ from the obvious guess (`Source Serif 4 Variable`, not
"SourceSerif4"; `SourceSans3VF`, not "SourceSans3"). A wrong name does not raise — SwiftUI
falls back to the system font in silence, which is how the first pass at this layer shipped
looking almost right. `FontAssets.verify()` exists to make that failure loud.
