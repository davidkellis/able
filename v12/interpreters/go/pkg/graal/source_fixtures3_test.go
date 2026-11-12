package graal

const unionGenericStaticSource = `
union Box T = nil | T
methods Box T {
  fn of(value: T) -> Self { value }
  fn empty() -> Self { nil }
  fn text(self: Self) -> String {
    self match {
      case nil => "none",
      case word: String => word
    }
  }
}
fn main() {
  item := Box.of("Ada")
  print(item.text())
  other := Box.of<String>("Bea")
  print(other.text())
  missing := Box.empty<String>()
  print(missing.text())
}
`

const genericStaticParitySource = `
struct Box T { value: T }
methods Box T {
  fn make(text: T) -> Self { Box T { value: text } }
  fn read(self: Self) -> T { self.value }
}
fn one() -> i64 { 1 }
fn main() {
  item := Box.make("Ada")
  print(item.read())
  num := Box.make(one())
  print(num.read())
  other := Box.make<String>("Bea")
  print(other.read())
}
`

const staticMethodParitySource = `
struct Wrapper { value: String }
methods Wrapper {
  fn make(text: String) -> Self { Wrapper { value: text } }
  fn read(self: Self) -> String { self.value }
}
fn main() {
  item := Wrapper.make("Ada")
  print(item.read())
}
`

const shorthandMethodParitySource = `
interface Display for Self {
  fn show(self: Self) -> String
}
struct Wrapper { value: String }
impl Display for Wrapper {
  fn #show() -> String { #value }
}
methods Wrapper {
  fn #read() -> String { #value }
}
fn main() {
  item := Wrapper { value: "Ada" }
  print(item.read())
  print(item.show())
}
`

const shorthandAssignParitySource = `
struct Counter { value: i64 }
methods Counter {
  fn #add(amount: i64) -> i64 {
    #value = #value + amount
    #value
  }
}
fn one() -> i64 { 1 }
fn main() {
  c := Counter { value: one() }
  print(c.add(one()))
  print(c.value)
}
`

const shorthandCompoundParitySource = `
struct Counter { value: i64 }
methods Counter {
  fn #add(amount: i64) -> i64 {
    #value += amount
    #value
  }
}
fn one() -> i64 { 1 }
fn main() {
  c := Counter { value: one() }
  print(c.add(one()))
  print(c.value)
}
`

const shorthandCallParitySource = `
struct Counter { value: i64 }
methods Counter {
  fn #bump(amount: i64) -> i64 { amount }
  fn #twice(amount: i64) -> i64 { #bump(amount) + #bump(amount) }
}
fn one() -> i64 { 1 }
fn main() {
  c := Counter { value: one() }
  print(c.twice(one()))
  print(c.value)
}
`

const inferredGenericParitySource = `
interface Greeter for Self {
  fn greet(self: Self) -> String
}
struct Person { name: String }
impl Greeter for Person {
  fn greet(self: Self) -> String { "hi " + self.name }
}
fn identity(value: T) -> T { value }
fn shout(value: T) -> String where T: Greeter { value.greet() }
fn one() -> i64 { 1 }
fn main() {
  print(identity(one()))
  print(identity("ada"))
  print(shout(Person { name: "Ada" }))
}
`

const aliasParitySource = `
type Count = i64
struct Box { n: Count }
fn double(n: Count) -> Count { n + n }
fn one() -> i64 { 1 }
fn main() {
  box := Box { n: one() }
  print(double(box.n))
}
`

const structAliasParitySource = `
struct Point { x: i64, y: i64 }
type Coord = Point
fn one() -> i64 { 1 }
fn slide(p: Coord) -> i64 { p.x + p.y }
fn main() {
  p := Coord { x: one(), y: one() }
  print(slide(p))
  print(p.x)
}
`

const ifaceAliasParitySource = `
interface Greeter for Self {
  fn greet(self: Self) -> String
}
type Show = Greeter
struct Person { name: String }
impl Show for Person {
  fn greet(self: Self) -> String { "hi " + self.name }
}
fn speak(value: Show) -> String { value.greet() }
fn shout(value: T) -> String where T: Show { value.greet() }
fn main() {
  person := Person { name: "Ada" }
  print(speak(person))
  print(shout(person))
}
`

