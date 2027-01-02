package graal

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// A value of a bounded struct keeps the implementations its literal chose
// for the struct's bounds (spec 10.3.6). The choice is an interned string in
// the struct's captureField; a method specialization whose own choice differs
// reroutes, on entry, to the specialization for the value's choice.
const captureField = "$impls"
const captureFieldDesc = "Ljava/lang/Object;"

// captureRequest starts the key of an implementation applied for one choice.
const captureRequest = "capture:"

type captureCombo struct {
	key  string
	args []valType // the struct's type arguments, carrying the chosen dictionaries
	// applied are the types of the struct's bounds on types made with its
	// parameters, in the same way.
	applied []valType
}

type captureRoute struct {
	sig     *fnSig
	method  *methodTarget
	binding *methodCallBinding
	caller  *globalScope
	layout  string
	owners  []string // the methods block's parameter for each struct parameter
	key     string
	targets map[string]*fnSig
	emitted int // one more than the number of targets its method was written with
	// impl is set for a method of an `impl I for S T` materialization.
	impl *implCaptureRoute
}

type implCaptureRoute struct {
	template *interfaceImplTemplate
	scope    typeScope // the scope that first materialized the implementation
	value    valType
	want     *ifaceLayout
}

var captureBoundCache map[string]map[string][]string
var appliedBoundCache map[string][]appliedBound
var captureCombos map[string][]captureCombo
var captureRoutes []*captureRoute

func resetCaptureState() {
	captureBoundCache = map[string]map[string][]string{}
	appliedBoundCache = map[string][]appliedBound{}
	captureCombos = map[string][]captureCombo{}
	captureRoutes = nil
	implCaptureFns = nil
	pendingImplRoutes = nil
}

func captureTemplateScope(tmpl *structTemplate) (map[string]*structLayout, map[string]*ifaceLayout) {
	if tmpl.home != nil {
		return tmpl.home.structs, tmpl.home.ifaces
	}
	return allStructs, allIfaces
}

func keepsImplementations(layout *structLayout) bool {
	return layout.captures || layoutCaptureBounds(layout) != nil
}

// layoutCaptureBounds returns, per struct type parameter, the interface
// classes the struct declaration requires of it; nil for an unbounded struct.
func layoutCaptureBounds(layout *structLayout) map[string][]string {
	if layout == nil || layout.template == nil {
		return nil
	}
	if bounds, ok := captureBoundCache[layout.className]; ok {
		return bounds
	}
	tmpl := layout.template
	args := make([]valType, len(tmpl.typeParams))
	for i, name := range tmpl.typeParams {
		typ, ok := layout.subst[name]
		if !ok {
			return nil // not specialized yet
		}
		args[i] = typ
	}
	structs, ifaces := captureTemplateScope(tmpl)
	constraints, err := declarationConstraints(tmpl.home, tmpl.typeParams, tmpl.paramNodes, tmpl.where, args, structs, ifaces)
	if err != nil {
		return nil // a bound not lowered yet; ask again later
	}
	if _, applied := splitWhere(tmpl.where, tmpl.typeParams); len(constraints) == 0 && len(applied) == 0 {
		captureBoundCache[layout.className] = nil
		return nil
	}
	for name, classes := range constraints {
		classes = append([]string(nil), classes...)
		sort.Strings(classes)
		constraints[name] = classes
	}
	captureBoundCache[layout.className] = constraints
	return constraints
}

