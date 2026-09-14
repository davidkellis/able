package semanticruntime

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"sort"
	"testing"
	"time"

	"able/interpreter-go/internal/semanticabi"
)

type lazyResultFallbackRow struct {
	Carrier       string `json:"carrier"`
	Count         uint64 `json:"count"`
	FallbackAux   uint32 `json:"fallback_aux"`
	LeftAux       uint32 `json:"left_aux"`
	PreparedKnown bool   `json:"prepared_known"`
	ResultAux     uint32 `json:"result_aux"`
	RightAux      uint32 `json:"right_aux"`
}

type lazyResultFallbackApplication struct {
	Application string                  `json:"application"`
	Rows        []lazyResultFallbackRow `json:"rows"`
}

var lazyResultFallbackSink uint32
var lazyResultFallbackPromotedSink bool

// lazyResultFallbackModel is deliberately test-owned. It describes the only
// live candidate admitted by this feasibility tranche: prepared, known result
// metadata may choose its aux before operand promotion is evaluated. Every
// other path retains the existing fallback computation.
func lazyResultFallbackModel(
	resultType string,
	resultAux primitiveResultAux,
	predecoded bool,
	leftAux uint32,
	rightAux uint32,
) (uint32, bool) {
	if predecoded && resultAux.known {
		return resultAux.aux, false
	}
	fallback := promoteIntegerAux(leftAux, rightAux)
	return resolvePrimitiveResultAux(
		resultType, resultAux, predecoded, fallback,
	), true
}

func eagerResultFallbackModel(
	resultType string,
	resultAux primitiveResultAux,
	predecoded bool,
	leftAux uint32,
	rightAux uint32,
) uint32 {
	return resolvePrimitiveResultAux(
		resultType,
		resultAux,
		predecoded,
		promoteIntegerAux(leftAux, rightAux),
	)
}

func TestLazyResultFallbackExhaustiveParityAndLaziness(t *testing.T) {
	type resultCase struct {
		name     string
		prepared primitiveResultAux
	}
	resultCases := []resultCase{
		{"i8", predecodePrimitiveResultAux("i8")},
		{"i16", predecodePrimitiveResultAux("i16")},
		{"i32", predecodePrimitiveResultAux("i32")},
		{"i64", predecodePrimitiveResultAux("i64")},
		{"isize", predecodePrimitiveResultAux("isize")},
		{"ArrayHandle", predecodePrimitiveResultAux("ArrayHandle")},
		{"i128", predecodePrimitiveResultAux("i128")},
		{"u8", predecodePrimitiveResultAux("u8")},
		{"u16", predecodePrimitiveResultAux("u16")},
		{"u32", predecodePrimitiveResultAux("u32")},
		{"u64", predecodePrimitiveResultAux("u64")},
		{"usize", predecodePrimitiveResultAux("usize")},
		{"u128", predecodePrimitiveResultAux("u128")},
		{" pkg.i64 ", predecodePrimitiveResultAux(" pkg.i64 ")},
		{"pkg.i64<T>", predecodePrimitiveResultAux("pkg.i64<T>")},
		{"dynamic", predecodePrimitiveResultAux("dynamic")},
		{"bool", predecodePrimitiveResultAux("bool")},
		{"Meter", predecodePrimitiveResultAux("Meter")},
		{"pkg.Box<i64>", predecodePrimitiveResultAux("pkg.Box<i64>")},
		{"", predecodePrimitiveResultAux("")},
	}
	auxes := []uint32{
		0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10,
		semanticabi.CellAuxIndirect,
		semanticabi.CellAuxIndirect | 3,
		semanticabi.CellAuxIndirect | 4,
		semanticabi.CellAuxIndirect | 10,
		^uint32(0),
	}
	var cases, skipped, fallback uint64
	for _, result := range resultCases {
		for _, predecoded := range []bool{false, true} {
			for _, leftAux := range auxes {
				for _, rightAux := range auxes {
					want := eagerResultFallbackModel(
						result.name, result.prepared, predecoded,
						leftAux, rightAux,
					)
					got, promoted := lazyResultFallbackModel(
						result.name, result.prepared, predecoded,
						leftAux, rightAux,
					)
					if got != want || integerKind(got) != integerKind(want) {
						t.Fatalf(
							"name=%q prepared=%+v predecoded=%t left=%#x right=%#x got=%#x want=%#x",
							result.name, result.prepared, predecoded,
							leftAux, rightAux, got, want,
						)
					}
					wantPromoted := !predecoded || !result.prepared.known
					if promoted != wantPromoted {
						t.Fatalf(
							"name=%q prepared=%+v predecoded=%t promoted=%t want=%t",
							result.name, result.prepared, predecoded,
							promoted, wantPromoted,
						)
					}
					cases++
					if promoted {
						fallback++
					} else {
						skipped++
					}
				}
			}
		}
	}
	if cases != 10_240 || skipped != 3_840 || fallback != 6_400 {
		t.Fatalf("cases=%d skipped=%d fallback=%d", cases, skipped, fallback)
	}

	known := predecodePrimitiveResultAux("u128")
	unknown := predecodePrimitiveResultAux("dynamic")
	knownAllocs := testing.AllocsPerRun(10_000, func() {
		lazyResultFallbackSink, lazyResultFallbackPromotedSink =
			lazyResultFallbackModel(
				"", known, true, semanticabi.CellAuxIndirect|3,
				semanticabi.CellAuxIndirect|10,
			)
	})
	unknownAllocs := testing.AllocsPerRun(10_000, func() {
		lazyResultFallbackSink, lazyResultFallbackPromotedSink =
			lazyResultFallbackModel(
				"", unknown, true, semanticabi.CellAuxIndirect|3,
				semanticabi.CellAuxIndirect|10,
			)
	})
	if knownAllocs != 0 || unknownAllocs != 0 {
		t.Fatalf("known allocations=%f unknown allocations=%f",
			knownAllocs, unknownAllocs)
	}
}

