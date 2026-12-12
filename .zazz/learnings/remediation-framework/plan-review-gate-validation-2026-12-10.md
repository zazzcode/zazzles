# Review workload measurements

## Measures

Minutes are wall-clock. Tokens are the harness's count for the agent, cumulative for a planner.

| Application | Step | Result | Material | Minor | Fix class | Minutes | Tokens |
| --- | --- | --- | ---: | ---: | --- | ---: | ---: |
| NodeGoat | Plan | lint exit 0; self-check "18 corrected" | | | | 154 | 782,358 |
| NodeGoat | Review 1 | `revise` | 4 | 13 | all `text` | 12 | 310,784 |
| NodeGoat | Revision 1 | 4 of 4 changed; no prediction of an applied phase changed | | | | 21 | 841,767 |
| NodeGoat | Review 2 | `revise` | 1 | 10 | `text` | 8 | 247,563 |
| NodeGoat | Revision 2 | changed; nothing rerun | | | | 6 | 870,861 |
| NodeGoat | Review 3 | `ready` | 0 | 8 | | 11 | 313,460 |
| Juice Shop | Plan | lint exit 0; self-check "8 corrected" | | | | 176 | 826,416 |
| Juice Shop | Review 1 | `revise` | 2 | 9 | both `dry-run` | 11 | 288,983 |
| Juice Shop | Revision 1 | 2 of 2 changed; dry run repeated from phase 11, Verify of 01 to 10 | | | | 33 | 922,210 |
| Juice Shop | Review 2 | `revise` | 1 | 7 | `text` | 7 | 251,663 |
| Juice Shop | Revision 2 | changed; nothing rerun | | | | 1 | 934,557 |
| Juice Shop | Review 3 | `ready` | 0 | 8 | | 9 | 291,417 |
