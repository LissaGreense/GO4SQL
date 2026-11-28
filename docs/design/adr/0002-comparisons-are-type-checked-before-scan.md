# 2. Comparisons are type-checked before any row is read

## Status

Accepted, 2026-11-04. Supersedes the per-row, "misfit is not equal" approach in the
first draft of the coerce refactor design.

## Context

The first draft coerced each WHERE literal to the type of the row value at hand and
treated a misfit as "not equal". That gave one rule, no error path and no bind step,
and the `architecture-specialist` recommended it. Its stated cost was that typos
become silent no-matches.

That understated the cost. Under `NOT` and `NOTIN` a misfit matches every row, and
DELETE and UPDATE share the same filter. `DELETE FROM t WHERE a NOT 3.14` aborts
today, and under that draft it would have deleted the whole table and reported
success. `a NOT b` across INT and TEXT columns and `'x' NOT 5` have the same problem.

## Decision

Both sides of every `EQUAL`, `NOT`, `IN` and `NOTIN` must have the same type, and
NULL fits everything. This covers column vs literal, column vs column, literal vs
literal, and JOIN ON.

One filter check enforces this against declared column types before any row is read,
on all three filter paths: SELECT and DELETE, UPDATE, and JOIN ON. The same check
owns missing-column errors. A NULL row value is not a mismatch; it evaluates as not
equal.

## Consequences

- A typo can no longer silently match every row.
- A failed UPDATE changes no rows, and filter errors no longer depend on the data,
  including on empty tables and the skipped side of an `OR`. Three bugs that were to
  be filed separately go away.
- Breaking change on a released 1.0.0: `a NOT 'abc'` on an INT column, and mismatched
  column comparisons including JOIN ON, used to run and now error. The existing test
  suites contain no such queries, by reading.
- The check adds a step the first draft didn't have, and it depends on `Column.Type`
  being correct on every table, including joined ones.
- FLOAT must explicitly decide whether it may compare with INT. Until then the
  comparison is an error, not a silent false.
- If this proves too strict, relaxing an error later breaks no working query, whereas
  tightening the lenient rule would have.
