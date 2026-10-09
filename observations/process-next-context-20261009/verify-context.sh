#!/bin/bash
set -euo pipefail
root=/tmp/gooo-process-diagnostic-20261009.w8sZj9
repo=/Users/alice/meta-go/research/ecosystem/gooo-ecosystem-workbench
compiler=/tmp/gooo-release-0619-20261009.08J0BJ/gooo-candidate
model="$repo/models/graph-chooser-20261008/all-data-demonstration/qat_ternary/model.json"
original=/tmp/gooo-native-phase-20261009.qACsel/secondary-windows/failure.json
test "$(git -C "$repo" rev-parse HEAD)" = 829a3411c9a3f107699c435011fa3ef9548e8302
test -z "$(git -C "$repo" status --porcelain)"
mkdir "$root/context-dogfood"
shasum -a 256 "$model" "$compiler" "$root/workbench-context" "$original" > "$root/context-dogfood/before.sha256"
for mode in fixed model; do
  args=(diagnose --compiler "$compiler" --input "$original" --out "$root/context-dogfood/$mode")
  if [ "$mode" = model ]; then args+=(--model "$model"); fi
  /usr/bin/time -l "$root/workbench-context" "${args[@]}" > "$root/context-dogfood/$mode.json" 2> "$root/context-dogfood/$mode.time.txt"
  jq -e '.decision=="OBSERVED" and .schema=="gooo/ecosystem-process-diagnosis/v1" and .observation.named_total==0 and .observation.named_passed==0 and .observation.selection_fields_passed==6 and .observation.selection_fields_total==6 and .observation.saved_replay_verified and ([.processes[].advice.code]|all(.=="deadline-during-start")) and ([.processes[].advice.action]|all(.=="inspect-start-and-parent-budget"))' "$root/context-dogfood/$mode.json"
  jq -S '{input_sha256,processes}' "$root/context-dogfood/$mode.json" > "$root/context-dogfood/$mode-facts.json"
  cmp "$original" "$root/context-dogfood/$mode/captured-input.json"
  jq -e '.decision=="OBSERVED" and .result.replay.model_calls==0 and .result.runtime.finite_total==0 and .result.runtime.finite_passed==0 and .replayed_from_sha256!=""' "$root/context-dogfood/$mode/replay.json"
done
cmp "$root/context-dogfood/fixed-facts.json" "$root/context-dogfood/model-facts.json"
jq -e '.observation.generation_model_calls==0' "$root/context-dogfood/fixed.json"
jq -e '.observation.generation_model_calls==1' "$root/context-dogfood/model.json"
shasum -a 256 "$model" "$compiler" "$root/workbench-context" "$original" > "$root/context-dogfood/after.sha256"
cmp "$root/context-dogfood/before.sha256" "$root/context-dogfood/after.sha256"
printf '%s\n' 'PASS original failed Windows JSON preserved, fixed/model advice equal, authored selection 6/6, actual unlabelled 0/0, generation calls 0/1 and saved replay calls 0.'
