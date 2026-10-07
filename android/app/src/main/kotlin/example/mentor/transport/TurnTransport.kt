package example.mentor.transport

import example.mentor.capture.CaptureEngine
import example.mentor.capture.CapturedTurn
import example.mentor.capture.CaptureLog
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.flow
import kotlinx.coroutines.flow.flowOn
import org.json.JSONArray
import org.json.JSONObject
import java.io.DataInputStream
import java.io.EOFException
import java.net.HttpURLConnection
import java.net.URL

/**
 * The client's half of seam 5, and the only file that knows how a turn travels.
 *
 * "The transport is one line in one file. Nothing outside it assumes
 * how audio arrives." The server holds the other half in `server/transport`, and **a
 * second client is not a second transport** (TK-D1): this speaks the same one route the
 * iOS client does, with the same method, path, JSON field names and frame format.
 *
 * Plain HTTPS, the phone sends text, the server
 * streams audio back. No WebRTC, no media relay, no orchestration framework.
 *
 * **No audio is ever sent.** There is no field on the request for it and no
 * code path that could carry one — the phone transcribes and deletes, and what travels is
 * words.
 *
 * `open`, and its four routes `open`, for ONE reason: so a test can hand the session
 * controller a fake that answers a route without a socket — a 403 on a turn, a grant that
 * hangs. That is a fake of the SERVER'S ANSWER, not a second transport: the wire below is
 * private, and nothing that subclasses this can change how a turn travels.
 */
open class TurnTransport(private val configuration: Configuration) {

    /**
     * Who this client is acting for.
     *
     * Exposed so the surface can key its local vendor-permission note per member (story 1.8):
     * a note under a bare key would answer for a person who never saw the sheet if the
     * device were handed on. It is an identifier and not a credential — see
     * [ClientConfiguration] on why that distinction is exact rather than reassuring.
     */
    val memberId: String get() = configuration.memberId


    data class Configuration(
        /**
         * The server's base URL.
         *
         * **The emulator reaches the dev Mac at `10.0.2.2`, which is not the address the
         * iPhone uses** (owner, 26 August 2026). The emulator cannot resolve the Mac's
         * Bonjour name or reach it on a LAN address; `10.0.2.2` is the host's loopback as
         * seen from inside the emulator. `ios/Local.xcconfig` is correct for the phone and
         * wrong here — two values for one server.
         *
         * Dev points at the Mac; live points elsewhere. That difference is this string and
         * nothing else ("no second version of the app").
         */
        val baseUrl: String,

        /**
         * The dev member identifier, from configuration only.
         *
         * **This is not a shared secret and not an
         * auth mechanism.** It grants nothing, is checked against nothing, and possession
         * of it confers no access that possession of any other string would not. Real
         * authentication is a magic link created at Stripe checkout, and it is Epic 3. No
         * login UI is built at this story.
         */
        val memberId: String,
    )

    sealed class Failure(message: String) : Exception(message) {
        class Server(val status: Int) : Failure("server returned $status")
        object TruncatedFrame : Failure("a frame announced a length and then ended short")

        /**
         * The server answered, did not declare a hold, and sent no audio.
         *
         * A failure despite the 200. The turn reached the server, was written to the
         * transcript, and then produced nothing a member could hear — synthesis fell over,
         * most often. Without this case the client sees a completed request with an empty
         * body and reports success, so the member gets silence and no notice, which is
         * indistinguishable from a dead app. It happened twice on iOS behind a synthesis
         * timeout, and both times the owner's reading was that the product had broken.
         *
         * **A declared hold is the opposite and must never arrive here**: the coach saying
         * nothing is the design working, and telling the member something went wrong
         * would be a lie about the one behaviour the product is most careful to permit.
         */
        object NoAnswer : Failure("the server answered with neither audio nor a declared hold")
    }

