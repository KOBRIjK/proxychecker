## 1. Contract and measurement model

- [x] 1.1 Add the check-pipeline delta for post-warm-up steady-state throughput, including deadline and fallback edge cases.
- [x] 1.2 Document the one-request warm-up size and separate total/probed byte semantics in the design.

## 2. Runner implementation

- [x] 2.1 Extend the internal download result so total received bytes remain available for progress while sampled bytes and elapsed time drive Mbps.
- [x] 2.2 Consume the bounded warm-up prefix from the response before timing the sampled body and retain all existing timeout behavior.
- [x] 2.3 Calculate speed from sampled bytes when available, otherwise preserve the valid all-received-bytes partial-download behavior.
- [x] 2.4 Keep zero-byte-only provider fallback and sequential speed-phase behavior unchanged.
- [x] 2.5 Update the user documentation to describe steady-state Mbps and the warm-up prefix.
- [x] 2.6 Normalize Cloudflare's rejected 11–19 MiB target range to a 20 MiB URL while preserving the effective read limit.

## 3. Verification

- [x] 3.1 Add regression tests showing fixed startup delay does not bias the post-warm-up result between 15 MiB and 70 MiB payloads.
- [x] 3.2 Add tests for deadlines during and after warm-up, including no fallback after any received bytes.
- [x] 3.3 Run OpenSpec validation, `make lint`, and the full Go test suite.
- [x] 3.4 Add a Cloudflare provider regression test for a 15 MiB request resolving to 20 MiB.
