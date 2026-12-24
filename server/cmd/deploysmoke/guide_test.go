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

// placeholderWrap is what an editor may put round a placeholder word and nothing else:
// spaces of either kind, emphasis, backticks, brackets, quotes and a sentence's punctuation.
// It is trimmed from both ends before the word is compared, so *prompted*, (prompted) and
// "prompted." are the bare word too. A value with other words in it, "yours: prompted" or
// "prompted at deploy", is not: rule 5 reads the whole value, and such a value is left
// (Story 2.11's record).
const placeholderWrap = " \t\u00a0*_~\"'`()[]{}<>.,:;!?"

// leftToATemplate says why a value is one only a template would fill, or returns "". No
// Railway template exists (Story 2.11): nothing prompts an operator for a value, and
// Railway documents its template functions for a template's variables only, so either
// would reach the service as the text the guide shows.
func leftToATemplate(value string) string {
	if strings.EqualFold(strings.Trim(value, placeholderWrap), "prompted") {
		return "is `prompted`, and no template prompts for it"
	}
	if templateFunction.MatchString(value) {
		return "holds a template function, and no template evaluates it"
	}
	return ""
}

var (
	// variableRow is a variable row as the guide writes one: outer pipes with single spaces
	// inside them, the name in backticks, then exactly two more cells, and no pipe inside a
	// cell. A pipe in a cell, escaped or not, moved the column boundary and was read silently
	// into the value until the code review of Story 2.11; now the row does not read.
	variableRow = regexp.MustCompile("^\\| `([A-Z][A-Z0-9_]*)` \\| ([^|]+) \\| ([^|]+) \\|$")
	// looseRow is any line that opens like a variable row, however it is spaced: with or
	// without an outer pipe, indented or not, and a first cell that holds a backticked name,
	// or an upper-case name of three characters or more with or without backticks and with
	// anything round it, then a pipe. One that variableRow does not read stops the test,
	// since a row the parser skipped or misread would be a variable no rule saw. A prose
	// line that opens with a backticked name and no pipe after it is not a row, and nor is
	// a settings row whose first cell is a plain word ("Start command").
	looseRow = regexp.MustCompile("^\\s*\\|?\\s*(?:[*_]*`[^`]*`[*_]*\\s*|[^|]*\\b[A-Z][A-Z0-9_]{2,}\\b[^|]*)\\|")
)

// readVariableTable reads the first table after heading whose first column is a variable: a
// name in backticks. It returns each variable's value, the second column with its
// backticks removed, or an error where the parser cannot be trusted: no such section, no
// table in it, a variable given twice, or a row that opens like a variable row and does
// not read as one. The section ends at the next heading of any level.
func readVariableTable(guide, heading string) (map[string]string, error) {
	guide = "\n" + strings.ReplaceAll(guide, "\r\n", "\n")
	i := strings.Index(guide, "\n"+heading+"\n")
	if i < 0 {
		return nil, fmt.Errorf("the guide has no %q section", heading)
	}
	section := guide[i+len(heading)+2:]
	if j := strings.Index(section, "\n#"); j >= 0 {
		section = section[:j]
	}
	out := map[string]string{}
	for _, line := range strings.Split(section, "\n") {
		m := variableRow.FindStringSubmatch(line)
		if m == nil {
			if looseRow.MatchString(line) {
				return nil, fmt.Errorf("%s holds a row the parser cannot read as a variable row: %q", heading, line)
			}
			continue
		}
		if _, dup := out[m[1]]; dup {
			return nil, fmt.Errorf("%s gives %s twice", heading, m[1])
		}
		out[m[1]] = strings.Trim(strings.TrimSpace(m[2]), "`")
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("the guide's %q section holds no variable table", heading)
	}
	return out, nil
}

