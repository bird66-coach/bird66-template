# Owner queue: Story 5.3

Everything Story 5.3 leaves for the owner, in one place. Started by the create step on 25 December 2026. A later step adds to it and marks what is done, with the date.

"The story" below is `_bmad-output/implementation-artifacts/5-3-the-anthropic-model-adapter.md`. This file names no other business and not the owner.

## Decisions to ratify

Four at the create step, each taken under the standing instructions of 24 December 2026. Each is in the story's section "Rulings taken under delegation", and set out with every option's cost in "For the owner's read". Read the first first. The code review of 25 December 2026 took five more, under "Rulings taken under delegation at the code review" in the story; item 5 below.

1. **An email address or IP address that a member says or types is replaced before the vendor sees it** (Ruling 3). The record keeps the member's own words. The mentor cannot read an address back, and an address spoken as words is not recognised and is sent. The develop step widened the rule after a check of the finished code: it also finds an address straight after a label ("IPv6:"), one whose numbers are filled out with zeros, and a mailbox name with a curly apostrophe. The code review widened it once more: an address straight after a label made of hex letters or digits alone ("added:", "bad:", "12345:") is found too.
2. **The software holds a short list of the models it accepts** (Ruling 1): Claude Opus 5.5, Claude Sonnet 5.5 and the dated form of Claude Haiku 4.5. A new model waits for a release. The vendor's pages were read again on 25 December 2026: the prices are as listed, and the vendor now calls all three models legacy. It retires Claude Haiku 4.5 "not sooner than October 15, 2026", which is past, so it may go at any time. Nothing uses that row yet.
3. **The vendor's answer is checked on every reply, before its first word** (Ruling 2). If the vendor answers with another model, the member hears nothing rather than an untested model.
4. **The three `INSTANCE_MODEL_*` variables go** (Ruling 4). The model is part of a revision instead. Until Story 5.4's tab, an operator has the default, Claude Opus 5.5.
5. **The code review's five rulings** (the story, "Rulings taken under delegation at the code review"): a reply from another model is billed at that model's prices; a way of thinking that is none of the software's own is refused before the call; the record of a save that brings the default model names that file's check; the vendor client's redirect refusal stays with Story 5.4, whose design names it, so that until then an endpoint of yours that redirects could pass the key and a member's words on (the vendor's own does not, and no member is answered before Story 5.5); and the widening of item 1.

## Changesets to ratify

None.

## Acts waiting

1. **The old variables, on an instance you have already deployed.** Do it before the version that holds this story is deployed. In Railway, open the instance's service, then Variables. If `INSTANCE_MODEL_COACH`, `INSTANCE_MODEL_ESCALATION` or `INSTANCE_MODEL_CLASSIFIER` is there, remove it and apply the change. The instance reads none of them now, and says nothing if one is still set. Once Story 3.8 is built, an instance that finds one refuses to start.

## Tests waiting

1. **The live test. Ready to run since 25 December 2026.** It needs a key of yours from the vendor's console and costs less than five US cents. On your own machine, in the repository's `server` directory, with the key in the variable `LIVE_MODEL_KEY`:

   ```text
   go test -count=1 -tags live -run TestLive -v ./adapters/model
   ```

   What should be seen: `ok`, and a line for each of the three models that says it answered as itself, `claude-opus-5-5` among them. The short name `claude-haiku-4-5` should be shown to stand for the dated one. No earlier test shows any of this, because no key is held where the software is built.
