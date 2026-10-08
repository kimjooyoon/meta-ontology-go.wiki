#!/bin/sh
set -eu
task_root=${1:?provide a root with study/ and ci/ci-dependent-splice/}
projection='{digests,program_families,unique_native_inputs,selection_overlap,runs:[.runs[]|{mode,budget,native,replay,assembly:(.assembly|{selected_mask,model_calls,ranking,attempts,passed,total,fields_passed,fields_total,prediction})}]}'
jq -S "$projection" "$task_root/study/summary.json" > "$task_root/local-projection.json"
jq -S "$projection" "$task_root/ci/ci-dependent-splice/summary.json" > "$task_root/ci-projection.json"
cmp "$task_root/local-projection.json" "$task_root/ci-projection.json"
for mode in deterministic model; do
  for budget in 1 2 4 8; do
    for replay in false true; do
      for batch in 00 01 02 03 04 05 06 07 08; do
        relative="$mode-$budget/replay-$replay-batch-$batch.json"
        jq -S '.runtime.traces | map({case_index,deliveries:[.deliveries[]|{activity_id,actual,expected}]})' "$task_root/study/$relative" > "$task_root/local-values.json"
        jq -S '.runtime.traces | map({case_index,deliveries:[.deliveries[]|{activity_id,actual,expected}]})' "$task_root/ci/ci-dependent-splice/$relative" > "$task_root/ci-values.json"
        cmp "$task_root/local-values.json" "$task_root/ci-values.json"
      done
    done
  done
  jq -S '{edit,observation:(.observation|{selection_fields_passed,selection_fields_total,generation_model_calls,saved_replay_verified,named_total})}' "$task_root/study/dogfood-$mode/splice.json" > "$task_root/local-values.json"
  jq -S '{edit,observation:(.observation|{selection_fields_passed,selection_fields_total,generation_model_calls,saved_replay_verified,named_total})}' "$task_root/ci/ci-dependent-splice/dogfood-$mode/splice.json" > "$task_root/ci-values.json"
  cmp "$task_root/local-values.json" "$task_root/ci-values.json"
  jq -S '[.runtime.traces[].deliveries[]|{actual,expected}]' "$task_root/study/dogfood-$mode/edited-execution.json" > "$task_root/local-values.json"
  jq -S '[.runtime.traces[].deliveries[]|{actual,expected}]' "$task_root/ci/ci-dependent-splice/dogfood-$mode/edited-execution.json" > "$task_root/ci-values.json"
  cmp "$task_root/local-values.json" "$task_root/ci-values.json"
  jq -e 'map(.actual) == [-10,0,18] and all(.actual == .expected)' "$task_root/local-values.json" > /dev/null
done
printf '%s\n' 'PASS: 8 construction summaries, 144 native/replay batch outputs, 2 package edits and 2 edited Gooo executions match macOS and Linux.'
