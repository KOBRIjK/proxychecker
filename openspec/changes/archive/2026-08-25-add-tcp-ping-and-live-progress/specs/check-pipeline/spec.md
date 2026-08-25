# check-pipeline delta

## MODIFIED Requirements

### Requirement: Speed phase strictly sequential
The tool SHALL measure download speed only for alive nodes, one node at a time, by downloading a fixed-size payload through its tunnel and recording throughput. A download interrupted by the deadline after receiving any bytes SHALL still produce a valid throughput measurement from the bytes received; the fallback URL SHALL be tried only when a primary attempt yields zero bytes. Connection, TLS, and response-header stages SHALL be bounded by the configured timeout, while the body transfer gets an additional budget of one second per MiB of the target payload.

#### Scenario: Speed measured through tunnel
- **WHEN** an alive node enters the speed phase
- **THEN** its recorded speed reflects download bandwidth through its own tunnel

#### Scenario: No parallel speed tests
- **WHEN** multiple alive nodes await speed testing
- **THEN** each measurement starts only after the previous one finishes

#### Scenario: Deadline hits mid-download
- **WHEN** the body transfer is interrupted by its budget after receiving more than zero bytes
- **THEN** throughput is computed from the bytes received and no fallback attempt is made

#### Scenario: Large target with short probe timeout
- **WHEN** the requested payload size cannot complete within the configured timeout
- **THEN** the measurement continues until the body budget expires rather than being discarded

## ADDED Requirements

### Requirement: TCP round-trip per node
For each checked node that exposes a direct network endpoint, the pipeline SHALL additionally measure a best-effort pure TCP connection round-trip time (single connect, immediate close) before starting tunnel work. This metric is informational: its failure MUST NOT affect the liveness verdict, and nodes without a usable endpoint simply omit it.

#### Scenario: Endpoint reachable
- **WHEN** a TCP connect to the node's address and port succeeds
- **THEN** the measured round-trip time is reported alongside the tunnel latency

#### Scenario: Endpoint unreachable or absent
- **WHEN** the TCP connect fails or the node has no direct endpoint
- **THEN** the metric is left empty and checking proceeds unchanged
