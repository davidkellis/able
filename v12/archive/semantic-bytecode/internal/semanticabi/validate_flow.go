package semanticabi

import (
	"fmt"
	"strings"
)

type instructionRange struct {
	start int
	end   int
}

func validateFlowFunction(image *Image, functionIndex int, function FunctionRecord) error {
	ranges, err := flowBlockRanges(image, functionIndex, function)
	if err != nil {
		return err
	}
	successors := make([][]uint32, function.BlockCount)
	predecessors := make([][]uint32, function.BlockCount)
	for block, current := range ranges {
		last := image.Instructions[current.end-1]
		successors[block], err = instructionSuccessors(last)
		if err != nil {
			return fmt.Errorf("semanticabi: function %d block %d: %w", functionIndex, block, err)
		}
		for _, successor := range successors[block] {
			predecessors[successor] = append(predecessors[successor], uint32(block))
		}
	}
	if err := validateReachableBlocks(functionIndex, successors); err != nil {
		return err
	}
	for block, current := range ranges {
		for instructionIndex := current.start; instructionIndex < current.end; instructionIndex++ {
			if err := validateFlowInstructionTypes(image, functionIndex, function, instructionIndex); err != nil {
				return err
			}
		}
		if block != 0 && len(predecessors[block]) == 0 {
			return fmt.Errorf("semanticabi: function %d block %d has no predecessor", functionIndex, block)
		}
	}
	return validateDefiniteAssignment(image, functionIndex, function, ranges, predecessors)
}

func flowBlockRanges(image *Image, functionIndex int, function FunctionRecord) ([]instructionRange, error) {
	if function.InstructionCount == 0 {
		return nil, fmt.Errorf("semanticabi: flow function %d has no instructions", functionIndex)
	}
	ranges := make([]instructionRange, function.BlockCount)
	start := int(function.InstructionStart)
	end := start + int(function.InstructionCount)
	expectedBlock := uint32(0)
	blockStart := start
	terminated := false
	for index := start; index < end; index++ {
		instruction := image.Instructions[index]
		if instruction.Block != expectedBlock {
			if instruction.Block != expectedBlock+1 {
				return nil, fmt.Errorf("semanticabi: flow function %d instruction %d skips from block %d to %d", functionIndex, index, expectedBlock, instruction.Block)
			}
			if !terminated {
				return nil, fmt.Errorf("semanticabi: flow function %d block %d lacks terminator", functionIndex, expectedBlock)
			}
			ranges[expectedBlock] = instructionRange{start: blockStart, end: index}
			expectedBlock = instruction.Block
			blockStart = index
			terminated = false
		} else if terminated {
			return nil, fmt.Errorf("semanticabi: flow function %d block %d has instruction after terminator", functionIndex, expectedBlock)
		}
		descriptor, _ := OpByCode(instruction.Opcode)
		terminated = descriptor.Terminator
	}
	if !terminated {
		return nil, fmt.Errorf("semanticabi: flow function %d block %d lacks terminator", functionIndex, expectedBlock)
	}
	ranges[expectedBlock] = instructionRange{start: blockStart, end: end}
	if expectedBlock+1 != function.BlockCount {
		return nil, fmt.Errorf("semanticabi: flow function %d declares %d blocks but encodes %d", functionIndex, function.BlockCount, expectedBlock+1)
	}
	return ranges, nil
}

func instructionSuccessors(instruction Instruction) ([]uint32, error) {
	switch instruction.Opcode {
	case OpJump:
		return []uint32{instruction.Operands[0]}, nil
	case OpBranch:
		return []uint32{instruction.Operands[1], instruction.Operands[2]}, nil
	case OpHostEffectResume, OpSpawnResume:
		return []uint32{instruction.Operands[3]}, nil
	case OpReturnValue, OpRaiseValue, OpMatchFail, OpGeneratorStop:
		return nil, nil
	default:
		return nil, fmt.Errorf("terminator opcode %d has no successor contract", instruction.Opcode)
	}
}

