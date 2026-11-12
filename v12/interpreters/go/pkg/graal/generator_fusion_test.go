package graal

import "testing"

func TestGeneratorForFusionPreservesDemandAndCaptureOrder(t *testing.T) {
	source := `fn main(){source:=3_i64;total:=0_i64
 values:=Iterator i64 {gen=>local:=source;gen.yield(local);local+=1_i64;gen.yield(local);gen.yield(source)}
 print("created");source=10_i64
 for value in values {print(value);source+=value;total+=value}
 print(source);print(total)
 empty:=Iterator i64 {gen=>print("empty");return}
 for _ in empty {print("unreachable")}
 ignored:=Iterator String {gen=>gen.yield("one");print("resumed");gen.yield("two")}
 for _ in ignored {print("visit")}
 shared:=Iterator i64 {gen=>gen.yield(7_i64);gen.yield(8_i64)}
 alias:=shared
 for value in shared {print(value);break}
 print(alias.next())
}`
	want := "created\n10\n11\n31\n62\n52\nempty\nvisit\nresumed\nvisit\n7\n[iterator_end]\n"
	if got := runJar(t, graalJava(t), compileJar(t, "generator_fusion.able", source)); got != want {
		t.Fatalf("generator fusion: %q, want %q", got, want)
	}
}
