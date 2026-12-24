package core

import (
	"errors"
	"strings"
	"testing"
)

func TestTheBusinessFormIsPinned(t *testing.T) {
	got, err := Canonical(KindBusiness, Business{
		Name: "Ben & Co", Tagline: "A quiet place to <practise>", Domain: "ben.example",
		Colours: map[string]string{"fg-1": "#4a2e30", "bg": "#fdf9f1"},
	})
	if err != nil {
		t.Fatal(err)
	}
	const want = `{
  "name": "Ben & Co",
  "tagline": "A quiet place to <practise>",
  "domain": "ben.example",
  "colours": {
    "bg": "#fdf9f1",
    "fg-1": "#4a2e30"
  }
}
`
	if string(got) != want {
		t.Errorf("the business file is\n%s\nwant\n%s", got, want)
	}
	back, err := ParseBusiness(got)
	if err != nil || back.Name != "Ben & Co" || back.Colours["bg"] != "#fdf9f1" || len(back.Colours) != 2 {
		t.Errorf("read back as %+v, %v", back, err)
	}

	got, err = Canonical(KindBusiness, Business{Name: "Ben"})
	if want := "{\n  \"name\": \"Ben\",\n  \"tagline\": \"\",\n  \"domain\": \"\",\n  \"colours\": {}\n}\n"; err != nil || string(got) != want {
		t.Errorf("with no colour set: %q, %v; want %q", got, err, want)
	}
	if !(Business{Colours: map[string]string{}}).Empty() || (Business{Domain: "a.example"}).Empty() || (Business{Colours: map[string]string{"bg": "#ffffff"}}).Empty() {
		t.Error("Empty does not read all four values")
	}
	for name, body := range map[string]string{
		"not JSON":        "name: Ben",
		"another field":   `{"name":"Ben","slogan":"x"}`,
		"more after it":   `{"name":"Ben"} {"name":"Bo"}`,
		"nothing":         "",
		"a list":          "[]",
		"a colour's list": `{"colours":["#ffffff"]}`,
	} {
		if _, err := ParseBusiness([]byte(body)); !errors.Is(err, ErrKindValue) {
			t.Errorf("%s: %v, want ErrKindValue", name, err)
		}
	}
}

func TestHostNames(t *testing.T) {
	label63 := strings.Repeat("a", 63)
	long := strings.Join([]string{label63, label63, label63}, ".") // 191 octets
	for _, c := range []struct{ in, want string }{
		{"mentor.example", "mentor.example"},
		{"Mentor.EXAMPLE", "mentor.example"},
		{"a-b.c-d.example", "a-b.c-d.example"},
		{"1.example", "1.example"},
		{"xn--caf-dma.example", "xn--caf-dma.example"},
		{label63 + ".example", label63 + ".example"},
		{long + "." + strings.Repeat("b", 61), long + "." + strings.Repeat("b", 61)}, // 253
	} {
		if got, err := HostName(c.in); err != nil || got != c.want {
			t.Errorf("%q: %q, %v; want %q", c.in, got, err, c.want)
		}
	}
	for _, c := range []struct {
		name, in string
		want     ShapeFault
	}{
		{"one label", "mentor", FaultNotAHostName},
		{"nothing", "", FaultNotAHostName},
		{"a trailing dot", "mentor.example.", FaultNotAHostName},
		{"a leading dot", ".example", FaultNotAHostName},
		{"an empty label", "a..example", FaultNotAHostName},
		{"a leading hyphen", "-a.example", FaultNotAHostName},
		{"a trailing hyphen", "a-.example", FaultNotAHostName},
		{"an underscore", "a_b.example", FaultNotAHostName},
		{"a space", "a b.example", FaultNotAHostName},
		{"an address", "https://a.example", FaultNotAHostName},
		{"a port", "a.example:443", FaultNotAHostName},
		{"a number for its last label", "127.0.0.1", FaultNotAHostName},
		{"a letter outside ASCII", "café.example", FaultNotAHostName},
		{"a letter that lower-cases into ASCII", "\u212aite.example", FaultNotAHostName},
		{"a label of 64", label63 + "a.example", FaultNotAHostName},
		{"254 octets", long + "." + strings.Repeat("b", 62), FaultTooLong},
		{"a line feed", "a.example\n", FaultControlCharacter},
		{"a tab", "a\t.example", FaultControlCharacter},
		{"not UTF-8", "a\xff.example", FaultNotUTF8},
	} {
		if got, err := HostName(c.in); err != c.want || got != "" {
			t.Errorf("%s: %q, %v; want %v", c.name, got, err, c.want)
		}
	}
}

func TestTheBusinessCheckReportsTheField(t *testing.T) {
	l := compile(t, testLists())
	claim := say("a", "therapist", "in your pocket")
	check := func(b Business) []Finding {
		t.Helper()
		return checkKind(t, l, KindBusiness, ProfileTeaching, b)
	}
	for _, c := range []struct {
		field string
		value Business
	}{
		{"tagline", Business{Name: "Ben", Tagline: claim, Domain: "ben.example"}},
		{"name", Business{Name: claim, Tagline: "A quiet place"}},
		{"domain", Business{Name: "Ben", Domain: "my-" + "therapist" + "-online.example"}},
	} {
		got := check(c.value)
		if len(got) != 1 || got[0].Rule != "CCR-10" || got[0].Field != c.field || got[0].Passage == "" {
			t.Errorf("a claim in the %s gave %+v", c.field, got)
		}
	}
	got := check(Business{Name: "Ben", Colours: map[string]string{"fg-1": "#fdf9f1"}})
	if len(got) == 0 {
		t.Fatal("a failing pair passed")
	}
	for _, f := range got {
		if f.Field != "colours" {
			t.Errorf("a failing pair is reported in %q", f.Field)
		}
	}
	if got := check(Business{Name: "Ben", Tagline: "A quiet place", Domain: "ben.example", Colours: map[string]string{"bg": "#ffffff"}}); len(got) != 0 {
		t.Errorf("a clean business gave %+v", got)
	}
	if _, err := l.CheckKind(KindBusiness, ProfileTeaching, Business{Colours: map[string]string{"bg": "white"}}); !errors.Is(err, ErrKindValue) {
		t.Errorf("a value that is no colour: %v, want ErrKindValue", err)
	}
}
