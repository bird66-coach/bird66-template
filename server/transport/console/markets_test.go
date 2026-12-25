package console

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"mentor.example/server/app"
)

const (
	service = `{"name":"Example Line","phone":"555 0100","text":"","url":"","hours":"","verified_on":"2026-12-24"}`
	five    = `"risk_to_self":"1","risk_to_another":"2","medical_alcohol":"3","medical_sedative":"4","beyond_scope":"5"`
)

func TestTheMarketsRoutes(t *testing.T) {
	line := app.Service{Name: "Example Line", Phone: "555 0100", VerifiedOn: "2026-12-24"}
	for _, c := range []struct {
		body string
		want app.Change
	}{
		{`{"field":"markets","value":["US","AU"]}`, app.Change{Field: "markets", Markets: []string{"US", "AU"}}},
		{`{"field":"markets","value":[]}`, app.Change{Field: "markets", Markets: []string{}}},
		{`{"field":"crisis_resources","value":[{"country":"AU","language":"en","age_bands":["18_24"],"services":[` + service + `]}]}`,
			app.Change{Field: "crisis_resources", Resources: []app.ResourceRow{{Country: "AU", Language: "en", AgeBands: []string{"18_24"}, Services: []app.Service{line}}}}},
		{`{"field":"crisis_statements","value":[{"language":"fr",` + five + `}]}`, app.Change{Field: "crisis_statements", Statements: []app.StatementSet{
			{Language: "fr", RiskToSelf: "1", RiskToAnother: "2", MedicalAlcohol: "3", MedicalSedative: "4", BeyondScope: "5"}}}},
		{`{"field":"closures","value":[{"code":"US-TX"}]}`, app.Change{Field: "closures", Closures: []app.ClosureRow{{Code: "US-TX"}}}},
		{`{"field":"break_prompt_minutes","value":"30"}`, app.Change{Field: "break_prompt_minutes", Text: "30"}},
		{`{"field":"no_decision_turn","value":"on"}`, app.Change{Field: "no_decision_turn", Text: "on"}},
		// The write path refuses a field no table holds, so any value reaches it as nothing.
		{`{"field":"risk_level","value":"high"}`, app.Change{Field: "risk_level"}},
		{`{"field":"risk_level","value":{"a":[1]}}`, app.Change{Field: "risk_level"}},
		{`{"field":"analytics_tag"}`, app.Change{Field: "analytics_tag"}},
	} {
		mux, _, f := serverWith(t)
		if w := serve(mux, signedIn(MarketsSavePath, c.body)); w.Code != http.StatusOK || !reflect.DeepEqual(f.change, c.want) {
			t.Errorf("%s: %d, handed %#v, want %#v", c.body, w.Code, f.change, c.want)
		}
	}
	for _, body := range []string{
		`not JSON`, `[]`, `{"field":"markets","value":["US"],"decision":"enter"}`, `{"field":"markets","value":["US"]}{}`,
		`{"field":"markets"}`, `{"field":"markets","value":null}`, `{"field":"markets","value":"US"}`, `{"field":"markets","value":[1]}`,
		`{"field":"closures","value":[{"code":"US-IL","decision":"enter"}]}`, `{"field":"closures","value":["US-IL"]}`,
		`{"field":"crisis_resources","value":[{"country":"AU","operator":true}]}`,
		`{"field":"crisis_resources","value":[{"country":"AU","services":[{"name":"a","tag":"b"}]}]}`,
		`{"field":"crisis_statements","value":[{"language":"fr","signature":"x"}]}`,
		`{"field":"break_prompt_minutes","value":30}`, `{"field":"break_prompt_minutes","value":null}`, `{"field":"no_decision_turn","value":true}`,
	} {
		mux, _, f := serverWith(t)
		if w := serve(mux, signedIn(MarketsSavePath, body)); w.Code != http.StatusBadRequest || errorCode(t, w) != "bad_request" || *f.reached != 0 {
			t.Errorf("%s: %d %q, reached %d; want 400 and the write path not reached", body, w.Code, w.Body.String(), *f.reached)
		}
	}
}

