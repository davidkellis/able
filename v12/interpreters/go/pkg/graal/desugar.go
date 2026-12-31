package graal

import "able/interpreter-go/pkg/ast"

// desugarSyntax rewrites forms under root that are other syntax in disguise, so
// lowering and inference see only the latter:
//   - `v match? { clauses }` (spec 8.1.2: nil when no clause matches) becomes
//     `v match { clauses, case _ => nil }`, an ordinary match of type ?T;
//   - `p.0(args)` calls the value of a positional field. No method can have
//     that name, so the callee becomes the expression `do { p.0 }`.
//
// The compiler lowers its own AST, so rewriting in place is safe; it is
// idempotent.
func desugarSyntax(root ast.Node) {
	if root == nil {
		return
	}
	ast.Walk(root, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.FunctionDefinition:
			markTailCalls(n.ID, n.ReturnType, n.Body)
		case *ast.FunctionSignature:
			markTailCalls(n.Name, n.ReturnType, n.DefaultImpl)
		case *ast.MatchExpression:
			if n.Optional {
				n.Optional = false
				n.Clauses = append(n.Clauses, ast.NewMatchClause(ast.NewWildcardPattern(), ast.NewNilLiteral(), nil))
			}
		case *ast.FunctionCall:
			member, ok := n.Callee.(*ast.MemberAccessExpression)
			if !ok {
				break
			}
			if _, positional := member.Member.(*ast.IntegerLiteral); positional {
				field := ast.NewBlockExpression([]ast.Statement{member})
				ast.SetSpan(field, member.Span())
				n.Callee = field
			}
		}
		return true
	})
}
