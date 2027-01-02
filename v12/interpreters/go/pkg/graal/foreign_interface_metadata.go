package graal

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"able/interpreter-go/pkg/ast"
)

const foreignInterfacesClass = "able/prog/ForeignInterfaces"
const foreignViewClass = foreignInterfacesClass + "$View"
const interfaceProofsPath = "META-INF/able-jvm-interface-proofs"

func foreignNominalDeclaration(filename string, declaration ast.Node) string {
	if origin := dynamicNominalOrigin(filename, declaration); origin != "" {
		return origin
	}
	if origin := originOf(declaration); origin != "" {
		return declarationPath(origin)
	}
	return declarationPath(filename)
}

func interfaceBridgeSlots(iface *ifaceLayout) []ifaceMethod {
	declared := iface
	if declared.origin != nil {
		declared = declared.origin
	}
	if declared.abi != nil {
		declared = declared.abi
	}
	slots := append([]ifaceMethod(nil), declared.methods...)
	for _, base := range iface.concreteBaseLayouts {
		source := base
		if source.origin != nil {
			source = source.origin
		}
		if source.abi != nil {
			source = source.abi
		}
		slots = append(slots, source.methods...)
	}
	seen := map[string]bool{}
	var result []ifaceMethod
	for _, slot := range slots {
		key := interfaceMethodJVM(slot) + methodDesc(slot.params, slot.ret)
		if !slot.staticOnly && !seen[key] {
			seen[key] = true
			result = append(result, slot)
		}
	}
	return result
}

func foreignSlotIdentity(slot ifaceMethod) string {
	var parts []string
	for _, param := range slot.params {
		parts = append(parts, foreignTypeIdentity(param, map[string]bool{}))
	}
	ret := foreignTypeIdentity(slot.ret, map[string]bool{})
	if slot.selfRet {
		ret = "Self"
	}
	return strings.Join(parts, ",") + "->" + ret
}

// A shared outer helper (for example Outcome) does not make a nested nominal
// payload assignable across loaders. Such slots need explicit value conversion.
func foreignSlotRepresentable(slot ifaceMethod) bool {
	for _, param := range slot.params {
		if !foreignValueRepresentable(param) {
			return false
		}
	}
	return slot.selfRet || foreignValueRepresentable(slot.ret)
}

func foreignValueRepresentable(value valType) bool {
	switch value.kind {
	case kindVoid, kindUnit, kindLong, kindFloat, kindDouble, kindBool, kindString, kindNil, kindWide, kindFieldValue, kindHostHandle, kindMutex, kindDyn:
		return true
	case kindStruct, kindInterface, kindUnion, kindFunc, kindArray, kindIter:
		return true // The linked slot must prove every actual nested Class identity.
	case kindOption, kindResult, kindChannel, kindFuture:
		return value.elem != nil && foreignValueRepresentable(*value.elem)
	}
	return false
}

func foreignScopeName(home *pkgScope) string {
	if home == nil {
		return ""
	}
	if home.dynamicSource {
		return "@dynamic"
	}
	return packageIdentity(home.full)
}

// foreignAdapterScope lists the calling package and those whose
// implementations it imports, for a choice made when the code runs.
func (g *gen) foreignAdapterScope() string {
	var home *pkgScope
	if g.fn != nil {
		home = g.fn.home
	}
	if home == nil && activeGlobals != nil {
		home = activeGlobals.home
	}
	names := append([]string{foreignScopeName(home)}, home.implementationPackages()...)
	for region := currentImportRegion(); region != nil; region = region.parent {
		for _, imported := range region.imports {
			names = append(names, foreignScopeName(imported))
		}
	}
	return strings.Join(names, "\n")
}

// implementationPackages names the packages whose implementations scope uses
// without their being declared at home (§13.5), scope included, in order.
func (scope *pkgScope) implementationPackages() []string {
	if scope == nil {
		return []string{""}
	}
	if scope.providers != nil && scope.providerImports == len(scope.imports) {
		return scope.providers
	}
	names := map[string]bool{foreignScopeName(scope): true}
	for _, imported := range scope.moduleImports() {
		names[foreignScopeName(imported)] = true
	}
	seen := map[*pkgScope]bool{}
	var visit func(*pkgScope)
	visit = func(current *pkgScope) {
		if current == nil || seen[current] {
			return
		}
		seen[current] = true
		if name := foreignScopeName(current); !names[name] && current.ast != nil {
			for _, statement := range current.ast.Body {
				definition, ok := statement.(*ast.ImplementationDefinition)
				if ok && !definition.IsPrivate && !homeImplementation(current, definition) && scope.seesImplementation(current.types.globals, definition, nil) {
					names[name] = true
					break
				}
			}
		}
		for _, imported := range current.imports {
			visit(imported)
		}
	}
	visit(scope)
	scope.providers, scope.providerImports = sortedKeys(names), len(scope.imports)
	return scope.providers
}

