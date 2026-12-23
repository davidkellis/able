package graal

import (
	"fmt"
	"sort"

	"able/interpreter-go/pkg/ast"
)

// Helpers belong to one source callable's formatting graph. Register before
// emitting fields so recursive types call a finite set of JVM methods. Different
// scopes and captured interface evidence never share a formatter accidentally.
type formattingPlan struct {
	typ        valType
	formatters map[string]*fnSig
}

func (g *gen) stringifyComposite(at ast.Node, typ valType) error {
	if at == nil && g.fn != nil {
		at = g.fn.fn
	}
	if g.formatters == nil {
		g.formatters = map[string]*fnSig{}
	}
	key := typeIdentity(typ) + dictionarySpecKey(typ)
	sig := g.formatters[key]
	if sig == nil {
		name := fmt.Sprintf("$format_%d", lambdaSerial)
		lambdaSerial++
		bound := mergeSubst(g.subst, map[string]valType{"$FormattingValue": typ})
		def := ast.Fn(name, []*ast.FunctionParameter{ast.Param("$value", ast.Ty("$FormattingValue"))}, nil, ast.Ty("String"), nil, nil, false, false)
		if at != nil {
			inheritSyntaxSource(at, def)
		}
		sig = &fnSig{name: name, jvm: name, fn: def, params: []valType{typ}, ret: stringType(), subst: bound,
			formatting: &formattingPlan{typ: typ, formatters: g.formatters}}
		if g.fn != nil {
			sig.home, sig.self, sig.defaultIface = g.fn.home, g.fn.self, g.fn.defaultIface
		}
		sig.desc = methodDesc(sig.params, sig.ret)
		g.formatters[key] = sig
		info, err := emitFunction(g.file, g.a.pool, sig, g.fns, g.spawns, g.structs, g.arrays, g.ifaces, g.generics, g.specs)
		if err != nil {
			delete(g.formatters, key)
			return err
		}
		lambdaInfos = append(lambdaInfos, info)
	}
	g.a.invoke(0xb8, programClass, sig.jvm, sig.desc, false)
	return nil
}

func (g *gen) emitFormattingBody(plan *formattingPlan) (methodInfo, error) {
	g.formatters = plan.formatters
	g.a.invoke(0xb8, futuresClass, "poll", "()V", false)
	g.load(0, plan.typ)
	var err error
	if plan.typ.kind == kindArray {
		err = g.stringifyArray(g.fn.fn, plan.typ)
	} else {
		err = g.stringifyStructFields(g.fn.fn, plan.typ)
	}
	if err != nil {
		return methodInfo{}, err
	}
	g.a.areturn()
	return g.a.finish(0x000a, g.fn.jvm, g.fn.desc)
}

func (g *gen) stringifyStructFields(at ast.Node, typ valType) error {
	layout := g.layoutByClass(typ.class)
	if layout == nil {
		return g.fail(at, "struct formatting requires its field layout")
	}
	layout, err := g.valueStructLayout(typ, layout)
	if err != nil {
		return err
	}
	fields := append([]structField(nil), layout.fields...)
	if !layout.positional {
		sort.Slice(fields, func(i, j int) bool { return fields[i].name < fields[j].name })
	}
	value := g.fieldTransportSlot(typ, true)
	builder := g.fieldTransportSlot(nilType(), true)
	g.a.astore(value.slot, typ.class)
	g.a.newObject("java/lang/StringBuilder")
	g.a.dup()
	g.a.ldcString(lexicalSourceName(layout.name) + " {")
	g.a.invoke(0xb7, "java/lang/StringBuilder", "<init>", "(Ljava/lang/String;)V", true)
	g.a.astore(builder.slot, "java/lang/StringBuilder")
	for i, field := range fields {
		prefix := " "
		if i != 0 {
			prefix = ", "
		}
		if !layout.positional {
			prefix += field.name + ": "
		}
		g.a.aload(builder.slot)
		g.a.ldcString(prefix)
		g.a.invoke(0xb6, "java/lang/StringBuilder", "append", "(Ljava/lang/String;)Ljava/lang/StringBuilder;", true)
		g.a.aload(value.slot)
		g.getStructField(typ.class, field.name, field.typ)
		if err := g.stringify(nil, field.typ); err != nil {
			return err
		}
		g.a.invoke(0xb6, "java/lang/StringBuilder", "append", "(Ljava/lang/String;)Ljava/lang/StringBuilder;", true)
		g.a.popCat1()
	}
	g.a.aload(builder.slot)
	g.a.ldcString(" }")
	g.a.invoke(0xb6, "java/lang/StringBuilder", "append", "(Ljava/lang/String;)Ljava/lang/StringBuilder;", true)
	g.a.invoke(0xb6, "java/lang/StringBuilder", "toString", "()Ljava/lang/String;", true)
	return nil
}
