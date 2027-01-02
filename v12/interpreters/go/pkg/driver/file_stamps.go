package driver

import (
	"crypto/sha256"
	"os"
	"sync"
	"time"
)

// fileStamp tells without reading a file that it is as it was.
type fileStamp struct {
	info os.FileInfo
	read time.Time // just before the file was read
}

// settled is how long a file must have been as it is. Two changes that follow
// each other faster can leave the same time.
const settled = 2 * time.Second

func (s fileStamp) same(info os.FileInfo) bool {
	return s.info != nil && os.SameFile(s.info, info) && s.info.Size() == info.Size() && s.info.ModTime().Equal(info.ModTime()) &&
		s.read.Sub(info.ModTime()) > settled
}

type stampedFile struct {
	stamp    fileStamp
	declared []string // the package it declares
	sum      [sha256.Size]byte
	summed   bool
}

// stampedFiles has what is known of source files. A compile server asks for
// those of the library again and again.
var stampedFiles = struct {
	sync.Mutex
	byPath map[string]stampedFile
}{byPath: map[string]stampedFile{}}

const stampedFileLimit = 4096

func stamped(path string) (stampedFile, os.FileInfo) {
	info, err := os.Stat(path)
	if err != nil {
		return stampedFile{}, nil
	}
	stampedFiles.Lock()
	defer stampedFiles.Unlock()
	if known, found := stampedFiles.byPath[path]; found && known.stamp.same(info) {
		return known, info
	}
	return stampedFile{}, info
}

func keepStamped(path string, file stampedFile) {
	stampedFiles.Lock()
	defer stampedFiles.Unlock()
	if len(stampedFiles.byPath) >= stampedFileLimit {
		clear(stampedFiles.byPath)
	}
	stampedFiles.byPath[path] = file
}

// declaredPackage is scanPackageDeclaration for files that seldom change.
func declaredPackage(path string) ([]string, error) {
	known, info := stamped(path)
	if known.stamp.info != nil {
		return known.declared, nil
	}
	start := time.Now()
	declared, err := scanPackageDeclaration(path)
	if err == nil && info != nil {
		keepStamped(path, stampedFile{stamp: fileStamp{info, start}, declared: declared})
	}
	return declared, err
}

// hasContent reports whether a file has the content that was hashed before.
func hasContent(path string, snapshot SourceFileSnapshot) bool {
	known, info := stamped(path)
	if info == nil || info.Size() != snapshot.Bytes {
		return false
	}
	if known.summed {
		return known.sum == snapshot.SHA256
	}
	start := time.Now()
	source, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	sum := sha256.Sum256(source)
	if known.stamp.info != nil {
		known.sum, known.summed = sum, true
		known.stamp.read = start
		keepStamped(path, known)
	}
	return sum == snapshot.SHA256
}
