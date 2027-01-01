package graal

import (
	"fmt"
	"slices"
	"strings"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/shadow"
	"able/interpreter-go/pkg/typechecker"
)

// An interface may declare a method of a base again with another signature
// (§10.1.5). Seen as the base, its values keep the base's method: the derived
// interface has both, its own under the source name and the base's under a name
// that no source lookup finds. On the JVM the base's keeps its slot, since the
// class of the derived interface extends the base's, and the new one has a slot
// of its own.

// declaredName is the name of a method in the source.
func (m ifaceMethod) declaredName() string {
	if m.replaced != "" {
		return m.replaced
	}
	return m.name
}

// behind is the base's method that a derived interface keeps beside its own.
func (m ifaceMethod) behind() ifaceMethod {
	if m.replaced == "" {
		m.replaced = m.name
		m.name += "$of$" + strings.ReplaceAll(m.owner.className, "/", "_")
	}
	return m
}

// under gives a method the place that another one, of the same declaration, has
// in a derived interface.
func (m ifaceMethod) under(slot ifaceMethod) ifaceMethod {
	m.name, m.replaced, m.slot = slot.name, slot.replaced, slot.slot
	return m
}

// declares reports whether the two are one method of one interface.
func (m ifaceMethod) declares(other ifaceMethod) bool {
	return m.owner != nil && other.owner != nil && m.owner.className == other.owner.className && m.declaredName() == other.declaredName()
}

// inherit adds the methods of a base to the interface. same compares two
// methods of one name. The specializations of a generic method follow it.
func (layout *ifaceLayout) inherit(base *ifaceLayout, same func(own, base ifaceMethod) (bool, error), adopt func(ifaceMethod) ifaceMethod) error {
	for _, method := range append(slices.Clone(base.methods), base.genericMethods...) {
		if method.specialization == "" {
			if err := layout.inheritMethod(adopt(method), same); err != nil {
				return err
			}
		}
	}
	for _, method := range base.methods {
		if method.specialization == "" {
			continue
		}
		for _, generic := range layout.genericMethods {
			if generic.declares(method) {
				publishSpecialized(layout, adopt(method).under(generic))
			}
		}
	}
	return nil
}

// writtenMethod is the method of this name as declared, no specialization.
func (layout *ifaceLayout) writtenMethod(name string) *ifaceMethod {
	for i := range layout.methods {
		if layout.methods[i].name == name && layout.methods[i].specialization == "" {
			return &layout.methods[i]
		}
	}
	return genericMethodNamed(layout, name)
}

func (layout *ifaceLayout) inheritMethod(method ifaceMethod, same func(own, base ifaceMethod) (bool, error)) error {
	existing := layout.writtenMethod(method.name)
	if existing == nil {
		keepMethod(layout, method)
		return nil
	}
	if existing.declares(method) {
		return nil
	}
	if equal, err := same(*existing, method); err != nil || equal {
		return err
	}
	switch {
	case existing.owner == layout || existing.owner == layout.origin || ifaceExtends(existing.owner.className, method.owner.className):
		if existing.owner != nil && existing.slot == "" {
			// The same in every program, for code loaded at run time.
			existing.slot = existing.name + "$" + foreignInterfaceFamily(existing.owner)[:16]
		}
		hidden := method.behind()
		if layout.writtenMethod(hidden.name) == nil {
			keepMethod(layout, hidden)
		}
	case ifaceExtends(method.owner.className, existing.owner.className):
		*existing = existing.behind()
		keepMethod(layout, method)
	default:
		return fmt.Errorf("%s and %s declare %s differently: declare it in %s as well (spec 10.1.5)",
			shadow.SourceName(existing.owner.name), shadow.SourceName(method.owner.name), method.declaredName(), shadow.SourceName(layout.name))
	}
	return nil
}

// sameSignature compares two methods as the interfaces declare them.
func sameSignature(own, base ifaceMethod, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) bool {
	if own.sig == nil || base.sig == nil {
		return methodDesc(own.params, own.ret) == methodDesc(base.params, base.ret)
	}
	return own.static == base.static && signatureLabel(own, structs, ifaces) == signatureLabel(base, structs, ifaces)
}

