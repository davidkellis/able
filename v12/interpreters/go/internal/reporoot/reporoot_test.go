package reporoot

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFromAcceptsGitDirectory(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	start := filepath.Join(root, "v12", "interpreters", "go")
	if err := os.MkdirAll(start, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := From(start); got != root {
		t.Fatalf("From(%q) = %q, want %q", start, got, root)
	}
}

func TestFromAcceptsGitFileInWorktree(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, ".git"), []byte("gitdir: /elsewhere/.git/worktrees/x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	start := filepath.Join(root, "v12", "interpreters", "go", "pkg", "interpreter")
	if err := os.MkdirAll(start, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := From(start); got != root {
		t.Fatalf("From(%q) = %q, want %q", start, got, root)
	}
}

func TestFromReturnsEmptyWithoutMarker(t *testing.T) {
	// TempDir may sit under a checkout on some machines; only assert when it
	// does not.
	start := t.TempDir()
	if got := From(start); got != "" {
		if _, err := os.Stat(filepath.Join(got, ".git")); err != nil {
			t.Fatalf("From(%q) = %q without a .git entry", start, got)
		}
	}
}

func TestPathFindsThisCheckout(t *testing.T) {
	root := Path()
	if root == "" {
		t.Fatal("repository root not found")
	}
	if _, err := os.Stat(filepath.Join(root, "v12", "fixtures", "exec")); err != nil {
		t.Fatalf("root %q has no v12/fixtures/exec: %v", root, err)
	}
}