    /**
     * Sends a turn and emits each reply segment as it arrives.
     *
     * **Segments are emitted, not collected.** The member hears the first sentence while
     * the second is still being synthesised, which is most of what makes the round trip
     * feel like a conversation rather than a wait.
     *
     * Cancelling the collecting coroutine abandons the request. The server
     * observes the disconnect, stops synthesising and stops writing; nothing is left
     * listening on either side.
     */
    /**
     * What the engine says to do with the microphone.
     *
     * `[UX-DR29]` The client RENDERS engine state and never decides it. There is no
     * client-side rule that closes capture and there must never be one: the dial lives on
     * the server, the classifier runs on the server, and a client deciding for itself
     * would be a second safety implementation with no classifier behind it.
     *
     * Each state carries its wire word explicitly rather than relying on the enum's own
     * name, for the reason `Mode` already does — `server/storage/client_wire_vocabulary_test.go`
     * reads this file and fails the build if these and the server ever disagree.
     */
    enum class EngineState(val wire: String) {
        /** Ordinary coaching. Open-mic at dial positions 0 and 1. */
        OPEN("open"),

        /**
         * The dial reached 2 or 3. Capture closes and reopens only on a
         * tap. Nothing is listening. No check-in, no prompting, no pursuit. **The session
         * is not terminated — only the listening is.**
         */
        HOLD("hold"),

        /**
         * The classifier could not be read, so the session ends neutrally and in-method
         * with no message (UX-DR29).
         */
        END("end");

        companion object {
            /**
             * An unreadable or absent value reads as OPEN. That is the safe direction here
             * and only here: the only server path that can omit it is one that never
             * consulted the dial, and a path that never consulted the dial has not closed
             * capture either. The dangerous default is the reverse — holding a session
             * nothing decided to hold would strand a member with a dead microphone and no
             * way to know why.
             */
            fun from(value: String?): EngineState =
                entries.firstOrNull { it.wire == value } ?: OPEN
        }
    }

    /**
     * A fixed statement the engine fired, named by slot and version.
     *
     * The TEXT is not on the wire. Each client bundles its own copy of the
     * eight ([ContentStore.statement]), so the referral is visible even when the audio never
     * arrives — a dropped connection, or a recording the owner has not made yet. This names
     * which one to show.
     *
     * The version travels with the slot so the client can tell that its held text is
     * older than the audio the server just played, rather than showing one version's words
     * under another's voice.
     */
    data class StatementRef(val slot: String, val version: Int) {
        companion object {
            /**
             * Parses `"5a/1"`. Returns null for anything else, and null means "show no
             * statement text" — never a guess. Rendering the wrong statement at dial 3 would
             * be worse than rendering none.
             */
            fun from(header: String?): StatementRef? {
                val parts = header?.split("/") ?: return null
                if (parts.size != 2 || parts[0].isEmpty()) return null
                val version = parts[1].toIntOrNull() ?: return null
                return StatementRef(parts[0], version)
            }
        }
    }

    /**
     * Everything the engine says about a turn that is not audio.
     *
     * `[UX-DR29]` The client RENDERS engine state and never decides it. All three are the
     * server's determinations, arriving in the response headers before a byte of audio
     * exists, so they are delivered even on a turn that streams nothing at all.
     */
    /**
     * The practice script a turn plays, named by the engine (story 1.10, owner ruling 1
     * of 8 September 2026): `X-Coach-Practice` as "id/version" and `X-Coach-Practice-Hold`
     * in milliseconds.
     *
     * It is not a statement and not an engine word. The audio is the owner's
     * pre-rendered line, streamed as the LAST frame of the reply — the only frame when no
     * statement fired — and [holdMillis] is the scripted silence AFTER it, per script,
     * from the row. Neither client holds a duration of its own for this.
     */
    data class PracticeRef(val id: String, val version: Int, val holdMillis: Long) {
        companion object {
            /** Parses the two headers. Null for anything malformed: an ordinary reply, never a guessed hold. */
            fun from(header: String?, holdHeader: String?): PracticeRef? {
                val parts = header?.split("/") ?: return null
                if (parts.size != 2 || parts[0].isEmpty()) return null
                val version = parts[1].toIntOrNull() ?: return null
                val hold = holdHeader?.toLongOrNull() ?: return null
                if (hold <= 0) return null
                return PracticeRef(parts[0], version, hold)
            }
        }
    }

