# Exact local 0.6.23 candidate input journeys

Source: `90bab730af14bef64e8378627450d3dd131967b3`, clean Darwin arm64 build,
Go 1.27.2, SDK 0.2.26-experimental. These 20 gzip files preserve the original
native CLI stdout byte for byte; gzip has no timestamp/name. Each compressed
report was decompressed and compared against its retained original before publication.

The full native platform witness returned `darwin-arm64 PASS/EXACT`, built the
same binary/archive twice and observed zero repository writes. Its original
receipt and terminal stdout are included. The binary/archive digests bind the
local candidate, which is separate from any later accepted merge or public release.

Four journeys: Korean record with one own-model generation prediction; English
record with fixed ordering; multi-input join; nested called record helpers.
Every journey includes plan, template, repeated input-only generation, input-only
saved replay and scored saved replay. Inspection counters and fresh runtime
predictions are explicitly zero; input-only scores remain UNKNOWN/0/0. Later
named expectations are 4, 4, 49 and 2 in their separate programs. Original source,
plan, model and large integer identities remain in each report.

The repository's gzip regression fixtures retain older original producer `a15`.
These local candidate reports retain actual `90bab730` producer identities.
Release CI separately executes each native platform. This folder does not attest
that a prerelease has been published.
