# The default theme's fonts

Each file is the upstream variable WOFF2, unmodified. No subsetting and no re-encoding:
Adobe's licences reserve the font name "Source", and a modified font may not carry it. Only
Fraunces' file is renamed, to drop the brackets from its name. The pin test in
`server/transport/web` holds the same digests.

| File | Upstream | Tag or commit | Path there | SHA-256 |
|---|---|---|---|---|
| `Fraunces-VF.woff2` | undercasetype/Fraunces | `7ccdec31c6028118dce3e47fe864e3744460371d` | `fonts/webfonts/variable/Fraunces[SOFT,WONK,opsz,wght].woff2` | `e6638ea113d0027354a08f957a4068975c8066395a0d0f7bb7861f6409621be3` |
| `SourceSerif4Variable-Roman.ttf.woff2` | adobe-fonts/source-serif | `4.005R` | `WOFF2/VAR/SourceSerif4Variable-Roman.ttf.woff2` | `940a76eda1388de39d38c8e7a79bf6ea058a387faee0a9f33c8d25c6ba05e1be` |
| `SourceSans3VF-Upright.ttf.woff2` | adobe-fonts/source-sans | `3.052R` | `WOFF2/VF/SourceSans3VF-Upright.ttf.woff2` | `5f16566f7a40d39b339ad26be151fa5a1ab1f0c2574c7a2e619765584a1acbd8` |

The licences are in `web/public/licences/`, byte for byte the upstream files at the same tag
or commit: `LICENSE-Fraunces.txt` (`OFL.txt`), `LICENSE-SourceSerif4.md` and
`LICENSE-SourceSans3.md` (each repository's `LICENSE.md`).

The shells carry the same typefaces from other releases; their record is
`ios/Mentor/DesignSystem/Fonts/README.md`.
