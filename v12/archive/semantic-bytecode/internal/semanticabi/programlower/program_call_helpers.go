package programlower

import (
	"sort"
	"strings"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
	"able/interpreter-go/pkg/typechecker"
)

func programDefaultInterfaceCaller(program *semanticabi.ProgramImage, caller uint32) bool {
	return caller != semanticabi.NoIndex && int(caller) < len(program.Functions) &&
		strings.HasPrefix(program.Strings[program.Functions[caller].QualifiedName], "default:")
}

func programDefaultInterfaceName(program *semanticabi.ProgramImage, caller uint32) string {
	if !programDefaultInterfaceCaller(program, caller) {
		return ""
	}
	qualified := strings.TrimPrefix(program.Strings[program.Functions[caller].QualifiedName], "default:")
	if index := strings.IndexByte(qualified, '.'); index >= 0 {
		return qualified[:index]
	}
	return ""
}

func reexportedCallTarget(call *ast.FunctionCall, module *driver.Module, check typechecker.CheckResult, locals map[string]map[string]*ast.FunctionDefinition) *ast.FunctionDefinition {
	name := expressionName(call.Callee)
	importedPackage := importBindings(module.AST)[name]
	if importedPackage == "" {
		if qualifier, member, ok := splitQualified(name); ok {
			importedPackage = importBindings(module.AST)[qualifier]
			name = member
		}
	}
	if importedPackage == "" {
		return nil
	}
	summary, ok := check.Packages[importedPackage]
	if !ok {
		return nil
	}
	if _, exported := summary.Functions[name]; !exported {
		return nil
	}
	var found *ast.FunctionDefinition
	for _, functions := range locals {
		candidate := functions[name]
		if candidate == nil {
			continue
		}
		if found != nil && found != candidate {
			return nil
		}
		found = candidate
	}
	return found
}

func checkedCallByValue(call *ast.FunctionCall, module *driver.Module, _ typechecker.CheckResult) bool {
	if _, ok := call.Callee.(*ast.LambdaExpression); ok {
		return true
	}
	// A successfully checked lexical binding is dispatched by OpInvokeValue.
	// It does not need a statically named program target, including when one
	// callable returns another callable whose inferred surface type is dynamic.
	identifier, ok := call.Callee.(*ast.Identifier)
	return ok && lexicallyBoundCallName(module.AST, call, identifier.Name)
}

func lexicallyBoundCallName(module *ast.Module, call *ast.FunctionCall, name string) bool {
	var roots []ast.Node
	for _, statement := range module.Body {
		switch value := statement.(type) {
		case *ast.FunctionDefinition:
			if nodeContains(value.Body, call) {
				roots = append(roots, value)
			}
		case *ast.MethodsDefinition:
			for _, function := range value.Definitions {
				if nodeContains(function.Body, call) {
					roots = append(roots, function)
				}
			}
		case *ast.ImplementationDefinition:
			for _, function := range value.Definitions {
				if nodeContains(function.Body, call) {
					roots = append(roots, function)
				}
			}
		default:
			if nodeContains(statement, call) {
				roots = append(roots, statement)
			}
		}
	}
	for _, root := range roots {
		if function, ok := root.(*ast.FunctionDefinition); ok {
			for _, parameter := range function.Params {
				if parameterName, valid := lexicalPatternName(parameter.Name); valid && parameterName == name {
					return true
				}
			}
		}
		found := false
		ast.Walk(root, func(node ast.Node) bool {
			if found {
				return false
			}
			if lambda, ok := node.(*ast.LambdaExpression); ok && nodeContains(lambda.Body, call) {
				for _, parameter := range lambda.Params {
					if parameterName, valid := lexicalPatternName(parameter.Name); valid && parameterName == name {
						found = true
						return false
					}
				}
			}
			assignment, ok := node.(*ast.AssignmentExpression)
			if !ok || assignment.Operator != ast.AssignmentDeclare {
				return true
			}
			bindingName, valid := lexicalAssignmentName(assignment.Left)
			if valid && bindingName == name {
				found = true
				return false
			}
			return true
		})
		if found {
			return true
		}
	}
	return false
}

func lexicalPatternName(pattern ast.Pattern) (string, bool) {
	identifier, ok := pattern.(*ast.Identifier)
	if !ok || identifier == nil {
		return "", false
	}
	return identifier.Name, true
}

func lexicalAssignmentName(target ast.AssignmentTarget) (string, bool) {
	switch value := target.(type) {
	case *ast.Identifier:
		return value.Name, true
	case *ast.TypedPattern:
		return lexicalPatternName(value.Pattern)
	default:
		return "", false
	}
}

func nodeContains(root ast.Node, target ast.Node) bool {
	found := false
	ast.Walk(root, func(node ast.Node) bool {
		if node == target {
			found = true
			return false
		}
		return !found
	})
	return found
}

func removeUnresolvedCallFeature(program *semanticabi.ProgramImage, call *semanticabi.ProgramCall) {
	features := program.Features[:0]
	for _, feature := range program.Features {
		if feature.Kind == semanticabi.ProgramFeatureDynamic && feature.Name == call.Name &&
			feature.Source == call.Source && feature.OwnerFunction == call.Caller &&
			feature.OwnerInitializer == call.CallerInitializer {
			continue
		}
		features = append(features, feature)
	}
	program.Features = features
}

