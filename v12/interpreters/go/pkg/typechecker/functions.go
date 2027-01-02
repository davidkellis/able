package typechecker

import (
	"fmt"
	"slices"

	"able/interpreter-go/pkg/ast"
)

func isVoidType(t Type) bool {
	if t == nil {
		return false
	}
	if name, ok := structName(t); ok && name == "void" {
		return true
	}
	return false
}

func (c *Checker) checkFunctionDefinition(env *Environment, def *ast.FunctionDefinition) []Diagnostic {
	mark := len(c.pendingLocals)
	defer c.enterOpenBody(def)()
	diags := c.checkFunctionDefinitionBody(env, def)
	return append(diags, c.undeterminedBodyLocals(def, mark)...)
}

// enterOpenBody notes, until the returned function runs, that the calls of def
// give some of its parameters their types.
func (c *Checker) enterOpenBody(def *ast.FunctionDefinition) func() {
	before := c.openBody
	c.openBody = before || def != nil && slices.ContainsFunc(def.Params, untypedFunctionParameter)
	return func() { c.openBody = before }
}

func (c *Checker) checkFunctionDefinitionBody(env *Environment, def *ast.FunctionDefinition) []Diagnostic {
	if def == nil {
		return nil
	}
	if def != nil {
		if _, dup := c.duplicateFunctions[def]; dup {
			return nil
		}
	}
	if def.ID != nil {
		if typ, ok := env.Lookup(def.ID.Name); ok && isUnknownType(typ) {
			return nil
		}
	}
	if def.ID != nil && env != nil {
		if _, exists := env.Lookup(def.ID.Name); !exists {
			env.Define(def.ID.Name, c.localFunctionSignature(def))
		}
	}
	c.pushFunctionGenericContext(def)
	defer c.popFunctionGenericContext()

	bodyEnv := env.Extend()

	var fnType FunctionType
	if def.ID != nil {
		if c.functionDecls != nil {
			if sig, ok := c.functionDecls[def]; ok {
				fnType = sig
			}
		}
		if fnType.Params == nil && fnType.Return == nil {
			if typ, ok := env.Lookup(def.ID.Name); ok {
				if sig, ok := typ.(FunctionType); ok {
					fnType = sig
				}
			}
		}
		if fnType.Params == nil && fnType.Return == nil {
			if typ, ok := c.global.Lookup(def.ID.Name); ok {
				if sig, ok := typ.(FunctionType); ok {
					fnType = sig
				}
			}
		}
	}

	if _, inferred := c.inferredReturns[def]; inferred {
		// The body is checked as written; callers see the inferred type.
		fnType.Return = UnknownType{}
	}
	return c.checkFunctionBodyWithSignature(env, bodyEnv, def, fnType)
}

