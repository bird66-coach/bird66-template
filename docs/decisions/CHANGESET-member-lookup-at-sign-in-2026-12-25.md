# Changeset: finding a member at sign-in

**Date:** 25 December 2026
**Prepared by:** the agent, in Story 4.2's create step (`_bmad-output/implementation-artifacts/4-2-members-sign-in-with-an-emailed-code.md`, delegated ruling 2 and decision 3)
**Status:** APPLIED on 25 December 2026 by Story 4.2's development (task A0), under delegation (owner's instruction of 24 December 2026), awaiting the owner's ratification. The one edit was applied by exact match, with the counts below before and after it.
**Original status:** APPROVED UNDER DELEGATION (owner's instruction of 24 December 2026), awaiting the owner's ratification. Not yet applied: Story 4.2's development applies it at task A0, with its checks.
**Authority:** the owner's standing instructions of 24 December 2026 to every unattended session: a changeset a story needs is written by its create step with this status and applied by its development, and the owner ratifies or overturns it afterwards. "Changes to governing documents are prepared as changesets for the owner, never edited by an agent" (FR-91). The one edit is to the architecture spine in this tree. Nothing else changes a governing document.

This file names no other business and not the owner (D-15; CCR-59).

## Why it exists

AD-9 says that every statement on a member-linked table takes a `MemberID`. A member who signs in gives an email address. The instance has to look for the row with that address to learn the `MemberID`, and that one statement cannot take what it is looking for. The seam check enforces the rule and refuses the statement. Two lines of the deferred work, both owed to Story 4.2, say that the check must admit it.

## The edit: one sentence

**File:** `_bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md`, the rule of AD-9 (line 134 on 25 December 2026). Matched by its text, which occurs once.

Current text:

```text
Member-linked statements take a `MemberID`.
```

New text:

```text
Member-linked statements take a `MemberID`, with one exception: at sign-in, or on a request the member has confirmed with an emailed code, the identity role finds a member by login identifier or, for a host-linked member, by host issuer and host member identifier. That statement returns the `MemberID` and names no member-linked table but the one it looks in, the member row or the host link.
```

**The reason.** The exception is written where the rule is, with its bounds: one role, two moments, two ways of naming a member, one table for each. The host link is named now because Story 9.3 meets the same wall, on the host link's own table, and AD-9 already names that pair for the consent key. The confirmed request is Story 8.6's, where the operator starts from a login identifier and can act only after the member's code.

## What the edit does not change

- Every other statement on a member-linked table, in every other package, takes a `MemberID` as before.
- The seam check admits only the lookup by login identifier in Story 4.2. A story that adds the lookup by host link changes the check itself.
- AD-10's roles and grants. The identity role holds the member row already (spine:142).
- The table schedule.

It does not touch the text of the other changesets of 24 and 25 December 2026, and can be applied before or after any of them.

**The spine's memlog** (`.memlog.md` in its folder, in the archive) gains one line in the form of its earlier `(change)` lines.

## Checks for whoever applies it

Run each from the repository root. The gate is the printed count. `grep -c` exits 1 when it prints 0.

```sh
S=_bmad-output/planning-artifacts/architecture/architecture-mentor-scaffold-2026-09-27/ARCHITECTURE-SPINE.md

# Before the edit: 1, 0.
grep -c -F 'Member-linked statements take a `MemberID`.' "$S"
grep -c -F 'with one exception: at sign-in, or on a request' "$S"

# After the edit: 0, 1, then one line reading "1", "1" and the path.
grep -c -F 'Member-linked statements take a `MemberID`.' "$S"
grep -c -F 'with one exception: at sign-in, or on a request' "$S"
git diff --numstat -- "$S"
```

After applying: the boundary gate and the secret scan run over the tree and the pushed range, and both pass. The status line of this file then reads "APPLIED" with the date, "under delegation (owner's instruction of 24 December 2026), awaiting the owner's ratification", and the line above is kept beneath it as the original status.

## If the owner does not ratify

Put the sentence back. The code can then meet the rule in its letter only: the lookup would take a new `MemberID` it has no use for, or the package would leave the check. The story's ruling 2 gives the cost of each.

## Rejected

- **No edit, and a `MemberID` handed to the lookup for the check's sake.** The check would be green and say something untrue.
- **A wider exception, "except the identity role".** That role also reads members' credentials and consent. Those statements know their member.
