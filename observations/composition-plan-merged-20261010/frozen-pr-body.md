## What changes

- Add native `InspectComposition` and `gooo body-plan` using the existing composition graph planner. Export exact source/contract digests, stable IDs, root input keys, bind edges and called-body assembly prerequisites without model loading, candidate tests, Go builds or execution.
- Provide readable output, `--json`, and an exclusive `--inputs-template` mode. The template uses the existing input-only schema, includes caller roots, omits bound ports and absent optional fields, and has no expected outputs.
- Preserve single-input activity keys, multiple-input port keys, scalar aliases, record layouts, prepared-helper order and body/source-case separation. Structural inspection does not certify body types or model compatibility.
- Document current development availability and publish scoped actual observations from five existing fixtures, with own-model construction followed by inference-free saved replay.

## Evidence

- TDD initially failed on the missing entry points; the retained red log precedes implementation.
- Focused race tests passed: bodyexecution 4.333s, CLI 4.261s. They cover partial binds/additional roots, nested called assemblies and deduplication, record presence, Korean scalar names, multiple source-fill/search assemblies, invalid entries/cycles/contexts, template bounds and exclusive flags. Inspection also succeeds with no executable on PATH.
- Final `go vet ./...`, changed-file gofmt and diff checks passed. `go run ./cmd/gooo check examples/billing/main.gooo` passed.
- Actual local plan → input-only generation → scored saved replay for five profiles. Every exported plan equals the native generation plan. Input-only calls retain correctness 0/0. Scored replay: joins 49/49, own-model record 4/4, source search 15/15, source fill 15/15, called budget helper 1/4. The last finite failure is retained. Own model initial calls=1; every replay new calls=0. No new weights, dependencies or training.
- Full local `go test ./...` was executed and FAILED. It contains unchanged macOS namespace/path assertions, multiple native child WAIT timeouts under parallel package execution, and unsupported baseline cases; it is not claimed green. An isolated native record execution passed in 1.263s. A separate original run of the complete bodyexecution and CLI packages in package sequence is in progress at PR creation; its terminal result will be retained without cancelling/restarting it. The original PR CI on Linux must supply all six canonical results before merge.

## Scope and research

Public v0.6.22 binaries retain their existing commands. This additive development command prepares metadata for a later multi-assembly saved-feedback consumer; the workbench does not yet consume it. Existing source-local and caller correctness checks remain separate, and templates are editable placeholders.

HN/GeekNews pointers were followed to primary Meadows, Dan Cohen's Zotero retrospective and tinyjs sources. The design inference is to expose an inspectable compiler graph and shorten the existing first-run path. No external implementation was imported or executed; current Trending rank was unavailable. See `docs/research/composition-plan-usability-20261009.md`.

## Soft review-cap exception

This is 12 files, 946 added/1 removed lines: 243 observation-data lines, 243 test lines, 149 guide/research prose lines, plus the small additive native/CLI API and help links. The total exceeds the 400-line soft cap so the implemented entry point, native comparison tests, usable examples and honest evidence remain in one reviewable change. Inspection and readable-output routines also exceed 40 nonblank lines; keeping graph roots, preparation order and explicit counters together makes the boundary inspectable. Long source-backed table rows are documentation formatting exceptions. No protected kernel or six-check policy files change.

