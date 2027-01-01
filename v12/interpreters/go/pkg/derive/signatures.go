package derive

import (
	"slices"
	"strconv"

	"able/interpreter-go/pkg/ast"
)

// FillImplementationTypes gives the methods of an implementation the parameter
// types that they leave out: those that the interface declares, with the
// arguments of the implementation put in (spec 10.2.1). A type parameter of the
// interface's method comes along. What does not fit stays as it is; the checker
// reports it.
func FillImplementationTypes(module *ast.Module, packages map[string]*ast.Module) {
	if module == nil {
		return
	}
	var set *packageSet
	lookup := packageLookup{packages: packages}
	for _, statement := range module.Body {
		impl, ok := statement.(*ast.ImplementationDefinition)
		if !ok || impl.InterfaceName == nil || !slices.ContainsFunc(impl.Definitions, leavesTypesOut) {
			continue
		}
		if set == nil {
			set = newPackageSet(module, packages)
		}
		scope := moduleScope(module, lookup.importScope(module))
		declaration, _ := scope(impl.InterfaceName.Name)
		if declaration == nil {
			declaration, _ = lookup.exported(packages["able.kernel"], impl.InterfaceName.Name, map[lookupKey]bool{})
		}
		iface, ok := declaration.(*ast.InterfaceDefinition)
		if !ok {
			continue
		}
		for _, method := range impl.Definitions {
			if leavesTypesOut(method) {
				set.fillMethod(impl, iface, impl.InterfaceArgs, method, map[*ast.InterfaceDefinition]bool{})
			}
		}
	}
}

func leavesTypesOut(method *ast.FunctionDefinition) bool {
	return method != nil && method.ID != nil && slices.ContainsFunc(method.Params, func(param *ast.FunctionParameter) bool {
		return param != nil && param.ParamType == nil
	})
}

// fillMethod fills method from iface, or from an interface it is based on.
func (set *packageSet) fillMethod(impl *ast.ImplementationDefinition, iface *ast.InterfaceDefinition, args []ast.TypeExpression, method *ast.FunctionDefinition, seen map[*ast.InterfaceDefinition]bool) bool {
	owner, module := set.owner(iface)
	if module == nil || seen[iface] || len(args) != len(iface.GenericParams) {
		return false
	}
	seen[iface] = true
	bindings := selfPatternBindings(iface.SelfTypePattern, impl.TargetType)
	for i, param := range iface.GenericParams {
		if param != nil && param.Name != nil {
			bindings[param.Name.Name] = args[i]
		}
	}
	for _, signature := range iface.Signatures {
		if signature != nil && signature.Name != nil && signature.Name.Name == method.ID.Name {
			return set.fillFrom(impl, signature, owner, module, bindings, method)
		}
	}
	for _, base := range iface.BaseInterfaces {
		name, baseArgs := namedType(base)
		lookup := packageLookup{packages: set.packages}
		declaration, _ := moduleScope(module, lookup.importScope(module))(name)
		if declaration == nil {
			declaration, _ = lookup.exported(set.packages["able.kernel"], name, map[lookupKey]bool{})
		}
		if of, ok := declaration.(*ast.InterfaceDefinition); ok {
			here := make([]ast.TypeExpression, len(baseArgs))
			for i, arg := range baseArgs {
				here[i] = set.typeHere(owner, module, arg, bindings)
			}
			if set.fillMethod(impl, of, here, method, seen) {
				return true
			}
		}
	}
	return false
}

func (set *packageSet) fillFrom(impl *ast.ImplementationDefinition, signature *ast.FunctionSignature, owner string, module *ast.Module, bindings map[string]ast.TypeExpression, method *ast.FunctionDefinition) bool {
	declared := signature.Params
	if method.IsMethodShorthand {
		if len(declared) == 0 {
			return false
		}
		declared = declared[1:]
	}
	if len(declared) != len(method.Params) {
		return false
	}
	set.bindMethodParameters(impl, signature, declared, owner, module, bindings, method)
	for i, param := range method.Params {
		if param == nil || param.ParamType != nil || declared[i] == nil || declared[i].ParamType == nil {
			continue
		}
		typ := set.typeHere(owner, module, declared[i].ParamType, bindings)
		if param.Name != nil {
			ast.Walk(typ, func(node ast.Node) bool {
				ast.SetSpan(node, param.Name.(ast.Node).Span())
				return true
			})
		}
		param.ParamType = typ
	}
	return true
}

