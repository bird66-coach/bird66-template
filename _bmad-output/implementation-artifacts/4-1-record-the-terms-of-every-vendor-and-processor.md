---
baseline_commit: 2044350
---

# Story 4.1: Record the terms of every vendor and processor

Status: done

<!-- Created 25 December 2026 by bmad-create-story, in an unattended session, against 2044350, which is `main` after Story 3.8's create step (#23). Every cite is against 2044350 unless it names the archive or a branch; the archive is read at its own `main`, 0fe4d38.

Read by the session itself, with no extraction agents: this story's block in epics.md and every later line that uses a processor terms record (4.2, 4.4, 4.8, 5.3, 5.4, 5.7, 5.11, 8.7, 9.3, 11.3, 12.2); the spine's AD-4, AD-10, AD-13, AD-16, AD-18 and its conventions; the UX contract's console section; CCR-37, CCR-39 and CCR-42; the archived PRD's FR-9, FR-45, FR-48, D-6a, D-6b, D-12, D-14 and Appendix C, and its addendum's section 1; Story 3.2's facts, decisions, tasks and traps; Stories 3.5, 3.7 and 3.8; Story 3.4's serving and publishing; `server/config/config.go`; the seam check's vendor rule; Story 3.1's unmerged branch at 6a042ac. That branch came to `main` as 6907936 (#15) while this step's pull request waited, with no code differing from 6a042ac; the text below still speaks of 2044350, and the console files it cites have moved since.

Tried in a scratch export of that branch: a prototype of the function, the form and the reader of decisions 1 to 3, over the seven parties of decision 1 with each item missing in turn; the seam check over it, which refused one import (a trap below) and then passed; the draft copy rows of decision 8 under the prepared lists (70 tried, one of them since dropped as a repeat), with no finding beside a planted claim that was found; after the validation, the item `host_name`, over nine hosts it must refuse and four it must take; five made-up company names under the same lists (Ruling 4).

