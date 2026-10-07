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

// deployButton is Railway's deploy button as the README carries it, with its target
// captured: the image is Railway's own, and the target is what the test judges.
var deployButton = regexp.MustCompile(`\[!\[Deploy on Railway\]\(https://railway\.com/button\.svg\)\]\(([^)\s]*)\)`)

// templateTarget is the button's whole target in either of Railway's documented forms,
// the template's code and nothing after it: no query string, no fragment, no trailing
// slash (Story 2.10, decisions 10 and 11). It is a pin, so it is literal: a target in
// another spelling of the host fails it, which is a refusal, not a pass.
var templateTarget = regexp.MustCompile(`^https://railway\.com/(?:deploy|new/template)/[A-Za-z0-9_-]+$`)

// buttonTargets returns the target of every deploy button in body.
func buttonTargets(body string) (targets []string) {
	for _, m := range deployButton.FindAllStringSubmatch(body, -1) {
		targets = append(targets, m[1])
	}
	return targets
}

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
	// From Story 2.10's I3, the README carries one deploy button whose target is the
	// template's own link in Railway's documented form and nothing more. The button is
	// located and its target judged, not the file: a README that names the template's
	// page in prose while the button points elsewhere is refused (code review of 7
	// October 2026, Groups G to J).
	readme, err := os.ReadFile("../../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	targets := buttonTargets(string(readme))
	if len(targets) != 1 {
		t.Errorf("README.md holds %d deploy buttons, want exactly one", len(targets))
	}
	for _, target := range targets {
		if !templateTarget.MatchString(target) {
			t.Errorf("the deploy button's target %q is not the template's link (railway.com/deploy/<code> or railway.com/new/template/<code>, nothing after the code)", target)
		}
	}
	// The controls: a README that names the template's page in prose but carries no
	// button, a button that points at Railway's front page, and buttons whose targets
	// carry a query string, a fragment or a trailing slash.
	if n := len(buttonTargets("The template is at https://railway.com/deploy/mentor-scaffold, published from the supplier's workspace.")); n != 0 {
		t.Fatalf("prose naming the template's page counted as %d buttons", n)
	}
	for _, control := range []string{
		"https://railway.com/",
		"https://railway.com/deploy/",
		"https://railway.com/deploy/abc?utm_medium=integration",
		"https://railway.com/deploy/abc/?referralCode=x",
		"https://railway.com/deploy/abc#x",
		"https://railway.com/deploy/abc/",
		"https://railway.com/new/template/abc?referralCode=x",
	} {
		button := "[![Deploy on Railway](https://railway.com/button.svg)](" + control + ")"
		got := buttonTargets(button)
		if len(got) != 1 || got[0] != control {
			t.Fatalf("the button control was not read: %q -> %q", button, got)
		}
		if templateTarget.MatchString(control) {
			t.Fatalf("the target control was accepted as the template's link: %q", control)
		}
	}
	for _, accepted := range []string{"https://railway.com/deploy/mentor-scaffold", "https://railway.com/new/template/abc_1"} {
		if !templateTarget.MatchString(accepted) {
			t.Fatalf("a documented form was refused: %q", accepted)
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
