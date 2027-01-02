package graal

import (
	"able/interpreter-go/pkg/ast"
	"fmt"
)

func comparisonOutcome(typ valType) bool {
	return typ.kind == kindOption || typ.kind == kindResult || typ.kind == kindUnion
}

// Use an ordinary generated function so all match/call temporaries are planned
// before emission. Caller operands retain their normal single evaluation order.
func (g *gen) emitOutcomeEquality(expr *ast.BinaryExpression, left, right valType) (bool, error) {
	if expr.Operator != "==" && expr.Operator != "!=" || !comparisonOutcome(left) && !comparisonOutcome(right) {
		return false, nil
	}
	name := fmt.Sprintf("$outcome_equal_%d", lambdaSerial)
	lambdaSerial++
	subst := map[string]valType{}
	for key, value := range g.subst {
		subst[key] = value
	}
	subst["$EqualityLeft"], subst["$EqualityRight"] = left, right
	saved := g.overlay
	defer func() { g.overlay = saved }()
	var outer []*ast.MatchClause
	lefts, rights := patternAlternatives(left), patternAlternatives(right)
	for i, lt := range lefts {
		lname, ltype := fmt.Sprintf("$left_%d", i), fmt.Sprintf("$LeftType_%d", i)
		subst[ltype] = lt
		var inner []*ast.MatchClause
		for j, rt := range rights {
			rname, rtype := fmt.Sprintf("$right_%d_%d", i, j), fmt.Sprintf("$RightType_%d_%d", i, j)
			subst[rtype] = rt
			g.overlay = g.withOverlay(lname, binding{slot: -1, typ: lt})
			g.overlay = g.withOverlay(rname, binding{slot: -1, typ: rt})
			leaf := ast.Bin(expr.Operator, ast.ID(lname), ast.ID(rname))
			var body ast.Expression = ast.Bool(expr.Operator == "!=")
			if !differentNumericMembers(lt, rt, lefts, rights) {
				var err error
				if body, err = g.equalityLeafExpression(leaf, lt, rt); err != nil {
					return true, err
				}
			}
			inner = append(inner, ast.Mc(ast.TypedP(ast.ID(rname), ast.Ty(rtype)), body))
		}
		outer = append(outer, ast.Mc(ast.TypedP(ast.ID(lname), ast.Ty(ltype)), ast.Match(ast.ID("$right"), inner...)))
	}
	def := ast.Fn(name, []*ast.FunctionParameter{ast.Param("$left", ast.Ty("$EqualityLeft")), ast.Param("$right", ast.Ty("$EqualityRight"))}, []ast.Statement{ast.Match(ast.ID("$left"), outer...)}, ast.Ty("bool"), nil, nil, false, false)
	inheritSyntaxSource(expr, def)
	sig := &fnSig{name: name, jvm: name, fn: def, params: []valType{left, right}, ret: boolType(), subst: subst, home: g.fn.home, self: g.fn.self, defaultIface: g.fn.defaultIface, defaultOwner: g.fn.defaultOwner, whereEvidence: g.fn.whereEvidence}
	sig.desc = methodDesc(sig.params, sig.ret)
	info, err := emitFunction(g.file, g.a.pool, sig, g.fns, g.spawns, g.structs, g.arrays, g.ifaces, g.generics, g.specs)
	if err != nil {
		return true, err
	}
	lambdaInfos = append(lambdaInfos, info)
	g.overlay = saved
	for i, expression := range []ast.Expression{expr.Left, expr.Right} {
		got, err := g.emitExpr(expression)
		if err != nil {
			return true, err
		}
		if err := g.coerce(got, sig.params[i], expression); err != nil {
			return true, err
		}
	}
	g.a.invoke(0xb8, programClass, sig.jvm, sig.desc, false)
	return true, nil
}

func (g *gen) equalityLeafExpression(expr *ast.BinaryExpression, left, right valType) (ast.Expression, error) {
	// Nil and void are singleton leaves, distinct from every other alternative.
	if left.kind == kindNil || right.kind == kindNil || left.kind == kindUnit || right.kind == kindUnit {
		return ast.Bool((left.kind == right.kind) == (expr.Operator == "==")), nil
	}
	if left.numeric() && right.numeric() || left.same(right) {
		return expr, nil
	}
	// A visible heterogeneous PartialEq remains an ordinary protocol call.
	candidate, err := g.protocolMethod(left, "PartialEq", "eq", []ast.Expression{expr.Right}, expr)
	if err != nil {
		return nil, err
	}
	if candidate != nil {
		return expr, nil
	}
	if left.kind == kindFieldValue || right.kind == kindFieldValue {
		return expr, nil
	}
	if left.kind == kindInterface && (left.class != errorClass || isError(right, g.structs)) || right.kind == kindInterface && (right.class != errorClass || isError(left, g.structs)) {
		return expr, nil
	}
	return ast.Bool(expr.Operator == "!="), nil
}

// differentNumericMembers reports two numeric values held by different members
// of one operand's union, which are unequal whatever their values (spec
// 14.1.5). A value of no member type takes the member it would convert to.
func differentNumericMembers(left, right valType, lefts, rights []valType) bool {
	if !left.numeric() || !right.numeric() || left.same(right) {
		return false
	}
	return heldByOtherMember(left, right, lefts) || heldByOtherMember(right, left, rights)
}

func heldByOtherMember(held, value valType, members []valType) bool {
	if len(members) < 2 {
		return false
	}
	var target *valType
	for i, member := range members {
		if member.same(value) {
			return !member.same(held)
		}
		if primitiveWidening(value, member) && (target == nil || closerWidening(value, member, *target)) {
			target = &members[i]
		}
	}
	return target != nil && !target.same(held)
}
