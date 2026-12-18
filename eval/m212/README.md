# M2.12 exact edit correction

[Verified job](https://github.com/ArpitK24/forge/actions/runs/50270300220/job/155050667907) on commit 3971ac79efcd49d6c0a211d5c81e1291ffe89ac7

Keep the retry experimental. Keep M1 as default. The three public SymPy tasks were deliberately selected from earlier M2 losses. One completion per arm on this diagnostic sample cannot establish general superiority.

## Design

The M2.10 retrieval files match main. The benchmark verified both input packs against the frozen M2.9 digests before generation. Each failing base and passing reference control was checked on the affected module. No reference solution or tests were sent to the model. Both arms used FreeAI nemotron-3.5-lightning-free at temperature zero with a 24,576 output token limit.

A missing or ambiguous literal search string can trigger one correction for the same implementation file when it was in the supplied context. Only the issue, prior edit, failure category and up to 4,800 characters of source are shown. Similarity locates source for display only. The original exact scorer applies each edit independently and tests in an isolated container. No retries for test failures or format errors. The diagnostic is confined to the evaluation branch.

## Targeted module results

| SymPy | M1 first → final | M2 first → final |
| --- | --- | --- |
| 15345 | Unapplied → failed tests | Unapplied → failed tests |
| 14711 | Unapplied → unapplied | Unapplied → unapplied |
| 13647 | Unapplied → unapplied | Passed on first attempt |
| Total passed | 0/3 → 0/3 | 1/3 → 1/3 |

| Model tokens | First | Extra | Combined |
| --- | ---: | ---: | ---: |
| M1 | 49,450 | 31,529 | 80,979 |
| M2 | 40,760 | 26,675 | 67,435 |
| Both | 90,210 | 58,204 | 148,414 |

All five rejected first edits had absent search text. Two became applicable. Neither passed. Added token usage was 64.5% across the two arms. The single M2 pass preceded correction.

## Next experiment

Compare the frozen literal-edit baseline with selecting an exact source span by line range plus replacement. Reject ranges outside displayed source, omitted regions and stale file snapshots. Keep the same isolated test controls. Check applicability separately from repair success and validate on fresh tasks before promotion.

## Job records

Token columns are prompt and completion counts. Outcome columns are first result, reason and final result.

```
TOKENS sympy__sympy-14711 m2 first 9378 3239
TOKENS sympy__sympy-14711 m1 first 9246 6777
TOKENS sympy__sympy-15345 m2 first 1954 13449
TOKENS sympy__sympy-14711 m2 retry 703 8317
TOKENS sympy__sympy-14711 m1 retry 703 8472
TOKENS sympy__sympy-15345 m1 first 1907 12262
TOKENS sympy__sympy-15345 m2 retry 1506 16149
TOKENS sympy__sympy-15345 m1 retry 1496 12515
TOKENS sympy__sympy-13647 m1 first 4603 14655
TOKENS sympy__sympy-13647 m2 first 4485 8255
TOKENS sympy__sympy-13647 m1 retry 1138 7205
ROW sympy__sympy-13647 m1 unapplied absent unapplied
ROW sympy__sympy-14711 m1 unapplied absent unapplied
ROW sympy__sympy-14711 m2 unapplied absent unapplied
ROW sympy__sympy-15345 m1 unapplied absent fail
ROW sympy__sympy-15345 m2 unapplied absent fail
ROW sympy__sympy-13647 m2 pass - pass
```
