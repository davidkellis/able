package semanticruntime

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"path/filepath"
	goruntime "runtime"
	"sort"
	"testing"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/internal/semanticabi/programlower"
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
	"able/interpreter-go/pkg/typechecker"
)

type stringBridgeFrozenCandidate struct {
	call     uint32
	function uint32
}

type stringBridgeAdmissionRow struct {
	Application       string `json:"application"`
	Family            string `json:"family"`
	ArrayAssociations int    `json:"array_associations"`
	Prepared          bool   `json:"prepared"`
	Error             string `json:"error,omitempty"`
}

type stringBridgeApplication struct {
	application string
	family      string
}

type stringBridgeLiveBlockerRow struct {
	Application string `json:"application"`
	Family      string `json:"family"`
	Prepared    bool   `json:"prepared"`
	NextOwner   string `json:"next_owner,omitempty"`
}

func TestStringToBuiltinFrozenArrayU8CallInventory(t *testing.T) {
	program, loaded, checked := loadStringBridgeAdmissionProgramWithCheck(
		t, "concurrent_policy_callbacks", 13_900,
	)
	executor := staticAssociationInventoryExecutor(program)
	executor.indexNominalProgram()
	flowSites := 0
	for caller, function := range program.Functions {
		if executor.symbol(function.QualifiedName) != "String.split" || len(function.Code) == 0 {
			continue
		}
		image, err := semanticabi.Decode(function.Code)
		if err != nil {
			t.Fatal(err)
		}
		for _, instruction := range image.Instructions {
			if instruction.Opcode != semanticabi.OpInvoke || len(instruction.Operands) < 4 ||
				int(instruction.Operands[1]) >= len(image.CallTargets) {
				continue
			}
			target := image.CallTargets[instruction.Operands[1]]
			if staticAssociationImageSymbol(image, target.Name) != "__able_String_to_builtin" {
				continue
			}
			flowSites++
			argumentRegister := instruction.Operands[3]
			argumentType := ""
			if int(argumentRegister) < len(image.RegisterTypes) {
				argumentType = staticAssociationImageType(image, image.RegisterTypes[argumentRegister])
			}
			file, line := staticAssociationImageSource(image, instruction.Source)
			t.Logf("caller=%d source=%s:%d kind=%d name=%q arity=%d return=%q argument_register=%d argument_type=%q",
				caller, file, line, target.Kind,
				staticAssociationImageSymbol(image, target.Name), target.Arity,
				staticAssociationImageType(image, target.ReturnType),
				argumentRegister, argumentType)
			if target.Kind != semanticabi.CallTargetBuiltin || target.Arity != 1 ||
				staticAssociationImageType(image, target.ReturnType) != "dynamic" ||
				(argumentType != "dynamic" && argumentType != "Array<u8>") {
				t.Fatalf("unexpected erased bridge target=%+v argument_type=%q", target, argumentType)
			}
			matches := 0
			for _, call := range program.Calls {
				if call.Caller == uint32(caller) &&
					executor.exactCallSourceMatches(image, instruction.Source, call.Source) &&
					executor.symbol(call.Name) == "__able_String_to_builtin" &&
					call.Kind == semanticabi.CallTargetBuiltin &&
					call.Arity == 1 && call.Flags == 0 &&
					call.TargetFunction == semanticabi.NoIndex {
					matches++
				}
			}
			if matches != 1 {
				t.Fatalf("exact whole-program bridge records=%d, want 1", matches)
			}
		}
	}
	if flowSites != 3 {
		t.Fatalf("String.split flow bridge sites=%d, want 3", flowSites)
	}
	checkedSites := 0
	for _, module := range loaded.Modules {
		if module.Package != "able.text.string" {
			continue
		}
		ast.Walk(module.AST, func(node ast.Node) bool {
			call, ok := node.(*ast.FunctionCall)
			if !ok || call == nil || len(call.Arguments) != 1 {
				return true
			}
			callee, ok := call.Callee.(*ast.Identifier)
			if !ok || callee.Name != "__able_String_to_builtin" {
				return true
			}
			line := call.Span().Start.Line
			if line != 254 && line != 285 && line != 295 {
				return true
			}
			checkedSites++
			inferred := checkedStringBridgeArgumentType(module, checked, call)
			array, ok := inferred.(typechecker.ArrayType)
			if !ok {
				t.Fatalf("line %d argument inference=%#v, want Array<u8>", line, inferred)
			}
			element, ok := array.Element.(typechecker.IntegerType)
			if !ok || element.Suffix != "u8" {
				t.Fatalf("line %d element inference=%#v, want u8", line, array.Element)
			}
			t.Logf("checked source=%s:%d argument=Array<u8> builtin_result=String", module.NodeOrigins[call], line)
			return true
		})
	}
	if checkedSites != 3 {
		t.Fatalf("String.split checked bridge sites=%d, want 3", checkedSites)
	}
}

