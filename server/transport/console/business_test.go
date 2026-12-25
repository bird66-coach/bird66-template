package console

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"mentor.example/server/app"
)

// signedIn is a well-formed request for a route, with a live session and, when body is not
// empty, that body.
func signedIn(pattern, body string) *http.Request {
	r := request(pattern)
	if body != "" {
		fresh := httptest.NewRequest(r.Method, r.URL.String(), strings.NewReader(body))
		fresh.Header = r.Header
		r = fresh
	}
	r.AddCookie(&http.Cookie{Name: SessionCookie, Value: live})
	return r
}

func TestARefusalCarriesItsFindings(t *testing.T) {
	refusal := &app.Refusal{More: 1, Findings: []app.Finding{
		{Field: "tagline", Passage: "A \"quoted\" <claim>.", Rule: "CCR-10", Statement: "The rule, stated."},
		{Field: "tagline", Rule: "modal-token", Statement: "Never stored.", Withheld: true},
	}}
	wantRefusal := map[string]any{"error": "refused", "more": 1.0, "findings": []any{
		map[string]any{"field": "tagline", "label": "", "passage": "A \"quoted\" <claim>.", "rule": "CCR-10", "statement": "The rule, stated.", "withheld": false},
		map[string]any{"field": "tagline", "label": "", "passage": "", "rule": "modal-token", "statement": "Never stored.", "withheld": true},
	}}
	// A refused profile lists every passage: more than twelve pass through whole.
	whole := &app.Refusal{}
	var wantWhole []any
	for i := range 15 {
		passage := strings.Repeat("a", i+1)
		whole.Findings = append(whole.Findings, app.Finding{Field: "name", Passage: passage, Rule: "CCR-11", Statement: "s"})
		wantWhole = append(wantWhole, map[string]any{"field": "name", "label": "", "passage": passage, "rule": "CCR-11", "statement": "s", "withheld": false})
	}
	refusal.Findings = append(refusal.Findings, app.Finding{Field: "document", Label: "Course notes", Passage: "p", Rule: "CCR-24", Statement: "s"})
	wantRefusal["findings"] = append(wantRefusal["findings"].([]any),
		map[string]any{"field": "document", "label": "Course notes", "passage": "p", "rule": "CCR-24", "statement": "s", "withheld": false})
	const value, image = `{"parent":"r1","field":"tagline","value":"x"}`, `{"parent":"r1","field":"logo","data":"YQ=="}`
	const removal = `{"parent":"r1","document":"` + kept + `"}`
	for _, c := range []struct {
		name   string
		err    error
		status int
		want   map[string]any
	}{
		{"a save", nil, 200, map[string]any{"revision_id": "r2", "unchanged": false}},
		{"a refusal", refusal, 422, wantRefusal},
		{"a refused profile", whole, 422, map[string]any{"error": "refused", "more": 0.0, "findings": wantWhole}},
		{"an invalid value", &app.Invalid{Field: "tagline", Reason: "too_long"}, 422, map[string]any{"error": "invalid", "field": "tagline", "reason": "too_long"}},
		{"an invalid row", &app.Invalid{Field: "markets", Reason: "not_a_country", Row: 2}, 422, map[string]any{"error": "invalid", "field": "markets", "reason": "not_a_country", "row": 2.0}},
		{"a moved draft", app.ErrDraftMoved, 409, map[string]any{"error": "draft_moved"}},
		{"no room", &app.Invalid{Field: "document_add", Reason: "over_budget", Size: 12, Room: 0}, 422, map[string]any{"error": "invalid", "field": "document_add", "reason": "over_budget", "size": 12.0, "room": 0.0}},
		{"a file being read", app.ErrBusy, 503, map[string]any{"error": "busy"}},
		{"no lexicon", app.ErrChecksUnavailable, 503, map[string]any{"error": "checks_unavailable"}},
		{"a store failure", app.ErrStore, 503, map[string]any{"error": "store_unavailable"}},
		{"any other failure", errors.New("x"), 503, map[string]any{"error": "store_unavailable"}},
	} {
		for pattern, body := range map[string]string{BusinessSavePath: value, ImageSavePath: image, DocumentRemovePath: removal} {
			mux, _, f := serverWith(t)
			f.err = c.err
			w := serve(mux, signedIn(pattern, body))
			var got map[string]any
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if w.Code != c.status || !reflect.DeepEqual(got, c.want) || w.Header().Get("Cache-Control") != "no-store" {
				t.Errorf("%s on %s: %d %v, want %d %v", c.name, pattern, w.Code, got, c.status, c.want)
			}
			if f.author != (app.Author{Kind: "operator", ID: "op0001"}) || f.parent != "r1" {
				t.Errorf("%s on %s: the write path was handed %+v on %q", c.name, pattern, f.author, f.parent)
			}
		}
	}
}

