package interpreter

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// requireFixturesDir returns v12/fixtures/<kind> in this checkout and fails the
// test when it cannot be found, so fixture suites never pass by running nothing.
func requireFixturesDir(t testing.TB, kind string) string {
	t.Helper()
	dir, err := fixturesDirFrom(repositoryRoot(), kind)
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func fixturesDirFrom(root, kind string) (string, error) {
	if root == "" {
		return "", fmt.Errorf("repository root not found; cannot locate v12/fixtures/%s", kind)
	}
	dir := filepath.Join(root, "v12", "fixtures", kind)
	info, err := os.Stat(dir)
	if err != nil {
		return "", fmt.Errorf("fixtures directory: %w", err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("fixtures directory %s is not a directory", dir)
	}
	return dir, nil
}

// collectExecFixtures returns every exec fixture directory (one holding a
// manifest.json) under root, restricted to the configured batch. It fails the
// test when discovery finds nothing.
func collectExecFixtures(t *testing.T, root string) []string {
	t.Helper()
	dirs, err := discoverExecFixtures(root)
	if err != nil {
		t.Fatal(err)
	}
	return selectExecFixtureBatch(t, dirs)
}

func discoverExecFixtures(root string) ([]string, error) {
	if root == "" {
		return nil, fmt.Errorf("exec fixture root is empty")
	}
	var dirs []string
	var walk func(string) error
	walk = func(current string) error {
		entries, err := os.ReadDir(current)
		if err != nil {
			return fmt.Errorf("read exec fixtures: %w", err)
		}
		for _, entry := range entries {
			if entry.Type().IsRegular() && entry.Name() == "manifest.json" {
				dirs = append(dirs, current)
				break
			}
		}
		for _, entry := range entries {
			if entry.IsDir() {
				if err := walk(filepath.Join(current, entry.Name())); err != nil {
					return err
				}
			}
		}
		return nil
	}
	if err := walk(root); err != nil {
		return nil, err
	}
	if len(dirs) == 0 {
		return nil, fmt.Errorf("no exec fixtures (manifest.json) found under %s", root)
	}
	return dirs, nil
}

func TestFixtureDiscoveryFindsCheckoutFixtures(t *testing.T) {
	dirs, err := discoverExecFixtures(requireFixturesDir(t, "exec"))
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("discovered %d exec fixtures", len(dirs))
}

func TestFixtureDiscoveryFailsWithoutFixtures(t *testing.T) {
	empty := t.TempDir()
	if _, err := fixturesDirFrom("", "exec"); err == nil || !strings.Contains(err.Error(), "repository root not found") {
		t.Fatalf("missing root: err = %v", err)
	}
	if _, err := fixturesDirFrom(empty, "exec"); err == nil {
		t.Fatal("root without v12/fixtures/exec: expected an error")
	}
	fixtures := filepath.Join(empty, "v12", "fixtures", "exec")
	if err := os.MkdirAll(filepath.Join(fixtures, "not_a_fixture"), 0o755); err != nil {
		t.Fatal(err)
	}
	dir, err := fixturesDirFrom(empty, "exec")
	if err != nil {
		t.Fatalf("fixturesDirFrom: %v", err)
	}
	if _, err := discoverExecFixtures(dir); err == nil || !strings.Contains(err.Error(), "no exec fixtures") {
		t.Fatalf("empty fixture tree: err = %v", err)
	}
	if _, err := discoverExecFixtures(filepath.Join(empty, "missing")); err == nil {
		t.Fatal("missing fixture tree: expected an error")
	}
}
