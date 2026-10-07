# Changeset: where column names live, and the sealed-column convention

**Date:** 2 October 2026
**Prepared by:** the dev agent, while creating Story 2.4 (`_bmad-output/implementation-artifacts/2-4-the-scheduled-schema-and-the-schema-gate.md`, Ruling 5)
**Status:** APPROVED AND APPLIED. Approved 3 October 2026 by the owner, at Story 2.4's read; Edit 1, and Edit 2 in its Ruling 1 option B and Ruling 5 option B text, applied to the spine in this tree by Story 2.4's task A2 on 3 October 2026.
**Approved status:** APPROVED 3 October 2026 by the owner, at Story 2.4's read (Ruling 5 B, with Ruling 1 B): Edit 1, and Edit 2 in its Ruling 1 option B and Ruling 5 option B text. Not yet applied: Story 2.4's task A2 applies them.
**Original status:** PROPOSED. Not applied.
**Authority:** the owner's approval. The spine is governing; "Nothing in a governing document changes without the owner's approval, recorded. Prepare a changeset; do not edit" (`_bmad/custom/bmad-create-story.toml:17`). Story 2.4's task A2 applies the approved edits to the spine in this tree.

This file names no other business and not the owner (D-15; CCR-59).

## Why it exists

- Appendix C: "Exact column names are the architecture's, and each must map to exactly one row here" (prd:1299). The spine names no column; its conventions give snake_case, typed identifiers, `timestamptz` and SHA-256 hex (spine:270-273). Story 2.4 writes every column name for the first time, into the machine-readable schedule AD-8 places beside the migrations (spine:126). Edit 2 says the schedule is where the architecture keeps them, and who may change one.
- Story 2.3 built the migrator's re-seal over every column named `<name>_sealed`, typed `bytea`, in a plain table, and asked Story 2.4's create-story to prepare "the spine changeset that adds the convention to the Consistency Conventions" (2-3:865; dw:191). Edit 1 is that row.

## Edit 1 — sealed columns

**File:** `_bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md`, the Consistency Conventions table, after the `Hashes` row (`:272`).

**New row:**

> | Sealed values | A column holding a value sealed with the instance secret is named `<name>_sealed`, typed `bytea`, in a plain table (not partitioned, not a partition, not in an inheritance tree). The migrator re-seals every such column on a rotation (AD-20), and refuses a `_sealed` column that breaks the convention; a sealed value named otherwise is never re-sealed. |

## Edit 2 — column names

**File:** the same table, after the `Naming` row (`:273`).

**New row, under Story 2.4's Ruling 1 option B and Ruling 5 option B (both recommended):**

> | Table and column names | The exact names are those in `server/storage/schema/sql/schedule.json`, the machine-readable copy of Appendix C (AD-8). Every table has one Appendix C row, and every column maps to fields of that row. Every change to the schedule file is a change to this architecture, and needs the owner's approval. |

**Under Ruling 1 option A,** the second sentence reads instead:

> Every table has one Appendix C row, and every column maps to fields of that row, except a column that holds another row's identifier, and nothing else, which maps to that row.

**Under Ruling 5 option A,** the last sentence reads instead:

> A story may add or rename a column for a field Appendix C already schedules, in review, with its migration; a field Appendix C does not schedule needs the owner's approval first (D-12(7)).

## Checks after applying

- **Edit 1:** `grep -c '^| Sealed values |' <spine>` prints `1`.
- **Edit 2:** `grep -c '^| Table and column names |' <spine>` prints `1`; `grep -c 'which maps to that row' <spine>` prints `1` under Ruling 1 option A and `0` under option B; `grep -c 'Every change to the schedule file is a change to this architecture' <spine>` prints `1` under Ruling 5 option B, and `grep -c 'in review, with its migration' <spine>` prints `1` under option A.
- **Not approved:** each prints `0`, as it does today.

The spine's front-matter `updated` date changes to the date of applying, and its companions list gains this file and `CHANGESET-appendix-c-2026-10-02.md` when that one is applied.
