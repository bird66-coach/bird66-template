# Owner queue: Story 5.7

Everything Story 5.7 leaves for the owner, in one place. Started by the create step on 25 December 2026. A later step adds to it and marks what is done, with the date.

"The story" below is `_bmad-output/implementation-artifacts/5-7-deploy-the-voice-service-to-the-operators-gpu.md`. This file names no other business and not the owner.

## Decisions to ratify

Five, each taken under the standing instructions of 24 December 2026. Each is in the story's section "Rulings taken under delegation", and set out with every option's cost in "For the owner's read". Read the first first.

1. **The voice service runs as a Modal Server and not as a web Function** (Ruling 1). Modal keeps what passes through a Function for up to seven days, which would be members' voices and words. It keeps nothing that passes through a Server.
2. **The GPU runs in the broad area around the region you choose** (Ruling 4): 15 per cent more than letting it run anywhere in the world, about $1.11 an hour in place of $0.96.
3. **An idle GPU stops after five minutes** (Ruling 5): about nine US cents after each last session.
4. **Opening the console does not start the GPU** (Ruling 3). The Overview shows what the instance last saw, with its time, and a button asks again. A press on a sleeping GPU costs about nine cents for the idle time, and the start on top. A GPU that never sleeps would cost about $810 a month.
5. **No memory snapshots** (Ruling 2). If the measured wait is too long, this is the first thing to look at again.

Two things to know, each settled by the record or by the story's own decisions:

- **Once this story is built, no session opens without a GPU,** except in a development build. The UX contract says so already.
- **The region can never be changed.** Another region is a second deployment, beside the first, and you stop the first yourself.

## Changesets to ratify

1. `docs/decisions/CHANGESET-voice-host-2026-12-25.md`: four edits to the architecture spine and one to the epics. AD-7's sentence on the timeout; the version of Modal's client, 1.5.5 to 1.7.1, in both files; the deferred question on long connections; and the name of the nearest region in escalation 4. Not applied yet: the story's development applies it.

## Acts waiting

All of these come after the story is developed. The setup guide will have them step by step, in "The voice service on a GPU". Run each command from the root of your repository.

1. **A Modal workspace,** kept for this alone, with a payment method, which Modal requires. Then, on your own machine: `voice/modal.sh setup`.
2. **The region.** Choose one of `us-east`, `us-west`, `ca-central`, `eu-west`, `ap-south` or `ap-southeast-2`, the one nearest your members. For members in Australia that is `ap-southeast-2`, which is Sydney.
3. **The deploy:** `VOICE_REGION=ap-southeast-2 voice/modal.sh deploy voice/host/app.py`, with your region in place of that one. It prints the address of the service.
4. **The token:** `voice/modal.sh workspace proxy-tokens create --name instance`. It shows an id and a secret, the secret once.
5. **Two variables on Railway,** on the instance's service: `INSTANCE_TTS_ENDPOINT`, the address; and `INSTANCE_TTS_TOKEN`, the id, a full stop, then the secret. Apply the change with **Deploy**.
6. **The terms record,** in the console's tab from Story 4.1: a GPU host named Modal, with the host exactly as in the address. Read Modal's terms and its data processing addendum first (`modal.com/legal/terms`, `modal.com/legal/dpa`). On 25 December 2026 both read "Effective May 2026", and the terms said Modal would not train on customer data without written consent, and that its own people may use it only to provide the service and mend it. Publish it before the first member joins: publishing it later asks every member again.

## Tests waiting

Each needs the deploy above. None has been run by anyone.

1. **The first run on a GPU,** which is also the other half of Story 5.6's sixth criterion. In the console's Overview, press "Ask the GPU now". What should be seen: "starting", then "ready", and the seconds it took. Then, in the `voice` folder, with the environment its `README.md` sets up on a Mac: `.venv/bin/python check/smoke.py -host <the address>`. What should be seen: at least nine in ten of the stock passage's words heard in order, and four texts spoken that each carry the mark. If it never becomes ready, the reason is in the app's log on Modal's site.
2. **The door:** `voice/modal.sh check door <the address>`. What should be seen: a line for each question, each `ok`, the last saying how a fifth connection was refused. It takes a minute once the GPU is awake.
3. **The cold start, for A-2:** `voice/modal.sh check cold <the address>`. About 45 minutes and less than a dollar. What should be seen: five figures, the middle one and the worst. Write them here: ________.
4. **The long connection:** `voice/modal.sh check hold <the address>`. Four hours and ten minutes, and about $4.60. What should be seen: `held for 15000 s`, and a sentence spoken at the end. If the host ends it sooner, the check names the second. Run it again: Modal can take a GPU away at any moment, so one early end proves nothing. If two runs end at about the same second, that is a limit, and the longest session has to come down to it.
