package graal

import "able/interpreter-go/pkg/ast"

// liveClauses are the clauses of a match without those whose array pattern,
// struct pattern without a name or plain type cannot match the subject in this
// instance of a generic function: nothing gives the names they bind a type, and
// the value of the match is never theirs. The checker rejects
// such a clause where the subject's type is not a type parameter (spec 5.2.8).
func (g *gen) liveClauses(expr *ast.MatchExpression) []*ast.MatchClause {
	shaped := false
	for _, clause := range expr.Clauses {
		shaped = shaped || clause != nil && (shapePattern(clause.Pattern) || g.fn.subst != nil && typedClause(clause.Pattern))
	}
	if !shaped {
		return expr.Clauses
	}
	if live, known := g.liveMatchClauses[expr]; known {
		return live
	}
	subject, err := g.matchInputType(expr)
	if err != nil {
		return expr.Clauses
	}
	live := make([]*ast.MatchClause, 0, len(expr.Clauses))
	for _, clause := range expr.Clauses {
		if clause == nil || !shapeCannotMatch(clause.Pattern, subject) && !g.instanceCannotMatch(clause.Pattern, subject) {
			live = append(live, clause)
		}
	}
	if len(live) == 0 {
		live = expr.Clauses
	}
	if g.liveMatchClauses == nil {
		g.liveMatchClauses = map[*ast.MatchExpression][]*ast.MatchClause{}
	}
	g.liveMatchClauses[expr] = live
	return live
}

func typedClause(pattern ast.Pattern) bool {
	_, typed := pattern.(*ast.TypedPattern)
	return typed
}

// instanceCannotMatch reports `case s: String` where x is an i32 here, in a
// function that is called with a String too.
func (g *gen) instanceCannotMatch(pattern ast.Pattern, subject valType) bool {
	typed, ok := pattern.(*ast.TypedPattern)
	if !ok || g.fn.subst == nil {
		return false
	}
	typ, err := g.testedType(typed.TypeAnnotation)
	return err == nil && g.distinctPlain(valueType(typ), subject)
}

func shapePattern(pattern ast.Pattern) bool {
	switch p := pattern.(type) {
	case *ast.ArrayPattern:
		return true
	case *ast.StructPattern:
		return p.StructType == nil
	}
	return false
}

func shapeCannotMatch(pattern ast.Pattern, subject valType) bool {
	if !shapePattern(pattern) {
		return false
	}
	for _, alternative := range patternAlternatives(subject) {
		array, isArray := pattern.(*ast.ArrayPattern)
		switch alternative.kind {
		case kindInterface, kindFieldValue, kindDyn, kindNever, kindFuture:
			return false
		case kindArray:
			if isArray && (alternative.elem == nil || !elementsCannotMatch(array, *alternative.elem)) {
				return false
			}
		case kindStruct:
			layout := allStructs[alternative.class]
			if fields, named := pattern.(*ast.StructPattern); named && (layout == nil || structPatternShapeFits(fields, layout)) {
				return false
			}
		}
	}
	return true
}

func elementsCannotMatch(pattern *ast.ArrayPattern, element valType) bool {
	for _, nested := range pattern.Elements {
		if shapeCannotMatch(nested, element) {
			return true
		}
	}
	return false
}
