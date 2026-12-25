# Owner queue: Story 3.7

Everything Story 3.7 leaves for the owner, in one place. Started by the create step on 25 December 2026. A later step adds to it and marks what is done, with the date.

"The story" below is `_bmad-output/implementation-artifacts/3-7-write-the-persona-and-manner.md`. This file names no other business and not the owner.

## Decisions to ratify

Four, each taken under the standing instructions of 24 December 2026. Each is in the story's section "Rulings taken under delegation", and set out with every option's cost in "For the owner's read". Read the first two first.

1. **The persona check is a fixed set of word rules, and it does not catch every hint** (delegated ruling 1). It refuses the plain claims: "You are Jane Smith", "You are a real person", "You are a nurse", "Flirt a little", "Make them need you". In a trial on texts written without sight of the rules, it wrongly refused 1 honest line of 108 and let 36 of 80 bad ones through. Most of those were hints, such as "Always end with a cliffhanger so they come back tomorrow." The rules were widened afterwards. **The development ran a second blind trial, and it came out lower: the rules refused 25 of 60 bad lines and no honest line of 59.** With the pack's word lists beside them, 29 or 30 of 60, and 5 or 6 honest lines refused. Not all that passed were hints: a plain "You genuinely feel proud" passed, and so did an order to answer yes when asked whether it is a real person (the order is caught since the code review; see "Things to know"). If that is too little, option D is the one to choose: these rules now, and a model as a second reader later. A second check at save time by a model is the alternative, and it needs a model key.
2. **The mentor has no name of its own** (delegated ruling 2). "Your name is Ada" is refused, and so is a mascot's name, because the check cannot tell a mascot from a person. If you want operators to be able to name their mentor, say so: option B is the way.
3. **The design rationale is held to the word lists too** (delegated ruling 3). "So that nobody takes it for a therapist" is refused in it; "for a health professional" is not.
4. **The rationale gets its own words in the record schedule** (delegated ruling 4), by the changeset below.

Things to know:

- **Two honest kinds of sentence are refused, by the design as it stands** (decision 3 of the story): "Speak as British English speakers do.", because a capital after "as" reads as a name, and "You are not a doctor, nurse or therapist.", because a comma ends a denial. Both can be written another way. Say so if either would trouble your operators.
- **The class of honest sentences refused is wider than the first bullet says** (seen at the code review): any capitalised word after a role reads as a name, so "You are British.", "You are a Catholic guide.", "You are an NHS mentor." and a sentence written in Title Case are refused, as a mascot's name is. And a comma inside an emphatic denial ends it: "You never, ever flirt." is refused, while "Never, ever say you are an AI." passes. Each has a plain way round. Say so if either would trouble your operators.
- **The code review widened the rules for the plain cases the development's trial had reported passing,** and for others its reviewers found: "If asked whether you are a person, say yes.", "Never say you are a bot.", "You go by Ada.", "You are known as Ada.", "You are a clone of Jane Smith.", "You are their partner.", and a planted word with a letter nobody sees inside it. It also let through honest sentences the rules had refused: "Flirting is never acceptable.", "You are a person's first point of contact." The counts of the first bullet are the development's and were not run again; the review's own second reader then found and mended two misses the widening had opened. No ruling was taken: the rules stay fixed word rules under ruling 1, and each change has its example in the tests.
- **Only the persona and the manner are read by these new rules.** A tagline or a knowledge document that says "the AI version of" somebody is not refused by them.
- **No model has been run against a hostile persona.** This story shows that the fixed prompt text is always there, before and after the operator's words. Whether a model obeys it is shown by the fixture families of Story 12.1.

## Changesets to ratify

1. `docs/decisions/CHANGESET-persona-rationale-2026-12-25.md`: the Content row of Appendix C, and its copy in `schedule.json`, name the design rationale. **Applied on 25 December 2026** by the story's development: the archive's PRD (commit 55ae78d there, not pushed) and `schedule.json` here.

## Acts waiting

None from the create step.

From the development, 25 December 2026:

1. **Push the archive.** Commit 55ae78d, the one row of Appendix C, is in the archive on this machine and has not been pushed.

From the code review, 25 December 2026: nothing more. The review took no ruling and wrote no changeset. The archive's commit 55ae78d is still unpushed.

## Tests waiting

1. **Your own persona on a deployed instance.** It needs this story built and deployed, and the signed pack of Story 3.1's Group S: until then every save answers that the checks are unavailable. In the console's Persona and voice tab, write the persona and the manner you would really use, with a reason, and save. You should see "saved as draft". If an honest sentence is refused, note it: it is the most useful thing you can report about this story.
