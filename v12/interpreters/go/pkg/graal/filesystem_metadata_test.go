package graal

import "testing"

func TestFilesystemMetadataMatchesIndependentFileAttributes(t *testing.T) {
	source := `extern java fn metadata_parity()->bool {
 var root=java.nio.file.Files.createTempDirectory("able-metadata-é😀-");
 try {
  var file=root.resolve("file");java.nio.file.Files.writeString(file,"é😀\n");
  java.nio.file.Files.setLastModifiedTime(file,java.nio.file.attribute.FileTime.fromMillis(-1001));
  var link=root.resolve("link");java.nio.file.Files.createSymbolicLink(link,file);
  for(var path:new java.nio.file.Path[]{root,file,link}) {
   var expected=java.nio.file.Files.readAttributes(path,java.nio.file.attribute.BasicFileAttributes.class);
   long[] result=FileSystem.stat(path.toString());
   if(result.length!=4||result[0]!=expected.size()||result[1]!=(expected.isDirectory()?1:0)||result[2]!=(expected.isRegularFile()?1:0)||result[3]!=expected.lastModifiedTime().toMillis()) throw new AssertionError("stat parity: "+path);
  }
  java.nio.file.Files.delete(file);
  try {FileSystem.stat(link.toString());throw new AssertionError("broken link accepted");}
  catch(java.io.IOException expected) {if(!ProcessState.failure(expected,null)[0].equals("NotFound")) throw expected;}
  try {FileSystem.stat("bad\u0000path");throw new AssertionError("NUL accepted");}
  catch(java.io.IOException|java.nio.file.InvalidPathException expected) {if(!ProcessState.failure(expected,null)[0].equals("InvalidInput")) throw expected;}
  return true;
 } finally {FileSystem.remove(root.toString(),true);}
}
fn main(){print(metadata_parity())}`
	if got := runJar(t, graalJava(t), compileJar(t, "metadata_parity.able", source)); got != "true\n" {
		t.Fatalf("filesystem metadata: %q", got)
	}
}
