## Changes

Connect `construct --assembly <retained-directory>` to the existing bounded Gooo joint construction loop.
The command snapshots and replays the original assembly, converts source-owned record cases to caller rows without changing values, and lets the existing Gooo feedback rule select complete original counterexamples.
The source, expectations, original observations and exact int64 values remain inspectable. New rounds restart; omitted models use the deterministic order and do not inherit the old model.

Prepared feedback and actual consumption are separate records. Failure retains both wrapper and loop progress. Complete results use the saved program for optional final evaluation.
Scope: one root record activity without prepared helpers. Current `body-compose` requires caller expectations; input-only execution attempts and their errors are retained in the publication.

## Evidence

- Preplanned fixture: `examples/assembly-feedback/PLAN.md`.
- Fixed origin: caller fields 2/6; source fields 3/3. Two original counterexamples -> four fresh rounds, 15 program attempts, final separate inputs 2/2 outputs and 6/6 fields.
- Own graph QAT origin: caller fields 4/6; source fields 3/3; one generation prediction. Omitting a model in continuation -> 15 attempts, zero new model calls. Explicit same model -> 13 attempts, four generation predictions. Final separate inputs 6/6 fields in both paths.
- Native policy, saved replay and final evaluation use zero fresh inference. Adaptive inputs influence selection; model-training exposure is unknown. One program family with fixed wording and candidate layout.
- TDD missing-entry failure, two input-only format errors, native originals and local full race output retained under `publication/assembly-feedback-20261009`.
- Local `GOOO_COMPILER` points to installed public compiler d3b44fc6 / 0.6.22 / Go1.27.2. Fresh `go test -race -count=1 ./...` passed; root package 252.893s, CLI 2.157s. Go vet and format passed.
- Existing full PR workflow remains pinned to d3b44fc6; new native steps independently execute fixed, model-origin/deterministic and explicit-model paths and retain their outputs.

## Research and scope

Read HN, GeekNews and GitHub Trending, then primary project sources for composable skills, task context, deterministic/model responsibilities, and retained command results. Documentation records the selected ideas and their scope. No external package or new model is installed.

Review-cap exception: 1,296 insertions include a 432-line finite observation and its compressed originals, preplanned source/cases, source snapshot transport, the adapter, and native/error regression checks in one feature. The adapter function spans the replay-to-feedback boundary; splitting the feature would leave an unusable intermediate entry point. Compiler kernel and review/protection settings are unchanged.

Candidate: 33b662894e789d0cd53dda5dca8c5f9a4dc1a00d.
Base: 382899409e6b31698adaab92d167e2f3ffd74eca.
PR body is frozen at creation. Merge follows this candidate's original full PR CI.

