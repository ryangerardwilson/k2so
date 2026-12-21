# Design: inject-l337-memory

- `(*Broker).promptWithMemory(base, dir)` checks `K2SO_NO_MEMORY=1`, locates `l337` (`<home>/.local/bin/l337` or `PATH`), and runs `l337 index --cwd <dir>` with `L337_DATA_DIR=<home>/.local/share/l337`, `L337_LOCAL=1`, and a 2-second context timeout.
- When `l337` is absent, returns empty output, or fails, `base` is returned unchanged so agent launch is never blocked.
- Because `~/.local/share/l337` is outside every agent profile's `State` list, confined sandboxes automatically read it read-only and cannot mutate stored memories.