func addUnresolvedCallFeature(program *semanticabi.ProgramImage, call *semanticabi.ProgramCall) {
	for _, feature := range program.Features {
		if feature.Kind == semanticabi.ProgramFeatureDynamic && feature.Name == call.Name &&
			feature.Source == call.Source && feature.OwnerFunction == call.Caller &&
			feature.OwnerInitializer == call.CallerInitializer {
			return
		}
	}
	program.Features = append(program.Features, semanticabi.ProgramFeature{
		Kind: semanticabi.ProgramFeatureDynamic, Name: call.Name, Source: call.Source,
		OwnerFunction: call.Caller, OwnerInitializer: call.CallerInitializer,
	})
}

func functionCallNodes(function *ast.FunctionDefinition) []*ast.FunctionCall {
	return expressionCallNodes(function.Body)
}

func expressionCallNodes(expression ast.Node) []*ast.FunctionCall {
	result := make([]*ast.FunctionCall, 0)
	ast.Walk(expression, func(node ast.Node) bool {
		if call, ok := node.(*ast.FunctionCall); ok {
			result = append(result, call)
		}
		return true
	})
	return result
}

func localOrImportedCallTarget(call *ast.FunctionCall, module *driver.Module, locals map[string]map[string]*ast.FunctionDefinition) *ast.FunctionDefinition {
	name := expressionName(call.Callee)
	if target := locals[module.Package][name]; target != nil {
		return target
	}
	imports := importBindings(module.AST)
	if qualifier, member, ok := splitQualified(name); ok {
		if pkg := imports[qualifier]; pkg != "" {
			return locals[pkg][member]
		}
	}
	if pkg := imports[name]; pkg != "" {
		return locals[pkg][name]
	}
	return nil
}

// checkedUFCSOwner returns the concrete receiver already proved by the
// typechecker for receiver-first method syntax. It covers both ordinary UFCS
// calls and the pipe-specific #member call form without naming a nominal type.
func checkedUFCSOwner(
	call *ast.FunctionCall,
	module *driver.Module,
	check typechecker.CheckResult,
) string {
	if call == nil || module == nil {
		return ""
	}
	var receiver ast.Expression
	switch call.Callee.(type) {
	case *ast.Identifier:
		if len(call.Arguments) != 0 {
			receiver = call.Arguments[0]
		}
	case *ast.ImplicitMemberExpression:
		receiver = enclosingPipeReceiver(module.AST, call)
	default:
		return ""
	}
	if receiver == nil || check.Inferred[module.Package] == nil {
		return ""
	}
	return checkedNominalOwner(check.Inferred[module.Package][receiver])
}

func resolveCheckedUFCSCall(
	program *semanticabi.ProgramImage,
	record *semanticabi.ProgramCall,
	call *ast.FunctionCall,
	module *driver.Module,
	check typechecker.CheckResult,
) bool {
	owner := checkedUFCSOwner(call, module, check)
	if owner == "" {
		return false
	}
	name := expressionName(call.Callee)
	if member, implicit := call.Callee.(*ast.ImplicitMemberExpression); implicit && member != nil && member.Member != nil {
		name = member.Member.Name
	}
	function, ok := frozenProgramNominalMember(
		program,
		programBaseTypeName(owner),
		name,
	)
	if !ok {
		return false
	}
	record.Kind = semanticabi.CallTargetMember
	record.OwnerType = ensureProgramType(program, owner)
	record.TargetFunction = function
	record.Flags &^= semanticabi.ProgramCallDynamic
	removeUnresolvedCallFeature(program, record)
	return true
}

func enclosingPipeReceiver(root ast.Node, call *ast.FunctionCall) ast.Expression {
	var receiver ast.Expression
	ast.Walk(root, func(node ast.Node) bool {
		if receiver != nil {
			return false
		}
		pipe, ok := node.(*ast.BinaryExpression)
		if ok && (pipe.Operator == "|>" || pipe.Operator == "|>>") && pipe.Right == call {
			receiver = pipe.Left
			return false
		}
		return true
	})
	return receiver
}

func checkedNominalOwner(value typechecker.Type) string {
	switch current := value.(type) {
	case typechecker.StructType:
		return current.StructName
	case typechecker.StructInstanceType:
		return current.StructName
	case typechecker.UnionType:
		return current.UnionName
	case typechecker.AliasType:
		if current.AliasName != "" {
			return current.AliasName
		}
		return checkedNominalOwner(current.Target)
	case typechecker.AppliedType:
		return checkedNominalOwner(current.Base)
	case typechecker.IntegerType:
		return current.Suffix
	case typechecker.FloatType:
		return current.Suffix
	case typechecker.PrimitiveType:
		return strings.ToLower(string(current.Kind))
	default:
		return ""
	}
}

func resolvedProgramCalls(program *semanticabi.ProgramImage) int {
	resolved := 0
	for _, call := range program.Calls {
		if call.Flags&semanticabi.ProgramCallDynamic != 0 || call.TargetFunction != semanticabi.NoIndex ||
			call.Capability != semanticabi.NoIndex || call.Kind == semanticabi.CallTargetBuiltin ||
			call.Flags&(semanticabi.ProgramCallRangeInclusive|
				semanticabi.ProgramCallRangeExclusive) != 0 {
			resolved++
		}
	}
	return resolved
}

func sortedProgramPackages(loaded *driver.Program) []string {
	result := make([]string, 0, len(loaded.Modules))
	for _, module := range loaded.Modules {
		result = append(result, module.Package)
	}
	sort.Strings(result)
	return result
}

func programFunctionKey(pkg, qualified string) string {
	return strings.Join([]string{pkg, qualified}, "\x00")
}
