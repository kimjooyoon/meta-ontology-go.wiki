#!/bin/sh
set -eu
root=/tmp/gooo-release-0618-20261009.EGtK76
evidence="$root/published-dogfood"
compiler=/Users/alice/.local/bin/gooo
prior=/tmp/gooo-package-construction-20261009.CY65Ss/go1272/published-dogfood
fixture=examples/package-caller-construction
model=/Users/alice/meta-go/research/ecosystem/gooo-ecosystem-workbench/models/graph-chooser-20261008/all-data-demonstration/qat_ternary/model.json
test "$(git rev-parse HEAD)" = 13d576efb191cd74a03c2c19c1b48fe488db58e7
test -z "$(git status --porcelain)"
mkdir "$evidence"
"$compiler" version --build --json > "$evidence/build.json"
jq -e '.version=="0.6.18-dev" and .compiler_source_sha=="13d576efb191cd74a03c2c19c1b48fe488db58e7" and .go_version=="go1.27.2" and .native_go_required=="go1.27.2" and .source_status=="CLEAN_VCS" and .decision_runtime.version=="v0.2.26-experimental"' "$evidence/build.json"
cp "$root/final-candidate/compare.go" "$evidence/compare.go"
shasum -a 256 "$compiler" "$model" "$fixture"/*.json "$fixture"/*.fixture > "$evidence/source-before.sha256"
/usr/bin/time -lp "$compiler" package construct --json --construction-cases "$fixture/mixed-construction-cases.json" --inputs "$fixture/inputs.json" --attempts 48 "$fixture/mixed.workspace.json" > "$evidence/fixed.json" 2> "$evidence/fixed-time.txt"
/usr/bin/time -lp "$compiler" package construct --json --construction-cases "$fixture/mixed-construction-cases.json" --inputs "$fixture/inputs.json" --attempts 48 --model "$model" "$fixture/mixed.workspace.json" > "$evidence/model.json" 2> "$evidence/model-time.txt"
/usr/bin/time -lp "$compiler" package construct --json --receipt "$prior/model.json" --inputs "$fixture/inputs.json" "$fixture/mixed.workspace.json" > "$evidence/compatibility.json" 2> "$evidence/compatibility-time.txt"
/usr/bin/time -lp "$compiler" package construct --json --receipt "$evidence/model.json" --inputs "$fixture/inputs.json" "$fixture/mixed.workspace.json" > "$evidence/replay.json" 2> "$evidence/replay-time.txt"
/usr/bin/time -lp "$compiler" package construct --json --receipt "$evidence/replay.json" --cases "$fixture/mixed-evaluation-cases.json" "$fixture/mixed.workspace.json" > "$evidence/scored.json" 2> "$evidence/scored-time.txt"
go run "$evidence/compare.go" "$prior/fixed.json" "$prior/model.json" "$evidence/fixed.json" "$evidence/model.json" "$evidence/compatibility.json" "$evidence/replay.json" "$evidence/scored.json" "$fixture/inputs.json" > "$evidence/comparison.txt"
"$compiler" package construct --receipt "$evidence/model.json" --inputs "$fixture/inputs.json" "$fixture/mixed.workspace.json" > "$evidence/actual.jsonl" 2> "$evidence/actual.stderr"
shasum -a 256 "$compiler" "$model" "$fixture"/*.json "$fixture"/*.fixture > "$evidence/source-after.sha256"
cmp "$evidence/source-before.sha256" "$evidence/source-after.sha256"
cat "$evidence/comparison.txt" "$evidence/actual.jsonl"
