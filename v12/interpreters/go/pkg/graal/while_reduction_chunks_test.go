package graal

import (
	"fmt"
	"math/big"
	"path/filepath"
	"strings"
	"testing"
)

func TestReductionChunksPreserveEveryArithmeticPrefix(t *testing.T) {
	checkReductionChunkPrefixes(t, true)
}

func TestReductionChunksBeforePollingPreserveEveryArithmeticPrefix(t *testing.T) {
	checkReductionChunkPrefixes(t, false)
}

func checkReductionChunkPrefixes(t *testing.T, polling bool) {
	t.Helper()
	var source, expected strings.Builder
	for form, body := range []string{
		"sum+=i+offset;i+=1_i64", "sum+=offset+i;i=i+1_i64", "sum=sum+(i-offset);i+=1_i64",
		"sum+=offset-i;i+=1_i64", "sum+=offset;i+=1_i64", "sum+=i;i+=1_i64",
	} {
		condition := "i < n"
		if form == 1 {
			condition = "n > i"
		}
		fmt.Fprintf(&source, "fn reduce%d(start:i64,n:i64,initial:i64,offset:i64)->String {\n i:=start;sum:=initial\n do {while %s {%s}} rescue {case _:OverflowError=>do {return `${sum}:${i}:overflow`}}\n `${sum}:${i}:ok`\n}\n", form, condition, body)
	}
	if polling {
		source.WriteString(`fn main(){
 started:Channel i64:=Channel.new(1);release:Channel i64:=Channel.new(0)
 held:=spawn {started.send(1_i64);release.receive();void};started.receive()
`)
	} else {
		// Callable construction completes without activating task polling.
		source.WriteString(`fn pair(a:i64,b:i64)->i64{a}
fn main(){
 idle:=spawn pair(0_i64);unused:=idle.value()!;unused(1_i64)
`)
	}
	minimum, maximum := new(big.Int).Neg(new(big.Int).Lsh(big.NewInt(1), 63)), big.NewInt(9223372036854775807)
	inside := func(value *big.Int) bool { return value.Cmp(minimum) >= 0 && value.Cmp(maximum) <= 0 }
	rows := [][4]int64{
		{0, 0, 17, 9223372036854775807}, {7, 3, 17, 9223372036854775807},
		{-2, 3, 5, 1}, {0, 17, 0, 7}, {0, 1023, 0, 7},
		{0, 1024, 0, 7}, {0, 1025, 0, 7}, {3, 2052, -17, -7},
		{0, 2, 4611686018427387903, 2305843009213693952},
		{0, 2, 4611686018427387903, 2305843009213693953},
		{0, 2, -4611686018427387904, -2305843009213693953},
		{1, 2, 17, 9223372036854775807}, {1, 2, 17, -9223372036854775808},
		{0, 2, 9223372036854775806, 0}, {0, 2, -9223372036854775808, -1},
		{1073741823, 1073741824, 17, 7}, {1073741824, 1073741825, 17, 7},
	}
	for form := int64(0); form < 6; form++ {
		for _, row := range rows {
			start, limit, initial, offset := row[0], row[1], row[2], row[3]
			sum, index, state := big.NewInt(initial), start, "ok"
			for ; index < limit; index++ {
				term := new(big.Int)
				switch form {
				case 0, 1:
					term.Add(big.NewInt(index), big.NewInt(offset))
				case 2:
					term.Sub(big.NewInt(index), big.NewInt(offset))
				case 3:
					term.Sub(big.NewInt(offset), big.NewInt(index))
				case 4:
					term.SetInt64(offset)
				default:
					term.SetInt64(index)
				}
				next := new(big.Int).Add(sum, term)
				if !inside(term) || !inside(next) {
					state = "overflow"
					break
				}
				sum = next
			}
			fmt.Fprintf(&source, "print(reduce%d(%d_i64,%d_i64,%d_i64,%d_i64))\n", form, start, limit, initial, offset)
			fmt.Fprintf(&expected, "%s:%d:%s\n", sum.String(), index, state)
		}
	}
	if polling {
		source.WriteString("release.close();held.value() or {err=>raise err};")
	}
	source.WriteString("void\n}")
	if got := runJar(t, graalJava(t), compileJar(t, "chunk_prefixes.able", source.String())); got != expected.String() {
		t.Fatalf("checked prefixes: got\n%s\nwant\n%s", got, expected.String())
	}
}

func TestReductionChunksSharedFixture(t *testing.T) {
	entry := filepath.Join("..", "..", "..", "..", "fixtures", "exec", "12_23_reduction_chunks", "main.able")
	runImplementationEntry(t, entry, "2112519:2049:ok\n10:3:ok\n17:7:ok\n17:1:overflow\n6917529027641081856:1:overflow\n9223372036854775807:2:ok\n")
}

func TestReductionChunksAllowPeerProgressOnOneCarrier(t *testing.T) {
	source := `prelude java {import java.util.concurrent.*;
final class Gate {
 static final CountDownLatch entered=new CountDownLatch(1),release=new CountDownLatch(1);
 static volatile boolean finished;
}}
extern java fn peer()->bool {Gate.entered.countDown();Gate.release.await();return !Gate.finished;}
extern java fn entered()->void {Gate.entered.await();}
extern java fn begin()->void {Gate.release.countDown();}
extern java fn finish()->void {Gate.finished=true;}
fn reduce(count:i64,offset:i64)->i64 {
 i:=0_i64;sum:=0_i64
 while i < count {sum+=i+offset;i+=1_i64};sum
}
fn main(){
 task:=spawn peer();entered()
 reduce(4096_i64,7_i64)
 begin();total:=reduce(100000000_i64,7_i64);finish();print(total);print(task.value())
}`
	runSingleCarrier(t, "chunk_peer_progress", source, "5000000650000000\ntrue\n")
}
