# Proposal: add-tcp-ping-and-live-progress

## Why

Post-MVP usage against real subscriptions exposed three gaps: speed measurements were discarded whenever the download deadline hit mid-transfer (large `--speed-mb` values showed no speed at all), the UI gave no sign of life between phase transitions and during long downloads, and the tunnel TTFB number alone made it impossible to separate "slow network to server" from "slow tunnel handshake".

## What Changes

- Speed phase: a download interrupted by its deadline still counts — bytes received before interruption produce a valid throughput measurement; the fallback URL is tried only when zero bytes were received; body-read gets a dedicated budget (probe timeout + 1 s per MiB) while connect/TLS/headers keep the configured timeout.
- Pipeline reports an additional per-node metric: pure TCP round-trip time to the node's endpoint (best-effort single connect, before any tunnel work).
- Terminal UI: phase bars render immediately at 0/N (not after the first completed check); an animated spinner runs while checks are in flight; during each speed measurement a live line shows the current node, bytes downloaded out of the target size, and instantaneous Mbps.
- Retroactive change: all three behaviors are already implemented and verified against real subscriptions.

## Capabilities

### New Capabilities

(none)

### Modified Capabilities

- `check-pipeline`: Speed-phase requirement now specifies partial-download counting, fallback-only-on-zero-bytes, and a separate body budget; new requirement adds best-effort TCP RTT measurement per node.
- `terminal-ui`: Progress display now renders immediately at phase start; new requirements add an in-flight activity indicator and a live per-server download progress line with instantaneous speed.

## Impact

- Code already in place (uncommitted working tree): `internal/runner` (measure/download semantics, TCP ping), `internal/ui` (spinner, detail line, new columns).
- No breaking changes to CLI flags or output consumers beyond added table column.
