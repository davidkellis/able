package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// A type has one equality (spec 14.1.5). Eq includes PartialEq, so an unnamed
// `PartialEq Self` beside an Eq is an error at the second of the two, unless
// it also covers types that the Eq does not (`PartialEq (Box T) for Box T
// where T: PartialEq T` beside `Eq for Box T where T: Eq`).
func (c *Checker) secondEqualityDiagnostics() []Diagnostic {
	var total, partial []*ImplementationSpec
	for i := range c.implementations {
		spec := &c.implementations[i]
		if spec.ImplName != "" || spec.Definition == nil || spec.Package != "" && !spec.HomePackage || spec.Target == nil || containsUnknownType(spec.Target) {
			continue
		}
		switch spec.InterfaceName {
		case "Eq":
			total = append(total, spec)
		case "PartialEq":
			if len(spec.InterfaceArgs) == 1 && sameType(spec.InterfaceArgs[0], spec.Target) {
				partial = append(partial, spec)
			}
		}
	}
	var diags []Diagnostic
	for _, weak := range partial {
		for _, strong := range total {
			if weak.Package != "" && strong.Package != "" || !c.covers(strong, weak) {
				continue
			}
			first, second := strong, weak
			if first.Package == "" && (second.Package != "" || c.writtenBefore(second.Definition, first.Definition)) {
				first, second = second, first
			}
			place := "at " + formatNodeLocation(first.Definition, c.nodeOrigins)
			if first.Package != "" {
				place = "in " + first.Package
			}
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: %s already has an equality (%s %s): Eq includes PartialEq, so keep one of the two or give this one a name (spec 14.1.5)",
					formatType(second.Target), first.InterfaceName, place),
				Node: second.Definition,
			})
			break
		}
	}
	return diags
}

func (c *Checker) writtenBefore(a, b *ast.ImplementationDefinition) bool {
	if c.nodeOrigins[a] != c.nodeOrigins[b] {
		return false // the files of a package have no order
	}
	left, right := a.Span().Start, b.Span().Start
	return left.Line < right.Line || left.Line == right.Line && left.Column < right.Column
}

// covers reports that strong applies to every type that weak applies to.
func (c *Checker) covers(strong, weak *ImplementationSpec) bool {
	subst, _, ok := matchMethodTarget(weak.Target, strong.Target, strong.TypeParams)
	if !ok {
		return false
	}
	given := specConstraints(weak)
	for _, needed := range specConstraints(strong) {
		subject := substituteType(needed.subject, subst)
		constraint := substituteType(needed.constraint, subst)
		if !c.boundFollows(subject, constraint, given) {
			return false
		}
	}
	return true
}

type specConstraint struct{ subject, constraint Type }

func specConstraints(spec *ImplementationSpec) []specConstraint {
	var found []specConstraint
	for _, param := range spec.TypeParams {
		for _, constraint := range param.Constraints {
			found = append(found, specConstraint{TypeParameterType{ParameterName: param.Name}, constraint})
		}
	}
	for _, where := range spec.Where {
		subject := where.Subject
		if subject == nil {
			subject = TypeParameterType{ParameterName: where.TypeParam}
		}
		for _, constraint := range where.Constraints {
			found = append(found, specConstraint{subject, constraint})
		}
	}
	return found
}

// boundFollows reports whether constraint holds for subject, given the bounds
// of the type parameters in it.
func (c *Checker) boundFollows(subject, constraint Type, given []specConstraint) bool {
	iface, args, ok := interfaceFromType(constraint)
	if !ok {
		return false
	}
	if len(typeParameterNames(subject)) == 0 {
		holds, _ := c.typeProvesBound(subject, iface, args)
		return holds
	}
	for _, bound := range given {
		have, haveArgs, ok := interfaceFromType(bound.constraint)
		if !ok || !sameType(bound.subject, subject) {
			continue
		}
		if have.InterfaceName == iface.InterfaceName || baseInterfacesInclude(have, haveArgs, subject, iface, args, 0) {
			return true
		}
	}
	return false
}
