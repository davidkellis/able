package programlower

import (
	"fmt"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
	"able/interpreter-go/pkg/typechecker"
)

func resolveMergedCall(program *semanticabi.ProgramImage, record *semanticabi.ProgramCall, callNode *ast.FunctionCall, module *driver.Module, check typechecker.CheckResult, locals map[string]map[string]*ast.FunctionDefinition, functionIDs map[*ast.FunctionDefinition]uint32, options Options) error {
	if checkedCallByValue(callNode, module, check) {
		record.Kind = semanticabi.CallTargetBuiltin
		record.TargetFunction = semanticabi.NoIndex
		record.Flags &^= semanticabi.ProgramCallDynamic
		removeUnresolvedCallFeature(program, record)
		return nil
	}
	if record.Capability != semanticabi.NoIndex {
		record.Kind = semanticabi.CallTargetBuiltin
		record.TargetFunction = semanticabi.NoIndex
		record.Flags &^= semanticabi.ProgramCallDynamic
		return nil
	}
	target := selectedCallTarget(
		callNode,
		check.Calls[module.Package],
		check.Methods[module.Package],
	)
	interfaceName, sourceName, interfaceCall := checkedInterfaceDispatch(
		callNode, module, check, target == nil,
	)
	polymorphicInterfaceCall := false
	if interfaceName == "" {
		constraint, constrainedName, constrained := checkedConstraintDispatch(
			program,
			record.Caller,
			callNode,
			module,
			check,
		)
		if constrained {
			record.Constraint = constraint
			interfaceName = constrainedName
			interfaceCall = true
			polymorphicInterfaceCall = true
		}
	}
	if interfaceName == "" && programDefaultInterfaceCaller(program, record.Caller) {
		interfaceName = programDefaultInterfaceName(program, record.Caller)
		interfaceCall = interfaceName != ""
	}
	if record.Kind == semanticabi.CallTargetMember && interfaceCall {
		// Interface calls are frozen dictionary dispatches. A selected
		// typechecker target is only one concrete witness and must not turn
		// existential dispatch into a fixed direct call.
		definition, err := findProgramInterface(
			program, interfaceName, semanticabi.NoIndex,
		)
		if err == nil {
			record.InterfaceDefinition = definition
			record.InterfaceSourceType = semanticabi.NoIndex
			record.InterfaceUpcast = semanticabi.NoIndex
			record.InterfaceUpcastCount = 0
			if sourceName != "" {
				record.InterfaceSourceType = ensureProgramType(program, sourceName)
			}
			record.Flags |= semanticabi.ProgramCallInterfaceDispatch
			if polymorphicInterfaceCall {
				record.Flags |= semanticabi.ProgramCallInterfacePolymorphic
			}
			record.TargetFunction = semanticabi.NoIndex
			record.Flags &^= semanticabi.ProgramCallDynamic
			removeUnresolvedCallFeature(program, record)
			return nil
		}
	}
	if target == nil {
		target = localOrImportedCallTarget(callNode, module, locals)
	}
	if target == nil {
		target = reexportedCallTarget(callNode, module, check, locals)
	}
	if target == nil && resolveCheckedUFCSCall(
		program, record, callNode, module, check,
	) {
		return nil
	}
	if target != nil {
		function, ok := functionIDs[target]
		if !ok {
			return fmt.Errorf(
				"semanticabi program lowering: call target %s is not catalogued",
				identifierName(target.ID),
			)
		}
		record.TargetFunction = function
		if record.Kind == semanticabi.CallTargetBuiltin {
			targetPackage := program.Functions[function].Package
			record.PackageName = targetPackage
			if program.Strings[targetPackage] == module.Package {
				record.Kind = semanticabi.CallTargetLocal
			} else {
				record.Kind = semanticabi.CallTargetImported
			}
		}
		record.Flags &^= semanticabi.ProgramCallDynamic
		return nil
	}
	if graphCallIsHostOrIntrinsic(callNode, module, options, nil) {
		record.Kind = semanticabi.CallTargetBuiltin
		record.TargetFunction = semanticabi.NoIndex
		record.Flags &^= semanticabi.ProgramCallDynamic
		removeUnresolvedCallFeature(program, record)
		return nil
	}
	record.Flags |= semanticabi.ProgramCallDynamic
	addUnresolvedCallFeature(program, record)
	return nil
}
