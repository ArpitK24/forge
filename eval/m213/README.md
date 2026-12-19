# M2.13 line-based edit diagnostic

[Paired run](https://github.com/ArpitK24/forge/actions/runs/50464617286/job/155711731830) · [Source and binary checks](https://github.com/ArpitK24/forge/actions/runs/50464476489)

Keep this experiment isolated. The line format improved edit applicability on this sample, but both additional module passes came from M1. No retrieval or production editor changes are proposed.

## Outcomes

| SymPy | M1 literal | M1 lines | M2 literal | M2 lines |
| --- | --- | --- | --- | --- |
| 15345 | Unapplied | Rejected range | Unapplied | Applied, failed tests |
| 14711 | Unapplied | Passed | Unapplied | Invalid response |
| 13647 | Unapplied | Passed | Passed | Passed |

| Format | Applied | Passed | Input tokens | Output tokens | Total |
| --- | ---: | ---: | ---: | ---: | ---: |
| M1 literal | 0/3 | 0/3 | 15,756 | 24,815 | 40,571 |
| M1 lines | 2/3 | 2/3 | 21,815 | 18,624 | 40,439 |
| M2 literal | 1/3 | 1/3 | 15,817 | 37,908 | 53,725 |
| M2 lines | 2/3 | 1/3 | 22,003 | 40,902 | 62,905 |

Line editing used 103,344 total tokens versus 94,296 for literal editing (+9.6%). M2 lines on 14711 consumed the full 24,576 completion allowance and produced invalid output. The finish reason was not recorded. On 15345 the M1 range was outside a single displayed span. The M2 edit applied but failed the module. These are three deliberately selected previous losses with one completion per configuration. Repeated observations of the same tasks are dependent. This is not an official SWE-bench score.

## Protocol

The experiment at 2f9ee7456638d94dc3219c0fc5e0385fc8505231 uses the M2.12 public SymPy base commits and frozen input digests. The Go harness emits a separate numbered view by consuming whole indexed chunks. Signatures and omitted nested spans are read-only. Line requests use a one-based inclusive start and end, and only a single visible interval in the selected implementation file is writable. The scorer checks the SHA-256 snapshot before replacement and restores bytes after each test. Literal requests retain the M2.12 first-attempt prompt and scorer, including the ability to name an exact substring outside displayed excerpts. The comparison measures the format and validation rules together.

Both retrievers used the same settings within each format, with FreeAI nemotron-3.5-lightning-free, temperature zero, one answer and no correction. The 8192 retrieval budget was used before adding labels. Numbering adds prompt tokens. All 12 responses passed the model identity check. Each base failed and the reference passed before scoring. Generated edits ran in isolated containers with no credentials. The workflow checks the numbered spans against the source before model access. Six unit tests cover repeated lines, gaps, stale files, paths, restoration and newline handling.

## Production sizes

[Build output](https://github.com/ArpitK24/forge/actions/runs/50464476489/job/155711280382) from main c57b701d8a783fc8a3c65822adbcddf22c29cfd4 with Go 1.26.12 and scripts/build.sh. Linux amd64 measured 13,881,506 bytes and had no ELF interpreter or dynamic dependencies. Windows amd64 measured 14,109,696 bytes, macOS amd64 13,950,368 bytes and macOS arm64 13,141,954 bytes. The Linux CLI comparison with VCS stamping disabled was byte-identical. The evaluation harness is separate from cmd/forge.

## Next investigation

Measure whether M2 presents the required implementation spans within a fixed final prompt budget. Record response finish reasons and separate missing context from malformed output. Validate on new repair cases before considering a default change.

## Logs

Token columns give input then output. Visible counts are source lines in editable implementation excerpts, including any repeated excerpts.

```
VISIBLE sympy__sympy-15345 m1 113
VISIBLE sympy__sympy-15345 m2 116
VISIBLE sympy__sympy-14711 m1 921
VISIBLE sympy__sympy-14711 m2 1017
VISIBLE sympy__sympy-13647 m1 326
VISIBLE sympy__sympy-13647 m2 329
TOKENS sympy__sympy-13647 m2 lines 6107 6784
TOKENS sympy__sympy-14711 m1 literal 9246 7617
TOKENS sympy__sympy-14711 m2 literal 9378 19786
TOKENS sympy__sympy-15345 m2 lines 2664 9542
TOKENS sympy__sympy-14711 m1 lines 12941 2385
TOKENS sympy__sympy-14711 m2 lines 13232 24576
TOKENS sympy__sympy-15345 m2 literal 1954 7286
TOKENS sympy__sympy-15345 m1 literal 1907 9705
TOKENS sympy__sympy-13647 m1 literal 4603 7493
TOKENS sympy__sympy-13647 m1 lines 6269 5712
TOKENS sympy__sympy-15345 m1 lines 2605 10527
TOKENS sympy__sympy-13647 m2 literal 4485 10836
ROW sympy__sympy-13647 m1 literal unapplied
ROW sympy__sympy-15345 m1 literal unapplied
ROW sympy__sympy-14711 m1 literal unapplied
ROW sympy__sympy-15345 m1 lines rejected_hidden
ROW sympy__sympy-15345 m2 literal unapplied
ROW sympy__sympy-15345 m2 lines fail
ROW sympy__sympy-14711 m1 lines pass
ROW sympy__sympy-14711 m2 literal unapplied
ROW sympy__sympy-14711 m2 lines invalid
ROW sympy__sympy-13647 m1 lines pass
ROW sympy__sympy-13647 m2 literal pass
ROW sympy__sympy-13647 m2 lines pass
```
