## MODIFIED Requirements

### Requirement: k2so fork supports an optional target agent

`k2so fork <session> <position>` SHALL remain the two-argument same-agent this-pane fork for `claude`, `codex`, and `grok`.

`k2so fork <session> <position> <agent>` (and its internal validation mode `k2so fork --check <session> <position> <agent>`) SHALL accept only `claude`, `grok`, `agy`, or `codex` as `<agent>`. It SHALL refuse, exiting non-zero and creating no Session or worktree: a missing or extra argument, a non-positive position, an unknown agent, running inside a harness Session (`C3PO_SESSION` set), running outside tmux (unless `--check` is set), an address with no live `claude`, `grok`, `agy`, or `codex` Session, a source worktree with no conversation, and (for handoff) a source conversation with no usable user or assistant turns. The session `super` SHALL be a valid source.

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
