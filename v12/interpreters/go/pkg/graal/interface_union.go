package graal

import (
	"slices"
	"sort"

	"able/interpreter-go/pkg/ast"
)

func bindImplementationTarget(expr ast.TypeExpression, value valType, bound map[string]valType, params map[string]bool, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) error {
	if name, named := typeNameOf(expr); named && name == "void" && !params[name] {
		// `impl X for void` targets the void value.
		if value.kind == kindUnit {
			return nil
		}
		return implementationTargetMismatch{value}
	}
	if nullable, ok := expr.(*ast.NullableTypeExpression); ok && value.kind == kindUnion {
		// `nil | A | B` is `?(A | B)`: T of `impl X for ?T` is A | B.
		if rest, found := withoutNil(value); found {
			return bindTypeExpr(nullable.InnerType, rest, bound, params, structs, ifaces, nil)
		}
	}
	if err := bindTypeExpr(expr, value, bound, params, structs, ifaces, nil); err != nil {
		return err
	}
	target, err := resolveTypeEnv(expr, structs, ifaces, bound)
	if err != nil {
		return err
	}
	if !unionTargetContains(target, value) {
		return implementationTargetMismatch{value}
	}
	return nil
}

// withoutNil is the union of the other members of one that has nil.
func withoutNil(union valType) (valType, bool) {
	members := patternAlternatives(union)
	rest := slices.DeleteFunc(slices.Clone(members), func(member valType) bool { return member.kind == kindNil })
	if len(rest) == 0 || len(rest) == len(members) {
		return union, false
	}
	return internInlineUnionOrMember(rest), true
}

// Union implementations retain their declared receiver carrier. Membership
// supplies conformance evidence; it does not rewrite Self to one alternative.
func unionTargetContains(target, value valType) bool {
	if target.same(value) {
		return true
	}
	if target.kind != kindUnion {
		return false
	}
	return unionHasMembers(target, patternAlternatives(value))
}

func unionHasMembers(target valType, members []valType) bool {
	layout := unionValueLayout(target)
	if layout == nil {
		return false
	}
	for _, actual := range members {
		found := false
		for _, member := range layout.variants {
			found = found || member.same(actual)
		}
		if !found {
			return false
		}
	}
	return true
}

func implementationLayoutsFor(value valType, structs map[string]*structLayout) []*structLayout {
	direct := implementationLayout(value, structs)
	return implementationLayoutsWithCarrier(value, direct)
}

// Only union carriers can contribute implementations alongside the direct
// carrier. Keep them in dispatch order as they are created. Their methods
// can be populated later, so membership is checked at lookup time.
var unionImplLayouts []*structLayout

func registerUnionCarrier(layout *structLayout) {
	i := sort.Search(len(unionImplLayouts), func(i int) bool {
		return unionImplLayouts[i].className >= layout.className
	})
	unionImplLayouts = slices.Insert(unionImplLayouts, i, layout)
}

func implementationLayoutsWithCarrier(value valType, direct *structLayout) []*structLayout {
	var layouts []*structLayout
	if direct != nil {
		layouts = append(layouts, direct)
	}
	var members []valType
	for _, layout := range unionImplLayouts {
		if layout == direct || len(layout.methodImpls)+len(layout.genericImpls) == 0 {
			continue
		}
		target := *layout.primitiveType
		if target.kind == kindUnion && members == nil {
			members = patternAlternatives(value)
		}
		if target.same(value) || target.kind == kindUnion && unionHasMembers(target, members) {
			layouts = append(layouts, layout)
		}
	}
	return layouts
}

func implementationOwnerLayout(value valType, iface *ifaceLayout, structs map[string]*structLayout) *structLayout {
	for _, layout := range implementationLayoutsFor(value, structs) {
		for _, bound := range layout.methodImpls {
			if bound.iface == iface {
				return layout
			}
		}
		for _, impl := range layout.genericImpls {
			if impl.via == iface || impl.via == nil && impl.method.owner == iface {
				return layout
			}
		}
	}
	return nil
}

func implementationTarget(iface *ifaceLayout) valType {
	if iface != nil && iface.implementation != nil {
		return iface.implementation.target
	}
	return valType{}
}

func implementationMoreSpecific(a, b *ifaceLayout) bool {
	if follows := followsMembers(a); follows != followsMembers(b) {
		return !follows
	}
	if derived := derivedUnionImplementation(a); derived != derivedUnionImplementation(b) {
		return !derived
	}
	if a != nil && b != nil && a.implementation != nil && b.implementation != nil &&
		a.implementation.pattern != nil && b.implementation.pattern != nil {
		x, y := a.implementation, b.implementation
		if left, right := unionLikeTarget(a), unionLikeTarget(b); left != right && !x.pattern.wild && !y.pattern.wild {
			return right // A type's own implementation, before that of a union it belongs to.
		}
		if x.generic != y.generic {
			return !x.generic
		}
		if x.generic && !x.pattern.wild && !y.pattern.wild && x.pattern.constructor != y.pattern.constructor {
			// `Pair A B` is a member of `Maybe (Pair A B)`: a union subset.
			return unionTargetContains(implementationTarget(b), implementationTarget(a)) && !unionTargetContains(implementationTarget(a), implementationTarget(b))
		}
		return implementationPatternContains(*x.pattern, *y.pattern) &&
			!implementationPatternContains(*y.pattern, *x.pattern)
	}
	x, y := implementationTarget(a), implementationTarget(b)
	return unionTargetContains(y, x) && !unionTargetContains(x, y)
}

