package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// otherValueMember resolves a named member of a value whose type declares no
// fields of its own for it: a method, or a free function by UFCS (§9.4).
func (c *Checker) otherValueMember(env *Environment, expr *ast.MemberAccessExpression, objectType, wrapType Type, memberName string, diags []Diagnostic) ([]Diagnostic, Type) {
	var candidates []FunctionType
	methodFound := false
	allowMethodSets := true
	// `i64.seven()` reaches a static method of `methods i64` (spec 9).
	if fnType, ok, detail := c.lookupMethod(objectType, memberName, allowMethodSets, c.isTypeNamespaceReceiver(env, expr)); ok {
		candidates = append(candidates, fnType)
		methodFound = true
	} else if detail != "" {
		diags = append(diags, Diagnostic{
			Message: "typechecker: " + detail,
			Node:    expr,
		})
		c.infer.set(expr, UnknownType{})
		return diags, UnknownType{}
	}
	if ufcsType, ok := c.lookupUfcsFreeFunction(env, objectType, expr.FreeFunctionName(memberName)); ok && (!methodFound || c.namedFunctionWinsTie(env, expr, memberName, candidates, ufcsType)) {
		if methodFound {
			candidates = candidates[:0]
			delete(c.methodSelections, expr)
		}
		var done bool
		var final Type
		candidates, final, done = c.appendUfcsCandidate(candidates, ufcsType, expr, wrapType)
		if done {
			return diags, final
		}
	}
	if len(candidates) > 1 {
		diags = append(diags, Diagnostic{
			Message: ambiguousOverloadMessage(functionTypeLabels(memberName, candidates)),
			Node:    expr,
		})
		c.infer.set(expr, UnknownType{})
		return diags, UnknownType{}
	}
	if len(candidates) == 1 {
		final := c.finalizeMemberAccessType(expr, wrapType, candidates[0])
		return diags, final
	}
	method, follows, detail := c.followedMethod(objectType, memberName)
	if follows {
		return diags, c.finalizeMemberAccessType(expr, wrapType, method)
	}
	if detail != "" {
		diags = append(diags, Diagnostic{Message: "typechecker: " + detail, Node: expr})
		c.infer.set(expr, UnknownType{})
		return diags, UnknownType{}
	}
	diags = append(diags, Diagnostic{
		Message: fmt.Sprintf("typechecker: cannot access member '%s' on type %s%s%s", memberName, typeName(objectType), c.hiddenMemberNote(objectType, memberName), c.missingMemberMethodNote(objectType, memberName)),
		Node:    expr,
	})
	c.infer.set(expr, UnknownType{})
	return diags, UnknownType{}
}
