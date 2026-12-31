package typechecker

import (
	"fmt"
	"slices"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// sameDeclaration reports two functions that no call can tell apart (spec
// 7.7): their parameters have the same types, however they name their type
// parameters, and those have the same bounds.
func sameDeclaration(a, b FunctionType) bool {
	if len(a.Params) != len(b.Params) {
		return false
	}
	params := &signatureParameters{impl: map[string]struct{}{},
		expected: &signatureParameterSide{names: collectGenericParamNameSet(a.TypeParams), other: map[string]string{}},
		actual:   &signatureParameterSide{names: collectGenericParamNameSet(b.TypeParams), other: map[string]string{}}}
	for i := range a.Params {
		if !signatureTypesMatch(a.Params[i], b.Params[i], params) {
			return false
		}
	}
	for name, other := range params.expected.other {
		bounds, others := typeParameterBounds(name, a), typeParameterBounds(other, b)
		if !signatureMembersWithin(bounds, others, params) || !signatureMembersWithin(others, bounds, params.reversed()) {
			return false
		}
	}
	return true
}

func typeParameterBounds(name string, fn FunctionType) []Type {
	var bounds []Type
	for _, param := range fn.TypeParams {
		if param.Name == name {
			bounds = append(bounds, param.Constraints...)
		}
	}
	for _, clause := range fn.Where {
		if clause.TypeParam == name {
			bounds = append(bounds, clause.Constraints...)
		}
	}
	return bounds
}

// methodFunction is a function of a `methods` block with its receiver as the
// first parameter.
type methodFunction struct {
	name string
	typ  FunctionType
	node *ast.FunctionDefinition
}

// bindMethodFunctions makes the package's own methods functions in scope beside
// the functions of the same name (spec 7.7), and reports the second of two that
// are the same declaration.
func (c *declarationCollector) bindMethodFunctions() {
	byName := map[string][]methodFunction{}
	for _, method := range c.ownMethods {
		previous := ast.Node(nil)
		for _, other := range byName[method.name] {
			if previous == nil && sameDeclaration(other.typ, method.typ) {
				previous = other.node
			}
		}
		for _, body := range c.functionBodies[method.name] {
			if previous == nil && sameDeclaration(body.typ, method.typ) {
				previous = body.node
			}
		}
		byName[method.name] = append(byName[method.name], method)
		if previous == nil {
			continue
		}
		first, second := previous, ast.Node(method.node)
		if c.origins[first] == c.origins[second] && spanBefore(second, first) {
			first, second = second, first
		}
		c.diags = append(c.diags, Diagnostic{Node: second,
			Message: fmt.Sprintf("typechecker: duplicate declaration '%s' (previous declaration at %s)", method.name, formatNodeLocation(first, c.origins))})
	}
	for name, methods := range byName {
		_, own := c.declNodes[name].(*ast.FunctionDefinition)
		bound, ok := c.env.Lookup(name)
		if !ok || strings.Contains(name, ".") {
			continue // a function of a type is found by the type's name
		}
		var functions []FunctionType
		switch value := bound.(type) {
		case FunctionType:
			functions = []FunctionType{value}
		case FunctionOverloadType:
			functions = value.Overloads
		}
		functions = slices.DeleteFunc(slices.Clone(functions), func(fn FunctionType) bool {
			return slices.ContainsFunc(methods, func(method methodFunction) bool { return method.node == fn.Definition })
		})
		if len(functions) == 0 {
			continue // the name is that of the methods alone, or of no function
		}
		near := nearBackground
		if own || c.selectedNames[name] {
			near = nearOwn
		}
		pool := make([]FunctionType, 0, len(functions)+len(methods))
		for _, fn := range functions {
			if isUnknownFunctionSignature(fn) {
				pool = nil
				break
			}
			fn.pooled = &pooledCallable{near: near}
			pool = append(pool, fn)
		}
		if pool == nil {
			continue
		}
		for _, method := range methods {
			method.typ.pooled = &pooledCallable{near: nearOwn}
			pool = append(pool, method.typ)
		}
		c.env.Define(name, FunctionOverloadType{Overloads: pool})
	}
}

func spanBefore(a, b ast.Node) bool {
	first, second := a.Span().Start, b.Span().Start
	return first.Line < second.Line || first.Line == second.Line && first.Column < second.Column
}
