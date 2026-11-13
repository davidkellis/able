package interpreter

import "able/interpreter-go/pkg/ast"

// A PartialEq or Eq constraint on nil, a singleton struct, `?T` or a union
// holds when every member has that equality (spec 14.1.5: a union whose
// members implement PartialEq implements it too; nil and singletons compare
// by identity).
func (i *Interpreter) enforceUnionEqualityConstraint(spec constraintSpec, subject ast.TypeExpression, packageName string, depth int) (bool, error) {
	iface := equalityConstraintName(spec.ifaceType)
	if iface == "" || depth > 8 {
		return false, nil
	}
	members, ok := i.equalityUnionMembers(subject)
	if !ok {
		return false, nil
	}
	for _, member := range members {
		if isNilTypeExpression(member) {
			continue
		}
		memberSpec := constraintSpec{subject: member, ifaceType: ast.Ty(iface)}
		if generic, isGeneric := spec.ifaceType.(*ast.GenericTypeExpression); isGeneric {
			memberSpec.ifaceType = ast.Gen(generic.Base, member)
		}
		if handled, err := i.enforceUnionEqualityConstraint(memberSpec, member, packageName, depth+1); handled || err != nil {
			if err != nil {
				return true, err
			}
			continue
		}
		if err := i.enforceConstraintSpecSubjectForPackage(memberSpec, member, packageName); err != nil {
			return true, err
		}
	}
	return true, nil
}

func equalityConstraintName(expr ast.TypeExpression) string {
	if generic, ok := expr.(*ast.GenericTypeExpression); ok {
		expr = generic.Base
	}
	simple, ok := expr.(*ast.SimpleTypeExpression)
	if !ok || simple.Name == nil {
		return ""
	}
	switch simple.Name.Name {
	case "PartialEq", "Eq", "able.kernel.PartialEq", "able.kernel.Eq":
		return simple.Name.Name
	}
	return ""
}

func (i *Interpreter) equalityUnionMembers(subject ast.TypeExpression) ([]ast.TypeExpression, bool) {
	switch t := subject.(type) {
	case *ast.NullableTypeExpression:
		return []ast.TypeExpression{t.InnerType}, true
	case *ast.UnionTypeExpression:
		return t.Members, true
	case *ast.SimpleTypeExpression:
		if t.Name == nil {
			return nil, false
		}
		if t.Name.Name == "nil" {
			return nil, true
		}
		// A struct without fields is a singleton: it equals only itself.
		if def, ok := i.lookupStructDefinition(t.Name.Name); ok && def != nil && def.Node != nil && len(def.Node.Fields) == 0 && len(def.Node.GenericParams) == 0 {
			return nil, true
		}
		if union := i.unionDefinitions[t.Name.Name]; union != nil && union.Node != nil && len(union.Node.GenericParams) == 0 {
			return union.Node.Variants, true
		}
	}
	return nil, false
}

func isNilTypeExpression(expr ast.TypeExpression) bool {
	simple, ok := expr.(*ast.SimpleTypeExpression)
	return ok && simple.Name != nil && simple.Name.Name == "nil"
}
