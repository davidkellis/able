package parser

import (
	"fmt"
	"reflect"

	"able/interpreter-go/pkg/ast"
)

// `import pkg.{Type.fn::name}` and `import pkg.{Type.fn}` (spec 9.3) bring a
// type-qualified function into scope. Both map to an import of Type under a
// name no source can spell; free uses of `name`, or of `Type.fn`, in the scope
// of the import become calls through that name. Overloads, type arguments and
// partial application therefore behave as in `Type.fn(...)`.

// staticImport is the function a name in scope stands for. A nil *staticImport
// in a frame is an ordinary binding that shadows the import.
type staticImport struct {
	owner string // the hidden import name of the type
	fn    *ast.Identifier
}

type staticImportScope struct {
	frames []map[string]*staticImport
	next   int
}

// resolveStaticImports rewrites the module when it has such an import.
func resolveStaticImports(module *ast.Module) error {
	s := &staticImportScope{}
	s.push()
	for _, imp := range module.Imports {
		s.declareImport(imp.Selectors)
	}
	for _, stmt := range module.Body {
		if imp, ok := stmt.(*ast.DynImportStatement); ok {
			s.declareImport(imp.Selectors)
		}
	}
	for _, stmt := range module.Body {
		var names []string
		switch def := stmt.(type) {
		case *ast.FunctionDefinition:
			names = []string{def.ID.Name}
		case *ast.AssignmentExpression:
			if def.Operator == ast.AssignmentDeclare {
				names = boundNames(def.Left)
			}
		}
		for _, name := range names {
			if s.frames[0][name] != nil {
				return fmt.Errorf("parser: '%s' is both imported and declared in this file", name)
			}
		}
	}
	for i := range module.Body {
		s.visit(reflect.ValueOf(&module.Body[i]).Elem())
	}
	return nil
}

func (s *staticImportScope) push(names ...string) {
	frame := map[string]*staticImport{}
	for _, name := range names {
		frame[name] = nil
	}
	s.frames = append(s.frames, frame)
}

func (s *staticImportScope) pop() { s.frames = s.frames[:len(s.frames)-1] }

func (s *staticImportScope) shadow(names []string) {
	for _, name := range names {
		s.frames[len(s.frames)-1][name] = nil
	}
}

func (s *staticImportScope) declareImport(selectors []*ast.ImportSelector) {
	frame := s.frames[len(s.frames)-1]
	for _, selector := range selectors {
		if selector == nil || selector.Name == nil {
			continue
		}
		local := selector.Name.Name
		if selector.Alias != nil {
			local = selector.Alias.Name
		}
		if selector.Member == nil {
			if _, exists := frame[local]; !exists {
				frame[local] = nil
			}
			continue
		}
		if selector.Alias == nil {
			local += "." + selector.Member.Name
		}
		s.next++
		owner := fmt.Sprintf("%s$static%d", selector.Name.Name, s.next)
		frame[local] = &staticImport{owner: owner, fn: selector.Member}
		selector.Alias = ast.NewIdentifier(owner)
		ast.SetSpan(selector.Alias, selector.Name.Span())
	}
}

// lookup returns the import that name denotes. Type is the qualifier of a
// `Type.fn` name: a nearer binding of it hides the import.
func (s *staticImportScope) lookup(name, qualifier string) *staticImport {
	for i := len(s.frames) - 1; i >= 0; i-- {
		if found, exists := s.frames[i][name]; exists {
			return found
		}
		if _, exists := s.frames[i][qualifier]; exists && qualifier != "" {
			return nil
		}
	}
	return nil
}

func (s *staticImportScope) member(target *staticImport, at ast.Node) *ast.MemberAccessExpression {
	owner, fn := ast.NewIdentifier(target.owner), ast.NewIdentifier(target.fn.Name)
	access := ast.NewMemberAccessExpression(owner, fn)
	for _, node := range []ast.Node{owner, fn, access} {
		ast.SetSpan(node, at.Span())
	}
	return access
}

var (
	expressionType = reflect.TypeOf((*ast.Expression)(nil)).Elem()
	statementType  = reflect.TypeOf((*ast.Statement)(nil)).Elem()
)

// visit rewrites the uses below value. Only an identifier in an expression or
// statement position is a use; names, patterns and targets are typed otherwise.
func (s *staticImportScope) visit(value reflect.Value) {
	switch value.Kind() {
	case reflect.Interface:
		if value.IsNil() {
			return
		}
		if id, ok := value.Interface().(*ast.Identifier); ok {
			if value.Type() != expressionType && value.Type() != statementType || id.TypeReceiver != nil {
				return
			}
			if target := s.lookup(id.Name, ""); target != nil {
				value.Set(reflect.ValueOf(s.member(target, id)))
			}
			return
		}
		s.visit(value.Elem())
	case reflect.Pointer:
		if value.IsNil() {
			return
		}
		if value.Type() == reflect.TypeOf((*ast.Identifier)(nil)) {
			return
		}
		if value.CanInterface() && s.scoped(value.Interface()) {
			return
		}
		s.visit(value.Elem())
	case reflect.Struct:
		for i := 0; i < value.NumField(); i++ {
			if value.Type().Field(i).IsExported() {
				s.visit(value.Field(i))
			}
		}
	case reflect.Slice:
		if value.Type().Elem().Kind() == reflect.Uint8 {
			return
		}
		for i := 0; i < value.Len(); i++ {
			s.visit(value.Index(i))
		}
	}
}

