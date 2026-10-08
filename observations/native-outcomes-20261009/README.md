# Native outcomes: verified public CI and merges

Compiler PR 1398 merged as `815635e985489617bffe16612d9a4dd554d747a4` after canonical run [37845861604](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/37845861604) succeeded at head `3b762198b42d9ab552421b19519d3d4834b34ab3`. Its six canonical jobs, original digest-bound proof, exact PR tuple and live premerge state were checked. Original proof ZIP artifact 11581085344 had SHA-256 `bfd47c841ce982d5330254a3b6614d2c5251bb4b0a18cc067ab8a78b8e136b9f`; retained proof, metadata and verification are under `compiler/`.

The separate readiness run [37845861619](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/37845861619) failed first on Windows: an existing legacy v5 final evaluation timed out after 2.0672826 seconds against the unchanged two-second execution bound. It had started, did not complete and emitted no output or diagnostic. The original raw command result and job log remain compressed here. Only completed failed jobs were rerun once. Attempt 2 passed all four native platforms, aggregate and eligibility without a source, test or timeout change. This observation does not establish the timeout's root cause.

Workbench PR 40 merged as `83ca2df6560f81961512daf2d426b025a2c4d74d` after exact PR CI [37848148884](https://github.com/kimjooyoon/gooo-ecosystem-workbench/actions/runs/37848148884) succeeded at `d84fd7fab89152471e8ac445efeb23908dc0c943`. Its original artifact 11580149971 (10,975,331 bytes) matched SHA-256 `92e1f9949438cc9dbc64d291fe13728b6a4b9abe9115cdffb36c8d63bcf40330`. The complete ZIP was verified locally; this directory retains a subset, not that original archive.

The comparison used exact JSON numbers. All five feedback rounds retained the same original and selected Gooo source, original construction cases, native traces, fault operands and expectation values as the local runs. The own-model run agreed as well. The final summary matched except for its raw result digest, which includes changing process timings. The original results remain distinct. `compare-workbench.go.txt` contains the comparison; `workbench/` contains the exact run, artifact, verification and merge records. Postmerge workbench CI [37848876489](https://github.com/kimjooyoon/gooo-ecosystem-workbench/actions/runs/37848876489) also passed.

[Source fixtures and raw local observations](https://github.com/kimjooyoon/gooo-ecosystem-workbench/tree/d84fd7fab89152471e8ac445efeb23908dc0c943/publication/native-outcomes-20261009) remain available. These are finite examples. Compiler main promotion and public release status are tracked in the wiki's Current Status page.

## Main promotion completed

[PR 1399](https://github.com/kimjooyoon/meta-ontology-go/pull/1399) passed canonical
CI [37849041487](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/37849041487).
Original proof artifact 11581937978 (11,803 bytes) matched SHA-256
`f37248820f9ef6d5d7f8df7002486ca53ae62afbe1772acade63a69cbd80c9e4`.
The verifier checked all six jobs, provenance and PASS promotion authorization.
Live dev `815635e985489617bffe16612d9a4dd554d747a4` and main
`2cdffde73b3792b93497301c32cef7103fa7988f` still matched the proof. Candidate
`6b52c88d44a75fd34472ecf49420fefb2dea1845` had the exact dev tree
`03c9e24017c160f3b1ab18f1354e19b2eb5fca4f` and the sole live-main parent.
The normal expected-head squash merge produced main
`2b35ae69c83a98717d41cb492abb9ffa530d0b43` at 2026-10-08T22:09:59Z; its tree was
checked identical. Original evidence and merge observation are under `main-promotion/`.
