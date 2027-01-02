package derive

import (
	"fmt"
	"reflect"

	"able/interpreter-go/pkg/ast"
)

// ruleField is one field of the struct, or member of the union, that a rule is
// applied to.
type ruleField struct {
	name   string // empty for a positional field
	called string // what the rule sees as the name of a field
	index  int
	typ    ast.TypeExpression
	member bool           // of a union
	empty  ast.Expression // the value of a member without fields
	held   string         // names the value in a clause `case each member`
	clash  string         // another member has the same name
}

// ruleBody rewrites a copy of a rule's methods for one struct: it repeats
// what `each` stands for, puts in the struct and its fields, and gives every
// other name the meaning it has where the rule stands (rule_names.go).
type ruleBody struct {
	set       *packageSet
	owner     string
	module    *ast.Module // of the rule
	rule      *ast.DeriveRuleDefinition
	target    ast.TypeExpression // of the derive
	construct ast.TypeExpression // names the struct in a literal
	kind      ast.StructKind
	fields    []ruleField
	arguments map[string]ast.TypeExpression // of the interface, by the rule's names
	kindField string                        // the field that says which member a value has
	receiver  string                        // of the method being rewritten, or empty
	at        ast.Node                      // the part of the rule being rewritten
	named     bool                          // the rule uses the names of the fields
	err       *ruleError
}

// ruleError is a mistake in the rule itself, at a place in it.
type ruleError struct {
	node ast.Node
	text string
}

func (e *ruleError) Error() string { return e.text }

// ruleScope maps the names bound inside a method to those they get. field is
// set for the name that `each` binds.
type ruleScope struct {
	outer *ruleScope
	names map[string]string
	each  string
	field *ruleField
}

func (s *ruleScope) lookup(name string) (string, *ruleField, bool) {
	for ; s != nil; s = s.outer {
		if s.field != nil && s.each == name {
			return "", s.field, true
		}
		if local, ok := s.names[name]; ok {
			return local, nil, true
		}
	}
	return "", nil, false
}

func (s *ruleScope) inner() *ruleScope { return &ruleScope{outer: s, names: map[string]string{}} }

func (s *ruleScope) bind(names ...string) {
	for _, name := range names {
		s.names[name] = name + ruleMark
	}
}

func (b *ruleBody) fail(format string, args ...any) {
	if b.err == nil {
		b.err = &ruleError{node: b.at, text: fmt.Sprintf(format, args...)}
	}
}

func (b *ruleBody) bounds(written []ast.TypeExpression) []ast.TypeExpression {
	var bounds []ast.TypeExpression
	scope := (*ruleScope)(nil).inner()
	for _, bound := range written {
		bound = ast.Copy(bound)
		b.visit(&bound, scope)
		bounds = append(bounds, bound)
	}
	return bounds
}

func (b *ruleBody) method(method *ast.FunctionDefinition) *ast.FunctionDefinition {
	method = ast.Copy(method)
	b.receiver = ""
	scope := (*ruleScope)(nil).inner()
	if hasReceiver(method) {
		b.receiver = "self"
		if !method.IsMethodShorthand {
			for _, name := range boundNames(method.Params[0].Name) {
				b.receiver = name
			}
		}
	}
	b.function(method, scope)
	return method
}

// function rewrites a function whose name, if it is a local one, is bound in
// scope already.
func (b *ruleBody) function(fn *ast.FunctionDefinition, outer *ruleScope) {
	scope := outer.inner()
	b.generics(fn.GenericParams, scope)
	for _, param := range fn.Params {
		if param != nil {
			b.visit(&param.ParamType, scope)
		}
	}
	b.visit(&fn.ReturnType, scope)
	b.visit(&fn.WhereClause, scope)
	b.parameters(fn.Params, scope)
	if outer.outer == nil && b.receiver != "" {
		scope.names[b.receiver] = b.receiver
		if len(fn.Params) != 0 && !fn.IsMethodShorthand {
			fn.Params[0].Name = ast.ID(b.receiver)
		}
	}
	first := b.firstParameter(fn.Params)
	if fn.IsMethodShorthand {
		first = "self"
	}
	b.block(fn.Body, scope, first)
}

// implicit is the scope entry of the first parameter, which `#name` reads.
const implicit = "#"

func (b *ruleBody) firstParameter(params []*ast.FunctionParameter) string {
	if len(params) == 0 || params[0] == nil {
		return ""
	}
	if id, ok := params[0].Name.(*ast.Identifier); ok {
		return id.Name
	}
	return ""
}

