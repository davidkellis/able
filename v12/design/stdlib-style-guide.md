# Able v12 Standard Library Style Guide

Status: Approved (2026-11-10). It governs every new module and the cleanup
of existing ones. Where it contradicts the
historical `stdlib-v12.md`, this guide wins.

Goal: a user who has learned one collection, one fallible operation and one
resource can predict the rest. One name per idea, one error convention, one
way to release resources, and no aliases.

## 1. One error convention

The kind of outcome decides the type:

| Outcome | Type | Examples |
|---|---|---|
| Absence is a normal answer | `?T` | `get`, `first`, `pop`, `find`, map lookup |
| Failure has a reason the caller may handle | `!T` | parse, decode, IO, validation, network |
| A bug in the caller (broken invariant) | `raise` | `Rational.new(1, 0)`, misuse of a closed handle |

- Spell results `!T`, never `Result T` or `T | Error` unions.
- One function per operation. The `try_x` / `x` pairs go away: `x` returns
  `!T`, and the caller picks the behaviour with the operators added this
  session:

  ```able
  text := fs.read_text(path)!        ## propagate to my caller
  text := fs.read_text(path)!!       ## raise if it failed (scripts, tests)
  text := fs.read_text(path) or { "" }   ## handle locally
  ```

- Each module family has one error struct implementing `Error`, with a
  `kind` union of singletons when callers need to branch:
  `IOError { kind: IOErrorKind, message, path }`, `ParseError { input,
  position, message }`, `JsonError`, `HttpError`. Errors carry enough to
  print a useful message without the call site adding context.

## 2. Names

**Counts and emptiness.** `len() -> i64` on every collection, `is_empty() ->
bool` on every collection. No `size`/`count`/`length` synonyms (`Map` and
`Set` interfaces change from `size` to `len`). `count(pred)` counts
matching elements. Kernel `Array.size() -> i64` stays because the spec lists it.

**Integers.** Sizes, counts, capacities, indexes and offsets are `i64` (i64-sizes.md).
Years, ports, radixes, bit counts and code points stay `i32`. `u64` only for
hashes, bit patterns and unsigned protocol fields.

**Constructors.** Every collection has `new()` and implements `Default`;
`with_capacity(n)` where storage is preallocated; `from(items: Iterable T)`
builds from anything iterable. Persistent collections use the same `new()`
(not `empty()`).

```able
names := Array.from(rows.lazy().map { r => r.name })
seen: HashSet String := HashSet.new()
index := TreeMap.from(pairs)
```

**Parsing and conversion.**
- Text to value: `Type.parse(text) -> !Type` (`i32.parse("42")`,
  `Url.parse(s)`, `Uuid.parse(s)`, `json.parse(s)`).
- Value to value: `to_x()` makes a new value (`to_string`, `to_array`,
  `to_set`, `to_i64 -> !i64` when it can fail); `as_x()` is a cheap view of
  the same data (`as_bytes`). No `into_`, no camelCase, no aliases
  (`subString`, `normalize`/`clean`, `head`/`first` each keep one name).

**Predicates.** `is_x` / `has_x` return `bool`; membership is always
`contains`. (`ProcessStatus.success()` becomes `is_success()`.)

**Types in signatures.** An exported function or method writes the types of its
parameters and its result, although the language infers them (spec 7.1.1): they
are its documentation, and a changed body cannot change them by accident. An error
in a call is then reported against the signature and not inside the body. `self`
needs no type. A method of an `impl` may leave out the types that its interface
says; write those that help the reader. Private helpers and lambdas as you like.

## 3. Collections

**Shared verbs** for mutable and persistent types. The mutable type changes
itself; the persistent type returns the new collection:

| Operation | Mutable | Persistent |
|---|---|---|
| append | `xs.push(x) -> void` | `xs.push(x) -> Vector T` |
| remove last | `xs.pop() -> ?T` | `xs.pop() -> ?Popped T (Vector T)` (`value`, `rest`) |
| map entry | `m.set(k, v) -> void` | `m.set(k, v) -> PersistentMap K V` |
| map remove | `m.remove(k) -> ?V` | `m.remove(k) -> PersistentMap K V` |
| set add | `s.add(x) -> bool` (true if new) | `s.add(x) -> PersistentSet T` |
| ends | `first() / last() -> ?T` | same |
| deque ends | `push_front/push_back/pop_front/pop_back` | same |

**In place and as a copy.** On a mutable collection the plain verb changes the
collection and returns nothing; its participle gives a new one and leaves the
old alone: `sort`/`sorted`, `sort_by`/`sorted_by`, `reverse`/`reversed`,
`shuffle`/`shuffled`. An operation that has one of the two has the other as
well. Where a usual pair of other names exists, it is used: `retain`/`filter`,
`push_all`/`concat`, `truncate`/`take`, on sets `add_all`/`union` and
`remove_all`/`difference`, on maps `set_all` and `merge`. The participles and
`filter` stand on `Iterable` and `Enumerable`, so every sequence has them.
Editing at one position (`insert`, `remove_at`, `swap`) has no copying form:
take `clone_shallow()` first, or a `Vector`. Values that never change
(`String`, `List`, `Vector`) have only the one form, under the plain verb
(`text.reverse()`), as the table above says.

`peek` exists only on queues, stacks and heaps. Sets use `add` (not
`insert`); sets offer `union/intersection/difference/symmetric_difference`
and `is_subset/is_superset` in both flavours.

**Iteration.** `each(f)` and `iterator()` come from `Iterable`; no
`for_each`. Maps iterate entries:

```able
for entry in counts { print(`${entry.key}: ${entry.value}`) }
counts.each { e => total = total + e.value }
words := counts.keys()      ## Iterator K
```

**Eager vs lazy** (as in `collections-eager-lazy-split.md`): methods on a
collection are eager and type-preserving (`HashSet.map -> HashSet`);
`lazy()` / `iterator()` switch to lazy adapters on `Iterator`. Both sides
get the same complete set: `map filter filter_map flat_map take drop
take_while drop_while zip enumerate chunks windows`, and the terminal
operations `fold(init, f)`, `reduce(f) -> ?T`, `find`, `any`, `all`,
`count`, `sum`, `product`, `min`, `max`, `min_by`, `max_by`, `group_by`, `partition`,
`join(sep)`, `collect` / `to_array` / `to_set`.

**Where the operations live** (implemented 2026-11-11, all in
`able.core.iteration`):

- `Iterable` — `each`, `iterator`, `lazy()` and every operation that
  consumes the elements: `fold`, `reduce(f) -> ?T`, `find`, `any`, `all`,
  `count(pred)`, `min`/`max`, `min_by`/`max_by`, `group_by -> HashMap K
  (Array T)`, `partition -> Partition T` (`matching`, `rest`), `join(sep)`,
  `to_array`, `collect`. They are the same on collections, maps, ranges and
  iterators (`impl Iterable T for Iterator T`).
- `Iterator` — the lazy adapters: `map filter filter_map flat_map take drop
  take_while drop_while zip enumerate chunks windows`.
- `Enumerable` — the eager adapters. `map filter filter_map flat_map take
  drop take_while drop_while` keep the collection type (`set.map(f)` is a
  set). `enumerate`, `zip`, `chunks`, `windows` return arrays, since their
  elements (`Indexed T`, `Pair A B`, `Array T`) need not fit the collection's
  element bounds.
- Each collection implements `Iterable T` directly and `Enumerable` (empty
  impl) for the eager adapters.

Refinements of the draft: there is no `to_set` (it would make the core
depend on collections); use `seen: HashSet T := xs.collect()`. There is no
`none(pred)`; use `!xs.any(pred)`. `sum` and `product` require
`T: Numeric` (spec 14.1.4, added 2026-11-12); `abs`, `sign`, `min`, `max`
and `clamp` on numbers come from the stdlib `Number` interface.

