# Design: add-speed-test-providers

## Context

See proposal.md. Existing seams: `subformat.All`, `engine.All` — the provider registry follows the same pattern. The pipeline currently hardcodes two URLs (Cloudflare primary, OVH fallback) in `internal/runner`.

## Goals / Non-Goals

**Goals:**
- Provider = "where bytes come from"; pipeline stays ignorant of providers.
- Region selection that works with zero interactive input.
- Cloudflare's 100 MiB reality made explicit instead of silently ignored.

**Non-Goals:**
- Interactive TUI server picker (flags first; can be layered later).
- Upload testing, Ookla's official binary/protocol, result submission.
- Mirroring the full Ookla server list locally; we query their public API at run time.

## Decisions

### D1: Interface — resolve once per run, not per node
```go
type Target struct {
    URL   string
    Label string   // shown in detail line
}
type Request struct {
    Region, ServerID, URL string
    Bytes int64              // effective payload size (already clamped to Cap)
}
type Provider interface {
    Name() string
    Cap() int64                        // max payload per request; 0 = unlimited
    Resolve(req Request) (Target, error)
    Secondary(req Request) (Target, bool) // zero-byte fallback; cloudflare→OVH, others→cloudflare
}
var Providers = []Provider{Cloudflare{}, Speedtest{}, DirectURL{}}
```
Resolution happens once before the speed phase (spec: abort before measurements on failure). Per-node re-resolution rejected: same target for all nodes keeps numbers comparable. `Request.Bytes` travels with the request so providers can build size-aware URLs behind their own caps.

### D2: Flags and precedence
`--speed-provider` (default `cloudflare`) selects; `--speed-url` implies `url` provider if no name given. `--speed-region` is a filter string; `--speed-server <id>` pins and overrides region. `--speed-mb` keeps its meaning as requested size; effective size = min(requested, cap).

### D3: Speedtest provider mechanics
Server list: public JSON endpoint (`https://www.speedtest.net/api/js/servers`, fetched with `limit=50`). When a region is given the fetch includes `search=<region>`; if that yields no local-filter matches, the tool falls back to fetching the unfiltered list and filters locally — nearest-N lists from a given vantage point often exclude the requested country entirely. Filter in Go (case-insensitive substring over country code/name, city, sponsor). Auto-pick: TCP dial to `host` of each candidate, lowest wins. Download URL built from the chosen server's host as `http://<host>/speedtest/random10000x10000.jpg?r=<rand>` (~100–200 MB source file), always byte-capped by the effective size via the existing LimitReader. Secondary target for zero-byte failures: cloudflare.

Field note from live verification: Ookla's API returns server `id` as a JSON **string** — parse it as such.

Risks noted up front: this endpoint/URL shape is undocumented and may drift → isolated in one provider file behind unit-tested parsing; if it breaks, other providers remain usable.

### D4: Cloudflare provider formalizes today's behavior
Cap constant 100 MiB (per-request limit of `__down`). Clamping emits a warning line. Secondary stays the current OVH file.

### D5: Runner consumes `speed.Target`
`Options` gains `Speed speed.Target` + `SpeedSecond *speed.Target`; runner drops its URL constants. The detail line reads `Options.Speed.Label` directly when rendering ("cloudflare", "Plusnet GmbH · Düsseldorf · #70877", or the custom URL) — no callback signature change needed.

## Risks / Trade-offs

- [Ookla public API/URL shape is unofficial] → confined to one provider; failure mode is a clean pre-phase abort; user can switch provider or pin `url`.
- [Region substring may match many servers] → deterministic pick: lowest TCP RTT; pinned id available for exactness.
- [Extra startup latency from list fetch + probes] → once per run, ~1–2 s; acceptable.
