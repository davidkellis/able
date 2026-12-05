package flow

import (
	"crypto/sha256"
	"fmt"
	"sort"
	"strings"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/pkg/ast"
)

func (lower *lowerer) lowerBlock(block *ast.BlockExpression) (uint32, bool, error) {
	if block == nil {
		return 0, false, fmt.Errorf("semanticabi flow: nil block")
	}
	lower.pushScope()
	defer lower.popScope()
	var result uint32
	hasResult := false
	for _, statement := range block.Body {
		if lower.currentBlock().terminated {
			break
		}
		value, produced, err := lower.lowerStatement(statement)
		if err != nil {
			return 0, false, err
		}
		if produced {
			result, hasResult = value, true
		}
	}
	return result, hasResult, nil
}

func (lower *lowerer) lowerStatement(statement ast.Statement) (uint32, bool, error) {
	switch value := statement.(type) {
	case *ast.AssignmentExpression:
		result, err := lower.lowerAssignment(value)
		return result, true, err
	case *ast.IfExpression:
		return lower.lowerIf(value)
	case *ast.LoopExpression:
		return lower.lowerLoop(value)
	case *ast.WhileLoop:
		return lower.lowerWhile(value)
	case *ast.ForLoop:
		return lower.lowerFor(value)
	case *ast.MatchExpression:
		return lower.lowerMatch(value)
	case *ast.BreakStatement:
		return lower.lowerBreak(value)
	case *ast.ContinueStatement:
		return lower.lowerContinue(value)
	case *ast.ReturnStatement:
		return lower.lowerReturn(value)
	case *ast.RaiseStatement:
		return lower.lowerRaise(value)
	case *ast.RethrowStatement:
		return lower.lowerRethrow(value)
	case ast.Expression:
		result, err := lower.lowerExpression(value)
		return result, true, err
	default:
		return 0, false, fmt.Errorf("semanticabi flow: unsupported statement %T", statement)
	}
}

func (lower *lowerer) lowerExpression(expression ast.Expression) (uint32, error) {
	if len(lower.placeholderParameters) == 0 {
		if plan, ok, err := placeholderFunctionPlan(expression); err != nil {
			return 0, err
		} else if ok {
			return lower.lowerPlaceholderCallable(expression, plan)
		}
	}
	if register, handled, err := lower.emitLiteral(expression); handled {
		return register, err
	}
	switch value := expression.(type) {
	case *ast.Identifier:
		return lower.lowerIdentifier(value)
	case *ast.PlaceholderExpression:
		return lower.lowerPlaceholder(value)
	case *ast.ImplicitMemberExpression:
		return lower.lowerImplicitMember(value)
	case *ast.AssignmentExpression:
		return lower.lowerAssignment(value)
	case *ast.UnaryExpression:
		return lower.lowerUnary(value)
	case *ast.BinaryExpression:
		return lower.lowerBinary(value)
	case *ast.TypeCastExpression:
		return lower.lowerCast(value)
	case *ast.ArrayLiteral:
		return lower.lowerBuiltinExpression(value, "array_literal", "dynamic", value.Elements)
	case *ast.RangeExpression:
		return lower.lowerRange(value)
	case *ast.StructLiteral:
		return lower.lowerStructLiteral(value)
	case *ast.StringInterpolation:
		return lower.lowerBuiltinExpression(value, "string_interpolation", "String", value.Parts)
	case *ast.FunctionCall:
		return lower.lowerCall(value)
	case *ast.IndexExpression:
		return lower.lowerIndex(value)
	case *ast.LambdaExpression:
		return lower.lowerLambda(value)
	case *ast.IteratorLiteral:
		return lower.lowerIteratorLiteral(value)
	case *ast.MemberAccessExpression:
		return lower.lowerMember(value)
	case *ast.SpawnExpression:
		return lower.lowerSpawn(value)
	case *ast.AwaitExpression:
		return lower.lowerAwait(value)
	case *ast.PropagationExpression:
		return lower.lowerPropagation(value)
	case *ast.IfExpression:
		result, produced, err := lower.lowerIf(value)
		if !produced && err == nil {
			return 0, fmt.Errorf("semanticabi flow: terminating if used as a value")
		}
		return result, err
	case *ast.EnsureExpression:
		return lower.lowerEnsure(value)
	case *ast.RescueExpression:
		return lower.lowerRescue(value)
	case *ast.LoopExpression:
		result, _, err := lower.lowerLoop(value)
		return result, err
	case *ast.MatchExpression:
		result, produced, err := lower.lowerMatch(value)
		if !produced && err == nil {
			return 0, fmt.Errorf("semanticabi flow: terminating match used as a value")
		}
		return result, err
	case *ast.BlockExpression:
		result, produced, err := lower.lowerBlock(value)
		if err != nil {
			return 0, err
		}
		if !produced {
			return lower.emitVoid(value)
		}
		return result, nil
	default:
		return 0, fmt.Errorf("semanticabi flow: unsupported expression %T", expression)
	}
}

