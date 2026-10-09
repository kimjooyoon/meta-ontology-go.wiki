# Own small decision model: native choices and counterexample feedback

Fresh accepted compiler366 (`0.6.24-dev`, Go1.27.2) with unchanged own QAT
per-choice weights from public workbench PR57/main0aa. The original trainer
producer remains c2cde2d1be126c758382c3769563eef1f45e86bb.

The original frozen plan, source, cases, preflight and exact native outputs are
retained. Three actual model calls total35,292ns. Fixed construction uses2
program attempts and separate3/3; model construction uses1 and separate2/3.
Its saved replay retains2/3 with0 new calls. Original-5 produces-10 instead of0;
high model confidence does not establish finite behavior.

A subsequent plan copies that original mismatch into a new construction case
file. The consumed counterexample is not counted as new holdout. Gooo's
deterministic construction then uses2 attempts, new five-input evaluation5/5,
saved5/5 and0 new model calls. The initial model observation stays2/3.

Numbers above2^53 were verified with Go json.Number/RawMessage strings.
Helpers are retained separately; their read-only corrected verification logs
are included, together with the initial helper's incomparable-map failure.
These verifiers consume the original runs; they do not regenerate programs.

Fixed command wall1.99s/model0.84s, each around87MB maximum process RSS.
Order/cache effects mean these are not a causal speedup comparison. Model
tensors12,896B+8 scale bytes and scratch1,248B/worker have their own scope.
Host CPU utilization and broad natural-language/general-program accuracy are
unmeasured. No weights were trained or changed in this native observation.

Gzip streams were created without timestamps and decompressed byte-compared
against each original. FILES.sha256 binds the published files.
