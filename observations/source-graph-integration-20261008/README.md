# Compiler graph input verification

PR #1375 head `dea641f709b37bfd3f8655a242bebaa6cdc0d18b` targets dev
`c278bb58f730cfb2a8179836b87633665ce01578`. Canonical CI run `37739248190`,
attempt 1, completed successfully with all six required jobs and the proof bundle.

Artifact `11533553665`, `ci-proof-37739248190-1`, matched archive SHA256
`f65d66de6b6901fcc4d529e80240733a822567cfd9b48f63272b1072467ef04b`.
The proof bundle digest is
`721f7593040d48a01a6c315417d19fbadb3fa6e3ef83d16b54cb4310539552db`.
Verification with the clean exact source checkout, its governance matrix and
the accompanying receipt returned exit 0 with `--require-pass`.

Separate compatibility run `37739248179` completed successfully at
2026-10-08T07:15:58Z. After rechecking the live PR and branch identity, PR #1375
merged at 2026-10-08T07:17:08Z as dev
`a3ec82699b9e03444f7fe0a41de19ea0a6635f8c`. Its tree matches the tested head.
`dev-merge.json` and `compatibility.json` record those public observations.

Main promotion and Gooo 0.6.9 publication remain pending. The released executable
remains Gooo 0.6.8-dev; the graph input change is available from the dev source.
