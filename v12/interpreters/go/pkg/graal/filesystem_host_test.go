package graal

import (
	"strings"
	"testing"
)

func TestFilesystemNativeOpenPreservesEveryFlagCombination(t *testing.T) {
	source := `extern java fn check_flags()->i32 {
 java.nio.file.Path root=java.nio.file.Files.createTempDirectory("able-open-flags-");
 int checked=0;
 try {
  for(int mask=0;mask<32;mask++) {
   boolean read=(mask&1)!=0, write=(mask&2)!=0, append=(mask&4)!=0, create=(mask&8)!=0, truncate=(mask&16)!=0;
   var path=root.resolve("file");java.nio.file.Files.writeString(path,"abc");
   try(var file=FileSystem.open(path.toString(),read,write,append,create,truncate,0640)) {
    boolean writable=write||append, readable=read&&write||!writable;
    if(file.size()!=(truncate?0:3)) throw new AssertionError("truncate "+mask);
    var one=java.nio.ByteBuffer.allocate(1);
    try {file.read(one);if(!readable) throw new AssertionError("read allowed "+mask);}
    catch(java.io.IOException error) {if(readable) throw error;}
    file.position(0);
    try {file.write(java.nio.ByteBuffer.wrap(new byte[]{120}));if(!writable) throw new AssertionError("write allowed "+mask);}
    catch(java.io.IOException error) {if(writable) throw error;}
    String expected=truncate?(writable?"x":""):(writable?(append?"abcx":"xbc"):"abc");
    if(!java.nio.file.Files.readString(path).equals(expected)) throw new AssertionError("contents "+mask);
   }
   java.nio.file.Files.delete(path);
   try(var file=FileSystem.open(path.toString(),read,write,append,create,truncate,0640)) {
    if(!create) throw new AssertionError("missing allowed "+mask);
   } catch(NativeOS.Failure error) {if(create||!error.kind.equals("NotFound")) throw error;}
   java.nio.file.Files.deleteIfExists(path);checked++;
  }
  return checked;
 } finally {java.nio.file.Files.deleteIfExists(root.resolve("file"));java.nio.file.Files.delete(root);}
}
fn main(){print(check_flags())}`
	for _, virtual := range []bool{false, true} {
		name, entry := "platform", "fn main(){print(check_flags())}"
		if virtual {
			name, entry = "virtual", "fn main(){task:=spawn check_flags();print(task.value())}"
		}
		t.Run(name, func(t *testing.T) {
			program := strings.Replace(source, "fn main(){print(check_flags())}", entry, 1)
			if got := runJar(t, graalJava(t), compileJar(t, "file_flags_"+name+".able", program)); got != "32\n" {
				t.Fatalf("open flags: %q", got)
			}
		})
	}
}

func TestFilesystemDirectoryEntriesSymlinksAndRename(t *testing.T) {
	source := `extern java fn check_tree()->bool {
 var root=java.nio.file.Files.createTempDirectory("able-fs-tree-");
 try {
  var source=root.resolve("source");java.nio.file.Files.createDirectory(source);
  java.nio.file.Files.writeString(source.resolve("😀"),"astral");
  java.nio.file.Files.writeString(source.resolve("\ue000"),"bmp");
  var outside=root.resolve("outside");java.nio.file.Files.createDirectory(outside);java.nio.file.Files.writeString(outside.resolve("keep"),"safe");
  java.nio.file.Files.createSymbolicLink(source.resolve("link"),outside);
  String[][] rows=FileSystem.readDirectory(source.toString());
  if(!rows[0][0].equals("link")||!rows[1][0].equals("\ue000")||!rows[2][0].equals("😀")) throw new AssertionError("scalar ordering");
  if(!rows[0][2].equals("0")||!rows[0][3].equals("0")) throw new AssertionError("symlink entry");
  var destination=root.resolve("destination");java.nio.file.Files.createDirectory(destination);
  String[] rename=FileSystem.rename(source.resolve("😀").toString(),destination.toString());
  if(rename[0].isEmpty()||!java.nio.file.Files.isDirectory(destination)||!java.nio.file.Files.exists(source.resolve("😀"))) throw new AssertionError("file over directory");
  String[] removal=FileSystem.remove(source.toString(),true);
  if(!removal[0].isEmpty()||!java.nio.file.Files.readString(outside.resolve("keep")).equals("safe")) throw new AssertionError("nofollow removal");
  if(!FileSystem.remove(source.toString(),true)[0].isEmpty()) throw new AssertionError("absent remove");
  if(!FileSystem.remove("",true)[0].isEmpty()||!FileSystem.remove(".",true)[0].equals("InvalidInput")) throw new AssertionError("empty/dot remove");
  try {FileSystem.readPrefix(source.toString(),0);throw new AssertionError("missing prefix");}
  catch(java.nio.file.NoSuchFileException expected) {}
  return true;
 } finally {String[] status=FileSystem.remove(root.toString(),true);if(!status[0].isEmpty()) throw new AssertionError("cleanup");}
}
fn main(){print(check_tree())}`
	for _, virtual := range []bool{false, true} {
		name, entry := "platform", "fn main(){print(check_tree())}"
		if virtual {
			name, entry = "virtual", "fn main(){task:=spawn check_tree();print(task.value())}"
		}
		t.Run(name, func(t *testing.T) {
			program := strings.Replace(source, "fn main(){print(check_tree())}", entry, 1)
			if got := runJar(t, graalJava(t), compileJar(t, "file_tree_"+name+".able", program)); got != "true\n" {
				t.Fatalf("tree operations: %q", got)
			}
		})
	}
}