// checkFunctionBodyWithSignature checks a definition's body against its
// collected signature. bodyEnv is the scope its parameters are bound in; env,
// when not nil, is where a local declaration publishes its inferred result.
func (c *Checker) checkFunctionBodyWithSignature(env, bodyEnv *Environment, def *ast.FunctionDefinition, fnType FunctionType) []Diagnostic {
	var diags []Diagnostic
	c.pushConstraintScope(fnType.TypeParams, fnType.Where)
	defer c.popConstraintScope()
	openBefore := len(c.openValues)
	defer func() { c.openValues = c.openValues[:openBefore] }()
	diags = append(diags, repeatedParameterDiagnostics(def.Params)...)

	// Bind parameters using the collected signature when available.
	for idx, param := range def.Params {
		if param == nil {
			continue
		}
		paramType := Type(UnknownType{})
		if idx < len(fnType.Params) && fnType.Params[idx] != nil {
			paramType = fnType.Params[idx]
		} else if param.ParamType != nil {
			paramType = c.resolveTypeReference(param.ParamType)
		}
		if target, ok := param.Name.(ast.AssignmentTarget); ok {
			diags = append(diags, c.bindWholePattern(bodyEnv, target, paramType, true, nil)...)
			if name, ok := target.(*ast.Identifier); ok {
				bodyEnv.declareBindingType(name.Name, paramType)
			}
		} else {
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: unsupported function parameter pattern %T", param.Name),
				Node:    param,
			})
		}
	}

	// `#member` reads the first parameter, or a `fn #` method's receiver,
	// which the method-body check binds as self (spec 7.6.2).
	var receiver Type
	if def.IsMethodShorthand {
		receiver, _ = bodyEnv.Lookup("self")
	} else if len(def.Params) > 0 && len(fnType.Params) > 0 {
		receiver = fnType.Params[0]
		if receiver == nil && def.Params[0] != nil && def.Params[0].ParamType != nil {
			receiver = c.resolveTypeReference(def.Params[0].ParamType)
		}
	}
	bindImplicitReceiver(bodyEnv, receiver)

	expectedReturn := fnType.Return
	if def.ReturnType == nil && env != nil && env == c.moduleEnv && isEntryMain(def) {
		// An omitted main return type means void (§15.2), not an inferred one.
		expectedReturn = StructType{StructName: "void"}
	}
	defer c.enterFunctionBody()()
	c.pushReturnType(expectedReturn)
	defer c.popReturnType()

	if def.Body != nil {
		c.noteCompletingIfs(def.Body, expectedReturn)
		c.noteCompletingAssignments(def.Body, expectedReturn)
		var bodyDiags []Diagnostic
		var bodyType Type
		if expectedReturn != nil && !isUnknownType(expectedReturn) && !isVoidType(expectedReturn) {
			bodyDiags, bodyType = c.checkBlockExpressionWithExpectedType(bodyEnv, def.Body, expectedReturn)
		} else {
			bodyDiags, bodyType = c.checkBlockExpressionWithExpectedType(bodyEnv, def.Body, nil)
		}
		diags = append(diags, bodyDiags...)

		if isVoidType(expectedReturn) {
			diags = append(diags, c.unusedError(def.Body)...)
			bodyType = expectedReturn
		}
		if def.Body != nil && len(def.Body.Body) == 0 && !isVoidType(expectedReturn) {
			// An empty body is a placeholder (a host function's fallback), not
			// a function that returns void.
			bodyType = UnknownType{}
		}
		result := expectedReturn
		if !isVoidType(expectedReturn) {
			result = nil // a written result determines the values returned
		}
		if def.ReturnType == nil && isUnknownType(expectedReturn) {
			// A local declaration starts with an unknown result so its body can
			// refer to itself and its peers. Publish all anchored return paths for
			// subsequent calls and escaped values in the declaration's scope.
			result = c.inferredBodyResult(def.Body, bodyType)
			if c.bodyResults != nil {
				c.bodyResults[def] = result
			}
			_, collected := c.functionDecls[def]
			_, inferred := c.inferredReturns[def]
			if !collected && !inferred && env != nil && def.ID != nil && fnType.Definition == def && exactTypeEquivalent(result, result) {
				fnType.Return = result
				env.Assign(def.ID.Name, fnType)
			}
		}
		if len(diags) == 0 {
			diags = c.openValueDiagnostics(openBefore, def.Body, result)
		}

		if expectedReturn != nil && !isUnknownType(expectedReturn) && bodyType != nil && !isUnknownType(bodyType) {
			if msg, ok := literalMismatchMessage(bodyType, expectedReturn); ok {
				diags = append(diags, Diagnostic{
					Message: fmt.Sprintf("typechecker: %s", msg),
					Node:    def.Body,
				})
				return diags
			}
			if msg, ok := literalOverflowMessage(bodyType, expectedReturn); ok {
				diags = append(diags, Diagnostic{
					Message: fmt.Sprintf("typechecker: %s", msg),
					Node:    def.Body,
				})
				return diags
			}
			if coerced, ok := c.resultReturn(bodyType, expectedReturn); ok {
				bodyType = coerced
			} else {
				assignable := c.typeAssignableInExpectedContext(bodyType, expectedReturn)
				if !assignable {
					assignable = c.typeAssignableToExpectedInterfaceMember(bodyType, expectedReturn)
				}
				if !assignable {
					diags = append(diags, assignabilityDiagnostic(
						fmt.Sprintf(
							"typechecker: function '%s' body returns %s, expected %s%s%s",
							defName(def),
							formatType(bodyType),
							formatType(expectedReturn),
							c.ambiguityNote(bodyType, expectedReturn),
							c.droppedValueHint(def.Body, expectedReturn),
						),
						def.Body,
						bodyType,
						expectedReturn,
					))
				}
			}
		}
	}

	c.noteConstructorNeeds(def, fnType.TypeParams)
	return diags
}

