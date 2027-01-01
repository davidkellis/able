package graal

import (
	"fmt"
	"sort"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// An empty array whose elements nothing describes is an error in a program,
// and so is a function literal with a parameter that nothing describes. Code
// loaded at run time has no static types: there the elements and the parameter
// can be anything. The compiler tries everything else first, notes
// the expression when that fails, and compiles the unit again.
var openValues map[string]bool

// untypedValue reports such an expression: `[]`, `Array.new()` or `{ x => x }`.
type untypedValue struct {
	error
	key string
}

func (e *untypedValue) Unwrap() error { return e.error }

func (g *gen) untypedValue(node ast.Node, err error) error {
	if !g.inDynamicRealm() || node.Span() == ast.ZeroSpan() {
		return err
	}
	return &untypedValue{err, g.openValueKey(node)}
}

// opensValue reports an expression that was noted.
func (g *gen) opensValue(node ast.Node) bool {
	return len(openValues) != 0 && g.inDynamicRealm() && openValues[g.openValueKey(node)]
}

// openValueKey names an expression in one specialization of its function.
func (g *gen) openValueKey(node ast.Node) string {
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
