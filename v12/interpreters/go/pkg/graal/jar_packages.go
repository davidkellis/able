package graal

import (
	"archive/zip"
	"fmt"
	"io"
	"strings"
)

// JarPackages lists the packages ("java/net/http") of all classes that a jar's
// classes mention, their own included.
func JarPackages(path string) (map[string]bool, error) {
	jar, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}
	defer jar.Close()
	packages := map[string]bool{}
	for _, entry := range jar.File {
		if !strings.HasSuffix(entry.Name, ".class") {
			continue
		}
		body, err := readZipEntry(entry)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", entry.Name, err)
		}
		texts, err := classFileStrings(body)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", entry.Name, err)
		}
		for _, text := range texts {
			notePackages(text, packages)
		}
	}
	return packages, nil
}

// notePackages adds the packages of the class names in a constant, which is a
// name, a descriptor (`(ILjava/util/List;)V`), a signature or any other text.
func notePackages(text string, packages map[string]bool) {
	for _, name := range strings.FieldsFunc(text, func(r rune) bool { return strings.ContainsRune(";<>:()[.", r) }) {
		first, last := strings.Index(name, "/"), strings.LastIndex(name, "/")
		if first <= 0 {
			continue
		}
		packages[name[:last]] = true
		// In a descriptor the letters of primitive types come before the L.
		if start := strings.Index(name[:first], "L"); start >= 0 {
			packages[name[start+1:last]] = true
		}
	}
}

func readZipEntry(entry *zip.File) ([]byte, error) {
	in, err := entry.Open()
	if err != nil {
		return nil, err
	}
	defer in.Close()
	return io.ReadAll(in)
}
