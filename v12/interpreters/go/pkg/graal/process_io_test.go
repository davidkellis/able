package graal

import "testing"

func TestProcessIOBytesEOFAndClosedIdentity(t *testing.T) {
	source := `prelude java {import java.io.*;
final class IOTest {
 static final ByteArrayOutputStream output=new ByteArrayOutputStream();
 static class Input extends ByteArrayInputStream {
  Input(){super(new byte[]{(byte)255,0,65});}
  public boolean equals(Object other){return true;}
  public int hashCode(){return 0;}
 }
}}
extern java fn input()->IoHandle {return new IOTest.Input();}
extern java fn output()->IoHandle {return IOTest.output;}
extern java fn read(h:IoHandle,n:i32)->!(?Array u8) {
 try{return ProcessIO.read(h,n);}catch(Exception e){throw host_error(ProcessState.encodeFailure(e));}
}
extern java fn write(h:IoHandle,b:Array u8)->!i32 {
 try{return ProcessIO.write(h,b);}catch(Exception e){throw host_error(ProcessState.encodeFailure(e));}
}
extern java fn close(h:IoHandle)->!void {
 try{ProcessIO.close(h);}catch(Exception e){throw host_error(ProcessState.encodeFailure(e));}
}
extern java fn flush(h:IoHandle)->!void {ProcessIO.flush(h);}
extern java fn bytes()->Array u8 {byte[] b=IOTest.output.toByteArray();short[] r=new short[b.length];for(int i=0;i<b.length;i++)r[i]=(short)(b[i]&255);return r;}
fn take(h:IoHandle,n:i32)->Array u8 {
 read(h,n) match {case data:Array u8=>data,case _=>{raise "read failed"}}
}
fn main() {
 h:=input();other:=input()
 zero:=take(h,0);print(zero.len())
 data:=take(h,3);print(data[0]);print(data[1]);print(data[2])
 print(read(h,3)==nil)
 out:=output();print(write(out,data));flush(out)
 copy:=bytes();print(copy[0]);print(copy[1]);print(copy[2])
 close(h)
 read(h,1) match {case e:Error=>print(e.message()),case _=>print("wrong")}
 close(h) match {case e:Error=>print(e.message()),case _=>print("wrong")}
 print(take(h,0).len());print(write(h,[]))
 print(take(other,1)[0])
}`
	want := "0\n255\n0\n65\ntrue\n3\n255\n0\n65\nClosed\nClosed\nClosed\nClosed\n0\n0\n255\n"
	if got := runJar(t, graalJava(t), compileJar(t, "process_io.able", source)); got != want {
		t.Fatalf("IO: %q, want %q", got, want)
	}
}
