#!/bin/bash
set -euo pipefail
obs=/tmp/gooo-api-diff-20261009.jxKsvq
repo=/Users/alice/meta-go/research/ecosystem/gooo-ecosystem-workbench
compiler=/tmp/gooo-package-interface-20261009.RpmxGL/gooo-candidate
model=models/graph-chooser-20261008/all-data-demonstration/qat_ternary/model.json
cd "$repo"
test -z "$(git status --porcelain)"
test "$(git rev-parse HEAD)" = b0dcc50336b1296caa022fb8b5e775d537e3930b
mkdir "$obs/dogfood"
go version -m "$obs/workbench-clean" > "$obs/dogfood/workbench-build.txt"
"$compiler" version --build --json > "$obs/dogfood/compiler-build.json"
shasum -a 256 "$model" recipes/api-changes.gooo examples/api-evolution/{before,after}/* "$obs/workbench-clean" "$compiler" > "$obs/dogfood/before.sha256"
for mode in fixed model; do
  args=(api-diff --compiler "$compiler" --before examples/api-evolution/before/gooo.workspace.json --after examples/api-evolution/after/gooo.workspace.json --out "$obs/dogfood/$mode")
  if [ "$mode" = model ]; then args+=(--model "$model"); fi
  /usr/bin/time -l "$obs/workbench-clean" "${args[@]}" > "$obs/dogfood/$mode.json" 2> "$obs/dogfood/$mode.time.txt"
  jq -e '.decision=="OBSERVED" and .change_count==3 and .classified_changes==3 and .observation.named_total==0 and .observation.named_passed==0 and .observation.selection_fields_passed==51 and .observation.selection_fields_total==51 and .observation.saved_replay_verified and ([.changes[].assessment.code]==["input-tightened","output-weakened","field-added"])' "$obs/dogfood/$mode.json"
  jq -S '{before_interface_digest,after_interface_digest,source_identity_changed,changes}' "$obs/dogfood/$mode.json" > "$obs/dogfood/$mode-facts.json"
done
cmp "$obs/dogfood/fixed-facts.json" "$obs/dogfood/model-facts.json"
jq -e '.observation.generation_model_calls==0' "$obs/dogfood/fixed.json"
jq -e '.observation.generation_model_calls>0' "$obs/dogfood/model.json"
shasum -a 256 "$model" recipes/api-changes.gooo examples/api-evolution/{before,after}/* "$obs/workbench-clean" "$compiler" > "$obs/dogfood/after.sha256"
cmp "$obs/dogfood/before.sha256" "$obs/dogfood/after.sha256"
test -z "$(git status --porcelain)"
printf '%s\n' 'Exact facts/assessments equal; input-only score 0/0; saved replay verified; source/model/binary identities unchanged.'
