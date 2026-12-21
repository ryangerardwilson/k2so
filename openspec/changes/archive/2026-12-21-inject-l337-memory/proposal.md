# Proposal: inject-l337-memory

## Why

Sessions launched through `k2so` (Claude Code, Codex, Grok Build, and super sessions) should automatically receive the bounded cross-agent memory index from `l337` at startup without requiring vendor-specific memory plugins.

## What Changes

- Add `(*Broker).promptWithMemory(base, dir string) string` in `harness/l337.go`: runs `l337 index --cwd <dir>` (read-only, 2s timeout, scoped to `b.Host.Home`'s local `l337` mirror) and appends the bounded memory index to the startup prompt when non-empty.
- Wire `promptWithMemory` into confined starts (`runAgent` in `harness/launch.go`) and super starts (`runUnconfined` in `harness/rootsession.go`).
- Respect `K2SO_NO_MEMORY=1` to bypass injection.

## Non-goals

- Making `~/.local/share/l337` writable inside confined sandboxes (it remains read-only by default under `k2so`'s Landlock policy; background `l337 harvest`/`dream` runs on the host via `looptab`).

## Affected Capabilities

- `k2so`
