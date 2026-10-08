# Gooo 0.6.10 development integration

[PR 1379](https://github.com/kimjooyoon/meta-ontology-go/pull/1379) was merged
on 2026-10-08 after all six canonical jobs and the full
[PR CI run 37759864818](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/37759864818)
completed successfully.

Checked source: `63a39565213e2293468dc354bcc26f022657e78a`.
Merged dev: `eb0dc4704705147f9ba944db3df2ba5e3225cbff`.
Both have tree `2c3e4743222dd5f6e32747824e542788c5ff6193`.

The exact run-attempt proof ZIP (artifact 11543245808) was downloaded and its
SHA-256 matched `52ed033cd099b6f2559c05475cb3c5ac04a031ac4a8cfede7e192c4cedabe187`.
The repository's `go run ./scripts/ci-proof --verify ... --governance
.github/ci-governance.json --receipt ... --require-pass` exited successfully.
The live PR was rechecked before the normal expected-head squash merge.
The original proof, append-only receipt and merge observations are retained here.

Fresh merged-dev readiness is
[run 37762608339](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/37762608339).
Main promotion is [PR 1380](https://github.com/kimjooyoon/meta-ontology-go/pull/1380),
snapshot `578731ba3aa235674623a5f3fd7da19843eaf855`. Its exact dev tree and sole
parent, then-current main `d96c72a7e75445d0ccdca8ee825470e6d28ca4be`, are recorded
in `main-snapshot.txt`. It requires its own PR-bound checks before merging.

At this observation, promotion and publication remain pending; the installed
public compiler is still 0.6.9-dev. Candidate platform tests and a dev merge are
recorded separately from published downloads and local installation.

Later update: publication, installation, main promotion and Workbench adoption
completed. See [the subsequent completion record](../release-0610-completed-20261008/README.md).
