# on asusrog: snap.sh: the sweep with a copy of compiler, programs and library, so that later builds do not disturb it; result $N/sweep.json
N=/var/tmp/able-work/agents/net; T=$N/snap; rm -rf $N/snap; mkdir -p $T/bin $T/home $T/tmp; cp -r $N/able $T/able; cp -r $N/able-stdlib $T/able-stdlib; cp $N/bin/able $T/bin/
echo "https://github.com/davidkellis/able-stdlib.git: $T/able-stdlib" > $T/home/overrides.yml
sed -i "s#public static Maybe<T> success(T v) => new(v);#public static Maybe<T> success(T v) { var m = new Maybe<T>(v); if (!m.ok) System.Environment.FailFast(\"a ?T holds nothing\"); return m; }#" $T/able/v12/interpreters/go/pkg/clr/dotnet/runtime/Values.cs; grep -c FailFast $T/able/v12/interpreters/go/pkg/clr/dotnet/runtime/Values.cs
source /var/tmp/able-work/env.sh
export ABLE_HOME=$T/home ABLE_STDLIB_ROOT=$T/able-stdlib/src TMPDIR=$T/tmp DOTNET_ROOT=/var/tmp/able-work/dotnet DOTNET_CLI_TELEMETRY_OPTOUT=1 XDG_CACHE_HOME=$T/cache
(cd $T/able/v12/interpreters/go; go build -o $T/bin/able ./cmd/able) || exit 1
cp $N/sweep.json $N/sweep-before.json; cd $T/tmp
sed "s#^N = '/var/tmp/able-work/agents/net'#N = '$T'#" $N/sweep.py > $T/sweep.py
python3 $T/sweep.py $N/sweep.json > $N/sweep.out 2>&1
