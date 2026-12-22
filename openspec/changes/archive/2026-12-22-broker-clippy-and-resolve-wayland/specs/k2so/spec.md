## ADDED Requirements

### Requirement: A confined Session copies to the clipboard through the broker

Inside a confined Session, Wayland sockets (`$XDG_RUNTIME_DIR/wayland-*`) SHALL remain hidden and `WAYLAND_DISPLAY` SHALL remain stripped from the sandbox environment. The broker SHALL serve operation `clippy`: it SHALL run `wl-copy` outside the sandbox with the operator's environment and pipe `Request.Stdin` to `wl-copy` stdin, printing `copied` on stdout and exiting 0 on success. An empty `Request.Stdin` or unexpected arguments SHALL exit 2 without running `wl-copy`. A missing `wl-copy` SHALL exit 1 with `wl-copy is required.` on stderr, and a failed `wl-copy` SHALL exit 1 with `Unable to copy to the clipboard.` on stderr. The broker SHALL record the Step with a reversible lever and SHALL NOT print or store the copied text.

When `WAYLAND_DISPLAY` is unset or names a socket that is not accepting connections, the broker SHALL scan `$XDG_RUNTIME_DIR/wayland-*` (skipping `*.lock`) for a live Unix socket and set `WAYLAND_DISPLAY` to that socket's basename for both brokered `clippy` and `copyApplyLine`.

#### Scenario: A confined Session copies text through the broker while Wayland stays hidden
- **GIVEN** a confined Session whose sandbox hides `$XDG_RUNTIME_DIR/wayland-1` and strips `WAYLAND_DISPLAY`
- **WHEN** the Session sends a `clippy` request with multiline bytes on `Stdin`
- **THEN** the broker SHALL run `wl-copy` outside the sandbox with the operator's `WAYLAND_DISPLAY`
- **AND** stdout SHALL be `copied` and the exit code SHALL be 0
- **AND** the recorded Step SHALL NOT contain the copied text

#### Scenario: Broker resolves a live Wayland socket when WAYLAND_DISPLAY is unset or stale
- **GIVEN** the broker's environment has `WAYLAND_DISPLAY` unset or pointing to a dead `wayland-0`
- **AND** `$XDG_RUNTIME_DIR` contains a live Unix socket `wayland-1`
- **WHEN** the broker runs `clippy` or `copyApplyLine`
- **THEN** `wl-copy` SHALL receive `WAYLAND_DISPLAY=wayland-1`
