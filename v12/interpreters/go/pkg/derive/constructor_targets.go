package derive

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// ExpandConstructorTargets writes implementation headers that name a type
// constructor (§4.1.4) in one form: an alias is replaced by what it stands
// for (§4.7.4), and trailing `_` arguments, which mean the same as absent
// ones, are dropped. With `type SP = Pr String _`, `impl Sz A for SP` becomes
// `impl Sz A for Pr String`.
func ExpandConstructorTargets(module *ast.Module, packages map[string]*ast.Module) {
	if module == nil {
		return
	}
	lookup := packageLookup{packages: packages}
	e := &targetExpander{module: module, packages: packages,
		scope: moduleScope(module, lookup.importScope(module)), imported: map[string]importedType{}}
	for _, stmt := range module.Body {
		impl, ok := stmt.(*ast.ImplementationDefinition)
		if !ok || impl.TargetType == nil {
			continue
		}
		if expanded := e.constructor(impl.TargetType); expanded != nil {
			ast.SetSpan(expanded, impl.TargetType.Span())
			impl.TargetType = expanded
		}
	}
	module.Imports = append(module.Imports, e.imports...)
}

type importedType struct {
	declaration ast.Statement
	scope       Lookup
}

// targetExpander names the types an imported alias mentions through imports
// of its own, since the module itself may not import them.
type targetExpander struct {
	module   *ast.Module
	packages map[string]*ast.Module
	scope    Lookup
	imported map[string]importedType
	imports  []*ast.ImportStatement
}

func (e *targetExpander) find(name string) (ast.Statement, Lookup) {
	if typ, ok := e.imported[name]; ok {
		return typ.declaration, typ.scope
	}
	return e.scope(name)
}

// constructor returns target without aliases and trailing holes when it is a
// constructor that has any, and nil otherwise.
func (e *targetExpander) constructor(target ast.TypeExpression) ast.TypeExpression {
	expr := target
	expanded := map[ast.Statement]bool{}
	for {
		name, args := namedType(expr)
		if name == "" {
			return nil
		}
		declaration, scope := e.find(name)
		alias, ok := declaration.(*ast.TypeAliasDefinition)
		if ok && e.kernelNamesake(alias, scope) {
			alias, declaration, ok = nil, nil, false
		}
		if !ok {
			trimmed := args
			for len(trimmed) != 0 && isHole(trimmed[len(trimmed)-1]) {
				trimmed = trimmed[:len(trimmed)-1]
			}
			if expr == target && len(trimmed) == len(args) || !isConstructor(name, declaration, scope, args) {
				return nil
			}
			if len(trimmed) == 0 {
				return ast.Ty(name)
			}
			return ast.NewGenericTypeExpression(ast.Ty(name), trimmed)
		}
		if expanded[alias] || len(args) > len(alias.GenericParams) {
			return nil // the checker reports the alias or its use
		}
		expanded[alias] = true
		bindings := make(map[string]ast.TypeExpression, len(alias.GenericParams))
		for i, param := range alias.GenericParams {
			if i < len(args) {
				bindings[param.Name.Name] = args[i]
			} else {
				bindings[param.Name.Name] = ast.NewWildcardTypeExpression()
			}
		}
		body, ok := e.nameInModule(alias.TargetType, scope, bindings)
		if !ok {
			return nil
		}
		expr = substitute(body, bindings)
	}
}

// nameInModule rewrites the names of an alias body, which resolve in the
// alias's package, to names that resolve in this module.
func (e *targetExpander) nameInModule(body ast.TypeExpression, scope Lookup, params map[string]ast.TypeExpression) (ast.TypeExpression, bool) {
	renames := map[string]ast.TypeExpression{}
	ok := true
	ast.Walk(body, func(node ast.Node) bool {
		simple, named := node.(*ast.SimpleTypeExpression)
		if !named || simple.Name == nil || params[simple.Name.Name] != nil || scope == nil {
			return true
		}
		name := simple.Name.Name
		declaration, defining := scope(name)
		if declaration == nil {
			return true // a primitive or kernel name
		}
		if id, _ := typeDeclaration(declaration); id != nil && e.kernelType(declaration) {
			renames[name] = ast.Ty(id.Name) // in scope everywhere (§6.12.0)
			return true
		}
		if own, _ := e.find(name); own == declaration {
			return true
		}
		local := e.importType(declaration, defining)
		if local == "" {
			ok = false
			return false
		}
		renames[name] = ast.Ty(local)
		return true
	})
	return substitute(body, renames), ok
}

