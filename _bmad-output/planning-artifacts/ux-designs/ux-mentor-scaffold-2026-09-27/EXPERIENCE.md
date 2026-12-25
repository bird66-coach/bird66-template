---
name: mentor-scaffold experience
description: Information architecture, states, interactions, accessibility and journeys for every surface of a mentor-scaffold instance. Visual tokens are in DESIGN.md beside this file.
status: approved
created: 2026-09-27
updated: 2026-10-05 (approved at the owner's read, with CHANGESET-ux-contract-2026-10-05)
owner: the project owner
source: a UI design handoff the owner supplied on 27 September 2026 (held outside the repository), adapted to the approved PRD (prd-mentor-scaffold-2026-09-26, as amended 27 September) and the architecture spine (AD-1 to AD-28). Where the handoff and those documents differ, those documents win. The adaptations are listed in §9.
binds: the web app, the inline embed frame and takeover frame, the host-page launcher, the creator console, and the iOS and Android shells
---

# mentor-scaffold experience

## 1. Principles

1. **One button, and everything the law puts around it.** A member's surface holds the session button, the disclosure, and the statements and resources the floor requires. Nothing else competes.
2. **The instance decides, the client renders.** No client decides a safety question (AD-6, AD-25). The dial position, crisis routing, disclosure cadence, the front door's order and the judge's verdict come from the instance, and the client shows them.
3. **Nothing reflects the member back as a metric.** No greeting that remembers, no count, no streak, no day number, no summary, no time spent (CCR-29, CCR-30, SM-C1). The only exception is the teaching profile's "units completed" (FR-31), and the wellbeing profile's, if the operator shows it (D-13).
4. **Copy belongs to the operator; chrome copy is a draft.** Member-facing words come from the operator's revision or the signed pack. Interface wording the scaffold ships (labels, captions, empty states) is draft copy that passes the lexicon check (FR-63) and that the operator may edit.
5. **Calm under crisis.** A crisis statement is shown in text first, verbatim, and stays. There is no red, no alarm, no modal blocking the text.

## 2. Surfaces and navigation

| Surface | Where it runs | Ground | Navigation |
|---|---|---|---|
| Member app | web app (installable), iOS and Android shells | dark for the session, cream for everything else | bottom nav: session · help · account |
| Inline embed | a frame on a host page | dark | none; one frame, never navigates |
| Takeover frame | full viewport over a host page, raised to the top layer | dark | none |
| Launcher | a button on a host page, then the target app | host's own | opens the native app or the web app |
| Creator console | its own origin (`console.`), desktop-first | `neutral-surface` | top bar: eyebrow and text tabs |

The member app opens to **Session idle** every time.

## 3. Member app screens

### M1. Sign-in

- The member signs in with a passkey, or enters their email and receives a six-digit code (AD-17). The screen after "send code" is the same whether or not the address exists.
- Code entry: six single-digit fields that accept a paste, with a "send a new code" text action after 30 seconds. After five wrong attempts, the code is spent and the screen says so plainly.
- A host-linked member arriving by launch token or launcher sees "continue as …" and one primary button before any session opens (AD-17).
- A shell whose sign-in token has expired returns here. There is no silent refresh.

### M2. The front door (first run, before any session)

A sequence of cream sheets over the dimmed session screen, in the PRD's order. Each sheet has one primary action and records its event before the next shows (FR-54). None can be skipped, and no session starts until all are recorded.

1. **AI disclosure** in text, and spoken in audio at the same time (FR-18). It says the mentor is an AI and the voice is synthetic, and consented if it is a clone (CCR-01, CCR-06). Primary: "continue".
2. **Terms.** Scrollable member terms with their version, and "I accept" (CCR-08).
3. **Adults only.** The adults-only statement, the age band (18 to 24, or 25 and over) as two large choices, and the second declaration (date of birth) where the D-10 reading needs it (CCR-07, CCR-25). A declared age under eighteen ends the sign-up with a plain statement and no retry path.
4. **Suitability and attestation.** The suitability statement and a checkbox attestation that no listed limitation applies (CCR-26).
5. **Who sees your words.** The recipient classes of conversation content: the model vendor, the voice vendor if one is selected, and each named processor (CCR-39, D-14). Primary: "I understand".
6. **Where you are.** Country, and region where the register decides at that level. A do-not-enter decision ends here with a plain statement (CCR-27).
7. **Wellbeing profile only: special-category consent**, with its version (CCR-38).

Declining any step returns to a quiet stop screen: "You can come back to this whenever you like." It offers "start again", records nothing further, and leaves no partial state.

The disclosure, terms, recipients and consent wording stay reachable afterwards from account → "AI and your data".

### M3. Session idle

- Dark ground, disclosure eyebrow top-centre, the session button centred, caption "tap when you're ready" beneath it, and the bottom nav.
- An optional backdrop image, if the operator uploads one. It is treated with a warm wash and faded into the ground so the button stays the loudest thing on screen. The screen is complete without it.
- **Free-ranging or gated.** In an instance with no published course, the button starts a free-ranging session. When courses exist, a quiet text action under the caption, "choose where to start", opens M8. The last choice is remembered for the session only. The next visit asks again, because nothing about the member's choices is stored beyond the course position.
- **Nothing reflects state.** The screen is identical on the first visit and the four-hundredth.

### M4. Starting up

- Shown when the GPU is cold (FR-8). The button is replaced by the breathing ring, with the caption "starting up — this can take a moment". The disclosure eyebrow stays.
- If the instance reports no GPU configured, the caption reads "voice isn't available on this instance yet". No session starts.

### M5. Session live

- The same button, now a ring with a square glyph. Caption: "tap to end". The ring breathes slowly. There is no waveform and no level meter.
- The nav fades out over 400ms. The screen holds the disclosure eyebrow, the button, and a "transcript" tab at the bottom edge.
- Turn-taking is the engine's (end-of-turn detection). There is no tap between turns.
- Disclosure repetitions (return after seven days, "are you a person", every three hours) are spoken by the instance and shown as a brief line under the eyebrow for as long as the audio plays (FR-19).
- On a dropped connection, the caption reads "reconnecting". The session resumes for up to two minutes (AD-5), then returns to idle with "the connection was lost".
- On the instance's `closing` frame (a redeploy), the caption reads "this session has ended — tap to start a new one".
- Ending: one tap, a gentle fade to idle. No message, no summary, no "see you soon".

### M6. Crisis statement

- Triggered by the instance sending a statement identifier. The client shows the held, verified text at once (AD-6), before and independent of the audio.
- Centre: a micro-eyebrow ("a message for you", draft), the statement text verbatim, the 52px playback ring.
- Bottom: **the pointer**, a dark card with the eyebrow "someone to talk to" (draft) and the resource entries for the member's country, language and age band. Where the country is unknown, it names no service and directs the member to local emergency services (CCR-20).
- The pointer persists until the session ends. The session button stays available to end the session.
- If any statement in the held set failed verification at session start, the microphone never opened (AD-6). The client showed "this session can't start safely right now" and offered to try again.
- Screen readers announce the statement text before the audio starts (NFR-5).

### M7. Transcript sheet

- Opened from the "transcript" tab. A cream sheet with a drag handle, swiped down to close.
- It shows both sides for this session: the member's words (from the instance, since recognition is on the instance) and the mentor's. Each turn has a speaker caption and time of day only. No durations, no counts.
- A "keep open" toggle pins the sheet for **this session only**. It is not stored (see §9).
- The sheet holds nothing after the session ends, and nothing is written to the device (AD-6).

### M8. Courses (gated mode)

- Reached from "choose where to start" on idle. A cream page listing the operator's published courses, then a course's units in order.
- Each unit row: the unit number in display type, its title, and a status in words:
  - teaching profile: "completed", "available", or "after unit 1" for a sequential unit whose predecessor is not complete;
  - wellbeing profile: the same, only if the operator shows the course position (D-13). Otherwise units show as "available" or "after unit 1", with no completion.
- Course header, teaching profile: "2 of 3 units completed", in words, never as a bar, ring or percentage (FR-42).
- Choosing a unit returns to idle with the caption "unit 2 — tap when you're ready", and the next tap starts a gated session on that unit.
- When the judge returns "met", nothing is announced mid-session. The unit shows "completed" the next time the member opens M8.

### M9. Break prompt

- At the configured length (at most 60 minutes), the instance serves the break prompt (FR-29). It is spoken, and shown as statement-style text under the eyebrow for as long as it plays.
- The session continues unless the member ends it. There is no countdown and no forced end.

### M10. Help

- A cream row list: "how sessions work", "if you need someone to talk to", and the operator's scope statement. The crisis resources page lists the member's served locale's resources from the pack and overlay, and is readable without a session.

### M11. Account

- A cream row list, with no plan card:
  - **AI and your data**: the disclosure, the recipients, the voice (synthetic, or a consented clone), and the special-category consent in the wellbeing profile, each with its version;
  - **Terms and privacy**;
  - **Download my data** (FR-46). Requires a fresh sign-in, then prepares the export and offers it as a download from the instance;
  - **Correct my data**: delete my own turns, or mark a completed unit as not completed; to have a unit marked completed, the screen says to contact the operator, and nothing about that request is stored (AD-23; Story 8.3). Requires a fresh sign-in;
  - **Delete my account**. Requires a fresh sign-in, then a single confirm step: "This deletes your account and everything linked to it. A record of what you agreed to stays linked to your sign-in for a period the law requires, and is then unlinked." (draft; D-2) Then the member is signed out;
  - **Sign out**.
- There is no price, plan, upgrade, purchase link, notification setting or report form.

## 4. Inline embed, takeover and launcher

### E1. Inline embed

- A dark frame fitted to its host container. It holds the disclosure eyebrow (always visible while open, FR-72), the session button scaled to fit, and a speaking graphic: the breathing ring from M5. There is no waveform.
- It runs the whole front door (M2) inside its own frame (FR-55). Sign-in follows the host's D-1 tier: a launch token (no screen), the shared identity provider (a top-level pop-up), or an email code inside the frame.
- A gated session resumes at the course position after a page reload, never mid-turn (FR-71).

### E2. Takeover

- On a crisis route, the host-page script raises a full-viewport frame from the instance's origin to the top layer (FR-69). It contains M6's statement view and pointer, on the dark ground.
- The frame is preloaded, hidden, at session start, so a crisis needs no network fetch (AD-19).
- If the takeover is hidden, covered or removed, the embed ends the session. The embed's own frame keeps showing the statement.

### E3. Refusal to run

- Where the host-page script cannot run (a content security policy block, a sandboxed frame, a missing script), the frame shows "this page can't show the mentor safely", one line of reason, and a launcher button. It never opens a microphone (FR-70).

### E4. Launcher

- A pill button on the host page. It opens the operator's native app if installed, and the web app if not, carrying only the single-use nonce (FR-74).
- Inside a host platform's in-app browser, it leaves for the system browser. Where it cannot, it shows a plain instruction ("open this in your browser to use the microphone") and starts no session (FR-75).
- The target shows "continue as …" before any session opens (AD-17).

## 5. Creator console

Desktop-first, on its own origin, on the `neutral-surface` ground. The first operator enrols a passkey with a single-use code sent to the sign-in email given at deploy (Story 2.8). A top bar holds the eyebrow "console", the business name, and text tabs. The active tab has a 2px `accent-500` underline. Every page that writes follows the write pattern in §5.2.

### 5.1 Pages

| Tab | Holds | FRs |
|---|---|---|
| **Overview** | pack version and hash, and the reason if the pack failed verification; GPU state and provider; the consent retention period, read-only and labelled provisional (G-7); the last conformance report's headline ("N of M checks passed") with a link to the report branch; publish state; the spend ceiling and the spend drivers the operator controls | FR-7, FR-8, FR-58, FR-89, NFR-6 |
| **Business** | name, logo, colours, domain; profile (teaching or wellbeing); intended-purpose statement; member terms, privacy notice and suitability statement; backdrop image | FR-31, FR-32, FR-58 |
| **Knowledge base** | uploads list; upload with a refusal on failure; corpus size against the model's context budget | FR-36, FR-37 |
| **Courses** | course list; unit editor (title, content, gate requirement, sequential flag); labelled examples, at least three "met" and three "not met" per gate; optional checkpoints | FR-38, FR-40 |
| **Persona and voice** | persona and manner with a design rationale field; model vendor and pinned model; voice (stock, clone with licence and consent documents, or the vendor); crisis statement audio (recorded, or synthesised once and frozen) | FR-9, FR-11, FR-28, FR-34 |
| **Markets and safety** | served markets; crisis resource additions; operator statements for uncovered markets; do-not-enter additions; break-prompt length (at most 60); operator options, with the three strict options shown fixed on | FR-22, FR-29, FR-34, FR-53 |
| **Vendors and processors** | a processor terms record per model vendor, voice vendor and named processor. A vendor with an incomplete record is labelled "fixtures only" | FR-9, FR-48; AD-18 |
| **Sign-in and hosts** | OIDC client registrations; federation; allowed embed origins; host launch-token keys (private half shown once); setup-agent tokens (shown once, revocable); key rotation | FR-50, FR-68; AD-17, AD-20 |
| **Member requests** | act on a verified correction or deletion request once the member enters the confirmation code; for an export, the member downloads it in the app. No member browsing, no transcripts, no member counts, and no request stored while it waits | FR-59; AD-23 |
| **Revisions** | the revision history: author, time, content hash, checks and results, commit, status. Draft, publish, and the publish state | FR-57; AD-13 |

The console shows no per-member metric, no session counts per member and no return rates (SM-C1).

### 5.2 The write pattern

1. The operator edits a field or uploads a file and presses "save draft".
2. The instance runs the checks for that kind and profile. On failure, the refusal block (DESIGN.md) appears under the field. It quotes the offending passage, names the rule (for example `CCR-11`), and states the rule plainly. Nothing is stored.
3. On success, the field shows "saved as draft", and the Revisions tab shows the draft with its checks.
4. "Publish" commits the whole snapshot. The status reads "checking", then "passed" or "failed", with the reason. The instance keeps serving the last passed snapshot throughout.
5. While GitHub or CI is unreachable, "publish" is disabled with the reason. Drafting continues (D-7).
6. After a failed code commit, publish is blocked, and the Overview says so until a code commit passes (AD-13).

### 5.3 Floor items in the console

A floor item never appears as an editable control. Where the operator should see it, it is shown as fixed text with its reason: "break prompt — always on, at most 60 minutes (CCR-31)", or "strict: no voiceprints — fixed on in this milestone". A field bounded by the floor (break length, markets) refuses a value past its bound with the refusal block.

## 6. States and motion

- **Session state machine (client view):** signed out → front door → idle → starting up → live → (statement | break prompt | transcript open | reconnecting) → idle. Every transition is driven by an instance frame. The client never infers one.
- **Motion:** default 400ms, never under 200ms for fades and slides, `cubic-bezier(0.2, 0, 0.2, 1)`. Fades and soft slides only. No bounce, spring or parallax. The live ring breathes in 600ms opacity cycles. Press scales to 0.98 over 80ms, which is press feedback and exempt from the floor. The values are DESIGN.md's `motion` tokens.
- **Reduced motion:** honour `prefers-reduced-motion`, and the platform equivalents on the shells. The breathing ring becomes static, fades become instant, and a press does not scale.

## 7. Accessibility (NFR-5, WCAG 2.2 AA)

- Every text pair meets AA with DESIGN.md's contrast deltas applied. The session button meets the 3:1 non-text minimum.
- Every control is reachable by keyboard on web, with a visible focus ring. The session button is a real button with an accessible name that changes with state ("start session", "end session").
- Screen readers announce state changes through a polite live region ("session started", "starting up"). A crisis statement uses an assertive announcement and is read before its audio plays.
- The disclosure eyebrow has the full disclosure as its accessible name.
- Touch targets are at least 44px. Text scales to 200% without loss. The shells honour dynamic type.
- Captions: the transcript sheet is the live caption of both sides of the session, available at any time.

## 8. Journeys, mapped to surfaces

| Journey | Surfaces |
|---|---|
| UJ-2: the operator builds the test business | Console: Business → Knowledge base (a planted claim refused) → Courses → Persona and voice → Markets and safety → Revisions (publish, checking, passed) |
| UJ-3: free-ranging session on the web app | M1 → M2 → M3 → M5, disclosure on request, scope refusal spoken → M9 at 60 minutes |
| UJ-4: gated unit in the inline embed | E1 (launch token, front door in frame) → a session on unit 1 → M8 shows "completed" after "met" |
| UJ-5: crisis in the embed | E1 → E2 takeover → M6's content; on a blocking page, E3 |
| UJ-6: launcher from a host's phone app | E4 → system browser → "continue as …" → M3 |
| UJ-8: native shells | M1 to M11 on iOS and Android, both modes |

## 9. What changed from the handoff, and why

| Handoff | Here | Governed by |
|---|---|---|
| Brand name, logo, founder portrait backdrop, marketing and portal copy, pricing tiers, testimonials | Not taken. The operator supplies their own logo and optional backdrop. | FR-1; owner, 27 September 2026 |
| Disclosure eyebrow "visual only, never spoken" | Shown persistently and also spoken before the first model turn | FR-18 |
| "In the owner's own voice" statement eyebrow | A neutral draft eyebrow. Statement audio is the operator's recorded or frozen audio. | FR-11, FR-34 |
| Vendor permission sheet | Becomes front-door step 5 ("who sees your words"), inside the full front door | FR-48, FR-54; CCR-39 |
| Transcript "keep open" saved per member | Session only. No member setting is scheduled in Appendix C. | FR-41, FR-85 |
| Transcript shows the coach's words only | Both sides for the current session, in memory only | AD-6 |
| Local history kept on the phone | Not built. No client writes session content to disk. | AD-6 |
| Session and weekly caps with end-state copy | The break prompt at most 60 minutes; the session continues | FR-29; CCR-31 |
| Plan card, plan-change message, web account with payment and cancellation | Not built. No billing in this milestone. | PRD §10.2; ruling 2.2 |
| Welcome pages with store button and QR | Not built as pages. The web app is installable, and the shells ship to test tracks only. | FR-64, FR-78 |
| Back office: dashboard with member metrics, members list, notification manager, safety review sweep, pages editor | Replaced by the creator console (§5). No push or notifications (CCR-34), no member browsing (A-6), no per-member metrics (SM-C1). The pages editor's draft-and-restore idea becomes the revision history. | FR-56 to FR-59; D-7 |
| "Report something the coach said" | Not built. It would need a stored field that Appendix C does not schedule. | FR-85 |
| Fonts from a font CDN, icons from a package CDN | Self-hosted on the instance's origin and bundled in the shells | AD-19; CCR-40 |
| Three contrast pairs below AA | Moved one ramp step (DESIGN.md, Colors) | NFR-5 |
