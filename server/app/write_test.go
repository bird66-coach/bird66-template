package app

import (
	"bytes"
	"context"
	cryptorand "crypto/rand"
	"database/sql"
	"errors"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"maps"
	"math/rand"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"mentor.example/server/core"
	"mentor.example/server/infra/extract"
	"mentor.example/server/storage/console"
	"mentor.example/server/storage/dbtest"
	"mentor.example/server/storage/migrate"
	"mentor.example/server/storage/roles"
	"mentor.example/server/storage/secret"
)

var (
	testSecret = []byte("APP-TEST-A-0001-xxxxxxxxxxxxxxxxxxxxxxxx")
	operator   = Author{Kind: "operator", ID: "abcdefghijklmnopqrstuvwxyz"}
	savedAt    = time.Date(2026, 12, 25, 1, 2, 3, 456000000, time.UTC)
	packHash   = strings.Repeat("ab", 32)
)

const packVersion = "2026-12-01.1"

func terms(names ...string) []core.LexiconTerm {
	var out []core.LexiconTerm
	for _, n := range names {
		out = append(out, core.LexiconTerm{Term: n, Profiles: []string{"core", "teaching_profile"}})
	}
	return out
}

// lists are the test's own, with the condition list ruled as the compiler wants it. more
// joins the professional list.
func lists(t *testing.T, more ...string) *core.CompiledLexicon {
	t.Helper()
	l, err := core.NewLexicon([]core.LexiconList{
		{ID: "professional", Rule: "CCR-10", Terms: terms(append([]string{"therapist", "diagnose"}, more...)...)},
		{ID: "outcome", Rule: "CCR-11", Terms: append(terms("cure", "reduce anxiety"),
			core.LexiconTerm{Term: "progress", Profiles: []string{"teaching_profile"}})},
		{ID: "condition", Rule: "CCR-24", Terms: terms("depression")},
		{ID: "approval", Rule: "CCR-12", Terms: terms("clinically proven")},
		{ID: "option", Rule: "CCR-12", OperatorOption: true, Terms: terms("endorsed")},
	})
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// bench is a Writer over a database of its own, with a lexicon the test can change.
type bench struct {
	*Writer
	t       *testing.T
	super   *sql.DB
	lexicon *core.CompiledLexicon
	pack    core.Pack // what the loader verified, which the test can change
	now     time.Time
}

func newBench(t *testing.T) *bench {
	t.Helper()
	ctx := context.Background()
	super, superURL := dbtest.OpenWithURL(t)
	var schema string
	if err := super.QueryRowContext(ctx, `SELECT current_schema()`).Scan(&schema); err != nil {
		t.Fatal(err)
	}
	prefix := dbtest.RolePrefix(t)
	if _, err := migrate.Run(ctx, migrate.Options{
		SuperuserURL: superURL, Schema: schema, Prefix: prefix,
		Secrets: secret.Secrets{Current: testSecret}, LockKey: rand.Int63(), LockWait: 5 * time.Second,
	}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	pools, err := roles.Open(dbtest.BaseURL(t), prefix, secret.Secrets{Current: testSecret})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pools.Close() })
	b := &bench{t: t, super: super, lexicon: lists(t), pack: testPack(), now: savedAt}
	b.Writer = NewWriter(console.New(pools.DB(roles.Console)),
		func() *core.CompiledLexicon { return b.lexicon },
		func() *core.Pack { return &b.pack },
		func() time.Time { return b.now },
		DocumentSettings{Extract: extract.Text, Random: cryptorand.Reader})
	return b
}

// rows counts the rows: the revisions, the files of each file table, and the events.
func (b *bench) rows() (n [6]int) {
	b.t.Helper()
	if err := b.super.QueryRowContext(context.Background(),
		`SELECT (SELECT count(*) FROM revision), (SELECT count(*) FROM content_file), (SELECT count(*) FROM configuration_file),
			(SELECT count(*) FROM processor_terms_file), (SELECT count(*) FROM overlay_file), (SELECT count(*) FROM event_log)`).Scan(&n[0], &n[1], &n[2], &n[3], &n[4], &n[5]); err != nil {
		b.t.Fatal(err)
	}
	return n
}

func (b *bench) read() Business {
	b.t.Helper()
	got, err := b.Business(context.Background())
	if err != nil {
		b.t.Fatal(err)
	}
	return got
}

// try saves on the head.
func (b *bench) try(c Change) (Saved, error) {
	b.t.Helper()
	return b.Save(context.Background(), operator, b.read().RevisionID, c)
}

// save saves on the head and wants a new revision.
func (b *bench) save(c Change) Saved {
	b.t.Helper()
	before := b.rows()
	got, err := b.try(c)
	if err != nil {
		b.t.Fatalf("saving %s: %v", c.Field, err)
	}
	if after := b.rows(); got.Unchanged || got.RevisionID == "" || after[0] != before[0]+1 {
		b.t.Fatalf("saving %s: %+v, and %d revisions after %d", c.Field, got, after[0], before[0])
	}
	return got
}

