package main

import (
	"bytes"
	"fmt"
	"path"
)

// The self-test. Before every check the command plants, in memory, the differences the
// check must see, and compares each with the clean rendering through the comparison the
// check itself uses. The plants are made after the rules have passed the schemas, so no
// rule stands in a plant's way, and against the clean rendering rather than the tree, so a
// tree that has already drifted cannot stand in for a plant that fired. What the self-test
// does not prove is the reading of the tree: TestADriftIsNamed holds that, in the test job.

// comparison is what decides whether two sets of files are the same. The self-test and the
// check are given one.
type comparison func(want, got map[string][]byte) []difference

// plant is a change to a parsed schema. It answers false when the schema has no place for it.
type plant struct {
	name  string
	apply func(*schema) bool
}

var plants = []plant{
	{"an added field", func(s *schema) bool {
		m := s.messages[0]
		m.fields = append(m.fields, &field{name: "planted", description: "Planted.", kind: kindString, required: true})
		return true
	}},
	{"a renamed type", func(s *schema) bool {
		s.messages[0].typ += "_planted"
		return true
	}},
	{"a dropped required", func(s *schema) bool {
		for _, m := range s.messages {
			for _, f := range m.fields {
				if f.kind != kindType && f.required {
					f.required = false
					return true
				}
			}
		}
		return false
	}},
	{"a changed sample rate", func(s *schema) bool {
		for _, m := range s.messages {
			for _, f := range m.fields {
				if f.kind == kindAudio {
					f.audio.rate *= 2
					return true
				}
			}
		}
		return false
	}},
	{"a changed limit", func(s *schema) bool {
		for _, m := range s.messages {
			for _, f := range m.fields {
				if len(f.limits) > 0 {
					f.limits[0].value++
					return true
				}
			}
		}
		return false
	}},
}

// selfTest returns an error naming the first plant the comparison did not see, in each
// source it should have changed and in the copy.
func selfTest(schemas []*schema, compare comparison) error {
	for _, s := range schemas {
		clean, err := renderAll([]*schema{s})
		if err != nil {
			return err
		}
		for _, p := range plants {
			changed, err := parse(s.row, s.raw) // a fresh copy, so no plant meets another
			if err != nil {
				return err
			}
			if !p.apply(changed) {
				return fmt.Errorf("%s has no place for the plant: %s", s.row.file(), p.name)
			}
			planted, err := renderAll([]*schema{changed})
			if err != nil {
				return err
			}
			seen := compare(clean, planted)
			for _, o := range s.row.outputs {
				if !names(seen, o.path) {
					return fmt.Errorf("the plant did not fire: %s in %s, read in %s", p.name, s.row.file(), o.path)
				}
			}
		}

		name := path.Join(copyDir, s.row.file())
		stale := bytes.Clone(s.raw)
		stale[len(stale)/2] ^= 1
		if !names(compare(map[string][]byte{name: s.raw}, map[string][]byte{name: stale}), name) {
			return fmt.Errorf("the plant did not fire: one changed byte in %s", name)
		}
	}
	return nil
}

func names(ds []difference, path string) bool {
	for _, d := range ds {
		if d.path == path {
			return true
		}
	}
	return false
}
