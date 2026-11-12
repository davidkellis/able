package graal

import (
	"fmt"
	"sort"

	"able/interpreter-go/pkg/ast"
)

// Linear generators need no suspended host stack. Only direct, top-level
// yields qualify; escaping drivers, callbacks, cleanup and nested control flow
// retain stackful execution. Persisted locals use ordinary typed closure cells.
func (g *gen) planDirectGenerator(literal *ast.IteratorLiteral, plan *generatorPlan) error {
	driver := plan.lambda.Params[0].Name.(*ast.Identifier).Name
	var locals []string
	for _, stmt := range literal.Body {
		call, yield, stop := generatorDriverCall(stmt, driver)
		node := ast.Node(stmt)
		if yield || stop {
			if len(call.TypeArguments) != 0 || yield && len(call.Arguments) != 1 || stop && len(call.Arguments) != 0 {
				return nil
			}
			for _, arg := range call.Arguments {
				if !directGeneratorExpression(arg, driver) {
					return nil
				}
			}
			continue
		}
		if ret, ok := stmt.(*ast.ReturnStatement); ok {
			node = ret.Argument
		}
		if assignment, ok := stmt.(*ast.AssignmentExpression); ok {
			if assignment.Operator == ast.AssignmentDeclare {
				id := generatorLocalID(assignment.Left)
				if id == nil {
					return nil
				}
				locals = append(locals, id.Name)
			} else if !directGeneratorExpression(assignment.Left, driver) {
				return nil
			}
			node = assignment.Right
		}
		if !directGeneratorExpression(node, driver) {
			return nil
		}
	}
	def := ast.NewFunctionDefinition(ast.ID("$generator_direct_probe"), plan.lambda.Params, lambdaBlock(plan.lambda), ast.Ty("void"), nil, nil, false, false)
	fn := &fnSig{name: def.ID.Name, fn: def, params: []valType{plan.family.typ}, ret: valType{kind: kindVoid}, self: g.fn.self, subst: g.subst, home: g.fn.home, dynImports: g.capturedDynImports()}
	for _, name := range lambdaFree(plan.lambda) {
		if bound, ok := g.lookupBinding(name); ok {
			fn.captureNames = append(fn.captureNames, name)
			fn.captureTypes = append(fn.captureTypes, bound.typ)
		}
	}
	probe := g.inferenceContext(fn)
	if err := probe.prescan(def); err != nil {
		return err
	}
	pc := fmt.Sprintf("$generator_pc_%d", len(g.generators))
	plan.frameNames, plan.frameTypes = []string{pc}, []valType{longType()}
	for _, name := range locals {
		bound, ok := probe.lookupBinding(name)
		if !ok {
			return g.fail(literal, "missing generator local %s", name)
		}
		plan.frameNames = append(plan.frameNames, name)
		plan.frameTypes = append(plan.frameTypes, bound.typ)
	}
	var segments []*ast.BlockExpression
	var current []ast.Statement
	finished := false
	for _, stmt := range literal.Body {
		call, yield, stop := generatorDriverCall(stmt, driver)
		if yield {
			put := ast.NewFunctionCall(ast.Member(ast.ID(driver), "$put"), call.Arguments, nil, false)
			inheritSyntaxSource(call, put)
			current = append(current, put, ast.NewAssignmentExpression(ast.AssignmentAssign, ast.ID(pc), ast.Int(int64(len(segments)+1))), ast.NewReturnStatement(ast.Bool(true)))
			segments = append(segments, ast.NewBlockExpression(current))
			current = nil
			continue
		}
		if ret, ok := stmt.(*ast.ReturnStatement); ok || stop {
			if ok && ret.Argument != nil {
				current = append(current, ret.Argument)
			}
			current = append(current, ast.NewReturnStatement(ast.Bool(false)))
			segments = append(segments, ast.NewBlockExpression(current))
			finished = true
			break
		}
		if decl, ok := stmt.(*ast.AssignmentExpression); ok && decl.Operator == ast.AssignmentDeclare {
			copy := *decl
			copy.Operator = ast.AssignmentAssign
			copy.Left = generatorLocalID(decl.Left)
			stmt = &copy
		}
		current = append(current, stmt)
	}
	if !finished {
		current = append(current, ast.NewReturnStatement(ast.Bool(false)))
		segments = append(segments, ast.NewBlockExpression(current))
	}
	var body []ast.Statement
	for index, segment := range segments {
		condition := ast.NewBinaryExpression("==", ast.ID(pc), ast.Int(int64(index)))
		body = append(body, ast.NewIfExpression(condition, segment, nil, nil))
	}
	body = append(body, ast.NewReturnStatement(ast.Bool(false)))
	plan.lambda = ast.NewLambdaExpression(plan.lambda.Params, ast.NewBlockExpression(body), ast.Ty("bool"), nil, nil, false)
	plan.direct = true
	return nil
}

func generatorLocalID(pattern ast.Node) *ast.Identifier {
	if typed, ok := pattern.(*ast.TypedPattern); ok {
		pattern = typed.Pattern
	}
	id, _ := pattern.(*ast.Identifier)
	return id
}

func generatorDriverCall(node ast.Node, driver string) (*ast.FunctionCall, bool, bool) {
	call, ok := node.(*ast.FunctionCall)
	if !ok {
		return nil, false, false
	}
	member, ok := call.Callee.(*ast.MemberAccessExpression)
	if !ok || member.Safe {
		return nil, false, false
	}
	object, ok := member.Object.(*ast.Identifier)
	name, named := member.Member.(*ast.Identifier)
	if !ok || !named || object.Name != driver {
		return nil, false, false
	}
	return call, name.Name == "yield", name.Name == "stop"
}

func directGeneratorExpression(node ast.Node, driver string) bool {
	valid := true
	ast.Walk(node, func(node ast.Node) bool {
		if !valid {
			return false
		}
		switch n := node.(type) {
		case *ast.BlockExpression:
			valid = len(n.Body) == 0
			return false
		case *ast.IteratorLiteral, *ast.LambdaExpression, *ast.FunctionDefinition, *ast.SpawnExpression,
			*ast.EnsureExpression, *ast.RescueExpression, *ast.OrElseExpression,
			*ast.IfExpression, *ast.MatchExpression, *ast.ForLoop, *ast.WhileLoop, *ast.LoopExpression,
			*ast.BreakpointExpression, *ast.BreakStatement, *ast.ContinueStatement, *ast.ReturnStatement,
			*ast.AssignmentExpression:
			valid = false
		case *ast.Identifier:
			valid = n.Name != driver
		}
		return valid
	})
	return valid
}

func (g *gen) prepareGeneratorFrames() {
	var plans []*generatorPlan
	for _, plan := range g.generators {
		if plan.direct && !plan.fused {
			plans = append(plans, plan)
		}
	}
	sort.Slice(plans, func(i, j int) bool { return plans[i].frameNames[0] < plans[j].frameNames[0] })
	for _, plan := range plans {
		for index, name := range plan.frameNames {
			g.bindings[name] = g.allocSlot(plan.frameTypes[index])
			g.markCaptured(name)
		}
	}
}
