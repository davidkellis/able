package graal

import (
	"reflect"

	"able/interpreter-go/pkg/ast"
)

type scalarArray struct {
	outcome   bool
	decl      *ast.AssignmentExpression
	literal   *ast.ArrayLiteral
	elem      valType
	elements  []binding
	packed    *binding
	affine    *scalarAffineArray
	byteSizes []binding
}

type scalarArrayIndex struct {
	outcome   bool
	array     *scalarArray
	index     binding
	value     binding
	write     bool
	propagate bool
	byteSize  binding
}

type scalarArrayState struct {
	decls    map[*ast.AssignmentExpression]*scalarArray
	indexes  map[*ast.IndexExpression]scalarArrayIndex
	methods  map[*ast.FunctionCall]*scalarArray
	elided   map[int]bool
	slots    []binding
	forwards map[*ast.IndexExpression]binding
}

// Only function-body declarations whose complete use set proves that array
// identity and storage cannot escape are eligible. Unknown uses reject a plan.
func (g *gen) planScalarArrays() {
	if g.fn == nil || g.fn.fn == nil || g.fn.fn.Body == nil {
		return
	}
	hasLiteral := false
	for _, stmt := range g.fn.fn.Body.Body {
		if decl, ok := stmt.(*ast.AssignmentExpression); ok {
			if _, ok := decl.Right.(*ast.ArrayLiteral); ok {
				hasLiteral = true
				break
			}
		}
	}
	if !hasLiteral {
		return
	}
	state := &scalarArrayState{
		decls:   map[*ast.AssignmentExpression]*scalarArray{},
		indexes: map[*ast.IndexExpression]scalarArrayIndex{},
		methods: map[*ast.FunctionCall]*scalarArray{},
		elided:  map[int]bool{},
	}
	// The assembler currently emits byte-sized local indexes. Reserve room for
	// the ordinary expression scratch areas, including lazily allocated ones.
	limit := 256 - tempCount*2 - 3 - 3*8 - 6
	nodes := 0
	walkScalarArrayAST(g.fn.fn.Body, nil, false, func(ast.Node, ast.Node, bool) { nodes++ })
	codeBudget := 30000 - nodes*64 // Keep short branches and method size bounded.
	for _, stmt := range g.fn.fn.Body.Body {
		decl, ok := stmt.(*ast.AssignmentExpression)
		if !ok || decl.Operator != ast.AssignmentDeclare {
			continue
		}
		id := scalarDeclaredName(decl.Left)
		literal, ok := decl.Right.(*ast.ArrayLiteral)
		if id == nil || !ok || len(literal.Elements) == 0 {
			continue
		}
		bound, ok := g.bindings[id.Name]
		if !ok || bound.slot < 0 || bound.typ.kind != kindArray || bound.typ.elem == nil {
			continue
		}
		if _, captured := g.cellSlot(bound.slot); captured {
			continue
		}
		proof := proveScalarArray(g.fn.fn.Body, decl, id)
		for _, call := range proof.methods {
			member := call.Callee.(*ast.MemberAccessExpression).Member.(*ast.Identifier)
			if _, found, err := g.memberCallable(bound.typ, member.Name, nil, nil, member); found || err != nil {
				proof.safe = false
				break
			}
		}
		if !proof.safe {
			continue
		}
		propagatingOnly := g.scalarProofOnlyPropagates(proof)
		elem := *bound.typ.elem
		if elem.kind == kindVoid || elem.kind == kindNil || (!elem.numeric() && !elem.character && elem.kind != kindBool && elem.class == "") {
			continue
		}
		packBooleans := elem.kind == kindBool && len(literal.Elements) >= 16 && len(literal.Elements) <= 64
		slots := len(literal.Elements) * elem.slots()
		if packBooleans {
			slots = 2
		}
		slots += 2 * len(proof.indexes)
		cacheText := elem.kind == kindString && canCacheScalarText(g.fn.fn.Body, id.Name, literal, proof)
		if cacheText && g.nextSlot+slots+2*(len(literal.Elements)+len(proof.indexes)) > limit {
			cacheText = false
		}
		if cacheText {
			slots += 2 * (len(literal.Elements) + len(proof.indexes))
		}
		growth := len(proof.indexes) * len(literal.Elements) * 40
		if g.nextSlot+slots > limit || growth > codeBudget {
			continue
		}
		array := &scalarArray{decl: decl, literal: literal, elem: elem, outcome: !propagatingOnly}
		if elem.kind == kindLong && !elem.character {
			array.affine = g.proveAffineScalarArray(literal, proof)
		}
		allocate := func(typ valType) binding {
			b := binding{slot: g.nextSlot, typ: typ}
			g.nextSlot += typ.slots()
			state.slots = append(state.slots, b)
			return b
		}
		if packBooleans {
			packed := allocate(longType())
			array.packed = &packed
		} else {
			for range literal.Elements {
				array.elements = append(array.elements, allocate(elem))
				if cacheText {
					array.byteSizes = append(array.byteSizes, allocate(longType()))
				}
			}
		}
		for _, index := range proof.indexes {
			site := scalarArrayIndex{array: array, index: allocate(longType()), write: index.write}
			if cacheText {
				site.byteSize = allocate(longType())
			}
			if site.write {
				site.value = g.indexStoredRHS[index.expr]
			}
			state.indexes[index.expr] = site
		}
		for _, call := range proof.methods {
			state.methods[call] = array
		}
		state.decls[decl] = array
		state.elided[bound.slot] = true
		codeBudget -= growth
	}
	if len(state.decls) != 0 {
		forward := true
		for _, array := range state.decls {
			forward = forward && !array.outcome
		}
		if forward {
			g.planScalarForwards(state)
		}
		g.scalarArrays = state
	}
}