func (lower *lowerer) lowerBuiltinExpression(node ast.Node, name, returnName string, expressions []ast.Expression) (uint32, error) {
	arguments := make([]uint32, 0, len(expressions))
	for _, expression := range expressions {
		value, err := lower.lowerExpression(expression)
		if err != nil {
			return 0, err
		}
		arguments = append(arguments, value)
	}
	returnType := lower.tables.typeIndex(returnName)
	target := lower.tables.callTarget(
		semanticabi.CallTargetBuiltin,
		"",
		semanticabi.NoIndex,
		name,
		uint32(len(arguments)),
		returnType,
	)
	result := lower.newRegister(returnType)
	operands := []uint32{result, target, returnType}
	operands = append(operands, arguments...)
	return result, lower.emit(node, semanticabi.OpInvoke, operands...)
}

func (lower *lowerer) lowerIdentifier(identifier *ast.Identifier) (uint32, error) {
	if value, ok := lower.lookup(identifier.Name); ok {
		return value.register, nil
	}
	if receiverName, memberName, ok := splitQualified(identifier.Name); ok {
		if receiver, found := lower.lookup(receiverName); found {
			resultType := lower.dynamicType()
			result := lower.newRegister(resultType)
			if err := lower.emit(identifier, semanticabi.OpGetMemberValue, result, resultType, receiver.register, lower.tables.symbol(memberName)); err != nil {
				return 0, err
			}
			return result, nil
		}
	}
	typeName := lower.globalTypes[identifier.Name]
	typeID := lower.tables.typeIndex(typeName)
	result := lower.newRegister(typeID)
	if err := lower.emit(identifier, semanticabi.OpLoadGlobal, result, typeID, lower.tables.symbol(identifier.Name)); err != nil {
		return 0, err
	}
	return result, nil
}

