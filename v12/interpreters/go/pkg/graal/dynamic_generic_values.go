package graal

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/parser"
)

// dynamicGenericValues reads a package-level generic lambda that nothing
// assigns again (`same := fn<T>(x: T) -> T { x }`) as the function it is: a
// later definition can only specialize it from its retained source. Positions
// after the name stay as written.
func dynamicGenericValues(source []byte, module *ast.Module, p *parser.ModuleParser) ([]byte, *ast.Module, error) {
	assigned := map[string]int{}
	ast.Walk(module, func(node ast.Node) bool {
		if assignment, ok := node.(*ast.AssignmentExpression); ok {
			if name, ok := assignment.Left.(*ast.Identifier); ok {
				assigned[name.Name]++
			}
		}
		return true
	})
	changed := false
	for _, statement := range module.Body {
		assignment, ok := statement.(*ast.AssignmentExpression)
		if !ok {
			continue
		}
		name, named := assignment.Left.(*ast.Identifier)
		lambda, generic := assignment.Right.(*ast.LambdaExpression)
		if !named || !generic || len(lambda.GenericParams) == 0 || assigned[name.Name] != 1 {
			continue
		}
		start, _, err := dynamicSourceBounds(source, assignment)
		if err != nil {
			return nil, nil, err
		}
		value, _, err := dynamicSourceBounds(source, lambda)
		if err != nil {
			return nil, nil, err
		}
		head := "fn " + name.Name
		if string(source[value:min(value+3, len(source))]) != "fn<" || start+len(head) > value+2 {
			continue
		}
		if !changed {
			source, changed = append([]byte(nil), source...), true
		}
		for i := start; i < value+2-len(head); i++ {
			if source[i] != '\n' {
				source[i] = ' '
			}
		}
		copy(source[value+2-len(head):], head)
	}
	if !changed {
		return source, module, nil
	}
	module, err := p.ParseModule(source)
	return source, module, err
}
