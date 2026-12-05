package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/internal/semanticabi/programlower"
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
)

func TestCacheRecordIsDeterministicAndRoundTrips(t *testing.T) {
	module := ast.NewModule(
		[]ast.Statement{
			ast.Fn(
				"main", nil, []ast.Statement{ast.Int(1)}, ast.Ty("i32"),
				nil, nil, false, false,
			),
		},
		nil,
		ast.Pkg([]interface{}{"cache"}, false),
	)
	program, _, err := programlower.LowerModule(
		module, "cache.able", 1, programlower.Options{},
	)
	if err != nil {
		t.Fatal(err)
	}
	first, err := encodeCacheRecord(program)
	if err != nil {
		t.Fatal(err)
	}
	second, err := encodeCacheRecord(program)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("identical program produced different cache records")
	}
	decoded, err := decodeCacheRecord(first)
	if err != nil {
		t.Fatal(err)
	}
	before, err := semanticabi.EncodeProgram(program)
	if err != nil {
		t.Fatal(err)
	}
	after, err := semanticabi.EncodeProgram(decoded)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("cache record round trip changed the canonical program image")
	}
}

func TestSourceClosureIdentityInvalidatesRelevantInputs(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "main.able")
	writeFile(t, source, "fn main() i32 { 1 }\n")
	loaded := &driver.Program{Modules: []*driver.Module{{
		Files: []string{source},
	}}}

	initial, initialFiles, _, err := sourceClosureIdentity(loaded, []string{root})
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, source, "fn main() i32 { 2 }\n")
	changedSource, _, _, err := sourceClosureIdentity(loaded, []string{root})
	if err != nil {
		t.Fatal(err)
	}
	if changedSource == initial {
		t.Fatal("source content change did not invalidate identity")
	}

	sibling := filepath.Join(root, "sibling.able")
	writeFile(t, sibling, "fn sibling() i32 { 3 }\n")
	changedInventory, inventoryFiles, _, err := sourceClosureIdentity(
		loaded, []string{root},
	)
	if err != nil {
		t.Fatal(err)
	}
	if changedInventory == changedSource || inventoryFiles != initialFiles+1 {
		t.Fatal("loaded-package directory inventory did not invalidate identity")
	}

	writeFile(t, filepath.Join(root, "package.yml"), "name: cache-test\n")
	changedManifest, _, _, err := sourceClosureIdentity(loaded, []string{root})
	if err != nil {
		t.Fatal(err)
	}
	if changedManifest == changedInventory {
		t.Fatal("package manifest change did not invalidate identity")
	}

	changedRoot, _, _, err := sourceClosureIdentity(
		loaded, []string{filepath.Join(root, "alternate-root")},
	)
	if err != nil {
		t.Fatal(err)
	}
	if changedRoot == changedManifest {
		t.Fatal("selected search-root change did not invalidate identity")
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
