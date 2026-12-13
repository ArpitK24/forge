# M2.6 release decision

**Keep M2 opt-in.** The [400-task held-out run](verified-heldout.md) improved file recall@5 by 2.67 percentage points (paired 95% interval +0.50 to +4.96). The lower bound cleared zero, but the point estimate missed the frozen 3-point requirement. M1 remains the default for enabled sessions. No ranking parameters were tuned on these results.

| Criterion | Observed | Decision |
|---|---|---|
| Held-out file recall@5 | 54.90% → 57.57%, graph off 54.90% | Miss |
| Function recall@10 | 47.13% → 47.13% over 387 tasks | Pass |
| Relevant file bodies in pack | 54.28% → 56.36% | Pass |
| [Internal file recall@5](internal.md) | 71.53% → 75.45% over 34 tasks | Pass |
| Pack cost | 4,729 → 4,894 mean content tokens (+3.48%), peak M2 rendered 8,192 | Pass |
| Replay | Zero skips, byte-identical reports on both splits | Pass |
| Cold sync and memory-source refresh p95 | 1.07 s and 37.70 ms | Pass |
| Warm p95 | 1.20× original M1, 0.88× current M1 | Pass |

## Where the difference came from

Of the 17 held-out file recall@5 wins, six also improved body coverage and eleven left it unchanged. All six ranking regressions left body coverage unchanged. For example, one task went from zero to full top-five recall and from zero to full body coverage. Another went from full recall to zero while retaining full body coverage. A file can move below the first five yet still contribute a body. Overall, nine tasks improved body coverage and none lost it.

Django accounts for 185 tasks. Its file recall@5 rose by 3.78 points. SymPy fell by 2.22 points across 60 tasks. The [repository breakdown](verified-heldout.md) includes sample sizes and uncertainty. The static results say nothing about issue solve rate. For a subsequent iteration, tune on internal and development examples and reserve fresh data for confirmation.

## Runtime measurements

Go 1.26.12, Linux amd64, AMD EPYC 9V74, logical CPUs 0–3, GOMAXPROCS=4. The fixture is the 232-file M2.5 Forge checkout. See the [protocol and reproduction commands](protocol.md). The original M1 build uses its original dependencies. Both current modes maintain the same graph index, so their storage and refresh costs apply even when the user selects M1. Variability across runs precludes a claim that M2 is faster.

Times are milliseconds. Live index, closed index and peak process RSS are MiB. The first table shows column medians over three separate processes per arm. The second table lists runs in execution order. Legacy means M1 at b49dba1. Current rankers use the M2.5 implementation at cbdc4ee. The evaluation harness was introduced in acc3c26. The timing fixture in this revision also records checkpointed size.

| Arm | Cold | Warm p50 | Warm p95 | Refresh p50 | Refresh p95 | Disk p50 | Disk p95 | Live | Closed | Peak RSS |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| legacy | 257.53 | 4.83 | 12.07 | 3.03 | 13.91 | 3.32 | 10.15 | 1.33 | 1.23 | 32.87 |
| m1 | 1009.75 | 5.03 | 16.39 | 18.88 | 42.66 | 18.59 | 39.16 | 13.45 | 6.65 | 45.43 |
| m2 | 1067.91 | 6.57 | 14.48 | 17.36 | 37.70 | 17.83 | 37.34 | 13.45 | 6.65 | 44.86 |

### Individual runs

| Arm | Cold | Warm p50 | Warm p95 | Refresh p50 | Refresh p95 | Disk p50 | Disk p95 | Live | Closed | Peak RSS |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| legacy | 257.53 | 4.96 | 25.15 | 3.16 | 13.91 | 3.79 | 13.45 | 1.33 | 1.23 | 32.87 |
| m1 | 1009.75 | 5.32 | 16.66 | 18.88 | 48.93 | 19.80 | 55.26 | 13.45 | 6.65 | 44.52 |
| m2 | 1751.79 | 6.57 | 15.30 | 17.49 | 45.06 | 19.67 | 41.34 | 13.45 | 6.65 | 47.22 |
| m2 | 1067.91 | 6.28 | 13.28 | 16.76 | 36.89 | 17.83 | 37.34 | 13.45 | 6.65 | 44.86 |
| m1 | 1144.57 | 4.59 | 13.80 | 19.14 | 42.66 | 18.59 | 39.16 | 13.45 | 6.65 | 45.55 |
| legacy | 250.46 | 4.83 | 11.56 | 3.03 | 14.94 | 3.32 | 10.15 | 1.33 | 1.23 | 32.77 |
| m1 | 977.72 | 5.03 | 16.39 | 18.53 | 37.89 | 18.08 | 38.00 | 13.45 | 6.65 | 45.43 |
| legacy | 319.00 | 4.65 | 12.07 | 2.75 | 10.54 | 3.08 | 9.18 | 1.33 | 1.23 | 32.87 |
| m2 | 947.49 | 6.84 | 14.48 | 17.36 | 37.70 | 16.36 | 35.31 | 13.45 | 6.65 | 44.16 |
