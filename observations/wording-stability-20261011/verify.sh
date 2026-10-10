#!/bin/sh
set -eu
cd "$(dirname "$0")"
shasum -a 256 -c SHA256SUMS >/dev/null
task_tmp=$(mktemp -d)
trap 'rm -rf "$task_tmp"' EXIT HUP INT TERM
for task_dir in raw/*; do
  task_name=${task_dir##*/}
  mkdir "$task_tmp/$task_name"
  gzip -cd "$task_dir/stdout.json.gz" > "$task_tmp/$task_name/stdout.json"
  cp "$task_dir/status.json" "$task_dir/stderr-time.txt" "$task_tmp/$task_name/"
done
cp original-completed.txt "$task_tmp/COMPLETED"
GOWORK=off GOTOOLCHAIN=go1.27.2 go run collect.go corpus/plan.json "$task_tmp" summarize.jq > "$task_tmp/observations.json"
cmp observations.json "$task_tmp/observations.json"
jq -f audit.jq observations.json > "$task_tmp/audit-summary.json"
cmp audit-summary.json "$task_tmp/audit-summary.json"
printf '%s\n' 'Stored original digests and both derived reports match; zero model calls or native program executions.'
