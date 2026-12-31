#!/usr/bin/env python3
"""Go, Able on the JVM and the C# versions, measured alike (asusrog, cores 12-15, timing.lock).

bench.py warm|whole [--procs N] [--runs R] [--env K=V,...] [--sides go,jvm,j,n] [--net DIR] NAME...
warm:  user cycles of one task, the median of the runs after warm-up inside one process.
whole: a fresh process each time: wall time, CPU time and peak memory.
JSON lines go to bench/clr.jsonl; a table to standard output.
"""
import fcntl, json, os, re, resource, statistics as st, subprocess, sys, time

A = '/var/tmp/able-work/agents/clrb/'
B = A + 'bench/'
V = A + 'able/v12/'
LOCK = '/var/tmp/able-work/agents/timing.lock'
CYCW = '/var/tmp/able-work/agents/floor/cycw'
JAVA = ('java --enable-native-access=ALL-UNNAMED --add-opens=java.base/java.lang=ALL-UNNAMED '
        '--add-exports=java.base/jdk.internal.misc=ALL-UNNAMED').split()
I = B + 'inputs/'
ARGS = {  # suite sizes, and smaller ones for the warm runs where the task just repeats a loop
    'fib': (['43'], ['41']), 'binarytrees': (['21'], ['20']), 'nbody': (['25000000'], ['8000000']),
    'matrixmultiply': (['1200'], ['1000']), 'quicksort': ([I + 'numbers-15000000.txt'],) * 2,
    'k_nucleotide': ([I + 'fasta-5000000.fasta'],) * 2, 'word_frequency': ([I + 'corpus-16000000.txt'],) * 2,
    'channel_rollup': ([I + 'words-12000000.txt', '12000000'],) * 2, 'future_pipeline': (['4000000'],) * 2,
    'empty': ([], []),
}


def others_wait():
    ino = str(os.stat(LOCK).st_ino)
    return any('->' in l and l.split()[-3].endswith(':' + ino) for l in open('/proc/locks'))


class Lock:
    def __enter__(self):
        while others_wait():
            time.sleep(5)
        self.f = open(LOCK, 'w')
        fcntl.flock(self.f, fcntl.LOCK_EX)

    def __exit__(self, *_):
        self.f.close()


def option(name, default):
    if name in sys.argv:
        i = sys.argv.index(name)
        v = sys.argv[i + 1]
        del sys.argv[i:i + 2]
        return v
    return default


procs, runs = int(option('--procs', 3)), int(option('--runs', 7))
extra = dict(kv.split('=', 1) for kv in option('--env', '').split(',') if kv)
sides, net = option('--sides', 'go,jvm,j,n').split(','), option('--net', A + 'net/plain')
mode, names = sys.argv[1], sys.argv[2:]
env = dict(os.environ, DOTNET_ROOT='/var/tmp/able-work/dotnet', DOTNET_CLI_TELEMETRY_OPTOUT='1', **extra)


def command(side, name, args, n):
    if side == 'go':
        return [B + 'go/' + name] + args
    if side == 'jvm':
        if n == 1:
            return [B + ('startup/bin/empty' if name == 'empty' else f'able/{name}/{name}')] + args
        return JAVA + ['-cp', f'{B}able/{name}/{name}.jar:{A}', 'MarkDriver', 'able.prog.Program', str(n)] + args
    host = [net + '/ceiling'] if os.path.exists(net + '/aot') else ['/var/tmp/able-work/dotnet/dotnet', net + '/ceiling.dll']
    return host + [name + '-' + side if name != 'empty' else name, str(n)] + args


def run(side, name):
    args = ARGS[name][mode == 'warm']
    cmd = ['taskset', '-c', '12-15']
    if mode == 'whole':
        before = resource.getrusage(resource.RUSAGE_CHILDREN)
        t = time.monotonic()
        p = subprocess.Popen(cmd + command(side, name, args, 1), env=env, stdout=subprocess.PIPE, stderr=subprocess.PIPE)
        out = p.stdout.read()
        _, status, use = os.wait4(p.pid, 0)
        wall = time.monotonic() - t
        if status:
            sys.exit(f'{side} {name}: status {status} {p.stderr.read()[:600]}')
        return dict(wall=wall, cpu=use.ru_utime + use.ru_stime, mb=use.ru_maxrss / 1024), out
    n = 1 if side == 'go' else runs
    p = subprocess.run(cmd + [CYCW] + command(side, name, args, n), env=env, stdout=subprocess.PIPE, stderr=subprocess.PIPE)
    rows = [list(map(float, m.split())) for m in re.findall(r'cycw (.*)', p.stderr.decode())]
    if p.returncode or not rows:
        sys.exit(f'{side} {name}: {p.stderr.decode()[:600]}')
    keep = rows if side == 'go' else rows[max(1, len(rows) - 4):]
    out = p.stdout[:len(p.stdout) // max(1, n)]
    return dict(cyc=st.median(r[0] for r in keep), ins=st.median(r[1] for r in keep), wall=st.median(r[3] for r in keep),
                first=rows[0][0]), out


for name in names:
    got = {s: [] for s in sides}
    outs = {}
    for _ in range(procs):
        for s in sides:
            with Lock():
                r, out = run(s, name)
            got[s].append(r)
            outs.setdefault(s, out)
            with open(B + 'clr.jsonl', 'a') as f:
                f.write(json.dumps(dict(mode=mode, name=name, side=s, env=extra, net=net, **r)) + '\n')
    same = len(set(outs.values())) == 1
    ref = st.median(r['cyc' if mode == 'warm' else 'wall'] for r in got[sides[0]])
    for s in sides:
        r = got[s]
        k = 'cyc' if mode == 'warm' else 'wall'
        m = st.median(x[k] for x in r)
        spread = (max(x[k] for x in r) - min(x[k] for x in r)) / m
        rest = ' '.join(f'{q}={st.median(x[q] for x in r):.2f}' for q in r[0] if q != k)
        print(f'{name:16} {s:4} {k}={m:8.3f} x{m / ref:5.2f} spread {spread:5.1%}  {rest}{"" if same else "  OUTPUTS DIFFER"}', flush=True)
