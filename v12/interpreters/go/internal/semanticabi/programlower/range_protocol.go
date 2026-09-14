package programlower

import (
	"fmt"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
	"able/interpreter-go/pkg/typechecker"
)

func resolveFunctionRangeCalls(
	program *semanticabi.ProgramImage,
	indexes []int,
	function *ast.FunctionDefinition,
	module *driver.Module,
	check typechecker.CheckResult,
	functionIDs map[*ast.FunctionDefinition]uint32,
) error {
	err := resolveMergedRangeCalls(
		program, indexes, rangeExpressionNodes(function.Body),
		module, check, functionIDs,
	)
	if err != nil {
		return fmt.Errorf(
			"semanticabi program lowering: function %s: %w",
			function.ID.Name,
			err,
		)
	}
	return nil
}

func resolveInitializerRangeCalls(
	program *semanticabi.ProgramImage,
	indexes []int,
	expression ast.Expression,
	module *driver.Module,
	initializer uint32,
	check typechecker.CheckResult,
	functionIDs map[*ast.FunctionDefinition]uint32,
) error {
	err := resolveMergedRangeCalls(
		program, indexes, rangeExpressionNodes(expression),
		module, check, functionIDs,
	)
	if err != nil {
		return fmt.Errorf(
			"semanticabi program lowering: package %s initializer %d: %w",
			module.Package,
			initializer,
			err,
		)
	}
	return nil
}

func resolveMergedRangeCalls(
	program *semanticabi.ProgramImage,
	indexes []int,
	nodes []*ast.RangeExpression,
	module *driver.Module,
	check typechecker.CheckResult,
	_ map[*ast.FunctionDefinition]uint32,
) error {
	if len(nodes) != len(indexes) {
		return fmt.Errorf(
			"range catalogue mismatch: nodes=%d image=%d",
			len(nodes),
			len(indexes),
		)
	}
	selections := check.Methods[module.Package]
	hasProgramImplementation := programHasRangeImplementation(program)
	for offset, node := range nodes {
		record := &program.Calls[indexes[offset]]
		selection, ok := selections[node]
		name := "exclusive_range"
		if node.Inclusive {
			name = "inclusive_range"
		}
		target := selectedMethodTarget(selection, name)
		if ok && target != nil {
			// An arbitrary Able implementation may return any Iterable. Until
			// that existential result has a frozen iterator disposition, keep
			// the whole instance on the legacy path rather than bypassing it.
			record.Flags |= semanticabi.ProgramCallDynamic
			addUnresolvedCallFeature(program, record)
			continue
		}
		if !hasProgramImplementation && checkedKernelRange(node, module, check) {
			record.TargetFunction = semanticabi.NoIndex
			record.Flags &^= semanticabi.ProgramCallDynamic
			removeUnresolvedCallFeature(program, record)
			continue
		}
		record.Flags |= semanticabi.ProgramCallDynamic
		addUnresolvedCallFeature(program, record)
	}
	return nil
}

func checkedKernelRange(
	node *ast.RangeExpression,
	module *driver.Module,
	check typechecker.CheckResult,
) bool {
	if node == nil || module == nil {
		return false
	}
	rangeType, ok := check.Inferred[module.Package][node].(typechecker.RangeType)
	if !ok || rangeType.Element == nil {
		return false
	}
	_, ok = rangeType.Element.(typechecker.IntegerType)
	return ok
}

func programHasRangeImplementation(program *semanticabi.ProgramImage) bool {
	for _, definition := range program.Definitions {
		if definition.Kind != semanticabi.ProgramDefinitionImplementation {
			continue
		}
		for index := definition.MemberStart; index < definition.MemberStart+definition.MemberCount; index++ {
			member := program.DefinitionMembers[index]
			if member.Kind == semanticabi.ProgramDefinitionMemberImplementationInterface &&
				programBaseTypeName(program.Strings[member.Name]) == "Range" {
				return true
			}
		}
	}
	return false
}

func rangeExpressionNodes(root ast.Node) []*ast.RangeExpression {
	result := make([]*ast.RangeExpression, 0)
	ast.Walk(root, func(node ast.Node) bool {
		if expression, ok := node.(*ast.RangeExpression); ok {
			result = append(result, expression)
		}
		return true
	})
	return result
}
