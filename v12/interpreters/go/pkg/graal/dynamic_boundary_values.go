package graal

import (
	"crypto/sha256"
	"fmt"
	"math/big"

	"able/interpreter-go/pkg/ast"
)

// Syntactic unsuffixed literals retain contextual adoption, including a block's
// final expression. Stored integers retain their ordinary concrete widths.
func (g *gen) emitBoundaryValue(expr ast.Expression) error {
	if block, ok := expr.(*ast.BlockExpression); ok && boundaryIntegerLiteral(block) != nil {
		return g.emitBoundaryIntegerBlock(block)
	}
	value := integerLiteralValue(expr)
	if value == nil || !untypedInteger(expr) {
		got, err := g.emitExpectedRaw(expr, fieldValueType())
		if err != nil {
			return err
		}
		return g.emitSemanticValue(got)
	}
	if !integerFits(value, integerType(128, value.Sign() >= 0)) {
		return g.fail(expr, "integer literal is outside the supported integer range")
	}
	if err := ensureSemanticOwner(); err != nil {
		return err
	}
	sum := sha256.Sum256([]byte(value.String()))
	class := fmt.Sprintf("able/prog/BoundaryInteger_%x", sum[:12])
	found := false
	for _, known := range lambdaClasses {
		found = found || known.name == class
	}
	if !found {
		pool := newConstPool()
		a := newAssembler(pool)
		a.lconst(new(big.Int).Rsh(new(big.Int).Set(value), 64).Int64())
		a.lconst(value.Int64())
		a.iconst(boolInt(value.Sign() < 0))
		a.getstatic(semanticOwnerClass, "INSTANCE", "L"+semanticOwnerClass+";")
		a.invoke(0xb8, "able/prog/IntegerLiterals", "create", "(JJZL"+nominalFieldsClass+";)"+fieldValueType().descriptor(), false)
		a.putstatic(class, "VALUE", fieldValueType().descriptor())
		a.retV()
		init, err := a.finish(0x0008, "<clinit>", "()V")
		if err != nil {
			return err
		}
		body := (&classImage{name: class, super: "java/lang/Object", access: 0x0031, pool: pool,
			methods: []methodInfo{init}, fields: []fieldInfo{{access: 0x0019, name: "VALUE", desc: fieldValueType().descriptor()}}}).bytes()
		lambdaClasses = append(lambdaClasses, namedBytes{name: class, body: body})
	}
	g.a.getstatic(class, "VALUE", fieldValueType().descriptor())
	return nil
}

func (g *gen) adoptBoundaryInteger(want valType) {
	g.adoptBoundaryIntegerWith(want, "adopt")
}

func (g *gen) adoptBoundaryIntegerWith(want valType, method string) {
	typ, contextual := contextualNumericLiteralType(want)
	if !contextual || typ.character {
		typ = integerType(32, false)
	}
	g.a.ldcString(typeIdentity(typ))
	g.a.iconst(typ.bits())
	g.a.iconst(boolInt(typ.unsigned))
	g.a.iconst(fieldValueKind(typ))
	g.a.invoke(0xb8, "able/prog/IntegerLiterals", method, "("+fieldValueType().descriptor()+"Ljava/lang/String;IZI)"+fieldValueType().descriptor(), false)
}
