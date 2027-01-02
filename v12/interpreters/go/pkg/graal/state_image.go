package graal

import (
	"fmt"
	"reflect"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"unsafe"

	"able/interpreter-go/pkg/ast"
)

// A stateImage has the content of every object that is reachable from some
// roots, as it was when the image was taken. restore puts it back: the objects
// stay where they are, and those that changed get their old content again. So
// what has been computed once can be used, and changed, by one compilation
// after another (kept_library.go).
//
// The image knows objects by their Go types. It cannot look into functions,
// channels and untyped addresses; takeImage refuses roots that reach one. A
// function type that says that it has no state (statelessFunction) is passed.
type stateImage struct {
	groups []*imageGroup
	roots  []imageRoot
	maps   []imageMap
}

type imageRoot struct{ value, copy reflect.Value }

// imageGroup has the objects of one type. Arrays count as their elements.
type imageGroup struct {
	typ    reflect.Type
	runs   []imageRun
	values int
	copies reflect.Value // of runs, one after another
}

type imageRun struct {
	at    unsafe.Pointer
	count int
}

type imageMap struct {
	value        reflect.Value
	keys, values reflect.Value // slices
}

// addOnlyMap is the type of maps whose entries are never changed or removed:
// where a syntax node was written does not change. They have most of the
// entries of all maps, and only their number is compared.
var addOnlyMap = reflect.TypeFor[map[ast.Node]string]()

// statelessFunction is a function type whose values read only what the same
// roots reach, or what never changes.
var statelessFunction = reflect.TypeFor[interface{ StatelessFunction() }]()

// takeImage reads the objects that the pointers in roots lead to.
func takeImage(roots ...any) (*stateImage, error) {
	r := &imageReader{seen: make(map[imageObject]struct{}, 1<<17), layouts: map[reflect.Type]*imageLayout{}, interfaces: map[unsafe.Pointer]*imageLayout{}}
	for _, root := range roots {
		value := reflect.ValueOf(root)
		r.object(value.UnsafePointer(), 1, r.layout(value.Type().Elem()))
		kept := imageRoot{value.Elem(), reflect.New(value.Type().Elem()).Elem()}
		kept.copy.Set(kept.value)
		r.image.roots = append(r.image.roots, kept)
	}
	for len(r.pending) != 0 && r.err == nil {
		next := r.pending[len(r.pending)-1]
		r.pending = r.pending[:len(r.pending)-1]
		for i := range next.count {
			r.scan(unsafe.Add(next.at, uintptr(i)*next.layout.typ.Size()), next.layout)
		}
	}
	if r.err != nil {
		return nil, r.err
	}
	var parts []func()
	for _, group := range r.image.groups {
		parts = append(parts, func() {
			group.copies = reflect.MakeSlice(reflect.SliceOf(group.typ), group.values, group.values)
			at := 0
			for _, run := range group.runs {
				reflect.Copy(group.copies.Slice(at, at+run.count), reflect.SliceAt(group.typ, run.at, run.count))
				at += run.count
			}
		})
	}
	inParallel(parts)
	return &r.image, nil
}

// restoreRoots gives the roots themselves their content, when nothing else has
// changed.
func (image *stateImage) restoreRoots() {
	for _, root := range image.roots {
		root.value.Set(root.copy)
	}
}

// restore gives the objects the content they had.
func (image *stateImage) restore() {
	var parts []func()
	for _, group := range image.groups {
		const part = 1 << 20 // bytes, about
		size, at, first, from := int(group.typ.Size()), 0, 0, 0
		for i, run := range group.runs {
			at += run.count
			if (at-from)*size < part && i != len(group.runs)-1 {
				continue
			}
			runs, start := group.runs[first:i+1], from
			parts = append(parts, func() { group.restore(runs, start) })
			first, from = i+1, at
		}
	}
	for maps := range slices.Chunk(image.maps, 256) {
		parts = append(parts, func() {
			for _, kept := range maps {
				kept.restore()
			}
		})
	}
	inParallel(parts)
}

func inParallel(parts []func()) {
	var next atomic.Int64
	var workers sync.WaitGroup
	for range min(runtime.GOMAXPROCS(0), 4) {
		workers.Go(func() {
			for {
				at := int(next.Add(1)) - 1
				if at >= len(parts) {
					return
				}
				parts[at]()
			}
		})
	}
	workers.Wait()
}