func scalarDeclaredName(target ast.AssignmentTarget) *ast.Identifier {
	switch target := target.(type) {
	case *ast.Identifier:
		return target
	case *ast.TypedPattern:
		id, _ := target.Pattern.(*ast.Identifier)
		return id
	default:
		return nil
	}
}

type scalarArrayProof struct {
	safe    bool
	indexes []struct {
		expr  *ast.IndexExpression
		write bool
	}
	methods []*ast.FunctionCall
}

func proveScalarArray(body *ast.BlockExpression, decl *ast.AssignmentExpression, name *ast.Identifier) scalarArrayProof {
	proof := scalarArrayProof{safe: true}
	allowed := map[*ast.Identifier]bool{name: true}
	seenDeclaration := false
	walkScalarArrayAST(decl.Right, nil, false, func(node, _ ast.Node, _ bool) {
		if id, ok := node.(*ast.Identifier); ok && id.Name == name.Name {
			proof.safe = false
		}
	})
	walkScalarArrayAST(body, nil, false, func(node, parent ast.Node, barrier bool) {
		if node == decl {
			seenDeclaration = true
		}
		switch node := node.(type) {
		case *ast.IndexExpression:
			id, ok := node.Object.(*ast.Identifier)
			if !ok || id.Name != name.Name || barrier {
				return
			}
			write := false
			if assignment, ok := parent.(*ast.AssignmentExpression); ok && assignment.Left == node {
				if assignment.Operator != ast.AssignmentAssign {
					return
				}
				write = true
			}
			allowed[id] = true
			proof.indexes = append(proof.indexes, struct {
				expr  *ast.IndexExpression
				write bool
			}{node, write})
		case *ast.MemberAccessExpression:
			id, ok := node.Object.(*ast.Identifier)
			member, named := node.Member.(*ast.Identifier)
			call, called := parent.(*ast.FunctionCall)
			if !ok || id.Name != name.Name || barrier || node.Safe || !named || !called || call.Callee != node || len(call.Arguments) != 0 || len(call.TypeArguments) != 0 {
				return
			}
			switch member.Name {
			case "size", "len", "capacity", "is_empty":
				allowed[id] = true
				proof.methods = append(proof.methods, call)
			}
		case *ast.Identifier:
			if node.Name == name.Name && (!allowed[node] || barrier || !seenDeclaration) {
				proof.safe = false
			}
		}
	})
	return proof
}

// Reflect over exported AST children so new syntax fails the identifier-use
// proof conservatively instead of silently omitting a possible escape.
func walkScalarArrayAST(value any, parent ast.Node, barrier bool, visit func(ast.Node, ast.Node, bool)) {
	var walk func(reflect.Value, ast.Node, bool)
	walk = func(v reflect.Value, parent ast.Node, barrier bool) {
		if !v.IsValid() {
			return
		}
		if v.Kind() == reflect.Interface {
			if !v.IsNil() {
				walk(v.Elem(), parent, barrier)
			}
			return
		}
		if v.Kind() == reflect.Pointer {
			if v.IsNil() {
				return
			}
			if v.CanInterface() {
				if node, ok := v.Interface().(ast.Node); ok {
					switch node.(type) {
					case *ast.BlockExpression, *ast.AssignmentExpression, *ast.TypedPattern,
						*ast.Identifier, *ast.IntegerLiteral, *ast.BooleanLiteral, *ast.StringLiteral,
						*ast.IndexExpression, *ast.MemberAccessExpression, *ast.FunctionCall,
						*ast.BinaryExpression, *ast.UnaryExpression, *ast.TypeCastExpression,
						*ast.ArrayLiteral, *ast.StructLiteral, *ast.StructFieldInitializer,
						*ast.ReturnStatement, *ast.IfExpression, *ast.ElseIfClause,
						*ast.WhileLoop, *ast.ForLoop, *ast.LoopExpression,
						*ast.BreakpointExpression, *ast.BreakStatement, *ast.ContinueStatement,
						*ast.MatchExpression, *ast.MatchClause, *ast.RescueExpression,
						*ast.EnsureExpression, *ast.OrElseExpression, *ast.PropagationExpression,
						*ast.StringInterpolation, *ast.RangeExpression:
					default:
						// Deferred execution and unknown syntax cannot borrow locals.
						barrier = true
					}
					if expr, ok := node.(ast.Expression); ok && containsPlaceholder(expr) {
						barrier = true
					}
					visit(node, parent, barrier)
					parent = node
				}
			}
			walk(v.Elem(), parent, barrier)
			return
		}
		switch v.Kind() {
		case reflect.Struct:
			for i := 0; i < v.NumField(); i++ {
				if v.Field(i).CanInterface() {
					walk(v.Field(i), parent, barrier)
				}
			}
		case reflect.Slice, reflect.Array:
			for i := 0; i < v.Len(); i++ {
				walk(v.Index(i), parent, barrier)
			}
		case reflect.Map:
			iter := v.MapRange()
			for iter.Next() {
				walk(iter.Key(), parent, barrier)
				walk(iter.Value(), parent, barrier)
			}
		}
	}
	walk(reflect.ValueOf(value), parent, barrier)
}
