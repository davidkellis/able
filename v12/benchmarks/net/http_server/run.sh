#!/bin/bash
# usage: run.sh <server command...>
# Starts the server, waits for its "listening" line, runs the load generator
# on CPUs 4-7 (16 connections, 5 s warm-up, 10 s timed; CONNS, WARMUP and
# SECONDS_TIMED override), then stops the server. Pin the server with taskset.
# Example: run.sh taskset -c 0-3 java -jar /tmp/http_server.jar
here=$(cd "$(dirname "$0")" && pwd)
out=$(mktemp)
"$@" > "$out" 2>&1 &
server=$!
for _ in $(seq 100); do grep -q listening "$out" && break; sleep 0.1; done
(cd "$here/load" && go build -o "$out.load" main.go && taskset -c 4-7 "$out.load" 127.0.0.1:18080 ${CONNS:-16} ${WARMUP:-5} ${SECONDS_TIMED:-10})
kill $server; wait $server 2>/dev/null; rm -f "$out" "$out.load"
