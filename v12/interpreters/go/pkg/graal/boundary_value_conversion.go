package graal

import (
	"crypto/sha256"
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// Keep conversion scratch inside its own method. A caller may reach a later
// loop exit or handler without ever executing this conversion.
func (g *gen) convertBoundaryValue(from, to valType, at ast.Node) error {
	if from.same(to) || sameCallableRepresentation(from, to) && equivalentCallableMember(from, to, g.structs) {
		return g.coerce(from, to, at)
	}
	key := typeIdentity(from) + ":" + typeIdentity(to) + dictionarySpecKey(from) + dictionarySpecKey(to)
	sum := sha256.Sum256([]byte(key))
	class := fmt.Sprintf("able/prog/ValueCarrier_%x", sum[:12])
	for _, known := range lambdaClasses {
		if known.name == class {
			g.a.invoke(0xb8, class, "convert", methodDesc([]valType{from}, to), false)
			return nil
		}
	}
	pool := newConstPool()
	a := newAssembler(pool)
	a.noteLocal(0, from.vinfo())
	context := g.callableConversionContext(a, from.slots())
	context.labelN, context.boxed = 0, nil
	loadPartialLocal(a, 0, from)
	if err := context.coerce(from, to, at); err != nil {
		return err
	}
	returnPartialValue(a, to)
	method, err := a.finish(0x0009, "convert", methodDesc([]valType{from}, to))
	if err != nil {
		return err
	}
	body := (&classImage{name: class, super: "java/lang/Object", pool: pool, methods: []methodInfo{method}}).bytes()
	lambdaClasses = append(lambdaClasses, namedBytes{name: class, body: body})
	g.a.invoke(0xb8, class, "convert", methodDesc([]valType{from}, to), false)
	return nil
}
