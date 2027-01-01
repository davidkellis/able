package graal

import (
	"sort"

	"able/interpreter-go/pkg/ast"
)

type pendingPatternBinding struct {
	declaration *ast.AssignmentExpression
	at          ast.Node
}

type patternAssignmentState struct {
	impossible  map[ast.Pattern]bool
	irrefutable map[*ast.AssignmentExpression]bool
	fresh       map[*ast.AssignmentExpression][]binding
	pending     map[string]*pendingPatternBinding
}

func (g *gen) patternAssignmentState() *patternAssignmentState {
	if g.patternAssignments == nil {
		g.patternAssignments = &patternAssignmentState{
			impossible:  map[ast.Pattern]bool{},
			irrefutable: map[*ast.AssignmentExpression]bool{},
			fresh:       map[*ast.AssignmentExpression][]binding{},
			pending:     map[string]*pendingPatternBinding{},
		}
	}
	return g.patternAssignments
}

// Dynamic source can reach a statically known mismatch at runtime.
// Irrefutability keeps proven assignments in direct local storage.
func (g *gen) assignmentPatternFacts(pat ast.Pattern, typ valType) (impossible, refutable bool, err error) {
	switch p := pat.(type) {
	case *ast.Identifier, *ast.WildcardPattern:
		return false, false, nil
	case *ast.LiteralPattern:
		return false, true, nil
	case *ast.TypedPattern:
		if plan := g.typedWholes[p]; plan != nil {
			return g.typedWholeFacts(p, plan, typ)
		}
		view, err := g.acceptTyped(p, typ)
		if err != nil || view.kind == typedFail {
			return view.kind == typedFail, true, err
		}
		if view.kind == typedConvert {
			return false, !view.always, nil
		}
		if view.kind == typedNarrow {
			typ = view.typ
		}
		impossible, refutable, err = g.assignmentPatternFacts(view.inner, typ)
		return impossible, refutable || view.kind == typedNarrow, err
	case *ast.ArrayPattern:
		if g.matchedByClause(p, typ) {
			return false, true, nil
		}
		if plan, err := g.planArrayMembers(p, typ); plan != nil || err != nil {
			if err != nil {
				return false, false, err
			}
			return g.arrayMemberFacts(p, plan)
		}
		if member, applicable, found, err := g.patternUnionMember(p, typ); applicable || err != nil {
			return g.narrowedPatternFacts(p, member, found, err)
		}
		if typ.kind != kindArray || typ.elem == nil {
			if g.inDynamicRealm() && typ.kind != kindFieldValue && typ.kind != kindUnion && typ.kind != kindOption && typ.kind != kindResult && typ.kind != kindInterface {
				return true, true, nil
			}
			return false, false, g.fail(p, "array pattern subject representation is not lowered yet")
		}
		for _, child := range p.Elements {
			bad, _, err := g.assignmentPatternFacts(child, *typ.elem)
			if bad || err != nil {
				return bad, true, err
			}
		}
		return false, len(p.Elements) != 0 || p.RestPattern == nil, nil
	case *ast.StructPattern:
		if g.matchedByClause(p, typ) {
			return false, true, nil
		}
		if plan, err := g.planUnionFields(p, typ); plan != nil || err != nil {
			if err != nil {
				return false, false, err
			}
			return g.unionFieldFacts(plan)
		}
		if member, applicable, found, err := g.patternUnionMember(p, typ); applicable || err != nil {
			return g.narrowedPatternFacts(p, member, found, err)
		}
		if typ.kind != kindStruct {
			if g.inDynamicRealm() && typ.kind != kindFieldValue && typ.kind != kindUnion && typ.kind != kindOption && typ.kind != kindResult && typ.kind != kindInterface {
				return true, true, nil
			}
			return false, false, g.fail(p, "struct pattern subject representation is not lowered yet")
		}
		layout := g.layoutByClass(typ.class)
		if layout == nil {
			return false, false, g.fail(p, "struct pattern does not match the subject")
		}
		layout, err = g.valueStructLayout(typ, layout)
		if err != nil {
			return false, false, err
		}
		if p.StructType != nil && p.StructType.Name != "" && !g.patternNominalMatches(p.StructType.Name, layout) {
			return true, true, nil
		}
		if !structPatternShapeFits(p, layout) {
			return true, true, nil
		}
		fields, err := g.structPatternFields(p, layout)
		if err != nil {
			return false, false, err
		}
		for _, field := range fields {
			for _, local := range []ast.Pattern{field.whole, field.pattern} {
				if local == nil {
					continue
				}
				bad, maybe, err := g.assignmentPatternFacts(local, field.decl.typ)
				if bad || err != nil {
					return bad, true, err
				}
				refutable = refutable || maybe
			}
		}
		return false, refutable, nil
	default:
		return false, false, g.fail(pat, "this pattern is not lowered yet")
	}
}

