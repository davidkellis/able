package graal

import "able/interpreter-go/pkg/ast"

func filterInterfaceSpecializations(obj valType, name string, args []valType, explicit []ast.TypeExpression, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, subst map[string]valType, methods []boundMethod) ([]boundMethod, error) {
	templates, err := genericMethodsNamed(obj, name, structs, ifaces)
	if err != nil {
		return nil, err
	}
	if len(templates) == 0 {
		return methods, nil
	}
	template, bound, err := bindGenericMethod(templates, obj, explicit, args, structs, ifaces, subst)
	if err != nil {
		return nil, err
	}
	key := methodSpecKey(template.owner, template, bound)
	selected := make([]boundMethod, 0, len(methods))
	for _, method := range methods {
		if method.method.specialization == "" || method.method.specialization == key {
			selected = append(selected, method)
		}
	}
	return selected, nil
}
