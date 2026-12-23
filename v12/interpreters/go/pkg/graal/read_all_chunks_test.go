package graal

import "testing"

func TestCanonicalReadAllCopiesChunksAndRaisesFailures(t *testing.T) {
	useCanonicalOSLibrary(t)
	source := `import able.io.{read_all,close,IOError}
prelude java {
final class ChunkInput implements java.nio.channels.ReadableByteChannel {
 int offset,calls;boolean open=true;final boolean fail;
 ChunkInput(boolean fail){this.fail=fail;}
 public boolean isOpen(){return open;}
 public void close(){open=false;}
 public int read(java.nio.ByteBuffer bytes) throws java.io.IOException {
  if(fail && offset!=0)throw new java.io.IOException("chunk failure payload");
  if(offset==513)return -1;
  if(calls++%3==0)return 0;
  int count=Math.min(bytes.remaining(),Math.min(7,513-offset));
  for(int i=0;i<count;i++)bytes.put((byte)offset++);
  return count;
 }
}}
extern java fn input(fail:bool)->IoHandle {return new ChunkInput(fail);}
fn main()->void {
 h:=input(false);bytes:=read_all(h,11)!! ensure {close(h)!!}
 good:=bytes.len()==513
 for index in 0...513 {
  good=good && (bytes[index] or {err=>raise err})==((index%256) as u8)
 }
 print(good)
 h=input(true)
 do {read_all(h,11) match {
  case error:IOError=>{print(error.message);print(error.path==nil)},
  case _=>print("unexpected success")
 }} ensure {close(h)!!}
}`
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != "true\nchunk failure payload\ntrue\n" {
		t.Fatalf("chunk accumulation: %q", got)
	}
}

func TestReadAllSharedFixture(t *testing.T) {
	useCanonicalOSLibrary(t)
	runImplementationEntry(t, "../../../../fixtures/exec/16_04_read_all_chunks/main.able", "true\ntrue\ntrue\ntrue\ntrue\ntrue\ntrue\n0\nclosed\n")
}
