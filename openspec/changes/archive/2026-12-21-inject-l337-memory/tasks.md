# Tasks: inject-l337-memory

- [x] 1. Implement `(*Broker).promptWithMemory` in `harness/l337.go`.
- [x] 2. Wire `promptWithMemory` in `harness/launch.go` and `harness/rootsession.go`.
- [x] 3. Add unit tests in `harness/l337_test.go` covering injection, `K2SO_NO_MEMORY=1`, and missing/empty `l337` fallback.
- [x] 4. Run `GOWORK=off go test ./...`, archive OpenSpec change, and install `k2so`.
