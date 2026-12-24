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
// an operator to a page that deploys nothing for them. A query string on a link to Railway
// is refused because a referral code or a tracking parameter in it would credit the
// supplier with, or report to it, an operator's arrival at Railway, when the supplier is to
// receive nothing from Railway about an operator (FR-5): the guide says so, and no link may
// contradict it.

const readmePath = "../../../README.md"

// railwayLink is any http or https link whose host is, or opens with, railway.com or
// railway.app or a subdomain of either, in any case and with or without a userinfo part,
// an empty one (https://@railway.com) included. It stops at whitespace and at the
// characters Markdown puts after a link. railwayLinks drops the ones whose host goes on as
// another site's name.
var railwayLink = regexp.MustCompile(`(?i)https?://(?:[^\s/@)\]>"'` + "`" + `]*@)?(?:[A-Za-z0-9-]+\.)*railway\.(?:com|app)\b[^\s)\]>"'` + "`" + `]*`)

// railwayAddress is railway.com or railway.app, or a subdomain of either, wherever it is
// written: linked or in prose, with or without a scheme or a port, in any case. The host
// opens the text, or follows a character that is no ASCII letter, digit or hyphen, or
// follows a hyphen that itself opens the text or follows no ASCII letter or digit (it may
// follow another hyphen): so a dash before the address does not hide it, and another site
// whose name only ends in "railway" (heritagerailway.com, docs-railway.com) is not read as
// Railway's, unless two hyphens, an underscore or a letter outside ASCII stand before the
// word (my--railway.com). Under the pattern's (?i), U+017F and U+212A count as the letters
// s and k. That refuses less than decision 6's "any match": the story's record says so.
// The first group is the address, up to whitespace or the characters Markdown puts after a
// link; the second is its path, which a slash opens, or the backslash a browser reads as one.
var railwayAddress = regexp.MustCompile(`(?i)(?:^-?|[^A-Za-z0-9-]|[^A-Za-z0-9]-)((?:[A-Za-z0-9-]+\.)*railway\.(?:com|app)\b(?::[0-9]+)?([/\\][^\s)\]>"'` + "`" + `]*)?)`)

// The two refusals of Story 2.11's decision 6, as it gives them: the image of Railway's
// deploy button, and the address of a template in any of Railway's forms. /deployments and
// /templates are other pages and are left alone.
var (
	buttonImage     = regexp.MustCompile(`(?i)railway\.(?:com|app)/button\.svg`)
	templateAddress = regexp.MustCompile(`(?i)railway\.(?:com|app)/(?:deploy|new/template|template)(?:[^A-Za-z0-9_-]|$)`)
)

