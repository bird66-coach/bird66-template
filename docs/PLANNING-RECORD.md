# The planning record

This template was planned in documents that also named the business it was cut from. On the owner's ruling D-15, those documents left this tree for the supplier's private archive when Story 1.7 landed. Nothing in the build, the tests or CI reads the archive. An operator's fork has no archive and needs none.

## Governance

A governing document changes only through a changeset the owner approves. An agent never edits one (FR-91). The workflow bindings in `_bmad/custom/` name the governing record. Changesets are written to `docs/decisions/`, and name no other business (D-15; CCR-59).

## Where each document is

Every file archived by Story 1.7 keeps its template path inside the archive. So a path citation such as `docs/decisions/RULINGS-rebaseline-scope-2026-09-24.md` resolves to the same path under the archive's root, and `prd:150` means line 150 of the archived PRD. The material Story 1.4 moved from the former interim folder under `docs/` is at the archive's root instead. The archive's manifests, `MANIFEST-story-1-4.tsv` and `MANIFEST-story-1-7.tsv`, list every file with its SHA-256. A file whose name carries the business's name is listed only there.

| Document | Path in the archive | Cited as |
|---|---|---|
| The PRD, its addendum, memlog and reviews | `_bmad-output/planning-artifacts/prds/prd-mentor-scaffold-2026-09-26/` | FR, NFR, D, G and SM identifiers; "PRD Appendix C"; "prd:<line>" |
| The brief, its addendum and memlog | `_bmad-output/planning-artifacts/briefs/brief-mentor-scaffold-2026-09-24/` | "the brief" |
| The SPEC and its memlog | `_bmad-output/specs/spec-mentor-scaffold/` | CAP identifiers |
| The spine's memlog and reviews | `_bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/` | by file name |
| The rebaseline rulings | `docs/decisions/RULINGS-rebaseline-scope-2026-09-24.md` | "ruling 2.2" in the forbidden-dependency list is its §2.2 |
| The pivot rulings | `docs/decisions/RULINGS-pivot-2026-09-26.md` | "pivot item N" |
| The community rulings | `docs/decisions/RULINGS-community-2026-09-27.md` | by file name |
| The scope report | `docs/decisions/REPORT-rebaseline-scope-2026-09-24.md` | "the scope report §2" |
| Changesets and other decision records dated before 30 September 2026 | `docs/decisions/` | by file name |
| The readiness report | `_bmad-output/planning-artifacts/implementation-readiness-report-2026-09-27.md` | "IRR:<line>" |
| The recognition measurement plan | `_bmad-output/planning-artifacts/research/asr-measurement-plan-2026-09-26.md` | Story 5.12 |
| Stories 1.1 to 1.6, and the deferred-work file that Story 1.7 replaced | `_bmad-output/implementation-artifacts/` | "1-4:<line>"; "archived deferred-work.md:<line>" |
| The legal requirements prose | `docs/COMPANION-CHATBOT-LEGAL-REQUIREMENTS-2026-09-23.md` | the requirements file is the floor |
| The old migration chain | `legacy/story-1-3/server/storage/schema/sql/` | "LINEAGE.md" |
| The legal tags, section citations and rule identifiers the code once carried from the business this template was cut from, and the `criteria_ref` values the requirements file carried | `MANIFEST-story-2-10.tsv` at the archive's root lists each one Story 2.10 removed, by path, line and text | removed from the tree before publication |

These stay in the tree: the architecture spine, the epics, the UX contract, `sprint-status.yaml`, the requirements file, the business model, this index, the story files from Story 1.7 on, the changesets dated 30 September 2026 or later, and the current `deferred-work.md`.

## Reaching the archive

In the supplier's own development clone, `git config --get scaffold.archive` prints the archive's local path, and every worktree of the clone reads it. The supplier's owner sets it once in each clone the supplier works in: clone the archive outside this tree, and run `git config --local scaffold.archive <absolute path>`. If it prints nothing, you are in an operator's fork: it has no archive and needs none, such citations are history, and you work from the tree without stopping. Never write the archive's address into a tracked file.