func TestASaveFillsTheChangeByTheValuesType(t *testing.T) {
	for _, c := range []struct {
		pattern, body string
		want          app.Change
	}{
		{BusinessSavePath, `{"field":"name","value": "Example Studio"}`, app.Change{Field: "name", Text: "Example Studio"}},
		{BusinessSavePath, `{"field":"name","value":""}`, app.Change{Field: "name"}},
		{BusinessSavePath, `{"field":"colours","value": {"bg":"#ffffff"}}`, app.Change{Field: "colours", Colours: map[string]string{"bg": "#ffffff"}}},
		{BusinessSavePath, `{"field":"colours","value":{}}`, app.Change{Field: "colours", Colours: map[string]string{}}},
		{ImageSavePath, `{"field":"logo","data":"YSBwbmc="}`, app.Change{Field: "logo", Image: []byte("a png")}},
		{ImageSavePath, `{"field":"logo","data":""}`, app.Change{Field: "logo", Image: []byte{}}},
	} {
		mux, _, f := serverWith(t)
		if w := serve(mux, signedIn(c.pattern, c.body)); w.Code != http.StatusOK || !reflect.DeepEqual(f.change, c.want) {
			t.Errorf("%s: %d, handed %#v, want %#v", c.body, w.Code, f.change, c.want)
		}
	}
	for pattern, bodies := range map[string][]string{
		BusinessSavePath: {
			`not JSON`, `[]`, `{"field":"name"}`, `{"field":"name","value":null}`, `{"field":"name","value":1}`,
			`{"field":"name","value":true}`, `{"field":"name","value":["x"]}`, `{"field":"colours","value":{"bg":1}}`,
			`{"field":1,"value":"x"}`,
		},
		ImageSavePath: {
			`not JSON`, `{"field":"logo"}`, `{"field":"logo","data":null}`, `{"field":"logo","data":1}`,
			`{"field":"logo","data":"not base64"}`, `{"field":"logo","data":"YQ"}`, `{"field":"logo","data":{}}`,
		},
	} {
		for _, body := range bodies {
			mux, _, f := serverWith(t)
			if w := serve(mux, signedIn(pattern, body)); w.Code != http.StatusBadRequest || errorCode(t, w) != "bad_request" || *f.reached != 0 {
				t.Errorf("%s: %d %q, reached %d; want 400 and the write path not reached", body, w.Code, w.Body.String(), *f.reached)
			}
		}
	}
}

func TestTheReadAnswersTheTabsKeys(t *testing.T) {
	mux, _, f := serverWith(t)
	f.read = app.Business{LogoLimits: app.Limits{Bytes: 1, Side: 2}, BackdropLimits: app.Limits{Bytes: 3, Side: 4}}
	for range 28 {
		f.read.Defaults = append(f.read.Defaults, app.Role{Name: "bg", Ground: "light", Value: "#fdf9f1"})
	}
	read := func() map[string]any {
		t.Helper()
		w := serve(mux, signedIn(BusinessPath, ""))
		var got map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || w.Code != http.StatusOK {
			t.Fatalf("%d %q, %v", w.Code, w.Body.String(), err)
		}
		return got
	}
	defaults := make([]any, 28)
	for i := range defaults {
		defaults[i] = map[string]any{"role": "bg", "ground": "light", "value": "#fdf9f1"}
	}
	want := map[string]any{
		"revision_id": "", "name": "", "tagline": "", "domain": "", "intended_purpose": "",
		"colours": map[string]any{}, "logo": false, "backdrop": false, "profile": "", "course_position": "", "defaults": defaults, "host": host,
		"limits": map[string]any{"logo": map[string]any{"bytes": 1.0, "side": 2.0}, "backdrop": map[string]any{"bytes": 3.0, "side": 4.0}},
		"documents": map[string]any{
			"member_terms":          map[string]any{"text": "", "default": "", "version": ""},
			"privacy_notice":        map[string]any{"text": "", "default": "", "version": ""},
			"suitability_statement": map[string]any{"text": "", "default": "", "version": ""},
		},
	}
	if len(want) != 14 {
		t.Fatalf("%d keys are wanted, not fourteen", len(want))
	}
	if got := read(); !reflect.DeepEqual(got, want) {
		t.Errorf("an empty read is %v, want %v", got, want)
	}
	f.read.RevisionID, f.read.Name, f.read.Tagline, f.read.Domain, f.read.IntendedPurpose = "r1", "n", "t", "d", "p"
	f.read.Colours, f.read.Logo, f.read.Backdrop = map[string]string{"bg": "#ffffff"}, true, true
	want["revision_id"], want["name"], want["tagline"], want["domain"], want["intended_purpose"] = "r1", "n", "t", "d", "p"
	want["colours"], want["logo"], want["backdrop"] = map[string]any{"bg": "#ffffff"}, true, true
	f.read.Profile, f.read.CoursePosition = "teaching_profile", "hidden"
	want["profile"], want["course_position"] = "teaching_profile", "hidden"
	f.read.Documents = app.MemberDocuments{Terms: "t", PrivacyNotice: "p", Suitability: "s", TermsDefault: "td", PrivacyNoticeDefault: "pd",
		SuitabilityDefault: "sd", TermsVersion: "tv", SuitabilityVersion: "sv"}
	want["documents"] = map[string]any{
		"member_terms":          map[string]any{"text": "t", "default": "td", "version": "tv"},
		"privacy_notice":        map[string]any{"text": "p", "default": "pd", "version": ""},
		"suitability_statement": map[string]any{"text": "s", "default": "sd", "version": "sv"},
	}
	if got := read(); !reflect.DeepEqual(got, want) {
		t.Errorf("the read is %v, want %v", got, want)
	}
}

