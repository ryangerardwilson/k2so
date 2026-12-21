# Change: Extend k2so fork with an optional target agent and remove k2so continue

## Why

The uncommitted cross-agent continuation work added a separate `k2so continue` command instead of extending `k2so fork`. Keeping two overlapping commands splits fork behavior and exposes a redundant operator entry point.

## What Changes

- Extend `k2so fork <session> <position> [<agent>]` to accept an optional target agent (`claude`, `grok`, `agy`, or `codex`) plus an internal `--check` validation flag.
- Keep two-argument `k2so fork <session> <position>` unchanged as the same-agent, this-pane fork (still refusing `agy`).
- Move the same-agent native fork and cross-agent / `agy`-to-`agy` redacted handoff implementation under `k2so fork`.
- Remove the `k2so continue` command, its CLI dispatch, its help text, and the living spec requirement naming `k2so continue`.

## Impact

- Affected specs: `k2so`
- Affected code: `internal/cli/cli.go`, `internal/cli/cli_test.go`, `harness/fork.go`, `harness/handoff.go`, `harness/fork_test.go`, removal of `harness/continue.go`, and replacement of `harness/continue_test.go`.

## Non-goals

- Changing two-argument `k2so fork <session> <position>` behavior or allowing two-argument `k2so fork` on `agy`.
- Bumping the unreleased version (`2.3.0`), committing, pushing, or installing.
