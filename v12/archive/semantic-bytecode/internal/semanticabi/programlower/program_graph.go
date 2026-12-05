package programlower

import (
	"fmt"
	"sort"
	"strings"

	"able/interpreter-go/internal/semanticabi/flow"
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
	"able/interpreter-go/pkg/typechecker"
)

// ExecutionClosure reports the statically selected portion of a loaded
// program that must be flow-executable for a semantic instance to start.
type ExecutionClosure struct {
	LoadedFunctions     int
	ReachableFunctions  int
	FlowFunctions       int
	StructuralFunctions int
	UnresolvedCalls     int
	Reachable           []string
	Structural          []string
	Unresolved          []string
	FlowErrors          map[string]int
}

// Admitted reports whether every statically reachable Able function has an
// execution-complete flow image and every ordinary call has a disposition.
func (c ExecutionClosure) Admitted() bool {
	return c.ReachableFunctions > 0 &&
		c.ReachableFunctions == c.FlowFunctions &&
		c.StructuralFunctions == 0 &&
		c.UnresolvedCalls == 0
}

type graphFunction struct {
	module    *driver.Module
	function  *ast.FunctionDefinition
	owner     string
	qualified string
}

type graphCall struct {
	target     *ast.FunctionDefinition
	unresolved string
}

// AnalyzeExecutionClosure uses the program typechecker's exact method
// selections to avoid resolving calls by nominal or container names.
func AnalyzeExecutionClosure(loaded *driver.Program, options Options) (ExecutionClosure, error) {
	if loaded == nil || loaded.Entry == nil || len(loaded.Modules) == 0 {
		return ExecutionClosure{}, fmt.Errorf("semanticabi program lowering: loaded program is empty")
	}
	check, err := typechecker.NewProgramChecker().Check(loaded)
	if err != nil {
		return ExecutionClosure{}, fmt.Errorf("semanticabi program lowering: typecheck program: %w", err)
	}
	options.InterfaceTypes = collectProgramInterfaceTypes(
		loaded,
		options.InterfaceTypes,
	)
	options.UnionTypes = collectProgramUnionTypes(loaded)
	options.InterfaceConformances = collectProgramInterfaceConformances(
		loaded,
	)
	functions, byNode, locals, err := collectGraphFunctions(loaded)
	if err != nil {
		return ExecutionClosure{}, err
	}
	root := locals[loaded.Entry.Package]["main"]
	if root == nil {
		return ExecutionClosure{}, fmt.Errorf("semanticabi program lowering: entry package %s has no main function", loaded.Entry.Package)
	}
	closure := ExecutionClosure{
		LoadedFunctions: len(functions),
		FlowErrors:      make(map[string]int),
	}
	reachable := make(map[*ast.FunctionDefinition]bool)
	queue := []*ast.FunctionDefinition{root}
	for _, module := range loaded.Modules {
		initializer := 0
		for _, statement := range module.AST.Body {
			if !isExecutableTopLevel(statement) {
				continue
			}
			expression, ok := statement.(ast.Expression)
			if !ok {
				continue
			}
			if assignment, ok := statement.(*ast.AssignmentExpression); ok {
				if _, _, global := topLevelGlobal(statement); global {
					expression = assignment.Right
				}
			}
			label := fmt.Sprintf("%s.__able_init_%d", module.Package, initializer)
			for _, call := range graphCallsForNode(
				expression, module, check, byNode, locals, options,
			) {
				if call.target != nil {
					queue = append(queue, call.target)
				} else if call.unresolved != "" {
					closure.Unresolved = append(
						closure.Unresolved, label+" -> "+call.unresolved,
					)
				}
			}
			initializer++
		}
	}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		if reachable[current] {
			continue
		}
		reachable[current] = true
		node := byNode[current]
		for _, call := range graphCallsForFunction(node, check, byNode, locals, options) {
			if call.target != nil {
				if !reachable[call.target] {
					queue = append(queue, call.target)
				}
				continue
			}
			if call.unresolved != "" {
				closure.Unresolved = append(closure.Unresolved, node.qualified+" -> "+call.unresolved)
			}
		}
	}
	for _, current := range functions {
		if !reachable[current.function] {
			continue
		}
		closure.Reachable = append(closure.Reachable, current.qualified)
		flat, collectErr := moduleWithCollectedFunctions(current.module)
		if collectErr != nil {
			return ExecutionClosure{}, collectErr
		}
		sourcePath := current.module.NodeOrigins[current.function]
		if sourcePath == "" && len(current.module.Files) > 0 {
			sourcePath = current.module.Files[0]
		}
		flowOptions := toFlowOptions(withCheckedPrimitiveLiteralTypes(options, current.module, check))
		if current.function.IsMethodShorthand {
			flowOptions.ImplicitReceiverType = current.owner
		}
		_, _, flowErr := flow.LowerFunctionWithOptions(
			prioritizeFunction(flat, current.function),
			current.function.ID.Name,
			sourcePath,
			601,
			flowOptions,
		)
		if flowErr == nil {
			closure.FlowFunctions++
			continue
		}
		closure.Structural = append(closure.Structural, current.qualified)
		closure.FlowErrors[flowErrorClass(flowErr)]++
	}
	sort.Strings(closure.Reachable)
	sort.Strings(closure.Structural)
	sort.Strings(closure.Unresolved)
	closure.ReachableFunctions = len(closure.Reachable)
	closure.StructuralFunctions = len(closure.Structural)
	closure.UnresolvedCalls = len(closure.Unresolved)
	return closure, nil
}