func checkedStringBridgeArgumentType(
	module *driver.Module,
	checked typechecker.CheckResult,
	call *ast.FunctionCall,
) typechecker.Type {
	if inferred := checked.Inferred[module.Package][call.Arguments[0]]; inferred != nil {
		return inferred
	}
	identifier, ok := call.Arguments[0].(*ast.Identifier)
	if !ok {
		return nil
	}
	callLine := call.Span().Start.Line
	bestLine := -1
	var result typechecker.Type
	ast.Walk(module.AST, func(node ast.Node) bool {
		assignment, ok := node.(*ast.AssignmentExpression)
		if !ok || assignment == nil || assignment.Right == nil {
			return true
		}
		left, ok := assignment.Left.(*ast.Identifier)
		if !ok || left.Name != identifier.Name {
			return true
		}
		line := assignment.Span().Start.Line
		if line >= callLine || line <= bestLine {
			return true
		}
		inferred := checked.Inferred[module.Package][assignment.Right]
		if inferred == nil {
			rhs, ok := assignment.Right.(*ast.FunctionCall)
			if !ok {
				return true
			}
			if !explicitStringBridgeArrayU8Call(module, rhs) {
				return true
			}
			inferred = typechecker.ArrayType{
				Element: typechecker.IntegerType{Suffix: "u8"},
			}
		}
		bestLine = line
		result = inferred
		return true
	})
	return result
}

func explicitStringBridgeArrayU8Call(
	module *driver.Module,
	call *ast.FunctionCall,
) bool {
	callee, ok := call.Callee.(*ast.Identifier)
	if !ok || callee.Name != "slice_bytes" {
		return false
	}
	found := 0
	ast.Walk(module.AST, func(node ast.Node) bool {
		definition, ok := node.(*ast.FunctionDefinition)
		if ok && explicitStringBridgeArrayU8(definition) {
			found++
		}
		return true
	})
	return found == 1
}

func explicitStringBridgeArrayU8(definition *ast.FunctionDefinition) bool {
	if definition == nil || definition.ID == nil ||
		definition.ID.Name != "slice_bytes" {
		return false
	}
	generic, ok := definition.ReturnType.(*ast.GenericTypeExpression)
	if !ok || len(generic.Arguments) != 1 {
		return false
	}
	base, ok := generic.Base.(*ast.SimpleTypeExpression)
	if !ok || base.Name == nil || base.Name.Name != "Array" {
		return false
	}
	element, ok := generic.Arguments[0].(*ast.SimpleTypeExpression)
	return ok && element.Name != nil && element.Name.Name == "u8"
}

func TestStringToBuiltinSevenApplicationAdmission(t *testing.T) {
	applications := stringBridgeApplications()
	rows := make([]stringBridgeAdmissionRow, 0, len(applications))
	for index, application := range applications {
		program := loadStringBridgeAdmissionProgram(
			t, application.application, uint64(13_910+index),
		)
		associated := len(inventoryStringBridgeFrozenArrayAssociations(t, program))
		supported := stringBridgeHostSupport()
		instance, err := NewInstanceForProgram(program, supported)
		if err == nil {
			_, err = NewExecutor(instance, HostServices{})
		}
		row := stringBridgeAdmissionRow{
			Application:       application.application,
			Family:            application.family,
			ArrayAssociations: associated,
			Prepared:          err == nil,
		}
		if err != nil {
			row.Error = err.Error()
		}
		rows = append(rows, row)
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Application < rows[j].Application })
	encoded, err := json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(encoded)
	prepared := 0
	for _, row := range rows {
		if row.Prepared {
			prepared++
		}
		if !row.Prepared || row.ArrayAssociations != 7 {
			t.Fatalf("admission row=%+v, want prepared with 7 associations", row)
		}
		t.Logf("admission=%+v", row)
	}
	encodedDigest := hex.EncodeToString(digest[:])
	t.Logf("prepared=%d bytes=%d sha256=%s", prepared, len(encoded), encodedDigest)
	if prepared < 6 {
		t.Fatalf("prepared=%d, need at least 6", prepared)
	}
	if len(encoded) != 822 || encodedDigest != "82d3636ccb5ebd8186bdfe51cfdf34a504f0de0c85e50ffab99d223091118656" {
		t.Fatalf("admission inventory bytes=%d sha256=%s", len(encoded), encodedDigest)
	}
}

