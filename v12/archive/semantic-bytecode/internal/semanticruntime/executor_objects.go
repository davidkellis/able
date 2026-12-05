package semanticruntime

import (
	"encoding/binary"
	"fmt"
	"math/big"
	"strings"

	"able/interpreter-go/internal/semanticabi"
)

func (executor *Executor) newString(value string) (semanticabi.Cell, error) {
	fields, err := NewFields(semanticabi.LayoutString)
	if err != nil {
		return semanticabi.Cell{}, err
	}
	if err := SetBytes(semanticabi.LayoutString, fields, "utf8", []byte(value)); err != nil {
		return semanticabi.Cell{}, err
	}
	id, err := executor.allocateLayout(semanticabi.LayoutString, fields)
	if err != nil {
		return semanticabi.Cell{}, err
	}
	return executor.instance.Heap().Cell(semanticabi.TagKindString, id)
}

func (executor *Executor) stringValue(value executionValue) (string, error) {
	if value.tag() != semanticabi.TagKindString {
		return "", fmt.Errorf("semanticruntime: value tag %d is not String", value.tag())
	}
	object, err := executor.instance.Heap().resolveSlot(semanticabi.ObjectID(value.payload()))
	if err != nil {
		return "", err
	}
	return string(object.object.Fields[0].Bytes), nil
}

const (
	wideChunkSize = uint32(1 << 16)
)

type wideChunk struct {
	values     []uint128
	generation uint32
	next       uint32
}

const semanticCollectionPeriod = uint64(100_000)

func (executor *Executor) newWideInteger(aux uint32, value uint128) (executionValue, error) {
	if len(executor.wideArena) == 0 {
		executor.wideArena = append(executor.wideArena, wideChunk{
			values: make([]uint128, wideChunkSize), generation: 1,
		})
	}
	if executor.wideArena[executor.wideCurrent].next == wideChunkSize {
		if err := executor.rotateWideChunk(); err != nil {
			return executionValue{}, err
		}
	}
	chunk := &executor.wideArena[executor.wideCurrent]
	offset := chunk.next
	chunk.values[offset] = value
	chunk.next++
	executor.stats.WideArenaValues++
	if slots := uint64(len(executor.wideArena)) * uint64(wideChunkSize); slots > executor.stats.WidePeakSlots {
		executor.stats.WidePeakSlots = slots
	}
	handle := uint32(executor.wideCurrent+1)<<16 | offset
	return executionWide(uint64(chunk.generation)<<32|uint64(handle), aux), nil
}

func (executor *Executor) rotateWideChunk() error {
	if cap(executor.wideChunkMarks) < len(executor.wideArena) {
		executor.wideChunkMarks = make([]bool, len(executor.wideArena))
	} else {
		executor.wideChunkMarks = executor.wideChunkMarks[:len(executor.wideArena)]
		clear(executor.wideChunkMarks)
	}
	for _, frame := range executor.frames {
		for _, values := range [][]executionValue{
			frame.registers,
			frame.patternValues,
		} {
			for _, value := range values {
				if !value.isWide() {
					continue
				}
				handle := uint32(value.wideHandle)
				chunkIndex := int(handle>>16) - 1
				generation := uint32(value.wideHandle >> 32)
				if chunkIndex >= 0 && chunkIndex < len(executor.wideArena) {
					chunk := &executor.wideArena[chunkIndex]
					if chunk.generation == generation {
						executor.wideChunkMarks[chunkIndex] = true
					}
				}
			}
		}
	}
	for index := range executor.wideArena {
		if !executor.wideChunkMarks[index] {
			chunk := &executor.wideArena[index]
			chunk.generation++
			if chunk.generation == 0 {
				return fmt.Errorf("semanticruntime: wide arena generation exhausted")
			}
			chunk.next = 0
			executor.wideCurrent = index
			executor.stats.WideCollections++
			return nil
		}
	}
	if len(executor.wideArena) >= 1<<16-1 {
		return fmt.Errorf("semanticruntime: wide arena chunk space exhausted")
	}
	executor.wideArena = append(executor.wideArena, wideChunk{
		values: make([]uint128, wideChunkSize), generation: 1,
	})
	executor.wideCurrent = len(executor.wideArena) - 1
	executor.stats.WideCollections++
	return nil
}

