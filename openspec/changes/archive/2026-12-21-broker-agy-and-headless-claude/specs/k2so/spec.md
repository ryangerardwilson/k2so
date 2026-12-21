## ADDED Requirements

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
