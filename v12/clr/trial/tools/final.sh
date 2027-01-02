# final.sh OUT NEW [ab.py arguments]: the JVM on the new GraalVM, stage 3 with its own settings (netj), NEW
N=/var/tmp/able-work/agents/net; cd $N; export DOTNET_ROOT=/var/tmp/able-work/dotnet DOTNET_CLI_TELEMETRY_OPTOUT=1 DOTNET_NOLOGO=1
source /var/tmp/able-work/env.sh; source /var/tmp/able-work/java_new.sh
o=$1 b=$2; shift 2
[ -d drvstage3 ] || { cp -r driver drvstage3; python3 - <<'E'
import json
f="/var/tmp/able-work/agents/net/drvstage3/driver.runtimeconfig.json"; j=json.load(open(f)); c=j["runtimeOptions"]["configProperties"]
j["runtimeOptions"]["configProperties"]={k:v for k,v in c.items() if not k.startswith("System.GC")}; json.dump(j,open(f,"w"))
E
}
sed "s|\[NET, a.driver, f'{a.old}|[NET, a.driver.replace('/driver/', '/drvstage3/'), f'{a.old}|" ab.py > fin.py
{ java -version 2>&1 | head -3; uptime; } > $o
python3 fin.py --net $N/$b --old $N/netj --jars $N/jvm --driver $N/driver/driver.dll --ceiling /var/tmp/able-work/agents/clrb/net/plain/ceiling.dll --inputs $N/inputs --cycw $N/cycw --mark $N/mark --lock /var/tmp/able-work/agents/timing.lock --log $N/final.jsonl --sides jvm,old,clr --cwd $N/able/v12/examples/benchmarks/sudoku "$@" >> $o 2>&1
uptime >> $o
