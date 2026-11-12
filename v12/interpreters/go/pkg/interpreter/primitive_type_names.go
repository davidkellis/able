package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

// initPrimitiveTypeNames binds each primitive type name as a type reference,
// so static methods from implementations are callable on it
// (`i32.default()`, `f64.zero()`, spec 10.3.2). Local bindings shadow them.
func (i *Interpreter) initPrimitiveTypeNames() {
	for _, name := range []string{"i8", "i16", "i32", "i64", "i128", "u8", "u16", "u32", "u64", "u128", "f32", "f64", "bool", "char", "String"} {
		if i.global.HasInCurrentScope(name) {
			continue
		}
		i.global.Define(name, runtime.TypeRefValue{TypeName: name, Type: ast.Ty(name)})
	}
}