// restore gives runs, whose copies begin at a place, their content.
func (group *imageGroup) restore(runs []imageRun, at int) {
	size := int(group.typ.Size())
	copies := unsafe.Slice((*byte)(group.copies.UnsafePointer()), size*group.values)
	for _, run := range runs {
		now := unsafe.String((*byte)(run.at), run.count*size)
		if now != unsafe.String(&copies[at*size], run.count*size) {
			reflect.Copy(reflect.SliceAt(group.typ, run.at, run.count), group.copies.Slice(at, at+run.count))
		}
		at += run.count
	}
}

func (m imageMap) restore() {
	if !m.changed() {
		return
	}
	m.value.Clear()
	for i := range m.keys.Len() {
		m.value.SetMapIndex(m.keys.Index(i), m.values.Index(i))
	}
}

func (m imageMap) changed() bool {
	if m.value.Len() != m.keys.Len() {
		return true
	}
	if m.value.Type() == addOnlyMap {
		return false
	}
	size := m.value.Type().Elem().Size()
	scratch := reflect.New(m.value.Type().Elem()).Elem()
	for i := range m.keys.Len() {
		now := m.value.MapIndex(m.keys.Index(i))
		if !now.IsValid() {
			return true
		}
		if size == 0 {
			continue
		}
		scratch.Set(now)
		if unsafe.String((*byte)(scratch.Addr().UnsafePointer()), size) != unsafe.String((*byte)(m.values.Index(i).Addr().UnsafePointer()), size) {
			return true
		}
	}
	return false
}

type imageObject struct {
	at    unsafe.Pointer
	count int
	typ   *imageLayout
}

type imagePending struct {
	at     unsafe.Pointer
	count  int
	layout *imageLayout
}

type imageReader struct {
	image      stateImage
	seen       map[imageObject]struct{}
	pending    []imagePending
	layouts    map[reflect.Type]*imageLayout
	interfaces map[unsafe.Pointer]*imageLayout // by the first word of an interface value
	err        error
}

// imageLayout says where a type has references.
type imageLayout struct {
	typ        reflect.Type
	group      *imageGroup
	references []imageReference
}

type imageReference struct {
	offset uintptr
	kind   reflect.Kind
	typ    reflect.Type
	elem   *imageLayout // of Pointer and Slice
	key    *imageLayout // of Map, whose values have the layout elem
	where  string
}

func (r *imageReader) layout(typ reflect.Type) *imageLayout {
	if known := r.layouts[typ]; known != nil {
		return known
	}
	layout := &imageLayout{typ: typ}
	r.layouts[typ] = layout // before its parts: types are recursive
	r.references(layout, typ, 0, typ.String())
	return layout
}

func (r *imageReader) references(layout *imageLayout, typ reflect.Type, offset uintptr, where string) {
	switch typ.Kind() {
	case reflect.Pointer, reflect.Slice:
		layout.references = append(layout.references, imageReference{offset: offset, kind: typ.Kind(), typ: typ, elem: r.layout(typ.Elem()), where: where})
	case reflect.Map:
		layout.references = append(layout.references, imageReference{offset: offset, kind: typ.Kind(), typ: typ, key: r.layout(typ.Key()), elem: r.layout(typ.Elem()), where: where})
	case reflect.Func:
		if !typ.Implements(statelessFunction) {
			layout.references = append(layout.references, imageReference{offset: offset, kind: typ.Kind(), typ: typ, where: where})
		}
	case reflect.Interface, reflect.Chan, reflect.UnsafePointer:
		layout.references = append(layout.references, imageReference{offset: offset, kind: typ.Kind(), typ: typ, where: where})
	case reflect.Array:
		for i := range typ.Len() {
			r.references(layout, typ.Elem(), offset+uintptr(i)*typ.Elem().Size(), where)
		}
	case reflect.Struct:
		for i := range typ.NumField() {
			field := typ.Field(i)
			r.references(layout, field.Type, offset+field.Offset, typ.String()+"."+field.Name)
		}
	}
}

