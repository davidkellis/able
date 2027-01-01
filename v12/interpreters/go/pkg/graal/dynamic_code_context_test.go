package graal

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"able/interpreter-go/pkg/ast"
)

func TestDynamicCodeContextOwnership(t *testing.T) {
	previousOrigins, previousContext := sourceOrigins, dynamicDeclarationContext
	sourceOrigins, dynamicDeclarationContext = nil, nil
	defer func() { sourceOrigins, dynamicDeclarationContext = previousOrigins, previousContext }()
	declaration := dynamicDeclaration{"type:Box", "owner.able", "struct Box{value:i64}", nil}
	function := dynamicDeclaration{"function:identity", "owner.able", "fn identity<T>(v:T)->T{v}", nil}
	first := dynamicDeclarationState{declarations: []dynamicDeclaration{declaration}, templates: []dynamicDeclaration{function},
		globals: map[string]dynamicGlobal{"counter": {Origin: "owner.able", Key: "counter", Type: describeDynamicGlobalType(longType())}}}
	stamp, err := dynamicCodeContext(first)
	if err != nil {
		t.Fatal(err)
	}
	materialized := first
	materialized.declarations = []dynamicDeclaration{function, declaration}
	stamp2, err := dynamicCodeContext(materialized)
	if err != nil || !bytes.Equal(stamp, stamp2) {
		t.Fatalf("template materialization changed its execution context: %v", err)
	}
	for _, tc := range []struct {
		name string
		edit func(*dynamicDeclarationState)
	}{
		{"body", func(s *dynamicDeclarationState) {
			s.templates = []dynamicDeclaration{{function.key, function.origin, "fn identity<T>(v:T)->i64{7_i64}", nil}}
		}},
		{"origin", func(s *dynamicDeclarationState) {
			s.declarations = []dynamicDeclaration{{declaration.key, "different.able", declaration.source, nil}}
		}},
		{"storage", func(s *dynamicDeclarationState) {
			s.globals = map[string]dynamicGlobal{"counter": {Origin: "owner.able", Key: "another", Type: describeDynamicGlobalType(longType())}}
		}},
		{"storage_type", func(s *dynamicDeclarationState) {
			s.globals = map[string]dynamicGlobal{"counter": {Origin: "owner.able", Key: "counter", Type: describeDynamicGlobalType(integerType(32, false))}}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			changed := first
			tc.edit(&changed)
			other, err := dynamicCodeContext(changed)
			if err != nil || bytes.Equal(stamp, other) {
				t.Fatalf("changed %s did not invalidate code context: %v", tc.name, err)
			}
		})
	}
}

func TestDynamicCodeContextImports(t *testing.T) {
	previousOrigins, previousContext := sourceOrigins, dynamicDeclarationContext
	dynamicDeclarationContext = nil
	defer func() { sourceOrigins, dynamicDeclarationContext = previousOrigins, previousContext }()
	dependency := filepath.Join(t.TempDir(), "dependency.able")
	if err := os.WriteFile(dependency, []byte("fn value()->i64{7_i64}"), 0600); err != nil {
		t.Fatal(err)
	}
	sourceOrigins = map[ast.Node]string{ast.ID("dependency"): dependency}
	first, err := dynamicCodeContext(dynamicDeclarationState{})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dependency, []byte("fn value()->i64{9_i64}"), 0600); err != nil {
		t.Fatal(err)
	}
	second, err := dynamicCodeContext(dynamicDeclarationState{})
	if err != nil || bytes.Equal(first, second) {
		t.Fatalf("changed imported source did not invalidate code context: %v", err)
	}
	if err := os.Remove(dependency); err != nil {
		t.Fatal(err)
	}
	missing, err := dynamicCodeContext(dynamicDeclarationState{})
	if err != nil || len(missing) != 0 {
		t.Fatalf("unavailable input must disable the optional proof: %v", err)
	}
}
