package core

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// Every company and host here is made up, and no record says that a real vendor's terms hold
// anything.

// completeTerms is a record that lacks nothing its party must show.
func completeTerms(p Party) ProcessorTerms {
	r := ProcessorTerms{Party: p, Name: "Oakfield Mail", TermsVersion: "3 March 2026", Training: TrainingOff, HumanAccess: HumanAccessLimited, DPA: "2026-04-01"}
	if p.Vendor == "openai" {
		r.Retention = RetentionZero
	}
	return r
}

// everyParty is a party for each row of the table, written out: a row dropped from the table
// must not drop its test.
var everyParty = []Party{
	{RoleModelVendor, "anthropic", "model.example"},
	{RoleModelVendor, "openai", "model.example"},
	{RoleVoiceVendor, "elevenlabs", "voice.example"},
	{RoleMailRelay, "", "smtp.mail.example"},
	{RoleOIDCClient, "", "community.example"},
	{RoleIdentityProvider, "", "id.example"},
	{RoleGPUHost, "", "a--b.gpu.example"},
}

// answers asks about a party and wants exactly the items, in order; none is a yes.
func answers(t *testing.T, name string, p Party, records []ProcessorTerms, want ...TermsItem) {
	t.Helper()
	ok, missing := MayServeMembers(p, records)
	if ok != (len(want) == 0) || !slices.Equal(missing, want) {
		t.Errorf("%s: %v, %v; want %v, %v", name, ok, missing, len(want) == 0, want)
	}
}

// TestMayServeMembers plants each missing item for each party (AC 5), beside the complete
// record that passes.
func TestMayServeMembers(t *testing.T) {
	if len(everyParty) != len(PartyKinds()) {
		t.Fatalf("%d parties are tried and the table holds %d", len(everyParty), len(PartyKinds()))
	}
	for _, p := range everyParty {
		name := p.Role + " " + p.Vendor
		answers(t, name+", complete", p, []ProcessorTerms{completeTerms(p)})
		for _, c := range []struct {
			item  TermsItem
			empty func(r *ProcessorTerms)
		}{
			{ItemTermsVersion, func(r *ProcessorTerms) { r.TermsVersion = "" }},
			{ItemTermsVersion, func(r *ProcessorTerms) { r.TermsVersion = " \t" }},
			{ItemTrainingOff, func(r *ProcessorTerms) { r.Training = "" }},
			{ItemHumanAccess, func(r *ProcessorTerms) { r.HumanAccess = "" }},
			{ItemDPA, func(r *ProcessorTerms) { r.DPA = "" }},
			{ItemDPA, func(r *ProcessorTerms) { r.DPA = "2026-02-30" }},
		} {
			r := completeTerms(p)
			c.empty(&r)
			answers(t, fmt.Sprintf("%s without %s", name, c.item), p, []ProcessorTerms{r}, c.item)
		}

		// Retention is asked of one vendor, where either word meets it.
		without := completeTerms(p)
		without.Retention = ""
		if p.Vendor == "openai" {
			answers(t, name+" without retention", p, []ProcessorTerms{without}, ItemZeroRetention)
			modified := completeTerms(p)
			modified.Retention = RetentionModifiedAbuse
			answers(t, name+" with modified abuse monitoring", p, []ProcessorTerms{modified})
		} else {
			answers(t, name+" without retention", p, []ProcessorTerms{without})
		}

		// Several missing come in the one order, and an empty record lists them all.
		two := completeTerms(p)
		two.DPA, two.TermsVersion = "", ""
		answers(t, name+" without two", p, []ProcessorTerms{two}, ItemTermsVersion, ItemDPA)
		all := []TermsItem{ItemTermsVersion, ItemTrainingOff, ItemHumanAccess, ItemDPA}
		if p.Vendor == "openai" {
			all = append(all, ItemZeroRetention)
		}
		answers(t, name+" with a name alone", p, []ProcessorTerms{{Party: p, Name: "Oakfield"}}, all...)
	}
}

