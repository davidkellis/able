package graal

import (
	"strings"

	"able/interpreter-go/pkg/ast"
)

type explicitImplementation struct {
	dictionary *ifaceLayout
	target     valType
	dynamic    bool
	qualified  bool
	want       *ifaceLayout // the interface that qualifies the call
}

func (g *gen) explicitImplementationSelection(expr ast.Expression, member ast.Expression, args []ast.Expression) (explicitImplementation, bool, error) {
	if impl, found, err := g.namedImplementationNamespace(expr); found || err != nil {
		if err != nil {
			return explicitImplementation{}, found, err
		}
		dictionary, err := g.namedImplementationDictionary(impl, args, expr)
		return explicitImplementation{dictionary: dictionary, target: implementationTarget(dictionary)}, true, err
	}
	want, found, err := g.qualifiedInterfaceNamespace(expr)
	if !found || err != nil {
		return explicitImplementation{}, found, err
	}
	var value valType
	if len(args) > 0 {
		value, err = g.inferType(args[0])
		value = g.designatedValue(expr, value)
	} else if g.hinted && g.hint.kind == kindFunc && len(functionShape(g.hint).params) > 0 {
		value = functionShape(g.hint).params[0]
	} else {
		err = g.fail(expr, "qualified interface method needs receiver type evidence")
	}
	if err != nil {
		return explicitImplementation{}, true, err
	}
	if want.className == "" && len(want.typeParams) > 0 {
		want, err = g.openInterfaceApplication(value, want, member, args)
		if err != nil {
			return explicitImplementation{}, true, g.fail(expr, "%v", err)
		}
	}
	// An existing interface view already owns its dictionary. Qualification
	// selects its declared slot without consulting consumer implementations.
	if value.kind == kindInterface && (value.class == want.className || ifaceExtends(value.class, want.className)) {
		return explicitImplementation{dictionary: want, target: valType{kind: kindInterface, class: want.className}, dynamic: true, qualified: true}, true, nil
	}
	dictionary, err := selectTypeInterfaceImplementation(value, want, g.structs)
	if err != nil {
		return explicitImplementation{}, true, g.fail(expr, "%v", err)
	}
	return explicitImplementation{dictionary: dictionary, target: implementationTarget(dictionary), qualified: true, want: want}, true, nil
}

func (g *gen) qualifiedInterfaceNamespace(expr ast.Expression) (*ifaceLayout, bool, error) {
	iface, found, err := g.interfaceQualifier(expr)
	if iface != nil && iface.className == errorClass {
		return nil, false, nil // errorQualifiedFunction serves it
	}
	return iface, found, err
}

// errorQualifiedFunction is the target of `Error.message(value)`. Error has
// one JVM interface rather than dictionaries, so the receiver is converted to
// an Error and called through it.
func (g *gen) errorQualifiedFunction(member *ast.MemberAccessExpression) (*fnSig, bool) {
	name, ok := member.Member.(*ast.Identifier)
	if !ok {
		return nil, false
	}
	iface, found, err := g.interfaceQualifier(member.Object)
	if !found || err != nil || iface == nil || iface.className != errorClass {
		return nil, false
	}
	sig := g.errorMethod(name.Name)
	return sig, sig != nil
}

// errorMethod is a function that calls a method of Error on its argument.
func (g *gen) errorMethod(name string) *fnSig {
	method := ifaceMethod{name: name}
	switch name {
	case "message":
		method.ret = stringType()
	case "cause":
		method.ret = errorCauseType()
	default:
		return nil
	}
	return g.namedMethodAdapter(boundMethod{iface: &ifaceLayout{name: "Error", className: errorClass}, method: method}, errorType())
}

func (g *gen) interfaceQualifier(expr ast.Expression) (*ifaceLayout, bool, error) {
	name := ""
	switch value := expr.(type) {
	case *ast.Identifier:
		if _, bound := g.lookupBinding(value.Name); bound {
			return nil, false, nil
		}
		name = value.Name
	case *ast.MemberAccessExpression:
		id, ok := value.Object.(*ast.Identifier)
		member, named := value.Member.(*ast.Identifier)
		if !ok || !named || value.Safe || g.aliases[id.Name] == nil {
			return nil, false, nil
		}
		if g.aliases[id.Name].private[member.Name] {
			return nil, true, g.fail(expr, "%s is private in %s", member.Name, g.aliases[id.Name].full)
		}
		name = id.Name + "." + member.Name
	default:
		return nil, false, nil
	}
	typ, err := g.typeOf(ast.Ty(name))
	if err == nil && typ.kind != kindInterface {
		return nil, false, nil
	}
	if err == nil && typ.class == errorClass {
		return &ifaceLayout{name: "Error", className: errorClass}, true, nil
	}
	if err != nil || typ.class == "" {
		if _, bound := g.subst[name]; bound {
			return nil, false, nil
		}
		if iface := openInterfaceNamed(name, g.ifaces, g.structs); iface != nil && len(iface.typeParams) > 0 {
			return iface, true, nil
		}
		return nil, false, nil
	}
	iface := interfaceLayoutForClass(g.ifaces, typ.class)
	return iface, iface != nil, nil
}

func (g *gen) specializeExplicitMethod(template ifaceMethod, explicit []ast.TypeExpression, types []valType, at ast.Node) (ifaceMethod, error) {
	state := &specState{file: g.file, fn: g.fn, specs: allFunctionSpecs, structs: g.structs, ifaces: g.ifaces}
	method, err := state.demandGenericMethod([]ifaceMethod{template}, explicit, types, at, valType{})
	if err != nil {
		return ifaceMethod{}, err
	}
	blanketPending = append(blanketPending, state.fresh...)
	fresh, err := missingGenericImpls(g.file, allFunctionSpecs, g.structs, g.ifaces)
	if err != nil {
		return ifaceMethod{}, err
	}
	blanketPending = append(blanketPending, fresh...)
	return method, nil
}

func (g *gen) qualifiedViewMethod(iface *ifaceLayout, name string, target valType, args []ast.Expression, explicit []ast.TypeExpression, at ast.Node) (*fnSig, bool, error) {
	key := ""
	for _, template := range iface.genericMethods {
		if template.name != name {
			continue
		}
		types, err := g.namedMethodArgumentTypes(template, args, explicit, target)
		if err != nil {
			return nil, true, err
		}
		method, err := g.specializeExplicitMethod(template, explicit, types, at)
		if err != nil {
			return nil, true, err
		}
		key = method.specialization
		if method.staticOnly {
			return nil, true, g.fail(at, "method %s requires a concrete receiver", name)
		}
		break
	}
	if key == "" && len(explicit) > 0 {
		return nil, true, g.fail(at, "method %s does not take type arguments", name)
	}
	for _, method := range iface.methods {
		if method.name != name || method.specialization != key {
			continue
		}
		if method.staticOnly {
			return nil, true, g.fail(at, "method %s requires a concrete receiver", name)
		}
		return g.namedMethodAdapter(boundMethod{iface: iface, method: method}, target), true, nil
	}
	return nil, true, g.fail(at, "interface %s has no method %s", iface.name, name)
}

// nameInPackage drops the package of a qualified name (`json.ToJson`).
func nameInPackage(name string) string { return name[strings.LastIndexByte(name, '.')+1:] }
