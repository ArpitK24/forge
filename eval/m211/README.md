# M2.11 edit reliability investigation

Keep M1 as the default. Keep both experiments on this branch. [M2.10 PR](https://github.com/ArpitK24/forge/pull/39) is independent.

## Contiguous context

[50-case replay](https://github.com/ArpitK24/forge/actions/runs/49792631950) reproduced the original digests and kept every M1 pack unchanged. The candidate substitutes a complete leading file only when the first section already has a body, its weight is at least one and the complete source fits both the ordinary single-body cap and the remaining budget after all other sections. No extra file read. Engine and retrieval tests passed.

| Changed case | Baseline bytes | Candidate bytes | Leading file edited by reference |
| --- | ---: | ---: | --- |
| SymPy 15345 | 5768 | 9056 | yes |
| Django 15863 | 17380 | 21327 | no |
| Django 15098 | 15054 | 15288 | no |

The other 47 packs were identical. All subsequent sections were preserved on these three cases. SymPy 15345 gained the implementation of _print_Function. The two Django expansions warrant caution about spending context on unrelated code.

## One exploratory completion per input

[Verified comparison](https://github.com/ArpitK24/forge/actions/runs/49795194407/job/153412698134) scored 10/10 responses from nemotron-3.5-lightning-free after retries. Each case reproduced the base failure and reference success. Scoring requires one exact, unique, nonempty replacement and runs the affected test module in isolation. Prior runs interrupted by provider identity checks or a runner error are excluded. The original 14 unapplied outputs were not retained. The observations here come from fresh responses on the same selected tasks.

| SymPy | M1 | Frozen M2 | Frozen M2 with copy guidance | Contiguous M2 |
| --- | --- | --- | --- | --- |
| 15345 | missing | missing | missing | applied, tests failed |
| 14711 | missing | missing | pass | unchanged input, no separate call |
| 13647 | pass | pass | whitespace mismatch | unchanged input, no separate call |

Five search strings were missing even after whitespace normalization. One matched only after whitespace normalization. None of these six appeared literally in the supplied pack. A missing search string can reflect a model error even when the correct code was visible. All four unique edits occurred in the context. Do not combine variants, pool with prior samples or extrapolate from these three selected cases.

## Next test

Evaluate one bounded correction attempt for a failed exact match. Show only the relevant source excerpt from the clean base, require another exact edit and retain the original scorer. Apply the same retry allowance to M1 and M2, count extra tokens and compare first-attempt and final outcomes separately. Reserve fresh tasks for validation.
