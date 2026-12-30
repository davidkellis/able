package graal

import (
	"reflect"
	"sort"
	"strings"

	"able/interpreter-go/pkg/ast"
)

const (
	cellFloatClass  = "able/prog/Cell_f32"
	cellDoubleClass = "able/prog/Cell_f64"
	cellLongClass   = "able/prog/Cell_i64"
	cellBoolClass   = "able/prog/Cell_bool"
	cellRefClass    = "able/prog/Cell_ref"
)

type captured struct {
	name      string
	typ       valType
	cell      int
	undefined string
}

func cellClass(typ valType) string {
	switch typ.kind {
	case kindFloat:
		return cellFloatClass
	case kindDouble:
		return cellDoubleClass
	case kindLong:
		return cellLongClass
	case kindBool:
		return cellBoolClass
	default:
		return cellRefClass
	}
}

func cellField(typ valType) string {
	switch typ.kind {
	case kindFloat:
		return "F"
	case kindDouble:
		return "D"
	case kindLong:
		return "J"
	case kindBool:
		return "Z"
	default:
		return "Ljava/lang/Object;"
	}
}

func (g *gen) cellSlot(slot int) (int, bool) {
	if g.boxed == nil {
		return 0, false
	}
	cell, ok := g.boxed[slot]
	return cell, ok
}

func (g *gen) bindCaptureParams() int {
	g.boxed = map[int]int{}
	if g.fn == nil {
		return 0
	}
	slot := 0
	for i, name := range g.fn.captureNames {
		g.bindings[name] = binding{slot: slot, typ: g.fn.captureTypes[i]}
		g.boxed[slot] = slot
		if name := g.fn.undefinedCaptures[name]; name != "" {
			g.undefinedSlots[slot] = name
		}
		slot++
	}
	return slot
}

func (g *gen) markCaptured(name string) {
	b, ok := g.bindings[name]
	if !ok || b.slot < 0 {
		return
	}
	if _, exists := g.boxed[b.slot]; exists {
		return
	}
	if b.slot < g.paramSlots {
		g.boxed[b.slot] = g.nextSlot
		g.nextSlot++
		return
	}
	g.boxed[b.slot] = b.slot
}

func (g *gen) finishLocals() {
	if g.boxed == nil {
		g.boxed = map[int]int{}
	}
	g.prepareGeneratorFrames()
	g.markIteratorLoweringCaptures()
	if g.fn != nil && g.fn.fn != nil && g.fn.fn.Body != nil {
		for _, lambda := range directLambdas(g.fn.fn.Body) {
			for _, name := range lambdaFree(lambda) {
				g.markCaptured(name)
			}
		}
		for _, name := range placeholderFrees(g.fn.fn.Body, g.rootsPlaceholder) {
			g.markCaptured(name)
		}
		for _, name := range spawnFrees(g.fn.fn.Body) {
			g.markCaptured(name)
		}
		for _, literal := range directGenerators(g.fn.fn.Body) {
			for _, name := range lambdaFree(generatorLambda(literal, valType{kind: kindIter, class: generatorInferenceClass})) {
				g.markCaptured(name)
			}
		}
	}
	for slot := range g.undefinedSlots {
		g.boxed[slot] = slot
	}
	// These whole-body analyses currently assume one storage type per name.
	// Ordinary typed lowering remains valid across local storage versions.
	versioned := g.localVersions != nil && len(g.localVersions.writes) != 0
	versioned = versioned || g.sharedLocals != nil && g.sharedLocals.widened
	if !versioned {
		g.planScalarArrays()
		g.planUTF8Snapshots()
		g.planPrivateArrayReserves()
	}
	g.planSchedulerBudget()
	if !versioned {
		g.planFiniteCallables()
	}
	if g.expansion != nil {
		g.adoptHostScratch()
		return
	}
	g.euclidReady = false
	g.powReady = false
	g.holdReady = false
	g.tempBase = g.nextSlot
	g.scratchInt = g.tempBase + tempCount*2
	g.scratchRef = g.scratchInt + 1
	g.scratchObj = g.scratchRef + 1
	g.totalSlots = g.scratchObj + 1
	g.planArithmeticScratch()
}

func (g *gen) noteParams() {
	for _, b := range g.bindings {
		if b.slot < 0 || b.slot >= g.paramSlots {
			continue
		}
		if cell, ok := g.cellSlot(b.slot); ok && cell == b.slot {
			g.a.noteLocal(b.slot, vinfo{kind: vtObject, class: cellClass(b.typ)})
			continue
		}
		g.a.noteLocal(b.slot, b.typ.vinfo())
	}
}

func (g *gen) pushCell(typ valType) {
	class := cellClass(typ)
	g.a.newObject(class)
	g.a.dup()
	switch typ.kind {
	case kindFloat, kindDouble:
		g.a.floatConst(0, typ.vinfo())
	case kindLong:
		g.a.lconst(0)
	case kindBool:
		g.a.iconst(0)
	default:
		g.a.aconstNull()
		g.a.checkcast("java/lang/Object")
	}
	g.a.invoke(0xb7, class, "<init>", "("+cellField(typ)+")V", true)
}

