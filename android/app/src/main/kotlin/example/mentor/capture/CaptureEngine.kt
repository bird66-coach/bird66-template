package example.mentor.capture

import kotlin.time.Duration

/**
 * Capture: **one isolated module**, so that the mode never becomes an architecture.
 * This story's AC #2 is the per-platform assertion of
 * that rule, and TK-E2 checks it mechanically in CI.
 *
 * This file imports nothing — not Android, not Compose, not the recogniser. The audio and
 * the recogniser sit behind [SpeechSource]; the two timers sit behind [CaptureScheduler].
 * That is what lets the timer semantics be tested exactly rather than
 * approximately, and it is why the engine can be reasoned about without a microphone in
 * the room.
 *
 * ## What this builds, and what it is shaped for
 *
 * **Open-mic only** (TK-C1). Two later attachments must arrive without restructuring, and
 * the seams for both are here now:
 *
 *  - **push-to-talk**, a later account setting (4.3). [Mode] is the value it arrives as.
 *    Neither its UI nor its behaviour is built.
 *  - **close-and-hold** — 1.4's dial positions 2 and 3 close capture and nothing listens
 *    until the member taps. That is [hold], and it is on the surface now because TK-C1
 *    asks for it. The dial that will call it is not built. **The session is not terminated; only the listening is.**
 */
