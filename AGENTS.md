# Working on k2so

k2so is the harness CLI. The module is `github.com/ryangerardwilson/k2so`. The command is `k2so`. c3po is the tooling CLI. r2d2 is the operator's screen. Agents do not run r2d2.

Accepted behavior lives in `openspec/specs/`. Proposed behavior lives in `openspec/changes/` until it is archived. Before non-trivial work, list specs and active changes when the repository state is not already known. A behavior change starts as a named OpenSpec change, with a proposal, spec deltas, and tasks, and `openspec validate <change> --strict --no-interactive` before implementation. A conformance fix, typo, formatting change, or test of existing behavior does not invent a change. Project-local specs and this file outrank outside notes.

Do not put a personal home path, token, or machine name in this repository. Config paths come from the home directory and `XDG_CONFIG_HOME`.

Test with `GOWORK=off go test ./...`. Install with `bash install.sh from .` from a clean pushed commit. Do not add this module to a home `go.work`.