// captureKey names the implementations args carry for layout's bounds. With
// choose, a bound the arguments carry no dictionary for takes the
// implementation visible here. ok is false when some bound has no choice.
func captureKey(layout *structLayout, args, applied []valType, choose func(valType, *ifaceLayout) *ifaceLayout) (captureCombo, bool) {
	bounds := layoutCaptureBounds(layout)
	if bounds == nil || len(args) != len(layout.template.typeParams) {
		return captureCombo{}, false
	}
	_, ifaces := captureTemplateScope(layout.template)
	var parts []string
	capture := func(label string, arg valType, classes []string) (valType, bool) {
		if len(classes) != 0 && (arg.kind == kindInterface || arg.kind == kindDyn) {
			return arg, false
		}
		for _, class := range classes {
			var chosen *ifaceLayout
			for _, dictionary := range arg.dictionaries {
				if interfaceProvides(dictionary, class) {
					chosen = dictionary
					break
				}
			}
			if chosen == nil && choose != nil {
				if iface := interfaceLayoutForClass(ifaces, class); iface != nil {
					chosen = choose(arg, iface)
				}
			}
			if chosen == nil || chosen.isOpaqueProof {
				return arg, false
			}
			if !carriesDictionary(arg, chosen) {
				arg.dictionaries = append(append([]*ifaceLayout(nil), arg.dictionaries...), chosen)
			}
			parts = append(parts, fmt.Sprintf("%s:%s=%s", label, class, implementationIdentity(chosen)))
		}
		return arg, true
	}
	captured := captureCombo{args: append([]valType(nil), args...)}
	ok := true
	for i, name := range layout.template.typeParams {
		if captured.args[i], ok = capture(strconv.Itoa(i), captured.args[i], bounds[name]); !ok {
			return captureCombo{}, false
		}
	}
	for i, bound := range layoutAppliedBounds(layout) {
		value := bound.value
		if i < len(applied) {
			value = applied[i]
		}
		if value, ok = capture("w"+strconv.Itoa(i), value, bound.classes); !ok {
			return captureCombo{}, false
		}
		captured.applied = append(captured.applied, value)
	}
	captured.key = "impls:" + strings.Join(parts, ";")
	return captured, true
}

// substitutedEvidence gives a type argument without dictionaries the ones its
// type parameter carries in this specialization, when one parameter matches.
func (g *gen) substitutedEvidence(value valType) valType {
	if len(value.dictionaries) != 0 {
		return value
	}
	var found *valType
	for _, typ := range g.subst {
		if len(typ.dictionaries) == 0 || !typ.same(value) {
			continue
		}
		if found != nil && dictionarySpecKey(*found) != dictionarySpecKey(typ) {
			return value
		}
		match := typ
		found = &match
	}
	if found == nil {
		return value
	}
	return *found
}

func noteCaptureCombo(layout *structLayout, chosen captureCombo) {
	for _, combo := range captureCombos[layout.className] {
		if combo.key == chosen.key {
			return
		}
	}
	captureCombos[layout.className] = append(captureCombos[layout.className], chosen)
}

func structArguments(value valType, layout *structLayout) []valType {
	if len(value.arguments) == len(layout.template.typeParams) {
		return value.arguments
	}
	args := make([]valType, len(layout.template.typeParams))
	for i, name := range layout.template.typeParams {
		args[i] = layout.subst[name]
	}
	return args
}

// emitLiteralCapture stores, in the struct on the stack, the implementations
// the literal chose for the struct's bounds.
func (g *gen) emitLiteralCapture(expr *ast.StructLiteral, layout *structLayout, semantic valType) {
	if layoutCaptureBounds(layout) == nil {
		return
	}
	args := structArguments(semantic, layout)
	args = append([]valType(nil), args...)
	for i := range args {
		args[i] = g.designatedValue(expr, g.substitutedEvidence(args[i]))
	}
	var applied []valType
	for _, bound := range layoutAppliedBounds(layout) {
		applied = append(applied, g.designatedValue(expr, withBodyEvidence(bound.value)))
	}
	captured, ok := captureKey(layout, args, applied, func(value valType, iface *ifaceLayout) *ifaceLayout {
		selected, err := selectTypeInterfaceImplementation(value, iface, g.structs)
		if err != nil {
			return nil
		}
		return selected
	})
	if !ok {
		return
	}
	noteCaptureCombo(layout, captured)
	g.a.dup()
	g.a.ldcString(captured.key)
	g.a.putfield(layout.className, captureField, captureFieldDesc)
}

// methodCaptureOwners maps a methods block's target `S A B` onto the struct's
// parameters when each argument is one of the block's parameters.
func methodCaptureOwners(m *methodTarget, receiver valType) (*structLayout, []string) {
	if receiver.kind != kindStruct {
		return nil, nil
	}
	layout := layoutByClassName(nil, receiver.class)
	if layoutCaptureBounds(layout) == nil {
		return nil, nil
	}
	target, ok := m.target.(*ast.GenericTypeExpression)
	if !ok || len(target.Arguments) != len(layout.template.typeParams) {
		return nil, nil
	}
	if name, ok := typeNameOf(target.Base); !ok || name != layout.template.name {
		return nil, nil
	}
	owners := make([]string, len(target.Arguments))
	for i, arg := range target.Arguments {
		name, ok := typeNameOf(arg)
		if !ok {
			return nil, nil
		}
		known := false
		for _, parameter := range m.ownerParams {
			known = known || parameter.Name.Name == name
		}
		if !known {
			return nil, nil
		}
		owners[i] = name
	}
	return layout, owners
}

