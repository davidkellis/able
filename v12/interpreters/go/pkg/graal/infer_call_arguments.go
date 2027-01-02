package graal

import (
	"errors"
	"slices"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/typechecker"
)

func (g *gen) specializationArgumentTypes(tmpl *fnSig, call *ast.FunctionCall, initial ...map[string]valType) (_ []valType, _ map[string]valType, err error) {
	defer func() { err = calleeInference(err, tmpl) }()
	if g.hinted && g.returnsOwnOutcome(tmpl, call) {
		g.hinted = false
		defer func() { g.hinted = true }()
	}
	bound := map[string]valType{}
	if len(initial) > 0 {
		bound = copyEnv(initial[0])
	}
	names := sourceTypeParameters(tmpl)
	for i, arg := range call.TypeArguments {
		if i >= len(names) {
			break
		}
		typ, err := g.typeArgument(arg)
		if err != nil {
			return nil, nil, err
		}
		bound[names[i]] = typ
	}
	fixed := fixedGenericBindings(tmpl, bound, len(call.TypeArguments))
	seed := copyEnv(bound)
	params := map[string]bool{}
	for _, name := range tmpl.typeParams {
		params[name] = true
	}
	types := make([]valType, len(call.Arguments))
	done := make([]bool, len(types))
	diverging := map[int]valType{}
	bind := func(i int, typ valType) error {
		if shape, ok := g.divergingLambda(call.Arguments[i], typ); ok {
			diverging[i], typ = typ, shape
		}
		return g.bindCallArgumentPattern(tmpl, i, typ, bound, params)
	}
	// Concrete arguments constrain the call before its result context. Untyped
	// literals, empty aggregates and lambdas receive the remaining context later.
	for i, arg := range call.Arguments {
		if untypedNumber(arg) || contextualCallArgument(arg) || typechecker.OpenCallExpression(arg) {
			continue
		}
		typ, err := g.inferGenericArgument(tmpl, arg, i, bound, fixed)
		if err != nil {
			continue
		}
		if i < len(tmpl.fn.Params) {
			if err := bind(i, typ); errors.As(err, new(*noOpenPlace)) {
				continue
			} else if err != nil {
				return nil, nil, err
			}
		}
		types[i], done[i] = typ, true
	}
	for i, arg := range call.Arguments {
		if lambda, ok := arg.(*ast.LambdaExpression); !ok || !hasUntypedParameters(lambda.Params) {
			written := copyEnv(bound) // the complete type is compared below
			if g.bindAnnotatedInputs(tmpl, arg, i, written) == nil {
				bound = written
			}
		} else if err := g.bindAnnotatedInputs(tmpl, arg, i, bound); err != nil {
			return nil, nil, err
		}
	}
	for _, i := range openCallArguments(call.Arguments) {
		if g.awaitsFloatLiteral(tmpl, call.Arguments, i, bound, params) {
			continue
		}
		typ, err := g.inferOpenCallArgument(tmpl, call.Arguments[i], i, bound, fixed, params)
		if err != nil {
			continue
		}
		if i < len(tmpl.fn.Params) {
			if err := bind(i, typ); err != nil {
				return nil, nil, err
			}
		}
		types[i], done[i] = typ, true
	}
	g.bindThroughBounds(tmpl, call.Arguments, bound, params)
	if g.hinted && tmpl.fn.ReturnType != nil {
		bound = g.bindExpectedReturn(tmpl, bound, params)
	}
	// A generic closure waits for the arguments that fix its parameter types,
	// wherever they stand (`apply(identity, 4)`).
	order := literalsLast(call.Arguments)
	slices.SortStableFunc(order, func(a, b int) int {
		return boolOrder(typechecker.OpenCallExpression(call.Arguments[a]), typechecker.OpenCallExpression(call.Arguments[b]))
	})
	if len(tmpl.openBounds(bound, params)) != 0 {
		// A bound on another argument may decide the type of a plain literal.
		slices.SortStableFunc(order, func(a, b int) int {
			return boolOrder(untypedNumber(call.Arguments[a]), untypedNumber(call.Arguments[b]))
		})
	}
	for waiting := true; waiting; {
		var pending error
		progress := false
		for _, i := range order {
			arg := call.Arguments[i]
			if done[i] {
				continue
			}
			typ, err := g.inferGenericArgument(tmpl, arg, i, bound, fixed)
			var open *pendingTypeArgument
			if errors.As(err, &open) || errors.As(err, new(*openStructLiteral)) {
				pending = err
				continue
			}
			if err != nil {
				return nil, nil, err
			}
			if i < len(tmpl.fn.Params) {
				if err := bind(i, typ); errors.As(err, new(*noOpenPlace)) {
					pending = err
					continue
				} else if err != nil {
					return nil, nil, err
				}
				g.bindThroughBounds(tmpl, call.Arguments, bound, params)
			}
			types[i], done[i], progress = typ, true, true
		}
		if pending != nil && !progress {
			if candidate, ok := g.bindThroughInferredReturn(tmpl, bound, params); ok {
				bound = candidate
				continue
			}
			return nil, nil, pending
		}
		waiting = pending != nil
	}
	for i, typ := range diverging {
		want, err := g.fixedGenericParameter(tmpl, i, bound)
		if err != nil {
			// Nothing else determines the result: it is void.
			err, want = g.bindCallArgumentPattern(tmpl, i, typ, bound, params), typ
		}
		if err != nil {
			return nil, nil, err
		}
		types[i] = want
	}
	if widened, converted, ok := g.widenToExpected(tmpl, types, seed, bound, params); ok {
		return converted, widened, nil
	}
	return types, bound, nil
}

