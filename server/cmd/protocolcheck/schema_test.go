package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// repoRoot walks up to the directory holding ci/forbidden-dependencies.tsv, the anchor the
// other whole-tree tests use, so the tests behave the same wherever they run.
func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := filepath.Abs(".")
	if err != nil {
		t.Fatal(err)
	}
	for dir != "/" {
		if _, err := os.Stat(filepath.Join(dir, "ci", "forbidden-dependencies.tsv")); err == nil {
			return dir
		}
		dir = filepath.Dir(dir)
	}
	t.Fatal("repository root not found (looking for ci/forbidden-dependencies.tsv)")
	return ""
}

// realSchema is one of the tree's schemas, read by the command's own reader.
func realSchema(t *testing.T, name string) *schema {
	t.Helper()
	all, err := load(repoRoot(t), table)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range all {
		if s.row.name == name {
			return s
		}
	}
	t.Fatalf("no schema is named %s", name)
	return nil
}

// TestTheSessionMessages pins the nine message names of Story 5.1's AC 1, each in the
// direction that sends it, and the two that go both ways.
func TestTheSessionMessages(t *testing.T) {
	s := realSchema(t, "session")
	want := map[string][]string{
		"from_client":   {"session_auth", "hello", "speech_chunk", "closing"},
		"from_instance": {"starting", "ready", "transcript", "disclosure", "speech_chunk", "closing", "error"},
	}
	got := map[string][]string{}
	for _, m := range s.messages {
		got[m.from] = append(got[m.from], m.typ)
	}
	for direction, types := range want {
		for _, typ := range types {
			if !slices.Contains(got[direction], typ) {
				t.Errorf("%s holds no %s message; it holds %q", direction, typ, got[direction])
			}
		}
	}
}

// TestTheAudioFormats pins AD-5's formats: audio up is 16 kHz, audio down and a clone's
// sample 24 kHz. The reader has already held each to mono, 16-bit and little-endian.
func TestTheAudioFormats(t *testing.T) {
	for name, want := range map[string]map[string]audio{
		"session": {
			"speech_chunk_up.audio":   {rate: 16000, maxSeconds: 1},
			"speech_chunk_down.audio": {rate: 24000, maxSeconds: 1},
		},
		"voice": {
			"hello.reference_sample":  {rate: 24000, maxSeconds: 20},
			"speech_chunk_up.audio":   {rate: 16000, maxSeconds: 1},
			"speech_chunk_down.audio": {rate: 24000, maxSeconds: 1},
		},
	} {
		got := map[string]audio{}
		for _, m := range realSchema(t, name).messages {
			for _, f := range m.fields {
				if f.audio != nil {
					got[m.key+"."+f.name] = *f.audio
				}
			}
		}
		for at, format := range want {
			if got[at] != format {
				t.Errorf("%s %s is %+v, want %+v", name, at, got[at], format)
			}
		}
		if len(got) != len(want) {
			t.Errorf("%s holds the audio %v, want %d of them", name, got, len(want))
		}
	}
}

// TestTheVoiceSchemaCarriesNoIdentifier holds the voice schema to its closed list of
// property names (AD-7). The list is written here again, so widening it in the command
// alone is seen.
func TestTheVoiceSchemaCarriesNoIdentifier(t *testing.T) {
	want := []string{"type", "protocol", "reference_sample", "audio", "utterance", "text", "last", "code"}
	s := realSchema(t, "voice")
	for _, m := range s.messages {
		for _, f := range m.fields {
			if !slices.Contains(want, f.name) {
				t.Errorf("the voice schema's %s holds %s, which is not on the closed list", m.key, f.name)
			}
		}
	}
	for _, name := range []string{"member_id", "pseudonym", "session_id"} {
		planted := strings.Replace(string(s.raw), `"utterance": {`, `"`+name+`": {`, 1)
		planted = strings.Replace(planted, `"required": ["type", "utterance", "text"]`, `"required": ["type", "`+name+`", "text"]`, 1)
		if planted == string(s.raw) {
			t.Fatal("the plant changed nothing")
		}
		_, err := parse(s.row, []byte(planted))
		if err == nil || !strings.Contains(err.Error(), name+": the name is not on the closed list") {
			t.Errorf("planted %s: the reader answered %v, want a refusal by the closed list", name, err)
		}
	}
}

// smallRow and small are a schema of the tests' own that holds every feature the reader
// takes: a constant, each kind of field, an optional one, a type sent both ways.
var smallRow = row{name: "small", major: 3, directions: [2]string{"from_client", "from_instance"}}

