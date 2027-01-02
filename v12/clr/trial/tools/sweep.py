# sweep.py OUT: builds every program for .NET; runs those it accepts on both and compares.
import glob, json, os, subprocess, sys, collections, re
from concurrent.futures import ThreadPoolExecutor
N = '/var/tmp/able-work/agents/net'; V = N + '/able/v12'; W = N + '/sweep3'
os.makedirs(W, exist_ok=True)
jobs = []
for m in sorted(glob.glob(V + '/fixtures/exec/*/manifest.json') + glob.glob(V + '/fixtures/bench/*/manifest.json')):
    d = json.load(open(m)); f = os.path.join(os.path.dirname(m), d.get('entry', 'main.able'))
    if os.path.exists(f): jobs.append(('fx-' + m.split('/')[-2], f, []))
suite = json.load(open(V + '/benchmarks/suite.json'))['benchmarks']
for f in [V + '/' + b['able'] for b in suite] + sorted(glob.glob(V + '/examples/**/*.able', recursive=True) + glob.glob(V + '/graal/benchmarks/**/*.able', recursive=True)):
    if re.search(r'^ *fn main\(', open(f).read(), re.M): jobs.append((os.path.relpath(f, V)[:-5].replace('/', '_'), f, []))
def sh(a, t=120, **k):
    try: return subprocess.run(['systemd-run','--user','--scope','-q','-p','MemoryMax=900M','-p','MemorySwapMax=0','taskset','-c','0-11']+a, capture_output=True, timeout=t, stdin=subprocess.DEVNULL, **k)
    except subprocess.TimeoutExpired: return None
def one(j):
    n, f, args = j; d = W + '/' + n; os.makedirs(d, exist_ok=True)
    r = sh([N + '/bin/able', 'build', '--target', 'clr', '--bin', d + '/c', f], 300, env=dict(os.environ, ABLE_CLR_ALL='1'))
    if r is None or r.returncode: 
        e = (r.stderr.decode() if r else 'timeout')
        return n, 'refused' if 'target cannot' in e else 'PANIC' if 'panic' in e else 'not a program' if 'typechecker:' in e or 'source check' in e or 'parse' in e or 'loader:' in e else 'failed', e
    r = sh([N + '/bin/able', 'build', '--bin', d + '/j', f], 300)
    if r is None or r.returncode: return n, 'jvm-no-build', ''
    a = sh([d + '/j'] + args, cwd=os.path.dirname(f)); b = sh([d + '/c'] + args, cwd=os.path.dirname(f))
    if a is None or b is None: return n, 'timeout', f'{a and a.returncode} {b and b.returncode}'
    ok = a.stdout == b.stdout and a.returncode == b.returncode
    strip = lambda s: re.sub(r'^note:.*\n', '', re.sub(r'(?m)^(runtime: )/\S+\.able:\d+:\d+ ', r'\1', s.decode()), flags=re.M)
    e = '' if a.stderr == b.stderr else f'jvm: {a.stderr.decode()[:600]}\nclr: {b.stderr.decode()[:600]}'
    if not ok: e = f'{a.returncode} {b.returncode}\n' + e + f'\n{a.stdout[:300]}\n{b.stdout[:300]}'
    return n, 'same' if ok and not e else 'same-but-stderr' if ok else 'DIFFERENT', e
only = sys.argv[2:] 
def noted(j):
    r = one(j)
    with open(W + '/progress', 'a') as f: f.write(f'{r[0]} {r[1]}\n')
    return r
open(W + '/progress', 'w').close()
with ThreadPoolExecutor(3) as ex: res = list(ex.map(noted, [j for j in jobs if not only or any(o in j[0] for o in only)]))
json.dump(res, open(sys.argv[1], 'w'), indent=1)
print(collections.Counter(r[1] for r in res))
why = collections.Counter()
for n, k, e in res:
    if k == 'refused':
        for x in set(re.sub(r'(?<!runtime does not have )able\.prog\.\S*', 'X', x)[:150] for x in re.findall(r'\)\S*: (.*)$', e, re.M)) or {e[-200:]}: why[x] += 1
    elif k not in ('same','not a program'): print('==', k, n, e[:700])
print(*[f'{c:4} {w}' for w, c in why.most_common(90)], sep='\n')
