## 1. Specification

- [x] 1.1 Validate `extend-fork-with-target-agent` with `openspec validate extend-fork-with-target-agent --strict --no-interactive`.

## 2. Implementation

- [x] 2.1 Remove `k2so continue` from `internal/cli/cli.go` and update `helpText` to document `k2so fork <session> <position> [<agent>]`.
- [x] 2.2 Move named-agent fork and `--check` validation under `harness/fork.go`, keeping two-argument `k2so fork <session> <position>` unchanged, and delete `harness/continue.go`.
- [x] 2.3 Update `harness/handoff.go` error messaging so it refers to fork rather than continue.

## 3. Verification and Archive

- [x] 3.1 Update CLI and harness tests to cover `k2so fork` (two-arg and three-arg), `--check`, refusals, and unknown-command exit 2 for `k2so continue`, removing `harness/continue_test.go`.
- [x] 3.2 Run `GOWORK=off go test ./harness/... ./internal/cli/...` (and full `GOWORK=off go test ./...`) and confirm all harness and CLI tests pass.
- [x] 3.3 Archive `extend-fork-with-target-agent` and confirm `openspec validate --strict --no-interactive` passes.
