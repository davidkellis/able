package graal

import "able/interpreter-go/pkg/ast"

// desugarOptionalMatches rewrites each `v match? { clauses }` under root
// (spec 8.1.2: nil when no clause matches) to `v match { clauses, case _ =>
// nil }`, so lowering and inference see an ordinary match of type ?T. The
// compiler lowers its own AST, so rewriting in place is safe; it is
// idempotent.
func desugarOptionalMatches(root ast.Node) {
	if root == nil {
		return
	}
	ast.Walk(root, func(node ast.Node) bool {
		if match, ok := node.(*ast.MatchExpression); ok && match.Optional {
			match.Optional = false
			match.Clauses = append(match.Clauses, ast.NewMatchClause(ast.NewWildcardPattern(), ast.NewNilLiteral(), nil))
		}
		return true
	})
}
