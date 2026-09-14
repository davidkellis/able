package flow

import (
	"crypto/sha256"
	"fmt"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/pkg/ast"
)

func (lower *lowerer) lowerIteratorLiteral(
	literal *ast.IteratorLiteral,
) (uint32, error) {
	if literal == nil {
		return 0, fmt.Errorf("semanticabi flow: nil iterator literal")
	}
	bindingName := "gen"
	if literal.Binding != nil && literal.Binding.Name != "" {
		bindingName = literal.Binding.Name
	}
	captures := lower.iteratorCaptureBindings(literal, bindingName)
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
	name := fmt.Sprintf("__able_iterator_%d", len(lower.image.Callables))
	function := ast.Fn(
		name,
		nil,
		append([]ast.Statement(nil), literal.Body...),
		ast.Ty("void"),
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
			Captures:                     captureSpecs,
			InterfaceTypes:               lower.interfaceTypes,
			GeneratorBinding:             bindingName,
			CheckedPrimitiveLiteralTypes: lower.checkedPrimitiveLiteralTypes,
		},
	)
	if err != nil {
		return 0, fmt.Errorf(
			"semanticabi flow: lower iterator body: %w",
			err,
		)
	}
	encoded, err := semanticabi.Encode(image)
	if err != nil {
		return 0, fmt.Errorf(
			"semanticabi flow: encode iterator body: %w",
			err,
		)
	}
	callable := uint32(len(lower.image.Callables))
	lower.image.Callables = append(
		lower.image.Callables,
		semanticabi.CallableRecord{
			CaptureNames: captureNames,
			Code:         encoded,
			CodeIdentity: sha256.Sum256(encoded),
			Flags:        semanticabi.CallableFlagGenerator,
		},
	)
	elementName := typeNameOrDynamic(literal.ElementType)
	resultType := lower.tables.typeIndex("Iterator<" + elementName + ">")
	result := lower.newRegister(resultType)
	operands := []uint32{result, callable, resultType}
	operands = append(operands, captureRegisters...)
	return result, lower.emit(literal, semanticabi.OpMakeIterator, operands...)
}

func (lower *lowerer) lowerGeneratorControl(
	call *ast.FunctionCall,
) (uint32, bool, error) {
	if lower.generatorBinding == "" || call == nil {
		return 0, false, nil
	}
	receiver, member, ok := splitQualified(expressionName(call.Callee))
	if !ok || receiver != lower.generatorBinding && receiver != "gen" {
		return 0, false, nil
	}
	switch member {
	case "yield":
		if len(call.Arguments) != 1 {
			return 0, true, fmt.Errorf(
				"semanticabi flow: gen.yield requires one argument",
			)
		}
		value, err := lower.lowerExpression(call.Arguments[0])
		if err != nil {
			return 0, true, err
		}
		if err := lower.emit(
			call,
			semanticabi.OpGeneratorYield,
			value,
		); err != nil {
			return 0, true, err
		}
		result, err := lower.emitVoid(call)
		return result, true, err
	case "stop":
		if len(call.Arguments) != 0 {
			return 0, true, fmt.Errorf(
				"semanticabi flow: gen.stop accepts no arguments",
			)
		}
		return 0, true, lower.emit(call, semanticabi.OpGeneratorStop)
	default:
		return 0, false, nil
	}
}

func (lower *lowerer) iteratorCaptureBindings(
	literal *ast.IteratorLiteral,
	bindingName string,
) []capturedBinding {
	locals := map[string]bool{bindingName: true, "gen": true}
	body := ast.NewBlockExpression(literal.Body)
	ast.Walk(body, func(node ast.Node) bool {
		if node != body {
			switch node.(type) {
			case *ast.LambdaExpression, *ast.IteratorLiteral:
				return false
			}
		}
		assignment, ok := node.(*ast.AssignmentExpression)
		if ok && assignment.Operator == ast.AssignmentDeclare {
			if name, _, valid := assignmentTargetInfo(assignment.Left); valid {
				locals[name] = true
			}
		}
		return true
	})
	references := make(map[string]bool)
	ast.Walk(body, func(node ast.Node) bool {
		if node != body {
			switch node.(type) {
			case *ast.LambdaExpression, *ast.IteratorLiteral:
				return false
			}
		}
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
