package programlower

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/big"
	"path/filepath"
	"sort"
	"testing"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
	"able/interpreter-go/pkg/typechecker"
)

const primitiveMoveModelVersion uint32 = 1

type primitiveMoveTypeKind uint8

const (
	primitiveMoveInteger primitiveMoveTypeKind = iota + 1
	primitiveMoveFloat
	primitiveMoveNominal
	primitiveMoveAlias
)

type primitiveMoveType struct {
	ID     uint32                `json:"id"`
	Name   string                `json:"name"`
	Kind   primitiveMoveTypeKind `json:"kind"`
	Bits   uint16                `json:"bits,omitempty"`
	Signed bool                  `json:"signed,omitempty"`
	Target uint32                `json:"target,omitempty"`
}

type primitiveMoveFact struct {
	Name              string `json:"name"`
	SourceType        uint32 `json:"source_type"`
	TargetType        uint32 `json:"target_type"`
	ResolvedType      uint32 `json:"resolved_type,omitempty"`
	Literal           string `json:"literal,omitempty"`
	LiteralContext    bool   `json:"literal_context,omitempty"`
	ExplicitSuffix    bool   `json:"explicit_suffix,omitempty"`
	ContextCandidates uint32 `json:"context_candidates,omitempty"`
}

type primitiveMoveModel struct {
	Version uint32              `json:"version"`
	Types   []primitiveMoveType `json:"types"`
	Facts   []primitiveMoveFact `json:"facts"`
}

type primitiveMoveInventoryRow struct {
	Program    string `json:"program"`
	Family     string `json:"family"`
	Package    string `json:"package"`
	Function   string `json:"function"`
	Context    string `json:"context"`
	Literal    string `json:"literal"`
	SourceType string `json:"source_type"`
	TargetType string `json:"target_type"`
	Detail     string `json:"detail"`
	Reachable  bool   `json:"reachable"`
}

type primitiveMoveWitness struct {
	primitiveMoveInventoryRow
	Binding string
}

func TestPrimitiveContextualMoveModelAuthorizesOnlyCheckedPrimitiveCarriers(t *testing.T) {
	model := primitiveContextualMoveModel()
	if model.Version != primitiveMoveModelVersion {
		t.Fatalf("model version = %d", model.Version)
	}
	for _, fact := range model.Facts {
		if err := validatePrimitiveMoveFact(model.Types, fact); err != nil {
			t.Fatalf("%s: %v", fact.Name, err)
		}
	}
	encoded, err := json.Marshal(model)
	if err != nil {
		t.Fatal(err)
	}
	for run := 0; run < 3; run++ {
		again, err := json.Marshal(primitiveContextualMoveModel())
		if err != nil || !bytes.Equal(encoded, again) {
			t.Fatalf("model encoding changed on run %d: %v", run+1, err)
		}
	}
	var decoded primitiveMoveModel
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatal(err)
	}
	for _, fact := range decoded.Facts {
		if err := validatePrimitiveMoveFact(decoded.Types, fact); err != nil {
			t.Fatalf("decoded %s: %v", fact.Name, err)
		}
	}
	if len(model.Types) != 9 || len(model.Facts) != 5 {
		t.Fatalf("types=%d facts=%d bytes=%d", len(model.Types), len(model.Facts), len(encoded))
	}
	t.Logf("version=%d types=%d facts=%d encoded_bytes=%d",
		model.Version, len(model.Types), len(model.Facts), len(encoded))
}

