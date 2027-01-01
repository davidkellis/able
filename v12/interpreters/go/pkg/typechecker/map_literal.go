package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

func mapLiteralArguments(typ Type) (Type, Type, bool) {
	if mapped, ok := typ.(MapType); ok {
		return mapped.Key, mapped.Value, true
	}
	if name, ok := structName(typ); ok && name == "HashMap" {
		return typeArgumentOrUnknown(typ, 0), typeArgumentOrUnknown(typ, 1), true
	}
	if applied, ok := typ.(AppliedType); ok && len(applied.Arguments) == 2 {
		if iface, ok := applied.Base.(InterfaceType); ok && iface.InterfaceName == "Map" {
			return applied.Arguments[0], applied.Arguments[1], true
		}
	}
	// The one map type among a union's members.
	var found Type
	for _, member := range expectedMembers(typ) {
		if _, _, ok := mapLiteralArguments(member); ok {
			if found != nil {
				return nil, nil, false
			}
			found = member
		}
	}
	if found == nil {
		return nil, nil, false
	}
	return mapLiteralArguments(found)
}

func (c *Checker) checkMapLiteral(env *Environment, literal *ast.MapLiteral, expected Type) ([]Diagnostic, Type) {
	var diags []Diagnostic
	var key, value Type = UnknownType{}, UnknownType{}
	contextual := false
	if len(literal.TypeArguments) != 0 {
		if len(literal.TypeArguments) != 2 {
			diags = append(diags, Diagnostic{Message: "typechecker: map literal requires two type arguments", Node: literal})
		} else {
			key = c.resolveTypeReference(literal.TypeArguments[0])
			value = c.resolveTypeReference(literal.TypeArguments[1])
			contextual = true
		}
	} else if k, v, ok := mapLiteralArguments(expected); ok {
		key, value, contextual = k, v, true
	}
	// A context with open arguments (`m := #{}`, then `m = #{ "a": 1 }`) leaves
	// them to the entries.
	openKey, openValue := !contextual || c.typeUndetermined(key), !contextual || c.typeUndetermined(value)
	checkComponent := func(expr ast.Expression, want Type, label string) Type {
		var actual Type
		var issues []Diagnostic
		if contextual && !c.typeUndetermined(want) {
			issues, actual = c.checkExpressionWithExpectedType(env, expr, want)
		} else {
			issues, actual = c.checkExpression(env, expr)
		}
		diags = append(diags, issues...)
		if contextual && !c.typeUndetermined(want) && !c.typeAssignableInExpectedContext(actual, want) {
			message := fmt.Sprintf("map %s expects %s, got %s%s", label, typeName(want), typeName(actual), c.ambiguityNote(actual, want))
			if literal, ok := literalMismatchMessage(actual, want); ok {
				message = literal
			}
			diags = append(diags, Diagnostic{Message: "typechecker: " + message, Node: expr})
		}
		return actual
	}
	var keyExprs, valueExprs []ast.Expression
	var keyTypes, valueTypes []Type
	var elementNodes []ast.Node
	for _, element := range literal.Elements {
		var k, v Type
		var keyExpr, valueExpr ast.Expression
		switch entry := element.(type) {
		case *ast.MapLiteralEntry:
			k = checkComponent(entry.Key, key, "key")
			v = checkComponent(entry.Value, value, "value")
			keyExpr, valueExpr = entry.Key, entry.Value
		case *ast.MapLiteralSpread:
			issues, typ := c.checkExpression(env, entry.Expression)
			diags = append(diags, issues...)
			var ok bool
			k, v, ok = mapLiteralArguments(typ)
			if !ok {
				if !isUnknownType(typ) {
					diags = append(diags, Diagnostic{Message: fmt.Sprintf("typechecker: map spread expects Map/HashMap, got %s", typeName(typ)), Node: entry.Expression})
				}
				continue
			}
			if contextual && (!typeAssignable(k, key) || !typeAssignable(v, value)) {
				diags = append(diags, Diagnostic{Message: "typechecker: map spread does not match its key/value context", Node: entry.Expression})
			}
			keyExpr, valueExpr = typedSibling, typedSibling
		default:
			diags = append(diags, Diagnostic{Message: fmt.Sprintf("typechecker: unsupported map literal element %T", element), Node: literal})
			continue
		}
		keyExprs, keyTypes = append(keyExprs, keyExpr), append(keyTypes, k)
		valueExprs, valueTypes = append(valueExprs, valueExpr), append(valueTypes, v)
		elementNodes = append(elementNodes, element)
	}
	if openKey {
		key = UnknownType{}
		// Untyped literal keys/values adopt their typed siblings' type first
		// (spec 6.1.1), then the components merge.
		var issues []Diagnostic
		keyTypes, issues = c.adoptUntypedSiblings(keyExprs, keyTypes)
		diags = append(diags, issues...)
		for idx, typ := range keyTypes {
			key, issues = mergeMapComponentType(key, typ, "map key", elementNodes[idx])
			diags = append(diags, issues...)
		}
	}
	if openValue {
		value = UnknownType{}
		var issues []Diagnostic
		diags = append(diags, c.adoptFunctionSiblings(env, valueExprs, valueTypes)...)
		valueTypes, issues = c.adoptUntypedSiblings(valueExprs, valueTypes)
		diags = append(diags, issues...)
		valueTypes = c.adoptEmptyLiteralSiblings(valueExprs, valueTypes)
		order := make([]int, 0, len(elementNodes))
		for _, open := range []bool{false, true} { // the types of open values say least
			for idx, typ := range valueTypes {
				if c.typeUndetermined(typ) == open {
					order = append(order, idx)
				}
			}
		}
		for _, idx := range order {
			value, issues = mergeMapComponentType(value, valueTypes[idx], "map value", elementNodes[idx])
			diags = append(diags, issues...)
		}
	}
	result := c.hashMapType(key, value)
	if !isUnknownType(key) && !isTypeParameter(key) && !implementationTargetUsesTypeParams(key) {
		for _, name := range []string{"Hash", "Eq"} {
			iface := InterfaceType{InterfaceName: name}
			if c.preludeEnv != nil {
				if declared, ok := c.preludeEnv.Lookup(name); ok {
					if resolved, _, ok := resolveInterfaceDecl(declared, nil); ok {
						iface = resolved
					}
				}
			}
			if ok, _ := c.typeImplementsInterface(key, iface, nil); !ok {
				diags = append(diags, Diagnostic{Message: fmt.Sprintf("typechecker: map literal key must implement %s%s", name, c.hiddenNote(key, nil, name)), Node: literal})
			}
		}
	}
	c.infer.set(literal, result)
	if len(literal.Elements) == 0 {
		c.noteOpenValue(literal, result)
	}
	return diags, result
}
