# Rejected fill construction: public CI evidence

Workbench PR 38 was tested at `53d92511dd22b8f0f669627c1d435263b8a0d941`
and normally squash-merged to `a4ee93693916e00591fc7222e1881762a393400c`.
The file trees match. Its pinned compiler is clean
`a6eac63de3ee602faec8788f503a2b2975bbe17b`, Go 1.27.1.

Public PR CI: https://github.com/kimjooyoon/gooo-ecosystem-workbench/actions/runs/37830672630

The original artifact 11573192841 (10,261,894 bytes) was downloaded and verified
against GitHub's digest:
`sha256:3e4900a4847255680ea88a134120af0cfee5912af6d0d9313ea099b6f99dac9b`.
The archive here retains only this experiment's original CI files, compiler build
identity and the six-run recount. Its own digest is in `FILES.sha256`.

The actual Gooo loop has five rounds and thirteen attempts: five rejected
combinations and eight combinations that reached native execution. Every executable
combination is independently run twice by the compiler; the combination count is
not a count of child processes. Repeated attempts in later rounds remain counted.
The original source and boundary counterexample were preserved. Final separate
evaluation was 4/4 with zero new inference during replay. Exact final delivery
traces, including large integers, and selected source match the local macOS run.

`verify-workbench.go` was run from the workbench repository at the tested tree,
passing the extracted CI directory and retained local experiment directory as its
two arguments. It imports the workbench reader and additionally compares original
cases and exact values using `json.Number`. `workbench-ci-verification.txt` records
the result. Earlier compiler full CI and release state remain documented separately
in Current-Status; this workbench evidence does not assert a new binary release.
