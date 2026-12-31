source /var/tmp/able-work/env.sh; export DOTNET_ROOT=/var/tmp/able-work/dotnet DOTNET_gcConcurrent=0
cd /var/tmp/able-work/agents/clrb; javac -d cmp Cmp.java 2>&1 | grep -v Note
while read -r who args; do
  ( flock 9
  case $who in
    n) taskset -c 12-15 timeout 110 $DOTNET_ROOT/dotnet net/features/features.dll $args 2>&1 | head -40;;
    j) echo "-- JVM $args"; taskset -c 12-15 timeout 110 java -Xmx5g -cp cmp Cmp $args 2>&1 | head -40;;
  esac ) 9>/var/tmp/able-work/agents/timing.lock
  sleep 2
done <<'L'
n calls
j calls
n million 1000000 1
n million 100000 30
j million 1000000
n threads 10000
n pingpong
j pingpong
n hogs
n redefine
j redefine
n errors
j errors
n deep native
j deep
n numbers
j numbers
L
