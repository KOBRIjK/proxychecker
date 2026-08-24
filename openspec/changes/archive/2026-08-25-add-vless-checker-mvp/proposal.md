# Proposal: add-vless-checker-mvp

## Why

The user maintains VLESS subscriptions (up to ~100 servers) and has no quick way to answer "which servers are alive right now and which is fastest?". Manual checking through a proxy client is slow and gives no comparable numbers. A dedicated CLI/TUI tool turns this into one command.

## What Changes

- Introduce a new Go CLI/TUI application (`proxychecker`) that:
  - Accepts a subscription URL (classic base64-encoded `vless://` list) or individual `vless://` links as input.
  - Checks server availability by establishing a real tunnel per node (embedded xray-core) and issuing an HTTP request through it; any 2xx response = alive.
  - Measures download speed for alive nodes via a fixed-size HTTP download through the tunnel (sequential, to avoid channel contention).
  - Presents progress and final results: table sorted by speed descending, dead servers shown grayed out.
- Architecture provides two extension points so future work adds new pieces without rework:
  - Subscription **formats** (parser registry; classic base64-vless first, e.g. Clash YAML later).
  - Tunnel **protocols/engines** (engine registry returning a local SOCKS endpoint per node; xray-core/VLESS now, e.g. Amnezia/WG later).
- Out of scope for MVP: Clash/Mihomo YAML subscriptions, non-VLESS protocols (vmess/trojan/ss/amnezia), `xhttp` transport, automatic client config updates, continuous monitoring daemon mode.

## Capabilities

### New Capabilities

- `subscription-input`: Fetching and parsing input — subscription URLs and standalone share links — into protocol-neutral node records; pluggable format detection/parsing with the classic base64-vless format as the first implementation.
- `tunnel-engine`: Starting a real tunnel for a parsed node and exposing it as a local proxy endpoint; pluggable engine registry with embedded xray-core (VLESS, Reality/uTLS, tcp/ws/grpc transports) as the first implementation.
- `check-pipeline`: The two-phase checking flow — parallel availability waves (any 2xx within timeout) followed by strictly sequential speed measurement of alive nodes — producing ranked results including dead nodes.
- `terminal-ui`: Progress display during both phases and the final results table (sorted by speed, dead rows dimmed), with plain-text output when stdout is not a TTY.

### Modified Capabilities

(none)

## Impact

- New codebase in an empty repository (Go module, `cmd/proxychecker`, `internal/{node,subformat,engine,runner,ui}`).
- New dependencies: `github.com/xtls/xray-core` (embedded tunnel core), Charm libraries (`bubbletea`, `lipgloss`, possibly `bubbles`) for TUI.
- No existing code, APIs, or systems affected (greenfield).
