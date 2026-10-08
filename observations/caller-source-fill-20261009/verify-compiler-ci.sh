#!/bin/zsh
set -e
obs=/tmp/gooo-source-fill-20261009.8uZIqt/compiler-ci
mkdir -p "$obs"
test "$(git rev-parse HEAD)" = e115bb775e6a8a418dbb85eba13c16c606836f8f
gh api repos/kimjooyoon/meta-ontology-go/actions/runs/37815359521 > "$obs/run.json"
jq -e '.event == "pull_request" and .head_sha == "e115bb775e6a8a418dbb85eba13c16c606836f8f" and .conclusion == "success" and .run_attempt == 1' "$obs/run.json"
gh api repos/kimjooyoon/meta-ontology-go/actions/runs/37815359521/artifacts > "$obs/artifacts.json"
jq -e '[.artifacts[] | select(.name == "ci-proof-37815359521-1" and .expired == false)] | length == 1' "$obs/artifacts.json"
jq '.artifacts[] | select(.name == "ci-proof-37815359521-1")' "$obs/artifacts.json" > "$obs/artifact.json"
artifact_id=$(jq -r '.id' "$obs/artifact.json")
gh api "repos/kimjooyoon/meta-ontology-go/actions/artifacts/$artifact_id/zip" > "$obs/proof.zip"
actual=$(shasum -a 256 "$obs/proof.zip" | cut -d ' ' -f 1)
test "sha256:$actual" = "$(jq -r '.digest' "$obs/artifact.json")"
unzip -q "$obs/proof.zip" -d "$obs/extracted"
go run ./scripts/ci-proof --verify "$obs/extracted/ci-proof.json" --receipt "$obs/extracted/provenance-receipt.jsonl" --require-pass > "$obs/verification.txt"
jq -e '.decision == "PASS" and .repository == "kimjooyoon/meta-ontology-go" and .event == "pull_request" and .pr_number == 1391 and .head_ref == "agent/joint-source-fill-20261009" and .base_ref == "dev" and .head_sha == "e115bb775e6a8a418dbb85eba13c16c606836f8f" and .base_sha == "772acf4abaa93c01e666909e1c8b9029406f003a" and .run_id == 37815359521 and .run_attempt == 1 and (.jobs|length)==6 and ([.jobs[] | .status=="completed" and .conclusion=="success" and .head_sha=="e115bb775e6a8a418dbb85eba13c16c606836f8f" and .run_id==37815359521 and .run_attempt==1]|all) and ([.jobs[].name]|sort)==(["gofmt","go vet","go test","go test -race","Semantic conformance","CI policy"]|sort)' "$obs/extracted/ci-proof.json" >> "$obs/verification.txt"
gh pr view 1391 --json number,headRefOid,baseRefOid,headRefName,baseRefName,state,isDraft,mergeable,mergeStateStatus > "$obs/premerge.json"
jq -e '.state == "OPEN" and .isDraft == false and .mergeable == "MERGEABLE" and .mergeStateStatus == "CLEAN" and .headRefOid == "e115bb775e6a8a418dbb85eba13c16c606836f8f" and .baseRefOid == "772acf4abaa93c01e666909e1c8b9029406f003a" and .headRefName == "agent/joint-source-fill-20261009" and .baseRefName == "dev"' "$obs/premerge.json" >> "$obs/verification.txt"
jq '{id,size_in_bytes,digest}' "$obs/artifact.json"
cat "$obs/verification.txt"
