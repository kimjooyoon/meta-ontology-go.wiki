# Compiler package construction CI

PR 1402 merged into dev `138bd5abab7963508d0d841673819ba54c9b3b86` after canonical
run 37856979582 passed at source `e6a22ba3329c4511ce53296b65b42dc79dbad263`.
The original proof archive is retained byte for byte. Its digest agrees with
artifact metadata; six canonical jobs and provenance were verified before merge.
The merged source tree equals the tested tree.

The first generic merge helper stopped because GitHub's aggregate status was
UNSTABLE. The sole optional failure was the govulncheck SARIF upload: duplicate
stack entries made the report invalid. `premerge.json` and the initial false
verification result remain. `premerge-optional-upload.json` records the later
inspection, and `optional-upload-observation.txt` explains the normal dev merge
under the existing six-check policy. No protection rule or required check was
changed. Main promotion requires its separate exact-source authorization.
