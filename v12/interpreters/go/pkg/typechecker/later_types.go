package typechecker

import (
	"fmt"
	"maps"
	"math/big"
	"slices"

	"able/interpreter-go/pkg/ast"
)

// Types that another place than the value's own says (spec 7.2.2, 5.1.2):
//
//	fn adder(a: i32) { { b => a + b } }
//	adder(3)(4)
//
// Where the literal stands nothing says what b is. Its function type then
// remembers the literal (openSource). A call of such a value, or a place that
// expects a function with known parameters, notes their types here. The module
// is checked again with the types found, until a check finds no others. The
// first use decides; a number literal without a suffix only if no other does.

// maxLaterRounds limits the checks of one module: each finds at least one type,
// and a function that returns functions needs one for each level.
const maxLaterRounds = 24

// openSource is an expression whose function type has parameters without a type,
// in the instance of the function around it that context names.
type openSource struct {
	node    ast.Node
	context string
	from    int // the first parameter that the function still has; zero in a key
}

type laterKey struct {
	source openSource
	index  int
}

type laterType struct {
	typ Type
	// weak is a type that only number literals without a suffix gave.
	weak     bool
	decided  bool // the body was looked through for the number type it needs
	literals []ast.Expression
}

type laterTypes struct {
	found map[laterKey]*laterType
	// deferred has the locals that only uses in lambdas and tasks can decide
	// (spec 5.1.2).
	deferred map[openSource]bool
	// decided has the types of those whose uses there came before the one that
	// decided: the next check knows the type when it meets them.
	decided map[openSource]Type
	changed bool
}

func newLaterTypes() *laterTypes {
	return &laterTypes{found: map[laterKey]*laterType{}, deferred: map[openSource]bool{}, decided: map[openSource]Type{}}
}

// noteLater notes that parameter index of source takes a value of type typ. arg
// is the value, or nil.
func (c *Checker) noteLater(source openSource, index int, typ Type, arg ast.Expression) {
	if c.later == nil || c.tentative || c.untyped != nil && c.untyped.trial || c.keepsLoadedTypes(source.node, source.context) {
		return
	}
	if c.oneCallsBody && c.boundParams == nil && typeMentionsParameters(typ, map[string]bool{anyParameter: true}) {
		return // a type parameter of the function called, which means nothing at the call
	}
	weak := arg != nil && untypedNumericExpression(arg)
	typ = settleInferredReturn(typ)
	if typ == nil || isNilType(typ) || containsUnknownType(typ) || typeMentionsUnknown(typ) || c.typeUndetermined(typ) {
		return
	}
	key := laterKey{source, index}
	known := c.later.found[key]
	switch {
	case known == nil:
		known = &laterType{typ: typ, weak: weak}
		c.later.found[key] = known
		c.later.changed = true
	case known.weak && !weak && takesNumber(typ):
		*known = laterType{typ: typ}
		c.later.changed = true
	}
	if weak && !slices.Contains(known.literals, arg) {
		known.literals = append(known.literals, arg)
	}
}

// countDeferredUses has the uses of a local in lambdas and tasks count in the
// next check of the module: no other use says what it holds.
func (c *Checker) countDeferredUses(node ast.Node) {
	if c.later == nil || c.tentative || c.untyped != nil && c.untyped.trial {
		return
	}
	if source := (openSource{node: node, context: c.context}); !c.later.deferred[source] {
		c.later.deferred[source] = true
		c.later.changed = true
	}
}

func (c *Checker) decideLocal(node ast.Node, typ Type) {
	if c.later == nil || c.tentative || c.untyped != nil && c.untyped.trial {
		return
	}
	if source := (openSource{node: node, context: c.context}); c.later.decided[source] == nil {
		c.later.decided[source] = typeWithoutLiteralMetadata(typ)
		c.later.changed = true
	}
}

func (c *Checker) decidedLocal(node ast.Node) Type {
	if c.later == nil {
		return nil
	}
	if typ := c.later.decided[openSource{node: node, context: c.context}]; typ != nil {
		return typ
	}
	if c.siteContext == "" {
		return nil
	}
	return c.later.decided[openSource{node: node, context: c.siteContext}]
}

func (c *Checker) countsDeferredUses(node ast.Node) bool {
	return c.later != nil && (c.later.deferred[openSource{node: node, context: c.context}] || c.siteContext != "" && c.later.deferred[openSource{node: node, context: c.siteContext}])
}

// takesNumber reports a type that a number literal without a suffix may have.
func takesNumber(typ Type) bool {
	switch typ := typ.(type) {
	case NullableType:
		return takesNumber(typ.Inner)
	case UnionLiteralType:
		return slices.ContainsFunc(typ.Members, takesNumber)
	case AliasType:
		return takesNumber(typ.Target)
	}
	_, numeric := primitiveNumericTarget(typ)
	return numeric
}

