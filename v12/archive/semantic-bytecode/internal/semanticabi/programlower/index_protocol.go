package programlower

import (
	"fmt"
	"strings"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
	"able/interpreter-go/pkg/typechecker"
)

func resolveMergedProtocolCalls(
	program *semanticabi.ProgramImage,
	indexes []int,
	nodes []ast.Node,
	name string,
	module *driver.Module,
	check typechecker.CheckResult,
	functionIDs map[*ast.FunctionDefinition]uint32,
) error {
	if len(nodes) != len(indexes) {
		return fmt.Errorf(
			"index %s catalogue mismatch: nodes=%d image=%d",
			name,
			len(nodes),
			len(indexes),
		)
	}
	selections := check.Methods[module.Package]
	for offset, node := range nodes {
		record := &program.Calls[indexes[offset]]
		selection, ok := selections[node]
		if ok && selection.Kind == typechecker.MethodSelectionNativeIndex {
			markNativeIndexCall(program, record)
			continue
		}
		target := selectedMethodTarget(selection, name)
		if !ok || target == nil {
			inferredNode := indexProtocolReceiver(node)
			if typechecker.IsNativeIndexCarrier(
				check.Inferred[module.Package][inferredNode],
			) || nativeIndexCarrierFromModule(module, node) {
				markNativeIndexCall(program, record)
				continue
			}
			record.Flags |= semanticabi.ProgramCallDynamic
			addUnresolvedCallFeature(program, record)
			continue
		}
		function, catalogued := functionIDs[target]
		if !catalogued {
			return fmt.Errorf("index %s target is not catalogued", name)
		}
		record.TargetFunction = function
		record.Flags &^= semanticabi.ProgramCallDynamic
		if selection.Implementation != nil {
			record.OwnerType = ensureProgramType(
				program,
				typeName(selection.Implementation.TargetType),
			)
		}
		removeUnresolvedCallFeature(program, record)
	}
	return nil
}

func markNativeIndexCall(
	program *semanticabi.ProgramImage,
	record *semanticabi.ProgramCall,
) {
	record.Kind = semanticabi.CallTargetBuiltin
	record.OwnerType = ensureProgramType(program, "Array")
	record.Flags |= semanticabi.ProgramCallIndexNative
	record.Flags &^= semanticabi.ProgramCallDynamic
	removeUnresolvedCallFeature(program, record)
}

func indexProtocolReceiver(node ast.Node) ast.Node {
	index := indexExpressionForProtocolNode(node)
	if index == nil {
		return node
	}
	return index.Object
}

func indexProtocolNodes(root ast.Node) (gets []ast.Node, sets []ast.Node) {
	ast.Walk(root, func(node ast.Node) bool {
		switch value := node.(type) {
		case *ast.IndexExpression:
			gets = append(gets, value)
		case *ast.AssignmentExpression:
			if _, ok := value.Left.(*ast.IndexExpression); ok {
				sets = append(sets, value)
			}
		}
		return true
	})
	return gets, sets
}

func ensureProgramType(program *semanticabi.ProgramImage, name string) uint32 {
	if name == "" {
		name = "dynamic"
	}
	for index, record := range program.Types {
		if program.Strings[record.Name] == name && record.Flags == 0 {
			return uint32(index)
		}
	}
	nameID := semanticabi.NoIndex
	for index, value := range program.Strings {
		if value == name {
			nameID = uint32(index)
			break
		}
	}
	if nameID == semanticabi.NoIndex {
		nameID = uint32(len(program.Strings))
		program.Strings = append(program.Strings, name)
	}
	index := uint32(len(program.Types))
	program.Types = append(program.Types, semanticabi.TypeRecord{Name: nameID})
	return index
}

// nativeIndexCarrierFromModule recognizes only the language kernel's static
// Array carrier when the checker has not retained a node-level inference fact.
// It follows the enclosing nominal field declaration rather than container or
// package names beyond that primitive carrier boundary.
func nativeIndexCarrierFromModule(
	module *driver.Module,
	node ast.Node,
) bool {
	if module == nil || module.AST == nil || node == nil {
		return false
	}
	index := indexExpressionForProtocolNode(node)
	if index == nil {
		return false
	}
	if _, literal := index.Object.(*ast.ArrayLiteral); literal {
		return true
	}
	member, ok := index.Object.(*ast.MemberAccessExpression)
	if !ok {
		return false
	}
	receiver, ok := member.Object.(*ast.Identifier)
	if !ok || receiver.Name != "self" {
		return false
	}
	field, ok := member.Member.(*ast.Identifier)
	if !ok || field.Name == "" {
		return false
	}
	owner := ""
	for _, statement := range module.AST.Body {
		switch definition := statement.(type) {
		case *ast.ImplementationDefinition:
			if nodeContains(definition, node) {
				owner = baseSyntaxTypeName(typeName(definition.TargetType))
			}
		case *ast.MethodsDefinition:
			if nodeContains(definition, node) {
				owner = baseSyntaxTypeName(typeName(definition.TargetType))
			}
		}
		if owner != "" {
			break
		}
	}
	if owner == "" {
		return false
	}
	for _, statement := range module.AST.Body {
		definition, ok := statement.(*ast.StructDefinition)
		if !ok || identifierName(definition.ID) != owner {
			continue
		}
		for _, candidate := range definition.Fields {
			if candidate != nil && identifierName(candidate.Name) == field.Name {
				return baseSyntaxTypeName(typeName(candidate.FieldType)) == "Array"
			}
		}
	}
	return false
}

func indexExpressionForProtocolNode(node ast.Node) *ast.IndexExpression {
	switch value := node.(type) {
	case *ast.IndexExpression:
		return value
	case *ast.AssignmentExpression:
		index, _ := value.Left.(*ast.IndexExpression)
		return index
	default:
		return nil
	}
}

func baseSyntaxTypeName(name string) string {
	if index := strings.IndexByte(name, '<'); index >= 0 {
		name = name[:index]
	}
	if index := strings.LastIndexByte(name, '.'); index >= 0 {
		name = name[index+1:]
	}
	return name
}
