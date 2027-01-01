package driver

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func loadProject(t *testing.T, files map[string]string) (string, error) {
	t.Helper()
	dir := t.TempDir()
	for name, text := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	loader, err := NewLoader(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer loader.Close()
	_, err = loader.LoadWithOptions(filepath.Join(dir, "main.able"), LoadOptions{KernelProvided: true})
	return dir, err
}

// Loader errors name the file and position of the statement at fault.
func TestLoaderErrorPositions(t *testing.T) {
	for name, test := range map[string]struct {
		files map[string]string
		want  string
	}{
		"unknown package": {map[string]string{
			"package.yml": "name: app\n", "main.able": "x := 1\nimport app.missing\n",
		}, "DIR/main.able:2:1 package app imports unknown package app.missing"},
		"unknown exported package": {map[string]string{
			"package.yml": "name: app\n", "main.able": "export * from app.missing\n",
		}, "DIR/main.able:1:1 package app imports unknown package app.missing"},
		"cycle": {map[string]string{
			"package.yml": "name: app\n", "main.able": "import app.a\n",
			"a/a.able": "import app.b\n", "b/b.able": "fn f() -> void {\n  import app.a\n}\n",
		}, "DIR/b/b.able:2:3 import cycle: app.a -> app.b -> app.a"},
		"qualified declaration": {map[string]string{
			"package.yml": "name: app\n", "main.able": "## header\npackage util.math\n",
		}, "DIR/main.able:2:9 a package declaration names one segment, not 'util.math'"},
		"directory": {map[string]string{
			"package.yml": "name: app\n", "main.able": "x := 1\n", "2d/a.able": "y := 1\n",
		}, `directory DIR/2d: "2d" cannot name a package`},
		"reserved directory": {map[string]string{
			"package.yml": "name: app\n", "main.able": "x := 1\n", "lib/if/a.able": "y := 1\n",
		}, `directory DIR/lib/if: "if" is a reserved word`},
		"manifest name": {map[string]string{
			"package.yml": "## app\nname: bad name!\n", "main.able": "x := 1\n",
		}, `DIR/package.yml:2 name: "bad name!" cannot name a package`},
		"dotted manifest name": {map[string]string{
			"package.yml": "name: shop.tools\n", "main.able": "x := 1\n",
		}, `DIR/package.yml:1 name: "shop.tools" has a dot: a project name is one plain name of letters, digits, '_' and '-', such as shop_tools`},
	} {
		t.Run(name, func(t *testing.T) {
			dir, err := loadProject(t, test.files)
			want := strings.ReplaceAll(test.want, "DIR", dir)
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("got %v, want %s", err, want)
			}
		})
	}
}

func TestLoaderAcceptsNames(t *testing.T) {
	for name, files := range map[string]map[string]string{
		"hyphens":             {"package.yml": "name: my-app # comment\n", "main.able": "import my_app.my_utils\n", "my-utils/a.able": "y := 1\n"},
		"hidden and nested":   {"package.yml": "name: app\n", "main.able": "x := 1\n", ".cache/2d/a.able": "y := 1\n", "sub/package.yml": "name: sub\n", "sub/2d/a.able": "y := 1\n"},
		"no manifest":         {"main.able": "x := 1\n", "2026-notes/a.able": "y := 1\n"},
		"dynamic import back": {"package.yml": "name: app\n", "main.able": "import app.a\n", "a/a.able": "fn f() -> void { dynimport app.b }\n", "b/b.able": "import app.a\n"},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := loadProject(t, files); err != nil {
				t.Fatal(err)
			}
		})
	}
}
