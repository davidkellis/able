# Where Able is slower than Go, and why

The goal is that a warmed-up Able program needs at most 1.02 times the time of
the same program in Go. On some programs the Java virtual machine itself does not
allow that: the same algorithm in plain Java is slower than Go as well. That is
the *floor*. 1.02 is the worst acceptable result and not the aim: Able should be as
fast as it can be. Where a floor is proven, Able must be as fast as plain Java
written in the same way; everywhere else the 1.02 holds.

A floor is accepted only with a measured reason, written here. A slower plain Java
program alone is not enough: it may be a poor translation, or measured in a way
that no real program runs (both happened, see below).

All numbers: AMD Ryzen 9 5900HS, GraalVM CE 25, processor cycles counted by the
hardware for one task, median of warmed-up runs, 2026-12-30.

## The floor: loops that the JIT cannot count

| quicksort of 15 million numbers | Go | plain Java | Able |
|---|---|---|---|
| reading the numbers (parse) | 0.60 | 0.51 | 0.60 |
| sorting | 3.11 | 3.42 (1.10x) | 3.44 (1.10x) |

(billions of cycles)

Only the sorting has this floor, and there Able has reached it. Reading the numbers
has none: plain Java is faster than Go, and Able still has to catch up with it.

The inner loops of quicksort are `while a[i] < pivot { i += 1 }`: a few
instructions, run billions of times. Nobody knows beforehand when they end. For
such a loop Java's compiler adds one more instruction to each round, a *safepoint
poll*: it asks whether the garbage collector wants all threads to stop. Without it
a long loop could keep the whole program waiting. Go does this differently: it
interrupts a thread with a signal from the operating system, which costs a loop
nothing.

The proof is an experiment. Graal has a switch that leaves the polls out
(`-Djdk.graal.GenLoopSafepoints=false`):

| sorting in plain Java | cycles | instructions |
|---|---|---|
| Go, for comparison | 3.13 | 4.12 |
| normal | 3.41 | 5.39 |
| without polls | 3.22 | 4.71 |

Two thirds of the difference are the polls. The rest is what remains of 0.6
billion further instructions, whose cause is not known. The switch is no way out:
with it, one long loop stops everything that waits for the garbage collector.

Loops with a known number of rounds (`for i in 0..n`) have no poll in each round
and no such floor.

Measured again as whole programs on 2026-12-31, in billions of cycles: Go 3.52, plain
Java 4.01, plain Java with the overflow tests that Able's arithmetic has 4.07,
Able 4.13. Writing the inner loops two, three, four or eight times in a row, so that a poll
comes once for several rounds, removes the instructions but saves no cycles.

## The floor: two variables that change places in an unrolled loop

| distance_field, 500 million rounds | cycles |
|---|---|
| Go, `math.Sqrt(dx*dx + dy*dy)` | 4.51 |
| plain Java, the same square root | 4.50 |
| Able, `math.hypot` | 5.46 |
| plain Java with Able's `hypot` | 5.46 |
| Able, `-Djdk.graal.PartialUnroll=false` | 4.55 |
| Go with Able's `hypot` | 7.94 |

(billions of cycles)

Able's `hypot` first tests that the squares neither overflow nor vanish. The tests cost
almost nothing. But Graal writes the loop body twice in a row, and in this loop its register
allocation leaves two of the variables in each other's register at the end. To exchange
them it stores one on the stack and loads it again, and the next round has to wait for
that. Which loops this happens to is an accident: a small change of the plain Java
program (a checked `i + 1`) makes Graal write the body four times, and the loss is gone. That is
also why a process first runs at 4.8: the loop is compiled twice, first while it runs, then
as a whole method, and only the second version has the exchange.

No shape of code avoids it in general. The switch does, but it costs monte_carlo_pi 2%, so
it stays off. The benchmark is also not quite fair: its Go program leaves out the
tests. With them Go needs 1.45 times as long as Able.

## Not a floor: nbody

nbody was listed here as limited by square roots and divisions, because plain
Java took 1.11 times as long as Go. That measurement had forbidden the JIT to
merge the step function into the loop that calls it, which it does in any normal
run. Later Able took 1.14 times as long, because the result objects of
`xs.get(i)!` made the step function look too large to be merged. Since small functions are
expanded at compile time (`v12/design/inline-small-functions.md`) that is gone too:
Go 6.16, Able 5.97 billion cycles for 25 million steps.

## Measuring again

Write the plain Java program with the same steps and the same kinds of data, keep
everything in local variables, and let the JIT work as it does for real programs.
Count cycles rather than time: they vary by less than 1% between runs, time by up
to 15%. Mark the phases of a program and compare them one by one. For a suspected
cause find a switch or a small change that removes only that, and see whether the
difference goes away.
