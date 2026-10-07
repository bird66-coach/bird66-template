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

// guideProblems holds the guide's two tables to config's by decision 2's four rules. Each
// problem begins with its rule's number.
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
		"INSTANCE_VENDOR_API_KEY": "prompted",
		"INSTANCE_OPERATOR_EMAIL": "prompted",
		"INSTANCE_MAIL_HOST":      "prompted",
		"INSTANCE_MAIL_USERNAME":  "prompted",
		"INSTANCE_MAIL_PASSWORD":  "prompted",
		"INSTANCE_MAIL_FROM":      "prompted",
	}
	migrator = map[string]string{
		"DATABASE_URL":    "${{Postgres.DATABASE_URL}}?sslmode=require",
		"INSTANCE_SECRET": "${{secret(64, \"abcdef0123456789\")}}",
	}
	if problems := guideProblems(instance, migrator, names); len(problems) != 0 {
		t.Fatalf("the clean tables the plants start from have problems: %q", problems)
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