// object notes count values at an address. They are read later: a chain of
// objects can be long.
func (r *imageReader) object(at unsafe.Pointer, count int, layout *imageLayout) {
	if at == nil || count == 0 || layout.typ.Size() == 0 {
		return
	}
	key := imageObject{at, count, layout}
	if _, known := r.seen[key]; known {
		return
	}
	r.seen[key] = struct{}{}
	if layout.group == nil {
		layout.group = &imageGroup{typ: layout.typ}
		r.image.groups = append(r.image.groups, layout.group)
	}
	layout.group.runs = append(layout.group.runs, imageRun{at, count})
	layout.group.values += count
	if len(layout.references) != 0 {
		r.pending = append(r.pending, imagePending{at, count, layout})
	}
}

// scan follows the references of the value at an address.
func (r *imageReader) scan(at unsafe.Pointer, layout *imageLayout) {
	for i := range layout.references {
		reference := &layout.references[i]
		field := unsafe.Add(at, reference.offset)
		switch reference.kind {
		case reflect.Pointer:
			r.object(*(*unsafe.Pointer)(field), 1, reference.elem)
		case reflect.Slice:
			slice := (*[]byte)(field) // any slice: an address and two lengths
			if len(*slice) != 0 {
				r.object(unsafe.Pointer(unsafe.SliceData(*slice)), len(*slice), reference.elem)
			}
		case reflect.Interface:
			r.open(field, reference)
		case reflect.Map:
			r.entries(reflect.NewAt(reference.typ, field).Elem(), reference)
		default:
			if *(*unsafe.Pointer)(field) != nil {
				r.err = fmt.Errorf("%s holds a %s", reference.where, reference.typ)
				return
			}
		}
	}
}

// open follows an interface value: its type and the address of its content, or
// for a pointer the pointer itself.
func (r *imageReader) open(field unsafe.Pointer, reference *imageReference) {
	words := (*[2]unsafe.Pointer)(field)
	if words[0] == nil {
		return
	}
	layout := r.interfaces[words[0]]
	if layout == nil {
		layout = r.layout(reflect.NewAt(reference.typ, field).Elem().Elem().Type())
		r.interfaces[words[0]] = layout
	}
	switch layout.typ.Kind() {
	case reflect.Pointer:
		r.object(words[1], 1, layout.references[0].elem)
	case reflect.Map, reflect.Func, reflect.Chan, reflect.UnsafePointer:
		r.scan(unsafe.Pointer(&words[1]), layout)
	default: // a value, whose content is never changed in place
		if len(layout.references) != 0 {
			r.boxed(field, words[1], reference, layout)
		}
	}
}

// boxed reads what a value in an interface leads to.
func (r *imageReader) boxed(field, at unsafe.Pointer, reference *imageReference, layout *imageLayout) {
	if layout.typ.Size() == unsafe.Sizeof(at) {
		// The word can be the value itself, as for a struct with one pointer.
		content := reflect.New(layout.typ).Elem()
		content.Set(reflect.NewAt(reference.typ, field).Elem().Elem())
		r.scan(content.Addr().UnsafePointer(), layout)
		return
	}
	key := imageObject{at, 1, layout}
	if _, known := r.seen[key]; !known {
		r.seen[key] = struct{}{}
		r.pending = append(r.pending, imagePending{at, 1, layout})
	}
}

func (r *imageReader) entries(value reflect.Value, reference *imageReference) {
	if value.IsNil() {
		return
	}
	key := imageObject{value.UnsafePointer(), -1, reference.elem}
	if _, known := r.seen[key]; known {
		return
	}
	r.seen[key] = struct{}{}
	size := value.Len()
	kept := imageMap{value: value, keys: reflect.MakeSlice(reflect.SliceOf(reference.typ.Key()), size, size),
		values: reflect.MakeSlice(reflect.SliceOf(reference.typ.Elem()), size, size)}
	// The field can get another map before restore.
	kept.value = reflect.New(reference.typ).Elem()
	kept.value.Set(value)
	at := 0
	for entries := value.MapRange(); entries.Next(); at++ {
		kept.keys.Index(at).SetIterKey(entries)
		kept.values.Index(at).SetIterValue(entries)
	}
	for _, part := range []struct {
		slice  reflect.Value
		layout *imageLayout
	}{{kept.keys, reference.key}, {kept.values, reference.elem}} {
		if len(part.layout.references) == 0 {
			continue
		}
		for i := range size {
			r.scan(part.slice.Index(i).Addr().UnsafePointer(), part.layout)
		}
	}
	r.image.maps = append(r.image.maps, kept)
}
