package derive

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/shadow"
)

// Derive rules for unions (§10.2.7). `each member` stands for the members that
// hold something, `each empty member` for the structs without fields. A union
// among the members gives its own members in its place, so a value is written
// by what it is, whatever the union it came through.

// resolvedType is a type with the declaration that it names, if any.
type resolvedType struct {
	typ         ast.TypeExpression // in names of the deriving module
	declaration ast.Statement
}

// unionMembers lists the members of a union. bindings has the type arguments
// of the derive, in names of its module, which scope resolves.
func (set *packageSet) unionMembers(decl *ast.UnionDefinition, args []ast.TypeExpression, label string, here Lookup) ([]resolvedType, error) {
	var members []resolvedType
	seen := map[string]bool{}
	add := func(member resolvedType) {
		if name := ast.TypeLabel(member.typ); !seen[name] {
			seen[name] = true
			members = append(members, member)
		}
	}
	visiting := map[ast.Statement]bool{}
	var expand func(declaration ast.Statement, params []*ast.GenericParameter, parts, args []ast.TypeExpression) error
	// visit takes a type as its scope writes it and the same type in names of
	// the deriving module; given says which names of it are arguments.
	var visit func(written, local ast.TypeExpression, scope Lookup, given map[string]ast.TypeExpression) error
	visit = func(written, local ast.TypeExpression, scope Lookup, given map[string]ast.TypeExpression) error {
		switch typ := written.(type) {
		case *ast.NullableTypeExpression:
			add(resolvedType{typ: ast.Ty("nil")})
			return visit(typ.InnerType, local.(*ast.NullableTypeExpression).InnerType, scope, given)
		case *ast.UnionTypeExpression:
			for index, member := range typ.Members {
				if err := visit(member, local.(*ast.UnionTypeExpression).Members[index], scope, given); err != nil {
					return err
				}
			}
			return nil
		}
		name, _ := namedType(written)
		if argument := given[name]; argument != nil {
			return visit(argument, argument, here, nil)
		}
		_, arguments := namedType(local)
		declaration, _ := scope(name)
		switch decl := declaration.(type) {
		case *ast.TypeAliasDefinition:
			return expand(decl, decl.GenericParams, []ast.TypeExpression{decl.TargetType}, arguments)
		case *ast.UnionDefinition:
			return expand(decl, decl.GenericParams, decl.Variants, arguments)
		case *ast.InterfaceDefinition:
			return fmt.Errorf("member %s is an interface, and a value of it does not say which type it has", sourceLabel(local))
		case nil:
			if name != "" && !knownTypeName(name, scope) && !set.probing {
				return fmt.Errorf("member %s can be any type, so nothing tells it from the other members: put it in a struct, or derive for a union with a type in its place, such as %s", sourceLabel(local), exampleTarget(label))
			}
		}
		add(resolvedType{typ: local, declaration: declaration})
		return nil
	}
	expand = func(declaration ast.Statement, params []*ast.GenericParameter, parts, args []ast.TypeExpression) error {
		if visiting[declaration] {
			return nil // it stands among its own members
		}
		visiting[declaration] = true
		defer delete(visiting, declaration)
		bindings, err := bindArguments(params, args, label)
		if err != nil {
			return err
		}
		keep := map[string]bool{}
		for name := range bindings {
			keep[name] = true
		}
		owner, module := set.owner(declaration)
		scope := here
		if module != set.module && module != nil {
			scope = moduleScope(module, packageLookup{packages: set.packages}.importScope(module))
		}
		for _, part := range parts {
			if err := visit(part, substitute(set.typeOf(owner, module, part, keep), bindings), scope, bindings); err != nil {
				return err
			}
		}
		return nil
	}
	return members, expand(decl, decl.GenericParams, decl.Variants, args)
}

// exampleTarget writes `Outcome T` as `Outcome i64`.
func exampleTarget(label string) string {
	parts := strings.Fields(label)
	for index := range parts[1:] {
		parts[index+1] = "i64"
	}
	return strings.Join(parts, " ")
}

// sourceLabel is a type as the program writes it.
func sourceLabel(typ ast.TypeExpression) string { return shadow.SourceName(ast.TypeLabel(typ)) }

