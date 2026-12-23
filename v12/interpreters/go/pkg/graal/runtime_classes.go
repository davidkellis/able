package graal

import (
	"able/interpreter-go/internal/releaseassets"

	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
)

var (
	runtimeJavaSources = []string{"Graphemes.java", "NativeProcess.java", "Terminal.java", "NativeOS.java", "FileHandle.java", "BlockingIO.java", "FileSystem.java", "FileText.java", "StringStorage.java", "ProcessIO.java", "Console.java", "ProcessState.java", "RawSync.java", "HostHandles.java", "FieldText.java", "NominalFields.java", "FieldValue.java", "SemanticTextLinker.java", "IndexRanges.java", "OpenIterator.java", "ForeignInterfaces.java", "ForeignGenericSlots.java", "ForeignInterfaceCalls.java", "ForeignInterfaceAdapters.java", "NominalClasses.java", "RuntimeABI.java", "InterfaceProofSites.java", "ArgumentCode.java", "CallProfiles.java", "Dyn.java", "DynParseFailure.java", "DynLocals.java", "DynSource.java", "DynRouting.java", "InterfaceDemands.java", "DynDeclarations.java", "DynDeclarationImports.java", "DynGenerics.java", "DynArtifacts.java", "DynSpawns.java", "DynReferences.java", "DynCompiler.java", "DynGenericProfiles.java", "ScopedGlobals.java", "NativeModules.java", "ScopedCalls.java", "DynSemanticTypes.java", "DynGlobals.java", "DynResults.java", "DynArguments.java", "DynamicComparisons.java", "DynamicIntegerBounds.java", "UnicodeOrder.java", "Identity.java", "ArrayAccess.java", "ArrayEquality.java", "DynFormatting.java", "DynScalars.java", "DynValueArguments.java", "IntegerLiterals.java", "AssignmentMismatch.java", "OpenCalls.java", "PolyClosure.java", "PolyCalls.java", "PolyArguments.java", "NativeMembers.java", "OpenSpawn.java", "ErrorMembers.java", "DynFutures.java", "DynPackage.java", "Numerics.java", "FloatDisplay.java", "FloatPowers.java", "UnicodeFold.java", "UnicodeFoldData.java", "WideInteger.java", "WideDivision.java", "Diagnostics.java", "ProgramParts.java", "DeepStacks.java", "Futures.java", "GeneratorRuntime.java", "BreakTarget.java", "KernelFailure.java", "Chan.java", "Mutex.java", "HashStorage.java", "AwaitProtocol.java", "AwaitBuiltins.java", "AwaitNativeSupport.java", "ChannelAwait.java", "ChannelBuffer.java"}
	dynClassesOnce     sync.Once
	dynClasses         map[string][]byte
	dynClassesErr      error
)

func ensureDynClasses() (map[string][]byte, error) {
	dynClassesOnce.Do(func() {
		if releaseassets.Available() {
			dynClasses, dynClassesErr = embeddedRuntimeClasses()
			return
		}
		dynClasses, dynClassesErr = compileDynClasses()
		if dynClassesErr == nil {
			native, err := nativeOSLibrary(findJavac())
			if err != nil {
				dynClassesErr = err
			} else if len(native) != 0 {
				dynClasses[nativeOSResource] = native
			}
		}
	})
	return dynClasses, dynClassesErr
}

func compileDynClassesUncached(javac string) (map[string][]byte, error) {
	dir, err := os.MkdirTemp("", "able-dyn-classes")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	srcDir := filepath.Join(dir, "src", "able", "prog")
	if err := os.MkdirAll(srcDir, 0o755); err != nil {
		return nil, err
	}
	var sources []string
	for _, name := range append(append([]string(nil), runtimeJavaSources...), "Error.java", "Outcome.java", "InterfaceView.java") {
		data, err := dynSources.ReadFile("dynruntime/" + name)
		if err != nil {
			return nil, err
		}
		if name == "NativeOS.java" {
			digest, err := nativeOSDigest(javac)
			if err != nil {
				return nil, err
			}
			data = []byte(strings.ReplaceAll(string(data), "@ABLE_NATIVE_ABI@", digest))
		}
		if err := os.WriteFile(filepath.Join(srcDir, name), data, 0o644); err != nil {
			return nil, err
		}
		sources = append(sources, filepath.Join(srcDir, name))
	}
	outDir := filepath.Join(dir, "out")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, err
	}
	// --release would hide the JDK package that ArrayAccess uses.
	args := append([]string{"-source", "21", "-target", "21", "-Xlint:-options", "--add-exports", "java.base/jdk.internal.misc=ALL-UNNAMED",
		"-proc:none", "-d", outDir}, sources...)
	cmd := exec.Command(javac, args...)
	if output, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("javac: %w\n%s", err, output)
	}
	classes := map[string][]byte{}
	err = filepath.WalkDir(outDir, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".class") {
			return nil
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(outDir, path)
		if err != nil {
			return err
		}
		if rel == filepath.FromSlash(errorClass+".class") || rel == filepath.FromSlash(outcomeClass+".class") || rel == filepath.FromSlash(interfaceViewClass+".class") {
			return nil // These compile-only declarations never replace Go-emitted ABIs.
		}
		classes[filepath.ToSlash(rel)] = body
		return nil
	})
	if err != nil {
		return nil, err
	}
	return classes, nil
}

func findJavac() string {
	if configured := os.Getenv("ABLEGRAAL_JAVAC"); configured != "" {
		return configured
	}
	home, err := os.UserHomeDir()
	if err == nil {
		candidate := filepath.Join(home, ".sdkman", "candidates", "java", "current", "bin", "javac")
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}
	if path, err := exec.LookPath("javac"); err == nil {
		return path
	}
	return ""
}

func runtimeHelperClass(name string) ([]byte, error) {
	classes, err := ensureDynClasses()
	if err != nil {
		return nil, err
	}
	body, ok := classes[name+".class"]
	if !ok {
		return nil, fmt.Errorf("runtime helper %s was not compiled", name)
	}
	return body, nil
}