func (lower *lowerer) lowerAssignment(assignment *ast.AssignmentExpression) (uint32, error) {
	right, err := lower.lowerExpression(assignment.Right)
	if err != nil {
		return 0, err
	}
	if pattern, ok := assignment.Left.(*ast.ArrayPattern); ok {
		return lower.lowerArrayPatternAssignment(assignment, pattern, right)
	}
	if member, ok := assignment.Left.(*ast.MemberAccessExpression); ok {
		return lower.lowerMemberAssignment(assignment, member, right)
	}
	if member, ok := assignment.Left.(*ast.ImplicitMemberExpression); ok {
		return lower.lowerImplicitMemberAssignment(assignment, member, right)
	}
	if index, ok := assignment.Left.(*ast.IndexExpression); ok {
		return lower.lowerIndexAssignment(assignment, index, right)
	}
	name, annotation, ok := assignmentTargetInfo(assignment.Left)
	if !ok {
		return 0, fmt.Errorf("semanticabi flow: unsupported assignment target %T", assignment.Left)
	}
	typeID := lower.registerType(right)
	if annotation != nil {
		typeID = lower.tables.typeIndex(lower.normalizedTypeName(annotation))
	} else if assignment.Operator == ast.AssignmentDeclare && lower.reassigned[name] {
		// The standalone flow lowerer does not own the whole-program inferred
		// type facts. Keep a reassigned, unannotated binding dynamic so valid
		// later type widening is not rejected from the initializer's syntax
		// alone, while one-write bindings preserve precise effect receivers.
		typeID = lower.dynamicType()
	}
	target, found := lower.lookup(name)
	if assignment.Operator != ast.AssignmentDeclare &&
		assignment.Operator != ast.AssignmentAssign {
		operator, compound := indexAssignmentOperator(assignment.Operator)
		if !compound || !found {
			return 0, fmt.Errorf(
				"semanticabi flow: invalid compound assignment %q to %s",
				assignment.Operator,
				name,
			)
		}
		resultType := lower.joinTypes(
			target.typeID,
			lower.registerType(right),
		)
		computed := lower.newRegister(resultType)
		if err := lower.emit(
			assignment,
			semanticabi.OpBinaryValue,
			computed,
			resultType,
			lower.tables.symbol(operator),
			target.register,
			right,
		); err != nil {
			return 0, err
		}
		if err := lower.emit(
			assignment,
			semanticabi.OpMoveValue,
			target.register,
			computed,
		); err != nil {
			return 0, err
		}
		if target.captured {
			if err := lower.emit(
				assignment,
				semanticabi.OpStoreCapture,
				target.capture,
				target.register,
			); err != nil {
				return 0, err
			}
		}
		return target.register, nil
	}
	if !found || assignment.Operator == ast.AssignmentDeclare && !lower.boundInCurrentScope(name) {
		target = binding{register: lower.newRegister(typeID), typeID: typeID}
		lower.bind(name, target)
	}
	opcode := semanticabi.OpMoveValue
	operands := []uint32{target.register, right}
	if lower.interfaceTypes[baseFlowTypeName(
		lower.image.Strings[lower.image.Types[target.typeID].Name],
	)] && target.typeID != lower.registerType(right) {
		opcode = semanticabi.OpInterfaceUpcast
		operands = []uint32{
			target.register,
			target.typeID,
			right,
			lower.nextInterfaceUpcastSite(),
		}
	}
	if err := lower.emit(assignment, opcode, operands...); err != nil {
		return 0, err
	}
	if target.captured {
		if err := lower.emit(
			assignment,
			semanticabi.OpStoreCapture,
			target.capture,
			target.register,
		); err != nil {
			return 0, err
		}
	}
	return target.register, nil
}

func (lower *lowerer) boundInCurrentScope(name string) bool {
	_, ok := lower.scopes[len(lower.scopes)-1][name]
	return ok
}

func (lower *lowerer) lowerUnary(expression *ast.UnaryExpression) (uint32, error) {
	operand, err := lower.lowerExpression(expression.Operand)
	if err != nil {
		return 0, err
	}
	typeID := lower.registerType(operand)
	if expression.Operator == "!" || expression.Operator == "not" {
		typeID = lower.boolType()
	}
	result := lower.newRegister(typeID)
	return result, lower.emit(expression, semanticabi.OpUnaryValue, result, typeID, lower.tables.symbol(string(expression.Operator)), operand)
}

func (lower *lowerer) lowerBinary(expression *ast.BinaryExpression) (uint32, error) {
	if expression.Operator == "&&" || expression.Operator == "||" {
		return lower.lowerShortCircuit(expression)
	}
	if expression.Operator == "|>" || expression.Operator == "|>>" {
		return lower.lowerPipe(expression)
	}
	left, err := lower.lowerExpression(expression.Left)
	if err != nil {
		return 0, err
	}
	right, err := lower.lowerExpression(expression.Right)
	if err != nil {
		return 0, err
	}
	typeID := lower.joinTypes(lower.registerType(left), lower.registerType(right))
	switch expression.Operator {
	case "<", ">", "<=", ">=", "==", "!=":
		typeID = lower.boolType()
	}
	result := lower.newRegister(typeID)
	return result, lower.emit(expression, semanticabi.OpBinaryValue, result, typeID, lower.tables.symbol(expression.Operator), left, right)
}

