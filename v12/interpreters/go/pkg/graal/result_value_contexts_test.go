package graal

import (
	"strings"
	"testing"
)

func TestResultValueContexts(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/11_02_result_value_contexts/main.able", "value 7\nproblem\nvalue 11\nvalue 13\nFuture failed: boom\nresult\nvalue 7\n")
	for _, source := range []string{
		`fn accept(value:!i32)->bool {true};fn main(){task:=spawn {"wrong"};print(accept(task.value()))}`,
		`struct UnimplementedError {};fn accept(value:!i32)->bool {true};fn main(){print(accept(UnimplementedError {}))}`,
		`struct UnimplementedError {};fn bad()->!i32 {UnimplementedError {}};fn main(){print("before");print(bad())}`,
		`struct UnimplementedError {};fn bad()->!i32 {return UnimplementedError {}};fn main(){print("before");print(bad())}`,
	} {
		if _, err := compileSource("result_value_context_invalid.able", []byte(source)); err == nil || strings.Contains(err.Error(), "panic") {
			t.Fatalf("invalid Result success/Error argument: %v", err)
		}
	}
}
