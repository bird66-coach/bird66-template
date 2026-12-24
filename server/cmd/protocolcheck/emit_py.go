package main

import (
	"fmt"
	"strings"
)

// emitPy writes a module of TypedDicts from the standard library alone, so it loads with
// no model beside it. NotRequired came in Python 3.11.
func emitPy(s *schema) []byte {
	imports := []string{"Final", "Literal"}
	for _, m := range s.messages {
		if hasOptional(m) {
			imports = append(imports, "NotRequired")
			break
		}
	}
	imports = append(imports, "TypedDict")

	var b strings.Builder
	b.WriteString(header("#", s) + "#\n")
	b.WriteString(comment("", "#", s.description))
	b.WriteString("#\n# Needs Python 3.11 or later.\n\n")
	fmt.Fprintf(&b, "from typing import %s\n\n", strings.Join(imports, ", "))
	fmt.Fprintf(&b, "MAJOR: Final = %d\n", s.row.major)
	for _, m := range s.messages {
		for _, f := range m.fields {
			name := strings.ToUpper(m.key + "_" + f.name)
			switch {
			case f.kind == kindAudio:
				fmt.Fprintf(&b, "\n# The sample rate of %s.%s, and the most bytes it may hold before it is encoded.\n", camel(m.key), f.name)
				fmt.Fprintf(&b, "%s_SAMPLE_RATE: Final = %d\n%s_MAX_BYTES: Final = %d\n", name, f.audio.rate, name, f.audio.maxBytes())
			case len(f.limits) > 0:
				fmt.Fprintf(&b, "\n# The limits of %s.%s.\n", camel(m.key), f.name)
				for _, l := range f.limits {
					fmt.Fprintf(&b, "%s_%s: Final = %d\n", name, strings.ToUpper(l.name), l.value)
				}
			}
		}
	}
	for _, m := range s.messages {
		for _, f := range m.fields {
			if f.kind == kindEnum {
				fmt.Fprintf(&b, "\n%s = Literal[\n", camel(m.key)+camel(f.name))
				for _, v := range f.enum {
					fmt.Fprintf(&b, "    \"%s\",\n", v)
				}
				b.WriteString("]\n")
			}
		}
	}
	for _, m := range s.messages {
		b.WriteString("\n\n" + comment("", "#", m.description))
		fmt.Fprintf(&b, "class %s(TypedDict):\n", camel(m.key))
		for _, f := range m.fields {
			b.WriteString(comment("    ", "#", f.description))
			t := pyType(m, f)
			if !f.required {
				t = "NotRequired[" + t + "]"
			}
			fmt.Fprintf(&b, "    %s: %s\n", f.name, t)
		}
	}
	b.WriteString("\n")
	for _, d := range s.directions {
		names := make([]string, len(d.messages))
		for i, key := range d.messages {
			names[i] = camel(key)
		}
		b.WriteString("\n" + comment("", "#", d.description))
		fmt.Fprintf(&b, "%s = %s\n", camel(d.key), strings.Join(names, " | "))
	}
	return []byte(b.String())
}

func hasOptional(m *message) bool {
	for _, f := range m.fields {
		if !f.required {
			return true
		}
	}
	return false
}

func pyType(m *message, f *field) string {
	switch f.kind {
	case kindType:
		return "Literal[\"" + m.typ + "\"]"
	case kindEnum:
		return camel(m.key) + camel(f.name)
	case kindInteger:
		return "int"
	case kindBoolean:
		return "bool"
	}
	return "str" // audio is the base64 text the frame holds
}
