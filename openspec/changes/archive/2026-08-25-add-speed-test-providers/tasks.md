# Tasks: add-speed-test-providers

## 1. Provider core

- [x] 1.1 Create `internal/speed`: `Provider`/`Target` types, `Providers` registry, `Find(name)` with unknown-provider error listing names; verify unit test for lookup and error text
- [x] 1.2 Implement `Cloudflare{}` provider (byte-count URL, Cap=100 MiB, OVH secondary); verify cap-clamp unit test
- [x] 1.3 Implement `DirectURL{}` provider from `--speed-url` (no cap beyond requested size); verify unit test
- [x] 1.4 Implement `Speedtest{}`: fetch server-list JSON (httptest-faked in tests), region substring filter, pinned-id override, auto-pick by lowest TCP connect time; verify all four scenarios via fakes
- [x] 1.5 Build download URL from chosen server host/port and verify byte-capping through the existing LimitReader path

## 2. Pipeline & CLI wiring

- [x] 2.1 Replace runner URL constants with resolved `speed.Target` + secondary; keep partial-download and zero-byte fallback semantics; update existing runner tests to inject fake targets
- [x] 2.2 Resolve provider once before speed phase; abort run with clear error when resolution fails; verify pre-phase failure scenario
- [x] 2.3 Wire flags `--speed-provider`, `--speed-region`, `--speed-server`, `--speed-url` in cmd; `--speed-url` implies `url` provider; verify `--help` and unknown-provider error output
- [x] 2.4 Surface clamping note when requested size exceeds provider cap; verify warning appears once per run

## 3. UI

- [x] 3.1 Flow provider Label into the live detail line ("⠋ <node> · <label> · 3.2/8.0 MiB · 41 Mbps"); verify via pty capture against real subscription with both cloudflare and speedtest providers

## 4. End-to-end

- [x] 4.1 Full run defaults unchanged (cloudflare): confirm identical behavior plus cap note only when clamped
- [x] 4.2 Full run `-speed-provider speedtest -speed-region PL`: confirm server list fetch, chosen-server label in detail line, ranked results comparable to cloudflare run
