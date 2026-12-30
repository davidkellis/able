package graal

const choiceOkOrParitySource = `
struct Missing {
  message: String,
}

impl Error for Missing {
  fn message(self: Self) -> String { self.message }
  fn cause(self: Self) -> ?Error { nil }
}

union Choice T = nil | T
union Result T = Error | T

methods Choice T {
  fn ok_or(self: Self, err: Error) -> Result T {
    self match {
      case nil => err,
      case value: T => value
    }
  }
}

fn three() -> i64 { 3 }
fn present(n: i64) -> Choice i64 { n }
fn absent() -> Choice i64 { nil }
fn someText() -> Choice String { "ada" }
fn noText() -> Choice String { nil }
fn missing() -> Error { Missing { message: "missing" } }

fn asNum(value: Result i64) -> i64 {
  value match {
    case n: i64 => n,
    case _: Error => 0
  }
}

fn textOf(value: Result String) -> String {
  value match {
    case s: String => s,
    case e: Error => e.message()
  }
}

fn main() {
  print(asNum(present(three()).ok_or(missing())))
  print(asNum(absent().ok_or(missing())))
  print(textOf(someText().ok_or(missing())))
  print(textOf(noText().ok_or(missing())))
}
`

const choiceUnwrapParitySource = `
struct Missing {
  message: String,
}

impl Error for Missing {
  fn message(self: Self) -> String { self.message }
  fn cause(self: Self) -> ?Error { nil }
}

union Choice T = nil | T

methods Choice T {
  fn unwrap(self: Self) -> T {
    self match {
      case value: T => value,
      case nil => {
        raise Missing { message: "missing" }
      }
    }
  }
}

fn three() -> i64 { 3 }
fn present(n: i64) -> Choice i64 { n }
fn absent() -> Choice i64 { nil }
fn someText() -> Choice String { "ada" }
fn noText() -> Choice String { nil }

fn main() {
  print(present(three()).unwrap())
  print(someText().unwrap())
  text := ""
  absent().unwrap() rescue {
    case e: Missing => { text = e.message(); 0 },
    case _ => 0
  }
  print(text)
  print(noText().unwrap() rescue {
    case e: Missing => e.message(),
    case _ => "other"
  })
}
`

const choiceFilterParitySource = `
union Choice T = nil | T

methods Choice T {
  fn filter(self: Self, pred: T -> bool) -> Choice T {
    self match {
      case nil => nil,
      case value: T => if pred(value) { value } else { nil }
    }
  }
}

fn zero() -> i64 { 0 }
fn three() -> i64 { 3 }
fn four() -> i64 { 4 }
fn present(n: i64) -> Choice i64 { n }
fn absent() -> Choice i64 { nil }
fn someText() -> Choice String { "ada" }
fn blank() -> Choice String { "" }
fn noText() -> Choice String { nil }

fn asNum(value: Choice i64) -> i64 {
  value match {
    case nil => 0,
    case n: i64 => n
  }
}

fn textOf(value: Choice String) -> String {
  value match {
    case nil => "none",
    case s: String => s
  }
}

fn main() {
  print(asNum(present(three()).filter(fn(n: i64) -> bool { n > zero() })))
  print(asNum(present(zero()).filter(fn(n: i64) -> bool { n > zero() })))
  print(asNum(absent().filter(fn(n: i64) -> bool { n > zero() })))
  print(asNum(present(four()).filter(fn(n: i64) -> bool { n == three() })))
  print(textOf(someText().filter(fn(s: String) -> bool { s != "" })))
  print(textOf(blank().filter(fn(s: String) -> bool { s != "" })))
  print(textOf(noText().filter(fn(s: String) -> bool { s != "" })))
}
`

const choiceAndThenParitySource = `
union Choice T = nil | T

methods Choice T {
  fn and_then<U>(self: Self, f: T -> Choice U) -> Choice U {
    self match {
      case nil => nil,
      case value: T => f(value)
    }
  }
}

fn zero() -> i64 { 0 }
fn three() -> i64 { 3 }
fn four() -> i64 { 4 }
fn present(n: i64) -> Choice i64 { n }
fn absent() -> Choice i64 { nil }
fn someText() -> Choice String { "ada" }
fn blank() -> Choice String { "" }

fn asNum(value: Choice i64) -> i64 {
  value match {
    case nil => 0,
    case n: i64 => n
  }
}

fn textOf(value: Choice String) -> String {
  value match {
    case nil => "none",
    case s: String => s
  }
}

fn main() {
  print(asNum(present(three()).and_then<i64>(fn(n: i64) -> Choice i64 { n + n })))
  print(asNum(absent().and_then<i64>(fn(n: i64) -> Choice i64 { n + n })))
  print(asNum(present(zero()).and_then<i64>(fn(n: i64) -> Choice i64 {
    if n == zero() { nil } else { n + n }
  })))
  print(asNum(present(three()).and_then<i64>(fn(n: i64) -> Choice i64 { n + n }).and_then<i64>(fn(n: i64) -> Choice i64 {
    if n > four() { nil } else { n }
  })))
  print(textOf(someText().and_then<String>(fn(s: String) -> Choice String { s + "!" })))
  print(textOf(blank().and_then<String>(fn(s: String) -> Choice String {
    if s == "" { nil } else { s + "!" }
  })))
}
`

