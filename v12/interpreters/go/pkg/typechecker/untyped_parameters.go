package typechecker

import (
	"fmt"
	"maps"
	"slices"

	"able/interpreter-go/pkg/ast"
)

// untypedParameters reports the parameters of function literals that have no
// written type and that nothing gives one when the module has been checked
// (`id({ x => x + 1 })`). Only the places that are known to say nothing count:
// another place costs the message, never a valid program.
func (c *Checker) untypedParameters(module *ast.Module, earlier []Diagnostic) []Diagnostic {
	if hasErrors(earlier) {
		return nil // the type may be missing because of them
	}
	open := false
	for node, typ := range c.infer {
		if lambda, ok := node.(*ast.LambdaExpression); ok && untypedParameter(lambda, typ) != nil {
			open = true
			break
		}
		if call, ok := node.(*ast.FunctionCall); ok {
			fn, partial := typ.(FunctionType)
			if open = partial && unknownAmong(fn.Params) && call.Callee != nil; open {
				break
			}
		}
	}
	if !open {
		return nil
	}
	var uses map[string]bool
	var diags []Diagnostic
	placeholders := map[string]bool{} // the locals that hold a placeholder function
	partial := func(value ast.Expression) {
		if call, ok := value.(*ast.FunctionCall); ok && c.untypedPartial(call, placeholders) {
			name := call.Callee.(*ast.Identifier).Name
			diags = append(diags, Diagnostic{Node: call, Message: fmt.Sprintf("typechecker: an argument of %[1]s is missing, and nothing says what type it has; pass it, or give the function a type, as in `%[1]s: (i32 -> i32) := ...`", name)})
		}
	}
	silent := func(value ast.Expression) {
		lambda, ok := value.(*ast.LambdaExpression)
		if !ok {
			return
		}
		param := untypedParameter(lambda, c.infer[lambda])
		if param == nil {
			return
		}
		name := ast.Node(param.Name)
		text, written := "this parameter", "..."
		if ident, ok := name.(*ast.Identifier); ok {
			text, written = "parameter "+ident.Name, ident.Name
		}
		diags = append(diags, Diagnostic{Node: name, Message: fmt.Sprintf("typechecker: %s needs a type: nothing here says what it takes, write `{ %s: Type => ... }`", text, written)})
	}
	ast.Walk(module, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.AssignmentExpression:
			// A literal that a local names takes its types from the uses of it.
			name, named := n.Left.(*ast.Identifier)
			if !named || n.Operator != ast.AssignmentDeclare {
				return true
			}
			partial(n.Right)
			if fn, ok := c.infer[n.Right].(FunctionType); ok && expressionContainsPlaceholder(n.Right) && unknownAmong(fn.Params) {
				placeholders[name.Name] = true
			}
			if list, ok := n.Right.(*ast.ArrayLiteral); ok {
				for _, element := range list.Elements {
					silent(element)
				}
			} else if _, ok := n.Right.(*ast.LambdaExpression); ok {
				if uses == nil {
					uses = c.typingUses(module)
				}
				if !uses[name.Name] {
					silent(n.Right)
				}
			}
		case *ast.FunctionCall:
			partial(n.Callee)
			for i, argument := range n.Arguments {
				if _, ok := argument.(*ast.LambdaExpression); ok && c.silentParameter(n, i) {
					silent(argument)
				}
			}
		case *ast.StructLiteral:
			if len(n.TypeArguments) == 0 && len(n.FunctionalUpdateSources) == 0 {
				for _, field := range n.Fields {
					if field != nil && c.silentField(n, field) {
						silent(field.Value)
					}
				}
			}
		}
		return true
	})
	return diags
}

// untypedPartial reports `f()` for a placeholder function `f := @ + 1` whose
// missing argument has no type yet: each call gives it one, a partial call none.
func (c *Checker) untypedPartial(call *ast.FunctionCall, placeholders map[string]bool) bool {
	name, ok := call.Callee.(*ast.Identifier)
	if !ok || !placeholders[name.Name] {
		return false
	}
	fn, ok := c.infer[name].(FunctionType)
	return ok && len(call.Arguments) < len(fn.Params) && unknownAmong(fn.Params[len(call.Arguments):])
}

