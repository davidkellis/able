package graal

import (
	"slices"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/typechecker"
)

// A generic call whose type arguments come from unsuffixed literals alone,
// such as `box(1)`, takes the type that its surroundings need (spec 7.1.4).

// openCallArguments lists the arguments that are such calls. One with a typed
// value among its own arguments comes first: that value decides for the others,
// and a float literal for whole numbers.
func openCallArguments(args []ast.Expression) []int {
	var typed, floats, others []int
	for i, arg := range args {
		if !typechecker.OpenCallExpression(arg) {
			continue
		}
		switch {
		case typechecker.PartlyTypedCall(arg):
			typed = append(typed, i)
		case typechecker.MentionsFloatLiteral(arg):
			floats = append(floats, i)
		default:
			others = append(others, i)
		}
	}
	return slices.Concat(typed, floats, others)
}

// bindExpectedReturn binds the type parameters that the call's expected type
// determines. It returns bound itself when the two do not relate.
func (g *gen) bindExpectedReturn(tmpl *fnSig, bound map[string]valType, params map[string]bool) map[string]valType {
	candidate := copyEnv(bound)
	defer currentTypes().activate()
	structs, ifaces := g.structs, g.ifaces
	if tmpl.home != nil {
		tmpl.home.types.activate()
		structs, ifaces = tmpl.home.structs, tmpl.home.ifaces
	}
	if bindTypeExpr(tmpl.fn.ReturnType, g.liftedHint(tmpl, bound), candidate, params, structs, ifaces, nil) == nil {
		return candidate
	}
	candidate = copyEnv(bound)
	if g.bindThroughExpectedInterface(tmpl, g.hint, candidate, params, structs, ifaces) {
		return candidate
	}
	if !comparisonOutcome(g.hint) {
		return bound
	}
	// A union expectation binds through the one member the result type can match
	// (`HashMap.new()` expecting `HashMap K V | String`).
	var matched map[string]valType
	for _, member := range patternAlternatives(g.hint) {
		attempt := copyEnv(bound)
		if member.kind != kindNil && bindTypeExpr(tmpl.fn.ReturnType, member, attempt, params, structs, ifaces, nil) == nil {
			if matched != nil {
				return bound
			}
			matched = attempt
		}
	}
	if matched == nil {
		return bound
	}
	return matched
}

// awaitsFloatLiteral reports an open call whose type a plain float literal beside
// it decides, as in `pick(1.5, box(2).get())`.
func (g *gen) awaitsFloatLiteral(tmpl *fnSig, args []ast.Expression, index int, bound map[string]valType, params map[string]bool) bool {
	if index >= len(tmpl.fn.Params) || typechecker.PartlyTypedCall(args[index]) || !slices.ContainsFunc(args, typechecker.UntypedFloatExpression) {
		return false
	}
	if g.hinted && tmpl.fn.ReturnType != nil {
		bound = g.bindExpectedReturn(tmpl, bound, params)
	}
	_, err := g.fixedGenericParameter(tmpl, index, bound)
	return err != nil
}

// inferOpenCallArgument is the type of an open call given as argument index:
// the one its parameter has, also when only the expected type of the outer
// call says what that is.
func (g *gen) inferOpenCallArgument(tmpl *fnSig, arg ast.Expression, index int, bound, fixed map[string]valType, params map[string]bool) (valType, error) {
	if g.hinted && tmpl.fn.ReturnType != nil && index < len(tmpl.fn.Params) {
		if _, err := g.fixedGenericParameter(tmpl, index, bound); err != nil {
			candidate := g.bindExpectedReturn(tmpl, bound, params)
			if want, err := g.fixedGenericParameter(tmpl, index, candidate); err == nil {
				if typ, err := g.inferGenericArgument(tmpl, arg, index, candidate, fixed); err == nil && g.assignable(typ, want) {
					return typ, nil
				}
			}
		}
	}
	return g.inferGenericArgument(tmpl, arg, index, bound, fixed)
}

// openOperandType is the type of an operand that is an open call, `id(1)` in
// `n + id(1)`: like a literal it takes the other operand's number type.
func (g *gen) openOperandType(operand ast.Expression, typ, other valType) valType {
	if typ.same(other) || !typechecker.OpenCallExpression(operand) {
		return typ
	}
	taken, err := g.inferReceiverExpected(operand, other)
	if err != nil || !taken.same(other) {
		return typ
	}
	g.wantType(operand, other)
	return other
}

func (g *gen) wantType(expr ast.Expression, typ valType) {
	if g.wantedTypes == nil {
		g.wantedTypes = map[ast.Expression]valType{}
	}
	if known, ok := g.wantedTypes[expr]; !ok || !known.same(typ) {
		g.wantedChanges++
	}
	g.wantedTypes[expr] = typ
}

// adoptOpenCallSiblings gives the open calls among array elements, map values or
// branch results the type of the others: `[wrap(1), wrap(n)]`.
func (g *gen) adoptOpenCallSiblings(siblings []ast.Expression, types []valType) {
	open := func(expr ast.Expression) bool {
		return typechecker.OpenCallExpression(expr) && !typechecker.PartlyTypedCall(expr)
	}
	var shared *valType
	var calls []int
	for i, expr := range siblings {
		if expr == nil || types[i].kind == kindNever || typechecker.OpenLiteral(expr) {
			continue
		}
		if open(expr) {
			calls = append(calls, i)
			continue
		}
		if shared != nil && !shared.same(types[i]) {
			return
		}
		shared = &types[i]
	}
	if shared == nil {
		return
	}
	for _, i := range calls {
		types[i] = g.openOperandType(siblings[i], types[i], *shared)
	}
}

