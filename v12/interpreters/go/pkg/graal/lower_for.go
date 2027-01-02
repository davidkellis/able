package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

type forState struct {
	protocol *ast.BlockExpression
	iter     binding
	idx      binding
	current  binding
	limit    binding
	step     binding
	incl     binding
	ranged   *ast.RangeExpression
	places   bool // current and limit are places of characters (toCharPlace)
	elem     binding
	named    bool
	name     string
	walk     string
	pattern  ast.Pattern
	result   binding
	prefix   []vinfo
}

func (g *gen) lookupBinding(name string) (binding, bool) {
	if g.overlay != nil {
		if b, ok := g.overlay[name]; ok {
			return b, true
		}
	}
	b, ok := g.bindings[name]
	return b, ok
}

func (g *gen) withOverlay(name string, b binding) map[string]binding {
	overlay := map[string]binding{}
	for key, value := range g.overlay {
		overlay[key] = value
	}
	overlay[name] = b
	return overlay
}

func (g *gen) scanFor(loop *ast.ForLoop) error {
	if loop == nil || loop.Body == nil || loop.Pattern == nil {
		return g.fail(loop, "for is missing a body")
	}
	if converted := g.convertingLoop(loop); converted != loop {
		err := g.scanFor(converted)
		g.forLoops[loop] = g.forLoops[converted]
		return err
	}
	g.noteBreakContext(loop.Body, "")
	if walk, obj, ok := stringIterName(loop.Iterable); ok {
		object, err := g.inferType(obj)
		if err == nil && object.kind == kindString {
			if _, source, err := g.memberCallable(object, walk, nil, nil); err != nil {
				return err
			} else if !source {
				return g.scanStringFor(loop, walk, obj)
			}
		}
	}
	if ranged := g.loopRange(loop.Iterable); ranged != nil {
		return g.scanRangeExpressionFor(loop, ranged)
	}
	typ, err := g.inferType(loop.Iterable)
	if err != nil {
		return err
	}
	// Array syntax may use the native iterator only after ordinary source
	// selection. Source implementations own traversal state and cleanup.
	if typ.kind == kindArray {
		member := constructMember(loop.Iterable, "Iterable", "iterator")
		if _, source, err := g.memberCallable(typ, "iterator", nil, nil, member); err != nil {
			return err
		} else if source {
			return g.scanProtocolFor(loop, typ)
		}
	}
	if err := g.scanExpr(loop.Iterable); err != nil {
		return err
	}
	if walk := iterWalk(typ); walk != "" {
		return g.scanHeldFor(loop, typ, walk)
	}
	var elem valType
	switch typ.kind {
	case kindArray:
		if typ.elem == nil {
			return g.fail(loop.Iterable, "for iterates arrays and ranges")
		}
		elem = *typ.elem
	default:
		bounds, ok := rangeElement(typ)
		if !ok {
			return g.scanProtocolFor(loop, typ)
		}
		elem = bounds
	}
	state := forState{iter: g.allocSlot(typ)}
	if typ.kind == kindArray {
		state.idx = g.allocSlot(boolType())
	} else {
		state.current = g.allocSlot(longType())
		state.limit = g.allocSlot(longType())
		state.step = g.allocSlot(longType())
		state.incl = g.allocSlot(boolType())
	}
	return g.scanForBody(loop, state, elem)
}

func forPatternName(pattern ast.Pattern) (string, bool, error) {
	switch n := pattern.(type) {
	case *ast.Identifier:
		if n.Name == "" || n.Name == "_" {
			return "", false, nil
		}
		return n.Name, true, nil
	case *ast.WildcardPattern:
		return "", false, nil
	default:
		return "", false, fmt.Errorf("for pattern must be a name")
	}
}

func (g *gen) emitFor(loop *ast.ForLoop) error {
	if converted := g.convertedLoops[loop]; converted != nil {
		loop = converted
	}
	state, ok := g.forLoops[loop]
	if !ok {
		return g.fail(loop, "for was not scanned")
	}
	if state.protocol != nil {
		typ, err := g.emitExpr(state.protocol)
		if err != nil {
			return err
		}
		if err := g.coerce(typ, state.result.typ, loop); err != nil {
			return err
		}
		g.store(state.result.slot, state.result.typ)
		return nil
	}
	state.prefix = append([]vinfo(nil), g.a.stack...)
	g.emitUnit()
	if err := g.coerce(unitType(), state.result.typ, loop); err != nil {
		return err
	}
	g.store(state.result.slot, state.result.typ)
	if state.walk != "" {
		if state.iter.typ.kind == kindIter {
			return g.emitHeldFor(state, loop)
		}
		return g.emitStringFor(state, loop)
	}
	if state.ranged != nil {
		return g.emitRangeExpressionFor(state, loop.Body)
	}
	typ, err := g.emitExpr(loop.Iterable)
	if err != nil {
		return err
	}
	if !typ.same(state.iter.typ) {
		return g.fail(loop.Iterable, "for iterates arrays and ranges")
	}
	g.store(state.iter.slot, typ)
	if typ.kind == kindArray {
		return g.emitArrayFor(state, *typ.elem, loop.Body)
	}
	return g.emitRangeFor(state, loop.Body)
}