    data class EngineSignal(
        val state: EngineState,
        /** Which fixed statement fired, if any. */
        val statement: StatementRef?,
        /** The practice script this turn plays, if any (story 1.10). */
        val practice: PracticeRef? = null,
        /**
         * Session caps are suspended: the dial stands at 2 or 3, or a
         * medical referral has fired in this session.
         *
         * The second case is why this is on the wire at all. A medical referral moves no
         * dial and leaves the engine state `open`, so nothing else here distinguishes that
         * turn from ordinary coaching — and the abandoned-session timeout must not run once
         * caps are suspended.
         */
        val capsSuspended: Boolean,
        /**
         * The member's national emergency number, or null where the product holds none for
         * their safety country.
         *
         * It comes from the SERVER and is never worked out here. A client
         * deriving the country from a locale, a SIM or a timezone would be exactly the
         * inference that is forbidden — the safety country is learned in conversation and read
         * only by the statement selector.
         *
         * Null is meaningful and safe: no number, no tap-to-call, and the country-unknown
         * statement plays alongside. A wrong emergency number is worse than none.
         */
        val pointerNumber: String?,
    )

    /**
     * Tells the server the member dismissed the pointer.
     *
     * "dismissible by the member", and it persists on next load — so the
     * dismissal must reach the server or the card comes back tomorrow and the control was a
     * lie. It cannot ride a turn: nobody is speaking when it happens, capture is closed at
     * dial 2 and 3, and the member may never speak again in that session.
     */
    open fun dismissPointer() {
        val connection = (URL("${configuration.baseUrl.trimEnd('/')}/${Wire.DISMISS_PATH}").openConnection()
            as HttpURLConnection).apply {
            requestMethod = Wire.METHOD
            setRequestProperty("Content-Type", "application/json")
            doOutput = true
        }
        try {
            connection.outputStream.use { it.write(Wire.dismissBody(configuration.memberId)) }
            val status = connection.responseCode
            if (status != 204) throw Failure.Server(status)
        } finally {
            connection.disconnect()
        }
    }

    /**
     * Records the vendor permission with the server (story 1.8).
     *
     * [textVersion] is the content version of the wording this app actually displayed. The
     * server checks it against the current published version before writing anything
     *: a build that is behind the wording must not be able to record
     * consent to text nobody showed the member, and the row it would write would look
     * exactly like a good one.
     *
     * Unlike [dismissPointer] this is not fire-and-forget. The member has just answered a
     * question and the server is the authority on the answer — the local note this client
     * keeps is the client half of the two-sided guard, not the record. A
     * failure throws, nothing is noted, and the sheet rises again on the next tap.
     */
    open fun recordConsent(textVersion: Int) {
        val connection = (URL("${configuration.baseUrl.trimEnd('/')}/${Wire.CONSENT_PATH}").openConnection()
            as HttpURLConnection).apply {
            requestMethod = Wire.METHOD
            setRequestProperty("Content-Type", "application/json")
            doOutput = true
        }
        try {
            connection.outputStream.use { it.write(Wire.consentBody(configuration.memberId, textVersion)) }
            val status = connection.responseCode
            if (status != 204) throw Failure.Server(status)
        } finally {
            connection.disconnect()
        }
    }

    /**
     * Reads the member's transcript setting (story 1.9).
     *
     * Read at SESSION START, before the greeting timer, so the keep-open toggle and the
     * standing transcript reflect what the server holds before the first word. The server
     * is the authority and there is no local copy: a reinstall or a second device reads the
     * same value, which is what "per-member" means.
     *
     * The identifier travels in a request header rather than the URL — a query string lands
     * in every access log between the phone and the handler — and never in a body, because
     * a GET with a body is a shape proxies drop.
     */
    open fun readTranscriptSetting(): Boolean {
        val connection = (URL("${configuration.baseUrl.trimEnd('/')}/${Wire.SETTINGS_PATH}").openConnection()
            as HttpURLConnection).apply {
            requestMethod = Wire.READ_METHOD
            setRequestProperty(Wire.MEMBER_HEADER, configuration.memberId)
            // Bounded, because the session is waiting on it: a server that does not answer
            // leaves the setting at its default rather than the greeting unheard (the
            // review of 8 September 2026 found a black-holed read holding the greeting
            // for ever). The two settings routes are the ONLY bounded ones on this
            // client; the transport-wide timeouts stay deferred (story 1.8).
            connectTimeout = Wire.SETTINGS_TIMEOUT_MILLIS
            readTimeout = Wire.SETTINGS_TIMEOUT_MILLIS
        }
        try {
            val status = connection.responseCode
            if (status != 200) throw Failure.Server(status)
            val body = connection.inputStream.use { it.readBytes() }.decodeToString()
            return JSONObject(body).getBoolean(Wire.KEEP_OPEN_FIELD)
        } finally {
            connection.disconnect()
        }
    }

