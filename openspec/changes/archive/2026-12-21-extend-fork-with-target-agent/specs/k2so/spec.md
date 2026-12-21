## MODIFIED Requirements

### Requirement: k2so is the harness command

`k2so` SHALL print its version for `k2so version`. `k2so help` SHALL name the harness commands and SHALL say that tool commands stay on `c3po`. `k2so harness`, `k2so claude`, `k2so codex`, `k2so grok`, `k2so agy`, and `k2so fork` SHALL run the harness. `k2so continue` SHALL NOT be a command. An unknown command SHALL exit 2.

The harness config SHALL be `$XDG_CONFIG_HOME/k2so/config.toml`, or `~/.config/k2so/config.toml` when `XDG_CONFIG_HOME` is unset or relative. When that file is absent and `~/.config/c3po/harness/config.toml` exists, k2so SHALL read that earlier file. Session state SHALL live under `$XDG_STATE_HOME/k2so/harness`. Sockets SHALL live under `$XDG_RUNTIME_DIR/k2so/harness`.

The repository SHALL NOT hardcode a personal home directory, token, or machine name.

#### Scenario: Version is the release alone

- **WHEN** the operator runs `k2so version`
- **THEN** the command SHALL print the semantic version and exit 0

#### Scenario: Help leaves tools on c3po

- **WHEN** the operator runs `k2so help`
- **THEN** the text SHALL name `k2so`
- **AND** the text SHALL say tool commands stay on `c3po`
- **AND** the text SHALL NOT list `k2so continue`

#### Scenario: Continue is not a command

- **WHEN** the operator runs `k2so continue abc 1 claude`
- **THEN** the command SHALL exit 2

### Requirement: Antigravity is a launchable harness agent

`agy` SHALL be a launchable harness profile alongside `claude`, `codex`, and `grok`, started with `k2so agy`. Its writable state SHALL be `~/.gemini/antigravity-cli` and `~/.gemini/config`, with `~/.gemini/antigravity-cli/settings.json`, `~/.gemini/config/AGENTS.md`, `~/.gemini/config/skills`, `~/.gemini/config/mcp_config.json`, and `~/.agents/skills` locked read-only.

For a confined `agy` Session, the broker SHALL serve a Secret Service D-Bus proxy on a socket inside that Session's socket directory and SHALL expose only that proxy socket via `DBUS_SESSION_BUS_ADDRESS`. The host session bus SHALL stay hidden and unreachable from the Session. The proxy SHALL allow only lookups and stores for Antigravity's keyring item (`service=gemini`, `username=antigravity`) and SHALL refuse every other keyring item, delete request, and D-Bus service.

Inside any confined Session, the `agy` shim SHALL keep running `k2so harness agy` through the broker. Two-argument `k2so fork <session> <position>` SHALL keep refusing `agy`.

#### Scenario: A confined agy Session signs in through the scoped keyring proxy

- **GIVEN** a confined `agy` Session and a host keyring holding the `gemini`/`antigravity` token
- **WHEN** `agy` queries `org.freedesktop.secrets` over its Session `DBUS_SESSION_BUS_ADDRESS`
- **THEN** the broker proxy SHALL return the `gemini`/`antigravity` secret
- **AND** the broker proxy SHALL refuse queries for any other keyring service or D-Bus destination
- **AND** the host session bus socket SHALL stay unreachable from the Session

#### Scenario: k2so fork still refuses agy

- **GIVEN** peer `abc 1` runs a live `agy` Session
- **WHEN** the operator runs `k2so fork abc 1`
- **THEN** the command SHALL exit non-zero and SHALL NOT start an agent

## ADDED Requirements

### Requirement: k2so fork supports an optional target agent

`k2so fork <session> <position>` SHALL remain the two-argument same-agent this-pane fork for `claude`, `codex`, and `grok`.

`k2so fork <session> <position> <agent>` (and its internal validation mode `k2so fork --check <session> <position> <agent>`) SHALL accept only `claude`, `grok`, `agy`, or `codex` as `<agent>`. It SHALL refuse, exiting non-zero and creating no Session or worktree: a missing or extra argument, a non-positive position, an unknown agent, `super` as `<session>`, running inside a harness Session (`C3PO_SESSION` set), running outside tmux (unless `--check` is set), an address with no live `claude`, `grok`, `agy`, or `codex` Session, a source worktree with no conversation, and (for handoff) a source conversation with no usable user or assistant turns.

When `--check` is set and the source is valid, `k2so fork` SHALL exit 0 without opening a Session, creating a worktree, or starting an agent.

When `<agent>` matches the source agent for `claude`, `codex`, or `grok`, `k2so fork <session> <position> <agent>` SHALL use that CLI's native fork (`--resume <id> --fork-session` for `claude` and `grok`, `fork <id>` for `codex`) in a new Session and worktree from the source repository, leaving the source Session and worktree untouched.

When `<agent>` differs from the source agent, or when forking `agy` as `agy`, `k2so fork <session> <position> <agent>` SHALL NOT pass one CLI's session id to another CLI and SHALL NOT pass `--conversation` or `--resume` to `agy`. It SHALL extract only the user and assistant text turns from the source CLI's conversation store, SHALL redact credentials, tokens, and secrets before constructing the opening prompt, SHALL bound the prompt size, and SHALL start the target CLI in a new Session and worktree from the source repository with that handoff as its opening interactive prompt (`-- <prompt>` for `claude`, `codex`, and `grok`; `--prompt-interactive <prompt>` for `agy`).

#### Scenario: Same-agent claude named fork uses native fork

- **GIVEN** peer `abc 1` runs a live `claude` Session with conversation `c-1`
- **WHEN** `k2so fork abc 1 claude` runs in another pane
- **THEN** `k2so` SHALL start `claude --resume c-1 --fork-session` in a new Session and worktree from the source repo
- **AND** it SHALL copy the source transcript into the new worktree's Claude project directory

#### Scenario: Cross-agent fork hands off redacted user and assistant turns

- **GIVEN** peer `abc 1` runs a live `grok` Session with user and assistant turns and tool output containing a token
- **WHEN** `k2so fork abc 1 agy` runs in another pane
- **THEN** `k2so` SHALL start `agy --prompt-interactive <handoff>` in a new Session and worktree from the source repo
- **AND** `<handoff>` SHALL include the user and assistant turns without tool output or the token
- **AND** `k2so` SHALL NOT pass the Grok session id to `agy`

#### Scenario: Forking agy as agy hands off instead of attaching the live conversation

- **GIVEN** peer `abc 1` runs a live `agy` Session with a recorded conversation under `~/.gemini/antigravity-cli`
- **WHEN** `k2so fork abc 1 agy` runs in another pane
- **THEN** `k2so` SHALL start `agy --prompt-interactive <handoff>` in a new Session and worktree
- **AND** it SHALL NOT pass `--conversation` or `--resume`

#### Scenario: Fork check validates without creating a Session

- **GIVEN** peer `abc 1` runs a live `codex` Session with a conversation
- **WHEN** `k2so fork --check abc 1 claude` runs
- **THEN** it SHALL exit 0 and SHALL create no Session or worktree

## REMOVED Requirements

### Requirement: k2so continue continues a peer's conversation in any supported agent

**Reason**: Cross-agent and named-agent continuation is consolidated under `k2so fork <session> <position> <agent>` so `k2so continue` is not a CLI command.

**Migration**: Use `k2so fork <session> <position> <agent>` (or `tesseract fork <session> <position> <agent>`).