func (executor *Executor) materializeValue(value executionValue) (semanticabi.Cell, error) {
	if !value.isWide() {
		return value.cell, nil
	}
	wide, err := executor.wideInteger(value)
	if err != nil {
		return semanticabi.Cell{}, err
	}
	executor.stats.WideMaterialized++
	return executor.newHeapWideInteger(value.wideAux, wide)
}

func (executor *Executor) newHeapWideInteger(aux uint32, value uint128) (semanticabi.Cell, error) {
	fields, err := NewFields(semanticabi.LayoutWideScalar)
	if err != nil {
		return semanticabi.Cell{}, err
	}
	payload := make([]byte, 16)
	binary.LittleEndian.PutUint64(payload, value.low)
	binary.LittleEndian.PutUint64(payload[8:], value.high)
	if err := SetScalar(semanticabi.LayoutWideScalar, fields, "format", uint64(aux)); err != nil {
		return semanticabi.Cell{}, err
	}
	if err := SetBytes(semanticabi.LayoutWideScalar, fields, "payload", payload); err != nil {
		return semanticabi.Cell{}, err
	}
	id, err := executor.allocateLayout(semanticabi.LayoutWideScalar, fields)
	if err != nil {
		return semanticabi.Cell{}, err
	}
	return semanticabi.IndirectImmediateCell(semanticabi.TagKindInteger, aux, id)
}

func (executor *Executor) wideInteger(value executionValue) (uint128, error) {
	if value.isWide() {
		handle := uint32(value.wideHandle)
		chunkIndex := int(handle>>16) - 1
		offset := handle & (wideChunkSize - 1)
		generation := uint32(value.wideHandle >> 32)
		if chunkIndex < 0 || chunkIndex >= len(executor.wideArena) {
			return uint128{}, fmt.Errorf("semanticruntime: invalid wide arena handle %d", value.wideHandle)
		}
		chunk := executor.wideArena[chunkIndex]
		if chunk.generation != generation || offset >= chunk.next {
			return uint128{}, fmt.Errorf("semanticruntime: stale wide arena handle %d", value.wideHandle)
		}
		return chunk.values[offset], nil
	}
	cell := value.cell
	if cell.Tag != semanticabi.TagKindInteger || !cell.IsIndirectImmediate() {
		return uint128{}, fmt.Errorf("semanticruntime: integer is not indirect")
	}
	object, err := executor.instance.Heap().resolveSlot(semanticabi.ObjectID(cell.Payload))
	if err != nil {
		return uint128{}, err
	}
	if object.object.LayoutID != semanticabi.LayoutWideScalar ||
		len(object.object.Fields[1].Bytes) != 16 {
		return uint128{}, fmt.Errorf("semanticruntime: malformed wide integer")
	}
	payload := object.object.Fields[1].Bytes
	return uint128{
		low:  binary.LittleEndian.Uint64(payload),
		high: binary.LittleEndian.Uint64(payload[8:]),
	}, nil
}

func (executor *Executor) integerAsWide(value executionValue) (uint128, error) {
	if value.tag() != semanticabi.TagKindInteger {
		return uint128{}, fmt.Errorf("semanticruntime: value tag %d is not integer", value.tag())
	}
	if value.isWide() || value.cell.IsIndirectImmediate() {
		return executor.wideInteger(value)
	}
	kind := integerKind(value.aux())
	high := uint64(0)
	if kind.signed && signedValue(value.payload(), kind.bits) < 0 {
		high = ^uint64(0)
	}
	return uint128{high: high, low: value.payload()}, nil
}

