package parser

import (
	"testing"

	"able/interpreter-go/pkg/ast"
)

func TestStructPatternFieldForms(t *testing.T) {
	parser, err := NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer parser.Close()
	module, err := parser.ParseModule([]byte("Data { a: T, b::c: T, d: _, e { x }, f::g: T { y } } := v\n"))
	if err != nil {
		t.Fatal(err)
	}
	pattern := module.Body[0].(*ast.AssignmentExpression).Left.(*ast.StructPattern)
	typed := func(i int, name string) {
		field := pattern.Fields[i]
		target := field.FieldTarget()
		if _, ok := field.Pattern.(*ast.TypedPattern); !ok || target == nil || target.Name != name || field.Binding != nil {
			t.Errorf("field %d is not the typed pattern %s: %#v", i, name, field)
		}
	}
	typed(0, "a")
	typed(1, "c")
	if _, ok := pattern.Fields[2].Pattern.(*ast.WildcardPattern); !ok {
		t.Errorf("`d: _` does not discard: %#v", pattern.Fields[2].Pattern)
	}
	if e := pattern.Fields[3]; e.FieldName == nil || e.FieldName.Name != "e" || e.Binding == nil {
		t.Errorf("`e { x }` is not a field with a nested pattern: %#v", e)
	}
	if f := pattern.Fields[4]; f.Binding == nil || f.Binding.Name != "g" || f.TypeAnnotation == nil {
		t.Errorf("`f::g: T { y }` loses its own binding: %#v", f)
	}
}

func TestStructLiteralKeepsEntryOrder(t *testing.T) {
	parser, err := NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer parser.Close()
	module, err := parser.ParseModule([]byte("x := P { a: 1, ...p, b: 2, ...q, c: 3 }\n"))
	if err != nil {
		t.Fatal(err)
	}
	literal := module.Body[0].(*ast.AssignmentExpression).Right.(*ast.StructLiteral)
	var order []string
	for _, entry := range literal.Entries() {
		if entry.Field != nil {
			order = append(order, entry.Field.Name.Name)
		} else {
			order = append(order, "..."+entry.Source.(*ast.Identifier).Name)
		}
	}
	want := []string{"a", "...p", "b", "...q", "c"}
	if len(order) != len(want) {
		t.Fatalf("entries %v, want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("entries %v, want %v", order, want)
		}
	}
}
