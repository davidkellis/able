package ast

import (
	"reflect"
	"sync"
)

//go:generate go run ./walkgen

// Walk visits every node reachable from root once. Returning false from visit
// skips that node's descendants; it does not stop traversal of sibling nodes.
func Walk(root Node, visit func(Node) bool) {
	if root == nil || visit == nil {
		return
	}
	kept := &smallSets
	if _, whole := root.(*Module); whole {
		kept = &moduleSets
	}
	visited := kept.take()
	w := walker{visit: visit, visited: visited}
	w.node(root)
	kept.put(visited)
}

// A compiler walks each module some thirty times and very many small trees.
// Small sets are apart, since clearing takes as long as the largest use.
var moduleSets = nodeSets{largest: 1 << 20}
var smallSets = nodeSets{largest: 1 << 10}

// nodeSets keeps cleared sets for the next walks.
type nodeSets struct {
	largest int // slots of a set that is kept
	lock    sync.Mutex
	free    []*nodeSet
}

func (s *nodeSets) take() *nodeSet {
	s.lock.Lock()
	defer s.lock.Unlock()
	if len(s.free) == 0 {
		return new(nodeSet)
	}
	set := s.free[len(s.free)-1]
	s.free = s.free[:len(s.free)-1]
	return set
}

func (s *nodeSets) put(set *nodeSet) {
	if len(set.slots) > s.largest {
		return
	}
	set.clear()
	s.lock.Lock()
	defer s.lock.Unlock()
	if len(s.free) < 32 {
		s.free = append(s.free, set)
	}
}

// walker traverses through the generated children method. Fields of open type,
// and node types unknown to it, are read by reflection.
type walker struct {
	visit   func(Node) bool
	visited *nodeSet
	reflect bool // use reflection throughout; the generated code is tested against it
}

func (w *walker) node(node Node) {
	if node == nil {
		return
	}
	if value := reflect.ValueOf(node); value.Kind() == reflect.Pointer && value.IsNil() {
		return
	}
	if !w.visited.add(node) || !w.visit(node) {
		return
	}
	if !w.reflect && w.children(node) {
		return
	}
	value := reflect.ValueOf(node)
	if value.Kind() == reflect.Pointer {
		value = value.Elem()
	}
	w.value(value)
}

func (w *walker) reflected(field any) { w.value(reflect.ValueOf(field)) }

func (w *walker) value(value reflect.Value) {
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
				w.node(node)
				return
			}
		}
		w.value(value.Elem())
		return
	}
	if value.Kind() == reflect.Interface {
		if value.IsNil() {
			return
		}
		w.value(value.Elem())
		return
	}
	if value.Kind() == reflect.Struct && value.CanAddr() {
		pointer := value.Addr()
		if pointer.IsValid() && pointer.CanInterface() {
			if node, ok := pointer.Interface().(Node); ok {
				w.node(node)
			}
		}
	}
	if value.CanInterface() && value.Kind() != reflect.Struct {
		if node, ok := value.Interface().(Node); ok {
			w.node(node)
			return
		}
	}

	switch value.Kind() {
	case reflect.Struct:
		for _, i := range plan.fields {
			w.value(value.Field(i))
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < value.Len(); i++ {
			w.value(value.Index(i))
		}
	case reflect.Map:
		for _, key := range value.MapKeys() {
			w.value(value.MapIndex(key))
		}
	}
}

var nodeInterface = reflect.TypeOf((*Node)(nil)).Elem()

// walkPlan is what walker.value needs to know about a type: whether a value of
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
		return typeMayHoldNode(t.Elem(), visiting) // walker.value reads map values only
	case reflect.Struct:
		for i := 0; i < t.NumField(); i++ {
			if typeMayHoldNode(t.Field(i).Type, visiting) {
				return true
			}
		}
	}
	return false
}
