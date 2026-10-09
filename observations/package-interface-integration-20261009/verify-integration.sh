#!/bin/bash
set -euo pipefail
expected=$1
root=/tmp/gooo-interface-integration-20261009.fOdXdR
compiler_repo=/Users/alice/meta-go/meta-ontology-go
workbench=/Users/alice/meta-go/research/ecosystem/gooo-ecosystem-workbench
compiler="$root/gooo-candidate"
model="$workbench/models/graph-chooser-20261008/all-data-demonstration/qat_ternary/model.json"
test "$(git -C "$compiler_repo" rev-parse HEAD)" = "$expected"
test -z "$(git -C "$compiler_repo" status --porcelain)"
test "$(git -C "$workbench" rev-parse HEAD)" = fd53420e3851c46870f846086bc152418f936d4b
test -z "$(git -C "$workbench" status --porcelain)"
go -C "$compiler_repo" build -trimpath -o "$compiler" ./cmd/gooo
"$compiler" version --build --json > "$root/build.json"
jq -e --arg sha "$expected" '.go_version=="go1.27.2" and .native_go_required=="go1.27.2" and .compiler_source_sha==$sha and .vcs_modified=="false" and .source_status=="CLEAN_VCS"' "$root/build.json"
go -C "$workbench" build -trimpath -o "$root/workbench" ./cmd/workbench
go version -m "$root/workbench" > "$root/workbench-build.txt"
mkdir "$root/dogfood"
cd "$workbench"
shasum -a 256 "$model" "$compiler" "$root/workbench" recipes/api-changes.gooo examples/api-evolution/{before,after}/* > "$root/dogfood/before.sha256"
for mode in fixed model; do
  args=(api-diff --compiler "$compiler" --before examples/api-evolution/before/gooo.workspace.json --after examples/api-evolution/after/gooo.workspace.json --out "$root/dogfood/$mode")
  if [ "$mode" = model ]; then args+=(--model "$model"); fi
  /usr/bin/time -l "$root/workbench" "${args[@]}" > "$root/dogfood/$mode.json" 2> "$root/dogfood/$mode.time.txt"
  jq -e '.decision=="OBSERVED" and .change_count==3 and .classified_changes==3 and .observation.named_total==0 and .observation.named_passed==0 and .observation.selection_fields_passed==51 and .observation.selection_fields_total==51 and .observation.saved_replay_verified and ([.changes[].assessment.code]==["input-tightened","output-weakened","field-added"])' "$root/dogfood/$mode.json"
  jq -S '{before_interface_digest,after_interface_digest,source_identity_changed,changes}' "$root/dogfood/$mode.json" > "$root/dogfood/$mode-facts.json"
  jq -e '[..|objects|select(has("wall_ns") and .timing!=null)] | length>=4 and all(.timing.start_ns>=0 and .timing.wait_ns>=0 and .timing.start_ns+.timing.wait_ns==.wall_ns and .timing.context_at_start_return=="ACTIVE")' "$root/dogfood/$mode/execution.json"
  jq -e '.decision=="OBSERVED" and .result.replay.model_calls==0 and .result.runtime.finite_total==0 and .result.runtime.finite_passed==0 and .replayed_from_sha256!=""' "$root/dogfood/$mode/replay-000.json"
done
cmp "$root/dogfood/fixed-facts.json" "$root/dogfood/model-facts.json"
jq -S '{before_interface_digest,after_interface_digest,source_identity_changed,changes}' /tmp/gooo-api-diff-20261009.jxKsvq/dogfood/model.json > "$root/dogfood/prior-facts.json"
cmp "$root/dogfood/model-facts.json" "$root/dogfood/prior-facts.json"
jq -e '.observation.generation_model_calls==0' "$root/dogfood/fixed.json"
jq -e '.observation.generation_model_calls==1' "$root/dogfood/model.json"
shasum -a 256 "$model" "$compiler" "$root/workbench" recipes/api-changes.gooo examples/api-evolution/{before,after}/* > "$root/dogfood/after.sha256"
cmp "$root/dogfood/before.sha256" "$root/dogfood/after.sha256"
test -z "$(git -C "$compiler_repo" status --porcelain)"
test -z "$(git -C "$workbench" status --porcelain)"
printf '%s\n' 'PASS new compiler interfaces, unchanged Gooo classifications, 51/51 authored selection fields, actual inputs unlabelled, one model call, zero-inference saved replay and native phase sums.'
