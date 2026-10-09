# Typed graph workbench — normal merge and actual installed use

Workbench PR56 normally merged to main `8302cd7b348c6846c3656be9ef16b68863d87bbe`.
The sole parent is `06445a4ff7d3577f08810a312c5e6159e3515157`; its tree equals
tested candidate `094b4b5980f2dfba002248f7008252d72244f2bb`.
The PR body stayed byte-identical after creation.

Original PR CI37986200401 (suite102926810426) and push CI37986105459
(suite102926543262) both completed SUCCESS at exact094, attempt1. CI uses the
immutable public0.6.23 compiler2b and portable original native v7 fixture tests.
Positive native typed reconstruction was additionally executed locally with the
development compiler. The public compiler's precise legacy diagnostic is retained.

Clean accepted83 was built with Go1.27.2 and installed as gooo-workbench, SHA256
`7b930d0e07d45bde3616f4907b5738f4a89b1964439bce61e82b653976525da8`.
The installed typed development compiler is clean accepted035. A fresh model
origin used the existing own-QAT weights and matched0/1 caller outputs; the
installed workbench replayed it and consumed its unchanged failure row. Five
fixed follow-up rounds used25 program attempts, selected local2/2 and consumed
caller1/1, then matched3/3 other final inputs with zero new final predictions.
The final runtime producer is exact035. Outer follow-up CLI wall17.92s and peak
resident bytes88,735,744 are original resource-tool observations, not model
inference latency or host CPU utilization. Training exposure is unknown.

Fresh accepted83 push CI37987133986 is still running separately. Compiler035
accepted push CI37986161996 is also running; readiness37986162373 completed
SUCCESS. Earlier producerf397/compiler34 observations remain unchanged.
No new public compiler tag, model upload, agent or worktree was created.

Gzip payloads were compared with original bytes. FILES.sha256 binds them.

## Accepted-source original run — final observation

The original watch completed normally with exit0. Accepted83 push CI37987133986,
attempt1, check suite102929420179 completed SUCCESS; native-examples succeeded.
Compiler035 push CI37986161996 also completed SUCCESS at attempt1, suite
102926697424. Original final metadata, job statuses and watch bytes are appended.
The earlier in-progress observation remains dated history. No run was cancelled,
restarted, rerun or replaced.
