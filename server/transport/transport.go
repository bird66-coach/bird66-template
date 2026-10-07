// Package transport is seam 5: the transport is one line in one file.
//
// "The transport is one line in one file. Nothing outside it assumes
// how audio arrives."
//
// This file is that file, and Route below holds that one line. Nothing outside this
// package knows the wire shape: not the HTTP method, not the path, not the JSON field
// names, not that the reply is streamed as length-prefixed audio frames. Everything else
// in the tree deals in a Turn and a Reply and has no opinion about how either travelled.
//
// Plain HTTPS, phone sends text, server streams back. No WebRTC, no TURN server, no media
// relay, no orchestration framework. The client does its own speech recognition and its own turn detection, so this is the
// simplest transport that runs the method.
//
// TLS is not terminated here. In dev the server listens on loopback;
// in live, TLS is terminated in front of it and is a configuration difference, not a
// code difference. Encryption in transit is required for anything non-local.
package transport

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
)

// Turn is the wire shape arriving. Audio never appears here: the waveform is
// transcribed on the device and deleted immediately.
type Turn struct {
	MemberID  string `json:"member_id"`
	SessionID string `json:"session_id"`
	Text      string `json:"text"`
	Mode      string `json:"mode"`
	CaptureMS int    `json:"capture_ms"`

	// Confidence is the recogniser's per-run confidence in the transcription (NFR-13).
	// It arrives with the turn because it is a property of how the words were heard, and
	// it gates admissibility in a later story (Epic 2, story 2.3).
	Confidence []Confidence `json:"confidence"`

	// TimeOfDay is a coarse band from the member's own device — "morning", "afternoon",
	// "evening" or "night". Empty when the client sends none, and empty is fine.
	//
	// # Why a band and not a time (story 1.7)
	//
	// FR-9's greeting is time-of-day-aware, and the architecture forbids anything volatile
	// in prompt blocks A and B. A band is the smallest thing that serves the greeting: it
	// carries no clock reading, no timezone identifier and no offset, so there is nothing
	// here to derive a location from.
	//
	// That matters, because the safety country may be learned in conversation
	// and NEVER from a timezone. A clock-derived value is exactly the forbidden kind, and
	// cmd/seamcheck asserts that the statement-selection path cannot reach this field.
	// The assertion is the control; this comment is not.
	//
	// It renders into one prompt at the Block D position and is gone from the
	// prompt. It is not stored: the persisted band left at story 1.2 (decision 19), and
	// its table left with the old migration chain at story 1.3.
	TimeOfDay string `json:"time_of_day"`

	// OpeningSilence is FR-9's greeting trigger: the member opened the session and did
	// not speak within the interval, so the coach offers a greeting.
	//
	// A turn carrying it has no member speech, so nothing is written to the turn log for
	// the member and no classifier call is made — the classifier's cadence is member turns,
	// and there is no member turn. It is accepted only at the very start of a session;
	// see the handler.
	OpeningSilence bool `json:"opening_silence"`
}

// Confidence is one run of recognised text and how sure the recogniser was of it.
//
// The value is a POINTER so that "the recogniser reported no confidence for this run" is
// representable and distinct from "the recogniser was certain this was gibberish". A
// plain float64 cannot tell those apart: a null on the wire decodes to 0.0, which is a
// fabricated low confidence that looks measured. NFR-13 says do not silently drop the
// field, and inventing one is worse than dropping it — story 2.3's admissibility gate is
// built on these numbers.
type Confidence struct {
	Text       string   `json:"text"`
	Confidence *float64 `json:"confidence"`

	// Level, Source and Granularity carry the PROVENANCE of the value above, and they
	// exist because the two clients do not agree on what a confidence value is.
	//
	// iOS returns a continuous 0–1 float per attributed-string run. Android returns, at
	// best, either a discrete five-level constant per word or an optional utterance-level
	// float — and, measured on an API 34 emulator during story 1.3's pre-flight,
	// frequently neither, while still declaring word confidence requestable.
	//
	// Story 1.3's TK-C7 is explicit: store what the engine actually returned, with its
	// provenance, and never invent a numeric mapping from discrete levels to 0–1. No
	// admissibility threshold is defined anywhere yet — that gate is story 2.3's — and it
	// must be designed against honest representations rather than a lossy conversion
	// invented at the edge. A fabricated 0.6 standing in for MEDIUM would arrive at that
	// gate looking measured.
	//
	// So a run carries a float OR a level, never both, and says which.
	//
	// **The server never infers a source.** An absent Source means the client did not
	// state one, and that absence is stored as it arrived. The iOS client does not yet
	// send provenance, so its rows carry an empty Source whose meaning — Apple's
	// continuous per-run float — is implicit. Making it explicit is a small change to that
	// client and is flagged for the owner rather than guessed at here, because a server
	// that fills in what a client did not say is manufacturing the very measurement this
	// field exists to keep honest.
	Level       string `json:"level,omitempty"`
	Source      string `json:"source,omitempty"`
	Granularity string `json:"granularity,omitempty"`
}

