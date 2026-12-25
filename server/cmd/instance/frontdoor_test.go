package main

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"maps"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"mentor.example/server/app"
	"mentor.example/server/config"
	"mentor.example/server/core"
	memberhttp "mentor.example/server/transport/member"
)

// shown is what the app is told of a front door.
type shown struct {
	Status, Step, Version, Body, Purpose string
	Number, Total                        int
}

func (b *browser) sheet(pattern, body string) shown {
	b.m.t.Helper()
	w := b.do(pattern, body)
	var s shown
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &s) != nil {
		b.m.t.Fatalf("%s %s: %d %s", pattern, body, w.Code, w.Body.String())
	}
	return s
}

func pressing(s shown) string {
	return fmt.Sprintf(`{"step":%q,"version":%q,"attested":%v}`, s.Step, s.Version, s.Step == "suitability")
}

// walk passes every sheet that is left, and names them.
func (b *browser) walk() []string {
	b.m.t.Helper()
	var steps []string
	for s := b.sheet(memberhttp.FrontDoorPath, ""); s.Status != "passed"; s = b.sheet(memberhttp.FrontDoorPassPath, pressing(s)) {
		if steps = append(steps, s.Step); len(steps) > 4 {
			b.m.t.Fatalf("the front door does not end: %v", steps)
		}
	}
	return steps
}

// column is every value a query gives, as text, in its order.
func (m *members) column(query string) []string {
	m.t.Helper()
	rows, err := m.super.QueryContext(m.t.Context(), query)
	if err != nil {
		m.t.Fatal(err)
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			m.t.Fatal(err)
		}
		out = append(out, v)
	}
	if err := rows.Err(); err != nil {
		m.t.Fatal(err)
	}
	return out
}

func TestAMemberPassesTheFrontDoor(t *testing.T) {
	m := openMembers(t, slog.New(slog.DiscardHandler))
	now := withTheRelay
	m.served.Set(now)
	b := m.browser("192.0.2.1")
	b.signIn("alice@example.test")
	before := m.counts()

	if got, want := b.walk(), []string{"disclosure", "terms", "adults_only", "suitability"}; !slices.Equal(got, want) {
		t.Errorf("the sheets were %v, want %v", got, want)
	}
	const events = `SELECT event_type || ' ' || coalesce(modality, '-') FROM event_log ORDER BY chain_seq`
	if got, want := m.column(events), []string{"disclosure text", "terms -", "attestation -"}; !slices.Equal(got, want) {
		t.Errorf("the events are %v, want %v", got, want)
	}
	if got := m.column(`SELECT DISTINCT (e.pseudonym = m.pseudonym)::text FROM event_log e, member m`); !slices.Equal(got, []string{"true"}) {
		t.Errorf("not every event is under the member's own pseudonym: %v", got)
	}
	// The consent record is under its key's pseudonym, which is not the member's, at the
	// terms event's version; and the key is held to the period from today.
	if got := m.column(`SELECT concat_ws(' ', c.consent_kind, c.consent_pseudonym = k.consent_pseudonym, c.consent_pseudonym <> m.pseudonym,
		c.version = (SELECT version FROM event_log WHERE event_type = 'terms'), k.login_identifier = m.login_identifier)
		FROM consent_record c, consent_key k, member m`); !slices.Equal(got, []string{"member_terms t t t t"}) {
		t.Errorf("the consent record and its key: %v", got)
	}
	until := []string{time.Now().UTC().AddDate(0, 0, retentionDays).Format(time.DateOnly), time.Now().UTC().Add(-time.Minute).AddDate(0, 0, retentionDays).Format(time.DateOnly)}
	if got := m.column(`SELECT retention_date::text FROM consent_key`); len(got) != 1 || !slices.Contains(until, got[0]) {
		t.Errorf("the key is held to %v, want one of %v", got, until)
	}
	want := maps.Clone(before)
	want["event_log"] += 3
	want["consent_record"]++
	want["consent_key"]++
	got := m.counts()
	for _, table := range []string{"event_log", "consent_record", "consent_key", "member"} {
		if got[table] != want[table] {
			t.Errorf("%s holds %d, want %d", table, got[table], want[table])
		}
	}

	// Each new text asks for its own sheet again, and for no other.
	for _, c := range []struct {
		name   string
		change func(*core.MemberDocuments)
		asks   []string
	}{
		{"new terms", func(d *core.MemberDocuments) { d.Terms = "Be kinder to the mentor." }, []string{"terms"}},
		{"a new intended purpose", func(d *core.MemberDocuments) { d.Purpose = "A place to rehearse." }, []string{"terms"}},
		{"a new suitability statement", func(d *core.MemberDocuments) { d.Suitability = "Not for a crisis." }, []string{"suitability"}},
		{"a new privacy notice", func(d *core.MemberDocuments) { d.PrivacyNotice = "We keep less." }, nil},
	} {
		c.change(&now.Documents)
		m.served.Set(now)
		if got := b.walk(); !slices.Equal(got, c.asks) {
			t.Errorf("%s asks for %v, want %v", c.name, got, c.asks)
		}
		if got := b.walk(); got != nil {
			t.Errorf("%s, once passed, still asks for %v", c.name, got)
		}
	}
	if got := m.counts(); got["consent_key"] != before["consent_key"]+3 {
		t.Errorf("three acceptances hold %d keys", got["consent_key"]-before["consent_key"])
	}
}

