//go:build !(js && wasm)

package typechecker

import (
	"sort"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
)

func (pc *ProgramChecker) freezeProgramRangeSelections(
	program *driver.Program,
	inferred map[string]InferenceMap,
	selections map[string]MethodSelectionMap,
) {
	if pc == nil || program == nil {
		return
	}
	packages := make([]string, 0, len(pc.exports))
	for packageName := range pc.exports {
		packages = append(packages, packageName)
	}
	sort.Strings(packages)
	implementations := make([]ImplementationSpec, 0)
	seen := make(map[*ast.ImplementationDefinition]bool)
	for _, packageName := range packages {
		exported := pc.exports[packageName]
		if exported == nil {
			continue
		}
		for _, implementation := range exported.impls {
			if implementation.Definition == nil || seen[implementation.Definition] {
				continue
			}
			seen[implementation.Definition] = true
			implementations = append(implementations, implementation)
		}
	}
	selector := New()
	selector.implementations = implementations
	for _, module := range program.Modules {
		if module == nil || module.AST == nil {
			continue
		}
		facts := inferred[module.Package]
		selected := selections[module.Package]
		if selected == nil {
			selected = make(MethodSelectionMap)
			selections[module.Package] = selected
		}
		ast.Walk(module.AST, func(node ast.Node) bool {
			expression, ok := node.(*ast.RangeExpression)
			if !ok || selected[expression].Kind != MethodSelectionUnknown {
				return true
			}
			rangeType, ok := facts[expression].(RangeType)
			if !ok || rangeType.Element == nil || isUnknownType(rangeType.Element) {
				return true
			}
			selector.methodSelections = make(MethodSelectionMap)
			selector.recordRangeProtocolImplementation(
				expression,
				facts[expression.Start],
				facts[expression.End],
				rangeType.Element,
			)
			if selection, found := selector.methodSelections[expression]; found {
				selected[expression] = selection
			}
			return true
		})
	}
}
