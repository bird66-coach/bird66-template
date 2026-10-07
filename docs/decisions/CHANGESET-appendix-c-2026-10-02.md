# Changeset: Appendix C, for the fields the tree already needs

**Date:** 2 October 2026
**Prepared by:** the dev agent, while creating Story 2.4 (`_bmad-output/implementation-artifacts/2-4-the-scheduled-schema-and-the-schema-gate.md`, Rulings 1 to 3)
**Status:** APPROVED AND APPLIED. Approved 3 October 2026 by the owner, at Story 2.4's read; edits B1, B2 and A1 to A7, applied to the archived PRD by Story 2.4's task A1 on 3 October 2026, in archive commit 16f9661.
**Approved status:** APPROVED 3 October 2026 by the owner, at Story 2.4's read (Rulings 1 B, 2 A, 3 A): edits B1, B2 and A1 to A7. Not yet applied: Story 2.4's task A1 applies them.
**Original status:** PROPOSED. Not applied.
**Authority:** the owner's approval. "Changing this appendix needs the owner's approval (D-12)" (prd:1299; D-12(7), prd:1007). The PRD is governing: "Any change to a governing document is prepared as a changeset for the owner and is not edited by an agent" (FR-91, prd:736). Story 2.4's task A1 applies the approved edits to the archived PRD, in its own archive commit.

This file names no other business and not the owner (D-15; CCR-59).

## Why it exists

Story 2.4 creates every table Appendix C schedules, and its schema gate fails on any column Appendix C does not schedule (FR-85, prd:707). The spine, the stories after it and the sign-in library the spine pins need some fields that no row holds, and some rows name no link to the row they belong to. Each edit below cites the text that needs it. None adds a kind of member data: the only member-linked additions are a passkey's backup-eligible flag, which says whether the credential is synced and nothing about the member (A1), and the member identifier a credential already belongs to (B1).

The edits are grouped by the ruling that decides them:
- **Ruling 1, option B:** B1 and B2. Under option A they are not applied: a column that holds another row's identifier maps to that row.
- **Ruling 2, option A:** A1 to A6.
- **Ruling 3, option A:** A7.

Every "Current text" is the archived PRD's Appendix C at the date above, which carries every edit of `CHANGESET-prd-architecture-alignment-2026-09-27` (memlog:66). Where two edits change one cell, the "New text" shows both.

## B1 — Member credential: the member identifier (Ruling 1, option B)

**Why:** a credential belongs to a member: deletion removes the member's "credentials" (AD-23, spine:232), and the sign-in library looks a member's credentials up by member. Where Appendix C wants a link it writes one (prd:1307-1309).

## A1 — Member credential: the passkey's backup-eligible flag (Ruling 2, option A)

**Why:** go-webauthn, pinned by the spine (spine:289), refuses a sign-in when the stored backup-eligible flag differs from the authenticator's ("Backup Eligible flag inconsistency detected during login validation", `github.com/go-webauthn/webauthn@v0.18.2/webauthn/login.go:402-405`). A synced passkey reports the flag set, so a credential stored without it fails at its first sign-in after registration. The backup-state flag is not compared, and is not added.

**Current text (prd:1306, Fields):**
> passkey credential identifier and public key

**New text, under Ruling 1 option B and Ruling 2 option A:**
> member identifier; passkey credential identifier and public key; backup-eligible flag

**Under one of them only:** "member identifier; " is the B1 part, and "; backup-eligible flag" the A1 part.

## A2 — Operator user: the operator passkey's flag, and the token's revocation sequence number

**Why:** the operator's passkey as A1 (AD-17, spine:194). AD-26's sequence number for a token revocation (as A5).

**Current text (prd:1325, Fields):**
> operator identifier; login identifier; role; operator passkey credential identifier and public key; setup-agent tokens (token hash, scope, expiry, revoked at)

**New text:**
> operator identifier; login identifier; role; operator passkey credential identifier and public key; operator passkey backup-eligible flag; setup-agent tokens (token hash, scope, expiry, revoked at, revocation sequence number)

## A3 — Event log: the pack hash

**Why:** "The pack version and hash are … written to the event log at start" (FR-7, prd:209); "a `pack_loaded` instance event carrying the pack version and hash is written at start" (epics:658). The row's only hash is the assembled prompt hash, "session start only". The pack version needs no edit: it is a "statement or document version", already in the row.