func collectGraphFunctions(loaded *driver.Program) ([]graphFunction, map[*ast.FunctionDefinition]graphFunction, map[string]map[string]*ast.FunctionDefinition, error) {
	functions := make([]graphFunction, 0)
	byNode := make(map[*ast.FunctionDefinition]graphFunction)
	locals := make(map[string]map[string]*ast.FunctionDefinition)
	localCounts := make(map[string]map[string]int)
	for _, module := range loaded.Modules {
		if module == nil || module.AST == nil {
			return nil, nil, nil, fmt.Errorf("semanticabi program lowering: loaded module is incomplete")
		}
		locals[module.Package] = make(map[string]*ast.FunctionDefinition)
		localCounts[module.Package] = make(map[string]int)
		add := func(function *ast.FunctionDefinition, owner, provenance string) {
			if function == nil || function.ID == nil {
				return
			}
			name := function.ID.Name
			qualified := module.Package + "." + qualifiedName(owner, name)
			if provenance != "" {
				qualified = module.Package + "." + provenance + "." + name
			}
			current := graphFunction{
				module: module, function: function, owner: owner, qualified: qualified,
			}
			functions = append(functions, current)
			byNode[function] = current
			if owner == "" && provenance == "" {
				localCounts[module.Package][name]++
				if localCounts[module.Package][name] == 1 {
					locals[module.Package][name] = function
				} else {
					delete(locals[module.Package], name)
				}
			}
		}
		for _, statement := range module.AST.Body {
			switch value := statement.(type) {
			case *ast.FunctionDefinition:
				add(value, "", "")
			case *ast.MethodsDefinition:
				owner := typeName(value.TargetType)
				for _, function := range value.Definitions {
					add(function, owner, "methods:"+owner)
				}
			case *ast.ImplementationDefinition:
				owner := typeName(value.TargetType)
				provenance := implementationProvenance(value)
				for _, function := range value.Definitions {
					add(function, owner, provenance)
				}
			}
		}
	}
	return functions, byNode, locals, nil
}

func graphCallsForFunction(node graphFunction, check typechecker.CheckResult, byNode map[*ast.FunctionDefinition]graphFunction, locals map[string]map[string]*ast.FunctionDefinition, options Options) []graphCall {
	return graphCallsForNode(
		node.function.Body, node.module, check, byNode, locals, options,
	)
}

func graphCallsForNode(root ast.Node, module *driver.Module, check typechecker.CheckResult, byNode map[*ast.FunctionDefinition]graphFunction, locals map[string]map[string]*ast.FunctionDefinition, options Options) []graphCall {
	result := make([]graphCall, 0)
	selections := check.Methods[module.Package]
	callableSelections := check.Calls[module.Package]
	ast.Walk(root, func(current ast.Node) bool {
		if expression, ok := current.(*ast.RangeExpression); ok {
			name := "exclusive_range"
			if expression.Inclusive {
				name = "inclusive_range"
			}
			if target := selectedNodeTarget(expression, name, selections); target != nil {
				if _, exists := byNode[target]; exists {
					result = append(result, graphCall{target: target})
				}
			} else if rangeType, checked := check.Inferred[module.Package][expression].(typechecker.RangeType); !checked || rangeType.Element == nil {
				result = append(result, graphCall{unresolved: name})
			}
			return true
		}
		if index, ok := current.(*ast.IndexExpression); ok {
			if selection, selected := selections[index]; selected &&
				selection.Kind == typechecker.MethodSelectionNativeIndex {
				return true
			} else if target := selectedNodeTarget(
				index,
				"get",
				selections,
			); target != nil {
				if _, exists := byNode[target]; exists {
					result = append(result, graphCall{target: target})
				}
			} else if !typechecker.IsNativeIndexCarrier(
				check.Inferred[module.Package][index.Object],
			) && !nativeIndexCarrierFromModule(module, index) {
				result = append(result, graphCall{unresolved: "get"})
			}
			return true
		}
		if assignment, ok := current.(*ast.AssignmentExpression); ok {
			if index, indexed := assignment.Left.(*ast.IndexExpression); indexed {
				if selection, selected := selections[assignment]; selected &&
					selection.Kind == typechecker.MethodSelectionNativeIndex {
					return true
				} else if target := selectedNodeTarget(
					assignment,
					"set",
					selections,
				); target != nil {
					if _, exists := byNode[target]; exists {
						result = append(result, graphCall{target: target})
					}
				} else if !typechecker.IsNativeIndexCarrier(
					check.Inferred[module.Package][index.Object],
				) && !nativeIndexCarrierFromModule(module, assignment) {
					result = append(result, graphCall{unresolved: "set"})
				}
			}
		}
		call, ok := current.(*ast.FunctionCall)
		if !ok {
			return true
		}
		if checkedCallByValue(call, module, check) {
			return true
		}
		target := selectedCallTarget(call, callableSelections, selections)
		if graphCallIsHostOrIntrinsic(call, module, options, target) {
			return true
		}
		if target != nil {
			if _, exists := byNode[target]; exists {
				result = append(result, graphCall{target: target})
				return true
			}
			result = append(result, graphCall{unresolved: "uncatalogued callable selection"})
			return true
		}
		name := expressionName(call.Callee)
		if target := locals[module.Package][name]; target != nil {
			result = append(result, graphCall{target: target})
			return true
		}
		if target := reexportedCallTarget(
			call,
			module,
			check,
			locals,
		); target != nil {
			result = append(result, graphCall{target: target})
			return true
		}
		result = append(result, graphCall{unresolved: name})
		return true
	})
	return result
}

