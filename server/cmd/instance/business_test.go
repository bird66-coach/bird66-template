package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"mentor.example/server/app"
	"mentor.example/server/config"
	"mentor.example/server/core"
	"mentor.example/server/infra/extract/extracttest"
	"mentor.example/server/storage/console"
	"mentor.example/server/storage/roles"
	"mentor.example/server/storage/secret"
	consolehttp "mentor.example/server/transport/console"
)

// plantedWriter is a write path whose every save is refused with a finding that quotes the
// planted words. An upload's names its document and quotes its file, as one of a document does.
type plantedWriter struct{}

func (plantedWriter) Save(_ context.Context, _ app.Author, _ string, c app.Change) (app.Saved, error) {
	if c.Document != nil {
		return app.Saved{}, &app.Refusal{Findings: []app.Finding{
			{Field: "document", Label: c.Document.Name, Passage: string(c.Document.Data), Rule: "CCR-24", Statement: "The rule, stated."},
		}}
	}
	if c.Persona != nil {
		refusal := &app.Refusal{}
		for _, text := range core.Persona(*c.Persona).Texts() {
			refusal.Findings = append(refusal.Findings, app.Finding{Field: text.Field, Passage: text.Text, Rule: "CCR-13", Statement: "The rule, stated."})
		}
		return app.Saved{}, refusal
	}
	if p := c.Processor; p != nil && p.Record != nil {
		return app.Saved{}, &app.Refusal{Findings: []app.Finding{
			{Field: "name", Passage: p.Record.Name + " " + p.Record.TermsVersion + " " + p.Host, Rule: "CCR-10", Statement: "The rule, stated."},
		}}
	}
	return app.Saved{}, &app.Refusal{More: 1, Findings: []app.Finding{
		{Field: c.Field, Passage: planted["words"], Rule: "CCR-10", Statement: "The rule, stated."},
		{Field: c.Field, Passage: c.Text, Rule: "CCR-11", Statement: "The rule, stated."},
	}}
}
func (plantedWriter) Business(context.Context) (app.Business, error)        { return app.Business{}, nil }
func (plantedWriter) Image(context.Context, string) (string, []byte, error) { return "", nil, nil }
func (plantedWriter) Safety(context.Context) (app.Safety, error)            { return app.Safety{}, nil }
func (plantedWriter) DraftStylesheet(context.Context) (string, error)       { return "", nil }
func (plantedWriter) Knowledge(context.Context) (app.Knowledge, error)      { return app.Knowledge{}, nil }
func (plantedWriter) DocumentText(context.Context, string) (string, bool, error) {
	return "", false, nil
}
func (plantedWriter) Persona(context.Context) (app.Persona, error) { return app.Persona{}, nil }