func (b *ruleBody) block(body *ast.BlockExpression, scope *ruleScope, first string) {
	inner := scope.inner()
	inner.names[implicit] = first
	b.visit(&body, inner)
}

func (b *ruleBody) generics(params []*ast.GenericParameter, scope *ruleScope) {
	for _, param := range params {
		if param != nil && param.Name != nil {
			scope.bind(param.Name.Name)
			param.Name.Name += ruleMark
		}
	}
	for _, param := range params {
		if param != nil {
			b.visit(&param.Constraints, scope)
		}
	}
}

func (b *ruleBody) parameters(params []*ast.FunctionParameter, scope *ruleScope) {
	for _, param := range params {
		if param != nil {
			b.bindPattern(&param.Name, scope, true)
		}
	}
}

// bindPattern rewrites a pattern and binds its names in scope. A name that is
// a type where the rule stands matches that singleton and binds nothing. With
// declare false (`x = e`) a name that is bound already keeps its binding.
func (b *ruleBody) bindPattern(pattern any, scope *ruleScope, declare bool) {
	slot := reflect.ValueOf(pattern).Elem()
	if slot.Kind() == reflect.Interface && slot.IsNil() {
		return
	}
	switch p := slot.Interface().(type) {
	case *ast.Identifier:
		if p == nil {
			return
		}
		name := p.Name
		if !declare {
			if _, _, bound := scope.lookup(name); bound || b.set.declared(b.module, name) {
				b.visit(pattern, scope)
				return
			}
		} else if b.singleton(name) {
			p.Name, _ = b.set.localName(b.owner, b.module, name)
			return
		}
		scope.bind(name)
		p.Name = name + ruleMark
	case *ast.TypedPattern:
		b.visit(&p.TypeAnnotation, scope)
		b.bindPattern(&p.Pattern, scope, declare)
	case *ast.ArrayPattern:
		for i := range p.Elements {
			b.bindPattern(&p.Elements[i], scope, declare)
		}
		b.bindPattern(&p.RestPattern, scope, declare)
	case *ast.StructPattern:
		b.structType(p.StructType, scope)
		for _, field := range p.Fields {
			b.visit(&field.TypeAnnotation, scope)
			if field.Pattern == nil && field.Binding == nil && field.FieldName != nil {
				field.Pattern = ast.ID(field.FieldName.Name)
			} else if id, ok := field.Pattern.(*ast.Identifier); ok && id == field.FieldName {
				field.Pattern = ast.ID(id.Name)
			}
			b.bindPattern(&field.Pattern, scope, declare)
			b.bindPattern(&field.Binding, scope, declare)
		}
	case *ast.LiteralPattern, *ast.WildcardPattern:
	default:
		b.visit(pattern, scope) // a member or an element is assigned
	}
}

func (b *ruleBody) singleton(name string) bool {
	target, ok := b.set.resolve(b.owner, b.module, name)
	if !ok {
		return false
	}
	module := b.set.packages[target.path]
	if target.path == b.owner {
		module = b.module
	}
	if module == nil {
		return false
	}
	for _, statement := range module.Body {
		if def, ok := statement.(*ast.StructDefinition); ok && def.ID != nil && def.ID.Name == target.name {
			return def.Kind == ast.StructKindSingleton
		}
	}
	return false
}

// structType rewrites the type name of a struct literal or pattern.
func (b *ruleBody) structType(id *ast.Identifier, scope *ruleScope) {
	if id == nil {
		return
	}
	if _, _, bound := scope.lookup(id.Name); !bound && id.Name == b.rule.Parameter.Name {
		id.Name, _ = namedType(b.construct)
		return
	}
	id.Name = b.typeName(id.Name)
}

func (b *ruleBody) typeName(name string) string {
	local, found := b.set.qualified(b.owner, b.module, name)
	if !found {
		// Undeclared, so an implicit type parameter (§7.1.5): of this method,
		// whatever the name means where the derive stands.
		return name + ruleMark
	}
	return local
}

// visit rewrites everything below slot, a pointer to a field of a node.
func (b *ruleBody) visit(slot any, scope *ruleScope) {
	b.value(reflect.ValueOf(slot).Elem(), scope)
}

