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
