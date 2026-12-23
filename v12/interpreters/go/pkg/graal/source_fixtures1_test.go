package graal

const errorParitySource = `
struct RootError {
  message: String,
}

struct OuterError {
  message: String,
  cause: ?Error,
}

impl Error for RootError {
  fn message(self: Self) -> String { self.message }
  fn cause(self: Self) -> ?Error { nil }
}

impl Error for OuterError {
  fn message(self: Self) -> String { self.message }
  fn cause(self: Self) -> ?Error { self.cause }
}

fn value() -> Error {
  OuterError { message: "outer", cause: RootError { message: "root" } }
}

fn div() -> i64 {
  100 // 0
}

fn main() {
  parent := value()
  print(parent.message())
  inner := parent.cause()
  print(inner match {
    case err: Error => err.message(),
    case _ => "none"
  })
  root := RootError { message: "root" }
  print(root.cause() match {
    case err: Error => err.message(),
    case _ => "none"
  })
  divText := ""
  div() rescue {
    case e: DivisionByZeroError => { divText = e.message(); 0 },
    case _ => 0
  }
  print(divText)
}
`

const ifaceParitySource = `
interface Greeter for Self {
  fn greet(self: Self) -> String
}

interface Counter for Self {
  fn add(self: Self, n: i64) -> i64
}

interface Named for Self {
  fn name(self: Self) -> String
  fn same(self: Self) -> Self
}

struct Person { name: String }
struct Loud { label: String }
struct Count { value: i64 }

impl Greeter for Person {
  fn greet(self: Self) -> String { "hi " + self.name }
}

impl Greeter for Loud {
  fn greet(self: Self) -> String { "HEY " + self.label }
}

impl Counter for Count {
  fn add(self: Self, n: i64) -> i64 { self.value + n }
}

impl Named for Person {
  fn name(self: Self) -> String { self.name }
  fn same(self: Self) -> Self { self }
}

methods Person {
  fn echo<T>(self: Self, value: T) -> String where T: Greeter { value.greet() }
  fn yell<T: Greeter>(self: Self, value: T) -> String { value.greet() }
}

fn identity(value: Greeter) -> Greeter { value }

fn greet_twice(value: Greeter) -> String {
  first := value.greet()
  second := identity(value).greet()
  first + " / " + second
}

fn bump(c: Counter) -> i64 { c.add(one()) }

fn again(value: Named) -> String { value.same().name() }

fn id<T>(value: T) -> T { value }

fn shout<T: Greeter>(value: T) -> String { value.greet() }

fn greet_where<T>(value: T) -> String where T: Greeter { value.greet() }

fn one() -> i64 { 1 }

fn main() {
  print(greet_twice(Person { name: "Ada" }))
  print(greet_twice(Loud { label: "ABLE" }))
  print(bump(Count { value: one() }))
  print(id(one()))
  print(id("plain"))
  print(shout(Person { name: "Ada" }))
  print(greet_where(Person { name: "Ada" }))
  print(greet_where(Loud { label: "ABLE" }))
  print((Person { name: "Ada" }).echo<Loud>(Loud { label: "ABLE" }))
  print((Person { name: "Ada" }).yell<Loud>(Loud { label: "ABLE" }))
  print(again(Person { name: "Ada" }))
}
`

const genericIfaceParitySource = `
interface Echo <T> for Self {
  fn echo(self: Self, value: T) -> T
}

struct Cell { label: String, n: i64 }

impl Echo String for Cell {
  fn echo(self: Self, value: String) -> String { self.label + value }
}

impl Echo i64 for Cell {
  fn echo(self: Self, value: i64) -> i64 { self.n + value }
}

fn show(fmt: Echo String, value: String) -> String {
  fmt.echo(value)
}

fn as_num(cell: Cell) -> Echo i64 {
  cell
}

fn label<T: Echo String>(value: T) -> String {
  value.echo("!")
}

fn one() -> i64 { 1 }

fn main() {
  cell := Cell { label: "Ada", n: one() }
  text: Echo String = cell
  print(text.echo("?"))
  print(show(cell, "?"))
  print(as_num(cell).echo(one()))
  print(cell.echo("!"))
  print(label(cell))
}
`

