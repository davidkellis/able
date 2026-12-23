package graal

import "able/interpreter-go/pkg/ast"

// instanceBindings matches a receiver of a call to m and binds m's owner
// parameters. The view is the type the receiver is passed as.
func (m *methodTarget) instanceBindings(value valType) (view valType, bound map[string]valType, matches bool) {
	if bound, matches := m.receiverBindings(value); matches {
		return value, bound, true
	}
	return m.unionReceiverView(value)
}

// unionReceiverView finds the named union m targets that has exactly value's
// alternatives: `?i32` is `nil | i32`, so it has the methods of `Option i32`
// (spec 4.6). The receiver is passed as that union.
func (m *methodTarget) unionReceiverView(value valType) (valType, map[string]valType, bool) {
	switch value.kind {
	case kindOption, kindResult:
	case kindUnion:
		if layout := unionValueLayout(value); layout == nil || layout.source != "" {
			return valType{}, nil, false
		}
	default:
		return valType{}, nil, false
	}
	caller := activeGlobals
	structs, ifaces, leave := m.enter()
	defer leave()
	activeGlobals = caller
	if name, ok := typeNameOf(m.target); ok && isOwnerParameter(m.ownerParams, name) {
		return valType{}, nil, false
	}
	params := map[string]bool{}
	for _, p := range m.ownerParams {
		params[p.Name.Name] = true
	}
	bound := map[string]valType{}
	if bindTypeExpr(m.target, value, bound, params, structs, ifaces, nil) != nil {
		return valType{}, nil, false
	}
	view, err := resolveTypeEnv(m.target, structs, ifaces, bound)
	if err != nil || view.kind != kindUnion || !sameAlternatives(view, value) {
		return valType{}, nil, false
	}
	bound["Self"] = view
	return view, bound, true
}

func isOwnerParameter(params []*ast.GenericParameter, name string) bool {
	for _, p := range params {
		if p.Name.Name == name {
			return true
		}
	}
	return false
}

func sameAlternatives(a, b valType) bool {
	left, right := patternAlternatives(a), patternAlternatives(b)
	if len(left) != len(right) {
		return false
	}
	for _, typ := range left {
		if !containsType(right, typ) {
			return false
		}
	}
	return true
}