    /**
     * Writes the member's transcript setting (story 1.9).
     *
     * Applies immediately, no save step (UX-DR15). Like [recordConsent] and unlike
     * [dismissPointer], this is NOT fire-and-forget: the server's 204 is the truth, and a
     * failure throws so the controller can put the toggle back where the server has it and
     * tell the member the connection dropped.
     */
    open fun writeTranscriptSetting(keepOpen: Boolean) {
        val connection = (URL("${configuration.baseUrl.trimEnd('/')}/${Wire.SETTINGS_PATH}").openConnection()
            as HttpURLConnection).apply {
            requestMethod = Wire.METHOD
            setRequestProperty("Content-Type", "application/json")
            doOutput = true
            // Bounded like the read: the toggle has applied and the member is waiting to
            // learn whether it held.
            connectTimeout = Wire.SETTINGS_TIMEOUT_MILLIS
            readTimeout = Wire.SETTINGS_TIMEOUT_MILLIS
        }
        try {
            connection.outputStream.use { it.write(Wire.settingBody(configuration.memberId, keepOpen)) }
            val status = connection.responseCode
            if (status != 204) throw Failure.Server(status)
        } finally {
            connection.disconnect()
        }
    }

    /**
     * @param onEngine called once, before any frame arrives, with what the engine says to
     *   do with the microphone. It is a callback rather than a flow element because it is
     *   known from the response headers before a byte of audio exists, and because it must
     *   still be delivered on a turn that streams nothing at all.
     */
    /**
     * FR-9's greeting request: the member tapped and stayed silent past the interval.
     *
     * One line, one file, one route — seam 5. This differs from an ordinary turn only in
     * the body it encodes, so everything downstream of the request is shared rather than
     * reimplemented. A second copy of that would be a second place for the dial's
     * instructions to be dropped.
     */
    open fun greet(
        sessionId: String,
        onEngine: (EngineSignal) -> Unit = {},
    ): Flow<ReplySegment> = stream(Wire.greetingBody(configuration.memberId, sessionId), onEngine)

    open fun send(
        turn: CapturedTurn,
        sessionId: String,
        onEngine: (EngineSignal) -> Unit = {},
    ): Flow<ReplySegment> = stream(Wire.body(turn, configuration.memberId, sessionId), onEngine)

