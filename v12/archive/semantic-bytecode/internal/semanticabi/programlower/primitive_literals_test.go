package programlower

import (
	"math/big"
	"testing"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
	"able/interpreter-go/pkg/typechecker"
)

func TestCheckedPrimitiveLiteralTypesFiltersToAuthoritativeUnsuffixedFacts(t *testing.T) {
	validInteger := ast.NewIntegerLiteral(big.NewInt(7), nil)
	validFloat := ast.NewIntegerLiteral(big.NewInt(16_777_217), nil)
	defaultInteger := ast.NewIntegerLiteral(big.NewInt(3), nil)
	mismatch := ast.NewIntegerLiteral(big.NewInt(4), nil)
	invalidSuffix := ast.NewIntegerLiteral(big.NewInt(5), nil)
	nominal := ast.NewIntegerLiteral(big.NewInt(6), nil)
	explicitKind := ast.IntegerTypeI32
	explicitLiteral := ast.NewIntegerLiteral(big.NewInt(8), &explicitKind)
	explicitFact := ast.NewIntegerLiteral(big.NewInt(9), nil)
	module := &driver.Module{Package: "checked", AST: &ast.Module{}}
	check := typechecker.CheckResult{Inferred: map[string]typechecker.InferenceMap{
		"checked": {
			validInteger:   typechecker.IntegerType{Suffix: "i64", Literal: big.NewInt(7)},
			validFloat:     typechecker.FloatType{Suffix: "f32"},
			defaultInteger: typechecker.IntegerType{Suffix: "i32", Literal: big.NewInt(3)},
			mismatch:       typechecker.IntegerType{Suffix: "i8", Literal: big.NewInt(99)},
			invalidSuffix:  typechecker.IntegerType{Suffix: "word", Literal: big.NewInt(5)},
			nominal:        typechecker.StructType{StructName: "Meter"},
			explicitLiteral: typechecker.IntegerType{
				Suffix: "i64", Literal: big.NewInt(8),
			},
			explicitFact: typechecker.IntegerType{
				Suffix: "i64", Literal: big.NewInt(9), Explicit: true,
			},
		},
	}}
	facts := checkedPrimitiveLiteralTypes(module, check)
	if len(facts) != 2 || facts[validInteger] != "i64" || facts[validFloat] != "f32" {
		t.Fatalf("checked facts = %#v", facts)
	}
	for _, rejected := range []ast.Expression{
		defaultInteger, mismatch, invalidSuffix, nominal, explicitLiteral, explicitFact,
	} {
		if _, ok := facts[rejected]; ok {
			t.Fatalf("rejected fact %T was retained", rejected)
		}
	}
}

func TestCheckedPrimitiveLiteralTypesRejectsMissingModuleAndPackageFacts(t *testing.T) {
	if facts := checkedPrimitiveLiteralTypes(nil, typechecker.CheckResult{}); facts != nil {
		t.Fatalf("nil module facts = %#v", facts)
	}
	module := &driver.Module{Package: "missing", AST: &ast.Module{}}
	if facts := checkedPrimitiveLiteralTypes(module, typechecker.CheckResult{}); facts != nil {
		t.Fatalf("missing package facts = %#v", facts)
	}
}
