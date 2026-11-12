package graal

import "fmt"

// Definition bindings retain their declaration rather than a local alias name.
// A constructor still binds type arguments through the ordinary factory path.
type dynamicDefinitionType struct {
	Identity string             `json:"identity"`
	Kernel   kindTag            `json:"kernel,omitempty"`
	Target   *dynamicGlobalType `json:"target,omitempty"`
}

func describeDynamicDefinition(value valType) *dynamicDefinitionType {
	record := &dynamicDefinitionType{Identity: definitionValues[value.class], Kernel: definitionKinds[value.class]}
	if target := definitionTypes[value.class]; target.kind != kindVoid {
		wire := describeDynamicGlobalType(target)
		record.Target = &wire
	}
	return record
}

func restoreDynamicDefinition(record *dynamicDefinitionType, scope *pkgScope) (valType, error) {
	if record == nil || record.Identity == "" {
		return valType{}, fmt.Errorf("retained definition lacks declaration identity")
	}
	context := &gen{structs: scope.structs, ifaces: scope.ifaces}
	var target *valType
	if record.Target != nil {
		value, err := record.Target.restore(scope)
		if err != nil {
			return valType{}, err
		}
		target = &value
	}
	check := func(value valType, found bool) (valType, bool) {
		matches := found && definitionValues[value.class] == record.Identity && definitionKinds[value.class] == record.Kernel
		if matches && target != nil {
			matches = foreignTypeIdentity(definitionTypes[value.class], map[string]bool{}) == foreignTypeIdentity(*target, map[string]bool{})
		}
		return value, matches
	}
	if target != nil {
		context.subst = map[string]valType{"$retained_definition": *target}
		if value, ok := check(context.definitionValue("$retained_definition")); ok {
			return value, nil
		}
		context.subst = nil
		// Kernel-backed declarations may have a primitive carrier. Resolve their
		// original declaration instead of treating that carrier as a new nominal.
		for name, layout := range scope.structs {
			if "struct:"+layout.className != record.Identity {
				continue
			}
			if value, ok := check(context.definitionValue(name)); ok {
				return value, nil
			}
		}
	}
	for name, template := range structTemplates {
		if "struct:"+template.prefix+":"+template.name == record.Identity {
			if value, ok := check(context.definitionValue(name)); ok {
				return value, nil
			}
		}
	}
	for name, template := range unionTemplates {
		if "union:"+template.prefix+":"+template.name == record.Identity {
			if value, ok := check(context.definitionValue(name)); ok {
				return value, nil
			}
		}
	}
	for name, iface := range scope.ifaces {
		if iface.className == "" && "interface:"+iface.idPrefix+":"+iface.name == record.Identity {
			if value, ok := check(context.definitionValue(name)); ok {
				return value, nil
			}
		}
	}
	return valType{}, fmt.Errorf("retained definition declaration %s is unavailable", record.Identity)
}
