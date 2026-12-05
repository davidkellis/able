package typechecker

import (
	"fmt"
	"strings"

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
	diags := c.checkFunctionDefinitionBody(env, def)
	return append(diags, c.undeterminedLocalDiagnostics(mark)...)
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

	return c.checkFunctionBodyWithSignature(env, bodyEnv, def, fnType)
}

// checkFunctionBodyWithSignature checks a definition's body against its
// collected signature. bodyEnv is the scope its parameters are bound in; env,
// when not nil, is where a local declaration publishes its inferred result.
func (c *Checker) checkFunctionBodyWithSignature(env, bodyEnv *Environment, def *ast.FunctionDefinition, fnType FunctionType) []Diagnostic {
	var diags []Diagnostic
	c.pushConstraintScope(fnType.TypeParams, fnType.Where)
	defer c.popConstraintScope()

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
			diags = append(diags, c.bindPattern(bodyEnv, target, paramType, true, nil)...)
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

	expectedReturn := fnType.Return
	c.pushReturnType(expectedReturn)
	defer c.popReturnType()

	if def.Body != nil {
		var bodyDiags []Diagnostic
		var bodyType Type
		if expectedReturn != nil && !isUnknownType(expectedReturn) && !isVoidType(expectedReturn) {
			bodyDiags, bodyType = c.checkBlockExpressionWithExpectedType(bodyEnv, def.Body, expectedReturn)
		} else {
			bodyDiags, bodyType = c.checkBlockExpressionWithExpectedType(bodyEnv, def.Body, nil)
		}
		diags = append(diags, bodyDiags...)

		if isVoidType(expectedReturn) {
			bodyType = expectedReturn
		}
		if def.Body != nil && len(def.Body.Body) == 0 && !isVoidType(expectedReturn) {
			// An empty body is a placeholder (a host function's fallback), not
			// a function that returns void.
			bodyType = UnknownType{}
		}
		if def.ReturnType == nil && isUnknownType(expectedReturn) {
			// A local declaration starts with an unknown result so its body can
			// refer to itself and its peers. Publish all anchored return paths for
			// subsequent calls and escaped values in the declaration's scope.
			result := c.localFunctionBodyResult(def.Body, bodyType)
			if _, collected := c.functionDecls[def]; !collected && env != nil && def.ID != nil && fnType.Definition == def && exactTypeEquivalent(result, result) {
				fnType.Return = result
				env.Assign(def.ID.Name, fnType)
			}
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
			if coerced, ok := normalizeResultReturn(bodyType, expectedReturn); ok {
				bodyType = coerced
			} else {
				assignable := c.typeAssignableInExpectedContext(bodyType, expectedReturn)
				if !assignable {
					assignable = c.typeAssignableToExpectedInterfaceMember(bodyType, expectedReturn)
				}
				if !assignable {
					diags = append(diags, assignabilityDiagnostic(
						fmt.Sprintf(
							"typechecker: function '%s' body returns %s, expected %s",
							defName(def),
							formatTypeForReturnDiagnostic(bodyType),
							formatTypeForReturnDiagnostic(expectedReturn),
						),
						def.Body,
						bodyType,
						expectedReturn,
					))
				}
			}
		}
	}

	return diags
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
	collector := &declarationCollector{env: c.global, localTypeNames: c.localTypeNames}
	collector.ensureFunctionGenericInference(def, parentScope)
	for _, diagnostic := range collector.diags {
		c.addDiagnostic(diagnostic)
	}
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
	ctx := functionGenericContext{
		def:      def,
		label:    fmt.Sprintf("fn %s", defName(def)),
		inferred: collectInferredGenericParams(def),
	}
	c.functionGenericStack = append(c.functionGenericStack, ctx)
}

func (c *Checker) popFunctionGenericContext() {
	if len(c.functionGenericStack) == 0 {
		return
	}
	c.functionGenericStack = c.functionGenericStack[:len(c.functionGenericStack)-1]
}

func collectInferredGenericParams(def *ast.FunctionDefinition) map[string]*ast.GenericParameter {
	inferred := make(map[string]*ast.GenericParameter)
	if def == nil {
		return inferred
	}
	for _, param := range def.GenericParams {
		if param == nil || !param.IsInferred || param.Name == nil || param.Name.Name == "" {
			continue
		}
		inferred[param.Name.Name] = param
	}
	return inferred
}

func defName(def *ast.FunctionDefinition) string {
	if def != nil && def.ID != nil {
		return def.ID.Name
	}
	return "<anonymous>"
}