func TestDecliningLeavesNothingMore(t *testing.T) {
	m := openMembers(t, slog.New(slog.DiscardHandler))
	m.served.Set(withTheRelay)
	for i, step := range []string{"disclosure", "terms", "adults_only", "suitability"} {
		b := m.browser(fmt.Sprintf("192.0.2.%d", i+1))
		b.signIn(fmt.Sprintf("member-%d@example.test", i))
		s := b.sheet(memberhttp.FrontDoorPath, "")
		for s.Step != step {
			s = b.sheet(memberhttp.FrontDoorPassPath, pressing(s))
		}
		before := m.counts()
		b.want(memberhttp.FrontDoorDeclinePath, `{"step":"`+step+`"}`, http.StatusNoContent, "")
		if after := m.counts(); !reflect.DeepEqual(after, before) {
			t.Errorf("declining %s left %v after %v", step, after, before)
		}
		if s := b.sheet(memberhttp.FrontDoorPath, ""); s.Step != "disclosure" || s.Number != 1 || s.Total != 4 {
			t.Errorf("after declining %s the member sees %+v, want the first sheet", step, s)
		}
	}
}

func TestSignUpIsRefusedWithoutARetentionPeriod(t *testing.T) {
	for _, c := range []struct {
		days, status, rows int
		answer             string
	}{
		{0, http.StatusServiceUnavailable, 0, errorIs("sign_up_closed")},
		{retentionDays, http.StatusOK, 1, signedIn},
	} {
		m := openWith(t, slog.New(slog.DiscardHandler), config.Config{
			Console:              config.ConsoleConfig{Origin: consoleOrigin, Host: consoleHost, RPID: consoleHost, OperatorEmail: operatorAddress, Mail: config.MailConfig{Host: relayHost}},
			App:                  config.AppConfig{Origin: appOrigin, Host: appHost, RPID: appHost, ClientIPHeader: "X-Real-IP"},
			ConsentRetentionDays: c.days,
		}, nil)
		m.served.Set(withTheRelay)
		b := m.browser("192.0.2.1")
		b.want(memberhttp.StatePath, "", http.StatusOK, fmt.Sprintf(`{"open":true,"provider":"","sign_up":%v,"signed_in":false}`, c.days > 0))
		b.ask("alice@example.test")
		b.want(memberhttp.VerifyPath, typing((<-m.posts).code), c.status, c.answer)
		if got := m.counts()["member"]; got != c.rows {
			t.Errorf("with %d days there are %d members, want %d", c.days, got, c.rows)
		}
	}
}

