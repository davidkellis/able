package graal

import "able/interpreter-go/pkg/ast"

// Kernel slots use signed i32, including when reached through a bound callable.
// The buffer checks the index after ordinary argument evaluation/conversion.
func (g *gen) emitArraySlotMethod(obj valType, name string, args []ast.Expression, mem *ast.MemberAccessExpression) (valType, error) {
	count := 1
	if name == "write_slot" {
		count = 2
	}
	if len(args) != count {
		return valType{}, g.fail(mem, "%s expects %d arguments", name, count)
	}
	if err := g.emitKernelArrayCount(args[0]); err != nil {
		return valType{}, err
	}
	if name == "read_slot" {
		g.a.invoke(0xb6, obj.class, name, "(J)"+obj.elem.descriptor(), true)
		return *obj.elem, nil
	}
	value, err := g.emitExpected(args[1], *obj.elem)
	if err != nil {
		return valType{}, err
	}
	if err := g.coerce(value, *obj.elem, args[1]); err != nil {
		return valType{}, err
	}
	g.a.invoke(0xb6, obj.class, name, "(J"+obj.elem.descriptor()+")V", true)
	return valType{kind: kindVoid}, nil
}
