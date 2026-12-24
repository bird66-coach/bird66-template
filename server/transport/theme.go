package transport

import (
	"io"
	"net/http"

	"mentor.example/server/app"
)

// ThemePath is the stylesheet every member surface links after the default theme's: the
// operator's colours, as the served snapshot holds them.
//
// It is Story 3.2's delegated ruling 2, and not a sixth of the routes Route counts: it is
// mounted beside the probes, carries no credential and no member's data, takes no turn and
// reads no database.
const ThemePath = "GET /v1/theme.css"

// Theme registers the stylesheet over the theme being served.
func Theme(mux *http.ServeMux, served *app.ServedTheme) {
	mux.HandleFunc(ThemePath, func(w http.ResponseWriter, _ *http.Request) {
		h := w.Header()
		h.Set("Content-Type", "text/css; charset=utf-8")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Cache-Control", "no-store")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		_, _ = io.WriteString(w, served.Stylesheet())
	})
}
