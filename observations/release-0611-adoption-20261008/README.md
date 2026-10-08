# Public 0.6.11 adoption by Gooo tools

Observed 2026-10-08. Both repositories now pin compiler source
`27594824ad628ef0e8362bbc1e0e034aee88e07c` (Gooo 0.6.11, Go 1.27.1).

## Compiler main promotion

PR https://github.com/kimjooyoon/meta-ontology-go/pull/1383 checked snapshot
`2823fee0d3182eeba06f1fe5f81d3de30307ec07` in authoritative PR CI run 37775932620.
All six canonical checks and the complete workflow succeeded. The original
proof artifact 11551406318 had SHA-256
`16113c6a1a0303ca99765a742495efbf5425d2e08061e5e502fc38aa0cef9e97`.
Its bytes were checked and `scripts/ci-proof --require-pass` verified it with
the checked-in governance and original provenance receipt.

The proof binds PR 1383, base `c6bbdbe0bc8411868653a87d8dd83f87b952b8e3`,
head `2823fee0d3182eeba06f1fe5f81d3de30307ec07` and live dev
`27594824ad628ef0e8362bbc1e0e034aee88e07c`; promotion authorization is PASS.
The live open PR, exact refs, sole parent and source tree were rechecked before
normal expected-head squash merge. Main is now
`57105d8e839e59f264589aab33e5c5f3ac3c70d8`, with the same tree as the public
release source. `main-integration` retains the original proof, full CI run,
premerge state and merge result. No protection or review settings changed.

## Standard library

PR https://github.com/kimjooyoon/gooo-standard-library/pull/1
checked `3f4c4bd3b788f231f7b2ad1be50c0e460ff7e449` in run 37777076500.
It was merged to `78934d6fb86d95b6d5cda4c535521d773fc2fb08`; checked and merged
trees were identical. Merged-main run 37777435115 also succeeded.

Release https://github.com/kimjooyoon/gooo-standard-library/releases/tag/v0.1.1-experimental
is an annotated tag at that merged source. It uses source-derived package names
and imports with the public compiler archive. Functions and examples are unchanged.

Original CI artifact 11549674806 is retained as `library-ci.zip`:
SHA-256 `3fb0d0df552ca3f40da54201161a81b213d747193dc29e4c1bfb2ee58fa6540c`.
The existing comparison program checked its 25 summaries and 52 raw records
against installed Darwin arm64 observations. Delivered values, finite counts,
generated code and replay flags matched. It excludes timings and native binary
hashes. Both orderings still needed eight candidates; lower-budget partial
results are retained. This is an existing-program platform/compiler regression.

## Ecosystem workbench

PR https://github.com/kimjooyoon/gooo-ecosystem-workbench/pull/29
checked `5383f0f112344ec3ebc0d3210abe39603e835569` in run 37777245517.
It was merged to `60accf99e60b7e17a7c7b4f1872bc6901682e6d2`; checked and merged
trees were identical. Only the compiler pin and usage documentation changed.

Original artifact 11551385529 had SHA-256
`e6fc097715979446e6b96c9bc110f3809e44744c0b310487735b0bb4a5e02efd`.
Its archive hash was checked; selected compiler, verification and dependent-splice
summaries are retained here. The full 7 MB archive is not duplicated in the wiki.

The compiler identity matches the released clean source. All seven recipe/mode
verification summaries match the installed local run after excluding per-result
digests; source identity, named counts, field counts, model calls and replay
flags are compared. This workbench comparison is summary-level. The library
comparison above additionally reads raw delivered values.

The retained run lists each successful CI step, including refinement, feature
observations and source-editing experiments. Subsequent main CI 37777859960 also
succeeded at `60accf99e60b7e17a7c7b4f1872bc6901682e6d2`; its status is retained.
