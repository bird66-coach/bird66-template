package app

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"mentor.example/server/core"
)

// Every company and host here is made up, and no record says that a real vendor's terms hold
// anything.

func recordOf(role, vendor, host string, r ProcessorRecord) Change {
	return Change{Field: "processor_terms", Processor: &ProcessorChange{Role: role, Vendor: vendor, Host: host, Record: &r}}
}

func removal(role, vendor, host string) Change {
	return Change{Field: "processor_terms", Processor: &ProcessorChange{Role: role, Vendor: vendor, Host: host}}
}

// whole is a record that lacks nothing any party but one must show.
var whole = ProcessorRecord{Name: "Oakfield", TermsVersion: "3 March 2026", Training: "off", HumanAccess: "limited", DPA: "2026-04-01"}

const recordsPath = "processor-terms/records.json"

// entry is one record as it stands in the stored file, written out.
func entry(role, vendor, host string, r ProcessorRecord) string {
	return fmt.Sprintf("    {\n      \"role\": %q,\n      \"vendor\": %q,\n      \"host\": %q,\n      \"name\": %q,\n      \"terms_version\": %q,\n"+
		"      \"training\": %q,\n      \"human_access\": %q,\n      \"dpa\": %q,\n      \"retention\": %q\n    }",
		role, vendor, host, r.Name, r.TermsVersion, r.Training, r.HumanAccess, r.DPA, r.Retention)
}

func recordsFile(entries ...string) string {
	return "{\n  \"records\": [\n" + strings.Join(entries, ",\n") + "\n  ]\n}\n"
}

// revision is the head's row and its file of records, "" when it holds none.
func (b *bench) revision() (parent, kind, checks, file string) {
	b.t.Helper()
	if err := b.super.QueryRowContext(context.Background(),
		`SELECT coalesce(parent_id, ''), change_kind, checks,
			coalesce((SELECT convert_from(body, 'UTF8') FROM processor_terms_file f WHERE f.revision_id = r.revision_id AND path = '`+recordsPath+`'), '')
		 FROM revision r WHERE revision_id = $1`, b.read().RevisionID).Scan(&parent, &kind, &checks, &file); err != nil {
		b.t.Fatal(err)
	}
	return parent, kind, checks, file
}

func (b *bench) processors(inUse []core.Party, served *Served) Processors {
	b.t.Helper()
	got, err := b.Processors(context.Background(), inUse, served)
	if err != nil {
		b.t.Fatal(err)
	}
	return got
}

