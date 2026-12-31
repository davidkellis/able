package graal

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"strings"
)

// reachPool is a constant pool as the reach analysis reads it.
type reachPool struct {
	tags  []byte
	pairs [][2]int
	texts []string
	boots [][]int // the handle and the arguments of each bootstrap method
}

func (p *reachPool) first(index int) int   { return p.pairs[index][0] }
func (p *reachPool) second(index int) int  { return p.pairs[index][1] }
func (p *reachPool) text(index int) string { return p.texts[index] }

// owner names the class of the method that a method handle calls.
func (p *reachPool) owner(handle int) string {
	return p.text(p.first(p.first(p.second(handle))))
}

func (p *reachPool) boot(index int) []int {
	if index < len(p.boots) {
		return p.boots[index]
	}
	return nil
}

type classReader struct {
	body []byte
	at   int
}

func (c *classReader) u1() int { c.at++; return int(c.body[c.at-1]) }
func (c *classReader) u2() int { c.at += 2; return int(binary.BigEndian.Uint16(c.body[c.at-2:])) }
func (c *classReader) u4() int { c.at += 4; return int(binary.BigEndian.Uint32(c.body[c.at-4:])) }

// attributes visits each attribute; visit may read from its start.
func (c *classReader) attributes(pool *reachPool, visit func(name string)) {
	for range c.u2() {
		name := pool.text(c.u2())
		size := c.u4()
		end := c.at + size
		visit(name)
		c.at = end
	}
}

func readReachClass(body []byte) (_ *reachClass, err error) {
	defer func() {
		if caught := recover(); caught != nil {
			err = fmt.Errorf("invalid class file: %v", caught)
		}
	}()
	if !bytes.HasPrefix(body, []byte{0xca, 0xfe, 0xba, 0xbe}) {
		return nil, fmt.Errorf("invalid class file")
	}
	in := &classReader{body, 8}
	count := in.u2()
	pool := &reachPool{tags: make([]byte, count), pairs: make([][2]int, count), texts: make([]string, count)}
	class := &reachClass{pool: pool}
	for i := 1; i < count; i++ {
		tag := in.u1()
		pool.tags[i] = byte(tag)
		switch tag {
		case 1:
			size := in.u2()
			pool.texts[i] = string(body[in.at : in.at+size])
			in.at += size
		case 3, 4:
			in.at += 4
		case 5, 6:
			in.at += 8
			i++
		case 7, 8, 16, 19, 20:
			pool.pairs[i][0] = in.u2()
		case 9, 10, 11, 12, 17, 18:
			pool.pairs[i] = [2]int{in.u2(), in.u2()}
		case 15:
			pool.pairs[i] = [2]int{in.u1(), in.u2()}
		default:
			return nil, fmt.Errorf("unknown constant tag %d", tag)
		}
	}
	class.mentions = pool.classes()
	class.access = uint16(in.u2())
	class.name = pool.text(pool.first(in.u2()))
	if super := in.u2(); super != 0 {
		class.super = pool.text(pool.first(super))
		class.supers = append(class.supers, class.super)
	}
	for range in.u2() {
		class.supers = append(class.supers, pool.text(pool.first(in.u2())))
	}
	for range in.u2() {
		field := reachField{access: uint16(in.u2()), name: pool.text(in.u2())}
		class.fields = append(class.fields, field)
		in.at += 2
		in.attributes(pool, func(name string) {
			if name == "ConstantValue" && field.name == hostMetadataField {
				class.metadata = pool.text(pool.first(in.u2()))
			}
		})
	}
	for range in.u2() {
		method := &reachMethod{access: uint16(in.u2())}
		method.name, method.desc = pool.text(in.u2()), pool.text(in.u2())
		class.native = class.native || method.access&0x0100 != 0
		in.attributes(pool, func(name string) {
			if name == "Code" {
				method.readCode(pool, body[in.at:], 0, nil)
			}
		})
		class.methods = append(class.methods, method)
	}
	in.attributes(pool, func(name string) {
		if name == "SourceFile" {
			class.file = pool.text(in.u2())
		}
		if name != "BootstrapMethods" {
			return
		}
		for range in.u2() {
			boot := []int{in.u2()}
			for range in.u2() {
				boot = append(boot, in.u2())
			}
			pool.boots = append(pool.boots, boot)
		}
	})
	return class, nil
}

