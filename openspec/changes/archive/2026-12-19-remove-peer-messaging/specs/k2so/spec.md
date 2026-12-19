## ADDED Requirements

### Requirement: Peers do not message each other

`k2so harness send`, `inbox`, `read`, `watch`, `reply`, `tasks`, `links`, and `link` SHALL be unknown commands. The harness prompt SHALL NOT tell an agent to message another peer. `k2so harness whoami` SHALL stay. `k2so harness task` SHALL stay, and it SHALL open a Session on a `[[task]]` repo rather than message another pane. Peer ids and `k2so fork` SHALL stay.

#### Scenario: A send is unknown

- **WHEN** an agent runs `k2so harness send r2d2 1 report`
- **THEN** the command SHALL exit 2
