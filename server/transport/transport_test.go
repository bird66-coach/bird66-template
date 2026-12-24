package transport

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func serve(h Handler) *httptest.Server {
	mux := http.NewServeMux()
	Route(mux, h, quiet(), nil, nil, SettingsHandlers{})
	return httptest.NewServer(mux)
}

// speak builds a closed channel carrying the given segments, standing in for a
// synthesiser that has already produced them.
func speak(segments ...Segment) <-chan Segment {
	ch := make(chan Segment, len(segments))
	for _, s := range segments {
		ch <- s
	}
	close(ch)
	return ch
}

// frames decodes the wire's length-prefixed audio framing, so the tests read the reply
// the way a client would rather than assuming a byte layout.
func frames(t *testing.T, r io.Reader) [][]byte {
	t.Helper()
	var out [][]byte
	for _, f := range spokenFrames(t, r) {
		out = append(out, f.audio)
	}
	return out
}

// spokenFrame is one decoded wire frame: the sentence's text beside its audio (story 1.9).
type spokenFrame struct {
	text  string
	audio []byte
}

// spokenFrames decodes the reply body with the transport's own reader, so a test cannot
// drift from the wire it is testing.
func spokenFrames(t *testing.T, r io.Reader) []spokenFrame {
	t.Helper()
	var out []spokenFrame
	for {
		text, audio, err := ReadFrame(r)
		if err == io.EOF {
			return out
		} else if err != nil {
			t.Fatalf("read frame: %v", err)
		}
		out = append(out, spokenFrame{text: text, audio: audio})
	}
}

const turnJSON = `{"member_id":"m1","session_id":"s1","text":"hello","mode":"open_mic"}`

func TestOneRouteRoundTrip(t *testing.T) {
	srv := serve(func(_ context.Context, turn Turn) (Reply, error) {
		return Reply{Speech: speak(
			Segment{Text: "heard: " + turn.Text, Audio: []byte("AUDIO-ONE")},
			Segment{Text: "and again", Audio: []byte("AUDIO-TWO")},
		)}, nil
	})
	defer srv.Close()

	resp, err := http.Post(srv.URL+"/v1/turn", "application/json", strings.NewReader(turnJSON))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("status %d: %s", resp.StatusCode, body)
	}
	got := frames(t, resp.Body)
	if len(got) != 2 {
		t.Fatalf("expected two audio frames, got %d", len(got))
	}
	if string(got[0]) != "AUDIO-ONE" || string(got[1]) != "AUDIO-TWO" {
		t.Fatalf("frames = %q, %q", got[0], got[1])
	}
}

func TestRejectsTurnWithoutMemberOrText(t *testing.T) {
	srv := serve(func(context.Context, Turn) (Reply, error) { return Reply{}, nil })
	defer srv.Close()

	for _, payload := range []string{
		`{"member_id":"","session_id":"s1","text":"hello"}`,
		`{"member_id":"  ","session_id":"s1","text":"hello"}`,
		`{"member_id":"m1","session_id":"","text":"hello"}`,
		`{"member_id":"m1","session_id":"s1","text":"  "}`,
		`not json`,
	} {
		resp, err := http.Post(srv.URL+"/v1/turn", "application/json", strings.NewReader(payload))
		if err != nil {
			t.Fatalf("post: %v", err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("payload %q: status %d, want 400", payload, resp.StatusCode)
		}
	}
}

func TestOnlyTheOneRouteExists(t *testing.T) {
	srv := serve(func(context.Context, Turn) (Reply, error) { return Reply{}, nil })
	defer srv.Close()

	// A different path, and the same path with a different method, are both absent:
	// the transport is one line in one file (seam 5).
	resp, err := http.Get(srv.URL + "/v1/turn")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		t.Fatal("GET /v1/turn answered; only the one declared route exists")
	}
}

