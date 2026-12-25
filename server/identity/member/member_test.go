package member

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"mentor.example/server/identity"
	"mentor.example/server/identity/member/membertest"
	storemember "mentor.example/server/storage/member"
)

const (
	origin = "https://app.example.test"
	host   = "app.example.test"
	alice  = "alice@example.test"
	ip     = "192.0.2.1"
)

var errPlanted = errors.New("planted")

type mail struct{ to, subject, body string }

func (m mail) code() string { return strings.TrimSuffix(strings.Fields(m.body)[4], ".") }

// world is a door with a clock the test sets, a store and a relay it holds.
type world struct {
	*Service
	store *membertest.Store
	log   *bytes.Buffer

	full bool // nobody new may sign up

	mu    sync.Mutex
	now   time.Time
	mails []mail
	relay func(context.Context) error // what the relay does; nil accepts
}

func open(t *testing.T) *world {
	t.Helper()
	w := &world{
		store: membertest.New(),
		log:   &bytes.Buffer{}, now: time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC),
	}
	s, err := New(w.store, w.sender, Settings{
		Origin: origin, RPID: host, Ready: func() error { return nil }, Open: func() bool { return true },
		SignUpOpen: func() bool { return !w.full },
		Log:        slog.New(slog.NewTextHandler(w.log, nil)), Now: w.clock,
	})
	if err != nil {
		t.Fatal(err)
	}
	s.pause = func(time.Duration, <-chan struct{}) {}
	w.Service = s
	return w
}

func (w *world) clock() time.Time {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.now
}

func (w *world) pass(d time.Duration) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.now = w.now.Add(d)
}

func (w *world) sender(ctx context.Context, to, subject, body string) error {
	w.mu.Lock()
	w.mails = append(w.mails, mail{to, subject, body})
	relay := w.relay
	w.mu.Unlock()
	if relay != nil {
		return relay(ctx)
	}
	return nil
}

// ask asks for a code, waits for the sends to end, and returns the challenge and the mails
// that went out for it.
func (w *world) ask(t *testing.T, email, ip, previous string) (string, []mail) {
	t.Helper()
	w.mu.Lock()
	before := len(w.mails)
	w.mu.Unlock()
	id, err := w.AskCode(t.Context(), email, ip, previous)
	if err != nil {
		t.Fatalf("asking for %s from %s: %v", email, ip, err)
	}
	w.running.Wait()
	w.mu.Lock()
	defer w.mu.Unlock()
	return id, append([]mail(nil), w.mails[before:]...)
}

// coded asks and returns the challenge and its code.
func (w *world) coded(t *testing.T, email string) (string, string) {
	t.Helper()
	id, sent := w.ask(t, email, ip, "")
	if len(sent) != 1 || sent[0].to != email {
		t.Fatalf("asking for %s sent %+v", email, sent)
	}
	return id, sent[0].code()
}

// other is a code that is not code.
func other(code string) string {
	if code == "000000" {
		return "000001"
	}
	return "000000"
}

func (w *world) verify(t *testing.T, held, code string, want error) string {
	t.Helper()
	token, err := w.VerifyCode(t.Context(), held, code, ip)
	if !errors.Is(err, want) || (err == nil) != (token != "") {
		t.Fatalf("VerifyCode: %q, %v; want %v", token, err, want)
	}
	return token
}

func TestTheMail(t *testing.T) {
	w := open(t)
	_, sent := w.ask(t, alice, ip, "")
	if len(sent) != 1 {
		t.Fatalf("%d mails", len(sent))
	}
	want := mail{alice, "Your sign-in code", "Your sign-in code is " + sent[0].code() + ".\n\nIt works once, for ten minutes, in the browser that asked for it. " +
		"If you did not ask for a code, ignore this message: nobody is signed in without it.\n"}
	if sent[0] != want || !sixDigits.MatchString(sent[0].code()) {
		t.Errorf("the mail is %+v, want %+v", sent[0], want)
	}
}