func selectedCallTarget(call *ast.FunctionCall, callableSelections typechecker.CallableSelectionMap, selections typechecker.MethodSelectionMap) *ast.FunctionDefinition {
	if target := callableSelections[call]; target != nil {
		return target
	}
	member, ok := call.Callee.(*ast.MemberAccessExpression)
	if !ok {
		return nil
	}
	name := expressionName(member.Member)
	return selectedNodeTarget(member, name, selections)
}

func selectedNodeTarget(
	node ast.Node,
	name string,
	selections typechecker.MethodSelectionMap,
) *ast.FunctionDefinition {
	selection, ok := selections[node]
	if !ok {
		return nil
	}
	return selectedMethodTarget(selection, name)
}

func selectedMethodTarget(
	selection typechecker.MethodSelection,
	name string,
) *ast.FunctionDefinition {
	if selection.Function != nil {
		return selection.Function
	}
	var functions []*ast.FunctionDefinition
	switch selection.Kind {
	case typechecker.MethodSelectionMethodSet:
		if selection.MethodSet != nil {
			functions = selection.MethodSet.Definitions
		}
	case typechecker.MethodSelectionImplementation:
		if selection.Implementation != nil {
			functions = selection.Implementation.Definitions
		}
	}
	var found *ast.FunctionDefinition
	for _, function := range functions {
		if function != nil && function.ID != nil && function.ID.Name == name {
			if found != nil && found != function {
				return nil
			}
			found = function
		}
	}
	return found
}

func graphCallIsHostOrIntrinsic(call *ast.FunctionCall, module *driver.Module, options Options, selected *ast.FunctionDefinition) bool {
	name := expressionName(call.Callee)
	if name == "print" || strings.HasPrefix(name, "__able_") {
		return true
	}
	if _, host := options.HostFunctions[name]; host {
		return true
	}
	if _, host := options.HostEffects[name]; host {
		return true
	}
	imports := importBindings(module.AST)
	if qualifier, member, ok := splitQualified(name); ok {
		if pkg := imports[qualifier]; pkg != "" {
			if _, host := options.HostFunctions[pkg+"."+member]; host {
				return true
			}
			if _, host := options.HostEffects[pkg+"."+member]; host {
				return true
			}
		}
	}
	// A checked member with no Able method selection is a primitive/kernel
	// intrinsic. Dynamic and interface calls receive a method selection or a
	// typechecking diagnostic and are not admitted through this branch.
	_, member := call.Callee.(*ast.MemberAccessExpression)
	return member && selected == nil
}

func importBindings(module *ast.Module) map[string]string {
	result := make(map[string]string)
	for _, current := range module.Imports {
		parts := make([]string, 0, len(current.PackagePath))
		for _, part := range current.PackagePath {
			if part != nil {
				parts = append(parts, part.Name)
			}
		}
		path := strings.Join(parts, ".")
		if path == "" {
			continue
		}
		if len(current.Selectors) == 0 {
			name := parts[len(parts)-1]
			if current.Alias != nil {
				name = current.Alias.Name
			}
			result[name] = path
			continue
		}
		for _, selector := range current.Selectors {
			if selector == nil || selector.Name == nil {
				continue
			}
			name := selector.Name.Name
			if selector.Alias != nil {
				name = selector.Alias.Name
			}
			result[name] = path
		}
	}
	return result
}

func moduleWithCollectedFunctions(module *driver.Module) (*ast.Module, error) {
	builder := newProgramBuilder(module.Files[0], 601)
	entries, err := collectDefinitionsAndFunctions(builder, module.AST, module.Package)
	if err != nil {
		return nil, err
	}
	return flattenFunctions(module.AST, entries), nil
}

func flowErrorClass(err error) string {
	message := err.Error()
	for _, marker := range []string{
		"unsupported expression ", "unsupported statement ", "short-circuit operator ",
		"unsupported assignment target ", "unsupported parameter pattern ",
	} {
		if index := strings.Index(message, marker); index >= 0 {
			return message[index:]
		}
	}
	return message
}
