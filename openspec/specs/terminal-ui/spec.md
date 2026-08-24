# terminal-ui specification


## Purpose

Shows checking progress live and presents the final ranking readably: a rich TUI when attached to a terminal, plain text otherwise. Presentation only — it never influences check outcomes.

## Requirements

### Requirement: Live progress display
When stdout is a terminal, the tool SHALL show live progress for each phase: how many nodes have been processed out of the total for availability, and the same for speed testing, updating in place.

#### Scenario: Progress during availability phase
- **WHEN** the availability wave is processing 100 nodes
- **THEN** the display shows the running count of checked nodes and updates as results arrive

#### Scenario: Phase transition
- **WHEN** all nodes are checked and speed testing begins
- **THEN** progress switches to the speed phase with its own count of alive nodes

### Requirement: Final results table
The tool SHALL print a final table listing every node's name, liveness status, latency, and measured speed, ordered per the pipeline ranking; dead nodes SHALL be visually distinguished (dimmed/grayed) from alive ones.

#### Scenario: Table after completion
- **WHEN** both phases finish
- **THEN** the table shows fastest servers first and dead servers grayed at the bottom

### Requirement: Plain output without TTY
When stdout is not a terminal, the tool SHALL emit plain text (no interactive redraws, no ANSI cursor control) while keeping the same final table content.

#### Scenario: Piped to a file
- **WHEN** the tool's output is redirected or piped
- **THEN** the same ranked summary is written as static plain text
