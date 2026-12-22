package graal

import (
	"archive/zip"
	"bytes"
	"io"
	"testing"
)

// A large program tests its payload types in helper methods; the outcome of
// every interface check must not depend on that.
func TestOpenInterfaceMissHelpers(t *testing.T) {
	previous := maxInterfaceMissTests
	maxInterfaceMissTests = 2
	defer func() { maxInterfaceMissTests = previous }()
	jar := compileJar(t, "open_interface_miss.able", dynamicInterfacePrelude+`
fn main(){h:=__able_channel_new(1);__able_channel_send(h,"next")
__able_channel_receive(h) match {case _:Reader=>print("wrong"),case text:String=>print(text),case _=>print("missing")}}`)
	archive, err := zip.OpenReader(jar)
	if err != nil {
		t.Fatal(err)
	}
	defer archive.Close()
	found := false
	for _, file := range archive.File {
		reader, err := file.Open()
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(reader)
		reader.Close()
		if err != nil {
			t.Fatal(err)
		}
		found = found || bytes.Contains(body, []byte("classify_1"))
	}
	if !found {
		t.Fatal("no interface miss helpers were emitted")
	}
	t.Run("patterns", TestOpenInterfacePatterns)
	t.Run("private views", TestOpenInterfacePatternsKeepPrivateViews)
}
