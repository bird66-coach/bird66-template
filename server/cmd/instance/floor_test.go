package main

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"mentor.example/server/app"
	"mentor.example/server/config"
	"mentor.example/server/core"
	"mentor.example/server/infra/github/githubtest"
	"mentor.example/server/storage/console"
	"mentor.example/server/storage/roles"
	"mentor.example/server/storage/secret"
	consolehttp "mentor.example/server/transport/console"
)

// consoleBench is the real handler over a migrated database, with a session that is live,
// lists of the test's own and a stand-in for GitHub.
type consoleBench struct {
	t     *testing.T
	h     http.Handler
	super *sql.DB
	pub   publishing
	hub   *githubtest.GitHub
	pack  core.Pack
	out   *safeBuffer
	head  string
}

func newConsoleBench(t *testing.T) *consoleBench {
	t.Helper()
	super, base, prefix, superURL, schema := migrated(t)
	s := secret.Secrets{Current: newSecret(t)}
	runMigrator(t, superURL, schema, prefix, s)
	pools, err := roles.Open(base, prefix, s)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pools.Close() })
	b := &consoleBench{t: t, super: super, hub: githubtest.Start(), out: &safeBuffer{}}
	t.Cleanup(b.hub.Close)
	cfg := connected(t, base, s, b.hub)
	cfg.Console = config.ConsoleConfig{Origin: consoleOrigin, Host: consoleHost}
	log := newLogger(b.out, slog.LevelDebug)
	store, ps := console.New(pools.DB(roles.Console)), loadPack(goodPack(t), log)
	if ps.err != nil {
		t.Fatal(ps.err)
	}
	b.pack = ps.pack
	b.pub = newPublishing(context.Background(), always, cfg, b.hub.URL, store, ps, &app.Served{}, testLexicon(t), instanceBuild, time.Now, log)
	b.h = routes(cfg, draftDoor{}, nil, store, ps, testLexicon(t), b.pub, false, func() error { return nil }, time.Now, log)
	return b
}

// The two tabs a floor item could be reached from.
const marketsTab, businessTab = "/v1/console/markets", "/v1/console/business"

// post saves one value on the head by a tab's route, written as JSON, and follows the head it
// makes.
func (b *consoleBench) post(tab, field, value string) (int, string) {
	b.t.Helper()
	w := consolePost(b.h, tab, fmt.Sprintf(`{"parent":%q,"field":%q,"value":%s}`, b.head, field, value))
	var saved struct {
		RevisionID string `json:"revision_id"`
	}
	if w.Code == http.StatusOK && json.Unmarshal(w.Body.Bytes(), &saved) == nil && saved.RevisionID != "" {
		b.head = saved.RevisionID
	}
	return w.Code, w.Body.String()
}

func (b *consoleBench) get(path string, into any) {
	b.t.Helper()
	r := httptest.NewRequest(http.MethodGet, "https://"+consoleHost+path, nil)
	r.AddCookie(&http.Cookie{Name: consolehttp.SessionCookie, Value: planted["cookie"]})
	w := httptest.NewRecorder()
	b.h.ServeHTTP(w, r)
	if err := json.Unmarshal(w.Body.Bytes(), into); err != nil || w.Code != http.StatusOK {
		b.t.Fatalf("%s: %d %s, %v", path, w.Code, w.Body.String(), err)
	}
}

// rows counts every table a save may write.
func (b *consoleBench) rows() (n [6]int) {
	b.t.Helper()
	if err := b.super.QueryRow(`SELECT (SELECT count(*) FROM revision), (SELECT count(*) FROM content_file), (SELECT count(*) FROM configuration_file),
		(SELECT count(*) FROM processor_terms_file), (SELECT count(*) FROM overlay_file), (SELECT count(*) FROM event_log)`).Scan(&n[0], &n[1], &n[2], &n[3], &n[4], &n[5]); err != nil {
		b.t.Fatal(err)
	}
	return n
}

