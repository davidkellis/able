package graal

import "able/interpreter-go/pkg/ast"

// effectiveDesignations lists the named implementations designated where
// scope is in effect, innermost first. A designation hides the outer ones of
// the same interface whose targets unify with its own (§10.3.5).
func (g *gen) effectiveDesignations(scope *designationScope) []*namedImplementation {
	var effective []*namedImplementation
	for current := scope; current != nil; current = current.parent {
		inner := len(effective)
		for _, name := range current.names {
			impl := g.designationImplementation(name)
			if impl == nil {
				continue
			}
			hidden := false
			for _, other := range effective[:inner] {
				if designationsOverlap(other.definition, impl.definition) {
					hidden = true
					break
				}
			}
			if !hidden {
				effective = append(effective, impl)
			}
		}
	}
	return effective
}

func designationsOverlap(a, b *ast.ImplementationDefinition) bool {
	if a == b {
		return true
	}
	if a == nil || b == nil || a.InterfaceName == nil || b.InterfaceName == nil || a.InterfaceName.Name != b.InterfaceName.Name {
		return false
	}
	return unifyImplementationTargets(implementationTemplate{a.TargetType, implementationGenerics(a), "a"},
		implementationTemplate{b.TargetType, implementationGenerics(b), "b"}, map[string]implementationTemplate{})
}

func implementationGenerics(impl *ast.ImplementationDefinition) map[string]bool {
	generics := map[string]bool{}
	for _, param := range impl.GenericParams {
		if param != nil && param.Name != nil {
			generics[param.Name.Name] = true
		}
	}
	return generics
}

// implementationTemplate is a target whose own type parameters are
// variables named apart by side.
type implementationTemplate struct {
	expr     ast.TypeExpression
	generics map[string]bool
	side     string
}

func (t implementationTemplate) variable() (string, bool) {
	simple, ok := t.expr.(*ast.SimpleTypeExpression)
	if !ok || simple == nil || simple.Name == nil || !t.generics[simple.Name.Name] {
		return "", false
	}
	return t.side + ":" + simple.Name.Name, true
}

func (t implementationTemplate) with(expr ast.TypeExpression) implementationTemplate {
	return implementationTemplate{expr: expr, generics: t.generics, side: t.side}
}

func unifyImplementationTargets(a, b implementationTemplate, subst map[string]implementationTemplate) bool {
	a, b = resolveImplementationTemplate(a, subst), resolveImplementationTemplate(b, subst)
	if name, ok := a.variable(); ok {
		if other, ok := b.variable(); ok && other == name {
			return true
		}
		subst[name] = b
		return true
	}
	if name, ok := b.variable(); ok {
		subst[name] = a
		return true
	}
	genericA, okA := a.expr.(*ast.GenericTypeExpression)
	genericB, okB := b.expr.(*ast.GenericTypeExpression)
	if okA || okB {
		if !okA || !okB || genericA == nil || genericB == nil || len(genericA.Arguments) != len(genericB.Arguments) ||
			!unifyImplementationTargets(a.with(genericA.Base), b.with(genericB.Base), subst) {
			return false
		}
		for index := range genericA.Arguments {
			if !unifyImplementationTargets(a.with(genericA.Arguments[index]), b.with(genericB.Arguments[index]), subst) {
				return false
			}
		}
		return true
	}
	return a.expr != nil && b.expr != nil && ast.TypeLabel(a.expr) == ast.TypeLabel(b.expr)
}

func resolveImplementationTemplate(t implementationTemplate, subst map[string]implementationTemplate) implementationTemplate {
	for {
		name, ok := t.variable()
		if !ok {
			return t
		}
		bound, ok := subst[name]
		if !ok {
			return t
		}
		t = bound
	}
}