const ifaceWhereParitySource = `
interface Greeter for Self {
  fn greet(self: Self) -> String
}
interface Echo <T> for Self where T: Greeter {
  fn echo(self: Self, value: T) -> String
}
struct Person { name: String }
impl Greeter for Person {
  fn greet(self: Self) -> String { "hi " + self.name }
}
impl Echo Person for Person {
  fn echo(self: Self, value: Person) -> String { value.greet() }
}
fn show(fmt: Echo Person, value: Person) -> String { fmt.echo(value) }
fn main() {
  person := Person { name: "Ada" }
  other := Person { name: "Bea" }
  print(person.echo(other))
  print(show(person, person))
}
`

const genericIfaceBaseParitySource = `
interface Echo <T> for Self {
  fn echo(self: Self, value: T) -> T
}
interface Named for Self : Echo String {
  fn title(self: Self) -> String
}
interface Boxed <T> for Self : Echo T {
  fn value(self: Self) -> T
}
struct Person { name: String }
impl Named for Person {
  fn echo(self: Self, value: String) -> String { self.name + value }
  fn title(self: Self) -> String { self.name }
}
struct Num { n: i64 }
impl Boxed i64 for Num {
  fn echo(self: Self, value: i64) -> i64 { self.n + value }
  fn value(self: Self) -> i64 { self.n }
}
fn show(fmt: Echo String, value: String) -> String { fmt.echo(value) }
fn add(fmt: Echo i64, value: i64) -> i64 { fmt.echo(value) }
fn one() -> i64 { 1 }
fn main() {
  person := Person { name: "Ada" }
  print(person.echo("?"))
  print(person.title())
  named: Named = person
  print(named.echo("?"))
  print(show(person, "?"))
  print(show(named, "?"))
  num := Num { n: one() }
  print(num.echo(one()))
  print(num.value())
  boxed: Boxed i64 = num
  print(boxed.echo(one()))
  print(add(num, one()))
  print(add(boxed, one()))
}
`

const genericMethodParitySource = `
interface Greeter for Self {
  fn greet(self: Self) -> String
}

interface Echo for Self {
  fn pass<T>(self: Self, value: T) -> T
  fn shout<T: Greeter>(self: Self, value: T) -> String
  fn cheer<T>(self: Self, value: T) -> String where T: Greeter
}

struct Box { label: String }
struct Person { name: String }

impl Greeter for Person {
  fn greet(self: Self) -> String { "hi " + self.name }
}

impl Echo for Box {
  fn pass<T>(self: Self, value: T) -> T { value }
  fn shout<T: Greeter>(self: Self, value: T) -> String { self.label + " " + value.greet() }
  fn cheer<T>(self: Self, value: T) -> String where T: Greeter { value.greet() }
}

impl Echo for Person {
  fn pass<T>(self: Self, value: T) -> T { value }
  fn shout<T: Greeter>(self: Self, value: T) -> String { value.greet() }
  fn cheer<T>(self: Self, value: T) -> String where T: Greeter { value.greet() }
}

fn through(value: Echo) -> String { value.pass("ok") }

fn one() -> i64 { 1 }

fn main() {
  box := Box { label: "box" }
  person := Person { name: "Ada" }
  print(box.pass("ok"))
  print(box.pass(one()))
  print(through(box))
  echo: Echo = person
  print(echo.pass<i64>(one()))
  print(box.shout(person))
  print(echo.shout(person))
  print(box.cheer(person))
  print(echo.cheer(person))
}
`

