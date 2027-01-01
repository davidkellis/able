// Package clr makes .NET programs (v12/design/clr-backend.md).
//
// Its input is a program's operations: methods of a stack machine in class
// files. This file reads them.
package clr

import (
	"encoding/binary"
	"fmt"
	"math"
	"slices"
	"strings"
	"unicode/utf8"
)

// Class is a class file, with its code decoded.
type Class struct {
	Name, Super string
	Interfaces  []string
	Access      uint16
	Fields      []Field
	Methods     []*Method
	Source      string // the Java file it was written in; "" for Able's code
	bootstraps  []bootstrap
	program     *Program
}

type bootstrap struct {
	method Ref
	args   []any
}

type Field struct {
	Name, Desc string
	Access     uint16
}

type Method struct {
	Class      *Class
	Name, Desc string
	table      string // the name in the table of types, of a copy (copies.go)
	Access     uint16
	Code       []Insn
	Handlers   []Handler
	MaxLocals  int
	Lines      []Line // ascending by instruction
}

// written is the name that the class file has.
func (m *Method) written() string {
	if m.table != "" {
		return m.table
	}
	return m.Name
}

func (m *Method) Static() bool { return m.Access&0x0008 != 0 }

// Key names a method in its program.
func (m *Method) Key() string { return m.Class.Name + "." + m.Name + m.Desc }

// Insn is one instruction. Jumps name the index of their target in Code.
type Insn struct {
	Op      byte
	PC      int
	Site    int // the place in the source (siteTable)
	N       int // a local variable, a small constant, or the amount of iinc
	Local   int // the local variable of iinc
	Ref     Ref
	Const   any // ldc: int32, int64, float32, float64, string or Ref of a class
	Target  int
	Targets []int // switches: the default first
	Keys    []int32
	boot    int
	Boot    Ref // invokedynamic: what links it
	BootArg []any
}

// Ref names a class, or a member of one.
type Ref struct{ Class, Name, Desc string }

type Handler struct {
	Start, End, At int // instructions; End is exclusive
	Catch          string
}

type Line struct{ Insn, Site int }

type constant struct {
	tag  byte
	a, b int
	data []byte
}

type classReader struct {
	data []byte
	at   int
	pool []constant
}

func (r *classReader) u1() int { v := r.data[r.at]; r.at++; return int(v) }
func (r *classReader) u2() int {
	v := binary.BigEndian.Uint16(r.data[r.at:])
	r.at += 2
	return int(v)
}
func (r *classReader) u4() int {
	v := binary.BigEndian.Uint32(r.data[r.at:])
	r.at += 4
	return int(v)
}

func (r *classReader) text(i int) string {
	if i == 0 {
		return ""
	}
	return modifiedUTF8(r.pool[i].data)
}

func (r *classReader) class(i int) string {
	if i == 0 {
		return ""
	}
	return r.text(r.pool[i].a)
}

func (r *classReader) member(i int) Ref {
	c := r.pool[i]
	nt := r.pool[c.b]
	return Ref{Class: r.class(c.a), Name: r.text(nt.a), Desc: r.text(nt.b)}
}

func (r *classReader) constant(i int) any {
	c := r.pool[i]
	switch c.tag {
	case 3:
		return int32(binary.BigEndian.Uint32(c.data))
	case 4:
		return math.Float32frombits(binary.BigEndian.Uint32(c.data))
	case 5:
		return int64(binary.BigEndian.Uint64(c.data))
	case 6:
		return math.Float64frombits(binary.BigEndian.Uint64(c.data))
	case 8:
		return r.text(c.a)
	case 7:
		return Ref{Class: r.class(i)}
	case 15:
		return r.member(c.b)
	case 16:
		return Ref{Desc: r.text(c.a)}
	}
	return nil
}

// modifiedUTF8 decodes the text of a constant. Halves of surrogate pairs that
// stand alone become the replacement character.
func modifiedUTF8(data []byte) string {
	plain := true
	for _, b := range data {
		if b >= 0x80 {
			plain = false
			break
		}
	}
	if plain {
		return string(data)
	}
	var units []uint16
	for i := 0; i < len(data); {
		b := uint16(data[i])
		switch {
		case b < 0x80:
			units = append(units, b)
			i++
		case b&0xe0 == 0xc0:
			units = append(units, b&0x1f<<6|uint16(data[i+1])&0x3f)
			i += 2
		default:
			units = append(units, b&0x0f<<12|uint16(data[i+1])&0x3f<<6|uint16(data[i+2])&0x3f)
			i += 3
		}
	}
	var out strings.Builder
	for i := 0; i < len(units); i++ {
		u := rune(units[i])
		if u >= 0xd800 && u < 0xdc00 && i+1 < len(units) && units[i+1] >= 0xdc00 && units[i+1] < 0xe000 {
			out.WriteRune((u-0xd800)<<10 + rune(units[i+1]) - 0xdc00 + 0x10000)
			i++
		} else if u >= 0xd800 && u < 0xe000 {
			out.WriteRune(utf8.RuneError)
		} else {
			out.WriteRune(u)
		}
	}
	return out.String()
}