func (s *staticImportScope) field(owner any, names ...string) {
	for _, name := range names {
		s.visit(reflect.ValueOf(owner).Elem().FieldByName(name))
	}
}

// scoped visits the nodes that bind names or qualify a member. It reports
// false for a node without a rule of its own.
func (s *staticImportScope) scoped(node any) bool {
	switch n := node.(type) {
	case ast.TypeExpression:
		return true
	case *ast.MemberAccessExpression:
		if owner, ok := n.Object.(*ast.Identifier); ok && owner.TypeReceiver == nil {
			if fn, named := n.Member.(*ast.Identifier); named && !n.Safe {
				if target := s.lookup(owner.Name+"."+fn.Name, owner.Name); target != nil {
					renamed := ast.NewIdentifier(target.owner)
					ast.SetSpan(renamed, owner.Span())
					n.Object = renamed
					return true
				}
			}
		}
		s.field(n, "Object")
	case *ast.StructFieldInitializer:
		if n.Value == nil && n.Name != nil {
			if target := s.lookup(n.Name.Name, ""); target != nil {
				n.Value, n.IsShorthand = s.member(target, n.Name), false
			}
			return true
		}
		s.field(n, "Value")
	case *ast.FunctionDefinition:
		s.push(parameterNames(n.Params)...)
		s.field(n, "Body")
		s.pop()
	case *ast.FunctionSignature:
		s.push(parameterNames(n.Params)...)
		s.field(n, "DefaultImpl")
		s.pop()
	case *ast.LambdaExpression:
		s.push(parameterNames(n.Params)...)
		s.field(n, "Body")
		s.pop()
	case *ast.BlockExpression:
		s.push()
		s.statements(n.Body)
		s.pop()
	case *ast.IteratorLiteral:
		s.push()
		if n.Binding != nil {
			s.shadow([]string{n.Binding.Name})
		}
		s.statements(n.Body)
		s.pop()
	case *ast.IfExpression:
		s.push()
		s.condition(n, "IfCondition", n.IfCondition)
		s.field(n, "IfBody")
		s.pop()
		for _, clause := range n.ElseIfClauses {
			s.push()
			s.condition(clause, "Condition", clause.Condition)
			s.field(clause, "Body")
			s.pop()
		}
		s.field(n, "ElseBody")
	case *ast.WhileLoop:
		s.push()
		s.condition(n, "Condition", n.Condition)
		s.field(n, "Body")
		s.pop()
	case *ast.ForLoop:
		s.field(n, "Iterable")
		s.push(boundNames(n.Pattern)...)
		s.field(n, "Body")
		s.pop()
	case *ast.MatchClause:
		s.push(boundNames(n.Pattern)...)
		s.field(n, "Guard", "Body")
		s.pop()
	case *ast.OrElseExpression:
		s.field(n, "Expression")
		s.push()
		if n.ErrorBinding != nil {
			s.shadow([]string{n.ErrorBinding.Name})
		}
		s.field(n, "Handler")
		s.pop()
	default:
		return false
	}
	return true
}

// condition visits a condition, whose declarations are in scope in its body.
func (s *staticImportScope) condition(owner any, field string, condition ast.Expression) {
	s.field(owner, field)
	if condition == nil {
		return
	}
	ast.Walk(condition, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.LambdaExpression, *ast.BlockExpression:
			return false
		case *ast.AssignmentExpression:
			s.shadow(boundNames(n.Left))
		}
		return true
	})
}

// statements visits a block's statements. A local function is in scope in the
// whole block; an import or a variable from its statement on.
func (s *staticImportScope) statements(body []ast.Statement) {
	for _, stmt := range body {
		if fn, ok := stmt.(*ast.FunctionDefinition); ok && fn.ID != nil {
			s.shadow([]string{fn.ID.Name})
		}
	}
	for i := range body {
		switch stmt := body[i].(type) {
		case *ast.ImportStatement:
			s.declareImport(stmt.Selectors)
			continue
		case *ast.DynImportStatement:
			s.declareImport(stmt.Selectors)
			continue
		}
		s.visit(reflect.ValueOf(&body[i]).Elem())
		value, _ := body[i].(ast.Expression)
		for {
			assignment, ok := value.(*ast.AssignmentExpression)
			if !ok {
				break
			}
			s.shadow(boundNames(assignment.Left))
			value = assignment.Right
		}
	}
}

func parameterNames(params []*ast.FunctionParameter) []string {
	var names []string
	for _, param := range params {
		if param != nil {
			names = append(names, boundNames(param.Name)...)
		}
	}
	return names
}

// boundNames lists the names a pattern or assignment target binds.
func boundNames(target any) []string {
	switch p := target.(type) {
	case *ast.Identifier:
		if p != nil {
			return []string{p.Name}
		}
	case *ast.TypedPattern:
		return boundNames(p.Pattern)
	case *ast.ArrayPattern:
		var names []string
		for _, element := range p.Elements {
			names = append(names, boundNames(element)...)
		}
		return append(names, boundNames(p.RestPattern)...)
	case *ast.StructPattern:
		var names []string
		for _, field := range p.Fields {
			names = append(names, boundNames(field.Pattern)...)
			names = append(names, boundNames(field.Binding)...)
			if field.Pattern == nil && field.Binding == nil {
				names = append(names, boundNames(field.FieldName)...)
			}
		}
		return names
	}
	return nil
}
