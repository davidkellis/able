package semanticruntime

import (
	"fmt"
	"reflect"
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

// This model is deliberately test-only. It composes the already-frozen
// numeric pattern records with assignment sites and BindingCells before a live
// assignment opcode or production image section is authorized.
type arrayAssignmentModelTypeKind uint8
type arrayAssignmentModelValueKind uint8
type arrayAssignmentModelOperator uint8

const (
	arrayAssignmentTypePrimitive arrayAssignmentModelTypeKind = iota + 1
	arrayAssignmentTypeNominal
	arrayAssignmentTypeArrayKind
)

const (
	arrayAssignmentValueImmediate arrayAssignmentModelValueKind = iota + 1
	arrayAssignmentValueStruct
	arrayAssignmentValueArray
)

const (
	arrayAssignmentDeclare arrayAssignmentModelOperator = iota + 1
	arrayAssignmentAssign
)

const arrayAssignmentSiteDynamic uint32 = 1

const (
	arrayAssignmentTypeI32 uint32 = iota + 1001
	arrayAssignmentTypeBool
	arrayAssignmentTypePoint
	arrayAssignmentTypeArray
)

const (
	arrayAssignmentSiteFlatRest uint32 = iota + 2001
	arrayAssignmentSiteNestedPoints
	arrayAssignmentSiteWildcardTyped
	arrayAssignmentSitePairDeclare
	arrayAssignmentSitePairAssign
	arrayAssignmentSiteExactArityError
	arrayAssignmentSiteRestArityError
	arrayAssignmentSiteTransactionalTypedError
	arrayAssignmentSiteRejectedDynamic
)

const (
	arrayAssignmentNameFirst uint32 = iota + 3001
	arrayAssignmentNameSecond
	arrayAssignmentNameTail
	arrayAssignmentNameX1
	arrayAssignmentNameY1
	arrayAssignmentNameX2
	arrayAssignmentNameY2
	arrayAssignmentNameRest
	arrayAssignmentNameMiddle
	arrayAssignmentNameA
	arrayAssignmentNameB
	arrayAssignmentNameErrorFirst
	arrayAssignmentNameErrorSecond
	arrayAssignmentNameErrorThird
	arrayAssignmentNameRestFirst
	arrayAssignmentNameRestSecond
	arrayAssignmentNameRestTail
	arrayAssignmentNameTypedFirst
	arrayAssignmentNameTypedSecond
)

type arrayAssignmentModelType struct {
	ID   uint32
	Kind arrayAssignmentModelTypeKind
	Tag  uint32
	Aux  uint32
}

type arrayAssignmentModelValue struct {
	ID         uint32
	TypeID     uint32
	Kind       arrayAssignmentModelValueKind
	Aux        uint32
	Payload    uint64
	ChildStart uint32
	ChildCount uint32
}

type arrayAssignmentModelExpression struct {
	ID    uint32
	Value uint32
	Event uint32
}

type arrayAssignmentModelSite struct {
	ID           uint32
	Pattern      uint32
	BindingStart uint32
	BindingCount uint32
	Expression   uint32
	Operator     arrayAssignmentModelOperator
	Flags        uint32
}

type arrayAssignmentModelProgram struct {
	Types         []arrayAssignmentModelType
	Patterns      []semanticabi.PatternRecord
	Edges         []semanticabi.PatternEdge
	Bindings      []semanticabi.PatternBindingRecord
	Values        []arrayAssignmentModelValue
	ValueChildren []uint32
	Expressions   []arrayAssignmentModelExpression
	Sites         []arrayAssignmentModelSite
}

type arrayAssignmentModelPreflight struct {
	StaticSites  uint32
	DynamicSites uint32
	Executable   uint32
}

type arrayAssignmentModelStats struct {
	ExpressionEvents  []uint32
	ExpressionCounts  map[uint32]uint32
	PatternVisits     uint32
	CommittedWrites   uint32
	MismatchResults   uint32
	OrdinaryCrossings uint32
	MaxRoots          uint64
}

type arrayAssignmentModelExecutor struct {
	heap         *Heap
	program      arrayAssignmentModelProgram
	bindings     map[uint32]semanticabi.ObjectID
	definitions  map[uint32]semanticabi.ObjectID
	environment  semanticabi.ObjectID
	functionRoot RootID
	stats        arrayAssignmentModelStats
}

func TestArrayAssignmentModelComposesFrozenPatternsTransactionally(t *testing.T) {
	program := arrayAssignmentFeasibilityProgram()
	encoded, err := encodeArrayAssignmentModel(program)
	if err != nil {
		t.Fatal(err)
	}
	if len(encoded) != 3236 || len(program.Types) != 4 || len(program.Patterns) != 30 ||
		len(program.Edges) != 20 || len(program.Bindings) != 19 || len(program.Values) != 33 ||
		len(program.ValueChildren) != 25 || len(program.Expressions) != 8 || len(program.Sites) != 9 {
		t.Fatalf("array assignment model census = bytes:%d types:%d patterns:%d edges:%d bindings:%d values:%d children:%d expressions:%d sites:%d",
			len(encoded), len(program.Types), len(program.Patterns), len(program.Edges), len(program.Bindings),
			len(program.Values), len(program.ValueChildren), len(program.Expressions), len(program.Sites))
	}
	again, err := encodeArrayAssignmentModel(arrayAssignmentFeasibilityProgram())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(encoded, again) {
		t.Fatal("array assignment model encoding is not deterministic")
	}
	decoded, err := decodeArrayAssignmentModel(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(decoded, program) {
		t.Fatalf("decoded array assignment model differs")
	}
	assertArrayAssignmentModelFieldKinds(t)
	preflight, err := preflightArrayAssignmentModel(decoded)
	if err != nil {
		t.Fatal(err)
	}
	if preflight != (arrayAssignmentModelPreflight{StaticSites: 8, DynamicSites: 1}) {
		t.Fatalf("preflight = %+v", preflight)
	}
	static := decoded
	static.Sites = append([]arrayAssignmentModelSite(nil), decoded.Sites[:8]...)
	preflight, err = preflightArrayAssignmentModel(static)
	if err != nil {
		t.Fatal(err)
	}
	if preflight != (arrayAssignmentModelPreflight{StaticSites: 8, Executable: 1}) {
		t.Fatalf("static preflight = %+v", preflight)
	}

	executor := newArrayAssignmentModelExecutor(t, static)
	assertArrayAssignmentSuccess(t, executor, arrayAssignmentSiteFlatRest, map[uint32]uint64{
		arrayAssignmentNameFirst: 10, arrayAssignmentNameSecond: 20,
	})
	assertArrayAssignmentArray(t, executor, arrayAssignmentNameTail, 30, 40)
	assertArrayAssignmentSuccess(t, executor, arrayAssignmentSiteNestedPoints, map[uint32]uint64{
		arrayAssignmentNameX1: 1, arrayAssignmentNameY1: 2,
		arrayAssignmentNameX2: 3, arrayAssignmentNameY2: 4,
	})
	assertArrayAssignmentPointRest(t, executor, arrayAssignmentNameRest, 5, 6)
	assertArrayAssignmentSuccess(t, executor, arrayAssignmentSiteWildcardTyped, map[uint32]uint64{
		arrayAssignmentNameMiddle: 2,
	})
	assertArrayAssignmentSuccess(t, executor, arrayAssignmentSitePairDeclare, map[uint32]uint64{
		arrayAssignmentNameA: 1, arrayAssignmentNameB: 11,
	})
	executor.mustStoreBinding(t, arrayAssignmentNameA, arrayAssignmentInteger(0))
	executor.mustStoreBinding(t, arrayAssignmentNameB, arrayAssignmentInteger(0))
	assertArrayAssignmentSuccess(t, executor, arrayAssignmentSitePairAssign, map[uint32]uint64{
		arrayAssignmentNameA: 2, arrayAssignmentNameB: 12,
	})

	beforeBindings := len(executor.bindings)
	for _, site := range []uint32{
		arrayAssignmentSiteExactArityError,
		arrayAssignmentSiteRestArityError,
		arrayAssignmentSiteTransactionalTypedError,
	} {
		result, matched, executeErr := executor.execute(site)
		if executeErr != nil || matched || result.Tag != semanticabi.TagKindError {
			t.Fatalf("site %d mismatch result = tag:%d matched:%v err:%v", site, result.Tag, matched, executeErr)
		}
	}
	if len(executor.bindings) != beforeBindings {
		t.Fatalf("failed patterns committed bindings: before=%d after=%d", beforeBindings, len(executor.bindings))
	}
	for _, name := range []uint32{
		arrayAssignmentNameErrorFirst, arrayAssignmentNameErrorSecond,
		arrayAssignmentNameErrorThird, arrayAssignmentNameRestFirst,
		arrayAssignmentNameRestSecond, arrayAssignmentNameRestTail,
		arrayAssignmentNameTypedFirst, arrayAssignmentNameTypedSecond,
	} {
		if _, ok := executor.bindings[name]; ok {
			t.Fatalf("failed pattern committed binding %d", name)
		}
	}
	if !reflect.DeepEqual(executor.stats.ExpressionEvents, []uint32{1, 2, 3, 4, 5, 6, 7, 8}) {
		t.Fatalf("RHS events = %v", executor.stats.ExpressionEvents)
	}
	for _, expression := range static.Expressions {
		if executor.stats.ExpressionCounts[expression.ID] != 1 {
			t.Fatalf("RHS expression %d evaluated %d times", expression.ID, executor.stats.ExpressionCounts[expression.ID])
		}
	}
	if executor.stats.CommittedWrites != 13 || executor.stats.MismatchResults != 3 ||
		executor.stats.PatternVisits != 27 || executor.stats.MaxRoots == 0 ||
		executor.stats.OrdinaryCrossings != 0 {
		t.Fatalf("assignment stats = %+v", executor.stats)
	}
	executor.closeAndAssertCollected(t)
}

func TestArrayAssignmentModelRejectsDynamicBeforeRHSOrHeapMutation(t *testing.T) {
	executor := newArrayAssignmentModelExecutor(t, arrayAssignmentFeasibilityProgram())
	before := executor.heap.Stats()
	beforeEvents := len(executor.stats.ExpressionEvents)
	if _, _, err := executor.execute(arrayAssignmentSiteRejectedDynamic); err == nil {
		t.Fatal("dynamic array assignment executed")
	}
	if len(executor.stats.ExpressionEvents) != beforeEvents || executor.heap.Stats() != before {
		t.Fatalf("dynamic rejection changed state: before=%+v after=%+v", before, executor.heap.Stats())
	}
	executor.closeAndAssertCollected(t)
}

func newArrayAssignmentModelExecutor(t *testing.T, program arrayAssignmentModelProgram) *arrayAssignmentModelExecutor {
	t.Helper()
	heap := NewHeap()
	environment, err := allocate(heap, semanticabi.LayoutEnvironment, nil)
	if err != nil {
		t.Fatal(err)
	}
	function, err := allocate(heap, semanticabi.LayoutFunction, func(fields []FieldValue) error {
		if err := SetScalar(semanticabi.LayoutFunction, fields, "declaration", 1); err != nil {
			return err
		}
		return SetObjects(semanticabi.LayoutFunction, fields, "environment", environment)
	})
	if err != nil {
		t.Fatal(err)
	}
	functionCell, err := heap.Cell(semanticabi.TagKindFunction, function)
	if err != nil {
		t.Fatal(err)
	}
	root, err := heap.Roots().Open(RootFrames, functionCell)
	if err != nil {
		t.Fatal(err)
	}
	return &arrayAssignmentModelExecutor{
		heap: heap, program: program, environment: environment, functionRoot: root,
		bindings:    make(map[uint32]semanticabi.ObjectID),
		definitions: make(map[uint32]semanticabi.ObjectID),
		stats:       arrayAssignmentModelStats{ExpressionCounts: make(map[uint32]uint32)},
	}
}

func (executor *arrayAssignmentModelExecutor) execute(siteID uint32) (semanticabi.Cell, bool, error) {
	site, ok := executor.site(siteID)
	if !ok {
		return semanticabi.Cell{}, false, fmt.Errorf("array assignment model: unknown site %d", siteID)
	}
	if site.Flags&arrayAssignmentSiteDynamic != 0 {
		return semanticabi.Cell{}, false, fmt.Errorf("array assignment model: dynamic site %d requires pre-start legacy selection", siteID)
	}
	expression, ok := executor.expression(site.Expression)
	if !ok {
		return semanticabi.Cell{}, false, fmt.Errorf("array assignment model: missing expression %d", site.Expression)
	}
	executor.stats.ExpressionEvents = append(executor.stats.ExpressionEvents, expression.Event)
	executor.stats.ExpressionCounts[expression.ID]++
	subject, err := executor.materialize(expression.Value)
	if err != nil {
		return semanticabi.Cell{}, false, err
	}
	frame, err := executor.heap.Roots().Open(RootContinuations, subject)
	if err != nil {
		return semanticabi.Cell{}, false, err
	}
	executor.observeRoots()
	staged := make(map[uint32]semanticabi.Cell)
	matched, err := executor.match(site.Pattern, subject, staged)
	if err != nil {
		_ = executor.heap.Roots().Close(frame)
		return semanticabi.Cell{}, false, err
	}
	if !matched {
		failure, failureErr := executor.mismatchValue()
		if failureErr == nil {
			failureErr = executor.heap.Roots().Replace(frame, subject, failure)
		}
		if closeErr := executor.heap.Roots().Close(frame); failureErr == nil {
			failureErr = closeErr
		}
		executor.stats.MismatchResults++
		return failure, false, failureErr
	}
	rooted := []semanticabi.Cell{subject}
	for binding := site.BindingStart; binding < site.BindingStart+site.BindingCount; binding++ {
		if value, exists := staged[binding]; exists {
			rooted = append(rooted, value)
		}
	}
	if err := executor.heap.Roots().Replace(frame, rooted...); err != nil {
		_ = executor.heap.Roots().Close(frame)
		return semanticabi.Cell{}, false, err
	}
	executor.observeRoots()
	if err := executor.commit(site, staged); err != nil {
		_ = executor.heap.Roots().Close(frame)
		return semanticabi.Cell{}, false, err
	}
	if err := executor.heap.Roots().Close(frame); err != nil {
		return semanticabi.Cell{}, false, err
	}
	return subject, true, nil
}

func (executor *arrayAssignmentModelExecutor) match(patternID uint32, subject semanticabi.Cell, staged map[uint32]semanticabi.Cell) (bool, error) {
	if int(patternID) >= len(executor.program.Patterns) {
		return false, fmt.Errorf("array assignment model: pattern %d is outside image", patternID)
	}
	executor.stats.PatternVisits++
	pattern := executor.program.Patterns[patternID]
	switch pattern.Kind {
	case semanticabi.PatternWildcard:
		return true, nil
	case semanticabi.PatternBinding:
		staged[pattern.Binding] = subject
		return true, nil
	case semanticabi.PatternTyped:
		matched, err := executor.matchesType(subject, pattern.Type)
		if err != nil || !matched {
			return matched, err
		}
		return executor.match(pattern.Child, subject, staged)
	case semanticabi.PatternStruct:
		return executor.matchStruct(pattern, subject, staged)
	case semanticabi.PatternArray:
		return executor.matchArray(pattern, subject, staged)
	default:
		return false, fmt.Errorf("array assignment model: unsupported pattern kind %d", pattern.Kind)
	}
}

func (executor *arrayAssignmentModelExecutor) matchArray(pattern semanticabi.PatternRecord, subject semanticabi.Cell, staged map[uint32]semanticabi.Cell) (bool, error) {
	if subject.Tag != semanticabi.TagKindArray {
		return false, nil
	}
	object, err := executor.heap.Resolve(semanticabi.ObjectID(subject.Payload))
	if err != nil || object.LayoutID != semanticabi.LayoutArray || len(object.Fields) == 0 {
		return false, err
	}
	elements := object.Fields[0].Cells
	required := int(pattern.EdgeCount)
	hasRest := pattern.Flags&semanticabi.PatternFlagHasRest != 0
	if len(elements) < required || !hasRest && len(elements) != required {
		return false, nil
	}
	for offset := uint32(0); offset < pattern.EdgeCount; offset++ {
		edge := executor.program.Edges[pattern.EdgeStart+offset]
		matched, matchErr := executor.match(edge.Pattern, elements[edge.Selector], staged)
		if matchErr != nil || !matched {
			return matched, matchErr
		}
	}
	if pattern.RestBinding != semanticabi.NoIndex {
		rest, restErr := newArrayAssignmentModelArray(executor.heap, elements[required:]...)
		if restErr != nil {
			return false, restErr
		}
		staged[pattern.RestBinding] = rest
	}
	return true, nil
}

func (executor *arrayAssignmentModelExecutor) matchStruct(pattern semanticabi.PatternRecord, subject semanticabi.Cell, staged map[uint32]semanticabi.Cell) (bool, error) {
	if subject.Tag != semanticabi.TagKindStructInstance {
		return false, nil
	}
	object, err := executor.heap.Resolve(semanticabi.ObjectID(subject.Payload))
	if err != nil || object.LayoutID != semanticabi.LayoutStructInstance || len(object.Fields) < 2 || len(object.Fields[0].Objects) != 1 {
		return false, err
	}
	definition, err := executor.heap.Resolve(object.Fields[0].Objects[0])
	if err != nil || definition.LayoutID != semanticabi.LayoutStructDefinition || len(definition.Fields) == 0 {
		return false, err
	}
	if pattern.Type != semanticabi.NoIndex && uint32(definition.Fields[0].Scalar) != pattern.Type {
		return false, nil
	}
	fields := object.Fields[1].Cells
	for offset := uint32(0); offset < pattern.EdgeCount; offset++ {
		edge := executor.program.Edges[pattern.EdgeStart+offset]
		fieldIndex := int(edge.Selector - 1)
		if edge.Kind != semanticabi.PatternSelectorNamedField || fieldIndex < 0 || fieldIndex >= len(fields) {
			return false, nil
		}
		matched, matchErr := executor.match(edge.Pattern, fields[fieldIndex], staged)
		if matchErr != nil || !matched {
			return matched, matchErr
		}
	}
	return true, nil
}

func (executor *arrayAssignmentModelExecutor) matchesType(value semanticabi.Cell, typeID uint32) (bool, error) {
	typeRecord, ok := executor.typeRecord(typeID)
	if !ok {
		return false, fmt.Errorf("array assignment model: unknown type %d", typeID)
	}
	switch typeRecord.Kind {
	case arrayAssignmentTypePrimitive:
		return value.Tag == typeRecord.Tag && value.Aux == typeRecord.Aux, nil
	case arrayAssignmentTypeArrayKind:
		return value.Tag == semanticabi.TagKindArray, nil
	case arrayAssignmentTypeNominal:
		if value.Tag != semanticabi.TagKindStructInstance {
			return false, nil
		}
		object, err := executor.heap.Resolve(semanticabi.ObjectID(value.Payload))
		if err != nil || len(object.Fields) == 0 || len(object.Fields[0].Objects) != 1 {
			return false, err
		}
		definition, err := executor.heap.Resolve(object.Fields[0].Objects[0])
		return err == nil && len(definition.Fields) != 0 && uint32(definition.Fields[0].Scalar) == typeID, err
	default:
		return false, fmt.Errorf("array assignment model: unsupported type kind %d", typeRecord.Kind)
	}
}

func (executor *arrayAssignmentModelExecutor) commit(site arrayAssignmentModelSite, staged map[uint32]semanticabi.Cell) error {
	newBindings := 0
	for binding := site.BindingStart; binding < site.BindingStart+site.BindingCount; binding++ {
		if _, exists := staged[binding]; !exists {
			continue
		}
		name := executor.program.Bindings[binding].Name
		if _, exists := executor.bindings[name]; !exists {
			newBindings++
		}
	}
	if site.Operator == arrayAssignmentDeclare && newBindings == 0 {
		return fmt.Errorf("array assignment model: declaration introduces no binding")
	}
	for binding := site.BindingStart; binding < site.BindingStart+site.BindingCount; binding++ {
		value, exists := staged[binding]
		if !exists {
			continue
		}
		name := executor.program.Bindings[binding].Name
		object, exists := executor.bindings[name]
		if !exists {
			var err error
			object, err = allocate(executor.heap, semanticabi.LayoutBindingCell, func(fields []FieldValue) error {
				if err := SetBytes(semanticabi.LayoutBindingCell, fields, "name", nil); err != nil {
					return err
				}
				return SetCells(semanticabi.LayoutBindingCell, fields, "value", value)
			})
			if err != nil {
				return err
			}
			executor.bindings[name] = object
		} else {
			bindingObject, err := executor.heap.Resolve(object)
			if err != nil {
				return err
			}
			if err := SetCells(semanticabi.LayoutBindingCell, bindingObject.Fields, "value", value); err != nil {
				return err
			}
			if err := executor.heap.Mutate(object, bindingObject.Fields); err != nil {
				return err
			}
		}
		executor.stats.CommittedWrites++
	}
	objects := make([]semanticabi.ObjectID, 0, len(executor.bindings))
	for _, binding := range executor.bindings {
		objects = append(objects, binding)
	}
	environment, err := executor.heap.Resolve(executor.environment)
	if err != nil {
		return err
	}
	if err := SetObjects(semanticabi.LayoutEnvironment, environment.Fields, "bindings", objects...); err != nil {
		return err
	}
	return executor.heap.Mutate(executor.environment, environment.Fields)
}

func (executor *arrayAssignmentModelExecutor) materialize(valueID uint32) (semanticabi.Cell, error) {
	record, ok := executor.value(valueID)
	if !ok {
		return semanticabi.Cell{}, fmt.Errorf("array assignment model: unknown value %d", valueID)
	}
	switch record.Kind {
	case arrayAssignmentValueImmediate:
		typeRecord, ok := executor.typeRecord(record.TypeID)
		if !ok {
			return semanticabi.Cell{}, fmt.Errorf("array assignment model: unknown immediate type %d", record.TypeID)
		}
		return semanticabi.ImmediateCell(typeRecord.Tag, typeRecord.Aux, record.Payload)
	case arrayAssignmentValueArray, arrayAssignmentValueStruct:
		children := make([]semanticabi.Cell, record.ChildCount)
		for offset := range children {
			childID := executor.program.ValueChildren[record.ChildStart+uint32(offset)]
			child, err := executor.materialize(childID)
			if err != nil {
				return semanticabi.Cell{}, err
			}
			children[offset] = child
		}
		if record.Kind == arrayAssignmentValueArray {
			return newArrayAssignmentModelArray(executor.heap, children...)
		}
		return executor.newStruct(record.TypeID, children)
	default:
		return semanticabi.Cell{}, fmt.Errorf("array assignment model: unsupported value kind %d", record.Kind)
	}
}

func (executor *arrayAssignmentModelExecutor) newStruct(typeID uint32, values []semanticabi.Cell) (semanticabi.Cell, error) {
	definition, ok := executor.definitions[typeID]
	if !ok {
		var err error
		definition, err = allocate(executor.heap, semanticabi.LayoutStructDefinition, func(fields []FieldValue) error {
			if err := SetScalar(semanticabi.LayoutStructDefinition, fields, "definition", uint64(typeID)); err != nil {
				return err
			}
			return SetBytes(semanticabi.LayoutStructDefinition, fields, "field_names", nil)
		})
		if err != nil {
			return semanticabi.Cell{}, err
		}
		executor.definitions[typeID] = definition
	}
	instance, err := allocate(executor.heap, semanticabi.LayoutStructInstance, func(fields []FieldValue) error {
		if err := SetObjects(semanticabi.LayoutStructInstance, fields, "definition", definition); err != nil {
			return err
		}
		if err := SetCells(semanticabi.LayoutStructInstance, fields, "fields", values...); err != nil {
			return err
		}
		return SetScalar(semanticabi.LayoutStructInstance, fields, "type_arguments", 0)
	})
	if err != nil {
		return semanticabi.Cell{}, err
	}
	return executor.heap.Cell(semanticabi.TagKindStructInstance, instance)
}

func newArrayAssignmentModelArray(heap *Heap, values ...semanticabi.Cell) (semanticabi.Cell, error) {
	array, err := allocate(heap, semanticabi.LayoutArray, func(fields []FieldValue) error {
		if err := SetCells(semanticabi.LayoutArray, fields, "elements", values...); err != nil {
			return err
		}
		if err := SetScalar(semanticabi.LayoutArray, fields, "element_type", 0); err != nil {
			return err
		}
		return SetScalar(semanticabi.LayoutArray, fields, "revision", 0)
	})
	if err != nil {
		return semanticabi.Cell{}, err
	}
	return heap.Cell(semanticabi.TagKindArray, array)
}

func (executor *arrayAssignmentModelExecutor) mismatchValue() (semanticabi.Cell, error) {
	errorID, err := allocate(executor.heap, semanticabi.LayoutError, func(fields []FieldValue) error {
		if err := SetScalar(semanticabi.LayoutError, fields, "type", 0); err != nil {
			return err
		}
		return SetBytes(semanticabi.LayoutError, fields, "message", []byte("array pattern mismatch"))
	})
	if err != nil {
		return semanticabi.Cell{}, err
	}
	return executor.heap.Cell(semanticabi.TagKindError, errorID)
}

func (executor *arrayAssignmentModelExecutor) observeRoots() {
	if roots := uint64(len(executor.heap.EnumerateRoots())); roots > executor.stats.MaxRoots {
		executor.stats.MaxRoots = roots
	}
}

func (executor *arrayAssignmentModelExecutor) site(id uint32) (arrayAssignmentModelSite, bool) {
	for _, site := range executor.program.Sites {
		if site.ID == id {
			return site, true
		}
	}
	return arrayAssignmentModelSite{}, false
}

func (executor *arrayAssignmentModelExecutor) expression(id uint32) (arrayAssignmentModelExpression, bool) {
	for _, expression := range executor.program.Expressions {
		if expression.ID == id {
			return expression, true
		}
	}
	return arrayAssignmentModelExpression{}, false
}

func (executor *arrayAssignmentModelExecutor) value(id uint32) (arrayAssignmentModelValue, bool) {
	for _, value := range executor.program.Values {
		if value.ID == id {
			return value, true
		}
	}
	return arrayAssignmentModelValue{}, false
}

func (executor *arrayAssignmentModelExecutor) typeRecord(id uint32) (arrayAssignmentModelType, bool) {
	for _, value := range executor.program.Types {
		if value.ID == id {
			return value, true
		}
	}
	return arrayAssignmentModelType{}, false
}

func (executor *arrayAssignmentModelExecutor) bindingValue(name uint32) (semanticabi.Cell, bool, error) {
	binding, ok := executor.bindings[name]
	if !ok {
		return semanticabi.Cell{}, false, nil
	}
	object, err := executor.heap.Resolve(binding)
	if err != nil || len(object.Fields) < 2 || len(object.Fields[1].Cells) != 1 {
		return semanticabi.Cell{}, false, err
	}
	return object.Fields[1].Cells[0], true, nil
}

func (executor *arrayAssignmentModelExecutor) mustStoreBinding(t *testing.T, name uint32, value semanticabi.Cell) {
	t.Helper()
	binding, ok := executor.bindings[name]
	if !ok {
		t.Fatalf("missing binding %d", name)
	}
	object, err := executor.heap.Resolve(binding)
	if err != nil {
		t.Fatal(err)
	}
	if err := SetCells(semanticabi.LayoutBindingCell, object.Fields, "value", value); err != nil {
		t.Fatal(err)
	}
	if err := executor.heap.Mutate(binding, object.Fields); err != nil {
		t.Fatal(err)
	}
}

func (executor *arrayAssignmentModelExecutor) closeAndAssertCollected(t *testing.T) {
	t.Helper()
	if err := executor.heap.Roots().Close(executor.functionRoot); err != nil {
		t.Fatal(err)
	}
	collection, err := executor.heap.Collect()
	if err != nil {
		t.Fatal(err)
	}
	if executor.heap.Stats().LiveObjects != 0 {
		t.Fatalf("array assignment model retained objects: collection=%+v stats=%+v", collection, executor.heap.Stats())
	}
}

func arrayAssignmentInteger(value uint64) semanticabi.Cell {
	cell, _ := semanticabi.ImmediateCell(semanticabi.TagKindInteger, 3, value)
	return cell
}

func assertArrayAssignmentSuccess(t *testing.T, executor *arrayAssignmentModelExecutor, site uint32, want map[uint32]uint64) {
	t.Helper()
	result, matched, err := executor.execute(site)
	if err != nil || !matched || result.Tag != semanticabi.TagKindArray {
		t.Fatalf("site %d result = tag:%d matched:%v err:%v", site, result.Tag, matched, err)
	}
	for name, payload := range want {
		value, ok, err := executor.bindingValue(name)
		if err != nil || !ok || value.Tag != semanticabi.TagKindInteger || value.Payload != payload {
			t.Fatalf("site %d binding %d = %+v ok:%v err:%v", site, name, value, ok, err)
		}
	}
}

func assertArrayAssignmentArray(t *testing.T, executor *arrayAssignmentModelExecutor, name uint32, want ...uint64) {
	t.Helper()
	value, ok, err := executor.bindingValue(name)
	if err != nil || !ok {
		t.Fatalf("Array binding %d missing: %v", name, err)
	}
	object, err := executor.heap.Resolve(semanticabi.ObjectID(value.Payload))
	if err != nil {
		t.Fatal(err)
	}
	if len(object.Fields) == 0 || len(object.Fields[0].Cells) != len(want) {
		t.Fatalf("Array binding %d = %+v", name, object)
	}
	for index, payload := range want {
		if object.Fields[0].Cells[index].Payload != payload {
			t.Fatalf("Array binding %d[%d] = %d, want %d", name, index, object.Fields[0].Cells[index].Payload, payload)
		}
	}
}

func assertArrayAssignmentPointRest(t *testing.T, executor *arrayAssignmentModelExecutor, name uint32, x, y uint64) {
	t.Helper()
	value, ok, err := executor.bindingValue(name)
	if err != nil || !ok {
		t.Fatalf("Point rest %d missing: %v", name, err)
	}
	array, err := executor.heap.Resolve(semanticabi.ObjectID(value.Payload))
	if err != nil || len(array.Fields) == 0 || len(array.Fields[0].Cells) != 1 {
		t.Fatalf("Point rest Array = %+v err=%v", array, err)
	}
	point, err := executor.heap.Resolve(semanticabi.ObjectID(array.Fields[0].Cells[0].Payload))
	if err != nil || len(point.Fields) < 2 || len(point.Fields[1].Cells) != 2 ||
		point.Fields[1].Cells[0].Payload != x || point.Fields[1].Cells[1].Payload != y {
		t.Fatalf("Point rest value = %+v err=%v", point, err)
	}
}