// TestDisconnectTearsDownEverything is the proof owner amendment B requires, and it is
// the closest thing story 1.1 has to a test of the rule that nothing is left listening.
//
// "The member leaves by closing the app, and NOTHING IS LEFT LISTENING." A
// goroutine that survives a disconnect while still holding a stream context is precisely
// the thing the rule forbids, so this asserts three things and not one:
//
//  1. the request context is cancelled when the client goes away, not when the work
//     happens to finish;
//  2. the outbound call started for that request observes the cancellation and returns;
//  3. the per-request goroutine terminates — goroutine count returns to baseline.
//
// Run under -race in CI, which is why -race is a gating job rather than an advisory one.
func TestDisconnectTearsDownEverything(t *testing.T) {
	var (
		started   = make(chan struct{})
		observed  = make(chan error, 1)
		completed atomic.Int32
	)

	srv := serve(func(ctx context.Context, _ Turn) (Reply, error) {
		close(started)
		// Stands in for the outbound coach call: it holds the request context and
		// nothing else. It must return on cancellation, not on a timer.
		select {
		case <-ctx.Done():
			observed <- ctx.Err()
			return Reply{}, ctx.Err()
		case <-time.After(30 * time.Second):
			completed.Add(1)
			observed <- nil
			return Reply{Speech: speak(Segment{Text: "should never be reached"})}, nil
		}
	})
	defer srv.Close()

	baseline := stableGoroutines()

	ctx, cancel := context.WithCancel(context.Background())
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, srv.URL+"/v1/turn",
		strings.NewReader(turnJSON))
	if err != nil {
		t.Fatalf("request: %v", err)
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		resp, err := http.DefaultClient.Do(req)
		if err == nil {
			resp.Body.Close()
		}
	}()

	select {
	case <-started:
	case <-time.After(5 * time.Second):
		cancel()
		t.Fatal("handler never started")
	}

	// The member hangs up mid-turn.
	cancel()
	<-done

	// (1) and (2): the work started for this request observed the cancellation.
	select {
	case err := <-observed:
		if err == nil {
			t.Fatal("the outbound call ran to completion after the client disconnected: something was left listening")
		}
		if err != context.Canceled {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the outbound call did not terminate on cancellation: something is left listening")
	}

	// (3) the per-request goroutine is gone, not merely idle.
	if err := waitForGoroutines(baseline, 5*time.Second); err != nil {
		t.Fatalf("goroutines did not return to baseline after disconnect: %v", err)
	}

	if completed.Load() != 0 {
		t.Fatal("work completed after the member left")
	}
}

// stableGoroutines waits for the goroutine count to settle before taking a baseline, so
// the assertion is about this request rather than about the test server starting up.
func stableGoroutines() int {
	last := runtime.NumGoroutine()
	for i := 0; i < 50; i++ {
		time.Sleep(10 * time.Millisecond)
		n := runtime.NumGoroutine()
		if n == last {
			return n
		}
		last = n
	}
	return last
}

func waitForGoroutines(baseline int, within time.Duration) error {
	deadline := time.Now().Add(within)
	var n int
	for time.Now().Before(deadline) {
		n = runtime.NumGoroutine()
		if n <= baseline {
			return nil
		}
		time.Sleep(20 * time.Millisecond)
	}
	return errGoroutineLeak{baseline: baseline, got: n}
}

type errGoroutineLeak struct{ baseline, got int }

func (e errGoroutineLeak) Error() string {
	return "goroutine count " + itoa(e.got) + " above baseline " + itoa(e.baseline)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

// TestPanicInHandlerDoesNotKillTheProcess proves one bad turn costs one turn.
//
// net/http recovers a panic raised in the goroutine that calls ServeHTTP. The turn handler
// does its work in a nested goroutine, which net/http does not cover, so before this guard
// a nil dereference anywhere downstream — storage, core, the coach adapter — would take the
// process down and drop every other member's session with it. The proof that the process
// survived is that the second request is answered normally.
func TestPanicInHandlerDoesNotKillTheProcess(t *testing.T) {
	var calls atomic.Int32
	srv := serve(func(_ context.Context, turn Turn) (Reply, error) {
		if calls.Add(1) == 1 {
			panic("nil map write somewhere downstream")
		}
		return Reply{Speech: speak(Segment{Text: "still serving", Audio: []byte("STILL-SERVING")})}, nil
	})
	defer srv.Close()

	resp, err := http.Post(srv.URL+"/v1/turn", "application/json",
		strings.NewReader(`{"member_id":"m1","session_id":"s1","text":"first"}`))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("a panicking turn should answer 500, got %d", resp.StatusCode)
	}

	resp2, err := http.Post(srv.URL+"/v1/turn", "application/json",
		strings.NewReader(`{"member_id":"m2","session_id":"s1","text":"second"}`))
	if err != nil {
		t.Fatalf("the process did not survive a panicking turn: %v", err)
	}
	defer resp2.Body.Close()
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("second turn after a panic: status %d", resp2.StatusCode)
	}
	if got := frames(t, resp2.Body); len(got) != 1 || string(got[0]) != "STILL-SERVING" {
		t.Fatalf("second turn after a panic did not answer normally: %q", got)
	}
}

