package graal

import (
	"fmt"
	"testing"
)

func TestDynamicFieldReceiverChangesAfterRepeatedReads(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	body := `struct Left {value:i64};struct Right {value:i64}
fn read(h:i64)->i64 {__able_channel_receive(h).value}
fn safe(h:i64)->?i64 {__able_channel_receive(h)?.value}
fn run()->void {
 h:=__able_channel_new(1);left:=Left {value:3};right:=Right {value:7}
 i:=0_i64;total:=0_i64
 while i < 30000 {
  if i%2==0 {__able_channel_send(h,left)} else {__able_channel_send(h,right)}
  total+=read(h);i+=1
 }
 print(total)
 __able_channel_send(h,"invalid")
 do {print(read(h))} rescue {case err=>print(err.message())}
 __able_channel_send(h,nil)
 do {print(read(h))} rescue {case err=>print(err.message())}
 __able_channel_send(h,"invalid")
 do {print(safe(h))} rescue {case err=>print(err.message())}
 __able_channel_send(h,nil);print(safe(h)==nil)
 left.value=11;__able_channel_send(h,left);print(read(h))
 __able_channel_close(h)
}`
	source := fmt.Sprintf(`fn main(){p:=dyn.def_package("field.receiver.changes")!;p.def(%q)!;dynimport field.receiver.changes.{run};run()}`, body)
	want := "150000\nfield access requires a struct\nfield access requires a struct\nfield access requires a struct\ntrue\n11\n"
	if got := runJar(t, graalJava(t), compileJar(t, "field_receiver_changes.able", source)); got != want {
		t.Fatalf("receiver changes: got %q, want %q", got, want)
	}
}
