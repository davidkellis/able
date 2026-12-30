package ast

import (
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"math"
	"math/big"
)

// Encode writes the tree under root, with its spans, in a form that Decode
// reads much faster than the parser reads the source. Only the same build of
// this package can read it. A node that root reaches along two paths is still
// one node when read.
func Encode(root Node) []byte {
	c := &codec{seen: map[Node]int{}, indexes: map[string]int{}}
	codeNode(c, &root)
	out := binary.AppendUvarint(nil, uint64(len(c.strings)))
	for _, text := range c.strings {
		out = binary.AppendUvarint(out, uint64(len(text)))
		out = append(out, text...)
	}
	out = append(out, c.data...)
	return binary.LittleEndian.AppendUint32(out, crc32.Checksum(out, castagnoli))
}

var castagnoli = crc32.MakeTable(crc32.Castagnoli)

// Decode reads what Encode wrote.
func Decode(data []byte) (root Node, err error) {
	if len(data) < 4 || crc32.Checksum(data[:len(data)-4], castagnoli) != binary.LittleEndian.Uint32(data[len(data)-4:]) {
		return nil, errors.New("ast: damaged tree")
	}
	defer func() {
		if caught := recover(); caught != nil {
			root, err = nil, fmt.Errorf("ast: unknown tree: %v", caught)
		}
	}()
	c := &codec{reads: true, data: data[:len(data)-4]}
	c.strings = make([]string, c.number(0))
	text := string(c.data)
	for i := range c.strings {
		size := int(c.number(0))
		c.strings[i] = text[c.at : c.at+size]
		c.at += size
	}
	codeNode(c, &root)
	return root, nil
}

// codec writes or reads: each method does with the value it points to what
// reads says. The generated methods tag, blank and fields cover the node types.
type codec struct {
	reads   bool
	data    []byte
	at      int // the next byte to read
	strings []string
	indexes map[string]int // of strings, when writing
	seen    map[Node]int   // the number of each written node
	nodes   []Node         // the nodes read, by number
}

func (c *codec) number(value uint64) uint64 {
	if !c.reads {
		c.data = binary.AppendUvarint(c.data, value)
		return value
	}
	if first := c.data[c.at]; first < 0x80 {
		c.at++
		return uint64(first)
	}
	value, size := binary.Uvarint(c.data[c.at:])
	if size <= 0 {
		panic("number")
	}
	c.at += size
	return value
}

func (c *codec) int(value *int) { *value = int(c.integer(int64(*value))) }

func (c *codec) integer(value int64) int64 {
	coded := c.number(uint64(value)<<1 ^ uint64(value>>63))
	return int64(coded>>1) ^ -int64(coded&1)
}

func (c *codec) bool(value *bool) {
	var number uint64
	if *value {
		number = 1
	}
	*value = c.number(number) != 0
}

func (c *codec) float(value *float64) {
	*value = math.Float64frombits(c.number(math.Float64bits(*value)))
}

func (c *codec) string(value *string) {
	if c.reads {
		*value = c.strings[c.number(0)]
		return
	}
	index, known := c.indexes[*value]
	if !known {
		index = len(c.strings)
		c.indexes[*value] = index
		c.strings = append(c.strings, *value)
	}
	c.number(uint64(index))
}

func codeText[T ~string](c *codec, value *T) {
	text := string(*value)
	c.string(&text)
	*value = T(text)
}

// present codes whether a pointer is not nil.
func (c *codec) present(present bool) bool {
	c.bool(&present)
	return present
}

// length codes the length of a slice, -1 for a nil one.
func (c *codec) length(length int, isNil bool) int {
	if isNil {
		length = -1
	}
	return int(c.number(uint64(length+1))) - 1
}

func codeSlice[T any](c *codec, values *[]T, code func(*T)) {
	length := c.length(len(*values), *values == nil)
	if c.reads && length >= 0 {
		*values = make([]T, length)
	}
	for i := range *values {
		code(&(*values)[i])
	}
}

func codeNodes[T Node](c *codec, nodes *[]T) {
	length := c.length(len(*nodes), *nodes == nil)
	if c.reads && length >= 0 {
		*nodes = make([]T, length)
	}
	for i := range *nodes {
		codeNode(c, &(*nodes)[i])
	}
}

// A node is 0 for nil, 1 and its number for one coded before, or else the
// number of its type and its fields.
func codeNode[T Node](c *codec, node *T) {
	if c.reads {
		switch kind := c.number(0); kind {
		case 0:
		case 1:
			*node = c.nodes[c.number(0)].(T)
		default:
			blank := c.blank(int(kind))
			c.nodes = append(c.nodes, blank)
			c.fields(blank)
			*node = blank.(T)
		}
		return
	}
	tag := 0
	if Node(*node) != nil {
		tag = c.tag(*node)
	}
	if tag == 0 {
		c.number(0)
		return
	}
	if index, seen := c.seen[*node]; seen {
		c.number(1)
		c.number(uint64(index))
		return
	}
	c.seen[*node] = len(c.seen)
	c.number(uint64(tag))
	c.fields(*node)
}

func (c *codec) bigInteger(value **big.Int) {
	if !c.present(*value != nil) {
		return
	}
	var text string
	if !c.reads {
		text = (*value).String()
	}
	if c.string(&text); c.reads {
		*value, _ = new(big.Int).SetString(text, 10)
	}
}

// open codes a field of open type, which holds a node or a plain value.
func (c *codec) open(value *any) {
	const (
		none = iota
		truth
		text
		integer
		long
		float
		node
	)
	var kind uint64
	switch (*value).(type) {
	case nil:
	case bool:
		kind = truth
	case string:
		kind = text
	case int:
		kind = integer
	case int64:
		kind = long
	case float64:
		kind = float
	case Node:
		kind = node
	default:
		panic(fmt.Sprintf("ast: cannot encode a field that holds %T", *value))
	}
	switch c.number(kind) {
	case none:
	case truth:
		held, _ := (*value).(bool)
		c.bool(&held)
		*value = held
	case text:
		held, _ := (*value).(string)
		c.string(&held)
		*value = held
	case integer:
		held, _ := (*value).(int)
		c.int(&held)
		*value = held
	case long:
		held, _ := (*value).(int64)
		*value = c.integer(held)
	case float:
		held, _ := (*value).(float64)
		c.float(&held)
		*value = held
	case node:
		held, _ := (*value).(Node)
		codeNode(c, &held)
		*value = held
	default:
		panic("open value")
	}
}