func TestLogScanTheFrontDoor(t *testing.T) {
	var out safeBuffer
	m := openMembers(t, newLogger(&out, slog.LevelDebug))
	b := m.browser("198.51.100.7")
	m.side.follow(t.Context()) // nothing is served
	m.served.Set(withTheRelay)
	for range 2 { // the second look has nothing new to say
		m.side.follow(t.Context())
	}
	email := strings.ToLower(planted["email"]) + "@example.test"
	b.signIn(email)
	secrets := []string{email, b.ip, b.subject()}

	// A sheet declined, one out of date, one unread, and then all of them passed.
	first := b.sheet(memberhttp.FrontDoorPath, "")
	b.want(memberhttp.FrontDoorDeclinePath, `{"step":"disclosure"}`, http.StatusNoContent, "")
	b.want(memberhttp.FrontDoorPassPath, `{"step":"disclosure","version":"`+email+`"}`, http.StatusConflict, errorIs("front_door_moved"))
	b.want(memberhttp.FrontDoorPassPath, `{"step":"`+email+`"}`, http.StatusBadRequest, errorIs("bad_request"))
	b.walk()

	// A new snapshot that lacks the notice, and the member asking of it.
	fewer := withTheRelay
	fewer.RevisionID, fewer.Documents.PrivacyNotice = "another", ""
	m.served.Set(fewer)
	m.side.follow(t.Context())
	b.want(memberhttp.FrontDoorPath, "", http.StatusServiceUnavailable, errorIs("front_door_closed"))

	secrets = append(secrets, first.Version)
	secrets = append(secrets, m.column(`SELECT pseudonym FROM member UNION SELECT consent_pseudonym FROM consent_key
		UNION SELECT version FROM event_log UNION SELECT version FROM consent_record`)...)
	if len(secrets) < 8 {
		t.Fatalf("only %d values are looked for", len(secrets))
	}
	secrets = append(secrets, withTheRelay.Documents.Terms, withTheRelay.Documents.Purpose, withTheRelay.Documents.Suitability)

	text := out.String()
	for line, times := range map[string]int{
		`msg="front door step recorded" step=disclosure` + "\n":                             1,
		`msg="front door step recorded" step=terms` + "\n":                                  1,
		`msg="front door step recorded" step=suitability` + "\n":                            1,
		`msg="front door step recorded"`:                                                    3,
		`msg="front door declined" step=disclosure` + "\n":                                  1,
		`msg="front door refused" reason=front_door_moved`:                                  1,
		`msg="front door refused" reason=bad_request`:                                       1,
		`msg="front door refused" reason=front_door_closed`:                                 1,
		`msg="member sign-up open"`:                                                         1,
		`msg="member sign-up closed"`:                                                       2,
		`msg="member sign-up closed" missing="[profile purpose terms privacy suitability]"`: 1,
		`msg="member sign-up closed" missing=[privacy]`:                                     1,
		"message withheld": 0,
	} {
		if got := strings.Count(text, line); got != times {
			t.Errorf("%d lines hold %q, want %d", got, line, times)
		}
	}
	found := leaked(text)
	for _, v := range secrets {
		if v == "" || strings.Contains(strings.ToLower(text), strings.ToLower(v)) {
			found = append(found, v)
		}
	}
	if len(found) > 0 {
		t.Errorf("the front door's log holds %q:\n%s", found, text)
	}
}

// TestTheOverviewSaysWhetherAnybodyMaySignUp holds the two rows to the variable and to what is
// served, with an app and without one.
func TestTheOverviewSaysWhetherAnybodyMaySignUp(t *testing.T) {
	m := openMembers(t, slog.New(slog.DiscardHandler))
	read := func(state signUpState) string {
		t.Helper()
		o := overviewOf(&packState{}, false, noState, notServed, noDraft, state)(t.Context())
		raw, err := json.Marshal(map[string]any{"days": o.ConsentRetentionDays, "sign_up": o.SignUp})
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	for _, c := range []struct {
		name string
		side *memberSide
		days int
		set  app.Snapshot
		want string
	}{
		{"nothing served", m.side, retentionDays, app.Snapshot{}, `{"days":30,"sign_up":{"open":false,"missing":["profile","purpose","terms","privacy","suitability"]}}`},
		{"all there", m.side, retentionDays, withTheRelay, `{"days":30,"sign_up":{"open":true,"missing":[]}}`},
		{"no app", nil, retentionDays, withTheRelay, `{"days":30,"sign_up":null}`},
		{"no app and no period", nil, 0, withTheRelay, `{"days":0,"sign_up":null}`},
	} {
		m.served.Set(c.set)
		if got := read(c.side.signUpState(config.Config{ConsentRetentionDays: c.days})); got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
	}
}
