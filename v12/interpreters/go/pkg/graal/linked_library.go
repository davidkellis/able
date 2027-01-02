package graal

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"sort"
	"strings"

	"able/interpreter-go/pkg/driver"
)

// Linked libraries: a program loaded at run time does not lower a kernel or
// stdlib function that a program already loaded in the same process has. The
// running program passes the jars of those programs (-linked-library); each
// lists its library packages with the hash of their source, and the library
// functions it lowered. Such a function becomes an entry that the runtime
// links to the lowered one (dynruntime/LinkedLibraries.java).
//
// A linked body builds and tests values with the classes of its own program.
// The two programs must therefore share every library class both have, which
// the loader does only for equal images (NominalClasses): checkLinkedClasses
// makes sure of that, or the program is lowered without links.

const linkedLibraryPath = "META-INF/able-jvm-library"
const linkedLibraryHeader = "ABLE-JVM-LIBRARY-1"

type linkedLibrary struct {
	packages  map[string]string // source hash by package
	functions map[string]bool   // jvm name and descriptor
	nominals  map[string]string // image digest by class
	callers   map[string]bool   // classes that call only library functions of Program
	whole     map[string]string // source hash of the packages that it has completely
	own       map[string]string // shape of the functions of the loaded package
	unit      bool              // loaded at run time
	runtime   string            // its inventory of the runtime's classes
}

var linkedLibraries []*linkedLibrary

// linkingDisabled lowers a program without links (the fallback after
// linkedClassError).
var linkingDisabled bool

// libraryHashes are the source hashes of the library packages of the program
// being compiled. A package of unknown source is absent.
var libraryHashes map[string]string

type linkedClassError struct{ reason string }

func (e *linkedClassError) Error() string {
	return e.reason
}

func setLibraryHashes(program *driver.Program) {
	libraryHashes = map[string]string{}
	for _, module := range program.Modules {
		if module == nil || !libraryPackage(module.Package) || len(module.SourceFiles) == 0 {
			continue
		}
		hash := sha256.New()
		for _, file := range module.SourceFiles {
			fmt.Fprintf(hash, "%s\n%x\n", file.Path, file.SHA256)
		}
		libraryHashes[module.Package] = fmt.Sprintf("%x", hash.Sum(nil))
	}
}

func readLinkedLibraries(paths []string) ([]*linkedLibrary, error) {
	var libraries []*linkedLibrary
	for _, path := range paths {
		library, err := readLinkedLibrary(path)
		if err != nil {
			return nil, fmt.Errorf("linked library %s: %w", path, err)
		}
		if library != nil {
			libraries = append(libraries, library)
		}
	}
	return libraries, nil
}

// linkedLibraryLimit bounds readLibraries. A program links to itself and to the
// code that first brought a library package or class.
const linkedLibraryLimit = 32

type readLibrary struct {
	path    string
	info    os.FileInfo
	library *linkedLibrary // never changed
}

// readLibraries are the jars that the process has read, the last used last.
var readLibraries []readLibrary

// readLinkedLibrary returns nil for a program of another compiler, whose
// functions may be lowered differently.
func readLinkedLibrary(path string) (*linkedLibrary, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	at := slices.IndexFunc(readLibraries, func(known readLibrary) bool { return known.path == path })
	if at >= 0 {
		known := readLibraries[at]
		readLibraries = slices.Delete(readLibraries, at, at+1)
		if os.SameFile(known.info, info) && known.info.Size() == info.Size() && known.info.ModTime().Equal(info.ModTime()) {
			readLibraries = append(readLibraries, known)
			return known.library, nil
		}
	}
	library, err := readLibraryTables(path)
	if err == nil {
		readLibraries = append(readLibraries[max(0, len(readLibraries)+1-linkedLibraryLimit):], readLibrary{path, info, library})
	}
	return library, err
}

