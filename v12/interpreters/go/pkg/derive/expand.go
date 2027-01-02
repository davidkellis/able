// Package derive expands derived methods into ordinary Able implementations.
package derive

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// Lookup finds a visible declaration and the scope in which it was defined.
type Lookup func(name string) (declaration ast.Statement, definingScope Lookup)

// Expand fills the methods of every derive declaration in the module.
func Expand(module *ast.Module, outer Lookup, origins map[ast.Node]string) error {
	var kernel Lookup
	if outer != nil {
		kernel = func(name string) (ast.Statement, Lookup) { return outer("able.kernel." + name) }
	}
	if module == nil {
		return nil
	}
	return expand(newPackageSet(module, nil), outer, kernel, origins, nil, map[string]bool{})
}

// located adds the place of a node to an error about it.
func located(origins map[ast.Node]string, node ast.Node, err error) error {
	if path := origins[node]; path != "" {
		start := node.Span().Start
		return fmt.Errorf("typechecker: %s:%d:%d %w", path, start.Line, start.Column, err)
	}
	return err
}

func expand(set *packageSet, outer, kernel Lookup, origins map[ast.Node]string, importedConstructor func(*ast.StructDefinition) string, kernelNames map[string]bool) error {
	module := set.module
	if rule, err := checkRules(module); err != nil {
		return located(origins, rule, err)
	}
	if place, err := set.tryRules(); err != nil {
		if origins[place] == "" && len(moduleRules(module)) != 0 {
			origins = map[ast.Node]string{place: origins[moduleRules(module)[0]]}
		}
		return located(origins, place, err)
	}
	if len(kernelNames) == 0 && !hasDerives(module) {
		return nil
	}
	lookup := moduleScope(module, outer)
	body := make([]ast.Statement, 0, len(module.Body))
	defaultHelperAdded := false
	for _, statement := range module.Body {
		impl, ok := statement.(*ast.ImplementationDefinition)
		if !ok || !undone(impl) {
			body = append(body, statement)
			continue
		}
		if impl.InterfaceName == nil {
			return fmt.Errorf("derive requires an interface name")
		}
		expanded := *impl
		recipe := findRecipe(impl.InterfaceName.Name, lookup, kernel)
		if iface := derivedInterface(impl.InterfaceName.Name, lookup); recipe == "" && iface != nil {
			if err := set.applyRule(&expanded, iface, lookup, importedConstructor); err != nil {
				return located(origins, impl, err)
			}
			markGenerated(&expanded, origins[impl], origins, func(ast.Node) ast.Span {
				// Facts of the checker are found by position: each node has its own.
				set.written++
				span := impl.Span()
				span.End.Column += set.written
				return span
			})
			body = append(body, &expanded)
			continue
		}
		skip, err := set.expandOne(&expanded, recipe, module.Body, lookup, importedConstructor)
		if err != nil {
			return located(origins, impl, err)
		}
		if skip {
			continue
		}
		kernelNames[recipe] = true
		if recipe == "Ord" || recipe == "PartialOrd" {
			kernelNames["Ordering"], kernelNames["Equal"] = true, true
		}
		if recipe == "Hash" {
			kernelNames["Hasher"] = true
		}
		if !defaultHelperAdded && recipe == "Default" {
			helper := defaultHelper()
			ast.SetSpan(helper, impl.Span())
			body = append(body, helper)
			defaultHelperAdded = true
		}
		if origins != nil && origins[impl] != "" {
			origins[&expanded] = origins[impl]
		}
		for _, method := range expanded.Definitions {
			ast.SetSpan(method, impl.Span())
			if origins != nil && origins[impl] != "" {
				origins[method] = origins[impl]
			}
		}
		body = append(body, &expanded)
	}
	module.Body = body
	var selectors []*ast.ImportSelector
	for _, name := range []string{"PartialEq", "Eq", "Hash", "Clone", "Default", "PartialOrd", "Ord", "Hasher", "Ordering", "Equal"} {
		if kernelNames[name] {
			selectors = append(selectors, ast.NewImportSelector(ast.ID(name), ast.ID(kernelName(name))))
		}
	}
	if len(selectors) != 0 {
		module.Imports = append(module.Imports, ast.NewImportStatement([]*ast.Identifier{ast.ID("able"), ast.ID("kernel")}, false, selectors, nil))
	}
	return nil
}

// markGenerated says where the code a rule wrote stands in the source.
func markGenerated(written *ast.ImplementationDefinition, path string, origins map[ast.Node]string, place func(ast.Node) ast.Span) {
	note := func(node ast.Node) {
		if origins != nil && path != "" {
			origins[node] = path
		}
	}
	note(written)
	for _, method := range written.Definitions {
		ast.Walk(method, func(node ast.Node) bool {
			ast.SetSpan(node, place(node))
			note(node)
			return true
		})
	}
}

