# Rename the root session to super

## Why
The permanent session where an agent runs as the operator is named `root`. That name reads as Unix root. The operator is not root. The session is named `super`.

## What Changes
- The operator session is `super`. `k2so harness peer open --super` opens a super peer. `--root` is an unknown flag.
- Kind `root` becomes `super` in the peer store. Existing `root` peers are migrated.
- The unconfined broker socket is `C3PO_SUPER_BROKER`. A process that still has only `C3PO_ROOT_BROKER` keeps using that socket.
- Prompts say super, not root.
- The version becomes 2.0.0, because `--root` used to succeed.

## Non-goals
- Renaming git roots, `c3po ast --root`, or the tmux root key table.
- Changing what an unconfined agent may do.

## Capabilities
- `k2so`