// pathSegments returns an address's path as a lenient server or a browser would read it:
// without its query and fragment, with a backslash read as a slash, percent-decoded once
// where every escape in it is well formed, with empty and dot segments resolved, in lower
// case. The two patterns above read the
// text as written, and a numbered port after the host, a doubled slash, a dot segment, a
// percent-encoded letter or a backslash is a way past them. linkProblems reads these
// segments as well, and ends a word as opens says, so the punctuation of a sentence, a
// dash or closing emphasis straight after such an address does not hide it.
//
// What is left, and passes: a backslash escape or a character reference inside a Markdown
// address; a dot after the host, or a colon with no port; a line break or a tab inside an
// HTML attribute; a percent-encoded or mapped character in the host; a character that
// ends the reading (an apostrophe, a bracket, a backtick) inside the address, before a
// dot segment or before the query; a malformed escape beside a percent-encoded letter, in
// an address written with no scheme (with one, the link is refused as unreadable); a
// Railway address written straight after a letter, a digit, a percent-encoded slash or a
// single hyphen that follows one of those, which reads as another site's name; and, for
// the query rule, a link written with no scheme, with a scheme and no two slashes after it,
// or with two "@" before the host. GitHub renders several of these as the live address.
// None is written by accident, so they are named here and not chased (Story 2.11,
// decision 6).
func pathSegments(rawPath string) []string {
	if i := strings.IndexAny(rawPath, "?#"); i >= 0 {
		rawPath = rawPath[:i]
	}
	rawPath = strings.ReplaceAll(rawPath, `\`, "/")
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

// opens reports whether a path segment is word, or word followed by a character that
// decision 6's pattern reads as ending it: anything but a letter, a digit, an underscore
// or a hyphen. Most prose punctuation straight after an address is such a character. An
// underscore and a hyphen are not, so that /deploy_logs and /deploy-logs stay other pages;
// but underscores and hyphens with no letter or digit straight after them are closing
// emphasis or a dash, whatever punctuation follows, and two hyphens straight after the
// word are a dash whatever follows, and those end the word as well.
func opens(segment, word string) bool {
	rest, ok := strings.CutPrefix(segment, word)
	if !ok {
		return false
	}
	after := strings.TrimLeft(rest, "_-")
	return after == "" || strings.HasPrefix(rest, "--") ||
		!strings.ContainsAny(after[:1], "abcdefghijklmnopqrstuvwxyz0123456789")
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
		return fmt.Sprintf("the Railway link %q cannot be read as an address: write it so that it can be, with no query string", p.text)
	case buttonProblem:
		return fmt.Sprintf("a deploy button is present: %q is the button's image", p.text)
	default:
		return fmt.Sprintf("a template address is present: %q", p.text)
	}
}

// railwayName is Railway's name where it opens a host, at its longest; hostGoesOn is what
// makes the rest of the host another site's name: a dot or a hyphen, then a letter or a digit.
// A letter outside ASCII straight after the name is not read so: it may be the sentence
// going on in a script that puts no space after a link.
var (
	railwayName = regexp.MustCompile(`(?i)^(?:[a-z0-9-]+\.)*railway\.(?:com|app)`)
	hostGoesOn  = regexp.MustCompile(`^[.-]+[\pL\pN]`)
)

// railwayHost reports whether host is railway.com or railway.app, or a subdomain of either.
// The link pattern takes what follows the host with it, so the host Go parses may end in a
// sentence's punctuation (a comma, closing asterisks, an em dash) or in a character a
// browser drops or maps: such a host is still Railway's. Where it opens with Railway's name
// it is another site's only where hostGoesOn says the name goes on, which two hyphens and a
// word do. An underscore straight after the host is not this function's to read: the link
// pattern needs a word boundary there, and reads no link.
func railwayHost(host string) bool {
	name := railwayName.FindString(host)
	return name != "" && !hostGoesOn.MatchString(host[len(name):])
}

// railwayLinks returns the Railway links in body, the ones among them that carry a query
// string, and the ones Go's parser cannot read as an address at all. A link that reads,
// and whose host railwayHost calls another site's, is not Railway's: it is not counted,
// and it is not held to the query rule.
func railwayLinks(body string) (links, queried, unread []string) {
	for _, l := range railwayLink.FindAllString(body, -1) {
		u, err := url.Parse(l)
		if err == nil && !railwayHost(u.Hostname()) {
			continue
		}
		links = append(links, l)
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
		if buttonImage.MatchString(address) || len(segments) > 0 && strings.HasPrefix(segments[0], "button.svg") {
			problems = append(problems, linkProblem{buttonProblem, address})
		}
		template := len(segments) > 0 && (opens(segments[0], "deploy") || opens(segments[0], "template")) ||
			len(segments) > 1 && segments[0] == "new" && opens(segments[1], "template")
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
		// The image with a full stop after it.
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
		// The address with a comma after it.
		{"see railway.com/deploy, which lists them", templateProblem},
		// The widened spellings with prose punctuation straight after them.
		{"See https://railway.com:443/deploy.", templateProblem},
		{"see railway.com//deploy, which lists them", templateProblem},
		{"**https://railway.com:443/new/template**", templateProblem},
		{"It was at https://railway.com:443/template.", templateProblem},
		{"The image was https://railway.com//button.svg.", buttonProblem},
		// Decision 6's own patterns, where only they read: an address inside another's path.
		{"https://railway.com/x,Railway.App/Button.svg", buttonProblem},
		{"https://railway.com/x,Railway.App/Deploy/abc", templateProblem},
		{"https://railway.com/x,Railway.App/New/Template/abc", templateProblem},
		{"https://railway.com/x,Railway.App/Template/abc", templateProblem},
		{"https://railway.app/x,Railway.Com/Button.svg", buttonProblem},
		{"https://railway.app/x,Railway.Com/Deploy/abc", templateProblem},
		// A bare template address inside underscore emphasis, and before a dash.
		{"__https://railway.com/deploy__", templateProblem},
		{"_railway.com/template_", templateProblem},
		{"__https://railway.com:443/new/template__", templateProblem},
		{"The old way--railway.com/deploy--is gone.", templateProblem},
		// The same with the sentence's punctuation after the closing emphasis.
		{"It was at _https://railway.com/deploy_.", templateProblem},
		{"See __https://railway.com:443/template__, which lists them.", templateProblem},
		{"**_railway.com/new/template_**", templateProblem},
		// A widened spelling before a semicolon, and before a full stop with no space after it.
		{"See https://railway.com:443/deploy; it lists them.", templateProblem},
		{"See https://railway.com:443/deploy.Then go on.", templateProblem},
		// A link Go's parser does not read is refused as unread, not as carrying a query.
		// A browser reads its backslash as a slash, so it is the button's image as well,
		// and so is the image reached through a backslash and a dot segment.
		{`<img src="https://railway.com\button.svg">`, unreadProblem},
		{`<img src="https://railway.com\button.svg">`, buttonProblem},
		{`<img src="https://railway.com/x\../button.svg">`, buttonProblem},
		// An address that opens the text, one inside underscore emphasis and one straight
		// after a dash, each in a spelling only the segments read.
		{"railway.com:443/deploy/abc", templateProblem},
		{"_railway.com:443/deploy/abc_", templateProblem},
		{"The old way--railway.com:443/deploy/abc--is gone.", templateProblem},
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
		"https://web-production-1a2b.up.railway.app/",
		"See www.heritagerailway.com/deploy/timetable for trains.",
		"https://docs.railway.com/deploy-logs",
		"https://docs.railway.com/reference/template",
		"https://railway.com/new/github",
		"See docs-railway.com/deploy/x and 1railway.com/deploy/x, which are other sites.",
		"https://docs.railway.com/deploy_logs",
		"https://docs.railway.com/deploy2",
		// A fragment is no part of the path: the dot segment in this one resolves nothing.
		"the page docs.railway.com/x#/../deploy",
		// A bare link with a sentence's punctuation straight after its host is still one link.
		"https://docs.railway.com, and GitHub's",
		"https://railway.com; then",
		"https://railway.com\u2014the host",
		// Pages whose paths only open like a template's, in spellings only the segments read.
		"https://railway.com:443/new/templates",
		"_https://docs.railway.com:443/deploy_logs_.",
	} {
		n, problems := linkProblems(allowed)
		if len(problems) != 0 {
			t.Fatalf("an allowed control was refused: %q -> %v", allowed, problems)
		}
		if strings.HasPrefix(allowed, "https://") && n != 1 {
			t.Fatalf("an allowed link was not read as one link: %q -> %d", allowed, n)
		}
	}

	// The problem quotes the address alone, without the character before it.
	if _, problems := linkProblems("(railway.com/deploy/abc)"); len(problems) != 1 || problems[0].text != "railway.com/deploy/abc" {
		t.Fatalf("the address in brackets was read as %v, want it quoted alone", problems)
	}

	// A link to another site whose name opens with Railway's is not counted as a Railway link.
	if n, _ := linkProblems("https://railway.com.example.org/x"); n != 0 {
		t.Fatalf("a link to another site was counted as %d Railway links", n)
	}
	if n, _ := linkProblems("https://railway.com-example.org/x"); n != 0 {
		t.Fatalf("a link to another site, named with a hyphen, was counted as %d Railway links", n)
	}
	// A subdomain of Railway's that holds Railway's other name is Railway's.
	if n, _ := linkProblems("https://railway.app.railway.com/x"); n != 1 {
		t.Fatalf("a subdomain of Railway's was counted as %d Railway links", n)
	}
	// Nor is another site's query string Railway's to refuse.
	if n, problems := linkProblems("https://railway.com.example.org/?x=1"); n != 0 || len(problems) != 0 {
		t.Fatalf("a link to another site with a query string was read as %d Railway links and %v", n, problems)
	}

	// A link with a referral code or any other query string is refused as before. The ninth
	// has an empty userinfo part, which the link pattern admits; the last two have a "?"
	// inside the fragment, which Go's parser does not call a query and which only the
	// reading's own clause refuses, since a page's script can still read it.
	for _, planted := range []string{
		"[Deploy](https://railway.com/deploy/abc?referralCode=x)",
		"[Deploy](HTTPS://RAILWAY.COM/deploy/abc?referralCode=x)",
		"[Deploy](https://Railway.app/deploy/abc?referralCode=x)",
		"[Deploy](https://user@railway.com/deploy/abc?ref=x)",
		"[Railway](https://railway.com./?referralCode=abc)",
		"[Railway](https://railway.com:443/?referralCode=abc)",
		"[Railway](https://railway.com\u00ad/?referralCode=abc)",
		"[Railway](https://railway.com\u200b/?referralCode=abc)",
		"[Railway](https://@railway.com/?referralCode=abc)",
		"[Railway](https://railway.com/#?referralCode=abc)",
		"[Railway](https://railway.com/#x?y)",
	} {
		if _, queried, _ := railwayLinks(planted); len(queried) != 1 {
			t.Fatalf("the control was not refused: %q", planted)
		}
	}
	if _, problems := linkProblems("[Docs](https://docs.railway.com/?utm_source=x)"); len(problems) != 1 || problems[0].kind != queryProblem {
		t.Fatalf("a documentation link with a query string was read as %v, want the query string alone", problems)
	}
}