func (lower *lowerer) lowerPipe(
	expression *ast.BinaryExpression,
) (uint32, error) {
	argument, err := lower.lowerExpression(expression.Left)
	if err != nil {
		return 0, err
	}
	if member, ok := expression.Right.(*ast.ImplicitMemberExpression); ok {
		if member == nil || member.Member == nil {
			return 0, fmt.Errorf("semanticabi flow: implicit pipe member requires identifier")
		}
		returnType := lower.dynamicType()
		target := lower.tables.callTarget(
			semanticabi.CallTargetMember,
			"",
			lower.registerType(argument),
			member.Member.Name,
			1,
			returnType,
		)
		result := lower.newRegister(returnType)
		return result, lower.emit(
			expression,
			semanticabi.OpInvoke,
			result,
			target,
			returnType,
			argument,
		)
	}
	if call, ok := expression.Right.(*ast.FunctionCall); ok {
		if member, memberCall := call.Callee.(*ast.ImplicitMemberExpression); memberCall {
			if member == nil || member.Member == nil {
				return 0, fmt.Errorf("semanticabi flow: implicit pipe member requires identifier")
			}
			arguments := make([]uint32, 1, len(call.Arguments)+1)
			arguments[0] = argument
			for _, callArgument := range call.Arguments {
				value, lowerErr := lower.lowerExpression(callArgument)
				if lowerErr != nil {
					return 0, lowerErr
				}
				arguments = append(arguments, value)
			}
			returnType := lower.dynamicType()
			target := lower.tables.callTarget(
				semanticabi.CallTargetMember,
				"",
				lower.registerType(argument),
				member.Member.Name,
				uint32(len(arguments)),
				returnType,
			)
			result := lower.newRegister(returnType)
			operands := []uint32{result, target, returnType}
			operands = append(operands, arguments...)
			return result, lower.emit(expression, semanticabi.OpInvoke, operands...)
		}
		if lower.callByValue(call.Callee) {
			callee, calleeErr := lower.lowerExpression(call.Callee)
			if calleeErr != nil {
				return 0, calleeErr
			}
			arguments := []uint32{argument}
			for _, callArgument := range call.Arguments {
				value, lowerErr := lower.lowerExpression(callArgument)
				if lowerErr != nil {
					return 0, lowerErr
				}
				arguments = append(arguments, value)
			}
			returnType := lower.dynamicType()
			result := lower.newRegister(returnType)
			operands := []uint32{result, callee, returnType}
			operands = append(operands, arguments...)
			return result, lower.emit(expression, semanticabi.OpInvokeValue, operands...)
		}
		if capabilityName, returnName, effectKind, receiver, host := lower.hostCapability(call.Callee); host {
			arguments := make([]uint32, 0, len(call.Arguments)+2)
			if receiver != nil {
				value, receiverErr := lower.lowerExpression(receiver)
				if receiverErr != nil {
					return 0, receiverErr
				}
				arguments = append(arguments, value)
			}
			arguments = append(arguments, argument)
			for _, callArgument := range call.Arguments {
				value, lowerErr := lower.lowerExpression(callArgument)
				if lowerErr != nil {
					return 0, lowerErr
				}
				arguments = append(arguments, value)
			}
			return lower.lowerHostEffect(
				expression,
				capabilityName,
				returnName,
				effectKind,
				arguments,
			)
		}
		targetKind, packageName, ownerType, targetName, returnType, arguments, resolveErr := lower.resolveCall(call)
		if resolveErr != nil {
			return 0, resolveErr
		}
		if targetKind == semanticabi.CallTargetMember && len(arguments) != 0 {
			arguments = append(arguments, 0)
			copy(arguments[2:], arguments[1:])
			arguments[1] = argument
		} else {
			arguments = append([]uint32{argument}, arguments...)
		}
		target := lower.tables.callTarget(
			targetKind,
			packageName,
			ownerType,
			targetName,
			uint32(len(arguments)),
			returnType,
		)
		result := lower.newRegister(returnType)
		operands := []uint32{result, target, returnType}
		operands = append(operands, arguments...)
		return result, lower.emit(expression, semanticabi.OpInvoke, operands...)
	}
	name := expressionName(expression.Right)
	if returnName, ok := lower.localReturns[name]; ok {
		returnType := lower.tables.typeIndex(returnName)
		target := lower.tables.callTarget(
			semanticabi.CallTargetLocal,
			lower.packageName,
			semanticabi.NoIndex,
			name,
			1,
			returnType,
		)
		result := lower.newRegister(returnType)
		return result, lower.emit(
			expression,
			semanticabi.OpInvoke,
			result,
			target,
			returnType,
			argument,
		)
	}
	if identifier, ok := expression.Right.(*ast.Identifier); ok {
		if _, found := lower.lookup(identifier.Name); found {
			callee, err := lower.lowerIdentifier(identifier)
			if err != nil {
				return 0, err
			}
			returnType := lower.dynamicType()
			result := lower.newRegister(returnType)
			return result, lower.emit(
				expression,
				semanticabi.OpInvokeValue,
				result,
				callee,
				returnType,
				argument,
			)
		}
	}
	if _, ok, planErr := placeholderFunctionPlan(expression.Right); planErr != nil {
		return 0, planErr
	} else if ok {
		callee, err := lower.lowerExpression(expression.Right)
		if err != nil {
			return 0, err
		}
		returnType := lower.dynamicType()
		result := lower.newRegister(returnType)
		return result, lower.emit(
			expression,
			semanticabi.OpInvokeValue,
			result,
			callee,
			returnType,
			argument,
		)
	}
	return 0, fmt.Errorf(
		"semanticabi flow: unresolved pipeline callable %s",
		name,
	)
}