// divergingLambda is the type of a function literal that never returns
// (`{ => raise e }`), for inference: its result says nothing (spec 7.1.4).
func (g *gen) divergingLambda(arg ast.Expression, typ valType) (valType, bool) {
	lambda, ok := arg.(*ast.LambdaExpression)
	if !ok || typ.kind != kindFunc || !g.divergingLambdas[lambda] {
		return valType{}, false
	}
	return funcType(functionShape(typ).params, valType{kind: kindNever}), true
}

func namedValue(expr ast.Expression) bool {
	switch expr.(type) {
	case *ast.Identifier, *ast.MemberAccessExpression:
		return true
	}
	return false
}

// overloadContextError reports an overloaded value whose context does not say
// which declaration is meant.
type overloadContextError struct{ error }

// literalsLast orders arguments so that an array literal with an element of a
// known type comes before the others: `find(3, [n])` takes T from n.
func literalsLast(args []ast.Expression) []int {
	order := make([]int, 0, len(args))
	for _, first := range []bool{true, false} {
		for i, arg := range args {
			literal, ok := arg.(*ast.ArrayLiteral)
			if (ok && hasTypedElement(literal)) == first {
				order = append(order, i)
			}
		}
	}
	return order
}

func boolOrder(a, b bool) int {
	switch {
	case a == b:
		return 0
	case b:
		return -1
	}
	return 1
}

func hasTypedElement(literal *ast.ArrayLiteral) bool {
	return slices.ContainsFunc(literal.Elements, func(element ast.Expression) bool {
		if inner, ok := element.(*ast.ArrayLiteral); ok {
			return hasTypedElement(inner)
		}
		return !typechecker.UntypedNumericExpression(element) && !contextualCallArgument(element) && !untypedCallback(element)
	})
}

func contextualCallArgument(expr ast.Expression) bool {
	switch value := expr.(type) {
	case *ast.LambdaExpression:
		return needsExpectedLambda(value)
	case *ast.NilLiteral:
		return true
	case *ast.ArrayLiteral:
		return true
	case *ast.MapLiteral:
		return openCollection(value)
	}
	return literalRange(expr)
}

func (g *gen) withoutValueContext() func() {
	hint, hinted := g.hint, g.hinted
	expected := g.dynamicGenericExpected
	g.dynamicGenericExpected = nil
	g.hinted = false
	return func() { g.hint, g.hinted, g.dynamicGenericExpected = hint, hinted, expected }
}

func (g *gen) bindCallArgumentPattern(tmpl *fnSig, index int, typ valType, bound map[string]valType, params map[string]bool) error {
	structs, ifaces, leave := enterParameterTypes(tmpl, g.structs, g.ifaces)
	defer leave()
	return bindTypeExpr(paramTypeExpr(tmpl.fn.Params[index]), typ, bound, params, structs, ifaces, nil)
}

