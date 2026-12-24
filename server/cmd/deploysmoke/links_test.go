package main

import (
	"fmt"
	"net/url"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The tree ships no deploy button, no address of a Railway template, and no referral code
// or tracking parameter on a link to Railway (Story 2.11, decision 6; Story 2.10,
// decision 10). The template repository is private and no Railway template is published
// (FR-5), so a button or a template's address in the README or the setup guide would send
// an operator to a page that deploys nothing for them.

const readmePath = "../../../README.md"

// railwayLink is any http or https link whose host is railway.com or railway.app, or a
// subdomain of either, in any case and with or without a userinfo part. It stops at
// whitespace and at the characters Markdown puts after a link.
var railwayLink = regexp.MustCompile(`(?i)https?://(?:[^\s/@)\]>"'` + "`" + `]+@)?(?:[A-Za-z0-9-]+\.)*railway\.(?:com|app)\b[^\s)\]>"'` + "`" + `]*`)

// railwayAddress is railway.com or railway.app, or a subdomain of either, wherever it is
// written: linked or in prose, with or without a scheme or a port, in any case. The host
// opens the text or follows a character no host name holds, so another site whose name
// ends in "railway" is not read as Railway's. The first group is the address, up to
// whitespace or the characters Markdown puts after a link; the second is its path.
var railwayAddress = regexp.MustCompile(`(?i)(?:^|[^A-Za-z0-9-])((?:[A-Za-z0-9-]+\.)*railway\.(?:com|app)\b(?::[0-9]+)?(/[^\s)\]>"'` + "`" + `]*)?)`)

// The two refusals of Story 2.11's decision 6, as it gives them: the image of Railway's
// deploy button, and the address of a template in any of Railway's forms. /deployments and
// /templates are other pages and are left alone.
var (
	buttonImage     = regexp.MustCompile(`(?i)railway\.(?:com|app)/button\.svg`)
	templateAddress = regexp.MustCompile(`(?i)railway\.(?:com|app)/(?:deploy|new/template|template)(?:[^A-Za-z0-9_-]|$)`)
)

// pathSegments returns an address's path as a lenient server would read it: without its
// query and fragment, percent-decoded once, with empty and dot segments resolved, in lower
// case. The two patterns above read the text as written, and a numbered port after the
// host, a doubled slash, a dot segment or a percent-encoded letter is a way past them;
// none of those four is a way past this reading.
//
// What is left, and passes: a backslash escape or a character reference inside a Markdown
// address; a dot after the host, or a colon with no port; a line break or a tab inside an
// HTML attribute; a backslash written for a slash in the path; and, for the query rule, a
// link written with no scheme. GitHub renders the first four as the live address. None is
// written by accident, and a reader of the rendered page would see the button, so they are
// named here and not chased (Story 2.11, decision 6).
func pathSegments(rawPath string) []string {
	if i := strings.IndexAny(rawPath, "?#"); i >= 0 {
		rawPath = rawPath[:i]
	}
	if decoded, err := url.PathUnescape(rawPath); err == nil {
		rawPath = decoded
	}
	var segments []string
	for _, s := range strings.Split(path.Clean("/"+rawPath), "/") {
		if s != "" {
			segments = append(segments, strings.ToLower(s))
		}
	}
	return segments
}

// The kinds of problem a Railway link can have.
const (
	queryProblem    = "a query string"
	unreadProblem   = "an unreadable link"
	buttonProblem   = "a deploy button"
	templateProblem = "a template address"
)

type linkProblem struct{ kind, text string }

func (p linkProblem) String() string {
	switch p.kind {
	case queryProblem:
		return fmt.Sprintf("the Railway link %q carries a query string", p.text)
	case unreadProblem:
		return fmt.Sprintf("the Railway link %q cannot be read as an address, so nothing shows it carries no query string", p.text)
	case buttonProblem:
		return fmt.Sprintf("a deploy button is present: %q is the button's image", p.text)
	default:
		return fmt.Sprintf("a template address is present: %q", p.text)
	}
}

// railwayLinks returns every Railway link in body, the links among them that carry a
// query string, and the ones that cannot be read as an address at all.
func railwayLinks(body string) (links, queried, unread []string) {
	for _, l := range railwayLink.FindAllString(body, -1) {
		links = append(links, l)
		u, err := url.Parse(l)
		switch {
		case err != nil:
			unread = append(unread, l)
		case u.RawQuery != "" || u.ForceQuery || strings.Contains(l, "?"):
			queried = append(queried, l)
		}
	}
	return links, queried, unread
}

// linkProblems reads body for Railway links and addresses. It returns how many links it
// read, and a problem for each link with a query string, each link that cannot be read,
// each deploy button's image and each template address, linked or not. The button's image
// is Railway's own file, the first thing in the path: a file of that name lower down, as
// an operator's own domain might serve one, is not it.
func linkProblems(body string) (read int, problems []linkProblem) {
	links, queried, unread := railwayLinks(body)
	for _, l := range queried {
		problems = append(problems, linkProblem{queryProblem, l})
	}
	for _, l := range unread {
		problems = append(problems, linkProblem{unreadProblem, l})
	}
	for _, m := range railwayAddress.FindAllStringSubmatch(body, -1) {
		address, segments := m[1], pathSegments(m[2])
		if buttonImage.MatchString(address) || len(segments) > 0 && segments[0] == "button.svg" {
			problems = append(problems, linkProblem{buttonProblem, address})
		}
		template := len(segments) > 0 && (segments[0] == "deploy" || segments[0] == "template") ||
			len(segments) > 1 && segments[0] == "new" && segments[1] == "template"
		if templateAddress.MatchString(address) || template {
			problems = append(problems, linkProblem{templateProblem, address})
		}
	}
	return len(links), problems
}

// kinds returns the kinds of the problems, each once, in the order found.
func kinds(problems []linkProblem) (out []string) {
	for _, p := range problems {
		if !slices.Contains(out, p.kind) {
			out = append(out, p.kind)
		}
	}
	return out
}

// TestTheRailwayLinksCarryNoQuery: the README and the setup guide hold at least one link
// to Railway; none carries a query string; and neither file holds a deploy button or the
// address of a Railway template. Planted buttons, template addresses and referral codes
// are refused by the same reading.
func TestTheRailwayLinksCarryNoQuery(t *testing.T) {
	read := 0
	for _, p := range []string{readmePath, guidePath} {
		body, err := os.ReadFile(p)
		if err != nil {
			t.Fatalf("read %s: %v", p, err)
		}
		n, problems := linkProblems(string(body))
		read += n
		for _, problem := range problems {
			t.Errorf("%s: %s", p, problem)
		}
	}
	if read == 0 {
		t.Fatal("no Railway link was read, so an absence of query strings, buttons and template addresses proves nothing")
	}

	// The controls that must be refused. Until Story 2.11 the README carried one deploy
	// button whose target was the template's link, and this test required it: every control
	// it then planted, the two targets it accepted among them, is refused now.
	button := func(target string) string {
		return "[![Deploy on Railway](https://railway.com/button.svg)](" + target + ")"
	}
	for _, c := range []struct{ text, kind string }{
		// Prose that names the template's page, and the two forms once accepted as a target.
		{"The template is at https://railway.com/deploy/mentor-scaffold, published from the supplier's workspace.", templateProblem},
		{"https://railway.com/deploy/mentor-scaffold", templateProblem},
		{"https://railway.com/new/template/abc_1", templateProblem},
		// The seven former button targets, each wrapped as a button: the image is refused
		// whatever the button points at, Railway's front page included.
		{button("https://railway.com/"), buttonProblem},
		{button("https://railway.com/deploy/"), buttonProblem},
		{button("https://railway.com/deploy/abc?utm_medium=integration"), buttonProblem},
		{button("https://railway.com/deploy/abc/?referralCode=x"), buttonProblem},
		{button("https://railway.com/deploy/abc#x"), buttonProblem},
		{button("https://railway.com/deploy/abc/"), buttonProblem},
		{button("https://railway.com/new/template/abc?referralCode=x"), buttonProblem},
		// The image alone, on either host, and in spellings the pattern does not reach.
		{"![Deploy on Railway](https://railway.com/button.svg)", buttonProblem},
		{"https://Railway.app/button.svg", buttonProblem},
		{"https://railway.com:443/button.svg", buttonProblem},
		{"https://railway.com//button.svg", buttonProblem},
		{"https://railway.com/%62utton.svg", buttonProblem},
		{"https://railway.com/x/../button.svg", buttonProblem},
		{"https://railway.com:443/button.svg#x", buttonProblem},
		// The image with a full stop after it, which only decision 6's own pattern reads.
		{"The image is https://railway.com/button.svg.", buttonProblem},
		// A template address on the other host, on a subdomain, without a scheme, with
		// nothing after it, and in spellings the pattern does not reach.
		{"https://railway.app/template/abc", templateProblem},
		{"https://www.Railway.com/Deploy/abc", templateProblem},
		{"see railway.com/deploy/abc for it", templateProblem},
		{"https://railway.com/deploy", templateProblem},
		{"https://railway.com/new/template", templateProblem},
		{"https://railway.com:443/deploy/abc", templateProblem},
		{"https://railway.com//deploy/abc", templateProblem},
		{"https://railway.com/./deploy/abc", templateProblem},
		{"https://railway.com/x/../deploy/abc", templateProblem},
		{"https://railway.com/%64eploy/abc", templateProblem},
		{"https://railway.com/new//%74emplate/abc", templateProblem},
		{"https://railway.com//template/abc", templateProblem},
		{"https://railway.com//Deploy/abc", templateProblem},
		{"https://railway.com//deploy#x", templateProblem},
		// The address with a comma after it, which only decision 6's own pattern reads.
		{"see railway.com/deploy, which lists them", templateProblem},
		// A link no address parser reads is refused as unread, not as carrying a query.
		{`<img src="https://railway.com\button.svg">`, unreadProblem},
	} {
		if _, problems := linkProblems(c.text); !slices.Contains(kinds(problems), c.kind) {
			t.Fatalf("the control was not refused as %s: %q -> %v", c.kind, c.text, problems)
		}
	}
	// Each button control above is refused for its image and not for its target alone:
	// the front page as a target leaves the image the one thing refused.
	if _, problems := linkProblems(button("https://railway.com/")); len(problems) != 1 || problems[0].kind != buttonProblem {
		t.Fatalf("a button that points at the front page was read as %v, want the button's image alone", problems)
	}

	// The controls that stay allowed, and each that is a link is read as one: Railway's
	// front page, its documentation, the pages whose paths only open like a template's or
	// hold "deploy" lower down, a file named like the button's that an operator's own
	// domain serves, and another site whose name ends in "railway".
	for _, allowed := range []string{
		"https://railway.com/",
		"https://docs.railway.com/",
		"https://docs.railway.com/deployments/github-autodeploys",
		"https://docs.railway.com/templates/create",
		"https://docs.railway.com/cli/deploy",
		"https://railway.com/deployments",
		"https://railway.com/new",
		"the generated domain, `<name>.up.railway.app`",
		"`<name>.up.railway.app/static/button.svg`",
		"See www.heritagerailway.com/deploy/timetable for trains.",
	} {
		n, problems := linkProblems(allowed)
		if len(problems) != 0 {
			t.Fatalf("an allowed control was refused: %q -> %v", allowed, problems)
		}
		if strings.HasPrefix(allowed, "https://") && n != 1 {
			t.Fatalf("an allowed link was not read as one link: %q -> %d", allowed, n)
		}
	}

	// A link with a referral code or any other query string is refused as before.
	for _, planted := range []string{
		"[Deploy](https://railway.com/deploy/abc?referralCode=x)",
		"[Deploy](HTTPS://RAILWAY.COM/deploy/abc?referralCode=x)",
		"[Deploy](https://Railway.app/deploy/abc?referralCode=x)",
		"[Deploy](https://user@railway.com/deploy/abc?ref=x)",
	} {
		if _, queried, _ := railwayLinks(planted); len(queried) != 1 {
			t.Fatalf("the control was not refused: %q", planted)
		}
	}
	if _, problems := linkProblems("[Docs](https://docs.railway.com/?utm_source=x)"); len(problems) != 1 || problems[0].kind != queryProblem {
		t.Fatalf("a documentation link with a query string was read as %v, want the query string alone", problems)
	}
}