func (lower *lowerer) lowerCast(expression *ast.TypeCastExpression) (uint32, error) {
	operand, err := lower.lowerExpression(expression.Expression)
	if err != nil {
		return 0, err
	}
	typeID := lower.tables.typeIndex(typeName(expression.TargetType))
	result := lower.newRegister(typeID)
	return result, lower.emit(expression, semanticabi.OpCastValue, result, typeID, operand)
}

func (lower *lowerer) lowerMember(expression *ast.MemberAccessExpression) (uint32, error) {
	receiver, err := lower.lowerExpression(expression.Object)
	if err != nil {
		return 0, err
	}
	member, err := requireIdentifier(expression.Member)
	if err != nil {
		return 0, err
	}
	typeID := lower.dynamicType()
	result := lower.newRegister(typeID)
	return result, lower.emit(expression, semanticabi.OpGetMemberValue, result, typeID, receiver, lower.tables.symbol(member.Name))
}

func (lower *lowerer) lowerCall(call *ast.FunctionCall) (uint32, error) {
	if result, handled, err := lower.lowerGeneratorControl(call); handled {
		return result, err
	}
	if lower.callByValue(call.Callee) {
		callee, err := lower.lowerExpression(call.Callee)
		if err != nil {
			return 0, err
		}
		arguments := make([]uint32, 0, len(call.Arguments))
		for _, argument := range call.Arguments {
			value, argumentErr := lower.lowerExpression(argument)
			if argumentErr != nil {
				return 0, argumentErr
			}
			arguments = append(arguments, value)
		}
		returnType := lower.dynamicType()
		result := lower.newRegister(returnType)
		operands := []uint32{result, callee, returnType}
		operands = append(operands, arguments...)
		return result, lower.emit(call, semanticabi.OpInvokeValue, operands...)
	}
	if capabilityName, returnName, effectKind, receiver, ok := lower.hostCapability(call.Callee); ok {
		arguments := make([]uint32, 0, len(call.Arguments)+1)
		if receiver != nil {
			value, err := lower.lowerExpression(receiver)
			if err != nil {
				return 0, err
			}
			arguments = append(arguments, value)
		}
		for _, argument := range call.Arguments {
			value, err := lower.lowerExpression(argument)
			if err != nil {
				return 0, err
			}
			arguments = append(arguments, value)
		}
		return lower.lowerHostEffect(call, capabilityName, returnName, effectKind, arguments)
	}
	targetKind, packageName, ownerType, targetName, returnType, arguments, err := lower.resolveCall(call)
	if err != nil {
		return 0, err
	}
	target := lower.tables.callTarget(targetKind, packageName, ownerType, targetName, uint32(len(arguments)), returnType)
	result := lower.newRegister(returnType)
	operands := []uint32{result, target, returnType}
	operands = append(operands, arguments...)
	return result, lower.emit(call, semanticabi.OpInvoke, operands...)
}