func signatureLabel(method ifaceMethod, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) string {
	structs, ifaces, leave := enterInterfaceTypes(method.owner, structs, ifaces)
	defer leave()
	parameters := map[string]string{}
	for i, parameter := range method.sig.GenericParams {
		if parameter != nil && parameter.Name != nil {
			parameters[parameter.Name.Name] = fmt.Sprintf("#%d", i)
		}
	}
	constructor, _ := interfaceConstructor(method.owner)
	var label func(ast.TypeExpression) string
	all := func(types []ast.TypeExpression) string {
		labels := make([]string, len(types))
		for i, typ := range types {
			labels[i] = label(typ)
		}
		return strings.Join(labels, ",")
	}
	label = func(expr ast.TypeExpression) string {
		if expr == nil {
			return "void"
		}
		if interfaceSelfType(expr, method.owner) {
			return "Self"
		}
		if name, ok := typeNameOf(expr); ok && name == constructor && name != "" {
			return "Self"
		}
		if name, ok := typeNameOf(expr); ok && parameters[name] != "" {
			return parameters[name]
		}
		if !containsInterfaceSelf(expr, method.owner) && !mentionsType(expr, constructor, parameters) {
			if typ, err := resolveTypeEnv(expr, structs, ifaces, method.ifaceSubst); err == nil {
				return typeKey(typ)
			}
		}
		switch t := expr.(type) {
		case *ast.GenericTypeExpression:
			return "(" + label(t.Base) + " " + all(t.Arguments) + ")"
		case *ast.NullableTypeExpression:
			return "?" + label(t.InnerType)
		case *ast.ResultTypeExpression:
			return "!" + label(t.InnerType)
		case *ast.UnionTypeExpression:
			return "(|" + all(t.Members) + ")"
		case *ast.FunctionTypeExpression:
			return "((" + all(t.ParamTypes) + ")->" + label(t.ReturnType) + ")"
		}
		return ast.TypeLabel(expr)
	}
	var out []string
	for i, param := range method.sig.Params {
		if i > 0 || method.static {
			out = append(out, label(paramTypeExpr(param)))
		}
	}
	return fmt.Sprintf("%d(%s)->%s", len(parameters), strings.Join(out, ";"), label(method.sig.ReturnType))
}

// mentionsType reports one of the names in a type.
func mentionsType(expr ast.TypeExpression, name string, names map[string]string) bool {
	found := false
	ast.Walk(expr, func(node ast.Node) bool {
		if simple, ok := node.(*ast.SimpleTypeExpression); ok {
			used, _ := typeNameOf(simple)
			found = found || used != "" && (used == name || names[used] != "")
		}
		return !found
	})
	return found
}

// receiverInterfaces names the interfaces through which the code sees the
// value: the bounds of its type parameter or, in the default body of an
// interface method, that interface. The list is nil for a value of its own type.
func (g *gen) receiverInterfaces(receiver typechecker.BoundReceiver, bounded bool, value valType) []string {
	if bounded {
		return receiver.Interfaces
	}
	if g.fn != nil && g.fn.defaultOwner != nil && g.fn.self.same(value) {
		return []string{shadow.SourceName(g.fn.defaultOwner.name)}
	}
	return nil
}

// seenInDefaultBody reports the method that `Self.name()` means in the default
// body that is lowered: the one its interface has.
func (g *gen) seenInDefaultBody(method ifaceMethod, name string) bool {
	if method.declaredName() != name {
		return false
	}
	if owner := g.fn.defaultOwner; owner != nil {
		if seen := owner.writtenMethod(name); seen != nil && seen.owner != nil {
			return method.owner != nil && method.owner.name == seen.owner.name
		}
	}
	return method.name == name
}

func declaredBy(method ifaceMethod, owners []string) bool {
	return method.owner != nil && slices.Contains(owners, shadow.SourceName(method.owner.name))
}

// replacedMethods are the methods that the named interfaces declare and that
// the implementations of the value keep behind those of derived interfaces.
func (g *gen) replacedMethods(value valType, name string, owners []string) ([]boundMethod, error) {
	if len(owners) == 0 || value.kind == kindInterface {
		return nil, nil
	}
	var found []boundMethod
	for _, layout := range implementationLayoutsFor(value, g.structs) {
		for _, bound := range layout.methodImpls {
			if bound.method.declaredName() == name && declaredBy(bound.method, owners) && !bound.method.static && dictionaryAllows(value, bound.iface) {
				found = append(found, bound)
			}
		}
	}
	found, err := mostSpecificImplementationMethods(found)
	return distinctBoundMethods(found), err
}

// seenTemplates are the generic methods of a name that the value has for code
// that sees it through the named interfaces.
func (g *gen) seenTemplates(value valType, name string, owners []string) ([]ifaceMethod, error) {
	templates, err := genericMethodsNamed(value, name, g.structs, g.ifaces)
	if err != nil || len(owners) == 0 || value.kind == kindInterface {
		return templates, err
	}
	if slices.ContainsFunc(templates, func(template ifaceMethod) bool { return declaredBy(template, owners) }) {
		return slices.DeleteFunc(slices.Clone(templates), func(template ifaceMethod) bool { return !declaredBy(template, owners) }), nil
	}
	var replaced []boundMethod
	for _, layout := range implementationLayoutsFor(value, g.structs) {
		for _, impl := range layout.genericImpls {
			if impl.method.declaredName() == name && impl.via != nil && declaredBy(impl.method, owners) && !impl.method.static && dictionaryAllows(value, impl.via) {
				replaced = append(replaced, boundMethod{iface: impl.via, method: impl.method})
			}
		}
	}
	if replaced, err = mostSpecificImplementationMethods(replaced); err != nil || len(replaced) == 0 {
		return templates, err
	}
	templates = nil
	for _, method := range replaced {
		templates = append(templates, method.method)
	}
	return distinctMethodTemplates(templates), nil
}

