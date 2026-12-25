// Package surface is what the instance's browser surfaces share: how a request's host is
// compared, the headers every response carries, the answers' form, the cookies, the check of
// a POST, the built site's files, and the client's address. The operator's console and the
// member app each guard their own routes with it, and neither imports the other.
package surface

import (
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"net/netip"
	"path"
	"strings"
	"time"
)

// Policy is every response's content policy: nothing but the surface's own origin, no inline
// script or style, no form, never framed.
const Policy = "default-src 'none'; script-src 'self'; style-src 'self'; font-src 'self'; img-src 'self'; " +
	"connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

// Headers sets what every response of a surface carries. permissions is the surface's own
// Permissions-Policy.
func Headers(h http.Header, permissions string) {
	h.Set("Content-Security-Policy", Policy)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Cross-Origin-Opener-Policy", "same-origin")
	h.Set("Cross-Origin-Resource-Policy", "same-origin")
	h.Set("Permissions-Policy", permissions)
}

// HostMatches reports whether a request's host names a surface's host: the same name,
// case apart, with the origin's default port (443 for https, 80 for http) counted as
// absent, since a browser sends it that way and a proxy may not.
func HostMatches(requestHost, host, origin string) bool {
	if strings.EqualFold(requestHost, host) {
		return true
	}
	if scheme, _, _ := strings.Cut(origin, "://"); scheme == "https" {
		return strings.EqualFold(strings.TrimSuffix(requestHost, ":443"), host)
	} else if scheme == "http" {
		return strings.EqualFold(strings.TrimSuffix(requestHost, ":80"), host)
	}
	return false
}

// AdmitPost admits a request that is not a POST, and a POST from the surface's own origin
// carrying JSON, whose body it bounds at limit bytes. It answers any other POST itself and
// reports false.
func AdmitPost(w http.ResponseWriter, r *http.Request, origin string, limit int64) bool {
	if r.Method != http.MethodPost {
		return true
	}
	if r.Header.Get("Origin") != origin {
		Refuse(w, http.StatusForbidden, "bad_origin")
		return false
	}
	if ct, _, _ := strings.Cut(r.Header.Get("Content-Type"), ";"); !strings.EqualFold(strings.TrimSpace(ct), "application/json") {
		Refuse(w, http.StatusUnsupportedMediaType, "not_json")
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, limit)
	return true
}

// Decode reads a request's body as JSON into v.
func Decode(r *http.Request, v any) bool {
	b, err := io.ReadAll(r.Body)
	return err == nil && json.Unmarshal(b, v) == nil
}

// Refuse answers with a status and an error's code.
func Refuse(w http.ResponseWriter, status int, code string) {
	ReplyStatus(w, status, map[string]string{"error": code})
}

// Reply answers 200 with v as JSON.
func Reply(w http.ResponseWriter, v any) { ReplyStatus(w, http.StatusOK, v) }

// ReplyStatus answers with a status and v as JSON.
func ReplyStatus(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// NoContent answers 204, which nothing may keep.
func NoContent(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}

// SetCookie sets a cookie for this host alone, which no script reads and no other site's
// request carries.
func SetCookie(w http.ResponseWriter, name, value string, life time.Duration) {
	cookie(w, name, value, int(life/time.Second))
}

// ClearCookie clears one.
func ClearCookie(w http.ResponseWriter, name string) { cookie(w, name, "", -1) }

func cookie(w http.ResponseWriter, name, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name: name, Value: value, Path: "/", MaxAge: maxAge,
		Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode,
	})
}

// Page serves one built page.
func Page(w http.ResponseWriter, site fs.FS, name string) {
	serveFile(w, site, name, "text/html; charset=utf-8", "no-cache")
}

var assetTypes = map[string]string{
	".js":    "text/javascript; charset=utf-8",
	".css":   "text/css; charset=utf-8",
	".woff2": "font/woff2",
}

// Assets serves the built site's assets, each under a name that changes with its content.
func Assets(site fs.FS) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		file := r.PathValue("file")
		ct, ok := assetTypes[strings.ToLower(path.Ext(file))]
		if !ok {
			Refuse(w, http.StatusNotFound, "not_found")
			return
		}
		serveFile(w, site, "assets/"+file, ct, "public, max-age=31536000, immutable")
	}
}

// Licences serves the licences of what the site carries.
func Licences(site fs.FS) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		file := r.PathValue("file")
		if ext := path.Ext(file); ext != ".md" && ext != ".txt" {
			Refuse(w, http.StatusNotFound, "not_found")
			return
		}
		serveFile(w, site, "licences/"+file, "text/plain; charset=utf-8", "no-cache")
	}
}

func serveFile(w http.ResponseWriter, site fs.FS, name, contentType, cache string) {
	b, err := fs.ReadFile(site, name)
	if err != nil {
		Refuse(w, http.StatusNotFound, "not_found")
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", cache)
	_, _ = w.Write(b)
}

// ClientIP is the key a request's address counts under: an IPv4 address whole, and an IPv6
// address by its first 64 bits, since one subscriber holds all that share them. It is held
// in memory and never logged, stored or sent (AD-27).
//
// header names the one header in which the host's proxy gives the client's address. Empty,
// or when a request carries it twice or its value is not one IP address, the connection's
// own address is used.
func ClientIP(r *http.Request, header string) string {
	if header != "" {
		if given := r.Header.Values(header); len(given) == 1 {
			if a, err := netip.ParseAddr(strings.TrimSpace(given[0])); err == nil {
				return addressKey(a)
			}
		}
	}
	a, err := netip.ParseAddrPort(r.RemoteAddr)
	if err != nil {
		return "unknown" // never from the server's own listener
	}
	return addressKey(a.Addr())
}

func addressKey(a netip.Addr) string {
	a = a.Unmap().WithZone("")
	if a.Is4() {
		return a.String()
	}
	p, err := a.Prefix(64)
	if err != nil {
		return "unknown"
	}
	return p.String()
}