// arrayLiteralAccepts reports an array pattern that matches this literal: its
// element count is known (spec 5.2.5), and every element pattern irrefutable.
func (g *gen) arrayLiteralAccepts(pattern ast.Pattern, value ast.Expression, typ valType) (bool, error) {
	array, ok := pattern.(*ast.ArrayPattern)
	literal, known := value.(*ast.ArrayLiteral)
	if !ok || !known || typ.kind != kindArray || typ.elem == nil {
		return false, nil
	}
	if len(literal.Elements) < len(array.Elements) || array.RestPattern == nil && len(literal.Elements) != len(array.Elements) {
		return false, nil
	}
	for i, element := range array.Elements {
		if nested, err := g.arrayLiteralAccepts(element, literal.Elements[i], *typ.elem); nested || err != nil {
			if err != nil {
				return false, err
			}
			continue
		}
		impossible, refutable, err := g.assignmentPatternFacts(element, *typ.elem)
		if impossible || refutable || err != nil {
			return false, err
		}
	}
	return true, nil
}

func assignmentPatternField(layout *structLayout, field *ast.StructPatternField, index int, positional bool) (structField, bool) {
	if layout == nil {
		return structField{}, false
	}
	if positional {
		if index < len(layout.fields) {
			return layout.fields[index], true
		}
		return structField{}, false
	}
	if field != nil && field.FieldName != nil {
		for _, decl := range layout.fields {
			if decl.name == field.FieldName.Name {
				return decl, true
			}
		}
	}
	return structField{}, false
}

// Even an impossible pattern owns its lexical names. Resolve their types from
// the requested nominal shape or annotations, not from a differently named
// subject. An excess unannotated field has no type; defer it until a write
// supplies one, rather than inventing a primitive carrier.
func (g *gen) declareFailedPattern(expr *ast.AssignmentExpression, pat ast.Pattern, hint *valType, seen map[string]bool) (int, error) {
	switch p := pat.(type) {
	case *ast.WildcardPattern, *ast.LiteralPattern:
		return 0, nil
	case *ast.Identifier:
		if p.Name == "" || p.Name == "_" {
			return 0, nil
		}
		if hint != nil {
			// A failed assignment cannot change the existing binding's type.
			if _, exists := g.lookupBinding(p.Name); exists {
				hint = nil
			} else {
				return g.declareName(p.Name, *hint, p, seen)
			}
		}
		if seen[p.Name] {
			return 0, g.fail(p, "name %s is bound twice in one pattern", sourceVariableName(p.Name))
		}
		seen[p.Name] = true
		if _, exists := g.lookupBinding(p.Name); exists || g.pendingPatternBinding(p.Name) != nil {
			return 0, nil
		}
		g.patternAssignmentState().pending[p.Name] = &pendingPatternBinding{declaration: expr, at: p}
		return 1, nil
	case *ast.TypedPattern:
		typ, err := g.testedType(p.TypeAnnotation)
		if err != nil {
			return 0, g.fail(p, "%v", err)
		}
		typ = valueType(typ)
		return g.declareFailedPattern(expr, p.Pattern, &typ, seen)
	case *ast.ArrayPattern:
		var element *valType
		if hint != nil && hint.kind == kindArray {
			element = hint.elem
		} else {
			hint = nil
		}
		total := 0
		for _, child := range p.Elements {
			added, err := g.declareFailedPattern(expr, child, element, seen)
			if err != nil {
				return 0, err
			}
			total += added
		}
		if p.RestPattern != nil {
			switch p.RestPattern.(type) {
			case *ast.Identifier, *ast.WildcardPattern:
				added, err := g.declareFailedPattern(expr, p.RestPattern, hint, seen)
				return total + added, err
			default:
				return 0, g.fail(p.RestPattern, "unsupported rest pattern type")
			}
		}
		return total, nil
	case *ast.StructPattern:
		var layout *structLayout
		if hint != nil && hint.kind == kindStruct {
			layout = g.layoutByClass(hint.class)
			var err error
			layout, err = g.valueStructLayout(*hint, layout)
			if err != nil {
				return 0, err
			}
		}
		if p.StructType != nil && p.StructType.Name != "" && !g.patternNominalMatches(p.StructType.Name, layout) {
			layout = g.namedStruct(p.StructType.Name)
		}
		positional := p.IsPositional
		if layout != nil {
			positional = layout.positional
		}
		total := 0
		fields := map[string]bool{}
		for i, field := range p.Fields {
			local, ok := structFieldLocal(field)
			if !ok {
				return 0, g.fail(p, "struct pattern field is missing a name")
			}
			if !positional {
				if field.FieldName == nil || field.FieldName.Name == "" {
					return 0, g.fail(field, "struct pattern field is missing a name")
				}
				if fields[field.FieldName.Name] {
					return 0, g.fail(field, "field %s is matched twice", field.FieldName.Name)
				}
				fields[field.FieldName.Name] = true
			}
			var typ *valType
			if decl, found := assignmentPatternField(layout, field, i, positional); found {
				typ = &decl.typ
			}
			if whole := g.fieldWhole(field); whole != nil {
				added, err := g.declareFailedPattern(expr, whole, typ, seen)
				if err != nil {
					return 0, err
				}
				total += added
			}
			added, err := g.declareFailedPattern(expr, local, typ, seen)
			if err != nil {
				return 0, err
			}
			total += added
		}
		return total, nil
	default:
		return 0, g.fail(pat, "this pattern is not lowered yet")
	}
}

