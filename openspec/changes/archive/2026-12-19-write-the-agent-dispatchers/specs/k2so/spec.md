## ADDED Requirements

### Requirement: Install writes the agent dispatchers

`k2so harness dispatchers` SHALL write Omarchy's account dispatchers for each installed `claude`, `codex`, and `grok`. Each dispatcher SHALL set the account home the way Omarchy's dispatcher does and then run `k2so <agent>` with its arguments unchanged. `install.sh` SHALL run that command when Omarchy's account helper is present. `install.sh` SHALL also write a bashrc hook that sources `BASH_ENV` when it is a Session PATH file under `k2so/harness/sessions`.

#### Scenario: A bare name reaches k2so

- **GIVEN** the dispatchers k2so wrote lead PATH
- **WHEN** the operator types `grok --resume a`
- **THEN** `k2so grok --resume a` SHALL run
