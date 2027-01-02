package derive

import (
	"fmt"
	"slices"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// Derive rules (§10.2.7). `derive rule I for struct T { ... }` in the package
// of the interface I says how a struct implements it. A derive of I writes the
// rule's methods for its struct as ordinary code of the deriving package,
// before the checker or a backend sees the program.

// derivedInterface follows a name to the interface it means.
func derivedInterface(name string, lookup Lookup) *ast.InterfaceDefinition {
	visited := map[ast.Statement]bool{}
	for name != "" && lookup != nil {
		declaration, scope := lookup(name)
		switch value := declaration.(type) {
		case *ast.InterfaceDefinition:
			return value
		case *ast.TypeAliasDefinition:
			if visited[value] {
				return nil
			}
			visited[value] = true
			name, _ = namedType(value.TargetType)
			lookup = scope
		default:
			return nil
		}
	}
	return nil
}

// DropRules removes the rules from a module whose derives are expanded: they
// declare nothing that a backend needs.
func DropRules(module *ast.Module) {
	if module == nil || len(moduleRules(module)) == 0 {
		return
	}
	var body []ast.Statement
	for _, statement := range module.Body {
		if _, ok := statement.(*ast.DeriveRuleDefinition); !ok {
			body = append(body, statement)
		}
	}
	module.Body = body
}

func moduleRules(module *ast.Module) []*ast.DeriveRuleDefinition {
	var rules []*ast.DeriveRuleDefinition
	for _, statement := range module.Body {
		if rule, ok := statement.(*ast.DeriveRuleDefinition); ok {
			rules = append(rules, rule)
		}
	}
	return rules
}

// checkRules checks what can be said about the rules of a package without a
// struct. The error belongs to the returned rule.
func checkRules(module *ast.Module) (*ast.DeriveRuleDefinition, error) {
	seen := map[string]bool{}
	for _, rule := range moduleRules(module) {
		name := rule.InterfaceName.Name
		var iface *ast.InterfaceDefinition
		for _, statement := range module.Body {
			if def, ok := statement.(*ast.InterfaceDefinition); ok && def.ID != nil && def.ID.Name == name {
				iface = def
			}
		}
		if iface == nil {
			return rule, fmt.Errorf("a derive rule stands in the package that declares its interface, and this one declares no interface %s", name)
		}
		form := fmt.Sprintf("%s %v %v", name, rule.IsUnion, rule.KindField != nil)
		if seen[form] {
			if rule.IsUnion {
				return rule, fmt.Errorf("%s has two derive rules for unions of this form", name)
			}
			return rule, fmt.Errorf("%s has two derive rules", name)
		}
		seen[form] = true
		if len(rule.InterfaceArgs) != len(iface.GenericParams) {
			return rule, fmt.Errorf("the derive rule names %d type arguments of %s, which has %d", len(rule.InterfaceArgs), name, len(iface.GenericParams))
		}
		for _, method := range rule.Definitions {
			if !slices.ContainsFunc(iface.Signatures, func(signature *ast.FunctionSignature) bool {
				return signature.Name != nil && method.ID != nil && signature.Name.Name == method.ID.Name
			}) {
				return rule, fmt.Errorf("%s is not a method of %s", method.ID.Name, name)
			}
		}
		names := map[string]bool{rule.Parameter.Name: true}
		if rule.KindField != nil {
			names[rule.KindField.Name] = true
		}
		for _, arg := range rule.InterfaceArgs {
			argument, rest := namedType(arg)
			if argument == "" || len(rest) != 0 || names[argument] || knownName(argument) || declaresName(module, argument) {
				return rule, fmt.Errorf("a derive rule holds for every type argument of its interface, so %s stands for one with a new name: `derive rule %s A for %s %s`", ast.TypeLabel(arg), name, rule.Form(), rule.Parameter.Name)
			}
			names[argument] = true
		}
	}
	return nil, nil
}

// CheckRuleBounds checks that the rules of a package ask for interfaces. Of a
// program that is checked before it runs, the checker says so; the compiler
// asks here for code that is loaded while the program runs.
func CheckRuleBounds(module *ast.Module, packages map[string]*ast.Module, origins map[ast.Node]string) error {
	if len(moduleRules(module)) == 0 {
		return nil
	}
	lookup := moduleScope(module, packageLookup{packages: packages}.importScope(module))
	for _, rule := range moduleRules(module) {
		name := rule.InterfaceName.Name
		for index, bound := range slices.Concat(rule.FieldBounds, rule.SingleBounds) {
			part := "fields"
			if rule.IsUnion || index >= len(rule.FieldBounds) {
				part = "members"
			}
			if base, _ := namedType(bound); !mayNameInterface(base, lookup) {
				return located(origins, rule, fmt.Errorf("the derive rule of %s asks its %s for %s, which is not an interface", name, part, ast.TypeLabel(bound)))
			}
		}
	}
	return nil
}

// mayNameInterface reports a name that is an interface or that nothing here
// declares: the checker knows more about such a name.
func mayNameInterface(name string, lookup Lookup) bool {
	if derivedInterface(name, lookup) != nil {
		return true
	}
	declaration, _ := lookup(name)
	return declaration == nil && !knownName(name)
}

// noRuleError explains why an interface cannot be derived.
func noRuleError(name string, iface *ast.InterfaceDefinition, owner string) error {
	const builtin = "PartialEq, Eq, Hash, Clone, Default, PartialOrd, Ord"
	if iface == nil {
		return fmt.Errorf("%s is not derivable (derivable: %s); an interface of a package needs its import, such as `import able.json.{ToJson}`", name, builtin)
	}
	if owner == "able.kernel" {
		return fmt.Errorf("%s is not derivable (derivable: %s)", name, builtin)
	}
	where := "this package"
	if owner != "" {
		where = "package " + owner
	}
	return fmt.Errorf("%s is not derivable: %s, which declares it, has no `derive rule %s`", name, where, iface.ID.Name)
}

// unknownQualified explains an interface name with a package before the dot
// (`json.ToJson`) that means nothing.
func (set *packageSet) unknownQualified(name string) error {
	dot := strings.LastIndexByte(name, '.')
	if dot < 0 {
		return nil
	}
	qualifier, member := name[:dot], name[dot+1:]
	for _, imp := range set.module.Imports {
		if imp == nil || len(imp.PackagePath) == 0 {
			continue
		}
		bound := imp.PackagePath[len(imp.PackagePath)-1].Name
		if imp.Alias != nil {
			bound = imp.Alias.Name
		}
		if bound == qualifier {
			return fmt.Errorf("package '%s' has no public interface '%s'", pathName(imp.PackagePath), member)
		}
	}
	return fmt.Errorf("unknown package '%s' in %s: import it first", qualifier, name)
}

// applyRule fills impl with the methods that a rule writes for its target.
func (set *packageSet) applyRule(impl *ast.ImplementationDefinition, iface *ast.InterfaceDefinition, lookup Lookup, importedConstructor func(*ast.StructDefinition) string) error {
	name := impl.InterfaceName.Name // may be an alias
	owner, module := set.owner(iface)
	if module == nil {
		return noRuleError(name, nil, "")
	}
	var rules []*ast.DeriveRuleDefinition
	for _, candidate := range moduleRules(module) {
		if candidate.InterfaceName.Name == iface.ID.Name {
			rules = append(rules, candidate)
		}
	}
	if len(rules) == 0 {
		return noRuleError(name, iface, owner)
	}
	target, targetArgs, err := resolveTarget(impl.TargetType, lookup, nil)
	if err != nil {
		return err
	}
	label := ast.TypeLabel(impl.TargetType)
	decl, _ := target.(*ast.StructDefinition)
	union, isUnion := target.(*ast.UnionDefinition)
	if !isUnion && (decl == nil || isPrimitiveType(decl.ID.Name) || decl.ID.Name == "Array") {
		return fmt.Errorf("derive needs a struct %stype: %s", unionToo(rules), label)
	}
	rule, err := matchingRule(impl, rules, name, isUnion)
	if err != nil {
		return err
	}
	if len(impl.InterfaceArgs) != len(rule.InterfaceArgs) {
		return fmt.Errorf("%s has %d type arguments, and this derive gives %d", name, len(rule.InterfaceArgs), len(impl.InterfaceArgs))
	}
	body := &ruleBody{set: set, owner: owner, module: module, rule: rule, target: impl.TargetType, kindField: kindFieldName(impl), arguments: map[string]ast.TypeExpression{}}
	var fields []ast.TypeExpression
	if isUnion {
		members, err := set.ruleMembers(impl, union, targetArgs, lookup)
		if err != nil {
			return fmt.Errorf("cannot derive %s for %s: %w", name, label, err)
		}
		body.fields = members
		for _, member := range members {
			if member.empty == nil {
				fields = append(fields, member.typ)
			}
		}
	} else {
		types, err := set.structFields(decl, targetArgs, label)
		if err != nil {
			return err
		}
		fields, body.kind = types, decl.Kind
		body.construct = structConstructor(impl.TargetType, decl, targetArgs, lookup, importedConstructor)
		names, err := fieldNames(impl, decl)
		if err != nil {
			return fmt.Errorf("cannot derive %s for %s: %w", name, label, err)
		}
		for index, field := range decl.Fields {
			described := ruleField{index: index, typ: fields[index], called: names[index]}
			if decl.Kind != ast.StructKindPositional && field.Name != nil {
				described.name = field.Name.Name
			}
			body.fields = append(body.fields, described)
		}
	}
	for index, arg := range rule.InterfaceArgs {
		parameter, _ := namedType(arg)
		body.arguments[parameter] = impl.InterfaceArgs[index]
	}
	if ruleReadsFields(rule) {
		for index, field := range body.fields {
			if field.empty != nil {
				continue
			}
			label := field.name
			if field.member {
				label = ""
			} else if label == "" {
				label = fmt.Sprint(index)
			}
			impl.DerivedFields = append(impl.DerivedFields, ast.DerivedField{Name: label, Type: field.typ})
		}
		impl.DerivedBounds = []ast.TypeExpression{interfaceType(impl)}
		if len(rule.FieldBounds) != 0 {
			impl.DerivedBounds = body.bounds(rule.FieldBounds)
		}
		for index, bound := range body.bounds(rule.SingleBounds) {
			single := ast.DerivedField{Type: bound}
			for _, counted := range rule.EmptyBounds {
				if ast.TypeLabel(counted) == ast.TypeLabel(rule.SingleBounds[index]) {
					single.Name = firstEmpty(body.fields)
				}
			}
			impl.DerivedSingle = append(impl.DerivedSingle, single)
		}
	}
	impl.Definitions = make([]*ast.FunctionDefinition, 0, len(rule.Definitions))
	for _, method := range rule.Definitions {
		written := body.method(method)
		if written.Body != nil {
			written.Body.Body = append(set.sharedImports(module, owner), written.Body.Body...)
		}
		impl.Definitions = append(impl.Definitions, written)
	}
	if body.err != nil {
		return fmt.Errorf("cannot derive %s for %s: %w", name, label, body.err)
	}
	if !isUnion && len(impl.MemberNames) != 0 && !body.named {
		return fmt.Errorf("cannot derive %s for %s: `derive rule %s` does not use the names of the fields, so they get no others", name, label, iface.ID.Name)
	}
	if !isUnion {
		impl.MemberNames = nil // names of fields, which no later pass may read as types
	}
	impl.DerivedRule = iface.ID.Name
	if owner != "" {
		impl.DerivedRule = owner + "." + iface.ID.Name
	}
	if len(impl.WhereClause) == 0 && len(impl.DerivedBounds) != 0 {
		impl.WhereClause = inferRuleBounds(impl, fields, lookup)
	}
	return nil
}

func unionToo(rules []*ast.DeriveRuleDefinition) string {
	for _, rule := range rules {
		if rule.IsUnion {
			return "or union "
		}
	}
	return ""
}

// structFields gives the types of a struct's fields for the arguments of a
// derive, in names that mean the same in this module as at the struct.
func (set *packageSet) structFields(decl *ast.StructDefinition, args []ast.TypeExpression, label string) ([]ast.TypeExpression, error) {
	bindings, err := bindArguments(decl.GenericParams, args, label)
	if err != nil {
		return nil, err
	}
	keep := map[string]bool{}
	for name := range bindings {
		keep[name] = true
	}
	owner, module := set.owner(decl)
	fields := make([]ast.TypeExpression, len(decl.Fields))
	for index, field := range decl.Fields {
		fields[index] = substitute(set.typeOf(owner, module, field.FieldType, keep), bindings)
	}
	return fields, nil
}

func interfaceType(impl *ast.ImplementationDefinition) ast.TypeExpression {
	base := ast.Ty(impl.InterfaceName.Name)
	if len(impl.InterfaceArgs) == 0 {
		return base
	}
	return ast.Gen(base, impl.InterfaceArgs...)
}

// ruleReadsFields reports a rule that uses the values or the types of the
// fields. One that uses only their names asks nothing of them.
func ruleReadsFields(rule *ast.DeriveRuleDefinition) bool {
	if len(rule.FieldBounds) != 0 || len(rule.SingleBounds) != 0 {
		return true
	}
	found := false
	for _, method := range rule.Definitions {
		ast.Walk(method, func(node ast.Node) bool {
			switch n := node.(type) {
			case *ast.EachField:
				found = found || readsField(n.Value, n.Binding.Name)
			case *ast.EachStatement:
				found = found || !n.OfEmpty && readsField(n.Body, n.Binding.Name)
			case *ast.MatchClause:
				found = found || n.Each != nil && !n.OfEmpty && readsField(n.Body, n.Each.Name)
			}
			return !found
		})
	}
	return found
}

func readsField(body ast.Node, binding string) bool {
	found := false
	ast.Walk(body, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.MemberAccessExpression:
			object, _ := n.Object.(*ast.Identifier)
			member, _ := n.Member.(*ast.Identifier)
			found = found || object != nil && member != nil && object.Name == binding && member.Name != "name"
		case *ast.SimpleTypeExpression:
			found = found || n.Name != nil && n.Name.Name == binding+".Type"
		}
		return !found
	})
	return found
}