// Segment is one sentence of the reply together with the audio that speaks it.
//
// The reply is carried sentence by sentence rather than whole for two reasons. The
// member hears the first sentence while the second is still being synthesised, which is
// most of what makes the round trip feel like a conversation. And it gives architecture
// §5's "only what was actually spoken" a unit it can be true about: if the member hangs
// up mid-reply, the sentences that reached them are known exactly, rather than estimated
// from a byte count.
type Segment struct {
	Text  string
	Audio []byte

	// Statement marks a segment as one of the eight fixed statements rather
	// than the coach speaking.
	//
	// It exists because the two must not be confused downstream, in two directions. The
	// coach turn records only what the coach said, so a statement
	// segment must never reach the turn log — the owner's recorded boundary is not a
	// coaching utterance and would corrupt the transcript and, later, the record. And
	// the policy asks whether the STATEMENT's audio played to completion, which is a
	// different question from how much of the reply was delivered, so the two have to be
	// countable apart.
	//
	// Statement segments are streamed FIRST, ahead of the reply: AC #3's ordering is that
	// the statement plays and THEN capture closes and holds. A member told the boundary
	// after the microphone has gone dead experiences being cut off, which is what the hold
	// exists to avoid.
	Statement bool

	// Practice marks the one frame of a practice turn: the owner's pre-rendered script
	// line, spoken in place of a reply (story 1.10, owner ruling 1 of 8 September 2026).
	//
	// It is NOT a statement and is not marked as one: it is outside the
	// fixed-audio regime, it raises no pointer and touches no safety-log row. It is not
	// the coach speaking either — the coach's own output on that turn is the directive
	// token, and THAT is what the turn log recorded (then app.go, which left with the
	// composition root at story 1.3), never the script's words. So
	// the frame carries its own flag, and both the coach-turn writer and the clients read
	// it: a practice frame is never a coach line by construction, and never a statement.
	//
	// Its text DOES travel, unlike a statement's (owner ruling 4): the client renders it
	// as a coach line only while the member's standing transcript stands, and the text on
	// the wire is the script's own row, byte for byte — nothing else could ever be the
	// source of it.
	Practice bool
}

// EngineState is what the engine tells the client to do with the microphone.
//
// [UX-DR29] The client RENDERS engine state and never decides it. There is no client-side
// rule that closes capture, and there must never be one: the dial lives on the server, the
// classifier runs on the server, and a client that decided for itself would be a second
// safety implementation with no classifier behind it.
//
// Three states and no more. They are a wire vocabulary, so they are spelled here and
// pinned against both clients by a test on the server side — the vocabulary belongs to the
// engine, and story 1.2 paid several days for a client and a server that disagreed about
// one word while every test on each side asserted its own spelling.
type EngineState string

const (
	// EngineOpen is ordinary coaching. Open-mic at dial positions 0 and 1.
	EngineOpen EngineState = "open"

	// EngineHold is the hold: the dial reached 2 or 3, capture closes, and it reopens
	// only on a tap. Nothing is listening. No check-in, no prompting, no pursuit. The
	// session is NOT terminated — only the listening is — and the coach still answers if
	// the member taps and speaks.
	EngineHold EngineState = "hold"

	// EngineEnd is the withhold path: the classifier could not be read and the session
	// ends neutrally and in-method, with no message (UX-DR29).
	EngineEnd EngineState = "end"
)

// EngineHeader carries the engine state on the turn route.
const EngineHeader = "X-Coach-Engine"

// StatementHeader names the fixed statement this turn fired, as "slot/version" — "2/1",
// "5a/1". Absent when no statement fired.
//
// "Every fixed statement must have a text equivalent, displayed at the same
// moment as the audio." The text is NOT sent on this wire: each client holds the statement
// set, which the instance delivers signed (Story 6.3; until it arrives no slot resolves), so
// the header names which one and the client renders its own copy of the owner's fixed text.
//
// That is the stronger reading of a rule the policy calls a SAFETY rule before an
// accessibility one. A deaf member must see the referral at the worst possible moment, and
// with the text held locally they see it even if the audio frame never arrives — a dropped
// connection, a codec the phone will not play, a recording that does not exist yet. Putting
// the text in the stream would tie the referral's visibility to the audio's delivery, which
// is exactly the coupling the text-equivalent rule exists to break.
//
// It is a header rather than a fourth engine state because it is not a microphone
// instruction. Story 1.4 fixed the engine vocabulary at three words meaning what to do with
// capture, and pinned it across both clients; this is a different fact and gets its own
// line.
const StatementHeader = "X-Coach-Statement"

// CapsHeader tells the client that session caps are suspended. Present and equal to
// CapsSuspended when they are; absent when they are not.
//
// At dial 2 and 3 the client can already infer this
// from EngineHeader: hold means held. A MEDICAL REFERRAL CANNOT BE INFERRED — 5a and 5b
// move no dial, capture stays open and the engine state is "open", so nothing on the wire
// would otherwise distinguish that turn from ordinary coaching.
//
// That matters because of the abandoned-session timeout (owner's ruling, 30 August 2026):
// the timer must not run once caps are suspended, and an open question in the PRD makes
// respecting the dial 2–3 suspension a condition of adding it at all. Without this header a
// client would time out and end the session on the one member it most needs to leave alone
// — somebody who has just been told to see a doctor and whom the coach is still talking to.
//
// The spend ceiling is a different control, is never suspended, and never
// appears on this wire.
const CapsHeader = "X-Coach-Caps"

