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

// Install publishes the entire release payload atomically. A version of able
// always uses its own payload, including when different releases share ABLE_HOME.
func Install(home string) (string, error) {
	data, err := bundle()
	if err != nil {
		return "", err
	}
	root := filepath.Join(home, "release")
	target := filepath.Join(root, fmt.Sprintf("%x", sha256.Sum256(data)))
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
	for _, member := range reader.File {
		if !fs.ValidPath(member.Name) || member.Name == "." || !member.Mode().IsRegular() {
			return "", fmt.Errorf("invalid release payload entry %q", member.Name)
		}
		path := filepath.Join(staging, filepath.FromSlash(member.Name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return "", err
		}
		if err := extract(member, path); err != nil {
			return "", err
		}
	}
	if err := os.Rename(staging, target); err != nil {
		if info, statErr := os.Stat(target); statErr != nil || !info.IsDir() {
			return "", err
		}
	}
	return target, nil
}

func extract(member *zip.File, path string) error {
	input, err := member.Open()
	if err != nil {
		return err
	}
	defer input.Close()
	output, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(output, input)
	closeErr := output.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}
