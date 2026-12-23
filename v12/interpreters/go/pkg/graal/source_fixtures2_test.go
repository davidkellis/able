package graal

const powParitySource = `
fn zero() -> i64 { 0 }
fn one() -> i64 { 1 }
fn two() -> i64 { 2 }
fn three() -> i64 { 3 }
fn four() -> i64 { 4 }
fn ten() -> i64 { 10 }
fn sixtythree() -> i64 { 63 }
fn main() {
  print(two() ^ ten())
  print(two() ^ zero())
  print(three() ^ four())
  print((0 - two()) ^ three())
  print((0 - two()) ^ two())
  print(zero() ^ ten())
  negative := ""
  two() ^ (0 - one()) rescue {
    case e: Error => { negative = e.message(); zero() }
  }
  print(negative)
  overflow := ""
  two() ^ sixtythree() rescue {
    case e: Error => { overflow = e.message(); zero() }
  }
  print(overflow)
}
`

const intOpParitySource = `
fn one() -> i64 { 1 }
fn two() -> i64 { 2 }
fn three() -> i64 { 3 }
fn max() -> i64 { 9223372036854775807 }
fn show(value: ?i64) -> i64 {
  value match {
    case n: i64 => n,
    case nil => 0
  }
}
fn missing(value: ?i64) -> String {
  value match {
    case n: i64 => "some",
    case nil => "none"
  }
}
fn main() {
  print(two().wrapping_add(three()))
  print(max().wrapping_add(one()))
  print(two().wrapping_mul(two()))
  print(max().wrapping_mul(two()))
  print(two().saturating_add(three()))
  print(max().saturating_add(one()))
  print(max().saturating_mul(two()))
  print(show(two().checked_add(three())))
  print(missing(max().checked_add(one())))
  print(missing(max().checked_mul(two())))
}
`

const divmodParitySource = `
fn zero() -> i64 { 0 }
fn three() -> i64 { 3 }
fn seven() -> i64 { 7 }
fn neg(n: i64) -> i64 { 0 - n }
fn main() {
  print(neg(seven()) // three())
  print(neg(seven()) % three())
  print(seven() // neg(three()))
  print(seven() % neg(three()))
  print(neg(seven()) // neg(three()))
  print(neg(seven()) % neg(three()))
  print(seven() // three())
  print(seven() % three())
  pair := neg(seven()) /% three()
  print(pair.quotient)
  print(pair.remainder)
  other := seven() /% neg(three())
  print(other.quotient)
  print(other.remainder)
  text := ""
  seven() // zero() rescue {
    case e: Error => { text = e.message(); zero() }
  }
  print(text)
}
`

const bitwiseParitySource = `
fn one() -> i64 { 1 }
fn three() -> i64 { 3 }
fn six() -> i64 { 6 }
fn eight() -> i64 { 8 }
fn nine() -> i64 { 9 }
fn zero() -> i64 { 0 }
fn sixtyfour() -> i64 { 64 }
fn main() {
  print(six() .& three())
  print(six() .| three())
  print(six() .^ three())
  print(.~ six())
  print(one() .<< three())
  print(nine() .>> one())
  print((0 - eight()) .>> one())
  text := ""
  one() .<< sixtyfour() rescue {
    case e: Error => { text = e.message(); zero() }
  }
  print(text)
}
`

const fieldMoreParitySource = `
interface Named for Self {
  fn name(self: Self) -> String
}
struct Person { name: String }
impl Named for Person {
  fn name(self: Self) -> String { self.name }
}
struct Num { value: ?i64 }
struct Hold { item: Named }
fn ten() -> i64 { 10 }
fn present() -> ?i64 { ten() }
fn person() -> Named { Person { name: "ada" } }
fn main() {
  Num { value::n: i64 } := Num { value: present() } else { return }
  print(n)
  Hold { item::who: Person } := Hold { item: person() } else { return }
  print(who.name())
}
`

const fieldNarrowParitySource = `
struct Red {}
struct Green {}
struct Wrap { color: Red | Green }
fn green() -> Red | Green { Green }
fn show(color: Green) -> String { "green" }
fn main() {
  item := Wrap { color: green() }
  Wrap { color::spot: Green } := item else { return }
  print(show(spot))
}
`