// inferRuleBounds constrains each type parameter in a field type by what the
// rule needs of the fields.
func inferRuleBounds(impl *ast.ImplementationDefinition, fields []ast.TypeExpression, lookup Lookup) []*ast.WhereClauseConstraint {
	bounds := inferBounds(impl, "", fields, lookup)
	for _, bound := range bounds {
		bound.Constraints = nil
		for _, needed := range impl.DerivedBounds {
			bound.Constraints = append(bound.Constraints, ast.InterfaceConstr(ast.Copy(needed)))
		}
	}
	return bounds
}

// sharedImports puts the implementations and methods that a rule's own package
// sees in scope in one of its methods (§13.5), and only there. A package whose
// implementations and methods all belong to its own types needs no import.
func (set *packageSet) sharedImports(module *ast.Module, owner string) []ast.Statement {
	if module == set.module {
		return nil
	}
	imported := map[string]bool{"able.kernel": true}
	for _, statement := range set.module.Imports {
		if statement != nil && !statement.ForRule {
			imported[pathName(statement.PackagePath)] = true
		}
	}
	paths := []string{owner}
	for _, statement := range module.Imports {
		if statement != nil && !statement.ForRule {
			paths = append(paths, pathName(statement.PackagePath))
		}
	}
	var imports []ast.Statement
	for _, path := range paths {
		if imported[path] || !extendsOtherTypes(set.packages[path]) {
			continue
		}
		imported[path] = true
		imports = append(imports, ast.NewImportStatement(packagePath(path), false, nil, ast.ID(fmt.Sprintf("%s%d", ruleMark, len(imports)+1))))
	}
	return imports
}

// extendsOtherTypes reports a package with methods or implementations that
// only an import brings into scope, or that passes on those of another.
func extendsOtherTypes(module *ast.Module) bool {
	if module == nil {
		return false
	}
	if len(module.Exports) != 0 {
		return true
	}
	declared := map[string]bool{}
	for _, statement := range module.Body {
		if id, _ := typeDeclaration(statement); id != nil {
			if _, alias := statement.(*ast.TypeAliasDefinition); alias {
				return true // it may pass on methods of what it names (§13.4)
			}
			declared[id.Name] = true
		}
	}
	for _, statement := range module.Body {
		switch n := statement.(type) {
		case *ast.MethodsDefinition:
			if target, _ := namedType(n.TargetType); !declared[target] {
				return true
			}
		case *ast.ImplementationDefinition:
			target, _ := namedType(n.TargetType)
			if n.ImplName == nil && !n.IsPrivate && !declared[target] && !declared[n.InterfaceName.Name] {
				return true
			}
		}
	}
	return false
}
