package main

import (
	"strings"
	"testing"
)

func TestTheLoggedIdentityIsRead(t *testing.T) {
	id := strings.Repeat("0123456789abcdef", 4)
	other := strings.Repeat("fedcba9876543210", 4)
	line := func(identity string) string {
		return `time=2026-12-24T12:00:00.000Z level=INFO msg=starting addr=[::]:8080 vendor=anthropic voice=false hosts=[api.vendor.test] build_identity=` + identity + "\n"
	}
	before := "time=2026-12-24T12:00:00.000Z level=INFO msg=\"pack loaded\" version=1 pack_hash=" + other + " draft=true\n"
	after := "time=2026-12-24T12:00:01.000Z level=INFO msg=\"not ready\" reason=starting\ntime=2026-12-24T12:00:02.000Z level=INFO msg=ready\n"

	if got, err := loggedIdentity(before + line(id) + after); err != nil || got != id {
		t.Errorf("read %q, %v; want %s", got, err, id)
	}
	if err := sameIdentity(before+line(id)+after, id); err != nil {
		t.Errorf("one identity on both sides was refused: %v", err)
	}
	for _, c := range []struct{ name, log, want string }{
		{"none", before + line("none") + after, "build_identity=none: the image was built without the linker's flag"},
		{"two starting lines", line(id) + line(id), "2 starting lines"},
		{"no starting line", before + after, "0 starting lines"},
		{"an empty log", "", "0 starting lines"},
		{"no field", strings.Replace(line(id), " build_identity="+id, "", 1), "0 build_identity fields"},
		{"two fields", strings.Replace(line(id), "\n", " build_identity="+other+"\n", 1), "2 build_identity fields"},
		{"a short value", line(id[:63]), "not 64"},
		{"a value in capitals", line(strings.ToUpper(id)), "not 64"},
		{"an empty value", line(""), "not 64"},
	} {
		if got, err := loggedIdentity(c.log); err == nil || got != "" || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: read %q, %v; want an error holding %q", c.name, got, err, c.want)
		}
		if err := sameIdentity(c.log, id); err == nil || !strings.Contains(err.Error(), id) {
			t.Errorf("%s: %v; want an error that also names the tree's identity", c.name, err)
		}
	}
	if err := sameIdentity(line(other), id); err == nil || !strings.Contains(err.Error(), id) || !strings.Contains(err.Error(), other) {
		t.Errorf("a difference reads %v; want both values", err)
	}
}