func (g *gen) copyParamToCell(b binding, cell int) {
	class := cellClass(b.typ)
	g.a.newObject(class)
	g.a.dup()
	switch b.typ.kind {
	case kindFloat, kindDouble:
		g.a.floatLoad(b.slot, b.typ.vinfo())
	case kindLong:
		g.a.lload(b.slot)
	case kindBool:
		g.a.iload(b.slot)
	default:
		g.a.aload(b.slot)
	}
	g.a.invoke(0xb7, class, "<init>", "("+cellField(b.typ)+")V", true)
	g.a.astore(cell, class)
}

func (g *gen) storeCell(cell int, typ valType) {
	switch typ.kind {
	case kindLong, kindDouble:
		g.a.aload(cell)
		g.a.dupX2()
		g.a.popCat1()
	default:
		g.a.aload(cell)
		g.a.swap()
	}
	g.a.putfield(cellClass(typ), "v", cellField(typ))
}

func (g *gen) lambdaCaptures(lambda *ast.LambdaExpression) []captured {
	var caps []captured
	for _, name := range lambdaFree(lambda) {
		b, ok := g.lookupBinding(name)
		if !ok {
			continue
		}
		cell, ok := g.cellSlot(b.slot)
		if !ok {
			continue
		}
		caps = append(caps, captured{name: name, typ: b.typ, cell: cell, undefined: g.undefinedSlots[b.slot]})
	}
	return caps
}

func captureNames(caps []captured) []string {
	names := make([]string, len(caps))
	for i, cap := range caps {
		names[i] = cap.name
	}
	return names
}

func captureTypes(caps []captured) []valType {
	types := make([]valType, len(caps))
	for i, cap := range caps {
		types[i] = cap.typ
	}
	return types
}

func cellClasses(caps []captured) []string {
	out := make([]string, len(caps))
	for i, cap := range caps {
		out[i] = cellClass(cap.typ)
	}
	return out
}

func cellInitDesc(caps []captured) string {
	return cellInitDescFrom(cellClasses(caps))
}

func cellInitDescFrom(cells []string) string {
	var b strings.Builder
	b.WriteByte('(')
	for _, cell := range cells {
		b.WriteString("L")
		b.WriteString(cell)
		b.WriteString(";")
	}
	b.WriteString(")V")
	return b.String()
}

func closureDesc(caps []captured, params []valType, ret valType) string {
	var b strings.Builder
	b.WriteByte('(')
	for _, cap := range caps {
		b.WriteString("L")
		b.WriteString(cellClass(cap.typ))
		b.WriteString(";")
	}
	for _, param := range params {
		b.WriteString(param.descriptor())
	}
	b.WriteByte(')')
	if ret.kind == kindVoid {
		b.WriteByte('V')
	} else {
		b.WriteString(ret.descriptor())
	}
	return b.String()
}

func directLambdas(block *ast.BlockExpression) []*ast.LambdaExpression {
	var out []*ast.LambdaExpression
	walkNode(block, nil, nil, false, &out)
	return out
}

func lambdaFree(lambda *ast.LambdaExpression) []string {
	bound := map[string]bool{}
	if lambda != nil {
		for _, param := range lambda.Params {
			if param == nil {
				continue
			}
			if id, ok := param.Name.(*ast.Identifier); ok && id != nil {
				bound[id.Name] = true
			}
			if pattern, ok := param.Name.(ast.Pattern); ok {
				noteBoundPattern(pattern, bound)
			}
		}
	}
	found := map[string]bool{}
	if lambda != nil {
		walkNode(lambda.Body, bound, found, true, nil)
	}
	names := make([]string, 0, len(found))
	for name := range found {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// Lexical resolution gives every local a unique identity. Walking the shared
// AST then covers captures in every construct without a second syntax list.
func walkNode(node ast.Node, bound map[string]bool, found map[string]bool, enterLambda bool, lambdas *[]*ast.LambdaExpression) {
	ast.Walk(node, func(child ast.Node) bool {
		if child == nil || reflect.ValueOf(child).Kind() == reflect.Pointer && reflect.ValueOf(child).IsNil() {
			return false
		}
		switch n := child.(type) {
		case *ast.IteratorLiteral:
			if enterLambda && found != nil {
				for _, name := range lambdaFree(generatorLambda(n, valType{kind: kindIter, class: generatorInferenceClass})) {
					if !bound[name] {
						found[name] = true
					}
				}
			}
			return false
		case *ast.LambdaExpression:
			if lambdas != nil {
				*lambdas = append(*lambdas, n)
			}
			if enterLambda && found != nil {
				for _, name := range lambdaFree(n) {
					if !bound[name] {
						found[name] = true
					}
				}
			}
			return false
		case *ast.MemberAccessExpression:
			if name := lexicalUFCSNames[n.Member]; name != "" && found != nil && !bound[name] {
				found[name] = true
			}
		case *ast.Identifier:
			if found != nil && !bound[n.Name] {
				found[n.Name] = true
			}
		case *ast.AssignmentExpression:
			if n.Operator == ast.AssignmentDeclare {
				if pattern, ok := n.Left.(ast.Pattern); ok {
					noteBoundPattern(pattern, bound)
				}
			}
		case *ast.BreakpointExpression:
			if bound != nil && n.Target != nil {
				bound[n.Target.Name] = true
			}
		case *ast.ForLoop:
			noteBoundPattern(n.Pattern, bound)
		case *ast.MatchClause:
			noteBoundPattern(n.Pattern, bound)
		case *ast.OrElseExpression:
			if bound != nil && n.ErrorBinding != nil {
				bound[n.ErrorBinding.Name] = true
			}
			if info, ok := nilHandlerScopes[n]; ok {
				if bound != nil && info.local != "" {
					bound[info.local] = true
				}
				walkNode(info.body, bound, found, enterLambda, lambdas)
			}
		}
		return true
	})
}

func directGenerators(block *ast.BlockExpression) []*ast.IteratorLiteral {
	var out []*ast.IteratorLiteral
	ast.Walk(block, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.LambdaExpression, *ast.FunctionDefinition, *ast.SpawnExpression:
			return false
		case *ast.IteratorLiteral:
			out = append(out, n)
			return false
		}
		return true
	})
	return out
}

