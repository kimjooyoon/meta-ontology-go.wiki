# Workbench package feedback CI

PR 42 passed pull-request run 37858796090 at source
`0d25067e6b171531af739f6f1016bda96f501811` and merged normally into main
`99a293f7b6ecfe591bf3e1a05060489109b62470`. The merged and tested trees match.

Original artifact 11585083987 was downloaded as an 11,466,458-byte ZIP and
verified against SHA-256
`17f77bcae51c86cbf0e4b7fb52fa9e092dedd237df42fe579b83b1bee354e9e5`.
This directory retains metadata and unchanged compressed selected JSON entries,
not a reconstructed original ZIP. The full archive remains in the CI run and
local observation directory.

The clean compiler is pinned to `e6a22ba3`, Go 1.27.1. The source dependency PR
1402 had merged before this merge. `compare.go` compared fresh CI with local
observations using exact JSON numbers: manifest, original package source image,
caller cases, each candidate and rejection, native traces/fault operands,
selected source/driver/plan, model metadata and weights, choices, predictions,
and final semantic counts. Raw process and timing observations remain separate.

The fresh package loop used five rounds and 14 attempts; the original boundary
counterexample was retained and consumed unchanged. Final saved holdout was 4/4
with no new inference. Fresh mixed model construction used 41 attempts and 4/4.
CI also recounted the published eight-round/105-attempt model loop. That retained
loop and this fresh single construction are separate observations.
