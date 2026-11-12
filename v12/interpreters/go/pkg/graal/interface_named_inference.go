package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// An explicit namespace has already selected its implementation. Infer its
// arguments against the original signature before demanding concrete slots.
func (g *gen) contextualNamedMethodArguments(method ifaceMethod, args []ast.Expression, explicit []ast.TypeExpression, target valType) ([]valType, bool, error) {
	if method.sig == nil || method.owner == nil {
		return nil, false, nil
	}
	full := len(method.sig.Params)
	arguments := append([]ast.Expression(nil), args...)
	saved, hint, hinted := g.overlay, g.hint, g.hinted
	defer func() { g.overlay, g.hint, g.hinted = saved, hint, hinted }()
	if len(arguments) < full && g.hinted && g.hint.kind == kindFunc {
		shape := functionShape(g.hint)
		if len(arguments)+len(shape.params) == full {
			for i, typ := range shape.params {
				name := fmt.Sprintf("$qualified_argument_%d", i)
				g.overlay = g.withOverlay(name, binding{typ: typ})
				arguments = append(arguments, ast.ID(name))
			}
			g.hint, g.hinted = shape.ret, true
		}
	}
	if len(arguments) != full {
		return nil, false, nil
	}
	template := method.boundsTemplate()
	template.fn = &ast.FunctionDefinition{ID: method.sig.Name, Params: method.sig.Params,
		GenericParams: method.sig.GenericParams, ReturnType: method.sig.ReturnType}
	template.home, template.generic, template.self = method.owner.home, true, target
	template.subst = interfaceSelfBindings(method.owner, target, copyEnv(method.ifaceSubst))
	for _, name := range method.typeParams {
		delete(template.subst, name)
	}
	call := &ast.FunctionCall{Arguments: arguments, TypeArguments: explicit}
	types, _, err := g.specializationArgumentTypes(template, call, template.subst)
	if err != nil {
		return nil, true, err
	}
	offset := 1
	if method.static {
		offset = 0
	}
	return types[offset:], true, nil
}
