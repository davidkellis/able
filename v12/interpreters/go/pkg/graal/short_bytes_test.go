package graal

import "testing"

// Parts of every short length, at every place in their source and up to its
// end, equal those the JDK cuts out, and find each other as map keys.
func TestShortStringParts(t *testing.T) {
	runGapSource(t, `import able.collections.hash_map.{HashMap}
extern java fn check()->String {
 int checked=0;
 for (int length=0;length<=20;length++) for (int before=0;before<=9;before++) for (int after=0;after<=9;after++) {
  StringBuilder text=new StringBuilder();
  for (int i=0;i<before;i++) text.append('<');
  if (before>0) text.append(' ');
  for (int i=0;i<length;i++) text.append(i%5==3?(char)(0xe0+i):(char)('a'+i));
  if (after>0) text.append(' ');
  for (int i=0;i<after;i++) text.append('>');
  String value=text.toString();
  String[] want=value.split(" ",-1), got=StringStorage.split(value," ");
  if (!java.util.Arrays.equals(want,got)) throw new AssertionError(value);
  for (int i=0;i<want.length;i++) {
   if (want[i].hashCode()!=got[i].hashCode() || !want[i].equals(got[i]) || want[i].compareTo(got[i])!=0) throw new AssertionError(value+" part "+i);
   if (!new String(got[i].getBytes(java.nio.charset.StandardCharsets.UTF_8),java.nio.charset.StandardCharsets.UTF_8).equals(want[i])) throw new AssertionError(value+" bytes "+i);
   checked++;
  }
 }
 return "checked "+(checked>4000);
}
fn main(){
  print(check())
  counts: HashMap String i32 = HashMap.new()
  text := "a ab abc abcd abcde abcdef abcdefg abcdefgh abcdefghi abcdefghijklmn abcdefghijklmno abcdefghijklmnop abcdefghijklmnopq é éa"
  for round in 1..3 { for word in text.split(" ") { counts.set(word, (counts.get(word) or { 0 }) + round) } }
  print(counts.len())
  for word in text.split(" ") {
    total := counts.get(word) or { 0 }
    if total != 6 { print(word) }
  }
}`, "checked true\n15\n")
}

// readLines gathers lines in blocks: counts around the block sizes.
func TestReadLinesBlocks(t *testing.T) {
	source := `extern java fn check()->bool {
 try {
  var path=java.nio.file.Files.createTempFile("lines",".txt");
  try {
   for (int total : new int[]{0,1,15,16,17,32,33,16383,16384,16385,32768,32769,70000}) {
    var text=new StringBuilder();
    for (int i=0;i<total;i++) text.append("line ").append(i).append('\n');
    java.nio.file.Files.writeString(path,text);
    for (int limit : new int[]{0,16,17,total,Integer.MAX_VALUE}) {
     String[] lines=FileText.readLines(path,limit);
     if (lines.length!=Math.min(total,limit)) throw new AssertionError(total+"/"+limit+": "+lines.length);
     for (int i=0;i<lines.length;i++) if (!lines[i].equals("line "+i)) throw new AssertionError(total+"/"+limit+" at "+i);
    }
   }
  } finally { java.nio.file.Files.delete(path); }
  return true;
 } catch (java.io.IOException error) { throw new AssertionError(error); }
}
fn main(){print(check())}`
	if got := runJar(t, graalJava(t), compileJar(t, "read_lines_blocks.able", source)); got != "true\n" {
		t.Fatalf("read lines: %q", got)
	}
}
