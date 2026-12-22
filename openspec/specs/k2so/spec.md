# k2so Specification

## Purpose
k2so is the harness CLI. It launches coding agents and brokers their writes. c3po remains the tooling CLI.
## Requirements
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

### Requirement: Install writes the agent dispatchers

`k2so harness dispatchers` SHALL write Omarchy's account dispatchers for each installed `claude`, `codex`, and `grok`. Each dispatcher SHALL set the account home the way Omarchy's dispatcher does and then run `k2so <agent>` with its arguments unchanged. `install.sh` SHALL run that command when Omarchy's account helper is present. `install.sh` SHALL also write a bashrc hook that sources `BASH_ENV` when it is a Session PATH file under `k2so/harness/sessions`.

#### Scenario: A bare name reaches k2so

- **GIVEN** the dispatchers k2so wrote lead PATH
- **WHEN** the operator types `grok --resume a`
- **THEN** `k2so grok --resume a` SHALL run

### Requirement: Peers do not message each other

`k2so harness send`, `inbox`, `read`, `watch`, `reply`, `tasks`, `links`, and `link` SHALL be unknown commands. The harness prompt SHALL NOT tell an agent to message another peer. `k2so harness whoami` SHALL stay. `k2so harness task` SHALL stay, and it SHALL open a Session on a `[[task]]` repo rather than message another pane. Peer ids and `k2so fork` SHALL stay.

#### Scenario: A send is unknown

- **WHEN** an agent runs `k2so harness send r2d2 1 report`
- **THEN** the command SHALL exit 2

### Requirement: The operator session is super

An agent the operator starts in the tmux session named `super` SHALL run unconfined and SHALL be recorded. `k2so harness peer open --super` SHALL open a peer of kind `super`. `k2so harness peer open --root` SHALL exit non-zero. The harness prompt for that agent SHALL call the session `super` and SHALL NOT call it `root`. A stored peer of kind `root` SHALL become kind `super`.

#### Scenario: A super peer is opened

- **WHEN** the operator runs `k2so harness peer open --super`
- **THEN** the command SHALL print a peer id and exit 0

#### Scenario: The old flag is refused

- **WHEN** the operator runs `k2so harness peer open --root`
- **THEN** the command SHALL exit non-zero

### Requirement: A Session runs Antigravity and headless Claude through the broker

Inside a Session, `agy` SHALL run through the broker. The broker SHALL run the operator's `agy` outside the sandbox, with the operator's environment, home, and keyring, and SHALL return its output and exit status. The Session SHALL NOT dial the session bus, and the bus SHALL stay hidden from the Session.

Inside a Session, a `claude` start whose arguments include `-p`, `--print`, or `--prompt` before `--` SHALL run the same way, with the operator's `claude`. The operator's permission settings SHALL apply to that run. An interactive `claude` start from inside a Session SHALL stay a confined child Session.

The broker SHALL run the program in the request directory when that directory is the Session's worktree, scratch, or build directory, and in the worktree otherwise. The broker SHALL NOT judge the arguments. A run SHALL stop after two hours. Outside a Session, `k2so harness agy` SHALL run the `agy` on PATH.

#### Scenario: A confined Session runs the operator's Antigravity

- **GIVEN** a confined Session and an `agy` on the broker's PATH
- **WHEN** the Session runs `agy --print hello`
- **THEN** the broker MUST run that `agy` outside the sandbox
- **AND** the Session MUST receive its output and exit status
- **AND** the Session MUST NOT be given the session bus

#### Scenario: A headless Claude from a Session uses the operator's CLI

- **GIVEN** a confined Session
- **WHEN** the Session runs `claude -p hello`
- **THEN** the broker MUST run the operator's `claude` outside the sandbox
- **AND** it MUST NOT open a confined child Session for that run

#### Scenario: An interactive Claude child stays confined

- **GIVEN** a confined Session
- **WHEN** the Session starts `claude` with no print flag
- **THEN** the harness MUST open a confined child Session

