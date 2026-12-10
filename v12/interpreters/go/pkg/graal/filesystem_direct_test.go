package graal

import "testing"

// Regular-file handles do their IO on the calling virtual task. An interrupt
// (cancellation) must not close the channel, as it never did on a worker.
func TestRegularFileIOSurvivesCallerInterrupt(t *testing.T) {
	source := `extern java fn check()->bool {
 if(!Thread.currentThread().isVirtual()) throw new AssertionError("caller is not virtual");
 var path=java.nio.file.Files.createTempFile("able-direct-",".txt");
 try {
  java.nio.file.Files.writeString(path,"abc");
  try(var file=FileSystem.open(path.toString(),true,true,false,false,false,0600)) {
   Thread.currentThread().interrupt();
   var buffer=java.nio.ByteBuffer.allocate(3);
   boolean read=file.read(buffer)==3 && buffer.get(0)==97;
   file.position(3);
   boolean wrote=file.write(java.nio.ByteBuffer.wrap(new byte[]{100}))==1 && file.size()==4;
   boolean interrupted=Thread.interrupted();
   return read && wrote && interrupted && file.isOpen();
  }
 } finally {java.nio.file.Files.deleteIfExists(path);}
}
fn main(){task:=spawn check();print(task.value())}`
	if got := runJar(t, graalJava(t), compileJar(t, "direct_file_interrupt.able", source)); got != "true\n" {
		t.Fatalf("interrupted regular-file IO: %q", got)
	}
}

// The native listing keeps the JDK listing's display paths and entry kinds.
func TestDirectoryListingPathsAndKinds(t *testing.T) {
	source := `extern java fn check()->bool {
 var root=java.nio.file.Files.createTempDirectory("able-list-");
 try {
  var dir=root.resolve("d");java.nio.file.Files.createDirectory(dir);
  java.nio.file.Files.createDirectory(dir.resolve("sub"));
  java.nio.file.Files.writeString(dir.resolve("file"),"x");
  java.nio.file.Files.createSymbolicLink(dir.resolve("link"),dir.resolve("sub"));
  new ProcessBuilder("mkfifo",dir.resolve("pipe").toString()).start().waitFor();
  String base=dir.toString();
  for (String text : new String[]{base, base+"/", base+"/./", base+"/sub/..", root+"/../"+root.getFileName()+"/d"}) {
   String[][] rows=FileSystem.readDirectory(text);
   String[] names={"file","link","pipe","sub"}, kinds={"010","001","000","100"};
   if(rows.length!=4) throw new AssertionError("count "+text);
   for(int i=0;i<4;i++) {
    String want=java.nio.file.Path.of(text).resolve(names[i]).normalize().toString();
    if(!rows[i][0].equals(names[i])||!rows[i][1].equals(want)) throw new AssertionError("path "+text+" "+rows[i][1]+" != "+want);
    if(!(rows[i][2]+rows[i][3]+rows[i][4]).equals(kinds[i])) throw new AssertionError("kind "+names[i]);
   }
  }
  try {FileSystem.readDirectory(dir.resolve("file").toString());throw new AssertionError("listed a file");}
  catch(java.nio.file.NotDirectoryException expected) {}
  try {FileSystem.readDirectory(dir.resolve("missing").toString());throw new AssertionError("listed a missing path");}
  catch(java.nio.file.NoSuchFileException expected) {}
  return true;
 } finally {FileSystem.remove(root.toString(),true);}
}
fn main(){task:=spawn check();print(task.value())}`
	if got := runJar(t, graalJava(t), compileJar(t, "directory_listing.able", source)); got != "true\n" {
		t.Fatalf("directory listing: %q", got)
	}
}