func TestNoRecordIsANo(t *testing.T) {
	relay := Party{RoleMailRelay, "", "mail.example"}
	model := Party{RoleModelVendor, "anthropic", "model.example"}
	answers(t, "no record", relay, nil, ItemRecord)
	answers(t, "an empty list", relay, []ProcessorTerms{}, ItemRecord)
	answers(t, "another role's", relay, []ProcessorTerms{completeTerms(Party{RoleOIDCClient, "", "mail.example"})}, ItemRecord)
	answers(t, "another vendor's", model, []ProcessorTerms{completeTerms(Party{RoleModelVendor, "openai", "model.example"})}, ItemRecord)
	answers(t, "another host's", relay, []ProcessorTerms{completeTerms(Party{RoleMailRelay, "", "post.example"})}, ItemRecord)

	for name, p := range map[string]Party{
		"an empty party":             {},
		"an unknown role":            {"push_relay", "", "mail.example"},
		"an unknown vendor":          {RoleModelVendor, "oakfield", "model.example"},
		"a model vendor with none":   {RoleModelVendor, "", "model.example"},
		"a relay with a vendor":      {RoleMailRelay, "anthropic", "mail.example"},
		"a voice vendor's for model": {RoleModelVendor, "elevenlabs", "model.example"},
	} {
		answers(t, name, p, []ProcessorTerms{completeTerms(p)}, ItemUnknownParty)
	}
	for _, host := range []string{
		"", "192.0.2.7", "2001:db8::1", "a_b.example", "Mail.example", "mail.example.", ".example", "mail..example",
		"-mail.example", "mail-.example", "mail.example:25", "https://mail.example", "mail.7", "é.example", strings.Repeat("a", 254),
	} {
		p := Party{RoleMailRelay, "", host}
		records := []ProcessorTerms{completeTerms(p), completeTerms(relay), completeTerms(Party{RoleMailRelay, "", "example"})}
		answers(t, "the host "+host, p, records, ItemHostName)
		if r, ok := RecordFor(p, records); ok {
			t.Errorf("the host %s has the record %+v", host, r)
		}
	}
	for _, host := range []string{"localhost", "mail.example", "a--b.gpu.example", "7.example", strings.Repeat("a", 253)} {
		p := Party{RoleMailRelay, "", host}
		answers(t, "the host "+host, p, []ProcessorTerms{completeTerms(p)})
	}
}

func TestARecordCoversItsHost(t *testing.T) {
	at := func(host string) Party { return Party{RoleGPUHost, "", host} }
	for _, c := range []struct {
		made, host string
		covered    bool
	}{
		{"gpu.example", "gpu.example", true},
		{"gpu.example", "a--b.gpu.example", true},
		{"gpu.example", "x.y.gpu.example", true},
		{"gpu.example", "notgpu.example", false},
		{"gpu.example", "gpu.example.test", false},
		{"gpu.example", "gpu.example.gpu.test", false},
		{"a.gpu.example", "gpu.example", false},
		{"a.gpu.example", "b.gpu.example", false},
		{"localhost", "localhost", true},
		{"localhost", "a.localhost", false},
		{"example", "gpu.example", false},
	} {
		var want []TermsItem
		if !c.covered {
			want = []TermsItem{ItemRecord}
		}
		answers(t, c.made+" for "+c.host, at(c.host), []ProcessorTerms{completeTerms(at(c.made))}, want...)
	}

	// The longest host speaks, whichever way round the records stand, complete or not.
	wide, near := completeTerms(at("gpu.example")), completeTerms(at("b.gpu.example"))
	near.DPA = ""
	for _, records := range [][]ProcessorTerms{{wide, near}, {near, wide}} {
		answers(t, "an unfinished nearer record", at("a.b.gpu.example"), records, ItemDPA)
		answers(t, "a host it does not cover", at("a.gpu.example"), records)
	}
	wide.DPA, near.DPA = "", "2026-04-01"
	for _, records := range [][]ProcessorTerms{{wide, near}, {near, wide}} {
		answers(t, "a complete nearer record", at("a.b.gpu.example"), records)
		if r, ok := RecordFor(at("a.b.gpu.example"), records); !ok || r != near {
			t.Errorf("the record that speaks is %+v, %v", r, ok)
		}
	}
}

