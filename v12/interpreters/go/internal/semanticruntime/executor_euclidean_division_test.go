package semanticruntime

import (
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

var euclideanDivisionBenchmarkSink int64

func TestExecutorSignedEuclideanDivisionAndRemainder(t *testing.T) {
	tests := []struct {
		name              string
		dividend, divisor int64
		quotient          int64
		remainder         int64
	}{
		{name: "positive-positive", dividend: 5, divisor: 3, quotient: 1, remainder: 2},
		{name: "negative-positive", dividend: -5, divisor: 3, quotient: -2, remainder: 1},
		{name: "positive-negative", dividend: 5, divisor: -3, quotient: -1, remainder: 2},
		{name: "negative-negative", dividend: -5, divisor: -3, quotient: 2, remainder: 1},
	}
	executor := &Executor{}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			left := mustImmediateInteger(t, test.dividend)
			right := mustImmediateInteger(t, test.divisor)
			quotient, err := executor.integerBinary("//", "i64", left, right)
			if err != nil {
				t.Fatal(err)
			}
			remainder, err := executor.integerBinary("%", "i64", left, right)
			if err != nil {
				t.Fatal(err)
			}
			if got := int64(quotient.payload()); got != test.quotient {
				t.Fatalf("quotient = %d, want %d", got, test.quotient)
			}
			if got := int64(remainder.payload()); got != test.remainder {
				t.Fatalf("remainder = %d, want %d", got, test.remainder)
			}
		})
	}
}

func mustImmediateInteger(t *testing.T, value int64) executionValue {
	t.Helper()
	result, err := executionImmediate(semanticabi.TagKindInteger, 4, uint64(value))
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func BenchmarkSignedDivisionSemantics(b *testing.B) {
	dividends := [...]int64{-85800, -41408, -113600, -9472}
	b.Run("go-truncated", func(b *testing.B) {
		var result int64
		for index := 0; index < b.N; index++ {
			result = dividends[index&3] / 1024
		}
		euclideanDivisionBenchmarkSink = result
	})
	b.Run("able-euclidean", func(b *testing.B) {
		var result int64
		for index := 0; index < b.N; index++ {
			result, _ = euclideanDivModSmall(dividends[index&3], 1024)
		}
		euclideanDivisionBenchmarkSink = result
	})
}
