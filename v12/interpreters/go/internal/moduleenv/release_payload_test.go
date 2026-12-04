package moduleenv

import (
	"errors"
	"strings"
	"testing"
)

// A release that cannot install its payload must report the cause, not a
// later "package able.kernel not found".
func TestReleasePayloadErrorSurfaces(t *testing.T) {
	saved := releasePayloadError
	t.Cleanup(func() { releasePayloadError = saved })
	cause := errors.New("mkdir /home/able/release: permission denied")
	releasePayloadError = func() error { return cause }

	if _, err := FinalizeSearchPaths(nil, false); !errors.Is(err, cause) {
		t.Fatalf("FinalizeSearchPaths error = %v, want %v", err, cause)
	}
	_, err := EntrySearchPaths(t.TempDir() + "/main.able")
	if !errors.Is(err, cause) || !strings.Contains(err.Error(), "permission denied") {
		t.Fatalf("EntrySearchPaths error = %v, want %v", err, cause)
	}
}