func TestPrimitiveContextualMoveModelRejectsCoercionAmbiguityAndNominals(t *testing.T) {
	types := primitiveContextualMoveModel().Types
	tests := []struct {
		name string
		fact primitiveMoveFact
	}{
		{"ordinary numeric widening", primitiveMoveFact{Name: "value", SourceType: 1, TargetType: 2}},
		{"explicit suffix widening", primitiveMoveFact{Name: "explicit", SourceType: 1, TargetType: 2, ResolvedType: 2, Literal: "7", LiteralContext: true, ExplicitSuffix: true, ContextCandidates: 1}},
		{"signed overflow", primitiveMoveFact{Name: "overflow", SourceType: 1, TargetType: 3, ResolvedType: 3, Literal: "128", LiteralContext: true, ContextCandidates: 1}},
		{"unsigned underflow", primitiveMoveFact{Name: "underflow", SourceType: 1, TargetType: 4, ResolvedType: 4, Literal: "-1", LiteralContext: true, ContextCandidates: 1}},
		{"ambiguous context", primitiveMoveFact{Name: "ambiguous", SourceType: 1, TargetType: 2, ResolvedType: 2, Literal: "7", LiteralContext: true, ContextCandidates: 2}},
		{"forged resolution", primitiveMoveFact{Name: "forged", SourceType: 1, TargetType: 2, ResolvedType: 3, Literal: "7", LiteralContext: true, ContextCandidates: 1}},
		{"direct nominal target", primitiveMoveFact{Name: "nominal", SourceType: 1, TargetType: 7, ResolvedType: 7, Literal: "7", LiteralContext: true, ContextCandidates: 1}},
		{"aliased nominal target", primitiveMoveFact{Name: "nominal alias", SourceType: 1, TargetType: 8, ResolvedType: 8, Literal: "7", LiteralContext: true, ContextCandidates: 1}},
		{"alias cycle", primitiveMoveFact{Name: "cycle", SourceType: 3, TargetType: 9}},
		{"missing type", primitiveMoveFact{Name: "missing", SourceType: 99, TargetType: 2}},
		{"missing literal", primitiveMoveFact{Name: "missing literal", SourceType: 1, TargetType: 2, ResolvedType: 2, LiteralContext: true, ContextCandidates: 1}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			first := validatePrimitiveMoveFact(types, test.fact)
			second := validatePrimitiveMoveFact(types, test.fact)
			if first == nil || second == nil || first.Error() != second.Error() {
				t.Fatalf("validation errors = %v and %v", first, second)
			}
		})
	}
}

