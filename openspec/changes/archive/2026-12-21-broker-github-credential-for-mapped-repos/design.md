## Context

The broker runs `gh` with the operator environment. The default login is the personal GitHub account. Wiom product repos need the Wiom token. The credential map already names which token reaches which org and repo, and holds no secret.

## Decisions

- Match a repo first by exact `repos` entry, then by `orgs` entry for the owner.
- Load the token with `nebula crypt <vault> <name>`. Try vault `Wiom`, then `Root`, and use the first that returns a value. Do not print it.
- Put the token in `GH_TOKEN` only for the broker's `gh` or git process. Clear `GITHUB_TOKEN`.
- Git uses a credential helper that reads `GH_TOKEN` from that process environment.
- If no credential matches, keep the current operator login.
- Reload `[[task]]` from the config file on each scope check.

## Risks

- A mapped credential that cannot be loaded fails the command rather than falling back to the personal login, so a private repo is not probed as the wrong user.
