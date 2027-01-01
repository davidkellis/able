package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

func (c *Checker) checkWhileLoop(env *Environment, loop *ast.WhileLoop, expected Type) ([]Diagnostic, Type) {
	if loop == nil {
		return nil, PrimitiveType{Kind: PrimitiveNil}
	}
	diags := c.placeholderLoopDiagnostics(loop.Condition, "while", "while ... { ... }")
	if diags != nil {
		c.infer.set(loop, UnknownType{})
		return diags, UnknownType{}
	}

	// Names a condition introduces are scoped to the loop body (spec 8.2.1).
	condEnv := env.Extend()
	c.markConditionAssignment(loop.Condition)
	condDiags, condType := c.checkExpression(condEnv, loop.Condition)
	diags = append(append(diags, condDiags...), c.checkCondition("while", loop.Condition, condType)...)

	c.pushLoop(expected, !conditionAlwaysTrue(loop.Condition))
	if loop.Body != nil {
		bodyEnv := condEnv.Extend()
		bodyDiags, _ := c.checkExpression(bodyEnv, loop.Body)
		diags = append(diags, bodyDiags...)
		diags = append(diags, c.unusedError(loop.Body)...)
	}
	// The loop's value is its exiting break's, or void when it completes
	// (spec 8.2.1, 8.2.2); the body's own value is discarded.
	resultDiags, resultType := c.breakTargetType(c.popBreakTarget())
	diags = append(diags, resultDiags...)
	c.infer.set(loop, resultType)
	return diags, resultType
}

func conditionAlwaysTrue(condition ast.Expression) bool {
	literal, ok := condition.(*ast.BooleanLiteral)
	return ok && literal.Value
}

// checkBlockStatement checks a statement that is not an expression. The last
// one of a block gives the block its value when it is a loop.
func (c *Checker) checkBlockStatement(env *Environment, stmt ast.Statement, last bool, expected Type) ([]Diagnostic, Type) {
	if last {
		switch loop := stmt.(type) {
		case *ast.WhileLoop:
			return c.checkWhileLoop(env, loop, expected)
		case *ast.ForLoop:
			return c.checkForLoop(env, loop, expected)
		}
	}
	return c.checkStatement(env, stmt), nil
}

