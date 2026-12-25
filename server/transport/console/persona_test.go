package console

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"mentor.example/server/app"
)

func TestThePersonaRoutes(t *testing.T) {
	mux, _, f := serverWith(t)
	limits := app.PersonaLimits{Persona: 3, Manner: 4, Rationale: 5}
	wantLimits := map[string]any{"persona": 3.0, "manner": 4.0, "rationale": 5.0}
	for _, c := range []struct {
		read app.Persona
		want map[string]any
	}{
		{app.Persona{Limits: limits}, map[string]any{"revision_id": "", "persona": "", "manner": "", "rationale": "", "limits": wantLimits}},
		{app.Persona{RevisionID: "r1", PersonaTexts: app.PersonaTexts{Persona: "p", Manner: "m", Rationale: "r"}, Limits: limits},
			map[string]any{"revision_id": "r1", "persona": "p", "manner": "m", "rationale": "r", "limits": wantLimits}},
	} {
		f.persona = c.read
		w := serve(mux, signedIn(PersonaPath, ""))
		var got map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || w.Code != http.StatusOK || !reflect.DeepEqual(got, c.want) || w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("the read answered %d %v, %v; want %v", w.Code, got, err, c.want)
		}
	}
	f.err = app.ErrStore
	if w := serve(mux, signedIn(PersonaPath, "")); w.Code != http.StatusServiceUnavailable || errorCode(t, w) != "store_unavailable" {
		t.Errorf("a read the store failed answered %d %s", w.Code, w.Body.String())
	}

	// A save hands the three texts on together, as they were typed.
	mux, _, f = serverWith(t)
	w := serve(mux, signedIn(PersonaSavePath, `{"parent":"r1","persona":"You are\nplain. ","manner":"","rationale":"why"}`))
	want := app.Change{Field: "persona", Persona: &app.PersonaTexts{Persona: "You are\nplain. ", Rationale: "why"}}
	if w.Code != http.StatusOK || !reflect.DeepEqual(f.change, want) || f.parent != "r1" || f.author != (app.Author{Kind: "operator", ID: "op0001"}) {
		t.Errorf("%d, handed %+v on %q by %+v", w.Code, f.change, f.parent, f.author)
	}
	if got := strings.TrimSpace(w.Body.String()); got != `{"revision_id":"r2","unchanged":false}` {
		t.Errorf("the save answered %s", got)
	}

	// One text missing, null or of another type is no save at all.
	for _, body := range []string{
		`not JSON`, `{}`,
		`{"parent":"","manner":"m","rationale":"r"}`, `{"parent":"","persona":"p","rationale":"r"}`, `{"parent":"","persona":"p","manner":"m"}`,
		`{"parent":"","persona":null,"manner":"m","rationale":"r"}`, `{"parent":"","persona":"p","manner":null,"rationale":"r"}`,
		`{"parent":"","persona":"p","manner":"m","rationale":null}`, `{"parent":"","persona":["p"],"manner":"m","rationale":"r"}`,
	} {
		mux, _, f := serverWith(t)
		if w := serve(mux, signedIn(PersonaSavePath, body)); w.Code != http.StatusBadRequest || errorCode(t, w) != "bad_request" || *f.reached != 0 {
			t.Errorf("%s: %d %q, reached %d; want 400 and the write path not reached", body, w.Code, w.Body.String(), *f.reached)
		}
	}

	// A refusal's findings keep the field each names, and an invalid text its own.
	f.err = &app.Refusal{Findings: []app.Finding{{Field: "manner", Passage: "p", Rule: "CCR-30", Statement: "s"}}}
	if w := serve(mux, signedIn(PersonaSavePath, `{"parent":"","persona":"p","manner":"m","rationale":"r"}`)); w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), `"field":"manner"`) {
		t.Errorf("a refusal answered %d %s", w.Code, w.Body.String())
	}

	// The three longest texts, of four-byte characters, fit the body limit.
	mux, _, f = serverWith(t)
	long := func(n int) string { return strings.Repeat("\U0001F33F", n) }
	p := app.PersonaTexts{Persona: long(4000), Manner: long(4000), Rationale: long(2000)}
	body, err := json.Marshal(map[string]string{"parent": strings.Repeat("a", 64), "persona": p.Persona, "manner": p.Manner, "rationale": p.Rationale})
	if err != nil {
		t.Fatal(err)
	}
	if w := serve(mux, signedIn(PersonaSavePath, string(body))); w.Code != http.StatusOK || f.change.Persona == nil || *f.change.Persona != p {
		t.Errorf("the three longest texts, %d bytes in all: %d %s", len(body), w.Code, w.Body.String())
	}
}
