## ADDED Requirements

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
