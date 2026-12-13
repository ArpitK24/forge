# M2.6 frozen comparison

The candidate and control are the M2 and M1 rankers from cbdc4ee74fcee6ec7b4359ea21dc09a28696fa43. Use their shipped parameters without tuning. Rank identical problem statements with no trajectory on the same immutable base-commit index. The third arm exercises M2's DisableGraph fallback, including the wrapper budget adjustment. It measures the runtime fallback as a whole and does not isolate individual weights.

Use the 34 internal tasks and all 400 Verified IDs outside the committed 100-ID dev set. Inputs (SHA-256)

- Verified JSONL 985a5d7bf9dee303ebd1417ded246fd8323c15800eba8b9e53ca62c4dbd97d57
- Dev IDs file 7d90d9b6e0a2a98cbb8e07a3dfd0fd9e9f91d8a9ec7ae72f97c0ae2e166bc57f
- Internal JSONL 85bebbf76c5544033015ee62c4f793dd9131b55084f8975fa68220937845840b

Freeze before scoring. Use paired bootstrap (2,000 samples, seed 20261108, 95%). Require held-out file recall@5 gain ≥0.03 and lower bound >0, no mean loss in function recall@10 or body-based gold-in-pack, no internal file recall@5 loss. Cap every M2 rendered pack at 8192 estimated tokens including worst-case turn digits. Require mean pack tokens ≤110% of paired M1. No skipped tasks. Repeat with different worker counts and compare bytes.

On the same Forge checkout require cold sync <5s, memory-source single-file refresh p95 <50ms and warm retrieval p95 ≤1.25× M1. Report disk-source refresh separately. Require green CI and refresh, activity and fallback tests. A missed or unverified criterion keeps M2 experimental.

## Reproduce quality reports

Run from the repository root on a full clone. The dataset download and initial bare clones require network access. The cached replay uses only local Git objects. No model, API key, Python installation or execution of benchmark repository code is involved.

```sh
git fetch --no-tags origin '+refs/pull/*/head:refs/remotes/origin/pr/*'
go build -o /tmp/forge-eval ./cmd/forge
go build -o /tmp/check-m2 ./eval/m2
/tmp/forge-eval eval fetch-swebench --dataset verified
for j in 4 2; do
  /tmp/forge-eval eval retrieval --dataset internal --baseline m1,m2,m2-no-graph \
    --repo ArpitK24/forge=. --strict --no-fetch --jobs "$j" --out "/tmp/internal$j.json"
done
/tmp/check-m2 /tmp/internal4.json /tmp/internal2.json
for j in 6 5; do
  GOMEMLIMIT=6GiB /tmp/forge-eval eval retrieval --dataset verified-heldout \
    --baseline m1,m2,m2-no-graph --budget 8192 --strict --jobs "$j" --out "/tmp/held$j.json"
done
/tmp/check-m2 /tmp/held6.json /tmp/held5.json
```

Check the input hashes above before scoring. The pinned manifest hashes cover each expected task ID, repository and base commit in sorted order. The checker rejects changed manifests in the reports, skipped tasks, incompatible configurations and differing report bytes (exit 2). A measured quality miss produces a report and exits 1. Results use the harness's six-decimal precision. Small repository slices are descriptive. The default gating decision also needs the runtime measurements and CI.

Run `go test -count=1 ./internal/ctxengine/{engine,retrieve}` in Bash for multi-turn edits, activity ranking, refresh contention, cancellation and fallback. Function recall excludes tasks with no gold functions. Only files with actual code bodies count toward gold-in-pack. The static benchmark measures retrieval, not issue resolution.
