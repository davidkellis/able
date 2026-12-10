#!/bin/sh
# Makes $1 with 40 directories, each holding 2 nested levels, 50 files per directory (6000 files, 120 directories).
root=${1:-/tmp/able-bench-tree}
rm -rf "$root"
for d in $(seq 1 40); do
  for sub in "d$d" "d$d/inner" "d$d/inner/leaf"; do
    mkdir -p "$root/$sub"
    for f in $(seq 1 50); do printf 'x' > "$root/$sub/file$f.txt"; done
  done
done
find "$root" -type f | wc -l
