package main

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"mentor.example/server/config"
)

const guidePath = "../../../docs/setup-guide.md"

// The headings the two variable tables follow in the guide.
const (
	migratorHeading = "### The migrator"
	instanceHeading = "### The instance"
)

// platformVariables are the variables the guide may give the instance that config does not
// read: PORT is Railway's, and names the port the image listens on (the image's
// INSTANCE_ADDR).
var platformVariables = []string{"PORT"}

// instanceReferences are the Postgres service's variables an instance value may reference:
// the private domain and the database name hold no credential. Every other reference to
// the Postgres service is read as a credential, whatever it is named, so a variable Railway
// adds later is refused until it is allowed here.
var instanceReferences = []string{"RAILWAY_PRIVATE_DOMAIN", "PGDATABASE"}

var (
	// A reference to the Postgres service's variable, however the service name is cased.
	postgresReference = regexp.MustCompile(`(?i)\$\{\{\s*postgres\.([A-Za-z0-9_]+)\s*\}\}`)
	// A URL with user information, and a credential given as a query key instead.
	userInfo      = regexp.MustCompile(`://[^\s/]*@`)
	credentialKey = regexp.MustCompile(`(?i)[?&](password|user|passfile)=`)
)

// credentialed reports whether a value carries a database credential: a reference to the
// Postgres service other than the allowed ones, user information in a URL, or a user or
// password query key.
func credentialed(value string, allowed []string) bool {
	for _, m := range postgresReference.FindAllStringSubmatch(value, -1) {
		if !slices.Contains(allowed, m[1]) {
			return true
		}
	}
	return userInfo.MatchString(value) || credentialKey.MatchString(value)
}

// templateFunction is a value only a Railway template fills: the secret function as
// Railway writes it, with its bracket straight after its name, or a function call that
// opens a reference's braces, however it is spaced. A value that says "a new secret (the
// output of ...)" holds no function and is not refused; nor is "secret (32)", with a space
// and outside a reference's braces, which is not Railway's form.
var templateFunction = regexp.MustCompile(`(?i)secret\(|\$\{\{\s*[A-Za-z_][A-Za-z0-9_]*\s*\(`)

// leftToATemplate says why a value is one only a template would fill, or returns "". No
// Railway template exists (Story 2.11): nothing prompts an operator for a value, and
// Railway documents its template functions for a template's variables only, so either
// would reach the service as the text the guide shows.
func leftToATemplate(value string) string {
	if strings.EqualFold(strings.TrimSpace(value), "prompted") {
		return "is `prompted`, and no template prompts for it"
	}
	if templateFunction.MatchString(value) {
		return "holds a template function, and no template evaluates it"
	}
	return ""
}

// variableTable reads the first table after heading whose first column is a variable: a
// name in backticks. It returns each variable's value, the second column with its
// backticks removed. A row whose first cell is in backticks but which does not read as a
// three-column variable row stops the test: a row the parser skipped would be a variable
// no rule saw.
func variableTable(t *testing.T, guide, heading string) map[string]string {
	t.Helper()
	guide = "\n" + strings.ReplaceAll(guide, "\r\n", "\n")
	i := strings.Index(guide, "\n"+heading+"\n")
	if i < 0 {
		t.Fatalf("the guide has no %q section", heading)
	}
	section := guide[i+len(heading)+2:]
	if j := strings.Index(section, "\n#"); j >= 0 {
		section = section[:j]
	}
	row := regexp.MustCompile("^\\| `([A-Z][A-Z0-9_]*)` \\| (.+?) \\| [^|]+ \\|$")
	loose := regexp.MustCompile("^\\| `[^`]*` \\|")
	out := map[string]string{}
	for _, line := range strings.Split(section, "\n") {
		m := row.FindStringSubmatch(line)
		if m == nil {
			if loose.MatchString(line) {
				t.Fatalf("%s holds a row the parser cannot read as a variable row: %q", heading, line)
			}
			continue
		}
		if _, dup := out[m[1]]; dup {
			t.Fatalf("%s gives %s twice", heading, m[1])
		}
		out[m[1]] = strings.Trim(strings.TrimSpace(m[2]), "`")
	}
	if len(out) == 0 {
		t.Fatalf("the guide's %q section holds no variable table", heading)
	}
	return out
}

