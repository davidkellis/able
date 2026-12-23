package graal

import "able/interpreter-go/pkg/ast"

type generatorPlan struct {
	family     *generatorFamily
	body       *ast.IteratorLiteral
	lambda     *ast.LambdaExpression
	direct     bool
	fused      bool
	frameNames []string
	frameTypes []valType
}

func generatorLambda(literal *ast.IteratorLiteral, driver valType) *ast.LambdaExpression {
	name := "gen"
	if literal.Binding != nil && literal.Binding.Name != "" {
		name = literal.Binding.Name
	}
	annotation, _ := resolvedTypeExpression(driver)
	return ast.NewLambdaExpression([]*ast.FunctionParameter{ast.Param(name, annotation)}, ast.NewBlockExpression(literal.Body), ast.Ty("void"), nil, nil, false)
}

func (g *gen) planGenerator(literal *ast.IteratorLiteral) (*generatorPlan, error) {
	if plan := g.generators[literal]; plan != nil {
		return plan, nil
	}
	var elem valType
	var err error
	resolved := literal.ElementType != nil
	if literal.ElementType != nil {
		elem, err = g.typeOf(literal.ElementType)
	} else if g.hinted {
		context := g.hint
		for (context.kind == kindOption || context.kind == kindResult) && context.elem != nil {
			context = *context.elem
		}
		elem, resolved = iteratorElement(context)
	}
	if err != nil {
		return nil, err
	}
	if !resolved {
		elem, err = g.inferGeneratorElement(literal)
		if err != nil {
			return nil, err
		}
	}
	typ, err := generatorType(valueType(elem), g.structs, g.ifaces)
	if err != nil {
		return nil, g.fail(literal, "%v", err)
	}
	plan := &generatorPlan{family: generatorFamilies[typ.class], lambda: generatorLambda(literal, typ)}
	if err := g.bindGeneratorProtocol(plan.family); err != nil {
		return nil, err
	}
	if g.generators == nil {
		g.generators = map[*ast.IteratorLiteral]*generatorPlan{}
	}
	g.generators[literal] = plan
	plan.body = g.expandGeneratorCallbacks(literal, plan.family.typ)
	plan.lambda = generatorLambda(plan.body, typ)
	if err := g.planDirectGenerator(plan.body, plan); err != nil {
		return nil, err
	}
	return plan, nil
}

// generatorInferenceClass is the driver's type while the element type is
// inferred: its yield accepts any value.
const generatorInferenceClass = "able/prog/GeneratorInference"

func (g *gen) inferGeneratorElement(literal *ast.IteratorLiteral) (valType, error) {
	driver := valType{kind: kindIter, class: generatorInferenceClass}
	lambda := generatorLambda(literal, driver)
	def := ast.NewFunctionDefinition(ast.ID("$generator_inference"), lambda.Params, lambdaBlock(lambda), ast.Ty("void"), nil, nil, false, false)
	fn := &fnSig{name: def.ID.Name, fn: def, params: []valType{driver}, ret: valType{kind: kindVoid}, self: g.fn.self, subst: g.subst, home: g.fn.home, dynImports: g.capturedDynImports()}
	for _, name := range lambdaFree(lambda) {
		if bound, ok := g.lookupBinding(name); ok {
			fn.captureNames = append(fn.captureNames, name)
			fn.captureTypes = append(fn.captureTypes, bound.typ)
		}
	}
	probe := g.inferenceContext(fn)
	if err := probe.prescan(def); err != nil {
		return valType{}, err
	}
	for pattern, bound := range probe.patBind {
		if id, ok := pattern.(*ast.Identifier); ok {
			probe.bindings[id.Name] = bound
		}
	}
	// Lexical resolution makes nested callback names unique. Their typed (or
	// contextually typed) parameters and locals contribute to yield inference.
	var callbackErr error
	ast.Walk(lambda.Body, func(node ast.Node) bool {
		if _, nested := node.(*ast.IteratorLiteral); nested {
			return false
		}
		if callback, ok := node.(*ast.LambdaExpression); ok {
			for _, param := range callback.Params {
				if param.ParamType == nil {
					continue
				}
				name, typ, err := paramType(param, g.structs, g.fn.self, g.ifaces, g.subst)
				if err != nil {
					callbackErr = err
					return false
				}
				probe.bindings[name] = binding{typ: typ, slot: -1}
			}
			if block := lambdaBlock(callback); block != nil {
				if err := probe.scanStmts(block.Body); err != nil {
					callbackErr = err
					return false
				}
			}
		}
		return callbackErr == nil
	})
	if callbackErr != nil {
		return valType{}, callbackErr
	}
	var types []valType
	var inferErr error
	ast.Walk(lambda.Body, func(node ast.Node) bool {
		if _, nested := node.(*ast.IteratorLiteral); nested {
			return false
		}
		call, ok := node.(*ast.FunctionCall)
		if !ok {
			return true
		}
		types = append(types, probe.inferGeneratorCallbackElements(call, lambda.Params[0].Name.(*ast.Identifier).Name)...)
		member, ok := call.Callee.(*ast.MemberAccessExpression)
		if !ok || len(call.Arguments) != 1 {
			return true
		}
		object, objOK := member.Object.(*ast.Identifier)
		method, methodOK := member.Member.(*ast.Identifier)
		if !objOK || !methodOK || object.Name != lambda.Params[0].Name.(*ast.Identifier).Name || method.Name != "yield" {
			return true
		}
		if inferErr == nil {
			var typ valType
			typ, inferErr = probe.inferHandleType(call.Arguments[0])
			types = append(types, typ)
		}
		return false
	})
	if inferErr != nil {
		return valType{}, inferErr
	}
	if len(types) == 0 {
		return valType{}, g.fail(literal, "cannot infer the element type of this iterator, which yields nothing; write `Iterator T { ... }`")
	}
	return g.unifyTypes(types, literal)
}

func (g *gen) emitGenerator(literal *ast.IteratorLiteral) (valType, error) {
	plan, err := g.planGenerator(literal)
	if err != nil {
		return valType{}, err
	}
	if plan.fused {
		g.a.aconstNull()
		g.a.checkcast(plan.family.typ.class)
		return plan.family.typ, nil
	}
	if plan.direct {
		for _, name := range plan.frameNames {
			bound := g.bindings[name]
			cell, _ := g.cellSlot(bound.slot)
			g.pushCell(bound.typ)
			g.a.astore(cell, cellClass(bound.typ))
		}
	}
	typ, err := g.emitLambda(plan.lambda)
	if err != nil {
		return valType{}, err
	}
	g.a.newObject(plan.family.typ.class)
	g.a.dupX1()
	g.a.swap()
	g.a.invoke(0xb7, plan.family.typ.class, "<init>", "("+typ.descriptor()+")V", true)
	return plan.family.typ, nil
}
