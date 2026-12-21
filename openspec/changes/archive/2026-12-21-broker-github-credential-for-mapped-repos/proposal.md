## Why

A confined Session reaches GitHub as the operator's default `gh` login. That login cannot see a private Wiom repo, so `gh` returns not found even when the credential map names the token that can. The broker also keeps the `[[task]]` list it loaded at start, so listing a repo does not reach a Session whose broker is already running.

## What Changes

- Before a broker `gh` command that names a repository, the broker reads `~/.config/c3po/github.toml` and, when one credential matches that repo or its org, runs `gh` with that credential's token. The token is loaded with `nebula crypt` and is not placed in the Session environment or printed.
- `git fetch`, `git ls-remote`, and `git push` for a worktree whose origin matches a mapped credential use that same token.
- A `gh` command that names no repository keeps the operator's existing login.
- `[[task]]` scope and `gh -R` read the harness config again on each request, so a repo listed after the broker started is reachable.

## Capabilities

### Modified Capabilities

- `k2so`: broker GitHub and git network commands use the mapped credential, and task scope follows the current config file.

## Impact

- `harness`: credential selection for `gh` and git fetch, ls-remote, and push; config reload for task scope.
- Version: minor, from 2.1.0 to 2.2.0.

## Non-goals

- The Session still does not receive the token.
- A repo that is not the worktree origin and not under `[[task]]` stays refused.
- This change does not merge or deploy a pull request.