func (c *Checker) checkForLoop(env *Environment, loop *ast.ForLoop, expected Type) ([]Diagnostic, Type) {
	if loop == nil {
		return nil, PrimitiveType{Kind: PrimitiveNil}
	}

	diags := c.placeholderLoopDiagnostics(loop.Iterable, "for", "for y in ... { ... }")
	if diags != nil {
		c.infer.set(loop, UnknownType{})
		return diags, UnknownType{}
	}

	converts := c.convertingLoopPattern(loop)
	var literal Type
	if _, array := loop.Iterable.(*ast.ArrayLiteral); array && converts != nil && OpenLiteral(loop.Iterable) {
		if number, ok := primitiveNumericTarget(converts); ok {
			literal = ArrayType{Element: number} // its numbers take the type
		}
	}
	iterDiags, iterableType := c.checkExpressionWithExpectedType(env, loop.Iterable, literal)
	diags = append(diags, iterDiags...)
	elementType, ok, iterableDetail := c.checkedIterableElement(iterableType)
	if !ok {
		if iterableType == nil || isUnknownType(iterableType) {
			elementType = UnknownType{}
		} else {
			element := Type(UnknownType{})
			if known, native := iterableElementType(iterableType); native {
				element = known
			}
			note := c.hiddenNote(iterableType, []Type{element}, "Iterable", "Iterator")
			if isStringType(iterableType) {
				note = stringPartsNote
			}
			if note == "" {
				note = c.differingElementsNote(iterableType)
			}
			if advice := taskNote(loop.Iterable, iterableType); advice != "" {
				note = advice
			}
			if note == "" {
				note = "; no implementation of Iterable for it is declared or imported here"
			}
			message := fmt.Sprintf("typechecker: for-loop iterable must be array, range, or iterator, got %s%s", typeName(iterableType), note)
			if iterableDetail != "" {
				message = iterableDetail
			}
			if several := c.severalIterationsMessage(iterableType); several != "" {
				message = several
			}
			diags = append(diags, Diagnostic{
				Message: message,
				Node:    loop.Iterable,
			})
			elementType = UnknownType{}
		}
	}
	if elementType == nil {
		elementType = UnknownType{}
	}

	loopEnv := env.Extend()
	if converts != nil && !isUnknownType(elementType) && !c.forPatternNarrows(elementType, converts) && c.typeAssignableInExpectedContext(elementType, converts) {
		elementType = converts // as a declaration does
	}
	misfit := literal != nil && isNumericType(elementType) && !sameType(elementType, converts) // named below
	if patternDiags := c.validateForLoopPattern(loop.Pattern, elementType); len(patternDiags) != 0 && !misfit {
		diags = append(diags, patternDiags...)
	} else {
		diags = append(diags, c.refutableForPatternDiagnostics(env, loop.Pattern, elementType)...)
	}
	if target, ok := loop.Pattern.(ast.AssignmentTarget); ok {
		diags = append(diags, c.bindWholePattern(loopEnv, target, elementType, true, nil)...)
	} else if loop.Pattern != nil {
		if node, ok := loop.Pattern.(ast.Node); ok {
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: unsupported loop pattern %T", loop.Pattern),
				Node:    node,
			})
		}
	}

	c.pushLoop(expected, true)
	if loop.Body != nil {
		bodyDiags, _ := c.checkExpression(loopEnv, loop.Body)
		diags = append(diags, bodyDiags...)
		diags = append(diags, c.unusedError(loop.Body)...)
	}
	// The loop's value is its exiting break's, or void when it completes
	// (spec 8.2.1, 8.2.2); the body's own value is discarded.
	resultDiags, resultType := c.breakTargetType(c.popBreakTarget())
	diags = append(diags, resultDiags...)
	c.infer.set(loop, resultType)
	return diags, resultType
}

func (c *Checker) checkLoopExpression(env *Environment, loop *ast.LoopExpression, expected Type) ([]Diagnostic, Type) {
	if loop == nil {
		return nil, PrimitiveType{Kind: PrimitiveNil}
	}
	var diags []Diagnostic
	bodyEnv := env.Extend()
	c.pushLoop(expected, false)
	if loop.Body != nil {
		bodyDiags, _ := c.checkExpression(bodyEnv, loop.Body)
		diags = append(diags, bodyDiags...)
		diags = append(diags, c.unusedError(loop.Body)...)
	}
	// A loop's value is its exiting break's (spec 8.2.3); the body's own value
	// is discarded. Without a break the loop never completes normally.
	resultDiags, resultType := c.breakTargetType(c.popBreakTarget())
	diags = append(diags, resultDiags...)
	c.infer.set(loop, resultType)
	return diags, resultType
}

// convertingLoopPattern is the type that the head of a loop gives a name.
func (c *Checker) convertingLoopPattern(loop *ast.ForLoop) Type {
	typed, ok := loop.Pattern.(*ast.TypedPattern)
	if !ok || typed.TypeAnnotation == nil {
		return nil
	}
	if name, ok := typed.Pattern.(*ast.Identifier); !ok || name.Name == "_" {
		return nil
	}
	typ := c.resolveTypeReference(typed.TypeAnnotation)
	if typ == nil || isUnknownType(typ) {
		return nil
	}
	return typ
}

// forPatternNarrows reports a type that only some elements have.
func (c *Checker) forPatternNarrows(element, want Type) bool {
	members, known := c.patternCoverageComponents(element)
	return known && len(members) > 1 && !typeAssignable(element, want)
}

