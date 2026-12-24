package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"mentor.example/server/adapters/voice/voicev1"
	"mentor.example/server/transport/sessionv1"
)

// goMessage is a generated struct and the type constant it goes with.
type goMessage struct {
	value any
	typ   string
}

// goMessages names every generated struct, since Go cannot list a package's types. A
// message with no entry here fails, and so does an entry with no message.
var goMessages = map[string]map[string]goMessage{
	"session.v1.json": {
		"session_auth":      {sessionv1.SessionAuth{}, sessionv1.TypeSessionAuth},
		"hello":             {sessionv1.Hello{}, sessionv1.TypeHello},
		"speech_chunk_up":   {sessionv1.SpeechChunkUp{}, sessionv1.TypeSpeechChunk},
		"closing_up":        {sessionv1.ClosingUp{}, sessionv1.TypeClosing},
		"starting":          {sessionv1.Starting{}, sessionv1.TypeStarting},
		"ready":             {sessionv1.Ready{}, sessionv1.TypeReady},
		"transcript":        {sessionv1.Transcript{}, sessionv1.TypeTranscript},
		"disclosure":        {sessionv1.Disclosure{}, sessionv1.TypeDisclosure},
		"speech_chunk_down": {sessionv1.SpeechChunkDown{}, sessionv1.TypeSpeechChunk},
		"closing_down":      {sessionv1.ClosingDown{}, sessionv1.TypeClosing},
		"error":             {sessionv1.Error{}, sessionv1.TypeError},
	},
	"voice.v1.json": {
		"hello":             {voicev1.Hello{}, voicev1.TypeHello},
		"speech_chunk_up":   {voicev1.SpeechChunkUp{}, voicev1.TypeSpeechChunk},
		"speech_request":    {voicev1.SpeechRequest{}, voicev1.TypeSpeechRequest},
		"starting":          {voicev1.Starting{}, voicev1.TypeStarting},
		"ready":             {voicev1.Ready{}, voicev1.TypeReady},
		"transcript":        {voicev1.Transcript{}, voicev1.TypeTranscript},
		"speech_chunk_down": {voicev1.SpeechChunkDown{}, voicev1.TypeSpeechChunk},
		"error":             {voicev1.Error{}, voicev1.TypeError},
	},
}

// TestTheGoTypesMatch compares the generated structs, by reflection, with the schemas read
// by encoding/json and not by the command's own reader, so a fault in the reader or in the
// emitter shows here.
func TestTheGoTypesMatch(t *testing.T) {
	root := repoRoot(t)
	for file, structs := range goMessages {
		raw, err := os.ReadFile(filepath.Join(root, "protocol", file))
		if err != nil {
			t.Fatal(err)
		}
		var schema struct {
			Defs map[string]struct {
				Properties map[string]struct {
					Const           string
					Type            string
					ContentEncoding string
				}
				Required []string
			} `json:"$defs"`
		}
		if err := json.Unmarshal(raw, &schema); err != nil {
			t.Fatal(err)
		}
		read := 0
		for key, def := range schema.Defs {
			if def.Properties == nil {
				continue // a direction list
			}
			read++
			m, ok := structs[key]
			if !ok {
				t.Errorf("%s: %s has no entry in goMessages", file, key)
				continue
			}
			if got := def.Properties["type"].Const; got != m.typ {
				t.Errorf("%s: %s has the type %q, and its Go constant is %q", file, key, got, m.typ)
			}
			var want, got []string
			for name, p := range def.Properties {
				goType := map[string]string{"": "string", "string": "string", "integer": "int", "boolean": "bool"}[p.Type]
				if p.ContentEncoding != "" {
					goType = "[]uint8"
				}
				tag := name
				if !slices.Contains(def.Required, name) {
					tag += ",omitempty"
				}
				want = append(want, tag+" "+goType)
			}
			rt := reflect.TypeOf(m.value)
			for i := range rt.NumField() {
				f := rt.Field(i)
				got = append(got, f.Tag.Get("json")+" "+f.Type.String())
			}
			slices.Sort(want)
			slices.Sort(got)
			if !slices.Equal(got, want) {
				t.Errorf("%s: %s has the fields %q, and the schema makes them %q", file, rt.Name(), got, want)
			}
		}
		if read != len(structs) {
			t.Errorf("%s holds %d messages, and goMessages names %d", file, read, len(structs))
		}
	}
}

