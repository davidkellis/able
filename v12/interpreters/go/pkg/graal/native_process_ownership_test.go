package graal

import "testing"

func TestNativeProcessEnvironmentDirectoryAndProvidedFileOwnership(t *testing.T) {
	source := `extern java fn check_process()->bool {
 var root=java.nio.file.Files.createTempDirectory("able-child-é😀-");
 var directory=root.resolve("child");java.nio.file.Files.createDirectory(directory);
 var original=ProcessState.directory();
 try {
  if(!ProcessState.changeDirectory(root.toString())[0].isEmpty()) throw new AssertionError("parent cwd");
  var input=FileSystem.open("input",true,true,false,true,true,0600);
  var output=FileSystem.open("output",true,true,false,true,true,0600);
  try {
   input.write(java.nio.ByteBuffer.wrap(new byte[]{65,66,67}));input.position(1);
   var child=NativeProcess.spawn("/bin/sh",new String[]{"-c","printf '%s|' \"$VALUE\"; /bin/pwd; /bin/cat"},"child",new String[]{"VALUE=old","VALUE=é😀"},input,output,null);
   if(child.stdin!=input||child.stdout!=output) throw new AssertionError("provided identity");
   int[] status=child.waitStatus();
   if(status[0]!=0||status[1]!=0||!input.isOpen()||!output.isOpen()) throw new AssertionError("provided ownership");
   output.position(0);var bytes=java.nio.ByteBuffer.allocate(4096);output.read(bytes);bytes.flip();
   String text=java.nio.charset.StandardCharsets.UTF_8.decode(bytes).toString();
   if(!text.equals("é😀|"+directory+"\nBC")) throw new AssertionError("cwd/env/offset: "+text);
   ProcessIO.close(child.stderr);
  } finally {input.close();output.close();}
  var inherited=NativeProcess.spawn("/bin/sh",new String[]{"-c","printf %s \"$PWD\""},"child",null,null,null,null);
  String pwd=new String(((java.io.InputStream)inherited.stdout).readAllBytes(),java.nio.charset.StandardCharsets.UTF_8);
  if(!pwd.equals(directory.toString())||inherited.waitStatus()[0]!=0) throw new AssertionError("inherited PWD");
  ProcessIO.close(inherited.stdin);ProcessIO.close(inherited.stdout);ProcessIO.close(inherited.stderr);
  return true;
 } finally {ProcessState.changeDirectory(original.toString());FileSystem.remove(root.toString(),true);}
}
fn main(){print(check_process())}`
	if got := runJar(t, graalJava(t), compileJar(t, "native_process_ownership.able", source)); got != "true\n" {
		t.Fatalf("process ownership: %q", got)
	}
}

func TestNativeProcessSpawnWorksAfterClosingStandardInput(t *testing.T) {
	source := `extern java fn check_closed_stdin()->String {
 NativeOS.require();NativeOS.close0(0);
 var child=NativeProcess.spawn("/bin/sh",new String[]{"-c","printf child-output"},null,null,null,null,null);
 try {
  String text=new String(((java.io.InputStream)child.stdout).readAllBytes(),java.nio.charset.StandardCharsets.UTF_8);
  if(child.waitStatus()[0]!=0) throw new AssertionError("child exit");
  return text;
 } finally {ProcessIO.close(child.stdin);ProcessIO.close(child.stdout);ProcessIO.close(child.stderr);}
}
fn main(){print(check_closed_stdin())}`
	if got := runJar(t, graalJava(t), compileJar(t, "native_closed_stdin.able", source)); got != "child-output\n" {
		t.Fatalf("closed standard input: %q", got)
	}
}
