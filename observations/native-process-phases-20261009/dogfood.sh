#!/bin/bash
set -euo pipefail
obs=/tmp/gooo-native-phase-20261009.qACsel
compiler="$obs/gooo-candidate"
repo=/Users/alice/meta-go/meta-ontology-go
workbench=/Users/alice/meta-go/research/ecosystem/gooo-ecosystem-workbench
model="$workbench/models/graph-chooser-20261008/all-data-demonstration/qat_ternary/model.json"
prior=/tmp/gooo-api-diff-20261009.jxKsvq/dogfood
cd "$repo"
test "$(git rev-parse HEAD)" = aa79dc9462365d2049da5294e8a0917ad2257fee
test -z "$(git status --porcelain)"
mkdir "$obs/dogfood"
cp "$workbench/recipes/api-changes.gooo" "$obs/dogfood/api-changes.gooo"
cp "$prior/model/gooo.workspace.json" "$obs/dogfood/gooo.workspace.json"
cp "$prior/model/inputs-000.json" "$obs/dogfood/inputs.json"
cmp "$obs/dogfood/api-changes.gooo" "$prior/model/api-changes.gooo"
shasum -a 256 "$model" "$compiler" "$obs/dogfood/api-changes.gooo" "$obs/dogfood/inputs.json" > "$obs/dogfood/before.sha256"
for mode in fixed model; do
  args=(package execute --json --inputs "$obs/dogfood/inputs.json")
  if [ "$mode" = model ]; then args+=(--assembly-model "$model"); fi
  /usr/bin/time -l "$compiler" "${args[@]}" "$obs/dogfood/gooo.workspace.json" > "$obs/dogfood/$mode.json" 2> "$obs/dogfood/$mode.time.txt"
done
"$compiler" package replay --json --inputs "$obs/dogfood/inputs.json" --receipt "$obs/dogfood/model.json" "$obs/dogfood/gooo.workspace.json" > "$obs/dogfood/replay.json"
for mode in fixed model replay; do
  jq -e '.decision=="OBSERVED" and .result.runtime.finite_total==0 and .result.runtime.finite_passed==0 and .result.runtime.model_calls==0 and .result.runtime.runtime_replayed' "$obs/dogfood/$mode.json"
  jq -e '[..|objects|select(has("wall_ns") and .timing!=null)] | length>=4 and all(.timing.start_ns>=0 and .timing.wait_ns>=0 and .timing.start_ns+.timing.wait_ns==.wall_ns and .timing.context_at_start_return=="ACTIVE")' "$obs/dogfood/$mode.json"
  jq -S '[.result.runtime.traces[].deliveries[].actual]' "$obs/dogfood/$mode.json" > "$obs/dogfood/$mode-values.json"
  cmp "$obs/dogfood/fixed-values.json" "$obs/dogfood/$mode-values.json"
done
jq -S '[.result.runtime.traces[].deliveries[].actual]' "$prior/model/execution.json" > "$obs/dogfood/previous-values.json"
cmp "$obs/dogfood/model-values.json" "$obs/dogfood/previous-values.json"
jq -e '.result.composition.steps[0].generation.report.record_assembly | .model_calls==1 and .fields_passed==51 and .fields_total==51' "$obs/dogfood/model.json"
jq -e '.result.composition.steps[0].generation.report.record_assembly.model_calls==0' "$obs/dogfood/fixed.json"
jq -e '.result.replay.model_calls==0 and .replayed_from_sha256!=""' "$obs/dogfood/replay.json"
shasum -a 256 "$model" "$compiler" "$obs/dogfood/api-changes.gooo" "$obs/dogfood/inputs.json" > "$obs/dogfood/after.sha256"
cmp "$obs/dogfood/before.sha256" "$obs/dogfood/after.sha256"
test -z "$(git status --porcelain)"
printf '%s\n' 'PASS unchanged actual classifications, 51/51 policy selection, fresh host phases, saved zero-inference replay and source/model/binary identities.'
