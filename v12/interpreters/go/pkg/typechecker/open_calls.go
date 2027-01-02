package typechecker

import (
	"slices"
	"strconv"

	"able/interpreter-go/pkg/ast"
)

// A generic call whose type arguments come from unsuffixed literals alone,
// such as `box(1)`, is as open as they are: it takes the type that its
// surroundings need, however deep the literals stand (spec 7.1.4).

const receiverParameterPrefix = "$receiver"

// mentionsOpenLiteral reports a literal inside expr that has no type of its own.
func mentionsOpenLiteral(expr ast.Expression) bool {
	found := false
	ast.Walk(expr, func(node ast.Node) bool {
		if value, ok := node.(ast.Expression); ok && OpenLiteral(value) {
			found = true
		}
		return !found
	})
	return found
}

// MentionsFloatLiteral reports a float literal without a suffix inside expr.
func MentionsFloatLiteral(expr ast.Expression) bool {
	found := false
	ast.Walk(expr, func(node ast.Node) bool {
		literal, ok := node.(*ast.FloatLiteral)
		found = found || ok && literal.FloatType == nil
		return !found
	})
	return found
}

// PartlyTypedCall reports an open call with an argument that is not open.
func PartlyTypedCall(expr ast.Expression) bool {
	call, ok := expr.(*ast.FunctionCall)
	return ok && slices.ContainsFunc(call.Arguments, func(argument ast.Expression) bool {
		return !OpenLiteral(argument) && !OpenCallExpression(argument) || PartlyTypedCall(argument)
	})
}

// OpenCallExpression reports a call without written type arguments that such
// literals may have given its type, also as `call!` and `call!!`, a struct
// literal of that kind, a member of either, arithmetic on them, and a
// conditional or block that results in either.
func OpenCallExpression(expr ast.Expression) bool {
	switch value := expr.(type) {
	case *ast.StructLiteral:
		return value != nil && mentionsOpenLiteral(value)
	case *ast.IfExpression, *ast.MatchExpression, *ast.BlockExpression:
		return openBranch(value)
	case *ast.MemberAccessExpression:
		return !untypedNumericExpression(value.Object) && OpenReceiver(value.Object)
	case *ast.FunctionCall:
		return value != nil && literalRange(value) == nil && mentionsOpenLiteral(value)
	case *ast.BinaryExpression:
		return (value.Operator == "|>" || value.Operator == "|>>") && (OpenLiteral(value.Left) || OpenCallExpression(value.Left)) || OpenArithmetic(value)
	case *ast.UnaryExpression:
		return OpenArithmetic(value)
	case *ast.PropagationExpression:
		return OpenCallExpression(value.Expression)
	case *ast.UnwrapExpression:
		return OpenCallExpression(value.Expression)
	}
	return false
}

// openBranch reports a conditional or block with a result that is open.
func openBranch(expr ast.Expression) bool {
	open := func(branch ast.Expression) bool {
		result, _ := branchResult(branch)
		return result != nil && (OpenLiteral(result) || OpenCallExpression(result))
	}
	switch value := expr.(type) {
	case *ast.IfExpression:
		return value.ElseBody != nil && (open(value.IfBody) || open(value.ElseBody) ||
			slices.ContainsFunc(value.ElseIfClauses, func(clause *ast.ElseIfClause) bool { return open(clause.Body) }))
	case *ast.MatchExpression:
		return slices.ContainsFunc(value.Clauses, func(clause *ast.MatchClause) bool { return clause != nil && open(clause.Body) })
	case *ast.BlockExpression:
		return open(value)
	}
	return false
}

// openCallArgument reports an argument that is an open call whose result type
// depends on the type arguments that such literals may decide.
func (c *Checker) openCallArgument(expr ast.Expression) bool {
	if c.openCallScopes[expr] == nil {
		return false
	}
	for {
		switch value := expr.(type) {
		case *ast.PropagationExpression:
			expr = value.Expression
			continue
		case *ast.UnwrapExpression:
			expr = value.Expression
			continue
		case *ast.StructLiteral, *ast.MemberAccessExpression, *ast.BinaryExpression, *ast.IfExpression, *ast.MatchExpression, *ast.BlockExpression, *ast.UnaryExpression:
			return true
		case *ast.FunctionCall:
			if len(c.writtenTypeArguments(value.TypeArguments)) != 0 {
				return false
			}
			if member, ok := value.Callee.(*ast.MemberAccessExpression); ok && OpenReceiver(member.Object) {
				return true
			}
			callee, _ := c.infer.get(value.Callee)
			fn, ok := callee.(FunctionType)
			return ok && typeMentionsParameters(fn.Return, functionTypeParameterNames(fn))
		}
		return false
	}
}

