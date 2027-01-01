package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// checkRaisedType reports a raised value whose type does not implement Error
// (§11.3.1).
func (c *Checker) checkRaisedType(stmt *ast.RaiseStatement, raised Type) []Diagnostic {
	if c.alwaysError(raised, map[string]bool{}) {
		return nil
	}
	return []Diagnostic{{Message: fmt.Sprintf("typechecker: raise requires a value implementing Error, got %s%s", typeName(raised), c.hiddenNote(raised, nil, "Error")), Node: stmt.Expression}}
}

func (c *Checker) alwaysError(t Type, active map[string]bool) bool {
	members, open := c.failureMembers(t)
	if open {
		return true
	}
	if members != nil {
		if active[t.Name()] {
			return true
		}
		active[t.Name()] = true
		defer delete(active, t.Name())
		for _, member := range members {
			if !c.alwaysError(member, active) {
				return false
			}
		}
		return true
	}
	if isNilType(t) || isVoidType(t) {
		return false
	}
	iface, _, ok := resolveInterfaceDecl(c.lookupErrorType(), nil)
	if !ok {
		return true
	}
	if parameter, ok := t.(TypeParameterType); ok {
		return c.parameterImplements(parameter, iface, nil)
	}
	if have, args, ok := interfaceFromType(t); ok && baseInterfacesInclude(have, args, t, iface, nil, 0) {
		return true
	}
	ok, _ = c.typeImplementsInterface(t, iface, nil)
	return ok
}

// checkFailureOperand reports an operand of `!` or `!!` that can be
// neither nil nor an Error (§11.2.2, 11.2.3). Interface values and type
// parameters may hold one, so they are allowed.
func (c *Checker) checkFailureOperand(node ast.Node, operator string, operand Type) []Diagnostic {
	if c.mayFail(operand, map[string]bool{}) {
		return nil
	}
	if id := operandVariable(node); id != nil && id.NilCheck == ast.NilExcluded {
		return []Diagnostic{{Message: fmt.Sprintf("typechecker: remove the %s: a condition checked `%s`, so it is not nil here (its type is %s)", operator, id.Name, typeName(operand)), Node: node}}
	}
	return []Diagnostic{{Message: fmt.Sprintf("typechecker: %s requires an Option or Result value, got %s%s", operator, typeName(operand), taskNote(failureOperand(node), operand)), Node: node, thisType: true}}
}

// failureOperand is the expression that `!`, `!!` or `or` stands behind.
func failureOperand(node ast.Node) ast.Node {
	switch n := node.(type) {
	case *ast.PropagationExpression:
		return n.Expression
	case *ast.UnwrapExpression:
		return n.Expression
	case *ast.OrElseExpression:
		return n.Expression
	}
	return nil
}

// checkOrOperand reports an operand of `or` that can be neither nil nor an
// error: the handler would never run (spec 11.2.4).
func (c *Checker) checkOrOperand(expr *ast.OrElseExpression, operand Type) []Diagnostic {
	if c.mayFail(operand, map[string]bool{}) {
		return nil
	}
	return []Diagnostic{{Message: "typechecker: " + UselessOrMessage(expr.Expression, typeName(operand)) + taskNote(expr.Expression, operand), Node: expr, thisType: true}}
}

// UselessOrMessage explains an `or` whose handler never runs.
func UselessOrMessage(operand ast.Expression, typ string) string {
	if call, ok := operand.(*ast.FunctionCall); ok {
		name := ""
		switch callee := call.Callee.(type) {
		case *ast.Identifier:
			name = callee.Name
		case *ast.MemberAccessExpression:
			if member, ok := callee.Member.(*ast.Identifier); ok {
				name = member.Name
			}
		}
		if name != "" {
			return fmt.Sprintf("%s() cannot fail, so `or` never runs; declare it `-> !%s` if it can", name, typ)
		}
	}
	return fmt.Sprintf("a value of type %s is neither nil nor an error, so `or` never runs", typ)
}

