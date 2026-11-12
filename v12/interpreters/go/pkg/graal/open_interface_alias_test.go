package graal

import (
	"context"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// Exercise both sides of the alias guard after specializing the adapter on an
// aliased nominal snapshot. A distinct saved view must still reach its payload.
func TestOpenInterfacePatternReferenceAlias(t *testing.T) {
	java := graalJava(t)
	source := `interface Read {fn read(self:Self)->i64}
struct Cell {value:i64}
struct Missing {}
impl Read for Cell {fn read(self:Self)->i64{self.value}}
fn make(value:Cell)->Read{value}
fn main(){h:=__able_channel_new(1);__able_channel_send(h,Cell{value:7_i64});x:=__able_channel_receive(h);__able_channel_close(h);x match{case r:Read=>print(r.read()),case _=>print("missing")}}`
	jar := compileJar(t, "interface_alias.able", source)
	classes := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, filepath.Join(filepath.Dir(java), "javac"), "--release", "21", "-cp", jar, "-d", classes, filepath.Join("testdata", "InterfaceAliasCheck.java"))
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("javac: %v\n%s", err, output)
	}
	command = exec.CommandContext(ctx, java, "-Xverify:all", "-Xbatch", "-XX:ActiveProcessorCount=1", "-cp", jar+string(filepath.ListSeparator)+classes, "InterfaceAliasCheck", jar)
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("alias control: %v\n%s", err, output)
	}
	if got, want := string(output), "7\n7\n7\n7\n7\n7\n7\nabsent\nabsent\n11\n"; got != want {
		t.Fatalf("output %q, want %q", got, want)
	}
}