// bindStructBounds proves the struct's own bounds for a method on it, from
// the call's selections or the caller's implicit implementations, as the
// methods block's implied bounds.
func bindStructBounds(m *methodTarget, receiver valType, bound map[string]valType, caller *globalScope, selections []callUsingSelection) (map[string]valType, error) {
	layout, owners := methodCaptureOwners(m, receiver)
	if layout == nil {
		return bound, nil
	}
	bounds := layoutCaptureBounds(layout)
	structs, ifaces := captureTemplateScope(layout.template)
	previous := activeGlobals
	activeGlobals = caller
	defer func() { activeGlobals = previous }()
	bound = copyEnv(bound)
	for i, name := range layout.template.typeParams {
		classes := bounds[name]
		if len(classes) == 0 {
			continue
		}
		value, ok := bound[owners[i]]
		if !ok || value.kind == kindInterface || value.kind == kindDyn {
			continue
		}
		typ, err := bindCallUsing(value, classes, structs, ifaces, selections)
		if err != nil && len(selections) == 0 {
			continue // No implementation is visible here; the method's own bounds decide.
		}
		if err != nil {
			return nil, err
		}
		bound[owners[i]] = typ
	}
	return bound, nil
}

// noteCaptureRoute gives a new method specialization on a bounded struct its
// entry check when its implementations for the struct's bounds are known.
func noteCaptureRoute(sig *fnSig, m *methodTarget, binding *methodCallBinding, bound map[string]valType, caller *globalScope) {
	if m.static || len(sig.params) == 0 || len(sig.captureNames) != 0 {
		return
	}
	layout, owners := methodCaptureOwners(m, binding.receiver)
	if layout == nil || sig.params[0].kind != kindStruct || sig.params[0].class != layout.className {
		return
	}
	args := make([]valType, len(owners))
	for i, owner := range owners {
		args[i] = bound[owner]
	}
	for _, arg := range args {
		if arg.kind == kindInterface || arg.kind == kindDyn {
			return
		}
	}
	key := captureRouteKey(layout, args, structAppliedValues(bound))
	route := &captureRoute{sig: sig, method: m, binding: binding, caller: caller, layout: layout.className, owners: owners, key: key, targets: map[string]*fnSig{key: sig}}
	sig.captureRoute = route
	captureRoutes = append(captureRoutes, route)
}

// captureRouteKey names the choice that a specialization was made for.
func captureRouteKey(layout *structLayout, args, applied []valType) string {
	if len(applied) == len(layoutAppliedBounds(layout)) {
		if own, ok := captureKey(layout, args, applied, nil); ok {
			return own.key
		}
	}
	// This specialization proves the bounds with no implementation it can
	// name, so every value that keeps a choice takes its own body.
	return "impls:?"
}

var implCaptureFns map[*ifaceLayout][]*fnSig

// noteImplCaptureRoutes gives the methods of an implementation materialized
// for a bounded struct the same entry check as its inherent methods: a
// method called on a value uses the value's choice for the struct's bounds.
func noteImplCaptureRoutes(template *interfaceImplTemplate, scope typeScope, value, target valType, applied []valType, want *ifaceLayout, dictionary *ifaceLayout, fns []*fnSig) {
	if implCaptureFns == nil {
		implCaptureFns = map[*ifaceLayout][]*fnSig{}
		pendingImplRoutes = map[*fnSig]*pendingImplRoute{}
	}
	implCaptureFns[dictionary] = fns
	if target.kind != kindStruct {
		return
	}
	for _, sig := range fns {
		if sig.captureRoute == nil && len(sig.params) > 0 && len(sig.captureNames) == 0 &&
			sig.params[0].kind == kindStruct && sig.params[0].class == target.class {
			pendingImplRoutes[sig] = &pendingImplRoute{target: target, applied: applied, impl: &implCaptureRoute{template: template, scope: scope, value: value, want: want}}
		}
	}
}

type pendingImplRoute struct {
	target  valType
	applied []valType
	impl    *implCaptureRoute
}

var pendingImplRoutes map[*fnSig]*pendingImplRoute

