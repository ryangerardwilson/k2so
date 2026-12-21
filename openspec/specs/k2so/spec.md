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

