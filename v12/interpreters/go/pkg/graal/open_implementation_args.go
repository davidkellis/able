package graal

import "slices"

// openImplementationArguments binds what an implementation with a parameter
// that its target does not fix (`impl Fold T i64 for Count`) says about the
// arguments of the interface name: i64 for the second one. The first, which the
// implementation leaves to the call, is kindNever: no evidence. It is nil when no
// such implementation fits got, or two that differ do.
func openImplementationArguments(name string, got valType) []valType {
	var found []valType
	for _, template := range interfaceImplTemplates {
		if template.iface == nil || template.definition == nil || interfaceFamily(template.iface).name != name || template.contractFree() || template.staticallyRejects(got) {
			continue
		}
		params := map[string]bool{}
		for _, parameter := range implParameterNames(template.definition) {
			params[parameter] = true
		}
		bound := map[string]valType{}
		if bindTypeExpr(template.definition.TargetType, got, bound, params, template.structs, template.ifaces, nil) != nil {
			continue
		}
		args := make([]valType, len(template.definition.InterfaceArgs))
		says := false
		for i, expr := range template.definition.InterfaceArgs {
			args[i] = valType{kind: kindNever}
			if slices.ContainsFunc(implParameterNames(template.definition), func(parameter string) bool {
				_, known := bound[parameter]
				return !known && typeMentions(expr, parameter)
			}) {
				continue
			}
			arg, err := resolveTypeEnv(expr, template.structs, template.ifaces, bound)
			if err != nil {
				return nil
			}
			args[i], says = arg, true
		}
		if !says {
			continue
		}
		if found != nil && !sameTypeList(found, args) {
			return nil
		}
		found = args
	}
	return found
}

func interfaceFamily(iface *ifaceLayout) *ifaceLayout {
	if iface.template != nil {
		return iface.template
	}
	return iface
}
