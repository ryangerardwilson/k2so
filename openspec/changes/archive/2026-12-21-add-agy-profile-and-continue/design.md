# Design

## Antigravity as a launchable profile

`Profiles()` adds `agy` with binary `agy`, writable state `["~/.gemini/antigravity-cli", "~/.gemini/config"]`, locked paths `["~/.gemini/antigravity-cli/settings.json", "~/.gemini/config/AGENTS.md", "~/.gemini/config/skills", "~/.gemini/config/mcp_config.json", "~/.agents/skills"]`, credentials `["GEMINI_API_KEY"]`, endpoints `["https://cloudcode-pa.googleapis.com"]`, resume `"agy --conversation <conversation-id>"`, and task args `["-p", "{prompt}"]`. `PromptArgs` stays empty because `agy` takes no append-system-prompt flag.

Inside any confined Session's `bin/`, the `agy` shim stays pointed at `k2so harness agy` (brokered tool) so existing confined Sessions still reach the broker when invoking `agy`. `WriteDispatchers` stays scoped to `claude`, `codex`, and `grok` (the three agents with Omarchy account variables).

## Antigravity sign-in inside a confined Session

Antigravity stores its OAuth login via `zalando/go-keyring` over the Freedesktop Secret Service (`org.freedesktop.secrets`, attributes `service=gemini` and `username=antigravity`). A confined Session cannot dial the host session bus because `$XDG_RUNTIME_DIR/bus` is hidden (the session bus can launch unconfined host processes) and the Session runs as uid 0 in a user namespace.

For confined `agy` Sessions only, the broker listens on a dedicated `keyring.sock` inside the Session's socket directory (already allowed by Landlock `Sockets`) and sets `DBUS_SESSION_BUS_ADDRESS=unix:path=<keyring.sock>` in the `agy` agent environment. The host session bus stays hidden. The broker's Secret Service proxy speaks only the minimal D-Bus handshake and Secret Service methods (`Hello`, `Properties.Get`/`GetAll`, `OpenSession`, `ReadAlias`, `Unlock`, `SearchItems`, `GetSecret`, `CreateItem`, `Session.Close`) and enforces `service == "gemini" && username == "antigravity"` on every lookup and store. All other destinations, interfaces, keyring items, and `Delete` calls are refused. The broker fulfills allowed lookups and token-refresh stores outside the sandbox via `secret-tool` (passing tokens on stdin, never argv, never logged).

## Conversation discovery and handoff

- **Claude**: newest `*.jsonl` under `$CLAUDE_CONFIG_DIR/projects/<slug>*` (or `~/.claude`). User and assistant text blocks only (`tool_result`, `tool_use`, `thinking`, sidechains, and API error entries excluded).
- **Codex**: newest `rollout-*.jsonl` under `$CODEX_HOME/sessions` (or `~/.codex`) whose `session_meta.payload.cwd` is within the source worktree. `response_item` messages with role `user` (`input_text`) or `assistant` (`output_text`), excluding boilerplate `# AGENTS.md instructions` and `<environment_context>` injections and all tool calls/outputs.
- **Grok**: newest session under `$GROK_HOME/sessions` or `~/.grok/sessions` (and `~/.grok/agent-host/sessions` for native fork) whose workspace path is within the source worktree. Reads `chat_history.jsonl` (`user` without `synthetic_reason`, `assistant`, excluding `system`/`reasoning`) with fallback to `updates.jsonl` (`user_message_chunk`/`agent_message_chunk`).
- **Agy**: newest top-level conversation (`parent_conversation_id = ''`) in `~/.gemini/antigravity-cli/conversation_summaries.db` whose `workspace_uris` JSON array contains a `file://` URI within the source worktree. Reads `brain/<id>/.system_generated/logs/transcript_full.jsonl` (falling back to `transcript.jsonl`), extracting `USER_INPUT` content and non-empty `PLANNER_RESPONSE` content (excluding `thinking`, `tool_calls`, `GENERIC`, `SYSTEM_MESSAGE`, `ERROR_MESSAGE`).

## Why `agy -> agy` uses handoff instead of `--conversation`

`agy --help` exposes `--conversation`/`-r`/`--resume` with no fork flag, and live `agy` conversations hold locks at `~/.gemini/antigravity-cli/presence/<id>.lock` alongside active SQLite WAL files. Attaching `--conversation <id>` while the source pane stays alive would fight the source process over the same conversation state. Therefore `agy -> agy` uses the same prompt handoff path (`agy --prompt-interactive <handoff>`) as cross-agent continuations.

## Handoff prompt construction and redaction

Extracted user/assistant turns pass through a secret redactor (private keys, common provider token prefixes, JWTs, Bearer/Basic auth headers, credentialed URLs, and sensitive `KEY=VALUE` assignments replaced with `[REDACTED]`) and are bounded to a size budget (preserving the initial user turn plus the most recent turns). Opening interactive prompts are passed via `-- <prompt>` for `claude`, `codex`, and `grok`, and `--prompt-interactive <prompt>` for `agy`.

## Failure behavior and `--check`

`k2so continue --check <session> <position> <agent>` runs the full validation and conversation discovery (including ensuring non-empty turns when handoff is used) and exits 0 without creating any Session or worktree. `tesseract continue` runs `--check` before splitting a tmux pane so refusals leave no orphan pane or peer.
