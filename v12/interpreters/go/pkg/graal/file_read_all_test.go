package graal

import "testing"

// FileSystem.readBytes and readText read in steps: files of every size around
// the step, an empty file and a growing size-less source read whole.
func TestFileSystemReadAllSizes(t *testing.T) {
	source := `extern java fn check()->bool {
 var dir=java.nio.file.Files.createTempDirectory("able-read-all");
 try {
  var random=new java.util.Random(3);
  for (int size : new int[]{0,1,8191,8192,262143,262144,262145,600000}) {
   byte[] want=new byte[size]; random.nextBytes(want);
   var file=dir.resolve("f"+size); java.nio.file.Files.write(file,want);
   if(!java.util.Arrays.equals(FileSystem.readBytes(file.toString()),want)) throw new AssertionError("bytes "+size);
   java.nio.file.Files.delete(file);
  }
  String text="héllo\n".repeat(70000);
  var file=dir.resolve("t"); java.nio.file.Files.writeString(file,text);
  if(!FileSystem.readText(file.toString()).equals(text)) throw new AssertionError("text");
  java.nio.file.Files.delete(file);
  // /proc files report size 0 but have content.
  if(new java.io.File("/proc/self/status").exists() && FileSystem.readBytes("/proc/self/status").length==0) throw new AssertionError("proc");
 } finally { java.nio.file.Files.deleteIfExists(dir); }
 return true;
}
fn main(){print(check())}`
	if got := runJar(t, graalJava(t), compileJar(t, "file_read_all.able", source)); got != "true\n" {
		t.Fatalf("read all: %q", got)
	}
}
