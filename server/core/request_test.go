package core

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestTheRequestIsStripped(t *testing.T) {
	const email, ip = "[email address]", "[IP address]"
	for said, want := range map[string]string{
		// Email addresses: at each end of a turn, inside it, and against its marks.
		"jane@example.com is mine":                     email + " is mine",
		"write to jane.doe+x@mail.example.co.uk today": "write to " + email + " today",
		"it is jane@example.com":                       "it is " + email,
		"it is jane@example.com.":                      "it is " + email + ".",
		"(jane@example.com)":                           "(" + email + ")",
		"<jane@example.com>, or JOE@EXAMPLE.ORG":       "<" + email + ">, or " + email,
		"mailto:jane@example.com":                      "mailto:" + email,
		"zoë@exämple.com and zoe\u0308@example.com":    email + " and " + email,
		"jane@10.0.0.1":                                email,
		"jane@localhost":                               "jane@localhost",
		"meet @ noon. ok":                              "meet @ noon. ok",
		"follow @jane":                                 "follow @jane",

		// IP addresses of both versions.
		"10.0.0.1 is it":                          ip + " is it",
		"it is 192.168.1.20":                      "it is " + ip,
		"it is 192.168.1.20.":                     "it is " + ip + ".",
		"it was 10.0.0.1... then":                 "it was " + ip + "... then",
		"10.0.0.1:8080":                           ip + ":8080",
		"IP:10.0.0.1":                             "IP:" + ip,
		"IP: 10.0.0.1:":                           "IP: " + ip + ":",
		"[10.0.0.1]":                              "[" + ip + "]",
		"10.0.0.0/8 and 10.0.0.2":                 ip + "/8 and " + ip,
		"x10.0.0.1y":                              "x" + ip + "y",
		"2001:db8::1":                             ip,
		"IPv6:2001:db8::1":                        "IPv6:" + ip,
		"my ipv6:fe80::1c2a.":                     "my ipv6:" + ip + ".",
		"Node:fe80::1%en0, up":                    "Node:" + ip + ", up",
		"Device:2001:db8:0:0:0:0:0:1":             "Device:" + ip,
		"face::1a":                                ip,
		"code::a:b1 and Node:10:30":               "code::a:b1 and Node:10:30",
		"it was 192.168.001.010":                  "it was " + ip,
		"010.001.002.003 and 1.2.3.0004":          ip + " and 1.2.3.0004",
		"o\u2019brien@example.com":                email,
		"at 2001:DB8:0:0:0:0:0:1.":                "at " + ip + ".",
		"[2001:db8::1]:8080":                      "[" + ip + "]:8080",
		"::1":                                     ip,
		"it is 2001:db8:::":                       "it is 2001:db8:::",
		"fe80::1%en0 is the link":                 ip + " is the link",
		"fe80::1%en0.":                            ip + ".",
		"fe80::1%12 and 10.0.0.1":                 ip + " and " + ip,
		"::ffff:10.0.0.1":                         ip,
		"version 1.2.3.4":                         "version " + ip,
		"added:2001:db8::1":                       "added:" + ip,
		"12345:2001:db8::1, then":                 "12345:" + ip + ", then",
		"bad:2001:db8:0:0:0:0:0:1":                "bad:" + ip,
		"both jane@example.com and 10.0.0.1, yes": "both " + email + " and " + ip + ", yes",

		// What only looks like one.
		"at 10:30":              "at 10:30",
		"at 10:30:15":           "at 10:30:15",
		"on 25.12.2026":         "on 25.12.2026",
		"version 1.2.3":         "version 1.2.3",
		"part 1.2.3.4.5":        "part 1.2.3.4.5",
		"300.1.1.1":             "300.1.1.1",
		"std::vector":           "std::vector",
		"a :: b":                "a :: b",
		"it cost 3.50.":         "it cost 3.50.",
		"ratio 1:2, yes.":       "ratio 1:2, yes.",
		"00:1a:2b:3c:4d:5e":     "00:1a:2b:3c:4d:5e",
		"deadbeef:1 and face:1": "deadbeef:1 and face:1",
		"":                      "",
	} {
		for _, member := range []bool{true, false} {
			p := Prompt{Conversation: []Exchange{{Member: member, Text: said}}}
			if got := p.Request("m", CallSettings{}).Conversation[0]; got.Text != want || got.Member != member {
				t.Errorf("%q goes out as %q, want %q", said, got.Text, want)
			}
		}
	}

	// The operator's own material is not touched, nor is the prompt.
	const contact = "Write to help@example.com or see 10.0.0.1."
	p := Assemble(PromptInput{TimeOfDay: "evening at 10.0.0.9", Conversation: []Exchange{{Member: true, Text: contact}}})
	p.System = append(p.System, Block{Text: contact, Cache: true})
	system, said := slices.Clone(p.System), slices.Clone(p.Conversation)
	r := p.Request("claude-opus-5-5", CallSettings{MaxTokens: 7, Effort: EffortLow, Thinking: ThinkingAdaptive})
	if !slices.Equal(r.System, system) || r.Model != "claude-opus-5-5" || r.MaxTokens != 7 || r.Effort != EffortLow || r.Thinking != ThinkingAdaptive {
		t.Errorf("the request is %+v", r)
	}
	if !slices.Equal(p.Conversation, said) || !slices.Equal(p.System, system) {
		t.Error("the prompt was altered")
	}
	r.System[0].Text = "changed"
	if p.System[0].Text == "changed" {
		t.Error("the request shares its blocks with the prompt")
	}
	if first := r.Conversation[0].Text; !strings.Contains(first, "evening at "+ip) {
		t.Errorf("the time band went out as %q", first)
	}
	if last := r.Conversation[len(r.Conversation)-1].Text; last != "Write to "+email+" or see "+ip+"." {
		t.Errorf("the member's turn went out as %q", last)
	}
}

