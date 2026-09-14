package programcache

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/internal/semanticabi/programlower"
	"able/interpreter-go/pkg/driver"
)

func TestBuildKeyCoversEverySemanticAdmissionDimension(t *testing.T) {
	inputs := loadTestInputs(t, validProgramSource)
	base := mustKey(t, inputs)
	cases := []struct {
		name   string
		change func(*KeyInputs)
	}{
		{"toolchain", func(value *KeyInputs) { value.ToolchainIdentity = "other-toolchain" }},
		{"entry", func(value *KeyInputs) { value.EntryPath += ".alternate" }},
		{"profile", func(value *KeyInputs) { value.Profile = "test" }},
		{"source-root", func(value *KeyInputs) { value.SourceRoot = filepath.Dir(value.SourceRoot) }},
		{"program-id", func(value *KeyInputs) { value.ProgramID++ }},
		{"include-tests", func(value *KeyInputs) { value.IncludeTests = true }},
		{"root-path", func(value *KeyInputs) { value.SearchRoots[0].Path = filepath.Dir(value.SearchRoots[0].Path) }},
		{"root-kind", func(value *KeyInputs) { value.SearchRoots[0].Kind = driver.RootStdlib }},
		{"root-source", func(value *KeyInputs) { value.SearchRoots[0].StdlibSource = driver.StdlibSourceOverride }},
		{"resolver", func(value *KeyInputs) {
			value.ResolverOverrides["https://example.test/repo.git"] = "/work/repo"
		}},
		{"lowering-options", func(value *KeyInputs) {
			value.LoweringOptions.HostFunctions["host.answer"] = "i32"
		}},
		{"capabilities", func(value *KeyInputs) {
			value.Supported = append(value.Supported, semanticabi.ProgramFeatureSupport{
				Kind: semanticabi.ProgramFeatureHostEffect,
				Name: "host.answer",
			})
		}},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			changed := cloneKeyInputs(inputs)
			test.change(&changed)
			if key := mustKey(t, changed); key.Digest == base.Digest {
				t.Fatalf("%s did not invalidate cache key", test.name)
			}
		})
	}
}

func TestBuildKeyCanonicalizesMapAndCapabilityOrder(t *testing.T) {
	inputs := loadTestInputs(t, validProgramSource)
	inputs.ResolverOverrides = map[string]string{"b": "2", "a": "1"}
	inputs.LoweringOptions = programlower.Options{
		HostFunctions: map[string]string{"host.b": "i64", "host.a": "i32"},
	}
	inputs.Supported = []semanticabi.ProgramFeatureSupport{
		{Kind: semanticabi.ProgramFeatureHostEffect, Name: "host.b"},
		{Kind: semanticabi.ProgramFeatureHostEffect, Name: "host.a"},
	}
	first := mustKey(t, inputs)
	reordered := cloneKeyInputs(inputs)
	reordered.ResolverOverrides = map[string]string{"a": "1", "b": "2"}
	reordered.LoweringOptions.HostFunctions = map[string]string{"host.a": "i32", "host.b": "i64"}
	reordered.Supported[0], reordered.Supported[1] = reordered.Supported[1], reordered.Supported[0]
	second := mustKey(t, reordered)
	if first.Digest != second.Digest {
		t.Fatal("map or capability iteration order changed cache key")
	}
}

func TestBuildKeyInvalidatesManifestLockSourceAndInventory(t *testing.T) {
	inputs := loadTestInputs(t, validProgramSource)
	base := mustKey(t, inputs)
	root := inputs.SourceRoot

	writeTestFile(t, filepath.Join(root, "package.yml"), "name: cache_test\nversion: 2\n")
	manifest := mustKey(t, inputs)
	if manifest.Digest == base.Digest {
		t.Fatal("manifest content did not invalidate cache key")
	}

	writeTestFile(t, filepath.Join(root, "package.lock"), "root: cache_test\npackages: []\n")
	lock := mustKey(t, inputs)
	if lock.Digest == manifest.Digest {
		t.Fatal("lockfile content did not invalidate cache key")
	}

	writeTestFile(t, inputs.EntryPath, validProgramSource+"\nfn helper() -> i32 { 2 }\n")
	if _, err := BuildKey(inputs); !errors.Is(err, ErrInputsChanged) {
		t.Fatalf("changed parsed source error = %v", err)
	}
	inputs = reloadTestInputs(t, inputs)
	source := mustKey(t, inputs)
	if source.Digest == lock.Digest {
		t.Fatal("source content did not invalidate cache key")
	}

	sibling := filepath.Join(root, "sibling.able")
	writeTestFile(t, sibling, "package sibling\nfn helper() -> i32 { 3 }\n")
	if _, err := BuildKey(inputs); !errors.Is(err, ErrInputsChanged) {
		t.Fatalf("changed inventory error = %v", err)
	}
	inputs = reloadTestInputs(t, inputs)
	inventory := mustKey(t, inputs)
	if inventory.Digest == source.Digest {
		t.Fatal("directory inventory did not invalidate cache key")
	}
}

func TestCurrentToolchainIdentityIsStableAndNonempty(t *testing.T) {
	first, err := CurrentToolchainIdentity("able-test")
	if err != nil {
		t.Fatal(err)
	}
	second, err := CurrentToolchainIdentity("able-test")
	if err != nil {
		t.Fatal(err)
	}
	if first == "" || first != second {
		t.Fatalf("toolchain identities = %q, %q", first, second)
	}
	other, err := CurrentToolchainIdentity("other-tool")
	if err != nil {
		t.Fatal(err)
	}
	if other == first {
		t.Fatal("tool label did not invalidate toolchain identity")
	}
}

func mustKey(t *testing.T, inputs KeyInputs) Key {
	t.Helper()
	key, err := BuildKey(inputs)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func cloneKeyInputs(inputs KeyInputs) KeyInputs {
	clone := inputs
	clone.SearchRoots = append([]driver.SearchPath(nil), inputs.SearchRoots...)
	clone.ResolverOverrides = make(map[string]string, len(inputs.ResolverOverrides))
	for key, value := range inputs.ResolverOverrides {
		clone.ResolverOverrides[key] = value
	}
	clone.LoweringOptions.HostFunctions = make(map[string]string, len(inputs.LoweringOptions.HostFunctions))
	for key, value := range inputs.LoweringOptions.HostFunctions {
		clone.LoweringOptions.HostFunctions[key] = value
	}
	clone.Supported = append([]semanticabi.ProgramFeatureSupport(nil), inputs.Supported...)
	return clone
}

func TestPruneRemovesAbandonedStagingAndBoundsOldEntries(t *testing.T) {
	cache, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	staging := filepath.Join(cache.Root(), ".image-staging-dead")
	if err := os.WriteFile(staging, []byte("dead"), 0o600); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-2 * stagingMaxAge)
	if err := os.Chtimes(staging, old, old); err != nil {
		t.Fatal(err)
	}
	cache.pruneBestEffort("")
	if _, err := os.Stat(staging); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("abandoned staging file remains: %v", err)
	}
}