// defineLocalFunctions brings a block's named functions into scope before its
// statements run. Only top-level functions and methods are overloaded (spec
// 7.7), so a block declares each name once.
func (c *Checker) defineLocalFunctions(env *Environment, block *ast.BlockExpression) {
	for _, stmt := range block.Body {
		def, ok := stmt.(*ast.FunctionDefinition)
		if !ok || def == nil || def.ID == nil {
			continue
		}
		if env.HasInCurrentScope(def.ID.Name) {
			c.addDiagnostic(Diagnostic{
				Message: fmt.Sprintf("typechecker: function '%s' is already declared in this block; only top-level functions and methods can be overloaded (spec 7.7)", def.ID.Name),
				Node:    def,
			})
			continue
		}
		env.Define(def.ID.Name, c.localFunctionSignature(def))
	}
}

func (c *Checker) localFunctionSignature(def *ast.FunctionDefinition) FunctionType {
	if def == nil {
		return FunctionType{}
	}
	parentScope := map[string]Type{}
	for _, scope := range c.constraintStack {
		for name := range scope {
			parentScope[name] = TypeParameterType{ParameterName: name}
		}
	}
	collector := &declarationCollector{env: c.global, localTypeNames: c.localTypeNames, importedName: c.importedName}
	collector.ensureFunctionGenericInference(def, parentScope)
	for _, diagnostic := range collector.diags {
		c.addDiagnostic(diagnostic)
	}
	defer c.declaringParameters(functionParameterOwner(def.ID))()
	typeParams, whereSpecs := c.callableGenericSignature(def.GenericParams, def.WhereClause)
	c.pushConstraintScope(typeParams, whereSpecs)
	defer c.popConstraintScope()
	paramTypes := make([]Type, len(def.Params))
	for idx, param := range def.Params {
		if param == nil {
			paramTypes[idx] = UnknownType{}
			continue
		}
		if param.ParamType != nil {
			paramTypes[idx] = c.resolveTypeReference(param.ParamType)
		} else {
			paramTypes[idx] = UnknownType{}
		}
	}
	if def.IsMethodShorthand {
		paramTypes = append([]Type{UnknownType{}}, paramTypes...)
	}
	returnType := Type(UnknownType{})
	if def.ReturnType != nil {
		returnType = c.resolveTypeReference(def.ReturnType)
	}
	return FunctionType{Params: paramTypes, Return: returnType, TypeParams: typeParams, Where: whereSpecs, Definition: def, Obligations: obligationsFromSpecs("fn "+defName(def), typeParams, whereSpecs, def)}
}

func (c *Checker) pushFunctionGenericContext(def *ast.FunctionDefinition) {
	if def == nil {
		return
	}
	c.functionGenericStack = append(c.functionGenericStack, def)
}

func (c *Checker) popFunctionGenericContext() {
	if len(c.functionGenericStack) == 0 {
		return
	}
	c.functionGenericStack = c.functionGenericStack[:len(c.functionGenericStack)-1]
}

func defName(def *ast.FunctionDefinition) string {
	if def != nil && def.ID != nil {
		return def.ID.Name
	}
	return "<anonymous>"
}

func interfaceFromType(t Type) (InterfaceType, []Type, bool) {
	switch v := t.(type) {
	case InterfaceType:
		return v, nil, true
	case AppliedType:
		if iface, ok := v.Base.(InterfaceType); ok {
			return iface, v.Arguments, true
		}
	}
	return InterfaceType{}, nil, false
}

func (c *Checker) checkLambdaExpression(env *Environment, expr *ast.LambdaExpression) ([]Diagnostic, Type) {
	return c.checkLambdaExpressionWithExpectedType(env, expr, nil)
}

func (c *Checker) checkLambdaExpressionWithExpectedType(
	env *Environment,
	expr *ast.LambdaExpression,
	expected *FunctionType,
) ([]Diagnostic, Type) {
	mark := len(c.pendingLocals)
	c.deferredDepth++
	diags, typ := c.checkLambdaBodyWithExpectedType(env, expr, expected)
	c.deferredDepth--
	undetermined := c.undeterminedLocalDiagnostics(mark)
	if fn, ok := typ.(FunctionType); ok && (c.openLambdas > 0 || slices.ContainsFunc(fn.Params, containsUnknownType)) {
		// What depends on an unknown parameter is judged by the check that
		// knows it.
		return diags, typ
	}
	return append(diags, undetermined...), typ
}