// TestTheLongestListsFitTheBody sends each list at its bounds in four-byte characters, and
// holds the limit from above.
func TestTheLongestListsFitTheBody(t *testing.T) {
	const services, rows, sets = 5, 60, 20 // core's bounds, which transport does not import
	wide := func(n int) string { return strings.Repeat("𝄞", n) }
	long := `{"name":"` + wide(80) + `","phone":"` + strings.Repeat("5", 30) + `","text":"` + wide(80) + `","url":"` + strings.Repeat("a", 200) +
		`","hours":"` + wide(80) + `","verified_on":"2026-12-24"}`
	row := `{"country":"AU","language":"en","age_bands":["18_24","25_plus"],"services":[` + strings.TrimSuffix(strings.Repeat(long+",", services), ",") + `]}`
	text := wide(1000)
	set := fmt.Sprintf(`{"language":"fr","risk_to_self":%q,"risk_to_another":%[1]q,"medical_alcohol":%[1]q,"medical_sedative":%[1]q,"beyond_scope":%[1]q}`, text)
	list := func(field, row string, n int) string {
		return `{"parent":"` + strings.Repeat("a", 64) + `","field":"` + field + `","value":[` + strings.TrimSuffix(strings.Repeat(row+",", n), ",") + `]}`
	}
	for _, c := range []struct {
		body   string
		status int
	}{
		{list("crisis_resources", row, rows), http.StatusOK},
		{list("crisis_statements", set, sets), http.StatusOK},
		{list("crisis_statements", set, 27), http.StatusBadRequest},
	} {
		mux, _, f := serverWith(t)
		if w := serve(mux, signedIn(MarketsSavePath, c.body)); w.Code != c.status || (*f.reached == 0) != (c.status != http.StatusOK) {
			t.Errorf("a body of %d bytes: %d, reached %d; want %d", len(c.body), w.Code, *f.reached, c.status)
		}
	}
}

func TestTheMarketsReadAnswersTheTabsKeys(t *testing.T) {
	mux, _, f := serverWith(t)
	read := func() (string, map[string]any) {
		t.Helper()
		w := serve(mux, signedIn(MarketsPath, ""))
		var got map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || w.Code != http.StatusOK || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%d %q, %v", w.Code, w.Body.String(), err)
		}
		return w.Body.String(), got
	}
	if raw, got := read(); len(got) != 20 || strings.Contains(raw, "null") {
		t.Errorf("an empty read has %d keys, want 20 and no null: %s", len(got), raw)
	}
	f.safety = app.Safety{
		RevisionID: "r1", Markets: []app.Market{{Country: "FR", Lacks: "18_24", Language: "fr", Closed: true}}, Covered: []string{"US"},
		Statements: []app.Statements{{StatementSet: app.StatementSet{Language: "fr", RiskToSelf: "Un."}, NeedsKey: true}},
		Closures:   []app.Closed{{Code: "US-IL", AlreadyClosed: true, Profiles: []string{"teaching_profile"}}},
		Options:    []app.Option{{ID: "strict", Value: "on", Default: "on", Reason: "Why."}}, Floor: []app.FloorItem{{ID: "tags", Reason: "None."}},
		Refused: []app.RefusedList{{Field: "closures", Detail: "row 1: x"}}, BreakPrompt: app.Number{Value: 30, Least: 5, Most: 60, Default: 60},
	}
	_, got := read()
	for key, want := range map[string]any{
		"revision_id": "r1", "covered": []any{"US"},
		"markets": []any{map[string]any{"country": "FR", "covered": false, "lacks": "18_24", "language": "fr", "closed": true}},
		"crisis_statements": []any{map[string]any{"language": "fr", "risk_to_self": "Un.", "risk_to_another": "", "medical_alcohol": "",
			"medical_sedative": "", "beyond_scope": "", "needs_key": true}},
		"closures": []any{map[string]any{"code": "US-IL", "already_closed": true, "profiles": []any{"teaching_profile"}, "citations": []any{}}},
		"options":  []any{map[string]any{"id": "strict", "field": "", "value": "on", "default": "on", "words": []any{}, "reason": "Why."}},
		"floor":    []any{map[string]any{"id": "tags", "reason": "None."}}, "refused": []any{map[string]any{"field": "closures", "detail": "row 1: x"}},
		"break_prompt_minutes": map[string]any{"value": 30.0, "least": 5.0, "most": 60.0, "default": 60.0},
	} {
		if !reflect.DeepEqual(got[key], want) {
			t.Errorf("%s is %v, want %v", key, got[key], want)
		}
	}
	for err, code := range map[error]string{app.ErrStore: "store_unavailable", app.ErrChecksUnavailable: "checks_unavailable"} {
		f.err = err
		if w := serve(mux, signedIn(MarketsPath, "")); w.Code != http.StatusServiceUnavailable || errorCode(t, w) != code {
			t.Errorf("%v: %d %q", err, w.Code, w.Body.String())
		}
	}
}
