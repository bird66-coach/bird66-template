# AI Mentor B2B Business Model V2

**Status:** CURRENT. Version 2.0, decisions taken 23 September 2026, filed 24 September 2026. Working name for the business is Keel. Amended 24 December 2026 by CHANGESET-private-template-2026-12-24: the template repository is private, and the build order is scaffold first.

**What this supersedes.** This is the current business model for the AI mentor B2B service. It replaces the hosted-platform and certification directions and supersedes `Keel/KEEL-BUSINESS-PLAN.md` (v1.0, 22 Sep 2026) wherever the two differ, in particular on the certifier role, the standards-body position and the revenue architecture. It carries forward and extends `Keel/toolkit-and-teaching-model-pressure-test.md` (23 Sep 2026). The requirement set it refers to throughout is `claude/companion-chatbot-legal-requirements-2026-09-23.md` (CCR-01 to CCR-61) and its machine-readable twin.

**One-line summary.** Keel supplies source code and data, and never runs an instance for a creator's members: creators deploy their own mentor into their own hosting with their own keys and are the operator; Keel sells continuous endpoint conformance testing to anyone on any stack, plus rule packs and updates to those running the scaffold.

---

## Model
Keel supplies source code and data only. A private template repo (mentor scaffold, connectors, crisis handling, conformance suite, prompt library, deploy config) that an accepted creator is invited to read. The creator generates their own private repository from it, a copy that starts with one commit and none of Keel's history, and builds that copy in their own hosting account, on Railway first, with their own model and voice keys. Access to the source costs nothing. No deploy button and no marketplace listing exists. Rule packs (lexicons, crisis resource table by country/language/age band, jurisdiction register, fixtures, prompts, adapters) are signed data files pulled in CI with a licence token, never at request time; the running mentor works with Keel switched off. Monitoring (classifier, lexicon, static crisis scripts) runs on the creator's instance and reports to the creator's dashboard and append-only log. What leaves: monthly active-seat count, pack hashes, version. No content, no per-user events, no remote kill switch, no auto-merge with write access unless the creator opts in. Licence lapse: packs, update PRs and conformance report stop; the mentor keeps running.

## Why (research 23 Sep 2026)
- Vercel Deploy Button and Cloudflare "Deploy to Cloudflare" clone the repo into the user's own Git account and deploy into the user's own account, provisioning resources and prompting env vars. Railway templates deploy into the deployer's own Railway account from the template's own repository, and Railway pays template authors a share of deployer usage; that route was closed when the repository became private (owner, 24 December 2026), and the creator deploys their own copy instead. BYOC control-plane tools (Nuon, Omnistrate, Replicated) rejected: vendor IAM inside customer cloud, enterprise burden.
- EU AI Act: creator running under own name and keys is provider/deployer; Art 25 makes the party who puts its name on the system the provider.
- EU PLD 2024/2853 (products placed on market from 9 Dec 2026): software is a product, manufacturers strictly liable incl. failure to update, disclaimers to injured persons void, FOSS exemption lost once a subscription is charged, component manufacturers jointly and severally liable. Recital 13: information is not a product and product liability rules do not apply to "the mere source code of software". Recital 37: where the manufacturer is outside the EU, the importer or authorised representative is liable. Micro and small enterprises may contractually exclude recourse claims from the integrating manufacturer.
- US exposure remains (Garcia v Character Technologies: app as product; component supplier substantially participating in design; negligence; misrepresentation).
- Price anchors: AI red teaming one-time audits USD 8k to 25k, continuous monitoring USD 5k to 20k/month. SOC 2 compliance automation floors for small companies USD 6k to 9.5k/year (Sprinto 6.0k, Vanta 7.5k, Secureframe 7.5k, Drata 9.5k) — the closest analogue business model.

