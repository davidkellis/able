package graal

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// A version of a package that nothing uses any more is garbage: its classes
// are unloaded and its memory is free again, whatever its code was used for.
func TestReplacedVersionsAreCollected(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	jar := compileTestProfile(t, filepath.Join("testdata", "loaded_code_memory", "main.able"), false)
	got := strings.TrimSpace(runJarWithTimeout(t, graalJava(t), jar, 4*time.Minute))
	lines := strings.Split(got, "\n")
	for _, line := range lines {
		if !regexp.MustCompile(`^[a-z ]+: collected$`).MatchString(line) {
			t.Errorf("%s", line)
		}
	}
	if want := 15; len(lines) != want {
		t.Errorf("%d cases, want %d:\n%s", len(lines), want, got)
	}
}
