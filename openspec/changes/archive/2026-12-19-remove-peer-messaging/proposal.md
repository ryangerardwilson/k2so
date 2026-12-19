# Remove peer messaging

## Why
Agents can message each other with reports, tasks, and asks, through links the operator grants. That path has not been used. It adds commands, prompts, and pane notices that the rest of the harness does not need.

## What Changes
- Remove `k2so harness send`, `inbox`, `read`, `watch`, `reply`, `tasks`, `links`, and `link`.
- Remove the `__assignment` runner that a sent task started.
- Stop telling agents to message peers. `whoami` stays.
- Peer ids, `peer status`, and fork stay. `k2so harness task` stays: it opens a Session on a `[[task]]` repo, and it is not a message to another pane.
- The version becomes 1.0.0, because those commands used to succeed.

## Non-goals
- Removing peer ids, managed sessions, or fork.
- Dropping the unused message tables from sqlite.

## Capabilities
- `k2so`
