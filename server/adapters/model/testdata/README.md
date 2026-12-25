# Where these streams came from

Each `.sse` file is the body of one reply of the vendor's streaming call, as a local server hands it
to the real client, byte for byte. **All of them were written by hand** on 25 December 2026, from the
vendor's page on streaming messages. None is a recording, and no member's words are in any.

A line that starts with a colon would be a comment in the stream itself. The origin is written here
instead, so that writing a file again does not lose it.

| File | What it holds |
|---|---|
| `reply.sse` | a good reply: a thought, a ping, an event no client knows, and space at both ends |
| `silent.sse` | a reply of space alone |
| `refused-at-once.sse`, `refused-midway.sse` | the vendor declines, before any text and after some |
| `cut-midway.sse`, `cut-before-the-end.sse` | the stream closes in the text, and just before its last event |
| `overloaded-midway.sse` | the vendor reports itself overloaded after the reply began |
| `not-json.sse`, `error-not-json.sse` | an event, and an error event, that is not JSON |
| `another-model.sse` | another model answers than the one asked for |
| `text-first.sse` | text before the first event |

The tests of how a reply ends serve `reply.sse` and `silent.sse` with the one stop reason replaced.

`recorded.sse` is the one file a machine writes: `go test -tags live ./adapters/model -record`, with
the owner's key in `LIVE_MODEL_KEY`, puts the first live reply there. It is not in the tree until that
has been run. The planted events above are in no recording, so it takes the place of none of them.