func (b *ruleBody) value(slot reflect.Value, scope *ruleScope) {
	switch slot.Kind() {
	case reflect.Interface, reflect.Pointer:
		if slot.IsNil() {
			return
		}
		node, ok := slot.Interface().(ast.Node)
		if !ok {
			if slot.Kind() == reflect.Pointer {
				b.value(slot.Elem(), scope)
			}
			return
		}
		if replaced := b.node(node, scope); replaced != node {
			if value := reflect.ValueOf(replaced); value.Type().AssignableTo(slot.Type()) {
				slot.Set(value)
			} else {
				b.fail("%s cannot stand here in a derive rule", ruleLabel(node))
			}
		}
	case reflect.Struct:
		for i := range slot.NumField() {
			if slot.Type().Field(i).IsExported() {
				b.value(slot.Field(i), scope)
			}
		}
	case reflect.Slice:
		for i := range slot.Len() {
			b.value(slot.Index(i), scope)
		}
	}
}

func (b *ruleBody) children(node ast.Node, scope *ruleScope) ast.Node {
	b.value(reflect.ValueOf(node).Elem(), scope)
	return node
}

// node rewrites a node in the position of an expression, a statement or a
// type, and returns what stands there now.
func (b *ruleBody) node(node ast.Node, scope *ruleScope) ast.Node {
	if node != nil && node.Span().Start.Line != 0 {
		b.at = node
	}
	switch n := node.(type) {
	case *ast.Identifier:
		return b.identifier(n, scope)
	case *ast.SimpleTypeExpression:
		return b.simpleType(n, scope)
	case *ast.MemberAccessExpression:
		return b.member(n, scope)
	case *ast.ImplicitMemberExpression:
		if first, _, ok := scope.lookup(implicit); ok && first != "" {
			return b.freeName(ast.NewMemberAccessExpression(ast.ID(first), n.Member), scope)
		}
	case *ast.StructLiteral:
		return b.structLiteral(n, scope)
	case *ast.StructFieldInitializer:
		if n.Value == nil && n.Name != nil {
			n.Value, n.IsShorthand = ast.ID(n.Name.Name), false
		}
		b.visit(&n.Value, scope)
	case *ast.AssignmentExpression:
		b.visit(&n.Right, scope)
		b.bindPattern(&n.Left, scope, n.Operator == ast.AssignmentDeclare)
	case *ast.FunctionDefinition:
		b.function(n, scope)
	case *ast.LambdaExpression:
		inner := scope.inner()
		b.generics(n.GenericParams, inner)
		for _, param := range n.Params {
			b.visit(&param.ParamType, inner)
		}
		b.visit(&n.ReturnType, inner)
		b.visit(&n.WhereClause, inner)
		b.parameters(n.Params, inner)
		if len(n.Params) != 0 {
			inner.names[implicit] = b.firstParameter(n.Params)
		}
		b.visit(&n.Body, inner)
	case *ast.BlockExpression:
		n.Body = b.statements(n.Body, scope.inner())
	case *ast.IteratorLiteral:
		inner := scope.inner()
		if n.Binding != nil {
			b.bindPattern(&n.Binding, inner, true)
		} else {
			inner.names["gen"] = "gen" // the driver's name when none is given
		}
		b.visit(&n.ElementType, scope)
		n.Body = b.statements(n.Body, inner)
	case *ast.IfExpression:
		inner := scope.inner()
		b.visit(&n.IfCondition, inner)
		b.visit(&n.IfBody, inner)
		b.visit(&n.ElseIfClauses, scope)
		b.visit(&n.ElseBody, scope)
	case *ast.ElseIfClause:
		return b.children(n, scope.inner())
	case *ast.WhileLoop:
		inner := scope.inner()
		b.visit(&n.Condition, inner)
		b.visit(&n.Body, inner)
	case *ast.ForLoop:
		b.visit(&n.Iterable, scope)
		inner := scope.inner()
		b.bindPattern(&n.Pattern, inner, true)
		b.visit(&n.Body, inner)
	case *ast.MatchExpression:
		b.visit(&n.Subject, scope)
		n.Clauses = b.clauses(n.Clauses, scope)
	case *ast.MatchClause:
		inner := scope.inner()
		b.bindPattern(&n.Pattern, inner, true)
		b.visit(&n.Guard, inner)
		b.visit(&n.Body, inner)
	case *ast.OrElseExpression:
		b.visit(&n.Expression, scope)
		inner := scope.inner()
		b.bindPattern(&n.ErrorBinding, inner, true)
		b.visit(&n.Handler, inner)
	case *ast.BreakpointExpression:
		b.visit(&n.Body, scope)
	case *ast.BreakStatement:
		b.visit(&n.Value, scope)
	case *ast.ContinueStatement:
	case *ast.ImportStatement, *ast.DynImportStatement, *ast.StructDefinition, *ast.UnionDefinition,
		*ast.InterfaceDefinition, *ast.TypeAliasDefinition, *ast.ImplementationDefinition, *ast.MethodsDefinition,
		*ast.ExternFunctionBody, *ast.PreludeStatement, *ast.DeriveRuleDefinition:
		b.fail("%s cannot stand in a method of a derive rule: write it beside the rule", ruleLabel(node))
	default:
		return b.children(node, scope)
	}
	return node
}

