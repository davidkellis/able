package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// checkCondition refuses a condition that may be an error beside another
// value. Only nil and false are falsy (spec 6.11), so the error would pass for
// success and never be seen.
func (c *Checker) checkCondition(kind string, node ast.Expression, typ Type) []Diagnostic {
	switch n := node.(type) {
	case nil:
		return nil
	case *ast.BinaryExpression:
		if n.Operator == "&&" || n.Operator == "||" {
			right, _ := c.infer.get(n.Right)
			return c.checkCondition(kind, n.Right, right) // the operator checked its left operand
		}
	case *ast.AssignmentExpression:
		if _, simple := n.Left.(*ast.Identifier); !simple {
			if _, pattern := n.Left.(ast.Pattern); pattern {
				return nil // asks whether the pattern matches
			}
		}
		if !c.mayHideError(typ) {
			right, _ := c.infer.get(n.Right)
			typ = right
		}
	}
	if _, task := taskType(typ); task {
		return []Diagnostic{{Message: "typechecker: this condition is a task, which is always true" + taskNote(node, typ), Node: node}}
	}
	if !c.mayHideError(typ) {
		return nil
	}
	return []Diagnostic{{
		Message: fmt.Sprintf("typechecker: this condition may be an error (its type is %s), and an error is neither nil nor false: %s", typeName(typ), c.conditionAdvice(kind, node, typ)),
		Node:    node,
	}}
}

// mayHideError reports a type with an error beside a value other than nil.
func (c *Checker) mayHideError(typ Type) bool {
	members, known := c.patternCoverageComponents(typ)
	if !known {
		return false
	}
	failure, value := false, false
	for _, member := range members {
		switch {
		case isNilType(member):
		case isFailureType(c, member):
			failure = true
		default:
			value = true
		}
	}
	return failure && value
}

func (c *Checker) conditionAdvice(kind string, node ast.Expression, typ Type) string {
	members, _ := c.patternCoverageComponents(typ)
	boolean, absent := false, false
	for _, member := range members {
		if primitive, ok := member.(PrimitiveType); ok {
			boolean = boolean || primitive.Kind == PrimitiveBool
			absent = absent || primitive.Kind == PrimitiveNil
		}
	}
	name := "value"
	assignment, declares := node.(*ast.AssignmentExpression)
	if declares {
		if id, ok := assignment.Left.(*ast.Identifier); ok {
			name = id.Name
		}
		node = assignment.Right
	}
	source := conditionSource(node)
	switch {
	case kind == "||":
		return fmt.Sprintf("write `%s or { ... }` for a value to use after a failure", source)
	case kind == "while":
		return fmt.Sprintf("use `loop { %s match { ... } }` with a case for the error (`or { nil }` would end the loop at an error)", source)
	case declares && absent:
		return fmt.Sprintf("write `%s := %s or { nil }` if the error does not matter, or use `match`", name, source)
	case declares:
		return fmt.Sprintf("write `%s := %s or { nil }` if the error does not matter, `%s := %s!` to return it, `%s: %s := %s` to ask for that type, or use `match`",
			name, source, name, source, name, valueTypeName(c, members), source)
	case boolean:
		return fmt.Sprintf("write `%s or { false }` if the error does not matter, or `%s!` to return it", source, source)
	}
	return fmt.Sprintf("write `%s or { ... }` to handle it, `%s!` to return it, or use `match`", source, source)
}

// valueTypeName is the type a condition's value has when it is no error.
func valueTypeName(c *Checker, members []Type) string {
	var values []Type
	for _, member := range members {
		if !isFailureType(c, member) {
			values = append(values, member)
		}
	}
	return typeName(buildUnionType(values...))
}

// conditionSource writes simple expressions as the program does.
func conditionSource(node ast.Expression) string {
	switch n := node.(type) {
	case *ast.Identifier:
		return n.Name
	case *ast.MemberAccessExpression:
		if member, ok := n.Member.(*ast.Identifier); ok {
			return conditionSource(n.Object) + "." + member.Name
		}
	case *ast.ImplicitMemberExpression:
		if n.Member != nil {
			return "#" + n.Member.Name
		}
	case *ast.IndexExpression:
		return conditionSource(n.Object) + "[...]"
	case *ast.FunctionCall:
		if len(n.Arguments) == 0 {
			return conditionSource(n.Callee) + "()"
		}
		return conditionSource(n.Callee) + "(...)"
	}
	return "..."
}
