# zz.sh PROGRAM: translate one program here, for a look at the translator
export TMPDIR=/var/tmp/able-work/claude/complete/scratch-net/tmp ABLE_HOME=/var/tmp/able-work/claude/complete/scratch-net/tmp/home ABLE_STDLIB_ROOT=/var/tmp/able-work/claude/complete/wt/net/able-stdlib/src
W=/var/tmp/able-work/claude/complete/wt/net/able/v12
if [ -f "$1" ]; then export ZZ=$1; else export ZZ=$(find $W/examples/benchmarks $W/interpreters/go/pkg/clr/testdata -name "$1.able" | head -1); fi
P=$W/interpreters/go/pkg/clr
echo "{\"Replace\":{\"$P/zz_test.go\":\"/var/tmp/able-work/claude/complete/scratch-net/zz_test.go.txt\"}}" > $TMPDIR/overlay.json
cd $P && timeout 160 go test -overlay $TMPDIR/overlay.json -v -count=1 -run TestZZ . 2>&1