func TestAnAnswerIsHeldToItsRole(t *testing.T) {
	signIn := []string{RoleMailRelay, RoleOIDCClient, RoleIdentityProvider}
	for _, p := range everyParty {
		name := p.Role + " " + p.Vendor
		r := completeTerms(p)
		r.Training = TrainingNotApplicable
		if slices.Contains(signIn, p.Role) {
			answers(t, name+": training does not apply", p, []ProcessorTerms{r})
		} else {
			answers(t, name+": training does not apply", p, []ProcessorTerms{r}, ItemTrainingOff)
		}
		for _, word := range []string{"on", "OFF", "none", " off"} {
			r := completeTerms(p)
			r.Training = word
			answers(t, name+": training "+word, p, []ProcessorTerms{r}, ItemTrainingOff)
		}
		for _, word := range []string{"unlimited", "None", "off"} {
			r := completeTerms(p)
			r.HumanAccess = word
			answers(t, name+": human access "+word, p, []ProcessorTerms{r}, ItemHumanAccess)
		}
		for _, word := range []string{"thirty days", "Zero", "none"} {
			r := completeTerms(p)
			r.Retention = word
			if p.Vendor == "openai" {
				answers(t, name+": retention "+word, p, []ProcessorTerms{r}, ItemZeroRetention)
			}
		}
	}
}

// The stored form of three records, written out.
const termsFile = `{
  "records": [
    {
      "role": "model_vendor",
      "vendor": "openai",
      "host": "model.example",
      "name": "Oakfield Models",
      "terms_version": "3 March 2026",
      "training": "off",
      "human_access": "limited",
      "dpa": "2026-04-01",
      "retention": "modified_abuse_monitoring"
    },
    {
      "role": "mail_relay",
      "vendor": "",
      "host": "mail.example",
      "name": "Oakfield & <Mail>",
      "terms_version": "",
      "training": "",
      "human_access": "",
      "dpa": "",
      "retention": ""
    },
    {
      "role": "mail_relay",
      "vendor": "",
      "host": "smtp.mail.example",
      "name": "Oakfield Mail",
      "terms_version": "v2",
      "training": "not_applicable",
      "human_access": "none",
      "dpa": "",
      "retention": ""
    }
  ]
}
`