func consolePost(h http.Handler, path, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, "https://"+consoleHost+path, strings.NewReader(body))
	r.Header.Set("Origin", consoleOrigin)
	r.Header.Set("Content-Type", "application/json")
	r.AddCookie(&http.Cookie{Name: consolehttp.SessionCookie, Value: planted["cookie"]})
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestLogScanPath7ARefusedDraft(t *testing.T) {
	var out safeBuffer
	mux := http.NewServeMux()
	consolehttp.Register(mux, consolehttp.Settings{
		Host: consoleHost, Origin: consoleOrigin, Door: plantedDoor{}, Log: newLogger(&out, slog.LevelDebug),
		Overview: overviewOf(&packState{}, false, noState, notServed, noDraft, signUpState{}), Write: plantedWriter{},
	})
	w := consolePost(mux, "/v1/console/business", `{"parent":"","field":"tagline","value":"`+planted["body"]+`"}`)
	if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), planted["words"]) || !strings.Contains(w.Body.String(), planted["body"]) {
		t.Fatalf("path 7 control: the answer does not quote the plants: %d %s", w.Code, w.Body.String())
	}
	if !strings.Contains(out.String(), `msg="draft refused" field=tagline findings=3`) {
		t.Fatalf("path 7 control: the refused draft's line is missing:\n%s", out.String())
	}
	w = consolePost(mux, "/v1/console/knowledge", `{"parent":"","name":"`+planted["words"]+`","data":"`+
		base64.StdEncoding.EncodeToString([]byte(planted["body"]))+`"}`)
	if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), planted["words"]) || !strings.Contains(w.Body.String(), planted["body"]) {
		t.Fatalf("path 7 control: the upload's answer does not quote the plants: %d %s", w.Code, w.Body.String())
	}
	if !strings.Contains(out.String(), `msg="draft refused" field=document_add findings=1`) {
		t.Fatalf("path 7 control: the refused upload's line is missing:\n%s", out.String())
	}
	if found := leaked(out.String()); len(found) > 0 {
		t.Errorf("path 7: a refused draft wrote %q:\n%s", found, out.String())
	}

	// A refused record: its name, its host and its terms version stay out too.
	w = consolePost(mux, "/v1/console/processors", `{"parent":"","field":"processor_terms","value":{"role":"mail_relay","vendor":"","host":"`+planted["host"]+
		`","record":{"name":"`+planted["name"]+`","terms_version":"`+planted["terms_version"]+`","training":"","human_access":"","dpa":"","retention":""}}}`)
	if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), planted["name"]+" "+planted["terms_version"]+" "+planted["host"]) {
		t.Fatalf("path 7 control: the answer does not quote the record: %d %s", w.Code, w.Body.String())
	}
	if !strings.Contains(out.String(), `msg="draft refused" field=processor_terms findings=1`) {
		t.Fatalf("path 7 control: the refused record's line is missing:\n%s", out.String())
	}
	if found := leaked(out.String()); len(found) > 0 {
		t.Errorf("path 7: a refused record wrote %q:\n%s", found, out.String())
	}
}

// TestLogScanPath7ARefusedPersona is path 7 with the three texts of a persona, each a plant of
// its own: the line names the save's field and the count, and nothing of any text.
func TestLogScanPath7ARefusedPersona(t *testing.T) {
	var out safeBuffer
	mux := http.NewServeMux()
	consolehttp.Register(mux, consolehttp.Settings{
		Host: consoleHost, Origin: consoleOrigin, Door: plantedDoor{}, Log: newLogger(&out, slog.LevelDebug),
		Overview: overviewOf(&packState{}, false, noState, notServed, noDraft, signUpState{}), Write: plantedWriter{},
	})
	texts := []string{planted["words"], planted["body"], planted["nonce"]}
	body, err := json.Marshal(map[string]string{"parent": "", "persona": texts[0], "manner": texts[1], "rationale": texts[2]})
	if err != nil {
		t.Fatal(err)
	}
	w := consolePost(mux, "/v1/console/persona", string(body))
	for _, text := range texts {
		if text == "" || w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), text) {
			t.Fatalf("path 7 control: the answer does not quote %q: %d %s", text, w.Code, w.Body.String())
		}
	}
	if !strings.Contains(out.String(), `msg="draft refused" field=persona findings=3`) {
		t.Fatalf("path 7 control: the refused persona's line is missing:\n%s", out.String())
	}
	if found := leaked(out.String()); len(found) > 0 {
		t.Errorf("path 7: a refused persona wrote %q:\n%s", found, out.String())
	}
}

// draftDoor is plantedDoor with a session whose operator is of the shape the schema holds.
type draftDoor struct{ plantedDoor }

func (draftDoor) Session(string) (string, bool) { return "abcdefghijklmnopqrstuvwxyz", true }

