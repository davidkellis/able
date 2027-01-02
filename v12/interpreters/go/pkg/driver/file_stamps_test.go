package driver

import (
	"crypto/sha256"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// What is remembered of a file holds only while the file is as it was.
func TestStampedFilesNoticeChanges(t *testing.T) {
	path := filepath.Join(t.TempDir(), "one.able")
	write := func(text string, age time.Duration) SourceFileSnapshot {
		t.Helper()
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		when := time.Now().Add(-age)
		if err := os.Chtimes(path, when, when); err != nil {
			t.Fatal(err)
		}
		return SourceFileSnapshot{Path: path, Bytes: int64(len(text)), SHA256: sha256.Sum256([]byte(text))}
	}
	declares := func(want string) {
		t.Helper()
		for range 2 {
			if got, err := declaredPackage(path); err != nil || len(got) != 1 || got[0] != want {
				t.Fatalf("declares %q, %v, want %q", got, err, want)
			}
		}
	}
	first := write("package aa\n", time.Hour)
	declares("aa")
	if !hasContent(path, first) || !hasContent(path, first) {
		t.Fatal("an unchanged file has changed")
	}
	// The same length at another time.
	second := write("package bb\n", time.Minute)
	if hasContent(path, first) {
		t.Fatal("a changed file is as it was")
	}
	declares("bb")
	if !hasContent(path, second) || hasContent(path, first) {
		t.Fatal("the content of the changed file is not known")
	}
	// A file written just now can change again at the same time.
	now := time.Now()
	for _, name := range []string{"cc", "dd"} {
		write("package "+name+"\n", 0)
		if err := os.Chtimes(path, now, now); err != nil {
			t.Fatal(err)
		}
		declares(name)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if hasContent(path, second) {
		t.Fatal("a removed file has content")
	}
}