func (g *gen) inferGenericArgument(tmpl *fnSig, arg ast.Expression, index int, bound map[string]valType, fixed ...map[string]valType) (valType, error) {
	saved, hinted := g.hint, g.hinted
	defer func() { g.hint, g.hinted = saved, hinted }()
	g.hinted = false
	if err := g.bindAnnotatedInputs(tmpl, arg, index, bound); err != nil {
		return valType{}, err
	}
	var want valType
	var wantErr error
	if index < len(tmpl.fn.Params) {
		previous := currentTypes()
		structs, ifaces := g.structs, g.ifaces
		if tmpl.home != nil {
			tmpl.home.types.activate()
			structs, ifaces = tmpl.home.structs, tmpl.home.ifaces
		}
		want, wantErr = resolveTypeEnv(paramTypeExpr(tmpl.fn.Params[index]), structs, ifaces, bound)
		previous.activate()
		if wantErr == nil {
			g.hint, g.hinted = want, true
			if err := g.noteExpectedLambda(arg, want); err != nil {
				return valType{}, err
			}
		}
	}
	if lambda, ok := arg.(*ast.LambdaExpression); ok && needsExpectedLambda(lambda) && hasUntypedParameters(lambda.Params) && wantErr != nil {
		if parameters, found := g.formalCallbackInputs(tmpl, index, bound); found {
			return g.callbackWithInputTypes(arg, parameters, "callback")
		}
		if parameters, found, err := g.boundCallbackInputs(tmpl, index, bound); found || err != nil {
			if err != nil {
				return valType{}, err
			}
			return g.callbackWithInputTypes(arg, parameters, "callback")
		}
		if parameters, found := g.callbackUsageInputs(tmpl, index, bound); found {
			description := "callback"
			if kernel, found := g.kernelCallbackParameterContext(tmpl, index); found && sameParameterTypes(kernel, parameters) {
				description = "await callback"
			}
			return g.callbackWithInputTypes(arg, parameters, description)
		}
		if parameters, found := g.kernelCallbackParameterContext(tmpl, index); found {
			return g.awaitCallbackWithParams(arg, parameters)
		}
		if g.awaitsApplyInput(tmpl, index, bound) {
			return valType{}, &pendingTypeArgument{name: "the parameter types of this function value"}
		}
	}
	if wantErr != nil {
		inputs, found := g.formalCallbackInputs(tmpl, index, bound)
		if !found && containsPlaceholder(arg) {
			var err error
			if inputs, found, err = g.boundCallbackInputs(tmpl, index, bound); err != nil {
				return valType{}, err
			}
		}
		if found {
			if typ, handled, err := g.placeholderWithInputs(arg, inputs); handled {
				return typ, err
			}
		}
	}
	if wantErr != nil && namedValue(arg) {
		// `convert(2, show)`: the bound parameter types select an overload of
		// `show`, whose result then binds the open result.
		if inputs, found := g.formalCallbackInputs(tmpl, index, bound); found {
			g.hint, g.hinted = funcType(inputs, unitType()), true
			previous := g.openResultHint
			g.openResultHint = true
			defer func() { g.openResultHint = previous }()
		} else if _, err := g.inferType(arg); errors.As(err, new(*overloadContextError)) {
			return valType{}, &pendingTypeArgument{name: "the callable context of an overloaded value"}
		}
	}
	if wantErr != nil && index < len(tmpl.fn.Params) {
		if literal, ok := arg.(*ast.ArrayLiteral); ok && len(literal.Elements) == 0 && !g.opensValue(literal) {
			// The other arguments may fix it.
			return valType{}, g.untypedValue(literal, &pendingTypeArgument{name: "the element type of an empty array literal"})
		}
		if typ, ok := g.upcastArrayArgument(tmpl, arg, index, bound); ok {
			return typ, nil
		}
	}
	typ, err := g.inferType(arg)
	// Nil supplies no new generic evidence when the parameter is already
	// resolved. Its ordinary union injection must retain that complete type.
	if err == nil && typ.kind == kindNil && wantErr == nil && nullableParameter(want) {
		typ = want
	}
	// An unsuffixed literal adopts the type its resolved parameter supplies
	// (§7.1.4), including a nullable or union that holds it.
	if err == nil && untypedNumber(arg) && wantErr == nil && !typ.same(want) && want.kind != kindInterface && g.assignable(typ, want) {
		typ = want
	}
	// So does an array literal, which is inferred after the result context
	// (`wrap([1, 2])` where `Holder ?(Array i32)` is expected binds T first).
	if _, literal := arg.(*ast.ArrayLiteral); (literal || openCollection(arg) || literalRange(arg)) && err == nil && wantErr == nil && !typ.same(want) && want.kind != kindInterface && g.assignable(typ, want) {
		typ = want
	}
	// Explicit/ambient bindings fix a parameter before local inference begins.
	// Apply ordinary argument conversions there, while inferred parameters still
	// unify the original invariant argument shapes.
	if err == nil && len(fixed) > 0 && len(fixed[0]) > 0 && index < len(tmpl.fn.Params) {
		if expected, resolveErr := g.fixedGenericParameter(tmpl, index, fixed[0]); resolveErr == nil && fixedArgumentConversionAllowed(typ, expected, g.structs) && g.assignable(typ, expected) {
			typ = expected
		}
	}
	if err == nil && typ.kind == kindPolyFunc && index < len(tmpl.fn.Params) {
		if _, callable := paramTypeExpr(tmpl.fn.Params[index]).(*ast.FunctionTypeExpression); callable {
			if inputs, found := g.formalCallbackInputs(tmpl, index, bound); found {
				sig, err := g.genericLambdaForInputs(typ, inputs, nil, arg)
				if err != nil {
					return valType{}, err
				}
				return funcType(sig.params, sig.ret), nil
			}
			return valType{}, &pendingTypeArgument{name: "the parameter types of this function value; annotate them or write the call's type arguments"}
		}
		if inputs, found, err := g.boundCallbackInputs(tmpl, index, bound); err != nil {
			return valType{}, err
		} else if found {
			sig, err := g.genericLambdaForInputs(typ, inputs, nil, arg)
			if err != nil {
				return valType{}, err
			}
			return funcType(sig.params, sig.ret), nil
		}
	}
	if err == nil && index < len(tmpl.fn.Params) && g.hasApply(typ) {
		// Passed as an F with the bound `F: Apply A R` it stays what it is.
		_, bounded := tmpl.applyInput(index, g.ifaces)
		if inputs, found := g.formalCallbackInputs(tmpl, index, bound); found && !bounded {
			if called := g.calledAsFunction(typ, funcType(inputs, unitType())); called != nil {
				return funcType(inputs, valueType(called.ret)), nil
			}
		}
	}
	return typ, err
}

