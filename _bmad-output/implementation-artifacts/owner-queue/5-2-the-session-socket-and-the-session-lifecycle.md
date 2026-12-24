# Owner queue: Story 5.2

Everything Story 5.2 leaves for the owner, in one place. Started by the create step on 25 December 2026. A later step adds to it and marks what is done, with the date.

"The story" below is `_bmad-output/implementation-artifacts/5-2-the-session-socket-and-the-session-lifecycle.md`. This file names no other business and not the owner.

## Decisions to ratify

Four, each taken under the standing instructions of 24 December 2026. Each is in the story's section "Rulings taken under delegation", and set out with every option's cost in "For the owner's read". Read the first two first.

1. **The spend ceiling is US dollars for one UTC day, and a restart starts the count again** (Ruling 3). The count is kept in memory, as the architecture says, so a redeploy forgets it. A monthly ceiling would be forgotten the same way and would rarely hold. When it is reached, new sessions are refused until the next day; open ones go on.
2. **A member who starts a second session is refused while the first is connected, and replaces it once it has dropped** (Ruling 1). A second device cannot cut off a conversation, and a page reload does not lock the member out.
3. **A session lasts at most four hours** (Ruling 2). It is one constant.
4. **A development build opens sessions on a draft pack** (Ruling 4). A release never does, and until Story 6.11 a release opens no session at all.

## Changesets to ratify

1. `docs/decisions/CHANGESET-websocket-library-2026-12-25.md`: one row in the architecture's Stack table, `coder/websocket` v1.8.17. Not yet applied: the story's development applies it.

## Acts waiting

1. **The stop time on an instance you have already deployed.** Railway gives a stopping service no time by default, so members would see a lost connection and not "this session has ended". Do it once this story is built and deployed. In Railway, open the instance's service, then Variables, then New Variable: name `RAILWAY_DEPLOYMENT_DRAINING_SECONDS`, value `30`. Apply the change. A new deployment made from the setup guide will have it already.

## Tests waiting

None from the create step. A release opens no session until Story 6.11, so nothing of this story can be tried on your deployed instance before then.
