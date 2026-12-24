package main

import (
	"fmt"
	"strings"
)

// emitTS writes a module of types: the major, the limits and the audio figures, a union per
// enum, a type per message and a union per direction. Audio is the base64 text the frame
// holds.
func emitTS(s *schema) []byte {
	var b strings.Builder
	b.WriteString(header("//", s) + "\n")
	b.WriteString(comment("", "//", s.description) + "\n")
	fmt.Fprintf(&b, "export const MAJOR = %d;\n", s.row.major)
	for _, m := range s.messages {
		for _, f := range m.fields {
			name := strings.ToUpper(m.key + "_" + f.name)
			switch {
			case f.kind == kindAudio:
				fmt.Fprintf(&b, "\n// The sample rate of %s.%s, and the most bytes it may hold before it is encoded.\n", camel(m.key), f.name)
				fmt.Fprintf(&b, "export const %s_SAMPLE_RATE = %d;\nexport const %s_MAX_BYTES = %d;\n", name, f.audio.rate, name, f.audio.maxBytes())
			case len(f.limits) > 0:
				fmt.Fprintf(&b, "\n// The limits of %s.%s.\n", camel(m.key), f.name)
				for _, l := range f.limits {
					fmt.Fprintf(&b, "export const %s_%s = %d;\n", name, strings.ToUpper(l.name), l.value)
				}
			}
		}
	}
	for _, m := range s.messages {
		for _, f := range m.fields {
			if f.kind == kindEnum {
				quoted := make([]string, len(f.enum))
				for i, v := range f.enum {
					quoted[i] = "'" + v + "'"
				}
				b.WriteString("\n" + tsUnion(camel(m.key)+camel(f.name), quoted))
			}
		}
	}
	for _, m := range s.messages {
		b.WriteString("\n" + comment("", "//", m.description))
		fmt.Fprintf(&b, "export type %s = {\n", camel(m.key))
		for _, f := range m.fields {
			b.WriteString(comment("  ", "//", f.description))
			optional := ""
			if !f.required {
				optional = "?"
			}
			fmt.Fprintf(&b, "  %s%s: %s;\n", f.name, optional, tsType(m, f))
		}
		b.WriteString("};\n")
	}
	for _, d := range s.directions {
		names := make([]string, len(d.messages))
		for i, key := range d.messages {
			names[i] = camel(key)
		}
		b.WriteString("\n" + comment("", "//", d.description) + tsUnion(camel(d.key), names))
	}
	return []byte(b.String())
}

func tsUnion(name string, of []string) string {
	return "export type " + name + " =\n  | " + strings.Join(of, "\n  | ") + ";\n"
}

func tsType(m *message, f *field) string {
	switch f.kind {
	case kindType:
		return "'" + m.typ + "'"
	case kindEnum:
		return camel(m.key) + camel(f.name)
	case kindInteger:
		return "number"
	case kindBoolean:
		return "boolean"
	}
	return "string"
}
