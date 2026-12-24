# Owner queue: Story 5.4

Everything Story 5.4 leaves for the owner, in one place. Started by the create step on 25 December 2026. A later step adds to it and marks what is done, with the date.

"The story" below is `_bmad-output/implementation-artifacts/5-4-the-openai-model-adapter-and-choosing-a-model.md`. This file names no other business and not the owner.

## Decisions to ratify

Four, each taken under the standing instructions of 24 December 2026. Each is in the story's section "Rulings taken under delegation", and set out with every option's cost in "For the owner's read". Read the first first.

1. **The mentor never switches vendor by itself** (Ruling 1). The console shows whether a second vendor is ready. If your vendor goes down, the mentor does not answer until you choose the other one, publish, and the checks pass.
2. **The second vendor's key goes in two new variables,** `INSTANCE_SECOND_VENDOR_API_KEY` and `INSTANCE_SECOND_VENDOR_ENDPOINT` (Ruling 2). What you have deployed needs no change.
3. **A vendor whose terms are not complete cannot be chosen** (Ruling 3). It is shown as "Fixtures only", with what is missing.
4. **On Azure, a reply must name the model with its version date** (Ruling 4). If your Azure resource answers without the date, Azure will not serve until a later release. The second test below tells you.

Three things to know, each settled by the record or by the story's own decisions:

- **Changing vendor asks every member to read "who sees your words" again,** because the text changes.
- **With an OpenAI key and no Anthropic key, no model is chosen for you.** Claude Opus 5.5 is the default only where Anthropic has a key. Until you choose, the mentor does not answer.
- **The money shown on the Overview is an estimate** from list prices. For Azure they are OpenAI's prices, because Azure's were not read. The vendor's bill is the true figure.

## Changesets to ratify

None.

## Acts waiting

Each only if you want OpenAI, as your vendor or as a fallback.

1. **Zero retention or modified abuse monitoring.** OpenAI grants either on request, through its sales team. For Azure, Microsoft has a form, linked from its page "Abuse monitoring" for Azure OpenAI. **This one has a date.** Microsoft ends modified abuse monitoring for models first released on or after 15 January 2027. For older models, which are the ones in this story, it goes on "for customers with an existing approval". So if you may want Azure, apply before that day: its page does not say that anyone can apply after it.
2. **The second key, once this story is deployed.** In Railway, open the instance's service, then Variables. Add `INSTANCE_SECOND_VENDOR_API_KEY`. For Azure, also add `INSTANCE_SECOND_VENDOR_ENDPOINT` with `https://<your resource>.openai.azure.com/openai/v1`. Then record the vendor's terms in the console, under Vendors and processors.
3. **For Azure alone:** set the deployment to "Opt out of automatic model version upgrades". The console asks you to confirm it.

## Tests waiting

Each runs once this story is developed, on your own machine, in the repository's `server` directory. No key is held where the software is built, so nothing yet shows that these models answer as themselves.

1. **OpenAI.** With your key in the variable `LIVE_OPENAI_KEY`:

   ```text
   go test -count=1 -tags live -run TestLiveOpenAI -v ./adapters/model
   ```

   What should be seen: `ok`, a line for each of the four models that says it answered as itself, and one that says the cache was read.
2. **Azure, if you use it.** With `LIVE_AZURE_KEY`, `LIVE_AZURE_ENDPOINT`, `LIVE_AZURE_DEPLOYMENT` and `LIVE_AZURE_MODEL` (the model with its date, such as `gpt-6.1-terra-2026-10-26`):

   ```text
   go test -count=1 -tags live -run TestLiveAzure -v ./adapters/model
   ```

   What should be seen: `ok`, and the name the deployment answered with. If it is the name without the date, decision 4 above comes back to you.
