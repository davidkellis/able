package graal

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLargeStringContentOnJVM(t *testing.T) {
	resetLargeStrings()
	pool := newConstPool()
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: "[Ljava/lang/String;"})
	var expected strings.Builder
	for _, value := range []string{
		strings.Repeat("x", 65535), strings.Repeat("x", 90000),
		strings.Repeat("\x00", 40000), strings.Repeat("é", 40000),
		strings.Repeat("世", 30000), strings.Repeat("🌍", 20000),
		strings.Repeat("a\x00e\u0301世🌍", 20000),
	} {
		a.getstatic("java/lang/System", "out", "Ljava/io/PrintStream;")
		a.invoke(0xb8, "java/util/HexFormat", "of", "()Ljava/util/HexFormat;", false)
		a.ldcString("SHA-256")
		a.invoke(0xb8, "java/security/MessageDigest", "getInstance", "(Ljava/lang/String;)Ljava/security/MessageDigest;", false)
		a.ldcString(value)
		a.getstatic("java/nio/charset/StandardCharsets", "UTF_8", "Ljava/nio/charset/Charset;")
		a.invoke(0xb6, "java/lang/String", "getBytes", "(Ljava/nio/charset/Charset;)[B", true)
		a.invoke(0xb6, "java/security/MessageDigest", "digest", "([B)[B", true)
		a.invoke(0xb6, "java/util/HexFormat", "formatHex", "([B)Ljava/lang/String;", true)
		a.invoke(0xb6, "java/io/PrintStream", "println", "(Ljava/lang/String;)V", true)
		fmt.Fprintf(&expected, "%x\n", sha256.Sum256([]byte(value)))
	}
	a.retV()
	main, err := a.finish(0x0009, "main", "([Ljava/lang/String;)V")
	if err != nil {
		t.Fatal(err)
	}
	image := &classImage{name: programClass, super: "java/lang/Object", methods: []methodInfo{main}, pool: pool}
	classes := map[string][]byte{programClass + ".class": image.bytes()}
	appendLargeStrings(classes)
	dir := t.TempDir()
	for name, body := range classes {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, body, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	got, err := exec.CommandContext(ctx, graalJava(t), "-Xverify:all", "-cp", dir, "able.prog.Program").CombinedOutput()
	if err != nil || string(got) != expected.String() {
		t.Fatalf("literal content: %v\n%s; want %s", err, got, expected.String())
	}
}
