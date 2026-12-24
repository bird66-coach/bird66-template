# Owner queue: Story 5.6

Everything Story 5.6 leaves for the owner, in one place. Started by the create step on 25 December 2026. A later step adds to it and marks what is done, with the date.

"The story" below is `_bmad-output/implementation-artifacts/5-6-the-voice-service-listen-and-speak-without-keeping-anything.md`. This file names no other business and not the owner.

## Decisions to ratify

Five, each taken under the standing instructions of 24 December 2026. Three were taken by the create step: each is set out with every option's cost in the story's "For the owner's read" and taken in its "Rulings taken under delegation". Two were taken by the code review, in its "Rulings taken under delegation at the code review". Read the third one first: it costs on every push.

1. **Listening and speaking run in one image** (delegated ruling 1). The two need different versions of NVIDIA's libraries at their newest, so the recogniser runs on a build from March 2026. Two containers would each be current, and you would rent and start two.
2. **This story proves the image only as far as it can without a GPU** (delegated ruling 2). The build of its library half (`gpu-libs`) shows that the libraries load; the `gpu` target, which adds the weights, has never been built anywhere. The first run on a GPU is Story 5.7's, in your Modal account. If it fails there, the choice above comes back to you.
3. **Every push runs the real voice in CI** (delegated ruling 3). It fetches about 3.6 GB. **Measured on 25 December 2026: 5 minutes 26 seconds, then 5 minutes 58 seconds** on the two runs so far, against the 10 to 15 estimated, and twice for a pull request. GitHub counts a private repository's minutes against your plan. A weekly run is the cheaper choice, and a fault could then stand for a week.
4. **The image listens on every address of its container** (review ruling 1). As built before the review it listened on loopback, which nothing in a container can reach; the check had set the address itself, so it could not see that. The deploy's token (Story 5.7) stands in front of it.
5. **A file the service wrote and deleted within a session is not something the check can see** (review ruling 2). It reads what the container holds after the session, as the criterion asks. Story 5.7 runs the container with a read-only root, which turns such a write into an error.

Three things to know, each settled by the record or by the story's own decisions:

- **After it is ready, the voice service writes nothing at all to its log,** not even that a sentence failed. The instance's log says that one did.
- **A member may wait three seconds** when the service is not sure they have finished. In the trial it doubted one finished sentence in six. Story 5.12 measures this on real phones.
- **The recogniser understands English only,** by its own model card.

Added by the development step on 25 December 2026, small and settled, for you to know:

- **How sure the check must be that speech is marked** was moved after measuring 140 utterances. Sentences must still read 0.9 or more. One word on its own must read 0.5, because under a second of sound the detector is less sure, even though the mark is there.
- **On an ordinary processor the voice is slow:** on GitHub's runner a sentence takes about twice as long to make as to hear, and a single word nearly four times. It is for tests. Real sessions need the GPU.

Added by the code review on 25 December 2026, small and settled, for you to know:

- **The bar for the control** (the same voice with the mark left out) is under 0.8: it read 0.58 once on a GitHub runner. A marked sentence has never read under 0.97.
- **While a member speaks a long turn, the service holds up to 32.5 seconds of their audio** in memory: 24 seconds before a piece is read, and 8 seconds kept for the end-of-turn detector. It goes when the piece is read and when the turn ends.
- **A turn of 15,000 characters is sent, and the turn goes on;** the earlier text said the turn ended there.
- **The `gpu` image has never been built.** Only its library half has, on this machine under emulation. Story 5.7's deploy is the first build and the first run.
- **The second run on GitHub** took 5 minutes 58 seconds; a word on its own took 4.7 times its length to make, a sentence 3, a long text 2.3.
- **The review's findings and patches** are in the story's Code Review Record: thirteen in code, each with a guard; the two rulings above; what it dismissed and why.

## Changesets to ratify

1. `docs/decisions/CHANGESET-voice-image-2026-12-25.md`: three edits to the architecture spine. The Stack table takes the older build, and the socket library in place of the two web packages; and the deferred question "one voice image or two" becomes "one image, still to run on a GPU". Applied on 25 December 2026 by the story's development, as written. If you overturn it, the three edits are listed there with their old text.

## Acts waiting

1. **Push the archive's commit.** Development added one line to the spine's memory log in your private archive (commit 70ebdd4 on its `main`, under the machine account's name) and did not push it.
   - Run `git push` in the archive, after reading `git show 70ebdd4`.

## Tests waiting

1. **The image on a real GPU.** It needs your Modal account, and Story 5.7 gives the command. What should be seen: the service becomes ready, writes the stock sample's passage word for word, speaks four sentences that each carry the mark, and reports that the recogniser runs on the GPU and not on the processor.
2. **The `gpu` target built whole.** Only `gpu-libs` (its libraries, without the weights) has been built, here under emulation. The build adds about 5.5 GB of weights and needs an x86-64 machine with the disk for them; Story 5.7's deploy is where it happens. What should be seen: the build ends in `linkcheck.py`'s line that the CUDA libraries load, then the service's `ready` on the GPU.
