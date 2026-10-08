# Text operations development integration

PR #1371 merged into dev as `463f3f7f9a9d79252b75a11978e884e71e1ea760`
on 2026-10-08. Its tested source was
`4eefd6b7dcbc1269fc9bb0bf528146b01b0eb561`; the tested and merged trees match.

Run `37731716028`, attempt 1, passed the six canonical jobs. The exact-head
governance, `dev-ci-proof.json` and `dev-provenance-receipt.jsonl` verified with
`scripts/ci-proof --require-pass` (exit 0). Downloaded proof artifact
`11530127896`, named `ci-proof-37731716028-1`, matched GitHub's archive SHA256:
`339fce2831904ec233fae3fae82f38fa756cff515b51ce9a3c481e9550c241d9`.
The proof bundle digest is
`ed2bf6aaf9019062a77581669359fc28c94a2afbafc55c6dfdac7056ac564ab5`.

Fresh PR state was OPEN, CLEAN and MERGEABLE, with no failing or pending checks;
its base and live dev both equaled `86b182da4543efa24ea5bcb504e7b13ea1449c39`.
The normal squash merge used the expected tested head. `dev-merge.json` records
GitHub's resulting merge identity.

The subsequent main PR is #1372. Its snapshot
`f33c07e5f0ad86e5fa86eea7ecde01733d5dbac4` has tree
`1d926ba9f19280faa31773386626baf3825e0734`, equal to dev, and sole parent
`38e72414108ef42893c3750300483028a407c6d0`, the main head at creation.
Its own CI run is `37733345412`; promotion was pending when this record was
written. The released 0.6.8 binary remains at its earlier source.