// ReadClass decodes a class file.
func ReadClass(data []byte) (class *Class, err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("damaged class file: %v", p)
		}
	}()
	r := &classReader{data: data}
	if r.u4() != 0xcafebabe {
		return nil, fmt.Errorf("not a class file")
	}
	r.at = 8
	count := r.u2()
	r.pool = make([]constant, count)
	for i := 1; i < count; i++ {
		c := constant{tag: byte(r.u1())}
		size := 0
		switch c.tag {
		case 1:
			size = r.u2()
		case 3, 4:
			size = 4
		case 5, 6:
			size = 8
		case 7, 8, 16, 19, 20:
			c.a = r.u2()
		case 9, 10, 11, 12, 17, 18:
			c.a, c.b = r.u2(), r.u2()
		case 15:
			c.a, c.b = r.u1(), r.u2()
		default:
			return nil, fmt.Errorf("unknown constant %d", c.tag)
		}
		c.data = data[r.at : r.at+size]
		r.at += size
		r.pool[i] = c
		if c.tag == 5 || c.tag == 6 {
			i++
		}
	}
	class = &Class{Access: uint16(r.u2())}
	class.Name = r.class(r.u2())
	class.Super = r.class(r.u2())
	for n := r.u2(); n > 0; n-- {
		class.Interfaces = append(class.Interfaces, r.class(r.u2()))
	}
	for n := r.u2(); n > 0; n-- {
		field := Field{Access: uint16(r.u2())}
		field.Name, field.Desc = r.text(r.u2()), r.text(r.u2())
		for a := r.u2(); a > 0; a-- {
			r.at += 2
			r.at += r.u4()
		}
		class.Fields = append(class.Fields, field)
	}
	for n := r.u2(); n > 0; n-- {
		method := &Method{Class: class, Access: uint16(r.u2())}
		method.Name, method.Desc = r.text(r.u2()), r.text(r.u2())
		for a := r.u2(); a > 0; a-- {
			name := r.text(r.u2())
			end := r.u4() + r.at
			if name == "Code" {
				if err := r.code(method); err != nil {
					return nil, fmt.Errorf("%s: %w", method.Key(), err)
				}
			}
			r.at = end
		}
		class.Methods = append(class.Methods, method)
	}
	for n := r.u2(); n > 0; n-- {
		name := r.text(r.u2())
		end := r.u4() + r.at
		switch name {
		case "SourceFile":
			class.Source = r.text(r.u2())
		case "BootstrapMethods":
			for b := r.u2(); b > 0; b-- {
				boot := bootstrap{method: r.member(r.pool[r.u2()].b)}
				for a := r.u2(); a > 0; a-- {
					boot.args = append(boot.args, r.constant(r.u2()))
				}
				class.bootstraps = append(class.bootstraps, boot)
			}
		}
		r.at = end
	}
	for _, method := range class.Methods {
		for i := range method.Code {
			if in := &method.Code[i]; in.Op == opInvokeDynamic {
				boot := class.bootstraps[in.boot]
				in.Boot, in.BootArg = boot.method, boot.args
			}
		}
	}
	return class, nil
}

func (r *classReader) code(m *Method) error {
	r.at += 2
	m.MaxLocals = r.u2()
	size := r.u4()
	start := r.at
	index := make(map[int]int, size)
	for r.at < start+size {
		index[r.at-start] = len(m.Code)
		in, err := r.insn(start)
		if err != nil {
			return err
		}
		m.Code = append(m.Code, in)
	}
	index[size] = len(m.Code)
	// A loop that begins the method gets a block before it: its head would have
	// the values of the parameters, whatever the rounds give them.
	if slices.ContainsFunc(m.Code, func(in Insn) bool { return in.Target == 0 || slices.Contains(in.Targets, 0) }) {
		m.Code = slices.Insert(m.Code, 0, jump(opGoto, 0))
		for pc := range index {
			index[pc]++
		}
	}
	for i := range m.Code {
		in := &m.Code[i]
		if in.Target >= 0 {
			in.Target = index[in.Target]
		}
		for k, target := range in.Targets {
			in.Targets[k] = index[target]
		}
	}
	for n := r.u2(); n > 0; n-- {
		m.Handlers = append(m.Handlers, Handler{index[r.u2()], index[r.u2()], index[r.u2()], r.class(r.u2())})
	}
	for n := r.u2(); n > 0; n-- {
		name := r.text(r.u2())
		end := r.u4() + r.at
		if name == "LineNumberTable" {
			for k := r.u2(); k > 0; k-- {
				pc, site := r.u2(), r.u2()
				m.Lines = append(m.Lines, Line{index[pc], site})
			}
		}
		r.at = end
	}
	return nil
}