func TestARecordIsARevision(t *testing.T) {
	b := newBench(t)
	record := func(checks ...string) string {
		s := "{\n  \"checks_version\": 1,\n  \"profile\": \"core\",\n  \"pack_version\": \"" + packVersion + "\",\n  \"pack_hash\": \"" + packHash +
			"\",\n  \"field\": \"processor_terms\",\n  \"results\": [\n"
		var runs []string
		for _, c := range checks {
			runs = append(runs, "    {\n      \"check\": \""+c+"\",\n      \"kind\": \"processor_terms\",\n      \"result\": \"passed\"\n    }")
		}
		return s + strings.Join(runs, ",\n") + "\n  ]\n}\n"
	}
	parent := ""
	holds := func(name, id, wantChecks, wantFile string) {
		t.Helper()
		gotParent, kind, checks, file := b.revision()
		if gotParent != parent || kind != "processor_terms" {
			t.Errorf("%s: the parent is %q and the kind %q, want %q and processor_terms", name, gotParent, kind, parent)
		}
		if checks != wantChecks {
			t.Errorf("%s: the checks record is\n%s\nwant\n%s", name, checks, wantChecks)
		}
		if file != wantFile {
			t.Errorf("%s: the file is\n%s\nwant\n%s", name, file, wantFile)
		}
		parent = id
	}
	unchanged := func(name string, c Change) {
		t.Helper()
		before := b.rows()
		if got, err := b.try(c); err != nil || got != (Saved{RevisionID: parent, Unchanged: true}) || b.rows() != before {
			t.Errorf("%s: %+v, %v, rows %v after %v; want unchanged", name, got, err, b.rows(), before)
		}
	}
	saved, cleared := record("shape", "key_shapes"), record("shape")
	// The first save brings the default model with it, and its record names that file's check.
	first := strings.Replace(saved, "\n  ]\n}\n", ",\n    {\n      \"check\": \"shape\",\n      \"kind\": \"model\",\n      \"result\": \"passed\"\n    }\n  ]\n}\n", 1)
	relay := entry("mail_relay", "", "mail.example", whole)

	unchanged("a removal on an empty instance", removal("mail_relay", "", "mail.example"))
	holds("the first record", b.save(recordOf("mail_relay", "", "mail.example", whole)).RevisionID, first, recordsFile(relay))
	unchanged("the same record again", recordOf("mail_relay", "", "mail.example", whole))
	unchanged("the same, its host typed another way", recordOf("mail_relay", "", "MAIL.example.", whole))

	// A second party's record is a second revision, and keeps the first.
	model := whole
	model.Name = "Oakfield & Models"
	holds("a second party's", b.save(recordOf("model_vendor", "anthropic", "model.example", model)).RevisionID, saved,
		recordsFile(strings.ReplaceAll(entry("model_vendor", "anthropic", "model.example", model), `\u0026`, "&"), relay))
	changed := model
	changed.TermsVersion = "4 March 2026"
	holds("the second changed", b.save(recordOf("model_vendor", "anthropic", "model.example", changed)).RevisionID, saved,
		recordsFile(entry("model_vendor", "anthropic", "model.example", changed), relay))
	unchanged("a removal of what is not there", removal("model_vendor", "openai", "model.example"))
	unchanged("a removal of a host it covers", removal("mail_relay", "", "smtp.mail.example"))

	// Another field's save carries the file.
	parent = b.save(Change{Field: "name", Text: "Example Studio"}).RevisionID
	if _, kind, _, file := b.revision(); kind != "content" || file != recordsFile(entry("model_vendor", "anthropic", "model.example", changed), relay) {
		t.Errorf("after a name's save the kind is %q and the file\n%s", kind, file)
	}

	holds("a removal", b.save(removal("model_vendor", "anthropic", "model.example")).RevisionID, cleared, recordsFile(relay))
	holds("the last one's removal", b.save(removal("mail_relay", "", "Mail.example.")).RevisionID, cleared, "")
	if got := b.paths(); !slices.Equal(got, []string{"branding/business.json"}) {
		t.Errorf("after the last removal the files are %v", got)
	}
}

func TestAnUnfinishedRecordIsStored(t *testing.T) {
	b := newBench(t)
	b.save(recordOf("mail_relay", "", "mail.example", ProcessorRecord{Name: "Oakfield Mail"}))
	b.save(recordOf("model_vendor", "openai", "model.example", ProcessorRecord{Name: "Oakfield Models"}))
	b.save(recordOf("gpu_host", "", "gpu.example", ProcessorRecord{Name: "Oakfield Machines", TermsVersion: "  "}))
	four := []string{"terms_version", "training_off", "human_access", "dpa"}
	want := map[string][]string{"mail_relay": four, "model_vendor": append(slices.Clone(four), "zero_retention"), "gpu_host": four}
	got := b.processors(nil, &Served{})
	if len(got.Parties) != len(want) {
		t.Fatalf("the read has %d parties, want %d", len(got.Parties), len(want))
	}
	for _, p := range got.Parties {
		if p.Draft.MayServe || !slices.Equal(p.Draft.Missing, want[p.Role]) || p.Record == nil {
			t.Errorf("%s: %+v, want the items %v", p.Role, p.Draft, want[p.Role])
		}
	}
}

