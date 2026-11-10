package parser

import sitter "github.com/tree-sitter/go-tree-sitter"

// Grammar precedence wrappers have one named child. Stop at an explicit group
// before AST mapping erases parentheses; a cleanup suffix outside that group
// monitors the entire assignment, including the final write.
func groupedExpressionNode(node *sitter.Node) bool {
	for node != nil {
		if nodeKind(node) == "parenthesized_expression" {
			return true
		}
		if node.NamedChildCount() != 1 {
			return false
		}
		node = node.NamedChild(0)
	}
	return false
}
