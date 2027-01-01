package graal

import (
	"slices"

	"able/interpreter-go/pkg/ast"
)

// argumentStaticOwner completes a generic qualifier written without arguments
// from the call's arguments: in `Array.unit(5)`, `Array` is `Array i32`
// (spec 10.3.2). Implementations that disagree leave it open.
func (g *gen) argumentStaticOwner(owner, name string, args []ast.Expression) (valType, bool) {
	structure, union := factoryNominalOwner(ast.Ty(owner), map[ast.TypeExpression]bool{})
	if definition, copied := g.definitionFactoryTarget(owner); copied {
		structure, union = definition.structure, definition.union
	}
	if structure == nil && union == nil && owner != "Array" {
		return valType{}, false
	}
	var self valType
	found := false
	for _, template := range interfaceImplTemplates {
		method := template.staticMethod(name)
		if method == nil || len(method.fn.Params) != len(args) {
			continue
		}
		if structure == nil && union == nil {
			if typeExprBaseName(method.target) != owner {
				continue
			}
		} else if !method.hasGenericOwner(structure, union) {
			continue
		}
		parameters := append(append([]*ast.GenericParameter(nil), method.ownerParams...), method.fn.GenericParams...)
		inferred, err := g.inferMethodTargetArguments(method, 0, parameters, map[string]valType{}, args, nil)
		if err != nil {
			continue
		}
		structs, ifaces, leave := method.enter()
		typ, err := resolveTypeEnv(method.target, structs, ifaces, inferred)
		leave()
		if err != nil {
			continue
		}
		if found && !typ.same(self) {
			return valType{}, false
		}
		self, found = typ, true
	}
	return self, found
}

// staticMethod is the method name without a receiver of the unnamed
// implementation, as a function of the implementation's parameters.
func (template *interfaceImplTemplate) staticMethod(name string) *methodTarget {
	definition := template.definition
	if definition.ImplName != nil || template.concrete {
		return nil
	}
	for _, fn := range append(slices.Clone(definition.Definitions), template.inheritedStatic(name)) {
		if fn == nil || fn.ID == nil || fn.ID.Name != name || !methodIsStatic(fn, definition.TargetType) {
			continue
		}
		return &methodTarget{
			target: definition.TargetType, ownerParams: definition.GenericParams, fn: fn, static: true,
			types: template.types, structs: template.structs, ifaces: template.ifaces,
		}
	}
	return nil
}

// inheritedStatic is the interface's default of a static method, with the
// implementation's arguments for the interface's parameters.
func (template *interfaceImplTemplate) inheritedStatic(name string) *ast.FunctionDefinition {
	if template.iface == nil {
		return nil
	}
	arguments, parameters := map[string]ast.TypeExpression{}, map[string]bool{}
	for i, parameter := range template.iface.typeParams {
		parameters[parameter] = true
		if i < len(template.definition.InterfaceArgs) {
			arguments[parameter] = template.definition.InterfaceArgs[i]
		}
	}
	for _, sig := range template.iface.sigs {
		if sig == nil || sig.Name.Name != name || sig.DefaultImpl == nil {
			continue
		}
		fn := &ast.FunctionDefinition{ID: sig.Name, GenericParams: sig.GenericParams}
		for _, parameter := range sig.Params {
			typ, ok := substituteTypeExprNames(paramTypeExpr(parameter), arguments, parameters)
			if !ok {
				return nil
			}
			fn.Params = append(fn.Params, ast.NewFunctionParameter(parameter.Name, typ))
		}
		return fn
	}
	return nil
}
