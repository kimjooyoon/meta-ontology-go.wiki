# Source-derived package metadata integration

[PR 1381](https://github.com/kimjooyoon/meta-ontology-go/pull/1381) merged into dev
on 2026-10-08. Checked source: `2183406562a9f1b9e093c2ec0ebe6c875ee90bfa`.
Merged source: `d3552fa2ccee215ff03c98de25263ab698d0a80f`.
Both have tree `104a0474197d9f0e6a2d07c51e340de95f5e1cf0`.

The exact [CI run 37770252804](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/37770252804)
and its six canonical jobs completed successfully. Proof artifact 11548163554
from attempt 1 has SHA-256
`2c799e3a36ffd5f7e73210dedb16abb6dedcedc410573a1c3c58911adeee18f4`.
The downloaded ZIP matched that digest. The repository verifier accepted its
PASS proof and receipt using `--require-pass`. The live PR was OPEN, non-draft,
MERGEABLE and CLEAN at the exact checked head before the normal expected-head
squash merge. Raw records and the original proof ZIP are retained here.

PR readiness [37770252601](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/37770252601)
also succeeded on four native platforms. The small eligibility ZIP is retained;
its digest is `cc89db9ab88ccabb115860a47a15fd0743b27eecbcab4bcb7666069d126891fd`.
Large platform archives were not duplicated locally.

The [frozen compiler regression](https://github.com/kimjooyoon/meta-ontology-go/tree/2183406562a9f1b9e093c2ec0ebe6c875ee90bfa/docs/research/source-package-metadata-20261008)
contains the public standard-library consumer, unchanged own graph model and
exact normalized-graph, generated-program and native-value comparisons. It is
an existing-program regression with ten evaluation inputs, not a new training
or transfer experiment.

At this integration, the installed public binary remains 0.6.10-dev. Source-derived
workspace metadata is in dev; 0.6.11 release preparation is separate ongoing work.
