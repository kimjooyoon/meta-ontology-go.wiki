# Bound assembly feedback accepted and installed

2026-10-09. Workbench PR53, corrected head
b6b61c2a26207069f73c7e1a44d957a5fe391233. Normal expected-head squash produced
main 7d64f52905e16d150baaa9c685c0ad5740a860a6, the same tested tree with sole
parent 83cbe4493c7791a1313bdecfeecac75aefc6aa93. No reset, rebase or force push.

## Original CI and description

Original full PR run [37942229769](https://github.com/kimjooyoon/gooo-ecosystem-workbench/actions/runs/37942229769),
attempt1, SUCCESS. Job113859257817: all38 steps SUCCESS, including native race
tests and the explicit bound-consumer CLI route. Push run37942222491 attempt1
also SUCCESS. No cancellation/restart. The earlier f325098 run37940748914 also
succeeded before the single-argument plan distinction was found and corrected.

final-ci-run.json, final-ci-jobs.json and final-push-run.json are actual API
responses. final-pr-rollup.json records both successful checks before merge.
pr-before-merge.json retains the unchanged original description, compared to the
first frozen API capture before merging. pr-merged.json and accepted-commit.txt
record acceptance. The description was not edited.

The original completed job log was read once as raw bytes from GitHub:

- Plain bytes: 1559398; SHA256 e3b8feaa635617d9d1c358b12ed63abccebffb1490113beab0335e60fdad817c.
- final-ci-job.log.gz: 249980 bytes; SHA256 78971a5d336e11184fa8383d13f9ed35e98abdd1915f1beaaf6079efdd768b09.
- gzip uses no timestamp; decompress to recover the original bytes.

final-ci-artifacts.json records artifact11623235708, 13920946 bytes, digest
7d83986cbae78331c912425839ace98da6b9ed60afba1e84a5139af7f31d4374.
The artifact ZIP was not downloaded locally.

## Clean installation and actual execution

Clean main7d64f529 was built with Go1.27.2 and GOWORK=off, then atomically installed
and byte-compared. installed-build.txt projects the actual Go build metadata,
normalizing only the temporary binary path. vcs.modified=false and the accepted
source revision are present. Installed SHA256:
adf0cfb5d465868e5f7b0b65c0f0e438d8c2b9e3d4e2b9de8b4991182a264249.

installed-help.stderr includes --assembly-activity. Actual installed-origin.json
records the own-model route, original prediction1, partial fields4/6 and verified
native saved replay. installed-next.json records omitted new model, consumed
original counterexample, four fresh rounds and fifteen repeated program attempts.
Every round's initial record assembly reported zero model calls. Final fields6/6,
two root tuples outside construction, zero new final inference. This repeats the
same supplied small graph; training exposure unknown.

The CLI reports have no local absolute paths and preserve their actual bytes.
Source/case fixtures and the earlier four-route projection are in the
[public workbench commit](https://github.com/kimjooyoon/gooo-ecosystem-workbench/tree/7d64f52905e16d150baaa9c685c0ad5740a860a6/publication/assembly-graph-feedback-20261009).
Only the two owned temporary build binaries were deleted after installation;
the installed executable and raw local observations remain.