func (lower *lowerer) callByValue(callee ast.Expression) bool {
	if _, ok := callee.(*ast.LambdaExpression); ok {
		return true
	}
	identifier, ok := callee.(*ast.Identifier)
	if !ok {
		return false
	}
	_, found := lower.lookup(identifier.Name)
	return found
}

func (lower *lowerer) lowerLambda(lambda *ast.LambdaExpression) (uint32, error) {
	return lower.lowerLambdaWithPlaceholders(lambda, nil)
}

func (lower *lowerer) lowerLambdaWithPlaceholders(
	lambda *ast.LambdaExpression,
	placeholderParameters []string,
) (uint32, error) {
	if lambda == nil || lambda.Body == nil {
		return 0, fmt.Errorf("semanticabi flow: empty lambda expression")
	}
	captures := lower.lambdaCaptureBindings(lambda)
	captureSpecs := make([]CaptureSpec, len(captures))
	captureNames := make([]uint32, len(captures))
	captureRegisters := make([]uint32, len(captures))
	for index, capture := range captures {
		captureSpecs[index] = CaptureSpec{
			Name: capture.name,
			Type: lower.image.Strings[lower.image.Types[capture.value.typeID].Name],
		}
		captureNames[index] = lower.tables.symbol(capture.name)
		captureRegisters[index] = capture.value.register
	}
	name := fmt.Sprintf("__able_lambda_%d", len(lower.image.Callables))
	body := []ast.Statement{lambda.Body}
	if block, ok := lambda.Body.(*ast.BlockExpression); ok {
		body = append([]ast.Statement(nil), block.Body...)
	}
	function := ast.Fn(
		name,
		lambda.Params,
		body,
		lambda.ReturnType,
		lambda.GenericParams,
		lambda.WhereClause,
		false,
		true,
	)
	module := *lower.module
	module.Body = append([]ast.Statement{function}, lower.module.Body...)
	sourcePath := lower.image.Strings[lower.tables.sourcePathIndex]
	image, _, err := LowerFunctionWithOptions(
		&module,
		name,
		sourcePath,
		lower.image.Header.ProgramID,
		Options{
			HostFunctions:                lower.hostFunctions,
			HostEffects:                  lower.hostEffects,
			Captures:                     captureSpecs,
			InterfaceTypes:               lower.interfaceTypes,
			PlaceholderParameters:        append([]string(nil), placeholderParameters...),
			CheckedPrimitiveLiteralTypes: lower.checkedPrimitiveLiteralTypes,
		},
	)
	if err != nil {
		return 0, fmt.Errorf("semanticabi flow: lower lambda body: %w", err)
	}
	encoded, err := semanticabi.Encode(image)
	if err != nil {
		return 0, fmt.Errorf("semanticabi flow: encode lambda body: %w", err)
	}
	callable := uint32(len(lower.image.Callables))
	flags := uint32(0)
	if len(placeholderParameters) != 0 {
		flags |= semanticabi.CallableFlagPlaceholder
	}
	lower.image.Callables = append(lower.image.Callables, semanticabi.CallableRecord{
		CaptureNames: captureNames,
		Code:         encoded,
		CodeIdentity: sha256.Sum256(encoded),
		Flags:        flags,
	})
	resultType := lower.dynamicType()
	result := lower.newRegister(resultType)
	operands := []uint32{result, callable, resultType}
	operands = append(operands, captureRegisters...)
	return result, lower.emit(lambda, semanticabi.OpMakeClosure, operands...)
}

