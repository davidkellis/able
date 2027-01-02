# pair.sh OUT OLD NEW [ab.py arguments]: the JVM on the new GraalVM, OLD and NEW in turns
N=/var/tmp/able-work/agents/net; cd $N; export DOTNET_ROOT=/var/tmp/able-work/dotnet DOTNET_CLI_TELEMETRY_OPTOUT=1 DOTNET_NOLOGO=1
source /var/tmp/able-work/env.sh; source /var/tmp/able-work/java_new.sh
o=$1 a=$2 b=$3; shift 3
uptime > $o
python3 ab.py --net $N/$b --old $N/$a --jars $N/jvm --driver $N/driver/driver.dll --ceiling /var/tmp/able-work/agents/clrb/net/plain/ceiling.dll --inputs $N/inputs --cycw $N/cycw --mark $N/mark --lock /var/tmp/able-work/agents/timing.lock --log $N/pair.jsonl --sides jvm,old,clr --cwd $N/able/v12/examples/benchmarks/sudoku "$@" >> $o 2>&1
uptime >> $o