func (executor *Executor) formatInteger(value executionValue) (string, error) {
	kind := integerKind(value.aux())
	if kind.bits <= 64 {
		if kind.signed {
			return fmt.Sprintf("%d", signedValue(value.payload(), kind.bits)), nil
		}
		return fmt.Sprintf("%d", value.payload()), nil
	}
	wide, err := executor.wideInteger(value)
	if err != nil {
		return "", err
	}
	number := new(big.Int).SetUint64(wide.high)
	number.Lsh(number, 64)
	number.Or(number, new(big.Int).SetUint64(wide.low))
	if kind.signed && wide.high&(uint64(1)<<63) != 0 {
		number.Sub(number, new(big.Int).Lsh(big.NewInt(1), 128))
	}
	return number.String(), nil
}

func (executor *Executor) allocateLayout(layout uint16, fields []FieldValue) (semanticabi.ObjectID, error) {
	if err := executor.maybeCollect(); err != nil {
		return 0, err
	}
	id, err := executor.instance.Heap().allocateOwnedLayout(layout, fields)
	if err == nil {
		executor.allocations++
		switch layout {
		case semanticabi.LayoutWideScalar:
		case semanticabi.LayoutStructDefinition, semanticabi.LayoutStructInstance:
			executor.stats.NominalObjects++
		case semanticabi.LayoutArray:
			executor.stats.ArrayObjects++
		default:
			executor.stats.OtherObjects++
		}
	}
	return id, err
}

func (executor *Executor) maybeCollect() error {
	if executor.collectionDeferrals != 0 {
		return nil
	}
	if executor.allocations == 0 || executor.allocations%semanticCollectionPeriod != 0 {
		return nil
	}
	executor.rootCells = executor.rootCells[:0]
	for _, frame := range executor.frames {
		for _, values := range [][]executionValue{
			frame.registers,
			frame.patternValues,
		} {
			for _, value := range values {
				if value.cell.Tag != 0 {
					executor.rootCells = append(executor.rootCells, value.cell)
				}
			}
		}
	}
	for _, definition := range executor.interfaceDefinitions {
		executor.rootCells = append(executor.rootCells, definition)
	}
	for _, object := range executor.defObjects {
		definition, err := executor.instance.Heap().Cell(
			semanticabi.TagKindStructDefinition,
			object,
		)
		if err != nil {
			return err
		}
		executor.rootCells = append(executor.rootCells, definition)
	}
	if err := executor.instance.Heap().ReplaceRootFrame(executor.frameRoot, executor.rootCells...); err != nil {
		return err
	}
	if err := executor.refreshGlobalRoots(); err != nil {
		return err
	}
	collection, err := executor.instance.Heap().Collect()
	if err != nil {
		return err
	}
	executor.stats.Collections++
	_ = collection
	return nil
}

func (executor *Executor) refreshGlobalRoots() error {
	if executor.globalRoot == 0 {
		return nil
	}
	cells := make([]semanticabi.Cell, 0, len(executor.globals))
	for index, cell := range executor.globals {
		if executor.globalSet[index] {
			cells = append(cells, cell)
		}
	}
	return executor.instance.Roots().Replace(executor.globalRoot, cells...)
}

func (executor *Executor) definitionObject(definition uint32) (semanticabi.ObjectID, error) {
	if object, ok := executor.defObjects[definition]; ok {
		return object, nil
	}
	if int(definition) >= len(executor.program.Definitions) {
		return 0, fmt.Errorf("semanticruntime: definition %d is outside program", definition)
	}
	record := executor.program.Definitions[definition]
	names := make([]string, 0)
	for index := record.MemberStart; index < record.MemberStart+record.MemberCount; index++ {
		member := executor.program.DefinitionMembers[index]
		if member.Kind == semanticabi.ProgramDefinitionMemberField {
			names = append(names, executor.symbol(member.Name))
		}
	}
	fields, err := NewFields(semanticabi.LayoutStructDefinition)
	if err != nil {
		return 0, err
	}
	if err := SetScalar(semanticabi.LayoutStructDefinition, fields, "definition", uint64(definition)); err != nil {
		return 0, err
	}
	if err := SetBytes(semanticabi.LayoutStructDefinition, fields, "field_names", []byte(strings.Join(names, "\x00"))); err != nil {
		return 0, err
	}
	object, err := executor.allocateLayout(semanticabi.LayoutStructDefinition, fields)
	if err != nil {
		return 0, err
	}
	executor.defObjects[definition] = object
	return object, nil
}

