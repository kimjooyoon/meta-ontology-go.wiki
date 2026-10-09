#!/bin/bash
set -euo pipefail
root=/tmp/gooo-interface-integration-20261009.fOdXdR
release=/tmp/gooo-release-0619-20261009.08J0BJ
repo=kimjooyoon/meta-ontology-go
head=8f4c96386a50fb7d79072bb5a743ef276b658214
base=150dedc0fad61630077b12d7a011269c08415415
preflight=$(cat "$release/preflight-head.txt")
obs="$root/pr1410-proof"
cd /Users/alice/meta-go/meta-ontology-go
test "$(git rev-parse HEAD)" = "$preflight"
test "$(git branch --show-current)" = agent/release-0619-interface
test -z "$(git status --porcelain)"
test "$(git rev-parse agent/package-interface-shapes)" = "$head"
test "$(cat "$root/verify-integration.exit")" = 0
test "$(cat "$release/local-race.exit")" = 0
test "$(cat "$release/preflight-native.exit")" = 0
test ! -e "$obs/merge.json"
for run in 37887541022 37887540991 37887541207; do
  gh api "repos/$repo/actions/runs/$run" > "$root/premerge-run-$run.json"
  jq -e --arg head "$head" '.status=="completed" and .conclusion=="success" and .head_sha==$head and .run_attempt==1 and .event=="pull_request"' "$root/premerge-run-$run.json"
done
git switch agent/package-interface-shapes
sh /tmp/gooo-release-0618-20261009.EGtK76/verify-pr631.sh \
  "$obs" 37887541022 1410 "$head" "$base" agent/package-interface-shapes dev
gh pr view 1410 --repo "$repo" --json state,isDraft,headRefOid,baseRefOid,headRefName,baseRefName,mergeable,mergeStateStatus,body,statusCheckRollup > "$obs/premerge.json"
jq -e --arg head "$head" --arg base "$base" --rawfile body /tmp/gooo-package-interface-20261009.RpmxGL/pr-body.md '.state=="OPEN" and .isDraft==false and .headRefOid==$head and .baseRefOid==$base and .headRefName=="agent/package-interface-shapes" and .baseRefName=="dev" and .mergeable=="MERGEABLE" and .mergeStateStatus=="CLEAN" and (.body|rtrimstr("\n"))==($body|rtrimstr("\n")) and all(.statusCheckRollup[];.status=="COMPLETED" and (.conclusion=="SUCCESS" or .conclusion=="SKIPPED"))' "$obs/premerge.json" >> "$obs/verification.txt"
gh api "repos/$repo/git/ref/heads/dev" > "$obs/base-before.json"
gh api "repos/$repo/git/ref/heads/agent/package-interface-shapes" > "$obs/head-before.json"
jq -e --arg sha "$base" '.object.sha==$sha' "$obs/base-before.json" >> "$obs/verification.txt"
jq -e --arg sha "$head" '.object.sha==$sha' "$obs/head-before.json" >> "$obs/verification.txt"
gh api "repos/$repo/commits/$head" > "$obs/head-commit.json"
gh api -X PUT "repos/$repo/pulls/1410/merge" -f sha="$head" -f merge_method=squash > "$obs/merge.json"
jq -e '.merged==true' "$obs/merge.json" >> "$obs/verification.txt"
merged=$(jq -r .sha "$obs/merge.json")
gh api "repos/$repo/commits/$merged" > "$obs/merged-commit.json"
jq -e --arg base "$base" --arg tree "$(jq -r .commit.tree.sha "$obs/head-commit.json")" '.commit.tree.sha==$tree and (.parents|length)==1 and .parents[0].sha==$base' "$obs/merged-commit.json" >> "$obs/verification.txt"
git fetch origin dev
test "$(git rev-parse origin/dev)" = "$merged"
git switch dev
git merge --ff-only origin/dev
git switch agent/release-0619-interface
test "$(git rev-parse HEAD)" = "$preflight"
git merge --no-edit origin/dev
test "$(git rev-parse HEAD^{tree})" = "$(git rev-parse "$preflight^{tree}")"
test -z "$(git status --porcelain)"
jq -n --arg before "$preflight" --arg after "$(git rev-parse HEAD)" --arg tree "$(git rev-parse HEAD^{tree})" --arg dev "$merged" \
  '{preflight_head:$before,integrated_head:$after,unchanged_tree:$tree,merged_dev:$dev}' > "$release/integration-merge.json"
cat "$obs/merge.json" "$release/integration-merge.json"
