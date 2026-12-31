package derive

import "able/interpreter-go/pkg/ast"

// The kernel holds an i32 range in one struct (Range) and a range of any other
// integer type in another (IntegerRange). `methods Range T` and
// `impl I for Range T` mean both (spec 8.2.5): the declaration becomes one for
// IntegerRange T, and a copy for Range in which T is i32.

const integerRangeStruct = "IntegerRange"

// expandRangeTargets rewrites those declarations and reports whether the module
// needs the kernel's IntegerRange.
func expandRangeTargets(module *ast.Module, lookup Lookup, packages map[string]*ast.Module, origins map[ast.Node]string) bool {
	found := false
	for _, stmt := range module.Body {
		if target := declarationTarget(stmt); target != nil && rangeElement(*target) != nil {
			found = true
		}
	}
	if !found {
		return false
	}
	if decl, _ := lookup("Range"); decl != nil {
		if def, ok := decl.(*ast.StructDefinition); !ok || len(def.GenericParams) != 0 {
			return false // The module's name for something else.
		}
	}
	needed, bounds := false, &i32Interfaces{packages: packages}
	body := make([]ast.Statement, 0, len(module.Body)+1)
	for _, stmt := range module.Body {
		body = append(body, stmt)
		target := declarationTarget(stmt)
		if target == nil {
			continue
		}
		element := rangeElement(*target)
		if element == nil {
			continue
		}
		name := simpleName(element)
		if name == "i32" {
			*target = respan(ast.Ty("Range"), *target)
			continue
		}
		parameter := name != "" && (declaresParameter(stmt, name) || !knownTypeName(name, lookup))
		if parameter && namedImplementation(stmt) {
			continue // Two declarations cannot share its name.
		}
		if parameter {
			if special := specialForI32(module, stmt, name, bounds, origins); special != nil {
				body = append(body, special)
			}
		}
		base := respan(ast.Ty(kernelName(integerRangeStruct)), *target)
		*target = respan(ast.Gen(base, element), *target)
		needed = true
	}
	module.Body = body
	return needed
}

// integerRangeImport names the kernel's private struct.
func integerRangeImport() *ast.ImportStatement {
	selector := ast.NewImportSelector(ast.ID(integerRangeStruct), ast.ID(kernelName(integerRangeStruct)))
	imp := ast.NewImportStatement([]*ast.Identifier{ast.ID("able"), ast.ID("kernel")}, false, []*ast.ImportSelector{selector}, nil)
	imp.ForRule = true
	return imp
}

func respan[T ast.Node](node T, like ast.Node) T {
	ast.SetSpan(node, like.Span())
	return node
}

func namedImplementation(stmt ast.Statement) bool {
	impl, ok := stmt.(*ast.ImplementationDefinition)
	return ok && impl.ImplName != nil
}

func declarationTarget(stmt ast.Statement) *ast.TypeExpression {
	switch stmt := stmt.(type) {
	case *ast.MethodsDefinition:
		return &stmt.TargetType
	case *ast.ImplementationDefinition:
		if !stmt.Derived {
			return &stmt.TargetType
		}
	}
	return nil
}

// rangeElement is X of the target `Range X`.
func rangeElement(target ast.TypeExpression) ast.TypeExpression {
	if name, args := namedType(target); name == "Range" && len(args) == 1 {
		return args[0]
	}
	return nil
}

func simpleName(expr ast.TypeExpression) string {
	if simple, ok := expr.(*ast.SimpleTypeExpression); ok && simple.Name != nil {
		return simple.Name.Name
	}
	return ""
}

func declaresParameter(stmt ast.Statement, name string) bool {
	var params []*ast.GenericParameter
	switch stmt := stmt.(type) {
	case *ast.MethodsDefinition:
		params = stmt.GenericParams
	case *ast.ImplementationDefinition:
		params = stmt.GenericParams
	}
	for _, param := range params {
		if param != nil && param.Name != nil && param.Name.Name == name {
			return true
		}
	}
	return false
}