const choiceMapParitySource = `
union Choice T = nil | T

methods Choice T {
  fn unwrap_or(self: Self, fallback: T) -> T {
    self match {
      case nil => fallback,
      case value: T => value
    }
  }
  fn map<U>(self: Self, f: T -> U) -> Choice U {
    self match {
      case nil => nil,
      case value: T => f(value)
    }
  }
}

fn three() -> i64 { 3 }
fn four() -> i64 { 4 }
fn present(n: i64) -> Choice i64 { n }
fn absent() -> Choice i64 { nil }
fn someText() -> Choice String { "ada" }
fn noText() -> Choice String { nil }

fn asNum(value: Choice i64) -> i64 {
  value match {
    case nil => 0,
    case n: i64 => n
  }
}

fn textOf(value: Choice String) -> String {
  value match {
    case nil => "none",
    case s: String => s
  }
}

fn main() {
  print(asNum(present(three()).map<i64>(fn(n: i64) -> i64 { n + n })))
  print(asNum(absent().map<i64>(fn(n: i64) -> i64 { n + n }).unwrap_or(four())))
  print(textOf(someText().map<String>(fn(s: String) -> String { s + "!" })))
  print(textOf(noText().map<String>(fn(s: String) -> String { s + "!" })))
}
`

const choiceOrElseParitySource = `
union Choice T = nil | T

methods Choice T {
  fn or_else(self: Self, alt: () -> Choice T) -> Choice T {
    self match {
      case nil => alt(),
      case value: T => self
    }
  }
}

fn three() -> i64 { 3 }
fn four() -> i64 { 4 }
fn present(n: i64) -> Choice i64 { n }
fn absent() -> Choice i64 { nil }
fn zed() -> Choice String { "zed" }
fn someText() -> Choice String { "ada" }
fn noText() -> Choice String { nil }

fn asNum(value: Choice i64) -> i64 {
  value match {
    case nil => 0,
    case n: i64 => n
  }
}

fn textOf(value: Choice String) -> String {
  value match {
    case nil => "none",
    case s: String => s
  }
}

fn main() {
  print(asNum(absent().or_else(fn() -> Choice i64 { present(four()) })))
  print(asNum(present(three()).or_else(fn() -> Choice i64 { present(four()) })))
  print(textOf(noText().or_else(fn() -> Choice String { zed() })))
  print(textOf(someText().or_else(fn() -> Choice String { zed() })))
}
`

const choiceMethodParitySource = `
union Choice T = nil | T

methods Choice T {
  fn unwrap_or(self: Self, fallback: T) -> T {
    self match {
      case nil => fallback,
      case value: T => value
    }
  }
}

fn three() -> i64 { 3 }
fn four() -> i64 { 4 }
fn present(n: i64) -> Choice i64 { n }
fn absent() -> Choice i64 { nil }
fn someText() -> Choice String { "ada" }
fn noText() -> Choice String { nil }

fn main() {
  print(absent().unwrap_or(three()))
  print(present(four()).unwrap_or(three()))
  print(noText().unwrap_or("none"))
  print(someText().unwrap_or("none"))
}
`

const unionWhereParitySource = `
interface Greeter for Self {
  fn greet(self: Self) -> String
}
struct Person { name: String }
impl Greeter for Person {
  fn greet(self: Self) -> String { "hi " + self.name }
}
union Box T: Greeter = nil | T
fn show(value: Box Person) -> String {
  value match {
    case nil => "none"
    case person: Person => person.greet()
  }
}
fn main() {
  person := Person { name: "Ada" }
  print(show(person))
  print(show(nil))
}
`

const methodWhereParitySource = `
interface Greeter for Self {
  fn greet(self: Self) -> String
}
struct Person { name: String }
impl Greeter for Person {
  fn greet(self: Self) -> String { "hi " + self.name }
}
union Box T = nil | T
methods Box T where T: Greeter {
  fn label(self: Self, value: T) -> String { value.greet() }
}
fn main() {
  person := Person { name: "Ada" }
  box: Box Person = nil
  print(box.label(person))
}
`

