# k2so Specification

## Purpose
k2so is the harness CLI. It launches coding agents and brokers their writes. c3po remains the tooling CLI.

## Requirements

### Requirement: k2so is the harness command

`k2so` SHALL print its version for `k2so version`. `k2so help` SHALL name the harness commands and SHALL say that tool commands stay on `c3po`. `k2so harness`, `k2so claude`, `k2so codex`, `k2so grok`, and `k2so fork` SHALL run the harness. An unknown command SHALL exit 2.

The harness config SHALL be `$XDG_CONFIG_HOME/k2so/config.toml`, or `~/.config/k2so/config.toml` when `XDG_CONFIG_HOME` is unset or relative. When that file is absent and `~/.config/c3po/harness/config.toml` exists, k2so SHALL read that earlier file. Session state SHALL live under `$XDG_STATE_HOME/k2so/harness`. Sockets SHALL live under `$XDG_RUNTIME_DIR/k2so/harness`.

The repository SHALL NOT hardcode a personal home directory, token, or machine name.

#### Scenario: Version is the release alone

- **WHEN** the operator runs `k2so version`
- **THEN** the command SHALL print the semantic version and exit 0

#### Scenario: Help leaves tools on c3po

- **WHEN** the operator runs `k2so help`
- **THEN** the text SHALL name `k2so`
- **AND** the text SHALL say tool commands stay on `c3po`