// variableTable is readVariableTable with its error stopping the test.
func variableTable(t *testing.T, guide, heading string) map[string]string {
	t.Helper()
	out, err := readVariableTable(guide, heading)
	if err != nil {
		t.Fatal(err)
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
		{"an instance value left as prompted, in emphasis", func(m map[string]string) { m["INSTANCE_MAIL_HOST"] = "*prompted*" }, nil, "rule 5"},
		{"an instance value left as Prompted, in bold", func(m map[string]string) { m["INSTANCE_MAIL_HOST"] = "**Prompted**" }, nil, "rule 5"},
		{"an instance value left as prompted, in brackets", func(m map[string]string) { m["INSTANCE_MAIL_HOST"] = "(prompted)" }, nil, "rule 5"},
		{"an instance value left as prompted, with a full stop", func(m map[string]string) { m["INSTANCE_MAIL_HOST"] = "prompted." }, nil, "rule 5"},
		{"an instance value left as prompted, in quotes", func(m map[string]string) { m["INSTANCE_MAIL_HOST"] = "\"prompted\"" }, nil, "rule 5"},
		{"an instance value left as prompted, in underscores", func(m map[string]string) { m["INSTANCE_MAIL_HOST"] = "_prompted_" }, nil, "rule 5"},
		{"an instance value left as prompted, with a no-break space", func(m map[string]string) { m["INSTANCE_MAIL_HOST"] = "prompted\u00a0" }, nil, "rule 5"},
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

// TestTheVariableTableParserRefusesWhatItCannotRead: a row the parser cannot read as a
// variable row stops the test instead of being skipped or misread, however it is spaced,
// and a cell holds no pipe (the code review of Story 2.11).
func TestTheVariableTableParserRefusesWhatItCannotRead(t *testing.T) {
	good := "| `DATABASE_URL` | `${{Postgres.DATABASE_URL}}?sslmode=require` | The superuser's URL. |"
	table := func(rows ...string) string {
		return strings.Join([]string{
			"# Setup guide",
			"",
			"### The migrator",
			"",
			"| Setting | Value |",
			"| --- | --- |",
			"| Name | `migrate`: the instance refers to it by this name |",
			"| Start command | `/migrate` |",
			"| Public networking | none |",
			"",
			"| Variable | Value | What it is |",
			"| --- | --- | --- |",
			strings.Join(rows, "\n"),
			"",
			"`INSTANCE_MAIL_PORT` and `INSTANCE_MAIL_TLS` are not set: they keep their defaults.",
			"",
			"### The instance",
			"",
			"| Variable | Value | What it is |",
			"| --- | --- | --- |",
			"| `PORT` | `8080` | The port. |",
			"",
		}, "\n")
	}
	// The clean text reads: one variable, its value with the backticks removed; the settings
	// rows above the table and the prose line that opens with a backticked name are no rows.
	if got, err := readVariableTable(table(good), migratorHeading); err != nil || len(got) != 1 || got["DATABASE_URL"] != "${{Postgres.DATABASE_URL}}?sslmode=require" {
		t.Fatalf("the clean table read as %v, %v", got, err)
	}
	if got, err := readVariableTable(table(good), instanceHeading); err != nil || len(got) != 1 || got["PORT"] != "8080" {
		t.Fatalf("the instance's table read as %v, %v", got, err)
	}
	for _, c := range []struct{ name, row, want string }{
		{"a row with tight pipes", "|`INSTANCE_SECRET`|${{Postgres.PGPASSWORD}}|x|", "cannot read"},
		{"an indented row", " | `INSTANCE_SECRET` | ${{Postgres.PGPASSWORD}} | x |", "cannot read"},
		{"a row with no outer pipes", "`INSTANCE_SECRET` | ${{Postgres.PGPASSWORD}} | x", "cannot read"},
		{"a row with its name in bold", "| **`INSTANCE_SECRET`** | ${{Postgres.PGPASSWORD}} | x |", "cannot read"},
		{"a row with its name in bold and no backticks", "| **INSTANCE_SECRET** | ${{Postgres.PGPASSWORD}} | x |", "cannot read"},
		{"a row with its name in no backticks", "| INSTANCE_SECRET | ${{Postgres.PGPASSWORD}} | x |", "cannot read"},
		{"a row with more than the name in its first cell", "| `INSTANCE_SECRET` (optional) | ${{Postgres.PGPASSWORD}} | x |", "cannot read"},
		{"a row of four cells", "| `INSTANCE_SECRET` | prompted | yes | x |", "cannot read"},
		{"a row of two cells", "| `INSTANCE_SECRET` | prompted |", "cannot read"},
		{"a pipe with spaces in the value", "| `INSTANCE_SECRET` | 8080 | 9090 | the ports |", "cannot read"},
		{"an escaped pipe in the value", "| `INSTANCE_SECRET` | 8080 \\| 9090 | the ports |", "cannot read"},
		{"a name in lower case", "| `instance_secret` | prompted | x |", "cannot read"},
		{"a variable given twice", good + "\n" + good, "twice"},
	} {
		got, err := readVariableTable(table(good, c.row), migratorHeading)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: read as %v with error %v, want an error saying %q", c.name, got, err, c.want)
		}
	}
	for _, c := range []struct{ name, guide, want string }{
		{"a missing section", strings.Replace(table(good), "### The migrator", "### The migration service", 1), "has no"},
		{"a sub-heading before the table", strings.Replace(table(good), "### The migrator\n", "### The migrator\n\n#### Note\n", 1), "holds no variable table"},
		{"a section with no table", strings.Replace(table(good), good+"\n", "", 1), "holds no variable table"},
	} {
		got, err := readVariableTable(c.guide, migratorHeading)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: read as %v with error %v, want an error saying %q", c.name, got, err, c.want)
		}
	}
}