// refused saves on the head and wants the error to be of its type, and nothing stored.
func refused[E error](b *bench, name string, c Change) E {
	b.t.Helper()
	before := b.rows()
	_, err := b.try(c)
	var want E
	if !errors.As(err, &want) {
		b.t.Fatalf("%s: %v, want a %T", name, err, want)
	}
	if after := b.rows(); after != before {
		b.t.Errorf("%s: the rows went from %v to %v on a refused save", name, before, after)
	}
	return want
}

// paths are the head's file rows, but for the model's: every revision has that one (Story
// 5.3), so its absence is a failure and its presence is not listed.
func (b *bench) paths() []string {
	b.t.Helper()
	rows, err := b.super.QueryContext(context.Background(),
		`SELECT path FROM content_file WHERE revision_id = $1 UNION ALL SELECT path FROM configuration_file WHERE revision_id = $1
			UNION ALL SELECT path FROM overlay_file WHERE revision_id = $1
			UNION ALL SELECT path FROM processor_terms_file WHERE revision_id = $1`, b.read().RevisionID)
	if err != nil {
		b.t.Fatal(err)
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			b.t.Fatal(err)
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		b.t.Fatal(err)
	}
	slices.Sort(out)
	at, ok := slices.BinarySearch(out, core.PathModel)
	if ok {
		out = slices.Delete(out, at, at+1)
	} else if b.read().RevisionID != "" {
		b.t.Errorf("the head names no model: its files are %v", out)
	}
	return out
}

func picture(side int) image.Image {
	m := image.NewRGBA(image.Rect(0, 0, side, side))
	for i := range m.Pix {
		m.Pix[i] = uint8(i*31) | 1
	}
	return m
}

