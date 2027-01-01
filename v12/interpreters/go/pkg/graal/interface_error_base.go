package graal

import "able/interpreter-go/pkg/ast"

// An interface built on Error (`interface AppError for T : Error`) has no
// message/cause slots of its own: every implementing class is itself an
// able/prog/Error, and a view of it is unwrapped to that object. The value
// raised is then the implementing value, whichever interface it came through.

// extendsError reports an interface other than Error with Error among its bases.
func extendsError(typ valType) bool {
	return typ.kind == kindInterface && typ.class != errorClass && ifaceExtends(typ.class, errorClass)
}

// interfaceExtendsError also answers for a generic interface's template,
// whose bases are only names until it is applied.
func interfaceExtendsError(iface *ifaceLayout, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) bool {
	return errorAmongBases(iface, structs, ifaces, map[*ifaceLayout]bool{})
}

func errorAmongBases(iface *ifaceLayout, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, seen map[*ifaceLayout]bool) bool {
	if iface == nil || iface.className == errorClass || seen[iface] {
		return false
	}
	seen[iface] = true
	if ifaceExtends(iface.className, errorClass) || errorAmongBases(iface.template, structs, ifaces, seen) {
		return true
	}
	for _, base := range iface.bases {
		if errorAmongBases(base, structs, ifaces, seen) {
			return true
		}
	}
	for _, expr := range iface.baseExprs {
		if applied, ok := expr.(*ast.GenericTypeExpression); ok {
			expr = applied.Base
		}
		name, _ := typeNameOf(expr)
		base := ifaceNamed(name, ifaces, structs)
		if base != nil && (base.className == errorClass || errorAmongBases(base, structs, ifaces, seen)) {
			return true
		}
	}
	return false
}

func errorMethodName(name string) bool { return name == "message" || name == "cause" }

// errorPart is the Error implementation an implementation of an interface
// built on Error contains, or nil when it leaves that to a separate one.
func errorPart(impl *ast.ImplementationDefinition, iface *ifaceLayout, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) *ast.ImplementationDefinition {
	if impl.ImplName != nil || !interfaceExtendsError(iface, structs, ifaces) {
		return nil
	}
	part := *impl
	part.InterfaceName, part.InterfaceArgs, part.Definitions = ast.ID("Error"), nil, nil
	for _, def := range impl.Definitions {
		if def != nil && def.ID != nil && errorMethodName(def.ID.Name) {
			part.Definitions = append(part.Definitions, def)
		}
	}
	if len(part.Definitions) == 0 {
		return nil
	}
	inferImplGenerics(&part, structs, ifaces)
	return &part
}

// emitErrorOfView replaces a view on the stack with the Error it views.
func (g *gen) emitErrorOfView() {
	if valueErrorImpls {
		g.a.invoke(0xb8, "able/prog/Identity", "errorOf", "(Ljava/lang/Object;)Ljava/lang/Object;", false)
	} else {
		g.a.checkcast(interfaceViewClass)
		g.a.invokeInterface(interfaceViewClass, "$payload", "()Ljava/lang/Object;")
	}
	g.a.checkcast(errorClass)
}