// guideProblems holds the guide's two tables to config's by the four rules of Story 2.9's
// decision 2 and the fifth of Story 2.11's decision 6. Each problem begins with its rule's
// number.
func guideProblems(instance, migrator map[string]string, n config.VariableNames) []string {
	var problems []string
	sorted := func(m map[string]string) []string {
		keys := make([]string, 0, len(m))
		for k := range m {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		return keys
	}
	// Rule 1: every variable given is one its service reads, except a refused one (rule 3
	// names those) and the platform's PORT on the instance.
	for _, k := range sorted(instance) {
		if !slices.Contains(n.Refused, k) && !slices.Contains(n.Instance, k) && !slices.Contains(platformVariables, k) {
			problems = append(problems, fmt.Sprintf("rule 1: the instance is given %s, which config does not read", k))
		}
	}
	for _, k := range sorted(migrator) {
		if !slices.Contains(n.Refused, k) && !slices.Contains(n.Migrator, k) {
			problems = append(problems, fmt.Sprintf("rule 1: the migrator is given %s, which config does not read", k))
		}
	}
	// Rule 2: everything config requires of a console-enabled instance, and of the
	// migrator, is given.
	for _, k := range append(append([]string(nil), n.InstanceRequired...), n.ConsoleRequired...) {
		if _, ok := instance[k]; !ok {
			problems = append(problems, fmt.Sprintf("rule 2: the instance is not given %s, which config requires", k))
		}
	}
	for _, k := range n.MigratorRequired {
		if _, ok := migrator[k]; !ok {
			problems = append(problems, fmt.Sprintf("rule 2: the migrator is not given %s, which config requires", k))
		}
	}
	// Rule 3: no dependency variable is given to either service.
	for _, k := range sorted(instance) {
		if slices.Contains(n.Refused, k) {
			problems = append(problems, fmt.Sprintf("rule 3: the instance is given %s, which stops it starting", k))
		}
	}
	for _, k := range sorted(migrator) {
		if slices.Contains(n.Refused, k) {
			problems = append(problems, fmt.Sprintf("rule 3: the migrator is given %s, which stops it starting", k))
		}
	}
	// Rule 4: no instance value carries a credential, and on the migrator only DATABASE_URL.
	// A refused name is rule 3's alone, as in rule 1.
	for _, k := range sorted(instance) {
		if !slices.Contains(n.Refused, k) && credentialed(instance[k], instanceReferences) {
			problems = append(problems, fmt.Sprintf("rule 4: the instance's %s carries a database credential", k))
		}
	}
	for _, k := range sorted(migrator) {
		if k != "DATABASE_URL" && !slices.Contains(n.Refused, k) && credentialed(migrator[k], nil) {
			problems = append(problems, fmt.Sprintf("rule 4: the migrator's %s carries a database credential", k))
		}
	}
	// Rule 5: no value is left to a template: none reads `prompted`, and none holds a
	// template function.
	for _, k := range sorted(instance) {
		if why := leftToATemplate(instance[k]); why != "" {
			problems = append(problems, fmt.Sprintf("rule 5: the instance's %s %s", k, why))
		}
	}
	for _, k := range sorted(migrator) {
		if why := leftToATemplate(migrator[k]); why != "" {
			problems = append(problems, fmt.Sprintf("rule 5: the migrator's %s %s", k, why))
		}
	}
	return problems
}

func TestTheGuideMatchesConfig(t *testing.T) {
	guide := readFile(t, guidePath)
	instance := variableTable(t, guide, instanceHeading)
	migrator := variableTable(t, guide, migratorHeading)
	names := config.Variables()
	for _, p := range guideProblems(instance, migrator, names) {
		t.Errorf("docs/setup-guide.md: %s", p)
	}
	if !credentialed(migrator["DATABASE_URL"], nil) {
		t.Errorf("the migrator's DATABASE_URL, %q, is not the credentialed reference rule 4 reads", migrator["DATABASE_URL"])
	}

	// The plants start from a fixed clean pair of tables, not from the guide, so a fault in
	// the guide cannot leak into every plant.
	instance = map[string]string{
		"INSTANCE_DATABASE_URL":   "postgresql://db:5432/app?sslmode=require",
		"INSTANCE_SECRET":         "${{migrate.INSTANCE_SECRET}}",
		"PORT":                    "8080",
		"INSTANCE_CONSOLE_ORIGIN": "https://${{RAILWAY_PUBLIC_DOMAIN}}",
		"INSTANCE_VENDOR_API_KEY": "yours: your model vendor's API key",
		"INSTANCE_OPERATOR_EMAIL": "yours: the address your sign-in code is sent to",
		"INSTANCE_MAIL_HOST":      "yours: your mail relay's host name",
		"INSTANCE_MAIL_USERNAME":  "yours: your mail relay's user name",
		"INSTANCE_MAIL_PASSWORD":  "yours: your mail relay's password",
		"INSTANCE_MAIL_FROM":      "yours: the address the console's mail is sent from",
	}
	migrator = map[string]string{
		"DATABASE_URL":    "${{Postgres.DATABASE_URL}}?sslmode=require",
		"INSTANCE_SECRET": "yours: the output of openssl rand -hex 32",
	}
	if problems := guideProblems(instance, migrator, names); len(problems) != 0 {
		t.Fatalf("the clean tables the plants start from have problems: %q", problems)
	}
	// Honest values that speak of a secret, with a bracketed remark after the word, hold no
	// template function; and a value that only holds the word "prompted" is not the bare
	// word a template's variable carries.
	for _, honest := range []string{
		"yours: a new secret (the output of `openssl rand -hex 32`)",
		"yours: your relay's secret (its API key)",
		"yours: the address you are prompted for at sign-in",
	} {
		if why := leftToATemplate(honest); why != "" {
			t.Fatalf("the honest value %q was refused: it %s", honest, why)
		}
	}
	clone := func(m map[string]string) map[string]string {
		out := map[string]string{}
		for k, v := range m {
			out[k] = v
		}
		return out
	}
	for _, c := range []struct {
		name               string
		instance, migrator func(map[string]string)
		rule               string
	}{
		{"an extra instance variable config does not read", func(m map[string]string) { m["INSTANCE_EXTRA_SETTING"] = "1" }, nil, "rule 1"},
		{"INSTANCE_MAIL_FROM dropped", func(m map[string]string) { delete(m, "INSTANCE_MAIL_FROM") }, nil, "rule 2"},
		{"PGHOST on the migrator", nil, func(m map[string]string) { m["PGHOST"] = "${{Postgres.PGHOST}}" }, "rule 3"},
		{"the mail password from Postgres", func(m map[string]string) { m["INSTANCE_MAIL_PASSWORD"] = "${{Postgres.PGPASSWORD}}" }, nil, "rule 4"},
		{"a URL with a password on the instance", func(m map[string]string) {
			m["INSTANCE_DATABASE_URL"] = "postgresql://someone:" + "placeholder@db:5432/app?sslmode=require"
		}, nil, "rule 4"},
		{"a password as a query key", func(m map[string]string) {
			m["INSTANCE_DATABASE_URL"] = "postgresql://db:5432/app?sslmode=require&password=placeholder"
		}, nil, "rule 4"},
		{"a reference with the service name in lower case", func(m map[string]string) { m["INSTANCE_MAIL_PASSWORD"] = "${{postgres.PGPASSWORD}}" }, nil, "rule 4"},
		{"a Postgres reference not on the allowed list", func(m map[string]string) { m["INSTANCE_DATABASE_URL"] = "${{Postgres.DATABASE_PRIVATE_URL}}" }, nil, "rule 4"},
		{"a Postgres reference on the migrator's secret", nil, func(m map[string]string) { m["INSTANCE_SECRET"] = "${{Postgres.RAILWAY_PRIVATE_DOMAIN}}" }, "rule 4"},
		{"an instance value left as prompted", func(m map[string]string) { m["INSTANCE_MAIL_HOST"] = "prompted" }, nil, "rule 5"},
		{"an instance value left as Prompted, with a space", func(m map[string]string) { m["INSTANCE_VENDOR_API_KEY"] = " Prompted" }, nil, "rule 5"},
		{"the migrator's secret as the template function", nil, func(m map[string]string) { m["INSTANCE_SECRET"] = "${{secret(64, \"abcdef0123456789\")}}" }, "rule 5"},
		{"the migrator's secret as the template function, spaced", nil, func(m map[string]string) { m["INSTANCE_SECRET"] = "${{ Secret (32) }}" }, "rule 5"},
		{"the migrator's secret as the function with no braces", nil, func(m map[string]string) { m["INSTANCE_SECRET"] = "secret(32)" }, "rule 5"},
		{"the function with no braces, after other words", nil, func(m map[string]string) { m["INSTANCE_SECRET"] = "generated: secret(32)" }, "rule 5"},
		{"the function with no braces, in capitals", nil, func(m map[string]string) { m["INSTANCE_SECRET"] = "SECRET(32)" }, "rule 5"},
		{"the function with no braces, after an underscore", nil, func(m map[string]string) { m["INSTANCE_SECRET"] = "my_secret(32)" }, "rule 5"},
		{"another template function on the instance", func(m map[string]string) { m["PORT"] = "${{randomInt(1024, 65535)}}" }, nil, "rule 5"},
	} {
		i, m := clone(instance), clone(migrator)
		if c.instance != nil {
			c.instance(i)
		}
		if c.migrator != nil {
			c.migrator(m)
		}
		problems := guideProblems(i, m, names)
		if len(problems) == 0 {
			t.Errorf("%s: no rule caught it", c.name)
		}
		for _, p := range problems {
			if !strings.HasPrefix(p, c.rule+":") {
				t.Errorf("%s: caught by %q, want %s only", c.name, p, c.rule)
			}
		}
	}
}

// The operator's walk (Story 2.11, decision 6; AC 3 and AC 4).

// walkHeadings are the guide's sections that walk an operator from the template to a
// deploy CI has passed, in the order the acceptance text gives. Each is one whole line of
// the guide, exactly once.
var walkHeadings = []string{
	"## Your own private repository",
	"## The Railway project",
	"## Wait for CI",
	"## Protect your default branch",
	"## What the supplier receives",
}

// supplierSentence is what the guide says the supplier receives from Railway (AC 4), word
// for word.
const supplierSentence = "The supplier receives nothing from Railway about you, your project or your deploys."

// refusedPhrases are what the guide no longer describes: eject, a marketplace and a
// template's author. Two are Story 2.11's decision 6 widened. The first needs "eject" to
// open the line or to follow anything but an ASCII letter, so "rejected" is not refused, and
// Markdown's underscore emphasis, which a word boundary reads as part of the word, does
// not hide it. In the third the apostrophe may be the typeset one.
var refusedPhrases = []*regexp.Regexp{
	regexp.MustCompile(`(?:^|[^A-Za-z])(?i:eject)`),
	regexp.MustCompile(`(?i)marketplace`),
	regexp.MustCompile(`(?i)template(['’]s)?[ -]author`),
}

// walkProblems holds the guide to the operator's walk: the five headings, each once and in
// order; the supplier's sentence; and none of the refused phrases. Each problem begins
// with its kind.
func walkProblems(guide string) []string {
	guide = strings.ReplaceAll(guide, "\r\n", "\n")
	lines := strings.Split(guide, "\n")
	var problems []string
	last, lastHeading := -1, ""
	for _, h := range walkHeadings {
		var at []int
		for i, l := range lines {
			if l == h {
				at = append(at, i)
			}
		}
		switch {
		case len(at) == 0:
			problems = append(problems, fmt.Sprintf("heading missing: no line of the guide is exactly %q", h))
		case len(at) > 1:
			problems = append(problems, fmt.Sprintf("heading twice: %q is on %d lines", h, len(at)))
		case at[0] < last:
			problems = append(problems, fmt.Sprintf("order: %q comes before %q, which it should follow", h, lastHeading))
		default:
			last, lastHeading = at[0], h
		}
	}
	if !strings.Contains(guide, supplierSentence) {
		problems = append(problems, fmt.Sprintf("sentence missing: the guide does not say %q", supplierSentence))
	}
	for i, l := range lines {
		for k, r := range refusedPhrases {
			if m := r.FindString(l); m != "" {
				// The first pattern may take the character before the word with it.
				if k == 0 {
					m = m[len(m)-len("eject"):]
				}
				problems = append(problems, fmt.Sprintf("refused phrase: line %d holds %q", i+1, m))
			}
		}
	}
	return problems
}

func TestTheGuideWalksTheOperatorsOwnCopy(t *testing.T) {
	for _, p := range walkProblems(readFile(t, guidePath)) {
		t.Errorf("docs/setup-guide.md: %s", p)
	}

	// The plants start from a fixed clean text, asserted clean, not from the guide, so a
	// fault in the guide cannot leak into every plant. It holds what a careless pattern
	// would refuse: the word "rejected", and a template's author named another way.
	clean := strings.Join([]string{
		"# Setup guide",
		"",
		"## What you need",
		"",
		"## Your own private repository",
		"",
		"Generate it from the template.",
		"",
		"## The Railway project",
		"",
		"### Postgres",
		"",
		"## Wait for CI",
		"",
		"## Protect your default branch",
		"",
		"A commit CI rejected never deploys to your project. Rejected commits stay where they are.",
		"",
		"## What the supplier receives",
		"",
		supplierSentence + " The author of a published template is shown totals, and no template is published.",
		"",
		"## Updates",
		"",
	}, "\n")
	if problems := walkProblems(clean); len(problems) != 0 {
		t.Fatalf("the clean text the plants start from has problems: %q", problems)
	}
	replace := func(old, new string) func(string) string {
		return func(g string) string {
			if !strings.Contains(g, old) {
				t.Fatalf("the plant found no %q in the clean text", old)
			}
			return strings.Replace(g, old, new, 1)
		}
	}
	add := func(line string) func(string) string {
		return func(g string) string { return g + line + "\n" }
	}
	type plant struct {
		name  string
		plant func(string) string
		kind  string
	}
	plants := []plant{
		{"Wait for CI and the branch protection swapped", func(g string) string {
			g = replace("## Wait for CI", "## SWAP")(g)
			g = replace("## Protect your default branch", "## Wait for CI")(g)
			return replace("## SWAP", "## Protect your default branch")(g)
		}, "order"},
		{"the first section moved last", func(g string) string {
			return add("## Your own private repository")(replace("## Your own private repository\n", "")(g))
		}, "order"},
		{"a heading repeated lower down", add("## Wait for CI"), "heading twice"},
		{"a heading at another level", replace("## Wait for CI", "### Wait for CI"), "heading missing"},
		{"a heading with more on its line", replace("## Wait for CI", "## Wait for CI on both services"), "heading missing"},
		{"a heading with spaces after it", replace("## Wait for CI\n", "## Wait for CI  \n"), "heading missing"},
		{"the sentence deleted", replace(supplierSentence, ""), "sentence missing"},
		{"the sentence reworded", replace("receives nothing from Railway", "receives no report from Railway"), "sentence missing"},
		{"the sentence in capitals", replace(supplierSentence, strings.ToUpper(supplierSentence)), "sentence missing"},
		{"the sentence with another end", replace("your project or your deploys.", "your project or your billing."), "sentence missing"},
		{"the sentence with another opening", replace("The supplier receives nothing", "Your supplier's bank receives nothing"), "sentence missing"},
		{"the sentence run on", replace(supplierSentence, strings.TrimSuffix(supplierSentence, ".")+" and so on."), "sentence missing"},
		{"eject as a step, in underscore emphasis", add("1. __Eject both services to your own GitHub.__"), "refused phrase"},
		{"eject as a button's name, in underscore emphasis", add("In each service's settings click _Eject_."), "refused phrase"},
		{"a Template Author, in capitals", add("What a Template Author sees is not described."), "refused phrase"},
		{"eject as a step", add("1. **Eject both services to your own GitHub.**"), "refused phrase"},
		{"eject opening a line", add("Eject both services to your own GitHub."), "refused phrase"},
		{"eject after a long s, which is no ASCII letter", add("A mi\u017feject is a typing slip."), "refused phrase"},
		{"a service that is not ejected", add("A service that is not ejected never deploys a new commit."), "refused phrase"},
		{"the marketplace", add("The template is published on Railway's marketplace."), "refused phrase"},
		{"the marketplace in capitals", add("See the MARKETPLACE card."), "refused phrase"},
		{"marketplaces", add("Railway's marketplaces list it."), "refused phrase"},
		{"template authors", add("Railway pays template authors a share."), "refused phrase"},
		{"a template author", add("What Railway reports to a template author is listed here."), "refused phrase"},
		{"the template's author", add("## What Railway tells the template's author"), "refused phrase"},
		{"the template’s author, with a typeset apostrophe", add("Railway shows the template’s author a total."), "refused phrase"},
		{"the template-author share", add("The template-author share is the supplier's only income."), "refused phrase"},
	}
	// The five are written out here, not taken from walkHeadings: a line dropped from that
	// list would drop its own plant with it.
	for _, h := range []string{
		"## Your own private repository",
		"## The Railway project",
		"## Wait for CI",
		"## Protect your default branch",
		"## What the supplier receives",
	} {
		plants = append(plants, plant{"the heading " + h + " deleted", replace(h+"\n", ""), "heading missing"})
	}
	for _, c := range plants {
		problems := walkProblems(c.plant(clean))
		if len(problems) == 0 {
			t.Errorf("%s: nothing caught it", c.name)
		}
		for _, p := range problems {
			if !strings.HasPrefix(p, c.kind+":") {
				t.Errorf("%s: caught as %q, want %s only", c.name, p, c.kind)
			}
		}
	}
	// The message quotes the word as it is written, without the character before it.
	for _, line := range []string{"In each service's settings click _Eject_.", "Un café: éeject."} {
		problems := walkProblems(add(line)(clean))
		if len(problems) != 1 || !strings.HasSuffix(problems[0], `holds "Eject"`) && !strings.HasSuffix(problems[0], `holds "eject"`) {
			t.Errorf("%q: reported as %q, want the word quoted alone", line, problems)
		}
	}
}
