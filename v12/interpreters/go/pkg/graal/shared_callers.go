package graal

import (
	"crypto/sha256"
	"fmt"
	"sort"
	"strings"

	"able/interpreter-go/pkg/driver"
)

// The class of a struct that implements Error calls its methods in Program,
// and two programs have two Programs. With equal sources of the packages those
// methods are in, the class is still one type for both, so that a
// `case f: Fail` of one matches a value of the other; the methods then run in
// the program that had the class first. All programs of an execution share the
// variables of source packages. Only a package that is itself loaded with
// `dynimport` has its own; its error methods see those of the first program,
// as other methods called there do. This file lists the classes with a digest
// of what they call.
const sharedCallersPath = "META-INF/able-jvm-shared-callers"

// packageSources are digests of each source package and all it imports.
var packageSources map[string]string

func setPackageSources(program *driver.Program) {
	modules := map[string]*driver.Module{}
	for _, module := range program.Modules {
		if module != nil && len(module.SourceFiles) != 0 {
			modules[module.Package] = module
		}
	}
	packageSources = map[string]string{}
	for name := range modules {
		seen := map[string]bool{}
		var visit func(string)
		visit = func(name string) {
			if seen[name] {
				return
			}
			seen[name] = true
			if module := modules[name]; module != nil {
				for _, imported := range module.Imports {
					visit(imported)
				}
			}
		}
		visit(name)
		digest := sha256.New()
		for _, name := range sortedKeys(seen) {
			fmt.Fprintf(digest, "package %s\n", name)
			if module := modules[name]; module != nil {
				for _, file := range module.SourceFiles {
					fmt.Fprintf(digest, "%s\n%x\n", file.Path, file.SHA256)
				}
			}
		}
		packageSources[name] = fmt.Sprintf("%x", digest.Sum(nil))
	}
}

func sharedCallersMetadata(classes map[string][]byte) error {
	if !activeDeadCode.keepsEntries() {
		return nil
	}
	sources := map[string]string{}
	for _, list := range [][]*fnSig{activeDeadCode.late.lowered, activeDeadCode.late.functions} {
		for _, fn := range list {
			if fn.home != nil && !fn.exportedEntry && !packageInitializer(fn) {
				sources[fn.jvm] = packageSources[fn.home.full]
			}
		}
	}
	compiler, err := compilerHash()
	if err != nil {
		return err
	}
	var rows []string
	for name := range nominalImages(classes[interfaceProofsPath]) {
		if classes[name+".class"] == nil || strings.HasPrefix(name, "able/prog/SemanticProject_") {
			continue
		}
		file, err := readClassFile(classes[name+".class"])
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		digest, shared := sha256.New(), len(file.programCalls) != 0
		fmt.Fprintln(digest, compiler)
		sort.Strings(file.programCalls)
		for _, call := range file.programCalls {
			shared = shared && sources[call] != ""
			fmt.Fprintln(digest, call, sources[call])
		}
		if shared {
			rows = append(rows, fmt.Sprintf("%s\t%x", strings.ReplaceAll(name, "/", "."), digest.Sum(nil)))
		}
	}
	sort.Strings(rows)
	classes[sharedCallersPath] = []byte("ABLE-JVM-SHARED-CALLERS-1\n" + strings.Join(rows, "\n") + "\n")
	return nil
}
