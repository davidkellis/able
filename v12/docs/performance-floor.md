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

## Not a floor: nbody

nbody was listed here as limited by square roots and divisions, because plain
Java took 1.11 times as long as Go. That measurement had forbidden the JIT to
merge the step function into the loop that calls it, which it does in any normal
run. Measured normally:

| nbody, 8 million steps | cycles | to Go |
|---|---|---|
| Go | 1.97 | |
| plain Java, growable lists | 1.94 | 0.98 |
| Able, `xs.get(i)!` | 2.24 | 1.14 |
| Able, `xs.read_slot(i)` | 1.95 | 0.99 |

`get` returns nil for a wrong index, and `!` passes that on. Every call makes a
small object for "a value or nil". The JIT removes these objects, but they make
the step function look too large to be merged into its caller. This is Able's own
cost; `v12/design/inline-small-functions.md` has the remedy.

## Measuring again

Write the plain Java program with the same steps and the same kinds of data, keep
everything in local variables, and let the JIT work as it does for real programs.
Count cycles rather than time: they vary by less than 1% between runs, time by up
to 15%. Mark the phases of a program and compare them one by one. For a suspected
cause find a switch or a small change that removes only that, and see whether the
difference goes away.
