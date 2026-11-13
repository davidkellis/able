package bridge

import (
	"fmt"
	"math"
	"strconv"

	"able/interpreter-go/pkg/runtime"
)

// stringifyPrimitive preserves the language's scalar display semantics in
// standalone binaries, where the generated program deliberately has no
// interpreter available for the general Stringify fallback.
func stringifyPrimitive(value runtime.Value) (string, bool) {
	switch typed := value.(type) {
	case runtime.StringValue:
		return typed.Val, true
	case runtime.BoolValue:
		return strconv.FormatBool(typed.Val), true
	case runtime.CharValue:
		return string(typed.Val), true
	case runtime.IntegerValue:
		return typed.String(), true
	case runtime.FloatValue:
		return FormatFloatDisplay(typed.Val, 'g', 64), true
	case runtime.NilValue:
		return "nil", true
	default:
		return "", false
	}
}

// FormatFloatDisplay prints non-finite floats as inf, -inf and NaN (spec
// print rules); finite values use strconv with the given format and bits.
func FormatFloatDisplay(value float64, format byte, bits int) string {
	switch {
	case math.IsNaN(value):
		return "NaN"
	case math.IsInf(value, 1):
		return "inf"
	case math.IsInf(value, -1):
		return "-inf"
	}
	if format == 'g' {
		return fmt.Sprintf("%g", value)
	}
	return strconv.FormatFloat(value, format, -1, bits)
}