const awaitParitySource = `
import able.kernel.{Channel, Mutex}
import able.concurrency.{Await}

fn answer() -> i64 { 21 }

fn twice(n: i64) -> i64 { n + n }

fn seven() -> i64 { 7 }

fn sum(a: i64, b: i64) -> i64 { a + b }

fn join_both() -> i64 {
  left := spawn answer()
  right := spawn twice(answer())
  sum(await [left], await [right])
}

fn pick_ready() -> i64 {
  left := spawn answer()
  right := spawn twice(answer())
  left.value()
  right.value()
  first := await [left, right]
  second := await [left, right]
  print(first)
  print(second)
  0
}

fn use_default() -> i64 {
  await [Await.default(fn() -> i64 { seven() })]
}

fn prefer_ready() -> i64 {
  done := spawn answer()
  done.value()
  await [done, Await.default(fn() -> i64 { seven() })]
}

fn nine() -> i64 { 9 }

fn recv_ready() -> i64 {
  ch := Channel.new(1)
  ch.send("go")
  await [ch.await_receive(fn(value: ?String) -> i64 { seven() })]
}

fn recv_default() -> i64 {
  ch := Channel.new(1)
  got := await [
    ch.await_receive(fn(value: ?String) -> i64 { seven() }),
    Await.default(fn() -> i64 { nine() })
  ]
  ch.send("go")
  got
}

fn send_ready() -> i64 {
  ch := Channel.new(1)
  await [ch.await_send("go", fn() -> i64 { seven() })]
}

fn lock_ready() -> i64 {
  m := Mutex.new()
  await [m.await_lock(fn() -> i64 { nine() })]
}

fn lock_default() -> i64 {
  m := Mutex.new()
  m.lock()
  await [
    m.await_lock(fn() -> i64 { seven() }),
    Await.default(fn() -> i64 { nine() })
  ]
}

fn zero() -> i64 { 0 }

fn minute() -> i64 { 60000 }

fn sleep_now() -> i64 {
  await [Await.sleep_ms(zero(), fn() -> i64 { seven() })]
}

fn sleep_later() -> i64 {
  await [
    Await.sleep_ms(minute(), fn() -> i64 { seven() }),
    Await.default(fn() -> i64 { nine() })
  ]
}

fn sleep_zero() -> i64 {
  await [
    Await.sleep(zero(), fn() -> i64 { seven() }),
    Await.default(fn() -> i64 { nine() })
  ]
}

fn main() {
  task := spawn join_both()
  print(task.value())
  extra := spawn pick_ready()
  extra.value()
  fallback := spawn use_default()
  print(fallback.value())
  chosen := spawn prefer_ready()
  print(chosen.value())
  got := spawn recv_ready()
  print(got.value())
  missed := spawn recv_default()
  print(missed.value())
  sent := spawn send_ready()
  print(sent.value())
  held := spawn lock_ready()
  print(held.value())
  busy := spawn lock_default()
  print(busy.value())
  rested := spawn sleep_now()
  print(rested.value())
  skipped := spawn sleep_later()
  print(skipped.value())
  zero := spawn sleep_zero()
  print(zero.value())
}
`

const ifaceBaseParitySource = `
interface Named for Self {
  fn title(self: Self) -> String
}
interface Greeter for Self : Named {
  fn greet(self: Self) -> String
}
struct Person { name: String }
impl Greeter for Person {
  fn title(self: Self) -> String { self.name }
  fn greet(self: Self) -> String { "hello " + self.name }
}
fn speak(g: Greeter) -> String { g.greet() }
fn label(n: Named) -> String { n.title() }
fn main() {
  person := Person { name: "Ada" }
  print(speak(person))
  print(label(person))
  greeter: Greeter = person
  print(label(greeter))
}
`

const ifaceGenericBaseParitySource = `
interface Echo for Self {
  fn pass<T>(self: Self, value: T) -> T
}
interface Named for Self : Echo {
  fn title(self: Self) -> String
}
struct Person { name: String }
impl Named for Person {
  fn pass<T>(self: Self, value: T) -> T { value }
  fn title(self: Self) -> String { self.name }
}
fn through(value: Echo) -> String { value.pass("ok") }
fn one() -> i64 { 1 }
fn main() {
  person := Person { name: "Ada" }
  print(person.pass("ok"))
  print(person.pass(one()))
  print(person.title())
  named: Named = person
  print(named.pass("ok"))
  print(through(person))
  print(through(named))
}
`