func TestAnInvalidRecordIsNamedByItsField(t *testing.T) {
	b := newBench(t)
	with := func(set func(r *ProcessorRecord)) ProcessorRecord {
		r := whole
		set(&r)
		return r
	}
	relay := func(set func(r *ProcessorRecord)) Change {
		return recordOf("mail_relay", "", "mail.example", with(set))
	}
	for _, c := range []struct {
		name, field, reason string
		change              Change
	}{
		{"no party handed in", "processor_terms", "wrong_value", Change{Field: "processor_terms"}},
		{"a text", "processor_terms", "wrong_value", Change{Field: "processor_terms", Text: "x", Processor: &ProcessorChange{}}},
		{"a record for a text", "name", "wrong_value", Change{Field: "name", Processor: &ProcessorChange{}}},
		{"a record for the colours", "colours", "wrong_value", Change{Field: "colours", Colours: map[string]string{}, Processor: &ProcessorChange{}}},
		{"a record for an image", "logo", "wrong_value", Change{Field: "logo", Image: []byte{}, Processor: &ProcessorChange{}}},
		{"no role", "role", "not_a_party", recordOf("", "", "mail.example", whole)},
		{"an unknown role", "role", "not_a_party", recordOf("push_relay", "", "", whole)},
		{"an unknown vendor", "vendor", "not_a_party", recordOf("model_vendor", "oakfield", "model.example", whole)},
		{"a relay with a vendor", "vendor", "not_a_party", recordOf("mail_relay", "openai", "mail.example", whole)},
		{"no host", "host", "not_a_host_name", recordOf("mail_relay", "", "", whole)},
		{"a host with a port", "host", "not_a_host_name", recordOf("mail_relay", "", "mail.example:587", whole)},
		{"an address", "host", "not_a_host_name", recordOf("mail_relay", "", "https://mail.example", whole)},
		{"a numeric host", "host", "not_a_host_name", recordOf("gpu_host", "", "192.0.2.7", whole)},
		{"a long host", "host", "too_long", recordOf("mail_relay", "", strings.Repeat("a", 254), whole)},
		{"no name", "name", "no_name", relay(func(r *ProcessorRecord) { r.Name = "" })},
		{"a name of marks", "name", "no_name", relay(func(r *ProcessorRecord) { r.Name = " - " })},
		{"a long name", "name", "too_long", relay(func(r *ProcessorRecord) { r.Name = strings.Repeat("a", 81) })},
		{"two lines of name", "name", "not_one_line", relay(func(r *ProcessorRecord) { r.Name = "a\nb" })},
		{"a long version", "terms_version", "too_long", relay(func(r *ProcessorRecord) { r.TermsVersion = strings.Repeat("a", 121) })},
		{"a tab", "terms_version", "control_character", relay(func(r *ProcessorRecord) { r.TermsVersion = "a\tb" })},
		{"not UTF-8", "terms_version", "not_utf8", relay(func(r *ProcessorRecord) { r.TermsVersion = "a\xff" })},
		{"training on", "training", "not_an_answer", relay(func(r *ProcessorRecord) { r.Training = "on" })},
		{"a GPU host's training does not apply", "training", "not_an_answer", recordOf("gpu_host", "", "gpu.example", with(func(r *ProcessorRecord) { r.Training = "not_applicable" }))},
		{"access without limit", "human_access", "not_an_answer", relay(func(r *ProcessorRecord) { r.HumanAccess = "unlimited" })},
		{"a day that is none", "dpa", "not_a_day", relay(func(r *ProcessorRecord) { r.DPA = "2026-02-30" })},
		{"a day in words", "dpa", "not_a_day", relay(func(r *ProcessorRecord) { r.DPA = "none" })},
		{"a day to come", "dpa", "day_in_future", relay(func(r *ProcessorRecord) { r.DPA = "2027-01-01" })},
		{"a day to come, and more after it", "dpa", "day_in_future", relay(func(r *ProcessorRecord) { r.DPA, r.Retention = "2027-01-01", "x" })},
		{"a day to come, and more before it", "training", "not_an_answer", relay(func(r *ProcessorRecord) { r.DPA, r.Training = "2027-01-01", "on" })},
		{"a relay's retention", "retention", "not_an_answer", relay(func(r *ProcessorRecord) { r.Retention = "zero" })},
		{"another vendor's retention", "retention", "not_an_answer", recordOf("model_vendor", "anthropic", "model.example", with(func(r *ProcessorRecord) { r.Retention = "modified_abuse_monitoring" }))},
		{"removing no party", "role", "not_a_party", removal("", "", "")},
		{"removing a numeric host", "host", "not_a_host_name", removal("mail_relay", "", "192.0.2.7")},
	} {
		if got := refused[*Invalid](b, c.name, c.change); *got != (Invalid{Field: c.field, Reason: c.reason}) {
			t.Errorf("%s: %+v, want %s of %q", c.name, *got, c.reason, c.field)
		}
	}
	if n := b.rows(); n != [4]int{} {
		t.Errorf("the rows are %v, want none", n)
	}

	b.save(recordOf("mail_relay", "", "SMTP.Mail.Example.", whole))
	if _, _, _, file := b.revision(); file != recordsFile(entry("mail_relay", "", "smtp.mail.example", whole)) {
		t.Errorf("a host typed in capitals is stored as\n%s", file)
	}

	// The fortieth record is stored, and the next refused; one there already can change, and
	// a removal makes room.
	for i := range 39 {
		b.save(recordOf("mail_relay", "", fmt.Sprintf("m%d.example", i), whole))
	}
	if got := refused[*Invalid](b, "one too many", recordOf("oidc_client", "", "community.example", whole)); *got != (Invalid{Field: "processor_terms", Reason: "too_many_records"}) {
		t.Errorf("one too many: %+v", *got)
	}
	b.save(recordOf("mail_relay", "", "m7.example", with(func(r *ProcessorRecord) { r.Name = "Another" })))
	b.save(removal("mail_relay", "", "m7.example"))
	b.save(recordOf("oidc_client", "", "community.example", whole))
}

