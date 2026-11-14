package typechecker

import "able/interpreter-go/pkg/ast"

// InferenceMap tracks the resolved type of each AST node.
type InferenceMap map[ast.Node]Type

// set records a type for a node.
func (m InferenceMap) set(node ast.Node, typ Type) {
	if node == nil || typ == nil {
		return
	}
	m[node] = typ
}

// get retrieves a type for a node.
func (m InferenceMap) get(node ast.Node) (Type, bool) {
	typ, ok := m[node]
	return typ, ok
}

func (m InferenceMap) Clone() InferenceMap {
	if m == nil {
		return nil
	}
	out := make(InferenceMap, len(m))
	for node, typ := range m {
		out[node] = typ
	}
	return out
}

// BindingTarget keys the declared type of the binding an assignment's
// identifier names (spec 5.1.3). It is recorded only where the assigned
// value's static type differs, so the runtimes convert the value to the
// binding's type as they do for annotated bindings.
type BindingTarget struct{ *ast.Identifier }
