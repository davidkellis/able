package main

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func TestUnknownCommand(t *testing.T) {
	dir := t.TempDir()
	enterWorkingDir(t, dir)
	for word, want := range map[string]string{
		"tset":    "able: unknown command \"tset\", did you mean `able test`?",
		"buidl":   "able: unknown command \"buidl\", did you mean `able build`?",
		"RUN":     "able: unknown command \"RUN\", did you mean `able run`?",
		"install": "able: unknown command \"install\"; able --help lists the commands",
	} {
		code, stdout, stderr := captureCLI(t, []string{word, "x"})
		if code != 1 || stdout != "" || strings.TrimSpace(stderr) != want {
			t.Errorf("%s: exit %d, %q, want %q", word, code, stderr, want)
		}
	}
	code, _, stderr := captureCLI(t, []string{"missing.able"})
	if code != 1 || strings.Contains(stderr, "unknown command") {
		t.Errorf("missing.able: exit %d, %q", code, stderr)
	}
	writeFile(t, filepath.Join(dir, "package.yml"), "name: app\ntargets:\n  tset: main.able\n")
	writeFile(t, filepath.Join(dir, "main.able"), "fn main() { }\n")
	if unknownCommand("tset") {
		t.Error("a target of the project was taken for a command")
	}
	if !unknownCommand("tets") {
		t.Error("tets names nothing in the project")
	}
}

func TestStdlibVersionNotInstalled(t *testing.T) {
	fetch := errors.New("no tag satisfies version 9.9.9")
	for _, test := range []struct {
		installed []string
		want      string
	}{
		{nil, "no stdlib is installed, and fetching version 9.9.9 failed: no tag satisfies version 9.9.9"},
		{[]string{"0.1.0", "0.2.0"}, "stdlib 9.9.9, which the project asks for, is not installed (installed: 0.1.0, 0.2.0), and fetching it failed: no tag satisfies version 9.9.9"},
	} {
		if got := stdlibNotFound("9.9.9", test.installed, fetch).Error(); got != test.want {
			t.Errorf("got %q, want %q", got, test.want)
		}
	}
}
