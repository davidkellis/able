package ast

import (
	"reflect"
	"sync"
)

// Walk visits every node reachable from root once. Returning false from visit
// skips that node's descendants; it does not stop traversal of sibling nodes.
func Walk(root Node, visit func(Node) bool) {
	if root == nil || visit == nil {
		return
	}
	walkNode(root, visit, make(map[Node]struct{}))
}

func walkNode(node Node, visit func(Node) bool, visited map[Node]struct{}) {
	if node == nil {
		return
	}
	if _, ok := visited[node]; ok {
		return
	}
	visited[node] = struct{}{}
	if !visit(node) {
		return
	}

	value := reflect.ValueOf(node)
	if value.Kind() == reflect.Pointer {
		if value.IsNil() {
			return
		}
		walkValue(value.Elem(), visit, visited)
		return
	}
	walkValue(value, visit, visited)
}

func walkValue(value reflect.Value, visit func(Node) bool, visited map[Node]struct{}) {
	if !value.IsValid() {
		return
	}
	plan := walkPlanFor(value.Type())
	if plan.skip {
		return
	}
	if value.Kind() == reflect.Pointer {
		if value.IsNil() {
			return
		}
		if value.CanInterface() {
			if node, ok := value.Interface().(Node); ok {
				walkNode(node, visit, visited)
				return
			}
		}
		walkValue(value.Elem(), visit, visited)
		return
	}
	if value.Kind() == reflect.Interface {
		if value.IsNil() {
			return
		}
		walkValue(value.Elem(), visit, visited)
		return
	}
	if value.Kind() == reflect.Struct && value.CanAddr() {
		pointer := value.Addr()
		if pointer.IsValid() && pointer.CanInterface() {
			if node, ok := pointer.Interface().(Node); ok {
				walkNode(node, visit, visited)
			}
		}
	}
	if value.CanInterface() && value.Kind() != reflect.Struct {
		if node, ok := value.Interface().(Node); ok {
			walkNode(node, visit, visited)
			return
		}
	}

	switch value.Kind() {
	case reflect.Struct:
		for _, i := range plan.fields {
			walkValue(value.Field(i), visit, visited)
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < value.Len(); i++ {
			walkValue(value.Index(i), visit, visited)
		}
	case reflect.Map:
		for _, key := range value.MapKeys() {
			walkValue(value.MapIndex(key), visit, visited)
		}
	}
}

var nodeInterface = reflect.TypeOf((*Node)(nil)).Elem()

// walkPlan is what walkValue needs to know about a type: whether a value of
// it can reach a Node at all, and which struct fields can. Spans, names,
// flags and other plain data cannot, so the walk skips them.
type walkPlan struct {
	skip   bool
	fields []int
}

var walkPlans sync.Map // reflect.Type -> *walkPlan

func walkPlanFor(t reflect.Type) *walkPlan {
	if plan, ok := walkPlans.Load(t); ok {
		return plan.(*walkPlan)
	}
	plan := &walkPlan{skip: !typeMayHoldNode(t, map[reflect.Type]bool{})}
	if t.Kind() == reflect.Struct {
		for i := 0; i < t.NumField(); i++ {
			if typeMayHoldNode(t.Field(i).Type, map[reflect.Type]bool{}) {
				plan.fields = append(plan.fields, i)
			}
		}
	}
	walkPlans.Store(t, plan)
	return plan
}

func typeMayHoldNode(t reflect.Type, visiting map[reflect.Type]bool) bool {
	if t.Implements(nodeInterface) || reflect.PointerTo(t).Implements(nodeInterface) {
		return true
	}
	if visiting[t] {
		return false // a cycle adds no path to a Node
	}
	visiting[t] = true
	defer delete(visiting, t)
	switch t.Kind() {
	case reflect.Interface:
		return true
	case reflect.Pointer, reflect.Slice, reflect.Array, reflect.Map:
		return typeMayHoldNode(t.Elem(), visiting) // walkValue reads map values only
	case reflect.Struct:
		for i := 0; i < t.NumField(); i++ {
			if typeMayHoldNode(t.Field(i).Type, visiting) {
				return true
			}
		}
	}
	return false
}
