package clr

import (
	"strconv"
	"strings"
)

const (
	programName = "able/prog/"
	numerics    = programName + "Numerics"
	javaMath    = "java/lang/Math"
)

// args takes the arguments of a call off the stack.
func (e *emitter) args(n int) []item {
	at := len(e.stack) - n
	args := append([]item(nil), e.stack[at:]...)
	e.stack = e.stack[:at]
	return args
}

func (e *emitter) invoke(k int, in *Insn) {
	descs, _ := splitDesc(in.Ref.Desc)
	if in.Op == opInvokeDynamic {
		e.dynamic(in, e.args(len(descs)), descs)
		return
	}
	args := e.args(len(descs))
	static := in.Op == opInvokeStatic
	if !static {
		args = append(e.args(1), args...)
		if in.Ref.Name == "<init>" {
			e.construct(in, args[0], args[1:])
			return
		}
	}
	if static && e.operation(in, args) || e.boxing(in, args) {
		return
	}
	if in.Ref.Class == netArray || in.Op == opInvokeVirtual && arrayClass(in.Ref.Class) {
		e.arrayOperation(k, in, args)
		return
	}
	class, name := in.Ref.Class, in.Ref.Name
	if host := e.l.table.hosts[class+"."+name]; host != "" {
		class, name = "able/host/"+strings.ReplaceAll(host[:strings.LastIndexByte(host, '/')], ".", "_"), host[strings.LastIndexByte(host, '/')+1:]
	}
	typ := e.l.table.class(class)
	if e.l.manifest.Has(typ) || !e.l.emitted(class) {
		e.runtimeCall(typ, "C:"+class, name, static, args, in.Ref.Desc)
		return
	}
	target := e.l.program.Find(in.Ref)
	if target == nil {
		// The JVM fails when it comes here; only methods that nothing calls do.
		e.push(item{typ: "str", str: true, text: in.Ref.Name}, "str")
		e.callRuntime("C:able/net/Ops", "noMethod", true, []string{"str"})
		if _, result := splitDesc(in.Ref.Desc); result != "V" {
			typ := e.l.table.desc(result)
			e.putLocal("ldloc", "zero:"+typ, typ)
			e.made(typ)
		}
		return
	}
	params, result := e.l.table.signature(target.Class.Name, target.Name, target.Desc)
	owner := "C:" + class
	e.l.mention(owner)
	m := Member{Type: "C:" + target.Class.Name, Name: name, Static: static, Result: result, Params: params}
	how := "call"
	if !static {
		e.push(args[0], "")
		args = args[1:]
		if in.Op != opInvokeSpecial {
			how = "callvirt"
		}
	}
	for i, a := range args {
		e.push(a, params[i])
	}
	e.putCall(how, m)
	e.finish(result)
}

// finish takes the result of a call.
func (e *emitter) finish(result string) {
	if result == "void" {
		return
	}
	e.l.mention(result)
	e.loaded(result)
	e.made(stackType(result))
}

// runtimeCall calls a method that the runtime for .NET has: of the type itself,
// or a static one of helpers that takes the object first.
func (e *emitter) runtimeCall(typ, helpers, name string, static bool, args []item, desc string) {
	descs, result := splitDesc(desc)
	if len(descs) >= len(args) && len(args) > 0 && !static {
		descs = descs[len(descs)-len(args)+1:] // the array is an argument of a neutral operation
	}
	types := make([]string, len(args))
	for i, a := range args {
		types[i] = a.typ
		if a.null {
			types[i] = "null"
		}
	}
	// A number may be known to be smaller than the call says: the method is
	// that for what the call says.
	for i, desc := range descs {
		if at := i + len(args) - len(descs); number(types[at]) {
			types[at] = e.l.table.desc(desc)
			if desc == "Z" {
				types[at] = "bool"
			} else if desc == "J" && strings.HasPrefix(typ, "C:able/host/") {
				types[at] = anyInteger
			}
		}
	}
	var m Member
	ok := false
	for _, types := range without(types) {
		rest := types
		if !static {
			rest = types[1:]
		}
		m, ok = e.l.manifest.Method(typ, name, static, rest)
		if !ok && helpers != "" {
			m, ok = e.l.manifest.Method(helpers, name, true, types)
		}
		if ok {
			break
		}
	}
	if !ok {
		if helpers == "" {
			helpers = typ
		}
		e.lack(result, "the .NET runtime does not have %s.%s%s yet", plainName(helpers), name, desc)
		return
	}
	if want, have := stackType(e.l.table.desc(result)), stackType(m.Result); number(want) != number(have) || (want == "void") != (have == "void") ||
		want != have && (structType(want) || structType(have)) || floats(want) != floats(have) {
		e.lack(result, "the .NET runtime's %s.%s returns %s, not %s", plainName(typ), name, have, want)
		return
	}
	e.l.mention(typ)
	how := "call"
	if !m.Static {
		if e.l.manifest.kinds[typ] == "interface" {
			how = "callvirt"
		}
		e.push(args[0], "")
		args = args[1:]
	}
	for i, a := range args {
		e.pushStored(a, m.Params[i])
	}
	e.putCall(how, m)
	e.finish(m.Result)
}