// The watch paths (AD-13): the three lines each service is given, so that a commit that
// changes only content/ rebuilds nothing and every other commit rebuilds the instance.
const (
	watchHeading = "## Watch paths"
	watchAfter   = "## Protect your default branch"
	watchBefore  = "## What a deploy does"
	watchBlock   = "\n```text\n**\n!/content/\n!/content/**\n```\n"
)

// watchProblems holds the guide's section on the watch paths: its heading once and in its
// place, the block of three lines whole and alone, both services, and the reports' branch.
func watchProblems(guide string) []string {
	text := "\n" + strings.ReplaceAll(guide, "\r\n", "\n") + "\n"
	at := map[string]int{}
	for _, h := range []string{watchAfter, watchHeading, watchBefore} {
		if n := strings.Count(text, "\n"+h+"\n"); n != 1 {
			return []string{fmt.Sprintf("the heading %q is on %d lines, want one", h, n)}
		}
		at[h] = strings.Index(text, "\n"+h+"\n")
	}
	if !(at[watchAfter] < at[watchHeading] && at[watchHeading] < at[watchBefore]) {
		return []string{fmt.Sprintf("%q is not between %q and %q", watchHeading, watchAfter, watchBefore)}
	}
	section := text[at[watchHeading]+len(watchHeading)+1:]
	if end := strings.Index(section, "\n## "); end >= 0 {
		section = section[:end+1]
	}
	var problems []string
	if !strings.Contains(section, watchBlock) {
		problems = append(problems, "the section does not hold the three watch paths in a block of their own")
	}
	if n := strings.Count(section, "\n```"); n != 2 {
		problems = append(problems, fmt.Sprintf("the section holds %d code fences, want the one block's two", n))
	}
	for _, name := range []string{"`migrate`", "`instance`", "`conformance-reports`"} {
		if !strings.Contains(section, name) {
			problems = append(problems, "the section does not name "+name)
		}
	}
	return problems
}

