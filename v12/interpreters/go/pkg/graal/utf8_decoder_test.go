package graal

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestUTF8DecoderMatchesStrictJDKValuesAndErrorOffsets(t *testing.T) {
	openJars(t)
	jar := compileJar(t, "utf8_decoder.able", "fn main() {}")
	directory := t.TempDir()
	source := `import able.prog.UnicodeFold;
import able.prog.KernelFailure;
import java.nio.ByteBuffer;
import java.nio.charset.*;
import java.util.Random;

public class UTF8DecoderProbe {
 static int checked;
 static void check(byte[] bytes) {
  ByteBuffer input=ByteBuffer.wrap(bytes);
  String expected=null;int error=-1;
  try {expected=StandardCharsets.UTF_8.newDecoder().onMalformedInput(CodingErrorAction.REPORT)
      .onUnmappableCharacter(CodingErrorAction.REPORT).decode(input).toString();}
  catch(CharacterCodingException invalid) {error=input.position();}
  byte[] capacity=java.util.Arrays.copyOf(bytes,bytes.length+3);
  capacity[bytes.length]=(byte)255;capacity[bytes.length+1]=(byte)192;capacity[bytes.length+2]=(byte)128;
  for(int mode=0;mode<2;mode++) {try {
   String actual=mode==0?UnicodeFold.decode(bytes):UnicodeFold.decode(capacity,bytes.length);
   if(error!=-1 || !actual.equals(expected)) throw new AssertionError("decoded value, case "+checked);
   if(mode==1) {
    java.util.Arrays.fill(capacity,(byte)88);
    if(!actual.equals(expected)) throw new AssertionError("mutable snapshot, case "+checked);
   }
  } catch(KernelFailure invalid) {
   if(error==-1 || !invalid.type.equals("StringEncodingError") ||
      !invalid.getMessage().equals("invalid UTF-8 at byte "+error))
    throw new AssertionError("error offset, case "+checked+": "+invalid.getMessage());
  }
  }
  checked++;
 }
 public static void main(String[] args) {
  check(new byte[0]);
  for(int a=0;a<256;a++) {
   check(new byte[]{(byte)a});
   for(int b=0;b<256;b++) check(new byte[]{(byte)a,(byte)b});
  }
  int[] limits={0,0x7f,0x80,0x7ff,0x800,0xd7ff,0xe000,0xffff,0x10000,0x10ffff};
  for(int value:limits) {
   byte[] valid=new String(Character.toChars(value)).getBytes(StandardCharsets.UTF_8);check(valid);
   for(int cut=0;cut<valid.length;cut++) check(java.util.Arrays.copyOf(valid,cut));
   for(int i=0;i<valid.length;i++) for(int b=0;b<256;b++) {
    byte[] changed=valid.clone();changed[i]=(byte)b;check(changed);
    byte[] prefixed=new byte[changed.length+2];prefixed[0]=65;prefixed[1]=66;
    System.arraycopy(changed,0,prefixed,2,changed.length);check(prefixed);
   }
  }
  Random random=new Random(0x61626c65);
  for(int n=0;n<10000;n++) {byte[] bytes=new byte[random.nextInt(65)];random.nextBytes(bytes);check(bytes);}
  for(int n=0;n<1000;n++) {
   char[] text=new char[random.nextInt(257)];
   for(int i=0;i<text.length;i++) text[i]=(char)random.nextInt(256);
   byte[] valid=new String(text).getBytes(StandardCharsets.UTF_8);check(valid);
   byte[] invalid=java.util.Arrays.copyOf(valid,valid.length+1);invalid[valid.length]=(byte)255;check(invalid);
  }
  System.out.println("ok "+checked);
 }
}`
	path := filepath.Join(directory, "UTF8DecoderProbe.java")
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	java := graalJava(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if output, err := exec.CommandContext(ctx, filepath.Join(filepath.Dir(java), "javac"), "-cp", jar, path).CombinedOutput(); err != nil {
		t.Fatalf("compile UTF-8 probe: %v\n%s", err, output)
	}
	if output, err := exec.CommandContext(ctx, java, "-Xverify:all", "-cp", jar+string(os.PathListSeparator)+directory, "UTF8DecoderProbe").CombinedOutput(); err != nil || string(output) != "ok 91141\n" {
		t.Fatalf("UTF-8 decoder parity: %v\n%s", err, output)
	}
}