func unknownAmong(types []Type) bool {
	return slices.ContainsFunc(types, func(typ Type) bool { return typ == nil || isUnknownType(typ) })
}

// silentParameter reports an argument whose parameter says nothing about what
// a function for it takes: the parameter's type is a type parameter that no
// other one mentions, `id<T>(x: T)`, or a function of such, `feed<T, U>(f: T -> U)`.
func (c *Checker) silentParameter(call *ast.FunctionCall, index int) bool {
	if (openValueFlow{c: c}).builtin(call.Callee) {
		return true
	}
	fn, ok := c.infer[call.Callee].(FunctionType)
	if !ok || fn.Definition == nil {
		return false
	}
	params := fn.Definition.Params
	if member, ok := call.Callee.(*ast.MemberAccessExpression); ok && member != nil {
		index += len(params) - len(call.Arguments)
	}
	if index < 0 || index >= len(params) || params[index] == nil {
		return false
	}
	return silentType(params[index].ParamType, func(name string) bool {
		own := false
		for _, generic := range fn.Definition.GenericParams {
			if generic != nil && generic.Name != nil && generic.Name.Name == name {
				own = len(generic.Constraints) == 0
			}
		}
		if !own || slices.ContainsFunc(fn.Definition.WhereClause, func(where *ast.WhereClauseConstraint) bool { return mentionsType(where, name) }) {
			return false
		}
		for i, param := range params {
			if i != index && param != nil && mentionsType(param, name) {
				return false
			}
		}
		return true
	})
}

// silentField is silentParameter for a named field of a generic struct.
func (c *Checker) silentField(literal *ast.StructLiteral, field *ast.StructFieldInitializer) bool {
	if literal.StructType == nil || field.Name == nil {
		return false
	}
	declared, _ := c.global.Lookup(literal.StructType.Name)
	typ, ok := declared.(StructType)
	if !ok || len(typ.Where) != 0 || slices.ContainsFunc(typ.TypeParams, func(param GenericParamSpec) bool { return len(param.Constraints) != 0 }) {
		return false
	}
	open := func(part Type) bool {
		param, ok := part.(TypeParameterType)
		if !ok {
			return false
		}
		name := map[string]bool{param.ParameterName: true}
		for other, fieldType := range typ.Fields {
			if other != field.Name.Name && typeMentionsParameters(fieldType, name) {
				return false
			}
		}
		return true
	}
	of := typ.Fields[field.Name.Name]
	if fn, ok := of.(FunctionType); ok {
		return len(fn.Params) != 0 && !slices.ContainsFunc(fn.Params, func(param Type) bool { return !open(param) })
	}
	return open(of)
}

// silentType reports a type that is an open parameter, or a function that
// takes only such.
func silentType(typ ast.TypeExpression, open func(string) bool) bool {
	switch t := typ.(type) {
	case *ast.SimpleTypeExpression:
		return t.Name != nil && open(t.Name.Name)
	case *ast.FunctionTypeExpression:
		return len(t.ParamTypes) != 0 && !slices.ContainsFunc(t.ParamTypes, func(param ast.TypeExpression) bool {
			simple, ok := param.(*ast.SimpleTypeExpression)
			return !ok || !silentType(simple, open)
		})
	}
	return false
}

func mentionsType(root ast.Node, name string) bool {
	found := false
	ast.Walk(root, func(node ast.Node) bool {
		if simple, ok := node.(*ast.SimpleTypeExpression); ok && simple.Name != nil && simple.Name.Name == name {
			found = true
		}
		return !found
	})
	return found
}

