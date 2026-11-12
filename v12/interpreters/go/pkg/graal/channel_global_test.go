package graal

import "testing"

func TestModuleChannelConstructorUsesDeclaredElementContext(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{
		"main.able": `package main
import collisions.pipe.{put,take};fn main(){put(42_i32);print(take())}`,
		"pipe.able": `package pipe
import able.kernel.{Channel}
gate:Channel i32=Channel.new(1)
fn put(value:i32)->void {gate.send(value)}
fn take()->i32 {gate.receive() or {raise "closed"}}
`,
	})
	runImplementationEntry(t, entry, "42\n")
}
