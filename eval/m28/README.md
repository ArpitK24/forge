# M2.8 paired repair evaluation

**Keep M1 as default.** On 15 December 2026, Muse Ember 1.1 passed the selected test module on 20 of 50 tasks with M1 and 19 with M2. This sample cannot establish either retriever as superior. M2 won two pairs, lost three and tied on 45 (two-sided exact sign test p = 1). Eight pairs had identical context. All five changes in pass status involved different context.

| Project | Issue only | M1 | M2 |
| --- | ---: | ---: | ---: |
| [Django](https://github.com/ArpitK24/forge/actions/runs/49493336554/job/152365104170) | 5 | 13 | 14 |
| [SymPy](https://github.com/ArpitK24/forge/actions/runs/49495017469/job/152370733658) | 2 | 7 | 5 |
| Total | 7 | 20 | 19 |

Mean reported input/output tokens were 387/7,111 without retrieval, 5,589/4,542 with M1 and 5,655/5,162 with M2. M2 used about 6.8% more total tokens than M1. The 8,192 pack budget uses Forge estimates. Actual model tokenization differs.

## Design and limitations

Use public SWE-bench Verified issues with a single existing implementation file and a single test module. Exclude the twelve pilot IDs. Take the newest 25 qualifying controls per project in issue creation order. The initial SymPy environment yielded only 16 valid controls before any SymPy inference. The retry used Python 3.8 for SymPy IDs below 19000 and Python 3.11 otherwise. All arms for each task used the same environment. Each control must fail on base and pass with the human patch. Build packs from the base before applying either patch.

Each issue gets one shuffled attempt per arm, temperature zero, low reasoning effort, 24,576 output token limit. Only the issue and optional pack go to FreeAI. No tools or feedback. The issue-only arm must guess exact source text, which disadvantages it. Accept one unique literal replacement in an implementation file. Test the affected module in a read-only, network-disabled container and require a successful exit with at least the human control's test count. Invalid and unapplied edits count as misses. No empty responses or length stops occurred. This is a targeted test, not an official SWE-bench solve rate. The sample is small, selected by compatibility and drawn from repositories used in retrieval evaluation. Model output varies even with temperature zero.

## Follow-up

Investigate SymPy 20154 and 18698 (M2 edits failed tests), and 16766 (M2 could not apply). Compare with Django 17087 and SymPy 21847 where M2 passed and M1 missed. Repeat these pairs before attributing the differences to retrieval. Use new issues to validate any subsequent tuning.

## Recheck

Run `python3 eval/m28/summary.py eval/m28/results.json` and `python3 -m unittest discover -s eval/m28` from the repository root. The combined file contains both original job artifacts keyed by task ID, without code, model answers or credentials.

The final workflow is manual only. Once available on the default branch it requires a FreeAI repository secret (FREEAI_API_KEY) and sends public prompts and retrieved public code to the provider. Each full run requests 150 completions plus possible transport retries. The workflow selects qualifying cases again, so compare task IDs and base commits before comparing runs.