func hasDerives(module *ast.Module) bool {
	for _, statement := range module.Body {
		if impl, ok := statement.(*ast.ImplementationDefinition); ok && undone(impl) {
			return true
		}
	}
	return false
}

// undone reports a derive that still has to be expanded.
func undone(impl *ast.ImplementationDefinition) bool {
	return impl.Derived && len(impl.Definitions) == 0 && impl.DerivedRule == ""
}

// IsGeneratedDeclaration identifies helpers rebuilt from the derive source.
func IsGeneratedDeclaration(node ast.Node) bool {
	switch declaration := node.(type) {
	case *ast.FunctionDefinition:
		return declaration.ID != nil && declaration.ID.Name == defaultHelperName
	case *ast.ImplementationDefinition:
		return declaration.InterfaceName != nil && strings.HasPrefix(declaration.InterfaceName.Name, "$derive")
	case *ast.ImportStatement:
		if declaration.ForRule {
			return true
		}
		return len(declaration.Selectors) > 0 && declaration.Selectors[0].Alias != nil &&
			strings.HasPrefix(declaration.Selectors[0].Alias.Name, "$derive")
	default:
		return false
	}
}

func moduleScope(module *ast.Module, outer Lookup) Lookup {
	var lookup Lookup
	lookup = func(name string) (ast.Statement, Lookup) {
		for _, statement := range module.Body {
			id, _ := typeDeclaration(statement)
			if id != nil && id.Name == name {
				return statement, lookup
			}
		}
		if outer != nil {
			return outer(name)
		}
		return nil, nil
	}
	return lookup
}

func typeDeclaration(stmt ast.Statement) (*ast.Identifier, bool) {
	switch decl := stmt.(type) {
	case *ast.StructDefinition:
		return decl.ID, decl.IsPrivate
	case *ast.UnionDefinition:
		return decl.ID, decl.IsPrivate
	case *ast.TypeAliasDefinition:
		return decl.ID, decl.IsPrivate
	case *ast.InterfaceDefinition:
		return decl.ID, decl.IsPrivate
	default:
		return nil, false
	}
}

func (set *packageSet) expandOne(impl *ast.ImplementationDefinition, recipe string, statements []ast.Statement, lookup Lookup, importedConstructor func(*ast.StructDefinition) string) (bool, error) {
	name := impl.InterfaceName.Name
	switch recipe {
	case "PartialEq", "Eq", "Hash", "Clone", "Default", "PartialOrd", "Ord":
	default:
		if err := set.unknownQualified(name); err != nil {
			return false, err
		}
		return false, noRuleError(name, nil, "")
	}
	if len(impl.InterfaceArgs) != 0 {
		return false, fmt.Errorf("derive %s takes no type arguments", name)
	}
	if impl.KindField != nil || len(impl.MemberNames) != 0 {
		return false, fmt.Errorf("derive %s writes no names, so it takes neither names in braces nor `with field`", name)
	}
	target, targetArgs, err := resolveTarget(impl.TargetType, lookup, nil)
	if err != nil {
		return false, err
	}
	label := ast.TypeLabel(impl.TargetType)
	if RedundantBaseDerive(impl, statements) {
		return true, nil
	}
	uses := []ast.TypeExpression{}
	switch decl := target.(type) {
	case *ast.StructDefinition:
		if isPrimitiveType(decl.ID.Name) || decl.ID.Name == "Array" {
			return false, fmt.Errorf("derive needs a struct or union type: %s", label)
		}
		if decl.Kind == ast.StructKindSingleton && impl.ImplName == nil && (recipe == "PartialEq" || recipe == "Eq" || recipe == "Hash") {
			return false, builtinDeriveError(label, recipe)
		}
		types, err := set.structFields(decl, targetArgs, label)
		if err != nil {
			return false, err
		}
		for index, field := range decl.Fields {
			typ := types[index]
			uses = append(uses, typ)
			name := fmt.Sprint(index)
			if field.Name != nil {
				name = field.Name.Name
			}
			impl.DerivedFields = append(impl.DerivedFields, ast.DerivedField{Name: name, Type: typ})
		}
		construction := impl.TargetType
		if recipe == "Clone" || recipe == "Default" {
			construction = structConstructor(impl.TargetType, decl, targetArgs, lookup, importedConstructor)
		}
		impl.Definitions = structMethods(construction, recipe, decl, uses, lookup)
	case *ast.UnionDefinition:
		switch recipe {
		case "Default", "PartialOrd", "Ord":
			return false, fmt.Errorf("cannot derive %s for union %s", recipe, label)
		case "PartialEq", "Eq":
			if impl.ImplName == nil {
				return false, builtinDeriveError(label, recipe)
			}
		}
		bindings, err := bindArguments(decl.GenericParams, targetArgs, label)
		if err != nil {
			return false, err
		}
		keep := map[string]bool{}
		for param := range bindings {
			keep[param] = true
		}
		owner, home := set.owner(decl)
		for _, member := range decl.Variants {
			uses = appendUnionMembers(uses, substitute(set.typeOf(owner, home, member, keep), bindings))
		}
		for _, member := range uses {
			name, _ := namedType(member)
			if name != "nil" || recipe == "Clone" {
				impl.DerivedFields = append(impl.DerivedFields, ast.DerivedField{Type: member})
			}
		}
		impl.Definitions = unionMethods(recipe, uses)
	default:
		return false, fmt.Errorf("derive needs a struct or union type: %s", label)
	}
	if recipe == "PartialEq" || recipe == "PartialOrd" {
		impl.InterfaceArgs = []ast.TypeExpression{impl.TargetType}
	}
	if len(impl.WhereClause) == 0 {
		impl.WhereClause = inferBounds(impl, recipe, uses, lookup)
	}
	return false, nil
}

