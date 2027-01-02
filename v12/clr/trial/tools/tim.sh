# tim.sh DIR RUNS PROGRAMS: time in user and kernel mode, page faults and context switches, on both sides
N=/var/tmp/able-work/agents/net; cd $N; source /var/tmp/able-work/env.sh; export DOTNET_ROOT=/var/tmp/able-work/dotnet
d=$1 r=$2; shift 2
F="%e s %U user %S sys %R faults %w vol %c invol %M KB"
for p in "$@"; do A=$(grep "^$p " tmp/args.txt | cut -d" " -f2-)
echo $p jvm $( { taskset -c ${CPUS:-8-11} /usr/bin/time -f "$F" java --enable-native-access=ALL-UNNAMED --add-opens=java.base/java.lang=ALL-UNNAMED --add-exports=java.base/jdk.internal.misc=ALL-UNNAMED -cp jvm/$p.jar:mark MarkDriver able.prog.Program $r $A > /dev/null; } 2>&1 | tail -1)
echo $p net $( { taskset -c ${CPUS:-8-11} /usr/bin/time -f "$F" $DOTNET_ROOT/dotnet driver/driver.dll $d/$p.dll $r $A > /dev/null; } 2>&1 | tail -1)
done
