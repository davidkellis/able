package graal

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"
)

// The image builder must know what a native executable finds by name: the
// classes, methods and fields it uses through reflection or from C, and its
// resources. For the program's own classes the reach analysis has the answer
// already: the runtime names such things in constant strings, and a string
// that is the name of a method or field stands for each one of that name. What
// Java's own classes need is in native_jdk_metadata.json. Java code of a
// package declares what it needs in a constant (hostMetadataField).
//
// Executables are built so that using something unlisted is an error, never a
// different answer.

//go:embed native_jdk_metadata.json
var nativeJDKMetadata []byte

const (
	nativeMetadataPath  = "META-INF/native-image/able/program/reachability-metadata.json"
	nativeOptionsPath   = "META-INF/native-image/able/program/native-image.properties"
	nativeFieldlessPath = "META-INF/native-able-fieldless" // read by Identity

	// hostMetadataField is the constant in which Java code in an Able package
	// lists what it finds by name, as reachability metadata of GraalVM.
	hostMetadataField = "NATIVE_IMAGE_METADATA"

	// NativeHostCodePath lists the Java code of Able packages that has no such
	// constant, for the build to check: lines with the Java file, the method (*
	// for any other) and the place in Able source.
	NativeHostCodePath = "META-INF/native-able-host-code"
)

// nativeMetadata is GraalVM's reachability-metadata.json.
type nativeMetadata struct {
	Reflection []json.RawMessage            `json:"reflection,omitempty"`
	Resources  []json.RawMessage            `json:"resources,omitempty"`
	Foreign    map[string][]json.RawMessage `json:"foreign,omitempty"`
}

type nativeType struct {
	Type         string         `json:"type"`
	Methods      []nativeMember `json:"methods,omitempty"`
	Fields       []nativeMember `json:"fields,omitempty"`
	Constructors bool           `json:"allDeclaredConstructors,omitempty"`
	JNI          bool           `json:"jniAccessible,omitempty"`
}

type nativeMember struct {
	Name       string    `json:"name"`
	Parameters *[]string `json:"parameterTypes,omitempty"`
}

func (m *nativeMetadata) add(text []byte) error {
	var more nativeMetadata
	if err := json.Unmarshal(text, &more); err != nil {
		return err
	}
	m.Reflection = append(m.Reflection, more.Reflection...)
	m.Resources = append(m.Resources, more.Resources...)
	for kind, rows := range more.Foreign {
		if m.Foreign == nil {
			m.Foreign = map[string][]json.RawMessage{}
		}
		m.Foreign[kind] = append(m.Foreign[kind], rows...)
	}
	return nil
}

func jsonRow(value any) json.RawMessage {
	row, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	return row
}

// addNativeMetadata completes the files of a closed program for the image
// builder.
func (c *closedBuild) addNativeMetadata(r *reachAnalysis, files map[string][]byte) error {
	var metadata nativeMetadata
	if err := metadata.add(nativeJDKMetadata); err != nil {
		return err
	}
	var fieldless []string
	for _, file := range sortedKeys(files) {
		if !strings.HasSuffix(file, ".class") {
			metadata.Resources = append(metadata.Resources, jsonRow(map[string]string{"glob": file}))
			continue
		}
		class, err := readReachClass(files[file])
		if err != nil {
			return err
		}
		instance := class.access&0x0200 != 0
		for _, field := range class.fields {
			instance = instance || field.access&0x0008 == 0
		}
		if !instance {
			fieldless = append(fieldless, javaClassName(class.name))
		}
		if row := r.nativeType(class); row != nil {
			metadata.Reflection = append(metadata.Reflection, jsonRow(row))
		}
		if known := r.classes[class.name]; class.metadata != "" && known != nil && known.inUse {
			if err := metadata.add([]byte(class.metadata)); err != nil {
				return fmt.Errorf("%s of %s: %w", hostMetadataField, javaClassName(class.name), err)
			}
		}
	}
	files[NativeHostCodePath] = c.nativeHostCode(files)
	files[nativeFieldlessPath] = []byte(strings.Join(fieldless, "\n"))
	metadata.Resources = append(metadata.Resources, jsonRow(map[string]string{"glob": nativeFieldlessPath}))
	body, err := json.MarshalIndent(metadata, "", " ")
	if err != nil {
		return err
	}
	files[nativeMetadataPath] = body
	options := ""
	for name := range c.hosts {
		if known := r.classes[strings.TrimSuffix(name, ".class")]; known != nil && known.inUse && namesCharsets(files[name]) {
			options = "Args = -H:+UnlockExperimentalVMOptions -H:+AddAllCharsets"
			break
		}
	}
	files[nativeOptionsPath] = []byte(options)
	return nil
}