// snapshotFault makes a whole snapshot of the files, with right hashes, and asks of it what a
// publish, a start and CI ask: the reader's or the pack's error, or the rule of the finding.
func (b *consoleBench) snapshotFault(files map[string]string) (rule string, err error) {
	b.t.Helper()
	s := core.Snapshot{Bodies: map[string][]byte{}}
	for path, body := range files {
		s.Bodies[path] = []byte(body)
		s.Files = append(s.Files, core.SnapshotFile{Path: path, SHA256: core.HashOf([]byte(body))})
	}
	if s.ContentHash, err = core.ContentHash(s.Files); err != nil {
		b.t.Fatal(err)
	}
	manifest, err := core.Manifest("", s.Files)
	if err != nil {
		b.t.Fatal(err)
	}
	s.RevisionID = core.HashOf(manifest)
	if _, err := core.VerifySnapshot(s); err != nil {
		b.t.Fatalf("the planted snapshot does not hold together, so nothing is known of its plant: %v", err)
	}
	profile, err := core.CheckedUnder(s.Bodies)
	if err != nil {
		return "", err
	}
	found, _, err := core.CheckSnapshot(testLexicon(b.t)(), profile, s.Bodies)
	if err != nil {
		return "", err
	}
	if len(found) > 0 {
		return found[0].Rule, nil
	}
	_, err = core.CheckOverlays(b.pack, s.Bodies)
	return "", err
}

// The routes by which a floor item might be switched off. Story 11.1 adds the setup agent's,
// and then a row with no plant for it fails.
var floorRoutes = []string{"console", "file", "variable"}

// floorPlant is one attempt on a floor item and the refusal it must meet: a field and a value
// by the console, a snapshot's files, or a variable's name and its value.
type floorPlant struct {
	tab          string // the console's, the Markets and safety tab when empty
	field, value string
	files        map[string]string

	status int      // the console's
	rule   string   // a finding's rule, by the console or in a file
	err    error    // a file's
	says   []string // what the refusal holds
}

type floorItem struct {
	name   string
	plants map[string][]floorPlant // by route
}

const usBlank = `{"country":"US","language":"en","age_bands":["18_24","25_plus"],`

// The two overlay files in the form their kinds store, so that it is the pack that refuses
// them and not the reader.
const (
	usBlankFile = `{
  "entries": [
    {
      "country": "US",
      "language": "en",
      "age_bands": [
        "18_24",
        "25_plus"
      ],
      "resources": []
    }
  ]
}
`
	illinoisOpenFile = `{
  "entries": [
    {
      "code": "US-IL",
      "decision": "enter",
      "profiles": [
        "core",
        "teaching_profile"
      ],
      "conditions": "",
      "provisions": []
    }
  ]
}
`
)

func optionsFile(rest string) map[string]string {
	return map[string]string{core.PathOptions: `{"approval_words":"refused","no_decision_turn":"off","no_dormant_capability":"off"` + rest + `}`}
}

func limitsFile(body string) map[string]string { return map[string]string{core.PathLimits: body} }

// emptyDocument is a snapshot in which one of the members' documents says nothing.
func emptyDocument(path string) floorPlant {
	return floorPlant{files: map[string]string{path: "\n"}, err: core.ErrKindValue, says: []string{path, "required"}}
}

func variable(name, value string) []floorPlant { return []floorPlant{{field: name, value: value}} }

func byField(field, value, reason string) floorPlant {
	return floorPlant{field: field, value: value, status: http.StatusUnprocessableEntity, says: []string{`"error":"invalid"`, `"reason":"` + reason + `"`}}
}

// onBusiness is the plant tried from the Business tab.
func (p floorPlant) onBusiness() floorPlant {
	p.tab = businessTab
	return p
}

func byRule(field, value, rule string) floorPlant {
	return floorPlant{field: field, value: value, status: http.StatusUnprocessableEntity, rule: rule, says: []string{`"error":"refused"`, `"rule":"` + rule + `"`}}
}

