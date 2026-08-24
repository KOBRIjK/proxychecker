# Tasks: add-vless-checker-mvp

## 1. Project setup

- [x] 1.1 `go mod init`, add `github.com/xtls/xray-core` and Charm (`bubbletea`, `lipgloss`) dependencies; verify `go build ./...` succeeds
- [x] 1.2 Create package skeleton `internal/{node,subformat,engine,runner,ui}` and `cmd/proxychecker`; verify directories resolve as packages

## 2. Node record & subscription input

- [x] 2.1 Implement `node.Node{Name, Protocol, Params}`; verify it compiles and is referenced by subformat package
- [x] 2.2 Implement `vless://` link parser (uuid, flow, security/sni/fp/pbk/sid, type/path/host, remarks) with unit tests covering reality+vision, ws, grpc links; verify `go test ./internal/subformat`
- [x] 2.3 Implement classic base64 subscription format (`Detect` + `Parse`: base64 decode → per-line links, skip garbage lines) with unit tests; verify mixed valid/garbage case passes
- [x] 2.4 Add explicit format registry and "unrecognized input" error listing supported formats; verify error scenario via unit test
- [x] 2.5 Implement input resolution in CLI: fetch URL or accept direct links; verify against a local test fixture file served over HTTP

## 3. Tunnel engine

- [x] 3.1 Define `Engine` interface (`Protocol()`, `Start(n) (proxyAddr, stop, err)`) and explicit engine registry; verify unsupported protocol returns a typed "unsupported" result
- [x] 3.2 Implement VLESS outbound config builder from `Node.Params` with golden-file tests asserting exact fields for reality+vision, ws+path, grpc links; verify `go test ./internal/engine`
- [x] 3.3 Implement xray-core instance lifecycle: random free localhost SOCKS inbound, start, `stop()` cleanup; verify an instance starts and its SOCKS addr accepts a TCP connection
- [x] 3.4 Verify end-to-end tunnel through the engine using a local SOCKS-consuming HTTP request against a mock upstream (no real VLESS server needed); verify request round-trips

## 4. Check pipeline

- [x] 4.1 Implement availability phase: bounded parallel waves (~25), HTTP GET through tunnel, alive = any 2xx within ~8s timeout, per-node failure isolation; verify with fake engines returning success/timeout/error mix
- [x] 4.2 Implement speed phase: strictly sequential fixed-size download (`speed.cloudflare.com/__down?bytes=N`) through each alive node's endpoint, record Mbps, one retry with fallback URL on non-2xx; verify ordering of measurements is serial via instrumented fake endpoints
- [x] 4.3 Implement ranking: speed desc, dead appended after measured; verify unit test with mixed results including all-dead edge case (speed phase skipped, no crash)

## 5. Terminal UI

- [x] 5.1 Implement plain text renderer: final table (name, status, latency, Mbps), dead rows marked, static output; verify snapshot-style unit test
- [x] 5.2 Implement bubbletea TUI: availability progress bar, speed phase progress bar, final styled table with dimmed dead rows; verify manually with `go run . <fixture-sub-url>` in a terminal and piped output falls back to plain

## 6. Wiring & end-to-end

- [x] 6.1 Wire flags in `cmd/proxychecker` (`--wave-size`, `--speed-bytes`, `--timeout`); verify `go run . --help` renders usage
- [x] 6.2 Full run against a real subscription: confirm live progress, ranked table, dead servers grayed; verify by executing one real check end-to-end