func formatTypeForReturnDiagnostic(t Type) string {
	if t == nil {
		return "Unknown"
	}
	switch val := t.(type) {
	case UnknownType:
		return "Unknown"
	case TypeParameterType:
		return "Unknown"
	case ArrayType:
		return strings.TrimSpace("Array " + formatTypeForReturnDiagnostic(val.Element))
	case NullableType:
		return formatTypeForReturnDiagnostic(val.Inner) + "?"
	case RangeType:
		return strings.TrimSpace("Range " + formatTypeForReturnDiagnostic(val.Element))
	case IteratorType:
		return strings.TrimSpace("Iterator " + formatTypeForReturnDiagnostic(val.Element))
	case FutureType:
		return strings.TrimSpace("Future " + formatTypeForReturnDiagnostic(val.Result))
	case AppliedType:
		base := formatTypeForReturnDiagnostic(val.Base)
		if len(val.Arguments) == 0 {
			return base
		}
		args := make([]string, len(val.Arguments))
		for i, arg := range val.Arguments {
			args[i] = formatTypeForReturnDiagnostic(arg)
		}
		return strings.TrimSpace(base + " " + strings.Join(args, " "))
	case UnionLiteralType:
		if len(val.Members) == 0 {
			return "Union"
		}
		members := make([]string, len(val.Members))
		for i, member := range val.Members {
			members[i] = formatTypeForReturnDiagnostic(member)
		}
		return strings.Join(members, " | ")
	case FunctionType:
		params := make([]string, len(val.Params))
		for i, param := range val.Params {
			params[i] = formatTypeForReturnDiagnostic(param)
		}
		return fmt.Sprintf("fn(%s) -> %s", strings.Join(params, ", "), formatTypeForReturnDiagnostic(val.Return))
	case FunctionOverloadType:
		return "<function overload>"
	default:
		return formatType(t)
	}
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
	diags, typ := c.checkLambdaBodyWithExpectedType(env, expr, expected)
	return append(diags, c.undeterminedLocalDiagnostics(mark)...), typ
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
	var diags []Diagnostic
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
			paramType = c.resolveTypeReference(param.ParamType)
		} else if expected != nil && idx < len(expected.Params) {
			paramType = expected.Params[idx]
		}
		paramTypes[idx] = paramType
		if target, ok := param.Name.(ast.AssignmentTarget); ok {
			diags = append(diags, c.bindPattern(lambdaEnv, target, paramType, true, nil)...)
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

	var (
		expectedReturn Type = UnknownType{}
		bodyType       Type = UnknownType{}
	)
	if expr.ReturnType != nil {
		expectedReturn = c.resolveTypeReference(expr.ReturnType)
	} else if expected != nil {
		expectedReturn = expected.Return
	}

	c.pushReturnType(expectedReturn)
	var bodyDiags []Diagnostic
	var inferredReturn Type
	if block, ok := expr.Body.(*ast.BlockExpression); ok {
		bodyDiags, inferredReturn = c.checkBlockExpressionWithExpectedType(lambdaEnv, block, expectedReturn)
	} else {
		bodyDiags, inferredReturn = c.checkExpressionWithExpectedType(lambdaEnv, expr.Body, expectedReturn)
	}
	c.popReturnType()

	diags = append(diags, bodyDiags...)
	bodyType = inferredReturn

	if isVoidType(expectedReturn) {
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
			if coerced, ok := normalizeResultReturn(bodyType, expectedReturn); ok {
				bodyType = coerced
			} else if !c.typeAssignableInExpectedContext(bodyType, expectedReturn) &&
				!c.typeAssignableToExpectedInterfaceMember(bodyType, expectedReturn) {
				diags = append(diags, assignabilityDiagnostic(
					fmt.Sprintf("typechecker: lambda body returns %s, expected %s", typeName(bodyType), typeName(expectedReturn)),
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
	c.infer.set(expr, fnType)
	return diags, fnType
}

func (c *Checker) checkReturnStatement(env *Environment, stmt *ast.ReturnStatement) []Diagnostic {
	if stmt == nil {
		return nil
	}

	expected, ok := c.currentReturnType()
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
		returnType = expected
	}

	if expected != nil && !isUnknownType(expected) {
		if stmt.Argument == nil {
			if !isVoidType(expected) {
				diags = append(diags, Diagnostic{
					Message: fmt.Sprintf("typechecker: return expects %s, got void", typeName(expected)),
					Node:    stmt,
				})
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
			if coerced, ok := normalizeResultReturn(returnType, expected); ok {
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
					message := fmt.Sprintf("typechecker: return expects %s, got %s", typeName(expected), typeName(returnType))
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
		c.pushConstraintScope(spec.TypeParams, spec.Where)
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
		diags = append(diags, c.checkMethodBodies(env, def.Definitions, implementationMethodSignature(spec))...)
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
		for _, member := range target.Variants {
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