func (c *Checker) checkLambdaBodyWithExpectedType(
	env *Environment,
	expr *ast.LambdaExpression,
	expected *FunctionType,
) ([]Diagnostic, Type) {
	if expr == nil {
		return nil, UnknownType{}
	}

	lambdaEnv := env.Extend()
	diags := repeatedParameterDiagnostics(expr.Params)
	typeParams, whereSpecs := c.callableGenericSignature(expr.GenericParams, expr.WhereClause)
	if len(typeParams) > 0 || len(whereSpecs) > 0 {
		c.pushConstraintScope(typeParams, whereSpecs)
		defer c.popConstraintScope()
	}

	paramTypes := make([]Type, len(expr.Params))
	for idx, param := range expr.Params {
		if param == nil {
			paramTypes[idx] = UnknownType{}
			continue
		}
		paramType := Type(UnknownType{})
		if param.ParamType != nil {
			restore := c.declaringParameters("fn<%s>(...)")
			paramType = c.resolveTypeReference(param.ParamType)
			restore()
		} else if expected != nil && idx < len(expected.Params) {
			paramType = expected.Params[idx]
		}
		if param.ParamType == nil && (paramType == nil || isUnknownType(paramType)) {
			if later := c.laterParameter(env, expr, idx); later != nil {
				paramType = later
				c.noteLambdaParameter(param, later)
			}
		}
		paramTypes[idx] = paramType
		if target, ok := param.Name.(ast.AssignmentTarget); ok {
			diags = append(diags, c.bindWholePattern(lambdaEnv, target, paramType, true, nil)...)
			if name, ok := target.(*ast.Identifier); ok {
				lambdaEnv.declareBindingType(name.Name, paramType)
			}
		} else {
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: unsupported lambda parameter pattern %T", param.Name),
				Node:    param,
			})
		}
	}

	if slices.ContainsFunc(paramTypes, containsUnknownType) {
		c.openLambdas++
		defer func() { c.openLambdas-- }()
	}

	var receiver Type
	if len(paramTypes) > 0 {
		receiver = paramTypes[0]
	}
	bindImplicitReceiver(lambdaEnv, receiver)

	var (
		expectedReturn Type = UnknownType{}
		bodyType       Type = UnknownType{}
	)
	if expr.ReturnType != nil {
		restore := c.declaringParameters("fn<%s>(...)")
		expectedReturn = c.resolveTypeReference(expr.ReturnType)
		restore()
	} else if expected != nil {
		expectedReturn = expected.Return
	}

	defer c.enterFunctionBody()()
	c.pushReturnType(expectedReturn)
	c.noteCompletingIfs(expr.Body, expectedReturn)
	c.noteCompletingAssignments(expr.Body, expectedReturn)
	var bodyDiags []Diagnostic
	var inferredReturn Type
	if block, ok := expr.Body.(*ast.BlockExpression); ok {
		bodyDiags, inferredReturn = c.checkBlockExpressionWithExpectedType(lambdaEnv, block, expectedReturn)
	} else {
		bodyDiags, inferredReturn = c.checkExpressionWithExpectedType(lambdaEnv, expr.Body, expectedReturn)
	}
	if expectedReturn == nil || isUnknownType(expectedReturn) {
		inferredReturn = c.inferredBodyResult(expr.Body, inferredReturn)
	}
	c.popReturnType()

	diags = append(diags, bodyDiags...)
	bodyType = inferredReturn

	if isVoidType(expectedReturn) {
		diags = append(diags, c.unusedError(expr.Body)...)
		bodyType = expectedReturn
	}

	if expectedReturn != nil && !isUnknownType(expectedReturn) {
		if bodyType != nil && !isUnknownType(bodyType) {
			if msg, ok := literalMismatchMessage(bodyType, expectedReturn); ok {
				diags = append(diags, Diagnostic{
					Message: fmt.Sprintf("typechecker: %s", msg),
					Node:    expr.Body,
				})
				bodyType = expectedReturn
				fnType := FunctionType{Params: paramTypes, Return: bodyType}
				c.infer.set(expr, fnType)
				return diags, fnType
			}
			if msg, ok := literalOverflowMessage(bodyType, expectedReturn); ok {
				diags = append(diags, Diagnostic{
					Message: fmt.Sprintf("typechecker: %s", msg),
					Node:    expr.Body,
				})
				bodyType = expectedReturn
				fnType := FunctionType{Params: paramTypes, Return: bodyType}
				c.infer.set(expr, fnType)
				return diags, fnType
			}
			if coerced, ok := c.resultReturn(bodyType, expectedReturn); ok {
				bodyType = coerced
			} else if !c.typeAssignableInExpectedContext(bodyType, expectedReturn) &&
				!c.typeAssignableToExpectedInterfaceMember(bodyType, expectedReturn) {
				diags = append(diags, assignabilityDiagnostic(
					fmt.Sprintf("typechecker: lambda body returns %s, expected %s%s%s", typeName(bodyType), typeName(expectedReturn), c.ambiguityNote(bodyType, expectedReturn), c.droppedValueHint(expr.Body, expectedReturn)),
					expr.Body,
					bodyType,
					expectedReturn,
				))
			}
		}
		bodyType = expectedReturn
	}

	fnType := FunctionType{
		Params:     paramTypes,
		Return:     bodyType,
		TypeParams: typeParams,
		Where:      whereSpecs,
	}
	if len(typeParams) != 0 {
		fnType.Obligations = obligationsFromSpecs("lambda", typeParams, whereSpecs, expr)
	}
	if untypedParameter(expr, fnType) != nil {
		fnType.open = c.openSourceOf(expr)
	}
	c.infer.set(expr, c.withoutForeignInputs(expr, fnType))
	return diags, fnType
}

