# Helper value-flow integration

Compiler PR #1373 merged into dev as
`c278bb58f730cfb2a8179836b87633665ce01578` at 2026-10-08T06:25:33Z.
The tested head was `2a47da0e80e2f6af82ad5a61dde493a94cc4ad93`.
Run `37735639126`, attempt 1, passed the six canonical checks and proof.
Artifact `11532162291` (`ci-proof-37735639126-1`) matched archive SHA256
`c79b6b7dccc57d6773f03eee14e0b1602c8efc71ced8b8dad5af4dcbcd829a24`.
The proof bundle digest is
`bdf94c4976366846a2cb8bd1c082108806b30fac326c035deb540b3d26bd9178`.
The verifier at the exact tested source returned exit 0 with `--require-pass`.
Fresh base/dev, PR OPEN/CLEAN/MERGEABLE and expected head were checked before
the normal squash merge. The tested and merged trees matched.

Main PR #1374 used snapshot `5f5742761aa8c55e7c57b6b113e683c3d9248006`,
with tree `fadcbdf70b5c5a0fb2ee9fbca21beb649168850c` equal to live dev and sole
parent `42edaf14f698b1697f55bf441bde3356a6774754` equal to live main.
Run `37737610169`, attempt 1, completed successfully. Artifact `11533175997`,
named `ci-proof-37737610169-1`, matched archive SHA256
`fa1064aa6e1bc0404c24a2dccbdf37c5b4729eda2e412e34793ea92b74bafbf0`.
Exact-snapshot verification of governance, proof and receipt returned exit 0.
Promotion authorization was PASS, dev -> main, fast_forward, with proof digest
`9f7f856cb62a467f458213bcf54eaeec8f6796d06ab593126ffeac186776a19e`.

The source/target refs, candidate tree/parent, completed run and fresh
OPEN/non-draft/CLEAN/MERGEABLE state were checked again before the expected-head
normal squash merge. Main became `dd0f339ebafec1018314d8b52cd2030acfa71c35`
at 2026-10-08T06:48:59Z. Its tree matches dev c278bb58. The `*-merge.json`,
`*-ci-proof.json` and `*-provenance-receipt.jsonl` files retain the records.

The older raw helper experiments remain bound to their original source 246fdf5b;
their files were not rewritten as later-source observations. The released
Gooo 0.6.8 executable is unchanged by these merges.
