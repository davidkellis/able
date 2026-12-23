package graal

import "able/interpreter-go/pkg/ast"

type sharedLocalState struct {
	writes       map[string][]sharedStorageWrite
	declarations map[string]*ast.AssignmentExpression
	parameters   map[string]*ast.FunctionParameter
	annotations  map[string]ast.TypeExpression
	widened      bool
}

func (g *gen) initSharedLocals(fn *ast.FunctionDefinition) {
	g.sharedLocals = nil
	if g.localVersions == nil || fn == nil || fn.Body == nil {
		return
	}
	state := &sharedLocalState{
		writes: map[string][]sharedStorageWrite{}, declarations: map[string]*ast.AssignmentExpression{},
		parameters: map[string]*ast.FunctionParameter{}, annotations: map[string]ast.TypeExpression{},
	}
	g.walkFactSyntax(fn.Body, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.AssignmentExpression:
			if n.Operator == ast.AssignmentDeclare {
				state.notePatternDeclaration(n)
			}
		case *ast.FunctionParameter:
			if id, ok := n.Name.(*ast.Identifier); ok {
				state.parameters[id.Name] = n
			}
		}
		return true
	})
	var collect func(ast.Node)
	collect = func(root ast.Node) {
		g.walkFactSyntax(root, func(node ast.Node) bool {
			if block, ok := node.(*ast.BlockExpression); ok {
				for _, stmt := range block.Body {
					collect(stmt)
					switch stmt.(type) {
					case *ast.ReturnStatement, *ast.RaiseStatement, *ast.RethrowStatement, *ast.BreakStatement, *ast.ContinueStatement:
						return false
					}
				}
				return false
			}
			if write, ok := node.(*ast.AssignmentExpression); ok {
				for _, id := range globalPatternNames(write.Left) {
					if state.declarations[id.Name] != nil && state.declarations[id.Name] != write {
						state.writes[id.Name] = append(state.writes[id.Name], sharedStorageWrite{assignment: write, name: id.Name})
					}
				}
			}

			return true
		})
	}
	collect(fn.Body)
	g.sharedLocals = state
}

// sharedLiteralDeclaration reports a binding declared `name := <untyped numeric literal>`.
func (g *gen) sharedLiteralDeclaration(name string) bool {
	if g.sharedLocals == nil {
		return false
	}
	declaration := g.sharedLocals.declarations[name]
	if declaration == nil {
		return false
	}
	if _, plain := declaration.Left.(*ast.Identifier); !plain {
		return false
	}
	return untypedNumericLiteral(declaration.Right)
}

func storageNumeric(typ valType) bool {
	return typ.kind == kindLong || typ.kind == kindWide || typ.kind == kindFloat || typ.kind == kindDouble
}

// narrowedLiteral reports a versioned literal binding (`k := 1; k += 2_u8`)
// whose first compound assignment gives it a type its default does not widen
// to. That type must hold from the declaration on; a wider one is the type of
// the assignment's own version.
func (g *gen) narrowedLiteral(name string, initial valType) bool {
	plan := &sharedStorageInference{owner: g, types: map[string]valType{}, visiting: map[string]bool{}}
	typ, ok := plan.literalOperandType(name)
	return ok && !g.assignable(initial, typ)
}

func (g *gen) sharedLocalType(name string, initial valType) (valType, error) {
	state := g.sharedLocals
	if state == nil || state.annotations[name] != nil || g.localVersions.eligible[name] && !g.narrowedLiteral(name, initial) || len(state.writes[name]) == 0 {
		return initial, nil
	}
	if initial.kind == kindFieldValue {
		return initial, nil
	}
	switch initial.kind {
	case kindUnit, kindStruct, kindLong, kindWide, kindFloat, kindDouble, kindBool, kindString, kindNil, kindArray, kindRange, kindIter, kindChannel, kindMutex, kindOption, kindResult, kindFuture, kindInterface, kindFunc:
	case kindUnion:
		layout := unionValueLayout(initial)
		if layout == nil || layout.source != "" {
			return initial, nil
		}
	default:
		return initial, nil
	}
	typ, err := g.inferSharedStorage(name, initial)
	if err == nil && !typ.same(initial) {
		state.widened = true
	}
	return typ, err
}
