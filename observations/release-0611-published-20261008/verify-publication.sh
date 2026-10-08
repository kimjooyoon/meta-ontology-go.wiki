#!/bin/sh
set -eu
test "$#" -eq 2
source_sha=$1
readiness_run=$2
jq -en --arg sha "$source_sha" '$sha | test("^[0-9a-f]{40}$")' > /dev/null
jq -en --arg run "$readiness_run" '$run | test("^[1-9][0-9]*$")' > /dev/null
jq -e '
  .tag_name=="v0.6.11-dev" and .draft==false and .prerelease==true and
  (.assets|length)==9 and ([.assets[].name]|sort)==[
    "SHA256SUMS","gooo-darwin-amd64.tar.gz","gooo-darwin-arm64.tar.gz",
    "gooo-linux-amd64.tar.gz","gooo-windows-amd64.zip","release-eligibility.json",
    "release-manifest.json","release-report.json","version.json"]
' release.json > /dev/null
jq -e '.ref=="refs/tags/v0.6.11-dev" and .object.type=="tag"' tag-ref.json > /dev/null
jq -e --arg sha "$source_sha" '.tag=="v0.6.11-dev" and .object.type=="commit" and .object.sha==$sha' tag-object.json > /dev/null
test "$(jq -r .object.sha tag-ref.json)" = "$(jq -r .sha tag-object.json)"
jq -e --arg sha "$source_sha" --argjson readiness "$readiness_run" --slurpfile release release.json '
  .head_sha==$sha and .tag=="v0.6.11-dev" and .version=="0.6.11-dev" and
  .status=="development" and .prerelease==true and .latest==false and
  .readiness_run_id==$readiness and .payload_total==7 and (.assets|length)==7 and
  ([.assets[].name]|unique|length)==7 and
  all(.assets[]; . as $payload |
    [$release[0].assets[]|select(.name==$payload.name and .digest==$payload.digest and .size==$payload.bytes)]|length==1)
' release-manifest.json > /dev/null
jq -e --arg sha "$source_sha" '.head_sha==$sha and .decision=="EVIDENCE_CLOSED" and .resolution=="EXACT" and .summary.closed==7 and .summary.total_work==7' release-eligibility.json > /dev/null
test "$(wc -l < SHA256SUMS | tr -d ' ')" = 8
while read -r checksum asset_name; do
  jq -e --arg name "$asset_name" --arg hash "sha256:$checksum" '[.assets[]|select(.name==$name and .digest==$hash)]|length==1' release.json > /dev/null
done < SHA256SUMS
for asset_name in SHA256SUMS gooo-darwin-arm64.tar.gz release-eligibility.json release-manifest.json release-report.json version.json; do
  actual_hash="sha256:$(shasum -a 256 "$asset_name" | cut -d ' ' -f 1)"
  actual_size=$(wc -c < "$asset_name" | tr -d ' ')
  jq -e --arg name "$asset_name" --arg hash "$actual_hash" --argjson size "$actual_size" '[.assets[]|select(.name==$name and .digest==$hash and .size==$size)]|length==1' release.json > /dev/null
done
printf '%s\n' 'PASS: public nine-asset prerelease; exact annotated source; seven manifest payloads; eight checksum entries; six downloaded files matched their public digests and sizes. Other three platform archives checked by metadata only in this local observation.'