### Requirement: The broker uses the mapped GitHub credential

When a Session's broker runs `gh` for a repository, it SHALL read the credential map at `~/.config/c3po/github.toml` and SHALL choose the credential whose `repos` names that `owner/name`, or else whose `orgs` names the owner. It SHALL load that credential with `nebula crypt` and run `gh` with the token in `GH_TOKEN`. It SHALL NOT put the token in the Session environment, print it, or write it to disk. When no credential matches, `gh` SHALL run with the operator's existing login. When a credential matches and cannot be loaded, the broker SHALL refuse the command and SHALL NOT run `gh` as the operator's login.

`git fetch`, `git ls-remote`, and `git push` for a worktree whose origin matches a mapped credential SHALL use that same token.

When a `gh` command names no repository, the broker SHALL choose the credential from the Session worktree's origin. `gh api user` in a worktree whose origin is mapped SHALL use that credential.

#### Scenario: A mapped private repo uses its credential

- **GIVEN** the credential map names `GH_WIOM_PAT` for `wiom-tech/genie-serviceability`
- **WHEN** a Session runs `gh pr list -R wiom-tech/genie-serviceability --limit 1`
- **THEN** the broker SHALL run `gh` with that credential's token
- **AND** the Session SHALL NOT receive the token

#### Scenario: An unmapped repo keeps the operator login

- **GIVEN** the credential map names no credential for `self/repo`
- **WHEN** a Session runs `gh pr list --limit 1`
- **THEN** the broker SHALL run `gh` with the operator's existing login

### Requirement: Task scope follows the current harness config

On each `k2so harness task` request and each `gh -R` check, the broker SHALL read the harness config file again. A repo listed under `[[task]]` after the broker started SHALL be in scope. A repo that is not listed SHALL stay refused.

#### Scenario: A repo listed after the broker started is in scope

- **GIVEN** a broker started when a repo was not listed under `[[task]]`
- **WHEN** the operator lists that repo and a Session asks for `gh pr list -R` of its origin
- **THEN** the broker SHALL NOT refuse the repo as unlisted

### Requirement: Antigravity is a launchable harness agent

`agy` SHALL be a launchable harness profile alongside `claude`, `codex`, and `grok`, started with `k2so agy`. Its writable state SHALL be `~/.gemini/antigravity-cli` and `~/.gemini/config`, with `~/.gemini/antigravity-cli/settings.json`, `~/.gemini/config/AGENTS.md`, `~/.gemini/config/skills`, `~/.gemini/config/mcp_config.json`, and `~/.agents/skills` locked read-only. When starting `grok`, `claude`, `codex`, or `agy`, `k2so` SHALL trust the session worktree/working directory so none of the four CLIs prompts for workspace trust: `grok` via `$GROK_HOME/trusted_folders.toml` (default `~/.grok/trusted_folders.toml`), `claude` via `$CLAUDE_CONFIG_DIR/.claude.json` (default `~/.claude.json`, preserving existing keys), `codex` via session-scoped `-c projects."<dir>".trust_level="trusted"` without mutating locked `config.toml`, and `agy` via session-scoped `--settings` `trustedWorkspaces` (merged with existing `settings.json`, unless `--settings` was already passed) without mutating locked `settings.json`.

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

### Requirement: k2so fork supports an optional target agent

`k2so fork <session> <position>` SHALL remain the two-argument same-agent this-pane fork for `claude`, `codex`, and `grok`.