// Receivers. In `e: Array u8 := [1, 2].filter { x => x > 1 }` the literals of
// the receiver take the type with which the call has the expected one. The
// checker notes it at the member's name; run-time code finds it here.

// inWantedType is the context of a receiver whose type its call decided. It
// also notes the type for expr's own receiver.
func (g *gen) inWantedType(expr ast.Expression) func() {
	hint, hinted := g.hint, g.hinted
	if want, ok := g.wantedTypes[expr]; ok {
		g.hint, g.hinted = want, true
	}
	switch node := expr.(type) {
	case *ast.FunctionCall:
		if member, ok := node.Callee.(*ast.MemberAccessExpression); ok {
			g.noteWantedReceiver(expr, member)
		}
	case *ast.MemberAccessExpression:
		g.noteWantedReceiver(expr, node)
	}
	return func() { g.hint, g.hinted = hint, hinted }
}

func (g *gen) noteWantedReceiver(expr ast.Expression, member *ast.MemberAccessExpression) {
	name, ok := member.Member.(*ast.Identifier)
	if !ok {
		return
	}
	if _, found := g.wantedTypes[member.Object]; found {
		return
	}
	if g.wantedNoted == nil {
		g.wantedNoted = map[wantedContext]bool{}
	}
	if !g.inDynamicRealm() {
		if want, ok := g.checkedNameType(name); ok {
			g.wantType(member.Object, want)
			return
		}
	}
	if !g.hinted && !g.inDynamicRealm() || !typechecker.OpenReceiver(member.Object) {
		return
	}
	context := wantedContext{member: member, hint: g.valueContextKey()}
	if g.wantedNoted[context] {
		return
	}
	g.wantedNoted[context] = true
	g.findWantedReceiver(expr, member)
}

// wantedContext is an access in one context that has been looked at.
type wantedContext struct {
	member *ast.MemberAccessExpression
	hint   string
}

// findWantedReceiver tries the number types of the expected type and of typed
// arguments in place of
// the ones that literals have by default.
func (g *gen) findWantedReceiver(expr ast.Expression, member *ast.MemberAccessExpression) {
	hint, hinted := g.hint, g.hinted
	fits := func() bool {
		typ, err := g.inferType(expr)
		return err == nil && (!hinted || g.assignable(typ, hint))
	}
	if fits() {
		return
	}
	var numbers []valType
	if hinted {
		numbers = g.numberTypesIn(hint, nil)
	}
	if call, ok := expr.(*ast.FunctionCall); ok {
		for _, argument := range call.Arguments {
			leave := g.withoutValueContext()
			if typ, err := g.inferType(argument); err == nil {
				numbers = g.numberTypesIn(typ, numbers)
			}
			leave()
		}
	}
	if len(numbers) == 0 {
		return
	}
	leave := g.withoutValueContext()
	current, err := g.inferType(member.Object)
	leave()
	if err != nil {
		return
	}
	for _, number := range numbers {
		want, ok := g.withDefaultNumbersAs(current, number)
		if !ok || want.same(current) {
			continue
		}
		g.wantType(member.Object, want)
		if typ, err := g.inferType(member.Object); err == nil && g.assignable(typ, want) && fits() {
			return
		}
		delete(g.wantedTypes, member.Object)
	}
}

// structApplication is the layout and the type arguments of a generic struct type.
func (g *gen) structApplication(typ valType) (*structLayout, []valType) {
	if typ.kind != kindStruct {
		return nil, nil
	}
	for _, layout := range g.structs {
		if layout.className == typ.class {
			return layout, nominalArguments(typ, layout)
		}
		if layout.template != nil {
			if spec := layout.template.specs[typ.class]; spec != nil {
				return spec, nominalArguments(typ, spec)
			}
		}
	}
	for _, template := range structTemplates {
		if spec := template.specs[typ.class]; spec != nil {
			return spec, nominalArguments(typ, spec)
		}
	}
	return nil, nil
}

func (g *gen) numberTypesIn(typ valType, found []valType) []valType {
	if typ.numeric() {
		if !slices.ContainsFunc(found, typ.same) {
			found = append(found, typ)
		}
		return found
	}
	if typ.elem != nil {
		return g.numberTypesIn(*typ.elem, found)
	}
	for _, member := range typ.variants {
		found = g.numberTypesIn(member, found)
	}
	_, arguments := g.structApplication(typ)
	for _, argument := range arguments {
		found = g.numberTypesIn(argument, found)
	}
	return found
}

// withDefaultNumbersAs is typ with number for each type that an unsuffixed
// literal has by default.
func (g *gen) withDefaultNumbersAs(typ, number valType) (valType, bool) {
	if typ.numeric() {
		if typ.same(integerType(32, false)) || number.floating() && typ.kind == kindDouble {
			return number, true
		}
		return typ, true
	}
	if typ.elem != nil {
		elem, ok := g.withDefaultNumbersAs(*typ.elem, number)
		if elem.same(*typ.elem) {
			return typ, ok
		}
		if typ.kind == kindArray {
			return arrayType(elem), ok
		}
		return outcomeType(typ.kind, elem), ok && (typ.kind == kindOption || typ.kind == kindResult)
	}
	layout, arguments := g.structApplication(typ)
	if layout == nil || len(arguments) == 0 {
		return typ, true
	}
	for i, argument := range arguments {
		var ok bool
		if arguments[i], ok = g.withDefaultNumbersAs(argument, number); !ok {
			return valType{}, false
		}
	}
	changed, err := instantiateStruct(layout.template, arguments, g.structs, g.ifaces)
	if err != nil {
		return valType{}, false
	}
	return valType{kind: kindStruct, class: changed.className, arguments: arguments}, true
}
