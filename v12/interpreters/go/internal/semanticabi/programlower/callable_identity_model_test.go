package programlower

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
	"able/interpreter-go/pkg/typechecker"
)

// This model is deliberately test-only. It proves that callable identity can
// be numeric and declaration-exact even when descriptive owner/name pairs are
// shared by legal overloads. It authorizes no production lowering or dispatch
// change by itself.
const overloadIdentityModelVersion uint32 = 1

const (
	overloadIdentityCallableShorthand uint32 = 1 << iota
	overloadIdentityCallableInterfaceDefault
	overloadIdentityCallableNamedImplementation
)

type overloadIdentityCallable struct {
	ID              uint32
	Package         uint32
	Owner           uint32
	Name            uint32
	Namespace       uint32
	ReturnType      uint32
	SourceOrdinal   uint32
	ParameterStart  uint32
	ParameterCount  uint32
	GenericStart    uint32
	GenericCount    uint32
	ConstraintStart uint32
	ConstraintCount uint32
	Flags           uint32
}

type overloadIdentityParameter struct {
	Type  uint32
	Flags uint32
}

type overloadIdentityGeneric struct {
	Name            uint32
	ConstraintStart uint32
	ConstraintCount uint32
	Flags           uint32
}

type overloadIdentityConstraint struct {
	Subject   uint32
	Interface uint32
}

type overloadIdentityCallTarget struct {
	SiteID         uint32
	TargetCallable uint32
}

type overloadIdentityModel struct {
	Symbols     []string
	Callables   []overloadIdentityCallable
	Parameters  []overloadIdentityParameter
	Generics    []overloadIdentityGeneric
	Constraints []overloadIdentityConstraint
	CallTargets []overloadIdentityCallTarget
}

type overloadIdentityBuilder struct {
	model   overloadIdentityModel
	symbols map[string]uint32
	byNode  map[*ast.FunctionDefinition]uint32
}