// notePatternBindings records the names a pattern introduces. Those of a
// refutable pattern are undefined until it matches.
func (g *gen) notePatternBindings(expr *ast.AssignmentExpression, start int, refutable bool) {
	var fresh []binding
	for name, bound := range g.bindings {
		if bound.slot < start {
			continue
		}
		if refutable {
			g.undefinedSlots[bound.slot] = name
		}
		fresh = append(fresh, bound)
	}
	sort.Slice(fresh, func(i, j int) bool { return fresh[i].slot < fresh[j].slot })
	state := g.patternAssignmentState()
	state.fresh[expr] = append(state.fresh[expr], fresh...)
}

func (g *gen) initializePatternBindings(expr *ast.AssignmentExpression) {
	if g.patternAssignments == nil {
		return
	}
	for _, bound := range g.patternAssignments.fresh[expr] {
		if g.patternAssignments.irrefutable[expr] {
			// Each entry declares anew; closures keep the previous cell.
			g.renewLocalCell(bound)
			continue
		}
		g.freshHandlerCell(bound)
		cell, _ := g.cellSlot(bound.slot)
		g.a.aload(cell)
		g.a.ldcString("Undefined variable '" + sourceVariableName(g.undefinedSlots[bound.slot]) + "'")
		g.a.putfield(cellClass(bound.typ), "undefined", "Ljava/lang/String;")
	}
}

func (g *gen) pendingPatternBinding(name string) *pendingPatternBinding {
	if g.patternAssignments == nil {
		return nil
	}
	return g.patternAssignments.pending[name]
}

func (g *gen) resolvePendingPatternBinding(name string, typ valType, op ast.AssignmentOperator) error {
	pending := g.pendingPatternBinding(name)
	if pending == nil {
		return nil
	}
	if op == ast.AssignmentDeclare {
		return g.fail(pending.at, "%s is already declared", sourceVariableName(name))
	}
	bound := g.allocSlot(typ)
	g.bindings[name] = bound
	g.undefinedSlots[bound.slot] = name
	g.patternAssignments.fresh[pending.declaration] = append(g.patternAssignments.fresh[pending.declaration], bound)
	delete(g.patternAssignments.pending, name)
	return nil
}

func (g *gen) scanPendingPatternWrite(expr *ast.AssignmentExpression) (bool, error) {
	id, ok := expr.Left.(*ast.Identifier)
	if !ok || g.pendingPatternBinding(id.Name) == nil || expr.Operator != ast.AssignmentAssign {
		return false, nil
	}
	if err := g.scanExpr(expr.Right); err != nil {
		return true, err
	}
	typ, err := g.inferType(expr.Right)
	if err == nil {
		err = g.resolvePendingPatternBinding(id.Name, typ, expr.Operator)
	}
	return true, err
}