// shapeOf is every field a value of a type can hold, at every depth, with its type.
func shapeOf(at string, t reflect.Type) []string {
	switch t.Kind() {
	case reflect.Slice, reflect.Pointer, reflect.Array:
		return shapeOf(at+"[]", t.Elem())
	case reflect.Map, reflect.Interface, reflect.Func, reflect.Chan:
		return []string{at + " " + t.String()}
	case reflect.Struct:
		var out []string
		for i := range t.NumField() {
			f := t.Field(i)
			out = append(out, shapeOf(at+"."+f.Name, f.Type)...)
		}
		return out
	}
	return []string{at + " " + t.Kind().String()}
}

// TestTheRequestsShape lists every field that can reach a vendor or the assembly of what
// does. None names a member. A field added at any depth is not on the list, and whoever adds
// it says here why it may cross.
func TestTheRequestsShape(t *testing.T) {
	want := []string{
		// Persona and Manner (Story 3.7) are the operator's own words for how the mentor presents
		// itself and speaks, from the served snapshot: written by the operator, read by the rules
		// before any save, and never a member's. The operator's reason for them stays behind.
		"PromptInput.Persona string", "PromptInput.Manner string",
		"PromptInput.DialPosition int", "PromptInput.TimeOfDay string", "PromptInput.OpeningSilence bool",
		"PromptInput.Practice[] string", "PromptInput.Conversation[].Member bool", "PromptInput.Conversation[].Text string",
		"CallSettings.MaxTokens int", "CallSettings.Effort string", "CallSettings.Thinking string",
		"ModelRequest.Model string", "ModelRequest.System[].Text string", "ModelRequest.System[].Cache bool",
		"ModelRequest.Conversation[].Member bool", "ModelRequest.Conversation[].Text string",
		"ModelRequest.MaxTokens int", "ModelRequest.Effort string", "ModelRequest.Thinking string",
	}
	var got []string
	for _, v := range []any{PromptInput{}, CallSettings{}, ModelRequest{}} {
		got = append(got, shapeOf(reflect.TypeOf(v).Name(), reflect.TypeOf(v))...)
	}
	if !slices.Equal(got, want) {
		t.Errorf("the fields are\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