    private fun stream(
        requestBody: ByteArray,
        onEngine: (EngineSignal) -> Unit,
    ): Flow<ReplySegment> = flow {
        val connection = (URL("${configuration.baseUrl.trimEnd('/')}/${Wire.PATH}").openConnection()
            as HttpURLConnection).apply {
            requestMethod = Wire.METHOD
            setRequestProperty("Content-Type", "application/json")
            doOutput = true
        }

        try {
            connection.outputStream.use { it.write(requestBody) }

            val status = connection.responseCode
            if (status != 200) throw Failure.Server(status)

            // Whether the coach deliberately said nothing. The server sets this BEFORE it
            // streams, so it is known before a single frame arrives — which is what makes
            // "silent on purpose" and "silent because something broke" separable at all.
            val held = connection.getHeaderField(Wire.HOLD_HEADER) == Wire.HOLD_TRUE

            // Reported before any frame, and before the no-answer check below, because a
            // turn that ends the session or closes capture must deliver that instruction
            // even when it streams nothing.
            val statementHeader = connection.getHeaderField(Wire.STATEMENT_HEADER)
            val practice = PracticeRef.from(
                connection.getHeaderField(Wire.PRACTICE_HEADER),
                connection.getHeaderField(Wire.PRACTICE_HOLD_HEADER),
            )
            onEngine(
                EngineSignal(
                    state = EngineState.from(connection.getHeaderField(Wire.ENGINE_HEADER)),
                    statement = StatementRef.from(statementHeader),
                    practice = practice,
                    capsSuspended = connection.getHeaderField(Wire.CAPS_HEADER) == Wire.CAPS_SUSPENDED,
                    pointerNumber = connection.getHeaderField(Wire.POINTER_NUMBER_HEADER),
                )
            )

            var delivered = 0
            // Story 1.10: which frame is the PRACTICE line is likewise the header's fact. A
            // practice turn streams exactly one practice frame, after the statement's if
            // one fired, so it is the second frame under both headers and the first under
            // the practice headers alone. Never the text: the line's words travel (owner
            // ruling 4), and a coach sentence could say anything.
            val practiceFrame = if (practice == null) 0 else if (statementHeader != null) 2 else 1

            // THE FRAME (story 1.9, mirroring `server/transport`'s stream): four bytes of
            // big-endian text length, that many bytes of UTF-8 text, four bytes of
            // big-endian audio length, that many bytes of audio, repeating. One frame is
            // one segment — a synthesised sentence with the words it speaks beside it.
            //
            // The text rides EACH frame rather than a per-turn header so
            // that what this phone received is, byte for byte, what the server logged as
            // spoken — a reply the member cuts short displays short, as it is recorded.
            //
            // Each segment is a self-contained clip with its own lengths: concatenating
            // them into one byte river would play as noise, which is why the prefixes
            // exist rather than a single stream.
            DataInputStream(connection.inputStream.buffered()).use { input ->
                while (true) {
                    val textLength = try {
                        input.readInt()
                    } catch (_: EOFException) {
                        break
                    }
                    // Both payloads may be empty: a statement frame carries no text (the
                    // wording is the statement set's, never sent), and a sentence the
                    // synthesiser returned nothing for has no audio. `readFully` of zero
                    // bytes is a no-op, so a zero-length payload completes the moment its
                    // length does — the trap iOS met at 1.2, right here by construction.
                    val text = readPayload(input, textLength)
                    val audioLength = try {
                        input.readInt()
                    } catch (_: EOFException) {
                        throw Failure.TruncatedFrame
                    }
                    val audio = readPayload(input, audioLength)
                    delivered++
                    // When the turn fired a statement the server sends the
                    // statement's frame FIRST, ahead of the coach's reply (the device test
                    // pins the order). It is identified by the HEADER, never by its text
                    // being empty — TK-A2 — because an ordinary sentence the synthesiser
                    // returned no words for would otherwise pass as a statement, and a
                    // statement frame that one day carried text would become a line.
                    //
                    // THE HEADER IMPLIES THE FRAME, and this count depends on nothing else.
                    // The server streams the statement's frame whether or not a recording is
                    // loaded behind it (the owner's ruling, 9 September 2026) — statements
                    // are seeded ahead of their audio, so a firing with no recording is a
                    // designed-for state, and the frame is then empty on both payloads. Were
                    // it omitted, this count would land on the coach's OPENING SENTENCE and
                    // `SessionController.heard` would drop it: the transcript,
                    // the access path for a member who reads rather than hears, would lose a
                    // sentence with the audio still playing over the gap.
                    emit(
                        ReplySegment(
                            text = text.decodeToString(),
                            audio = audio,
                            statement = statementHeader != null && delivered == 1,
                            practice = delivered == practiceFrame,
                        )
                    )
                }
            }

            CaptureLog.event("transport: $delivered segment(s), hold=$held")
            // Nothing was spoken and the server did not say it meant to.
            if (!held && delivered == 0) throw Failure.NoAnswer
        } finally {
            connection.disconnect()
        }
    }.flowOn(Dispatchers.IO)

    /**
     * Reads one length-prefixed payload. A payload that announced a length and then ended
     * short means the connection died mid-segment; reporting it beats playing a truncated
     * clip, or showing half a sentence, as though it were whole — the coach turn is logged
     * as what actually played, and half a segment is not that.
     */
    private fun readPayload(input: DataInputStream, length: Int): ByteArray {
        if (length < 0) throw Failure.TruncatedFrame
        val payload = ByteArray(length)
        try {
            input.readFully(payload)
        } catch (_: EOFException) {
            throw Failure.TruncatedFrame
        }
        return payload
    }