func TestTheProcessorTermsFormIsPinned(t *testing.T) {
	model := ProcessorTerms{Party{RoleModelVendor, "openai", "model.example"}, "Oakfield Models", "3 March 2026", "off", "limited", "2026-04-01", "modified_abuse_monitoring"}
	bare := ProcessorTerms{Party: Party{RoleMailRelay, "", "mail.example"}, Name: "Oakfield & <Mail>"}
	relay := ProcessorTerms{Party{RoleMailRelay, "", "smtp.mail.example"}, "Oakfield Mail", "v2", "not_applicable", "none", "", ""}
	given := []ProcessorTerms{relay, bare, model}
	got, err := Canonical(KindProcessorTerms, given)
	if err != nil || string(got) != termsFile {
		t.Fatalf("the stored form is\n%s\n%v; want\n%s", got, err, termsFile)
	}
	if given[0] != relay {
		t.Error("the caller's list was put in order")
	}
	want := []ProcessorTerms{model, bare, relay}
	if back, err := ParseProcessorTerms([]byte(termsFile)); err != nil || !reflect.DeepEqual(back, want) {
		t.Errorf("it reads back as %+v, %v; want %+v", back, err, want)
	}
	if back, err := SnapshotProcessorTerms(map[string][]byte{PathProcessorTerms: []byte(termsFile)}); err != nil || !reflect.DeepEqual(back, want) {
		t.Errorf("the snapshot's records are %+v, %v", back, err)
	}
	// Within a role the vendor comes before the host.
	byVendor := []ProcessorTerms{
		{Party: Party{RoleModelVendor, "openai", "a.example"}, Name: "Oakfield"},
		{Party: Party{RoleModelVendor, "anthropic", "z.example"}, Name: "Oakfield"},
	}
	got, err = Canonical(KindProcessorTerms, byVendor)
	if err != nil || strings.Index(string(got), "z.example") > strings.Index(string(got), "a.example") {
		t.Errorf("two vendors of one role are stored as\n%s\n%v; want them by vendor", got, err)
	}
	if back, err := SnapshotProcessorTerms(nil); err != nil || back != nil {
		t.Errorf("a snapshot with no file: %+v, %v; want no record", back, err)
	}

	// Each fault of the file, from the good one by one change.
	swap := func(old, with string) string {
		t.Helper()
		if !strings.Contains(termsFile, old) {
			t.Fatalf("the pinned form does not hold %q", old)
		}
		return strings.Replace(termsFile, old, with, 1)
	}
	first := termsFile[strings.Index(termsFile, "    {\n"):strings.Index(termsFile, "    {\n      \"role\": \"mail_relay\"")]
	last := "    },\n" + strings.TrimSuffix(first, ",\n") + "\n  ]"
	for name, body := range map[string]string{
		"no file at all":       "",
		"an empty list":        "{\n  \"records\": []\n}\n",
		"no list":              "{\n  \"records\": null\n}\n",
		"no key":               "{}\n",
		"an unknown key":       swap(`"dpa": "2026-04-01",`, `"dpa": "2026-04-01", "agreed": "yes",`),
		"a missing key":        swap("      \"vendor\": \"\",\n", ""),
		"a null":               swap(`"terms_version": ""`, `"terms_version": null`),
		"a repeated key":       swap(`"vendor": "openai",`, `"vendor": "openai", "vendor": "openai",`),
		"two for one party":    swap(first, first+first),
		"another order":        strings.Replace(swap(first, ""), "    }\n  ]", last, 1),
		"an unknown role":      swap(`"model_vendor"`, `"text_vendor"`),
		"an unknown vendor":    swap(`"openai"`, `"oakfield"`),
		"an answer not its":    swap(`"training": "off"`, `"training": "not_applicable"`),
		"access without limit": swap(`"limited"`, `"unlimited"`),
		"a day that is none":   swap("2026-04-01", "2026-04-31"),
		"a day another way":    swap("2026-04-01", "1 April 2026"),
		"a relay's retention":  swap("\"dpa\": \"\",\n      \"retention\": \"\"", "\"dpa\": \"\",\n      \"retention\": \"zero\""),
		"no name":              swap("Oakfield Models", ""),
		"a name of marks":      swap("Oakfield Models", "-- --"),
		"a long name":          swap("Oakfield Models", strings.Repeat("a", 81)),
		"a long terms version": swap("3 March 2026", strings.Repeat("a", 121)),
		"two lines":            swap("3 March 2026", `3 March\n2026`),
		"an upper-case host":   swap("model.example", "Model.example"),
		"a host with a dot":    swap("model.example", "model.example."),
		"a numeric host":       swap("model.example", "192.0.2.7"),
		"one line":             strings.Join(strings.Fields(termsFile), " "),
		"no last newline":      strings.TrimSuffix(termsFile, "\n"),
		"more after it":        termsFile + "{}\n",
	} {
		if back, err := ParseProcessorTerms([]byte(body)); !errors.Is(err, ErrKindValue) || back != nil {
			t.Errorf("%s: %+v, %v; want ErrKindValue", name, back, err)
		} else if strings.Contains(err.Error(), "Oakfield") || strings.Contains(err.Error(), ".example") {
			t.Errorf("%s: the error quotes a value: %v", name, err)
		}
	}

	// The bound on their number, and the kind's own check.
	many := func(n int) (out []ProcessorTerms) {
		for i := range n {
			out = append(out, ProcessorTerms{Party: Party{RoleMailRelay, "", fmt.Sprintf("m%d.example", i)}, Name: "Oakfield"})
		}
		return out
	}
	l := compile(t, testLists())
	for n, ok := range map[int]bool{0: false, 1: true, 40: true, 41: false} {
		_, err := l.CheckKind(KindProcessorTerms, ProfileTeaching, many(n))
		if (err == nil) != ok || !ok && !errors.Is(err, ErrKindValue) {
			t.Errorf("%d records: %v", n, err)
		}
		if _, again := Canonical(KindProcessorTerms, many(n)); (again == nil) != ok {
			t.Errorf("%d records written: %v", n, again)
		}
	}
}