const narrowAssignParitySource = `
struct Red {}
struct Green {}
union Color = Red | Green
fn green() -> Color { Green }
fn show(color: Green) -> String { "green" }
fn main() {
  [color: Green] := [green()] else { return }
  print(show(color))
  if [spot: Red] := [green()] {
    print("bad")
  } else {
    print("error")
  }
}
`

const typedAssignParitySource = `
struct Pair { String, String }
fn ten() -> i64 { 10 }
fn twenty() -> i64 { 20 }
fn main() {
  data := [ten(), twenty()]
  [first: i64, second: i64] := data else { return }
  print(first)
  print(second)
  words := ["ada", "grace"]
  [who: String, other: String] := words else { return }
  print(who)
  print(other)
  pair := Pair { "ada", "grace" }
  Pair { left: String, right: String } := pair
  print(left)
  print(right)
}
`

const structLiteralAssignParitySource = `
struct Pair { String, String }
fn main() {
  pair := Pair { "ada", "grace" }
  Pair { "ada", second } := pair else { return }
  print(second)
  Pair { "lin", second } = Pair { "lin", "hope" } else { return }
  print(second)
  if Pair { "nope", other } := pair {
    print(other)
  } else {
    print("error")
  }
}
`

const patternMissParitySource = `
fn hit() -> String {
  words := ["ada", "grace"]
  ["ada", second] := words else { return "" }
  second
}
fn miss() -> String {
  kept := "ada"
  ["grace", kept] = ["ada", "lin"] else { return kept }
  kept
}
fn missLen() -> String {
  kept := "ada"
  extra := "kept"
  [kept, extra] = ["only"] else { return extra }
  extra
}
fn main() {
  print(hit())
  print(miss() rescue {
    case e: Error => e.message()
  })
  print(missLen() rescue {
    case e: Error => e.message()
  })
}
`

const literalAssignParitySource = `
fn main() {
  words := ["ada", "grace", "lin"]
  ["ada", second, "lin"] := words else { return }
  print(second)
  ["lin", second] = ["lin", "hope"] else { return }
  print(second)
  if ["nope", other, "lin"] := words {
    print(other)
  } else {
    print("error")
  }
  flags := [true, false]
  [true, flag] := flags else { return }
  print(flag)
}
`

const discardParitySource = `
fn zero() -> i64 { 0 }
fn ten() -> i64 { 10 }
fn forty() -> i64 { 40 }
fn main() {
  data := [ten()]
  _ = data.set(zero(), forty())
  print(data[zero()])
  _ = ten() + ten()
  print(ten())
  words := ["ada"]
  _ = words.set(zero(), "lin")
  print(words[zero()])
}
`

const arraySetValueParitySource = `
fn zero() -> i64 { 0 }
fn one() -> i64 { 1 }
fn ten() -> i64 { 10 }
fn forty() -> i64 { 40 }
fn main() {
  data := [ten(), ten()]
  label := data.set(zero(), forty()) match {
    case void => "ok",
    case _ => "bad"
  }
  print(label)
  print(data[zero()])
  missed := data.set(one() + one(), forty()) match {
    case void => "ok",
    case _ => "bad"
  }
  print(missed)
  print(data[one()])
  words := ["ada"]
  renamed := words.set(zero(), "lin") match {
    case void => "ok",
    case _ => "bad"
  }
  print(renamed)
  print(words[zero()])
}
`

const arrayLenParitySource = `
fn ten() -> i64 { 10 }
fn main() {
  values: Array i64 = Array.with_capacity(8)
  print(values.len())
  print(values.capacity())
  values.push(ten())
  values.push(ten())
  print(values.len())
  print(values.capacity())
  fresh: Array i64 = Array.new()
  print(fresh.len())
  print(fresh.capacity())
  data := [ten(), ten()]
  print(data.len())
  print(data.capacity())
  data.reserve(8)
  print(data.len())
  print(data.capacity())
  words: Array String = Array.with_capacity(4)
  words.push("ada")
  print(words.len())
  print(words.capacity())
}
`

