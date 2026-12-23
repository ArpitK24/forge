# M2.14 implementation retrieval

[Two-file change](https://github.com/ArpitK24/forge/compare/c57b701d8a783fc8a3c65822adbcddf22c29cfd4...15001aa69e625b6bed604b9ed47f3b4a3268fe60) · [Replay](https://github.com/ArpitK24/forge/actions/runs/51297616092) · [Django pilot](https://github.com/ArpitK24/forge/actions/runs/51297498991/job/158463831275) · [SymPy pilot](https://github.com/ArpitK24/forge/actions/runs/51298291615) · [Targeted diagnostic](https://github.com/ArpitK24/forge/actions/runs/51299479708)

Hold promotion. The candidate improved source coverage on three Django tasks but demonstrated no additional test passes. M1 remains the default. The evaluation branch includes experiment tooling and should stay separate.

## Change

A lexical match in a top-five file can clear the packing cutoff when a query explicitly names its implementation and the file carries full weight. Bare names require five bytes. Qualified receiver matches also admit short methods. When the graph reservation would select incidental support code, prefer a full-weight alternative with at least 80% of that score. Skip secondary graph-only matches in downweighted files. Preserve ranking and the 8,192 estimated retrieval token budget. The thresholds are experimental.

## Source coverage before numbering

The replay used 50 frozen repairs and 17 additional cases excluding the earlier M2.8 and M2.9 repair IDs and base revisions, with the existing SymPy pilot exclusions. These issues may overlap earlier static benchmarks. Only issue text and base code entered retrieval. The scorer checks lines deleted by the reference patch and preceding lines for pure insertions against actual visible body spans. Complete means all these anchors were covered. This proxy does not establish that a repair is possible.

| Cohort | Version | Complete | Anchors | Context bytes | Test/docs lines |
| --- | --- | ---: | ---: | ---: | ---: |
| Prior | M1 | 17/50 | 77/203 | 1,199,620 | 16,885 |
| Prior | Current M2 | 20/50 | 97/203 | 1,117,344 | 11,140 |
| Prior | M2.14 | 21/50 | 98/203 | 1,147,829 | 11,078 |
| Additional | M1 | 8/17 | 27/85 | 310,476 | 3,740 |
| Additional | Current M2 | 8/17 | 27/85 | 294,433 | 2,582 |
| Additional | M2.14 | 10/17 | 30/85 | 305,573 | 2,582 |

No case lost anchor count versus current M2. Django 14534, 14349 and 14539 gained coverage. The only observed support-line reduction was on Django 15104. Additional-set context bytes increased 3.8% over current M2. The two candidate Go files were verified identical to the replay revision. All context-engine tests passed on the evaluation branch.

## Repair outcomes

One FreeAI Nemotron 3.5 Lightning answer per distinct input, no edit retries, equal 32,768-byte user prompt limits including line labels, issue and instructions. Actual model tokens vary. Identical inputs reuse answers. Targeted modules must fail before and pass after the reference patch. Take the first two eligible cases per project from the additional set. The initial SymPy job had missing git objects and no eligible cases. Fetching those snapshots gave one eligible case. The other six failed controls. Controls exclude cases before generation.

| Case | M1 | Current M2 | M2.14 |
| --- | --- | --- | --- |
| Django 16145 | Path rejected | Path rejected | Same as current |
| Django 14434 | Tests failed | Tests failed | Same as current |
| SymPy 20590 | Path rejected | Path rejected | Path rejected |

All scored 0/3. Only one case had different M2 inputs. Separately, selecting by coverage improvement, Django 14534 gained the edited line after numbering. M1 and current M2 proposed disallowed ranges. The candidate edit applied but failed tests. Django 14349 and 14539 failed reference controls and are excluded. Never pool this diagnostic with the pilot.

Next inspect why paths were rejected, distinguishing an unshown file from an invalid path and an omitted implementation. Validate on more repositories with usable controls before considering promotion.

## Audit records

Columns are case, set, anchor count, changed pack flag, then M1, current M2 and candidate triples of covered anchors, bytes and support lines. Token records give input and output. No source text, raw model answers or credentials are included.

```
django__django-14122 fresh 5 0 [[0,32554,771],[0,32475,771],[0,32475,771]]
django__django-14155 fresh 3 1 [[3,21240,409],[3,15508,253],[3,16018,253]]
django__django-14349 fresh 2 1 [[1,32754,763],[1,22044,328],[2,23550,328]]
django__django-14351 fresh 1 0 [[0,6028,0],[0,6028,0],[0,6028,0]]
django__django-14373 fresh 2 0 [[2,9498,99],[2,9498,99],[2,9498,99]]
django__django-14404 fresh 3 0 [[3,19807,251],[3,14530,70],[3,14530,70]]
django__django-14434 fresh 4 0 [[4,32759,365],[4,32496,366],[4,32496,366]]
django__django-14500 prior 3 1 [[3,9976,42],[3,8742,20],[3,9873,20]]
django__django-14534 prior 1 1 [[0,1613,0],[0,1818,0],[1,6193,0]]
django__django-14539 fresh 2 1 [[0,11792,262],[0,10585,145],[2,15585,145]]
django__django-14559 prior 3 0 [[3,32764,641],[3,32507,635],[3,32507,635]]
django__django-14580 prior 1 0 [[0,32763,459],[0,32468,443],[0,32468,443]]
django__django-14725 prior 5 0 [[0,31025,600],[0,31025,600],[0,31025,600]]
django__django-14752 prior 3 0 [[2,864,0],[2,864,0],[2,864,0]]
django__django-14765 prior 3 1 [[3,8341,72],[3,8846,72],[3,9066,72]]
django__django-14771 prior 1 0 [[0,30073,765],[0,30073,765],[0,30073,765]]
django__django-14787 prior 1 0 [[1,16253,234],[1,18864,301],[1,18864,301]]
django__django-14792 prior 2 0 [[0,32761,562],[0,32504,572],[0,32504,572]]
django__django-14915 prior 1 0 [[0,12446,221],[0,12446,221],[0,12446,221]]
django__django-14999 prior 6 0 [[0,32759,391],[6,29488,26],[6,29488,26]]
django__django-15098 prior 1 0 [[0,32739,738],[0,15054,165],[0,15054,165]]
django__django-15104 prior 1 1 [[0,32759,198],[1,32507,81],[1,32504,19]]
django__django-15277 prior 1 1 [[1,32765,720],[1,22461,131],[1,24425,131]]
django__django-15278 prior 4 0 [[0,4121,0],[0,4121,0],[0,4121,0]]
django__django-15280 prior 2 0 [[0,32767,730],[0,32505,724],[0,32505,724]]
django__django-15315 prior 5 0 [[0,32766,779],[0,16456,293],[0,16456,293]]
django__django-15368 prior 2 0 [[0,32755,541],[0,32505,541],[0,32505,541]]
django__django-15375 prior 1 0 [[0,5559,120],[0,5559,120],[0,5559,120]]
django__django-15380 prior 1 1 [[1,32735,0],[1,32499,47],[1,32496,47]]
django__django-15382 prior 7 0 [[0,32760,783],[0,32508,782],[0,32508,782]]
django__django-15467 prior 1 1 [[1,9709,156],[1,10071,156],[1,11735,156]]
django__django-15499 prior 1 1 [[1,29226,508],[1,17304,144],[1,18711,144]]
django__django-15503 prior 12 0 [[0,32693,735],[0,32491,735],[0,32491,735]]
django__django-15554 prior 15 1 [[4,32765,617],[11,32355,192],[11,32493,192]]
django__django-15572 prior 2 1 [[0,31891,797],[0,22148,492],[0,21377,492]]
django__django-15695 prior 1 1 [[0,32534,672],[0,32417,674],[0,32505,674]]
django__django-15731 prior 4 0 [[0,20353,269],[0,20353,269],[0,20353,269]]
django__django-15732 prior 7 0 [[1,32751,568],[6,32503,0],[6,32503,0]]
django__django-15814 prior 1 1 [[0,7886,0],[0,7886,0],[0,32495,0]]
django__django-15851 prior 2 0 [[0,7972,212],[0,2638,65],[0,2638,65]]
django__django-15863 prior 1 1 [[0,32768,849],[1,17380,0],[1,17452,0]]
django__django-15916 prior 11 0 [[10,32766,527],[10,32501,524],[10,32501,524]]
django__django-15930 prior 1 0 [[0,32765,550],[0,32506,547],[0,32506,547]]
django__django-16145 fresh 2 0 [[0,8978,240],[0,9118,240],[0,9118,240]]
django__django-16801 fresh 5 1 [[4,9154,133],[4,7014,77],[4,7233,77]]
sympy__sympy-11618 fresh 1 1 [[1,30715,71],[1,31977,63],[1,32315,63]]
sympy__sympy-12096 prior 1 1 [[1,13794,88],[1,14644,27],[1,15519,27]]
sympy__sympy-12419 prior 6 0 [[0,29571,127],[0,29571,127],[0,29571,127]]
sympy__sympy-12481 prior 6 1 [[6,32753,394],[6,32494,54],[6,32466,54]]
sympy__sympy-12489 prior 45 0 [[18,32697,0],[18,32502,0],[18,32502,0]]
sympy__sympy-13031 prior 4 0 [[0,11382,220],[0,10119,197],[0,10119,197]]
sympy__sympy-13372 prior 2 1 [[2,12364,0],[2,13057,0],[2,13206,0]]
sympy__sympy-13480 prior 1 0 [[1,31975,130],[1,32493,0],[1,32493,0]]
sympy__sympy-13551 prior 2 1 [[0,28355,238],[0,32473,0],[0,26600,0]]
sympy__sympy-13615 prior 1 0 [[1,32557,339],[1,32486,339],[1,32486,339]]
sympy__sympy-13647 prior 1 0 [[1,12352,22],[1,12058,12],[1,12058,12]]
sympy__sympy-13798 fresh 6 1 [[6,32761,129],[6,32508,0],[6,32500,0]]
sympy__sympy-13852 prior 5 1 [[2,32766,97],[2,32487,0],[2,32504,0]]
sympy__sympy-13878 fresh 45 0 [[1,7978,141],[1,7978,141],[1,7978,141]]
sympy__sympy-13974 prior 11 0 [[11,14753,74],[11,13971,17],[11,13971,17]]
sympy__sympy-14711 prior 1 1 [[1,32753,0],[1,32508,0],[1,32487,0]]
sympy__sympy-15017 prior 1 0 [[1,26487,70],[1,32340,0],[1,32340,0]]
sympy__sympy-15345 prior 2 1 [[1,5618,30],[1,5768,30],[1,6243,30]]
sympy__sympy-18763 fresh 1 1 [[1,13422,36],[1,13588,0],[1,13661,0]]
sympy__sympy-19346 fresh 1 1 [[0,14998,10],[0,17174,0],[0,16934,0]]
sympy__sympy-19637 fresh 1 1 [[1,4625,29],[1,5251,29],[1,8227,29]]
sympy__sympy-20590 fresh 1 1 [[0,21413,31],[0,26661,0],[0,27427,0]]
control rejected django__django-16801 0 []
CASE django__django-16145 93d4c9ea1de24eb391cb2b3561b6703fd46374df True
reference rejected django__django-14539 1
CASE django__django-14434 5e04e84d67da8163f365e9f5fcd169e2630e2873 True
FINISH django__django-16145 current stop
TOKENS django__django-16145 current 3797 10073
FINISH django__django-14434 current stop
TOKENS django__django-14434 current 9376 13548
REUSE django__django-14434 candidate current
FINISH django__django-14434 m1 stop
TOKENS django__django-14434 m1 9385 6597
FINISH django__django-16145 m1 stop
TOKENS django__django-16145 m1 3749 9501
REUSE django__django-16145 candidate current
ROW django__django-16145 m1 rejected_path
ROW django__django-16145 current rejected_path
ROW django__django-16145 candidate rejected_path
ROW django__django-14434 m1 fail
ROW django__django-14434 current fail
ROW django__django-14434 candidate fail
CASE sympy__sympy-20590 cffd4e0f86fefd4802349a9f9b19ed70934ea354 False
reference rejected sympy__sympy-19637 1
reference rejected sympy__sympy-19346 1
reference rejected sympy__sympy-18763 1
control rejected sympy__sympy-13878 124 []
reference rejected sympy__sympy-13798 1
control rejected sympy__sympy-11618 2 []
FINISH sympy__sympy-20590 candidate stop
TOKENS sympy__sympy-20590 candidate 11145 11610
FINISH sympy__sympy-20590 m1 stop
TOKENS sympy__sympy-20590 m1 8927 7570
FINISH sympy__sympy-20590 current stop
TOKENS sympy__sympy-20590 current 10773 13379
ROW sympy__sympy-20590 m1 rejected_path
ROW sympy__sympy-20590 current rejected_path
ROW sympy__sympy-20590 candidate rejected_path
DISPLAYED django__django-14534 m1 0
DISPLAYED django__django-14534 current 0
DISPLAYED django__django-14534 candidate 1
CASE django__django-14534 910ecd1b8df7678f45c3d507dde6bcb1faafa243 False
reference rejected django__django-14349 1
FINISH django__django-14534 m1 stop
TOKENS django__django-14534 m1 991 4294
FINISH django__django-14534 candidate stop
TOKENS django__django-14534 candidate 2653 1840
FINISH django__django-14534 current stop
TOKENS django__django-14534 current 1061 3893
ROW django__django-14534 m1 rejected_hidden
ROW django__django-14534 current rejected_hidden
ROW django__django-14534 candidate fail
```