func (executor *Executor) newStruct(definition uint32, values map[string]executionValue) (executionValue, error) {
	executor.collectionDeferrals++
	defer func() { executor.collectionDeferrals-- }()

	record := executor.program.Definitions[definition]
	definitionObject, err := executor.definitionObject(definition)
	if err != nil {
		return executionValue{}, err
	}
	structFields := make([]semanticabi.Cell, 0)
	for index := record.MemberStart; index < record.MemberStart+record.MemberCount; index++ {
		member := executor.program.DefinitionMembers[index]
		if member.Kind != semanticabi.ProgramDefinitionMemberField {
			continue
		}
		name := executor.symbol(member.Name)
		value, ok := values[name]
		if !ok {
			value, _ = executionImmediate(semanticabi.TagKindNil, 0, 0)
		}
		materialized, err := executor.materializeValue(value)
		if err != nil {
			return executionValue{}, err
		}
		structFields = append(structFields, materialized)
	}
	fields, err := NewFields(semanticabi.LayoutStructInstance)
	if err != nil {
		return executionValue{}, err
	}
	if err := SetObjects(semanticabi.LayoutStructInstance, fields, "definition", definitionObject); err != nil {
		return executionValue{}, err
	}
	// structFields is freshly constructed and unused after publish.
	if err := setCellsOwned(semanticabi.LayoutStructInstance, fields, "fields", structFields...); err != nil {
		return executionValue{}, err
	}
	if err := SetScalar(semanticabi.LayoutStructInstance, fields, "type_arguments", 0); err != nil {
		return executionValue{}, err
	}
	id, err := executor.allocateLayout(semanticabi.LayoutStructInstance, fields)
	if err != nil {
		return executionValue{}, err
	}
	cell, err := semanticabi.ReferenceCell(semanticabi.TagKindStructInstance, definition+1, id)
	return executionCell(cell), err
}

func (executor *Executor) cellDefinition(value executionValue) (uint32, error) {
	if value.tag() != semanticabi.TagKindStructInstance || value.aux() == 0 {
		return 0, fmt.Errorf("semanticruntime: value is not a nominal struct")
	}
	definition := value.aux() - 1
	if int(definition) >= len(executor.program.Definitions) {
		return 0, fmt.Errorf("semanticruntime: struct definition %d is outside program", definition)
	}
	return definition, nil
}

func (executor *Executor) getMember(value executionValue, name string) (executionValue, error) {
	if member, handled, err := executor.nativeArrayMember(value, name); handled {
		return member, err
	}
	if value.tag() == semanticabi.TagKindError {
		object, actualLayout, err := executor.instance.Heap().resolveImmutableLayout(
			semanticabi.ObjectID(value.payload()),
			semanticabi.LayoutError,
		)
		if err != nil {
			return executionValue{}, err
		}
		if object == nil {
			return executionValue{}, fmt.Errorf(
				"semanticruntime: Error cell has layout %d",
				actualLayout,
			)
		}
		switch name {
		case "value":
			if len(object.Fields[1].Cells) == 0 {
				return nilValue(), nil
			}
			return executionCell(object.Fields[1].Cells[0]), nil
		case "message":
			cell, stringErr := executor.newString(
				string(object.Fields[2].Bytes),
			)
			return executionCell(cell), stringErr
		}
		return executionValue{}, fmt.Errorf(
			"semanticruntime: Error has no field %s",
			name,
		)
	}
	definition, err := executor.cellDefinition(value)
	if err != nil {
		return executionValue{}, err
	}
	record := executor.program.Definitions[definition]
	fieldIndex := 0
	for index := record.MemberStart; index < record.MemberStart+record.MemberCount; index++ {
		member := executor.program.DefinitionMembers[index]
		if member.Kind != semanticabi.ProgramDefinitionMemberField {
			continue
		}
		if executor.symbol(member.Name) == name {
			object, resolveErr := executor.instance.Heap().resolveSlot(semanticabi.ObjectID(value.payload()))
			if resolveErr != nil {
				return executionValue{}, resolveErr
			}
			return executionCell(object.object.Fields[1].Cells[fieldIndex]), nil
		}
		fieldIndex++
	}
	return executionValue{}, fmt.Errorf(
		"semanticruntime: struct %s has no field %s",
		executor.symbol(record.Name), name,
	)
}

