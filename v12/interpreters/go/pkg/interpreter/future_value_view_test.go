package interpreter

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestFutureExpectedValueViewsWithSerialExecutor(t *testing.T) {
	for _, name := range []string{"12_17_future_expected_value_views", "12_18_future_implicit_failures"} {
		t.Run(name, func(t *testing.T) {
			original := filepath.Join(repositoryRoot(), "v12", "fixtures", "exec", name)
			root := t.TempDir()
			body, err := os.ReadFile(filepath.Join(original, "main.able"))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, "main.able"), body, 0600); err != nil {
				t.Fatal(err)
			}
			body, err = os.ReadFile(filepath.Join(original, "manifest.json"))
			if err != nil {
				t.Fatal(err)
			}
			var manifest map[string]any
			if err := json.Unmarshal(body, &manifest); err != nil {
				t.Fatal(err)
			}
			manifest["executor"] = "serial"
			body, err = json.Marshal(manifest)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, "manifest.json"), body, 0600); err != nil {
				t.Fatal(err)
			}
			runExecFixture(t, root, resolveTestExecMode(t))
		})
	}
}
