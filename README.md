# proxychecker

A CLI/TUI tool that checks VLESS proxy subscriptions: which servers are alive right now, and which one is the fastest — in a single command.

It parses classic base64-encoded VLESS subscription URLs (or standalone `vless://` links), establishes a **real tunnel** per server using an embedded xray-core, and judges each server by actual traffic through it — not by open ports.

## Features

- **Availability check** — parallel waves of HTTPS probes through each tunnel; any 2xx response means alive
- **Speed measurement** — fixed-size download through each alive tunnel, strictly sequential so results are comparable; final Mbps uses the post-warm-up body rate and interrupted transfers still produce valid numbers from received bytes
- **TCP RTT column** — raw network round-trip to the server, separate from tunnel handshake overhead
- **TUI progress** — live phase bars with spinner and per-server download progress (bytes + instantaneous Mbps); falls back to plain text when piped
- **Ranked results** — fastest first, dead servers grayed out with failure reasons
- **Pluggable speed providers** — Cloudflare (default), Ookla/speedtest.net with region/server selection, or any direct URL
- Single static binary, no external dependencies

## Install

Grab a binary from [Releases](https://github.com/biohedge/proxychecker/releases), or build it yourself:

```sh
go install github.com/biohedge/proxychecker/cmd/proxychecker@latest
# or
make build && ./bin/proxychecker --version
```

Requires Go 1.26+ to build.

## Usage

```sh
# full check of a subscription (availability → speed → ranked table)
proxychecker https://example.com/subscription

# direct links work too
proxychecker 'vless://uuid@host:443?type=tcp&security=reality&pbk=...&sni=...#my-server'

# larger payload, tighter timeout, single-threaded waves
proxychecker -speed-mb 100 -timeout 5s -wave-size 1 <sub-url>
```

Typical output:

```
SERVER                TCP    PING     SPEED      STATUS
🇫🇮 Helsinki@FastNet   40ms   313ms    207.0 Mbps  ALIVE
🇩🇪 Berlin-2@FastNet   81ms   225ms    140.3 Mbps  ALIVE
old-broken            -      -        -           DEAD (context deadline exceeded)
```

`TCP` is the pure network round-trip to the server; `PING` is time-to-first-byte of a full HTTPS request through the tunnel (~4–6 round trips plus Reality/TLS handshakes).

### Flags

| Flag | Default | Description |
|---|---|---|
| `-wave-size` | `25` | parallel availability checks |
| `-speed-mb` | `15` | total speed test payload size, MiB; the first up to 1 MiB or 10% is warm-up and excluded from final Mbps |
| `-timeout` | `8s` | per-check timeout (connect + headers) |
| `-speed-provider` | `cloudflare` | `cloudflare` \| `speedtest` \| `url` |
| `-speed-region` | | region filter: country code/name, city or sponsor substring |
| `-speed-server` | | pin an exact speedtest server id |
| `-speed-url` | | direct URL for the `url` provider (implies it) |

### Speed providers

```sh
# default: Cloudflare (capped at 100 MiB per request, larger sizes are clamped)
proxychecker -speed-mb 50 <sub-url>

Cloudflare rejects request sizes between 10 and 20 MiB. For those sizes the provider requests a 20 MiB response while the checker still reads only the requested number of bytes.

# Ookla/speedtest.net: pick servers by region, auto-select lowest TCP RTT
proxychecker -speed-provider speedtest -speed-region PL <sub-url>

# pin an exact server id from the list
proxychecker -speed-provider speedtest -speed-server 46685 <sub-url>

# measure against any direct URL
proxychecker -speed-provider url -speed-url https://mirror.example.com/1GB.bin <sub-url>
```

## Development

```sh
make build      # bin/proxychecker (version injected from git)
make test       # unit + e2e tests
make test-unit  # unit tests only
make test-e2e   # real tunnel round-trip via embedded xray-core (client ↔ local VLESS server ↔ HTTP upstream)
make lint       # go vet + gofmt check
```

Pushes to `master` run lint/tests and upload binaries for linux/darwin/windows (amd64/arm64) as workflow artifacts. Pushing a `v*` tag additionally publishes them as a GitHub Release.

## How liveness is decided

A node is **alive** only if an HTTP GET through its tunnel returns any 2xx within the timeout. A bare TCP connect is reported separately but never counts as availability — plenty of open ports belong to dead proxies.
