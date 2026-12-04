package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// A built program finds its dynamic compiler even after the able that built
// it moves, but never uses an able from a different release.
func TestReleaseCompilerDiscovery(t *testing.T) {
	dir := t.TempDir()
	recorded := filepath.Join(dir, "recorded", "able")
	bin := filepath.Join(dir, "bin")
	other := filepath.Join(dir, "other")
	for path, identity := range map[string]string{recorded: "release-a", filepath.Join(bin, "able"): "release-a", filepath.Join(other, "able"): "release-b"} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		script := "#!/bin/sh\n[ \"$1\" = __release-id ] && echo " + identity + "\n"
		if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	discover := func(path, preset string) string {
		script := "java=/bin/java\n" + releaseCompilerScript(recorded, "release-a") +
			`printf '%s|%s|%s' "$ABLEGRAAL" "$ABLEGRAAL_MODE" "$ABLEGRAAL_UNAVAILABLE"`
		cmd := exec.Command("/bin/sh", "-c", script)
		cmd.Env = []string{"PATH=" + path + ":/usr/bin:/bin"}
		if preset != "" {
			cmd.Env = append(cmd.Env, "ABLEGRAAL="+preset)
		}
		out, err := cmd.Output()
		if err != nil {
			t.Fatal(err)
		}
		return string(out)
	}

	if got := discover(other, ""); got != recorded+"|able|" {
		t.Fatalf("recorded compiler: %q", got)
	}
	if got := discover(bin, "/custom/ablegraal"); got != "/custom/ablegraal||" {
		t.Fatalf("explicit ABLEGRAAL: %q", got)
	}
	if err := os.Remove(recorded); err != nil {
		t.Fatal(err)
	}
	if got := discover(bin+":"+other, ""); got != filepath.Join(bin, "able")+"|able|" {
		t.Fatalf("able on PATH: %q", got)
	}
	got := discover(other, "")
	if !strings.HasPrefix(got, "||no Able compiler") || !strings.Contains(got, recorded) {
		t.Fatalf("different release on PATH: %q", got)
	}
}
