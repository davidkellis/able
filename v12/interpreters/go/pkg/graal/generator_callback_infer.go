package graal

import "able/interpreter-go/pkg/ast"

// A known callback parameter constrains gen.yield even when the generator
// body contains no direct yield calls. Other arguments must match that target.
func (g *gen) inferGeneratorCallbackElements(call *ast.FunctionCall, driver string) []valType {
	id, ok := call.Callee.(*ast.Identifier)
	if !ok || len(call.TypeArguments) != 0 {
		return nil
	}
	if _, local := g.lookupBinding(id.Name); local {
		return nil
	}
	group := functionGroup(g.fns[id.Name], g.generics[id.Name])
	if len(group) != 1 || group[0].generic {
		return nil
	}
	sig := group[0]
	args := completeCallArguments(sig.params, call.Arguments)
	if len(args) != len(sig.params) {
		return nil
	}
	var elements []valType
	for index, arg := range args {
		if generatorYieldValue(arg, driver) {
			if sig.params[index].kind != kindFunc {
				return nil
			}
			shape := functionShape(sig.params[index])
			if len(shape.params) != 1 || valueType(shape.ret).kind != kindUnit {
				return nil
			}
			elements = append(elements, valueType(shape.params[0]))
		} else if !g.callableArgumentsMatch(sig.params[index:index+1], args[index:index+1]) {
			return nil
		}
	}
	return elements
}