// Slot 1 is never written: what a gap slot reads is unspecified (Graal's
// typed storage gives the zero value, the interpreter nil), so it is not read.
const arraySlotParitySource = `
fn zero() -> i32 { 0 }
fn one() -> i32 { 1 }
fn two() -> i32 { 2 }
fn ten() -> i64 { 10 }
fn twenty() -> i64 { 20 }
fn thirty() -> i64 { 30 }
fn main() {
  data := [ten()]
  data.write_slot(zero() - one(), thirty())
  data.write_slot(zero(), thirty())
  data.write_slot(two(), twenty())
  print(data[zero()])
  print(data[two()])
  print(data.read_slot(two()))
  words := ["ada"]
  words.write_slot(two(), "lin")
  print(words[zero()])
  print(words[two()])
  print(words.read_slot(zero()))
}
`

const arraySetParitySource = `
fn zero() -> i64 { 0 }
fn one() -> i64 { 1 }
fn ten() -> i64 { 10 }
fn twenty() -> i64 { 20 }
fn thirty() -> i64 { 30 }
fn forty() -> i64 { 40 }
fn main() {
  data := [ten(), twenty(), thirty()]
  data.set(one(), forty())
  print(data[zero()])
  print(data[one()])
  print(data[one() + one()])
  words := ["ada", "grace"]
  words.set(zero(), "lin")
  print(words[zero()])
  print(words[one()])
}
`

const arrayReserveParitySource = `
fn zero() -> i32 { 0 }
fn one() -> i32 { 1 }
fn two() -> i32 { 2 }
fn three() -> i32 { 3 }
fn eight() -> i32 { 8 }
fn ten() -> i64 { 10 }
fn twenty() -> i64 { 20 }
fn thirty() -> i64 { 30 }
fn forty() -> i64 { 40 }
fn show(value: ?i64) -> i64 {
  value match {
    case n: i64 => n,
    case nil => 0
  }
}
fn showText(value: ?String) -> String {
  value match {
    case text: String => text,
    case nil => "none"
  }
}
fn main() {
  data := [ten()]
  data.reserve(zero())
  data.reserve(eight())
  data.push(twenty())
  data.push(thirty())
  data.push(forty())
  print(data[zero()])
  print(data[one()])
  print(data[two()])
  print(data[three()])
  cloned := data.clone_shallow()
  print(show(cloned.pop()))
  print(data[three()])
  print(cloned[zero()])
  print(show(cloned.last()))
  cloned.push(ten())
  print(cloned[three()])
  words := ["ada", "grace"]
  words.reserve(eight())
  twin := words.clone_shallow()
  print(showText(twin.pop()))
  print(words[one()])
  twin.push("lin")
  print(twin[one()])
}
`

const arrayBulkParitySource = `
fn zero() -> i64 { 0 }
fn one() -> i64 { 1 }
fn ten() -> i64 { 10 }
fn twenty() -> i64 { 20 }
fn thirty() -> i64 { 30 }
fn forty() -> i64 { 40 }
fn show(value: ?i64) -> i64 {
  value match {
    case n: i64 => n,
    case nil => zero()
  }
}
fn main() {
  data := [ten()]
  gone := [forty()]
  print(show(gone.pop()))
  data.push_all(gone)
  more := [twenty(), thirty()]
  data.push_all(more)
  print(data[zero()])
  print(data[one()])
  print(data[one() + one()])
  print(data.is_empty())
  print(show(data.get(one())))
  print(show(data.get(ten())))
  data.clear()
  print(data.is_empty())
  print(show(data.first()))
  data.push(ten())
  print(data[zero()])
  print(data.is_empty())
  words := ["ada"]
  extra := ["grace", "lin"]
  words.push_all(extra)
  print(words[zero()])
  print(words[one()])
  print(words[one() + one()])
  words.clear()
  words.push("ada")
  print(words[zero()])
}
`

const arrayPopParitySource = `
fn zero() -> i64 { 0 }
fn four() -> i64 { 4 }
fn ten() -> i64 { 10 }
fn twenty() -> i64 { 20 }
fn thirty() -> i64 { 30 }
fn forty() -> i64 { 40 }
fn fifty() -> i64 { 50 }
fn show(value: ?i64) -> i64 {
  value match {
    case n: i64 => n,
    case nil => zero()
  }
}
fn showText(value: ?String) -> String {
  value match {
    case text: String => text,
    case nil => "none"
  }
}
fn main() {
  data := [ten()]
  data.push(twenty())
  data.push(thirty())
  data.push(forty())
  data.push(fifty())
  print(data[zero()])
  print(data[four()])
  print(show(data.last()))
  print(show(data.pop()))
  print(show(data.first()))
  print(show(data.last()))
  print(show(data.pop()))
  print(show(data.pop()))
  print(show(data.pop()))
  print(show(data.pop()))
  print(show(data.pop()))
  words := ["ada", "grace"]
  print(showText(words.first()))
  print(showText(words.pop()))
  print(showText(words.last()))
  print(showText(words.pop()))
  print(showText(words.pop()))
  words.push("ada")
  print(words[zero()])
}
`

