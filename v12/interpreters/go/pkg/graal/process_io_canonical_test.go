package graal

import (
	"os"
	"path/filepath"
	"testing"
)

func useCanonicalOSLibrary(t *testing.T) {
	t.Helper()
	library := os.Getenv("ABLE_STDLIB_ROOT")
	if library == "" {
		var err error
		library, err = filepath.Abs(filepath.Join("..", "..", "..", "..", "..", "..", "able-stdlib"))
		if err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(filepath.Join(library, "package.yml")); err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	if err := os.WriteFile(filepath.Join(home, "overrides.yml"), []byte("https://github.com/davidkellis/able-stdlib.git: "+library+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ABLE_HOME", home)
}

func TestCanonicalIOBytesAndNominalErrors(t *testing.T) {
	useCanonicalOSLibrary(t)
	source := `import able.io.{IOError, Closed, read_all, try_close, try_read}
extern java fn input()->IoHandle {return new java.io.ByteArrayInputStream(new byte[]{(byte)255,0,65});}
fn main() {
 h:=input();data:=read_all(h,2)
 print(data.len());print(data[0]);print(data[1]);print(data[2])
 try_close(h)
 try_read(h,1) match {
  case error:IOError=>{
   print(error.kind match {case _:Closed=>true,case _=>false})
   print(error.path==nil)
   do {raise error} rescue {case rescued=>print(rescued.value match {case _:IOError=>true,case _=>false})}
  },
  case _=>print("unexpected success")
 }
}`
	want := "3\n255\n0\n65\ntrue\ntrue\ntrue\n"
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != want {
		t.Fatalf("canonical IO: %q, want %q", got, want)
	}
}

func TestCanonicalIOBufferedLinesAndNominalErrors(t *testing.T) {
	useCanonicalOSLibrary(t)
	source := `import able.io.{BufferedReader, IOError, Closed, bytes_to_string, read_all, try_close, try_read}
extern java fn input()->IoHandle {return new java.io.ByteArrayInputStream("é\r\n😀\nlast".getBytes(java.nio.charset.StandardCharsets.UTF_8));}
fn main() {
 h:=input();reader:=BufferedReader.new(h,1)
 print(reader.read_line());print(reader.read_line());print(reader.read_line());print(reader.read_line())
 print(bytes_to_string(read_all(input(),2)))
 try_close(h)
 try_read(h,1) match {
  case error:IOError=>{
   print(error.kind match {case _:Closed=>true,case _=>false})
   print(error.path==nil)
   do {raise error} rescue {case rescued=>print(rescued.value match {case _:IOError=>true,case _=>false})}
  },
  case _=>print("unexpected success")
 }
}`
	want := "é\n😀\nlast\nnil\né\r\n😀\nlast\ntrue\ntrue\ntrue\n"
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != want {
		t.Fatalf("buffered IO: %q, want %q", got, want)
	}
}
