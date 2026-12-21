## 1. Spec

- [x] 1.1 Write the k2so delta and validate with `--strict`

## 2. Broker

- [x] 2.1 Select the mapped credential for `gh` and for git fetch, ls-remote, and push
- [x] 2.2 Reload `[[task]]` on each scope check
- [x] 2.3 Tests for a mapped repo, an unmapped repo, and a config reload

## 3. Verify

- [x] 3.1 `openspec validate broker-github-credential-for-mapped-repos --strict --no-interactive`
- [x] 3.2 `GOWORK=off go test ./harness`
- [x] 3.3 Archive the change