const genericAliasParitySource = `
struct Box T { value: T }
type Holder T = Box T
fn one() -> i64 { 1 }
fn show(box: Holder String) -> String { box.value }
fn num(box: Holder i64) -> i64 { box.value }
fn main() {
  print(show(Holder String { value: "Ada" }))
  print(num(Holder i64 { value: one() }))
}
`

const aliasWhereParitySource = `
interface Greeter for Self {
  fn greet(self: Self) -> String
}
struct Person { name: String }
impl Greeter for Person {
  fn greet(self: Self) -> String { "hi " + self.name }
}
struct Box T { value: T }
type Holder T where T: Greeter = Box T
fn show(box: Holder Person) -> String { box.value.greet() }
fn main() {
  person := Person { name: "Ada" }
  print(show(Holder Person { value: person }))
}
`

const unionAliasParitySource = `
struct Red {}
struct Green {}
union Color = Red | Green
type Hue = Color
type Maybe T = nil | T
fn paint(color: Hue) -> String {
  color match {
    case Red => "red",
    case Green => "green"
  }
}
fn unwrap_or(value: Maybe i64, fallback: i64) -> i64 {
  value match {
    case nil => fallback,
    case n: i64 => n
  }
}
fn one() -> i64 { 1 }
fn main() {
  print(paint(Red {}))
  print(paint(Green {}))
  print(unwrap_or(one(), one()))
  print(unwrap_or(nil, one()))
}
`

const genericDefaultParitySource = `
interface Echo for Self {
  fn pass<T>(self: Self, value: T) -> T { value }
  fn label(self: Self) -> String
}
struct Box { title: String }
impl Echo for Box {
  fn label(self: Self) -> String { self.title }
}
fn one() -> i64 { 1 }
fn main() {
  box := Box { title: "Ada" }
  print(box.pass(one()))
  print(box.pass("ok"))
  print(box.label())
}
`

const blanketGenericMethodParitySource = `
interface Echo for Self {
  fn pass<T>(self: Self, value: T) -> T { value }
}
struct Wrap U { label: U }
impl <U> Echo for Wrap U {}
fn one() -> i64 { 1 }
fn show(box: Wrap String) -> i64 { box.pass(one()) }
fn text(box: Wrap String) -> String { box.pass("ok") }
fn main() {
  box := Wrap String { label: "Ada" }
  print(show(box))
  print(text(box))
  print(box.label)
}
`

const blanketGenericIfaceMethodParitySource = `
interface Echo <U> for Self {
  fn item(self: Self) -> U
  fn pass<T>(self: Self, value: T) -> T { value }
  fn tag<T>(self: Self, value: T) -> String { "default" }
}
struct Box V { label: V }
impl <U> Echo U for Box U {
  fn item(self: Self) -> U { self.label }
  fn tag<T>(self: Self, value: T) -> String { "override" }
}
fn one() -> i64 { 1 }
fn name(box: Box String) -> String { box.item() }
fn text(box: Box String) -> String { box.pass("ok") }
fn mark(box: Box String) -> String { box.tag("x") }
fn viaName(box: Echo String) -> String { box.item() }
fn viaText(box: Echo String) -> String { box.pass("ok") }
fn main() {
  box := Box String { label: "Ada" }
  print(name(box))
  print(text(box))
  print(mark(box))
  print(viaName(box))
  print(viaText(box))
  num := Box i64 { label: one() }
  print(num.item())
  print(num.tag(one()))
}
`

const blanketGenericIfaceOverrideSource = `
interface Echo <U> for Self {
  fn tag<T>(self: Self, value: T) -> String { "default" }
}
struct Box V { label: V }
impl <U> Echo U for Box U {
  fn tag<T>(self: Self, value: T) -> String { "override" }
}
fn via(box: Echo String) -> String { box.tag("x") }
fn main() {
  box := Box String { label: "Ada" }
  print(via(box))
}
`

