package semanticruntime

import (
	"bytes"
	"fmt"
	"reflect"
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

// The match model is deliberately test-only and production-neutral. It proves
// that compositional pattern decisions can be frozen without retaining AST
// nodes or legacy values before the live program image gains match records.
type matchModelPatternKind uint8
type matchModelTypeKind uint8
type matchModelSelectorKind uint8
type matchModelGuardKind uint8
type matchModelBodyKind uint8

const (
	matchPatternWildcard matchModelPatternKind = iota + 1
	matchPatternBinding
	matchPatternLiteral
	matchPatternTyped
	matchPatternStruct
	matchPatternArray
)

const (
	matchTypePrimitive matchModelTypeKind = iota + 1
	matchTypeNominal
	matchTypeInterface
	matchTypeUnion
)

const (
	matchSelectorStructField matchModelSelectorKind = iota + 1
	matchSelectorArrayElement
)

const (
	matchGuardNone matchModelGuardKind = iota
	matchGuardBindingGreaterThan
)

const (
	matchBodyConstant matchModelBodyKind = iota + 1
	matchBodyBinding
)

const matchModelSiteDynamic uint32 = 1

const (
	matchTypeI32 uint32 = iota + 1001
	matchTypeString
	matchTypeOuter
	matchTypeInner
	matchTypeDivisionError
	matchTypeError
	matchTypeNumericOrString
	matchTypeArray
	matchTypeNonExhaustiveError
)

const (
	matchBindingWhole uint32 = iota + 2001
	matchBindingValue
	matchBindingRest
	matchBindingGuard
	matchBindingError
)

const (
	matchExprLiteralSubject uint32 = iota + 3001
	matchExprNestedSubject
	matchExprErrorSubject
	matchExprNonExhaustiveSubject
	matchExprStringSubject
	matchExprGuardFalseSubject
)

const (
	matchSiteLiteral uint32 = iota + 4001
	matchSiteNested
	matchSiteError
	matchSiteNonExhaustive
	matchSiteString
	matchSiteGuardFalse
)

type matchModelType struct {
	ID          uint32
	Kind        matchModelTypeKind
	Tag         uint32
	Aux         uint32
	MemberStart uint32
	MemberCount uint32
}

type matchModelConstant struct {
	ID      uint32
	Tag     uint32
	Aux     uint32
	Payload uint64
	Data    []byte
}

type matchModelPattern struct {
	ID          uint32
	Kind        matchModelPatternKind
	TypeID      uint32
	ConstantID  uint32
	BindingID   uint32
	ChildStart  uint32
	ChildCount  uint32
	RestBinding uint32
	Flags       uint32
}

type matchModelEdge struct {
	Kind      matchModelSelectorKind
	Selector  uint32
	PatternID uint32
}

type matchModelGuard struct {
	ID         uint32
	Kind       matchModelGuardKind
	BindingID  uint32
	ConstantID uint32
}

type matchModelBody struct {
	ID        uint32
	Kind      matchModelBodyKind
	OperandID uint32
}

type matchModelExpression struct {
	ID        uint32
	StateSlot uint32
	Flags     uint32
}

type matchModelClause struct {
	PatternID uint32
	GuardID   uint32
	BodyID    uint32
}

type matchModelSite struct {
	ID              uint32
	SubjectID       uint32
	SubjectTypeID   uint32
	ClauseStart     uint32
	ClauseCount     uint32
	ResultTypeID    uint32
	Flags           uint32
	ExhaustiveProof uint32
}

type matchModelProgram struct {
	Types       []matchModelType
	TypeMembers []uint32
	Constants   []matchModelConstant
	Patterns    []matchModelPattern
	Edges       []matchModelEdge
	Guards      []matchModelGuard
	Bodies      []matchModelBody
	Expressions []matchModelExpression
	Clauses     []matchModelClause
	Sites       []matchModelSite
}

type matchModelPreflight struct {
	StaticSites  uint32
	DynamicSites uint32
	Executable   uint32
}

type matchModelBinding struct {
	ID    uint32
	Value semanticabi.Cell
}

type matchModelStats struct {
	ExpressionCounts  map[uint32]uint64
	Trace             []uint32
	MaxEnumeratedRoot uint64
	MaxRootCells      uint64
	OrdinaryCrossings uint64
}

type matchModelExecutor struct {
	heap      *Heap
	program   matchModelProgram
	state     map[uint32]semanticabi.Cell
	stateRoot RootID
	stats     matchModelStats
}

func TestMatchPatternModelUsesASTFreeDecisionImage(t *testing.T) {
	program := matchFeasibilityProgram()
	encoded, err := encodeMatchModel(program)
	if err != nil {
		t.Fatal(err)
	}
	again, err := encodeMatchModel(matchFeasibilityProgram())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(encoded, again) {
		t.Fatal("match model encoding is not deterministic")
	}
	decoded, err := decodeMatchModel(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(decoded, program) {
		t.Fatalf("decoded model differs:\n got %#v\nwant %#v", decoded, program)
	}
	assertMatchModelFieldKinds(t)
	preflight, err := preflightMatchModel(decoded)
	if err != nil {
		t.Fatal(err)
	}
	if preflight != (matchModelPreflight{StaticSites: 6, Executable: 1}) {
		t.Fatalf("preflight = %+v", preflight)
	}

	executor := newMatchModelExecutor(t, decoded)
	defer closeMatchModel(t, executor)

	t.Run("literal_binding_guard_first_match_and_subject_once", func(t *testing.T) {
		got, clause, err := executor.execute(matchSiteLiteral)
		assertMatchModelInteger(t, got, 30, err)
		if clause != 1 {
			t.Fatalf("selected clause = %d, want 1", clause)
		}
		if executor.stats.ExpressionCounts[matchExprLiteralSubject] != 1 {
			t.Fatalf("subject evaluations = %d", executor.stats.ExpressionCounts[matchExprLiteralSubject])
		}
		if len(executor.stats.Trace) < 2 ||
			executor.stats.Trace[0] != 1 ||
			executor.stats.Trace[1] != 2 {
			t.Fatalf("clause order trace = %v", executor.stats.Trace)
		}
	})

	t.Run("nested_struct_array_destructures_left_to_right", func(t *testing.T) {
		executor.stats.Trace = nil
		got, clause, err := executor.execute(matchSiteNested)
		if err != nil {
			t.Fatal(err)
		}
		want := executor.state[2]
		if got != want || got.Tag != semanticabi.TagKindStructInstance {
			t.Fatalf("returned alias = %+v, want %+v", got, want)
		}
		if clause != 0 {
			t.Fatalf("selected clause = %d, want 0", clause)
		}
		wantTrace := []uint32{1, 100, 101, 200, 201}
		if !reflect.DeepEqual(executor.stats.Trace, wantTrace) {
			t.Fatalf("destructuring trace = %v, want %v", executor.stats.Trace, wantTrace)
		}
	})

	t.Run("typed_error_matching_preserves_error_identity", func(t *testing.T) {
		executor.stats.Trace = nil
		got, _, err := executor.execute(matchSiteError)
		if err != nil {
			t.Fatal(err)
		}
		want := executor.state[3]
		if got != want || got.Tag != semanticabi.TagKindError {
			t.Fatalf("matched error = %+v, want identity %+v", got, want)
		}
	})

	t.Run("non_exhaustive_match_is_a_semantic_error", func(t *testing.T) {
		got, clause, err := executor.execute(matchSiteNonExhaustive)
		if err != nil {
			t.Fatal(err)
		}
		if clause != ^uint32(0) || got.Tag != semanticabi.TagKindError {
			t.Fatalf("non-exhaustive result = %+v clause=%d", got, clause)
		}
		object, err := executor.heap.Resolve(semanticabi.ObjectID(got.Payload))
		if err != nil {
			t.Fatal(err)
		}
		if object.Fields[0].Scalar != uint64(matchTypeNonExhaustiveError) {
			t.Fatalf("non-exhaustive error type = %d", object.Fields[0].Scalar)
		}
		executor.state[3] = got
		if err := executor.refreshStateRoot(); err != nil {
			t.Fatal(err)
		}
		rematched, errorClause, err := executor.execute(matchSiteError)
		if err != nil {
			t.Fatal(err)
		}
		if errorClause != 1 || rematched != got {
			t.Fatalf("open Error match = %+v clause=%d, want original error in clause 1", rematched, errorClause)
		}
	})

	t.Run("string_literal_uses_semantic_value_equality", func(t *testing.T) {
		got, _, err := executor.execute(matchSiteString)
		assertMatchModelInteger(t, got, 30, err)
	})

	t.Run("failed_guard_discards_tentative_binding_scope", func(t *testing.T) {
		got, clause, err := executor.execute(matchSiteGuardFalse)
		assertMatchModelInteger(t, got, 1, err)
		if clause != 1 {
			t.Fatalf("selected clause = %d, want clean fallback clause 1", clause)
		}
		if executor.stats.ExpressionCounts[matchExprGuardFalseSubject] != 1 {
			t.Fatal("guard-false subject was not evaluated exactly once")
		}
	})

	t.Run("dynamic_site_rejects_before_subject_evaluation", func(t *testing.T) {
		dynamic := decoded
		dynamic.Sites = append([]matchModelSite(nil), decoded.Sites...)
		dynamic.Sites[0].Flags = matchModelSiteDynamic
		check, err := preflightMatchModel(dynamic)
		if err != nil {
			t.Fatal(err)
		}
		if check.Executable != 0 || check.DynamicSites != 1 {
			t.Fatalf("dynamic preflight = %+v", check)
		}
		fresh := newMatchModelExecutor(t, dynamic)
		if _, _, err := fresh.execute(matchSiteLiteral); err == nil {
			t.Fatal("dynamic site executed")
		}
		if fresh.stats.ExpressionCounts[matchExprLiteralSubject] != 0 {
			t.Fatal("dynamic rejection evaluated subject")
		}
		closeMatchModel(t, fresh)
	})
}

func matchFeasibilityProgram() matchModelProgram {
	const (
		cZero uint32 = iota + 1
		cOne
		cTen
		cThirty
		cNegative
		cHello
	)
	const (
		pLitOne uint32 = iota + 1
		pGuardBinding
		pWildcard
		pTypedValue
		pInner
		pArray
		pOuter
		pTypedError
		pLitZero
		pLitHello
		pBinding
		pTypedAnyError
	)
	return matchModelProgram{
		Types: []matchModelType{
			{ID: matchTypeI32, Kind: matchTypePrimitive, Tag: semanticabi.TagKindInteger, Aux: 3},
			{ID: matchTypeString, Kind: matchTypePrimitive, Tag: semanticabi.TagKindString},
			{ID: matchTypeOuter, Kind: matchTypeNominal, Tag: semanticabi.TagKindStructInstance},
			{ID: matchTypeInner, Kind: matchTypeNominal, Tag: semanticabi.TagKindStructInstance},
			{ID: matchTypeDivisionError, Kind: matchTypeNominal, Tag: semanticabi.TagKindError},
			{ID: matchTypeError, Kind: matchTypeInterface, Tag: semanticabi.TagKindError},
			{ID: matchTypeNumericOrString, Kind: matchTypeUnion, MemberCount: 2},
			{ID: matchTypeArray, Kind: matchTypePrimitive, Tag: semanticabi.TagKindArray},
			{ID: matchTypeNonExhaustiveError, Kind: matchTypeNominal, Tag: semanticabi.TagKindError},
		},
		TypeMembers: []uint32{matchTypeI32, matchTypeString},
		Constants: []matchModelConstant{
			{ID: cZero, Tag: semanticabi.TagKindInteger, Aux: 3},
			{ID: cOne, Tag: semanticabi.TagKindInteger, Aux: 3, Payload: 1},
			{ID: cTen, Tag: semanticabi.TagKindInteger, Aux: 3, Payload: 10},
			{ID: cThirty, Tag: semanticabi.TagKindInteger, Aux: 3, Payload: 30},
			{ID: cNegative, Tag: semanticabi.TagKindInteger, Aux: 3, Payload: ^uint64(0)},
			{ID: cHello, Tag: semanticabi.TagKindString, Data: []byte("hello")},
		},
		Patterns: []matchModelPattern{
			{ID: pLitOne, Kind: matchPatternLiteral, ConstantID: cOne},
			{ID: pGuardBinding, Kind: matchPatternTyped, TypeID: matchTypeNumericOrString, BindingID: matchBindingGuard},
			{ID: pWildcard, Kind: matchPatternWildcard},
			{ID: pTypedValue, Kind: matchPatternTyped, TypeID: matchTypeI32, BindingID: matchBindingValue},
			{ID: pInner, Kind: matchPatternStruct, TypeID: matchTypeInner, ChildStart: 0, ChildCount: 1},
			{ID: pArray, Kind: matchPatternArray, TypeID: matchTypeArray, ChildStart: 1, ChildCount: 1, RestBinding: matchBindingRest},
			{ID: pOuter, Kind: matchPatternStruct, TypeID: matchTypeOuter, BindingID: matchBindingWhole, ChildStart: 2, ChildCount: 2},
			{ID: pTypedError, Kind: matchPatternTyped, TypeID: matchTypeDivisionError, BindingID: matchBindingError},
			{ID: pLitZero, Kind: matchPatternLiteral, ConstantID: cZero},
			{ID: pLitHello, Kind: matchPatternLiteral, ConstantID: cHello},
			{ID: pBinding, Kind: matchPatternBinding, BindingID: matchBindingGuard},
			{ID: pTypedAnyError, Kind: matchPatternTyped, TypeID: matchTypeError, BindingID: matchBindingError},
		},
		Edges: []matchModelEdge{
			{Kind: matchSelectorStructField, Selector: 201, PatternID: pTypedValue},
			{Kind: matchSelectorArrayElement, Selector: 0, PatternID: pInner},
			{Kind: matchSelectorStructField, Selector: 100, PatternID: pLitOne},
			{Kind: matchSelectorStructField, Selector: 101, PatternID: pArray},
		},
		Guards: []matchModelGuard{
			{ID: 1, Kind: matchGuardBindingGreaterThan, BindingID: matchBindingGuard, ConstantID: cOne},
			{ID: 2, Kind: matchGuardBindingGreaterThan, BindingID: matchBindingValue, ConstantID: cTen},
		},
		Bodies: []matchModelBody{
			{ID: 1, Kind: matchBodyConstant, OperandID: cOne},
			{ID: 2, Kind: matchBodyConstant, OperandID: cThirty},
			{ID: 3, Kind: matchBodyConstant, OperandID: cNegative},
			{ID: 4, Kind: matchBodyBinding, OperandID: matchBindingWhole},
			{ID: 5, Kind: matchBodyBinding, OperandID: matchBindingError},
			{ID: 6, Kind: matchBodyBinding, OperandID: matchBindingGuard},
		},
		Expressions: []matchModelExpression{
			{ID: matchExprLiteralSubject, StateSlot: 1},
			{ID: matchExprNestedSubject, StateSlot: 2},
			{ID: matchExprErrorSubject, StateSlot: 3},
			{ID: matchExprNonExhaustiveSubject, StateSlot: 4},
			{ID: matchExprStringSubject, StateSlot: 5},
			{ID: matchExprGuardFalseSubject, StateSlot: 6},
		},
		Clauses: []matchModelClause{
			{PatternID: pLitOne, BodyID: 1},
			{PatternID: pGuardBinding, GuardID: 1, BodyID: 2},
			{PatternID: pWildcard, BodyID: 3},
			{PatternID: pOuter, GuardID: 2, BodyID: 4},
			{PatternID: pWildcard, BodyID: 3},
			{PatternID: pTypedError, BodyID: 5},
			{PatternID: pTypedAnyError, BodyID: 5},
			{PatternID: pLitZero, BodyID: 1},
			{PatternID: pLitHello, BodyID: 2},
			{PatternID: pWildcard, BodyID: 3},
			{PatternID: pGuardBinding, GuardID: 1, BodyID: 2},
			{PatternID: pBinding, BodyID: 6},
		},
		Sites: []matchModelSite{
			{ID: matchSiteLiteral, SubjectID: matchExprLiteralSubject, SubjectTypeID: matchTypeI32, ClauseCount: 3, ResultTypeID: matchTypeI32, ExhaustiveProof: 1},
			{ID: matchSiteNested, SubjectID: matchExprNestedSubject, SubjectTypeID: matchTypeOuter, ClauseStart: 3, ClauseCount: 2, ResultTypeID: matchTypeOuter, ExhaustiveProof: 1},
			{ID: matchSiteError, SubjectID: matchExprErrorSubject, SubjectTypeID: matchTypeError, ClauseStart: 5, ClauseCount: 2, ResultTypeID: matchTypeError, ExhaustiveProof: 1},
			{ID: matchSiteNonExhaustive, SubjectID: matchExprNonExhaustiveSubject, SubjectTypeID: matchTypeI32, ClauseStart: 7, ClauseCount: 1, ResultTypeID: matchTypeI32},
			{ID: matchSiteString, SubjectID: matchExprStringSubject, SubjectTypeID: matchTypeString, ClauseStart: 8, ClauseCount: 2, ResultTypeID: matchTypeI32, ExhaustiveProof: 1},
			{ID: matchSiteGuardFalse, SubjectID: matchExprGuardFalseSubject, SubjectTypeID: matchTypeI32, ClauseStart: 10, ClauseCount: 2, ResultTypeID: matchTypeI32, ExhaustiveProof: 1},
		},
	}
}

func newMatchModelExecutor(t *testing.T, program matchModelProgram) *matchModelExecutor {
	t.Helper()
	heap := NewHeap()
	inner := mustMatchModelStruct(t, heap, matchTypeInner, matchModelInteger(20))
	array := mustMatchModelArray(t, heap, inner, matchModelInteger(99))
	outer := mustMatchModelStruct(t, heap, matchTypeOuter, matchModelInteger(1), array)
	errCell := mustMatchModelError(t, heap, matchTypeDivisionError, matchModelInteger(0))
	stringCell := mustMatchModelString(t, heap, "hello")
	state := map[uint32]semanticabi.Cell{
		1: matchModelInteger(2),
		2: outer,
		3: errCell,
		4: matchModelInteger(99),
		5: stringCell,
		6: matchModelInteger(1),
	}
	values := make([]semanticabi.Cell, 0, len(state))
	for slot := uint32(1); slot <= uint32(len(state)); slot++ {
		values = append(values, state[slot])
	}
	root, rootErr := heap.Roots().Open(RootFrames, values...)
	if rootErr != nil {
		t.Fatal(rootErr)
	}
	executor := &matchModelExecutor{
		heap: heap, program: program, state: state, stateRoot: root,
		stats: matchModelStats{ExpressionCounts: make(map[uint32]uint64)},
	}
	executor.observeRoots()
	return executor
}

func (executor *matchModelExecutor) execute(siteID uint32) (semanticabi.Cell, uint32, error) {
	site, ok := matchModelSiteByID(executor.program, siteID)
	if !ok {
		return semanticabi.Cell{}, 0, fmt.Errorf("match model: unknown site %d", siteID)
	}
	if site.Flags&matchModelSiteDynamic != 0 {
		return semanticabi.Cell{}, 0, fmt.Errorf("match model: dynamic site %d requires legacy selection", siteID)
	}
	expression, ok := matchModelExpressionByID(executor.program, site.SubjectID)
	if !ok {
		return semanticabi.Cell{}, 0, fmt.Errorf("match model: unknown expression %d", site.SubjectID)
	}
	executor.stats.ExpressionCounts[expression.ID]++
	subject, ok := executor.state[expression.StateSlot]
	if !ok {
		return semanticabi.Cell{}, 0, fmt.Errorf("match model: empty state slot %d", expression.StateSlot)
	}
	frame, err := executor.heap.Roots().Open(RootFrames, subject)
	if err != nil {
		return semanticabi.Cell{}, 0, err
	}
	executor.observeRoots()
	defer func() { _ = executor.heap.Roots().Close(frame) }()
	for offset := uint32(0); offset < site.ClauseCount; offset++ {
		executor.stats.Trace = append(executor.stats.Trace, offset+1)
		clause := executor.program.Clauses[site.ClauseStart+offset]
		bindings := make([]matchModelBinding, 0, 8)
		matched, matchErr := executor.match(clause.PatternID, subject, &bindings, frame)
		if matchErr != nil {
			return semanticabi.Cell{}, 0, matchErr
		}
		if !matched {
			continue
		}
		passed, guardErr := executor.guard(clause.GuardID, bindings)
		if guardErr != nil {
			return semanticabi.Cell{}, 0, guardErr
		}
		if !passed {
			if err := executor.refreshMatchRoots(frame, subject, nil); err != nil {
				return semanticabi.Cell{}, 0, err
			}
			continue
		}
		result, bodyErr := executor.body(clause.BodyID, bindings)
		return result, offset, bodyErr
	}
	result, err := mustMatchModelErrorValue(
		executor.heap,
		matchTypeNonExhaustiveError,
		[]byte("Non-exhaustive match"),
		subject,
	)
	return result, ^uint32(0), err
}

func (executor *matchModelExecutor) match(
	patternID uint32,
	value semanticabi.Cell,
	bindings *[]matchModelBinding,
	frame RootID,
) (bool, error) {
	pattern, ok := matchModelPatternByID(executor.program, patternID)
	if !ok {
		return false, fmt.Errorf("match model: unknown pattern %d", patternID)
	}
	start := len(*bindings)
	rollback := func() {
		*bindings = (*bindings)[:start]
		_ = executor.refreshMatchRoots(frame, value, *bindings)
	}
	switch pattern.Kind {
	case matchPatternWildcard:
	case matchPatternBinding:
	case matchPatternLiteral:
		constant, _ := matchModelConstantByID(executor.program, pattern.ConstantID)
		equal, err := executor.literalEqual(value, constant)
		if err != nil || !equal {
			rollback()
			return equal, err
		}
	case matchPatternTyped:
		matches, err := executor.typeMatches(pattern.TypeID, value)
		if err != nil || !matches {
			rollback()
			return matches, err
		}
	case matchPatternStruct:
		matches, err := executor.typeMatches(pattern.TypeID, value)
		if err != nil || !matches {
			rollback()
			return matches, err
		}
		object, err := executor.heap.Resolve(semanticabi.ObjectID(value.Payload))
		if err != nil {
			return false, err
		}
		fields := object.Fields[1].Cells
		for index := pattern.ChildStart; index < pattern.ChildStart+pattern.ChildCount; index++ {
			edge := executor.program.Edges[index]
			executor.stats.Trace = append(executor.stats.Trace, edge.Selector)
			if edge.Kind != matchSelectorStructField {
				return false, fmt.Errorf("match model: non-struct selector in struct pattern")
			}
			fieldIndex := matchModelFieldIndex(edge.Selector)
			if fieldIndex >= len(fields) {
				rollback()
				return false, nil
			}
			matched, err := executor.match(edge.PatternID, fields[fieldIndex], bindings, frame)
			if err != nil || !matched {
				rollback()
				return matched, err
			}
		}
	case matchPatternArray:
		if value.Tag != semanticabi.TagKindArray {
			rollback()
			return false, nil
		}
		object, err := executor.heap.Resolve(semanticabi.ObjectID(value.Payload))
		if err != nil {
			return false, err
		}
		elements := object.Fields[0].Cells
		required := int(pattern.ChildCount)
		if len(elements) < required ||
			pattern.RestBinding == 0 && len(elements) != required {
			rollback()
			return false, nil
		}
		for index := pattern.ChildStart; index < pattern.ChildStart+pattern.ChildCount; index++ {
			edge := executor.program.Edges[index]
			executor.stats.Trace = append(executor.stats.Trace, 200+edge.Selector)
			if edge.Kind != matchSelectorArrayElement || int(edge.Selector) >= len(elements) {
				rollback()
				return false, nil
			}
			matched, err := executor.match(edge.PatternID, elements[edge.Selector], bindings, frame)
			if err != nil || !matched {
				rollback()
				return matched, err
			}
		}
		if pattern.RestBinding != 0 {
			rest, err := newMatchModelArray(executor.heap, elements[required:]...)
			if err != nil {
				return false, err
			}
			*bindings = append(*bindings, matchModelBinding{ID: pattern.RestBinding, Value: rest})
			if err := executor.refreshMatchRoots(frame, value, *bindings); err != nil {
				return false, err
			}
		}
	default:
		return false, fmt.Errorf("match model: unsupported pattern kind %d", pattern.Kind)
	}
	if pattern.BindingID != 0 {
		*bindings = append(*bindings, matchModelBinding{ID: pattern.BindingID, Value: value})
		if err := executor.refreshMatchRoots(frame, value, *bindings); err != nil {
			return false, err
		}
	}
	return true, nil
}

func (executor *matchModelExecutor) guard(id uint32, bindings []matchModelBinding) (bool, error) {
	if id == 0 {
		return true, nil
	}
	guard, ok := matchModelGuardByID(executor.program, id)
	if !ok {
		return false, fmt.Errorf("match model: unknown guard %d", id)
	}
	value, ok := matchModelBindingValue(bindings, guard.BindingID)
	if !ok {
		return false, fmt.Errorf("match model: guard binding %d is absent", guard.BindingID)
	}
	constant, _ := matchModelConstantByID(executor.program, guard.ConstantID)
	if value.Tag != semanticabi.TagKindInteger || constant.Tag != semanticabi.TagKindInteger {
		return false, nil
	}
	return int64(value.Payload) > int64(constant.Payload), nil
}

func (executor *matchModelExecutor) body(id uint32, bindings []matchModelBinding) (semanticabi.Cell, error) {
	body, ok := matchModelBodyByID(executor.program, id)
	if !ok {
		return semanticabi.Cell{}, fmt.Errorf("match model: unknown body %d", id)
	}
	switch body.Kind {
	case matchBodyConstant:
		constant, _ := matchModelConstantByID(executor.program, body.OperandID)
		return executor.constantCell(constant)
	case matchBodyBinding:
		value, ok := matchModelBindingValue(bindings, body.OperandID)
		if !ok {
			return semanticabi.Cell{}, fmt.Errorf("match model: body binding %d is absent", body.OperandID)
		}
		return value, nil
	default:
		return semanticabi.Cell{}, fmt.Errorf("match model: invalid body kind %d", body.Kind)
	}
}

func (executor *matchModelExecutor) literalEqual(value semanticabi.Cell, constant matchModelConstant) (bool, error) {
	if value.Tag != constant.Tag {
		return false, nil
	}
	if constant.Tag != semanticabi.TagKindString {
		return value.Aux == constant.Aux && value.Payload == constant.Payload, nil
	}
	object, err := executor.heap.Resolve(semanticabi.ObjectID(value.Payload))
	if err != nil {
		return false, err
	}
	return bytes.Equal(object.Fields[0].Bytes, constant.Data), nil
}

func (executor *matchModelExecutor) typeMatches(typeID uint32, value semanticabi.Cell) (bool, error) {
	record, ok := matchModelTypeByID(executor.program, typeID)
	if !ok {
		return false, fmt.Errorf("match model: unknown type %d", typeID)
	}
	switch record.Kind {
	case matchTypeInterface:
		// Error and other open interfaces are covered by their semantic
		// carrier/conformance fact, not by enumerating today's implementations.
		if record.Tag != 0 && value.Tag == record.Tag {
			return true, nil
		}
		fallthrough
	case matchTypeUnion:
		for index := record.MemberStart; index < record.MemberStart+record.MemberCount; index++ {
			if matched, err := executor.typeMatches(executor.program.TypeMembers[index], value); err != nil || matched {
				return matched, err
			}
		}
		return false, nil
	case matchTypePrimitive:
		return value.Tag == record.Tag &&
			(record.Aux == 0 || value.Aux == record.Aux), nil
	case matchTypeNominal:
		if value.Tag != record.Tag {
			return false, nil
		}
		object, err := executor.heap.Resolve(semanticabi.ObjectID(value.Payload))
		if err != nil {
			return false, err
		}
		if value.Tag == semanticabi.TagKindError {
			return object.Fields[0].Scalar == uint64(typeID), nil
		}
		definition, err := executor.heap.Resolve(object.Fields[0].Objects[0])
		if err != nil {
			return false, err
		}
		return definition.Fields[0].Scalar == uint64(typeID), nil
	default:
		return false, fmt.Errorf("match model: invalid type kind %d", record.Kind)
	}
}

func (executor *matchModelExecutor) refreshStateRoot() error {
	values := make([]semanticabi.Cell, 0, len(executor.state))
	for slot := uint32(1); slot <= uint32(len(executor.state)); slot++ {
		values = append(values, executor.state[slot])
	}
	return executor.heap.Roots().Replace(executor.stateRoot, values...)
}

func (executor *matchModelExecutor) constantCell(constant matchModelConstant) (semanticabi.Cell, error) {
	if constant.Tag == semanticabi.TagKindString {
		return newMatchModelString(executor.heap, string(constant.Data))
	}
	return semanticabi.ImmediateCell(constant.Tag, constant.Aux, constant.Payload)
}

func (executor *matchModelExecutor) refreshMatchRoots(
	frame RootID,
	subject semanticabi.Cell,
	bindings []matchModelBinding,
) error {
	cells := make([]semanticabi.Cell, 1, len(bindings)+1)
	cells[0] = subject
	for _, binding := range bindings {
		cells = append(cells, binding.Value)
	}
	if err := executor.heap.Roots().Replace(frame, cells...); err != nil {
		return err
	}
	executor.observeRoots()
	return nil
}

func (executor *matchModelExecutor) observeRoots() {
	roots := executor.heap.EnumerateRoots()
	if uint64(len(roots)) > executor.stats.MaxEnumeratedRoot {
		executor.stats.MaxEnumeratedRoot = uint64(len(roots))
	}
	var cells uint64
	for _, root := range roots {
		cells += uint64(len(root.Cells))
	}
	if cells > executor.stats.MaxRootCells {
		executor.stats.MaxRootCells = cells
	}
}

func matchModelFieldIndex(selector uint32) int {
	switch selector {
	case 100, 201:
		return 0
	case 101:
		return 1
	default:
		return int(selector)
	}
}

func matchModelBindingValue(values []matchModelBinding, id uint32) (semanticabi.Cell, bool) {
	for index := len(values) - 1; index >= 0; index-- {
		if values[index].ID == id {
			return values[index].Value, true
		}
	}
	return semanticabi.Cell{}, false
}

func matchModelInteger(value uint64) semanticabi.Cell {
	cell, _ := semanticabi.ImmediateCell(semanticabi.TagKindInteger, 3, value)
	return cell
}

func newMatchModelArray(heap *Heap, values ...semanticabi.Cell) (semanticabi.Cell, error) {
	id, err := allocate(heap, semanticabi.LayoutArray, func(fields []FieldValue) error {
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
	return heap.Cell(semanticabi.TagKindArray, id)
}

func mustMatchModelArray(t *testing.T, heap *Heap, values ...semanticabi.Cell) semanticabi.Cell {
	t.Helper()
	cell, err := newMatchModelArray(heap, values...)
	if err != nil {
		t.Fatal(err)
	}
	return cell
}

func mustMatchModelStruct(t *testing.T, heap *Heap, typeID uint32, values ...semanticabi.Cell) semanticabi.Cell {
	t.Helper()
	definition, err := allocate(heap, semanticabi.LayoutStructDefinition, func(fields []FieldValue) error {
		if err := SetScalar(semanticabi.LayoutStructDefinition, fields, "definition", uint64(typeID)); err != nil {
			return err
		}
		return SetBytes(semanticabi.LayoutStructDefinition, fields, "field_names", nil)
	})
	if err != nil {
		t.Fatal(err)
	}
	instance, err := allocate(heap, semanticabi.LayoutStructInstance, func(fields []FieldValue) error {
		if err := SetObjects(semanticabi.LayoutStructInstance, fields, "definition", definition); err != nil {
			return err
		}
		if err := SetCells(semanticabi.LayoutStructInstance, fields, "fields", values...); err != nil {
			return err
		}
		return SetScalar(semanticabi.LayoutStructInstance, fields, "type_arguments", 0)
	})
	if err != nil {
		t.Fatal(err)
	}
	cell, err := heap.Cell(semanticabi.TagKindStructInstance, instance)
	if err != nil {
		t.Fatal(err)
	}
	return cell
}

func newMatchModelString(heap *Heap, value string) (semanticabi.Cell, error) {
	id, err := allocate(heap, semanticabi.LayoutString, func(fields []FieldValue) error {
		return SetBytes(semanticabi.LayoutString, fields, "utf8", []byte(value))
	})
	if err != nil {
		return semanticabi.Cell{}, err
	}
	return heap.Cell(semanticabi.TagKindString, id)
}

func mustMatchModelString(t *testing.T, heap *Heap, value string) semanticabi.Cell {
	t.Helper()
	cell, err := newMatchModelString(heap, value)
	if err != nil {
		t.Fatal(err)
	}
	return cell
}

func mustMatchModelErrorValue(
	heap *Heap,
	typeID uint32,
	message []byte,
	payload ...semanticabi.Cell,
) (semanticabi.Cell, error) {
	id, err := allocate(heap, semanticabi.LayoutError, func(fields []FieldValue) error {
		if err := SetScalar(semanticabi.LayoutError, fields, "type", uint64(typeID)); err != nil {
			return err
		}
		if err := SetCells(semanticabi.LayoutError, fields, "payload", payload...); err != nil {
			return err
		}
		if err := SetBytes(semanticabi.LayoutError, fields, "message", message); err != nil {
			return err
		}
		return SetObjects(semanticabi.LayoutError, fields, "context", 0)
	})
	if err != nil {
		return semanticabi.Cell{}, err
	}
	return heap.Cell(semanticabi.TagKindError, id)
}

func mustMatchModelError(t *testing.T, heap *Heap, typeID uint32, payload ...semanticabi.Cell) semanticabi.Cell {
	t.Helper()
	cell, err := mustMatchModelErrorValue(heap, typeID, []byte("model error"), payload...)
	if err != nil {
		t.Fatal(err)
	}
	return cell
}

func assertMatchModelInteger(t *testing.T, value semanticabi.Cell, want uint64, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	if value.Tag != semanticabi.TagKindInteger || value.Payload != want {
		t.Fatalf("integer = %+v, want %d", value, want)
	}
}

func closeMatchModel(t *testing.T, executor *matchModelExecutor) {
	t.Helper()
	if executor.stats.OrdinaryCrossings != 0 {
		t.Fatalf("ordinary crossings = %d", executor.stats.OrdinaryCrossings)
	}
	var executions uint64
	for _, count := range executor.stats.ExpressionCounts {
		executions += count
	}
	requiredRoots, requiredCells := uint64(1), uint64(len(executor.state))
	if executions != 0 {
		requiredRoots, requiredCells = 2, uint64(len(executor.state)+1)
	}
	if executor.stats.MaxEnumeratedRoot < requiredRoots ||
		executor.stats.MaxRootCells < requiredCells {
		t.Fatalf("enumerated root maxima = roots:%d cells:%d", executor.stats.MaxEnumeratedRoot, executor.stats.MaxRootCells)
	}
	if err := executor.heap.Roots().Close(executor.stateRoot); err != nil {
		t.Fatal(err)
	}
	if _, err := executor.heap.Collect(); err != nil {
		t.Fatal(err)
	}
	if stats := executor.heap.Stats(); stats.LiveObjects != 0 || stats.LiveHosts != 0 {
		t.Fatalf("live state after cleanup = %+v", stats)
	}
	if roots := executor.heap.EnumerateRoots(); len(roots) != 0 {
		t.Fatalf("roots after cleanup = %+v", roots)
	}
}