func ruleLabel(node ast.Node) string {
	switch node.(type) {
	case *ast.ImportStatement, *ast.DynImportStatement:
		return "an import"
	case *ast.StringLiteral:
		return "the name of a field"
	case *ast.MemberAccessExpression:
		return "a member"
	}
	return "a declaration of a type, method or implementation"
}

func (b *ruleBody) statements(body []ast.Statement, scope *ruleScope) []ast.Statement {
	for _, statement := range body {
		if fn, ok := statement.(*ast.FunctionDefinition); ok && fn.ID != nil {
			scope.bind(fn.ID.Name)
			fn.ID.Name += ruleMark
		}
	}
	var out []ast.Statement
	for i, statement := range body {
		each, ok := statement.(*ast.EachStatement)
		if !ok {
			b.visit(&body[i], scope)
			out = append(out, body[i])
			continue
		}
		if each.Target.Name != b.rule.Parameter.Name {
			b.at = each
			b.fail("`each %s in %s`: a rule can go through the fields of %s only", each.Binding.Name, each.Target.Name, b.rule.Parameter.Name)
			continue
		}
		if each.OfEmpty && !b.rule.IsUnion {
			b.at = each
			b.fail("`each empty %s` stands for the members of a union, and this rule is for structs", each.Binding.Name)
			continue
		}
		for index := range b.fields {
			if (b.fields[index].empty != nil) != each.OfEmpty {
				continue
			}
			copied := ast.Copy(each.Body)
			b.visit(&copied, scope.forField(each.Binding, &b.fields[index]))
			out = append(out, copied)
		}
		if i == len(body)-1 {
			out = append(out, ast.NewBlockExpression(nil)) // void: `each` has no value
		}
	}
	return out
}

func (s *ruleScope) forField(binding *ast.Identifier, field *ruleField) *ruleScope {
	return &ruleScope{outer: s, each: binding.Name, field: field}
}

func (b *ruleBody) identifier(id *ast.Identifier, scope *ruleScope) ast.Node {
	if id.TypeReceiver != nil {
		typ := id.TypeReceiver
		b.visit(&typ, scope)
		return ast.NewTypeReceiver(typ)
	}
	local, field, bound := scope.lookup(id.Name)
	switch {
	case field != nil:
		b.fail("'%s' stands for a %s: use %s.name, %s.value or %s.Type", id.Name, field.what(), id.Name, id.Name, id.Name)
	case bound:
		id.Name = local
	case b.rule.KindField != nil && id.Name == b.rule.KindField.Name:
		return ast.Str(b.kindField)
	case id.Name == b.rule.Parameter.Name:
		return ast.NewTypeReceiver(ast.Copy(b.target))
	case b.arguments[id.Name] != nil:
		return ast.NewTypeReceiver(ast.Copy(b.arguments[id.Name]))
	case id.Name == "Self" || id.Name == "void":
	default:
		name, found := b.set.qualified(b.owner, b.module, id.Name)
		if !found && b.module != b.set.module && b.set.declared(b.set.module, id.Name) {
			b.fail("the rule uses '%s', which has another meaning in this package", id.Name)
		}
		id.Name = name
	}
	return id
}

func (b *ruleBody) simpleType(typ *ast.SimpleTypeExpression, scope *ruleScope) ast.Node {
	if typ.Name == nil {
		return typ
	}
	name := typ.Name.Name
	local, field, bound := scope.lookup(name)
	if !bound && len(name) > len(".Type") && name[len(name)-len(".Type"):] == ".Type" {
		_, field, bound = scope.lookup(name[:len(name)-len(".Type")])
		if bound && field != nil {
			return ast.Copy(field.typ)
		}
		bound = false
	}
	switch {
	case field != nil:
		b.fail("'%s' stands for a %s: its type is %s.Type", name, field.what(), name)
	case bound:
		typ.Name.Name = local
	case name == b.rule.Parameter.Name:
		return ast.Copy(b.target)
	case b.arguments[name] != nil:
		return ast.Copy(b.arguments[name])
	default:
		typ.Name.Name = b.typeName(name)
	}
	return typ
}

