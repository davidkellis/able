#!/usr/bin/env python3
"""Able on .NET against Able on the JVM and hand-written C# (../ceiling), measured alike.

bench.py --net DIR --jars DIR --driver DRIVER.dll --ceiling CEILING.dll --inputs DIR --cycw CYCW
         --mark DIR [--lock FILE] [--procs N] [--runs R] [--whole] [--env K=V,...] NAME...

Each round runs every side once in a process of its own, one after the other. Without
--whole a process repeats the task and the last runs count: warm. Cycles are user
cycles of all threads, in billions. The spread is (most - least) / median of the rounds.
NAME.dll is in --net, NAME.jar in --jars. --mark holds MarkDriver.class.
"""
import argparse, fcntl, json, os, re, statistics as st, subprocess, sys, time

p = argparse.ArgumentParser()
for name in 'net jars driver ceiling inputs cycw mark'.split():
    p.add_argument('--' + name, required=True)
p.add_argument('--lock')
p.add_argument('--log')
p.add_argument('--old')
p.add_argument('--procs', type=int, default=5)
p.add_argument('--runs', type=int, default=8)
p.add_argument('--whole', action='store_true')
p.add_argument('--env', default='')
p.add_argument('--cenv', default='')
p.add_argument('--sides', default='jvm,clr,c#')
p.add_argument('--cwd', help='where the programs run')
p.add_argument('names', nargs='+')
a = p.parse_args()
JAVA = ('java --enable-native-access=ALL-UNNAMED --add-opens=java.base/java.lang=ALL-UNNAMED '
        '--add-exports=java.base/jdk.internal.misc=ALL-UNNAMED').split()
ROOT = os.environ.get('DOTNET_ROOT')
NET = os.path.join(ROOT, 'dotnet') if ROOT else 'dotnet'
IN = a.inputs + '/'
ARGS = {  # warm and whole
    'fib': ('41', '43'), 'binarytrees': ('18', '21'), 'sudoku': ('1', '1'), 'nbody': ('8000000', '25000000'), 'mandelbrot': ('2000', '5120'),
    'matrixmultiply': ('1000', '1200'), 'monte_carlo_pi': ('50000000', '200000000'), 'distance_field': ('100000000', '500000000'),
    'fasta_generation': ('3000000', '10000000'), 'quicksort': (IN + 'numbers-15000000.txt',) * 2, 'word_frequency': (IN + 'corpus-16000000.txt',) * 2,
    'unicode_scalar_pipeline': ('600', '2400'), 'k_nucleotide': (IN + 'fasta-5000000.fasta',) * 2, 'reverse_complement': (IN + 'fasta-25000000.fasta',) * 2,
    'channel_rollup': (IN + 'words-12000000.txt 12000000',) * 2, 'pidigits': ('5000', '10000'), 'future_pipeline': ('1000000', '4000000'),
}
CEILING = {'fib': 'n', 'nbody': 'o', 'matrixmultiply': 'o', 'quicksort': 'o', 'binarytrees': 'n', 'k_nucleotide': 'n', 'word_frequency': 'n',
           'channel_rollup': 'n', 'future_pipeline': 'n'}  # the C# there is, and its best form
env = dict(os.environ, DOTNET_CLI_TELEMETRY_OPTOUT='1', **dict(kv.split('=', 1) for kv in a.env.split(',') if kv))


def command(side, name):
    args, runs = ARGS.get(name, ('', ''))[a.whole].split(), '1' if a.whole else str(a.runs)
    if side == 'jvm':
        return JAVA + ['-cp', f'{a.jars}/{name}.jar:{a.mark}', 'MarkDriver', 'able.prog.Program', runs] + args
    if side == 'old':
        return [NET, a.driver, f'{a.old}/{name}.dll', runs] + args
    if side == 'clr':
        return [NET, a.driver, f'{a.net}/{name}.dll', runs] + args
    return [NET, a.ceiling, name + '-' + CEILING[name], runs] + args


def run(side, name):
    r = subprocess.run(['taskset', '-c', '12-15', a.cycw] + command(side, name), env=dict(env, **dict(kv.split('=', 1) for kv in a.cenv.split(',') if kv)) if side == 'clr' else env, capture_output=True, cwd=a.cwd)
    rows = [list(map(float, m.split())) for m in re.findall(r'cycw (.*)', r.stderr.decode())]
    if r.returncode or not rows:
        sys.exit(f'{side} {name}: status {r.returncode}\n{r.stderr.decode()[:2000]}')
    keep = rows[-max(1, len(rows) // 2):]
    runs = 1 if a.whole else a.runs
    return {'cycles': st.median(k[0] for k in keep), 'instructions': st.median(k[1] for k in keep), 'seconds': st.median(k[3] for k in keep)}, r.stdout[:len(r.stdout) // runs]


lock = open(a.lock, 'a') if a.lock else None
print(f'{"":16}{"":5} {"cycles":>8} {"spread":>7} {"/jvm":>6}  {"seconds":>8} {"spread":>7} {"/jvm":>6}  {"instr.":>8}  output')
for name in a.names:
    got, outputs = {}, {}
    sides = [s for s in a.sides.split(',') if s != 'c#' or name in CEILING]
    for i in range(a.procs):
        for side in sides if i % 2 == 0 else sides[::-1]:
            if lock:
                fcntl.flock(lock, fcntl.LOCK_EX)
            r, out = run(side, name)
            if lock:
                fcntl.flock(lock, fcntl.LOCK_UN)
                time.sleep(0.2)
            got.setdefault(side, []).append(r)
            outputs.setdefault(side, set()).add(out)
            if a.log:
                with open(a.log, 'a') as f:
                    f.write(json.dumps({'name': name, 'side': side, 'whole': a.whole, 'env': a.env, **r}) + '\n')
    base = sides[0]
    for side in sides:
        line = f'{name:16}{side:5}'
        for key in 'cycles', 'seconds':
            v = [r[key] for r in got[side]]
            m = st.median(v)
            line += f' {m:8.3f} {100 * (max(v) - min(v)) / m:6.1f}% {m / st.median(r[key] for r in got[base]):6.2f} '
        line += f' {st.median(r["instructions"] for r in got[side]):8.2f}  ' + ('same' if outputs[side] == outputs[base] else 'DIFFERENT')
        print(line, flush=True)