func validateReachableBlocks(functionIndex int, successors [][]uint32) error {
	reachable := make([]bool, len(successors))
	work := []uint32{0}
	for len(work) != 0 {
		block := work[len(work)-1]
		work = work[:len(work)-1]
		if reachable[block] {
			continue
		}
		reachable[block] = true
		work = append(work, successors[block]...)
	}
	for block, ok := range reachable {
		if !ok {
			return fmt.Errorf("semanticabi: flow function %d block %d is unreachable", functionIndex, block)
		}
	}
	return nil
}

func validateFlowInstructionTypes(image *Image, functionIndex int, function FunctionRecord, instructionIndex int) error {
	instruction := image.Instructions[instructionIndex]
	typeOf := func(register uint32) uint32 {
		return image.RegisterTypes[function.RegisterStart+register]
	}
	checkResultType := func(registerOperand, typeOperand int) error {
		registerType := typeOf(instruction.Operands[registerOperand])
		declaredType := instruction.Operands[typeOperand]
		if !compatibleTypes(image, registerType, declaredType) {
			return fmt.Errorf("semanticabi: function %d instruction %d result register type %d conflicts with declared type %d", functionIndex, instructionIndex, registerType, declaredType)
		}
		return nil
	}
	switch instruction.Opcode {
	case OpLoadConst:
		registerType := typeOf(instruction.Operands[0])
		constant := image.Constants[instruction.Operands[1]]
		if !constantCompatible(image, registerType, constant) {
			return fmt.Errorf("semanticabi: function %d instruction %d constant tag %d conflicts with register type %d", functionIndex, instructionIndex, constant.Tag, registerType)
		}
	case OpLoadGlobal, OpUnaryValue, OpBinaryValue, OpCastValue, OpGetMemberValue,
		OpLoadCapture:
		if err := checkResultType(0, 1); err != nil {
			return err
		}
		if instruction.Opcode == OpLoadCapture &&
			instruction.Operands[2] >= function.CaptureCount {
			return fmt.Errorf(
				"semanticabi: function %d instruction %d capture %d out of range",
				functionIndex, instructionIndex, instruction.Operands[2],
			)
		}
	case OpMoveValue:
		targetType := typeOf(instruction.Operands[0])
		sourceType := typeOf(instruction.Operands[1])
		if !assignableTypes(image, targetType, sourceType) {
			return fmt.Errorf(
				"semanticabi: function %d instruction %d moves incompatible register types %s <- %s",
				functionIndex, instructionIndex,
				typeNameAt(image, targetType), typeNameAt(image, sourceType),
			)
		}
	case OpInterfaceUpcast:
		if err := checkResultType(0, 1); err != nil {
			return err
		}
		targetType := typeOf(instruction.Operands[0])
		sourceType := typeOf(instruction.Operands[2])
		if compatibleTypes(image, targetType, sourceType) {
			return fmt.Errorf(
				"semanticabi: function %d instruction %d redundantly upcasts compatible register types %s <- %s",
				functionIndex, instructionIndex,
				typeNameAt(image, targetType),
				typeNameAt(image, sourceType),
			)
		}
	case OpInvoke:
		if err := checkResultType(0, 2); err != nil {
			return err
		}
		target := image.CallTargets[instruction.Operands[1]]
		if len(instruction.Operands)-3 != int(target.Arity) {
			return fmt.Errorf("semanticabi: function %d instruction %d call arity %d, target requires %d", functionIndex, instructionIndex, len(instruction.Operands)-3, target.Arity)
		}
		if target.ReturnType != NoIndex && !compatibleTypes(image, instruction.Operands[2], target.ReturnType) {
			return fmt.Errorf("semanticabi: function %d instruction %d call return type mismatch", functionIndex, instructionIndex)
		}
	case OpIndexValue:
		if err := checkResultType(0, 2); err != nil {
			return err
		}
		target := image.CallTargets[instruction.Operands[1]]
		if err := validateIndexProtocolTarget(
			image,
			target,
			"get",
			2,
			instruction.Operands[2],
		); err != nil {
			return fmt.Errorf(
				"semanticabi: function %d instruction %d index read: %w",
				functionIndex,
				instructionIndex,
				err,
			)
		}
	case OpIndexAssign:
		if err := checkResultType(0, 3); err != nil {
			return err
		}
		getTarget := image.CallTargets[instruction.Operands[1]]
		if err := validateIndexProtocolTarget(
			image,
			getTarget,
			"get",
			2,
			NoIndex,
		); err != nil {
			return fmt.Errorf(
				"semanticabi: function %d instruction %d index assignment get: %w",
				functionIndex,
				instructionIndex,
				err,
			)
		}
		setTarget := image.CallTargets[instruction.Operands[2]]
		if err := validateIndexProtocolTarget(
			image,
			setTarget,
			"set",
			3,
			NoIndex,
		); err != nil {
			return fmt.Errorf(
				"semanticabi: function %d instruction %d index assignment set: %w",
				functionIndex,
				instructionIndex,
				err,
			)
		}
	case OpPropagateValue:
		if err := checkResultType(0, 1); err != nil {
			return err
		}
	case OpMakeClosure:
		if err := checkResultType(0, 2); err != nil {
			return err
		}
		callable := instruction.Operands[1]
		if int(callable) >= len(image.Callables) {
			return fmt.Errorf(
				"semanticabi: function %d instruction %d callable %d out of range",
				functionIndex, instructionIndex, callable,
			)
		}
		if len(instruction.Operands)-3 != len(image.Callables[callable].CaptureNames) {
			return fmt.Errorf(
				"semanticabi: function %d instruction %d capture arity %d, callable requires %d",
				functionIndex, instructionIndex,
				len(instruction.Operands)-3, len(image.Callables[callable].CaptureNames),
			)
		}
	case OpStoreCapture:
		if instruction.Operands[0] >= function.CaptureCount {
			return fmt.Errorf(
				"semanticabi: function %d instruction %d capture %d out of range",
				functionIndex, instructionIndex, instruction.Operands[0],
			)
		}
	case OpInvokeValue:
		if err := checkResultType(0, 2); err != nil {
			return err
		}
	case OpIteratorNext:
		if err := checkResultType(0, 2); err != nil {
			return err
		}
		if typeNameAt(image, typeOf(instruction.Operands[1])) != "bool" {
			return fmt.Errorf(
				"semanticabi: function %d instruction %d iterator done destination is not bool",
				functionIndex,
				instructionIndex,
			)
		}
	case OpInvokeEnsure, OpInvokeRescue:
		if err := checkResultType(0, 1); err != nil {
			return err
		}
	case OpTypeTest:
		if typeNameAt(image, typeOf(instruction.Operands[0])) != "bool" {
			return fmt.Errorf("semanticabi: function %d instruction %d type-test destination is not bool", functionIndex, instructionIndex)
		}
	case OpPatternTest:
		if typeNameAt(image, typeOf(instruction.Operands[0])) != "bool" {
			return fmt.Errorf(
				"semanticabi: function %d instruction %d pattern-test destination is not bool",
				functionIndex,
				instructionIndex,
			)
		}
		clause, err := instructionMatchClause(image, instruction)
		if err != nil {
			return fmt.Errorf(
				"semanticabi: function %d instruction %d: %w",
				functionIndex,
				instructionIndex,
				err,
			)
		}
		if clause.Function != uint32(functionIndex) ||
			clause.TestBlock != instruction.Block {
			return fmt.Errorf(
				"semanticabi: function %d instruction %d pattern-test clause topology mismatch",
				functionIndex,
				instructionIndex,
			)
		}
	case OpPatternBind:
		if err := checkResultType(0, 1); err != nil {
			return err
		}
		clause, err := instructionMatchClause(image, instruction)
		if err != nil {
			return fmt.Errorf(
				"semanticabi: function %d instruction %d: %w",
				functionIndex,
				instructionIndex,
				err,
			)
		}
		bindingOffset := instruction.Operands[4]
		if bindingOffset >= clause.BindingCount {
			return fmt.Errorf(
				"semanticabi: function %d instruction %d pattern binding %d out of range",
				functionIndex,
				instructionIndex,
				bindingOffset,
			)
		}
		binding := image.PatternBinds[clause.BindingStart+bindingOffset]
		if !compatibleTypes(image, instruction.Operands[1], binding.Type) {
			return fmt.Errorf(
				"semanticabi: function %d instruction %d pattern binding type mismatch",
				functionIndex,
				instructionIndex,
			)
		}
		expectedBlock := clause.BodyBlock
		if clause.GuardBlock != NoIndex {
			expectedBlock = clause.GuardBlock
		}
		if clause.Function != uint32(functionIndex) ||
			instruction.Block != expectedBlock {
			return fmt.Errorf(
				"semanticabi: function %d instruction %d pattern-bind clause topology mismatch",
				functionIndex,
				instructionIndex,
			)
		}
	case OpPatternMismatch:
		if typeNameAt(image, typeOf(instruction.Operands[0])) != "dynamic" {
			return fmt.Errorf(
				"semanticabi: function %d instruction %d pattern-mismatch destination is not dynamic",
				functionIndex,
				instructionIndex,
			)
		}
		siteID := instruction.Operands[1]
		if int(siteID) >= len(image.MatchSites) {
			return fmt.Errorf(
				"semanticabi: function %d instruction %d assignment site %d out of range",
				functionIndex,
				instructionIndex,
				siteID,
			)
		}
		site := image.MatchSites[siteID]
		if site.Flags&MatchSiteFlagAssignment == 0 || site.ClauseCount != 1 {
			return fmt.Errorf(
				"semanticabi: function %d instruction %d pattern-mismatch site is not an assignment",
				functionIndex,
				instructionIndex,
			)
		}
		if err := validateFlowAssignmentTargets(
			image,
			function,
			siteID,
			site,
		); err != nil {
			return fmt.Errorf(
				"semanticabi: function %d instruction %d: %w",
				functionIndex,
				instructionIndex,
				err,
			)
		}
		clause := image.MatchClauses[site.ClauseStart]
		if clause.Function != uint32(functionIndex) ||
			clause.NextBlock != instruction.Block {
			return fmt.Errorf(
				"semanticabi: function %d instruction %d pattern-mismatch topology mismatch",
				functionIndex,
				instructionIndex,
			)
		}
	case OpHostEffectResume, OpSpawnResume:
		if err := checkResultType(0, 2); err != nil {
			return err
		}
		if instruction.Opcode == OpSpawnResume &&
			int(instruction.Operands[4]) >= len(image.Closures) {
			return fmt.Errorf(
				"semanticabi: function %d instruction %d closure %d out of range",
				functionIndex, instructionIndex, instruction.Operands[4],
			)
		}
	}
	return nil
}