func TestOverloadIdentityModelUsesExactNumericDeclarationIDs(t *testing.T) {
	one := ast.Fn(
		"seq", []*ast.FunctionParameter{ast.Param("items", ast.Gen(ast.Ty("Array"), ast.Ty("Expr")))},
		[]ast.Statement{ast.Int(1)}, ast.Ty("Expr"), nil, nil, false, false,
	)
	two := ast.Fn(
		"seq", []*ast.FunctionParameter{ast.Param("first", ast.Ty("Expr")), ast.Param("second", ast.Ty("Expr"))},
		[]ast.Statement{ast.Int(2)}, ast.Ty("Expr"), nil, nil, false, false,
	)
	generic := ast.Fn(
		"choose", []*ast.FunctionParameter{ast.Param("value", ast.Ty("T"))},
		[]ast.Statement{ast.Int(3)}, ast.Ty("String"),
		[]*ast.GenericParameter{ast.GenericParam("T", ast.InterfaceConstr(ast.Ty("Display")))},
		[]*ast.WhereClauseConstraint{ast.WhereConstraint(ast.Ty("T"), ast.InterfaceConstr(ast.Ty("Clone")))},
		false, false,
	)
	concrete := ast.Fn(
		"choose", []*ast.FunctionParameter{ast.Param("value", ast.Ty("i32"))},
		[]ast.Statement{ast.Int(4)}, ast.Ty("String"), nil, nil, false, false,
	)
	unnamedOp := ast.Fn(
		"op", []*ast.FunctionParameter{ast.Param("self", ast.Ty("Self")), ast.Param("other", ast.Ty("Self"))},
		[]ast.Statement{ast.Int(5)}, ast.Ty("Self"), nil, nil, false, false,
	)
	namedOp := ast.Fn(
		"op", []*ast.FunctionParameter{ast.Param("self", ast.Ty("Self")), ast.Param("other", ast.Ty("Self"))},
		[]ast.Statement{ast.Int(6)}, ast.Ty("Self"), nil, nil, false, false,
	)
	module := ast.NewModule(
		[]ast.Statement{
			ast.Methods(ast.Ty("AutomataDSL"), []*ast.FunctionDefinition{one, two}, nil, nil),
			generic,
			concrete,
			ast.Impl("Monoid", ast.Ty("i32"), []*ast.FunctionDefinition{unnamedOp}, nil, nil, nil, nil, false),
			ast.Impl("Monoid", ast.Ty("i32"), []*ast.FunctionDefinition{namedOp}, "Sum", nil, nil, nil, false),
		},
		nil,
		ast.Pkg([]interface{}{"overload_identity"}, false),
	)
	loadedModule := &driver.Module{Package: "overload_identity", AST: module}
	loaded := &driver.Program{Entry: loadedModule, Modules: []*driver.Module{loadedModule}}
	builder, err := buildOverloadIdentityModel(loaded)
	if err != nil {
		t.Fatal(err)
	}
	for site, target := range []*ast.FunctionDefinition{one, two, generic, concrete, unnamedOp, namedOp} {
		id, ok := builder.byNode[target]
		if !ok {
			t.Fatalf("target %d was not catalogued", site)
		}
		builder.model.CallTargets = append(builder.model.CallTargets, overloadIdentityCallTarget{
			SiteID: uint32(site + 1), TargetCallable: id,
		})
	}
	if err := validateOverloadIdentityModel(builder.model); err != nil {
		t.Fatal(err)
	}
	if len(builder.model.Callables) != 6 || len(builder.byNode) != 6 ||
		len(builder.model.CallTargets) != 6 {
		t.Fatalf("model census = callables:%d nodes:%d calls:%d",
			len(builder.model.Callables), len(builder.byNode), len(builder.model.CallTargets))
	}
	if builder.byNode[one] == builder.byNode[two] || builder.byNode[generic] == builder.byNode[concrete] ||
		builder.byNode[unnamedOp] == builder.byNode[namedOp] {
		t.Fatal("distinct overload, generic, or named declarations share a numeric identity")
	}
	if got := modelCallableParameterTypes(builder.model, builder.byNode[one]); strings.Join(got, ",") != "Array<Expr>" {
		t.Fatalf("one-argument seq parameters = %v", got)
	}
	if got := modelCallableParameterTypes(builder.model, builder.byNode[two]); strings.Join(got, ",") != "Expr,Expr" {
		t.Fatalf("two-argument seq parameters = %v", got)
	}
	if record := builder.model.Callables[builder.byNode[generic]]; record.GenericCount != 1 || record.ConstraintCount != 2 {
		t.Fatalf("generic constrained callable = %+v", record)
	}
	if record := builder.model.Callables[builder.byNode[namedOp]]; record.Flags&overloadIdentityCallableNamedImplementation == 0 || modelSymbol(builder.model, record.Namespace) != "Sum" {
		t.Fatalf("named implementation callable = %+v namespace=%q", record, modelSymbol(builder.model, record.Namespace))
	}

	encoded, err := encodeOverloadIdentityModel(builder.model)
	if err != nil {
		t.Fatal(err)
	}
	if len(encoded) != 712 || len(builder.model.Symbols) != 18 || len(builder.model.Parameters) != 9 ||
		len(builder.model.Generics) != 1 || len(builder.model.Constraints) != 2 {
		t.Fatalf("overload identity model census = bytes:%d symbols:%d parameters:%d generics:%d constraints:%d",
			len(encoded), len(builder.model.Symbols), len(builder.model.Parameters),
			len(builder.model.Generics), len(builder.model.Constraints))
	}
	t.Logf("symbols=%d callables=%d parameters=%d generics=%d constraints=%d calls=%d encoded_bytes=%d",
		len(builder.model.Symbols), len(builder.model.Callables), len(builder.model.Parameters),
		len(builder.model.Generics), len(builder.model.Constraints), len(builder.model.CallTargets), len(encoded))
	decoded, err := decodeOverloadIdentityModel(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(decoded, builder.model) {
		t.Fatal("overload identity model changed across binary round trip")
	}
	again, err := encodeOverloadIdentityModel(builder.model)
	if err != nil || !bytes.Equal(encoded, again) {
		t.Fatalf("overload identity model encoding is not deterministic: %v", err)
	}
	assertOverloadIdentityModelFieldKinds(t)
}

func TestOverloadIdentityFeasibilityRequiresExactTypecheckerFunctionTargets(t *testing.T) {
	one := ast.Fn(
		"seq", []*ast.FunctionParameter{ast.Param("items", ast.Gen(ast.Ty("Array"), ast.Ty("Expr")))},
		[]ast.Statement{ast.Int(1)}, ast.Ty("Expr"), nil, nil, false, false,
	)
	two := ast.Fn(
		"seq", []*ast.FunctionParameter{ast.Param("first", ast.Ty("Expr")), ast.Param("second", ast.Ty("Expr"))},
		[]ast.Statement{ast.Int(2)}, ast.Ty("Expr"), nil, nil, false, false,
	)
	methods := ast.Methods(ast.Ty("AutomataDSL"), []*ast.FunctionDefinition{one, two}, nil, nil)
	selection := typechecker.MethodSelection{Kind: typechecker.MethodSelectionMethodSet, MethodSet: methods}
	if got := selectedMethodTarget(selection, "seq"); got != nil {
		t.Fatalf("ambiguous block-only selection = %p, want no descriptive-name fallback", got)
	}
	selection.Function = two
	if got := selectedMethodTarget(selection, "seq"); got != two {
		t.Fatalf("exact callable selection = %p, want second declaration %p", got, two)
	}
	module := ast.NewModule([]ast.Statement{methods}, nil, ast.Pkg([]interface{}{"exact_targets"}, false))
	loadedModule := &driver.Module{Package: "exact_targets", AST: module}
	builder, err := buildOverloadIdentityModel(&driver.Program{Entry: loadedModule, Modules: []*driver.Module{loadedModule}})
	if err != nil {
		t.Fatal(err)
	}
	oneID, oneOK := builder.byNode[one]
	twoID, twoOK := builder.byNode[two]
	if !oneOK || !twoOK || oneID == twoID {
		t.Fatalf("exact target ids = one:%d/%t two:%d/%t", oneID, oneOK, twoID, twoOK)
	}
	builder.model.CallTargets = []overloadIdentityCallTarget{
		{SiteID: 1, TargetCallable: oneID},
		{SiteID: 2, TargetCallable: twoID},
	}
	if err := validateOverloadIdentityModel(builder.model); err != nil {
		t.Fatal(err)
	}
}

func TestOverloadIdentityModelRejectsMalformedNumericOwnership(t *testing.T) {
	function := ast.Fn("main", nil, []ast.Statement{ast.Int(1)}, ast.Ty("i32"), nil, nil, false, false)
	module := ast.NewModule([]ast.Statement{function}, nil, ast.Pkg([]interface{}{"malformed"}, false))
	loadedModule := &driver.Module{Package: "malformed", AST: module}
	builder, err := buildOverloadIdentityModel(&driver.Program{Entry: loadedModule, Modules: []*driver.Module{loadedModule}})
	if err != nil {
		t.Fatal(err)
	}
	base := builder.model
	base.CallTargets = []overloadIdentityCallTarget{{SiteID: 1, TargetCallable: 0}}
	tests := []struct {
		name   string
		mutate func(*overloadIdentityModel)
	}{
		{"non-contiguous callable id", func(model *overloadIdentityModel) { model.Callables[0].ID = 2 }},
		{"invalid package symbol", func(model *overloadIdentityModel) { model.Callables[0].Package = 999 }},
		{"invalid parameter window", func(model *overloadIdentityModel) { model.Callables[0].ParameterCount = 1 }},
		{"invalid call target", func(model *overloadIdentityModel) { model.CallTargets[0].TargetCallable = 9 }},
		{"duplicate call site", func(model *overloadIdentityModel) {
			model.CallTargets = append(model.CallTargets, model.CallTargets[0])
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			model := cloneOverloadIdentityModel(base)
			test.mutate(&model)
			if err := validateOverloadIdentityModel(model); err == nil {
				t.Fatal("malformed model was accepted")
			}
		})
	}
}

func buildOverloadIdentityModel(loaded *driver.Program) (*overloadIdentityBuilder, error) {
	if loaded == nil || loaded.Entry == nil || len(loaded.Modules) == 0 {
		return nil, fmt.Errorf("overload identity model: loaded program is empty")
	}
	builder := &overloadIdentityBuilder{symbols: make(map[string]uint32), byNode: make(map[*ast.FunctionDefinition]uint32)}
	builder.symbol("")
	for _, module := range loaded.Modules {
		if module == nil || module.AST == nil || module.Package == "" {
			return nil, fmt.Errorf("overload identity model: incomplete module")
		}
		ordinal := uint32(0)
		add := func(function *ast.FunctionDefinition, owner, namespace string, enclosingGenerics []*ast.GenericParameter, enclosingWhere []*ast.WhereClauseConstraint, flags uint32) error {
			if function == nil || function.ID == nil {
				return fmt.Errorf("overload identity model: unnamed function")
			}
			id := uint32(len(builder.model.Callables))
			if _, exists := builder.byNode[function]; exists {
				return fmt.Errorf("overload identity model: function node catalogued twice")
			}
			record := overloadIdentityCallable{
				ID: id, Package: builder.symbol(module.Package), Owner: builder.symbol(owner),
				Name: builder.symbol(function.ID.Name), Namespace: builder.symbol(namespace),
				ReturnType: builder.symbol(typeName(function.ReturnType)), SourceOrdinal: ordinal,
				ParameterStart: uint32(len(builder.model.Parameters)), GenericStart: uint32(len(builder.model.Generics)),
				ConstraintStart: uint32(len(builder.model.Constraints)), Flags: flags,
			}
			if function.IsMethodShorthand {
				record.Flags |= overloadIdentityCallableShorthand
				builder.model.Parameters = append(builder.model.Parameters, overloadIdentityParameter{Type: builder.symbol(owner), Flags: 1})
			}
			for _, parameter := range function.Params {
				if parameter == nil {
					return fmt.Errorf("overload identity model: nil parameter")
				}
				builder.model.Parameters = append(builder.model.Parameters, overloadIdentityParameter{Type: builder.symbol(typeName(parameter.ParamType))})
			}
			record.ParameterCount = uint32(len(builder.model.Parameters)) - record.ParameterStart
			builder.appendGenericMetadata(enclosingGenerics)
			builder.appendGenericMetadata(function.GenericParams)
			record.GenericCount = uint32(len(builder.model.Generics)) - record.GenericStart
			builder.appendWhereMetadata(enclosingWhere)
			builder.appendWhereMetadata(function.WhereClause)
			record.ConstraintCount = uint32(len(builder.model.Constraints)) - record.ConstraintStart
			builder.model.Callables = append(builder.model.Callables, record)
			builder.byNode[function] = id
			ordinal++
			return nil
		}
		for _, statement := range module.AST.Body {
			switch value := statement.(type) {
			case *ast.FunctionDefinition:
				if err := add(value, "", "top", nil, nil, 0); err != nil {
					return nil, err
				}
			case *ast.InterfaceDefinition:
				for _, signature := range value.Signatures {
					if signature == nil || signature.DefaultImpl == nil || signature.Name == nil {
						continue
					}
					function := ast.NewFunctionDefinition(signature.Name, signature.Params, signature.DefaultImpl, signature.ReturnType, signature.GenericParams, signature.WhereClause, false, false)
					if err := add(function, identifierName(value.ID), "default:"+identifierName(value.ID), value.GenericParams, value.WhereClause, overloadIdentityCallableInterfaceDefault); err != nil {
						return nil, err
					}
				}
			case *ast.MethodsDefinition:
				owner := typeName(value.TargetType)
				for _, function := range value.Definitions {
					if err := add(function, owner, "methods:"+owner, value.GenericParams, value.WhereClause, 0); err != nil {
						return nil, err
					}
				}
			case *ast.ImplementationDefinition:
				owner := typeName(value.TargetType)
				namespace := implementationProvenance(value)
				flags := uint32(0)
				if value.ImplName != nil && value.ImplName.Name != "" {
					namespace = value.ImplName.Name
					flags |= overloadIdentityCallableNamedImplementation
				}
				for _, function := range value.Definitions {
					if err := add(function, owner, namespace, value.GenericParams, value.WhereClause, flags); err != nil {
						return nil, err
					}
				}
			}
		}
	}
	if err := validateOverloadIdentityModel(builder.model); err != nil {
		return nil, err
	}
	return builder, nil
}

func (builder *overloadIdentityBuilder) symbol(value string) uint32 {
	if index, ok := builder.symbols[value]; ok {
		return index
	}
	index := uint32(len(builder.model.Symbols))
	builder.model.Symbols = append(builder.model.Symbols, value)
	builder.symbols[value] = index
	return index
}

func (builder *overloadIdentityBuilder) appendGenericMetadata(parameters []*ast.GenericParameter) {
	for _, parameter := range parameters {
		if parameter == nil {
			continue
		}
		record := overloadIdentityGeneric{Name: builder.symbol(identifierName(parameter.Name)), ConstraintStart: uint32(len(builder.model.Constraints))}
		if parameter.IsInferred {
			record.Flags = 1
		}
		for _, constraint := range parameter.Constraints {
			if constraint != nil {
				builder.model.Constraints = append(builder.model.Constraints, overloadIdentityConstraint{Subject: record.Name, Interface: builder.symbol(typeName(constraint.InterfaceType))})
			}
		}
		record.ConstraintCount = uint32(len(builder.model.Constraints)) - record.ConstraintStart
		builder.model.Generics = append(builder.model.Generics, record)
	}
}

func (builder *overloadIdentityBuilder) appendWhereMetadata(values []*ast.WhereClauseConstraint) {
	for _, value := range values {
		if value == nil {
			continue
		}
		subject := builder.symbol(typeName(value.TypeParam))
		for _, constraint := range value.Constraints {
			if constraint != nil {
				builder.model.Constraints = append(builder.model.Constraints, overloadIdentityConstraint{Subject: subject, Interface: builder.symbol(typeName(constraint.InterfaceType))})
			}
		}
	}
}

func validateOverloadIdentityModel(model overloadIdentityModel) error {
	validSymbol := func(index uint32) bool { return int(index) < len(model.Symbols) }
	ordinals := make(map[[2]uint32]bool)
	for index, callable := range model.Callables {
		if callable.ID != uint32(index) {
			return fmt.Errorf("overload identity model: callable id %d at index %d", callable.ID, index)
		}
		for _, symbol := range []uint32{callable.Package, callable.Owner, callable.Name, callable.Namespace, callable.ReturnType} {
			if !validSymbol(symbol) {
				return fmt.Errorf("overload identity model: invalid callable symbol %d", symbol)
			}
		}
		if callable.Name == 0 || !validWindow(callable.ParameterStart, callable.ParameterCount, len(model.Parameters)) ||
			!validWindow(callable.GenericStart, callable.GenericCount, len(model.Generics)) ||
			!validWindow(callable.ConstraintStart, callable.ConstraintCount, len(model.Constraints)) {
			return fmt.Errorf("overload identity model: invalid callable %d metadata", callable.ID)
		}
		key := [2]uint32{callable.Package, callable.SourceOrdinal}
		if ordinals[key] {
			return fmt.Errorf("overload identity model: duplicate source ordinal")
		}
		ordinals[key] = true
	}
	for _, parameter := range model.Parameters {
		if !validSymbol(parameter.Type) {
			return fmt.Errorf("overload identity model: invalid parameter type")
		}
	}
	for _, generic := range model.Generics {
		if !validSymbol(generic.Name) || !validWindow(generic.ConstraintStart, generic.ConstraintCount, len(model.Constraints)) {
			return fmt.Errorf("overload identity model: invalid generic metadata")
		}
	}
	for _, constraint := range model.Constraints {
		if !validSymbol(constraint.Subject) || !validSymbol(constraint.Interface) {
			return fmt.Errorf("overload identity model: invalid constraint symbol")
		}
	}
	sites := make(map[uint32]bool)
	for _, target := range model.CallTargets {
		if target.SiteID == 0 || sites[target.SiteID] || int(target.TargetCallable) >= len(model.Callables) {
			return fmt.Errorf("overload identity model: invalid call target")
		}
		sites[target.SiteID] = true
	}
	return nil
}

func validWindow(start, count uint32, length int) bool {
	return uint64(start)+uint64(count) <= uint64(length)
}

func encodeOverloadIdentityModel(model overloadIdentityModel) ([]byte, error) {
	if err := validateOverloadIdentityModel(model); err != nil {
		return nil, err
	}
	buffer := &bytes.Buffer{}
	buffer.WriteString("OCI1")
	for _, value := range []uint32{overloadIdentityModelVersion, uint32(len(model.Symbols)), uint32(len(model.Callables)), uint32(len(model.Parameters)), uint32(len(model.Generics)), uint32(len(model.Constraints)), uint32(len(model.CallTargets))} {
		_ = binary.Write(buffer, binary.LittleEndian, value)
	}
	for _, symbol := range model.Symbols {
		_ = binary.Write(buffer, binary.LittleEndian, uint32(len(symbol)))
		buffer.WriteString(symbol)
	}
	for _, callable := range model.Callables {
		_ = binary.Write(buffer, binary.LittleEndian, callable)
	}
	for _, parameter := range model.Parameters {
		_ = binary.Write(buffer, binary.LittleEndian, parameter)
	}
	for _, generic := range model.Generics {
		_ = binary.Write(buffer, binary.LittleEndian, generic)
	}
	for _, constraint := range model.Constraints {
		_ = binary.Write(buffer, binary.LittleEndian, constraint)
	}
	for _, target := range model.CallTargets {
		_ = binary.Write(buffer, binary.LittleEndian, target)
	}
	return buffer.Bytes(), nil
}

func decodeOverloadIdentityModel(encoded []byte) (overloadIdentityModel, error) {
	reader := bytes.NewReader(encoded)
	magic := make([]byte, 4)
	if _, err := reader.Read(magic); err != nil || string(magic) != "OCI1" {
		return overloadIdentityModel{}, fmt.Errorf("overload identity model: invalid magic")
	}
	counts := make([]uint32, 7)
	for index := range counts {
		if err := binary.Read(reader, binary.LittleEndian, &counts[index]); err != nil {
			return overloadIdentityModel{}, err
		}
	}
	if counts[0] != overloadIdentityModelVersion {
		return overloadIdentityModel{}, fmt.Errorf("overload identity model: unsupported version")
	}
	model := overloadIdentityModel{Symbols: make([]string, counts[1]), Callables: make([]overloadIdentityCallable, counts[2]), Parameters: make([]overloadIdentityParameter, counts[3]), Generics: make([]overloadIdentityGeneric, counts[4]), Constraints: make([]overloadIdentityConstraint, counts[5]), CallTargets: make([]overloadIdentityCallTarget, counts[6])}
	for index := range model.Symbols {
		var length uint32
		if err := binary.Read(reader, binary.LittleEndian, &length); err != nil || uint64(length) > uint64(reader.Len()) {
			return overloadIdentityModel{}, fmt.Errorf("overload identity model: invalid symbol")
		}
		value := make([]byte, length)
		if _, err := reader.Read(value); err != nil {
			return overloadIdentityModel{}, err
		}
		model.Symbols[index] = string(value)
	}
	for _, value := range []any{&model.Callables, &model.Parameters, &model.Generics, &model.Constraints, &model.CallTargets} {
		if err := binary.Read(reader, binary.LittleEndian, value); err != nil {
			return overloadIdentityModel{}, err
		}
	}
	if reader.Len() != 0 {
		return overloadIdentityModel{}, fmt.Errorf("overload identity model: trailing bytes")
	}
	if err := validateOverloadIdentityModel(model); err != nil {
		return overloadIdentityModel{}, err
	}
	return model, nil
}

func modelCallableParameterTypes(model overloadIdentityModel, id uint32) []string {
	record := model.Callables[id]
	result := make([]string, record.ParameterCount)
	for offset := uint32(0); offset < record.ParameterCount; offset++ {
		result[offset] = modelSymbol(model, model.Parameters[record.ParameterStart+offset].Type)
	}
	return result
}

func modelSymbol(model overloadIdentityModel, index uint32) string {
	if int(index) >= len(model.Symbols) {
		return ""
	}
	return model.Symbols[index]
}

func cloneOverloadIdentityModel(model overloadIdentityModel) overloadIdentityModel {
	model.Symbols = append([]string(nil), model.Symbols...)
	model.Callables = append([]overloadIdentityCallable(nil), model.Callables...)
	model.Parameters = append([]overloadIdentityParameter(nil), model.Parameters...)
	model.Generics = append([]overloadIdentityGeneric(nil), model.Generics...)
	model.Constraints = append([]overloadIdentityConstraint(nil), model.Constraints...)
	model.CallTargets = append([]overloadIdentityCallTarget(nil), model.CallTargets...)
	return model
}

func assertOverloadIdentityModelFieldKinds(t *testing.T) {
	t.Helper()
	for _, value := range []any{overloadIdentityCallable{}, overloadIdentityParameter{}, overloadIdentityGeneric{}, overloadIdentityConstraint{}, overloadIdentityCallTarget{}} {
		typeOf := reflect.TypeOf(value)
		for index := 0; index < typeOf.NumField(); index++ {
			if typeOf.Field(index).Type.Kind() != reflect.Uint32 {
				t.Fatalf("%s.%s is %s, want uint32", typeOf.Name(), typeOf.Field(index).Name, typeOf.Field(index).Type)
			}
		}
	}
}
