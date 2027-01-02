package graal

import (
	"reflect"
	"strings"
	"testing"
)

type imageNode struct {
	name  string
	next  *imageNode
	parts []imagePart
	byKey map[string]*imageNode
	any   any
	count [2]int
}

type imagePart struct {
	label string
	node  *imageNode
}

func TestStateImageRestoresWhatRootsReach(t *testing.T) {
	shared := &imageNode{name: "shared", count: [2]int{1, 2}}
	root := &imageNode{name: "root", next: shared, parts: []imagePart{{"a", shared}, {"b", nil}}, byKey: map[string]*imageNode{"s": shared}, any: []string{"x", "y"}}
	shared.next = root // a cycle
	shared.any = map[int]string{1: "one"}
	empty := map[string]bool{}
	before := root
	image, err := takeImage(&root, &empty)
	if err != nil {
		t.Fatal(err)
	}
	held := map[string]any{"node": shared, "map": root.byKey, "numbers": shared.any}
	for range 2 {
		shared.name, shared.count[1], shared.next = "other", 9, nil
		shared.any.(map[int]string)[1] = "two"
		shared.any.(map[int]string)[2] = "two"
		shared.any = 5
		root.parts[0].label, root.parts[1].node = "c", &imageNode{}
		root.parts = append(root.parts, imagePart{})
		root.any.([]string)[1] = "z"
		root.byKey["t"] = root
		delete(root.byKey, "s")
		empty["new"] = true
		root = nil
		image.restore()
		if root != before || root.next != held["node"] || root.next != shared || shared.next != root {
			t.Fatal("an object is not where it was")
		}
		if shared.name != "shared" || shared.count != [2]int{1, 2} || len(root.parts) != 2 || root.parts[0] != (imagePart{"a", shared}) || root.parts[1] != (imagePart{"b", nil}) {
			t.Fatalf("content: %+v, %+v", shared, root.parts)
		}
		if !reflect.DeepEqual(root.any, []string{"x", "y"}) || !reflect.DeepEqual(shared.any, map[int]string{1: "one"}) || len(root.byKey) != 1 || root.byKey["s"] != shared || len(empty) != 0 {
			t.Fatalf("content: %v, %v, %v, %v", root.any, shared.any, root.byKey, empty)
		}
		if reflect.ValueOf(root.byKey).Pointer() != reflect.ValueOf(held["map"]).Pointer() || reflect.ValueOf(shared.any).Pointer() != reflect.ValueOf(held["numbers"]).Pointer() {
			t.Fatal("a map is not the one it was")
		}
	}
}

func TestStateImageRefusesWhatItCannotRead(t *testing.T) {
	function := struct{ call func() }{func() {}}
	if _, err := takeImage(&function); err == nil || !strings.Contains(err.Error(), "func()") {
		t.Errorf("function: %v", err)
	}
	function.call = nil
	if _, err := takeImage(&function); err != nil {
		t.Errorf("nil function: %v", err)
	}
	channel := any(make(chan int))
	if _, err := takeImage(&channel); err == nil {
		t.Error("a channel has an image")
	}
	boxed := any(imagePart{node: &imageNode{}})
	if _, err := takeImage(&boxed); err == nil {
		t.Error("a struct with references in an interface value has an image")
	}
}