Validation: one round, two independent agents on the cheaper model, about 300 items. One checked the quotes, cites and counts, the acceptance criteria against epics.md and the sprint row; the other the claims about the sibling stories and the agreement of rulings, decisions, tests, tasks and mutation table. 19 distinct faults: 6 outright wrong (a quotation given to 3.2 that is 3.5's wording; `host` called a field of the Business tab; a mutation row whose test would have stayed green; a count of copy rows that did not match decision 8; copy left out for the roles, the vendors and the reasons; a party reached by a numeric address, which could never have had a record and was not told so) and 13 imprecise; all 19 are answered here. No second round was run. **Not re-checked by any independent agent:** those fixes, among them the item `host_name`, which record a card writes, and mutation rows 3, 5, 6, 12 and 25. The session tried `host_name` and the copy rows itself, as said above. The agents did not repeat the trials, and the prototype is not in the tree. -->

**This file names no other business and not the owner** (D-15; CCR-59). The vendors it names are the ones the governing text names.

**How this file cites.** `epics:N`, `spine:N`, `prd:N`, `ccr:N`, `ux:N`, `design:N`, `schedule:N`, `0002:N`, `dw:N` and `3-1:N` mean what Story 3.2's file says they mean. "3.2's decision 9" is a numbered decision of Story 3.2's file, and so for 3.4, 3.5, 3.7 and 3.8. "Oakfield Mail" and every `.example` host are made up. The line numbers move: read a cite by its quoted text first.

**Two words.** A *party* is a model vendor, a voice vendor or a named processor. A *record* is a processor terms record, and never a "terms record" (spine:278).

## Rulings taken under delegation — 25 December 2026

The owner's standing instructions of 24 December 2026 say that no session waits on a question. Four questions were the owner's. Each is set out under "For the owner's read" with every option's cost; here each is taken.

**Delegated ruling 1: which parties must show that training is off.** Options: A, every party, with no other answer; B, only those that receive a member's words or voice, the rest not asked; C, every party is asked, and a mail relay, a host platform or an identity provider may answer "does not apply".
- **Taken: C.** **Why:** AD-18 says "training off where applicable" (spine:204) and D-14 says "like the AI vendors" (prd:1022). C meets both: nothing is skipped in silence, and a relay whose terms never mention training can still be recorded.

**Delegated ruling 2: what a record is tied to.** Options: A, the party's host name, so that a record made for one company does not vouch for another the instance is later pointed at; B, the party's role alone; C, the name alone.
- **Taken: A.** **Why:** the mail relay, the voice endpoint and the model endpoint are environment variables. Under B an operator could change the relay in the hosting dashboard, and members' addresses would go to a company nobody has checked, under the old company's record.

**Delegated ruling 3: a relay or an identity provider the operator runs themselves.** Options: A, no special case: the record is made for the company whose machines it runs on; B, an answer "I run this myself" that stands for the agreement and the rest.
- **Taken: A.** **Why:** somebody hosts it in nearly every case, and that company holds the data. B is one press that completes a record with nothing behind it.

**Delegated ruling 4: whether the word lists read a record.** Options: A, no: form, bounds and key shapes only; B, the name alone, since members see it; C, every text.
- **Taken: A.** **Why:** the texts are other companies' names and the titles of their terms. The lists refused three of five made-up company names in the trial. Story 3.8 took the same for the names of crisis services (its Ruling 5).

## Rulings taken under delegation at the code review — 25 December 2026

**Review ruling 1: a host's labels.** Two reviewers found that `PartyHost` takes a label longer than 63 characters, which `HostName`, the Business tab's domain rule, refuses. Options: A, bound each label as `HostName` does; B, leave the rule as decision 1 has it.
- **Taken: B.** **Why:** decision 1 ties a record's host to the rule the configuration has for the relay, which bounds no label; the Dev Agent Record says so; `TestARecordsFaultIsNamed` pins a single label of 253 characters as a host; and a label no DNS can hold matches nothing real. A's cost is a departure from the decision and from a pinned test for no consequence; B's is that two host rules in `core` differ, which their comments say.

**Review ruling 2: the reviewers' models.** The review skill asks that every reviewer run at the session's own capability; the owner's instruction 7 of 24 December 2026 puts agents that read and check on the cheaper model. Options: A, all three on the reviewer's model; B, the acceptance auditor, which checks the diff against the story's text, on the cheaper model, and the two that judge code on the reviewer's.
- **Taken: B.** **Why:** the owner's instruction is the later and names the cost, and every finding was read against the code by the reviewer before it was acted on, so the auditor's model decides nothing by itself.

## For the owner's read

**Already settled by the record, so not put.**
- **What counts is the published snapshot, not the draft.** "The instance serves only a passed snapshot" (AD-13), and 3.5's decision 8 takes the profile the same way. So a completed record takes effect once it is published and its CI has passed.
- **OpenAI needs one item more:** zero retention or modified abuse monitoring (prd:231, prd:801; spine:204). ElevenLabs needs training off like every vendor; D-6b's "or sign for zero retention" (epics:2002) is a way to have it off, and not a way round it.
- **The company that hosts the instance and its database has no record.** D-14 lists four channels, and the last is "a GPU host outside the operator's hosting account" (prd:1019).
- **A record does not expire.** "each vendor record carries its terms version, and the setup agent re-checks it at deploy" (prd:1066).
- **The operator's own sign-in mail needs no record.** AD-18 speaks of members (2-8:270).
- **No schedule change.** Appendix C's row has "vendor or processor; terms version; training off; human-access posture; DPA; zero-retention record where required" (prd:1331). A party's role, vendor, name and host say which vendor or processor it is; the rest map one to one.

**Ruling 1: training** (AC 1, AC 2).
- **Option A: every party, no other answer.** **Cost:** a relay whose terms do not mention training can never be completed, so no member could sign in by email with it.
- **Option B: asked only of those that get words or voice.** **Cost:** the record is silent for the others, and nobody can tell "not asked" from "forgotten".
- **Option C (recommended).** **Cost:** an operator can press "does not apply" for a platform that does train on names and addresses. The tab says what the answer means.

**Ruling 2: what a record is tied to** (AC 2).
- **Option A (recommended): the host.** **Cost:** when the operator moves to another relay, voice host or model address, sign-in by email or sessions stop until a record for the new host is published. The tab names the host that lacks one. A name that is too wide (`gpu.example` for a provider with many customers) covers all of that provider's hosts, which is right for the terms and says nothing about whose account it is.
- **Option B: the role.** **Cost:** the old company's record vouches for the new one, unseen.
- **Option C: the name.** **Cost:** nothing in the configuration carries a name to compare it with.

**Ruling 3: a party the operator runs** (AC 1).
- **Option A (recommended): the hosting company's terms.** **Cost:** an operator who runs an identity provider on a machine of their own, with no company behind it, cannot complete a record, so cannot federate to it.
- **Option B: "I run this myself".** **Cost:** it is the easiest box to press for a relay the operator only rents. One more stored answer, which the schedule row does not name.

**Ruling 4: the word lists** (AC 1).
- **Option A (recommended): not read.** **Cost:** a claim typed as a company's name is stored, and Story 4.8 shows that name to members. The tab says whose name is asked for.
- **Option B: the name is read.** **Cost:** a real company called "Certified" or "Therapy" something cannot be named, and the front door must name it.
- **Option C: every text.** **Cost:** B's, and the title of a real agreement could be refused.

## What the tree holds that the acceptance text assumes

1. **The write path was designed and not built when this story was written.** (On the tree it was developed on, Stories 3.1, 3.2, 3.4 and 3.5 are on `main`: see the Dev Agent Record.) At 2044350 Stories 3.1, 3.2 and 3.4 to 3.8 are not on `main` as code. Every name below that is theirs is **to be read again on the merged tree before Group A** (task P1): from 3.1 the registry, `Kind`, `KindEntry` and `canonicalJSON`; from 3.2 `app.Writer`, `Save` and its seven steps, `Change`, `Refusal`, `Invalid`, the table of fields, the checks record, `KeyShapes`, `Refusal.svelte`, `unsaved.svelte.ts`; from 3.5 the path table with a reader for each path, `CheckSnapshot`, `Served`, and the store over more than one file table.
2. **The build order lets this story start after 3.2 alone** ("the checked write path (3.2)", CHANGESET-build-order-2026-12-24). It waits for 3.5 too: without 3.5's path readers, its second file table and its `Served`, this story would build all three, and the next session would build them again.
3. **The table stands bare.** `processor_terms_file` is `(revision_id, path, body, sha256)` (0002:165-171). 3.2's migration gives it its foreign key and its two refusing triggers, and leaves its CHECKs and its grants to its first writer (3.2's decision 8; dw:246; dw:260). 3.2's CHECK on `revision`'s `change_kind` takes `processor_terms`.
4. **The environment names three parties today.** `INSTANCE_VENDOR` with `INSTANCE_VENDOR_ENDPOINT` (the model vendor; `config`'s vendor table holds `anthropic` alone, `server/config/config.go:204`), `INSTANCE_TTS_ENDPOINT` (the voice service) and `INSTANCE_MAIL_HOST` (the relay, only with a console). Their hosts are on the outbound allow-list already (`:583-607`). Host platforms and federation come from the console in Story 4.4, a second model vendor in 5.4, ElevenLabs in 5.11.
5. **A vendor's own host may be written in `adapters` and `config` alone.** The seam check refuses five names in any string elsewhere in the server, tests and the check itself left out (`server/cmd/seamcheck/layout.go:800`, `:861`). So the host comes from the configuration, never from a table in `core`.
6. **Azure is an address and not a vendor.** "In the model seam they are therefore endpoint options, not vendors" (addendum, section 1.1), and it changes "the contract and retention terms". So `openai` at two addresses needs two records, which Ruling 2 gives.
7. **Nothing asks the question yet.** No member signs in before Story 4.2, and no route calls a model for a member before Epic 5. This story gives the answer, shows it in the tab, and refuses nothing by itself. "Owed to later stories" says who must ask.
8. **The console tab is a placeholder** (`web/console/tabs.ts:33`).
9. **Running saves wait for Story 3.1's Group S.** Until then every save answers 503 `checks_unavailable`. Until Story 3.4 publishes, nothing is served, so every party reads "may not serve members".

## Story

As the owner acting as operator,
I want to record, for each vendor and named processor I configure, the terms that make it fit to handle my members' data,
So that nothing handles a member until I have shown it meets the requirement, starting with the mail relay that sends sign-in codes.

## Acceptance Criteria

As the epics give them (epics:947-953; the story statement is epics:941-943). The numbering is this file's own. Each criterion drops the epics' "Then" or "And", opens with a capital and ends with a full stop. No other word differs.

**Given** the Vendors and processors tab
**When** the operator adds a model vendor, voice vendor or named processor (mail relay, host OIDC client, federated identity provider, GPU host)

1. **AC 1.** A processor terms record stores the fields Appendix C schedules: terms version, training off, human-access posture, DPA, and a zero-retention record where required (FR-9; D-12, D-14; AD-18).
2. **AC 2.** A `core` function says whether a given vendor or processor may serve members, and returns "no" with the missing items until the record is complete; for OpenAI it also requires zero retention or modified abuse monitoring (D-6a; AD-18).
3. **AC 3.** A model vendor with an incomplete record is labelled "fixtures only" (AD-18).
4. **AC 4.** Each record is a revision (FR-57).
5. **AC 5.** A test plants each missing item and asserts "may not serve members".

**How each is read here.**
- **AC 1.** An unfinished record can be saved: AC 2 speaks of one. What a record must have to be saved at all is which party it is for: role, vendor, host and name.
- **AC 2.** "A given vendor or processor" is a party as the instance reaches it: its role, its vendor name if the role has one, and its host. No record at all is a "no".
- **AC 3.** The label follows the served snapshot. Any other party with an incomplete record reads "may not serve members": only a model vendor can judge fixtures.
- **AC 4.** One save, or one removal, of one record is one revision.
- **AC 5.** Each item for each role, with the complete record beside it, which must pass.

## The design, as this story leaves it

```text
server/core/
  processorterms.go  NEW: Party, ProcessorTerms, the roles and what each may answer; MayServeMembers;
                     KindProcessorTerms registered with its check, form and reader
  manifest.go        the path table gains processor-terms/records.json, in processor_terms_file
server/storage/schema/sql/<next>_processor_terms_vocabulary.sql   NEW: two CHECKs
server/storage/      the pin, the name, the chain-shape test; two grants in three places; one more file table
                     in the head, the carry and the manifest
server/app/
  write.go           one field, one member of Change, six reasons
  processors.go      NEW: the tab's read
  served.go          Served gains the records and MayServe
server/transport/console/   two routes
server/cmd/instance/        the parties in use, from the configuration; the log scan's plants
server/cmd/seamcheck/       the route list
web/console/                Processors.svelte, Frame.svelte, tabs.ts, api.ts, unsaved.svelte.ts, words.ts, copy.json
server/transport/web/static/   rebuilt and committed
```

Nothing else changes: no governing document, no schedule entry, no required check, no pack file, no workflow, no variable, and not the allow-list.

### Decisions

1. **A party and its record, in `core`.** `Party{Role, Vendor, Host}` says which; `ProcessorTerms` is a party with `Name`, `TermsVersion`, `Training`, `HumanAccess`, `DPA` and `Retention`, all text. Empty means "not recorded".

   | Role | Vendor | May answer "does not apply" to training | Retention it may record |
   |---|---|---|---|
   | `model_vendor` | `anthropic` | no | `zero` |
   | `model_vendor` | `openai` | no | `zero`, `modified_abuse_monitoring` |
   | `voice_vendor` | `elevenlabs` | no | `zero` |
   | `mail_relay` | none | yes | none |
   | `oidc_client` | none | yes | none |
   | `identity_provider` | none | yes | none |
   | `gpu_host` | none | no | none |

   - **`Training`** is `off` or `not_applicable`. **`HumanAccess`** is `none` or `limited`: CCR-37 asks for terms that "limit human access" (ccr:343), so terms that set no limit have no word here, and the item stays missing. **`DPA`** is the day the agreement came into force, `YYYY-MM-DD`. **`TermsVersion`** is one line, the version or date on the terms.
   - **Why a day for the DPA:** a text field would take "none" as a complete answer.
   - **The host** is lower case, by the rule `config` has for a relay (`hostName`, `server/config/config.go:904`), at most 253 characters, and its last label is not all digits, so an address in numbers is refused. A single label such as `localhost` is taken. `config` takes more for a model or voice endpoint, a numeric address and an underscore among them, so a party in use may have a host that no record can name: decision 2's `host_name`.
   - **Bounds:** 40 records; a name of 1 to 80 characters with at least one letter or digit; a terms version of at most 120. They are this story's figures.
   - **Rejected: a free text for each answer.** `core` could not then say whether it is met.
   - **Cost:** a new vendor or a new role is a code change, as it is in `config`'s vendor table. `TermsVersion` takes "none".

2. **`MayServeMembers(p Party, records []ProcessorTerms) (bool, []TermsItem)`.**
   - **Which record:** same role, same vendor, and a host equal to the party's or a parent of it (`gpu.example` covers `a--b.gpu.example`, never `notgpu.example`). A single label covers itself alone. Of several, the longest host.
   - **The items,** always in this order: `terms_version` (empty or all space), `training_off`, `human_access`, `dpa`, and for `openai` `zero_retention`. A training answer the role may not give counts as missing, and so does any word outside decision 1's, so a file that got past the reader still fails closed. Retention is read for `openai` alone: elsewhere it is a record and not a condition, and the kind's check holds its word.
   - With no record the answer is `record` alone. A role or a vendor outside the table is `unknown_party`. A host that is empty or not a host name by decision 1's rule is `host_name`: such a party can never serve, and the operator gives it a name in the instance's variables.
   - **What is needed is read from the party asked about,** never from the record: a record cannot excuse itself.
   - The function reads no clock, no store and no configuration.
   - **Cost:** the longest host wins even when it is the incomplete one. That is the safe side, and the tab names the host.

3. **One file, `processor-terms/records.json`,** kind `KindProcessorTerms` (`processor_terms`, `Operator` true, `ScopeOperator`), in the structured form: `{"records": [ … ]}`, each record with its nine keys always present, in the order `role`, `vendor`, `host`, `name`, `terms_version`, `training`, `human_access`, `dpa`, `retention`. The records are sorted by the table's order of roles, then vendor, then host in byte order. No record, no file.
   - The reader is strict, as 3.5's are: an unknown or missing key, two records for one party, an answer outside the table, a value past its bound, trailing data, an empty list, or bytes that are not their own canonical form are errors.
   - The kind's check returns an error and never a finding (Ruling 4). It holds every rule of decision 1, for a file as for a save.
   - **Rejected: a file for each party.** The path table maps fixed paths, and a host in a path meets the path's alphabet and its length.
   - **Cost:** two tabs editing two records collide on the parent, and the second reads again (3.2's decision 10).

4. **One field of the one write path,** `processor_terms`, whose member of `Change` holds one party and either a record or nothing. A record replaces the one for the same party or is added; nothing removes it. 3.2's seven steps:
   - **Step 2** lower-cases the host and drops one trailing dot, then reads role with vendor, host, name, terms version, training, human access, DPA, retention, in that order; the first fault is the answer, and `Invalid.Field` is the key's name. The new reasons: `not_a_party` (a role outside the table, with the field `role`; or a vendor that is not one of the role's, with the field `vendor`), `no_name`, `not_an_answer` (a word outside the table for that role), `not_a_day`, `day_in_future`, `too_many_records` (its field is `processor_terms`, and it is answered at step 5, since it needs the head). 3.2's words serve the rest. If Story 3.8 is merged, its `no_name` and `not_a_day` are used.
   - **The day may not be in the future,** by the `Writer`'s clock and the earliest time zone (UTC+14), as 3.8's decision 7 has it. It is read at the save alone.
   - **Step 3:** the key shapes, over the name and the terms version.
   - **Step 6:** a removal of what is not there, and a record equal to the one stored, are `Unchanged`.
   - The revision's `change_kind` is `processor_terms`. The checks record has `field` `processor_terms` and the results `shape` and `key_shapes`, of kind `processor_terms`; a removal records `shape` alone. A profile switch records `shape` for this file: nothing in it depends on the profile.
   - **Rejected: the whole list in one save,** as 3.8 saves its lists. "Each record is a revision", and no two records need each other.
   - **Cost:** to change a host the operator adds a record and removes the old one, which is two revisions.

5. **The served answer.** Story 3.4's `Snapshot`, the value `Served` swaps whole, gains the snapshot's records, read by `servable` as the colours and the profile are; a snapshot whose records do not read is refused with the word `processor_terms_refused`. `Served` gains `MayServe(p core.Party) (bool, []core.TermsItem)`, which calls `MayServeMembers` over what `Current()` returns. With nothing served, or a served snapshot without the file, the answer is no, with `record`. This is the method every later story asks; none reads the draft.
   - A publish is not refused for an incomplete record. A new operator publishes long before the last agreement is signed, and the gate is at the member.
   - **Cost:** publishing a removal stops a party that was serving. The tab says so before.

6. **The parties in use.** One function in `cmd/instance` reads the loaded `Config` and gives a list of `core.Party`: the model vendor with the host of `BaseURL()`; a `gpu_host` with the voice endpoint's host, when one is set that is not this machine (`localhost`, `127.0.0.1` or `::1`); the `mail_relay` with its host, when a console is configured. The hosts are those the allow-list is built from. Story 4.4 adds the platforms and the provider from the served snapshot.
   - `config` may not name a `core` type, so the function is in `cmd`.
   - **Cost:** a voice service the operator runs in their own hosting account is asked for a record all the same: a host name does not say whose account it is in.

7. **The store and the schema.** One migration at the next free number, two CHECKs, named as 3.2's are: `processor_terms_file_path_bound`, 3.2's path rule and a first segment of `processor-terms`; `processor_terms_file_sha256_bound`, 64 lowercase hex characters. No grant, no row, no comment on an object. Its pin, its name in the version test and the two constraints in `TestTheChainHoldsOnlyTablesAndKeys` go in the same commit. The console role gains SELECT and INSERT on `processor_terms_file` in 3.2's three places. The head, the carry and the manifest cover one more table, each statement a literal that names it (seam assertion 13).
   - **Cost:** an instance reads `schema_behind` until the migrator has run.

8. **The routes and the tab.** `GET` and `POST /v1/console/processors`, each through `g.guard(` and for a signed-in operator.
   - **The read** answers `{"revision_id", "parties", "options", "limits"}`. `parties` has one row for each party in use, and then for each other record in the draft: `role`, `vendor`, `host`, `in_use`, `record` (the six keys the save takes, or null), `record_host` (the host the record was made for), `draft` and `served`, each `{"may_serve", "missing"}`, and `label`, one of `may_serve`, `may_not_serve` and `fixtures_only`. **The label is read from `served`.** `options` is decision 1's table, so the page holds no copy of it, and `limits` its three bounds.
   - **The save** is 3.2's `{"parent", "field", "value"}`, `value` being `{"role", "vendor", "host", "record"}`, with `record` an object of six keys or null, decoded with unknown and missing keys refused at both depths.
   - **The page,** `Processors.svelte`: "In use on this instance", then "Other records", then "Add a record". Each party is a card: the role, the name, the host, what it receives, its label in text (design:193), and **the draft's** missing items in words: they are what the operator can mend here. Under it the form: native selects and radio inputs, a text field for the name and the terms version, a date input, "save draft" and "remove this record". A field the role does not use is not shown. An `Invalid` shows under its own field. The placeholder's `holds`, `list_label` and `detail_label` rows leave the copy table.
   - **Which record a card writes.** A card that has a record saves and removes that record, by `record_host`; one that has none makes a record for the party's own host. Where the two hosts differ the card says "This record was made for {host}, and covers every name under it.", since other cards may show the same one. A narrower record is made under "Add a record".
   - A party with `host_name` missing shows no form.
   - When the draft is complete and the served snapshot is not: "Complete in your draft. It takes effect when the draft is published and passes." When the draft takes away what is served: "Your draft leaves this record incomplete. Once the draft is published, it may no longer serve members."
   - **Draft copy,** each a row of `copy.json`:
     - "Record the terms of each vendor and processor that handles your members’ data. Until its record is complete, and the draft that holds it is published and passes, it may not serve members." "You answer for what you record here. Nothing here reads a vendor’s terms for you."
     - Labels: "May serve members"; "May not serve members"; "Fixtures only". "Missing:" and then "a record for this host"; "the terms version"; "that training is off"; "a limit on who can read it"; "the data processing agreement"; "zero retention or modified abuse monitoring"; "a host name: your instance reaches it by an address that no record can name".
     - "What this party is": "Model vendor"; "Voice vendor"; "Mail relay"; "Host platform members sign in to from here"; "Identity provider you federate to"; "GPU host". "Vendor": "Anthropic"; "OpenAI"; "ElevenLabs". An answer not given: "Not recorded". With no card to show: "No party is set up yet."
     - What each receives (spine:187 for the relay, the host platform and the GPU host; the other three lines are this story's own): the model vendor, "It receives what a member says, your knowledge base and the mentor’s instructions."; the voice vendor, "It receives the words the mentor speaks, and a clone sample if you use one."; the relay, "It receives a member’s address and a sign-in code."; the host platform, "It receives an identifier for the member and, if granted, their address."; the identity provider, "It signs the member in, so it knows who signs in here and when."; the GPU host, "It receives a member’s audio, the words the mentor speaks, and a clone sample if you use one."
     - "Name members will see". "Host name": "Where your instance reaches it, as a name alone. A record for mail.example also covers smtp.mail.example." "To change the host name, add a record for the new host and remove this one."
     - "If you reach a model through a cloud company’s address, record that company’s terms." "If you run this yourself, record the company whose machines it runs on."
     - "Terms version": "The version or the date written on the terms you read."
     - "Training on members’ data": "Switched off, or ruled out by the terms"; "Does not apply: it receives an address, a code or an identifier, and none of a member’s words".
     - "Who there can read it": "No person"; "Named people, for stated reasons such as misuse or support"; "If the terms set no limit, leave this unset. It then may not serve members."
     - "Data processing agreement": "The day it came into force between you and them."
     - "Zero retention": "Zero retention is in force on this account"; "Modified abuse monitoring is in force on this account"; "OpenAI needs one of these two before it may serve members, and grants either on request."
     - Beside a removal: "This record is gone from your draft. Once the draft is published, it may no longer serve members."
     - The reasons: `not_a_party`, "Choose what this party is and, for a vendor, which one."; `no_name`, "Give the name members will see."; `not_an_answer`, "This answer is not open to this party."; `not_a_day`, "Give a day that exists."; `day_in_future`, "Give the day the agreement came into force. It cannot be in the future."; `too_many_records`, "There is no room for another record. Remove one you no longer use."; and for a host, "Give a host name, such as smtp.mail.example, with no address in front of it and no port."
   - **Cost:** the words "Fixtures only" mean little to an operator before Epic 12 builds the fixtures.

9. **The log.** A refused save logs the field and the count, as 3.2's does. No name, host or terms version of a record is logged.

### The tests

| Package | Test | What it holds |
|---|---|---|
| `core` | `TestMayServeMembers` | AC 5: for each of the seven rows of decision 1's table, a complete record passes; each item emptied in turn is a no that names that item and no other; `zero_retention` is asked of `openai` alone, and either word meets it; two items missing come in the fixed order |
| `core` | `TestNoRecordIsANo` | no record, another role's, another vendor's and another host's are each `record`; an empty party, an unknown role and an unknown vendor are `unknown_party`; an empty host, a numeric address and a name with an underscore are `host_name`, whatever the records |
| `core` | `TestARecordCoversItsHost` | the host itself and one under it; never `notgpu.example`, a longer name that only contains it, or a parent; a single label covers itself; the longest host wins, complete or not |
| `core` | `TestAnAnswerIsHeldToItsRole` | `not_applicable` meets the item for the three sign-in roles and not for a model vendor, a voice vendor or a GPU host; a word outside the lists, tried in training, in human access and in `openai`'s retention, meets nothing |
| `core` | `TestTheProcessorTermsFormIsPinned`, 3.5's `TestEveryContentPathReadsBack` | golden bytes for records given out of order; reads back; each reader error of decision 3 |
| `core` | 3.1's `TestEveryKindHasOneCheckAndOneSerialisation` and the tests that walk the registry | gain the kind, left out by name where a listed word is planted in every kind |
| `storage` | the version, chain-shape and privilege tests; the isolation gate; `TestTheProcessorTermsVocabularyIsHeld` | the migration, two constraints, two grants; each CHECK refuses its bad value, a path outside `processor-terms/` among them |
| `storage/console` | 3.5's `TestASnapshotSpansBothTables` | gains this table: a record saved, then a name; the head holds both |
| `app` | `TestARecordIsARevision` | AC 4: the path, the bytes, `processor_terms`, the parent and the checks record byte for byte; a second party's record is a second revision and keeps the first; the same record again is `Unchanged`; a removal is a revision, and the last one leaves no file; a removal of what is not there is `Unchanged`; a later name save still carries the file |
| `app` | `TestAnUnfinishedRecordIsStored` | a party and a name alone are stored, and the read gives the four items, or five for `openai` |
| `app` | `TestAnInvalidRecordIsNamedByItsField` | each reason of decision 4 with its field, `modified_abuse_monitoring` for `anthropic` and any retention for a relay among them, and no row in any table; a host typed `SMTP.Mail.Example.` is stored as `smtp.mail.example` |
| `app` | `TestAnAgreementIsNotInTheFuture` | with the clock at 12:00 UTC, tomorrow's date passes and the day after does not |
| `app` | 3.2's `TestAKeyShapedValueIsRefusedAndWithheld` | a key shape in the name and in the terms version, refused and withheld |
| `app` | `TestARecordIsNotReadByTheLists` | a name that holds a professional word is stored, and so is a switch to wellbeing after it; the same word in the tagline is refused |
| `app` | `TestServedAnswersForAParty` | before a snapshot is served, no with `record`; after, yes; records that do not read are refused with their own word; a draft that completes a record changes nothing until `Set`; a snapshot without the file is a no |
| `app` | `TestTheProcessorsRead` | AC 3: a model vendor in use with no record, with an unfinished one, and with one complete in the draft alone is `fixtures_only`; a relay in the same three states is `may_not_serve`; each reads `may_serve` once served; a record that covers two hosts in use shows under both, with its own host, and not again among the other records; a model endpoint given as a number reads `host_name` |
| `transport/console` | 3.2's tests that walk the routes; `TestTheProcessorsRoutes` | two more; the keys of decision 8; an unknown and a missing key at each depth are 400 |
| `core` | `TestARecordsFaultIsNamed` | added in development: each fault of a record by its field, and the parts a name and a terms version are told apart by |
| `app` | `TestAnUnreadableFileOfRecordsIsAStoreFailure` | added in development: a stored file that does not read fails the read and the save, and no empty list is written over it |
| `app` | `TestAPublishedRecordIsServed` | added at the merge of 3.4: a record saved, published and passed in CI is what `MayServe` answers from, and not before |
| `storage/console` | 3.4's snapshot test, now `TestASnapshotIsReadFromEveryFileTable` | what is published, and the export, are read from all three file tables |
| `cmd/instance` | `TestThePartiesInUse` | the defaults with a console give the model vendor and the relay; an endpoint of the operator's own gives its host; a voice endpoint adds the GPU host, and one on this machine does not; every host given is on `Config.AllowList` |
| `cmd/instance` | the log scan | a planted name, host and terms version, none in the log |
| `cmd/instance` | 3.4's `TestADraftSaveLeavesTheServedStylesheet` | extended in development, and named by mutation rows 6, 19 and 21: through the real routes, the relay the configuration names reads `may_not_serve` while its complete record is in the draft alone, and `may_serve` once a snapshot with the record is set |

## Earlier instructions this story does not follow

- **"Every console write runs the lexicon and claims checks"** (prd:562). A record is not read by them (delegated ruling 4).
- **`Change` takes "one of the three members"** (3.2's decision 1). There is one more.
- **"an empty value clears the field"** (3.2's decision 1). The field holds many records, and a null record removes one.
- **`*Invalid` is step 2's answer** (3.2's decision 1). `too_many_records` needs the head, so it comes at step 5, as 3.5's `not_in_this_profile` does.
- **"4.1 … the checked write path (3.2)"** (CHANGESET-build-order-2026-12-24). It waits for 3.5 as well (fact 2).

## Tasks / Subtasks

### Preconditions

- [x] **P1.** Stories 3.2 and 3.5 are on `main`: `git grep -n 'Writer) Save(' -- 'server/app/*.go'` and `git grep -n 'CheckSnapshot(' -- 'server/core/*.go'` each find the function. If either does not, stop: write `failed: Story 3.2 or 3.5 is not on main` to the result file and change nothing else. Then read every name of fact 1 and record each difference.
- [x] **P2.** Which of Stories 3.4, 3.6, 3.7, 3.8, 4.2 and 5.3 are on `main`. If 3.4 is, `Served.Current()` is the way to the snapshot, and `MayServe` reads through it. If 3.8 is, the store already covers `overlay_file`, and its reasons are reused. Whether Story 3.1's Group S is merged (3.2's task P9 says how to tell). If not, the walk hands in its own lexicon.
- [x] **P3.** The newest migration's number, and the counts of console routes, seam-check routes and assertions. This story adds one migration, two routes and no assertion.
- [x] **P4.** The branch is clean and cut from `main`; both gates exit 0 on that tip; Postgres, Node and Docker as 3.2's P5 to P7 ask. The acceptance text, read again at the heading "Story 4.1".

### Working rules

3.2's "Working rules" hold here word for word: one commit per group, staged by name, the tree green at each; the scans and both gates before and after a commit; a scratch database of the session's own; the web build and its committed copy in one commit; the walk on `localhost` only.

### Group A: `core` (AC 1, 2, 5)

- [x] **A1.** The party, the record, the table and `MayServeMembers`, with its four tests (decisions 1 and 2). The sprint row reads `in-progress`.
- [x] **A2.** The kind, the form, the reader and the path row, with their tests (decision 3).

### Group B: the schema and the store (AC 1, 4)

- [x] **B1.** The migration, its pin, its name, the chain-shape test's list, and the vocabulary test (decision 7).
- [x] **B2.** The two grants in the three places. Both database gates exit 0.
- [x] **B3.** The table in the head, the carry and the manifest. If Story 3.4 is on `main`, also in its reads of a snapshot's files for a publish and for serving, and the records in the value `Served.Current()` returns.

### Group C: `app` (AC 1 to 4)

- [x] **C1.** The field, the member, the steps, the reasons, the checks record (decision 4).
- [x] **C2.** `Served`'s records and `MayServe` (decision 5). The tab's read (decision 8). The `app` tests of the table.

### Group D: the console (AC 1, 3)

- [x] **D1.** The parties in use; the two routes, the seam check's list, the log scan (decisions 6, 8 and 9).
- [x] **D2.** The tab and its copy rows; the placeholder's three rows leave the table (decision 8). Rebuild, copy and commit the static site.

### Group E: proofs

- [x] **E1.** The mutation table, by one script, each row both ways, in a scratch worktree.
- [x] **E2.** Every check CI runs, as 3.2's task G2 lists them, and the deploy check if Docker runs.
- [x] **E3.** The walk, by 3.2's decision 18's scratch command, whose configuration names a relay and a voice endpoint under `.example`. The command has a path of its own that hands the head draft to `Served`, since nothing publishes. Record what each showed: the tab with no record, each party in use with its label; the relay saved with a name alone, and the items it lacks; each answer added until none is missing, with the line that it waits for a publish; the draft served, and the label changed; the model vendor's "Fixtures only" and its change; an OpenAI record complete but for retention; a day in the future refused under its field; the relay's record removed, with its line; the page by keyboard alone; no policy violation in the browser's console.
- [x] **E4.** The scans and both gates over the tip and the pushed range.

### Group F: the record

- [x] **F1.** The Dev Agent Record: what P1 to P3 found, each decision that changed, the walk, the mutation results.
- [x] **F2.** `deferred-work.md`: dw:239, dw:246 and dw:260 met for `processor_terms_file`; every line of "Owed to later stories" below.
- [x] **F3.** The owner-queue file. Status and the sprint row `review`.

### Review Findings

Code review of 25 December 2026, on Fable 5.1: three reviewers once, 19 findings, 17 distinct. The record is the Dev Agent Record's "Code Review"; what each dismissal rests on is there.

- [x] [Review][Patch] At 390 pixels the tab scrolled sideways by 34 pixels: the add form's role `select` took its longest option as its minimum width; found by the review's walk [web/console/Processors.svelte, the style rule for `select`]
- [x] [Review][Patch] The record said one test waits for the owner; the owner-queue file holds two ["Owed to later stories"]
- [x] [Review][Patch] The tests table left out the extension of `TestADraftSaveLeavesTheServedStylesheet`, which mutation rows 6, 19 and 21 name ["The tests"]
- [x] [Review][Patch] The owner-queue file's first decision read as if sign-in already stopped on a missing record; nothing asks before Story 4.2 and Epic 5 (fact 7) [owner-queue/4-1-record-the-terms-of-every-vendor-and-processor.md]
- [x] [Review][Patch] The sprint row carried the create step's "development starts once Stories 3.2 and 3.5 are on main" into the developed row [sprint-status.yaml]
- [x] [Review][Patch] Four tests the table names had no mutation row; the review's own finding, rows 31 to 34 [the mutation table]
- [x] [Review][Defer] A name members will see admits zero-width and direction-override characters: `textShape` refuses control characters and not format characters [server/core/shape.go:48] — deferred, pre-existing: Story 3.2's rule for every text field, in deferred-work.md

## Guards made to fail on purpose — the mutation table

3.2's rules: **(a)** mutates the product and exactly the named tests go red; **(b)** keeps the mutation, neuters the guard, and the suite goes green. A row that changes the migration also updates its pin.

| # | Mutation | Must fail |
|---|---|---|
| 1 | `MayServeMembers` forgets the terms version | `TestMayServeMembers`, `TestAnUnfinishedRecordIsStored`, `TestServedAnswersForAParty`, `TestTheProcessorsRead` |
| 2 | it forgets the training item | `TestMayServeMembers`, `TestAnAnswerIsHeldToItsRole`, `TestAnUnfinishedRecordIsStored`, `TestTheProcessorsRead` |
| 3 | it forgets the human-access item | `TestMayServeMembers`, `TestAnAnswerIsHeldToItsRole`, `TestAnUnfinishedRecordIsStored`, `TestTheProcessorsRead` |
| 4 | it forgets the DPA | `TestMayServeMembers`, `TestAnUnfinishedRecordIsStored`, `TestARecordCoversItsHost`, `TestTheProcessorsRead` |
| 5 | it forgets OpenAI's item | `TestMayServeMembers`, `TestAnAnswerIsHeldToItsRole`, `TestAnUnfinishedRecordIsStored`, `TestTheProcessorsRead` |
| 6 | a party that no record covers is a yes | `TestNoRecordIsANo`, `TestARecordCoversItsHost`, `TestServedAnswersForAParty`, `TestTheProcessorsRead`, `TestAPublishedRecordIsServed`, `TestADraftSaveLeavesTheServedStylesheet` |
| 7 | the host is not compared | `TestNoRecordIsANo`, `TestARecordCoversItsHost` |
| 8 | a host is matched by its ending, with no dot | `TestARecordCoversItsHost` |
| 9 | the first record that covers the host wins | `TestARecordCoversItsHost` |
| 10 | the vendor is not compared | `TestNoRecordIsANo` |
| 11 | "does not apply" is taken from every role | `TestAnAnswerIsHeldToItsRole`, `TestARecordsFaultIsNamed`, `TestAnInvalidRecordIsNamedByItsField`, `TestTheProcessorTermsFormIsPinned`, `TestTheProcessorsRead` |
| 12 | the reader skips the comparison with the canonical form | `TestTheProcessorTermsFormIsPinned` |
| 13 | the records are written in the order given | `TestTheProcessorTermsFormIsPinned`, `TestARecordIsARevision`, `TestTheProcessorsRead` |
| 14 | the carry leaves this table out | `TestASnapshotSpansBothTables`, `TestARecordIsARevision`, `TestARecordIsNotReadByTheLists` |
| 15 | a save replaces the whole list with its one record | `TestARecordIsARevision`, `TestAnInvalidRecordIsNamedByItsField`, `TestAnUnfinishedRecordIsStored`, `TestTheProcessorsRead` |
| 16 | the revision's kind is `configuration` | `TestARecordIsARevision` |
| 17 | the day is read in UTC | `TestAnAgreementIsNotInTheFuture` |
| 18 | the key shapes skip the terms version | `TestAKeyShapedValueIsRefusedAndWithheld` |
| 19 | the label is read from the draft | `TestTheProcessorsRead`, `TestADraftSaveLeavesTheServedStylesheet` |
| 20 | every party with an incomplete record is `fixtures_only` | `TestTheProcessorsRead` |
| 21 | `MayServe` answers yes when nothing is served | `TestServedAnswersForAParty`, `TestTheProcessorsRead`, `TestAPublishedRecordIsServed`, `TestADraftSaveLeavesTheServedStylesheet` |
| 22 | the relay is left out of the parties in use | `TestThePartiesInUse` |
| 23 | the console role loses INSERT on `processor_terms_file` | the privilege test (`TestTheGrantsAreExactlyTheMatrix`), the isolation gate and its own tests, and nearly every test that saves a draft: 45 in all |
| 24 | the path CHECK takes any first segment | `TestTheProcessorTermsVocabularyIsHeld`, `TestASnapshotSpansBothTables` |
| 25 | a host that is not a host name is `record` | `TestNoRecordIsANo`, `TestTheProcessorsRead` |
| 26 | a snapshot whose records do not read is served | `TestServedAnswersForAParty` |
| 27 | a published snapshot is read without this table | `TestASnapshotIsReadFromEveryFileTable`, `TestAPublishedRecordIsServed`, `TestServedAnswersForAParty`, `TestTheProcessorsRead` |
| 28 | the export leaves this table out | `TestASnapshotIsReadFromEveryFileTable` |
| 29 | the export leaves `configuration_file` out | `TestASnapshotIsReadFromEveryFileTable` |
| 30 | the served snapshot does not carry the records | `TestAPublishedRecordIsServed`, `TestServedAnswersForAParty`, `TestTheProcessorsRead` |
| 31 | the head swallows a stored file of records that does not read | `TestAnUnreadableFileOfRecordsIsAStoreFailure` |
| 32 | the save route takes an object with a key it does not know | `TestTheProcessorsRoutes` |
| 33 | the save route logs a record's name, host and terms version under an allowed key | `TestLogScanPath7ARefusedDraft` |
| 34 | the kind leaves the registry | `TestTheRuleFollowsTheKind`, `TestTheProcessorTermsFormIsPinned`, `TestEveryContentPathReadsBack` |

Rows 26 to 30 were added in development, and the tests a row turned red beyond those first listed are named in it. Rows 31 to 34 were added at the code review, one for each test the table named without a row.

A row that turns another test red as well is recorded with that test's name, and the table is amended.

## Dev Notes

### Traps

- **`core` may not import `io`** (`server/cmd/seamcheck/layout.go:246-251`). The usual end-of-data test, `errors.Is(err, io.EOF)`, breaks the seam check. Use the decoder's `More` with the canonical comparison, or what 3.5's readers do.
- **A missing key decodes as an empty text,** without an error. The comparison with the canonical form is what refuses it: keep it last in the reader.
- **No vendor's host in a Go string** outside `adapters`, `config` and tests (fact 5). `openai` and `anthropic` alone are allowed. The copy table is not Go and is not read by that rule.
- **Never "terms record" alone** (spine:278), in code, copy or a test's name. The member's terms are Story 4.5's.
- **`transport` cannot name a `core` type.** The read's rows and the save's member are `app`'s own types.
- **`BaseURL()` is a URL and the party's host a name,** normalised as `hostOf` does it (`server/config/config.go`): lower case, no port, no trailing dot.
- **The browser's date field gives a local day.** Send it as typed.
- **`name` is this form's field and the Business tab's too.** Each form reads the answer to its own save; do not share a table of labels by bare field name.
- **"No record" and "an empty record" differ.** The first is `record`, the second lists its items.
- **Scaffold copy** may not hold "safe", "approved", "certified" or "compliant". The tab's natural words are among them.
- **A party's plants in the tests are made up,** under `.example`, and no fixture says that a real vendor's terms hold something.

### Testing standards

3.2's hold: Go tests beside what they test, database tests under `INSTANCE_REQUIRE_DB=1` with none skipped, "nothing stored" proven by counting rows beside a control that stores, no JavaScript test runner.

### References

- The acceptance text: the heading "Story 4.1" in epics.md. Later readers of the record: epics:963, epics:1001, epics:1070-1073, epics:1134, epics:1148, epics:1203, epics:1272, epics:1667, epics:1722, epics:2001, epics:2069.
- FR-9, FR-45, FR-48, FR-56, FR-57, D-6a, D-6b, D-12, D-14 and Appendix C's Vendor and processor terms row in the archived PRD (prd:226-236, prd:492, prd:511, prd:561-567, prd:792-822, prd:1006, prd:1017-1025, prd:1331); its addendum, section 1. CCR-37 and CCR-39 in the requirements file (ccr:341, ccr:360).
- AD-4, AD-10, AD-13, AD-16, AD-18 and the Terms words, Content kinds and Copy conventions (spine:100, spine:143, spine:163, spine:187, spine:204, spine:278, spine:280, spine:284). The tab's row and the write pattern (ux:165, ux:172-179); the status label (design:193).
- No outside page is pinned: this story adds no package and no interface from outside the tree, and it holds no vendor's terms.

## Owed to later stories

- **Story 3.4.** It landed first, so this story did the part: the served snapshot carries the records, and publishing, the start and the export read the table.
- **Story 4.2.** Asks `Served.MayServe` for the `mail_relay` at the configured host before it sends a member a code. The answer to the member must be the same as for an unknown address. The operator's own enrolment code does not ask.
- **Story 4.4.** Asks it for each `oidc_client` and `identity_provider` before a member is signed in, adds both to the parties in use, and settles which host stands for a client that has several redirect addresses. The allow-list's union is still its own (dw:162).
- **Story 4.8.** Names each party from `Name` and `Role` of the served records. A party in use with no served record has no name to show, and may not serve.
- **Stories 5.3 and 5.4.** Ask it before a model is called for a member. 5.4 adds the second vendor to `config`'s table and to the parties in use, and shows the same label in the Persona and voice tab.
- **Story 5.7.** The GPU host's record, and what the setup writes as its host.
- **Story 5.11.** Asks it for the `voice_vendor` before a member hears it.
- **Story 9.3.** A host that signs launch tokens is a named processor too (epics:1722). That story says whether it is an `identity_provider` or needs a role of its own.
- **Story 8.7.** The payload test's list of parties is the parties in use.
- **Story 11.3.** The setup agent walks each record through the same save, and reads the terms version again at a deploy (prd:1066).
- **Story 12.2.** A model vendor that reads `fixtures_only` may judge.
- **The owner.** The four rulings, the review's two, and two tests, in the owner-queue file.

## Dev Agent Record

### Agent Model Used

claude-opus-5-6, in an unattended session on 25 December 2026.

### Debug Log References

- The mutation runs, the walk's script and its output are in the session's scratch directory and are not committed. What they showed is below.

### Completion Notes List

**What exists.** A record of the terms for each model vendor, voice vendor and named processor, written through the one checked write path as part of a draft revision; one function, `core.MayServeMembers`, that says whether a party may serve members and names what is missing; `Served.MayServe`, the same answer from the published snapshot, which every later story asks; and the console's Vendors and processors tab.

**What the preconditions found.**

- P1: 3.2's `Writer.Save` and 3.5's `CheckSnapshot` are on `main`. Differences from fact 1: the page's file is `unsaved.svelte.ts`; 3.5 names the file tables by constants.
- P2: Story 3.4 was not on `main` when development began and was before it ended; `main` was merged and the served answer moved onto its `Current()`. Stories 3.6, 3.7, 3.8, 4.2 and 5.3 are not there as code. Story 3.1's Group S is not merged, so on a running instance every save answers 503 `checks_unavailable`, and the walk brought its own lexicon.
- P3: the newest migration is 3.4's 0007, so this one is 0008. Console routes 23 to 25; the seam check's route list 31 to 33; assertions 19, unchanged.
- P4: the branch was clean at `afa5839` and both gates exited 0 on it.

**Where the build differs from the decisions' wording.**

- Decision 4: `shape` is also given the clock and the bar the change, which the day rule and the count of records need. A finding of a key shape names the part (name or terms version); the log names `processor_terms` and the count alone, as decision 9 asks.
- Decision 5: 3.4's `Set` takes one `Snapshot`, so the records are a field of it. A file of records that does not read refuses the snapshot with a word of its own, `processor_terms_refused`, which the Revisions tab puts into words. An unfinished record refuses nothing.
- Decision 8: a row of `options` also says whether the vendor needs a retention answer. Two copy rows were added: that a record for this party and host is there already, and that a removal met a newer draft. The tab's state is held by the frame, so a save that answers after the tab was left is not lost. The limits are sent, and the page does not cut what is typed or pasted at them: the save names the fault.
- A host's labels are not held to 63 letters each. A repeated key in a request takes its last value.
- GitHub, 3.4's outbound host, receives none of a member's data and is not a party (decision 6).

**A fault of `main` mended here.** 3.4's export listed the files of `content_file` alone, so a revision's profile file was missing from it. The export and the published snapshot now read all three file tables, held by one test (rows 27 to 29).

**Verified, on this machine.**

- At the merge commit: gofmt, build, vet (with `egressplant` as well), `go test -race -count=1 ./...` against Postgres 17 with none skipped for want of a database, the schema, isolation, seam, denyscan, boundary, pack and protocol checks, the web check, build and copy with no difference, and the deploy check (migrated, ready, console served, nothing reached outside, 3 of 3 planted calls caught).
- The mutation table: rows 1 to 25 both ways before `main` was merged, and rows 6, 14, 19, 21, 23, 24 and the new 26 to 30 both ways after it, since the merge changed their code. Every (a) red, every (b) green. The other rows were not run again.
- One validation round, two independent agents on the cheaper model: on the Go code nothing wrong, 1 gap, 3 notes; on the tab 7 wrong, 9 notes. Mended: an Add that wrote over an existing record; a removal's line that stayed or misled when a wider record covers; a failed read after a save; a removal or a save on a card that had gone; a save lost across a change of tab; two forms with one name; the invalid state not told to a screen reader; a test for the order of vendors in a role; a test that the read is wired. **Not re-checked by any independent agent:** those mends, and the merge with Story 3.4. No second round was run.

**The walk (task E3).** Headless Chrome on `localhost`, by a scratch command with the console's own routes, a stand-in door, the prepared lexicon and a path that serves the head draft. Walked in full before the merge and again after it, with the same output.

| Step | What was seen |
|---|---|
| No record | Three parties in use. The model vendor "Fixtures only", the GPU host and the relay "May not serve members", each "Missing: a record for this host" |
| The relay, a name alone | The terms version, training, who can read it, and the agreement listed as missing |
| Each answer added | The list shortens by one each time, and ends at "Complete in your draft. It takes effect when the draft is published and passes." |
| Served | "May serve members" for the relay; the model vendor's "Fixtures only" becomes the same once its record is served |
| OpenAI, complete but for retention | "Fixtures only", with zero retention missing; either of its two answers completes it |
| A day in the future | Refused under its field |
| A key shape in the terms version | Refused, with the passage withheld |
| Removed | The record is gone, with the line that it takes effect at a publish; a wider record is shown to cover where one does |
| Two tabs; a session ended; a failed read | What was typed is kept, and each is told in words |
| A host given as a number | No form, and the reason |
| By keyboard alone | Reached, filled, saved and removed, with a visible ring |
| 390 pixels | No overflow |
| The browser's console | No policy violation: a missing favicon and the refusals the walk provoked |

**Not verified.** Nothing was tried on a deployed instance, with the signed lexicon, with a real relay's or vendor's terms, or in a screen reader. The voice, iOS and Android jobs were not run here, since nothing under them changed.

No ruling was taken in development and there is no changeset.

### File List

**New**

- `server/app/processors.go`
- `server/app/processors_test.go`
- `server/cmd/instance/parties.go`
- `server/cmd/instance/parties_test.go`
- `server/core/processorterms.go`
- `server/core/processorterms_test.go`
- `server/storage/schema/sql/0008_processor_terms_vocabulary.sql`
- `server/transport/console/processors.go`
- `server/transport/console/processors_test.go`
- `web/console/Processors.svelte`

**Changed**

- `server/app/publish.go`
- `server/app/served.go`
- `server/app/write.go`
- `server/app/write_test.go`
- `server/cmd/instance/business_test.go`
- `server/cmd/instance/console.go`
- `server/cmd/instance/logscan_test.go`
- `server/cmd/seamcheck/layout.go`
- `server/cmd/seamcheck/seamcheck_test.go`
- `server/core/kinds.go`
- `server/core/kinds_test.go`
- `server/core/manifest.go`
- `server/core/shape.go`
- `server/core/snapshot_test.go`
- `server/storage/console/publish.go`
- `server/storage/console/publish_test.go`
- `server/storage/console/revision.go`
- `server/storage/console/revision_test.go`
- `server/storage/isolationgate/isolationgate.go`
- `server/storage/isolationgate/revision_test.go`
- `server/storage/migrate/migrate.go`
- `server/storage/migrate/migrate_test.go`
- `server/storage/schema/pins_test.go`
- `server/storage/schema/revision_test.go`
- `server/storage/schema/schema_test.go`
- `server/storage/schema/version_test.go`
- `server/transport/console/console.go`
- `server/transport/console/console_test.go`
- `server/transport/console/publish_test.go`
- `web/console/Frame.svelte`
- `web/console/api.ts`
- `web/console/copy.json`
- `web/console/tabs.ts`
- `web/console/unsaved.svelte.ts`
- `web/console/words.ts`
- `server/transport/web/static/`: the built copy of the web surfaces, made again
- `_bmad-output/implementation-artifacts/`: this file, `sprint-status.yaml`, `deferred-work.md` and `owner-queue/4-1-record-the-terms-of-every-vendor-and-processor.md`

### Code Review

Reviewed 25 December 2026 by an unattended session on claude-fable-5-1, on `story/4-1-develop` at `c5e2198` (pull request #41); `main` had not moved since the development's merge. One round, in `.autopilot/rounds-review`; no second.

**Run here before any change, all passing:** `gofmt -l .` empty; `go vet ./...` and `go vet -tags egressplant ./cmd/instance`; `INSTANCE_REQUIRE_DB=1 go test -race -count=1 ./...` against Postgres 17 on a database of the review's own, 36 packages, none skipped; the seam check (19 of 19), denyscan and the boundary gate on the tree; the schema gate (24 tables, 124 columns), the isolation gate, the protocol check and `voice_v1.py`; the pack test under `testran` (8 of 8); `npm run check`, `npm run build` and the copy, which left the committed site unchanged.

**The three reviewers,** once, over the diff `origin/main...HEAD` with the static bundle left out: the adversarial and edge-case reviewers on the reviewer's own model, the acceptance auditor on the cheaper one (review ruling 2). 19 findings, 17 distinct; each read against the code before it was rated.
- **Patched, 6.** One in the tab's styles, found by the review's walk and by no reviewer: at 390 pixels the add form's role `select` took its longest option as its minimum width, and the page scrolled sideways by 34 pixels, against the development's "No overflow"; `min-width: 0` on the select and the date input, the site built, checked and copied again. The console has no JavaScript test runner (3.2's testing standards), so the guard is the walk's measurement below, by the method it records. Five in the records, four of them the reviewers': the "one test" line; the tests table's missing row; the owner-queue file's first decision, which now says that nothing asks before Story 4.2 and Epic 5; the sprint row's stale clause; and rows 31 to 34 of the mutation table, the review's own.
- **Deferred, 1:** a name members will see admits format characters (zero-width, direction override): `textShape` refuses control characters alone. Story 3.2's rule for every text field; in `deferred-work.md`.
- **Dismissed, 12, each with its reason:** a host label over 63 characters is taken (two reviewers: review ruling 1); a terms version of spaces alone is stored and counted missing (decision 2 says "empty or all space", and AC 1 lets an unfinished record be saved); `Served.MayServe` has no caller on a member path (fact 7, and "Owed to later stories" names each); a records file a later release cannot read refuses the whole snapshot (decision 5, the profile's precedent in 3.5, and the development's own deferred-work line); the stored order is the table's row index, so a row inserted later changes every file's canonical form (`TestTheProcessorTermsFormIsPinned` pins it, and the same deferred-work line names the release that changes the form); a GPU host or model proxy reached by an address, or a loopback spelt another way, is a party with `host_name` missing and no form (two reviewers: decisions 2 and 6, the copy says so, and the loopback names are `config`'s); the add form offers OpenAI and ElevenLabs before `config` can reach them, and the retention copy names OpenAI (decision 1's table and decision 8's words; Stories 5.4 and 5.11 bring the vendors); the page does not read `limits` (disclosed in the Dev Agent Record; the save names the fault); "No party is set up yet." cannot show while the model vendor is always in use (decision 8's row, for a later parties list); "that training is off" names the item for a relay that may answer "does not apply" (decision 8's words; the form offers both answers under it); the longest host speaks, complete or not (decision 2's stated cost, and the card says what is taken away); the records file is committed to the operator's repository at a publish (AD-13, as every snapshot file is).

**The mutation table, by one script in a scratch worktree over a database of its own:** rows 1 to 7, 10, 11, 15, 20 to 26 and 30 of the developer's table (every fifth row, and every row that guards an item of the floor, a gate or a refusal), and rows 31 to 34, which the review adds: 22 rows, every one red on the tests its row names, and the worktree clean after each. Two first tries were the reviewer's own: row 30's edit did not compile and was corrected; row 33 first logged under a key the logger withholds and stayed green, which is the logger's guard, and went red once the leak went under an allowed key beneath a fixed message. Row 34 turned `TestTheRuleFollowsTheKind` and `TestEveryContentPathReadsBack` red beside the pinned form, and not 3.1's `TestEveryKindHasOneCheckAndOneSerialisation`, which walks the kinds that are registered. Rule (b) was not repeated here.

**The walk,** by the cached headless browser over CDP, against a scratch command built outside the tree with a replace directive: the real routes, the real write path and store over a scratch database and a private role prefix, a stand-in door, three made-up parties in use under `.example`, and a path of the command's own that hands the head draft's records to `Served`. The database and the roles were dropped afterwards.

| Step | What was seen |
|---|---|
| The door | "Sign in to the console", the passkey button and the code path; the stand-in credential signed in without a reload |
| No record | Three parties in use: the model vendor "Fixtures only", the GPU host and the relay "May not serve members", each "Missing: a record for this host"; the add form offers the six roles |
| The relay, a name alone | "saved as draft"; missing: the terms version, that training is off, a limit on who can read it, the data processing agreement, in that order |
| The terms version and training added | Two left: the limit and the agreement |
| The limit and the agreement added | Nothing left; "Complete in your draft. It takes effect when the draft is published and passes." |
| The head draft handed to `Served`, the page reloaded | The relay "May serve members"; the model vendor still "Fixtures only" and the GPU host "May not serve members" |
| A day in the future | Under its field, with `aria-invalid`: "Give the day the agreement came into force. It cannot be in the future." |
| Added: OpenAI at `Proxy.Example.`, complete but for retention | Under "Other records" as `proxy.example`: "Fixtures only", "Missing: zero retention or modified abuse monitoring" |
| The same party added again | Refused before it was sent: "There is already a record for this party and this host. Change it above, or remove it first." |
| The relay's record removed | The label "May serve members" from what is served, "Missing: a record for this host" from the draft, and "This record is gone from your draft. Once the draft is published, it may no longer serve members." |
| By keyboard | The relay's name field takes focus with a solid outline |
| 390 pixels | Before the patch, 409 pixels wide in a 375-pixel viewport, in every state of the add form: the role `select`'s longest option set its minimum width, and the page scrolled sideways. After it, 375 of 375 in every state. Measured as `document.documentElement.scrollWidth` against `clientWidth`, with the vertical scrollbar present; the Business tab and the Overview measured 375 of 375 before and after |
| The browser's log | One network line for the 422 the refused day provoked; no policy violation |

**Not verified here:** rule (b) of the mutation table; the voice, iOS and Android jobs, under which nothing changed; and, as the development left them, a deployed instance, the signed lexicon, a real relay's or vendor's terms, and a screen reader. **Not re-checked by any independent agent:** the six patches.

**Rulings taken under delegation at the code review:** two, in the section of that name, both in the owner-queue file.

### Change Log

- 25 December 2026: created by an unattended session under the owner's standing instructions of 24 December 2026, against 2044350. Four rulings listed for the owner's read and each taken under delegation; no changeset; the owner-queue file started. Status ready-for-dev.
- 25 December 2026: developed by an unattended session; status `review`. Corrected against the tree: fact 1 and decision 5 (Story 3.4 landed first, and its `Snapshot` carries the records), the page's file name, the tests table (four rows added), the mutation table (rows 26 to 30, and the further tests each row turns red), and the line owed to Story 3.4.

- 25 December 2026: reviewed by an unattended session on Fable 5.1 (claude-fable-5-1); status `done`. Six patches, one in the tab's styles (the add form's select at 390 pixels, with the site built and copied again) and five in the records, one deferral, twelve dismissals and two rulings taken under delegation at the review. The tests table, the mutation table (rows 31 to 34), the owner-queue file and the sprint row amended.
