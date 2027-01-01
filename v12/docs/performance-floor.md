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
| reading the numbers (parse), 2027-01-01 | 0.60 | 0.53 | 0.56 |
| sorting | 3.11 | 3.42 (1.10x) | 3.44 (1.10x) |

(billions of cycles)

Only the sorting has this floor, and there Able has reached it. Reading the numbers
has none: plain Java and Able are faster than Go. What Able needs more than plain Java was
measured in plain Java, one difference at a time:

| reading the numbers in plain Java | cycles |
|---|---|
| `int` counter, no overflow tests | 0.53 |
| with overflow tests | 0.53 |
| and with a 64-bit counter and length, as Able's arrays have | 0.56 |
| Able | 0.56 |

So the 64-bit length is the whole difference. An overflow test on 32 bits (`Math.addExact(int, int)`) in
place of the range comparison of 64-bit values, which plain Java prefers, costs Able 5% here.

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

## Not a floor, solved: distance_field and the overflow check of its counter

| distance_field, 500 million rounds | billions of cycles |
|---|---|
| Go | 4.51 |
| plain Java, twelve ways to write the loop | 4.50 |
| Able until 2026-12-31 | 5.38 (1.19x) |
| Able now | 4.50 (1.00x) |

The loop counts an `i32` up to a limit, and Able tested each `i + 1` for overflow. The proof
that `i < n` makes the test superfluous covered `i64` only. The test itself is cheap, but it
changed the loop so that Graal, which writes the body twice in a row, left two variables in each
other's register. To exchange them it stores one and loads it again, and the next round
waits for that. Of five differences between Able's bytecode and plain Java, tried one at a time
(poll, line numbers, constant, square root, increment), only the increment mattered. The proof
now covers every counter whose type holds all values of the limit's type.

Jars keep the test in loops that count to a constant of at most 600. Graal writes such loops out
completely, so the test costs nothing. Leaving it out there changed what Graal unrolls,
and sudoku took 14% more cycles.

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
