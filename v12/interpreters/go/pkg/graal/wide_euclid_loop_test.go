package graal

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWideEuclidLoopSharedFixture(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/06_03_wide_euclidean_loops/main.able",
		"21\n21\n-3\n1\n1\n-170141183460469231731687303715884105728\n1\n1\n21\n28\n-1\n")
}

func TestWideEuclidLoopAgainstIndependentOracle(t *testing.T) {
	openJars(t)
	var source strings.Builder
	for _, item := range []struct{ name, typ, result string }{
		{"euclid_s", "i128", "x"}, {"euclid_u", "u128", "x"},
		{"final_y_s", "i128", "y"}, {"final_y_u", "u128", "y"},
	} {
		source.WriteString("fn " + item.name + "(a:" + item.typ + ",b:" + item.typ + ")->" + item.typ + ` {
 x:=a;y:=b
 loop {if y==0 {break};r:=x%y;x=y;y=r}
 ` + item.result + "\n}\n")
	}
	source.WriteString(`fn consume(prefix:i64,value:void)->i64 {prefix}
fn prefix(a:i128,b:i128)->i64 {
 x:=a;y:=b
 value:=consume(7_i64,loop{if y==0 {break};r:=x%y;x=y;y=r})
 value+(x as i64)
}
fn captured(a:i128,b:i128)->i128 {
 x:=a;y:=b;read:=fn(){x}
 loop{if y==0 {break};r:=x%y;x=y;y=r}
 read()
}
fn main(){}`)
	java := graalJava(t)
	jar := compileJar(t, "wide_euclid_loop.able", source.String())
	dir := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(filepath.Dir(java), "javac"), "--release", "21", "-cp", jar, "-d", dir, "testdata/WideEuclidOracle.java")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("compile Euclidean oracle: %v\n%s", err, output)
	}
	cmd = exec.CommandContext(ctx, java, "-cp", jar+string(os.PathListSeparator)+dir, "able.prog.WideEuclidOracle")
	output, err := cmd.CombinedOutput()
	if err != nil || !strings.HasPrefix(string(output), "wide Euclidean oracle passed ") {
		t.Fatalf("Euclidean loop: %v\n%s", err, output)
	}
	t.Log(strings.TrimSpace(string(output)))
}
