package typechecker

import (
	"fmt"
	"slices"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// inferBoundArguments completes the type arguments of a call that only its
// bounds mention (spec 7.1.4): in `fn take<C, V>(c: C) -> V where C: Source V`,
// V comes from the one way in which the type of C is a `Source`. The interface
// arguments that a qualified call such as `Mul.mul(v, 2_i64)` leaves out, here
// Output, are such arguments too. final says that no other evidence follows.
func (c *Checker) inferBoundArguments(fn FunctionType, call *ast.FunctionCall, subst map[string]Type, final bool) {
	if len(fn.TypeParams) == 0 || len(fn.Obligations) == 0 {
		return
	}
	for range fn.TypeParams { // one bound may complete the subject of another
		if !c.inferFromBounds(fn, call, subst, final) {
			return
		}
	}
}

func (c *Checker) inferFromBounds(fn FunctionType, call *ast.FunctionCall, subst map[string]Type, final bool) bool {
	changed := false
	for _, obligation := range fn.Obligations {
		subject, ok := obligation.Subject.(TypeParameterType)
		if !ok {
			continue
		}
		actual := subst[subject.ParameterName]
		if actual == nil || isUnknownType(actual) ||
			!final && isPendingIntegerLiteral(actual) && subject.ParameterName != fn.receiverParam {
			continue
		}
		undetermined := map[string]bool{}
		for _, parameter := range fn.TypeParams {
			bound := subst[parameter.Name]
			if parameter.Name != subject.ParameterName && (bound == nil || isUnknownType(bound) || isPendingIntegerLiteral(bound) || openLambdaResult(fn, call, parameter.Name) != nil) {
				undetermined[parameter.Name] = true
			}
		}
		declared, solutions := c.boundSolutions(obligation, actual, subst, undetermined)
		var fitting []map[string]Type
		for _, solution := range solutions {
			found := map[string]Type{}
			for i, argument := range declared {
				if i < len(solution) && typeMentionsParameters(argument, undetermined) {
					c.inferTypeArguments(argument, solution[i], found, nil, -1)
				}
			}
			if len(solutions) == 1 || c.literalsFit(fn, call, found) {
				fitting = append(fitting, found)
			}
		}
		if len(fitting) != 1 {
			continue
		}
		found := fitting[0]
		for name, typ := range found {
			if result := openLambdaResult(fn, call, name); result != nil && !c.literalCanAdopt(result, typ, false) {
				continue
			}
			if undetermined[name] && !isUnknownType(typ) && !(isPendingIntegerLiteral(subst[name]) && !isNumericType(typ)) {
				subst[name] = typ
				changed = true
			}
		}
	}
	return changed
}

// openLambdaResult is the collection literal without a type of its own that a
// lambda argument returns, `{ => [3] }`, when it alone gives the type parameter
// called name.
func openLambdaResult(fn FunctionType, call *ast.FunctionCall, name string) ast.Expression {
	if call == nil || len(call.Arguments) > len(fn.Params) {
		return nil
	}
	var result ast.Expression
	for i, arg := range call.Arguments {
		if !typeMentionsParameters(fn.Params[i], map[string]bool{name: true}) {
			continue
		}
		lambda, literal := arg.(*ast.LambdaExpression)
		function, callable := fn.Params[i].(FunctionType)
		if !literal || !callable || result != nil || lambda.ReturnType != nil {
			return nil
		}
		returned, direct := function.Return.(TypeParameterType)
		if !direct || returned.ParameterName != name {
			return nil
		}
		result = lastExpression(lambda.Body)
		if result == nil || !openCollection(result) {
			return nil
		}
	}
	return result
}

// lastExpression is the expression that gives a block its value.
func lastExpression(expr ast.Expression) ast.Expression {
	for {
		block, ok := expr.(*ast.BlockExpression)
		if !ok {
			return expr
		}
		if len(block.Body) == 0 {
			return nil
		}
		if expr, ok = block.Body[len(block.Body)-1].(ast.Expression); !ok {
			return nil
		}
	}
}

// literalsFit reports whether the arguments that are literals without a type of
// their own can have the types that found gives their parameters: of a `Codec
// String` and a `Codec (Array i64)`, `put(c, [1, 2])` means the second.
func (c *Checker) literalsFit(fn FunctionType, call *ast.FunctionCall, found map[string]Type) bool {
	if call == nil {
		return false
	}
	decided := false
	for name, want := range found {
		if result := openLambdaResult(fn, call, name); result != nil {
			if !c.literalCanAdopt(result, want, false) {
				return false
			}
			decided = true
		}
	}
	for i, arg := range call.Arguments {
		param, ok := Type(nil), i < len(fn.Params)
		if ok {
			param, ok = fn.Params[i].(TypeParameterType)
		}
		if !ok {
			continue
		}
		want := found[param.(TypeParameterType).ParameterName]
		if want == nil || !openCollection(arg) && !untypedNumericExpression(arg) {
			continue
		}
		if !c.literalCanAdopt(arg, want, false) {
			return false
		}
		decided = true
	}
	return decided
}

// boundSolutions lists the arguments with which the subject of a bound has the
// interface that the bound names, where they agree with those already known. It
// returns none for a bound that mentions no undetermined parameter.
func (c *Checker) boundSolutions(obligation ConstraintObligation, subject Type, subst map[string]Type, undetermined map[string]bool) (declared []Type, solutions [][]Type) {
	res := c.resolveConstraintInterfaceType(obligation.Constraint)
	if res.err != "" || !slices.ContainsFunc(res.args, func(argument Type) bool { return typeMentionsParameters(argument, undetermined) }) {
		return nil, nil
	}
	// What is still open is Unknown while an implementation is sought.
	bound := cloneTypeMap(subst)
	if bound == nil {
		bound = map[string]Type{}
	}
	for name := range undetermined {
		bound[name] = UnknownType{}
	}
	return res.args, c.interfaceApplications(typeWithoutLiteralMetadata(subject), res.iface, substituteTypes(res.args, bound))
}

// interfaceApplications lists the arguments with which subject has iface, by
// its own bounds, as an interface value, or by a visible implementation,
// also one for an interface derived from iface.
func (c *Checker) interfaceApplications(subject Type, iface InterfaceType, known []Type) [][]Type {
	selecting := c.callUsing // proofs made here choose nothing
	c.callUsing = nil
	defer func() { c.callUsing = selecting }()
	var found [][]Type
	add := func(args []Type) {
		if interfaceArgsCompatible(args, known) && !slices.ContainsFunc(found, func(other []Type) bool { return sameTypes(other, args) }) {
			found = append(found, args)
		}
	}
	if parameter, ok := subject.(TypeParameterType); ok {
		for _, bound := range c.typeParamConstraints(parameter.ParameterName) {
			if res := c.resolveConstraintInterfaceType(bound); res.err == "" {
				visitInterfaceApplications(res.iface, res.args, subject, iface.InterfaceName, 0, add)
			}
		}
	}
	if have, args, ok := interfaceFromType(subject); ok {
		visitInterfaceApplications(have, args, subject, iface.InterfaceName, 0, add)
	}
	if future, ok := subject.(FutureType); ok && iface.InterfaceName == "Awaitable" {
		add([]Type{futureOutcome(future.Result)}) // awaited like value()
	}
	if len(found) != 0 {
		return found
	}
	for i := range c.implementations {
		spec := &c.implementations[i]
		if spec.InterfaceName != iface.InterfaceName && len(spec.Interface.Bases) == 0 || !c.implicitImplementationVisible(spec, subject) {
			continue
		}
		bindings, _, ok := c.matchImplementationTarget(subject, spec.Target, spec.TypeParams)
		if !ok {
			continue
		}
		substitution := cloneTypeMap(bindings)
		if substitution == nil {
			substitution = map[string]Type{}
		}
		substitution["Self"] = subject
		if spec.InterfaceName == iface.InterfaceName {
			bindInterfaceOnlyParameters(substitution, *spec, known)
		}
		for _, parameter := range spec.TypeParams {
			if substitution[parameter.Name] == nil {
				substitution[parameter.Name] = UnknownType{}
			}
		}
		args := substituteTypes(spec.InterfaceArgs, substitution)
		arity := interfaceConstructorArity(spec.Interface)
		if _, holes, applied := c.interfaceSelfConstructor(subject, arity); applied && len(args) >= arity {
			copy(args[len(args)-arity:], holes) // `impl Enumerable A for Array`
		}
		before := len(found)
		visitInterfaceApplications(spec.Interface, args, subject, iface.InterfaceName, 0, add)
		if len(found) == before || len(spec.Obligations) == 0 {
			continue
		}
		obligations := substituteObligations(populateObligationSubjects(spec.Obligations, subject), substitution)
		if ok, _, _ := c.obligationSetSatisfied(obligations); !ok {
			found = found[:before]
		}
	}
	return found
}

// visitInterfaceApplications calls add with the arguments of each application
// of the interface called name among have and its bases.
func visitInterfaceApplications(have InterfaceType, args []Type, subject Type, name string, depth int, add func([]Type)) {
	if have.InterfaceName == name {
		add(args)
		return
	}
	if depth > 8 {
		return
	}
	subst := interfaceBaseSubstitution(have, args, subject)
	for _, base := range have.Bases {
		if iface, baseArgs, ok := interfaceFromType(base); ok {
			visitInterfaceApplications(iface, substituteTypes(baseArgs, subst), subject, name, depth+1, add)
		}
	}
}

// openBoundNote says why a bound leaves its parameter open although the type
// of its subject is known: `Two implements Source i32 and Source String`. It
// reports false when the subject does not have the interface at all.
func (c *Checker) openBoundNote(ob ConstraintObligation, res interfaceResolution) (string, bool) {
	open := map[string]bool{}
	for _, name := range ob.open {
		open[name] = true
	}
	_, solutions := c.boundSolutions(ob, ob.Subject, nil, open)
	if len(solutions) < 2 {
		return "", len(solutions) != 0
	}
	labels := make([]string, len(solutions))
	for i, args := range solutions {
		labels[i] = formatInterfaceApplication(res.iface, args)
	}
	slices.Sort(labels)
	last := len(labels) - 1
	return fmt.Sprintf(": %s implements %s and %s", formatType(ob.Subject), strings.Join(labels[:last], ", "), labels[last]), true
}

// explicitArguments writes the type arguments of a call as far as they are
// known: `<Two, ...>`.
func explicitArguments(ob ConstraintObligation) string {
	if len(ob.arguments) == 0 {
		return "<...>"
	}
	return "<" + strings.Join(ob.arguments, ", ") + ">"
}
