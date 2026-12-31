package typechecker

import (
	"fmt"
	"slices"
	"strings"

	"able/interpreter-go/internal/spelling"
	"able/interpreter-go/pkg/ast"
)

// builtinTypeNames resolve without a declaration (resolveTypeReference).
var builtinTypeNames = map[string]bool{
	"IoHandle": true, "ProcHandle": true, "bool": true, "string": true, "String": true,
	"char": true, "nil": true, "void": true, "Self": true, "_": true, "Error": true,
	"i8": true, "i16": true, "i32": true, "i64": true, "i128": true, "isize": true,
	"u8": true, "u16": true, "u32": true, "u64": true, "u128": true, "usize": true,
	"f32": true, "f64": true,
}

// A name that no type in scope has is an error (spec 7.1.5), except for a free
// name of the short form in a declaration that infers its type parameters.
// Both resolvers of type expressions, the one for declarations and the one for
// bodies, report it where they find that the name means nothing. A type
// expression is resolved more than once and in several environments; the first
// report is kept.

// typeParameterOwner says how the declaration being resolved declares a type
// parameter: "fn f<%s>(...)".
type typeParameterOwner string

func functionParameterOwner(name *ast.Identifier) typeParameterOwner {
	if name == nil {
		return "fn<%s>(...)"
	}
	return typeParameterOwner("fn " + name.Name + "<%s>(...)")
}

func nominalParameterOwner(keyword string, name *ast.Identifier, params []*ast.GenericParameter, rest string) typeParameterOwner {
	declared := keyword + " " + name.Name
	for _, param := range params {
		if param != nil && param.Name != nil {
			declared += " " + param.Name.Name
		}
	}
	return typeParameterOwner(declared + " %s " + rest)
}

// declaringParameters sets the owner until the returned function is called.
func (c *Checker) declaringParameters(owner typeParameterOwner) func() {
	outer := c.parameterOwner
	c.parameterOwner = owner
	return func() { c.parameterOwner = outer }
}

func unknownTypeMessage(env *Environment, params []string, name string, owner typeParameterOwner) string {
	if dot := strings.LastIndexByte(name, '.'); dot > 0 {
		if declared, ok := env.Lookup(name[:dot]); ok {
			if pkg, ok := declared.(PackageType); ok {
				return "typechecker: " + missingPackageSymbol(pkg, name[dot+1:], "type")
			}
		}
		return fmt.Sprintf("typechecker: unknown package '%s' in %s: import it first", name[:dot], name)
	}
	if strings.HasPrefix(name, "(") {
		if strings.Contains(name, ",") {
			return fmt.Sprintf("typechecker: %s is no type; declare a struct, or use `Pair A B` for two values", name)
		}
		return fmt.Sprintf("typechecker: %s is no type; the type without a value is `void`", name)
	}
	message := fmt.Sprintf("typechecker: unknown type '%s'", name)
	if hint := packageHint(env, name); hint != "" {
		return message + hint
	}
	if similar := similarTypeNames(env, params, name); len(similar) != 0 {
		return message + "; did you mean " + strings.Join(similar, ", ") + "?"
	}
	if owner == "" {
		if first := name[0]; first >= 'a' && first <= 'z' {
			return message + "; declare or import it, or write `field::" + name + "` in a pattern to bind a field under another name"
		}
		return message + "; declare or import it"
	}
	return message + "; declare or import it, or declare a type parameter: " + fmt.Sprintf(string(owner), name)
}

// similarTypeNames lists the types in scope that name may be a misspelling of,
// or nothing when there are too many to help.
func similarTypeNames(env *Environment, params []string, name string) []string {
	if ast.IsTypeParameterName(name) {
		return nil
	}
	found := map[string]bool{}
	note := func(candidate string) {
		if candidate != "string" && candidate != "_" && candidate != "isize" && candidate != "usize" && spelling.Similar(name, candidate) {
			found[candidate] = true
		}
	}
	for builtin := range builtinTypeNames {
		note(builtin)
	}
	for _, param := range params {
		note(param)
	}
	env.ForEach(func(candidate string, typ Type) {
		if declaresType(env, candidate, typ) {
			note(candidate)
		}
	})
	if len(found) > 4 {
		return nil
	}
	names := make([]string, 0, len(found))
	for candidate := range found {
		names = append(names, candidate)
	}
	slices.Sort(names)
	return names
}

// similarInterfaceNote is an addition to a message about an unknown interface.
func similarInterfaceNote(env *Environment, name string) string {
	if hint := packageHint(env, name); hint != "" {
		return hint
	}
	var similar []string
	for _, candidate := range similarTypeNames(env, nil, name) {
		typ, _ := env.Lookup(candidate)
		if _, _, ok := resolveInterfaceDecl(typ, nil); ok {
			similar = append(similar, candidate)
		}
	}
	if len(similar) == 0 {
		return ""
	}
	return "; did you mean " + strings.Join(similar, ", ") + "?"
}

