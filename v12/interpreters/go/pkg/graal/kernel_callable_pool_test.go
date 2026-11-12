package graal

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func kernelPoolProgram(t *testing.T, source string, dynamic bool) ([]byte, error) {
	t.Helper()
	if dynamic {
		t.Setenv("ABLEGRAAL", buildAblegraal(t))
		quoted, _ := json.Marshal(strings.Replace(source, "fn main()", "fn run()", 1))
		source = `fn main(){p:=dyn.def_package("pool.kernel")!;p.def(` + string(quoted) + `)!;dynimport pool.kernel.{run};run()}`
	}
	root := t.TempDir()
	entry := filepath.Join(root, "main.able")
	if err := os.WriteFile(entry, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	return compileFile(entry)
}

func TestKernelCallablePoolSelectionAndDelegation(t *testing.T) {
	cases := []callbackUsageCase{
		{"native", `import able.kernel.{Array}
fn main(){a:Array i64:=[];a.push(1_i64);bound:=a.push;bound(2_i64);update:=a.write_slot(0);update(3_i64)
f:=spawn a.push(4_i64);f.value()!;g:=spawn a.write_slot(1);write:=g.value()!;write(5_i64)
b:?Array i64:=a;h:=spawn b?.push(6_i64);print(h.value()! ==void);print(a.size());print(a.read_slot(0));print(a.read_slot(1))}`, "true\n4\n3\n5\n"},
		{"concrete_ufcs", `import able.kernel.{Array}
fn push(a:Array i64,value:i64)->void{print("ufcs")}
fn main(){a:Array i64:=[];a.push(1_i64);f:=spawn a.push(2_i64);f.value()!;print(a.size())}`, "ufcs\nufcs\n0\n"},
		{"incompatible_ufcs", `import able.kernel.{Array}
fn push(a:Array i64,value:String)->void{print(value)}
fn main(){a:Array i64:=[];a.push(1_i64);f:=spawn a.push("ufcs");f.value()!;print(a.size())}`, "ufcs\n1\n"},
		{"interface_tie", `import able.kernel.{Array}
interface Put T{fn push(self:Self,value:T)->void}
impl<T> Put T for Array T{fn push(self:Self,value:T)->void{print("interface")}}
fn main(){a:Array i64:=[];a.push(1_i64);view:Put i64:=a;view.push(7_i64);f:=spawn a.push(2_i64);f.value()!;print(a.size())}`, "interface\n2\n"},
		{"callback_forwarding", `import able.kernel.{Array}
fn install(a:Array(i64->i64),callback)->void{a.push(callback)}
fn main(){a:Array(i64->i64):=[];install(a,fn(n){n+5_i64});callback:=a.read_slot(0);print(callback(7_i64))}`, "12\n"},
		{"export_alias", `import able.kernel.{Array,push::append}
fn push<T>(a:Array T,value:T)->void{print("wrong")}
fn main(){a:Array i64:=[];append(a,1_i64);f:=spawn append(a,2_i64);f.value()!;print(a.size())}`, "2\n"},
		{"local_ufcs", `import able.kernel.{Array}
fn main(){label:="local";push:=fn(a:Array i64,n:i64)->void{print(label)};a:Array i64:=[];a.push(1_i64);f:=spawn a.push(2_i64);f.value()!;print(a.size())}`, "local\nlocal\n0\n"},
	}
	for _, tc := range cases {
		for _, dynamic := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/dynamic=%t", tc.name, dynamic), func(t *testing.T) {
				body, err := kernelPoolProgram(t, tc.source, dynamic)
				if err != nil {
					t.Fatal(err)
				}
				jar := filepath.Join(t.TempDir(), "pool.jar")
				if err := os.WriteFile(jar, body, 0600); err != nil {
					t.Fatal(err)
				}
				if got := runJar(t, graalJava(t), jar); got != tc.want {
					t.Fatalf("output %q, want %q", got, tc.want)
				}
			})
		}
	}
}

// A free function named at the call site wins the kernel method set's equally
// specific method (§9.4 step 3).
func TestKernelCallablePoolPrefersNamedUFCS(t *testing.T) {
	for _, expression := range []string{"a.push(7_i64)", "f:=spawn a.push(7_i64);f.value()!", "g:=a.push;g(7_i64)", "a.write_slot(0,9_i64)", "f:=spawn a.write_slot(0,9_i64);f.value()!"} {
		t.Run(expression, func(t *testing.T) {
			source := `import able.kernel.{Array}
fn push<T>(a:Array T,value:T)->void{print("free push")}
fn write_slot<T>(a:Array T,index:i32,value:T)->void{print("free write")}
fn main(){a:Array i64:=[1_i64];` + expression + `;print(a.size());print(a.read_slot(0))}`
			want := "free push\n1\n1\n"
			if strings.Contains(expression, "write_slot") {
				want = "free write\n1\n1\n"
			}
			body, err := kernelPoolProgram(t, source, false)
			if err != nil {
				t.Fatal(err)
			}
			jar := filepath.Join(t.TempDir(), "pool.jar")
			if err := os.WriteFile(jar, body, 0600); err != nil {
				t.Fatal(err)
			}
			if got := runJar(t, graalJava(t), jar); got != want {
				t.Fatalf("output %q, want %q", got, want)
			}
			t.Run("dynamic", func(t *testing.T) {
				t.Setenv("ABLEGRAAL", buildAblegraal(t))
				quoted, _ := json.Marshal(strings.Replace(source, "fn main()", "fn run()", 1))
				outer := `fn main(){p:=dyn.def_package("pool.named")!;p.def(` + string(quoted) + `)or{e=>raise e};dynimport pool.named.{run};run()}`
				if got := runJar(t, graalJava(t), compileJar(t, "kernel_pool_named.able", outer)); got != want {
					t.Fatalf("dynamic output %q, want %q", got, want)
				}
			})
		})
	}
}