// bindMethodParameters relates the type parameters of the interface's method
// to those of method. One that method does not name is added to it.
func (set *packageSet) bindMethodParameters(impl *ast.ImplementationDefinition, signature *ast.FunctionSignature, declared []*ast.FunctionParameter, owner string, module *ast.Module, bindings map[string]ast.TypeExpression, method *ast.FunctionDefinition) {
	own := set.methodTypeParameters(signature, owner, module, bindings)
	if len(own) == 0 {
		return
	}
	if len(method.GenericParams) == len(own) {
		for i, param := range method.GenericParams {
			bindings[own[i].Name.Name] = ast.Ty(param.Name.Name)
		}
		return
	}
	if len(method.GenericParams) != 0 {
		return
	}
	// A type that the method writes may name one: `f: A -> C` for `f: A -> B`.
	open := map[string]bool{}
	for _, param := range own {
		open[param.Name.Name] = true
	}
	written := map[string]string{}
	for i, param := range method.Params {
		if param != nil && param.ParamType != nil && declared[i] != nil {
			nameParameters(declared[i].ParamType, param.ParamType, open, written)
		}
	}
	nameParameters(signature.ReturnType, method.ReturnType, open, written)
	taken := map[string]bool{}
	ast.Walk(impl, func(node ast.Node) bool {
		if simple, ok := node.(*ast.SimpleTypeExpression); ok && simple.Name != nil {
			taken[simple.Name.Name] = true
		}
		return true
	})
	for _, param := range own {
		name := written[param.Name.Name]
		for next := 0; name == ""; next++ {
			name = param.Name.Name
			if next != 0 {
				name += strconv.Itoa(next)
			}
			if taken[name] {
				name = ""
			}
		}
		taken[name] = true
		bindings[param.Name.Name] = ast.Ty(name)
	}
	for _, param := range own {
		name := bindings[param.Name.Name].(*ast.SimpleTypeExpression).Name.Name
		var constraints []*ast.InterfaceConstraint
		for _, constraint := range param.Constraints {
			if constraint != nil {
				constraints = append(constraints, ast.NewInterfaceConstraint(set.typeHere(owner, module, constraint.InterfaceType, bindings)))
			}
		}
		added := ast.Copy(param)
		added.Name, added.Constraints = ast.ID(name), constraints
		ast.SetSpan(added, method.ID.Span())
		method.GenericParams = append(method.GenericParams, added)
	}
	for _, where := range signature.WhereClause {
		name, args := namedType(where.TypeParam)
		if len(args) != 0 || !slices.ContainsFunc(own, func(param *ast.GenericParameter) bool { return param.Name.Name == name }) {
			continue
		}
		var constraints []*ast.InterfaceConstraint
		for _, constraint := range where.Constraints {
			constraints = append(constraints, ast.NewInterfaceConstraint(set.typeHere(owner, module, constraint.InterfaceType, bindings)))
		}
		method.WhereClause = append(method.WhereClause, ast.NewWhereClauseConstraint(set.typeHere(owner, module, where.TypeParam, bindings), constraints))
	}
}

// methodTypeParameters lists the type parameters of a signature, written or
// inferred (spec 7.1.5).
func (set *packageSet) methodTypeParameters(signature *ast.FunctionSignature, owner string, module *ast.Module, bindings map[string]ast.TypeExpression) []*ast.GenericParameter {
	var params []*ast.GenericParameter
	for _, param := range signature.GenericParams {
		if param != nil && param.Name != nil {
			params = append(params, param)
		}
	}
	if len(params) != 0 {
		return params
	}
	seen := map[string]bool{}
	ast.Walk(signature, func(node ast.Node) bool {
		if _, body := node.(*ast.BlockExpression); body {
			return false
		}
		simple, ok := node.(*ast.SimpleTypeExpression)
		if !ok || simple.Name == nil || seen[simple.Name.Name] || !ast.IsTypeParameterName(simple.Name.Name) {
			return true
		}
		name := simple.Name.Name
		seen[name] = true
		if _, known := set.resolve(owner, module, name); !known && bindings[name] == nil {
			params = append(params, ast.NewGenericParameter(ast.ID(name), nil))
		}
		return true
	})
	return params
}

