package console

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"mentor.example/server/app"
	"mentor.example/server/identity/member"
	"mentor.example/server/identity/provider"
	"mentor.example/server/transport/surface"
)

// The Sign-in and hosts tab: the platforms that sign members in through this instance, the
// identity provider the operator already runs, and the keys that sign. The first two are
// parts of the draft. A key is not: what is done to one takes effect at once.

// keyRing is one purpose's keys, as identity/member's Keys provides them.
type keyRing interface {
	State(ctx context.Context) (member.KeyState, error)
	Rotate(ctx context.Context) error
	Retire(ctx context.Context) error
}

// SignIn is what the tab reads beside the draft. Without an app there is none of it.
type SignIn struct {
	// IDToken signs what platforms receive, and Members keeps members signed in.
	IDToken, Members keyRing

	// Document is how the served provider's document stands: whether it was asked for, whether
	// it answered, and the hosts it adds to the outbound list.
	Document func() (asked, answered bool, hosts []string)

	// ReturnAddress is what the operator registers at the provider, and SecretSet whether this
	// instance holds a secret for it. The secret itself does not come here.
	ReturnAddress string
	SecretSet     bool
}

type hostsBody struct {
	RevisionID    string         `json:"revision_id"`
	AppOrigin     string         `json:"app_origin"`
	Platforms     []platformBody `json:"platforms"`
	Provider      *providerBody  `json:"provider"`
	Give          giveBody       `json:"give"`
	ReturnAddress string         `json:"return_address"`
	SecretSet     bool           `json:"secret_set"`
	Keys          []keyBody      `json:"keys"`
	Limits        struct {
		Platforms int `json:"platforms"`
		Addresses int `json:"addresses"`
	} `json:"limits"`
}

// giveBody is the addresses the operator gives a platform.
type giveBody struct {
	Discovery string `json:"discovery"`
	Authorize string `json:"authorize"`
	Token     string `json:"token"`
	Userinfo  string `json:"userinfo"`
}

type partyHostBody struct {
	Host   string       `json:"host"`
	Draft  standingBody `json:"draft"`
	Served standingBody `json:"served"`
}

type platformBody struct {
	ClientID  string          `json:"client_id"`
	Name      string          `json:"name"`
	Addresses []string        `json:"addresses"`
	Served    bool            `json:"served"`
	Hosts     []partyHostBody `json:"hosts"`
}

type providerBody struct {
	Issuer   string        `json:"issuer"`
	ClientID string        `json:"client_id"`
	Served   bool          `json:"served"`
	Host     partyHostBody `json:"host"`
	Document documentState `json:"document"`
}

// documentState is about the provider that is served, and empty for one that is not.
type documentState struct {
	Asked    bool     `json:"asked"`
	Answered bool     `json:"answered"`
	Hosts    []string `json:"hosts"`
}

type keyBody struct {
	Key   string `json:"key"`
	Since string `json:"since"`
	Until string `json:"until"`
}

// The two keys' names, in the read and in what is asked of them.
const (
	keyIDToken = "id_token"
	keyMembers = "sign_in_token"
)

