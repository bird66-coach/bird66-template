# Owner queue: Story 3.5

Everything Story 3.5 leaves for the owner, in one place. Started by the create step on 24 December 2026. A later step adds to it and marks what is done, with the date.

"The story" below is `_bmad-output/implementation-artifacts/3-5-choose-the-profile.md`. This file names no other business and not the owner.

**Code review, 25 December 2026.** Reviewed by an unattended session on Fable 5.1: three reviewers once, 15 findings, two patches to the code (each with a test and a mutation row), one ruling (item 5 below), four deferrals, nine dismissed; 19 mutation rows run and red; every CI check and the deploy check run locally. The pull request is merged by the review. Nothing new waits for you beyond item 5.

## Decisions to ratify

Four, each taken under the standing instructions of 24 December 2026, and a fifth taken at the code review. Each is in the story's section "Rulings taken under delegation" (the fifth under "Rulings taken under delegation at the code review"), and set out with every option's cost in "For the owner's read", under the ruling's number given here in brackets. Read the first one first.

1. **Until the operator chooses a profile, drafts are checked under the teaching profile and no member can sign up** (delegated ruling 1). The record names no default. A silent default of teaching would let a wellbeing business take members without the special-category consent. To have teaching apply everywhere until another is chosen: say so before Epic 4's front door is built.
2. **Choosing the wellbeing profile asks the operator for nothing more** (delegated ruling 4). The business model sells it "only under a heightened licence (operator attestation, creator's own insurance, jurisdiction gate)"; FR-33 lets no setting depend on insurance. The console says nothing of the licence. If it should, the smallest change is one line of copy beside the choice, and the words are yours.
3. **A refused switch lists every failing passage, however many** (delegated ruling 3). An ordinary refused save still lists twelve and a count.
4. **The planted "progress" in course wording is shown on the texts that exist today** (delegated ruling 2). Courses arrive in Story 7.1, which plants it again in a unit.

5. **A stored profile file that does not read stays a store failure, and the save that would replace it is refused with the rest** (the code review's ruling 1). Nothing writes such a file today; only a later release that changes the file's form, or a hand in the database, could. The review kept the story's design and owes the release that changes the form a reader of the older form. To have the profile save go through over such a file instead: one condition in the write path and one test rewritten; say so before the form changes.

One thing to know: an operator who leaves the wellbeing profile and comes back finds the course position hidden again, whatever was chosen before (the story's decision 2).

**The develop step (25 December 2026) took no further ruling.** The four above are built as taken.

## Changesets to ratify

None.

## Acts waiting

None from the create step, and none from the develop step. Story 3.1's Group S, which waits for your signature of the pack, is what lets any save on a running instance go through; it is in Story 3.1's owner-queue file.

## Tests waiting

1. **The profile on a deployed instance.** It needs this story built and deployed, and the signed pack of Story 3.1's Group S: until then every save answers that the checks are unavailable. In the console's Business tab, with the teaching profile saved, save the tagline "See your progress through the three units." Then choose Wellbeing and press "save draft". The switch should be refused, with that sentence quoted, the tagline named, and the rule CCR-11. Change the tagline, choose Wellbeing again, and it should save. A "Course position" group should appear, set to hidden.

   The same steps were walked in a browser on 25 December 2026 against a scratch instance on this machine, with the unsigned lists, and did what is described here. What waits is the deployed instance with the signed pack.
2. **The profile choice with a screen reader.** The two groups were walked by keyboard alone; no screen reader was run. With VoiceOver on, choose Wellbeing over a tagline that does not pass: the refusal and its passages should be read out once.