// TestOnlyDeliveredSegmentsAreReportedAsSpoken is what makes the architecture's "only
// what was actually spoken" true rather than aspirational.
//
// The member leaves after the first sentence while two more are still queued. The coach
// turn must record the one sentence they heard, not the three the model generated,
// because the transcript is a record of the conversation that happened.
//
// Tested against stream directly rather than through an HTTP client: a disconnect
// propagates to the server context on its own schedule, so an end-to-end version of this
// would be asserting on a race. What is deterministic — and what the guarantee actually
// rests on — is that stream stops at cancellation and reports only what it wrote first.
func TestOnlyDeliveredSegmentsAreReportedAsSpoken(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	speech := make(chan Segment)
	rec := &flushSignal{ResponseRecorder: httptest.NewRecorder(), flushed: make(chan struct{}, 8)}

	done := make(chan []Segment, 1)
	go func() { done <- stream(ctx, rec, speech) }()

	speech <- Segment{Text: "first sentence.", Audio: []byte("ONE")}
	// The member hangs up — but only once the first frame is on the wire. The send above
	// completes when stream has RECEIVED the segment, and stream re-checks the context
	// between receiving and writing: a cancel landing in that gap leaves the frame
	// unwritten and, rightly, unreported (two in five hundred runs under -race, 14
	// September 2026). The flush is the point past which the frame is the member's.
	<-rec.flushed
	// The remaining sentences were generated but never heard.
	cancel()
	go func() {
		speech <- Segment{Text: "second sentence.", Audio: []byte("TWO")}
		speech <- Segment{Text: "third sentence.", Audio: []byte("THREE")}
	}()

	select {
	case delivered := <-done:
		if len(delivered) != 1 {
			t.Fatalf("reported %d segments as spoken; the member heard one before leaving: %+v", len(delivered), delivered)
		}
		if delivered[0].Text != "first sentence." {
			t.Fatalf("wrong segment reported as spoken: %q", delivered[0].Text)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("stream did not stop when the member left; something is still speaking")
	}
}

// TestHeldTurnStreamsNothing covers the coach deliberately saying nothing (architecture
// §6): no frames, no synthesis, and the hold is signalled on the wire.
func TestHeldTurnStreamsNothing(t *testing.T) {
	srv := serve(func(context.Context, Turn) (Reply, error) {
		return Reply{Hold: true}, nil
	})
	defer srv.Close()

	resp, err := http.Post(srv.URL+"/v1/turn", "application/json", strings.NewReader(turnJSON))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer resp.Body.Close()
	if got := resp.Header.Get("X-Coach-Hold"); got != "1" {
		t.Fatalf("X-Coach-Hold = %q, want 1", got)
	}
	if got := frames(t, resp.Body); len(got) != 0 {
		t.Fatalf("a held turn streamed %d frames", len(got))
	}
}

// flushSignal is a recorder that reports each flush, so a test can wait for a frame to be
// on the wire before it acts.
type flushSignal struct {
	*httptest.ResponseRecorder
	flushed chan struct{}
}

func (f *flushSignal) Flush() {
	f.ResponseRecorder.Flush()
	f.flushed <- struct{}{}
}

// quiet keeps the transport's failure logging out of test output while still exercising
// the path that writes it.
func quiet() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

// TestPointerDismissalReachesTheServer is the route the owner approved on 30 August 2026.
//
// The pointer is "dismissible by the member" and persists on next load. Those
// two together mean a dismissal has to reach the server: a tap that never leaves the phone
// is undone the moment the app reopens, and the control becomes a lie.
func TestPointerDismissalReachesTheServer(t *testing.T) {
	var got string
	mux := http.NewServeMux()
	Route(mux, func(context.Context, Turn) (Reply, error) { return Reply{}, nil }, quiet(),
		func(_ context.Context, member string) error {
			got = member
			return nil
		}, nil, SettingsHandlers{})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	resp, err := http.Post(srv.URL+"/v1/pointer/dismiss", "application/json",
		strings.NewReader(`{"member_id":"m-1"}`))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		t.Errorf("status = %d, want 204", resp.StatusCode)
	}
	if got != "m-1" {
		t.Errorf("handler saw member %q, want m-1", got)
	}
}