**Copies** (decided 2026-12-30, spec 14.1.7). `clone()` gives an independent
copy: it asks `T: Clone` of the items and clones them, keys included, and keeps
order, limits and comparators. A type that cannot be copied (file, connection,
lock, channel, task, running iterator, anything that holds a function) has no
`Clone`; never return `self` for it. Every mutable collection also has
`clone_shallow()`, a new collection with the same items. A persistent collection
has only `clone()`, which is the collection itself when
`__able_clone_is_same<T>()` says that its items can never change. Library code
that needs a working copy of its own structure calls `clone_shallow()`: it is
faster and asks nothing of `T`. Plain data types `derive Clone`.

**Documentation.** Every public function has a `##` comment; collection
operations state their complexity (`## O(log n)`).

## 4. Resources

Anything that must be released implements one interface:

```able
interface Close for Self {
  fn close(self: Self) -> !void
  fn discard(self: Self) -> void { self.close() or {} }
}
```

Closing twice does no harm. `discard` takes the place of `close` after a failure;
a type defines it only if a half finished result would pass for a whole one (an
archive, compressed data). Every resource can be used in a scoped form that ends
it on every exit (normal, `!` propagation, raise):

```able
fs.with_file(path, fs.append_only()) { file => file.write_line("tea") }!
temp.with_dir { dir => build_into(dir) }!
io.with_open(TcpStream.connect(address)!) { stream => talk(stream) }!
```

`with_open<R: Close, T>(resource: R, body: R -> !T) -> !T` is the generic form;
modules add helpers named `with_` and the resource for the common cases, built on
it. (It is not called `using`, which in the language chooses an implementation.) Iterators that own handles
(`fs.lines`) close on exhaustion, on error and on `close()`.

**Paths.** Every path parameter accepts `Path | String`; every path result is
`Path`.

**Options.** No boolean flag parameters (`write_text(path, text, true)`).
Optional behaviour goes in an options struct with `Default`, or a builder:

```able
fs.write_text(path, text, WriteOptions { ...WriteOptions.default(), create_dirs: true })!
status := Command.new("git", ["status"]).in_dir(repo).text()!
```

## 5. Concurrency-facing APIs

Blocking operations (IO, network, channels) are ordinary calls that suspend
the current task; there are no separate `async_` variants. Long operations
accept a `Deadline`/timeout where it makes sense and return `!T` with a
timeout error kind. (Structured concurrency is a separate design note.)

## 6. Cleanup of the existing stdlib

Applied module by module in the agreed order (collections, formatting, time,
CLI, files/processes, data formats, networking, …), each in one pass with all
callers updated (v12 is pre-release, so no deprecation aliases):

1. Collections: `size`→`len` in `Map`/`Set`; `empty`→`new`; `for_each`
   removed; `TreeSet.insert`→`add`; `List.head`/`Deque.front/back` removed in
   favour of `first/last`; `Default` and `from` everywhere; complete
   eager/lazy operation set; persistent `pop`/`dequeue` return a struct
   holding the element and the rest.
2. Errors: `try_*` twins collapse into `!T` functions (io, os, process, term,
   temp; `fs` already has one name, which becomes `!T`); `Regex.compile`,
   `json.parse`, `String.substring` and the numeric conversions spell `!T`.
3. Text/numbers: `Type.parse` for every parseable type; remove
   `subString`; `to_*` conversions return `!T` only when they can fail.
4. Resources: `Close` interface, `io.with_open`, `fs.with_file`, `temp.with_file` /
   `with_dir`; options structs for flag parameters.

## Decisions (approved 2026-11-10)

1. Persistent collections use `new()`, like every other collection.
2. Parsing is `Type.parse(text) -> !Type` on the target type.
3. Maps iterate entries with `.key` and `.value`.
4. Counts, indexes and capacities are `i64` (`i32` until 2026-12-23).