func moment(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

func partyHost(h app.PartyHost) partyHostBody {
	return partyHostBody{Host: h.Host, Draft: standingBody(h.Draft), Served: standingBody(h.Served)}
}

func (g *group) hosts(w http.ResponseWriter, r *http.Request) {
	h, err := g.Hosts(r.Context())
	if err != nil {
		surface.Refuse(w, http.StatusServiceUnavailable, "store_unavailable")
		return
	}
	body := hostsBody{RevisionID: h.RevisionID, Platforms: []platformBody{}, Keys: []keyBody{}}
	body.Limits.Platforms, body.Limits.Addresses = h.MaxPlatforms, h.MaxAddresses
	if g.SignIn == nil {
		surface.Reply(w, body)
		return
	}
	at := h.AppOrigin
	body.AppOrigin, body.ReturnAddress, body.SecretSet = at, g.SignIn.ReturnAddress, g.SignIn.SecretSet
	body.Give = giveBody{
		Discovery: at + provider.DiscoveryPath, Authorize: at + provider.AuthorizePath, Token: at + provider.TokenPath, Userinfo: at + provider.UserinfoPath,
	}
	for _, p := range h.Platforms {
		row := platformBody{ClientID: p.ClientID, Name: p.Name, Addresses: p.Addresses, Served: p.Served, Hosts: []partyHostBody{}}
		for _, one := range p.Hosts {
			row.Hosts = append(row.Hosts, partyHost(one))
		}
		body.Platforms = append(body.Platforms, row)
	}
	if p := h.Provider; p != nil {
		body.Provider = &providerBody{Issuer: p.Issuer, ClientID: p.ClientID, Served: p.Served, Host: partyHost(p.Host), Document: documentState{Hosts: []string{}}}
		if p.Served {
			asked, answered, hosts := g.SignIn.Document()
			body.Provider.Document = documentState{Asked: asked, Answered: answered, Hosts: append([]string{}, hosts...)}
		}
	}
	for _, one := range []struct {
		name string
		ring keyRing
	}{{keyIDToken, g.SignIn.IDToken}, {keyMembers, g.SignIn.Members}} {
		st, err := one.ring.State(r.Context())
		if err != nil {
			surface.Refuse(w, http.StatusServiceUnavailable, "unavailable")
			return
		}
		body.Keys = append(body.Keys, keyBody{Key: one.name, Since: moment(st.Since), Until: moment(st.Until)})
	}
	surface.Reply(w, body)
}

// saveHosts saves one act on one platform, or on the provider. Every object has exactly its
// own keys. The answer to an add and to a new secret holds the secret, which no other does.
func (g *group) saveHosts(w http.ResponseWriter, r *http.Request) {
	var raw json.RawMessage
	var parent, field string
	var value json.RawMessage
	ok := surface.Decode(r, &raw) && object(raw, map[string]any{"parent": &parent, "field": &field, "value": &value})
	change := app.Change{Field: field}
	var addresses json.RawMessage
	switch {
	case !ok:
	case field == "oidc_clients":
		change.Platform = &app.PlatformChange{}
		p := change.Platform
		ok = object(value, map[string]any{"act": &p.Act, "client_id": &p.ClientID, "name": &p.Name, "addresses": &addresses}) &&
			startsWith(addresses, '[') && json.Unmarshal(addresses, &p.Addresses) == nil
	case field == "federation":
		change.Provider = &app.ProviderChange{}
		p, act := change.Provider, ""
		ok = object(value, map[string]any{"act": &act, "issuer": &p.Issuer, "client_id": &p.ClientID}) && (act == "set" || act == "remove")
		p.Remove = act == "remove"
	default:
		ok = false
	}
	if !ok {
		surface.Refuse(w, http.StatusBadRequest, "bad_request")
		return
	}
	g.save(w, r, parent, change)
}

// keyAct does one thing to one key, now.
func (g *group) keyAct(act func(keyRing, context.Context) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var raw json.RawMessage
		var name string
		if !surface.Decode(r, &raw) || !object(raw, map[string]any{"key": &name}) || (name != keyIDToken && name != keyMembers) {
			surface.Refuse(w, http.StatusBadRequest, "bad_request")
			return
		}
		if g.SignIn == nil {
			surface.Refuse(w, http.StatusConflict, "no_app_origin")
			return
		}
		ring := g.SignIn.Members
		if name == keyIDToken {
			ring = g.SignIn.IDToken
		}
		switch err := act(ring, r.Context()); {
		case err == nil:
			surface.Reply(w, map[string]string{"status": "done"})
		case errors.Is(err, member.ErrNoKey):
			surface.Refuse(w, http.StatusConflict, "no_key")
		case errors.Is(err, member.ErrRotationInHand):
			surface.Refuse(w, http.StatusConflict, "rotation_in_hand")
		case errors.Is(err, member.ErrNothingToRetire):
			surface.Refuse(w, http.StatusConflict, "nothing_to_retire")
		default:
			surface.Refuse(w, http.StatusServiceUnavailable, "unavailable")
		}
	}
}