// construct runs a constructor: of a new object, or of the class above.
func (e *emitter) construct(in *Insn, object item, args []item) {
	if in.Ref.Class == outcome && len(args) == 0 {
		// Without anything in it: what every ?T and !T starts as.
		e.constructed(object, item{typ: "null", null: true})
		return
	}
	typ := e.l.table.class(in.Ref.Class)
	if object.form != inNew && in.Ref.Class == "java/lang/Object" {
		e.push(object, "")
		e.put("call", "obj <init> instance void")
		return
	}
	var m Member
	if e.l.manifest.Has(typ) {
		types := make([]string, len(args))
		for i, a := range args {
			types[i] = a.typ
		}
		found, ok := e.l.manifest.Method(typ, "<init>", false, types)
		if !ok {
			e.lack("V", "the .NET runtime cannot make a %s%s yet", plainName(typ), in.Ref.Desc)
			e.constructed(object, item{typ: typ})
			return
		}
		m = found
	} else {
		if !e.l.emitted(in.Ref.Class) {
			e.lack("V", "the .NET runtime does not have %s%s yet", plainName(typ), in.Ref.Desc)
			e.constructed(object, item{typ: typ})
			return
		}
		params, _ := e.l.table.signature(in.Ref.Class, "<init>", in.Ref.Desc)
		m = Member{Type: typ, Name: "<init>", Result: "void", Params: params}
	}
	e.l.mention(typ)
	if object.form != inNew {
		e.push(object, typ) // another constructor of this object
	}
	for i, a := range args {
		e.pushStored(a, m.Params[i])
	}
	if object.form != inNew {
		e.putCall("call", m)
		return
	}
	e.putCall("newobj", m)
	e.constructed(object, e.temp(typ))
}

// constructed puts a value where the new object is on the stack.
func (e *emitter) constructed(object, value item) {
	for i := range e.stack {
		if s := &e.stack[i]; s.form == inNew && s.n == object.n {
			*s = value
		}
	}
}

func isConstant(it item) bool { return it.form == inConst && number(it.typ) }

