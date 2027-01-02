package derive

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// Hygiene of derive rules (§10.2.7). The methods a rule writes land in the
// package that derives, while each name in them means what it means where the
// rule stands. So every name that code brought from another package uses is
// imported here under a fresh one, `name$rule3`, and every local name of a
// rule becomes `name$rule`. `$` cannot occur in source: nothing here can
// capture such a name, nor be captured by it. shadow.SourceName undoes the
// marks for display.
const ruleMark = "$rule"

// packageSet gives the packages of a program, and the one being expanded.
type packageSet struct {
	packages map[string]*ast.Module
	module   *ast.Module
	aliases  map[string]string // "package\x00name" to the local name
	owners   map[ast.Statement]string
	written  int  // nodes that rules wrote
	probing  bool // the rules themselves are checked, for a member of unknown type
}

func newPackageSet(module *ast.Module, packages map[string]*ast.Module) *packageSet {
	return &packageSet{packages: packages, module: module, aliases: map[string]string{}}
}

// owner finds the package that declares a type.
func (set *packageSet) owner(declaration ast.Statement) (string, *ast.Module) {
	for _, statement := range set.module.Body {
		if statement == declaration {
			return "", set.module
		}
	}
	if set.owners == nil {
		set.owners = map[ast.Statement]string{}
		for name, module := range set.packages {
			if module == nil {
				continue
			}
			for _, statement := range module.Body {
				if id, _ := typeDeclaration(statement); id != nil {
					set.owners[statement] = name
				}
			}
		}
	}
	name, ok := set.owners[declaration]
	if !ok {
		return "", nil
	}
	return name, set.packages[name]
}

// importedName is what a name of some package's top level stands for: a
// declaration of a package, or (with no name) a package itself.
type importedName struct{ path, name string }

// localName returns the name that name, as written in the package owner, has
// in the module being expanded. It is the same for a name that the language
// supplies, and found is false for one that owner does not know.
func (set *packageSet) localName(owner string, module *ast.Module, name string) (local string, found bool) {
	if module == set.module {
		return name, set.declared(module, name) || knownName(name)
	}
	target, ok := set.resolve(owner, module, name)
	if !ok {
		return name, knownName(name)
	}
	if here, ok := set.resolve("", set.module, name); ok && here == target {
		return name, true
	}
	key := target.path + "\x00" + target.name
	if alias := set.aliases[key]; alias != "" {
		return alias, true
	}
	label := target.name
	if label == "" {
		label = name
	}
	alias := fmt.Sprintf("%s%s%d", label, ruleMark, len(set.aliases)+1)
	set.aliases[key] = alias
	statement := ast.NewImportStatement(packagePath(target.path), false, nil, ast.ID(alias))
	if target.name != "" {
		statement.Alias = nil
		statement.Selectors = []*ast.ImportSelector{ast.NewImportSelector(ast.ID(target.name), ast.ID(alias))}
	}
	statement.ForRule = true
	set.module.Imports = append(set.module.Imports, statement)
	return alias, true
}

// qualified is localName for a type name that may be qualified (`json.Value`).
func (set *packageSet) qualified(owner string, module *ast.Module, name string) (string, bool) {
	if qualifier, member, ok := strings.Cut(name, "."); ok {
		local, found := set.localName(owner, module, qualifier)
		return local + "." + member, found
	}
	return set.localName(owner, module, name)
}

// declared reports a name that the module declares or imports.
func (set *packageSet) declared(module *ast.Module, name string) bool {
	_, ok := set.resolve("", module, name)
	return ok
}

func (set *packageSet) resolve(owner string, module *ast.Module, name string) (importedName, bool) {
	if declaresName(module, name) {
		return importedName{owner, name}, true
	}
	for _, statement := range module.Imports {
		if statement == nil {
			continue
		}
		for _, selector := range statement.Selectors {
			local := selector.Name.Name
			if selector.Alias != nil {
				local = selector.Alias.Name
			}
			if local == name {
				return importedName{pathName(statement.PackagePath), selector.Name.Name}, true
			}
		}
		if len(statement.Selectors) == 0 && !statement.IsWildcard {
			local := statement.PackagePath[len(statement.PackagePath)-1].Name
			if statement.Alias != nil {
				local = statement.Alias.Name
			}
			if local == name {
				return importedName{pathName(statement.PackagePath), ""}, true
			}
		}
	}
	for _, statement := range module.Imports {
		if statement != nil && statement.IsWildcard && set.exports(pathName(statement.PackagePath), name, map[string]bool{}) {
			return importedName{pathName(statement.PackagePath), name}, true
		}
	}
	const kernel = "able.kernel" // in scope everywhere
	if set.exports(kernel, name, map[string]bool{}) {
		return importedName{kernel, name}, true
	}
	return importedName{}, false
}

