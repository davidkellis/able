package graal

import "fmt"

// Reserve union identities before resolving variants. A recursive struct field
// only needs that identity; transparent union edges need the actual alternatives.
func resolveUnionVariants(layout *unionLayout, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) error {
	if layout.resolving {
		return fmt.Errorf("union %s contains itself directly; recursion must pass through another type, such as a struct or an Array", lexicalSourceName(layout.name))
	}
	if layout.pending == nil {
		return nil
	}
	layout.resolving = true
	defer func() { layout.resolving = false }()
	var variants, written []valType
	for _, expr := range layout.pending {
		typ, err := resolveTypeEnv(expr, structs, ifaces, layout.subst)
		if err != nil {
			return err
		}
		written = append(written, typ)
		variants, err = appendUnionVariants(variants, typ, structs, ifaces)
		if err != nil {
			return err
		}
	}
	layout.variants, layout.pending = variants, nil
	layout.groups = unionGroups(written)
	return nil
}

func appendUnionVariants(variants []valType, typ valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) ([]valType, error) {
	typ = valueType(typ)
	if typ.kind == kindUnion {
		layout := allUnions[typ.class]
		if layout == nil {
			return nil, fmt.Errorf("missing union layout %s", typ.class)
		}
		if err := resolveUnionVariants(layout, structs, ifaces); err != nil {
			return nil, err
		}
		for _, variant := range unionValueLayout(typ).variants {
			var err error
			variants, err = appendUnionVariants(variants, variant, structs, ifaces)
			if err != nil {
				return nil, err
			}
		}
		return variants, nil
	}
	if !unionVariantAllowed(typ) {
		return nil, fmt.Errorf("unsupported union variant %s", typ.String())
	}
	for _, variant := range variants {
		if typ.same(variant) {
			return variants, nil
		}
	}
	return append(variants, typ), nil
}
