package driver

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func discoveredNames(t *testing.T, root string) []string {
	t.Helper()
	packages, err := DiscoverPackages([]SearchPath{{Path: root, Kind: RootUser}}, true)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, found := range packages {
		names = append(names, found.Name)
	}
	return names
}

func TestSourceDirectoryIsTheRootOfPackageNames(t *testing.T) {
	root := t.TempDir()
	writeSources(t, root, map[string]string{
		"package.yml":             "name: inventory\n",
		"src/main.able":           "",
		"src/store/store.able":    "",
		"src/store/report.able":   "package report\n",
		"src/store/src/deep.able": "",
		"tests/store.test.able":   "",
	})
	want := []string{"inventory", "inventory.store", "inventory.store.report", "inventory.store.src", "inventory.tests"}
	if got := discoveredNames(t, root); !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if got := discoveredNames(t, filepath.Join(root, "src")); !slices.Equal(got, want[:4]) {
		t.Fatalf("from src: got %v, want %v", got, want[:4])
	}
	name, err := SourcePackage(filepath.Join(root, "src", "store", "report.able"))
	if err != nil || name != "inventory.store.report" {
		t.Fatalf("SourcePackage: %q %v", name, err)
	}
}

func TestSourceDirectoryNeedsTheManifestBesideIt(t *testing.T) {
	root := t.TempDir()
	writeSources(t, root, map[string]string{
		"package.yml":           "name: inventory\n",
		"tools/src/import.able": "",
		"src-old/store.able":    "",
	})
	want := []string{"inventory.src_old", "inventory.tools.src"}
	if got := discoveredNames(t, root); !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestPackageInsideAndOutsideTheSourceDirectory(t *testing.T) {
	for name, files := range map[string]map[string]string{
		"inventory.store": {"store/a.able": "", "src/store/b.able": ""},
		"inventory":       {"main.able": "", "src/b.able": ""},
		"inventory.cli":   {"a.able": "package cli\n", "src/cli/b.able": ""},
	} {
		root := t.TempDir()
		files["package.yml"] = "name: inventory\n"
		writeSources(t, root, files)
		_, err := DiscoverPackages([]SearchPath{{Path: root, Kind: RootUser}}, true)
		if err == nil || !strings.Contains(err.Error(), "package "+name+" has files inside and outside of src/") {
			t.Errorf("%s: %v", name, err)
		}
	}
}