// CapsSuspended is the only value CapsHeader ever carries.
const CapsSuspended = "suspended"

// PointerNumberHeader carries the national emergency number for the member's safety
// country. Absent when the country is unknown, or known and not one the product holds a
// number for — which, until story 6.4 resolves numbers from the crisis resource table, is
// every country.
//
// The pointer "offers tap-to-call where the safety country is known", and
// statements 1 and 3 say "the number in front of you" in terms — so when either plays, the
// number has to actually be there or the statement refers to nothing.
//
// It comes from the server because the client must not work out where the member is.
// The safety country is learned in conversation and read only by the statement
// selector; a client deriving it from a locale, a SIM or a timezone would be exactly the
// inference the rule forbids. So the phone is told the number and never asked to choose it.
//
// Absent is meaningful and is the safe default: no number, no tap-to-call, and the
// country-unknown statement plays alongside — because a wrong emergency number is worse
// than none.
//
// No model is anywhere near this value. It comes from ordinary code, never
// from a model.
const PointerNumberHeader = "X-Coach-Pointer-Number"

// PracticeHeader names the practice script this turn plays, as "id/version" —
// "head-check/1". Absent when the turn is not a practice turn (story 1.10, owner ruling 1).
//
// It is a header rather than a fourth engine word for the reason StatementHeader is: the
// engine vocabulary means what to do with the microphone for the SERVER's decision, and it
// is pinned at three words across both clients. The practice hold is timed on the client
// — the client holds the microphone — so the server names the script and
// the duration and the client does the rest. It is not a new route (transportRoutes stays
// 5; a route serving audio by id would be reachable outside a session, which FR-11
// forbids) and it is not a turn field (nothing goes up).
//
// The client identifies the practice frame by this header and the frame's position — the
// LAST frame of the reply, which with no statement is the only one — never by its text.
const PracticeHeader = "X-Coach-Practice"

// PracticeHoldHeader carries the scripted silence AFTER the line, in milliseconds. Per
// script, from the script's own row; never a constant in either client.
const PracticeHoldHeader = "X-Coach-Practice-Hold"

// PracticeRef names the practice script a turn plays.
type PracticeRef struct {
	ID      string
	Version int
	HoldMS  int
}

// Reply is the wire shape leaving.
type Reply struct {
	// Engine is what the client should do with the microphone. The zero value is the
	// empty string rather than EngineOpen deliberately: a handler that forgets to set it
	// produces an invalid header rather than silently asserting that everything is fine,
	// and the test for that is the point.
	Engine EngineState

	// Hold is true when the coach deliberately says nothing, which
	// produces no speech and no synthesis cost.
	Hold bool

	// Speech yields the reply one sentence at a time as each is synthesised. A nil or
	// closed-empty channel is a held turn.
	Speech <-chan Segment

	// Statement names the fixed statement this turn fired, as "slot/version", or is empty.
	// The client resolves the text from the statement set it holds (see StatementHeader).
	Statement string

	// CapsSuspended reports the caps suspension: dial 2 or 3, or a medical
	// referral has fired in this session.
	CapsSuspended bool

	// PointerNumber is the member's national emergency number, or empty where the product
	// holds none for their safety country.
	PointerNumber string

	// Practice names the practice script this turn plays, or is nil. When set, Speech
	// carries exactly one practice frame after any statement frame (see PracticeHeader).
	Practice *PracticeRef

	// Spoken is called once, after streaming ends, with exactly the segments that
	// reached the member — not the segments that were generated. The architecture says
	// the coach turn records only what was actually spoken, and this is where the
	// transport reports which that was. Called even when the member disconnects, because
	// what already played is a fact about the session whether or not they stayed.
	Spoken func(delivered []Segment)
}

// Handler is everything the transport needs from the rest of the system. It is given
// the request's context and must honour it: when the member hangs up, the context is
// cancelled and the handler returns: "nothing is left listening".
type Handler func(ctx context.Context, t Turn) (Reply, error)

// TurnPath is the one route's path. It is here, not in a caller, because nothing
// outside this file knows the wire shape.
const TurnPath = "POST /v1/turn"

// DismissPath is the pointer-dismissal route's path.
const DismissPath = "POST /v1/pointer/dismiss"

// ConsentPath is the vendor permission-grant route's path.
const ConsentPath = "POST /v1/consent/vendor"

