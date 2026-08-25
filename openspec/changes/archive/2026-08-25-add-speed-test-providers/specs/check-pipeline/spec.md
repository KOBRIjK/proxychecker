# check-pipeline delta

## MODIFIED Requirements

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
