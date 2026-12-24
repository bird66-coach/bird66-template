package console

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"mentor.example/server/app"
)

func TestTheKnowledgeRoutes(t *testing.T) {
	mux, _, f := serverWith(t)
	read := func() map[string]any {
		t.Helper()
		w := serve(mux, signedIn(KnowledgePath, ""))
		var got map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || w.Code != http.StatusOK {
			t.Fatalf("%d %q, %v", w.Code, w.Body.String(), err)
		}
		return got
	}
	want := map[string]any{
		"revision_id": "", "documents": []any{}, "words": 0.0, "budget_words": 0.0, "over_budget": false, "model_known": false,
		"limits": map[string]any{"file_bytes": 0.0, "documents": 0.0},
	}
	if got := read(); !reflect.DeepEqual(got, want) {
		t.Errorf("an empty read is %v, want %v", got, want)
	}
	f.tab = app.Knowledge{
		RevisionID: "r1", Words: 9, BudgetWords: 8, OverBudget: true, ModelKnown: true, FileBytes: 7, MaxDocuments: 6,
		Documents: []app.KeptDocument{{ID: kept, Name: "Course notes", Words: 9}},
	}
	want = map[string]any{
		"revision_id": "r1", "words": 9.0, "budget_words": 8.0, "over_budget": true, "model_known": true,
		"documents": []any{map[string]any{"id": kept, "name": "Course notes", "words": 9.0}},
		"limits":    map[string]any{"file_bytes": 7.0, "documents": 6.0},
	}
	if got := read(); !reflect.DeepEqual(got, want) {
		t.Errorf("the read is %v, want %v", got, want)
	}

	// An upload, up to the whole of a 10 MiB file, and what it hands the write path.
	f.pages = 2
	for _, file := range [][]byte{[]byte("One."), {}, []byte(strings.Repeat("a", 10<<20))} {
		body := `{"parent":"r1","name":"Notes","data":"` + base64.StdEncoding.EncodeToString(file) + `"}`
		w := serve(mux, signedIn(DocumentAddPath, body))
		if got := strings.TrimSpace(w.Body.String()); w.Code != http.StatusOK || got != `{"empty_pages":2,"revision_id":"r2","unchanged":false}` {
			t.Errorf("an upload of %d bytes: %d %s", len(file), w.Code, got)
		}
		if f.parent != "r1" || !reflect.DeepEqual(f.change, app.Change{Field: "document_add", Document: &app.Document{Name: "Notes", Data: file}}) {
			t.Errorf("an upload of %d bytes hands on another change, on %q", len(file), f.parent)
		}
	}
	w := serve(mux, signedIn(DocumentRemovePath, `{"parent":"r2","document":"`+kept+`"}`))
	if got := strings.TrimSpace(w.Body.String()); w.Code != http.StatusOK || got != `{"revision_id":"r2","unchanged":false}` ||
		f.parent != "r2" || !reflect.DeepEqual(f.change, app.Change{Field: "document_remove", Text: kept}) {
		t.Errorf("a removal: %d %s, handed %+v", w.Code, got, f.change)
	}
	*f.reached = 0
	for pattern, bodies := range map[string][]string{
		DocumentAddPath: {
			`not JSON`, `{"name":"Notes"}`, `{"name":"Notes","data":null}`, `{"name":"Notes","data":"not base64"}`, `{"name":1,"data":""}`,
			`{"name":"Notes","data":"","pad":"` + strings.Repeat("a", int(maxDocumentBody)) + `"}`,
		},
		DocumentRemovePath: {`not JSON`, `{"document":1}`},
	} {
		for _, body := range bodies {
			if w := serve(mux, signedIn(pattern, body)); w.Code != http.StatusBadRequest || errorCode(t, w) != "bad_request" || *f.reached != 0 {
				t.Errorf("%s with %.40s: %d %q, reached %d", pattern, body, w.Code, w.Body.String(), *f.reached)
			}
		}
	}

	// The text is text, whatever it holds.
	w = serve(mux, signedIn(DocumentTextPath, ""))
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "text/plain; charset=utf-8" || w.Header().Get("X-Content-Type-Options") != "nosniff" ||
		w.Header().Get("Cache-Control") != "no-store" || w.Body.String() != "A <b>text</b>, kept." {
		t.Errorf("the text: %d %v %q", w.Code, w.Header(), w.Body.String())
	}
	for _, name := range []string{"a.js", kept, strings.Repeat("a", 26) + ".txt", ".txt"} {
		r := httptest.NewRequest(http.MethodGet, "https://"+host+"/v1/console/knowledge/"+name, nil)
		r.AddCookie(&http.Cookie{Name: SessionCookie, Value: live})
		if w := serve(mux, r); w.Code != http.StatusNotFound || errorCode(t, w) != "not_found" {
			t.Errorf("%s: %d %q, want 404 not_found", name, w.Code, w.Body.String())
		}
	}

	f.err = app.ErrStore
	for _, pattern := range []string{KnowledgePath, DocumentTextPath} {
		if w := serve(mux, signedIn(pattern, "")); w.Code != http.StatusServiceUnavailable || errorCode(t, w) != "store_unavailable" {
			t.Errorf("%s with the store down: %d %q", pattern, w.Code, w.Body.String())
		}
	}
	f.err = app.ErrBusy
	if w := serve(mux, signedIn(DocumentAddPath, `{"name":"Notes","data":""}`)); w.Code != http.StatusServiceUnavailable || errorCode(t, w) != "busy" {
		t.Errorf("a second file while one is read: %d %q", w.Code, w.Body.String())
	}
}

// TestAnAbandonedUploadIsNotAStoreFailure holds that a request whose browser went away while
// its file was read is not logged as a store failure: the log says it was abandoned, at the
// level of ordinary events, and a failure on a request that is still there is still one.
func TestAnAbandonedUploadIsNotAStoreFailure(t *testing.T) {
	var log bytes.Buffer
	d, f := &fakeDoor{}, &fakeWriter{reached: new(int)}
	mux := http.NewServeMux()
	Register(mux, Settings{
		Host: host, Origin: origin, Door: d, Site: site, Write: f,
		Publish: &fakePublisher{reached: f.reached, written: "{}"}, Connect: &fakeConnector{reached: f.reached},
		Log:      slog.New(slog.NewTextHandler(&log, nil)),
		Overview: func(context.Context) Overview { return Overview{} },
	})
	const body = `{"parent":"r1","name":"Notes","data":""}`
	gone, cancel := context.WithCancel(context.Background())
	cancel()
	f.err = context.Canceled
	serve(mux, signedIn(DocumentAddPath, body).WithContext(gone))
	if strings.Contains(log.String(), "level=ERROR") || !strings.Contains(log.String(), `msg="draft save abandoned" field=document_add`) {
		t.Errorf("an abandoned upload logged\n%s", log.String())
	}
	log.Reset()
	f.err = app.ErrStore
	if w := serve(mux, signedIn(DocumentAddPath, body)); w.Code != http.StatusServiceUnavailable || !strings.Contains(log.String(), `level=ERROR msg="draft not saved"`) {
		t.Errorf("a store failure answered %d and logged\n%s", w.Code, log.String())
	}
}