// specialForI32 is the declaration with i32 for the parameter, without what the
// module declares for i32 ranges itself; nil if nothing is left.
func specialForI32(module *ast.Module, stmt ast.Statement, parameter string, bounds *i32Interfaces, origins map[ast.Node]string) ast.Statement {
	copied := ast.Copy(stmt)
	if len(origins) != 0 {
		var nodes []ast.Node
		ast.Walk(stmt, func(node ast.Node) bool { nodes = append(nodes, node); return true })
		index := 0
		ast.Walk(copied, func(node ast.Node) bool {
			if index < len(nodes) && origins[nodes[index]] != "" {
				origins[node] = origins[nodes[index]]
			}
			index++
			return true
		})
	}
	switch copied := copied.(type) {
	case *ast.MethodsDefinition:
		copied.TargetType = respan(ast.Ty("Range"), stmt)
		if !bounds.haveAll(copied.GenericParams, copied.WhereClause, parameter) {
			return nil
		}
		copied.GenericParams, copied.WhereClause = withoutParameter(copied.GenericParams, copied.WhereClause, parameter)
		var kept []*ast.FunctionDefinition
		for _, method := range copied.Definitions {
			if method == nil || method.ID == nil || !bounds.haveAll(nil, method.WhereClause, parameter) {
				continue
			}
			if !declaresForI32(module, func(own ast.Statement) bool {
				block, ok := own.(*ast.MethodsDefinition)
				return ok && definesMethod(block.Definitions, method.ID.Name)
			}) {
				_, method.WhereClause = withoutParameter(nil, method.WhereClause, parameter)
				kept = append(kept, method)
			}
		}
		if copied.Definitions = kept; len(kept) == 0 {
			return nil
		}
		copied.I32Range = true
		useI32(copied, parameter)
		return copied
	case *ast.ImplementationDefinition:
		copied.TargetType = respan(ast.Ty("Range"), stmt)
		if !bounds.haveAll(copied.GenericParams, copied.WhereClause, parameter) {
			return nil
		}
		copied.GenericParams, copied.WhereClause = withoutParameter(copied.GenericParams, copied.WhereClause, parameter)
		if declaresForI32(module, func(own ast.Statement) bool {
			impl, ok := own.(*ast.ImplementationDefinition)
			return ok && impl.ImplName == nil && impl.InterfaceName != nil && impl.InterfaceName.Name == copied.InterfaceName.Name
		}) {
			return nil
		}
		for _, method := range copied.Definitions {
			if method != nil && bounds.haveAll(nil, method.WhereClause, parameter) {
				_, method.WhereClause = withoutParameter(nil, method.WhereClause, parameter)
			}
		}
		copied.I32Range = true
		useI32(copied, parameter)
		return copied
	}
	return nil
}

func definesMethod(methods []*ast.FunctionDefinition, name string) bool {
	for _, method := range methods {
		if method != nil && method.ID != nil && method.ID.Name == name {
			return true
		}
	}
	return false
}

// declaresForI32 reports a declaration of the module for `Range` or `Range i32`.
func declaresForI32(module *ast.Module, matches func(ast.Statement) bool) bool {
	for _, stmt := range module.Body {
		target := declarationTarget(stmt)
		if target == nil {
			continue
		}
		element := rangeElement(*target)
		if (simpleName(*target) == "Range" || element != nil && simpleName(element) == "i32") && matches(stmt) {
			return true
		}
	}
	return false
}

// useI32 writes i32 for the parameter in the types and type receivers of the
// tree, except in a method that has a parameter of the same name.
func useI32(root ast.Node, parameter string) {
	ast.Walk(root, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.FunctionDefinition:
			for _, param := range node.GenericParams {
				if param != nil && param.Name != nil && param.Name.Name == parameter {
					return false
				}
			}
		case *ast.SimpleTypeExpression:
			if node.Name != nil && node.Name.Name == parameter {
				node.Name = respan(ast.ID("i32"), node)
			}
		case *ast.MemberAccessExpression:
			if id, ok := node.Object.(*ast.Identifier); ok && id.TypeReceiver == nil && id.Name == parameter {
				node.Object = respan(ast.NewTypeReceiver(ast.Ty("i32")), id)
			}
		}
		return true
	})
}

// RangeTarget is X of an implementation or methods block that was written for
// `Range X` and now names the kernel's IntegerRange.
func RangeTarget(target ast.TypeExpression) (ast.TypeExpression, bool) {
	if name, args := namedType(target); name == kernelName(integerRangeStruct) && len(args) == 1 {
		return args[0], true
	}
	return nil, false
}
