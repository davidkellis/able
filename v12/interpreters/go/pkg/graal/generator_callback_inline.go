package graal

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// Expand small same-package helpers only after proving that callback parameters
// are used exclusively as direct calls. The original AST remains unchanged.
func (g *gen) expandGeneratorCallbacks(literal *ast.IteratorLiteral, driverType valType) *ast.IteratorLiteral {
	lambda := generatorLambda(literal, driverType)
	driver := lambda.Params[0].Name.(*ast.Identifier).Name
	needed := false
	for _, stmt := range literal.Body {
		if call, ok := stmt.(*ast.FunctionCall); ok {
			for _, arg := range call.Arguments {
				needed = needed || generatorYieldValue(arg, driver)
			}
		}
	}
	if !needed {
		return literal
	}
	def := ast.NewFunctionDefinition(ast.ID("$callback_probe"), lambda.Params, lambdaBlock(lambda), ast.Ty("void"), nil, nil, false, false)
	fn := &fnSig{name: def.ID.Name, fn: def, params: []valType{driverType}, ret: valType{kind: kindVoid}, self: g.fn.self, subst: g.subst, home: g.fn.home, dynImports: g.capturedDynImports()}
	for _, name := range lambdaFree(lambda) {
		if bound, ok := g.lookupBinding(name); ok {
			fn.captureNames = append(fn.captureNames, name)
			fn.captureTypes = append(fn.captureTypes, bound.typ)
		}
	}
	probe := g.inferenceContext(fn)
	if err := probe.prescan(def); err != nil {
		return literal
	}
	copy := *literal
	copy.Body = nil
	for index, stmt := range literal.Body {
		call, ok := stmt.(*ast.FunctionCall)
		if !ok {
			copy.Body = append(copy.Body, stmt)
			continue
		}
		prefix := fmt.Sprintf("$generator_inline_%d_%d_", len(g.generators), index)
		body := probe.inlineGeneratorCall(call, driver, prefix)
		if body == nil {
			copy.Body = append(copy.Body, stmt)
		} else {
			copy.Body = append(copy.Body, body...)
		}
	}
	nodes := 0
	ast.Walk(ast.NewBlockExpression(copy.Body), func(ast.Node) bool { nodes++; return nodes <= 256 })
	// Bound code growth; larger producers retain ordinary helper calls.
	if nodes > 256 {
		return literal
	}
	return &copy
}

func generatorYieldValue(expr ast.Expression, driver string) bool {
	member, ok := expr.(*ast.MemberAccessExpression)
	if !ok || member.Safe {
		return false
	}
	object, ok := member.Object.(*ast.Identifier)
	name, named := member.Member.(*ast.Identifier)
	return ok && named && object.Name == driver && name.Name == "yield"
}

func (g *gen) inlineGeneratorCall(call *ast.FunctionCall, driver, prefix string) []ast.Statement {
	callee, ok := call.Callee.(*ast.Identifier)
	if !ok || len(call.TypeArguments) != 0 {
		return nil
	}
	if _, local := g.lookupBinding(callee.Name); local {
		return nil
	}
	group := functionGroup(g.fns[callee.Name], g.generics[callee.Name])
	if len(group) != 1 {
		return nil
	}
	fn := group[0]
	if fn.fn == nil || fn.fn.Body == nil || len(fn.fn.Params) != len(fn.params) || fn.home != g.fn.home || fn.generic || replaceable(fn) || fn.inferReturn || fn.ret.kind != kindVoid || len(fn.captureTypes) != 0 || len(fn.fn.Body.Body) > 64 {
		return nil
	}
	args := completeCallArguments(fn.params, call.Arguments)
	if len(args) != len(fn.params) || !g.callableArgumentsMatch(fn.params, args) {
		return nil
	}
	callbacks := map[string]bool{}
	names := map[string]string{}
	for index, param := range fn.fn.Params {
		id := generatorLocalID(param.Name)
		if id == nil || !strings.Contains(id.Name, "$") {
			return nil
		}
		if generatorYieldValue(args[index], driver) {
			callbacks[id.Name] = true
		} else {
			names[id.Name] = fmt.Sprintf("%sarg_%d", prefix, index)
		}
	}
	if len(callbacks) == 0 || !linearCallbackHelper(fn.fn.Body, callbacks) {
		return nil
	}
	for index, stmt := range fn.fn.Body.Body {
		if decl, ok := stmt.(*ast.AssignmentExpression); ok && decl.Operator == ast.AssignmentDeclare {
			id := generatorLocalID(decl.Left)
			if id == nil || !strings.Contains(id.Name, "$") {
				return nil
			}
			names[id.Name] = fmt.Sprintf("%slocal_%d", prefix, index)
		}
	}
	var expanded []ast.Statement
	for index, param := range fn.fn.Params {
		id := generatorLocalID(param.Name)
		if callbacks[id.Name] {
			continue
		}
		annotation, ok := typeExprOf(fn.params[index])
		if !ok {
			return nil
		}
		decl := ast.NewAssignmentExpression(ast.AssignmentDeclare, ast.NewTypedPattern(ast.ID(names[id.Name]), annotation), args[index])
		ast.SetSpan(decl, args[index].Span())
		expanded = append(expanded, decl)
	}
	body := cloneSyntax(fn.fn.Body)
	ast.Walk(body, func(node ast.Node) bool {
		if id, ok := node.(*ast.Identifier); ok {
			if name := names[id.Name]; name != "" {
				id.Name = name
			}
		}
		inlineSourceOrigins[node] = append(append([]ast.Node(nil), inlineSourceOrigins[node]...), call)
		return true
	})
	for _, stmt := range body.Body {
		if invocation, ok := stmt.(*ast.FunctionCall); ok {
			if id, ok := invocation.Callee.(*ast.Identifier); ok && callbacks[id.Name] {
				invocation.Callee = ast.Member(ast.ID(driver), "yield")
			}
		}
		expanded = append(expanded, stmt)
	}
	return expanded
}

func linearCallbackHelper(body *ast.BlockExpression, callbacks map[string]bool) bool {
	valid := true
	for _, stmt := range body.Body {
		node := ast.Node(stmt)
		if call, ok := stmt.(*ast.FunctionCall); ok {
			if id, ok := call.Callee.(*ast.Identifier); ok && callbacks[id.Name] {
				if len(call.Arguments) != 1 || len(call.TypeArguments) != 0 {
					return false
				}
				node = call.Arguments[0]
			}
		}
		ast.Walk(node, func(node ast.Node) bool {
			switch n := node.(type) {
			case *ast.BlockExpression:
				valid = valid && len(n.Body) == 0
				return false
			case *ast.EnsureExpression, *ast.RescueExpression, *ast.OrElseExpression, *ast.IfExpression, *ast.MatchExpression,
				*ast.ForLoop, *ast.WhileLoop, *ast.LoopExpression, *ast.BreakpointExpression, *ast.ReturnStatement, *ast.BreakStatement, *ast.ContinueStatement,
				*ast.LambdaExpression, *ast.FunctionDefinition, *ast.SpawnExpression, *ast.IteratorLiteral, *ast.PropagationExpression, *ast.UnwrapExpression:
				valid = false
			case *ast.Identifier:
				valid = valid && !callbacks[n.Name]
			}
			return valid
		})
		if !valid {
			return false
		}
	}
	return true
}