// parameterOpen reports a type parameter in param that subst does not bind.
func (c *Checker) parameterOpen(param Type, subst map[string]Type) bool {
	for _, name := range typeParameterNames(param) {
		if bound := subst[name]; bound == nil || isUnknownType(bound) || isPendingIntegerLiteral(bound) {
			return true
		}
	}
	return false
}

// noteOpenExpression keeps the scope of an argument or receiver that may be
// checked again for the type that its surroundings turn out to need.
func (c *Checker) noteOpenExpression(env *Environment, expr ast.Expression) {
	if !OpenCallExpression(expr) {
		return
	}
	if c.openCallScopes == nil {
		c.openCallScopes = map[ast.Expression]*Environment{}
	}
	c.openCallScopes[expr] = env
}

// openCallAdopts reports whether the call expr has the type want when that is
// expected of it.
func (c *Checker) openCallAdopts(expr ast.Expression, want Type) bool {
	env := c.openCallScopes[expr]
	if env == nil || want == nil || isUnknownType(want) || c.typeUndetermined(want) {
		return false
	}
	// Each level of nested calls asks this, so the answers are kept.
	key := openCallTrial{env: env, expr: expr, want: formatType(want)}
	if adopts, asked := c.openCallTrials[key]; asked {
		return adopts
	}
	c.openCallTrials[key] = false // for the check of expr itself
	typ := c.trialTypeExpecting(env, expr, want)
	c.openCallTrials[key] = typ != nil && c.convertsInExpectedContext(typ, want)
	return c.openCallTrials[key]
}

type openCallTrial struct {
	env  *Environment
	expr ast.Expression
	want string
}

// adoptCallContext checks an open call again with the type its context needs.
func (c *Checker) adoptCallContext(expr ast.Expression, actual, expected Type) (Type, bool) {
	if c.openCallScopes[expr] == nil || c.convertsInExpectedContext(actual, expected) || !c.openCallAdopts(expr, expected) {
		return actual, false
	}
	_, typ := c.checkExpressionWithExpectedType(c.openCallScopes[expr], expr, expected)
	return typ, true
}

// adoptOpenCallSiblings applies the sibling rule to the open calls among array
// elements, map values or branch results: in `[wrap(1), wrap(n)]` the first one
// takes the type of the second.
func (c *Checker) adoptOpenCallSiblings(exprs []ast.Expression, types []Type) []Type {
	var shared Type
	open := false
	for i, expr := range exprs {
		if expr == nil || i >= len(types) || types[i] == nil || isUnknownType(types[i]) || OpenLiteral(expr) {
			continue
		}
		if c.openCallScopes[expr] != nil && !PartlyTypedCall(expr) {
			open = true
			continue
		}
		if shared != nil && !sameType(shared, types[i]) {
			return types
		}
		shared = types[i]
	}
	if !open || shared == nil {
		return types
	}
	adopted := slices.Clone(types)
	for i, expr := range exprs {
		if i < len(types) && c.openCallScopes[expr] != nil && !PartlyTypedCall(expr) {
			if typ, ok := c.adoptCallContext(expr, types[i], shared); ok {
				adopted[i] = typ
			}
		}
	}
	return adopted
}

