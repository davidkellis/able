package programlower

import (
	"fmt"
	"strings"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/internal/semanticabi/flow"
	"able/interpreter-go/pkg/ast"
)

type Options struct {
	// HostFunctions maps fully-qualified host function names to return types.
	HostFunctions map[string]string
	// HostEffects maps names to descriptor-driven structured host effects.
	HostEffects map[string]HostEffectSpec
	// InterfaceTypes is populated from the checked whole-program definition
	// catalogue. Callers normally leave it empty.
	InterfaceTypes map[string]bool
	// InterfaceDefaults identifies interface defaults needed by live
	// existential or constrained dispatch in this whole program.
	InterfaceDefaults map[string]bool
	// UnionTypes and InterfaceConformances are populated from the checked
	// whole-program catalogue. They freeze general union assignability into
	// each self-contained flow image.
	UnionTypes                   map[string]flow.UnionTypeSpec
	InterfaceConformances        map[string][]string
	checkedPrimitiveLiteralTypes map[ast.Expression]string
}

type HostEffectSpec struct {
	ReturnType string
	EffectKind semanticabi.ProgramEffectKind
}

type Coverage struct {
	Package               string
	Functions             int
	FlowFunctions         int
	PreflightFunctions    int
	Definitions           int
	Globals               int
	Initializers          int
	FlowInitializers      int
	PreflightInitializers int
	Imports               int
	Calls                 int
	Capabilities          int
	Features              int
	ASTNodes              int
	FlowRejections        []FlowRejection
}

func (coverage Coverage) Complete() bool {
	return coverage.Functions == coverage.FlowFunctions+coverage.PreflightFunctions
}

type functionEntry struct {
	function  *ast.FunctionDefinition
	name      string
	qualified string
	owner     string
	index     uint32
	source    uint32
}

func modulePackageName(module *ast.Module) string {
	if module.Package == nil || len(module.Package.NamePath) == 0 {
		return "<module>"
	}
	parts := make([]string, 0, len(module.Package.NamePath))
	for _, part := range module.Package.NamePath {
		if part != nil {
			parts = append(parts, part.Name)
		}
	}
	return strings.Join(parts, ".")
}

func typeName(expression ast.TypeExpression) string {
	if expression == nil {
		return "dynamic"
	}
	switch value := expression.(type) {
	case *ast.SimpleTypeExpression:
		if value.Name != nil {
			return value.Name.Name
		}
	case *ast.GenericTypeExpression:
		arguments := make([]string, len(value.Arguments))
		for index, argument := range value.Arguments {
			arguments[index] = typeName(argument)
		}
		return typeName(value.Base) + "<" + strings.Join(arguments, ",") + ">"
	case *ast.NullableTypeExpression:
		return typeName(value.InnerType) + "?"
	case *ast.ResultTypeExpression:
		return typeName(value.InnerType) + "!"
	case *ast.UnionTypeExpression:
		members := make([]string, len(value.Members))
		for index, member := range value.Members {
			members[index] = typeName(member)
		}
		return strings.Join(members, "|")
	case *ast.WildcardTypeExpression:
		return "_"
	}
	return string(expression.NodeType())
}

func expressionName(expression ast.Expression) string {
	switch value := expression.(type) {
	case *ast.Identifier:
		return value.Name
	case *ast.MemberAccessExpression:
		left := expressionName(value.Object)
		right := expressionName(value.Member)
		if left != "" && right != "" {
			return left + "." + right
		}
	}
	return ""
}

func patternName(pattern ast.Pattern) string {
	identifier, ok := pattern.(*ast.Identifier)
	if ok && identifier != nil {
		return identifier.Name
	}
	if pattern == nil {
		return "<missing>"
	}
	return fmt.Sprintf("<%s>", pattern.NodeType())
}

func splitQualified(name string) (string, string, bool) {
	index := strings.LastIndexByte(name, '.')
	if index <= 0 || index == len(name)-1 {
		return "", "", false
	}
	return name[:index], name[index+1:], true
}

func qualifiedName(owner, name string) string {
	if owner == "" {
		return name
	}
	return owner + "." + name
}

func implementationProvenance(
	definition *ast.ImplementationDefinition,
) string {
	if definition == nil {
		return "impl::<missing>"
	}
	interfaceName := identifierName(definition.InterfaceName)
	if len(definition.InterfaceArgs) != 0 {
		arguments := make([]string, len(definition.InterfaceArgs))
		for index, argument := range definition.InterfaceArgs {
			arguments[index] = typeName(argument)
		}
		interfaceName += "<" + strings.Join(arguments, ",") + ">"
	}
	return "impl:" + interfaceName + ":" + typeName(definition.TargetType)
}
