# Run Antigravity and headless Claude through the broker

## Why

A confined Session cannot reach the desktop keyring. The session bus is hidden, and the Session runs as uid 0. Antigravity then fails to load the login the operator already created, and a headless Claude started from that Session cannot use the operator's full permission mode. The investigation the operator asked for needs those CLIs to run as the operator, the same way `aws` and `gh` already do.

## What Changes

- A Session's `agy` shim asks the broker to run the operator's `agy` outside the sandbox, with the operator's environment, home, and keyring.
- A headless `claude -p`, `--print`, or `--prompt` started from inside a Session does the same for the operator's `claude`. An interactive Claude child stays confined.
- The broker does not judge the arguments. The working directory is the Session's worktree, scratch, or build directory. A run lasts at most two hours.
- The session bus stays hidden from the Session. The broker is the process that uses it.
- Version: 2.1.0.

## Impact

Capability: k2so. Confined Sessions can run a signed-in Antigravity or headless Claude. Interactive Claude children stay inside the sandbox.
