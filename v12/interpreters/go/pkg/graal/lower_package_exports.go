package graal

import (
	"fmt"
	"strings"
)

func exportPackage(dst, src *pkgScope, alias string) error {
	if err := exportNamedImplementations(dst, src, alias+".", nil); err != nil {
		return err
	}
	for name := range src.types.aliases {
		if !src.private[name] && !strings.Contains(name, ".") {
			if _, err := exportAlias(dst, src, name, alias+"."+name); err != nil {
				return err
			}
		}
	}
	for name := range src.types.aliasTemplates {
		if !src.private[name] && !strings.Contains(name, ".") {
			if _, err := exportAlias(dst, src, name, alias+"."+name); err != nil {
				return err
			}
		}
	}
	for name, template := range src.types.structTemplates {
		if !src.private[name] && !strings.Contains(name, ".") {
			dst.types.structTemplates[alias+"."+name] = template
		}
	}
	for name, union := range src.types.unions {
		if src.private[name] || strings.ContainsAny(name, ".:") {
			continue
		}
		dst.types.unions[alias+"."+name] = union
	}
	for name, template := range src.types.unionTemplates {
		if !src.private[name] && !strings.Contains(name, ".") {
			dst.types.unionTemplates[alias+"."+name] = template
		}
	}
	for name, layout := range src.structs {
		if !exportableStruct(layout) || src.private[name] || strings.Contains(name, ".") {
			continue
		}
		dst.structs[alias+"."+name] = layout
	}
	for name, iface := range src.ifaces {
		if !exportableInterface(src, name, iface) || src.private[name] || strings.Contains(name, ".") || strings.Contains(name, "/") || iface.template != nil {
			continue
		}
		dst.ifaces[alias+"."+name] = iface
		noteErrorExport(dst, alias+"."+name, iface)
	}
	return nil
}

func exportAll(dst, src *pkgScope, own map[string]bool) error {
	if err := exportNamedImplementations(dst, src, "", own); err != nil {
		return err
	}
	for name := range src.types.aliases {
		if !src.private[name] && !own[name] && !strings.Contains(name, ".") {
			if _, err := exportAlias(dst, src, name, name); err != nil {
				return err
			}
		}
	}
	for name := range src.types.aliasTemplates {
		if !src.private[name] && !own[name] && !strings.Contains(name, ".") {
			if _, err := exportAlias(dst, src, name, name); err != nil {
				return err
			}
		}
	}
	for name, template := range src.types.structTemplates {
		if src.private[name] || own[name] || strings.Contains(name, ".") {
			continue
		}
		if prior := dst.types.structTemplates[name]; prior != nil && prior != template {
			return fmt.Errorf("%s: imported type %s conflicts with an existing name", dst.full, name)
		}
		dst.types.structTemplates[name] = template
	}
	for name := range src.generics {
		if !src.private[name] && !own[name] && !strings.Contains(name, ".") {
			if err := exportOne(dst, src, name, name); err != nil {
				return err
			}
		}
	}
	for name, union := range src.types.unions {
		if src.private[name] || own[name] || strings.ContainsAny(name, ".:") {
			continue
		}
		if prior := dst.types.unions[name]; prior != nil {
			if prior.className == union.className {
				continue
			}
			return fmt.Errorf("%s: imported union %s conflicts with an existing name", dst.full, name)
		}
		dst.types.unions[name] = union
	}
	for name, template := range src.types.unionTemplates {
		if src.private[name] || own[name] || strings.Contains(name, ".") {
			continue
		}
		if prior := dst.types.unionTemplates[name]; prior != nil && prior != template {
			return fmt.Errorf("%s: imported union %s conflicts with an existing name", dst.full, name)
		}
		dst.types.unionTemplates[name] = template
	}
	for name, sig := range src.fnByName {
		if sig == nil || sig.subst != nil || sig.fn == nil || sig.fn.ID == nil || strings.Contains(name, ".") || src.private[name] || own[name] {
			continue
		}
		if err := exportOne(dst, src, name, name); err != nil {
			return err
		}
	}
	for name, layout := range src.structs {
		if !exportableStruct(layout) || src.private[name] || own[name] || strings.Contains(name, ".") {
			continue
		}
		if prior := dst.structs[name]; prior != nil && prior != layout {
			return fmt.Errorf("%s: imported struct %s conflicts with an existing name", dst.full, name)
		}
		dst.structs[name] = layout
	}
	for name, iface := range src.ifaces {
		if !exportableInterface(src, name, iface) || src.private[name] || own[name] || strings.Contains(name, ".") || strings.Contains(name, "/") || iface.template != nil {
			continue
		}
		if existing := dst.ifaces[name]; existing != nil && existing != iface && !(existing.className == errorClass && iface.className == errorClass) {
			return fmt.Errorf("%s: imported interface %s conflicts with an existing name", dst.full, name)
		}
		dst.ifaces[name] = iface
		noteErrorExport(dst, name, iface)
	}
	return nil
}

