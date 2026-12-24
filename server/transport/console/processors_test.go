package console

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"mentor.example/server/app"
)

func TestTheProcessorsRoutes(t *testing.T) {
	mux, _, f := serverWith(t)
	read := func() map[string]any {
		t.Helper()
		w := serve(mux, signedIn(ProcessorsPath, ""))
		var got map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || w.Code != http.StatusOK || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%d %q, %v", w.Code, w.Body.String(), err)
		}
		return got
	}
	want := map[string]any{
		"revision_id": "", "parties": []any{}, "options": []any{},
		"limits": map[string]any{"records": 0.0, "name": 0.0, "terms_version": 0.0},
	}
	if got := read(); !reflect.DeepEqual(got, want) {
		t.Errorf("an empty read is %v, want %v", got, want)
	}
	f.processors = app.Processors{
		RevisionID: "r1",
		Parties: []app.ProcessorParty{
			{Role: "model_vendor", Vendor: "anthropic", Host: "model.example", InUse: true,
				Draft: app.Standing{Missing: []string{"record"}}, Served: app.Standing{Missing: []string{"record"}}, Label: "fixtures_only"},
			{Role: "mail_relay", Host: "smtp.mail.example", RecordHost: "mail.example",
				Record: &app.ProcessorRecord{Name: "n", TermsVersion: "v", Training: "off", HumanAccess: "none", DPA: "2026-04-01", Retention: "zero"},
				Draft:  app.Standing{MayServe: true, Missing: []string{}}, Served: app.Standing{MayServe: true, Missing: []string{}}, Label: "may_serve"},
		},
		Options: []app.ProcessorOption{{Role: "model_vendor", Vendor: "openai", Training: []string{"off"}, HumanAccess: []string{"none"}, Retention: []string{}, NeedsRetention: true}},
		Limits:  app.ProcessorLimits{Records: 1, Name: 2, TermsVersion: 3},
	}
	missing := map[string]any{"may_serve": false, "missing": []any{"record"}}
	complete := map[string]any{"may_serve": true, "missing": []any{}}
	want = map[string]any{
		"revision_id": "r1",
		"parties": []any{
			map[string]any{"role": "model_vendor", "vendor": "anthropic", "host": "model.example", "in_use": true, "record": nil, "record_host": "",
				"draft": missing, "served": missing, "label": "fixtures_only"},
			map[string]any{"role": "mail_relay", "vendor": "", "host": "smtp.mail.example", "in_use": false, "record_host": "mail.example",
				"record": map[string]any{"name": "n", "terms_version": "v", "training": "off", "human_access": "none", "dpa": "2026-04-01", "retention": "zero"},
				"draft":  complete, "served": complete, "label": "may_serve"},
		},
		"options": []any{map[string]any{"role": "model_vendor", "vendor": "openai", "training": []any{"off"}, "human_access": []any{"none"},
			"retention": []any{}, "needs_retention": true}},
		"limits": map[string]any{"records": 1.0, "name": 2.0, "terms_version": 3.0},
	}
	if got := read(); !reflect.DeepEqual(got, want) {
		t.Errorf("the read is %v, want %v", got, want)
	}

	const record = `{"name":"n","terms_version":"v","training":"t","human_access":"h","dpa":"d","retention":"r"}`
	save := func(record string) string {
		return `{"parent":"r1","field":"processor_terms","value":{"role":"mail_relay","vendor":"x","host":"mail.example","record":` + record + `}}`
	}
	for _, c := range []struct {
		record string
		want   *app.ProcessorRecord
	}{
		{record, &app.ProcessorRecord{Name: "n", TermsVersion: "v", Training: "t", HumanAccess: "h", DPA: "d", Retention: "r"}},
		{"null", nil},
	} {
		w := serve(mux, signedIn(ProcessorsSavePath, save(c.record)))
		want := app.Change{Field: "processor_terms", Processor: &app.ProcessorChange{Role: "mail_relay", Vendor: "x", Host: "mail.example", Record: c.want}}
		if w.Code != http.StatusOK || !reflect.DeepEqual(f.change, want) || f.parent != "r1" || f.author != (app.Author{Kind: "operator", ID: "op0001"}) {
			t.Errorf("%s: %d %s, handed %+v on %q by %+v", c.record, w.Code, w.Body.String(), f.change.Processor, f.parent, f.author)
		}
	}
	f.err = &app.Invalid{Field: "dpa", Reason: "day_in_future"}
	if w := serve(mux, signedIn(ProcessorsSavePath, save(record))); w.Code != http.StatusUnprocessableEntity ||
		strings.TrimSpace(w.Body.String()) != `{"error":"invalid","field":"dpa","reason":"day_in_future"}` {
		t.Errorf("an invalid part: %d %s", w.Code, w.Body.String())
	}
	f.err = app.ErrStore
	if w := serve(mux, signedIn(ProcessorsPath, "")); w.Code != http.StatusServiceUnavailable || errorCode(t, w) != "store_unavailable" {
		t.Errorf("the read with the store down: %d %s", w.Code, w.Body.String())
	}
	f.err = nil

	good := save(record)
	swap := func(old, with string) string {
		t.Helper()
		if !strings.Contains(good, old) {
			t.Fatalf("the good body does not hold %s", old)
		}
		return strings.Replace(good, old, with, 1)
	}
	*f.reached = 0
	for name, body := range map[string]string{
		"not JSON":                       `x`,
		"null":                           `null`,
		"a list":                         `[]`,
		"an unknown key":                 swap(`"parent"`, `"more":"","parent"`),
		"a missing key":                  swap(`"parent":"r1",`, ``),
		"a parent that is null":          swap(`"parent":"r1"`, `"parent":null`),
		"a value that is a text":         `{"parent":"r1","field":"processor_terms","value":"x"}`,
		"a value that is null":           `{"parent":"r1","field":"processor_terms","value":null}`,
		"an unknown key in the value":    swap(`"role"`, `"in_use":"","role"`),
		"a missing key in the value":     swap(`"vendor":"x",`, ``),
		"no record in the value":         swap(`,"record":`+record, ``),
		"a key in capitals":              swap(`"vendor"`, `"Vendor"`),
		"a host that is a number":        swap(`"mail.example"`, `7`),
		"a record that is a text":        save(`"x"`),
		"a record that is empty":         save(`{}`),
		"an unknown key in the record":   swap(`"name"`, `"more":"","name"`),
		"a missing key in the record":    swap(`"dpa":"d",`, ``),
		"another key in a missing one's": swap(`"dpa"`, `"day"`),
		"a null in the record":           swap(`"dpa":"d"`, `"dpa":null`),
	} {
		if w := serve(mux, signedIn(ProcessorsSavePath, body)); w.Code != http.StatusBadRequest || errorCode(t, w) != "bad_request" || *f.reached != 0 {
			t.Errorf("%s: %d %s, reached %d; want 400 and the write path not reached", name, w.Code, w.Body.String(), *f.reached)
		}
	}
}