func TestPrimitiveContextualMoveLiveInventoryClearsAllCurrentRejectedFunctions(t *testing.T) {
	root := overloadIdentityProjectRoot(t)
	witnesses := primitiveMoveWitnesses()
	byProgram := make(map[string][]primitiveMoveWitness)
	for _, witness := range witnesses {
		byProgram[witness.Program] = append(byProgram[witness.Program], witness)
	}
	programs := make([]string, 0, len(byProgram))
	for program := range byProgram {
		programs = append(programs, program)
	}
	sort.Strings(programs)
	rows := make([]primitiveMoveInventoryRow, 0, len(witnesses))
	for index, program := range programs {
		loaded := loadOverloadIdentitySource(t, root, filepath.Join(
			root, "v12", "fixtures", "exec", program, "main.able",
		))
		checked, err := CheckProgram(loaded)
		if err != nil {
			t.Fatalf("%s check: %v", program, err)
		}
		result := checked.Result()
		if len(result.Diagnostics) != 0 {
			t.Fatalf("%s diagnostics = %+v", program, result.Diagnostics)
		}
		image, coverage, err := checked.Lower(root, uint64(9_800+index), Options{
			HostFunctions: map[string]string{"able.math.hypot": "f64"},
		})
		if err != nil {
			t.Fatalf("%s lower: %v; coverage=%+v", program, err, coverage)
		}
		for _, witness := range byProgram[program] {
			rejection := primitiveMoveRejection(coverage.FlowRejections, witness)
			if rejection != nil {
				t.Fatalf("%s %s.%s retained rejection %q; rejections=%+v",
					program, witness.Package, witness.Function, witness.Detail, coverage.FlowRejections)
			}
			function := primitiveMoveProgramFunction(image, witness.Package, witness.Function)
			if function == nil {
				t.Fatalf("%s missing function %s.%s", program, witness.Package, witness.Function)
			}
			reachable := function.Flags&semanticabi.ProgramFunctionReachable != 0
			if reachable != witness.Reachable {
				t.Fatalf("%s %s.%s reachable=%t, want %t",
					program, witness.Package, witness.Function, reachable, witness.Reachable)
			}
			if function.Flags&semanticabi.ProgramFunctionPreflightOnly != 0 ||
				function.Flags&semanticabi.ProgramFunctionFlowValidated == 0 {
				t.Fatalf("%s %s.%s flags=%#x", program, witness.Package, witness.Function, function.Flags)
			}
			module, definition := primitiveMoveSourceFunction(loaded, witness.Package, witness.Function)
			literal := primitiveMoveSourceLiteral(definition, witness.Context, witness.Binding, witness.Literal)
			if module == nil || definition == nil || literal == nil {
				t.Fatalf("%s %s.%s missing source witness %s %s=%s",
					program, witness.Package, witness.Function, witness.Context, witness.Binding, witness.Literal)
			}
			if literal.IntegerType != nil {
				t.Fatalf("%s %s.%s literal unexpectedly has explicit suffix", program, witness.Package, witness.Function)
			}
			inferred, ok := result.Inferred[module.Package][literal].(typechecker.IntegerType)
			if !ok || inferred.Suffix != witness.TargetType || inferred.Explicit || inferred.Literal == nil || inferred.Literal.String() != witness.Literal {
				t.Fatalf("%s %s.%s inferred=%#v, want unsuffixed contextual %s(%s)",
					program, witness.Package, witness.Function, inferred, witness.TargetType, witness.Literal)
			}
			fact := primitiveMoveFact{
				Name:       witness.Program + ":" + witness.Package + ":" + witness.Function,
				SourceType: 1, TargetType: primitiveMoveTypeID(witness.TargetType),
				ResolvedType: primitiveMoveTypeID(inferred.Suffix), Literal: inferred.Literal.String(),
				LiteralContext: true, ContextCandidates: 1,
			}
			if err := validatePrimitiveMoveFact(primitiveContextualMoveModel().Types, fact); err != nil {
				t.Fatalf("%s source proof: %v", fact.Name, err)
			}
			row := witness.primitiveMoveInventoryRow
			row.Reachable = reachable
			rows = append(rows, row)
		}
	}
	sort.Slice(rows, func(i, j int) bool {
		left := rows[i].Program + "\x00" + rows[i].Package + "\x00" + rows[i].Function
		right := rows[j].Program + "\x00" + rows[j].Package + "\x00" + rows[j].Function
		return left < right
	})
	encoded, err := json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}
	for run := 0; run < 3; run++ {
		again, err := json.Marshal(rows)
		if err != nil || !bytes.Equal(encoded, again) {
			t.Fatalf("inventory encoding changed on run %d: %v", run+1, err)
		}
	}
	reachable := 0
	families := make(map[string]bool)
	pairs := make(map[string]int)
	for _, row := range rows {
		if row.Reachable {
			reachable++
			families[row.Family] = true
			pairs[row.TargetType+" <- "+row.SourceType]++
		}
	}
	if len(rows) != 10 || reachable != 5 || len(programs) != 4 || len(families) != 3 ||
		pairs["i64 <- i32"] != 4 || pairs["i8 <- i32"] != 1 {
		t.Fatalf("rows=%d reachable=%d programs=%d families=%d pairs=%v",
			len(rows), reachable, len(programs), len(families), pairs)
	}
	t.Logf("rows=%d reachable=%d programs=%d families=%d encoded_bytes=%d pairs=%v",
		len(rows), reachable, len(programs), len(families), len(encoded), pairs)
}

