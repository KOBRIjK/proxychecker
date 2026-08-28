## MODIFIED Requirements

### Requirement: Cloudflare provider
The `cloudflare` provider SHALL resolve its download target from the single well-known endpoint using the existing byte-count URL shape, with the effective payload capped at its declared per-request limit. Because the endpoint rejects requested byte counts greater than 10 MiB and less than 20 MiB, a requested target in that interval SHALL use 20 MiB in the resolved URL while the pipeline SHALL continue reading no more than the effective requested payload size.

#### Scenario: Target resolved
- **WHEN** measurement starts with the cloudflare provider
- **THEN** the download URL follows the existing byte-count endpoint form

#### Scenario: Mid-range target normalized
- **WHEN** an effective cloudflare payload is greater than 10 MiB and less than 20 MiB
- **THEN** the resolved URL requests 20 MiB and the download consumes at most the effective payload size
