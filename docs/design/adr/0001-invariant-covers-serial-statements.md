# 1. The table invariant covers serial statements only

## Status

Accepted, 2026-11-04.

## Context

The coerce refactor guarantees that after any statement, including a failed one, a
table's columns have equal length and every stored value is NULL or the declared
type. Its first draft also promised that one socket client couldn't corrupt shared
tables or crash the server.

The converter can't deliver that promise. `modes/handler.go` starts a goroutine per
client and the repo has no lock, so concurrent INSERTs can lose an append and leave
jagged columns. The handler also calls `log.Fatal` on any syntax error. The
concurrency risk comes from reading the code and has not been reproduced.

## Decision

The invariant holds for statements run one at a time. This refactor adds no locking
and doesn't change the socket handler. Socket concurrency and the syntax-error crash
are filed as separate issues.

## Consequences

- The refactor stays about types and needs no socket-mode tests.
- The invariant test can check table state directly, with no concurrency in the
  harness.
- Socket mode remains unsafe with concurrent clients, and a syntax error still kills
  the server. The design no longer claims otherwise.
- Adding an engine-wide mutex later doesn't change anything decided here.
