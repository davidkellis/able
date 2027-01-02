# stepu.sh OLD NEW PROGRAMS: build and compare the 17 programs in NEW, test pkg/clr, count PROGRAMS for the JVM, OLD and NEW
export N DOTNET_ROOT=/var/tmp/able-work/dotnet
old=$1 new=$2; shift 2; export OUTNET=$N/$new; mkdir -p $N/$new
[ -n "$NOBUILD" ] || bash $N/u.sh
source /var/tmp/able-work/env.sh
cd $N/able/v12/examples/benchmarks/sudoku
J="java --enable-native-access=ALL-UNNAMED --add-opens=java.base/java.lang=ALL-UNNAMED --add-exports=java.base/jdk.internal.misc=ALL-UNNAMED"
for p in "$@"; do A=$(grep "^$p " $N/tmp/args.txt | cut -d" " -f2-); n=5; [ $p = sudoku ] && n=2
  one() { echo $p $1 $(timeout 100 taskset -c 8-11 $N/cycw "${@:2}" 2>&1 >/dev/null | grep cycw | tail -1); }
  for r in 1 2; do one jvm $J -cp $N/jvm/$p.jar:$N/mark MarkDriver able.prog.Program $n $A
  for d in $old $new; do one $d $DOTNET_ROOT/dotnet $N/driver/driver.dll $N/$d/$p.dll $n $A; done; done | sort; done