const implInferredParitySource = `
interface Greeter for Self {
  fn greet(self: Self) -> String
}
interface Echo for Self {
  fn pass<T>(self: Self, value: T) -> String where T: Greeter { "default" }
}
struct Person { name: String }
struct Box { title: String }
struct Wrap U { label: U }
impl Greeter for Person {
  fn greet(self: Self) -> String { "hi " + self.name }
}
impl Echo for Box {
  fn pass(self: Self, value: T) -> String where T: Greeter { value.greet() }
}
impl <U> Echo for Wrap U {
  fn pass(self: Self, value: T) -> String where T: Greeter { value.greet() }
}
fn through(box: Wrap String, person: Person) -> String { box.pass(person) }
fn main() {
  person := Person { name: "Ada" }
  box := Box { title: "box" }
  print(box.pass(person))
  wrap := Wrap String { label: "wrap" }
  print(through(wrap, person))
}
`

const fnValParitySource = `
fn three() -> i64 { 3 }
fn four() -> i64 { 4 }
fn add(x: i64, y: i64) -> i64 { x + y }
fn call0(f: () -> i64) -> i64 { f() }
fn call2(f: (i64, i64) -> i64) -> i64 { f(three(), four()) }
fn main() {
  print(call0(four))
  print(call2(add))
}
`

const structUpdateParitySource = `
struct Point { x: i64, y: i64 }
fn three() -> i64 { 3 }
fn four() -> i64 { 4 }
fn five() -> i64 { 5 }
fn main() {
  p := Point { x: three(), y: four() }
  q := Point { ...p, x: five() }
  print(q.x)
  print(q.y)
  r := Point { ...q, y: three() }
  print(r.x)
  print(r.y)
  x := five()
  s := Point { x, y: four() }
  print(s.x)
  print(s.y)
}
`

const positionalParitySource = `
struct Pair { i64, i64 }
fn three() -> i64 { 3 }
fn four() -> i64 { 4 }
fn show(p: Pair) -> i64 {
  p match {
    case Pair { a, b } => a + b
  }
}
fn main() {
  p := Pair { three(), four() }
  print(p.0)
  print(p.1)
  print(show(p))
  p.0 = four()
  print(p.0)
  print(show(p))
}
`

const fn2ParitySource = `
fn call2(f: (i64, i64) -> i64) -> i64 { f(three(), four()) }
fn three() -> i64 { 3 }
fn four() -> i64 { 4 }
fn main() {
  print(call2(fn(x: i64, y: i64) -> i64 { x + y }))
  n := three()
  print(call2(fn(x: i64, y: i64) -> i64 { x + y + n }))
  n = four()
  print(call2(fn(x: i64, y: i64) -> i64 { x + y + n }))
}
`

const captureParitySource = `
fn call0(f: () -> i64) -> i64 { f() }
fn call1(f: i64 -> i64) -> i64 { f(three()) }
fn callS(f: () -> String) -> String { f() }
fn three() -> i64 { 3 }
fn four() -> i64 { 4 }
fn main() {
  n := three()
  later := fn() -> i64 { n }
  n = four()
  print(call0(later))
  print(call1(fn(x: i64) -> i64 { x + n }))
  a := three()
  b := four()
  print(call1(fn(x: i64) -> i64 { x + a + b }))
  n = three()
  print(call0(later))
  label := "ada"
  read := fn() -> String { label + "!" }
  print(callS(read))
  label = "bea"
  print(callS(read))
}
`

const structMethodParitySource = `
struct Point {
  x: i64,
  y: i64,
}

methods Point {
  fn manhattan(self: Self) -> i64 { self.x + self.y }
  fn shift(self: Self, dx: i64, dy: i64) -> Point {
    Point { x: self.x + dx, y: self.y + dy }
  }
}

fn three() -> i64 { 3 }
fn four() -> i64 { 4 }

fn origin() -> Point { Point { x: three(), y: four() } }

fn main() {
  print(origin().manhattan())
  moved := origin().shift(three(), four())
  print(moved.x)
  print(moved.y)
  print(moved.manhattan())
}
`