func primitiveContextualMoveModel() primitiveMoveModel {
	return primitiveMoveModel{
		Version: primitiveMoveModelVersion,
		Types: []primitiveMoveType{
			{ID: 1, Name: "i32", Kind: primitiveMoveInteger, Bits: 32, Signed: true},
			{ID: 2, Name: "i64", Kind: primitiveMoveInteger, Bits: 64, Signed: true},
			{ID: 3, Name: "i8", Kind: primitiveMoveInteger, Bits: 8, Signed: true},
			{ID: 4, Name: "u8", Kind: primitiveMoveInteger, Bits: 8},
			{ID: 5, Name: "f32", Kind: primitiveMoveFloat, Bits: 32},
			{ID: 6, Name: "Tiny", Kind: primitiveMoveAlias, Target: 3},
			{ID: 7, Name: "Meter", Kind: primitiveMoveNominal},
			{ID: 8, Name: "MeterAlias", Kind: primitiveMoveAlias, Target: 7},
			{ID: 9, Name: "Cycle", Kind: primitiveMoveAlias, Target: 9},
		},
		Facts: []primitiveMoveFact{
			{Name: "wide signed contextual literal", SourceType: 1, TargetType: 2, ResolvedType: 2, Literal: "3000000000", LiteralContext: true, ContextCandidates: 1},
			{Name: "narrow signed contextual literal", SourceType: 1, TargetType: 3, ResolvedType: 3, Literal: "7", LiteralContext: true, ContextCandidates: 1},
			{Name: "unsigned contextual literal", SourceType: 1, TargetType: 4, ResolvedType: 4, Literal: "200", LiteralContext: true, ContextCandidates: 1},
			{Name: "float contextual integer literal", SourceType: 1, TargetType: 5, ResolvedType: 5, Literal: "10", LiteralContext: true, ContextCandidates: 1},
			{Name: "alias normalized primitive identity", SourceType: 3, TargetType: 6},
		},
	}
}

func validatePrimitiveMoveFact(types []primitiveMoveType, fact primitiveMoveFact) error {
	source, err := primitiveMoveCanonicalType(types, fact.SourceType)
	if err != nil {
		return fmt.Errorf("source: %w", err)
	}
	target, err := primitiveMoveCanonicalType(types, fact.TargetType)
	if err != nil {
		return fmt.Errorf("target: %w", err)
	}
	if !primitiveMoveNative(source) || !primitiveMoveNative(target) {
		return fmt.Errorf("move requires primitive native carriers: %s <- %s", target.Name, source.Name)
	}
	if source.ID == target.ID {
		return nil
	}
	if !fact.LiteralContext || fact.ExplicitSuffix {
		return fmt.Errorf("non-identity move lacks unsuffixed literal provenance")
	}
	if fact.ContextCandidates != 1 {
		return fmt.Errorf("context candidates = %d, want exactly one", fact.ContextCandidates)
	}
	resolved, err := primitiveMoveCanonicalType(types, fact.ResolvedType)
	if err != nil {
		return fmt.Errorf("resolved: %w", err)
	}
	if resolved.ID != target.ID {
		return fmt.Errorf("resolved type %s differs from target %s", resolved.Name, target.Name)
	}
	if source.Kind != primitiveMoveInteger || source.Name != "i32" {
		return fmt.Errorf("contextual source %s is not the unsuffixed integer carrier", source.Name)
	}
	value, ok := new(big.Int).SetString(fact.Literal, 10)
	if !ok {
		return fmt.Errorf("invalid integer literal %q", fact.Literal)
	}
	switch target.Kind {
	case primitiveMoveInteger:
		if !primitiveMoveIntegerFits(value, target) {
			return fmt.Errorf("literal %s does not fit %s", value, target.Name)
		}
	case primitiveMoveFloat:
		if target.Name != "f32" && target.Name != "f64" {
			return fmt.Errorf("unsupported float carrier %s", target.Name)
		}
	default:
		return fmt.Errorf("target %s is not numeric", target.Name)
	}
	return nil
}

func primitiveMoveCanonicalType(types []primitiveMoveType, id uint32) (primitiveMoveType, error) {
	seen := make(map[uint32]bool)
	for {
		if id == 0 || int(id) > len(types) || types[id-1].ID != id {
			return primitiveMoveType{}, fmt.Errorf("unknown or noncontiguous type id %d", id)
		}
		current := types[id-1]
		if current.Kind != primitiveMoveAlias {
			return current, nil
		}
		if seen[id] {
			return primitiveMoveType{}, fmt.Errorf("alias cycle at %s", current.Name)
		}
		seen[id] = true
		id = current.Target
	}
}

