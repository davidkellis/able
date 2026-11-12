package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) kernelConstructorParameters(call *ast.FunctionCall) ([]valType, bool) {
	if name, _, array := g.arrayFactory(call); array {
		if name == "with_capacity" {
			return []valType{integerType(32, false)}, true
		}
		return nil, true
	}
	if member, ok := call.Callee.(*ast.MemberAccessExpression); ok {
		if name, ok := member.Member.(*ast.Identifier); ok && name.Name == "new" {
			switch g.syncConstructorKind(member) {
			case kindChannel:
				return []valType{integerType(32, false)}, true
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
		return []valType{integerType(32, false), *value.elem}, true
	case "read_slot", "reserve":
		return []valType{integerType(32, false)}, true
	}
	return nil, false
}

// Kernel counts are signed i32 even though the JVM uses a long carrier.
// Expected context alone does not reject a concrete wider integer type.
func (g *gen) emitKernelArrayCount(argument ast.Expression) error {
	target := integerType(32, false)
	value, err := g.emitExpected(argument, target)
	if err != nil {
		return err
	}
	return g.coerce(value, target, argument)
}
