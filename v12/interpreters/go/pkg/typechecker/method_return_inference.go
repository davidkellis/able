package typechecker

import "able/interpreter-go/pkg/ast"

// Omitted return types of methods (spec §7.1.1 applies to every named
// function): methods in `methods` blocks and impls join the package-level
// functions in module_return_inference.go, so a method that calls itself or
// another method (`self.other(...)`, `#other(...)`, `node.walk()`) is
// inferred together with it.

// methodReturnInferenceCandidates lists the module's methods whose return
// type is omitted, recording the block that owns each.
func (c *Checker) methodReturnInferenceCandidates(module *ast.Module) []*ast.FunctionDefinition {
	var out []*ast.FunctionDefinition
	for _, stmt := range module.Body {
		var defs []*ast.FunctionDefinition
		switch s := stmt.(type) {
		case *ast.MethodsDefinition:
			defs = s.Definitions
		case *ast.ImplementationDefinition:
			defs = s.Definitions
		default:
			continue
		}
		for _, def := range defs {
			if def == nil || def.ID == nil || def.ReturnType != nil || def.Body == nil || len(def.Body.Body) == 0 {
				continue
			}
			if _, dup := c.duplicateFunctions[def]; dup {
				continue
			}
			if _, _, ok := c.methodSignature(def, stmt); !ok {
				continue
			}
			c.methodOwners[def] = stmt
			out = append(out, def)
		}
	}
	return out
}

// methodSignature finds def's collected signature in the method set or impl
// owner declares, with the block's generic scope.
func (c *Checker) methodSignature(def *ast.FunctionDefinition, owner ast.Statement) (FunctionType, func(), bool) {
	switch o := owner.(type) {
	case *ast.MethodsDefinition:
		for i := range c.methodSets {
			if spec := &c.methodSets[i]; spec.Definition == o {
				sig, ok := methodSetMethodSignature(spec)(def)
				return sig, func() { c.pushConstraintScope(spec.TypeParams, spec.Where) }, ok
			}
		}
	case *ast.ImplementationDefinition:
		for i := range c.implementations {
			if spec := &c.implementations[i]; spec.Definition == o {
				sig, ok := implementationMethodSignature(spec)(def)
				return sig, func() { c.pushConstraintScope(spec.TypeParams, spec.Where) }, ok
			}
		}
	}
	return FunctionType{}, nil, false
}

// speculativeMethodResult checks a method body as checkMethodBodies does,
// with an unknown return type, and returns its result type.
func (c *Checker) speculativeMethodResult(env *Environment, def *ast.FunctionDefinition, owner ast.Statement) Type {
	sig, enterScope, ok := c.methodSignature(def, owner)
	if !ok {
		return UnknownType{}
	}
	sig.Return = UnknownType{}
	if def.IsMethodShorthand && len(sig.Params) == len(def.Params)+1 {
		sig.Params = sig.Params[1:]
	}
	enterScope()
	defer c.popConstraintScope()
	c.pushFunctionGenericContext(def)
	defer c.popFunctionGenericContext()
	delete(c.bodyResults, def)
	c.checkFunctionBodyWithSignature(nil, env.Extend(), def, sig)
	if result, ok := c.bodyResults[def]; ok {
		return result
	}
	return UnknownType{}
}

// publishMethodReturn makes callers see a method's return type: its method
// set or impl entry (shared by every copy of the spec) and the package
// binding a methods block exports for it.
func (c *Checker) publishMethodReturn(def *ast.FunctionDefinition, owner ast.Statement, ret Type) {
	name := def.ID.Name
	switch o := owner.(type) {
	case *ast.MethodsDefinition:
		for i := range c.methodSets {
			spec := &c.methodSets[i]
			if spec.Definition != o {
				continue
			}
			if sig, ok := spec.Methods[name]; ok && sig.Definition == def {
				sig.Return = ret
				spec.Methods[name] = sig
			}
			for j := range spec.Overloads[name] {
				if spec.Overloads[name][j].Function.Definition == def {
					spec.Overloads[name][j].Function.Return = ret
				}
			}
			c.publishBindingReturn(name, def, ret)
			if base := typeName(spec.Target); base != "" {
				c.publishBindingReturn(base+"."+name, def, ret)
			}
			return
		}
	case *ast.ImplementationDefinition:
		for i := range c.implementations {
			spec := &c.implementations[i]
			if spec.Definition != o {
				continue
			}
			if sig, ok := spec.Methods[name]; ok && sig.Definition == def {
				sig.Return = ret
				spec.Methods[name] = sig
			}
			return
		}
	}
}