func TestTheAnswerIsTheSameForEveryAddress(t *testing.T) {
	w := open(t)
	w.store.Rows["known@example.test"] = "m"
	for i := range 5 {
		w.ask(t, "used@example.test", "198.51.100."+strconv.Itoa(i), "")
	}
	seen := map[string]bool{}
	previous := ""
	for _, email := range []string{"known@example.test", "unknown@example.test", "used@example.test", "used@example.test", "known@example.test"} {
		id, err := w.AskCode(t.Context(), email, ip, previous)
		if err != nil || len(id) != 26 || seen[id] {
			t.Errorf("%s: %q, %v; want a new challenge and no error", email, id, err)
		}
		seen[id], previous = true, id
	}
	w.running.Wait()
	if w.store.Calls != 0 {
		t.Errorf("asking for a code ran %d statements, want none", w.store.Calls)
	}
}

// TestWhatRefusesEveryAddressAlike: a door that is not ready or not open says so whoever
// asks, before anything is counted.
func TestWhatRefusesEveryAddressAlike(t *testing.T) {
	w := open(t)
	ready, isOpen := error(nil), true
	w.settings.Ready, w.settings.Open = func() error { return ready }, func() bool { return isOpen }
	held, code := w.coded(t, alice)
	for _, c := range []struct {
		ready error
		open  bool
		want  error
	}{{errPlanted, true, ErrNotReady}, {errPlanted, false, ErrNotReady}, {nil, false, ErrClosed}} {
		ready, isOpen = c.ready, c.open
		for range 100 {
			if _, err := w.AskCode(t.Context(), alice, ip, held); !errors.Is(err, c.want) {
				t.Fatalf("AskCode: %v, want %v", err, c.want)
			}
		}
		// A record withdrawn between the code and the sign-in stops it.
		w.verify(t, held, code, c.want)
	}
	ready, isOpen = nil, true
	w.verify(t, held, code, nil)
}

func TestACodeNeverMailedNeverSignsIn(t *testing.T) {
	w := open(t)
	// The source gives three codes in turn, so a code that was made and not mailed is one of
	// them, and so is what a wrong attempt is compared with.
	few, next := []string{"000001", "000002", "000003"}, 0
	w.digits = func(int) (string, error) { next++; return few[next%len(few)], nil }
	w.decoy = few[0]

	var mailed string
	for range 5 {
		mailed, _ = w.ask(t, alice, ip, "")
	}
	bare, sent := w.ask(t, alice, "198.51.100.1", "")
	if len(sent) != 0 {
		t.Fatalf("a sixth mail went out: %+v", sent)
	}
	if !strings.Contains(w.log.String(), "reason=address_limit") {
		t.Error("the log does not say why no mail went")
	}
	a, b := w.challenges[mailed], w.challenges[bare]
	if a.expires != b.expires || a.attempts != b.attempts || a.login != b.login || b.code != "" {
		t.Errorf("the challenge with no code differs: %+v and %+v", a, b)
	}
	// Step for step, wrong codes on the one and any codes on the other answer alike.
	for i, want := range []error{ErrCodeWrong, ErrCodeWrong, ErrCodeWrong, ErrCodeWrong, ErrCodeSpent, ErrCodeGone} {
		w.verify(t, mailed, "999999", want)
		w.verify(t, bare, few[i%len(few)], want)
	}
	if w.store.Calls != 0 {
		t.Error("a code that was never mailed reached the store")
	}
	// The same, for a challenge left until it expires.
	bare, _ = w.ask(t, alice, "198.51.100.1", "")
	w.pass(CodeLifetime)
	w.verify(t, bare, few[0], ErrCodeGone)
}