// kernelType reports a declaration of the kernel, whose names mean the same
// in every package: a package's own type of such a name has another identity.
func (e *targetExpander) kernelType(declaration ast.Statement) bool {
	kernel := e.packages["able.kernel"]
	if kernel == nil {
		return false
	}
	for _, stmt := range kernel.Body {
		if stmt == declaration {
			return true
		}
	}
	return false
}

// kernelNamesake reports an alias that gives a kernel type its own name again
// (`type Array T = KernelArray T`).
func (e *targetExpander) kernelNamesake(alias *ast.TypeAliasDefinition, scope Lookup) bool {
	name, _ := namedType(alias.TargetType)
	if name == "" || scope == nil {
		return false
	}
	declaration, _ := scope(name)
	id, _ := typeDeclaration(declaration)
	return id != nil && id.Name == alias.ID.Name && e.kernelType(declaration)
}

func (e *targetExpander) importType(declaration ast.Statement, scope Lookup) string {
	for local, typ := range e.imported {
		if typ.declaration == declaration {
			return local
		}
	}
	id, private := typeDeclaration(declaration)
	if id == nil || private {
		return ""
	}
	for owner, candidate := range e.packages {
		if candidate == nil || candidate == e.module {
			continue
		}
		for _, stmt := range candidate.Body {
			if stmt != declaration {
				continue
			}
			local := fmt.Sprintf("$target%d_%s", len(e.imported), id.Name)
			e.imported[local] = importedType{declaration, scope}
			var path []*ast.Identifier
			for _, part := range strings.Split(owner, ".") {
				path = append(path, ast.ID(part))
			}
			selector := ast.NewImportSelector(ast.ID(id.Name), ast.ID(local))
			e.imports = append(e.imports, ast.NewImportStatement(path, false, []*ast.ImportSelector{selector}, nil))
			return local
		}
	}
	return ""
}

func isHole(expr ast.TypeExpression) bool {
	if _, ok := expr.(*ast.WildcardTypeExpression); ok {
		return true
	}
	simple, ok := expr.(*ast.SimpleTypeExpression)
	return ok && simple.Name != nil && simple.Name.Name == "_"
}

// isConstructor reports that name applied to args leaves a parameter unbound.
func isConstructor(name string, declaration ast.Statement, scope Lookup, args []ast.TypeExpression) bool {
	for _, arg := range args {
		if isHole(arg) {
			return true
		}
	}
	arity := 0
	switch def := declaration.(type) {
	case *ast.StructDefinition:
		arity = len(def.GenericParams)
		if arity == 0 {
			arity = implicitArity(def, scope)
		}
	case *ast.UnionDefinition:
		arity = len(def.GenericParams)
	case nil:
		arity = kernelConstructorArity[name]
	}
	return len(args) < arity
}

// implicitArity counts the free type names in a struct's fields, which are
// its parameters when it writes none (§4.5.2).
func implicitArity(def *ast.StructDefinition, scope Lookup) int {
	if scope == nil {
		return 0
	}
	free := map[string]bool{}
	for _, field := range def.Fields {
		if field == nil || field.FieldType == nil {
			continue
		}
		ast.Walk(field.FieldType, func(node ast.Node) bool {
			if simple, ok := node.(*ast.SimpleTypeExpression); ok && simple.Name != nil && !knownTypeName(simple.Name.Name, scope) {
				free[simple.Name.Name] = true
			}
			return true
		})
	}
	return len(free)
}

// kernelConstructorArity covers the constructors in scope without an import.
var kernelConstructorArity = map[string]int{
	"Array": 1, "Channel": 1, "Future": 1, "Iterator": 1, "HashMap": 2,
}