func (g *gen) emitForBody(state forState, body *ast.BlockExpression) (bool, error) {
	if state.pattern != nil {
		if err := g.emitForPattern(state); err != nil {
			return false, err
		}
	}
	saved := g.overlay
	if state.pattern != nil {
		var err error
		g.overlay, err = g.overlayOf(state.pattern)
		if err != nil {
			return false, err
		}
	} else if state.named {
		g.overlay = g.withOverlay(state.name, state.elem)
	}
	terminated, err := g.emitStmtList(body.Body)
	g.overlay = saved
	return terminated, err
}

func (g *gen) emitArrayFor(state forState, elem valType, body *ast.BlockExpression) error {
	g.a.iconst(0)
	g.a.istore(state.idx.slot)
	head := g.fresh("fhead")
	end := g.fresh("fend")
	cont := g.fresh("fcont")
	g.a.label(head)
	g.a.iload(state.idx.slot)
	g.load(state.iter.slot, state.iter.typ)
	g.emitArrayCount(state.iter.typ.class)
	g.a.ifIcmp(0xa2, end)
	g.load(state.iter.slot, state.iter.typ)
	g.a.iload(state.idx.slot)
	g.a.i2l()
	g.a.invoke(0xb6, state.iter.typ.class, "get", "(J)"+elem.descriptor(), true)
	g.storeForElement(state, elem)
	g.beginForLoop(state, cont, end)
	_, err := g.emitForBody(state, body)
	g.endLoop()
	if err != nil {
		return err
	}
	g.a.setStack(state.prefix)
	g.a.label(cont)
	g.a.iload(state.idx.slot)
	g.a.iconst(1)
	g.a.iadd()
	g.a.istore(state.idx.slot)
	g.a.gotoLabel(head)
	g.a.setStack(state.prefix)
	g.a.label(end)
	return nil
}

func iterWalk(typ valType) string {
	if typ.kind != kindIter {
		return ""
	}
	switch typ.class {
	case charsClass:
		return "chars"
	case bytesClass:
		return "bytes"
	case graphemesClass:
		return "graphemes"
	default:
		return ""
	}
}

func (g *gen) scanHeldFor(loop *ast.ForLoop, typ valType, walk string) error {
	state := forState{
		iter: g.allocSlot(typ),
		idx:  g.allocSlot(boolType()),
		incl: g.allocSlot(boolType()),
		walk: walk,
	}
	elem := longType()
	if walk == "graphemes" {
		elem = graphemeValueType()
	}
	return g.scanForBody(loop, state, elem)
}

func (g *gen) emitHeldFor(state forState, loop *ast.ForLoop) error {
	got, err := g.emitExpr(loop.Iterable)
	if err != nil {
		return err
	}
	if !got.same(state.iter.typ) {
		return g.fail(loop.Iterable, "for iterates arrays and ranges")
	}
	g.store(state.iter.slot, got)
	g.a.iconst(0)
	g.a.istore(state.idx.slot)
	g.a.iconst(0)
	g.a.istore(state.incl.slot)
	switch state.walk {
	case "bytes":
		return g.emitHeldByteFor(state, loop.Body)
	case "graphemes":
		return g.emitHeldGraphemeFor(state, loop.Body)
	default:
		return g.emitHeldCharFor(state, loop.Body)
	}
}

func (g *gen) emitHeldCharFor(state forState, body *ast.BlockExpression) error {
	head := g.fresh("hhead")
	end := g.fresh("hend")
	class := state.iter.typ.class
	g.a.setStack(state.prefix)
	g.a.label(head)
	g.load(state.iter.slot, state.iter.typ)
	g.a.getfield(class, "pos", "I")
	g.load(state.iter.slot, state.iter.typ)
	g.a.getfield(class, "s", "Ljava/lang/String;")
	g.a.invoke(0xb6, "java/lang/String", "length", "()I", true)
	g.a.ifIcmp(0xa2, end)
	g.load(state.iter.slot, state.iter.typ)
	g.a.getfield(class, "s", "Ljava/lang/String;")
	g.load(state.iter.slot, state.iter.typ)
	g.a.getfield(class, "pos", "I")
	g.a.invoke(0xb6, "java/lang/String", "codePointAt", "(I)I", true)
	g.a.i2l()
	g.storeForElement(state, longType())
	g.load(state.iter.slot, state.iter.typ)
	g.load(state.iter.slot, state.iter.typ)
	g.a.getfield(class, "s", "Ljava/lang/String;")
	g.load(state.iter.slot, state.iter.typ)
	g.a.getfield(class, "pos", "I")
	g.a.iconst(1)
	g.a.invoke(0xb6, "java/lang/String", "offsetByCodePoints", "(II)I", true)
	g.a.putfield(class, "pos", "I")
	g.beginForLoop(state, head, end)
	_, err := g.emitForBody(state, body)
	g.endLoop()
	if err != nil {
		return err
	}
	g.a.setStack(state.prefix)
	g.a.gotoLabel(head)
	g.a.setStack(state.prefix)
	g.a.label(end)
	return nil
}

