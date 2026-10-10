#!/bin/bash
set -euo pipefail
task_root=/tmp/gooo-canonical-native-20261011
task_assets=/tmp/gooo-canonical-release-20261011/downloaded
task_source=c96aaee02d35f50b591fd930309550f3d85d2691
task_go=/Users/alice/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.2.darwin-arm64/bin/go
task_output="$task_root/native-observation"
test "$(git rev-parse HEAD)" = "$task_source"
test -z "$(git status --porcelain)"
test ! -e "$task_root/native-observation-started.txt"
test ! -e "$task_output"
test "$(shasum -a 256 "$task_assets/example.gooo" | cut -d ' ' -f1)" = 8775f9e0f88813e3342faa0fa9c2132e32f70c11f36956e2984853cfba3cef62
test "$(shasum -a 256 "$task_assets/model-canonical-research-v1.json" | cut -d ' ' -f1)" = 74abb7c3d8bbc1fa90be22f48cf26cef5e00cbd72cbb8f8689293ce6888a5d37
shasum -a 256 "$task_root/native-observation-plan.md" "$task_root/native-cases.json" > "$task_root/native-inputs.sha256"
date -u '+%Y-%m-%dT%H:%M:%SZ' > "$task_root/native-observation-started.txt"
mkdir "$task_output"
export GOWORK=off GOTOOLCHAIN=go1.27.2
"$task_go" build -trimpath -o "$task_output/gooo" ./cmd/gooo > "$task_output/build.log" 2>&1
shasum -a 256 "$task_output/gooo" > "$task_output/binary.sha256"
"$task_output/gooo" version --build --json > "$task_output/version.json"
jq -e --arg source "$task_source" '.compiler_source_sha==$source and .source_status=="CLEAN_VCS" and .go_version=="go1.27.2" and .decision_runtime.version=="v0.2.40-experimental" and .decision_runtime.replaced==false' "$task_output/version.json" >/dev/null

record() {
  task_label=$1
  shift
  printf '%q ' "$task_output/gooo" "$@" > "$task_output/$task_label.command.txt"
  printf '\n' >> "$task_output/$task_label.command.txt"
  set +e
  /usr/bin/time -lp "$task_output/gooo" "$@" > "$task_output/$task_label.stdout.json" 2> "$task_output/$task_label.stderr-time.txt"
  task_code=$?
  set -e
  printf '%s\n' "$task_code" > "$task_output/$task_label.exit"
}

record context body-context --activity Choose --model "$task_assets/model-canonical-research-v1.json" "$task_assets/example.gooo"
record model body-construct --source "$task_assets/example.gooo" --entry Choose \
  --model "$task_assets/model-canonical-research-v1.json" --construction-cases "$task_root/native-cases.json" \
  --cases "$task_root/native-cases.json" --attempts 4 --go-bin "$task_go" --out "$task_output/model-construction"
record fixed body-construct --source "$task_assets/example.gooo" --entry Choose \
  --construction-cases "$task_root/native-cases.json" --cases "$task_root/native-cases.json" \
  --attempts 4 --go-bin "$task_go" --out "$task_output/fixed-construction"
if test "$(cat "$task_output/model.exit")" = 0; then
  record replay body-construct --source "$task_output/model-construction/original.gooo" \
    --construction "$task_output/model-construction/construction.json" \
    --cases "$task_root/native-cases.json" --go-bin "$task_go"
else
  printf '%s\n' 'NOT_RUN: original model construction failed' > "$task_output/replay-not-run.txt"
fi
date -u '+%Y-%m-%dT%H:%M:%SZ' > "$task_root/native-observation-completed.txt"
