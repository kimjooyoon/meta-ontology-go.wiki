# Workbench origin input audit integration

PR [22](https://github.com/kimjooyoon/gooo-ecosystem-workbench/pull/22) was merged
at `2026-10-08T06:14:37Z`, main `d7a628fabec94022e80fd6fcdf9b3580a3388b98`.
The tested head was `f3f081fe95832cc950d324c701b7b875ddcb0241`.
PR run [37736273971](https://github.com/kimjooyoon/gooo-ecosystem-workbench/actions/runs/37736273971)
and push run [37736268445](https://github.com/kimjooyoon/gooo-ecosystem-workbench/actions/runs/37736268445)
both completed successfully. The fresh PR was open, clean and mergeable; normal
squash merge used the exact expected head SHA.

The PR-run artifact `gooo-ecosystem-observations`, ID `11532410012`, was downloaded
and its ZIP SHA256 matched GitHub's digest:
`a37c0371c9c3358a7910562ec02eaceecaf524cc03fd519163749ee354c217bc`.
The three JSON observations here are original members of that ZIP. The complete
ZIP is not duplicated in this wiki.

The origin audit's input hash, groups and Gooo policy equal the published macOS
observation. It reports one source family, eight arrangements, four complete
feature arrays and a supplied-label compatible bound of 4/8. The compiled Gooo
assessment replays with zero model calls. Its producer source is the pinned
0.6.8 compiler `86b182da4543efa24ea5bcb504e7b13ea1449c39`.

The expression audit retains eight v1 model predictions with 1/8 supplied labels
accepted. Both model hashes match the unchanged published compact model.
No v2 model inference or training was performed. The source-origin contexts
remain the earlier compiler `246fdf5b` observation, separate from the compiler
used to execute the assessment.
