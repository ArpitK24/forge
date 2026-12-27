# M2.15 path reliability

Keep experimental. No CLI or default changes. [Replay](https://github.com/ArpitK24/forge/actions/runs/52135555598) · [Nemotron](https://github.com/ArpitK24/forge/actions/runs/52135475175) · [Flint check](https://github.com/ArpitK24/forge/actions/runs/52135620808)

## Method

The baseline here is the unmerged M2.14 candidate from 7019c0be283a47f54b1e8de4caa625adb3d326cc. The same formatting experiment was applied to M1. The candidate retains editable Python body sections, removes test and other ineligible sections, and assigns integer IDs to visible files. It uses remaining space for up to 4,096 bytes of additional ranked source from the top 20 files missing bodies. Each alternative is drawn from that retriever's ranked symbols. Excerpts are prepared on the unpatched snapshot. A single visible range and matching file digest are still required. No fuzzy application. The combined intervention cannot isolate the effect of IDs alone.

The 32,768-byte cap covers the user prompt including instructions and issue. Only context bytes are tabulated. All 83 prompts per policy were checked against source. An anchor is a deleted original line or a preceding line for a pure insertion. File coverage requires an editable span in the reference file. Complete coverage requires every measured anchor. This is distinct from top-five file recall and successful repairs.

| Policy | Reference file | Anchors | Complete | Context bytes |
| --- | ---: | ---: | ---: | ---: |
| M1 | 43/83 | 107/329 | 26/83 | 1,658,521 |
| M2.14 | 48/83 | 131/329 | 32/83 | 1,633,091 |
| M1 with M2.15 formatting | 59/83 | 112/329 | 27/83 | 950,512 |
| M2.15 | 61/83 | 138/329 | 34/83 | 1,176,126 |

50 prior and 33 additional tasks, including 16 xarray cases. The additional group overlaps M2.14 diagnostics. Complete coverage improved only on Django 14434 and 15851. M2.15 used 28.0% fewer context bytes versus M2.14, but more than M1 with the same formatting. Byte savings do not establish model cost savings.

## Paired repair pilot

Nemotron 3.5 Lightning, one answer per distinct input. Reuse identical prompts. Select the first two eligible Django and xarray cases from the additional sets and the prior SymPy path miss. Require base failure and reference success. Denominators exclude unavailable completions. Results are targeted module outcomes. Cross-checks on repeated tasks are not independent. The prior run did not retain raw answers, so the reasons below are from new responses.

| Case | M1 | M2.14 | M1 with formatting | M2.15 |
| --- | --- | --- | --- | --- |
| Django 16145 | Unshown file | Unshown file | Failed tests | Failed tests |
| Django 14434 | Failed tests | Timeout | Failed tests | Failed tests |
| SymPy 20590 | Unshown file | Unshown file | Timeout | Unchanged edit |
| xarray 7393 | Unshown file | Unshown file | Failed tests | Failed tests |
| xarray 7233 | Nonexistent file | Nonexistent file | Failed tests | Failed tests |

Across the four paired M2 cases, applied edits rose from zero to three. Zero passed for either policy. Across all five M2.15 responses, four applied and none passed. The candidate included every anchor on just one pilot case. Forcing file IDs can turn a missing-file failure into a wrong edit. Do not ship without an abstention or targeted retrieval mechanism. The separate Flint run on xarray 7393 produced no scoreable pairs due to provider model mismatches and timeouts.

## Next experiment

Allow a missing-source response with a requested path. Validate that it exists in the clean project snapshot and is eligible, retrieve a bounded relevant excerpt, and require the original range and digest checks on the next edit. Compare with equal call and byte budgets on both arms. Track unknown paths, wrong-file edits, abstentions and actual test passes separately.

## Replay data

Each case lists the cohort and anchor count. Triples in table order are covered anchors, context bytes and reference-file visibility. Raw job records below include reported input and output token counts for unique requests. Reused responses have no separate token charge.

```
django__django-14122 fresh 5 [[0,31649,0],[0,31570,0],[0,4067,1],[0,4067,1]]
django__django-14155 fresh 3 [[3,23047,1],[3,17415,1],[3,8712,1],[3,10385,1]]
django__django-14349 fresh 2 [[1,29780,1],[2,25301,1],[1,3918,1],[2,10560,1]]
django__django-14351 fresh 1 [[0,6576,0],[0,6576,0],[0,10655,0],[0,10655,0]]
django__django-14373 fresh 2 [[2,10412,1],[2,10412,1],[2,6589,1],[2,6589,1]]
django__django-14404 fresh 3 [[3,21312,1],[3,15548,1],[3,11440,1],[3,14668,1]]
django__django-14434 fresh 4 [[0,31970,1],[0,31923,1],[4,17708,1],[4,17708,1]]
django__django-14500 prior 3 [[3,10766,1],[3,10696,1],[3,12371,1],[3,13642,1]]
django__django-14534 prior 1 [[0,1718,1],[1,6809,1],[0,5847,1],[1,10969,1]]
django__django-14539 fresh 2 [[0,12849,0],[2,17157,1],[0,478,1],[2,13015,1]]
django__django-14559 prior 3 [[3,31673,1],[3,31633,1],[3,10507,1],[3,10583,1]]
django__django-14580 prior 1 [[0,30554,0],[0,30558,0],[0,15408,0],[0,15408,0]]
django__django-14725 prior 5 [[0,31741,0],[0,31741,0],[0,8910,0],[0,8910,0]]
django__django-14752 prior 3 [[2,930,1],[2,930,1],[2,5006,1],[2,5006,1]]
django__django-14765 prior 3 [[3,8973,1],[3,9871,1],[3,7710,1],[3,10546,1]]
django__django-14771 prior 1 [[0,31154,0],[0,31154,0],[0,4550,0],[0,4550,0]]
django__django-14787 prior 1 [[1,17781,1],[1,20646,1],[1,12525,1],[1,13285,1]]
django__django-14792 prior 2 [[0,30650,0],[0,30659,0],[0,9238,1],[0,8630,1]]
django__django-14915 prior 1 [[0,13807,0],[0,13807,0],[0,4259,1],[0,4259,1]]
django__django-14999 prior 6 [[0,31905,1],[6,31827,1],[0,18274,1],[6,31901,1]]
django__django-15098 prior 1 [[0,29539,0],[0,16284,1],[0,6235,1],[0,12224,1]]
django__django-15104 prior 1 [[0,27578,1],[1,27548,1],[0,27542,1],[1,27487,1]]
django__django-15277 prior 1 [[1,29378,1],[1,26621,1],[1,4846,1],[1,24245,1]]
django__django-15278 prior 4 [[0,4393,1],[0,4393,1],[0,8497,1],[0,8497,1]]
django__django-15280 prior 2 [[0,29647,0],[0,29666,0],[0,2007,0],[0,2007,0]]
django__django-15315 prior 5 [[0,31392,0],[0,18192,1],[0,314,1],[0,10126,1]]
django__django-15368 prior 2 [[0,30949,0],[0,30984,0],[1,16081,1],[1,15815,1]]
django__django-15375 prior 1 [[0,6058,0],[0,6058,0],[0,5282,0],[0,5282,0]]
django__django-15380 prior 1 [[1,30548,1],[1,30564,1],[1,30533,1],[1,30541,1]]
django__django-15382 prior 7 [[0,31699,0],[0,31771,0],[0,5185,1],[0,5179,1]]
django__django-15467 prior 1 [[1,10576,1],[1,13102,1],[1,6489,1],[1,9030,1]]
django__django-15499 prior 1 [[1,31870,1],[1,20577,1],[1,16383,1],[1,18154,1]]
django__django-15503 prior 12 [[0,30383,0],[0,30369,0],[0,5831,0],[0,5827,0]]
django__django-15554 prior 15 [[4,30853,1],[11,30831,1],[4,12642,1],[11,30889,1]]
django__django-15572 prior 2 [[0,30779,0],[0,23220,1],[0,2670,1],[0,5299,1]]
django__django-15695 prior 1 [[0,30867,0],[0,30876,0],[0,4040,1],[0,4263,1]]
django__django-15731 prior 4 [[0,22391,0],[0,22391,0],[0,13145,0],[0,13145,0]]
django__django-15732 prior 7 [[1,31532,1],[6,31540,1],[1,13600,1],[6,31552,1]]
django__django-15814 prior 1 [[0,8617,0],[0,29522,0],[0,12745,0],[0,29501,0]]
django__django-15851 prior 2 [[0,8739,0],[0,2925,0],[0,4084,0],[2,4494,1]]
django__django-15863 prior 1 [[0,31341,0],[1,19353,1],[0,2606,0],[1,23680,1]]
django__django-15916 prior 11 [[10,30419,1],[10,30379,1],[10,15059,1],[10,14997,1]]
django__django-15930 prior 1 [[0,31448,0],[0,31491,0],[0,7805,0],[0,7805,0]]
django__django-16145 fresh 2 [[0,10039,0],[0,10191,0],[0,638,1],[0,1807,1]]
django__django-16801 fresh 5 [[4,9974,1],[4,7873,1],[4,4598,1],[4,8198,1]]
pydata__xarray-2905 fresh 1 [[0,13361,0],[0,18179,0],[0,4887,0],[0,4887,0]]
pydata__xarray-3151 fresh 8 [[0,1400,0],[0,1400,0],[0,4110,1],[0,4110,1]]
pydata__xarray-3677 fresh 1 [[0,7084,0],[0,7084,0],[0,11210,1],[0,11210,1]]
pydata__xarray-4075 fresh 1 [[0,4948,0],[0,4948,0],[0,1784,0],[0,1784,0]]
pydata__xarray-4094 fresh 1 [[0,17857,0],[0,17857,0],[0,8952,1],[0,8952,1]]
pydata__xarray-4356 fresh 5 [[5,2069,1],[5,3703,1],[5,5394,1],[5,7047,1]]
pydata__xarray-4629 fresh 1 [[0,1080,0],[0,1080,0],[0,1784,0],[0,1784,0]]
pydata__xarray-4695 fresh 1 [[0,13057,0],[0,13057,0],[0,8952,1],[0,8952,1]]
pydata__xarray-4966 fresh 1 [[0,27858,1],[0,27858,1],[0,12829,1],[0,12829,1]]
pydata__xarray-6461 fresh 2 [[2,6992,1],[2,6992,1],[2,8886,1],[2,8886,1]]
pydata__xarray-6599 fresh 2 [[0,5293,0],[0,5293,0],[0,1753,0],[0,1753,0]]
pydata__xarray-6721 fresh 1 [[0,23089,0],[0,23102,0],[0,23047,0],[0,23074,0]]
pydata__xarray-6744 fresh 6 [[0,21548,0],[0,22009,0],[0,6487,1],[0,6224,1]]
pydata__xarray-7229 fresh 7 [[0,4255,0],[0,4255,0],[0,3471,0],[0,3471,0]]
pydata__xarray-7233 fresh 1 [[0,2645,0],[0,2645,0],[0,4068,0],[0,4068,0]]
pydata__xarray-7393 fresh 2 [[0,4255,0],[0,4862,0],[0,1753,0],[0,1753,0]]
sympy__sympy-11618 fresh 1 [[1,31909,1],[1,31892,1],[1,31915,1],[1,31904,1]]
sympy__sympy-12096 prior 1 [[1,15078,1],[1,17065,1],[1,13781,1],[1,18264,1]]
sympy__sympy-12419 prior 6 [[0,31027,0],[0,31027,0],[0,31044,0],[0,31044,0]]
sympy__sympy-12481 prior 6 [[6,31709,1],[6,31774,1],[6,21898,1],[6,31748,1]]
sympy__sympy-12489 prior 45 [[18,30979,1],[18,30917,1],[18,30956,1],[18,30941,1]]
sympy__sympy-13031 prior 4 [[0,12457,0],[0,11171,0],[0,5583,0],[0,6062,0]]
sympy__sympy-13372 prior 2 [[2,13982,1],[2,14942,1],[2,16399,1],[2,17441,1]]
sympy__sympy-13480 prior 1 [[1,31752,1],[1,31714,1],[1,31739,1],[1,31747,1]]
sympy__sympy-13551 prior 2 [[0,31670,1],[0,29633,1],[0,17524,1],[0,23478,1]]
sympy__sympy-13615 prior 1 [[1,31989,1],[1,31960,1],[1,15009,1],[1,15009,1]]
sympy__sympy-13647 prior 1 [[1,13989,1],[1,13651,1],[1,15431,1],[1,15581,1]]
sympy__sympy-13798 fresh 6 [[6,31324,1],[6,31333,1],[6,24202,1],[6,31238,1]]
sympy__sympy-13852 prior 5 [[2,30275,1],[2,30289,1],[2,30228,1],[2,30289,1]]
sympy__sympy-13878 fresh 45 [[1,9137,1],[1,9137,1],[1,8668,1],[1,8668,1]]
sympy__sympy-13974 prior 11 [[11,16402,1],[11,15584,1],[11,17981,1],[11,18805,1]]
sympy__sympy-14711 prior 1 [[1,31117,1],[1,31127,1],[1,31085,1],[1,31103,1]]
sympy__sympy-15017 prior 1 [[1,29403,1],[1,31175,1],[1,30527,1],[1,31131,1]]
sympy__sympy-15345 prior 2 [[1,6284,1],[1,6952,1],[1,7249,1],[1,7867,1]]
sympy__sympy-18763 fresh 1 [[1,15002,1],[1,15268,1],[1,8679,1],[1,10926,1]]
sympy__sympy-19346 fresh 1 [[0,16804,0],[0,19113,0],[0,13299,0],[0,23382,0]]
sympy__sympy-19637 fresh 1 [[1,5141,1],[1,9316,1],[1,7718,1],[1,11939,1]]
sympy__sympy-20590 fresh 1 [[0,24044,0],[0,30773,0],[0,23201,0],[0,31395,0]]
INPUT django__django-16145 m1 10039 3
INPUT django__django-16145 m214 10191 3
INPUT django__django-16145 m1_ids 638 2
INPUT django__django-16145 m215 1807 3
COVER django__django-16145 m1 False 0 2
COVER django__django-16145 m214 False 0 2
COVER django__django-16145 m1_ids True 0 2
COVER django__django-16145 m215 True 0 2
BASE django__django-16145 93d4c9ea1de24eb391cb2b3561b6703fd46374df
INPUT django__django-14434 m1 31970 4
INPUT django__django-14434 m214 31923 4
INPUT django__django-14434 m1_ids 17708 6
INPUT django__django-14434 m215 17708 6
COVER django__django-14434 m1 True 0 4
COVER django__django-14434 m214 True 0 4
COVER django__django-14434 m1_ids True 4 4
COVER django__django-14434 m215 True 4 4
BASE django__django-14434 5e04e84d67da8163f365e9f5fcd169e2630e2873
FINISH django__django-14434 m215 stop
TOKENS django__django-14434 m215 5476 7695
REUSE django__django-14434 m1_ids m215
FINISH django__django-16145 m1_ids stop
TOKENS django__django-16145 m1_ids 551 12767
FINISH django__django-14434 m1 stop
TOKENS django__django-14434 m1 9385 11628
FINISH django__django-16145 m215 stop
TOKENS django__django-16145 m215 922 10328
FINISH django__django-16145 m214 stop
TOKENS django__django-16145 m214 3797 8711
TRANSPORT django__django-14434 m214 TimeoutError
FINISH django__django-16145 m1 stop
TOKENS django__django-16145 m1 3749 8469
TRANSPORT django__django-14434 m214 TimeoutError
ROW django__django-16145 m1 not_retrieved rejected_path
ROW django__django-16145 m214 not_retrieved rejected_path
ROW django__django-14434 m1 editable fail
ROW django__django-14434 m214 excluded
ROW django__django-14434 m1_ids editable fail
ROW django__django-14434 m215 editable fail
ROW django__django-16145 m1_ids editable fail
ROW django__django-16145 m215 editable fail
INPUT sympy__sympy-20590 m1 24044 10
INPUT sympy__sympy-20590 m214 30773 11
INPUT sympy__sympy-20590 m1_ids 23201 11
INPUT sympy__sympy-20590 m215 31395 12
COVER sympy__sympy-20590 m1 False 0 1
COVER sympy__sympy-20590 m214 False 0 1
COVER sympy__sympy-20590 m1_ids False 0 1
COVER sympy__sympy-20590 m215 False 0 1
BASE sympy__sympy-20590 cffd4e0f86fefd4802349a9f9b19ed70934ea354
FINISH sympy__sympy-20590 m214 stop
TOKENS sympy__sympy-20590 m214 11145 7593
FINISH sympy__sympy-20590 m1 stop
TOKENS sympy__sympy-20590 m1 8927 2484
TRANSPORT sympy__sympy-20590 m1_ids TimeoutError
TRANSPORT sympy__sympy-20590 m1_ids TimeoutError
FINISH sympy__sympy-20590 m215 stop
TOKENS sympy__sympy-20590 m215 11422 10575
ROW sympy__sympy-20590 m1 not_retrieved rejected_path
ROW sympy__sympy-20590 m214 not_retrieved rejected_path
ROW sympy__sympy-20590 m1_ids excluded
ROW sympy__sympy-20590 m215 editable rejected_unchanged
INPUT pydata__xarray-7393 m1 4255 3
INPUT pydata__xarray-7393 m214 4862 4
INPUT pydata__xarray-7393 m1_ids 1753 1
INPUT pydata__xarray-7393 m215 1753 1
COVER pydata__xarray-7393 m1 False 0 2
COVER pydata__xarray-7393 m214 False 0 2
COVER pydata__xarray-7393 m1_ids False 0 2
COVER pydata__xarray-7393 m215 False 0 2
BASE pydata__xarray-7393 41fef6f1352be994cd90056d47440fe9aa4c068f
INPUT pydata__xarray-7233 m1 2645 1
INPUT pydata__xarray-7233 m214 2645 1
INPUT pydata__xarray-7233 m1_ids 4068 3
INPUT pydata__xarray-7233 m215 4068 3
COVER pydata__xarray-7233 m1 False 0 1
COVER pydata__xarray-7233 m214 False 0 1
COVER pydata__xarray-7233 m1_ids False 0 1
COVER pydata__xarray-7233 m215 False 0 1
BASE pydata__xarray-7233 51d37d1be95547059251076b3fadaa317750aab3
FINISH pydata__xarray-7233 m1_ids stop
TOKENS pydata__xarray-7233 m1_ids 2318 9862
TRANSPORT pydata__xarray-7393 m1_ids TimeoutError
FINISH pydata__xarray-7233 m214 stop
TOKENS pydata__xarray-7233 m214 1519 3894
REUSE pydata__xarray-7233 m1 m214
REUSE pydata__xarray-7233 m215 m1_ids
FINISH pydata__xarray-7393 m1_ids stop
TOKENS pydata__xarray-7393 m1_ids 1512 5873
FINISH pydata__xarray-7393 m214 stop
TOKENS pydata__xarray-7393 m214 2712 6748
FINISH pydata__xarray-7393 m1 stop
TOKENS pydata__xarray-7393 m1 2517 2775
REUSE pydata__xarray-7393 m215 m1_ids
ROW pydata__xarray-7393 m1 not_retrieved rejected_path
ROW pydata__xarray-7393 m214 not_retrieved rejected_path
ROW pydata__xarray-7233 m1 nonexistent rejected_path
ROW pydata__xarray-7233 m214 nonexistent rejected_path
ROW pydata__xarray-7393 m1_ids editable fail
ROW pydata__xarray-7393 m215 editable fail
ROW pydata__xarray-7233 m1_ids editable fail
ROW pydata__xarray-7233 m215 editable fail
```
