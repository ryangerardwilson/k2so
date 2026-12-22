# Design: Brokered clippy and Wayland socket resolution

## Security boundary

- Wayland sockets (`$XDG_RUNTIME_DIR/wayland-*`) remain in `Host.Hidden()` and `WAYLAND_DISPLAY` remains in `strippedEnv`.
- Confined Sessions only write to the clipboard by sending a `"clippy"` broker request with the bytes on `Request.Stdin`. The broker runs `wl-copy` outside the sandbox and returns only `copied` (exit 0) or a fixed error (`wl-copy is required.` or `Unable to copy to the clipboard.`, exit 1).
- The copied text is never printed to stdout/stderr or recorded in `harness_step`.
- Super sessions remain unconfined (`superPeerOps` stays `{"whoami": true}`) and run `c3po clippy` directly.

## Wayland resolution

- `waylandEnv(env []string, runtimeDir string) ([]string, bool)` checks `WAYLAND_DISPLAY` (against `XDG_RUNTIME_DIR` or `runtimeDir`).
- If `WAYLAND_DISPLAY` is set and its socket is accepting Unix connections, it is kept.
- Otherwise, `XDG_RUNTIME_DIR/wayland-*` (or `runtimeDir/wayland-*`, sorted, skipping `*.lock`) is scanned for the first live Unix socket.
- If a live socket is found, `WAYLAND_DISPLAY` (and `XDG_RUNTIME_DIR` if unset) are set in the returned env.
- If no live socket is found on disk, an existing synthetic `WAYLAND_DISPLAY` (as in unit tests) is preserved (`ok = true`), while an unset `WAYLAND_DISPLAY` returns `ok = false`.
