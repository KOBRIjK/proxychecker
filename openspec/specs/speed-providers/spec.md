# speed-providers specification


## Purpose

Lets the user choose where download speed is measured from: a registry of pluggable providers selected by CLI flags, each resolving a concrete download target (URL and size cap) for the pipeline. Ships with `cloudflare` (default, 100 MiB cap), `speedtest` (Ookla server list with region/server selection), and `url` (arbitrary direct URL).

## Requirements

### Requirement: Provider selection by flag
The tool SHALL select the speed provider via a command-line flag; unknown names SHALL fail fast with an error listing available providers. The default SHALL be `cloudflare`, preserving current behavior when no flags are given.

#### Scenario: Default invocation
- **WHEN** the user runs a check without provider flags
- **THEN** measurement uses the cloudflare provider exactly as before

#### Scenario: Unknown provider name
- **WHEN** an unrecognized provider name is passed
- **THEN** the tool exits with an error listing all registered provider names

### Requirement: Provider caps clamp requested size
Each provider SHALL declare its maximum payload per request; the effective payload size SHALL be the requested size clamped to that cap, and clamping SHALL be reported to the user.

#### Scenario: Cloudflare cap
- **WHEN** more than the cloudflare provider's cap is requested
- **THEN** the effective size equals the cap and the user sees a note about it

#### Scenario: Within cap
- **WHEN** the requested size does not exceed the provider cap
- **THEN** the requested size is used unchanged

### Requirement: Cloudflare provider
The `cloudflare` provider SHALL resolve its download target from the single well-known endpoint using the existing byte-count URL shape, with the effective payload capped at its declared per-request limit. Because the endpoint rejects requested byte counts greater than 10 MiB and less than 20 MiB, a requested target in that interval SHALL use 20 MiB in the resolved URL while the pipeline SHALL continue reading no more than the effective requested payload size.

#### Scenario: Target resolved
- **WHEN** measurement starts with the cloudflare provider
- **THEN** the download URL follows the existing byte-count endpoint form

#### Scenario: Mid-range target normalized
- **WHEN** an effective cloudflare payload is greater than 10 MiB and less than 20 MiB
- **THEN** the resolved URL requests 20 MiB and the download consumes at most the effective payload size

### Requirement: Speedtest provider with region selection
The `speedtest` provider SHALL fetch candidate servers from the public Ookla/speedtest.net server-list API and resolve one download target. The user SHALL be able to narrow candidates by a region filter matched case-insensitively against country code, country name, city, and sponsor; or pin an exact server by id. When no filter is given, the provider SHALL pick the candidate with the lowest TCP connect time among the fetched candidates.

#### Scenario: Region filter matches
- **WHEN** a region string like `PL` or `warsaw` is provided
- **THEN** only servers whose metadata contains that substring are considered

#### Scenario: Server pinned by id
- **WHEN** a specific server id is provided
- **THEN** exactly that server is used regardless of region filter

#### Scenario: Auto selection without filter
- **WHEN** neither region nor server id is provided
- **THEN** the candidate with the lowest measured TCP connect time wins

#### Scenario: No candidates after filtering
- **WHEN** the fetched server list has no match for the given region or id
- **THEN** the provider fails with an error naming the filter so the run can abort before measurements start

### Requirement: Direct URL provider
The `url` provider SHALL use any direct HTTPS/HTTP URL supplied by the user as the download target, byte-capped by the requested payload size, with no declared provider cap beyond it.

#### Scenario: Custom URL used
- **WHEN** a direct URL is passed with the url provider
- **THEN** the download reads at most the requested number of bytes from that URL

### Requirement: Selected target visible during measurement
While measuring, the tool SHALL make the resolved target identifiable in the progress detail line — at minimum the provider name, plus the chosen server label when the provider resolves among multiple targets.

#### Scenario: Detail line during speedtest measurement
- **WHEN** the speedtest provider measures through a node against a chosen server
- **THEN** the live detail line shows the provider and that server's label