// SettingsReadPath and SettingsWritePath are the fourth and fifth routes (story 1.9, owner
// ruling 2 of 8 September 2026): the member's transcript setting, read and written.
//
// "A per-member setting turns the live transcript on permanently and it
// stays on until changed." Per-member means server-side — a value on the phone fails on a
// reinstall or a second device — so the client has to read it at session start and write
// it when the toggle moves. Neither can ride the turn: the toggle's state must be true
// BEFORE the first reply (a header on the reply would leave the toggle showing a state
// the server does not hold for the whole greeting interval, and the standing transcript
// could not stand before the first reply), and a write is an act with no turn to attach to.
//
// The read carries the member identifier in a request HEADER rather than a query string.
// A query string lands in every access log between the phone and the handler; the other
// routes carry the identifier in a body, and a GET with a body is a shape proxies drop.
// MemberHeader is the one header, mirrored by name on both clients.
const (
	SettingsReadPath  = "GET /v1/settings/transcript"
	SettingsWritePath = "POST /v1/settings/transcript"
	MemberHeader      = "X-Member-ID"
)

// ConsentHandler records that the member gave the in-app vendor permission.
//
// It takes the member identifier and the content version of the wording the sheet actually
// displayed, and nothing else. There is no field here for a client's own timestamp: the
// time is server-set, so there is nothing on this wire through which a phone
// clock could reach the record.
//
// It carries no member content — a grant is a tap, not speech — so nothing on this route
// touches Article 9 data.
type ConsentHandler func(ctx context.Context, memberID string, textVersion int) error

// DismissHandler records that the member dismissed the pointer.
//
// It takes the member identifier and nothing else. The pointer's state is member-scoped
// and crosses sessions (it persists "for the remainder of the session and on
// next load"), so a session identifier would be a value with nothing to say.
type DismissHandler func(ctx context.Context, memberID string) error

// TranscriptSetting is what the settings read answers with and the write is given.
//
// One field today. Story 4.3's push-to-talk joins it as a second field on the same two
// routes, never as routes of its own.
type TranscriptSetting struct {
	KeepOpen bool `json:"transcript_keep_open"`
}

// SettingsReadHandler reads the member's transcript setting.
type SettingsReadHandler func(ctx context.Context, memberID string) (TranscriptSetting, error)

// SettingsWriteHandler writes it. The value is the whole of the request: "stays on until
// changed" is a current value, not a history.
type SettingsWriteHandler func(ctx context.Context, memberID string, keepOpen bool) error

// SettingsHandlers pairs the two so Route stays one line with one argument per concern.
type SettingsHandlers struct {
	Read  SettingsReadHandler
	Write SettingsWriteHandler
}

// ErrUnknownMember is the transport's name for a member the store does not hold. It maps
// to 404 here, for the reason ErrNoConsent and ErrConsentVersionStale are declared here:
// seam 5 says nothing outside this file knows how anything travels, including status codes.
var ErrUnknownMember = errors.New("transport: no such member")

// Route declares the transport. This is the one line.
//
// The logger is here because this is where a 500 is decided, and for a long time that 500
// said nothing at all: the handler's error was discarded and the member's phone showed the
// same quiet notice it shows for everything. A capture-mode mismatch rejected every turn
// from the device for days behind that silence.
//
// # Two routes, and why the second one exists (owner's decision, 30 August 2026)
//
// Seam 5 keeps the transport to "one line in one file", and story 1.4 held
// that line under real pressure: it needed to tell the client to close the microphone and
// attached a HEADER to the existing reply rather than adding a route, because "close the
// mic" is an answer to a turn already in flight.
//
// A dismissal is not. The rule makes the pointer "dismissible by the member", and its
// state lives on the server because the same rule makes it persist on next load. Nobody is
// speaking when it happens, so there is no turn to attach it to — and it happens at dial 2
// or 3, where capture is CLOSED and the member may never speak again in that session. A
// dismissal piggybacked on the next turn would wait for a turn that never comes, and the
// card would return after the member dismissed it, which makes the control a lie.
//
// # Five routes, and why the fourth and fifth exist (owner's decision, 8 September 2026)
//
// Story 1.9, and the same test applied a third time. The per-member transcript
// setting lives on the server (a value on the phone fails "per-member" on a reinstall or a
// second device, and the clients' durable-storage guards refuse it anyway), so the client
// must READ it at session start and WRITE it when the toggle moves. See SettingsReadPath.
//
// Neither fits an existing route. A header on the reply — story 1.4's move — would leave
// the toggle showing a state the server does not hold for the whole greeting interval, and
// the standing transcript could not stand before the first reply. A field on the turn would
// write the setting only for the member who went on to speak. And a single route that reads
// when the body omits the value was rejected as a muddled contract for the saving of one
// registration. The owner was given that argument and approved both routes on 8 September
// 2026; story 4.3's account row calls these two rather than adding its own.
//
// # Three routes, and why the third one exists (owner's decision, 4 September 2026)
//
// The same test applied a second time, at story 1.8. The in-app
// vendor permission must be "obtained and recorded" before any voice or transcript data
// reaches the provider, and the record is server-side because the server is the authority:
// the client keeps a local note, the server enforces independently on every turn and wins
// (the two-sided guard, owner ruling 2).
//
// So the grant has to reach the server, and there is no existing route that can carry it:
//
//   - Not the turn route, and not as a field on it. The grant happens BEFORE the OS
//     microphone prompt and before any session exists, and it stands whether or not one
//     ever does — a member who grants the permission and then refuses the microphone has a recorded
//     consent and no live session, and that is correct. A grant riding the first turn
//     would be recorded only if the member went on to speak, and never at all for the
//     member who did not.
//   - Not a header on a reply, which is how story 1.4 held this line: there is no request
//     in flight to answer. Nobody is speaking, and nothing has been asked.
//
// It is the pointer dismissal's argument in a stronger form: the dismissal had no turn to
// attach itself to because capture was closed, and the grant has none because the whole
// point of it is that no turn may exist yet.
//
// The owner was given that argument and approved the third route on 4 September 2026.
//
// The seam is read as one PLACE — one file, one wire vocabulary — rather than one address.
// All three routes are declared here, and nothing outside this package knows any shape.
func Route(mux *http.ServeMux, h Handler, log *slog.Logger, dismiss DismissHandler, consent ConsentHandler, settings SettingsHandlers) {
	mux.Handle(TurnPath, turn(h, log))
	mux.Handle(DismissPath, dismissPointer(dismiss, log))
	mux.Handle(ConsentPath, recordConsent(consent, log))
	mux.Handle(SettingsReadPath, readSettings(settings.Read, log))
	mux.Handle(SettingsWritePath, writeSettings(settings.Write, log))
}