func exportOne(dst, src *pkgScope, name, local string) error {
	if src.private[name] {
		return fmt.Errorf("%s: %s is private in %s", dst.full, name, src.full)
	}
	return exportNamed(dst, src, name, local)
}

// exportNamed is exportOne for a name that may be private.
func exportNamed(dst, src *pkgScope, name, local string) error {
	if src.types.globals != nil && src.types.globals.namedImpls[name] != nil {
		return importNamedImplementation(dst, src.types.globals.namedImpls[name], local)
	}
	if found, err := exportAlias(dst, src, name, local); found || err != nil {
		return err
	}
	if src.types.globals != nil && src.types.globals.bridgeNames[name] != "" {
		return nil
	}
	methodExported := hasMethodExport(src.types.globals, name)
	if methodExported {
		importMethodBindings(dst.types.globals, src.types.globals, name, local)
	}
	if src.types.globals != nil && src.types.globals.byName[name] != nil {
		return nil // identities were linked before lexical resolution
	}
	if template := src.types.structTemplates[name]; template != nil {
		if prior := dst.types.structTemplates[local]; prior != nil && prior != template {
			return fmt.Errorf("%s: imported type %s conflicts with an existing name", dst.full, local)
		}
		dst.types.structTemplates[local] = template
		return nil
	}
	if fn := src.generics[name]; fn != nil {
		if prior := dst.generics[local]; prior != nil && !sameFunctionGroup(prior, fn) {
			return fmt.Errorf("%s: imported function %s conflicts with an existing name", dst.full, local)
		}
		dst.generics[local] = fn
		return nil
	}
	if union := src.types.unions[name]; union != nil {
		if prior := dst.types.unions[local]; prior != nil && prior != union {
			return fmt.Errorf("%s: imported union %s conflicts with an existing name", dst.full, local)
		}
		dst.types.unions[local] = union
		return nil
	}
	if template := src.types.unionTemplates[name]; template != nil {
		if prior := dst.types.unionTemplates[local]; prior != nil && prior != template {
			return fmt.Errorf("%s: imported union %s conflicts with an existing name", dst.full, local)
		}
		dst.types.unionTemplates[local] = template
		return nil
	}
	if sig := src.fnByName[name]; sig != nil && sig.subst == nil {
		if prior := dst.fnByName[local]; prior != nil && !sameFunctionGroup(prior, sig) {
			return fmt.Errorf("%s: imported name %s conflicts with an existing name", dst.full, local)
		}
		dst.fnByName[local] = sig
		return nil
	}
	if layout := src.structs[name]; layout != nil && exportableStruct(layout) && !strings.Contains(name, ".") {
		if prior := dst.structs[local]; prior != nil && prior != layout {
			return fmt.Errorf("%s: imported struct %s conflicts with an existing name", dst.full, local)
		}
		dst.structs[local] = layout
		return nil
	}
	if iface := src.ifaces[name]; iface != nil && exportableInterface(src, name, iface) {
		if existing := dst.ifaces[local]; existing != nil && existing != iface && !(existing.className == errorClass && iface.className == errorClass) {
			return fmt.Errorf("%s: imported interface %s conflicts with an existing name", dst.full, local)
		}
		dst.ifaces[local] = iface
		noteErrorExport(dst, local, iface)
		return nil
	}
	if methodExported {
		return nil
	}
	return fmt.Errorf("%s: %s is not exported by %s", dst.full, name, src.full)
}
