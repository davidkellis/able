package graal

import (
	"fmt"
	"strings"
)

// Preserve the producer's tag order. Renormalizing against the current name
// binding could reinterpret an existing payload as a different alternative.
func describeDynamicUnion(layout *unionLayout) dynamicNominalLayout {
	record := dynamicNominalLayout{Union: true, Name: layout.name, LayoutName: layout.name, Origin: layout.source}
	if layout.declaration != nil {
		record.Name = layout.declaration.name
		record.Prefix = layout.declaration.prefix
		record.Parameters = append([]string(nil), layout.declaration.params...)
		for _, argument := range unionArguments(unionType(layout), layout) {
			record.Arguments = append(record.Arguments, describeDynamicGlobalType(argument))
		}
	} else {
		prefix := strings.TrimPrefix(layout.className, "able/prog/U_")
		if prefix != layout.name {
			record.Prefix = strings.TrimSuffix(prefix, "_"+layout.name)
		}
	}
	for _, variant := range layout.variants {
		record.Variants = append(record.Variants, describeDynamicGlobalType(variant))
	}
	return record
}

func restoreDynamicUnion(wire dynamicGlobalType, args []valType, scope *pkgScope) (valType, error) {
	if compilingDynamicGlobals == nil {
		return valType{}, fmt.Errorf("retained global union declaration %s is unavailable", wire.Name)
	}
	record, found := compilingDynamicGlobals.nominals[wire.Class]
	if !found || !record.Union || record.Name != wire.Name || record.Origin != wire.Origin {
		return valType{}, fmt.Errorf("retained global union declaration %s is unavailable", wire.Name)
	}
	if allUnions[wire.Class] != nil || len(record.Variants) == 0 {
		return valType{}, fmt.Errorf("retained global union layout collides or is empty for %s", wire.Name)
	}
	if len(record.Parameters) != len(args) || len(record.Arguments) != len(args) {
		return valType{}, fmt.Errorf("retained global union arguments changed for %s", wire.Name)
	}
	name := record.LayoutName
	if name == "" {
		name = record.Name
	}
	layout := &unionLayout{source: record.Origin, name: name, className: wire.Class}
	if len(args) != 0 {
		layout.declaration = &unionTemplate{source: record.Origin, name: record.Name, prefix: record.Prefix, params: record.Parameters}
		layout.subst = map[string]valType{}
		for i, parameter := range record.Parameters {
			layout.subst[parameter] = args[i]
		}
	}
	// Storage data supplies no executable method template. In particular, a
	// replacement's methods must not be attached to this retired generation.
	registerUnion(wire.Class, layout)
	complete := false
	defer func() {
		if !complete {
			delete(allUnions, wire.Class)
			delete(compileUnions, wire.Class)
		}
	}()
	var variants []valType
	for _, item := range record.Variants {
		variant, err := item.restore(scope)
		if err != nil {
			return valType{}, err
		}
		if !unionVariantAllowed(variant) {
			return valType{}, fmt.Errorf("invalid retained union variant for %s", wire.Name)
		}
		for _, prior := range variants {
			if prior.same(variant) {
				return valType{}, fmt.Errorf("duplicate retained union variant for %s", wire.Name)
			}
		}
		variants = append(variants, variant)
	}
	// Recursive fields retain the reserved identity, never an incomplete prefix
	// of its alternatives. Publish the complete set only after traversal finishes.
	layout.variants = variants
	complete = true
	return unionValueType(layout, args, layout.variants), nil
}
