package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) inferStructLiteral(expr *ast.StructLiteral, template *structTemplate) (*structLayout, error) {
	var contextual *structLayout
	context := g.hint
	if g.hinted && context.kind != kindStruct {
		_, context = g.returnedStructContext(expr, context)
	}
	if g.hinted && context.kind == kindStruct {
		contextual = template.specs[context.class]
	} else if typ, found := g.structAsExpectedInterface(template, g.hint); g.hinted && found {
		context, contextual = typ, template.specs[typ.class]
	}
	if len(expr.FunctionalUpdateSources) != 0 {
		// Copy the source's already established nominal instantiation. The
		// update emitter checks every source and overridden field against it.
		source, err := g.inferType(expr.FunctionalUpdateSources[len(expr.FunctionalUpdateSources)-1])
		if err != nil {
			return nil, err
		}
		layout := template.specs[source.class]
		if layout == nil || contextual != nil && layout != contextual {
			return nil, g.fail(expr, "functional update source must be same struct type")
		}
		g.noteStructLiteralType(expr, source)
		return layout, nil
	}
	values := make([]ast.Expression, len(template.fields))
	if template.positional {
		if len(expr.Fields) != len(values) {
			return nil, g.fail(expr, "struct %s expects %d fields", template.name, len(values))
		}
		for i, field := range expr.Fields {
			values[i] = literalFieldValue(field)
		}
	} else {
		provided := map[string]ast.Expression{}
		for _, field := range expr.Fields {
			if field == nil || field.Name == nil {
				return nil, g.fail(expr, "struct field is missing a name")
			}
			if provided[field.Name.Name] != nil {
				return nil, g.fail(field, "duplicate field %s", field.Name.Name)
			}
			provided[field.Name.Name] = literalFieldValue(field)
		}
		for i, field := range template.fields {
			values[i] = provided[field.name]
			delete(provided, field.name)
		}
		if len(provided) > 0 {
			return nil, g.fail(expr, "struct %s has an unknown field", template.name)
		}
	}
	bound := map[string]valType{}
	params := map[string]bool{}
	for _, name := range template.typeParams {
		params[name] = true
	}
	// Infer from concrete operands before contextual integer/nil literals, and
	// from both before lambdas that take their parameter types from the field.
	var order []int
	for pass := 0; pass < 3; pass++ {
		for i, value := range values {
			_, nilLiteral := value.(*ast.NilLiteral)
			array, _ := value.(*ast.ArrayLiteral)
			rank := 0
			if array != nil && hasTypedElement(array) {
				rank = 0 // `{ a: 0, b: [n] }` takes T from n
			} else if untypedNumber(value) || nilLiteral || contextualCallArgument(value) && !untypedCallback(value) {
				rank = 1
			} else if _, callable := template.fields[i].typ.(*ast.FunctionTypeExpression); callable && untypedCallback(value) {
				rank = 2
			}
			if rank == pass {
				order = append(order, i)
			}
		}
	}
	// A value that cannot be typed alone (`[]`, `Array.new()`) waits for the
	// parameters the other fields bind.
	retried := map[int]bool{}
	for at := 0; at < len(order); at++ {
		i := order[at]
		value := values[i]
		if value == nil {
			return nil, g.fail(expr, "struct %s is missing field %s", template.name, template.fields[i].name)
		}
		structs, ifaces := g.structs, g.ifaces
		previous := currentTypes()
		if template.home != nil {
			template.home.types.activate()
			structs, ifaces = template.home.structs, template.home.ifaces
		}
		want, wantErr := resolveTypeEnv(template.fields[i].typ, structs, ifaces, bound)
		previous.activate()
		fromContext := wantErr != nil && contextual != nil
		if fromContext {
			var member ast.Expression = ast.ID(contextual.fields[i].name)
			if contextual.positional {
				member = ast.Int(int64(i))
			}
			field, err := g.memberValueField(context, contextual, member)
			if err != nil {
				return nil, err
			}
			want, wantErr = field.typ, nil
		}
		hint, had := g.hint, g.hinted
		if wantErr == nil {
			g.hint, g.hinted = want, true
			if err := g.noteExpectedLambda(value, want); err != nil {
				return nil, err
			}
		}
		actual, handled, err := valType{}, false, error(nil)
		if wantErr != nil {
			actual, handled, err = g.inferFieldCallback(template, i, value, bound)
			if !handled {
				actual, handled = g.upcastArrayLiteral(value, template.fields[i].typ, ifaces, params, bound,
					func(expr ast.TypeExpression, typ valType, bound map[string]valType) error {
						defer template.enter()()
						return bindTypeExpr(expr, typ, bound, params, structs, ifaces, nil)
					}, func(expr ast.TypeExpression, bound map[string]valType) (valType, error) {
						defer template.enter()()
						return resolveTypeEnv(expr, structs, ifaces, bound)
					})
			}
		}
		if !handled {
			actual, err = g.inferHandleType(value)
		}
		g.hint, g.hinted = hint, had
		if err != nil {
			if wantErr != nil && !retried[i] && at+1 < len(order) {
				retried[i] = true
				order = append(order, i)
				continue
			}
			return nil, err
		}
		if wantErr == nil && actual.kind == kindFuture && want.kind != kindFuture && g.assignable(actual.futureResult(), want) {
			actual = actual.futureResult()
		}
		if fromContext && g.inDynamicRealm() && actual.kind == kindFieldValue {
			// A required nominal instantiation supplies its field carriers.
			// Emission checks the open value with the ordinary projector.
			actual = want
		}
		if wantErr == nil && g.assignable(actual, want) {
			if !fromContext {
				continue
			}
			// Preserve evidence on an exact actual type. A contextual
			// interface/union instead supplies its expected field carrier.
			if !actual.same(want) {
				actual = want
			}
		}
		previous = currentTypes()
		if template.home != nil {
			template.home.types.activate()
		}
		err = bindTypeExpr(template.fields[i].typ, actual, bound, params, structs, ifaces, nil)
		previous.activate()
		if err != nil {
			return nil, g.fail(value, "%v", err)
		}
	}
	args := make([]valType, len(template.typeParams))
	for i, name := range template.typeParams {
		var ok bool
		args[i], ok = bound[name]
		if !ok && contextual != nil {
			contextArgs := nominalArguments(context, contextual)
			if i < len(contextArgs) {
				args[i], ok = contextArgs[i], true
			}
		}
		if !ok {
			return nil, &openStructLiteral{g.fail(expr, "cannot infer %s for %s", name, template.name)}
		}
	}
	layout, err := instantiateStruct(template, args, g.structs, g.ifaces)
	if err != nil {
		return nil, err
	}
	g.noteStructLiteralType(expr, valType{kind: kindStruct, class: layout.className, arguments: args})
	return layout, nil
}

