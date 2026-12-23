package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

const generatorRuntimeClass = "able/prog/GeneratorRuntime"

type generatorFamily struct {
	typ        valType
	step       valType
	end        valType
	bodyType   valType
	resumeType valType
	methods    map[string]*fnSig
	protocol   map[string]bool
}

var generatorFamilies map[string]*generatorFamily
var iteratorCloseBridges map[string]*fnSig

func generatorType(elem valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) (valType, error) {
	if generatorFamilies == nil {
		generatorFamilies = map[string]*generatorFamily{}
	}
	end := valType{kind: kindStruct, class: iterEndClass}
	if template := ifaces["Iterator"]; template != nil {
		declarations, interfaces, leave := enterInterfaceTypes(template, structs, ifaces)
		var err error
		end, err = resolveTypeEnv(ast.Ty("IteratorEnd"), declarations, interfaces, nil)
		leave()
		if err != nil {
			return valType{}, err
		}
	} else if layout := structs["IteratorEnd"]; layout != nil {
		end.class = layout.className
	}
	class := "able/prog/Generator_" + inlineUnionMemberKey(elem) + "_" + variantKey(end)
	if family := generatorFamilies[class]; family != nil {
		return family.typ, nil
	}
	copy := elem
	typ := valType{kind: kindIter, class: class, elem: &copy}
	family := &generatorFamily{typ: typ, end: end, methods: map[string]*fnSig{}, protocol: map[string]bool{}}
	generatorFamilies[class] = family
	element, ok := typeExprOf(elem)
	if !ok {
		delete(generatorFamilies, class)
		return valType{}, fmt.Errorf("generator element type is not lowered yet")
	}
	endExpr, _ := resolvedTypeExpression(end)
	step, err := resolveInlineUnion(ast.NewUnionTypeExpression([]ast.TypeExpression{element, endExpr}), structs, ifaces, nil)
	if err != nil {
		delete(generatorFamilies, class)
		return valType{}, err
	}
	family.step = step
	family.bodyType = funcType([]valType{typ}, valType{kind: kindVoid})
	family.resumeType = funcType([]valType{typ}, boolType())
	// One family serves every specialization that yields this element type,
	// whatever implementations each chose for it.
	input := eraseTypeEvidence(elem)
	for name, shape := range map[string]funcShape{
		"next": {ret: step}, "close": {}, "stop": {}, "yield": {params: []valType{input}}, "$put": {params: []valType{input}},
	} {
		params := append([]valType{typ}, shape.params...)
		family.methods[name] = &fnSig{name: name, jvm: fmt.Sprintf("$generator_%s_%s", variantKey(typ), name), params: params, ret: shape.ret, desc: methodDesc(params, shape.ret)}
	}
	return typ, nil
}

func generatorFamilyFor(typ valType) *generatorFamily {
	if typ.kind != kindIter {
		return nil
	}
	return generatorFamilies[typ.class]
}

func iteratorElement(typ valType) (valType, bool) {
	if typ.kind == kindIter && typ.elem != nil {
		return *typ.elem, true
	}
	if typ.kind == kindInterface {
		if iface := iteratorInterfaceLayout(typ); iface != nil {
			return iface.args[0], true
		}
	}
	return valType{}, false
}

func iteratorInterfaceLayout(value valType) *ifaceLayout {
	iface, err := interfaceValueLayout(value, allStructs, nil)
	if err != nil {
		return nil
	}
	return iteratorBaseLayout(iface, map[*ifaceLayout]bool{})
}

func iteratorBaseLayout(iface *ifaceLayout, seen map[*ifaceLayout]bool) *ifaceLayout {
	if iface == nil || seen[iface] {
		return nil
	}
	seen[iface] = true
	if iface.name == "Iterator" && len(iface.args) == 1 {
		return iface
	}
	for _, base := range append(append([]*ifaceLayout(nil), iface.bases...), iface.concreteBaseLayouts...) {
		if found := iteratorBaseLayout(base, seen); found != nil {
			return found
		}
	}
	return nil
}

func (g *gen) generatorCandidate(value valType, name string, args []ast.Expression, explicit []ast.TypeExpression) (*callableCandidate, bool, error) {
	sig := g.generatorSignature(value, name)
	if sig == nil {
		return nil, false, nil
	}
	if len(explicit) != 0 || !g.callableArgumentsMatch(sig.params[1:], args) {
		return nil, true, g.generatorArgumentError(sig, name, args)
	}
	return &callableCandidate{sig: sig, params: sig.params, ret: sig.ret, arguments: args}, true, nil
}

func (g *gen) generatorArgumentError(sig *fnSig, name string, args []ast.Expression) error {
	if name == "$put" { // The direct plan's name for yield.
		name = "yield"
	}
	if len(args) != len(sig.params)-1 {
		return g.fail(nil, "generator %s expects %d arguments, got %d", name, len(sig.params)-1, len(args))
	}
	if len(args) == 0 {
		return g.fail(nil, "generator %s takes no type arguments", name)
	}
	got := "another type"
	if typ, err := g.inferHandleType(args[0]); err == nil {
		got = typ.String()
	}
	return g.fail(args[0], "generator yields %s, got %s", sig.params[1].String(), got)
}

func (g *gen) generatorPartial(mem *ast.MemberAccessExpression, value valType, args []ast.Expression, explicit []ast.TypeExpression, access bool) (*partialPlan, bool, error) {
	id, ok := mem.Member.(*ast.Identifier)
	if !ok {
		return nil, false, nil
	}
	sig := g.generatorSignature(value, id.Name)
	if sig == nil {
		return nil, false, nil
	}
	if len(explicit) != 0 || len(args) > len(sig.params)-1 {
		return nil, true, g.fail(mem, "generator %s arguments do not match", id.Name)
	}
	if !access && len(args) == len(sig.params)-1 {
		return nil, true, nil
	}
	if !g.callableArgumentsMatch(sig.params[1:len(args)+1], args) {
		return nil, true, g.fail(mem, "generator %s partial arguments do not match", id.Name)
	}
	plan := &partialPlan{sig: sig, params: sig.params[len(args)+1:], ret: sig.ret,
		captures: []partialCapture{{expr: mem.Object, typ: value}}}
	plan.captureArguments(sig.params[1:], args)
	return plan.finish(), true, nil
}

func (g *gen) generatorSignature(value valType, name string) *fnSig {
	if family := generatorFamilyFor(value); family != nil {
		return family.methods[name]
	}
	if name != "close" || value.kind != kindInterface {
		return nil
	}
	methods, err := methodsNamed(value, name, g.structs, g.ifaces)
	if _, iterator := iteratorElement(value); !iterator || err != nil || len(methods) != 0 {
		return nil
	}
	if iteratorCloseBridges == nil {
		iteratorCloseBridges = map[string]*fnSig{}
	}
	if sig := iteratorCloseBridges[value.class]; sig != nil {
		return sig
	}
	sig := &fnSig{name: "close", jvm: "$iterator_close_" + variantKey(value), params: []valType{value}, ret: valType{kind: kindVoid}}
	sig.desc = methodDesc(sig.params, sig.ret)
	iteratorCloseBridges[value.class] = sig
	return sig
}