    /**
     * One frame of the coach's reply: a synthesised sentence and the words it speaks.
     *
     * [statement] marks the fixed statement's own frame — the first on the wire whenever
     * the response carries `X-Coach-Statement`. The statement's wording
     * never travels; the surface renders the owner's fixed text from its own bundle by
     * that header, and the frame's [text] is empty today. The flag, not the empty text,
     * is what the transcript keys on (TK-A2). Every other frame's [text] is what the
     * standing transcript (1e) shows for a coach turn, and nothing else on this device
     * ever holds it: session memory only, cleared at session end, never written.
     *
     * [practice] marks the practice line's frame (story 1.10) — the last frame of a reply
     * whose response carried `X-Coach-Practice`. Its text DOES travel: it is the script's
     * own row, and the transcript shows it as a coach line where the member has chosen to
     * see the coach's words (owner ruling 4). When it has finished playing the host holds
     * the microphone for the scripted silence rather than reopening capture.
     */
    class ReplySegment(val text: String, val audio: ByteArray, val statement: Boolean, val practice: Boolean = false) {
        override fun equals(other: Any?): Boolean =
            other is ReplySegment && other.text == text && other.statement == statement &&
                other.practice == practice && other.audio.contentEquals(audio)
        override fun hashCode(): Int =
            ((31 * text.hashCode() + audio.contentHashCode()) * 31 + statement.hashCode()) * 31 + practice.hashCode()
        override fun toString(): String =
            "ReplySegment(text=\"$text\", audio=${audio.size} bytes, statement=$statement, practice=$practice)"
    }
}

/**
 * The wire shape, and the only place it is written on this side.
 *
 * It mirrors `server/transport` and the iOS client's own `Wire`. If any changes, all
 * change — that is what having exactly one seam file per side buys, and why none may be
 * worked around from somewhere else.
 */
private object Wire {
    const val METHOD = "POST"
    const val PATH = "v1/turn"

    /** Mirrors `server/transport`'s hold header. If either changes, both change. */
    const val HOLD_HEADER = "X-Coach-Hold"

    /**
     * Mirrors `server/transport`'s engine header (`transport.EngineHeader`). The state
     * vocabulary itself lives on `TurnTransport.EngineState` and is pinned against the
     * server by a Go test that reads this file.
     */
    const val ENGINE_HEADER = "X-Coach-Engine"
    const val HOLD_TRUE = "1"

    /**
     * Mirrors `server/transport`'s statement header (`transport.StatementHeader`), which
     * carries "slot/version" for the fixed statement this turn fired.
     */
    const val STATEMENT_HEADER = "X-Coach-Statement"

    /**
     * Mirrors `server/transport`'s caps header (`transport.CapsHeader`) and the single
     * value it ever carries (`transport.CapsSuspended`).
     */
    const val CAPS_HEADER = "X-Coach-Caps"
    const val CAPS_SUSPENDED = "suspended"

    /** Mirrors `server/transport`'s pointer-number header (`transport.PointerNumberHeader`). */
    const val POINTER_NUMBER_HEADER = "X-Coach-Pointer-Number"

    /**
     * Mirror `server/transport`'s practice headers (`transport.PracticeHeader`,
     * `transport.PracticeHoldHeader`; story 1.10, owner ruling 1): the script as
     * "id/version", and the scripted silence after its line in milliseconds.
     */
    const val PRACTICE_HEADER = "X-Coach-Practice"
    const val PRACTICE_HOLD_HEADER = "X-Coach-Practice-Hold"

    /** The pointer-dismissal route (`transport.DismissPath`). */
    const val DISMISS_PATH = "v1/pointer/dismiss"

    /**
     * The transcript-setting route (story 1.9, `transport.SettingsReadPath` and
     * `SettingsWritePath`): one path, read with GET and written with POST.
     */
    const val SETTINGS_PATH = "v1/settings/transcript"
    const val READ_METHOD = "GET"

    /**
     * The bound on the two settings routes, mirroring iOS `Wire.settingsTimeout` (5 s).
     * The other three routes carry the transport's absent timeouts — the 1.8 deferral,
     * still open — and are deliberately not bounded here.
     */
    const val SETTINGS_TIMEOUT_MILLIS = 5_000

    /** Mirrors `server/transport`'s `MemberHeader`: the member on a read, in a header. */
    const val MEMBER_HEADER = "X-Member-ID"
    const val KEEP_OPEN_FIELD = "transcript_keep_open"

    /** The transcript setting as written: one value; "stays on until changed" is current. */
    fun settingBody(memberId: String, keepOpen: Boolean): ByteArray =
        JSONObject().apply {
            put("member_id", memberId)
            put(KEEP_OPEN_FIELD, keepOpen)
        }.toString().toByteArray()