func (c *Checker) checkReturnStatement(env *Environment, stmt *ast.ReturnStatement) []Diagnostic {
	if stmt == nil {
		return nil
	}

	expected, ok := c.currentReturnType()
	if c.generatorFrame == len(c.returnTypeStack)+1 {
		// `return` in a generator body ends the generator (spec 6.7).
		expected, ok = StructType{StructName: "void"}, true
	}
	var diags []Diagnostic
	if !ok {
		diags = append(diags, Diagnostic{
			Message: "typechecker: return statement outside function",
			Node:    stmt,
		})
		if stmt.Argument != nil {
			exprDiags, _ := c.checkExpression(env, stmt.Argument)
			diags = append(diags, exprDiags...)
		}
		return diags
	}

	voidType := StructType{StructName: "void"}
	var returnType Type = voidType
	if stmt.Argument != nil {
		argDiags, argType := c.checkExpressionWithExpectedType(env, stmt.Argument, expected)
		diags = append(diags, argDiags...)
		returnType = argType
	}

	if isVoidType(expected) {
		if stmt.Argument != nil {
			diags = append(diags, c.unusedError(stmt.Argument)...)
		}
		returnType = expected
	}

	if expected != nil && !isUnknownType(expected) {
		if stmt.Argument == nil {
			if !isVoidType(expected) && !typeAssignable(voidType, expected) {
				diags = append(diags, Diagnostic{Message: fmt.Sprintf("typechecker: return expects %s, got void", typeName(expected)), Node: stmt})
			}
			returnType = expected
		} else if returnType != nil && !isUnknownType(returnType) {
			if msg, ok := literalMismatchMessage(returnType, expected); ok {
				diags = append(diags, Diagnostic{
					Message: fmt.Sprintf("typechecker: %s", msg),
					Node:    stmt,
				})
				return diags
			}
			if msg, ok := literalOverflowMessage(returnType, expected); ok {
				diags = append(diags, Diagnostic{
					Message: fmt.Sprintf("typechecker: %s", msg),
					Node:    stmt,
				})
				return diags
			}
			if coerced, ok := c.resultReturn(returnType, expected); ok {
				returnType = coerced
			} else {
				assignable := c.typeAssignableInExpectedContext(returnType, expected)
				if !assignable {
					assignable = c.typeAssignableToExpectedInterfaceMember(returnType, expected)
				}
				if !assignable {
					if iface, args, ok := interfaceFromType(expected); ok {
						if ok, _ := c.typeImplementsInterface(returnType, iface, args); ok {
							assignable = true
						}
					}
				}
				if !assignable {
					message := fmt.Sprintf("typechecker: return expects %s, got %s%s", typeName(expected), typeName(returnType), c.ambiguityNote(returnType, expected)+c.earlierUseNote(env, stmt.Argument))
					if msg, ok := literalMismatchMessage(returnType, expected); ok {
						message = fmt.Sprintf("typechecker: %s", msg)
					}
					diags = append(diags, Diagnostic{
						Message: message,
						Node:    stmt,
					})
				} else {
					returnType = expected
				}
			}
		} else {
			returnType = expected
		}
	}

	c.infer.set(stmt, returnType)
	return diags
}