func (c *Checker) validateForLoopPattern(pattern ast.Pattern, elementType Type) []Diagnostic {
	if pattern == nil || elementType == nil || isUnknownType(elementType) {
		return nil
	}
	typed, ok := pattern.(*ast.TypedPattern)
	if !ok || typed.TypeAnnotation == nil {
		return nil
	}
	expected := c.resolveTypeReference(typed.TypeAnnotation)
	if expected == nil || isUnknownType(expected) {
		return nil
	}
	if typeAssignable(elementType, expected) && typeAssignable(expected, elementType) {
		return nil
	}
	if members, known := c.patternCoverageComponents(elementType); known && len(members) > 1 && typeAssignable(expected, elementType) {
		return nil // one alternative of a union: reported as a narrowing pattern
	}
	return []Diagnostic{{
		Message: fmt.Sprintf(
			"typechecker: for-loop pattern expects type %s, got %s",
			typeName(expected),
			typeName(elementType),
		),
		Node: typed,
	}}
}

func (c *Checker) checkBreakpointExpression(env *Environment, expr *ast.BreakpointExpression, expected Type) ([]Diagnostic, Type) {
	if expr == nil {
		return nil, UnknownType{}
	}
	var diags []Diagnostic
	if expr.Label == nil {
		diags = append(diags, Diagnostic{
			Message: "typechecker: breakpoint requires a label",
			Node:    expr,
		})
		c.infer.set(expr, UnknownType{})
		return diags, UnknownType{}
	}
	label := expr.Label.Name
	if label == "" {
		diags = append(diags, Diagnostic{
			Message: "typechecker: breakpoint label cannot be empty",
			Node:    expr,
		})
	}
	c.pushBreakpoint(label, expected)
	bodyDiags, bodyType := c.checkExpressionWithExpectedType(env, expr.Body, expected)
	target := c.popBreakTarget()
	diags = append(diags, bodyDiags...)
	if !blockExits(expr.Body) {
		target.record(expr, expr.Body, bodyType)
	}
	resultDiags, resultType := c.breakTargetType(target)
	diags = append(diags, resultDiags...)
	c.infer.set(expr, resultType)
	return diags, resultType
}

func (c *Checker) checkBreakStatement(env *Environment, stmt *ast.BreakStatement) []Diagnostic {
	if stmt == nil {
		return nil
	}
	var diags []Diagnostic
	var target *breakTarget
	if stmt.Label != nil && stmt.Label.Name != "" {
		if target = c.enclosingBreakpoint(stmt.Label.Name); target == nil {
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: unknown break label '%s'", stmt.Label.Name),
				Node:    stmt,
			})
		}
	} else if target = c.enclosingLoop(); target == nil {
		diags = append(diags, Diagnostic{
			Message: "typechecker: break statement must appear inside a loop",
			Node:    stmt,
		})
	}
	breakType := Type(PrimitiveType{Kind: PrimitiveNil})
	if stmt.Value != nil {
		var expected Type
		if target != nil {
			expected = target.expected
		}
		valueDiags, valueType := c.checkExpressionWithExpectedType(env, stmt.Value, expected)
		diags = append(diags, valueDiags...)
		breakType = valueType
		if breakType == nil {
			breakType = UnknownType{}
		}
	}
	if target != nil {
		target.record(stmt, stmt.Value, breakType)
	}
	c.infer.set(stmt, PrimitiveType{Kind: PrimitiveNil})
	return diags
}

func (c *Checker) checkContinueStatement(stmt *ast.ContinueStatement) []Diagnostic {
	if stmt == nil {
		return nil
	}
	var diags []Diagnostic
	if c.enclosingLoop() == nil {
		diags = append(diags, Diagnostic{
			Message: "typechecker: continue statement must appear inside a loop",
			Node:    stmt,
		})
	}
	if stmt.Label != nil {
		diags = append(diags, Diagnostic{
			Message: "typechecker: labeled continue is not supported",
			Node:    stmt,
		})
	}
	c.infer.set(stmt, PrimitiveType{Kind: PrimitiveNil})
	return diags
}
