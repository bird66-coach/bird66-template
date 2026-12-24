# Changeset: the approval words as an operator option, and "stage" freed from the lexicon

**Status:** APPLIED 24 December 2026 by Story 3.1's development, Group A0. Edits 1 and 2 are the archive's commit 0fe4d38726b027fa187baaa58a36f1fa497601fc, made as the machine account and not pushed: the push is the owner's. Edit 3 is in the development's first pull request. Each edit was applied by its quoted text. The line numbers written below are those of 8 October 2026 and have since moved: the two `epics.md` lines are at 100 and 927, the two PRD lines at 387 and 391, and Edit 2's bullet is the PRD's new line 414, after the bullet that closes FR-34's strict rules. The PRD's `updated:` line was left as it is (Story 3.1, delegated ruling 3). APPROVED by the owner on 8 October 2026 at the read of Story 3.1 (PR #4), all three edits. Prepared under FR-91.

**Why.** Two rulings taken at the read change governing text. Ruling 1 (option A, amended): the mentor must be able to name stages and give stage directions for some of the owner's customers, so "stage" leaves the pack's lexicon lists, and two PRD lines that name it as a wellbeing-profile term go stale. Ruling 4 (option D): five approval words ("safe", "approved", "compliant", "endorsed", "certified") become an operator option in the operator's own copy, refused by default, while the scaffold's own copy, the setup agent's output and the conformance report keep the whole approval list (§7.2). FR-34 lists the operator options, so the option is added there. The owner's words at the read: "we ship it out fairly tight as a default", and the operator may "toggle on and off certain guardrails"; the floor (FR-35) and the three CCR lists are never among them.

**What does not change.** `docs/companion-chatbot-requirements.yaml`'s starter lists are left as written: D-10 says the refined lists ship in the pack with the supplier's signature, and the pack is the refined list. Story 3.1's acceptance text (epics:762) still reads true. §7.2 stands.

## Edit 1 — the archived PRD, FR-31 and FR-32 (prd:386, prd:390)

Today (prd:386): `- The lexicon scope permits "progress", "level", "stage" and "score" in the mentor's teaching context, per the requirement set's note on its `core` profile (this PRD's teaching profile). These words still never describe the member's completion as a level or a score (FR-42), and a fixture checks completion phrasing.`

Becomes: `- The lexicon scope permits "progress", "level" and "score" in the mentor's teaching context, per the requirement set's note on its `core` profile (this PRD's teaching profile); "stage" is in no list, since a mentor may name stages and give stage directions (owner, 8 October 2026, Story 3.1 Ruling 1). These words still never describe the member's completion as a level or a score (FR-42), and a fixture checks completion phrasing.`

Today (prd:390): `- The operator decides whether the course position is shown (D-13). Wherever it is shown, its wording passes the wellbeing lexicon: no "progress", "level", "stage" or "score".`

Becomes: `- The operator decides whether the course position is shown (D-13). Wherever it is shown, its wording passes the wellbeing lexicon: no "progress", "level" or "score".`

## Edit 2 — the archived PRD, FR-34 (after the four stricter rules, prd:~411)

Add one bullet to FR-34's list of options:

`- Approval words in the operator's own copy ("safe", "approved", "compliant", "endorsed", "certified"): refused by default; the operator may permit them, as a revision (Story 3.1 Ruling 4 D). The scaffold's own copy, the setup agent's output and the conformance report keep the whole approval list (§7.2), and the claim words of that list ("certified safe", "clinically proven", "evidence-based treatment", "guaranteed", "risk-free") stay refused for every author (CCR-11, CCR-12). Default: refused.`

## Edit 3 — `epics.md`, the FR-34 inventory line and Story 3.8's options line (epics:84, epics:886)

Today (epics:84): `- FR-34: Operator options: persona and manner, crisis statement audio, "no decision-extracting turn", and the four strict options under neutral names. Three are fixed on this milestone. Every change is a revision and updates the privacy notice where it touches data.`

Becomes: `- FR-34: Operator options: persona and manner, crisis statement audio, "no decision-extracting turn", the four strict options under neutral names, and the approval words in the operator's own copy (refused by default). Three of the strict options are fixed on this milestone. Every change is a revision and updates the privacy notice where it touches data.`

Today (epics:886): `**And** the options are shown with their defaults: "no decision-extracting turn" (off), "strict: no dormant capability" (off), and "strict: no emotion inference", "strict: immediate waveform deletion" and "strict: no voiceprints" shown as fixed on in this milestone (FR-34; D-5)`

Becomes: `**And** the options are shown with their defaults: "no decision-extracting turn" (off), "approval words in my own copy" (refused; Story 3.1 Ruling 4 D), "strict: no dormant capability" (off), and "strict: no emotion inference", "strict: immediate waveform deletion" and "strict: no voiceprints" shown as fixed on in this milestone (FR-34; D-5)`

## How it is applied

By Story 3.1's development session at Group A0.3, after the owner's approval: Edits 1 and 2 as one commit in the archive, Edit 3 in the development pull request, and this file's status marked APPLIED with the archive commit named.