func TestTheGuideGivesTheWatchPaths(t *testing.T) {
	for _, p := range watchProblems(readFile(t, guidePath)) {
		t.Errorf("docs/setup-guide.md: %s", p)
	}

	section := watchHeading + "\n\nIn each of `migrate` and `instance`:\n" + watchBlock + "\nCI writes `conformance-reports`.\n\n"
	clean := "# Guide\n\n## Wait for CI\n\n" + watchAfter + "\n\nText.\n\n" + section + watchBefore + "\n"
	if p := watchProblems(clean); len(p) != 0 {
		t.Fatalf("control: the clean text has problems %q", p)
	}
	for _, c := range []struct{ name, guide, want string }{
		{"no section", strings.Replace(clean, section, "", 1), "is on 0 lines"},
		{"the section twice", strings.Replace(clean, section, section+section, 1), "is on 2 lines"},
		{"the section above Wait for CI", strings.Replace(strings.Replace(clean, section, "", 1), "## Wait for CI", section+"## Wait for CI", 1), "is not between"},
		{"the section at the end", strings.Replace(clean, section, "", 1) + section, "is not between"},
		{"two lines of the three", strings.Replace(clean, "!/content/\n", "", 1), "the three watch paths"},
		{"a narrower first line", strings.Replace(clean, "\n**\n", "\nserver/**\n", 1), "the three watch paths"},
		{"a fourth line", strings.Replace(clean, "!/content/**\n", "!/content/**\n!/docs/**\n", 1), "the three watch paths"},
		{"a second block", strings.Replace(clean, "CI writes", "```text\n**\n```\n\nCI writes", 1), "4 code fences"},
		{"one service", strings.Replace(clean, "`migrate` and ", "", 1), "does not name `migrate`"},
		{"no reports' branch", strings.Replace(clean, "`conformance-reports`", "a branch", 1), "does not name `conformance-reports`"},
	} {
		if p := strings.Join(watchProblems(c.guide), "\n"); !strings.Contains(p, c.want) {
			t.Errorf("control: %s: problems %q, want one holding %q", c.name, p, c.want)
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
// for word, and supplierHeading is the section it sits in.
const (
	supplierSentence = "The supplier receives nothing from Railway about you, your project or your deploys."
	supplierHeading  = "## What the supplier receives"
)

// refusedPhrases are what the guide no longer describes: eject, a marketplace and a
// template's author (AC 4). Two are Story 2.11's decision 6 widened. The first needs "eject"
// to open a line or to follow anything but an ASCII letter, so "rejected" is not refused,
// and Markdown's underscore emphasis, which a word boundary reads as part of the word, does
// not hide it. The third takes the plural and the possessive with any apostrophe, and
// between the words any spaces, no-break spaces or hyphens, or one line break with spaces
// round it: not a blank line, and not a list marker at the next line's start, so a heading
// or a paragraph that ends in "template" is not joined to the one after it; and the word
// ends at "author" or "authors", so "authority" and "authored" are not it. The fourth is
// the same phrase turned round, "the author of a published template", with up to three
// words between; "the author of the template repository's README" is refused with it, and
// is reworded. Left, and not chased: a word broken by a zero-width or soft-hyphen
// character or by emphasis inside it (**e**ject), which nobody writes by accident.
var refusedPhrases = []*regexp.Regexp{
	regexp.MustCompile(`(?:^|[^A-Za-z])(?i:eject)`),
	regexp.MustCompile(`(?i)marketplace`),
	regexp.MustCompile(`(?i)templates?(?:['’‘]s?)?(?:[ \t\x{00A0}-]+|[ \t\x{00A0}-]*\n[ \t]*)authors?\b`),
	regexp.MustCompile(`(?i)\bauthors?\s+of\s+(?:\w+\s+){0,3}templates?\b`),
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
	// AC 4's sentence, word for word, in its own section: from the supplier heading to the
	// next "## " line. Where that heading is not on exactly one line, which is reported
	// above, the whole guide is read.
	section := guide
	if text := "\n" + guide; strings.Count(text, "\n"+supplierHeading+"\n") == 1 {
		section = text[strings.Index(text, "\n"+supplierHeading+"\n")+len(supplierHeading)+2:]
		if end := strings.Index(section, "\n## "); end >= 0 {
			section = section[:end]
		}
	}
	if !strings.Contains(section, supplierSentence) {
		problems = append(problems, fmt.Sprintf("sentence missing: the guide does not say %q under %q", supplierSentence, supplierHeading))
	}
	// The refused phrases are read over the whole guide, so one broken over a line break is
	// read too; a problem names the line the phrase starts on.
	for k, r := range refusedPhrases {
		for _, loc := range r.FindAllStringIndex(guide, -1) {
			m := guide[loc[0]:loc[1]]
			// The first pattern may take the character before the word with it.
			if k == 0 {
				m = m[len(m)-len("eject"):]
			}
			line := 1 + strings.Count(guide[:loc[1]-len(m)], "\n")
			problems = append(problems, fmt.Sprintf("refused phrase: line %d holds %q", line, m))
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
	// would refuse: the word "rejected", and "template" and "authors" in one sentence apart.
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
		supplierSentence + " No template is published, and the guide's authors read Railway's pages.",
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
		{"templates' authors", add("Railway pays templates' authors a share."), "refused phrase"},
		{"the template's author, with two spaces", add("Railway shows the template's  author a total."), "refused phrase"},
		{"the template author, with a no-break space", add("Railway shows the template\u00a0author a total."), "refused phrase"},
		{"the template's author, broken over a line", add("Railway shows the template's\nauthor a total."), "refused phrase"},
		{"the template‘s author, with a left quotation mark", add("Railway shows the template\u2018s author a total."), "refused phrase"},
		{"the author of a published template", add("Railway shows totals to the author of a published template."), "refused phrase"},
		{"the authors of the template", add("The authors of the template are shown totals."), "refused phrase"},
		{"the sentence under another heading", func(g string) string {
			return add(supplierSentence)(replace(supplierSentence+" ", "")(g))
		}, "sentence missing"},
	}
	// Honest text the widened patterns must not refuse: "author" and "template" in one
	// sentence apart, "template" ending a heading or a paragraph with "author" opening the
	// next, a list item after "template", and words that only open with "author".
	for _, honest := range []string{
		"The author of this guide read Railway's pages.",
		"A template of the form Railway uses.",
		"Authors of the Railway documentation name the screens.",
		"## The template\n\nAuthors of the pages were read.",
		"Generated from the template\n- authorship of the one commit is GitHub's",
		"The template authority is GitHub; the template authored the commit.",
	} {
		if problems := walkProblems(add(honest)(clean)); len(problems) != 0 {
			t.Errorf("the honest text %q was refused: %q", honest, problems)
		}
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

// The section in which the operator connects GitHub (Story 3.4, decision 13), and the row
// that says who may pass the ruleset.
const (
	connectHeading = "## Connect GitHub"
	bypassRow      = "| Bypass list | empty until you connect GitHub; then the App you made, and nothing else |"
)

// connectProblems holds the section's table to the GitHub variables config reads, each one
// there, none other, and none with a database credential or left to a template; and the
// ruleset's bypass row to what the section tells the operator to do.
func connectProblems(guide string, n config.VariableNames) []string {
	table, err := readVariableTable(guide, connectHeading)
	if err != nil {
		return []string{"table: " + err.Error()}
	}
	var problems []string
	for _, k := range n.Instance {
		if _, ok := table[k]; strings.HasPrefix(k, "INSTANCE_GITHUB_") && !ok {
			problems = append(problems, "missing: the section does not give "+k)
		}
	}
	for k, v := range table {
		if !strings.HasPrefix(k, "INSTANCE_GITHUB_") || !slices.Contains(n.Instance, k) {
			problems = append(problems, "unknown: the section gives "+k)
		}
		if credentialed(v, nil) || leftToATemplate(v) != "" {
			problems = append(problems, "value: "+k+" is "+v)
		}
	}
	if strings.Count(guide, "\n"+bypassRow+"\n") != 1 {
		problems = append(problems, "bypass: the ruleset's table does not hold the row "+bypassRow)
	}
	return problems
}

func TestTheGuideConnectsGitHub(t *testing.T) {
	guide, names := readFile(t, guidePath), config.Variables()
	for _, p := range connectProblems(guide, names) {
		t.Errorf("docs/setup-guide.md: %s", p)
	}
	const row = "| `INSTANCE_GITHUB_APP_ID` | yours: the App ID | Which App. |\n"
	clean := bypassRow + "\n\n" + connectHeading + "\n\n| Variable | Value | What it is |\n| --- | --- | --- |\n" +
		"| `INSTANCE_GITHUB_REPOSITORY` | yours: `<owner>/<name>` | Where to. |\n" + row +
		"| `INSTANCE_GITHUB_APP_PRIVATE_KEY` | yours: the key | What proves it. |\n"
	clean = "# Setup guide\n\n" + clean
	if problems := connectProblems(clean, names); len(problems) != 0 {
		t.Fatalf("the clean text the plants start from has problems: %q", problems)
	}
	for _, c := range []struct{ name, old, new, kind string }{
		{"a variable left out", row, "", "missing"},
		{"a variable config does not read", "INSTANCE_GITHUB_APP_ID", "INSTANCE_GITHUB_CLIENT_ID", "unknown"},
		{"a value left to a template", "yours: the App ID", "prompted", "value"},
		{"an empty bypass list", bypassRow, "| Bypass list | empty |", "bypass"},
	} {
		problems := connectProblems(strings.Replace(clean, c.old, c.new, 1), names)
		if !slices.ContainsFunc(problems, func(p string) bool { return strings.HasPrefix(p, c.kind+":") }) {
			t.Errorf("%s: the problems are %q, want one of kind %s", c.name, problems, c.kind)
		}
	}
}