func primitiveMoveNative(value primitiveMoveType) bool {
	return value.Kind == primitiveMoveInteger || value.Kind == primitiveMoveFloat
}

func primitiveMoveIntegerFits(value *big.Int, target primitiveMoveType) bool {
	if value == nil || target.Bits == 0 {
		return false
	}
	if target.Signed {
		limit := new(big.Int).Lsh(big.NewInt(1), uint(target.Bits-1))
		minimum := new(big.Int).Neg(new(big.Int).Set(limit))
		maximum := new(big.Int).Sub(new(big.Int).Set(limit), big.NewInt(1))
		return value.Cmp(minimum) >= 0 && value.Cmp(maximum) <= 0
	}
	maximum := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), uint(target.Bits)), big.NewInt(1))
	return value.Sign() >= 0 && value.Cmp(maximum) <= 0
}

func primitiveMoveTypeID(name string) uint32 {
	switch name {
	case "i32":
		return 1
	case "i64":
		return 2
	case "i8":
		return 3
	case "u8":
		return 4
	case "f32":
		return 5
	default:
		return 0
	}
}

func primitiveMoveWitnesses() []primitiveMoveWitness {
	return []primitiveMoveWitness{
		{primitiveMoveInventoryRow{Program: "06_01_literals_numeric_contextual", Family: "06_01", Package: "exec_06_01_literals_numeric_contextual.exec_06_01_literals_numeric_contextual", Function: "main", Context: "assignment", Literal: "3000000000", SourceType: "i32", TargetType: "i64", Detail: "semanticabi: function 0 instruction 27 moves incompatible register types i64 <- i32", Reachable: true}, "wide"},
		{primitiveMoveInventoryRow{Program: "06_12_04_stdlib_numbers_bigint", Family: "06_12", Package: "able.numbers.bigint", Function: "bigint_add_abs", Context: "assignment", Literal: "0", SourceType: "i32", TargetType: "i64", Detail: "semanticabi: function 0 instruction 16 moves incompatible register types i64 <- i32"}, "carry"},
		{primitiveMoveInventoryRow{Program: "06_12_04_stdlib_numbers_bigint", Family: "06_12", Package: "able.numbers.bigint", Function: "bigint_mul_abs", Context: "assignment", Literal: "0", SourceType: "i32", TargetType: "i64", Detail: "semanticabi: function 0 instruction 54 moves incompatible register types i64 <- i32"}, "carry"},
		{primitiveMoveInventoryRow{Program: "06_12_04_stdlib_numbers_bigint", Family: "06_12", Package: "able.numbers.bigint", Function: "bigint_sub_abs", Context: "assignment", Literal: "0", SourceType: "i32", TargetType: "i64", Detail: "semanticabi: function 0 instruction 7 moves incompatible register types i64 <- i32"}, "borrow"},
		{primitiveMoveInventoryRow{Program: "06_12_04_stdlib_numbers_bigint", Family: "06_12", Package: "able.numbers.bigint", Function: "bigint_to_i64_with_limit", Context: "return", Literal: "0", SourceType: "i32", TargetType: "i64", Detail: "semanticabi: function 0 instruction 10 moves incompatible register types i64 <- i32", Reachable: true}, ""},
		{primitiveMoveInventoryRow{Program: "06_12_05_stdlib_numbers_biguint", Family: "06_12", Package: "able.numbers.biguint", Function: "biguint_add", Context: "assignment", Literal: "0", SourceType: "i32", TargetType: "i64", Detail: "semanticabi: function 0 instruction 16 moves incompatible register types i64 <- i32"}, "carry"},
		{primitiveMoveInventoryRow{Program: "06_12_05_stdlib_numbers_biguint", Family: "06_12", Package: "able.numbers.biguint", Function: "biguint_mul", Context: "assignment", Literal: "0", SourceType: "i32", TargetType: "i64", Detail: "semanticabi: function 0 instruction 54 moves incompatible register types i64 <- i32"}, "carry"},
		{primitiveMoveInventoryRow{Program: "06_12_05_stdlib_numbers_biguint", Family: "06_12", Package: "able.numbers.biguint", Function: "biguint_sub", Context: "assignment", Literal: "0", SourceType: "i32", TargetType: "i64", Detail: "semanticabi: function 0 instruction 7 moves incompatible register types i64 <- i32", Reachable: true}, "borrow"},
		{primitiveMoveInventoryRow{Program: "06_12_05_stdlib_numbers_biguint", Family: "06_12", Package: "able.numbers.biguint", Function: "biguint_to_i64_with_limit", Context: "return", Literal: "0", SourceType: "i32", TargetType: "i64", Detail: "semanticabi: function 0 instruction 10 moves incompatible register types i64 <- i32", Reachable: true}, ""},
		{primitiveMoveInventoryRow{Program: "07_13_explicit_invariant_reconstruction", Family: "07_13", Package: "07_13_explicit_invariant_reconstruction.exec_07_13_explicit_invariant_reconstruction", Function: "main", Context: "assignment", Literal: "7", SourceType: "i32", TargetType: "i8", Detail: "semanticabi: function 0 instruction 1 moves incompatible register types i8 <- i32", Reachable: true}, "small"},
	}
}