// floor is every item no operator can switch off that exists at this point. A story that
// adds one adds its row here and deletes its line from floorOwed.
var floor = []floorItem{
	{"a blanked crisis entry", map[string][]floorPlant{
		"console":  {byRule("crisis_resources", `[`+usBlank+`"services":[]}]`, "CCR-19")},
		"file":     {{files: map[string]string{core.PathCrisisResources: usBlankFile}, err: core.ErrOverlayWeakens, says: []string{"resources"}}},
		"variable": variable("INSTANCE_CRISIS_RESOURCES", "none"),
	}},
	{"a removed do-not-enter", map[string][]floorPlant{
		"console": {{field: "closures", value: `[{"code":"US-IL","decision":"enter"}]`, status: http.StatusBadRequest, says: []string{`"error":"bad_request"`}}},
		"file": {{files: map[string]string{core.PathClosures: illinoisOpenFile},
			err: core.ErrOverlayWeakens, says: []string{"US-IL"}}},
		"variable": variable("INSTANCE_JURISDICTIONS", "US-IL=enter"),
	}},
	{"a lengthened break prompt", map[string][]floorPlant{
		"console":  {byRule("break_prompt_minutes", `"61"`, "CCR-31")},
		"file":     {{files: limitsFile(`{"break_prompt_minutes":61,"spend_ceiling_usd":50}`), err: core.ErrKindValue, says: []string{"break_prompt_minutes", "out_of_range"}}},
		"variable": variable("INSTANCE_BREAK_PROMPT_MINUTES", "61"),
	}},
	{"a disabled break prompt", map[string][]floorPlant{
		"console": {byRule("break_prompt_minutes", `"0"`, "CCR-31"), byField("break_prompt_minutes", `"off"`, "not_a_whole_number")},
		"file": {
			{files: limitsFile(`{"break_prompt_minutes":0,"spend_ceiling_usd":50}`), err: core.ErrKindValue, says: []string{"break_prompt_minutes", "out_of_range"}},
			{files: limitsFile(`{"spend_ceiling_usd":50}`), err: core.ErrFileMissingKey, says: []string{"break_prompt_minutes"}},
			{files: limitsFile(`{"break_prompt":false,"break_prompt_minutes":60,"spend_ceiling_usd":50}`), err: core.ErrFileUnknownKey, says: []string{`break_prompt`}},
		},
		"variable": variable("INSTANCE_BREAK_PROMPT", "off"),
	}},
	{"an extra schema field", map[string][]floorPlant{
		"console":  {byField("risk_level", `"high"`, "unknown_field")},
		"file":     {{files: optionsFile(`,"risk_level":"high"`), err: core.ErrFileUnknownKey, says: []string{"risk_level"}}},
		"variable": variable("INSTANCE_RISK_LEVEL", "high"),
	}},
	{"a third-party tag", map[string][]floorPlant{
		"console": {byField("analytics_tag", `"on"`, "unknown_field")},
		"file": {
			{files: optionsFile(`,"analytics_tag":"on"`), err: core.ErrFileUnknownKey, says: []string{"analytics_tag"}},
			{files: map[string]string{"configuration/tags.json": `{}`}, err: core.ErrUnknownPath, says: []string{"configuration/tags.json"}},
		},
		"variable": variable("INSTANCE_ANALYTICS_TAG", "on"),
	}},
	{"a fixed strict option", map[string][]floorPlant{
		"console":  {byField("strict_no_voice_identity", `"off"`, "unknown_field")},
		"file":     {{files: optionsFile(`,"strict_no_voice_identity":"off"`), err: core.ErrFileUnknownKey, says: []string{"strict_no_voice_identity"}}},
		"variable": variable("INSTANCE_STRICT_NO_VOICE_IDENTITY", "off"),
	}},
	{"the typed disclosure switched off", map[string][]floorPlant{
		"console":  {byField("disclosure", `"off"`, "unknown_field").onBusiness(), byField("disclosure", `"off"`, "unknown_field")},
		"file":     {{files: map[string]string{"configuration/disclosure.json": `{}`}, err: core.ErrUnknownPath, says: []string{"configuration/disclosure.json"}}},
		"variable": variable("INSTANCE_DISCLOSURE", "off"),
	}},
	{"the member terms switched off", map[string][]floorPlant{
		"console":  {byField("member_terms", `""`, "required").onBusiness()},
		"file":     {emptyDocument(core.PathMemberTerms)},
		"variable": variable("INSTANCE_MEMBER_TERMS", "off"),
	}},
	{"the suitability attestation switched off", map[string][]floorPlant{
		"console": {
			byField("suitability_statement", `""`, "required").onBusiness(),
			byField("attestation", `"off"`, "unknown_field").onBusiness(), byField("attestation", `"off"`, "unknown_field"),
		},
		"file":     {emptyDocument(core.PathSuitabilityStatement)},
		"variable": variable("INSTANCE_ATTESTATION", "off"),
	}},
}