func (lower *lowerer) lambdaCaptureBindings(lambda *ast.LambdaExpression) []capturedBinding {
	locals := make(map[string]bool)
	for _, parameter := range lambda.Params {
		if name, ok := patternBindingName(parameter.Name); ok {
			locals[name] = true
		}
	}
	ast.Walk(lambda.Body, func(node ast.Node) bool {
		if _, ok := node.(*ast.LambdaExpression); ok {
			return false
		}
		assignment, ok := node.(*ast.AssignmentExpression)
		if !ok || assignment.Operator != ast.AssignmentDeclare {
			return true
		}
		if name, _, valid := assignmentTargetInfo(assignment.Left); valid {
			locals[name] = true
		}
		return true
	})
	references := make(map[string]bool)
	ast.Walk(lambda.Body, func(node ast.Node) bool {
		if identifier, ok := node.(*ast.Identifier); ok {
			references[identifier.Name] = true
		}
		return true
	})
	available := lower.captureBindings()
	result := make([]capturedBinding, 0, len(available))
	for _, capture := range available {
		if references[capture.name] && !locals[capture.name] {
			result = append(result, capture)
		}
	}
	return result
}

func (lower *lowerer) resolveCall(call *ast.FunctionCall) (semanticabi.CallTargetKind, string, uint32, string, uint32, []uint32, error) {
	name := expressionName(call.Callee)
	arguments := make([]uint32, 0, len(call.Arguments)+1)
	if qualifier, member, ok := splitQualified(name); ok {
		if receiver, found := lower.lookup(qualifier); found {
			arguments = append(arguments, receiver.register)
			for _, argument := range call.Arguments {
				value, err := lower.lowerExpression(argument)
				if err != nil {
					return 0, "", 0, "", 0, nil, err
				}
				arguments = append(arguments, value)
			}
			return semanticabi.CallTargetMember, "", receiver.typeID, member, lower.dynamicType(), arguments, nil
		}
		if packageName, imported := lower.imports[qualifier]; imported {
			for _, argument := range call.Arguments {
				value, err := lower.lowerExpression(argument)
				if err != nil {
					return 0, "", 0, "", 0, nil, err
				}
				arguments = append(arguments, value)
			}
			ownerType := lower.tables.typeIndex(qualifier)
			return semanticabi.CallTargetImported, packageName, ownerType, member, lower.dynamicType(), arguments, nil
		}
	}
	if memberCall, ok := call.Callee.(*ast.MemberAccessExpression); ok {
		receiver, err := lower.lowerExpression(memberCall.Object)
		if err != nil {
			return 0, "", 0, "", 0, nil, err
		}
		member, err := requireIdentifier(memberCall.Member)
		if err != nil {
			return 0, "", 0, "", 0, nil, err
		}
		arguments = append(arguments, receiver)
		for _, argument := range call.Arguments {
			value, err := lower.lowerExpression(argument)
			if err != nil {
				return 0, "", 0, "", 0, nil, err
			}
			arguments = append(arguments, value)
		}
		ownerType := lower.registerType(receiver)
		return semanticabi.CallTargetMember, "", ownerType, member.Name, lower.dynamicType(), arguments, nil
	}
	for _, argument := range call.Arguments {
		value, err := lower.lowerExpression(argument)
		if err != nil {
			return 0, "", 0, "", 0, nil, err
		}
		arguments = append(arguments, value)
	}
	if returnName, ok := lower.localReturns[name]; ok {
		return semanticabi.CallTargetLocal, lower.packageName, semanticabi.NoIndex, name, lower.tables.typeIndex(returnName), arguments, nil
	}
	return semanticabi.CallTargetBuiltin, "", semanticabi.NoIndex, name, lower.dynamicType(), arguments, nil
}

func (lower *lowerer) lowerHostEffect(node ast.Node, name, returnName string, effectKind uint32, arguments []uint32) (uint32, error) {
	returnType := lower.tables.typeIndex(returnName)
	result := lower.newRegister(returnType)
	capability := lower.tables.capability(name, effectKind)
	origin := lower.current
	continuation := lower.newBlock()
	operands := []uint32{result, capability, returnType, continuation}
	operands = append(operands, arguments...)
	if err := lower.emitTo(origin, node, semanticabi.OpHostEffectResume, operands...); err != nil {
		return 0, err
	}
	lower.setCurrent(continuation)
	lower.coverage.HostEffects = appendUnique(lower.coverage.HostEffects, name)
	return result, nil
}

