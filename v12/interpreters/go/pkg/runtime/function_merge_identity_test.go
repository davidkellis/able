package runtime

import (
	"testing"

	"able/interpreter-go/pkg/ast"
)

func TestFunctionMergePreservesRepeatedIdentityAndDistinctClosures(t *testing.T) {
	declaration := &ast.FunctionDefinition{}
	first := &FunctionValue{Declaration: declaration, Closure: NewEnvironment(nil)}
	second := &FunctionValue{Declaration: declaration, Closure: NewEnvironment(nil)}
	if got, ok := MergeFunctionValues(first, first); !ok || got != first {
		t.Fatalf("repeated function identity: %v, %v", got, ok)
	}
	left := &FunctionOverloadValue{Overloads: []*FunctionValue{first, second}}
	right := &FunctionOverloadValue{Overloads: []*FunctionValue{first}}
	got, ok := MergeFunctionValues(left, right)
	if !ok {
		t.Fatal("function groups did not merge")
	}
	functions := FlattenFunctionOverloads(got)
	if len(functions) != 2 || functions[0] != first || functions[1] != second {
		t.Fatalf("merged function identities: %v", functions)
	}
}