func (set *packageSet) exports(path, name string, visiting map[string]bool) bool {
	module := set.packages[path]
	if module == nil || visiting[path] {
		return false
	}
	visiting[path] = true
	if declaresPublicName(module, name) {
		return true
	}
	for _, export := range module.Exports {
		if export == nil {
			continue
		}
		if export.IsWildcard && set.exports(pathName(export.PackagePath), name, visiting) || export.Name != nil && export.Name.Name == name {
			return true
		}
	}
	return false
}

// DeclaresName reports a name of a package's own top level, private or not.
func DeclaresName(module *ast.Module, name string) bool {
	return module != nil && declaresName(module, name)
}

func declaresName(module *ast.Module, name string) bool {
	found := false
	eachDeclaration(module, func(declared string, _ bool) { found = found || declared == name })
	return found
}

func declaresPublicName(module *ast.Module, name string) bool {
	found := false
	eachDeclaration(module, func(declared string, private bool) { found = found || declared == name && !private })
	return found
}

// eachDeclaration visits the names of a package's top level. Methods with a
// receiver are among them: they are callable as functions.
func eachDeclaration(module *ast.Module, visit func(name string, private bool)) {
	for _, statement := range module.Body {
		if id, private := typeDeclaration(statement); id != nil {
			visit(id.Name, private)
			continue
		}
		switch n := statement.(type) {
		case *ast.FunctionDefinition:
			if n.ID != nil {
				visit(n.ID.Name, n.IsPrivate)
			}
		case *ast.ExternFunctionBody:
			if n.Signature != nil && n.Signature.ID != nil {
				visit(n.Signature.ID.Name, n.Signature.IsPrivate)
			}
		case *ast.ImplementationDefinition:
			if n.ImplName != nil {
				visit(n.ImplName.Name, n.IsPrivate)
			}
		case *ast.MethodsDefinition:
			for _, method := range n.Definitions {
				if method != nil && method.ID != nil && hasReceiver(method) {
					visit(method.ID.Name, method.IsPrivate)
				}
			}
		case *ast.AssignmentExpression:
			for _, name := range boundNames(n.Left) {
				visit(name, n.IsPrivate)
			}
		}
	}
}

// hasReceiver reports a method whose first parameter is the implementing
// value.
func hasReceiver(method *ast.FunctionDefinition) bool {
	if method.IsMethodShorthand {
		return true
	}
	if len(method.Params) == 0 || method.Params[0] == nil {
		return false
	}
	switch typ := method.Params[0].ParamType.(type) {
	case nil:
		id, ok := method.Params[0].Name.(*ast.Identifier)
		return ok && id.Name == "self"
	case *ast.SimpleTypeExpression:
		return typ.Name != nil && typ.Name.Name == "Self"
	}
	return false
}

// boundNames lists the names a pattern or assignment target can bind.
func boundNames(target ast.Node) []string {
	var names []string
	switch p := target.(type) {
	case *ast.Identifier:
		if p != nil {
			names = append(names, p.Name)
		}
	case *ast.TypedPattern:
		names = boundNames(p.Pattern)
	case *ast.ArrayPattern:
		for _, element := range p.Elements {
			names = append(names, boundNames(element)...)
		}
		if p.RestPattern != nil {
			names = append(names, boundNames(p.RestPattern)...)
		}
	case *ast.StructPattern:
		for _, field := range p.Fields {
			if field.Pattern != nil {
				names = append(names, boundNames(field.Pattern)...)
			}
			if field.Binding != nil {
				names = append(names, field.Binding.Name)
			}
			if field.Pattern == nil && field.Binding == nil && field.FieldName != nil {
				names = append(names, field.FieldName.Name)
			}
		}
	}
	return names
}

// knownName reports a type that needs no declaration.
func knownName(name string) bool {
	switch name {
	case "Self", "_", "Iterator":
		return true
	}
	return knownTypeName(name, func(string) (ast.Statement, Lookup) { return nil, nil })
}

func packagePath(name string) []*ast.Identifier {
	var path []*ast.Identifier
	for _, part := range strings.Split(name, ".") {
		path = append(path, ast.ID(part))
	}
	return path
}

// typeOf rewrites a type written in the package owner to names of the module
// being expanded. The names in keep stay: they are bound otherwise.
func (set *packageSet) typeOf(owner string, module *ast.Module, typ ast.TypeExpression, keep map[string]bool) ast.TypeExpression {
	if module == set.module || module == nil {
		return typ
	}
	typ = ast.Copy(typ)
	ast.Walk(typ, func(node ast.Node) bool {
		if simple, ok := node.(*ast.SimpleTypeExpression); ok && simple.Name != nil && !keep[simple.Name.Name] {
			simple.Name.Name, _ = set.qualified(owner, module, simple.Name.Name)
		}
		return true
	})
	return typ
}
