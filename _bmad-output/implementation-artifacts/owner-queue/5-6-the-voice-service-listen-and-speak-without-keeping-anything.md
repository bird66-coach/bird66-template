# Owner queue: Story 5.6

Everything Story 5.6 leaves for the owner, in one place. Started by the create step on 25 December 2026. A later step adds to it and marks what is done, with the date.

"The story" below is `_bmad-output/implementation-artifacts/5-6-the-voice-service-listen-and-speak-without-keeping-anything.md`. This file names no other business and not the owner.

## Decisions to ratify

Three, each taken under the standing instructions of 24 December 2026. Each is in the story's section "Rulings taken under delegation", and set out with every option's cost in "For the owner's read". Read the third one first: it costs on every push.

1. **Listening and speaking run in one image** (delegated ruling 1). The two need different versions of NVIDIA's libraries at their newest, so the recogniser runs on a build from March 2026. Two containers would each be current, and you would rent and start two.
2. **This story proves the image only as far as it can without a GPU** (delegated ruling 2). Its build shows that the libraries load. The first run on a GPU is Story 5.7's, in your Modal account. If it fails there, the choice above comes back to you.
3. **Every push runs the real voice in CI** (delegated ruling 3). It fetches about 3.6 GB and may take 10 to 15 minutes, twice for a pull request. That is an estimate: the development step replaces it with the measured time. GitHub counts a private repository's minutes against your plan. A weekly run is the cheaper choice, and a fault could then stand for a week.

Three things to know, each settled by the record or by the story's own decisions:

- **After it is ready, the voice service writes nothing at all to its log,** not even that a sentence failed. The instance's log says that one did.
- **A member may wait three seconds** when the service is not sure they have finished. In the trial it doubted one finished sentence in six. Story 5.12 measures this on real phones.
- **The recogniser understands English only,** by its own model card.

## Changesets to ratify

1. `docs/decisions/CHANGESET-voice-image-2026-12-25.md`: three edits to the architecture spine. The Stack table takes the older build, and the socket library in place of the two web packages; and the deferred question "one voice image or two" becomes "one image, still to run on a GPU". Not yet applied: the story's development applies it.

## Acts waiting

None from the create step.

## Tests waiting

1. **The image on a real GPU.** It needs your Modal account, and Story 5.7 gives the command. What should be seen: the service becomes ready, writes the stock sample's passage word for word, speaks four sentences that each carry the mark, and reports that the recogniser runs on the GPU and not on the processor.