func TestAnAgreementIsNotInTheFuture(t *testing.T) {
	b := newBench(t)
	b.now = func() time.Time { return time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC) }
	on := func(day string) Change {
		r := whole
		r.DPA = day
		return recordOf("mail_relay", "", "mail.example", r)
	}
	// It is already the 26th where the day begins first.
	b.save(on("2026-12-26"))
	b.save(on("2026-12-25"))
	if got := refused[*Invalid](b, "the day after tomorrow", on("2026-12-27")); *got != (Invalid{Field: "dpa", Reason: "day_in_future"}) {
		t.Errorf("the day after tomorrow: %+v", *got)
	}
	// Before ten in the morning UTC no place on earth has the next day.
	b.now = func() time.Time { return time.Date(2026, 12, 25, 9, 59, 0, 0, time.UTC) }
	refused[*Invalid](b, "tomorrow", on("2026-12-26"))
}

func TestARecordIsNotReadByTheLists(t *testing.T) {
	b := newBench(t)
	word := "Thera" + "pist"
	r := whole
	r.Name, r.TermsVersion = word+" Mail Company", "Terms for every "+word
	b.save(recordOf("mail_relay", "", "mail.example", r))
	refused[*Refusal](b, "the same word in the tagline", Change{Field: "tagline", Text: "A " + word + " in a pocket."})
	b.save(Change{Field: "profile", Text: "teaching_profile"})
	if _, _, checks, file := b.revision(); file != recordsFile(entry("mail_relay", "", "mail.example", r)) ||
		!strings.Contains(checks, "      \"check\": \"shape\",\n      \"kind\": \"processor_terms\",") || strings.Contains(checks, "key_shapes") {
		t.Errorf("after the switch the file is\n%s\nand the checks record\n%s", file, checks)
	}
}

func storedRecords(t *testing.T, b *bench) []core.ProcessorTerms {
	t.Helper()
	files, err := b.store.Files(context.Background(), b.read().RevisionID)
	if err != nil {
		t.Fatal(err)
	}
	records, err := core.SnapshotProcessorTerms(files)
	if err != nil {
		t.Fatal(err)
	}
	return records
}

// serve serves the head as the publisher does: from the store, through servable.
func (b *bench) serve(s *Served) {
	b.t.Helper()
	next, word, err := b.servable(b.read().RevisionID, nil)
	if err != nil {
		b.t.Fatal(word, err)
	}
	s.Set(next)
}

// servable makes what is served of a stored revision, with some of its files changed.
func (b *bench) servable(id string, change map[string][]byte) (Snapshot, string, error) {
	b.t.Helper()
	snap, err := b.store.Snapshot(context.Background(), id)
	if err != nil {
		b.t.Fatal(err)
	}
	maps.Copy(snap.Bodies, change)
	return servable(snap, "", core.Pack{}, func(p core.Pack, _ core.Overlays) (core.Pack, error) { return p, nil })
}

func TestServedAnswersForAParty(t *testing.T) {
	b := newBench(t)
	relay := core.Party{Role: "mail_relay", Host: "smtp.mail.example"}
	var s Served
	asks := func(name string, may bool, missing ...core.TermsItem) {
		t.Helper()
		if ok, got := s.MayServe(relay); ok != may || !slices.Equal(got, missing) {
			t.Errorf("%s: %v, %v; want %v, %v", name, ok, got, may, missing)
		}
	}
	asks("before anything is served", false, "record")
	b.save(recordOf("mail_relay", "", "mail.example", ProcessorRecord{Name: "Oakfield Mail", Training: "off", HumanAccess: "none", DPA: "2026-04-01"}))
	asks("an unfinished draft", false, "record")
	b.serve(&s)
	asks("an unfinished record served", false, "terms_version")
	b.save(recordOf("mail_relay", "", "mail.example", whole))
	asks("a complete draft", false, "terms_version")
	b.serve(&s)
	asks("a complete record served", true)

	// Records that do not read are no snapshot to serve, and never "none".
	broken := map[string][]byte{core.PathProcessorTerms: []byte("{\n  \"records\": []\n}\n")}
	if next, word, err := b.servable(b.read().RevisionID, broken); !errors.Is(err, ErrServedProcessorTerms) || word != wordTermsRefused || next.RevisionID != "" {
		t.Errorf("a file of records that does not read: %+v, %q, %v", next, word, err)
	}

	b.save(removal("mail_relay", "", "mail.example"))
	asks("a removal in the draft", true)
	b.serve(&s)
	asks("a snapshot without the file", false, "record")
}

