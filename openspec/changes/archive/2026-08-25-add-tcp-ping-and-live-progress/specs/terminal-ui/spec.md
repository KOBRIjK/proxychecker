# terminal-ui delta

## MODIFIED Requirements

### Requirement: Live progress display
When stdout is a terminal, the tool SHALL show live progress for each phase: how many nodes have been processed out of the total for availability, and the same for speed testing, updating in place. Each phase bar SHALL render immediately when its phase starts at 0/N — not only after the first check completes.

#### Scenario: Progress during availability phase
- **WHEN** the availability wave is processing 100 nodes
- **THEN** the display shows the running count of checked nodes and updates as results arrive

#### Scenario: Phase transition
- **WHEN** all nodes are checked and speed testing begins
- **THEN** the speed bar appears immediately showing 0 out of the number of alive nodes

## ADDED Requirements

### Requirement: In-flight activity indicator
While checks are running, the tool SHALL animate an activity indicator (spinner) so that in-flight work is distinguishable from a frozen interface.

#### Scenario: Spinner during work
- **WHEN** checks are executing and no new results have arrived recently
- **THEN** the indicator keeps animating until the run finishes

### Requirement: Live per-server download progress
During each speed measurement the tool SHALL show a dedicated line with the name of the server being measured, bytes downloaded out of the target payload size, and the instantaneous download rate; the line updates while the transfer progresses and moves on to the next server afterwards.

#### Scenario: Download in progress
- **WHEN** a server's payload is being downloaded through its tunnel
- **THEN** the line shows that server's name, transferred bytes against the target, and current Mbps

#### Scenario: Measurement completes
- **WHEN** a measurement finishes
- **THEN** progress switches to the next alive server's detail line
