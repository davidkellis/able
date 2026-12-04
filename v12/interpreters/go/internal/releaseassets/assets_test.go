package releaseassets

import (
	"archive/zip"
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// A shared ABLE_HOME needs an installed tree every user can read.
func TestInstallIsWorldReadable(t *testing.T) {
	var data bytes.Buffer
	archive := zip.NewWriter(&data)
	for name, mode := range map[string]fs.FileMode{"kernel/src/kernel.able": 0o600, "bin/tool": 0o700} {
		header := &zip.FileHeader{Name: name, Method: zip.Deflate}
		header.SetMode(mode)
		writer, err := archive.CreateHeader(header)
		if err != nil {
			t.Fatal(err)
		}
		writer.Write([]byte(name))
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	saved := bundle
	t.Cleanup(func() { bundle = saved })
	bundle = func() ([]byte, error) { return data.Bytes(), nil }
	previous := syscall.Umask(0o077)
	t.Cleanup(func() { syscall.Umask(previous) })

	root, err := Install(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]fs.FileMode{
		"":                       0o755 | fs.ModeDir,
		"kernel":                 0o755 | fs.ModeDir,
		"kernel/src":             0o755 | fs.ModeDir,
		"kernel/src/kernel.able": 0o644,
		"bin/tool":               0o755,
	} {
		info, err := os.Stat(filepath.Join(root, path))
		if err != nil {
			t.Fatal(err)
		}
		if got := info.Mode() & (fs.ModeDir | fs.ModePerm); got != want {
			t.Errorf("%s mode = %v, want %v", path, got, want)
		}
	}
}
