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
	runtimeJavaSources = []string{
		"ArrayAccess.java",
		"ArrayEquality.java",
		"ArrayView.java",
		"AssignmentMismatch.java",
		"AwaitBuiltins.java",
		"AwaitNativeSupport.java",
		"AwaitProtocol.java",
		"BlockingIO.java",
		"BreakTarget.java",
		"BufferedChannel.java",
		"CallCaches.java", "Specializations.java",
		"Chan.java",
		"ChannelAwait.java",
		"ChannelBuffer.java",
		"ChannelState.java",
		"CompilerServer.java",
		"Console.java",
		"DeepStacks.java",
		"Diagnostics.java",
		"Dyn.java",
		"DynArguments.java",
		"DynArtifacts.java",
		"DynCompiler.java",
		"DynDeclarationImports.java",
		"DynDeclarations.java",
		"DynFormatting.java",
		"DynFutures.java",
		"DynGenericProfiles.java",
		"DynGenerics.java",
		"DynGlobals.java",
		"DynImports.java",
		"DynLoader.java",
		"DynLocals.java",
		"DynPackage.java", "DynSpace.java", "DynMembers.java",
		"DynParseFailure.java",
		"DynReferences.java",
		"DynResults.java",
		"DynRouting.java",
		"DynScalars.java",
		"DynSemanticTypes.java",
		"DynSource.java",
		"DynSpawns.java",
		"DynValueArguments.java",
		"DynamicComparisons.java",
		"DynamicIntegerBounds.java",
		"ErrorMembers.java",
		"Evaluations.java",
		"FieldText.java",
		"FieldValue.java",
		"FileHandle.java",
		"FileSystem.java",
		"FileText.java",
		"FloatDisplay.java",
		"FloatPowers.java",
		"ForeignGenericSlots.java",
		"ForeignInterfaceAdapters.java",
		"ForeignInterfaceCalls.java",
		"ForeignInterfaces.java",
		"ForeignOperators.java",
		"DeclaredUnions.java",
		"ForeignSlotCalls.java",
		"TextCycles.java",
		"Futures.java",
		"TaskFailures.java",
		"GeneratorRuntime.java",
		"Graphemes.java",
		"HashStorage.java",
		"HostHandles.java",
		"Identity.java",
		"IndexRanges.java",
		"IntegerLiterals.java",
		"InterfaceDemands.java",
		"InterfaceProofSites.java",
		"KernelFailure.java",
		"LateBodies.java", "LinkedLibraries.java",
		"Mutex.java",
		"NativeHint.java",
		"NativeImage.java",
		"NativeIntegers.java",
		"NativeMembers.java",
		"NativeModules.java",
		"NativeTasks.java",
		"NativeText.java",
		"NativeOS.java",
		"NativeProcess.java",
		"NominalClasses.java",
		"FloatOrder.java",
		"NominalFields.java",
		"Numerics.java",
		"OpenCalls.java",
		"OpenIterator.java",
		"OpenSpawn.java",
		"PartLinks.java",
		"PolyArguments.java",
		"PolyCalls.java",
		"PolyClosure.java",
		"ProcessIO.java",
		"ProcessState.java",
		"ProgramParts.java",
		"RawSync.java",
		"Replacements.java",
		"RuntimeABI.java",
		"ScopedCalls.java",
		"Sizes.java",
		"SlowPath.java",
		"Spinning.java",
		"ScopedGlobals.java",
		"SemanticTextLinker.java",
		"ShortBytes.java",
		"StringStorage.java",
		"Terminal.java",
		"UnicodeFold.java",
		"UnicodeFoldData.java",
		"UnicodeOrder.java",
		"UnionView.java",
		"WideDivision.java",
		"WideInteger.java",
	}
	dynClassesOnce sync.Once
	dynClasses     map[string][]byte
	dynClassesErr  error

	// The runtime of native executables, from the same sources with
	// NativeImage.IMAGE true. javac leaves out what the constant excludes, so
	// neither kind of program holds code of the other.
	imageClassesOnce sync.Once
	imageClasses     map[string][]byte
	imageClassesErr  error
)

func ensureDynClasses() (map[string][]byte, error) {
	if nativeImage {
		imageClassesOnce.Do(func() { imageClasses, imageClassesErr = withNativeOSLibrary(compileDynClasses(true)) })
		return imageClasses, imageClassesErr
	}
	dynClassesOnce.Do(func() {
		if releaseassets.Available() {
			dynClasses, dynClassesErr = embeddedRuntimeClasses()
			return
		}
		dynClasses, dynClassesErr = withNativeOSLibrary(compileDynClasses(false))
	})
	return dynClasses, dynClassesErr
}

func withNativeOSLibrary(classes map[string][]byte, err error) (map[string][]byte, error) {
	if err != nil {
		return nil, err
	}
	native, err := nativeOSLibrary(findJavac())
	if err != nil {
		return nil, err
	}
	if len(native) != 0 {
		classes[nativeOSResource] = native
	}
	return classes, nil
}

func compileDynClassesUncached(javac string, image bool) (map[string][]byte, error) {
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
		data = runtimeVariant(name, data, image)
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
	args := []string{"-source", "21", "-target", "21", "-Xlint:-options", "--add-exports", "java.base/jdk.internal.misc=ALL-UNNAMED",
		"-proc:none", "-d", outDir}
	if image {
		args = append(args, "--add-modules", graalModule, "--add-exports", graalModule+"/"+graalDirectives+"=ALL-UNNAMED")
	}
	args = append(args, sources...)
	cmd := exec.Command(javac, args...)
	if output, err := toolOutput(cmd); err != nil {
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
		name := filepath.ToSlash(rel)
		if !runtimeJavaClass(name) {
			// The cache refuses such a class, so it would never be used.
			return fmt.Errorf("runtime class %s is not named after its source file", name)
		}
		classes[name] = body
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