// foreignAccess says who uses an implementation; ForeignInterfaces.Access has
// the same names.
func foreignAccess(home *pkgScope, definition *ast.ImplementationDefinition) string {
	switch {
	case definition == nil:
	case definition.IsPrivate:
		return "PRIVATE"
	case home != nil && homeImplementation(home, definition):
		return "HOME"
	}
	return "IMPORTED"
}

func foreignCapturedInterfaces(iface *ifaceLayout) []*ifaceLayout {
	seen := map[string]bool{}
	var result []*ifaceLayout
	var add func(*ifaceLayout)
	add = func(iface *ifaceLayout) {
		if iface == nil || seen[iface.className] {
			return
		}
		seen[iface.className] = true
		result = append(result, iface)
		for _, base := range append(append([]*ifaceLayout(nil), iface.bases...), iface.concreteBaseLayouts...) {
			add(base)
		}
	}
	add(iface)
	return result
}

func foreignInterfaceProofMetadata(classes map[string][]byte, structs map[string]*structLayout, unit *unitBuild) []byte {
	var rows []string
	offered := map[*interfaceImplTemplate]string{}
	for _, layout := range allImplementationLayouts(structs) {
		if layout.primitiveType != nil {
			continue
		}
		whole := unit == nil || unit.describes(layout)
		if !whole && !activeDeadCode.implements {
			continue
		}
		carrier := strings.ReplaceAll(layout.className, "/", ".")
		origin := foreignCarrierOrigin(layout, map[string]bool{})
		if whole {
			rows = append(rows, "N\t"+carrier+"\t"+origin)
		}
		rows = append(rows, unresolvedForeignProofs(carrier, layout, origin, offered, !whole)...)
		seen := layoutImplementations(layout)
		implementations := distinctImplementations(seen)
		if !whole {
			implementations = unit.described(layout)
		}
		for _, iface := range implementations {
			impl := iface.implementation
			viewName := ""
			if impl.target.same(layoutSelfType(layout)) {
				// A proof remains present even when a required ABI slot is not
				// lowered. It must never turn into false nonconformance.
				var body []byte
				if viewName, body = implementationView(layout, iface); viewName != "" {
					classes[viewName+".class"] = body
				}
			}
			var dominated []string
			for other := range seen {
				if other != nil && implementationMoreSpecific(iface, other) {
					dominated = append(dominated, implementationIdentity(other))
				}
			}
			sort.Strings(dominated)
			var home *pkgScope
			if impl.site != nil {
				home = impl.site.home
			}
			rows = append(rows, strings.Join([]string{"P", carrier, foreignInterfaceIdentity(iface), foreignScopeName(home), foreignAccess(home, impl.definition), impl.name, strings.ReplaceAll(viewName, "/", "."), implementationIdentity(iface), strings.Join(slices.Compact(dominated), ","), origin, foreignProofSymbol(iface)}, "\t"))
		}
	}
	for name, view := range interfaceViews {
		if unit != nil && !unit.kept[name] {
			continue
		}
		class := strings.ReplaceAll(name, "/", ".")
		for _, iface := range foreignCapturedInterfaces(view.iface) {
			rows = append(rows, "V\t"+class+"\t"+foreignInterfaceIdentity(iface))
		}
		for _, slot := range interfaceBridgeSlots(view.iface) {
			rows = append(rows, strings.Join([]string{"S", class, interfaceMethodJVM(slot), methodDesc(slot.params, slot.ret), foreignSlotIdentity(slot), fmt.Sprint(slot.selfRet), foreignSelfReturnIdentity(slot), foreignSlotClasses(slot)}, "\t"))
		}
	}
	for name, bridge := range foreignInterfaceBridges {
		if unit != nil && !unit.kept[name] {
			continue
		}
		iface := allIfaces[bridge.target.class]
		class := strings.ReplaceAll(name, "/", ".")
		for _, captured := range foreignCapturedInterfaces(iface) {
			rows = append(rows, "V\t"+class+"\t"+foreignInterfaceIdentity(captured))
		}
		for _, slot := range interfaceBridgeSlots(iface) {
			rows = append(rows, strings.Join([]string{"S", class, interfaceMethodJVM(slot), methodDesc(slot.params, slot.ret), foreignSlotIdentity(slot), fmt.Sprint(slot.selfRet), foreignSelfReturnIdentity(slot), foreignSlotClasses(slot)}, "\t"))
		}
	}
	sort.Strings(rows)
	var unique []string
	for _, row := range rows {
		if len(unique) == 0 || unique[len(unique)-1] != row {
			unique = append(unique, row)
		}
	}
	return []byte("ABLE-JVM-INTERFACE-PROOFS-5\n" + strings.Join(unique, "\n") + "\n")
}