// memberLabel names a member in messages.
func memberLabel(member resolvedType) string {
	if decl, ok := member.declaration.(*ast.StructDefinition); ok && decl.ID != nil {
		return shadow.SourceName(decl.ID.Name)
	}
	name, _ := namedType(member.typ)
	return name
}

// ownStruct gives the struct that a member is: a type with a name and fields
// of its own, unlike a number, a String or an Array.
func ownStruct(member resolvedType) *ast.StructDefinition {
	decl, ok := member.declaration.(*ast.StructDefinition)
	if !ok || decl.ID == nil || isPrimitiveType(decl.ID.Name) || decl.ID.Name == "Array" {
		return nil
	}
	return decl
}

// ruleMembers describes the members of a union to a rule.
func (set *packageSet) ruleMembers(impl *ast.ImplementationDefinition, decl *ast.UnionDefinition, args []ast.TypeExpression, lookup Lookup) ([]ruleField, error) {
	label := sourceLabel(impl.TargetType)
	members, err := set.unionMembers(decl, args, label, lookup)
	if err != nil {
		return nil, err
	}
	names, err := memberNames(impl, members, lookup)
	if err != nil {
		return nil, err
	}
	fields := make([]ruleField, len(members))
	called := map[string]int{}
	for index, member := range members {
		own := ownStruct(member)
		field := ruleField{index: index, typ: member.typ, name: names[index], member: true}
		if first, taken := called[field.name]; taken {
			fix := "name them in the derive, as in `{ geometry.Circle: \"circle\", ... }`"
			if members[first].declaration == member.declaration {
				fix = "put one of them in a struct of its own"
			}
			field.clash = fmt.Sprintf("its members %s and %s are both called %q: %s", sourceLabel(members[first].typ), sourceLabel(member.typ), field.name, fix)
		} else {
			called[field.name] = index
		}
		if own != nil && len(own.Fields) == 0 {
			field.empty = emptyValue(own, member.typ)
		}
		if kind := impl.KindField; kind != nil && !set.probing {
			if err := checkKindField(kind.Value, own, member); err != nil {
				return nil, err
			}
		}
		fields[index] = field
	}
	return fields, nil
}

// memberNames gives each member its name: the one in the derive, or else that
// of its type.
func memberNames(impl *ast.ImplementationDefinition, members []resolvedType, lookup Lookup) ([]string, error) {
	names := make([]string, len(members))
	var known []string
	for index, member := range members {
		names[index] = memberLabel(member)
		if ownStruct(member) != nil {
			known = append(known, names[index])
		}
	}
	given := map[int]bool{}
	for _, entry := range impl.MemberNames {
		written, _ := namedType(entry.Type)
		declaration, _, _ := resolveTarget(entry.Type, lookup, nil)
		found := false
		for index, member := range members {
			own := ownStruct(member)
			if own == nil || ast.Statement(own) != declaration && (declaration != nil || own.ID.Name != written) {
				continue
			}
			if given[index] {
				return nil, fmt.Errorf("%s is named twice", written)
			}
			names[index], given[index], found = entry.Name, true, true
		}
		if found {
			continue
		}
		for _, member := range members {
			if memberLabel(member) == shadow.SourceName(written) {
				return nil, fmt.Errorf("member %s is not a struct, so it stands without a name", written)
			}
		}
		return nil, fmt.Errorf("%s is not a member with a name; those are %s", written, strings.Join(known, ", "))
	}
	return names, nil
}

// checkKindField checks that a member can have the field that says which
// member it is.
func checkKindField(kind string, own *ast.StructDefinition, member resolvedType) error {
	name := sourceLabel(member.typ)
	if own == nil {
		return fmt.Errorf("member %s has no fields, so it cannot have the field %q: put it in a struct of its own", name, kind)
	}
	if len(own.Fields) != 0 && own.Kind == ast.StructKindPositional {
		return fmt.Errorf("the fields of member %s have no names, so the field %q cannot stand beside them", name, kind)
	}
	for _, field := range own.Fields {
		if field.Name != nil && field.Name.Name == kind {
			return fmt.Errorf("member %s has a field %q itself: choose another name in `with field %q`", name, kind, kind)
		}
	}
	return nil
}