// nameParameters finds the names that written has where declared has one of
// the open type parameters.
func nameParameters(declared, written ast.TypeExpression, open map[string]bool, names map[string]string) {
	if declared == nil || written == nil {
		return
	}
	if simple, ok := declared.(*ast.SimpleTypeExpression); ok {
		if name, args := namedType(written); simple.Name != nil && open[simple.Name.Name] && len(args) == 0 && ast.IsTypeParameterName(name) {
			names[simple.Name.Name] = name
		}
		return
	}
	pair := func(a, b []ast.TypeExpression) {
		for i := range min(len(a), len(b)) {
			nameParameters(a[i], b[i], open, names)
		}
	}
	switch typ := declared.(type) {
	case *ast.GenericTypeExpression:
		if other, ok := written.(*ast.GenericTypeExpression); ok {
			pair(typ.Arguments, other.Arguments[max(0, len(other.Arguments)-len(typ.Arguments)):])
		}
	case *ast.NullableTypeExpression:
		if other, ok := written.(*ast.NullableTypeExpression); ok {
			nameParameters(typ.InnerType, other.InnerType, open, names)
		}
	case *ast.ResultTypeExpression:
		if other, ok := written.(*ast.ResultTypeExpression); ok {
			nameParameters(typ.InnerType, other.InnerType, open, names)
		}
	case *ast.UnionTypeExpression:
		if other, ok := written.(*ast.UnionTypeExpression); ok {
			pair(typ.Members, other.Members)
		}
	case *ast.FunctionTypeExpression:
		if other, ok := written.(*ast.FunctionTypeExpression); ok {
			pair(typ.ParamTypes, other.ParamTypes)
			nameParameters(typ.ReturnType, other.ReturnType, open, names)
		}
	}
}

// selfPatternBindings relates the names in `interface I for Pattern` to the
// target of an implementation.
func selfPatternBindings(pattern, target ast.TypeExpression) map[string]ast.TypeExpression {
	bindings := map[string]ast.TypeExpression{}
	name, args := namedType(pattern)
	if name == "" {
		return bindings
	}
	if len(args) == 0 {
		bindings[name] = ast.Ty("Self")
		return bindings
	}
	if ast.IsTypeParameterName(name) {
		bindings[name] = target
		return bindings
	}
	_, held := namedType(target)
	for i := range min(len(args), len(held)) {
		if inner, more := namedType(args[i]); inner != "" && len(more) == 0 {
			bindings[inner] = held[i]
		}
	}
	return bindings
}

// typeHere writes a type of the package owner in names of this one, with
// bindings put in for names.
func (set *packageSet) typeHere(owner string, module *ast.Module, typ ast.TypeExpression, bindings map[string]ast.TypeExpression) ast.TypeExpression {
	keep := make(map[string]bool, len(bindings))
	for name := range bindings {
		keep[name] = true
	}
	return applied(ast.Copy(substitute(set.typeOf(owner, module, typ, keep), bindings)))
}

// applied joins the arguments of a constructor put in for a name: `F V` with
// `HashMap K` for F is `HashMap K V`.
func applied(typ ast.TypeExpression) ast.TypeExpression {
	ast.Walk(typ, func(node ast.Node) bool {
		if outer, ok := node.(*ast.GenericTypeExpression); ok {
			for {
				inner, nested := outer.Base.(*ast.GenericTypeExpression)
				if !nested {
					break
				}
				outer.Base = inner.Base
				outer.Arguments = append(slices.Clone(inner.Arguments), outer.Arguments...)
			}
		}
		return true
	})
	return typ
}