const choiceUnionParitySource = `
union Choice T = nil | T

fn three() -> i64 { 3 }
fn four() -> i64 { 4 }

fn unwrap_or(value: Choice i64, fallback: i64) -> i64 {
  value match {
    case nil => fallback,
    case n: i64 => n
  }
}

fn present(n: i64) -> Choice i64 { n }
fn absent() -> Choice i64 { nil }

fn text(value: Choice String) -> String {
  value match {
    case nil => "none",
    case s: String => s
  }
}

fn main() {
  print(unwrap_or(absent(), three()))
  print(unwrap_or(present(four()), three()))
  print(text(nil))
  print(text("ada"))
}
`

const maybeUnionParitySource = `
union Maybe = nil | i64 | bool

fn three() -> i64 { 3 }

fn bit(value: Maybe) -> String {
  value match {
    case nil => "none",
    case flag: bool => if flag { "yes" } else { "no" },
    case _: i64 => "num"
  }
}

fn main() {
  print(bit(nil))
  print(bit(true))
  print(bit(false))
  print(bit(three()))
}
`

const nilUnionParitySource = `
fn show(value: nil | String) -> String {
  value match {
    case nil => "none",
    case text: String => text
  }
}

fn pick(flag: bool) -> nil | String {
  if flag { nil } else { "go" }
}

fn main() {
  print(show(pick(true)))
  print(show(pick(false)))
  print(show("ada"))
}
`

const valueUnionParitySource = `
union Value = i64 | String

fn three() -> i64 { 3 }

fn show(value: Value) -> String {
  value match {
    case _: i64 => "num",
    case text: String => text
  }
}

fn asNum(value: Value) -> i64 {
  value match {
    case n: i64 => n,
    case text: String => 0
  }
}

fn pick(flag: bool) -> Value {
  if flag { three() } else { "go" }
}

fn main() {
  print(show(pick(true)))
  print(show(pick(false)))
  print(asNum(pick(true)))
  print(asNum(pick(false)))
  print(show(three()))
  print(show("ada"))
}
`

const inlineValueUnionParitySource = `
fn three() -> i64 { 3 }

fn show(value: i64 | String) -> String {
  value match {
    case _: i64 => "num",
    case text: String => text
  }
}

fn pick(flag: bool) -> i64 | String {
  if flag { "go" } else { three() }
}

fn main() {
  print(show(pick(true)))
  print(show(pick(false)))
  print(show("ada"))
}
`

const inlineUnionParitySource = `
struct Cat { name: String }
struct Dog { age: i64 }

fn describe(value: Cat | Dog) -> String {
  value match {
    case cat: Cat => cat.name,
    case dog: Dog => "dog"
  }
}

fn years(value: Cat | Dog) -> i64 {
  value match {
    case cat: Cat => 0,
    case dog: Dog => dog.age
  }
}

fn pick(flag: bool) -> Cat | Dog {
  if flag {
    Cat { name: "Ada" }
  } else {
    Dog { age: 3 }
  }
}

fn main() {
  print(describe(pick(true)))
  print(describe(pick(false)))
  print(years(pick(false)))
  print(describe(Cat { name: "Bea" }))
}
`

const unionParitySource = `
struct Circle { radius: i64 }
struct Rect { width: i64, height: i64 }
union Shape = Circle | Rect

fn area(shape: Shape) -> i64 {
  shape match {
    case c: Circle => c.radius * c.radius,
    case r: Rect => r.width * r.height
  }
}

fn choose(flag: bool) -> Shape {
  if flag {
    Circle { radius: 3 }
  } else {
    Rect { width: 2, height: 5 }
  }
}

fn main() {
  print(area(choose(true)))
  print(area(choose(false)))
  print(area(Circle { radius: 4 }))
}
`

const displayParitySource = "interface Display for Self {\n  fn to_string(self: Self) -> String\n}\n\nstruct Label {\n  text: String\n}\n\nstruct Count {\n  n: i64\n}\n\nimpl Display for Label {\n  fn to_string(self: Self) -> String { \"L:\" + self.text }\n}\n\nimpl Display for Count {\n  fn to_string(self: Self) -> String {\n    if self.n == 4 { \"n=4\" } else { \"n=?\" }\n  }\n}\n\nfn show(value: Display) -> String {\n  `item ${value}`\n}\n\nfn main() {\n  label := Label { text: \"Ada\" }\n  count := Count { n: 4 }\n  print(`hello ${label}`)\n  print(show(label))\n  print(`count ${count}`)\n  print(show(count))\n}\n"