func findRecipe(name string, lookup, kernel Lookup) string {
	visited := map[*ast.TypeAliasDefinition]bool{}
	for name != "" {
		declaration, scope := lookup(name)
		switch value := declaration.(type) {
		case *ast.InterfaceDefinition:
			if kernel == nil {
				return ""
			}
			if builtin, _ := kernel(value.ID.Name); builtin == value {
				return value.ID.Name
			}
			return ""
		case *ast.TypeAliasDefinition:
			if visited[value] {
				return ""
			}
			visited[value] = true
			name, _ = namedType(value.TargetType)
			if scope != nil {
				lookup = scope
			}
		case nil:
			return name // A kernel-resident interface can be in the prelude.
		default:
			return ""
		}
	}
	return ""
}

func structConstructor(target ast.TypeExpression, decl *ast.StructDefinition, args []ast.TypeExpression, lookup Lookup, importedConstructor func(*ast.StructDefinition) string) ast.TypeExpression {
	name, _ := namedType(target)
	if declaration, _ := lookup(name); declaration == decl {
		return target
	}
	name = decl.ID.Name
	if declaration, _ := lookup(name); declaration != decl && importedConstructor != nil {
		name = importedConstructor(decl)
	}
	if name == "" {
		return target
	}
	base := ast.Ty(name)
	if len(args) != 0 {
		return ast.Gen(base, args...)
	}
	return base
}

func appendUnionMembers(members []ast.TypeExpression, expr ast.TypeExpression) []ast.TypeExpression {
	switch value := expr.(type) {
	case *ast.UnionTypeExpression:
		for _, member := range value.Members {
			members = appendUnionMembers(members, member)
		}
	case *ast.NullableTypeExpression:
		members = appendUnionMembers(members, ast.Ty("nil"))
		members = appendUnionMembers(members, value.InnerType)
	default:
		label := ast.TypeLabel(expr)
		for _, member := range members {
			if ast.TypeLabel(member) == label {
				return members
			}
		}
		members = append(members, expr)
	}
	return members
}

func interfaceRecipe(name string) string {
	return name[strings.LastIndexByte(name, '.')+1:]
}

func builtinDeriveError(target, iface string) error {
	return fmt.Errorf("%s already implements %s (§14.1.5); remove %q from this derive", target, iface, iface)
}

// RedundantBaseDerive reports whether another interface from the same derive
// already supplies this implementation.
func RedundantBaseDerive(impl *ast.ImplementationDefinition, statements []ast.Statement) bool {
	if !impl.Derived || impl.ImplName != nil || impl.InterfaceName == nil {
		return false
	}
	recipe := interfaceRecipe(impl.InterfaceName.Name)
	if recipe != "PartialEq" && recipe != "PartialOrd" {
		return false
	}
	refinement := strings.TrimPrefix(recipe, "Partial")
	for _, statement := range statements {
		other, ok := statement.(*ast.ImplementationDefinition)
		if !ok || !other.Derived || other.ImplName != nil || other.InterfaceName == nil {
			continue
		}
		if other.Span() == impl.Span() && interfaceRecipe(other.InterfaceName.Name) == refinement {
			return true
		}
	}
	return false
}
