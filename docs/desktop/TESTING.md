# Hibana desktop — the performance budgets (TESTING.md)

The §14.3 scenario-12 record (scale: 5,000 notes + 2,000 to-dos + 500 tasks
— cold start, pull, search/filter latency stay within documented budgets;
spec §15A row S29). The budgets are **enforced in CI** by
`internal/sync/scenarios_s29_test.go` (`TestS29ScaleScenario`, the
sync-scenarios lane's S29 step) — this file is the human record; the test is
the gate. Keep both in lockstep: changing a budget changes both, in one
commit, with the reason in the message.

## The measured shape

The spec's three numbers cover the notes area's two real tables (the notes
PAGE rides the vault; the capture hotkey rides the quick notes — both
surfaces carry the spec's 5,000), plus the to-dos and the Kanban tasks:

| Table | Rows |
|---|---|
| `quick_notes` | 5,000 |
| `vault_notes` | 5,000 |
| `sadhana_tasks` (to-dos) | 2,000 |
| `dev_tasks` (Kanban) | 500 |

All rows are seeded directly into the localnode server's SQLite (the
harness's own precedent, deterministic `a29-` ids), timestamps spread across
the past year so the cold pull walks ~30 full delta pages (500 rows each).
The whole run — boot, seed, cold pull, warm pull, convergence pull, cold
start, every read — completes in **under 4 seconds** on the sandbox and the
CI runner.

## The budgets (and the measured numbers)

Measured on the CI-class Linux runner (the first S29 run, 2026-12-09; the
test logs its own numbers on every CI run — compare there when in doubt).

| Measurement | Budget | Measured | What a breach means |
|---|---|---|---|
| **Cold pull** — a fresh mirror's first `PullAll` (all five scopes, ~30 delta pages, 12,523 rows) | **30 s** | 0.86 s | a per-row-transaction or page-walk regression in the delta apply |
| **Warm pull** — `PullAll` again on the warm watermark (the steady-state cadence: 304s + empty deltas) | **10 s** | 25 ms | a delta that re-serves everything (a watermark bug would also fail the scenario tests) |
| **Convergence pull** — a third pull must move no more rows than the second (the after-pull recurrence re-stamp cycle settles) | = warm | 13 ms, 0 rows | a re-stamp loop (rows growing every round) |
| **Cold start — store reopen** — `store.Open` on the populated mirror file at rest | **5 s** | ~1 ms | a migration re-run or schema-validation-per-boot regression |
| **Page reads** — the chrome trio (nav / me / notifications) + the quick-notes first window, through the Lane B registry | **2 s each** | 11 µs – 22 ms | a whole-table scan on a windowed read |
| **Search / filter** — the anchored jump, the vault `q=` search (LIKE over 5,000 notes), the starred filter, the to-do board (2,000 tasks) + archive, the Kanban board (500 tasks), the projects list | **2 s each** | 6 – 48 ms | an O(n²) render or a lost index |

## What the measurement rides (and what it deliberately does not)

- **Real paths only**: the real `Engine.PullAll` against the real
  localnode server (plain Node, real migrations, the real delta endpoint),
  the real `store.Open`, the real Lane B registry handlers
  (`reg.Lookup` → the handler — the same decision the router makes). No
  mock, no shortened query.
- The cold-start number is the STORE + LANE B surface (the app's data
  layer). It does not include the WebView's own paint time — that surface
  is the probes' (the screenshot runs) and the Windows smoke's, not
  reproducible headlessly with a budget.
- The budgets are ceilings for regression detection, not target latencies:
  a 10× slower CI day still passes; a structural regression (per-row
  transactions, a lost index) blows through them by orders of magnitude.

## Reproducing

```
cd hibana-desktop
HIBANA_S13_SCENARIOS=1 HIBANA_S13_SRC=<a hibana-source checkout> \
  go test -run '^TestS29ScaleScenario$' ./internal/sync -v -count=1 -timeout 15m
```

The same gate the CI lane runs (`desktop.yml` → the sync-scenarios job's S29
step). Every measurement is a `t.Logf` line; a breach fails the test with
the budget and the measured number named.
