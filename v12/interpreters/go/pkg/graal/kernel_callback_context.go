package graal

import "able/interpreter-go/pkg/ast"

func hasUntypedParameters(parameters []*ast.FunctionParameter) bool {
	for _, parameter := range parameters {
		if parameter != nil && paramTypeExpr(parameter) == nil {
			return true
		}
	}
	return false
}

// Kernel operations supply callback input types through ordinary wrappers.
// Keep result inference independent: a complete callable context here would
// impose an unrelated return type on the callback.
func (g *gen) kernelCallbackParameterContext(fn *fnSig, index int) ([]valType, bool) {
	if fn == nil || fn.fn == nil || fn.fn.Body == nil || index >= len(fn.fn.Params) {
		return nil, false
	}
	parameter, err := paramIdent(fn.fn.Params[index])
	if err != nil {
		return nil, false
	}
	defer enterFunctionTypes(fn)()
	context := g.inferenceContext(fn)
	// Formal names can shadow ambient kernel entries. Lexical resolution gives
	// local declarations distinct identities before this analysis runs.
	for _, p := range fn.fn.Params {
		if name, err := paramIdent(p); err == nil {
			context.bindings[name] = binding{typ: fieldValueType()}
		}
	}
	var parameters []valType
	found, conflict := false, false
	ast.Walk(fn.fn.Body, func(node ast.Node) bool {
		if _, nested := node.(*ast.FunctionDefinition); nested {
			return false
		}
		call, ok := node.(*ast.FunctionCall)
		if !ok || len(call.Arguments) == 0 || len(call.TypeArguments) != 0 {
			return true
		}
		argument, ok := call.Arguments[len(call.Arguments)-1].(*ast.Identifier)
		if !ok || argument.Name != parameter {
			return true
		}
		_, method := context.rawSyncMethod(call, false)
		var next []valType
		switch method {
		case "channelAwaitReceive":
			if len(call.Arguments) != 2 {
				return true
			}
			next = []valType{fieldValueType()}
		case "channelAwaitSend":
			if len(call.Arguments) != 3 {
				return true
			}
		case "mutexAwaitLock":
			if len(call.Arguments) != 2 {
				return true
			}
		default:
			return true
		}
		if found && !sameParameterTypes(parameters, next) {
			conflict = true
		}
		parameters, found = next, true
		return true
	})
	return parameters, found && !conflict
}
