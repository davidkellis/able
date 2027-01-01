package typechecker

import (
	"maps"
	"slices"

	"able/interpreter-go/pkg/ast"
)

// speculativeChecker returns a copy of c whose checks leave c unchanged: it
// has its own inference records, pending work and report de-duplication, so
// a body can be checked against provisional types and the results discarded.
// Declarations (functionDecls, the global environment) stay shared.
func (c *Checker) speculativeChecker() *Checker {
	s := *c
	s.tentative = true
	s.infer = maps.Clone(c.infer)
	s.unusedFunctions = map[ast.Expression]string{}
	s.laterUseTypes = maps.Clone(c.laterUseTypes)
	s.boundReceivers = maps.Clone(c.boundReceivers)
	s.literalTypes = maps.Clone(c.literalTypes)
	s.failures = maps.Clone(c.failures)
	s.droppedAssignments = maps.Clone(c.droppedAssignments)
	s.methodSelections = maps.Clone(c.methodSelections)
	s.callableSelections = maps.Clone(c.callableSelections)
	s.patternCoverage = maps.Clone(c.patternCoverage)
	s.inferredTypeLabels = maps.Clone(c.inferredTypeLabels)
	s.unknownTypes = maps.Clone(c.unknownTypes)
	s.conditionAssignments = maps.Clone(c.conditionAssignments)
	s.completing = maps.Clone(c.completing)
	s.completingAssignments = maps.Clone(c.completingAssignments)
	s.negatedLiterals = maps.Clone(c.negatedLiterals)
	s.structBoundsChecked = maps.Clone(c.structBoundsChecked)
	s.structBoundFailures = maps.Clone(c.structBoundFailures)
	s.constraintProofs = maps.Clone(c.constraintProofs)
	s.constraintProofStack = slices.Clone(c.constraintProofStack)
	s.returnTypeStack = slices.Clone(c.returnTypeStack)
	s.propagatedFailureStack = slices.Clone(c.propagatedFailureStack)
	s.functionGenericStack = slices.Clone(c.functionGenericStack)
	s.breakTargets = cloneBreakTargets(c.breakTargets)
	s.implementations = slices.Clone(c.implementations)
	s.methodSets = slices.Clone(c.methodSets)
	s.obligations = slices.Clone(c.obligations)
	s.constraintStack = slices.Clone(c.constraintStack)
	s.pendingGenericLiterals = slices.Clone(c.pendingGenericLiterals)
	s.pendingDiagnostics = slices.Clone(c.pendingDiagnostics)
	s.pendingLocals = slices.Clone(c.pendingLocals)
	s.openValues = slices.Clone(c.openValues)
	s.openUsing = maps.Clone(c.openUsing)
	s.publicDeclarations = slices.Clone(c.publicDeclarations)
	s.blockImports = slices.Clone(c.blockImports)
	s.receiverChecks = maps.Clone(c.receiverChecks)
	s.openCallScopes = maps.Clone(c.openCallScopes)
	s.genericLiterals = newGenericLiteralRegistry()
	return &s
}

// callAnnotations saves what checking writes onto call nodes (inferred type
// arguments, placeholder argument marks) so a speculative check can be undone.
type callAnnotations map[*ast.FunctionCall]callAnnotation

type callAnnotation struct {
	typeArguments []ast.TypeExpression
	placeholders  []bool
}

func saveCallAnnotations(nodes ...ast.Node) callAnnotations {
	saved := callAnnotations{}
	for _, root := range nodes {
		ast.Walk(root, func(node ast.Node) bool {
			if call, ok := node.(*ast.FunctionCall); ok && call != nil {
				saved[call] = callAnnotation{typeArguments: call.TypeArguments, placeholders: call.PlaceholderCallableArgs}
			}
			return true
		})
	}
	return saved
}

func (saved callAnnotations) restore() {
	for call, annotation := range saved {
		call.TypeArguments = annotation.typeArguments
		call.PlaceholderCallableArgs = annotation.placeholders
	}
}
