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
		if _, inferred := c.inferredReturns[def]; inferred && !c.ownResults[def] {
			// The body is checked as written; callers see the inferred type.
			sig.Return = UnknownType{}
		}
		bodyEnv := env.Extend()
		sig = bindShorthandSelf(bodyEnv, def, sig)
		mark := len(c.pendingLocals)
		c.receiverless = ""
		if def.ID != nil {
			c.receiverless = def.ID.Name
		}
		c.pushFunctionGenericContext(def)
		leave := c.enterOpenBody(def)
		diags = append(diags, c.checkFunctionBodyWithSignature(nil, bodyEnv, def, sig)...)
		leave()
		c.popFunctionGenericContext()
		c.receiverless = ""
		diags = append(diags, c.undeterminedBodyLocals(def, mark)...)
	}
	return diags
}

// bindShorthandSelf binds self for a `fn #name(...)` method, which means
// `fn name(self: Self, ...)` (spec 7.6.2), and returns the signature of the
// parameters it declares.
func bindShorthandSelf(bodyEnv *Environment, def *ast.FunctionDefinition, sig FunctionType) FunctionType {
	if !def.IsMethodShorthand || len(sig.Params) != len(def.Params)+1 {
		return sig
	}
	receiver := sig.Params[0]
	if receiver == nil {
		receiver = UnknownType{}
	}
	bodyEnv.Define("self", receiver)
	bodyEnv.declareBindingType("self", receiver)
	sig.Params = sig.Params[1:]
	return sig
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
