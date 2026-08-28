## Why

The current single-request speed measurement includes the initial body delay and TCP slow-start in the throughput sample. Those fixed costs dominate a small payload such as 15 MiB, while a larger payload such as 70 MiB amortizes them and reports a misleadingly higher speed for the same node.

## What Changes

- Define the reported speed as steady-state body throughput after a short fixed warm-up within the same download.
- Keep `--speed-mb` as the total payload budget and continue showing all received bytes in progress.
- Exclude the warm-up bytes and their elapsed time from the final throughput calculation.
- Avoid the Cloudflare endpoint's rejected 11–19 MiB request interval by resolving those targets to a 20 MiB response while retaining the requested read limit.
- Preserve partial-download validity and zero-byte-only fallback behavior.
- Add regression coverage proving that a fixed startup delay does not make larger payloads appear disproportionately faster.

## Capabilities

### New Capabilities

<!-- None. -->

### Modified Capabilities

- `check-pipeline`: define the speed sample as post-warm-up body throughput while retaining the existing payload, deadline, partial-download, and fallback semantics.
- `speed-providers`: normalize Cloudflare target sizes that the endpoint rejects without changing the user's effective payload limit.

## Impact

- `internal/runner`: track total downloaded bytes separately from bytes used in the steady-state sample and calculate Mbps from the latter.
- `internal/speed`: resolve Cloudflare's unsupported mid-size request range to a valid target size.
- `internal/runner/runner_test.go`: add deterministic regression tests for warm-up and size-dependent bias.
- `internal/speed/speed_test.go`: cover Cloudflare target normalization for a 15 MiB request.
- No new dependencies, public APIs, or CLI flags.
