package github

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// The registration of the operator's own App from a manifest: the page the operator's
// browser posts the manifest to, the manifest, and the exchange of the code GitHub sends
// back. Nothing here needs an App, so nothing here is a Client's.

// Web is GitHub's own site, where the operator's browser goes. The instance never does.
const Web = "https://github.com"

// maxAppName is the longest name GitHub takes for an App.
const maxAppName = 34

// RegisterAddress is the page that takes a manifest: the owner's own, or the organisation's.
func RegisterAddress(owner string, organisation bool, state string) string {
	path := "/settings/apps/new"
	if organisation {
		path = "/organizations/" + url.PathEscape(owner) + path
	}
	return Web + path + "?state=" + url.QueryEscape(state)
}

// InstallAddress is the page that installs an App by its slug.
func InstallAddress(slug string) string {
	return Web + "/apps/" + url.PathEscape(slug) + "/installations/new"
}

// CommitAddress is a commit's page, and its checks are under it.
func CommitAddress(repository, sha string) string { return Web + "/" + repository + "/commit/" + sha }

// Manifest is the App the instance asks for: private to its owner, with no events, and with
// the two permissions and no third (AD-13). name is cut to what GitHub takes; the operator
// can change it on GitHub's page. origin is the console's, and the return address its index.
func Manifest(name, origin string) (string, error) {
	if len(name) > maxAppName {
		name = strings.TrimRight(name[:maxAppName], "-.")
	}
	b, err := json.Marshal(struct {
		Name        string            `json:"name"`
		URL         string            `json:"url"`
		Hook        map[string]any    `json:"hook_attributes"`
		Redirect    string            `json:"redirect_url"`
		Public      bool              `json:"public"`
		Permissions map[string]string `json:"default_permissions"`
		Events      []string          `json:"default_events"`
	}{name, origin, map[string]any{"url": origin, "active": false}, origin + "/", false, permissions, []string{}})
	return string(b), err
}

// Registered is what GitHub gives once for a new App. Its webhook and client secrets are not
// read: nothing here uses either.
type Registered struct {
	AppID string
	Slug  string
	Key   string // the private key, in PEM
}

// Convert exchanges the code GitHub sent back for the App. GitHub answers it once.
func Convert(ctx context.Context, base, code string) (Registered, error) {
	const call = "conversion"
	answer, _, err := send(ctx, httpClient(), request{call: call, method: http.MethodPost,
		address: base + "/app-manifests/" + url.PathEscape(code) + "/conversions"})
	if err != nil {
		return Registered{}, err
	}
	var a struct {
		ID   int64  `json:"id"`
		Slug string `json:"slug"`
		PEM  string `json:"pem"`
	}
	if err := decode(call, answer, &a, func() bool { return a.ID > 0 && a.Slug != "" && a.PEM != "" }); err != nil {
		return Registered{}, err
	}
	return Registered{AppID: strconv.FormatInt(a.ID, 10), Slug: a.Slug, Key: a.PEM}, nil
}
