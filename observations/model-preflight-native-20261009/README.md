# Source/model preflight linked to native assembly and replay

Clean compiler source `936c7d8e06ca162b0c490a831bfa23bc0a2bf9ad`,
[PR 1422](https://github.com/kimjooyoon/meta-ontology-go/pull/1422).
Go 1.27.2, SDK v0.2.26-experimental. This subsequent development source reports
version 0.6.21-dev; it is distinct from the public tag's source d4d0966f.
PR CI and four-platform readiness are running at the time this bundle was prepared.

Two original Korean/English previews report READY_FOR_RANKING, explicit prediction/test
counters 0/0, verified metadata/weights and source input graph. Eight original native
reports cover fixed/model construction and saved replay. Model input digests agree
between preflight, actual assembly and saved assembly receipt. The model is used
once during construction; runtime/saved replay creates no new model calls.
Authored field checks are 12/12, other four native inputs 4/4, first model proposal
7/12. The selected Go digest is the same for fixed/model and Korean/English.

The native profile's TDD red reproduces missing retained preflight. The green
profile passes, including original output retention. The final clean binary's native
profile passes in 6.112s. Final affected race passes: CLI 136.121s, release profile
7.914s, bodycodegen reuses the same unchanged code's race result. Affected vet passes.
Regression tests reject changed model/source/ABI, field identity, input text/digest,
nonzero or absent counters and premature plan/value-flow exposure.

The first manual observation script completed all two previews and eight native
reports, then requested the nonexistent singular `help model` topic. Its original
nonzero exit and output are retained in verification.log/.exit. The documented
plural `help models` succeeded, recorded separately in models-help.txt/.exit.
`body-context --help` and `body-compose --help` also executed successfully.
The successful native profile and the manual guide error remain distinct observations.

The development release profile now retains ten scalar reports per platform,
without changing the 26-case release corpus. Original preflight fixture bytes
used by unit tests come from the prior integrated clean compiler 7e344de1;
its source and context are unchanged. No model training/download was performed.
The original source2392641d observations remain in the separate model-preflight-20261009 bundle.
These finite examples verify compatibility and execution, with unknown training exposure.

## Follow-up

Original source936 native readiness37913109746 subsequently passed all four
platforms and eligibility7/7; the original ZIP/API verification is retained in
../model-preflight-corrected-20261009/original-native . Its canonical gofmt job
failed the separate Go-modernizer fixed-point step on one test-helper line.
The original source, PR1422body and observations remain unchanged. A normal
corrected source855 and newPR1423 are documented in the follow-up bundle;
that source requires its own CI and native evidence.