// bindAnnotatedInputs binds the type parameters that the written parameter types
// of a lambda determine: `xs.fold([], { acc: Array i32, x => ... })`.
func (g *gen) bindAnnotatedInputs(tmpl *fnSig, arg ast.Expression, index int, bound map[string]valType) error {
	lambda, ok := arg.(*ast.LambdaExpression)
	if !ok || len(lambda.GenericParams) != 0 || index >= len(tmpl.fn.Params) {
		return nil
	}
	formal, ok := paramTypeExpr(tmpl.fn.Params[index]).(*ast.FunctionTypeExpression)
	if !ok || len(formal.ParamTypes) != len(lambda.Params) {
		return nil
	}
	params := map[string]bool{}
	for _, name := range tmpl.typeParams {
		params[name] = true
	}
	for i, param := range lambda.Params {
		if param == nil || param.ParamType == nil {
			continue
		}
		typ, err := g.typeOf(param.ParamType)
		if err != nil {
			return err
		}
		structs, ifaces, leave := enterParameterTypes(tmpl, g.structs, g.ifaces)
		err = bindTypeExpr(formal.ParamTypes[i], valueType(typ), bound, params, structs, ifaces, nil)
		leave()
		if err != nil {
			return g.fail(param, "%v", err)
		}
	}
	return nil
}

func (g *gen) upcastArrayArgument(tmpl *fnSig, arg ast.Expression, index int, bound map[string]valType) (valType, bool) {
	params := map[string]bool{}
	for _, name := range tmpl.typeParams {
		params[name] = true
	}
	ifaces := g.ifaces
	if tmpl.home != nil {
		ifaces = tmpl.home.ifaces
	}
	return g.upcastArrayLiteral(arg, paramTypeExpr(tmpl.fn.Params[index]), ifaces, params, bound,
		func(expr ast.TypeExpression, typ valType, bound map[string]valType) error {
			structs, ifaces, leave := enterParameterTypes(tmpl, g.structs, g.ifaces)
			defer leave()
			return bindTypeExpr(expr, typ, bound, params, structs, ifaces, nil)
		}, func(expr ast.TypeExpression, bound map[string]valType) (valType, error) {
			structs, ifaces, leave := enterParameterTypes(tmpl, g.structs, g.ifaces)
			defer leave()
			return resolveTypeEnv(expr, structs, ifaces, bound)
		})
}

func (g *gen) fixedGenericParameter(tmpl *fnSig, index int, fixed map[string]valType) (valType, error) {
	defer enterFunctionTypes(tmpl)()
	structs, ifaces := g.structs, g.ifaces
	if tmpl.home != nil {
		structs, ifaces = tmpl.home.structs, tmpl.home.ifaces
	}
	return resolveTypeEnv(paramTypeExpr(tmpl.fn.Params[index]), structs, ifaces, fixed)
}

func (g *gen) scanCondition(expr ast.Expression) error {
	defer g.withoutValueContext()()
	return g.scanExpr(expr)
}
