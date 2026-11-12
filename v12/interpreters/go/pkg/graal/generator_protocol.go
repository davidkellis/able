package graal

import "able/interpreter-go/pkg/ast"

// Generator literals implement the ordinary, instantiated Iterator declaration.
// Defaults and generic methods use the same nominal implementation machinery.
func (g *gen) bindGeneratorProtocol(family *generatorFamily) error {
	template := g.ifaces["Iterator"]
	if template == nil {
		return nil
	}
	element := *family.typ.elem
	// Unit is the first-class carrier of the source type void. Interface
	// instantiation retains the source argument identity, as other generics do.
	if element.kind == kindUnit {
		element.kind, element.class = kindVoid, ""
	}
	iface, err := instantiateInterface(g.file, template, []valType{element}, g.structs, g.ifaces)
	if err != nil {
		return err
	}
	if family.protocol[iface.className] {
		return nil
	}
	family.protocol[iface.className] = true
	layout := implementationLayout(family.typ, g.structs)
	for _, method := range iface.methods {
		if sig := family.methods[method.name]; sig != nil {
			if methodDesc(sig.params[1:], sig.ret) != methodDesc(method.params, method.ret) {
				return g.fail(method.sig, "generator method %s does not match Iterator signature", method.name)
			}
			layout.methodImpls = append(layout.methodImpls, boundMethod{iface: iface, method: method, sig: sig, jvm: sig.jvm})
			continue
		}
		if method.sig == nil || method.sig.DefaultImpl == nil {
			return g.fail(nil, "generator cannot implement Iterator method %s", method.name)
		}
		def := ast.NewFunctionDefinition(method.sig.Name, method.sig.Params, method.sig.DefaultImpl, method.sig.ReturnType, nil, nil, false, false)
		sig, err := implMethodSig(g.file, g.structs, g.ifaces, layout, iface, def, method, method.ifaceSubst)
		if err != nil {
			return err
		}
		layout.methodImpls = append(layout.methodImpls, boundMethod{iface: iface, method: method, sig: sig, jvm: sig.jvm})
		blanketPending = append(blanketPending, sig)
	}
	for _, method := range iface.genericMethods {
		if method.sig == nil || method.sig.DefaultImpl == nil {
			return g.fail(nil, "generator cannot implement generic Iterator method %s", method.name)
		}
		def := ast.NewFunctionDefinition(method.sig.Name, method.sig.Params, method.sig.DefaultImpl, method.sig.ReturnType, method.sig.GenericParams, method.sig.WhereClause, false, false)
		if err := adoptGenericImpl(g.file, layout, iface, method, def, g.structs, g.ifaces, method.ifaceSubst); err != nil {
			return err
		}
	}
	return nil
}
