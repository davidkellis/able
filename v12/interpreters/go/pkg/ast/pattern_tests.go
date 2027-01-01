package ast

// A typed pattern tests or converts (spec 5.2.7). Where the program goes on
// another way if the pattern fails - a clause, a condition, a declaration with
// `else` - it is a test, and matches only a value that has the type already.
// Elsewhere the value is converted to the type.

// MarkPatternTests marks the typed patterns in pattern as tests, or takes the
// marks away.
func MarkPatternTests(pattern Pattern, tests bool) {
	switch p := pattern.(type) {
	case *TypedPattern:
		if p != nil {
			p.Tests = tests
			MarkPatternTests(p.Pattern, tests)
		}
	case *StructPattern:
		if p == nil {
			return
		}
		for _, field := range p.Fields {
			if field != nil {
				field.Tests = tests
				MarkPatternTests(field.Pattern, tests)
			}
		}
	case *ArrayPattern:
		if p == nil {
			return
		}
		for _, element := range p.Elements {
			MarkPatternTests(element, tests)
		}
	}
}

// markConditionTests marks the pattern of a declaration or assignment that is
// the condition of an if or while. A number literal has no type of its own
// there: it takes the annotation's (`if x: i64 := 5`).
func markConditionTests(condition Expression) {
	assignment, ok := condition.(*AssignmentExpression)
	if !ok || assignment == nil || UntypedNumber(assignment.Right) {
		return
	}
	if pattern, ok := assignment.Left.(Pattern); ok {
		MarkPatternTests(pattern, true)
	}
}

// UntypedNumber reports a number literal without a suffix, or an operation on
// such literals alone.
func UntypedNumber(expr Expression) bool {
	switch e := expr.(type) {
	case *IntegerLiteral:
		return e != nil && e.IntegerType == nil
	case *FloatLiteral:
		return e != nil && e.FloatType == nil
	case *UnaryExpression:
		return e != nil && UntypedNumber(e.Operand)
	case *BinaryExpression:
		return e != nil && UntypedNumber(e.Left) && UntypedNumber(e.Right)
	}
	return false
}

// NewLoopClause builds the clause for the pattern of a `for` loop: like a
// declaration's, it takes every element, so it does not test.
func NewLoopClause(pattern Pattern, body Expression) *MatchClause {
	clause := NewMatchClause(pattern, body, nil)
	MarkPatternTests(pattern, false)
	return clause
}