// operation writes what .NET has instructions for.
func (e *emitter) operation(in *Insn, args []item) bool {
	name := in.Ref.Name
	switch in.Ref.Class {
	case programName + "NativeModules":
		if name == "initialize" && len(args) == 4 && args[2].str {
			e.putCall("call", Member{Type: "C:" + programClass, Name: args[2].text, Static: true, Result: "void"})
			return true
		}
	case "java/lang/invoke/MethodHandles":
		if name == "lookup" {
			e.have(item{typ: "null", null: true})
			return true
		}
	case "java/lang/Long":
		switch name {
		case "compareUnsigned":
			e.compare(args[0], args[1], join(args[0].typ, args[1].typ), true, 0)
			return true
		}
	case javaMath:
		if op := map[string]string{"addExact": "add.ovf", "subtractExact": "sub.ovf", "multiplyExact": "mul.ovf"}[name]; op != "" {
			kind := "i8"
			if in.Ref.Desc[1] == 'I' {
				kind = "i4"
			}
			e.exact(op, args[0], args[1], kind)
			return true
		}
	case numerics:
		op := map[string]string{"add": "add.ovf", "subtract": "sub.ovf", "multiply": "mul.ovf"}[name]
		if op == "" || len(args) != 4 || !isConstant(args[2]) || !isConstant(args[3]) {
			return false
		}
		bits, unsigned := args[2].n, args[3].n != 0
		a, b := args[0], args[1]
		switch {
		case bits == 64 && unsigned:
			e.exact(op+".un", a, b, "i8")
		case bits == 64:
			e.exact(op, a, b, "i8")
		case bits == 32 && !unsigned:
			// Both operands are i32s, whatever is known of them here.
			e.push(a, "i4")
			e.push(b, "i4")
			e.put(op, "")
			e.made("i4")
		default:
			// Products of less than 64 bits fit an i64, or they overflow it.
			e.push(a, "i8")
			e.push(b, "i8")
			e.put(op, "")
			e.put("ldc.i4", strconv.FormatInt(args[2].n, 10))
			e.put("ldc.i4", strconv.FormatInt(args[3].n, 10))
			result := e.callRuntime("C:able/net/Ops", "check", true, []string{"i8", "i4", "i4"})
			if bits < 32 {
				e.put("conv.i4", "")
				result = "i4"
			}
			e.made(result)
		}
		return true
	}
	return false
}

func (e *emitter) exact(op string, a, b item, kind string) {
	e.push(a, kind)
	e.push(b, kind)
	e.put(op, "")
	e.made(kind)
}

// arrayOperation is a method of an array. In a loop that keeps the array it
// reads and writes the storage itself while the index is inside.
func (e *emitter) arrayOperation(k int, in *Insn, args []item) {
	typ := args[0].typ
	if !strings.HasPrefix(typ, "arr(") {
		typ = e.l.table.class(in.Ref.Class)
	}
	elem := element(typ)
	w := e.plan.at[k]
	name := in.Ref.Name
	if w == nil {
		e.runtimeCall(typ, "", name, false, args, in.Ref.Desc)
		return
	}
	size := item{typ: "i4", form: inTemp, key: viewKey(w, "size")}
	if name == "len" {
		if w.fixed {
			e.have(size)
		} else {
			e.push(size, "")
			e.made("i4")
		}
		return
	}
	index := args[1]
	if index.form == inCmp {
		e.refuse("a comparison as an index")
	}
	kind := "i4"
	if index.typ == "i8" {
		kind, size.typ, size.key = "i8", "i8", viewKey(w, "wide")
		w.wide = true
	}
	place := func() {
		e.putLocal("ldloc", viewKey(w, "data"), "&"+elem)
		e.push(index, "")
		e.put("conv.u", "")
		if n := elementSize(elem); n != 1 {
			e.put("sizeof", elem)
			e.put("mul", "")
		}
		e.put("add", "")
	}
	read := func() {
		place()
		e.put("ldobj", elem)
		e.loaded(elem)
	}
	put := func() {
		place()
		e.pushStored(args[2], elem)
		e.put("stobj", elem)
	}
	if e.plan.inside[k] {
		if name == "read_slot" || name == "get" {
			read()
			e.made(stackType(elem))
		} else {
			put()
		}
		return
	}
	inside := func(label string) {
		e.push(index, kind)
		e.push(size, kind)
		e.put("blt.un", label)
	}
	switch name {
	case "outside":
		e.compare(index, size, kind, true, 0)
		e.stack[len(e.stack)-1].outside = true // true if the index is not less
	case "item":
		read()
		e.made(stackType(elem))
	case "put":
		put()
	case "read_slot", "get":
		ok, done := e.label(), e.label()
		key, t := "r"+ok, stackType(elem)
		inside(ok)
		e.push(item{typ: e.l.table.class(w.class), form: inTemp, key: viewKey(w, "array")}, "")
		e.push(index, kind)
		e.loaded(e.callRuntime(typ, name, false, []string{kind}))
		e.putLocal("stloc", key, t)
		e.put("br", done)
		e.put(":", ok)
		read()
		e.putLocal("stloc", key, t)
		e.put(":", done)
		e.have(item{typ: t, form: inTemp, key: key})
	case "write_slot", "set":
		ok, done := e.label(), e.label()
		inside(ok)
		e.push(item{typ: e.l.table.class(w.class), form: inTemp, key: viewKey(w, "array")}, "")
		e.push(index, kind)
		e.pushStored(args[2], elem)
		e.callRuntime(typ, name, false, []string{kind, stackType(elem)})
		for _, other := range e.plan.views {
			if name == "write_slot" && other.class == w.class && e.b.Flow.Has(other.loop, k) {
				e.look(other) // it may have grown
			}
		}
		e.put("br", done)
		e.put(":", ok)
		put()
		e.put(":", done)
	default:
		e.refuse("the .NET target does not know %s of an array yet", name)
	}
}

