# Four native Gooo 0.6.9 candidate observations

PR #1376, clean source `e0d046503939883330eb37f998a2e0e8fc5154e5`.
Readiness run [37743397940](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/37743397940).
All four native platform jobs, aggregate and eligibility completed successfully.
`eligibility.json` closes all seven cells: four platform receipts, 26/26 release
cases and 39/39 meta indicators. The eligibility archive (artifact 11534992672)
matched SHA256 `00eda087603940f68f8bf0588f75013706ba9aefbcb0798a2cb0a3ef37681af1`.
`run.json` retains the completed workflow identity. This PR run verifies a
candidate; publication requires a later successful push-to-dev run at its exact
merged source identity.

The downloaded artifact ZIP digests matched the GitHub digests in `artifacts.json`.
Only JSON observations were retained; the temporary archive downloads were deleted.

| Platform | Division construct/replay | Retry construct/replay | Filename construct/replay |
| --- | --- | --- | --- |
| Linux amd64 | 8/8, 8/8 | 12/12, 12/12 | 12/12, 12/12 |
| Windows amd64 | 8/8, 8/8 | 12/12, 12/12 | 12/12, 12/12 |
| macOS amd64 | 8/8, 8/8 | 12/12, 12/12 | 12/12, 12/12 |
| macOS arm64 | 8/8, 8/8 | 12/12, 12/12 | 12/12, 12/12 |

The Go recount checks the actual and expected JSON values, every recorded field
flag, per-run counts, runtime/projection replay flags and generated-code identity.
All 24 observations have zero runtime model calls. The release witness also
requires equal selected-program digests between construction and saved replay.
These native expectations remain separate from source selection cases, fields
and the 26 structural release cases.

Each platform's source-only v3 graph export had 115 nodes. Original-source and
encoded-context digests were identical across all four platforms; prediction and
candidate-evaluation counts were zero. The witness decoded/projected each export
with SDK v0.2.26-experimental. See `graph-comparison.json` and the four raw exports.
No trained v3 model was executed by this witness.

Each platform receipt binds the exact candidate source, Go 1.27.1, native target,
two equal binary builds, two equal archives and zero repository writes. The
receipts describe their own target; cross-platform binaries need not be equal.

Recount with Go 1.27.1 from this directory:

```sh
go run observe-composition.go */*-construct.json */*-replay.json
```

`sha256.json` binds the retained files. Model-assisted local execution and a
one-attempt partial result are recorded separately in `release-069-local-20261008`.