func encoded(t *testing.T, format string) []byte {
	t.Helper()
	var out bytes.Buffer
	var err error
	switch format {
	case "png":
		err = png.Encode(&out, picture(16))
	case "jpeg":
		err = jpeg.Encode(&out, picture(16), nil)
	case "gif":
		err = gif.Encode(&out, image.NewPaletted(image.Rect(0, 0, 8, 8), color.Palette{color.Black, color.White}), nil)
	}
	if err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// The two plants of AC 7, made when the test runs.
var (
	professional = "Clear words. Your own " + "thera" + "pist in a pocket. Every day."
	outcome      = "Talk it out and " + "cu" + "re it."
)

func TestARefusedSaveStoresNothing(t *testing.T) {
	b := newBench(t)
	r := refused[*Refusal](b, "on an empty instance", Change{Field: "tagline", Text: professional})
	if len(r.Findings) == 0 {
		t.Error("a refusal with no finding")
	}
	b.save(Change{Field: "tagline", Text: "Clear words, every day."})
	refused[*Refusal](b, "over a stored value", Change{Field: "tagline", Text: professional})
	refused[*Refusal](b, "a statement", Change{Field: "intended_purpose", Text: "It will " + "cu" + "re you."})
	if got := b.read(); got.Tagline != "Clear words, every day." || got.IntendedPurpose != "" {
		t.Errorf("after the refusals the head holds %q and %q", got.Tagline, got.IntendedPurpose)
	}
}

func TestAPlantedClaimInTheTaglineIsRefused(t *testing.T) {
	b := newBench(t)
	for _, c := range []struct{ text, rule, passage string }{
		{professional, "CCR-10", "Your own " + "thera" + "pist in a pocket."},
		{outcome, "CCR-11", outcome},
	} {
		r := refused[*Refusal](b, c.rule, Change{Field: "tagline", Text: c.text})
		statement, _ := core.RuleStatement(c.rule)
		want := []Finding{{Field: "tagline", Passage: c.passage, Rule: c.rule, Statement: statement}}
		if statement == "" || !reflect.DeepEqual(r.Findings, want) || r.More != 0 {
			t.Errorf("%s: %+v, want %+v", c.rule, r, want)
		}
		if strings.Contains(r.Error(), "pocket") || strings.Contains(r.Error(), "Talk") {
			t.Errorf("the error's text quotes the passage: %v", r)
		}
	}
	// The statement reads an outcome word under its own rule, and names its field.
	r := refused[*Refusal](b, "statement", Change{Field: "intended_purpose", Text: outcome})
	if r.Findings[0].Rule != "CCR-09" || r.Findings[0].Field != "intended_purpose" {
		t.Errorf("the statement's finding is %+v", r.Findings[0])
	}
}

func TestSaveWithoutALexiconStoresNothing(t *testing.T) {
	b := newBench(t)
	b.lexicon = nil
	for _, c := range []Change{
		{Field: "name", Text: "Example Studio"},
		{Field: "no_such_field"},
		{Field: "logo", Image: encoded(t, "png")},
		recordOf("mail_relay", "", "mail.example", ProcessorRecord{Name: "Oakfield Mail"}),
	} {
		if _, err := b.try(c); !errors.Is(err, ErrChecksUnavailable) {
			t.Errorf("%s: %v, want ErrChecksUnavailable", c.Field, err)
		}
	}
	if n := b.rows(); n != [6]int{} {
		t.Errorf("the rows are %v, want none", n)
	}
}

func TestAKeyShapedValueIsRefusedAndWithheld(t *testing.T) {
	b := newBench(t)
	awsKey := "AK" + "IA" + "QXMWRTKCVBNHJDFG"
	modal := "a" + "k-" + "Zq9xLm3PwR7tKc2VbN8hJd"
	statement, _ := core.RuleStatement(core.RuleKeyShape)
	for _, c := range []struct{ field, text, rule string }{
		{"name", "Studio " + awsKey, "aws-access-key-id"},
		{"tagline", "Words " + modal, "modal-token"},
		{"domain", modal + ".example", "modal-token"},
		{"intended_purpose", "A place to practise.\nKey: " + awsKey, "aws-access-key-id"},
	} {
		r := refused[*Refusal](b, c.field, Change{Field: c.field, Text: c.text})
		want := []Finding{{Field: c.field, Rule: c.rule, Statement: statement, Withheld: true}}
		if !reflect.DeepEqual(r.Findings, want) {
			t.Errorf("%s: %+v, want %+v", c.field, r.Findings, want)
		}
	}
	// A persona's three texts are each read, and each finding names its own.
	key := "Key: " + awsKey
	for field, change := range map[string]Change{"persona": says(key, "", why), "manner": says("", key, why), "rationale": says("You are plain.", "", key)} {
		r := refused[*Refusal](b, field, change)
		want := []Finding{{Field: field, Rule: "aws-access-key-id", Statement: statement, Withheld: true}}
		if !reflect.DeepEqual(r.Findings, want) {
			t.Errorf("%s: %+v, want %+v", field, r.Findings, want)
		}
	}

	// A record's two texts are read each under its own name, and neither is repeated.
	both := refused[*Refusal](b, "a record", recordOf("mail_relay", "", "mail.example", ProcessorRecord{Name: "Oakfield " + awsKey, TermsVersion: "of " + modal}))
	want := []Finding{
		{Field: "name", Rule: "aws-access-key-id", Statement: statement, Withheld: true},
		{Field: "terms_version", Rule: "modal-token", Statement: statement, Withheld: true},
	}
	if !reflect.DeepEqual(both.Findings, want) {
		t.Errorf("a record: %+v, want %+v", both.Findings, want)
	}
}

func TestAnInvalidValueIsNamedByItsReason(t *testing.T) {
	b := newBench(t)
	aLogo := encoded(t, "png")
	long := func(n int) string { return strings.Repeat("a", n) }
	host := func(n int) string { // n octets of labels under .example
		return strings.Repeat(long(49)+".", 5)[:n-len(".example")-1] + "a.example"
	}
	for _, c := range []struct {
		name, field, reason string
		change              Change
	}{
		{"unknown field", "", "unknown_field", Change{Field: "motto", Text: "x"}},
		{"no field", "", "unknown_field", Change{Text: "x"}},
		{"colours for a text", "name", "wrong_value", Change{Field: "name", Colours: map[string]string{}}},
		{"an image for a text", "tagline", "wrong_value", Change{Field: "tagline", Image: aLogo}},
		{"a text for the colours", "colours", "wrong_value", Change{Field: "colours", Text: "x"}},
		{"an empty text for the colours", "colours", "wrong_value", Change{Field: "colours"}},
		{"a text for an image", "logo", "wrong_value", Change{Field: "logo", Text: "x"}},
		{"colours for an image", "backdrop", "wrong_value", Change{Field: "backdrop", Colours: map[string]string{}}},
		{"not UTF-8", "name", "not_utf8", Change{Field: "name", Text: "a\xff"}},
		{"a long name", "name", "too_long", Change{Field: "name", Text: long(81)}},
		{"a long tagline", "tagline", "too_long", Change{Field: "tagline", Text: long(161)}},
		{"a long statement", "intended_purpose", "too_long", Change{Field: "intended_purpose", Text: long(2001)}},
		{"a long key-shaped name", "name", "too_long", Change{Field: "name", Text: "AK" + "IA" + "QXMWRTKCVBNHJDFG " + long(60)}},
		{"two lines of name", "name", "not_one_line", Change{Field: "name", Text: "a\nb"}},
		{"two lines of tagline", "tagline", "not_one_line", Change{Field: "tagline", Text: "a\nb"}},
		{"a tab", "name", "control_character", Change{Field: "name", Text: "a\tb"}},
		{"a carriage return", "intended_purpose", "control_character", Change{Field: "intended_purpose", Text: "a\r\nb"}},
		{"a trailing tab", "intended_purpose", "control_character", Change{Field: "intended_purpose", Text: "a\t"}},
		{"a long domain", "domain", "too_long", Change{Field: "domain", Text: host(254)}},
		{"a long label", "domain", "not_a_host_name", Change{Field: "domain", Text: long(64) + ".example"}},
		{"five digits", "colours", "not_a_colour", Change{Field: "colours", Colours: map[string]string{"bg": "#12345"}}},
		{"a colour's name", "colours", "not_a_colour", Change{Field: "colours", Colours: map[string]string{"bg": "white"}}},
		{"a primitive", "colours", "unknown_role", Change{Field: "colours", Colours: map[string]string{"accent-500": "#112233"}}},
		{"an unknown role with no colour", "colours", "unknown_role", Change{Field: "colours", Colours: map[string]string{"nope": "white"}}},
		{"two at fault, the lower a value", "colours", "not_a_colour", Change{Field: "colours", Colours: map[string]string{"bg": "white", "nope": "#112233"}}},
		{"two at fault, the lower a role", "colours", "unknown_role", Change{Field: "colours", Colours: map[string]string{"aaa": "#112233", "bg": "white"}}},
		{"no profile", "profile", "not_a_profile", Change{Field: "profile"}},
		{"a third profile", "profile", "not_a_profile", Change{Field: "profile", Text: "wellbeing"}},
		{"a key-shaped profile", "profile", "not_a_profile", Change{Field: "profile", Text: "AK" + "IA" + "QXMWRTKCVBNHJDFG"}},
		{"colours for a profile", "profile", "wrong_value", Change{Field: "profile", Colours: map[string]string{}}},
		{"no position", "course_position", "not_a_position_choice", Change{Field: "course_position"}},
		{"a third position", "course_position", "not_a_position_choice", Change{Field: "course_position", Text: "true"}},
		{"an image for a position", "course_position", "wrong_value", Change{Field: "course_position", Image: aLogo}},
		{"a text for a persona", "persona", "wrong_value", Change{Field: "persona", Text: "x"}},
		{"a persona for a text", "name", "wrong_value", Change{Field: "name", Persona: &PersonaTexts{}}},
		{"a persona not UTF-8", "persona", "not_utf8", says("a\xff", "", why)},
		{"a long persona", "persona", "too_long", says(long(4001), "", why)},
		{"a long manner", "manner", "too_long", says("", long(4001), why)},
		{"a long rationale", "rationale", "too_long", says("x", "", long(2001))},
		{"a tab in a manner", "manner", "control_character", says("", "a\tb", why)},
		{"no rationale", "rationale", "no_rationale", says("x", "", "")},
		{"a rationale of spaces", "rationale", "no_rationale", says("x", "", " \n")},
		{"a GIF", "logo", "not_an_image", Change{Field: "logo", Image: encoded(t, "gif")}},
		{"a large backdrop", "backdrop", "image_too_large", Change{Field: "backdrop", Image: append(slices.Clone(aLogo), make([]byte, 1048576)...)}},
	} {
		for range 8 { // a map has no order: the answer must not change with it
			if got := refused[*Invalid](b, c.name, c.change); *got != (Invalid{Field: c.field, Reason: c.reason}) {
				t.Errorf("%s: %+v, want %s of %q", c.name, *got, c.reason, c.field)
				break
			}
			if c.change.Colours == nil {
				break
			}
		}
	}

	// At the bound each is stored as it was typed.
	name, statement := strings.Repeat("é", 80), "One line.\n"+long(1990)
	b.save(Change{Field: "name", Text: name})
	b.save(Change{Field: "tagline", Text: long(160)})
	// The statement's bound is on what is stored: the newline a text area ends in is no part of it.
	b.save(Change{Field: "intended_purpose", Text: long(2000) + "\n"})
	if got := b.read().IntendedPurpose; got != long(2000) {
		t.Errorf("two thousand characters and a newline read back as %d characters", len(got))
	}
	b.save(Change{Field: "intended_purpose", Text: statement})
	b.save(Change{Field: "domain", Text: strings.ToUpper(host(253))})
	b.save(Change{Field: "colours", Colours: map[string]string{"bg": "#FFFFFF"}})
	b.save(says(strings.Repeat("é", 4000), "One line.\n"+long(3990), long(2000)))
	if got := b.persona(); got.Persona != strings.Repeat("é", 4000) || got.Manner != "One line.\n"+long(3990) || got.Rationale != long(2000) {
		t.Errorf("a persona at its bounds reads back as %d, %d and %d bytes", len(got.Persona), len(got.Manner), len(got.Rationale))
	}
	got := b.read()
	if got.Name != name || got.Tagline != long(160) || got.IntendedPurpose != statement ||
		got.Domain != host(253) || !maps.Equal(got.Colours, map[string]string{"bg": "#ffffff"}) {
		t.Errorf("the values at their bounds read back as %+v", got)
	}
}

func TestASavedDraftCarriesItsAuthorAndTime(t *testing.T) {
	b := newBench(t)
	first := b.save(Change{Field: "name", Text: "Example Studio"})
	second := b.save(Change{Field: "tagline", Text: "Clear words."})
	for id, parent := range map[string]string{first.RevisionID: "", second.RevisionID: first.RevisionID} {
		var gotParent sql.NullString
		var author, status, kind string
		var at time.Time
		if err := b.super.QueryRowContext(context.Background(),
			`SELECT parent_id, author, status, change_kind, created_at FROM revision WHERE revision_id = $1`, id).
			Scan(&gotParent, &author, &status, &kind, &at); err != nil {
			t.Fatal(err)
		}
		if gotParent.String != parent || gotParent.Valid != (parent != "") || author != "operator:"+operator.ID ||
			status != "draft" || kind != "content" || !at.Equal(savedAt) {
			t.Errorf("the row holds %v, %s, %s, %s, %v", gotParent, author, status, kind, at)
		}
	}
	// A failure of the store is ErrStore, with its SQLSTATE and no value.
	_, err := b.Save(context.Background(), Author{Kind: "operator", ID: "someone"}, second.RevisionID, Change{Field: "name", Text: "Another"})
	if !errors.Is(err, ErrStore) || !errors.Is(err, console.ErrRevision) || !strings.Contains(err.Error(), "23514") || strings.Contains(err.Error(), "someone") {
		t.Errorf("a bad author: %v", err)
	}
}

func TestASlotHoldsOneImage(t *testing.T) {
	b := newBench(t)
	ctx := context.Background()
	step := func(name string, c Change, want ...string) {
		t.Helper()
		b.save(c)
		if got := b.paths(); !slices.Equal(got, want) {
			t.Errorf("%s: the files are %v, want %v", name, got, want)
		}
	}
	served := func(want string) {
		t.Helper()
		typ, body, err := b.Image(ctx, "logo")
		if err != nil || typ != want {
			t.Fatalf("the logo is served as %q, %v, want %q", typ, err, want)
		}
		if _, format, err := image.Decode(bytes.NewReader(body)); want != "" && (err != nil || "image/"+format != want) {
			t.Errorf("the logo's bytes are %q, %v", format, err)
		}
	}
	step("a PNG", Change{Field: "logo", Image: encoded(t, "png")}, "branding/logo.png")
	served("image/png")
	step("then a JPEG", Change{Field: "logo", Image: encoded(t, "jpeg")}, "branding/logo.jpg")
	served("image/jpeg")
	step("a backdrop beside it", Change{Field: "backdrop", Image: encoded(t, "png")}, "branding/backdrop.png", "branding/logo.jpg")
	step("the logo removed", Change{Field: "logo", Image: []byte{}}, "branding/backdrop.png")
	served("")
	step("the backdrop removed", Change{Field: "backdrop", Image: []byte{}})
	step("a statement", Change{Field: "intended_purpose", Text: "A place to practise. \n"}, "intended-purpose.txt")
	step("the statement cleared", Change{Field: "intended_purpose", Text: " \n"})
	step("a name", Change{Field: "name", Text: "Example Studio"}, "branding/business.json")
	step("a tagline", Change{Field: "tagline", Text: "Clear words."}, "branding/business.json")
	step("the name cleared", Change{Field: "name"}, "branding/business.json")
	step("the last value cleared", Change{Field: "tagline"})
}

func TestAnUnchangedSaveStoresNothing(t *testing.T) {
	b := newBench(t)
	unchanged := func(name, head string, c Change) {
		t.Helper()
		before := b.rows()
		got, err := b.try(c)
		if err != nil || got != (Saved{RevisionID: head, Unchanged: true}) || b.rows() != before {
			t.Errorf("%s: %+v, %v, rows %v after %v", name, got, err, b.rows(), before)
		}
	}
	for _, c := range []Change{
		{Field: "name"}, {Field: "domain"}, {Field: "intended_purpose"},
		{Field: "colours", Colours: map[string]string{}}, {Field: "logo", Image: []byte{}},
	} {
		unchanged("clearing "+c.Field+" with nothing stored", "", c)
	}
	b.save(Change{Field: "name", Text: "Example Studio"})
	head := b.save(Change{Field: "logo", Image: encoded(t, "png")}).RevisionID
	unchanged("the same name", head, Change{Field: "name", Text: "Example Studio"})
	unchanged("the same logo", head, Change{Field: "logo", Image: encoded(t, "png")})

	// The profile chosen again is unchanged, and keeps the course position; it is not
	// checked again either, so a passage the lists have come to refuse does not refuse it.
	b.save(Change{Field: "profile", Text: "teaching_profile"})
	head = b.save(Change{Field: "course_position", Text: "shown"}).RevisionID
	unchanged("the same position", head, Change{Field: "course_position", Text: "shown"})
	b.lexicon = lists(t, "studio")
	unchanged("the same profile over a stale name", head, Change{Field: "profile", Text: "teaching_profile"})
	if got := b.read(); got.Profile != "teaching_profile" || got.CoursePosition != "shown" {
		t.Errorf("after the profile was chosen again the read is %q, %q", got.Profile, got.CoursePosition)
	}
	refused[*Refusal](b, "another profile over a stale name", Change{Field: "profile", Text: "core"})
	b.lexicon = lists(t)

	// Changed and changed back is a new revision, not an old identifier again.
	b.save(Change{Field: "name", Text: "Another"})
	if back := b.save(Change{Field: "name", Text: "Example Studio"}); back.RevisionID == head {
		t.Error("a value changed back repeats an identifier")
	}
}

func TestAStaleParentIsRefused(t *testing.T) {
	b := newBench(t)
	ctx := context.Background()
	try := func(name, parent string, c Change) {
		t.Helper()
		before := b.rows()
		if _, err := b.Save(ctx, operator, parent, c); !errors.Is(err, ErrDraftMoved) {
			t.Errorf("%s: %v, want ErrDraftMoved", name, err)
		}
		if after := b.rows(); after != before {
			t.Errorf("%s: the rows went from %v to %v", name, before, after)
		}
	}
	good, bad := Change{Field: "tagline", Text: "Clear words."}, Change{Field: "tagline", Text: professional}
	try("a parent on an empty instance", packHash, good)
	first := b.save(Change{Field: "name", Text: "Example Studio"}).RevisionID
	b.save(Change{Field: "name", Text: "Another Studio"})
	for _, c := range []Change{good, bad} {
		try("an old parent", first, c)
		try("no such parent", packHash, c)
		try("no parent", "", c)
	}
	// The head decides whether the field is there at all, so a stale parent is told first.
	try("a position on an old parent", first, Change{Field: "course_position", Text: "shown"})
	try("a profile on an old parent", first, Change{Field: "profile", Text: "teaching_profile"})
}

func TestTheChecksRecordNamesWhatRan(t *testing.T) {
	b := newBench(t)
	under := "core"
	run := func(kind string, checks ...string) (out [][2]string) {
		for _, c := range checks {
			out = append(out, [2]string{c, kind})
		}
		return out
	}
	recordOf := func(field string, checks ...[2]string) string {
		s := "{\n  \"checks_version\": 1,\n  \"profile\": \"" + under + "\",\n  \"pack_version\": \"" + packVersion +
			"\",\n  \"pack_hash\": \"" + packHash + "\",\n  \"field\": \"" + field + "\",\n  \"results\": "
		if len(checks) == 0 {
			return s + "[]\n}\n"
		}
		s += "[\n"
		for i, c := range checks {
			s += "    {\n      \"check\": \"" + c[0] + "\",\n      \"kind\": \"" + c[1] + "\",\n      \"result\": \"passed\"\n    }"
			if i < len(checks)-1 {
				s += ","
			}
			s += "\n"
		}
		return s + "  ]\n}\n"
	}
	record := func(field, kind string, checks ...string) string { return recordOf(field, run(kind, checks...)...) }
	stored := func(change Change) string {
		t.Helper()
		saved := b.save(change)
		var got string
		if err := b.super.QueryRowContext(context.Background(), `SELECT checks FROM revision WHERE revision_id = $1`, saved.RevisionID).Scan(&got); err != nil {
			t.Fatal(err)
		}
		return got
	}
	for _, c := range []struct {
		change Change
		want   string
	}{
		// The first save brings the default model with it, and its record names that file's check.
		{Change{Field: "name", Text: "Example Studio"}, recordOf("name", slices.Concat(run("business", "shape", "key_shapes", "lexicon"), run("model", "shape"))...)},
		{Change{Field: "domain", Text: "studio.example"}, record("domain", "business", "shape", "key_shapes", "lexicon")},
		{Change{Field: "colours", Colours: map[string]string{"bg": "#ffffff"}}, record("colours", "business", "shape", "contrast")},
		{Change{Field: "intended_purpose", Text: "A place to practise."}, record("intended_purpose", "intended_purpose", "shape", "key_shapes", "lexicon")},
		{Change{Field: "logo", Image: encoded(t, "png")}, record("logo", "brand_image", "shape")},
		// A clearing save records the checks it ran and no other: the kind's check does not run
		// over a value that is no longer there, and nothing is decoded for an image removed.
		{Change{Field: "intended_purpose", Text: ""}, record("intended_purpose", "intended_purpose", "shape", "key_shapes")},
		{Change{Field: "logo", Image: []byte{}}, record("logo", "brand_image")},
		{Change{Field: "name", Text: ""}, record("name", "business", "shape", "key_shapes", "lexicon")},
		{Change{Field: "colours", Colours: map[string]string{}}, record("colours", "business", "shape", "contrast")},
		{Change{Field: "domain", Text: ""}, record("domain", "business", "shape", "key_shapes")},
	} {
		if got := stored(c.change); got != c.want {
			t.Errorf("%s: the record is\n%s\nwant\n%s", c.change.Field, got, c.want)
		}
	}

	// A switch records the profile's own check and then every stored file's, in path order,
	// under the profile it brings. The first choice, over a draft that holds the model's file
	// alone, has its own and that one's.
	if got, want := stored(Change{Field: "profile", Text: "core"}), recordOf("profile", slices.Concat(run("profile", "shape"), run("model", "shape"))...); got != want {
		t.Errorf("the first choice's record is\n%s\nwant\n%s", got, want)
	}
	b.save(Change{Field: "name", Text: "Example Studio"})
	b.save(Change{Field: "intended_purpose", Text: "A place to practise."})
	b.save(Change{Field: "logo", Image: encoded(t, "png")})
	under = "teaching_profile"
	want := recordOf("profile", slices.Concat(run("profile", "shape"), run("business", "lexicon", "contrast"),
		run("brand_image", "shape"), run("model", "shape"), run("intended_purpose", "lexicon"))...)
	if got := stored(Change{Field: "profile", Text: "teaching_profile"}); got != want {
		t.Errorf("the switch's record is\n%s\nwant\n%s", got, want)
	}
	if got, want := stored(Change{Field: "course_position", Text: "shown"}), record("course_position", "profile", "shape"); got != want {
		t.Errorf("the position's record is\n%s\nwant\n%s", got, want)
	}
	if got, want := stored(Change{Field: "tagline", Text: "Clear words."}), record("tagline", "business", "shape", "key_shapes", "lexicon"); got != want {
		t.Errorf("a later save's record is\n%s\nwant\n%s", got, want)
	}
}

func TestAColourPairUnderAAIsRefusedWithTheReason(t *testing.T) {
	b := newBench(t)
	b.save(Change{Field: "colours", Colours: map[string]string{"bg": "#ffffff"}})
	r := refused[*Refusal](b, "a pale link", Change{Field: "colours", Colours: map[string]string{"link": "#e0e0e0"}})
	statement, _ := core.RuleStatement("WCAG 2.2 SC 1.4.3")
	for _, f := range r.Findings {
		if f.Field != "colours" || !strings.HasPrefix(f.Passage, "link #e0e0e0 on ") || !strings.HasSuffix(f.Passage, " to 1, under 4.5 to 1") ||
			f.Rule != "WCAG 2.2 SC 1.4.3" || f.Statement != statement || f.Withheld {
			t.Errorf("the finding is %+v", f)
		}
	}
	if got := b.read().Colours; !maps.Equal(got, map[string]string{"bg": "#ffffff"}) {
		t.Errorf("after the refusal the colours are %v", got)
	}
}

func TestARefusalIsCutAtTwelve(t *testing.T) {
	b := newBench(t)
	sentence := "A " + "thera" + "pist. "
	for n, want := range map[int][2]int{12: {12, 0}, 13: {12, 1}} {
		r := refused[*Refusal](b, "many", Change{Field: "intended_purpose", Text: strings.Repeat(sentence, n)})
		if len(r.Findings) != want[0] || r.More != want[1] {
			t.Errorf("%d findings gave %d and %d more, want %v", n, len(r.Findings), r.More, want)
		}
	}
}

func TestTwoStaleFieldsAreMendedInTwoSaves(t *testing.T) {
	b := newBench(t)
	b.save(Change{Field: "name", Text: "Harbour Studio"})
	b.save(Change{Field: "tagline", Text: "Your harbour for words."})
	b.lexicon = lists(t, "harbour")
	refused[*Refusal](b, "a tagline that still fails", Change{Field: "tagline", Text: "A harbour of words."})
	b.save(Change{Field: "tagline", Text: "Clear words."})
	r := refused[*Refusal](b, "a name that still fails", Change{Field: "name", Text: "The Harbour"})
	if len(r.Findings) != 1 || r.Findings[0].Field != "name" {
		t.Errorf("the refusal is %+v", r)
	}
	b.save(Change{Field: "name", Text: "Example Studio"})
	if got := b.read(); got.Name != "Example Studio" || got.Tagline != "Clear words." {
		t.Errorf("the mended values are %q and %q", got.Name, got.Tagline)
	}
}

func TestTheReadGivesTheHeadTheValuesAndTheDefaults(t *testing.T) {
	b := newBench(t)
	ctx := context.Background()
	empty := b.read()
	want := Business{
		Colours: map[string]string{}, Defaults: empty.Defaults,
		LogoLimits: Limits{Bytes: 262144, Side: 1024}, BackdropLimits: Limits{Bytes: 1048576, Side: 2560},
		Documents: empty.Documents, // TestTheMemberDocumentsAreSaved reads them
	}
	if !reflect.DeepEqual(empty, want) {
		t.Errorf("with nothing stored the read is %+v", empty)
	}
	grounds := map[string]int{}
	for i, r := range core.ThemeRoles() {
		if i >= len(empty.Defaults) || empty.Defaults[i] != (Role{r.Name, string(r.Ground), r.Value}) {
			t.Fatalf("the defaults differ from the theme's at %d", i)
		}
		grounds[empty.Defaults[i].Ground]++
	}
	if len(empty.Defaults) != 28 || !maps.Equal(grounds, map[string]int{"light": 15, "dark": 7, "dark_card": 6}) {
		t.Errorf("%d defaults, by ground %v", len(empty.Defaults), grounds)
	}
	if css, err := b.DraftStylesheet(ctx); err != nil || css != "" {
		t.Errorf("with nothing stored the stylesheet is %q, %v", css, err)
	}
	for _, slot := range []string{"logo", "backdrop", "no_such_slot", ""} {
		if typ, body, err := b.Image(ctx, slot); err != nil || typ != "" || body != nil {
			t.Errorf("with nothing stored %q is %q, %d bytes, %v", slot, typ, len(body), err)
		}
	}

	b.save(Change{Field: "name", Text: "Example Studio"})
	b.save(Change{Field: "tagline", Text: "Clear words."})
	b.save(Change{Field: "domain", Text: "Studio.Example"})
	b.save(Change{Field: "intended_purpose", Text: "A place to practise.\nNothing more.\n\n"})
	b.save(Change{Field: "colours", Colours: map[string]string{"bg": "#FFFFFF"}})
	b.save(Change{Field: "logo", Image: encoded(t, "png")})
	b.save(Change{Field: "backdrop", Image: encoded(t, "jpeg")})
	head := b.save(Change{Field: "profile", Text: "teaching_profile"})
	want.Profile, want.CoursePosition = "teaching_profile", "hidden"
	want.RevisionID, want.Name, want.Tagline, want.Domain = head.RevisionID, "Example Studio", "Clear words.", "studio.example"
	want.IntendedPurpose, want.Logo, want.Backdrop = "A place to practise.\nNothing more.", true, true
	want.Colours = map[string]string{"bg": "#ffffff"}
	if got := b.read(); !reflect.DeepEqual(got, want) {
		t.Errorf("the read is %+v, want %+v", got, want)
	}
	if css, err := b.DraftStylesheet(ctx); err != nil || css != "html:root{--bg:#ffffff;}\n" {
		t.Errorf("the stylesheet is %q, %v", css, err)
	}
	stored, err := core.RewriteImage("backdrop", encoded(t, "jpeg"))
	if err != nil {
		t.Fatal(err)
	}
	if typ, body, err := b.Image(ctx, "backdrop"); err != nil || typ != "image/jpeg" || !bytes.Equal(body, stored.Bytes) {
		t.Errorf("the backdrop is %q, %d bytes, %v", typ, len(body), err)
	}
}

func TestTheServedColoursAreCheckedAgain(t *testing.T) {
	for name, c := range map[string]struct {
		colours map[string]string
		css     string
		err     error
	}{
		"none":            {nil, "", nil},
		"a colour":        {map[string]string{"bg": "#FFFFFF"}, "html:root{--bg:#ffffff;}\n", nil},
		"a failing pair":  {map[string]string{"link": "#e0e0e0"}, "", ErrServedColours},
		"an unknown role": {map[string]string{"nope": "#112233"}, "", ErrServedColours},
		"no colour":       {map[string]string{"bg": "white"}, "", ErrServedColours},
	} {
		if css, err := stylesheet(c.colours); css != c.css || !errors.Is(err, c.err) {
			t.Errorf("%s: %q, %v", name, css, err)
		}
	}
	var s Served
	if _, ok := s.Current(); ok || s.Stylesheet() != "" {
		t.Error("the zero value serves something")
	}
}

func TestAStoredFileThatDoesNotParseIsAStoreFailure(t *testing.T) {
	b := newBench(t)
	ctx := context.Background()
	if _, err := b.super.ExecContext(ctx,
		`INSERT INTO revision (revision_id, author, change_kind, content_hash, checks, status, created_at) VALUES ($1, $2, 'content', $1, '{}', 'draft', now())`,
		packHash, "operator:"+operator.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := b.super.ExecContext(ctx,
		`INSERT INTO content_file (revision_id, path, body, sha256) VALUES ($1, 'branding/business.json', '{"name": "Example', $1)`, packHash); err != nil {
		t.Fatal(err)
	}
	_, readErr := b.Business(ctx)
	_, saveErr := b.Save(ctx, operator, packHash, Change{Field: "tagline", Text: "Clear words."})
	for _, err := range []error{readErr, saveErr} {
		if !errors.Is(err, ErrStore) || err.Error() != ErrStore.Error()+": stored business file" {
			t.Errorf("%v, want ErrStore and the step's word alone", err)
		}
	}
}

// TestNewWriterNeedsItsSettings holds that a write path with no extractor or no randomness
// is refused where it is built, and not at the first upload.
func TestNewWriterNeedsItsSettings(t *testing.T) {
	whole := DocumentSettings{Extract: extract.Text, Random: cryptorand.Reader}
	for name, s := range map[string]DocumentSettings{
		"nothing": {}, "no extractor": {Random: whole.Random}, "no randomness": {Extract: whole.Extract},
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: NewWriter returned a writer", name)
				}
			}()
			NewWriter(nil, nil, nil, nil, s)
		}()
	}
	if NewWriter(nil, nil, nil, nil, whole) == nil {
		t.Error("whole settings give no writer")
	}
}
