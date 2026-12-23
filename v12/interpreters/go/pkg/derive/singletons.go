package derive

import (
	"strings"

	"able/interpreter-go/pkg/ast"
)

// addSingletonImplementations gives every singleton struct of a module the Eq
// and Hash that §14.1.5 says it has, as if the module derived them. An
// implementation written for the struct, such as one of PartialEq, stands in
// their place. The kernel names its interfaces directly; other modules import
// those listed in kernelNames.
func addSingletonImplementations(module *ast.Module, origins map[ast.Node]string, kernelNames map[string]bool, inKernel bool) {
	written := map[string]map[string]bool{}
	for _, statement := range module.Body {
		impl, ok := statement.(*ast.ImplementationDefinition)
		if !ok || impl.ImplName != nil || impl.InterfaceName == nil {
			continue
		}
		target, _ := namedType(impl.TargetType)
		if written[target] == nil {
			written[target] = map[string]bool{}
		}
		// A module may pass here twice; the second time it has these already.
		written[target][strings.TrimPrefix(interfaceRecipe(impl.InterfaceName.Name), kernelName(""))] = true
	}
	for _, statement := range module.Body {
		decl, ok := statement.(*ast.StructDefinition)
		if !ok || decl.ID == nil || decl.Kind != ast.StructKindSingleton || len(decl.GenericParams) != 0 || isPrimitiveType(decl.ID.Name) {
			continue
		}
		have := written[decl.ID.Name]
		for _, recipe := range []string{"Eq", "Hash"} {
			if have[recipe] || recipe == "Eq" && have["PartialEq"] {
				continue
			}
			impl := ast.NewImplementationDefinition(ast.ID(kernelName(recipe)), ast.Ty(decl.ID.Name), nil, nil, nil, nil, nil, decl.IsPrivate)
			impl.Definitions = structMethods(impl.TargetType, recipe, decl, nil, nil)
			if inKernel {
				impl.InterfaceName = ast.ID(recipe)
				if recipe == "Hash" {
					impl.Definitions[0].Params[1].ParamType = ast.Ty("Hasher")
				}
			} else {
				kernelNames[recipe] = true
				if recipe == "Hash" {
					kernelNames["Hasher"] = true
				}
			}
			ast.SetSpan(impl, decl.Span())
			for _, method := range impl.Definitions {
				ast.SetSpan(method, decl.Span())
				if origins != nil && origins[decl] != "" {
					origins[method] = origins[decl]
				}
			}
			if origins != nil && origins[decl] != "" {
				origins[impl] = origins[decl]
			}
			module.Body = append(module.Body, impl)
		}
	}
}
