# Write the agent dispatchers

## Why
Bare `claude`, `codex`, and `grok` still run `c3po`. k2so is the harness, so those names have to reach k2so. A confined Session also needs its PATH file sourced in an interactive bash.

## What
- `k2so harness dispatchers` writes Omarchy's account dispatchers so each selects the account and then runs `k2so <agent>`.
- `install.sh` writes those dispatchers and the bashrc hook that sources a Session's `path.sh` under `k2so/harness/sessions`.
- The version becomes 0.2.0.

## Non-goals
- Renaming `C3PO_BROKER` or the `# c3po shim` marker.
- Changing the sandbox.

## Capabilities
- `k2so`