func instructionMatchClause(
	image *Image,
	instruction Instruction,
) (MatchClauseRecord, error) {
	siteID := instruction.Operands[2]
	clauseOffset := instruction.Operands[3]
	if int(siteID) >= len(image.MatchSites) {
		return MatchClauseRecord{}, fmt.Errorf(
			"match site %d out of range",
			siteID,
		)
	}
	site := image.MatchSites[siteID]
	if clauseOffset >= site.ClauseCount {
		return MatchClauseRecord{}, fmt.Errorf(
			"match clause offset %d out of range",
			clauseOffset,
		)
	}
	return image.MatchClauses[site.ClauseStart+clauseOffset], nil
}

func validateFlowAssignmentTargets(
	image *Image,
	function FunctionRecord,
	siteID uint32,
	site MatchSiteRecord,
) error {
	if int(site.ClauseStart) >= len(image.MatchClauses) {
		return fmt.Errorf("assignment site %d clause out of range", siteID)
	}
	clause := image.MatchClauses[site.ClauseStart]
	if site.AssignmentTargetCount != clause.BindingCount {
		return fmt.Errorf(
			"assignment site %d target count differs from bindings",
			siteID,
		)
	}
	if err := validateRange(
		"assignment site target",
		int(siteID),
		site.AssignmentTargetStart,
		site.AssignmentTargetCount,
		len(image.PatternAssignmentTargets),
	); err != nil {
		return err
	}
	for offset := uint32(0); offset < site.AssignmentTargetCount; offset++ {
		index := site.AssignmentTargetStart + offset
		target := image.PatternAssignmentTargets[index]
		if target.Binding != clause.BindingStart+offset ||
			target.Register >= function.RegisterCount ||
			int(target.Type) >= len(image.Types) ||
			int(function.RegisterStart+target.Register) >= len(image.RegisterTypes) ||
			image.RegisterTypes[function.RegisterStart+target.Register] != target.Type {
			return fmt.Errorf(
				"assignment target %d has invalid binding, register, or type",
				index,
			)
		}
		if target.Flags&^PatternAssignmentTargetKnownFlags != 0 ||
			target.Flags&PatternAssignmentTargetNewBinding != 0 &&
				target.Flags&PatternAssignmentTargetCaptured != 0 {
			return fmt.Errorf(
				"assignment target %d has invalid flags %#x",
				index,
				target.Flags,
			)
		}
		if target.Flags&PatternAssignmentTargetCaptured != 0 {
			if target.Capture >= function.CaptureCount {
				return fmt.Errorf(
					"assignment target %d capture %d out of range",
					index,
					target.Capture,
				)
			}
		} else if target.Capture != NoIndex {
			return fmt.Errorf(
				"assignment target %d retains a capture without a flag",
				index,
			)
		}
	}
	return nil
}

