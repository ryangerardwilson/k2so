# Proposal: Serve c3po clippy through the broker and resolve live Wayland sockets

## Why

Inside a confined `k2so` harness Session, `WAYLAND_DISPLAY` is stripped and `$XDG_RUNTIME_DIR/wayland-*` sockets stay hidden by Landlock so agents cannot read the operator's clipboard or inject Wayland input. When a confined agent runs `c3po clippy`, it cannot reach Wayland directly. Additionally, if the broker itself started before `WAYLAND_DISPLAY` was set (or with a stale `WAYLAND_DISPLAY`), `wl-copy` fails unless the broker resolves a live `wayland-*` socket in `$XDG_RUNTIME_DIR`.

## What Changes

- Serve the `"clippy"` broker operation in `k2so`, running `wl-copy` outside the sandbox with the operator's environment so confined agents can write to the clipboard via `c3po clippy` without exposing Wayland sockets or clipboard reads.
- Resolve a live `$XDG_RUNTIME_DIR/wayland-*` Unix socket when `WAYLAND_DISPLAY` is unset or stale for both brokered `clippy` and `copyApplyLine`.
- Record `"clippy"` in `opLevers` and `harness_step` without storing or printing the copied text.
- Note in `agentPrompt` that `c3po clippy` runs through the broker.

## Non-goals

- Exposing Wayland sockets or `WAYLAND_DISPLAY` inside the sandbox.
- Allowing clipboard reads from inside a sandbox.