func readLibraryTables(path string) (*linkedLibrary, error) {
	archive, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}
	defer archive.Close()
	read := func(name string) (string, error) {
		file, err := archive.Open(name)
		if errors.Is(err, os.ErrNotExist) {
			return "", nil
		}
		if err != nil {
			return "", err
		}
		defer file.Close()
		body, err := io.ReadAll(file)
		return string(body), err
	}
	text, err := read(linkedLibraryPath)
	if err != nil {
		return nil, err
	}
	compiler, err := compilerHash()
	if err != nil {
		return nil, err
	}
	rows, ok := strings.CutPrefix(text, linkedLibraryHeader+"\n"+compiler+"\n")
	if !ok {
		return nil, nil
	}
	library := &linkedLibrary{packages: map[string]string{}, functions: map[string]bool{}, callers: map[string]bool{}, whole: map[string]string{}, own: map[string]string{}}
	for _, line := range strings.Split(rows, "\n") {
		row := strings.Split(line, "\t")
		switch {
		case len(row) == 3 && row[0] == "P":
			library.packages[row[1]] = row[2]
		case len(row) == 3 && row[0] == "F":
			library.functions[row[1]+row[2]] = true
		case len(row) == 2 && row[0] == "C":
			library.callers[row[1]] = true
		case len(row) == 3 && row[0] == "W":
			library.whole[row[1]] = row[2]
		case len(row) == 3 && row[0] == "O":
			library.own[row[1]] = row[2]
		case line == "U":
			library.unit = true
		case line != "":
			return nil, fmt.Errorf("invalid library metadata")
		}
	}
	proofs, err := read(interfaceProofsPath)
	if err != nil {
		return nil, err
	}
	library.nominals = nominalImages([]byte(proofs))
	if library.runtime, err = read(runtimeABIPath); err != nil {
		return nil, err
	}
	return library, nil
}

// nominalImages reads the image digests of a program's own nominal classes.
func nominalImages(proofs []byte) map[string]string {
	images := map[string]string{}
	for _, line := range strings.Split(string(proofs), "\n") {
		if row := strings.Split(line, "\t"); len(row) == 4 && row[0] == "C" {
			images[strings.ReplaceAll(row[1], ".", "/")] = row[3]
		}
	}
	return images
}

// activeLinkedLibraries are the libraries whose packages have the source this
// program has.
func activeLinkedLibraries() []*linkedLibrary {
	if linkingDisabled {
		return nil
	}
	var active []*linkedLibrary
	for _, library := range linkedLibraries {
		same := true
		for name, hash := range library.packages {
			if own, found := libraryHashes[name]; found && own != hash {
				same = false
			}
		}
		if same {
			active = append(active, library)
		}
	}
	return active
}

// links reports a function that a loaded program has lowered.
func (p *deadCodePlan) links(fn *fnSig) bool {
	if !p.keepsEntries() || fn.home == nil {
		return false
	}
	for _, library := range p.libraries {
		if library.packages[fn.home.full] != "" && library.functions[fn.jvm+fn.desc] {
			return libraryFunction(fn)
		}
	}
	return false
}

// libraryFunction reports a function of a library package that involves no
// type or implementation of another package. Its name then says what it is in
// every program with the same library source.
func libraryFunction(fn *fnSig) bool {
	if fn.home == nil || !libraryPackage(fn.home.full) || libraryHashes[fn.home.full] == "" || fn.exportedEntry ||
		packageInitializer(fn) || !sharesPackageState(fn.home) || !libraryNames(fn.jvm) || !libraryNames(strings.ReplaceAll(fn.desc, "/", "_")) {
		return false
	}
	seen := map[string]bool{}
	for _, typ := range append([]valType{fn.self, fn.ret}, fn.params...) {
		if !libraryType(typ, seen) {
			return false
		}
	}
	for _, typ := range fn.subst {
		if !libraryType(typ, seen) {
			return false
		}
	}
	return true
}

// sharesPackageState reports a package whose variables all programs of an
// execution share (NativeModules), so that it does not matter which program's
// function reads them. A package that is itself loaded as runtime source keeps
// its variables in cells of its own.
func sharesPackageState(home *pkgScope) bool {
	return home.types.globals == nil || nativeModuleKey(home.types.globals) != ""
}

func packageInitializer(fn *fnSig) bool {
	return fn.fn == nil || fn.fn.ID == nil || strings.HasPrefix(fn.fn.ID.Name, "$") || strings.HasPrefix(fn.jvm, "$") ||
		fn.home.types.globals != nil && fn.fn == fn.home.types.globals.init
}

// libraryNames reports whether every declared type in a JVM name belongs to a
// library package: `able_prog_S_p<hex of the package>_Name`, also with I or U.
func libraryNames(name string) bool {
	const prefix = "able_prog_"
	for {
		start := strings.Index(name, prefix)
		if start < 0 {
			return true
		}
		name = name[start+len(prefix):]
		if len(name) < 2 || !strings.Contains("SIU", name[:1]) || name[1] != '_' {
			continue
		}
		if !strings.HasPrefix(name[2:], "p61626c652e") { // "able."
			return false
		}
	}
}

