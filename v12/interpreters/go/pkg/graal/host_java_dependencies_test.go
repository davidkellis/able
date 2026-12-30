package graal

import (
	"encoding/binary"
	"maps"
	"slices"
	"testing"
)

// testClassFile is a class file whose constant pool holds texts (and a long,
// which occupies two slots); nothing after the pool is read.
func testClassFile(texts ...string) []byte {
	body := binary.BigEndian.AppendUint32(nil, 0xcafebabe)
	body = append(body, 0, 0, 0, 65)
	body = binary.BigEndian.AppendUint16(body, uint16(len(texts)+3))
	body = append(body, 5, 0, 0, 0, 0, 0, 0, 0, 1)
	for _, text := range texts {
		body = append(body, 1)
		body = binary.BigEndian.AppendUint16(body, uint16(len(text)))
		body = append(body, text...)
	}
	return append(body, 0, 0, 0, 0, 0, 0)
}

func hostJavaTestClasspath() map[string][]byte {
	return map[string][]byte{
		"able/prog/Outcome.class":              testClassFile("able/prog/Outcome", "()Lable/prog/Error;"),
		"able/prog/Error.class":                testClassFile("able/prog/Error", "Lable/prog/Shape<TT;>.Part;"),
		"able/prog/Error$Inner.class":          testClassFile("able/prog/Error$Inner"),
		"able/prog/Shape.class":                testClassFile("able/prog/Shape"),
		"able/prog/Shape$Part.class":           testClassFile("able/prog/Shape$Part"),
		"able/prog/HostHandles$IoHandle.class": testClassFile("able/prog/HostHandles$IoHandle"),
		"able/prog/HostHandles.class":          testClassFile("able/prog/HostHandles"),
		"able/prog/sub/Outcome.class":          testClassFile("able/prog/sub/Outcome"),
		"able/prog/Unrelated.class":            testClassFile("able/prog/Unrelated"),
		"able/prog/able/prog/Fn.class":         testClassFile("able/prog/able/prog/Fn"),
		"META-INF/able-source-sites":           []byte("per-program metadata"),
	}
}

func hostJavaTestSources() map[string][]byte {
	return map[string][]byte{"Host_x.java": []byte(`package able.prog;
public final class Host_x { static Outcome run(HostHandles.IoHandle handle, String text) { return null; } }`)}
}

func TestHostJavaDependenciesObservableClasspath(t *testing.T) {
	deps, err := hostJavaDependencies(mapClasspath(hostJavaTestClasspath()), hostJavaTestSources())
	if err != nil {
		t.Fatal(err)
	}
	got := slices.Sorted(maps.Keys(deps))
	want := []string{
		"able/prog/Error$Inner.class", "able/prog/Error.class", "able/prog/HostHandles$IoHandle.class",
		"able/prog/HostHandles.class", "able/prog/Outcome.class", "able/prog/Shape$Part.class",
		"able/prog/Shape.class", "able/prog/sub/Outcome.class",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("dependencies %v, want %v", got, want)
	}
	escaped := map[string][]byte{"Host_y.java": []byte(`class Host_y { Unrelated u; }`)}
	deps, err = hostJavaDependencies(mapClasspath(hostJavaTestClasspath()), escaped)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := deps["able/prog/Unrelated.class"]; !ok {
		t.Fatal("unicode-escaped name was not observed")
	}
	manifest := hostJavaTestClasspath()
	manifest["META-INF/MANIFEST.MF"] = []byte("Class-Path: elsewhere.jar\n")
	if _, err := hostJavaDependencies(mapClasspath(manifest), hostJavaTestSources()); err == nil {
		t.Fatal("archive metadata must bypass the cache")
	}
}

func TestHostJavaCacheKeyFollowsObservableInputs(t *testing.T) {
	javac := findJavac()
	if javac == "" {
		t.Skip("javac is required")
	}
	t.Setenv("ABLEGRAAL_HOST_JAVA_CACHE", t.TempDir())
	compiler := hostJavaCompiler{command: javac, options: []string{"--release", "21"}}
	key := func(classes map[string][]byte, sources map[string][]byte, compiler hostJavaCompiler) string {
		t.Helper()
		_, key, _, err := hostJavaCachePath(compiler, mapClasspath(classes), sources)
		if err != nil {
			t.Fatal(err)
		}
		return key
	}
	base := key(hostJavaTestClasspath(), hostJavaTestSources(), compiler)
	unrelated := hostJavaTestClasspath()
	unrelated["able/prog/Unrelated.class"] = testClassFile("able/prog/Unrelated", "changed")
	unrelated["able/prog/Program.class"] = testClassFile("able/prog/Program")
	unrelated["META-INF/able-source-sites"] = []byte("other metadata")
	if key(unrelated, hostJavaTestSources(), compiler) != base {
		t.Fatal("unobservable classpath entries changed the key")
	}
	for name, change := range map[string]func(map[string][]byte){
		"referenced class": func(c map[string][]byte) {
			c["able/prog/Shape$Part.class"] = testClassFile("able/prog/Shape$Part", "x")
		},
		"shadowing class": func(c map[string][]byte) { c["able/prog/String.class"] = testClassFile("able/prog/String") },
		"removed class":   func(c map[string][]byte) { delete(c, "able/prog/Error$Inner.class") },
		"foreign package": func(c map[string][]byte) { c["other/Thing.class"] = testClassFile("other/Thing") },
	} {
		classes := hostJavaTestClasspath()
		change(classes)
		if key(classes, hostJavaTestSources(), compiler) == base {
			t.Fatalf("%s did not change the key", name)
		}
	}
	changed := hostJavaTestSources()
	changed["Host_x.java"] = append(changed["Host_x.java"], ' ')
	if key(hostJavaTestClasspath(), changed, compiler) == base {
		t.Fatal("source change did not change the key")
	}
	if key(hostJavaTestClasspath(), hostJavaTestSources(), hostJavaCompiler{javac, []string{"--release", "22"}}) == base {
		t.Fatal("option change did not change the key")
	}
	t.Setenv("JDK_JAVAC_OPTIONS", "-g")
	if key(hostJavaTestClasspath(), hostJavaTestSources(), compiler) == base {
		t.Fatal("javac environment did not change the key")
	}
}