func TestTheAddressShape(t *testing.T) {
	for given, want := range map[string]string{
		alice:                      alice,
		"  Alice@Example.Test \n":  alice,
		"o'neil+a@mail.example":    "o'neil+a@mail.example",
		"a.b%c_d-e@mail.example":   "a.b%c_d-e@mail.example",
		"!#$&*/=?^`{|}~@m.example": "!#$&*/=?^`{|}~@m.example",
		strings.Repeat("a", 254-len("@mail.example")) + "@mail.example": strings.Repeat("a", 254-len("@mail.example")) + "@mail.example",
	} {
		if got, ok := loginIdentifier(given); !ok || string(got) != want {
			t.Errorf("%q: %q, %v; want %q", given, got, ok, want)
		}
	}
	for _, bad := range []string{
		"", "alice", "@example.test", "alice@", "alice@example", "a@b.example,c@d.example", "a@b.example c@d.example", "a@b@c.example",
		"Alice <alice@example.test>", "<alice@example.test>", `"a b"@example.test`, "a b@example.test", "a(b)@example.test",
		"alice@example.test\nBcc: x@example.test", "alice\n@example.test", "alice@example.test\r\nx", "alice@example\n.test",
		".alice@example.test", "alice.@example.test", "a..b@example.test", "alice@-example.test", "alice@example..test", "alice@[192.0.2.1]",
		"alicé@example.test", "\u212aate@example.test", "alice@ex\u0430mple.test",
		strings.Repeat("a", 255-len("@mail.example")) + "@mail.example",
	} {
		if got, ok := loginIdentifier(bad); ok {
			t.Errorf("%q was taken as %q", bad, got)
		}
	}
	w := open(t)
	if _, err := w.AskCode(t.Context(), "nobody", ip, ""); !errors.Is(err, ErrBadAddress) {
		t.Errorf("AskCode with no address: %v", err)
	}
}

