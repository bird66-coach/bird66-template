# Owner queue: Story 3.4

Everything Story 3.4 leaves for the owner, in one place. Started by the create step on 25 December 2026. A later step adds to it and marks what is done, with the date.

**Checked at the code review, 25 December 2026:** every ruling, the changeset, the acts and the tests of the story are here, and the review adds nothing. Test 7 could be simulated with a clipboard permission granted over the browser's debugging protocol; it is left, since you press the button during act 2 in any case.

"The story" below is `_bmad-output/implementation-artifacts/3-4-publish-and-serve-only-a-passed-snapshot.md`. This file names no other business and not the owner.

## Decisions to ratify

Eight, the first seven taken by the create step and the last by the develop step, each under the standing instructions of 24 December 2026. Each is in the story's section "Rulings taken under delegation", and set out with every option's cost in "For the owner's read" under the same number. Read the first two first.

1. **After a restart or a code deploy, the last passed snapshot is served again without a new publish** (delegated ruling 2). A restart of the same build serves at once, even with GitHub down. A new build serves once GitHub shows that the deployed code commit, which carries the same content, passed. If GitHub is down at that moment, nothing is served until it answers.
2. **A `conformance` status posted by any workflow in the operator's repository counts** (delegated ruling 3). Story 1.6 left this for you. A person with write access to the repository could forge one. Binding it to the one workflow needs a third App permission, "Actions: read", on every operator's App, and narrows the gap without closing it. To take that: say so before the first operator makes an App.
3. **A passed revision stays passed** if someone runs its checks again and they fail (delegated ruling 4).
4. **A seed in a draft is still refused only by CI, after publishing** (delegated ruling 5). An earlier refusal was owed to Story 3.2, then to this one, and now has no story. If you want it, name the story: it means moving about 700 lines of the boundary gate and its list into the instance.
5. **The commit is written on the revision's row** (delegated ruling 1), with the changeset below.
6. **If a new supplier pack refuses an operator's own addition, no snapshot is served, and the console stays open and says why** (delegated ruling 6). Nothing can reach this before Story 3.8.
7. **The story is not split** (delegated ruling 7), though the sprint file marks it as large.
8. **A failed revision whose own checks are run again and pass is taken as passed, though it is no longer the newest one published** (delegated ruling 8). It is served only if nothing newer has passed. So if you published one version, saw it fail, published a second that failed too, and then re-ran the first one's checks to green, the first is what members get. The other choice, passing only the newest published, leaves members on an older version than the one CI approved. While the instance runs it looks again only at the newest one published; an older one is looked at once, after a restart.

## Changesets to ratify

1. **`docs/decisions/CHANGESET-published-commit-2026-12-25.md`**: two edits to the architecture spine. AD-10: the commit may change with the status, and the console role may ask whether a revision was served under a given prompt hash. AD-13: after a code deploy, a later passed commit that carries the same snapshot counts as its evidence. **Applied 25 December 2026** by the develop step, as written, with its counts run before and after. The file says what follows if you do not ratify either.

## Acts waiting

None is done by an agent. The first five wait for the story to be developed and merged, for the owner's signature on the pack (Story 3.1's Group S: until then no draft can be saved, so there is nothing to publish), and for an instance deployed from a private copy of the template. Use the test project of Story 2.11's queue, not this repository.

1. **Name the repository.** On Railway, the `instance` service, **Variables**: `INSTANCE_GITHUB_REPOSITORY`, the value `owner/name` of the copy. Apply with **Deploy**.
2. **Make the App.** In the console, the Revisions tab, "Connect GitHub": say whether the repository belongs to a person or an organisation, press the button, and on GitHub's page choose **Create GitHub App**. Back in the console, copy the private key at once: it is shown once.
3. **Store the two values.** On Railway, the same **Variables**: `INSTANCE_GITHUB_APP_ID` and `INSTANCE_GITHUB_APP_PRIVATE_KEY`. Apply with **Deploy**.
4. **Install the App** on that one repository, from the link the console gives: **Only select repositories**.
5. **Let the App push.** On GitHub, the repository's **Settings**, **Rulesets**, the default branch's ruleset, **Bypass list**, **Add bypass**: the App, "Always allow". If a ruleset covers tags, the same there.

6. **Push one line in the planning archive.** The changeset's decision was noted in the spine's log there, as Story 3.2's was: one local commit, `ee7bf14`, on the archive's `main`, not pushed. It waits for nothing. Story 3.4 does not depend on it.

## Tests waiting

Each needs acts 1 to 5.

1. **GitHub accepts the form.** During act 2. Seen: GitHub's page with the App's name filled in, and the permissions Contents (read and write) and Commit statuses (read-only), with nothing beyond the metadata read GitHub adds itself. If GitHub shows an error in place of the page, tell development: the story's decision 1 names the one word to change.
2. **A publish passes and is served.** Save a change in the Business tab, open Revisions, press "publish". Seen: `checking`, and some minutes later `passed`, marked `served`; on GitHub one commit by the App that touches only `content/`, and a tag `revision-` and the identifier whose message has four lines. **If the row stays `checking` and says the tag was refused,** and no ruleset covers tags, GitHub asks for a permission the App does not have: tell development, since that changes AD-13.
3. **The App's push outside `content/` turns red.** This closes Story 3.3's fourth waiting test. With the App's installation token, push one commit to a scratch branch that changes a file outside `content/`. Seen: `build gate (push)` failed at its guard step, naming the actor ending `[bot]`. Delete the branch afterwards.
4. **A publish deploys nothing.** After test 2. Seen: no new deployment on either Railway service.
5. **A code deploy keeps the mentor's snapshot.** Merge a small code change by pull request. Seen: the Overview's "Publishing" row says first that the newest commit is being checked, then that it is not running yet, then that there is no draft to publish; the same revision is marked `served` again without a publish; a second tag ends with the first twelve characters of the merge commit.
6. **A restart with GitHub refused.** Suspend the App's installation (GitHub, the installation's page, **Suspend**) and restart the instance on Railway. Seen: the same revision still `served`, and publishing off with the reason. Then unsuspend it.
7. **The copy button on the key screen.** During act 2, press it, and paste into the hosting variable. The browser the walk used refuses the clipboard, so only the sentence that stands in for it was seen ("The browser did not copy the key. Select the text and copy it.").