func TestTheImageRouteAnswersTheStoredBytes(t *testing.T) {
	mux, _, f := serverWith(t)
	w := serve(mux, signedIn(ImagePath, ""))
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "image/png" || w.Body.String() != "a png" || w.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("the logo: %d %q %q", w.Code, w.Header().Get("Content-Type"), w.Body.String())
	}
	for _, name := range []string{"backdrop", "a.js"} {
		r := httptest.NewRequest(http.MethodGet, "https://"+host+"/v1/console/business/image/"+name, nil)
		r.AddCookie(&http.Cookie{Name: SessionCookie, Value: live})
		if w := serve(mux, r); w.Code != http.StatusNotFound || errorCode(t, w) != "not_found" {
			t.Errorf("%s: %d %q, want 404 not_found", name, w.Code, w.Body.String())
		}
	}
	f.err = app.ErrStore
	for _, pattern := range []string{BusinessPath, ImagePath, DraftThemePath} {
		if w := serve(mux, signedIn(pattern, "")); w.Code != http.StatusServiceUnavailable || errorCode(t, w) != "store_unavailable" {
			t.Errorf("%s with the store down: %d %q", pattern, w.Code, w.Body.String())
		}
	}
}

func TestTheImageRouteTakesALargerBody(t *testing.T) {
	pad := strings.Repeat("a", 100<<10)
	for _, c := range []struct {
		pattern, body string
		status        int
	}{
		{ImageSavePath, `{"parent":"","field":"logo","data":"","pad":"` + pad + `"}`, http.StatusOK},
		{BusinessSavePath, `{"parent":"","field":"name","value":"x","pad":"` + pad + `"}`, http.StatusBadRequest},
		{DocumentRemovePath, `{"parent":"","document":"x","pad":"` + pad + `"}`, http.StatusBadRequest},
		{VerifyPath, `{"code":"123456","pad":"` + pad + `"}`, http.StatusBadRequest},
		{PasskeyFinishPath, `{"ceremony":"c","credential":{},"pad":"` + pad + `"}`, http.StatusBadRequest},
		// The markets route refuses the pad's key, so its limit has its own test.
		{SignInFinishPath, `{"ceremony":"c","credential":{},"pad":"` + pad + `"}`, http.StatusBadRequest},
		{ImageSavePath, `{"parent":"","field":"logo","data":"","pad":"` + strings.Repeat(pad, 15) + `"}`, http.StatusBadRequest},
	} {
		mux, d, others := server(t)
		w := serve(mux, signedIn(c.pattern, c.body))
		if w.Code != c.status {
			t.Errorf("%s with %d bytes: %d %q, want %d", c.pattern, len(c.body), w.Code, w.Body.String(), c.status)
		}
		if c.status == http.StatusBadRequest && (errorCode(t, w) != "bad_request" || d.reached+*others != 0) {
			t.Errorf("%s with %d bytes: %q, and the handler reached", c.pattern, len(c.body), w.Body.String())
		}
	}
	// The four that read no body are not cases: the code, both begins and the sign-out. Nor is
	// DocumentAddPath, whose limit is larger again (TestTheKnowledgeRoutes).
}

func TestTheDraftStylesheetNeedsASession(t *testing.T) {
	mux, _, f := serverWith(t)
	if w := serve(mux, request(DraftThemePath)); w.Code != http.StatusUnauthorized || *f.reached != 0 {
		t.Errorf("without a session: %d, reached %d", w.Code, *f.reached)
	}
	w := serve(mux, signedIn(DraftThemePath, ""))
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "text/css; charset=utf-8" || w.Body.String() != "html:root{--bg:#ffffff;}\n" {
		t.Errorf("with a session: %d %q %q", w.Code, w.Header().Get("Content-Type"), w.Body.String())
	}
}
