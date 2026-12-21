# Add Antigravity profile and cross-agent continuation

## Why

Today `k2so` only launches `claude`, `codex`, and `grok` as harness agents, and `k2so fork` only continues a live session with the same agent among those three. Operators running `grok`, `claude`, `codex`, or `agy` in managed tesseract sessions need to launch `agy` as a first-class harness agent with its existing Antigravity login, and continue any live agent conversation in any of the four CLIs without disturbing the source pane or leaking secrets.

## What Changes

- Make `agy` a first-class harness profile and command (`k2so agy`) alongside `claude`, `codex`, and `grok`, with state under `~/.gemini/antigravity-cli` and `~/.gemini/config` and locked settings/skills/instructions.
- Serve a per-Session Secret Service D-Bus proxy inside confined `agy` Sessions scoped strictly to Antigravity's keyring item (`service=gemini`, `username=antigravity`) while keeping the host session bus hidden and unreachable. Keep the existing brokered `k2so harness agy` path intact for confined Sessions.
- Add `k2so continue [--check] <session> <position> <agent>` supporting `grok`, `claude`, `codex`, and `agy` as both source and target:
  - Same-agent continuation for `claude`, `codex`, and `grok` uses native fork (`--resume <id> --fork-session` or `fork <id>`).
  - Same-agent continuation for `agy` hands off via opening prompt (`--prompt-interactive`) instead of `--conversation`/`--resume`, because `agy` has no fork flag and resuming by ID would contend with the live source pane's conversation lock.
  - Cross-agent continuation reads user and assistant turns from the source CLI's real transcript store, redacts credentials/tokens/secrets, and starts the target CLI in a new Session and worktree from the source repo with the handoff as its opening interactive prompt.
  - `--check` validates the source session and conversation without opening a Session, creating a worktree, or starting an agent.
- Leave `k2so fork` unchanged (still same-agent for `claude`, `codex`, `grok` only; refuses `agy`, `super`, and running inside a Session).
- Bump k2so version to 2.3.0.

## Non-goals

- Do not alter `k2so fork` semantics or allow `super` as a fork/continue source.
- Do not expose the host D-Bus session bus or non-Antigravity keyring items to any confined Session.
- Do not add `agy` to Omarchy account dispatchers (`k2so harness dispatchers` stays `claude`, `codex`, `grok`).

## Impact

Capability: `k2so`. Operators and `tesseract continue` can launch `agy` as a harness agent and continue any live `grok`, `claude`, `codex`, or `agy` conversation in any of the four CLIs.
