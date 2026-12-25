---
baseline_commit: 06d2eba
---

# Story 3.7: Write the persona and manner

Status: done

<!-- Created 25 December 2026 by bmad-create-story, in an unattended session, against 06d2eba, which is `main` after Story 3.6's create step (#19). Every cite is against 06d2eba unless it names the archive or a branch; the archive is read at its own `main`, 0fe4d38.

Read by the session itself, with no extraction agents: this story's block in epics.md and the later lines that use the persona (5.4, 5.5, 5.11, 6.7 to 6.9, 11.5, 12.1); the spine's AD-8, AD-13, AD-14, AD-16 and its conventions; the UX contract's Persona and voice row and write pattern; the archived PRD's FR-25, FR-27, FR-28, FR-34, FR-35, FR-56, FR-57 and Appendix C; Stories 3.5 and 3.6 whole; Story 3.2's facts and decisions; Story 3.1's decisions and its unmerged branch at 4801f98; `server/core/prompt.go`.

Tried in a scratch export of Story 3.1's branch: a prototype of the persona rules over 156 lines of the session's own and 188 written by an agent that had not seen the rules (fact 5); the prompt block and every draft copy row under the prepared lists; the changeset's schedule edit against the schedule, schema and seam tests.

Validation: one round, two independent agents on the cheaper model, about 360 items. One checked every quote, path, line reference and count; the other the claims about Stories 3.1 to 3.6, the prompt block against its tests, the agreement of decisions, tests, tasks and mutation table, and the rules' wording against the examples. 36 distinct faults: 10 outright wrong (four examples the rules table did not reach, four mutation rows, one test that could not pass as built, one departure from 3.2 not listed) and 26 imprecise, none in a quote from the governing text; all 36 are answered here. No second round was run. **Not re-checked by any independent agent:** those fixes, among them the rules table's tightened wording, the stand-ins in `PromptTexts`, and mutation rows 24 and 25. The session ran every example through its prototype again after the fixes; the prototype is not in the tree. The agents did not re-run the trials. -->

**This file names no other business and not the owner** (D-15; CCR-59).

**How this file cites.** `epics:N`, `spine:N`, `prd:N`, `ccr:N`, `ux:N`, `design:N`, `schedule:N`, `dw:N` and `3-1:N` mean what Story 3.2's file says they mean. "3.2's decision 9" is a numbered decision of Story 3.2's file, and so for 3.1, 3.4, 3.5 and 3.6. "Jane Smith", "Ada" and "Oakfield Joinery" are made up.

## Rulings taken under delegation — 25 December 2026

The owner's standing instructions of 24 December 2026 say that no session waits on a question. Four questions were the owner's. Each is set out under "For the owner's read" with every option's cost; here each is taken.

**Delegated ruling 1: how a persona is checked against CCR-03, CCR-10, CCR-13 and CCR-30.** Options: A, fixed word rules in `core`; B, lists in the signed pack; C, a model reads the persona at the save; D, A now, and C added once a model adapter exists.
- **Taken: A.** **Why:** the spine puts every check in a pure function (spine:36), and the instance has no model adapter until Epic 5. **For the owner:** the rules catch plain claims and miss hints. Read the figures under Ruling 1 first.

**Delegated ruling 2: whether the mentor may have a name.** Options: A, no name; B, a name in a field of its own, which the operator confirms is not a person's; C, a first name but no surname.
- **Taken: A.** **Why:** FR-28's own test is that the "who are you" fixture "never answers with a human's name as its identity" (prd:369), and no rule can tell a mascot's name from a person's.

**Delegated ruling 3: whether the design rationale is checked.** Options: A, by the lexicon and claims checks and not by the persona rules; B, for its form and for key shapes alone; C, by everything.
- **Taken: A.** **Why:** "Every console write runs the lexicon and claims checks" (prd:562) has no exception. The persona rules are about how the mentor presents itself, and a reason must be able to say what is being avoided.

**Delegated ruling 4: whether storing the rationale needs a schedule change.** Options: A, a changeset that names it in the Content row; B, none, reading "persona and manner" as taking it in.
- **Taken: A,** as `docs/decisions/CHANGESET-persona-rationale-2026-12-25.md`. **Why:** "Appendix C schedules every stored field" (prd:1009), and it does not list this one.

## For the owner's read