func (c *Checker) checkImplementationDefinition(env *Environment, def *ast.ImplementationDefinition) []Diagnostic {
	if def == nil {
		return nil
	}
	var diags []Diagnostic
	var spec *ImplementationSpec
	for i := range c.implementations {
		if c.implementations[i].Definition == def {
			spec = &c.implementations[i]
			break
		}
	}
	if spec != nil {
		c.pushImplementationScope(spec)
		defer c.popConstraintScope()
		if fieldDiags := c.checkDerivedFields(spec); len(fieldDiags) != 0 {
			return fieldDiags
		}
		if len(spec.Obligations) > 0 {
			subject := spec.Target
			obligations := populateObligationSubjects(spec.Obligations, subject)
			subst := map[string]Type{"Self": subject}
			obligations = substituteObligations(obligations, subst)
			obligationDiags := c.evaluateObligations(obligations)
			diags = append(diags, obligationDiags...)
			if len(obligationDiags) > 0 {
				return diags
			}
		}
		previousSelf := c.bodySelf
		c.bodySelf = c.implementationBodySelf(spec)
		defer func() { c.bodySelf = previousSelf }()
		bodyDiags := c.checkMethodBodies(env, def.Definitions, implementationMethodSignature(spec))
		if def.Derived && def.DerivedRule != "" {
			// What the types of this one derive make needless is no mistake.
			bodyDiags = slices.DeleteFunc(bodyDiags, func(diag Diagnostic) bool { return diag.thisType })
			for i := range bodyDiags {
				bodyDiags[i].Message += derivedRuleNote(def.DerivedRule)
			}
		}
		diags = append(diags, bodyDiags...)
	}
	return diags
}

func (c *Checker) checkMethodsDefinition(env *Environment, def *ast.MethodsDefinition) []Diagnostic {
	if def == nil {
		return nil
	}
	var diags []Diagnostic
	var spec *MethodSetSpec
	for i := range c.methodSets {
		if c.methodSets[i].Definition == def {
			spec = &c.methodSets[i]
			break
		}
	}
	if spec != nil {
		c.pushConstraintScope(spec.TypeParams, spec.Where)
		defer c.popConstraintScope()
		previousSelf := c.bodySelf
		c.bodySelf = &bodySelfTypes{self: spec.Target, constructor: spec.Target}
		defer func() { c.bodySelf = previousSelf }()
		diags = append(diags, c.checkMethodBodies(env, def.Definitions, methodSetMethodSignature(spec))...)
	}
	return diags
}

// typeAssignableToExpectedInterfaceMember recognizes a concrete implementation
// when an expected union includes an interface. For example, a function that
// returns `Value | Error` may directly return a concrete Error implementation.
func (c *Checker) typeAssignableToExpectedInterfaceMember(actual, expected Type) bool {
	if c == nil || actual == nil || expected == nil {
		return false
	}
	if iface, args, ok := interfaceFromType(expected); ok {
		implemented, _ := c.typeImplementsInterface(actual, iface, args)
		return implemented
	}
	switch target := expected.(type) {
	case UnionLiteralType:
		for _, member := range target.Members {
			if c.typeAssignableToExpectedInterfaceMember(actual, member) {
				return true
			}
		}
	case UnionType:
		for _, member := range target.complete().Variants {
			if c.typeAssignableToExpectedInterfaceMember(actual, member) {
				return true
			}
		}
	}
	return false
}

func literalOverflowMessage(actual Type, expected Type) (string, bool) {
	intVal, ok := actual.(IntegerType)
	if !ok || intVal.Literal == nil || intVal.Explicit {
		return "", false
	}
	var suffix string
	switch v := expected.(type) {
	case IntegerType:
		suffix = v.Suffix
	case StructType:
		suffix = v.StructName
	case StructInstanceType:
		suffix = v.StructName
	}
	if suffix == "" {
		return "", false
	}
	bounds, ok := integerBounds[suffix]
	if !ok {
		return "", false
	}
	if intVal.Literal.Cmp(bounds.min) < 0 || intVal.Literal.Cmp(bounds.max) > 0 {
		return fmt.Sprintf("literal %s does not fit in %s", intVal.Literal.String(), suffix), true
	}
	return "", false
}
