# Design: Extend k2so fork with an optional target agent

## Command Shape

`k2so fork <session> <position> [<agent>]`

- Two arguments (`<session> <position>`): existing same-agent this-pane fork path (`forkSource` -> `forkOf`). Refuses `agy`, `super`, `C3PO_SESSION`, outside tmux, non-positive position, and peers with no live `claude`/`codex`/`grok` conversation.
- Three arguments (`<session> <position> <agent>`): named-agent form called by `tesseract fork <session> <position> <agent>`. `<agent>` must be `claude`, `grok`, `agy`, or `codex`.
  - Same agent (`claude`/`codex`/`grok`): native fork (`--resume <id> --fork-session` for `claude`/`grok`, `fork <id>` for `codex`) in a new Session and worktree.
  - Different agent, and `agy` to `agy`: redacted user/assistant text handoff as opening interactive prompt (`-- <prompt>` for `claude`/`codex`/`grok`, `--prompt-interactive <prompt>` for `agy`). Never passes one CLI's session id to another CLI, and never passes `--conversation` or `--resume` to `agy`.
- Internal `--check` flag (`k2so fork --check <session> <position> <agent>`): validates source peer, target agent, live broker, and conversation/turns without requiring `TMUX_PANE` or creating a Session or worktree. Not advertised as a separate CLI command.

## Removal of continue

- Remove `"continue"` from `internal/cli/cli.go` dispatch and `helpText`, so `k2so continue` exits 2 as an unknown command.
- Delete `harness/continue.go` and consolidate named-agent source planning as private helpers under `harness/fork.go`.
- Replace `harness/continue_test.go` with tests targeting `k2so fork` and the `agy` keyring proxy without referencing `continue` as a command.

## Failure Behavior

- Unknown agent, `super`, missing/extra arguments, non-positive position, `C3PO_SESSION` set, missing live session, missing conversation, or no usable user/assistant turns exit non-zero and create no Session or worktree.