func TestStringBridgesLiveSevenApplicationFrontier(t *testing.T) {
	applications := stringBridgeApplications()
	rows := make([]stringBridgeLiveBlockerRow, 0, len(applications))
	for index, application := range applications {
		program := loadStringBridgeAdmissionProgram(
			t, application.application, uint64(13_930+index),
		)
		instance, err := NewInstanceForProgram(program, stringBridgeHostSupport())
		if err == nil {
			_, err = NewExecutor(instance, HostServices{})
		}
		prepared := err == nil
		if !prepared {
			t.Fatalf("%s live executor preparation failed: %v",
				application.application, err)
		}
		rows = append(rows, stringBridgeLiveBlockerRow{
			Application: application.application,
			Family:      application.family,
			Prepared:    prepared,
		})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Application < rows[j].Application })
	encoded, err := json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(encoded)
	prepared := 0
	for _, row := range rows {
		if row.Prepared {
			prepared++
		}
		t.Logf("live_frontier=%+v", row)
	}
	t.Logf("prepared=%d blocked=%d bytes=%d sha256=%s",
		prepared, len(rows)-prepared, len(encoded), hex.EncodeToString(digest[:]))
	if len(encoded) != 661 || hex.EncodeToString(digest[:]) !=
		"7483f7132bef3f79f85bc040f4625e96f43afff32600dd36a0b0df30dbd99a45" {
		t.Fatalf("live frontier bytes=%d sha256=%s",
			len(encoded), hex.EncodeToString(digest[:]))
	}
}

func stringBridgeApplications() []stringBridgeApplication {
	return []stringBridgeApplication{
		{"channel_rollup", "channel-text-rollup"},
		{"concurrent_document_pipeline", "document-record-pipeline"},
		{"concurrent_policy_callbacks", "callable-policy-pipeline"},
		{"concurrent_signal_dispatch", "signal-union-dispatch"},
		{"concurrent_stencil_reduction", "numeric-stencil-reduction"},
		{"concurrent_transform_chain", "callable-transform-chain"},
		{"sensor_calibration", "floating-record-calibration"},
	}
}

func stringBridgeHostSupport() []semanticabi.ProgramFeatureSupport {
	return FeatureSupport()
}

func modelStringBridgeFrozenArrayAssociation(
	executor *Executor,
	image *semanticabi.Image,
	target semanticabi.CallTarget,
	source, callIndex uint32,
	call semanticabi.ProgramCall,
) (stringBridgeFrozenCandidate, bool) {
	if image == nil || target.Kind != semanticabi.CallTargetImported || target.Flags != 0 ||
		target.PackageName == semanticabi.NoIndex || target.OwnerType == semanticabi.NoIndex ||
		call.Kind != semanticabi.CallTargetBuiltin || call.Flags != 0 ||
		call.TargetFunction != semanticabi.NoIndex || call.Capability != semanticabi.NoIndex ||
		call.InterfaceDefinition != semanticabi.NoIndex ||
		call.InterfaceSourceType != semanticabi.NoIndex ||
		call.InterfaceUpcast != semanticabi.NoIndex || call.InterfaceUpcastCount != 0 ||
		call.Constraint != semanticabi.NoIndex ||
		!executor.exactCallSourceMatches(image, source, call.Source) ||
		executor.symbol(call.Name) != staticAssociationImageSymbol(image, target.Name) ||
		call.Arity != target.Arity ||
		executor.symbol(call.PackageName) != staticAssociationImageSymbol(image, target.PackageName) {
		return stringBridgeFrozenCandidate{}, false
	}
	packageName := staticAssociationImageSymbol(image, target.PackageName)
	name := staticAssociationImageSymbol(image, target.Name)
	if packageName != "able.kernel" ||
		!staticArrayConstructorSignature(name, target.Arity) {
		return stringBridgeFrozenCandidate{}, false
	}
	imageOwner := staticAssociationImageType(image, target.OwnerType)
	if !executor.staticArrayCarrierType(imageOwner) || call.OwnerType == semanticabi.NoIndex ||
		int(call.OwnerType) >= len(executor.program.Types) ||
		!executor.staticArrayCarrierType(stringBridgeProgramType(executor, call.OwnerType)) ||
		executor.normalizeProgramOwner(imageOwner) !=
			executor.normalizeProgramOwner(stringBridgeProgramType(executor, call.OwnerType)) {
		return stringBridgeFrozenCandidate{}, false
	}
	functionIndex, ok := executor.staticNominalMember(imageOwner, name)
	if !ok || int(functionIndex) >= len(executor.program.Functions) {
		return stringBridgeFrozenCandidate{}, false
	}
	function := executor.program.Functions[functionIndex]
	if executor.symbol(function.Package) != packageName ||
		executor.symbol(function.Name) != name || function.ParameterCount != target.Arity ||
		int(function.ReturnType) >= len(executor.program.Types) ||
		!executor.staticArrayCarrierType(stringBridgeProgramType(executor, function.ReturnType)) {
		return stringBridgeFrozenCandidate{}, false
	}
	return stringBridgeFrozenCandidate{call: callIndex, function: functionIndex}, true
}