func (c *closedBuild) nativeHostCode(files map[string][]byte) []byte {
	declared := map[string]bool{}
	for name := range c.hosts {
		if class, err := readReachClass(files[name]); err == nil && class.metadata != "" {
			declared[class.file] = true
		}
	}
	var rows []string
	for external := range c.compiled {
		file := strings.TrimPrefix(external.owner, runtimePackage) + ".java"
		if declared[file] {
			continue
		}
		source := sourceFile(external.sig.fn, c.file)
		rows = append(rows, fmt.Sprintf("%s\t$body_%s\t%s:%v\n", file, external.sig.jvm, source, external.at), file+"\t*\t"+source+"\n")
	}
	sort.Strings(rows)
	return []byte(strings.Join(slices.Compact(rows), ""))
}

// nativeType lists what the runtime may find of a class by name, nil for
// nothing.
func (r *reachAnalysis) nativeType(class *reachClass) *nativeType {
	if known := r.classes[class.name]; known == nil || !known.inUse {
		return nil // only its name is in the program
	}
	row := &nativeType{Type: javaClassName(class.name), Constructors: r.byName[class.name]}
	outer, _, nested := strings.Cut(class.name, "$")
	row.JNI = class.native || nested && r.classes[outer] != nil && r.classes[outer].native
	row.Constructors = row.Constructors || row.JNI
	if system := r.classes["able/prog/NativeOS"]; system != nil && system.inUse {
		for _, field := range class.fields {
			if field.access&0x0008 == 0 && slices.Contains(handleFields, field.name) {
				row.JNI = true
				row.Fields = append(row.Fields, nativeMember{Name: field.name})
			}
		}
	}
	if strings.HasPrefix(class.name, programClass) {
		return nil // called directly
	}
	for _, method := range class.methods {
		if r.named[method.name] && method.name[0] != '<' {
			parameters := javaParameterNames(method.desc)
			row.Methods = append(row.Methods, nativeMember{method.name, &parameters})
		}
	}
	for _, field := range class.fields {
		if r.named[field.name] && !slices.ContainsFunc(row.Fields, func(listed nativeMember) bool { return listed.Name == field.name }) {
			row.Fields = append(row.Fields, nativeMember{Name: field.name})
		}
	}
	if !row.JNI && !row.Constructors && len(row.Methods)+len(row.Fields) == 0 {
		return nil
	}
	return row
}

// namesCharsets says that Java code of a package may choose a charset by its
// name. Executables have only the standard ones otherwise: all take 6 MB.
func namesCharsets(class []byte) bool {
	has := func(text string) bool { return bytes.Contains(class, []byte(text)) }
	return has("java/nio/charset/Charset") && (has("forName") || has("isSupported") || has("availableCharsets")) ||
		has("java/lang/String") && (has("(Ljava/lang/String;)[B") || has("([BLjava/lang/String;)V") || has("([BIILjava/lang/String;)V")) ||
		has("java/io/") && (has("(Ljava/io/InputStream;Ljava/lang/String;)V") || has("(Ljava/io/OutputStream;Ljava/lang/String;)V"))
}

// handleFields are the fields through which native_os.c (descriptor) finds the
// system's number of an open file in a stream or channel. A lookup goes from
// the object's class up to Object and ends at the first class that lists the
// name. So a class lists what it declares, and Object, in
// native_jdk_metadata.json, that there is nothing.
var handleFields = []string{"fd", "channel", "ch", "in", "out"}

// javaParameterNames are the types of a method's parameters as Java source
// writes them.
func javaParameterNames(desc string) []string {
	names := []string{}
	for rest := desc[1:]; rest[0] != ')'; {
		arrays := len(rest) - len(strings.TrimLeft(rest, "["))
		rest = rest[arrays:]
		name := ""
		if rest[0] == 'L' {
			name, rest, _ = strings.Cut(rest[1:], ";")
			name = strings.ReplaceAll(name, "/", ".")
		} else {
			name, rest = javaPrimitives[rest[0]], rest[1:]
		}
		names = append(names, name+strings.Repeat("[]", arrays))
	}
	return names
}

var javaPrimitives = map[byte]string{'Z': "boolean", 'B': "byte", 'C': "char", 'S': "short", 'I': "int",
	'J': "long", 'F': "float", 'D': "double"}