// seenInterface is the interface as which the code sees an interface value
// whose own interface has another method of this name: in the body of
// `fn double(xs: C) where C: Iterable i32`, called with an Iterator, `xs.map`
// is the one of Iterable. It is the value's own type if nothing differs.
func (g *gen) seenInterface(value valType, name string, owners []string) valType {
	if value.kind != kindInterface || len(owners) == 0 {
		return value
	}
	iface, err := interfaceValueLayout(value, g.structs, g.ifaces)
	if err != nil || iface == nil {
		return value
	}
	named := func(method ifaceMethod) bool { return method.name == name && method.specialization == "" }
	methods := append(slices.Clone(iface.methods), iface.genericMethods...)
	methods = slices.DeleteFunc(methods, func(method ifaceMethod) bool { return !named(method) })
	if len(methods) == 0 || slices.ContainsFunc(methods, func(method ifaceMethod) bool { return declaredBy(method, owners) }) {
		return value
	}
	view := func(base *ifaceLayout) valType {
		return valType{kind: kindInterface, class: base.className, arguments: base.args}
	}
	for _, base := range foreignCapturedInterfaces(iface) {
		if slices.Contains(owners, shadow.SourceName(base.name)) {
			return view(base)
		}
	}
	if layout := implementationLayout(value, g.structs); layout != nil {
		for _, impl := range layout.genericImpls {
			if impl.via != nil && slices.Contains(owners, shadow.SourceName(impl.via.name)) && dictionaryAllows(value, impl.via) {
				return view(impl.via)
			}
		}
		for _, bound := range layout.methodImpls {
			if slices.Contains(owners, shadow.SourceName(bound.iface.name)) && dictionaryAllows(value, bound.iface) {
				return view(bound.iface)
			}
		}
	}
	return value
}

// withoutReplaced drops the methods of interfaces that another candidate's
// interface builds on and declares anew, or whose values implement them. A type can have both by separate
// implementations; the derived interface's is the more specific (§10.1.5).
func withoutReplaced[T any](found []T, method func(T) ifaceMethod) []T {
	if len(found) < 2 {
		return found
	}
	kept := found[:0:0]
	for _, candidate := range found {
		base := method(candidate)
		if base.owner == nil || !slices.ContainsFunc(found, func(other T) bool { return replaces(method(other), base) }) {
			kept = append(kept, candidate)
		}
	}
	return kept
}

// valuesImplement reports an implementation of one interface for another
// (`impl Iterable T for Iterator T`).
func valuesImplement(target, iface *ifaceLayout) bool {
	declaration := func(layout *ifaceLayout) *ifaceLayout {
		if layout != nil && layout.template != nil {
			return layout.template
		}
		return layout
	}
	target, iface = declaration(target), declaration(iface)
	return slices.ContainsFunc(interfaceImplTemplates, func(template *interfaceImplTemplate) bool {
		return template.target != nil && template.definition.ImplName == nil && declaration(template.target) == target && declaration(template.iface) == iface
	})
}

func replaces(method, base ifaceMethod) bool {
	if method.owner == nil || method.owner == base.owner || method.declaredName() != base.declaredName() {
		return false
	}
	if base.owner != nil && valuesImplement(method.owner, base.owner) {
		return true
	}
	for _, iface := range []*ifaceLayout{method.context, method.owner} {
		if iface == nil {
			continue
		}
		for _, methods := range [][]ifaceMethod{iface.methods, iface.genericMethods} {
			if slices.ContainsFunc(methods, func(kept ifaceMethod) bool {
				return kept.replaced != "" && kept.replaced == base.declaredName() && kept.owner.className == base.owner.className
			}) {
				return true
			}
		}
	}
	return false
}

// severalInterfaceMethods reports an interface value that has methods of the
// name from more than one interface.
func (g *gen) severalInterfaceMethods(value valType, name string) bool {
	iface, err := interfaceValueLayout(value, g.structs, g.ifaces)
	if err != nil || iface == nil {
		return false
	}
	owner := ""
	several := func(method ifaceMethod) bool {
		if method.declaredName() != name || method.owner == nil {
			return false
		}
		first := owner == ""
		if first {
			owner = method.owner.className
		}
		return !first && method.owner.className != owner
	}
	if slices.ContainsFunc(iface.methods, several) || slices.ContainsFunc(iface.genericMethods, several) {
		return true
	}
	layout := implementationLayout(value, g.structs)
	return owner != "" && layout != nil &&
		(slices.ContainsFunc(layout.methodImpls, func(bound boundMethod) bool { return several(bound.method) }) ||
			slices.ContainsFunc(layout.genericImpls, func(impl genericImpl) bool { return several(impl.method) }))
}

// methodSeenAs is the name that the method of an interface has in the
// dictionary of one built on it.
func methodSeenAs(dictionary, want *ifaceLayout, name string) string {
	declared := ifaceMethodNamed(want, name)
	if declared == nil {
		declared = genericMethodNamed(want, name)
	}
	if declared == nil {
		return name
	}
	for _, methods := range [][]ifaceMethod{dictionary.methods, dictionary.genericMethods} {
		for _, method := range methods {
			if method.declares(*declared) {
				return method.name
			}
		}
	}
	return name
}
