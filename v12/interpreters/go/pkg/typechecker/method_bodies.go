package typechecker

import "able/interpreter-go/pkg/ast"

// Method and implementation bodies are checked like function bodies, against
// the signatures collected for them (where Self is the target type). They are
// not names in the enclosing scope, so nothing is defined for them there.
func (c *Checker) checkMethodBodies(env *Environment, defs []*ast.FunctionDefinition, signature func(*ast.FunctionDefinition) (FunctionType, bool)) []Diagnostic {
	var diags []Diagnostic
	for _, def := range defs {
		if def == nil || def.Body == nil {
			continue
		}
		if _, dup := c.duplicateFunctions[def]; dup {
			continue
		}
		sig, ok := signature(def)
		if !ok {
			continue
		}
		if _, inferred := c.inferredReturns[def]; inferred {
			// The body is checked as written; callers see the inferred type.
			sig.Return = UnknownType{}
		}
		if def.IsMethodShorthand && len(sig.Params) == len(def.Params)+1 {
			// `fn #name(...)` declares no self parameter; its receiver is
			// reached through `#member`.
			sig.Params = sig.Params[1:]
		}
		mark := len(c.pendingLocals)
		c.pushFunctionGenericContext(def)
		diags = append(diags, c.checkFunctionBodyWithSignature(nil, env.Extend(), def, sig)...)
		c.popFunctionGenericContext()
		diags = append(diags, c.undeterminedLocalDiagnostics(mark)...)
	}
	return diags
}

func implementationMethodSignature(spec *ImplementationSpec) func(*ast.FunctionDefinition) (FunctionType, bool) {
	return func(def *ast.FunctionDefinition) (FunctionType, bool) {
		if def.ID == nil {
			return FunctionType{}, false
		}
		sig, ok := spec.Methods[def.ID.Name]
		return sig, ok && sig.Definition == def
	}
}

func methodSetMethodSignature(spec *MethodSetSpec) func(*ast.FunctionDefinition) (FunctionType, bool) {
	return func(def *ast.FunctionDefinition) (FunctionType, bool) {
		if def.ID == nil {
			return FunctionType{}, false
		}
		if sig, ok := spec.Methods[def.ID.Name]; ok && sig.Definition == def {
			return sig, true
		}
		for _, overload := range spec.Overloads[def.ID.Name] {
			if overload.Function.Definition == def {
				return overload.Function, true
			}
		}
		return FunctionType{}, false
	}
}
