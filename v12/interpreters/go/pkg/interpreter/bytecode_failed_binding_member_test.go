package interpreter

import (
	"strings"
	"testing"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/parser"
	"able/interpreter-go/pkg/runtime"
)

func TestMemberReadAfterFailedTypedDeclarationReportsUndefinedBinding(t *testing.T) {
	moduleParser, err := parser.NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer moduleParser.Close()
	module, err := moduleParser.ParseModule([]byte(`import foreign::scope
struct Box T {value:T}
struct Other T {value:T}
fn read() {value:scope.Box i32:=Other i32 {value:1};value.value}
read()`))
	if err != nil {
		t.Fatal(err)
	}
	for mode, interp := range map[string]*Interpreter{"treewalker": New(), "bytecode": NewBytecode()} {
		// The qualified target and the supplied value have distinct nominal types.
		// Reading the failed binding must diagnose an undefined name, rather than
		// dereference the empty slot left by the refutable declaration.
		definition := module.Body[0].(*ast.StructDefinition)
		interp.RegisterPackageSymbol("foreign", "Box", &runtime.StructDefinitionValue{Node: definition})
		_, _, err := interp.EvaluateModule(module)
		if err == nil || !strings.Contains(err.Error(), "Undefined variable 'value'") {
			t.Fatalf("%s failed binding read: %v", mode, err)
		}
	}
}
