package graal

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/typechecker"
)

var mapLiteralInterface *ifaceLayout

func canonicalMapTemplate() *structTemplate {
	if kernelHashScope != nil {
		return kernelHashScope.types.structTemplates["HashMap"]
	}
	return nil
}

func mapInterfaceArgs(iface *ifaceLayout) ([]valType, bool) {
	if iface == nil || mapLiteralInterface == nil {
		return nil, false
	}
	if iface.template == mapLiteralInterface && len(iface.args) == 2 {
		return iface.args, true
	}
	if iface.origin != nil {
		return mapInterfaceArgs(iface.origin)
	}
	for _, base := range iface.bases {
		if args, ok := mapInterfaceArgs(base); ok {
			return args, true
		}
	}
	return nil, false
}

func (g *gen) mapValueArgs(typ valType) ([]valType, bool) {
	if template := canonicalMapTemplate(); template != nil && typ.kind == kindStruct {
		if layout := template.specs[typ.class]; layout != nil {
			return nominalArguments(typ, layout), true
		}
	}
	if typ.kind == kindInterface {
		iface, err := interfaceValueLayout(typ, g.structs, g.ifaces)
		if err != nil {
			return nil, false
		}
		return mapInterfaceArgs(iface)
	}
	if err := ensureInterfaceImpls(typ, g.structs); err == nil {
		for _, layout := range implementationLayoutsFor(typ, g.structs) {
			for _, method := range layout.methodImpls {
				if args, ok := mapInterfaceArgs(method.iface); ok {
					return args, true
				}
			}
		}
	}
	return nil, false
}

func (g *gen) mapLiteralType(literal *ast.MapLiteral) (valType, error) {
	if plan := g.mapLiterals[literal]; plan != nil {
		return plan.typ, nil
	}
	template := canonicalMapTemplate()
	if template == nil || len(template.typeParams) != 2 {
		return valType{}, g.fail(literal, "map literals require the canonical HashMap library")
	}
	var key, value valType
	previous, hinted := g.hint, g.hinted
	defer func() { g.hint, g.hinted = previous, hinted }()
	if len(literal.TypeArguments) != 0 {
		if len(literal.TypeArguments) != 2 {
			return valType{}, g.fail(literal, "map literal requires two type arguments")
		}
		var err error
		key, err = resolveTypeEnv(literal.TypeArguments[0], g.structs, g.ifaces, g.subst)
		if err != nil {
			return valType{}, g.fail(literal, "map key type: %v", err)
		}
		value, err = resolveTypeEnv(literal.TypeArguments[1], g.structs, g.ifaces, g.subst)
		if err != nil {
			return valType{}, g.fail(literal, "map value type: %v", err)
		}
	} else if hinted {
		context := previous
		for (context.kind == kindOption || context.kind == kindResult) && context.elem != nil {
			context = *context.elem
		}
		if args, ok := g.mapValueArgs(context); ok {
			key, value = args[0], args[1]
		}
	}
	contextual := key.kind != kindVoid
	var keys, values []valType
	var keyExprs, valueExprs []ast.Expression
	for _, element := range literal.Elements {
		switch entry := element.(type) {
		case *ast.MapLiteralEntry:
			g.hint, g.hinted = key, contextual
			if contextual {
				if err := g.noteExpectedLambda(entry.Key, key); err != nil {
					return valType{}, err
				}
			}
			kt, err := g.inferHandleType(entry.Key)
			if err != nil {
				return valType{}, err
			}
			g.hint, g.hinted = value, contextual
			if contextual {
				if err := g.noteExpectedLambda(entry.Value, value); err != nil {
					return valType{}, err
				}
			}
			vt, err := g.inferHandleType(entry.Value)
			if err != nil {
				return valType{}, err
			}
			keys, values = append(keys, kt), append(values, vt)
			keyExprs, valueExprs = append(keyExprs, entry.Key), append(valueExprs, entry.Value)
		case *ast.MapLiteralSpread:
			g.hinted = false
			typ, err := g.inferType(entry.Expression)
			if err != nil {
				return valType{}, err
			}
			args, ok := g.mapValueArgs(typ)
			if !ok {
				return valType{}, g.fail(entry, "map literal spread requires a map with known key/value types")
			}
			keys, values = append(keys, args[0]), append(values, args[1])
			keyExprs, valueExprs = append(keyExprs, nil), append(valueExprs, nil)
		default:
			return valType{}, g.fail(element, "unsupported map literal clause")
		}
	}
	if !contextual {
		if len(keys) == 0 {
			return valType{}, g.fail(literal, "an empty map literal needs a type annotation")
		}
		var err error
		key, err = g.joinMapComponent(keyExprs, keys)
		if err != nil {
			return valType{}, err
		}
		value, err = g.joinMapComponent(valueExprs, values)
		if err != nil {
			return valType{}, err
		}
	}
	for index := range keys {
		if !g.assignable(keys[index], key) || !g.assignable(values[index], value) {
			return valType{}, g.fail(literal.Elements[index], "map clause does not match its key/value context")
		}
	}
	for _, name := range []string{"Hash", "Eq"} {
		if _, err := selectTypeInterfaceImplementation(key, kernelHashScope.ifaces[name], g.structs); err != nil {
			return valType{}, g.fail(literal, "map literal key must implement %s: %v", name, err)
		}
	}
	layout, err := instantiateStruct(template, []valType{key, value}, g.structs, g.ifaces)
	if err != nil {
		return valType{}, err
	}
	return valType{kind: kindStruct, class: layout.className}, nil
}

// joinMapComponent joins map keys or values; untyped literal entries first
// adopt their typed siblings' type (spec 6.1.1).
func (g *gen) joinMapComponent(exprs []ast.Expression, types []valType) (valType, error) {
	if shared, ok := siblingLiteralType(exprs, types); ok {
		for idx, expr := range exprs {
			if expr != nil && typechecker.UntypedNumericExpression(expr) {
				types[idx] = shared
			}
		}
		return shared, nil
	}
	return g.joinFlowTypes(types)
}
