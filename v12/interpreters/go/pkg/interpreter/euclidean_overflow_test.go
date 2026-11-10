package interpreter

import (
	"math"
	"math/big"
	"strings"
	"testing"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func TestEuclideanPairOverflowAcrossIntegerFastPaths(t *testing.T) {
	for _, item := range []struct {
		kind runtime.IntegerType
		min  int64
	}{
		{runtime.IntegerI8, math.MinInt8}, {runtime.IntegerI16, math.MinInt16},
		{runtime.IntegerI32, math.MinInt32}, {runtime.IntegerI64, math.MinInt64},
	} {
		t.Run(string(item.kind), func(t *testing.T) {
			left, right := runtime.NewSmallInt(item.min, item.kind), runtime.NewSmallInt(-1, item.kind)
			for _, op := range []string{"//", "%", "/%"} {
				_, err := evaluateDivMod(New(), op, left, right)
				if err == nil || !strings.Contains(err.Error(), "integer overflow") {
					t.Fatalf("ordinary %s: %v", op, err)
				}
				if op != "/%" {
					_, err = evaluateDivModFast(op, left, right)
					if err == nil || !strings.Contains(err.Error(), "integer overflow") {
						t.Fatalf("fast %s: %v", op, err)
					}
				}
			}
			_, _, _, err := computeDivMod(left, right)
			if err == nil || !strings.Contains(err.Error(), "integer overflow") {
				t.Fatalf("shared pair: %v", err)
			}
			_, _, handled, err := bytecodeIntegerImmediateRawFast(left, "%", right)
			if item.kind == runtime.IntegerI64 {
				if handled || err != nil {
					t.Fatalf("carrier overflow must defer to the wide path: %v %v", handled, err)
				}
			} else if !handled || err == nil {
				t.Fatalf("narrow quotient overflow was lost: %v %v", handled, err)
			}
		})
	}
	if _, _, err := storeSlotBinaryIntSlotConstI32Raw("%", math.MinInt32, -1); err == nil {
		t.Fatal("raw i32 slot lost quotient overflow")
	}
	if _, _, err := storeSlotBinaryIntSlotConstI32RawResult("%", math.MinInt32, -1, true); err == nil {
		t.Fatal("discarded i32 slot lost quotient overflow")
	}
}

func TestEuclideanCarrierOverflowStillFitsI128(t *testing.T) {
	left, right := runtime.NewSmallInt(math.MinInt64, runtime.IntegerI128), runtime.NewSmallInt(-1, runtime.IntegerI128)
	want := new(big.Int).Lsh(big.NewInt(1), 63)
	quotient, remainder, kind, err := computeDivMod(left, right)
	if err != nil || kind != runtime.IntegerI128 || quotient.BigInt().Cmp(want) != 0 || !remainder.IsZero() {
		t.Fatalf("wide pair: %v %v %v %v", quotient, remainder, kind, err)
	}
	for _, op := range []string{"//", "%"} {
		value, err := evaluateDivModFast(op, left, right)
		integer, ok := bytecodeIntegerValue(value)
		expected := want
		if op == "%" {
			expected = big.NewInt(0)
		}
		if err != nil || !ok || integer.BigInt().Cmp(expected) != 0 {
			t.Fatalf("wide %s: %v %v", op, value, err)
		}
	}
}

func TestFusedMultiplyRemainderPreservesOverflowOrder(t *testing.T) {
	vm := newBytecodeVM(NewBytecode(), nil)
	for _, item := range []struct {
		kind           runtime.IntegerType
		base, mul, mod int64
	}{
		{runtime.IntegerI32, math.MaxInt32, 2, 7},
		{runtime.IntegerI32, math.MaxInt32, 2, 0},
		{runtime.IntegerI32, math.MinInt32, 1, -1},
		{runtime.IntegerI64, math.MaxInt64, 2, 0},
		{runtime.IntegerI64, math.MinInt64, 1, -1},
	} {
		_, err := vm.storeSlotIntMulConstModConstResult(runtime.NewSmallInt(item.base, item.kind), runtime.NewSmallInt(item.mul, item.kind), runtime.NewSmallInt(item.mod, item.kind), false)
		if err == nil || !strings.Contains(err.Error(), "integer overflow") {
			t.Fatalf("%v %d * %d %% %d: %v", item.kind, item.base, item.mul, item.mod, err)
		}
	}
	for _, pair := range [][2]int64{{-1, math.MinInt64}, {math.MinInt64, -1}} {
		if _, overflow := mulInt64Overflow(pair[0], pair[1]); !overflow {
			t.Fatalf("lost product overflow: %v", pair)
		}
	}
}

func TestEuclideanOverflowThroughLocalAndFusedBytecode(t *testing.T) {
	for _, engine := range []struct {
		name string
		new  func() *Interpreter
	}{{"treewalker", New}, {"bytecode", NewBytecode}} {
		for _, item := range []struct {
			kind ast.IntegerType
			min  int64
		}{{ast.IntegerTypeI8, math.MinInt8}, {ast.IntegerTypeI16, math.MinInt16}, {ast.IntegerTypeI32, math.MinInt32}, {ast.IntegerTypeI64, math.MinInt64}} {
			for _, form := range []string{"immediate", "local", "store", "fused"} {
				t.Run(engine.name+"/"+string(item.kind)+"/"+form, func(t *testing.T) {
					interp := engine.new()
					typ := ast.Ty(string(item.kind))
					minusOne := ast.IntTyped(-1, &item.kind)
					remainder := ast.Bin("%", ast.ID("value"), minusOne)
					body := []ast.Statement{remainder}
					switch form {
					case "local":
						body = []ast.Statement{ast.Assign(ast.ID("denominator"), minusOne), ast.Bin("%", ast.ID("value"), ast.ID("denominator"))}
					case "store":
						body = []ast.Statement{ast.AssignOp(ast.AssignmentAssign, ast.ID("value"), remainder), ast.ID("value")}
					case "fused":
						product := ast.Bin("*", ast.ID("value"), ast.IntTyped(1, &item.kind))
						body = []ast.Statement{ast.AssignOp(ast.AssignmentAssign, ast.ID("value"), ast.Bin("%", product, minusOne)), ast.ID("value")}
					}
					fn := ast.Fn("remainder", []*ast.FunctionParameter{ast.Param("value", typ)}, body, typ, nil, nil, false, false)
					if _, err := interp.evaluateStatement(fn, interp.GlobalEnvironment()); err != nil {
						t.Fatal(err)
					}
					_, err := interp.evaluateExpression(ast.Call("remainder", ast.IntTyped(item.min, &item.kind)), interp.GlobalEnvironment())
					if err == nil || !strings.Contains(err.Error(), "integer overflow") {
						t.Fatalf("lost quotient overflow: %v", err)
					}
				})
			}
		}
	}
}
