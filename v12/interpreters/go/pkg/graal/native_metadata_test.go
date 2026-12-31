package graal

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// nativeRun records what a program finds by name, with the agent of GraalVM
// that watches the JVM. Everything in it must be in the metadata of the jar.
type nativeRun struct{ dir string }

func nativeTrace(t *testing.T, java string) *nativeRun {
	t.Helper()
	real, err := filepath.EvalSymlinks(java)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(filepath.Dir(real)), "lib", "libnative-image-agent.so")); err != nil {
		t.Skip("this JDK has no native-image agent")
	}
	return &nativeRun{t.TempDir()}
}

func (n *nativeRun) option() string {
	return "-agentlib:native-image-agent=config-output-dir=" + n.dir
}

type tracedMetadata struct {
	Reflection []struct {
		Type    any  `json:"type"`
		JNI     bool `json:"jniAccessible"`
		Methods []struct {
			Name       string   `json:"name"`
			Parameters []string `json:"parameterTypes"`
		} `json:"methods"`
		Fields []struct {
			Name string `json:"name"`
		} `json:"fields"`
		AllFields       bool `json:"allDeclaredFields"`
		AllConstructors bool `json:"allDeclaredConstructors"`
	} `json:"reflection"`
	Resources []struct {
		Glob string `json:"glob"`
	} `json:"resources"`
	Foreign map[string][]any `json:"foreign"`
}

// names are the things listed, one string each.
func (m tracedMetadata) names() map[string]bool {
	names := map[string]bool{}
	for _, row := range m.Reflection {
		name, isName := row.Type.(string)
		if !isName {
			body, _ := json.Marshal(row.Type)
			name = string(body)
		}
		if row.JNI {
			name = "jni " + name
		}
		names[name] = true
		for _, method := range row.Methods {
			names[name+"."+method.Name+"("+strings.Join(method.Parameters, ",")+")"] = true
		}
		for _, field := range row.Fields {
			names[name+"."+field.Name] = true
		}
		if row.AllFields {
			names[name+".*"] = true
		}
		if row.AllConstructors {
			names[name+".<init>*"] = true
		}
	}
	for _, resource := range m.Resources {
		names["resource "+resource.Glob] = true
	}
	return names
}

func (m tracedMetadata) lists(name string) bool {
	if resource, isResource := strings.CutPrefix(name, "resource "); isResource {
		for _, row := range m.Resources {
			if matches, err := path.Match(row.Glob, resource); err == nil && matches {
				return true
			}
		}
		return false
	}
	names := m.names()
	owner, member, _ := cutLast(name, ".")
	return names[name] || names[owner+".*"] && !strings.Contains(member, "(") || names[owner+".<init>*"] && strings.HasPrefix(member, "<init>(")
}

func cutLast(text, separator string) (string, string, bool) {
	bracket := strings.IndexByte(text, '(')
	if bracket < 0 {
		bracket = len(text)
	}
	at := strings.LastIndex(text[:bracket], separator)
	if at < 0 {
		return text, "", false
	}
	return text[:at], text[at+1:], true
}

// Names that an executable does not look up, or that the image builder lists
// by itself: how the JVM reads jars and Strings, and the services of
// java.security, the texts of its locales, and Unsafe, which it replaces.
var nativeAutomatic = regexp.MustCompile(`^(jni )?(sun\.security\.|sun\.(text|util)\.resources\.|jdk\.internal\.misc\.Unsafe$|com\.sun\.crypto\.|java\.security\.|sun\.net\.www\.protocol\.` +
	`|java\.lang\.(String|StringCoding|StringLatin1|Boolean)\b|resource META-INF/services/)|^resource META-INF/services/`)

func (n *nativeRun) check(t *testing.T, jar string) {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(n.dir, "reachability-metadata.json"))
	if err != nil {
		t.Logf("no trace: %v", err) // the program ended without the JVM's shutdown
		return
	}
	archive, err := os.ReadFile(jar)
	if err != nil {
		t.Fatal(err)
	}
	var used, listed tracedMetadata
	if err := json.Unmarshal(body, &used); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(jarEntry(t, archive, nativeMetadataPath)), &listed); err != nil {
		t.Fatal(err)
	}
	for _, name := range sortedKeys(used.names()) {
		if !listed.lists(name) && !nativeAutomatic.MatchString(name) {
			t.Errorf("found by name but not in the metadata of the executable: %s", name)
		}
	}
	for kind := range used.Foreign {
		if len(listed.Foreign[kind]) == 0 {
			t.Errorf("no metadata for foreign %s", kind)
		}
	}
}

// ABLE_GRAAL_NATIVE_LIBRARY=<directory> compiles every test file of a library
// for native-image, runs it on the JVM and compares what it finds by name with
// the metadata made for it. With ABLE_GRAAL_NATIVE_RUN=<command> it gives the
// jar to that command, which makes an executable of it and runs that.
func TestNativeLibraryMetadata(t *testing.T) {
	root := os.Getenv("ABLE_GRAAL_NATIVE_LIBRARY")
	if root == "" {
		t.Skip("set ABLE_GRAAL_NATIVE_LIBRARY to a directory of tests")
	}
	t.Chdir(filepath.Dir(filepath.Clean(root))) // where the tests look for their files
	java, command := graalJava(t), os.Getenv("ABLE_GRAAL_NATIVE_RUN")
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || !strings.HasSuffix(path, ".test.able") {
			return err
		}
		name, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		t.Run(name, func(t *testing.T) {
			trace := nativeTrace(t, java)
			jar, wrapper := filepath.Join(trace.dir, "tests.jar"), filepath.Join(trace.dir, "java")
			script := fmt.Sprintf("#!/bin/sh\ncp \"$2\" '%s'\nexec '%s' '%s' \"$@\"\n", jar, java, trace.option())
			if command != "" {
				script = fmt.Sprintf("#!/bin/sh\ncp \"$2\" '%s'\nexec '%s' '%s'\n", jar, command, jar)
			}
			if err := os.WriteFile(wrapper, []byte(script), 0o755); err != nil {
				t.Fatal(err)
			}
			nativeImage = true
			defer func() { nativeImage = false }()
			code := RunTests("able test", wrapper, nil, []string{path})
			if _, err := os.Stat(jar); err != nil {
				t.Skip("not compiled, status", code) // refused, or without tests
			}
			if code != 0 {
				t.Errorf("status %d", code)
			}
			if command == "" {
				trace.check(t, jar)
			}
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
