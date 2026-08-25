# check-pipeline specification


## Purpose

Runs the two-phase checking flow over parsed nodes — parallel availability, then sequential speed measurement of alive nodes — and produces ranked results. The pipeline works only with local proxy endpoints, so it is independent of subscription formats and tunnel protocols.

## Requirements

### Requirement: Availability phase
The tool SHALL check nodes for availability in parallel waves (bounded concurrency), starting a real tunnel per node and issuing an HTTP request through it. A node SHALL be judged alive if the request returns any HTTP 2xx status within the timeout; timeouts, connection errors, non-2xx responses, or tunnel startup failures mark it dead.

#### Scenario: Mixed liveness results
- **WHEN** 100 nodes are checked and some return 2xx while others time out
- **THEN** exactly the 2xx nodes are marked alive and proceed to speed testing

#### Scenario: Concurrency bounded
- **WHEN** more nodes are pending than the configured wave size
- **THEN** at most that many tunnels run concurrently at any moment

### Requirement: Speed phase strictly sequential
The tool SHALL measure download speed only for alive nodes, one node at a time, by downloading a payload through its tunnel from the measurement target resolved by the selected speed provider (default: `cloudflare`) and recording throughput. A download interrupted by the deadline after receiving any bytes SHALL still produce a valid throughput measurement from the bytes received; a provider secondary target SHALL be tried only when a primary attempt yields zero bytes. Connection, TLS, and response-header stages SHALL be bounded by the configured timeout, while the body transfer gets an additional budget of one second per MiB of the effective payload size — the requested size clamped to the selected provider's cap.

#### Scenario: Speed measured through tunnel
- **WHEN** an alive node enters the speed phase
- **THEN** its recorded speed reflects download bandwidth through its own tunnel against the target resolved by the selected provider

#### Scenario: No parallel speed tests
- **WHEN** multiple alive nodes await speed testing
- **THEN** each measurement starts only after the previous one finishes

#### Scenario: Deadline hits mid-download
- **WHEN** the body transfer is interrupted by its budget after receiving more than zero bytes
- **THEN** throughput is computed from the bytes received and no fallback attempt is made

#### Scenario: Large target with short probe timeout
- **WHEN** the requested payload size cannot complete within the configured timeout
- **THEN** the measurement continues until the body budget expires rather than being discarded

#### Scenario: Provider resolution failure
- **WHEN** the selected provider cannot resolve any target for the given region or server selection
- **THEN** the run aborts with a clear error naming the provider before any alive node is measured

### Requirement: TCP round-trip per node
For each checked node that exposes a direct network endpoint, the pipeline SHALL additionally measure a best-effort pure TCP connection round-trip time (single connect, immediate close) before starting tunnel work. This metric is informational: its failure MUST NOT affect the liveness verdict, and nodes without a usable endpoint simply omit it.

#### Scenario: Endpoint reachable
- **WHEN** a TCP connect to the node's address and port succeeds
- **THEN** the measured round-trip time is reported alongside the tunnel latency

#### Scenario: Endpoint unreachable or absent
- **WHEN** the TCP connect fails or the node has no direct endpoint
- **THEN** the metric is left empty and checking proceeds unchanged

### Requirement: Ranked results include dead nodes
Final results SHALL list every input node sorted by measured speed descending; nodes without a speed measurement (dead) appear after all measured ones.

#### Scenario: Final ordering
- **WHEN** checking completes with both fast and slow servers plus some dead ones
- **THEN** the result list shows fastest-to-slowest among alive, followed by dead nodes

#### Scenario: All servers dead
- **WHEN** no node passes the availability phase
- **THEN** the tool reports zero alive results, skips the speed phase entirely, and still exits with a readable summary rather than crashing
