# Proposal: add-speed-test-providers

## Why

The built-in Cloudflare speed target is capped at ~100 MiB per request and measures against a single anycast network, which can misrepresent servers whose routes to Cloudflare differ from their real throughput paths. The user wants selectable measurement targets — e.g. Ookla/speedtest.net with region (server) selection, or arbitrary direct URLs — without reworking the pipeline.

## What Changes

- Introduce pluggable speed-test **providers** behind a registry (same extension pattern as subscription formats and tunnel engines); the pipeline keeps consuming "a download URL + size cap" and stays provider-agnostic.
- Ship three providers:
  - `cloudflare` (default): current behavior unchanged; its 100 MiB per-request limit is now an explicit provider cap that clamps `--speed-mb` with a warning.
  - `speedtest`: Ookla/speedtest.net server discovery via the public server-list API; the user filters candidates by region (substring over country code/name, city, sponsor) or pins a specific server id; empty filter auto-picks the candidate with the lowest TCP connect time.
  - `url`: any direct URL supplied on the command line, byte-capped by `--speed-mb` (replaces reliance on the hardcoded fallback for ad-hoc targets).
- New CLI flags: `--speed-provider`, `--speed-region`, `--speed-server`, `--speed-url`.
- Fallback semantics preserved: zero-byte primary attempts fall back to the provider's secondary target (Cloudflare) before giving up.

## Capabilities

### New Capabilities

- `speed-providers`: Selectable measurement-target sources — registry, flags, region/server selection, provider-specific caps, and how each built-in provider resolves a download target.

### Modified Capabilities

- `check-pipeline`: Speed-phase requirement changes from a fixed built-in target to a resolved provider target (selected via flags), with provider caps clamping the requested payload size and the existing partial-download/fallback semantics unchanged.

## Impact

- Code: new `internal/speed` package (interface, registry, three providers); `internal/runner` consumes resolved targets instead of constants; flag wiring in `cmd/proxychecker`; TUI detail line gains an optional target label.
- No breaking changes: default invocation (`cloudflare`) behaves as today apart from cap-clamping warnings.
