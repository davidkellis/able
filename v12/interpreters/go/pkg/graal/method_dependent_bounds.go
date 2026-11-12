package graal

import "able/interpreter-go/pkg/ast"

// The compatibility registry stores already-resolved class names. Dependent
// declarations use the shared matcher, which binds the entire receiver/call
// before resolving requirements in the declaration's scope.
func methodNeedsSharedBounds(fn *ast.FunctionDefinition, owners []string, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) (bool, error) {
	copy := *fn
	copy.GenericParams = append([]*ast.GenericParameter(nil), fn.GenericParams...)
	known := map[string]bool{}
	for _, parameter := range fn.GenericParams {
		if parameter != nil && parameter.Name != nil {
			known[parameter.Name.Name] = true
		}
	}
	ownerWhere := false
	for _, clause := range fn.WhereClause {
		if clause != nil {
			name, _ := typeNameOf(clause.TypeParam)
			ownerWhere = ownerWhere || !known[name]
		}
	}
	for _, name := range append(append([]string(nil), owners...), "Self") {
		if !known[name] {
			copy.GenericParams = append(copy.GenericParams, ast.NewGenericParameter(ast.ID(name), nil))
			known[name] = true
		}
	}
	template, err := genericTemplate("methods", &copy, structs, ifaces)
	if err != nil {
		return false, err
	}
	return ownerWhere || len(template.dependentBounds) > 0, nil
}

func (method ifaceMethod) boundsTemplate() *fnSig {
	return &fnSig{typeParams: method.typeParams, constraints: method.constraints, dependentBounds: method.dependentBounds}
}

func (method ifaceMethod) resolvedBounds(bound map[string]valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) (map[string][]string, error) {
	structs, ifaces, leave := enterInterfaceTypes(method.owner, structs, ifaces)
	defer leave()
	return method.boundsTemplate().resolveDependentBounds(structs, ifaces, mergeSubst(method.ifaceSubst, bound))
}