// structAsExpectedInterface gives the instance of template that is the expected
// interface through its one most specific implementation, as for the result of a
// call (spec 7.1.4), when that settles every argument.
func (g *gen) structAsExpectedInterface(template *structTemplate, want valType) (valType, bool) {
	if want.kind != kindInterface || len(template.typeParams) == 0 {
		return valType{}, false
	}
	params := map[string]bool{}
	names := make([]ast.TypeExpression, len(template.typeParams))
	for i, name := range template.typeParams {
		params[name], names[i] = true, ast.Ty(name)
	}
	result := ast.NewFunctionDefinition(nil, nil, nil, ast.NewGenericTypeExpression(ast.Ty(template.name), names), nil, nil, false, false)
	bound := map[string]valType{}
	if !g.bindThroughExpectedInterface(&fnSig{fn: result}, want, bound, params, g.structs, g.ifaces) {
		return valType{}, false
	}
	args := make([]valType, len(template.typeParams))
	for i, name := range template.typeParams {
		arg, found := bound[name]
		if !found {
			return valType{}, false
		}
		args[i] = arg
	}
	layout, err := instantiateStruct(template, args, g.structs, g.ifaces)
	if err != nil {
		return valType{}, false
	}
	return valType{kind: kindStruct, class: layout.className, arguments: args}, true
}

// enter activates the template's declaring scope until the returned function runs.
func (template *structTemplate) enter() func() {
	previous := currentTypes()
	if template.home != nil {
		template.home.types.activate()
	}
	return previous.activate
}

// untypedCallback reports a lambda or placeholder expression that takes its
// parameter types from the position it fills.
func untypedCallback(value ast.Expression) bool {
	if lambda, ok := value.(*ast.LambdaExpression); ok {
		return needsExpectedLambda(lambda)
	}
	return value != nil && containsPlaceholder(value)
}

// inferFieldCallback types a callback for `f: A -> B` when the other fields
// bind A but only the callback's body determines B.
func (g *gen) inferFieldCallback(template *structTemplate, index int, value ast.Expression, bound map[string]valType) (valType, bool, error) {
	field, ok := template.fields[index].typ.(*ast.FunctionTypeExpression)
	if !ok || !untypedCallback(value) {
		return valType{}, false, nil
	}
	previous := currentTypes()
	structs, ifaces := g.structs, g.ifaces
	if template.home != nil {
		template.home.types.activate()
		structs, ifaces = template.home.structs, template.home.ifaces
	}
	inputs := make([]valType, len(field.ParamTypes))
	for i, param := range field.ParamTypes {
		typ, err := resolveTypeEnv(param, structs, ifaces, bound)
		if err != nil {
			previous.activate()
			return valType{}, false, nil
		}
		inputs[i] = typ
	}
	previous.activate()
	if lambda, ok := value.(*ast.LambdaExpression); ok {
		if !hasUntypedParameters(lambda.Params) || len(lambda.Params) != len(inputs) {
			return valType{}, false, nil
		}
		typ, err := g.callbackWithInputTypes(value, inputs, "field callback")
		return typ, true, err
	}
	return g.placeholderWithInputs(value, inputs)
}