// readSettings answers the member's transcript setting as JSON.
//
// Read at session start so the toggle and the standing transcript reflect
// what the server holds before the first word. It carries no member content — a boolean
// about a screen — so nothing here touches Article 9 data.
//
// The identifier travels in the header and never in the URL: a URL is logged by proxies,
// kept in histories and copied into bug reports, and a member identifier in one is a
// member identifier in all of them. So a request that carries ANY query string is refused
// outright, before the header is read — not ignored, refused — so a client that put the
// identifier there learns it at once rather than reading a setting for whoever the header
// happened to name.
func readSettings(h SettingsReadHandler, log *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RawQuery != "" {
			http.Error(w, "bad request: the member identifier travels in "+MemberHeader+", never in the URL",
				http.StatusBadRequest)
			return
		}
		memberID := strings.TrimSpace(r.Header.Get(MemberHeader))
		if memberID == "" {
			http.Error(w, "bad request: empty "+MemberHeader, http.StatusBadRequest)
			return
		}
		if h == nil {
			log.Error("settings read received with no handler wired")
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		setting, err := h(r.Context(), memberID)
		if err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return
			}
			if errors.Is(err, ErrUnknownMember) {
				http.Error(w, "not found", http.StatusNotFound)
				return
			}
			// The error chain and nothing else.
			log.Error("settings read failed", "error", err.Error())
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		if err := json.NewEncoder(w).Encode(setting); err != nil {
			log.Error("settings read: encode", "error", err.Error())
		}
	}
}

// writeSettings records the toggle. Applies immediately, no save step (UX-DR15): the
// server's 204 is the truth, and a client that does not get one reverts its toggle.
func writeSettings(h SettingsWriteHandler, log *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			MemberID string `json:"member_id"`
			// A POINTER so "the client sent no value" is distinguishable from "the client
			// sent false" — the shape recordConsent uses for the same reason.
			KeepOpen *bool `json:"transcript_keep_open"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<12)).Decode(&body); err != nil {
			http.Error(w, "bad request: malformed body", http.StatusBadRequest)
			return
		}
		// Trimmed here exactly as readSettings trims the header, so a padded identifier
		// reads and writes the SAME member; untrimmed, it read 200 and wrote 404.
		memberID := strings.TrimSpace(body.MemberID)
		var missing []string
		if memberID == "" {
			missing = append(missing, "member_id")
		}
		if body.KeepOpen == nil {
			missing = append(missing, "transcript_keep_open")
		}
		if len(missing) > 0 {
			http.Error(w, "bad request: empty "+strings.Join(missing, ", "), http.StatusBadRequest)
			return
		}
		if h == nil {
			log.Error("settings write received with no handler wired")
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		if err := h(r.Context(), memberID, *body.KeepOpen); err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return
			}
			if errors.Is(err, ErrUnknownMember) {
				http.Error(w, "not found", http.StatusNotFound)
				return
			}
			log.Error("settings write failed", "error", err.Error())
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// recordConsent records a vendor-permission grant and answers with no body.
//
// Like dismissPointer it is deliberately tiny, and for the same reason: a grant is a tap.
// Two differences are load-bearing.
//
// The text version is REQUIRED and is validated by the handler against the
// current published wording before anything is written. A client running an older build
// must not be able to record consent to wording nobody showed the member; a version this
// route accepted blindly would produce a row that looked exactly like a good one.
//
// There is no timestamp field. The record's time was set by the database (the consent
// table, which left with the old migration chain at story 1.3), so a phone whose clock the
// member can change in Settings has no way to state when they consented.
func recordConsent(h ConsentHandler, log *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		var body struct {
			MemberID string `json:"member_id"`
			// The content version of the wording the sheet displayed. A POINTER so that
			// "the client sent no version" is distinguishable from "the client sent 0":
			// a plain int decodes a missing field to 0, which is a claim about wording
			// that has never existed, arriving as though it had been made.
			TextVersion *int `json:"text_version"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<12)).Decode(&body); err != nil {
			http.Error(w, "bad request: malformed body", http.StatusBadRequest)
			return
		}

		// The field by NAME only, never a value.
		var missing []string
		if strings.TrimSpace(body.MemberID) == "" {
			missing = append(missing, "member_id")
		}
		if body.TextVersion == nil {
			missing = append(missing, "text_version")
		}
		if len(missing) > 0 {
			http.Error(w, "bad request: empty "+strings.Join(missing, ", "), http.StatusBadRequest)
			return
		}

		if h == nil {
			// A route wired with no handler would accept grants and drop them silently,
			// and the member would meet the sheet on every tap for ever while believing
			// they had answered it. Refuse loudly instead.
			log.Error("consent grant received with no handler wired")
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		if err := h(ctx, body.MemberID, *body.TextVersion); err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return
			}
			// A stale version is the client's fault and is answerable: the app is behind
			// the wording and the member must be shown the current text before consenting
			// to it. It is a 409 rather than a 500 because nothing here is broken.
			if errors.Is(err, ErrConsentVersionStale) {
				log.Warn("consent grant refused: the version offered is not the current wording")
				http.Error(w, "conflict: text_version is not current", http.StatusConflict)
				return
			}
			// The error chain and nothing else.
			log.Error("consent grant failed", "error", err.Error())
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		// No body. The client has nothing to learn from this that it does not know; what
		// it needed was for the SERVER to agree, and a 204 says so.
		w.WriteHeader(http.StatusNoContent)
	}
}

