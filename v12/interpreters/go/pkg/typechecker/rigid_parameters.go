package typechecker

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// A type parameter of the enclosing declaration stands for whatever type the
// caller picks, so inside the body only a value of that same parameter has its
// type (spec 4.1.5): `fn f<T>(x: T) -> T { 3 }` is an error in f, not in some
// of its calls. Parameters that belong to a callee and are still being inferred
// are open: they accept anything. `open` names those whose spelling is also in
// scope here.

// rejectsParameterValue reports whether expected mentions a type parameter in
// scope and some alternative of actual fits none of its members.
func (c *Checker) rejectsParameterValue(actual, expected Type, open map[string]bool) bool {
	if c == nil || len(c.constraintStack) == 0 || actual == nil || expected == nil {
		return false
	}
	rigid := make(map[string]Type)
	undecided := false
	eachTypeParameter(expected, func(name string) {
		if open[name] || !c.typeParamInScope(name) {
			undecided = true
		} else {
			rigid[name] = StructType{StructName: "type parameter " + name}
		}
	})
	if undecided || len(rigid) == 0 {
		return false
	}
	// `Array U` is no `Array T` either.
	eachTypeParameter(actual, func(name string) {
		if !open[name] && c.typeParamInScope(name) {
			rigid[name] = StructType{StructName: "type parameter " + name}
		}
	})
	targets := c.valueAlternatives(expected, nil, 0)
	for _, source := range c.valueAlternatives(actual, nil, 0) {
		if !c.parameterValueFits(source, targets, rigid) {
			return true
		}
	}
	return false
}

// parameterValueFits compares one alternative with the members of the expected
// type, the type parameters in rigid standing for types of their own.
func (c *Checker) parameterValueFits(source Type, targets []Type, rigid map[string]Type) bool {
	if source == nil || isUnknownType(source) || isPendingIntegerLiteral(source) {
		return true // a literal's own check decides (spec 6.1.1, rule 4)
	}
	own := source
	if param, ok := source.(TypeParameterType); ok {
		if !c.typeParamInScope(param.ParameterName) {
			return true
		}
		own = StructType{StructName: "type parameter " + param.ParameterName}
	} else {
		own = substituteType(source, rigid)
	}
	for _, target := range targets {
		if target == nil || isUnknownType(target) {
			return true
		}
		if isVoidType(source) || isVoidType(target) || isNilType(source) || isNilType(target) {
			if sameType(source, target) {
				return true
			}
			continue
		}
		if _, _, ok := interfaceFromType(target); ok {
			if typeFits(source, target) || c.typeAssignableToExpectedInterfaceMember(source, target) {
				return true
			}
			continue
		}
		if typeFits(own, substituteType(target, rigid)) {
			return true
		}
	}
	return false
}

// valueAlternatives lists the members of a type seen as a union.
func (c *Checker) valueAlternatives(t Type, out []Type, depth int) []Type {
	if depth > 16 {
		return append(out, UnknownType{})
	}
	t = normalizeSpecialType(expandAliasForUnion(t))
	if success, ok := resultSuccessType(t); ok {
		return c.valueAlternatives(success, append(out, c.lookupErrorType()), depth+1)
	}
	switch v := t.(type) {
	case NullableType:
		return c.valueAlternatives(v.Inner, append(out, PrimitiveType{Kind: PrimitiveNil}), depth+1)
	case UnionLiteralType:
		for _, member := range v.Members {
			out = c.valueAlternatives(member, out, depth+1)
		}
		return out
	case UnionType:
		for _, member := range v.Variants {
			out = c.valueAlternatives(member, out, depth+1)
		}
		return out
	case FutureType:
		return c.valueAlternatives(v.Result, out, depth+1)
	}
	return append(out, t)
}

// keepRigidParameters binds each type parameter in scope here that fn mentions
// but does not declare to itself, so that no argument rebinds it.
func (c *Checker) keepRigidParameters(fn FunctionType, subst map[string]Type) {
	own := functionTypeParameterNames(fn)
	for _, param := range fn.Params {
		eachTypeParameter(param, func(name string) {
			if !own[name] && subst[name] == nil && c.typeParamInScope(name) {
				subst[name] = TypeParameterType{ParameterName: name}
			}
		})
	}
}

// openCallParameters names the type parameters of a callee that its call has to
// infer: not those its receiver fixed.
func openCallParameters(fn FunctionType) map[string]bool {
	open := functionTypeParameterNames(fn)
	for _, receiver := range fn.boundReceivers {
		eachTypeParameter(receiver.parameter, func(name string) { delete(open, name) })
	}
	return open
}

// closeInferredParameters removes the parameters whose arguments the call has
// inferred: a name that is still there is one of the calling function's.
func closeInferredParameters(open map[string]bool, params []GenericParamSpec, inferred []ast.TypeExpression) {
	for i, param := range params {
		if i < len(inferred) {
			if _, unknown := inferred[i].(*ast.WildcardTypeExpression); !unknown {
				delete(open, param.Name)
			}
		}
	}
}

// argumentFits compares call arguments with the instantiated parameters of a
// callee whose own type parameters are named by open.
func (c *Checker) argumentFits(open map[string]bool) func(actual, expected Type) bool {
	return func(actual, expected Type) bool {
		return !c.rejectsParameterValue(actual, expected, open) && c.convertsInExpectedContext(actual, expected)
	}
}

// typeArgumentCountMessage names the type parameters that a call has to write
// all or none of; those of a type come before those of its function.
func typeArgumentCountMessage(call *ast.FunctionCall, params []GenericParamSpec) string {
	name := "the function"
	switch callee := call.Callee.(type) {
	case *ast.Identifier:
		name = callee.Name
	case *ast.MemberAccessExpression:
		if member, ok := callee.Member.(*ast.Identifier); ok {
			name = member.Name
		}
	}
	if len(params) == 0 {
		return fmt.Sprintf("typechecker: %s takes no type arguments", name)
	}
	names := make([]string, len(params))
	for i, param := range params {
		names[i] = param.Name
	}
	if len(params) == 1 {
		return fmt.Sprintf("typechecker: %s takes 1 type argument (%s), got %d", name, names[0], len(call.TypeArguments))
	}
	return fmt.Sprintf("typechecker: %s takes %d type arguments (%s), got %d; write all of them or none", name, len(params), strings.Join(names, ", "), len(call.TypeArguments))
}

// resultReturn is normalizeResultReturn for a declaration's own result type.
func (c *Checker) resultReturn(actual, expected Type) (Type, bool) {
	if c.rejectsParameterValue(actual, expected, nil) || ambiguousLiteralUnion(actual, expected) {
		return actual, false
	}
	return normalizeResultReturn(actual, expected)
}