const textParitySource = "fn mark() -> i64 {\n  print(1)\n  20\n}\n\nfn word() -> String { \"ok\" }\n\nfn main() {\n  name := \"Ada\"\n  n := 20\n  flag := false\n  print(`hello ${name}`)\n  print(`${n} ${flag}`)\n  print(`sum ${n + 1}`)\n  print(`x${mark()}y`)\n  print(`go ${word()}`)\n  print(`back\\`tick`)\n  print(`dollar \\${not code}`)\n  print(`line\\nnext`)\n  print(``)\n  print(`a` + `b`)\n}\n"

const breakpointParitySource = `
fn note() -> i64 {
  print(2)
  2
}

fn main() {
  keep := false
  plain := breakpoint 'done {
    if keep { break 'done 1 }
    6
  }
  print(plain)
  found := breakpoint 'find {
    for n in 1..5 {
      if n == 4 { break 'find n }
    }
    0
  }
  print(found)
  missed := breakpoint 'find {
    for n in 1..3 {
      if n == 9 { break 'find n }
    }
    0
  }
  print(missed)
  hit := breakpoint 'outer {
    step := 0
    breakpoint 'inner {
      step = step + 1
      if step == 1 { break 'outer 5 } else { break 'inner 1 }
    }
    7
  }
  print(hit)
  keep2 := false
  shadowed := breakpoint 'name {
    if keep2 { break 'name 4 }
    inner := breakpoint 'name {
      break 'name 3
    }
    inner + 1
  }
  print(shadowed)
  breakpoint 'done {
    break 'done note()
  }
  chosen := breakpoint 'pick {
    flag := true
    if flag { break 'pick 8 }
    1
  }
  print(chosen)
}
`

const loopParitySource = `
fn side() -> i64 {
  print(8)
  8
}

fn main() {
  n := 0
  loop {
    n = n + 1
    if n < 3 { continue }
    break
  }
  print(n)
  got := loop {
    break side()
  }
  print(got)
  total := 0
  i := 0
  loop {
    i = i + 1
    if i > 2 { break }
    j := 0
    loop {
      j = j + 1
      if j == 2 { continue }
      if j == 4 { break }
      total = total + 1
    }
  }
  print(total)
  sum := loop {
    acc := 0
    p := 1
    loop {
      if p > 3 { break }
      acc = acc + p
      p = p + 1
    }
    break acc
  }
  print(sum)
  picked := loop {
    k := 0
    loop {
      k = k + 1
      if k == 1 { continue }
      break k
    }
    if k == 2 { break 4 }
    break 5
  }
  print(picked)
}
`

const jumpParitySource = `
fn side() -> i64 {
  print(9)
  9
}

fn main() {
  total := 0
  i := 0
  while i < 10 {
    i = i + 1
    if i == 3 { continue }
    if i == 7 { break }
    total = total + i
  }
  print(total)
  found: i64 := 0
  for n in 1..10 {
    if n == 4 { continue }
    if n == 8 { break }
    found = found + n
  }
  print(found)
  outer := 0
  a := 0
  while a < 3 {
    a = a + 1
    b := 0
    while b < 5 {
      b = b + 1
      if b == 2 { continue }
      if b == 4 { break }
      outer = outer + 1
    }
  }
  print(outer)
  skipped: i64 := 0
  for n in 5.down_to(1) {
    if n == 3 { continue }
    if n == 2 { break }
    skipped = skipped + n
  }
  print(skipped)
  marks := 0
  for x in 1..2 {
    for y in 1..3 {
      if y == 2 { continue }
      marks = marks + 1
    }
  }
  print(marks)
  while true {
    break side()
  }
}
`

const forParitySource = `
fn main() {
  total := 0
  for n in [1, 2, 3] {
    total = total + n
  }
  print(total)
  n := 9
  for n in [4] {
    print(n)
    n = n + 10
    print(n)
  }
  print(n)
  for n in 1..3 {
    print(n)
  }
  for n in 1...3 {
    print(n)
  }
  for n in 3.down_to(1) {
    print(n)
  }
  for n in 3.down_to(2) {
    print(n)
  }
  for n in 2..2 {
    print(n)
  }
  seen: i64 := 0
  for skipped in 2...2 {
    seen = seen + skipped
  }
  print(seen)
  values := 4..5
  for n in values {
    print(n)
  }
  start := 1
  end := 3
  for n in start..end {
    print(n)
  }
  for w in ["a", "b"] {
    print(w)
  }
  for flag in [true, false] {
    print(flag)
  }
  boxes := 0
  for a in 1..2 {
    for b in 1...3 {
      boxes = boxes + 1
    }
  }
  print(boxes)
  visits := 0
  for item in [8, 8, 8] {
    visits = visits + item
  }
  print(visits)
}
`
