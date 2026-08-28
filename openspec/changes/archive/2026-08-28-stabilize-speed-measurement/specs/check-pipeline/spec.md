## MODIFIED Requirements

### Requirement: Speed phase strictly sequential
The tool SHALL measure download speed only for alive nodes, one node at a time, by downloading a payload through its tunnel from the measurement target resolved by the selected speed provider (default: `cloudflare`) and recording steady-state throughput. Each measurement SHALL consume a short warm-up prefix from the same payload before starting its throughput sample; the warm-up SHALL count toward the requested payload, deadline, and progress, but SHALL not contribute bytes or elapsed time to the steady-state sample. The warm-up SHALL be no larger than 1 MiB and no larger than 10% of the effective payload size. If the body ends or its deadline expires before any post-warm-up bytes are received, a measurement with any received bytes SHALL remain valid using the received body bytes and body-read elapsed time. A download interrupted by the deadline after receiving post-warm-up bytes SHALL produce throughput from those sampled bytes; a provider secondary target SHALL be tried only when a primary attempt yields zero bytes. Connection, TLS, and response-header stages SHALL be bounded by the configured timeout, while the body transfer gets an additional budget of one second per MiB of the effective payload size — the requested size clamped to the selected provider's cap.

#### Scenario: Speed measured through tunnel
- **WHEN** an alive node enters the speed phase
- **THEN** its recorded speed reflects steady-state download bandwidth through its own tunnel against the target resolved by the selected provider, excluding the warm-up prefix

#### Scenario: No parallel speed tests
- **WHEN** multiple alive nodes await speed testing
- **THEN** each measurement starts only after the previous one finishes

#### Scenario: Startup delay does not dominate the sample
- **WHEN** two payload sizes use the same body stream rate and differ only by a fixed delay before the warm-up prefix
- **THEN** the reported throughput is calculated from the post-warm-up bytes and is not reduced in proportion to that fixed delay

#### Scenario: Deadline hits mid-download
- **WHEN** the body transfer is interrupted by its budget after receiving more than zero post-warm-up bytes
- **THEN** throughput is computed from the post-warm-up bytes and no provider fallback attempt is made

#### Scenario: Deadline hits during warm-up
- **WHEN** the body transfer is interrupted by its budget after receiving bytes but before receiving post-warm-up bytes
- **THEN** a valid throughput measurement is computed from all bytes received and no provider fallback attempt is made

#### Scenario: Large target with short probe timeout
- **WHEN** the requested payload size cannot complete within the configured timeout
- **THEN** the measurement continues until the body budget expires rather than being discarded

#### Scenario: Provider resolution failure
- **WHEN** the selected provider cannot resolve any target for the given region or server selection
- **THEN** the run aborts with a clear error naming the provider before any alive node is measured
