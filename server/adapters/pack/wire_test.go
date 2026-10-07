package pack

import (
	"strings"
	"testing"
)

// The token pass on its own. Several of its refusals are also made later, by the strict
// parse or by core's checks, so only a direct call shows that each fires here, before any
// signature is read.
func TestTheTokenPass(t *testing.T) {
	nested := func(n int) string { return strings.Repeat("[", n) + strings.Repeat("]", n) }
	for name, c := range map[string]struct {
		in     string
		refuse bool
	}{
		"a plain object":             {`{"a": [1, {"b": "c"}]}`, false},
		"nested to the bound":        {nested(maxDepth + 1), false},
		"nested beyond the bound":    {nested(maxDepth + 2), true},
		"not valid UTF-8":            {"{\"a\": \"\xe9\"}", true},
		"a repeated key":             {`{"a": 1, "a": 2}`, true},
		"a repeated key, nested":     {`{"a": {"b": 1, "b": 2}}`, true},
		"an upper-case key":          {`{"A": 1}`, true},
		"data after the value":       {`{"a": 1} {}`, true},
		"an unfinished object":       {`{"a": 1`, true},
		"no value at all":            {``, true},
		"a trailing newline is fine": {"{\"a\": 1}\n", false},
	} {
		err := tokenPass([]byte(c.in))
		if (err != nil) != c.refuse {
			t.Errorf("%s: tokenPass = %v, want refused=%v", name, err, c.refuse)
		}
	}
}