func validateIndexProtocolTarget(
	image *Image,
	target CallTarget,
	name string,
	arity uint32,
	returnType uint32,
) error {
	if target.Kind != CallTargetMember {
		return fmt.Errorf("target kind %d is not member dispatch", target.Kind)
	}
	expectedFlag := CallTargetIndexGet
	if name == "set" {
		expectedFlag = CallTargetIndexSet
	}
	if target.Flags != expectedFlag {
		return fmt.Errorf("target flags %#x, want %#x", target.Flags, expectedFlag)
	}
	if image.Strings[target.Name] != name {
		return fmt.Errorf("target name %q is not %q", image.Strings[target.Name], name)
	}
	if target.Arity != arity {
		return fmt.Errorf("target arity %d, want %d", target.Arity, arity)
	}
	if returnType != NoIndex && target.ReturnType != NoIndex &&
		!compatibleTypes(image, returnType, target.ReturnType) {
		return fmt.Errorf("target return type mismatch")
	}
	return nil
}

func validateDefiniteAssignment(image *Image, functionIndex int, function FunctionRecord, ranges []instructionRange, predecessors [][]uint32) error {
	registerCount := int(function.RegisterCount)
	inSets := make([][]bool, function.BlockCount)
	outSets := make([][]bool, function.BlockCount)
	writes := make([][]bool, function.BlockCount)
	for block, current := range ranges {
		writes[block] = make([]bool, registerCount)
		for index := current.start; index < current.end; index++ {
			instruction := image.Instructions[index]
			descriptor, _ := OpByCode(instruction.Opcode)
			for _, operandIndex := range descriptor.Writes {
				writes[block][instruction.Operands[operandIndex]] = true
			}
		}
		inSets[block] = make([]bool, registerCount)
		outSets[block] = make([]bool, registerCount)
		if block == 0 {
			for register := 0; register < int(function.ParameterCount); register++ {
				inSets[block][register] = true
			}
		} else {
			for register := range inSets[block] {
				inSets[block][register] = true
				outSets[block][register] = true
			}
		}
	}
	for siteIndex, site := range image.MatchSites {
		if site.Function != uint32(functionIndex) ||
			site.Flags&MatchSiteFlagAssignment == 0 {
			continue
		}
		if err := validateFlowAssignmentTargets(
			image,
			function,
			uint32(siteIndex),
			site,
		); err != nil {
			return err
		}
		clause := image.MatchClauses[site.ClauseStart]
		for index := site.AssignmentTargetStart; index < site.AssignmentTargetStart+site.AssignmentTargetCount; index++ {
			target := image.PatternAssignmentTargets[index]
			if target.Flags&PatternAssignmentTargetNewBinding != 0 {
				// A failed declaration deliberately leaves the register's zero
				// value as the compiled representation of an absent binding.
				// Treat the slot as available after the failure edge so later
				// access can raise at execution rather than rejecting a valid
				// statically-successful destructuring program.
				writes[clause.NextBlock][target.Register] = true
			}
		}
	}
	changed := true
	for changed {
		changed = false
		for block := range ranges {
			if block != 0 {
				next := make([]bool, registerCount)
				copy(next, outSets[predecessors[block][0]])
				for _, predecessor := range predecessors[block][1:] {
					for register := range next {
						next[register] = next[register] && outSets[predecessor][register]
					}
				}
				if !equalBoolSets(next, inSets[block]) {
					inSets[block] = next
					changed = true
				}
			}
			nextOut := append([]bool(nil), inSets[block]...)
			for register, written := range writes[block] {
				nextOut[register] = nextOut[register] || written
			}
			if !equalBoolSets(nextOut, outSets[block]) {
				outSets[block] = nextOut
				changed = true
			}
		}
	}
	for block, current := range ranges {
		defined := append([]bool(nil), inSets[block]...)
		for index := current.start; index < current.end; index++ {
			instruction := image.Instructions[index]
			descriptor, _ := OpByCode(instruction.Opcode)
			for operandIndex, operand := range instruction.Operands {
				kind := descriptor.Variadic
				if operandIndex < len(descriptor.Operands) {
					kind = descriptor.Operands[operandIndex]
				}
				if kind != OperandRegister || isWriteOperand(descriptor, operandIndex) {
					continue
				}
				if !defined[operand] {
					return fmt.Errorf("semanticabi: function %d instruction %d reads undefined register %d", functionIndex, index, operand)
				}
			}
			for _, operandIndex := range descriptor.Writes {
				defined[instruction.Operands[operandIndex]] = true
			}
		}
	}
	return nil
}