func (r *classReader) insn(start int) (Insn, error) {
	pc := r.at - start
	op := byte(r.u1())
	in := Insn{Op: op, PC: pc, Target: -1}
	switch {
	case op >= 0x1a && op <= 0x2d: // iload_0 to aload_3
		in.Op, in.N = opIload+(op-0x1a)/4, int(op-0x1a)%4
	case op >= 0x3b && op <= 0x4e: // istore_0 to astore_3
		in.Op, in.N = opIstore+(op-0x3b)/4, int(op-0x3b)%4
	case op >= opIload && op <= opAload, op >= opIstore && op <= opAstore, op == opRet:
		in.N = r.u1()
	case op == 0x10:
		in.N = int(int8(r.u1()))
	case op == 0x11:
		in.N = int(int16(r.u2()))
	case op == 0xbc:
		in.N = r.u1()
	case op == opLdc:
		in.Const = r.constant(r.u1())
	case op == 0x13 || op == 0x14:
		in.Op, in.Const = opLdc, r.constant(r.u2())
	case op == opIinc:
		in.Local, in.N = r.u1(), int(int8(r.u1()))
	case op >= 0x99 && op <= 0xa8, op == opIfNull, op == opIfNonNull:
		in.Target = pc + int(int16(r.u2()))
	case op == 0xc8:
		in.Op, in.Target = opGoto, pc+int(int32(r.u4()))
	case op == opTableSwitch:
		for (r.at-start)%4 != 0 {
			r.at++
		}
		in.Targets = []int{pc + int(int32(r.u4()))}
		low, high := int32(r.u4()), int32(r.u4())
		for key := int64(low); key <= int64(high); key++ {
			in.Keys = append(in.Keys, int32(key))
			in.Targets = append(in.Targets, pc+int(int32(r.u4())))
		}
	case op == opLookupSwitch:
		for (r.at-start)%4 != 0 {
			r.at++
		}
		in.Targets = []int{pc + int(int32(r.u4()))}
		for n := r.u4(); n > 0; n-- {
			in.Keys = append(in.Keys, int32(r.u4()))
			in.Targets = append(in.Targets, pc+int(int32(r.u4())))
		}
	case op >= opGetstatic && op <= opInvokeStatic:
		in.Ref = r.member(r.u2())
	case op == opInvokeInterface:
		in.Ref = r.member(r.u2())
		r.at += 2
	case op == opInvokeDynamic:
		c := r.pool[r.u2()]
		nt := r.pool[c.b]
		in.boot, in.Ref = c.a, Ref{Name: r.text(nt.a), Desc: r.text(nt.b)}
		r.at += 2
	case op == opNew || op == opANewArray || op == opCheckcast || op == opInstanceof:
		in.Ref.Class = r.class(r.u2())
	case op == opMultiNewArray:
		in.Ref.Class = r.class(r.u2())
		in.N = r.u1()
	case op == 0xc4:
		in.Op = byte(r.u1())
		if in.Op == opIinc {
			in.Local, in.N = r.u2(), int(int16(r.u2()))
		} else {
			in.N = r.u2()
		}
	case op > 0xca:
		return in, fmt.Errorf("unknown instruction %#x", op)
	}
	return in, nil
}

const (
	opLdc             = 0x12
	opIload           = 0x15
	opAload           = 0x19
	opIstore          = 0x36
	opAstore          = 0x3a
	opIinc            = 0x84
	opGoto            = 0xa7
	opRet             = 0xa9
	opTableSwitch     = 0xaa
	opLookupSwitch    = 0xab
	opReturn          = 0xb1
	opGetstatic       = 0xb2
	opPutstatic       = 0xb3
	opGetfield        = 0xb4
	opPutfield        = 0xb5
	opInvokeVirtual   = 0xb6
	opInvokeSpecial   = 0xb7
	opInvokeStatic    = 0xb8
	opInvokeInterface = 0xb9
	opInvokeDynamic   = 0xba
	opNew             = 0xbb
	opNewArray        = 0xbc
	opANewArray       = 0xbd
	opArrayLength     = 0xbe
	opAthrow          = 0xbf
	opCheckcast       = 0xc0
	opInstanceof      = 0xc1
	opMonitorEnter    = 0xc2
	opMonitorExit     = 0xc3
	opMultiNewArray   = 0xc5
	opIfNull          = 0xc6
	opIfNonNull       = 0xc7
)