// classes lists the program's classes that a pool names, in constants and in
// the types of fields and methods.
func (p *reachPool) classes() []string {
	seen := map[string]bool{}
	var names []string
	mention := func(name string) {
		if strings.HasPrefix(name, runtimePackage) && !seen[name] {
			seen[name] = true
			names = append(names, name)
		}
	}
	for i, tag := range p.tags {
		switch tag {
		case 7:
			mention(componentClass(p.text(p.first(i))))
		case 1:
			for text := p.texts[i]; ; {
				at := strings.Index(text, "L"+runtimePackage)
				if at < 0 {
					break
				}
				name, rest, found := strings.Cut(text[at+1:], ";")
				if !found {
					break
				}
				mention(name)
				text = rest
			}
		}
	}
	return names
}

// readCode reads which constants the content of a Code attribute names. wide
// gives the indices past the 16 bits of a class file by their offset, which
// counts from base bytes before the content.
func (m *reachMethod) readCode(pool *reachPool, body []byte, base int, wide map[int]int) {
	index := func(at int) int {
		if index, found := wide[base+at]; found {
			return index
		}
		return int(binary.BigEndian.Uint16(body[at:]))
	}
	size := int(binary.BigEndian.Uint32(body[4:]))
	code := body[8 : 8+size]
	for pc := 0; pc < len(code); {
		length, err := instructionSize(code, pc)
		if err != nil {
			panic(err)
		}
		switch op := code[pc]; {
		case op == 0x12:
			m.code, m.at = append(m.code, int(code[pc+1])), append(m.at, pc)
		case op == 0x13 || op == 0x14 || op >= 0xb2 && op <= 0xbb:
			m.code, m.at = append(m.code, index(8+pc+1)), append(m.at, pc)
		case op == 0xbd || op == 0xc0 || op == 0xc1 || op == 0xc5:
			m.casts = append(m.casts, index(8+pc+1))
		}
		pc += length
	}
	at := 8 + size
	handlers := int(binary.BigEndian.Uint16(body[at:]))
	for at += 2; handlers > 0; handlers-- {
		if caught := index(at + 6); caught != 0 {
			m.casts = append(m.casts, caught)
		}
		at += 8
	}
	in := &classReader{body, at}
	for count := in.u2(); count > 0; count-- {
		name := pool.text(index(in.at))
		in.at += 2
		end := in.u4()
		end += in.at
		if name == "LineNumberTable" {
			for range in.u2() {
				m.lines = append(m.lines, sourcePosition{pc: in.u2(), site: in.u2()})
			}
		}
		in.at = end
	}
}

// extend adds the constants that pool gained since the last call.
func (p *reachPool) extend(pool *constPool, read int) int {
	if len(p.tags) == 0 {
		p.tags, p.pairs, p.texts = make([]byte, 1), make([][2]int, 1), make([]string, 1)
	}
	for _, item := range pool.items[read:] {
		var pair [2]int
		text := ""
		ref := func(i, at int) int {
			if i < len(item.refs) {
				return item.refs[i]
			}
			return int(binary.BigEndian.Uint16(item.body[at:]))
		}
		switch item.tag {
		case 1:
			text = string(item.body[2:])
		case 7, 8, 16:
			pair[0] = ref(0, 0)
		case 9, 10, 11, 12:
			pair = [2]int{ref(0, 0), ref(1, 2)}
		case 15:
			pair = [2]int{int(item.body[0]), ref(0, 1)}
		case 17, 18:
			pair = [2]int{int(binary.BigEndian.Uint16(item.body)), ref(0, 2)}
		}
		p.tags, p.pairs, p.texts = append(p.tags, item.tag), append(p.pairs, pair), append(p.texts, text)
		for range item.width - 1 {
			p.tags, p.pairs, p.texts = append(p.tags, 0), append(p.pairs, [2]int{}), append(p.texts, "")
		}
	}
	for _, boot := range pool.bootstraps[len(p.boots):] {
		p.boots = append(p.boots, append([]int{boot.handle}, boot.args...))
	}
	return len(pool.items)
}
