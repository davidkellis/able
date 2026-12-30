package graal

// A union's JVM tags and carriers are canonical; argument/alternative proofs
// belong to the value's specialization and never to the shared storage cache.
func unionValueType(layout *unionLayout, arguments, variants []valType) valType {
	value := unionType(layout)
	value.arguments = append([]valType(nil), arguments...)
	value.variants = append([]valType(nil), variants...)
	return value
}

func eraseUnionVariants(variants []valType) []valType {
	if variants == nil {
		return nil
	}
	out := make([]valType, len(variants))
	for i, variant := range variants {
		out[i] = eraseTypeEvidence(variant)
	}
	return out
}

func unionArguments(value valType, layout *unionLayout) []valType {
	if layout.declaration == nil {
		return nil
	}
	names := layout.declaration.params
	if len(value.arguments) == len(names) {
		return append([]valType(nil), value.arguments...)
	}
	args := make([]valType, len(names))
	for i, name := range names {
		args[i] = layout.subst[name]
	}
	return args
}

func unionValueLayout(value valType) *unionLayout {
	layout := allUnions[value.class]
	if layout == nil || len(value.variants) == 0 && value.groups == nil {
		return layout
	}
	copy := *layout
	if len(value.variants) != 0 {
		copy.variants = value.variants
	}
	if value.groups != nil {
		copy.groups = value.groups
	}
	return &copy
}

func specializedUnionType(storage *unionLayout, args []valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) (valType, error) {
	if storage.pending != nil || storage.resolving || storage.specializing {
		// Recursive struct fields and `Tree T = T | Array (Tree T)` need only
		// the reserved nominal identity.
		return unionValueType(storage, args, nil), nil
	}
	storage.specializing = true
	defer func() { storage.specializing = false }()
	layout := *storage
	layout.subst = map[string]valType{}
	for i, name := range storage.declaration.params {
		layout.subst[name] = args[i]
	}
	layout.pending = storage.declaration.variants
	if err := resolveUnionVariants(&layout, structs, ifaces); err != nil {
		return valType{}, err
	}
	value := unionValueType(storage, args, layout.variants)
	value.groups = layout.groups
	return value, nil
}