**Current text (prd:1316, Fields), the clause:**
> assembled prompt hash (session start only); time; hash chain

**New text:**
> assembled prompt hash (session start only); pack hash (pack loaded only); time; hash chain

## A4 — Revision: created at

**Why:** a revision "records who, when, the content hash and the checks that ran" (the glossary, prd:120); "Every accepted write is a revision: who, when, the content hash" (FR-57, prd:564); Story 3.2 stores "author, time, parent" (epics:752); after a restart the instance keeps serving the last passed snapshot (epics:790), which needs an order.

**Current text (prd:1326, Fields):**
> revision identifier; parent; author (operator or setup agent); kind of change (content, configuration, overlay, processor terms); content hash; checks run and results; commit; status (draft, publishing, passed, failed)

**New text:**
> revision identifier; parent; author (operator or setup agent); kind of change (content, configuration, overlay, processor terms); content hash; checks run and results; commit; status (draft, publishing, passed, failed); created at

## A5 — Deletion tombstone: a sequence number

**Why:** "Each entry carries a sequence number, and Postgres holds the high-water sequence" (AD-26, spine:250). The entries are tombstones, token revocations and key retirements. A5 adds the number to the tombstone; A2 and A6 add it to a token revocation and a key retirement. The high-water sequence is the greatest of them, and needs no field of its own.

**Current text (prd:1331, Fields), the first sentence:**
> deleted member identifier; deleted at.

**New text:**
> deleted member identifier; deleted at; sequence number.

The sentence after it, about the volume file, is unchanged.

## A6 — Keys: an identifier for each key, and a retirement sequence number

**Why:** a revocation marker holds "only random identifiers and dates" (AD-26, spine:250), and re-applying one after a restore must find its key. ID tokens are "RS256 … from one active key rotated with overlap" (AD-17, spine:192), which a verifier picks by key identifier. AD-26's sequence number, for a key retirement.

**Current text (prd:1332, Fields), the start:**
> host launch-token verification keys (public only, the console generates the pair and shows the private half once), per host issuer, with rotation dates;

**New text:**
> a key identifier for each key below, and a retirement sequence number for each retired key; host launch-token verification keys (public only, the console generates the pair and shows the private half once), per host issuer, with rotation dates;

The rest of the cell is unchanged.

## B2 — Configuration, Vendor and processor terms, Pack overlays: the revision key (Ruling 1, option B)

**Why:** "A revision is a snapshot of all operator content and configuration" (AD-13, spine:164), and a revision's kind of change includes configuration, overlay and processor terms (prd:1326); only Content says "every row keyed by revision identifier" (prd:1327).

**New text:** each of prd:1328, prd:1329 and prd:1330 gains, as its first field:
> every row keyed by revision identifier;

## A7 — A new row: Schema version (Ruling 3, option A)

**Why:** the migrator "records the schema version" (epics:604), and the instance is ready only when the recorded version is at least the one it expects (AD-20, spine:214). The runner's table `schema_applied` holds it; no row schedules it (dw:41).

**New row, last in "Operator and instance (no member data)", after Keys:**
> | Schema version | migration file name; checksum; applied at | AD-20; FR-3 |

## Checks after applying

Run on the archived `prd.md`. Each prints the number given when its edit is applied, and `0` when it is not, as today; B2's prints `1` when it is not applied (Content's own clause).

- **B1:** `grep -c 'member identifier; passkey credential identifier' prd.md` prints `1`.
- **A1:** `grep -c 'public key; backup-eligible flag' prd.md` prints `1`.
- **A2:** `grep -c 'operator passkey backup-eligible flag' prd.md` prints `1`, and `grep -c 'revoked at, revocation sequence number' prd.md` prints `1`.
- **A3:** `grep -c 'pack hash (pack loaded only)' prd.md` prints `1`.
- **A4:** `grep -c 'status (draft, publishing, passed, failed); created at' prd.md` prints `1`.
- **A5:** `grep -c 'deleted at; sequence number' prd.md` prints `1`.
- **A6:** `grep -c 'a key identifier for each key below' prd.md` prints `1`.
- **B2:** `grep -c 'every row keyed by revision identifier' prd.md` prints `4`.
- **A7:** `grep -c '^| Schema version |' prd.md` prints `1`.

The PRD's front-matter `updated` line gains this changeset's name and the date of applying.
