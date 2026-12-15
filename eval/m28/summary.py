"""Compare downloaded M2.8 results with the exact paired sign test."""
import json
import math
import statistics
import sys
from collections import Counter
from pathlib import Path


def summarize(name, rows):
    print(name, len(rows))
    for arm in ["none", "m1", "m2"]:
        counts = Counter(r["outcomes"][arm] for r in rows)
        usage = [r["usage"][arm] for r in rows]
        means = [round(statistics.mean(u[key] for u in usage), 1)
                 if all(isinstance(u[key], int) for u in usage) else "unknown"
                 for key in ["input", "output"]]
        print(arm, dict(counts), "mean input/output", means,
              "empty", sum(u["empty"] for u in usage))
    wins = losses = 0
    identical = 0
    for r in rows:
        a = r["outcomes"]["m1"] == "pass"
        b = r["outcomes"]["m2"] == "pass"
        wins += int(b and not a)
        losses += int(a and not b)
        identical += int(r["same_context"])
    n = wins + losses
    tail = sum(math.comb(n, i) for i in range(min(wins, losses) + 1))
    print("M2 wins/losses/ties", wins, losses, len(rows)-n,
          "two-sided p", min(1, 2 * tail / (2**n)), "identical packs", identical)


if __name__ == "__main__":
    merged = {}
    for filename in sys.argv[1:]:
        data = json.loads(Path(filename).read_text())
        if merged.keys() & data.keys():
            raise SystemExit("duplicate task")
        merged.update(data)
    for project in ("django", "sympy"):
        rows = [v for k, v in merged.items() if k.startswith(project+"__"+project+"-")]
        if len(rows) != 25:
            raise SystemExit("expected 25 tasks per project")
        summarize(project, rows)
    if len(merged) != 50:
        raise SystemExit("unexpected tasks")
    summarize("combined", list(merged.values()))