func libraryType(typ valType, seen map[string]bool) bool {
	if typ.class != "" {
		key := fmt.Sprint(typ.kind, typ.class, dictionarySpecKey(typ))
		if seen[key] {
			return true
		}
		seen[key] = true
		if !libraryNames(strings.ReplaceAll(typ.class, "/", "_")) {
			return false
		}
	}
	if typ.polySource != nil || typ.constructor != nil {
		return false
	}
	for _, dictionary := range typ.dictionaries {
		implementation := dictionary.implementation
		if implementation == nil || implementation.site == nil || implementation.site.home == nil || !libraryPackage(implementation.site.home.full) {
			return false
		}
	}
	parts := append(append([]valType(nil), typ.arguments...), typ.variants...)
	if typ.elem != nil {
		parts = append(parts, *typ.elem)
	}
	for _, part := range parts {
		if !libraryType(part, seen) {
			return false
		}
	}
	return true
}

// linkedLibraryMetadata lists what later programs can link to. A program
// without library functions still has library classes they must share; one
// compiled without the kernel has neither.
func linkedLibraryMetadata(classes map[string][]byte) error {
	if !activeDeadCode.keepsEntries() || linkingDisabled || len(libraryHashes) == 0 {
		return nil
	}
	var rows []string
	packages := map[string]bool{}
	for _, fn := range activeDeadCode.late.lowered {
		if libraryFunction(fn) {
			packages[fn.home.full] = true
			rows = append(rows, "F\t"+fn.jvm+"\t"+fn.desc)
		}
	}
	compiler, err := compilerHash()
	if err != nil {
		return err
	}
	callers, err := libraryCallers(classes)
	if err != nil {
		return err
	}
	for _, name := range callers {
		rows = append(rows, "C\t"+name)
	}
	for name := range packages {
		rows = append(rows, "P\t"+name+"\t"+libraryHashes[name])
	}
	if activeDeadCode.unit {
		rows = append(rows, "U")
		for _, fn := range activeDeadCode.late.lowered {
			if unitFunction(fn) {
				rows = append(rows, "O\t"+fn.jvm+"\t"+callerShape(fn))
			}
		}
	}
	if !activeDeadCode.inLibraries && !narrowRequest() {
		for name, hash := range libraryHashes {
			rows = append(rows, "W\t"+name+"\t"+hash)
		}
	}
	sort.Strings(rows)
	classes[linkedLibraryPath] = []byte(linkedLibraryHeader + "\n" + compiler + "\n" + strings.Join(rows, "\n") + "\n")
	return nil
}

// unitFunction reports a function of the loaded package itself, which has one
// shape for all its callers.
func unitFunction(fn *fnSig) bool {
	return fn.home != nil && !libraryPackage(fn.home.full) && fn.fn != nil && fn.fn.ID != nil && !fn.generic && len(fn.subst) == 0 &&
		!packageInitializer(fn) && compilingUnit.named(sourceFile(fn.fn, fn.home.full))
}

// callerShape is what a caller of a function must agree with it about.
func callerShape(fn *fnSig) string { return fn.desc + dynamicFunctionABI(fn) }

// libraryCallers lists the nominal classes that call Program, and only its
// library functions: another program with the same class has the same ones.
func libraryCallers(classes map[string][]byte) ([]string, error) {
	named := map[string]*fnSig{}
	for _, list := range [][]*fnSig{activeDeadCode.late.lowered, activeDeadCode.late.functions} {
		for _, fn := range list {
			named[fn.jvm] = fn
		}
	}
	known := map[string]bool{}
	isLibrary := func(name string) bool {
		answer, found := known[name]
		if !found {
			answer = named[name] != nil && libraryFunction(named[name])
			known[name] = answer
		}
		return answer
	}
	var callers []string
	for name := range nominalImages(classes[interfaceProofsPath]) {
		body := classes[name+".class"]
		if body == nil {
			continue
		}
		file, err := readClassFile(body)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		library := len(file.programCalls) != 0
		for _, call := range file.programCalls {
			library = library && isLibrary(call)
		}
		if library {
			callers = append(callers, name)
		}
	}
	return callers, nil
}

