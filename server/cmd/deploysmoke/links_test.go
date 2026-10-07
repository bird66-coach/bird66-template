package main

import (
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"
)

// The tree ships no referral code and no tracking parameter on a link to Railway
// (Story 2.10, decision 10): the template-author share is the supplier's only income from
// the template (FR-5), and a referral code on a shipped link would be a second.

// railwayLink is any http or https link whose host is railway.com or railway.app, or a
// subdomain of either, in any case and with or without a userinfo part, so a spelling
// is not a way past the test. It stops at whitespace and at the characters Markdown
// puts after a link.
var railwayLink = regexp.MustCompile(`(?i)https?://(?:[^\s/@)\]>"'` + "`" + `]+@)?(?:[A-Za-z0-9-]+\.)*railway\.(?:com|app)\b[^\s)\]>"'` + "`" + `]*`)

// templateLink is the template's own link in either of Railway's documented forms,
// without a query string (Story 2.10, decisions 10 and 11).
var templateLink = regexp.MustCompile(`https://railway\.com/(?:deploy|new/template)/[A-Za-z0-9_-]+(?:[^A-Za-z0-9_?-]|$)`)

// railwayLinks returns every Railway link in body, and the links among them that carry a
// query string.
func railwayLinks(body string) (links, queried []string) {
	for _, l := range railwayLink.FindAllString(body, -1) {
		links = append(links, l)
		if u, err := url.Parse(l); err != nil || u.RawQuery != "" || u.ForceQuery || strings.Contains(l, "?") {
			queried = append(queried, l)
		}
	}
	return links, queried
}

// TestTheRailwayLinksCarryNoQuery: the README and the setup guide hold at least one link
// to Railway, and none carries a query string. A planted link with a referral code is
// refused by the same reading.
func TestTheRailwayLinksCarryNoQuery(t *testing.T) {
	read := 0
	for _, path := range []string{"../../../README.md", guidePath} {
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		links, queried := railwayLinks(string(body))
		read += len(links)
		for _, l := range queried {
			t.Errorf("%s: the Railway link %q carries a query string", path, l)
		}
	}
	if read == 0 {
		t.Fatal("no Railway link was read, so an absence of query strings proves nothing")
	}
	// From Story 2.10's I3, the README carries the template's own link, the deploy
	// button's target, in Railway's documented form without its query string.
	readme, err := os.ReadFile("../../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	if !templateLink.MatchString(string(readme)) {
		t.Errorf("README.md holds no link to the template (railway.com/deploy/<code> or railway.com/new/template/<code>)")
	}
	for _, control := range []string{
		"[![Deploy on Railway](https://railway.com/button.svg)](https://railway.com/)",
		"https://railway.com/deploy/",
	} {
		if templateLink.MatchString(control) {
			t.Fatalf("the template-link control matched a page that is not a template: %q", control)
		}
	}
	for _, planted := range []string{
		"[Deploy](https://railway.com/deploy/abc?referralCode=x)",
		"[Deploy](HTTPS://RAILWAY.COM/deploy/abc?referralCode=x)",
		"[Deploy](https://Railway.app/deploy/abc?referralCode=x)",
		"[Deploy](https://user@railway.com/deploy/abc?ref=x)",
	} {
		if _, queried := railwayLinks(planted); len(queried) != 1 {
			t.Fatalf("the control was not refused: %q", planted)
		}
	}
}
