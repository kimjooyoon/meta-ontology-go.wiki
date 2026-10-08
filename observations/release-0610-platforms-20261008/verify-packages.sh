#!/bin/sh
set -eu
source_sha=63a39565213e2293468dc354bcc26f022657e78a
for platform in linux-amd64 windows-amd64 darwin-amd64 darwin-arm64; do
  jq -e --arg sha "$source_sha" --arg platform "$platform" '
    .schema == "gooo/toolchain-release-platform-receipt/v1" and .head_sha == $sha and
    .decision == "PASS" and .resolution == "EXACT" and .toolchain == "go1.27.1" and
    .platform.id == $platform and .build.vcs_revision == $sha and .build.vcs_modified == false and
    .binary.builds == 2 and .binary.replay_equal == true and
    .archive.builds == 2 and .archive.replay_equal == true and
    .smoke.version == "0.6.10-dev" and .repository_writes == 0
  ' "$platform/$platform.receipt.json" > /dev/null
  jq -e -s --arg sha "$source_sha" '
    length == 2 and
    all(.schema == "gooo/workspace-body-execution-receipt/v1" and .decision == "OBSERVED" and
      .result.program.entry.package_path == "files" and .result.program.entry.activity == "Classify" and
      .result.runtime.producer_source_sha == $sha and
      .result.runtime.model_calls == 0 and .result.runtime.finite_passed == 0 and
      .result.runtime.finite_total == 0 and .result.runtime.projection_replayed == true and
      .result.runtime.runtime_replayed == true and
      (.result.runtime.traces | sort_by(.case_index) | map(.case_index)) == [0,1,2] and
      (.result.runtime.traces | all((.deliveries | length) == 1 and (.deliveries[0] | has("expected") | not))) and
      (.result.runtime.traces | sort_by(.case_index) | map(.deliveries[0].actual)) ==
        [{"source":true,"stem":"한🙂","bytes":12},{"source":false,"stem":".hidden","bytes":12},{"source":false,"stem":"notes.txt","bytes":9}]) and
    (.[0].result.composition.generated_sha256 | startswith("sha256:")) and
    .[0].result.composition.generated_sha256 == .[1].result.composition.generated_sha256 and
    (.[1].replayed_from_sha256 | startswith("sha256:")) and .[1].result.replay.model_calls == 0
  ' "$platform/$platform-package-text-construct.json" "$platform/$platform-package-text-replay.json" > /dev/null
done
printf '%s\n' 'PASS: four native package constructions and saved replays; three actual outputs per pass; exact source and unchanged generated program; zero new inference; input-only status retained.'