// orFailureType is the type of `e` in `or { e => ... }`: what the operand can
// fail with (spec 11.2.4). A value of a type parameter may be either, unless the
// declared type has nil or an error beside it: `e` is an Error for `!T`. Nothing is
// known of the failure of a value from run-time code.
func (c *Checker) orFailureType(expr *ast.OrElseExpression, operand Type) Type {
	hasNil, hasError, parameter, open := c.declaredFailures(operand)
	if open {
		return UnknownType{}
	}
	failure := c.lookupErrorType()
	switch {
	case hasNil && hasError || parameter && !hasNil && !hasError:
		failure = NullableType{Inner: failure}
	case hasNil:
		failure = PrimitiveType{Kind: PrimitiveNil}
	}
	if parameter && c.literalTypes != nil {
		// The compiler sees the type arguments and has to go by the declaration.
		c.literalTypes[expr.ErrorBinding] = LiteralType{File: c.nodeOrigins[expr.ErrorBinding], Type: failure}
	}
	return failure
}

// declaredFailures says what an operand of `!`, `!!` or `or` can fail with by
// its declaration, and whether it has a type parameter, whose argument may bring
// more.
func (c *Checker) declaredFailures(operand Type) (hasNil, hasError, parameter, open bool) {
	active := map[string]bool{}
	var visit func(Type)
	visit = func(t Type) {
		members, unknown := c.failureMembers(t)
		switch {
		case unknown:
			open = true
		case members == nil && isNilType(normalizeSpecialType(expandAliasForUnion(t))):
			hasNil = true
		case members == nil && isFailureType(c, t):
			hasError = true
		case members == nil:
			_, generic := normalizeSpecialType(t).(TypeParameterType)
			parameter = parameter || generic
		case !active[t.Name()]:
			active[t.Name()] = true
			for _, member := range members {
				visit(member)
			}
		}
	}
	visit(operand)
	return
}

// DeclaredFailure is what an operator in generic code takes for a failure.
type DeclaredFailure struct {
	File       string
	Nil, Error bool
}

// noteDeclaredFailures tells the compiler, which sees the type arguments, what
// the declaration of the operand of site says: in `f()!` with `f: () -> !T` a
// nil that T brings is a success (spec 11.2.2).
func (c *Checker) noteDeclaredFailures(site ast.Node, operand Type) {
	hasNil, hasError, parameter, open := c.declaredFailures(operand)
	if c.failures != nil && parameter && !open && hasNil != hasError {
		c.failures[site] = DeclaredFailure{File: c.nodeOrigins[site], Nil: hasNil, Error: hasError}
	}
}

func (c *Checker) mayFail(t Type, active map[string]bool) bool {
	members, open := c.failureMembers(t)
	if open {
		return true
	}
	if members == nil {
		return openPatternComponent(t) || isFailureType(c, t)
	}
	if active[t.Name()] {
		return false
	}
	active[t.Name()] = true
	for _, member := range members {
		if c.mayFail(member, active) {
			return true
		}
	}
	return false
}

// failureMembers lists the members that decide whether a value of type t is a
// failure. A union with an implementation of Error of its own is one as a
// whole, whatever it holds.
func (c *Checker) failureMembers(t Type) (members []Type, open bool) {
	if c.unionIsError(t) {
		return nil, false
	}
	return failureMembers(t)
}

func (c *Checker) unionIsError(t Type) bool {
	t = normalizeSpecialType(expandAliasForUnion(t))
	if applied, ok := t.(AppliedType); ok {
		if _, union := applied.Base.(UnionType); !union {
			return false
		}
	} else if _, union := t.(UnionType); !union {
		if literal, written := t.(UnionLiteralType); !written || len(literal.Members) == 0 {
			return false
		}
	}
	if _, outcome := resultSuccessType(t); outcome {
		return false
	}
	implemented, _ := c.typeImplementsInterface(t, InterfaceType{InterfaceName: "Error"}, nil)
	return implemented
}

// failureMembers lists the members of an option, result or union; open means
// that the type is not known.
func failureMembers(t Type) (members []Type, open bool) {
	t = normalizeSpecialType(expandAliasForUnion(t))
	if t == nil || isUnknownType(t) {
		return nil, true
	}
	if success, result := resultSuccessType(t); result {
		return []Type{InterfaceType{InterfaceName: "Error"}, success}, false
	}
	switch value := t.(type) {
	case NullableType:
		return []Type{PrimitiveType{Kind: PrimitiveNil}, value.Inner}, false
	case UnionType:
		value = value.complete()
		return value.Variants, len(value.Variants) == 0
	case UnionLiteralType:
		return value.Members, len(value.Members) == 0
	case AppliedType:
		if union, ok := value.Base.(UnionType); ok {
			return failureMembers(instantiateUnionTypeArgs(union, value.Arguments))
		}
	}
	return nil, false
}
