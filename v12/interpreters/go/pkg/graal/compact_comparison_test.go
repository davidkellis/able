package graal

import "testing"

func TestCompactComparisonSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/06_99_compact_comparisons/main.able", "10\ntrue\ntrue\ntrue\ntrue\n7\n11\n")
}

func TestCompactComparisonDynamicSource(t *testing.T) {
	source := `fn main(){p:=dyn.def_package("compact.dynamic")or{e=>raise e}
p.def("fn run(n:i32)->i32{i:=0;total:=0;while i<n{total+=i;i+=1};total}")or{e=>raise e}
dynimport compact.dynamic.{run};print(run(5))}`
	runScopedSource(t, source, "10\n", false)
}
