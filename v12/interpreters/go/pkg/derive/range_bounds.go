package derive

import (
	"strings"

	"able/interpreter-go/pkg/ast"
)

// i32Interfaces are the interfaces that i32 implements, by name, as far as the
// loaded packages say: they decide whether `methods Range T where T: Bound`
// serves i32 ranges. A bound of i32 itself has no notation of its own.
type i32Interfaces struct {
	packages map[string]*ast.Module
	names    map[string]bool // nil until asked
}

func (known *i32Interfaces) have(bound ast.TypeExpression) bool {
	if known.names == nil {
		known.collect()
	}
	name, _ := namedType(bound)
	return known.names[unqualified(name)]
}

func unqualified(name string) string {
	return name[strings.LastIndexByte(name, '.')+1:]
}

func (known *i32Interfaces) collect() {
	// The language gives every primitive integer these (spec 14.1).
	known.names = map[string]bool{"Display": true, "Clone": true, "PartialEq": true, "Eq": true, "PartialOrd": true, "Ord": true, "Hash": true}
	bases := map[string][]string{}
	var impls []*ast.ImplementationDefinition
	for _, module := range known.packages {
		if module == nil {
			continue
		}
		for _, stmt := range module.Body {
			switch def := stmt.(type) {
			case *ast.InterfaceDefinition:
				for _, base := range def.BaseInterfaces {
					name, _ := namedType(base)
					bases[def.ID.Name] = append(bases[def.ID.Name], unqualified(name))
				}
			case *ast.ImplementationDefinition:
				if def.ImplName == nil && def.InterfaceName != nil {
					impls = append(impls, def)
				}
			}
		}
	}
	for changed := true; changed; {
		changed = false
		add := func(name string) {
			if name = unqualified(name); !known.names[name] {
				known.names[name], changed = true, true
			}
		}
		for _, impl := range impls {
			target := simpleName(impl.TargetType)
			if target == "i32" || declaresParameter(impl, target) && known.haveAll(impl.GenericParams, impl.WhereClause, target) {
				add(impl.InterfaceName.Name)
			}
		}
		for name := range known.names {
			for _, base := range bases[name] {
				add(base)
			}
		}
	}
}

// haveAll reports that i32 meets every bound on the parameter.
func (known *i32Interfaces) haveAll(params []*ast.GenericParameter, where []*ast.WhereClauseConstraint, parameter string) bool {
	all := func(bounds []*ast.InterfaceConstraint) bool {
		for _, bound := range bounds {
			if bound != nil && !known.have(bound.InterfaceType) {
				return false
			}
		}
		return true
	}
	for _, param := range params {
		if param != nil && param.Name != nil && param.Name.Name == parameter && !all(param.Constraints) {
			return false
		}
	}
	for _, clause := range where {
		if clause != nil && simpleName(clause.TypeParam) == parameter && !all(clause.Constraints) {
			return false
		}
	}
	return true
}

// withoutParameter drops a parameter and the bounds on it.
func withoutParameter(params []*ast.GenericParameter, where []*ast.WhereClauseConstraint, parameter string) ([]*ast.GenericParameter, []*ast.WhereClauseConstraint) {
	var keptParams []*ast.GenericParameter
	for _, param := range params {
		if param == nil || param.Name == nil || param.Name.Name != parameter {
			keptParams = append(keptParams, param)
		}
	}
	var keptWhere []*ast.WhereClauseConstraint
	for _, clause := range where {
		if clause == nil || simpleName(clause.TypeParam) != parameter {
			keptWhere = append(keptWhere, clause)
		}
	}
	return keptParams, keptWhere
}
