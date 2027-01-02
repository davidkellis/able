# table.py FE1 FE2 FE3 FE4 FE5: the rows of the design document, and the geometric means
import re,sys,math
def read(files):
    d={}
    for f in files:
        for l in open(f):
            m=re.match(r'(\w+?)\s*(jvm|old|clr)\s+([\d.]+)\s+([\d.]+)%\s+([\d.]+)\s+([\d.]+)\s+([\d.]+)%\s+([\d.]+)\s+([\d.]+)\s+(\S+)',l)
            if m: d[m[1],m[2]]=dict(c=float(m[3]),cs=m[4],s=float(m[6]),ss=m[7],i=float(m[9]),same=m[10])
    return d
warm,whole=read(sys.argv[1:4]),read(sys.argv[4:6])
rows=[]
for p in sorted({k[0] for k in warm},key=lambda p:warm[p,'clr']['c']/warm[p,'jvm']['c']):
    r=[]
    for d in (warm,whole):
        for what in 'cs':
            for side in ('old','clr'): r.append(d[p,side][what]/d[p,'jvm'][what] if (p,side) in d else float('nan'))
    rows.append(r); w=warm
    print('| '+p+' | '+' | '.join('%.2f'%x for x in r)+' |   spread c %s/%s s %s/%s'%(w[p,'jvm']['cs'],w[p,'clr']['cs'],w[p,'jvm']['ss'],w[p,'clr']['ss']), {k[1]:v['same'] for k,v in w.items() if k[0]==p and v['same']!='same'})
print('| **geometric mean** | '+' | '.join('**%.3f**'%math.exp(sum(math.log(r[i]) for r in rows)/len(rows)) for i in range(8))+' |',len(rows))
