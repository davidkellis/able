#!/bin/sh
# Writes a 256 MiB file of pseudo-random bytes to $1.
out=${1:-/tmp/able-bench-bytes.bin}
head -c 268435456 /dev/urandom > "$out"
ls -l "$out"