// implementationView makes the view of a struct as an interface it implements,
// "" when the implementation has no body for a slot.
func implementationView(layout *structLayout, iface *ifaceLayout) (string, []byte) {
	name := interfaceViewName(layoutSelfType(layout), valType{kind: kindInterface, class: iface.className}) + "_" + implementationIdentity(iface)
	view, captured := interfaceViews[name]
	if !captured {
		view = interfaceView{value: layoutSelfType(layout), iface: iface, layout: layout}
	}
	_, iterator := iteratorElement(valType{kind: kindInterface, class: iface.className})
	body, err := emitInterfaceViewClass(name, view)
	if err != nil || iterator && !captured {
		return "", nil
	}
	interfaceViews[name] = view
	return name, body
}

// layoutImplementations lists the interfaces that a struct implements.
func layoutImplementations(layout *structLayout) map[*ifaceLayout]bool {
	seen := map[*ifaceLayout]bool{}
	for _, owner := range implementationLayoutsWithCarrier(layoutSelfType(layout), layout) {
		for _, method := range owner.methodImpls {
			seen[method.iface] = true
		}
		for _, method := range owner.genericImpls {
			seen[method.via] = true
		}
	}
	return seen
}

// distinctImplementations leaves out builds of one implementation that differ
// only in how much their type arguments' evidence says (`String` that can be
// hashed, or hashed and shown). Where they selected different implementations
// for an argument, all stay, and choosing one of them is ambiguous.
func distinctImplementations(seen map[*ifaceLayout]bool) []*ifaceLayout {
	var all, kept []*ifaceLayout
	for iface := range seen {
		if iface != nil && iface.implementation != nil {
			all = append(all, iface)
		}
	}
	sort.Slice(all, func(i, j int) bool { return implementationIdentity(all[i]) < implementationIdentity(all[j]) })
	for _, iface := range all {
		if !slices.ContainsFunc(kept, func(other *ifaceLayout) bool { return sameImplementationBuild(iface, other) }) {
			kept = append(kept, iface)
		}
	}
	return kept
}

func sameImplementationBuild(a, b *ifaceLayout) bool {
	x, y := a.implementation, b.implementation
	return x.definition != nil && x.definition == y.definition && x.target.same(y.target) && foreignInterfaceIdentity(a) == foreignInterfaceIdentity(b) &&
		!mentionsNamedEvidence(x.target) && !mentionsNamedEvidence(y.target) && !conflictingTypeEvidence(x.target, y.target)
}

// mentionsNamedEvidence reports a type argument whose implementation a program
// chose with `using`.
func mentionsNamedEvidence(typ valType) bool {
	return slices.ContainsFunc(typ.dictionaries, namedDictionary) || typ.elem != nil && mentionsNamedEvidence(*typ.elem) ||
		slices.ContainsFunc(typ.arguments, mentionsNamedEvidence) || slices.ContainsFunc(typ.variants, mentionsNamedEvidence)
}

// Do not instantiate unrelated library bodies merely to serialize an inventory.
// Unmaterialized generic evidence stays explicit: absence is not nonconformance.
// unitOnly leaves out the implementations of library packages.
func unresolvedForeignProofs(carrier string, layout *structLayout, origin string, offered map[*interfaceImplTemplate]string, unitOnly bool) []string {
	var rows []string
	actual := layoutSelfType(layout)
	// An instance is named after its arguments as well (`Box_i32`).
	own := layout.name
	if layout.template != nil {
		own = layout.template.name
	}
	own = own[strings.LastIndex(own, ".")+1:]
	key := implementationEligibilityKey(actual)
	for _, template := range interfaceImplTemplates {
		if template.target != nil || template.applied[key] || unitOnly && (template.home == nil || libraryPackage(template.home.full)) {
			continue
		}
		if _, nullable := template.definition.TargetType.(*ast.NullableTypeExpression); nullable || template.staticallyRejects(actual) {
			continue // a struct is no `?T` and no `void`
		}
		target, known := offered[template]
		if !known {
			target = offeredTarget(template)
			offered[template] = target
		}
		if !strings.HasPrefix(target, "*") && target != own {
			continue // written for another struct, which this program may not use
		}
		covered := false
		for _, iface := range template.materializations {
			covered = covered || unionTargetServes(implementationTarget(iface), actual)
		}
		if covered || len(template.definition.GenericParams) == 0 && len(template.materializations) != 0 {
			continue
		}
		family := "*"
		symbol := "alias:" + template.definition.InterfaceName.Name
		if template.iface != nil {
			family = foreignInterfaceFamily(template.iface)
			symbol = template.iface.idPrefix + ":" + template.iface.name
		}
		name := ""
		if template.definition.ImplName != nil {
			name = template.definition.ImplName.Name
		}
		rows = append(rows, strings.Join([]string{"U", carrier, family, foreignScopeName(template.home), foreignAccess(template.home, template.definition), name, origin, symbol}, "\t"))
	}
	return rows
}
