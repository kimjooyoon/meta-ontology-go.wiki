# Gooo standard library source release and user-facing command

Date: 2026-10-08. Public release:
[v0.1.0-experimental](https://github.com/kimjooyoon/gooo-standard-library/releases/tag/v0.1.0-experimental).
Exact source: `27c0f6a0610f44fccd76758640933e1a8b0b99f8`.

[CI 37767752935](https://github.com/kimjooyoon/gooo-standard-library/actions/runs/37767752935)
passed including observer race/static checks, Gooo source checks, all library and
consumer runs, and the short preview command in fixed/model modes with saved reuse
on a different input. Gooo functions, selection cases, evaluation cases and weights
remain unchanged from the original frozen library experiment.

Original artifact: 11546770456, `library-native-observations`.
SHA-256: `97b7d5a950a04df01c2d3a6052856d7a6b74f2d64bc4399f6abe7c768483530b`.
The downloaded ZIP's actual bytes matched that published digest.

`platform-comparison.txt` retains comparison of all 25 run summaries and 52 raw
receipts with the final local observation: delivered inputs, actual/expected
values, finite counts, generated-code hashes and saved-replay flags agree.
There are 17 named functions and one consumer under four budgets and two modes;
these repeats are not independent programs. Timings and platform binary hashes
are outside this equality comparison.

The extracted CLI records were also checked directly:

- Fixed and model construction on `("한글 예제",20)` returned
  `{available:true,title:"한글 예제",bytes:13}`.
- Reuse of the model-built program on `("",1)` returned
  `{available:false,title:"untitled",bytes:1}`.
- All three are `OBSERVED` input-only runs with 0/0 correctness expectations and
  zero runtime inference. The saved replay explicitly reports zero new model calls.

The repository retains the frozen plan, first local failures and corrections,
all partial results, the first Linux artifact and the exact-number comparison
program. This page retains the later source-bound run, original artifact and
release metadata. No compiler binary or model weight is duplicated in this archive.
The compiler is published Gooo 0.6.10-dev from `eb0dc470`; the model is the previous
Workbench graph QAT bundle, with no training for this example.

`SHA256SUMS` covers this record and retained files. The source release contains no
separate native executable; its Go connection command is run from the source.