func TestLazyResultFallbackCapturedInventory(t *testing.T) {
	data, applications := loadLazyResultFallbackInventory(t)
	wantDigest := "9536e18a25066014749781d4f3bfc6a69d3a554aeba6a5e4556b4790fe54d0ad"
	digest := sha256.Sum256(data)
	if got := hex.EncodeToString(digest[:]); got != wantDigest {
		t.Fatalf("inventory sha256=%s, want %s", got, wantDigest)
	}

	var rows int
	var total, known, unknown, small, mixed, wide uint64
	material := 0
	for _, application := range applications {
		var applicationTotal, applicationKnown uint64
		for _, row := range application.Rows {
			if got := promoteIntegerAux(row.LeftAux, row.RightAux); got != row.FallbackAux {
				t.Fatalf("%s promote(%#x,%#x)=%#x, captured %#x",
					application.Application, row.LeftAux, row.RightAux,
					got, row.FallbackAux)
			}
			prepared := primitiveResultAux{
				aux: row.ResultAux, known: row.PreparedKnown,
			}
			want := eagerResultFallbackModel(
				"", prepared, true, row.LeftAux, row.RightAux,
			)
			got, promoted := lazyResultFallbackModel(
				"", prepared, true, row.LeftAux, row.RightAux,
			)
			if got != want || promoted == row.PreparedKnown {
				t.Fatalf("%s row=%+v got=%#x want=%#x promoted=%t",
					application.Application, row, got, want, promoted)
			}
			rows++
			total += row.Count
			applicationTotal += row.Count
			if row.PreparedKnown {
				known += row.Count
				applicationKnown += row.Count
			} else {
				unknown += row.Count
			}
			switch row.Carrier {
			case "small":
				small += row.Count
			case "mixed":
				mixed += row.Count
			case "wide":
				wide += row.Count
			default:
				t.Fatalf("%s unknown carrier %q",
					application.Application, row.Carrier)
			}
		}
		if applicationKnown >= 100_000 {
			material++
		}
		t.Logf("application=%s calls=%d known=%d fallback=%d",
			application.Application, applicationTotal, applicationKnown,
			applicationTotal-applicationKnown)
	}
	if len(applications) != 12 || rows != 44 || total != 29_586_153 ||
		known != 5_987_955 || unknown != 23_598_198 || material != 7 ||
		small != 21_039_412 || mixed != 3_662_889 || wide != 4_883_852 {
		t.Fatalf(
			"applications=%d rows=%d total=%d known=%d unknown=%d material=%d carriers=%d/%d/%d",
			len(applications), rows, total, known, unknown, material,
			small, mixed, wide,
		)
	}
}

