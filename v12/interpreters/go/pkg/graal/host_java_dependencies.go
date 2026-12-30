package graal

import (
	"encoding/binary"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const hostJavaPackage = "able/prog/"

// hostClasspath is what javac may see: the class files of the program and the
// names of its other entries.
type hostClasspath struct {
	names []string
	entry func(name string) ([]byte, error) // nil for a name not in names
}

func mapClasspath(files map[string][]byte) hostClasspath {
	return hostClasspath{sortedKeys(files), func(name string) ([]byte, error) { return files[name], nil }}
}

func (c hostClasspath) all() (map[string][]byte, error) {
	files := map[string][]byte{}
	for _, name := range c.names {
		body, err := c.entry(name)
		if err != nil {
			return nil, err
		}
		files[name] = body
	}
	return files, nil
}

// hostJavaDependencies returns the classpath entries javac can observe while
// compiling sources: entries a source name can resolve to, closed over class
// file references, member classes and enclosing classes. Entries outside the
// generated package are always included.
func hostJavaDependencies(classes hostClasspath, sources map[string][]byte) (map[string][]byte, error) {
	names := make([]string, 0, len(classes.names))
	for _, name := range classes.names {
		upper := strings.ToUpper(name)
		// Archive metadata can change how the classpath is read.
		if upper == "META-INF/MANIFEST.MF" || strings.HasPrefix(upper, "META-INF/VERSIONS/") {
			return nil, fmt.Errorf("classpath carries archive metadata")
		}
		if strings.HasSuffix(name, ".class") {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	tokens := javaSourceTokens(sources)
	deps := map[string][]byte{}
	var queue []string
	var failure error
	include := func(name string) {
		if _, done := deps[name]; done {
			return
		}
		if !strings.HasSuffix(name, ".class") {
			return
		}
		body, err := classes.entry(name)
		if err != nil && failure == nil {
			failure = err
		}
		if body != nil {
			deps[name] = body
			queue = append(queue, name)
		}
	}
	include(hostJavaPackage + "package-info.class")
	for _, name := range names {
		rel, inPackage := strings.CutPrefix(strings.TrimSuffix(name, ".class"), hostJavaPackage)
		if !inPackage {
			include(name)
			continue
		}
		// Any lookup of a class, qualified or imported, spells its simple name.
		rel = rel[strings.LastIndex(rel, "/")+1:]
		for i := 1; i <= len(rel); i++ {
			if (i == len(rel) || rel[i] == '$') && tokens[rel[:i]] {
				include(name)
				break
			}
		}
	}
	for len(queue) > 0 {
		name := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		base := strings.TrimSuffix(name, ".class")
		for i := len(hostJavaPackage); i < len(base); i++ {
			if base[i] == '$' {
				include(base[:i] + ".class") // enclosing classes
			}
		}
		members := base + "$"
		for i := sort.SearchStrings(names, members); i < len(names) && strings.HasPrefix(names[i], members); i++ {
			include(names[i])
		}
		texts, err := classFileStrings(deps[name])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		for _, text := range texts {
			for _, reference := range classReferences(text) {
				include(reference + ".class")
			}
		}
	}
	return deps, failure
}

// classReferences finds generated-package binary names in a constant. Generic
// signatures may continue a name with type arguments or an inner suffix; the
// member closure covers those inner classes.
func classReferences(text string) []string {
	var out []string
	for {
		start := strings.Index(text, hostJavaPackage)
		if start < 0 {
			return out
		}
		end := start + len(hostJavaPackage)
		for end < len(text) && !strings.ContainsRune(";<>.:()[", rune(text[end])) {
			end++
		}
		out = append(out, text[start:end])
		text = text[end:]
	}
}

// javaSourceTokens over-approximates the identifiers of Java sources: unicode
// escapes are read both raw and translated, ignorable characters are dropped,
// and every non-ASCII rune is treated as an identifier character.
func javaSourceTokens(sources map[string][]byte) map[string]bool {
	tokens := map[string]bool{}
	for _, body := range sources {
		text := string(body)
		for _, variant := range []string{text, translateUnicodeEscapes(text)} {
			var current strings.Builder
			flush := func() {
				if current.Len() > 0 {
					tokens[current.String()] = true
					current.Reset()
				}
			}
			for _, r := range variant {
				switch {
				case javaIdentifierIgnorable(r):
				case r == '_' || r == '$' || r >= utf8.RuneSelf || r < utf8.RuneSelf && (unicode.IsLetter(r) || unicode.IsDigit(r)):
					current.WriteRune(r)
				default:
					flush()
				}
			}
			flush()
		}
	}
	return tokens
}

func javaIdentifierIgnorable(r rune) bool {
	return r <= 8 || r >= 0x0e && r <= 0x1b || r >= 0x7f && r <= 0x9f || unicode.Is(unicode.Cf, r)
}

func translateUnicodeEscapes(text string) string {
	if !strings.Contains(text, `\u`) {
		return text
	}
	var out strings.Builder
	for i := 0; i < len(text); i++ {
		if text[i] == '\\' && i+1 < len(text) && text[i+1] == 'u' {
			j := i + 1
			for j < len(text) && text[j] == 'u' {
				j++
			}
			if j+4 <= len(text) {
				if value, err := strconv.ParseUint(text[j:j+4], 16, 32); err == nil {
					out.WriteRune(rune(value))
					i = j + 3
					continue
				}
			}
		}
		out.WriteByte(text[i])
	}
	return out.String()
}

// classFileStrings returns the CONSTANT_Utf8 entries of a class file.
func classFileStrings(body []byte) ([]string, error) {
	if len(body) < 10 || binary.BigEndian.Uint32(body) != 0xcafebabe {
		return nil, fmt.Errorf("not a class file")
	}
	count := int(binary.BigEndian.Uint16(body[8:]))
	offset := 10
	var out []string
	for index := 1; index < count; index++ {
		if offset >= len(body) {
			return nil, fmt.Errorf("truncated constant pool")
		}
		tag := body[offset]
		offset++
		size := 0
		switch tag {
		case 1:
			if offset+2 > len(body) {
				return nil, fmt.Errorf("truncated constant pool")
			}
			length := int(binary.BigEndian.Uint16(body[offset:]))
			offset += 2
			if offset+length > len(body) {
				return nil, fmt.Errorf("truncated constant pool")
			}
			out = append(out, string(body[offset:offset+length]))
			offset += length
			continue
		case 7, 8, 16, 19, 20:
			size = 2
		case 15:
			size = 3
		case 3, 4, 9, 10, 11, 12, 17, 18:
			size = 4
		case 5, 6:
			size = 8
			index++
		default:
			return nil, fmt.Errorf("constant pool tag %d", tag)
		}
		offset += size
	}
	if offset > len(body) {
		return nil, fmt.Errorf("truncated constant pool")
	}
	return out, nil
}
