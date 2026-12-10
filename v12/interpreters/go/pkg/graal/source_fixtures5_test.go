package graal

const syncParitySource = `
import able.kernel.{Channel, Mutex}

fn main() {
  ch := Channel.new(2)
  ch.send("a")
  ch.send("b")
  if ch.try_send("c") {
    print("sent")
  } else {
    print("full")
  }
  got := ch.receive()
  print(got or { "missing" })
  got2 := ch.receive()
  print(got2 or { "missing" })
  ch.close()
  if ch.is_closed() {
    print("closed")
  } else {
    print("open")
  }
  drained := ch.receive()
  print(drained or { "drained" })
  empty := ch.try_receive()
  print(empty or { "empty" })
  m := Mutex.new()
  m.lock()
  m.unlock()
  print("unlocked")
}
`

const dynParitySource = `
fn twenty() -> i64 { 20 }
fn twentytwo() -> i64 { 22 }
fn main() -> !void {
  pkg := dyn.def_package("demo.dynamic")!
  pkg.def("fn answer() -> i64 { 40 + 2 }")!
  dynimport demo.dynamic.{answer}
  print(answer())
  pkg.def("fn answer() -> i64 { 7 }")!
  print(answer())
  print(dyn.eval("1 + 2")!)
  pkg.def("fn add(a: i64, b: i64) -> i64 { a + b }")!
  dynimport demo.dynamic.{add}
  print(add(twenty(), twentytwo()))
}
`