func TestARecordsFaultIsNamed(t *testing.T) {
	good := completeTerms(Party{RoleModelVendor, "openai", "model.example"})
	for _, c := range []struct {
		part  string
		fault ShapeFault
		set   func(r *ProcessorTerms)
	}{
		{"role", FaultNotAParty, func(r *ProcessorTerms) { r.Role = "" }},
		{"role", FaultNotAParty, func(r *ProcessorTerms) { r.Role, r.Host = "text_vendor", "" }},
		{"vendor", FaultNotAParty, func(r *ProcessorTerms) { r.Vendor = "elevenlabs" }},
		{"vendor", FaultNotAParty, func(r *ProcessorTerms) { r.Role = RoleMailRelay }},
		{"host", FaultNotAHostName, func(r *ProcessorTerms) { r.Host, r.Name = "", "" }},
		{"name", FaultNoName, func(r *ProcessorTerms) { r.Name, r.Training = " ", "on" }},
		{"name", FaultTooLong, func(r *ProcessorTerms) { r.Name = strings.Repeat("a", 81) }},
		{"terms_version", FaultControlCharacter, func(r *ProcessorTerms) { r.TermsVersion, r.DPA = "a\tb", "x" }},
		{"training", FaultNotAnAnswer, func(r *ProcessorTerms) { r.Training = TrainingNotApplicable }},
		{"human_access", FaultNotAnAnswer, func(r *ProcessorTerms) { r.HumanAccess, r.DPA = "x", "x" }},
		{"dpa", FaultNotADay, func(r *ProcessorTerms) { r.DPA, r.Retention = "none", "x" }},
		{"retention", FaultNotAnAnswer, func(r *ProcessorTerms) { r.Retention = "none" }},
	} {
		r := good
		c.set(&r)
		if part, err := r.Fault(); part != c.part || err != error(c.fault) {
			t.Errorf("%+v: %q, %v; want %q, %v", r, part, err, c.part, c.fault)
		}
	}
	if part, err := good.Fault(); part != "" || err != nil {
		t.Errorf("a good record: %q, %v", part, err)
	}
	for text, want := range map[string]string{"SMTP.Mail.Example.": "smtp.mail.example", "localhost": "localhost", strings.Repeat("a", 253) + ".": strings.Repeat("a", 253)} {
		if got, err := PartyHost(text); err != nil || got != want {
			t.Errorf("the host %q is %q, %v; want %q", text, got, err, want)
		}
	}
	for text, want := range map[string]ShapeFault{
		"mail.example..": FaultNotAHostName, ".": FaultNotAHostName, "mail.example:25": FaultNotAHostName, "192.0.2.7": FaultNotAHostName,
		"ма.example": FaultNotAHostName, strings.Repeat("a", 254): FaultTooLong, strings.Repeat("a", 300): FaultTooLong, "a\xff": FaultNotUTF8,
	} {
		if got, err := PartyHost(text); err != error(want) || got != "" {
			t.Errorf("the host %q is %q, %v; want %v", text, got, err, want)
		}
	}
}