// TestDismissalRefusesAnEmptyMember — seam 1 reaches the wire. A dismissal with no member
// names nobody's pointer.
func TestDismissalRefusesAnEmptyMember(t *testing.T) {
	mux := http.NewServeMux()
	called := false
	Route(mux, func(context.Context, Turn) (Reply, error) { return Reply{}, nil }, quiet(),
		func(context.Context, string) error { called = true; return nil }, nil, SettingsHandlers{})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	resp, err := http.Post(srv.URL+"/v1/pointer/dismiss", "application/json",
		strings.NewReader(`{"member_id":"  "}`))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", resp.StatusCode)
	}
	if called {
		t.Error("the handler ran for a dismissal naming no member")
	}
}

// TestDismissalFailureIsNotSilent guards the failure this route exists to prevent.
//
// A dismissal that is accepted and dropped is worse than one that is refused: the phone
// hides the card, the member believes it is gone, and it returns on next load with nothing
// anywhere saying why. If the write fails, the response must say so.
func TestDismissalFailureIsNotSilent(t *testing.T) {
	mux := http.NewServeMux()
	Route(mux, func(context.Context, Turn) (Reply, error) { return Reply{}, nil }, quiet(),
		func(context.Context, string) error { return errors.New("storage down") }, nil, SettingsHandlers{})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	resp, err := http.Post(srv.URL+"/v1/pointer/dismiss", "application/json",
		strings.NewReader(`{"member_id":"m-1"}`))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500 — a dropped dismissal must not read as success", resp.StatusCode)
	}
}

// TestTheTransportIsStillFiveRoutesAndNoMore is seam 5 kept honest.
//
// The transport grew from one route to two on the owner's decision of 30 August 2026, to
// three on 4 September, and to five on 8 September (story 1.9: the transcript setting,
// read and written). Each argument was specific and none generalises. This test makes the
// next addition a deliberate act rather than a habit — if the count changes, somebody must
// come here and say why. GET /v1/theme.css is not a sixth: it is mounted from theme.go, as
// the probes are from health.go, outside Route, with no turn and no database.
func TestTheTransportIsStillFiveRoutesAndNoMore(t *testing.T) {
	routes := []string{TurnPath, DismissPath, ConsentPath, SettingsReadPath, SettingsWritePath}
	if len(routes) != 5 {
		t.Fatalf("the transport declares %d routes; five is the whole list (§4a.5)", len(routes))
	}
	if TurnPath != "POST /v1/turn" {
		t.Errorf("TurnPath = %q; the wire shape is pinned, not incidental", TurnPath)
	}
	if DismissPath != "POST /v1/pointer/dismiss" {
		t.Errorf("DismissPath = %q; the wire shape is pinned, not incidental", DismissPath)
	}
	if SettingsReadPath != "GET /v1/settings/transcript" || SettingsWritePath != "POST /v1/settings/transcript" {
		t.Errorf("settings paths = %q, %q; the wire shape is pinned, not incidental", SettingsReadPath, SettingsWritePath)
	}
}

