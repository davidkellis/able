package typechecker

import "able/interpreter-go/pkg/ast"

// checkMainSignatures enforces spec §15.2: a top-level public `main` takes no
// parameters and is not generic, and its return type is omitted, `void`,
// `i32`, `!void` or `!i32`, however they are spelled (an alias, `Result i32`).
func (c *Checker) checkMainSignatures(module *ast.Module) []Diagnostic {
	var diags []Diagnostic
	for _, stmt := range module.Body {
		fn, ok := stmt.(*ast.FunctionDefinition)
		if !ok || !isEntryMain(fn) {
			continue
		}
		if len(fn.Params) != 0 || len(fn.GenericParams) != 0 || !c.mainReturnTypeAllowed(fn.ReturnType) {
			diags = append(diags, Diagnostic{
				Message: "typechecker: main must take no parameters, have no type parameters, and return void, i32, !void or !i32",
				Node:    fn,
			})
		}
	}
	return diags
}

// checkPrivateMain reports a program whose main is private (spec §15.5).
func checkPrivateMain(module *ast.Module) []Diagnostic {
	if definesEntryMain(module) {
		return nil
	}
	for _, stmt := range module.Body {
		if fn, ok := stmt.(*ast.FunctionDefinition); ok && fn.ID != nil && fn.ID.Name == "main" && fn.IsPrivate {
			return []Diagnostic{{Message: "typechecker: main must not be private: it is the program's entry point", Node: fn}}
		}
	}
	return nil
}

// isEntryMain reports whether a top-level definition is a program entry point.
func isEntryMain(fn *ast.FunctionDefinition) bool {
	return fn != nil && fn.ID != nil && fn.ID.Name == "main" && !fn.IsPrivate
}

func (c *Checker) mainReturnTypeAllowed(expr ast.TypeExpression) bool {
	if expr == nil {
		return true
	}
	typ := expandAliasForUnion(c.resolveTypeReference(expr))
	if success, ok := resultSuccessType(typ); ok {
		typ = expandAliasForUnion(success)
	}
	suffix, integer := integerSuffixForType(normalizeSpecialType(typ))
	return isVoidType(typ) || integer && suffix == "i32"
}

// MainDeclaresResult reports whether main's declared return type gives its
// result a meaning for the exit code (spec §15.2): `i32`, `!i32` or `!void`.
// An omitted or `void` return type discards the value of the body's last
// expression, as in any void function.
func MainDeclaresResult(def *ast.FunctionDefinition) bool {
	if def == nil || def.ReturnType == nil {
		return false
	}
	expr := def.ReturnType
	if result, ok := expr.(*ast.ResultTypeExpression); ok && result != nil {
		return true
	}
	simple, ok := expr.(*ast.SimpleTypeExpression)
	return ok && simple != nil && simple.Name != nil && simple.Name.Name == "i32"
}
