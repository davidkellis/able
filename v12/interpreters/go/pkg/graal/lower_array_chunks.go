package graal

import (
	"fmt"
	"math/big"

	"able/interpreter-go/pkg/ast"
)

// When a method grew past the JVM's 64 KiB code limit, its array literals
// past these weights (node counts) fill their elements from helper methods.
const (
	chunkedArrayWeight = 500
	arrayChunkWeight   = 1000
)

var arrayChunkSerial int

// emitChunkedArrayLiteral fills the new array on the stack from helper
// methods when the literal is large and its elements read no locals.
func (g *gen) emitChunkedArrayLiteral(expr *ast.ArrayLiteral, array valType) (bool, error) {
	if g.fn == nil || !g.fn.chunkLiterals {
		return false, nil
	}
	weight := 0
	for _, element := range expr.Elements {
		weight += splitWeight(element)
	}
	if weight <= chunkedArrayWeight || !g.closedElements(expr.Elements) {
		return false, nil
	}
	name := "__able_table"
	start, used := 0, 0
	for i := 0; i <= len(expr.Elements); i++ {
		if i < len(expr.Elements) {
			w := splitWeight(expr.Elements[i])
			if i == start || used+w <= arrayChunkWeight {
				used += w
				continue
			}
		}
		if err := g.emitArrayChunk(expr, array, name, start, i); err != nil {
			return true, err
		}
		start, used = i, 0
		if i < len(expr.Elements) {
			used = splitWeight(expr.Elements[i])
		}
	}
	return true, nil
}

func (g *gen) emitArrayChunk(expr *ast.ArrayLiteral, array valType, name string, start, end int) error {
	body := make([]ast.Statement, 0, end-start)
	for i := start; i < end; i++ {
		element := expr.Elements[i]
		target := ast.NewIndexExpression(ast.NewIdentifier(name), ast.NewIntegerLiteral(big.NewInt(int64(i)), nil))
		store := ast.NewAssignmentExpression(ast.AssignmentAssign, target, element)
		for _, node := range []ast.Node{target, target.Object, target.Index, store} {
			ast.SetSpan(node, element.Span())
		}
		body = append(body, store)
	}
	jvm := fmt.Sprintf("array_chunk_%d", arrayChunkSerial)
	arrayChunkSerial++
	def := &ast.FunctionDefinition{ID: ast.NewIdentifier(jvm), Body: ast.NewBlockExpression(body)}
	ast.SetSpan(def, expr.Span())
	ast.SetSpan(def.Body, expr.Span())
	sig := &fnSig{
		name:         jvm,
		jvm:          jvm,
		ret:          valType{kind: kindVoid},
		fn:           def,
		subst:        g.subst,
		self:         g.fn.self,
		captureNames: []string{name},
		captureTypes: []valType{array},
		home:         g.fn.home,
		defaultIface: g.fn.defaultIface, defaultOwner: g.fn.defaultOwner,
	}
	cell := cellClass(array)
	sig.desc = "(L" + cell + ";)V"
	info, err := emitFunction(g.file, g.a.pool, sig, g.fns, g.spawns, g.structs, g.arrays, g.ifaces, g.generics, g.specs)
	if err != nil {
		return err
	}
	lambdaInfos = append(lambdaInfos, info)
	// [array] -> [array, cell(array)] -> [array]
	g.a.dup()
	g.a.newObject(cell)
	g.a.dupX1()
	g.a.swap()
	g.a.invoke(0xb7, cell, "<init>", "("+cellField(array)+")V", true)
	g.a.invoke(0xb8, programClass, jvm, sig.desc, false)
	return nil
}

// closedElements reports elements that name no local binding, so a helper
// method can evaluate them without the enclosing frame.
func (g *gen) closedElements(elements []ast.Expression) bool {
	closed := true
	for _, element := range elements {
		ast.Walk(element, func(node ast.Node) bool {
			if !closed {
				return false
			}
			switch n := node.(type) {
			case *ast.Identifier:
				if _, local := g.lookupBinding(n.Name); local && (activeGlobals == nil || activeGlobals.byID[n.Name] == nil) {
					closed = false
				}
			case *ast.LambdaExpression, *ast.FunctionDefinition, *ast.IteratorLiteral, *ast.SpawnExpression,
				*ast.AwaitExpression, *ast.PropagationExpression, *ast.PlaceholderExpression,
				*ast.BreakStatement, *ast.ContinueStatement, *ast.ReturnStatement:
				closed = false
			}
			return closed
		})
		if !closed {
			return false
		}
	}
	return true
}
