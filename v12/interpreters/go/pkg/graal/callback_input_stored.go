package graal

import "able/interpreter-go/pkg/ast"

// Discover input constraints before scanning a stored lambda's initializer.
// Its captures, result and runtime value are still handled at the declaration.
func (g *gen) noteStoredCallbackInputs(name string, lambda *ast.LambdaExpression, following []ast.Statement) error {
	probe := &callbackInputProbe{visiting: map[callbackInputVisit]bool{}, remaining: 128}
	if g.callbackInputs != nil && g.callbackInputs.depth != 0 {
		probe = g.callbackInputs
	}
	var constraints callbackInputConstraints
	aliases, written := callbackInputAliases(following, name)
	for _, statement := range following {
		ast.Walk(statement, func(node ast.Node) bool {
			if _, nested := node.(*ast.FunctionDefinition); nested {
				return false
			}
			if assignment, ok := node.(*ast.AssignmentExpression); ok {
				if id, ok := assignment.Right.(*ast.Identifier); ok && aliases[id.Name] {
					if inputs, found := g.callbackStoreInputs(assignment); found {
						constraints.add(inputs)
					}
				}
			}
			call, ok := node.(*ast.FunctionCall)
			if !ok {
				return true
			}
			for index, argument := range call.Arguments {
				if id, ok := argument.(*ast.Identifier); ok && aliases[id.Name] {
					if inputs, found := probe.forwardedInputs(g, call, index); found {
						constraints.add(inputs)
					}
				}
			}
			return true
		})
	}
	if written || !constraints.found || constraints.conflict {
		return nil
	}
	source := lambda
	if prior := g.contextualLambdas[lambda]; prior != nil {
		source = prior
	}
	if err := g.noteCallbackInputTypes(source, constraints.inputs, "callback"); err != nil {
		return err
	}
	if source != lambda {
		g.contextualLambdas[lambda] = g.contextualLambdas[source]
	}
	return nil
}
