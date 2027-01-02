package graal

import (
	"fmt"
	"sort"
	"strings"

	"able/interpreter-go/pkg/ast"
)

func (g *gen) emitSpawnRef(expr *ast.SpawnExpression) error {
	started := g.spawnSite
	g.spawnSite = 0
	if expr.Span().Start.Line != 0 {
		g.spawnSite = g.sourceSite(expr)
	}
	defer func() { g.spawnSite = started }()
	sig, err := g.spawnFunction(expr)
	if err != nil {
		return err
	}
	if _, err := g.functionReturn(sig); err != nil {
		return err
	}
	if sig.spawnDynamic != nil {
		return g.emitDynamicSpawn(expr, sig)
	}
	if block, ok := expr.Expression.(*ast.BlockExpression); ok {
		return g.emitSpawnBlock(sig, block)
	}
	if sig.spawnSafe != nil {
		return g.emitSafeSpawnCall(sig.spawnSafe)
	}
	if sig.spawnOpen {
		return g.emitOpenSpawn(expr, sig)
	}
	if sig.spawnOpenMember != nil {
		return g.emitOpenMemberSpawn(sig.spawnOpenMember)
	}
	return g.emitPreparedSpawnCall(expr, sig, sig.ret)
}

func (g *gen) emitPreparedSpawnCall(expr *ast.SpawnExpression, sig *fnSig, result valType) error {
	call := expr.Expression.(*ast.FunctionCall)
	arguments := spawnCallArguments(call, sig)
	if len(arguments) != len(sig.params) {
		return g.fail(call, "function %s expects %d arguments", sig.name, len(sig.params))
	}
	// A constructed callable is already captured. Returning it runs no user
	// body and permits the same child-first schedule as other pure tasks.
	site := spawnSite{target: sig.spawnTarget, result: sig.spawnResult != nil, inline: sig.spawnResult != nil || g.canInlineSpawn(sig), jvm: sig.jvm, desc: sig.desc, argc: len(sig.params), params: sig.params, ret: result,
		wrapOption: result.kind == kindOption && sig.ret.kind != kindOption || result.kind == kindResult && !sig.ret.same(result),
		openResult: result.kind == kindFieldValue && sig.ret.kind != kindFieldValue, bodyRet: sig.ret}
	if sig.spawnCallable != nil {
		site.calleeClass = sig.spawnCallable.class
	}
	site.bounded = !site.inline && g.canRunBoundedSpawn(sig)
	site.joined = !site.inline && !site.bounded && g.canJoinNativeSpawn(expr, sig)
	for _, name := range sig.captureNames {
		b, ok := g.lookupBinding(name)
		if !ok {
			return g.fail(call, "unknown capture %s", name)
		}
		cell, ok := g.cellSlot(b.slot)
		if !ok {
			return g.fail(call, "spawn capture %s has no shared cell", name)
		}
		site.cells = append(site.cells, cellClass(b.typ))
		site.cellSlots = append(site.cellSlots, cell)
	}
	// Arguments belong to the caller and must survive nested argument calls.
	for i, arg := range arguments {
		got, region, err := g.emitArgument(arg, sig.params[i], call)
		if err != nil {
			return err
		}
		if err := g.coerce(got, sig.params[i], region); err != nil {
			return err
		}
		slot := g.spawnArgs[expr][i].slot
		g.store(slot, sig.params[i])
		site.argSlots = append(site.argSlots, slot)
	}
	return g.launchSpawn(site)
}

func (g *gen) emitSpawnBlock(sig *fnSig, block *ast.BlockExpression) error {
	kind := "spawnblk"
	if g.fn.noExpansion {
		kind = "spawnblk_plain" // the first lowering left methods of its own
	}
	sig.jvm = g.fn.jvm + "_" + g.fresh(kind)
	caps := g.spawnCaptures(block)
	sig.captureNames = captureNames(caps)
	sig.captureTypes = captureTypes(caps)
	sig.undefinedCaptures = captureUndefined(caps)
	sig.desc = closureDesc(caps, nil, sig.ret)
	info, err := emitFunction(g.file, g.a.pool, sig, g.fns, g.spawns, g.structs, g.arrays, g.ifaces, g.generics, g.specs)
	if err != nil {
		return err
	}
	lambdaInfos = append(lambdaInfos, info)
	site := spawnSite{target: sig.spawnTarget, inline: g.canInlineSpawn(sig), jvm: sig.jvm, desc: sig.desc, ret: sig.ret, cells: cellClasses(caps)}
	site.bounded = !site.inline && g.canRunBoundedSpawn(sig)
	for _, cap := range caps {
		site.cellSlots = append(site.cellSlots, cap.cell)
	}
	return g.launchSpawn(site)
}