const spawnBlockParitySource = `
fn twentyone() -> i64 { 21 }
fn join_block() -> i64 {
  n := twentyone()
  direct := spawn {
    extra := twentyone()
    extra + n
  }
  summed := spawn { n + n }
  (direct.value() or {0_i64}) + (summed.value() or {0_i64})
}
fn add_n(n: i64) -> i64 {
  task := spawn { n + twentyone() }
  task.value() or {0_i64}
}
fn main() {
  task := spawn join_block()
  print(task.value())
  print(add_n(twentyone()))
}
`

const braceParitySource = `
fn three() -> i64 { 3 }
fn ten() -> i64 { 10 }
fn call0(f: () -> i64) -> i64 { f() }
fn call1(f: i64 -> i64) -> i64 { f(three()) }
fn call2(f: (i64, i64) -> i64) -> i64 { f(three(), ten()) }
fn make(n: i64) -> (i64 -> i64) { { x => x + n } }
fn main() {
  n := ten()
  bump: i64 -> i64 := { x => x + n }
  n = three()
  print(call1(bump))
  print(call1({ x => x + ten() }))
  print(call2({ x, y => x + y }))
  print(call0({ => ten() }))
  print(call1(make(ten())))
}
`

const defaultMethodParitySource = `
struct Person { title: String }
struct Loud { title: String }
interface Speaker for Self {
  fn label(self: Self) -> String
  fn greet(self: Self) -> String { "hello " + self.label() }
}
impl Speaker for Person {
  fn label(self: Self) -> String { self.title }
}
impl Speaker for Loud {
  fn label(self: Self) -> String { self.title }
  fn greet(self: Self) -> String { "HI " + self.label() }
}
fn speak(person: Speaker) -> String { person.greet() }
fn main() {
  ada := Person { title: "Ada" }
  print(ada.greet())
  print(speak(ada))
  print(Loud { title: "Ada" }.greet())
}
`

const singletonParitySource = `
struct Red {}
struct Green {}
struct Blue {}
union Color = Red | Green | Blue
struct Ready {}
struct Waiting {}
union State = Ready | Waiting
fn color_name(color: Color) -> String {
  color match {
    case Red => "red",
    case Green => "green",
    case Blue => "blue"
  }
}
fn state_label(state: State) -> String {
  state match {
    case Ready => "ready",
    case Waiting => "waiting"
  }
}
fn main() {
  favorite: Color = Green
  print(color_name(favorite))
  print(color_name(Red))
  current := Ready
  print(state_label(current))
  print(state_label(Waiting))
  status: State := Ready
  label := status match {
    case Ready => "status ready",
    case Waiting => "status waiting"
  }
  print(label)
}
`

const nestedAssignParitySource = `
struct RaisedText { message: String }
impl Error for RaisedText {
  fn message(self: Self) -> String { self.message }
  fn cause(self: Self) -> ?Error { nil }
}
struct Address { street: String, zip: i64 }
struct Person { name: String, age: i64, address: Address }
struct Point { x: i64, y: i64 }
fn one() -> i64 { 1 }
fn two() -> i64 { 2 }
fn three() -> i64 { 3 }
fn four() -> i64 { 4 }
fn five() -> i64 { 5 }
fn six() -> i64 { 6 }
fn main() {
  person := Person {
    name: "Ada",
    age: three(),
    address: Address { street: "Main", zip: four() }
  }
  Person { name::who, address::addr: Address { street, zip::code: i64 } } := person
  print(who)
  print(street)
  print(code)
  print(addr.street)
  Person { name::who } = Person {
    name: "Grace",
    age: five(),
    address: Address { street: "Oak", zip: one() }
  }
  print(who)
  print(street)
  points := [
    Point { x: one(), y: two() },
    Point { x: three(), y: four() },
    Point { x: five(), y: six() }
  ]
  [
    Point { x::x1, y::y1 },
    Point { x::x2, y::y2 },
    ...rest
  ] := points else { return }
  print(x1)
  print(y1)
  print(x2)
  print(y2)
  print((rest[0] or { raise RaisedText { message: "missing rest[0]" } }).x)
  print((rest[0] or { raise RaisedText { message: "missing rest[0]" } }).y)
}
`

