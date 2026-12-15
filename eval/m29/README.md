# M2.9 context packing experiment

**Decision: keep M1 as the default.** M2.9 recorded more passes on this sample, but an advantage across repositories and models remains unproven. M3 stays on hold. [Review the two-file candidate](https://github.com/ArpitK24/forge/compare/main...feat/m2-9-pack-priority). The benchmark code is isolated on this evaluation branch.

## What changed

Preserve the lexical and graph reservations. Before spreading excerpts across remaining files, prioritize explicit symbol matches and strong lexical hits from the first ranked implementation file. Limit repeated incidental supporting matches. The fallback and file scoring remain unchanged.

[Before](https://github.com/ArpitK24/forge/actions/runs/49503910995) and [after](https://github.com/ArpitK24/forge/actions/runs/49504909198) on 50 development issues, the total character count fell from 1,073,861 to 959,221. SymPy 20154 now includes partitions and 15 previously missing reference deletion lines. This diagnostic counts substring matches and cannot establish that any solution is correct.

## Independent repair comparison

The [Muse run](https://github.com/ArpitK24/forge/actions/runs/49505194587) used 35 Django and 15 SymPy tasks selected in descending creation order, excluding the 12 pilot IDs and M2.8 IDs and base commits. These public Verified issues may have appeared in prior static retrieval evaluations. Both arms used identical settings, temperature zero and one literal replacement. The base failed and the reference fix passed the affected test module before scoring. These are targeted module passes, not official SWE-bench scores. This is a comparison to M1, without a simultaneous M2.7 repair arm.

| Model and cohort | M1 | M2.9 | M2 wins / losses / ties |
| --- | ---: | ---: | ---: |
| [Muse Django](https://github.com/ArpitK24/forge/actions/runs/49505194587/job/152405441714) | 13/35 | 18/35 | 5 / 0 / 30 |
| [Muse SymPy](https://github.com/ArpitK24/forge/actions/runs/49505194587/job/152405438880) | 7/15 | 4/15 | 0 / 3 / 12 |
| Muse total | 20/50 | 22/50 | 5 / 3 / 42 |
| [Nemotron cross-check](https://github.com/ArpitK24/forge/actions/runs/49514812832) | 1/10 | 2/10 | 1 / 0 / 9 |

Muse exact two-sided paired sign test p = 0.727. Nine pairs had identical context, including the M2 win on Django 14915. SymPy 13647 reached the output limit on M2. Input tokens averaged 6,049 versus 5,656 and output 3,718 versus 4,154. Combined token use increased about 0.44%. No inference cost reduction established. Reproduce via `python3 eval/m28/summary.py eval/m29/muse-ember-1.1.json`.

Both Flint jobs failed with HTTP 504s. No Flint scores were counted. The separate Nemotron check selected the five lowest SHA-256 task IDs per repository by hash order, verified matching pack digests and reused those cases. Its only win, Django 14787, had an empty length-limited M1 response. SymPy 12489 had a length-limited M2 response. Empty answers counted as misses. Do not pool overlapping model samples.

## Static and runtime checks

[800-task replay and runtime](https://github.com/ArpitK24/forge/actions/runs/49506129838) passed the frozen checks with matching three- and four-worker reports. Verified file recall@5 rose from 54.90% to 63.61% and the fresh sample from 48.81% to 56.84%. These rankings match M2.7. Estimated pack tokens fell 5.1% and 6.5% versus M1. Body coverage was 58.03% and 54.58%, about half a point below M2.7 on each set but higher than M1. Median warm p95 was 7.58 ms (M1 10.97 ms), cold sync 1.08 s, memory refresh p95 43.64 ms.

Recheck SymPy 15345, 14711 and 13647 with repeated paired trials. Examine model variance on identical prompts and the trade-off between trimming and coverage before testing another change on new issues.
