package releaseassets

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"embed"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
)

//go:embed payload
var payload embed.FS

func Available() bool {
	_, err := fs.Stat(payload, "payload/bundle.zip")
	return err == nil
}

func Runtime() ([]byte, error) { return payload.ReadFile("payload/runtime.jar") }

var bundle = sync.OnceValues(func() ([]byte, error) {
	return payload.ReadFile("payload/bundle.zip")
})

var digest = sync.OnceValue(func() string {
	data, err := bundle()
	if err != nil {
		return ""
	}
	return fmt.Sprintf("%x", sha256.Sum256(data))
})

// Identity names the compiler support a built program depends on: the bundled
// sources and REPL plus the embedded runtime classes. It is empty outside a
// release build.
func Identity() string {
	if !Available() {
		return ""
	}
	runtime, err := Runtime()
	if err != nil || digest() == "" {
		return ""
	}
	return fmt.Sprintf("%x", sha256.Sum256(append([]byte(digest()+"\n"), runtime...)))
}

// Install publishes the entire release payload atomically. A version of able
// always uses its own payload, including when different releases share ABLE_HOME.
func Install(home string) (string, error) {
	data, err := bundle()
	if err != nil {
		return "", err
	}
	root := filepath.Join(home, "release")
	target := filepath.Join(root, digest())
	if info, err := os.Stat(target); err == nil && info.IsDir() {
		return target, nil
	}
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return "", err
	}
	staging, err := os.MkdirTemp(root, ".install-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(staging)
	// MkdirTemp creates 0700; a shared ABLE_HOME needs a world-readable tree.
	if err := os.Chmod(staging, 0o755); err != nil {
		return "", err
	}
	for _, member := range reader.File {
		if !fs.ValidPath(member.Name) || member.Name == "." || !member.Mode().IsRegular() {
			return "", fmt.Errorf("invalid release payload entry %q", member.Name)
		}
		path := filepath.Join(staging, filepath.FromSlash(member.Name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return "", err
		}
		if err := extract(member, path, memberMode(member)); err != nil {
			return "", err
		}
	}
	if err := filepath.WalkDir(staging, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || !entry.IsDir() {
			return err
		}
		return os.Chmod(path, 0o755)
	}); err != nil {
		return "", err
	}
	if err := os.Rename(staging, target); err != nil {
		if info, statErr := os.Stat(target); statErr != nil || !info.IsDir() {
			return "", err
		}
	}
	return target, nil
}

// memberMode keeps execute permission recorded in the payload; everything is
// readable by all users and writable only by the installer.
func memberMode(member *zip.File) os.FileMode {
	if member.Mode()&0o111 != 0 {
		return 0o755
	}
	return 0o644
}

func extract(member *zip.File, path string, mode os.FileMode) error {
	input, err := member.Open()
	if err != nil {
		return err
	}
	defer input.Close()
	output, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	// The process umask may have removed bits from mode.
	if err := output.Chmod(mode); err != nil {
		output.Close()
		return err
	}
	_, copyErr := io.Copy(output, input)
	closeErr := output.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}
