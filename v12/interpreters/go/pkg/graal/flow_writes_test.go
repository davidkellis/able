package graal

import (
	"strings"
	"testing"
)

const mutableFlowSource = `
struct Node {value:i32,next:?Node}
fn walk(cursor:?Node)->i32 {
 total:=0
 loop {
  if cursor==nil {break}
  total+=cursor!.value
  cursor=cursor!.next
 }
 total
}
fn walk_while(cursor:?Node)->i32 {
 total:=0
 while cursor!=nil {
  total+=cursor.value
  cursor=cursor.next
 }
 total
}
fn advance(value:?i32)->i32 {
 if value==nil {return -1}
 value=value+1
 if value==nil {return -2}
 value+2
}
fn field_update(node:?Node)->i32 {
 if node!=nil {node.value=17;node.value} else {0}
}
fn main() {
 nodes:=Node{value:3,next:Node{value:5,next:nil}}
 print(walk(nodes));print(walk(nil));print(walk_while(nodes));print(walk_while(nil))
 print(advance(7));print(advance(nil));print(field_update(nodes));print(walk(nodes))
}`

func TestMutableLocalsRefineOnlyUntilTheirNextWrite(t *testing.T) {
	if got := runJar(t, graalJava(t), compileJar(t, "mutable_optional_flow.able", mutableFlowSource)); got != "8\n0\n8\n0\n10\n-1\n17\n22\n" {
		t.Fatalf("mutable optional flow: %q", got)
	}
}

const stableCapturedFlowSource = `fn stable(value:?i32)->i32 {
 read:=fn()->?i32 {value}
 if value!=nil {print(read());value+1} else {0}
}
fn main(){print(stable(7));print(stable(nil))}`

func TestStableCapturedLocalsKeepTheirGuardRefinement(t *testing.T) {
	if got := runJar(t, graalJava(t), compileJar(t, "stable_captured_optional.able", stableCapturedFlowSource)); got != "7\n8\n0\n" {
		t.Fatalf("stable captured optional: %q", got)
	}
}

func TestMutableFlowRejectsStaleFacts(t *testing.T) {
	for name, source := range map[string]string{
		"argument_write": `fn sink(first:?i32,last:i32)->i32 {last}
fn invalid(value:?i32)->i32 {if value!=nil {sink((value=nil),value+1)} else {0}}`,
		"condition_write":     `fn invalid(value:?i32)->i32 {if value!=nil {if (value=nil)==nil {value+1} else {0}} else {0}}`,
		"branch_write":        `fn invalid(value:?i32,flag:bool)->i32 {if value!=nil {if flag {value=nil};value+1} else {0}}`,
		"while_backedge":      `fn invalid(value:?i32)->i32 {if value!=nil {i:=0;while i < 2 {print(value+1);value=nil;i+=1};0} else {0}}`,
		"loop_backedge":       `fn invalid(value:?i32)->i32 {if value!=nil {i:=0;loop {if i==2 {break};print(value+1);value=nil;i+=1};0} else {0}}`,
		"for_backedge":        `fn invalid(value:?i32)->i32 {if value!=nil {for n in [1,2] {print(value+n);value=nil};0} else {0}}`,
		"destructure":         `fn invalid(left:?i32,right:?i32)->i32 {if left!=nil {incoming:Array (?i32):=[nil,7];[left,right]=incoming;left+1} else {0}}`,
		"ensure_write":        `fn invalid(value:?i32)->i32 {if value!=nil {_ = do {0} ensure {value=nil};value+1} else {0}}`,
		"rescue_write":        `fn invalid(value:?i32)->i32 {if value!=nil {_ = do {value=nil;0} rescue {case _=>0};value+1} else {0}}`,
		"nil_handler_write":   `fn invalid(value:?i32)->i32 {if value!=nil {missing:?i32:=nil;_ = missing or {value=>value=nil;0};value+1} else {0}}`,
		"nil_handler_capture": `fn invalid(value:?i32)->i32 {if value!=nil {missing:?(() -> void):=nil;reset:()->void:=missing or {value=>fn()->void {value=nil}};reset();value+1} else {0}}`,
		"receiver_write": `struct Node {value:i32}
fn invalid(node:?Node,flag:bool)->i32 {if node!=nil {node.value=if flag {node=nil;7} else {7};0} else {0}}`,
		"match_guarded_nil":    `fn invalid(value:?i32,flag:bool)->i32 {value match {case nil if flag=>0,case _=>value+1}}`,
		"match_guard_write":    `fn invalid(value:?i32)->i32 {value match {case nil=>0,case _ if (value=nil)==nil=>value+1,case _=>0}}`,
		"match_body_write":     `fn invalid(value:?i32)->i32 {value match {case nil=>0,case _=>{value=nil;value+1}}}`,
		"match_capture":        `fn invalid(value:?i32)->i32 {reset:=fn()->void {value=nil};value match {case nil=>0,case _=>{reset();value+1}}}`,
		"match_following_read": `fn invalid(value:?i32)->i32 {_ = value match {case nil=>0,case _=>1};value+1}`,
		"match_snapshot":       `fn invalid(value:?i32)->i32 {(if true {value} else {nil}) match {case nil=>0,case _=>value+1}}`,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := compileSource("stale_optional_fact.able", []byte(source+"\nfn main() {}"))
			if err == nil || strings.Contains(err.Error(), "parser:") {
				t.Fatalf("expected controlled stale-fact rejection, got %v", err)
			}
			if !strings.Contains(err.Error(), "Add implementation") && !strings.Contains(err.Error(), "field assignment requires a struct") {
				t.Fatalf("unexpected stale-fact diagnostic: %v", err)
			}
			t.Logf("stale-fact diagnostic: %v", err)
		})
	}
}