func (g *gen) launchSpawn(site spawnSite) error {
	site.className = fmt.Sprintf("able/prog/Spawn%d", len(*g.spawns))
	*g.spawns = append(*g.spawns, site)
	g.a.newObject(site.className)
	g.a.dup()
	for _, slot := range site.cellSlots {
		g.a.aload(slot)
	}
	for i, slot := range site.argSlots {
		g.load(slot, site.params[i])
	}
	g.a.invoke(0xb7, site.className, "<init>", spawnInitDesc(site), true)
	start := "start"
	if site.inline {
		start = "startInline"
	} else if site.bounded {
		start = "startBounded"
	} else if site.joined {
		start = "startJoined"
	}
	g.startTask(start)
	return nil
}

// emitDetachedSpawn starts a task that nothing holds: a failure of it is
// reported at once (spec 12.2.5).
func (g *gen) emitDetachedSpawn(expr *ast.SpawnExpression) error {
	if err := g.emitSpawnRef(expr); err != nil {
		return err
	}
	g.a.invoke(0xb8, futuresClass, "detach", "(L"+futureClass+";)V", false)
	return nil
}

// discardedSpawn is the `spawn` of `_ = spawn ...`.
func discardedSpawn(expr ast.Expression) *ast.SpawnExpression {
	assignment, ok := expr.(*ast.AssignmentExpression)
	if !ok {
		return nil
	}
	if _, wildcard := assignment.Left.(*ast.WildcardPattern); !wildcard {
		return nil
	}
	spawn, _ := assignment.Right.(*ast.SpawnExpression)
	return spawn
}

// startTask starts the Callable on the stack. The program and the site of the
// `spawn` are for the message about a failure that nobody asks for.
func (g *gen) startTask(start string) {
	if netTarget { // .NET's runtime gets the position of the call
		around := g.a.sourceSite
		if g.spawnSite != 0 {
			g.a.setSource(g.spawnSite)
		}
		g.a.invoke(0xb8, futuresClass, start, "(Ljava/util/concurrent/Callable;)L"+futureClass+";", false)
		g.a.setSource(around)
		return
	}
	g.a.ldcClass(programClass)
	g.a.iconst(g.spawnSite)
	g.a.invoke(0xb8, futuresClass, start, "(Ljava/util/concurrent/Callable;Ljava/lang/Class;I)L"+futureClass+";", false)
}

