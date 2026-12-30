package graal

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
)

// dynamicUnitDirectory makes the directory of a definition's unit. Its name
// becomes the unit's package and part of its class names. It follows from the
// source path, which the runtime chooses anew for each definition, and the
// unit, so the same request always gives the same jar.
func dynamicUnitDirectory(path, unit string) (string, error) {
	if absolute, err := filepath.Abs(path); err == nil {
		path = absolute
	}
	digest := sha256.Sum256([]byte(path + "\x00" + unit))
	directory := filepath.Join(os.TempDir(), fmt.Sprintf("able-dynamic-unit-%d", binary.BigEndian.Uint64(digest[:])))
	if os.Mkdir(directory, 0o700) == nil {
		return directory, nil
	}
	// Another process compiles the same, or one was killed while it did.
	return os.MkdirTemp("", "able-dynamic-unit-")
}