// TestAPublishedRecordIsServed takes a record the whole way: a draft that holds one is
// published, its commit holds the file, and it speaks for its party once the commit passed.
func TestAPublishedRecordIsServed(t *testing.T) {
	x := newPress(t)
	relay := core.Party{Role: "mail_relay", Host: "smtp.mail.example"}
	id := x.save(recordOf("mail_relay", "", "mail.example", whole)).RevisionID
	commit := x.publish(id)
	x.pass()
	if ok, missing := x.served.MayServe(relay); ok || !slices.Equal(missing, []core.TermsItem{core.ItemRecord}) {
		t.Errorf("published and not yet passed: %v, %v", ok, missing)
	}
	x.hub.Result(commit, testBuild, "success")
	x.pass()
	x.serves(id)
	if ok, missing := x.served.MayServe(relay); !ok {
		t.Errorf("passed and served: %v is missing", missing)
	}
}

func TestTheProcessorsRead(t *testing.T) {
	b := newBench(t)
	model := core.Party{Role: "model_vendor", Vendor: "anthropic", Host: "api.model.example"}
	relay := core.Party{Role: "mail_relay", Host: "smtp.mail.example"}
	near, far := core.Party{Role: "gpu_host", Host: "a.gpu.example"}, core.Party{Role: "gpu_host", Host: "b.gpu.example"}
	inUse := []core.Party{model, relay, near, far}
	var s Served

	no := func(items ...string) Standing { return Standing{Missing: items} }
	yes := Standing{MayServe: true, Missing: []string{}}
	row := func(p core.Party, r *ProcessorRecord, host string, draft, served Standing, label string) ProcessorParty {
		return ProcessorParty{Role: p.Role, Vendor: p.Vendor, Host: p.Host, InUse: true, Record: r, RecordHost: host, Draft: draft, Served: served, Label: label}
	}
	reads := func(name string, want ...ProcessorParty) {
		t.Helper()
		got := b.processors(inUse, &s)
		if got.RevisionID != b.read().RevisionID {
			t.Errorf("%s: the revision is %q", name, got.RevisionID)
		}
		if len(got.Parties) != len(want) {
			t.Fatalf("%s: %d parties, want %d: %+v", name, len(got.Parties), len(want), got.Parties)
		}
		for i := range want {
			if !reflect.DeepEqual(got.Parties[i], want[i]) {
				t.Errorf("%s: party %d is %+v, want %+v", name, i, got.Parties[i], want[i])
			}
		}
	}
	none := func(p core.Party, label string) ProcessorParty {
		return row(p, nil, "", no("record"), no("record"), label)
	}
	const fixtures, mayNot, may = "fixtures_only", "may_not_serve", "may_serve"
	reads("no record", none(model, fixtures), none(relay, mayNot), none(near, mayNot), none(far, mayNot))

	bare := ProcessorRecord{Name: "Oakfield"}
	four := no("terms_version", "training_off", "human_access", "dpa")
	b.save(recordOf("model_vendor", "anthropic", "model.example", bare))
	b.save(recordOf("mail_relay", "", "smtp.mail.example", bare))
	reads("unfinished records", row(model, &bare, "model.example", four, no("record"), fixtures),
		row(relay, &bare, "smtp.mail.example", four, no("record"), mayNot), none(near, mayNot), none(far, mayNot))

	b.save(recordOf("model_vendor", "anthropic", "model.example", whole))
	b.save(recordOf("mail_relay", "", "smtp.mail.example", whole))
	b.save(recordOf("gpu_host", "", "gpu.example", whole)) // it covers two in use, and is shown under both
	b.save(recordOf("identity_provider", "", "id.example", bare))
	b.save(recordOf("model_vendor", "openai", "other.example", whole))
	other := func(p core.Party, r *ProcessorRecord, draft Standing, label string) ProcessorParty {
		out := row(p, r, p.Host, draft, no("record"), label)
		out.InUse = false
		return out
	}
	others := []ProcessorParty{
		other(core.Party{Role: "model_vendor", Vendor: "openai", Host: "other.example"}, &whole, no("zero_retention"), fixtures),
		other(core.Party{Role: "identity_provider", Host: "id.example"}, &bare, four, mayNot),
	}
	reads("complete in the draft alone", append([]ProcessorParty{
		row(model, &whole, "model.example", yes, no("record"), fixtures), row(relay, &whole, "smtp.mail.example", yes, no("record"), mayNot),
		row(near, &whole, "gpu.example", yes, no("record"), mayNot), row(far, &whole, "gpu.example", yes, no("record"), mayNot),
	}, others...)...)

	b.serve(&s)
	others[0].Served, others[1].Served = no("zero_retention"), four
	reads("served", append([]ProcessorParty{
		row(model, &whole, "model.example", yes, yes, may), row(relay, &whole, "smtp.mail.example", yes, yes, may),
		row(near, &whole, "gpu.example", yes, yes, may), row(far, &whole, "gpu.example", yes, yes, may),
	}, others...)...)

	// A draft that takes a record away changes no label.
	b.save(removal("mail_relay", "", "smtp.mail.example"))
	if got := b.processors(inUse, &s).Parties[1]; !reflect.DeepEqual(got, row(relay, nil, "", no("record"), yes, may)) {
		t.Errorf("after a drafted removal the relay is %+v", got)
	}

	// An endpoint no record can name, whose nearest record is still listed.
	inUse = []core.Party{{Role: "model_vendor", Vendor: "anthropic", Host: "192.0.2.7"}, {Role: "gpu_host", Host: "a_b.gpu.example"}}
	got := b.processors(inUse, &s)
	for i, label := range []string{fixtures, mayNot} {
		if want := row(inUse[i], nil, "", no("host_name"), no("host_name"), label); !reflect.DeepEqual(got.Parties[i], want) {
			t.Errorf("a host that is no name: %+v, want %+v", got.Parties[i], want)
		}
	}
	if !slices.ContainsFunc(got.Parties[2:], func(p ProcessorParty) bool { return p.Host == "gpu.example" && !p.InUse }) {
		t.Errorf("the record for gpu.example is not among the others: %+v", got.Parties)
	}

	// The table the form is made from, and the bounds.
	off, either, access := []string{"off"}, []string{"off", "not_applicable"}, []string{"none", "limited"}
	want := []ProcessorOption{
		{"model_vendor", "anthropic", off, access, []string{"zero"}, false},
		{"model_vendor", "openai", off, access, []string{"zero", "modified_abuse_monitoring"}, true},
		{"voice_vendor", "elevenlabs", off, access, []string{"zero"}, false},
		{"mail_relay", "", either, access, []string{}, false},
		{"oidc_client", "", either, access, []string{}, false},
		{"identity_provider", "", either, access, []string{}, false},
		{"gpu_host", "", off, access, []string{}, false},
	}
	if !reflect.DeepEqual(got.Options, want) || got.Limits != (ProcessorLimits{40, 80, 120}) {
		t.Errorf("the options are %+v and the limits %+v", got.Options, got.Limits)
	}
}

func TestAnUnreadableFileOfRecordsIsAStoreFailure(t *testing.T) {
	b := newBench(t)
	ctx := context.Background()
	head := b.save(Change{Field: "name", Text: "Example Studio"}).RevisionID
	if _, err := b.super.ExecContext(ctx,
		`INSERT INTO processor_terms_file (revision_id, path, body, sha256) VALUES ($1, $2, '{"records":[]}', $3)`, head, recordsPath, packHash); err != nil {
		t.Fatal(err)
	}
	_, readErr := b.Processors(ctx, nil, &Served{})
	_, saveErr := b.Save(ctx, operator, head, recordOf("mail_relay", "", "mail.example", whole))
	for _, err := range []error{readErr, saveErr} {
		if !errors.Is(err, ErrStore) || err.Error() != ErrStore.Error()+": stored processor terms file" {
			t.Errorf("%v, want ErrStore and the step's word alone", err)
		}
	}
}
