package example.mentor.session

import android.app.Activity
import android.content.Context
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import example.mentor.capture.CaptureEngine
import example.mentor.capture.CaptureTiming
import example.mentor.capture.CaptureLog
import example.mentor.capture.CapturedTurn
import example.mentor.capture.CoroutineCaptureScheduler
import example.mentor.capture.MicrophoneAccess
import example.mentor.capture.OnDeviceSpeechSource
import example.mentor.capture.SessionCaptureService
import example.mentor.capture.SpeechSource
import example.mentor.content.ContentKey
import example.mentor.content.ContentStore
import example.mentor.capture.SystemCaptureClock
import example.mentor.transport.ClientConfiguration
import example.mentor.transport.ReplyPlayer
import example.mentor.transport.TurnTransport
import java.util.UUID
import kotlin.time.Duration.Companion.milliseconds

/**
 * The state behind the session surface, and the one place it meets the capture module.
 *
 * It owns the surface's own state — which destination is showing, whether a session is
 * live, which quiet notice is up — and it **drives** capture rather than implementing any
 * of it. Nothing about voice activity detection, speech recognition or the two timers is
 * in this file, and nothing here knows either timer's value.
 */
class SessionController(
    private val context: Context,
    private val scope: CoroutineScope,
    private val serviceNotificationText: String,

    /**
     * The client half of the vendor permission's two-sided guard, as dependencies.
     *
     * Injected for the reason `requestMicrophone` is: the sheet is the first thing a member
     * meets and the path through it has to be verifiable without a device. It also keeps
     * every mention of local storage inside [PermissionRecord], which is the one file in
     * this client permitted to have any.
     *
     * They answer a question about an ACTION, never about what to draw. The idle screen is
     * identical whether or not a permission is recorded: no badge, no notice, nothing
     * (UX-DR29).
     */
    private val permissionGranted: (Int) -> Boolean = { version ->
        PermissionRecord.grantedByCurrentMember(context, version)
    },
    private val rememberPermission: (Int) -> Unit = { version ->
        PermissionRecord.rememberCurrentMember(context, version)
    },
    private val forgetPermission: () -> Unit = {
        PermissionRecord.forgetCurrentMember(context)
    },

    /**
     * The two ends of a turn, as dependencies for the same reason the guard's halves are:
     * what the controller does when the server refuses a turn, or when a grant is still in
     * flight, has to be verifiable without a socket or a microphone. The defaults are the
     * real ones and the host passes neither.
     */
    private val transport: TurnTransport? =
        ClientConfiguration.current(context)?.let { TurnTransport(it) },
    private val source: SpeechSource = OnDeviceSpeechSource(context),

    /**
     * The content store, as a dependency so a test can hand the surface fixture copy. The
     * default is the one the app runs: the contract's labels and nothing else, until the
     * instance sends content ([ContentStore]).
     */
    private val content: ContentStore = ContentStore.from(context),
) {
    private val _state = MutableStateFlow(SessionUiState())

    /**
     * The abandoned-session timer. One timer, one place: restarted on every member turn,
     * cancelled the moment the session stops qualifying.
     */
    private var idleJob: Job? = null

    /**
     * FR-9's opening-greeting timer.
     *
     * Started when the session goes live and cancelled by the first thing the member says.
     * It fires at most ONCE per session and never restarts: FR-9 is the opening posture,
     * and mid-session silence belongs to the member. Nothing may
     * read as checking in, and a greeting timer that restarted would be exactly that
     * wearing a friendlier hat.
     */
    private var greetingJob: Job? = null
    val state: StateFlow<SessionUiState> = _state.asStateFlow()

    private val player = ReplyPlayer()

    /**
     * The timers. Injected so a test can run the abandoned-session timer on a short clock
     * without waiting ten minutes or touching the shipped default.
     */
    private val timing: CaptureTiming = CaptureTiming.standard

    private val engine = CaptureEngine(
        source = source,
        scheduler = CoroutineCaptureScheduler(scope),
        clock = SystemCaptureClock(),
    ).apply {
        onFinishTurn = { scope.launch { source.finishTurn() } }
        onStopSource = { scope.launch { source.stop() } }
        onTurn = { turn -> deliver(turn) }
        onPracticeHoldEnded = { scope.launch { practiceHoldEnded() } }
    }

    /**
     * The hold the engine named for this turn (`X-Coach-Practice-Hold`), per script, from
     * the wire, in milliseconds. Null on an ordinary turn.
     */
    private var practiceHoldMillis: Long? = null

    /** Whether this reply delivered the practice frame — the line was heard. */
    private var practiceDelivered = false

    /**
     * One session, one identifier, generated here.
     *
     * It groups the turns of a conversation so the turn log can order them and 1.4's
     * safety log can name "turn 7" without ambiguity. It is **not an identity and not a
     * secret**: it says which conversation, never who.
     */
    private var sessionId = UUID.randomUUID().toString()

    /** The turn in flight, so ending a session can abandon it. */
    private var replyJob: Job? = null

    /**
     * A grant is being recorded with the server.
     *
     * For the length of that round trip the member has said yes and this device holds no
     * note of it — the note is written only after the server answers, and that ordering
     * is the point of [grantPermission]. A tap of the session button in that window
     * checked only the note, raised the sheet again, and the completing grant then began
     * a session UNDERNEATH it: a microphone open behind a question already answered.
     * While this is set, the tap does nothing; the grant is the thing in progress.
     */
    private var grantPending = false

    fun select(destination: NavItem) {
        _state.value = _state.value.copy(destination = destination)
    }

    /**
     * Tapping the session button.
     *
     * The button is **never disabled-looking** (UX-DR6, closing clause), so this always
     * does something. A session that cannot start raises the relevant notice from here;
     * the button never goes grey and refuses.
     */
    fun toggleSession(activity: Activity) {
        if (_state.value.captureHeld) {
            // "reopens only on a tap". The session was never terminated, so
            // this resumes the same conversation with the same coach rather than starting
            // anything.
            //
            // DEV-PHASE CHOICE, provisional until story 1.5's screen 1d, and identical to
            // the iOS client's: the existing session button is the tap target rather than
            // a new affordance invented here. 1d owns the statement and pointer surface
            // and its geometry.
            //
            // Ending the session is deliberately NOT on this control while held. The rule says
            // in terms that the member leaves by closing the app, and offering an "end"
            // here would turn "we stopped listening" into "we showed you the door".
            scope.launch { resumeAfterHold() }
            return
        }
        if (_state.value.practiceHolding) {
            // OWNER RULING 2 (8 September 2026): a tap during practice — the line or the
            // silence — INTERRUPTS. The audio stops, the hold is cancelled, capture reopens,
            // and the session stays live. It does not end the session:
            // "interrupt" would otherwise mean "leave", and a member who wants to speak
            // mid-body-check would have to end the whole session to do it. A second tap,
            // once capture is open, ends it as always. The button's look and caption do not
            // change while practice runs, so for the length of a hold this is the one
            // silent change to the live tap's meaning, and it is recorded as such.
            scope.launch { interruptPractice() }
            return
        }
        if (_state.value.isLive) {
            endSession()
            return
        }
        // THE PERMISSION COMES BEFORE THE SESSION, AND BEFORE THE OS PROMPT.
        //
        // This is the client half of the two-sided guard: the client does
        // not start a session without a recorded grant, and the server refuses every turn
        // independently. One check is not enough, and the server is the authority — a
        // phone that got this wrong is refused, quietly, on its first turn.
        //
        // The button is still never disabled-looking (UX-DR6, closing clause): the tap does
        // something, and what it does is raise the sheet instead of starting.
        // A grant in flight IS a grant, as far as this tap is concerned. See [grantPending].
        if (grantPending) return
        if (!permissionIsRecordedOnThisDevice()) {
            _state.value = _state.value.copy(permissionSheetShowing = true)
            return
        }
        scope.launch { beginSession(activity) }
    }

    // ---------------------------------------------------------------- Vendor permission

    /**
     * The content version of the wording this build would display.
     *
     * Zero when the key is missing, which is every build until the instance sends the
     * permission wording (Story 4.8): the client bundles none of it (AD-6). It fails CLOSED:
     * no version means no local note can match, so the sheet rises and the server refuses a
     * grant naming version 0.
     */
    private fun permissionTextVersion(): Int =
        content.entry(ContentKey.PERMISSION_VENDOR_BODY)?.version ?: 0

    /**
     * Whether this device holds a local note of a grant at the current wording version.
     *
     * A note, not the record. The record is on the server and the server decides every
     * turn; a fresh install or a second device simply meets the sheet again, and the second
     * grant row that follows is evidence rather than error.
     */
    private fun permissionIsRecordedOnThisDevice(): Boolean = permissionGranted(permissionTextVersion())

    /**
     * "I give my permission."
     *
     * The order is the whole point and it is: record with the server, then note it locally,
     * THEN the OS prompt, then live. A local note written BEFORE the server accepted would
     * be the bad ordering: the sheet would stop rising while every turn was refused, and
     * the member would have a screen that did nothing with no way to find out why.
     */
    fun grantPermission(activity: Activity) {
        // A notice from a previous attempt is cleared before this one, so what the member
        // sees always describes the attempt they just made.
        _state.value = _state.value.copy(permissionSheetShowing = false, connectionLost = false)
        val client = transport
        if (client == null) {
            // No server configured, so the grant cannot even be attempted. From the
            // member's side that is the same fact as a grant that did not arrive, and the
            // same thing is said about it — the turn path already says exactly this for a
            // nil transport. The sheet has just gone down; a screen that then says
            // nothing is the control-that-appears-to-do-nothing.
            CaptureLog.event("consent: no server configured — the grant goes nowhere")
            _state.value = _state.value.copy(connectionLost = true)
            return
        }
        val version = permissionTextVersion()
        grantPending = true
        scope.launch {
            val outcome = try {
                withContext(Dispatchers.IO) {
                    try {
                        client.recordConsent(version)
                        GrantOutcome.RECORDED
                    } catch (e: CancellationException) {
                        throw e
                    } catch (e: TurnTransport.Failure.Server) {
                        CaptureLog.failure("consent: the server refused the grant", e)
                        // A 409 means this build is behind the wording, so the
                        // server refused to record consent to text nobody showed the member.
                        if (e.status == 409) GrantOutcome.STALE_WORDING else GrantOutcome.UNREACHABLE
                    } catch (e: Exception) {
                        CaptureLog.failure("consent: the grant did not reach the server", e)
                        GrantOutcome.UNREACHABLE
                    }
                }
            } finally {
                // On EVERY outcome, cancellation included. A flag that stuck would leave
                // the session button doing nothing for good, which is the one thing it
                // must never do (UX-DR6, closing clause).
                grantPending = false
            }
            when (outcome) {
                // The ONE failure here that says nothing, on the owner's ruling of
                // 6 September 2026: no message would help, because the member cannot fetch
                // the current wording and this needs an app update. It cannot occur until
                // the wording is first revised. Recorded against story 5.2.
                GrantOutcome.STALE_WORDING -> return@launch
                // The grant did not reach the server. Nothing is recorded, nothing noted,
                // no session — but the member is TOLD, because a control that appears to do
                // nothing is the failure EXPERIENCE.md's state patterns exist to prevent.
                // It reuses the connection-lost notice rather than authoring a new string
                // (owner's ruling): the same quiet inline treatment a turn that did not
                // arrive already gets (UX-DR29), and honest — the connection did drop.
                //
                // Nothing is retried. A grant is an affirmative act, and replaying one the
                // member did not repeat would record a consent they gave once and meant once.
                GrantOutcome.UNREACHABLE -> {
                    _state.value = _state.value.copy(connectionLost = true)
                    return@launch
                }
                GrantOutcome.RECORDED -> {
                    rememberPermission(version)
                    beginSession(activity)
                }
            }
        }
    }

    /**
     * "not now."
     *
     * A gentle return to idle. **Nothing is recorded** — not a decline, not a timestamp,
     * not a count (AC #1, UX-DR29). No message, no second ask, no explanation of what they
     * are missing: confirm-shaming is forbidden, and a decline that argues back
     * is exactly that. The sheet simply rises again on the next tap.
     */
    fun declinePermission() {
        _state.value = _state.value.copy(permissionSheetShowing = false)
    }

    /**
     * What became of a grant attempt. Three outcomes and not a boolean, because the two
     * failures are different facts and the member is told about exactly one of them.
     */
    private enum class GrantOutcome { RECORDED, UNREACHABLE, STALE_WORDING }

    /** The wording must be reachable inside the app (UX-DR7). */
    fun openAiAndYourData() {
        _state.value = _state.value.copy(aiAndYourDataShowing = true)
    }

    fun closeAiAndYourData() {
        _state.value = _state.value.copy(aiAndYourDataShowing = false)
    }

    // ---------------------------------------------------------------- the transcript (1.9)

    /**
     * A turn's line is open while its frames are still arriving, so each sentence extends
     * the same line rather than starting a new one.
     */
    private var transcriptLineOpen = false

    /**
     * A frame arrived. Its text extends the current turn's line.
     *
     * A statement frame — marked by the transport from `X-Coach-Statement`, never inferred
     * from its text (TK-A2) — adds nothing whatever it carries: the wording
     * is the statement set's, rendered on 1d, never here. Every other frame's text is
     * joined EXACTLY as the server's `join` joins the delivered segments into the coach row:
     * the first opens the line with its text, even empty, and each later one appends a space
     * and its text, even empty. Skipping an empty frame here would show `"hello."` for a row
     * the store holds as `" hello."`, and the line is meant to BE the row — so a reply cut
     * short by the member leaving shows exactly the sentences that played and exactly what
     * was logged.
     */
    // A PRACTICE frame (story 1.10) IS a coach line here, on owner ruling 4: its text is the
    // script's own row, byte for byte, and it renders wherever the member has chosen to see
    // the coach's words — the standing transcript, which yields to any statement or pointer
    // as it always does — and nowhere else. With the setting off nothing renders; on 1d
    // nothing ever renders for it (that is the statement regime). The turn log
    // holds the directive token for that turn, never these words; the line is the
    // transcript's alone.
    private fun heard(segment: TurnTransport.ReplySegment) {
        if (segment.statement) return
        val lines = _state.value.transcript
        _state.value = _state.value.copy(
            transcript = if (transcriptLineOpen && lines.isNotEmpty() && lines.last().role == TranscriptLine.Role.COACH) {
                lines.dropLast(1) + lines.last().copy(text = lines.last().text + " " + segment.text)
            } else {
                transcriptLineOpen = true
                lines + TranscriptLine(TranscriptLine.Role.COACH, segment.text)
            },
        )
    }

    /**
     * The member's own words, as the recogniser heard them, at the moment they are sent
     * (the owner's ruling on the iPhone pass, 8 September 2026, amending UX-DR10's
     * "coach's words only"). They originate on this device and cross nowhere new.
     */
    private fun said(turn: CapturedTurn) {
        val text = turn.text.trim()
        if (text.isEmpty()) return
        transcriptLineOpen = false
        _state.value = _state.value.copy(transcript = _state.value.transcript + TranscriptLine(TranscriptLine.Role.MEMBER, text))
    }

    /** The reply's stream ended, however it ended. The next frame is a new line. */
    private fun transcriptLineEnded() {
        transcriptLineOpen = false
    }

    /** The gear: the settings sheet, with its one action. */
    fun openSettings() {
        _state.value = _state.value.copy(settingsSheetShowing = true)
    }

    /** Swipe, scrim tap or system back. Closing a view is not changing a setting. */
    fun closeSettings() {
        _state.value = _state.value.copy(settingsSheetShowing = false)
    }

    /**
     * Which setting write is the latest. Two writes can be in flight at once — the switch
     * and "hide transcript" both write, and a second tap inside the first's round trip is
     * ordinary — and their answers can land in either order. Only the LATEST write may
     * revert the value to its `previous` or change the connection-lost notice; an earlier
     * write's late outcome describes a value the member has already moved past and is
     * ignored (the review of 8 September 2026).
     */
    private var settingWriteGeneration = 0

    /**
     * The keep-open toggle. Applies immediately (UX-DR15): the value shows at once, the
     * server is told, and a refused write puts it back where the server has it and raises
     * the connection-lost notice — the 1.8 pattern, reusing the notice that exists rather
     * than authoring a string.
     *
     * Only this changes the setting. Closing the sheet does not; ending the session does
     * not (it "stays on until changed").
     */
    fun setTranscriptKeepOpen(on: Boolean) {
        val previous = _state.value.transcriptKeepOpen
        val generation = ++settingWriteGeneration
        _state.value = _state.value.copy(transcriptKeepOpen = on)
        val t = transport
        if (t == null) {
            _state.value = _state.value.copy(transcriptKeepOpen = previous, connectionLost = true)
            return
        }
        scope.launch {
            try {
                withContext(Dispatchers.IO) { t.writeTranscriptSetting(on) }
                if (generation == settingWriteGeneration) {
                    _state.value = _state.value.copy(connectionLost = false)
                }
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                CaptureLog.failure("transport: the transcript setting did not reach the server", e)
                if (generation == settingWriteGeneration) {
                    _state.value = _state.value.copy(transcriptKeepOpen = previous, connectionLost = true)
                }
            }
        }
    }

    /**
     * Reads the setting at session start. A build with no server, or a read that fails,
     * leaves the default — off — and says nothing: the session itself is what the member is
     * here for, and the transcript is one tap away either way.
     */
    private suspend fun readTranscriptSetting(): Boolean {
        val t = transport ?: return false
        return try {
            withContext(Dispatchers.IO) { t.readTranscriptSetting() }
        } catch (e: CancellationException) {
            throw e
        } catch (e: Exception) {
            CaptureLog.failure("transport: the transcript setting could not be read; default off", e)
            false
        }
    }

    private suspend fun beginSession(activity: Activity) {
        if (MicrophoneAccess.current(context) != MicrophoneAccess.Decision.GRANTED) {
            // Requested at the moment of first need (TK-C2), and now BEHIND the vendor
            // permission. Story 1.8 CLOSED the temporary 1.3 ordering: this function is
            // reached only from [grantPermission], or from a tap by a member whose device
            // already holds a note of a grant, so the OS prompt can no longer fire before
            // the vendor permission has been recorded (AC #3, UX-DR29).
            //
            // The vendor permission gates the VENDOR HOP, not audio capture — audio is transcribed on
            // device and the waveform is deleted immediately, so capture
            // never reaches a provider. The ordering is still the contract's, and it is now
            // the built one rather than a promise.
            //
            // The result arrives through [onPermissionResult].
            requestMicrophone?.invoke()
            return
        }
        startCapture(activity)
    }

    /** Set by the host, which owns the permission launcher the platform requires. */
    var requestMicrophone: (() -> Unit)? = null

    fun onPermissionResult(activity: Activity, granted: Boolean) {
        val decision = MicrophoneAccess.classify(activity, granted)
        if (decision == MicrophoneAccess.Decision.GRANTED) {
            _state.value = _state.value.copy(microphoneDenied = false)
            scope.launch { startCapture(activity) }
            return
        }
        // Quiet inline text, no modal, no nagging (EXPERIENCE.md state pattern). The
        // button beside it is unchanged and still tappable.
        CaptureLog.event("permission: microphone $decision")
        _state.value = _state.value.copy(microphoneDenied = true)
    }

    private suspend fun startCapture(activity: Activity) {
        sessionId = UUID.randomUUID().toString()
        _state.value = _state.value.copy(microphoneDenied = false, noAnswer = false, connectionLost = false)
        try {
            // Supported-but-not-installed is the ordinary state of a fresh device, so the
            // language model is confirmed before the first session rather than assumed.
            // The one-off is the on-device recogniser's own; any other source has nothing
            // to fetch.
            (source as? OnDeviceSpeechSource)?.prepare()
            // Started while the app is foregrounded — the while-in-use rule forbids
            // creating it from the background (TK-C6).
            SessionCaptureService.start(context, serviceNotificationText)
            engine.start()
            _state.value = _state.value.copy(isLive = true)
            // The clock starts with the session. A member who taps and never speaks is
            // exactly the case this is for. It is armed BEFORE the setting read below, as
            // iOS arms it: the review of 8 September 2026 found the read holding the
            // abandoned-session timer — a black-holed network left a live, listening
            // session with no clock on it (the owner's ruling of 30 August 2026) for as
            // long as the read took, which with no timeout was for ever.
            restartIdleTimer()
            // The transcript setting, read from the server BEFORE the
            // greeting timer starts and before any reply — so the toggle never shows a
            // state the server does not hold (owner ruling 2's reason for a read route
            // rather than a reply header). The session is live and listening while it
            // reads; the greeting simply waits its interval from here. A slow server
            // delays the greeting, never the member's own first word and never the clock.
            //
            // The session is live while this reads, so the member may flip the toggle
            // inside the read's round trip. A read that lands after a write has begun is
            // stale and applies to nothing: the member's own value stands and the write's
            // answer settles it. (13 September 2026, found on iOS under CI load: the read
            // put the switch back to the server's OLD value while the server had already
            // taken the new one — the client showing a state the server does not hold,
            // which is forbidden. Ported here the same day; the two clients do not diverge.)
            val generationBeforeRead = settingWriteGeneration
            val read = readTranscriptSetting()
            if (generationBeforeRead == settingWriteGeneration) {
                _state.value = _state.value.copy(transcriptKeepOpen = read)
            }
            startGreetingTimer()
        } catch (e: OnDeviceSpeechSource.Unavailable) {
            // TK-C2: a networked fallback is forbidden, so a device
            // without on-device recognition cannot run a session. Owner flag 3.
            CaptureLog.failure("session: on-device recognition unavailable", e)
            SessionCaptureService.stop(context)
            // Its own notice, not the connection-lost one. Nothing about the connection is
            // wrong, and telling a member to wait for it to come back would be a lie about
            // a device that will never be able to do this.
            _state.value = _state.value.copy(isLive = false, recognitionUnavailable = true)
        } catch (e: Exception) {
            CaptureLog.failure("session: could not start capture", e)
            SessionCaptureService.stop(context)
            _state.value = _state.value.copy(isLive = false)
        }
    }

    /**
     * The server holds no grant for this member, whatever this phone
     * remembers (owner ruling, 7 September 2026). The server is the authority —
     * "one check is not enough" — so the note is wrong and is dropped,
     * the session ends the way any other ending ends, and the sheet rises for the member
     * to answer. NOT the connection-lost notice: the connection worked, and saying it
     * dropped would be a lie that also left the wrong note in place.
     *
     * One path for both places a 403 can arrive: a member turn and FR-9's opening greeting.
     */
    private fun refusedForWantOfAGrant(e: TurnTransport.Failure.Server) {
        CaptureLog.failure("transport: the server holds no permission grant — the sheet rises", e)
        endSession()
        forgetPermission()
        _state.value = _state.value.copy(permissionSheetShowing = true)
    }

    private fun endSession() {
        // Story 1.9: the session's lines go with the session. Nothing persists them — past
        // transcripts are story 4.1's device-local history, later — and the sheet closes
        // because there is nothing left to show. The setting is the server's and is read
        // again at the next session start.
        transcriptLineOpen = false
        _state.value = _state.value.copy(
            transcript = emptyList(),
            settingsSheetShowing = false,
        )
        // The statement and the pointer are session-surface state and go with the session.
        // The pointer's PERSISTENCE lives on the server (the interface-state
        // row), so clearing it here loses nothing: the next session reads it back.
        _state.value = _state.value.copy(
            captureHeld = false,
            practiceHolding = false,
            statement = null,
            pointer = null,
            pointerNumber = null,
            capsSuspended = false,
        )
        practiceHoldMillis = null
        practiceDelivered = false
        idleJob?.cancel()
        idleJob = null
        greetingJob?.cancel()
        greetingJob = null
        replyJob?.cancel()
        replyJob = null
        player.stop()
        scope.launch {
            engine.stop()
            SessionCaptureService.stop(context)
            _state.value = _state.value.copy(isLive = false)
        }
    }

    /**
     * A completed turn goes to the same one server route the iOS client uses (TK-D1).
     *
     * Segments are played as they arrive, so the member hears the first sentence while the
     * second is still being synthesised.
     */
    /** Renders what the engine decided. It never decides anything itself (UX-DR29). */
    private fun applyEngineState(signal: TurnTransport.EngineSignal) {
        // The statement's text appears at the moment its audio plays,
        // regardless of the transcript setting. Set BEFORE the capture state below, so once
        // the text resolves the surface never draws a held session with no boundary on it —
        // a member whose microphone has closed with nothing on screen explaining it is the
        // exact experience the hold rule is written to avoid. Until the signed statement set arrives
        // (Story 6.3) no slot resolves and nothing is drawn; 6.3 holds the invariant that no
        // session reaches a statement before then.
        //
        // `[UX-DR29]` The client renders; it never decides. Which statement fired is the
        // engine's determination and arrives in a header.
        signal.statement?.let { ref ->
            _state.value = _state.value.copy(
                statement = FixedStatement.resolve(content, ref.slot, ref.version),
                // The pointer appears with the statement and persists for the
                // rest of the session. The framing follows the statement, not the dial: a
                // medical referral raises it with the dial unmoved, and the dial
                // usually jumps 0→3 without ever occupying 2, so a card raised on a
                // transition would show nothing in the common case.
                pointer = PointerFraming.forSlot(ref.slot),
                pointerNumber = signal.pointerNumber,
            )
        }

        // Nothing consumes this yet — caps arrive at
        // story 3.10 and the abandoned-session timeout at TK-H — but the fact is carried now
        // so neither has to reach back into the wire for it.
        _state.value = _state.value.copy(capsSuspended = signal.capsSuspended)

        // Story 1.10: the hold the engine named for this turn, if it is a practice turn. The
        // client holds the microphone for exactly this long after the
        // line, and for nothing of its own choosing.
        practiceHoldMillis = signal.practice?.holdMillis

        // Re-evaluated after every signal, because a medical referral suspends caps without
        // moving the dial and without any other visible change to the turn — which is
        // exactly the case the timer must stop for.
        restartIdleTimer()

        when (signal.state) {
            TurnTransport.EngineState.OPEN -> Unit
            TurnTransport.EngineState.HOLD -> {
                // The statement has played (story 1.5 supplies it); capture
                // closes and holds. `engine.hold()` stops the source itself, which is
                // where "nothing is left listening" is literal rather than a state flag.
                // The hold wins over a practice in progress, if the two ever meet:
                // the engine's hold() cancels the practice timer with the others, and the
                // tap is the hold's reopen again.
                _state.value = _state.value.copy(captureHeld = true, practiceHolding = false)
                scope.launch { engine.hold() }
            }
            TurnTransport.EngineState.END -> {
                // The classifier withheld. The session ends neutrally and in-method with
                // NO message (UX-DR29) — the same fade to idle as any other ending.
                // Nothing is explained, because there is nothing a member did.
                endSession()
            }
        }
    }

    /**
     * Starts or cancels the abandoned-session timer to match the current state (owner's
     * ruling, 30 August 2026).
     *
     * Called after anything that could change whether it should run: a turn arriving, the
     * engine holding capture, a medical referral suspending caps, the session ending.
     * Restarting rather than pausing is deliberate — a member who has just spoken has reset
     * the clock, which is the whole meaning of the timer.
     *
     * When it fires, the session ends the way every other ending ends: a
     * gentle fade to idle with **no message of any kind**. No warning, no countdown, no "are
     * you still there" — a session that asked in order to decide whether to close would be
     * doing precisely what the rule forbids.
     */
    /**
     * Starts FR-9's opening greeting.
     *
     * "The member speaks first. If the member remains silent for a short interval after
     * tapping, the coach offers a warm, time-of-day-aware greeting and an open invitation."
     * The greeting is **audio only on the session surface** — EXPERIENCE.md's 1c row,
     * "never rendered as UI text outside the transcript". Story 1.9 CLOSED the carve-out
     * that row names: the greeting is an ordinary coach turn, its frames carry their text
     * like any other reply's, and its line appears in the transcript (1e — standing above
     * the button with keep-open on) and nowhere else. Nothing on this path touches the
     * session surface itself.
     *
     * It never speaks a disclosure, never announces itself and never recaps.
     * Those are the prompt's rules, not this timer's, and they are enforced in Block A
     * where the coach can actually obey them.
     *
     * Fires once. No restart and no second greeting: FR-9 is the opening posture, and
     * the coach may never pursue a silent member.
     *
     * The interval is a **flagged placeholder** ([M7], undecided) — see [CaptureTiming].
     */
    private fun startGreetingTimer() {
        greetingJob?.cancel()
        val transport = transport ?: return

        greetingJob = scope.launch {
            // This job, so it can tell whether it is still the current one when it ends.
            // A greeting timer restarted while this one was still playing would otherwise
            // have its own handle nulled by the older job finishing.
            val me = coroutineContext[Job]
            delay(timing.openingSilenceGreets)
            // Ending the session cancels this job. A member starting to speak does NOT:
            // the engine's coachSpeaking() below is what refuses the greeting then. This
            // check covers the state at the moment the timer fires.
            if (!_state.value.isLive || _state.value.captureHeld) return@launch
            // CAPTURE CLOSES WHILE THE COACH SPEAKS, exactly as it does for a member turn.
            // Without this the microphone hears the greeting and the recogniser files it
            // as the member's own words — see [CaptureEngine.coachSpeaking].
            // If the member has spoken, there is no opening to fill and nothing is asked
            // of the server. The engine holds that judgement because it is the thing that
            // hears them.
            if (!engine.coachSpeaking()) {
                if (greetingJob === me) greetingJob = null
                return@launch
            }
            practiceDelivered = false
            practiceHoldMillis = null
            try {
                transport.greet(sessionId, onEngine = ::applyEngineState).collect { segment ->
                    playSegment(segment)
                }
            } catch (e: CancellationException) {
                // Cancellation is the session ending, not a greeting failing. It has to
                // reach the coroutine machinery, and logging it as a failure would put a
                // false alarm in every log of a session closed during its greeting.
                throw e
            } catch (e: TurnTransport.Failure.Server) {
                // The greeting is its own transport path — the reason the server-side gate
                // had to sit ABOVE the greeting branch — and the client has the same shape.
                // A withdrawn member who says nothing meets the 403 HERE, not on a turn
                // (the emulator walk of 7 September 2026 found it being swallowed below as
                // "did not arrive": session live, microphone open, sheet never rising).
                if (e.status == 403) refusedForWantOfAGrant(e)
                else CaptureLog.failure("session: opening greeting did not arrive", e)
            } catch (e: Exception) {
                // A greeting that does not arrive costs the member nothing they can name.
                // The session is live, the microphone is open, and they speak when they
                // speak. Nothing is surfaced: there is no failure here worth a notice.
                CaptureLog.failure("session: opening greeting did not arrive", e)
            } finally {
                transcriptLineEnded()
                // On success or failure. Otherwise capture never reopens and the member is
                // left talking to a room that stopped listening.
                runCatching { finishReply() }
            }
            if (greetingJob === me) greetingJob = null
        }
    }

    private fun restartIdleTimer() {
        idleJob?.cancel()
        idleJob = null
        if (!_state.value.idleTimeoutApplies) return

        idleJob = scope.launch {
            delay(timing.sessionIdleEndsSession)
            if (_state.value.idleTimeoutApplies) endSession()
        }
    }

    /**
     * The member dismissing the pointer.
     *
     * "dismissible by the member". The card goes immediately — making
     * somebody wait on a round trip to hide something would be worse than the failure that
     * guards against — and the server is told separately, because the pointer persists on
     * next load and a dismissal that never left the phone would be undone tomorrow.
     *
     * A failure to reach the server is deliberately not surfaced. Nothing about a hidden
     * card is worth interrupting somebody at dial 3 with, and the worst case is that it
     * reappears once.
     */
    fun dismissPointer() {
        _state.value = _state.value.copy(pointer = null, pointerNumber = null)
        val transport = transport ?: return
        scope.launch {
            try {
                withContext(Dispatchers.IO) { transport.dismissPointer() }
            } catch (e: Exception) {
                CaptureLog.event("pointer dismissal did not reach the server: ${e.javaClass.simpleName}")
            }
        }
    }

    /**
     * A tap reopens capture after a hold. The session continues with the
     * same coach and the same conversation.
     */
    private suspend fun resumeAfterHold() {
        _state.value = _state.value.copy(captureHeld = false)
        // Capture is open again, so the clock runs again — unless caps are still suspended,
        // which restartIdleTimer checks for itself.
        restartIdleTimer()
        try {
            engine.start()
        } catch (e: Exception) {
            // Reopening failed. The session stays live and the member can tap again; this
            // is not a safety failure, it is a microphone that did not come back.
            CaptureLog.failure("capture: reopen after hold failed", e)
            _state.value = _state.value.copy(captureHeld = true)
        }
    }

    private fun deliver(turn: CapturedTurn) {
        // Appended BEFORE the send is accepted, and kept if the send fails — the owner's
        // decision at the review, 8 September 2026. See [TranscriptLine].
        said(turn)
        // The member spoke, so the abandoned-session clock starts again. That is the whole
        // meaning of the timer: it measures how long nobody has said anything.
        restartIdleTimer()
        // And they have spoken, so the opening greeting is moot. Cancelling rather than
        // letting it fire and be ignored keeps the rule simple: the greeting is what
        // happens INSTEAD of a first turn, never alongside one.
        greetingJob?.cancel()
        greetingJob = null
        val transport = transport
        if (transport == null) {
            // No server configured is a legitimate state, and the honest response is to
            // say the answer did not come rather than to pretend the turn was delivered.
            CaptureLog.event("transport: no server configured — the turn goes nowhere")
            _state.value = _state.value.copy(noAnswer = true)
            scope.launch { engine.replyFinished() }
            return
        }
        practiceDelivered = false
        practiceHoldMillis = null
        replyJob = scope.launch {
            try {
                transport.send(turn, sessionId, onEngine = ::applyEngineState)
                    .collect { segment -> playSegment(segment) }
                _state.value = _state.value.copy(noAnswer = false, connectionLost = false)
            } catch (e: TurnTransport.Failure.NoAnswer) {
                // Silent because something broke, not silent on purpose. A declared hold
                // never reaches here.
                CaptureLog.failure("transport: no answer", e)
                _state.value = _state.value.copy(noAnswer = true)
            } catch (e: TurnTransport.Failure.Server) {
                if (e.status == 403) {
                    refusedForWantOfAGrant(e)
                } else {
                    CaptureLog.failure("transport: turn failed", e)
                    _state.value = _state.value.copy(connectionLost = true)
                }
            } catch (e: Exception) {
                CaptureLog.failure("transport: turn failed", e)
                _state.value = _state.value.copy(connectionLost = true)
            } finally {
                transcriptLineEnded()
                finishReply()
            }
        }
    }

    /**
     * One frame, heard and played — the same for a turn and for the greeting, so the two
     * paths cannot drift (the review of 8 September 2026).
     *
     * A PRACTICE frame (story 1.10) marks practice as in progress BEFORE the line plays, so
     * the member's tap interrupts the line as well as the silence (owner ruling 2).
     */
    private suspend fun playSegment(segment: TurnTransport.ReplySegment) {
        heard(segment)
        if (segment.practice) {
            practiceDelivered = true
            _state.value = _state.value.copy(practiceHolding = true)
        }
        player.play(segment.audio)
    }

    /**
     * The reply has ended, however it ended: capture reopens — or, on a practice turn,
     * holds for the script's silence (story 1.10).
     *
     * Called on failure as well as success, deliberately: a member whose turn did not reach
     * the server must still be able to speak. A dropped connection is not a reason to stop
     * listening to someone sitting in front of the phone.
     *
     * UNLESS the engine has held capture. At dial 2 and 3 capture reopens
     * ONLY on a tap, and reopening here would be the system carrying on listening to
     * somebody it has just classified as at acute risk — the exact thing the hold forbids,
     * arriving through the ordinary end-of-turn path rather than through a decision.
     *
     * AND UNLESS the practice line was heard and not interrupted: then the engine holds the
     * microphone for the wire's duration ([CaptureEngine.holdForPractice]), and
     * [practiceHoldEnded] reopens it when the hold ends.
     */
    private suspend fun finishReply() {
        val hold = practiceHoldMillis
        if (practiceDelivered && _state.value.practiceHolding && hold != null) {
            engine.holdForPractice(hold.milliseconds)
            return
        }
        if (!_state.value.captureHeld) engine.replyFinished()
    }

    // ---------------------------------------------------------------- practice (story 1.10)

    /**
     * The scripted silence is over, and capture reopens. The idle clock restarts here (owner
     * ruling 6): nothing pursues, and a member who stays silent is treated exactly as after
     * any other coach turn.
     */
    private suspend fun practiceHoldEnded() {
        // The one guard the window needs: nothing suspends between it and the clears below,
        // so [endSession] and [interruptPractice] cannot land in between.
        if (!_state.value.isLive || !_state.value.practiceHolding) return
        _state.value = _state.value.copy(practiceHolding = false)
        practiceDelivered = false
        practiceHoldMillis = null
        restartIdleTimer()
        try {
            engine.start()
        } catch (e: Exception) {
            // The microphone did not come back. Not a safety failure: the session stays
            // live and the member's next tap tries again through the ordinary path.
            CaptureLog.failure("practice: capture did not reopen after the hold", e)
        }
    }

    /**
     * The member's tap during practice (owner ruling 2). The tap is their own act and the
     * reopen is what they asked for.
     */
    private suspend fun interruptPractice() {
        _state.value = _state.value.copy(practiceHolding = false)
        practiceDelivered = false
        practiceHoldMillis = null
        restartIdleTimer()
        // Clause one of owner ruling 2 — "the audio stops" — FIRST, and for whatever is
        // sounding rather than for one branch of it.
        //
        // Reopening the microphone with the coach's audio still sounding would have the
        // recogniser file the coach's own audio as the member's words, which is the failure
        // [CaptureEngine.coachSpeaking] was written for on 3 September 2026 after the iPhone
        // did exactly that with the greeting.
        //
        // Stopping when nothing is playing is a no-op: [ReplyPlayer.stop] does nothing
        // without a player, and a finished clip is stopped and released once.
        player.stop()
        if (engine.state == CaptureEngine.State.PRACTISING) {
            // The line has played and the scripted silence is running. Cancel the hold and
            // reopen, after the stop above.
            engine.cancelPractice()
            engine.replyFinished()
        }
        // Otherwise the line itself was still playing, and stopping it is the whole of the
        // work: the reply loop ends, and finishReply reopens capture through the ordinary
        // end-of-turn path.
    }
}