const small = `{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "title": "Small",
  "description": "A small protocol.",
  "oneOf": [{ "$ref": "#/$defs/from_client" }, { "$ref": "#/$defs/from_instance" }],
  "$defs": {
    "from_client": { "description": "Sent by the client.", "oneOf": [{ "$ref": "#/$defs/open_up" }] },
    "from_instance": { "description": "Sent by the instance.", "oneOf": [{ "$ref": "#/$defs/open_down" }, { "$ref": "#/$defs/done" }] },
    "open_up": {
      "description": "Opens.",
      "type": "object",
      "properties": {
        "type": { "description": "Always open.", "const": "open" },
        "a_name": { "description": "A <name>.", "type": "string", "minLength": 1, "maxLength": 9 },
        "sound": {
          "description": "A sound.",
          "type": "string",
          "contentEncoding": "base64",
          "maxLength": 21336,
          "x-audio": { "sample_rate": 8000, "channels": 1, "bits": 16, "byte_order": "little", "max_seconds": 1 }
        }
      },
      "required": ["type", "sound"],
      "additionalProperties": false
    },
    "open_down": {
      "description": "Opened.",
      "type": "object",
      "properties": {
        "type": { "description": "Always open.", "const": "open" },
        "count": { "description": "How many.", "type": "integer", "minimum": 1 },
        "again": { "description": "Whether again.", "type": "boolean" }
      },
      "required": ["type", "count", "again"],
      "additionalProperties": false
    },
    "done": {
      "description": "Done.",
      "type": "object",
      "properties": {
        "type": { "description": "Always done.", "const": "done" },
        "why": { "description": "Why.", "type": "string", "enum": ["no_more", "stopped"] }
      },
      "required": ["type", "why"],
      "additionalProperties": false
    }
  }
}
`

// smallAudio is the small schema's x-audio, with the comma before it.
const smallAudio = `,
          "x-audio": { "sample_rate": 8000, "channels": 1, "bits": 16, "byte_order": "little", "max_seconds": 1 }`