// resolveImplCaptureRoute routes an implementation method once its struct's
// bounds can be read: they may not be lowered when the impl materializes.
func resolveImplCaptureRoute(sig *fnSig) {
	pending := pendingImplRoutes[sig]
	if pending == nil {
		return
	}
	delete(pendingImplRoutes, sig)
	layout := layoutByClassName(nil, pending.target.class)
	if layoutCaptureBounds(layout) == nil {
		return
	}
	if pending.impl.template.fixesStructBounds(layout) {
		return // No choice reaches the body; the methods it calls on self check their own.
	}
	args := structArguments(pending.target, layout)
	for _, arg := range args {
		if arg.kind == kindInterface || arg.kind == kindDyn {
			return
		}
	}
	key := captureRouteKey(layout, args, pending.applied)
	route := &captureRoute{sig: sig, layout: layout.className, key: key, targets: map[string]*fnSig{key: sig}, impl: pending.impl}
	sig.captureRoute = route
	captureRoutes = append(captureRoutes, route)
}

// fixesStructBounds reports an implementation target such as `HashMap String T`
// that names a type for every bounded parameter of the struct.
func (template *interfaceImplTemplate) fixesStructBounds(layout *structLayout) bool {
	target, ok := template.definition.TargetType.(*ast.GenericTypeExpression)
	if !ok || len(target.Arguments) != len(layout.template.typeParams) {
		return false
	}
	bounds, applied := layoutCaptureBounds(layout), layoutAppliedBounds(layout)
	for i, name := range layout.template.typeParams {
		if len(bounds[name]) == 0 && len(applied) == 0 {
			continue
		}
		argument, ok := typeNameOf(target.Arguments[i])
		if !ok {
			return false
		}
		for _, parameter := range implParameterNames(template.definition) {
			if parameter == argument {
				return false
			}
		}
	}
	return true
}

func (route *implCaptureRoute) specialize(sig *fnSig, combo captureCombo) (*fnSig, error) {
	value := route.value
	value.arguments = combo.args
	requestKey := captureRequest + typeKey(value) + dictionarySpecKey(value) + ":" + combo.key
	previous := currentTypes()
	defer previous.activate()
	route.scope.activate()
	defer route.withKeptApplied(combo.applied)()
	if _, err := route.template.apply(value, requestKey, route.want, nil); err != nil {
		return nil, err
	}
	dictionary := route.template.selections[requestKey]
	if dictionary == nil {
		return nil, nil
	}
	for _, candidate := range implCaptureFns[dictionary] {
		if candidate.fn == sig.fn && candidate.desc == sig.desc {
			return candidate, nil
		}
	}
	for _, candidate := range implCaptureFns[dictionary] {
		if candidate.fn != nil && sig.fn != nil && candidate.fn.ID != nil && sig.fn.ID != nil &&
			candidate.fn.ID.Name == sig.fn.ID.Name && candidate.desc == sig.desc {
			return candidate, nil
		}
	}
	return nil, nil
}

func captureRouteName(sig *fnSig) string {
	return sig.jvm + "$route"
}

// emitCaptureCheck sends a receiver whose stored choice differs from this
// specialization's to the specialization for its own choice.
func (g *gen) emitCaptureCheck() {
	resolveImplCaptureRoute(g.fn)
	route := g.fn.captureRoute
	if route == nil {
		return
	}
	body := "capture$body"
	g.a.aload(0)
	g.a.getfield(route.layout, captureField, captureFieldDesc)
	g.a.ldcString(route.key)
	g.a.pop(vtObject)
	g.a.pop(vtObject)
	g.a.branch(0xa5, body) // if_acmpeq
	g.a.aload(0)
	g.a.getfield(route.layout, captureField, captureFieldDesc)
	g.a.ifNull(body)
	slot := 0
	for _, typ := range g.fn.params {
		loadNative(g.a, slot, typ)
		slot += typ.slots()
	}
	g.a.invoke(0xb8, programClass, captureRouteName(g.fn), g.fn.desc, false)
	returnPartialValue(g.a, g.fn.ret)
	g.a.label(body)
}

// specializeCaptureRoutes specializes each routed method for every choice
// built for its struct, until no new specialization or choice appears.
func specializeCaptureRoutes(base *gen, emit func() error) error {
	for {
		progress := false
		for index := 0; index < len(captureRoutes); index++ {
			route := captureRoutes[index]
			for _, combo := range captureCombos[route.layout] {
				if _, done := route.targets[combo.key]; done {
					continue
				}
				sig, err := route.specialize(base, combo)
				if err != nil {
					return err
				}
				route.targets[combo.key] = sig
				progress = true
			}
		}
		routes := len(captureRoutes)
		if err := emit(); err != nil {
			return err
		}
		if !progress && len(captureRoutes) == routes {
			return nil
		}
	}
}

