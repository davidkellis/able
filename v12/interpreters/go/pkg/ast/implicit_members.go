package ast

// UnboundImplicitMembers finds #member expressions without a lexical first
// parameter. A pipe keeps the enclosing function's context; nested functions
// establish their own, including the absence of parameters.
func UnboundImplicitMembers(root Node) []*ImplicitMemberExpression {
	var result []*ImplicitMemberExpression
	var walk func(Node, bool)
	walk = func(root Node, hasParameter bool) {
		Walk(root, func(node Node) bool {
			switch n := node.(type) {
			case *FunctionDefinition:
				walk(n.Body, n.IsMethodShorthand || len(n.Params) > 0)
				return false
			case *LambdaExpression:
				walk(n.Body, len(n.Params) > 0)
				return false
			case *ImplicitMemberExpression:
				if !hasParameter && n.Member != nil {
					result = append(result, n)
				}
			}
			return true
		})
	}
	walk(root, false)
	return result
}

// MisplacedMethodShorthands finds `fn #name` definitions outside methods and
// impl blocks (spec 7.6.2).
func MisplacedMethodShorthands(root Node) []*FunctionDefinition {
	var result []*FunctionDefinition
	allowed := map[*FunctionDefinition]bool{}
	Walk(root, func(node Node) bool {
		switch n := node.(type) {
		case *MethodsDefinition:
			for _, definition := range n.Definitions {
				allowed[definition] = true
			}
		case *ImplementationDefinition:
			for _, definition := range n.Definitions {
				allowed[definition] = true
			}
		case *FunctionDefinition:
			if n.IsMethodShorthand && !allowed[n] && n.ID != nil {
				result = append(result, n)
			}
		}
		return true
	})
	return result
}

// PlaceholderReceiver reports a receiver expression built directly on @. A
// member call on that receiver belongs to the same placeholder lambda. A
// nested call retains its own boundary, such as add(@, 1)(value).
func PlaceholderReceiver(expr Expression) bool {
	switch n := expr.(type) {
	case *PlaceholderExpression:
		return true
	case *MemberAccessExpression:
		return PlaceholderReceiver(n.Object)
	case *IndexExpression:
		return PlaceholderReceiver(n.Object)
	case *TypeCastExpression:
		return PlaceholderReceiver(n.Expression)
	}
	return false
}