func TestLazyResultFallbackAdmissionExcludesComparisonsAndStaticDispatch(t *testing.T) {
	for _, operator := range []string{"<", "<=", ">", ">=", "==", "!="} {
		if lazyResultFallbackEligible(operator, semanticabi.NoIndex) {
			t.Fatalf("comparison %q admitted", operator)
		}
	}
	for _, operator := range []string{"+", "-", "*", "//", "%", "&", "|", "^", "<<", ">>"} {
		if !lazyResultFallbackEligible(operator, semanticabi.NoIndex) {
			t.Fatalf("ordinary integer operator %q excluded", operator)
		}
		if lazyResultFallbackEligible(operator, 0) {
			t.Fatalf("static-dispatch operator %q admitted", operator)
		}
	}

	// Arithmetic and error branches execute after result-kind selection in
	// both small and wide routines. Equal eager/lazy kinds therefore preserve
	// those branches without moving their error boundary.
	for _, current := range []struct {
		result primitiveResultAux
		left   uint32
		right  uint32
	}{
		{predecodePrimitiveResultAux("i64"), 4, 4},
		{predecodePrimitiveResultAux("u128"), 10, 10},
		{predecodePrimitiveResultAux("dynamic"), 3, 4},
	} {
		want := eagerResultFallbackModel("", current.result, true,
			current.left, current.right)
		got, _ := lazyResultFallbackModel("", current.result, true,
			current.left, current.right)
		if got != want || integerKind(got) != integerKind(want) {
			t.Fatalf("error-path kind got=%+v want=%+v",
				integerKind(got), integerKind(want))
		}
	}
}

func TestLazyResultFallbackMeasuresMaterialCapturedApplications(t *testing.T) {
	_, applications := loadLazyResultFallbackInventory(t)
	measured := 0
	var currentTotal, lazyTotal float64
	for _, application := range applications {
		var known uint64
		for _, row := range application.Rows {
			if row.PreparedKnown {
				known += row.Count
			}
		}
		if known < 100_000 {
			continue
		}
		current, lazy := measureLazyResultFallback(application)
		if lazy >= current {
			t.Fatalf("%s current=%.3f ns/op lazy=%.3f ns/op",
				application.Application, current, lazy)
		}
		t.Logf("application=%s current_ns_op=%.3f lazy_ns_op=%.3f speedup=%.4fx",
			application.Application, current, lazy, current/lazy)
		currentTotal += current
		lazyTotal += lazy
		measured++
	}
	if measured != 7 || lazyTotal >= currentTotal {
		t.Fatalf("measured=%d current_total=%.3f lazy_total=%.3f",
			measured, currentTotal, lazyTotal)
	}
}

func lazyResultFallbackEligible(operator string, dispatch uint32) bool {
	return dispatch == semanticabi.NoIndex && !isComparison(operator)
}

func loadLazyResultFallbackInventory(
	t *testing.T,
) ([]byte, []lazyResultFallbackApplication) {
	t.Helper()
	data, err := os.ReadFile("testdata/lazy_result_fallback_inventory.json")
	if err != nil {
		t.Fatal(err)
	}
	var applications []lazyResultFallbackApplication
	if err := json.Unmarshal(data, &applications); err != nil {
		t.Fatal(err)
	}
	return data, applications
}

func measureLazyResultFallback(
	application lazyResultFallbackApplication,
) (float64, float64) {
	const targetCalls uint64 = 1_000_000
	const samples = 9
	var total uint64
	for _, row := range application.Rows {
		total += row.Count
	}
	scale := (total + targetCalls - 1) / targetCalls
	if scale == 0 {
		scale = 1
	}
	var calls uint64
	for _, row := range application.Rows {
		calls += row.Count / scale
	}
	currentSamples := make([]float64, samples)
	lazySamples := make([]float64, samples)
	measureCurrent := func() float64 {
		started := time.Now()
		for _, row := range application.Rows {
			prepared := primitiveResultAux{
				aux: row.ResultAux, known: row.PreparedKnown,
			}
			for count := uint64(0); count < row.Count/scale; count++ {
				lazyResultFallbackSink = eagerResultFallbackModel(
					"", prepared, true, row.LeftAux, row.RightAux,
				)
			}
		}
		return float64(time.Since(started).Nanoseconds()) / float64(calls)
	}
	measureLazy := func() float64 {
		started := time.Now()
		for _, row := range application.Rows {
			prepared := primitiveResultAux{
				aux: row.ResultAux, known: row.PreparedKnown,
			}
			for count := uint64(0); count < row.Count/scale; count++ {
				lazyResultFallbackSink, lazyResultFallbackPromotedSink =
					lazyResultFallbackModel(
						"", prepared, true, row.LeftAux, row.RightAux,
					)
			}
		}
		return float64(time.Since(started).Nanoseconds()) / float64(calls)
	}
	for sample := 0; sample < samples; sample++ {
		if sample%2 == 0 {
			currentSamples[sample] = measureCurrent()
			lazySamples[sample] = measureLazy()
		} else {
			lazySamples[sample] = measureLazy()
			currentSamples[sample] = measureCurrent()
		}
	}
	sort.Float64s(currentSamples)
	sort.Float64s(lazySamples)
	return currentSamples[samples/2], lazySamples[samples/2]
}