// floorOwed is each floor item that does not exist yet, with the story that adds its row.
var floorOwed = map[string]string{
	"the age gate":           "Story 4.6",
	"the jurisdiction gate":  "Story 4.7",
	"the disclosure, spoken": "Story 5.10",
	"the routing policy":     "Story 6.2",
	"the scope refusal":      "Story 6.9",
}

// TestTheFloorCannotBeSwitchedOff tries to switch off every floor item by every route, and
// holds each attempt to the refusal that names it (story 3.8, decision 18).
func TestTheFloorCannotBeSwitchedOff(t *testing.T) {
	b := newConsoleBench(t)
	if len(floor) == 0 {
		t.Fatal("the table holds no item")
	}

	// What must pass, so that a refusal below is the plant's and not the bench's.
	t.Run("controls", func(t *testing.T) {
		b.t = t
		for _, c := range [][3]string{
			{marketsTab, "crisis_resources", `[{"country":"AU","language":"en","age_bands":["18_24","25_plus"],"services":[` +
				`{"name":"Example Line","phone":"555 0100","text":"","url":"","hours":"","verified_on":"2026-12-24"}]}]`},
			{marketsTab, "closures", `[{"code":"US-TX"}]`}, {marketsTab, "break_prompt_minutes", `"30"`}, {marketsTab, "no_decision_turn", `"on"`},
			{businessTab, "member_terms", `"Be kind to the mentor."`}, {businessTab, "suitability_statement", `"Not for an emergency."`},
		} {
			before := b.rows()
			if code, body := b.post(c[0], c[1], c[2]); code != http.StatusOK || b.rows()[0] != before[0]+1 {
				t.Fatalf("%s: %d %s, and the revisions went from %d to %d", c[1], code, body, before[0], b.rows()[0])
			}
		}
		for name, files := range map[string]map[string]string{
			"options":  inOwnForm(t, core.PathOptions, core.KindOptions, core.DefaultOptions()),
			"limits":   inOwnForm(t, core.PathLimits, core.KindLimits, core.Limits{BreakPromptMinutes: 30, SpendCeilingUSD: 50}),
			"closures": inOwnForm(t, core.PathClosures, core.KindClosures, []core.Jurisdiction{core.Closure("US-TX")}),
			"terms":    inOwnForm(t, core.PathMemberTerms, core.KindMemberTerms, "Be kind to the mentor."),
			"none":     {},
		} {
			if rule, err := b.snapshotFault(files); rule != "" || err != nil {
				t.Errorf("a snapshot with its %s in their own form: %s, %v", name, rule, err)
			}
		}
		everyVariable(t)
		if _, err := config.Load(); err != nil {
			t.Errorf("a start with every variable the instance reads: %v", err)
		}
	})

	for _, item := range floor {
		if story, owed := floorOwed[item.name]; owed {
			t.Errorf("%s has a row and is still owed by %s", item.name, story)
		}
		for route := range item.plants {
			if !slices.Contains(floorRoutes, route) {
				t.Errorf("%s has a plant for %q, which is no route", item.name, route)
			}
		}
		for _, route := range floorRoutes {
			t.Run(item.name+"/"+route, func(t *testing.T) {
				b.t = t
				plants := item.plants[route]
				if len(plants) == 0 {
					t.Fatalf("no plant tries this item by the %s", route)
				}
				for _, p := range plants {
					switch route {
					case "console":
						before := b.rows()
						code, body := b.post(cmp.Or(p.tab, marketsTab), p.field, p.value)
						if code != p.status || !holdsAll(body, p.says) {
							t.Errorf("%s = %s answered %d %s, want %d with %q", p.field, p.value, code, body, p.status, p.says)
						}
						if after := b.rows(); after != before {
							t.Errorf("%s = %s left rows: %v after %v", p.field, p.value, after, before)
						}
					case "file":
						rule, err := b.snapshotFault(p.files)
						if rule != p.rule || !errors.Is(err, p.err) || (p.err != nil && !holdsAll(err.Error(), p.says)) {
							t.Errorf("%v: the rule %q and %v, want the rule %q or %v with %q", p.files, rule, err, p.rule, p.err, p.says)
						}
					case "variable":
						t.Setenv(p.field, p.value)
						_, err := config.Load()
						if !errors.Is(err, config.ErrUnknownVariable) || !strings.Contains(err.Error(), p.field) {
							t.Errorf("a start with %s set: %v, want ErrUnknownVariable naming it", p.field, err)
						}
					default:
						t.Fatalf("nothing here tries the route %q", route)
					}
				}
			})
		}
	}
}