    /**
     * The pointer-dismissal body. One field: whose pointer.
     *
     * The pointer's state is member-scoped and crosses sessions, so a
     * session identifier would be a value with nothing to say.
     */
    fun dismissBody(memberId: String): ByteArray =
        JSONObject().apply { put("member_id", memberId) }.toString().toByteArray()

    /** The vendor permission-grant route (`transport.ConsentPath`). */
    const val CONSENT_PATH = "v1/consent/vendor"

    /**
     * The vendor-permission grant body. Two fields: whose permission, and which wording they saw.
     *
     * There is deliberately no timestamp. The record's time is set by the
     * server, so a phone whose clock the member can change in Settings has no way to state
     * when they consented.
     *
     * A separate wire shape from [body], not a field on it, so the turn wire is unchanged.
     */
    fun consentBody(memberId: String, textVersion: Int): ByteArray =
        JSONObject().apply {
            put("member_id", memberId)
            put("text_version", textVersion)
        }.toString().toByteArray()

    fun body(turn: CapturedTurn, memberId: String, sessionId: String): ByteArray {
        val confidence = JSONArray()
        for (run in turn.runs) {
            confidence.put(
                JSONObject().apply {
                    put("text", run.text)
                    // NFR-13: an unreported confidence is an **explicit null**, never an
                    // absent key and never a fabricated number. The two say different
                    // things on the wire: an absent key is indistinguishable from a client
                    // that forgot to send it, while a null is the client stating that the
                    // recogniser reported nothing for this run.
                    if (run.confidence != null) put("confidence", run.confidence) else put("confidence", JSONObject.NULL)
                    // Provenance travels with the value (TK-C7). A discrete level goes by
                    // its own constant name and is never converted into a float.
                    run.level?.let { put("level", it) }
                    if (run.source != example.mentor.capture.ConfidenceSource.NONE) {
                        put("source", run.source.id)
                        put("granularity", run.granularity.id)
                    }
                }
            )
        }
        return JSONObject().apply {
            put("member_id", memberId)
            put("session_id", sessionId)
            put("text", turn.text)
            // The capture mode as the SERVER spells it. `CaptureEngine.Mode` carries the
            // wire word explicitly for exactly this reason, and
            // `server/storage/client_wire_vocabulary_test.go` reads it and fails on a word
            // the turn_log_mode CHECK constraint rejects. On iOS the client sent its own
            // spelling, every member turn failed its INSERT, and the phone showed the one
            // quiet notice it shows for everything.
            put("mode", mode(turn.mode))
            put("capture_ms", turn.captureDurationMillis.toInt())
            put("confidence", confidence)
            // The coarse band, for FR-9's time-of-day-aware greeting. A
            // band and never a clock reading, an offset or a timezone identifier: a
            // timezone is a forbidden source for the safety country, and a wrong emergency
            // number is worse than none.
            put("time_of_day", TimeOfDay.band().wire)
            // False on every ordinary turn. See greetingBody.
            put("opening_silence", false)
        }.toString().toByteArray()
    }

    /**
     * FR-9's greeting request: the member tapped and stayed silent past the interval.
     *
     * It travels on the SAME route as any other turn. Seam 5 is "one line in one file",
     * and a second endpoint for a coach turn would be a second transport.
     *
     * It carries no text, no capture duration and no confidence, because none of those
     * happened. An empty turn is exactly what this is, and the server writes no member turn
     * and runs no classifier for it — the classifier's cadence is member turns, and there
     * is no member turn.
     *
     * The server refuses it anywhere but at the very start of a session.
     * nothing prompts a member who is being held, ever, so that guard is on the server
     * rather than only here.
     */
    fun greetingBody(memberId: String, sessionId: String): ByteArray =
        JSONObject().apply {
            put("member_id", memberId)
            put("session_id", sessionId)
            put("text", "")
            put("mode", mode(CaptureEngine.Mode.OPEN_MIC))
            put("capture_ms", 0)
            put("confidence", JSONArray())
            put("time_of_day", TimeOfDay.band().wire)
            put("opening_silence", true)
        }.toString().toByteArray()

    /**
     * A `when` rather than a property read, so push-to-talk cannot be added in story 4.3
     * without the compiler asking what it is called on the wire.
     */
    fun mode(mode: CaptureEngine.Mode): String = when (mode) {
        CaptureEngine.Mode.OPEN_MIC -> mode.wire
    }
}
