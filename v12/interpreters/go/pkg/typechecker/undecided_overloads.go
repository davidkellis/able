package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// undecidedOverloads reports the values that still stand for several functions
// of one name, or for a method with a type parameter that nothing fixes, when the module has been checked (`f := over`, `[over]`,
// `print(over)`). A context that selects one
// records it as the type of the value, so one rule covers every position. Only
// a call, which selects by its arguments, needs no decision before.
func (c *Checker) undecidedOverloads(module *ast.Module, earlier []Diagnostic) []Diagnostic {
	undecided := map[ast.Node]bool{}
	for node, typ := range c.infer {
		if member, ok := node.(*ast.MemberAccessExpression); ok && c.undeterminableMember(member) != "" {
			undecided[node] = true
			continue
		}
		overloads, ok := typ.(FunctionOverloadType)
		if !ok || len(overloads.Overloads) < 2 {
			continue
		}
		switch node.(type) {
		case *ast.Identifier, *ast.MemberAccessExpression, *ast.ImplicitMemberExpression:
			undecided[node] = true
		}
	}
	if len(undecided) == 0 {
		return nil
	}
	for _, diag := range earlier {
		delete(undecided, diag.Node)
	}
	var diags []Diagnostic
	var visit func(ast.Node) bool
	called := func(callee ast.Expression) {
		if member, ok := callee.(*ast.MemberAccessExpression); ok && undecided[callee] {
			ast.Walk(member.Object, visit)
		} else if !undecided[callee] {
			ast.Walk(callee, visit)
		}
	}
	visit = func(node ast.Node) bool {
		if undecided[node] {
			delete(undecided, node)
			diags = append(diags, c.undecidedValue(node.(ast.Expression)))
			return false
		}
		switch n := node.(type) {
		case *ast.FunctionCall:
			called(n.Callee)
			for _, argument := range n.Arguments {
				ast.Walk(argument, visit)
			}
			return false
		case *ast.MemberAccessExpression:
			ast.Walk(n.Object, visit)
			return false
		case *ast.BinaryExpression:
			if n.Operator == "|>" || n.Operator == "|>>" {
				ast.Walk(n.Left, visit)
				called(n.Right)
				return false
			}
		case *ast.AssignmentExpression:
			if _, name := n.Left.(*ast.Identifier); name {
				ast.Walk(n.Right, visit)
				return false
			}
		case *ast.FunctionDefinition:
			ast.Walk(n.Body, visit)
			return false
		case *ast.ReplaceStatement:
			// The replacement selects the function that it replaces, and the
			// type of that one selects a replacement that is a name.
			if _, lambda := n.Replacement.(*ast.LambdaExpression); lambda {
				ast.Walk(n.Replacement, visit)
			}
			return false
		case *ast.ImportStatement, *ast.DynImportStatement:
			return false
		}
		return true
	}
	ast.Walk(module, visit)
	return diags
}

func (c *Checker) undecidedValue(expr ast.Expression) Diagnostic {
	name := calleeText(expr)
	if parameter := c.undeterminableMember(expr); parameter != "" {
		return Diagnostic{Node: expr, Message: fmt.Sprintf("typechecker: nothing says what the type parameter %s of %s is; write a function that calls it, as in `{ => %s<Type>() }`", parameter, name, name)}
	}
	return Diagnostic{Node: expr, Message: fmt.Sprintf("typechecker: several functions are called %s; say which one with a type, as in `f: (i32 -> String) := %s`", name, name)}
}

// undecidedPartialCall reports `two(1)` when several functions called two take
// different arguments after the first.
func undecidedPartialCall(call *ast.FunctionCall) Diagnostic {
	name := calleeText(call.Callee)
	return Diagnostic{Node: call, Message: fmt.Sprintf("typechecker: an argument of %s is missing, and several functions of that name could take the rest; pass it, or say which one with a type, as in `f: (i32 -> String) := %s(...)`", name, name)}
}

// decideOverloadedSiblings selects the declaration of an overloaded element of
// an array literal by the one function type of the other elements.
func (c *Checker) decideOverloadedSiblings(elements []ast.Expression, types []Type) []Diagnostic {
	var shape *FunctionType
	open := false
	for _, typ := range types {
		switch typ := typ.(type) {
		case FunctionOverloadType:
			open = true
		case FunctionType:
			if shape != nil && !exactTypeEquivalent(*shape, typ) || !completeMonomorphicFunctionType(typ) {
				return nil
			}
			shape = &typ
		}
	}
	if !open || shape == nil {
		return nil
	}
	var diags []Diagnostic
	for i := range types {
		selectDiags, selected := c.assignedOverload(elements[i], types[i], *shape)
		diags, types[i] = append(diags, selectDiags...), selected
	}
	return diags
}
