package ast

// UnboundImplicitMembers finds #member expressions without a lexical first
// parameter. A pipe keeps the enclosing function's context; nested functions
// establish their own, including the absence of parameters.
func UnboundImplicitMembers(root Node) []ScopedImplicitMember {
	return implicitMembers(root, false)
}

// LambdaImplicitMembers finds the #member expressions of a lambda's own first
// parameter.
func LambdaImplicitMembers(root Node) []ScopedImplicitMember {
	return implicitMembers(root, true)
}

func implicitMembers(root Node, ofLambdas bool) []ScopedImplicitMember {
	var result []ScopedImplicitMember
	var walk func(Node, bool, bool, string)
	walk = func(root Node, hasParameter, inLambda bool, outer string) {
		Walk(root, func(node Node) bool {
			switch n := node.(type) {
			case *FunctionDefinition:
				walk(n.Body, n.IsMethodShorthand || len(n.Params) > 0, false, firstParameterName(n))
				return false
			case *LambdaExpression:
				walk(n.Body, len(n.Params) > 0, true, outer)
				return false
			case *ImplicitMemberExpression:
				if n.Member != nil && (ofLambdas && hasParameter && inLambda || !ofLambdas && !hasParameter) {
					result = append(result, ScopedImplicitMember{n, outer})
				}
			}
			return true
		})
	}
	walk(root, false, false, "")
	return result
}

// ScopedImplicitMember is a `#name` in its function.
type ScopedImplicitMember struct {
	*ImplicitMemberExpression
	// Outer is the first parameter of the named function around it, if any.
	Outer string
}

func firstParameterName(function *FunctionDefinition) string {
	if function.IsMethodShorthand {
		return "self"
	}
	if len(function.Params) == 0 || function.Params[0] == nil {
		return ""
	}
	name, _ := function.Params[0].Name.(*Identifier)
	if name == nil {
		return ""
	}
	return name.Name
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
