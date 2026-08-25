# Design: add-tcp-ping-and-live-progress

## Context

Retroactive documentation of behaviors implemented and verified after the MVP archive. See proposal.md.

## Goals / Non-Goals

**Goals:**
- Honest speed numbers even when the deadline cuts the transfer.
- UI that visibly reacts at phase starts and during long downloads.
- Network RTT separated from tunnel TTFB.

**Non-Goals:**
- ICMP ping, per-packet statistics.
- Persisting or charting progress history.

## Decisions

### D1: Partial download counts as a measurement
`io.Copy` result with `n > 0` normalizes the error away; fallback fires only on zero bytes. Rationale: throughput from received bytes is a fair estimate; discarding it produced empty columns for any node slower than `payload/timeout`. Alternative (raising timeout alone) rejected — it serializes slow nodes for minutes without fixing the semantics.

### D2: Body budget = probe timeout + 1 s/MiB
Connect/TLS/response-header keep the user's `--timeout`; the body read gets extra headroom proportional to requested size. One formula, no new flag; `-speed-mb 100 -timeout 5s` becomes meaningful while stalled connections still terminate.

### D3: TCP RTT is best-effort and verdict-neutral
Single `net.DialTimeout` + immediate close against `Params["address"]:port`, 3 s cap, before engine start. Failure leaves the metric empty. Endpoint read is generic (params map), so future protocols get it free if they expose an address/port pair.

### D4: Spinner hand-rolled over tea.Tick
Ten braille frames, 120 ms tick re-armed in Update; no new dependency. Detail-line updates are throttled at ~5 Hz inside the reader wrapper to keep redraws cheap; instantaneous Mbps is computed by the runner hook as delta-bytes/delta-time between emissions.

## Risks / Trade-offs

- [Instantaneous Mbps jitters between samples] → acceptable for a live indicator; final table keeps totals-based Mbps.
- [TCP dial adds one connect per node] → negligible next to tunnel handshakes; waves bound concurrency.
