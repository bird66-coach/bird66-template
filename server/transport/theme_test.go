package transport

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"mentor.example/server/app"
)

func TestTheServedStylesheetIsTheServedTheme(t *testing.T) {
	var served app.Served
	mux := http.NewServeMux()
	Theme(mux, &served)
	read := func(want string) {
		t.Helper()
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "https://app.example.test/v1/theme.css", nil))
		if w.Code != http.StatusOK || w.Body.String() != want {
			t.Errorf("%d %q, want 200 %q", w.Code, w.Body.String(), want)
		}
		for k, v := range map[string]string{
			"Content-Type": "text/css; charset=utf-8", "X-Content-Type-Options": "nosniff",
			"Cache-Control": "no-store", "Cross-Origin-Resource-Policy": "same-origin",
		} {
			if got := w.Header().Get(k); got != v {
				t.Errorf("%s = %q, want %q", k, got, v)
			}
		}
	}
	read("")
	if err := served.Set(map[string]string{"bg": "#ffffff"}, nil, nil); err != nil {
		t.Fatal(err)
	}
	read("html:root{--bg:#ffffff;}\n")
}