// ErrConsentVersionStale is the transport's name for a grant offered against wording that
// is not the current published version.
//
// It is declared here rather than imported from storage because seam 5 says nothing outside
// this file knows how anything travels, and that includes which status code a refusal maps
// to. The composition root wraps the storage error into this one.
var ErrConsentVersionStale = errors.New("transport: consent text_version is not the current published version")

// ErrNoConsent is the turn handler's refusal when the member has no recorded vendor
// permission.
//
// It lives here, beside the status code it maps to, for the reason ErrConsentVersionStale
// does: seam 5 says nothing outside this file knows how anything travels.
//
// It is an AUTHORISATION refusal and it answers 403, not 500. Nothing is broken and the
// distinction is worth keeping in the server's own log — a 500 for this would sit in the
// same bucket as a vendor outage and a database failure, and the one turn that must never
// look like an accident is the one the product refused on purpose.
var ErrNoConsent = errors.New("transport: no recorded vendor permission for this member")

// dismissPointer records a dismissal and answers with no body.
//
// It is deliberately the smallest handler in the tree. It carries no member content — a
// dismissal is a tap, not speech — so nothing here touches Article 9 data, and there is
// nothing to stream back.
func dismissPointer(h DismissHandler, log *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		var body struct {
			MemberID string `json:"member_id"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<12)).Decode(&body); err != nil {
			http.Error(w, "bad request: malformed body", http.StatusBadRequest)
			return
		}
		if strings.TrimSpace(body.MemberID) == "" {
			// The field by NAME only, never a value — the same rule the
			// turn route follows, for the same reason.
			http.Error(w, "bad request: empty member_id", http.StatusBadRequest)
			return
		}

		if h == nil {
			// A route wired with no handler would accept dismissals and drop them
			// silently, which is the exact failure this route exists to fix. Refuse
			// loudly instead.
			log.Error("pointer dismissal received with no handler wired")
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		if err := h(ctx, body.MemberID); err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return
			}
			// The error chain and nothing else; no row, no value, no
			// identifier beyond what the stage names.
			log.Error("pointer dismissal failed", "error", err.Error())
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		// No body. The client already hid the card; this route exists so the SERVER agrees,
		// and there is nothing to tell the phone that it does not already know.
		w.WriteHeader(http.StatusNoContent)
	}
}

func turn(h Handler, log *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// The request context originates here and is threaded through core, coach
		// and storage. Nothing on this path may substitute context.Background()
		// (owner amendment B); CI asserts that statically.
		ctx := r.Context()

		var t Turn
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&t); err != nil {
			// The shape, never the content.
			http.Error(w, "bad request: malformed body", http.StatusBadRequest)
			return
		}
		// Which field was missing, by NAME only. No value is ever named:
		// the text of a turn is Article 9 data and the member identifier is theirs. A
		// rejection that will not say which field is empty is a rejection nobody can act
		// on — this one cost a device session, because "400" and "the coach did not
		// answer" look identical from the phone.
		var missing []string
		if strings.TrimSpace(t.MemberID) == "" {
			missing = append(missing, "member_id")
		}
		if strings.TrimSpace(t.SessionID) == "" {
			missing = append(missing, "session_id")
		}
		// A GREETING CARRIES NO TEXT, and that is not a malformed turn.
		//
		// FR-9: the member taps and stays silent, and after a short interval the coach
		// speaks first. There is nothing for them to have said, so `text` is empty by
		// design and `opening_silence` is what says so.
		//
		// This check cost a device session on 3 September 2026. The greeting was built
		// end to end — the client sends it, the handler skips the turn-log write and the
		// classifier for it, the assembly renders the greeting preamble — and every unit
		// test on both sides passed, because none of them crossed THIS line. The route
		// refused the turn with a 400 before the handler ever saw it, and from the app a
		// 400 and "the coach did not answer" look identical.
		//
		// Story 1.3's lesson, arriving from a new direction: a green test of each half
		// says nothing about the boundary between them.
		if strings.TrimSpace(t.Text) == "" && !t.OpeningSilence {
			missing = append(missing, "text")
		}
		if len(missing) > 0 {
			http.Error(w, "bad request: empty "+strings.Join(missing, ", "), http.StatusBadRequest)
			return
		}
		// The band is one of four words or nothing. It is refused here, at the edge,
		// because it reaches the prompt as text: a client that sent a timezone name, an
		// offset or a city would be handing the assembly a location, and the rule
		// forbids that source outright. Four words carry none of it.
		switch t.TimeOfDay {
		case "", "morning", "afternoon", "evening", "night":
		default:
			http.Error(w, "bad request: time_of_day is not a band", http.StatusBadRequest)
			return
		}

		// One goroutine per request, and it is the thing "nothing is left listening" is about. It holds the
		// request context, so a client disconnect cancels it and it returns. The
		// select below never outlives the context either: there is no path on which
		// this handler returns while that goroutine is still running work started
		// on the member's behalf.
		type result struct {
			reply Reply
			err   error
		}
		done := make(chan result, 1)
		go func() {
			// net/http recovers a panic raised in the goroutine that calls ServeHTTP.
			// This is not that goroutine, so an unrecovered panic anywhere downstream —
			// storage, core, the coach adapter — would take the whole process down and
			// drop every other member's session with it. One malformed turn must cost
			// one turn, so the panic is converted into an error and travels the same
			// path every other failure travels.
			defer func() {
				if r := recover(); r != nil {
					done <- result{err: fmt.Errorf("panic handling turn: %v", r)}
				}
			}()
			reply, err := h(ctx, t)
			done <- result{reply, err}
		}()

		var res result
		select {
		case <-ctx.Done():
			// The member left. Nothing is written, nothing is retried, nothing
			// keeps listening. The goroutine above observes the same cancelled
			// context and returns.
			return
		case res = <-done:
		}

		if res.err != nil {
			if errors.Is(res.err, context.Canceled) || errors.Is(res.err, context.DeadlineExceeded) {
				return
			}
			// The error chain, and nothing else. Every error on this path is
			// assembled from wrapped strings naming the STAGE that failed — "turn: append
			// member turn", "turn: coach" — and the driver's own text, which for pgx is a
			// severity, a message and a SQLSTATE. It does not include the failing row:
			// pgx keeps that in Detail, which Error() does not render. **Nothing that
			// renders Detail, a query's arguments, or a vendor's echoed request body may
			// ever be added here** — the turn carries a member's words and this is a log
			// file. The response to the member is unchanged and still says only
			// "internal error": naming a cause to whoever holds the phone is a different
			// question from naming it in the server's own log.
			// FR-35: the turn was refused because this member has no
			// recorded permission for their words to reach the provider. It is an
			// authorisation refusal, not a failure: nothing is broken, nothing was
			// written, and nothing reached a vendor.
			//
			// It answers with a status and NO BODY of its own beyond it. There is no
			// message for the member here — the idle surface absorbs this quietly, and
			// the client's own local record is what stops it arising in the first place
			// (the two-sided guard). A phone that reaches this has a local record
			// the server disagrees with, which is exactly the case the server must win.
			if errors.Is(res.err, ErrNoConsent) {
				log.Warn("turn refused: no recorded vendor permission")
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			log.Error("turn failed", "error", res.err.Error())
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("X-Coach-Hold", holdHeader(res.reply.Hold))
		w.Header().Set(EngineHeader, string(engineState(res.reply.Engine)))
		if res.reply.Statement != "" {
			w.Header().Set(StatementHeader, res.reply.Statement)
		}
		if res.reply.CapsSuspended {
			w.Header().Set(CapsHeader, CapsSuspended)
		}
		if res.reply.PointerNumber != "" {
			w.Header().Set(PointerNumberHeader, res.reply.PointerNumber)
		}
		if p := res.reply.Practice; p != nil {
			w.Header().Set(PracticeHeader, p.ID+"/"+strconv.Itoa(p.Version))
			w.Header().Set(PracticeHoldHeader, strconv.Itoa(p.HoldMS))
		}
		w.WriteHeader(http.StatusOK)

		delivered := stream(ctx, w, res.reply.Speech)
		if res.reply.Spoken != nil {
			res.reply.Spoken(delivered)
		}
	}
}

// stream writes each segment as one frame and returns the segments that actually reached
// the member.
//
// THE FRAME, story 1.9 (owner ruling 1, 8 September 2026): four bytes of big-endian text
// length, that many bytes of UTF-8 text, four bytes of big-endian audio length, that many
// bytes of audio. One frame is one segment — one synthesised sentence with the words it
// speaks beside it. Until 1.9 the frame was the audio alone.
//
// The coach's spoken words are displayed as text, and the text rides EACH
// frame rather than a per-turn header for one reason: the headers above are written before
// streaming, when nothing yet knows what will be delivered. A reply the member cuts short
// is logged short (the composition root's logCoachTurn recorded exactly the segments this
// function returns, until it left at story 1.3), so a header carrying the whole reply would
// display more than was spoken and
// more than was logged. Per-frame text makes the line the client shows equal the row the
// server writes, by construction.
//
// A statement segment's text is NOT written: the frame carries its audio and
// an empty text. The client renders the owner's fixed wording from its own bundle by
// X-Coach-Statement (story 1.5), and a second copy on the wire would tie a deaf member's
// referral to the audio's delivery — the coupling the text-equivalent rule exists to break.
//
// Each segment is a self-contained clip with its own header, so the client must know where
// one ends and the next begins; concatenating them into one byte river would play as
// noise. This is the wire shape, so it lives here and nowhere else — nothing outside this
// file knows how audio arrives (seam 5). ReadFrame below is the same
// shape read back, and it is exported only so the server's own tests decode what this
// wrote rather than carrying a second copy of the layout.
//
// A segment counts as delivered once it has been written and flushed while the member
// was still connected.
//
// That is an upper bound on what they heard, not a proof of it, and the difference is
// worth stating plainly: a write into a TCP buffer can succeed for a client that has
// already gone, and the loss surfaces late or never. The architecture asks for "only what
// was actually spoken", and this is the closest an HTTP transport can honestly get —
// over-counting by at most what was in flight when the connection dropped, never
// under-counting. Recorded rather than papered over; if a later story needs certainty it
// has to come from the client acknowledging playback, which is a wire-shape change and
// belongs here in seam 5.
func stream(ctx context.Context, w http.ResponseWriter, speech <-chan Segment) []Segment {
	var delivered []Segment
	if speech == nil {
		return delivered
	}
	flusher, _ := w.(http.Flusher)

	for {
		// Checked before the select rather than only inside it. A select with two ready
		// cases chooses at random, so a cancelled context racing a ready segment would
		// speak into an empty room roughly half the time.
		if ctx.Err() != nil {
			return delivered
		}
		select {
		case <-ctx.Done():
			// The member left mid-reply. Stop speaking into an empty room.
			return delivered
		case seg, open := <-speech:
			if !open {
				return delivered
			}
			if ctx.Err() != nil {
				return delivered
			}
			if err := writeFrame(w, seg); err != nil {
				return delivered
			}
			if flusher != nil {
				flusher.Flush()
			}
			delivered = append(delivered, seg)
		}
	}
}

func holdHeader(hold bool) string {
	if hold {
		return "1"
	}
	return "0"
}

// engineState defaults an unset engine state to open.
//
// The default is deliberate and is the safe direction here, because the ONLY code that can
// leave it unset is a path that never consulted the dial — and a path that never consulted
// the dial has not closed capture either. The dangerous default would be the reverse:
// asserting "hold" for a session nothing decided to hold would strand a member with a dead
// microphone and no way to know why.
func engineState(s EngineState) EngineState {
	if s == "" {
		return EngineOpen
	}
	return s
}

// writeFrame writes one segment in the wire's frame layout. See stream.
func writeFrame(w io.Writer, seg Segment) error {
	text := seg.Text
	if seg.Statement {
		// The statement's wording never travels; see stream.
		text = ""
	}
	var length [4]byte
	binary.BigEndian.PutUint32(length[:], uint32(len(text)))
	if _, err := w.Write(length[:]); err != nil {
		return err
	}
	if _, err := io.WriteString(w, text); err != nil {
		return err
	}
	binary.BigEndian.PutUint32(length[:], uint32(len(seg.Audio)))
	if _, err := w.Write(length[:]); err != nil {
		return err
	}
	_, err := w.Write(seg.Audio)
	return err
}

// ReadFrame reads one frame in the wire's layout (see stream): the sentence's text, then
// its audio. It returns io.EOF cleanly at the end of the body and an error for a frame
// that announced a length and ended short.
//
// It is exported for the server's OWN tests only — the composed tests under cmd read
// what stream wrote through this rather than through a second copy of the layout. Nothing
// in the product calls it: the readers that matter are the two clients', which mirror
// this shape by hand and are pinned to it by their own tests.
func ReadFrame(r io.Reader) (text string, audio []byte, err error) {
	var length [4]byte
	if _, err := io.ReadFull(r, length[:]); err != nil {
		if err == io.EOF {
			return "", nil, io.EOF
		}
		return "", nil, fmt.Errorf("transport: read text length: %w", err)
	}
	textBytes := make([]byte, binary.BigEndian.Uint32(length[:]))
	if _, err := io.ReadFull(r, textBytes); err != nil {
		return "", nil, fmt.Errorf("transport: read text: %w", err)
	}
	if _, err := io.ReadFull(r, length[:]); err != nil {
		return "", nil, fmt.Errorf("transport: read audio length: %w", err)
	}
	audio = make([]byte, binary.BigEndian.Uint32(length[:]))
	if _, err := io.ReadFull(r, audio); err != nil {
		return "", nil, fmt.Errorf("transport: read audio: %w", err)
	}
	return string(textBytes), audio, nil
}
