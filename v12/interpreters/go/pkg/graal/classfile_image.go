package graal

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"
)

type classImage struct {
	name       string
	super      string
	access     uint16
	interfaces []string
	fields     []fieldInfo
	methods    []methodInfo
	pool       *constPool
}

func (c *classImage) bytes() []byte {
	c.pool.classIndex(c.name)
	c.pool.classIndex(c.super)
	for _, iface := range c.interfaces {
		c.pool.classIndex(iface)
	}
	for _, field := range c.fields {
		c.pool.utf8Index(field.name)
		c.pool.utf8Index(field.desc)
	}
	for _, method := range c.methods {
		c.pool.utf8Index(method.name)
		c.pool.utf8Index(method.desc)
	}
	bootstrap := c.pool.bootstrapAttribute()
	if count := c.pool.count(); count > 0xffff {
		noteClassLimit(c.name, fmt.Sprintf("its constant pool needs %d entries (the JVM allows 65535)", count))
	}
	var buf bytes.Buffer
	buf.Write([]byte{0xca, 0xfe, 0xba, 0xbe})
	writeU2(&buf, 0)
	writeU2(&buf, 52)
	buf.Write(c.pool.bytes())
	flags := c.access
	if flags == 0 {
		flags = 0x0021
	}
	writeU2(&buf, flags)
	writeU2(&buf, uint16(c.pool.classIndex(c.name)))
	writeU2(&buf, uint16(c.pool.classIndex(c.super)))
	writeU2(&buf, uint16(len(c.interfaces)))
	for _, iface := range c.interfaces {
		writeU2(&buf, uint16(c.pool.classIndex(iface)))
	}
	writeU2(&buf, uint16(len(c.fields)))
	for _, field := range c.fields {
		writeU2(&buf, field.access)
		writeU2(&buf, uint16(c.pool.utf8Index(field.name)))
		writeU2(&buf, uint16(c.pool.utf8Index(field.desc)))
		writeU2(&buf, 0)
	}
	writeU2(&buf, uint16(len(c.methods)))
	for _, method := range c.methods {
		writeU2(&buf, method.access)
		writeU2(&buf, uint16(c.pool.utf8Index(method.name)))
		writeU2(&buf, uint16(c.pool.utf8Index(method.desc)))
		if method.abstract {
			writeU2(&buf, 0)
			continue
		}
		writeU2(&buf, 1)
		buf.Write(method.attribute)
	}
	if bootstrap == nil {
		writeU2(&buf, 0)
	} else {
		writeU2(&buf, 1)
		buf.Write(bootstrap)
	}
	return buf.Bytes()
}

func writeU2(buf *bytes.Buffer, v uint16) {
	var b [2]byte
	binary.BigEndian.PutUint16(b[:], v)
	buf.Write(b[:])
}

func writeU4(buf *bytes.Buffer, v uint32) {
	var b [4]byte
	binary.BigEndian.PutUint32(b[:], v)
	buf.Write(b[:])
}

var classLimitMu sync.Mutex
var classLimits = map[string]string{}

// noteClassLimit records a class whose image exceeds a JVM class-file limit;
// jarBytes refuses to write it rather than produce a class the JVM rejects.
func noteClassLimit(class, reason string) {
	classLimitMu.Lock()
	classLimits[class] = reason
	classLimitMu.Unlock()
}

func classLimitError(classes map[string][]byte) error {
	classLimitMu.Lock()
	defer classLimitMu.Unlock()
	for _, name := range slices.Sorted(maps.Keys(classes)) {
		if reason, ok := classLimits[strings.TrimSuffix(name, ".class")]; ok {
			return fmt.Errorf("generated class %s is too large for the JVM: %s", strings.ReplaceAll(strings.TrimSuffix(name, ".class"), "/", "."), reason)
		}
	}
	return nil
}

func jarBytes(classes map[string][]byte) ([]byte, error) {
	if err := classLimitError(classes); err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	manifest := &zip.FileHeader{Name: "META-INF/MANIFEST.MF", Method: zip.Deflate}
	manifest.SetModTime(time.Unix(0, 0))
	mw, err := zw.CreateHeader(manifest)
	if err != nil {
		return nil, err
	}
	if _, err := mw.Write([]byte("Manifest-Version: 1.0\nMain-Class: able.prog.Program\nEnable-Native-Access: ALL-UNNAMED\nAdd-Opens: java.base/java.lang\nAdd-Exports: java.base/jdk.internal.misc\n\n")); err != nil {
		return nil, err
	}
	// Sorted entries make the JAR reproducible.
	for _, name := range slices.Sorted(maps.Keys(classes)) {
		body := classes[name]
		hdr := &zip.FileHeader{Name: name, Method: zip.Deflate}
		hdr.SetModTime(time.Unix(0, 0))
		w, err := zw.CreateHeader(hdr)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(body); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