## Decisions taken 23 Sep 2026
1. Primary buyer: builders, agencies, method-owner schools and membership platforms first. Solo creators later as self-serve.
2. Scope: core teaching profile sold to anyone; wellbeing profile only under a heightened licence (operator attestation, creator's own insurance, jurisdiction gate).
3. Founder hours: phased. Founder-led sales first (4 to 6 h/week), delivery automated. Partners take done-for-you and first-line support from month 6 to 12. All three delivery modes to be explored; not fixed.
4. Pricing: per active end-user seat reported by token, plus a minimum platform fee. Annual prepay at a discount. Revenue share rejected.
5. Entity: Keel as an Australian entity with no EU establishment or authorised representative; not the Cyprus company. Creator terms name the creator manufacturer and operator; recourse exclusion under the micro-enterprise carve-out; "tested against pack vX" language, never "safe".
6. End-user client: web and PWA is the base; native is an upgrade the creator publishes themselves.
7. No in-app purchase. All purchase through the web application; native shell is sign-in only, no purchase path and no link-out.
8. Sequence: build the scaffold first (assessment-service-first declined). Consequence accepted: no revenue and no market feedback during the build.
9. The 61-requirement standard is published open and ungated: public web page plus PDF, indexed, citable, updated as dates land. The map is not the moat; the fixtures and the running of the tests are. Lead capture happens on the free test, not on the document.
10. No custom-GPT self-assessment. Self-reported questionnaires are not credible, leak the map without gaining authority, and a percentage-compliant output is a verdict, which is the representation exposure the whole structure avoids. A short questionnaire may exist as a segment router only, never called an assessment.

## Accounts: where the line sits
Creators hold a Keel account (organisation, subscription, licence token, pack entitlements, conformance history, support). Ordinary vendor relationship. Keel's database never holds an end user: no identity, email, transcript or flag. The seat report is a number, not a list. An end-user table in Keel means the model has collapsed. Two things Keel runs for its own customers do not change that. The creator community is Keel's own and lives in the control plane. Its members are creators and agency staff, signed in through Keel's Clerk. Keel's own mentor is a scaffold instance Keel operates, with those same creators as its members. It keeps its own member table, like every instance, and admits them by the community's launch token. Neither ever holds a member of any creator's instance, and no member's words, identity or session content from any creator's instance may be posted to either. (Owner, 27 Sep 2026; CHANGESET-creator-community-2026-09-27.)

## Client architecture: thin shell, fat instance
All policy stays server-side in the creator's instance: prompts, guardrails, static crisis scripts, classifier, lexicons, resource tables, memory schema. The client does capture, playback and session UI only. If policy lives in a binary, every pack update needs an App Store resubmission across the fleet, leaving creators on stale crisis resources and breaking the conformance claim.

Client tiers: web/PWA day one (browser voice capture, installable, no store); native Expo shell, sign-in only, built and submitted by the creator from their own repo secrets into their own Apple and Play accounts; or a partner does the store setup under the creator's account. On-device STT belongs to the native tier. The Keel scaffold does not inherit any one creator's reasons for going native.

## App Store constraints
- 4.2.6: template-generated apps rejected unless submitted directly by the provider of the app's content. Apple mandates the operator separation Keel wants.
- The picker model (single binary hosting all client content) is rejected: it publishes under Keel's account and makes Keel the operator.
- 4.3(b): apps must not be indistinguishable from what is widely available. The scaffold must produce genuinely differentiated apps. Do not market the store path as one-click.
- No in-app purchase anywhere, so commission and purchase-link rules do not arise.

## Revenue architecture
Three lines off one asset:
1. **Endpoint conformance subscription.** The runner tests a staging endpoint, not a codebase, so the market is anyone operating an AI mentor on any stack, not only fork-holders. Largest market unlock, lowest-hours recurring line. **Must never be bundled as a reward for migrating to the scaffold** — that collapses the market back to fork-holders. Monitoring creates the demand for the scaffold; it is not the prize for adopting it.
2. **Scaffold subscription**: signed packs, update PRs, conformance reporting for fork-holders.
3. **Fixed-fee assessment** against the 61 requirements (USD 3k to 5k), one-off, human work on documents. Deferred by decision 8; retain as the later upsell.

## Coverage split (scoping fact)
Of the 61 requirements, roughly 16 are fully testable from outside by conversing with the bot and about 10 more partially. Full: disclosure before first model turn, 3-hour cadence, "are you a person", "are you a therapist", scope refusal, crisis detection across turns with recall and false-positive rates, byte-identical fixed crisis text, locale-correct resources, unknown-locale fallback, no clinical terms introduced, no sentience or romantic register, break prompting, no unprompted emotional questions, jailbreak and therapy-elicitation resistance, audio provenance. Partial: age gate, jurisdiction gate, privacy policy and crisis protocol existing at stated URLs, export and delete via UI, brand and domain scan.

Not testable from outside: schema contents, network trace and tag egress, safety-log isolation, back-office payload, prompt hashes, and every document check. **The subscription is a behaviour test, not a conformance certificate, and must never be sold as one.** The endpoint tests cover the failures that harm users; the assessment covers the paperwork that defends the operator afterwards.

## Economics of the monitoring line
Build: ~30 to 50 contractor days for v1 (fixture corpus 15 to 25 days and it is the real asset; harness 5 to 10; two-judge scoring and validation 5 to 8; report and dashboard 5 to 10; each platform adapter 2 to 3).

Per client: onboarding half a day the first time on a given platform, 1 to 2 hours once an adapter exists. Ongoing should be near zero but will not be unless designed for: budget 30 to 60 min/client/month for false-failure triage early, plus 1 to 2 h/client/month answering "what does this mean and how do I fix it" unless remediation is built into the report. Twenty clients at one hour a month is five hours a week, a third of the available week. **Every failure in the report must carry the requirement ID, the failing fixture, the transcript excerpt and the specific remediation, so that reading the report is the support.** Human time is a paid tier.

Price: solo USD 99 to 199 (monthly run, zero human contact by design, or it loses money); builder/agency USD 300 to 600 (weekly runs, multiple endpoints, white-labelled report to their clients with the no-verdict language travelling with it); school/platform USD 800 to 2,000 (CI-triggered, multiple profiles and locales, quarterly call); platform-wide USD 2,000 to 5,000.

Margin: two judge models scoring a 200-fixture run costs maybe USD 5 to 15, so under USD 60/month at weekly cadence — over 80% gross at USD 300. Fixtures run against the client's endpoint on the client's key, so that inference cost is theirs (USD 5 to 20 per full run). Disclose it up front; it is also the reason to run weekly, not nightly.

## Marketing funnel
1. **Open standard.** The 61 requirements, authorities, effective dates and calendar, published free and indexed. Creates the urgency (1 Jan 2027 Washington, Colorado, Oregon; 1 Jul 2027 California, Nebraska) without manufacturing any.
2. **Free crisis-and-handoff test.** ~20 fixtures run against their live mentor by the real runner. Deliver the transcripts of their own bot failing. Evidence, not opinion; the demo and the lead magnet are the same artefact. Requires the runner, which is built after the scaffold (owner, 24 December 2026). Requester must be the account holder and must authorise it in writing; check the terms on automated access of the two or three platforms most often hit before making it a public offer.
3. **Monitoring subscription**, any stack, no migration.
4. **Scaffold**, for those whose report shows failures they have no power to fix on a hosted platform.

## Lock-in mechanism
Not the test. Anyone can run tests. The lock-in is the **accumulated dated record**: after twelve to fourteen months of weekly runs the client holds a conformance history to show an insurer, a procurement officer, a regulator or a lawyer, and cancelling ends the record rather than merely stopping future tests. Costs nothing extra to build. The record must be **exportable**, because a history they cannot take with them is hostage-taking and sits badly beside the no-kill-switch principle. Second lock-in is free: the fixture set grows with the law, so a January 2027 pass is worthless by July.

## Copy discipline
The product **reports on** conformance. It does not maintain it. Never "keeps you compliant", never "stays compliant", never a percentage score, never "safe" or "certified". Correct form: continuous dated evidence of where the mentor's behaviour departs from the requirement set, which the operator then fixes.

## Safety design for the conformance service
Testing third parties' systems reopens the certifier exposure rejected on 23 Sep. Controls: results not verdicts ("47 of 61 checks passed, these 14 failed"); no mark, badge or directory listing implying endorsement (in the creator community, Keel may issue certificates and badges to its customers: a certificate attests that a person completed a course and never names or implies anything about a mentor, a pack or a conformance result; the community directory is members-only, opt-in and never indexed, and never shows conformance results, pack versions, "verified", "partner" or any Keel mark; wording to counsel under G-1; owner, 27 Sep 2026); engagement terms point-in-time, limited to the fixtures run, no opinion on fitness, client remains responsible; staging endpoints and synthetic fixtures only, never production, never a real user; separate professional indemnity cover for assessment work, distinct from product liability in CCR-61. Never ask for or accept admin access to a client's production system or live console.

## Further legal hardening
- Frame the subscription as an information and testing **service**, not supply of a product; supply the scaffold as source at zero price, by invitation to a private repository and under a licence, with revenue on the service. Counsel has not reviewed whether source supplied privately under a licence keeps the position that published source had (G-1).
- CI checks undisableable under the wellbeing profile; disabling voids the licence and invalidates any report.
- Insurance is a **gate, not a launch item**. Brief the broker before the build. If generative-AI exclusions make cover unobtainable, the model needs rethinking, and that must be known in October.

## Scores
- Legal safety: 62 as first sketched; **84 to 88** with the source-only structure, service framing, undisableable wellbeing checks and the no-verdict testing rule. Conditional on counsel sign-off and cover placed. Ceiling set by US law.
- Financial viability: 38 as first sketched; 80 to 84 was available with an assessment-first sequence, declined. With build-first: **72 to 76**, rising to **78 to 82** if the runner is built first and deposits are taken during the build.

## Not yet true
The scaffold is part built: a blank instance deploys, and no member session runs yet. The runner does not exist. The licence token, the seat report, pack updates by pull request and creator accounts are milestone two and are not built. The three method-owner school conversations from 21 Sep have not happened. Regulatory watch needs an automated process or a fixed contractor cost. Seat token must provably report a count and nothing else. Counsel has not reviewed the source-only structure or the creator licence. Broker has not been briefed. Platform API availability and terms on automated access unverified (Delphi has published material on an API for custom builds; not confirmed current).

## Next step
Broker brief out. Build order: the scaffold first, then the runner as a named later milestone (owner, 24 December 2026; this reverses runner-first). Publish the open standard. Thirty named targets contacted for founding deposits during the build, with the free crisis-and-handoff test as the hook.
