# Archived semantic-bytecode experiment

The opt-in `--exec-mode=semantic-bytecode` mode and the semantic ABI,
whole-program lowerer, executor, and benchmark tooling it used were
archived on 2026-12-04. The tree-walker and bytecode interpreters are
the Go reference implementations. Graal is the active compiler.

The most recent pre-archive checkout is `f00fc315`. This directory
keeps the experimental source and tests outside the active Go module.
The checkout at that commit includes the old CLI wiring, the expected
module paths, and the benchmark and fixture sources.

```sh
git worktree add --detach /var/tmp/able-work/semantic-bytecode f00fc315
cd /var/tmp/able-work/semantic-bytecode/v12/interpreters/go
go build ./cmd/able
go test ./internal/semanticabi/... ./internal/semanticruntime/...
```

At archival, the older lowering pipeline did not handle the current
`!!` and `or {…}` expressions and several benchmark inventories pinned
earlier fixture shapes. See the [September handoff](../../design/semantic-bytecode-handoff-2026-09-14.md)
for the original scope and inputs for the performance experiments.
