package graal

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"testing"
)

func TestJarMetadataKeepsEarlierEntries(t *testing.T) {
	for _, stored := range []bool{false, true} {
		previous := storedJars
		storedJars = stored
		body, err := jarBytes(map[string][]byte{"a/One.class": []byte("one"), "b/Two.class": bytes.Repeat([]byte("two"), 5000)})
		for i := 0; i < 3 && err == nil; i++ {
			body, err = withJarMetadata(body, fmt.Sprintf("META-INF/extra-%d", i), []byte(fmt.Sprint("value ", i)))
		}
		storedJars = previous
		if err != nil {
			t.Fatal(err)
		}
		archive, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
		if err != nil {
			t.Fatal(err)
		}
		got := ""
		for _, file := range archive.File {
			reader, err := file.Open()
			if err != nil {
				t.Fatal(file.Name, err)
			}
			text, err := io.ReadAll(reader) // checks the sum
			if err != nil {
				t.Fatal(file.Name, err)
			}
			got += fmt.Sprintf("%s %d;", file.Name, len(text))
		}
		if want := "META-INF/MANIFEST.MF 159;a/One.class 3;b/Two.class 15000;META-INF/extra-0 7;META-INF/extra-1 7;META-INF/extra-2 7;"; got != want {
			t.Fatalf("stored %v: got %s, want %s", stored, got, want)
		}
	}
	if _, err := withJarMetadata([]byte("no jar"), "x", nil); err == nil {
		t.Fatal("added an entry to what is no jar")
	}
}

func TestLibraryNames(t *testing.T) {
	for name, want := range map[string]bool{
		"len": true, "able_prog_Array_i32": true, "map_able_prog_S_p61626c652e74696d65_Instant": true,
		"map_able_prog_S_p67616d65_Player": false, "map_able_prog_I_Shape": false,
		"f_able_prog_S_p61626c652e74696d65_Instant_able_prog_U_p67616d65_Move": false, "able_prog_S": true,
	} {
		if got := libraryNames(name); got != want {
			t.Errorf("%s: %v", name, got)
		}
	}
}
