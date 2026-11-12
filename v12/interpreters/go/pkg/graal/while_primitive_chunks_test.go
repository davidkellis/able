package graal

import (
	"fmt"
	"math/big"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestPrivatePrimitiveChunksPreserveEveryPrefix(t *testing.T) {
	for _, polling := range []bool{false, true} {
		t.Run(fmt.Sprint(polling), func(t *testing.T) {
			var source, expected strings.Builder
			for form, update := range []string{"sum=sum.wrapping_add(i)", "sum+=i"} {
				condition := "i < n"
				if form == 1 {
					condition = "n > i"
				}
				fmt.Fprintf(&source, `fn reduce%d(flag:bool,start:i64,n:i64,initial:i64)->String{
 i:=start;sum:=initial
 do{while %s{if flag{%s};i+=1_i64}}rescue{case _:OverflowError=>do{return `+"`${sum}:${i}:overflow`"+`}}
 `+"`${sum}:${i}:ok`"+`}
`, form, condition, update)
			}
			if polling {
				source.WriteString(`fn main(){
 started:Channel i32:=Channel.new(1);gate:Channel i32:=Channel.new(0)
 held:=spawn{started.send(1);gate.receive();void};started.receive()
`)
			} else {
				source.WriteString("fn main(){\n")
			}
			rows := [][3]int64{{0, 0, 7}, {7, 3, 9}, {-3, 3, -7}, {0, 17, 0}, {0, 1023, 5}, {0, 1024, -5},
				{0, 1025, 7}, {3, 2052, -17}, {0, 17, 9223372036854775806}, {9223372036854775804, 9223372036854775807, 0}}
			for form := 0; form < 2; form++ {
				for _, flag := range []bool{false, true} {
					for _, row := range rows {
						index, sum, state := row[0], row[2], "ok"
						for index < row[1] {
							if flag {
								if form == 0 {
									sum = int64(uint64(sum) + uint64(index))
								} else {
									next := new(big.Int).Add(big.NewInt(sum), big.NewInt(index))
									if !next.IsInt64() {
										state = "overflow"
										break
									}
									sum = next.Int64()
								}
							}
							index++
						}
						fmt.Fprintf(&source, "print(reduce%d(%t,%d_i64,%d_i64,%d_i64))\n", form, flag, row[0], row[1], row[2])
						fmt.Fprintf(&expected, "%d:%d:%s\n", sum, index, state)
					}
				}
			}
			if polling {
				source.WriteString("gate.send(1);held.value()or{e=>raise e};")
			}
			source.WriteString("void\n}")
			if got := runJar(t, graalJava(t), compileJar(t, "private_chunk_prefixes.able", source.String())); got != expected.String() {
				t.Fatalf("primitive chunk prefixes: got\n%s\nwant\n%s", got, expected.String())
			}
		})
	}
}

func TestPrivatePrimitiveChunksRejectSharedOrLiveState(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		chunk        bool
	}{
		{"private", `fn scan(flag:bool,n:i64)->i64{i:=0_i64;sum:=0_i64;while i < n{if flag{sum=sum.wrapping_add(i)};i+=1_i64};sum}`, true},
		{"capture", `fn scan(flag:bool,n:i64)->i64{i:=0_i64;sum:=0_i64;read:=fn()->i64{sum};while i < n{if flag{sum=sum.wrapping_add(i)};i+=1_i64};read()}`, false},
		{"live_call", `fn step(n:i64)->i64{n};fn scan(flag:bool,n:i64)->i64{i:=0_i64;sum:=0_i64;while i < n{if flag{sum=sum.wrapping_add(step(i))};i+=1_i64};sum}`, false},
		{"bound_write", `fn scan(flag:bool,n:i64)->i64{i:=0_i64;sum:=0_i64;while i < n{n-=1_i64;if flag{sum=sum.wrapping_add(i)};i+=1_i64};sum}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			jar := compileJar(t, "private_chunk_proof.able", tc.source+`;fn main()->void{print(scan(true,7_i64))}`)
			dump, err := exec.Command(filepath.Join(filepath.Dir(graalJava(t)), "javap"), "-c", "-p", "-classpath", jar, "able.prog.Program").CombinedOutput()
			if err != nil {
				t.Fatalf("javap: %v\n%s", err, dump)
			}
			if got := strings.Contains(string(dump), "java/lang/Math.min:(JJ)J"); got != tc.chunk {
				t.Fatalf("chunk proof got %v, want %v\n%s", got, tc.chunk, dump)
			}
		})
	}
}

func TestPrivatePrimitiveChunksAllowPeerProgress(t *testing.T) {
	source := `prelude java{import java.util.concurrent.*;
final class Gate{static final CountDownLatch entered=new CountDownLatch(1),release=new CountDownLatch(1);static volatile boolean finished;}}
extern java fn peer()->bool{Gate.entered.countDown();Gate.release.await();return !Gate.finished;}
extern java fn entered()->void{Gate.entered.await();}
extern java fn begin()->void{Gate.release.countDown();}
extern java fn finish()->void{Gate.finished=true;}
fn reduce(flag:bool,count:i64)->i64{
 i:=0_i64;sum:=0_i64
 while i < count{if flag{sum=sum.wrapping_add(i)};i+=1_i64};sum
}
fn main(){task:=spawn peer();entered();begin();total:=reduce(true,100000000_i64);finish();print(total);print(task.value())}`
	runSingleCarrier(t, "private_chunk_peer", source, "4999999950000000\ntrue\n")
}
