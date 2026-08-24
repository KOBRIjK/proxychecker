# tunnel-engine specification


## Purpose

Starts a real tunnel for a parsed node and exposes it to the rest of the tool as a local proxy endpoint, so availability and speed checks are protocol-agnostic. Engine selection is pluggable: embedded xray-core speaking VLESS ships first; other protocols (e.g. Amnezia/WG) can be added later without touching the checking pipeline.

## Requirements

### Requirement: Real tunnel per node
For each node, the engine SHALL establish a working tunnel using the node's parameters and expose it as a local proxy endpoint address that ordinary HTTP clients can use. Liveness SHALL be judged by traffic through this tunnel, not by bare TCP connectivity.

#### Scenario: Alive server
- **WHEN** a tunnel is started for a reachable VLESS server and an HTTP request is sent through its local endpoint
- **THEN** the response from the remote target comes back through the tunnel

#### Scenario: Dead server
- **WHEN** a tunnel cannot relay traffic because the server is unreachable or rejects the connection
- **THEN** HTTP requests through the local endpoint fail within the configured timeout

### Requirement: VLESS parameters honored
The VLESS engine SHALL honor all security- and transport-relevant parameters from the source link: UUID, flow, TLS/Reality settings (SNI, fingerprint, public key, short ID), and supported transports (at minimum tcp, ws, grpc). Dropping or misinterpreting any of these SHALL be treated as a defect, since it produces false "dead" results.

#### Scenario: Reality server with uTLS fingerprint
- **WHEN** a node specifies Reality with an SNI and a browser fingerprint
- **THEN** the tunnel is established with those exact values

#### Scenario: WebSocket transport
- **WHEN** a node specifies `ws` transport with a path
- **THEN** the tunnel connects over WebSocket to that path

### Requirement: Per-node failure isolation
An engine failure for one node (bad parameters, unsupported transport, port conflict) SHALL be reported as that node's failure and MUST NOT abort the whole run.

#### Scenario: One broken link among many
- **WHEN** one node has malformed parameters that prevent tunnel startup
- **THEN** that node is marked failed and every other node is still checked

### Requirement: Unsupported protocol reported
A node whose protocol matches no registered engine SHALL be reported as unsupported and excluded from checking, without failing the run.

#### Scenario: Non-VLESS link in subscription
- **WHEN** the input contains a share link whose protocol has no engine
- **THEN** that node is listed as unsupported while remaining nodes are checked normally
