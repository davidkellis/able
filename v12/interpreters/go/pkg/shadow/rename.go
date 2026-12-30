package shadow

import (
	"reflect"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// renamer rewrites the names of one module. types holds every type name the
// module can see besides the language's, so a type parameter of that name
// gets an identity of its own as well.
type renamer struct {
	marking *marking
	types   map[string]bool
	seen    map[ast.Node]bool
}

func (m *marking) markModule(module *ast.Module, scope names) {
	r := &renamer{marking: m, types: declaredTypes(module), seen: map[ast.Node]bool{}}
	for _, imp := range module.Imports {
		if imp == nil {
			continue
		}
		for _, selector := range imp.Selectors {
			if selector != nil && selector.Name != nil {
				local := selector.Name
				if selector.Alias != nil {
					local = selector.Alias
				}
				if m.exportsType(pathName(imp.PackagePath), selector.Name.Name) {
					r.types[local.Name] = true
				}
			}
		}
	}
	for _, imp := range module.Imports {
		r.importStatement(imp, scope)
	}
	for _, export := range module.Exports {
		if export != nil {
			r.identifier(export.Name, scope)
		}
	}
	for _, stmt := range module.Body {
		r.node(stmt, scope)
	}
}

func (r *renamer) importStatement(imp *ast.ImportStatement, scope names) {
	if imp == nil {
		return
	}
	r.aliasSelectors(imp, scope)
	exported := r.marking.exported(pathName(imp.PackagePath))
	for _, selector := range imp.Selectors {
		if selector == nil || selector.Name == nil {
			continue
		}
		if selector.Alias != nil && !r.seen[selector.Alias] {
			r.identifier(selector.Alias, scope)
		}
		r.identifier(selector.Name, exported)
	}
}

func (r *renamer) identifier(id *ast.Identifier, scope names) {
	if id == nil {
		return
	}
	if marked, ok := scope[id.Name]; ok {
		id.Name = marked
	} else if marked, ok := scope[valueKey(id.Name)]; ok {
		id.Name = marked
	}
}

func (r *renamer) nodes(value reflect.Value, scope names) {
	switch value.Kind() {
	case reflect.Interface, reflect.Pointer:
		if value.IsNil() {
			return
		}
		if value.CanInterface() {
			if node, ok := value.Interface().(ast.Node); ok {
				r.node(node, scope)
				return
			}
		}
		r.nodes(value.Elem(), scope)
	case reflect.Struct:
		for i := 0; i < value.NumField(); i++ {
			if value.Type().Field(i).IsExported() {
				r.nodes(value.Field(i), scope)
			}
		}
	case reflect.Slice:
		for i := 0; i < value.Len(); i++ {
			r.nodes(value.Index(i), scope)
		}
	}
}

func (r *renamer) children(node ast.Node, scope names) {
	value := reflect.ValueOf(node)
	if value.Kind() == reflect.Pointer && !value.IsNil() {
		r.nodes(value.Elem(), scope)
	}
}

func (r *renamer) node(node ast.Node, scope names) {
	if node == nil || r.seen[node] {
		return
	}
	r.seen[node] = true
	switch n := node.(type) {
	case *ast.Identifier:
		r.identifier(n, scope)
		return
	case *ast.ImportStatement:
		r.importStatement(n, scope)
		return
	case *ast.SimpleTypeExpression:
		r.typeName(n.Name, scope)
	case *ast.StructLiteral:
		r.typeName(n.StructType, scope)
	case *ast.StructPattern:
		r.typeName(n.StructType, scope)
	case *ast.DynImportStatement:
		return
	case *ast.BlockExpression:
		if n == nil {
			return
		}
		scope = r.blockScope(n, scope)
	case *ast.StructDefinition:
		scope = r.parameters(n.GenericParams, scope)
	case *ast.UnionDefinition:
		scope = r.parameters(n.GenericParams, scope)
	case *ast.TypeAliasDefinition:
		r.typePosition(n.ID, scope)
		scope = r.parameters(n.GenericParams, scope)
	case *ast.InterfaceDefinition:
		scope = r.parameters(n.GenericParams, scope)
		for _, signature := range n.Signatures {
			if signature != nil {
				r.keep(signature.Name)
			}
		}
	case *ast.ImplementationDefinition:
		scope = r.parameters(n.GenericParams, scope)
		r.typeName(n.InterfaceName, scope)
		r.keepMethodNames(n.Definitions)
	case *ast.MethodsDefinition:
		scope = r.parameters(n.GenericParams, scope)
		r.keepMethodNames(n.Definitions)
	case *ast.FunctionDefinition:
		scope = r.parameters(n.GenericParams, scope)
	case *ast.FunctionSignature:
		scope = r.parameters(n.GenericParams, scope)
	case *ast.LambdaExpression:
		scope = r.parameters(n.GenericParams, scope)
	case *ast.StructFieldDefinition:
		r.keep(n.Name)
	case *ast.StructFieldInitializer:
		if n.Name != nil {
			if marked, ok := scope[n.Name.Name]; ok && n.IsShorthand {
				// `Widget { Add }` reads the binding `Add` into field Add.
				value := ast.ID(marked)
				ast.SetSpan(value, n.Name.Span())
				n.Value, n.IsShorthand = value, false
			}
			r.keep(n.Name)
		}
	case *ast.StructPatternField:
		if id, ok := n.Pattern.(*ast.Identifier); ok && id == n.FieldName && id != nil {
			if marked, ok := scope[id.Name]; ok {
				binding := ast.ID(marked)
				ast.SetSpan(binding, id.Span())
				n.Pattern = binding
			}
		}
		r.keep(n.FieldName)
	case *ast.ImplicitMemberExpression:
		r.keep(n.Member)
	case *ast.MemberAccessExpression:
		if member, ok := n.Member.(*ast.Identifier); ok && member != nil {
			if object, ok := n.Object.(*ast.Identifier); ok && object != nil {
				r.typePosition(object, scope) // Type.member; a function has none
				if marked, ok := scope[object.Name+"."+member.Name]; ok {
					member.Name = strings.TrimPrefix(marked, object.Name+".")
				}
			}
			r.keep(member)
		}
	}
	r.children(node, scope)
}

// keep leaves a field, member or method name as written.
func (r *renamer) keep(id *ast.Identifier) {
	if id != nil {
		r.seen[id] = true
	}
}

func (r *renamer) keepMethodNames(definitions []*ast.FunctionDefinition) {
	for _, def := range definitions {
		if def != nil {
			r.keep(def.ID)
		}
	}
}

// parameters extends scope with the declaration's type parameters. One named
// like a visible type hides it, so it is marked; one that is not hides
// nothing and keeps its name.
func (r *renamer) parameters(params []*ast.GenericParameter, scope names) names {
	var inner names
	for _, param := range params {
		if param == nil || param.Name == nil {
			continue
		}
		name := param.Name.Name
		if _, outer := scope[name]; !outer && !isLanguageName(name) && !r.types[name] {
			continue
		}
		if inner == nil {
			inner = copyNames(scope)
		}
		inner[name] = Marked(name)
	}
	if inner == nil {
		return scope
	}
	return inner
}

func (r *renamer) blockScope(block *ast.BlockExpression, scope names) names {
	copied := false
	for _, stmt := range block.Body {
		imp, ok := stmt.(*ast.ImportStatement)
		if !ok {
			continue
		}
		if !copied {
			scope, copied = copyNames(scope), true
		}
		r.marking.importNames(imp, scope, nil)
	}
	return scope
}

func copyNames(scope names) names {
	out := make(names, len(scope)+1)
	for name, marked := range scope {
		out[name] = marked
	}
	return out
}
