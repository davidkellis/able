package graal

import (
	"slices"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/typechecker"
)

// The sibling rule of spec 6.1.1 holds inside array and map literals as well:
// in `[[1], [n]]` with `n: i64` the 1 is an i64. The checker's counterpart is
// adoptCollectionSiblings; code loaded at run time has only this one.

// typedSibling stands for a value with a type of its own.
var typedSibling ast.Expression = ast.NewIdentifier("_")

// adoptCollectionSiblings updates the types of the array and map literals among
// siblings, which it notes in comparedLiterals. Nothing is expected here.
// overlays are the pattern variables of each, or nil.
func (g *gen) adoptCollectionSiblings(siblings []ast.Expression, types []valType, overlays []map[string]binding) {
	if len(siblings) < 2 || !slices.ContainsFunc(siblings, openCollection) {
		return
	}
	var elements, keys, values literalGroup
	give := func(i int, typ valType) {
		if overlays != nil {
			defer func(saved map[string]binding) { g.overlay = saved }(g.overlay)
			g.overlay = overlays[i]
		}
		g.typeOpenLiteral(siblings[i], &types[i], typ)
	}
	for i, expr := range siblings {
		if expr == nil {
			continue
		}
		typ := valueType(types[i])
		if typ.kind == kindArray && typ.elem != nil {
			var items []ast.Expression
			if literal, ok := expr.(*ast.ArrayLiteral); ok {
				items = literal.Elements
			}
			elements.add(g, i, items, *typ.elem)
		} else if args, ok := g.mapValueArgs(typ); ok && len(args) == 2 {
			var keyItems, valueItems []ast.Expression
			if literal, ok := expr.(*ast.MapLiteral); ok {
				if k, v, plain := typechecker.MapLiteralParts(literal); plain {
					keyItems, valueItems = k, v
				}
			}
			keys.add(g, i, keyItems, args[0])
			values.add(g, i, valueItems, args[1])
		}
	}
	for i, elem := range elements.adopt(g) {
		give(i, arrayType(elem))
	}
	newKeys, newValues := keys.adopt(g), values.adopt(g)
	for i := range siblings {
		key, keyed := newKeys[i]
		value, valued := newValues[i]
		if !keyed && !valued {
			continue
		}
		args, _ := g.mapValueArgs(valueType(types[i]))
		if !keyed {
			key = args[0]
		}
		if !valued {
			value = args[1]
		}
		if layout, err := instantiateStruct(canonicalMapTemplate(), []valType{key, value}, g.structs, g.ifaces); err == nil {
			give(i, valType{kind: kindStruct, class: layout.className})
		}
	}
}

func openCollection(expr ast.Expression) bool {
	return typechecker.OpenLiteral(expr) && !typechecker.UntypedNumericExpression(expr)
}

// typeOpenLiteral gives a literal its type. A map literal that the scan has
// planned with another type is planned again.
func (g *gen) typeOpenLiteral(literal ast.Expression, current *valType, typ valType) {
	if g.comparedLiterals == nil {
		g.comparedLiterals = map[ast.Expression]valType{}
	}
	previous, noted := g.comparedLiterals[literal]
	g.comparedLiterals[literal] = typ
	g.typeChanges++
	if literal, ok := literal.(*ast.MapLiteral); ok && g.mapLiterals[literal] != nil {
		plan := g.mapLiterals[literal]
		delete(g.mapLiterals, literal)
		if g.scanMapLiteral(literal) != nil {
			g.mapLiterals[literal] = plan
			if delete(g.comparedLiterals, literal); noted {
				g.comparedLiterals[literal] = previous
			}
			g.typeChanges++
			return
		}
	}
	*current = typ
}

// literalGroup holds the elements of sibling literals as siblings.
type literalGroup struct {
	exprs  []ast.Expression
	types  []valType
	owners []int // the literal that each belongs to, or -1
	parts  []valType
}

// add notes the items of a literal, or the type that they have together where
// there is no literal or not all of them are open.
func (group *literalGroup) add(g *gen, owner int, items []ast.Expression, part valType) {
	group.parts = append(group.parts, part)
	var types []valType
	if len(items) != 0 && !slices.ContainsFunc(items, func(item ast.Expression) bool { return !typechecker.OpenLiteral(item) }) {
		for _, item := range items {
			typ, err := g.inferType(item)
			if err != nil {
				types = nil
				break
			}
			types = append(types, typ)
		}
	}
	if types == nil {
		group.exprs, group.types, group.owners = append(group.exprs, typedSibling), append(group.types, part), append(group.owners, -1)
		return
	}
	for i, item := range items {
		group.exprs, group.types, group.owners = append(group.exprs, item), append(group.types, types[i]), append(group.owners, owner)
	}
}

// adopt adopts within the group and returns the new parts of the literals.
func (group *literalGroup) adopt(g *gen) map[int]valType {
	if len(group.parts) < 2 || !slices.ContainsFunc(group.parts, func(part valType) bool { return !part.same(group.parts[0]) }) {
		return nil
	}
	before := slices.Clone(group.types)
	g.adoptLiteralSiblings(group.exprs, group.types)
	changed, items := map[int]bool{}, map[int][]valType{}
	for i, owner := range group.owners {
		if owner >= 0 {
			changed[owner] = changed[owner] || !group.types[i].same(before[i])
			items[owner] = append(items[owner], group.types[i])
		}
	}
	parts := map[int]valType{}
	for owner := range changed {
		if joined, err := g.joinFlowTypes(items[owner]); changed[owner] && err == nil {
			parts[owner] = joined
		}
	}
	return parts
}
