package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) kernelConstructorParameters(call *ast.FunctionCall) ([]valType, bool) {
	if name, _, array := g.arrayFactory(call); array {
		if name == "with_capacity" {
			return []valType{sizeType()}, true
		}
		return nil, true
	}
	if member, ok := call.Callee.(*ast.MemberAccessExpression); ok {
		if name, ok := member.Member.(*ast.Identifier); ok && name.Name == "new" {
			switch g.syncConstructorKind(member) {
			case kindChannel:
				return []valType{sizeType()}, true
			case kindMutex:
				return nil, true
			}
		}
	}
	return nil, false
}

// Native kernel Array entries need the same argument contexts during scanning
// as their typed emitters. Ordinary nominal receivers use callable signatures.
func kernelArrayWriteParameters(value valType, name string) ([]valType, bool) {
	if value.kind != kindArray || value.elem == nil {
		return nil, false
	}
	switch name {
	case "push":
		return []valType{*value.elem}, true
	case "set", "write_slot":
		return []valType{sizeType(), *value.elem}, true
	case "read_slot", "reserve":
		return []valType{sizeType()}, true
	}
	return nil, false
}

// Expected context alone does not reject a concrete integer type that does not
// widen to i64.
func (g *gen) emitKernelArrayCount(argument ast.Expression) error {
	target := sizeType()
	value, err := g.emitExpected(argument, target)
	if err != nil {
		return err
	}
	return g.coerce(value, target, argument)
}
