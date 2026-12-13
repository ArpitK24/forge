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

## Runtime cost on Linux

Use Go 1.26.12 and a clean copy of the M2.5 checkout for all three arms. M1 on the historical index measures the cost of adding graph storage. Current M1 and M2 share the current index. Report both ratios to separate ranking cost from changes to storage. Compare medians of three runs per arm on the same four logical CPUs, after the scoring jobs stop. The primary historical baseline is the M1 merge commit. Run the following from the project root in Bash.

```sh
work=$(mktemp -d)
git worktree add --detach "$work/fixture" cbdc4ee74fcee6ec7b4359ea21dc09a28696fa43
git worktree add --detach "$work/m1" b49dba1bf22776436ff2e41b80f2fa09f72322cd
mkdir -p "$work/m1/eval/m2"
cp eval/m2/perf_test.go "$work/m1/eval/m2/"
(cd "$work/m1" && go test -c -o "$work/legacy" ./eval/m2)
go test -c -o "$work/current" ./eval/m2
export FORGE_PERF_ROOT="$work/fixture" GOMAXPROCS=4
for mode in legacy m1 m2 m2 m1 legacy m1 legacy m2; do
  bin="$work/current"
  export FORGE_PERF_RANKER="$mode"
  if [ "$mode" = legacy ]; then
    bin="$work/legacy"
    export FORGE_PERF_RANKER=m1
  fi
  echo "$mode"
  taskset -c 0-3 "$bin" -test.run '^TestRuntimeCost$' -test.v
done
git worktree remove "$work/fixture"
rm "$work/m1/eval/m2/perf_test.go"
git worktree remove "$work/m1"
```

The cold timer covers Sync on an empty index, excluding database open. Live footprint includes WAL and shared memory. Close the database to measure its checkpointed size and reopen before the warm-up. Each fresh process runs ten fixed queries once to warm up, then 20 times each for measured p50/p95. Each refresh distribution includes 200 edits across the 40 largest Go files. Disk timing includes stat and read, excluding the preceding write. Peak memory is the Linux process high-water RSS across the entire fixture. Wall-clock measurements are kept out of the deterministic reports.