// checkLinkedClasses verifies that the loader can share every library class
// this program and a linked one both have.
func (p *deadCodePlan) checkLinkedClasses(classes map[string][]byte) error {
	if p == nil || len(p.libraries) == 0 {
		return nil
	}
	own := nominalImages(classes[interfaceProofsPath])
	shared := map[string]bool{}
	for _, inventory := range []string{runtimeABIPath, kernelArrayABIPath} {
		for _, line := range strings.Split(string(classes[inventory]), "\n") {
			if name, _, found := strings.Cut(line, "\t"); found {
				shared[strings.ReplaceAll(name, ".", "/")] = true
			}
		}
	}
	callers := map[string]bool{}
	names, err := libraryCallers(classes)
	if err != nil {
		return err
	}
	for _, name := range names {
		callers[name] = true
	}
	dependencies := map[string][]string{}
	for name := range own {
		if body := classes[name+".class"]; body != nil && !shared[name] {
			file, err := readClassFile(body)
			if err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
			dependencies[name] = file.classes
		}
	}
	// A class that involves a type of another package is not a library's.
	foreign := spread(dependencies, func(name string) bool { return !libraryNames(strings.ReplaceAll(name, "/", "_")) })
	for _, library := range p.libraries {
		differs := spread(dependencies, func(name string) bool {
			switch {
			case shared[name]:
				return false
			case name == programClass || strings.HasPrefix(name, programClass+"$"):
				return false // the callers are checked below
			case own[name] == "" && classes[name+".class"] == nil && p.linkedImage(name) != "":
				return false // the jar leaves it to the program that has it
			case own[name] == "" || library.nominals[name] != own[name]:
				return true
			}
			for _, needed := range dependencies[name] {
				if needed == programClass || strings.HasPrefix(needed, programClass+"$") {
					return !callers[name] || !library.callers[name]
				}
			}
			return false
		})
		for name := range dependencies {
			// A projection is code, not the class of a value.
			if library.nominals[name] != "" && differs[name] && !foreign[name] && !strings.HasPrefix(name, "able/prog/SemanticProject_") {
				return &linkedClassError{"library class " + name + " differs from the one already loaded"}
			}
		}
	}
	return nil
}

// spread returns the classes that hold a property or depend on one that does.
func spread(dependencies map[string][]string, holds func(string) bool) map[string]bool {
	result := map[string]bool{}
	users := map[string][]string{}
	var pending []string
	add := func(name string) {
		if !result[name] {
			result[name] = true
			pending = append(pending, name)
		}
	}
	for name, needed := range dependencies {
		for _, other := range append([]string{name}, needed...) {
			users[other] = append(users[other], name)
			if !result[other] && holds(other) {
				add(other)
			}
		}
	}
	for len(pending) != 0 {
		name := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		for _, user := range users[name] {
			add(user)
		}
	}
	return result
}

var classDescriptor = regexp.MustCompile(`L(able/prog/[^;]+);`)

type classFileReferences struct {
	classes      []string // generated classes, as NominalClasses.dependencies lists them
	programCalls []string // methods of Program
}

func readClassFile(body []byte) (classFileReferences, error) {
	invalid := errors.New("invalid class file")
	if len(body) < 10 || binary.BigEndian.Uint32(body) != 0xcafebabe {
		return classFileReferences{}, invalid
	}
	count := int(binary.BigEndian.Uint16(body[8:]))
	text := make([][]byte, count)
	pairs := make([][2]int, count) // class, name-and-type and member entries
	var classes, methods []int
	at := 10
	for i := 1; i < count; i++ {
		if at+5 > len(body) {
			return classFileReferences{}, invalid
		}
		first, second := int(binary.BigEndian.Uint16(body[at+1:])), int(binary.BigEndian.Uint16(body[at+3:]))
		switch body[at] {
		case 1:
			if at+3+first > len(body) {
				return classFileReferences{}, invalid
			}
			text[i] = body[at+3 : at+3+first]
			at += 3 + first
		case 10, 11:
			methods = append(methods, i)
			pairs[i] = [2]int{first, second}
			at += 5
		case 3, 4, 9, 12, 17, 18:
			pairs[i] = [2]int{first, second}
			at += 5
		case 5, 6:
			at += 9
			i++
		case 7:
			classes = append(classes, first)
			pairs[i] = [2]int{first}
			at += 3
		case 8, 16, 19, 20:
			at += 3
		case 15:
			at += 4
		default:
			return classFileReferences{}, invalid
		}
	}
	entry := func(index int) []byte {
		if index < 0 || index >= count {
			return nil
		}
		return text[index]
	}
	names := map[string]bool{}
	for _, index := range classes {
		if bytes.HasPrefix(entry(index), []byte("able/prog/")) {
			names[string(entry(index))] = true
		}
	}
	for _, value := range text {
		for _, match := range classDescriptor.FindAllSubmatch(value, -1) {
			names[string(match[1])] = true
		}
	}
	calls := map[string]bool{}
	for _, index := range methods {
		owner, member := pairs[index][0], pairs[index][1]
		if owner >= count || member >= count {
			return classFileReferences{}, invalid
		}
		if string(entry(pairs[owner][0])) == programClass {
			calls[string(entry(pairs[member][0]))] = true
		}
	}
	return classFileReferences{classes: sortedKeys(names), programCalls: sortedKeys(calls)}, nil
}