func TestADraftSaveLeavesTheServedStylesheet(t *testing.T) {
	_, base, prefix, superURL, schema := migrated(t)
	secrets := secret.Secrets{Current: []byte("INSTANCE-DRAFT-TEST-0001-xxxxxxxxxxxxxxxx")}
	runMigrator(t, superURL, schema, prefix, secrets)
	pools, err := roles.Open(base, prefix, secrets)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pools.Close() })
	term := func(name string) []core.LexiconTerm {
		return []core.LexiconTerm{{Term: name, Profiles: []string{"core", "teaching_profile"}}}
	}
	lexicon, err := core.NewLexicon([]core.LexiconList{
		{ID: "professional", Rule: "CCR-10", Terms: term("diagnose")},
		{ID: "outcome", Rule: "CCR-11", Terms: term("reduce anxiety")},
		{ID: "condition", Rule: "CCR-24", Terms: term("depression")},
		{ID: "approval", Rule: "CCR-12", Terms: term("clinically proven")},
		{ID: "option", Rule: "CCR-12", OperatorOption: true, Terms: term("endorsed")},
	})
	if err != nil {
		t.Fatal(err)
	}
	quiet := newLogger(io.Discard, slog.LevelError)
	held := lexicon
	cfg := config.Config{Console: config.ConsoleConfig{Origin: consoleOrigin, Host: consoleHost,
		Mail: config.MailConfig{Host: "smtp.mail.example"}}}
	store, ps, checks := console.New(pools.DB(roles.Console)), loadPack(goodPack(t), quiet), func() *core.CompiledLexicon { return held }
	pub := newPublishing(context.Background(), always, cfg, "", store, ps, &app.Served{}, checks, noIdentity, time.Now, quiet)
	h := routes(cfg, draftDoor{}, nil, store, ps, checks, pub, false, func() error { return nil }, time.Now, quiet)
	read := func(host, path string) string {
		t.Helper()
		r := httptest.NewRequest(http.MethodGet, "https://"+host+path, nil)
		if host == consoleHost {
			r.AddCookie(&http.Cookie{Name: consolehttp.SessionCookie, Value: planted["cookie"]})
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != http.StatusOK {
			t.Fatalf("%s on %s: %d %s", path, host, w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	const member = "app.example.test"
	before := read(member, "/v1/theme.css")

	w := consolePost(h, "/v1/console/business", `{"parent":"","field":"colours","value":{"bg":"#ffffff"}}`)
	var saved struct {
		RevisionID string `json:"revision_id"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &saved); err != nil || w.Code != http.StatusOK || len(saved.RevisionID) != 64 {
		t.Fatalf("the save answered %d %s", w.Code, w.Body.String())
	}
	if got := read(consoleHost, "/v1/console/theme.css"); !strings.Contains(got, "--bg:#ffffff;") {
		t.Errorf("the console's stylesheet after the save is %q", got)
	}
	if got := read(member, "/v1/theme.css"); got != before || got != "" {
		t.Errorf("the member stylesheet went from %q to %q on a draft", before, got)
	}

	// Nor does a drafted profile reach the front door, which has none until a snapshot is
	// served: teaching is not assumed there.
	w = consolePost(h, "/v1/console/business", `{"parent":"`+saved.RevisionID+`","field":"profile","value":"teaching_profile"}`)
	if err := json.Unmarshal(w.Body.Bytes(), &saved); err != nil || w.Code != http.StatusOK {
		t.Fatalf("the profile's save answered %d %s", w.Code, w.Body.String())
	}
	if got := read(consoleHost, "/v1/console/business"); !strings.Contains(got, `"profile":"teaching_profile"`) {
		t.Errorf("the console's read after the save is %s", got)
	}
	if got, chosen := pub.publisher.Served.Profile(); chosen || got != (core.ProfileSetting{}) {
		t.Errorf("a drafted profile is served as %+v, chosen %v", got, chosen)
	}

	// The knowledge base is wired: a file is read and kept, and the room is that of the
	// model the draft names, here the default.
	w = consolePost(h, "/v1/console/knowledge", `{"parent":"`+saved.RevisionID+`","name":"Course notes","data":"`+
		base64.StdEncoding.EncodeToString(extracttest.PDF("Members read one short page."))+`"}`)
	if err := json.Unmarshal(w.Body.Bytes(), &saved); err != nil || w.Code != http.StatusOK {
		t.Fatalf("the upload answered %d %s", w.Code, w.Body.String())
	}
	if got := read(consoleHost, "/v1/console/knowledge"); !strings.Contains(got, `"name":"Course notes","words":9}`) ||
		!strings.Contains(got, `"budget_words":277500,"over_budget":false,"model_known":true`) {
		t.Errorf("the knowledge base reads %s", got)
	}
	// A record complete in the draft is read as that, for the relay the configuration names,
	// and the relay is not served until the record is.
	w = consolePost(h, "/v1/console/processors", `{"parent":"`+saved.RevisionID+`","field":"processor_terms","value":{"role":"mail_relay","vendor":"",`+
		`"host":"mail.example","record":{"name":"Example Mail","terms_version":"v1","training":"off","human_access":"none","dpa":"2026-01-01","retention":""}}}`)
	if err := json.Unmarshal(w.Body.Bytes(), &saved); err != nil || w.Code != http.StatusOK {
		t.Fatalf("the record's save answered %d %s", w.Code, w.Body.String())
	}
	relay := func(served, label string) {
		t.Helper()
		if got := read(consoleHost, "/v1/console/processors"); !strings.Contains(got, `"host":"smtp.mail.example","in_use":true,"record":{"name":"Example Mail"`) ||
			!strings.Contains(got, `"record_host":"mail.example","draft":{"may_serve":true,"missing":[]},"served":`+served+`,"label":"`+label+`"`) {
			t.Errorf("the read of the relay is %s; want served %s and %s", got, served, label)
		}
	}
	relay(`{"may_serve":false,"missing":["record"]}`, "may_not_serve")
	pub.publisher.Served.Set(app.Snapshot{ProcessorTerms: []core.ProcessorTerms{{Party: core.Party{Role: core.RoleMailRelay, Host: "mail.example"},
		Name: "Example Mail", TermsVersion: "v1", Training: "off", HumanAccess: "none", DPA: "2026-01-01"}}})
	relay(`{"may_serve":true,"missing":[]}`, "may_serve")

	// The lexicon's function is asked at every save.
	held = nil
	w = consolePost(h, "/v1/console/business", `{"parent":"`+saved.RevisionID+`","field":"name","value":"Example Studio"}`)
	if w.Code != http.StatusServiceUnavailable || !strings.Contains(w.Body.String(), "checks_unavailable") {
		t.Errorf("a save with no lexicon answered %d %s", w.Code, w.Body.String())
	}
}

func TestTheWriterHasALexiconExactlyWhenThePackCompiles(t *testing.T) {
	quiet := newLogger(io.Discard, slog.LevelError)
	ps := loadPack(goodPack(t), quiet)
	if ps.err != nil {
		t.Fatal(ps.err)
	}
	_, err := core.NewLexicon(ps.pack.Lexicon)
	if err != nil && !errors.Is(err, core.ErrLexicon) {
		t.Fatal(err)
	}
	switch compiles, held := err == nil, ps.lexicon() != nil; {
	case compiles && !held:
		t.Error("the tree's pack now compiles, and the write path is still handed no lexicon, so every save on a running instance " +
			"answers 503 checks_unavailable. Compile the pack's lists inside loadPack (main.go), which makes the pack state " +
			"(Story 3.1's task B1), and have (*packState).lexicon return what it holds. Nothing in this test changes.")
	case !compiles && held:
		t.Errorf("the write path is handed a lexicon for a pack whose lists do not compile: %v", err)
	}
	for name, loader := range refusedPacks(t) {
		if loadPack(loader, quiet).lexicon() != nil {
			t.Errorf("%s: a refused pack has a lexicon", name)
		}
	}
}
