# Tasks: add-tcp-ping-and-live-progress

All tasks below are already implemented and verified (retroactive capture).

## 1. Speed measurement semantics

- [x] 1.1 Count partial downloads (`n > 0` clears error) and restrict fallback retry to zero-byte attempts; regression test `TestSpeedPhasePartialDownloadCounts`
- [x] 1.2 Separate body budget (timeout + 1 s/MiB) via dedicated client budget; connect/TLS/header timeouts unchanged
- [x] 1.3 Verified end-to-end: `-speed-mb 30 -timeout 5s` yields speeds for slow nodes that previously showed none

## 2. TCP round-trip metric

- [x] 2.1 Add best-effort `tcpPing` (3 s cap) before tunnel start; unit tests for listener/closed port/endpoint parsing
- [x] 2.2 Expose column in plain renderer and TUI final table; snapshot test updated
- [x] 2.3 Verified against real subscription (e.g. Finland 40 ms TCP vs 313 ms tunnel TTFB)

## 3. Live feedback in TUI

- [x] 3.1 Emit initial 0/N progress event at each phase start; test asserts first availability and speed events
- [x] 3.2 Hand-rolled spinner (braille frames, 120 ms tick) animating during checks
- [x] 3.3 Per-server detail line (name, MiB done/target, instantaneous Mbps) fed by throttled reader hook (~5 Hz); pty capture shows live line and 380+ spinner frames