const arrayAssignParitySource = `
fn ten() -> i64 { 10 }
fn twenty() -> i64 { 20 }
fn thirty() -> i64 { 30 }
fn forty() -> i64 { 40 }
fn nums() -> Array i64 { [ten(), twenty(), thirty(), forty()] }
fn short() -> Array i64 { [ten(), twenty()] }
fn main() {
  data := nums()
  [first, second, ...tail] := data else { return }
  print(first)
  print(second)
  print(tail[0])
  print(tail[1])
  [a, _, c, d] := data else { return }
  print(a + c)
  print(d)
  [first, second] = short() else { return }
  print(first)
  print(second)
  print(tail[0])
  if [x, y, z] := short() {
    print(x + y + z)
  } else {
    print("error")
  }
  if [head, ...rest] := short() {
    print(head)
    print(rest[0])
  } else {
    print("miss")
  }
}
`

const arrayRestParitySource = `
struct RaisedText { message: String }
impl Error for RaisedText {
  fn message(self: Self) -> String { self.message }
  fn cause(self: Self) -> ?Error { nil }
}
fn one() -> i64 { 1 }
fn two() -> i64 { 2 }
fn three() -> i64 { 3 }
fn four() -> i64 { 4 }
fn eight() -> i64 { 8 }
fn nums() -> Array i64 { [one(), two(), three(), four()] }
fn lone() -> Array i64 { [eight()] }
fn read(xs: Array i64) -> i64 {
  xs match {
    case [a, b, ...rest] => a + b + (rest[0] or { raise RaisedText { message: "missing rest[0]" } }) + (rest[1] or { raise RaisedText { message: "missing rest[1]" } }),
    case [a, ..._] => a,
    case [...] => 0
  }
}
fn whole(xs: Array i64) -> i64 {
  xs match {
    case [...rest] => (rest[0] or { raise RaisedText { message: "missing rest[0]" } }) + (rest[3] or { raise RaisedText { message: "missing rest[3]" } })
  }
}
fn main() {
  print(read(nums()))
  print(read(lone()))
  print(whole(nums()))
}
`

const methodTypeParitySource = `
struct Point { x: i64, y: i64 }
methods Point {
  fn pick<T>(self: Self, value: T) -> T { value }
  fn pair<T, U>(self: Self, left: T, right: U) -> U { right }
}
fn three() -> i64 { 3 }
fn origin() -> Point { Point { x: three(), y: three() } }
fn main() {
  print(origin().pick<i64>(three()))
  print(origin().pick<String>("ada"))
  print(origin().pair<i64, String>(three(), "ada"))
  print(origin().pair<String, i64>("ada", three()))
}
`

const methodPlaceholderParitySource = `
struct Person { name: String }
methods Person {
  fn greet(self: Self, title: String) -> String { title + " " + self.name }
}
fn call(f: String -> String) -> String { f("hi") }
fn main() {
  person := Person { name: "Ada" }
  print(call(person.greet(@)))
}
`

const nestedPlaceholderParitySource = `
fn add(x: i64, y: i64) -> i64 { x + y }
fn three() -> i64 { 3 }
fn ten() -> i64 { 10 }
fn call1(f: i64 -> i64) -> i64 { f(three()) }
fn call2(f: (i64, i64) -> i64) -> i64 { f(three(), ten()) }
## The smallest call enclosing @ is the lambda (spec 7.6.3); a nested call
## without placeholders stays an ordinary argument.
fn main() {
  print(call1(add(add(three(), ten()), @)))
  print(call2(add(@1 + @2, three())))
  print(call1(add(@ + ten(), three())))
}
`

