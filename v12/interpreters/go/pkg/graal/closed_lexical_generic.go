package graal

import "able/interpreter-go/pkg/ast"

// Other arguments, explicit type arguments and the result context can establish
// a closed receiver shape without inspecting its runtime value. Selection and
// bounds still use the ordinary callable pool after the checked projection.
func (g *gen) closedLexicalGenericReceiver(value valType, call *ast.FunctionCall) (valType, bool) {
	plan := genericLambdaPlanForType(value)
	if plan == nil || plan.template.fn == nil || len(plan.template.fn.Params) == 0 {
		return valType{}, false
	}
	template := *plan.template
	declaration := *template.fn
	receiver := paramTypeExpr(declaration.Params[0])
	declaration.Params = declaration.Params[1:]
	template.fn = &declaration
	bound := plan.ambient
	if call != nil {
		_, inferred, err := g.specializationArgumentTypes(&template, call, bound)
		if err != nil {
			return valType{}, false
		}
		bound = inferred
	}
	previous := currentTypes()
	defer previous.activate()
	structs, ifaces := g.structs, g.ifaces
	if template.home != nil {
		template.home.types.activate()
		structs, ifaces = template.home.structs, template.home.ifaces
	}
	typ, err := resolveTypeEnv(receiver, structs, ifaces, bound)
	return typ, err == nil
}
