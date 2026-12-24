// Command protocolcheck holds the sources that speak the session and voice protocols to
// the JSON Schemas in protocol/ (AD-5, AD-7).
//
//	protocolcheck ROOT          compare the generated sources and the embedded copy
//	protocolcheck -write ROOT   write the generated sources
//
// The Go, TypeScript and Python sources are written from the schemas by this command, and
// the check renders them again in memory and compares every byte, so a schema changed
// alone and a source edited by hand both fail. It compares the copy the instance embeds
// with protocol/ too. Before it reports, it plants each difference it must catch.
//
// It exits 0 when all agree and the self-test fired, 1 with one line per difference, and 2
// when it could not run, a schema is refused or a plant did not fire. It reads no
// environment variable and no network.
package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
)

// copyDir is where ci/copy-protocol.sh puts the copy the instance embeds.
const copyDir = "server/transport/protocol/schemas"

func main() { os.Exit(run(os.Args[1:], os.Stdout, differences)) }

func run(args []string, out io.Writer, compare comparison) int {
	write := len(args) > 0 && args[0] == "-write"
	if write {
		args = args[1:]
	}
	if len(args) != 1 || args[0] == "" || args[0][0] == '-' {
		fmt.Fprintln(out, "usage: protocolcheck [-write] ROOT")
		return 2
	}
	root := args[0]
	schemas, err := load(root, table)
	if err != nil {
		fmt.Fprintf(out, "protocolcheck: %v\n", err)
		return 2
	}
	sources, err := renderAll(schemas)
	if err != nil {
		fmt.Fprintf(out, "protocolcheck: %v\n", err)
		return 2
	}
	if write {
		return writeAll(root, sources, out)
	}

	if err := selfTest(schemas, compare); err != nil {
		fmt.Fprintf(out, "protocolcheck: self-test failed: %v\n", err)
		return 2
	}

	inTree, err := readSources(root, sources)
	if err != nil {
		fmt.Fprintf(out, "protocolcheck: %v\n", err)
		return 2
	}
	embedded, err := readCopy(root)
	if err != nil {
		fmt.Fprintf(out, "protocolcheck: %v\n", err)
		return 2
	}
	original := map[string][]byte{}
	messages := 0
	for _, s := range schemas {
		original[path.Join(copyDir, s.row.file())] = s.raw
		messages += len(s.messages)
	}

	found := 0
	for _, d := range compare(sources, inTree) {
		found++
		fmt.Fprintf(out, "%s %s: run protocolcheck -write .. from server/\n", d.path, d.what)
	}
	for _, d := range compare(original, embedded) {
		found++
		fmt.Fprintf(out, "%s %s: run ci/copy-protocol.sh\n", d.path, d.what)
	}
	if found > 0 {
		fmt.Fprintf(out, "protocolcheck: %d differences\n", found)
		return 1
	}
	fmt.Fprintf(out, "protocolcheck: %d schemas, %d messages, %d sources and the embedded copy agree; self-test passed\n", len(schemas), messages, len(sources))
	return 0
}

// difference is one file that is not what the schemas make it.
type difference struct {
	path, what string
}

// differences compares two sets of files byte for byte, in the order of their paths.
func differences(want, got map[string][]byte) []difference {
	var out []difference
	for _, name := range slices.Sorted(maps.Keys(want)) {
		have, ok := got[name]
		switch {
		case !ok:
			out = append(out, difference{name, "is missing"})
		case !bytes.Equal(want[name], have):
			out = append(out, difference{name, "is not what the schema makes it"})
		}
	}
	for _, name := range slices.Sorted(maps.Keys(got)) {
		if _, ok := want[name]; !ok {
			out = append(out, difference{name, "should not be there"})
		}
	}
	return out
}

// renderAll is every source of the schemas, by path under the root.
func renderAll(schemas []*schema) (map[string][]byte, error) {
	out := map[string][]byte{}
	for _, s := range schemas {
		for _, o := range s.row.outputs {
			b, err := render(s, o)
			if err != nil {
				return nil, err
			}
			out[o.path] = b
		}
	}
	return out, nil
}

func writeAll(root string, sources map[string][]byte, out io.Writer) int {
	for _, name := range slices.Sorted(maps.Keys(sources)) {
		file := filepath.Join(root, filepath.FromSlash(name))
		err := os.MkdirAll(filepath.Dir(file), 0o755)
		if err == nil {
			err = os.WriteFile(file, sources[name], 0o644)
		}
		if err != nil {
			fmt.Fprintf(out, "protocolcheck: %v\n", err)
			return 2
		}
		fmt.Fprintf(out, "protocolcheck: wrote %s\n", name)
	}
	fmt.Fprintln(out, "protocolcheck: now run ci/copy-protocol.sh")
	return 0
}

// readSources reads the files of want that the tree holds. One that is missing is left
// out, and the comparison says so.
func readSources(root string, want map[string][]byte) (map[string][]byte, error) {
	out := map[string][]byte{}
	for name := range want {
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		out[name] = b
	}
	return out, nil
}

// readCopy reads every file under the copy's directory, dot-files included. A directory
// that is not there holds none.
func readCopy(root string) (map[string][]byte, error) {
	out := map[string][]byte{}
	dir := filepath.Join(root, filepath.FromSlash(copyDir))
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if p == dir && errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			return err
		}
		if d.IsDir() {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		out[filepath.ToSlash(rel)] = b
		return nil
	})
	return out, err
}
