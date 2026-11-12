package graal

import (
	"able/interpreter-go/pkg/ast"
	"strings"
)

// Import identities survive ordinary value flow; local declarations retain
// their existing native/lexical function-value plans.
func (g *gen) importedCallableValue(expr ast.Expression) (dynBinding, bool) {
	binding, found := g.dynFunctionBinding(expr)
	return binding, found && binding.pkg != dynamicLocalPackage && !strings.HasPrefix(binding.pkg, dynamicProducerPackage)
}

func (g *gen) openCallableRequest(call *ast.FunctionCall, args []valType, spawn bool) (string, error) {
	hint, hinted := g.hint, g.hinted
	defer func() { g.hint, g.hinted = hint, hinted }()
	if spawn && hinted && hint.kind == kindFuture && hint.elem != nil {
		g.hint = *hint.elem
	}
	return g.dynamicGenericCallRequest(call, "", args)
}