func (b *ruleBody) member(n *ast.MemberAccessExpression, scope *ruleScope) ast.Node {
	object, isName := n.Object.(*ast.Identifier)
	member, _ := n.Member.(*ast.Identifier)
	if isName && member != nil && object.TypeReceiver == nil {
		if _, field, _ := scope.lookup(object.Name); field != nil {
			return b.fieldMember(object.Name, member.Name, field, n)
		}
		if _, _, bound := scope.lookup(object.Name); !bound && (b.rule.KindField == nil || object.Name != b.rule.KindField.Name) {
			// A qualified name: `json.parse`, or `Type.make`.
			b.visit(&n.Object, scope)
			return b.freeName(n, scope)
		}
	}
	b.visit(&n.Object, scope)
	return b.freeName(n, scope)
}

// freeName finds the function that a member call can mean (§9.4) where the
// rule stands.
func (b *ruleBody) freeName(n *ast.MemberAccessExpression, scope *ruleScope) ast.Node {
	member, ok := n.Member.(*ast.Identifier)
	if !ok || member == nil {
		return n
	}
	if local, field, bound := scope.lookup(member.Name); bound && field == nil {
		n.FreeName = local
	} else if b.module != b.set.module {
		name, found := b.set.localName(b.owner, b.module, member.Name)
		if !found {
			name = member.Name + ruleMark
		}
		n.FreeName = name
	}
	return n
}

func (b *ruleBody) fieldMember(binding, member string, field *ruleField, n *ast.MemberAccessExpression) ast.Node {
	switch member {
	case "name":
		if field.clash != "" {
			b.fail("%s", field.clash)
		}
		if field.name == "" {
			b.fail("its fields have no names, and the rule uses %s.name", binding)
		}
		b.named = true
		if field.called != "" {
			return ast.Str(field.called)
		}
		return ast.Str(field.name)
	case "value":
		switch {
		case field.empty != nil:
			return ast.Copy(field.empty)
		case field.held != "":
			return ast.ID(field.held)
		case field.member:
			b.fail("%s.value is what a value of the union holds: write `self match { case each %s => ... }`", binding, binding)
			return n
		}
		if b.receiver == "" {
			b.fail("%s.value is the field of a value, and this method has no `self`", binding)
		}
		if field.name == "" {
			return ast.Member(ast.ID(b.receiver), ast.Int(int64(field.index)))
		}
		return ast.Member(ast.ID(b.receiver), field.name)
	case "Type":
		return ast.NewTypeReceiver(ast.Copy(field.typ))
	}
	b.fail("a %s has no '%s' in a derive rule: use %s.name, %s.value or %s.Type", field.what(), member, binding, binding, binding)
	return n
}

func (f *ruleField) what() string {
	if f.member {
		return "member"
	}
	return "field"
}

func (b *ruleBody) structLiteral(n *ast.StructLiteral, scope *ruleScope) ast.Node {
	isTarget := false
	if n.StructType != nil && n.StructType.Name == b.rule.Parameter.Name {
		_, _, bound := scope.lookup(n.StructType.Name)
		isTarget = !bound
	}
	b.structType(n.StructType, scope)
	b.visit(&n.TypeArguments, scope)
	b.visit(&n.FunctionalUpdateSources, scope)
	b.visit(&n.Fields, scope)
	if isTarget && b.rule.IsUnion {
		b.fail("%s is a union, which has no literal: a value of it is a value of a member", b.rule.Parameter.Name)
		return n
	}
	if !isTarget {
		if n.Each != nil {
			b.fail("`each %s` gives the fields of %s only", n.Each.Binding.Name, b.rule.Parameter.Name)
		}
		return n
	}
	if n.Each == nil {
		if len(n.Fields) != 0 || len(n.FunctionalUpdateSources) == 0 {
			b.fail("write `%s { each field => value }`: a rule does not know the fields of %s", b.rule.Parameter.Name, b.rule.Parameter.Name)
		}
		return n
	}
	_, n.TypeArguments = namedType(ast.Copy(b.construct))
	n.IsPositional = b.kind == ast.StructKindPositional
	for index := range b.fields {
		field := &b.fields[index]
		value := ast.Copy(n.Each.Value)
		b.visit(&value, scope.forField(n.Each.Binding, field))
		initializer := ast.NewStructFieldInitializer(value, nil, false)
		if field.name != "" {
			initializer.Name = ast.ID(field.name)
		}
		n.Fields = append(n.Fields, initializer)
	}
	n.Each = nil
	return n
}