const resultMapParitySource = `
struct Missing {
  message: String,
}

impl Error for Missing {
  fn message(self: Self) -> String { self.message }
  fn cause(self: Self) -> ?Error { nil }
}

union Choice T = nil | T
union Result T = Error | T

methods Result T {
  fn map<U>(self: Self, f: T -> U) -> Result U {
    self match {
      case value: T => f(value),
      case err: Error => err
    }
  }
  fn map_err(self: Self, f: Error -> Error) -> Result T {
    self match {
      case value: T => value,
      case err: Error => f(err)
    }
  }
  fn and_then<U>(self: Self, f: T -> Result U) -> Result U {
    self match {
      case value: T => f(value),
      case err: Error => err
    }
  }
  fn or_else(self: Self, alt: () -> Result T) -> Result T {
    self match {
      case value: T => value,
      case _: Error => alt()
    }
  }
  fn ok(self: Self) -> Choice T {
    self match {
      case value: T => value,
      case _: Error => nil
    }
  }
  fn err(self: Self) -> Choice Error {
    self match {
      case _: T => nil,
      case err: Error => err
    }
  }
}

fn three() -> i64 { 3 }
fn four() -> i64 { 4 }
fn okNum() -> Result i64 { three() }
fn badNum() -> Result i64 { Missing { message: "missing" } }
fn okText() -> Result String { "ada" }
fn badText() -> Result String { Missing { message: "gone" } }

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

fn choiceNum(value: Choice i64) -> i64 {
  value match {
    case nil => 0,
    case n: i64 => n
  }
}

fn errText(value: Choice Error) -> String {
  value match {
    case nil => "none",
    case e: Error => e.message()
  }
}

fn main() {
  print(asNum(okNum().map<i64>(fn(n: i64) -> i64 { n + n })))
  print(asNum(badNum().map<i64>(fn(n: i64) -> i64 { n + n })))
  print(textOf(okText().map<String>(fn(s: String) -> String { s + "!" })))
  print(textOf(badText().map<String>(fn(s: String) -> String { s + "!" })))
  print(asNum(okNum().map_err(fn(e: Error) -> Error { Missing { message: "changed" } })))
  print(textOf(badText().map_err(fn(e: Error) -> Error { Missing { message: "changed" } })))
  print(asNum(okNum().and_then<i64>(fn(n: i64) -> Result i64 { n + n })))
  print(asNum(badNum().and_then<i64>(fn(n: i64) -> Result i64 { n + n })))
  print(asNum(okNum().and_then<i64>(fn(n: i64) -> Result i64 { Missing { message: "nope" } })))
  print(asNum(okNum().or_else(fn() -> Result i64 { four() })))
  print(asNum(badNum().or_else(fn() -> Result i64 { four() })))
  print(choiceNum(okNum().ok()))
  print(choiceNum(badNum().ok()))
  print(errText(okNum().err()))
  print(errText(badNum().err()))
}
`

const resultUnwrapOrElseParitySource = `
struct Missing {
  message: String,
}

impl Error for Missing {
  fn message(self: Self) -> String { self.message }
  fn cause(self: Self) -> ?Error { nil }
}

union Result T = Error | T

methods Result T {
  fn unwrap_or_else(self: Self, alt: () -> T) -> T {
    self match {
      case value: T => value,
      case _: Error => alt()
    }
  }
}

fn three() -> i64 { 3 }
fn four() -> i64 { 4 }
fn okNum() -> Result i64 { three() }
fn badNum() -> Result i64 { Missing { message: "missing" } }
fn okText() -> Result String { "ada" }
fn badText() -> Result String { Missing { message: "gone" } }

fn main() {
  print(okNum().unwrap_or_else(fn() -> i64 {
    print(9)
    four()
  }))
  print(badNum().unwrap_or_else(fn() -> i64 { four() }))
  print(okText().unwrap_or_else(fn() -> String {
    print(8)
    "none"
  }))
  print(badText().unwrap_or_else(fn() -> String { "none" }))
}
`