// laterType is what was noted for parameter index of the function literal or
// partial call at node.
func (c *Checker) laterType(node ast.Node, index int) *laterType {
	if c.later == nil || len(c.later.found) == 0 {
		return nil
	}
	if found := c.later.found[laterKey{openSource{node: node, context: c.context}, index}]; found != nil {
		return found
	}
	if c.siteContext == "" {
		return nil
	}
	// The types of the instance were open when the use was seen.
	found := c.later.found[laterKey{openSource{node: node, context: c.siteContext}, index}]
	if found != nil {
		c.later.found[laterKey{openSource{node: node, context: c.context}, index}] = found
	}
	return found
}

// openSourceOf is the source for an expression checked here.
func (c *Checker) openSourceOf(node ast.Node) []openSource {
	if c.later == nil {
		return nil
	}
	return []openSource{{node: node, context: c.context}}
}

// noteFunctionUse notes the types of the parameters that a function value with
// open ones is called with, or that its place expects.
func (c *Checker) noteFunctionUse(typ Type, params []Type, args []ast.Expression) {
	fn, ok := typ.(FunctionType)
	if !ok || len(fn.open) == 0 || len(params) > len(fn.Params) {
		return
	}
	for i, param := range params {
		if !isUnknownType(fn.Params[i]) && fn.Params[i] != nil {
			continue
		}
		var arg ast.Expression
		if i < len(args) {
			arg = args[i]
		}
		for _, source := range fn.open {
			from := source.from
			source.from = 0
			c.noteLater(source, from+i, param, arg)
		}
	}
}

// noteExpectedFunctions does so for arguments and the parameters they are for.
func (c *Checker) noteExpectedFunctions(types, params []Type) {
	for i, typ := range types {
		if i < len(params) {
			c.noteExpectedFunction(typ, params[i])
		}
	}
}

func (c *Checker) noteExpectedFunction(typ, expected Type) {
	if fn, ok := typ.(FunctionType); ok && len(fn.open) != 0 && expected != nil {
		if want, ok := callableContext(expected); ok && len(want.Params) == len(fn.Params) {
			c.noteFunctionUse(fn, want.Params, nil)
		}
	}
}

// joinOpenFunctions is the one function type of two functions of which the
// literal of one has no types yet.
func joinOpenFunctions(a, b Type) (Type, bool) {
	left, ok := a.(FunctionType)
	right, both := b.(FunctionType)
	if !ok || !both || len(left.Params) != len(right.Params) || len(left.open) == 0 && len(right.open) == 0 || len(left.TypeParams)+len(right.TypeParams) != 0 {
		return nil, false
	}
	joined := FunctionType{Params: slices.Clone(left.Params), Return: UnknownType{}}
	for i, param := range right.Params {
		switch {
		case param == nil || isUnknownType(param):
		case joined.Params[i] == nil || isUnknownType(joined.Params[i]):
			joined.Params[i] = param
		case !sameType(joined.Params[i], param):
			return nil, false
		}
	}
	if left.Return != nil && right.Return != nil && !isUnknownType(left.Return) && sameType(left.Return, right.Return) {
		joined.Return = left.Return
	}
	joined.open = slices.Clone(left.open)
	for _, source := range right.open {
		if !slices.Contains(joined.open, source) {
			joined.open = append(joined.open, source)
		}
	}
	return joined, true
}

// noteSiblingFunctions gives the open functions among types that meet in one
// place, such as the branches of an `if`, the parameter types of the others.
func (c *Checker) noteSiblingFunctions(types []Type) {
	for i, typ := range types {
		if fn, ok := typ.(FunctionType); ok && len(fn.open) != 0 {
			for j, other := range types {
				if known, ok := other.(FunctionType); ok && i != j && len(known.Params) == len(fn.Params) && len(known.TypeParams) == 0 {
					c.noteFunctionUse(fn, known.Params, nil)
				}
			}
		}
	}
}

// withoutFirst is where the types of the parameters come from that a call with
// given arguments leaves out.
func withoutFirst(open []openSource, given int) []openSource {
	rest := slices.Clone(open)
	for i := range rest {
		rest[i].from += given
	}
	return rest
}

func openFunctionType(typ Type) bool {
	fn, ok := typ.(FunctionType)
	return ok && len(fn.open) != 0
}