func (route *captureRoute) specialize(base *gen, combo captureCombo) (*fnSig, error) {
	if route.impl != nil {
		return route.impl.specialize(route.sig, combo)
	}
	binding := *route.binding
	binding.owner = copyEnv(binding.owner)
	binding.bound = copyEnv(binding.bound)
	for i, owner := range route.owners {
		binding.owner[owner] = combo.args[i]
		if _, ok := binding.bound[owner]; ok {
			binding.bound[owner] = combo.args[i]
		}
	}
	binding.receiver.arguments, binding.applied = combo.args, combo.applied
	if self, ok := binding.owner["Self"]; ok {
		self.arguments = combo.args
		binding.owner["Self"] = self
	}
	previous := activeGlobals
	activeGlobals = route.caller
	defer func() { activeGlobals = previous }()
	sig, err := base.specializeMethodTarget(route.method, &binding, nil)
	if err != nil {
		return nil, err
	}
	if sig.desc != route.sig.desc {
		return nil, nil // A different carrier cannot share the entry; the default body runs.
	}
	return sig, nil
}

// emitCaptureRouteMethods writes each routed specialization's dispatcher.
func (b *programBuild) emitCaptureRouteMethods() error {
	pool := b.pool
	for _, route := range captureRoutes {
		if route.emitted > len(route.targets) {
			continue
		}
		route.emitted = 1 + len(route.targets)
		a := newAssembler(pool)
		slot := 0
		for _, typ := range route.sig.params {
			a.noteLocal(slot, typ.vinfo())
			slot += typ.slots()
		}
		keys := make([]string, 0, len(route.targets))
		for key := range route.targets {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for index, key := range keys {
			target := route.targets[key]
			if key == route.key || target == nil {
				continue
			}
			next := fmt.Sprintf("capture$next%d", index)
			a.aload(0)
			a.getfield(route.layout, captureField, captureFieldDesc)
			a.ldcString(key)
			a.ifAcmpne(next)
			slot = 0
			for _, typ := range route.sig.params {
				loadNative(a, slot, typ)
				slot += typ.slots()
			}
			a.invoke(0xb8, programClass, target.jvm, target.desc, false)
			returnPartialValue(a, route.sig.ret)
			a.label(next)
		}
		a.newObject("java/lang/IllegalStateException")
		a.dup()
		a.ldcString("this method has no compiled version for the implementations this value keeps (§10.3.6)")
		a.invoke(0xb7, "java/lang/IllegalStateException", "<init>", "(Ljava/lang/String;)V", false)
		a.athrow()
		method, err := a.finish(0x0009, captureRouteName(route.sig), route.sig.desc)
		if err != nil {
			return err
		}
		b.put(method)
	}
	return nil
}

// withoutCapturedEvidence drops the dictionaries a bounded struct's type
// arguments carry for its bounds: the value keeps that choice, its type does
// not, so values built with different choices have one type.
func withoutCapturedEvidence(value valType) valType {
	if value.kind != kindStruct || len(value.arguments) == 0 {
		return value
	}
	layout := layoutByClassName(nil, value.class)
	bounds := layoutCaptureBounds(layout)
	if bounds == nil || len(value.arguments) != len(layout.template.typeParams) {
		return value
	}
	var arguments []valType
	for i, name := range layout.template.typeParams {
		if len(bounds[name]) == 0 || len(value.arguments[i].dictionaries) == 0 {
			continue
		}
		if arguments == nil {
			arguments = append([]valType(nil), value.arguments...)
		}
		kept := arguments[i].dictionaries[:0:0]
		for _, dictionary := range arguments[i].dictionaries {
			bounded := false
			for _, class := range bounds[name] {
				bounded = bounded || interfaceProvides(dictionary, class)
			}
			if !bounded {
				kept = append(kept, dictionary)
			}
		}
		arguments[i].dictionaries = kept
	}
	if arguments != nil {
		value.arguments = arguments
	}
	return value
}

func (g *gen) atStaticSite(site ast.Node) func() {
	previous, subst := g.staticSite, g.subst
	g.staticSite = site
	g.bindTypeReceiver(site)
	return func() { g.staticSite, g.subst = previous, subst }
}

// staticHint is the expected type of a type-qualified call with the
// designations at the call applied, so `HashSet.new()` under a designation
// builds a set that keeps the designated implementations.
func (g *gen) staticHint() valType {
	if g.staticSite == nil {
		return g.hint
	}
	return g.designatedValue(g.staticSite, g.hint)
}
