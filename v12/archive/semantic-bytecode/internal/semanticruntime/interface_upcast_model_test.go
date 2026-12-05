package semanticruntime

import (
	"bytes"
	"fmt"
	"reflect"
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

// The interface-upcast model is deliberately test-only and production-neutral.
// It proves that conformance, dictionaries, and existential values can be
// frozen without retaining AST nodes or legacy values before the live image is
// extended.
type upcastModelTypeKind uint8

const (
	upcastTypePrimitive upcastModelTypeKind = iota + 1
	upcastTypeNominal
	upcastTypeInterface
	upcastTypeUnion
	upcastTypeGeneric
)

const (
	upcastSiteDynamic uint32 = 1 << iota
)

const (
	upcastMethodReturnsSelf uint32 = 1 << iota
	upcastMethodGeneric
)

const (
	upcastDispatchReboxSelf uint32 = 1 << iota
)

const (
	upcastTypeString uint32 = iota + 1001
	upcastTypeI32
	upcastTypeThing
	upcastTypeOther
	upcastTypeAlpha
	upcastTypeBeta
	upcastTypeAlphaOrBeta
	upcastTypeNamed
	upcastTypeTagged
	upcastTypeNamedTagged
	upcastTypeGreeter
	upcastTypeNamer
	upcastTypeTagger
	upcastTypeCloneView
	upcastTypeTaggedValue
)

const (
	upcastMethodName uint32 = iota + 2001
	upcastMethodTag
	upcastMethodGreet
	upcastMethodDescribe
	upcastMethodTagged
	upcastMethodClone
	upcastMethodLabel
)

const (
	upcastFunctionNamedName uint32 = iota + 3001
	upcastFunctionTaggedDefault
	upcastFunctionGreeterGreet
	upcastFunctionNamerName
	upcastFunctionNamerDescribeDefault
	upcastFunctionTaggerTag
	upcastFunctionTaggerTaggedDefault
	upcastFunctionUnionTag
	upcastFunctionClone
	upcastFunctionCloneLabel
)

const (
	upcastInterfaceNamed uint32 = iota + 4001
	upcastInterfaceTagged
	upcastInterfaceNamedTagged
	upcastInterfaceGreeter
	upcastInterfaceNamer
	upcastInterfaceTagger
	upcastInterfaceCloneView
)

const (
	upcastImplNamedThing uint32 = iota + 5001
	upcastImplTaggedThing
	upcastImplGreeterThing
	upcastImplNamerThing
	upcastImplTaggerThing
	upcastImplUnionTag
	upcastImplCloneThing
)

const (
	upcastSiteComposite uint32 = iota + 6001
	upcastSiteGreeter
	upcastSiteNamer
	upcastSiteTagger
	upcastSiteAlpha
	upcastSiteBeta
	upcastSiteClone
	upcastSiteDynamicGreeter
)

type upcastModelType struct {
	ID          uint32
	Kind        upcastModelTypeKind
	MemberStart uint32
	MemberCount uint32
}

type upcastModelInterface struct {
	ID          uint32
	Type        uint32
	BaseStart   uint32
	BaseCount   uint32
	MethodStart uint32
	MethodCount uint32
}

type upcastModelMethod struct {
	ID              uint32
	Name            uint32
	DefaultFunction uint32
	ReturnType      uint32
	GenericCount    uint32
	Flags           uint32
}

type upcastModelImplementation struct {
	ID            uint32
	Interface     uint32
	TargetType    uint32
	MethodStart   uint32
	MethodCount   uint32
	ArgumentStart uint32
	ArgumentCount uint32
}

type upcastModelImplementationMethod struct {
	Name     uint32
	Function uint32
}

type upcastModelSite struct {
	ID                  uint32
	SourceType          uint32
	Interface           uint32
	ImplementationStart uint32
	ImplementationCount uint32
	ArgumentStart       uint32
	ArgumentCount       uint32
	ValueSlot           uint32
	Flags               uint32
}

type upcastModelDispatch struct {
	ID               uint32
	Site             uint32
	Method           uint32
	ArgumentStart    uint32
	ArgumentCount    uint32
	ExpectedFunction uint32
	ResultType       uint32
	Flags            uint32
}

type upcastModelProgram struct {
	Types                 []upcastModelType
	TypeMembers           []uint32
	Interfaces            []upcastModelInterface
	InterfaceBases        []uint32
	Methods               []upcastModelMethod
	Implementations       []upcastModelImplementation
	ImplementationMethods []upcastModelImplementationMethod
	TypeArguments         []uint32
	SiteImplementations   []uint32
	Sites                 []upcastModelSite
	Dispatches            []upcastModelDispatch
}

type upcastModelPreflight struct {
	StaticSites  uint32
	DynamicSites uint32
	Executable   uint32
}

type upcastModelExecutor struct {
	heap              *Heap
	program           upcastModelProgram
	state             map[uint32]semanticabi.Cell
	stateRoot         uint64
	valueRoots        map[semanticabi.ObjectID]uint64
	evaluations       map[uint32]uint32
	ordinaryCrossings uint64
}

func TestInterfaceUpcastModelUsesExistingSemanticOwnership(t *testing.T) {
	program := upcastFeasibilityProgram()
	encoded, err := encodeUpcastModel(program)
	if err != nil {
		t.Fatal(err)
	}
	again, err := encodeUpcastModel(upcastFeasibilityProgram())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(encoded, again) {
		t.Fatal("interface-upcast model encoding is not deterministic")
	}
	decoded, err := decodeUpcastModel(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(decoded, program) {
		t.Fatalf("decoded model differs:\n got %#v\nwant %#v", decoded, program)
	}
	assertUpcastModelFieldKinds(t)
	preflight, err := preflightUpcastModel(decoded)
	if err != nil {
		t.Fatal(err)
	}
	if preflight != (upcastModelPreflight{StaticSites: 7, DynamicSites: 1}) {
		t.Fatalf("preflight = %+v", preflight)
	}

	static := decoded
	static.Sites = append([]upcastModelSite(nil), decoded.Sites[:7]...)
	preflight, err = preflightUpcastModel(static)
	if err != nil {
		t.Fatal(err)
	}
	if preflight != (upcastModelPreflight{StaticSites: 7, Executable: 1}) {
		t.Fatalf("static preflight = %+v", preflight)
	}

	executor := newUpcastModelExecutor(t, static)
	t.Run("composite_interface_and_default_chain", func(t *testing.T) {
		value := executor.mustUpcast(t, upcastSiteComposite)
		assertUpcastUnderlyingIdentity(t, executor.heap, value, executor.state[1])
		if got := executor.mustDispatch(t, value, upcastSiteComposite, upcastMethodName); got != upcastFunctionNamedName {
			t.Fatalf("name dispatch = %d", got)
		}
		if got := executor.mustDispatch(t, value, upcastSiteComposite, upcastMethodTag); got != upcastFunctionTaggedDefault {
			t.Fatalf("tag dispatch = %d", got)
		}
		// The default tag body calls name through the same existential
		// dictionary and therefore observes the concrete override.
		if got := executor.mustDispatch(t, value, upcastSiteComposite, upcastMethodName); got != upcastFunctionNamedName {
			t.Fatalf("default-chain override = %d", got)
		}
		executor.releaseValue(t, value)
	})
	t.Run("default_method_uses_concrete_override", func(t *testing.T) {
		value := executor.mustUpcast(t, upcastSiteNamer)
		if got := executor.mustDispatch(t, value, upcastSiteNamer, upcastMethodDescribe); got != upcastFunctionNamerDescribeDefault {
			t.Fatalf("describe dispatch = %d", got)
		}
		if got := executor.mustDispatch(t, value, upcastSiteNamer, upcastMethodName); got != upcastFunctionNamerName {
			t.Fatalf("describe nested name dispatch = %d", got)
		}
		executor.releaseValue(t, value)
	})
	t.Run("generic_default_preserves_call_type_arguments", func(t *testing.T) {
		value := executor.mustUpcast(t, upcastSiteTagger)
		dispatch, ok := upcastDispatchBySiteAndName(static, upcastSiteTagger, upcastMethodTagged)
		if !ok || dispatch.ArgumentCount != 1 ||
			static.TypeArguments[dispatch.ArgumentStart] != upcastTypeI32 ||
			dispatch.ResultType != upcastTypeTaggedValue {
			t.Fatalf("generic dispatch = %+v", dispatch)
		}
		if got := executor.mustDispatch(t, value, upcastSiteTagger, upcastMethodTagged); got != upcastFunctionTaggerTaggedDefault {
			t.Fatalf("tagged dispatch = %d", got)
		}
		executor.releaseValue(t, value)
	})
	t.Run("union_target_conformance_is_member_based", func(t *testing.T) {
		for _, site := range []uint32{upcastSiteAlpha, upcastSiteBeta} {
			value := executor.mustUpcast(t, site)
			if got := executor.mustDispatch(t, value, site, upcastMethodTag); got != upcastFunctionUnionTag {
				t.Fatalf("site %d union dispatch = %d", site, got)
			}
			executor.releaseValue(t, value)
		}
	})
	t.Run("exact_self_result_reuses_existential_identity", func(t *testing.T) {
		value := executor.mustUpcast(t, upcastSiteClone)
		result, function, err := executor.dispatch(value, upcastSiteClone, upcastMethodClone)
		if err != nil {
			t.Fatal(err)
		}
		if function != upcastFunctionClone || result != value {
			t.Fatalf("clone result=%+v function=%d, want original %+v", result, function, value)
		}
		assertUpcastUnderlyingIdentity(t, executor.heap, result, executor.state[1])
		executor.releaseValue(t, value)
	})
	t.Run("stored_interface_retains_dictionary_and_cleans_up", func(t *testing.T) {
		value := executor.mustUpcast(t, upcastSiteGreeter)
		holder := mustUpcastStruct(t, executor.heap, upcastTypeOther, value)
		frame := executor.heap.OpenRootFrame(holder)
		executor.releaseValue(t, value)
		roots := executor.heap.EnumerateRoots()
		foundHolder := false
		for _, root := range roots {
			if root.Category == RootFrames && len(root.Cells) == 1 &&
				root.Cells[0] == holder {
				foundHolder = true
			}
		}
		if len(roots) != 2 || !foundHolder {
			t.Fatalf("enumerated roots = %#v", roots)
		}
		collection, err := executor.heap.Collect()
		if err != nil || collection.Reachable == 0 {
			t.Fatalf("rooted holder collection = %+v: %v", collection, err)
		}
		stored := upcastStructField(t, executor.heap, holder, 0)
		if got := executor.mustDispatch(t, stored, upcastSiteGreeter, upcastMethodGreet); got != upcastFunctionGreeterGreet {
			t.Fatalf("stored dispatch = %d", got)
		}
		if err := executor.heap.CloseRootFrame(frame); err != nil {
			t.Fatal(err)
		}
		if err := executor.heap.CloseRootFrame(executor.stateRoot); err != nil {
			t.Fatal(err)
		}
		executor.stateRoot = 0
		collection, err = executor.heap.Collect()
		if err != nil || collection.Reachable != 0 ||
			executor.heap.Stats().LiveObjects != 0 {
			t.Fatalf("cleanup collection = %+v heap=%+v: %v", collection, executor.heap.Stats(), err)
		}
	})
	if executor.ordinaryCrossings != 0 {
		t.Fatalf("ordinary crossings = %d", executor.ordinaryCrossings)
	}
	for site, count := range executor.evaluations {
		if count != 1 {
			t.Fatalf("site %d evaluated %d times", site, count)
		}
	}

	t.Run("dynamic_site_rejects_before_value_evaluation_or_allocation", func(t *testing.T) {
		fresh := newUpcastModelExecutor(t, decoded)
		before := fresh.heap.Stats()
		if _, err := fresh.upcast(upcastSiteDynamicGreeter); err == nil {
			t.Fatal("dynamic upcast executed")
		}
		if fresh.evaluations[upcastSiteDynamicGreeter] != 0 ||
			fresh.heap.Stats() != before {
			t.Fatalf("dynamic rejection mutated state: evaluations=%v before=%+v after=%+v", fresh.evaluations, before, fresh.heap.Stats())
		}
	})
}

func upcastFeasibilityProgram() upcastModelProgram {
	return upcastModelProgram{
		Types: []upcastModelType{
			{ID: upcastTypeString, Kind: upcastTypePrimitive},
			{ID: upcastTypeI32, Kind: upcastTypePrimitive},
			{ID: upcastTypeThing, Kind: upcastTypeNominal},
			{ID: upcastTypeOther, Kind: upcastTypeNominal},
			{ID: upcastTypeAlpha, Kind: upcastTypeNominal},
			{ID: upcastTypeBeta, Kind: upcastTypeNominal},
			{ID: upcastTypeAlphaOrBeta, Kind: upcastTypeUnion, MemberCount: 2},
			{ID: upcastTypeNamed, Kind: upcastTypeInterface},
			{ID: upcastTypeTagged, Kind: upcastTypeInterface},
			{ID: upcastTypeNamedTagged, Kind: upcastTypeInterface},
			{ID: upcastTypeGreeter, Kind: upcastTypeInterface},
			{ID: upcastTypeNamer, Kind: upcastTypeInterface},
			{ID: upcastTypeTagger, Kind: upcastTypeInterface},
			{ID: upcastTypeCloneView, Kind: upcastTypeInterface},
			{ID: upcastTypeTaggedValue, Kind: upcastTypeGeneric, MemberStart: 2, MemberCount: 1},
		},
		TypeMembers: []uint32{upcastTypeAlpha, upcastTypeBeta, upcastTypeI32},
		Interfaces: []upcastModelInterface{
			{ID: upcastInterfaceNamed, Type: upcastTypeNamed, MethodCount: 1},
			{ID: upcastInterfaceTagged, Type: upcastTypeTagged, MethodStart: 1, MethodCount: 1},
			{ID: upcastInterfaceNamedTagged, Type: upcastTypeNamedTagged, BaseCount: 2, MethodStart: 2},
			{ID: upcastInterfaceGreeter, Type: upcastTypeGreeter, BaseStart: 2, MethodStart: 2, MethodCount: 1},
			{ID: upcastInterfaceNamer, Type: upcastTypeNamer, BaseStart: 2, MethodStart: 3, MethodCount: 2},
			{ID: upcastInterfaceTagger, Type: upcastTypeTagger, BaseStart: 2, MethodStart: 5, MethodCount: 2},
			{ID: upcastInterfaceCloneView, Type: upcastTypeCloneView, BaseStart: 2, MethodStart: 7, MethodCount: 2},
		},
		InterfaceBases: []uint32{upcastInterfaceNamed, upcastInterfaceTagged},
		Methods: []upcastModelMethod{
			{ID: 1, Name: upcastMethodName, ReturnType: upcastTypeString},
			{ID: 2, Name: upcastMethodTag, DefaultFunction: upcastFunctionTaggedDefault, ReturnType: upcastTypeString},
			{ID: 3, Name: upcastMethodGreet, ReturnType: upcastTypeString},
			{ID: 4, Name: upcastMethodName, ReturnType: upcastTypeString},
			{ID: 5, Name: upcastMethodDescribe, DefaultFunction: upcastFunctionNamerDescribeDefault, ReturnType: upcastTypeString},
			{ID: 6, Name: upcastMethodTag, ReturnType: upcastTypeString},
			{ID: 7, Name: upcastMethodTagged, DefaultFunction: upcastFunctionTaggerTaggedDefault, ReturnType: upcastTypeTaggedValue, GenericCount: 1, Flags: upcastMethodGeneric},
			{ID: 8, Name: upcastMethodClone, ReturnType: upcastTypeCloneView, Flags: upcastMethodReturnsSelf},
			{ID: 9, Name: upcastMethodLabel, ReturnType: upcastTypeString},
		},
		Implementations: []upcastModelImplementation{
			{ID: upcastImplNamedThing, Interface: upcastInterfaceNamed, TargetType: upcastTypeThing, MethodCount: 1},
			{ID: upcastImplTaggedThing, Interface: upcastInterfaceTagged, TargetType: upcastTypeThing, MethodStart: 1},
			{ID: upcastImplGreeterThing, Interface: upcastInterfaceGreeter, TargetType: upcastTypeThing, MethodStart: 1, MethodCount: 1},
			{ID: upcastImplNamerThing, Interface: upcastInterfaceNamer, TargetType: upcastTypeThing, MethodStart: 2, MethodCount: 1},
			{ID: upcastImplTaggerThing, Interface: upcastInterfaceTagger, TargetType: upcastTypeThing, MethodStart: 3, MethodCount: 1},
			{ID: upcastImplUnionTag, Interface: upcastInterfaceTagged, TargetType: upcastTypeAlphaOrBeta, MethodStart: 4, MethodCount: 1},
			{ID: upcastImplCloneThing, Interface: upcastInterfaceCloneView, TargetType: upcastTypeThing, MethodStart: 5, MethodCount: 2},
		},
		ImplementationMethods: []upcastModelImplementationMethod{
			{Name: upcastMethodName, Function: upcastFunctionNamedName},
			{Name: upcastMethodGreet, Function: upcastFunctionGreeterGreet},
			{Name: upcastMethodName, Function: upcastFunctionNamerName},
			{Name: upcastMethodTag, Function: upcastFunctionTaggerTag},
			{Name: upcastMethodTag, Function: upcastFunctionUnionTag},
			{Name: upcastMethodClone, Function: upcastFunctionClone},
			{Name: upcastMethodLabel, Function: upcastFunctionCloneLabel},
		},
		TypeArguments: []uint32{upcastTypeI32},
		SiteImplementations: []uint32{
			upcastImplNamedThing, upcastImplTaggedThing,
			upcastImplGreeterThing, upcastImplNamerThing,
			upcastImplTaggerThing, upcastImplUnionTag,
			upcastImplUnionTag, upcastImplCloneThing,
		},
		Sites: []upcastModelSite{
			{ID: upcastSiteComposite, SourceType: upcastTypeThing, Interface: upcastInterfaceNamedTagged, ImplementationCount: 2, ValueSlot: 1},
			{ID: upcastSiteGreeter, SourceType: upcastTypeThing, Interface: upcastInterfaceGreeter, ImplementationStart: 2, ImplementationCount: 1, ValueSlot: 1},
			{ID: upcastSiteNamer, SourceType: upcastTypeThing, Interface: upcastInterfaceNamer, ImplementationStart: 3, ImplementationCount: 1, ValueSlot: 1},
			{ID: upcastSiteTagger, SourceType: upcastTypeThing, Interface: upcastInterfaceTagger, ImplementationStart: 4, ImplementationCount: 1, ValueSlot: 1},
			{ID: upcastSiteAlpha, SourceType: upcastTypeAlpha, Interface: upcastInterfaceTagged, ImplementationStart: 5, ImplementationCount: 1, ValueSlot: 3},
			{ID: upcastSiteBeta, SourceType: upcastTypeBeta, Interface: upcastInterfaceTagged, ImplementationStart: 6, ImplementationCount: 1, ValueSlot: 4},
			{ID: upcastSiteClone, SourceType: upcastTypeThing, Interface: upcastInterfaceCloneView, ImplementationStart: 7, ImplementationCount: 1, ValueSlot: 1},
			{ID: upcastSiteDynamicGreeter, SourceType: upcastTypeOther, Interface: upcastInterfaceGreeter, ImplementationStart: 8, ValueSlot: 2, Flags: upcastSiteDynamic},
		},
		Dispatches: []upcastModelDispatch{
			{ID: 1, Site: upcastSiteComposite, Method: upcastMethodName, ExpectedFunction: upcastFunctionNamedName, ResultType: upcastTypeString},
			{ID: 2, Site: upcastSiteComposite, Method: upcastMethodTag, ExpectedFunction: upcastFunctionTaggedDefault, ResultType: upcastTypeString},
			{ID: 3, Site: upcastSiteGreeter, Method: upcastMethodGreet, ExpectedFunction: upcastFunctionGreeterGreet, ResultType: upcastTypeString},
			{ID: 4, Site: upcastSiteNamer, Method: upcastMethodName, ExpectedFunction: upcastFunctionNamerName, ResultType: upcastTypeString},
			{ID: 5, Site: upcastSiteNamer, Method: upcastMethodDescribe, ExpectedFunction: upcastFunctionNamerDescribeDefault, ResultType: upcastTypeString},
			{ID: 6, Site: upcastSiteTagger, Method: upcastMethodTag, ExpectedFunction: upcastFunctionTaggerTag, ResultType: upcastTypeString},
			{ID: 7, Site: upcastSiteTagger, Method: upcastMethodTagged, ArgumentCount: 1, ExpectedFunction: upcastFunctionTaggerTaggedDefault, ResultType: upcastTypeTaggedValue},
			{ID: 8, Site: upcastSiteAlpha, Method: upcastMethodTag, ExpectedFunction: upcastFunctionUnionTag, ResultType: upcastTypeString},
			{ID: 9, Site: upcastSiteBeta, Method: upcastMethodTag, ExpectedFunction: upcastFunctionUnionTag, ResultType: upcastTypeString},
			{ID: 10, Site: upcastSiteClone, Method: upcastMethodClone, ExpectedFunction: upcastFunctionClone, ResultType: upcastTypeCloneView, Flags: upcastDispatchReboxSelf},
			{ID: 11, Site: upcastSiteClone, Method: upcastMethodLabel, ExpectedFunction: upcastFunctionCloneLabel, ResultType: upcastTypeString},
		},
	}
}

func newUpcastModelExecutor(t *testing.T, program upcastModelProgram) *upcastModelExecutor {
	t.Helper()
	heap := NewHeap()
	executor := &upcastModelExecutor{
		heap: heap, program: program,
		state: map[uint32]semanticabi.Cell{
			1: mustUpcastStruct(t, heap, upcastTypeThing, upcastModelInteger(7)),
			2: mustUpcastStruct(t, heap, upcastTypeOther, upcastModelInteger(8)),
			3: mustUpcastStruct(t, heap, upcastTypeAlpha),
			4: mustUpcastStruct(t, heap, upcastTypeBeta),
		},
		valueRoots:  make(map[semanticabi.ObjectID]uint64),
		evaluations: make(map[uint32]uint32),
	}
	executor.stateRoot = heap.OpenRootFrame(
		executor.state[1],
		executor.state[2],
		executor.state[3],
		executor.state[4],
	)
	return executor
}

func (executor *upcastModelExecutor) upcast(siteID uint32) (semanticabi.Cell, error) {
	site, ok := upcastSiteByID(executor.program, siteID)
	if !ok {
		return semanticabi.Cell{}, fmt.Errorf("upcast model: unknown site %d", siteID)
	}
	if site.Flags&upcastSiteDynamic != 0 {
		return semanticabi.Cell{}, fmt.Errorf("upcast model: dynamic site %d requires legacy selection", siteID)
	}
	executor.evaluations[site.ID]++
	underlying := executor.state[site.ValueSlot]
	methods, err := resolveUpcastMethods(executor.program, site)
	if err != nil {
		return semanticabi.Cell{}, err
	}
	definition, err := allocate(executor.heap, semanticabi.LayoutInterfaceDefinition, func(fields []FieldValue) error {
		if err := SetScalar(semanticabi.LayoutInterfaceDefinition, fields, "definition", uint64(site.Interface)); err != nil {
			return err
		}
		return SetBytes(semanticabi.LayoutInterfaceDefinition, fields, "qualified_name", []byte(fmt.Sprintf("interface:%d", site.Interface)))
	})
	if err != nil {
		return semanticabi.Cell{}, err
	}
	methodCells := make([]semanticabi.Cell, 0, len(methods))
	for _, function := range methods {
		method, err := allocate(executor.heap, semanticabi.LayoutFunction, func(fields []FieldValue) error {
			return SetScalar(semanticabi.LayoutFunction, fields, "declaration", uint64(function))
		})
		if err != nil {
			return semanticabi.Cell{}, err
		}
		cell, err := executor.heap.Cell(semanticabi.TagKindFunction, method)
		if err != nil {
			return semanticabi.Cell{}, err
		}
		methodCells = append(methodCells, cell)
	}
	value, err := allocate(executor.heap, semanticabi.LayoutInterfaceValue, func(fields []FieldValue) error {
		if err := SetObjects(semanticabi.LayoutInterfaceValue, fields, "interface", definition); err != nil {
			return err
		}
		if err := SetCells(semanticabi.LayoutInterfaceValue, fields, "underlying", underlying); err != nil {
			return err
		}
		if err := SetCells(semanticabi.LayoutInterfaceValue, fields, "methods", methodCells...); err != nil {
			return err
		}
		return SetScalar(semanticabi.LayoutInterfaceValue, fields, "type_arguments", uint64(site.ArgumentCount))
	})
	if err != nil {
		return semanticabi.Cell{}, err
	}
	return executor.heap.Cell(semanticabi.TagKindInterfaceValue, value)
}

func (executor *upcastModelExecutor) mustUpcast(t *testing.T, site uint32) semanticabi.Cell {
	t.Helper()
	value, err := executor.upcast(site)
	if err != nil {
		t.Fatal(err)
	}
	frame := executor.heap.OpenRootFrame(value)
	executor.valueRoots[semanticabi.ObjectID(value.Payload)] = frame
	return value
}

func (executor *upcastModelExecutor) releaseValue(t *testing.T, rooted semanticabi.Cell) {
	t.Helper()
	id := semanticabi.ObjectID(rooted.Payload)
	frame, ok := executor.valueRoots[id]
	if !ok {
		t.Fatalf("interface value %d has no model root", id)
	}
	if err := executor.heap.CloseRootFrame(frame); err != nil {
		t.Fatal(err)
	}
	delete(executor.valueRoots, id)
	collection, err := executor.heap.Collect()
	if err != nil {
		t.Fatal(err)
	}
	if collection.Reachable < 8 || executor.heap.Stats().LiveHosts != 0 {
		t.Fatalf("release retained unexpected graph: collection=%+v heap=%+v", collection, executor.heap.Stats())
	}
}

func (executor *upcastModelExecutor) dispatch(value semanticabi.Cell, siteID, methodName uint32) (semanticabi.Cell, uint32, error) {
	dispatch, ok := upcastDispatchBySiteAndName(executor.program, siteID, methodName)
	if !ok {
		return semanticabi.Cell{}, 0, fmt.Errorf("upcast model: missing dispatch %d/%d", siteID, methodName)
	}
	site, _ := upcastSiteByID(executor.program, siteID)
	methodNames, err := interfaceMethodNames(executor.program, site.Interface)
	if err != nil {
		return semanticabi.Cell{}, 0, err
	}
	ordinal := -1
	for index, name := range methodNames {
		if name == methodName {
			ordinal = index
			break
		}
	}
	if ordinal < 0 {
		return semanticabi.Cell{}, 0, fmt.Errorf("upcast model: interface has no method %d", methodName)
	}
	object, err := executor.heap.Resolve(semanticabi.ObjectID(value.Payload))
	if err != nil {
		return semanticabi.Cell{}, 0, err
	}
	methodObject, err := executor.heap.Resolve(semanticabi.ObjectID(object.Fields[2].Cells[ordinal].Payload))
	if err != nil {
		return semanticabi.Cell{}, 0, err
	}
	function := uint32(methodObject.Fields[0].Scalar)
	if function != dispatch.ExpectedFunction {
		return semanticabi.Cell{}, 0, fmt.Errorf("upcast model: dispatch %d selected %d, want %d", dispatch.ID, function, dispatch.ExpectedFunction)
	}
	if dispatch.Flags&upcastDispatchReboxSelf != 0 {
		return value, function, nil
	}
	return semanticabi.Cell{}, function, nil
}

func (executor *upcastModelExecutor) mustDispatch(t *testing.T, value semanticabi.Cell, site, method uint32) uint32 {
	t.Helper()
	_, function, err := executor.dispatch(value, site, method)
	if err != nil {
		t.Fatal(err)
	}
	return function
}

func mustUpcastStruct(t *testing.T, heap *Heap, typeID uint32, fields ...semanticabi.Cell) semanticabi.Cell {
	t.Helper()
	definition, err := allocate(heap, semanticabi.LayoutStructDefinition, func(values []FieldValue) error {
		return SetScalar(semanticabi.LayoutStructDefinition, values, "definition", uint64(typeID))
	})
	if err != nil {
		t.Fatal(err)
	}
	instance, err := allocate(heap, semanticabi.LayoutStructInstance, func(values []FieldValue) error {
		if err := SetObjects(semanticabi.LayoutStructInstance, values, "definition", definition); err != nil {
			return err
		}
		return SetCells(semanticabi.LayoutStructInstance, values, "fields", fields...)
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

func upcastStructField(t *testing.T, heap *Heap, value semanticabi.Cell, index int) semanticabi.Cell {
	t.Helper()
	object, err := heap.Resolve(semanticabi.ObjectID(value.Payload))
	if err != nil {
		t.Fatal(err)
	}
	return object.Fields[1].Cells[index]
}

func assertUpcastUnderlyingIdentity(t *testing.T, heap *Heap, value, want semanticabi.Cell) {
	t.Helper()
	object, err := heap.Resolve(semanticabi.ObjectID(value.Payload))
	if err != nil {
		t.Fatal(err)
	}
	if len(object.Fields[1].Cells) != 1 || object.Fields[1].Cells[0] != want {
		t.Fatalf("underlying = %+v, want identity %+v", object.Fields[1].Cells, want)
	}
}

func upcastModelInteger(value int64) semanticabi.Cell {
	cell, err := semanticabi.ImmediateCell(semanticabi.TagKindInteger, 3, uint64(value))
	if err != nil {
		panic(err)
	}
	return cell
}
