package ast

import (
	"reflect"
	"testing"
)

// Every node type, with every field set, is traversed by the generated code in
// the order of the reflective walk. A new field without `go generate` fails here.
func TestGeneratedWalkMatchesReflection(t *testing.T) {
	for _, sample := range walkNodeTypes() {
		fill(reflect.ValueOf(sample).Elem(), 2)
		var generated, reflective []Node
		w := walker{visit: func(n Node) bool { generated = append(generated, n); return true }, visited: map[Node]struct{}{}}
		w.node(sample)
		r := walker{visit: func(n Node) bool { reflective = append(reflective, n); return true }, visited: map[Node]struct{}{}, reflect: true}
		r.node(sample)
		if !reflect.DeepEqual(generated, reflective) {
			t.Errorf("%T: generated walk visits %d nodes, reflection %d; run go generate ./pkg/ast", sample, len(generated), len(reflective))
		}
		if !(&walker{visit: func(Node) bool { return true }, visited: map[Node]struct{}{}}).children(sample) {
			t.Errorf("%T is unknown to the generated walk; run go generate ./pkg/ast", sample)
		}
	}
}

// fill sets every field that can hold a node, one level deep per type.
func fill(value reflect.Value, depth int) {
	leaf := NewIdentifier("leaf")
	switch value.Kind() {
	case reflect.Pointer:
		if value.Type() == reflect.TypeOf(leaf) {
			value.Set(reflect.ValueOf(NewIdentifier("leaf")))
			return
		}
		if depth > 0 && value.CanSet() {
			value.Set(reflect.New(value.Type().Elem()))
			fill(value.Elem(), depth-1)
		}
	case reflect.Interface:
		for _, candidate := range []Node{leaf, NewSimpleTypeExpression(leaf), NewWildcardPattern()} {
			if value.CanSet() && reflect.TypeOf(candidate).Implements(value.Type()) {
				value.Set(reflect.ValueOf(candidate))
				return
			}
		}
	case reflect.Slice:
		if value.CanSet() {
			value.Set(reflect.MakeSlice(value.Type(), 2, 2))
			fill(value.Index(0), depth)
			fill(value.Index(1), depth)
		}
	case reflect.Struct:
		for i := 0; i < value.NumField(); i++ {
			if value.Type().Field(i).IsExported() {
				fill(value.Field(i), depth)
			}
		}
	}
}
