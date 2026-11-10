package parser

import sitter "github.com/tree-sitter/go-tree-sitter"

// A mismatched closing delimiter cannot be repaired by more input. Tree-sitter
// may wrap such a token in an ERROR extending to EOF; that alone is not an
// incomplete statement. Inspect parser tokens, not a second source lexer.
func invalidDelimiterPrefix(root *sitter.Node, source []byte) bool {
	var opens []string
	invalid := false
	var visit func(*sitter.Node)
	visit = func(node *sitter.Node) {
		if node == nil || node.IsMissing() || invalid {
			return
		}
		switch nodeKind(node) {
		case "string_literal", "char_literal", "interpolated_string", "comment":
			if !node.HasError() {
				return
			}
		}
		if node.ChildCount() == 0 {
			switch nodeKind(node) {
			case "(", "[", "{":
				opens = append(opens, nodeKind(node))
			case ")", "]", "}":
				want := map[string]string{")": "(", "]": "[", "}": "{"}[nodeKind(node)]
				if len(opens) == 0 || opens[len(opens)-1] != want {
					invalid = true
					return
				}
				opens = opens[:len(opens)-1]
			default:
				if node.IsError() && node.EndByte() <= uint(len(source)) {
					text := string(source[node.StartByte():node.EndByte()])
					if text == "\\" || text == "\x00" {
						invalid = true
					}
				}
			}
		}
		for index := uint(0); index < node.ChildCount(); index++ {
			visit(node.Child(index))
		}
	}
	visit(root)
	return invalid
}