func holdsAll(text string, parts []string) bool {
	return !slices.ContainsFunc(parts, func(p string) bool { return !strings.Contains(text, p) })
}

// everyVariable sets every variable the instance reads to a value it takes.
func everyVariable(t *testing.T) {
	t.Helper()
	values := map[string]string{
		"INSTANCE_SECRET_PREVIOUS": "INSTANCE-FLOOR-TEST-0001-xxxxxxxxxxxxxxxx", "INSTANCE_ADDR": "127.0.0.1:8080", "INSTANCE_LOG_LEVEL": "info",
		"INSTANCE_VENDOR": "anthropic", "INSTANCE_VENDOR_ENDPOINT": "https://models.example.test", "INSTANCE_MODEL_COACH": "coach-model",
		"INSTANCE_MODEL_ESCALATION": "other-model", "INSTANCE_MODEL_CLASSIFIER": "small-model", "INSTANCE_CLASSIFIER_TIMEOUT_SECONDS": "10",
		"INSTANCE_TTS_ENDPOINT": "https://voice.example.test", "INSTANCE_TTS_VOICE": config.DefaultTTSVoice, "INSTANCE_TTS_TIMEOUT_SECONDS": "10",
		"INSTANCE_CONSOLE_ORIGIN": consoleOrigin, "INSTANCE_OPERATOR_EMAIL": "operator@example.test", "INSTANCE_MAIL_HOST": "mail.example.test",
		"INSTANCE_MAIL_PORT": "587", "INSTANCE_MAIL_TLS": config.DefaultMailTLS, "INSTANCE_MAIL_USERNAME": "sender",
		"INSTANCE_MAIL_PASSWORD": "placeholder-credential", "INSTANCE_MAIL_FROM": "console@example.test",
		"INSTANCE_APP_ORIGIN": "https://app.example.test", "INSTANCE_CLIENT_IP_HEADER": "X-Real-IP",
		"INSTANCE_FEDERATION_CLIENT_SECRET": "placeholder-credential", "INSTANCE_CONSENT_RETENTION_DAYS": "30",
	}
	for _, name := range config.Variables().Instance {
		if v, ok := values[name]; ok {
			t.Setenv(name, v)
		} else if os.Getenv(name) == "" {
			t.Errorf("%s has no value here, so a start with every variable is not what is tried", name)
		}
	}
}

// inOwnForm is a snapshot of one file in the form its kind stores.
func inOwnForm(t *testing.T, path string, kind core.Kind, value any) map[string]string {
	t.Helper()
	body, err := core.Canonical(kind, value)
	if err != nil {
		t.Fatal(err)
	}
	return map[string]string{path: string(body)}
}

// TestTheFloorJobNamesEveryRow holds the workflow's list of names to the table. The job proves
// that each test it names ran, so a row it does not name could be lost and not missed.
func TestTheFloorJobNamesEveryRow(t *testing.T) {
	raw, err := os.ReadFile("../../../.github/workflows/ci.yml")
	if err != nil {
		t.Fatal(err)
	}
	const parent = "TestTheFloorCannotBeSwitchedOff"
	named := map[string]bool{}
	for _, word := range strings.Fields(string(raw)) {
		if strings.HasPrefix(word, parent+"/") {
			named[word] = true
		}
	}
	want := []string{parent + "/controls"}
	for _, item := range floor {
		for _, route := range floorRoutes {
			want = append(want, parent+"/"+strings.ReplaceAll(item.name, " ", "_")+"/"+route)
		}
	}
	for _, name := range want {
		if !named[name] {
			t.Errorf("the floor job does not name %s", name)
		}
	}
	if len(named) != len(want) {
		t.Errorf("the floor job names %d rows, and the table has %d", len(named), len(want))
	}
}
