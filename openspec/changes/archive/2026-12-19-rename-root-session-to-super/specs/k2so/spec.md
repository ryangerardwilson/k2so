## ADDED Requirements

### Requirement: The operator session is super

An agent the operator starts in the tmux session named `super` SHALL run unconfined and SHALL be recorded. `k2so harness peer open --super` SHALL open a peer of kind `super`. `k2so harness peer open --root` SHALL exit non-zero. The harness prompt for that agent SHALL call the session `super` and SHALL NOT call it `root`. A stored peer of kind `root` SHALL become kind `super`.

#### Scenario: A super peer is opened

- **WHEN** the operator runs `k2so harness peer open --super`
- **THEN** the command SHALL print a peer id and exit 0

#### Scenario: The old flag is refused

- **WHEN** the operator runs `k2so harness peer open --root`
- **THEN** the command SHALL exit non-zero
