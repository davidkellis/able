package clr

import (
	"bytes"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// A union is an object on the JVM, where Graal seldom makes it: a function that
// returns one is mostly expanded in its caller, and the object is gone. RyuJIT
// makes it each time. So a union is a struct here, V:able/prog/X, and becomes an
// object where something takes one that may be anything.
//
// The lowering makes a class for each union (pkg/graal/union_payload.go): a
// tag, the value, and fields for numbers, written by its constructors only.
// Nothing asks whether two of them are the same object. Here all of that is in
// two words, which is what .NET passes and returns in registers: larger structs
// go through memory, in pieces that the processor then waits for.
//
//	value          bits                     what it is
//	null           0                        none: null on the JVM
//	Marks.m<tag>   the number               a number
//	its bytes      start, length << 32      a String, which is a struct too
//	the object     the least i64 + tag      anything else
const (
	unionView   = programName + "UnionView" // what every union class implements
	unionPrefix = "V:"
	unionMarks  = "C:able/net/Marks"
	mostNumbers = 16 // members with a mark
)

func unionType(t string) bool { return strings.HasPrefix(t, unionPrefix) }

// union is what the members of a union are that are no objects.
type union struct {
	numbers []int // their tags
	text    int   // the tag of the String; -1
}

// unionsOf are the classes that are structs here.
func unionsOf(classes []*Class) map[string]*union {
	unions := map[string]*union{}
	for _, c := range classes {
		for _, i := range c.Interfaces {
			if i == unionView && c.Source == "" {
				if u := unionOf(c); u != nil {
					unions[c.Name] = u
				}
			}
		}
	}
	return unions
}

// unionOf reads the functions that make a union of a member, of$TAG.
func unionOf(c *Class) *union {
	u := &union{text: -1}
	for _, m := range c.Methods {
		number, ok := strings.CutPrefix(m.Name, "of$")
		tag, err := strconv.Atoi(number)
		if !ok || err != nil || !m.Static() {
			continue
		}
		if strings.HasPrefix(m.Desc, "(Ljava/lang/String;)") {
			u.text = tag
		}
		for k := range m.Code {
			// The constructor that takes a number too.
			if in := &m.Code[k]; in.Op == opInvokeSpecial && !strings.HasSuffix(in.Ref.Desc, "Object;)V") {
				if tag >= mostNumbers {
					return nil
				}
				u.numbers = append(u.numbers, tag)
			}
		}
	}
	return u
}

// owner is the type of a class of the program as an owner of methods.
func (l *linker) owner(class string) string {
	if l.table.unions[class] != nil {
		return unionPrefix + class
	}
	return "C:" + class
}

// unionStruct writes the fields of a union, how it is made, and its tag.
func (l *linker) unionStruct(out *bytes.Buffer, class string) {
	typ, u := unionPrefix+class, l.table.unions[class]
	out.WriteString("field value instance obj\nfield bits instance i8\n")
	out.WriteString("method <init> instance void obj i8\n")
	fmt.Fprintf(out, "ldarg 0\nldarg 1\nstfld %s value obj\nldarg 0\nldarg 2\nstfld %s bits i8\nret\nend\n", typ, typ)
	fmt.Fprintf(out, "method tag static i4 %s\n", typ)
	for _, n := range u.numbers {
		fmt.Fprintf(out, "ldarg 0\nldfld %s value obj\nldsfld %s m%d obj\nbeq n%d\n", typ, unionMarks, n, n)
	}
	if u.text >= 0 {
		fmt.Fprintf(out, "ldarg 0\nldfld %s bits i8\nldc.i8 0\nbge text\n", typ)
	}
	fmt.Fprintf(out, "ldarg 0\nldfld %s bits i8\nconv.i4\nret\n", typ)
	for _, n := range u.numbers {
		fmt.Fprintf(out, ": n%d\nldc.i4 %d\nret\n", n, n)
	}
	if u.text >= 0 {
		fmt.Fprintf(out, ": text\nldc.i4 %d\nret\n", u.text)
	}
	out.WriteString("end\n")
}

// makeUnion is a constructor: of a tag and a value, or a number.
func (e *emitter) makeUnion(typ string, args []item) {
	if len(args) == 0 { // what a variable has before it is set
		e.putLocal("ldloc", "zero:"+typ, typ)
		return
	}
	if !isConstant(args[0]) {
		e.refuse("a union whose tag is not known")
	}
	tag := args[0].n
	ops := func(name, want string, it item) {
		e.push(it, want)
		e.callRuntime("C:able/net/Ops", name, true, []string{want})
	}
	switch {
	case len(args) == 3:
		e.put("ldsfld", fmt.Sprintf("%s m%d obj", unionMarks, tag))
		switch number := args[2]; number.typ {
		case "r4", "r8":
			ops("bitsOf", number.typ, number)
		default:
			e.push(number, "i8")
		}
	case args[1].typ == "str":
		text := args[1]
		if text.form == inConst {
			e.push(text, "str")
			text = e.temp("str")
		}
		ops("dataOf", "str", text)
		ops("bitsOf", "str", text)
	default:
		e.push(args[1], "obj")
		e.put("ldc.i8", strconv.FormatInt(math.MinInt64+tag, 10))
	}
	e.putCall("newobj", Member{Type: typ, Name: "<init>", Result: "void", Params: []string{"obj", "i8"}})
}

// readUnion reads what the JVM has a field for.
func (e *emitter) readUnion(it item, class, name string, k int) {
	typ := unionPrefix + class
	if it.form != inSlot && it.form != inTemp {
		e.push(it, typ)
		it = e.temp(typ)
	}
	e.l.mention(typ)
	word := func(name, t string) {
		e.push(it, typ)
		e.put("ldfld", typ+" "+name+" "+t)
	}
	runtime := func(name string, args ...string) {
		e.made(e.callRuntime("C:able/net/Ops", name, true, args))
	}
	switch name {
	case "tag":
		e.push(it, typ)
		e.putCall("call", Member{Type: typ, Name: "tag", Static: true, Result: "i4", Params: []string{typ}})
		e.made("i4")
	case "primitiveLong":
		word("bits", "i8")
		e.made("i8")
	case "primitiveDouble":
		word("bits", "i8")
		runtime("doubleOf", "i8")
	case "primitiveFloat":
		word("bits", "i8")
		runtime("floatOf", "i8")
	case "value":
		word("value", "obj")
		if e.l.table.unions[class].text < 0 {
			e.made("obj")
			return
		}
		word("bits", "i8")
		if next := &e.m.Code[k+1]; next.Op == opCheckcast && next.Ref.Class == "java/lang/String" {
			runtime("textOf", "obj", "i8")
		} else {
			runtime("objectOf", "obj", "i8")
		}
	default:
		e.refuse("the field %s of a union", name)
	}
}

// toObject makes an object of the union on .NET's stack: null, if it is none.
func (e *emitter) toObject(union, want string) {
	e.l.mention(union)
	e.put("box.union", union)
	if want != "obj" && want != "C:"+unionView {
		e.l.mention(want)
		e.put("castclass", want)
	}
}

// toUnion takes the union out of an object.
func (e *emitter) toUnion(union string) {
	e.l.mention(union)
	e.put("unbox.union", union)
}

// present puts on .NET's stack whether there is a union: not 0.
func (e *emitter) present(it item) {
	if it.form != inSlot && it.form != inTemp {
		e.push(it, "")
		it = e.temp(it.typ)
	}
	e.push(it, "")
	e.put("ldfld", it.typ+" value obj")
	e.put("ldnull", "")
	e.put("cgt.un", "")
	e.push(it, "")
	e.put("ldfld", it.typ+" bits i8")
	e.put("ldc.i8", "0")
	e.put("cgt.un", "")
	e.put("or", "")
}

// sameUnion branches on whether two unions are the same words. The JVM asks for
// the same object, as a short way before it compares two that equal themselves.
func (e *emitter) sameUnion(k int, a, b item, same bool) {
	for _, it := range []*item{&a, &b} {
		if it.form != inSlot && it.form != inTemp {
			e.push(*it, "")
			*it = e.temp(it.typ)
		}
	}
	e.branch(e.target(k), e.next(k), func(label string) {
		for i, word := range []string{" value obj", " bits i8"} {
			e.push(a, "")
			e.put("ldfld", a.typ+word)
			e.push(b, "")
			e.put("ldfld", b.typ+word)
			e.put("ceq", "")
			if i == 1 {
				e.put("and", "")
			}
		}
		if same {
			e.put("brtrue", label)
		} else {
			e.put("brfalse", label)
		}
	})
}

// ofUnion puts the place of a union on the stack, for a call of its own method.
func (e *emitter) ofUnion(it item, union string) {
	key := "u" + strconv.Itoa(e.at)
	e.push(it, union)
	e.putLocal("stloc", key, union)
	e.putLocal("ldloca", key, union)
}
