# Tasks

- [x] Add `agy` profile to `harness/profile.go`, wire `k2so agy` and `k2so continue` in `internal/cli/cli.go`, keep `k2so fork` restricted to `claude`/`codex`/`grok`, and update `TestAgentProfiles`.
- [x] Implement broker-side scoped Secret Service D-Bus proxy in `harness/keyring.go` for confined `agy` Sessions and unit-test allowed/refused operations and sandbox isolation.
- [x] Implement `agy` conversation discovery (`harness/agy.go`) and cross-agent transcript extraction, secret redaction, and handoff prompt formatting (`harness/handoff.go`).
- [x] Implement `k2so continue [--check] <session> <position> <agent>` (`harness/continue.go`) covering native fork (same-agent `claude`/`codex`/`grok`), handoff (`agy -> agy` and all cross-agent pairs), and all refusal cases.
- [x] Add comprehensive unit and integration tests for `agy` profile/launch, keyring proxy, transcript parsing/redaction, and `k2so continue` (same-agent, cross-agent, `--check`, and refusals).
- [x] Bump `k2so` version to `2.3.0` and update `internal/cli/cli_test.go`.
- [x] Run `GOWORK=off go test ./harness/... ./internal/cli/...` and `openspec validate add-agy-profile-and-continue --strict --no-interactive`.