func inventoryStringBridgeFrozenArrayAssociations(
	t *testing.T,
	program *semanticabi.ProgramImage,
) map[uint32]uint32 {
	t.Helper()
	executor := staticAssociationInventoryExecutor(program)
	executor.indexNominalProgram()
	candidates := make(map[uint32]uint32)
	for caller, function := range program.Functions {
		if len(function.Code) != 0 {
			collectStringBridgeFrozenArrayCandidates(
				t, executor, uint32(caller), function.Code, candidates,
			)
		}
	}
	return candidates
}

func collectStringBridgeFrozenArrayCandidates(
	t *testing.T,
	executor *Executor,
	caller uint32,
	encoded []byte,
	candidates map[uint32]uint32,
) {
	t.Helper()
	image, err := semanticabi.Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	for _, instruction := range image.Instructions {
		if instruction.Opcode != semanticabi.OpInvoke || len(instruction.Operands) < 3 ||
			int(instruction.Operands[1]) >= len(image.CallTargets) {
			continue
		}
		target := image.CallTargets[instruction.Operands[1]]
		for callIndex, call := range executor.program.Calls {
			if call.Caller != caller || call.CallerInitializer != semanticabi.NoIndex {
				continue
			}
			candidate, ok := modelStringBridgeFrozenArrayAssociation(
				executor, image, target, instruction.Source, uint32(callIndex), call,
			)
			productionFunction, productionOK := executor.frozenStaticArrayAssociation(
				image, target, call, instruction.Source,
				staticAssociationImageSymbol(image, target.Name),
			)
			if ok != productionOK || ok && candidate.function != productionFunction {
				t.Fatalf(
					"frozen Array model/production mismatch call=%d model=%+v,%v production=%d,%v",
					callIndex, candidate, ok, productionFunction, productionOK,
				)
			}
			if !productionOK {
				continue
			}
			if prior, exists := candidates[candidate.call]; exists && prior != candidate.function {
				t.Fatalf("ambiguous Array association call=%d functions=%d,%d",
					candidate.call, prior, candidate.function)
			}
			candidates[candidate.call] = candidate.function
		}
	}
	for _, closure := range image.Closures {
		collectStringBridgeFrozenArrayCandidates(t, executor, caller, closure, candidates)
	}
	for _, callable := range image.Callables {
		collectStringBridgeFrozenArrayCandidates(t, executor, caller, callable.Code, candidates)
	}
}

func stringBridgeProgramType(executor *Executor, index uint32) string {
	if index == semanticabi.NoIndex || int(index) >= len(executor.program.Types) {
		return ""
	}
	return executor.symbol(executor.program.Types[index].Name)
}

func loadStringBridgeAdmissionProgram(
	t *testing.T,
	name string,
	id uint64,
) *semanticabi.ProgramImage {
	program, _, _ := loadStringBridgeAdmissionProgramWithCheck(t, name, id)
	return program
}

func loadStringBridgeAdmissionProgramWithCheck(
	t *testing.T,
	name string,
	id uint64,
) (*semanticabi.ProgramImage, *driver.Program, typechecker.CheckResult) {
	t.Helper()
	_, sourceFile, _, ok := goruntime.Caller(0)
	if !ok {
		t.Fatal("locate semanticruntime test")
	}
	goRoot := filepath.Clean(filepath.Join(filepath.Dir(sourceFile), "..", ".."))
	projectRoot := filepath.Clean(filepath.Join(goRoot, "..", "..", ".."))
	loader, err := driver.NewLoader([]driver.SearchPath{
		{Path: filepath.Join(projectRoot, "v12", "kernel", "src"), Kind: driver.RootStdlib, StdlibSource: driver.StdlibSourceWorkspace},
		{Path: filepath.Join(projectRoot, "..", "able-stdlib", "src"), Kind: driver.RootStdlib, StdlibSource: driver.StdlibSourceWorkspace},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer loader.Close()
	entry := filepath.Join(projectRoot, "v12", "examples", "benchmarks", name, name+".able")
	loaded, err := loader.Load(entry)
	if err != nil {
		t.Fatal(err)
	}
	program, coverage, checked, err := programlower.LowerProgramWithCheck(loaded, projectRoot, id, programlower.Options{
		HostFunctions: map[string]string{"able.math.hypot": "f64"},
		HostEffects: map[string]programlower.HostEffectSpec{
			"fs_read_lines_prefix_text_fast": {ReturnType: "IOError|String", EffectKind: semanticabi.ProgramEffectFile},
			"fs_split_lines_fast":            {ReturnType: "Array<String>", EffectKind: semanticabi.ProgramEffectFile},
		},
	})
	if err != nil {
		t.Fatalf("LowerProgram: %v; coverage=%#v", err, coverage)
	}
	return program, loaded, checked
}