// typingUses lists the names with a use that can say what a function takes: a
// call, an argument, a value for a written type, or such a use of another name
// for it. The text of a name and a member say nothing.
func (c *Checker) typingUses(module *ast.Module) map[string]bool {
	idle := map[ast.Node]bool{}
	uses := map[string]bool{}
	aliases := map[string][]string{} // the names that `name := value` takes from value
	ast.Walk(module, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.StringInterpolation:
			for _, part := range n.Parts {
				idle[part] = true
			}
		case *ast.MemberAccessExpression:
			idle[n.Object], idle[n.Member] = true, true
		case *ast.AssignmentExpression:
			idle[n.Left] = true
			name, named := n.Left.(*ast.Identifier)
			if value, alias := n.Right.(*ast.Identifier); named && alias {
				idle[value] = true
				aliases[name.Name] = append(aliases[name.Name], value.Name)
			}
		case *ast.FunctionCall:
			if fn, ok := c.infer[n.Callee].(FunctionType); ok && len(n.Arguments) < len(fn.Params) {
				idle[n.Callee] = true // the missing argument has no type either
			}
			if (openValueFlow{c: c}).builtin(n.Callee) {
				for _, argument := range n.Arguments {
					idle[argument] = true
				}
			}
		case *ast.Identifier:
			if !idle[n] {
				uses[n.Name] = true
			}
		}
		return true
	})
	var follow func(string)
	follow = func(name string) {
		values := aliases[name]
		delete(aliases, name)
		for _, value := range values {
			uses[value] = true
			follow(value)
		}
	}
	for name := range maps.Clone(uses) {
		follow(name)
	}
	return uses
}

// methodParameterTypes reports the parameters of interface methods and of
// implementations that have no written type. Unlike a function, a method is
// called for values of every implementation, so no call says what it takes.
func methodParameterTypes(module *ast.Module) []Diagnostic {
	var diags []Diagnostic
	check := func(params []*ast.FunctionParameter) {
		for i, param := range params {
			if param == nil || param.ParamType != nil {
				continue
			}
			name, ok := param.Name.(*ast.Identifier)
			if !ok || name.Name == "self" && i == 0 {
				continue
			}
			diags = append(diags, Diagnostic{Node: name, Message: fmt.Sprintf("typechecker: parameter %[1]s needs a type: write `%[1]s: Type`", name.Name)})
		}
	}
	for _, statement := range module.Body {
		switch def := statement.(type) {
		case *ast.InterfaceDefinition:
			for _, signature := range def.Signatures {
				if signature == nil {
					continue
				}
				check(signature.Params)
				if len(signature.Params) != 0 && signature.Params[0] != nil && signature.Params[0].ParamType == nil && functionParameterName(signature.Params[0]) == "self" {
					diags = append(diags, Diagnostic{Node: signature.Params[0], Message: fmt.Sprintf("typechecker: `self` needs a type: write `fn %s(self: Self, ...)`", signature.Name.Name)})
				}
			}
		case *ast.ImplementationDefinition:
			for _, method := range def.Definitions {
				if method != nil {
					check(method.Params)
				}
			}
		}
	}
	return diags
}

func untypedParameter(lambda *ast.LambdaExpression, typ Type) *ast.FunctionParameter {
	fn, ok := typ.(FunctionType)
	if !ok {
		return nil
	}
	for i, param := range lambda.Params {
		if param != nil && param.ParamType == nil && param.Name != nil && i < len(fn.Params) && (fn.Params[i] == nil || isUnknownType(fn.Params[i])) {
			return param
		}
	}
	return nil
}

// withoutForeignInputs leaves the type of a parameter open that the called
// function's own type parameter gives (`f({ x => 1 })` for `f<T, U>(g: T -> U)`).
func (c *Checker) withoutForeignInputs(lambda *ast.LambdaExpression, fn FunctionType) FunctionType {
	for i, param := range lambda.Params {
		if param == nil || param.ParamType != nil || i >= len(fn.Params) {
			continue
		}
		if parameter, ok := fn.Params[i].(TypeParameterType); ok && !c.typeParamInScope(parameter.ParameterName) {
			fn.Params = append([]Type(nil), fn.Params...)
			fn.Params[i] = UnknownType{}
		}
	}
	return fn
}
