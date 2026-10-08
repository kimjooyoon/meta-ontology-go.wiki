# Gooo 0.6.9 main integration

PR1377 head `e389825056fdc8bc0c7fb972904479b4940990c9` is a source-bound
snapshot of dev `6c4a2b14f6f70c8efca4e08df4ac5e6ce572f9ff` with the sole parent
`dd0f339ebafec1018314d8b52cd2030acfa71c35` (the then-current main).

Canonical PR CI `37747892565` completed successfully, including all six required
checks and its proof bundle. Proof artifact `11537058369` ZIP SHA-256 was
`bdc8299aba4583ad96440db2e364830d02c34a15c05bcdb10f41a312062a3b84`.
The downloaded proof and append-only receipt passed the repository verifier with
`--require-pass`; the promotion authorization was `PASS` for the exact tuple.

Live dev/main, the exact snapshot tree and parent, and the open non-draft clean
mergeable PR were reread before the normal expected-head squash merge. Main is
now `d96c72a7e75445d0ccdca8ee825470e6d28ca4be`; its tree equals the released dev
source. No source changes were added during promotion.

`main-before-merge.json` and `main-merge.json` retain the observed PR state.
`ci-proof.json` and `provenance-receipt.jsonl` retain the exact verified evidence.