// TestAudioRoundTrips sends one second of samples up: 42,668 characters on the wire, the
// schema's maxLength, and the same bytes back.
func TestAudioRoundTrips(t *testing.T) {
	samples := make([]byte, sessionv1.SpeechChunkUpAudioMaxBytes)
	for i := range samples {
		samples[i] = byte(i * 7)
	}
	if len(samples) != 32000 {
		t.Fatalf("one second up is %d bytes, want 32000", len(samples))
	}
	frame, err := json.Marshal(sessionv1.SpeechChunkUp{Type: sessionv1.TypeSpeechChunk, Audio: samples})
	if err != nil {
		t.Fatal(err)
	}
	var wire map[string]string
	if err := json.Unmarshal(frame, &wire); err != nil {
		t.Fatal(err)
	}
	if got := len(wire["audio"]); got != 42668 {
		t.Errorf("the audio is %d characters on the wire, want 42668", got)
	}
	var back sessionv1.SpeechChunkUp
	if err := json.Unmarshal(frame, &back); err != nil {
		t.Fatal(err)
	}
	if back.Type != "speech_chunk" || !bytes.Equal(back.Audio, samples) {
		t.Error("the audio did not come back as it was sent")
	}
}

// check runs the command over root and returns its exit code and what it printed.
func check(root string, compare comparison) (int, string) {
	var out bytes.Buffer
	code := run([]string{root}, &out, compare)
	return code, out.String()
}

func TestTheTreeAgrees(t *testing.T) {
	code, out := check(repoRoot(t), differences)
	const want = "protocolcheck: 2 schemas, 19 messages, 4 sources and the embedded copy agree; self-test passed\n"
	if code != 0 || out != want {
		t.Errorf("exit %d, and it printed\n%s\nwant exit 0 and\n%s", code, out, want)
	}
}