func isWriteOperand(descriptor OpDescriptor, operandIndex int) bool {
	for _, current := range descriptor.Writes {
		if int(current) == operandIndex {
			return true
		}
	}
	return false
}

func compatibleTypes(image *Image, left, right uint32) bool {
	if left == right {
		return true
	}
	return typeNameAt(image, left) == "dynamic" || typeNameAt(image, right) == "dynamic"
}

func assignableTypes(image *Image, target, source uint32) bool {
	if compatibleTypes(image, target, source) {
		return true
	}
	if _, ok := unionInjectionVariant(image, target, source); ok {
		return true
	}
	targetName := typeNameAt(image, target)
	sourceName := typeNameAt(image, source)
	if strings.HasSuffix(targetName, "?") &&
		(sourceName == "nil" || sourceName == strings.TrimSuffix(targetName, "?")) {
		return true
	}
	for _, member := range strings.Split(targetName, "|") {
		if member == sourceName {
			return true
		}
	}
	return false
}

func typeNameAt(image *Image, index uint32) string {
	return image.Strings[image.Types[index].Name]
}

func constantCompatible(image *Image, registerType uint32, constant ConstantRecord) bool {
	name := typeNameAt(image, registerType)
	if name == "dynamic" {
		return true
	}
	switch constant.Tag {
	case TagKindString:
		return name == "String"
	case TagKindBool:
		return name == "bool"
	case TagKindChar:
		return name == "char"
	case TagKindNil:
		return name == "nil" || name == "dynamic"
	case TagKindVoid:
		return name == "void"
	case TagKindInteger:
		return name == integerTypeName(constant.Aux)
	case TagKindFloat:
		return (constant.Aux == 1 && name == "f32") || (constant.Aux != 1 && name == "f64")
	default:
		return true
	}
}

func integerTypeName(aux uint32) string {
	names := []string{"i32", "i8", "i16", "i32", "i64", "i128", "u8", "u16", "u32", "u64", "u128"}
	if int(aux) >= len(names) {
		return "dynamic"
	}
	return names[aux]
}

func equalBoolSets(left, right []bool) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}
