# k2so

k2so is the harness for CLI coding agents on Linux. It starts Claude Code, Codex, and Grok Build inside a sandbox they cannot leave, and it is the only path by which they can change a repository. [c3po](https://github.com/ryangerardwilson/c3po) is the tooling CLI those agents call. [r2d2](https://github.com/ryangerardwilson/r2d2) is the operator's terminal program.

## Quick start

Requires Linux with Landlock and unprivileged user namespaces, Go, and git.

```sh
git clone https://github.com/ryangerardwilson/k2so
cd k2so
bash install.sh from .
```

The harness config is `~/.config/k2so/config.toml`. Every field is optional. When that file is absent, k2so reads `~/.config/c3po/harness/config.toml` if it exists. `install.sh` writes Omarchy's account dispatchers so bare `claude`, `codex`, and `grok` run k2so.

## Usage

```sh
k2so version
k2so harness help
k2so grok
k2so claude
k2so codex
```

`k2so harness help` lists the broker commands. Tool commands stay on `c3po`.
