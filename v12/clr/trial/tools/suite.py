# suite.py [-full] [-jvm] [name...]: builds each suite program for .NET (net3/NAME) and compares small (or full) runs with the JVM jar jvm3/NAME
import json,os,subprocess,sys,time,re
from concurrent.futures import ThreadPoolExecutor
N='/var/tmp/able-work/agents/net'; V=N+'/able/v12'; I='/var/tmp/able-work/agents/clrb/bench/inputs'
full='-full' in sys.argv; jvm='-jvm' in sys.argv; only=[a for a in sys.argv[1:] if a[0]!='-']
os.makedirs(N+'/jvm3',exist_ok=True); os.makedirs(N+'/small',exist_ok=True)
def make(name,source,lines):
    p=N+'/small/'+name
    if not os.path.exists(p):
        with open(I+'/'+source) as f, open(p,'w') as t:
            for i,l in enumerate(f):
                if i>=lines: break
                t.write(l)
    return p
small={'fib':['30'],'binarytrees':['12'],'sudoku':['1'],'nbody':['2000'],'mandelbrot':['200'],'matrixmultiply':['120'],'monte_carlo_pi':['200000'],'distance_field':['100000'],
 'fasta_generation':['2000'],'quicksort':['numbers-15000000.txt',20000],'word_frequency':['corpus-16000000.txt',3000],'unicode_scalar_pipeline':['20'],'k_nucleotide':['fasta-5000000.fasta',200000],
 'reverse_complement':['fasta-5000000.fasta',30000],'channel_rollup':['words-12000000.txt',20000,'20000'],'pidigits':['300'],'future_pipeline':['4000']}
def args(b):
    a=small[b['name']]
    if not full:
        if len(a)>1: return [make('s-'+a[0],a[0],a[1])]+a[2:]
        return a
    return [I+'/'+(small[b['name']][0]) if x=='{input}' else x for x in b['args']]
def one(b):
    n=b['name']; src=V+'/'+b['able']
    r=subprocess.run([N+'/bin/able','build','--target','clr','--bin',f'{N}/net3/{n}',src],capture_output=True,text=True,env=dict(os.environ,ABLE_CLR_TEXT=f'{N}/net3/{n}.cil'))
    if r.returncode: return n,'refused: '+r.stderr[:1500]
    if jvm or not os.path.exists(f'{N}/jvm3/{n}'):
        r=subprocess.run([N+'/bin/able','build','--bin',f'{N}/jvm3/{n}',src],capture_output=True,text=True)
        if r.returncode: return n,'JVM build: '+r.stderr[:800]
    out=[]
    for side in 'jvm3','net3':
        t=time.time()
        try: r=subprocess.run([f'{N}/{side}/{n}']+args(b),capture_output=True,cwd=os.path.dirname(src),timeout=300,stdin=subprocess.DEVNULL)
        except subprocess.TimeoutExpired: return n,side+' does not end'
        out.append((r.returncode,r.stdout,r.stderr,time.time()-t))
    if out[0][:3]==out[1][:3]: return n,'same  %d bytes  %.2f s, %.2f s'%(len(out[0][1]),out[0][3],out[1][3])
    return n,'DIFFERENT\n   jvm %r\n   net %r'%tuple((o[0],o[1][-300:],o[2][-1500:]) for o in out)
bs=[b for b in json.load(open(V+'/benchmarks/suite.json'))['benchmarks'] if not only or b['name'] in only]
with ThreadPoolExecutor(1 if full else 3) as ex:
    for n,w in ex.map(one,bs): print(n,w,flush=True)
