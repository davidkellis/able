package typechecker

import (
	"fmt"
	"slices"

	"able/interpreter-go/pkg/ast"
)

// undeterminableParameter names a type parameter that no argument, result or
// bound of the method call mentions, so nothing but a written argument ever
// says what it is: U of `fn size<U>(self: Self) -> i32`, or T of a method set of
// `Box T` in `Box.tag()`. The declaration is asked, since the type of a
// selected method may have its parameters replaced already.
func (c *Checker) undeterminableParameter(call *ast.FunctionCall) string {
	if slices.ContainsFunc(call.TypeArguments, func(arg ast.TypeExpression) bool { return !isWildcard(arg) }) {
		return ""
	}
	return c.undeterminableMember(call.Callee)
}

// undeterminableMember is undeterminableParameter for the method itself, which
// may also be a value (`f := Box.tag`).
func (c *Checker) undeterminableMember(callee ast.Expression) string {
	member, ok := callee.(*ast.MemberAccessExpression)
	if !ok {
		return ""
	}
	typ, _ := c.infer.get(member)
	fn, ok := typ.(FunctionType)
	if !ok || fn.Definition == nil {
		return ""
	}
	def := fn.Definition
	mentioned := map[string]bool{}
	mention := func(node ast.Node) {
		ast.Walk(node, func(node ast.Node) bool {
			if simple, ok := node.(*ast.SimpleTypeExpression); ok && simple.Name != nil {
				mentioned[simple.Name.Name] = true
			}
			return true
		})
	}
	for i, param := range def.Params {
		if param == nil {
			continue
		}
		if name, ok := param.Name.(*ast.Identifier); ok && i == 0 && name.Name == "self" {
			mentioned["Self"] = true
		}
		if param.ParamType != nil {
			mention(param.ParamType)
		} else {
			ast.Walk(param, func(node ast.Node) bool {
				if typ, ok := node.(ast.TypeExpression); ok {
					mention(typ)
					return false
				}
				return true
			})
		}
	}
	if def.ReturnType != nil {
		mention(def.ReturnType)
	} else if c.typeUndetermined(fn.Return) {
		return ""
	}
	for _, where := range def.WhereClause {
		mention(where)
	}
	for _, param := range def.GenericParams {
		if param == nil || param.Name == nil || len(param.Constraints) != 0 || mentioned[param.Name.Name] {
			continue
		}
		return param.Name.Name
	}
	owner, static := member.Object.(*ast.Identifier)
	if !static || owner.Name == "" || owner.Name[0] < 'A' || owner.Name[0] > 'Z' || owner.Name == "Self" || def.IsMethodShorthand || mentioned["Self"] {
		return ""
	}
	if _, alias := lookupAliasInEnv(c.global, owner.Name); alias || c.typeParamInScope(owner.Name) {
		return "" // `IntBox.tag()` with `type IntBox = Box i32`
	}
	params, where := c.ownerParameters(def)
	if len(where) != 0 {
		return ""
	}
	for _, param := range params {
		if len(param.Constraints) == 0 && !mentioned[param.Name] {
			return param.Name
		}
	}
	return ""
}

// ownerParameters are the type parameters and bounds of the method set or
// implementation that declares def.
func (c *Checker) ownerParameters(def *ast.FunctionDefinition) ([]GenericParamSpec, []WhereConstraintSpec) {
	if spec := c.methodSetOf(def); spec != nil {
		return spec.TypeParams, spec.Where
	}
	if spec := c.implementationOf(def); spec != nil {
		return spec.TypeParams, spec.Where
	}
	return nil, nil
}

func (c *Checker) implementationOf(def *ast.FunctionDefinition) *ImplementationSpec {
	for i := range c.implementations {
		if spec := &c.implementations[i]; spec.Definition != nil && slices.Contains(spec.Definition.Definitions, def) {
			return spec
		}
	}
	return nil
}

// undeterminableMessage says what to write instead. An implementation's
// parameters are no type arguments of its methods.
func (c *Checker) undeterminableMessage(call *ast.FunctionCall) (string, bool) {
	member, ok := call.Callee.(*ast.MemberAccessExpression)
	if !ok || c.undeterminableParameter(call) == "" {
		return "", false
	}
	callee, _ := c.infer.get(member)
	fn, _ := callee.(FunctionType)
	owner := calleeText(member.Object)
	if spec := c.implementationOf(fn.Definition); spec == nil || fn.Definition.GenericParams != nil {
		return "", false
	}
	return fmt.Sprintf("typechecker: nothing says which %s this is; give the type a name first, as in `type Mine = %s ...`, and call the method on that", owner, owner), true
}
