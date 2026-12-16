# M2.10 investigation

[Candidate diff](https://github.com/ArpitK24/forge/compare/13738b60ad36c46844262ee0c739b3a7fcca2417...ab0ba7a801f3461283ccbbaba2f982b2019c0dc8) · [M2.9 PR](https://github.com/ArpitK24/forge/pull/38)

Keep M1 as the default. This change fixes a method priority bug. It has no demonstrated benefit on the existing repair sample.

## What changed

A query naming pkg.Printer.Render can now prioritize Printer.Render without also boosting Screen.Render. The regression test failed on M2.9 and passed alongside the engine tests on the candidate. [Replay of all 50 cases](https://github.com/ArpitK24/forge/actions/runs/49784353909) reproduced the M2.9 input digests and found zero changed packs across 35 Django and 15 SymPy cases.

## Three prior SymPy losses

[Original pack inspection](https://github.com/ArpitK24/forge/actions/runs/49782867031) showed that both arms included Vector.__add__ on 14711 and the relevant matrix code on 13647. Neither included the implementation of _print_Function on 15345.

[FreeAI rejected Muse requests](https://github.com/ArpitK24/forge/actions/runs/49783604753) with HTTP 400. The [provider check](https://github.com/ArpitK24/forge/actions/runs/49784118523) omitted Muse from the model list. No failed requests were scored.

[Separate Nemotron run](https://github.com/ArpitK24/forge/actions/runs/49784232276) used nemotron-3.5-lightning-free with three attempts per arm on each selected case. The base failed and the reference patch passed the targeted tests. Each cell lists attempts in order.

| SymPy case | M1 | M2 candidate |
| --- | --- | --- |
| 15345 | unapplied × 3 | unapplied × 3 |
| 14711 | unapplied × 3 | unapplied × 3 |
| 13647 | unapplied, pass, pass | pass, unapplied, pass |

Both arms passed 2/9 attempts. These are repeated attempts on three selected cases. They cannot establish a general win or explain the original Muse results. Keep these counts separate from the M2.9 sample.

## Next experiment

Split the 14 unapplied outcomes into empty search text, no match, multiple matches and unchanged replacement. Record whether the proposed search text occurs in the supplied context and in the clean file. Log counts only. Preserve exact replacement rules and the original test controls. Use the resulting evidence to select a change, then evaluate on unseen tasks before promotion.
