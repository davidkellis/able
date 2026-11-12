package graal

import "testing"

func TestKernelArrayNullableGaps(t *testing.T) {
	source := `import able.kernel.{Array}
type Maybe = ?String
union Choice = nil | String | i64
type ResultOption = !(?String)
fn main(){
 texts:Array ?String:=Array.with_capacity(0);texts.write_slot(2,"text");print(texts.read_slot(0)==nil);print(texts.read_slot(2))
 aliases:Array Maybe:=Array.with_capacity(0);aliases.write_slot(3,"alias");print(aliases.read_slot(1)==nil);print(aliases.read_slot(3))
 choices:Array Choice:=Array.with_capacity(0);choices.write_slot(2,"choice");print(choices.read_slot(0)==nil);print(choices.read_slot(2))
 results:Array ResultOption:=Array.with_capacity(0);results.write_slot(2,"result");print(results.read_slot(1)==nil);print(results.read_slot(2))
}`
	runScopedSource(t, source, "true\ntext\ntrue\nalias\ntrue\nchoice\ntrue\nresult\n", false)
}

func TestKernelArrayNullableGapsSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/13_44_kernel_nullable_array_gaps/main.able", "true\ntext\ntrue\nalias\ntrue\nchoice\ntrue\nresult\ntrue\ndone\n"+"true\ntrue\ntrue\ntrue\ntrue\ntrue\ntrue\ntrue\n")
}

func TestKernelArrayNilResultSpellings(t *testing.T) {
	source := `import able.kernel.{Array}
type ResultNil = !nil
type OptionError = ?Error
type ErrorOrNil = Error | nil
union NilChoice = !nil | String
fn main(){
 a:Array ResultNil:=Array.with_capacity(0);a.write_slot(2,nil);print(a.read_slot(0)==nil);print(a.read_slot(2)==nil)
 b:Array OptionError:=Array.with_capacity(0);b.write_slot(2,nil);print(b.read_slot(0)==nil);print(b.read_slot(2)==nil)
 c:Array ErrorOrNil:=Array.with_capacity(0);c.write_slot(2,nil);print(c.read_slot(0)==nil);print(c.read_slot(2)==nil)
 d:Array NilChoice:=Array.with_capacity(0);d.write_slot(2,nil);print(d.read_slot(0)==nil);print(d.read_slot(2)==nil)
}`
	runScopedSource(t, source, "true\ntrue\ntrue\ntrue\ntrue\ntrue\ntrue\ntrue\n", false)
}
