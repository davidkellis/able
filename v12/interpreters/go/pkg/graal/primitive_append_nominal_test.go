package graal

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestPrimitiveAppendKeepsNonprimitiveSourceSemantics(t *testing.T) {
	source := genericPrimitiveAppendLoop() + `
struct Cell {n:i64}
struct Problem;
impl Error for Problem {fn message(self:Self)->String {"problem"} fn cause(self:Self)->?Error {nil}}
type Mixed = i64 | bool
fn main()->void {
 nullable:Array ?i64:=[];nullable_source:Array ?i64:=[nil,7_i64,nil,9_i64];pour(nullable,nullable_source);print(nullable)
 cells:Array Cell:=[];item:=Cell{n:7_i64};cell_source:Array Cell:=[item];pour(cells,cell_source);item.n=11_i64;print(cells)
 units:Array void:=[];unit_source:Array void:=[void,void];pour(units,unit_source);print(units)
 errors:Array Error:=[];error_source:Array Error:=[Problem{}];pour(errors,error_source);print(errors)
 wide:Array u128:=[];wide_source:Array u128:=[340282366920938463463374607431768211455_u128,0_u128];pour(wide,wide_source);print(wide)
 mixed:Array Mixed:=[];mixed_source:Array Mixed:=[false,7_i64];pour(mixed,mixed_source);print(mixed)
}`
	jar := compileJar(t, "append_nonprimitive.able", source)
	want := "[7, 9]\n[Cell { n: 11 }]\n[void, void]\n[problem]\n[340282366920938463463374607431768211455, 0]\n[false, 7]\n"
	if got := runJar(t, graalJava(t), jar); got != want {
		t.Fatalf("nominal/nullable copy: got %q, want %q", got, want)
	}
	dump, err := exec.Command(filepath.Join(filepath.Dir(graalJava(t)), "javap"), "-c", "-p", "-classpath", jar, "able.prog.Program").CombinedOutput()
	if err != nil || strings.Contains(string(dump), "java/lang/System.arraycopy") {
		t.Fatalf("nonprimitive source loop bypassed: %v\n%s", err, dump)
	}
}
