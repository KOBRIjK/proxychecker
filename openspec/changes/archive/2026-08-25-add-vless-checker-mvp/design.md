# Design: add-vless-checker-mvp

## Context

Greenfield Go CLI. See proposal.md for motivation. Hard constraints from exploration: up to ~100 nodes per run; alive = any 2xx; speed tests must not overlap (shared uplink); single static binary strongly preferred.

## Goals / Non-Goals

**Goals:**
- Two clean extension points: subscription formats and tunnel protocols/engines, decoupled through a neutral node record.
- Real-tunnel checks (traffic through the tunnel), not TCP-port heuristics.
- One command, readable results, honest numbers.

**Non-Goals:**
- Daemon mode / continuous monitoring, result history, alerting.
- Auto-updating the user's proxy client config.
- Clash/Mihomo YAML subscriptions and non-VLESS protocols in MVP (interfaces anticipate them).

## Decisions

### D1: Neutral node record as the only shared currency
`node.Node{Name, Protocol string, Params map[string]string}`. Parsers fill it verbatim from links; engines interpret their own params. Formats never learn protocol semantics; engines never see raw link syntax. Alternative considered — typed per-protocol structs passed around — rejected: every new protocol would then touch parser, pipeline and UI.

### D2: Registries are explicit slices, no plugin magic
`subformat.All = []Format{...}`, `engine.All = []Engine{...}` declared in one file each. `init()`-based registration rejected: implicit ordering and harder to read for a tool with a handful of implementations.

```go
type Format interface {
    Detect(body []byte) bool
    Parse(body []byte) ([]node.Node, error)
}
type Engine interface {
    Protocol() string                       // matches Node.Protocol
    Start(n node.Node) (proxyAddr string, stop func(), err error)
}
```

### D3: Engine returns a local proxy endpoint, not an abstraction of tunnels
The engine's entire contract downstream is "a local SOCKS5 addr + stop". Availability and speed phases use plain HTTP client over that endpoint, so any future engine (Amnezia/WG via wireguard-go, etc.) inherits both phases for free. Alternative — embedding xray-core's dialer types into pipeline APIs — rejected: couples pipeline to one core.

### D4: Embedded xray-core library, ephemeral config per node
Import `github.com/xtls/xray-core` as a library; per checked node build a minimal config (one SOCKS inbound on a random free localhost port + one VLESS outbound built from Params) and start a short-lived instance. Alternatives: shelling out to an `xray` binary (external install requirement, worse distribution) or wrapping mihomo + its REST API (extra moving process, foreign config format). Library embed wins on single-binary distribution and lifecycle control. Reality/uTLS/ws/grpc params map 1:1 to outbound JSON fields.

### D5: Availability = HTTP GET through tunnel, 2xx verdict, ~8s timeout
Any 2xx counts (per spec). Timeout budget covers tunnel handshake + request. Concurrency wave default ~25 (configurable flag): keeps 100-node runs fast without saturating local resources. Bare TCP-connect pre-check deliberately omitted — open ports ≠ working proxies, adds code for no verdict improvement.

### D6: Speed = fixed-size download from Cloudflare endpoint
`https://speed.cloudflare.com/__down?bytes=N` (~10–25 MB default) through the tunnel; throughput = bytes/elapsed. Sequential by design (spec). Ookla-style multi-phase speedtest rejected: minutes per node × dozens of nodes vs. seconds here, and the proxy is nearly always the bottleneck anyway.

### D7: bubbletea/lipgloss TUI with plain fallback
Charm stack for two phase progress bars + final table (dead rows dimmed). Non-TTY stdout automatically renders static plain table (standard `IsTerminal` check). No persistence layer — output is the artifact; `--json` flag can come later if ever needed.

### Package layout

```
cmd/proxychecker/        flags, wiring
internal/node/           neutral record
internal/subformat/      Format iface, registry, classic base64-vless parser
internal/engine/         Engine iface, registry, xray-core impl + outbound builder
internal/runner/         availability waves, sequential speed phase, ranking
internal/ui/             bubbletea model, plain renderer
```

## Risks / Trade-offs

- [VLESS param mapping bugs → false "dead" servers] → golden-link unit tests: parse representative links (reality+vision, ws, grpc) and assert exact outbound config fields.
- [Cloudflare download blocked/slow from some exits] → make bytes count and URL flags; if a node returns non-2xx on the speed target, retry once with a fallback URL before recording failure.
- [100 concurrent xray instances would be heavy] → bounded waves (D5); instances are short-lived and freed after each node.
- [xray-core as library has thin documentation] → its own config JSON schema is well documented; we generate exactly that.
