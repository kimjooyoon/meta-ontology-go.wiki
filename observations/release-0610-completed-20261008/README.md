# Gooo 0.6.10 main promotion and Workbench adoption completed

Date: 2026-10-08. This follows the earlier integration and published-installation
observations without rewriting their historical pending states.

## Compiler main

[PR 1380](https://github.com/kimjooyoon/meta-ontology-go/pull/1380) merged checked
head `578731ba3aa235674623a5f3fd7da19843eaf855` to main commit
`c6bbdbe0bc8411868653a87d8dd83f87b952b8e3`.
Its [PR CI 37762704764](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/37762704764)
completed successfully. The six canonical checks and the PR-bound promotion proof
were checked before a normal expected-head squash merge.

Artifact 11543842423 has SHA-256
`d1ee71e01a21ebc121d91efd0a4d454975c6f70f021e0bbbc57d3682606acd2c`.
The downloaded proof passed the repository verifier with `--require-pass`,
including promotion authorization. `main-integration/` retains the original
ZIP, proof and pre/post-merge PR observations.

Merged main and the released dev source
`eb0dc4704705147f9ba944db3df2ba5e3225cbff` both have tree
`2c3e4743222dd5f6e32747824e542788c5ff6193`. The fresh commit API records are retained.
The published and installed compiler remains 0.6.10-dev from that exact dev source.

## Workbench

[PR 28](https://github.com/kimjooyoon/gooo-ecosystem-workbench/pull/28) merged
checked head `8fab0f6f4a2835b639afa2f9a6fa7e4fa281dd8b` as
`19485bb64278ab8ac219e042f92af677ff3f5051`. It pins the published compiler source,
checks the compiler's embedded identity and updates the usage guide.
Frozen experiments and model weights are unchanged.

PR CI 37763965132 and merged-main
[CI 37764475078](https://github.com/kimjooyoon/gooo-ecosystem-workbench/actions/runs/37764475078)
succeeded. The pre/post-merge records and both run observations are retained here.

The subsequent standalone [Gooo standard library](https://github.com/kimjooyoon/gooo-standard-library)
uses the same published compiler and frozen graph model. Its own repository
retains the function fixtures, importing consumer, local and Linux observations.
