package graal

import "testing"

func TestLexicalPathCachePreservesDirectoryChangesAndFilesystemObservations(t *testing.T) {
	source := `extern java fn check_paths()->bool {
 var root=java.nio.file.Files.createTempDirectory("able-path-observations-");
 var original=ProcessState.directory();
 try {
  var a=root.resolve("a");var b=root.resolve("b");
  java.nio.file.Files.createDirectory(a);java.nio.file.Files.createDirectory(b);
  java.nio.file.Files.writeString(a.resolve("item"),"a");java.nio.file.Files.writeString(b.resolve("item"),"bbbb");
  if(!ProcessState.changeDirectory(a.toString())[0].isEmpty()) throw new AssertionError("cwd a");
  if(!ProcessState.resolve("../b/item").equals(a.resolve("../b/item"))) throw new AssertionError("lexical ..");
  if(FileSystem.stat("item")[0]!=1) throw new AssertionError("first metadata");
  java.nio.file.Files.writeString(a.resolve("item"),"updated");
  if(FileSystem.stat(new String("item"))[0]!=7) throw new AssertionError("metadata cached");
  java.nio.file.Files.delete(a.resolve("item"));
  try {FileSystem.stat("item");throw new AssertionError("deletion cached");}
  catch(java.io.IOException expected) {if(!ProcessState.failure(expected,null)[0].equals("NotFound")) throw expected;}
  if(!ProcessState.changeDirectory(b.toString())[0].isEmpty()||FileSystem.stat("item")[0]!=4) throw new AssertionError("cwd b");
  var link=root.resolve("link");java.nio.file.Files.createSymbolicLink(link,b.resolve("item"));
  if(FileSystem.stat(link.toString())[0]!=4) throw new AssertionError("first symlink");
  java.nio.file.Files.delete(link);java.nio.file.Files.createSymbolicLink(link,a);
  if(FileSystem.stat(link.toString())[1]!=1) throw new AssertionError("symlink target cached");
  try {ProcessState.resolve("bad\u0000path");throw new AssertionError("NUL accepted");}
  catch(java.nio.file.InvalidPathException expected) {}
  return true;
 } finally {ProcessState.changeDirectory(original.toString());FileSystem.remove(root.toString(),true);}
}
fn main(){print(check_paths())}`
	if got := runJar(t, graalJava(t), compileJar(t, "path_observations.able", source)); got != "true\n" {
		t.Fatalf("path observations: %q", got)
	}
}

func TestLexicalPathCachePublishesConcurrentKeysAndValuesTogether(t *testing.T) {
	source := `extern java fn stress_paths()->bool {
 var base=ProcessState.directory();
 var pool=java.util.concurrent.Executors.newFixedThreadPool(4);
 try {
  var work=new java.util.ArrayList<java.util.concurrent.Future<Boolean>>();
  for(int worker=0;worker<4;worker++) {
   final int id=worker;
   work.add(pool.submit(()->{
    for(int i=0;i<10000;i++) {
     String text="folder-"+id+"/"+(i%3)+"/../item";
     if(!ProcessState.resolve(text).equals(base.resolve(text))) return false;
    }
    return true;
   }));
  }
  for(var future:work) if(!future.get()) return false;
  return true;
 } finally {pool.shutdownNow();}
}
fn main(){print(stress_paths())}`
	if got := runJar(t, graalJava(t), compileJar(t, "path_concurrent.able", source)); got != "true\n" {
		t.Fatalf("concurrent path publication: %q", got)
	}
}