func TestACodeAllowsFiveAttempts(t *testing.T) {
	w := open(t)
	held, code := w.coded(t, alice)
	for range 4 {
		w.verify(t, held, other(code), ErrCodeWrong)
	}
	// What is not six digits is no attempt.
	for _, stray := range []string{"", "12345", "1234567", "12345a", "123 456", "１２３４５６"} {
		w.verify(t, held, stray, ErrBadCode)
	}
	w.verify(t, held, " "+code+" ", nil)

	held, code = w.coded(t, alice)
	for range 4 {
		w.verify(t, held, other(code), ErrCodeWrong)
	}
	w.verify(t, held, other(code), ErrCodeSpent)
	w.verify(t, held, code, ErrCodeGone)

	held, code = w.coded(t, alice)
	got := map[error]int{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	start := make(chan struct{})
	for range 50 {
		wg.Go(func() {
			<-start
			_, err := w.VerifyCode(context.Background(), held, other(code), ip)
			mu.Lock()
			defer mu.Unlock()
			got[err]++
		})
	}
	close(start)
	wg.Wait()
	if want := map[error]int{ErrCodeWrong: 4, ErrCodeSpent: 1, ErrCodeGone: 45}; !maps.Equal(got, want) {
		t.Errorf("fifty wrong codes at once: %v, want %v", got, want)
	}
}

func TestACodeBelongsToItsBrowser(t *testing.T) {
	w := open(t)
	one, codeOne := w.coded(t, alice)
	two, codeTwo := w.coded(t, alice)
	for codeOne == codeTwo {
		two, codeTwo = w.coded(t, alice)
	}
	for range 4 {
		w.verify(t, two, codeOne, ErrCodeWrong)
	}
	w.verify(t, two, codeOne, ErrCodeSpent)
	w.verify(t, "", codeOne, ErrCodeGone)
	w.verify(t, "nobody's", codeOne, ErrCodeGone)
	w.verify(t, one, codeOne, nil)
}

func TestACodeIsUsedOnce(t *testing.T) {
	w := open(t)
	held, code := w.coded(t, alice)
	hold := make(chan struct{})
	w.store.Set(func(f *membertest.Store) { f.Hold = hold })
	results := make(chan error, 20)
	for range 20 {
		go func() {
			_, err := w.VerifyCode(context.Background(), held, code, ip)
			results <- err
		}()
	}
	<-w.store.Entered
	for i := range 19 {
		select {
		case err := <-results:
			if !errors.Is(err, ErrBusy) {
				t.Errorf("an attempt beside one with the store: %v, want ErrBusy", err)
			}
		case <-w.store.Entered:
			t.Fatalf("a second attempt reached the store, after %d refusals", i)
		}
	}
	w.store.Set(func(f *membertest.Store) { f.Hold = nil })
	close(hold)
	if err := <-results; err != nil {
		t.Errorf("the attempt with the store: %v, want a token", err)
	}
	w.verify(t, held, code, ErrCodeGone)

	held, code = w.coded(t, alice)
	w.pass(CodeLifetime - time.Second)
	replaced, replacedCode := held, code
	held, sent := w.ask(t, alice, ip, replaced)
	w.verify(t, replaced, replacedCode, ErrCodeGone)
	w.pass(CodeLifetime)
	w.verify(t, held, sent[0].code(), ErrCodeGone)

	// A new code asked for while a right one is with the store is not undone by its failure.
	w.pass(time.Hour)
	held, code = w.coded(t, alice)
	hold = make(chan struct{})
	w.store.Set(func(f *membertest.Store) { f.Hold, f.Err = hold, errPlanted })
	go func() {
		_, err := w.VerifyCode(context.Background(), held, code, ip)
		results <- err
	}()
	<-w.store.Entered
	newer, sent := w.ask(t, alice, ip, held)
	w.store.Set(func(f *membertest.Store) { f.Hold = nil })
	close(hold)
	if err := <-results; !errors.Is(err, ErrUnavailable) {
		t.Errorf("the attempt whose store fails: %v", err)
	}
	w.store.Set(func(f *membertest.Store) { f.Err = nil })
	w.verify(t, held, code, ErrCodeGone)
	w.verify(t, newer, sent[0].code(), nil)
}

func TestALostRaceUsesTheRowThatIsThere(t *testing.T) {
	w := open(t)
	const theirs = storemember.MemberID("theirs")
	w.store.Lose = theirs
	held, code := w.coded(t, alice)
	se, err := w.Check(t.Context(), w.verify(t, held, code, nil))
	if err != nil || se.Member != theirs {
		t.Errorf("the token names %q, %v; want the row that is there, %q", se.Member, err, theirs)
	}
}

func TestThereIsRoomForSoMany(t *testing.T) {
	t.Run("challenges", func(t *testing.T) {
		w := open(t)
		for i := range MaxChallenges {
			w.challenges[strconv.Itoa(i)] = &challenge{expires: w.now.Add(CodeLifetime)}
		}
		if _, err := w.AskCode(t.Context(), alice, ip, ""); !errors.Is(err, ErrBusy) {
			t.Errorf("one challenge too many: %v, want ErrBusy", err)
		}
		// A browser that already holds one takes its own place again.
		w.ask(t, alice, ip, "7")
		w.pass(CodeLifetime)
		w.ask(t, alice, ip, "")
	})
	t.Run("sends", func(t *testing.T) {
		w := open(t)
		for range 5 {
			w.ask(t, "used@example.test", "198.51.100.1", "")
		}
		// The relay hangs, and so does whatever holds a place without a mail.
		free := make(chan struct{})
		atRelay := make(chan struct{}, SendsAtOnce+SendsWaiting)
		w.relay = func(context.Context) error { atRelay <- struct{}{}; <-free; return nil }
		w.pause = func(time.Duration, <-chan struct{}) { atRelay <- struct{}{}; <-free }
		for i := range SendsAtOnce + SendsWaiting {
			email := fmt.Sprintf("m%d@example.test", i)
			if i%2 == 0 {
				email = "used@example.test"
			}
			if _, err := w.AskCode(t.Context(), email, fmt.Sprintf("ip%d", i), ""); err != nil {
				t.Fatalf("send %d: %v", i+1, err)
			}
		}
		for range SendsAtOnce {
			<-atRelay
		}
		held, _ := w.AskCode(t.Context(), alice, ip, "")
		for _, email := range []string{alice, "used@example.test"} {
			if _, err := w.AskCode(t.Context(), email, ip, held); !errors.Is(err, ErrBusy) {
				t.Errorf("the 109th send, for %s: %v, want ErrBusy", email, err)
			}
		}
		if len(atRelay) != 0 {
			t.Errorf("more than %d are with the relay at once", SendsAtOnce)
		}
		close(free)
		w.running.Wait()
		w.relay, w.pause = nil, func(time.Duration, <-chan struct{}) {}
		w.ask(t, alice, ip, "")
	})
}

func TestAFailedStoreLeavesTheCode(t *testing.T) {
	w := open(t)
	held, code := w.coded(t, alice)
	w.store.Err = errPlanted
	for range 10 {
		w.verify(t, held, code, ErrUnavailable)
	}
	if strings.Contains(w.log.String(), "planted") {
		t.Error("the store's error is in the log")
	}
	w.store.Err = nil
	w.verify(t, held, code, nil)
}

func TestTheLimitsOfDecision7(t *testing.T) {
	t.Run("codes by address", func(t *testing.T) {
		w := open(t)
		goes := func(want bool) {
			t.Helper()
			if _, sent := w.ask(t, alice, ip, ""); (len(sent) == 1) != want {
				t.Fatalf("a mail went: %v, want %v", len(sent) == 1, want)
			}
		}
		for range 5 {
			goes(true)
		}
		goes(false)
		w.pass(time.Hour - time.Second)
		goes(false)
		w.pass(time.Second)
		for range 5 { // the sixth to the tenth of the day
			goes(true)
		}
		goes(false)
		w.pass(time.Hour)
		goes(false) // the hour is free and the day is not
		w.pass(22 * time.Hour)
		goes(true) // the first five are a day old
	})
	t.Run("codes by internet address", func(t *testing.T) {
		w := open(t)
		for i := range 60 {
			w.ask(t, fmt.Sprintf("m%d@example.test", i), ip, "")
		}
		if _, err := w.AskCode(t.Context(), alice, ip, ""); !errors.Is(err, ErrTooMany) {
			t.Errorf("the 61st: %v, want ErrTooMany", err)
		}
		w.ask(t, alice, "192.0.2.2", "")
		w.pass(time.Hour)
		w.ask(t, alice, ip, "")
	})
	t.Run("attempts by internet address", func(t *testing.T) {
		w := open(t)
		held, code := w.coded(t, alice)
		for range 100 {
			w.verify(t, "nobody's", "000000", ErrCodeGone)
		}
		w.verify(t, held, code, ErrTooMany)
		if _, err := w.VerifyCode(t.Context(), held, code, "192.0.2.2"); err != nil {
			t.Errorf("from another address: %v", err)
		}
		w.pass(time.Hour)
		w.verify(t, "nobody's", "000000", ErrCodeGone)
	})
	t.Run("new members by internet address", func(t *testing.T) {
		w := open(t)
		join := func(email string) (string, string) {
			t.Helper()
			// Asked for from other addresses, so that only the sign-ups meet their limit.
			id, sent := w.ask(t, email, "from "+email, "")
			return id, sent[0].code()
		}
		for i := range 50 {
			held, code := join(fmt.Sprintf("m%d@example.test", i))
			w.verify(t, held, code, nil)
		}
		held, code := join(alice)
		w.verify(t, held, code, ErrTooMany)
		w.verify(t, held, code, ErrTooMany) // the challenge is as it was
		// A member who has a row is not a new one.
		again, sent := w.ask(t, "m1@example.test", "another", "")
		w.verify(t, again, sent[0].code(), nil)
		if _, err := w.VerifyCode(t.Context(), held, code, "192.0.2.2"); err != nil {
			t.Errorf("from another address: %v", err)
		}
		w.pass(time.Hour)
		held, code = join("bob@example.test")
		w.verify(t, held, code, nil)
	})
}

func TestAFailedSendCounts(t *testing.T) {
	w := open(t)
	w.relay = func(context.Context) error { return errPlanted }
	for range 5 {
		if _, sent := w.ask(t, alice, ip, ""); len(sent) != 1 {
			t.Fatal("a mail was not tried")
		}
	}
	held, code := w.challenges, w.mails[4].code()
	if len(held) != 5 {
		t.Fatalf("%d challenges", len(held))
	}
	if _, sent := w.ask(t, alice, ip, ""); len(sent) != 0 {
		t.Error("five sends that failed did not use up the hour")
	}
	if n := strings.Count(w.log.String(), "reason=relay_failed"); n != 5 {
		t.Errorf("the log has %d failed sends, want five", n)
	}
	if out := w.log.String(); strings.Contains(out, "planted") || strings.Contains(out, "alice") || strings.Contains(out, code) {
		t.Errorf("the log holds what the relay said, the address or the code:\n%s", out)
	}

	w.relay = func(context.Context) error { panic("alice@example.test") }
	if _, sent := w.ask(t, "bob@example.test", ip, ""); len(sent) != 1 {
		t.Fatal("no mail was tried")
	}
	if out := w.log.String(); !strings.Contains(out, "reason=panic") || strings.Contains(out, "alice") {
		t.Errorf("a panic in the sender is not logged as one:\n%s", out)
	}
	w.relay = nil
	w.ask(t, "carol@example.test", ip, "")
	if w.jobs != 0 || len(w.Service.relay) != 0 {
		t.Errorf("%d jobs and %d places held after every send has ended", w.jobs, len(w.Service.relay))
	}
}

func TestAStopWaitsForASendInHand(t *testing.T) {
	w := open(t)
	inHand, free := make(chan struct{}), make(chan struct{})
	w.relay = func(context.Context) error { close(inHand); <-free; return nil }
	asking, gone := context.WithCancel(t.Context())
	if _, err := w.AskCode(asking, alice, ip, ""); err != nil {
		t.Fatal(err)
	}
	<-inHand
	gone() // the request has ended, and its mail has not
	stopped := make(chan struct{})
	go func() { w.Close(context.Background()); close(stopped) }()
	<-w.closed
	select {
	case <-stopped:
		t.Fatal("the stop did not wait for the send in hand")
	default:
	}
	if _, err := w.AskCode(t.Context(), alice, ip, ""); !errors.Is(err, ErrNotReady) {
		t.Errorf("a code asked for while stopping: %v, want ErrNotReady", err)
	}
	close(free)
	<-stopped
	if !strings.Contains(w.log.String(), "sign-in code sent") {
		t.Error("the send in hand did not end")
	}

	// A relay that hangs is given up when the shutdown's time is, and an empty job at once.
	w = open(t)
	ended := make(chan error, 1)
	inHand = make(chan struct{})
	w.relay = func(ctx context.Context) error { close(inHand); <-ctx.Done(); ended <- ctx.Err(); return ctx.Err() }
	if _, err := w.AskCode(t.Context(), alice, ip, ""); err != nil {
		t.Fatal(err)
	}
	<-inHand
	over, cancel := context.WithCancel(context.Background())
	cancel()
	w.Close(over)
	if err := <-ended; !errors.Is(err, context.Canceled) {
		t.Errorf("the hanging send ended with %v", err)
	}
	w = open(t)
	w.pause = pause
	w.lastSend.Store(int64(time.Hour))
	w.sendsByAddress = identity.NewLimiter(identity.Rule{Max: 0, Window: time.Hour})
	if _, err := w.AskCode(t.Context(), alice, ip, ""); err != nil {
		t.Fatal(err)
	}
	w.Close(context.Background())
}