func (g *gen) emitHeldByteFor(state forState, body *ast.BlockExpression) error {
	head := g.fresh("hbhead")
	stop := g.fresh("hbstop")
	end := g.fresh("hbend")
	class := state.iter.typ.class
	g.a.setStack(state.prefix)
	g.a.label(head)
	g.load(state.iter.slot, state.iter.typ)
	g.a.getfield(class, "s", "Ljava/lang/String;")
	g.load(state.iter.slot, state.iter.typ)
	g.a.getfield(class, "pos", "I")
	g.load(state.iter.slot, state.iter.typ)
	g.a.getfield(class, "phase", "I")
	g.a.invoke(0xb8, stringClass, "nextByte", "(Ljava/lang/String;II)J", false)
	g.a.dup2()
	g.a.lconst(-1)
	g.a.lcmp()
	g.a.ifBranch(0x99, stop)
	g.a.dup2()
	g.a.lconst(255)
	g.a.land()
	g.storeForElement(state, longType())
	g.a.dup2()
	g.a.iconst(8)
	g.a.lshr()
	g.a.lconst(255)
	g.a.land()
	g.a.l2i()
	g.a.istore(state.incl.slot)
	g.a.iconst(32)
	g.a.lshr()
	g.a.l2i()
	g.a.istore(state.idx.slot)
	g.load(state.iter.slot, state.iter.typ)
	g.a.iload(state.idx.slot)
	g.a.putfield(class, "pos", "I")
	g.load(state.iter.slot, state.iter.typ)
	g.a.iload(state.incl.slot)
	g.a.putfield(class, "phase", "I")
	g.beginForLoop(state, head, end)
	_, err := g.emitForBody(state, body)
	g.endLoop()
	if err != nil {
		return err
	}
	g.a.gotoLabel(head)
	g.a.setStack(append(append([]vinfo(nil), state.prefix...), vinfo{kind: vtLong}))
	g.a.label(stop)
	g.a.popLong()
	g.a.setStack(state.prefix)
	g.a.label(end)
	return nil
}

func (g *gen) emitHeldGraphemeFor(state forState, body *ast.BlockExpression) error {
	head := g.fresh("hghead")
	end := g.fresh("hgend")
	class := state.iter.typ.class
	g.a.setStack(state.prefix)
	g.a.label(head)
	g.load(state.iter.slot, state.iter.typ)
	g.a.getfield(class, "pos", "I")
	g.load(state.iter.slot, state.iter.typ)
	g.a.getfield(class, "s", "Ljava/lang/String;")
	g.a.invoke(0xb6, "java/lang/String", "length", "()I", true)
	g.a.ifIcmp(0xa2, end)
	g.load(state.iter.slot, state.iter.typ)
	g.a.getfield(class, "pos", "I")
	g.a.istore(state.idx.slot)
	g.load(state.iter.slot, state.iter.typ)
	g.load(state.iter.slot, state.iter.typ)
	g.a.getfield(class, "cursor", "Ljava/util/regex/Matcher;")
	g.a.iload(state.idx.slot)
	g.a.invoke(0xb8, graphemeBoundaryClass, "next", "(Ljava/util/regex/Matcher;I)I", false)
	g.a.dup()
	g.a.istore(state.incl.slot)
	g.a.putfield(class, "pos", "I")
	g.load(state.iter.slot, state.iter.typ)
	g.a.getfield(class, "s", "Ljava/lang/String;")
	g.a.iload(state.idx.slot)
	g.a.iload(state.incl.slot)
	g.a.invoke(0xb6, "java/lang/String", "substring", "(II)Ljava/lang/String;", true)
	emitNewGrapheme(g.a)
	g.storeForElement(state, graphemeValueType())
	g.beginForLoop(state, head, end)
	_, err := g.emitForBody(state, body)
	g.endLoop()
	if err != nil {
		return err
	}
	g.a.setStack(state.prefix)
	g.a.gotoLabel(head)
	g.a.setStack(state.prefix)
	g.a.label(end)
	return nil
}