// receiverForExpected is the type that the receiver of a member access would
// need for the access or call to have the expected type, when open literals
// decide the receiver's type: `box(1).same()` where a `Box u8` is expected
// needs a `Box u8`. It returns nil when nothing changes.
func (c *Checker) receiverForExpected(env *Environment, member *ast.MemberAccessExpression, call *ast.FunctionCall, result, expected Type) Type {
	object := member.Object
	if expected == nil || isUnknownType(expected) || typeMentionsUnknown(expected) || result == nil || isUnknownType(result) ||
		c.convertsInExpectedContext(typeWithoutLiteralMetadata(result), expected) || !OpenReceiver(object) {
		return nil
	}
	current, known := c.infer.get(object)
	if !known || c.typeUndetermined(current) {
		return nil
	}
	if untypedNumericExpression(object) {
		if want, ok := primitiveNumericTarget(c.numericLiteralContext(expected)); ok && c.literalCanAdopt(object, want, false) {
			return want
		}
		return nil
	}
	info, ok := structInfoFromType(typeWithoutLiteralMetadata(current))
	if !ok || len(info.args) == 0 {
		return nil
	}
	pattern, original := receiverPattern(current)
	if pattern == nil {
		return nil
	}
	spec := c.speculativeChecker()
	if spec.receiverChecks == nil {
		spec.receiverChecks = map[ast.Expression]receiverCheck{}
	}
	spec.receiverChecks[object] = receiverCheck{env: env, typ: pattern}
	var given Type
	if call == nil {
		_, given = spec.checkMemberAccessWithOptions(env, member, false)
	} else {
		_, callee := spec.checkMemberCallTarget(env, member, call)
		if fn, ok := callee.(FunctionType); ok {
			given = fn.Return
		}
	}
	if given == nil {
		return nil
	}
	subst := map[string]Type{}
	c.bindExpectedReturn(FunctionType{TypeParams: receiverParameters(original), Return: given}, call, subst, expected)
	changed := false
	for name, typ := range original {
		if bound := subst[name]; bound == nil || isUnknownType(bound) {
			subst[name] = typ
		} else {
			changed = changed || !sameType(bound, typ)
		}
	}
	if !changed {
		return nil
	}
	return substituteType(pattern, subst)
}

// OpenReceiver reports a receiver whose number types literals decide.
func OpenReceiver(expr ast.Expression) bool {
	switch expr.(type) {
	case *ast.ArrayLiteral, *ast.MapLiteral, *ast.StructLiteral:
		return mentionsOpenLiteral(expr)
	}
	return untypedNumericExpression(expr) || OpenCallExpression(expr)
}

// receiverPattern is typ with a parameter for each of its type arguments, and
// what they stand for.
func receiverPattern(typ Type) (Type, map[string]Type) {
	original := map[string]Type{}
	parameter := func(argument Type) Type {
		name := receiverParameterPrefix + strconv.Itoa(len(original))
		original[name] = argument
		return TypeParameterType{ParameterName: name}
	}
	switch value := typ.(type) {
	case ArrayType:
		return ArrayType{Element: parameter(value.Element)}, original
	case AppliedType:
		arguments := make([]Type, len(value.Arguments))
		for i, argument := range value.Arguments {
			arguments[i] = parameter(argument)
		}
		return AppliedType{Base: value.Base, Arguments: arguments}, original
	case StructInstanceType:
		if len(value.TypeArgs) == 0 {
			return nil, nil
		}
		arguments := make([]Type, len(value.TypeArgs))
		for i, argument := range value.TypeArgs {
			arguments[i] = parameter(argument)
		}
		return AppliedType{Base: StructType{StructName: value.StructName, Package: value.Package}, Arguments: arguments}, original
	}
	return nil, nil
}

func receiverParameters(original map[string]Type) []GenericParamSpec {
	var params []GenericParamSpec
	for name := range original {
		params = append(params, GenericParamSpec{Name: name})
	}
	return params
}

// retypeReceiver checks an open receiver again when the access or call failed or
// does not have the expected type, and keeps the result for the next check of
// it. It reports false, with nothing changed, when no type helps.
func (c *Checker) retypeReceiver(env *Environment, member *ast.MemberAccessExpression, call *ast.FunctionCall, diags []Diagnostic, result, expected Type) bool {
	open := expected == nil || isUnknownType(expected)
	misfit := !open && result != nil && !isUnknownType(result) && !c.convertsInExpectedContext(typeWithoutLiteralMetadata(result), expected)
	if c.retyping[member] || len(diags) == 0 && !misfit || !OpenReceiver(member.Object) {
		return false
	}
	if want := c.receiverForExpected(env, member, call, result, expected); want != nil && c.adoptReceiver(env, member, want) {
		return true
	}
	current, known := c.infer.get(member.Object)
	if !known || untypedNumericExpression(member.Object) {
		return false
	}
	// A method that builds its result from the receiver's elements, as
	// `[1, 2].map { x => x + 1 }` does, relates the two types only through them.
	// A typed argument does so too: `box(1).put(box(n))`.
	numbers := numberTypesIn(expected, nil)
	if call != nil {
		for _, argument := range call.Arguments {
			if typ, known := c.infer.get(argument); known {
				numbers = numberTypesIn(typ, numbers)
			}
		}
	}
	for _, number := range numbers {
		want := withDefaultNumbersAs(current, number)
		if want == nil || sameType(want, current) {
			continue
		}
		spec := c.speculativeChecker()
		saved := saveCallAnnotations(member)
		if call != nil {
			saved = saveCallAnnotations(call)
		}
		fits := spec.adoptReceiver(env, member, want)
		if fits {
			var trialDiags []Diagnostic
			var typ Type
			spec.retyping = map[*ast.MemberAccessExpression]bool{member: true}
			if call != nil {
				trialDiags, typ = spec.checkFunctionCallExpressionWithExpectedReturn(env, call, expected)
			} else {
				trialDiags, typ = spec.checkMemberAccessWithOptions(env, member, false)
			}
			fits = len(trialDiags) == 0 && (open || c.convertsInExpectedContext(typ, expected))
		}
		saved.restore()
		if fits {
			return c.adoptReceiver(env, member, want)
		}
	}
	return false
}