// laterParameter is the type noted for an untyped parameter of a literal. What
// only number literals said is the number type that the body needs, as in a call
// of a literal that has a name (open_lambda_numbers.go).
func (c *Checker) laterParameter(env *Environment, lambda *ast.LambdaExpression, index int) Type {
	found := c.laterType(lambda, index)
	if found == nil {
		return nil
	}
	if !found.weak || found.decided {
		return found.typ
	}
	trial := FunctionType{Params: make([]Type, len(lambda.Params)), Return: UnknownType{}}
	open := map[int]*openNumber{}
	for i := range lambda.Params {
		trial.Params[i] = UnknownType{}
		later := c.laterType(lambda, i)
		if later == nil {
			continue
		}
		trial.Params[i] = later.typ
		if later.weak && !later.decided {
			later.decided = true
			number := &openNumber{}
			switch typ := later.typ.(type) {
			case IntegerType:
				typ.Literal, typ.open = new(big.Int), number
				trial.Params[i], open[i] = typ, number
			case FloatType:
				typ.open = number
				trial.Params[i], open[i] = typ, number
			}
		}
	}
	spec := c.speculativeChecker()
	saved := saveCallAnnotations(lambda)
	spec.checkLambdaExpressionWithExpectedType(env, lambda, &trial)
	saved.restore()
	for i, number := range open {
		later := c.laterType(lambda, i)
		if number.needed == nil {
			continue
		}
		if _, numeric := primitiveNumericTarget(number.needed); numeric && !slices.ContainsFunc(later.literals, func(literal ast.Expression) bool {
			misfit, _ := untypedLiteralFit(literal, number.needed)
			return misfit != nil
		}) {
			later.typ = number.needed
		}
	}
	return found.typ
}

// functionContext names an instance of a function without parameter types, in
// which its literals have types of their own.
func functionContext(node ast.Node, types string) string { return fmt.Sprintf("%p %s", node, types) }

// CheckModule performs typechecking on a module AST and returns diagnostics.
func (c *Checker) CheckModule(module *ast.Module) ([]Diagnostic, error) {
	c.later = newLaterTypes()
	// Kept from one check to the next, which then tells the type arguments that
	// the last one inferred from the written ones.
	c.inferredTypeLabels = make(map[ast.TypeExpression]Type)
	instances := map[untypedCall]bool{}
	if c.untyped != nil {
		for call := range c.untyped.instances {
			instances[call] = true
		}
	}
	literals := maps.Clone(c.genericLiterals.fits)
	for round := 1; ; round++ {
		c.later.changed = false
		diags, err := c.checkModuleOnce(module)
		if err != nil || !c.later.changed || round == maxLaterRounds {
			return diags, err
		}
		clear(c.untyped.calls)
		clear(c.untyped.placed)
		clear(c.untyped.genericChecks)
		maps.DeleteFunc(c.untyped.instances, func(call untypedCall, _ *UntypedInstance) bool { return !instances[call] })
		clear(c.genericLiterals.fits)
		for def, fits := range literals {
			c.genericLiterals.fits[def] = maps.Clone(fits)
		}
	}
}

// untypedPartialCall gives a partial call of a function without parameter types
// (`add(2)` for `fn add(a, b) { a + b }`) the types of the missing arguments that
// its place or a use of it says, and the result that the body has with them.
func (c *Checker) untypedPartialCall(env *Environment, call *ast.FunctionCall, callee, partial FunctionType, given []Type, expected Type) ([]Diagnostic, FunctionType) {
	def := callee.Definition
	if def == nil || !slices.ContainsFunc(partial.Params, isUnknownType) {
		return nil, partial
	}
	partial.Params = slices.Clone(partial.Params)
	want, _ := callableContext(expected)
	for i, param := range partial.Params {
		if !isUnknownType(param) {
			continue
		}
		if len(want.Params) == len(partial.Params) && c.closedType(want.Params[i]) {
			partial.Params[i] = want.Params[i]
		} else if later := c.laterType(call, i); later != nil {
			partial.Params[i] = later.typ
		}
	}
	if slices.ContainsFunc(partial.Params, isUnknownType) {
		partial.open = c.openSourceOf(call)
		return nil, partial
	}
	diags, result := c.checkUntypedCall(env, call, def, callee.Params, append(slices.Clone(given), partial.Params...), partial.Return)
	partial.Return = result
	if name := calleeName(call); name != nil && c.literalTypes != nil && !containsUnknownType(partial) {
		c.literalTypes[name] = LiteralType{File: c.nodeOrigins[name], Type: FunctionType{Params: partial.Params, Return: partial.Return}} // for the compiler
	}
	return diags, partial
}

func calleeName(call *ast.FunctionCall) *ast.Identifier {
	switch callee := call.Callee.(type) {
	case *ast.Identifier:
		return callee
	case *ast.MemberAccessExpression:
		name, _ := callee.Member.(*ast.Identifier)
		return name
	}
	return nil
}
