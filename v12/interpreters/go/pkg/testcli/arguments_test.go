package testcli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSharedTestArguments(t *testing.T) {
	c, e := ParseArguments([]string{"--path", "x", "--exclude-path", "y", "--name", "hello 💡", "--exclude-name", "bad", "--tag", "fast", "--exclude-tag", "slow", "--format", "tap", "--repeat", "3", "--parallel", "2", "--shuffle", "42", "--fail-fast", "--compiled", "--dry-run", "target"})
	if e != nil || c.ReporterFormat != ReporterTap || c.Run.Repeat != 3 || c.Run.Parallelism != 2 || c.Run.ShuffleSeed == nil || *c.Run.ShuffleSeed != 42 || !c.Run.FailFast || !c.ListOnly || !c.DryRun || !c.Compiled || c.Filters.IncludeNames[0] != "hello 💡" || c.Filters.ExcludeTags[0] != "slow" || c.Targets[0] != "target" {
		t.Fatalf("%+v %v", c, e)
	}
	for _, args := range [][]string{{"--repeat", "0"}, {"--parallel", "0"}, {"--format", "bad"}, {"--name"}, {"--unknown"}} {
		if _, err := ParseArguments(args); err == nil {
			t.Fatalf("accepted %v", args)
		}
	}
}
func TestSharedTestDiscovery(t *testing.T) {
	root := t.TempDir()
	files := []string{"a.test.able", "sub/b.spec.able", "main.able", "quarantine/no.test.able", "node_modules/no.test.able", ".git/no.test.able", "own/package.yml", "own/no.test.able"}
	for _, name := range files {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(""), 0600); err != nil {
			t.Fatal(err)
		}
	}
	targets, err := ResolveTargets([]string{root, filepath.Join(root, "a.test.able"), filepath.Join(root, "main.able")})
	if err != nil {
		t.Fatal(err)
	}
	got, projects, err := CollectFiles(targets)
	if err != nil || len(projects) != 1 || filepath.Base(projects[0]) != "own" || len(got) != 2 || filepath.Base(got[0]) != "a.test.able" || filepath.Base(got[1]) != "b.spec.able" {
		t.Fatalf("%v %v", got, err)
	}
}