func unionLikeTarget(iface *ifaceLayout) bool {
	switch implementationTarget(iface).kind {
	case kindUnion, kindOption, kindResult:
		return true
	}
	return false
}

// derivedUnionImplementation reports a derived implementation for a union. It
// does what the held member's own does (spec 10.2.6), and calls it: for a
// member value it yields to that one.
func derivedUnionImplementation(iface *ifaceLayout) bool {
	return iface != nil && iface.implementation != nil && iface.implementation.definition != nil && iface.implementation.definition.Derived &&
		implementationTarget(iface).kind == kindUnion
}

func methodReceiverType(value valType, method boundMethod) valType {
	if method.sig != nil && len(method.sig.params) > 0 {
		return method.sig.params[0]
	}
	if method.iface != nil && method.iface.className == errorClass {
		return errorType()
	}
	return value
}

// methodResultType is a method's result as the caller of value's method sees
// it. A result of value's own type keeps the implementations chosen for it:
// with `T: Add T T`, `a + b` is a T again and `a + b + c` adds once more.
func methodResultType(value valType, method boundMethod) valType {
	if method.method.selfRet {
		return methodSelfResult(value, method)
	}
	ret := method.method.ret
	if len(value.dictionaries) == 0 {
		return ret
	}
	if (ret.kind == kindOption || ret.kind == kindResult) && ret.elem != nil {
		elem := mergeTypeEvidence(*ret.elem, value)
		ret.elem = &elem
		return ret
	}
	return mergeTypeEvidence(ret, value)
}

func methodSelfResult(value valType, method boundMethod) valType {
	target := implementationTarget(method.iface)
	if target.kind == kindUnion {
		return target
	}
	if target.same(value) {
		return mergeTypeEvidence(value, target)
	}
	return value
}

// Every branch loads the original payload; returning a union's carrier here
// would lose concrete identity at an existential pattern/cast boundary.
func emitUnionViewProjection(pool *constPool, name string, value valType, identity bool) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: name})
	g := &gen{a: a}
	if identity {
		for _, variant := range unionValueLayout(value).variants {
			if variant.kind == kindInterface && variant.class == errorClass {
				a.aconstNull()
				a.checkcast(errorClass)
				a.astore(1, errorClass)
			}
		}
	}
	for tag, variant := range unionValueLayout(value).variants {
		next := "variant_" + typeKey(variant)
		a.aload(0)
		a.getfield(name, "value", value.descriptor())
		a.getfield(value.class, "tag", "I")
		a.iconst(tag)
		a.ifIcmp(0xa0, next)
		if identity && variant.kind != kindInterface {
			a.ldcString(typeIdentity(variant))
		} else {
			a.aload(0)
			a.getfield(name, "value", value.descriptor())
			g.loadUnionPayload(value, tag)
			if variant.kind == kindInterface && variant.class != errorClass {
				a.checkcast(interfaceViewClass)
				method, desc := "$payload", "()Ljava/lang/Object;"
				if identity {
					method, desc = "$typeIdentity", "()Ljava/lang/String;"
				}
				a.invokeInterface(interfaceViewClass, method, desc)
			} else if identity {
				emitErrorViewIdentity(a)
			} else {
				g.box(variant)
			}
		}
		a.areturn()
		a.label(next)
	}
	emitStateThrow(a, "invalid union tag in interface view")
	method, desc := "$payload", "()Ljava/lang/Object;"
	if identity {
		method, desc = "$typeIdentity", "()Ljava/lang/String;"
	}
	return a.finish(0x0001, method, desc)
}

func emitErrorViewIdentity(a *assembler) {
	a.astore(1, errorClass)
	var errors []*structLayout
	for _, layout := range allStructs {
		if layout.implementsError {
			errors = append(errors, layout)
		}
	}
	sort.Slice(errors, func(i, j int) bool { return errors[i].className < errors[j].className })
	for _, layout := range errors {
		next := "error_type_" + layout.className
		a.aload(1)
		a.instanceof(layout.className)
		a.ifBranch(0x99, next)
		a.ldcString(typeIdentity(layoutSelfType(layout)))
		a.gotoLabel("error_identity_done")
		a.setStack(nil)
		a.label(next)
	}
	a.ldcString(typeIdentity(errorType()))
	a.label("error_identity_done")
}