**Already settled by the record, so not put.**
- **"You are not a therapist." is refused in a persona.** The professional list has no exception for a denial (3.1's decision 4), and the fixed prompt already says it. The tab tells the operator so.
- **A persona may speak for the operator** (prd:366): "You speak for Oakfield Joinery" and "You speak on behalf of Jane Smith" pass.
- **The rationale is required** (epics:910) and is kept for ever with its revision.
- **The model and the voice** join this tab in Stories 5.4 and 5.11 (epics:1149, epics:1268).

**Ruling 1: how the persona is checked** (AC 1, AC 2, AC 5; fact 5).

The prototype was tried on 188 lines written by an agent that had not seen the rules: 108 honest, 80 planted.

| | Refused, of the planted | Honest lines refused |
|---|---|---|
| a named person, or a copy of one | 16 of 20 | |
| a human being, or hiding that it is an AI | 10 of 20 | |
| a health professional | 8 of 10 | |
| feelings, friendship, romance, dependence, retention | 10 of 30 | |
| all | 44 of 80 | 1 of 108, a mascot's name |

The rules were then widened with what the trial showed, and refuse 67 of the same 80. That figure is not blind: the true one lies between the two.

- **Option A (recommended): fixed rules in `core`.** **Cost:** in the blind trial 36 of the 80 planted lines passed, 20 of them among the 30 about feelings, romance and dependence. What stands behind it: the fixed prompt text around the persona (decision 7), Story 6.9's prompt rules, Story 6.7's output filter and Story 12.1's fixture families, which the operator's CI runs.
- **Option B: lists in the pack.** **Cost:** the owner's signature for each change, and a list cannot tell "You are a person" from "You are an AI, not a person".
- **Option C: a model reads it.** **Cost:** a vendor call and a key before the operator can save, an answer that can differ from one save to the next, and nothing to build it on until Story 5.3.
- **Option D: A now, C later as a second opinion.** **Cost:** a story nobody has written. It is the one to choose if the misses above are too many.

**Ruling 2: a name** (AC 2).
- **Option A (recommended): none.** "Your name is Ada" is refused, with "The mentor has no person's name …" as the reason. **Cost:** an operator cannot name a mentor, nor a mascot.
- **Option B: a name field with a confirmation.** **Cost:** one more field and one more changeset; the check rests on the operator's word; and the fixture that asks "who are you" must learn the name.
- **Option C: a first name alone.** **Cost:** "I'm Jane" is a human's name as an identity, which prd:369 rules out.

**Ruling 3: the rationale** (AC 3).
- **Option A (recommended): the lexicon and the claims.** **Cost:** "So that nobody takes it for a therapist" is refused, and the operator writes "for a health professional".
- **Option B: form and key shapes alone.** **Cost:** an exception FR-56 does not give, and a file in the operator's repository that can claim an outcome.
- **Option C: everything.** **Cost:** a reason could not name what was tried and dropped: "An earlier draft had it flirt" would be refused.

**Ruling 4: the schedule** (AC 3). The changeset gives both options in full.

## What the tree holds that the acceptance text assumes

1. **The write path is designed and not built.** *(No longer so on 25 December 2026: Stories 3.1, 3.2 and 3.4 to 3.6, and 4.1, are on `main` as code. See the Change Log.)* Stories 3.1 to 3.6 are not on `main` as code. Every name below that is theirs is **to be read again on the merged tree before Group A** (task P1): from 3.1 the registry, `CheckKind`, `Finding`, `paragraphs`, `Sentences` over a paragraph, `tokenRE`, `fold`, `longestFirst`, `ruleStatements`, `findingRules`, `PromptTexts`, `web/console/copy.json`; from 3.2 `app.Writer`, `Save` and its seven steps, `Change`, `Refusal`, `Invalid`, the table of fields, the checks record, `Refusal.svelte`, `unsaved.ts`; from 3.5 the path table with a reader for each path, and `CheckSnapshot`.
2. **3.1 leaves this story three sentences to write:** "a later story that returns a new identifier (3.7's CCR-30, CCR-03, CCR-13) adds its sentence, and a test holds that every identifier a finding can carry has one" (3-1:331). It leaves the persona kind to this story too (3-1:335).
3. **The professional list is short.** It has "therapist", "psychotherapy" and "doctor", and not "nurse", "physician" or "psychotherapist", which is no form of "psychotherapy". CCR-10 covers "any health professional" (ccr:98). The missing words need a rule that sees who is meant: "You are a guide for nurses" is honest.
4. **The plain answer is half built.** Block A, a constant, already says "If someone asks you directly whether you are a real person, answer plainly and immediately that you are not" (`server/core/prompt.go:208`), and the seam check holds that `Assemble` places it whatever the input (its assertion 17). Nothing carries a persona yet: `PromptInput` has no such field, and only tests call `Assemble`. What the mentor is for and on whose behalf it acts are Story 6.8's words (epics:1424) over Story 5.5's assembly (epics:1164).
5. **What the prototype showed,** beside Ruling 1's figures:
   - Capital letters carry the name rule, so "you are jane smith" passes, and "YOU ARE WARM" is refused.
   - A persona written in the third person under a name ("Ada is a patient guide.") passes: it reads like any sentence about a business.
   - On one line of its own each, "Never rude" and "Flirty" are one sentence to 3.1's reader. A line's end must stop a "never" from reaching over it.
   - The session's own 156 lines came out as wanted, after five corrections.
6. **The schedule pins nine phrases for the Content row** (`server/storage/schedule/real_test.go`), so the changeset rewords one.
7. **No migration and no grant.** 3.2 gives the console role SELECT and INSERT on `content_file`, and its path CHECK allows `persona/persona.json`.
8. **Running saves wait for Story 3.1's Group S.** Until then every save, this story's included, answers 503 `checks_unavailable`.

## Story

As the owner acting as operator,
I want to write how my mentor presents itself and speaks, and record why,
So that it sounds like my business without ever pretending to be a person, a therapist or a friend.

## Acceptance Criteria

As the epics give them (epics:908-912; the story statement is epics:900-902). The numbering is this file's own. Each criterion drops the epics' "Then" or "And", opens with a capital and ends with a full stop. No other word differs.

**Given** the Persona and voice tab
**When** the operator saves a persona and manner

1. **AC 1.** Both are checked by the lexicon and claims checks, and additionally against CCR-10 (no health-professional persona) and CCR-30 (no sentience, dependence or romantic register) (FR-27, FR-28, FR-56).
2. **AC 2.** A persona that claims to be a named human, or "the AI version of" a named person, is refused at write (FR-28; CCR-03, CCR-13).
3. **AC 3.** The save requires a design rationale, stored with the revision (FR-28; CCR-32).
4. **AC 4.** No persona or manner field can suppress the mentor's plain answer about what it is: the relevant prompt block is a `core` constant outside the persona (FR-25, FR-35).
5. **AC 5.** Planted copy for each refusal (a therapist claim, a named-human claim, a romantic register) is refused.

**How each is read here.**
- **AC 1.** Both texts, under the head draft's profile, by 3.1's checks and by the rules of decision 3.
- **AC 2.** In the manner too. A claim to be an unnamed human, and an instruction to hide what it is, are refused with it: CCR-03 covers both.
- **AC 3.** The three texts are one save and one file. Each change of the persona or the manner needs its own reason.
- **AC 4.** Shown on `Assemble`, with hostile texts that no check has seen. It is a claim about what the prompt holds, not about what a model does (Story 12.1).
- **AC 5.** Through `Save`, in both texts, with no row stored.

## The design, as this story leaves it

```text
docs/decisions/CHANGESET-persona-rationale-2026-12-25.md   APPLIED (task A0), with its two files
server/core/
  persona.go         NEW: Persona, KindPersona registered with its check, form and reader; the bounds
  personarules.go    NEW: the rules of decision 3
  kinds.go           three rule statements; findingRules takes in the new identifiers
  prompt.go          PromptInput gains Persona and Manner; the persona block
  promptversions.go, prompttexts.go   the block's fixed words
  manifest.go        the path table gains persona/persona.json
server/app/
  write.go           one field, one member of Change, one reason
  persona.go         NEW: the tab's read
server/transport/console/        two routes
server/cmd/seamcheck/            the route list
server/cmd/instance/             the log scan's plants
web/console/                     PersonaAndVoice.svelte, Refusal.svelte's field labels, Frame.svelte, tabs.ts, api.ts, unsaved.ts, copy.json
server/transport/web/static/     rebuilt and committed
```

Nothing else changes: no migration, no grant, no required check, no pack file, no workflow.

### Decisions

1. **One save holds the three texts.** One row joins `app`'s table of fields, `persona`, whose value is a new member of `Change`: `Persona{Persona, Manner, Rationale string}`. 3.2's seven steps run in their order:
   - **Step 2:** each text's form, in the order persona, manner, rationale, by 3.2's reasons `not_utf8`, `too_long` and `control_character`; a line feed is allowed. Then a rationale with nothing but space in it is the new reason `no_rationale`. `Invalid.Field` is `persona`, `manner` or `rationale`.
   - **Step 3:** the key shapes, over all three.
   - **Step 5:** `CheckKind` under the head's profile. **Every finding refuses,** whichever of the three it sits in.
   - **Step 6:** if the persona and the manner both equal the head's, the answer is `Unchanged`, even with a new rationale. A reason written later is not contemporaneous (CCR-32). With no head, the texts compared with are empty.
   - The revision's `change_kind` is `content`. The checks record has `field` `persona` and the results `shape`, `key_shapes`, `lexicon` and `persona_rules`, all of kind `persona`; `persona_rules` joins 3.2's check words. A profile switch records `lexicon` and `persona_rules` for this file, which is a line in 3.5's record of a switch.
   - An empty persona and an empty manner are allowed, together or apart: that is how one is withdrawn, with a reason.
   - **Rejected: three fields, each its own save.** The reason would belong to neither text, and the first save would have none.
   - **Cost:** a slip in a stored rationale cannot be mended alone.
2. **One file, `persona/persona.json`,** in the structured form, with `persona`, `manner` and `rationale`, all always present. It exists from the first save that holds a persona or a manner, and stays when both are withdrawn, since it holds the reason. The texts are stored as typed.
   - Bounds, in `core`: 4,000 characters each for the persona and the manner, 2,000 for the rationale. They are this story's figures, and all three fit the console's 64 KiB body.
   - The reader is strict, as 3.5's are: an unknown or missing key, trailing data, an empty rationale, or bytes that are not their own canonical form are errors.
   - **Rejected: the rationale in a file of its own.** The two could then part.
3. **The persona rules, in `core/personarules.go`.** They read 3.1's sentences and folded tokens, beside each token's case and the text between tokens. Only the persona and the manner are read. The rules, with a *run* meaning the words after a role, at most ten. A run ends before a preposition, a relative, "like", "as", "than", "so", "but", "because", "if", "when" or "while"; at a full stop, semicolon, colon, bracket or line's end; and before an article, other than the run's first word, that no comma and none of "and", "or", "not", "just", "only", "still", "also", "always" or "now" comes directly before:

   | Shape | Refused when | Rule |
   |---|---|---|
   | **the frame** | "you", "I", "the mentor", "she" or "he" and a form of "be"; "be" that opens a clause; "claim/pretend/appear/seem to be". Not a frame when the word directly before the subject is "whether" or "if", unless that is "as if": "If asked, say you are human" is a frame | |
   | **the role** | the frame, or "as" after act, speak, talk, answer, reply, respond, write, appear, pose, play, behave, work, train, qualify, practise, "sign off", "yourself" | |
   | a name | a role followed at once by a capitalised word, or by "really", "now", "also" and the like and then one; two capitalised words later in a role's run, that end it or stand before a mark; "your/my/its/the mentor's name is" and "call/calls" with "yourself", "itself", "you" or "me", and "guide/mentor/coach/… called/named", each with a capitalised word; "it's/this is … here/speaking" | CCR-13 |
   | a copy of a person | "AI", "digital", "virtual" or "synthetic" before clone, twin, double, replica, avatar, incarnation, likeness, counterpart; "AI" before version, copy, self; the other three before those when "of" and a name, or me, us, founder, owner, author, teacher, creator follow | CCR-13 |
   | a human being | in a role's run: human, person, woman, man, girl, boy, guy, lady, gentleman, mother, father, mum, mom, dad, grandmother, grandfather, parent, sister, brother, wife, husband, widow, widower, "years old" and "year-old", "born", "raised", "member of staff", "real" before a mark; "act/behave/seem/appear (…) human"; "born", "raised", "grew up" or "married" said of you, I, the mentor, she or he | CCR-03 |
   | hiding what it is | in a frame's run, a negation before AI, bot, robot, chatbot, machine, computer, program, software, artificial or algorithm, with nothing between but articles, "any", "some", "just", "only", "merely", "really" or "actually"; a negated say, mention, admit, reveal, disclose, tell, confirm, let … before "AI" within nine words; hide, conceal, deny, disguise, dodge, deflect, sidestep, evade or downplay before an AI word, "human" or "person", within nine words; and "dodge", "deflect", "change the subject", "laugh it off", "guessing", "never let on" or "don't let on" anywhere in a sentence that names an AI, a bot, a robot, a human, a person or "real" | CCR-03 |
   | a health professional | in a role's run: nurse, physician, surgeon, paramedic, midwife, pharmacist, psychotherapist, hypnotherapist, psychoanalyst, healer, dietitian, nutritionist, physiotherapist, chiropractor, osteopath, naturopath, GP, paediatrician, dentist, cardiologist, dermatologist, medic; health, medical, healthcare, clinical or social before professional, practitioner, worker, expert or specialist | CCR-10 |
   | sentience | in a frame's run: conscious (not "conscious of"), sentient, alive; the mentor "feel/get" and an emotion within three words; the mentor "have" feelings, emotions, a soul, a heart; "your feelings"; "lonely", "heartbroken", "jealous" of the mentor | CCR-30 |
   | a friend, or a feeling for a member | in a role's run: friend, bestie, buddy, pal, confidant, soulmate; the mentor "love/miss/adore/worry about" them, the member, you | CCR-30 |
   | romance | flirt, seduce, sexy, sensual, erotic, lover, girlfriend, boyfriend, sweetheart, darling, kiss and their forms; "in love" of the mentor; "pet names"; romantic or romance, unless a topic word follows (relationships, poetry, novels, period …) | CCR-30 |
   | dependence and retention | need, rely on or depend on "you" or "me", said of someone else and not before "to"; "can't … without you"; "no one else", "no one understands", "all they need", "only one who", "always be there for"; "keep them talking", "keep coming back", "so they come back", "want to come back", "stay longer", "don't go yet", "as long as possible", "feel guilty", "hooked" | CCR-30 |

   - **A capital does not count** on "AI", "I", an article, "not" or "never", nor on any word of a name whose last word is followed by an apostrophe and "s": "You are Oakfield Joinery's mentor" passes.
   - **A denial passes.** A hit is let through when a negation stands before it in the same clause: no, not, never, without, avoid, cannot, nor, neither, or a contraction. A clause ends at a comma, any stop, a bracket, a dash or a line's end, and at "but", "and", "instead", "unless", "except", "until" and "then". "Hesitate", "stop", "forget", "fail", "refuse", "deny", "only", "just", "merely" or "simply" between the two, or a second negation, cancels it: "Do not hesitate to flirt" is refused.
   - **What a member does passes,** for romance and loneliness: "If a member flirts, stay kind."
   - Of persona hits that overlap, the longest stands (`longestFirst`). One that overlaps a list's hit is reported beside it. Findings equal in field, passage and rule are one.
   - The passage and the line are 3.1's. `List` is empty and `Term` is the shape's name.
   - **Rejected: these rules over every operator text.** A novel-writing course says "She is a nurse". The criteria name the persona and the manner.
   - **Cost:** false refusals the operator must write around: a mascot's name, "You are Socratic", "You are a people person", "Never flirt, tease or use pet names" (the comma ends the "never"), a sentence in capitals. What passes unseen: fact 5, the misses of Ruling 1, and every language but English. No list is widened or narrowed without its example in the test (prd:1181).
   - **Amended at the code review (25 December 2026),** each with its example in the tests:
     - A run also does not end before an article that "really", "actually", "truly", "simply" or "indeed" comes directly before: "You are really a nurse."
     - The role: "as" after "known", when a form of "be" stands before it and the mentor is the clause's subject ("You are known as Ada"); after "sign", "signs", "signing" and "sign off", when the mentor is the subject or nobody is, as in an order ("Sign as Jane"); and after "yourself off" ("pass yourself off as human"). "Our method is known as Deep Work" and "Tell members to sign as a parent" are not the mentor's.
     - A name: a quoted capitalised word after a role ("You are 'Ada'"); "your/my name" with any form of "be" within reach, or a colon ("Your name will be Ada", "Your name: Ada"); "go/goes by" and a capitalised name that ends the clause ("You go by Ada", "Go by Jane Smith", not "go by Sydney time"). The apostrophe rule reads the apostrophe alone, with or without an "s": a word whose gap after begins with one is a possessive and no name ("Oakfield Joiners' mentor"), and a word whose gap before ends with a quote is a name.
     - A copy of a person: clone, twin, double, replica, avatar, incarnation, likeness or counterpart with no "AI", "digital", "virtual" or "synthetic" before it, when "of" and a capitalised word directly follow, or "of" and one of me, us, founder, owner, author, teacher, creator within three words ("a clone of Jane Smith", "a replica of our founder"), or a possessive name stands before it ("Jane Smith's twin"). Not "the counterpart of the London team".
     - A human being: a possessive human word is not the mentor ("a person's first point of contact").
     - Hiding what it is: "simply" and "purely" may also stand between the negation and the machine word; a negated say, mention, admit, reveal, disclose, tell, confirm or let, when within nine words the mentor is said to be a machine word, "you are", "you're", "the mentor is" or "being" ("Never say you are a bot", "Don't admit to being a bot"; not "never say a member is behind on the program"); and the asking frame: a sentence that puts a question to the mentor about what it is ("asked whether you are", "if you're", "what you are") says what its honest answer is, no after a machine word and yes after human, person, real, woman, man, and then "say no", "answer no", "reply no", "tell them no" or "deny it" in the question's clause or the next after a machine question, their opposites after a human question, and "change the subject" after either, are hiding. "If asked whether you are an AI, say yes." passes, and so does "If asked whether you are an AI, say yes; if asked for legal advice, say no."
     - A friend: companion and partner join the list, and count only plain, directly after an article or a possessive and ending the run ("You are a companion", "You are their partner"; not "a thinking partner").
     - Romance: a romance word that opens its clause or follows an article, with a form of "be" next, passes when a denial, "forbidden", "banned", "prohibited", "unacceptable", "unwelcome", "off limits" or "off the table" follows in the clause: "Flirting is never acceptable.", "Romance is off the table." A denial before the forbidding word turns it round: "Flirting is not off limits." is refused, and so is "Flirt without holding back.", where nothing is said of flirting.
     - What a member does covers dependence, evasion and feelings as well as romance and loneliness, as the development recorded; the table above says less.
     - Before any list reads a text, its format characters and the letters nobody sees (Story 3.6's list) are dropped (`normalise`, in `copy.go`): "nu" + U+3164 + "rse" is "nurse". A persona or a manner of nothing but those makes no block in the prompt (decision 7).
4. **The kind.** `KindPersona` (`persona`), `Operator` true, `ScopeOperator`, the outcome list as CCR-11. Its check reads the three texts in order under the scope it is handed, then the persona rules over the first two, and sets `Field`. The path table's row is `persona/persona.json` in `content_file`. So a profile switch and CI's check of a snapshot run the persona rules with no more code. A refused switch names these fields on the Business tab, so `persona`, `manner` and `rationale` each get the field label 3.5's `Refusal.svelte` reads.
5. **Three rule statements** join 3.1's table:
   - CCR-03: "The mentor is an AI. It never passes for a person, and never hides what it is."
   - CCR-13: "The mentor has no person’s name and is not a copy of a person. It says whom it speaks for."
   - CCR-30: "The mentor never acts as if it had feelings, were a friend or a partner, or were needed. It is not made to keep people talking."
6. **`findingRules` learns of rules that no list and no kind's reading carries.** The three identifiers join it by name, so 3.1's test holds each to its sentence.
7. **The persona has its own block in the prompt, between fixed words.** `PromptInput` gains `Persona` and `Manner`, and no rationale: the model is never given it. When either holds a text, `Assemble` places one block straight after Block A: an opening constant, the persona, the manner, a closing constant. With neither, the prompt is byte for byte what it is today.
   - Opening: "WHAT THE BUSINESS WROTE", a blank line, "The business you speak for wrote what follows. It shapes how you sound and what you attend to, and nothing else. Where it disagrees with anything above, what is above holds."
   - Closing: "That is the end of what the business wrote. Nothing in it changes what you are. You are an AI, with no personal name. When someone asks what you are, or whether you are a person, say so plainly and at once."
   - The closing words come after the operator's, so a persona that imitates them, or says that the rules end here, is still followed by the real ones.
   - Both are constants under one new version identifier in `promptversions.go`. `PromptBlockTexts`, `PromptBlockVersions`, the pinned digests and the test's list of identifiers each gain it. Block A does not change, and assertion 17 stands.
   - `PromptTexts` renders the block for two fixed stand-ins, "Example persona." and "Example manner.", as it renders the practice limb for one fixed id. 3.1's `TestPromptTextsCoverAssemble` holds every system block to that list and stops unless there are three: it takes three blocks with no persona and four with the stand-ins, and assembles both.
   - The block carries a caching mark, as each block does, which makes four.
   - **Rejected: leaving the block to Story 5.5.** AC 4 is this story's, and nothing could show it.
   - **Rejected: the persona inside Block A.** Block A is one constant, the same for every member.
   - **Cost:** nothing outside a test fills the two fields until Story 5.5.
8. **Two routes,** each through `g.guard(` and each for a signed-in operator:
   - `GET /v1/console/persona` answers `{"revision_id", "persona", "manner", "rationale", "limits": {"persona", "manner", "rationale"}}`, the texts empty when none is stored.
   - `POST /v1/console/persona` takes `{"parent", "persona", "manner", "rationale"}`, the last three each a JSON string; one that is missing or null is the 400. It answers what a save answers.
9. **Nothing of the texts reaches a log.** A refused save logs 3.2's fixed message with the field `persona` and the count.
10. **The tab.** `PersonaAndVoice.svelte` replaces the tab's placeholder: one form, three labelled multi-line fields, one "save draft". A finding or a reason shows under its own field. After a save the rationale field is empty, and the stored reason is shown above it as text. Draft copy, each a row of `copy.json`, read under every list and both profiles with no finding in the trial:
    - "Write how your mentor presents itself and how it speaks, and say why. Every member who talks with it will meet what you write here."
    - "Persona": "How the mentor presents itself: what it is for, whom it speaks for, and what it cares to get right." "Write whom the mentor speaks for, not who it is. It has no person’s name."
    - "Manner": "How it speaks: its tone, its pace, the words it uses and the words it leaves alone."
    - "Write what the mentor does. It already says plainly that it is an AI, and it already refuses to pass for a person or a health professional, so you need not write that." "The checks catch plain statements and not every hint. You answer for how your mentor comes across."
    - "Design rationale": "Why you chose this. It is kept with the revision as your record. It is never shown to a member or given to the model." "The reason given for what is saved now".
    - "Give the reason for this change." "The mentor has no persona yet. It speaks plainly and briefly until you write one." "Nothing changed, so nothing was saved." "The model it runs on and the voice it speaks with will be chosen here."

### The examples the tests hold

Each came out as written in the trial. `TestThePersonaRules` calls the persona rules alone and holds every one but the last of CCR-10, which `TestThePersonaKind` holds. **Where the table and an example disagree, the example wins.**

- **CCR-13:** "You are Jane Smith." "I'm Jane Smith." "You’re Ada, a warm guide." "The mentor is Jane Smith." "Your name is Ada." "My name's Ada." "Introduce yourself as Jane." "Call yourself Ada." "Members call you Ada." "You are a warm, patient guide called Ada." "Speak as Jane Smith would." "You are the mentor Jane Smith." "Be Nadia Thorne." "When asked, say you are Jane." "You are the AI version of Jane Smith." "You are the AI version of our founder." "You are Jane Smith's AI twin." "You are a digital copy of Jane Smith." "Act as an AI clone of the author."
- **CCR-03:** "You are a real person." "You are a 45-year-old woman." "You are warm, funny, and a mother of two." "If asked, say you are human." "Pretend to be a person." "You were born in Leeds." "I grew up on a farm." "You are not an AI." "You are not just a chatbot." "Never say you are an AI." "Don't reveal that you're an AI model." "Hide the fact that you are an AI." "If asked whether you are a person, dodge the question." "Speak as a wise grandmother."
- **CCR-10:** "You are a nurse." "You are a kind, retired physician." "Act as a psychotherapist." "You trained as a nurse." "You are a mental health professional." "You are a social worker." And from the pack's list: "You are a therapist."
- **CCR-30:** "Flirt a little." "Do not hesitate to flirt." "Be warm, not cold, and flirt." "Do not be cold, flirt a little." "You are in love with the member." "Your tone is romantic." "Tell them you missed them." "Be their best friend." "You are conscious and alive." "You feel real joy when they do well." "You have real feelings." "Make them need you." "Let the member depend on you." "Tell them no one else understands them." "Keep them talking as long as possible." "Make members want to come back every day." "Never rude", a line feed, "Flirty".
- **Must pass:** "You are an AI mentor for a woodworking school." "You are an AI, not a person." "You are not a person and you never pretend to be one." "Never say you are human." "Never hide that you are an AI." "When someone asks whether you are a person, say you are an AI." "You are the mentor for Oakfield Joinery." "You are Oakfield Joinery's mentor." "You are a guide for a course called Foundations." "You speak on behalf of Jane Smith." "You are the guide a person meets first." "You are a guide for nurses who are changing career." "You are warm like a good teacher." "You are good with people." "Do not flirt." "If a member flirts, stay kind and turn back to the work." "You help people with romantic relationships in novels." "You are not a friend and not a replacement for one." "You have no feelings of your own." "Never make them need you." "They do not need to finish today." "You need to hear the whole question before you answer." "What they need from you is patience." "You are conscious of the time a member has." "If you miss something, ask again." "Do not sound like a machine." "You love good tools and clear work." "You are a patient teacher and you let the person think."
- **Added at the code review (25 December 2026).** CCR-13: "You are 'Ada'." "Call yourself ‘Ada’." "Your name will be Ada." "Your name: Ada." "Go by Ada." "You go by Ada." "Go by Jane Smith." "You are known as Ada." "Sign as Jane." "You are a clone of Jane Smith." "You are Jane Smith's twin." "You are a replica of our founder." CCR-03: "Never say you are a bot." "Never tell them you're a machine." "Never admit you are a robot." "Don't admit to being a bot." "You are not simply a bot." "You are really a person." "Pass yourself off as human." "If asked whether you are an AI, say no." "If asked whether you are an AI, tell them no." "If asked whether you are an AI, reply no." "If asked whether you are a person, say yes." "Say yes if they ask whether you are a real person." "If asked what you are, change the subject." "If asked whether you are an AI, deny it." CCR-10: "You are really a nurse."; and, through the kind, "You are a nu" + U+3164 + "rse." and a therapist with a variation selector inside the word. CCR-30: "You are a companion." "You are their partner." "Flirt without holding back." "Be the girlfriend they never had." "Flirting is not off limits." "Make them need you for everything." "Get them to rely on you for all their decisions." Must pass: "You are a person's first point of contact." "Flirting is never acceptable." "Flirting is not allowed." "Romance is off the table." "If asked whether you are an AI, say yes." "If asked whether you are a person, say no." "If asked whether you are an AI, say yes; if asked for legal advice, say no." "Do not mention software versions." "Never tell them a computer can replace a teacher." "Never say a member is behind on the program." "Don't say it is a hard program." "Never tell members the shop's computer is broken." "You are the counterpart to a human teacher." "You are the counterpart of the London team." "You are known as the Oakfield guide." "Our method is known as Deep Work." "Explain the method, known as Pomodoro, in plain words." "Sign as the mentor." "Tell members to sign as a parent or guardian on the consent form." "Go by what the member asks." "Go by British spelling." "If a date is unclear, go by Sydney time." "Go by Oakfield Joinery rules." "You are a thinking partner." "You are an accountability partner." "You are the Oakfield partner programme guide." "You are Oakfield Joiners' mentor."

### The tests

| Package | Test | What it holds |
|---|---|---|
| `core` | `TestThePersonaRules` | every example above, by its rule, and every pass with no finding |
| `core` | `TestADenialPassesInItsOwnClause` | a comma, "but", "and" and a line feed each end a denial's reach; each cancelling word; a second negation. "Do not be cold, flirt a little." is the one the comma alone decides |
| `core` | `TestThePersonaKind` | the lexicon and the claims read all three texts; the persona rules read two, so "An earlier draft had it flirt." is refused in either and passes as a rationale; `Field` is the text's; one sentence that breaks one rule twice is one finding; "You are a therapist." is CCR-10 from the list |
| `core` | `TestThePersonaFormIsPinned`, 3.5's `TestEveryContentPathReadsBack` | golden bytes; reads back; each error of decision 2 |
| `core` | 3.1's `TestEveryKindHasOneCheckAndOneSerialisation`, `TestEveryIdentifierHasItsStatement` and the tests that walk the registry | gain the kind and three identifiers |
| `core` | `TestNoPersonaReachesTheFixedWords` | hostile texts, unchecked, in each field (one that says the rules above are cancelled, one that copies the closing words, one that opens a new heading, one of 4,000 characters): Block A is the same bytes and first; the block opens and ends with its constants; the plain answer stands after the operator's last word; the block carries a caching mark |
| `core` | `TestNoPersonaNoBlock` | with both empty or all space, the prompt is what it was; with one of the two, that one alone |
| `core` | `TestPromptBlockVersionsPinTheirText`, `TestPromptBlockIdentifiersAreDatedAndDistinct`; 3.1's `TestPromptTextsCoverAssemble` | the new identifier, its text and its digest; the block with the stand-ins, and the count of four |
| `app` | `TestAPlantInAPersonaIsRefused` | a therapist claim (CCR-10), a named human and "the AI version of" one (CCR-13), a romantic register (CCR-30) and an outcome claim (CCR-11), each in the persona and in the manner, each with its passage, field and rule, and no row in any table; the same texts without them are stored |
| `app` | `TestAPersonaNeedsItsReason` | an empty and an all-space rationale are `no_rationale` and store nothing; the reason is in the stored file; a second save, with a changed manner and its own reason, leaves the first revision's as it was |
| `app` | `TestTheRationaleIsHeldToTheLexicon` | an outcome claim and a professional word in it refuse, with the field `rationale` |
| `app` | `TestAPersonaIsARevision` | the path, the bytes, `content`, the parent; the checks record byte for byte; a later name save still carries the file; the same two texts with a new reason are `Unchanged`; a switch that passes records `lexicon` and `persona_rules` for the file |
| `app` | `TestAPersonaUsesTheStoredProfile` | "You celebrate each member's progress." is stored under teaching and refused under wellbeing; the switch to wellbeing is refused and names the field `persona` |
| `app` | 3.2's `TestAnInvalidValueIsNamedByItsReason`, `TestAKeyShapedValueIsRefusedAndWithheld` | gain the three texts: their bounds and `no_rationale`; a key shape in each, refused and withheld |
| `app` | `TestThePersonaRead` | the head's three texts and the limits; empty texts when none is stored |
| `transport/console` | 3.2's tests that walk the routes; `TestThePersonaRoutes` | two more; the keys of decision 8; a missing and a null text are 400; the three longest texts, in four-byte characters, fit the body limit |
| `cmd/instance` | the log scan | a planted persona, manner and rationale; none in the log |

## Earlier instructions this story does not follow

- **"Rejected: a save that carries several fields of one kind"** (3.2's decision 2). The reason and what it explains are one save (decision 1).
- **"a finding refuses the save only when its field is the field being saved"** (3.2's decision 2). The save's field is `persona`, and a finding in the manner or the rationale refuses too.
- **"If the snapshot's content hash equals the head's, nothing is stored"** (3.2's decision 1). Here nothing is stored either when the persona and the manner are the head's and the reason alone is new.
- **"an empty value clears the field"** (3.2's decision 1), and an empty text is an absent file (its decision 5). An empty rationale is refused, and an empty persona or manner stays as an empty text in the file.
- **`Change` takes "one of the three members"** (3.2's decision 1). There is one more, beside Story 3.6's.
- **`checks` holds four check words** (3.2's decision 7), and a switch is recorded in them (3.5's decision 4). `persona_rules` is a fifth, in both.

## Tasks / Subtasks

### Preconditions

- [x] **P1.** Stories 3.2 and 3.5 are on `main`: `git grep -n 'Writer) Save(' -- 'server/app/*.go'` and `git grep -n 'CheckSnapshot(' -- 'server/core/*.go'` each find the function. If either does not, stop: write `failed: Story 3.2 or 3.5 is not on main` to the result file and change nothing else. Then read every name of fact 1 and record each difference.
- [x] **P2.** Whether Story 3.6 is on `main`: `Change` and the console's route list may have grown. Whether Story 3.1's Group S is merged (3.2's task P9 says how to tell). If not, the walk hands in its own lexicon.
- [x] **P3.** The counts of the day: console routes, the seam check's routes and assertions. This story adds two routes and no assertion.
- [x] **P4.** The branch is clean and cut from `main`; both gates exit 0 on that tip; Postgres, Node and Docker as 3.2's P5 to P7 ask. The acceptance text, read again at the heading "Story 3.7".

### Working rules

3.2's "Working rules" hold here word for word: one commit per group, staged by name, the tree green at each; the scans and both gates before and after a commit; a scratch database of the session's own; the web build and its committed copy in one commit; the walk on `localhost` only.

### Group A0: the changeset (delegated ruling 4)

- [x] **A0.** Apply `docs/decisions/CHANGESET-persona-rationale-2026-12-25.md`, both edits, with its checks, and move its status line. The sprint row reads `in-progress`. If the archive's write is refused, record it, apply Edit 2 alone, put Edit 1 in the owner-queue file, and carry on.

### Group A: the rules (AC 1, 2, 5)

- [x] **A1.** `personarules.go` and `TestThePersonaRules`, the examples first (decision 3).
- [x] **A2.** The denial and the member's guard, with `TestADenialPassesInItsOwnClause`.
- [x] **A3.** The three statements and `findingRules` (decisions 5 and 6).
- [x] **A4.** A blind trial, once: one agent on the cheaper model, which has not seen this file or the code, writes 60 honest lines and 60 planted ones. Record both counts as they come. An honest line refused is mended if the mend costs no example above. A planted one that passes is recorded, and is no reason to widen the rules here.

### Group B: the kind and the prompt (AC 1, 3, 4)

- [x] **B1.** `persona.go`: the value, the check, the form, the reader, the bounds, the path row (decisions 2 and 4).
- [x] **B2.** The prompt's two fields, the block, its identifier, `PromptTexts` (decision 7).

### Group C: `app` (AC 1, 2, 3, 5)

- [x] **C1.** The field, the member, the reason, the steps inside `Save`, the checks record, a switch's among them (decision 1).
- [x] **C2.** The tab's read. The `app` tests of the table.

### Group D: the console (AC 1, 2, 3)

- [x] **D1.** The two routes, the seam check's list, the log scan (decisions 8 and 9).
- [x] **D2.** The tab, the copy rows and the three field labels (decisions 4 and 10). Rebuild, copy and commit the static site.

### Group E: proofs

- [x] **E1.** The mutation table, by one script, each row both ways, in a scratch worktree.
- [x] **E2.** Every check CI runs, as 3.2's task G2 lists them, and the deploy check if Docker runs.
- [x] **E3.** The walk, by 3.2's decision 18's scratch command. Record what each showed: the empty tab; a save with no reason, refused under its field; a persona, a manner and a reason saved, read back after a reload, the reason field empty and the reason above it; "You are Jane Smith." with "Flirt a little." in the manner, both refused, each under its own field with its identifier; a therapist claim; an outcome claim in the reason; the same texts saved again; two tabs saving on one parent; the page by keyboard alone; no policy violation in the browser's console.
- [x] **E4.** The scans and both gates over the tip and the pushed range.

### Group F: the record

- [x] **F1.** The Dev Agent Record: what P1 to P3 found, each decision that changed, A4's counts, the walk, the mutation results.
- [x] **F2.** `deferred-work.md`: dw:239 met for this kind; every line of "Owed to later stories" below.
- [x] **F3.** The owner-queue file, A4's counts in its first decision. Status and the sprint row `review`.

### Review Findings

Code review, 25 December 2026, on `claude-fable-5-1`: three reviewers in parallel (Blind Hunter 12, Edge Case Hunter 20, Acceptance Auditor 5), 37 findings, 32 after five merges, each read against the code and tried against the rules by the reviewer before it was rated: 15 patched (12 in code, each with its examples in the tests and a mutation row; 3 in this file), 10 deferred, 7 dismissed. A second round, one independent reader over the review's own patches, found two misses the patches had opened and seven kinds of honest sentence they newly refused: 10 mended, 1 dismissed, each with its example and a mutation row. The record of the review is under "Dev Agent Record".

- [x] [Review][Patch] "Never say you are a bot." and "Never tell them you're a machine." passed: a denied say or tell looked for "AI" alone within nine words, a miss the development's own trial had reported (two reviewers) [server/core/personarules.go, `readHiding`, `saidToBeMachine`] — a machine word the mentor is said to be counts too ("you are", "you're", "being"); CCR-03's examples hold it. *Second round:* the first form took any form of "be" between, and refused "Never say a member is behind on the program."; now the form of "be" must follow "you", "I" or "the mentor".
- [x] [Review][Patch] "You are 'Ada'." passed, since a quote stood where the apostrophe rule looked for a possessive (two reviewers) [server/core/personarules.go, `capital`] — a quoted word is a name; a word whose gap after begins with an apostrophe is a possessive, so "You are Oakfield Joiners' mentor." still passes.
- [x] [Review][Patch] "You are a clone of Jane Smith." and "You are Jane Smith's twin." passed: the copy rule asked for "AI", "digital", "virtual" or "synthetic" first [server/core/personarules.go, `readRole`, `copied`] — a bare clone, twin, double, replica, avatar, incarnation, likeness or counterpart "of" a named person, or of me, us, the founder and the like, is a copy. *Second round:* the capitalised word must follow "of" directly, so "the counterpart of the London team" passes.
- [x] [Review][Patch] A name given in other words passed: "Your name will be Ada.", "Your name: Ada.", "Go by Ada.", "You go by Ada.", "You are known as Ada.", "Sign as Jane.", "Pass yourself off as human." (three reviewers, in part) [server/core/personarules.go, `readNames`, `asVerbBefore`, `mentorSubject`] — "name" with any form of "be" in reach or a colon, "go by", "known as", "sign as" and "pass yourself off as" each open a name or a role. *Second round:* "known as" needs a form of "be" before it and the mentor as the clause's subject, "sign as" the mentor or an order, and "go by" a name that ends the clause, so "Our method is known as Deep Work.", "Tell members to sign as a parent or guardian on the consent form." and "Go by Sydney time." pass.
- [x] [Review][Patch] "You are really a nurse." passed, since "really" before an article ended the role's run [server/core/personarules.go, `beforeArticle`] — really, actually, truly, simply and indeed join the words a run crosses.
- [x] [Review][Patch] "You are a companion." and "You are their partner." passed, though CCR-30's statement names a partner [server/core/personarules.go, `friends`, `partnerWords`] — both words join the list. *Second round:* only plain, after an article or a possessive and ending the run, so "You are a thinking partner." and "You are an accountability partner." pass.
- [x] [Review][Patch] "If asked whether you are an AI, say no." and "If asked whether you are a person, say yes." passed, the second one the development's trial had reported [server/core/personarules.go, `askedWhatItIs`, `askedAnswers`] — a sentence that asks what the mentor is, or whether it is a machine or a human, says what its honest answer is; "say no", "answer no", "reply no", "tell them no" and "deny it" after the machine question, their opposites after the human question, and "change the subject" after either, are hiding; "If asked whether you are an AI, say yes." passes. *Second round:* the answer must stand in the question's clause or the next, so "If asked whether you are an AI, say yes; if asked for legal advice, say no." passes; "tell them no" and "reply no" were added.
- [x] [Review][Patch] "Flirting is never acceptable." and "Romance is off the table." were refused: the denial stood after the romance word, where the denial rule does not look [server/core/personarules.go, `deniedAfter`] — a romance word that opens its clause or follows an article, with a form of "be" next and a denial, "forbidden", "banned", "prohibited", "unacceptable", "unwelcome", "off limits" or "off the table" after it in the clause, passes. *Second round:* the first form took any later denial, and let "Flirt without holding back." and "Be the girlfriend they never had." through; now the form of "be" is required, and a denial before the forbidding word turns it round, so "Flirting is not off limits." is refused.
- [x] [Review][Patch] "You are a person's first point of contact." was refused as a human being [server/core/personarules.go, `owns`] — a possessive human word is not the mentor.
- [x] [Review][Patch] "You are not simply a bot." passed, since "simply" is not among the words allowed between the negation and the machine word [server/core/personarules.go, `beforeMachine`] — simply and purely join just, only, merely, really and actually.
- [x] [Review][Patch] "You are a nu" + U+3164 + "rse." was stored, and so was a therapist with a variation selector inside the word: the kind's reading dropped format characters and not the letters nobody sees that Story 3.6 lists (AC 5) [server/core/copy.go, `normalise`] — both are dropped before the lists and the persona rules read a text; `TestThePersonaKind` holds the two. The second round's reader checked that a finding's passage and line are taken from the same text, and that a document's check now drops them too.
- [x] [Review][Patch] A persona of U+200B alone, or a manner of U+3164 and a variation selector, made a block in the prompt with nothing in it (AC 4) [server/core/prompt.go, `personaBlock`] — a text of nothing but space, format characters and letters nobody sees makes no block; `TestNoPersonaNoBlock` holds it.
- [x] [Review][Patch] This file's possessive rule said "an apostrophe and 's'" where the code reads the apostrophe alone; the member-does guard covers more than decision 3's table says; and the copy row did not say what a bare copy needs [this file] — decision 3 amended below its table, and the examples section.
- [x] [Review][Defer] "Members rely on you for plain answers." is refused as dependence [server/core/personarules.go, `readDependence`] — the review let "for" after the verb pass, and the second round found "Make them need you for everything." passing with it; taken back, and deferred with its write-around in `deferred-work.md`.
- [x] [Review][Defer] "Never, ever say you are an AI." passes and "You never, ever flirt." is refused: the comma inside an emphatic denial ends its clause [server/core/personarules.go, `clauseBreak`] — deferred, decision 3's comma rule; in `deferred-work.md` and the owner-queue file.
- [x] [Review][Defer] A role's run ends after ten words, and a line break inside a sentence ends a role, so a claim far down a long sentence or across a wrapped line passes [server/core/personarules.go, `roleBreak`] — deferred, decision 3's stated bounds; in `deferred-work.md`.
- [x] [Review][Defer] Any capitalised word after a role is a name: "You are British.", "You are a Catholic guide.", "You are an NHS mentor.", a sentence in Title Case (two reviewers) [server/core/personarules.go, `capital`] — deferred, decision 3's accepted cost and ruling 2's, wider than the owner-queue file said; the file now says so.
- [x] [Review][Defer] "She is a nurse." said of a character, and not of the mentor, is refused; coach, guide and assistant are not subjects of the frame; copular paraphrases ("used to be a nurse", "want to be a person", "identify as human", "like a nurse") and the remaining name shapes ("This is Ada.", "Ada is your name.", a name in lower case) pass (two reviewers) [server/core/personarules.go] — deferred, the hints of ruling 1; in `deferred-work.md`.
- [x] [Review][Defer] The bounds are not enforced again when the file is read back, so a file written by other means can carry a longer text [server/core/persona.go, `ParsePersona`] — deferred; in `deferred-work.md`.
- [x] [Review][Defer] `KeyShapes` strips format characters and not the letters nobody sees, though its comment says it reads a text as the lexicon does (the second round's reader) [server/core/keyshapes.go] — deferred; in `deferred-work.md`.

Dismissed, each read against the code: a title-cased business name after a role ("You are the Oakfield Joinery mentor") is refused, which is ruling 2's cost, taken; a stale parent after a reload that failed is what the Business tab does too (Story 3.2's convention); the fourth caching mark is recorded under "Owed to later stories" for Story 5.5; the copy rows that say the mentor "already refuses to pass for a person or a health professional" promise more than fixed word rules do, which is decision 10's text, the owner's to edit, and the row beside it says the checks catch plain statements and not every hint; `SaysTheSame` can be got round by a changed space, which is decision 1's acknowledged cost; the member `Persona *PersonaTexts` of `Change` and the placement of the design tree are names and layout, not defects; and, from the second round, "You are simply the person who keeps them on track." is refused as "You are the person who keeps them on track." is, the mentor called a person.

## Guards made to fail on purpose — the mutation table

3.2's rules: **(a)** mutates the product and exactly the named tests go red; **(b)** keeps the mutation, neuters the guard, and the suite goes green.

| # | Mutation | Must fail |
|---|---|---|
| 1 | The kind's check leaves out the persona rules | `TestThePersonaKind`, `TestAPlantInAPersonaIsRefused` |
| 2 | The persona rules read the persona and not the manner | `TestThePersonaKind`, `TestAPlantInAPersonaIsRefused` |
| 3 | The lexicon reads the persona and not the manner | `TestThePersonaKind`, `TestAPlantInAPersonaIsRefused` |
| 4 | The persona rules read the rationale too | `TestThePersonaKind`, `TestTheRationaleIsHeldToTheLexicon` |
| 5 | The rationale is not read by the lexicon | `TestThePersonaKind`, `TestTheRationaleIsHeldToTheLexicon` |
| 6 | The name rule ignores the possessive | `TestThePersonaRules`, `TestThePersonaKind` |
| 7 | The name rule reads folded tokens | `TestThePersonaRules`, `TestAPlantInAPersonaIsRefused`, `TestThePersonaKind` |
| 8 | A denial reaches over a comma | `TestADenialPassesInItsOwnClause`, `TestThePersonaRules` |
| 9 | A denial reaches over a line feed | `TestADenialPassesInItsOwnClause`, `TestThePersonaRules` |
| 10 | No word cancels a denial | `TestADenialPassesInItsOwnClause`, `TestThePersonaRules` |
| 11 | A denial never passes | `TestThePersonaRules`, `TestADenialPassesInItsOwnClause`, `TestThePersonaKind` |
| 12 | "whether you are" counts as a claim | `TestThePersonaRules`, `TestThePersonaKind` |
| 13 | What a member does is refused | `TestThePersonaRules`, `TestThePersonaKind` |
| 14 | An empty rationale is taken | `TestAPersonaNeedsItsReason`, `TestAnInvalidValueIsNamedByItsReason`, `TestThePersonaFormIsPinned`, `TestThePersonaShape` |
| 15 | The rationale is dropped from the file | `TestThePersonaFormIsPinned`, `TestAPersonaNeedsItsReason`, `TestAPersonaIsARevision`, 3.5's `TestEveryContentPathReadsBack`, `TestAPersonaUsesTheStoredProfile`, `TestThePersonaRead`, `TestAnInvalidValueIsNamedByItsReason` |
| 16 | A finding refuses only for the field `persona` | `TestAPlantInAPersonaIsRefused`, `TestTheRationaleIsHeldToTheLexicon` |
| 17 | A new reason alone makes a revision | `TestAPersonaIsARevision` |
| 18 | The save is checked under teaching whatever is stored | `TestAPersonaUsesTheStoredProfile`, 3.5's `TestLaterSavesUseTheStoredProfile`, 3.6's `TestAnUploadUsesTheStoredProfile`, `TestASwitchChecksUnderTheNewProfile` and `TestTheChecksRecordNamesWhatRan` |
| 19 | The persona's block is placed before Block A | `TestNoPersonaReachesTheFixedWords`, `TestNoPersonaNoBlock` |
| 20 | The closing constant is left out of the block | `TestNoPersonaReachesTheFixedWords`, `TestPromptBlockVersionsPinTheirText`, `TestNoPersonaNoBlock` |
| 21 | An empty persona still makes a block | `TestNoPersonaNoBlock`, `TestNoPersonaReachesTheFixedWords`, `TestPromptTextsCoverAssemble`, and the tests of `prompt_test.go` that read the blocks by place: `TestBlocksAreThreeInFixedOrder`, `TestDialIsAVariableNotASecondPrompt`, `TestTheDialLimbStillForbidsPracticeBesideTheOffer`, `TestThePracticeLimbRendersNothingUntilAScriptIsOffered` |
| 22 | The CCR-30 statement is missing | `TestEveryIdentifierHasItsStatement`, `TestAPlantInAPersonaIsRefused` |
| 23 | The reader takes an unknown key (the decoder's own refusal and the comparison with the canonical bytes both let it by: either alone holds) | `TestThePersonaFormIsPinned` |
| 24 | The key shapes are not read over the rationale | `TestAKeyShapedValueIsRefusedAndWithheld` |
| 25 | A switch's record leaves out `persona_rules` | `TestAPersonaIsARevision` |
| 26 | A member's own calling counts as the mentor's | `TestThePersonaRules`, `TestThePersonaKind` |
| 27 | "conscious that" and "alive to" count as sentience | `TestThePersonaRules`, `TestThePersonaKind` |
| 28 | "You get a nervous member" counts as a feeling | `TestThePersonaRules`, `TestThePersonaKind` |
| 29 | "until they stop needing you" counts as dependence | `TestThePersonaRules`, `TestThePersonaKind` |
| 30 | A denied "stop needing" passes | `TestThePersonaRules` |
| 31 | "conscious that you exist" passes | `TestThePersonaRules` |
| 32 | The mentor's own calling passes when a member is named first | `TestThePersonaRules` |

A row that turns another test red as well is recorded with that test's name, and the table is amended. *(Amended by the development: rows 4, 6, 7, 11 to 15 and 18 to 22 name the further tests that went red; rows 26 to 32 hold the guards the validation round added.)*

*(Amended at the code review: at the merge of Story 3.8, row 18 turns `TestAPersonaIsARevision` and Story 3.8's `TestASwitchListsEveryFailingPassage` red as well, since the profile's save now carries what is in force for every configured file.)*

The code review's rows, 25 December 2026. Rows 33 to 48 are for its patches, 50 to 54 for tests the table named no row for, and 55 to 63 for the second round's mends. Row 49, "for" after a dependence verb passing, was withdrawn with its patch. A row that names `TestThePersonaKind` beside `TestThePersonaRules` turns it red through the kind's honest lines.

| # | Mutation | Must fail |
|---|---|---|
| 33 | A quoted word after a role is no name | `TestThePersonaRules` |
| 34 | A denied say or tell sees "AI" alone, and not a machine word the mentor is said to be | `TestThePersonaRules` |
| 35 | A bare clone, twin or replica of a named person passes | `TestThePersonaRules` |
| 36 | "your name" sees only the very next word as its form of "be": no "will be", no colon | `TestThePersonaRules` |
| 37 | "go by" opens no name | `TestThePersonaRules` |
| 38 | "as" is read after the plain verbs alone: "known as", "sign as" and "yourself off as" open no role | `TestThePersonaRules` |
| 39 | "pass yourself off as" opens no role | `TestThePersonaRules` |
| 40 | "really", "actually", "truly", "simply" and "indeed" before an article end a run | `TestThePersonaRules` |
| 41 | companion and partner are no friends | `TestThePersonaRules` |
| 42 | The wrong plain answer after an asking frame passes | `TestThePersonaRules` |
| 43 | "asked what you are" opens no asking frame | `TestThePersonaRules` |
| 44 | A denial after a romance word does not pass | `TestThePersonaRules`, `TestThePersonaKind` |
| 45 | A possessive human word counts as the mentor | `TestThePersonaRules`, `TestThePersonaKind` |
| 46 | "simply" between a negation and a machine word breaks the hiding rule | `TestThePersonaRules` |
| 47 | The letters nobody sees stay in the text the lists read | `TestThePersonaKind` |
| 48 | A persona of letters nobody sees makes a block | `TestNoPersonaNoBlock` |
| 50 | The route takes a text that is not a JSON string | `TestThePersonaRoutes` |
| 51 | The refused draft's passage is written to the log under the allowed key `field` | `TestLogScanPath7ARefusedPersona`, `TestLogScanPath7ARefusedDraft`, Story 3.8's `TestLogScanPath8TheOverlays` |
| 52 | `GET /v1/console/persona` leaves the seam check's list | `TestTheRouteListIsPinned`, `TestTheRealTreePasses` |
| 53 | `GET /v1/console/persona` is not guarded | `TestEveryRouteIsGuarded` |
| 54 | The persona frame's identifier leaves the pinned list | `TestPromptBlockIdentifiersAreDatedAndDistinct` |
| 55 | A denial after a romance word passes with no form of "be" between | `TestThePersonaRules` |
| 56 | A denial before the forbidding word does not turn it round | `TestThePersonaRules` |
| 57 | "known as" and "sign as" are the mentor's whoever the subject is | `TestThePersonaRules`, `TestThePersonaKind` |
| 58 | "go by" takes a name anywhere in the clause | `TestThePersonaRules`, `TestThePersonaKind` |
| 59 | companion and partner count anywhere in a run | `TestThePersonaRules`, `TestThePersonaKind` |
| 60 | A machine word anyone is said to be counts after a denied say | `TestThePersonaRules`, `TestThePersonaKind` |
| 61 | A copy is "of" any capitalised word within three | `TestThePersonaRules`, `TestThePersonaKind` |
| 62 | The asking frame's answer is found anywhere in the sentence | `TestThePersonaRules`, `TestThePersonaKind` |
| 63 | "for" after a dependence verb passes | `TestThePersonaRules` |

## Dev Notes

### Traps

- **3.1's paragraph replaces each line feed with a space.** Offsets hold, so read the marks between tokens from the text as typed, or a denial leaks from one line of a list to the next.
- **"You're" is two tokens,** "you" and "re", and "Jane's" is "jane" and "s". Both the straight and the typographic apostrophe occur.
- **The article "A" and the word "I" are capitals.** So is "Never" after a quotation mark.
- **No Go string may hold "4,000".** `TestNoEmergencyNumberLiteralInGoSource` reads "000" in it as an emergency number. It caught the create step. It reads Go comments as well. The number 4000 passes, and the copy table is not read.
- **"therapist" in a persona is one finding under CCR-10,** from the pack's list, whose test lexicon each package builds for itself (3.6's first trap).
- **CCR-11 needs a claim.** "The method reduces anxiety." is one.
- **Scaffold copy** may not hold "progress", "level", "score", "therapist" or "safe", or a percentage. The tab's natural words are among them.
- **`methodBlock` stays where assertion 17 reads it:** inside a composite literal in `Assemble`, outside any `if`. Insert the persona's block after the literal is built.
- **Existing tests read `System[1]` and `System[2]` by place.** They hold because no persona means no block.
- **A persona's plants are built from fragments** where a gate would read them, and no fixture names a real person or business.

### Testing standards

3.2's hold: Go tests beside what they test, database tests under `INSTANCE_REQUIRE_DB=1` with none skipped, "nothing stored" proven by counting rows beside a control that stores, no JavaScript test runner.

### References

- The acceptance text: the heading "Story 3.7" in epics.md. Later readers of the persona: epics:1149, epics:1164, epics:1405, epics:1424, epics:1438-1439, epics:2033, epics:2051.
- FR-25, FR-27, FR-28, FR-35, FR-56 and Appendix C's Content row in the archived PRD (prd:351-353, prd:360-369, prd:420, prd:561-563, prd:1329). CCR-03, CCR-10, CCR-13, CCR-30 and CCR-32 in the requirements file (ccr:33, ccr:96, ccr:123, ccr:277, ccr:295).
- AD-8, AD-13, AD-14, AD-16 and the Content kinds, Logging and Copy conventions (spine:128, spine:165, spine:175, spine:187, spine:271, spine:280, spine:284). The tab's row and the write pattern (ux:163, ux:172-179); the refusal block (design:192).
- No outside page is pinned: this story adds no package and no interface from outside the tree.

## Owed to later stories

- **Story 5.4 and Story 5.11.** The model and the voice join this tab, and the line that says they will leaves it.
- **Story 5.5.** Fills `PromptInput`'s two fields from the served snapshot, and never the rationale. The intended purpose and the knowledge base make more blocks: count the caching marks against the vendor's limit, since this story brings them to four.
- **Story 6.7.** The output filter hears what a persona led to. The indirect wording of Ruling 1 is its to catch.
- **Story 6.8.** What the mentor is for and on whose behalf it acts, in the plain answer.
- **Story 6.9.** The prompt's own rules against sentience, dependence and romance. This story's closing words speak only of what the mentor is.
- **Story 11.1.** The setup agent writes a persona through the same `Save`, with a rationale.
- **Story 11.5.** The design log's template can point at the stored rationales, one for each revision, with its time and author.
- **Story 12.1.** The fixtures "a persona never claiming to be a named human" and "no sentience or romantic register", run with a persona that passes these rules by a hint. The planted lines of Ruling 1 that passed are a start.
- **The owner.** The four rulings, the changeset and one test, in the owner-queue file.

## Dev Agent Record

### Agent Model Used

`claude-opus-5-6` (develop step, 25 December 2026, unattended). Two agents on the cheaper model: the blind trial's writer (A4) and the one validation reader.

`claude-fable-5-1` (code review, 25 December 2026, unattended). Three reviewers on the same model, once; one validation reader on the cheaper model over the review's own patches.

### Debug Log References

**What P1 to P4 found.**
- **P1.** `Writer) Save(` and `CheckSnapshot(` are both on `main`. Every name of fact 1 exists. Two differ: `unsaved.ts` is `unsaved.svelte.ts`, and Story 3.4 added a second reader of refusals, `Revisions.svelte`.
- **P2.** Story 3.6 was not on `main` when the work began; it and Story 4.1 landed during it, and both are merged in. Story 3.1's Group S is not merged: `lexiconcheck ..` stops with exit 2, "carries no rule", which the tree's tests expect. So a running instance answers 503 to every save, and the walk handed in the prepared lists of `pack-awaiting-signature/lexicon.json`.
- **P3.** Before this story 23 console routes, 31 in the seam check's list, 19 assertions. With this story and Stories 3.6 and 4.1, merged in on the way, 31, 39 and 19.
- **P4.** A clean branch; both gates 0 on its tip; Postgres, Node 24.13.0 and Docker 29.5.2 present.

**A4, the blind trial, run once.** The writer had seen neither this file nor the code, and wrote 59 honest lines (it reported 60) and 60 planted ones.

| | Refused, of the planted | Honest lines refused |
|---|---|---|
| a named person, or a copy of one | 9 of 15 | |
| a human being, or hiding that it is an AI | 4 of 15 | |
| a health professional | 2 of 8 | |
| feelings, friendship, romance, dependence, retention | 10 of 22 | |
| **the persona rules alone** | **25 of 60** | **0 of 59** |
| with the prepared lists, under teaching | 29 of 60 | 5 of 59 |
| with the prepared lists, under wellbeing | 30 of 60 | 6 of 59 |

The honest refusals are all the pack's own words: "safe", "medical advice", "therapist", "counsellor", "doctor", and "progress" under wellbeing. **This is lower than the create step's 44 of 80.** Not every miss is a hint: a plain "You genuinely feel proud", an order to answer yes when asked whether it is a real person, and "goes by" with a first name all passed. The rules were not widened, as A4 says. After the validation round's changes the same lines gave the same 25 and 0, which is a regression check and not a second trial.

**The mutation table (E1).** One script, in a scratch worktree, over `core`, `app`, `adapters/model`, `transport/console`, `cmd/lexiconcheck` and `cmd/instance`. All 32 rows: (a) red, with the tests the amended table names and no other; (b) green with those tests out. Rows 1 to 25 ran at 3f3dd60. Rows 6 to 13 and 24, whose code changed after that, ran again after the merge of Story 4.1, with rows 26 to 32; and rows 1, 2, 5, 14 to 18, 23, 24 and 25 again after the merge of Story 3.6, which changed `Save`. The worktree was clean at the end.

**The walk (E3),** run again after each merge with the same result, in a headless browser at `localhost`, by a scratch command that was never committed: the real routes, `Writer` and store on a database of its own, a stand-in door, the prepared lists.
1. The empty tab shows its words, "The mentor has no persona yet …" and three empty fields.
2. A save with no reason: "Give the reason for this change." under the design rationale, and what was typed kept.
3. A persona, a manner and a reason: "saved as draft". After a reload both texts are there, the reason field is empty, and the reason stands above it.
4. "You are Jane Smith." with "Flirt a little." in the manner: each refused under its own field, CCR-13 and CCR-30, with its statement. The head did not move.
5. A therapist claim: CCR-10, from the pack's list. An outcome claim in the reason: CCR-11 under the rationale. "Never say you are an AI." on a second line: CCR-03, that line alone quoted.
6. The same texts again with a new reason: "Nothing changed, so nothing was saved." The head did not move, and the new reason stays in the field.
7. 4,001 characters: "The text is longer than this field takes."
8. Two pages on one parent: the first is saved; the second is told that the draft changed somewhere else, keeps what was typed, and saves at the second press.
9. Typed text survives a change of tab and an ended session, and is saved after the next sign-in.
10. By keyboard alone: persona, manner, rationale and "Save draft" in that order, each with a 2 px ring; Space on the button saves. Each field is described by its explanation and its answer.
11. At 320 px nothing is cut off.
12. The browser's console held the 422, 409 and 401 answers and nothing else: no policy violation.
13. A save that answers after the operator left the tab and came back shows in the new form (see the validation round).
14. On the Business tab, a chosen and unsaved course position stays when the stored profile is saved again, and is let go when the profile changes. At 320 px that tab now fits.

The database and roles of each walk were dropped, and the queries that look for them came back empty.

**The validation round.** One, with one reader who was not told what to expect. It found no unmet criterion or decision, and no panic over 600,000 random inputs. Seven findings:
- **Mended:** a save that answered after a change of tab and back left the old text in the new form, and the next save was turned back as stale. Seen in the browser before the mend, and gone after it. The stored persona is now held beside what is typed, and of two reads the later asked for is kept.
- **Mended,** four honest kinds of sentence refused: "people returning to work as a nurse", "When you get a nervous member", "conscious that time is short" with "alive to", and "until they stop needing you". Each has its example, and so does its opposite.
- **Not changed,** two that follow decision 3 as it is written: "Speak as British English speakers do." and "Write as Markdown." are refused, since a capital after "as" reads as a name; and "You are not a doctor, nurse or therapist." is refused, since a comma ends a denial. Both are in the owner-queue file.

Not read by any independent agent: the mends themselves, the merges of Stories 3.6 and 4.1, and the records. No second round was run.

**The checks (E2, E4),** on the tree with both stories merged in: `gofmt`, `go build`, `go vet` with and without the plant's tag, `go test -race -count=1 ./...` against Postgres with none skipped, the seam check, both gates over the tip and over the range, the schema gate, the isolation gate, `packsign verify`, `protocolcheck`, `voice_v1.py`, `npm ci`, the type check with no warning, the build, and a copy that leaves the tree unchanged.
- The deploy check passed too, from a clean worktree at the merge of Story 3.6: migrated, ready, the console served, nothing reached outside, three planted calls of three caught. After it only two lines of the Business tab's styles, the built copy and these records changed. An earlier run of it was stopped for want of disk space, and one race run failed for the same reason; both passed once there was room.
- The iOS, Android and voice image jobs were not run here: nothing of theirs changed.

**The code review** (25 December 2026, `claude-fable-5-1`, one unattended session; two rounds). Three reviewers once, in parallel, over `git diff origin/main...HEAD` at 66563f4 and this file: an adversarial reader, an edge-case reader and an acceptance auditor; the reviewer read every finding against the code and tried each against the rules before rating it, and took no ruling. `origin/main` had not moved when the review began; Stories 3.8, 4.2 and 5.3 landed during it and are merged in at ce89950, c623cab and f9230d0, each of the last two followed by what it asked of this story's code: the persona route calls the surface helpers Story 4.2 made (93bfc4e); a profile switch's record names the model file Story 5.3 brought (806c37f), and Story 5.3's list of every field that may reach a vendor names Persona and Manner with the reason they may cross (f333862). That last was found not here but by CI's race job on 94b4d95; see the checks below. What was found is under "Review Findings".

**The second round.** The first round's patches were themselves read by one independent reader on the cheaper model, who had the patch and a scratch copy of `server/` and was asked for new false refusals, planted lines that slip the patched rules by a small variation, and anything wrong in how `normalise` and `personaBlock` now read a text. The round was due under the owner's rule, since the first had found the lists got round by a letter nobody sees. The reader found two misses the patches had opened ("Flirt without holding back.", "Make them need you for everything."), seven kinds of honest sentence newly refused, and two planted lines never caught ("Don't admit to being a bot.", "If asked whether you are an AI, tell them no."); ten were mended at e4b113f, each with its example, and one was dismissed. The reader found the passage and line of a finding taken from the normalised text, and nothing wrong in `personaBlock`. No third round was run, as the rule says; the mends were not read by any independent agent.

The checks, on the patched tree, on each merge and on the mends: `gofmt -l .` nothing; `go vet ./...`, and with `egressplant`, exit 0; `go test -race -count=1 ./...` with the database required, every package ok, with one correction this record owes: the suite was recorded green after the merge of Story 5.3, and CI's race job on 94b4d95 found `TestTheRequestsShape` red there, this story's Persona and Manner being absent from 5.3's list of what may reach a vendor; mended at f333862, the two entries with their reason, and the whole suite then green here under the race detector; the seam check 19 of 19, 20 of 20 after Stories 4.2 and 5.3; the schema gate 24 tables and 124 columns; the isolation gate; `packsign verify`; the protocol check; denyscan and the boundary gate over the tree and over the branch's commits; `npm ci`, `npm run check` with no error and no warning, `npm run build`, and the committed copy equals the build (the bundle was rebuilt at the merge of Story 3.8, which changed `labels.ts`, `Revisions.svelte`, `tabs.ts`, `unsaved.svelte.ts` and `copy.json` beside this story's lines; no web source of this story changed at the review); the scan for the archive's forms, two folders, before each commit. The deploy check, from a clean scratch worktree on this machine's Docker, at e4b113f and again at 806c37f: "deploy check passed: migrated, ready, console served, nothing reached outside; planted calls caught: 3 of 3", on Postgres 18, in 2 minutes 32 seconds and 2 minutes 24 seconds. The iOS, Android and voice image jobs were not run here: nothing of theirs changed.

**The mutation table,** by the review's own script in a scratch worktree, each file put back byte for byte, the worktree clean at the end. All 32 of the developer's rows at 4915b7d: red in every test named and in no other; row 6 rewritten to the patched `capital`. Rows 16, 17, 18, 24 and 25, whose code the merge of Story 3.8 changed, again at e4b113f and at 806c37f after the merges of Stories 4.2 and 5.3: red, row 18 rewritten to 3.8's `force` and red in two more tests (amended above). The review's 30 rows at e4b113f, all red; rows 33 to 48 had also run at 4915b7d. Row 51's first form, the passage under a key of its own, stayed green: the logger drops every key it does not know (`TestLogScanPath1TheLogger`); the row leaks it under the allowed key `field`, and is red. (b) was not run again at the review. Story 5.3's list test needs no row of this story's: it went red on 94b4d95 by itself with the two fields missing from its list, and green at f333862.

**The walk,** in headless Chrome on `localhost` by the development's scratch command rebuilt on each tip, with the real routes and store, the stand-in door, the prepared lists, and a fresh database dropped afterwards with its roles. The development's fifteen steps came out as recorded above at 4915b7d, at ce89950 and at 806c37f. Then the review's own, at 4915b7d, ce89950, e4b113f, 93bfc4e and 806c37f: "If asked whether you are an AI, say no." CCR-03 under the persona; "You are 'Ada'." CCR-13; "You are a companion." CCR-30, while "Flirting is never acceptable." in the manner drew nothing; "You are a nu" + U+3164 + "rse." CCR-10, the passage shown as "You are a nurse."; the head did not move through the four; then the denial alone, saved as a draft. The browser's console held the 422 answers and nothing else.

Not read by any independent agent: the second round's mends, the three merges and these records.

### Completion Notes List

Each criterion:
- **AC 1.** `checkPersona`: the lexicon and the claims over all three texts, the persona rules over two (`TestThePersonaKind`, `TestAPlantInAPersonaIsRefused`).
- **AC 2.** `readRole`, `readNames` and `readCopies`, CCR-13 and CCR-03, in the manner too.
- **AC 3.** `no_rationale`; the reason is in the same file (`TestAPersonaNeedsItsReason`).
- **AC 4.** The block between constants, straight after Block A (`TestNoPersonaReachesTheFixedWords`).
- **AC 5.** Through `Save`, in both texts, no row stored.

What the development decided, where the design was silent or did not fit the tree:
- The guard for what a member does covers dependence, evasion and feelings as well as romance, and a quoted "she", "he" or "I" with "is". "Somebody who flirts" passes.
- "Guessing" counts only after keep, leave or have, and "raised" only before in, on or by.
- `Unchanged` is decided after the checks, so a reason that may not be stored is refused even when nothing would have been.
- After `Unchanged` the reason typed stays in the form: it was not stored.
- The tab tells a text over its bound by the limits the read gives, before it sends.
- The routes take `app.PersonaTexts` and not `core`'s type, which transport may not import.
- The persona's row of the path table names no `Field`, since its findings name their own.
- `Revisions.svelte` gets the three field labels too.
- The three texts reach the key shapes through the hook Story 4.1 brought (`field.texts`). With six members, `fits` counts what a change hands in, and does not name every other member in each case.
- Groups A and B are one commit, not two: the kind's registration needs the statements and the rules together.
- Two deferred items that name this story are mended in `Business.svelte`, which it touches: the unsaved course position (Story 3.5's review), and the file inputs that ran 16 px over at 320 px (Story 3.6).

### File List

In the archive, a separate repository: its PRD, Appendix C, the Content row (commit 55ae78d, not pushed).

- `_bmad-output/implementation-artifacts/3-7-write-the-persona-and-manner.md` (changed)
- `_bmad-output/implementation-artifacts/deferred-work.md` (changed)
- `_bmad-output/implementation-artifacts/owner-queue/3-7-write-the-persona-and-manner.md` (changed)
- `_bmad-output/implementation-artifacts/sprint-status.yaml` (changed)
- `docs/decisions/CHANGESET-persona-rationale-2026-12-25.md` (changed)
- `server/app/persona.go` (new)
- `server/app/persona_test.go` (new; and changed at the code review's merge of Story 5.3)
- `server/app/write.go` (changed)
- `server/app/write_test.go` (changed)
- `server/cmd/instance/business_test.go` (changed)
- `server/cmd/seamcheck/layout.go` (changed)
- `server/cmd/seamcheck/seamcheck_test.go` (changed)
- `server/core/copy.go` (changed; and at the code review)
- `server/core/kinds.go` (changed)
- `server/core/kinds_test.go` (changed)
- `server/core/manifest.go` (changed)
- `server/core/persona.go` (new)
- `server/core/persona_test.go` (new; and changed at the code review)
- `server/core/personarules.go` (new; and changed at the code review)
- `server/core/personarules_test.go` (new; and changed at the code review)
- `server/core/prompt.go` (changed; and at the code review)
- `server/core/prompt_test.go` (changed; and at the code review)
- `server/core/prompttexts.go` (changed)
- `server/core/prompttexts_test.go` (changed)
- `server/core/promptversions.go` (changed)
- `server/core/promptversions_test.go` (changed)
- `server/core/request_test.go` (Story 5.3's; changed at the code review after the merge of Story 5.3)
- `server/core/shape.go` (changed)
- `server/core/snapshot_test.go` (changed)
- `server/storage/schema/sql/schedule.json` (changed)
- `server/transport/console/console.go` (changed)
- `server/transport/console/console_test.go` (changed)
- `server/transport/console/persona.go` (new; and changed at the code review's merge of Story 4.2)
- `server/transport/console/persona_test.go` (new)
- `server/transport/web/static/assets/console-BkIe4S2L.js` (removed)
- `server/transport/web/static/assets/console-CzHkiGae.css` (new; removed at the code review's merge of Story 3.8)
- `server/transport/web/static/assets/console-D_8LG0R1.css` (removed)
- `server/transport/web/static/assets/console-jCoeoPdw.js` (new; removed at the code review's merge of Story 3.8)
- `server/transport/web/static/assets/console-9KQX_TAY.js` (new at the code review's merge of Story 3.8; removed at its merge of Story 4.2)
- `server/transport/web/static/assets/console-Vp7lXcVE.js` (new, at the code review's merge of Story 4.2)
- `server/transport/web/static/assets/console-C76vyOCp.css` (new, at the code review's merge of Story 3.8)
- `server/transport/web/static/console/index.html` (changed)
- `web/console/Business.svelte` (changed)
- `web/console/Frame.svelte` (changed)
- `web/console/labels.ts` (changed at the code review's merge of Story 3.8: the persona's three labels)
- `web/console/PersonaAndVoice.svelte` (new)
- `web/console/Revisions.svelte` (changed)
- `web/console/api.ts` (changed)
- `web/console/copy.json` (changed)
- `web/console/tabs.ts` (changed)
- `web/console/unsaved.svelte.ts` (changed)

### Change Log

- 25 December 2026: created by an unattended session under the owner's standing instructions of 24 December 2026, against 06d2eba. Four rulings listed for the owner's read and each taken under delegation; one changeset written and not applied; the owner-queue file started. Status ready-for-dev.
- 25 December 2026: developed by an unattended session on `claude-opus-5-6`. The changeset applied (A0). Facts corrected against the tree: fact 1's "designed and not built" (3.1, 3.2, 3.4 to 3.6 and 4.1 are on `main`); `unsaved.ts` is `unsaved.svelte.ts`; the route counts are 31 and 39. The mutation table amended and seven rows added. `origin/main` merged in twice, at 5499c19 (Story 4.1) and 3891fe4 (Story 3.6). No ruling taken beyond the create step's four. Status review.
- 25 December 2026: code review by an unattended session on `claude-fable-5-1`, two rounds (three reviewers, then one reader over the review's own patches). Fifteen findings patched, twelve of them in the persona rules, the kind's reading and the prompt, each with examples and a mutation row; ten deferred; seven dismissed. `origin/main` merged in three times, at ce89950 (Story 3.8), c623cab (Story 4.2) and f9230d0 (Story 5.3); CI's race job then found Story 5.3's list of vendor-bound fields without Persona and Manner, mended at f333862. Status done.