// scratchTree is the files the command reads, copied from the repository.
func scratchTree(t *testing.T) string {
	t.Helper()
	from, to := repoRoot(t), t.TempDir()
	for _, dir := range []string{"protocol", copyDir} {
		if err := os.CopyFS(filepath.Join(to, dir), os.DirFS(filepath.Join(from, dir))); err != nil {
			t.Fatal(err)
		}
	}
	for _, r := range table {
		for _, o := range r.outputs {
			b, err := os.ReadFile(filepath.Join(from, o.path))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(filepath.Dir(filepath.Join(to, o.path)), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(to, o.path), b, 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	if code, out := check(to, differences); code != 0 {
		t.Fatalf("the scratch tree is red before anything is planted: exit %d\n%s", code, out)
	}
	return to
}

func TestADriftIsNamed(t *testing.T) {
	replace := func(file, old, new string) func(*testing.T, string) {
		return func(t *testing.T, root string) {
			t.Helper()
			path := filepath.Join(root, file)
			b, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Contains(b, []byte(old)) {
				t.Fatalf("%s does not hold %q, so nothing was planted", file, old)
			}
			if err := os.WriteFile(path, bytes.Replace(b, []byte(old), []byte(new), 1), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	remove := func(file string) func(*testing.T, string) {
		return func(t *testing.T, root string) {
			t.Helper()
			if err := os.RemoveAll(filepath.Join(root, file)); err != nil {
				t.Fatal(err)
			}
		}
	}
	const (
		sessionGo = "server/transport/sessionv1/frames.go"
		voiceGo   = "server/adapters/voice/voicev1/frames.go"
		sessionTS = "web/protocol/session_v1.ts"
		voicePy   = "voice/voice_v1.py"
	)
	for _, c := range []struct {
		name  string
		plant func(*testing.T, string)
		want  []string // the start of every line of difference
	}{
		{"a hand edit in the session's Go", replace(sessionGo, "Ticket string", "Pass string"), []string{sessionGo + " is not what the schema makes it"}},
		{"a hand edit in the voice's Go", replace(voiceGo, "= 24000", "= 48000"), []string{voiceGo + " is not what the schema makes it"}},
		{"a hand edit in the TypeScript", replace(sessionTS, "resumed: boolean", "resumed?: boolean"), []string{sessionTS + " is not what the schema makes it"}},
		{"a hand edit in the Python", replace(voicePy, "text: str", "words: str"), []string{voicePy + " is not what the schema makes it"}},
		{"a missing source", remove(sessionTS), []string{sessionTS + " is missing"}},
		{"a stale copy", replace(copyDir+"/voice.v1.json", "Always hello.", "Never hello."), []string{copyDir + "/voice.v1.json is not what the schema makes it"}},
		{"no copy", remove(copyDir), []string{copyDir + "/session.v1.json is missing", copyDir + "/voice.v1.json is missing"}},
		{"an extra file in the copy", func(t *testing.T, root string) {
			t.Helper()
			if err := os.WriteFile(filepath.Join(root, copyDir, ".extra"), nil, 0o644); err != nil {
				t.Fatal(err)
			}
		}, []string{copyDir + "/.extra should not be there"}},
		{"a schema changed alone", replace("protocol/session.v1.json", `"ticket_refused", `, ``), []string{
			sessionGo + " is not what the schema makes it", sessionTS + " is not what the schema makes it", copyDir + "/session.v1.json is not what the schema makes it",
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := scratchTree(t)
			c.plant(t, root)
			code, out := check(root, differences)
			if code != 1 {
				t.Errorf("exit %d, want 1\n%s", code, out)
			}
			lines := strings.Split(strings.TrimSpace(out), "\n")
			if len(lines) != len(c.want)+1 {
				t.Fatalf("it printed\n%s\nwant %d differences and a count", out, len(c.want))
			}
			for i, want := range c.want {
				if !strings.HasPrefix(lines[i], want+": run ") {
					t.Errorf("line %d is %q, want it to open %q and name the repair", i+1, lines[i], want)
				}
			}
		})
	}
}

// TestASilentSelfTestFails gives the command a comparison that never differs: it must say
// that it could not see, and never that all agree.
func TestASilentSelfTestFails(t *testing.T) {
	code, out := check(repoRoot(t), func(_, _ map[string][]byte) []difference { return nil })
	if code != 2 || !strings.Contains(out, "self-test failed: the plant did not fire: an added field in session.v1.json") {
		t.Errorf("exit %d, and it printed\n%s\nwant exit 2 naming the plant that did not fire", code, out)
	}
}

// TestTheSelfTestReadsEverySource blinds the comparison to one file at a time: the self-test
// must miss its plant there, and name the file, for every source and every file of the copy.
func TestTheSelfTestReadsEverySource(t *testing.T) {
	var files []string
	for _, r := range table {
		files = append(files, copyDir+"/"+r.file())
		for _, o := range r.outputs {
			files = append(files, o.path)
		}
	}
	if len(files) != 6 {
		t.Fatalf("the table names %q, want four sources and two files of the copy", files)
	}
	for _, blind := range files {
		code, out := check(repoRoot(t), func(want, got map[string][]byte) []difference {
			return slices.DeleteFunc(differences(want, got), func(d difference) bool { return d.path == blind })
		})
		if code != 2 || !strings.Contains(out, "the plant did not fire") || !strings.Contains(out, blind) {
			t.Errorf("blind to %s: exit %d, and it printed\n%s\nwant exit 2 naming the file", blind, code, out)
		}
	}
}

// TestTheSourcesKeepTheirBytes holds .gitattributes to marking -text every file the check
// compares byte for byte: the schemas, their copy and the generated sources. A checkout that
// converted a line ending in one would fail the check for it.
func TestTheSourcesKeepTheirBytes(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".gitattributes"))
	if err != nil {
		t.Fatal(err)
	}
	var marked []string // the patterns marked -text
	for _, line := range strings.Split(string(raw), "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 && !strings.HasPrefix(fields[0], "#") && slices.Contains(fields[1:], "-text") {
			marked = append(marked, fields[0])
		}
	}
	covered := func(path string) bool {
		for _, p := range marked {
			if p == path || (strings.HasSuffix(p, "/**") && strings.HasPrefix(path, strings.TrimSuffix(p, "**"))) {
				return true
			}
		}
		return false
	}
	var files []string
	for _, r := range table {
		files = append(files, protocolDir+"/"+r.file(), copyDir+"/"+r.file())
		for _, o := range r.outputs {
			files = append(files, o.path)
		}
	}
	if len(files) != 8 {
		t.Fatalf("the table gives %q, want two schemas, their two copies and four sources", files)
	}
	for _, f := range files {
		if !covered(f) {
			t.Errorf("%s is compared byte for byte, and .gitattributes does not mark it -text", f)
		}
	}
	if covered("server/cmd/protocolcheck/main.go") {
		t.Error("the control is marked -text, so the reading above proves nothing")
	}
}

// TestWriteRepairsTheSources holds -write to the check: what it writes, the check passes.
func TestWriteRepairsTheSources(t *testing.T) {
	root := scratchTree(t)
	for _, r := range table {
		for _, o := range r.outputs {
			if err := os.Remove(filepath.Join(root, o.path)); err != nil {
				t.Fatal(err)
			}
		}
	}
	var out bytes.Buffer
	if code := run([]string{"-write", root}, &out, differences); code != 0 {
		t.Fatalf("-write: exit %d\n%s", code, out.String())
	}
	if code, out := check(root, differences); code != 0 {
		t.Errorf("after -write the check is red: exit %d\n%s", code, out)
	}
}

// TestItCannotRun is the exit 2 a caller must be able to tell from a difference.
func TestItCannotRun(t *testing.T) {
	for name, args := range map[string][]string{
		"no root":        {},
		"two roots":      {".", "."},
		"a flag":         {"-check", "."},
		"no protocol/":   {t.TempDir()},
		"write, no root": {"-write"},
	} {
		var out bytes.Buffer
		if code := run(args, &out, differences); code != 2 || out.Len() == 0 {
			t.Errorf("%s: exit %d and %q, want 2 and a reason", name, code, out.String())
		}
	}
}
