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
The tool SHALL measure download speed only for alive nodes, one node at a time, by downloading a fixed-size payload through its tunnel and recording throughput.

#### Scenario: Speed measured through tunnel
- **WHEN** an alive node enters the speed phase
- **THEN** its recorded speed reflects download bandwidth through its own tunnel

#### Scenario: No parallel speed tests
- **WHEN** multiple alive nodes await speed testing
- **THEN** each measurement starts only after the previous one finishes

### Requirement: Ranked results include dead nodes
Final results SHALL list every input node sorted by measured speed descending; nodes without a speed measurement (dead) appear after all measured ones.

#### Scenario: Final ordering
- **WHEN** checking completes with both fast and slow servers plus some dead ones
- **THEN** the result list shows fastest-to-slowest among alive, followed by dead nodes

#### Scenario: All servers dead
- **WHEN** no node passes the availability phase
- **THEN** the tool reports zero alive results, skips the speed phase entirely, and still exits with a readable summary rather than crashing
