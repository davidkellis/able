package programcache

import (
	"bytes"
	"crypto/sha256"
	"debug/elf"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"runtime"
)

var (
	rawBuildIDPrefix = []byte("\xff Go build ID: \"")
	rawBuildIDEnd    = []byte("\"\n \xff")
)

func CurrentToolchainIdentity(toolLabel string) (string, error) {
	executable, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("semantic image cache: locate executable: %w", err)
	}
	buildID, err := readGoBuildID(executable)
	if err != nil {
		return "", err
	}
	if buildID == "" {
		return "", fmt.Errorf("semantic image cache: executable has no Go build identity")
	}
	digest := sha256.New()
	writeString(digest, "tool-label", toolLabel)
	writeString(digest, "go-version", runtime.Version())
	writeString(digest, "go-build-id", buildID)
	return hex.EncodeToString(digest.Sum(nil)), nil
}

func readGoBuildID(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("semantic image cache: open executable: %w", err)
	}
	defer file.Close()
	prefix := make([]byte, 32<<10)
	count, err := io.ReadFull(file, prefix)
	if err != nil && err != io.ErrUnexpectedEOF {
		return "", fmt.Errorf("semantic image cache: read executable identity: %w", err)
	}
	prefix = prefix[:count]
	if id := findRawBuildID(prefix); id != "" {
		return id, nil
	}
	if !bytes.HasPrefix(prefix, []byte{0x7f, 'E', 'L', 'F'}) {
		return "", nil
	}
	return readELFBuildID(path)
}

func findRawBuildID(data []byte) string {
	start := bytes.Index(data, rawBuildIDPrefix)
	if start < 0 {
		return ""
	}
	start += len(rawBuildIDPrefix)
	end := bytes.Index(data[start:], rawBuildIDEnd)
	if end < 0 {
		return ""
	}
	return string(data[start : start+end])
}

func readELFBuildID(path string) (string, error) {
	file, err := elf.Open(path)
	if err != nil {
		return "", fmt.Errorf("semantic image cache: parse ELF executable: %w", err)
	}
	defer file.Close()
	for _, section := range file.Sections {
		if section.Type != elf.SHT_NOTE {
			continue
		}
		data, err := section.Data()
		if err != nil {
			return "", fmt.Errorf("semantic image cache: read ELF note: %w", err)
		}
		for len(data) >= 12 {
			nameSize := file.ByteOrder.Uint32(data[0:4])
			valueSize := file.ByteOrder.Uint32(data[4:8])
			noteType := file.ByteOrder.Uint32(data[8:12])
			namePadded := align4(nameSize)
			valuePadded := align4(valueSize)
			total := uint64(12) + uint64(namePadded) + uint64(valuePadded)
			if total > uint64(len(data)) {
				break
			}
			name := data[12 : 12+nameSize]
			valueStart := 12 + namePadded
			value := data[valueStart : valueStart+valueSize]
			if noteType == 4 && bytes.Equal(name, []byte{'G', 'o', 0, 0}) {
				return string(value), nil
			}
			data = data[total:]
		}
	}
	return "", nil
}

func align4(value uint32) uint32 {
	return (value + 3) &^ 3
}