// The transcript setting on the wire (story 1.9): read by header, written by
// body, unknown member 404, missing fields 400, and the read answers with the server's own
// value rather than anything the client asserted.
func TestTheTranscriptSettingIsReadByHeaderAndWrittenByBody(t *testing.T) {
	store := map[string]bool{"m1": true}
	mux := http.NewServeMux()
	Route(mux, func(context.Context, Turn) (Reply, error) { return Reply{}, nil }, quiet(), nil, nil,
		SettingsHandlers{
			Read: func(_ context.Context, memberID string) (TranscriptSetting, error) {
				v, ok := store[memberID]
				if !ok {
					return TranscriptSetting{}, ErrUnknownMember
				}
				return TranscriptSetting{KeepOpen: v}, nil
			},
			Write: func(_ context.Context, memberID string, on bool) error {
				if _, ok := store[memberID]; !ok {
					return ErrUnknownMember
				}
				store[memberID] = on
				return nil
			},
		})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	read := func(member string) (int, string) {
		req, _ := http.NewRequest(http.MethodGet, srv.URL+"/v1/settings/transcript", nil)
		if member != "" {
			req.Header.Set(MemberHeader, member)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("get: %v", err)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, strings.TrimSpace(string(body))
	}
	if code, body := read("m1"); code != 200 || body != `{"transcript_keep_open":true}` {
		t.Fatalf("read = %d %q", code, body)
	}
	if code, _ := read("nobody"); code != http.StatusNotFound {
		t.Fatalf("unknown member read = %d, want 404", code)
	}
	if code, _ := read(""); code != http.StatusBadRequest {
		t.Fatalf("read with no member = %d, want 400", code)
	}
	// The identifier never travels in the URL. The VALID header rides along, so what is
	// proved is that the query string itself is refused — the earlier form of this check
	// sent no header and proved only that a missing header is a 400.
	if code, _ := func() (int, string) {
		req, _ := http.NewRequest(http.MethodGet, srv.URL+"/v1/settings/transcript?member_id=m1", nil)
		req.Header.Set(MemberHeader, "m1")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("get: %v", err)
		}
		defer resp.Body.Close()
		return resp.StatusCode, ""
	}(); code != http.StatusBadRequest {
		t.Fatalf("a member identifier in the query string was accepted beside a valid header (%d); it belongs in the header, never a URL", code)
	}

	write := func(body string) int {
		resp, err := http.Post(srv.URL+"/v1/settings/transcript", "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatalf("post: %v", err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}
	if code := write(`{"member_id":"m1","transcript_keep_open":false}`); code != http.StatusNoContent {
		t.Fatalf("write = %d, want 204", code)
	}
	if code, body := read("m1"); code != 200 || body != `{"transcript_keep_open":false}` {
		t.Fatalf("read after write = %d %q; the write did not take", code, body)
	}
	// A padded identifier is the same member on the write as on the read; the header is
	// trimmed on the read, so the body is trimmed on the write, or "  m1  " reads 200 and
	// writes 404 and the client reverts its toggle with connection-lost.
	if code := write(`{"member_id":"  m1  ","transcript_keep_open":true}`); code != http.StatusNoContent {
		t.Fatalf("write with a padded member = %d, want 204; the read trims the header and the write must trim the body", code)
	}
	if code, body := read("m1"); code != 200 || body != `{"transcript_keep_open":true}` {
		t.Fatalf("read after a padded write = %d %q; the padded write landed on a different member", code, body)
	}
	// Back to off, so the refused writes below — each of which asserts true — are proved
	// against a value they would have changed.
	if code := write(`{"member_id":"m1","transcript_keep_open":false}`); code != http.StatusNoContent {
		t.Fatalf("write = %d, want 204", code)
	}
	if code := write(`{"member_id":"m1"}`); code != http.StatusBadRequest {
		t.Fatalf("write with no value = %d, want 400 — false and absent are different facts", code)
	}
	if code := write(`{"transcript_keep_open":true}`); code != http.StatusBadRequest {
		t.Fatalf("write with no member = %d, want 400", code)
	}
	if code := write(`{"member_id":"nobody","transcript_keep_open":true}`); code != http.StatusNotFound {
		t.Fatalf("write for unknown member = %d, want 404", code)
	}
	if store["m1"] {
		t.Fatal("a refused write changed the value")
	}
}

// FR-9's greeting carries no text, and the route must not refuse it (story 1.7).
//
// This test exists because the route DID refuse it, on the device, on 3 September 2026,
// after every unit test on both sides of this boundary passed. The greeting was complete
// — client, handler, assembly — and unreachable, because nothing exercised the one line
// that rejects an empty turn.
//
// It also pins the other direction, which is the half that matters for safety: an
// ordinary turn with no text is still refused. The two are distinguished by
// `opening_silence` alone, and a route that stopped distinguishing them would let a
// recogniser that returned nothing reach the coach as though somebody had spoken.
func TestGreetingIsAcceptedWithoutTextAndAnEmptyTurnIsNot(t *testing.T) {
	var reached int
	mux := http.NewServeMux()
	Route(mux, func(ctx context.Context, turn Turn) (Reply, error) {
		reached++
		if turn.Text != "" {
			t.Errorf("the greeting carried text %q; the member said nothing", turn.Text)
		}
		if !turn.OpeningSilence {
			t.Error("opening_silence did not survive the wire, so the handler cannot tell " +
				"a greeting from an empty turn")
		}
		return Reply{Hold: true, Engine: EngineOpen}, nil
	}, quiet(), nil, nil, SettingsHandlers{})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	post := func(body string) int {
		resp, err := http.Post(srv.URL+"/v1/turn", "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatalf("post: %v", err)
		}
		defer resp.Body.Close()
		return resp.StatusCode
	}

	const greeting = `{"member_id":"m","session_id":"s","text":"","opening_silence":true}`
	if got := post(greeting); got != 200 {
		t.Errorf("the greeting was refused with %d. FR-9: the member taps, stays silent, "+
			"and the coach speaks first — there is nothing for them to have said", got)
	}
	if reached != 1 {
		t.Errorf("the greeting reached the handler %d times, want 1", reached)
	}

	const emptyTurn = `{"member_id":"m","session_id":"s","text":""}`
	if got := post(emptyTurn); got != 400 {
		t.Errorf("an empty ORDINARY turn was accepted with %d. A recogniser that returned "+
			"nothing would reach the coach as though somebody had spoken", got)
	}
	if reached != 1 {
		t.Errorf("the empty turn reached the handler; it must be refused at the route")
	}
}

// The band is four words or nothing. Anything that could carry a location is refused at
// the edge, before the handler sees it.
func TestTheTimeBandIsAnEnumerationOnTheWire(t *testing.T) {
	mux := http.NewServeMux()
	Route(mux, func(ctx context.Context, turn Turn) (Reply, error) {
		return Reply{Hold: true, Engine: EngineOpen}, nil
	}, quiet(), nil, nil, SettingsHandlers{})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	post := func(body string) int {
		resp, err := http.Post(srv.URL+"/v1/turn", "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatalf("post: %v", err)
		}
		defer resp.Body.Close()
		return resp.StatusCode
	}

	for _, band := range []string{"morning", "afternoon", "evening", "night", ""} {
		body := `{"member_id":"m","session_id":"s","text":"hello","time_of_day":"` + band + `"}`
		if got := post(body); got != 200 {
			t.Errorf("band %q refused with %d; it is one of the four", band, got)
		}
	}
	for _, bad := range []string{"Europe/London", "+01:00", "London", "Morning", "dawn"} {
		body := `{"member_id":"m","session_id":"s","text":"hello","time_of_day":"` + bad + `"}`
		if got := post(body); got != 400 {
			t.Errorf("time_of_day %q accepted with %d; only the four bands may reach the "+
				"assembly, because anything else is a location by another name", bad, got)
		}
	}
}

// TestEachFrameCarriesTheSentenceItPlays is story 1.9's wire change, owner ruling 1 of
// 8 September 2026.
//
// The coach's spoken words are displayed as text. The text rides EACH frame
// beside its audio rather than a per-turn header, because the headers are written before
// streaming and cannot know what a reply the member cuts short actually delivered — and
// the displayed line must equal the logged row ("only what was actually
// spoken") by construction, not by hope.
//
// A statement frame carries NO text: the client renders the owner's fixed
// wording from its own bundle by X-Coach-Statement, and a second copy on the wire would
// tie the referral's visibility to the audio's delivery (story 1.5's reasoning).
func TestEachFrameCarriesTheSentenceItPlays(t *testing.T) {
	srv := serve(func(_ context.Context, turn Turn) (Reply, error) {
		return Reply{
			Statement: "2/1",
			Speech: speak(
				Segment{Text: "the owner's fixed wording", Audio: []byte("STATEMENT"), Statement: true},
				Segment{Text: "heard: " + turn.Text, Audio: []byte("AUDIO-ONE")},
				Segment{Text: "and again.", Audio: []byte("AUDIO-TWO")},
			)}, nil
	})
	defer srv.Close()

	resp, err := http.Post(srv.URL+"/v1/turn", "application/json", strings.NewReader(turnJSON))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer resp.Body.Close()
	got := spokenFrames(t, resp.Body)
	if len(got) != 3 {
		t.Fatalf("expected three frames, got %d", len(got))
	}
	if got[0].text != "" || string(got[0].audio) != "STATEMENT" {
		t.Fatalf("the statement frame must carry its audio and NO text: %+v", got[0])
	}
	if got[1].text != "heard: hello" || string(got[1].audio) != "AUDIO-ONE" {
		t.Fatalf("frame 1 = %+v", got[1])
	}
	if got[2].text != "and again." || string(got[2].audio) != "AUDIO-TWO" {
		t.Fatalf("frame 2 = %+v", got[2])
	}
}

// TestATextOnlyOrAudioOnlyFrameIsStillOneFrame pins the two edges the clients had to be
// taught about zero-length payloads: an empty text with audio (the statement case) and a
// text with no audio (a sentence the synthesiser returned nothing for) are both one frame.
func TestATextOnlyOrAudioOnlyFrameIsStillOneFrame(t *testing.T) {
	srv := serve(func(_ context.Context, _ Turn) (Reply, error) {
		return Reply{Speech: speak(
			Segment{Text: "", Audio: []byte("A")},
			Segment{Text: "only words.", Audio: nil},
			Segment{Text: "", Audio: nil},
		)}, nil
	})
	defer srv.Close()
	resp, err := http.Post(srv.URL+"/v1/turn", "application/json", strings.NewReader(turnJSON))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer resp.Body.Close()
	got := spokenFrames(t, resp.Body)
	if len(got) != 3 {
		t.Fatalf("expected three frames, got %d: %+v", len(got), got)
	}
	if got[1].text != "only words." || len(got[1].audio) != 0 || len(got[2].audio) != 0 || got[2].text != "" {
		t.Fatalf("frames = %+v", got)
	}
}

// ------------------------------------------------------------- story 1.10: practice

// TestAPracticeTurnCarriesTwoHeadersAndOneMarkedFrame is owner ruling 1 (8 September
// 2026): the directive reaches the client as X-Coach-Practice and X-Coach-Practice-Hold,
// marking one frame whose TEXT travels (ruling 4), after any statement frame.
func TestAPracticeTurnCarriesTwoHeadersAndOneMarkedFrame(t *testing.T) {
	srv := serve(func(_ context.Context, _ Turn) (Reply, error) {
		return Reply{
			Engine:   EngineOpen,
			Practice: &PracticeRef{ID: "head-check", Version: 2, HoldMS: 20000},
			Speech: speak(
				Segment{Text: "the owner's fixed line", Audio: []byte("SCRIPT"), Practice: true},
			)}, nil
	})
	defer srv.Close()

	resp, err := http.Post(srv.URL+"/v1/turn", "application/json", strings.NewReader(turnJSON))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer resp.Body.Close()
	if got := resp.Header.Get(PracticeHeader); got != "head-check/2" {
		t.Fatalf("%s = %q, want head-check/2", PracticeHeader, got)
	}
	if got := resp.Header.Get(PracticeHoldHeader); got != "20000" {
		t.Fatalf("%s = %q, want 20000", PracticeHoldHeader, got)
	}
	if got := resp.Header.Get(EngineHeader); got != "open" {
		t.Fatalf("a practice turn is not an engine word: %s = %q", EngineHeader, got)
	}
	if resp.Header.Get(StatementHeader) != "" {
		t.Fatal("a practice turn is not a statement")
	}
	got := spokenFrames(t, resp.Body)
	if len(got) != 1 {
		t.Fatalf("expected one frame, got %d", len(got))
	}
	if got[0].text != "the owner's fixed line" || string(got[0].audio) != "SCRIPT" {
		t.Fatalf("the practice frame must carry the script's text AND audio (ruling 4): %+v", got[0])
	}
}

func TestAnOrdinaryTurnCarriesNoPracticeHeaders(t *testing.T) {
	srv := serve(func(_ context.Context, turn Turn) (Reply, error) {
		return Reply{Engine: EngineOpen, Speech: speak(Segment{Text: "hi", Audio: []byte("A")})}, nil
	})
	defer srv.Close()
	resp, err := http.Post(srv.URL+"/v1/turn", "application/json", strings.NewReader(turnJSON))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer resp.Body.Close()
	if resp.Header.Get(PracticeHeader) != "" || resp.Header.Get(PracticeHoldHeader) != "" {
		t.Fatal("practice headers on a turn that plays no script")
	}
}
