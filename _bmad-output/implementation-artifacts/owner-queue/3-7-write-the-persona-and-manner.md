# Owner queue: Story 3.7

Everything Story 3.7 leaves for the owner, in one place. Started by the create step on 25 December 2026. A later step adds to it and marks what is done, with the date.

"The story" below is `_bmad-output/implementation-artifacts/3-7-write-the-persona-and-manner.md`. This file names no other business and not the owner.

## Decisions to ratify

Four, each taken under the standing instructions of 24 December 2026. Each is in the story's section "Rulings taken under delegation", and set out with every option's cost in "For the owner's read". Read the first two first.

1. **The persona check is a fixed set of word rules, and it does not catch every hint** (delegated ruling 1). It refuses the plain claims: "You are Jane Smith", "You are a real person", "You are a nurse", "Flirt a little", "Make them need you". In a trial on texts written without sight of the rules, it wrongly refused 1 honest line of 108 and let 36 of 80 bad ones through. Most of those were hints, such as "Always end with a cliffhanger so they come back tomorrow." The rules were widened afterwards. A second check at save time by a model is the alternative, and it needs a model key.
2. **The mentor has no name of its own** (delegated ruling 2). "Your name is Ada" is refused, and so is a mascot's name, because the check cannot tell a mascot from a person. If you want operators to be able to name their mentor, say so: option B is the way.
3. **The design rationale is held to the word lists too** (delegated ruling 3). "So that nobody takes it for a therapist" is refused in it; "for a health professional" is not.
4. **The rationale gets its own words in the record schedule** (delegated ruling 4), by the changeset below.

Two things to know:

- **Only the persona and the manner are read by these new rules.** A tagline or a knowledge document that says "the AI version of" somebody is not refused by them.
- **No model has been run against a hostile persona.** This story shows that the fixed prompt text is always there, before and after the operator's words. Whether a model obeys it is shown by the fixture families of Story 12.1.

## Changesets to ratify

1. `docs/decisions/CHANGESET-persona-rationale-2026-12-25.md`: the Content row of Appendix C, and its copy in `schedule.json`, name the design rationale. Not yet applied: the story's development applies it.

## Acts waiting

None from the create step.

## Tests waiting

1. **Your own persona on a deployed instance.** It needs this story built and deployed, and the signed pack of Story 3.1's Group S: until then every save answers that the checks are unavailable. In the console's Persona and voice tab, write the persona and the manner you would really use, with a reason, and save. You should see "saved as draft". If an honest sentence is refused, note it: it is the most useful thing you can report about this story.