// dynamic is a call that the JVM links when it first runs.
func (e *emitter) dynamic(in *Insn, args []item, descs []string) {
	switch {
	case in.Boot.Class == programName+"NativeModules" && in.Boot.Name == "bootstrap":
		e.variable(in, args)
	case in.Boot.Class == "java/lang/invoke/StringConcatFactory":
		e.concat(in, args, descs)
	default:
		e.refuse("the .NET target does not know calls linked by %s yet", plainName(in.Boot.Class))
	}
}

// variable reads or writes a variable of a package.
func (e *emitter) variable(in *Insn, args []item) {
	key, _ := in.BootArg[0].(string)
	name, _ := in.BootArg[1].(string)
	g, ok := e.l.globals[key+" "+name]
	if !ok {
		e.refuse("the package variable %s.%s", key, name)
	}
	typ := "C:" + programClass
	if !e.l.declared(e.l.table.desc(g.Desc)) {
		// Nothing uses it: its type is not in the program, and its value null.
		if len(args) != 1 || !args[0].null {
			e.refuse("the package variable %s.%s", key, name)
		}
		return
	}
	value := typ + " " + g.Name + " " + e.l.table.desc(g.Desc)
	flag := typ + " " + g.Name + "$defined i4"
	if len(args) == 1 {
		e.push(args[0], e.l.table.desc(g.Desc))
		e.put("stsfld", value)
		e.put("ldc.i4", "1")
		e.put("stsfld", flag)
		return
	}
	ok2 := e.label()
	e.put("ldsfld", flag)
	e.put("brtrue", ok2)
	e.push(item{typ: "str", str: true, text: name}, "str")
	e.putCall("call", Member{Type: typ, Name: "$uninitialized", Static: true, Result: "void", Params: []string{"str"}})
	e.put(":", ok2)
	e.put("ldsfld", value)
	e.made(e.l.table.desc(g.Desc))
}

// concat joins texts after a pattern in which \1 stands for an argument and \2
// for a constant.
func (e *emitter) concat(in *Insn, args []item, descs []string) {
	pattern, _ := in.BootArg[0].(string)
	constants := in.BootArg[1:]
	var parts []item
	text := ""
	flush := func() {
		if text != "" {
			parts = append(parts, item{typ: "str", str: true, text: text})
			text = ""
		}
	}
	next := 0
	for _, c := range pattern {
		switch c {
		case 1:
			flush()
			a := args[next]
			if d := descs[next]; d != "Ljava/lang/String;" {
				kind := map[string]string{"J": "i8", "I": "i8", "Z": "bool"}[d]
				if kind == "" {
					e.refuse("a %s joined to a text", d)
				}
				e.push(a, stackType(kind))
				e.callRuntime("C:able/net/Ops", "text", true, []string{kind})
				a = e.temp("str")
			}
			parts = append(parts, a)
			next++
		case 2:
			s, ok := constants[0].(string)
			if !ok {
				e.refuse("a constant joined to a text")
			}
			text += s
			constants = constants[1:]
		default:
			text += string(c)
		}
	}
	flush()
	if len(parts) == 0 {
		parts = append(parts, item{typ: "str", str: true})
	}
	for len(parts) > 1 {
		n := min(len(parts), 4)
		types := make([]string, n)
		for i := range types {
			types[i] = "str"
			e.push(parts[i], "str")
		}
		e.callRuntime("C:able/net/Ops", "concat", true, types)
		parts = append([]item{e.temp("str")}, parts[n:]...)
	}
	e.have(parts[0])
}
