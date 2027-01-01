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
   for (String want : new String[]{"é","","x","y","","last"}) check(want.equals(reader.next()));
   check(reader.next()==null); check(reader.next()==null);
  }
  String longLine="a".repeat(131071)+"🍋";
  var longReader=new FileText.Reader(new ByteArrayInputStream((longLine+"\r\nend").getBytes(StandardCharsets.UTF_8)),4096);
  check(longLine.equals(longReader.next())); check("end".equals(longReader.next()));
  var cr=new FileText.Reader(new ByteArrayInputStream(new byte[]{13}),4);
  check("".equals(cr.next())); check(cr.next()==null);
  // A line that ends with CR is there before the next chunk; an LF that
  // starts that chunk belongs to it, also for read.
  for (boolean lines : new boolean[]{true,false}) {
   var chunks=new java.util.ArrayDeque<String>(java.util.List.of("one\r","\n","\r","two"));
   int[] asked={0};
   var slow=new FileText.Reader(new java.io.InputStream() {
    public int read() { throw new AssertionError("one byte"); }
    public int read(byte[] into,int at,int length) {
     asked[0]++;
     if (chunks.isEmpty()) return -1;
     byte[] part=chunks.remove().getBytes(StandardCharsets.UTF_8);
     System.arraycopy(part,0,into,at,part.length); return part.length;
    }
   },16);
   check("one".equals(slow.next())); check(asked[0]==1);
   if (!lines) { check(new String(slow.read(9),StandardCharsets.UTF_8).equals("\r")); continue; }
   check("".equals(slow.next())); check(asked[0]==3);
   check("two".equals(slow.next())); check(slow.next()==null);
  }
  var lazy=new InputStream() {
   int reads;
   public int read() { throw new AssertionError("per-byte IO"); }
   public int read(byte[] b,int off,int len) throws IOException {
    if (reads++>0) throw new IOException("unrequested tail");
    b[off]='a';b[off+1]=10;b[off+2]=(byte)255;b[off+3]=10;return 4;
   }
  };
  var reader=new FileText.Reader(lazy,4096);
  check("a".equals(reader.next()));
  try { reader.next(); throw new AssertionError("invalid UTF-8 accepted"); }
  catch (java.nio.charset.CharacterCodingException expected) { check(reader.invalidBytes()[0]==(byte)255); }
  var bad=new FileText.Reader(new ByteArrayInputStream(new byte[]{(byte)0xc3}),4);
  try { bad.next(); throw new AssertionError("truncated UTF-8 accepted"); }
  catch (java.nio.charset.CharacterCodingException expected) { check(bad.invalidBytes()[0]==(byte)0xc3); }
 }
}}
extern java fn checks()->void {LineChecks.run();}
fn main(){checks();print("lines passed")}`
	if got := runJar(t, graalJava(t), compileJar(t, "file_lines.able", source)); got != "lines passed\n" {
		t.Fatalf("line scanner: %q", got)
	}
}

// The scanner reads eight bytes per step; terminators and non-ASCII bytes at
// every offset of a word and across chunk edges must match a plain splitter.
func TestFileLinesWordScanMatchesReference(t *testing.T) {
	source := `prelude java {
import java.io.*;
import java.nio.charset.StandardCharsets;
final class WordChecks {
 static java.util.List<String> reference(String text) {
  var lines=new java.util.ArrayList<String>(); var line=new StringBuilder();
  for (int i=0;i<text.length();i++) {
   char c=text.charAt(i);
   if (c=='\n'||c=='\r') { lines.add(line.toString()); line.setLength(0); if (c=='\r'&&i+1<text.length()&&text.charAt(i+1)=='\n') i++; }
   else line.append(c);
  }
  if (line.length()>0) lines.add(line.toString());
  return lines;
 }
 static long run() throws Exception {
  var random=new java.util.Random(7); String[] pieces={"a","bc","0123456789","é","€","😀","\r","\n","\r\n","        "};
  long checked=0;
  for (int round=0;round<300;round++) {
   var text=new StringBuilder();
   int parts=random.nextInt(40);
   for (int i=0;i<parts;i++) text.append(pieces[random.nextInt(pieces.length)]);
   String value=text.toString(); var want=reference(value);
   for (int chunk : new int[]{1,7,8,9,16,23,64,4096}) {
    var reader=new FileText.Reader(new ByteArrayInputStream(value.getBytes(StandardCharsets.UTF_8)),chunk);
    for (String line : want) { String got=reader.next(); if (!line.equals(got)) throw new AssertionError(round+"/"+chunk+": "+line+" != "+got); checked++; }
    if (reader.next()!=null) throw new AssertionError("extra line "+round+"/"+chunk);
   }
  }
  return checked;
 }
}}
extern java fn checks()->i64 {return WordChecks.run();}
fn main(){print(checks() > 0)}`
	if got := runJar(t, graalJava(t), compileJar(t, "file_lines_words.able", source)); got != "true\n" {
		t.Fatalf("word scanner: %q", got)
	}
}
