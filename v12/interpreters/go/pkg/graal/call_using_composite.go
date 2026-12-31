package graal

const maxCallUsingDepth = 32

// composeCallUsing proves value: iface through an unnamed generic
// implementation whose own obligations use listed implementations (spec
// 10.3.5). The listed dictionaries are attached to those obligations' subjects
// inside value, so the implementation is specialized for them.
func composeCallUsing(value valType, iface *ifaceLayout, selections []callUsingSelection, depth int) (valType, bool, error) {
	if depth >= maxCallUsingDepth || value.kind == kindInterface || value.kind == kindVoid || value.kind == kindNever {
		return value, false, nil
	}
	base := allIfaces[value.class]
	if base != nil && base.template != nil {
		base = base.template
	}
	for _, template := range interfaceImplTemplates {
		definition := template.definition
		if definition.ImplName != nil || len(definition.GenericParams) == 0 || !interfaceProvides(template.iface, iface.className) ||
			(template.target != nil && base != template.target) || template.staticallyRejects(value) {
			continue
		}
		composed, ok, err := template.composeCallUsing(value, selections, depth)
		if err != nil || ok {
			return composed, ok, err
		}
	}
	return value, false, nil
}

func (template *interfaceImplTemplate) composeCallUsing(value valType, selections []callUsingSelection, depth int) (valType, bool, error) {
	previous := currentTypes()
	defer previous.activate()
	template.types.activate()
	structs, ifaces := template.structs, template.ifaces
	if template.home == nil && template.types.globals != nil {
		template.home = template.types.globals.home
	}
	if template.home != nil {
		template.home.types.activate()
		structs, ifaces = template.home.structs, template.home.ifaces
	}
	// Obligations are proved with the caller's visible implementations.
	activeGlobals = previous.globals
	impl := template.definition
	names := implParameterNames(impl)
	parameters := map[string]bool{}
	for _, name := range names {
		parameters[name] = true
	}
	if structTargetCannotMatch(impl.TargetType, value, parameters, structs) {
		return value, false, nil
	}
	bound := map[string]valType{}
	if err := bindImplementationTarget(impl.TargetType, value, bound, parameters, structs, ifaces); err != nil || len(bound) < len(parameters) {
		return value, false, nil
	}
	target, err := resolveTypeEnv(impl.TargetType, structs, ifaces, bound)
	if err != nil {
		return value, false, nil
	}
	bound["Self"] = bindSelfConstructor(template.iface, target)
	constraints := map[string][]string{}
	for _, parameter := range impl.GenericParams {
		for _, constraint := range parameter.Constraints {
			class, err := constraintClass(constraint, structs, ifaces, bound)
			if err != nil {
				return value, false, nil
			}
			constraints[parameter.Name.Name] = append(constraints[parameter.Name.Name], class)
		}
	}
	if err := addWhereConstraints(impl.WhereClause, append(names, "Self"), constraints, structs, ifaces, bound); err != nil {
		return value, false, nil
	}
	changed := false
	for _, name := range names {
		classes := constraints[name]
		if len(classes) == 0 {
			continue
		}
		selected, used, err := selectCallUsing(bound[name], classes, structs, ifaces, selections, depth+1)
		if err != nil {
			return value, false, err
		}
		if used {
			bound[name], changed = selected, true
		}
	}
	if !changed {
		return value, false, nil
	}
	composed, err := resolveTypeEnv(impl.TargetType, structs, ifaces, bound)
	if err != nil || !composed.same(value) {
		return value, false, err
	}
	composed.dictionaries = append([]*ifaceLayout(nil), value.dictionaries...)
	return composed, true, nil
}

// prerequisitesFrom gives value the evidence with which impl is specialized:
// what impl itself requires of value's parts comes from the other listed
// implementations where they fit (spec 10.3.5).
func prerequisitesFrom(impl *namedImplementation, value valType, selections []callUsingSelection, depth int) (valType, error) {
	if impl.template == nil || depth >= maxCallUsingDepth || len(selections) < 2 {
		return value, nil
	}
	var others []int
	for index := range selections {
		if selections[index].impl != impl {
			others = append(others, index)
		}
	}
	listed := make([]callUsingSelection, len(others))
	for at, index := range others {
		listed[at] = selections[index]
	}
	composed, ok, err := impl.template.composeCallUsing(value, listed, depth+1)
	if err != nil || !ok {
		return value, err
	}
	for at, index := range others {
		selections[index].used = selections[index].used || listed[at].used
	}
	return composed, nil
}

func designationSelections(designations []*namedImplementation) []callUsingSelection {
	selections := make([]callUsingSelection, len(designations))
	for i, impl := range designations {
		selections[i] = callUsingSelection{name: impl.definition.ImplName, impl: impl}
	}
	return selections
}
