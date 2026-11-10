package driver

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDiscoverPackagesUsesLoaderPackageNamesAndSkipsTests(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "src", "core"), 0o755); err != nil {
		t.Fatalf("mkdir source: %v", err)
	}
	writeFile(t, filepath.Join(root, "package.yml"), "name: able\n")
	writeFile(t, filepath.Join(root, "src", "core", "value.able"), "package value\n")
	writeFile(t, filepath.Join(root, "src", "core", "value.test.able"), "package value_test\n")

	packages, err := DiscoverPackages([]SearchPath{{
		Path: filepath.Join(root, "src"),
		Kind: RootStdlib,
	}}, false)
	if err != nil {
		t.Fatalf("DiscoverPackages: %v", err)
	}
	if len(packages) != 1 {
		t.Fatalf("package count = %d, want 1 (%#v)", len(packages), packages)
	}
	if packages[0].Name != "able.core.value" {
		t.Fatalf("package name = %q, want able.core.value", packages[0].Name)
	}
	if len(packages[0].Files) != 1 || filepath.Base(packages[0].Files[0]) != "value.able" {
		t.Fatalf("unexpected package files %#v", packages[0].Files)
	}
}

func TestDiscoverPackagesDeduplicatesManifestRoots(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "src"), 0755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, "package.yml"), "name: sample\n")
	writeFile(t, filepath.Join(root, "src", "value.able"), "package value\n")
	got, err := DiscoverPackages([]SearchPath{{Path: root, Kind: RootUser}, {Path: filepath.Join(root, "src"), Kind: RootUser}, {Path: root, Kind: RootUser}}, true)
	if err != nil || len(got) != 1 || got[0].Name != "sample.src.value" {
		t.Fatalf("%+v %v", got, err)
	}
}
func TestDiscoverPackagesRetainsRealRootCollisions(t *testing.T) {
	var paths []SearchPath
	for i := 0; i < 2; i++ {
		root := t.TempDir()
		writeFile(t, filepath.Join(root, "package.yml"), "name: sample\n")
		writeFile(t, filepath.Join(root, "value.able"), "package value\n")
		paths = append(paths, SearchPath{Path: root, Kind: RootUser})
	}
	if _, err := DiscoverPackages(paths, true); err == nil {
		t.Fatal("different roots with the same package were merged")
	}
}
