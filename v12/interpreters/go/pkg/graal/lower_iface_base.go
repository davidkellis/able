package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

var ifaceBases map[string][]string

func linkInterfaceBases(filename string, module *ast.Module, ifaces map[string]*ifaceLayout, structs map[string]*structLayout) error {
	// Package linking contributes to one graph; resetCompileState starts it.
	if ifaceBases == nil {
		ifaceBases = map[string][]string{}
	}
	for _, stmt := range module.Body {
		def, ok := stmt.(*ast.InterfaceDefinition)
		if !ok || def == nil || def.ID == nil || def.ID.Name == "Error" || len(def.BaseInterfaces) == 0 {
			continue
		}
		layout := ifaces[def.ID.Name]
		if layout == nil {
			return fmt.Errorf("%s:%d: interface composition is not lowered yet", filename, lineOf(def))
		}
		if len(layout.typeParams) > 0 {
			continue
		}
		seen := map[string]bool{}
		for _, baseExpr := range def.BaseInterfaces {
			if containsInterfaceSelf(baseExpr, layout) {
				layout.selfBases = append(layout.selfBases, baseExpr)
				continue
			}
			base, err := interfaceByType(baseExpr, structs, ifaces, nil)
			if err != nil {
				return fmt.Errorf("%s:%d: %w", filename, lineOf(def), err)
			}
			if seen[base.className] || base.className == layout.className {
				return fmt.Errorf("%s:%d: interface %s repeats base %s", filename, lineOf(def), layout.name, base.name)
			}
			seen[base.className] = true
			if base.className == errorClass {
				recordIfaceBase(layout.className, errorClass)
				continue
			}
			layout.bases = append(layout.bases, base)
		}
	}
	state := map[string]int{}
	var visit func(*ifaceLayout, ast.Node) error
	visit = func(layout *ifaceLayout, at ast.Node) error {
		if layout == nil || layout.className == "" || layout.name == "Error" {
			return nil
		}
		switch state[layout.className] {
		case 2:
			return nil
		case 1:
			return fmt.Errorf("%s:%d: interface %s extends itself", filename, lineOf(at), layout.name)
		}
		state[layout.className] = 1
		for _, base := range layout.bases {
			if err := visit(base, at); err != nil {
				return err
			}
			recordIfaceBase(layout.className, base.className)
			if err := inheritMethods(filename, layout, base, at); err != nil {
				return err
			}
		}
		if len(layout.methods) == 0 && len(layout.genericMethods) == 0 && len(layout.selfBases) == 0 && !ifaceExtends(layout.className, errorClass) {
			return fmt.Errorf("%s:%d: interface %s needs a method", filename, lineOf(at), layout.name)
		}
		state[layout.className] = 2
		return nil
	}
	for _, stmt := range module.Body {
		def, ok := stmt.(*ast.InterfaceDefinition)
		if !ok || def == nil || def.ID == nil {
			continue
		}
		if err := visit(ifaces[def.ID.Name], def); err != nil {
			return err
		}
	}
	for _, iface := range ifaces {
		if iface == nil {
			continue
		}
		for _, base := range iface.bases {
			if base != nil {
				recordIfaceBase(iface.className, base.className)
			}
		}
	}
	return nil
}

func interfaceByType(expr ast.TypeExpression, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, subst map[string]valType) (*ifaceLayout, error) {
	if expr == nil {
		return nil, fmt.Errorf("interface composition is not lowered yet")
	}
	typ, err := resolveTypeEnv(expr, structs, ifaces, subst)
	if err != nil {
		return nil, err
	}
	if typ.kind != kindInterface || typ.class == "" {
		return nil, fmt.Errorf("interface composition is not lowered yet")
	}
	iface, err := interfaceValueLayout(typ, structs, ifaces)
	if err != nil {
		return nil, err
	}
	if iface != nil {
		return iface, nil
	}
	return nil, fmt.Errorf("interface composition is not lowered yet")
}

func recordIfaceBase(class, base string) {
	if class == "" || base == "" {
		return
	}
	if ifaceBases == nil {
		ifaceBases = map[string][]string{}
	}
	for _, existing := range ifaceBases[class] {
		if existing == base {
			return
		}
	}
	ifaceBases[class] = append(ifaceBases[class], base)
}

func inheritMethods(filename string, layout, base *ifaceLayout, at ast.Node) error {
	for _, method := range base.methods {
		if existing := ifaceMethodNamed(layout, method.name); existing != nil {
			if methodDesc(existing.params, existing.ret) != methodDesc(method.params, method.ret) {
				return fmt.Errorf("%s:%d: interface %s changes method %s", filename, lineOf(at), layout.name, method.name)
			}
			continue
		}
		keepMethod(layout, method)
	}
	for _, method := range base.genericMethods {
		if existing := genericMethodNamed(layout, method.name); existing != nil {
			if len(existing.typeParams) != len(method.typeParams) {
				return fmt.Errorf("%s:%d: interface %s changes method %s", filename, lineOf(at), layout.name, method.name)
			}
			continue
		}
		layout.genericMethods = append(layout.genericMethods, method)
	}
	return nil
}

func genericMethodNamed(layout *ifaceLayout, name string) *ifaceMethod {
	if layout == nil {
		return nil
	}
	for i := range layout.genericMethods {
		if layout.genericMethods[i].name == name {
			return &layout.genericMethods[i]
		}
	}
	return nil
}

func ifaceMethodNamed(layout *ifaceLayout, name string) *ifaceMethod {
	if layout == nil {
		return nil
	}
	for i := range layout.methods {
		if layout.methods[i].name == name {
			return &layout.methods[i]
		}
	}
	return nil
}

func ifaceBaseClasses(iface *ifaceLayout) []string {
	if iface == nil {
		return nil
	}
	out := make([]string, 0, len(iface.bases))
	for _, base := range iface.bases {
		if base != nil && base.className != "" {
			out = append(out, base.className)
		}
	}
	return out
}

func ifaceExtends(class, want string) bool {
	if class == "" || want == "" || class == want || len(ifaceBases[class]) == 0 {
		return false
	}
	seen := map[string]bool{}
	var walk func(string) bool
	walk = func(class string) bool {
		if seen[class] {
			return false
		}
		seen[class] = true
		for _, base := range ifaceBases[class] {
			if base == want || walk(base) {
				return true
			}
		}
		return false
	}
	return walk(class)
}
