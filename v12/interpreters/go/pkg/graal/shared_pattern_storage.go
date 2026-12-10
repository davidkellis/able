package graal

import "able/interpreter-go/pkg/ast"

type sharedStorageWrite struct {
	assignment *ast.AssignmentExpression
	name       string
}

func (s *sharedLocalState) notePatternDeclaration(expr *ast.AssignmentExpression) {
	for _, id := range globalPatternNames(expr.Left) {
		if s.declarations[id.Name] == nil {
			s.declarations[id.Name] = expr
		}
	}
	ast.Walk(expr.Left, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.TypedPattern:
			if id, ok := n.Pattern.(*ast.Identifier); ok && s.declarations[id.Name] == expr {
				s.annotations[id.Name] = n.TypeAnnotation
			}
		case *ast.StructPatternField:
			if n.Binding != nil && n.TypeAnnotation != nil && s.declarations[n.Binding.Name] == expr {
				s.annotations[n.Binding.Name] = n.TypeAnnotation
			}
		}
		return true
	})
}

// Reuse the normal pattern scanner in a separate frame. The staged subject is
// type metadata only; target names must not inherit the owner's storage types.
func (p *sharedStorageInference) writeType(write sharedStorageWrite) (valType, error) {
	decl := write.assignment
	if _, plain := decl.Left.(*ast.Identifier); plain {
		typ, err := p.expression(decl.Right)
		if err != nil && p.owner.sharedLocals != nil {
			if scoped, ok := p.scopedWriteType(write); ok {
				return scoped, nil
			}
		}
		return typ, err
	}
	probe, err := p.frame(decl.Right)
	if err != nil {
		return valType{}, err
	}
	typ, err := probe.inferHandleType(decl.Right)
	if err != nil {
		return valType{}, err
	}
	for _, id := range globalPatternNames(decl.Left) {
		delete(probe.bindings, id.Name)
		delete(probe.overlay, id.Name)
	}
	subject := ast.ID("$shared_pattern_subject")
	probe.bindings[subject.Name] = binding{slot: -1, typ: typ}
	project := ast.NewAssignmentExpression(ast.AssignmentDeclare, decl.Left, subject)
	ast.SetSpan(project, decl.Span())
	if err := probe.scanStmt(project); err != nil {
		return valType{}, err
	}
	bound, found := probe.lookupBinding(write.name)
	if !found {
		return valType{}, probe.fail(decl, "cannot infer pattern binding %s", write.name)
	}
	return bound.typ, nil
}

// Shared storage retains semantic leaves. Otherwise an optional/result wrapper
// nested in an inferred union can hide a nil/Error alternative from patterns.
func sharedStorageAlternatives(types []valType) []valType {
	var values []valType
	var add func(valType)
	add = func(typ valType) {
		switch typ.kind {
		case kindUnion:
			if layout := unionValueLayout(typ); layout != nil && layout.source == "" {
				for _, variant := range layout.variants {
					add(variant)
				}
			} else {
				values = append(values, typ)
			}
		case kindOption:
			values = append(values, nilType())
			add(*typ.elem)
		case kindResult:
			values = append(values, errorType())
			add(*typ.elem)
		default:
			values = append(values, typ)
		}
	}
	for _, typ := range types {
		add(typ)
	}
	return values
}