func (executor *Executor) setMember(receiver executionValue, name string, value executionValue) (executionValue, error) {
	if result, handled, err := executor.setNativeArrayMember(
		receiver,
		name,
		value,
	); handled {
		return result, err
	}
	definition, err := executor.cellDefinition(receiver)
	if err != nil {
		return executionValue{}, err
	}
	record := executor.program.Definitions[definition]
	fieldIndex := 0
	for index := record.MemberStart; index < record.MemberStart+record.MemberCount; index++ {
		member := executor.program.DefinitionMembers[index]
		if member.Kind != semanticabi.ProgramDefinitionMemberField {
			continue
		}
		if executor.symbol(member.Name) == name {
			materialized, err := executor.materializeValue(value)
			if err != nil {
				return executionValue{}, err
			}
			slot, resolveErr := executor.instance.Heap().resolveSlot(semanticabi.ObjectID(receiver.payload()))
			if resolveErr != nil {
				return executionValue{}, resolveErr
			}
			slot.object.Fields[1].Cells[fieldIndex] = materialized
			slot.object.Revision++
			return executionCell(materialized), nil
		}
		fieldIndex++
	}
	return executionValue{}, fmt.Errorf("semanticruntime: struct has no field %s", name)
}

func (executor *Executor) findStructDefinition(typeName string) (uint32, error) {
	name := baseTypeName(typeName)
	for _, definition := range executor.definitions[name] {
		if executor.program.Definitions[definition].Kind == semanticabi.ProgramDefinitionStruct {
			return definition, nil
		}
	}
	return 0, fmt.Errorf("semanticruntime: struct definition %s is missing", name)
}

