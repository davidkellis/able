package typechecker

import (
	"strings"

	"able/interpreter-go/pkg/ast"
)

// `where Array T: Display` bounds a type made with a type parameter. Inside
// the function the bound serves as an implementation for that very type: its
// methods are members of an `Array T`, and an `Array T` meets the same bound
// of another function. What T alone can do has no part in it.

// constraintSubjectKey names a where clause's subject in a constraint scope:
// a type parameter by its name, any other type that mentions one by its text,
// which no parameter's name can equal.
func constraintSubjectKey(subject Type) string {
	if typ, ok := subject.(TypeParameterType); ok {
		return typ.ParameterName
	}
	mentions := false
	eachTypeParameter(subject, func(string) { mentions = true })
	if !mentions {
		return ""
	}
	return formatType(subject)
}

// appliedBounds lists the interfaces that where clauses in scope require of
// typ itself. Most functions have none: typ's text is only made for one.
func (c *Checker) appliedBounds(typ Type) []Type {
	if _, ok := typ.(TypeParameterType); ok || typ == nil {
		return nil
	}
	for _, scope := range c.constraintStack {
		for subject := range scope {
			if strings.ContainsAny(subject, " ?!|(") {
				return c.typeParamConstraints(constraintSubjectKey(typ))
			}
		}
	}
	return nil
}

func (c *Checker) appliedBoundProves(subject Type, iface InterfaceType, args []Type) bool {
	for _, bound := range c.appliedBounds(subject) {
		res := c.resolveConstraintInterfaceType(bound)
		if res.err == "" && (res.iface.InterfaceName == iface.InterfaceName && interfaceArgsEquivalent(res.args, args) ||
			baseInterfacesInclude(res.iface, res.args, subject, iface, args, 0)) {
			return true
		}
	}
	return false
}

func (c *Checker) appliedBoundMethod(receiver Type, name string, typeName bool) (FunctionType, bool) {
	for _, bound := range c.appliedBounds(receiver) {
		if method, ok := c.methodFromAppliedConstraint(receiver, bound, name, typeName); ok {
			return method, true
		}
	}
	return FunctionType{}, false
}

// noteAppliedBound tells the compiler that the bound supplied the member.
func (c *Checker) noteAppliedBound(expr *ast.MemberAccessExpression, receiver Type) {
	member, ok := expr.Member.(*ast.Identifier)
	if !ok {
		return
	}
	if owners := c.boundMethodOwners(c.appliedBounds(receiver), member.Name); len(owners) != 0 {
		c.noteBoundReceiver(expr, "", interfaceNames(owners))
	}
}
