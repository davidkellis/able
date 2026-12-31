package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// nilCheckedType is the type of a read of a variable: its declared type, less
// nil where a condition established that it is not nil (spec 8.1.1).
func nilCheckedType(id *ast.Identifier, declared Type) Type {
	if id.NilCheck != ast.NilExcluded {
		return declared
	}
	if checked, ok := withoutNilMember(expandAliasForUnion(normalizeSpecialType(declared))); ok {
		return checked
	}
	return declared
}

// nilCheckAdvice says how a condition takes the value of an expression that may
// be nil: a check holds for local variables only, since other code can change a
// field, an element or a package variable in between.
func nilCheckAdvice(operand ast.Expression) string {
	name := "value"
	switch n := operand.(type) {
	case *ast.Identifier:
		if n.NilCheck == ast.NilCheckShared {
			return fmt.Sprintf("`if copy := %s { ... }` (the check of `%s` does not last, since a lambda, task or generator assigns it)", n.Name, n.Name)
		}
		return fmt.Sprintf("`if %s { ... }`", n.Name)
	case *ast.MemberAccessExpression:
		if member, ok := n.Member.(*ast.Identifier); ok {
			name = member.Name
		}
	case *ast.ImplicitMemberExpression:
		if n.Member != nil {
			name = n.Member.Name
		}
	}
	return fmt.Sprintf("`if %s := %s { ... }`", name, conditionSource(operand))
}

// nilMemberNote ends the message about a member of a value that may be nil.
func nilMemberNote(access *ast.MemberAccessExpression, object Type) string {
	if !isNullableOperandType(object) {
		return ""
	}
	return fmt.Sprintf("; it may be nil: check it with %s, or write `?.`", nilCheckAdvice(access.Object))
}

// operandVariable is the variable that `x!`, `x!!` or `x or { ... }` applies to.
func operandVariable(node ast.Node) *ast.Identifier {
	var operand ast.Expression
	switch n := node.(type) {
	case *ast.PropagationExpression:
		operand = n.Expression
	case *ast.UnwrapExpression:
		operand = n.Expression
	case *ast.OrElseExpression:
		operand = n.Expression
	}
	id, _ := operand.(*ast.Identifier)
	return id
}