// retypingOnce keeps the next check of the access from asking for another type.
func (c *Checker) retypingOnce(member *ast.MemberAccessExpression) func() {
	if c.retyping == nil {
		c.retyping = map[*ast.MemberAccessExpression]bool{}
	}
	c.retyping[member] = true
	return func() { delete(c.retyping, member) }
}

// adoptReceiver checks the receiver for the type want and keeps the result. When
// the receiver cannot have that type it is checked as before.
func (c *Checker) adoptReceiver(env *Environment, member *ast.MemberAccessExpression, want Type) bool {
	object := member.Object
	diags, typ := c.checkExpressionWithExpectedType(env, object, want)
	if len(diags) != 0 || !c.convertsInExpectedContext(typ, want) {
		ast.Walk(object, func(node ast.Node) bool {
			if access, ok := node.(*ast.MemberAccessExpression); ok {
				delete(c.literalTypes, access.Member)
			}
			return true
		})
		c.checkExpression(env, object)
		return false
	}
	if c.receiverChecks == nil {
		c.receiverChecks = map[ast.Expression]receiverCheck{}
	}
	c.receiverChecks[object] = receiverCheck{env: env, diags: diags, typ: typ}
	if c.literalTypes != nil {
		c.literalTypes[member.Member] = LiteralType{File: c.nodeOrigins[member.Member], Type: want}
	}
	return true
}

// numberTypesIn lists the number types among the type arguments of typ.
func numberTypesIn(typ Type, found []Type) []Type {
	if typ == nil {
		return found
	}
	if number, ok := primitiveNumericTarget(typ); ok {
		if !slices.ContainsFunc(found, func(have Type) bool { return sameType(have, number) }) {
			found = append(found, number)
		}
		return found
	}
	if members := expectedMembers(typ); members != nil {
		for _, member := range members {
			found = numberTypesIn(member, found)
		}
		return found
	}
	if info, ok := structInfoFromType(typ); ok {
		for _, argument := range info.args {
			found = numberTypesIn(argument, found)
		}
	}
	return found
}

// withDefaultNumbersAs is typ with number for each type that an unsuffixed
// literal has by default, or nil for a type without such parts.
func withDefaultNumbersAs(typ, number Type) Type {
	if current, ok := primitiveNumericTarget(typ); ok {
		if _, floating := number.(FloatType); sameType(current, IntegerType{Suffix: "i32"}) || floating && sameType(current, FloatType{Suffix: "f64"}) {
			return number
		}
		return typ
	}
	if nullable, ok := typ.(NullableType); ok {
		return NullableType{Inner: withDefaultNumbersAs(nullable.Inner, number)}
	}
	pattern, original := receiverPattern(typ)
	if pattern == nil {
		return typ
	}
	for name, argument := range original {
		original[name] = withDefaultNumbersAs(argument, number)
	}
	return substituteType(pattern, original)
}

// matchingMember is the one member of an expected union, option or result that
// a call with the declared result can give: for `Box T` where a `?(Box u8)` is
// expected, the `Box u8`. Any other expectation is returned as it is.
func matchingMember(result, expected Type) Type {
	name := nominalBaseName(result)
	if name == "" || expected == nil || nominalBaseName(expected) == name {
		return expected
	}
	var found Type
	for _, member := range expectedMembers(expected) {
		if nominalBaseName(member) == name {
			if found != nil {
				return expected
			}
			found = member
		}
	}
	if found == nil {
		return expected
	}
	return found
}