// emptyValue is the value of a struct without fields.
func emptyValue(decl *ast.StructDefinition, typ ast.TypeExpression) ast.Expression {
	name, args := namedType(typ)
	if decl.Kind == ast.StructKindSingleton {
		if qualifier, member, qualified := cutLast(name); qualified {
			return ast.Member(ast.ID(qualifier), member)
		}
		return ast.ID(name)
	}
	return ast.NewStructLiteral(nil, decl.Kind == ast.StructKindPositional, ast.ID(name), nil, args)
}

// firstEmpty is the type name of the first member without fields, if any.
func firstEmpty(members []ruleField) string {
	for _, member := range members {
		if member.empty != nil {
			return sourceLabel(member.typ)
		}
	}
	return ""
}

func cutLast(name string) (string, string, bool) {
	dot := strings.LastIndexByte(name, '.')
	if dot < 0 {
		return "", name, false
	}
	return name[:dot], name[dot+1:], true
}

func kindFieldName(impl *ast.ImplementationDefinition) string {
	if impl.KindField == nil {
		return ""
	}
	return impl.KindField.Value
}

// matchingRule finds the rule of an interface for the form of a derive.
func matchingRule(impl *ast.ImplementationDefinition, rules []*ast.DeriveRuleDefinition, name string, union bool) (*ast.DeriveRuleDefinition, error) {
	label := sourceLabel(impl.TargetType)
	if !union && (impl.KindField != nil || len(impl.MemberNames) != 0) {
		return nil, fmt.Errorf("cannot derive %s for %s: it is a struct, and only the members of a union get names or a field that tells them apart", name, label)
	}
	for _, rule := range rules {
		if rule.IsUnion == union && (rule.KindField != nil) == (impl.KindField != nil) {
			return rule, nil
		}
	}
	iface := rules[0].InterfaceName.Name
	if !union {
		return nil, fmt.Errorf("cannot derive %s for %s: it is a struct, and `derive rule %s` is for unions; write `impl %s for %s`", name, label, iface, name, label)
	}
	for _, rule := range rules {
		switch {
		case rule.IsUnion && impl.KindField != nil:
			return nil, fmt.Errorf("cannot derive %s for %s: `derive rule %s` has no form `with field`", name, label, iface)
		case rule.IsUnion:
			return nil, fmt.Errorf("cannot derive %s for %s: `derive rule %s` needs a field that tells the members apart: `derive %s for %s with field \"type\"`", name, label, iface, name, label)
		}
	}
	return nil, fmt.Errorf("cannot derive %s for %s: it is a union, and `derive rule %s` is for structs; write `impl %s for %s`", name, label, iface, name, label)
}

// clauses rewrites those of a match; `case each member` is written once for
// each member.
func (b *ruleBody) clauses(clauses []*ast.MatchClause, scope *ruleScope) []*ast.MatchClause {
	var out []*ast.MatchClause
	full, empty, rest := false, false, false
	for _, clause := range clauses {
		if clause.Each == nil {
			_, wildcard := clause.Pattern.(*ast.WildcardPattern)
			rest = rest || wildcard && clause.Guard == nil
			b.visit(&clause, scope)
			out = append(out, clause)
			continue
		}
		b.at = clause
		if !b.rule.IsUnion {
			b.fail("`case each %s` stands for the members of a union, and this rule is for structs", clause.Each.Name)
			continue
		}
		full, empty = full || !clause.OfEmpty, empty || clause.OfEmpty
		for index := range b.fields {
			field := b.fields[index]
			if (field.empty != nil) != clause.OfEmpty {
				continue
			}
			var pattern ast.Pattern = ast.NewWildcardPattern()
			if field.empty == nil {
				field.held = clause.Each.Name + ruleMark
				pattern = ast.ID(field.held)
			}
			body := ast.Copy(clause.Body)
			b.visit(&body, scope.inner().forField(clause.Each, &field))
			written := ast.NewMatchClause(ast.NewTypedPattern(pattern, ast.Copy(field.typ)), body, nil)
			ast.SetSpan(written, clause.Span())
			out = append(out, written)
		}
	}
	if full && !empty && !rest {
		b.fail("`case each %s` leaves out the members without fields: add `case each empty %s => ...`", firstEach(clauses), firstEach(clauses))
	}
	return out
}

func firstEach(clauses []*ast.MatchClause) string {
	for _, clause := range clauses {
		if clause.Each != nil {
			return clause.Each.Name
		}
	}
	return ""
}