const structAssignParitySource = `
struct Point { x: i64, y: i64 }
struct Pair { i64, i64 }
struct Person { name: String }
fn three() -> i64 { 3 }
fn four() -> i64 { 4 }
fn ten() -> i64 { 10 }
fn main() {
  p := Point { x: three(), y: four() }
  Point { x::left, y::right } := p
  print(left)
  print(right)
  Point { x: i64 } := p
  print(x)
  pair := Pair { ten(), three() }
  { pairA, pairB } := pair
  print(pairA)
  print(pairB)
  Pair { first, _ } := pair
  print(first)
  who := Person { name: "Ada" }
  Person { name } := who
  print(name)
  Point { x::left, y::right } = Point { x: ten(), y: ten() }
  print(left)
  print(right)
  print(x)
  if Point { x::a, y::b } := p {
    print(a + b)
  } else {
    print("error")
  }
}
`

const arrayNewParitySource = `
fn zero() -> i64 { 0 }
fn one() -> i64 { 1 }
fn ten() -> i64 { 10 }
fn twenty() -> i64 { 20 }
fn main() {
  values: Array i64 = Array.with_capacity(8)
  values.push(ten())
  values.push(twenty())
  print(values[zero()])
  print(values[one()])
  fresh: Array i64 = Array.new()
  fresh.push(ten())
  print(fresh[zero()])
  words: Array String = Array.with_capacity(8)
  words.push("ada")
  print(words[zero()])
}
`

const matchStmtParitySource = `
fn one() -> i64 { 1 }
fn two() -> i64 { 2 }
fn main() {
  two() match {
    case n: i64 => {
      print(n)
      print(n + one())
    }
  }
  true match {
    case false => print("no"),
    case _ => print("yes")
  }
}
`

const safePrimParitySource = `
fn two() -> i64 { 2 }
fn three() -> i64 { 3 }
fn present() -> ?i64 { two() }
fn show(value: ?i64) -> i64 {
  value match {
    case n: i64 => n,
    case nil => 0
  }
}
fn main() {
  print(show(present()?.wrapping_add(three())))
  n := two()
  print(n?.wrapping_add(three()))
}
`

const safeCallParitySource = `
struct Person { name: String }
methods Person {
  fn greet(self: Self, title: String) -> String { title + " " + self.name }
}
fn present() -> ?Person { Person { name: "ada" } }
fn title() -> String { "hi" }
fn label(value: ?String) -> String {
  value match {
    case text: String => text,
    case nil => "none"
  }
}
fn main() {
  print(label(present()?.greet(title())))
}
`

const safeFieldParitySource = `
struct Person { name: String }
fn present() -> ?Person { Person { name: "ada" } }
fn absent() -> ?Person { nil }
fn label(value: ?String) -> String {
  value match {
    case text: String => text,
    case nil => "none"
  }
}
fn main() {
  print(label(present()?.name))
}
`

const castParitySource = `
fn ten() -> i64 { 10 }
fn main() {
  print(ten() as i64)
  print("ada" as String)
  print(true as bool)
}
`

const stringLenParitySource = `
fn main() {
  print("ada".len_bytes)
  print("".len_bytes)
  print("hello".len_bytes)
  print("café".len_bytes)
}
`

const stringOrderParitySource = `
fn main() {
  print("ada" < "grace")
  print("grace" < "ada")
  print("ada" <= "ada")
  print("lin" > "grace")
  print("lin" >= "lin")
  print("ada" > "grace")
  print("" < "ada")
  print("ada" <= "")
}
`

const compoundParitySource = `
struct Box { n: i64 }
fn zero() -> i64 { 0 }
fn one() -> i64 { 1 }
fn two() -> i64 { 2 }
fn three() -> i64 { 3 }
fn seven() -> i64 { 7 }
fn main() {
  n := two()
  n += three()
  n *= two()
  n -= one()
  n %= three()
  print(n)
  bits := three()
  bits .&= two()
  bits .<<= one()
  print(bits)
  word := "ada"
  word += "lin"
  print(word)
  data := [two()]
  data[zero()] += three()
  print(data[zero()])
  box := Box { n: two() }
  box.n += three()
  print(box.n)
  m := 0 - seven()
  m %= three()
  print(m)
}
`
