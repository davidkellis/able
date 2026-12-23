package graal

import (
	"context"
	"os/exec"
	"testing"
	"time"
)

func TestTerminalPTYSizeAndRawStateRestoration(t *testing.T) {
	useCanonicalOSLibrary(t)
	source := `import able.io
import able.term
fn main() {
 h:=io.stdin();print(term.is_tty(h));print(term.term_is_raw_mode(h))
 dimensions:=term.size(h)!!;print(dimensions.rows);print(dimensions.cols)
 term.set_raw_mode(h,true)!!;term.set_raw_mode(h,true)!!;print(term.term_is_raw_mode(h))
 term.set_raw_mode(h,false)!!;term.set_raw_mode(h,false)!!;print(term.term_is_raw_mode(h))
}`
	jar := hashKernelJar(t, source)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	script := `import fcntl,os,pty,struct,subprocess,sys,termios
master,slave=pty.openpty()
try:
 fcntl.ioctl(slave,termios.TIOCSWINSZ,struct.pack("HHHH",31,91,0,0))
 original=termios.tcgetattr(slave)
 result=subprocess.run([sys.argv[1],"-jar",sys.argv[2]],stdin=slave,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=10)
 sys.stdout.buffer.write(result.stdout);sys.stderr.buffer.write(result.stderr)
 if result.returncode:sys.exit(result.returncode)
 if original!=termios.tcgetattr(slave):raise AssertionError("termios was not restored")
finally:
 os.close(slave);os.close(master)
`
	output, err := exec.CommandContext(ctx, "python3", "-c", script, graalJava(t), jar).CombinedOutput()
	if err != nil || string(output) != "true\nfalse\n31\n91\ntrue\nfalse\n" {
		t.Fatalf("terminal PTY: %v: %s", err, output)
	}
}

func TestTerminalDoesNotClassifyDevNullAsTTY(t *testing.T) {
	useCanonicalOSLibrary(t)
	source := `import able.fs
import able.io
import able.term
fn main() {
 h:=fs.open("/dev/null",fs.read_only(),nil)!!
 print(term.is_tty(h));print(term.term_is_raw_mode(h))
 term.size(h) match {case error:io.IOError=>print(error.kind match {case _:io.Unsupported=>true,case _=>false}),case _=>print(false)}
 io.close(h)!!
}`
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != "false\nfalse\ntrue\n" {
		t.Fatalf("nonterminal character device: %q", got)
	}
}
