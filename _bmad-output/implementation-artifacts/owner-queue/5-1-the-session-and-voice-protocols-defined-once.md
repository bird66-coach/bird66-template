# Owner queue: Story 5.1

Everything Story 5.1 leaves for the owner. Started by the create step on 24 December 2026. A later step adds to it and marks what is done, with the date. This file names no other business and not the owner.

The story file is `_bmad-output/implementation-artifacts/5-1-the-session-and-voice-protocols-defined-once.md`.

## Decisions to ratify

Both were taken under the standing instructions of 24 December 2026, and are recorded in the story's "Rulings taken under delegation". Their options and costs are under "For the owner's read".

1. **Audio travels as base64 text inside the JSON message** (Ruling 1, option A). Every message is then one frame that the schema describes in full. It costs a third more data: about 0.5 Mbit a second while the mentor speaks. The other two options send raw bytes, which the drift check cannot see. To choose otherwise: say so before Story 5.2 is developed. After the first shell is in a store, the change is a new protocol version.
2. **Eight stale comments in the two shells wait for Stories 10.2 and 10.5** (Ruling 2, option B). They name a test file that has moved, and three say it checks something it no longer checks. Those stories replace the code six of them sit in, and correct the other two. To have them corrected sooner: say so. It needs both app builds and a run on both simulators.

3. **On the voice socket the instance ignores a message type it does not know** (taken by the develop step, 24 December 2026; the story's Completion Notes). The story said it answers with an error, but gave the instance no error message on that socket. To choose otherwise: say so before Story 5.8 is developed, which would then add one.

## Changesets to ratify

None. The story follows the governing documents as written.

## Acts waiting

None.

## Tests waiting

None. The story has no screen and needs no device.

## What no independent agent has re-read

- The corrections made after the create step's one validation round. The develop step built from them and found one contradiction, item 3 above.
- The corrections made after the develop step's one validation round, listed in the story's Completion Notes. The tests and the mutation table ran again over them. The code review reads them next.
