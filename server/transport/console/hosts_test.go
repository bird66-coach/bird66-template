package console

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"mentor.example/server/app"
	"mentor.example/server/identity/member"
)

func TestTheHostsRoutes(t *testing.T) {
	mux, _, f := serverWith(t)
	read := func(h http.Handler) (map[string]any, string) {
		t.Helper()
		w := serve(h, signedIn(HostsPath, ""))
		var got map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || w.Code != http.StatusOK || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%d %q, %v", w.Code, w.Body.String(), err)
		}
		return got, w.Body.String()
	}
	missing, complete := app.Standing{Missing: []string{"record"}}, app.Standing{MayServe: true, Missing: []string{}}
	f.hosts = app.Hosts{
		RevisionID: "r1", AppOrigin: "https://app.example.test", MaxPlatforms: 20, MaxAddresses: 10,
		Platforms: []app.HostPlatform{{ClientID: "c1", Name: "Oakfield", Addresses: []string{"https://a.example/cb"}, Served: true,
			Hosts: []app.PartyHost{{Host: "a.example", Draft: complete, Served: missing}}}},
		Provider: &app.HostProvider{Issuer: "https://login.example.org", ClientID: "mentor", Served: true, Host: app.PartyHost{Host: "login.example.org", Draft: missing, Served: missing}},
	}
	f.ring.state = member.KeyState{Since: time.Date(2026, 12, 1, 10, 0, 0, 0, time.FixedZone("", 3600))}
	no, yes := map[string]any{"may_serve": false, "missing": []any{"record"}}, map[string]any{"may_serve": true, "missing": []any{}}
	want := map[string]any{
		"revision_id": "r1", "app_origin": "https://app.example.test", "return_address": "https://app.example.test/sign-in/return", "secret_set": true,
		"limits": map[string]any{"platforms": 20.0, "addresses": 10.0},
		"platforms": []any{map[string]any{"client_id": "c1", "name": "Oakfield", "addresses": []any{"https://a.example/cb"}, "served": true,
			"hosts": []any{map[string]any{"host": "a.example", "draft": yes, "served": no}}}},
		"provider": map[string]any{"issuer": "https://login.example.org", "client_id": "mentor", "served": true,
			"host":     map[string]any{"host": "login.example.org", "draft": no, "served": no},
			"document": map[string]any{"asked": true, "answered": true, "hosts": []any{"tokens.example.net"}}},
		"give": map[string]any{
			"discovery": "https://app.example.test/.well-known/openid-configuration", "authorize": "https://app.example.test/oidc/authorize",
			"token": "https://app.example.test/oidc/token", "userinfo": "https://app.example.test/oidc/userinfo",
		},
		"keys": []any{
			map[string]any{"key": "id_token", "since": "2026-12-01T09:00:00Z", "until": ""},
			map[string]any{"key": "sign_in_token", "since": "2026-12-01T09:00:00Z", "until": ""},
		},
	}
	if got, _ := read(mux); !reflect.DeepEqual(got, want) {
		t.Errorf("the read is %v,\nwant %v", got, want)
	}
	// A provider that is not served yet has no document to speak of.
	f.hosts.Provider.Served = false
	got, _ := read(mux)
	if doc := got["provider"].(map[string]any)["document"]; !reflect.DeepEqual(doc, map[string]any{"asked": false, "answered": false, "hosts": []any{}}) {
		t.Errorf("a provider of the draft alone has the document %v", doc)
	}
	f.ring.err = member.ErrUnavailable
	if w := serve(mux, signedIn(HostsPath, "")); w.Code != 503 || errorCode(t, w) != "unavailable" {
		t.Errorf("the read with the keys unreadable: %d %s", w.Code, w.Body.String())
	}
	f.ring.err, f.err = nil, app.ErrStore
	if w := serve(mux, signedIn(HostsPath, "")); w.Code != 503 || errorCode(t, w) != "store_unavailable" {
		t.Errorf("the read with the store down: %d %s", w.Code, w.Body.String())
	}
	f.err = nil

	// What a save hands on, and what it answers.
	platform := func(v string) string { return `{"parent":"r1","field":"oidc_clients","value":` + v + `}` }
	provider := func(v string) string { return `{"parent":"r1","field":"federation","value":` + v + `}` }
	const add = `{"act":"add","client_id":"","name":"Oakfield","addresses":["https://a.example/cb","https://b.example/cb"]}`
	const set = `{"act":"set","issuer":"https://login.example.org","client_id":"mentor"}`
	for body, want := range map[string]app.Change{
		platform(add): {Field: "oidc_clients", Platform: &app.PlatformChange{Act: "add", Name: "Oakfield", Addresses: []string{"https://a.example/cb", "https://b.example/cb"}}},
		platform(`{"act":"remove","client_id":"c1","name":"","addresses":[]}`): {Field: "oidc_clients", Platform: &app.PlatformChange{Act: "remove", ClientID: "c1", Addresses: []string{}}},
		provider(set): {Field: "federation", Provider: &app.ProviderChange{Issuer: "https://login.example.org", ClientID: "mentor"}},
		provider(`{"act":"remove","issuer":"","client_id":""}`): {Field: "federation", Provider: &app.ProviderChange{Remove: true}},
	} {
		w := serve(mux, signedIn(HostsSavePath, body))
		if w.Code != 200 || !reflect.DeepEqual(f.change, want) || f.parent != "r1" || f.author.ID != "op0001" || strings.TrimSpace(w.Body.String()) != `{"revision_id":"r2","unchanged":false}` {
			t.Errorf("%s: %d %s, handed on %+v %+v", body, w.Code, w.Body.String(), f.change.Platform, f.change.Provider)
		}
	}
	f.saved = app.Saved{ClientID: "c9", Secret: "shown-once"}
	w := serve(mux, signedIn(HostsSavePath, platform(add)))
	if w.Header().Get("Cache-Control") != "no-store" || strings.TrimSpace(w.Body.String()) != `{"client_id":"c9","revision_id":"r2","secret":"shown-once","unchanged":false}` {
		t.Errorf("a new platform's answer: %s %v", w.Body.String(), w.Header())
	}
	f.saved = app.Saved{}
	f.err = app.ErrNoAppOrigin
	if w := serve(mux, signedIn(HostsSavePath, platform(add))); w.Code != 409 || errorCode(t, w) != "no_app_origin" {
		t.Errorf("a save with no app: %d %s", w.Code, w.Body.String())
	}
	f.err = &app.Invalid{Field: "redirect_uris", Reason: "not_an_address"}
	if w := serve(mux, signedIn(HostsSavePath, platform(add))); w.Code != 422 || !strings.Contains(w.Body.String(), `"reason":"not_an_address"`) {
		t.Errorf("an address refused: %d %s", w.Code, w.Body.String())
	}
	f.err = nil
	*f.reached = 0
	for name, body := range map[string]string{
		"not JSON": `x`, "null": `null`, "another field": `{"parent":"r1","field":"name","value":` + set + `}`,
		"a missing key": platform(`{"act":"add","client_id":"","name":"x"}`), "an unknown key": provider(`{"act":"set","issuer":"","client_id":"","secret":""}`),
		"addresses that are null": platform(`{"act":"add","client_id":"","name":"x","addresses":null}`), "addresses that are a text": platform(`{"act":"add","client_id":"","name":"x","addresses":"y"}`),
		"an address that is a number": platform(`{"act":"add","client_id":"","name":"x","addresses":[7]}`),
		"an unknown act":              provider(`{"act":"add","issuer":"","client_id":""}`), "a provider in a platform's place": platform(set),
	} {
		if w := serve(mux, signedIn(HostsSavePath, body)); w.Code != 400 || errorCode(t, w) != "bad_request" || *f.reached != 0 {
			t.Errorf("%s: %d %s, reached %d", name, w.Code, w.Body.String(), *f.reached)
		}
	}

	// The keys, at once and with no draft.
	f.change, f.ring.did = app.Change{}, nil
	for _, path := range []string{KeyRotatePath, KeyRetirePath} {
		for _, key := range []string{"id_token", "sign_in_token"} {
			if w := serve(mux, signedIn(path, `{"key":"`+key+`"}`)); w.Code != 200 {
				t.Errorf("%s %s: %d %s", path, key, w.Code, w.Body.String())
			}
		}
		for err, want := range map[error]string{
			member.ErrNoKey: "409 no_key", member.ErrRotationInHand: "409 rotation_in_hand", member.ErrNothingToRetire: "409 nothing_to_retire",
			member.ErrUnavailable: "503 unavailable", errors.New("x"): "503 unavailable",
		} {
			f.ring.err = err
			did := f.ring.did
			if w := serve(mux, signedIn(path, `{"key":"id_token"}`)); w.Result().Status[:3]+" "+errorCode(t, w) != want {
				t.Errorf("%s for %v: %d %s, want %s", path, err, w.Code, w.Body.String(), want)
			}
			f.ring.err, f.ring.did = nil, did
		}
		*f.reached = 0
		for _, body := range []string{`x`, `{}`, `{"key":"other"}`, `{"key":"id_token","more":""}`} {
			if w := serve(mux, signedIn(path, body)); w.Code != 400 || errorCode(t, w) != "bad_request" || *f.reached != 0 {
				t.Errorf("%s with %s: %d %s", path, body, w.Code, w.Body.String())
			}
		}
	}
	if want := []string{"rotate id_token", "rotate sign_in_token", "retire id_token", "retire sign_in_token"}; !slices.Equal(f.ring.did, want) || f.change.Field != "" {
		t.Errorf("the keys were asked for %v, want %v", f.ring.did, want)
	}

	// With no app there is nothing to turn and nothing to show.
	bare := http.NewServeMux()
	Register(bare, Settings{Host: host, Origin: origin, Door: &fakeDoor{}, Site: site, Write: f, Log: slog.New(slog.DiscardHandler),
		Hosts: func(context.Context) (app.Hosts, error) {
			return app.Hosts{RevisionID: "r1", Platforms: f.hosts.Platforms}, nil
		}})
	got, _ = read(bare)
	if got["app_origin"] != "" || !reflect.DeepEqual(got["platforms"], []any{}) || !reflect.DeepEqual(got["keys"], []any{}) || got["return_address"] != "" {
		t.Errorf("the read with no app: %v", got)
	}
	for _, path := range []string{KeyRotatePath, KeyRetirePath} {
		if w := serve(bare, signedIn(path, `{"key":"id_token"}`)); w.Code != 409 || errorCode(t, w) != "no_app_origin" {
			t.Errorf("%s with no app: %d %s", path, w.Code, w.Body.String())
		}
	}
}
