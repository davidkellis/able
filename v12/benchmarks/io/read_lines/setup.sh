#!/bin/sh
# Writes about 100 MB of varied text lines (mostly 20-120 bytes) to $1.
out=${1:-/tmp/able-bench-lines.txt}
awk 'BEGIN { srand(7); s = "the quick brown fox jumps over the lazy dog 0123456789 lorem ipsum dolor sit amet consectetur adipiscing elit"; n = 0; while (n < 100000000) { l = 20 + int(rand() * 100); line = substr(s s, 1 + int(rand() * 50), l); print line; n += l + 1 } }' > "$out"
ls -l "$out"
