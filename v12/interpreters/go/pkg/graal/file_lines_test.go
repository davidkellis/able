package graal

import "testing"

func TestFileLinesChunkScanner(t *testing.T) {
	source := `prelude java {
import java.io.*;
import java.nio.charset.StandardCharsets;
final class LineChecks {
 static void check(boolean value) { if (!value) throw new AssertionError("line scanner"); }
 static void run() throws Exception {
  String text="é\r\n\r\nx\ry\n\nlast";
  for (int chunk : new int[]{1,2,3,4,7,65536}) {
   var reader=new FileText.Reader(new ByteArrayInputStream(text.getBytes(StandardCharsets.UTF_8)),chunk);
   for (String want : new String[]{"é","","x","y","","last"}) check(want.equals(reader.next(true)));
   check(reader.next(true)==null); check(reader.next(true)==null);
  }
  String longLine="a".repeat(131071)+"🍋";
  var longReader=new FileText.Reader(new ByteArrayInputStream((longLine+"\r\nend").getBytes(StandardCharsets.UTF_8)),4096);
  check(longLine.equals(longReader.next(true))); check("end".equals(longReader.next(true)));
  var cr=new FileText.Reader(new ByteArrayInputStream(new byte[]{13}),4);
  check(cr.next(true)==null);
  cr=new FileText.Reader(new ByteArrayInputStream(new byte[]{13}),4);
  check("".equals(cr.next(false))); check(cr.next(false)==null);
  var lazy=new InputStream() {
   int reads;
   public int read() { throw new AssertionError("per-byte IO"); }
   public int read(byte[] b,int off,int len) throws IOException {
    if (reads++>0) throw new IOException("unrequested tail");
    b[off]='a';b[off+1]=10;b[off+2]=(byte)255;b[off+3]=10;return 4;
   }
  };
  var reader=new FileText.Reader(lazy,4096);
  check("a".equals(reader.next(true)));
  try { reader.next(true); throw new AssertionError("invalid UTF-8 accepted"); }
  catch (java.nio.charset.CharacterCodingException expected) { check(reader.invalidBytes()[0]==(byte)255); }
  var bad=new FileText.Reader(new ByteArrayInputStream(new byte[]{(byte)0xc3}),4);
  try { bad.next(true); throw new AssertionError("truncated UTF-8 accepted"); }
  catch (java.nio.charset.CharacterCodingException expected) { check(bad.invalidBytes()[0]==(byte)0xc3); }
 }
}}
extern java fn checks()->void {LineChecks.run();}
fn main(){checks();print("lines passed")}`
	if got := runJar(t, graalJava(t), compileJar(t, "file_lines.able", source)); got != "lines passed\n" {
		t.Fatalf("line scanner: %q", got)
	}
}
