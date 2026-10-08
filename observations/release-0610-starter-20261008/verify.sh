#!/bin/sh
set -eu
source_sha=a22eb0823ed0923e3bd73c99c2ab3ae83ab60d57
for mode in fixed model replay-cases; do
  jq -e --arg sha "$source_sha" '
    .decision == "PASS" and .result.runtime.producer_source_sha == $sha and
    .result.runtime.finite_passed == 8 and .result.runtime.finite_total == 8 and
    .result.runtime.model_calls == 0 and
    .result.runtime.projection_replayed == true and .result.runtime.runtime_replayed == true
  ' "$mode.json" > /dev/null
  jq '.result' "$mode.json" > "$mode-composition.json"
done
GOTOOLCHAIN=go1.27.1 go run observe-composition.go fixed-composition.json model-composition.json replay-cases-composition.json > native-recount.json
jq -e -s '
  .[0].result.composition.model.loaded == false and
  .[1].result.composition.model.loaded == true and
  .[1].result.composition.model.weights_sha256 == "76f68845a03ed8c8bc261a57c919e96dcdd352d3c35bcdaeb3d9b51a88975c6f" and
  .[0].result.runtime.generated_sha256 == .[1].result.runtime.generated_sha256 and
  .[1].result.runtime.generated_sha256 == .[2].result.runtime.generated_sha256 and
  .[1].result.runtime.traces == .[2].result.runtime.traces and
  .[2].result.replay.model_calls == 0 and
  .[3].decision == "OBSERVED" and .[3].result.runtime.finite_passed == 0 and
  .[3].result.runtime.finite_total == 0 and .[3].result.runtime.model_calls == 0 and
  .[3].result.replay.model_calls == 0 and
  .[1].result.runtime.generated_sha256 == .[3].result.runtime.generated_sha256 and
  (.[3].result.runtime.traces | sort_by(.case_index) | map(.case_index)) == [0,1,2] and
  (.[3].result.runtime.traces | all((.deliveries | length) == 2 and
    (.deliveries | all(has("expected") | not)))) and
  (.[3].result.runtime.traces | sort_by(.case_index) | map(.deliveries[1].actual)) == [
    "partial: missing branch result [repair-and-replay]",
    "unobserved: Add expected observations. [add-examples]",
    "complete: All observed fields matched. [accept]"
  ]
' fixed.json model.json replay-cases.json replay-inputs.json > /dev/null
printf '%s\n' 'PASS: starter fixed/model/replay values and source identity; input-only observations; no new replay inference.'
