package graal

import (
	"crypto/sha256"
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// An open numeric value selects the ordinary primitive cast lowerer. The
// producer runs once; a Future value is observed before choosing its leaf.
func (g *gen) emitDynamicNumericCast(target valType, at ast.Node) error {
	sum := sha256.Sum256([]byte(typeIdentity(target)))
	class := fmt.Sprintf("able/prog/DynamicCast_%x", sum[:12])
	found := false
	for _, known := range lambdaClasses {
		found = found || known.name == class
	}
	if !found {
		body, err := g.dynamicNumericCastHelper(class, target, at)
		if err != nil {
			return err
		}
		lambdaClasses = append(lambdaClasses, namedBytes{name: class, body: body})
	}
	g.a.aconstNull()
	g.a.checkcast(fieldValueClass)
	_, err := g.emitNumericOperation(func() (valType, error) {
		g.a.invoke(0xb8, class, "cast", methodDesc([]valType{fieldValueType(), fieldValueType()}, target), false)
		return target, nil
	})
	return err
}

func (g *gen) dynamicNumericCastHelper(class string, target valType, at ast.Node) ([]byte, error) {
	pool := newConstPool()
	a, context := g.dynamicOperatorFrame(pool)
	a.aload(0)
	a.invoke(0xb6, fieldValueClass, "valueView", "()"+fieldValueType().descriptor(), true)
	a.astore(0, fieldValueClass)
	entry := append([]vinfo(nil), a.locals...)
	for _, actual := range fieldPatternPrimitives() {
		if !actual.numeric() || actual.character {
			continue
		}
		next := context.fresh("dynamic_cast_next")
		context.dynamicTypeGuard(0, actual, next)
		a.aload(0)
		a.getfield(fieldValueClass, "value", "Ljava/lang/Object;")
		context.unbox(actual)
		if _, err := context.emitCastValue(actual, target, at); err != nil {
			return nil, err
		}
		returnPartialValue(a, target)
		a.setStack(nil)
		a.locals = append([]vinfo(nil), entry...)
		a.label(next)
	}
	a.ldcString("cannot cast dynamic value to " + dynamicScalarTag(target))
	context.emitStringRaise()
	method, err := a.finish(0x0009, "cast", methodDesc([]valType{fieldValueType(), fieldValueType()}, target))
	if err != nil {
		return nil, err
	}
	return (&classImage{name: class, super: "java/lang/Object", access: 0x0031, pool: pool, methods: []methodInfo{method}}).bytes(), nil
}