const placeholderParitySource = `
fn add(x: i64, y: i64) -> i64 { x + y }
fn three() -> i64 { 3 }
fn ten() -> i64 { 10 }
fn call1(f: i64 -> i64) -> i64 { f(three()) }
fn call2(f: (i64, i64) -> i64) -> i64 { f(three(), ten()) }
fn main() {
  n := ten()
  later := add(@, n)
  n = three()
  print(call1(later))
  print(call2(add(@1, @2)))
  bump := @ + ten()
  print(call1(bump))
}
`

const genericStructParitySource = `
struct Box T { value: T }
fn three() -> i64 { 3 }
fn main() {
  n := Box i64 { value: three() }
  print(n.value)
  s := Box String { value: "ada" }
  print(s.value)
}
`

const structWhereParitySource = `
interface Greeter for Self {
  fn greet(self: Self) -> String
}
struct Person { name: String }
impl Greeter for Person {
  fn greet(self: Self) -> String { "hi " + self.name }
}
struct Box T where T: Greeter { value: T }
fn show(box: Box Person) -> String { box.value.greet() }
fn main() {
  person := Person { name: "Ada" }
  box := Box Person { value: person }
  print(box.value.greet())
  print(show(box))
}
`

const structMethodWhereParitySource = `
interface Greeter for Self {
  fn greet(self: Self) -> String
}
struct Person { name: String }
impl Greeter for Person {
  fn greet(self: Self) -> String { "hi " + self.name }
}
struct Box T { value: T }
methods Box T where T: Greeter {
  fn label(self: Self, value: T) -> String { value.greet() }
}
fn main() {
  person := Person { name: "Ada" }
  box := Box Person { value: person }
  print(box.label(person))
}
`

const blanketImplParitySource = `
interface Greeter for Self {
  fn greet(self: Self) -> String
}
struct Person { name: String }
impl Greeter for Person {
  fn greet(self: Self) -> String { "hi " + self.name }
}
struct Box T { value: T }
impl <T> Greeter for Box T where T: Greeter {
  fn greet(self: Self) -> String { self.value.greet() }
}
fn show(value: Greeter) -> String { value.greet() }
fn main() {
  person := Person { name: "Ada" }
  box := Box Person { value: person }
  print(box.greet())
  print(show(box))
}
`

const blanketGenericParitySource = `
interface Echo <T> for Self {
  fn echo(self: Self, value: T) -> T
}
struct Box T { value: T }
impl <T> Echo T for Box T {
  fn echo(self: Self, value: T) -> T { self.value }
}
fn show(box: Echo String, value: String) -> String { box.echo(value) }
fn one() -> i64 { 1 }
fn main() {
  text := Box String { value: "Ada" }
  print(text.echo("?"))
  print(show(text, "?"))
  num := Box i64 { value: one() }
  print(num.echo(one()))
}
`

const selfWhereParitySource = `
interface Display for Self {
  fn show(self: Self) -> String
}
struct Wrapper { value: String }
impl Display for Wrapper {
  fn show(self: Self) -> String { self.value }
}
methods Wrapper where Self: Display {
  fn describe(self: Self) -> String { self.show() }
}
fn main() {
  item := Wrapper { value: "Ada" }
  print(item.describe())
}
`

const blockGenericParitySource = `
interface Display for Self {
  fn show(self: Self) -> String
}
struct Person { name: String }
impl Display for Person {
  fn show(self: Self) -> String { self.name }
}
struct Wrapper { value: String }
methods <T> Wrapper where T: Display {
  fn label(self: Self, value: T) -> String { value.show() }
}
fn main() {
  item := Wrapper { value: "box" }
  print(item.label(Person { name: "Ada" }))
}
`

const implSelfWhereParitySource = `
interface Named for Self {
  fn title(self: Self) -> String
}
interface Display for Self {
  fn show(self: Self) -> String
}
struct Person { value: String }
impl Named for Person {
  fn title(self: Self) -> String { self.value }
}
impl Display for Person where Self: Named {
  fn show(self: Self) -> String { self.title() }
}
fn main() {
  person := Person { value: "Ada" }
  print(person.show())
}
`

const unionStaticParitySource = `
struct Red {}
struct Green {}
union Hue = Red | Green
methods Hue {
  fn red() -> Self { Red {} }
}
fn paint(color: Hue) -> String {
  color match {
    case Red => "red",
    case Green => "green"
  }
}
fn main() {
  print(paint(Hue.red()))
}
`
