package graal

import (
	"fmt"
	"sort"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// An empty array whose elements nothing describes is an error in a program.
// Code loaded at run time has no static types: there it is an array whose
// elements can be anything. The compiler tries everything else first, notes
// the expression when that fails, and compiles the unit again.
var openEmptyArrays map[string]bool

// untypedArray reports such an expression: `[]` or `Array.new()`.
type untypedArray struct {
	error
	key string
}

func (e *untypedArray) Unwrap() error { return e.error }

func (g *gen) untypedArray(node ast.Node, err error) error {
	if !g.inDynamicRealm() || node.Span() == ast.ZeroSpan() {
		return err
	}
	return &untypedArray{err, g.emptyArrayKey(node)}
}

// opensEmptyArray reports an expression that was noted.
func (g *gen) opensEmptyArray(node ast.Node) bool {
	return len(openEmptyArrays) != 0 && g.inDynamicRealm() && openEmptyArrays[g.emptyArrayKey(node)]
}

// emptyArrayKey names an expression in one specialization of its function.
func (g *gen) emptyArrayKey(node ast.Node) string {
	names := make([]string, 0, len(g.subst))
	for name := range g.subst {
		names = append(names, name)
	}
	sort.Strings(names)
	var key strings.Builder
	fmt.Fprintf(&key, "%s|%v", sourceFile(node, g.file), node.Span())
	for _, name := range names {
		fmt.Fprintf(&key, "|%s=%s", name, typeIdentity(g.subst[name]))
	}
	return key.String()
}

// openElements reports an array in loaded code whose elements can be anything,
// at any depth.
// What its elements implement is known only when it is used.
func (g *gen) openElements(typ valType) bool {
	for typ.kind == kindArray && typ.elem != nil && g.inDynamicRealm() {
		if typ = *typ.elem; typ.kind == kindFieldValue {
			return true
		}
	}
	return false
}