// TestTheSubsetIsStrict plants one fault at a time in the small schema and wants the
// refusal that names its rule.
func TestTheSubsetIsStrict(t *testing.T) {
	if _, err := parse(smallRow, []byte(small)); err != nil {
		t.Fatalf("the small schema is refused before anything is planted: %v", err)
	}
	for _, c := range []struct{ name, old, new, want string }{
		{"a misspelt keyword", `"minLength": 1`, `"minlength": 1`, `the keyword "minlength" is not one`},
		{"a keyword of another kind of field", `"minimum": 1`, `"maxLength": 1`, `the keyword "maxLength" is not one`},
		{"an identifier", `"title": "Small"`, `"title": "Small", "$id": "small"`, `the keyword "$id" is not one`},
		{"another draft", `2020-12/schema`, `2019-09/schema`, `$schema is`},
		{"no title", `"title": "Small",`, ``, `the schema: no title`},
		{"no description at the top", `"description": "A small protocol.",`, ``, `the schema: no description`},
		{"a key written twice", `"title": "Small"`, `"title": "Small", "title": "Large"`, `written twice`},
		{"more after the end", "  }\n}\n", "  }\n}\n{}", `more after`},
		{"no constant type", `"type": { "description": "Always done.", "const": "done" },`, ``, `no constant type`},
		{"a type that is not constant", `"const": "done"`, `"type": "string"`, `no constant type`},
		{"a type that is not required", `["type", "why"]`, `["why"]`, `the type is not required`},
		{"an open message", "\"required\": [\"type\", \"why\"],\n      \"additionalProperties\": false", "\"required\": [\"type\", \"why\"],\n      \"additionalProperties\": true", `the message is not closed`},
		{"a message that says nothing of being closed", "\"required\": [\"type\", \"why\"],\n      \"additionalProperties\": false", `"required": ["type", "why"]`, `the message is not closed`},
		{"a message name", `"done": {`, `"Done": {`, `the name is not snake_case`},
		{"a property name", `"a_name"`, `"aName"`, `the name is not snake_case`},
		{"a type name", `"const": "done"`, `"const": "all-done"`, `is not snake_case`},
		{"an enum value", `"no_more"`, `"noMore"`, `is not snake_case`},
		{"a message with no description", `"description": "Done.",`, ``, `done: no description`},
		{"a property with no description", `"description": "Why.",`, ``, `done.why: no description`},
		{"a message in neither list", `, { "$ref": "#/$defs/done" }`, ``, `the message is in neither direction list`},
		{"a message in both lists", `[{ "$ref": "#/$defs/open_up" }]`, `[{ "$ref": "#/$defs/open_up" }, { "$ref": "#/$defs/done" }]`, `named twice in the direction lists`},
		{"a list naming nothing", `{ "$ref": "#/$defs/done" }`, `{ "$ref": "#/$defs/gone" }`, `which $defs does not hold`},
		{"two messages of one type", `"const": "done"`, `"const": "open"`, `two messages have the type open`},
		{"a direction left out at the top", `, { "$ref": "#/$defs/from_instance" }],`, `],`, `want the two direction lists`},
		{"a required name that is no property", `["type", "why"]`, `["type", "why", "when"]`, `which is not a property`},
		{"audio in stereo", `"channels": 1`, `"channels": 2`, `not mono 16-bit little-endian`},
		{"audio in 24 bits", `"bits": 16`, `"bits": 24`, `not mono 16-bit little-endian`},
		{"audio the other way round", `"byte_order": "little"`, `"byte_order": "big"`, `not mono 16-bit little-endian`},
		{"audio whose limit does not fit", `"maxLength": 21336`, `"maxLength": 21337`, `open_up.sound: maxLength is 21337`},
		{"base64 that is not described", smallAudio, ``, `base64 with no x-audio`},
		{"a rate that is not a whole number", `"sample_rate": 8000`, `"sample_rate": 8000.5`, `want a whole number`},
		{"a type this command does not read", `"type": "boolean"`, `"type": "number"`, `the type "number" is not one`},
		{"a message that is no object", "\"description\": \"Done.\",\n      \"type\": \"object\"", "\"description\": \"Done.\",\n      \"type\": \"string\"", `the message's type is "string"`},
		{"another encoding", `"contentEncoding": "base64"`, `"contentEncoding": "base32"`, `contentEncoding is "base32"`},
		{"a rate of nothing", `"sample_rate": 8000`, `"sample_rate": 0`, `must be at least 1`},
		{"an enum of nothing", `["no_more", "stopped"]`, `[]`, `no list at enum`},
		{"an enum value twice", `["no_more", "stopped"]`, `["stopped", "stopped"]`, `none of them twice`},
		{"a reference elsewhere", `"#/$defs/done"`, `"done"`, `$ref is "done"`},
		{"a direction list that is missing", `"from_client": { "description": "Sent by the client.", "oneOf": [{ "$ref": "#/$defs/open_up" }] },`, ``, `the direction list is missing`},
		{"a digit after an underscore", `"no_more"`, `"no_1"`, `is not snake_case`},
		{"null", `"minimum": 1`, `"minimum": null`, `null has no meaning`},
		{"an optional boolean", `["type", "count", "again"]`, `["type", "count"]`, `open_down.again: an optional boolean or integer`},
		{"an optional integer", `["type", "count", "again"]`, `["type", "again"]`, `open_down.count: an optional boolean or integer`},
		{"a length below nothing", `"minLength": 1`, `"minLength": -1`, `open_up.a_name: minLength is -1, want 0 or more`},
		{"a shortest longer than the longest", `"minLength": 1`, `"minLength": 10`, `open_up.a_name: minLength 10 is more than maxLength 9`},
		{"a limit that is not a whole number", `"maxLength": 9`, `"maxLength": 9.5`, `want a whole number`},
		{"a property named by a Python keyword", `"a_name"`, `"from"`, `open_up.from: the name is a Python keyword`},
	} {
		if n := strings.Count(small, c.old); n == 0 {
			t.Errorf("%s: the small schema does not hold %q, so nothing was planted", c.name, c.old)
			continue
		}
		planted := strings.Replace(small, c.old, c.new, 1)
		_, err := parse(smallRow, []byte(planted))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: the reader answered %v, want a refusal holding %q", c.name, err, c.want)
		}
	}

	t.Run("an empty file", func(t *testing.T) {
		for name, raw := range map[string][]byte{"nothing": nil, "only space": []byte(" \n")} {
			_, err := parse(smallRow, raw)
			if err == nil || !strings.Contains(err.Error(), "the file is empty") {
				t.Errorf("%s: the reader answered %v, want a refusal saying the file is empty", name, err)
			}
		}
	})

	t.Run("two types the sources would name alike", func(t *testing.T) {
		_, err := parse(smallRow, []byte(strings.ReplaceAll(small, "open_down", "done_why")))
		if err == nil || !strings.Contains(err.Error(), "the sources would name it DoneWhy") {
			t.Errorf("the reader answered %v, want a refusal naming DoneWhy", err)
		}
	})

	t.Run("a file the table does not name", func(t *testing.T) {
		root := t.TempDir()
		if err := os.Mkdir(filepath.Join(root, "protocol"), 0o755); err != nil {
			t.Fatal(err)
		}
		for name, body := range map[string]string{"small.v3.json": small, "small.v4.json": small} {
			if err := os.WriteFile(filepath.Join(root, "protocol", name), []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		_, err := load(root, []row{smallRow})
		if err == nil || !strings.Contains(err.Error(), "small.v4.json: the command's table does not name this file") {
			t.Errorf("the reader answered %v, want a refusal naming small.v4.json", err)
		}
	})
}