func noteBoundPattern(pattern ast.Pattern, bound map[string]bool) {
	if bound == nil {
		return
	}
	ast.Walk(pattern, func(node ast.Node) bool {
		if id, ok := node.(*ast.Identifier); ok && id != nil {
			bound[id.Name] = true
		}
		return true
	})
}

func addCellClasses(classes map[string][]byte) error {
	for _, spec := range []struct{ class, field string }{
		{cellLongClass, "J"},
		{cellFloatClass, "F"},
		{cellDoubleClass, "D"},
		{cellBoolClass, "Z"},
		{cellRefClass, "Ljava/lang/Object;"},
	} {
		body, err := emitCellClass(spec.class, spec.field)
		if err != nil {
			return err
		}
		classes[spec.class+".class"] = body
	}
	return nil
}

func emitCellClass(class, field string) ([]byte, error) {
	pool := newConstPool()
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: class})
	switch field {
	case "F", "D":
		a.noteLocal(1, singleFieldType(field))
	case "J":
		a.noteLocal(1, vinfo{kind: vtLong})
	case "Z":
		a.noteLocal(1, vinfo{kind: vtInt})
	default:
		a.noteLocal(1, vinfo{kind: vtObject, class: "java/lang/Object"})
	}
	a.aload(0)
	a.invoke(0xb7, "java/lang/Object", "<init>", "()V", true)
	a.aload(0)
	switch field {
	case "F", "D":
		a.floatLoad(1, singleFieldType(field))
	case "J":
		a.lload(1)
	case "Z":
		a.iload(1)
	default:
		a.aload(1)
	}
	a.putfield(class, "v", field)
	a.retV()
	init, err := a.finish(0x0001, "<init>", "("+field+")V")
	if err != nil {
		return nil, err
	}
	image := &classImage{
		name:    class,
		super:   "java/lang/Object",
		fields:  []fieldInfo{{access: 0x0001, name: "v", desc: field}},
		methods: []methodInfo{init},
		pool:    pool,
	}
	image.fields = append(image.fields, fieldInfo{access: 0x0001, name: "undefined", desc: "Ljava/lang/String;"})
	read, err := emitUndefinedCellRead(pool, class, field)
	if err != nil {
		return nil, err
	}
	image.methods = append(image.methods, read)
	return image.bytes(), nil
}

func captureUndefined(caps []captured) map[string]string {
	var names map[string]string
	for _, cap := range caps {
		if cap.undefined != "" {
			if names == nil {
				names = map[string]string{}
			}
			names[cap.name] = cap.undefined
		}
	}
	return names
}

func emitUndefinedCellRead(pool *constPool, class, field string) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: class})
	a.aload(0)
	a.getfield(class, "undefined", "Ljava/lang/String;")
	a.ifNull("defined")
	// Cells are shared runtime storage. Their failure path cannot retain a
	// producing Program class or call another generation's private helper.
	a.newObject(globalErrorClass)
	a.dup()
	a.invoke(0xb7, globalErrorClass, "<init>", "()V", true)
	a.dup()
	a.aload(0)
	a.getfield(class, "undefined", "Ljava/lang/String;")
	a.putfield(globalErrorClass, "message", "Ljava/lang/String;")
	(&gen{a: a}).wrapRaised()
	a.label("defined")
	a.aload(0)
	a.getfield(class, "v", field)
	switch field {
	case "J":
		a.lreturn()
	case "F", "D":
		a.floatReturn(singleFieldType(field))
	case "Z":
		a.ireturn()
	default:
		a.areturn()
	}
	return a.finish(0x0001, "$read", "()"+field)
}
