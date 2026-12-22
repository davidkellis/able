package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) inferStructLiteral(expr *ast.StructLiteral, template *structTemplate) (*structLayout, error) {
	var contextual *structLayout
	context := g.hint
	for (context.kind == kindOption || context.kind == kindResult) && context.elem != nil {
		context = *context.elem
	}
	if g.hinted && context.kind == kindStruct {
		contextual = template.specs[context.class]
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
	// Infer from concrete operands before contextual integer/nil literals.
	var order []int
	for pass := 0; pass < 2; pass++ {
		for i, value := range values {
			_, nilLiteral := value.(*ast.NilLiteral)
			deferred := untypedInteger(value) || nilLiteral
			if deferred == (pass == 1) {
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
		actual, err := g.inferHandleType(value)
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
			return nil, g.fail(expr, "cannot infer %s for %s", name, template.name)
		}
	}
	layout, err := instantiateStruct(template, args, g.structs, g.ifaces)
	if err != nil {
		return nil, err
	}
	g.noteStructLiteralType(expr, valType{kind: kindStruct, class: layout.className, arguments: args})
	return layout, nil
}