class CaptureEngine(
    private val source: SpeechSource,
    private val scheduler: CaptureScheduler,
    private val clock: CaptureClock,
    private val timing: CaptureTiming = CaptureTiming.standard,
    private val mode: Mode = Mode.OPEN_MIC,
) {

    /** Where capture is. The names are the member's reality, not implementation states. */
    enum class State {
        /** No session. Nothing is listening. */
        IDLE,

        /** Capture is open and the member may speak. */
        LISTENING,

        /**
         * Capture has closed — by silence — and the grace window is running.
         *
         * **The microphone is still live during grace**, because the design requires
         * that speaking again cancels the send and resumes the turn, and a source torn
         * down could not hear them do it. What closed is the turn's capture, not the audio
         * path.
         */
        GRACE,

        /**
         * The turn has gone and the coach is answering. Capture is closed and the source
         * is stopped.
         *
         * Capture reopens for the next turn *after* playback — so it is
         * closed during it. Nothing said over the coach is captured, which follows from
         * barge-in having been deliberately given up with the orchestration framework.
         * TK-F1 watches whether real sessions demand it; nothing here
         * anticipates it.
         *
         * The source is stopped rather than merely ignored, so the recogniser is never fed
         * the coach's own voice. Ignoring events would mean transcribing speech and then
         * discarding it, and a discard is one bug away from a coach turn appearing in the
         * log as something the member said.
         */
        REPLYING,

        /**
         * Capture is closed and **nothing is listening until the member taps**.
         *
         * The source is stopped, both timers are cancelled, and no timer
         * will reopen it. 1.4's dial positions 2 and 3 land here.
         */
        HELD,

        /**
         * Capture is closed and the source is stopped for a SCRIPTED silence, and ONE
         * timer reopens it (story 1.10: "the coach speaks the line,
         * capture closes for the scripted duration, then reopens with a soft tone"). The
         * tone left at Story 1.4: capture now reopens without one.
         *
         * The only state in this engine a timer reopens, and deliberately its own state:
         * not [HELD] — whose state is defined by NO timer ever reopening it,
         * and the two must never share reopen logic — and not [REPLYING], which the turn
         * loop reopens the moment the last frame has played. The duration is the script's
         * own, from the wire, per script; [CaptureTiming] carries no value for it.
         *
         * Entered from [REPLYING] only, once the practice line has finished playing. Left
         * by the timer ([onPracticeHoldEnded], then the host's [start]), by
         * [cancelPractice] on the member's tap, by [hold] if a hold ever arrives
         * mid-practice (it wins), or by [stop].
         */
        PRACTISING,
    }

    /**
     * The capture mode of a turn. Open-mic is the only one that exists (TK-C1); the value
     * travels with the turn to the server, which records it on the turn log.
     *
     * **[wire] is the word the database accepts, and it is not the same as the case name.**
     * This is the exact defect that cost story 1.2 days of 500s: the iOS client sent
     * `open-mic` while the turn log's CHECK constraint accepts `open_mic`, so every device
     * turn failed its INSERT and the client's own test asserted the client's own spelling.
     * The vocabulary belongs to the database, so it is spelled here as the database spells
     * it, and `server/storage/client_wire_vocabulary_test.go` reads this file and fails if
     * it ever sends a word the constraint rejects.
     */
    enum class Mode(val wire: String) {
        OPEN_MIC("open_mic"),
        // Push-to-talk attaches here as a second case when 4.3 builds the setting. It is
        // not declared now: a case nothing can produce is a capability that exists, and
        // the principle is that a disabled capability is a capability.
    }

    var state: State = State.IDLE
        private set

    /**
     * Called with a completed turn, once the grace window has run out without the member
     * speaking again. The send itself is not this module's business — the client transport
     * is TK-D — so the engine hands the turn over and forgets it.
     */
    var onTurn: ((CapturedTurn) -> Unit)? = null

    /** Called whenever [state] changes, for the surface that draws it. */
    var onStateChange: ((State) -> Unit)? = null

    /**
     * Called when the practice hold's timer runs out (story 1.10). The engine stays in
     * [State.PRACTISING] — the source is still stopped — and the host then calls [start].
     */
    var onPracticeHoldEnded: (() -> Unit)? = null

    private var silenceTimer: CaptureTimerToken? = null
    private var graceTimer: CaptureTimerToken? = null

    /** The practice hold (story 1.10). The third timer this engine owns, and the only one that reopens capture. */
    private var practiceTimer: CaptureTimerToken? = null

    /**
     * The turn being built. Runs accumulate across a grace window the member interrupted,
     * which is what "resumes the turn" means here: one turn, continued, not
     * two turns stitched together afterwards.
     */
    private val runs = mutableListOf<TranscriptRun>()
    private var captureBeganAt: Long? = null

    /**
     * How long capture had been open when it last closed, in milliseconds.
     *
     * **Stamped at capture close, not at send**, and the difference is the whole point. The
     * turn is sent a grace window later, so computing it there charges the turn for both
     * timers — on iOS a two-second utterance reached the turn log as ~12,000ms, of which
     * ten seconds was the system waiting. It is an acceptance-criterion field and AR-2's
     * per-session talk-time ratio is built on it later, so a number that is mostly timers
     * would poison that quietly and long after anyone remembered why.
     *
     * Timer 1's silence **counts**: the microphone is open throughout it and the member may
     * still speak. Timer 2's grace does not, because capture has closed.
     *
     * *Carried forward for AR-2:* this is how long capture was **open**, not how long the
     * member **spoke** — up to `silenceClosesCapture` longer on every turn. Whoever builds
     * the talk-time ratio must not reach for it without reading this.
     */
    private var capturedForMillis: Long? = null

    /**
     * How many times capture has been closed **for good** — [stop] and [hold], and nothing
     * else.
     *
     * "Capture closes at positions 2 and 3 and reopens only on a tap…
     * Nothing is listening." Opening the
     * source is the one thing this engine does that SUSPENDS, and on this platform it
     * suspends on EVERY call, not only a slow one: `OnDeviceSpeechSource.start()` is
     * `withContext(Dispatchers.Main)` and the controller drives the engine from
     * `lifecycleScope`, whose dispatcher is `Dispatchers.Main.immediate` — a different
     * interceptor, so `withContext` takes its dispatching path and posts to the main
     * looper. The window is open once per start, by construction.
     *
     * When the continuation resumes, the engine has to ask "did anyone close capture while
     * I was away?", and it cannot ask that of [state] alone:
     *
     *  - `resumeAfterHold()` opens from [State.HELD], and [stop] leaves [State.IDLE]. A
     *    state re-check sees that.
     *  - `startCapture()` opens from [State.IDLE], and [stop] ALSO leaves [State.IDLE]. The
     *    state before and after are the same value, so a state re-check sees nothing —
     *    while the recogniser that just came up is a live microphone on a session the
     *    member has left, with nothing drawn, no timer, and a foreground service already
     *    being torn down.
     *
     * A close is an event, not a state, so the closing paths count themselves. It only ever
     * increases: a boolean that [start] reset would be cleared by a SECOND start arriving
     * after the close — a member double-tapping to reopen — and the first would then resume
     * believing nothing had happened.
     *
     * Plain `Int`, deliberately. It has exactly the confinement [state] has: every call
     * into this engine comes from `lifecycleScope`, on the main thread. An
     * `AtomicInteger` would advertise a thread-safety the rest of the engine does not have,
     * would not make the check and the transition one operation, and would put an import in
     * a file that `server/cmd/seamcheck/capture_isolation.go` keeps import-free.
     */
    private var captureEpoch = 0

    init {
        source.onEvent = { event -> handle(event) }
    }

    // -- The member's actions ---------------------------------------------------------

    /**
     * The member tapped to begin. Capture opens.
     *
     * Microphone permission is requested by the caller at this moment — the moment of
     * first need (TK-C2) — because the engine deals in speech, not in system dialogs.
     */
    suspend fun start() {
        if (state == State.LISTENING) return
        // Only a NEW session restores FR-9's opening. Reopening capture mid-session —
        // after a hold, say — is the same conversation, and a member who has already
        // spoken must not be greeted as though they had not.
        if (state == State.IDLE) heardMemberSpeech = false
        resetTurn()
        if (!openSource()) return
        transition(State.LISTENING)
    }

    /**
     * The member tapped to end, or navigated away. Everything stops.
     *
     * **The in-flight turn is discarded rather than sent.** A member who ends a session has
     * left the room, and delivering their half-finished sentence would produce a reply
     * nobody is there to hear — work continuing on the member's behalf after they have
     * gone, which is the shape the hold exists to forbid. Recorded as a deliberate
     * decision because the alternative, flush on end, is the obvious one and is wrong here.
     */
    suspend fun stop() {
        // Bumped FIRST, before the suspending call below. A [start] parked inside
        // `source.start()` must see this the instant the decision is made: bumped after
        // `source.stop()`, there is a gap in which that start resumes, finds the epoch
        // unchanged and transitions to LISTENING holding a source this call has already
        // torn down — the same microphone nobody owns, arriving from the other side.
        captureEpoch++
        cancelTimers()
        resetTurn()
        source.stop()
        transition(State.IDLE)
    }

    /**
     * Close capture and **hold**: nothing listens again until the member taps.
     *
     * The state 1.4's dial positions 2 and 3 put capture into. The pending
     * turn is not sent — the reason capture was held is that the system decided this
     * conversation should stop, and delivering the last sentence anyway would defeat it.
     */
    suspend fun hold() {
        // Bumped FIRST, for the reason given in [stop]. This one is the rule's own case: a
        // [start] in flight when the dial reaches position 2 or 3 must not resume into
        // LISTENING after the safety statement has played.
        captureEpoch++
        cancelTimers()
        resetTurn()
        source.stop()
        transition(State.HELD)
    }

    /**
     * The coach is about to speak WITHOUT a member turn having produced it.
     *
     * Capture closes for exactly the reason it closes on an ordinary turn: **the microphone
     * must not hear the coach.** The only caller today is FR-9's opening greeting, which is
     * fired by a timer rather than by anything the member said, so it never passes through
     * the turn path and never reaches [State.REPLYING] on its own.
     *
     * # This is not a nicety, and the iPhone proved it
     *
     * On the owner's iPhone, 3 September 2026, the greeting played with the microphone
     * still open. The recogniser transcribed the coach's own voice through the speaker and
     * prepended it to what the member said next, so the member's turn read:
     *
     *     "Hi there. What's going on for you right now? I've been putting something off
     *      all week."
     *
     * The first sentence is the coach's. This is a named failure —
     * **"the coach's own language becoming the member's evidence… the failure that would
     * produce a flattering result rather than a real one"** — and at Epic 2 the judge
     * requires a marker to appear *in the member's own words*.
     *
     * Android could not have found this: its device pass runs with no microphone at all,
     * because the emulator's 16 kHz capture path is defective. The fix is here anyway, and
     * ahead of any evidence from this platform, because the code path is identical.
     *
     * The caller must call [replyFinished] afterwards, on success or failure, exactly as
     * for a member turn — otherwise capture never reopens.
     */
    /**
     * Returns `false` when the coach must NOT speak, and the caller must then not ask the
     * server for anything.
     *
     * # The race this closes
     *
     * The greeting fires on a timer measured from the tap. A member's TURN is not sent
     * until 3 seconds of silence plus a 2-second grace window have passed after they stop
     * talking — so a member who taps, pauses a moment and says one short sentence has
     * their turn sent around 8 seconds in, while a 6-second greeting timer has already
     * fired. Cancelling the greeting when the turn is SENT is five seconds too late.
     *
     * On the owner's iPhone, 3 September 2026, he said *"I had a difficult week"* and the
     * coach answered *"Hey. What's going on for you right now?"* — greeting him after he
     * had spoken, and answering nothing he said. He called it "a bit weird". It is worse
     * than weird: it is the coach talking over a member.
     *
     * Android could not have found this either: its device pass runs with no microphone.
     * The fix is here because the code path is identical.
     *
     * The guard lives here rather than in the caller because THIS is where the knowledge
     * is. The engine hears the speech; a controller holding a timer does not.
     */
    suspend fun coachSpeaking(): Boolean {
        if (state != State.LISTENING || heardMemberSpeech) return false
        transition(State.REPLYING)
        // The source itself, awaited — not the controller's hook, which launches the
        // stop on another coroutine and returns at once. A greeting that began playing
        // while that launch was still pending was heard by the microphone it was
        // supposed to have closed.
        source.stop()
        return true
    }

    /**
     * The coach has finished speaking — or failed to. **The open-mic loop reopens capture
     * for the next turn**.
     *
     * Called on failure as well as success, deliberately: a member whose turn did not reach
     * the server must still be able to speak. A dropped connection is not a reason to stop
     * listening to someone sitting in front of the phone.
     */
    suspend fun replyFinished() {
        if (state != State.REPLYING) return
        if (!openSource()) return
        transition(State.LISTENING)
    }

    /**
     * Opens the source, and says whether capture may now be declared open.
     *
     * `false` means the world moved while `source.start()` was suspended — the session
     * ended, or capture was held — and the source has been closed again. [stop] can run
     * while [start] is suspended: the member ends the session as the coach finishes
     * speaking, or closes the app on the tap that was meant to reopen capture. The engine
     * is then idle or held, and the source we just started would be a live microphone with
     * nothing owning it — the exact thing the hold forbids, arriving through a
     * resumed coroutine rather than through a decision. Re-check, and close it again if the
     * world moved.
     *
     * Both the epoch and the state are checked. The epoch alone catches every case
     * reachable today, including the one the state cannot see ([start] from [State.IDLE],
     * where [stop] leaves the state exactly as it found it — see [captureEpoch]). The state
     * clause is the guarantee iOS's `replyFinished()` has always given, kept so that a
     * closing path added later by someone who forgets to bump the epoch is still caught
     * wherever it moves the state.
     *
     * A caller that gets `false` must transition NOWHERE. [stop] and [hold] own the state
     * they moved to — they may still be suspended inside their own `source.stop()` when
     * this returns — and a caller that tidied up by transitioning to IDLE would either
     * duplicate their state change or, from HELD, undo the hold: a breach committed
     * by the guard that exists to prevent one.
     *
     * UX-DR29: this is the engine refusing to open a microphone nobody owns. No controller
     * decides anything about capture here; there is no client change in this fix at all.
     */
    private suspend fun openSource(): Boolean {
        val epoch = captureEpoch
        val opening = state
        source.start()
        if (captureEpoch != epoch || state != opening) {
            CaptureLog.event("capture: opened into a closed session — stopping the source")
            source.stop()
            return false
        }
        return true
    }

    // -- Practice (story 1.10) --------------------------------------------------------

    /**
     * The practice line has finished playing: hold the microphone for the script's own
     * silence, then say so.
     *
     * Legal only from [State.REPLYING] — the line played inside a reply, and the source is
     * already stopped — so a hold asked for at any other moment is refused rather than
     * obeyed: a timer that closed an open microphone would be a client-side rule about
     * capture, which UX-DR29 forbids.
     *
     * [hold] is the script's duration from the wire (`X-Coach-Practice-Hold`), never a
     * value of this engine's. When it runs out the engine stays [State.PRACTISING] and
     * calls [onPracticeHoldEnded]; the host then [start]s capture.
     */
    fun holdForPractice(hold: Duration) {
        if (state != State.REPLYING || hold <= Duration.ZERO) return
        practiceTimer?.cancel()
        CaptureLog.event("practice: holding capture for $hold")
        transition(State.PRACTISING)
        practiceTimer = scheduler.schedule(hold) { practiceHoldEnded() }
    }

    /**
     * The member tapped during the hold (owner ruling 2, 8 September 2026): the hold is
     * cancelled and the engine returns to [State.REPLYING], from which the host's ordinary
     * [replyFinished] reopens capture, because the tap is the member's own act. Legal only
     * from [State.PRACTISING].
     */
    fun cancelPractice() {
        if (state != State.PRACTISING) return
        practiceTimer?.cancel()
        practiceTimer = null
        CaptureLog.event("practice: hold interrupted by the member")
        transition(State.REPLYING)
    }

    private fun practiceHoldEnded() {
        practiceTimer = null
        if (state != State.PRACTISING) return
        CaptureLog.event("practice: hold ended")
        onPracticeHoldEnded?.invoke()
    }

    // -- Events from the source -------------------------------------------------------

    private fun handle(event: SpeechSourceEvent) {
        when (event) {
            SpeechSourceEvent.SpeechStarted -> speechStarted()
            SpeechSourceEvent.SpeechEnded -> speechEnded()
            is SpeechSourceEvent.Transcribed -> {
                // Counts, never words.
                CaptureLog.event("transcribed: +${event.runs.size} run(s), ${runs.size + event.runs.size} total")
                runs += event.runs
            }
        }
    }

    /**
     * Whether the member has said anything at all since capture opened.
     *
     * FR-9's greeting is the OPENING posture: "the member speaks first… if the member
     * remains silent for a short interval after tapping". Once they have spoken there is no
     * opening left to fill, whatever a timer elsewhere believes.
     */
    private var heardMemberSpeech = false

    private fun speechStarted() {
        CaptureLog.event("vad: speech started")
        // FR-9's greeting is for a member who has said NOTHING. Once they have spoken,
        // even briefly, the opening is over — see [coachSpeaking].
        heardMemberSpeech = true
        // Whatever else is true, the member is talking, so nothing should be counting down
        // their silence.
        silenceTimer?.cancel()
        silenceTimer = null

        if (captureBeganAt == null) captureBeganAt = clock.nowMillis()

        // Speaking during the grace window cancels the send and resumes the turn.
        // The accumulated runs are deliberately kept: this is the same
        // turn continuing.
        if (state == State.GRACE) {
            graceTimer?.cancel()
            graceTimer = null
            transition(State.LISTENING)
        }
    }

    private fun speechEnded() {
        CaptureLog.event("vad: speech ended (state $state)")
        if (state != State.LISTENING) return
        silenceTimer?.cancel()
        silenceTimer = scheduler.schedule(timing.silenceClosesCapture) { closeCapture() }
    }

    // -- The two timers ---------------------------------------------------------------

    /**
     * Timer 1 has run out. Capture closes; grace begins.
     *
     * Silence is the only way here. Story 1.2's "done" control also reached it, closing
     * capture at once; the owner removed that control on 8 September 2026.
     */
    private fun closeCapture() {
        silenceTimer?.cancel()
        silenceTimer = null
        captureBeganAt?.let { capturedForMillis = clock.nowMillis() - it }
        transition(State.GRACE)
        // Ask the recogniser to commit what it has heard. The grace window must outlast
        // finalisation or turns are sent truncated — measured at ~100ms on iOS, which is
        // the floor under how short timer 2 can ever be made.
        onFinishTurn?.invoke()
        graceTimer = scheduler.schedule(timing.graceBeforeSend) { sendTurn() }
    }

    /**
     * How the engine asks the source to finalise, without being able to suspend.
     *
     * The timer callback is not a coroutine, and making the whole engine suspend-aware to
     * reach one call would spread coroutine plumbing through a state machine that has no
     * other need of it. The host wires this to `source.finishTurn()`.
     */
    var onFinishTurn: (() -> Unit)? = null

    /** How the engine asks the source to stop from a non-suspending context. */
    var onStopSource: (() -> Unit)? = null

    /** Timer 2 has run out without the member speaking again. The turn is complete. */
    private fun sendTurn() {
        graceTimer?.cancel()
        graceTimer = null

        val captured = runs.toList()
        val duration = capturedForMillis ?: 0L
        resetTurn()

        // An empty turn is not sent. Silence is not a thing to answer, and a turn with no
        // words would reach the turn log as a row saying nothing happened. Capture simply
        // reopens — the source was never stopped, so this is a state change.
        if (captured.isEmpty()) {
            CaptureLog.event("grace ended with an EMPTY turn — nothing to send")
            transition(State.LISTENING)
            return
        }
        CaptureLog.event("sending turn: ${captured.size} run(s)")

        // The coach is about to answer, so capture closes until it has finished.
        // Whoever takes the turn must call `replyFinished()`, on success
        // or failure — otherwise capture never reopens and the member is left talking to a
        // room that stopped listening.
        transition(State.REPLYING)
        onStopSource?.invoke()

        onTurn?.invoke(
            CapturedTurn(runs = captured, mode = mode, captureDurationMillis = duration)
        )
    }

    private fun resetTurn() {
        runs.clear()
        captureBeganAt = null
        capturedForMillis = null
    }

    private fun cancelTimers() {
        silenceTimer?.cancel()
        silenceTimer = null
        graceTimer?.cancel()
        graceTimer = null
        practiceTimer?.cancel()
        practiceTimer = null
    }

    private fun transition(next: State) {
        if (state == next) return
        CaptureLog.event("state $state -> $next")
        state = next
        onStateChange?.invoke(next)
    }
}

/** A finished turn, ready for the transport TK-D builds. */
data class CapturedTurn(
    val runs: List<TranscriptRun>,
    val mode: CaptureEngine.Mode,
    /** How long capture was open for this turn, in milliseconds. */
    val captureDurationMillis: Long,
) {
    val text: String get() = runs.joinToString("") { it.text }
}
