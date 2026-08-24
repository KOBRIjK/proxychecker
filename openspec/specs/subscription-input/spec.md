# subscription-input specification


## Purpose

Turns user input — a subscription URL or standalone share links — into protocol-neutral node records, so the rest of the tool never deals with raw link syntax. Format handling is pluggable: the classic base64-encoded VLESS list ships first, other subscription formats can be added later without affecting downstream phases.

## Requirements

### Requirement: Input accepts subscription URL or share links
The tool SHALL accept as input either a single subscription URL or one or more standalone share links (e.g. `vless://...`), given as command-line arguments.

#### Scenario: Subscription URL provided
- **WHEN** the user runs the tool with an `https://` subscription URL
- **THEN** the tool downloads the subscription body and parses it into node records

#### Scenario: Standalone links provided
- **WHEN** the user passes one or more `vless://` links directly
- **THEN** the tool parses each link into a node record without fetching anything

### Requirement: Classic base64 subscription parsing
The classic format parser SHALL decode a base64-encoded body containing one share link per line and produce a node record per link. Lines that are empty or unparsable SHALL be skipped rather than failing the whole run, provided at least one valid node remains.

#### Scenario: Valid base64 subscription
- **WHEN** the fetched body base64-decodes to a list of `vless://` links
- **THEN** every valid link becomes exactly one node record

#### Scenario: Mixed valid and garbage lines
- **WHEN** the decoded list contains some unparsable lines alongside valid links
- **THEN** valid links are kept, invalid ones are skipped, and the run proceeds

### Requirement: Protocol-neutral node records
Each parsed node SHALL be represented as a neutral record carrying at least a display name, a protocol identifier, and the raw parameters extracted from its source link. Parsing SHALL NOT interpret protocol semantics; parameter interpretation belongs to the protocol engine.

#### Scenario: Node record contents
- **WHEN** a `vless://` link with UUID, SNI, fingerprint and transport parameters is parsed
- **THEN** all of those parameters appear verbatim in the node record's parameter set

### Requirement: Unrecognized input fails clearly
When the input cannot be recognized as any supported format, the tool SHALL fail with a clear error naming the supported formats instead of producing zero nodes silently.

#### Scenario: Non-subscription content
- **WHEN** the fetched body decodes to content that matches no registered format
- **THEN** the tool exits with an error message listing the supported formats

#### Scenario: Empty result after fetch
- **WHEN** a subscription URL yields zero parsable nodes
- **THEN** the tool exits with an error stating that no servers were found
