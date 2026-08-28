## Context

See proposal.md. The runner currently returns one byte count and one body elapsed duration from a single cold HTTP request. The stopwatch starts before the first body read, so first-body delay and TCP slow-start are included in the same average used for the final Mbps value.

## Goals / Non-Goals

**Goals:**

- Make the final speed represent the stable portion of the same download without hiding received-byte progress.
- Keep the existing one-stream, sequential pipeline and `--speed-mb` traffic budget.
- Preserve valid partial downloads and provider fallback behavior.

**Non-Goals:**

- Parallel download streams or a full Ookla-style adaptive speed test.
- A new CLI flag for selecting or tuning the warm-up.
- Changing availability, provider resolution, or ranking behavior.

## Decisions

### D1: Warm up inside the existing response

The downloader consumes a prefix of the response before starting the sample timer. The prefix size is `min(1 MiB, effectivePayload/10)`, so the normal 15 MiB and 70 MiB tests sample at least 90% of their payload while removing the dominant initial ramp. The prefix is still subject to the request deadline and is reported through the existing progress callback.

An adaptive payload or a separate warm-up request was rejected: the former changes the meaning of `--speed-mb`, while the latter adds another connection setup and can measure a different path.

### D2: Keep total progress separate from sample throughput

The download result carries total received bytes for progress and partial-download semantics, plus sampled bytes and sampled elapsed time for Mbps. If no sampled bytes are available but the response delivered bytes, the runner uses the existing all-received-bytes calculation so a deadline during warm-up remains a valid measurement.

This small result structure is preferred over overloading the existing byte count, which would make the TUI show an incomplete payload after a successful full download.

### D3: Preserve fallback and deadline semantics

Provider fallback remains gated by total received bytes: only a zero-byte primary attempt can try the secondary target. A primary attempt that receives bytes before a deadline is never retried, regardless of whether those bytes include the complete warm-up prefix. The body budget and connection/header timeout configuration remain unchanged.

### D4: Normalize Cloudflare's rejected size interval

Cloudflare currently returns HTTP 403 for byte-count requests in the interval `(10 MiB, 20 MiB)`, including the CLI default of 15 MiB, while accepting 20 MiB and larger requests. The provider resolves that interval to a 20 MiB URL, and the runner's existing `LimitReader` still consumes only the effective requested payload. This keeps a 15 MiB run on the primary target instead of silently measuring the fixed 10 MB OVH fallback.

Changing the fallback URL or retrying the rejected request was rejected: the fallback is intentionally for zero-byte provider failures, and retrying the same invalid Cloudflare size cannot succeed.

## Risks / Trade-offs

- [A route may still be ramping after 1 MiB] → the result is less biased than the current whole-body average, but remains a single-stream estimate; larger samples can still reduce normal network variance.
- [Very small payloads leave little or no sample after warm-up] → use the existing all-received-bytes fallback when no sampled bytes exist rather than discarding a valid partial result.
- [The reported number can increase because startup is intentionally excluded] → document the result as steady-state throughput, while the availability latency remains the separate startup/TTFB signal.

## Migration Plan

No persisted data or external API changes are involved. Deploying the change changes only the calculated speed values; rollback is a code revert if consumers require the previous cold-download metric.
