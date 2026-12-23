package graal

import (
	"os"
	"path/filepath"
	"testing"
)

func TestProcessIONonseekableChannelsAndZeroRead(t *testing.T) {
	source := `prelude java {
final class ChannelsTest {
 static final class Input implements java.nio.channels.ReadableByteChannel {
  boolean open=true;int calls;
  public boolean isOpen(){return open;}
  public void close(){open=false;}
  public int read(java.nio.ByteBuffer bytes) throws java.io.IOException {
   if(!open)throw new java.nio.channels.ClosedChannelException();
   if(calls++==0)return 0;
   if(calls>2)return -1;
   bytes.put((byte)255).put((byte)0);return 2;
  }
 }
 static final class Output implements java.nio.channels.WritableByteChannel {
  boolean open=true;final java.io.ByteArrayOutputStream bytes=new java.io.ByteArrayOutputStream();
  public boolean isOpen(){return open;}
  public void close(){open=false;}
  public int write(java.nio.ByteBuffer data) throws java.io.IOException {
   if(!open)throw new java.nio.channels.ClosedChannelException();
   int count=Math.min(1,data.remaining());
   for(int i=0;i<count;i++)bytes.write(data.get());return count;
  }
 }
 static final Input input=new Input();static final Output output=new Output();
}}
extern java fn input()->IoHandle {return ChannelsTest.input;}
extern java fn output()->IoHandle {return ChannelsTest.output;}
extern java fn read(h:IoHandle,n:i32)->!(?Array u8) {return ProcessIO.read(h,n);}
extern java fn write(h:IoHandle,b:Array u8)->!i32 {return ProcessIO.write(h,b);}
extern java fn close(h:IoHandle)->!void {ProcessIO.close(h);}
extern java fn written()->i32 {return ChannelsTest.output.bytes.toByteArray()[0]&255;}
fn main()->void {
 h:=input();other:=input();out:=output()
 print(h==other)
 first:=read(h,2) or {err=>raise err};print(first.len())
 data:=read(h,2) or {err=>raise err};print(data[0]);print(data[1])
 print(read(h,2)==nil)
 print(write(out,data) or {err=>raise err});print(written());print(data[0])
 print(read(out,1) match {case _:Error=>true,case _=>false})
 print(write(h,data) match {case _:Error=>true,case _=>false})
 close(h) or {err=>raise err}
 print(read(other,1) match {case _:Error=>true,case _=>false})
 close(out) or {err=>raise err}
 print(write(out,data) match {case _:Error=>true,case _=>false})
}`
	want := "true\n0\n255\n0\ntrue\n1\n255\n255\ntrue\ntrue\ntrue\ntrue\n"
	if got := runJar(t, graalJava(t), compileJar(t, "nonseekable_channels.able", source)); got != want {
		t.Fatalf("channel IO: %q, want %q", got, want)
	}
}

func TestPortableChannelAwaitAndPipeIOSingleCarrier(t *testing.T) {
	source, err := os.ReadFile("../../../../fixtures/exec/12_33_portable_channel_await_io/main.able")
	if err != nil {
		t.Fatal(err)
	}
	entry := writeReexportPackage(t, map[string]string{"main.able": string(source)})
	body, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(t.TempDir(), "portable.jar")
	if err := os.WriteFile(jar, body, 0600); err != nil {
		t.Fatal(err)
	}
	runSingleCarrierJar(t, "portable_channel_await_io", jar, "3\nA1B1A2B2\nidle\ntrue\ntrue\n1\npong\n")
}

func TestCanonicalReadAllRetainsEmptyChannelReads(t *testing.T) {
	entry := sourcePackageEntry(t, `import able.io.{read_all,close}
prelude java {
final class ShortInput implements java.nio.channels.ReadableByteChannel {
 int calls;boolean open=true;
 public boolean isOpen(){return open;}
 public void close(){open=false;}
 public int read(java.nio.ByteBuffer bytes){
  if(calls++==0)return 0;
  if(calls>2)return -1;
  bytes.put((byte)255).put((byte)65);return 2;
 }
}}
extern java fn input()->IoHandle {return new ShortInput();}
fn main()->void {
 h:=input();bytes:=read_all(h,3)!!;close(h)!!
 print(bytes.len());print(bytes[0]);print(bytes[1])
}`, map[string]string{})
	runImplementationEntry(t, entry, "2\n255\n65\n")
}