func (g *gen) spawnCaptures(block *ast.BlockExpression) []captured {
	var caps []captured
	for _, name := range blockFree(block) {
		b, ok := g.bindings[name]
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

func spawnFrees(block *ast.BlockExpression) []string {
	found := map[string]bool{}
	noteSpawnFrees(block, found)
	names := make([]string, 0, len(found))
	for name := range found {
		names = append(names, name)
	}
	sort.Strings(names) // the order of the slots of their cells
	return names
}

func noteSpawnFrees(node ast.Node, found map[string]bool) {
	ast.Walk(node, func(child ast.Node) bool {
		switch n := child.(type) {
		case *ast.LambdaExpression, *ast.FunctionDefinition:
			return false
		case *ast.SpawnExpression:
			if block, ok := n.Expression.(*ast.BlockExpression); ok {
				for _, name := range blockFree(block) {
					found[name] = true
				}
				return false
			}
		}
		return true
	})
}

func blockFree(block *ast.BlockExpression) []string {
	bound := map[string]bool{}
	found := map[string]bool{}
	walkNode(block, bound, found, true, nil)
	names := make([]string, 0, len(found))
	for name := range found {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func spawnInitDesc(site spawnSite) string {
	var b strings.Builder
	b.WriteByte('(')
	for _, cell := range site.cells {
		b.WriteString("L")
		b.WriteString(cell)
		b.WriteString(";")
	}
	for _, typ := range site.params {
		b.WriteString(typ.descriptor())
	}
	b.WriteString(")V")
	return b.String()
}

func (g *gen) emitSpawnClass(site spawnSite) ([]byte, error) {
	pool := newConstPool()
	fields := make([]fieldInfo, 0, len(site.cells)+site.argc)
	for i, cell := range site.cells {
		fields = append(fields, fieldInfo{access: 0x0002, name: fmt.Sprintf("c%d", i), desc: "L" + cell + ";"})
	}
	for i, typ := range site.params {
		fields = append(fields, fieldInfo{access: 0x0002, name: fmt.Sprintf("a%d", i), desc: typ.descriptor()})
	}
	init, err := emitSpawnInit(pool, site)
	if err != nil {
		return nil, err
	}
	call, err := g.emitSpawnCall(pool, site)
	if err != nil {
		return nil, err
	}
	interfaces := []string{"java/util/concurrent/Callable"}
	if site.pure {
		interfaces = append(interfaces, "able/prog/OpenSpawn$PureCallable")
	}
	image := &classImage{
		name:       site.className,
		super:      "java/lang/Object",
		interfaces: interfaces,
		fields:     fields,
		methods:    []methodInfo{init, call},
		pool:       pool,
	}
	return image.bytes(), nil
}

func emitSpawnInit(pool *constPool, site spawnSite) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: site.className})
	a.aload(0)
	a.invoke(0xb7, "java/lang/Object", "<init>", "()V", true)
	slot := 1
	for i, cell := range site.cells {
		a.noteLocal(slot, vinfo{kind: vtObject, class: cell})
		a.aload(0)
		a.aload(slot)
		a.putfield(site.className, fmt.Sprintf("c%d", i), "L"+cell+";")
		slot++
	}
	g := &gen{a: a}
	for i, typ := range site.params {
		a.noteLocal(slot, typ.vinfo())
		a.aload(0)
		g.load(slot, typ)
		a.putfield(site.className, fmt.Sprintf("a%d", i), typ.descriptor())
		slot += typ.slots()
	}
	a.retV()
	return a.finish(0x0001, "<init>", spawnInitDesc(site))
}

func (g *gen) emitSpawnCall(pool *constPool, site spawnSite) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: site.className})
	context := *g
	context.a, context.boxed = a, nil
	for i, cell := range site.cells {
		a.aload(0)
		a.getfield(site.className, fmt.Sprintf("c%d", i), "L"+cell+";")
	}
	order := make([]int, len(site.params))
	for i := range order {
		order[i] = i
	}
	if site.target != nil {
		order = partialInvocationOrder(site.target)
	}
	for _, i := range order {
		a.aload(0)
		a.getfield(site.className, fmt.Sprintf("a%d", i), site.params[i].descriptor())
	}
	if site.result {
		// The single captured value is already on the stack.
	} else if site.target != nil {
		plan := site.target
		if plan.sig != nil {
			a.invoke(0xb8, programClass, plan.sig.jvm, plan.sig.desc, false)
		} else if plan.member != nil {
			if _, _, err := context.invokeMemberCandidate(plan.member, plan.receiver, nil); err != nil {
				return methodInfo{}, err
			}
		} else if err := context.invokeFunctionValue(plan.function, nil); err != nil {
			return methodInfo{}, err
		}
	} else if site.calleeClass != "" {
		if err := context.invokeFunctionValue(site.params[0], nil); err != nil {
			return methodInfo{}, err
		}
	} else {
		a.invoke(0xb8, programClass, site.jvm, site.desc, false)
	}
	raw := site.ret
	if site.wrapOption || site.openResult {
		raw = site.bodyRet
	}
	if raw.kind == kindVoid {
		context.emitUnit()
	}
	if site.wrapOption {
		want := site.ret
		if want.kind == kindOption {
			want = *want.elem
		}
		if err := context.coerce(valueType(raw), want, nil); err != nil {
			return methodInfo{}, err
		}
		if site.ret.kind == kindOption {
			context.makeSuccess(site.ret)
		}
	}
	if site.openResult {
		if err := context.emitSemanticValue(valueType(raw)); err != nil {
			return methodInfo{}, err
		}
	}
	payload := valueType(site.ret)
	if payload.kind == kindFieldValue {
		// A completed semantic result may itself carry a pending Future handle.
		a.invoke(0xb6, fieldValueClass, "asOutcome", "()"+fieldValueType().descriptor(), true)
	}
	storage := futurePayloadABI(payload)
	if err := context.convertBoundaryValue(payload, storage, nil); err != nil {
		return methodInfo{}, err
	}
	context.box(storage)
	a.areturn()
	return a.finish(0x0001, "call", "()Ljava/lang/Object;")
}
