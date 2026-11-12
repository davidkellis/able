package graal

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestAffineScalarArrayValuesAndOrderedStores(t *testing.T) {
	source := `fn pick(n:i64,i:i64)->i64 {
 xs: Array i64 := [n+2,n+5,n+8,n+11]
 n = n + 100;
 (xs[i] or {err=>raise err})
}
fn store(n:i64,i:i64,j:i64)->i64 {
 xs: Array i64 := [n,n+3,n+6,n+9]
 xs[i] = n + 100
 xs[0] = (xs[2] or {err=>raise err}) + 1;
 (xs[j] or {err=>raise err})
}
fn unsigned(n:u64,i:i64)->u64 {xs := [n,n+1_u64,n+2_u64];(xs[i] or {err=>raise err})}
fn descending(i:i64)->i64 {xs: Array i64 := [11,8,5,2];(xs[i] or {err=>raise err})}
fn repeated(i:i64)->i64 {xs: Array i64 := [-7,-7,-7,-7];(xs[i] or {err=>raise err})}
fn main() {
`
	var calls, want strings.Builder
	for n := -5; n <= 5; n++ {
		for i := 0; i < 4; i++ {
			fmt.Fprintf(&calls, " print(pick(%d_i64,%d_i64))\n", n, i)
			fmt.Fprintln(&want, n+2+3*i)
			for j := 0; j < 4; j++ {
				values := []int{n, n + 3, n + 6, n + 9}
				values[i] = n + 100
				values[0] = values[2] + 1
				fmt.Fprintf(&calls, " print(store(%d_i64,%d_i64,%d_i64))\n", n, i, j)
				fmt.Fprintln(&want, values[j])
			}
		}
	}
	for i := 0; i < 3; i++ {
		fmt.Fprintf(&calls, " print(unsigned(9223372036854775807_u64,%d_i64))\n", i)
		fmt.Fprintln(&want, uint64(9223372036854775807)+uint64(i))
		fmt.Fprintf(&calls, " print(unsigned(18446744073709551613_u64,%d_i64))\n", i)
		fmt.Fprintln(&want, ^uint64(0)-2+uint64(i))
	}
	for i := 0; i < 4; i++ {
		fmt.Fprintf(&calls, " print(descending(%d_i64));print(repeated(%d_i64))\n", i, i)
		fmt.Fprintln(&want, 11-3*i)
		fmt.Fprintln(&want, -7)
	}
	source += calls.String() + "}\n"
	if got := runJar(t, graalJava(t), compileJar(t, "affine_values.able", source)); got != want.String() {
		t.Fatalf("affine values: got %q, want %q", got, want.String())
	}
}

func TestAffineScalarArrayChecksAndFallbacks(t *testing.T) {
	source := `fn event(n:i64)->i64 {print(n);n}
fn read(n:i64,i:i64)->i64 {xs: Array i64 := [n,n+1,n+2];(xs[i] or {err=>raise err})}
fn ordered(i:i64)->i64 {xs: Array i64 := [7,9,11];((xs[event(i)] = event(99)) or {err=>raise err});(xs[2] or {err=>raise err})}
fn conditional(flag:bool)->i64 {xs: Array i64 := [2,4,6];if flag {xs[0]=9};(xs[0] or {err=>raise err})}
fn loop_store()->i64 {xs: Array i64 := [2,4,6];for i in 0...3 {xs[i]=i+10};(xs[0] or {err=>raise err})+(xs[2] or {err=>raise err})}
fn nested()->i64 {xs: Array i64 := [2,4,6];xs[0]=((xs[1]=13) or {err=>raise err});(xs[0] or {err=>raise err})+(xs[1] or {err=>raise err})}
fn captured()->i64 {n:=2_i64;read:=fn()->i64 {n};xs: Array i64 := [n,n+1,n+2];n=100;(xs[2] or {err=>raise err})+read()}
fn main() {
 print(read(9223372036854775807_i64,0_i64) rescue {case OverflowError {}=>-10_i64})
 print(read(0_i64,-1_i64) rescue {case e:IndexError=>e.index as i64})
 print(read(0_i64,4294967296_i64) rescue {case e:IndexError=>e.index as i64})
 print(ordered(2_i64))
 print(ordered(9_i64) rescue {case e:IndexError=>e.index as i64})
 print(conditional(true));print(conditional(false));print(loop_store());print(nested());print(captured())
}`
	want := "-10\n-1\n4294967296\n99\n2\n99\n99\n9\n9\n9\n2\n22\n26\n104\n"
	if got := runJar(t, graalJava(t), compileJar(t, "affine_checks.able", source)); got != want {
		t.Fatalf("affine checks: got %q, want %q", got, want)
	}
}

func TestAffineScalarArrayAvoidsIndexedSelectionTree(t *testing.T) {
	source := `fn pick(n:i64,index:i64)->i64 {
 xs: Array i64 := [n,n+1,n+2,n+3,n+4,n+5,n+6,n+7,n+8,n+9,n+10,n+11,n+12,n+13,n+14,n+15,n+16]
 xs[index]=n+100;
 (xs[(index+1)%17] or {err=>raise err})+(xs[index] or {err=>raise err})
}
fn main() {print(pick(7_i64,16_i64))}`
	jar, java := compileJar(t, "affine_selection.able", source), graalJava(t)
	if got := runJar(t, java, jar); got != "114\n" {
		t.Fatalf("affine selection: %q", got)
	}
	body, err := exec.Command(filepath.Join(filepath.Dir(java), "javap"), "-c", "-p", "-classpath", jar, "able.prog.Program").CombinedOutput()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), "tableswitch") || strings.Contains(string(body), "able/prog/Array") {
		t.Fatalf("affine array retained indexed selection/storage: %s", body)
	}
}