func primitiveMoveRejection(rejections []FlowRejection, witness primitiveMoveWitness) *FlowRejection {
	for index := range rejections {
		current := &rejections[index]
		if current.Package == witness.Package && current.Function == witness.Function &&
			current.Category == FlowRejectionIncompatibleMove && current.Detail == witness.Detail {
			return current
		}
	}
	return nil
}

func primitiveMoveProgramFunction(image *semanticabi.ProgramImage, packageName, functionName string) *semanticabi.ProgramFunction {
	if image == nil {
		return nil
	}
	for index := range image.Functions {
		function := &image.Functions[index]
		if image.Strings[function.Package] == packageName && image.Strings[function.QualifiedName] == functionName {
			return function
		}
	}
	return nil
}

func primitiveMoveSourceFunction(loaded *driver.Program, packageName, functionName string) (*driver.Module, *ast.FunctionDefinition) {
	if loaded == nil {
		return nil, nil
	}
	for _, module := range loaded.Modules {
		if module == nil || module.AST == nil || module.Package != packageName {
			continue
		}
		for _, statement := range module.AST.Body {
			function, ok := statement.(*ast.FunctionDefinition)
			if ok && function.ID != nil && function.ID.Name == functionName {
				return module, function
			}
		}
	}
	return nil, nil
}

func primitiveMoveSourceLiteral(function *ast.FunctionDefinition, context, binding, literalText string) *ast.IntegerLiteral {
	if function == nil || function.Body == nil {
		return nil
	}
	var found *ast.IntegerLiteral
	ast.Walk(function.Body, func(node ast.Node) bool {
		if found != nil {
			return false
		}
		switch value := node.(type) {
		case *ast.AssignmentExpression:
			if context != "assignment" {
				return true
			}
			typed, ok := value.Left.(*ast.TypedPattern)
			if !ok {
				return true
			}
			identifier, ok := typed.Pattern.(*ast.Identifier)
			literal, literalOK := value.Right.(*ast.IntegerLiteral)
			if ok && literalOK && identifier.Name == binding && literal.Value != nil && literal.Value.String() == literalText {
				found = literal
				return false
			}
		case *ast.ReturnStatement:
			if context != "return" {
				return true
			}
			literal, ok := value.Argument.(*ast.IntegerLiteral)
			if ok && literal.Value != nil && literal.Value.String() == literalText {
				found = literal
				return false
			}
		}
		return true
	})
	return found
}