func (executor *Executor) typeTest(value executionValue, typeName string) (bool, error) {
	typeName = strings.TrimSpace(typeName)
	if members := splitUnionType(typeName); len(members) != 0 {
		for _, member := range members {
			matched, err := executor.typeTest(value, member)
			if err != nil {
				return false, err
			}
			if matched {
				return true, nil
			}
		}
		return false, nil
	}
	if strings.HasSuffix(typeName, "?") {
		if value.tag() == semanticabi.TagKindNil {
			return true, nil
		}
		return executor.typeTest(value, strings.TrimSuffix(typeName, "?"))
	}
	if strings.HasSuffix(typeName, "!") {
		failed, err := executor.isErrorResult(value)
		if err != nil || failed {
			return failed, err
		}
		return executor.typeTest(value, strings.TrimSuffix(typeName, "!"))
	}
	base := baseTypeName(typeName)
	switch base {
	case "dynamic", "_":
		return true, nil
	case "nil":
		return value.tag() == semanticabi.TagKindNil, nil
	case "bool":
		return value.tag() == semanticabi.TagKindBool, nil
	case "String":
		return value.tag() == semanticabi.TagKindString, nil
	case "Array":
		return value.tag() == semanticabi.TagKindArray, nil
	case "Iterator":
		return value.tag() == semanticabi.TagKindIterator, nil
	case "IteratorEnd":
		return value.tag() == semanticabi.TagKindIteratorEnd, nil
	case "char":
		return value.tag() == semanticabi.TagKindChar, nil
	case "f32":
		return value.tag() == semanticabi.TagKindFloat &&
			value.aux() == 1, nil
	case "f64":
		return value.tag() == semanticabi.TagKindFloat &&
			value.aux() == 2, nil
	case "Error":
		return executor.isErrorResult(value)
	}
	if aux, ok := integerAuxForName(typeName); ok {
		if value.tag() != semanticabi.TagKindInteger {
			return false, nil
		}
		actual, expected := integerKind(value.aux()), integerKind(aux)
		return actual.bits == expected.bits &&
			actual.signed == expected.signed, nil
	}
	if value.tag() == semanticabi.TagKindInterfaceValue {
		slot, err := executor.instance.Heap().resolveSlot(
			semanticabi.ObjectID(value.payload()),
		)
		if err != nil {
			return false, err
		}
		if slot.object.LayoutID != semanticabi.LayoutInterfaceValue ||
			len(slot.object.Fields) < 2 ||
			len(slot.object.Fields[1].Cells) != 1 {
			return false, fmt.Errorf(
				"semanticruntime: malformed interface value",
			)
		}
		if len(slot.object.Fields[0].Objects) == 1 {
			definitionSlot, resolveErr := executor.instance.Heap().resolveSlot(
				slot.object.Fields[0].Objects[0],
			)
			if resolveErr == nil &&
				definitionSlot.object.LayoutID ==
					semanticabi.LayoutInterfaceDefinition &&
				len(definitionSlot.object.Fields) != 0 {
				definition := uint32(
					definitionSlot.object.Fields[0].Scalar,
				)
				if int(definition) < len(executor.program.Definitions) &&
					baseTypeName(executor.symbol(
						executor.program.Definitions[definition].Name,
					)) == base {
					return true, nil
				}
			}
		}
		return executor.typeTest(
			executionCell(slot.object.Fields[1].Cells[0]),
			typeName,
		)
	}
	if value.tag() == semanticabi.TagKindError {
		slot, err := executor.instance.Heap().resolveSlot(
			semanticabi.ObjectID(value.payload()),
		)
		if err != nil {
			return false, err
		}
		if slot.object.LayoutID != semanticabi.LayoutError ||
			len(slot.object.Fields) == 0 {
			return false, fmt.Errorf("semanticruntime: malformed Error value")
		}
		definition := uint32(slot.object.Fields[0].Scalar)
		if definition == 0 {
			return false, nil
		}
		definition--
		return int(definition) < len(executor.program.Definitions) &&
			baseTypeName(executor.symbol(
				executor.program.Definitions[definition].Name,
			)) == base, nil
	}
	if value.tag() == semanticabi.TagKindTypeRef {
		name, err := executor.nominalName(value)
		if err != nil {
			return false, err
		}
		return baseTypeName(name) == baseTypeName(typeName), nil
	}
	if value.tag() == semanticabi.TagKindStructInstance {
		definition, err := executor.cellDefinition(value)
		if err != nil {
			return false, err
		}
		if baseTypeName(executor.symbol(
			executor.program.Definitions[definition].Name,
		)) == base {
			return true, nil
		}
	}
	for _, definition := range executor.definitions[base] {
		record := executor.program.Definitions[definition]
		if record.Kind == semanticabi.ProgramDefinitionTypeAlias &&
			record.TargetType != semanticabi.NoIndex {
			return executor.typeTest(
				value,
				executor.symbol(executor.program.Types[record.TargetType].Name),
			)
		}
		if record.Kind != semanticabi.ProgramDefinitionUnion {
			continue
		}
		for index := record.MemberStart; index < record.MemberStart+record.MemberCount; index++ {
			member := executor.program.DefinitionMembers[index]
			if member.Kind != semanticabi.ProgramDefinitionMemberUnionVariant {
				continue
			}
			matched, err := executor.typeTest(
				value,
				executor.symbol(executor.program.Types[member.Type].Name),
			)
			if err != nil {
				return false, err
			}
			if matched {
				return true, nil
			}
		}
	}
	return false, nil
}
