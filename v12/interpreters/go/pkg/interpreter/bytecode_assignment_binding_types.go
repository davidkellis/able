package interpreter

import "able/interpreter-go/pkg/ast"

func (ctx *bytecodeLoweringContext) assignmentBindingType(name string) ast.TypeExpression {
	slot, _, found := ctx.lookupAnySlot(name)
	if !found {
		return nil
	}
	return ctx.slotBindingType(slot)
}

func (ctx *bytecodeLoweringContext) slotBindingType(slot int) ast.TypeExpression {
	if annotation := ctx.slotBindingTypes[slot]; annotation != nil {
		return annotation
	}
	if ctx.frameLayout != nil && slot >= 0 && slot < len(ctx.frameLayout.paramTypes) {
		return ctx.frameLayout.paramTypes[slot]
	}
	return nil
}

func (ctx *bytecodeLoweringContext) rememberSlotBindingType(instr bytecodeInstruction) {
	if ctx.frameLayout == nil {
		return
	}
	assignment, ok := instr.node.(*ast.AssignmentExpression)
	if !ok || instr.name == "" || instr.op != bytecodeOpStoreSlotNew && instr.op != bytecodeOpStoreSlotI32 && instr.op != bytecodeOpStoreSlot && instr.op != bytecodeOpStoreImplicitSlot {
		return
	}
	typed, ok := typedIdentifierPatternFromTarget(assignment.Left)
	if !ok || ctx.slotBindingType(instr.target) != nil {
		return
	}
	if ctx.slotBindingTypes == nil {
		ctx.slotBindingTypes = make(map[int]ast.TypeExpression)
	}
	ctx.slotBindingTypes[instr.target] = typed.TypeAnnotation
}

// Existing primitive proofs may keep their arithmetic/store opcodes when no
// conversion is required. Nominal and composite conversions use the shared
// semantic coercer, including captured interface dictionaries.
func bytecodeAssignmentConversionIsIdentity(ctx *bytecodeLoweringContext, rhs ast.Expression, annotation ast.TypeExpression) bool {
	simple := cachedSimpleTypeName(annotation)
	if simple == "" {
		return false
	}
	want := bytecodeSimpleTypeCheckForName(simple)
	return want != bytecodeSimpleTypeCheckUnknown && bytecodeExpressionSimpleTypeCheck(ctx, rhs) == want
}

func (ctx *bytecodeLoweringContext) emitAssignmentConversion(i *Interpreter, assignment *ast.AssignmentExpression) (ast.TypeExpression, int) {
	expected := i.assignmentDestinationType(assignment.Left, ctx.definitionEnv)
	runtimeBinding := false
	if indexed, ok := assignment.Left.(*ast.IndexExpression); ok && expected == nil {
		if name, ok := indexed.Object.(*ast.Identifier); ok {
			expected = arrayAssignmentElementType(ctx.assignmentBindingType(name.Name))
			runtimeBinding = expected == nil && ctx.frameLayout == nil
		}
	}
	if assignment.Operator == ast.AssignmentAssign && (runtimeBinding || expected != nil && !bytecodeAssignmentConversionIsIdentity(ctx, assignment.Right, expected)) {
		guard := ctx.emit(bytecodeInstruction{op: bytecodeOpConvertAssignment, typeExpr: expected, node: assignment})
		return expected, guard
	}
	return expected, -1
}