// declaresType tells a type in scope from a function, a package or a variable
// of that name.
func declaresType(env *Environment, name string, typ Type) bool {
	switch typ.(type) {
	case FunctionType, FunctionOverloadType, PackageType:
		return false
	case IntegerType, FloatType, PrimitiveType, StructInstanceType, ArrayType, NullableType:
		return strings.ContainsRune(name, '.') || env.isTypeNamespace(name)
	}
	return true
}

// constraintInterface is the name of the interface a constraint requires. An
// unknown one is reported with the constraint.
func constraintInterface(expr ast.TypeExpression) *ast.SimpleTypeExpression {
	if applied, ok := expr.(*ast.GenericTypeExpression); ok {
		expr = applied.Base
	}
	simple, _ := expr.(*ast.SimpleTypeExpression)
	return simple
}

// unknownTypeName is the type of a name that resolveTypeExpression cannot
// resolve.
func (c *declarationCollector) unknownTypeName(expr *ast.SimpleTypeExpression, scope map[string]Type) Type {
	name := expr.Name.Name
	if c.typeNameKnown(name) || c.constraintNames[expr] {
		return StructType{StructName: name}
	}
	if !c.unknownTypes[expr] {
		if c.unknownTypes == nil {
			c.unknownTypes = map[*ast.SimpleTypeExpression]bool{}
		}
		c.unknownTypes[expr] = true
		c.diags = append(c.diags, Diagnostic{Message: unknownTypeMessage(c.env, sortedNames(scope), name, c.parameterOwner), Node: expr})
		if scope != nil {
			scope[name] = UnknownType{} // reported once in a declaration
		}
	}
	return UnknownType{}
}

func (c *declarationCollector) typeNameKnown(name string) bool {
	if name == "" || builtinTypeNames[name] || c.importedName != nil && c.importedName(name) {
		return true
	}
	_, builtin := builtinTypeArgumentArity[name]
	_, declared := c.localTypeNames[name]
	return builtin || declared
}

// resolveConstraint resolves the interface of a constraint.
func (c *declarationCollector) resolveConstraint(expr ast.TypeExpression, scope map[string]Type) Type {
	if name := constraintInterface(expr); name != nil {
		if c.constraintNames == nil {
			c.constraintNames = map[*ast.SimpleTypeExpression]bool{}
		}
		c.constraintNames[name] = true
	}
	return c.resolveTypeExpressionWithOptions(expr, scope, typeResolutionOptions{skipArityCheck: true})
}

// unknownTypeName is the type of a name that resolveTypeReference cannot
// resolve.
func (c *Checker) unknownTypeName(expr *ast.SimpleTypeExpression) Type {
	name := expr.Name.Name
	_, builtin := builtinTypeArgumentArity[name]
	if name == "" || builtin || builtinTypeNames[name] || c.bodySelf.named(name) || c.importedName != nil && c.importedName(name) || c.constraintNames[expr] || c.foreignTypes {
		return StructType{StructName: name}
	}
	if !c.unknownTypes[expr] {
		if c.unknownTypes == nil {
			c.unknownTypes = map[*ast.SimpleTypeExpression]bool{}
		}
		c.unknownTypes[expr] = true
		env := c.global
		for _, frame := range c.blockImports {
			for _, names := range frame.names {
				env = joinedEnvironment(env, names)
			}
		}
		var params []string
		for _, scope := range c.constraintStack {
			params = append(params, sortedNames(scope)...)
		}
		c.addDiagnostic(Diagnostic{Message: unknownTypeMessage(env, params, name, c.parameterOwner), Node: expr})
	}
	return UnknownType{}
}

// resolveForeignType resolves a type of the declaration of a called method. Its
// names need not mean anything where the call stands.
func (c *Checker) resolveForeignType(expr ast.TypeExpression) Type {
	outer := c.foreignTypes
	c.foreignTypes = true
	defer func() { c.foreignTypes = outer }()
	return c.resolveTypeReference(expr)
}

// joinedEnvironment sees the names of inner before those of outer.
func joinedEnvironment(outer, inner *Environment) *Environment {
	joined := NewEnvironment(outer)
	inner.ForEach(func(name string, typ Type) {
		joined.Define(name, typ)
		joined.typeNamespaces[name] = inner.isTypeNamespace(name)
	})
	return joined
}

// declaresTypeHere is declaresType for a name lookupTypeName found.
func (c *Checker) declaresTypeHere(name string, typ Type) bool {
	for i := len(c.blockImports) - 1; i >= 0; i-- {
		for _, names := range c.blockImports[i].names {
			if _, found := names.Lookup(name); found {
				return declaresType(names, name, typ)
			}
		}
	}
	return declaresType(c.global, name, typ)
}

func (c *Checker) resolveConstraint(expr ast.TypeExpression) Type {
	if name := constraintInterface(expr); name != nil {
		if c.constraintNames == nil {
			c.constraintNames = map[*ast.SimpleTypeExpression]bool{}
		}
		c.constraintNames[name] = true
	}
	return c.resolveTypeReference(expr)
}
