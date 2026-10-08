# Public Gooo 0.6.16: actual installation and native arithmetic observations

[Release v0.6.16-dev](https://github.com/kimjooyoon/meta-ontology-go/releases/tag/v0.6.16-dev)
was published at 2026-10-08T22:29:46Z by
[run 37853603095](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/37853603095).
The exact source is `146a5085427972f3a50c38b33384e3911c9019eb`, using Go 1.27.1
and decision runtime v0.2.26-experimental. The compiler candidate's canonical
proof and merge remain in the adjacent release-0616-candidate observation.

## Merged source and actual assets

Push-to-dev readiness [37852878713](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/37852878713)
passed all four native platforms and seven closed eligibility cells at that
exact source. Original artifact 11582853156 (161,850,481 bytes) matched SHA-256
`4ce6d5eeaefc3bb4ece6e8e076395abf38efb6470c2bf1fbe9f205c759d7ada8`.
Twenty original arithmetic records again matched the frozen local candidate,
including source, inputs/expectations, exact large integers, fault sites/operands,
independent outputs, blocked dependencies and zero-inference replay. The
compressed retained subset and comparison are under `merged-readiness/`; the
original large ZIP was removed after verification.

The actual annotated tag, public prerelease identity, exact nine asset names,
eight checksum entries, downloaded asset digests, release manifest and clean
compiler source were checked. The macOS arm64 archive was extracted and its
binary installed at the existing local Gooo path. Installed bytes equal the
verified archive bytes. `install-verification.txt`, `installed-build.json` and
the original public metadata retain that observation.

## Execute the installed release

Four fresh constructions, two saved construction replays, two ordinary selected
source executions and a dependency graph with saved replay were run using the
installed binary. The ten raw command results are compressed separately. All
original source/cases, candidate assignments, native failures, partial results,
exact integer values and selected programs agree with the frozen candidate.
`compare-published.go.txt` performs the exact-number comparison and checks the
installed producer revision. `recount.go.txt` independently recounts the six
construction records against the original compiler fixtures.

| Run | Attempts | Preflight rejected | Native combinations | With native faults | Final cases |
| --- | ---: | ---: | ---: | ---: | ---: |
| Budget 5 | 5 | 2 | 3 | 1 | 1/4 |
| Budget 6 | 6 | 2 | 4 | 1 | 4/4 |
| Saved budget | 6 historical | 2 historical | 4 historical | 1 historical | 4/4 |
| Mixed fixed | 48 | 16 | 32 | 8 | 4/4 |
| Mixed own model | 6 | 2 | 4 | 1 | 4/4 |
| Saved mixed | 6 historical | 2 historical | 4 historical | 1 historical | 4/4 |

The graph retains six matched outputs, one arithmetic fault and one blocked
activity across two rows, including `9007199254740993`. Saved graph replay
preserves the same observations. Original failures and expected outputs remain
visible. Replay and ordinary source reuse made zero new predictions.

## Unchanged own model

One prediction took 28,625 ns in this installed-release run. Whole-command
observations were 1.54 seconds wall, 0.76 seconds user CPU, 0.52 seconds system
CPU and 86,704,128 bytes maximum RSS (about 82.7 MiB). The command includes native
compilation/execution; whole-machine CPU utilization was not sampled. These are
single-run observations of two related finite programs with an all-data
demonstration model. The model orders record choices; fill choices follow source
order. There was no new training or download. Resident tensor bytes remain 2,096.
Metadata SHA-256 is `3c68205a660695103712e2115ce90accd298b406dced8ad5ad5c9b84bab0a202`;
weights SHA-256 is `76f68845a03ed8c8bc261a57c919e96dcdd352d3c35bcdaeb3d9b51a88975c6f`.

Int64 zero-divisor division/remainder and explicit dependency blocking are the
current language-fault scope. Original process errors, timeouts and cancellations
retain their error path. General accuracy is a separate question from these
preserved finite outcomes. Main promotion and workbench integration status are
tracked on the wiki's Current Status page.

## Completed integration

Compiler PR 1401 subsequently merged the exact released source tree to main
`94677148568eec045b9283c754e43733fc071157` after the six canonical checks and
original PASS promotion proof. Details are in `main-promotion/`.
Workbench PR 41 merged as `29d174aa63c3e378a15b22d8c2eea18d86b8f06a` after its
original CI outputs matched the installed-release runs. Its postmerge CI also
passed. Details are in `workbench-ci/`. Current guides use public 0.6.16.
