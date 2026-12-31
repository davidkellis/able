package typechecker

import (
	"slices"

	"able/interpreter-go/pkg/ast"
)

// Spec 6.1.1: the rule for sibling literals holds at every depth. The elements
// of array literals that are siblings, and the keys and the values of map
// literals, are siblings too, as are the elements of an array beside them that
// has a type of its own.

// typedSibling stands for a value with a type of its own.
var typedSibling ast.Expression = ast.NewIdentifier("_")

// OpenLiteral reports an unsuffixed number, a literal-only expression, or an
// array or map literal whose numbers are all such literals: its number types
// are open until something decides them.
func OpenLiteral(expr ast.Expression) bool {
	if untypedNumericExpression(expr) {
		return true
	}
	all := func(items []ast.Expression) bool {
		return len(items) != 0 && !slices.ContainsFunc(items, func(item ast.Expression) bool { return !OpenLiteral(item) })
	}
	switch literal := expr.(type) {
	case *ast.ArrayLiteral:
		return all(literal.Elements)
	case *ast.MapLiteral:
		keys, values, plain := MapLiteralParts(literal)
		return plain && (all(values) || all(keys))
	}
	return false
}

// CastTypesLiteral reports an array or map literal that takes its type from the
// target of a cast: an empty one, or one of such literals and open ones (spec
// 6.3.5). A number is converted instead.
func CastTypesLiteral(expr ast.Expression) bool {
	items := func(items []ast.Expression) bool {
		return !slices.ContainsFunc(items, func(item ast.Expression) bool { return !OpenLiteral(item) && !CastTypesLiteral(item) })
	}
	switch literal := expr.(type) {
	case *ast.ArrayLiteral:
		return items(literal.Elements)
	case *ast.MapLiteral:
		keys, values, plain := MapLiteralParts(literal)
		return plain && (items(values) || items(keys))
	}
	return false
}

func openCollection(expr ast.Expression) bool {
	return OpenLiteral(expr) && !untypedNumericExpression(expr)
}

// MapLiteralParts are the keys and values of a map literal without written type
// arguments. plain reports that it has entries only.
func MapLiteralParts(literal *ast.MapLiteral) (keys, values []ast.Expression, plain bool) {
	plain = len(literal.TypeArguments) == 0
	for _, element := range literal.Elements {
		entry, ok := element.(*ast.MapLiteralEntry)
		if !ok {
			plain = false
			continue
		}
		keys, values = append(keys, entry.Key), append(values, entry.Value)
	}
	return keys, values, plain
}

// adoptCollectionSiblings applies the sibling rule inside the array and map
// literals among exprs. It returns the types of exprs after that.
func (c *Checker) adoptCollectionSiblings(exprs []ast.Expression, types []Type) ([]Type, []Diagnostic) {
	if len(exprs) < 2 || len(exprs) > len(types) {
		return types, nil
	}
	types, diags := c.adoptArraySiblings(exprs, types)
	types, more := c.adoptMapSiblings(exprs, types)
	return types, append(diags, more...)
}

func (c *Checker) adoptArraySiblings(exprs []ast.Expression, types []Type) ([]Type, []Diagnostic) {
	var group literalGroup
	for i, expr := range exprs {
		element, array := literalElementContext(normalizeSpecialType(types[i]))
		if !array {
			continue
		}
		if literal, ok := expr.(*ast.ArrayLiteral); ok && len(literal.Elements) != 0 {
			group.add(i, literal.Elements, element, c.infer)
		} else if !ok {
			group.addType(element)
		}
	}
	adopted, diags, ok := c.adoptGroup(&group)
	if !ok {
		return types, diags
	}
	result := slices.Clone(types)
	for i, element := range adopted {
		typ := ArrayType{Element: element}
		c.infer.set(exprs[i], typ)
		result[i] = typ
	}
	return result, diags
}

func (c *Checker) adoptMapSiblings(exprs []ast.Expression, types []Type) ([]Type, []Diagnostic) {
	var keys, values literalGroup
	for i, expr := range exprs {
		key, value, known := mapLiteralArguments(types[i])
		literal, ok := expr.(*ast.MapLiteral)
		if !known || ok && len(literal.Elements) == 0 {
			continue
		}
		if ok {
			if k, v, plain := MapLiteralParts(literal); plain {
				keys.add(i, k, key, c.infer)
				values.add(i, v, value, c.infer)
				continue
			}
		}
		keys.addType(key)
		values.addType(value)
	}
	newKeys, diags, changedKeys := c.adoptGroup(&keys)
	newValues, more, changedValues := c.adoptGroup(&values)
	diags = append(diags, more...)
	if !changedKeys && !changedValues {
		return types, diags
	}
	result := slices.Clone(types)
	for i, expr := range exprs {
		key, value, known := mapLiteralArguments(types[i])
		k, keyed := newKeys[i]
		v, valued := newValues[i]
		if !known || !keyed && !valued {
			continue
		}
		if keyed {
			key = k
		}
		if valued {
			value = v
		}
		typ := c.hashMapType(key, value)
		c.infer.set(expr, typ)
		result[i] = typ
	}
	return result, diags
}

// literalGroup holds the elements of sibling literals as siblings.
type literalGroup struct {
	exprs  []ast.Expression
	types  []Type
	owners []int // the literal that each belongs to, or -1
	count  int   // the collections they come from
}

// add notes the items of a literal, or the type that they have together where
// not all of them are open.
func (g *literalGroup) add(owner int, items []ast.Expression, part Type, infer InferenceMap) {
	if slices.ContainsFunc(items, func(item ast.Expression) bool { return !OpenLiteral(item) }) {
		g.addType(part)
		return
	}
	for _, item := range items {
		typ, _ := infer.get(item)
		g.exprs, g.types, g.owners = append(g.exprs, item), append(g.types, typ), append(g.owners, owner)
	}
	g.count++
}

func (g *literalGroup) addType(typ Type) {
	g.exprs, g.types, g.owners = append(g.exprs, typedSibling), append(g.types, typ), append(g.owners, -1)
	g.count++
}

// adoptGroup adopts within the group and returns the new element types of the
// literals in which one changed.
func (c *Checker) adoptGroup(group *literalGroup) (map[int]Type, []Diagnostic, bool) {
	if group.count < 2 || !slices.ContainsFunc(group.exprs, OpenLiteral) {
		return nil, nil, false
	}
	types, diags := c.adoptUntypedSiblings(group.exprs, group.types)
	changed, elements := map[int]bool{}, map[int]Type{}
	for i, owner := range group.owners {
		if owner < 0 || types[i] == nil || isUnknownType(types[i]) {
			continue
		}
		if group.types[i] == nil || !sameType(types[i], group.types[i]) {
			changed[owner] = true
		}
		elements[owner] = mergeTypesAllowUnion(elements[owner], typeWithoutLiteralMetadata(types[i]))
	}
	for owner := range elements {
		if !changed[owner] {
			delete(elements, owner)
		}
	}
	return elements, diags, len(elements) != 0
}

// hashMapType is the type `HashMap key value`.
func (c *Checker) hashMapType(key, value Type) Type {
	result := StructInstanceType{StructName: "HashMap", TypeArgs: []Type{key, value}}
	if c.global != nil {
		if declaration, ok := c.global.Lookup("HashMap"); ok {
			if instance, ok := literalStructInstance(declaration, result.TypeArgs); ok {
				return instance
			}
		}
	}
	return result
}