func (lower *lowerer) lowerAwait(expression *ast.AwaitExpression) (uint32, error) {
	iterable, err := lower.lowerExpression(expression.Expression)
	if err != nil {
		return 0, err
	}
	return lower.lowerHostEffect(
		expression,
		"able.host.future.await",
		"dynamic",
		uint32(semanticabi.ProgramEffectFuture),
		[]uint32{iterable},
	)
}

func (lower *lowerer) lowerSpawn(expression *ast.SpawnExpression) (uint32, error) {
	if expression == nil || expression.Expression == nil {
		return 0, fmt.Errorf("semanticabi flow: empty spawn expression")
	}
	captures := lower.captureBindings()
	parameters := make([]*ast.FunctionParameter, 0, len(captures))
	arguments := make([]uint32, 0, len(captures))
	for _, capture := range captures {
		typeName := lower.image.Strings[lower.image.Types[capture.value.typeID].Name]
		parameters = append(parameters, ast.NewFunctionParameter(ast.ID(capture.name), ast.Ty(typeName)))
		arguments = append(arguments, capture.value.register)
	}
	name := fmt.Sprintf("__able_spawn_%d", len(lower.image.Closures))
	function := ast.Fn(
		name,
		parameters,
		[]ast.Statement{expression.Expression},
		ast.Ty("dynamic"),
		nil,
		nil,
		false,
		true,
	)
	module := *lower.module
	module.Body = append([]ast.Statement{function}, lower.module.Body...)
	sourcePath := lower.image.Strings[lower.tables.sourcePathIndex]
	image, _, err := LowerFunctionWithOptions(
		&module,
		name,
		sourcePath,
		lower.image.Header.ProgramID,
		Options{
			HostFunctions:                lower.hostFunctions,
			HostEffects:                  lower.hostEffects,
			InterfaceTypes:               lower.interfaceTypes,
			CheckedPrimitiveLiteralTypes: lower.checkedPrimitiveLiteralTypes,
		},
	)
	if err != nil {
		return 0, fmt.Errorf("semanticabi flow: lower spawn body: %w", err)
	}
	encoded, err := semanticabi.Encode(image)
	if err != nil {
		return 0, fmt.Errorf("semanticabi flow: encode spawn body: %w", err)
	}
	closure := uint32(len(lower.image.Closures))
	lower.image.Closures = append(lower.image.Closures, encoded)
	returnType := lower.tables.typeIndex("Future")
	result := lower.newRegister(returnType)
	capability := lower.tables.capability(
		"able.host.future.spawn",
		uint32(semanticabi.ProgramEffectFuture),
	)
	origin := lower.current
	continuation := lower.newBlock()
	operands := []uint32{result, capability, returnType, continuation, closure}
	operands = append(operands, arguments...)
	if err := lower.emitTo(origin, expression, semanticabi.OpSpawnResume, operands...); err != nil {
		return 0, err
	}
	lower.setCurrent(continuation)
	lower.coverage.HostEffects = appendUnique(
		lower.coverage.HostEffects,
		"able.host.future.spawn",
	)
	return result, nil
}

type capturedBinding struct {
	name  string
	value binding
}

func (lower *lowerer) captureBindings() []capturedBinding {
	seen := make(map[string]bool)
	result := make([]capturedBinding, 0)
	for index := len(lower.scopes) - 1; index >= 0; index-- {
		names := make([]string, 0, len(lower.scopes[index]))
		for name := range lower.scopes[index] {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			if seen[name] {
				continue
			}
			seen[name] = true
			result = append(result, capturedBinding{
				name: name, value: lower.scopes[index][name],
			})
		}
	}
	return result
}

func splitQualified(name string) (string, string, bool) {
	index := strings.LastIndexByte(name, '.')
	if index <= 0 || index == len(name)-1 {
		return "", "", false
	}
	return name[:index], name[index+1:], true
}