const resultUnwrapOrParitySource = `
struct Missing {
  message: String,
}

impl Error for Missing {
  fn message(self: Self) -> String { self.message }
  fn cause(self: Self) -> ?Error { nil }
}

union Result T = Error | T

methods Result T {
  fn unwrap_or(self: Self, fallback: T) -> T {
    self match {
      case value: T => value,
      case _: Error => fallback
    }
  }
}

fn three() -> i64 { 3 }
fn four() -> i64 { 4 }
fn okNum() -> Result i64 { three() }
fn badNum() -> Result i64 { Missing { message: "missing" } }
fn okText() -> Result String { "ada" }
fn badText() -> Result String { Missing { message: "gone" } }

fn main() {
  print(okNum().unwrap_or(four()))
  print(badNum().unwrap_or(four()))
  print(okText().unwrap_or("none"))
  print(badText().unwrap_or("none"))
}
`

const resultUnwrapParitySource = `
struct Missing {
  message: String,
}

struct ResultUnwrapError {
  cause: Error,
}

impl Error for Missing {
  fn message(self: Self) -> String { self.message }
  fn cause(self: Self) -> ?Error { nil }
}

impl Error for ResultUnwrapError {
  fn message(self: Self) -> String { "unwrap" }
  fn cause(self: Self) -> ?Error { self.cause }
}

union Result T = Error | T

methods Result T {
  fn unwrap(self: Self) -> T {
    self match {
      case value: T => value,
      case err: Error => {
        raise ResultUnwrapError { cause: err }
      }
    }
  }
}

fn three() -> i64 { 3 }
fn okNum() -> Result i64 { three() }
fn badNum() -> Result i64 { Missing { message: "missing" } }
fn okText() -> Result String { "ada" }
fn badText() -> Result String { Missing { message: "gone" } }

fn main() {
  print(okNum().unwrap())
  print(okText().unwrap())
  text := ""
  badNum().unwrap() rescue {
    case e: ResultUnwrapError => { text = e.cause.message(); 0 },
    case _ => 0
  }
  print(text)
  print(badText().unwrap() rescue {
    case e: ResultUnwrapError => e.cause.message(),
    case _ => "other"
  })
}
`

const resultOkParitySource = `
struct Missing {
  message: String,
}

impl Error for Missing {
  fn message(self: Self) -> String { self.message }
  fn cause(self: Self) -> ?Error { nil }
}

union Result T = Error | T

methods Result T {
  fn is_ok(self: Self) -> bool {
    self match {
      case _: T => true,
      case _: Error => false
    }
  }
  fn is_err(self: Self) -> bool { !self.is_ok() }
}

fn three() -> i64 { 3 }
fn okNum() -> Result i64 { three() }
fn badNum() -> Result i64 { Missing { message: "missing" } }
fn okText() -> Result String { "ada" }
fn badText() -> Result String { Missing { message: "gone" } }

fn main() {
  print(okNum().is_ok())
  print(badNum().is_ok())
  print(okText().is_ok())
  print(badText().is_ok())
  print(okNum().is_err())
  print(badNum().is_err())
  print(okText().is_err())
  print(badText().is_err())
}
`

const choiceOkOrElseParitySource = `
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
  fn ok_or_else(self: Self, f: () -> Error) -> Result T {
    self match {
      case nil => f(),
      case value: T => value
    }
  }
}

fn three() -> i64 { 3 }
fn present(n: i64) -> Choice i64 { n }
fn absent() -> Choice i64 { nil }
fn someText() -> Choice String { "ada" }
fn noText() -> Choice String { nil }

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
  print(asNum(present(three()).ok_or_else(fn() -> Error {
    print(9)
    Missing { message: "early" }
  })))
  print(asNum(absent().ok_or_else(fn() -> Error {
    Missing { message: "missing" }
  })))
  print(textOf(someText().ok_or_else(fn() -> Error {
    print(8)
    Missing { message: "early" }
  })))
  print(textOf(noText().ok_or_else(fn() -> Error {
    Missing { message: "gone" }
  })))
}
`
