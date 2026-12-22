# Tasks

- [x] 1.1 Add `harness/clippy.go` with broker `clippy` handler and live Wayland socket resolution
- [x] 1.2 Wire `"clippy"` into `harness/broker.go`, `harness/levers.go`, `harness/deploy.go`, and `harness/prompt.go`
- [x] 1.3 Add `harness/clippy_test.go` covering confined brokered copy, Landlock Wayland isolation, live socket discovery when unset/stale, empty/missing/failing cases, step recording without text leakage, and `copyApplyLine`
- [x] 1.4 Run `openspec validate broker-clippy-and-resolve-wayland --strict --no-interactive` and `GOWORK=off go test ./...`
