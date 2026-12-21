# Design

## Why the broker

The session bus can start a program outside the sandbox, so a confined Session must not dial it. Antigravity's saved login lives in the keyring behind that bus. The broker already runs outside the sandbox with the operator's environment. `agy`, and a headless `claude`, run there.

## What stays confined

An interactive `claude` started from a Session is still a child Session. The harness remains the gate for that child, and Claude still refuses `bypassPermissions` as uid 0. A one-shot print run is the operator's own CLI, so the operator's permission settings apply.

## Directory and time

The broker runs the program in the request directory when that directory is the Session's worktree, scratch, or build directory, and in the worktree otherwise. The run stops after two hours so a login prompt that cannot be answered does not hang the Session.

## Rollback

Remove the `agy` shim and the headless Claude broker path. Sessions go back to running those programs inside the sandbox.
