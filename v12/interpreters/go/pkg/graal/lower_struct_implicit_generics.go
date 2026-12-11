package graal

import "able/interpreter-go/pkg/ast"

// A struct declared without a generic parameter list takes one parameter per
// free type name in its field types and where clause, in order of first
// appearance (spec 4.5.2, 7.1.5): `struct Box { value: T }` is
// `struct Box T { value: T }`. The typechecker applies the same rule.

// moduleTypeNames lists the type names a module declares or imports by name.
func moduleTypeNames(module *ast.Module) map[string]bool {
	names := map[string]bool{}
	if module == nil {
		return names
	}
	for _, stmt := range module.Body {
		switch def := stmt.(type) {
		case *ast.StructDefinition:
			if def.ID != nil {
				names[def.ID.Name] = true
			}
		case *ast.UnionDefinition:
			if def.ID != nil {
				names[def.ID.Name] = true
			}
		case *ast.InterfaceDefinition:
			if def.ID != nil {
				names[def.ID.Name] = true
			}
		case *ast.TypeAliasDefinition:
			if def.ID != nil {
				names[def.ID.Name] = true
			}
		case *ast.ImportStatement:
			for _, selector := range def.Selectors {
				if selector == nil {
					continue
				}
				if selector.Alias != nil {
					names[selector.Alias.Name] = true
				} else if selector.Name != nil {
					names[selector.Name.Name] = true
				}
			}
		}
	}
	return names
}

func inferStructFreeGenerics(def *ast.StructDefinition, declared map[string]bool, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) {
	if def == nil || len(def.GenericParams) > 0 {
		return
	}
	known := map[string]bool{}
	var inferred []*ast.GenericParameter
	var visit func(ast.TypeExpression)
	visit = func(t ast.TypeExpression) {
		switch n := t.(type) {
		case *ast.SimpleTypeExpression:
			if n == nil || n.Name == nil {
				return
			}
			name := n.Name.Name
			if name == "" || name == "_" || known[name] || declared[name] || typeNameInScope(name, structs, ifaces) {
				return
			}
			for _, r := range name {
				if r == '.' {
					return
				}
			}
			known[name] = true
			inferred = append(inferred, ast.NewGenericParameter(ast.NewIdentifier(name), nil))
		case *ast.GenericTypeExpression:
			if n == nil {
				return
			}
			visit(n.Base)
			for _, arg := range n.Arguments {
				visit(arg)
			}
		case *ast.FunctionTypeExpression:
			if n == nil {
				return
			}
			for _, param := range n.ParamTypes {
				visit(param)
			}
			visit(n.ReturnType)
		case *ast.NullableTypeExpression:
			if n != nil {
				visit(n.InnerType)
			}
		case *ast.ResultTypeExpression:
			if n != nil {
				visit(n.InnerType)
			}
		case *ast.UnionTypeExpression:
			if n == nil {
				return
			}
			for _, member := range n.Members {
				visit(member)
			}
		}
	}
	for _, field := range def.Fields {
		if field != nil {
			visit(field.FieldType)
		}
	}
	for _, clause := range def.WhereClause {
		if clause != nil {
			visit(clause.TypeParam)
		}
	}
	if len(inferred) == 0 {
		return
	}
	def.GenericParams = inferred
}

// languageTypeNames are the language-owned types every module sees, which
// addBuiltinErrors and its helpers declare after a module's own structs.
var languageTypeNames = map[string]bool{
	"FutureStatus": true, "FutureError": true, "DivisionByZeroError": true, "MatchError": true,
	"PatternMismatchError": true, "ShiftOutOfRangeError": true, "OverflowError": true,
	"NegativeExponentError": true, "UnwrapError": true, "DivMod": true, "IndexError": true,
	"RangeError": true, "ParseError": true, "Span": true,
}

// typeNameInScope reports whether name already names a type where the struct
// is declared: a builtin or kernel type (the sync errors such as FutureError
// included), or a type the module's imports, of any form, bring into scope.
// Only a name that resolves to no type is a free parameter.
func typeNameInScope(name string, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) bool {
	if knownTypeName(name, structs, ifaces) {
		return true
	}
	if languageTypeNames[name] {
		return true
	}
	for _, kernel := range append(append([]string(nil), syncErrorNames...), futureStatusNames...) {
		if name == kernel {
			return true
		}
	}
	_, err := resolveTypeEnv(ast.Ty(name), structs, ifaces, nil)
	return err == nil
}