`k2so fork <session> <position> <agent>` (and its internal validation mode `k2so fork --check <session> <position> <agent>`) SHALL accept only `claude`, `grok`, `agy`, or `codex` as `<agent>`. It SHALL refuse, exiting non-zero and creating no Session or worktree: a missing or extra argument, a non-positive position, an unknown agent, running inside a harness Session (`C3PO_SESSION` set), running outside tmux (unless `--check` is set), an address with no live `claude`, `grok`, `agy`, or `codex` Session, a source worktree with no conversation, and (for handoff) a source conversation with no usable user or assistant turns. The session `super` SHALL be a valid source. When a peer pane runs a live `claude`, `codex`, `grok`, or `agy` process without an open harness Session (such as direct Grok Build or Antigravity), `k2so fork` SHALL resolve the source agent, working directory, repository, and any resumed conversation id from the live pane process tree. For Grok Build sessions (including super and direct panes), `k2so fork` SHALL prefer a resumed session id and read Grok Build JSONL transcripts under `agent-host/projects/*/agent-transcripts/<id>/<id>.jsonl` when no CLI `chat_history.jsonl` or `updates.jsonl` exists.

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

### Requirement: k2so injects bounded l337 memory index at session start

When `l337` is installed and `K2SO_NO_MEMORY` is not `"1"`, `k2so` SHALL run `l337 index --cwd <dir>` against the operator's local `l337` mirror (`<home>/.local/share/l337`) with a bounded timeout and append any non-empty output to the startup prompt passed through `PromptArgs` for both confined and super sessions. When `l337` is missing, returns empty output, or fails, `k2so` SHALL pass the base startup prompt unchanged.

#### Scenario: Non-empty l337 index is appended to startup prompt

- **GIVEN** `l337` is present in `<home>/.local/bin/l337` and returns a Markdown memory index for `<dir>`
- **WHEN** `promptWithMemory(base, dir)` runs
- **THEN** the returned prompt MUST start with `base`
- **AND** MUST include the `l337` memory index

#### Scenario: K2SO_NO_MEMORY=1 disables injection

- **GIVEN** `K2SO_NO_MEMORY=1` is set
- **WHEN** `promptWithMemory(base, dir)` runs
- **THEN** it MUST return `base` unchanged without invoking `l337`

### Requirement: A confined Session copies to the clipboard through the broker

Inside a confined Session, Wayland sockets (`$XDG_RUNTIME_DIR/wayland-*`) SHALL remain hidden and `WAYLAND_DISPLAY` SHALL remain stripped from the sandbox environment. The broker SHALL serve operation `clippy`: it SHALL run `wl-copy` outside the sandbox with the operator's environment and pipe `Request.Stdin` to `wl-copy` stdin, printing `copied` on stdout and exiting 0 on success. An empty `Request.Stdin` or unexpected arguments SHALL exit 2 without running `wl-copy`. A missing `wl-copy` SHALL exit 1 with `wl-copy is required.` on stderr, and a failed `wl-copy` SHALL exit 1 with `Unable to copy to the clipboard.` on stderr. The broker SHALL record the Step with a reversible lever and SHALL NOT print or store the copied text.

When `WAYLAND_DISPLAY` is unset or names a socket that is not accepting connections, the broker SHALL scan `$XDG_RUNTIME_DIR/wayland-*` (skipping `*.lock`) for a live Unix socket and set `WAYLAND_DISPLAY` to that socket's basename for both brokered `clippy` and `copyApplyLine`.

#### Scenario: A confined Session copies text through the broker while Wayland stays hidden
- **GIVEN** a confined Session whose sandbox hides `$XDG_RUNTIME_DIR/wayland-1` and strips `WAYLAND_DISPLAY`
- **WHEN** the Session sends a `clippy` request with multiline bytes on `Stdin`
- **THEN** the broker SHALL run `wl-copy` outside the sandbox with the operator's `WAYLAND_DISPLAY`
- **AND** stdout SHALL be `copied` and the exit code SHALL be 0
- **AND** the recorded Step SHALL NOT contain the copied text

#### Scenario: Broker resolves a live Wayland socket when WAYLAND_DISPLAY is unset or stale
- **GIVEN** the broker's environment has `WAYLAND_DISPLAY` unset or pointing to a dead `wayland-0`
- **AND** `$XDG_RUNTIME_DIR` contains a live Unix socket `wayland-1`
- **WHEN** the broker runs `clippy` or `copyApplyLine`
- **THEN** `wl-copy` SHALL receive `WAYLAND_DISPLAY=wayland-1`

